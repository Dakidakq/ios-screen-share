package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

//go:embed web
var webFS embed.FS

func (a *App) routes() http.Handler {
	static, _ := fs.Sub(webFS, "web")
	mux := http.NewServeMux()

	page := func(name string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			b, err := fs.ReadFile(static, name)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write(b)
		}
	}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if isLocalUI(r) {
			page("app.html")(w, r)
			return
		}
		http.Redirect(w, r, "/s", http.StatusFound)
	})
	mux.HandleFunc("GET /s", page("share.html"))
	mux.HandleFunc("GET /w", page("watch.html"))
	mux.Handle("GET /static/", http.FileServerFS(static))
	mux.HandleFunc("GET /ca.cer", a.handleCACert)
	mux.HandleFunc("GET /ice", a.handleICE)
	mux.HandleFunc("GET /ws", a.hub.ServeWS)

	// Local-only control API (the Windows app UI).
	mux.HandleFunc("GET /api/status", localOnly(a.handleStatus))
	mux.HandleFunc("GET /api/qr", localOnly(handleQR))
	mux.HandleFunc("POST /api/session/new", localOnly(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"room": a.hub.NewSession()})
	}))
	mux.HandleFunc("POST /api/tunnel/start", localOnly(func(w http.ResponseWriter, r *http.Request) {
		a.tunnel.Start()
		a.relay.MapUPnP()
		writeJSON(w, a.tunnel.Status())
	}))
	mux.HandleFunc("POST /api/tunnel/stop", localOnly(func(w http.ResponseWriter, r *http.Request) {
		a.tunnel.Stop()
		a.relay.UnmapUPnP()
		writeJSON(w, a.tunnel.Status())
	}))
	mux.HandleFunc("POST /api/quit", localOnly(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]bool{"ok": true})
		go func() { time.Sleep(200 * time.Millisecond); a.Quit() }()
	}))

	return securityHeaders(mux)
}

func (a *App) handleCACert(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-x509-ca-cert")
	w.Header().Set("Content-Disposition", `attachment; filename="iOSScreenShare-LocalCA.cer"`)
	_, _ = w.Write(a.ca.CertDER)
}

// handleICE lists the STUN/TURN servers a client can use on the path it came by.
func (a *App) handleICE(w http.ResponseWriter, r *http.Request) {
	if !a.hub.IsCurrentRoom(r.URL.Query().Get("room")) {
		http.Error(w, "unknown session", http.StatusForbidden)
		return
	}
	servers := []ICEServer{{URLs: []string{"stun:stun.l.google.com:19302", "stun:stun.cloudflare.com:3478"}}}
	switch {
	case isLocalUI(r):
		// The PC viewer needs no relay: the remote side's relay candidate is enough.
	case r.Header.Get("Cf-Connecting-Ip") != "":
		servers = append(servers, a.relay.ICEServers("")...) // via internet tunnel
		servers = append(servers, a.cfturn.ICEServers()...)
	default:
		if host, _, err := net.SplitHostPort(r.Host); err == nil && net.ParseIP(host) != nil {
			servers = append(servers, a.relay.ICEServers(host)...) // LAN / USB hotspot
		}
	}
	servers = append(servers, a.cfg.ICEServers...)
	writeJSON(w, map[string]any{"iceServers": servers})
}

func handleQR(w http.ResponseWriter, r *http.Request) {
	png, err := qrcode.Encode(r.URL.Query().Get("text"), qrcode.Medium, 320)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(png)
}

type lanAddr struct {
	Iface  string `json:"iface"`
	IP     string `json:"ip"`
	URL    string `json:"url"`
	IPhone bool   `json:"iphone"`
	PCSpot bool   `json:"pcHotspot"`
}

func (a *App) handleStatus(w http.ResponseWriter, r *http.Request) {
	room := a.hub.CurrentRoom()
	var addrs []lanAddr
	for _, ia := range localIPv4s() {
		addrs = append(addrs, lanAddr{
			Iface:  ia.iface,
			IP:     ia.ip.String(),
			URL:    fmt.Sprintf("https://%s:%d/s#%s", ia.ip, httpsPort, room),
			IPhone: isIPhoneHotspot(ia.ip),
			PCSpot: isWindowsHotspot(ia.ip),
		})
	}
	ts := a.tunnel.Status()
	var inetURL, inetWatch string
	if ts.URL != "" {
		inetURL = ts.URL + "/s#" + room
		inetWatch = ts.URL + "/w#" + room
	}
	sender, viewers := a.hub.Presence()
	writeJSON(w, map[string]any{
		"version":     version,
		"room":        room,
		"lan":         addrs,
		"httpPort":    httpPort,
		"httpsPort":   httpsPort,
		"tunnel":      ts,
		"relay":       a.relay.Status(),
		"cloudTurn":   a.cfturn != nil,
		"internetURL": inetURL,
		"watchURL":    inetWatch,
		"sender":      sender,
		"viewers":     viewers,
	})
}

// localOnly admits only the Windows UI. The custom header on POST forces a CORS
// preflight, blocking cross-site requests from other pages.
func localOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !isLocalUI(r) || (r.Method == http.MethodPost && r.Header.Get("X-App") != "1") {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		h(w, r)
	}
}

// isLocalUI reports whether the request comes from the Windows UI itself
// (loopback, addressed to the loopback host, and not proxied through the tunnel).
func isLocalUI(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return false
	}
	if r.Header.Get("Cf-Connecting-Ip") != "" || r.Header.Get("X-Forwarded-For") != "" {
		return false
	}
	h := r.Host
	return h == fmt.Sprintf("127.0.0.1:%d", httpPort) || h == fmt.Sprintf("localhost:%d", httpPort)
}

func securityHeaders(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; media-src 'self' blob:; connect-src 'self' ws: wss:; style-src 'self'; script-src 'self'")
		h.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

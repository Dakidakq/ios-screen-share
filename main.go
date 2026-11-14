// iOS Screen Share — Windows receiver.
//
// One executable that:
//   - serves the iPhone share page (Safari + getDisplayMedia) over HTTPS on the LAN / USB hotspot link,
//   - relays WebRTC signaling over WebSocket (media itself is peer-to-peer),
//   - optionally exposes itself through a Cloudflare quick tunnel for internet sharing,
//   - opens the viewer UI in an Edge app window.
package main

import (
	"context"
	"crypto/tls"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

//go:embed web
var webFS embed.FS

const (
	httpPort  = 47080
	httpsPort = 47443
)

type App struct {
	dataDir string
	hub     *Hub
	ca      *CA
	tunnel  *Tunnel
	relay   *Relay
	cfturn  *CloudflareTURN
	cfg     Config
	quit    chan struct{}
}

type Config struct {
	// Optional TURN/STUN servers for internet sessions behind strict NATs.
	ICEServers []ICEServer `json:"iceServers"`
	// Optional "host" or "host:port" of a manual router port forward to TURN
	// port 47478 (UDP+TCP). Leave empty to use UPnP automatically.
	TurnPublicHost string `json:"turnPublicHost"`
	// Optional Cloudflare Realtime TURN key (dash.cloudflare.com > Realtime > TURN).
	// Lets an iPhone on mobile data connect when the router has no UPnP.
	CloudflareTurnKeyID string `json:"cloudflareTurnKeyId"`
	CloudflareTurnToken string `json:"cloudflareTurnToken"`
}

type ICEServer struct {
	URLs       any    `json:"urls"`
	Username   string `json:"username,omitempty"`
	Credential string `json:"credential,omitempty"`
}

func main() {
	dataDir := filepath.Join(os.Getenv("APPDATA"), "iOSScreenShare")
	if os.Getenv("APPDATA") == "" {
		dataDir = filepath.Join(".", "data")
	}
	_ = os.MkdirAll(dataDir, 0o700)
	if f, err := os.OpenFile(filepath.Join(dataDir, "app.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
		log.SetOutput(f)
		defer f.Close()
	}

	localURL := fmt.Sprintf("http://127.0.0.1:%d/", httpPort)

	httpLn, err := net.Listen("tcp", fmt.Sprintf(":%d", httpPort))
	if err != nil {
		// Already running: just bring up another window.
		log.Printf("port %d busy, assuming running instance: %v", httpPort, err)
		openBrowser(localURL, dataDir, false)
		return
	}

	ca, err := LoadOrCreateCA(dataDir)
	if err != nil {
		fatal("certificate setup failed: " + err.Error())
	}

	app := &App{
		dataDir: dataDir,
		hub:     NewHub(),
		ca:      ca,
		tunnel:  NewTunnel(dataDir, fmt.Sprintf("http://127.0.0.1:%d", httpPort)),
		quit:    make(chan struct{}),
	}
	app.loadConfig()
	app.relay = StartRelay(app.cfg.TurnPublicHost)
	app.cfturn = NewCloudflareTURN(app.cfg.CloudflareTurnKeyID, app.cfg.CloudflareTurnToken)

	handler := app.routes()

	httpSrv := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := httpSrv.Serve(httpLn); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("http: %v", err)
		}
	}()

	httpsSrv := &http.Server{
		Addr:              fmt.Sprintf(":%d", httpsPort),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		TLSConfig: &tls.Config{
			MinVersion:     tls.VersionTLS12,
			GetCertificate: ca.GetCertificate,
		},
	}
	go func() {
		if err := httpsSrv.ListenAndServeTLS("", ""); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("https: %v", err)
		}
	}()

	log.Printf("started; ui=%s", localURL)
	go func() {
		if os.Getenv("ISS_NO_UI") == "1" { // headless (tests)
			return
		}
		if openBrowser(localURL, dataDir, true) {
			// App window closed -> exit.
			app.Quit()
		}
	}()

	<-app.quit
	app.tunnel.Stop()
	app.relay.Close()
	app.hub.CloseAll()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
	_ = httpsSrv.Shutdown(ctx)
	log.Printf("stopped")
}

func (a *App) Quit() {
	select {
	case <-a.quit:
	default:
		close(a.quit)
	}
}

func (a *App) loadConfig() {
	p := filepath.Join(a.dataDir, "config.json")
	b, err := os.ReadFile(p)
	if err != nil {
		example, _ := json.MarshalIndent(Config{ICEServers: []ICEServer{}}, "", "  ")
		_ = os.WriteFile(p, example, 0o600)
		return
	}
	if err := json.Unmarshal(b, &a.cfg); err != nil {
		log.Printf("config.json: %v", err)
	}
}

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
	mux.HandleFunc("GET /ca.cer", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-x509-ca-cert")
		w.Header().Set("Content-Disposition", `attachment; filename="iOSScreenShare-LocalCA.cer"`)
		_, _ = w.Write(a.ca.CertDER)
	})
	mux.HandleFunc("GET /ice", func(w http.ResponseWriter, r *http.Request) {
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
	})
	mux.HandleFunc("GET /ws", a.hub.ServeWS)

	// Local-only control API (the Windows app UI).
	api := func(method string, h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !isLocalUI(r) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			// Custom header forces a CORS preflight, blocking cross-site requests from other pages.
			if method == http.MethodPost && r.Header.Get("X-App") != "1" {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("GET /api/status", api(http.MethodGet, a.handleStatus))
	mux.HandleFunc("GET /api/qr", api(http.MethodGet, func(w http.ResponseWriter, r *http.Request) {
		png, err := qrcode.Encode(r.URL.Query().Get("text"), qrcode.Medium, 320)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(png)
	}))
	mux.HandleFunc("POST /api/session/new", api(http.MethodPost, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"room": a.hub.NewSession()})
	}))
	mux.HandleFunc("POST /api/tunnel/start", api(http.MethodPost, func(w http.ResponseWriter, r *http.Request) {
		a.tunnel.Start()
		a.relay.MapUPnP()
		writeJSON(w, a.tunnel.Status())
	}))
	mux.HandleFunc("POST /api/tunnel/stop", api(http.MethodPost, func(w http.ResponseWriter, r *http.Request) {
		a.tunnel.Stop()
		writeJSON(w, a.tunnel.Status())
	}))
	mux.HandleFunc("POST /api/quit", api(http.MethodPost, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]bool{"ok": true})
		go func() { time.Sleep(200 * time.Millisecond); a.Quit() }()
	}))

	return securityHeaders(mux)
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

type ifaceIP struct {
	iface string
	ip    net.IP
}

func localIPv4s() []ifaceIP {
	var out []ifaceIP
	ifs, _ := net.Interfaces()
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		lname := strings.ToLower(ifc.Name)
		if strings.Contains(lname, "vethernet") || strings.Contains(lname, "virtualbox") || strings.Contains(lname, "vmware") || isVirtualMAC(ifc.HardwareAddr) {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, ad := range addrs {
			ipn, ok := ad.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipn.IP.To4()
			if ip4 == nil || ip4.IsLinkLocalUnicast() {
				continue
			}
			out = append(out, ifaceIP{iface: ifc.Name, ip: ip4})
		}
	}
	// Most direct link first: iPhone hotspot (USB), then this PC's own
	// Windows Mobile Hotspot (works on networks with client isolation).
	sort.SliceStable(out, func(i, j int) bool { return linkRank(out[i].ip) < linkRank(out[j].ip) })
	return out
}

// isVirtualMAC skips VM host adapters (VirtualBox, VMware, Hyper-V, WSL) that
// an iPhone can never reach.
func isVirtualMAC(mac net.HardwareAddr) bool {
	if len(mac) < 3 {
		return false
	}
	p := fmt.Sprintf("%02x:%02x:%02x", mac[0], mac[1], mac[2])
	switch p {
	case "0a:00:27", "08:00:27", "00:50:56", "00:0c:29", "00:05:69", "00:1c:14", "00:15:5d":
		return true
	}
	return false
}

func linkRank(ip net.IP) int {
	switch {
	case isIPhoneHotspot(ip):
		return 0
	case isWindowsHotspot(ip):
		return 1
	}
	return 2
}

// Windows Mobile Hotspot always uses 192.168.137.1/24 on the PC side.
func isWindowsHotspot(ip net.IP) bool {
	_, n, _ := net.ParseCIDR("192.168.137.0/24")
	return n.Contains(ip)
}

// iPhone Personal Hotspot (USB, Wi-Fi or Bluetooth) always uses 172.20.10.0/28.
func isIPhoneHotspot(ip net.IP) bool {
	_, n, _ := net.ParseCIDR("172.20.10.0/28")
	return n.Contains(ip)
}

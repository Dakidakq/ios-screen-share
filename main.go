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
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
)

// version is reported by /api/status, so a newer exe can replace a running older one.
const version = "1.0.2"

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

	headless := os.Getenv("ISS_NO_UI") == "1" // no window (tests)
	localURL := fmt.Sprintf("http://127.0.0.1:%d/", httpPort)

	httpLn, err := net.Listen("tcp", fmt.Sprintf(":%d", httpPort))
	if err != nil && replaceOldInstance(localURL) {
		for i := 0; i < 40 && err != nil; i++ {
			time.Sleep(200 * time.Millisecond)
			httpLn, err = net.Listen("tcp", fmt.Sprintf(":%d", httpPort))
		}
	}
	if err != nil {
		// Already running: just bring up another window.
		log.Printf("port %d busy, assuming running instance: %v", httpPort, err)
		if !headless {
			openBrowser(localURL, dataDir, false, nil)
		}
		return
	}

	httpsLn, err := net.Listen("tcp", fmt.Sprintf(":%d", httpsPort))
	for i := 0; i < 10 && err != nil; i++ { // an old instance may still be closing
		time.Sleep(200 * time.Millisecond)
		httpsLn, err = net.Listen("tcp", fmt.Sprintf(":%d", httpsPort))
	}
	if err != nil {
		fatal(fmt.Sprintf("Port %d is used by another program, so the iPhone cannot connect. Close that program and try again.", httpsPort))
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
	app.cfg = loadConfig(dataDir)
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
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		TLSConfig: &tls.Config{
			MinVersion:     tls.VersionTLS12,
			GetCertificate: ca.GetCertificate,
		},
	}
	go func() {
		if err := httpsSrv.ServeTLS(httpsLn, "", ""); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("https: %v", err)
		}
	}()

	log.Printf("started %s; ui=%s", version, localURL)
	var window atomic.Pointer[os.Process]
	windowClosed := make(chan struct{})
	go func() {
		defer close(windowClosed)
		if headless {
			return
		}
		if openBrowser(localURL, dataDir, true, func(p *os.Process) { window.Store(p) }) {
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
	if p := window.Load(); p != nil {
		select { // do not leave a dead window behind
		case <-windowClosed:
		case <-time.After(time.Second):
			_ = p.Kill()
		}
	}
	log.Printf("stopped")
}

// replaceOldInstance asks a running instance of another version to quit, so that
// starting a new exe does not just open the old one's window. It leaves the
// instance alone while an iPhone is sharing.
func replaceOldInstance(base string) bool {
	cl := &http.Client{Timeout: 3 * time.Second}
	resp, err := cl.Get(base + "api/status")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var st struct {
		Version string `json:"version"`
		Room    string `json:"room"`
		Sender  bool   `json:"sender"`
	}
	if json.NewDecoder(resp.Body).Decode(&st) != nil || st.Room == "" || st.Version == version || st.Sender {
		return false
	}
	req, err := http.NewRequest(http.MethodPost, base+"api/quit", nil)
	if err != nil {
		return false
	}
	req.Header.Set("X-App", "1")
	r, err := cl.Do(req)
	if err != nil {
		return false
	}
	_ = r.Body.Close()
	log.Printf("replacing running version %q", st.Version)
	return r.StatusCode == http.StatusOK
}

func (a *App) Quit() {
	select {
	case <-a.quit:
	default:
		close(a.quit)
	}
}

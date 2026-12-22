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
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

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

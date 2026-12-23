package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sync"
	"time"
)

// Tunnel runs a Cloudflare quick tunnel (cloudflared) that gives this PC a
// public HTTPS URL. No account is needed. Media still flows peer-to-peer via
// WebRTC; only the page and signaling go through the tunnel.
type Tunnel struct {
	dataDir string
	target  string

	mu    sync.Mutex
	state string // idle | downloading | starting | running | error
	url   string
	err   string
	cmd   *exec.Cmd

	cancel context.CancelFunc // ends the current run; called with mu held
}

type TunnelStatus struct {
	State string `json:"state"`
	URL   string `json:"url,omitempty"`
	Error string `json:"error,omitempty"`
}

const cloudflaredURL = "https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-windows-amd64.exe"

var tunnelURLRe = regexp.MustCompile(`https://[a-z0-9-]+\.trycloudflare\.com`)

// findTunnelURL returns the public URL in a cloudflared log line. Error lines
// mention the api host, which is not a tunnel.
func findTunnelURL(line string) string {
	for _, u := range tunnelURLRe.FindAllString(line, -1) {
		if u != "https://api.trycloudflare.com" {
			return u
		}
	}
	return ""
}

func NewTunnel(dataDir, target string) *Tunnel {
	return &Tunnel{dataDir: dataDir, target: target, state: "idle"}
}

func (t *Tunnel) Status() TunnelStatus {
	t.mu.Lock()
	defer t.mu.Unlock()
	return TunnelStatus{State: t.state, URL: t.url, Error: t.err}
}

// set updates the state unless this run was stopped. It reports whether the run
// is still the current one.
func (t *Tunnel) set(ctx context.Context, state, url, err string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if ctx.Err() != nil {
		return false
	}
	t.state, t.url, t.err = state, url, err
	return true
}

func (t *Tunnel) Start() {
	t.mu.Lock()
	if t.state == "downloading" || t.state == "starting" || t.state == "running" {
		t.mu.Unlock()
		return
	}
	t.state, t.url, t.err = "starting", "", ""
	var ctx context.Context
	ctx, t.cancel = context.WithCancel(context.Background())
	t.mu.Unlock()
	go t.run(ctx)
}

func (t *Tunnel) Stop() {
	t.mu.Lock()
	if t.cancel != nil {
		t.cancel()
		t.cancel = nil
	}
	cmd := t.cmd
	t.cmd = nil
	t.state, t.url, t.err = "idle", "", ""
	t.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

func (t *Tunnel) binary(ctx context.Context) (string, error) {
	exe, _ := os.Executable()
	for _, p := range []string{
		filepath.Join(filepath.Dir(exe), "cloudflared.exe"),
		filepath.Join(t.dataDir, "cloudflared.exe"),
	} {
		if st, err := os.Stat(p); err == nil && st.Size() > 1<<20 {
			return p, nil
		}
	}
	if p, err := exec.LookPath("cloudflared"); err == nil {
		return p, nil
	}
	if !t.set(ctx, "downloading", "", "") {
		return "", ctx.Err()
	}
	dst := filepath.Join(t.dataDir, "cloudflared.exe")
	cl := &http.Client{Timeout: 5 * time.Minute}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cloudflaredURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := cl.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download cloudflared: HTTP %d", resp.StatusCode)
	}
	f, err := os.CreateTemp(t.dataDir, "cloudflared-*.part")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name()) // no-op after the rename
	_, err = io.Copy(f, resp.Body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	if err := os.Rename(f.Name(), dst); err != nil {
		return "", err
	}
	return dst, nil
}

func (t *Tunnel) run(ctx context.Context) {
	bin, err := t.binary(ctx)
	if err != nil {
		if t.set(ctx, "error", "", err.Error()) {
			log.Printf("tunnel: %v", err)
		}
		return
	}
	if !t.set(ctx, "starting", "", "") { // stopped while downloading
		return
	}
	cmd := exec.Command(bin, "tunnel", "--no-autoupdate", "--url", t.target)
	hideWindow(cmd)
	stderr, _ := cmd.StderrPipe()
	cmd.Stdout = cmd.Stderr
	if err := cmd.Start(); err != nil {
		t.set(ctx, "error", "", err.Error())
		return
	}
	t.mu.Lock()
	if ctx.Err() != nil { // stopped while launching
		t.mu.Unlock()
		_ = cmd.Process.Kill()
		return
	}
	t.cmd = cmd
	t.mu.Unlock()

	sc := bufio.NewScanner(stderr)
	for sc.Scan() {
		line := sc.Text()
		if u := findTunnelURL(line); u != "" {
			t.mu.Lock()
			if t.cmd == cmd {
				t.state, t.url = "running", u
			}
			t.mu.Unlock()
			log.Printf("tunnel: %s", u)
		}
	}
	_ = cmd.Wait()
	t.mu.Lock()
	if t.cmd == cmd {
		t.cmd = nil
		t.state, t.url, t.err = "error", "", "cloudflared exited"
	}
	t.mu.Unlock()
}

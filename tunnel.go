package main

import (
	"bufio"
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
}

type TunnelStatus struct {
	State string `json:"state"`
	URL   string `json:"url,omitempty"`
	Error string `json:"error,omitempty"`
}

const cloudflaredURL = "https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-windows-amd64.exe"

var tunnelURLRe = regexp.MustCompile(`https://[a-z0-9-]+\.trycloudflare\.com`)

func NewTunnel(dataDir, target string) *Tunnel {
	return &Tunnel{dataDir: dataDir, target: target, state: "idle"}
}

func (t *Tunnel) Status() TunnelStatus {
	t.mu.Lock()
	defer t.mu.Unlock()
	return TunnelStatus{State: t.state, URL: t.url, Error: t.err}
}

func (t *Tunnel) set(state, url, err string) {
	t.mu.Lock()
	t.state, t.url, t.err = state, url, err
	t.mu.Unlock()
}

func (t *Tunnel) Start() {
	t.mu.Lock()
	if t.state == "downloading" || t.state == "starting" || t.state == "running" {
		t.mu.Unlock()
		return
	}
	t.state, t.url, t.err = "starting", "", ""
	t.mu.Unlock()
	go t.run()
}

func (t *Tunnel) Stop() {
	t.mu.Lock()
	cmd := t.cmd
	t.cmd = nil
	t.state, t.url, t.err = "idle", "", ""
	t.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

func (t *Tunnel) binary() (string, error) {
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
	t.set("downloading", "", "")
	dst := filepath.Join(t.dataDir, "cloudflared.exe")
	cl := &http.Client{Timeout: 5 * time.Minute}
	resp, err := cl.Get(cloudflaredURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download cloudflared: HTTP %d", resp.StatusCode)
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		return "", err
	}
	f.Close()
	if err := os.Rename(tmp, dst); err != nil {
		return "", err
	}
	return dst, nil
}

func (t *Tunnel) run() {
	bin, err := t.binary()
	if err != nil {
		log.Printf("tunnel: %v", err)
		t.set("error", "", err.Error())
		return
	}
	t.set("starting", "", "")
	cmd := exec.Command(bin, "tunnel", "--no-autoupdate", "--url", t.target)
	hideWindow(cmd)
	stderr, _ := cmd.StderrPipe()
	cmd.Stdout = cmd.Stderr
	if err := cmd.Start(); err != nil {
		t.set("error", "", err.Error())
		return
	}
	t.mu.Lock()
	if t.state != "starting" { // stopped while launching
		t.mu.Unlock()
		_ = cmd.Process.Kill()
		return
	}
	t.cmd = cmd
	t.mu.Unlock()

	sc := bufio.NewScanner(stderr)
	for sc.Scan() {
		line := sc.Text()
		if u := tunnelURLRe.FindString(line); u != "" {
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

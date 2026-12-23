package main

import (
	"context"
	"testing"
)

func TestFindTunnelURL(t *testing.T) {
	for line, want := range map[string]string{
		`INF |  https://blue-cat-tree.trycloudflare.com  |`:                           "https://blue-cat-tree.trycloudflare.com",
		`failed to request quick Tunnel: Post "https://api.trycloudflare.com/tunnel"`: "",
		`INF Starting tunnel`: "",
	} {
		if got := findTunnelURL(line); got != want {
			t.Errorf("%q: got %q, want %q", line, got, want)
		}
	}
}

// A run that was stopped (for example during the download) must not change the
// state any more, or the tunnel would go online after the user pressed Stop.
func TestStoppedRunCannotRestartTunnel(t *testing.T) {
	tn := NewTunnel(t.TempDir(), "http://127.0.0.1:1")
	ctx, cancel := context.WithCancel(context.Background())
	tn.cancel, tn.state = cancel, "downloading"
	tn.Stop()
	if tn.set(ctx, "starting", "", "") {
		t.Fatal("stopped run is still current")
	}
	if s := tn.Status().State; s != "idle" {
		t.Fatalf("state %q after Stop", s)
	}
}

func TestUnmapUPnPRemovesMapping(t *testing.T) {
	removed := 0
	r := &Relay{upnp: "mapped", publicIP: "203.0.113.5", pubPort: turnPort, wanted: true, unmap: func() { removed++ }}
	r.UnmapUPnP()
	r.UnmapUPnP()
	if st := r.Status(); removed != 1 || st.UPnP != "idle" || st.Public != "" {
		t.Fatalf("removed %d times, status %+v", removed, st)
	}
}

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func startHub(t *testing.T) (*Hub, string) {
	t.Helper()
	h := NewHub()
	srv := httptest.NewServer(http.HandlerFunc(h.ServeWS))
	t.Cleanup(func() { h.CloseAll(); srv.Close() })
	return h, "ws" + strings.TrimPrefix(srv.URL, "http")
}

type peer struct {
	t    *testing.T
	conn *websocket.Conn
	id   string
}

func dial(t *testing.T, base, room, role string) (*peer, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, base+"?room="+room+"&role="+role, nil)
	if err != nil {
		return nil, err
	}
	p := &peer{t: t, conn: conn}
	t.Cleanup(func() { _ = conn.CloseNow() })
	w := p.expect("welcome")
	p.id = w.To
	return p, nil
}

func (p *peer) next() (msg, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, b, err := p.conn.Read(ctx)
	if err != nil {
		return msg{}, err
	}
	var m msg
	return m, json.Unmarshal(b, &m)
}

func (p *peer) expect(kind string) msg {
	p.t.Helper()
	for {
		m, err := p.next()
		if err != nil {
			p.t.Fatalf("waiting for %q: %v", kind, err)
		}
		if m.Type == kind {
			return m
		}
	}
}

func (p *peer) signal(to, data string) {
	p.t.Helper()
	b, _ := json.Marshal(msg{Type: "signal", To: to, Data: json.RawMessage(data)})
	if err := p.conn.Write(context.Background(), websocket.MessageText, b); err != nil {
		p.t.Fatal(err)
	}
}

func TestRejectsWrongRoomAndRole(t *testing.T) {
	h, base := startHub(t)
	if _, err := dial(t, base, "nope", "viewer"); err == nil {
		t.Fatal("unknown room accepted")
	}
	if _, err := dial(t, base, h.CurrentRoom(), "admin"); err == nil {
		t.Fatal("unknown role accepted")
	}
}

func TestSignalsFlowBetweenSenderAndViewer(t *testing.T) {
	h, base := startHub(t)
	room := h.CurrentRoom()
	sender, err := dial(t, base, room, "sender")
	if err != nil {
		t.Fatal(err)
	}
	viewer, err := dial(t, base, room, "viewer")
	if err != nil {
		t.Fatal(err)
	}
	viewer.expect("sender-joined")
	joined := sender.expect("viewer-joined")
	if joined.From != viewer.id {
		t.Fatalf("viewer-joined from %q, want %q", joined.From, viewer.id)
	}

	sender.signal(viewer.id, `{"sdp":"offer"}`)
	got := viewer.expect("signal")
	if got.From != sender.id || string(got.Data) != `{"sdp":"offer"}` {
		t.Fatalf("viewer got %+v", got)
	}
	viewer.signal("", `{"sdp":"answer"}`)
	if got := sender.expect("signal"); got.From != viewer.id {
		t.Fatalf("sender got %+v", got)
	}
	if s, n := h.Presence(); !s || n != 1 {
		t.Fatalf("presence = %v, %d", s, n)
	}
}

func TestViewerCannotReachAnotherViewer(t *testing.T) {
	h, base := startHub(t)
	room := h.CurrentRoom()
	if _, err := dial(t, base, room, "sender"); err != nil {
		t.Fatal(err)
	}
	a, _ := dial(t, base, room, "viewer")
	b, _ := dial(t, base, room, "viewer")
	a.expect("sender-joined")
	b.expect("sender-joined")
	a.signal(b.id, `{"x":1}`) // goes to the sender, never to b
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	if _, data, err := b.conn.Read(ctx); err == nil {
		t.Fatalf("viewer b received %s", data)
	}
}

func TestViewerLimit(t *testing.T) {
	h, base := startHub(t)
	room := h.CurrentRoom()
	for i := 0; i < maxViewers; i++ {
		if _, err := dial(t, base, room, "viewer"); err != nil {
			t.Fatalf("viewer %d: %v", i, err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, base+"?room="+room+"&role=viewer", nil)
	if err != nil {
		return // refused at the handshake
	}
	defer conn.CloseNow()
	_, _, err = conn.Read(ctx)
	if websocket.CloseStatus(err) != websocket.StatusPolicyViolation {
		t.Fatalf("viewer over the limit: %v", err)
	}
	if _, n := h.Presence(); n != maxViewers {
		t.Fatalf("%d viewers, want %d", n, maxViewers)
	}
}

func TestNewSessionClosesOldRoom(t *testing.T) {
	h, base := startHub(t)
	old := h.CurrentRoom()
	viewer, err := dial(t, base, old, "viewer")
	if err != nil {
		t.Fatal(err)
	}
	room := h.NewSession()
	if room == old || !h.IsCurrentRoom(room) || h.IsCurrentRoom(old) {
		t.Fatal("new session kept the old room")
	}
	viewer.expect("room-closed")
	if _, err := dial(t, base, old, "viewer"); err == nil {
		t.Fatal("old link still works")
	}
}

func TestRandIDAlphabet(t *testing.T) {
	id := randID(64)
	if len(id) != 64 {
		t.Fatalf("len %d", len(id))
	}
	for _, c := range id {
		if !strings.ContainsRune(idAlphabet, c) {
			t.Fatalf("unexpected %q", c)
		}
	}
}

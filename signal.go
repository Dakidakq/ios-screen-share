package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// Hub relays WebRTC signaling between one sender (iPhone) and up to maxViewers
// viewers inside the single active session room. Only the current room is
// joinable; starting a new session kicks everyone out of the old one.
type Hub struct {
	mu      sync.Mutex
	room    string
	sender  *client
	viewers map[string]*client
}

const maxViewers = 8

type client struct {
	id   string
	role string
	room string
	out  chan []byte
	conn *websocket.Conn
	once sync.Once
}

func (c *client) send(v any) {
	b, _ := json.Marshal(v)
	defer func() { _ = recover() }() // channel may already be closed
	select {
	case c.out <- b:
	default: // slow client; drop
	}
}

func (c *client) close(reason string) {
	c.once.Do(func() {
		close(c.out)
		_ = c.conn.Close(websocket.StatusNormalClosure, reason)
	})
}

type msg struct {
	Type string          `json:"type"`
	To   string          `json:"to,omitempty"`
	From string          `json:"from,omitempty"`
	Data json.RawMessage `json:"data,omitempty"`
}

func NewHub() *Hub {
	return &Hub{room: randID(12), viewers: map[string]*client{}}
}

func (h *Hub) CurrentRoom() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.room
}

func (h *Hub) IsCurrentRoom(r string) bool { return r != "" && r == h.CurrentRoom() }

func (h *Hub) Presence() (bool, int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.sender != nil, len(h.viewers)
}

// NewSession ends the current session and creates a fresh room ID, so old
// links stop working.
func (h *Hub) NewSession() string {
	h.mu.Lock()
	old := h.allLocked()
	h.room = randID(12)
	h.sender = nil
	h.viewers = map[string]*client{}
	room := h.room
	h.mu.Unlock()
	for _, c := range old {
		c.send(msg{Type: "room-closed"})
		go func(c *client) { time.Sleep(300 * time.Millisecond); c.close("session ended") }(c)
	}
	return room
}

func (h *Hub) CloseAll() {
	h.mu.Lock()
	all := h.allLocked()
	h.mu.Unlock()
	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		for _, c := range all {
			wg.Add(1)
			go func(c *client) { defer wg.Done(); c.close("shutdown") }(c)
		}
		wg.Wait()
	}()
	select { // an unresponsive peer must not hold up the exit
	case <-done:
	case <-time.After(time.Second):
	}
}

func (h *Hub) allLocked() []*client {
	var all []*client
	if h.sender != nil {
		all = append(all, h.sender)
	}
	for _, v := range h.viewers {
		all = append(all, v)
	}
	return all
}

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	room := r.URL.Query().Get("room")
	role := r.URL.Query().Get("role")
	if role != "sender" && role != "viewer" {
		http.Error(w, "bad role", http.StatusBadRequest)
		return
	}
	if !h.IsCurrentRoom(room) {
		http.Error(w, "unknown or expired session", http.StatusForbidden)
		return
	}
	conn, err := websocket.Accept(w, r, nil) // same-origin check by default
	if err != nil {
		return
	}
	conn.SetReadLimit(64 << 10)
	c := &client{id: randID(8), role: role, room: room, out: make(chan []byte, 64), conn: conn}

	if !h.join(c) {
		_ = conn.Close(websocket.StatusPolicyViolation, "session full or expired")
		return
	}
	defer h.leave(c)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go func() {
		defer cancel()
		for b := range c.out {
			wctx, wc := context.WithTimeout(ctx, 10*time.Second)
			err := conn.Write(wctx, websocket.MessageText, b)
			wc()
			if err != nil {
				return
			}
		}
	}()

	for {
		_, b, err := conn.Read(ctx)
		if err != nil {
			return
		}
		var m msg
		if json.Unmarshal(b, &m) != nil {
			continue
		}
		if m.Type != "signal" {
			continue // pings etc.
		}
		h.relay(c, m)
	}
}

func (h *Hub) join(c *client) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c.room != h.room {
		return false
	}
	c.send(msg{Type: "welcome", To: c.id})
	switch c.role {
	case "sender":
		if old := h.sender; old != nil {
			old.send(msg{Type: "replaced"})
			go old.close("replaced by another sender")
		}
		h.sender = c
		for id, v := range h.viewers {
			v.send(msg{Type: "sender-joined"})
			c.send(msg{Type: "viewer-joined", From: id})
		}
	case "viewer":
		if len(h.viewers) >= maxViewers {
			return false
		}
		h.viewers[c.id] = c
		if h.sender != nil {
			c.send(msg{Type: "sender-joined"})
			h.sender.send(msg{Type: "viewer-joined", From: c.id})
		}
	}
	log.Printf("join %s %s room=%s", c.role, c.id, c.room)
	return true
}

func (h *Hub) leave(c *client) {
	h.mu.Lock()
	if c.room == h.room {
		switch c.role {
		case "sender":
			if h.sender == c {
				h.sender = nil
				for _, v := range h.viewers {
					v.send(msg{Type: "sender-left"})
				}
			}
		case "viewer":
			if h.viewers[c.id] == c {
				delete(h.viewers, c.id)
				if h.sender != nil {
					h.sender.send(msg{Type: "viewer-left", From: c.id})
				}
			}
		}
	}
	h.mu.Unlock()
	c.close("bye")
	log.Printf("leave %s %s", c.role, c.id)
}

func (h *Hub) relay(from *client, m msg) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if from.room != h.room {
		return
	}
	var to *client
	if from.role == "viewer" {
		if h.sender == from {
			return
		}
		to = h.sender // viewers may only talk to the sender
	} else if h.sender == from {
		to = h.viewers[m.To]
	}
	if to == nil {
		return
	}
	to.send(msg{Type: "signal", From: from.id, Data: m.Data})
}

const idAlphabet = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func randID(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = idAlphabet[int(b[i])%len(idAlphabet)]
	}
	return string(b)
}

package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"sync"

	"github.com/pion/turn/v4"
)

// Relay is a TURN server built into the exe. WebRTC falls back to it when no
// direct path exists: Windows Firewall blocking inbound UDP to the browser,
// Wi-Fi client isolation, or a mobile carrier's NAT. The exe already has a
// firewall allow rule, so the iPhone can always reach it on the LAN / USB
// hotspot link. For internet sessions the port is opened on the router with
// UPnP (or forwarded by hand and set in config.json).
//
// The relay forwards only to this PC's own addresses, so it cannot be abused
// as an open proxy.
const turnPort = 47478

type Relay struct {
	user, pass string
	srv        *turn.Server

	mu       sync.Mutex
	upnp     string // idle | probing | mapped | unavailable
	upnpErr  string
	publicIP string
	pubPort  int
	manual   string // host[:port] from config, overrides UPnP
	unmap    func()
}

type RelayStatus struct {
	UPnP      string `json:"upnp"`
	Error     string `json:"error,omitempty"`
	Public    string `json:"public,omitempty"`
	Listening bool   `json:"listening"`
}

func StartRelay(manualHost string) *Relay {
	r := &Relay{user: "iss", pass: randID(20), upnp: "idle", manual: manualHost}
	realm := "iosscreenshare"
	key := turn.GenerateAuthKey(r.user, realm, r.pass)
	auth := func(username, _ string, _ net.Addr) ([]byte, bool) {
		if username == r.user {
			return key, true
		}
		return nil, false
	}
	gen := &localRelayGen{}
	perm := func(_ net.Addr, peer net.IP) bool { return isOwnIP(peer) }

	udp, err := net.ListenPacket("udp4", fmt.Sprintf("0.0.0.0:%d", turnPort))
	if err != nil {
		log.Printf("turn udp: %v", err)
		return r
	}
	tcp, err := net.Listen("tcp4", fmt.Sprintf("0.0.0.0:%d", turnPort))
	if err != nil {
		log.Printf("turn tcp: %v", err)
		_ = udp.Close()
		return r
	}
	srv, err := turn.NewServer(turn.ServerConfig{
		Realm:             realm,
		AuthHandler:       auth,
		PacketConnConfigs: []turn.PacketConnConfig{{PacketConn: udp, RelayAddressGenerator: gen, PermissionHandler: perm}},
		ListenerConfigs:   []turn.ListenerConfig{{Listener: tcp, RelayAddressGenerator: gen, PermissionHandler: perm}},
	})
	if err != nil {
		log.Printf("turn: %v", err)
		_ = udp.Close()
		_ = tcp.Close()
		return r
	}
	r.srv = srv
	log.Printf("turn listening on :%d", turnPort)
	return r
}

func (r *Relay) Close() {
	r.mu.Lock()
	unmap := r.unmap
	r.unmap = nil
	r.mu.Unlock()
	if unmap != nil {
		unmap()
	}
	if r.srv != nil {
		_ = r.srv.Close()
	}
}

func (r *Relay) Status() RelayStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	st := RelayStatus{UPnP: r.upnp, Error: r.upnpErr, Listening: r.srv != nil}
	if r.manual != "" {
		st.UPnP, st.Public, st.Error = "manual", r.manual, ""
	} else if r.publicIP != "" {
		st.Public = fmt.Sprintf("%s:%d", r.publicIP, r.pubPort)
	}
	return st
}

// ICEServers returns TURN entries for a client that reached us at host
// ("" = came through the internet tunnel).
func (r *Relay) ICEServers(host string) []ICEServer {
	if r.srv == nil {
		return nil
	}
	var hosts []string
	if host != "" {
		hosts = []string{net.JoinHostPort(host, fmt.Sprint(turnPort))}
	} else {
		// Through the tunnel: public mapping (if any), plus LAN addresses in
		// case the iPhone is on the same Wi-Fi / USB hotspot.
		if pub := r.Status().Public; pub != "" {
			if _, _, err := net.SplitHostPort(pub); err != nil {
				pub = net.JoinHostPort(pub, fmt.Sprint(turnPort))
			}
			hosts = append(hosts, pub)
		}
		for _, ia := range localIPv4s() {
			hosts = append(hosts, net.JoinHostPort(ia.ip.String(), fmt.Sprint(turnPort)))
		}
	}
	var urls []string
	for _, hp := range hosts {
		urls = append(urls, "turn:"+hp+"?transport=udp", "turn:"+hp+"?transport=tcp")
	}
	if len(urls) == 0 {
		return nil
	}
	return []ICEServer{{URLs: urls, Username: r.user, Credential: r.pass}}
}

// MapUPnP asks the router to forward the TURN port (UDP+TCP). Runs once per
// internet session start; safe to call repeatedly.
func (r *Relay) MapUPnP() {
	r.mu.Lock()
	if r.srv == nil || r.manual != "" || r.upnp == "probing" || r.upnp == "mapped" {
		r.mu.Unlock()
		return
	}
	r.upnp, r.upnpErr = "probing", ""
	r.mu.Unlock()

	go func() {
		ip, port, unmap, err := upnpMap(turnPort)
		r.mu.Lock()
		defer r.mu.Unlock()
		if err != nil {
			r.upnp, r.upnpErr = "unavailable", err.Error()
			log.Printf("upnp: %v", err)
			return
		}
		r.upnp, r.publicIP, r.pubPort, r.unmap = "mapped", ip, port, unmap
		log.Printf("upnp: mapped %s:%d -> :%d", ip, port, turnPort)
	}()
}

// localRelayGen allocates relay sockets on all interfaces and advertises this
// PC's primary LAN address (the viewer runs on this PC, so any local IP works).
type localRelayGen struct{}

func (localRelayGen) Validate() error { return nil }

func (localRelayGen) AllocatePacketConn(network string, requestedPort int) (net.PacketConn, net.Addr, error) {
	conn, err := net.ListenPacket("udp4", fmt.Sprintf("0.0.0.0:%d", requestedPort))
	if err != nil {
		return nil, nil, err
	}
	ip := net.IPv4(127, 0, 0, 1)
	if ips := localIPv4s(); len(ips) > 0 {
		ip = ips[len(ips)-1].ip // prefer a non-hotspot address when both exist; any local IP works
	}
	return conn, &net.UDPAddr{IP: ip, Port: conn.LocalAddr().(*net.UDPAddr).Port}, nil
}

func (localRelayGen) AllocateConn(string, int) (net.Conn, net.Addr, error) {
	return nil, nil, errors.New("TCP relay allocation not supported")
}

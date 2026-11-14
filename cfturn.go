package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// CloudflareTURN mints short-lived TURN credentials from a Cloudflare Realtime
// TURN key (free tier). Needed only when the iPhone is on mobile data and the
// router has no UPnP / port forward. The long-term key stays on this PC.
type CloudflareTURN struct {
	keyID, token string

	mu      sync.Mutex
	servers []ICEServer
	expires time.Time
}

const cfTTL = 24 * time.Hour

func NewCloudflareTURN(keyID, token string) *CloudflareTURN {
	if keyID == "" || token == "" {
		return nil
	}
	return &CloudflareTURN{keyID: keyID, token: token}
}

func (c *CloudflareTURN) ICEServers() []ICEServer {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Until(c.expires) > time.Hour {
		return c.servers
	}
	servers, err := c.fetch()
	if err != nil {
		log.Printf("cloudflare turn: %v", err)
		return c.servers // stale is better than nothing
	}
	c.servers, c.expires = servers, time.Now().Add(cfTTL)
	return servers
}

func (c *CloudflareTURN) fetch() ([]ICEServer, error) {
	body, _ := json.Marshal(map[string]int{"ttl": int(cfTTL.Seconds())})
	req, _ := http.NewRequest(http.MethodPost,
		"https://rtc.live.cloudflare.com/v1/turn/keys/"+c.keyID+"/credentials/generate-ice-servers", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var out struct {
		ICEServers json.RawMessage `json:"iceServers"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	var raw []struct {
		URLs       any    `json:"urls"`
		Username   string `json:"username"`
		Credential string `json:"credential"`
	}
	if err := json.Unmarshal(out.ICEServers, &raw); err != nil {
		// Older API shape: a single object.
		var one struct {
			URLs       any    `json:"urls"`
			Username   string `json:"username"`
			Credential string `json:"credential"`
		}
		if err := json.Unmarshal(out.ICEServers, &one); err != nil {
			return nil, err
		}
		raw = append(raw, one)
	}
	var servers []ICEServer
	for _, s := range raw {
		urls := filterPort53(s.URLs)
		if len(urls) == 0 {
			continue
		}
		servers = append(servers, ICEServer{URLs: urls, Username: s.Username, Credential: s.Credential})
	}
	return servers, nil
}

// Browsers block port 53; Cloudflare recommends dropping those URLs.
func filterPort53(v any) []string {
	var in []string
	switch t := v.(type) {
	case string:
		in = []string{t}
	case []any:
		for _, x := range t {
			if s, ok := x.(string); ok {
				in = append(in, s)
			}
		}
	}
	var out []string
	for _, u := range in {
		if strings.Contains(u, ":53?") || strings.HasSuffix(u, ":53") {
			continue
		}
		out = append(out, u)
	}
	return out
}

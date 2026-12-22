package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

// Config is config.json in the data directory. All of it is optional.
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

// loadConfig reads config.json, or writes an empty example when there is none.
func loadConfig(dataDir string) (cfg Config) {
	p := filepath.Join(dataDir, "config.json")
	b, err := os.ReadFile(p)
	if err != nil {
		example, _ := json.MarshalIndent(Config{ICEServers: []ICEServer{}}, "", "  ")
		_ = os.WriteFile(p, example, 0o600)
		return cfg
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		log.Printf("config.json: %v", err)
	}
	return cfg
}

# Graph Report - ios-screen-share  (2026-12-23)

## Corpus Check
- 23 files · ~13,021 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 2 file(s) not represented in the graph (top: (none) 1, .css 1)

## Summary
- 273 nodes · 550 edges · 13 communities (10 shown, 3 thin omitted)
- Extraction: 87% EXTRACTED · 13% INFERRED · 0% AMBIGUOUS · INFERRED: 70 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `e521434d`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- .routes
- Tunnel
- tunnel.go
- netaddr.go
- share.js
- CA
- signal_test.go
- Viewer
- Build an iOS 27 Screen Sharing Application
- Hub
- app.js
- github.com/Dakidakq/ios-screen-share

## God Nodes (most connected - your core abstractions)
1. `Hub` - 16 edges
2. `App` - 12 edges
3. `main()` - 12 edges
4. `Tunnel` - 12 edges
5. `Viewer` - 12 edges
6. `Relay` - 11 edges
7. `client` - 10 edges
8. `start()` - 10 edges
9. `Signal` - 9 edges
10. `dial()` - 9 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `fatal()`  [INFERRED]
  main.go → browser_windows.go
- `main()` --calls--> `LoadOrCreateCA()`  [INFERRED]
  main.go → certs.go
- `main()` --calls--> `NewTunnel()`  [INFERRED]
  main.go → tunnel.go
- `StartRelay()` --calls--> `isOwnIP()`  [INFERRED]
  relay.go → netaddr.go
- `startHub()` --calls--> `NewHub()`  [INFERRED]
  signal_test.go → signal.go

## Import Cycles
- None detected.

## Communities (13 total, 3 thin omitted)

### Community 0 - ".routes"
Cohesion: 0.12
Nodes (10): App, lanAddr, Relay, RelayStatus, handleQR(), isLocalUI(), localOnly(), securityHeaders() (+2 more)

### Community 1 - "Tunnel"
Cohesion: 0.16
Nodes (7): hideWindow(), gateway, igdClient, Tunnel, localIPToward(), findGateways(), upnpMap()

### Community 2 - "tunnel.go"
Cohesion: 0.07
Nodes (14): fatal(), openBrowser(), filterPort53(), NewCloudflareTURN(), loadConfig(), CloudflareTURN, Config, ICEServer (+6 more)

### Community 3 - "netaddr.go"
Cohesion: 0.18
Nodes (10): ifaceIP, localRelayGen, inCIDR(), isCGNAT(), isIPhoneHotspot(), isOwnIP(), isVirtualMAC(), isWindowsHotspot() (+2 more)

### Community 4 - "share.js"
Cohesion: 0.18
Nodes (22): DEFAULT_SETTINGS, fetchIce(), QUALITY, applySettings(), checkSupport(), closePeer(), createPeer(), fail() (+14 more)

### Community 5 - "CA"
Cohesion: 0.24
Nodes (3): LoadOrCreateCA(), randSerial(), CA

### Community 6 - "signal_test.go"
Cohesion: 0.17
Nodes (14): msg, peer, dial(), startHub(), TestNewSessionClosesOldRoom(), TestRandIDAlphabet(), TestRejectsWrongRoomAndRole(), TestSignalsFlowBetweenSenderAndViewer() (+6 more)

### Community 7 - "Viewer"
Cohesion: 0.18
Nodes (5): Signal, Viewer, room, text, viewer

### Community 8 - "Build an iOS 27 Screen Sharing Application"
Cohesion: 0.05
Nodes (35): Build, Certificate warning, How it works, How to use it, iOS Screen Share, Limitations, Other, USB works through Personal Hotspot (+27 more)

### Community 10 - "app.js"
Cohesion: 0.36
Nodes (8): poll(), qr(), render(), renderStage(), setImg(), setMode(), settings(), startViewer()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/Dakidakq/ios-screen-share`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 79 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `App` connect `.routes` to `Hub`, `tunnel.go`, `CA`, `Tunnel`?**
  _High betweenness centrality (0.044) - this node is a cross-community bridge._
- **Are the 10 inferred relationships involving `main()` (e.g. with `fatal()` and `openBrowser()`) actually correct?**
  _`main()` has 10 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/Dakidakq/ios-screen-share` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `.routes` be split into smaller, more focused modules?**
  _Cohesion score 0.12258064516129032 - nodes in this community are weakly interconnected._
- **Why does `Hub` connect `Hub` to `.routes`, `tunnel.go`, `CA`, `signal_test.go`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **Should `tunnel.go` be split into smaller, more focused modules?**
  _Cohesion score 0.06654567453115548 - nodes in this community are weakly interconnected._
- **Why does `Tunnel` connect `Tunnel` to `.routes`, `tunnel.go`, `CA`, `signal_test.go`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
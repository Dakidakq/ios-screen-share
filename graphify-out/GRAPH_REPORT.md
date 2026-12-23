# Graph Report - ios-screen-share  (2026-12-23)

## Corpus Check
- 20 files · ~10,475 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 2 file(s) not represented in the graph (top: (none) 1, .css 1)

## Summary
- 240 nodes · 491 edges · 13 communities (10 shown, 3 thin omitted)
- Extraction: 87% EXTRACTED · 13% INFERRED · 0% AMBIGUOUS · INFERRED: 63 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `3eddc0c8`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- .routes
- upnp.go
- tunnel.go
- netaddr.go
- share.js
- certs.go
- signal_test.go
- Viewer
- Build an iOS 27 Screen Sharing Application
- Hub
- localRelayGen
- github.com/Dakidakq/ios-screen-share

## God Nodes (most connected - your core abstractions)
1. `Hub` - 16 edges
2. `App` - 12 edges
3. `Viewer` - 12 edges
4. `main()` - 11 edges
5. `Tunnel` - 11 edges
6. `client` - 10 edges
7. `Relay` - 9 edges
8. `Signal` - 9 edges
9. `start()` - 9 edges
10. `dial()` - 9 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `fatal()`  [INFERRED]
  main.go → browser_windows.go
- `main()` --calls--> `openBrowser()`  [INFERRED]
  main.go → browser_windows.go
- `main()` --calls--> `LoadOrCreateCA()`  [INFERRED]
  main.go → certs.go
- `main()` --calls--> `StartRelay()`  [INFERRED]
  main.go → relay.go
- `main()` --calls--> `NewHub()`  [INFERRED]
  main.go → signal.go

## Import Cycles
- None detected.

## Communities (13 total, 3 thin omitted)

### Community 0 - ".routes"
Cohesion: 0.10
Nodes (11): hideWindow(), App, lanAddr, Relay, RelayStatus, Tunnel, handleQR(), isLocalUI() (+3 more)

### Community 1 - "upnp.go"
Cohesion: 0.17
Nodes (5): gateway, igdClient, localIPToward(), findGateways(), upnpMap()

### Community 2 - "tunnel.go"
Cohesion: 0.09
Nodes (11): fatal(), openBrowser(), filterPort53(), NewCloudflareTURN(), loadConfig(), CloudflareTURN, Config, ICEServer (+3 more)

### Community 3 - "netaddr.go"
Cohesion: 0.33
Nodes (9): ifaceIP, inCIDR(), isCGNAT(), isIPhoneHotspot(), isOwnIP(), isVirtualMAC(), isWindowsHotspot(), linkRank() (+1 more)

### Community 4 - "share.js"
Cohesion: 0.26
Nodes (16): applySettings(), checkSupport(), closePeer(), createPeer(), fail(), iceServers, onSignalMessage(), peers (+8 more)

### Community 5 - "certs.go"
Cohesion: 0.15
Nodes (3): LoadOrCreateCA(), randSerial(), CA

### Community 6 - "signal_test.go"
Cohesion: 0.25
Nodes (10): msg, peer, dial(), startHub(), TestNewSessionClosesOldRoom(), TestRandIDAlphabet(), TestRejectsWrongRoomAndRole(), TestSignalsFlowBetweenSenderAndViewer() (+2 more)

### Community 7 - "Viewer"
Cohesion: 0.11
Nodes (16): poll(), qr(), render(), renderStage(), setImg(), setMode(), settings(), startViewer() (+8 more)

### Community 8 - "Build an iOS 27 Screen Sharing Application"
Cohesion: 0.10
Nodes (18): iOS Screen Share, USB работает через режим модема, Как пользоваться, Как это устроено, Когда устройства не видят друг друга напрямую, Ограничения, Предупреждение о сертификате, Прочее (+10 more)

### Community 9 - "Hub"
Cohesion: 0.21
Nodes (5): client, Hub, StartRelay(), NewHub(), randID()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/Dakidakq/ios-screen-share`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 65 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `App` connect `.routes` to `Hub`, `tunnel.go`, `certs.go`?**
  _High betweenness centrality (0.053) - this node is a cross-community bridge._
- **Are the 10 inferred relationships involving `main()` (e.g. with `fatal()` and `openBrowser()`) actually correct?**
  _`main()` has 10 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/Dakidakq/ios-screen-share` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `.routes` be split into smaller, more focused modules?**
  _Cohesion score 0.10317460317460317 - nodes in this community are weakly interconnected._
- **Why does `Hub` connect `Hub` to `.routes`, `tunnel.go`, `certs.go`, `signal_test.go`?**
  _High betweenness centrality (0.051) - this node is a cross-community bridge._
- **Should `tunnel.go` be split into smaller, more focused modules?**
  _Cohesion score 0.08943089430894309 - nodes in this community are weakly interconnected._
- **Why does `CA` connect `certs.go` to `.routes`?**
  _High betweenness centrality (0.033) - this node is a cross-community bridge._
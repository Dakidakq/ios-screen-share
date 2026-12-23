# Graph Report - ios-screen-share  (2026-12-23)

## Corpus Check
- 20 files · ~10,445 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 2 file(s) not represented in the graph (top: (none) 1, .css 1)

## Summary
- 239 nodes · 490 edges · 14 communities (11 shown, 3 thin omitted)
- Extraction: 87% EXTRACTED · 13% INFERRED · 0% AMBIGUOUS · INFERRED: 63 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `a20ad7aa`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- .routes
- igdClient
- tunnel.go
- netaddr.go
- share.js
- certs.go
- signal_test.go
- Viewer
- Build an iOS 27 Screen Sharing Application
- Hub
- app.js
- localRelayGen
- github.com/Dakidakq/ios-screen-share

## God Nodes (most connected - your core abstractions)
1. `Hub` - 16 edges
2. `App` - 12 edges
3. `Viewer` - 12 edges
4. `Tunnel` - 11 edges
5. `main()` - 11 edges
6. `client` - 10 edges
7. `Relay` - 9 edges
8. `Signal` - 9 edges
9. `start()` - 9 edges
10. `dial()` - 9 edges

## Surprising Connections (you probably didn't know these)
- `upnpMap()` --calls--> `localIPToward()`  [INFERRED]
  upnp.go → netaddr.go
- `main()` --calls--> `fatal()`  [INFERRED]
  main.go → browser_windows.go
- `main()` --calls--> `openBrowser()`  [INFERRED]
  main.go → browser_windows.go
- `main()` --calls--> `LoadOrCreateCA()`  [INFERRED]
  main.go → certs.go
- `main()` --calls--> `StartRelay()`  [INFERRED]
  main.go → relay.go

## Import Cycles
- None detected.

## Communities (14 total, 3 thin omitted)

### Community 0 - ".routes"
Cohesion: 0.13
Nodes (9): App, lanAddr, Relay, RelayStatus, handleQR(), isLocalUI(), localOnly(), securityHeaders() (+1 more)

### Community 1 - "igdClient"
Cohesion: 0.36
Nodes (3): gateway, igdClient, findGateways()

### Community 2 - "tunnel.go"
Cohesion: 0.07
Nodes (11): fatal(), openBrowser(), filterPort53(), NewCloudflareTURN(), loadConfig(), CloudflareTURN, Config, ICEServer (+3 more)

### Community 3 - "netaddr.go"
Cohesion: 0.25
Nodes (11): ifaceIP, inCIDR(), isCGNAT(), isIPhoneHotspot(), isOwnIP(), isVirtualMAC(), isWindowsHotspot(), linkRank() (+3 more)

### Community 4 - "share.js"
Cohesion: 0.21
Nodes (19): DEFAULT_SETTINGS, fetchIce(), QUALITY, applySettings(), checkSupport(), closePeer(), createPeer(), fail() (+11 more)

### Community 5 - "certs.go"
Cohesion: 0.14
Nodes (5): hideWindow(), LoadOrCreateCA(), randSerial(), CA, Tunnel

### Community 6 - "signal_test.go"
Cohesion: 0.25
Nodes (10): msg, peer, dial(), startHub(), TestNewSessionClosesOldRoom(), TestRandIDAlphabet(), TestRejectsWrongRoomAndRole(), TestSignalsFlowBetweenSenderAndViewer() (+2 more)

### Community 7 - "Viewer"
Cohesion: 0.18
Nodes (5): Signal, Viewer, room, text, viewer

### Community 8 - "Build an iOS 27 Screen Sharing Application"
Cohesion: 0.11
Nodes (17): iOS Screen Share, USB работает через режим модема, Как пользоваться, Как это устроено, Когда устройства не видят друг друга напрямую, Ограничения, Предупреждение о сертификате, Прочее (+9 more)

### Community 9 - "Hub"
Cohesion: 0.21
Nodes (5): client, Hub, StartRelay(), NewHub(), randID()

### Community 10 - "app.js"
Cohesion: 0.36
Nodes (8): poll(), qr(), render(), renderStage(), setImg(), setMode(), settings(), startViewer()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/Dakidakq/ios-screen-share`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 64 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `App` connect `.routes` to `Hub`, `tunnel.go`, `certs.go`?**
  _High betweenness centrality (0.054) - this node is a cross-community bridge._
- **Are the 10 inferred relationships involving `main()` (e.g. with `fatal()` and `openBrowser()`) actually correct?**
  _`main()` has 10 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/Dakidakq/ios-screen-share` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `.routes` be split into smaller, more focused modules?**
  _Cohesion score 0.1349206349206349 - nodes in this community are weakly interconnected._
- **Why does `Hub` connect `Hub` to `.routes`, `tunnel.go`, `certs.go`, `signal_test.go`?**
  _High betweenness centrality (0.052) - this node is a cross-community bridge._
- **Should `tunnel.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07127882599580712 - nodes in this community are weakly interconnected._
- **Why does `CA` connect `certs.go` to `.routes`, `tunnel.go`?**
  _High betweenness centrality (0.033) - this node is a cross-community bridge._
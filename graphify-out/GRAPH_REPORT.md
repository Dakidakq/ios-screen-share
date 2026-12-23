# Graph Report - ios-screen-share  (2026-12-23)

## Corpus Check
- 22 files · ~11,814 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 2 file(s) not represented in the graph (top: (none) 1, .css 1)

## Summary
- 259 nodes · 511 edges · 15 communities (12 shown, 3 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 63 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `9548c528`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- .routes
- igdClient
- tunnel.go
- netaddr.go
- share.js
- CA
- signal_test.go
- Viewer
- Build an iOS 27 Screen Sharing Application
- Hub
- app.js
- localRelayGen
- github.com/Dakidakq/ios-screen-share
- iOS Screen Share

## God Nodes (most connected - your core abstractions)
1. `Hub` - 16 edges
2. `App` - 12 edges
3. `Viewer` - 12 edges
4. `Tunnel` - 11 edges
5. `main()` - 11 edges
6. `client` - 10 edges
7. `Build an iOS 27 Screen Sharing Application` - 9 edges
8. `Relay` - 9 edges
9. `Signal` - 9 edges
10. `start()` - 9 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `fatal()`  [INFERRED]
  main.go → browser_windows.go
- `main()` --calls--> `openBrowser()`  [INFERRED]
  main.go → browser_windows.go
- `main()` --calls--> `StartRelay()`  [INFERRED]
  main.go → relay.go
- `main()` --calls--> `NewHub()`  [INFERRED]
  main.go → signal.go
- `upnpMap()` --calls--> `localIPToward()`  [INFERRED]
  upnp.go → netaddr.go

## Import Cycles
- None detected.

## Communities (15 total, 3 thin omitted)

### Community 0 - ".routes"
Cohesion: 0.13
Nodes (9): hideWindow(), App, lanAddr, Tunnel, handleQR(), isLocalUI(), localOnly(), securityHeaders() (+1 more)

### Community 1 - "igdClient"
Cohesion: 0.24
Nodes (3): gateway, igdClient, findGateways()

### Community 2 - "tunnel.go"
Cohesion: 0.08
Nodes (10): fatal(), openBrowser(), LoadOrCreateCA(), randSerial(), NewCloudflareTURN(), loadConfig(), Config, TunnelStatus (+2 more)

### Community 3 - "netaddr.go"
Cohesion: 0.16
Nodes (14): ifaceIP, Relay, RelayStatus, inCIDR(), isCGNAT(), isIPhoneHotspot(), isOwnIP(), isVirtualMAC() (+6 more)

### Community 4 - "share.js"
Cohesion: 0.21
Nodes (19): DEFAULT_SETTINGS, fetchIce(), QUALITY, applySettings(), checkSupport(), closePeer(), createPeer(), fail() (+11 more)

### Community 5 - "CA"
Cohesion: 0.21
Nodes (4): filterPort53(), CA, CloudflareTURN, ICEServer

### Community 6 - "signal_test.go"
Cohesion: 0.25
Nodes (10): msg, peer, dial(), startHub(), TestNewSessionClosesOldRoom(), TestRandIDAlphabet(), TestRejectsWrongRoomAndRole(), TestSignalsFlowBetweenSenderAndViewer() (+2 more)

### Community 7 - "Viewer"
Cohesion: 0.18
Nodes (5): Signal, Viewer, room, text, viewer

### Community 8 - "Build an iOS 27 Screen Sharing Application"
Cohesion: 0.07
Nodes (26): iOS Screen Share, USB работает через режим модема, Как пользоваться, Как это устроено, Когда устройства не видят друг друга напрямую, Ограничения, Предупреждение о сертификате, Прочее (+18 more)

### Community 9 - "Hub"
Cohesion: 0.20
Nodes (4): client, Hub, NewHub(), randID()

### Community 10 - "app.js"
Cohesion: 0.36
Nodes (8): poll(), qr(), render(), renderStage(), setImg(), setMode(), settings(), startViewer()

### Community 14 - "iOS Screen Share"
Cohesion: 0.22
Nodes (9): Build, Certificate warning, How it works, How to use it, iOS Screen Share, Limitations, Other, USB works through Personal Hotspot (+1 more)

## Knowledge Gaps
- **1 isolated node(s):** `github.com/Dakidakq/ios-screen-share`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 78 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `App` connect `.routes` to `Hub`, `tunnel.go`, `netaddr.go`, `CA`?**
  _High betweenness centrality (0.046) - this node is a cross-community bridge._
- **Are the 10 inferred relationships involving `main()` (e.g. with `fatal()` and `openBrowser()`) actually correct?**
  _`main()` has 10 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/Dakidakq/ios-screen-share` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `.routes` be split into smaller, more focused modules?**
  _Cohesion score 0.12873563218390804 - nodes in this community are weakly interconnected._
- **Why does `Hub` connect `Hub` to `.routes`, `CA`, `signal_test.go`?**
  _High betweenness centrality (0.044) - this node is a cross-community bridge._
- **Should `tunnel.go` be split into smaller, more focused modules?**
  _Cohesion score 0.08139534883720931 - nodes in this community are weakly interconnected._
- **Why does `CA` connect `CA` to `.routes`, `tunnel.go`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
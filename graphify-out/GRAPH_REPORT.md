# Graph Report - ios-screen-share  (2026-11-23)

## Corpus Check
- 16 files · ~10,335 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 2 file(s) not represented in the graph (top: (none) 1, .css 1)

## Summary
- 224 nodes · 445 edges · 14 communities (10 shown, 4 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 54 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `14fe304a`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- .routes
- relay.go
- main.go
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
2. `Viewer` - 12 edges
3. `App` - 11 edges
4. `main()` - 11 edges
5. `Tunnel` - 11 edges
6. `client` - 10 edges
7. `Relay` - 9 edges
8. `startHub()` - 9 edges
9. `dial()` - 9 edges
10. `Signal` - 9 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `openBrowser()`  [INFERRED]
  main.go → browser_windows.go
- `main()` --calls--> `fatal()`  [INFERRED]
  main.go → browser_windows.go
- `main()` --calls--> `LoadOrCreateCA()`  [INFERRED]
  main.go → certs.go
- `main()` --calls--> `StartRelay()`  [INFERRED]
  main.go → relay.go
- `main()` --calls--> `NewHub()`  [INFERRED]
  main.go → signal.go

## Import Cycles
- None detected.

## Communities (14 total, 4 thin omitted)

### Community 0 - ".routes"
Cohesion: 0.12
Nodes (14): fatal(), hideWindow(), openBrowser(), filterPort53(), NewCloudflareTURN(), App, CloudflareTURN, Config (+6 more)

### Community 1 - "relay.go"
Cohesion: 0.12
Nodes (8): igdClient, Relay, RelayStatus, isCGNAT(), isOwnIP(), localIPToward(), StartRelay(), upnpMap()

### Community 3 - "main.go"
Cohesion: 0.16
Nodes (9): ifaceIP, lanAddr, isIPhoneHotspot(), isLocalUI(), isVirtualMAC(), isWindowsHotspot(), linkRank(), localIPv4s() (+1 more)

### Community 4 - "share.js"
Cohesion: 0.21
Nodes (19): DEFAULT_SETTINGS, fetchIce(), QUALITY, applySettings(), checkSupport(), closePeer(), createPeer(), fail() (+11 more)

### Community 5 - "certs.go"
Cohesion: 0.13
Nodes (3): LoadOrCreateCA(), randSerial(), CA

### Community 6 - "signal_test.go"
Cohesion: 0.23
Nodes (10): msg, peer, dial(), startHub(), TestNewSessionClosesOldRoom(), TestRandIDAlphabet(), TestRejectsWrongRoomAndRole(), TestSignalsFlowBetweenSenderAndViewer() (+2 more)

### Community 7 - "Viewer"
Cohesion: 0.18
Nodes (5): Signal, Viewer, room, text, viewer

### Community 8 - "Build an iOS 27 Screen Sharing Application"
Cohesion: 0.12
Nodes (15): Build, Certificate (USB / Local mode), How it works, iOS Screen Share, Limitations, Use, 1. iOS 27 Compatibility, 2. Screen Sharing Over the Internet (+7 more)

### Community 9 - "Hub"
Cohesion: 0.28
Nodes (4): client, Hub, NewHub(), randID()

### Community 10 - "app.js"
Cohesion: 0.36
Nodes (8): poll(), qr(), render(), renderStage(), setImg(), setMode(), settings(), startViewer()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/Dakidakq/ios-screen-share`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 61 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **4 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `App` connect `.routes` to `Hub`, `main.go`, `certs.go`, `relay.go`?**
  _High betweenness centrality (0.057) - this node is a cross-community bridge._
- **Are the 10 inferred relationships involving `main()` (e.g. with `fatal()` and `openBrowser()`) actually correct?**
  _`main()` has 10 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/Dakidakq/ios-screen-share` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `.routes` be split into smaller, more focused modules?**
  _Cohesion score 0.1164021164021164 - nodes in this community are weakly interconnected._
- **Why does `Hub` connect `Hub` to `.routes`, `tunnel.go`, `main.go`, `certs.go`, `signal_test.go`?**
  _High betweenness centrality (0.052) - this node is a cross-community bridge._
- **Should `relay.go` be split into smaller, more focused modules?**
  _Cohesion score 0.1225296442687747 - nodes in this community are weakly interconnected._
- **Why does `CA` connect `certs.go` to `.routes`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
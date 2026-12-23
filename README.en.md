[Русский](README.md) | English

# iOS Screen Share

Shows an iPhone screen on a Windows PC in real time. The PC runs one small `.exe`, and the iPhone needs only Safari on iOS 27. There is no app to install on the phone.

**[Download iOSScreenShare.exe](https://github.com/Dakidakq/ios-screen-share/releases/latest/download/iOSScreenShare.exe)** (64-bit Windows, no installer)

There are two ways to connect:

- USB / Local: over a USB cable through Personal Hotspot, or over the same Wi-Fi. No internet needed.
- Internet: through a temporary public HTTPS link from a Cloudflare quick tunnel. No account or port forwarding needed.

Original project requirements: [SPEC.en.md](SPEC.en.md).

## How to use it

1. Run `iOSScreenShare.exe`. The file is not signed, so SmartScreen may show a warning. When Windows Firewall asks for access, allow public networks too: Windows often classes the iPhone hotspot as one.
2. Choose how to connect:
   - USB: plug in the iPhone and turn on Settings › Personal Hotspot. The app finds the connection (`172.20.10.x`) and shows a QR code. Instead of a cable, you can join both devices to the same Wi-Fi.
   - Internet: open the *Internet* tab and click *Start internet link*. The first time, the app downloads `cloudflared` once.
3. Point the iPhone camera at the QR code, open the link in Safari, tap **Share Screen** and allow access. You can then switch to other apps.
4. *Stop session* ends sharing, and the old links stop working. *Start session* creates a new one.

The page on the iPhone also has a watch link. It opens in any other browser, and up to 8 people can watch at once.

### Certificate warning

`getDisplayMedia` works only on HTTPS pages, so the app creates its own certificate authority on first run. It is valid only for `localhost` and private IP ranges, and its key stays in `%APPDATA%\iOSScreenShare`. Because of it, Safari shows a warning in USB / Local mode. You have two options:

- tap *Show Details › visit this website* each time;
- install the certificate once. Click *install the PC certificate* in the app and scan the QR code. Install the profile in Settings › General › VPN & Device Management, then turn on trust in Settings › General › About › Certificate Trust Settings.

Internet mode uses a regular Cloudflare certificate, so there is no warning.

## How it works

```
iPhone, Safari 27                      Windows: iOSScreenShare.exe
getDisplayMedia() ──WebRTC (H.264, P2P)──▶ viewer window (Edge)
      │                                   ▲
      └──── WebSocket signaling ──────────┘  HTTPS server and signaling hub
                                             (plus cloudflared in Internet mode)
```

- Safari 27 on iOS supports `navigator.mediaDevices.getDisplayMedia()`, so sharing runs from an ordinary web page. iOS asks for permission itself.
- The H.264 video is hardware-encoded on the iPhone and hardware-decoded on Windows. It goes directly between the devices, and the PC relays only signaling.
- To keep latency low, the jitter buffer and playout delay are set to 0. In local tests the buffer was 10 to 20 ms and the RTT was 1 ms.
- Quality, frame rate and the motion/detail setting reach the iPhone over a data channel and are applied live with `RTCRtpSender.setParameters`.

## Limitations

### USB works through Personal Hotspot

iOS does not let a web page send video straight over USB. Only Apple's QuickTime protocol can capture the screen over the cable (`quicktime_video_hack` uses it, for example), but that is mirroring. On Windows it would also mean replacing the Apple driver with Zadig, which breaks iTunes. So the app uses the network that Personal Hotspot creates over USB. It needs no internet, and its latency is close to wired. You need:

- Apple USB drivers from the *Apple Devices* app (Microsoft Store) or iTunes;
- a carrier plan that allows Personal Hotspot. Without one, use Wi-Fi.

### When the devices cannot reach each other directly

A firewall, Wi-Fi client isolation or carrier NAT can block a direct connection. For that case the app has a built-in TURN relay on port 47478 (UDP and TCP), and WebRTC falls back to it automatically. It forwards traffic only to this PC, so it cannot become an open proxy.

Over USB and on the same Wi-Fi there is nothing to set up. If the iPhone is on mobile data, the relay must be reachable from the internet. When you start the internet link, the app opens the router port with UPnP, and closes it when you stop the link. If the router has no UPnP, pick one of these options in `%APPDATA%\iOSScreenShare\config.json`:

- free Cloudflare TURN: create a key in the Cloudflare dashboard (Realtime › TURN) and set `"cloudflareTurnKeyId"` and `"cloudflareTurnToken"`;
- manual forwarding of port 47478 (UDP and TCP) to this PC: set `"turnPublicHost": "<your public IP>"`;
- any other TURN server: `"iceServers":[{"urls":"turn:host:3478","username":"u","credential":"p"}]`.

Restart the app after you edit the file.

### Other

- iOS decides whether capture continues while Safari is in the background. The page requests a Wake Lock, but this has not been checked on a real iPhone yet.
- The quick tunnel address changes on every start. Cloudflare does not guarantee its uptime.

## Build

```powershell
.\build.ps1   # needs Go 1.27+; with Node.js it also checks the scripts in web\
```

The result is `dist\iOSScreenShare.exe`.

| File | Contents |
| --- | --- |
| `main.go` | startup and shutdown |
| `server.go` | HTTP/HTTPS routes and API |
| `config.go` | reads `config.json` |
| `signal.go` | signaling hub |
| `certs.go` | local certificate authority |
| `tunnel.go` | cloudflared |
| `relay.go`, `upnp.go` | built-in TURN and UPnP port mapping |
| `cfturn.go` | Cloudflare TURN |
| `netaddr.go` | network address detection |
| `browser_windows.go` | app window |
| `web/` | embedded pages |

The code graph is in `graphify-out/`: open `graph.html` in a browser or read `GRAPH_REPORT.md`.

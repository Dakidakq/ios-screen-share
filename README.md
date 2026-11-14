# iOS Screen Share

Real-time iPhone screen sharing to a Windows PC. The PC runs one small `.exe`. The iPhone needs only Safari on iOS 27; you don't install any iPhone app.

- **USB / Local:** iPhone ↔ PC over a USB cable (Personal Hotspot link) or the same Wi-Fi. No internet needed.
- **Internet:** a temporary public HTTPS link through a Cloudflare quick tunnel. No account or port forwarding needed.

Requirements: [SPEC.md](SPEC.md).

## How it works

```
iPhone Safari 27                       Windows: iOSScreenShare.exe
getDisplayMedia() ──WebRTC (H.264, P2P)──▶ viewer (Edge app window)
      │                                   ▲
      └──── WebSocket signaling ──────────┘  HTTPS server + signaling hub
                                             (+ cloudflared tunnel for Internet mode)
```

- Safari 27 on iOS supports `navigator.mediaDevices.getDisplayMedia()`, so the iPhone shares through a web page. iOS shows its own permission prompt.
- Video is H.264, which is hardware-encoded on the iPhone and hardware-decoded on Windows. It travels peer-to-peer. The PC only relays signaling.
- The viewer sets the receiver jitter buffer and playout delay to 0 to keep latency low. In local tests, the buffer was 10–20 ms and the RTT was 1 ms.
- The PC app sends quality, frame-rate and motion/detail settings to the iPhone over a data channel. They are applied live with `RTCRtpSender.setParameters`.

## Use

1. Run `dist\iOSScreenShare.exe`. A window opens. Allow it through Windows Firewall when asked; allow **Public** networks too, because Windows often classes the iPhone hotspot as Public.
2. **USB:** plug in the iPhone and turn on **Settings › Personal Hotspot**. The app detects the hotspot link (`172.20.10.x`) and shows a QR code. Instead of USB you can join both devices to the same Wi-Fi.
   **Internet:** switch to the *Internet* tab and click *Start internet link*. The first use downloads `cloudflared` once.
3. Scan the QR code with the iPhone camera. In Safari, tap **Share Screen** and allow it. You can now switch to other apps.
4. *Stop session* ends sharing and makes the old links invalid. *Start session* creates a new link.

On the iPhone, the share page also shows a **watch link**. Any other browser can open it to watch, with up to 8 viewers.

### Certificate (USB / Local mode)

`getDisplayMedia` only works on HTTPS pages. The exe creates its own local certificate authority (CA) on first run. The CA is limited to `localhost` and private IP ranges, and its key stays in `%APPDATA%\iOSScreenShare`. You have two ways to get past Safari's warning:
- Tap *Show Details › visit this website* each time, or
- Install the CA once: in the app, click *install the PC certificate* and scan that QR code. Install the profile in **Settings › General › VPN & Device Management**. Then turn it on in **Settings › General › About › Certificate Trust Settings**.

Internet mode uses Cloudflare's valid certificate, so you don't see a warning there.

## Limitations

- **USB without an iPhone app.** iOS gives a web page no way to push video over the USB data channel itself. The only raw USB screen capture is Apple's QuickTime protocol, for example `quicktime_video_hack`. That protocol is mirroring, not sharing. On Windows it also needs Zadig to replace the Apple USB driver, which breaks iTunes. So this project uses the network link that **Personal Hotspot over USB** creates. It needs no internet, and its latency is close to wired. It needs:
  - Apple's USB drivers, from the *Apple Devices* app (Microsoft Store) or iTunes.
  - A carrier plan that allows Personal Hotspot. Without one, use Wi-Fi.
- **No direct path (firewall, Wi-Fi isolation, carrier NAT).** The exe has a built-in TURN relay on port 47478 (UDP+TCP). WebRTC falls back to it automatically. It can only forward to this PC, so it can't be used as an open proxy.
  - **USB / same Wi-Fi:** works with no setup.
  - **iPhone on mobile data:** the relay must be reachable from the internet. The exe opens the router port with UPnP when you start the internet link. If the router has no UPnP, do one of these in `%APPDATA%\iOSScreenShare\config.json`:
    - Free Cloudflare TURN: create a TURN key in the Cloudflare dashboard (Realtime › TURN), then set `"cloudflareTurnKeyId"` and `"cloudflareTurnToken"`.
    - Manual port forward of 47478 UDP+TCP to this PC, then set `"turnPublicHost": "<your public IP>"`.
    - Any other TURN server: `"iceServers":[{"urls":"turn:host:3478","username":"u","credential":"p"}]`.
  - Restart the exe after you edit the file.
- iOS controls whether a capture keeps running while Safari is in the background. Wake Lock is requested, but this hasn't been checked on a real iPhone yet.
- Quick-tunnel URLs change each time the tunnel starts. Cloudflare doesn't guarantee uptime for them.

## Build

```powershell
.\build.ps1   # needs Go 1.27+
```

Files: `main.go` (HTTP/HTTPS server, API), `signal.go` (signaling hub), `certs.go` (local CA), `tunnel.go` (cloudflared), `relay.go` (built-in TURN + UPnP), `cfturn.go` (Cloudflare TURN), `browser_windows.go` (app window), `web/` (embedded pages).

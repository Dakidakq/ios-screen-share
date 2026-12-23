// Windows app UI: shows the connection link, receives and displays the stream.
import { Viewer } from './rtc.js';

const $ = (id) => document.getElementById(id);
const post = (path) => fetch(path, { method: 'POST', headers: { 'X-App': '1' } }).then((r) => r.json());
const qr = (text) => '/api/qr?text=' + encodeURIComponent(text);

let mode = 'usb';
let status = null;
let viewer = null;
let viewerRoom = null;
let active = true; // session running
let lastState = 'waiting';
let chosenIP = null;
let lastIphoneIP = null;

const settings = () => ({ quality: $('quality').value, fps: Number($('fps').value), hint: $('hint').value });

function setMode(m) {
  mode = m;
  $('mode-usb').classList.toggle('on', m === 'usb');
  $('mode-net').classList.toggle('on', m === 'net');
  $('panel-usb').hidden = m !== 'usb';
  $('panel-net').hidden = m !== 'net';
  render();
}

function startViewer(room) {
  if (viewer) viewer.stop();
  viewerRoom = room;
  viewer = new Viewer({
    room,
    video: $('video'),
    control: true,
    onState: (s) => { lastState = s; renderStage(); },
    onStats: (st) => {
      $('stats').textContent =
        `${st.width}×${st.height} · ${st.fps} fps · ${(st.kbps / 1000).toFixed(1)} Mbps` +
        (st.rttMs != null ? ` · RTT ${st.rttMs} ms` : '') + ` · buffer ${st.jitterMs} ms` +
        (st.codec ? ` · ${st.codec}` : '') + (st.path ? ` · ${st.path}` : '');
    },
  });
  viewer.settings = settings();
  viewer.start();
}

function renderStage() {
  const live = lastState === 'live';
  $('placeholder').hidden = live;
  $('video').classList.toggle('on', live);
  if (!live) $('stats').textContent = '';
  const t = {
    waiting: ['Waiting for the iPhone', 'Scan the code on the left with the iPhone and tap Share Screen.'],
    connecting: ['Connecting…', 'The iPhone is sharing. Setting up the video link.'],
    reconnecting: ['Reconnecting…', 'The connection dropped. Trying again.'],
    failed: ['Could not connect', 'No network path, even through the relay. In Internet mode check the relay line on the left; on USB/Wi-Fi allow iOSScreenShare in Windows Firewall.'],
    ended: ['Session ended', 'Start a new session to share again.'],
    stopped: ['Session stopped', 'Press Start session to share again.'],
  }[lastState];
  if (t) { $('placeholder').querySelector('.ph-title').textContent = t[0]; $('placeholder').querySelector('.ph-sub').textContent = t[1]; }
}

function render() {
  if (!status) return;
  const pres = $('presence');
  const iphoneLink = status.lan.find((a) => a.iphone) || status.lan.find((a) => a.pcHotspot);
  pres.textContent = status.sender ? 'iPhone sharing' : iphoneLink && iphoneLink.iphone ? 'iPhone connected' : 'No iPhone';
  pres.className = 'pill' + (status.sender ? ' live' : iphoneLink ? ' ok' : '');

  // USB / local panel
  const sel = $('usb-addr');
  const opts = status.lan.map((a) => `${a.ip}|${a.iface}${a.iphone ? ' (iPhone)' : ''}`);
  if (sel.dataset.opts !== opts.join(',')) {
    sel.dataset.opts = opts.join(',');
    sel.innerHTML = '';
    for (const a of status.lan) {
      const o = document.createElement('option');
      o.value = a.ip;
      o.textContent = `${a.ip} — ${a.iface}${a.iphone ? ' (iPhone)' : a.pcHotspot ? ' (PC hotspot)' : ''}`;
      sel.appendChild(o);
    }
    // Auto-select the iPhone link when it appears; otherwise keep the user's pick.
    if (iphoneLink && iphoneLink.ip !== lastIphoneIP) chosenIP = iphoneLink.ip;
    lastIphoneIP = iphoneLink ? iphoneLink.ip : null;
    if (!status.lan.some((a) => a.ip === chosenIP)) chosenIP = status.lan[0] && status.lan[0].ip;
    sel.value = chosenIP || '';
  }
  const addr = status.lan.find((a) => a.ip === chosenIP);
  $('usb-detect').textContent = iphoneLink && iphoneLink.pcHotspot
    ? "Using this PC's Mobile Hotspot. Connect the iPhone to it over Wi-Fi."
    : iphoneLink
    ? 'iPhone detected via Personal Hotspot (USB or Wi-Fi).'
    : status.lan.length ? 'No iPhone hotspot link found. Using the local network.' : 'No network found. Plug in the iPhone and turn on Personal Hotspot.';
  $('usb-detect').className = 'detect' + (iphoneLink ? ' ok' : '');
  const usbURL = active && addr ? addr.url : '';
  $('usb-url').textContent = usbURL || (active ? '' : 'Session stopped');
  setImg($('usb-qr'), usbURL);
  const certURL = addr ? `http://${addr.ip}:${status.httpPort}/ca.cer` : '';
  $('cert-link').onclick = (e) => { e.preventDefault(); const q = $('cert-qr'); q.hidden = !q.hidden; setImg(q, q.hidden ? '' : certURL); };

  // Internet panel
  const t = status.tunnel;
  $('net-start').hidden = t.state === 'running' || t.state === 'starting' || t.state === 'downloading';
  $('net-stop').hidden = !$('net-start').hidden;
  $('net-state').textContent = {
    idle: 'Not running.', downloading: 'Downloading cloudflared (one time, ~60 MB)…', starting: 'Starting tunnel…',
    running: 'Online.', error: 'Error: ' + (t.error || 'unknown'),
  }[t.state] || '';
  const netURL = active ? status.internetURL : '';
  $('net-url').textContent = netURL || '';
  setImg($('net-qr'), netURL);
  $('net-qr').hidden = !netURL;
  $('net-copy').hidden = !netURL;
  $('net-watch-wrap').hidden = !netURL;
  $('net-watch').textContent = status.watchURL || '';
  const rl = status.relay || {};
  $('net-relay').textContent = status.cloudTurn ? 'Relay: Cloudflare TURN configured — works on mobile data.'
    : !rl.listening ? 'Relay: not running (port 47478 busy?)'
    : rl.upnp === 'mapped' || rl.upnp === 'manual' ? `Relay: reachable at ${rl.public} — works on mobile data.`
    : rl.upnp === 'probing' ? 'Relay: opening router port (UPnP)…'
    : rl.upnp === 'unavailable' ? `Relay: ${rl.error}. iPhone on mobile data may fail to connect — use the same Wi-Fi, enable UPnP on the router, or add a free Cloudflare TURN key to config.json (see README).`
    : '';
  $('net-relay').className = 'small ' + (status.cloudTurn ? 'okc' : rl.upnp === 'mapped' || rl.upnp === 'manual' ? 'okc' : rl.upnp === 'unavailable' ? 'warn' : 'muted');

  $('session-toggle').textContent = active ? 'Stop session' : 'Start session';
}

function setImg(img, text) {
  const src = text ? qr(text) : '';
  if (img.dataset.text === text) return;
  img.dataset.text = text;
  if (src) { img.src = src; img.classList.remove('blank'); } else { img.removeAttribute('src'); img.classList.add('blank'); }
}

async function poll() {
  let next;
  try {
    const r = await fetch('/api/status', { cache: 'no-store' });
    next = await r.json();
  } catch {
    $('presence').textContent = 'App closed';
    $('presence').className = 'pill';
    return;
  }
  // The exe was replaced by another version: load its page.
  if (status && status.version !== next.version) { location.reload(); return; }
  status = next;
  if (active && status.room !== viewerRoom) startViewer(status.room);
  render();
}

$('mode-usb').onclick = () => setMode('usb');
$('mode-net').onclick = () => setMode('net');
$('usb-addr').onchange = (e) => { chosenIP = e.target.value; render(); };
$('net-start').onclick = async () => { await post('/api/tunnel/start'); poll(); };
$('net-stop').onclick = async () => { await post('/api/tunnel/stop'); poll(); };
$('net-copy').onclick = () => navigator.clipboard.writeText(status.internetURL).then(() => { $('net-copy').textContent = 'Copied'; setTimeout(() => ($('net-copy').textContent = 'Copy iPhone link'), 1500); });
for (const id of ['quality', 'fps', 'hint']) $(id).onchange = () => viewer && viewer.setSettings(settings());

$('session-toggle').onclick = async () => {
  if (active) {
    // End the session: kicks the iPhone and invalidates old links.
    active = false;
    if (viewer) { viewer.stop(); viewer = null; viewerRoom = null; }
    await post('/api/session/new');
  } else {
    active = true;
    lastState = 'waiting';
  }
  await poll();
  renderStage();
};
$('quit').onclick = async () => { await post('/api/quit').catch(() => {}); window.close(); };
$('fullscreen').onclick = () => { const s = document.querySelector('.stage'); document.fullscreenElement ? document.exitFullscreen() : s.requestFullscreen(); };
$('video').ondblclick = () => $('fullscreen').click();

poll();
setInterval(poll, 2000);
renderStage();

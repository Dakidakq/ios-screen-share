// iPhone side: capture the screen with getDisplayMedia (Safari 27+) and send it
// to every viewer in the session over WebRTC.
import { Signal, fetchIce, QUALITY, DEFAULT_SETTINGS } from './rtc.js';

const $ = (id) => document.getElementById(id);
const room = location.hash.slice(1);
const ui = {
  start: $('start'), stop: $('stop'), status: $('status'), viewers: $('viewers'),
  idle: $('idle'), live: $('live'), err: $('error'), link: $('link'), copy: $('copy'), certHint: $('cert-hint'),
};

let stream = null, sig = null, iceServers = [], wakeLock = null;
const peers = new Map(); // viewerId -> { pc, dc, sender }

function show(el, on) { el.hidden = !on; }
function setStatus(t) { ui.status.textContent = t; }
function fail(t) { ui.err.textContent = t; show(ui.err, true); }

function checkSupport() {
  if (!room) { fail('This link has no session code. Open the link shown in the Windows app.'); return false; }
  if (!window.isSecureContext) {
    fail('This page must be opened over HTTPS. Use the https:// link from the Windows app.');
    return false;
  }
  if (!navigator.mediaDevices || !navigator.mediaDevices.getDisplayMedia) {
    fail('Screen sharing is not available in this browser. It needs Safari on iOS/iPadOS 27 or newer.');
    return false;
  }
  return true;
}

async function start() {
  ui.err.hidden = true;
  try {
    stream = await navigator.mediaDevices.getDisplayMedia({
      video: { frameRate: { ideal: 60, max: 60 } },
      audio: false,
    });
  } catch (e) {
    fail(e.name === 'NotAllowedError' ? 'Permission was denied. Tap Share Screen and allow screen sharing.' : 'Could not start: ' + e.message);
    return;
  }
  const track = stream.getVideoTracks()[0];
  track.contentHint = 'motion';
  track.addEventListener('ended', () => stop('Sharing stopped.'));

  iceServers = await fetchIce(room);
  sig = new Signal(room, 'sender', onSignalMessage, (s) => {
    if (s === 'open') setStatus('Live — waiting for a viewer');
    if (s === 'closed') setStatus('Reconnecting to the PC…');
    if (s === 'gone') stop('Lost connection to the PC. The session may have ended.');
  });

  try { wakeLock = await navigator.wakeLock?.request('screen'); } catch {}
  show(ui.idle, false); show(ui.live, true);
  updateViewers();
}

function stop(message) {
  for (const id of [...peers.keys()]) closePeer(id);
  if (sig) { sig.close(); sig = null; }
  if (stream) { stream.getTracks().forEach((t) => t.stop()); stream = null; }
  try { wakeLock?.release(); } catch {}
  wakeLock = null;
  show(ui.live, false); show(ui.idle, true);
  setStatus(message || 'Stopped.');
}

async function onSignalMessage(m) {
  switch (m.type) {
    case 'viewer-joined': await createPeer(m.from); break;
    case 'viewer-left': closePeer(m.from); break;
    case 'room-closed': stop('The PC ended this session.'); break;
    case 'replaced': stop('Sharing moved to another device.'); break;
    case 'signal': {
      const p = peers.get(m.from);
      if (!p) return;
      if (m.data.sdp) await p.pc.setRemoteDescription(m.data.sdp);
      else if (m.data.candidate) await p.pc.addIceCandidate(m.data.candidate).catch(() => {});
      break;
    }
  }
}

async function createPeer(id) {
  if (!stream) return;
  closePeer(id);
  const pc = new RTCPeerConnection({
    iceServers,
    bundlePolicy: 'max-bundle',
    // ?relay=1 forces the TURN relay (diagnostics).
    iceTransportPolicy: new URLSearchParams(location.search).get('relay') === '1' ? 'relay' : 'all',
  });
  const track = stream.getVideoTracks()[0];
  const q = QUALITY[DEFAULT_SETTINGS.quality];
  const tr = pc.addTransceiver(track, {
    direction: 'sendonly',
    streams: [stream],
    sendEncodings: [{ maxBitrate: q.maxBitrate, maxFramerate: DEFAULT_SETTINGS.fps, scaleResolutionDownBy: q.scale }],
  });
  preferH264(tr);
  const dc = pc.createDataChannel('ctl');
  const peer = { pc, dc, sender: tr.sender };
  peers.set(id, peer);

  dc.onmessage = (e) => {
    try { const m = JSON.parse(e.data); if (m.type === 'settings') applySettings(peer, m); } catch {}
  };
  pc.onicecandidate = (e) => { if (e.candidate && sig) sig.signal(id, { candidate: e.candidate }); };
  pc.onconnectionstatechange = () => {
    if (pc.connectionState === 'failed' || pc.connectionState === 'closed') { closePeer(id); }
    updateViewers();
  };

  await pc.setLocalDescription(await pc.createOffer());
  sig.signal(id, { sdp: pc.localDescription });
  updateViewers();
}

// Prefer H.264: hardware-encoded on iPhone, hardware-decoded on Windows.
function preferH264(tr) {
  try {
    const caps = RTCRtpSender.getCapabilities('video');
    if (!caps || !tr.setCodecPreferences) return;
    const rank = (c) => (/h264/i.test(c.mimeType) ? 0 : /h265|hevc/i.test(c.mimeType) ? 2 : /vp8|vp9|av1/i.test(c.mimeType) ? 1 : 3);
    tr.setCodecPreferences([...caps.codecs].sort((a, b) => rank(a) - rank(b)));
  } catch {}
}

async function applySettings(peer, s) {
  const q = QUALITY[s.quality] || QUALITY.high;
  const fps = Math.max(5, Math.min(60, Number(s.fps) || 60));
  const params = peer.sender.getParameters();
  if (!params.encodings || !params.encodings.length) params.encodings = [{}];
  params.encodings[0].maxBitrate = q.maxBitrate;
  params.encodings[0].maxFramerate = fps;
  params.encodings[0].scaleResolutionDownBy = q.scale;
  params.degradationPreference = s.hint === 'detail' ? 'maintain-resolution' : 'maintain-framerate';
  try { await peer.sender.setParameters(params); } catch (e) { console.warn('setParameters', e); }
  const track = stream && stream.getVideoTracks()[0];
  if (track) {
    track.contentHint = s.hint === 'detail' ? 'detail' : 'motion';
    track.applyConstraints({ frameRate: { ideal: fps, max: 60 } }).catch(() => {});
  }
}

function closePeer(id) {
  const p = peers.get(id);
  if (!p) return;
  peers.delete(id);
  try { p.pc.close(); } catch {}
  updateViewers();
}

function updateViewers() {
  let n = 0;
  peers.forEach((p) => { if (p.pc.connectionState === 'connected') n++; });
  ui.viewers.textContent = n === 1 ? '1 viewer watching' : `${n} viewers watching`;
  if (stream) setStatus(n ? 'Live' : 'Live — waiting for a viewer');
}

// Watch link others can open (works over the internet when the page came through the tunnel).
const watchURL = `${location.origin}/w#${room}`;
ui.link.textContent = watchURL;
ui.copy.addEventListener('click', async () => {
  try {
    if (navigator.share) await navigator.share({ title: 'Watch my screen', url: watchURL });
    else { await navigator.clipboard.writeText(watchURL); ui.copy.textContent = 'Copied'; }
  } catch {}
});

document.addEventListener('visibilitychange', async () => {
  if (document.visibilityState === 'visible' && stream && !wakeLock) {
    try { wakeLock = await navigator.wakeLock?.request('screen'); } catch {}
  }
});

ui.start.addEventListener('click', start);
ui.stop.addEventListener('click', () => stop('Stopped.'));
show(ui.certHint, location.hostname !== 'localhost' && !location.hostname.endsWith('trycloudflare.com'));
if (checkSupport()) ui.start.disabled = false;

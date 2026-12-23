// Shared WebRTC + signaling helpers for the share page (iPhone) and viewers.

export const QUALITY = {
  low:    { maxBitrate: 1_500_000, scale: 2 },
  medium: { maxBitrate: 4_000_000, scale: 1.5 },
  high:   { maxBitrate: 8_000_000, scale: 1 },
  max:    { maxBitrate: 16_000_000, scale: 1 },
};

export const DEFAULT_SETTINGS = { quality: 'high', fps: 60, hint: 'motion' };

export async function fetchIce(room) {
  try {
    const r = await fetch('/ice?room=' + encodeURIComponent(room), { cache: 'no-store' });
    if (r.ok) return (await r.json()).iceServers || [];
  } catch {}
  return [];
}

// Signal is a reconnecting WebSocket to the hub.
export class Signal {
  constructor(room, role, onMessage, onState) {
    this.room = room; this.role = role;
    this.onMessage = onMessage; this.onState = onState || (() => {});
    this.closed = false; this.retry = 0;
    this.connect();
  }
  connect() {
    if (this.closed) return;
    const proto = location.protocol === 'https:' ? 'wss' : 'ws';
    const ws = new WebSocket(`${proto}://${location.host}/ws?room=${encodeURIComponent(this.room)}&role=${this.role}`);
    this.ws = ws;
    ws.onopen = () => {
      this.retry = 0; this.onState('open');
      this.ping = setInterval(() => this.raw({ type: 'ping' }), 20000);
    };
    ws.onmessage = (e) => { try { this.onMessage(JSON.parse(e.data)); } catch (err) { console.error(err); } };
    ws.onclose = (e) => {
      clearInterval(this.ping);
      if (this.closed) return;
      // 1008 = policy violation (expired/full session), 403 on handshake shows as 1006.
      this.onState('closed', e.code, e.reason);
      if (this.retry++ > 6) { this.onState('gone'); return; }
      setTimeout(() => this.connect(), Math.min(500 * 2 ** this.retry, 5000));
    };
  }
  raw(obj) { if (this.ws && this.ws.readyState === 1) this.ws.send(JSON.stringify(obj)); }
  signal(to, data) { this.raw({ type: 'signal', to, data }); }
  close() { this.closed = true; clearInterval(this.ping); try { this.ws.close(); } catch {} }
}

// Viewer receives the iPhone stream into a <video> element.
export class Viewer {
  constructor({ room, video, onState, onStats, control = false }) {
    this.room = room; this.video = video;
    this.control = control; // only the PC app sets quality; watchers must not override it
    this.stopped = false;
    this.onState = onState || (() => {}); this.onStats = onStats || (() => {});
    this.settings = { ...DEFAULT_SETTINGS };
    this.pc = null; this.dc = null; this.pending = []; this.senderId = null;
    this.lastStats = null;
  }
  async start() {
    this.iceServers = await fetchIce(this.room);
    if (this.stopped) return;
    this.onState('waiting');
    this.sig = new Signal(this.room, 'viewer', (m) => this.handle(m), (s) => {
      if (s === 'closed') this.onState('reconnecting');
      if (s === 'gone') this.onState('ended');
    });
    this.statsTimer = setInterval(() => this.collectStats(), 1000);
  }
  stop() {
    this.stopped = true;
    clearInterval(this.statsTimer);
    if (this.sig) this.sig.close();
    this.closePc();
    this.onState('stopped');
  }
  closePc() {
    if (this.pc) { try { this.pc.close(); } catch {} }
    this.pc = null; this.dc = null; this.pending = []; this.lastStats = null;
    this.video.srcObject = null;
  }
  setSettings(s) {
    this.settings = { ...this.settings, ...s };
    if (this.control && this.dc && this.dc.readyState === 'open') this.dc.send(JSON.stringify({ type: 'settings', ...this.settings }));
  }
  async handle(m) {
    switch (m.type) {
      case 'sender-joined': this.onState('connecting'); break;
      case 'sender-left': this.closePc(); this.onState('waiting'); break;
      case 'room-closed': this.closePc(); this.onState('ended'); this.sig.close(); break;
      case 'signal': await this.onSignal(m.from, m.data); break;
    }
  }
  async onSignal(from, data) {
    if (data.sdp && data.sdp.type === 'offer') {
      this.closePc();
      this.onState('connecting');
      this.senderId = from;
      const pc = new RTCPeerConnection({ iceServers: this.iceServers, bundlePolicy: 'max-bundle' });
      this.pc = pc;
      pc.onicecandidate = (e) => { if (e.candidate) this.sig.signal(from, { candidate: e.candidate }); };
      pc.ontrack = (e) => {
        // Lowest possible playout delay (Chromium).
        try { e.receiver.jitterBufferTarget = 0; } catch {}
        try { e.receiver.playoutDelayHint = 0; } catch {}
        this.video.srcObject = e.streams[0] || new MediaStream([e.track]);
        this.video.play().catch(() => {});
      };
      pc.ondatachannel = (e) => {
        this.dc = e.channel;
        this.dc.onopen = () => this.setSettings({});
      };
      pc.onconnectionstatechange = () => {
        if (this.pc !== pc) return;
        const s = pc.connectionState;
        if (s === 'connected') this.onState('live');
        else if (s === 'failed') this.onState('failed');
        else if (s === 'disconnected') this.onState('reconnecting');
      };
      await pc.setRemoteDescription(data.sdp);
      for (const c of this.pending.splice(0)) await pc.addIceCandidate(c).catch(() => {});
      await pc.setLocalDescription(await pc.createAnswer());
      this.sig.signal(from, { sdp: pc.localDescription });
    } else if (data.candidate) {
      if (this.pc && this.pc.remoteDescription) await this.pc.addIceCandidate(data.candidate).catch(() => {});
      else this.pending.push(data.candidate);
    }
  }
  async collectStats() {
    if (!this.pc) return;
    const report = await this.pc.getStats().catch(() => null);
    if (!report) return;
    let inb, pair, remote;
    report.forEach((s) => {
      if (s.type === 'inbound-rtp' && s.kind === 'video') inb = s;
      if (s.type === 'candidate-pair' && s.nominated && s.state === 'succeeded') pair = s;
    });
    if (pair) report.forEach((s) => { if (s.id === pair.remoteCandidateId) remote = s; });
    if (!inb) return;
    const now = inb.timestamp;
    let kbps = 0;
    if (this.lastStats) kbps = ((inb.bytesReceived - this.lastStats.bytes) * 8) / (now - this.lastStats.t);
    this.lastStats = { bytes: inb.bytesReceived, t: now };
    let codec = '';
    if (inb.codecId) { const c = report.get(inb.codecId); if (c) codec = c.mimeType.replace('video/', ''); }
    const jb = inb.jitterBufferEmittedCount ? (inb.jitterBufferDelay / inb.jitterBufferEmittedCount) * 1000 : 0;
    this.onStats({
      fps: Math.round(inb.framesPerSecond || 0),
      kbps: Math.round(kbps),
      width: inb.frameWidth || 0, height: inb.frameHeight || 0,
      rttMs: pair && pair.currentRoundTripTime != null ? Math.round(pair.currentRoundTripTime * 1000) : null,
      jitterMs: Math.round(jb),
      codec,
      path: remote ? (remote.candidateType === 'relay' ? 'relay' : 'direct') : '',
    });
  }
}

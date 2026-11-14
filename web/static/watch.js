import { Viewer } from './rtc.js';

const $ = (id) => document.getElementById(id);
const room = location.hash.slice(1);
const text = {
  waiting: ['Waiting for the iPhone', 'The screen appears here as soon as sharing starts.'],
  connecting: ['Connecting…', 'Setting up the video link.'],
  reconnecting: ['Reconnecting…', 'The connection dropped. Trying again.'],
  failed: ['Could not connect', 'No network path between the devices.'],
  ended: ['Session ended', 'This link is no longer active.'],
};

const viewer = new Viewer({
  room,
  video: $('video'),
  onState: (s) => {
    const live = s === 'live';
    $('placeholder').hidden = live;
    $('video').classList.toggle('on', live);
    if (text[s]) { $('ph-title').textContent = text[s][0]; $('ph-sub').textContent = text[s][1]; }
  },
  onStats: (st) => { $('stats').textContent = `${st.width}×${st.height} · ${st.fps} fps · ${(st.kbps / 1000).toFixed(1)} Mbps`; },
});
if (room) viewer.start();
else { $('ph-title').textContent = 'Invalid link'; $('ph-sub').textContent = 'The link has no session code.'; }

$('fullscreen').onclick = () => { const s = document.querySelector('.stage'); document.fullscreenElement ? document.exitFullscreen() : s.requestFullscreen(); };

package main

const gamepadHTML = `<!DOCTYPE html>
<html lang="zh">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0, user-scalable=no">
<title>NES Gamepad</title>
<style>
* { margin: 0; padding: 0; box-sizing: border-box; }
html, body {
  width: 100%; height: 100%;
  background: #1a1a2e; color: #fff;
  font-family: -apple-system, sans-serif;
  overflow: hidden; touch-action: none;
  user-select: none; -webkit-user-select: none;
}
#container {
  display: flex; flex-direction: column;
  align-items: center; height: 100%;
  padding: 8px;
}
/* --- screen --- */
#screen-area {
  flex: 1 1 auto; display: flex;
  align-items: center; justify-content: center;
  width: 100%; min-height: 0;
}
#screen {
  image-rendering: pixelated;
  border: 3px solid #333;
  border-radius: 8px;
  background: #000;
  max-width: 100%; max-height: 100%;
}
/* --- controls --- */
#controls {
  flex: 0 0 auto;
  width: 100%; max-width: 600px;
  display: flex; align-items: center;
  justify-content: space-between;
  padding: 12px 4px 20px;
  gap: 8px;
}
/* d-pad */
.dpad {
  position: relative;
  width: 130px; height: 130px;
  flex-shrink: 0;
}
.dpad-btn {
  position: absolute;
  background: #2d2d5e;
  border: 2px solid #444;
  border-radius: 6px;
  display: flex; align-items: center; justify-content: center;
  flex-direction: column;
  font-size: 18px; color: #aaa;
  transition: background 0.05s;
}
.dpad-btn .key-hint {
  font-size: 8px; opacity: 0.4; margin-top: 1px;
}
.dpad-btn.active { background: #5a4fcf; border-color: #7b6ff0; color: #fff; }
.dpad-up    { top: 0;   left: 40px; width: 50px; height: 45px; }
.dpad-down  { bottom:0; left: 40px; width: 50px; height: 45px; }
.dpad-left  { top: 40px; left: 0;   width: 45px; height: 50px; }
.dpad-right { top: 40px; right: 0;  width: 45px; height: 50px; }
.dpad-center{
  top: 40px; left: 40px; width: 50px; height: 50px;
  background: #252550; border-color: #333; border-radius: 4px;
}
/* center buttons */
.center-btns {
  display: flex; flex-direction: column;
  gap: 8px; align-items: center;
}
.meta-btn {
  width: 72px; height: 28px;
  background: #444; border: none; border-radius: 14px;
  color: #ccc; font-size: 10px; font-weight: 600;
  letter-spacing: 1px; cursor: pointer;
  transition: background 0.05s;
}
.meta-btn .key-hint { font-size: 8px; opacity: 0.5; font-weight: normal; letter-spacing: 0; }
.meta-btn.active { background: #e74c3c; color: #fff; }
.reset-btn { background: #2c3e50; border: 1px solid #555; }
.reset-btn:active, .reset-btn.active { background: #e67e22; color: #fff; }
/* action buttons */
.action-btns {
  display: flex; gap: 14px;
  flex-shrink: 0;
  align-items: center;
}
.ab-btn {
  width: 60px; height: 60px;
  border-radius: 50%;
  background: #c0392b;
  border: 3px solid #e74c3c;
  color: #fff; font-size: 18px; font-weight: bold;
  display: flex; flex-direction: column;
  align-items: center; justify-content: center;
  cursor: pointer; transition: background 0.05s;
}
.ab-btn .key-hint { font-size: 8px; opacity: 0.5; margin-top: 1px; font-weight: normal; }
.ab-btn.active { background: #e74c3c; border-color: #f9a; transform: scale(0.95); }
.ab-btn.b-btn { background: #8e3b2f; border-color: #c0392b; }
.ab-btn.b-btn.active { background: #c0392b; border-color: #f77; }
/* status */
#status {
  position: fixed; top: 6px; right: 10px;
  font-size: 11px; opacity: 0.6;
}
#status .dot {
  display: inline-block; width: 8px; height: 8px;
  border-radius: 50%; margin-right: 4px;
  vertical-align: middle;
}
.dot-ok  { background: #2ecc71; }
.dot-err { background: #e74c3c; }
/* keyboard hints */
.key-hint {
  font-size: 9px; opacity: 0.4;
  margin-top: 2px;
}
</style>
</head>
<body>
<div id="container">
  <div id="screen-area">
    <canvas id="screen" width="256" height="240"></canvas>
  </div>
  <div id="controls">
    <!-- D-Pad -->
    <div class="dpad">
      <div class="dpad-btn dpad-up"    data-btn="4">&uarr;<span class="key-hint">W</span></div>
      <div class="dpad-btn dpad-down"  data-btn="5">&darr;<span class="key-hint">S</span></div>
      <div class="dpad-btn dpad-left"  data-btn="6">&larr;<span class="key-hint">A</span></div>
      <div class="dpad-btn dpad-right" data-btn="7">&rarr;<span class="key-hint">D</span></div>
      <div class="dpad-btn dpad-center"></div>
    </div>
    <!-- Select / Start -->
    <div class="center-btns">
      <button class="meta-btn" data-btn="2">SELECT <span class="key-hint">Tab</span></button>
      <button class="meta-btn" data-btn="3">START <span class="key-hint">Enter</span></button>
      <button class="meta-btn reset-btn" id="resetBtn">RESET <span class="key-hint">R</span></button>
    </div>
    <!-- A / B -->
    <div class="action-btns">
      <div class="ab-btn b-btn" data-btn="1">B<span class="key-hint">X / J</span></div>
      <div class="ab-btn"       data-btn="0">A<span class="key-hint">Z / K</span></div>
    </div>
  </div>
</div>
<div id="status"><span class="dot dot-err"></span>Connecting...</div>

<script>
// Button order: [A, B, Select, Start, Up, Down, Left, Right]
const buttons = [0,0,0,0,0,0,0,0];
let ws = null;
let connected = false;

const statusEl  = document.getElementById('status');
const canvas    = document.getElementById('screen');
const ctx       = canvas.getContext('2d');
const allBtns   = document.querySelectorAll('[data-btn]');

// --- WebSocket ---
function connect() {
  const proto = location.protocol === 'https:' ? 'wss' : 'ws';
  ws = new WebSocket(proto + '://' + location.host + '/input');
  ws.onopen = () => {
    connected = true;
    statusEl.innerHTML = '<span class="dot dot-ok"></span>Connected';
  };
  ws.onclose = () => {
    connected = false;
    statusEl.innerHTML = '<span class="dot dot-err"></span>Disconnected';
    setTimeout(connect, 2000);
  };
  ws.onerror = () => ws.close();
}
connect();

function sendButtons() {
  if (ws && ws.readyState === WebSocket.OPEN) {
    ws.send(JSON.stringify(buttons));
  }
}

// --- Button press/release ---
function press(idx) {
  if (buttons[idx]) return;
  buttons[idx] = 1;
  sendButtons();
  updateUI();
}
function release(idx) {
  if (!buttons[idx]) return;
  buttons[idx] = 0;
  sendButtons();
  updateUI();
}
function updateUI() {
  allBtns.forEach(el => {
    const i = parseInt(el.dataset.btn);
    el.classList.toggle('active', buttons[i] === 1);
  });
}

// --- Touch events ---
function getTouchBtn(touch) {
  const el = document.elementFromPoint(touch.clientX, touch.clientY);
  return el && el.dataset && el.dataset.btn !== undefined ? parseInt(el.dataset.btn) : -1;
}

// Track which touches map to which buttons
const touchMap = new Map();

document.addEventListener('touchstart', e => {
  e.preventDefault();
  for (const t of e.changedTouches) {
    const idx = getTouchBtn(t);
    if (idx >= 0) {
      touchMap.set(t.identifier, idx);
      press(idx);
    }
  }
}, { passive: false });

document.addEventListener('touchmove', e => {
  e.preventDefault();
  for (const t of e.changedTouches) {
    const newIdx = getTouchBtn(t);
    const oldIdx = touchMap.get(t.identifier);
    if (oldIdx !== undefined && oldIdx !== newIdx) {
      release(oldIdx);
      touchMap.delete(t.identifier);
    }
    if (newIdx >= 0 && !touchMap.has(t.identifier)) {
      touchMap.set(t.identifier, newIdx);
      press(newIdx);
    }
  }
}, { passive: false });

document.addEventListener('touchend', e => {
  e.preventDefault();
  for (const t of e.changedTouches) {
    const idx = touchMap.get(t.identifier);
    if (idx !== undefined) {
      release(idx);
      touchMap.delete(t.identifier);
    }
  }
}, { passive: false });

document.addEventListener('touchcancel', e => {
  for (const t of e.changedTouches) {
    const idx = touchMap.get(t.identifier);
    if (idx !== undefined) {
      release(idx);
      touchMap.delete(t.identifier);
    }
  }
}, { passive: false });

// --- Mouse events (for desktop) ---
allBtns.forEach(el => {
  const idx = parseInt(el.dataset.btn);
  el.addEventListener('mousedown', e => { e.preventDefault(); press(idx); });
  el.addEventListener('mouseup',   e => { e.preventDefault(); release(idx); });
  el.addEventListener('mouseleave',e => { release(idx); });
});

// --- Reset button ---
const resetBtn = document.getElementById('resetBtn');
function doReset() {
  fetch('/reset', { method: 'POST' }).then(() => {
    resetBtn.classList.add('active');
    setTimeout(() => resetBtn.classList.remove('active'), 200);
  });
}
resetBtn.addEventListener('click', doReset);
resetBtn.addEventListener('touchstart', e => { e.preventDefault(); doReset(); }, { passive: false });

// --- Keyboard mapping ---
const keyMap = {
  'KeyZ': 0, 'KeyX': 1,                    // A, B
  'Tab': 2, 'Enter': 3,                     // Select, Start
  'ArrowUp': 4, 'ArrowDown': 5,             // Up, Down
  'ArrowLeft': 6, 'ArrowRight': 7,          // Left, Right
  'KeyK': 0, 'KeyJ': 1,                     // A, B (alt)
  'KeyW': 4, 'KeyS': 5, 'KeyA': 6, 'KeyD': 7  // WASD
};
document.addEventListener('keydown', e => {
  if (e.code === 'KeyR') { e.preventDefault(); doReset(); return; }
  const idx = keyMap[e.code];
  if (idx !== undefined) { e.preventDefault(); press(idx); }
});
document.addEventListener('keyup', e => {
  const idx = keyMap[e.code];
  if (idx !== undefined) { e.preventDefault(); release(idx); }
});

// --- Screen refresh (poll /screenshot) ---
const img = new Image();
let polling = true;

function pollFrame() {
  if (!polling) return;
  img.onload = () => {
    ctx.drawImage(img, 0, 0, 256, 240);
    requestAnimationFrame(pollFrame);
  };
  img.onerror = () => {
    setTimeout(pollFrame, 500);
  };
  img.src = '/screenshot?t=' + Date.now();
}
pollFrame();

// --- Resize canvas to fit ---
function resize() {
  const area = document.getElementById('screen-area');
  const aw = area.clientWidth;
  const ah = area.clientHeight;
  const scale = Math.min(aw / 256, ah / 240);
  canvas.style.width  = Math.floor(256 * scale) + 'px';
  canvas.style.height = Math.floor(240 * scale) + 'px';
}
window.addEventListener('resize', resize);
resize();
</script>
</body>
</html>`

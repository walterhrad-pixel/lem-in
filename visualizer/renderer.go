package main

// htmlTemplate is the full HTML page served to the browser
// COLONY_DATA_PLACEHOLDER is replaced with JSON-encoded colony data
const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<title>Lem-in Visualizer</title>
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body { background: #0f1117; color: #e2e8f0; font-family: monospace; overflow: hidden; }
  #canvas { display: block; width: 100vw; height: 100vh; }
  #hud {
    position: fixed; top: 16px; left: 50%; transform: translateX(-50%);
    background: rgba(15,17,23,0.85); border: 1px solid #2d3748;
    border-radius: 8px; padding: 8px 20px;
    display: flex; gap: 24px; align-items: center; font-size: 13px;
    z-index: 10;
  }
  #hud span { color: #718096; }
  #hud b { color: #e2e8f0; }
  #done {
    position: fixed; top: 50%; left: 50%; transform: translate(-50%, -50%);
    background: #1a202c; border: 1px solid #4a5568; border-radius: 12px;
    padding: 24px 40px; text-align: center; display: none;
    font-size: 15px; color: #a0aec0; z-index: 20;
  }
  #done b { display: block; font-size: 22px; color: #68d391; margin-bottom: 6px; }
</style>
</head>
<body>
<svg id="canvas" xmlns="http://www.w3.org/2000/svg"></svg>
<div id="hud">
  <span>Turn <b id="turnNum">0</b> / <b id="totalTurns">0</b></span>
  <span>Ants <b id="antCount">0</b></span>
  <span>At exit <b id="atExit">0</b></span>
</div>
<div id="done"><b>Done</b>All ants reached the exit.</div>

<script>
const COLONY = COLONY_DATA_PLACEHOLDER;

const SVG_W = window.innerWidth;
const SVG_H = window.innerHeight;
const PAD   = 80;

// scale room coordinates to SVG canvas size
const xs = COLONY.Rooms.map(r => r.X);
const ys = COLONY.Rooms.map(r => r.Y);
const minX = Math.min(...xs);
const maxX = Math.max(...xs);
const minY = Math.min(...ys);
const maxY = Math.max(...ys);
const rangeX = maxX - minX || 1;
const rangeY = maxY - minY || 1;

function scaleX(x) { return PAD + (x - minX) / rangeX * (SVG_W - PAD * 2); }
function scaleY(y) { return PAD + (y - minY) / rangeY * (SVG_H - PAD * 2); }

// build position map: roomName -> {x, y}
const pos = {};
COLONY.Rooms.forEach(r => { pos[r.Name] = { x: scaleX(r.X), y: scaleY(r.Y) }; });

const svg = document.getElementById('canvas');
svg.setAttribute('viewBox', '0 0 ' + SVG_W + ' ' + SVG_H);

function svgEl(tag, attrs, text) {
  const el = document.createElementNS('http://www.w3.org/2000/svg', tag);
  Object.entries(attrs).forEach(([k, v]) => el.setAttribute(k, v));
  if (text !== undefined) el.textContent = text;
  return el;
}

// draw tunnel lines first so rooms render on top
COLONY.Links.forEach(l => {
  const a = pos[l.From], b = pos[l.To];
  if (!a || !b) return;
  svg.appendChild(svgEl('line', {
    x1: a.x, y1: a.y, x2: b.x, y2: b.y,
    stroke: '#2d3748', 'stroke-width': 2
  }));
});

// draw room circles
const ROOM_R = 22;
COLONY.Rooms.forEach(r => {
  const p       = pos[r.Name];
  if (!p) return;
  const isStart = r.Name === COLONY.Start;
  const isEnd   = r.Name === COLONY.End;
  const fill    = isStart ? '#2b6cb0' : isEnd ? '#276749' : '#1a202c';
  const stroke  = isStart ? '#63b3ed' : isEnd ? '#68d391' : '#4a5568';

  svg.appendChild(svgEl('circle', {
    cx: p.x, cy: p.y, r: ROOM_R,
    fill, stroke, 'stroke-width': 2
  }));
  svg.appendChild(svgEl('text', {
    x: p.x, y: p.y + ROOM_R + 14,
    'text-anchor': 'middle', fill: '#a0aec0',
    'font-size': 11, 'font-family': 'monospace'
  }, r.Name));
});

// ant colours — cycles if more than 12 ants
const COLOURS = [
  '#fc8181','#f6ad55','#faf089','#68d391',
  '#63b3ed','#b794f4','#f687b3','#4fd1c5',
  '#ffffff','#feb2b2','#fbd38d','#c6f6d5'
];

function getColour(id) { return COLOURS[(id - 1) % COLOURS.length]; }

// ant SVG elements created on first move
const antEls = {};
const atExit = new Set();

function ensureAnt(id) {
  if (antEls[id]) return;
  const p = pos[COLONY.Start];
  if (!p) return;
  const circle = svgEl('circle', {
    cx: p.x, cy: p.y, r: 7,
    fill: getColour(id), stroke: '#0f1117', 'stroke-width': 1.5,
    style: 'transition: cx 0.45s ease, cy 0.45s ease;'
  });
  const label = svgEl('text', {
    x: p.x, y: p.y + 1,
    'text-anchor': 'middle', 'dominant-baseline': 'middle',
    fill: '#0f1117', 'font-size': 7, 'font-weight': 'bold',
    style: 'transition: x 0.45s ease, y 0.45s ease; pointer-events: none;'
  }, id);
  svg.appendChild(circle);
  svg.appendChild(label);
  antEls[id] = { circle, label };
}

function moveAnt(id, roomName) {
  ensureAnt(id);
  const p = pos[roomName];
  if (!p || !antEls[id]) return;
  antEls[id].circle.setAttribute('cx', p.x);
  antEls[id].circle.setAttribute('cy', p.y);
  antEls[id].label.setAttribute('x', p.x);
  antEls[id].label.setAttribute('y', p.y + 1);
  if (roomName === COLONY.End) atExit.add(id);
}

// HUD elements
const turnNumEl  = document.getElementById('turnNum');
const totalEl    = document.getElementById('totalTurns');
const antCountEl = document.getElementById('antCount');
const atExitEl   = document.getElementById('atExit');
const doneEl     = document.getElementById('done');

totalEl.textContent    = COLONY.Turns ? COLONY.Turns.length : 0;
antCountEl.textContent = COLONY.Ants || 0;

// receive turns from server via Server-Sent Events
let turnIndex = 0;
const es = new EventSource('/turns');

es.onmessage = function(e) {
  try {
    const moves = JSON.parse(e.data);
    if (!moves || !Array.isArray(moves)) return;
    turnIndex++;
    turnNumEl.textContent = turnIndex;
    moves.forEach(m => moveAnt(m.Ant, m.Room));
    atExitEl.textContent = atExit.size;
    if (atExit.size >= COLONY.Ants) {
      es.close();
      setTimeout(() => { doneEl.style.display = 'block'; }, 600);
    }
  } catch(err) {
    console.error('turn parse error:', err);
  }
};

es.onerror = function() {
  es.close();
  if (atExit.size >= COLONY.Ants) {
    doneEl.style.display = 'block';
  }
};
</script>
</body>
</html>`
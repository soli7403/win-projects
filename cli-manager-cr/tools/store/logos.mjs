// Microsoft Store "Windows 및 Xbox 이미지"(D81, 2026-12-06 Xbox 3종·규칙 맞춤 D214): build/appicon.png 와 배경 무늬를 Edge headless 로 그린다.
// 규칙(learn.microsoft.com … /msix/screenshots-and-images): 글자·핵심 그림은 아래쪽 1/3 에 두지 않는다(덮개가 올라옴).
//   16:9 슈퍼 히어로·Xbox 추천 프로모션 정사각형은 제목 글자 없이(히어로는 앱 화면도 넣지 않는다),
//   Xbox 브랜드 키 아트·Xbox 제목 히어로는 제목을 위쪽 2/3 에 꼭 넣는다. 포스터·박스 아트는 제목을 넣어도 된다(넣으면 위쪽 2/3).
// 300x300 타일 아이콘은 ffmpeg 로 줄인다.  사용: node tools/store/logos.mjs  → docs/store/logos/
import { spawn, execFileSync } from 'node:child_process';
import { readFileSync, writeFileSync, mkdirSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..', '..');
const out = join(root, 'docs', 'store', 'logos');
mkdirSync(out, { recursive: true });
const iconPath = join(root, 'build', 'appicon.png');
const icon = 'data:image/png;base64,' + readFileSync(iconPath).toString('base64');

// 배경 무늬: 서버(점)와 연결(선) — 글자 없는 그림. 같은 씨앗이면 늘 같은 그림.
function network(w, h, seed) {
  let s = seed;
  const rnd = () => ((s = (s * 1103515245 + 12345) % 2147483648) / 2147483648);
  const n = Math.round((w * h) / 52000);
  const pts = Array.from({ length: n }, () => ({ x: rnd() * w, y: rnd() * h * 0.95, r: 2 + rnd() * 4 }));
  const reach = Math.max(w, h) * 0.16;
  let lines = '';
  for (let i = 0; i < n; i++)
    for (let j = i + 1; j < n; j++) {
      const d = Math.hypot(pts[i].x - pts[j].x, pts[i].y - pts[j].y);
      if (d < reach) lines += `<line x1="${pts[i].x.toFixed(1)}" y1="${pts[i].y.toFixed(1)}" x2="${pts[j].x.toFixed(1)}" y2="${pts[j].y.toFixed(1)}" stroke-opacity="${(0.22 * (1 - d / reach)).toFixed(3)}"/>`;
    }
  const dots = pts.map((p) => `<circle cx="${p.x.toFixed(1)}" cy="${p.y.toFixed(1)}" r="${p.r.toFixed(1)}" fill-opacity="${(0.25 + p.r / 14).toFixed(2)}"/>`).join('');
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}"><g stroke="#9db8ff" stroke-width="1.4">${lines}</g><g fill="#9db8ff">${dots}</g></svg>`;
}

// 공통 판: 아이콘(+제목·부제)을 위쪽 2/3 의 가운데(세로 약 36%)에 놓고, 아래쪽 1/3 은 어두운 배경만 둔다.
function art(w, h, { iconSize, title = 0, tag = 0, gap = 0, seed = 7, centerY = 0.36 }) {
  const svg = 'data:image/svg+xml;base64,' + Buffer.from(network(w, h, seed)).toString('base64');
  const glow = Math.round(Math.max(w, h) * 0.55);
  return `<!doctype html><html><head><meta charset="utf-8"><style>
html,body{margin:0;width:${w}px;height:${h}px;overflow:hidden}
body{position:relative;font-family:'Segoe UI',sans-serif;
 background:linear-gradient(180deg,#132447 0%,#0f1a33 55%,#0b0e14 100%)}
.net{position:absolute;inset:0;background:url(${svg}) no-repeat;opacity:.9;
 -webkit-mask-image:radial-gradient(ellipse ${Math.round(Math.min(w, h) * 0.62)}px ${Math.round(Math.min(w, h) * 0.5)}px at 50% ${centerY * 100}%,transparent 0%,transparent 55%,#000 100%);
 mask-image:radial-gradient(ellipse ${Math.round(Math.min(w, h) * 0.62)}px ${Math.round(Math.min(w, h) * 0.5)}px at 50% ${centerY * 100}%,transparent 0%,transparent 55%,#000 100%)}
.glow{position:absolute;left:50%;top:${centerY * 100}%;width:${glow}px;height:${glow}px;transform:translate(-50%,-50%);
 background:radial-gradient(circle,rgba(52,98,190,.55) 0%,rgba(36,68,126,.25) 40%,rgba(15,17,21,0) 70%)}
.fade{position:absolute;left:0;right:0;bottom:0;height:40%;background:linear-gradient(180deg,rgba(11,14,20,0),rgba(11,14,20,.85))}
.mid{position:absolute;left:0;right:0;top:${centerY * 100}%;transform:translateY(-50%);display:flex;flex-direction:column;align-items:center;gap:${gap}px}
img{width:${iconSize}px;height:${iconSize}px;filter:drop-shadow(0 ${iconSize / 20}px ${iconSize / 9}px rgba(0,0,0,.5))}
.name{color:#fff;font-weight:700;font-size:${title}px;letter-spacing:-.01em;line-height:1;text-shadow:0 4px 18px rgba(0,0,0,.45)}
.tag{color:#b9cdff;font-weight:600;font-size:${tag}px;letter-spacing:.03em;line-height:1}
</style></head><body><div class="net"></div><div class="glow"></div><div class="fade"></div>
<div class="mid"><img src="${icon}">${title ? '<div class="name">DariTerm</div>' : ''}${tag ? '<div class="tag">SSH · Telnet · Serial · SFTP</div>' : ''}</div></body></html>`;
}

// Xbox 제목 히어로(제목 필수, 앱 화면 금지 규칙 없음): 왼쪽에 아이콘·제목, 오른쪽에 실제 실행 화면. 모두 위쪽 2/3(y<720) 안에.
const appShot = 'data:image/png;base64,' + readFileSync(join(root, 'docs', 'store', 'screenshots', 'en', '01-split-broadcast.png')).toString('base64');
const titledHero = `<!doctype html><html><head><meta charset="utf-8"><style>
html,body{margin:0;width:1920px;height:1080px;overflow:hidden}
body{position:relative;font-family:'Segoe UI',sans-serif;background:linear-gradient(180deg,#132447 0%,#0f1a33 55%,#0b0e14 100%)}
.glow{position:absolute;left:-200px;top:-260px;width:1300px;height:1300px;background:radial-gradient(circle,rgba(52,98,190,.5) 0%,rgba(36,68,126,.2) 40%,rgba(15,17,21,0) 70%)}
.side{position:absolute;left:96px;top:120px;width:560px;height:580px;display:flex;flex-direction:column;align-items:flex-start;justify-content:center;gap:30px}
.side img{width:190px;height:190px;filter:drop-shadow(0 10px 22px rgba(0,0,0,.5))}
.name{color:#fff;font-weight:700;font-size:118px;letter-spacing:-.01em;line-height:1;text-shadow:0 4px 18px rgba(0,0,0,.45)}
.tag{color:#b9cdff;font-weight:600;font-size:40px;letter-spacing:.03em;line-height:1}
.shot{position:absolute;left:700px;top:78px;width:1124px;border-radius:14px;border:2px solid rgba(157,184,255,.35);box-shadow:0 36px 80px rgba(0,0,0,.6)}
</style></head><body><div class="glow"></div>
<div class="side"><img src="${icon}"><div class="name">DariTerm</div><div class="tag">SSH · Telnet · Serial · SFTP</div></div>
<img class="shot" src="${appShot}"></body></html>`;

const shots = [
  // Windows (Xbox 에도 쓰임)
  { file: 'poster-1440x2160.png', w: 1440, h: 2160, html: art(1440, 2160, { iconSize: 640, title: 170, tag: 60, gap: 64, seed: 11, centerY: 0.34 }) },
  { file: 'box-1080x1080.png', w: 1080, h: 1080, html: art(1080, 1080, { iconSize: 380, title: 112, gap: 40, seed: 5, centerY: 0.36 }) },
  { file: 'hero-1920x1080.png', w: 1920, h: 1080, html: art(1920, 1080, { iconSize: 380, seed: 3, centerY: 0.4 }) }, // 글자·앱 화면 없이
  // Xbox
  { file: 'xbox-keyart-584x800.png', w: 584, h: 800, html: art(584, 800, { iconSize: 230, title: 68, tag: 22, gap: 24, seed: 19, centerY: 0.34 }) },
  { file: 'xbox-titled-hero-1920x1080.png', w: 1920, h: 1080, html: titledHero },
  { file: 'xbox-promo-1080x1080.png', w: 1080, h: 1080, html: art(1080, 1080, { iconSize: 420, seed: 29, centerY: 0.4 }) }, // 제목 없이
];

const edge = 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe';
const prof = join(process.env.TEMP, 'dariterm-logo-' + Date.now());
mkdirSync(prof, { recursive: true });
const proc = spawn(edge, ['--headless=new', '--remote-debugging-port=9338', `--user-data-dir=${prof}`, '--hide-scrollbars', 'about:blank'], { stdio: 'ignore' });
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
try {
  let targets;
  for (let i = 0; i < 50; i++) {
    try { targets = await (await fetch('http://127.0.0.1:9338/json')).json(); if (targets.some((t) => t.type === 'page')) break; } catch {}
    await sleep(200);
  }
  const ws = new WebSocket(targets.find((t) => t.type === 'page').webSocketDebuggerUrl);
  await new Promise((r) => ws.addEventListener('open', r));
  let id = 0;
  const pending = new Map();
  ws.addEventListener('message', (e) => { const m = JSON.parse(e.data); if (m.id && pending.has(m.id)) { pending.get(m.id)(m); pending.delete(m.id); } });
  const send = (method, params = {}) => new Promise((r) => { const n = ++id; pending.set(n, r); ws.send(JSON.stringify({ id: n, method, params })); });

  for (const s of shots) {
    await send('Emulation.setDeviceMetricsOverride', { width: s.w, height: s.h, deviceScaleFactor: 1, mobile: false });
    // 스크린샷이 든 페이지는 data: 주소 한도(약 2MB)를 넘어 깨지므로 임시 파일로 연다.
    const htmlFile = join(prof, s.file.replace(/\.png$/, '.html'));
    writeFileSync(htmlFile, s.html);
    await send('Page.navigate', { url: pathToFileURL(htmlFile).href });
    await sleep(1800);
    const r = await send('Page.captureScreenshot', { format: 'png' });
    writeFileSync(join(out, s.file), Buffer.from(r.result.data, 'base64'));
    console.log('saved', s.file);
  }
  ws.close();
} finally {
  // proc.kill 은 Edge 의 하위 프로세스를 남긴다 — 나무째 끈다.
  try { execFileSync('taskkill', ['/PID', String(proc.pid), '/T', '/F'], { stdio: 'ignore' }); } catch {}
}

// 1:1 앱 타일 아이콘 300x300 (투명 모서리 유지)
execFileSync('ffmpeg', ['-v', 'error', '-y', '-i', iconPath, '-vf', 'scale=300:300:flags=lanczos', join(out, 'tile-300x300.png')]);
console.log('saved tile-300x300.png');

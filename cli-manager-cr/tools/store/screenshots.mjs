// Microsoft Store 스크린샷 (D81): 개발 서버(가짜 데이터, frontend/src/ipc/fakeBackend.ts)를 Edge headless 로 열어 1920x1080(CSS 1280x720 x1.5) 9장을 찍는다
// (08 모니터링 창·09 통합 로그 창은 1.3.0 에 더함 — 가짜 백엔드의 촬영용 손잡이 __dtFakeMonHistoryMin·demo.mlogLines 를 쓴다).
// 사용: (cd frontend && npx vite --port 5179) 를 띄운 뒤  node tools/store/screenshots.mjs http://localhost:5179/ docs/store/screenshots/en en   (ko 도 같게)
import { spawn, execFileSync } from 'node:child_process';
import { writeFileSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';

const [url, out, lang] = process.argv.slice(2);
const L = JSON.parse((await import('node:fs')).readFileSync(new URL('../../locales/' + lang + '.json', import.meta.url), 'utf8'));
mkdirSync(out, { recursive: true });
const edge = 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe';
const prof = join(process.env.TEMP, 'dariterm-shot-store-' + Date.now());
mkdirSync(prof, { recursive: true });
const proc = spawn(edge, ['--headless=new', '--remote-debugging-port=9337', `--user-data-dir=${prof}`, '--window-size=1920,1200', lang === 'ko' ? '--lang=ko-KR' : '--lang=en-US', 'about:blank'], { stdio: 'ignore' });
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
let targets;
for (let i = 0; i < 50; i++) {
  try { targets = await (await fetch('http://127.0.0.1:9337/json')).json(); if (targets.some((t) => t.type === 'page')) break; } catch {}
  await sleep(200);
}
const page = targets.find((t) => t.type === 'page');
const ws = new WebSocket(page.webSocketDebuggerUrl);
await new Promise((r) => ws.addEventListener('open', r));
let id = 0;
const pending = new Map();
ws.addEventListener('message', (e) => { const m = JSON.parse(e.data); if (m.id && pending.has(m.id)) { pending.get(m.id)(m); pending.delete(m.id); } });
const send = (method, params = {}) => new Promise((r) => { const n = ++id; pending.set(n, r); ws.send(JSON.stringify({ id: n, method, params })); });
const ev = async (expr) => (await send('Runtime.evaluate', { expression: expr, awaitPromise: true, returnByValue: true })).result?.result?.value;
const snap = async (name) => {
  const s = await send('Page.captureScreenshot', { format: 'png' });
  writeFileSync(join(out, name), Buffer.from(s.result.data, 'base64'));
  console.log('saved', name);
};
const clickText = (sel, text) => ev(`(() => { const b = [...document.querySelectorAll(${JSON.stringify(sel)})].find((x) => x.textContent.trim().includes(${JSON.stringify(text)})); if (!b) return false; b.click(); return true; })()`);
const clickSel = (sel) => ev(`(() => { const b = document.querySelector(${JSON.stringify(sel)}); if (!b) return false; b.click(); return true; })()`);
const key = async (k, code, mods = 0, vk = 0) => {
  await send('Input.dispatchKeyEvent', { type: 'keyDown', key: k, code, modifiers: mods, windowsVirtualKeyCode: vk });
  await send('Input.dispatchKeyEvent', { type: 'keyUp', key: k, code, modifiers: mods, windowsVirtualKeyCode: vk });
};
const ALT = 1, CTRL = 2, SHIFT = 8;
const esc = () => key('Escape', 'Escape', 0, 27);


await send('Emulation.setDeviceMetricsOverride', { width: 1280, height: 720, deviceScaleFactor: 1.5, mobile: false });
await send('Emulation.setEmulatedMedia', { features: [{ name: 'prefers-color-scheme', value: 'dark' }] });
await send('Page.navigate', { url });
await sleep(2500);
console.log('lang', await clickText('.lang-item', lang === 'ko' ? '한국어' : 'English'));
await sleep(500);
await clickSel('.lock-actions .btn.primary');
await sleep(800);
await clickSel('.lock-actions .btn.primary');
await sleep(1200);
console.log('pw', await ev(`(() => { const els = [...document.querySelectorAll('input[type=password]')]; els.forEach((el) => { Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, 'Correct-Horse-9'); el.dispatchEvent(new Event('input', { bubbles: true })); }); return els.length; })()`));
await clickSel('form button[type=submit]');
await sleep(2500);
await clickSel('.lock-card input[type=checkbox]');
await sleep(300);
await ev(`[...document.querySelectorAll('.lock-card button')].pop()?.click()`);
await sleep(1800);
await snap('04-servers.png');

console.log('add', await clickText('.sidebar .btn', L['sb.addServer']));
await sleep(900);
await snap('05-add-server.png');
await esc(); await sleep(500);

console.log('import', await clickText('.sidebar .btn', L['sb.import']));
await sleep(1500);
await snap('06-import.png');
await esc(); await sleep(500);

console.log('open', await clickText('.recent-grid > *', 'web-prod-01'));
await sleep(2000);
await key('S', 'KeyS', CTRL | SHIFT, 83);
await sleep(1500);
await snap('02-sftp.png');
await key('S', 'KeyS', CTRL | SHIFT, 83);
await sleep(500);

await key('D', 'KeyD', CTRL | SHIFT, 68); await sleep(1500);
await key('E', 'KeyE', CTRL | SHIFT, 69); await sleep(1500);
await key('B', 'KeyB', CTRL | SHIFT, 66); await sleep(4500); // 알림 토스트가 사라질 때까지
const typeLine = async (txt) => { await send('Input.insertText', { text: txt }); await sleep(200); await send('Input.dispatchKeyEvent', { type: 'keyDown', key: 'Enter', code: 'Enter', windowsVirtualKeyCode: 13, text: String.fromCharCode(13) }); await send('Input.dispatchKeyEvent', { type: 'keyUp', key: 'Enter', code: 'Enter', windowsVirtualKeyCode: 13 }); await sleep(500); };
await typeLine('uptime -p');
await typeLine('df -h');
await typeLine('systemctl is-active nginx');
await sleep(800);
await snap('01-split-broadcast.png');

await key('k', 'KeyK', CTRL, 75); await sleep(900);
await ev(`(() => { const el = document.activeElement; if (!el || el.tagName !== 'INPUT') return false; Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, 'prod'); el.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`);
await sleep(700);
await snap('03-quick-connect.png');
await esc(); await sleep(500);

console.log('settings', await clickSel(`button[aria-label="${L['settings.title']}"]`));
await sleep(1200);
await snap('07-settings.png');
await esc(); await sleep(500);

// 1.3.0: 별도 창 두 개(모니터링 D183·통합 로그 D188). 개발 서버에서는 창마다 가짜 백엔드가 따로라, 그 창에서 데모 세션을 열어 넣는다.
const base = url.replace(/\/?$/, '/');
const openDemo = (list) => `(async () => {
  const { getBackend, initBackend } = await import('/src/ipc/backend.ts');
  await initBackend();
  const b = getBackend();
  // 보조 창은 저장된 설정의 언어를 따르는데, 이 페이지의 가짜 저장소는 첫 실행 상태라 비어 있다 — 촬영 언어로 맞춘다.
  const { useLang } = await import('/src/i18n/index.ts');
  useLang.getState().setLang(${JSON.stringify(lang)});
  const ids = [];
  for (const a of ${JSON.stringify(list)}) ids.push((await b.invoke('session.open', [a])).id);
  await new Promise((r) => setTimeout(r, 300));
  window.__dtShot = { b, ids };
  return ids.length;
})()`;
const demoHosts = [
  { hostId: 'h-1' }, { hostId: 'h-2' }, { hostId: 'h-3' },
  { adhoc: { host: 'api-prod-02' } }, { adhoc: { host: 'cache-01' } }, { adhoc: { host: 'batch-01' } },
];

await send('Page.navigate', { url: base + '?view=monitor' });
await sleep(2500);
console.log('monitor sessions', await ev(openDemo(demoHosts)));
// 가짜 백엔드가 지난 20분 기록을 미리 채운다(__dtFakeMonHistoryMin). 디스크 값은 첫 표본 몇 초 뒤에 온다.
await ev(`(async () => { window.__dtFakeMonHistoryMin = 20; for (const id of window.__dtShot.ids) await window.__dtShot.b.invoke('monitor.add', [id]); return true; })()`);
await sleep(12000);
await snap('08-monitor.png');

await send('Page.navigate', { url: base + '?view=mergedlog' });
await sleep(2500);
console.log('mlog sessions', await ev(openDemo([{ hostId: 'h-1' }, { hostId: 'h-2' }, { hostId: 'h-3' }])));
await ev(`(async () => { for (const id of window.__dtShot.ids) await window.__dtShot.b.invoke('mlog.add', [id]); return true; })()`);
await sleep(500);
// 줄은 시각을 정해 한 번에 보낸다(헤드리스 브라우저는 타이머를 늦춰 시각 간격이 1초로 벌어진다). 세 서버의 로그가 받은 순서대로 섞인다.
await ev(`(async () => {
  const [web, db, app] = window.__dtShot.ids;
  const pad = (n, w = 2) => String(n).padStart(w, '0');
  const now = Date.now();
  const paths = ['/api/orders', '/api/orders/1042', '/healthz', '/api/cart', '/static/app.js', '/api/login', '/api/products?page=2'];
  const codes = [200, 200, 200, 201, 304, 200, 404, 200, 502];
  const rows = [];
  let at = now - 46 * 180;
  for (let i = 0; i < 46; i++) {
    at += 60 + (i * 53) % 240;
    const d = new Date(at);
    const clock = pad(d.getHours()) + ':' + pad(d.getMinutes()) + ':' + pad(d.getSeconds()) + '.' + pad(d.getMilliseconds(), 3);
    const k = (i * 7) % 3;
    let id, line;
    if (k === 0) { id = web; line = '10.0.8.' + (20 + i % 9) + ' - - "GET ' + paths[i % paths.length] + ' HTTP/1.1" ' + codes[i % codes.length] + ' ' + (512 + i * 37) + ' ' + (3 + i * 7 % 40) + 'ms'; }
    else if (k === 1) { id = app; line = clock + (i % 11 === 4 ? ' ERROR' : i % 7 === 3 ? ' WARN ' : ' INFO ') + ' order-service ' + (i % 11 === 4 ? 'payment gateway timeout after 3000ms (order=1042, retry=1)' : i % 7 === 3 ? 'slow query 1.8s on orders_by_user' : 'order ' + (1030 + i) + ' created, total=' + (i * 13 % 90 + 10) + '.00 USD'); }
    else { id = db; line = clock + ' [21' + (40 + i % 9) + '] LOG:  ' + (i % 8 === 2 ? 'checkpoint complete: wrote 1840 buffers (11.2%)' : 'duration: ' + (i * 7 % 60 + 2) + '.' + (i % 9) + '31 ms  statement: SELECT * FROM orders WHERE user_id = ' + (100 + i)); }
    rows.push([id, at, line]);
  }
  await window.__dtShot.b.invoke('demo.mlogLines', [rows]);
  return rows.length;
})()`);
await sleep(1500);
await snap('09-merged-log.png');

ws.close();
// proc.kill() 은 Edge 의 하위 프로세스를 남긴다(실행마다 십여 개) — Windows 에서는 프로세스 나무째 끈다.
if (process.platform === 'win32') { try { execFileSync('taskkill', ['/PID', String(proc.pid), '/T', '/F'], { stdio: 'ignore' }); } catch {} } else proc.kill();

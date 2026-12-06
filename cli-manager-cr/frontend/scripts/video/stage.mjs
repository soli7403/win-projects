// 설명서 그림·사용법 영상 공용 무대 (Windows 판 기준, D195).
// vite 개발 서버(가짜 백엔드) 화면을 iframe 에 넣고, 바깥에 Windows 11 창 제목 줄과
// 영상용 표시층(가짜 커서·클릭 물결·단축키·자막·제목 카드)을 둔다. 실제 서버·보관함은 읽지 않는다.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { chromium, webkit } from 'playwright-core';
import { createServer } from 'vite';

const HERE = path.dirname(fileURLToPath(import.meta.url));
export const FRONTEND = path.resolve(HERE, '..', '..');
export const ROOT = path.resolve(FRONTEND, '..');
export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

const ICON = fs.readFileSync(path.join(ROOT, 'build', 'appicon.png')).toString('base64');

export async function startServer(port = 5311) {
  const server = await createServer({
    root: FRONTEND,
    configFile: path.join(FRONTEND, 'vite.config.ts'),
    logLevel: 'warn',
    server: { host: '127.0.0.1', port, strictPort: false },
  });
  await server.listen();
  const url = server.resolvedUrls?.local?.[0];
  if (!url) throw new Error('vite 개발 서버 주소가 없다');
  return { server, url: url.endsWith('/') ? url : url + '/' };
}

// mac: 맥 판 그림(D212) — 앱과 같은 WebKit 으로 띄워(맥에서 navigator.platform 이 Mac) 화면이 ⌘ 표기·맥 문구로 그려진다.
export function launch(headed = false, mac = false) {
  return mac ? webkit.launch({ headless: !headed }) : chromium.launch({ channel: 'msedge', headless: !headed });
}

// 맥 창 제목 줄: 왼쪽 신호등 단추 셋, 가운데 제목(어두운 테마).
const MAC_CAP = `#cap{height:28px;justify-content:center;position:relative;background:#2c2c2e;color:#d1d1d6;border-bottom:1px solid #111;font:600 13px -apple-system,'SF Pro Text','Apple SD Gothic Neo',sans-serif}
#cap .lights{position:absolute;left:12px;top:8px;display:flex;gap:8px}
#cap .lights i{width:12px;height:12px;border-radius:50%;display:block}
#cap .t{flex:none}`;

function stageHtml(src, title, strip, mac = false) {
  return `<!doctype html><html><head><meta charset="utf-8"><style>
html,body{margin:0;height:100%;overflow:hidden;background:#1f1f1f;font-family:'Segoe UI Variable Text','Segoe UI','Malgun Gothic',sans-serif}
#win{position:absolute;inset:0;display:flex;flex-direction:column}
#cap{height:32px;flex:none;display:flex;align-items:center;background:#ffffff;color:#1a1a1a;font-size:12px;user-select:none;border-bottom:1px solid #e5e5e5}
#cap img{width:16px;height:16px;margin:0 8px 0 10px}
#cap .t{flex:1}
#cap .b{width:46px;height:32px;display:flex;align-items:center;justify-content:center;font-family:'Segoe Fluent Icons','Segoe MDL2 Assets';font-size:10px;color:#1a1a1a}
iframe{flex:1;border:0;width:100%;display:block;background:#0b0f17}
#ov{position:absolute;inset:0;pointer-events:none;z-index:10}
#cur{position:absolute;left:0;top:0;width:22px;height:22px;transform:translate(-2px,-1px);display:none;filter:drop-shadow(0 1px 2px rgba(0,0,0,.45))}
.rip{position:absolute;width:14px;height:14px;margin:-7px 0 0 -7px;border-radius:50%;border:3px solid #fbbf24;animation:rip .6s ease-out forwards}
@keyframes rip{to{transform:scale(3.2);opacity:0}}
#keys{position:absolute;left:50%;top:46px;transform:translateX(-50%);display:none;gap:6px;padding:8px 12px;border-radius:12px;background:rgba(15,23,42,.88);box-shadow:0 6px 24px rgba(0,0,0,.4)}
#keys span{min-width:24px;padding:5px 10px;border-radius:7px;background:#f8fafc;color:#0f172a;font:600 18px 'Segoe UI','Malgun Gothic';text-align:center;box-shadow:inset 0 -3px 0 #cbd5e1}
#keys i{color:#e2e8f0;font:600 18px 'Segoe UI';align-self:center;font-style:normal}
#sub{position:absolute;left:50%;bottom:34px;transform:translateX(-50%);max-width:88%;display:none;padding:9px 20px;border-radius:10px;background:rgba(0,0,0,.78);color:#fff;font:600 23px/1.4 'Malgun Gothic','Segoe UI';text-align:center;letter-spacing:-.2px;white-space:pre-line}
#hl{position:absolute;display:none;border:3px solid #fbbf24;border-radius:8px;box-shadow:0 0 0 4000px rgba(0,0,0,.28);animation:hl 1.2s ease-in-out infinite}
@keyframes hl{50%{border-color:#fde68a}}
#card{position:absolute;inset:0;display:none;flex-direction:column;align-items:center;justify-content:center;background:radial-gradient(circle at 30% 20%,#1e3a8a,#0b1020 70%);color:#fff;text-align:center}
#card img{width:96px;height:96px;margin-bottom:18px}
#card .k{font:700 18px 'Segoe UI';letter-spacing:.2em;color:#93c5fd}
#card h1{font:800 50px/1.25 'Malgun Gothic','Segoe UI';margin:10px 40px}
#card p{font:500 24px/1.5 'Malgun Gothic','Segoe UI';color:#cbd5e1;margin:6px 60px;white-space:pre-line}
#card .w{margin-top:26px;font:600 16px 'Segoe UI','Malgun Gothic';color:#94a3b8}
${mac ? MAC_CAP : ''}
${strip ? `#win{bottom:58px} #sub{left:0;right:0;bottom:0;height:58px;max-width:none;transform:none;border-radius:0;padding:0 24px;background:#0b0b0f;display:flex!important;align-items:center;justify-content:center;font-size:24px;border-top:1px solid #222}` : ''}
</style></head><body>
<div id="win">${mac
  ? `<div id="cap"><span class="lights"><i style="background:#ff5f57"></i><i style="background:#febc2e"></i><i style="background:#28c840"></i></span><span class="t">${title}</span></div>`
  : `<div id="cap"><img src="data:image/png;base64,${ICON}"><span class="t">${title}</span>
<span class="b">&#xE921;</span><span class="b">&#xE922;</span><span class="b">&#xE8BB;</span></div>`}
<iframe name="app" src="${src}"></iframe></div>
<div id="ov">
<div id="hl"></div>
<svg id="cur" viewBox="0 0 22 22"><path d="M2 1 L2 18 L6.5 14 L9.6 21 L12.6 19.7 L9.6 13 L15.6 13 Z" fill="#fff" stroke="#000" stroke-width="1.3" stroke-linejoin="round"/></svg>
<div id="keys"></div><div id="sub"></div>
<div id="card"><img src="data:image/png;base64,${ICON}"><div class="k"></div><h1></h1><p></p><div class="w"></div></div>
</div>
<script>
const $=(id)=>document.getElementById(id);
let cx=640,cy=420;
window.__ov={
  cursor(on){$('cur').style.display=on?'block':'none'; this.place(cx,cy);},
  place(x,y){cx=x;cy=y;const c=$('cur');c.style.left=x+'px';c.style.top=y+'px';},
  move(x,y,ms){const x0=cx,y0=cy,t0=performance.now();return new Promise((r)=>{const f=(t)=>{let k=Math.min(1,(t-t0)/ms);k=k<.5?2*k*k:1-Math.pow(-2*k+2,2)/2;this.place(x0+(x-x0)*k,y0+(y-y0)*k);if(k<1)requestAnimationFrame(f);else r();};requestAnimationFrame(f);});},
  ripple(){const d=document.createElement('div');d.className='rip';d.style.left=cx+'px';d.style.top=cy+'px';$('ov').appendChild(d);setTimeout(()=>d.remove(),700);},
  keys(list){const k=$('keys');if(!list){k.style.display='none';return;}k.innerHTML=list.map((s)=>'<span>'+s+'</span>').join('<i>+</i>');k.style.display='flex';},
  sub(text){const s=$('sub');if(!text){s.textContent='';s.style.display='none';return;}s.textContent=text;s.style.display='block';},
  hl(r){const h=$('hl');if(!r){h.style.display='none';return;}const p=6;h.style.left=(r.x-p)+'px';h.style.top=(r.y-p)+'px';h.style.width=(r.width+2*p)+'px';h.style.height=(r.height+2*p)+'px';h.style.display='block';},
  card(c){const e=$('card');if(!c){e.style.display='none';return;}e.querySelector('.k').textContent=c.kicker||'';e.querySelector('h1').textContent=c.title||'';e.querySelector('p').textContent=c.sub||'';e.querySelector('.w').textContent=c.foot||'';e.style.display='flex';},
};
</script></body></html>`;
}

/** 무대 하나(브라우저 컨텍스트 + 창 틀 + 앱 iframe). */
export async function openStage(browser, url, opt) {
  // strip: 영상용 — 창 아래에 자막 띠를 따로 둬 앱 화면을 가리지 않는다.
  const { lang, theme = 'dark', view = '', title = 'DariTerm', width = 1536, height = 864, scale = 1.25, strip = false, mac = false } = opt;
  const context = await browser.newContext({
    viewport: { width, height },
    deviceScaleFactor: scale,
    colorScheme: theme,
    locale: lang === 'ko' ? 'ko-KR' : 'en-US',
    timezoneId: 'Asia/Seoul',
  });
  await context.addInitScript(() => {
    try {
      localStorage.setItem('dariterm.helpCapture', '1');
    } catch {
      /* 손잡이 없이 시간 초과로 멈춘다 */
    }
    window.__dtFakeRich = true;
    // 헤드리스 Edge 의 WebGL 은 터미널 줄을 다 그리지 않는 일이 있다 — 촬영 때는 DOM 그리기(앱이 WebGL 을 못 쓸 때와 같은 길)를 쓴다.
    window.WebGL2RenderingContext = undefined;
  });
  const page = await context.newPage();
  const errors = [];
  page.on('pageerror', (e) => errors.push(e.message));
  const stageUrl = url + '__stage.html';
  await page.route(stageUrl, (r) => r.fulfill({ contentType: 'text/html; charset=utf-8', body: stageHtml(view ? `/?view=${view}` : '/', title, strip, mac) }));
  await page.goto(stageUrl, { timeout: 90000 }); // vite 가 처음 의존성을 묶는 동안은 30초를 넘기기도 한다
  const app = page.frame({ name: 'app' });
  await app.waitForFunction(() => !!window.__dtHelpCapture, null, { timeout: 30_000 });
  if (!view) await app.waitForFunction(() => window.__dtHelpCapture.app.getState().booted, null, { timeout: 30_000 });
  return new Stage(context, page, app, errors, lang, mac);
}

export class Stage {
  constructor(context, page, app, errors, lang, mac = false) {
    this.mac = mac;
    this.context = context;
    this.page = page;
    this.app = app;
    this.errors = errors;
    this.lang = lang;
    this.L = JSON.parse(fs.readFileSync(path.join(ROOT, 'locales', `${lang}.json`), 'utf8'));
  }

  /** 앱 iframe 안에서 함수 실행(손잡이 h = window.__dtHelpCapture). */
  h(fn, arg) {
    return this.app.evaluate(`(${fn.toString()})(window.__dtHelpCapture, ${JSON.stringify(arg ?? null)})`);
  }

  ov(method, ...args) {
    return this.page.evaluate(([m, a]) => window.__ov[m](...a), [method, args]);
  }

  async settle(ms = 300) {
    await this.app.evaluate(() => document.fonts?.ready);
    await this.app.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))));
    await sleep(ms);
  }

  async shot(file, clip) {
    fs.mkdirSync(path.dirname(file), { recursive: true });
    await this.settle();
    await this.page.screenshot({ path: file, animations: 'disabled', caret: 'hide', ...(clip ? { clip } : {}) });
  }

  /** 앱 안 요소(선택자 + 글자 포함)의 화면 위치. 없으면 오류. */
  async box(selector, text, nth = 0) {
    let loc = this.app.locator(selector);
    if (text) loc = loc.filter({ hasText: text });
    loc = nth === -1 ? loc.last() : loc.nth(nth);
    await loc.waitFor({ state: 'visible', timeout: 10_000 });
    const b = await loc.boundingBox();
    if (!b) throw new Error(`위치를 모른다: ${selector} ${text ?? ''}`);
    return b;
  }

  /** 가짜 커서를 옮기고(ms) 진짜 마우스도 그 자리로. */
  async moveTo(x, y, ms = 650) {
    await this.ov('move', x, y, ms);
    await this.page.mouse.move(x, y);
  }

  async moveToEl(selector, text, nth = 0, ms = 650) {
    const b = await this.box(selector, text, nth);
    await this.moveTo(b.x + b.width / 2, b.y + b.height / 2, ms);
    return b;
  }

  async click(selector, text, opt = {}) {
    const b = await this.moveToEl(selector, text, opt.nth ?? 0, opt.ms ?? 650);
    await sleep(120);
    await this.ov('ripple');
    await this.page.mouse.click(b.x + b.width / 2, b.y + b.height / 2, opt.button ? { button: opt.button } : undefined);
    return b;
  }

  /** 단축키를 누르며 화면 위에 표시한다. combo 예: 'Control+Shift+B'. */
  async keys(combo, showMs = 1400) {
    const label = combo.split('+').map((k) => ({ Control: 'Ctrl', ArrowRight: '→', ArrowLeft: '←', Enter: 'Enter' }[k] ?? k));
    await this.ov('keys', label);
    await this.page.keyboard.press(combo);
    setTimeout(() => this.ov('keys', null).catch(() => undefined), showMs);
  }

  /** 사람처럼 한 글자씩 친다. */
  async type(text, delay = 55) {
    await this.page.keyboard.type(text, { delay });
  }

  async typeLine(text, delay = 55) {
    await this.type(text, delay);
    await sleep(150);
    await this.page.keyboard.press('Enter');
  }

  /** 같은 무대에서 보조 창 화면으로 바꾼다(영상용: 모니터링·통합 로그 창을 이어서 보인다). */
  async switchView(view, title) {
    await this.page.evaluate(([src, t]) => {
      document.querySelector('#cap .t').textContent = t;
      document.querySelector('iframe').src = src;
    }, [view ? `/?view=${view}` : '/', title]);
    await sleep(400);
    this.app = this.page.frame({ name: 'app' });
    await this.app.waitForFunction(() => !!window.__dtHelpCapture, null, { timeout: 30_000 });
  }

  /** 앱 안의 한 요소를 다른 요소로 끌어 놓는다(HTML5 끌기 — 앱과 같은 길). 가짜 커서가 따라간다. */
  async drag(fromSel, fromText, toSel, toText) {
    const a = await this.moveToEl(fromSel, fromText);
    const b = await this.box(toSel, toText);
    const ax = a.x + a.width / 2;
    const ay = a.y + a.height / 2;
    const bx = b.x + b.width / 2;
    const by = b.y + b.height / 2;
    await this.page.mouse.down();
    const n = 24;
    for (let i = 1; i <= n; i++) {
      const x = ax + ((bx - ax) * i) / n;
      const y = ay + ((by - ay) * i) / n;
      await this.ov('place', x, y);
      await this.page.mouse.move(x, y);
      await sleep(25);
    }
    await sleep(250);
    await this.page.mouse.up();
    await this.ov('ripple');
  }

  /** 앱 안 요소를 노란 테두리로 가리킨다(null 이면 끔). */
  async highlight(selector, text, nth = 0) {
    if (!selector) return this.ov('hl', null);
    const b = await this.box(selector, text, nth);
    return this.ov('hl', { x: b.x, y: b.y, width: b.width, height: b.height });
  }

  async close() {
    await this.context.close().catch(() => undefined);
  }
}

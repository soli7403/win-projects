#!/usr/bin/env node
// 탭이 많아 넘칠 때(D238, spec/ui/shell.md §2.1a, 수용 S6a~S6k)의 화면을 실제 브라우저 배치로 확인한다.
// jsdom 시험(src/screens/TabBar.overflow.test.tsx)은 배치를 흉내 내므로 CSS 가 만드는 문제(짧은 제목 탭의 폭,
// 넘침 판정, 버튼이 가려지는지, 끌 때의 속도)는 여기서만 잡힌다. 탭 막대의 스타일·구조를 고치면 돌린다.
//
// 방식은 help-capture.mjs 와 같다: vite 개발 서버 + 가짜 백엔드 + 이 PC 의 Edge(headless). 실제 서버·보관함은 읽지 않는다.
// 쓰는 법 (frontend 폴더에서):  node scripts/tab-overflow-check.mjs <그림을 둘 폴더>
// 끝에 "n/n 통과"를 찍고, 하나라도 실패하면 종료 코드 1.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright-core';
import { createServer } from 'vite';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const FRONTEND = path.resolve(HERE, '..');
const OUT = process.argv[2];
if (!OUT) throw new Error('출력 폴더를 인자로 준다');
fs.mkdirSync(OUT, { recursive: true });
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const results = [];
const check = (name, ok, detail = '') => {
  results.push({ name, ok });
  console.log(`${ok ? 'PASS' : 'FAIL'}  ${name}${detail ? `  — ${detail}` : ''}`);
};

const server = await createServer({ root: FRONTEND, configFile: path.join(FRONTEND, 'vite.config.ts'), logLevel: 'warn', server: { host: '127.0.0.1', port: 5311, strictPort: false } });
let browser;
try {
  await server.listen();
  const url = server.resolvedUrls.local[0];
  browser = await chromium.launch({ channel: 'msedge', headless: true });
  const context = await browser.newContext({ viewport: { width: 1280, height: 720 }, deviceScaleFactor: 1, colorScheme: 'dark', locale: 'ko-KR' });
  await context.addInitScript(() => {
    localStorage.setItem('dariterm.helpCapture', '1');
    // "ResizeObserver loop …" 같은 오류는 pageerror 로 오지 않고 window 의 error 이벤트로만 온다.
    window.__dtErrors = [];
    window.addEventListener('error', (e) => window.__dtErrors.push(String(e.message)));
  });
  const page = await context.newPage();
  const errors = [];
  page.on('pageerror', (e) => errors.push(e.message));
  const pullErrors = async () => {
    errors.push(...(await page.evaluate(() => window.__dtErrors.splice(0))));
    return errors.length;
  };
  await page.goto(url);
  await page.waitForFunction(() => !!window.__dtHelpCapture && window.__dtHelpCapture.app.getState().booted, null, { timeout: 30_000 });
  const N = 18;
  await page.evaluate(async (n) => {
    const h = window.__dtHelpCapture;
    const st = await h.invoke('vault.status');
    if (!st.initialized) await h.invoke('vault.setup', ['demo-pass-phrase-1234']);
    const colors = ['#ef4444', '', '#22c55e', '', '#3b82f6', ''];
    const hosts = Array.from({ length: n }, (_, i) => ({
      id: `00000000-0000-4000-8000-0000000000${String(i + 10)}`, groupId: null, alias: `250${String(i + 1).padStart(2, '0')}-dc1-msa${String(i + 1).padStart(3, '0')}`, protocol: 'ssh',
      host: `10.0.0.${i + 10}`, port: 22, username: 'mds', authType: 'prompt', tags: [], encoding: 'utf-8', termType: 'xterm-256color', keepaliveSec: 30, forwards: [], sort: i, color: colors[i % colors.length] || undefined,
    }));
    // 제목이 짧은 서버(w1…w45): 탭의 내용 폭이 최소 폭 120 보다 작다.
    for (let i = 0; i < 45; i++) {
      hosts.push({
        id: `00000000-0000-4000-8000-0000000001${String(i + 10)}`, groupId: null, alias: `w${i + 1}`, protocol: 'ssh',
        host: `10.0.1.${i + 10}`, port: 22, username: 'mds', authType: 'prompt', tags: [], encoding: 'utf-8', termType: 'xterm-256color', keepaliveSec: 30, forwards: [], sort: 100 + i,
      });
    }
    await h.app.getState().patchStore({ groups: [], hosts, snippets: [], appUi: { importSuggested: true } });
    await h.saveSettings({ language: 'ko', usage: 'personal', domainNoticeDone: true, theme: 'dark' });
    await h.app.getState().refreshVault();
  }, N);
  await page.waitForSelector('.sidebar', { timeout: 15_000 });
  const ids = Array.from({ length: N }, (_, i) => `00000000-0000-4000-8000-0000000000${String(i + 10)}`);

  const geom = () =>
    page.evaluate(() => {
      const box = (el) => {
        if (!el) return null;
        const r = el.getBoundingClientRect();
        return { l: Math.round(r.left), r: Math.round(r.right), t: Math.round(r.top), b: Math.round(r.bottom) };
      };
      return [...document.querySelectorAll('.tabbar')].map((bar) => {
        const strip = bar.querySelector('.tab-strip');
        const sv = strip.getBoundingClientRect();
        const tabs = [...strip.children];
        return {
          bar: box(bar),
          strip: box(strip),
          scrollLeft: Math.round(strip.scrollLeft),
          max: strip.scrollWidth - strip.clientWidth,
          count: tabs.length,
          tabWidths: [...new Set(tabs.map((t) => Math.round(t.getBoundingClientRect().width)))],
          visible: tabs.filter((t) => { const r = t.getBoundingClientRect(); return r.left >= sv.left - 0.5 && r.right <= sv.right + 0.5; }).map((t) => t.getAttribute('title')),
          active: tabs.find((t) => t.classList.contains('active'))?.getAttribute('title') ?? null,
          order: tabs.map((t) => t.getAttribute('title')),
          nav: [...bar.querySelectorAll('.tab-nav .icon-btn')].map((b) => ({ label: b.getAttribute('aria-label'), disabled: b.disabled, ...box(b) })),
          plus: box(bar.querySelector('[aria-label="새로 연결"]')),
          sftp: box(bar.querySelector('[aria-label="SFTP"]')),
        };
      });
    });
  const inside = (b, bar) => !!b && b.l >= bar.l && b.r <= bar.r && b.r - b.l > 10;
  const shortIds = Array.from({ length: 45 }, (_, i) => `00000000-0000-4000-8000-0000000001${String(i + 10)}`);
  const open = (id) => page.evaluate((x) => window.__dtHelpCapture.openHost(x), id);
  const closeAll = async () => {
    await page.evaluate(async () => { const s = window.__dtHelpCapture.ws.getState(); for (const t of [...s.tabs]) await s.closeTab(t.id, true); });
    await sleep(300);
  };

  // ── 0) 제목이 짧은 탭: 최소 폭 120 을 지키고, 다 들어가면 넘침 버튼이 없다 (red team 높음)
  await open(shortIds[0]);
  await sleep(400);
  let g0 = (await geom())[0];
  check('짧은 제목 탭 1개: 폭 120', g0.tabWidths.length === 1 && g0.tabWidths[0] === 120 && g0.nav.length === 0, `폭 ${g0.tabWidths}`);
  for (const id of shortIds.slice(1, 6)) await open(id);
  await sleep(400);
  g0 = (await geom())[0];
  check('짧은 제목 탭 6개: 넘침 버튼 없음, 모두 보임, 폭 120', g0.nav.length === 0 && g0.visible.length === 6 && g0.tabWidths.every((w) => w === 120) && g0.scrollLeft === 0, `탭 구역 ${g0.strip.r - g0.strip.l}px, 폭 ${g0.tabWidths}, 보이는 탭 ${g0.visible.length}`);
  await page.screenshot({ path: path.join(OUT, '0-short-titles.png') });
  await closeAll();

  // ── 1) 탭 3개: 넘치지 않음
  for (const id of ids.slice(0, 3)) await page.evaluate((x) => window.__dtHelpCapture.openHost(x), id);
  await sleep(400);
  let g = (await geom())[0];
  check('탭 3개: 넘침 버튼 없음', g.nav.length === 0, `탭 폭 ${g.tabWidths}`);
  await page.screenshot({ path: path.join(OUT, '1-few.png') });

  // ── 2) 탭 18개: 넘침
  for (const id of ids.slice(3)) await page.evaluate((x) => window.__dtHelpCapture.openHost(x), id);
  await sleep(600);
  g = (await geom())[0];
  check('탭 18개: ‹ › ˅ 가 나온다', g.nav.length === 3, JSON.stringify(g.nav.map((n) => `${n.label}${n.disabled ? '(비활성)' : ''}`)));
  check('탭은 최소 폭 120 에서 멈춘다', g.tabWidths.length === 1 && g.tabWidths[0] === 120, `폭 ${g.tabWidths}`);
  check('+ · SFTP 가 탭 막대 안에 다 보인다', inside(g.plus, g.bar) && inside(g.sftp, g.bar), `plus ${JSON.stringify(g.plus)} sftp ${JSON.stringify(g.sftp)} bar ${JSON.stringify(g.bar)}`);
  check('버튼 셋이 탭 구역 오른쪽 · + 왼쪽에 있다', g.nav.every((n) => n.l >= g.strip.r && n.r <= g.plus.l));
  check('새로 연 마지막 탭이 선택되어 보인다', g.active === g.order[N - 1] && g.visible.includes(g.active), `선택 ${g.active}, scrollLeft ${g.scrollLeft}/${g.max}`);
  check('맨 끝에서는 › 비활성 · ‹ 활성', g.nav[1].disabled === true && g.nav[0].disabled === false);
  await page.screenshot({ path: path.join(OUT, '2-overflow-end.png') });

  // ── 3) 휠
  await page.mouse.move(g.strip.l + 200, g.strip.t + 15);
  await page.mouse.wheel(0, -300);
  await sleep(300);
  let g2 = (await geom())[0];
  check('휠을 위로 굴리면 왼쪽으로 스크롤', g2.scrollLeft < g.scrollLeft, `${g.scrollLeft} → ${g2.scrollLeft}`);
  await page.mouse.wheel(0, -5000);
  await sleep(300);
  g2 = (await geom())[0];
  check('맨 앞까지 가면 ‹ 비활성 · › 활성', g2.scrollLeft === 0 && g2.nav[0].disabled && !g2.nav[1].disabled);
  check('스크롤만으로는 선택이 바뀌지 않는다', g2.active === g.active);
  await page.screenshot({ path: path.join(OUT, '3-scrolled-start.png') });

  // ── 4) › 누르기(부드러운 스크롤)
  await page.locator('[aria-label="오른쪽 탭 보기"]').click();
  await sleep(700);
  let g3 = (await geom())[0];
  const want = Math.max(120, Math.round((g2.strip.r - g2.strip.l) * 0.8));
  check('› 는 보이는 너비의 80% 만큼', Math.abs(g3.scrollLeft - Math.min(want, g3.max)) <= 2, `scrollLeft ${g3.scrollLeft}, 기대 ${Math.min(want, g3.max)}`);

  // ── 5) Ctrl+Tab: 선택이 옮겨 가면 보이는 곳으로
  await page.evaluate((id) => { const s = window.__dtHelpCapture.ws.getState(); s.activateTab(s.tabs[0].id); void id; }, null);
  await sleep(300);
  g3 = (await geom())[0];
  check('첫 탭을 선택하면 맨 앞으로', g3.scrollLeft === 0 && g3.visible.includes(g3.active));
  await page.locator('.xterm').first().click({ position: { x: 50, y: 50 } }).catch(() => undefined);
  let followed = true;
  for (let i = 0; i < 9; i++) {
    await page.keyboard.press('Control+Tab');
    await sleep(120);
    const s = (await geom())[0];
    if (!s.visible.includes(s.active)) followed = false;
  }
  g3 = (await geom())[0];
  check('Ctrl+Tab 9번: 선택 탭이 늘 보인다', followed && g3.active === g3.order[9], `선택 ${g3.active}, scrollLeft ${g3.scrollLeft}`);
  await page.screenshot({ path: path.join(OUT, '4-ctrl-tab.png') });

  // ── 6) 탭 목록
  await page.locator('[aria-label="탭 목록"]').click();
  await sleep(250);
  const menu = await page.evaluate(() => {
    const m = document.querySelector('.ctx-menu');
    if (!m) return null;
    const r = m.getBoundingClientRect();
    return {
      l: Math.round(r.left), t: Math.round(r.top), r: Math.round(r.right), b: Math.round(r.bottom),
      rows: [...m.querySelectorAll('.ctx-item')].map((x) => ({ label: x.querySelector('.ctx-label').textContent, dot: !!x.querySelector('.dot'), check: !!x.querySelector('.ctx-check') })),
    };
  });
  const lb = g3.nav[2];
  check('˅: 그 그룹의 탭 18개가 순서대로', !!menu && menu.rows.length === N && menu.rows.every((r, i) => r.label === g3.order[i] && r.dot));
  check('˅: 지금 탭에만 ✓', !!menu && menu.rows.filter((r) => r.check).length === 1 && menu.rows.find((r) => r.check).label === g3.active);
  check('˅: 메뉴가 버튼 아래, 화면 안에', !!menu && menu.t >= lb.b && menu.r <= 1280 - 8 && menu.b <= 720 - 8, JSON.stringify(menu && { l: menu.l, t: menu.t, r: menu.r, b: menu.b }));
  await page.screenshot({ path: path.join(OUT, '5-list.png') });
  await page.locator('[aria-label="탭 목록"]').click();
  await sleep(200);
  check('˅ 를 다시 누르면 닫히기만 한다', (await page.locator('.ctx-menu').count()) === 0);
  await page.locator('[aria-label="탭 목록"]').click();
  await sleep(200);
  await page.locator('.ctx-menu .ctx-item').nth(1).click();
  await sleep(300);
  g3 = (await geom())[0];
  check('목록에서 고르면 그 탭이 선택되어 보인다', g3.active === g3.order[1] && g3.visible.includes(g3.active), `선택 ${g3.active}, scrollLeft ${g3.scrollLeft}`);
  const focused = await page.evaluate(() => document.activeElement?.className ?? '');
  check('고른 뒤 터미널에 포커스', /xterm/.test(focused), `포커스 ${focused}`);

  // ── 7) 사용자가 스크롤한 뒤 다른 탭을 닫아도 되돌아가지 않는다
  await page.mouse.move(g3.strip.l + 200, g3.strip.t + 15);
  await page.mouse.wheel(0, 5000);
  await sleep(300);
  let g4 = (await geom())[0];
  const lastTitle = g4.order[g4.order.length - 1];
  await page.locator(`.tab[title="${lastTitle}"]`).hover();
  await page.locator(`.tab[title="${lastTitle}"] .x`).click();
  await sleep(400);
  const g5 = (await geom())[0];
  check('선택이 그대로면 다른 탭을 닫아도 스크롤을 되돌리지 않는다', g5.count === N - 1 && g5.active === g4.active && g5.scrollLeft > 0 && !g5.visible.includes(g5.active), `scrollLeft ${g4.scrollLeft} → ${g5.scrollLeft} (최대 ${g5.max})`);

  // ── 8) 끌면서 스크롤 + 가려져 있던 자리에 놓기
  await page.mouse.wheel(0, -5000);
  await sleep(300);
  g4 = (await geom())[0];
  const dragged = g4.order[2];
  const src = await page.locator(`.tab[title="${dragged}"]`).boundingBox();
  await page.mouse.move(src.x + 40, src.y + 15);
  await page.mouse.down();
  await page.mouse.move(src.x + 80, src.y + 15, { steps: 4 });
  const edgeX = g4.strip.r - 8;
  await page.mouse.move(edgeX, src.y + 15, { steps: 10 });
  let peak = 0;
  const t0 = Date.now();
  const s0 = (await geom())[0].scrollLeft;
  let rate = 0;
  for (let i = 0; i < 12; i++) {
    await sleep(100);
    await page.mouse.move(edgeX - (i % 2), src.y + 15);
    const now = (await geom())[0].scrollLeft;
    if (now > peak && now < g4.max) rate = ((now - s0) * 1000) / (Date.now() - t0);
    peak = Math.max(peak, now);
  }
  check('탭을 끌고 오른쪽 가장자리에 머물면 저절로 스크롤', peak > 200, `1.2초에 ${peak}px (최대 ${g4.max})`);
  // 끝에서 8px: 브라우저의 자동 스크롤이 겹치면 1000px/초를 넘는다.
  check('끌 때의 속도는 약 500px/초(브라우저 자동 스크롤이 겹치지 않는다)', rate > 350 && rate < 650, `${Math.round(rate)}px/초`);
  const midX = Math.round((g4.strip.l + g4.strip.r) / 2);
  await page.mouse.move(midX, src.y + 15, { steps: 5 });
  await sleep(150);
  const before = (await geom())[0].scrollLeft;
  await sleep(400);
  const after = (await geom())[0].scrollLeft;
  check('가장자리를 벗어나면 멈춘다', before === after, `${before} → ${after}`);
  const target = await page.evaluate((x) => document.elementFromPoint(x.x, x.y)?.closest('.tab')?.getAttribute('title') ?? null, { x: midX, y: src.y + 15 });
  // 실제 끌기는 멈춰 있어도 dragover 가 이어서 오지만, 이 흉내는 포인터가 움직일 때만 보낸다 — 같은 자리에서 한 번 더 움직여 준다.
  await page.mouse.move(midX + 1, src.y + 15);
  await sleep(60);
  await page.mouse.move(midX, src.y + 15);
  await sleep(60);
  await page.mouse.up();
  await sleep(400);
  const g6 = (await geom())[0];
  check('가려져 있던 탭 위에 놓으면 그 자리로 순서가 바뀐다', !!target && g6.order.indexOf(dragged) !== 2 && g6.order.indexOf(dragged) >= 5, `${dragged}: 2 → ${g6.order.indexOf(dragged)} (놓은 곳 ${target})`);
  await sleep(500);
  check('놓은 뒤에는 저절로 스크롤되지 않는다', (await geom())[0].scrollLeft === g6.scrollLeft);
  await page.screenshot({ path: path.join(OUT, '6-after-drag.png') });

  // ── 9) 화면 나누기: 그룹마다 따로
  await page.evaluate(() => { const s = window.__dtHelpCapture.ws.getState(); s.moveTabToGroup(s.tabs[0].id, 1); s.moveTabToGroup(s.tabs[1].id, 1); });
  await sleep(500);
  let gs = await geom();
  check('나뉜 화면: 왼쪽만 넘치고 오른쪽(탭 2개)은 버튼 없음', gs.length === 2 && gs[0].nav.length === 3 && gs[1].nav.length === 0, `왼쪽 ${gs[0]?.count}개, 오른쪽 ${gs[1]?.count}개`);
  check('나뉜 화면: 양쪽 + · SFTP 가 다 보인다', gs.every((x) => inside(x.plus, x.bar) && inside(x.sftp, x.bar)));
  check('나뉜 화면: 왼쪽 선택 탭이 보인다', gs[0].visible.includes(gs[0].active), `선택 ${gs[0].active}`);
  await page.screenshot({ path: path.join(OUT, '7-split.png') });

  // ── 10) 좁은 창
  await page.setViewportSize({ width: 760, height: 600 });
  await sleep(500);
  gs = await geom();
  check('좁은 창: 양쪽 탭 막대의 버튼이 막대 안에 있다', gs.every((x) => x.nav.every((n) => n.l >= x.bar.l && n.r <= x.bar.r) && inside(x.plus, x.bar)), JSON.stringify(gs.map((x) => ({ bar: x.bar, strip: x.strip, nav: x.nav.length, sftp: x.sftp }))));
  check('좁은 창: 너비가 바뀌어도 선택 탭이 보인다', gs.every((x) => x.strip.r - x.strip.l < 120 || x.visible.includes(x.active)), JSON.stringify(gs.map((x) => ({ w: x.strip.r - x.strip.l, active: x.active, visible: x.visible }))));
  await page.screenshot({ path: path.join(OUT, '8-narrow.png') });

  // ── 11) 밝은 테마 한 장
  await page.setViewportSize({ width: 1280, height: 720 });
  await page.evaluate(() => window.__dtHelpCapture.ws.getState().mergeGroups());
  await page.evaluate(() => window.__dtHelpCapture.saveSettings({ theme: 'light' }));
  await sleep(500);
  await page.locator('[aria-label="탭 목록"]').click();
  await sleep(250);
  await page.locator('.ctx-menu .ctx-item').nth(3).hover();
  await page.screenshot({ path: path.join(OUT, '9-light-list.png') });

  await page.evaluate(() => window.__dtHelpCapture.ui.getState().closeMenu());
  await page.evaluate(() => window.__dtHelpCapture.saveSettings({ theme: 'dark' }));

  // ── 12) ‹ › 를 누른 뒤에도 키 입력은 터미널로, 연달아 누르면 쌓인다
  await page.evaluate(() => { const s = window.__dtHelpCapture.ws.getState(); s.activateTab(s.tabs[0].id); });
  await sleep(300);
  await page.locator('.xterm').first().click({ position: { x: 50, y: 50 } });
  let gx = (await geom())[0];
  const stepW = Math.max(120, Math.round((gx.strip.r - gx.strip.l) * 0.8));
  await page.locator('[aria-label="오른쪽 탭 보기"]').click();
  await sleep(60);
  await page.locator('[aria-label="오른쪽 탭 보기"]').click();
  await sleep(900);
  gx = (await geom())[0];
  check('› 를 빠르게 두 번: 80%가 두 번 쌓인다', Math.abs(gx.scrollLeft - Math.min(2 * stepW, gx.max)) <= 2, `scrollLeft ${gx.scrollLeft}, 기대 ${Math.min(2 * stepW, gx.max)}`);
  const foc = await page.evaluate(() => document.activeElement?.className ?? '');
  check('‹ › 를 눌러도 포커스는 터미널에 남는다', /xterm/.test(foc), `포커스 ${foc}`);

  // ── 13) 선택 탭을 Ctrl+Shift+→ 로 옮기면 탭 막대가 따라간다
  await page.evaluate(() => { const s = window.__dtHelpCapture.ws.getState(); s.activateTab(s.tabs[0].id); });
  await sleep(200);
  await page.locator('.xterm').first().click({ position: { x: 50, y: 50 } });
  let kept = true;
  for (let i = 0; i < 10; i++) {
    await page.keyboard.press('Control+Shift+ArrowRight');
    await sleep(100);
    const s = (await geom())[0];
    if (!s.visible.includes(s.active)) kept = false;
  }
  gx = (await geom())[0];
  check('선택 탭을 Ctrl+Shift+→ 로 10번 옮겨도 늘 보인다', kept && gx.order.indexOf(gx.active) === 10, `순번 ${gx.order.indexOf(gx.active)}, scrollLeft ${gx.scrollLeft}`);

  // ── 14) 오른쪽에 잘린 탭을 더블클릭: 닫히지 않고 이름 바꾸기 창이 뜬다
  await page.evaluate(() => { const s = window.__dtHelpCapture.ws.getState(); s.activateTab(s.tabs[0].id); });
  await sleep(300);
  gx = (await geom())[0];
  const cut = await page.evaluate(() => {
    const strip = document.querySelector('.tab-strip');
    const v = strip.getBoundingClientRect();
    const el = [...strip.children].find((c) => { const r = c.getBoundingClientRect(); return r.left < v.right && r.right > v.right + 1; });
    if (!el) return null;
    const r = el.getBoundingClientRect();
    return { title: el.getAttribute('title'), shown: Math.round(v.right - r.left), x: Math.round(v.right - 12), y: Math.round(r.top + 16) };
  });
  if (cut && cut.shown < 40) {
    // 잘린 탭이 40px 쯤 보이게(제목 글자 자리) 조금 옮긴다.
    await page.mouse.move(gx.strip.l + 200, gx.strip.t + 15);
    await page.mouse.wheel(0, 40 - cut.shown);
    await sleep(200);
    cut.shown = 40;
  }
  if (cut && cut.shown >= 20) {
    await page.mouse.dblclick(cut.x, cut.y);
    await sleep(400);
    const after = (await geom())[0];
    const dlg = await page.locator('[role="dialog"]').count();
    check('오른쪽에 잘린 탭 더블클릭: 닫히지 않고 이름 바꾸기 창', after.count === gx.count && dlg === 1, `탭 ${gx.count} → ${after.count}, 창 ${dlg} (보이던 폭 ${cut.shown}px)`);
    await page.keyboard.press('Escape');
    await sleep(200);
  } else {
    check('오른쪽에 잘린 탭 더블클릭: (잘린 탭을 만들지 못함)', false, JSON.stringify(cut));
  }
  // 왼쪽에 잘려 X 자리만 보이는 탭을 한 번 누름: 닫히지 않고 선택된다
  gx = (await geom())[0];
  await page.mouse.move(gx.strip.l + 200, gx.strip.t + 15);
  await page.mouse.wheel(0, -5000);
  await sleep(200);
  await page.mouse.wheel(0, 122 + 95); // 둘째 탭의 오른쪽 25px 만 남긴다
  await sleep(300);
  gx = (await geom())[0];
  const leftCut = await page.evaluate(() => {
    const strip = document.querySelector('.tab-strip');
    const v = strip.getBoundingClientRect();
    const el = [...strip.children].find((c) => { const r = c.getBoundingClientRect(); return r.left < v.left - 1 && r.right > v.left + 8; });
    if (!el) return null;
    const r = el.getBoundingClientRect();
    return { title: el.getAttribute('title'), shown: Math.round(r.right - v.left), x: Math.round(v.left + (r.right - v.left) / 2), y: Math.round(r.top + 16) };
  });
  if (leftCut) {
    await page.mouse.click(leftCut.x, leftCut.y);
    await sleep(400);
    const after = (await geom())[0];
    check('왼쪽에 잘린 탭의 보이는 조각(X 자리)을 누름: 닫히지 않고 선택되어 보인다', after.count === gx.count && after.active === leftCut.title && after.visible.includes(after.active), `탭 ${gx.count} → ${after.count}, 선택 ${after.active} (보이던 폭 ${leftCut.shown}px)`);
  } else {
    check('왼쪽에 잘린 탭: (잘린 탭을 만들지 못함)', false);
  }

  // ── 15) 넘침 버튼은 지나온 길과 무관하다 (탭을 열었다 닫아 같은 수로 돌아오면 같은 모습)
  await closeAll();
  await page.setViewportSize({ width: 1340, height: 720 });
  for (const id of ids.slice(0, 8)) await open(id);
  await sleep(500);
  const first = (await geom())[0];
  await open(ids[8]);
  await sleep(500);
  const nine = (await geom())[0];
  await page.evaluate(async () => { const s = window.__dtHelpCapture.ws.getState(); await s.closeTab(s.tabs[s.tabs.length - 1].id, true); });
  await sleep(600);
  const back = (await geom())[0];
  check('탭 8개 → 9개 → 8개: 버튼 유무가 처음 8개일 때와 같다', first.nav.length === back.nav.length && nine.nav.length === 3, `8개 ${first.nav.length} · 9개 ${nine.nav.length} · 다시 8개 ${back.nav.length} (탭 구역 ${back.strip.r - back.strip.l}, 최대 스크롤 ${back.max})`);
  await page.setViewportSize({ width: 1200, height: 720 });
  await sleep(400);
  await page.setViewportSize({ width: 1340, height: 720 });
  await sleep(600);
  check('창을 줄였다 되돌려도 같다', (await geom())[0].nav.length === first.nav.length);

  // ── 16) 창 너비를 1px 씩 넓혀 넘침이 풀리는 지점을 지나도 오류가 없다
  const before16 = await pullErrors();
  for (let w = 1100; w <= 1420; w += 1) {
    await page.setViewportSize({ width: w, height: 720 });
    await sleep(12);
  }
  await sleep(300);
  check('창 너비 1px 씩 훑기: 페이지 오류 없음', (await pullErrors()) === before16, errors.slice(before16).join(' | '));
  await page.setViewportSize({ width: 1280, height: 720 });

  // ── 17) 탭 45개: 목록이 버튼을 덮지 않고, ✓ 줄이 보이며, ˅ 를 다시 눌러도 선택이 바뀌지 않는다
  await closeAll();
  for (const id of shortIds) await open(id);
  await sleep(800);
  gx = (await geom())[0];
  const lb2 = gx.nav[gx.nav.length - 1];
  await page.locator('[aria-label="탭 목록"]').click();
  await sleep(300);
  const big = await page.evaluate(() => {
    const m = document.querySelector('.ctx-menu');
    const r = m.getBoundingClientRect();
    const cur = m.querySelector('[aria-checked="true"]');
    const c = cur.getBoundingClientRect();
    return { t: Math.round(r.top), b: Math.round(r.bottom), scroll: m.scrollHeight > m.clientHeight, curLabel: cur.querySelector('.ctx-label').textContent, curVisible: c.top >= r.top && c.bottom <= r.bottom };
  });
  check('탭 45개: 목록이 버튼 아래에 있고(덮지 않음) 창 안에서 스크롤', big.t >= lb2.b && big.b <= 720 - 8 && big.scroll, JSON.stringify(big));
  check('탭 45개: 지금 탭(✓) 줄이 보인다', big.curVisible && big.curLabel === gx.active, `✓ ${big.curLabel}`);
  await page.screenshot({ path: path.join(OUT, '10-list-45.png') });
  await page.locator('[aria-label="탭 목록"]').click();
  await sleep(250);
  const afterToggle = (await geom())[0];
  check('탭 45개: ˅ 를 같은 자리에서 다시 눌러도 닫히기만 하고 선택은 그대로', (await page.locator('.ctx-menu').count()) === 0 && afterToggle.active === gx.active, `선택 ${gx.active} → ${afterToggle.active}`);

  // ── 18) 목록이 떠 있을 때 잠기면 메뉴가 사라진다
  await page.locator('[aria-label="탭 목록"]').click();
  await sleep(250);
  await page.evaluate(async () => { const h = window.__dtHelpCapture; await h.invoke('vault.lock'); await h.app.getState().refreshVault(); });
  await sleep(500);
  const lockedMenu = await page.locator('.ctx-menu').count();
  const menuState = await page.evaluate(() => window.__dtHelpCapture.ui.getState().menu === null);
  check('잠기면 떠 있던 탭 목록이 사라진다', lockedMenu === 0 && menuState, `메뉴 ${lockedMenu}개`);
  await page.screenshot({ path: path.join(OUT, '11-locked.png') });

  check('페이지 오류 없음', (await pullErrors()) === 0, errors.join(' | '));
} finally {
  await browser?.close().catch(() => undefined);
  await server.close();
}
const bad = results.filter((r) => !r.ok);
console.log(`\n${results.length - bad.length}/${results.length} 통과`);
process.exitCode = bad.length ? 1 : 0;

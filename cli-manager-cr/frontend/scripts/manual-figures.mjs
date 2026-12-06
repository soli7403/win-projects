#!/usr/bin/env node
// 사용자 매뉴얼 그림 fig1~10 (Windows 판, D195) — 예시 데이터로 ko·en 같은 장면을 찍는다.
// 개발 서버(가짜 백엔드)를 Windows 11 창 틀 안에 띄워 찍는다(scripts/video/stage.mjs). 실제 서버·보관함은 읽지 않는다.
// 쓰는 법 (frontend 폴더에서): npm run manual:figures [-- --langs ko --only fig5,fig6 --headed --mac]
// 결과: ../docs/manual/img/<fig>.png (ko), ../docs/manual/img-en/<fig>.png (en), 1920x1080
// --mac(맥에서, D212): 맥 창 틀·WebKit 으로 맥 판 그림 → ../docs/manual/img-mac, img-en-mac
import path from 'node:path';
import { ROOT, sleep, startServer, launch, openStage } from './video/stage.mjs';
import { ID, seed, openDemoSessions, mlogRows } from './video/demo.mjs';

function parseArgs(argv) {
  const opt = { langs: ['ko', 'en'], only: null, headed: false, mac: false };
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--langs') opt.langs = argv[++i].split(',');
    else if (argv[i] === '--only') opt.only = new Set(argv[++i].split(','));
    else if (argv[i] === '--headed') opt.headed = true;
    else if (argv[i] === '--mac') opt.mac = true;
    else throw new Error(`모르는 옵션: ${argv[i]}`);
  }
  return opt;
}

const want = (opt, id) => !opt.only || opt.only.has(id);
let g_bMac = false; // --mac 이면 맥 판 그림 폴더
const outDir = (lang) => path.join(ROOT, 'docs', 'manual', (lang === 'ko' ? 'img' : 'img-en') + (g_bMac ? '-mac' : ''));

/** 본창 장면(fig1~8). */
async function mainFigures(browser, url, lang, opt) {
  const st = await openStage(browser, url, { lang, mac: opt.mac });
  const out = (f) => path.join(outDir(lang), f);
  const L = st.L;
  try {
    // fig1 · 첫 실행 언어 선택(Windows 언어가 미리 골라짐)
    await st.app.waitForSelector('.lang-item', { timeout: 15_000 });
    if (want(opt, 'fig1')) await st.shot(out('fig1-language.png'));

    await seed(st);
    const ui = (fn, a) => st.h(fn, a);
    const reset = () => ui((h) => { const u = h.ui.getState(); u.closeEditor(); u.closeSettings(); u.closeQuick(); u.closeImportDialog(); u.closeMenu(); u.setSnippetsOpen(false); });

    // fig4 · 시작 화면 + Ctrl+K 빠른 연결
    if (want(opt, 'fig4')) {
      await ui((h) => h.ui.getState().openQuick());
      await st.app.locator('.quick input').first().fill('prod');
      await st.shot(out('fig4-welcome.png'));
      await reset();
    }
    // fig3 · 서버 추가(일반 탭)
    if (want(opt, 'fig3')) {
      await st.app.locator('.sidebar .btn', { hasText: L['sb.addServer'] }).first().click();
      await st.app.waitForSelector('[role="dialog"]');
      await st.shot(out('fig3-add-server.png'));
      await reset();
    }
    // fig7 · 가져오기
    if (want(opt, 'fig7')) {
      await st.app.locator('.sidebar .btn', { hasText: L['sb.import'] }).first().click();
      await sleep(1200);
      await st.shot(out('fig7-import.png'));
      await reset();
    }
    // fig8 · 설정(백업 구역) — 두 언어 같은 구역
    if (want(opt, 'fig8')) {
      await ui((h) => h.ui.getState().openSettings('backup'));
      await sleep(600);
      await st.shot(out('fig8-settings.png'));
      await reset();
    }
    // fig5 · 창 나누기 3개 + 일괄 입력
    if (want(opt, 'fig5')) {
      await ui(async (h, a) => {
        const focused = () => { const w = h.ws.getState(); return w.tabs.find((t) => t.id === w.activeTabId).focusedPane; };
        await h.openHost(a.web1);
        const p1 = focused();
        await h.openHost(a.web2, { kind: 'split', dir: 'row', paneId: p1 });
        await h.openHost(a.api, { kind: 'split', dir: 'col', paneId: p1 }); // 탭 하나에 칸은 기본 3개까지
        h.ws.getState().focusPane(p1);
        const w = h.ws.getState();
        w.toggleBroadcast(w.activeTabId);
      }, ID);
      await sleep(1500);
      await st.app.locator('.xterm').first().click();
      for (const c of ['uptime -p', 'df -h']) {
        await st.typeLine(c, 15);
        await sleep(500);
      }
      await sleep(2500); // 알림 토스트가 사라질 때까지
      await st.shot(out('fig5-broadcast.png'));
      await ui((h) => { const w = h.ws.getState(); for (const t of [...w.tabs]) void w.closeTab(t.id, true); });
    }
    // fig6 · 로컬 파일 창(이 PC) + SFTP 창, 창 맨 아래 복사 목록
    if (want(opt, 'fig6')) {
      await ui(async (h, a) => {
        await h.openHost(a.local);
        await h.openHost(a.web1, { kind: 'rightGroup' });
        h.ui.getState().setSftpOpen(0, true);
        h.ui.getState().setSftpOpen(1, true);
      }, ID);
      await sleep(1500);
      await ui(async (h) => {
        const ss = Object.values(h.ws.getState().sessions).map((e) => e.info);
        const loc = ss.find((s) => s.protocol === 'local');
        const ssh = ss.find((s) => s.protocol === 'ssh');
        const mac = /Mac/.test(navigator.platform);
        await h.invoke('sftp.copy', [loc.id, [mac ? '/Users/demo/release-notes.md' : 'C:\\Users\\demo\\release-notes.md'], ssh.id, '/home/demo', false]);
        window.__dtFakeTransferMs = 600_000;
        await h.invoke('sftp.copy', [ssh.id, ['/home/demo/backup-2026-12-04.tar.gz'], loc.id, mac ? '/Users/demo/Downloads' : 'C:\\Users\\demo\\Downloads', false]);
      });
      await sleep(1500);
      await ui((h) => { delete window.__dtFakeTransferMs; h.ui.getState().setSftpOpen(0, true); });
      await sleep(800);
      await st.shot(out('fig6-sftp.png'));
    }
    // fig2 · 잠금 화면(연결은 그대로, 화면만 덮음)
    if (want(opt, 'fig2')) {
      await ui(async (h) => { await h.invoke('vault.lock'); await h.app.getState().refreshVault(); });
      await sleep(1000);
      await st.shot(out('fig2-lock.png'));
    }
    if (st.errors.length) console.warn(`  page errors (${lang}): ${st.errors.join(' | ')}`);
  } finally {
    await st.close();
  }
}

/** 보조 창(fig9 모니터링, fig10 통합 로그). */
async function sideFigures(browser, url, lang, opt) {
  const L = (await import('node:fs')).readFileSync(path.join(ROOT, 'locales', `${lang}.json`), 'utf8');
  const T = JSON.parse(L);
  if (want(opt, 'fig9')) {
    const st = await openStage(browser, url, { lang, view: 'monitor', title: T['be.mon.windowTitle'], mac: opt.mac });
    try {
      const ids = await openDemoSessions(st, [{ hostId: 'h-1' }, { adhoc: { host: 'web-prod-02' } }, { adhoc: { host: 'api-prod-01' } }, { hostId: 'h-2' }, { adhoc: { host: 'cache-01' } }, { adhoc: { host: 'batch-01' } }]);
      await st.h(async (h, ids) => { window.__dtFakeMonHistoryMin = 20; for (const id of ids) await h.invoke('monitor.add', [id]); }, ids);
      await sleep(12_000);
      await st.shot(path.join(outDir(lang), 'fig9-monitor.png'));
    } finally {
      await st.close();
    }
  }
  if (want(opt, 'fig10')) {
    const st = await openStage(browser, url, { lang, view: 'mergedlog', title: T['be.mlog.windowTitle'], mac: opt.mac });
    try {
      const ids = await openDemoSessions(st, [{ hostId: 'h-1' }, { hostId: 'h-2' }, { adhoc: { host: 'app-prod-01' } }]);
      await st.h(async (h, ids) => { for (const id of ids) await h.invoke('mlog.add', [id]); }, ids);
      await sleep(500);
      await st.h(async (h, rows) => h.invoke('demo.mlogLines', [rows]), mlogRows(ids));
      await sleep(1500);
      await st.shot(path.join(outDir(lang), 'fig10-merged-log.png'));
    } finally {
      await st.close();
    }
  }
}

async function main() {
  const opt = parseArgs(process.argv.slice(2));
  const { server, url } = await startServer();
  g_bMac = opt.mac;
  const browser = await launch(opt.headed, opt.mac);
  try {
    for (const lang of opt.langs) {
      await mainFigures(browser, url, lang, opt);
      await sideFigures(browser, url, lang, opt);
      console.log(`done: ${lang}`);
    }
  } finally {
    await browser.close().catch(() => undefined);
    await server.close();
  }
}

main().catch((e) => {
  console.error(`manual-figures failed: ${e.stack || e.message}`);
  process.exitCode = 1;
});

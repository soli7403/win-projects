// 사용자 매뉴얼 PDF 만들기: docs/scenarios.md(동작 시나리오 원문) + 그림(docs/manual/img) → HTML → PDF(Edge).
// 사용: 저장소 루트에서  node tools/manual/build.mjs [ko|en] [--mac]   (기본 ko, Windows 판)
// 결과: docs/manual/DariTerm-user-manual.<언어>.html / .pdf  (맥 판: DariTerm-user-manual-macos.<언어>.html / .pdf)
//   ko: 원문 docs/scenarios.md, 그림 docs/manual/img (맥 판 img-mac)
//   en: 원문 docs/scenarios.en.md, 그림 docs/manual/img-en (맥 판 img-en-mac)
// 그림은 예시 데이터로 찍는다(D195): frontend 에서 npm run manual:figures (맥 판은 맥에서 -- --mac)
// 맥 판(D212): 원문의 "::: win" / "::: mac" 구역을 고르고 단축키를 ⌘ 기호로 — 도움말과 같은 규칙(frontend/src/lib/platformText.ts).
// PDF 는 Windows 에서 Edge, 맥에서 Chrome(없으면 Edge)으로 만든다.
import fs from 'node:fs';
import path from 'node:path';
import url from 'node:url';
import { execFileSync, spawn } from 'node:child_process';

const ARGS = process.argv.slice(2);
const LANG = ARGS.includes('en') ? 'en' : 'ko';
const MAC = ARGS.includes('--mac');
const root = path.resolve(path.dirname(url.fileURLToPath(import.meta.url)), '..', '..');

// 운영체제별 글 고르기·맥 단축키 표기는 화면 코드와 같은 모듈을 vite 로 읽어 쓴다(규칙이 한 곳에 있게).
const { createServer } = await import(url.pathToFileURL(path.join(root, 'frontend', 'node_modules', 'vite', 'dist', 'node', 'index.js')).href);
const vite = await createServer({ root: path.join(root, 'frontend'), configFile: false, logLevel: 'error', server: { middlewareMode: true }, appType: 'custom', optimizeDeps: { noDiscovery: true } });
let forPlatform, macKeyText;
try {
  ({ forPlatform } = await vite.ssrLoadModule('/src/lib/platformText.ts'));
  ({ macKeyText } = await vite.ssrLoadModule('/src/lib/keys.ts'));
} finally {
  await vite.close();
}
const keyText = (s) => (MAC ? macKeyText(s, true) : s);

const md = forPlatform(fs.readFileSync(path.join(root, 'docs', LANG === 'en' ? 'scenarios.en.md' : 'scenarios.md'), 'utf8'), MAC);
const outDir = path.join(root, 'docs', 'manual');
const BASE = MAC ? 'DariTerm-user-manual-macos' : 'DariTerm-user-manual';
const htmlPath = path.join(outDir, `${BASE}.${LANG}.html`);
const pdfPath = path.join(outDir, `${BASE}.${LANG}.pdf`);
const IMG_DIR = (LANG === 'en' ? 'img-en' : 'img') + (MAC ? '-mac' : '');

// 표지·머리말·꼬리말 문구.
const TEXT = {
  ko: {
    title: 'DariTerm 사용자 매뉴얼', sub: '멀티 프로토콜 터미널·SFTP 통합 클라이언트 — 상황별 동작 안내',
    meta: '대상: Windows 10/11 · 기준 버전: 1.3.0 (2026-12-04) · 게시자: YangHun Lee · 구성: 24개 영역 + 단축키 부록',
    note: '이 설명서는 Windows 판 DariTerm 기준입니다. 각 표는 "상황 → 하는 일 → 앱 동작" 순서입니다. 화면 그림은 예시 데이터로 만든 것이며, 서버 이름·주소는 실제가 아닙니다.',
    foot: '© 2026 YangHun Lee (kai). All rights reserved. · 업무용 라이선스 문의: soli97403@gmail.com',
  },
  en: {
    title: 'DariTerm User Manual', sub: 'Multi-protocol terminal and SFTP client — what happens in each situation',
    meta: 'For Windows 10/11 · Version 1.3.0 (2026-12-04) · Publisher: YangHun Lee · 24 areas + shortcut appendix',
    note: 'This manual covers DariTerm for Windows. Each table reads "situation → what you do → what the app does". Screenshots use sample data; server names and addresses are not real.',
    foot: '© 2026 YangHun Lee (kai). All rights reserved. · Business license inquiries: soli97403@gmail.com',
  },
}[LANG];
if (MAC) {
  Object.assign(TEXT, {
    ko: {
      title: 'DariTerm 사용자 매뉴얼 (macOS)',
      meta: '대상: macOS (Apple Silicon) · 기준 버전: 1.3.0 (2026-12-06) · 게시자: YangHun Lee · 구성: 24개 영역 + 단축키 부록',
      note: '이 설명서는 맥(macOS) 판 DariTerm 기준입니다. 앱 단축키는 Windows 판의 Ctrl 자리에 ⌘ 를 쓰고, ⌃(Control)은 그대로 서버로 갑니다. 각 표는 "상황 → 하는 일 → 앱 동작" 순서입니다. 화면 그림은 예시 데이터로 만든 것이며, 서버 이름·주소는 실제가 아닙니다.',
    },
    en: {
      title: 'DariTerm User Manual (macOS)',
      meta: 'For macOS (Apple Silicon) · Version 1.3.0 (2026-12-06) · Publisher: YangHun Lee · 24 areas + shortcut appendix',
      note: 'This manual covers DariTerm for macOS. App shortcuts use ⌘ where the Windows version uses Ctrl; ⌃ (Control) still goes to the server. Each table reads "situation → what you do → what the app does". Screenshots use sample data; server names and addresses are not real.',
    },
  }[LANG]);
}

const CHAPTERS_EN = {
  1: { intro: 'Install with the Windows installer. The first launch takes four steps: language → usage → app lock password → recovery code. The recovery code is shown only once, so keep it somewhere safe.', figs: [['fig1-language.png', 'Figure 1 · Choosing the language on first launch (Windows language preselected)']] },
  2: { intro: 'Server passwords and keys are encrypted with the app lock password and stored only on this PC. Locking keeps your sessions connected and just covers the screen.', figs: [['fig2-lock.png', 'Figure 2 · Lock screen (sessions stay connected)']] },
  3: { intro: 'Organize servers and folders in the sidebar. Servers with the Production environment get a red border and an extra confirmation before dangerous commands.', figs: [['fig3-add-server.png', 'Figure 3 · Add server (General · Sign-in · Advanced · Port forwarding)']] },
  4: { intro: 'Double-click a saved server, or press Ctrl+K and type part of a name or IP. Unsaved servers can be reached directly by typing user@host.', figs: [['fig4-welcome.png', 'Figure 4 · Start screen and Quick connect']] },
  7: { intro: 'Split panes inside a tab and turn on broadcast input to send the same command to several panes at once. The top-left chain icon targets all visible panes; Ctrl+Shift+B targets the current tab.', figs: [['fig5-broadcast.png', 'Figure 5 · Split panes with broadcast input (one command to three servers)']] },
  8: { intro: 'Press Ctrl+Shift+S (or the top-right icon) to open the file panel: SFTP for SSH sessions, this PC\'s files for local terminals. Drag between tabs to copy server to server.', figs: [['fig6-sftp.png', 'Figure 6 · Local file panel (this PC) and SFTP panel, copy list at the bottom']] },
  10: { intro: 'Click Import in the sidebar to list PuTTY saved sessions, SecureCRT session folders and ~/.ssh/config. Passwords are not imported.', figs: [['fig7-import.png', 'Figure 7 · Import servers']] },
  13: { intro: 'Settings (gear icon, top left) are saved as soon as you change them.', figs: [['fig8-settings.png', 'Figure 8 · Settings (Backup)']] },
  23: { intro: 'Click the monitor icon in an SSH pane header to watch CPU, memory and disk in a separate window (up to 6 servers). It reads on a separate channel, so nothing is typed into your terminal.', figs: [['fig9-monitor.png', 'Figure 9 · Server monitoring window (sample data)']] },
  24: { intro: 'Click the merged log icon in a pane header to show the output of up to 4 panes in one window, interleaved in the order it arrives, with the time received and the pane name on each line.', figs: [['fig10-merged-log.png', 'Figure 10 · Merged log window (sample data)']] },
};

// 장 머리에 넣을 안내 글과 그림(장 번호 → {intro, figs:[[파일, 캡션]]}).
const CHAPTERS_KO = {
  1: { intro: 'Windows 설치 파일로 설치하고, 처음 실행하면 언어 선택 → 사용 용도 → 앱 잠금 비밀번호 → 복구 코드의 4단계를 거칩니다. 복구 코드는 이 화면에서 한 번만 보이므로 꼭 따로 보관하세요.', figs: [['fig1-language.png', '그림 1 · 첫 실행 언어 선택 (Windows 언어가 미리 골라짐)']] },
  2: { intro: '서버 비밀번호와 키는 앱 잠금 비밀번호로 암호화해 이 PC 에만 저장합니다. 잠가도 연결된 세션은 끊기지 않고 잠금 화면만 위에 덮입니다.', figs: [['fig2-lock.png', '그림 2 · 앱 잠금 화면 (연결은 유지된 채 화면만 잠김)']] },
  3: { intro: '사이드바에서 서버와 폴더를 정리합니다. 환경을 "운영"으로 정한 서버는 빨간 테두리로 표시되고, 위험한 명령 앞에서 한 번 더 묻습니다.', figs: [['fig3-add-server.png', '그림 3 · 서버 추가 (일반·로그인·고급·포트 포워딩)']] },
  4: { intro: '저장된 서버를 더블클릭하거나, Ctrl+K 빠른 연결에서 이름·IP 일부를 입력해 연결합니다. 저장하지 않은 서버는 user@host 형식으로 바로 연결할 수 있습니다.', figs: [['fig4-welcome.png', '그림 4 · 시작 화면과 빠른 연결 (Ctrl+K)']] },
  7: { intro: '한 탭 안에서 창을 나누고, 일괄 입력을 켜면 여러 창에 같은 명령을 한 번에 보낼 수 있습니다. 왼쪽 위 쇠사슬 아이콘은 보이는 모든 창, Ctrl+Shift+B 는 지금 탭의 창들이 대상입니다.', figs: [['fig5-broadcast.png', '그림 5 · 창 나누기와 일괄 입력 (세 서버에 같은 명령)']] },
  8: { intro: 'Ctrl+Shift+S(또는 오른쪽 위 아이콘)로 파일 창을 엽니다. SSH 세션은 SFTP, 로컬 터미널은 이 PC 의 파일이 보이며, 탭 사이로 끌어 놓아 서버 간 복사도 할 수 있습니다.', figs: [['fig6-sftp.png', '그림 6 · 로컬 파일 창(이 PC)과 SFTP 창, 창 맨 아래 복사 목록']] },
  10: { intro: '사이드바 [가져오기]를 누르면 PuTTY 저장 세션, SecureCRT 세션 폴더, ~/.ssh/config 를 찾아 목록으로 보여 줍니다. 비밀번호는 옮기지 않습니다.', figs: [['fig7-import.png', '그림 7 · 서버 가져오기']] },
  13: { intro: '왼쪽 위 톱니바퀴로 여는 설정은 저장 버튼 없이 바꾸는 즉시 저장됩니다.', figs: [['fig8-settings.png', '그림 8 · 설정 (백업 구역)']] },
  23: { intro: 'SSH 창 머리의 모니터 아이콘을 누르면 별도 창에서 CPU·메모리·디스크를 봅니다(최대 6대). 별개 채널로 읽으므로 터미널에는 아무것도 입력하지 않습니다.', figs: [['fig9-monitor.png', '그림 9 · 서버 모니터링 창 (예시 데이터)']] },
  24: { intro: '창 머리의 통합 로그 아이콘을 누르면 최대 4개 창의 출력을 한 창에 받은 순서대로 섞어 보여 줍니다. 줄마다 받은 시각과 창 이름이 붙습니다.', figs: [['fig10-merged-log.png', '그림 10 · 통합 로그 창 (예시 데이터)']] },
};
// 맥 판에서 안내 글이 다른 장(설치·가져오기). 단축키 표기는 아래에서 keyText 로 바꾼다.
const CHAPTERS_MAC = {
  ko: {
    1: '받은 zip 을 풀어 DariTerm 을 응용 프로그램 폴더로 옮깁니다. 아직 Apple 공증 전이라 처음 열 때 경고가 뜨면 시스템 설정 > 개인정보 보호 및 보안에서 [그래도 열기]를 누릅니다. 처음 실행하면 언어 선택 → 사용 용도 → 앱 잠금 비밀번호 → 복구 코드의 4단계를 거칩니다. 복구 코드는 이 화면에서 한 번만 보이므로 꼭 따로 보관하세요.',
    2: '서버 비밀번호와 키는 앱 잠금 비밀번호로 암호화해 이 맥에만 저장합니다. 잠가도 연결된 세션은 그대로 두고 화면만 가립니다.',
    10: '사이드바 [가져오기]를 누르면 SecureCRT 세션 폴더와 ~/.ssh/config 를 찾아 목록으로 보여 줍니다. Xshell 내보내기 파일(.xts)도 고를 수 있습니다. 비밀번호는 가져오지 않습니다.',
  },
  en: {
    1: 'Unzip the download and move DariTerm into the Applications folder. The app is not notarized by Apple yet, so if a warning appears on first launch, click [Open Anyway] in System Settings > Privacy & Security. The first launch takes four steps: language → usage → app lock password → recovery code. The recovery code is shown only once, so keep it somewhere safe.',
    2: 'Server passwords and keys are encrypted with the app lock password and stored only on this Mac. Locking keeps your sessions connected and just covers the screen.',
    10: 'Click Import in the sidebar to list SecureCRT session folders and ~/.ssh/config. You can also pick an Xshell export file (.xts). Passwords are not imported.',
  },
}[LANG];
const CHAPTERS = Object.fromEntries(Object.entries(LANG === 'en' ? CHAPTERS_EN : CHAPTERS_KO).map(([n, ch]) => [n, {
  intro: keyText(MAC && CHAPTERS_MAC[n] ? CHAPTERS_MAC[n] : ch.intro),
  figs: ch.figs.map(([file, cap]) => [file, keyText(MAC ? cap.replace(/Windows/g, 'macOS') : cap)]),
}]));

const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
function inline(s) {
  // 개발용 근거 표기(예: (shell §6), (D80), , D80)는 사용자 문서에서 뺀다.
  s = s
    .replace(/,\s*[A-Za-z][\w/.-]*\s*§[\d.~]+/g, '')
    .replace(/\s*\((?:[A-Za-z][\w/.-]*\s*)?§[\d.~]+\)/g, '')
    .replace(/,\s*D\d+(?=\))/g, '')
    .replace(/\s*\(D\d+\)/g, '');
  return esc(s)
    .replace(/`([^`]+)`/g, '<code>$1</code>')
    .replace(/\*\*([^*]+)\*\*/g, '<b>$1</b>')
    // 링크는 주소처럼 생긴 것만(./ ../ / http(s): #) 글자로 — "[단추](설명)" 처럼 단추 이름 뒤 괄호 설명은 그대로 둔다(D212).
    .replace(/\[([^\]]+)\]\(((?:\.{0,2}\/|https?:|#)[^)\s]*)\)/g, '$1');
}

const lines = md.split(/\r?\n/);
const body = [];
let i = 0;
let skipToc = false;
while (i < lines.length) {
  const line = lines[i];
  if (/^# /.test(line)) { i++; continue; } // 제목은 표지에서
  if (/^## (목차|Contents)/.test(line)) { skipToc = true; i++; continue; }
  if (skipToc) { if (/^---/.test(line)) skipToc = false; i++; continue; }
  if (/^> /.test(line)) { i++; continue; } // 문서 머리 안내(개발용)는 뺀다
  const h2 = line.match(/^## (\d+)\. (.*)$/);
  if (h2) {
    body.push(`<h2>${h2[1]}. ${inline(h2[2])}</h2>`);
    const ch = CHAPTERS[Number(h2[1])];
    if (ch) {
      body.push(`<p class="intro">${inline(ch.intro)}</p>`);
      for (const [file, cap] of ch.figs) body.push(`<figure><img src="${IMG_DIR}/${file}" alt="${esc(cap)}"><figcaption>${esc(cap)}</figcaption></figure>`);
    }
    i++;
    continue;
  }
  if (/^## /.test(line) || /^### /.test(line)) { body.push(`<h2>${inline(line.replace(/^#+ /, ''))}</h2>`); i++; continue; }
  if (/^\|/.test(line)) {
    const rows = [];
    while (i < lines.length && /^\|/.test(lines[i])) rows.push(lines[i++]);
    const cells = (r) => r.replace(/^\||\|$/g, '').split(/(?<!\\)\|/).map((c) => c.trim());
    const head = cells(rows[0]);
    const data = rows.slice(2).map(cells);
    body.push('<table><thead><tr>' + head.map((h) => `<th>${inline(h)}</th>`).join('') + '</tr></thead><tbody>' +
      data.map((r) => '<tr>' + r.map((c) => `<td>${inline(c)}</td>`).join('') + '</tr>').join('') + '</tbody></table>');
    continue;
  }
  if (/^---/.test(line) || !line.trim()) { i++; continue; }
  body.push(`<p>${inline(line)}</p>`);
  i++;
}

const html = `<!doctype html><html lang="${LANG}"><head><meta charset="utf-8"><title>${TEXT.title}</title>
<style>
@page { size: A4; margin: 16mm 14mm 18mm; }
body { font-family: 'Malgun Gothic', 'Segoe UI', 'Apple SD Gothic Neo', -apple-system, sans-serif; color: #1f2937; font-size: 10.5pt; line-height: 1.55; }
.cover { border-bottom: 3px solid #1e3a8a; padding-bottom: 10px; margin-bottom: 14px; }
.kicker { color: #2563eb; font-weight: 700; font-size: 10pt; letter-spacing: .04em; }
h1 { font-size: 24pt; margin: 4px 0; color: #0f172a; }
.sub { color: #475569; } .meta { color: #64748b; font-size: 9.5pt; margin-top: 4px; }
.note { background: #f1f5f9; border-left: 4px solid #2563eb; padding: 8px 12px; margin: 10px 0; }
h2 { color: #1e3a8a; font-size: 14pt; border-bottom: 1px solid #cbd5e1; padding-bottom: 3px; margin: 22px 0 8px; break-after: avoid; }
.intro { background: #f8fafc; border: 1px solid #e2e8f0; padding: 8px 12px; }
figure { margin: 8px 0 12px; text-align: center; break-inside: avoid; }
figure img { max-width: 100%; max-height: 120mm; border: 1px solid #cbd5e1; border-radius: 4px; }
figcaption { color: #1e3a8a; font-weight: 700; font-size: 9pt; margin-top: 4px; }
table { width: 100%; border-collapse: collapse; margin: 6px 0 12px; font-size: 9.5pt; }
th { background: #1e3a8a; color: #ffffff; text-align: left; padding: 5px 7px; }
td { border: 1px solid #cbd5e1; padding: 5px 7px; vertical-align: top; }
th:first-child, td:first-child { white-space: nowrap; width: 1%; }
td:nth-child(2) { width: 17%; } td:nth-child(3) { width: 24%; }
tr { break-inside: avoid; } tbody tr:nth-child(even) td { background: #f8fafc; }
code { font-family: Consolas, 'SF Mono', Menlo, monospace; background: #f1f5f9; border: 1px solid #e2e8f0; border-radius: 3px; padding: 0 3px; font-size: 9pt; }
.foot { margin-top: 18px; color: #64748b; font-size: 9pt; border-top: 1px solid #e2e8f0; padding-top: 6px; }
</style></head><body>
<div class="cover"><div class="kicker">USER MANUAL &amp; OPERATION GUIDE</div><h1>${TEXT.title}</h1>
<div class="sub">${TEXT.sub}</div>
<div class="meta">${TEXT.meta}</div></div>
<div class="note">${TEXT.note}</div>
${body.join('\n')}
<div class="foot">${TEXT.foot}</div>
</body></html>`;
fs.writeFileSync(htmlPath, html, 'utf8');

const edge = [
  'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe',
  'C:/Program Files/Microsoft/Edge/Application/msedge.exe',
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', // 맥(D212) — 같은 Chromium 원격 디버깅
  '/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge',
].find((p) => fs.existsSync(p));
if (!edge) throw new Error('PDF 를 만들 Edge·Chrome 이 없다');
// PDF 는 원격 디버깅(CDP) Page.printToPDF 로 만든다. Edge 158 에서 명령줄 --print-to-pdf 가 파일을 쓰지 않고 끝나는 일이 있었다(2026-12-04).
// 임시 프로필을 따로 주어 떠 있는 Edge 와 섞이지 않게 하고, 끝나면 하위 프로세스까지 끈다.
const prof = fs.mkdtempSync(path.join(process.env.TEMP || process.env.TMPDIR || '/tmp', 'dariterm-manual-'));
const port = 9400 + Math.floor(Math.random() * 500); // 앞 실행의 Edge 가 끝나는 중일 수 있어 실행마다 다른 포트
const proc = spawn(edge, ['--headless=new', '--disable-gpu', `--remote-debugging-port=${port}`, `--user-data-dir=${prof}`, 'about:blank'], { stdio: 'ignore' });
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
try {
  let page;
  for (let n = 0; n < 75 && !page; n++) {
    try { page = (await (await fetch(`http://127.0.0.1:${port}/json`)).json()).find((t) => t.type === 'page'); } catch {}
    if (!page) await sleep(200);
  }
  if (!page) throw new Error('Edge 원격 디버깅에 붙지 못했다');
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((r, j) => { ws.addEventListener('open', r); ws.addEventListener('error', j); });
  let seq = 0;
  const pending = new Map();
  const waiters = [];
  ws.addEventListener('message', (e) => {
    const m = JSON.parse(e.data);
    if (m.id && pending.has(m.id)) { pending.get(m.id)(m); pending.delete(m.id); }
    if (m.method) for (const w of waiters.splice(0)) w(m);
  });
  const send = (method, params = {}) => new Promise((r) => { const k = ++seq; pending.set(k, r); ws.send(JSON.stringify({ id: k, method, params })); });
  await send('Page.enable');
  const loaded = new Promise((r) => { const w = (m) => (m.method === 'Page.loadEventFired' ? r() : waiters.push(w)); waiters.push(w); });
  await send('Page.navigate', { url: url.pathToFileURL(htmlPath).href });
  await loaded;
  await sleep(500); // 그림 디코딩
  const res = await send('Page.printToPDF', { printBackground: true, preferCSSPageSize: true, displayHeaderFooter: false });
  if (!res.result?.data) throw new Error('printToPDF 실패: ' + JSON.stringify(res.error || res));
  fs.writeFileSync(pdfPath, Buffer.from(res.result.data, 'base64'));
  ws.close();
} finally {
  if (process.platform === 'win32') { try { execFileSync('taskkill', ['/PID', String(proc.pid), '/T', '/F'], { stdio: 'ignore' }); } catch {} } else proc.kill();
  await sleep(500);
  try { fs.rmSync(prof, { recursive: true, force: true }); } catch {}
}
console.log('html:', htmlPath);
console.log('pdf :', pdfPath, fs.existsSync(pdfPath) ? fs.statSync(pdfPath).size : 'missing');

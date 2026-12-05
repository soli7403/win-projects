// 0회 · 한눈에 보기 (60~90초 예고편, Windows 판 D195). 계획서 §3: 빠른 연결 → 창 나누기·일괄 입력 → SFTP 끌어 놓기 → 모니터링 → 통합 로그.
// sub = 화면 자막, speak = 읽을 글(없으면 sub 를 읽는다). 화면은 가짜 데이터.
import { sleep } from '../stage.mjs';
import { seed, openDemoSessions, mlogRows } from '../demo.mjs';

const SIDE = [{ hostId: 'h-1' }, { adhoc: { host: 'web-prod-02' } }, { adhoc: { host: 'api-prod-01' } }, { hostId: 'h-2' }, { adhoc: { host: 'cache-01' } }, { adhoc: { host: 'batch-01' } }];

const quick = async (st, text, combo) => {
  await st.keys('Control+k');
  await sleep(500);
  await st.type(text, 70);
  await sleep(500);
  await st.keys(combo);
  await sleep(900);
};

export default {
  id: 'ep0',
  title: { ko: 'DariTerm 사용법 0 · 한눈에 보기', en: 'DariTerm tutorial 0 · At a glance' },

  async setup(st) {
    await seed(st);
    await st.page.locator('iframe').focus();
    await st.ov('place', 760, 470);
  },

  // 썸네일: 5단계(일괄 입력) 시작 4초 뒤 장면 위에 제목.
  thumb: {
    step: 5,
    offset: 4.5,
    kicker: 'DariTerm',
    title: { ko: '서버 여러 대,<br><em>한 화면</em>에서', en: 'Many servers,<br><em>one screen</em>' },
    sub: { ko: '1분에 보는 Windows 터미널', en: 'A Windows terminal in 1 minute' },
    badge: { ko: 'Windows 10/11 · 사용법 0', en: 'Windows 10/11 · Tutorial 0' },
  },

  steps: [
    {
      chapter: { ko: '소개', en: 'Intro' },
      card: {
        kicker: { ko: 'DariTerm 사용법 · 0', en: 'DariTerm tutorial · 0' },
        title: { ko: '한눈에 보기', en: 'At a glance' },
        sub: { ko: '여러 서버를 한 화면에서 다루는 Windows 터미널', en: 'A Windows terminal for working with many servers at once' },
        foot: { ko: 'Windows 10/11 · 화면은 예시 데이터', en: 'Windows 10/11 · sample data on screen' },
      },
      speak: { ko: '다리텀은 여러 서버를 한 화면에서 다루는 윈도우용 터미널입니다. 자주 쓰는 기능만 빠르게 보여 드릴게요.', en: 'DariTerm is a Windows terminal for working with many servers at once. Here are the features you will use most.' },
      after: 300,
    },
    {
      sub: { ko: '서버는 폴더로 정리하고, 운영 서버는 빨간 표시로 구분합니다', en: 'Servers live in folders; production servers are marked in red' },
      speak: { ko: '서버는 폴더로 정리하고, 운영 서버는 빨간 표시로 한눈에 구분합니다.', en: 'Keep servers in folders. Production servers are marked in red.' },
      run: async (st) => {
        await st.highlight('.sidebar');
        await st.moveToEl('.sidebar', 'web-prod-02', -1);
        await sleep(1800);
        await st.highlight(null);
      },
    },
    {
      chapter: { ko: '빠른 연결·창 나누기·일괄 입력', en: 'Quick connect, split panes, broadcast' },
      sub: { ko: 'Ctrl+K — 서버 이름 일부만 쳐서 바로 접속', en: 'Ctrl+K — type part of a name to connect' },
      speak: { ko: '컨트롤 케이를 누르고 이름 일부만 치면 바로 접속합니다.', en: 'Press Control K and type part of a server name to connect.' },
      run: async (st) => quick(st, 'web-prod-01', 'Enter'),
    },
    {
      sub: { ko: 'Ctrl+Enter 는 오른쪽, Shift+Enter 는 아래로 — 창을 나눠 함께 보기', en: 'Ctrl+Enter opens to the right, Shift+Enter below' },
      speak: { ko: '컨트롤 엔터는 오른쪽에, 시프트 엔터는 아래에 창을 나눠 엽니다.', en: 'Control Enter opens the server to the right, Shift Enter below.' },
      run: async (st) => {
        await quick(st, 'web-prod-02', 'Control+Enter');
        await quick(st, 'api-prod', 'Shift+Enter');
      },
    },
    {
      sub: { ko: 'Ctrl+Shift+B 일괄 입력 — 한 번 친 명령이 세 서버로', en: 'Ctrl+Shift+B broadcast — one command, three servers' },
      speak: { ko: '컨트롤 시프트 비로 일괄 입력을 켜면, 한 번 친 명령이 모든 창에 들어갑니다.', en: 'Turn on broadcast with Control Shift B, and every command goes to all panes.' },
      run: async (st) => {
        await st.keys('Control+Shift+B');
        await sleep(1200);
        await st.typeLine('uptime -p', 70);
        await sleep(700);
        await st.typeLine('df -h', 90);
        await sleep(1500);
      },
    },
    {
      chapter: { ko: 'SFTP 끌어 놓기', en: 'SFTP drag and drop' },
      sub: { ko: 'Ctrl+Shift+S 파일 창 — 다른 서버 창에 끌어 놓으면 서버끼리 복사', en: 'Ctrl+Shift+S file panel — drop on another server to copy' },
      speak: { ko: '컨트롤 시프트 에스로 파일 창을 열고, 파일을 다른 서버 창에 끌어 놓으면 서버끼리 바로 복사합니다.', en: 'Open the file panel with Control Shift S. Drop a file on another server to copy it there.' },
      run: async (st) => {
        await st.keys('Control+Shift+B'); // 일괄 입력 끄기
        await sleep(400);
        await st.click('.pane', 'web-prod-01');
        await sleep(300);
        await st.keys('Control+Shift+S');
        await sleep(1500);
        await st.h(() => { window.__dtFakeTransferMs = 5000; });
        await st.drag('.sftp-row', 'backup-2026-12-04', '.pane', 'web-prod-02');
        await sleep(4500);
        await st.h(() => { delete window.__dtFakeTransferMs; });
      },
    },
    {
      chapter: { ko: '서버 모니터링', en: 'Server monitor' },
      sub: { ko: '모니터링 창 — 서버 여섯 대의 CPU·메모리·디스크를 한 창에서', en: 'Monitor window — CPU, memory and disk of six servers' },
      speak: { ko: '모니터링 창에서는 서버 여섯 대의 씨피유, 메모리, 디스크를 한 번에 봅니다. 터미널에는 아무것도 입력하지 않습니다.', en: 'The monitor window shows CPU, memory and disk for six servers, without typing anything into your terminals.' },
      run: async (st) => {
        await st.switchView('monitor', st.L['be.mon.windowTitle']);
        const ids = await openDemoSessions(st, SIDE);
        await st.h(async (h, ids) => { window.__dtFakeMonHistoryMin = 20; for (const id of ids) await h.invoke('monitor.add', [id]); }, ids);
        await sleep(2500);
        await st.moveTo(1000, 330, 900);
      },
      min: 10000,
    },
    {
      chapter: { ko: '통합 로그', en: 'Merged log' },
      sub: { ko: '통합 로그 — 여러 서버 출력을 한 창에, ERROR 만 걸러 보기', en: 'Merged log — several servers in one window, filtered to ERROR' },
      speak: { ko: '통합 로그는 여러 서버의 출력을 받은 순서대로 한 창에 모읍니다. 에러만 걸러 볼 수도 있습니다.', en: 'The merged log collects output from several servers in arrival order. Filter it down to errors in one step.' },
      run: async (st) => {
        await st.switchView('mergedlog', st.L['be.mlog.windowTitle']);
        const ids = await openDemoSessions(st, [{ hostId: 'h-1' }, { hostId: 'h-2' }, { adhoc: { host: 'app-prod-01' } }]);
        await st.h(async (h, ids) => { for (const id of ids) await h.invoke('mlog.add', [id]); }, ids);
        const rows = mlogRows(ids, 66, Date.now() + 66 * 180);
        // 줄이 흘러 들어오는 모습: 시각을 정해 묶음으로 보낸다(헤드리스 타이머 지연과 무관).
        for (let i = 0; i < rows.length; i += 2) {
          await st.h(async (h, r) => h.invoke('demo.mlogLines', [r]), rows.slice(i, i + 2));
          await sleep(140);
        }
        await sleep(1200);
        await st.click('.mlog-filter');
        await st.type('ERROR', 120);
        await sleep(3000);
      },
    },
    {
      chapter: { ko: '설치', en: 'Get it' },
      card: {
        kicker: { ko: 'Microsoft Store', en: 'Microsoft Store' },
        title: { ko: '"DariTerm" 을 검색하세요', en: 'Search for "DariTerm"' },
        sub: { ko: '다음 회: 5분 만에 옮겨 오기\nPuTTY · SecureCRT · SSH config 가져오기', en: 'Next: move over in 5 minutes\nImport from PuTTY, SecureCRT and SSH config' },
        foot: { ko: 'Windows 10/11 · 개인 사용 무료', en: 'Windows 10/11 · free for personal use' },
      },
      speak: { ko: '마이크로소프트 스토어에서 다리텀을 찾아 보세요. 다음 회에서는 쓰던 프로그램의 서버 목록을 옮겨 오는 법을 보여 드립니다.', en: 'Find DariTerm in the Microsoft Store. Next time: bringing over the servers from the tool you use now.' },
      after: 1200,
      min: 11000, // 유튜브 챕터는 마지막 것도 10초 이상이어야 한다
      keep: true,
    },
  ],
};

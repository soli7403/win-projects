// 4회 · 장애 볼 때: 서버 모니터링 + 통합 로그 (Windows 판 D195). 계획서 §3: 서버 6대 CPU·메모리·디스크 → Excel → 통합 로그 → ERROR 필터·일시 정지·파일로 계속 쓰기.
// 모니터 창·통합 로그 창은 실제 앱에서 따로 뜨는 창이다 — 영상은 같은 무대의 화면을 바꿔(switchView) 이어서 보인다(창 자석 동작은 보이지 않는다).
import { sleep } from '../stage.mjs';
import { seed, openDemoSessions, mlogRows } from '../demo.mjs';

const quick = async (st, text, combo = 'Enter') => {
  await st.keys('Control+k');
  await sleep(450);
  await st.type(text, 65);
  await sleep(600);
  await st.keys(combo);
  await sleep(1100);
};
// 보조 창은 본창과 따로 도는 가짜 백엔드라 기본 예시 서버(h-1, h-2)와 바로 연결로 연다.
const MON = [{ hostId: 'h-1' }, { adhoc: { host: 'web-prod-02' } }, { adhoc: { host: 'api-prod-01' } }, { hostId: 'h-2' }, { adhoc: { host: 'cache-01' } }, { adhoc: { host: 'batch-01' } }];
const LOG = [{ hostId: 'h-1' }, { hostId: 'h-2' }, { adhoc: { host: 'app-prod-01' } }];

// 통합 로그에 줄이 흘러 들어오는 모습 — 시각을 정해 묶음으로 보낸다(헤드리스 타이머 지연과 무관).
const flow = async (st, rows, gap = 140) => {
  for (let i = 0; i < rows.length; i += 2) {
    await st.h(async (h, r) => h.invoke('demo.mlogLines', [r]), rows.slice(i, i + 2));
    await sleep(gap);
  }
};

export default {
  id: 'ep4',
  title: { ko: 'DariTerm 사용법 4 · 장애 볼 때: 모니터링 + 통합 로그', en: 'DariTerm tutorial 4 · Troubleshooting: monitor + merged log' },

  async setup(st) {
    await seed(st);
    await st.page.locator('iframe').focus();
    await st.ov('place', 760, 470);
  },

  thumb: {
    step: 3,
    offset: 4,
    kicker: 'DariTerm',
    title: { ko: '서버 6대를<br><em>한 화면에</em>', en: 'Six servers,<br><em>one screen</em>' },
    sub: { ko: 'CPU·메모리·디스크 · 통합 로그 · ERROR 필터', en: 'CPU · memory · disk · merged log · ERROR filter' },
    badge: { ko: 'Windows 10/11 · 사용법 4', en: 'Windows 10/11 · Tutorial 4' },
  },

  yt: {
    ko: {
      short: '장애 볼 때: 모니터링 + 통합 로그',
      title: 'DariTerm 사용법 4 · 장애 볼 때 — 서버 6대 모니터링·Excel 내보내기·통합 로그·ERROR 필터',
      intro: '장애가 났을 때 서버 여러 대의 상태와 로그를 한눈에 보는 방법 — 서버 모니터링 창과 통합 로그 창을 보여 드립니다.',
      points: [
        '창 머리글의 단추 하나로 그 서버를 모니터 창·통합 로그 창에 넣기',
        '모니터 창: 서버 6대까지 CPU(파랑)·메모리(초록) 그래프, 디스크는 가장 찬 곳 하나(80% 주황·90% 빨강)',
        '터미널에 명령을 입력하지 않고 따로 읽음',
        'Excel 로 내보내기: 최근 1시간 기록을 차트가 든 Excel 파일로',
        '통합 로그: 세션 창 최대 4개의 출력을 받은 순서대로 한 창에 — 필터(정규식·제외), 일시 정지, 저장, 파일로 계속 쓰기',
      ],
      next: '반복 입력 자동화 — 로그인 스크립트, 출력 트리거, 매크로',
      tags: ['DariTerm', 'SSH 클라이언트', '서버 모니터링', '통합 로그', '로그 보기', '장애 대응', '터미널', 'Windows 터미널', '리눅스 서버'],
    },
    en: {
      short: 'Troubleshooting: monitor + merged log',
      title: 'DariTerm tutorial 4 · Troubleshooting — six-server monitor, Excel export, merged log and ERROR filter',
      intro: 'See the state and logs of many servers at a glance when something breaks: the server monitor window and the merged log window.',
      points: [
        'One button in the pane header adds that server to the monitor or the merged log',
        'Monitor window: up to six servers, CPU (blue) and memory (green) graphs, the fullest disk (orange from 80%, red from 90%)',
        'Reads its data separately — nothing is typed into your terminal',
        'Export to Excel: the last hour as an Excel file with charts',
        'Merged log: output from up to four panes in arrival order — filter (regex, exclude), pause, save, keep writing to a file',
      ],
      next: 'automating repeated input — login scripts, output triggers and macros.',
      tags: ['DariTerm', 'SSH client', 'server monitoring', 'merged log', 'log viewer', 'troubleshooting', 'terminal', 'Windows terminal', 'Linux server'],
    },
  },

  steps: [
    {
      chapter: { ko: '소개', en: 'Intro' },
      card: {
        kicker: { ko: 'DariTerm 사용법 · 4', en: 'DariTerm tutorial · 4' },
        title: { ko: '장애 볼 때', en: 'When something breaks' },
        sub: { ko: '서버 모니터링 · Excel 내보내기 · 통합 로그 · ERROR 필터', en: 'Server monitor · Excel export · merged log · ERROR filter' },
        foot: { ko: 'Windows 10/11 · 화면은 예시 데이터', en: 'Windows 10/11 · sample data on screen' },
      },
      speak: { ko: '장애가 나면 서버 여러 대의 상태와 로그를 동시에 봐야 합니다. 모니터링 창과 통합 로그 창으로 한눈에 보는 방법을 보여 드립니다.', en: 'When something breaks you need the state and logs of several servers at once. Here is how the monitor and merged log windows put them on one screen.' },
      after: 300,
      min: 11000,
    },
    {
      chapter: { ko: '창 머리글의 두 단추', en: 'Two buttons in the pane header' },
      sub: { ko: '창 머리글 — 그래프 단추는 모니터링, 그 옆은 통합 로그', en: 'Pane header — the graph button adds to the monitor, the next one to the merged log' },
      speak: { ko: '서버 창 머리글에 단추 두 개가 있습니다. 그래프 단추는 이 서버를 모니터 창에 넣고, 옆 단추는 이 창의 출력을 통합 로그에 넣습니다.', en: 'The pane header has two buttons. The graph button adds this server to the monitor window, and the one next to it sends this pane\'s output to the merged log.' },
      run: async (st) => {
        await quick(st, 'web-prod-01');
        await st.highlight('.pane-mon');
        await st.moveToEl('.pane-mon');
        await sleep(1800);
        await st.highlight('.pane-mlog');
        await st.moveToEl('.pane-mlog');
        await sleep(1800);
        await st.highlight(null);
        await st.click('.pane-mon');
        await sleep(700);
      },
    },
    {
      chapter: { ko: '서버 6대 한눈에', en: 'Six servers at a glance' },
      sub: { ko: '모니터 창 — 서버 6대까지, 파란 선 CPU · 초록 선 메모리', en: 'Monitor window — up to six servers, blue CPU and green memory' },
      speak: { ko: '모니터 창에는 서버를 여섯 대까지 넣습니다. 파란 선이 씨피유, 초록 선이 메모리입니다. 값은 터미널에 명령을 입력하지 않고 따로 읽습니다.', en: 'The monitor window holds up to six servers. Blue is CPU and green is memory. The values are read separately, without typing into your terminal.' },
      run: async (st) => {
        await st.switchView('monitor', st.L['be.mon.windowTitle']);
        const ids = await openDemoSessions(st, MON);
        await st.h(async (h, ids) => { window.__dtFakeMonHistoryMin = 20; for (const id of ids) await h.invoke('monitor.add', [id]); }, ids);
        await sleep(2500);
        await st.moveTo(1000, 330, 900);
        await sleep(800);
        await st.highlight('.mon-head', 'db-prod-01');
        await sleep(2200);
        await st.highlight(null);
      },
    },
    {
      sub: { ko: '디스크는 가장 찬 곳 하나 — 80% 넘으면 주황, 90% 넘으면 빨강', en: 'Disk shows the fullest mount — orange from 80%, red from 90%' },
      speak: { ko: '디스크는 가장 많이 찬 곳 하나만 보입니다. 팔십 퍼센트를 넘으면 주황색, 구십 퍼센트를 넘으면 빨간색이라 위험한 서버가 바로 눈에 띕니다.', en: 'Disk shows only the fullest mount. It turns orange above 80 percent and red above 90, so the server in trouble stands out.' },
      run: async (st) => {
        // 가짜 표본은 열 번에 한 번 디스크를 싣는다 — 모든 칸에 보일 때까지 기다린다.
        await sleep(3500);
        await st.highlight('.mon-head', 'cache-01');
        await sleep(2400);
        await st.highlight(null);
      },
    },
    {
      chapter: { ko: 'Excel 로 내보내기', en: 'Export to Excel' },
      sub: { ko: '칸의 Excel 단추 — 최근 1시간 기록을 차트가 든 Excel 파일로', en: 'The Excel button — the last hour as an Excel file with charts' },
      speak: { ko: '칸 머리의 엑셀 단추를 누르면 최근 한 시간 기록을 차트가 든 엑셀 파일로 저장합니다. 장애 보고서에 그대로 붙일 수 있습니다.', en: 'The Excel button saves the last hour as an Excel file with charts, ready to drop into an incident report.' },
      run: async (st) => {
        const label = st.L['mon.export'] ?? null;
        const sel = label ? `.icon-btn[aria-label="${label}"]` : '.mon-head .icon-btn';
        await st.highlight(sel, null, 3);
        await sleep(1200);
        await st.click(sel, null, { nth: 3 });
        await sleep(1500);
        await st.highlight(null);
      },
    },
    {
      chapter: { ko: '통합 로그', en: 'Merged log' },
      sub: { ko: '통합 로그 — 여러 서버의 출력을 받은 순서대로 한 창에', en: 'Merged log — output from several servers in arrival order' },
      speak: { ko: '통합 로그는 여러 서버의 출력을 받은 순서대로 한 창에 모읍니다. 줄 앞의 서버 이름과 색으로 어디서 온 줄인지 구분합니다.', en: 'The merged log collects output from several servers in the order it arrives. The server name and color in front of each line show where it came from.' },
      run: async (st) => {
        await st.switchView('mergedlog', st.L['be.mlog.windowTitle']);
        const ids = await openDemoSessions(st, LOG);
        await st.h(async (h, ids) => { for (const id of ids) await h.invoke('mlog.add', [id]); }, ids);
        st.mlogIds = ids;
        await flow(st, mlogRows(ids, 60, Date.now() + 60 * 180));
        await sleep(800);
      },
    },
    {
      chapter: { ko: 'ERROR 필터', en: 'ERROR filter' },
      sub: { ko: '필터에 ERROR — 그 말이 든 줄만 남습니다 (.* 정규식 · 제외)', en: 'Type ERROR in the filter — only matching lines stay (.* regex, Exclude)' },
      speak: { ko: '필터 칸에 에러라고 치면 그 말이 든 줄만 남습니다. 정규식으로 찾거나, 반대로 그 줄을 빼고 볼 수도 있습니다.', en: 'Type ERROR in the filter and only those lines remain. You can also use a regular expression, or exclude matching lines instead.' },
      run: async (st) => {
        await st.click('.mlog-filter');
        await st.type('ERROR', 120);
        await sleep(1200);
        await flow(st, mlogRows(st.mlogIds, 30, Date.now() + 30 * 180), 160);
        await sleep(1200);
      },
    },
    {
      chapter: { ko: '일시 정지', en: 'Pause' },
      sub: { ko: '일시 정지 — 화면은 멈추고, 들어오는 줄은 계속 받습니다 ("새 줄 n개")', en: 'Pause — the view freezes while new lines keep arriving ("n new lines")' },
      speak: { ko: '줄이 너무 빨리 지나가면 일시 정지를 누릅니다. 화면은 멈추지만 들어오는 줄은 계속 받아 두고, 몇 줄이 새로 왔는지 보여 줍니다.', en: 'If lines scroll by too fast, press Pause. The view stops, but incoming lines are still collected and counted.' },
      run: async (st) => {
        // 필터를 비워 전체 줄로 돌아간다.
        await st.click('.mlog-filter');
        await st.keys('Control+a', 0);
        await st.keys('Backspace', 0);
        await sleep(600);
        await st.click('.btn.small-btn', st.L['mlog.pause']);
        await sleep(600);
        await flow(st, mlogRows(st.mlogIds, 24, Date.now() + 24 * 180), 180);
        await sleep(1500);
      },
    },
    {
      chapter: { ko: '파일로 계속 쓰기', en: 'Keep writing to a file' },
      sub: { ko: '파일로 계속 쓰기 — 들어오는 줄을 파일에 이어서 기록 (저장은 지금까지 받은 줄)', en: 'Keep writing to a file — new lines are appended as they arrive (Save writes what you have so far)' },
      speak: { ko: '파일로 계속 쓰기를 켜면 들어오는 줄을 파일에 계속 이어서 적습니다. 장애가 끝날 때까지 기록을 남겨 둘 때 씁니다.', en: 'Turn on Keep writing to a file and every new line is appended to a file, so you keep a full record until the incident is over.' },
      run: async (st) => {
        await st.click('.btn.small-btn', st.L['mlog.resume']);
        await sleep(800);
        await st.click('[data-testid="mlog-record"]');
        await sleep(900);
        await flow(st, mlogRows(st.mlogIds, 20, Date.now() + 20 * 180), 160);
        await sleep(1200);
      },
    },
    {
      chapter: { ko: '다음 회', en: 'Next' },
      card: {
        kicker: { ko: 'Microsoft Store', en: 'Microsoft Store' },
        title: { ko: '"DariTerm" 을 검색하세요', en: 'Search for "DariTerm"' },
        sub: { ko: '다음 회: 반복 입력 자동화\n로그인 스크립트 · 출력 트리거 · 매크로', en: 'Next: automating repeated input\nlogin scripts · output triggers · macros' },
        foot: { ko: 'Windows 10/11 · 개인 사용 무료', en: 'Windows 10/11 · free for personal use' },
      },
      speak: { ko: '다음 회에서는 매번 치는 입력을 자동으로 처리하는 방법을 보여 드립니다.', en: 'Next time: letting DariTerm handle the input you type over and over.' },
      after: 1200,
      min: 11000,
      keep: true,
    },
  ],
};

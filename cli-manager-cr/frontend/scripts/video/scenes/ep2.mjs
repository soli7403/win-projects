// 2회 · 여러 서버에 한 번에 명령 (Windows 판 D195). 계획서 §3: 같은 서버 하나 더(Ctrl+Shift+D/E) → 창 나누기 → 일괄 입력 → 명령 모음(변수) → 운영 서버 위험 명령 확인.
// 운영 서버 위험 명령 확인은 직접 친 Enter·붙여넣기·매크로에 걸린다(behavior/terminal.md §6) — 그래서 직접 입력으로 보인다.
import { sleep } from '../stage.mjs';
import { seed } from '../demo.mjs';

const quick = async (st, text, combo = 'Enter') => {
  await st.keys('Control+k');
  await sleep(450);
  await st.type(text, 65);
  await sleep(600);
  await st.keys(combo);
  await sleep(1100);
};

export default {
  id: 'ep2',
  title: { ko: 'DariTerm 사용법 2 · 여러 서버에 한 번에 명령', en: 'DariTerm tutorial 2 · One command, many servers' },

  async setup(st) {
    await seed(st);
    await st.page.locator('iframe').focus();
    await st.ov('place', 760, 470);
  },

  thumb: {
    step: 5,
    offset: 5,
    kicker: 'DariTerm',
    title: { ko: '한 번 치면<br><em>세 서버</em>에', en: 'Type once,<br><em>run on three</em>' },
    sub: { ko: '창 나누기 · 일괄 입력 · 명령 모음', en: 'Split panes · broadcast · snippets' },
    badge: { ko: 'Windows 10/11 · 사용법 2', en: 'Windows 10/11 · Tutorial 2' },
  },

  yt: {
    ko: {
      short: '여러 서버에 한 번에 명령',
      title: 'DariTerm 사용법 2 · 여러 서버에 한 번에 명령 (창 나누기·일괄 입력·명령 모음·운영 서버 보호)',
      intro: '서버 여러 대에 같은 명령을 넣을 때 쓰는 기능 — 창 나누기, 일괄 입력, 명령 모음, 운영 서버 위험 명령 확인을 보여 드립니다.',
      points: [
        'Ctrl+Shift+D / Ctrl+Shift+E: 같은 서버를 오른쪽·아래에 하나 더(로그를 보며 작업)',
        'Ctrl+Shift+T 새 탭 → 빠른 연결에서 Ctrl+Enter 오른쪽 · Shift+Enter 아래로 서버 세 대를 한 화면에',
        'Ctrl+Shift+B 일괄 입력: 한 번 친 명령이 보이는 모든 창에, 결과를 나란히 비교',
        '명령 모음: 저장해 둔 명령을 클릭 한 번으로, {{이름}} 변수는 실행할 때 값을 물음',
        '운영 서버 보호: 재시작·삭제 같은 위험 명령은 보내기 전에 한 번 더 확인',
      ],
      next: '파일 옮기기 — PC ↔ 서버, 서버 ↔ 서버, 끊긴 전송 이어 보내기',
      tags: ['DariTerm', 'SSH 클라이언트', '터미널', 'Windows 터미널', '일괄 입력', '창 나누기', '명령 모음', '서버 관리', '리눅스 서버'],
    },
    en: {
      short: 'One command, many servers',
      title: 'DariTerm tutorial 2 · One command, many servers (split panes, broadcast, snippets, production guard)',
      intro: 'Features for running the same command on several servers: split panes, broadcast input, snippets and the production guard.',
      points: [
        'Ctrl+Shift+D / Ctrl+Shift+E: the same server again on the right or below (watch a log while you work)',
        'Ctrl+Shift+T new tab, then Ctrl+Enter (right) and Shift+Enter (below) in quick connect for three servers on one screen',
        'Ctrl+Shift+B broadcast: one command to every visible pane, results side by side',
        'Snippets: saved commands in one click; {{name}} variables ask for a value when run',
        'Production guard: risky commands such as restart or delete ask before they are sent',
      ],
      next: 'moving files — PC ↔ server, server ↔ server and resuming interrupted copies.',
      tags: ['DariTerm', 'SSH client', 'terminal', 'Windows terminal', 'broadcast input', 'split panes', 'snippets', 'server management', 'Linux server'],
    },
  },

  steps: [
    {
      chapter: { ko: '소개', en: 'Intro' },
      card: {
        kicker: { ko: 'DariTerm 사용법 · 2', en: 'DariTerm tutorial · 2' },
        title: { ko: '여러 서버에 한 번에 명령', en: 'One command, many servers' },
        sub: { ko: '창 나누기 · 일괄 입력 · 명령 모음 · 운영 서버 보호', en: 'Split panes · broadcast · snippets · production guard' },
        foot: { ko: 'Windows 10/11 · 화면은 예시 데이터', en: 'Windows 10/11 · sample data on screen' },
      },
      speak: { ko: '서버 여러 대에 같은 명령을 넣어야 할 때가 많습니다. 창을 나누고, 한 번에 입력하고, 자주 쓰는 명령은 저장해 두는 방법을 보여 드립니다.', en: 'You often need to run the same command on several servers. Here is how to split panes, type once for all of them, and keep the commands you use most.' },
      after: 300,
      min: 11000,
    },
    {
      chapter: { ko: '같은 서버 하나 더', en: 'Same server, second pane' },
      sub: { ko: 'Ctrl+Shift+D — 같은 서버를 오른쪽에 하나 더 (아래는 Ctrl+Shift+E)', en: 'Ctrl+Shift+D — the same server again on the right (Ctrl+Shift+E below)' },
      speak: { ko: '먼저 서버 하나에 접속한 뒤 컨트롤 시프트 디를 누르면, 같은 서버가 오른쪽에 하나 더 열립니다. 아래로 열려면 컨트롤 시프트 이입니다.', en: 'Connect to a server, then press Control Shift D to open the same server again on the right. Control Shift E opens it below.' },
      run: async (st) => {
        await quick(st, 'web-prod-01');
        await st.keys('Control+Shift+D');
        await sleep(1500);
      },
    },
    {
      sub: { ko: '한쪽에서는 로그를 보고, 다른 쪽에서 작업합니다', en: 'Watch the log on one side, work on the other' },
      speak: { ko: '한쪽 창에서는 로그를 보고, 다른 창에서 작업할 때 편합니다.', en: 'Handy for watching a log in one pane while you work in the other.' },
      run: async (st) => {
        await st.typeLine('tail -n 3 /var/log/app/error.log', 45);
        await sleep(1500);
      },
    },
    {
      chapter: { ko: '여러 서버를 한 화면에', en: 'Several servers side by side' },
      sub: { ko: 'Ctrl+Shift+T 새 탭 → Ctrl+Enter 오른쪽 · Shift+Enter 아래', en: 'Ctrl+Shift+T new tab → Ctrl+Enter right · Shift+Enter below' },
      speak: { ko: '이번에는 서버 세 대를 한 화면에 엽니다. 컨트롤 시프트 티로 새 탭을 열고, 빠른 연결에서 컨트롤 엔터는 오른쪽, 시프트 엔터는 아래에 엽니다.', en: 'Now open three servers on one screen. Control Shift T opens a new tab. In quick connect, Control Enter opens to the right and Shift Enter below.' },
      run: async (st) => {
        await st.keys('Control+Shift+T');
        await sleep(600);
        await st.type('web-prod-01', 65);
        await sleep(500);
        await st.keys('Enter');
        await sleep(1100);
        await quick(st, 'web-prod-02', 'Control+Enter');
        await quick(st, 'api-prod', 'Shift+Enter');
      },
    },
    {
      chapter: { ko: '일괄 입력', en: 'Broadcast input' },
      sub: { ko: 'Ctrl+Shift+B 일괄 입력 — 한 번 친 명령이 보이는 모든 창에', en: 'Ctrl+Shift+B broadcast — what you type goes to every visible pane' },
      speak: { ko: '컨트롤 시프트 비로 일괄 입력을 켭니다. 이제 한 번 친 명령이 보이는 모든 창에 함께 들어갑니다.', en: 'Turn on broadcast with Control Shift B. Whatever you type now goes to every visible pane.' },
      run: async (st) => {
        await st.keys('Control+Shift+B');
        await sleep(900);
        await st.typeLine('uptime', 80);
        await sleep(900);
        await st.typeLine('df -h', 90);
        await sleep(1200);
        await st.highlight(null);
      },
    },
    {
      sub: { ko: '결과를 나란히 비교 — 디스크가 찬 서버가 바로 보입니다', en: 'Compare results side by side — the fuller disk stands out' },
      speak: { ko: '결과가 나란히 나오니 서버끼리 비교하기 쉽습니다. 어느 서버의 디스크가 더 찼는지 한눈에 보입니다.', en: 'The results sit side by side, so comparing servers is easy. You can see at a glance which disk is fuller.' },
      run: async (st) => {
        await st.moveToEl('.pane', 'web-prod-02');
        await sleep(1200);
        await st.moveToEl('.pane', 'api-prod-01');
        await sleep(1200);
      },
    },
    {
      chapter: { ko: '명령 모음', en: 'Snippets' },
      sub: { ko: '왼쪽 위 명령 모음 — 저장해 둔 명령을 누르면 입력됩니다', en: 'Snippets at the top left — click a saved command to send it' },
      speak: { ko: '자주 쓰는 명령은 명령 모음에 저장해 둡니다. 누르기만 하면 입력되고, 일괄 입력이 켜져 있으면 모든 창에 들어갑니다.', en: 'Save frequent commands as snippets. One click sends them, and with broadcast on they go to every pane.' },
      run: async (st) => {
        await st.click(`.icon-btn[aria-label="${st.L['shell.snippets']}"]`);
        await sleep(1000);
        await st.click('.snip-item', st.lang === 'ko' ? '디스크 사용량' : 'Disk usage');
        await sleep(1500);
      },
    },
    {
      sub: { ko: '{{이름}} 을 넣은 명령은 실행할 때 값을 묻습니다', en: 'Commands with {{name}} ask for the value when you run them' },
      speak: { ko: '명령 안에 중괄호 두 개로 이름을 넣어 두면, 실행할 때 값을 물어봅니다. 기본값이 채워져 있어 엔터만 눌러도 됩니다.', en: 'Put a name in double braces and DariTerm asks for the value when you run it. A default is filled in, so Enter is often enough.' },
      run: async (st) => {
        await st.click('.snip-item', st.lang === 'ko' ? '최근 오류 로그' : 'Recent errors');
        await sleep(1600);
        await st.keys('Enter');
        await sleep(1500);
      },
    },
    {
      chapter: { ko: '운영 서버 보호', en: 'Production guard' },
      sub: { ko: '운영 서버에 재시작·삭제 같은 위험 명령을 치면 한 번 더 묻습니다', en: 'Risky commands on production servers ask for confirmation first' },
      speak: { ko: '운영 서버에서 재시작이나 삭제 같은 위험한 명령을 치면, 보내기 전에 한 번 더 묻습니다. 실수로 엔터를 눌러도 막을 수 있습니다.', en: 'On a production server, risky commands such as restart or delete ask before they are sent, so a slip of the Enter key is caught.' },
      run: async (st) => {
        await st.click('.pane', 'web-prod-01');
        await sleep(300);
        await st.typeLine('sudo systemctl restart nginx', 70);
        await sleep(1800);
        await st.click('[role="dialog"] .btn', st.L['common.cancel']);
        await sleep(800);
      },
    },
    {
      chapter: { ko: '다음 회', en: 'Next' },
      card: {
        kicker: { ko: 'Microsoft Store', en: 'Microsoft Store' },
        title: { ko: '"DariTerm" 을 검색하세요', en: 'Search for "DariTerm"' },
        sub: { ko: '다음 회: 파일 옮기기\nPC ↔ 서버 · 서버 ↔ 서버 · 이어 보내기', en: 'Next: moving files\nPC ↔ server · server ↔ server · resume' },
        foot: { ko: 'Windows 10/11 · 개인 사용 무료', en: 'Windows 10/11 · free for personal use' },
      },
      speak: { ko: '다음 회에서는 피시와 서버, 서버와 서버 사이에 파일을 옮기는 법을 보여 드립니다.', en: 'Next time: moving files between your PC and servers, and from server to server.' },
      after: 1200,
      min: 11000,
      keep: true,
    },
  ],
};

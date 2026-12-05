// 6회 · 접속 경로: 경유 서버·포트 포워딩·SSH 키 (Windows 판 D195). 계획서 §3·§3.1.
// 포워딩 정보 창의 연결 수·전송량은 가짜 백엔드가 물을 때마다 정해진 순서로 키운다(session.forwards) — [새로고침] 변화가 늘 같게 찍힌다.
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
const DLG = '[role="dialog"]';

export default {
  id: 'ep6',
  title: { ko: 'DariTerm 사용법 6 · 접속 경로: 경유 서버·포트 포워딩·SSH 키', en: 'DariTerm tutorial 6 · Connection paths: jump hosts, port forwarding, SSH keys' },

  async setup(st) {
    await seed(st);
    await st.page.locator('iframe').focus();
    await st.ov('place', 760, 470);
  },

  thumb: {
    step: 5,
    offset: 2,
    kicker: 'DariTerm',
    title: { ko: '포워딩이 살아 있나?<br><em>한눈에</em>', en: 'Is my tunnel up?<br><em>See it at a glance</em>' },
    sub: { ko: '경유 서버 · 포트 포워딩 상태·전송량 · SSH 키', en: 'Jump hosts · forwarding status & traffic · SSH keys' },
    badge: { ko: 'Windows 10/11 · 사용법 6', en: 'Windows 10/11 · Tutorial 6' },
  },

  yt: {
    ko: {
      short: '접속 경로: 경유 서버·포트 포워딩·SSH 키',
      title: 'DariTerm 사용법 6 · 접속 경로 — 경유 서버(ProxyJump), 포트 포워딩 상태·전송량, SSH 키 만들기·등록',
      intro: '경유 서버를 거쳐 접속하고, 포트 포워딩이 지금 살아 있는지·누가 쓰고 있는지·얼마나 오갔는지 창 머리글에서 바로 확인하고, SSH 키를 만들어 서버에 등록하는 방법을 보여 드립니다.',
      points: [
        '경유 서버(ProxyJump): 서버 수정 > 고급에서 고르면 접속할 때 거쳐 감',
        '접속하면 터미널에 포워딩마다 결과 한 줄(실패는 빨강)',
        '창 머리글의 ⇄ 숫자 — 포워딩 개수, 실패가 있으면 경고색',
        '포워딩 정보 창: 종류·듣는 주소·대상·상태(연결 수)·전송량(↑ 보낸 양 · ↓ 받은 양, 접속 뒤 누적), [새로고침]·[복사]',
        '제목 줄 우클릭 > 공개 키를 이 서버에 등록… — 그 자리에서 SSH 키를 만들고 authorized_keys 에 추가, 다음 접속부터 키로 로그인',
      ],
      next: '안전하게 쓰기 — 앱 잠금·복구 코드, 백업·복원, 여러 PC 동기화',
      tags: ['DariTerm', 'SSH 클라이언트', '포트 포워딩', 'SSH 터널', 'ProxyJump', '경유 서버', 'SSH 키', '터미널', 'Windows 터미널'],
    },
    en: {
      short: 'Connection paths: jump hosts, port forwarding, SSH keys',
      title: 'DariTerm tutorial 6 · Connection paths — jump hosts (ProxyJump), port forwarding status and traffic, SSH keys',
      intro: 'Connect through a jump host, check right from the pane header whether your port forwards are up, who is using them and how much went through, and create an SSH key and install it on a server.',
      points: [
        'Jump host (ProxyJump): pick it in Edit server > Advanced and connections go through it',
        'On connect, one result line per forward in the terminal (failures in red)',
        'The ⇄ number in the pane header — forward count, warning color if any failed',
        'Forwarding window: type, listen address, destination, status (connections) and traffic (↑ sent, ↓ received since connecting), Refresh and Copy',
        'Right-click the title bar > Install public key on this server… — create an SSH key on the spot, add it to authorized_keys and log in with it next time',
      ],
      next: 'staying safe — app lock and recovery code, backup and restore, sync across PCs.',
      tags: ['DariTerm', 'SSH client', 'port forwarding', 'SSH tunnel', 'ProxyJump', 'jump host', 'SSH key', 'terminal', 'Windows terminal'],
    },
  },

  steps: [
    {
      chapter: { ko: '소개', en: 'Intro' },
      card: {
        kicker: { ko: 'DariTerm 사용법 · 6', en: 'DariTerm tutorial · 6' },
        title: { ko: '접속 경로', en: 'Connection paths' },
        sub: { ko: '경유 서버 · 포트 포워딩 상태·전송량 · SSH 키', en: 'Jump hosts · forwarding status & traffic · SSH keys' },
        foot: { ko: 'Windows 10/11 · 화면은 예시 데이터', en: 'Windows 10/11 · sample data on screen' },
      },
      speak: { ko: '데이터베이스 서버처럼 바로 들어갈 수 없는 서버는 경유 서버를 거치고, 포트 포워딩으로 길을 엽니다. 그 길이 지금 살아 있는지 한눈에 보는 방법과 에스에스에이치 키 등록까지 보여 드립니다.', en: 'Servers like a database often sit behind a jump host and are reached through port forwards. Here is how to see whether those tunnels are up, and how to set up an SSH key.' },
      after: 300,
      min: 11000,
    },
    {
      chapter: { ko: '경유 서버', en: 'Jump host' },
      sub: { ko: '서버 수정 > 고급 — 경유 서버(ProxyJump): 먼저 거쳐 갈 서버', en: 'Edit server > Advanced — jump host (ProxyJump): the server to go through first' },
      speak: { ko: '서버 수정 창의 고급 탭에서 경유 서버를 고릅니다. 디비 서버는 배스천 서버를 거쳐 들어가도록 해 두었습니다.', en: 'Pick a jump host in the Advanced tab of the server editor. This database server is reached through the bastion.' },
      run: async (st) => {
        await st.click('.side-row', 'db-prod-01', { button: 'right' });
        await sleep(700);
        await st.click('.ctx-item', st.L['common.edit']);
        await sleep(1100);
        await st.click(`${DLG} [role="tab"]`, st.L['host.tabAdv']);
        await sleep(1100);
        await st.highlight(`${DLG} select`, null, 0);
        await st.moveToEl(`${DLG} select`, null, 0);
        await sleep(2400);
        await st.highlight(null);
      },
    },
    {
      sub: { ko: '포트 포워딩 탭 — 로컬(L)·원격(R)·동적(D, SOCKS) 세 종류, 고치는 곳은 여기 하나', en: 'Port forwarding tab — local (L), remote (R) and dynamic (D, SOCKS); this is the one place to change them' },
      speak: { ko: '포트 포워딩 탭에는 로컬, 원격, 동적 세 가지를 넣어 두었습니다. 포워딩을 고치는 곳은 여기 한 곳입니다.', en: 'The Port forwarding tab holds three kinds: local, remote and dynamic. This is the only place you edit them.' },
      run: async (st) => {
        await st.click(`${DLG} [role="tab"]`, st.L['host.tabFwd']);
        await sleep(1100);
        await st.highlight(`${DLG} table`);
        await sleep(2600);
        await st.highlight(null);
        await st.click(`${DLG} .btn`, st.L['common.cancel']);
        await sleep(600);
      },
    },
    {
      sub: { ko: '접속하면 경유 서버를 거쳐 연결 — 포워딩 결과도 한 줄씩 (실패는 빨강)', en: 'Connecting goes through the jump host — one result line per forward (failures in red)' },
      speak: { ko: '접속하면 경유 서버를 거쳐 연결하고, 포워딩마다 결과를 한 줄씩 보여 줍니다. 실패한 것은 빨간색입니다.', en: 'When you connect, DariTerm goes through the jump host and prints one result line per forward. Failures show in red.' },
      run: async (st) => {
        await quick(st, 'db-prod-01');
        await sleep(800);
        await st.highlight('.xterm-screen');
        await sleep(2200);
        await st.highlight(null);
      },
    },
    {
      chapter: { ko: '포워딩 상태·전송량 한눈에', en: 'Forwarding status and traffic' },
      sub: { ko: '머리글의 ⇄ 3 — 포워딩 개수 (실패가 있으면 경고색)', en: 'The ⇄ 3 in the header — the number of forwards (warning color if any failed)' },
      speak: { ko: '창 머리글의 화살표 숫자는 포워딩 개수입니다. 하나라도 실패하면 경고색으로 바뀝니다.', en: 'The arrow number in the pane header is the forward count. It turns to a warning color if any of them failed.' },
      run: async (st) => {
        await st.highlight('.pane-fwd');
        await st.moveToEl('.pane-fwd');
        await sleep(2400);
        await st.highlight(null);
      },
    },
    {
      sub: { ko: '누르면 — 종류·듣는 주소·대상·상태(연결 수)·전송량을 한 창에', en: 'Click it — type, listen address, destination, status (connections) and traffic in one window' },
      speak: { ko: '누르면 포워딩 정보 창이 열립니다. 어디로 이어지는지, 지금 몇 개의 연결이 쓰고 있는지, 얼마나 오갔는지 한 창에 나옵니다. 위쪽 화살표는 보낸 양, 아래쪽 화살표는 받은 양입니다.', en: 'Click it to open the forwarding window: where each forward leads, how many connections use it right now, and how much went through. Up arrow is sent, down arrow is received.' },
      run: async (st) => {
        await st.click('.pane-fwd');
        await sleep(1300);
        await st.highlight(`${DLG} table`);
        await sleep(3200);
        await st.highlight(null);
      },
    },
    {
      sub: { ko: 'DB 도구로 조회한 뒤 [새로고침] — 연결 수와 ↓ 가 늘어납니다 (창을 열 때 한 번 읽음)', en: 'After querying from your DB tool, Refresh — connections and ↓ go up (read once when the window opens)' },
      speak: { ko: '디비 도구로 조회를 하고 새로고침을 누르면 연결 수와 받은 양이 늘어난 것이 보입니다. 정보는 창을 열 때 한 번 읽고, 다시 보려면 새로고침을 누릅니다.', en: 'Run a query from your database tool and press Refresh: the connection count and received bytes go up. The window reads once when it opens; press Refresh to read again.' },
      run: async (st) => {
        await st.click(`${DLG} .btn`, null, { nth: 0 });
        await sleep(1600);
        await st.click(`${DLG} .btn`, null, { nth: 0 });
        await sleep(1800);
      },
    },
    {
      sub: { ko: '[복사] — 표를 그대로 클립보드에 · 제목 줄 우클릭 > 포트 포워딩 보기 로도 열립니다', en: 'Copy puts the table on the clipboard · also opens from right-clicking the title bar > View port forwarding' },
      speak: { ko: '복사를 누르면 표를 그대로 클립보드에 담아 동료에게 붙여 줄 수 있습니다. 이 창은 제목 줄 우클릭 메뉴에서도 열립니다.', en: 'Copy puts the table on the clipboard, ready to paste to a colleague. The window also opens from the title bar\'s right-click menu.' },
      run: async (st) => {
        await st.click(`${DLG} .btn`, null, { nth: 1 });
        await sleep(1200);
        await st.click(`${DLG} .btn.primary`);
        await sleep(600);
        await st.click('.pane-head', 'db-prod-01', { button: 'right' });
        await sleep(700);
        await st.highlight('.ctx-item', st.L['fwdinfo.menu'].split('(')[0].trim());
        await sleep(2000);
        await st.highlight(null);
        await st.page.keyboard.press('Escape');
        await sleep(400);
      },
    },
    {
      chapter: { ko: 'SSH 키 만들기·등록', en: 'Create and install an SSH key' },
      sub: { ko: '제목 줄 우클릭 > 공개 키를 이 서버에 등록… — 키가 없으면 그 자리에서 만들기', en: 'Right-click the title bar > Install public key on this server… — no key yet? Create one right there' },
      speak: { ko: '비밀번호 대신 키로 접속하려면 제목 줄을 우클릭해 공개 키를 이 서버에 등록을 고릅니다. 키가 없으면 그 자리에서 만듭니다.', en: 'To log in with a key instead of a password, right-click the title bar and choose Install public key on this server. No key yet? Create one right there.' },
      run: async (st) => {
        await quick(st, 'web-prod-01');
        await st.click('.pane-head', 'web-prod-01', { button: 'right' });
        await sleep(700);
        await st.click('.ctx-item', st.L['key.installMenu']);
        await sleep(1100);
        await st.click(`${DLG} .btn`, st.L['key.generate']);
        await sleep(1000);
        await st.click(`${DLG} input.input`);
        await st.type('my-laptop', 110);
        await sleep(600);
        await st.click(`${DLG} .btn.primary`, st.L['key.create']);
        await sleep(1400);
      },
    },
    {
      sub: { ko: '[등록] — 서버의 authorized_keys 에 한 줄 추가, 다음 접속부터 이 키로 로그인', en: 'Install — one line added to authorized_keys; next time you log in with this key' },
      speak: { ko: '등록을 누르면 서버의 어소라이즈드 키 파일에 공개 키를 한 줄 넣고, 다음 접속부터 이 키로 로그인하도록 서버 설정도 바꿉니다. 키는 앱 보관함에 암호화되어 저장됩니다.', en: 'Install adds the public key to the server\'s authorized keys and switches this server to key login from the next connection. The key is stored encrypted in the app vault.' },
      run: async (st) => {
        await st.highlight(`${DLG} .switch`);
        await sleep(1600);
        await st.highlight(null);
        await st.click(`${DLG} .btn.primary`, st.L['key.installOk']);
        await sleep(2600);
      },
    },
    {
      chapter: { ko: '다음 회', en: 'Next' },
      card: {
        kicker: { ko: 'Microsoft Store', en: 'Microsoft Store' },
        title: { ko: '"DariTerm" 을 검색하세요', en: 'Search for "DariTerm"' },
        sub: { ko: '다음 회: 안전하게 쓰기\n앱 잠금 · 백업·복원 · 동기화', en: 'Next: staying safe\napp lock · backup and restore · sync' },
        foot: { ko: 'Windows 10/11 · 개인 사용 무료', en: 'Windows 10/11 · free for personal use' },
      },
      speak: { ko: '다음 회에서는 앱 잠금과 백업, 여러 피시 동기화로 안전하게 쓰는 방법을 보여 드립니다.', en: 'Next time: app lock, backups and syncing across PCs.' },
      after: 1200,
      min: 11000,
      keep: true,
    },
  ],
};

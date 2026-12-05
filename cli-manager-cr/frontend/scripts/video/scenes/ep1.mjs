// 1회 · 5분 만에 옮겨 오기 (Windows 판 D195). 계획서 §3: 가져오기 → 폴더·운영 표시 → Ctrl+K 이름 일부·user@host → 앱 잠금.
// 빈 목록에서 시작한다(seed empty). 가져오기 후보는 가짜 백엔드 import.scan(__dtFakeRich 면 8개).
import { sleep } from '../stage.mjs';
import { seed } from '../demo.mjs';

const quick = async (st, text, combo = 'Enter') => {
  await st.keys('Control+k');
  await sleep(500);
  await st.type(text, 70);
  await sleep(900);
  await st.keys(combo);
  await sleep(1200);
};

export default {
  id: 'ep1',
  title: { ko: 'DariTerm 사용법 1 · 5분 만에 옮겨 오기', en: 'DariTerm tutorial 1 · Move over in 5 minutes' },

  async setup(st) {
    await seed(st, 'dark', { empty: true });
    await st.page.locator('iframe').focus();
    await st.ov('place', 760, 470);
  },

  thumb: {
    step: 4,
    offset: 3,
    kicker: 'DariTerm',
    title: { ko: '쓰던 서버 목록,<br><em>그대로</em> 가져오기', en: 'Bring your servers<br><em>as they are</em>' },
    sub: { ko: 'PuTTY · SecureCRT · SSH config', en: 'PuTTY · SecureCRT · SSH config' },
    badge: { ko: 'Windows 10/11 · 사용법 1', en: 'Windows 10/11 · Tutorial 1' },
  },

  yt: {
    ko: {
      short: '5분 만에 옮겨 오기',
      title: 'DariTerm 사용법 1 · 5분 만에 옮겨 오기 (PuTTY·SecureCRT·SSH config 서버 목록 가져오기)',
      intro: '쓰던 터미널 프로그램의 서버 목록을 DariTerm 으로 가져와 정리하고, 바로 접속하는 데까지 보여 드립니다.',
      points: [
        '가져오기: PuTTY 저장 세션 · SecureCRT 세션 폴더 · ~/.ssh/config 를 한 번에 찾아 목록으로(비밀번호는 옮기지 않음)',
        '넣을 폴더 이름 정하기, SecureCRT 폴더 구조·경유(점프) 서버 연결도 그대로',
        '이름이 prod·stg·dev 로 시작하면 운영·기능테스트·개발 환경으로 자동 표시(운영은 빨간 줄)',
        'Ctrl+K 빠른 연결: 이름 일부만 쳐서 접속, 목록에 없는 서버는 user@host 로 한 번만 연결',
        '앱 잠금: 연결은 그대로 둔 채 화면만 잠그고, 앱 잠금 비밀번호로 다시 열기',
      ],
      next: '여러 서버에 한 번에 명령 — 창 나누기·일괄 입력·명령 모음',
      tags: ['DariTerm', 'SSH 클라이언트', '터미널', 'Windows 터미널', '서버 목록 가져오기', 'ssh config', '빠른 연결', '서버 관리', '리눅스 서버'],
    },
    en: {
      short: 'Move over in 5 minutes',
      title: 'DariTerm tutorial 1 · Move over in 5 minutes (import servers from PuTTY, SecureCRT and SSH config)',
      intro: 'Bring the server list from your old terminal into DariTerm, organize it and connect right away.',
      points: [
        'Import: PuTTY saved sessions, SecureCRT session folders and ~/.ssh/config found in one step (passwords are not copied)',
        'Pick a folder name; SecureCRT folders and jump-host routes come along',
        'Names starting with prod, stg or dev are tagged as production, staging or development (production in red)',
        'Ctrl+K quick connect: type part of a name; type user@host to connect once without saving',
        'App lock: lock the screen while connections stay open, unlock with the app password',
      ],
      next: 'one command, many servers — split panes, broadcast and snippets.',
      tags: ['DariTerm', 'SSH client', 'terminal', 'Windows terminal', 'import servers', 'ssh config', 'quick connect', 'server management', 'Linux server'],
    },
  },

  steps: [
    {
      chapter: { ko: '소개', en: 'Intro' },
      card: {
        kicker: { ko: 'DariTerm 사용법 · 1', en: 'DariTerm tutorial · 1' },
        title: { ko: '5분 만에 옮겨 오기', en: 'Move over in 5 minutes' },
        sub: { ko: '쓰던 터미널의 서버 목록을 가져와 바로 접속하기', en: 'Import the servers from your old terminal and connect right away' },
        foot: { ko: 'Windows 10/11 · 화면은 예시 데이터', en: 'Windows 10/11 · sample data on screen' },
      },
      speak: { ko: '다른 터미널 프로그램을 쓰다가 다리텀으로 옮겨 오는 방법입니다. 서버 목록을 가져오고, 정리하고, 바로 접속하는 데까지 오 분이면 충분합니다.', en: 'Here is how to move to DariTerm from another terminal. Importing your servers, organizing them and connecting takes about five minutes.' },
      after: 300,
      min: 11000, // 유튜브 챕터는 10초 이상
    },
    {
      chapter: { ko: '서버 목록 가져오기', en: 'Import your servers' },
      sub: { ko: '처음에는 목록이 비어 있습니다 — 왼쪽 위 [가져오기]', en: 'The list starts empty — click Import at the top left' },
      speak: { ko: '처음 실행하면 서버 목록이 비어 있습니다. 왼쪽 위의 가져오기를 누르세요.', en: 'On first launch the server list is empty. Click Import at the top left.' },
      run: async (st) => {
        await st.highlight('.sidebar .btn', st.L['sb.import']);
        await st.moveToEl('.sidebar .btn', st.L['sb.import']);
        await sleep(1600);
        await st.highlight(null);
        await st.click('.sidebar .btn', st.L['sb.import']);
        await sleep(800);
      },
    },
    {
      sub: { ko: 'PuTTY 저장 세션 · SecureCRT 세션 · ~/.ssh/config 를 한 번에 찾아 줍니다', en: 'PuTTY sessions, SecureCRT sessions and ~/.ssh/config are found automatically' },
      speak: { ko: '이 피시에 있는 퍼티 저장 세션, 시큐어 씨알티 세션, 에스에스에이치 설정 파일을 한 번에 찾아 목록으로 보여 줍니다. 출처 칸에서 어디서 온 서버인지 볼 수 있습니다.', en: 'DariTerm finds the PuTTY sessions, SecureCRT sessions and SSH config file on this PC and lists them. The source column shows where each server came from.' },
      run: async (st) => {
        await st.highlight('[role="dialog"] table');
        await sleep(1800);
        await st.highlight(null);
        // 표가 창보다 길다 — 커서를 표 위에 두고 굴려 나머지 줄을 보인다.
        await st.moveToEl('[role="dialog"] td', 'prod-web02');
        await st.h(() => {
          let el = document.querySelector('[role="dialog"] table');
          while (el && !(el.scrollHeight > el.clientHeight + 4 && /auto|scroll/.test(getComputedStyle(el).overflowY))) el = el.parentElement;
          el?.scrollTo({ top: el.scrollHeight, behavior: 'smooth' });
        });
        await sleep(1400);
        await st.moveToEl('[role="dialog"] td', 'SecureCRT');
        await sleep(1500);
      },
    },
    {
      sub: { ko: '가져올 서버를 고르고, 넣을 폴더 이름을 정합니다 — 비밀번호는 옮기지 않습니다', en: 'Pick the servers and a folder name — passwords are not copied' },
      speak: { ko: '가져올 서버만 고르고 넣을 폴더 이름을 정합니다. 비밀번호는 옮기지 않으니, 처음 연결할 때 한 번만 입력하면 저장됩니다.', en: 'Choose the servers and a folder for them. Passwords are not copied; enter each one once when you first connect and it is saved.' },
      run: async (st) => {
        await st.click('[role="dialog"] input.input');
        await st.keys('Control+a', 600);
        await st.type(st.lang === 'ko' ? '이전 서버' : 'Imported', 110);
        await sleep(900);
        await st.click('[role="dialog"] .btn.primary');
        await sleep(1200);
      },
    },
    {
      sub: { ko: '이름이 prod·stg·dev 로 시작하면 운영·기능테스트·개발로 자동 표시 — 운영은 빨간 줄', en: 'Names starting with prod, stg or dev are tagged automatically — production in red' },
      speak: { ko: '이름이 프로드로 시작하면 운영, 에스티지는 기능 테스트, 데브는 개발 서버로 저절로 표시됩니다. 운영 서버에는 빨간 줄이 붙어 실수를 줄여 줍니다.', en: 'Servers whose names start with prod, stg or dev are tagged as production, staging or development. Production servers get a red bar, so they are hard to mistake.' },
      run: async (st) => {
        await st.highlight('.sidebar');
        await st.moveToEl('.side-row', 'prod-web01');
        await sleep(1400);
        await st.moveToEl('.side-row', 'stg-app01');
        await sleep(1200);
        await st.moveToEl('.side-row', 'dev-build');
        await sleep(800);
        await st.highlight(null);
      },
    },
    {
      sub: { ko: 'SecureCRT 폴더 구조와 경유(점프) 서버 설정도 그대로', en: 'SecureCRT folders and jump-host settings come along too' },
      speak: { ko: '시큐어 씨알티의 폴더 구조도 그대로 만들어지고, 경유 서버를 거쳐 들어가던 서버는 그 연결까지 이어 둡니다.', en: 'SecureCRT folders are recreated, and servers reached through a jump host keep that route.' },
      run: async (st) => {
        await st.highlight('.side-row.folder', 'lab');
        await st.moveToEl('.side-row', 'gw_tunnel');
        await sleep(1800);
        await st.highlight(null);
        await st.moveToEl('.side-row', 'prod-db01');
        await sleep(1200);
      },
    },
    {
      chapter: { ko: '빠른 연결', en: 'Quick connect' },
      sub: { ko: 'Ctrl+K — 이름 일부만 치고 Enter', en: 'Ctrl+K — type part of a name, then Enter' },
      speak: { ko: '접속은 컨트롤 케이로 합니다. 이름 일부만 치고 엔터를 누르면, 목록을 뒤질 필요 없이 바로 연결됩니다.', en: 'Connect with Control K. Type part of a name and press Enter, without hunting through the list.' },
      run: async (st) => quick(st, 'web01'),
    },
    {
      sub: { ko: '목록에 없는 서버는 user@host — 저장하지 않고 한 번만 연결', en: 'Not in the list? Type user@host to connect once without saving' },
      speak: { ko: '목록에 없는 서버는 유저 골뱅이 호스트 형식으로 치면, 저장하지 않고 한 번만 연결할 수 있습니다.', en: 'For a server that is not in the list, type user at host to connect once without saving it.' },
      run: async (st) => quick(st, 'ubuntu@10.1.1.30'),
    },
    {
      chapter: { ko: '앱 잠금', en: 'App lock' },
      sub: { ko: '자리를 비울 때는 아래쪽 자물쇠 — 연결은 그대로 둔 채 화면만 잠급니다', en: 'Away from your desk? Click the lock — connections stay open' },
      speak: { ko: '자리를 비울 때는 아래쪽 자물쇠를 누르세요. 연결은 그대로 둔 채 화면만 잠급니다.', en: 'When you step away, click the lock at the bottom. The screen locks while your connections stay open.' },
      run: async (st) => {
        await st.click('.link-btn', st.L['shell.unlocked']);
        await sleep(1500);
      },
    },
    {
      sub: { ko: '앱 잠금 비밀번호로 다시 엽니다 — 저장된 계정은 잠긴 동안 쓸 수 없습니다', en: 'Unlock with the app password — saved accounts stay sealed while locked' },
      speak: { ko: '다시 쓸 때는 앱 잠금 비밀번호를 입력합니다. 저장된 서버 계정은 잠긴 동안 꺼내 쓸 수 없습니다.', en: 'Enter your app password to come back. Saved server accounts cannot be used while the app is locked.' },
      run: async (st) => {
        await sleep(600);
        await st.type('Demo-password-9', 80);
        await sleep(400);
        await st.keys('Enter');
        await sleep(1500);
      },
    },
    {
      chapter: { ko: '다음 회', en: 'Next' },
      card: {
        kicker: { ko: 'Microsoft Store', en: 'Microsoft Store' },
        title: { ko: '"DariTerm" 을 검색하세요', en: 'Search for "DariTerm"' },
        sub: { ko: '다음 회: 여러 서버에 한 번에 명령\n창 나누기 · 일괄 입력 · 명령 모음', en: 'Next: one command, many servers\nSplit panes · broadcast · snippets' },
        foot: { ko: 'Windows 10/11 · 개인 사용 무료', en: 'Windows 10/11 · free for personal use' },
      },
      speak: { ko: '다음 회에서는 여러 서버에 한 번에 명령을 보내는 법을 보여 드립니다.', en: 'Next time: sending one command to many servers at once.' },
      after: 1200,
      min: 11000,
      keep: true,
    },
  ],
};

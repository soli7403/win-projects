// 5회 · 반복 입력 자동화 (Windows 판 D195). 계획서 §3: 로그인 스크립트(sudo 비밀번호 자동 답) → 출력 트리거(알림·소리) → 매크로 실행·녹화.
// 로그인 스크립트는 실제 앱에서 백엔드가 실행한다 — 가짜 백엔드에는 없어서 서버가 보낸 것처럼 demo.sessionData 로 흉내 낸다.
// 출력 트리거·매크로는 화면 쪽 코드라 가짜 출력에 그대로 반응한다.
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
/** 지금 보이는 창의 세션에 서버 출력처럼 글자를 흘려 넣는다. */
const feed = (st, text) =>
  st.h(async (h, t) => {
    const ws = (await import('/src/state/workspace.ts')).useWorkspace.getState();
    const tab = ws.tabs.find((x) => x.id === ws.activeTabId) ?? ws.tabs[0];
    const { findPane } = await import('/src/lib/layout.ts');
    const sid = findPane(tab.root, tab.focusedPane)?.sessionId;
    await h.invoke('demo.sessionData', [sid, t]);
  }, text);

export default {
  id: 'ep5',
  title: { ko: 'DariTerm 사용법 5 · 반복 입력 자동화', en: 'DariTerm tutorial 5 · Automating repeated input' },

  async setup(st) {
    await seed(st);
    await st.page.locator('iframe').focus();
    await st.ov('place', 760, 470);
  },

  thumb: {
    step: 2,
    offset: 4,
    kicker: 'DariTerm',
    title: { ko: '매번 치던 입력,<br><em>알아서</em>', en: 'Stop typing<br><em>the same thing</em>' },
    sub: { ko: '로그인 스크립트 · 출력 트리거 · 매크로', en: 'Login scripts · output triggers · macros' },
    badge: { ko: 'Windows 10/11 · 사용법 5', en: 'Windows 10/11 · Tutorial 5' },
  },

  yt: {
    ko: {
      short: '반복 입력 자동화',
      title: 'DariTerm 사용법 5 · 반복 입력 자동화 (로그인 스크립트·sudo 비밀번호·출력 트리거·매크로 녹화)',
      intro: '서버에 들어갈 때마다 치던 sudo 와 비밀번호, 로그를 지켜보다 놓치는 오류, 매번 같은 순서로 치는 명령 — 자동으로 처리하는 방법을 보여 드립니다.',
      points: [
        '로그인 스크립트: 서버 수정 > 자동화 — "기다릴 글자"가 나오면 "보낼 글자"를 입력(sudo -i, 비밀번호 물음 등)',
        'sudo·su 비밀번호는 [보관함 값]으로 — 서버 목록 파일에 평문으로 남지 않음',
        '출력 트리거: 출력에 정한 글자(예: OutOfMemoryError)가 나오면 알림·소리·자동 응답(서버별 또는 모든 연결)',
        '매크로: 출력을 기다렸다가 다음 입력을 보내는 여러 단계 명령',
        '매크로 녹화: 지금 창에 치는 입력을 그대로 매크로로',
      ],
      next: '접속 경로 — 경유 서버, 포트 포워딩 정보·전송량, SSH 키',
      tags: ['DariTerm', 'SSH 클라이언트', '자동화', '로그인 스크립트', '매크로', '출력 트리거', '터미널', 'Windows 터미널', '리눅스 서버'],
    },
    en: {
      short: 'Automating repeated input',
      title: 'DariTerm tutorial 5 · Automating repeated input (login scripts, sudo password, output triggers, macro recording)',
      intro: 'The sudo and password you type on every login, the error you miss while watching a log, the commands you always type in the same order — here is how DariTerm handles them for you.',
      points: [
        'Login script: Edit server > Automation — when the "wait for" text appears, the "send" text is typed (sudo -i, password prompts…)',
        'sudo/su passwords come from a [Vault value], never stored in plain text in the server list',
        'Output triggers: when a word such as OutOfMemoryError appears, notify, play a sound or auto-reply (per server or for all connections)',
        'Macros: multi-step input that waits for output before sending the next step',
        'Macro recording: what you type in the current pane becomes a macro',
      ],
      next: 'connection paths — jump hosts, port forwarding status and traffic, SSH keys.',
      tags: ['DariTerm', 'SSH client', 'automation', 'login script', 'macro', 'output trigger', 'terminal', 'Windows terminal', 'Linux server'],
    },
  },

  steps: [
    {
      chapter: { ko: '소개', en: 'Intro' },
      card: {
        kicker: { ko: 'DariTerm 사용법 · 5', en: 'DariTerm tutorial · 5' },
        title: { ko: '반복 입력 자동화', en: 'Automating repeated input' },
        sub: { ko: '로그인 스크립트 · 출력 트리거 · 매크로', en: 'Login scripts · output triggers · macros' },
        foot: { ko: 'Windows 10/11 · 화면은 예시 데이터', en: 'Windows 10/11 · sample data on screen' },
      },
      speak: { ko: '서버에 들어갈 때마다 치는 명령, 로그를 지켜보다 놓치는 오류, 늘 같은 순서로 치는 명령들. 이런 반복을 다리텀에 맡기는 방법을 보여 드립니다.', en: 'Commands you type on every login, errors you miss while watching logs, steps you always repeat in the same order. Here is how to hand that work to DariTerm.' },
      after: 300,
      min: 11000,
    },
    {
      chapter: { ko: '로그인 스크립트', en: 'Login script' },
      sub: { ko: '서버 수정 > 자동화 — 로그인 스크립트: "기다릴 글자"가 나오면 "보낼 글자"를 입력', en: 'Edit server > Automation — login script: when "wait for" appears, "send" is typed' },
      speak: { ko: '서버 수정 창의 자동화 탭에서 로그인 스크립트를 만듭니다. 접속 직후 기다릴 글자가 화면에 나오면 보낼 글자를 입력합니다. 여기서는 프롬프트가 나오면 수도 대시 아이를 보냅니다.', en: 'Create a login script in the Automation tab of the server editor. Right after connecting, when the "wait for" text shows up, the "send" text is typed. Here, sudo dash i is sent at the prompt.' },
      run: async (st) => {
        await st.click('.side-row', 'web-prod-01', { button: 'right' });
        await sleep(700);
        await st.click('.ctx-item', st.L['common.edit']);
        await sleep(1100);
        await st.click('[role="dialog"] [role="tab"]', st.L['host.tabAuto']);
        await sleep(1200);
        await st.highlight('.fwd-table');
        await sleep(2500);
      },
    },
    {
      sub: { ko: 'sudo 비밀번호는 [보관함 값]으로 — 파일에 평문으로 남지 않습니다', en: 'The sudo password comes from a vault value — never stored in plain text' },
      speak: { ko: '비밀번호를 묻는 단계는 보관함 값을 고릅니다. 비밀번호가 서버 목록 파일에 평문으로 남지 않습니다.', en: 'For the password prompt, pick a vault value. The password never lands in the server list in plain text.' },
      run: async (st) => {
        await st.highlight('.fwd-table select', null, 1);
        await st.moveToEl('.fwd-table select', null, 1);
        await sleep(2800);
      },
    },
    {
      chapter: { ko: '출력 트리거', en: 'Output trigger' },
      sub: { ko: '이 서버의 출력 트리거 — OutOfMemoryError 가 나오면 알림·소리 (모든 연결용은 설정 > 출력 규칙)', en: 'Output trigger for this server — notify and beep on OutOfMemoryError (Settings > Output rules for all connections)' },
      speak: { ko: '같은 탭 아래에는 출력 트리거가 있습니다. 출력에 정한 글자가 나오면 알림을 띄우고 소리를 냅니다. 모든 연결에 쓸 규칙은 설정의 출력 규칙에 넣습니다.', en: 'Below it are output triggers. When the text you set appears in the output, DariTerm shows a notification and plays a sound. Rules for every connection go in Settings, Output rules.' },
      run: async (st) => {
        await st.highlight('.trig-row');
        await st.moveToEl('.trig-row');
        await sleep(2800);
        await st.highlight(null);
        await st.click('[role="dialog"] .btn', st.L['common.cancel']);
        await sleep(700);
      },
    },
    {
      chapter: { ko: '접속하면 자동으로', en: 'On connect' },
      sub: { ko: '접속하면 sudo -i 와 비밀번호를 알아서 입력합니다', en: 'On connect, sudo -i and the password are typed for you' },
      speak: { ko: '이제 접속하면 스크립트가 알아서 수도를 실행하고, 비밀번호를 물으면 보관함의 비밀번호로 답합니다.', en: 'Now when you connect, the script runs sudo and answers the password prompt from the vault.' },
      run: async (st) => {
        await quick(st, 'web-prod-01');
        await sleep(600);
        await feed(st, 'sudo -i\r\n');
        await sleep(700);
        await feed(st, '[sudo] password for deploy: ');
        await sleep(1300);
        await feed(st, '\r\nroot@web-prod-01:~# ');
        await sleep(1500);
      },
    },
    {
      sub: { ko: '출력에 OutOfMemoryError — 바로 알림 (앱이 뒤에 있으면 Windows 알림도)', en: 'OutOfMemoryError in the output — instant notification (a Windows notification too if the app is in the background)' },
      speak: { ko: '로그를 보고 있다가 아웃 오브 메모리 에러가 나오면 바로 알림이 뜹니다. 다리텀이 뒤에 있어도 윈도우 알림으로 알려 줍니다.', en: 'While a log scrolls, an OutOfMemoryError triggers a notification right away, and a Windows notification if DariTerm is in the background.' },
      run: async (st) => {
        await feed(st, 'tail -f /var/log/app/app.log\r\n');
        const lines = [
          '2026-12-05 14:02:11 INFO  order-service order 1088 created, total=42.00 USD',
          '2026-12-05 14:02:12 INFO  order-service order 1089 created, total=18.00 USD',
          '2026-12-05 14:02:14 WARN  order-service heap usage 92%',
          '2026-12-05 14:02:15 ERROR order-service java.lang.OutOfMemoryError: Java heap space',
          '2026-12-05 14:02:15 ERROR order-service   at com.example.order.Cache.put(Cache.java:88)',
        ];
        for (const l of lines) {
          await feed(st, l + '\r\n');
          await sleep(550);
        }
        await sleep(3200);
      },
    },
    {
      chapter: { ko: '매크로', en: 'Macros' },
      sub: { ko: '매크로 — 출력을 기다렸다가 다음 입력 (cd → git pull → "Already up to date" 가 나오면 상태 확인)', en: 'Macros — wait for output, then send the next step (cd → git pull → status once "Already up to date" appears)' },
      speak: { ko: '매크로는 여러 단계를 차례로 보냅니다. 단계마다 출력에 기다릴 글자가 나온 뒤에 다음 입력을 보내므로, 앞 명령이 끝나기 전에 엉키지 않습니다.', en: 'A macro sends several steps in order. Each step waits for its text in the output before sending the next, so nothing runs ahead of the previous command.' },
      run: async (st) => {
        await quick(st, 'web-prod-02');
        await st.click(`.icon-btn[aria-label="${st.L['shell.snippets']}"]`);
        await sleep(800);
        await st.click(`input[placeholder="${st.L['snip.search']}"]`);
        await st.type(st.lang === 'ko' ? '배포' : 'deploy', 110);
        await sleep(900);
        await st.highlight('.snip-item', st.lang === 'ko' ? '배포 확인' : 'Check deployment');
        await sleep(1500);
        await st.highlight(null);
        await st.click('.snip-item', st.lang === 'ko' ? '배포 확인' : 'Check deployment');
        await sleep(5500);
      },
    },
    {
      chapter: { ko: '매크로 녹화', en: 'Recording a macro' },
      sub: { ko: '녹화 단추 — 지금 창에 치는 입력을 그대로 매크로로 (비밀번호는 치지 마세요)', en: 'Record — what you type in the current pane becomes a macro (don\'t type passwords)' },
      speak: { ko: '매크로를 직접 만들기 번거로우면 녹화합니다. 녹화 단추를 누르고 평소처럼 명령을 친 뒤 멈추면, 친 입력이 단계별로 매크로가 됩니다.', en: 'Too much work to build by hand? Record it. Press record, type your commands as usual, and stop. Each line becomes a step.' },
      run: async (st) => {
        await st.click(`.icon-btn[aria-label="${st.L['macro.record']}"]`);
        await sleep(900);
        await st.click('.pane', 'web-prod-02');
        await sleep(300);
        await st.typeLine('uptime', 80);
        await sleep(900);
        await st.typeLine('free -h', 80);
        await sleep(1100);
        await st.click('.badge-rec');
        await sleep(1300);
      },
    },
    {
      sub: { ko: '이름을 붙여 저장하면 명령 모음에서 한 번에 실행', en: 'Name it, save it, and run it from the snippets in one click' },
      speak: { ko: '이름을 붙여 저장하면 명령 모음에 들어가, 다음부터는 한 번 눌러 실행합니다.', en: 'Give it a name and save it. It joins your snippets, ready to run in one click.' },
      run: async (st) => {
        await st.click('[role="dialog"] input.input');
        await st.type(st.lang === 'ko' ? '서버 상태 보기' : 'Server health', 110);
        await sleep(800);
        await st.click('[role="dialog"] .btn.primary');
        await sleep(1500);
      },
    },
    {
      chapter: { ko: '다음 회', en: 'Next' },
      card: {
        kicker: { ko: 'Microsoft Store', en: 'Microsoft Store' },
        title: { ko: '"DariTerm" 을 검색하세요', en: 'Search for "DariTerm"' },
        sub: { ko: '다음 회: 접속 경로\n경유 서버 · 포트 포워딩 · SSH 키', en: 'Next: connection paths\njump hosts · port forwarding · SSH keys' },
        foot: { ko: 'Windows 10/11 · 개인 사용 무료', en: 'Windows 10/11 · free for personal use' },
      },
      speak: { ko: '다음 회에서는 경유 서버와 포트 포워딩, 에스에스에이치 키로 접속 경로를 다루는 법을 보여 드립니다.', en: 'Next time: jump hosts, port forwarding and SSH keys.' },
      after: 1200,
      min: 11000,
      keep: true,
    },
  ],
};

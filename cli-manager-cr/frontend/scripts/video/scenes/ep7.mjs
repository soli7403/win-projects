// 7회 · 안전하게 쓰기: 잠금·복구 코드·백업·동기화 (Windows 판 D195). 계획서 §3: 앱 잠금·복구 코드 → 설정 전체 백업·복원 → 여러 PC 동기화.
// 백업 내보내기는 가짜 백엔드가 예시 경로로 저장한 것처럼 답한다. 동기화 저장소 주소는 example.com(실제 아님).
import { sleep } from '../stage.mjs';
import { seed } from '../demo.mjs';

const DLG = '[role="dialog"]';
const nav = (st, label) => st.click(`${DLG} .set-nav-item`, label);

export default {
  id: 'ep7',
  title: { ko: 'DariTerm 사용법 7 · 안전하게 쓰기: 잠금·백업·동기화', en: 'DariTerm tutorial 7 · Staying safe: lock, backup, sync' },

  async setup(st) {
    await seed(st);
    await st.page.locator('iframe').focus();
    await st.ov('place', 760, 470);
  },

  thumb: {
    step: 6,
    offset: 2,
    kicker: 'DariTerm',
    title: { ko: '비밀번호는<br><em>암호화해서</em>', en: 'Your secrets,<br><em>encrypted</em>' },
    sub: { ko: '앱 잠금 · 복구 코드 · 백업 · 여러 PC 동기화', en: 'App lock · recovery code · backup · sync' },
    badge: { ko: 'Windows 10/11 · 사용법 7', en: 'Windows 10/11 · Tutorial 7' },
  },

  yt: {
    ko: {
      short: '안전하게 쓰기: 잠금·백업·동기화',
      title: 'DariTerm 사용법 7 · 안전하게 쓰기 — 앱 잠금·복구 코드·자동 잠금·백업·복원·여러 PC 동기화',
      intro: '서버 비밀번호와 SSH 키를 안전하게 지키고, PC 를 바꿔도 그대로 쓰는 방법 — 앱 잠금과 복구 코드, 자동 잠금, 백업·복원, git 동기화를 보여 드립니다.',
      points: [
        '상태 표시줄의 자물쇠: 연결은 그대로 둔 채 화면만 잠금',
        '비밀번호를 잊으면 처음 받은 24자리 복구 코드로 다시 정하기(저장된 계정 유지)',
        '설정 > 보안: 입력이 없거나 Windows 잠금·절전이면 자동 잠금, Windows 로그인으로 열기',
        '설정 > 백업: 서버 목록·설정·명령 모음 + 암호화된 계정을 파일 하나로, 다른 PC 에서 가져오기',
        '설정 > git 동기화: 비공개 저장소에 앱 잠금 비밀번호로 암호화한 파일 하나만 올려 여러 PC 를 맞춤',
      ],
      next: '',
      tags: ['DariTerm', 'SSH 클라이언트', '보안', '앱 잠금', '백업', '동기화', '비밀번호 관리', '터미널', 'Windows 터미널'],
    },
    en: {
      short: 'Staying safe: lock, backup, sync',
      title: 'DariTerm tutorial 7 · Staying safe — app lock, recovery code, auto-lock, backup and restore, sync across PCs',
      intro: 'Keep your server passwords and SSH keys safe and take them with you to a new PC: app lock and recovery code, auto-lock, backup and restore, and git sync.',
      points: [
        'The lock in the status bar hides the screen while connections stay open',
        'Forgot the password? Reset it with the 24-character recovery code you got at setup (saved accounts are kept)',
        'Settings > Security: auto-lock when idle or when Windows locks or sleeps; unlock with your Windows sign-in',
        'Settings > Backup: server list, settings, snippets and encrypted accounts in one file; import it on another PC',
        'Settings > git sync: a private repository holds a single file encrypted with your app password, keeping several PCs in step',
      ],
      next: '',
      tags: ['DariTerm', 'SSH client', 'security', 'app lock', 'backup', 'sync', 'password manager', 'terminal', 'Windows terminal'],
    },
  },

  steps: [
    {
      chapter: { ko: '소개', en: 'Intro' },
      card: {
        kicker: { ko: 'DariTerm 사용법 · 7', en: 'DariTerm tutorial · 7' },
        title: { ko: '안전하게 쓰기', en: 'Staying safe' },
        sub: { ko: '앱 잠금 · 복구 코드 · 백업 · 여러 PC 동기화', en: 'App lock · recovery code · backup · sync across PCs' },
        foot: { ko: 'Windows 10/11 · 화면은 예시 데이터', en: 'Windows 10/11 · sample data on screen' },
      },
      speak: { ko: '터미널에는 서버 비밀번호와 키가 모입니다. 이것을 안전하게 지키고, 피시를 바꿔도 그대로 쓰는 방법을 보여 드립니다.', en: 'Your terminal holds server passwords and keys. Here is how DariTerm keeps them safe, and how to take them to a new PC.' },
      after: 300,
      min: 11000,
    },
    {
      chapter: { ko: '앱 잠금·복구 코드', en: 'App lock and recovery code' },
      sub: { ko: '상태 표시줄의 자물쇠 — 연결은 그대로 둔 채 화면만 잠급니다', en: 'The lock in the status bar — the screen locks, connections stay open' },
      speak: { ko: '비밀번호와 키는 앱 잠금 비밀번호로 암호화해 보관합니다. 자리를 비울 때는 아래쪽 자물쇠를 눌러 화면을 잠급니다.', en: 'Passwords and keys are stored encrypted with your app password. When you step away, click the lock at the bottom to lock the screen.' },
      run: async (st) => {
        await st.click('.link-btn', st.L['shell.unlocked']);
        await sleep(1800);
      },
    },
    {
      sub: { ko: '비밀번호를 잊으면 — 처음 받은 24자리 복구 코드로 다시 정하기 (저장된 계정은 그대로)', en: 'Forgot it? Reset with the 24-character recovery code from setup (saved accounts are kept)' },
      speak: { ko: '비밀번호를 잊었다면 처음 비밀번호를 만들 때 받은 스물네 자리 복구 코드로 다시 정합니다. 저장된 계정은 그대로 남습니다. 복구 코드는 꼭 따로 보관해 두세요.', en: 'If you forget the password, reset it with the 24-character recovery code you received at setup. Saved accounts are kept. Keep that code somewhere safe.' },
      run: async (st) => {
        await st.click('button', st.L['lock.forgot']);
        await sleep(1200);
        await st.highlight('input.input.mono');
        await sleep(2600);
        await st.highlight(null);
        await st.click('.btn.link', st.L['common.back']);
        await sleep(900);
      },
    },
    {
      sub: { ko: '앱 잠금 비밀번호로 다시 엽니다', en: 'Unlock again with the app password' },
      speak: { ko: '평소에는 앱 잠금 비밀번호로 다시 엽니다.', en: 'Normally you simply unlock with your app password.' },
      run: async (st) => {
        await st.click('input[type="password"]');
        await st.type('Demo-password-9', 80);
        await sleep(400);
        await st.keys('Enter');
        await sleep(1600);
      },
    },
    {
      chapter: { ko: '자동 잠금', en: 'Auto-lock' },
      sub: { ko: '설정 > 보안 — 입력이 없거나 Windows 잠금·절전이면 자동 잠금 · Windows 로그인으로 열기', en: 'Settings > Security — auto-lock when idle or when Windows locks or sleeps · unlock with Windows sign-in' },
      speak: { ko: '설정의 보안에서 자동 잠금 시간을 정합니다. 입력이 없거나 윈도우를 잠그거나 절전하면 다리텀도 잠깁니다. 윈도우 로그인으로 여는 방법도 고를 수 있습니다.', en: 'In Settings, Security, set the auto-lock time. DariTerm also locks when Windows locks or sleeps. You can choose to unlock with your Windows sign-in instead.' },
      run: async (st) => {
        await st.click(`.icon-btn[aria-label="${st.L['settings.title']}"]`);
        await sleep(1100);
        await nav(st, st.L['settings.sec.security']);
        await sleep(1000);
        await st.highlight(`${DLG} input.input`, null, 0);
        await sleep(2000);
        await st.highlight(`${DLG} .switch`, null, 0);
        await st.moveToEl(`${DLG} .switch`, null, 0);
        await sleep(2000);
        await st.highlight(null);
      },
    },
    {
      chapter: { ko: '백업·복원', en: 'Backup and restore' },
      sub: { ko: '설정 > 백업 — 서버 목록·설정·명령 모음 + 암호화된 계정을 파일 하나로', en: 'Settings > Backup — server list, settings, snippets and encrypted accounts in one file' },
      speak: { ko: '백업에서 내보내기를 누르면 서버 목록과 설정, 명령 모음, 암호화된 계정 정보가 파일 하나에 담깁니다.', en: 'Export a backup and your server list, settings, snippets and encrypted accounts go into a single file.' },
      run: async (st) => {
        await nav(st, st.L['settings.sec.backup']);
        await sleep(1000);
        await st.click(`${DLG} .btn.primary`, st.L['backup.export']);
        await sleep(2400);
      },
    },
    {
      sub: { ko: '새 PC 에서는 [백업 가져오기] — 같은 앱 잠금 비밀번호로 엽니다', en: 'On a new PC, Import backup — then unlock with the same app password' },
      speak: { ko: '새 피시에서는 백업 가져오기로 불러온 뒤, 같은 앱 잠금 비밀번호로 엽니다.', en: 'On a new PC, import the backup and unlock with the same app password.' },
      run: async (st) => {
        await st.highlight(`${DLG} .btn`, st.L['backup.import']);
        await st.moveToEl(`${DLG} .btn`, st.L['backup.import']);
        await sleep(2600);
        await st.highlight(null);
      },
    },
    {
      chapter: { ko: '여러 PC 동기화', en: 'Sync across PCs' },
      sub: { ko: '설정 > git 동기화 — 비공개 저장소에 암호화한 파일 하나만 올립니다 (평문 없음)', en: 'Settings > git sync — only one encrypted file goes to your private repository (no plain text)' },
      speak: { ko: '피시가 여러 대라면 깃 동기화를 씁니다. 비공개 저장소 주소를 넣으면, 앱 잠금 비밀번호로 암호화한 파일 하나만 올라가고 평문은 남지 않습니다.', en: 'Using several PCs? Turn on git sync. Enter a private repository and only one file, encrypted with your app password, is uploaded. No plain text leaves your PC.' },
      run: async (st) => {
        await nav(st, st.L['settings.sec.sync']);
        await sleep(1000);
        await st.click(`${DLG} input.input`, null, { nth: 0 });
        await st.type('git@git.example.com:me/dariterm-sync.git', 45);
        await sleep(800);
        await st.highlight(`${DLG} .switch`, null, 0);
        await sleep(1600);
        await st.highlight(null);
      },
    },
    {
      sub: { ko: '잠금을 풀 때·바꾼 뒤·10분마다 자동으로 — [지금 동기화]로 바로', en: 'Automatic on unlock, after changes and every 10 minutes — or Sync now' },
      speak: { ko: '잠금을 풀 때와 무언가를 바꾼 뒤, 그리고 십 분마다 자동으로 맞춥니다. 바로 맞추려면 지금 동기화를 누릅니다.', en: 'It syncs when you unlock, after changes and every ten minutes. Press Sync now to do it right away.' },
      run: async (st) => {
        await st.click(`${DLG} .btn`, st.L['sync.now']);
        await sleep(2400);
      },
    },
    {
      chapter: { ko: '마치며', en: 'Wrap-up' },
      card: {
        kicker: { ko: 'Microsoft Store', en: 'Microsoft Store' },
        title: { ko: '"DariTerm" 을 검색하세요', en: 'Search for "DariTerm"' },
        sub: { ko: '사용법 0~7회는 재생 목록 "DariTerm 사용법" 에서', en: 'All episodes 0–7 are in the "DariTerm tutorial" playlist' },
        foot: { ko: 'Windows 10/11 · 개인 사용 무료', en: 'Windows 10/11 · free for personal use' },
      },
      speak: { ko: '다리텀 사용법을 끝까지 봐 주셔서 고맙습니다. 마이크로소프트 스토어에서 다리텀을 찾아 보세요.', en: 'Thanks for watching the DariTerm tutorials. Find DariTerm in the Microsoft Store.' },
      after: 1200,
      min: 11000,
      keep: true,
    },
  ],
};

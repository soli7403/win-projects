// 3회 · 파일 옮기기 (Windows 판 D195). 계획서 §3: 파일 창 → PC↔서버 끌어 놓기 → 끊긴 전송 이어 보내기 → 서버↔서버 복사 → 취소.
// 촬영 손잡이: __dtFakeTransferMs(진행 막대 시간), __dtFakeDropAt(다음 복사가 그 비율에서 끊김) — fakeSftp.ts.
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
const ko = (st, a, b) => (st.lang === 'ko' ? a : b);
// 왼쪽 화면(서버) · 오른쪽 화면(이 PC)의 파일 창 줄.
const leftRow = '.tabgroup:nth-of-type(1) .sftp-row';
const rightRow = '.tabgroup:nth-of-type(2) .sftp-row';
const leftList = '.tabgroup:nth-of-type(1) .sftp-list';

export default {
  id: 'ep3',
  title: { ko: 'DariTerm 사용법 3 · 파일 옮기기', en: 'DariTerm tutorial 3 · Moving files' },

  async setup(st) {
    await seed(st);
    await st.page.locator('iframe').focus();
    await st.ov('place', 760, 470);
  },

  thumb: {
    step: 5,
    offset: 3,
    kicker: 'DariTerm',
    title: { ko: '끌어 놓으면<br><em>복사 끝</em>', en: 'Drag, drop,<br><em>done</em>' },
    sub: { ko: 'PC ↔ 서버 · 서버 ↔ 서버 · 이어 보내기', en: 'PC ↔ server · server ↔ server · resume' },
    badge: { ko: 'Windows 10/11 · 사용법 3', en: 'Windows 10/11 · Tutorial 3' },
  },

  yt: {
    ko: {
      short: '파일 옮기기',
      title: 'DariTerm 사용법 3 · 파일 옮기기 (PC ↔ 서버 끌어 놓기·끊긴 전송 이어 보내기·서버 ↔ 서버 복사)',
      intro: '별도 파일 전송 프로그램 없이 터미널 옆 파일 창에서 끌어 놓기로 파일을 옮기는 방법 — PC ↔ 서버, 끊긴 전송 이어 보내기, 서버 ↔ 서버 복사와 취소를 보여 드립니다.',
      points: [
        'Ctrl+Shift+S: 접속한 서버의 파일 창을 옆에 열기(다시 로그인하지 않음)',
        '로컬 터미널을 오른쪽 화면에 열고 파일 창을 켜면 이 PC 의 파일',
        '반대쪽 파일 창에 끌어 놓으면 복사, 진행은 창 아래 복사 목록에',
        '연결이 끊겨도 받은 만큼 남겨 두고, 같은 파일을 다시 놓으면 "이어서 전송" → 끝나면 checksum 확인',
        '다른 서버의 터미널 창에 끌어 놓으면 서버끼리 복사(이 PC 를 거쳐서), 목록의 [취소]로 멈춤',
      ],
      next: '장애 볼 때 — 서버 모니터링과 통합 로그',
      tags: ['DariTerm', 'SSH 클라이언트', 'SFTP', '파일 전송', '터미널', 'Windows 터미널', '이어 보내기', '서버 관리', '리눅스 서버'],
    },
    en: {
      short: 'Moving files',
      title: 'DariTerm tutorial 3 · Moving files (PC ↔ server drag and drop, resuming interrupted copies, server ↔ server)',
      intro: 'Move files by drag and drop in the file panel next to your terminal, with no separate transfer program: PC ↔ server, resuming an interrupted copy, server ↔ server copies and cancel.',
      points: [
        'Ctrl+Shift+S: open the connected server\'s file panel alongside (no second login)',
        'Open a local terminal on the right and turn on its file panel to see this PC',
        'Drag onto the other file panel to copy; progress shows in the copy list at the bottom',
        'A dropped connection keeps what arrived; drop the same file again and choose Resume, then the checksum is verified',
        'Drop on another server\'s terminal to copy between servers (via this PC); Cancel in the list stops it',
      ],
      next: 'when something breaks — server monitor and merged log.',
      tags: ['DariTerm', 'SSH client', 'SFTP', 'file transfer', 'terminal', 'Windows terminal', 'resume transfer', 'server management', 'Linux server'],
    },
  },

  steps: [
    {
      chapter: { ko: '소개', en: 'Intro' },
      card: {
        kicker: { ko: 'DariTerm 사용법 · 3', en: 'DariTerm tutorial · 3' },
        title: { ko: '파일 옮기기', en: 'Moving files' },
        sub: { ko: 'PC ↔ 서버 · 서버 ↔ 서버 · 끊긴 전송 이어 보내기', en: 'PC ↔ server · server ↔ server · resuming interrupted copies' },
        foot: { ko: 'Windows 10/11 · 화면은 예시 데이터', en: 'Windows 10/11 · sample data on screen' },
      },
      speak: { ko: '파일을 옮길 때 다른 프로그램을 열 필요가 없습니다. 터미널 옆 파일 창에서 끌어 놓기만 하면 됩니다.', en: 'No separate file transfer program is needed. Drag and drop in the file panel next to your terminal.' },
      after: 300,
      min: 11000,
    },
    {
      chapter: { ko: '파일 창', en: 'File panel' },
      sub: { ko: 'Ctrl+Shift+S — 지금 서버의 파일 창이 옆에 열립니다', en: 'Ctrl+Shift+S — the file panel of the current server opens alongside' },
      speak: { ko: '서버에 접속한 채로 컨트롤 시프트 에스를 누르면, 그 서버의 파일 창이 옆에 열립니다. 따로 로그인할 필요가 없습니다.', en: 'While connected, press Control Shift S to open that server\'s file panel. No second login is needed.' },
      run: async (st) => {
        await quick(st, 'web-prod-01');
        await st.keys('Control+Shift+S');
        await sleep(1400);
        await st.highlight('.sftp-row', 'logs');
        await sleep(900);
        await st.highlight(null);
      },
    },
    {
      sub: { ko: '폴더는 두 번 눌러 들어가고, 위쪽 화살표로 나옵니다', en: 'Double-click a folder to enter it, use the up arrow to go back' },
      speak: { ko: '폴더는 두 번 눌러 들어가고, 위쪽 화살표로 나옵니다.', en: 'Double-click a folder to open it, and use the up arrow to go back.' },
      run: async (st) => {
        const b = await st.moveToEl('.sftp-row', 'logs');
        await st.ov('ripple');
        await st.page.mouse.dblclick(b.x + b.width / 2, b.y + b.height / 2);
        await sleep(1600);
        await st.click(`.icon-btn[aria-label="${st.L['sftp.parent']}"]`);
        await sleep(900);
      },
    },
    {
      chapter: { ko: 'PC ↔ 서버', en: 'PC ↔ server' },
      sub: { ko: '로컬 터미널을 오른쪽 화면에 열고 파일 창을 켜면 이 PC 의 파일', en: 'Open a local terminal on the right and turn on its file panel to see this PC' },
      speak: { ko: '이 피시의 파일은 로컬 터미널의 파일 창에서 봅니다. 서버 목록에서 로컬 터미널을 오른쪽 화면에 열고 파일 창을 켭니다.', en: 'Files on this PC live in the local terminal\'s file panel. Open the local terminal on the right side and turn on its file panel.' },
      run: async (st) => {
        await st.click('.side-row', 'PowerShell', { button: 'right' });
        await sleep(700);
        await st.click('.ctx-item', st.L['sb.openRight']);
        await sleep(1300);
        await st.click('.tabgroup:nth-of-type(2) .tab-sftp');
        await sleep(900);
        // 자리를 넓히려고 서버 목록을 접는다.
        await st.click(`.icon-btn[aria-label="${st.L['shell.servers']}"]`);
        await sleep(900);
      },
    },
    {
      sub: { ko: '끌어 놓으면 복사 — 창 아래 복사 목록에 진행이 보입니다', en: 'Drag to copy — progress shows in the copy list at the bottom' },
      speak: { ko: '파일을 반대쪽 파일 창에 끌어 놓으면 복사됩니다. 진행 상황은 창 아래 복사 목록에 나옵니다.', en: 'Drag a file onto the other file panel to copy it. Progress shows in the copy list at the bottom.' },
      run: async (st) => {
        const b = await st.moveToEl(rightRow, 'Downloads');
        await st.ov('ripple');
        await st.page.mouse.dblclick(b.x + b.width / 2, b.y + b.height / 2);
        await sleep(1200);
        await st.h(() => { window.__dtFakeTransferMs = 3000; });
        await st.drag(rightRow, 'hotfix.patch', leftList, null);
        await sleep(3800);
      },
    },
    {
      chapter: { ko: '끊긴 전송 이어 보내기', en: 'Resume an interrupted copy' },
      sub: { ko: '큰 파일을 보내다 연결이 끊기면 받은 만큼 남겨 둡니다', en: 'If the connection drops mid-copy, what arrived is kept' },
      speak: { ko: '큰 파일을 보내다 연결이 끊기면, 받은 만큼을 임시 파일로 남겨 둡니다.', en: 'When the connection drops while sending a large file, the part that arrived is kept as a temporary file.' },
      run: async (st) => {
        await st.h(() => { window.__dtFakeTransferMs = 6000; window.__dtFakeDropAt = 0.55; });
        await st.drag(rightRow, 'app-1.8.2.tar.gz', leftList, null);
        await sleep(4200);
      },
    },
    {
      sub: { ko: '같은 파일을 다시 놓으면 "이어서 전송" — 끊긴 곳부터, 끝나면 checksum 으로 확인', en: 'Drop it again and choose Resume — it continues, then checks the checksum' },
      speak: { ko: '같은 파일을 같은 곳에 다시 놓으면 이어서 보낼지 묻습니다. 이어서 전송을 고르면 끊긴 곳부터 보내고, 끝나면 체크섬으로 원본과 같은지 확인합니다.', en: 'Drop the same file in the same place and DariTerm asks whether to resume. Resume continues from where it stopped and verifies the checksum at the end.' },
      run: async (st) => {
        await st.h(() => { window.__dtFakeTransferMs = 4000; });
        await st.drag(rightRow, 'app-1.8.2.tar.gz', leftList, null);
        await sleep(1800);
        await st.click('[role="dialog"] .btn.primary');
        await sleep(5000);
      },
    },
    {
      chapter: { ko: '서버 → 서버', en: 'Server → server' },
      sub: { ko: '다른 서버 창에 끌어 놓으면 서버끼리 복사 (이 PC 를 거쳐 받기 → 올리기)', en: 'Drop on another server\'s pane to copy between servers (via this PC)' },
      speak: { ko: '서버끼리 옮길 때는 파일을 다른 서버의 터미널 창에 끌어 놓습니다. 이 피시를 거쳐 받은 뒤 올리고, 임시 사본은 지웁니다.', en: 'To copy between servers, drop the file on the other server\'s terminal. It goes through this PC and the temporary copy is removed.' },
      run: async (st) => {
        await st.click('.tabgroup:nth-of-type(1) .pane', 'web-prod-01');
        await quick(st, 'web-prod-02', 'Control+Enter');
        // 파일 창은 포커스된 칸을 따른다 — 보내는 쪽(web-prod-01)을 다시 누른다.
        await st.click('.tabgroup:nth-of-type(1) .pane', 'web-prod-01');
        await sleep(900);
        await st.h(() => { window.__dtFakeTransferMs = 15000; });
        await st.drag(leftRow, 'backup-2026-12-04', '.pane', 'web-prod-02');
        await sleep(3500);
      },
    },
    {
      sub: { ko: '오래 걸리면 목록의 [취소] — 대상 서버의 파일은 그대로 둡니다', en: 'Taking too long? Cancel in the list — the destination file is left untouched' },
      speak: { ko: '오래 걸리면 목록에서 취소를 누릅니다. 대상 서버에 있던 파일은 건드리지 않습니다.', en: 'If it takes too long, press Cancel in the list. Nothing at the destination is touched.' },
      run: async (st) => {
        await st.click('.cj-cancel');
        await sleep(1800);
        await st.h(() => { delete window.__dtFakeTransferMs; });
      },
    },
    {
      chapter: { ko: '다음 회', en: 'Next' },
      card: {
        kicker: { ko: 'Microsoft Store', en: 'Microsoft Store' },
        title: { ko: '"DariTerm" 을 검색하세요', en: 'Search for "DariTerm"' },
        sub: { ko: '다음 회: 장애 볼 때\n서버 모니터링 + 통합 로그', en: 'Next: when something breaks\nserver monitor + merged log' },
        foot: { ko: 'Windows 10/11 · 개인 사용 무료', en: 'Windows 10/11 · free for personal use' },
      },
      speak: { ko: '다음 회에서는 장애가 났을 때 서버 여러 대를 한눈에 살피는 방법을 보여 드립니다.', en: 'Next time: checking many servers at a glance when something goes wrong.' },
      after: 1200,
      min: 11000,
      keep: true,
    },
  ],
};

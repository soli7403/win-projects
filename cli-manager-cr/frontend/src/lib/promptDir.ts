// 터미널 화면의 프롬프트에서 현재 폴더 읽기 (spec/behavior/file-panel.md §2.6, D217).
// Windows 의 PowerShell 은 `cd` 해도 프로세스의 현재 폴더가 바뀌지 않아 밖에서 읽을 수 없다.
// 그래서 로컬 터미널은 커서가 있는 줄이 기본 프롬프트(`PS C:\폴더>`, `C:\폴더>`)면 거기서 폴더를 읽는다.
// 읽은 값은 백엔드가 실제로 있는 폴더인지 확인한 뒤에만 쓴다(sftp.cwd 의 둘째 인자).

/** xterm 버퍼에서 쓰는 부분만 (시험에서 흉내 내기 쉽게). */
export interface PromptTerm {
  buffer: {
    active: {
      type: string;
      baseY: number;
      cursorY: number;
      getLine(y: number): { isWrapped: boolean; translateToString(trimRight?: boolean): string } | undefined;
    };
  };
}

/** 커서가 있는 줄을 이어 붙일 때 거슬러 올라가는 최대 화면 줄 수(긴 경로가 여러 줄로 넘어간 경우). */
const MAX_WRAPPED_ROWS = 8;

/**
 * 커서가 있는 줄의 글(화면 너비를 넘어 여러 줄로 이어졌으면 합친 것).
 * 전체 화면 프로그램(vim 등 — 다른 화면 버퍼)이 떠 있으면 프롬프트가 없으므로 빈 글자.
 */
export function cursorLine(term: PromptTerm): string {
  const buf = term.buffer.active;
  if (buf.type !== 'normal') return '';
  const rows: string[] = [];
  let y = buf.baseY + buf.cursorY;
  for (let i = 0; i < MAX_WRAPPED_ROWS && y >= 0; i++, y--) {
    const line = buf.getLine(y);
    if (!line) break;
    // 이어진 앞줄은 끝 공백도 경로의 일부일 수 있어 그대로 둔다.
    rows.unshift(line.translateToString(rows.length === 0));
    if (!line.isWrapped) break;
  }
  return rows.join('');
}

// 앞의 `(이름) ` 은 conda·venv 가 붙이는 환경 이름. 폴더는 드라이브 경로만(`C:\…`) — 경로에 쓸 수 없는 글자 앞에서 끝난다.
const PROMPT_RE = /^(?:\([^()\r\n]{1,40}\) )?(?:PS )?([A-Za-z]:\\[^<>:"|?*\r\n]*)>/;

/** 한 줄이 PowerShell·cmd 의 기본 프롬프트면 그 폴더, 아니면 빈 글자. */
export function promptDirOf(line: string): string {
  const m = PROMPT_RE.exec(line);
  return m ? m[1] : '';
}

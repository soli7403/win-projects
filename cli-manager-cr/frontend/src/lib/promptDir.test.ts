// 화면의 프롬프트에서 현재 폴더 읽기 (spec/behavior/file-panel.md §2.6, D217).
import { describe, expect, it } from 'vitest';
import { cursorLine, promptDirOf, type PromptTerm } from './promptDir';

/** 화면 줄들로 가짜 터미널을 만든다. wrapped 는 앞줄에서 이어진 줄 번호들. */
function term(lines: string[], cursorY: number, opts: { wrapped?: number[]; baseY?: number; type?: string } = {}): PromptTerm {
  const wrapped = new Set(opts.wrapped ?? []);
  return {
    buffer: {
      active: {
        type: opts.type ?? 'normal',
        baseY: opts.baseY ?? 0,
        cursorY,
        getLine: (y: number) =>
          y < 0 || y >= lines.length
            ? undefined
            : { isWrapped: wrapped.has(y), translateToString: (trim?: boolean) => (trim ? lines[y].replace(/\s+$/, '') : lines[y]) },
      },
    },
  };
}

describe('promptDirOf — 기본 프롬프트의 폴더', () => {
  it('PowerShell: PS C:\\폴더> (뒤에 입력한 글이 있어도)', () => {
    expect(promptDirOf('PS C:\\Users\\demo> ')).toBe('C:\\Users\\demo');
    expect(promptDirOf('PS D:\\work\\my proj> git status > out.txt')).toBe('D:\\work\\my proj');
    expect(promptDirOf('PS C:\\>')).toBe('C:\\');
  });

  it('cmd: C:\\폴더>', () => {
    expect(promptDirOf('C:\\Users\\demo>')).toBe('C:\\Users\\demo');
    expect(promptDirOf('C:\\Program Files (x86)\\App>dir /b')).toBe('C:\\Program Files (x86)\\App');
  });

  it('conda·venv 가 앞에 붙인 환경 이름은 건너뛴다', () => {
    expect(promptDirOf('(base) PS C:\\work> ')).toBe('C:\\work');
    expect(promptDirOf('(venv) C:\\work>')).toBe('C:\\work');
  });

  it('프롬프트가 아니면 빈 글자', () => {
    for (const line of ['', '>> ', 'user@host:~/work$ ', 'PS HKLM:\\SOFTWARE> ', 'PS Microsoft.PowerShell.Core\\FileSystem::\\\\srv\\share> ',
      '  C:\\Users\\demo>', 'Reply from 127.0.0.1: bytes=32 time<1ms TTL=128', 'C:\\Users\\demo', '[srv01]: PS C:\\Users\\a> ']) {
      expect(promptDirOf(line)).toBe('');
    }
  });
});

describe('cursorLine — 커서가 있는 줄', () => {
  it('커서 줄만 읽는다 (위의 지난 프롬프트는 보지 않는다)', () => {
    const t = term(['PS C:\\old> cd D:\\new', 'PS D:\\new> '], 1);
    expect(promptDirOf(cursorLine(t))).toBe('D:\\new');
  });

  it('스크롤된 화면: baseY + cursorY 줄', () => {
    const t = term(['a', 'b', 'PS C:\\x> '], 0, { baseY: 2 });
    expect(cursorLine(t)).toBe('PS C:\\x>');
  });

  it('긴 경로가 다음 줄로 넘어갔으면 이어 붙인다', () => {
    const t = term(['PS C:\\very\\long ', 'path\\here> dir'], 1, { wrapped: [1] });
    expect(promptDirOf(cursorLine(t))).toBe('C:\\very\\long path\\here');
  });

  it('프로그램 출력 중(프롬프트 아님)·전체 화면 프로그램이면 폴더를 읽지 못한다', () => {
    expect(promptDirOf(cursorLine(term(['PS C:\\x> ping -n 30 127.0.0.1', 'Reply from 127.0.0.1'], 1)))).toBe('');
    expect(cursorLine(term(['PS C:\\x> '], 0, { type: 'alternate' }))).toBe('');
  });
});

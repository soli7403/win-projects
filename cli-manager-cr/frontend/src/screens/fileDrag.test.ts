// 파일 패널 항목을 터미널 칸·탭에 놓을 때의 대상 폴더 (spec/behavior/file-panel.md §2.3·§2.6, D217).
// 놓은 곳이 터미널이면 그 셸의 현재 폴더(sftp.cwd), 모르면 그 세션에서 마지막으로 본 폴더, 없으면 시작 폴더(빈 값).
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { DragEvent } from 'react';
import { setBackend, type Backend } from '../ipc/backend';
import { useWorkspace } from '../state/workspace';
import type { SessionInfo } from '../ipc/types';
import type { PromptTerm } from '../lib/promptDir';
import { dropFiles, lastDir, startFileDrag } from './fileDrag';

// 터미널 화면(xterm)은 띄우지 않고, 세션마다 화면 줄만 흉내 낸다.
const terms = vi.hoisted(() => new Map<string, unknown>());
vi.mock('./TerminalView', () => ({ termOfSession: (sid: string) => terms.get(sid) }));

/** 커서가 lines 의 마지막 줄에 있는 가짜 터미널. */
function screenOf(lines: string[]): PromptTerm & { write: (data: string, done?: () => void) => void } {
  return {
    // 밀린 출력을 다 쓴 뒤 부르는 콜백(xterm 의 write) — 여기서는 바로 부른다.
    write: (_data: string, done?: () => void) => done?.(),
    buffer: {
      active: {
        type: 'normal', baseY: 0, cursorY: lines.length - 1,
        getLine: (y: number) => (lines[y] === undefined ? undefined : { isWrapped: false, translateToString: () => lines[y] }),
      },
    },
  };
}

function session(id: string, protocol: 'ssh' | 'local' | 'telnet' = 'ssh'): { info: SessionInfo; activity: boolean } {
  const info = { id, title: id, protocol, state: 'connected', canSftp: protocol === 'ssh' } as unknown as SessionInfo;
  return { info, activity: false };
}

/** 끌기 시작: 세션 a 의 /home/u 에서 report.pdf 를 끈다. */
function drag(sessionId = 'a', dir = '/home/u', paths = ['/home/u/report.pdf']): void {
  const e = { dataTransfer: { setData: () => undefined, effectAllowed: '' } } as unknown as DragEvent;
  startFileDrag(e, { sessionId, dir, paths });
}

let invoke: ReturnType<typeof vi.fn>;
/** sftp.cwd 의 답: 글자면 그 값, 'fail' 이면 오류. */
let cwd: string;

function copyCalls(): unknown[][] {
  return invoke.mock.calls.filter((c) => c[0] === 'sftp.copy').map((c) => c[1] as unknown[]);
}

beforeEach(() => {
  cwd = '';
  invoke = vi.fn(async (channel: string) => {
    if (channel === 'sftp.cwd') {
      if (cwd === 'fail') throw new Error('exec 채널 거부');
      return cwd;
    }
    if (channel === 'sftp.copy') return { jobId: 'cj-1', conflicts: [] };
    return undefined;
  });
  setBackend({ invoke } as unknown as Backend);
  useWorkspace.setState({
    sessions: { a: session('a'), b: session('b'), loc: session('loc', 'local'), tel: session('tel', 'telnet') },
    tabs: [{ id: 't1', group: 0, focusedPane: 'pb', root: { type: 'split', id: 's1', dir: 'row', sizes: [50, 50], children: [
      { type: 'pane', id: 'pb', sessionId: 'b' }, { type: 'pane', id: 'ploc', sessionId: 'loc' }] } }],
  } as unknown as Parameters<typeof useWorkspace.setState>[0]);
  lastDir.clear();
  terms.clear();
});

afterEach(() => {
  setBackend(null);
  vi.restoreAllMocks();
});

describe('터미널 칸·탭에 놓기 — 대상 폴더', () => {
  it('셸의 현재 폴더를 알면 그 폴더로 복사한다 (파일 패널에서 본 폴더가 따로 있어도)', async () => {
    cwd = '/srv/app/logs';
    lastDir.set('b', '/home/u');
    drag();
    await dropFiles('b', '');
    expect(invoke).toHaveBeenCalledWith('sftp.cwd', ['b', '']);
    expect(copyCalls()).toEqual([['a', ['/home/u/report.pdf'], 'b', '/srv/app/logs', false]]);
  });

  it('모르면(빈 글자) 그 세션에서 마지막으로 본 폴더로 복사한다', async () => {
    lastDir.set('b', '/var/log');
    drag();
    await dropFiles('b', '');
    expect(copyCalls()).toEqual([['a', ['/home/u/report.pdf'], 'b', '/var/log', false]]);
  });

  it('읽기가 실패하고 본 폴더도 없으면 빈 값(시작 폴더)으로 복사한다 — 놓기가 실패하지 않는다', async () => {
    cwd = 'fail';
    drag();
    await dropFiles('b', '');
    expect(copyCalls()).toEqual([['a', ['/home/u/report.pdf'], 'b', '', false]]);
  });

  it('파일 패널 목록에 놓으면(폴더가 정해져 있음) 셸의 폴더를 묻지 않는다', async () => {
    cwd = '/srv/app';
    drag();
    await dropFiles('b', '/etc');
    expect(invoke.mock.calls.some((c) => c[0] === 'sftp.cwd')).toBe(false);
    expect(copyCalls()).toEqual([['a', ['/home/u/report.pdf'], 'b', '/etc', false]]);
  });

  it('같은 세션의 터미널에 놓으면 셸의 폴더로 복사하고, 그 폴더가 끌어 온 폴더와 같으면 아무 일도 없다', async () => {
    cwd = '/home/u/work';
    lastDir.set('a', '/home/u');
    drag();
    await dropFiles('a', '');
    expect(copyCalls()).toEqual([['a', ['/home/u/report.pdf'], 'a', '/home/u/work', false]]);

    invoke.mockClear();
    cwd = '/home/u';
    drag();
    await dropFiles('a', '');
    expect(copyCalls()).toEqual([]);
  });

  it('로컬 터미널: 화면의 프롬프트(커서 줄)에 보이는 폴더를 백엔드에 넘긴다', async () => {
    terms.set('loc', screenOf(['PS C:\\Users\\u> cd D:\\work\\proj', 'PS D:\\work\\proj> ']));
    cwd = 'D:\\work\\proj';
    drag();
    await dropFiles('loc', '');
    expect(invoke).toHaveBeenCalledWith('sftp.cwd', ['loc', 'D:\\work\\proj']);
    expect(copyCalls()).toEqual([['a', ['/home/u/report.pdf'], 'loc', 'D:\\work\\proj', false]]);
  });

  it('로컬 터미널: 커서 줄이 프롬프트가 아니면(프로그램 실행 중) 빈 값을 넘기고 백엔드의 답을 쓴다', async () => {
    terms.set('loc', screenOf(['PS D:\\work> ping -n 30 127.0.0.1', 'Reply from 127.0.0.1: bytes=32']));
    cwd = 'D:\\work';
    drag();
    await dropFiles('loc', '');
    expect(invoke).toHaveBeenCalledWith('sftp.cwd', ['loc', '']);
    expect(copyCalls()).toEqual([['a', ['/home/u/report.pdf'], 'loc', 'D:\\work', false]]);
  });

  it('SSH 세션은 화면에 프롬프트처럼 보이는 줄이 있어도 넘기지 않는다', async () => {
    terms.set('b', screenOf(['PS C:\\fake> ']));
    cwd = '/srv/app';
    drag();
    await dropFiles('b', '');
    expect(invoke).toHaveBeenCalledWith('sftp.cwd', ['b', '']);
  });

  it('파일 창을 쓸 수 없는 세션(텔넷)에는 묻지도 복사하지도 않는다', async () => {
    drag();
    await dropFiles('tel', '');
    expect(invoke).not.toHaveBeenCalled();
  });
});

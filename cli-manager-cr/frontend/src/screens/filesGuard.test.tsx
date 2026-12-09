// 독립 red team 검증(2026-12-09)에서 나온 문제의 회귀 시험 — 편집 창·비교 창·가짜 백엔드.
// 근거: spec/behavior/editor.md §4·§5·§8, spec/behavior/compare.md §5·§6.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { EditorView } from '@codemirror/view';
import { setBackend, getBackend } from '../ipc/backend';
import { createFakeBackend } from '../ipc/fakeBackend';
import { relLess } from '../ipc/fakeFiles';
import { useUi, type MenuItem } from '../state/ui';
import { useApp } from '../state/app';
import type { SessionInfo } from '../ipc/types';
import { EditorScreen } from './EditorWindow';
import { CompareScreen } from './CompareWindow';
import { t } from '../i18n';

Range.prototype.getClientRects ??= () => [] as unknown as DOMRectList;
Range.prototype.getBoundingClientRect ??= () => ({ x: 0, y: 0, width: 0, height: 0, top: 0, left: 0, right: 0, bottom: 0, toJSON: () => ({}) });
class RO {
  observe() {}
  disconnect() {}
}
(globalThis as Record<string, unknown>).ResizeObserver ??= RO;

const CONF = '/home/demo/app.conf';
const ref = (path: string, sessionId = 'demo-a') => ({ sessionId, path });
const original = useUi.getState();
type Invoke = (channel: string, args?: unknown[]) => Promise<unknown>;

function view(): EditorView {
  const v = EditorView.findFromDOM(screen.getByTestId('editor-host').querySelector('.cm-editor') as HTMLElement);
  if (!v) throw new Error('편집 칸이 없습니다');
  return v;
}
const type = (text: string, at = 0) => act(() => view().dispatch({ changes: { from: at, insert: text } }));
const write = (path: string, text: string, eol = 'lf') => getBackend().invoke('edit.save', [ref(path), { text, encoding: 'utf-8', eol }]);
const read = async (path: string) => (await getBackend().invoke<{ file: { text: string; eol: string } }>('edit.open', [ref(path), ''])).file;
async function openFile(path: string): Promise<void> {
  await act(async () => {
    await getBackend().invoke('editor.open', [ref(path)]);
  });
  await waitFor(() => expect(screen.getByTestId('editor-encoding')).toBeTruthy());
}
const ctrlS = () => fireEvent.keyDown(window, { key: 's', code: 'KeyS', ctrlKey: true });
const flush = () => act(async () => void (await new Promise((r) => setTimeout(r, 20))));

/** 한 채널의 답을 붙잡아 두는 덫. release() 하면 그때 실제로 부른다. */
function hold(channel: string) {
  const b = getBackend();
  const real = b.invoke.bind(b) as Invoke;
  const calls: unknown[][] = [];
  const waiting: (() => void)[] = [];
  let holding = true;
  vi.spyOn(b, 'invoke').mockImplementation(((ch: string, args?: unknown[]) => {
    if (ch !== channel) return real(ch, args);
    calls.push(args ?? []);
    if (!holding) return real(ch, args);
    return new Promise((resolve, reject) => waiting.push(() => real(ch, args).then(resolve, reject)));
  }) as never);
  return {
    calls,
    release: async () => {
      holding = false;
      await act(async () => {
        waiting.splice(0).forEach((go) => go());
        await new Promise((r) => setTimeout(r, 20));
      });
    },
  };
}

beforeEach(() => {
  setBackend(createFakeBackend());
  useUi.setState({ dialogs: [], menu: null });
  useApp.setState({ toasts: [] });
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  useUi.setState({ confirm: original.confirm, ask: original.ask, prompt: original.prompt });
});

describe('편집 창 · 저장 중에 친 글', () => {
  it('저장 응답을 기다리는 사이 친 글은 저장된 것으로 치지 않는다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    type('FIRST\n');
    const trap = hold('edit.save');
    fireEvent.click(screen.getByTestId('editor-save'));
    await flush();
    type('SECOND\n');
    await trap.release();
    expect((await read(CONF)).text).toBe('FIRST\nport = 8080\nname = demo\n');
    // 편집 칸에는 둘 다 있고, 아직 저장하지 않은 글이 있으므로 점이 남는다.
    expect(view().state.doc.toString()).toBe('SECOND\nFIRST\nport = 8080\nname = demo\n');
    expect(screen.getByTestId('editor-dirty')).toBeTruthy();
    // 이어서 저장하면 내 앞 저장과 부딪치지 않는다(저장 결과의 표식을 쓴다).
    const ask = vi.fn(async () => null);
    useUi.setState({ ask } as never);
    fireEvent.click(screen.getByTestId('editor-save'));
    await waitFor(() => expect(screen.queryByTestId('editor-dirty')).toBeNull());
    expect(ask).not.toHaveBeenCalled();
    expect((await read(CONF)).text).toContain('SECOND\nFIRST\n');
  });

  it('저장을 연달아 눌러도 한 번만 보낸다 — 내 저장끼리 부딪치지 않는다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    type('x');
    const ask = vi.fn(async () => null);
    useUi.setState({ ask } as never);
    const trap = hold('edit.save');
    ctrlS();
    ctrlS();
    fireEvent.click(screen.getByTestId('editor-save'));
    await flush();
    expect(trap.calls).toHaveLength(1);
    await trap.release();
    expect(ask).not.toHaveBeenCalled();
    await waitFor(() => expect(screen.queryByTestId('editor-dirty')).toBeNull());
  });

  it('저장할 때 연 때의 내용 해시를 보낸다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    type('y');
    const trap = hold('edit.save');
    ctrlS();
    await flush();
    const body = trap.calls[0][1] as { sum?: string; check?: boolean };
    expect(body.check).toBe(true);
    expect(body.sum).toMatch(/^[0-9a-f]{64}$/);
    await trap.release();
  });
});

describe('편집 창 · 줄 끝·인코딩', () => {
  const pickEol = (name: string) => {
    fireEvent.click(screen.getByTestId('editor-eol'));
    const item = (useUi.getState().menu?.items ?? []).find((x: MenuItem) => x.label?.includes(name));
    act(() => item?.onSelect?.());
  };

  it('줄 끝을 바꿔 생긴 "저장할 것"은 글자를 쳤다 지워도 남고, 되돌리면 사라진다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    pickEol('CRLF');
    expect(screen.getByTestId('editor-dirty')).toBeTruthy();
    type('x');
    act(() => view().dispatch({ changes: { from: 0, to: 1 } }));
    expect(screen.getByTestId('editor-dirty')).toBeTruthy();
    pickEol('LF');
    expect(screen.queryByTestId('editor-dirty')).toBeNull();
    pickEol('CRLF');
    ctrlS();
    await waitFor(() => expect(screen.queryByTestId('editor-dirty')).toBeNull());
    expect((await read(CONF)).eol).toBe('crlf');
  });

  it('줄 끝이 섞인 파일은 알리고(많은 쪽을 따른다), 저장하면 알림이 사라진다', async () => {
    const b = getBackend();
    // CRLF 한 줄, LF 두 줄 — 가짜 트리에 섞인 채로 넣는다.
    await write('/home/demo/run.sh', '#!/bin/sh\necho a\necho b\n');
    const opened = await b.invoke<{ file: { text: string; mixedEol: boolean; eol: string } }>('edit.open', [ref('/home/demo/run.sh'), '']);
    expect(opened.file).toMatchObject({ mixedEol: false, eol: 'lf' });
    await write('/home/demo/mixed.sh', '#!/bin/sh\necho a\recho b\n');
    render(<EditorScreen locked={false} />);
    await openFile('/home/demo/mixed.sh');
    expect(screen.getByTestId('editor-mixed-eol').textContent).toContain('LF');
    expect(screen.getByTestId('editor-eol').textContent).toBe('LF');
    type('# x\n');
    ctrlS();
    await waitFor(() => expect(screen.queryByTestId('editor-dirty')).toBeNull());
    expect(screen.queryByTestId('editor-mixed-eol')).toBeNull();
  });

  it('읽지 못한 글자가 남은 채 저장하려 하면 먼저 묻는다', async () => {
    await write('/home/demo/broken.txt', 'caf�\n');
    render(<EditorScreen locked={false} />);
    await openFile('/home/demo/broken.txt');
    expect(screen.getByTestId('editor-bad')).toBeTruthy();
    type('new line\n');
    const confirm = vi.fn(async () => false);
    useUi.setState({ confirm } as never);
    ctrlS();
    await waitFor(() => expect(confirm).toHaveBeenCalledTimes(1));
    await flush();
    expect((await read('/home/demo/broken.txt')).text).toBe('caf�\n');
    expect(screen.getByTestId('editor-dirty')).toBeTruthy();
    // 승인하면 저장한다
    confirm.mockImplementation(async () => true);
    ctrlS();
    await waitFor(() => expect(screen.queryByTestId('editor-dirty')).toBeNull());
    expect((await read('/home/demo/broken.txt')).text).toContain('new line');
  });
});

describe('편집 창 · 잠금', () => {
  it('잠긴 동안에는 저장되지 않고, 탭·도구 줄·상태 줄이 가려진다', async () => {
    const { rerender } = render(<EditorScreen locked={false} />);
    await openFile(CONF);
    type('secret edit\n');
    rerender(<EditorScreen locked />);
    const ask = vi.fn(async () => 'no' as const);
    useUi.setState({ ask } as never);
    ctrlS();
    fireEvent.click(screen.getByTestId('editor-save'));
    await flush();
    expect((await read(CONF)).text).toBe('port = 8080\nname = demo\n');
    expect((screen.getByTestId('editor-save') as HTMLButtonElement).disabled).toBe(true);
    for (const cls of ['.edw-tabs', '.edw-tools', '.edw-status']) expect((document.querySelector(cls) as HTMLElement).style.visibility).toBe('hidden');
    // 탭 닫기도 듣지 않는다(닫기 물음이 잠금 화면 위에 뜨지 않는다)
    fireEvent.click(screen.getByTestId('editor-tab').querySelector('button') as HTMLElement);
    await flush();
    expect(ask).not.toHaveBeenCalled();
    expect(screen.getAllByTestId('editor-tab')).toHaveLength(1);
    // 풀면 고친 글이 그대로 있고 저장된다
    rerender(<EditorScreen locked={false} />);
    expect(view().state.doc.toString()).toContain('secret edit');
    ctrlS();
    await waitFor(() => expect(screen.queryByTestId('editor-dirty')).toBeNull());
  });
});

describe('비교 창 · 늦은 응답과 폴더 결과', () => {
  async function compare(a: string, b: string, mode: 'text' | 'binary', isDir = false, sessionId = 'demo-a'): Promise<void> {
    await act(async () => {
      await getBackend().invoke('compare.open', [{ a: ref(a, sessionId), b: ref(b, sessionId), mode, isDir }]);
    });
  }
  async function seedDirs(): Promise<string> {
    const b = getBackend();
    const info = await b.invoke<SessionInfo>('session.open', [{ adhoc: { host: '10.0.0.5', protocol: 'ssh', username: 'demo' } }]);
    await new Promise((r) => setTimeout(r, 50));
    for (const d of ['/home/demo/da', '/home/demo/da/build', '/home/demo/db', '/home/demo/db/build']) await b.invoke('sftp.mkdir', [info.id, d]);
    await write('/home/demo/da/build/out.txt', 'one\n');
    await write('/home/demo/db/build/out.txt', 'two\n');
    await write('/home/demo/da/build.ps1', 'same\n');
    await write('/home/demo/db/build.ps1', 'same\n');
    await write('/home/demo/da/build-x', 'only\n');
    return info.id;
  }
  const names = () => screen.getAllByTestId('compare-row').map((r) => r.querySelector('.name')?.textContent);

  it('폴더 비교: 취소된 앞 비교의 오류가 새 비교의 결과를 가리지 않는다', async () => {
    await seedDirs();
    const b = getBackend();
    const real = b.invoke.bind(b) as Invoke;
    const rejects = new Map<string, (e: Error) => void>();
    let trees = 0;
    vi.spyOn(b, 'invoke').mockImplementation(((ch: string, args?: unknown[]) => {
      // 실제 백엔드처럼: 첫 비교는 돌다가 취소되면 "취소했습니다" 오류로 끝난다.
      if (ch === 'compare.tree' && ++trees === 1) return new Promise((_, reject) => rejects.set(String(args?.[3]), reject));
      if (ch === 'compare.cancel') {
        rejects.get(String(args?.[0]))?.(new Error('비교를 취소했습니다'));
        return Promise.resolve(undefined);
      }
      return real(ch, args);
    }) as never);
    render(<CompareScreen locked={false} />);
    await compare('/home/demo/da', '/home/demo/db', 'text', true);
    await screen.findByTestId('compare-working');
    // 같은 경로·같은 방식의 새 비교(다른 서버) — 앞 비교는 취소된다.
    await compare('/home/demo/da', '/home/demo/db', 'text', true, 'demo-prod');
    expect(await screen.findByTestId('compare-tree')).toBeTruthy();
    await flush();
    expect(screen.queryByTestId('compare-error')).toBeNull();
    expect(trees).toBe(2);
  });

  it('폴더 비교에서 파일을 열었다 돌아와도 폴더를 다시 훑지 않고, 보던 설정이 남는다', async () => {
    await seedDirs();
    const spy = vi.spyOn(getBackend(), 'invoke');
    const { rerender } = render(<CompareScreen locked={false} />);
    await compare('/home/demo/da', '/home/demo/db', 'text', true);
    await screen.findByTestId('compare-tree');
    // 조각 단위 순서: 폴더의 아래 항목이 그 폴더 바로 뒤에 온다(build → build/out.txt → build-x).
    fireEvent.click(screen.getByTestId('compare-only-diff'));
    expect(names()).toEqual(['build', 'out.txt', 'build-x', 'build.ps1']);
    fireEvent.doubleClick(screen.getAllByTestId('compare-row').find((r) => r.textContent?.includes('out.txt')) as HTMLElement);
    await waitFor(() => expect(screen.getByTestId('compare-text-verdict').textContent).toBe('다른 곳 1곳'));
    expect((screen.getByTestId('compare-tree').closest('.cmp-layer') as HTMLElement).hidden).toBe(true);
    fireEvent.click(screen.getByTestId('compare-back'));
    expect((screen.getByTestId('compare-tree').closest('.cmp-layer') as HTMLElement).hidden).toBe(false);
    expect((screen.getByTestId('compare-only-diff') as HTMLInputElement).checked).toBe(false);
    // 잠겼다 풀려도 다시 훑지 않는다
    rerender(<CompareScreen locked />);
    expect((screen.getByTestId('compare-tree').closest('.cmp-layer') as HTMLElement).hidden).toBe(true);
    expect((document.querySelector('.cmp-head') as HTMLElement).style.visibility).toBe('hidden');
    rerender(<CompareScreen locked={false} />);
    expect(spy.mock.calls.filter((c) => c[0] === 'compare.tree')).toHaveLength(1);
    expect(spy.mock.calls.filter((c) => c[0] === 'compare.cancel')).toHaveLength(0);
  });

  it('읽지 못한 항목은 "읽지 못함"으로 보이고, 같다고 하지 않는다', async () => {
    const id = await seedDirs();
    const b = getBackend();
    await write('/home/demo/db/build/out.txt', 'one\n');
    await b.invoke('sftp.remove', [id, ['/home/demo/da/build-x']]);
    await write('/home/demo/da/locked.key', 'k\n');
    await write('/home/demo/db/locked.key', 'k\n');
    await b.invoke('sftp.chmod', [id, '/home/demo/da/locked.key', 0]);
    render(<CompareScreen locked={false} />);
    await compare('/home/demo/da', '/home/demo/db', 'binary', true);
    expect((await screen.findByTestId('compare-tree-verdict')).textContent).toBe('다름 0 · 왼쪽에만 0 · 오른쪽에만 0 · 같음 2 · 읽지 못함 1');
    const row = screen.getAllByTestId('compare-row').find((r) => r.textContent?.includes('locked.key')) as HTMLElement;
    expect(row.className).toContain('st-unread');
    expect(row.textContent).toContain('읽지 못함');
  });

  it('binary: 경로가 같은 다른 서버의 비교를 앞 비교의 늦은 답이 덮지 않는다', async () => {
    await write('/home/demo/a.bin', 'abc');
    await write('/home/demo/b.bin', 'abc');
    const trap = hold('compare.binary');
    render(<CompareScreen locked={false} />);
    await compare('/home/demo/a.bin', '/home/demo/b.bin', 'binary');
    await screen.findByTestId('compare-working');
    await compare('/home/demo/a.bin', '/home/demo/b.bin', 'binary', false, 'demo-prod');
    await flush();
    // 앞 비교는 넘어갈 때 취소를 보냈다
    expect(vi.mocked(getBackend().invoke).mock.calls.some((c) => c[0] === 'compare.cancel')).toBe(true);
    expect(trap.calls).toHaveLength(2);
    await trap.release();
    // 두 답이 모두 왔다 — 화면에는 지금 비교(둘째)의 것만 남는다(오류든 결과든 하나).
    expect(screen.queryAllByTestId('compare-binary').length + screen.queryAllByTestId('compare-error').length).toBe(1);
  });
});

describe('가짜 백엔드 — 실제 백엔드와 같은 규칙', () => {
  it('상대 경로의 순서는 조각 단위다', () => {
    const rels = ['build.ps1', 'build/out/a', 'build-x', 'build', 'build/out', 'a/b', 'a', 'a.b'];
    rels.sort((x, y) => (relLess(x, y) ? -1 : relLess(y, x) ? 1 : 0));
    expect(rels).toEqual(['a', 'a/b', 'a.b', 'build', 'build/out', 'build/out/a', 'build-x', 'build.ps1']);
  });

  it('저장: 지워진 파일 · 같은 시각의 내용 변경 · 모르는 인자 · 상대 경로', async () => {
    const b = getBackend();
    const save = (path: string, body: Record<string, unknown>) => b.invoke<{ ok: boolean; conflict?: string; sum?: string; path?: string }>('edit.save', [ref(path), { text: 'x\n', encoding: 'utf-8', eol: 'lf', ...body }]);
    const first = await save('/home/demo/n.txt', {});
    expect(first).toMatchObject({ ok: true, path: '/home/demo/n.txt' });
    expect(first.sum).toMatch(/^[0-9a-f]{64}$/);
    // 내용 해시가 다르면 크기가 같아도 바뀐 것
    expect(await save('/home/demo/n.txt', { check: true, size: 2, mtime: 0, sum: '0'.repeat(64) })).toMatchObject({ ok: false, conflict: 'changed' });
    expect(await save('/home/demo/n.txt', { check: true, size: 2, mtime: 0, sum: first.sum })).toMatchObject({ ok: true });
    // 없는 파일에 확인을 걸면 바뀐 것
    expect(await save('/home/demo/gone.txt', { check: true, size: 2, mtime: 1 })).toMatchObject({ ok: false, conflict: 'changed' });
    await expect(save('/home/demo/n.txt', { encoding: 'klingon' })).rejects.toThrow();
    await expect(save('/home/demo/n.txt', { eol: 'cr' })).rejects.toThrow();
    await expect(save('relative.txt', {})).rejects.toThrow();
  });
});

describe('편집 창 · 새로 고침 키', () => {
  it('F5 · Ctrl+R 을 막는다(고친 탭이 묻지 않고 사라지지 않게)', () => {
    render(<EditorScreen locked={false} />);
    expect(fireEvent.keyDown(window, { key: 'F5', code: 'F5' })).toBe(false);
    expect(fireEvent.keyDown(window, { key: 'r', code: 'KeyR', ctrlKey: true })).toBe(false);
    expect(fireEvent.keyDown(window, { key: 'r', code: 'KeyR' })).toBe(true);
  });
});

describe('red team 재확인 (2026-12-09)', () => {
  /** 한 채널의 답을 손으로 풀 수 있게 붙잡는다 — act 밖에서 풀어 화면이 다시 그려지기 전의 틈을 만든다. */
  function gate(channel: string) {
    const b = getBackend();
    const real = b.invoke.bind(b) as Invoke;
    const waiting: (() => Promise<unknown>)[] = [];
    vi.spyOn(b, 'invoke').mockImplementation(((ch: string, args?: unknown[]) => {
      if (ch !== channel) return real(ch, args);
      return new Promise((resolve, reject) => waiting.push(() => real(ch, args).then(resolve, reject)));
    }) as never);
    return { open: () => Promise.all(waiting.splice(0).map((go) => go())), count: () => waiting.length };
  }

  it('저장 답이 그려지기 전에 친 글자도 "저장 안 함"으로 남는다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    type('A');
    const g = gate('edit.save');
    ctrlS();
    await flush();
    expect(g.count()).toBe(1);
    // 답(markSaved → dirty=false)과 다음 글자를 한 번에 — 그 사이 화면은 다시 그려지지 않는다.
    await act(async () => {
      await g.open();
      await new Promise((r) => setTimeout(r, 0));
      view().dispatch({ changes: { from: 0, insert: 'Z' } });
    });
    expect(view().state.doc.toString().startsWith('ZA')).toBe(true);
    expect(screen.getByTestId('editor-dirty')).toBeTruthy();
  });

  it('저장 답을 기다리는 동안에는 인코딩을 바꿔 다시 열지 않고, 그 뒤 저장이 방금 저장한 것을 지우지 않는다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    type('EDIT\n');
    const confirm = vi.fn(async () => true);
    useUi.setState({ confirm } as never);
    const g = gate('edit.save');
    ctrlS();
    await flush();
    const spy = vi.spyOn(getBackend(), 'invoke');
    fireEvent.click(screen.getByTestId('editor-encoding'));
    const latin = (useUi.getState().menu?.items ?? []).find((x: MenuItem) => x.label?.includes('Latin'));
    await act(async () => latin?.onSelect?.());
    await flush();
    expect(spy.mock.calls.filter((c) => c[0] === 'edit.open')).toHaveLength(0);
    await act(async () => void (await g.open()));
    await flush();
    expect((await read(CONF)).text).toBe('EDIT\nport = 8080\nname = demo\n');
    expect(view().state.doc.toString()).toBe('EDIT\nport = 8080\nname = demo\n');
    expect(screen.queryByTestId('editor-dirty')).toBeNull();
  });

  it('닫기를 묻는 사이 잠기면 답이 와도 탭을 닫지 않는다', async () => {
    const { rerender } = render(<EditorScreen locked={false} />);
    await openFile(CONF);
    type('keep me\n');
    let answer: (v: 'no') => void = () => undefined;
    useUi.setState({ ask: vi.fn(() => new Promise((r) => (answer = r))) } as never);
    fireEvent.click(screen.getByTestId('editor-tab').querySelector('button') as HTMLElement);
    await flush();
    rerender(<EditorScreen locked />);
    await act(async () => answer('no'));
    await flush();
    expect(screen.getAllByTestId('editor-tab')).toHaveLength(1);
    rerender(<EditorScreen locked={false} />);
    expect(view().state.doc.toString()).toContain('keep me');
  });

  it('잠긴 동안 글 칸은 읽기 전용이다', async () => {
    const { rerender } = render(<EditorScreen locked={false} />);
    await openFile(CONF);
    expect(view().state.readOnly).toBe(false);
    rerender(<EditorScreen locked />);
    expect(view().state.readOnly).toBe(true);
    rerender(<EditorScreen locked={false} />);
    expect(view().state.readOnly).toBe(false);
  });

  it('잠기면 떠 있던 대화상자는 취소로 닫히고 메뉴도 닫힌다', async () => {
    const { dismissOverlays } = await import('../lib/auxWindow');
    useUi.setState({ confirm: original.confirm, ask: original.ask, prompt: original.prompt });
    const c = useUi.getState().confirm({ title: 'x', body: 'y' });
    const a = useUi.getState().ask({ title: 'x', body: 'y', noText: 'n' });
    const p = useUi.getState().prompt({ title: 'x', label: 'y', value: '/etc/secret' });
    useUi.getState().openMenu(0, 0, [{ label: 'm', onSelect: () => undefined }]);
    dismissOverlays();
    expect(await c).toBe(false);
    expect(await a).toBeNull();
    expect(await p).toBeNull();
    expect(useUi.getState().dialogs).toHaveLength(0);
    expect(useUi.getState().menu).toBeNull();
  });

  it('첫 줄부터 다르면 첫 [다음]은 첫 다른 곳으로 간다', async () => {
    await write('/home/demo/j1.txt', 'one\nsame\nsame\nsame\nfive\n');
    await write('/home/demo/j2.txt', 'ONE\nsame\nsame\nsame\nFIVE\n');
    render(<CompareScreen locked={false} />);
    await act(async () => {
      await getBackend().invoke('compare.open', [{ a: ref('/home/demo/j1.txt'), b: ref('/home/demo/j2.txt'), mode: 'text', isDir: false }]);
    });
    await waitFor(() => expect(screen.getByTestId('compare-text-verdict').textContent).toBe('다른 곳 2곳'));
    const next = screen.getByRole('button', { name: t('compare.next') });
    const right = () => EditorView.findFromDOM(document.querySelectorAll('.cm-mergeView .cm-editor')[1] as HTMLElement) as EditorView;
    fireEvent.click(next);
    expect(right().state.doc.lineAt(right().state.selection.main.head).number).toBe(1);
    fireEvent.click(next);
    expect(right().state.doc.lineAt(right().state.selection.main.head).number).toBe(5);
  });
});

describe('red team 3차 (2026-12-09)', () => {
  it('잠긴 동안 새로 생긴 대화상자도 곧바로 취소된다(잠기기 전에 보낸 저장의 답이 묻는 경우)', async () => {
    const { useAuxWindow } = await import('../lib/auxWindow');
    const { renderHook } = await import('@testing-library/react');
    useUi.setState({ confirm: original.confirm, ask: original.ask, prompt: original.prompt });
    const { result } = renderHook(() => useAuxWindow());
    await waitFor(() => expect(result.current.ready).toBe(true));
    await act(async () => void (await getBackend().invoke('vault.lock')));
    await waitFor(() => expect(result.current.locked).toBe(true));
    const late = useUi.getState().ask({ title: 'x', body: 'conflict', noText: 'n' });
    expect(await late).toBeNull();
    expect(useUi.getState().dialogs).toHaveLength(0);
  });
});

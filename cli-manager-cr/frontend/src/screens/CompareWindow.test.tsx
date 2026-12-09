// 비교 창 (spec/behavior/compare.md, spec/ui/compare.md): text(좌우 비교·거절 안내) · binary(판정·checksum) · 폴더(목록·파일 열기·뒤로).
// 파일 패널 쪽(비교 대상 지정 → 다른 패널에서 비교)도 여기서 본다.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { setBackend, getBackend } from '../ipc/backend';
import { createFakeBackend } from '../ipc/fakeBackend';
import { useUi, type MenuItem } from '../state/ui';
import { useApp } from '../state/app';
import { useWorkspace } from '../state/workspace';
import { useCompareMark } from '../state/compareMark';
import { useTransfers } from '../state/transfers';
import type { SessionInfo } from '../ipc/types';
import { CompareScreen } from './CompareWindow';
import { SftpPanel } from './SftpPanel';

// jsdom 에는 글자 위치를 재는 함수가 없다 — CodeMirror 가 화면을 잴 때 부른다.
Range.prototype.getClientRects ??= () => [] as unknown as DOMRectList;
Range.prototype.getBoundingClientRect ??= () => ({ x: 0, y: 0, width: 0, height: 0, top: 0, left: 0, right: 0, bottom: 0, toJSON: () => ({}) });
class RO {
  observe() {}
  disconnect() {}
}
(globalThis as Record<string, unknown>).ResizeObserver ??= RO;

const S = 'demo-a';
const ref = (path: string, sessionId = S) => ({ sessionId, path });
const original = useUi.getState();
const write = (path: string, text: string) => getBackend().invoke('edit.save', [ref(path), { text, encoding: 'utf-8', eol: 'lf' }]);
async function compare(a: string, b: string, mode: 'text' | 'binary', isDir = false): Promise<void> {
  await act(async () => {
    await getBackend().invoke('compare.open', [{ a: ref(a), b: ref(b), mode, isDir }]);
  });
}

beforeEach(() => {
  setBackend(createFakeBackend());
  useUi.setState({ dialogs: [], menu: null, sftpOpen: [true, false], snippetsOpen: false, preview: null });
  useApp.setState({ toasts: [] });
  useCompareMark.setState({ mark: null });
  useWorkspace.setState({ tabs: [], activeTabId: null, sessions: {}, writers: {} });
  useTransfers.setState({ items: [] });
});

afterEach(() => {
  cleanup();
  useUi.setState({ confirm: original.confirm, ask: original.ask, prompt: original.prompt });
});

describe('비교 창 · text', () => {
  it('다른 곳의 수를 보이고, 양쪽 이름·인코딩을 보인다', async () => {
    await write('/home/demo/a.txt', 'one\ntwo\nthree\nfour\n');
    await write('/home/demo/b.txt', 'one\n2\nthree\nfour\nfive\n');
    render(<CompareScreen locked={false} />);
    expect(screen.getByText('한쪽 파일 패널에서 "비교 대상으로 지정"한 뒤, 다른 패널에서 "…과 비교"를 고르세요.')).toBeTruthy();
    await compare('/home/demo/a.txt', '/home/demo/b.txt', 'text');
    await waitFor(() => expect(screen.getByTestId('compare-text-verdict').textContent).toBe('다른 곳 2곳'));
    expect(screen.getByTestId('compare-enc-0').textContent).toBe('UTF-8');
    expect(screen.getByTestId('compare-merge').querySelectorAll('.cm-editor')).toHaveLength(2);
    expect(screen.getByTestId('compare-mode-text').className).toContain('primary');
  });

  it('내용이 같으면 같다고 알린다', async () => {
    await write('/home/demo/a.txt', 'same\n');
    await write('/home/demo/b.txt', 'same\n');
    render(<CompareScreen locked={false} />);
    await compare('/home/demo/a.txt', '/home/demo/b.txt', 'text');
    await waitFor(() => expect(screen.getByTestId('compare-text-verdict').textContent).toBe('두 파일의 내용이 같습니다'));
  });

  it('공백 차이 무시를 켜면 공백만 다른 줄은 다른 곳으로 세지 않는다', async () => {
    await write('/home/demo/a.txt', 'a = 1\nb\n');
    await write('/home/demo/b.txt', 'a  =  1\nb\n');
    render(<CompareScreen locked={false} />);
    await compare('/home/demo/a.txt', '/home/demo/b.txt', 'text');
    await waitFor(() => expect(screen.getByTestId('compare-text-verdict').textContent).toBe('다른 곳 1곳'));
    fireEvent.click(screen.getByTestId('compare-ignore-ws'));
    await waitFor(() => expect(screen.getByTestId('compare-text-verdict').textContent).toBe('두 파일의 내용이 같습니다'));
  });

  it('글 파일이 아니면 거절하고 binary 로 비교하라고 안내한다 — 버튼을 누르면 binary 비교로', async () => {
    await write('/home/demo/a.txt', 'text\n');
    render(<CompareScreen locked={false} />);
    await compare('/home/demo/a.txt', '/home/demo/shot.png', 'text');
    const cover = await screen.findByTestId('compare-refused');
    expect(cover.textContent).toContain('shot.png 은(는) 글 파일이 아니라 text로 비교할 수 없습니다.');
    fireEvent.click(screen.getByTestId('compare-to-binary'));
    expect((await screen.findByTestId('compare-binary-verdict')).textContent).toBe('두 파일이 다릅니다');
    expect(screen.getByTestId('compare-mode-binary').className).toContain('primary');
  });

  it('10MB 를 넘는 파일은 text 로 비교하지 않는다', async () => {
    await write('/home/demo/a.txt', 'text\n');
    const b = getBackend();
    // 가짜 트리에 큰 파일을 만든다(크기만 크다).
    const real = b.invoke.bind(b);
    vi.spyOn(b, 'invoke').mockImplementation((async (ch: string, args?: unknown[]) =>
      ch === 'compare.text' ? { refused: 'tooLarge', side: 'b', limit: 10 * 1024 * 1024 } : real(ch, args)) as typeof b.invoke);
    render(<CompareScreen locked={false} />);
    await compare('/home/demo/a.txt', '/home/demo/big.txt', 'text');
    expect((await screen.findByTestId('compare-refused')).textContent).toContain('big.txt 은(는) 10MB를 넘어 text로 비교할 수 없습니다.');
  });
});

describe('비교 창 · binary', () => {
  it('같은 파일은 크기·앞뒤·checksum 이 모두 같다', async () => {
    await write('/home/demo/a.bin', 'abcdef');
    await write('/home/demo/b.bin', 'abcdef');
    render(<CompareScreen locked={false} />);
    await compare('/home/demo/a.bin', '/home/demo/b.bin', 'binary');
    expect((await screen.findByTestId('compare-binary-verdict')).textContent).toBe('두 파일이 같습니다');
    expect(screen.getByTestId('compare-sum-a').textContent).toMatch(/^[0-9a-f]{64}$/);
    expect(screen.getByTestId('compare-binary').querySelectorAll('td.bad')).toHaveLength(0);
  });

  it('앞에서 이미 다르면 checksum 을 계산하지 않고, [계산]을 누르면 계산한다', async () => {
    await write('/home/demo/a.bin', 'abcdef');
    await write('/home/demo/b.bin', 'abcxef');
    render(<CompareScreen locked={false} />);
    await compare('/home/demo/a.bin', '/home/demo/b.bin', 'binary');
    expect((await screen.findByTestId('compare-binary-verdict')).textContent).toBe('두 파일이 다릅니다');
    expect(screen.getByText('계산하지 않음 — 앞에서 이미 다릅니다')).toBeTruthy();
    // 처음 다른 자리(3번째 바이트)와 16진수 보기
    expect(screen.getAllByText(/처음 다른 자리 0x3 \(왼쪽\) \/ 0x3 \(오른쪽\)/).length).toBeGreaterThan(0);
    expect(screen.getByTestId('compare-binary').querySelectorAll('.cmp-hex .d').length).toBeGreaterThan(0);
    fireEvent.click(screen.getByTestId('compare-sum-run'));
    await waitFor(() => expect(screen.getByTestId('compare-sum-a').textContent).toMatch(/^[0-9a-f]{64}$/));
    expect(screen.getByTestId('compare-binary-verdict').textContent).toBe('두 파일이 다릅니다');
  });

  it('보관함이 잠기면 내용을 가린다', async () => {
    await write('/home/demo/a.bin', 'abc');
    const { rerender } = render(<CompareScreen locked={false} />);
    await compare('/home/demo/a.bin', '/home/demo/a.bin', 'binary');
    await screen.findByTestId('compare-binary');
    rerender(<CompareScreen locked />);
    expect(screen.getByTestId('compare-locked')).toBeTruthy();
    // 내용은 감춰 둔다(풀렸을 때 다시 읽지 않게 지우지는 않는다). 머리 줄의 경로·서버 이름도 가린다.
    expect((screen.getByTestId('compare-binary').closest('.cmp-layer') as HTMLElement).hidden).toBe(true);
    expect((document.querySelector('.cmp-head') as HTMLElement).style.visibility).toBe('hidden');
  });
});

describe('비교 창 · 폴더', () => {
  async function seed(): Promise<void> {
    const b = getBackend();
    // 폴더는 세션이 있어야 만들 수 있다 — 세션 하나를 열어 만들고, 비교는 예시 세션 id 로 한다(같은 가짜 트리).
    const info = await b.invoke<SessionInfo>('session.open', [{ adhoc: { host: '10.0.0.5', protocol: 'ssh', username: 'demo' } }]);
    await new Promise((r) => setTimeout(r, 50));
    for (const d of ['/home/demo/da', '/home/demo/da/sub', '/home/demo/db', '/home/demo/db/sub']) await b.invoke('sftp.mkdir', [info.id, d]);
    await write('/home/demo/da/same.txt', 'same\n');
    await write('/home/demo/db/same.txt', 'same\n');
    await write('/home/demo/da/sub/changed.conf', 'a = 1\n');
    await write('/home/demo/db/sub/changed.conf', 'a = 2\n');
    await write('/home/demo/da/left.txt', 'left\n');
    await write('/home/demo/db/sub/right.txt', 'right\n');
  }
  const names = () => screen.getAllByTestId('compare-row').map((r) => r.querySelector('.name')?.textContent);

  it('요약과 다른 것만 보인다 — 끄면 같은 것도', async () => {
    await seed();
    render(<CompareScreen locked={false} />);
    await compare('/home/demo/da', '/home/demo/db', 'text', true);
    expect((await screen.findByTestId('compare-tree-verdict')).textContent).toBe('다름 1 · 왼쪽에만 1 · 오른쪽에만 1 · 같음 1');
    expect(names()).toEqual(['left.txt', 'sub', 'changed.conf', 'right.txt']);
    fireEvent.click(screen.getByTestId('compare-only-diff'));
    expect(names()).toEqual(['left.txt', 'same.txt', 'sub', 'changed.conf', 'right.txt']);
    // 폴더 비교에서는 방식을 바꾸는 버튼이 꺼져 있다.
    expect((screen.getByTestId('compare-mode-binary') as HTMLButtonElement).disabled).toBe(true);
  });

  it('다른 파일을 두 번 누르면 그 파일의 비교가 열리고, [폴더 비교로]로 돌아온다', async () => {
    await seed();
    render(<CompareScreen locked={false} />);
    await compare('/home/demo/da', '/home/demo/db', 'text', true);
    await screen.findByTestId('compare-tree');
    const row = screen.getAllByTestId('compare-row').find((r) => r.textContent?.includes('changed.conf')) as HTMLElement;
    fireEvent.doubleClick(row);
    await waitFor(() => expect(screen.getByTestId('compare-text-verdict').textContent).toBe('다른 곳 1곳'));
    expect(screen.getAllByText('/home/demo/da/sub/changed.conf').length).toBeGreaterThan(0);
    fireEvent.click(screen.getByTestId('compare-back'));
    expect(await screen.findByTestId('compare-tree')).toBeTruthy();
    expect(screen.queryByTestId('compare-back')).toBeNull();
  });

  it('한쪽에만 있는 파일은 두 번 눌러도 열리지 않는다', async () => {
    await seed();
    render(<CompareScreen locked={false} />);
    await compare('/home/demo/da', '/home/demo/db', 'binary', true);
    await screen.findByTestId('compare-tree');
    fireEvent.doubleClick(screen.getAllByTestId('compare-row').find((r) => r.textContent?.includes('left.txt')) as HTMLElement);
    expect(screen.getByTestId('compare-tree')).toBeTruthy();
    expect(screen.queryByTestId('compare-back')).toBeNull();
  });

  it('두 폴더가 같으면 같다고 알린다', async () => {
    await seed();
    render(<CompareScreen locked={false} />);
    await compare('/home/demo/da/sub', '/home/demo/da/sub', 'binary', true);
    expect((await screen.findByTestId('compare-tree-verdict')).textContent).toBe('두 폴더가 같습니다');
  });

  it('상한에 걸려 다 훑지 못했으면 알린다', async () => {
    await seed();
    (globalThis as Record<string, unknown>).__dtFakeTreeMax = 2;
    try {
      render(<CompareScreen locked={false} />);
      await compare('/home/demo/da', '/home/demo/db', 'text', true);
      expect(await screen.findByTestId('compare-truncated')).toBeTruthy();
    } finally {
      delete (globalThis as Record<string, unknown>).__dtFakeTreeMax;
    }
  });
});

describe('파일 패널 · 비교 대상 지정', () => {
  async function openSession(): Promise<SessionInfo> {
    const b = getBackend();
    const info = await b.invoke<SessionInfo>('session.open', [{ adhoc: { host: '10.0.0.5', protocol: 'ssh', username: 'demo' } }]);
    await new Promise((r) => setTimeout(r, 50));
    const connected: SessionInfo = { ...info, state: 'connected', connectedAt: Date.now(), canSftp: true };
    useWorkspace.getState().openInNewTab(connected);
    useApp.setState({ store: await b.invoke('store.get') });
    return connected;
  }
  const rowOf = (name: string) => screen.getAllByRole('option').find((r) => r.querySelector('.name')?.textContent?.trim() === name) as HTMLElement;
  const menuOf = (name: string): MenuItem[] => {
    fireEvent.contextMenu(rowOf(name));
    return useUi.getState().menu?.items ?? [];
  };
  const item = (items: MenuItem[], label: string) => items.find((x) => x.label === label);

  it('지정하면 그 줄과 패널 아래에 표시가 붙고, ✕ 로 푼다', async () => {
    await openSession();
    render(<SftpPanel />);
    await screen.findAllByRole('option');
    const items = menuOf('app.conf');
    expect(item(items, '편집')).toBeTruthy();
    expect(item(items, '지정한 것과 비교 (먼저 비교 대상을 지정)')?.disabled).toBe(true);
    act(() => item(items, '비교 대상으로 지정')?.onSelect?.());
    expect(rowOf('app.conf').className).toContain('cmp-marked');
    expect(screen.getByTestId('compare-mark').textContent).toContain('비교 대상: app.conf');
    fireEvent.click(screen.getByLabelText('비교 대상 지정 풀기'));
    expect(screen.queryByTestId('compare-mark')).toBeNull();
    expect(rowOf('app.conf').className).not.toContain('cmp-marked');
  });

  it('지정한 뒤 다른 파일에서 비교를 고르면 방식을 묻고 비교 창을 연다', async () => {
    const s = await openSession();
    const b = getBackend();
    const spy = vi.spyOn(b, 'invoke');
    render(<SftpPanel />);
    await screen.findAllByRole('option');
    act(() => item(menuOf('app.conf'), '비교 대상으로 지정')?.onSelect?.());
    // 자기 자신과는 비교할 수 없고, 종류(파일·폴더)가 다르면 비교할 수 없다.
    expect(item(menuOf('app.conf'), "'app.conf' 과(와) 비교...")?.disabled).toBe(true);
    expect(item(menuOf('logs'), "'app.conf' 과(와) 비교...")?.disabled).toBe(true);
    const ask = vi.fn(async () => 'yes' as const);
    useUi.setState({ ask } as never);
    const with_ = item(menuOf('big.txt'), "'app.conf' 과(와) 비교...");
    expect(with_?.disabled).toBeFalsy();
    await act(async () => {
      with_?.onSelect?.();
    });
    await waitFor(() => expect(spy.mock.calls.some(([ch]) => ch === 'compare.open')).toBe(true));
    expect((ask.mock.calls[0] as unknown as [{ okText: string; noText: string }])[0]).toMatchObject({ okText: 'text', noText: 'binary' });
    const args = spy.mock.calls.find(([ch]) => ch === 'compare.open')?.[1] as [{ a: unknown; b: unknown; mode: string; isDir: boolean }];
    expect(args[0]).toEqual({ a: { sessionId: s.id, path: '/home/demo/app.conf' }, b: { sessionId: s.id, path: '/home/demo/big.txt' }, mode: 'text', isDir: false });
  });

  it('글 파일이 아닌 것과는 text 를 고를 수 없고 binary 로 안내한다', async () => {
    await openSession();
    const b = getBackend();
    const spy = vi.spyOn(b, 'invoke');
    render(<SftpPanel />);
    await screen.findAllByRole('option');
    act(() => item(menuOf('app.conf'), '비교 대상으로 지정')?.onSelect?.());
    const confirm = vi.fn(async () => true);
    const ask = vi.fn(async () => 'yes' as const);
    useUi.setState({ confirm, ask } as never);
    await act(async () => {
      item(menuOf('shot.png'), "'app.conf' 과(와) 비교...")?.onSelect?.();
    });
    await waitFor(() => expect(spy.mock.calls.some(([ch]) => ch === 'compare.open')).toBe(true));
    expect(ask).not.toHaveBeenCalled();
    expect((confirm.mock.calls[0] as unknown as [{ detail: string; okText: string }])[0]).toMatchObject({
      detail: '글 파일이 아닌 것이 있어 text로 비교할 수 없습니다. binary로 비교하세요.',
      okText: 'binary로 비교',
    });
    const args = spy.mock.calls.find(([ch]) => ch === 'compare.open')?.[1] as [{ mode: string }];
    expect(args[0].mode).toBe('binary');
  });

  it('편집을 고르면 편집 창에 그 파일을 넘긴다', async () => {
    const s = await openSession();
    render(<SftpPanel />);
    await screen.findAllByRole('option');
    await act(async () => {
      item(menuOf('app.conf'), '편집')?.onSelect?.();
    });
    const taken = await getBackend().invoke<{ sessionId: string; path: string; name: string }[]>('editor.take');
    expect(taken).toMatchObject([{ sessionId: s.id, path: '/home/demo/app.conf', name: 'app.conf' }]);
  });
});

// 편집 창 (spec/behavior/editor.md, spec/ui/editor.md): 열기·고치기·저장·충돌·인코딩·다른 이름으로·닫기·잠금.
// 파일은 가짜 백엔드의 예시 트리(세션 id demo-* 는 열린 세션 없이 예시 서버를 가리킨다).
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { EditorView } from '@codemirror/view';
import { setBackend, getBackend } from '../ipc/backend';
import { createFakeBackend } from '../ipc/fakeBackend';
import { useUi, type MenuItem } from '../state/ui';
import { useApp } from '../state/app';
import { EditorScreen } from './EditorWindow';

// jsdom 에는 글자 위치를 재는 함수가 없다 — CodeMirror 가 화면을 잴 때 부른다.
Range.prototype.getClientRects ??= () => [] as unknown as DOMRectList;
Range.prototype.getBoundingClientRect ??= () => ({ x: 0, y: 0, width: 0, height: 0, top: 0, left: 0, right: 0, bottom: 0, toJSON: () => ({}) });

const CONF = '/home/demo/app.conf';
const ref = (path: string, sessionId = 'demo-a') => ({ sessionId, path });
const original = useUi.getState();

function view(): EditorView {
  const v = EditorView.findFromDOM(screen.getByTestId('editor-host').querySelector('.cm-editor') as HTMLElement);
  if (!v) throw new Error('편집 칸이 없습니다');
  return v;
}
const docText = () => view().state.doc.toString();
function type(text: string, at = 0): void {
  act(() => view().dispatch({ changes: { from: at, insert: text } }));
}
/** 파일을 열고 내용이 편집 칸에 들어올 때까지 기다린다. */
async function openFile(path: string, sessionId = 'demo-a'): Promise<void> {
  await act(async () => {
    await getBackend().invoke('editor.open', [ref(path, sessionId)]);
  });
  await waitFor(() => expect(screen.getByTestId('editor-encoding')).toBeTruthy());
}
const saved = async (path: string) => (await getBackend().invoke<{ file: { text: string } }>('edit.open', [ref(path), ''])).file.text;
const menuItems = () => useUi.getState().menu?.items ?? [];
/** 상태 줄의 인코딩 메뉴에서 "이 인코딩으로 저장" 쪽의 항목을 고른다. */
function pickSaveEncoding(name: string): void {
  fireEvent.click(screen.getByTestId('editor-encoding'));
  const items = menuItems();
  const from = items.findIndex((x: MenuItem) => x.separator);
  const item = items.slice(from).find((x: MenuItem) => x.label?.trim().endsWith(name));
  act(() => item?.onSelect?.());
}

beforeEach(() => {
  setBackend(createFakeBackend());
  useUi.setState({ dialogs: [], menu: null });
  useApp.setState({ toasts: [] });
});

afterEach(() => {
  cleanup();
  useUi.setState({ confirm: original.confirm, ask: original.ask, prompt: original.prompt });
  delete (globalThis as Record<string, unknown>).__dtFakeEditorFiles;
});

describe('편집 창 · 열기', () => {
  it('파일을 열면 탭·내용·상태 줄(인코딩·줄 끝·언어)이 보인다', async () => {
    render(<EditorScreen locked={false} />);
    expect(screen.getByText('파일 패널에서 파일을 우클릭해 "편집"을 고르세요.')).toBeTruthy();
    await openFile(CONF);
    expect(screen.getAllByTestId('editor-tab').map((x) => x.textContent)).toEqual(['app.conf']);
    expect(docText()).toBe('port = 8080\nname = demo\n');
    expect(screen.getByTestId('editor-encoding').textContent).toBe('UTF-8');
    expect(screen.getByTestId('editor-eol').textContent).toBe('LF');
    expect(screen.getByTestId('editor-lang').textContent).not.toBe('');
    expect(screen.queryByTestId('editor-dirty')).toBeNull();
  });

  it('같은 파일을 다시 열면 탭을 늘리지 않고, 다른 파일은 새 탭으로', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    await openFile(CONF);
    expect(screen.getAllByTestId('editor-tab')).toHaveLength(1);
    await getBackend().invoke('edit.save', [ref('/home/demo/run.sh'), { text: '#!/bin/sh\necho hi\n', encoding: 'utf-8', eol: 'lf' }]);
    await openFile('/home/demo/run.sh');
    await waitFor(() => expect(docText()).toContain('echo hi'));
    expect(screen.getAllByTestId('editor-tab').map((x) => x.textContent)).toEqual(['app.conf', 'run.sh']);
    await waitFor(() => expect(screen.getByTestId('editor-lang').textContent).toBe('Shell'));
    // 앞 탭으로 돌아가면 그 파일의 내용이 다시 보인다.
    fireEvent.click(screen.getAllByTestId('editor-tab')[0]);
    await waitFor(() => expect(docText()).toContain('port = 8080'));
  });

  it('열 수 없는 파일은 까닭과 [다시 시도]를 보인다', async () => {
    (globalThis as Record<string, unknown>).__dtFakeEditorFiles = [ref('/home/demo/shot.png')];
    render(<EditorScreen locked={false} />);
    const cover = await screen.findByTestId('editor-error');
    expect(cover.textContent).toContain('글 파일이 아닙니다');
    expect(screen.getByText('다시 시도')).toBeTruthy();
    expect((screen.getByTestId('editor-save') as HTMLButtonElement).disabled).toBe(true);
  });

  it('보관함이 잠기면 내용을 가린다', async () => {
    const { rerender } = render(<EditorScreen locked={false} />);
    await openFile(CONF);
    rerender(<EditorScreen locked />);
    expect(screen.getByTestId('editor-locked')).toBeTruthy();
    expect(screen.getByTestId('editor-host').style.visibility).toBe('hidden');
  });
});

describe('편집 창 · 저장', () => {
  it('고치면 탭에 점이 붙고, 저장하면 서버 파일이 바뀌고 점이 사라진다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    type('# edited\n');
    expect(screen.getByTestId('editor-dirty')).toBeTruthy();
    fireEvent.click(screen.getByTestId('editor-save'));
    await waitFor(() => expect(screen.queryByTestId('editor-dirty')).toBeNull());
    expect(await saved(CONF)).toBe('# edited\nport = 8080\nname = demo\n');
    expect(useApp.getState().toasts.some((x) => x.text === 'app.conf 저장했습니다')).toBe(true);
  });

  it('고친 것을 되돌려 저장된 내용과 같아지면 점이 사라진다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    type('x');
    expect(screen.getByTestId('editor-dirty')).toBeTruthy();
    act(() => view().dispatch({ changes: { from: 0, to: 1 } }));
    expect(screen.queryByTestId('editor-dirty')).toBeNull();
  });

  it('연 뒤에 다른 곳에서 바뀐 파일은 덮어쓸지 묻고, [다시 불러오기]는 바뀐 내용을 읽는다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    await getBackend().invoke('edit.save', [ref(CONF), { text: 'port = 9090\n', encoding: 'utf-8', eol: 'lf' }]);
    const ask = vi.fn(async () => 'no' as const);
    useUi.setState({ ask } as never);
    type('mine\n');
    fireEvent.click(screen.getByTestId('editor-save'));
    await waitFor(() => expect(ask).toHaveBeenCalledTimes(1));
    expect((ask.mock.calls[0] as unknown as [{ title: string }])[0].title).toBe('파일이 바뀌었습니다');
    await waitFor(() => expect(docText()).toBe('port = 9090\n'));
    expect(screen.queryByTestId('editor-dirty')).toBeNull();
  });

  it('[덮어쓰기]는 내 내용으로 저장한다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    await getBackend().invoke('edit.save', [ref(CONF), { text: 'port = 9090\n', encoding: 'utf-8', eol: 'lf' }]);
    useUi.setState({ ask: vi.fn(async () => 'yes' as const) } as never);
    type('mine\n');
    fireEvent.click(screen.getByTestId('editor-save'));
    await waitFor(() => expect(screen.queryByTestId('editor-dirty')).toBeNull());
    expect(await saved(CONF)).toBe('mine\nport = 8080\nname = demo\n');
  });

  it('그 인코딩으로 쓸 수 없는 글자가 있으면 저장하지 않고 줄·글자를 알린다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    type('한글\n', docText().length);
    pickSaveEncoding('Latin-1');
    expect(screen.getByTestId('editor-encoding').textContent).toBe('Latin-1');
    const confirm = vi.fn(async () => true);
    useUi.setState({ confirm } as never);
    fireEvent.click(screen.getByTestId('editor-save'));
    await waitFor(() => expect(confirm).toHaveBeenCalledTimes(1));
    const opts = (confirm.mock.calls[0] as unknown as [{ title: string; body: string }])[0];
    expect(opts.title).toBe('이 인코딩으로 저장할 수 없습니다');
    expect(opts.body).toContain('3번째 줄');
    expect(opts.body).toContain('"한"');
    expect(await saved(CONF)).toBe('port = 8080\nname = demo\n');
    expect(screen.getByTestId('editor-dirty')).toBeTruthy();
  });

  it('줄 끝을 CRLF 로 바꾸면 저장할 것이 생기고, 그 줄 끝으로 저장한다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    fireEvent.click(screen.getByTestId('editor-eol'));
    act(() => menuItems().find((x: MenuItem) => x.label?.includes('CRLF'))?.onSelect?.());
    expect(screen.getByTestId('editor-eol').textContent).toBe('CRLF');
    expect(screen.getByTestId('editor-dirty')).toBeTruthy();
    fireEvent.click(screen.getByTestId('editor-save'));
    await waitFor(() => expect(screen.queryByTestId('editor-dirty')).toBeNull());
    const again = await getBackend().invoke<{ file: { eol: string } }>('edit.open', [ref(CONF), '']);
    expect(again.file.eol).toBe('crlf');
  });

  it('운영 서버의 파일은 처음 저장할 때 한 번 묻는다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF, 'demo-prod');
    const confirm = vi.fn(async () => false);
    useUi.setState({ confirm } as never);
    type('a');
    fireEvent.click(screen.getByTestId('editor-save'));
    await waitFor(() => expect(confirm).toHaveBeenCalledTimes(1));
    expect((confirm.mock.calls[0] as unknown as [{ title: string }])[0].title).toBe('운영 서버');
    expect(screen.getByTestId('editor-dirty')).toBeTruthy(); // 취소했으므로 저장하지 않았다
    confirm.mockImplementation(async () => true);
    fireEvent.click(screen.getByTestId('editor-save'));
    await waitFor(() => expect(screen.queryByTestId('editor-dirty')).toBeNull());
    type('b');
    fireEvent.click(screen.getByTestId('editor-save'));
    await waitFor(() => expect(screen.queryByTestId('editor-dirty')).toBeNull());
    expect(confirm).toHaveBeenCalledTimes(2); // 승인한 뒤로는 다시 묻지 않는다
  });
});

describe('편집 창 · 다른 이름으로 저장', () => {
  const pickRemote = () => act(() => menuItems().find((x: MenuItem) => x.label === '같은 서버의 다른 경로로...')?.onSelect?.());

  it('같은 서버의 다른 경로로 저장하면 탭이 새 파일을 가리킨다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    useUi.setState({ prompt: vi.fn(async () => '/home/demo/app-copy.conf') } as never);
    type('# copy\n');
    fireEvent.click(screen.getByTestId('editor-saveas'));
    expect(menuItems().map((x: MenuItem) => x.label)).toEqual(['같은 서버의 다른 경로로...', '이 PC에 사본 저장...']);
    pickRemote();
    await waitFor(() => expect(screen.getByTestId('editor-tab').textContent).toBe('app-copy.conf'));
    expect(await saved('/home/demo/app-copy.conf')).toBe('# copy\nport = 8080\nname = demo\n');
    expect(await saved(CONF)).toBe('port = 8080\nname = demo\n');
    expect(screen.queryByTestId('editor-dirty')).toBeNull();
  });

  it('이미 있는 경로면 덮어쓸지 묻고, 취소하면 그대로 둔다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    const confirm = vi.fn(async () => false);
    useUi.setState({ prompt: vi.fn(async () => '/home/demo/big.txt'), confirm } as never);
    fireEvent.click(screen.getByTestId('editor-saveas'));
    pickRemote();
    await waitFor(() => expect(confirm).toHaveBeenCalledTimes(1));
    expect((confirm.mock.calls[0] as unknown as [{ body: string }])[0].body).toBe('/home/demo/big.txt 가 이미 있습니다. 덮어쓸까요?');
    expect(screen.getByTestId('editor-tab').textContent).toBe('app.conf');
    expect(await saved('/home/demo/big.txt')).toBe('x'.repeat(64));
  });

  it('이 PC 에 사본을 저장하면 탭은 원래 파일을 그대로 가리킨다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    fireEvent.click(screen.getByTestId('editor-saveas'));
    act(() => menuItems().find((x: MenuItem) => x.label === '이 PC에 사본 저장...')?.onSelect?.());
    await waitFor(() => expect(useApp.getState().toasts.some((x) => x.text.startsWith('사본을 저장했습니다'))).toBe(true));
    expect(screen.getByTestId('editor-tab').textContent).toBe('app.conf');
  });
});

describe('편집 창 · 닫기·인코딩 다시 열기', () => {
  it('저장하지 않은 탭을 닫으면 묻는다: 취소는 그대로, 저장 안 함은 닫는다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    type('x');
    const ask = vi.fn(async (): Promise<'yes' | 'no' | null> => null);
    useUi.setState({ ask } as never);
    const close = () => fireEvent.click(screen.getByTestId('editor-tab').querySelector('button') as HTMLElement);
    close();
    await waitFor(() => expect(ask).toHaveBeenCalledTimes(1));
    expect(screen.getAllByTestId('editor-tab')).toHaveLength(1);
    ask.mockImplementation(async () => 'no');
    close();
    await waitFor(() => expect(screen.queryByTestId('editor-tab')).toBeNull());
    expect(await saved(CONF)).toBe('port = 8080\nname = demo\n');
  });

  it('고치지 않은 탭은 묻지 않고 닫는다', async () => {
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    const ask = vi.fn(async () => null);
    useUi.setState({ ask } as never);
    fireEvent.click(screen.getByTestId('editor-tab').querySelector('button') as HTMLElement);
    await waitFor(() => expect(screen.queryByTestId('editor-tab')).toBeNull());
    expect(ask).not.toHaveBeenCalled();
  });

  it('다른 인코딩으로 다시 열면 그 인코딩으로 읽는다 — 고친 내용이 있으면 먼저 묻는다', async () => {
    const b = getBackend();
    const spy = vi.spyOn(b, 'invoke');
    render(<EditorScreen locked={false} />);
    await openFile(CONF);
    type('x');
    const confirm = vi.fn(async () => true);
    useUi.setState({ confirm } as never);
    fireEvent.click(screen.getByTestId('editor-encoding'));
    const item = menuItems().find((x: MenuItem) => x.label?.trim().endsWith('CP949 (EUC-KR)'));
    await act(async () => {
      item?.onSelect?.();
    });
    await waitFor(() => expect(screen.getByTestId('editor-encoding').textContent).toBe('CP949 (EUC-KR)'));
    expect(confirm).toHaveBeenCalledTimes(1);
    expect(spy.mock.calls.some(([ch, args]) => ch === 'edit.open' && (args as unknown[])[1] === 'cp949')).toBe(true);
    expect(docText()).toBe('port = 8080\nname = demo\n'); // 다시 읽었으므로 고친 내용은 없다
    expect(screen.queryByTestId('editor-dirty')).toBeNull();
  });

  it('읽을 수 없는 글자가 있으면 인코딩을 바꿔 보라는 띠를 보인다', async () => {
    await getBackend().invoke('edit.save', [ref('/home/demo/broken.txt'), { text: 'a�b\n', encoding: 'utf-8', eol: 'lf' }]);
    render(<EditorScreen locked={false} />);
    await openFile('/home/demo/broken.txt');
    expect(screen.getByTestId('editor-bad').textContent).toContain('UTF-8(으)로 읽을 수 없는 글자가 있습니다');
  });
});

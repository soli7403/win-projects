// 설정의 "AI 연결" 구역과 창 머리글의 "AI 에 보이는 중" 표시 (D219).
// 근거: spec/ui/settings.md §9a, spec/ui/panes.md §2.9, spec/behavior/mcp.md.
import { beforeEach, describe, expect, it } from 'vitest';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { setBackend, type Backend } from '../ipc/backend';
import { createFakeBackend } from '../ipc/fakeBackend';
import { useApp } from '../state/app';
import { useUi } from '../state/ui';
import { useMcp, isShared, subscribeMcpEvents, shareSession, configureMcp } from '../state/mcp';
import { DEFAULT_SETTINGS } from '../lib/defaults';
import type { SessionInfo, Store } from '../ipc/types';
import { Settings } from './Settings';
import { PaneAiBadge } from './Panes';

let backend: Backend;
let off: () => void = () => undefined;

beforeEach(() => {
  off();
  backend = createFakeBackend();
  setBackend(backend);
  useMcp.setState({ enabled: false, listening: false, allSessions: false, shared: [] });
  useUi.setState({ dialogs: [] });
  useApp.setState({ toasts: [], store: { version: 1, groups: [], hosts: [], snippets: [], knownHosts: [], settings: { ...DEFAULT_SETTINGS } } as Store });
  off = subscribeMcpEvents();
});

function openAi() {
  useUi.setState({ settings: { open: true, section: 'ai' } });
  render(<Settings />);
}

async function openSession(): Promise<SessionInfo> {
  return backend.invoke<SessionInfo>('session.open', [{ adhoc: { host: 'web01.example.com', protocol: 'ssh', username: 'ops' } }]);
}

describe('설정 > AI 연결 (D219)', () => {
  it('구역 목록에 "로그" 다음으로 "AI 연결"이 있다 (12개)', async () => {
    openAi();
    const names = within(screen.getByRole('navigation')).getAllByRole('button').map((b) => b.textContent);
    expect(names).toEqual(['화면', '입력', '단축키', '출력 규칙', '파일 전송', '연결', '로그', 'AI 연결', 'git 동기화', '보안', '백업', '정보']);
    await screen.findByText('AI 연결 사용');
  });

  it('처음에는 꺼져 있고 등록 명령이 없다. 켜면 듣는 주소와 등록 명령이 나온다', async () => {
    openAi();
    const toggle = await screen.findByRole('switch', { name: 'AI 연결 사용' });
    expect(toggle.getAttribute('aria-checked')).toBe('false');
    expect(screen.getByRole('status').textContent).toBe('꺼져 있습니다.');
    expect(screen.queryByLabelText('AI 도구에 등록하는 명령')).toBeNull();
    // 꺼져 있으면 "모든 세션 보이기"는 누를 수 없다
    fireEvent.click(screen.getByRole('switch', { name: '모든 세션을 AI 에 보이기' }));
    expect(useMcp.getState().allSessions).toBe(false);

    fireEvent.click(toggle);
    await waitFor(() => expect(screen.getByRole('status').textContent).toBe('듣는 중: 127.0.0.1:47821'));
    const cmd = screen.getByLabelText('AI 도구에 등록하는 명령') as HTMLTextAreaElement;
    expect(cmd.value).toMatch(/^claude mcp add --transport http --scope user dariterm http:\/\/127\.0\.0\.1:47821\/mcp --header "Authorization: Bearer [0-9a-f]{64}"$/);
    expect(useMcp.getState().listening).toBe(true);
  });

  it('포트를 바꾸면 명령의 주소가 바뀌고, 토큰은 물은 뒤에 다시 만든다', async () => {
    openAi();
    fireEvent.click(await screen.findByRole('switch', { name: 'AI 연결 사용' }));
    const cmd = (await screen.findByLabelText('AI 도구에 등록하는 명령')) as HTMLTextAreaElement;
    const before = cmd.value;
    const port = screen.getByLabelText('포트') as HTMLInputElement;
    fireEvent.change(port, { target: { value: '50001' } });
    fireEvent.blur(port);
    await waitFor(() => expect(cmd.value).toContain('http://127.0.0.1:50001/mcp'));

    fireEvent.click(screen.getByRole('button', { name: /토큰 다시 만들기/ }));
    await waitFor(() => expect(useUi.getState().dialogs).toHaveLength(1));
    const dialog = useUi.getState().dialogs[0] as { resolve: (v: boolean) => void };
    // 취소하면 그대로
    dialog.resolve(false);
    useUi.setState({ dialogs: [] });
    await new Promise((r) => setTimeout(r, 0));
    expect(cmd.value.split('Bearer ')[1]).toBe(before.split('Bearer ')[1]);
    // 확인하면 토큰이 바뀐다
    fireEvent.click(screen.getByRole('button', { name: /토큰 다시 만들기/ }));
    await waitFor(() => expect(useUi.getState().dialogs).toHaveLength(1));
    (useUi.getState().dialogs[0] as { resolve: (v: boolean) => void }).resolve(true);
    await waitFor(() => expect(cmd.value.split('Bearer ')[1]).not.toBe(before.split('Bearer ')[1]));
  });

  it('[명령 복사]는 등록 명령을 클립보드에 넣고 알린다', async () => {
    const calls: unknown[][] = [];
    const realInvoke = backend.invoke.bind(backend);
    backend.invoke = ((channel: string, args?: unknown[]) => {
      if (channel === 'clip.writeText') calls.push(args ?? []);
      return realInvoke(channel, args);
    }) as Backend['invoke'];
    openAi();
    fireEvent.click(await screen.findByRole('switch', { name: 'AI 연결 사용' }));
    fireEvent.click(await screen.findByRole('button', { name: /명령 복사/ }));
    await waitFor(() => expect(calls).toHaveLength(1));
    expect(String(calls[0][0])).toContain('claude mcp add --transport http');
    await waitFor(() => expect(useApp.getState().toasts.some((x) => x.text === '등록 명령을 복사했습니다')).toBe(true));
  });

  it('도구를 고르면 그 도구의 등록 내용·도움말·복사 단추로 바뀐다 (D221)', async () => {
    const calls: unknown[][] = [];
    const realInvoke = backend.invoke.bind(backend);
    backend.invoke = ((channel: string, args?: unknown[]) => {
      if (channel === 'clip.writeText') calls.push(args ?? []);
      return realInvoke(channel, args);
    }) as Backend['invoke'];
    openAi();
    fireEvent.click(await screen.findByRole('switch', { name: 'AI 연결 사용' }));
    const cmd = (await screen.findByLabelText('AI 도구에 등록하는 명령')) as HTMLTextAreaElement;
    const tools = within(screen.getByRole('group', { name: 'AI 도구' }));
    expect(tools.getAllByRole('button').map((b) => b.textContent)).toEqual(['Claude', 'Gemini', 'Codex']);
    // 처음은 Claude
    expect(tools.getByRole('button', { name: 'Claude' }).getAttribute('aria-pressed')).toBe('true');
    expect(cmd.value.startsWith('claude mcp add ')).toBe(true);
    screen.getByText(/claude CLI 가 DariTerm 을 씁니다/);
    const token = cmd.value.split('Bearer ')[1].replace('"', '');

    fireEvent.click(tools.getByRole('button', { name: 'Gemini' }));
    expect(cmd.value).toBe(`gemini mcp add --transport http --scope user dariterm http://127.0.0.1:47821/mcp --header "Authorization: Bearer ${token}"`);
    screen.getByText(/gemini CLI 가 DariTerm 을 씁니다/);
    fireEvent.click(screen.getByRole('button', { name: /명령 복사/ }));
    await waitFor(() => expect(calls).toHaveLength(1));
    expect(calls[0][0]).toBe(cmd.value);

    // Codex 는 명령이 아니라 config.toml 에 넣을 내용이다
    fireEvent.click(tools.getByRole('button', { name: 'Codex' }));
    expect(cmd.value).toBe(`[mcp_servers.dariterm]\nurl = "http://127.0.0.1:47821/mcp"\nhttp_headers = { "Authorization" = "Bearer ${token}" }`);
    screen.getByText(/\.codex\/config\.toml 끝에 붙여 넣으면/);
    expect(screen.queryByRole('button', { name: /명령 복사/ })).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: /설정 복사/ }));
    await waitFor(() => expect(calls).toHaveLength(2));
    expect(calls[1][0]).toBe(cmd.value);
    await waitFor(() => expect(useApp.getState().toasts.some((x) => x.text === '등록 설정을 복사했습니다')).toBe(true));
  });

  it('SSH 리버스 터널 줄은 켰을 때만 보이고, 포트를 따라 바뀌며, [줄 복사]로 복사한다 (D222)', async () => {
    const calls: unknown[][] = [];
    const realInvoke = backend.invoke.bind(backend);
    backend.invoke = ((channel: string, args?: unknown[]) => {
      if (channel === 'clip.writeText') calls.push(args ?? []);
      return realInvoke(channel, args);
    }) as Backend['invoke'];
    openAi();
    const toggle = await screen.findByRole('switch', { name: 'AI 연결 사용' });
    expect(screen.queryByLabelText('SSH 로 접속한 서버의 AI 도구에서 쓰기')).toBeNull();
    fireEvent.click(toggle);
    const line = (await screen.findByLabelText('SSH 로 접속한 서버의 AI 도구에서 쓰기')) as HTMLInputElement;
    expect(line.readOnly).toBe(true);
    expect(line.value).toBe('RemoteForward 47821 127.0.0.1:47821');
    screen.getByText(/이 PC 의 SSH 설정 파일\(~\/\.ssh\/config\)에서 그 서버의 Host 항목에 이 줄을 넣고/);

    const port = screen.getByLabelText('포트') as HTMLInputElement;
    fireEvent.change(port, { target: { value: '50001' } });
    fireEvent.blur(port);
    await waitFor(() => expect(line.value).toBe('RemoteForward 50001 127.0.0.1:50001'));

    fireEvent.click(screen.getByRole('button', { name: /줄 복사/ }));
    await waitFor(() => expect(calls).toHaveLength(1));
    expect(calls[0][0]).toBe('RemoteForward 50001 127.0.0.1:50001');
    await waitFor(() => expect(useApp.getState().toasts.some((x) => x.text === 'SSH 설정 줄을 복사했습니다')).toBe(true));
  });
});

describe('창 머리글의 "AI 에 보이는 중" 표시 (D219)', () => {
  it('켠 세션에만 나오고, 누르면 끈다. 세션을 닫으면 허용 표시도 사라진다', async () => {
    const info = await openSession();
    const other = await openSession();
    render(
      <>
        <PaneAiBadge info={info} />
        <div data-testid="other"><PaneAiBadge info={other} /></div>
      </>,
    );
    expect(screen.queryByTestId('pane-ai')).toBeNull();
    // AI 연결이 꺼져 있으면 세션을 켜도 보이지 않는다(듣는 중이 아니다)
    await shareSession(info.id, true);
    expect(isShared(useMcp.getState(), info.id)).toBe(false);
    expect(screen.queryByTestId('pane-ai')).toBeNull();

    await configureMcp({ enabled: true });
    await shareSession(info.id, true);
    const badge = await screen.findByTestId('pane-ai');
    expect(badge.getAttribute('title')).toBe('AI 에 보이는 중 — 누르면 끕니다');
    expect(within(screen.getByTestId('other')).queryByTestId('pane-ai')).toBeNull();
    fireEvent.click(badge);
    await waitFor(() => expect(screen.queryByTestId('pane-ai')).toBeNull());

    await shareSession(info.id, true);
    await screen.findByTestId('pane-ai');
    await backend.invoke('session.close', [info.id]);
    await waitFor(() => expect(useMcp.getState().shared).toEqual([]));
  });

  it('"모든 세션 보이기"면 모든 창에 나오고 누를 수 없다', async () => {
    const info = await openSession();
    render(<PaneAiBadge info={info} />);
    await configureMcp({ enabled: true, allSessions: true });
    const badge = (await screen.findByTestId('pane-ai')) as HTMLButtonElement;
    expect(badge.disabled).toBe(true);
    expect(badge.getAttribute('title')).toBe('AI 에 보이는 중 (모든 세션 보이기)');
    // 끄면 허용 표시가 모두 사라진다
    await configureMcp({ enabled: false });
    await waitFor(() => expect(screen.queryByTestId('pane-ai')).toBeNull());
  });
});

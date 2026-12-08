// AI 연결(MCP) — 사용 쪽 의견 반영 (D223~D228): 제어 수준, 환경별 기본 수준, 비밀값 가리기, 지난 출력 채워 넣기, 승인 창의 새 문구.
// 근거: spec/behavior/mcp.md §10, spec/ui/settings.md §9a, spec/ui/panes.md §2.9.
import { beforeEach, describe, expect, it } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import type { Terminal } from '@xterm/xterm';
import { setBackend, type Backend } from '../ipc/backend';
import { createFakeBackend } from '../ipc/fakeBackend';
import { useApp } from '../state/app';
import { useUi } from '../state/ui';
import { useWorkspace } from '../state/workspace';
import { useRequests, type UiRequest } from '../state/requests';
import { useMcp, levelOf, subscribeMcpEvents, controlSession, configureMcp, setScrollbackProvider, type McpStatus } from '../state/mcp';
import { DEFAULT_SETTINGS } from '../lib/defaults';
import type { SessionInfo, Store } from '../ipc/types';
import { Settings } from './Settings';
import { PaneAiBadge } from './Panes';
import { RequestDialogs } from './RequestDialogs';
import { scrollbackLines } from './TerminalView';

let backend: Backend;
let off: () => void = () => undefined;
let calls: [string, unknown[]][] = [];

beforeEach(() => {
  off();
  backend = createFakeBackend();
  const realInvoke = backend.invoke.bind(backend);
  calls = [];
  backend.invoke = ((channel: string, args?: unknown[]) => {
    calls.push([channel, args ?? []]);
    return realInvoke(channel, args);
  }) as Backend['invoke'];
  setBackend(backend);
  setScrollbackProvider(null);
  useMcp.setState({ enabled: false, listening: false, allSessions: false, shared: [], control: false, controlled: [], levels: {} });
  useUi.setState({ dialogs: [] });
  useRequests.setState({ queue: [] });
  useWorkspace.setState({ tabs: [], activeTabId: null, activeByGroup: [null, null], sessions: {}, writers: {} });
  useApp.setState({ toasts: [], store: { version: 1, groups: [], hosts: [], snippets: [], knownHosts: [], settings: { ...DEFAULT_SETTINGS } } as Store });
  off = subscribeMcpEvents();
});

async function openSession(): Promise<SessionInfo> {
  return backend.invoke<SessionInfo>('session.open', [{ adhoc: { host: 'web01.example.com', protocol: 'ssh', username: 'ops' } }]);
}

describe('세션의 AI 제어 수준 (D226)', () => {
  it('허용하면 환경의 기본 수준으로 시작하고, 수준을 주면 그 수준이 된다. 표시의 도움말에 수준이 보인다', async () => {
    await configureMcp({ enabled: true, control: true, envLevels: { none: 'type' } });
    const info = await openSession();
    await controlSession(info.id, true);
    await waitFor(() => expect(levelOf(useMcp.getState(), info.id)).toBe('type'));
    render(<PaneAiBadge info={info} />);
    expect(screen.getByTestId('pane-ai').getAttribute('title')).toContain('입력 줄에 쓰기만');

    await controlSession(info.id, true, 'query');
    await waitFor(() => expect(levelOf(useMcp.getState(), info.id)).toBe('query'));
    expect(screen.getByTestId('pane-ai').getAttribute('title')).toContain('조회 명령은 묻지 않고 실행');

    await controlSession(info.id, false);
    await waitFor(() => expect(levelOf(useMcp.getState(), info.id)).toBeUndefined());
  });

  it('설정: 환경별 기본 제어 수준은 제어를 켰을 때 보이고, 고르면 저장된다', async () => {
    useUi.setState({ settings: { open: true, section: 'ai' } });
    render(<Settings />);
    await screen.findByRole('switch', { name: 'AI 연결 사용' });
    expect(screen.queryByTestId('mcp-env-prod')).toBeNull();
    fireEvent.click(screen.getByRole('switch', { name: 'AI 연결 사용' }));
    await waitFor(() => expect(useMcp.getState().listening).toBe(true));
    expect(screen.queryByTestId('mcp-env-prod')).toBeNull();
    fireEvent.click(screen.getByRole('switch', { name: 'AI 가 세션을 다루게 허용' }));
    const select = (await screen.findByTestId('mcp-env-prod')) as HTMLSelectElement;
    expect(select.value).toBe('ask');
    fireEvent.change(select, { target: { value: 'type' } });
    await waitFor(async () => expect((await backend.invoke<McpStatus>('mcp.status')).envLevels?.prod).toBe('type'));
  });
});

describe('비밀값 가리기 설정 (D227)', () => {
  it('기본은 켜짐이고, 패턴은 칸을 벗어날 때 줄 단위로 저장된다. 읽을 수 없는 패턴을 알린다', async () => {
    await configureMcp({ enabled: true });
    useUi.setState({ settings: { open: true, section: 'ai' } });
    render(<Settings />);
    const mask = await screen.findByRole('switch', { name: 'AI 에 내주는 출력에서 비밀값 가리기' });
    expect(mask.getAttribute('aria-checked')).toBe('true');
    const box = screen.getByRole('textbox', { name: '더 가릴 패턴 (정규식, 한 줄에 하나)' });
    fireEvent.change(box, { target: { value: 'CUST-\\d{6}\n\n(\n' } });
    fireEvent.blur(box);
    await waitFor(async () => expect((await backend.invoke<McpStatus>('mcp.status')).maskPatterns).toEqual(['CUST-\\d{6}', '(']));
    expect((await screen.findByTestId('mcp-mask-bad')).textContent).toContain('(');
    fireEvent.click(mask);
    await waitFor(async () => expect((await backend.invoke<McpStatus>('mcp.status')).mask).toBe(false));
    await waitFor(() => expect(screen.queryByRole('textbox', { name: '더 가릴 패턴 (정규식, 한 줄에 하나)' })).toBeNull());
  });
});

describe('지난 출력 채워 넣기 (D224)', () => {
  it('AI 연결이 듣기 시작하면 열려 있는 터미널의 지난 출력을 mcp.seed 로 보낸다(빈 터미널은 빼고, 한 번만)', async () => {
    const info = await openSession();
    setScrollbackProvider(() => [
      { sessionId: info.id, lines: ['$ make', 'done'] },
      { sessionId: 'empty', lines: [] },
    ]);
    await configureMcp({ enabled: true });
    await waitFor(() => expect(calls.filter(([c]) => c === 'mcp.seed')).toHaveLength(1));
    expect(calls.find(([c]) => c === 'mcp.seed')?.[1]).toEqual([info.id, ['$ make', 'done']]);
    // 이미 듣는 중에 다른 설정을 바꿔도 다시 보내지 않는다
    await configureMcp({ allSessions: true });
    expect(calls.filter(([c]) => c === 'mcp.seed')).toHaveLength(1);
  });

  it('scrollbackLines: 접힌 줄은 잇고 끝의 빈 줄은 뺀다', () => {
    const rows = [
      { text: 'a long line that wra', wrapped: false },
      { text: 'ps here', wrapped: true },
      { text: 'second  ', wrapped: false },
      { text: '', wrapped: false },
      { text: '   ', wrapped: false },
    ];
    const term = {
      buffer: {
        normal: {
          length: rows.length,
          getLine: (i: number) => (rows[i] ? { isWrapped: rows[i].wrapped, translateToString: (trim: boolean) => (trim ? rows[i].text.trimEnd() : rows[i].text) } : undefined),
        },
      },
    } as unknown as Terminal;
    expect(scrollbackLines(term)).toEqual(['a long line that wraps here', 'second']);
    expect(scrollbackLines(term, 1)).toEqual(['second']);
  });
});

describe('AI 승인 창의 새 요청 (D223·D225·D228)', () => {
  const approval = (over: Partial<Extract<UiRequest, { kind: 'mcpApprove' }>>): Extract<UiRequest, { kind: 'mcpApprove' }> => ({
    requestId: 'r1', kind: 'mcpApprove', action: 'run', sessionTitle: 'web01', target: 'ops@web01:22', env: '', detail: 'uptime', danger: false, toProgram: false, canRemember: false, ...over,
  });

  it('중단·세션 간 전송은 제 문구로 묻고, 종료 코드 표식이 붙는 명령은 그것을 알린다', () => {
    useRequests.setState({ queue: [approval({ action: 'interrupt', detail: 'Ctrl+C', env: 'prod' })] });
    const view = render(<RequestDialogs />);
    expect(screen.getByTestId('mcp-approve').textContent).toContain('Ctrl+C 를 보내');
    expect(screen.queryByTestId('mcp-approve-exitmark')).toBeNull();
    view.unmount();

    useRequests.setState({ queue: [approval({ action: 'transfer', sessionTitle: 'prod → dev', detail: '[prod]\n/var/log/app.log\n→ [dev] /home/kai' })] });
    const view2 = render(<RequestDialogs />);
    expect(screen.getByTestId('mcp-approve').textContent).toContain('다른 세션의 서버로 복사');
    view2.unmount();

    useRequests.setState({ queue: [approval({ exitMark: true })] });
    render(<RequestDialogs />);
    expect(screen.getByTestId('mcp-approve-exitmark').textContent).toContain('echo');
  });
});

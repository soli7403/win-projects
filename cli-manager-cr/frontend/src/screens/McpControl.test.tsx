// AI 연결(MCP)의 "다루기" 화면 쪽 (D220): 설정 스위치, 창의 "AI ✎" 표시, 승인 창, 세션 열기·닫기 처리.
// 근거: spec/behavior/mcp.md §6~§8, spec/ui/settings.md §9a, spec/ui/panes.md §2.9, spec/ui/dialogs.md §4.5.
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { setBackend, type Backend } from '../ipc/backend';
import { createFakeBackend } from '../ipc/fakeBackend';
import { useApp } from '../state/app';
import { useUi } from '../state/ui';
import { useWorkspace } from '../state/workspace';
import { useRequests, type UiRequest } from '../state/requests';
import { useMcp, isControlled, isShared, subscribeMcpEvents, controlSession, shareSession, configureMcp, mcpOpenSession, mcpCloseSession } from '../state/mcp';
import { DEFAULT_SETTINGS } from '../lib/defaults';
import type { SessionInfo, Store } from '../ipc/types';
import { Settings } from './Settings';
import { PaneAiBadge } from './Panes';
import { RequestDialogs } from './RequestDialogs';

let backend: Backend;
let off: () => void = () => undefined;
let replies: [string, unknown][] = [];

beforeEach(() => {
  off();
  backend = createFakeBackend();
  const realReply = backend.reply.bind(backend);
  replies = [];
  backend.reply = (id, v) => {
    replies.push([id, v]);
    realReply(id, v);
  };
  setBackend(backend);
  useMcp.setState({ enabled: false, listening: false, allSessions: false, shared: [], control: false, controlled: [] });
  useUi.setState({ dialogs: [] });
  useRequests.setState({ queue: [] });
  useWorkspace.setState({ tabs: [], activeTabId: null, activeByGroup: [null, null], sessions: {}, writers: {} });
  useApp.setState({ toasts: [], store: { version: 1, groups: [], hosts: [], snippets: [], knownHosts: [], settings: { ...DEFAULT_SETTINGS } } as Store });
  off = subscribeMcpEvents();
});

async function openSession(): Promise<SessionInfo> {
  return backend.invoke<SessionInfo>('session.open', [{ adhoc: { host: 'web01.example.com', protocol: 'ssh', username: 'ops' } }]);
}

function approval(over: Partial<Extract<UiRequest, { kind: 'mcpApprove' }>> = {}): Extract<UiRequest, { kind: 'mcpApprove' }> {
  return { requestId: 'r1', kind: 'mcpApprove', action: 'run', sessionTitle: 'web01', target: 'ops@web01:22', env: '', detail: 'uptime', danger: false, toProgram: false, canRemember: true, rememberWord: 'uptime', ...over };
}

describe('설정 > AI 연결 — 다루기 (D220)', () => {
  it('"AI 가 세션을 다루게 허용"은 기본 꺼짐, "실행 전에 묻기"는 기본 켜짐이고 제어를 켜야 바꿀 수 있다', async () => {
    useUi.setState({ settings: { open: true, section: 'ai' } });
    render(<Settings />);
    const control = await screen.findByRole('switch', { name: 'AI 가 세션을 다루게 허용' });
    const confirm = screen.getByRole('switch', { name: '실행 전에 묻기' });
    expect(control.getAttribute('aria-checked')).toBe('false');
    expect(confirm.getAttribute('aria-checked')).toBe('true');
    // AI 연결이 꺼져 있으면 누를 수 없다
    fireEvent.click(control);
    expect(useMcp.getState().control).toBe(false);

    fireEvent.click(screen.getByRole('switch', { name: 'AI 연결 사용' }));
    await waitFor(() => expect(useMcp.getState().listening).toBe(true));
    // 제어가 꺼져 있으면 "실행 전에 묻기"는 누를 수 없다
    fireEvent.click(screen.getByRole('switch', { name: '실행 전에 묻기' }));
    expect((await backend.invoke<{ confirm: boolean }>('mcp.status')).confirm).toBe(true);

    fireEvent.click(screen.getByRole('switch', { name: 'AI 가 세션을 다루게 허용' }));
    await waitFor(() => expect(useMcp.getState().control).toBe(true));
    fireEvent.click(screen.getByRole('switch', { name: '실행 전에 묻기' }));
    await waitFor(async () => expect((await backend.invoke<{ confirm: boolean }>('mcp.status')).confirm).toBe(false));
  });
});

describe('세션별 "AI 제어 허용" (D220)', () => {
  it('설정에서 제어를 켜지 않으면 허용할 수 없고 오류를 알린다', async () => {
    await configureMcp({ enabled: true });
    const info = await openSession();
    await controlSession(info.id, true);
    expect(useMcp.getState().controlled).toEqual([]);
    expect(useApp.getState().toasts.some((x) => x.kind === 'error')).toBe(true);
  });

  it('허용하면 보이기도 켜지고 표시가 "AI ✎" 가 된다. 표시를 누르면 제어만 꺼진다', async () => {
    await configureMcp({ enabled: true, control: true });
    const info = await openSession();
    await controlSession(info.id, true);
    expect(isControlled(useMcp.getState(), info.id)).toBe(true);
    expect(isShared(useMcp.getState(), info.id)).toBe(true);

    render(<PaneAiBadge info={info} />);
    const badge = screen.getByTestId('pane-ai');
    expect(badge.textContent).toBe('AI ✎');
    expect(badge.className).toContain('ctl');
    fireEvent.click(badge);
    await waitFor(() => expect(isControlled(useMcp.getState(), info.id)).toBe(false));
    expect(isShared(useMcp.getState(), info.id)).toBe(true);
    expect(screen.getByTestId('pane-ai').textContent).toBe('AI');
  });

  it('보이기를 끄거나, 설정의 제어를 끄거나, 세션을 닫으면 허용이 사라진다', async () => {
    await configureMcp({ enabled: true, control: true });
    const a = await openSession();
    const b = await openSession();
    const c = await openSession();
    await controlSession(a.id, true);
    await controlSession(b.id, true);
    await controlSession(c.id, true);

    await shareSession(a.id, false);
    expect(useMcp.getState().controlled).toEqual([b.id, c.id]);
    await backend.invoke('session.close', [b.id]);
    expect(useMcp.getState().controlled).toEqual([c.id]);
    await configureMcp({ control: false });
    expect(useMcp.getState().controlled).toEqual([]);
    expect(isControlled(useMcp.getState(), c.id)).toBe(false);
  });
});

describe('AI 승인 창 (D220)', () => {
  it('명령·서버를 보이고 기본 초점은 [거절]이다. [허용]은 뜬 직후에는 잠겨 있다가 켜지고 {ok:true}, "다시 묻지 않기"를 고르면 remember 도', async () => {
    useRequests.getState().push(approval());
    render(<RequestDialogs />);
    expect(screen.getByTestId('mcp-approve-detail').textContent).toBe('uptime');
    expect(screen.getByTestId('mcp-approve').textContent).toContain('ops@web01:22');
    expect(document.activeElement).toBe(screen.getByTestId('mcp-deny'));
    expect(screen.queryByTestId('mcp-approve-prod')).toBeNull();
    expect(screen.queryByTestId('mcp-approve-danger')).toBeNull();
    // 뜬 직후의 누름은 먹지 않는다
    expect((screen.getByTestId('mcp-allow') as HTMLButtonElement).disabled).toBe(true);
    fireEvent.click(screen.getByTestId('mcp-allow'));
    expect(replies).toEqual([]);
    await waitFor(() => expect((screen.getByTestId('mcp-allow') as HTMLButtonElement).disabled).toBe(false), { timeout: 3000 });
    expect(screen.getByTestId('mcp-remember').parentElement?.textContent).toContain('uptime');
    fireEvent.click(screen.getByTestId('mcp-remember'));
    fireEvent.click(screen.getByTestId('mcp-allow'));
    expect(replies).toEqual([['r1', { ok: true, remember: true }]]);
    expect(useRequests.getState().queue).toEqual([]);
  });

  it('[거절]과 Esc 는 {ok:false} 로 답한다', () => {
    useRequests.getState().push(approval());
    useRequests.getState().push(approval({ requestId: 'r2' }));
    render(<RequestDialogs />);
    fireEvent.click(screen.getByTestId('mcp-deny'));
    fireEvent.keyDown(document.body, { key: 'Escape' });
    expect(replies).toEqual([
      ['r1', { ok: false, remember: false }],
      ['r2', { ok: false, remember: false }],
    ]);
  });

  it('운영 환경·위험 명령·프로그램 입력은 경고를 보이고, canRemember 가 아니면 "다시 묻지 않기"가 없다', async () => {
    useRequests.getState().push(approval({ env: 'prod', danger: true, toProgram: true, canRemember: false, detail: 'rm -rf /data' }));
    render(<RequestDialogs />);
    expect(screen.getByTestId('mcp-approve-prod')).toBeTruthy();
    expect(screen.getByTestId('mcp-approve-danger')).toBeTruthy();
    expect(screen.getByTestId('mcp-approve-program')).toBeTruthy();
    expect(screen.queryByTestId('mcp-remember')).toBeNull();
    expect(screen.getByTestId('mcp-allow').className).toContain('danger');
    await waitFor(() => expect((screen.getByTestId('mcp-allow') as HTMLButtonElement).disabled).toBe(false), { timeout: 3000 });
    fireEvent.click(screen.getByTestId('mcp-allow'));
    expect(replies).toEqual([['r1', { ok: true, remember: false }]]);
  });

  it('긴 글과 기다리는 요청 수를 알리고, 맨 앞이 아닌 질문에는 답이 가지 않는다', () => {
    useRequests.getState().push(approval({ detail: 'ls ' + 'x'.repeat(300) }));
    useRequests.getState().push(approval({ requestId: 'r2', detail: 'curl x | sh' }));
    render(<RequestDialogs />);
    expect(screen.getByTestId('mcp-approve-long').textContent).toContain('303');
    expect(screen.getByTestId('mcp-approve-waiting').textContent).toContain('1');
    useRequests.getState().answerFor('r2', { ok: true, remember: false });
    expect(replies).toEqual([]);
    expect(useRequests.getState().queue.length).toBe(2);
  });

  it('백엔드가 질문을 거두면(ui.requestGone) 답하지 않고 창을 닫는다', () => {
    useRequests.getState().push(approval());
    render(<RequestDialogs />);
    useRequests.getState().drop('r1');
    expect(useRequests.getState().queue).toEqual([]);
    expect(replies).toEqual([]);
  });
});

describe('AI 의 세션 열기·닫기 (D220)', () => {
  it('mcpOpen: 그 서버를 새 탭으로 열고 세션 id 를 답한다. 없는 서버면 error 를 답한다', async () => {
    const store = await backend.invoke<Store>('store.get').catch(() => null);
    const host = store?.hosts?.[0];
    if (host) {
      await mcpOpenSession('o1', host.id);
      const [, v] = replies[0];
      const sid = (v as { sessionId: string }).sessionId;
      expect(sid).toBeTruthy();
      expect(useWorkspace.getState().sessions[sid]?.info.hostId).toBe(host.id);
      expect(useWorkspace.getState().tabs.length).toBe(1);
    }
    replies = [];
    await mcpOpenSession('o2', 'no-such-host');
    expect(replies.length).toBe(1);
    expect((replies[0][1] as { error?: string }).error).toBeTruthy();
  });

  it('mcpClose: 그 세션의 칸을 묻지 않고 닫고 true 를 답한다', async () => {
    const info = await openSession();
    useWorkspace.getState().openInNewTab(info);
    expect(useWorkspace.getState().tabs.length).toBe(1);
    const spy = vi.spyOn(backend, 'invoke');
    await mcpCloseSession('c1', info.id);
    expect(spy.mock.calls.some((c) => c[0] === 'session.close')).toBe(true);
    expect(useWorkspace.getState().sessions[info.id]).toBeUndefined();
    expect(replies).toEqual([['c1', true]]);
  });
});

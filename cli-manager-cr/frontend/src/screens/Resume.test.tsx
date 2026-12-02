// 이어 보내기 질문 창과 전송 목록의 취소 버튼(D176, spec/ui/dialogs.md §4.4, spec/ui/sftp-snippets.md §2.6).
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { setBackend, getBackend } from '../ipc/backend';
import { createFakeBackend } from '../ipc/fakeBackend';
import { useRequests, type UiRequest } from '../state/requests';
import { useWorkspace } from '../state/workspace';
import { useUi } from '../state/ui';
import { useApp } from '../state/app';
import { useTransfers, type TransferInfo } from '../state/transfers';
import { RequestDialogs } from './RequestDialogs';
import { SftpPanel } from './SftpPanel';
import type { SessionInfo } from '../ipc/types';

const wait = (ms: number) => new Promise((r) => setTimeout(r, ms));

function ask(kind: 'resume' | 'verify', multi: boolean): UiRequest {
  return { requestId: 'r1', kind, sessionTitle: 'web-1', name: 'backup.tar.gz', srcSize: 3145728, dstSize: 2097152, multi };
}

let reply: ReturnType<typeof vi.fn>;

beforeEach(() => {
  const b = createFakeBackend();
  reply = vi.fn();
  b.reply = reply as unknown as typeof b.reply;
  setBackend(b);
  useRequests.setState({ queue: [] });
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe('이어 보내기 질문 창', () => {
  it('resume: 파일 이름·양쪽 크기를 보이고 [이어서 전송]은 resume 으로 답한다', () => {
    useRequests.getState().push(ask('resume', false));
    render(<RequestDialogs />);
    expect(screen.getByText('전송하다 중단된 파일이 남아 있습니다: backup.tar.gz')).toBeTruthy();
    expect(screen.getByTestId('resume-sizes').textContent).toBe('보내는 쪽 3.0 MB (3,145,728 B) · 받는 쪽 2.0 MB (2,097,152 B)');
    expect(screen.queryByText('남은 파일에도 같게 적용')).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: '이어서 전송' }));
    expect(reply).toHaveBeenCalledWith('r1', { choice: 'resume', all: false });
    expect(useRequests.getState().queue.length).toBe(0);
  });

  it('resume: 여러 파일이면 "남은 파일에도 같게 적용"을 보이고, 체크한 채 [지우고 새로 전송]은 fresh + all', () => {
    useRequests.getState().push(ask('resume', true));
    render(<RequestDialogs />);
    fireEvent.click(screen.getByLabelText('남은 파일에도 같게 적용'));
    fireEvent.click(screen.getByRole('button', { name: '지우고 새로 전송' }));
    expect(reply).toHaveBeenCalledWith('r1', { choice: 'fresh', all: true });
  });

  it('verify: [checksum 확인]은 verify, [확인하지 않음]은 skip 으로 답한다', () => {
    useRequests.getState().push(ask('verify', false));
    const view = render(<RequestDialogs />);
    expect(screen.getByText('이어서 전송을 마쳤습니다: backup.tar.gz')).toBeTruthy();
    expect(screen.getByTestId('resume-sizes').textContent).toContain('3,145,728 B');
    fireEvent.click(screen.getByRole('button', { name: 'checksum 확인' }));
    expect(reply).toHaveBeenLastCalledWith('r1', { choice: 'verify', all: false });
    view.unmount();

    useRequests.getState().push(ask('verify', false));
    render(<RequestDialogs />);
    fireEvent.click(screen.getByRole('button', { name: '확인하지 않음' }));
    expect(reply).toHaveBeenLastCalledWith('r1', { choice: 'skip', all: false });
  });

  it('닫기(Esc)는 답 없음(null)이다 — 남은 파일을 그대로 둔다', () => {
    useRequests.getState().push(ask('resume', false));
    render(<RequestDialogs />);
    fireEvent.keyDown(document, { key: 'Escape' });
    expect(reply).toHaveBeenCalledWith('r1', null);
  });
});

describe('전송 목록의 취소 버튼', () => {
  async function openPanel(items: Partial<TransferInfo>[]): Promise<SessionInfo> {
    const b = getBackend();
    const info = await b.invoke<SessionInfo>('session.open', [{ adhoc: { host: '10.0.0.5', protocol: 'ssh', username: 'demo' } }]);
    await wait(50);
    const connected: SessionInfo = { ...info, state: 'connected', connectedAt: Date.now(), canSftp: true };
    useWorkspace.setState({ tabs: [], activeTabId: null, sessions: {}, writers: {} });
    useUi.setState({ sftpOpen: [true, false], snippetsOpen: false, preview: null, dialogs: [], menu: null });
    useApp.setState({ store: await b.invoke('store.get') });
    useWorkspace.getState().openInNewTab(connected);
    useTransfers.setState({
      items: items.map((t, i) => ({ id: `t${i}`, sessionId: connected.id, name: `f${i}.bin`, direction: 'upload', bytes: 50, total: 100, state: 'running', remotePath: `/f${i}.bin`, ...t })),
    });
    return connected;
  }

  it('진행 중·대기 중인 전송에만 [취소]가 있고, 누르면 sftp.cancelTransfer 를 부른다', async () => {
    await openPanel([{ state: 'running' }, { state: 'queued' }, { state: 'done' }, { state: 'canceled' }, { state: 'error', error: 'x' }]);
    const invoke = vi.spyOn(getBackend(), 'invoke');
    render(<SftpPanel />);
    const buttons = screen.getAllByRole('button', { name: '취소' });
    expect(buttons.length).toBe(2);
    fireEvent.click(buttons[0]);
    expect(invoke).toHaveBeenCalledWith('sftp.cancelTransfer', ['t0']);
    expect(screen.getByText('취소됨')).toBeTruthy();
  });

  it('확인 단계(phase verify)에서는 % 대신 "확인 중"을 보인다', async () => {
    await openPanel([{ state: 'running', phase: 'verify' }]);
    render(<SftpPanel />);
    expect(screen.getByText('확인 중')).toBeTruthy();
    expect(screen.queryByText('50%')).toBeNull();
  });
});

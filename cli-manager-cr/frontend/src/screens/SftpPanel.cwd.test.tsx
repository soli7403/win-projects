// 파일 패널을 열 때의 처음 폴더 (spec/behavior/file-panel.md §1·§2.6, D218).
// 막 열었거나 그 세션을 본 적이 없으면 셸의 현재 폴더(sftp.cwd), 그 밖에는 마지막으로 본 폴더, 모르면 시작 폴더.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, fireEvent, render, waitFor } from '@testing-library/react';
import { setBackend, getBackend } from '../ipc/backend';
import { createFakeBackend } from '../ipc/fakeBackend';
import { useWorkspace } from '../state/workspace';
import { useUi } from '../state/ui';
import { useApp } from '../state/app';
import { useTransfers } from '../state/transfers';
import { SftpPanel } from './SftpPanel';
import { lastDir } from './fileDrag';
import type { SessionInfo } from '../ipc/types';

const wait = (ms: number) => new Promise((r) => setTimeout(r, ms));

/** 세션마다 셸이 지금 있는 폴더(가짜 `sftp.cwd` 의 답). 없으면 알 수 없음(빈 글자). */
const cwds = new Map<string, string>();

/** 연결된 세션 하나를 새 탭의 포커스 칸으로 연다. */
async function openSession(protocol: 'ssh' | 'local' = 'ssh'): Promise<SessionInfo> {
  const b = getBackend();
  const info = await b.invoke<SessionInfo>('session.open', [
    { adhoc: protocol === 'local' ? { host: '', protocol } : { host: '10.0.0.5', protocol, username: 'demo' } },
  ]);
  await wait(50); // 가짜 백엔드는 30ms 뒤 연결됨으로 바꾼다.
  const connected: SessionInfo = { ...info, state: 'connected', connectedAt: Date.now(), canSftp: protocol === 'ssh' };
  useWorkspace.getState().openInNewTab(connected);
  return connected;
}

function tabOf(sid: string): string {
  const tab = useWorkspace.getState().tabs.find((t) => JSON.stringify(t.root).includes(sid));
  if (!tab) throw new Error('탭이 없음: ' + sid);
  return tab.id;
}

function pathInput(): HTMLInputElement {
  const el = document.querySelector<HTMLInputElement>('.sftp-path');
  if (!el) throw new Error('경로 입력창이 없음');
  return el;
}

const shown = (path: string) => waitFor(() => expect(pathInput().value).toBe(path));

async function goTo(path: string): Promise<void> {
  fireEvent.change(pathInput(), { target: { value: path } });
  fireEvent.keyDown(pathInput(), { key: 'Enter' });
  await shown(path);
}

beforeEach(async () => {
  const b = createFakeBackend();
  const invoke = b.invoke.bind(b);
  b.invoke = ((channel: string, args?: unknown[]) =>
    channel === 'sftp.cwd' ? Promise.resolve(cwds.get(String(args?.[0])) ?? '') : invoke(channel, args)) as typeof b.invoke;
  setBackend(b);
  cwds.clear();
  lastDir.clear();
  useWorkspace.setState({ tabs: [], activeTabId: null, sessions: {}, writers: {} });
  useUi.setState({ sftpOpen: [true, false], snippetsOpen: false, preview: null, dialogs: [], menu: null });
  useTransfers.setState({ items: [] });
  useApp.setState({ store: await getBackend().invoke('store.get') });
});

afterEach(() => {
  vi.restoreAllMocks();
});

describe('파일 패널을 열 때의 처음 폴더', () => {
  it('막 열면 그 터미널 셸의 현재 폴더를 보인다', async () => {
    const a = await openSession();
    cwds.set(a.id, '/home/demo/logs');
    render(<SftpPanel />);
    await shown('/home/demo/logs');
    expect(lastDir.get(a.id)).toBe('/home/demo/logs');
  });

  it('셸의 폴더를 알 수 없으면 시작 폴더(홈)를 보인다', async () => {
    await openSession();
    render(<SftpPanel />);
    await shown('/home/demo');
  });

  it('전에 다른 폴더를 봤어도, 닫았다가 다시 열면 셸의 현재 폴더를 보인다', async () => {
    const a = await openSession();
    cwds.set(a.id, '/home/demo');
    const first = render(<SftpPanel />);
    await shown('/home/demo');
    await goTo('/home/demo/logs');
    first.unmount();
    render(<SftpPanel />);
    await shown('/home/demo');
  });

  it('셸의 폴더를 알 수 없으면 다시 열 때 마지막으로 본 폴더를 보인다', async () => {
    const a = await openSession();
    const first = render(<SftpPanel />);
    await shown('/home/demo');
    await goTo('/home/demo/logs');
    first.unmount();
    render(<SftpPanel />);
    await shown('/home/demo/logs');
    expect(lastDir.get(a.id)).toBe('/home/demo/logs');
  });

  it('셸의 폴더를 열 수 없으면 전 규칙(마지막으로 본 폴더 → 시작 폴더)으로 연다', async () => {
    const a = await openSession();
    cwds.set(a.id, '/no/such/dir');
    render(<SftpPanel />);
    await shown('/home/demo');
  });

  it('열린 채 다른 터미널에 갔다 오면 마지막으로 본 폴더를 그대로 보인다', async () => {
    const a = await openSession();
    const b = await openSession();
    cwds.set(a.id, '/home/demo/logs');
    cwds.set(b.id, '/home/demo');
    act(() => useWorkspace.getState().activateTab(tabOf(a.id)));
    render(<SftpPanel />);
    await shown('/home/demo/logs');
    await goTo('/home/demo');
    // 처음 보는 터미널 b 는 그 셸의 폴더로 연다.
    cwds.set(b.id, '/home/demo/logs');
    act(() => useWorkspace.getState().activateTab(tabOf(b.id)));
    await shown('/home/demo/logs');
    // a 로 돌아오면 셸의 폴더(logs)가 아니라 보던 폴더.
    act(() => useWorkspace.getState().activateTab(tabOf(a.id)));
    await shown('/home/demo');
  });

  it('로컬 터미널도 셸의 현재 폴더로 연다', async () => {
    const a = await openSession('local');
    const first = render(<SftpPanel />);
    const home = await waitFor(() => {
      expect(pathInput().value).not.toBe('');
      return pathInput().value;
    });
    // 가짜 PC 파일시스템에서 홈 아래 첫 폴더를 셸의 폴더로 삼아 다시 연다.
    const sub = (await getBackend().invoke<{ entries: { path: string; isDir: boolean }[] }>('sftp.list', [a.id, home])).entries.find((e) => e.isDir);
    expect(sub).toBeTruthy();
    cwds.set(a.id, sub!.path);
    first.unmount();
    render(<SftpPanel />);
    await shown(sub!.path);
  });
});

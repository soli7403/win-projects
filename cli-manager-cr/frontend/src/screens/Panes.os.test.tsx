// 창 머리글의 서버 OS 버튼 (D178, spec/ui/panes.md §2.8): unknown → 확인 → 지금 창에서 읽기 → 저장된 값 표시.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react';
import { setBackend, type Backend } from '../ipc/backend';
import { PaneOsButton } from './Panes';
import { useApp } from '../state/app';
import { useUi } from '../state/ui';
import type { Host, SessionInfo, Store } from '../ipc/types';
import { OS_PROBE_COMMAND, hasOsButton, shownOs } from '../lib/osProbe';
import { DEFAULT_SETTINGS } from '../lib/defaults';

const info = { id: 's1', hostId: 'h1', title: 'mds', protocol: 'ssh', target: 'kai@192.168.12.81:22', state: 'connected', canSftp: true } as SessionInfo;
const host = { id: 'h1', alias: 'mds', protocol: 'ssh' } as Host;

function setHosts(hosts: Host[]) {
  useApp.setState({ store: { ...(useApp.getState().store ?? ({} as Store)), settings: { ...DEFAULT_SETTINGS }, hosts } as Store });
}

let invoke: ReturnType<typeof vi.fn>;
let toasts: { kind: string; text: string }[];

beforeEach(() => {
  toasts = [];
  invoke = vi.fn(async () => ({ name: 'Rocky 9.8', detail: 'Rocky Linux 9.8 (Blue Onyx)', readAt: 1 }));
  setBackend({ invoke: invoke as unknown as Backend['invoke'], termInput: () => undefined, termResize: () => undefined, reply: () => undefined, on: () => () => undefined });
  useApp.setState({ pushToast: (t: { kind: string; text: string }) => toasts.push(t) } as never);
  setHosts([host]);
});

afterEach(() => cleanup());

describe('shownOs·hasOsButton', () => {
  it('저장된 서버의 값 → 세션에서 읽은 값 → 없음', () => {
    expect(shownOs(info, { ...host, os: { name: 'Rocky 9.8', readAt: 5 } })?.name).toBe('Rocky 9.8');
    expect(shownOs({ ...info, remoteOs: 'Ubuntu 22.04' }, undefined)?.name).toBe('Ubuntu 22.04');
    expect(shownOs(info, host)).toBeUndefined();
  });
  it('로컬 터미널에는 두지 않는다', () => {
    expect(hasOsButton(info)).toBe(true);
    expect(hasOsButton({ ...info, protocol: 'telnet' })).toBe(true);
    expect(hasOsButton({ ...info, protocol: 'serial' })).toBe(true);
    expect(hasOsButton({ ...info, protocol: 'local' })).toBe(false);
    expect(hasOsButton(undefined)).toBe(false);
  });
});

describe('PaneOsButton', () => {
  it('읽은 적이 없으면 unknown, 누르면 명령을 보여 주는 확인 창 → [읽기] 면 session.readOs', async () => {
    const confirm = vi.fn(async () => true);
    useUi.setState({ confirm } as never);
    render(<PaneOsButton info={info} />);
    const btn = screen.getByTestId('pane-os');
    expect(btn.textContent).toBe('unknown');
    expect(btn.className).toContain('unknown');
    await act(async () => fireEvent.click(btn));
    expect(confirm).toHaveBeenCalledWith(expect.objectContaining({ title: '서버 OS 읽기', okText: '읽기', detail: OS_PROBE_COMMAND.trim() }));
    expect(invoke).toHaveBeenCalledWith('session.readOs', ['s1']);
    expect(toasts).toEqual([{ kind: 'ok', text: '서버 OS: Rocky 9.8 — 서버 항목에 저장했습니다' }]);
  });

  it('[취소] 면 아무것도 보내지 않는다', async () => {
    useUi.setState({ confirm: vi.fn(async () => false) } as never);
    render(<PaneOsButton info={info} />);
    await act(async () => fireEvent.click(screen.getByTestId('pane-os')));
    expect(invoke).not.toHaveBeenCalled();
  });

  it('저장된 값이 있으면 그 짧은 이름, 툴팁에 긴 설명과 읽은 때', () => {
    setHosts([{ ...host, os: { name: 'Rocky 9.8', detail: 'Rocky Linux 9.8 (Blue Onyx) · Linux 5.14.0 x86_64', readAt: Date.UTC(2026, 11, 2) } }]);
    render(<PaneOsButton info={info} />);
    const btn = screen.getByTestId('pane-os');
    expect(btn.textContent).toBe('Rocky 9.8');
    expect(btn.className).toBe('pane-os');
    const title = btn.getAttribute('title') ?? '';
    expect(title.split('\n')[0]).toBe('서버 OS: Rocky 9.8');
    expect(title).toContain('Rocky Linux 9.8 (Blue Onyx) · Linux 5.14.0 x86_64');
    expect(title).toContain('읽은 때:');
  });

  it('연결돼 있지 않으면 누를 수 없지만 저장된 값은 보인다', () => {
    setHosts([{ ...host, os: { name: 'CentOS 7', readAt: 1 } }]);
    render(<PaneOsButton info={{ ...info, state: 'reconnecting' }} />);
    const btn = screen.getByTestId('pane-os') as HTMLButtonElement;
    expect(btn.disabled).toBe(true);
    expect(btn.textContent).toBe('CentOS 7');
  });

  it('실패하면 까닭을 오류 알림으로', async () => {
    useUi.setState({ confirm: vi.fn(async () => true) } as never);
    invoke.mockRejectedValueOnce(new Error('5초 안에 결과가 오지 않았습니다'));
    render(<PaneOsButton info={info} />);
    await act(async () => fireEvent.click(screen.getByTestId('pane-os')));
    expect(toasts[0].kind).toBe('error');
    expect(toasts[0].text).toContain('서버 OS 를 읽지 못했습니다: ');
    expect(toasts[0].text).toContain('5초 안에 결과가 오지 않았습니다');
  });
});

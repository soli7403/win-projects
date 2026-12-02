// 비밀번호 창의 "키 로그인이 안 된 까닭" 안내(D177, spec/ui/dialogs.md §4.2).
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { cleanup, render, screen } from '@testing-library/react';
import { setBackend } from '../ipc/backend';
import { createFakeBackend } from '../ipc/fakeBackend';
import { useRequests, type UiRequest } from '../state/requests';
import { RequestDialogs } from './RequestDialogs';

function pwReq(reason?: string): UiRequest {
  return { requestId: 'p1', kind: 'password', sessionTitle: 'web-1', prompt: 'deploy@10.0.0.5 비밀번호', username: 'deploy', allowSave: true, reason };
}

beforeEach(() => {
  setBackend(createFakeBackend());
  useRequests.setState({ queue: [] });
});

afterEach(() => cleanup());

describe('비밀번호 창의 키 로그인 실패 안내', () => {
  it('reason 이 있으면 창 위쪽 안내 상자에 그대로 보인다', () => {
    const reason = 'SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키를 받지 않았습니다.';
    useRequests.getState().push(pwReq(reason));
    render(<RequestDialogs />);
    expect(screen.getByTestId('pw-reason').textContent).toBe(reason);
    expect(screen.getByRole('note')).toBeTruthy();
  });

  it('reason 이 없으면 안내 상자가 없다(평소 비밀번호 로그인)', () => {
    useRequests.getState().push(pwReq());
    render(<RequestDialogs />);
    expect(screen.queryByTestId('pw-reason')).toBeNull();
  });
});

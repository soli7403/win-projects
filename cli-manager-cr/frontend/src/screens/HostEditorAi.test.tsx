// 서버 편집 "AI 연결" 탭 — 원격 포워딩을 한 번에 (D237). 근거: spec/ui/host-editor.md §1.4·§1.4b.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { useState } from 'react';
import { setBackend, getBackend } from '../ipc/backend';
import { createFakeBackend } from '../ipc/fakeBackend';
import type { Forward } from '../ipc/types';
import { configureMcp } from '../state/mcp';
import { HostAiTab, commandForServer, enableMcpForward, mcpPortInput } from './HostEditorAi';
import { ForwardsTable } from './HostEditorParts';

const fwd = (p: Partial<Forward>): Forward => ({ id: p.id ?? 'x', type: 'L', bindHost: '127.0.0.1', bindPort: 8080, destHost: 'localhost', destPort: 80, ...p });

function Harness({ start, onRows }: { start: Forward[]; onRows: (rows: Forward[]) => void }) {
  const [rows, setRows] = useState(start);
  const set = (next: Forward[]) => {
    setRows(next);
    onRows(next);
  };
  return (
    <>
      <HostAiTab rows={rows} onChange={set} />
      <ForwardsTable rows={rows} onChange={set} />
    </>
  );
}

beforeEach(() => setBackend(createFakeBackend()));
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe('enableMcpForward', () => {
  it('없으면 R 한 줄을 더한다 — 서버 쪽 포트와 대상 포트는 AI 연결 포트', () => {
    const keep = fwd({ id: 'db', bindPort: 3307, destHost: 'db', destPort: 3306 });
    const out = enableMcpForward([keep], 47821);
    expect(out).toHaveLength(2);
    expect(out[0]).toEqual(keep);
    expect(out[1]).toMatchObject({ type: 'R', bindHost: '127.0.0.1', bindPort: 47821, destHost: '127.0.0.1', destPort: 47821, mcp: true });
  });

  it('이미 있으면 그대로 둔다', () => {
    const rows = enableMcpForward([], 47821);
    expect(enableMcpForward(rows, 47821)).toBe(rows);
  });

  it('손으로 넣은 같은 뜻의 R 은 새로 더하지 않고 그 줄을 바꾼다(서버 쪽 포트는 지킨다)', () => {
    const out = enableMcpForward([fwd({ id: 'r', type: 'R', bindHost: '0.0.0.0', bindPort: 47901, destHost: 'localhost', destPort: 47821 })], 47821);
    expect(out).toHaveLength(1);
    expect(out[0]).toMatchObject({ id: 'r', type: 'R', bindHost: '127.0.0.1', bindPort: 47901, destPort: 47821, mcp: true });
  });

  it('R 을 넣으려다 L 로 둔 줄(이 PC 의 AI 연결 포트에서 듣는 L)도 바꾼다', () => {
    const out = enableMcpForward([fwd({ id: 'l', type: 'L', bindPort: 47821, destHost: '127.0.0.1', destPort: 47821 })], 47821);
    expect(out).toHaveLength(1);
    expect(out[0]).toMatchObject({ id: 'l', type: 'R', bindPort: 47821, destPort: 47821, mcp: true });
  });

  it('대상이 다른 L(일부러 넣은 것)은 같은 포트에서 들어도 건드리지 않는다', () => {
    const mine = fwd({ id: 'db', type: 'L', bindPort: 47821, destHost: 'db.internal', destPort: 5432 });
    const out = enableMcpForward([mine], 47821);
    expect(out).toHaveLength(2);
    expect(out[0]).toEqual(mine);
  });

  it('같은 뜻의 줄이 여럿이면 첫 줄만 바꾸고 나머지는 뺀다', () => {
    const out = enableMcpForward(
      [
        fwd({ id: 'r1', type: 'R', bindPort: 47901, destHost: '127.0.0.1', destPort: 47821 }),
        fwd({ id: 'keep', bindPort: 3307, destHost: 'db', destPort: 3306 }),
        fwd({ id: 'r2', type: 'R', bindPort: 47821, destHost: '[::1]', destPort: 47821 }),
        fwd({ id: 'l1', type: 'L', bindPort: 47821, destHost: 'localhost', destPort: 47821 }),
      ],
      47821,
    );
    expect(out.map((r) => r.id)).toEqual(['r1', 'keep']);
    expect(out[0]).toMatchObject({ mcp: true, bindPort: 47901 });
  });

  it('대상 주소가 없는 줄(손으로 고친 파일)이 있어도 멈추지 않는다', () => {
    const odd = { id: 'o', type: 'R', bindHost: '', bindPort: 1 } as unknown as Forward;
    expect(enableMcpForward([odd], 47821)).toHaveLength(2);
  });

  it('포트 입력은 두 탭이 같은 규칙으로 자른다', () => {
    expect(mcpPortInput('70000')).toBe(65535);
    expect(mcpPortInput('')).toBe(0);
    expect(mcpPortInput('4a7')).toBe(47);
  });

  it('상관없는 포워딩은 건드리지 않는다', () => {
    const others = [fwd({ id: 'a', type: 'R', bindPort: 9000, destHost: 'localhost', destPort: 3000 }), fwd({ id: 'b', type: 'D', bindPort: 47821 }), fwd({ id: 'c', type: 'R', destHost: '10.0.0.9', destPort: 47821 })];
    const out = enableMcpForward(others, 47821);
    expect(out.slice(0, 3)).toEqual(others);
    expect(out).toHaveLength(4);
  });
});

describe('commandForServer', () => {
  it('서버 쪽 포트가 다르면 주소의 포트만 바꾼다', () => {
    const cmd = 'claude mcp add --transport http dariterm http://127.0.0.1:47821/mcp --header "Authorization: Bearer tok47821"';
    expect(commandForServer(cmd, 47821, 47821)).toBe(cmd);
    expect(commandForServer(cmd, 47821, 47901)).toBe('claude mcp add --transport http dariterm http://127.0.0.1:47901/mcp --header "Authorization: Bearer tok47821"');
  });
});

describe('AI 연결 탭', () => {
  it('왜 필요한지 설명이 있고, 켜면 포트 포워딩 표에 AI 연결 줄이 생긴다', async () => {
    const seen: Forward[][] = [];
    render(<Harness start={[]} onRows={(r) => seen.push(r)} />);
    expect(screen.getByTestId('host-ai-intro').textContent).toContain('RemoteForward');
    expect(screen.getByTestId('fwd-help-ai').textContent).toContain('AI 연결');
    expect(screen.queryByTestId('fwd-mcp-row')).toBeNull();
    fireEvent.click(screen.getAllByRole('switch')[0]);
    expect(seen.at(-1)).toHaveLength(1);
    expect(seen.at(-1)?.[0]).toMatchObject({ type: 'R', mcp: true, bindHost: '127.0.0.1' });
    // 포트 포워딩 표: 종류·수신 주소는 고칠 수 없고 대상 자리에 설명이 나온다
    const row = screen.getByTestId('fwd-mcp-row');
    expect((row.querySelector('select') as HTMLSelectElement).disabled).toBe(true);
    expect(row.textContent).toContain('이 PC 의 AI 연결');
    // 끄면 사라진다
    fireEvent.click(screen.getAllByRole('switch')[0]);
    expect(seen.at(-1)).toHaveLength(0);
  });

  it('AI 연결이 꺼져 있으면 알리고, 켜져 있으면 서버 쪽 포트로 바꾼 등록 명령을 보인다', async () => {
    const { unmount } = render(<Harness start={enableMcpForward([], 47821)} onRows={() => undefined} />);
    await waitFor(() => expect(screen.getByTestId('host-ai-off')).toBeTruthy());
    expect(screen.queryByLabelText('서버에서 실행할 등록 명령')).toBeNull();
    unmount();
    const status = await configureMcp({ enabled: true });
    render(<Harness start={enableMcpForward([], status.port)} onRows={() => undefined} />);
    const box = (await screen.findByLabelText('서버에서 실행할 등록 명령')) as HTMLTextAreaElement;
    expect(box.value).toContain(`127.0.0.1:${status.port}`);
    expect(screen.queryByTestId('host-ai-off')).toBeNull();
    // 서버 쪽 포트를 바꾸면 명령의 주소가 따라간다(토큰은 그대로)
    fireEvent.change(screen.getByLabelText('서버 쪽 포트'), { target: { value: '47901' } });
    expect(box.value).toContain('127.0.0.1:47901');
    expect(box.value).not.toContain(`127.0.0.1:${status.port}/`);
    // [복사]는 보이는 그 명령을 클립보드에 넣는다
    const spy = vi.spyOn(getBackend(), 'invoke');
    fireEvent.click(screen.getByRole('button', { name: /복사/ }));
    await waitFor(() => expect(spy.mock.calls.some((c) => c[0] === 'clip.writeText' && String((c[1] as unknown[])[0]).includes('127.0.0.1:47901'))).toBe(true));
  });
});

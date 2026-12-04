// 통합 로그 (D188·D190, spec/ui/merged-log.md): 세션 창 아이콘, 통합 로그 창(목록·강조·✕·필터·숨기기·잠금).
// 줄 만들기(묶음·표시 줄·입력 에코)는 백엔드로 옮겨 Go 시험(internal/mergedlog)에서 본다(D190).
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react';
import { setBackend, type Backend } from '../ipc/backend';
import { MergedLogView, sessionColor, visibleRange, ROW_H } from './MergedLogWindow';
import { toggleMergedLog, useMergedLog, type MergedLogState } from '../state/mergedLog';
import { useUi } from '../state/ui';

class RO {
  observe() {}
  disconnect() {}
}
(globalThis as Record<string, unknown>).ResizeObserver ??= RO;

describe('세션 창 아이콘 (toggleMergedLog)', () => {
  afterEach(() => cleanup());
  it('들어 있으면 즉시 빼고, 4개가 차면 알림 창', async () => {
    const calls: [string, unknown[]][] = [];
    let addResult: unknown = { ok: true };
    setBackend({
      invoke: vi.fn(async (ch: string, args: unknown[] = []) => {
        calls.push([ch, args]);
        return ch === 'mlog.add' ? addResult : undefined;
      }) as unknown as Backend['invoke'],
      termInput: () => undefined,
      termResize: () => undefined,
      reply: () => undefined,
      on: () => () => undefined,
    });
    useMergedLog.setState({ slots: [{ sessionId: 's1', label: 'web', title: 'web', target: 't', since: 0 }] });
    await toggleMergedLog('s1');
    expect(calls).toEqual([['mlog.remove', ['s1']]]);
    const confirm = vi.fn(async () => true);
    useUi.setState({ confirm } as unknown as Partial<ReturnType<typeof useUi.getState>>);
    addResult = { full: true };
    await toggleMergedLog('s2');
    expect(calls[1]).toEqual(['mlog.add', ['s2']]);
    expect(confirm).toHaveBeenCalledTimes(1);
    expect((confirm.mock.calls[0] as unknown as [{ body: string }])[0].body).toContain('최대 4개');
  });
});

describe('통합 로그 창', () => {
  type H = (...a: unknown[]) => void;
  let handlers: Record<string, H>;
  let invoked: [string, unknown[]][];
  const state: MergedLogState = {
    slots: [
      { sessionId: 's1', label: 'web-01', title: 'web-01', target: 'root@10.0.0.1:22', color: '#3b82f6', since: 0 },
      { sessionId: 's2', label: 'db-01', title: 'db-01', target: 'pg@10.0.0.9:22', env: 'prod', since: 0 },
    ],
    max: 4,
    recording: '',
  };
  beforeEach(() => {
    vi.useFakeTimers();
    handlers = {};
    invoked = [];
    setBackend({
      invoke: vi.fn(async (ch: string, args: unknown[] = []) => {
        invoked.push([ch, args]);
        if (ch === 'mlog.list') return state;
        if (ch === 'vault.status') return { initialized: true, unlocked: true };
        if (ch === 'store.get') return { settings: { mergedLogMaxLines: 200000, highlightRules: [{ id: 'r', pattern: 'ERROR', color: '#ef4444', regex: false, background: false, enabled: true }] } };
        return undefined;
      }) as unknown as Backend['invoke'],
      termInput: () => undefined,
      termResize: () => undefined,
      reply: () => undefined,
      on: (ev: string, h: H) => {
        handlers[ev] = h;
        return () => undefined;
      },
    });
  });
  afterEach(() => {
    cleanup();
    vi.useRealTimers();
  });

  const lines = (rows: unknown[][]) =>
    act(() => {
      handlers['mlog.lines']({ seq: 1, lines: rows });
      vi.advanceTimersByTime(120);
    });

  it('목록·줄·처리 알림·강조·✕·필터', async () => {
    render(<MergedLogView />);
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });
    const chips = screen.getAllByTestId('mlog-chip');
    expect(chips.map((c) => c.textContent)).toEqual(['web-01', 'db-01']);
    expect(screen.getByText('2/4')).toBeTruthy();

    lines([
      ['s1', 1000, 'GET / 200', '', 'web-01'],
      ['s2', 1001, 'ERROR checkpoint', '', 'db-01'],
      ['s2', 1002, '— db-01 연결 끊김 —', 'down', 'db-01'],
    ]);
    expect(invoked.some(([ch, a]) => ch === 'mlog.ack' && a[0] === 1)).toBe(true);
    const rows = screen.getAllByTestId('mlog-row');
    expect(rows).toHaveLength(3);
    expect(rows[1].querySelector('.mlog-text span[style*="color"]')?.textContent).toBe('ERROR'); // 키워드 강조
    expect(rows[2].className).toContain('mark');
    expect(screen.getByTestId('mlog-count').textContent).toBe('3/3 줄');
    expect(screen.getAllByTestId('mlog-chip')[1].textContent).toContain('[끊김]');

    // 이름을 누르면 그 세션만 강조(다른 세션은 흐리게), 다시 누르면 풀림
    fireEvent.click(screen.getAllByTestId('mlog-chip')[0]);
    let r = screen.getAllByTestId('mlog-row');
    expect(r[0].className).toContain('hl');
    expect(r[1].className).toContain('dim');
    fireEvent.click(screen.getAllByTestId('mlog-chip')[0]);
    r = screen.getAllByTestId('mlog-row');
    expect(r[1].className).not.toContain('dim');

    // 필터(대소문자 무시) — 표시 줄은 언제나 보임
    fireEvent.change(screen.getByTestId('mlog-filter'), { target: { value: 'error' } });
    act(() => void vi.advanceTimersByTime(120));
    expect(screen.getAllByTestId('mlog-row')).toHaveLength(2);
    expect(screen.getByTestId('mlog-count').textContent).toBe('2/3 줄');

    // ✕ 는 즉시 뺀다(묻지 않음)
    fireEvent.click(screen.getAllByTestId('mlog-chip-remove')[1]);
    expect(invoked.some(([ch, a]) => ch === 'mlog.remove' && a[0] === 's2')).toBe(true);
  });

  it('우클릭 숨기기 → 안내 줄 → 모두 보기, 잠기면 목록을 가림', async () => {
    render(<MergedLogView />);
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });
    lines([
      ['s1', 1, 'a', '', 'web-01'],
      ['s2', 2, 'b', '', 'db-01'],
    ]);
    fireEvent.contextMenu(screen.getAllByTestId('mlog-chip')[1]);
    fireEvent.click(screen.getByText('숨기기'));
    act(() => void vi.advanceTimersByTime(120));
    expect(screen.getAllByTestId('mlog-row')).toHaveLength(1);
    expect(screen.getByText('숨긴 세션 1개', { exact: false })).toBeTruthy();
    expect(screen.getAllByTestId('mlog-chip')[1].className).toContain('hidden');
    fireEvent.click(screen.getByText('모두 보기'));
    act(() => void vi.advanceTimersByTime(120));
    expect(screen.getAllByTestId('mlog-row')).toHaveLength(2);

    act(() => handlers['vault.changed'](false));
    expect(screen.getByTestId('mlog-locked')).toBeTruthy();
    expect(screen.queryByTestId('mlog-list')).toBeNull();
  });
});

describe('도우미', () => {
  it('색: 운영이면 빨강, 아니면 세션 색, 없으면 흐린 색', () => {
    expect(sessionColor({ env: 'prod', color: '#123456' })).toBe('var(--danger)');
    expect(sessionColor({ color: '#123456' })).toBe('#123456');
    expect(sessionColor(undefined)).toBe('var(--fg-3)');
  });
  it('가상 스크롤 범위', () => {
    expect(visibleRange(0, 10 * ROW_H, 1000, 5)).toEqual([0, 15]);
    expect(visibleRange(100 * ROW_H, 10 * ROW_H, 1000, 5)).toEqual([95, 115]);
    expect(visibleRange(995 * ROW_H, 10 * ROW_H, 1000, 5)).toEqual([990, 1000]);
  });
});

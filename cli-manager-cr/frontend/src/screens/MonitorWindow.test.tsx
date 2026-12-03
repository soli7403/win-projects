// 서버 모니터링 (D183, spec/ui/monitor.md): 그래프 계산, 6칸 격자, 와드 아이콘의 꽉 참 알림, 모니터링 중인 창 닫기 확인.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react';
import { setBackend, type Backend } from '../ipc/backend';
import { MonitorGrid, lineSegments, nearestSample, timeDomain } from './MonitorWindow';
import { addMonitor, confirmMonitorClose, diskLevel, useMonitor, type MonitorSample } from '../state/monitor';
import { useUi } from '../state/ui';
import { useApp } from '../state/app';

const s = (t: number, cpu: number, mem: number): MonitorSample => ({ t, cpu, mem });

describe('그래프 계산', () => {
  it('가로 범위는 처음 표본부터 지금까지, 최소 5분·최대 1시간', () => {
    const now = 10 * 60 * 60 * 1000;
    expect(timeDomain([s(now - 60_000, 1, 1)], now)).toEqual([now - 5 * 60_000, now]);
    expect(timeDomain([s(now - 20 * 60_000, 1, 1)], now)).toEqual([now - 20 * 60_000, now]);
    expect(timeDomain([s(now - 3 * 60 * 60_000, 1, 1)], now)).toEqual([now - 60 * 60_000, now]);
  });
  it('값이 없거나(-1) 주기의 2.5배보다 길게 끊기면 선을 끊는다', () => {
    const list = [s(0, -1, 50), s(5000, 10, 50), s(10000, 20, 50), s(60000, 30, 50), s(65000, 40, 50)];
    expect(lineSegments(list, 'cpu', 5).map((seg) => seg.map((x) => x.cpu))).toEqual([[10, 20], [30, 40]]);
    expect(lineSegments(list, 'mem', 5).map((seg) => seg.length)).toEqual([3, 2]);
  });
  it('가장 가까운 표본', () => {
    expect(nearestSample([s(0, 1, 1), s(5000, 2, 2), s(10000, 3, 3)], 6000)?.cpu).toBe(2);
  });
});

describe('모니터 창 격자', () => {
  beforeEach(() => {
    setBackend({ invoke: vi.fn(async () => undefined) as unknown as Backend['invoke'], termInput: () => undefined, termResize: () => undefined, reply: () => undefined, on: () => () => undefined });
  });
  afterEach(() => cleanup());
  it('6칸 고정 — 쓰는 칸은 서버 이름·지금 값, 나머지는 빈 칸. 마우스를 올리면 시각과 %', () => {
    const now = Date.now();
    useMonitor.setState({
      interval: 5,
      slots: [{ slot: 1, sessionId: 's1', title: 'web-01', target: 'kai@10.0.0.11:22', state: 'running' }],
      samples: { s1: [s(now - 5000, -1, 61), s(now, 37, 62)] },
    });
    render(<MonitorGrid />);
    expect(screen.getAllByTestId('mon-slot')).toHaveLength(1);
    expect(screen.getAllByTestId('mon-slot-empty')).toHaveLength(5);
    // 비어 있지 않은 칸은 두 번째 자리(slot 1)
    const cells = document.querySelectorAll('.mon-grid-wrap > div');
    expect(cells[1].getAttribute('data-testid')).toBe('mon-slot');
    expect(screen.getByText('web-01')).toBeTruthy();
    // 지금 값: CPU 는 파랑, 메모리는 초록(그래프 선 색과 같은 클래스)
    const nowEl = screen.getByTestId('mon-now');
    expect(nowEl.querySelector('.mon-v.cpu')?.textContent).toBe('CPU 37%');
    expect(nowEl.querySelector('.mon-v.mem')?.textContent).toBe('메모리 62%');
    // 그래프는 칸마다 하나, 두 선(CPU·메모리)
    expect(screen.getAllByTestId('mon-chart')).toHaveLength(1);
    const svg = screen.getByTestId('mon-chart').querySelector('svg')!;
    expect(svg.querySelectorAll('polyline.cpu').length).toBeGreaterThan(0);
    expect(svg.querySelectorAll('polyline.mem').length).toBeGreaterThan(0);
    // 25% 씩 4칸: 가로줄 3개(25·50·75%)와 눈금 글자
    expect(svg.querySelectorAll('[data-testid=mon-gridline]')).toHaveLength(3);
    expect(screen.getByTestId('mon-chart').querySelector('.mon-ticks')?.textContent).toBe('75%50%25%');
    svg.getBoundingClientRect = () => ({ left: 0, width: 300, top: 0, height: 90, right: 300, bottom: 90, x: 0, y: 0, toJSON: () => ({}) });
    fireEvent.mouseMove(svg, { clientX: 300 });
    expect(screen.getByRole('tooltip').textContent).toMatch(/CPU 37% · 메모리 62%/);
  });
  it('본창 좌우에 붙으면 6칸을 세로 한 줄로, 위아래에 붙으면 가로 한 줄로 (D184)', () => {
    const now = Date.now();
    const slots = [
      { slot: 3, sessionId: 'b', title: 'db-01', target: '', state: 'running' as const },
      { slot: 0, sessionId: 'a', title: 'web-01', target: '', state: 'running' as const },
    ];
    useMonitor.setState({ interval: 5, slots, samples: { a: [s(now, 10, 20)], b: [s(now, 30, 40)] }, dock: 'right' });
    const { unmount } = render(<MonitorGrid />);
    const wrap = document.querySelector('.mon-grid-wrap')!;
    expect(wrap.getAttribute('data-layout')).toBe('vertical');
    // 빈 칸도 자리를 지킨다: 0번 web-01, 3번 db-01, 나머지 빈 칸 4개
    expect(screen.queryAllByTestId('mon-slot-empty')).toHaveLength(4);
    const cells = [...document.querySelectorAll('.mon-grid-wrap > div')].map((e) => e.querySelector('b')?.textContent ?? '');
    expect(cells).toEqual(['web-01', '', '', 'db-01', '', '']);
    unmount();
    useMonitor.setState({ dock: 'bottom' });
    render(<MonitorGrid />);
    expect(document.querySelector('.mon-grid-wrap')!.getAttribute('data-layout')).toBe('horizontal');
    useMonitor.setState({ dock: '' });
  });
});

describe('디스크 용량 (가장 찬 곳 하나)', () => {
  afterEach(() => cleanup());
  const mnt = (mount: string, pct: number) => ({ mount, pct, sizeKb: 52428800, freeKb: Math.round(52428800 * (1 - pct / 100)) });
  it('가장 최근 df 의 첫 마운트만 머리에, 90% 이상 빨강·80% 이상 주황, 툴팁에 전체', () => {
    const now = Date.now();
    useMonitor.setState({
      dock: '',
      interval: 5,
      slots: [
        { slot: 0, sessionId: 'a', title: 'a', target: '', state: 'running' },
        { slot: 1, sessionId: 'b', title: 'b', target: '', state: 'running' },
        { slot: 2, sessionId: 'c', title: 'c', target: '', state: 'running' },
        { slot: 3, sessionId: 'd', title: 'd', target: '', state: 'running' },
      ],
      samples: {
        // 예전 df(/ 99%)보다 나중 df(/var 93%)가 쓰인다 — df 가 없는 표본은 건너뛴다
        a: [{ ...s(now - 10000, 10, 20), disk: { mounts: [mnt('/', 99)] } }, { ...s(now - 5000, 10, 20), disk: { mounts: [mnt('/var', 93), mnt('/boot', 39)] } }, s(now, 10, 20)],
        b: [{ ...s(now, 10, 20), disk: { mounts: [mnt('/data', 84)] } }],
        c: [{ ...s(now, 10, 20), disk: { mounts: [mnt('/', 58)] } }],
        d: [s(now, 10, 20)],
      },
    });
    render(<MonitorGrid />);
    const disks = screen.getAllByTestId('mon-disk');
    expect(disks).toHaveLength(3); // d 는 아직 df 를 못 읽어 없다
    expect(disks[0].textContent).toBe('/var 93%');
    expect(disks[0].className).toContain('danger');
    expect(disks[1].className).toContain('warn');
    expect(disks[2].className).not.toMatch(/warn|danger/);
    const tip = disks[0].getAttribute('title')!.split('\n');
    expect(tip).toHaveLength(3);
    expect(tip[1]).toContain('/var');
    expect(tip[1]).toContain('93%');
    expect(tip[1]).toContain('GB');
    expect(tip[2]).toContain('/boot');
  });
  it('diskLevel 경계', () => {
    expect(diskLevel(79.9)).toBe('');
    expect(diskLevel(80)).toBe('warn');
    expect(diskLevel(90)).toBe('danger');
  });
});

describe('칸 테두리 색', () => {
  afterEach(() => cleanup());
  it('세션 창 테두리와 같다: 운영이면 빨강, 아니면 세션 색, 없으면 기본', () => {
    useMonitor.setState({
      dock: '',
      interval: 5,
      slots: [
        { slot: 0, sessionId: 'p', title: 'prod-01', target: '', state: 'running', env: 'prod', color: '#22c55e' },
        { slot: 1, sessionId: 'c', title: 'dev-01', target: '', state: 'running', color: '#a855f7' },
        { slot: 2, sessionId: 'n', title: 'plain', target: '', state: 'running' },
      ],
      samples: {},
    });
    render(<MonitorGrid />);
    const cards = screen.getAllByTestId('mon-slot');
    expect(cards[0].style.borderColor).toBe('var(--danger)');
    expect(cards[1].style.boxShadow).toContain('rgb(168, 85, 247)'); // #a855f7
    expect(cards[2].getAttribute('style')).toBeNull();
  });
});

describe('본창 동작', () => {
  let invoke: ReturnType<typeof vi.fn>;
  beforeEach(() => {
    invoke = vi.fn(async () => undefined);
    setBackend({ invoke: invoke as unknown as Backend['invoke'], termInput: () => undefined, termResize: () => undefined, reply: () => undefined, on: () => () => undefined });
    useApp.setState({ pushToast: () => undefined } as never);
  });
  it('와드 아이콘: 넣으면 알림 없음, 6개가 차 있으면·이미 모니터링 중이면 알림 창 (판정은 백엔드)', async () => {
    const confirm = vi.fn(async () => true);
    useUi.setState({ confirm } as never);
    invoke.mockResolvedValueOnce({ slot: 0 });
    await act(async () => addMonitor('new'));
    expect(invoke).toHaveBeenCalledWith('monitor.add', ['new']);
    expect(confirm).not.toHaveBeenCalled();
    invoke.mockResolvedValueOnce({ slot: -1, full: true });
    await act(async () => addMonitor('seventh'));
    expect(confirm).toHaveBeenLastCalledWith(expect.objectContaining({ noCancel: true, body: expect.stringContaining('6') }));
    // 서버 하나에 모니터링은 하나: 같은 서버의 다른 창에서 누르면 "이미 모니터링 중"
    invoke.mockResolvedValueOnce({ slot: 2, already: true, title: 'DC1_MSA01(213)' });
    await act(async () => addMonitor('other-pane-same-server'));
    expect(confirm).toHaveBeenLastCalledWith(expect.objectContaining({ noCancel: true, body: expect.stringContaining('DC1_MSA01(213) 서버는 이미 모니터링 중') }));
  });
  it('모니터링 중인 세션을 닫을 때만 묻는다', async () => {
    const confirm = vi.fn(async () => false);
    useUi.setState({ confirm } as never);
    useMonitor.setState({ slots: [{ slot: 0, sessionId: 's1', title: 'web-01', target: '', state: 'running' }], samples: {} });
    expect(await confirmMonitorClose(['s9'])).toBe(true);
    expect(confirm).not.toHaveBeenCalled();
    expect(await confirmMonitorClose(['s1', 's9'])).toBe(false);
    expect(confirm).toHaveBeenCalledWith(expect.objectContaining({ body: expect.stringContaining('web-01') }));
  });
});

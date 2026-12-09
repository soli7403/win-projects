// 탭이 많아 넘칠 때: 가로 스크롤 · ‹ › ˅ · 선택 탭 보이기 · 끌면서 스크롤 (D238, spec/ui/shell.md §2.1a, 수용 S6a~S6k).
// jsdom 은 배치를 계산하지 않으므로 탭 구역의 크기·위치를 직접 정한다:
// 탭 하나는 120px, 탭 사이 2px, 탭 구역의 보이는 너비는 STRIP_W. scrollLeft 는 브라우저처럼 범위 안으로 자르고 scroll 이벤트를 낸다.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, createEvent, fireEvent, render, screen, within } from '@testing-library/react';
import { useWorkspace, type Tab } from '../state/workspace';
import { useUi } from '../state/ui';
import type { SessionInfo } from '../ipc/types';
import { ContextMenuHost } from '../ui/ContextMenu';
import { focusActiveTerminal } from './TerminalView';
import { TabBar, TAB_MIME } from './TabBar';

// 터미널(xterm)은 이 시험과 무관하다 — 포커스를 돌려주는 부름만 센다.
vi.mock('./TerminalView', () => ({ focusActiveTerminal: vi.fn() }));

const TAB_W = 120;
const GAP = 2;
let STRIP_W = 600;

const isStrip = (el: Element) => el.classList.contains('tab-strip');
const contentWidth = (strip: Element) => Math.max(0, strip.children.length * (TAB_W + GAP) - GAP);
const scrolls = new WeakMap<Element, number>();
const saved: Record<string, PropertyDescriptor | undefined> = {};

function patch(name: string, desc: PropertyDescriptor) {
  saved[name] = Object.getOwnPropertyDescriptor(HTMLElement.prototype, name);
  Object.defineProperty(HTMLElement.prototype, name, { configurable: true, ...desc });
}

function installLayout() {
  patch('clientWidth', {
    get(this: HTMLElement) {
      return isStrip(this) ? STRIP_W : 0;
    },
  });
  patch('scrollWidth', {
    get(this: HTMLElement) {
      return isStrip(this) ? Math.max(STRIP_W, contentWidth(this)) : 0;
    },
  });
  patch('scrollLeft', {
    get(this: HTMLElement) {
      // 탭이 줄어 내용이 짧아지면 브라우저처럼 범위 안으로 자른다.
      const max = isStrip(this) ? Math.max(0, contentWidth(this) - STRIP_W) : 0;
      return Math.min(scrolls.get(this) ?? 0, max);
    },
    set(this: HTMLElement, v: number) {
      const max = isStrip(this) ? Math.max(0, contentWidth(this) - STRIP_W) : 0;
      const next = Math.max(0, Math.min(Math.trunc(v), max));
      if (next === (scrolls.get(this) ?? 0)) return;
      scrolls.set(this, next);
      fireEvent.scroll(this);
    },
  });
  patch('getBoundingClientRect', {
    value(this: HTMLElement) {
      let left = 0;
      let width = 0;
      const parent = this.parentElement;
      if (isStrip(this)) width = STRIP_W;
      else if (parent && isStrip(parent)) {
        left = Array.from(parent.children).indexOf(this) * (TAB_W + GAP) - parent.scrollLeft;
        width = TAB_W;
      }
      return { left, right: left + width, width, top: 0, bottom: 32, height: 32, x: left, y: 0, toJSON: () => ({}) } as DOMRect;
    },
  });
}

function restoreLayout() {
  for (const [name, desc] of Object.entries(saved)) {
    if (desc) Object.defineProperty(HTMLElement.prototype, name, desc);
    else delete (HTMLElement.prototype as unknown as Record<string, unknown>)[name];
  }
}

function tab(id: string, group?: 1): Tab {
  return { id, broadcast: false, group, root: { type: 'pane', id: `p-${id}`, sessionId: `s-${id}` }, focusedPane: `p-${id}`, zoomed: null };
}

function session(id: string, state = 'connected') {
  return { info: { id, title: id.replace(/^s-/, ''), state } as unknown as SessionInfo, activity: false };
}

/** 탭 n개(t1…tn)를 왼쪽 그룹에 두고 첫 탭을 선택한다. */
function seed(n: number, activeId = 't1') {
  const tabs = Array.from({ length: n }, (_, i) => tab(`t${i + 1}`));
  useWorkspace.setState({
    tabs,
    activeTabId: activeId,
    activeByGroup: [activeId, null],
    sessions: Object.fromEntries(tabs.map((t) => [`s-${t.id}`, session(`s-${t.id}`)])),
  });
}

const ws = () => useWorkspace.getState();
const strip = (root: HTMLElement = document.body) => root.querySelector<HTMLElement>('.tab-strip')!;
const left = () => screen.queryByLabelText('왼쪽 탭 보기') as HTMLButtonElement | null;
const right = () => screen.queryByLabelText('오른쪽 탭 보기') as HTMLButtonElement | null;
const list = () => screen.queryByLabelText('탭 목록') as HTMLButtonElement | null;

/** 화면에 다 보이는 탭의 제목들. */
function visible(): string[] {
  const s = strip();
  const view = s.getBoundingClientRect();
  return Array.from(s.children)
    .filter((c) => {
      const r = c.getBoundingClientRect();
      return r.left >= view.left && r.right <= view.right;
    })
    .map((c) => c.getAttribute('title') ?? '');
}

/** jsdom 은 끌기 이벤트에 좌표를 넣어 주지 않아 직접 붙인다. */
function dragOver(el: Element, x: number, types: string[] = [TAB_MIME]) {
  const ev = createEvent.dragOver(el, { dataTransfer: { types, getData: () => '' } });
  Object.defineProperty(ev, 'clientX', { value: x });
  fireEvent(el, ev);
}

beforeEach(() => {
  STRIP_W = 600;
  installLayout();
  useUi.setState({ menu: null });
  vi.mocked(focusActiveTerminal).mockClear();
});

afterEach(() => {
  vi.useRealTimers();
  restoreLayout();
});

describe('넘침 버튼 (S6a)', () => {
  it('탭이 다 들어가면 ‹ › ˅ 가 없다', () => {
    seed(4); // 4 × 122 − 2 = 486 ≤ 600
    render(<TabBar group={0} />);
    expect(left()).toBeNull();
    expect(right()).toBeNull();
    expect(list()).toBeNull();
    expect(screen.getByLabelText('새로 연결')).toBeTruthy();
    expect(screen.getByLabelText('SFTP')).toBeTruthy();
  });

  it('넘치면 ‹ › ˅ 가 나오고 + · SFTP 는 탭 구역 밖에 그대로 있다', () => {
    seed(12);
    render(<TabBar group={0} />);
    expect(left()).not.toBeNull();
    expect(right()).not.toBeNull();
    expect(list()).not.toBeNull();
    const s = strip();
    expect(s.contains(screen.getByLabelText('새로 연결'))).toBe(false);
    expect(s.contains(screen.getByLabelText('SFTP'))).toBe(false);
    expect(s.contains(left())).toBe(false);
    expect(within(s).getAllByRole('tab')).toHaveLength(12);
  });

  it('맨 앞에서는 ‹ 가, 맨 끝에서는 › 가 비활성', () => {
    seed(12);
    render(<TabBar group={0} />);
    expect(left()!.disabled).toBe(true);
    expect(right()!.disabled).toBe(false);
    act(() => {
      strip().scrollLeft = 99999;
    });
    expect(left()!.disabled).toBe(false);
    expect(right()!.disabled).toBe(true);
  });

  it('탭을 닫아 다 들어가게 되면 버튼이 사라진다', () => {
    seed(6); // 730 > 600
    render(<TabBar group={0} />);
    expect(list()).not.toBeNull();
    act(() => {
      useWorkspace.setState((s) => ({ tabs: s.tabs.slice(0, 4) }));
    });
    expect(list()).toBeNull();
  });

  it('나뉜 화면: 그룹마다 따로 판단한다 — 넘치는 쪽에만 버튼이 있다 (S6g)', () => {
    const tabs = [...Array.from({ length: 8 }, (_, i) => tab(`t${i + 1}`)), tab('r1', 1)];
    useWorkspace.setState({
      tabs,
      activeTabId: 't1',
      activeByGroup: ['t1', 'r1'],
      sessions: Object.fromEntries(tabs.map((t) => [`s-${t.id}`, session(`s-${t.id}`)])),
    });
    render(
      <>
        <div data-testid="left"><TabBar group={0} /></div>
        <div data-testid="right"><TabBar group={1} /></div>
      </>,
    );
    expect(within(screen.getByTestId('left')).queryByLabelText('탭 목록')).not.toBeNull();
    expect(within(screen.getByTestId('right')).queryByLabelText('탭 목록')).toBeNull();
  });
});

describe('스크롤 (S6b)', () => {
  it('세로 휠을 굴리면 좌우로 스크롤된다', () => {
    seed(12);
    render(<TabBar group={0} />);
    fireEvent.wheel(strip(), { deltaY: 100 });
    expect(strip().scrollLeft).toBe(100);
    fireEvent.wheel(strip(), { deltaY: -40 });
    expect(strip().scrollLeft).toBe(60);
  });

  it('가로 휠도 스크롤하고, Ctrl+휠(확대·축소)은 건드리지 않는다', () => {
    seed(12);
    render(<TabBar group={0} />);
    fireEvent.wheel(strip(), { deltaY: 100, ctrlKey: true });
    expect(strip().scrollLeft).toBe(0);
    fireEvent.wheel(strip(), { deltaX: 70 });
    expect(strip().scrollLeft).toBe(70);
  });

  it('‹ › 를 연달아 누르면 80%씩 쌓인다(옮겨 가는 도중의 위치에서 다시 재지 않는다)', () => {
    seed(30);
    render(<TabBar group={0} />);
    // 부드러운 스크롤: 바로 움직이지 않는 것을 흉내 낸다.
    const to = vi.fn();
    (strip() as unknown as { scrollTo: unknown }).scrollTo = to;
    fireEvent.click(right()!);
    fireEvent.click(right()!);
    fireEvent.click(right()!);
    expect(to.mock.calls.map((c) => c[0].left)).toEqual([480, 960, 1440]);
  });

  it('‹ › ˅ 는 마우스로 눌러도 포커스를 가져가지 않는다(이어 치는 키가 터미널로 가게)', () => {
    seed(12);
    render(<TabBar group={0} />);
    for (const b of [left()!, right()!, list()!]) {
      const ev = createEvent.mouseDown(b);
      fireEvent(b, ev);
      expect(ev.defaultPrevented).toBe(true);
    }
  });

  it('› 는 보이는 너비의 80% 만큼, ‹ 는 되돌린다', () => {
    seed(12);
    render(<TabBar group={0} />);
    fireEvent.click(right()!);
    expect(strip().scrollLeft).toBe(480);
    fireEvent.click(left()!);
    expect(strip().scrollLeft).toBe(0);
  });

  it('› 를 끝까지 누르면 마지막 탭이 보이고 › 가 비활성이 된다', () => {
    seed(12); // 내용 1462, 최대 스크롤 862
    render(<TabBar group={0} />);
    fireEvent.click(right()!);
    fireEvent.click(right()!);
    expect(strip().scrollLeft).toBe(862);
    expect(right()!.disabled).toBe(true);
    expect(visible()).toContain('t12');
  });

  it('부드럽게 스크롤할 수 있으면(scrollTo) 그것을 쓴다', () => {
    seed(12);
    render(<TabBar group={0} />);
    const to = vi.fn();
    (strip() as unknown as { scrollTo: unknown }).scrollTo = to;
    fireEvent.click(right()!);
    expect(to).toHaveBeenCalledWith({ left: 480, behavior: 'smooth' });
  });
});

describe('선택된 탭은 보이는 곳으로 (S6c·S6e)', () => {
  it('가려진 탭이 선택되면 그 탭이 다 보일 만큼만 스크롤한다', () => {
    seed(12);
    render(<TabBar group={0} />);
    expect(visible()).not.toContain('t8');
    act(() => ws().activateTab('t8')); // t8 은 854~974 → 974 − 600 = 374
    expect(strip().scrollLeft).toBe(374);
    expect(visible()).toContain('t8');
  });

  it('왼쪽으로 가려진 탭도 보이게 한다', () => {
    seed(12, 't12');
    render(<TabBar group={0} />);
    expect(strip().scrollLeft).toBe(862); // 처음부터 선택 탭이 보인다
    act(() => ws().activateTab('t2')); // t2 는 122 에서 시작
    expect(strip().scrollLeft).toBe(122);
  });

  it('이미 다 보이는 탭을 선택하면 움직이지 않는다', () => {
    seed(12);
    render(<TabBar group={0} />);
    act(() => {
      strip().scrollLeft = 50;
    });
    act(() => ws().activateTab('t3')); // 244~364 — 50~650 안
    expect(strip().scrollLeft).toBe(50);
  });

  it('새 탭이 맨 뒤에 생겨 선택되면 그 탭이 보인다', () => {
    seed(12);
    render(<TabBar group={0} />);
    act(() => {
      useWorkspace.setState((s) => ({
        tabs: [...s.tabs, tab('t13')],
        activeTabId: 't13',
        activeByGroup: ['t13', null],
        sessions: { ...s.sessions, 's-t13': session('s-t13') },
      }));
    });
    expect(visible()).toContain('t13');
  });

  it('선택이 그대로면 다른 탭을 닫아도 사용자의 스크롤을 되돌리지 않는다 (S6e)', () => {
    seed(12, 't12');
    render(<TabBar group={0} />);
    act(() => {
      strip().scrollLeft = 0;
    });
    act(() => {
      useWorkspace.setState((s) => ({ tabs: s.tabs.filter((t) => t.id !== 't2') }));
    });
    expect(ws().activeByGroup[0]).toBe('t12');
    expect(strip().scrollLeft).toBe(0);
  });

  it('선택 탭 자신을 옮기면(Ctrl+Shift+←/→ · 끌어서) 따라간다', () => {
    seed(12, 't1');
    render(<TabBar group={0} />);
    // t1 을 맨 뒤로: 화면 밖으로 나가므로 따라가야 한다.
    act(() => ws().moveTab('t1', 11));
    expect(ws().activeByGroup[0]).toBe('t1');
    expect(visible()).toContain('t1');
  });

  it('다른 탭의 순서만 바뀌면(선택 탭을 건너지 않으면) 스크롤은 그대로', () => {
    seed(12, 't12');
    render(<TabBar group={0} />);
    act(() => {
      strip().scrollLeft = 0;
    });
    act(() => ws().moveTab('t1', 3));
    expect(strip().scrollLeft).toBe(0);
  });

  it('이미 선택된 탭이 잘려 있을 때 그 탭을 누르면 보이게 한다', () => {
    seed(12, 't5'); // 488~608 → 처음에 8px 만큼 스크롤
    render(<TabBar group={0} />);
    act(() => {
      strip().scrollLeft = 60;
    });
    act(() => {
      strip().scrollLeft = 520; // t5 가 왼쪽으로 32px 잘린다
    });
    fireEvent.mouseDown(screen.getByTitle('t5'), { button: 0 });
    expect(strip().scrollLeft).toBe(488);
  });

  it('다른 그룹에서 옮겨 온 탭은 선택되어 보인다', () => {
    const tabs = [...Array.from({ length: 12 }, (_, i) => tab(`t${i + 1}`)), tab('r1', 1), tab('r2', 1)];
    useWorkspace.setState({
      tabs,
      activeTabId: 't1',
      activeByGroup: ['t1', 'r1'],
      sessions: Object.fromEntries(tabs.map((t) => [`s-${t.id}`, session(`s-${t.id}`)])),
    });
    render(<TabBar group={0} />);
    act(() => ws().moveTabToGroup('r2', 0));
    expect(ws().activeByGroup[0]).toBe('r2');
    expect(visible()).toContain('r2');
  });

  it('출력이 와서 다시 그려져도(활동 표시) 스크롤은 그대로', () => {
    seed(12, 't12');
    render(<TabBar group={0} />);
    act(() => {
      strip().scrollLeft = 0;
    });
    act(() => {
      useWorkspace.setState((s) => ({ sessions: { ...s.sessions, 's-t3': { ...s.sessions['s-t3'], activity: true } } }));
    });
    expect(strip().scrollLeft).toBe(0);
  });
});

describe('탭 목록 ˅ (S6d·S6g)', () => {
  it('그 그룹의 모든 탭을 순서대로 — 상태 점, 지금 탭에 ✓', () => {
    const tabs = [...Array.from({ length: 8 }, (_, i) => tab(`t${i + 1}`)), tab('r1', 1)];
    useWorkspace.setState({
      tabs,
      activeTabId: 't3',
      activeByGroup: ['t3', 'r1'],
      sessions: { ...Object.fromEntries(tabs.map((t) => [`s-${t.id}`, session(`s-${t.id}`)])), 's-t5': session('s-t5', 'error') },
    });
    render(<TabBar group={0} />);
    fireEvent.click(list()!);
    const items = useUi.getState().menu!.items;
    expect(items.map((i) => i.label)).toEqual(['t1', 't2', 't3', 't4', 't5', 't6', 't7', 't8']);
    expect(items.filter((i) => i.checked).map((i) => i.label)).toEqual(['t3']);
    expect(items[4].dot).toBe('error');
    expect(items[0].dot).toBe('connected');
  });

  it('메뉴는 버튼 아래에 뜨고, 줄을 고르면 그 탭이 선택되어 보인다', () => {
    seed(12);
    render(
      <>
        <TabBar group={0} />
        <ContextMenuHost />
      </>,
    );
    fireEvent.click(list()!);
    const menu = screen.getByRole('menu');
    const rows = within(menu).getAllByRole('menuitemradio');
    expect(rows).toHaveLength(12);
    expect(rows[0].getAttribute('aria-checked')).toBe('true');
    expect(rows[0].querySelector('.dot.connected')).not.toBeNull();
    expect(rows[1].getAttribute('aria-checked')).toBe('false');
    expect(list()!.getAttribute('aria-expanded')).toBe('true');
    expect(vi.mocked(focusActiveTerminal)).not.toHaveBeenCalled();
    fireEvent.click(rows[10]);
    expect(ws().activeByGroup[0]).toBe('t11');
    expect(screen.queryByRole('menu')).toBeNull();
    expect(visible()).toContain('t11');
    // 고르면 터미널에 포커스 (S6d)
    expect(vi.mocked(focusActiveTerminal)).toHaveBeenCalledTimes(1);
    expect(list()!.getAttribute('aria-expanded')).toBe('false');
  });

  it('목록은 버튼 아래로만 편다(위로 끌어올려 버튼을 덮지 않는다)', () => {
    seed(12);
    render(<TabBar group={0} />);
    fireEvent.click(list()!);
    expect(useUi.getState().menu!.below).toBe(true);
  });

  it('키보드로 다시 눌러도(바깥 누름 없이 click) 닫히기만 한다', () => {
    seed(12);
    render(
      <>
        <TabBar group={0} />
        <ContextMenuHost />
      </>,
    );
    fireEvent.click(list()!);
    expect(screen.queryByRole('menu')).not.toBeNull();
    fireEvent.click(list()!);
    expect(screen.queryByRole('menu')).toBeNull();
    fireEvent.click(list()!);
    expect(screen.queryByRole('menu')).not.toBeNull();
  });

  it('메뉴 자리가 사라지면(잠금) 떠 있던 목록을 닫는다', () => {
    seed(12);
    const Host = ({ locked }: { locked: boolean }) => (
      <>
        <TabBar group={0} />
        {!locked && <ContextMenuHost />}
      </>
    );
    const view = render(<Host locked={false} />);
    fireEvent.click(list()!);
    expect(screen.queryByRole('menu')).not.toBeNull();
    view.rerender(<Host locked />);
    expect(useUi.getState().menu).toBeNull();
    view.rerender(<Host locked={false} />);
    expect(screen.queryByRole('menu')).toBeNull();
  });

  it('이미 선택된 탭을 골라도 그 탭을 보이게 한다', () => {
    seed(12);
    render(<TabBar group={0} />);
    act(() => {
      strip().scrollLeft = 862;
    });
    expect(visible()).not.toContain('t1');
    fireEvent.click(list()!);
    act(() => useUi.getState().menu!.items[0].onSelect!());
    expect(strip().scrollLeft).toBe(0);
  });

  it('메뉴가 떠 있는 사이 닫힌 탭을 고르면 아무 일도 없다', () => {
    seed(12);
    render(<TabBar group={0} />);
    fireEvent.click(list()!);
    const items = useUi.getState().menu!.items;
    act(() => {
      useWorkspace.setState((s) => ({ tabs: s.tabs.filter((t) => t.id !== 't9') }));
    });
    act(() => items[8].onSelect!());
    expect(ws().activeByGroup[0]).toBe('t1');
    expect(ws().activeTabId).toBe('t1');
  });

  it('떠 있을 때 ˅ 를 다시 누르면 닫히기만 한다', () => {
    seed(12);
    render(
      <>
        <TabBar group={0} />
        <ContextMenuHost />
      </>,
    );
    const press = () => {
      fireEvent.mouseDown(list()!);
      fireEvent.click(list()!);
    };
    press();
    expect(screen.queryByRole('menu')).not.toBeNull();
    press();
    expect(screen.queryByRole('menu')).toBeNull();
    press();
    expect(screen.queryByRole('menu')).not.toBeNull();
  });
});

describe('끌면서 스크롤 (S6f)', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  it('탭을 끌고 오른쪽 가장자리에 머물면 오른쪽으로 저절로 스크롤된다', () => {
    seed(12);
    render(<TabBar group={0} />);
    dragOver(strip(), 590);
    act(() => {
      vi.advanceTimersByTime(400);
    });
    const moved = strip().scrollLeft;
    // 1초에 약 500px → 0.4초에 150~230px
    expect(moved).toBeGreaterThan(120);
    expect(moved).toBeLessThan(260);
  });

  it('dragenter 로도 스크롤하고 놓기를 받아 준다(스크롤되는 동안에는 포인터 아래 탭이 바뀌어 dragover 대신 dragenter 가 온다)', () => {
    seed(12);
    render(<TabBar group={0} />);
    const enter = (x: number) => {
      const ev = createEvent.dragEnter(strip(), { dataTransfer: { types: [TAB_MIME], getData: () => '' } });
      Object.defineProperty(ev, 'clientX', { value: x });
      fireEvent(strip(), ev);
      return ev.defaultPrevented;
    };
    expect(enter(590)).toBe(true);
    act(() => {
      vi.advanceTimersByTime(300);
    });
    const moved = strip().scrollLeft;
    expect(moved).toBeGreaterThan(100);
    // 가운데로 들어가면(dragenter) 바로 멈춘다
    enter(300);
    act(() => {
      vi.advanceTimersByTime(300);
    });
    expect(strip().scrollLeft).toBe(moved);
  });

  it('가장자리를 벗어나면 멈춘다', () => {
    seed(12);
    render(<TabBar group={0} />);
    dragOver(strip(), 590);
    act(() => {
      vi.advanceTimersByTime(200);
    });
    dragOver(strip(), 300);
    const at = strip().scrollLeft;
    act(() => {
      vi.advanceTimersByTime(400);
    });
    expect(strip().scrollLeft).toBe(at);
  });

  it('끌기가 끝나면(dragend·drop) 멈춘다', () => {
    seed(12);
    render(<TabBar group={0} />);
    for (const end of ['dragend', 'drop']) {
      dragOver(strip(), 590);
      act(() => {
        vi.advanceTimersByTime(100);
      });
      act(() => {
        window.dispatchEvent(new Event(end));
      });
      const at = strip().scrollLeft;
      act(() => {
        vi.advanceTimersByTime(400);
      });
      expect(strip().scrollLeft).toBe(at);
    }
  });

  it('맨 앞에서는 왼쪽 가장자리에 머물러도 움직이지 않고, 스크롤된 뒤에는 왼쪽으로 간다', () => {
    seed(12);
    render(<TabBar group={0} />);
    dragOver(strip(), 5);
    act(() => {
      vi.advanceTimersByTime(300);
    });
    expect(strip().scrollLeft).toBe(0);
    act(() => {
      strip().scrollLeft = 400;
    });
    dragOver(strip(), 5);
    act(() => {
      vi.advanceTimersByTime(300);
    });
    expect(strip().scrollLeft).toBeLessThan(400);
  });

  it('끝에 닿으면 더 가지 않는다', () => {
    seed(12);
    render(<TabBar group={0} />);
    dragOver(strip(), 590);
    for (let i = 0; i < 10; i++) {
      act(() => {
        vi.advanceTimersByTime(300);
      });
      dragOver(strip(), 590);
    }
    expect(strip().scrollLeft).toBe(862);
  });

  it('dragover 가 한동안 없으면 스스로 멈춘다(안전장치)', () => {
    seed(30); // 충분히 길게
    render(<TabBar group={0} />);
    dragOver(strip(), 590);
    act(() => {
      vi.advanceTimersByTime(1400);
    });
    const running = strip().scrollLeft;
    expect(running).toBeGreaterThan(400);
    act(() => {
      vi.advanceTimersByTime(600);
    });
    const stopped = strip().scrollLeft;
    act(() => {
      vi.advanceTimersByTime(1000);
    });
    expect(strip().scrollLeft).toBe(stopped);
  });

  it('탭도 파일도 아닌 것을 끌 때는 스크롤하지 않는다', () => {
    seed(12);
    render(<TabBar group={0} />);
    dragOver(strip(), 590, ['text/plain']);
    act(() => {
      vi.advanceTimersByTime(400);
    });
    expect(strip().scrollLeft).toBe(0);
  });

  it('탭 막대가 사라지면 스크롤도 멈춘다', () => {
    seed(12);
    const view = render(<TabBar group={0} />);
    dragOver(strip(), 590);
    const cancel = vi.spyOn(window, 'cancelAnimationFrame');
    view.unmount();
    expect(cancel).toHaveBeenCalled();
    cancel.mockRestore();
  });
});

describe('잘린 탭을 누를 때 (닫기 버튼에 떨어지지 않게)', () => {
  const xOf = (title: string) => within(screen.getByTitle(title)).getByLabelText('탭 닫기');

  it('오른쪽에 잘린 탭을 더블클릭: 탭이 움직여 둘째 누름이 X 에 떨어져도 닫지 않는다', () => {
    seed(12); // t5 는 488~608 — 오른쪽 8px 이 잘려 있다
    render(<TabBar group={0} />);
    fireEvent.mouseDown(screen.getByTitle('t5'), { button: 0 });
    fireEvent.click(screen.getByTitle('t5'));
    // 둘째 누름은 X 위
    fireEvent.mouseDown(xOf('t5'), { button: 0 });
    fireEvent.click(xOf('t5'));
    expect(ws().tabs).toHaveLength(12);
    expect(ws().activeByGroup[0]).toBe('t5');
  });

  it('왼쪽에 잘려 X 만 보이는 탭을 누르면 닫지 않고 그 탭을 고른다', () => {
    seed(12, 't12');
    render(<TabBar group={0} />);
    act(() => {
      strip().scrollLeft = 220; // t2(122~242)는 오른쪽 22px 만 보인다
    });
    fireEvent.mouseDown(xOf('t2'), { button: 0 });
    fireEvent.click(xOf('t2'));
    expect(ws().tabs).toHaveLength(12);
    expect(ws().activeByGroup[0]).toBe('t2');
    expect(visible()).toContain('t2');
  });

  it('조금만 잘려 X 가 제자리에 보이는 탭의 X 는 바로 닫는다', async () => {
    seed(12, 't12');
    render(<TabBar group={0} />);
    act(() => {
      strip().scrollLeft = 128; // t2(122~242)는 왼쪽 6px 만 잘렸다
    });
    fireEvent.mouseDown(xOf('t2'), { button: 0 });
    await act(async () => {
      fireEvent.click(xOf('t2'));
    });
    expect(ws().tabs.map((t) => t.id)).not.toContain('t2');
    expect(ws().activeByGroup[0]).toBe('t12');
  });

  it('다 보이는 탭의 X 는 전처럼 바로 닫는다', async () => {
    seed(12);
    render(<TabBar group={0} />);
    fireEvent.mouseDown(xOf('t2'), { button: 0 });
    await act(async () => {
      fireEvent.click(xOf('t2'));
    });
    expect(ws().tabs.map((t) => t.id)).not.toContain('t2');
  });

  it('보호는 한 번뿐이다: 잘린 탭을 누른 뒤 한참 지나 X 를 누르면 닫는다', async () => {
    vi.useFakeTimers();
    seed(12);
    render(<TabBar group={0} />);
    fireEvent.mouseDown(screen.getByTitle('t5'), { button: 0 });
    vi.advanceTimersByTime(700);
    await act(async () => {
      fireEvent.click(xOf('t5'));
    });
    expect(ws().tabs.map((t) => t.id)).not.toContain('t5');
  });
});

describe('놓기 (S6f)', () => {
  const drop = (el: Element, x: number, id: string) => {
    const ev = createEvent.drop(el, { dataTransfer: { types: [TAB_MIME], getData: (k: string) => (k === TAB_MIME ? id : '') } });
    Object.defineProperty(ev, 'clientX', { value: x });
    fireEvent(el, ev);
  };

  it('스크롤해서 나온(가려져 있던) 탭 위에 놓으면 그 자리로 순서가 바뀐다', () => {
    seed(12);
    render(<TabBar group={0} />);
    act(() => {
      strip().scrollLeft = 862;
    });
    drop(screen.getByTitle('t11'), 400, 't2');
    expect(ws().tabs.map((t) => t.id).indexOf('t2')).toBe(10);
  });

  it('탭 사이 틈·위 여백에 놓으면 맨 뒤가 아니라 가장 가까운 탭 자리로 간다', () => {
    seed(12);
    render(<TabBar group={0} />);
    // x = 487: t4(366~486)와 t5(488~608) 사이 틈 — 탭이 아니라 탭 구역이 받는다.
    drop(strip(), 487, 't1');
    const order = ws().tabs.map((t) => t.id);
    expect(order.indexOf('t1')).toBeGreaterThanOrEqual(3);
    expect(order.indexOf('t1')).toBeLessThanOrEqual(4);
    expect(order[11]).toBe('t12');
  });
});

describe('넘침 버튼에는 놓을 수 없다', () => {
  it('‹ › ˅ 위에서는 놓기를 받지 않는다(맨 뒤로 보내지 않는다)', () => {
    seed(12);
    render(<TabBar group={0} />);
    const over = (el: Element) => {
      const ev = createEvent.dragOver(el, { dataTransfer: { types: [TAB_MIME], getData: () => 't1' } });
      fireEvent(el, ev);
      return ev.defaultPrevented;
    };
    expect(over(list()!)).toBe(false);
    expect(over(right()!)).toBe(false);
    // + 와 그 옆 빈 곳은 전처럼 받는다(그 그룹의 맨 뒤로).
    expect(over(screen.getByLabelText('새로 연결'))).toBe(true);
  });
});

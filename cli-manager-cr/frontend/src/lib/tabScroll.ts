// 탭이 많아 넘칠 때의 계산 (D238). 근거: spec/ui/shell.md §2.1a, spec/ui/tokens.md §3.
// 화면 요소를 모르는 순수 함수만 둔다 — 탭 막대(screens/TabBar.tsx)가 쓴다.

/** 끌 때 저절로 스크롤되는 가장자리 폭(px). 탭 구역이 좁으면 너비의 1/4 까지. */
export const EDGE_PX = 28;
/** 끌 때 저절로 스크롤되는 속도(px/초). */
export const AUTO_SPEED = 500;
/** ‹ › 한 번에 옮기는 양: 보이는 너비의 이 비율, 그래도 이 값보다는 크게. */
export const PAGE_RATIO = 0.8;
export const PAGE_MIN = 120;
/** 탭 최소 폭(px, tokens.md). 탭 구역이 이보다 좁아질 것 같으면 ‹ › 를 숨기고 ˅ 만 둔다. */
export const TAB_MIN = 120;
/** 넘침 버튼 셋(‹ › ˅)이 차지하는 너비와 ˅ 하나만 있을 때의 너비(px): 버튼 22, 사이 2, 앞 여백 2, 뒤 간격 2. */
export const NAV_FULL = 74;
export const NAV_LIST_ONLY = 26;
/** 소수 픽셀 때문에 끝에 닿았는지 흔들리지 않게 두는 여유. */
const SLACK = 1;

export interface ScrollState {
  /** 내용이 보이는 너비보다 넓다. */
  overflow: boolean;
  /** 왼쪽으로 더 갈 곳이 없다. */
  atStart: boolean;
  /** 오른쪽으로 더 갈 곳이 없다. */
  atEnd: boolean;
  /** 넘침 버튼 셋을 다 두면 탭 구역이 탭 하나보다 좁아진다 — ˅ 만 둔다. */
  compact?: boolean;
}

/**
 * 스크롤 구역의 상태.
 * navWidth: 지금 넘침 버튼이 차지하고 있는 너비(없으면 0). 넘침은 **버튼이 없을 때의 너비**로 판정한다 —
 * 버튼이 나오면 탭 구역이 그만큼 줄기 때문에, 지금 너비로 판정하면 같은 탭 수·창 너비에서도 지나온 길에 따라 버튼이 남는다.
 */
export function scrollState(scrollLeft: number, clientWidth: number, scrollWidth: number, navWidth = 0): ScrollState {
  const full = clientWidth + Math.max(0, navWidth);
  if (!(scrollWidth - full > SLACK)) return { overflow: false, atStart: true, atEnd: true, compact: false };
  const max = scrollWidth - clientWidth;
  return { overflow: true, atStart: scrollLeft <= SLACK, atEnd: scrollLeft >= max - SLACK, compact: full - NAV_FULL < TAB_MIN };
}

/**
 * 선택 탭 **자신**이 다른 탭들 사이에서 자리를 옮겼는가(Ctrl+Shift+←/→, 끌어서 옮김).
 * 앞뒤 목록에 모두 있는 탭만 놓고, 선택 탭보다 앞에 있는 탭의 집합이 달라졌으면 옮긴 것이다.
 * 다른 탭이 닫히거나 새로 생긴 것, 선택 탭을 건너지 않는 순서 바꿈은 옮긴 것이 아니다.
 */
export function activeMoved(prev: readonly string[], next: readonly string[], activeId: string | null): boolean {
  if (!activeId) return false;
  const pi = prev.indexOf(activeId);
  const ni = next.indexOf(activeId);
  if (pi < 0 || ni < 0) return false;
  const nextSet = new Set(next);
  const prevSet = new Set(prev);
  const before = prev.slice(0, pi).filter((id) => nextSet.has(id));
  const after = new Set(next.slice(0, ni).filter((id) => prevSet.has(id)));
  return before.length !== after.size || before.some((id) => !after.has(id));
}

/**
 * 항목 [itemStart, itemEnd] 가 보이는 구간 [viewStart, viewEnd] 에 다 들어오려면 스크롤을 얼마나 옮겨야 하나.
 * 이미 다 보이면 0. 항목이 보이는 구간보다 넓으면 앞쪽을 맞춘다. 음수 = 왼쪽으로.
 */
export function revealDelta(viewStart: number, viewEnd: number, itemStart: number, itemEnd: number): number {
  if (itemStart < viewStart) return itemStart - viewStart;
  if (itemEnd > viewEnd) return Math.min(itemEnd - viewEnd, itemStart - viewStart);
  return 0;
}

/** ‹ › 한 번에 옮기는 양(px). */
export function pageStep(clientWidth: number): number {
  return Math.max(PAGE_MIN, Math.round(clientWidth * PAGE_RATIO));
}

/**
 * 휠 한 번에 좌우로 옮길 양(px). 세로 휠도 좌우 스크롤로 쓴다 — 더 크게 움직인 축을 따른다(아래·오른쪽이 양수).
 * 탭 구역은 브라우저가 스스로 스크롤하지 않는 구역이라(끌 때의 브라우저 자동 스크롤을 막으려고) 가로 휠도 여기서 옮긴다.
 * deltaMode: 0 = px, 1 = 줄(40px), 2 = 쪽.
 */
export function wheelStep(deltaX: number, deltaY: number, deltaMode: number, clientWidth: number): number {
  const d = Math.abs(deltaX) > Math.abs(deltaY) ? deltaX : deltaY;
  if (!Number.isFinite(d) || d === 0) return 0;
  if (deltaMode === 1) return d * 40;
  if (deltaMode === 2) return d * pageStep(clientWidth);
  return d;
}

/**
 * 끄는 포인터가 탭 구역의 가장자리에 있으면 스크롤할 방향(-1 왼쪽, 1 오른쪽), 아니면 0.
 * 구역 밖이거나 그쪽으로 더 갈 곳이 없으면 0.
 */
export function edgeDirection(x: number, left: number, right: number, st: ScrollState): -1 | 0 | 1 {
  const width = right - left;
  if (!st.overflow || !(width > 0) || x < left || x > right) return 0;
  const edge = Math.min(EDGE_PX, width / 4);
  if (x - left <= edge) return st.atStart ? 0 : -1;
  if (right - x <= edge) return st.atEnd ? 0 : 1;
  return 0;
}

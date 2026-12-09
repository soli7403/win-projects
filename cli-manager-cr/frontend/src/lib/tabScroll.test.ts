// 탭이 많아 넘칠 때의 계산 (D238, spec/ui/shell.md §2.1a, 수용 S6a~S6k).
import { describe, expect, it } from 'vitest';
import { EDGE_PX, NAV_FULL, activeMoved, edgeDirection, pageStep, revealDelta, scrollState, wheelStep } from './tabScroll';

describe('scrollState', () => {
  it('내용이 보이는 너비 안에 들어가면 넘치지 않는다', () => {
    expect(scrollState(0, 600, 600)).toEqual({ overflow: false, atStart: true, atEnd: true, compact: false });
    expect(scrollState(0, 600, 480)).toEqual({ overflow: false, atStart: true, atEnd: true, compact: false });
  });
  it('소수 픽셀 1px 차이는 넘침으로 보지 않는다', () => {
    expect(scrollState(0, 600, 601).overflow).toBe(false);
    expect(scrollState(0, 600, 602).overflow).toBe(true);
  });
  it('맨 앞 · 가운데 · 맨 끝', () => {
    expect(scrollState(0, 600, 1000)).toEqual({ overflow: true, atStart: true, atEnd: false, compact: false });
    expect(scrollState(200, 600, 1000)).toEqual({ overflow: true, atStart: false, atEnd: false, compact: false });
    expect(scrollState(400, 600, 1000)).toEqual({ overflow: true, atStart: false, atEnd: true, compact: false });
  });
  it('끝에서 소수 픽셀이 모자라도 끝으로 본다', () => {
    expect(scrollState(399.4, 600, 1000).atEnd).toBe(true);
    expect(scrollState(0.6, 600, 1000).atStart).toBe(true);
  });
  it('크기를 아직 모르면(0) 넘치지 않는다', () => {
    expect(scrollState(0, 0, 0)).toEqual({ overflow: false, atStart: true, atEnd: true, compact: false });
  });
  it('넘침은 넘침 버튼이 없을 때의 너비로 판정한다 — 지나온 길에 따라 버튼이 남지 않게', () => {
    // 버튼이 나와 탭 구역이 526 으로 줄었지만, 버튼(74)을 없애면 내용 580 이 다 들어간다.
    expect(scrollState(0, 526, 580, NAV_FULL).overflow).toBe(false);
    // 버튼이 없을 때 580 이 600 에 들어가는 것과 같은 판정이다.
    expect(scrollState(0, 600, 580).overflow).toBe(false);
    // 버튼을 없애도 들어가지 않으면 넘침이고, 끝 판정은 지금 너비로 한다.
    expect(scrollState(134, 526, 660, NAV_FULL)).toEqual({ overflow: true, atStart: false, atEnd: true, compact: false });
  });
  it('버튼 셋을 두면 탭 구역이 탭 하나(120)보다 좁아지는 열에서는 ˅ 만 둔다', () => {
    expect(scrollState(0, 119, 500, NAV_FULL).compact).toBe(true); // 버튼 없이 193 → 셋을 두면 119
    expect(scrollState(0, 120, 500, NAV_FULL).compact).toBe(false);
    expect(scrollState(0, 150, 500).compact).toBe(true); // 버튼이 아직 없을 때도 같은 기준(150 − 74 < 120)
    expect(scrollState(0, 194, 500).compact).toBe(false);
  });
});

describe('activeMoved', () => {
  it('선택 탭이 이웃을 넘어 옮겨 가면 true', () => {
    expect(activeMoved(['a', 'b', 'c'], ['b', 'a', 'c'], 'a')).toBe(true);
    expect(activeMoved(['a', 'b', 'c'], ['b', 'c', 'a'], 'a')).toBe(true);
    expect(activeMoved(['a', 'b', 'c'], ['c', 'a', 'b'], 'c')).toBe(true);
  });
  it('다른 탭이 닫히거나 생긴 것은 옮긴 것이 아니다', () => {
    expect(activeMoved(['a', 'b', 'c'], ['b', 'c'], 'c')).toBe(false);
    expect(activeMoved(['a', 'b', 'c'], ['a', 'c'], 'c')).toBe(false);
    expect(activeMoved(['a', 'b'], ['a', 'b', 'x'], 'b')).toBe(false);
    expect(activeMoved(['a', 'b'], ['x', 'a', 'b'], 'b')).toBe(false);
  });
  it('선택 탭을 건너지 않는 순서 바꿈은 옮긴 것이 아니다', () => {
    expect(activeMoved(['a', 'b', 'c', 'd'], ['b', 'a', 'c', 'd'], 'd')).toBe(false);
    expect(activeMoved(['a', 'b', 'c', 'd'], ['a', 'c', 'd', 'b'], 'a')).toBe(false);
  });
  it('순서가 같거나 선택 탭이 없으면 false', () => {
    expect(activeMoved(['a', 'b'], ['a', 'b'], 'a')).toBe(false);
    expect(activeMoved(['a', 'b'], ['a', 'b'], null)).toBe(false);
    expect(activeMoved(['a', 'b'], ['a', 'b'], 'x')).toBe(false);
    expect(activeMoved([], ['a'], 'a')).toBe(false);
  });
});

describe('revealDelta', () => {
  it('이미 다 보이면 움직이지 않는다', () => {
    expect(revealDelta(0, 600, 100, 220)).toBe(0);
    expect(revealDelta(0, 600, 0, 120)).toBe(0);
    expect(revealDelta(0, 600, 480, 600)).toBe(0);
  });
  it('왼쪽으로 잘렸으면 앞쪽이 맞도록 왼쪽으로', () => {
    expect(revealDelta(0, 600, -50, 70)).toBe(-50);
    expect(revealDelta(0, 600, -400, -280)).toBe(-400);
  });
  it('오른쪽으로 잘렸으면 끝이 맞도록 오른쪽으로 — 필요한 만큼만', () => {
    expect(revealDelta(0, 600, 550, 670)).toBe(70);
    expect(revealDelta(0, 600, 900, 1020)).toBe(420);
  });
  it('항목이 보이는 구간보다 넓으면 앞쪽을 맞춘다', () => {
    expect(revealDelta(0, 100, 40, 260)).toBe(40);
  });
  it('보이는 구간이 0 에서 시작하지 않아도 같다', () => {
    expect(revealDelta(300, 900, 850, 970)).toBe(70);
    expect(revealDelta(300, 900, 250, 370)).toBe(-50);
  });
});

describe('pageStep', () => {
  it('보이는 너비의 80%, 그래도 120px 보다는 크게', () => {
    expect(pageStep(600)).toBe(480);
    expect(pageStep(100)).toBe(120);
    expect(pageStep(0)).toBe(120);
  });
});

describe('wheelStep', () => {
  it('세로 휠을 좌우로: 아래로 굴리면 오른쪽', () => {
    expect(wheelStep(0, 100, 0, 600)).toBe(100);
    expect(wheelStep(0, -100, 0, 600)).toBe(-100);
  });
  it('줄 단위·쪽 단위 휠', () => {
    expect(wheelStep(0, 3, 1, 600)).toBe(120);
    expect(wheelStep(0, -1, 2, 600)).toBe(-480);
  });
  it('가로 휠(터치패드·Shift+휠)도 옮긴다 — 더 크게 움직인 축을 따른다', () => {
    expect(wheelStep(100, 0, 0, 600)).toBe(100);
    expect(wheelStep(-80, 30, 0, 600)).toBe(-80);
    expect(wheelStep(30, 30, 0, 600)).toBe(30);
    expect(wheelStep(20, -90, 0, 600)).toBe(-90);
  });
  it('움직임이 없거나 값이 이상하면 0', () => {
    expect(wheelStep(0, 0, 0, 600)).toBe(0);
    expect(wheelStep(0, Number.NaN, 0, 600)).toBe(0);
    expect(wheelStep(Number.NaN, 0, 0, 600)).toBe(0);
    expect(wheelStep(0, Number.POSITIVE_INFINITY, 0, 600)).toBe(0);
  });
});

describe('edgeDirection', () => {
  const mid = { overflow: true, atStart: false, atEnd: false };
  it('가장자리 28px 안이면 그쪽으로', () => {
    expect(edgeDirection(100, 100, 700, mid)).toBe(-1);
    expect(edgeDirection(100 + EDGE_PX, 100, 700, mid)).toBe(-1);
    expect(edgeDirection(100 + EDGE_PX + 1, 100, 700, mid)).toBe(0);
    expect(edgeDirection(700 - EDGE_PX, 100, 700, mid)).toBe(1);
    expect(edgeDirection(700 - EDGE_PX - 1, 100, 700, mid)).toBe(0);
    expect(edgeDirection(400, 100, 700, mid)).toBe(0);
  });
  it('더 갈 곳이 없는 쪽으로는 움직이지 않는다', () => {
    expect(edgeDirection(105, 100, 700, { overflow: true, atStart: true, atEnd: false })).toBe(0);
    expect(edgeDirection(695, 100, 700, { overflow: true, atStart: false, atEnd: true })).toBe(0);
  });
  it('넘치지 않거나 구역 밖이면 0', () => {
    expect(edgeDirection(105, 100, 700, { overflow: false, atStart: true, atEnd: true })).toBe(0);
    expect(edgeDirection(99, 100, 700, mid)).toBe(0);
    expect(edgeDirection(701, 100, 700, mid)).toBe(0);
  });
  it('구역이 좁으면 가장자리는 너비의 1/4 — 가운데 절반은 스크롤하지 않는다', () => {
    // 너비 40 → 가장자리 10
    expect(edgeDirection(10, 0, 40, mid)).toBe(-1);
    expect(edgeDirection(11, 0, 40, mid)).toBe(0);
    expect(edgeDirection(29, 0, 40, mid)).toBe(0);
    expect(edgeDirection(30, 0, 40, mid)).toBe(1);
  });
  it('너비가 0 이면 0', () => {
    expect(edgeDirection(0, 0, 0, mid)).toBe(0);
  });
});

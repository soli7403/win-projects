package main

// 보조 창(모니터 창·통합 로그 창) 자석 붙이기 (spec/ui/monitor.md §3, D184 · spec/ui/merged-log.md §4, D189):
// 보조 창을 본창 가장자리 가까이에 놓으면 그쪽에 붙는다. 다른 보조 창이 이미 붙은 쪽에는 붙지 않는다.
// 아래 설명과 이름의 "모니터 창"은 보조 창 하나를 뜻한다.
//   - 좌우에 붙으면 본창 높이에 맞추고(모니터 창 폭은 그대로), 상하에 붙으면 본창 폭에 맞춘다(높이는 그대로).
//   - 붙은 동안 본창을 옮기거나 크기를 바꾸면 따라간다. 멀리 끌어 놓으면 떨어진다.
// 좌표는 화면 픽셀이고 "보이는 창 테두리" 기준이다(Windows 의 보이지 않는 크기 조절 테두리를 뺀 것 — main_dock_windows.go).

// G_ciDockSnap 은 붙는 거리(픽셀)다.
const G_ciDockSnap = 24

// 붙은 쪽(모니터 창이 본창의 어느 쪽에 있는지). 빈 문자열은 떠 있음.
const (
	g_cszDockLeft   = "left"
	g_cszDockRight  = "right"
	g_cszDockTop    = "top"
	g_cszDockBottom = "bottom"
)

// rect 는 창의 보이는 사각형이다.
type rect struct {
	X, Y, W, H int
}

func (r rect) right() int  { return r.X + r.W }
func (r rect) bottom() int { return r.Y + r.H }

func absInt(i int) int {
	if i < 0 {
		return -i
	}
	return i
}

// overlap 은 두 구간 [a0,a1)·[b0,b1) 이 겹치는 길이다.
func overlap(a0, a1, b0, b1 int) int {
	lo, hi := a0, a1
	if b0 > lo {
		lo = b0
	}
	if b1 < hi {
		hi = b1
	}
	if hi < lo {
		return 0
	}
	return hi - lo
}

// snapSide 는 모니터 창(mon)의 가장자리가 본창(main) 가장자리에서 iSnap 안에 있으면 그쪽을, 아니면 "" 을 돌려준다.
// 두 경우를 본다: ① 바깥 — 모니터 창을 본창 바깥 가장자리 옆에 놓음(모니터 오른쪽 끝 ≈ 본창 왼쪽 끝 → left)
// ② 안쪽 — 모니터 창을 본창 위에 겹쳐 그 가장자리에 맞춰 놓음(모니터 오른쪽 끝 ≈ 본창 오른쪽 끝 → right).
// 화면에 본창 바깥 자리가 모자라면 사용자는 ②처럼 놓는다(2026-12-03 사용자 보고 "마그네틱 기능이 안되는데?").
// 그 가장자리를 따라 조금이라도 겹쳐 있어야 한다. 여러 쪽이 가까우면 가장 가까운 쪽.
// mBlocked 의 쪽(다른 보조 창이 이미 붙은 쪽, D189)에는 붙지 않는다. nil 이면 막힌 쪽 없음.
func snapSide(mon rect, main rect, iSnap int, mBlocked map[string]bool) string {
	szBest, iBest := "", iSnap+1
	try := func(szSide string, iDist int, iOver int) {
		if iOver > 0 && iDist <= iSnap && iDist < iBest && !mBlocked[szSide] {
			szBest, iBest = szSide, iDist
		}
	}
	iVert := overlap(mon.Y, mon.bottom(), main.Y, main.bottom())
	iHorz := overlap(mon.X, mon.right(), main.X, main.right())
	// ① 바깥
	try(g_cszDockLeft, absInt(mon.right()-main.X), iVert)
	try(g_cszDockRight, absInt(mon.X-main.right()), iVert)
	try(g_cszDockTop, absInt(mon.bottom()-main.Y), iHorz)
	try(g_cszDockBottom, absInt(mon.Y-main.bottom()), iHorz)
	// ② 안쪽(겹쳐 있을 때만)
	if iVert > 0 && iHorz > 0 {
		try(g_cszDockLeft, absInt(mon.X-main.X), iVert)
		try(g_cszDockRight, absInt(mon.right()-main.right()), iVert)
		try(g_cszDockTop, absInt(mon.Y-main.Y), iHorz)
		try(g_cszDockBottom, absInt(mon.bottom()-main.bottom()), iHorz)
	}
	return szBest
}

// magnetSnap 은 끄는 도중의 일반 자석 창 동작이다(2026-12-03 사용자 "일반적인 자석 창처럼 만들어줘", D184):
// 모니터 창(mon)의 가장자리가 본창(main)의 바깥 가장자리에 iSnap 안으로 다가가면 크기는 그대로 둔 채 딱 붙인다.
//   - 가로(왼쪽·오른쪽)와 세로(위·아래)를 따로 본다 — 모서리에서는 둘 다 붙는다.
//   - 붙은 변을 따라 끝도 맞춘다(좌우로 붙었으면 위끝·아래끝, 상하로 붙었으면 왼끝·오른끝이 iSnap 안이면).
//
// 돌려주는 값: 붙인 사각형, 붙은 쪽(둘 다면 더 가까운 쪽, 없으면 "").
// mBlocked 의 쪽(다른 보조 창이 이미 붙은 쪽, D189)은 당기지 않는다. nil 이면 막힌 쪽 없음.
func magnetSnap(mon rect, main rect, iSnap int, mBlocked map[string]bool) (rect, string) {
	r := mon
	// 그 변을 따라 가까이 있어야 한다(조금 떨어져 있어도 iSnap 안이면).
	bNearVert := overlap(mon.Y-iSnap, mon.bottom()+iSnap, main.Y, main.bottom()) > 0
	bNearHorz := overlap(mon.X-iSnap, mon.right()+iSnap, main.X, main.right()) > 0

	szSideX, iDx := "", 0
	if bNearVert {
		if d := main.X - mon.right(); absInt(d) <= iSnap && !mBlocked[g_cszDockLeft] { // 모니터 오른쪽 끝 → 본창 왼쪽 끝
			szSideX, iDx = g_cszDockLeft, d
		}
		if d := main.right() - mon.X; absInt(d) <= iSnap && !mBlocked[g_cszDockRight] && (szSideX == "" || absInt(d) < absInt(iDx)) {
			szSideX, iDx = g_cszDockRight, d
		}
	}
	szSideY, iDy := "", 0
	if bNearHorz {
		if d := main.Y - mon.bottom(); absInt(d) <= iSnap && !mBlocked[g_cszDockTop] {
			szSideY, iDy = g_cszDockTop, d
		}
		if d := main.bottom() - mon.Y; absInt(d) <= iSnap && !mBlocked[g_cszDockBottom] && (szSideY == "" || absInt(d) < absInt(iDy)) {
			szSideY, iDy = g_cszDockBottom, d
		}
	}
	if szSideX != "" {
		r.X += iDx
	}
	if szSideY != "" {
		r.Y += iDy
	}
	szSide := szSideX
	if szSideY != "" && (szSideX == "" || absInt(iDy) < absInt(iDx)) {
		szSide = szSideY
	}
	// 붙은 변을 따라 끝 맞추기(모서리에서 둘 다 붙었으면 하지 않는다)
	switch {
	case szSideX != "" && szSideY == "":
		if absInt(r.Y-main.Y) <= iSnap {
			r.Y = main.Y
		} else if absInt(r.bottom()-main.bottom()) <= iSnap {
			r.Y = main.bottom() - r.H
		}
	case szSideY != "" && szSideX == "":
		if absInt(r.X-main.X) <= iSnap {
			r.X = main.X
		} else if absInt(r.right()-main.right()) <= iSnap {
			r.X = main.right() - r.W
		}
	}
	return r, szSide
}

// slotSize 는 지금 배치(szFrom)에서 칸 하나(서버 하나의 CPU·메모리 그래프)의 크기다.
// 떠 있음 = 3열×2행, 좌우에 붙음 = 세로 6행, 상하에 붙음 = 가로 6열(MonitorWindow.tsx 의 배치와 같다).
func slotSize(szFrom string, mon rect) (int, int) {
	switch szFrom {
	case g_cszDockLeft, g_cszDockRight:
		return mon.W, mon.H / 6
	case g_cszDockTop, g_cszDockBottom:
		return mon.W / 6, mon.H
	}
	return mon.W / 3, mon.H / 2
}

// fitDock 은 붙인 모습을 화면 작업 영역(work) 안에 맞춘다. 본창 바깥 자리가 모자라면:
//  1. 모니터 창을 남은 자리로 줄이고(최소 iMinW·iMinH 까지),
//  2. 그래도 모자라면 bShrinkMain 일 때 본창을 줄여 자리를 만든다(본창 최소 iMainMinW·iMainMinH 까지).
//
// 돌려주는 값: 모니터 사각형, 본창 사각형(바뀌었으면 bMainChanged), 붙일 수 있는지.
func fitDock(szSide string, mon rect, main rect, work rect, iMinW, iMinH, iMainMinW, iMainMinH int, bShrinkMain bool) (rect, rect, bool, bool) {
	monW, monH := maxInt(mon.W, iMinW), maxInt(mon.H, iMinH)
	switch szSide {
	case g_cszDockLeft, g_cszDockRight:
		iSpace := work.right() - main.right()
		if szSide == g_cszDockLeft {
			iSpace = main.X - work.X
		}
		bMainChanged := false
		if monW > iSpace {
			if iSpace >= iMinW || !bShrinkMain {
				monW = maxInt(iSpace, iMinW) // 줄일 수 없으면 최소 크기로(화면 밖으로 조금 나갈 수 있음)
			} else {
				// 본창을 줄일 때는 모니터 폭을 본창의 1/4 로 제한한다(한 줄 세로 배치에 넓을 필요가 없다)
				monW = minInt(monW, maxInt(iMinW, main.W/4))
				iGive := maxInt(0, minInt(monW-iSpace, main.W-iMainMinW)) // 본창이 내어 줄 폭
				if iSpace+iGive < iMinW {
					return mon, main, false, false
				}
				monW = iSpace + iGive
				main.W -= iGive
				if szSide == g_cszDockLeft {
					main.X += iGive
				}
				bMainChanged = true
			}
		}
		r := rect{X: main.right(), Y: main.Y, W: monW, H: maxInt(main.H, iMinH)}
		if szSide == g_cszDockLeft {
			r.X = main.X - monW
		}
		return r, main, bMainChanged, true
	case g_cszDockTop, g_cszDockBottom:
		iSpace := work.bottom() - main.bottom()
		if szSide == g_cszDockTop {
			iSpace = main.Y - work.Y
		}
		bMainChanged := false
		if monH > iSpace {
			if iSpace >= iMinH || !bShrinkMain {
				monH = maxInt(iSpace, iMinH)
			} else {
				monH = minInt(monH, maxInt(iMinH, main.H/3)) // 위아래는 본창 높이의 1/3 까지
				iGive := maxInt(0, minInt(monH-iSpace, main.H-iMainMinH))
				if iSpace+iGive < iMinH {
					return mon, main, false, false
				}
				monH = iSpace + iGive
				main.H -= iGive
				if szSide == g_cszDockTop {
					main.Y += iGive
				}
				bMainChanged = true
			}
		}
		r := rect{X: main.X, Y: main.bottom(), W: maxInt(main.W, iMinW), H: monH}
		if szSide == g_cszDockTop {
			r.Y = main.Y - monH
		}
		return r, main, bMainChanged, true
	}
	return mon, main, false, false
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// isDockSide 는 저장된 값이 붙은 쪽 이름인지다.
func isDockSide(sz string) bool {
	return sz == g_cszDockLeft || sz == g_cszDockRight || sz == g_cszDockTop || sz == g_cszDockBottom
}

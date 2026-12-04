package main

import "testing"

// 본창 (100,100) 1000×600 → 오른쪽 1100, 아래 700.
var g_rcMain = rect{X: 100, Y: 100, W: 1000, H: 600}

func TestSnapSide(t *testing.T) {
	cases := []struct {
		szName string
		mon    rect
		szWant string
	}{
		{"바깥 왼쪽", rect{X: -210, Y: 300, W: 300, H: 200}, g_cszDockLeft},
		{"바깥 오른쪽", rect{X: 1115, Y: 150, W: 300, H: 200}, g_cszDockRight},
		{"바깥 위", rect{X: 400, Y: -105, W: 500, H: 200}, g_cszDockTop},
		{"바깥 아래", rect{X: 400, Y: 720, W: 500, H: 200}, g_cszDockBottom},
		{"너무 멂", rect{X: 1200, Y: 150, W: 300, H: 200}, ""},
		{"가장자리를 따라 안 겹침", rect{X: 1105, Y: 900, W: 300, H: 200}, ""},
		{"두 쪽이 가까우면 더 가까운 쪽", rect{X: 1090, Y: 695, W: 300, H: 200}, g_cszDockBottom},
		// 사용자 보고 상황: 본창 위에 겹쳐 오른쪽 끝을 본창 오른쪽 끝에 맞춤
		{"안쪽 오른쪽", rect{X: 600, Y: 350, W: 507, H: 200}, g_cszDockRight},
		{"안쪽 왼쪽", rect{X: 110, Y: 300, W: 300, H: 150}, g_cszDockLeft},
		{"안쪽 아래", rect{X: 400, Y: 495, W: 300, H: 200}, g_cszDockBottom},
		{"안쪽 가운데는 안 붙음", rect{X: 400, Y: 300, W: 300, H: 200}, ""},
	}
	for _, tc := range cases {
		if szGot := snapSide(tc.mon, g_rcMain, G_ciDockSnap, nil); szGot != tc.szWant {
			t.Errorf("%s: got %q want %q", tc.szName, szGot, tc.szWant)
		}
	}
}

func TestFitDock(t *testing.T) {
	wide := rect{X: 0, Y: 0, W: 3000, H: 2000}
	mon := rect{W: 320, H: 240}
	// 자리가 넉넉하면 모니터 크기 그대로, 본창 높이·폭에 맞춤
	if r, _, bChanged, bOk := fitDock(g_cszDockRight, mon, g_rcMain, wide, 260, 160, 900, 560, true); !bOk || bChanged || r != (rect{X: 1100, Y: 100, W: 320, H: 600}) {
		t.Errorf("right roomy = %+v %v %v", r, bChanged, bOk)
	}
	if r, _, _, _ := fitDock(g_cszDockLeft, mon, g_rcMain, rect{X: -1000, Y: 0, W: 4000, H: 2000}, 260, 160, 900, 560, true); r != (rect{X: -220, Y: 100, W: 320, H: 600}) {
		t.Errorf("left roomy = %+v", r)
	}
	if r, _, _, _ := fitDock(g_cszDockBottom, mon, g_rcMain, wide, 260, 160, 900, 560, true); r != (rect{X: 100, Y: 700, W: 1000, H: 240}) {
		t.Errorf("bottom roomy = %+v", r)
	}
	// 오른쪽 자리 300 → 모니터를 300 으로 줄인다(최소 260 보다 큼)
	work := rect{X: 0, Y: 0, W: 1400, H: 1000}
	if r, _, bChanged, _ := fitDock(g_cszDockRight, rect{W: 500, H: 240}, g_rcMain, work, 260, 160, 900, 560, true); bChanged || r.W != 300 || r.X != 1100 {
		t.Errorf("shrink monitor = %+v %v", r, bChanged)
	}
	// 오른쪽 자리 100 → 본창을 줄여 자리를 만든다(본창 최소 900: 1000→900 이면 100 더 → 모니터 200 < 260 이라 실패)
	work = rect{X: 0, Y: 0, W: 1200, H: 1000}
	if _, _, _, bOk := fitDock(g_cszDockRight, rect{W: 500, H: 240}, g_rcMain, work, 260, 160, 900, 560, true); bOk {
		t.Error("should fail when even the shrunk main leaves no room")
	}
	// 본창이 더 넓으면(1400) 내어 줄 수 있다: 모니터는 본창의 1/4(350)로 제한, 자리 100 + 본창 250
	bigMain := rect{X: 100, Y: 100, W: 1400, H: 600}
	work = rect{X: 0, Y: 0, W: 1600, H: 1000}
	r, newMain, bChanged, bOk := fitDock(g_cszDockRight, rect{W: 500, H: 240}, bigMain, work, 260, 160, 900, 560, true)
	if !bOk || !bChanged || newMain.W != 1150 || r.X != 1250 || r.W != 350 || r.right() != work.right() {
		t.Errorf("make room = mon %+v main %+v %v %v", r, newMain, bChanged, bOk)
	}
	// 본창을 따라갈 때는 본창을 건드리지 않는다
	if _, m, bChanged, bOk := fitDock(g_cszDockRight, rect{W: 500, H: 240}, bigMain, work, 260, 160, 900, 560, false); !bOk || bChanged || m != bigMain {
		t.Errorf("follow must not touch main: %+v %v", m, bChanged)
	}
	// 왼쪽에 자리를 만들면 본창이 오른쪽으로 밀린다
	r, newMain, _, _ = fitDock(g_cszDockLeft, rect{W: 500, H: 240}, rect{X: 100, Y: 100, W: 1400, H: 600}, rect{X: 0, Y: 0, W: 1600, H: 1000}, 260, 160, 900, 560, true)
	if r.X != 0 || r.W != 350 || newMain.X != 350 || newMain.right() != 1500 {
		t.Errorf("left make room = mon %+v main %+v", r, newMain)
	}
	if !isDockSide("left") || isDockSide("middle") || isDockSide("") {
		t.Error("isDockSide")
	}
}

func TestMagnetSnap(t *testing.T) {
	cases := []struct {
		szName string
		mon    rect
		want   rect
		szSide string
	}{
		// 본창 (100,100)-(1100,700)
		{"오른쪽 바깥에 다가감 → 딱 붙고 크기 그대로", rect{X: 1115, Y: 300, W: 300, H: 200}, rect{X: 1100, Y: 300, W: 300, H: 200}, g_cszDockRight},
		{"왼쪽 바깥(겹쳐 들어와도 iSnap 안이면)", rect{X: -190, Y: 300, W: 300, H: 200}, rect{X: -200, Y: 300, W: 300, H: 200}, g_cszDockLeft},
		{"아래 바깥 + 왼끝 맞춤", rect{X: 110, Y: 715, W: 500, H: 200}, rect{X: 100, Y: 700, W: 500, H: 200}, g_cszDockBottom},
		{"위 바깥 + 오른끝 맞춤", rect{X: 590, Y: -90, W: 500, H: 200}, rect{X: 600, Y: -100, W: 500, H: 200}, g_cszDockTop},
		{"오른쪽 + 위끝 맞춤", rect{X: 1110, Y: 112, W: 300, H: 200}, rect{X: 1100, Y: 100, W: 300, H: 200}, g_cszDockRight},
		{"멀면 그대로", rect{X: 1200, Y: 300, W: 300, H: 200}, rect{X: 1200, Y: 300, W: 300, H: 200}, ""},
		{"변을 따라 멀면(세로로 떨어짐) 안 붙음", rect{X: 1105, Y: 800, W: 300, H: 200}, rect{X: 1105, Y: 800, W: 300, H: 200}, ""},
		{"모서리: 둘 다 붙고 더 가까운 쪽", rect{X: 1110, Y: 705, W: 300, H: 200}, rect{X: 1100, Y: 700, W: 300, H: 200}, g_cszDockBottom},
	}
	for _, tc := range cases {
		got, szSide := magnetSnap(tc.mon, g_rcMain, G_ciDockSnap, nil)
		if got != tc.want || szSide != tc.szSide {
			t.Errorf("%s: got %+v %q want %+v %q", tc.szName, got, szSide, tc.want, tc.szSide)
		}
	}
}

func TestSlotSize(t *testing.T) {
	mon := rect{W: 1200, H: 600}
	if w, h := slotSize("", mon); w != 400 || h != 300 {
		t.Errorf("floating 3x2 = %d %d", w, h)
	}
	if w, h := slotSize(g_cszDockTop, mon); w != 200 || h != 600 {
		t.Errorf("horizontal 6 = %d %d", w, h)
	}
	if w, h := slotSize(g_cszDockRight, mon); w != 1200 || h != 100 {
		t.Errorf("vertical 6 = %d %d", w, h)
	}
	if !bVertical(g_cszDockLeft) || bVertical(g_cszDockTop) || bVertical("") {
		t.Error("bVertical")
	}
}

// 다른 보조 창이 이미 붙은 쪽에는 붙지 않는다(D189): 그쪽은 당기지 않고, 다른 쪽은 그대로 붙는다.
func TestDockBlockedSide(t *testing.T) {
	mBlocked := map[string]bool{g_cszDockRight: true}
	if szGot := snapSide(rect{X: 1115, Y: 150, W: 300, H: 200}, g_rcMain, G_ciDockSnap, mBlocked); szGot != "" {
		t.Errorf("blocked right: got %q", szGot)
	}
	if szGot := snapSide(rect{X: -210, Y: 300, W: 300, H: 200}, g_rcMain, G_ciDockSnap, mBlocked); szGot != g_cszDockLeft {
		t.Errorf("left still docks: got %q", szGot)
	}
	// 오른쪽·아래 모서리: 오른쪽이 막혔으면 아래로만 붙고 가로 위치는 그대로
	got, szSide := magnetSnap(rect{X: 1110, Y: 705, W: 300, H: 200}, g_rcMain, G_ciDockSnap, mBlocked)
	if szSide != g_cszDockBottom || got != (rect{X: 1110, Y: 700, W: 300, H: 200}) {
		t.Errorf("corner with blocked right: got %+v %q", got, szSide)
	}
	mon := rect{X: 1115, Y: 300, W: 300, H: 200}
	if got, szSide := magnetSnap(mon, g_rcMain, G_ciDockSnap, mBlocked); szSide != "" || got != mon {
		t.Errorf("blocked right must not pull: got %+v %q", got, szSide)
	}
}

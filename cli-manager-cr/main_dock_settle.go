//go:build !windows

package main

import (
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// Windows 밖(맥 등)의 자석 붙이기 (D184·D189, D208):
// 맥에는 "끌기를 놓았다"는 창 이벤트가 없고, 옮기거나 크기를 바꾸는 동안 WindowDidMove·WindowDidResize 만 온다.
// 그래서 이 이벤트가 g_cdurDragSettle 동안 멈추고 왼쪽 마우스 버튼이 떼어져 있으면 놓은 것으로 보고 붙일지 정한다.
// 끄는 도중에는 붙지 않는다(창 서버가 옮기는 창의 자리를 바꾸면 끌기와 다툰다) — 놓으면 그 자리에서 붙는다.

// g_cdurDragSettle 은 움직임이 멈춘 뒤 놓은 것으로 보기까지 기다리는 시간이다.
const g_cdurDragSettle = 180 * time.Millisecond

// dragSettle 은 창 하나의 "움직임이 멈추면 부르기" 타이머다.
type dragSettle struct {
	mtxTimer sync.Mutex
	pTimer   *time.Timer
}

// arm 은 타이머를 처음부터 다시 건다(이미 걸려 있으면 멈추고 새로).
func (pSettle *dragSettle) arm(fnFire func()) {
	pSettle.mtxTimer.Lock()
	defer pSettle.mtxTimer.Unlock()
	if pSettle.pTimer != nil {
		pSettle.pTimer.Stop()
	}
	pSettle.pTimer = time.AfterFunc(g_cdurDragSettle, fnFire)
}

// watchDragEnd 는 보조 창이 옮겨지거나 크기가 바뀐 뒤 움직임이 멈추고 마우스를 놓으면 settleDrop 을 부르게 한다.
func watchDragEnd(pAux *auxWindow, pWin *application.WebviewWindow) {
	pSettle := &dragSettle{}
	var fnFire func()
	fnFire = func() {
		if pAux.current() != pWin {
			return // 창이 닫혔거나 새 창으로 바뀌었다
		}
		if mouseButtonDown() {
			pSettle.arm(fnFire) // 아직 끄는 중(잠깐 멈춤) — 놓을 때까지 기다린다
			return
		}
		pAux.settleDrop(pWin)
	}
	fnMoved := func(*application.WindowEvent) { pSettle.arm(fnFire) }
	pWin.OnWindowEvent(events.Common.WindowDidMove, fnMoved)
	pWin.OnWindowEvent(events.Common.WindowDidResize, fnMoved)
}

// settleDrop 은 놓은 자리로 붙일 쪽을 정해 Windows 의 끄는 도중 자석과 같은 길(applyDrop)로 넘긴다 —
// 모니터 창을 칸 하나 크기로 줄이거나 떼면 되돌리는 것도 같다. 본창 따라가기·다른 settle 과 겹치지 않게 mtxDock 을 잡는다.
func (pAux *auxWindow) settleDrop(pWin *application.WebviewWindow) {
	pAux.mtxDock.Lock()
	defer pAux.mtxDock.Unlock()
	if pAux.current() != pWin {
		return
	}
	mon, bOk := visibleRect(pWin)
	if !bOk {
		return
	}
	pAux.mtxData.Lock()
	szDock, last := pAux.szDock, pAux.lastDock
	pAux.mtxData.Unlock()
	if szDock != "" && mon == last {
		return // 프로그램이 맞춘 자리 그대로(붙이기·본창 따라가기) — 할 일 없음
	}
	if szDock != "" && resizedInPlace(mon, last) {
		pAux.dockTo(pWin, szDock, true) // 붙은 채로 크기만 바꿨다 — 그쪽에 다시 맞춘다
		return
	}
	szSide := ""
	if main, bMain := pAux.mainUsable(); bMain {
		szSide = snapSide(mon, main, G_ciDockSnap, pAux.blockedSides())
	}
	pAux.applyDrop(pWin, szDock, szSide)
}

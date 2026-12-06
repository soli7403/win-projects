//go:build windows

package main

import (
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// watchDragEnd 는 보조 창을 끌거나 크기를 바꾼 뒤 놓았을 때(WM_EXITSIZEMOVE) onDragEnd 를 부르게 한다.
// 끄는 도중의 자석은 dockInterceptor(WM_MOVING) 가 한다.
func watchDragEnd(pAux *auxWindow, pWin *application.WebviewWindow) {
	pWin.OnWindowEvent(events.Windows.WindowEndMove, func(*application.WindowEvent) { pAux.onDragEnd(pWin) })
	pWin.OnWindowEvent(events.Windows.WindowEndResize, func(*application.WindowEvent) { pAux.onDragEnd(pWin) })
}

// Windows 10/11 창에는 보이지 않는 크기 조절 테두리(좌·우·아래 약 7px)가 있어 GetWindowRect 로 맞대면 틈이 생긴다.
// DWM 의 "확장 프레임 경계"(보이는 테두리)로 재고, 그 차이만큼 더해 SetWindowPos 한다. 단위는 실제 화면 픽셀.

var (
	g_procGetWindowRect = syscall.NewLazyDLL("user32.dll").NewProc("GetWindowRect")
	g_procSetWindowPos  = syscall.NewLazyDLL("user32.dll").NewProc("SetWindowPos")
	g_procDwmGetAttr    = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
	g_procMonitorFromWn = syscall.NewLazyDLL("user32.dll").NewProc("MonitorFromWindow")
	g_procGetMonitorInf = syscall.NewLazyDLL("user32.dll").NewProc("GetMonitorInfoW")
)

// monitorInfo 는 MONITORINFO 다.
type monitorInfo struct {
	cbSize    uint32
	rcMonitor winRect
	rcWork    winRect
	dwFlags   uint32
}

// workArea 는 창이 있는 모니터의 작업 영역(작업 표시줄 뺀 곳, 화면 픽셀)이다.
func workArea(pWin *application.WebviewWindow) (rect, bool) {
	if pWin == nil || pWin.NativeWindow() == nil {
		return rect{}, false
	}
	hMon, _, _ := g_procMonitorFromWn.Call(uintptr(pWin.NativeWindow()), 2) // MONITOR_DEFAULTTONEAREST
	if hMon == 0 {
		return rect{}, false
	}
	info := monitorInfo{cbSize: uint32(unsafe.Sizeof(monitorInfo{}))}
	if r, _, _ := g_procGetMonitorInf.Call(hMon, uintptr(unsafe.Pointer(&info))); r == 0 {
		return rect{}, false
	}
	w := info.rcWork
	return rect{X: int(w.iLeft), Y: int(w.iTop), W: int(w.iRight - w.iLeft), H: int(w.iBottom - w.iTop)}, true
}

const (
	g_ciDwmaExtendedFrameBounds = 9
	g_cuSwpNoZOrder             = 0x0004
	g_cuSwpNoActivate           = 0x0010
)

type winRect struct{ iLeft, iTop, iRight, iBottom int32 }

// outerAndVisible 는 창의 바깥 사각형(GetWindowRect)과 보이는 사각형(DWM)을 돌려준다. 실패하면 bOk=false.
func outerAndVisible(pWin *application.WebviewWindow) (winRect, winRect, uintptr, bool) {
	if pWin == nil {
		return winRect{}, winRect{}, 0, false
	}
	pNative := pWin.NativeWindow()
	if pNative == nil {
		return winRect{}, winRect{}, 0, false
	}
	hWnd := uintptr(pNative)
	var outer, visible winRect
	if r, _, _ := g_procGetWindowRect.Call(hWnd, uintptr(unsafe.Pointer(&outer))); r == 0 {
		return winRect{}, winRect{}, 0, false
	}
	visible = outer
	if errLoad := g_procDwmGetAttr.Find(); errLoad == nil {
		if hr, _, _ := g_procDwmGetAttr.Call(hWnd, g_ciDwmaExtendedFrameBounds, uintptr(unsafe.Pointer(&visible)), unsafe.Sizeof(visible)); hr != 0 {
			visible = outer
		}
	}
	return outer, visible, hWnd, true
}

// visibleRect 는 창의 보이는 사각형(화면 픽셀)이다.
func visibleRect(pWin *application.WebviewWindow) (rect, bool) {
	_, visible, _, bOk := outerAndVisible(pWin)
	if !bOk {
		return rect{}, false
	}
	return rect{X: int(visible.iLeft), Y: int(visible.iTop), W: int(visible.iRight - visible.iLeft), H: int(visible.iBottom - visible.iTop)}, true
}

// setVisibleRect 는 창의 보이는 사각형이 r 이 되게 옮기고 크기를 바꾼다(활성화하지 않음).
func setVisibleRect(pWin *application.WebviewWindow, r rect) {
	outer, visible, hWnd, bOk := outerAndVisible(pWin)
	if !bOk {
		return
	}
	iL := int(visible.iLeft - outer.iLeft)
	iT := int(visible.iTop - outer.iTop)
	iR := int(outer.iRight - visible.iRight)
	iB := int(outer.iBottom - visible.iBottom)
	application.InvokeSync(func() {
		_, _, _ = g_procSetWindowPos.Call(hWnd, 0, uintptr(r.X-iL), uintptr(r.Y-iT), uintptr(r.W+iL+iR), uintptr(r.H+iT+iB),
			g_cuSwpNoZOrder|g_cuSwpNoActivate)
	})
}

// physicalMinSize 는 모니터 창 최소 크기(논리 단위)를 화면 픽셀로 바꾼다.
func physicalMinSize(pWin *application.WebviewWindow, iW, iH int) (int, int) {
	if pWin == nil {
		return iW, iH
	}
	if pScreen, errScreen := pWin.GetScreen(); errScreen == nil && pScreen != nil && pScreen.ScaleFactor > 0 {
		return int(float32(iW) * pScreen.ScaleFactor), int(float32(iH) * pScreen.ScaleFactor)
	}
	return iW, iH
}

// g_cuWmMoving 은 WM_MOVING 이다(끄는 동안 창이 옮겨질 자리를 lParam 의 RECT 로 알려 주고, 고치면 그 자리로 간다).
const g_cuWmMoving = 0x0216

// dockInterceptor 는 Wails 의 창 메시지 가로채기(WindowsOptions.WndProcInterceptor)다.
// 보조 창(모니터 창·통합 로그 창)의 WM_MOVING 에서 자석 붙이기를 한다 — 끄는 도중에 본창 가장자리에 딱 붙는다(D184·D189).
// 메시지는 그대로 Wails 에 넘긴다(위치만 RECT 에서 고친다).
func dockInterceptor(fnWins func() []*auxWindow) func(hWnd uintptr, uiMsg uint32, wParam, lParam uintptr) (uintptr, bool) {
	return func(hWnd uintptr, uiMsg uint32, wParam, lParam uintptr) (uintptr, bool) {
		if uiMsg != g_cuWmMoving || lParam == 0 {
			return 0, false
		}
		for _, pAux := range fnWins() {
			// WM_MOVING 의 lParam 은 시스템이 준 RECT 의 주소다. uintptr 변수의 내용을 포인터로 다시 읽는다 —
			// unsafe.Pointer(lParam) 직접 변환은 go vet 이 막고, 이 메모리는 Go 가 관리하지 않으므로 GC 와 무관하다 (KI-021 ⑥).
			pRect := *(**winRect)(unsafe.Pointer(&lParam))
			if pAux != nil && pAux.onMoving(hWnd, pRect) {
				break
			}
		}
		return 0, false
	}
}

// onMoving 은 이 보조 창을 끄는 중 옮겨질 자리(pRect, 바깥 사각형)를 자석 붙이기로 고친다. 이 창의 메시지가 아니면 false.
func (pAux *auxWindow) onMoving(hWnd uintptr, pRect *winRect) bool {
	pWin := pAux.current()
	if pWin == nil || pWin.NativeWindow() == nil || uintptr(pWin.NativeWindow()) != hWnd {
		return false
	}
	outer, visible, _, bOk := outerAndVisible(pWin)
	if !bOk {
		return true
	}
	iL, iT := int(visible.iLeft-outer.iLeft), int(visible.iTop-outer.iTop)
	iR, iB := int(outer.iRight-visible.iRight), int(outer.iBottom-visible.iBottom)
	prop := rect{X: int(pRect.iLeft) + iL, Y: int(pRect.iTop) + iT,
		W: int(pRect.iRight-pRect.iLeft) - iL - iR, H: int(pRect.iBottom-pRect.iTop) - iT - iB}
	main, bMain := pAux.mainUsable()
	szSide := ""
	if bMain {
		iSnap, _ := physicalMinSize(pWin, G_ciDockSnap, 0)
		prop, szSide = magnetSnap(prop, main, iSnap, pAux.blockedSides())
	}
	pAux.mtxData.Lock()
	pAux.bMoving, pAux.szPending = true, szSide
	pAux.mtxData.Unlock()
	pRect.iLeft, pRect.iTop = int32(prop.X-iL), int32(prop.Y-iT)
	pRect.iRight, pRect.iBottom = int32(prop.right()+iR), int32(prop.bottom()+iB)
	return true
}

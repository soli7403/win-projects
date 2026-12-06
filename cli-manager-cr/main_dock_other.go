//go:build !windows && !darwin

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// Windows 밖에서는 Wails 의 창 경계를 그대로 쓴다(보이지 않는 테두리 보정 없음).

func visibleRect(pWin *application.WebviewWindow) (rect, bool) {
	if pWin == nil {
		return rect{}, false
	}
	b := pWin.Bounds()
	return rect{X: b.X, Y: b.Y, W: b.Width, H: b.Height}, true
}

func setVisibleRect(pWin *application.WebviewWindow, r rect) {
	if pWin != nil {
		pWin.SetBounds(application.Rect{X: r.X, Y: r.Y, Width: r.W, Height: r.H})
	}
}

func physicalMinSize(pWin *application.WebviewWindow, iW, iH int) (int, int) { return iW, iH }

func workArea(pWin *application.WebviewWindow) (rect, bool) {
	if pWin == nil {
		return rect{}, false
	}
	pScreen, errScreen := pWin.GetScreen()
	if errScreen != nil || pScreen == nil {
		return rect{}, false
	}
	w := pScreen.WorkArea
	return rect{X: w.X, Y: w.Y, W: w.Width, H: w.Height}, true
}

// mouseButtonDown 은 왼쪽 마우스 버튼이 눌려 있는지다. 여기서는 알 수 없어 false — 움직임이 멈추면 놓은 것으로 본다.
func mouseButtonDown() bool { return false }

// dockInterceptor 는 Windows 밖에서는 쓰지 않는다(놓을 때만 붙인다).
func dockInterceptor(fnWins func() []*auxWindow) func(hWnd uintptr, uiMsg uint32, wParam, lParam uintptr) (uintptr, bool) {
	return nil
}

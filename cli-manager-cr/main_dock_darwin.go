//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework ApplicationServices
#import <AppKit/AppKit.h>
#import <ApplicationServices/ApplicationServices.h>

// dtPrimaryHeight 는 주 화면(메뉴 막대가 있는 첫 화면)의 높이다. Wails 의 좌표(왼쪽 위 원점, 아래로 +)를
// 맥 좌표(왼쪽 아래 원점, 위로 +)로 바꿀 때 쓴다 — Wails 의 windowGetPosition 과 같은 기준.
static CGFloat dtPrimaryHeight(void) {
	NSScreen* pScreen = [[NSScreen screens] firstObject];
	if (pScreen == nil) {
		pScreen = [NSScreen mainScreen];
	}
	return pScreen == nil ? 0 : [pScreen frame].size.height;
}

// dtSetFrame 은 창의 위치와 크기를 한 번에 바꾼다(애니메이션 없음). 주 스레드에서 불러야 한다.
static void dtSetFrame(void* pWin, int iX, int iY, int iW, int iH) {
	if (pWin == NULL) {
		return;
	}
	NSWindow* pWindow = (NSWindow*)pWin;
	[pWindow setFrame:NSMakeRect(iX, dtPrimaryHeight() - iY - iH, iW, iH) display:YES];
}

// dtLeftButtonDown 은 왼쪽 마우스 버튼이 지금 눌려 있는지다(어느 스레드에서도 부를 수 있는 CoreGraphics 함수).
static int dtLeftButtonDown(void) {
	return CGEventSourceButtonState(kCGEventSourceStateCombinedSessionState, kCGMouseButtonLeft) ? 1 : 0;
}
*/
import "C"

import "github.com/wailsapp/wails/v3/pkg/application"

// 맥 창에는 Windows 의 보이지 않는 테두리가 없어 창 틀(frame)이 곧 보이는 사각형이다. 단위는 점(point).
// Wails 의 SetBounds 는 위치를 먼저 옮기고 크기를 아래 모서리 기준으로(애니메이션과 함께) 바꿔서, 높이가 바뀌면
// 창 위쪽이 밀린다 — 붙일 때는 위치·크기를 한 번에 맞추는 dtSetFrame 을 쓴다 (D208).

func visibleRect(pWin *application.WebviewWindow) (rect, bool) {
	if pWin == nil {
		return rect{}, false
	}
	// 닫히는 중인 창은 Bounds 가 빈 사각형을 준다 — 읽지 못한 것으로 본다(창 포인터는 주 스레드 밖에서 읽지 않는다).
	b := pWin.Bounds()
	if b.Width <= 0 || b.Height <= 0 {
		return rect{}, false
	}
	return rect{X: b.X, Y: b.Y, W: b.Width, H: b.Height}, true
}

func setVisibleRect(pWin *application.WebviewWindow, r rect) {
	if pWin == nil {
		return
	}
	application.InvokeSync(func() {
		if pNative := pWin.NativeWindow(); pNative != nil {
			C.dtSetFrame(pNative, C.int(r.X), C.int(r.Y), C.int(r.W), C.int(r.H))
		}
	})
}

// physicalMinSize 는 그대로 돌려준다 — 맥의 창 좌표와 최소 크기는 모두 점 단위다.
func physicalMinSize(pWin *application.WebviewWindow, iW, iH int) (int, int) { return iW, iH }

// workArea 는 창이 있는 화면에서 메뉴 막대·Dock 을 뺀 곳이다(Wails 좌표).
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

// mouseButtonDown 은 왼쪽 마우스 버튼이 눌려 있는지다(끄는 중인지 — main_dock_settle.go).
func mouseButtonDown() bool { return C.dtLeftButtonDown() != 0 }

// dockInterceptor 는 Windows 밖에서는 쓰지 않는다(놓을 때 붙인다 — main_dock_settle.go).
func dockInterceptor(fnWins func() []*auxWindow) func(hWnd uintptr, uiMsg uint32, wParam, lParam uintptr) (uintptr, bool) {
	return nil
}

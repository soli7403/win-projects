//go:build windows

package main

import (
	"encoding/json"
	"os"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

// Wails v3 의 단일 실행 잠금과 같은 이름·메시지를 쓴다(wails/v3/pkg/application/single_instance_windows.go, D182):
// 뮤텍스 "wails-app-{id}-sim", 메시지 창 클래스 "wails-app-{id}-sic"·이름 "wails-app-{id}-siw",
// WM_COPYDATA 의 dwData 1542 에 SecondInstanceData JSON(UTF-16, 암호화 없음).
// v3 도 두 번째 실행을 스스로 알리지만 메시지 전용 창을 FindWindow 로 찾아 못 찾고, 앞으로 가져올 권한도 넘기지 않으므로
// 데이터를 열기 전에 이 코드가 먼저 넘겨준다.
const (
	g_ciWmCopyData          = 0x004A
	g_cuiSingleInstanceData = 1542
)

// g_durHandOffWait 는 첫 앱이 막 뜨는 중이라 메시지 창이 아직 없을 때 기다리는 최대 시간이다. 시험에서 줄일 수 있게 변수로 둔다.
var g_durHandOffWait = 5 * time.Second

var (
	g_procFindWindowW   = syscall.NewLazyDLL("user32.dll").NewProc("FindWindowW")
	g_procFindWindowExW = syscall.NewLazyDLL("user32.dll").NewProc("FindWindowExW")
	g_procSendMessage   = syscall.NewLazyDLL("user32.dll").NewProc("SendMessageW")
	g_procWindowPid     = syscall.NewLazyDLL("user32.dll").NewProc("GetWindowThreadProcessId")
	g_procAllowFg       = syscall.NewLazyDLL("user32.dll").NewProc("AllowSetForegroundWindow")
)

// copyDataStruct 는 COPYDATASTRUCT 다.
type copyDataStruct struct {
	dwData uintptr
	cbData uint32
	lpData uintptr
}

// handOffToRunning 은 같은 잠금 id 의 앱이 이미 떠 있으면 그 앱에 알리고 true 를 돌려준다(호출한 쪽은 바로 끝낸다).
// 뮤텍스는 열어 보기만 한다(만들지 않는다) — 만들면 이 앱이 첫 앱일 때 Wails 의 잠금이 "이미 있음"으로 착각한다.
// 뮤텍스는 있는데 메시지 창이 아직 없으면(첫 앱이 시작하는 중) 잠깐 기다린다. 끝내 못 찾아도 같은 폴더의 앱이
// 떠 있는 중이므로 true(두 번째로 데이터를 열지 않는다).
func handOffToRunning(szLockId string) bool {
	szBase := "wails-app-" + szLockId
	hMutex, errOpen := windows.OpenMutex(windows.SYNCHRONIZE, false, windows.StringToUTF16Ptr(szBase+"-sim"))
	if errOpen != nil {
		return false // 없음(ERROR_FILE_NOT_FOUND) 또는 열 수 없음: 첫 앱으로 뜬다
	}
	_ = windows.CloseHandle(hMutex)
	pszClass := windows.StringToUTF16Ptr(szBase + "-sic")
	pszWindow := windows.StringToUTF16Ptr(szBase + "-siw")
	tDeadline := time.Now().Add(g_durHandOffWait)
	for {
		hWnd := findMessageWindow(pszClass, pszWindow)
		if hWnd != 0 {
			sendSecondInstance(hWnd)
			return true
		}
		if time.Now().After(tDeadline) {
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// g_cuMessageParent 는 HWND_MESSAGE(-3)다. Wails 의 알림 창은 메시지 전용 창이라 FindWindow 로는 찾지 못하고,
// FindWindowEx 에 이 부모를 줘야 찾는다(Win32 문서). 혹시 모를 경우를 위해 FindWindow 도 한 번 본다.
const g_cuMessageParent = ^uintptr(2)

// findMessageWindow 는 첫 앱의 알림 창을 찾는다. 없으면 0.
func findMessageWindow(pszClass *uint16, pszWindow *uint16) uintptr {
	hWnd, _, _ := g_procFindWindowExW.Call(g_cuMessageParent, 0, uintptr(unsafe.Pointer(pszClass)), uintptr(unsafe.Pointer(pszWindow)))
	if hWnd != 0 {
		return hWnd
	}
	hWnd, _, _ = g_procFindWindowW.Call(uintptr(unsafe.Pointer(pszClass)), uintptr(unsafe.Pointer(pszWindow)))
	return hWnd
}

// sendSecondInstance 는 Wails 가 읽는 모양으로 "두 번째 실행" 알림을 보낸다.
// 보내기 전에 첫 앱에 "창을 맨 앞으로 가져와도 된다"는 권한을 넘긴다(AllowSetForegroundWindow): Windows 는 뒤에 있는
// 프로세스가 스스로 맨 앞으로 오는 것을 막고, 그 권한은 사용자가 방금 실행한 이 프로세스에 있다. 넘기지 않으면 첫 앱의
// SetForegroundWindow 가 막혀 창이 앞으로 오지 않는다(2026-12-02 사용자 보고 "화면을 앞으로 가져오지 못하는데?").
func sendSecondInstance(hWnd uintptr) {
	var uiPid uint32
	if _, _, _ = g_procWindowPid.Call(hWnd, uintptr(unsafe.Pointer(&uiPid))); uiPid != 0 {
		_, _, _ = g_procAllowFg.Call(uintptr(uiPid))
	}
	data := application.SecondInstanceData{Args: os.Args[1:]}
	data.WorkingDir, _ = os.Getwd()
	bJson, errJson := json.Marshal(data)
	if errJson != nil {
		return
	}
	slUtf16, errUtf := syscall.UTF16FromString(string(bJson))
	if errUtf != nil {
		return
	}
	cds := copyDataStruct{
		dwData: g_cuiSingleInstanceData,
		cbData: uint32(len(slUtf16) * 2),
		lpData: uintptr(unsafe.Pointer(&slUtf16[0])),
	}
	_, _, _ = g_procSendMessage.Call(hWnd, g_ciWmCopyData, 0, uintptr(unsafe.Pointer(&cds)))
}

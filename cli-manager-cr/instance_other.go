//go:build !windows

package main

// handOffToRunning 은 Windows 밖에서는 아무것도 하지 않는다. 대신 wails.Run 의 SingleInstanceLock(Linux 는 D-Bus,
// macOS 는 Wails 의 방식)이 두 번째 실행을 막고 첫 앱에 알린다 — 데이터를 연 뒤이지만 저장 전에 끝난다.
func handOffToRunning(szLockId string) bool {
	return false
}

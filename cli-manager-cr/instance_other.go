//go:build !windows

package main

// handOffToRunning 은 Windows 밖에서는 아무것도 하지 않는다. 대신 application.New 의 SingleInstance(Linux 는 D-Bus,
// macOS 는 Wails 의 방식)가 두 번째 실행을 막고 첫 앱에 알린다 — 데이터를 열기 전에 끝난다(main.go 순서).
func handOffToRunning(szLockId string) bool {
	return false
}

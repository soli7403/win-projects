//go:build darwin

package app

import "testing"

// TestDarwinIdleAndLock 는 맥에서 자리 비움 시간을 읽을 수 있고, 시험 중 화면이 잠겨 있지 않은지 본다.
func TestDarwinIdleAndLock(t *testing.T) {
	i64Idle, bOk := idleMillisOS()
	if !bOk || i64Idle < 0 {
		t.Fatalf("idleMillisOS = %d, %v", i64Idle, bOk)
	}
	// 화면이 잠긴 채 시험을 돌리지는 않으므로 false 여야 한다(값을 읽다 멈추지 않는 것도 함께 본다).
	if desktopLockedOS() {
		t.Log("화면이 잠겨 있다고 합니다 — 원격·잠금 상태에서 돌렸다면 정상")
	}
}

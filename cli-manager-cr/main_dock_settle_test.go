//go:build !windows

package main

import (
	"sync/atomic"
	"testing"
	"time"
)

// 움직임이 이어지는 동안(타이머를 계속 다시 거는 동안)은 부르지 않고, 멈춘 뒤 한 번만 부른다.
func TestDragSettleFiresOnceAfterQuiet(t *testing.T) {
	var iCalls atomic.Int32
	pSettle := &dragSettle{}
	fnFire := func() { iCalls.Add(1) }
	for i := 0; i < 10; i++ {
		pSettle.arm(fnFire)
		time.Sleep(g_cdurDragSettle / 4)
	}
	if iGot := iCalls.Load(); iGot != 0 {
		t.Fatalf("움직이는 동안 %d 번 불림", iGot)
	}
	time.Sleep(g_cdurDragSettle * 3)
	if iGot := iCalls.Load(); iGot != 1 {
		t.Fatalf("멈춘 뒤 %d 번 불림, 1 번이어야 함", iGot)
	}
}

func TestResizedInPlace(t *testing.T) {
	last := rect{X: 1100, Y: 100, W: 300, H: 600}
	if resizedInPlace(last, last) {
		t.Error("그대로인데 크기를 바꿨다고 봄")
	}
	if !resizedInPlace(rect{X: 1100, Y: 100, W: 360, H: 600}, last) {
		t.Error("폭만 바꾼 것을 놓침")
	}
	if resizedInPlace(rect{X: 3000, Y: 100, W: 360, H: 600}, last) {
		t.Error("멀리 옮긴 것을 제자리 크기 조절로 봄")
	}
}

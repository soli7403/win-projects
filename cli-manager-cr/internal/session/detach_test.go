package session

import (
	"testing"
	"time"
)

// Detach 는 목록에서만 뺀다 — 이 뒤로 Get 은 찾지 못하고, 세션은 부른 쪽이 닫을 때까지 열려 있다 (KI-021 ③).
func TestDetachRemovesWithoutClosing(t *testing.T) {
	rec := &eventRecorder{}
	pManager := NewManager(rec.emit)
	pDial := &countingDialer{fnNext: func(int) (Transport, error) { return newFakeTransport(), nil }}
	info, _ := pManager.Open(sshConfig(pDial.dial, true))
	pSession, _ := pManager.Get(info.M_szId)
	waitUntil(t, func() bool { return lastState(pSession) == G_cszStateConnected }, time.Second)

	if pGot := pManager.Detach(info.M_szId); pGot != pSession {
		t.Fatal("Detach must return the session")
	}
	if _, errGet := pManager.Get(info.M_szId); errGet == nil {
		t.Fatal("detached session must not be found")
	}
	if lastState(pSession) != G_cszStateConnected {
		t.Fatalf("detached session must stay open, state = %s", lastState(pSession))
	}
	if pManager.Detach(info.M_szId) != nil {
		t.Fatal("second Detach must return nil")
	}
	pSession.Close()
	waitUntil(t, func() bool { return lastState(pSession) == G_cszStateClosed }, time.Second)
}

package session

import (
	"sync"
	"testing"
	"time"
)

// 출력 탭(통합 로그, D190)은 화면용 12ms 묶음보다 먼저, 조각 그대로 받는다. 탭을 떼면 더 받지 않는다.
func TestOutputTapBeforeBatch(t *testing.T) {
	var mtx sync.Mutex
	var slOrder []string
	emit := func(szEvent string, anyData ...any) {
		if szEvent == "session.data" {
			mtx.Lock()
			slOrder = append(slOrder, "batch:"+anyData[1].(string))
			mtx.Unlock()
		}
	}
	pMgr := NewManager(emit)
	cfg := sshConfig(func(func(string)) (Transport, error) { return newFakeTransport(), nil }, false)
	cfg.Info.M_szId = "s-tap"
	pSession := newSession(cfg, emit)
	pSession.tap = &pMgr.tap
	pSession.writeOutput("no tap yet\n")
	pMgr.SetOutputTap(func(szId string, szText string) {
		mtx.Lock()
		slOrder = append(slOrder, "tap:"+szId+":"+szText)
		mtx.Unlock()
	})
	pSession.writeOutput("a\n")
	pSession.writeOutput("b\n")
	mtx.Lock()
	if len(slOrder) != 2 || slOrder[0] != "tap:s-tap:a\n" || slOrder[1] != "tap:s-tap:b\n" {
		mtx.Unlock()
		t.Fatalf("tap must get each chunk at once, before the batch: %q", slOrder)
	}
	mtx.Unlock()
	time.Sleep(3 * G_cdurBatchWindow)
	mtx.Lock()
	if slOrder[len(slOrder)-1] != "batch:no tap yet\na\nb\n" {
		mtx.Unlock()
		t.Fatalf("batch = %q", slOrder)
	}
	mtx.Unlock()
	pMgr.SetOutputTap(nil)
	pSession.writeOutput("c\n")
	time.Sleep(3 * G_cdurBatchWindow)
	mtx.Lock()
	defer mtx.Unlock()
	for _, sz := range slOrder {
		if sz == "tap:s-tap:c\n" {
			t.Fatal("removed tap still called")
		}
	}
}

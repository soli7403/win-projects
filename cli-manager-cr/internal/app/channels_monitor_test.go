package app

import (
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeMonitorHost 는 모니터 창 대신 상태만 기록한다.
type fakeMonitorHost struct {
	mtxData    sync.Mutex
	bOpen      bool
	bMinimised bool
	iOpens     int
	iCloses    int
}

func (pHost *fakeMonitorHost) OpenMonitorWindow() {
	pHost.mtxData.Lock()
	defer pHost.mtxData.Unlock()
	pHost.bOpen = true
	pHost.iOpens++
}
func (pHost *fakeMonitorHost) CloseMonitorWindow() {
	pHost.mtxData.Lock()
	defer pHost.mtxData.Unlock()
	pHost.bOpen = false
	pHost.iCloses++
}
func (pHost *fakeMonitorHost) MonitorWindowOpen() bool {
	pHost.mtxData.Lock()
	defer pHost.mtxData.Unlock()
	return pHost.bOpen
}
func (pHost *fakeMonitorHost) MainWindowMinimised() bool {
	pHost.mtxData.Lock()
	defer pHost.mtxData.Unlock()
	return pHost.bMinimised
}
func (pHost *fakeMonitorHost) SaveFileAs(string, string, string, string) (string, bool) {
	return "", false
}
func (pHost *fakeMonitorHost) DockSide() string { return "" }

func TestMonitorWindowChannel(t *testing.T) {
	pHost := &fakeMonitorHost{}
	SetMonitorHost(pHost)
	defer SetMonitorHost(nil)
	pService, errNew := NewService(t.TempDir(), nil)
	if errNew != nil {
		t.Fatal(errNew)
	}
	defer pService.Close()
	if szOut, err := pService.Router().Invoke("monitor.window", `["open"]`); err != nil || !strings.Contains(szOut, `"open":true`) {
		t.Fatalf("open = %s %v", szOut, err)
	}
	if szOut, _ := pService.Router().Invoke("monitor.window", `["close"]`); !strings.Contains(szOut, `"open":false`) || pHost.iCloses != 1 {
		t.Fatalf("close = %s closes=%d", szOut, pHost.iCloses)
	}
	if _, err := pService.Router().Invoke("monitor.add", `["no-such-session"]`); err == nil {
		t.Fatal("unknown session should fail")
	}
	if szOut, _ := pService.Router().Invoke("monitor.list", `[]`); !strings.Contains(szOut, `"interval":5`) || !strings.Contains(szOut, `"slots":[]`) {
		t.Fatalf("list = %s", szOut)
	}
	// 설정 주기를 바꾸면 관리자에 반영된다
	if _, err := pService.Router().Invoke("store.patch", `[{"settings":{"monitorIntervalSec":99}}]`); err != nil {
		t.Fatal(err)
	}
	if iSec := pService.Monitor().Interval(); iSec != 60 {
		t.Fatalf("interval = %d, want clamped 60", iSec)
	}
}

func TestMonitorHeartbeatWatchdog(t *testing.T) {
	// 한계는 신호 간격(50ms)의 20배 — -race·CPU 100% 에서 신호 루프가 수백 ms 밀려도 "끊김"으로 보지 않게 (KI-016)
	durSaved := g_durHeartbeatLimit
	g_durHeartbeatLimit = time.Second
	defer func() { g_durHeartbeatLimit = durSaved }()
	pHost := &fakeMonitorHost{}
	SetMonitorHost(pHost)
	defer SetMonitorHost(nil)
	pService, errNew := NewService(t.TempDir(), nil)
	if errNew != nil {
		t.Fatal(errNew)
	}
	defer pService.Close()
	_, _ = pService.Router().Invoke("monitor.window", `["open"]`)

	// 신호가 오는 동안은 열려 있다
	tEnd := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(tEnd) {
		_, _ = pService.Router().Invoke("app.heartbeat", `[]`)
		time.Sleep(50 * time.Millisecond)
	}
	if !pHost.MonitorWindowOpen() {
		t.Fatal("closed while heartbeats were arriving")
	}
	// 최소화돼 있으면 신호가 없어도 닫지 않는다
	pHost.mtxData.Lock()
	pHost.bMinimised = true
	pHost.mtxData.Unlock()
	time.Sleep(1500 * time.Millisecond)
	if !pHost.MonitorWindowOpen() {
		t.Fatal("closed while main window was minimised")
	}
	// 본창 화면이 멈추면(신호 없음) 모니터 창을 닫는다
	pHost.mtxData.Lock()
	pHost.bMinimised = false
	pHost.mtxData.Unlock()
	tEnd = time.Now().Add(5 * time.Second)
	for time.Now().Before(tEnd) && pHost.MonitorWindowOpen() {
		time.Sleep(20 * time.Millisecond)
	}
	if pHost.MonitorWindowOpen() {
		t.Fatal("monitor window should close when the main window stops sending heartbeats")
	}
}

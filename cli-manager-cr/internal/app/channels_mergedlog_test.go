package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"dariterm/internal/mergedlog"
)

// fakeMergedLogHost 는 통합 로그 창 대신 상태만 기록한다.
type fakeMergedLogHost struct {
	mtxData  sync.Mutex
	bOpen    bool
	iOpens   int
	iCloses  int
	iFocus   int
	slSent   []mergedlog.Batch
	szSaveTo string
}

func (pHost *fakeMergedLogHost) OpenMergedLogWindow() {
	pHost.mtxData.Lock()
	defer pHost.mtxData.Unlock()
	pHost.bOpen = true
	pHost.iOpens++
}
func (pHost *fakeMergedLogHost) CloseMergedLogWindow() {
	pHost.mtxData.Lock()
	defer pHost.mtxData.Unlock()
	pHost.bOpen = false
	pHost.iCloses++
}
func (pHost *fakeMergedLogHost) MergedLogWindowOpen() bool {
	pHost.mtxData.Lock()
	defer pHost.mtxData.Unlock()
	return pHost.bOpen
}
func (pHost *fakeMergedLogHost) MergedLogDockSide() string { return "right" }
func (pHost *fakeMergedLogHost) SendMergedLogLines(batch mergedlog.Batch) {
	pHost.mtxData.Lock()
	defer pHost.mtxData.Unlock()
	pHost.slSent = append(pHost.slSent, batch)
}
func (pHost *fakeMergedLogHost) FocusMainWindow() {
	pHost.mtxData.Lock()
	defer pHost.mtxData.Unlock()
	pHost.iFocus++
}
func (pHost *fakeMergedLogHost) MainWindowMinimised() bool { return false }
func (pHost *fakeMergedLogHost) SaveFileAs(string, string, string, string) (string, bool) {
	pHost.mtxData.Lock()
	defer pHost.mtxData.Unlock()
	return pHost.szSaveTo, pHost.szSaveTo != ""
}

func TestMergedLogChannels(t *testing.T) {
	pHost := &fakeMergedLogHost{}
	SetMergedLogHost(pHost)
	defer SetMergedLogHost(nil)
	pService, errNew := NewService(t.TempDir(), nil)
	if errNew != nil {
		t.Fatal(errNew)
	}
	defer pService.Close()
	pRouter := pService.Router()

	if szOut, err := pRouter.Invoke("mlog.list", `[]`); err != nil || !strings.Contains(szOut, `"slots":[]`) || !strings.Contains(szOut, `"max":4`) || !strings.Contains(szOut, `"dock":"right"`) {
		t.Fatalf("list = %s %v", szOut, err)
	}
	if szOut, err := pRouter.Invoke("mlog.window", `["open"]`); err != nil || !strings.Contains(szOut, `"open":true`) {
		t.Fatalf("open = %s %v", szOut, err)
	}
	if _, err := pRouter.Invoke("mlog.add", `["no-such-session"]`); err == nil {
		t.Fatal("unknown session should fail")
	}
	// 연결되지 않은 세션(알 수 없는 프로토콜이라 바로 실패)은 넣지 못한다
	raw, _ := json.Marshal(map[string]any{"hosts": []map[string]any{{"id": "h1", "alias": "h1", "protocol": "ftpx", "host": "x", "tags": []string{}}}})
	if _, errPatch := pRouter.Invoke("store.patch", `[`+string(raw)+`]`); errPatch != nil {
		t.Fatal(errPatch)
	}
	szInfo, errOpen := pRouter.Invoke("session.open", `[{"hostId":"h1"}]`)
	if errOpen != nil {
		t.Fatal(errOpen)
	}
	var info struct {
		M_szId string `json:"id"`
	}
	_ = json.Unmarshal([]byte(szInfo), &info)
	if _, err := pRouter.Invoke("mlog.add", `["`+info.M_szId+`"]`); err == nil || !strings.Contains(err.Error(), "연결") && !strings.Contains(strings.ToLower(err.Error()), "connect") {
		t.Fatalf("not connected session = %v", err)
	}
	// 본창이 줄을 보내던 mlog.push 는 없다(D190 — 백엔드가 세션 출력을 바로 받는다)
	if _, err := pRouter.Invoke("mlog.push", `[[["s1", 1, "x"]]]`); err == nil {
		t.Fatal("mlog.push must be gone")
	}
	// 칸에 없는 세션의 출력·입력·상태는 아무 일 없이 지나간다
	pService.MergedLog().Feed(info.M_szId, "x\n")
	pService.MergedLog().Input(info.M_szId, "x")
	pService.MergedLog().SessionState(info.M_szId, "closed")
	if _, err := pRouter.Invoke("mlog.ack", `[3]`); err != nil {
		t.Fatal(err)
	}
	// 닫힌 세션으로는 가지 않는다
	if szOut, _ := pRouter.Invoke("mlog.focus", `["gone"]`); szOut != "false" {
		t.Fatalf("focus gone = %s", szOut)
	}
	if szOut, _ := pRouter.Invoke("mlog.focus", `["`+info.M_szId+`"]`); szOut != "true" || pHost.iFocus != 1 {
		t.Fatalf("focus = %s (%d)", szOut, pHost.iFocus)
	}
	// 대화상자 취소면 파일로 계속 쓰기·저장은 시작하지 않는다
	if szOut, _ := pRouter.Invoke("mlog.record", `["start"]`); szOut != `""` {
		t.Fatalf("record cancel = %s", szOut)
	}
	if szOut, _ := pRouter.Invoke("mlog.saveBegin", `[]`); szOut != "null" && szOut != "" {
		t.Fatalf("save cancel = %s", szOut)
	}
	if szOut, err := pRouter.Invoke("mlog.window", `["close"]`); err != nil || !strings.Contains(szOut, `"open":false`) || pHost.iCloses != 1 {
		t.Fatalf("close = %s %v", szOut, err)
	}
}

func TestMergedLogSaveAndRecord(t *testing.T) {
	pHost := &fakeMergedLogHost{}
	SetMergedLogHost(pHost)
	defer SetMergedLogHost(nil)
	szDir := t.TempDir()
	pService, errNew := NewService(szDir, nil)
	if errNew != nil {
		t.Fatal(errNew)
	}
	defer pService.Close()
	pRouter := pService.Router()

	pHost.szSaveTo = filepath.Join(szDir, "saved.log")
	szToken, errBegin := pRouter.Invoke("mlog.saveBegin", `[]`)
	if errBegin != nil || !strings.HasPrefix(szToken, `"save-`) {
		t.Fatalf("begin = %s %v", szToken, errBegin)
	}
	for _, szPart := range []string{"2026-12-04 09:00:00.000  web  a\n", "2026-12-04 09:00:00.001  db  b\n"} {
		byPart, _ := json.Marshal(szPart)
		if _, err := pRouter.Invoke("mlog.saveChunk", `[`+szToken+`,`+string(byPart)+`]`); err != nil {
			t.Fatal(err)
		}
	}
	szPath, errEnd := pRouter.Invoke("mlog.saveEnd", `[`+szToken+`]`)
	if errEnd != nil || !strings.Contains(szPath, "saved.log") {
		t.Fatalf("end = %s %v", szPath, errEnd)
	}
	if _, err := pRouter.Invoke("mlog.saveEnd", `[`+szToken+`]`); err == nil {
		t.Fatal("ending twice should fail")
	}
	byData, _ := os.ReadFile(filepath.Join(szDir, "saved.log"))
	if string(byData) != "2026-12-04 09:00:00.000  web  a\n2026-12-04 09:00:00.001  db  b\n" {
		t.Fatalf("saved = %q", byData)
	}
	// 취소면 지운다
	szToken2, _ := pRouter.Invoke("mlog.saveBegin", `[]`)
	if _, err := pRouter.Invoke("mlog.saveEnd", `[`+szToken2+`, true]`); err != nil {
		t.Fatal(err)
	}
	if _, errStat := os.Stat(filepath.Join(szDir, "saved.log")); errStat == nil {
		t.Fatal("cancelled save must remove the file")
	}
	// 파일로 계속 쓰기
	pHost.szSaveTo = filepath.Join(szDir, "rec.log")
	if szOut, err := pRouter.Invoke("mlog.record", `["start"]`); err != nil || !strings.Contains(szOut, "rec.log") {
		t.Fatalf("record = %s %v", szOut, err)
	}
	if !strings.Contains(pService.MergedLog().List().M_szRecording, "rec.log") {
		t.Fatal("recording not shown in state")
	}
	if _, err := pRouter.Invoke("mlog.record", `["stop"]`); err != nil || pService.MergedLog().List().M_szRecording != "" {
		t.Fatalf("stop = %v", err)
	}
}

func TestMergedLogHeartbeatClosesWindow(t *testing.T) {
	durSaved := g_durHeartbeatLimit
	g_durHeartbeatLimit = 300 * time.Millisecond
	defer func() { g_durHeartbeatLimit = durSaved }()
	pMonHost := &fakeMonitorHost{}
	SetMonitorHost(pMonHost)
	defer SetMonitorHost(nil)
	pLogHost := &fakeMergedLogHost{}
	SetMergedLogHost(pLogHost)
	defer SetMergedLogHost(nil)
	pService, errNew := NewService(t.TempDir(), nil)
	if errNew != nil {
		t.Fatal(errNew)
	}
	defer pService.Close()
	_, _ = pService.Router().Invoke("mlog.window", `["open"]`) // 모니터 창은 닫힌 채
	tEnd := time.Now().Add(2 * time.Second)
	for time.Now().Before(tEnd) && pLogHost.MergedLogWindowOpen() {
		time.Sleep(20 * time.Millisecond)
	}
	if pLogHost.MergedLogWindowOpen() {
		t.Fatal("merged log window should close when the main window stops sending heartbeats")
	}
	if pMonHost.iCloses != 0 {
		t.Fatalf("monitor window was not open, closes = %d", pMonHost.iCloses)
	}
}

// KI-019: 다 쓰지 못한 저장은 파일을 남기지 않는다 — 쓰기 실패·창 닫힘·새 저장·유휴 시한·앱 종료.
func TestMergedLogSaveCleanup(t *testing.T) {
	durSaved := g_durMergedLogSaveIdle
	defer func() { g_durMergedLogSaveIdle = durSaved }()
	pHost := &fakeMergedLogHost{}
	SetMergedLogHost(pHost)
	defer SetMergedLogHost(nil)
	szDir := t.TempDir()
	pService, errNew := NewService(szDir, nil)
	if errNew != nil {
		t.Fatal(errNew)
	}
	t.Cleanup(func() { _ = pService.Close() })
	pRouter := pService.Router()
	begin := func(szName string) string {
		t.Helper()
		pHost.mtxData.Lock()
		pHost.szSaveTo = filepath.Join(szDir, szName)
		pHost.mtxData.Unlock()
		szToken, errBegin := pRouter.Invoke("mlog.saveBegin", `[]`)
		if errBegin != nil {
			t.Fatal(errBegin)
		}
		return szToken
	}
	bExists := func(szName string) bool {
		_, errStat := os.Stat(filepath.Join(szDir, szName))
		return errStat == nil
	}

	// ① 쓰기 실패: 파일을 지우고 오류, 뒤이은 취소는 오류가 아니다
	szToken := begin("fail.log")
	pState := pService.pMergedLog
	pState.mtxSave.Lock()
	for _, pSave := range pState.mSaves {
		_ = pSave.pFile.Close()
	}
	pState.mtxSave.Unlock()
	byBig, _ := json.Marshal(strings.Repeat("x", 300*1024)) // 버퍼(256K)를 넘겨 디스크 쓰기가 일어나게
	if _, err := pRouter.Invoke("mlog.saveChunk", `[`+szToken+`,`+string(byBig)+`]`); err == nil {
		t.Fatal("write to a closed file should fail")
	}
	if bExists("fail.log") {
		t.Fatal("failed save must remove the partial file")
	}
	if _, err := pRouter.Invoke("mlog.saveEnd", `[`+szToken+`, true]`); err != nil {
		t.Fatalf("cancel after failure = %v", err)
	}

	// ② 저장 도중 창이 닫힘
	begin("closed.log")
	pService.MergedLogWindowClosed()
	if bExists("closed.log") {
		t.Fatal("window close must remove the unfinished save")
	}

	// ③ 새 저장이 앞 저장을 버림
	begin("first.log")
	szSecond := begin("second.log")
	if bExists("first.log") {
		t.Fatal("new save must drop the unfinished one")
	}
	if szOut, err := pRouter.Invoke("mlog.saveEnd", `[`+szSecond+`]`); err != nil || !strings.Contains(szOut, "second.log") {
		t.Fatalf("second save = %s %v", szOut, err)
	}

	// ④ 유휴 시한
	g_durMergedLogSaveIdle = 50 * time.Millisecond
	begin("idle.log")
	tEnd := time.Now().Add(2 * time.Second)
	for time.Now().Before(tEnd) && bExists("idle.log") {
		time.Sleep(10 * time.Millisecond)
	}
	if bExists("idle.log") {
		t.Fatal("idle save must be dropped")
	}
	g_durMergedLogSaveIdle = durSaved

	// ⑤ 앱 종료: 저장 도중 파일을 지우고, 뒤로는 받지 않는다
	begin("exit.log")
	if errStop := pService.stopMergedLog(); errStop != nil {
		t.Fatal(errStop)
	}
	if bExists("exit.log") {
		t.Fatal("exit must remove the unfinished save")
	}
	pHost.mtxData.Lock()
	pHost.szSaveTo = filepath.Join(szDir, "late.log")
	pHost.mtxData.Unlock()
	if _, err := pRouter.Invoke("mlog.saveBegin", `[]`); err == nil || bExists("late.log") {
		t.Fatalf("save after exit = %v", err)
	}
	if _, err := pRouter.Invoke("mlog.record", `["start"]`); err == nil {
		t.Fatal("record after exit should fail")
	}
}

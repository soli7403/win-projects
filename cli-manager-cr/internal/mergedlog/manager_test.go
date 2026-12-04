package mergedlog

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeEnv struct {
	mtxData  sync.Mutex
	mViews   map[string]SessionView
	slStates []State
	slSent   []Batch
	chSent   chan Batch
}

func newFakeEnv() *fakeEnv {
	return &fakeEnv{mViews: map[string]SessionView{
		"s1": {M_szTitle: "web-01", M_szTarget: "root@10.0.0.1:22", M_szColor: "#3b82f6", M_bConnected: true},
		"s2": {M_szTitle: "web-01", M_szTarget: "root@10.0.0.1:22", M_bConnected: true},
		"s3": {M_szTitle: "db-01", M_szTarget: "pg@10.0.0.9:22", M_szEnv: "prod", M_bConnected: true},
		"s4": {M_szTitle: "web-01", M_szTarget: "root@10.0.0.1:22", M_bConnected: true},
		"s5": {M_szTitle: "cache", M_szTarget: "redis@10.0.0.7:22", M_bConnected: true},
	}, chSent: make(chan Batch, 256)}
}

func (pEnv *fakeEnv) source(szId string) (SessionView, bool) {
	pEnv.mtxData.Lock()
	defer pEnv.mtxData.Unlock()
	view, bOk := pEnv.mViews[szId]
	return view, bOk
}

func (pEnv *fakeEnv) emit(szEvent string, anyData ...any) {
	if szEvent != "mlog.state" {
		return
	}
	pEnv.mtxData.Lock()
	defer pEnv.mtxData.Unlock()
	pEnv.slStates = append(pEnv.slStates, anyData[0].(State))
}

func (pEnv *fakeEnv) send(batch Batch) { pEnv.chSent <- batch }

func newTestManager(t *testing.T) (*Manager, *fakeEnv) {
	t.Helper()
	pEnv := newFakeEnv()
	pMgr := NewManager(pEnv.source, pEnv.emit, func(szKind, szName string, iCount int) string {
		if szKind == G_cszKindSkip {
			return "skip " + strings.Repeat("x", iCount%5)
		}
		return szKind + ":" + szName
	})
	pMgr.fnNow = func() time.Time { return time.UnixMilli(1_700_000_000_000) }
	g_durSendWindow = 30 * time.Millisecond
	t.Cleanup(func() { g_durSendWindow = 20 * time.Millisecond })
	pMgr.SetSender(pEnv.send)
	t.Cleanup(pMgr.Close)
	return pMgr, pEnv
}

func recv(t *testing.T, pEnv *fakeEnv) Batch {
	t.Helper()
	select {
	case batch := <-pEnv.chSent:
		return batch
	case <-time.After(2 * time.Second):
		t.Fatal("no batch sent")
	}
	return Batch{}
}

func TestAddLabelsAndLimit(t *testing.T) {
	pMgr, pEnv := newTestManager(t)
	slot1, errAdd := pMgr.Add("s1")
	if errAdd != nil || slot1.M_szLabel != "web-01" || slot1.M_szColor != "#3b82f6" {
		t.Fatalf("s1 = %+v, %v", slot1, errAdd)
	}
	slot2, _ := pMgr.Add("s2")
	if slot2.M_szLabel != "web-01 (2)" {
		t.Fatalf("same title must be numbered, got %q", slot2.M_szLabel)
	}
	if _, errAgain := pMgr.Add("s1"); !errors.Is(errAgain, ErrAlready) {
		t.Fatalf("again = %v", errAgain)
	}
	pMgr.Add("s3")
	slot4, _ := pMgr.Add("s4")
	if slot4.M_szLabel != "web-01 (3)" {
		t.Fatalf("third same title = %q", slot4.M_szLabel)
	}
	if _, errFull := pMgr.Add("s5"); !errors.Is(errFull, ErrFull) {
		t.Fatalf("5th = %v", errFull)
	}
	if _, errNo := (&Manager{fnSource: pEnv.source}).Add("nope"); !errors.Is(errNo, ErrNotFound) {
		t.Fatalf("missing session = %v", errNo)
	}
	// 2번을 빼면 그 번호가 비어 다시 쓴다
	pMgr.Remove("s2", G_cszKindEnd)
	pMgr.Remove("s5", G_cszKindEnd) // 없는 칸 — 아무 일 없음
	if pMgr.Count() != 3 {
		t.Fatalf("count = %d", pMgr.Count())
	}
	pEnv.mViews["s6"] = SessionView{M_szTitle: "web-01", M_bConnected: true}
	slot6, _ := pMgr.Add("s6")
	if slot6.M_szLabel != "web-01 (2)" {
		t.Fatalf("freed number must be reused, got %q", slot6.M_szLabel)
	}
	pEnv.mtxData.Lock()
	defer pEnv.mtxData.Unlock()
	last := pEnv.slStates[len(pEnv.slStates)-1]
	if len(last.M_slSlots) != 4 || last.M_iMax != 4 {
		t.Fatalf("last state = %+v", last)
	}
}

func TestFeedFiltersAndMarks(t *testing.T) {
	pMgr, pEnv := newTestManager(t)
	pMgr.Feed("s1", "before any slot\n") // 칸이 없으면 버림
	pMgr.Add("s1")
	start := recv(t, pEnv)
	if len(start.M_slLines) != 1 || start.M_slLines[0].M_szKind != G_cszKindStart || start.M_slLines[0].M_szText != "start:web-01" {
		t.Fatalf("start batch = %+v", start)
	}
	// 줄로 나눠 읽은 시각·이름을 붙이고, 반쪽 줄은 다음 조각과 잇는다. 칸 밖 세션은 버림.
	pMgr.Feed("s1", "GET /a 200\r\nGET /b ")
	pMgr.Feed("s9", "not in slots\n")
	pMgr.Feed("s1", "404\n\x1b[?1049hvim screen\n")
	pMgr.SessionState("s1", "connected") // 그대로면 표시 줄 없음
	pMgr.SessionState("s1", "reconnecting")
	pMgr.SessionState("s1", "closed") // 이미 끊김 — 한 번만
	pMgr.SessionState("s1", "connected")
	batch := recv(t, pEnv)
	var slGot []string
	for _, line := range batch.M_slLines {
		slGot = append(slGot, line.M_szKind+"|"+line.M_szText)
		if line.M_szLabel != "web-01" || line.M_szSessionId != "s1" || line.M_i64Time != 1_700_000_000_000 {
			t.Fatalf("line = %+v", line)
		}
	}
	if strings.Join(slGot, ",") != "|GET /a 200,|GET /b 404,alt|alt:web-01,down|down:web-01,up|up:web-01" {
		t.Fatalf("batch = %v", slGot)
	}
	// 빼면 end 표시 줄, 그 뒤 읽힌 그 세션의 출력은 버린다
	pMgr.Remove("s1", G_cszKindEnd)
	if end := recv(t, pEnv); end.M_slLines[0].M_szKind != G_cszKindEnd {
		t.Fatalf("end = %+v", end)
	}
	pMgr.Feed("s1", "late\n")
	select {
	case batch := <-pEnv.chSent:
		t.Fatalf("lines after remove must be dropped, got %+v", batch)
	case <-time.After(50 * time.Millisecond):
	}
}

// 두 세션의 출력을 읽은 순서 그대로 한 묶음에 섞는다(세션별로 뭉치지 않는다, D190).
func TestFeedInterleavesInArrivalOrder(t *testing.T) {
	pMgr, pEnv := newTestManager(t)
	pMgr.Add("s1")
	pMgr.Add("s3")
	pMgr.flush()
	recv(t, pEnv)
	i64Clock := int64(0)
	pMgr.fnNow = func() time.Time { i64Clock++; return time.UnixMilli(i64Clock) }
	pMgr.Feed("s1", "a1\n")
	pMgr.Feed("s3", "b1\nb2\n")
	pMgr.Feed("s1", "a2\n")
	pMgr.Feed("s3", "b3\n")
	batch := recv(t, pEnv)
	var slGot []string
	for _, line := range batch.M_slLines {
		slGot = append(slGot, line.M_szText+"@"+strconv.FormatInt(line.M_i64Time, 10))
	}
	if strings.Join(slGot, ",") != "a1@1,b1@2,b2@2,a2@3,b3@4" {
		t.Fatalf("order = %v", slGot)
	}
}

// 사용자 입력이 있은 줄(프롬프트+명령, ^C)은 빼고, 그 뒤 출력은 보인다.
func TestInputEchoHidden(t *testing.T) {
	pMgr, pEnv := newTestManager(t)
	pMgr.Add("s1")
	pMgr.flush()
	recv(t, pEnv)
	pMgr.Feed("s1", "log 1\n[mds@h ~]$ ")
	pMgr.Input("s1", "t")
	pMgr.Feed("s1", "t")
	pMgr.Input("s1", "ail -F x\r")
	pMgr.Feed("s1", "ail -F x\r\nlog 2\nlog 3\n")
	pMgr.Input("s1", "\x03")
	pMgr.Feed("s1", "^C\r\n[mds@h ~]$ ")
	pMgr.Input("s1", "")                      // 빈 입력은 무시
	pMgr.Input("s1", string(rune(0x1b))+"[I") // 터미널 응답(초점 알림)은 무시
	pMgr.Feed("s1", "\r\nafter\n")
	pMgr.Input("other", "x") // 칸 밖 세션
	batch := recv(t, pEnv)
	var slGot []string
	for _, line := range batch.M_slLines {
		slGot = append(slGot, line.M_szText)
	}
	if strings.Join(slGot, ",") != "log 1,log 2,log 3,[mds@h ~]$ ,after" {
		t.Fatalf("lines = %q", slGot)
	}
}

func TestBackpressureSkips(t *testing.T) {
	pMgr, pEnv := newTestManager(t)
	pMgr.Add("s1")
	pMgr.flush() // seq 1 (start)
	for iIdx := 0; iIdx < g_ciMaxUnacked+20; iIdx++ {
		pMgr.Feed("s1", "x\ny\n")
		pMgr.flush() // 묶음 하나씩
	}
	// 처리 알림 없이 g_ciMaxUnacked 묶음까지만 보내고 나머지 줄은 센다
	iGot := 0
	for bMore := true; bMore; {
		select {
		case <-pEnv.chSent:
			iGot++
		case <-time.After(100 * time.Millisecond):
			bMore = false
		}
	}
	if iGot != g_ciMaxUnacked {
		t.Fatalf("sent %d batches without ack, want %d", iGot, g_ciMaxUnacked)
	}
	pMgr.Ack(int64(g_ciMaxUnacked))
	pMgr.Ack(99999) // 보내지 않은 번호는 무시
	pMgr.Feed("s1", "after\n")
	batch := recv(t, pEnv)
	if len(batch.M_slLines) != 2 || batch.M_slLines[0].M_szKind != G_cszKindSkip || batch.M_slLines[1].M_szText != "after" {
		t.Fatalf("skip batch = %+v", batch)
	}
	// 1번(start) + (g_ciMaxUnacked-1)묶음 보냄 → 나머지 21묶음 × 2줄 = 42줄 버림
	if szText := batch.M_slLines[0].M_szText; szText != "skip "+strings.Repeat("x", 42%5) {
		t.Fatalf("skip text = %q", szText)
	}
}

func TestRemoveAllResets(t *testing.T) {
	pMgr, pEnv := newTestManager(t)
	pMgr.Add("s1")
	pMgr.Add("s3")
	if iCount := pMgr.RemoveAll(); iCount != 2 || pMgr.Count() != 0 || pMgr.Has("s1") {
		t.Fatalf("RemoveAll = %d, count %d", iCount, pMgr.Count())
	}
	for bMore := true; bMore; { // 이미 보낸 것은 비운다
		select {
		case <-pEnv.chSent:
		case <-time.After(50 * time.Millisecond):
			bMore = false
		}
	}
	pMgr.Feed("s1", "no slot\n")
	pMgr.Add("s1")
	if batch := recv(t, pEnv); batch.M_i64Seq != 1 || len(batch.M_slLines) != 1 {
		t.Fatalf("seq must restart with only the start mark, got %+v", batch)
	}
}

func TestLineJson(t *testing.T) {
	byOut, _ := json.Marshal(Batch{M_i64Seq: 3, M_slLines: []Line{{M_szSessionId: "s1", M_i64Time: 9, M_szText: "a", M_szLabel: "web"}}})
	if string(byOut) != `{"seq":3,"lines":[["s1",9,"a","","web"]]}` {
		t.Fatalf("json = %s", byOut)
	}
}

func TestRecording(t *testing.T) {
	g_durFlush = 20 * time.Millisecond
	defer func() { g_durFlush = time.Second }()
	pMgr, pEnv := newTestManager(t)
	pMgr.SetSender(nil) // 창 없이 파일만
	szPath := filepath.Join(t.TempDir(), "merged.log")
	pMgr.Add("s1")
	if errStart := pMgr.StartRecording(szPath); errStart != nil {
		t.Fatal(errStart)
	}
	if state := pMgr.List(); state.M_szRecording != szPath {
		t.Fatalf("recording = %q", state.M_szRecording)
	}
	tLine := time.Date(2026, 12, 4, 9, 8, 7, 123_000_000, time.Local)
	pMgr.fnNow = func() time.Time { return tLine }
	pMgr.Feed("s1", "GET / 200\n")
	time.Sleep(80 * time.Millisecond) // 큐(시험 1ms) → 파일 1초 주기(시험 20ms)
	byData, _ := os.ReadFile(szPath)
	if !strings.Contains(string(byData), "2026-12-04 09:08:07.123  web-01  GET / 200\n") {
		t.Fatalf("file = %q", byData)
	}
	pMgr.Remove("s1", G_cszKindEnd)
	pMgr.StopRecording() // 큐에 남은 end 표시 줄까지 쓰고 닫는다
	byData, _ = os.ReadFile(szPath)
	if !strings.HasSuffix(string(byData), "  web-01  end:web-01\n") {
		t.Fatalf("file after stop = %q", byData)
	}
	if state := pMgr.List(); state.M_szRecording != "" {
		t.Fatalf("still recording %q", state.M_szRecording)
	}
	if errStart := pMgr.StartRecording(filepath.Join(t.TempDir(), "no", "such", "dir", "x.log")); errStart == nil {
		t.Fatal("bad path must fail")
	}
	_ = pEnv
}

func TestFormatLine(t *testing.T) {
	pLoc := time.FixedZone("KST", 9*3600)
	szLine := FormatLine(Line{M_i64Time: time.Date(2026, 1, 2, 3, 4, 5, 6_000_000, pLoc).UnixMilli(), M_szLabel: "db", M_szText: "ok"}, pLoc)
	if szLine != "2026-01-02 03:04:05.006  db  ok\n" {
		t.Fatalf("line = %q", szLine)
	}
}

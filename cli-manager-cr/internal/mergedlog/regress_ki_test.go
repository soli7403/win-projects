package mergedlog

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// KI-020 ①~④: 깨지거나 닫히지 않은 이스케이프 시퀀스가 뒤 출력을 삼키지 않는다.
func TestSplitterBrokenSequences(t *testing.T) {
	cases := []struct {
		szName string
		slIn   []string
		want   []string
	}{
		{"닫히지 않은 OSC 는 개행에서 끝남", []string{"\x1b]0;title", "\nafter\n"}, []string{"", "after"}},
		{"OSC 안의 ESC 는 새 시퀀스", []string{"\x1b]0;t\x1b[31mred\n"}, []string{"red"}},
		{"OSC 를 CAN 으로 취소", []string{"\x1b]0;t\x18ok\n"}, []string{"ok"}},
		{"CSI 중간의 개행", []string{"\x1b[\nls\n"}, []string{"", "ls"}},
		{"CSI 중간의 ESC", []string{"\x1b[1\x1b[32mgreen\n"}, []string{"green"}},
		{"ESC 다음 개행", []string{"a\x1b\nb\n"}, []string{"a", "b"}},
		{"ESC 7·8 (커서 저장·복원)", []string{"\x1b7x\x1b8y\n"}, []string{"xy"}},
		{"문자 집합 선택", []string{"\x1b(Babc\x1b)0d\n"}, []string{"abcd"}},
		{"DCS(tmux 패스스루)는 버림", []string{"\x1bPtmux;\x1b\x1b]52;c;aGk=\x07\x1b\\after\n"}, []string{"after"}},
		{"APC 는 버림", []string{"\x1b_Gx=1;AAAA\x1b\\img\n"}, []string{"img"}},
		{"닫히지 않은 DCS 는 한도 뒤 개행에서 끝남", []string{"\x1bP" + strings.Repeat("q", g_ciStringMax+1), "\nback\n"}, []string{"", "back"}},
		{"한도 안의 DCS 는 개행을 지나 ST 까지", []string{"\x1bPq\n#0\n\x1b\\ok\n"}, []string{"ok"}},
	}
	for _, tc := range cases {
		var sp LineSplitter
		slLines, _ := feedAll(&sp, tc.slIn...)
		if strings.Join(slLines, "|") != strings.Join(tc.want, "|") {
			t.Errorf("%s: lines = %q, want %q", tc.szName, slLines, tc.want)
		}
	}
}

// KI-020 ⑤: 개행 없는 아주 긴 줄도 끝 G_ciLineMax 자만 남기고, 처리 비용이 글자 수에 비례한다.
func TestSplitterLongLineCost(t *testing.T) {
	var sp LineSplitter
	szLong := strings.Repeat("abcdefghij", 400_000) // 400만 자
	tStart := time.Now()
	slLines, _ := feedAll(&sp, szLong, "Z\n")
	durTook := time.Since(tStart)
	if len(slLines) != 1 || len(slLines[0]) != G_ciLineMax || !strings.HasSuffix(slLines[0], "ijZ") {
		t.Fatalf("line len = %d", len(slLines[0]))
	}
	if cap(sp.slCur) > 4*G_ciLineMax {
		t.Fatalf("buffer grew to %d", cap(sp.slCur))
	}
	t.Logf("400만 자 한 줄: %v", durTook)
}

// KI-020 ⑥: 커서를 숨긴 채 끝난 전체 화면 프로그램·입력 뒤의 clear 는 다시 그리기 구간이 아니다.
func TestSplitterCursorHiddenReset(t *testing.T) {
	var sp LineSplitter
	sp.Feed("\x1b[?1049h\x1b[?25l화면\x1b[?1049l")
	if res := sp.Feed("\x1b[H\x1b[2Jline\n"); len(res.M_slRedraw) != 1 || res.M_slRedraw[0] != 0 {
		t.Fatalf("after alt exit: redraw = %v", res.M_slRedraw)
	}
	var sp2 LineSplitter
	sp2.Feed("\x1b[?25l")
	sp2.MarkInput()
	sp2.Feed("clear\r\n")
	if res := sp2.Feed("\x1b[H\x1b[2Jline\n"); len(res.M_slRedraw) != 1 || res.M_slRedraw[0] != 0 {
		t.Fatalf("after input: redraw = %v", res.M_slRedraw)
	}
	// ConPTY 처럼 다시 숨기고 옮기면 여전히 구간이다
	if res := sp2.Feed("\x1b[?25l\x1b[Hline\n"); len(res.M_slRedraw) != 1 || res.M_slRedraw[0] == 0 {
		t.Fatalf("conpty redraw = %v", res.M_slRedraw)
	}
}

// KI-020 ⑦: 다시 연결되면 다시 그리기 맞춤 상태도 처음부터다.
func TestReconnectResetsRedrawMatch(t *testing.T) {
	pMgr, _ := newTestManager(t)
	pMgr.Add("s1")
	pMgr.Feed("s1", "a\nb\n")
	pMgr.Feed("s1", "\x1b[?25l\x1b[Ha\n") // 구간 1, a 를 맞춤
	pMgr.SessionState("s1", "reconnecting")
	pMgr.SessionState("s1", "connected")
	pMgr.mtxData.Lock()
	pFeed := pMgr.mFeed["s1"]
	iSeq, iMatch := pFeed.iRedrawSeq, pFeed.iMatch
	pMgr.mtxData.Unlock()
	if iSeq != 0 || iMatch != g_ciMatchFind {
		t.Fatalf("after reconnect seq=%d match=%d", iSeq, iMatch)
	}
}

// KI-017: 파일로 계속 쓰기의 대기열이 차도 write 는 기다리지 않고, 버린 줄 수를 파일에 표시 줄로 남긴다.
func TestRecorderWriteNeverBlocks(t *testing.T) {
	szPath := filepath.Join(t.TempDir(), "rec.log")
	pFile, errCreate := os.Create(szPath)
	if errCreate != nil {
		t.Fatal(errCreate)
	}
	// 쓰기 고루틴 없이(= 디스크가 멈춘 것과 같음) 대기열만 채운다
	pRec := &recorder{szPath: szPath, pFile: pFile, chLines: make(chan []Line, 2), chStop: make(chan struct{}), chDone: make(chan struct{}),
		fnSkip: func(iCount int) Line { return Line{M_szText: "skipped " + strings.Repeat("#", iCount)} }}
	chReturned := make(chan struct{})
	go func() {
		for iIdx := 0; iIdx < 5; iIdx++ {
			pRec.write([]Line{{M_szText: "l"}})
		}
		close(chReturned)
	}()
	select {
	case <-chReturned:
	case <-time.After(2 * time.Second):
		t.Fatal("write blocked on a full queue")
	}
	if pRec.iDropped.Load() != 3 {
		t.Fatalf("dropped = %d", pRec.iDropped.Load())
	}
	go pRec.go_writeLoop(time.Hour)
	waitRecorder(pRec.close())
	byData, _ := os.ReadFile(szPath)
	if strings.Count(string(byData), "  l\n") != 2 || !strings.Contains(string(byData), "skipped ###") {
		t.Fatalf("file = %q", byData)
	}
}

// KI-017: 내려 쓰기 실패는 새 줄을 기다리지 않고 상태(recError)에 오르고 기록이 멈춘다.
func TestRecordingFlushErrorSurfaces(t *testing.T) {
	g_durFlush = 10 * time.Millisecond
	defer func() { g_durFlush = time.Second }()
	pMgr, _ := newTestManager(t)
	pMgr.SetSender(nil)
	pMgr.Add("s1")
	if errStart := pMgr.StartRecording(filepath.Join(t.TempDir(), "x.log")); errStart != nil {
		t.Fatal(errStart)
	}
	pMgr.mtxData.Lock()
	_ = pMgr.pRecorder.pFile.Close() // 디스크 쓰기가 실패하게
	pMgr.mtxData.Unlock()
	pMgr.Feed("s1", "one line\n")
	tEnd := time.Now().Add(2 * time.Second)
	for time.Now().Before(tEnd) && pMgr.List().M_szRecError == "" {
		time.Sleep(10 * time.Millisecond)
	}
	if state := pMgr.List(); state.M_szRecError == "" || state.M_szRecording != "" {
		t.Fatalf("state = %+v", state)
	}
}

// KI-017: 같은 경로로 다시 시작해도 앞 기록이 새 파일을 덮지 않는다.
func TestRecordingRestartSamePath(t *testing.T) {
	pMgr, _ := newTestManager(t)
	pMgr.SetSender(nil)
	szPath := filepath.Join(t.TempDir(), "same.log")
	pMgr.Add("s1")
	if errStart := pMgr.StartRecording(szPath); errStart != nil {
		t.Fatal(errStart)
	}
	pMgr.Feed("s1", strings.Repeat("old line\n", 2000))
	if errStart := pMgr.StartRecording(szPath); errStart != nil {
		t.Fatal(errStart)
	}
	pMgr.Feed("s1", "new line\n")
	pMgr.StopRecording()
	byData, _ := os.ReadFile(szPath)
	if strings.Contains(string(byData), "old line") || !strings.HasSuffix(string(byData), "  web-01  new line\n") {
		t.Fatalf("file has %d bytes, tail %q", len(byData), byData[max(0, len(byData)-80):])
	}
}

// KI-019: Close 뒤에는 칸 넣기·파일로 계속 쓰기를 받지 않는다.
func TestManagerRejectsAfterClose(t *testing.T) {
	pMgr, _ := newTestManager(t)
	pMgr.Close()
	if _, errAdd := pMgr.Add("s1"); !errors.Is(errAdd, ErrClosed) {
		t.Fatalf("add after close = %v", errAdd)
	}
	if errStart := pMgr.StartRecording(filepath.Join(t.TempDir(), "x.log")); !errors.Is(errStart, ErrClosed) {
		t.Fatalf("record after close = %v", errStart)
	}
}

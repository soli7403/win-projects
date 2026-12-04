package mergedlog

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// conptyRepaint 는 실제 앱에서 받은 ConPTY 다시 그리기 원문 모양이다(2026-12-04, 터미널 폭이 바뀔 때):
// ESC[?25l ESC[H "A n=a" ESC[K \r\n … "A n=b" ESC[K \r\n ESC[K ESC[?25h + szTail
func conptyRepaint(iFrom int, iTo int, szTail string) string {
	var sb strings.Builder
	sb.WriteString("\x1b[?25l\x1b[H")
	for iNum := iFrom; iNum <= iTo; iNum++ {
		fmt.Fprintf(&sb, "A n=%d\x1b[K\r\n", iNum)
	}
	sb.WriteString("\x1b[K\x1b[?25h")
	sb.WriteString(szTail)
	return sb.String()
}

func numbered(iFrom int, iTo int) string {
	var sb strings.Builder
	for iNum := iFrom; iNum <= iTo; iNum++ {
		fmt.Fprintf(&sb, "A n=%d\r\n", iNum)
	}
	return sb.String()
}

func TestSplitterMarksRedraw(t *testing.T) {
	var sp LineSplitter
	res := sp.Feed(numbered(1, 2) + conptyRepaint(1, 2, "A n=3\r\n"))
	if strings.Join(res.M_slLines, "|") != "A n=1|A n=2|A n=1|A n=2|A n=3" {
		t.Fatalf("lines = %q", res.M_slLines)
	}
	if fmt.Sprint(res.M_slRedraw) != "[0 0 1 1 0]" {
		t.Fatalf("redraw = %v", res.M_slRedraw)
	}
	// 커서를 숨기지 않은 화면 지우기(bash clear: ESC[H ESC[2J)는 다시 그리기가 아니다
	res = sp.Feed("\x1b[H\x1b[2Jafter clear\r\n")
	if fmt.Sprint(res.M_slRedraw) != "[0]" || res.M_slLines[0] != "after clear" {
		t.Fatalf("clear = %q %v", res.M_slLines, res.M_slRedraw)
	}
	// 사용자 입력은 구간을 끝낸다
	res = sp.Feed("\x1b[?25l\x1b[Hx\r\n")
	sp.MarkInput()
	res2 := sp.Feed("echo\r\ny\r\n")
	if fmt.Sprint(res.M_slRedraw) != "[2]" || fmt.Sprint(res2.M_slRedraw) != "[0]" || res2.M_slLines[0] != "y" {
		t.Fatalf("input ends redraw: %v / %q %v", res.M_slRedraw, res2.M_slLines, res2.M_slRedraw)
	}
}

func feedLines(t *testing.T, pMgr *Manager, pEnv *fakeEnv, slChunks ...string) []string {
	t.Helper()
	for _, szChunk := range slChunks {
		pMgr.Feed("s1", szChunk)
	}
	pMgr.flush()
	var slOut []string
	for bMore := true; bMore; {
		select {
		case batch := <-pEnv.chSent:
			for _, line := range batch.M_slLines {
				if line.M_szKind == "" {
					slOut = append(slOut, line.M_szText)
				}
			}
		case <-time.After(60 * time.Millisecond):
			bMore = false
		}
	}
	return slOut
}

// ConPTY 가 크기 변경 때 다시 보낸 화면은 통합 로그에 다시 나오지 않는다. 반쪽 줄도 빠지지 않는다 (D191).
func TestRedrawDuplicatesDropped(t *testing.T) {
	pMgr, pEnv := newTestManager(t)
	pMgr.Add("s1")
	slGot := feedLines(t, pMgr, pEnv,
		numbered(1, 76)+"A n=7", // 76 까지 + 쓰다 만 "A n=7"(→ 77)
		conptyRepaint(37, 76, "A n=77\r"),
		"\n"+conptyRepaint(39, 77, ""), // 한 번 더 다시 그림(77 까지 들어 있음)
		numbered(78, 80),
	)
	var slWant []string
	for iNum := 1; iNum <= 80; iNum++ {
		slWant = append(slWant, fmt.Sprintf("A n=%d", iNum))
	}
	if strings.Join(slGot, "|") != strings.Join(slWant, "|") {
		t.Fatalf("got %d lines: %q", len(slGot), slGot)
	}
}

// 세션을 열 때 ConPTY 의 화면 지우기(빈 줄 40개)는 나오지 않는다. 다시 그리기 구간에서 처음 보는 줄은 새 줄로 나온다.
func TestRedrawBlankAndNewLines(t *testing.T) {
	pMgr, pEnv := newTestManager(t)
	pMgr.Add("s1")
	szClear := "\x1b[?9001h\x1b[?1004h\x1b[?25l\x1b[2J\x1b[m\x1b[H" + strings.Repeat("\r\n", 40) + "\x1b[H\x1b]0;powershell.exe\x07\x1b[?25h"
	slGot := feedLines(t, pMgr, pEnv,
		szClear,
		"first\r\nsecond\r\n",
		"\x1b[?25l\x1b[Hfirst\x1b[K\r\nsecond\x1b[K\r\nthird new\x1b[K\r\nfourth new\x1b[K\r\n\x1b[?25h",
		"second\r\n", // 구간 밖이면 같은 글이라도 그대로 나온다
	)
	if strings.Join(slGot, "|") != "first|second|third new|fourth new|second" {
		t.Fatalf("lines = %q", slGot)
	}
}

// 다시 그리기 구간의 첫 줄이 최근에 보낸 줄에 없으면(맞출 곳이 없으면) 걸러 내지 않는다.
func TestRedrawNoMatchKeepsAll(t *testing.T) {
	pMgr, pEnv := newTestManager(t)
	pMgr.Add("s1")
	slGot := feedLines(t, pMgr, pEnv,
		"a\r\nb\r\n",
		"\x1b[?25l\x1b[Hx\r\nb\r\n\x1b[?25h", // x 는 처음 — 이 구간은 그만 맞춘다(b 도 나옴)
	)
	if strings.Join(slGot, "|") != "a|b|x|b" {
		t.Fatalf("lines = %q", slGot)
	}
}

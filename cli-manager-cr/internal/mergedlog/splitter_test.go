package mergedlog

import (
	"strings"
	"testing"
)

func feedAll(pSp *LineSplitter, slChunks ...string) ([]string, int) {
	var slLines []string
	iAlt := 0
	for _, szChunk := range slChunks {
		res := pSp.Feed(szChunk)
		slLines = append(slLines, res.M_slLines...)
		if res.M_bAltEnter {
			iAlt++
		}
	}
	return slLines, iAlt
}

func TestSplitterRules(t *testing.T) {
	var sp LineSplitter
	slLines, iAlt := feedAll(&sp,
		"\x1b[31mERROR\x1b[0m x\r\n", // 색 지움, CRLF 는 줄바꿈 하나
		"10%\r55%\r100%\n",           // \r 뒤 글자는 처음부터 다시
		"ab\bc\x7fd\n",               // 백스페이스·DEL
		"a\tb\x07c\n",                // 탭은 빈칸, 벨은 버림
		"\x1b]0;title\x07osc\n",      // OSC(창 제목) 지움
		"\x1b]8;;http://x\x1b\\link\n",
		"\x1b(Bcharset\n",
		"half", " line\n", // 조각 사이에서 이어짐
		"\x1b[", "1mcsi split\n", // 시퀀스가 조각 사이에서 잘림
		"\x1b[?1049h", "vim screen\nmore\n", "\x1b[?1049l", "back\n", // 대체 화면 동안은 버림
		"\x1b[?1049h\x1b[?1049h\x1b[?1049lx\n", // 대체 화면에 두 번 들어가도 표시 한 번
	)
	want := []string{"ERROR x", "100%", "ad", "a bc", "osc", "link", "charset", "half line", "csi split", "back", "x"}
	if strings.Join(slLines, "|") != strings.Join(want, "|") {
		t.Fatalf("lines = %q", slLines)
	}
	if iAlt != 2 {
		t.Fatalf("alt enter = %d, want 2", iAlt)
	}
}

func TestSplitterLongLineAndUnicode(t *testing.T) {
	var sp LineSplitter
	slLines, _ := feedAll(&sp, strings.Repeat("가", G_ciLineMax+10)+"끝\n", "한글 로그 ✓\n")
	if len([]rune(slLines[0])) != G_ciLineMax || !strings.HasSuffix(slLines[0], "끝") {
		t.Fatalf("long line len = %d", len([]rune(slLines[0])))
	}
	if slLines[1] != "한글 로그 ✓" {
		t.Fatalf("unicode = %q", slLines[1])
	}
}

func TestSplitterInputEcho(t *testing.T) {
	var sp LineSplitter
	slLines, _ := feedAll(&sp, "out1\n$ ")
	sp.MarkInput()
	more, _ := feedAll(&sp, "ls\r\n", "file1\nfile2\n")
	slLines = append(slLines, more...)
	sp.MarkInput() // 줄 처음에 입력(에코가 새 줄로 시작)
	more, _ = feedAll(&sp, "^C\r\n", "next\n")
	slLines = append(slLines, more...)
	if strings.Join(slLines, "|") != "out1|file1|file2|next" {
		t.Fatalf("lines = %q", slLines)
	}
}

func BenchmarkSplitter(b *testing.B) {
	szChunk := strings.Repeat("20261204T00:27:43.477Z INF 00409278772823912448 module='MCX_CORE' action='DEPOSIT_TEXT' status=201\r\n", 100)
	var sp LineSplitter
	b.SetBytes(int64(len(szChunk)))
	for i := 0; i < b.N; i++ {
		sp.Feed(szChunk)
	}
}

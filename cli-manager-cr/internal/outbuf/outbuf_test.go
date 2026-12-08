package outbuf

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func newTestStore(iMax int) *Store {
	pStore := New(iMax)
	pStore.SetEnabled(true)
	i64Tick := int64(1000)
	pStore.fnNow = func() time.Time {
		i64Tick++
		return time.UnixMilli(i64Tick)
	}
	return pStore
}

func texts(slLines []Line) []string {
	slOut := make([]string, len(slLines))
	for iIdx, line := range slLines {
		slOut[iIdx] = line.M_szText
	}
	return slOut
}

// 꺼져 있으면 아무것도 모으지 않는다.
func TestDisabledCollectsNothing(t *testing.T) {
	pStore := New(10)
	pStore.Feed("s1", "hello\r\n")
	if slLines := pStore.Lines("s1"); slLines != nil {
		t.Fatalf("꺼진 상태에서 줄이 쌓였다: %v", slLines)
	}
}

// 줄 번호는 1부터 이어지고, 제어 문자는 걷힌다. 조각이 줄 중간에서 잘려도 한 줄로 잇는다.
func TestFeedSplitsLinesAndNumbers(t *testing.T) {
	pStore := newTestStore(10)
	pStore.Feed("s1", "\x1b[32mone\x1b[0m\r\ntw")
	pStore.Feed("s1", "o\r\nthree")
	slLines := pStore.Lines("s1")
	if got := fmt.Sprint(texts(slLines)); got != "[one two]" {
		t.Fatalf("줄 = %s", got)
	}
	if slLines[0].M_i64No != 1 || slLines[1].M_i64No != 2 {
		t.Fatalf("줄 번호 = %d, %d", slLines[0].M_i64No, slLines[1].M_i64No)
	}
	info := pStore.Info("s1")
	if info.M_iCount != 2 || info.M_i64First != 1 || info.M_i64Last != 2 || info.M_i64LastTime == 0 {
		t.Fatalf("상태 = %+v", info)
	}
}

// 한도를 넘으면 오래된 줄이 밀려나고 번호는 계속 늘어난다.
func TestRingDropsOldest(t *testing.T) {
	pStore := newTestStore(3)
	for iIdx := 1; iIdx <= 5; iIdx++ {
		pStore.Feed("s1", fmt.Sprintf("line%d\n", iIdx))
	}
	slLines := pStore.Lines("s1")
	if got := fmt.Sprint(texts(slLines)); got != "[line3 line4 line5]" {
		t.Fatalf("줄 = %s", got)
	}
	info := pStore.Info("s1")
	if info.M_i64First != 3 || info.M_i64Last != 5 || info.M_iCount != 3 {
		t.Fatalf("상태 = %+v", info)
	}
}

// 입력 에코 줄(프롬프트와 친 명령)은 남긴다 — 통합 로그와 다르다.
func TestInputEchoKept(t *testing.T) {
	pStore := newTestStore(10)
	pStore.Feed("s1", "$ ")
	pStore.Input("s1", "ls\r")
	pStore.Feed("s1", "ls\r\nfile.txt\r\n")
	if got := fmt.Sprint(texts(pStore.Lines("s1"))); got != "[$ ls file.txt]" {
		t.Fatalf("줄 = %s", got)
	}
}

// 전체 화면 프로그램의 화면은 보관하지 않고 표시 줄 하나만 둔다.
func TestAltScreenSkipped(t *testing.T) {
	pStore := newTestStore(10)
	pStore.Feed("s1", "before\r\n\x1b[?1049hSECRET SCREEN\r\nmore\r\n\x1b[?1049lafter\r\n")
	slGot := texts(pStore.Lines("s1"))
	if fmt.Sprint(slGot) != fmt.Sprint([]string{"before", G_cszAltMark, "after"}) {
		t.Fatalf("줄 = %q", slGot)
	}
}

// 다시 그리기 구간(커서를 숨기고 처음으로 옮긴 뒤 다시 보낸 화면)의 줄은 이미 있으면 다시 쌓지 않는다.
func TestRedrawDuplicatesSkipped(t *testing.T) {
	pStore := newTestStore(50)
	pStore.Feed("s1", "PS C:\\> dir\r\na.txt\r\nb.txt\r\n")
	pStore.Feed("s1", "\x1b[?25l\x1b[HPS C:\\> dir\x1b[K\r\na.txt\x1b[K\r\nb.txt\x1b[K\r\n\x1b[K\r\n\x1b[?25h")
	pStore.Feed("s1", "new line\r\n")
	if got := fmt.Sprint(texts(pStore.Lines("s1"))); got != "[PS C:\\> dir a.txt b.txt new line]" {
		t.Fatalf("줄 = %s", got)
	}
}

// 다시 그리기 구간이어도 처음 보는 줄은 남긴다.
func TestRedrawNewLineKept(t *testing.T) {
	pStore := newTestStore(50)
	pStore.Feed("s1", "old\r\n")
	pStore.Feed("s1", "\x1b[?25l\x1b[Hold\r\nfresh\r\n\x1b[?25h")
	if got := fmt.Sprint(texts(pStore.Lines("s1"))); got != "[old fresh]" {
		t.Fatalf("줄 = %s", got)
	}
}

// 사용자 입력은 다시 그리기 구간을 끝낸다 — 그 뒤의 같은 글은 새 출력이다.
func TestInputEndsRedraw(t *testing.T) {
	pStore := newTestStore(50)
	pStore.Feed("s1", "same\r\n")
	pStore.Feed("s1", "\x1b[?25l\x1b[H")
	pStore.Input("s1", "x")
	pStore.Feed("s1", "same\r\n")
	if got := fmt.Sprint(texts(pStore.Lines("s1"))); got != "[same same]" {
		t.Fatalf("줄 = %s", got)
	}
}

// 끄면 모두 비우고, 세션을 닫으면 그 세션만 지운다. 다시 연결되면 반쪽 줄을 잇지 않는다.
func TestDisableDropReconnect(t *testing.T) {
	pStore := newTestStore(10)
	pStore.Feed("s1", "a\nhalf")
	pStore.Feed("s2", "b\n")
	pStore.Reconnected("s1")
	pStore.Feed("s1", "whole\n")
	if got := fmt.Sprint(texts(pStore.Lines("s1"))); got != "[a whole]" {
		t.Fatalf("다시 연결 뒤 줄 = %s", got)
	}
	pStore.Drop("s1")
	if pStore.Lines("s1") != nil || pStore.Lines("s2") == nil {
		t.Fatalf("Drop 이 다른 세션을 건드렸거나 지우지 못했다")
	}
	pStore.SetEnabled(false)
	if pStore.Lines("s2") != nil || pStore.Info("s2").M_iCount != 0 {
		t.Fatalf("끈 뒤에도 줄이 남았다")
	}
	pStore.Feed("s2", "c\n")
	if pStore.Lines("s2") != nil {
		t.Fatalf("끈 뒤에 줄이 쌓였다")
	}
}

// 여러 세션이 동시에 쓰고 읽어도 깨지지 않는다(-race 로 본다).
func TestConcurrentFeedAndRead(t *testing.T) {
	pStore := newTestStore(100)
	pStore.fnNow = time.Now
	var wg sync.WaitGroup
	for iWriter := 0; iWriter < 4; iWriter++ {
		wg.Add(1)
		go func(iWriter int) {
			defer wg.Done()
			szId := fmt.Sprintf("s%d", iWriter%2)
			for iIdx := 0; iIdx < 500; iIdx++ {
				pStore.Feed(szId, "line\n")
				pStore.Input(szId, "x")
			}
		}(iWriter)
	}
	for iReader := 0; iReader < 2; iReader++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for iIdx := 0; iIdx < 500; iIdx++ {
				_ = pStore.Lines("s0")
				_ = pStore.Info("s1")
			}
		}()
	}
	wg.Wait()
	if info := pStore.Info("s0"); info.M_i64Last != 1000 || info.M_iCount != 100 {
		t.Fatalf("상태 = %+v", info)
	}
}

// 지난 출력 채워 넣기 (D224): 한 번만, 이미 모은 줄 앞에. 한도의 절반까지만 채운다. 용량을 알린다.
func TestSeed(t *testing.T) {
	pStore := New(10)
	if pStore.Seed("s1", []string{"x"}) {
		t.Fatal("꺼져 있는데 받았다")
	}
	pStore.SetEnabled(true)
	pStore.Feed("s1", "live 1\r\nlive 2\r\n")
	slOld := []string{"o1", "o2", "o3", "o4", "o5", "o6", "o7"}
	if !pStore.Seed("s1", slOld) {
		t.Fatal("받지 않았다")
	}
	if pStore.Seed("s1", []string{"again"}) {
		t.Fatal("두 번 받았다")
	}
	slLines := pStore.Lines("s1")
	var slText []string
	for iIdx, line := range slLines {
		if line.M_i64No != int64(iIdx+1) {
			t.Fatalf("줄 번호 = %d (자리 %d)", line.M_i64No, iIdx)
		}
		slText = append(slText, line.M_szText)
	}
	if szGot := strings.Join(slText, "|"); szGot != "o3|o4|o5|o6|o7|"+G_cszSeedMark+"|live 1|live 2" {
		t.Fatalf("줄 = %s", szGot)
	}
	info := pStore.Info("s1")
	if info.M_iCap != 10 || info.M_iSeeded != 5 || pStore.Info("none").M_iCap != 10 {
		t.Fatalf("info = %+v", info)
	}
	pStore.Feed("s1", "live 3\r\n")
	if lineLast := pStore.Lines("s1"); lineLast[len(lineLast)-1].M_i64No != 9 {
		t.Fatalf("이어지는 줄 번호 = %d", lineLast[len(lineLast)-1].M_i64No)
	}
}

// 비밀 키 블록의 줄에는 표시가 붙는다 (D227).
func TestKeyBlockFlag(t *testing.T) {
	pStore := New(0)
	pStore.SetEnabled(true)
	pStore.Feed("s1", "a\r\n-----BEGIN RSA PRIVATE KEY-----\r\nMIIE\r\n-----END RSA PRIVATE KEY-----\r\nb\r\n")
	var slFlags []bool
	for _, line := range pStore.Lines("s1") {
		slFlags = append(slFlags, line.M_bKey)
	}
	if fmt.Sprint(slFlags) != "[false true true true false]" {
		t.Fatalf("표시 = %v", slFlags)
	}
}

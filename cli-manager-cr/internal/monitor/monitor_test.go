package monitor

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"math"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestParseCpuAndPercent(t *testing.T) {
	prev, bOk := parseCpuLine("cpu  100 0 100 700 100 0 0 0 0 0")
	if !bOk || prev.u64Total != 1000 || prev.u64Idle != 800 {
		t.Fatalf("prev = %+v %v", prev, bOk)
	}
	cur, _ := parseCpuLine("cpu  200 0 200 1300 100 0 0 0 0 0") // +800 전체, +600 쉼 → 25%
	if f64, bOk := cpuPercent(prev, cur); !bOk || f64 != 25 {
		t.Fatalf("cpu%% = %v %v", f64, bOk)
	}
	if _, bOk := cpuPercent(cur, cur); bOk {
		t.Fatal("same sample should not give a value")
	}
	if _, bOk := parseCpuLine("cpu0 1 2 3 4"); bOk {
		t.Fatal("per-core line is not the total")
	}
}

func TestMemPercent(t *testing.T) {
	if f64, _ := memPercent(map[string]uint64{"MemTotal:": 1000, "MemAvailable:": 250}); f64 != 75 {
		t.Fatalf("mem = %v", f64)
	}
	// MemAvailable 이 없는 옛 커널: MemFree+Buffers+Cached
	if f64, _ := memPercent(map[string]uint64{"MemTotal:": 1000, "MemFree:": 100, "Buffers:": 50, "Cached:": 350}); f64 != 50 {
		t.Fatalf("old kernel mem = %v", f64)
	}
	if _, bOk := memPercent(map[string]uint64{}); bOk {
		t.Fatal("no MemTotal")
	}
}

func TestCommandShape(t *testing.T) {
	szCmd := Command(0)
	for _, szWant := range []string{"sh -c '", "/proc/stat", "/proc/meminfo", "sleep 5", "echo E"} {
		if !strings.Contains(szCmd, szWant) {
			t.Fatalf("command missing %q: %s", szWant, szCmd)
		}
	}
	if strings.Count(szCmd, "'") != 2 {
		t.Fatalf("command must have exactly one single-quoted body: %s", szCmd)
	}
	if !strings.Contains(Command(99), "sleep 60") || !strings.Contains(Command(1), "sleep 1") {
		t.Fatal("interval not clamped")
	}
}

const g_cszBlock1 = "C cpu  100 0 100 700 100 0 0 0 0 0\nM MemTotal: 1000\nM MemAvailable: 250\nE\n"
const g_cszBlock2 = "C cpu  200 0 200 1300 100 0 0 0 0 0\nM MemTotal: 1000\nM MemAvailable: 500\nE\n"

func TestParserSamples(t *testing.T) {
	pParser := newParser()
	var slGot []Sample
	for _, szLine := range strings.Split(g_cszBlock1+g_cszBlock2, "\n") {
		if sample, bDone := pParser.feedLine(szLine, 42); bDone {
			slGot = append(slGot, sample)
		}
	}
	if len(slGot) != 2 || slGot[0].M_f64Cpu != -1 || slGot[0].M_f64Mem != 75 || slGot[1].M_f64Cpu != 25 || slGot[1].M_f64Mem != 50 {
		t.Fatalf("samples = %+v", slGot)
	}
	pBad := newParser()
	pBad.feedLine("E", 1)
	if !pBad.unsupported() {
		t.Fatal("empty block should mean unsupported")
	}
}

// fakeRunner 는 정해 둔 출력을 내고 닫히면 끝나는 스트림이다.
type fakeRunner struct {
	mtxData  sync.Mutex
	szOut    string
	errStart error
	iStarts  int
	slCmds   []string
	bHold    bool // true 면 출력 뒤 닫힐 때까지 기다린다
}

func (pRun *fakeRunner) StartStream(szCommand string) (io.Reader, func(), error) {
	pRun.mtxData.Lock()
	pRun.iStarts++
	pRun.slCmds = append(pRun.slCmds, szCommand)
	pRun.mtxData.Unlock()
	if pRun.errStart != nil {
		return nil, nil, pRun.errStart
	}
	pReader, pWriter := io.Pipe()
	chStop := make(chan struct{})
	var once sync.Once
	go func() {
		_, _ = io.WriteString(pWriter, pRun.szOut)
		if pRun.bHold {
			<-chStop
		}
		_ = pWriter.Close()
	}()
	return pReader, func() { once.Do(func() { close(chStop); _ = pReader.Close() }) }, nil
}

type events struct {
	mtxData sync.Mutex
	slNames []string
	chAny   chan struct{}
}

func (pEv *events) emit(szEvent string, anyData ...any) {
	pEv.mtxData.Lock()
	pEv.slNames = append(pEv.slNames, szEvent)
	pEv.mtxData.Unlock()
	select {
	case pEv.chAny <- struct{}{}:
	default:
	}
}

func waitFor(t *testing.T, fnCond func() bool) {
	t.Helper()
	tEnd := time.Now().Add(3 * time.Second)
	for time.Now().Before(tEnd) {
		if fnCond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timeout")
}

func TestManagerSlotsAndSamples(t *testing.T) {
	g_durRetry = 20 * time.Millisecond
	pRun := &fakeRunner{szOut: g_cszBlock1 + g_cszBlock2, bHold: true}
	mapOpen := map[string]bool{"s1": true, "s2": true, "s3": true, "s4": true, "s5": true, "s6": true, "s7": true}
	var mtxOpen sync.Mutex
	src := func(szId string) (SessionView, bool) {
		mtxOpen.Lock()
		defer mtxOpen.Unlock()
		if !mapOpen[szId] {
			return SessionView{}, false
		}
		return SessionView{M_szTitle: "web-" + szId, M_szTarget: "kai@" + szId, Runner: pRun}, true
	}
	pEv := &events{chAny: make(chan struct{}, 1)}
	pMgr := NewManager(5, src, pEv.emit)
	defer pMgr.RemoveAll()

	if iSlot, err := pMgr.Add("s1"); err != nil || iSlot != 0 {
		t.Fatalf("first add = %d %v", iSlot, err)
	}
	if iSlot, _ := pMgr.Add("s1"); iSlot != 0 {
		t.Fatal("same session should keep its slot")
	}
	waitFor(t, func() bool { sl, _, _ := pMgr.Samples("s1"); return len(sl) == 2 })
	slSamples, szTitle, _ := pMgr.Samples("s1")
	if szTitle != "web-s1" || slSamples[1].M_f64Cpu != 25 {
		t.Fatalf("samples = %+v %s", slSamples, szTitle)
	}
	if !strings.Contains(pRun.slCmds[0], "sleep 5") {
		t.Fatalf("interval not in command: %s", pRun.slCmds[0])
	}
	for _, szId := range []string{"s2", "s3", "s4", "s5", "s6"} {
		if _, err := pMgr.Add(szId); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pMgr.Add("s7"); !errors.Is(err, ErrFull) {
		t.Fatalf("7th add = %v", err)
	}
	pMgr.Remove("s3")
	if iSlot, _ := pMgr.Add("s7"); iSlot != 2 {
		t.Fatalf("freed slot reused = %d", iSlot)
	}
	// 세션이 닫히면 칸이 비워진다
	mtxOpen.Lock()
	delete(mapOpen, "s2")
	mtxOpen.Unlock()
	pMgr.SetInterval(7) // 다시 시작하면서 세션을 다시 본다
	waitFor(t, func() bool { return !pMgr.Has("s2") })
	if pMgr.Interval() != 7 {
		t.Fatal("interval not set")
	}
	if iRemoved := pMgr.RemoveAll(); iRemoved != 5 {
		t.Fatalf("removed = %d", iRemoved)
	}
}

func TestManagerRefusedAndUnsupported(t *testing.T) {
	g_durRetry = 20 * time.Millisecond
	pRefused := &fakeRunner{errStart: errors.New("ssh: rejected: administratively prohibited")}
	pMgr := NewManager(5, func(string) (SessionView, bool) { return SessionView{Runner: pRefused}, true }, nil)
	_, _ = pMgr.Add("r")
	waitFor(t, func() bool { sl := pMgr.List(false); return len(sl) == 1 && sl[0].M_szState == G_cszStateRefused })
	pMgr.RemoveAll()

	pNoProc := &fakeRunner{szOut: "E\n", bHold: true}
	pMgr2 := NewManager(5, func(string) (SessionView, bool) { return SessionView{Runner: pNoProc}, true }, nil)
	_, _ = pMgr2.Add("u")
	waitFor(t, func() bool { sl := pMgr2.List(false); return len(sl) == 1 && sl[0].M_szState == G_cszStateUnsupported })
	pMgr2.RemoveAll()
}

func TestKeepOneHour(t *testing.T) {
	pRun := &fakeRunner{}
	pMgr := NewManager(5, func(string) (SessionView, bool) { return SessionView{Runner: pRun}, true }, nil)
	pEntry := &entry{iSlot: 0, szSessionId: "k"}
	pMgr.arrSlots[0] = pEntry
	i64Base := time.Now().UnixMilli()
	pMgr.addSample(pEntry, Sample{M_i64At: i64Base})
	pMgr.addSample(pEntry, Sample{M_i64At: i64Base + 30*60*1000})
	pMgr.addSample(pEntry, Sample{M_i64At: i64Base + 61*60*1000})
	if sl, _, _ := pMgr.Samples("k"); len(sl) != 2 || sl[0].M_i64At != i64Base+30*60*1000 {
		t.Fatalf("kept = %+v", sl)
	}
}

func TestWriteXlsx(t *testing.T) {
	var buf bytes.Buffer
	t0 := time.Date(2026, 12, 3, 14, 3, 25, 0, time.UTC)
	slSamples := []Sample{{M_i64At: t0.UnixMilli(), M_f64Cpu: -1, M_f64Mem: 62.5}, {M_i64At: t0.Add(5 * time.Second).UnixMilli(), M_f64Cpu: 37.2, M_f64Mem: 63}}
	if err := WriteXlsx(&buf, "web-01 [prod]", [3]string{"시각", "CPU (%)", "메모리 (%)"}, slSamples, time.UTC); err != nil {
		t.Fatal(err)
	}
	pZip, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	mapFiles := map[string]string{}
	for _, pFile := range pZip.File {
		pRc, _ := pFile.Open()
		bData, _ := io.ReadAll(pRc)
		_ = pRc.Close()
		mapFiles[pFile.Name] = string(bData)
	}
	szSheet := mapFiles["xl/worksheets/sheet1.xml"]
	for _, szWant := range []string{"<t>메모리 (%)</t>", "<v>62.5</v>", "<v>37.2</v>", `<c r="A2" s="1"><v>46359.58570602</v>`} {
		if !strings.Contains(szSheet, szWant) {
			t.Fatalf("sheet missing %q:\n%s", szWant, szSheet)
		}
	}
	if strings.Contains(szSheet, `<c r="B2">`) {
		t.Fatal("missing cpu should leave the cell empty")
	}
	if !strings.Contains(mapFiles["xl/workbook.xml"], `name="web-01 _prod_"`) {
		t.Fatalf("sheet name: %s", mapFiles["xl/workbook.xml"])
	}
	for _, szName := range []string{"[Content_Types].xml", "_rels/.rels", "xl/_rels/workbook.xml.rels", "xl/styles.xml"} {
		if mapFiles[szName] == "" {
			t.Fatalf("missing part %s", szName)
		}
	}
}

// 서버 하나에 모니터링은 하나: 같은 서버(열쇠가 같음)의 다른 세션을 넣으면 그 칸과 ErrAlready, 새 칸 없음.
// 같은 세션을 다시 넣어도 ErrAlready. 이 판정은 다 찼는지보다 먼저다.
func TestManagerOnePerServer(t *testing.T) {
	g_durRetry = 20 * time.Millisecond
	pRun := &fakeRunner{szOut: g_cszBlock1, bHold: true}
	mapKey := map[string]string{"a1": "host:h1", "a2": "host:h1", "b": "host:h2", "c": "target:kai@x:22", "d": "target:kai@x:22"}
	pMgr := NewManager(5, func(szId string) (SessionView, bool) {
		return SessionView{M_szTitle: "t-" + szId, M_szServerKey: mapKey[szId], Runner: pRun}, true
	}, nil)
	defer pMgr.RemoveAll()
	if iSlot, err := pMgr.Add("a1"); err != nil || iSlot != 0 {
		t.Fatalf("a1 = %d %v", iSlot, err)
	}
	if iSlot, err := pMgr.Add("a2"); !errors.Is(err, ErrAlready) || iSlot != 0 {
		t.Fatalf("same server other session = %d %v", iSlot, err)
	}
	if iSlot, err := pMgr.Add("a1"); !errors.Is(err, ErrAlready) || iSlot != 0 {
		t.Fatalf("same session again = %d %v", iSlot, err)
	}
	_, _ = pMgr.Add("b")
	_, _ = pMgr.Add("c")
	if _, err := pMgr.Add("d"); !errors.Is(err, ErrAlready) {
		t.Fatalf("same ad-hoc target = %v", err)
	}
	if pMgr.Count() != 3 {
		t.Fatalf("count = %d", pMgr.Count())
	}
	if sl := pMgr.List(false); sl[0].M_szServerKey != "host:h1" {
		t.Fatalf("serverKey not listed: %+v", sl[0])
	}
}

// TestWriteXlsxChartParts 는 표본이 있으면 꺾은선 차트(시트 데이터 범위를 가리킴, 가로 hh:mm:ss)가 들어가는지 본다 (D185).
func TestWriteXlsxChartParts(t *testing.T) {
	var buf bytes.Buffer
	t0 := time.Date(2026, 12, 3, 14, 0, 0, 0, time.UTC)
	slSamples := []Sample{{M_i64At: t0.UnixMilli(), M_f64Cpu: -1, M_f64Mem: 50}, {M_i64At: t0.Add(5 * time.Second).UnixMilli(), M_f64Cpu: 30, M_f64Mem: 51}}
	if err := WriteXlsx(&buf, "it's web", [3]string{"시각", "CPU (%)", "메모리 (%)"}, slSamples, time.UTC); err != nil {
		t.Fatal(err)
	}
	pZip, _ := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	mapFiles := map[string]string{}
	for _, pFile := range pZip.File {
		pRc, _ := pFile.Open()
		bData, _ := io.ReadAll(pRc)
		_ = pRc.Close()
		mapFiles[pFile.Name] = string(bData)
	}
	szChart := mapFiles["xl/charts/chart1.xml"]
	for _, szWant := range []string{"<c:lineChart>", "&apos;it&apos;&apos;s web&apos;!$B$2:$B$3", "!$C$2:$C$3", "!$A$2:$A$3", `formatCode="hh:mm:ss"`, `<c:max val="100"/>`, `<c:majorUnit val="25"/>`, "4F8CFF", "22C55E", `<c:dispBlanksAs val="gap"/>`} {
		if !strings.Contains(szChart, szWant) && !strings.Contains(szChart, strings.ReplaceAll(szWant, "&apos;", "'")) {
			t.Fatalf("chart missing %q", szWant)
		}
	}
	if !strings.Contains(mapFiles["xl/worksheets/sheet1.xml"], `<drawing r:id="rId1"/>`) || mapFiles["xl/drawings/drawing1.xml"] == "" ||
		!strings.Contains(mapFiles["[Content_Types].xml"], "drawingml.chart+xml") {
		t.Fatal("drawing parts missing")
	}
	// 표본이 없으면 차트를 넣지 않는다
	var empty bytes.Buffer
	_ = WriteXlsx(&empty, "x", [3]string{"a", "b", "c"}, nil, time.UTC)
	pEmpty, _ := zip.NewReader(bytes.NewReader(empty.Bytes()), int64(empty.Len()))
	for _, pFile := range pEmpty.File {
		if strings.Contains(pFile.Name, "chart") {
			t.Fatal("chart without samples")
		}
	}
}

// TestWriteXlsxSampleFile 은 DT_XLSX_OUT 경로에 1시간 분량 예시 파일을 쓴다(Excel 로 열어 보는 수동 확인용, 기본은 건너뜀).
func TestWriteXlsxSampleFile(t *testing.T) {
	szOut := os.Getenv("DT_XLSX_OUT")
	if szOut == "" {
		t.Skip("DT_XLSX_OUT 일 때만")
	}
	t0 := time.Date(2026, 12, 3, 13, 0, 0, 0, time.Local)
	var slSamples []Sample
	for i := 0; i < 720; i++ {
		if i >= 300 && i < 330 { // 2분 30초 끊김
			continue
		}
		cpu := 20 + 15*math.Sin(float64(i)/40) + float64(i%7)
		if i == 0 {
			cpu = -1
		}
		slSamples = append(slSamples, Sample{M_i64At: t0.Add(time.Duration(i) * 5 * time.Second).UnixMilli(), M_f64Cpu: math.Round(cpu*10) / 10, M_f64Mem: 60 + 5*math.Cos(float64(i)/90)})
	}
	pFile, err := os.Create(szOut)
	if err != nil {
		t.Fatal(err)
	}
	defer pFile.Close()
	if err := WriteXlsx(pFile, "DC1_MSA01(213)", [3]string{"시각", "CPU (%)", "메모리 (%)"}, slSamples, time.Local); err != nil {
		t.Fatal(err)
	}
}

// 디스크 용량(D186): df -P 줄에서 실제 디스크만, 같은 장치는 가장 짧은 마운트 하나, 사용률 높은 순.
func TestSummarizeDisk(t *testing.T) {
	slLines := []string{
		"Filesystem     1024-blocks      Used Available Capacity Mounted on",
		"devtmpfs           4096000         0   4096000       0% /dev",
		"tmpfs              8000000      1000   7999000       1% /run",
		"/dev/mapper/rl-root 52403200 30000000 22403200      58% /",
		"/dev/sda1           1038336    400000    638336      39% /boot",
		"/dev/mapper/rl-var  20961280 19000000   1961280      91% /var",
		"/dev/mapper/rl-var  20961280 19000000   1961280      91% /var/lib/docker/bind",
		"/dev/loop3            65536     65536         0     100% /snap/core/123",
		"overlay            52403200 30000000  22403200      58% /var/lib/docker/overlay2/x/merged",
		"//nas/share       1000000    500000    500000      50% /mnt/my share",
	}
	pDisk := summarizeDisk(slLines)
	slGot := []string{}
	for _, m := range pDisk.M_slMounts {
		slGot = append(slGot, m.M_szMount)
	}
	if strings.Join(slGot, "|") != "/var|/|/mnt/my share|/boot" {
		t.Fatalf("mounts = %q", slGot)
	}
	if pDisk.M_slMounts[0].M_f64Pct != 91 || pDisk.M_slMounts[0].M_i64FreeKb != 1961280 || pDisk.M_slMounts[0].M_i64SizeKb != 20961280 {
		t.Fatalf("top = %+v", pDisk.M_slMounts[0])
	}
	// 파서: df 를 읽은 표본에만 disk 가 실린다
	pParser := newParser()
	var slSamples []Sample
	for _, szLine := range strings.Split(g_cszBlock1+"D Filesystem 1024-blocks Used Available Capacity Mounted on\nD /dev/sda1 100 80 20 80% /\nE\n"+g_cszBlock2, "\n") {
		if sample, bDone := pParser.feedLine(szLine, 1); bDone {
			slSamples = append(slSamples, sample)
		}
	}
	if len(slSamples) != 3 || slSamples[0].M_pDisk != nil || slSamples[1].M_pDisk == nil || slSamples[1].M_pDisk.M_slMounts[0].M_f64Pct != 80 || slSamples[2].M_pDisk != nil {
		t.Fatalf("disk per sample = %+v", slSamples)
	}
	// 명령: 주기 5초면 12번째 표본마다(60초), 60초 주기면 매번
	if !strings.Contains(Command(5), "$((i % 12))") || !strings.Contains(Command(60), "$((i % 1))") || !strings.Contains(Command(5), "df -P") {
		t.Fatalf("command = %s", Command(5))
	}
}

package monitor

import (
	"bufio"
	"encoding/base64"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"
)

// OS 별 명령(D187): 유닉스 sh 반복문 안의 uname 갈래, Windows PowerShell, 그리고 sh 가 없을 때 바꿔 보기.

func feedAll(pParser *parser, szOut string) []Sample {
	var slSamples []Sample
	for _, szLine := range strings.Split(szOut, "\n") {
		if sample, bDone := pParser.feedLine(szLine, 1); bDone {
			slSamples = append(slSamples, sample)
		}
	}
	return slSamples
}

func TestParserFreeBSD(t *testing.T) {
	szBlock := func(u64User, u64Idle string) string {
		return "S kern.cp_time: " + u64User + " 0 100 0 " + u64Idle + "\nS hw.physmem: 8589934592\nS hw.pagesize: 4096\n" +
			"S vm.stats.vm.v_free_count: 524288\nS vm.stats.vm.v_inactive_count: 524288\n" +
			"D zroot/ROOT/default 100 91 9 91% /\nE\n"
	}
	slSamples := feedAll(newParser(), szBlock("100", "800")+szBlock("400", "1500"))
	if len(slSamples) != 2 {
		t.Fatalf("samples = %+v", slSamples)
	}
	// CPU: 첫 표본 없음, 둘째 = (300+0)/(300+700)=30%. 메모리: 쓸 수 있음 (524288+524288)×4K = 4G / 8G → 50%
	if slSamples[0].M_f64Cpu != -1 || slSamples[1].M_f64Cpu != 30 || slSamples[1].M_f64Mem != 50 {
		t.Fatalf("freebsd = %+v", slSamples)
	}
	if slSamples[0].M_pDisk == nil || slSamples[0].M_pDisk.M_slMounts[0].M_szMount != "/" {
		t.Fatalf("zfs disk = %+v", slSamples[0].M_pDisk)
	}
}

func TestParserMacOS(t *testing.T) {
	szOut := "I   7  3 90  1.80 1.75 1.70\nS hw.memsize: 17179869184\n" +
		"V Mach Virtual Memory Statistics: (page size of 16384 bytes)\nV Pages free:                              131072.\n" +
		"V Pages active:                            500000.\nV Pages inactive:                          131072.\nV Pages speculative:                        65536.\n" +
		"D /dev/disk3s1s1 100 10 90 10% /\nD /dev/disk3s5 100 85 15 85% /System/Volumes/Data\nD /dev/disk3s6 100 99 1 99% /System/Volumes/VM\nE\n"
	slSamples := feedAll(newParser(), szOut)
	// CPU 는 iostat 가 잰 값(100 − 90) 그대로 — 첫 표본부터. 메모리: 쓸 수 있음 (131072+131072+65536)×16K = 5G / 16G → 68.8%
	if len(slSamples) != 1 || slSamples[0].M_f64Cpu != 10 || slSamples[0].M_f64Mem != 68.8 {
		t.Fatalf("mac = %+v", slSamples)
	}
	// /System/Volumes/VM 은 빼고 Data 를 가장 찬 곳으로
	pDisk := slSamples[0].M_pDisk
	if pDisk == nil || len(pDisk.M_slMounts) != 2 || pDisk.M_slMounts[0].M_szMount != "/System/Volumes/Data" {
		t.Fatalf("mac disk = %+v", pDisk)
	}
	// iostat 가 없으면(빈 줄) CPU 만 없다
	if slSamples := feedAll(newParser(), "I \nS hw.memsize: 100\nV Pages free: 1.\nE\n"); slSamples[0].M_f64Cpu != -1 || slSamples[0].M_f64Mem < 0 {
		t.Fatalf("mac without iostat = %+v", slSamples)
	}
}

func TestCommandHasOsBranches(t *testing.T) {
	szCmd := Command(5)
	for _, szWant := range []string{"uname -s", "Darwin)", "FreeBSD)", "kern.cp_time", "vm_stat", "iostat -n 0 -c 2 -w 1", "/proc/stat", "df -Pk", "Darwin) sleep 4", "*) sleep 5"} {
		if !strings.Contains(szCmd, szWant) {
			t.Fatalf("command missing %q: %s", szWant, szCmd)
		}
	}
	// Windows: -EncodedCommand 를 풀면 같은 주기·디스크 주기의 PowerShell 스크립트
	szWin := WindowsCommand(5)
	szB64 := strings.TrimPrefix(szWin, "powershell -NoProfile -NonInteractive -EncodedCommand ")
	bufRaw, errDecode := base64.StdEncoding.DecodeString(szB64)
	if errDecode != nil || len(bufRaw)%2 != 0 {
		t.Fatalf("encoded = %v", errDecode)
	}
	slUnits := make([]uint16, len(bufRaw)/2)
	for iIdx := range slUnits {
		slUnits[iIdx] = uint16(bufRaw[2*iIdx]) | uint16(bufRaw[2*iIdx+1])<<8
	}
	szScript := string(utf16.Decode(slUnits))
	for _, szWant := range []string{"Start-Sleep -Seconds 5}}catch{exit 1}", "$i%12 -eq 0", "Win32_PerfRawData_PerfOS_Processor", "TotalVisibleMemorySize", "DriveType=3", "+'% '+"} {
		if !strings.Contains(szScript, szWant) {
			t.Fatalf("script missing %q: %s", szWant, szScript)
		}
	}
}

// cmdRunner 는 명령마다 다른 출력을 주는 가짜 연결이다.
type cmdRunner struct {
	mtxData sync.Mutex
	fnOut   func(szCommand string) (szOut string, bHold bool)
	slCmds  []string
}

func (pRun *cmdRunner) StartStream(szCommand string) (io.Reader, func(), error) {
	pRun.mtxData.Lock()
	pRun.slCmds = append(pRun.slCmds, szCommand)
	pRun.mtxData.Unlock()
	szOut, bHold := pRun.fnOut(szCommand)
	pReader, pWriter := io.Pipe()
	chStop := make(chan struct{})
	var once sync.Once
	go func() {
		_, _ = io.WriteString(pWriter, szOut)
		if bHold {
			<-chStop
		}
		_ = pWriter.Close()
	}()
	return pReader, func() { once.Do(func() { close(chStop); _ = pReader.Close() }) }, nil
}

func (pRun *cmdRunner) commands() []string {
	pRun.mtxData.Lock()
	defer pRun.mtxData.Unlock()
	return append([]string(nil), pRun.slCmds...)
}

func TestManagerFallsBackToWindows(t *testing.T) {
	g_durRetry = 20 * time.Millisecond
	// sh 가 없는 서버: sh 명령은 아무 출력 없이 끝나고, PowerShell 은 표본을 보낸다
	pRun := &cmdRunner{fnOut: func(szCommand string) (string, bool) {
		if strings.HasPrefix(szCommand, "powershell ") {
			return g_cszBlock1 + g_cszBlock2, true
		}
		return "", false
	}}
	pMgr := NewManager(5, func(string) (SessionView, bool) { return SessionView{Runner: pRun}, true }, nil)
	defer pMgr.RemoveAll()
	_, _ = pMgr.Add("w")
	waitFor(t, func() bool { sl, _, _ := pMgr.Samples("w"); return len(sl) == 2 })
	if sl := pMgr.List(false); sl[0].M_szState != G_cszStateRunning {
		t.Fatalf("state = %+v", sl)
	}
	slCmds := pRun.commands()
	if len(slCmds) != 2 || !strings.HasPrefix(slCmds[0], "sh -c ") || !strings.HasPrefix(slCmds[1], "powershell ") {
		t.Fatalf("commands = %q", slCmds)
	}
}

func TestManagerNoCommandWorksIsUnsupported(t *testing.T) {
	g_durRetry = 20 * time.Millisecond
	pRun := &cmdRunner{fnOut: func(string) (string, bool) { return "", false }}
	pMgr := NewManager(5, func(string) (SessionView, bool) { return SessionView{Runner: pRun}, true }, nil)
	defer pMgr.RemoveAll()
	_, _ = pMgr.Add("x")
	waitFor(t, func() bool { sl := pMgr.List(false); return len(sl) == 1 && sl[0].M_szState == G_cszStateUnsupported })
	if iCmds := len(pRun.commands()); iCmds != 2 {
		t.Fatalf("tried %d commands, want sh then powershell", iCmds)
	}
}

func TestManagerKeepsWorkingCommandAfterDrop(t *testing.T) {
	g_durRetry = 20 * time.Millisecond
	// 리눅스 서버에서 채널이 한 번 표본을 보낸 뒤 끊기고, 다음엔 표본 없이 끊겨도 Windows 로 바꾸지 않는다
	var mtxN sync.Mutex
	iN := 0
	pRun := &cmdRunner{fnOut: func(string) (string, bool) {
		mtxN.Lock()
		defer mtxN.Unlock()
		iN++
		if iN == 1 {
			return g_cszBlock1, false
		}
		return "", false
	}}
	pMgr := NewManager(5, func(string) (SessionView, bool) { return SessionView{Runner: pRun}, true }, nil)
	defer pMgr.RemoveAll()
	_, _ = pMgr.Add("l")
	waitFor(t, func() bool { return len(pRun.commands()) >= 4 })
	for _, szCmd := range pRun.commands() {
		if !strings.HasPrefix(szCmd, "sh -c ") {
			t.Fatalf("switched command after it worked: %q", szCmd)
		}
	}
	if sl := pMgr.List(false); sl[0].M_szState == G_cszStateUnsupported {
		t.Fatal("must not give up on a server that worked")
	}
}

// TestCommandBranchesWithFakeTools 는 sh 반복문의 Darwin·FreeBSD 갈래를 가짜 uname·iostat·sysctl·vm_stat·df 로 실제 sh 에서 돌린다.
func TestCommandBranchesWithFakeTools(t *testing.T) {
	if _, errSh := exec.LookPath("sh"); errSh != nil {
		t.Skip("no sh")
	}
	szDir := t.TempDir()
	mapTools := map[string]string{
		"uname":  `echo "$FAKE_OS"`,
		"iostat": `printf '    cpu    load average\n us sy id   1m   5m   15m\n  5  3 92  1.80 1.75 1.70\n  7  3 90  1.80 1.75 1.70\n'`,
		"sysctl": `n=$(cat "$FAKE_DIR/cnt" 2>/dev/null || echo 0); n=$((n+1)); echo $n > "$FAKE_DIR/cnt"
for a in "$@"; do case $a in
kern.cp_time) echo "kern.cp_time: $((100*n)) 0 0 0 $((300*n))";;
hw.physmem) echo "hw.physmem: 8589934592";;
hw.pagesize) echo "hw.pagesize: 4096";;
vm.stats.vm.v_free_count) echo "vm.stats.vm.v_free_count: 524288";;
vm.stats.vm.v_inactive_count) echo "vm.stats.vm.v_inactive_count: 524288";;
hw.memsize) echo "hw.memsize: 17179869184";;
esac; done`,
		"vm_stat": `printf 'Mach Virtual Memory Statistics: (page size of 16384 bytes)\nPages free:      131072.\nPages inactive:      131072.\nPages speculative:      65536.\n'`,
		"df":      `printf 'Filesystem 1024-blocks Used Available Capacity Mounted on\n/dev/disk1 100 70 30 70%% /\n'`,
	}
	for szName, szBody := range mapTools {
		if errWrite := os.WriteFile(filepath.Join(szDir, szName), []byte("#!/bin/sh\n"+szBody+"\n"), 0o755); errWrite != nil {
			t.Fatal(errWrite)
		}
	}
	szSep := ":"
	if runtime.GOOS == "windows" {
		szSep = ";"
	}
	for _, tc := range []struct {
		szOs   string
		f64Cpu float64 // 둘째 표본의 CPU
		f64Mem float64
	}{
		{"Darwin", 10, 68.8},
		{"FreeBSD", 25, 50},
	} {
		_ = os.Remove(filepath.Join(szDir, "cnt"))
		cmd := exec.Command("sh", "-c", Command(1))
		cmd.Env = append(os.Environ(), "PATH="+szDir+szSep+os.Getenv("PATH"), "FAKE_OS="+tc.szOs, "FAKE_DIR="+filepath.ToSlash(szDir))
		pOut, errPipe := cmd.StdoutPipe()
		if errPipe != nil {
			t.Fatal(errPipe)
		}
		if errStart := cmd.Start(); errStart != nil {
			t.Fatal(errStart)
		}
		pParser := newParser()
		var slSamples []Sample
		pScan := bufio.NewScanner(pOut)
		for len(slSamples) < 2 && pScan.Scan() {
			if sample, bDone := pParser.feedLine(pScan.Text(), 1); bDone {
				slSamples = append(slSamples, sample)
			}
		}
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if len(slSamples) != 2 || slSamples[1].M_f64Cpu != tc.f64Cpu || slSamples[1].M_f64Mem != tc.f64Mem {
			t.Fatalf("%s samples = %+v", tc.szOs, slSamples)
		}
		if slSamples[0].M_pDisk == nil || slSamples[0].M_pDisk.M_slMounts[0].M_f64Pct != 70 {
			t.Fatalf("%s disk = %+v", tc.szOs, slSamples[0].M_pDisk)
		}
	}
}

// TestWindowsCommandLocal 는 이 PC(Windows)에서 PowerShell 명령을 실제로 돌려 CPU·메모리·디스크 표본이 오는지 본다.
func TestWindowsCommandLocal(t *testing.T) {
	if runtime.GOOS != "windows" || testing.Short() {
		t.Skip("windows only")
	}
	// SSH 서버가 cmd 로 실행하는 것과 같게 cmd /c 로
	cmd := exec.Command("cmd", "/c", WindowsCommand(1))
	pOut, errPipe := cmd.StdoutPipe()
	if errPipe != nil {
		t.Fatal(errPipe)
	}
	if errStart := cmd.Start(); errStart != nil {
		t.Fatal(errStart)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	chSamples := make(chan []Sample, 1)
	go func() {
		pParser := newParser()
		var slSamples []Sample
		pScan := bufio.NewScanner(pOut)
		for len(slSamples) < 2 && pScan.Scan() {
			if sample, bDone := pParser.feedLine(pScan.Text(), 1); bDone {
				slSamples = append(slSamples, sample)
			}
		}
		chSamples <- slSamples
	}()
	select {
	case slSamples := <-chSamples:
		if len(slSamples) != 2 || slSamples[1].M_f64Cpu < 0 || slSamples[0].M_f64Mem <= 0 || slSamples[0].M_pDisk == nil || len(slSamples[0].M_pDisk.M_slMounts) == 0 {
			t.Fatalf("windows samples = %+v", slSamples)
		}
		t.Logf("cpu %.1f%% mem %.1f%% disk %+v", slSamples[1].M_f64Cpu, slSamples[0].M_f64Mem, slSamples[0].M_pDisk.M_slMounts)
	case <-time.After(60 * time.Second):
		t.Fatal("no samples from PowerShell")
	}
}

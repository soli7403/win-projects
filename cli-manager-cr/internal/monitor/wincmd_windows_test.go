package monitor

// Windows 명령(D187)을 SSH 서버(Win32-OpenSSH)가 하듯 cmd /c 로 이 PC 에서 돌려, 읽은 값을 같은 때의 다른 출처
// (포맷된 성능 카운터·사용 가능 메모리·논리 디스크)와 비교하고, 출력이 끊기면(채널 닫힘) PowerShell 이 스스로 끝나는지 본다.

import (
	"bufio"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

func psOut(t *testing.T, szScript string) string {
	bOut, err := exec.Command("powershell", "-NoProfile", "-Command", szScript).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(bOut))
}

// refCpuMem 은 같은 때의 다른 출처로 잰 CPU(포맷 카운터, 언어 무관 WMI)와 메모리(사용 가능 KB 카운터 = 작업 관리자) 사용률이다.
func refCpuMem(t *testing.T) (szCpu string, f64Mem float64) {
	slRef := strings.Fields(psOut(t, `$f=Get-CimInstance Win32_PerfFormattedData_PerfOS_Processor -Filter "Name='_Total'";$m=Get-CimInstance Win32_PerfFormattedData_PerfOS_Memory;$o=Get-CimInstance Win32_OperatingSystem;"$($f.PercentProcessorTime) "+[math]::Round(100*(1-($m.AvailableKBytes/$o.TotalVisibleMemorySize)),1)`))
	if len(slRef) < 2 {
		t.Fatalf("비교 값을 읽지 못함: %q", slRef)
	}
	f64Mem, _ = strconv.ParseFloat(slRef[1], 64)
	return slRef[0], f64Mem
}

func TestWindowsCommandValuesAndExit(t *testing.T) {
	if testing.Short() {
		t.Skip("short")
	}
	// 표본의 메모리는 바로 앞 비교 측정과 이번 비교 측정 사이에 잰 값이다 — 두 비교 값의 범위 ±3 이면 맞다고 본다.
	// (한쪽만 보면 PC 가 바쁠 때 그 사이에 메모리가 움직여 틀렸다고 나온다, KI-016)
	_, f64PrevMem := refCpuMem(t)
	cmd := exec.Command("cmd", "/c", WindowsCommand(2))
	pOut, _ := cmd.StdoutPipe()
	var bufErr strings.Builder
	cmd.Stderr = &bufErr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pParser := newParser()
	pScan := bufio.NewScanner(pOut)
	var raw []string
	var slSamples []Sample
	for len(slSamples) < 5 && pScan.Scan() {
		raw = append(raw, pScan.Text())
		if s, bDone := pParser.feedLine(pScan.Text(), time.Now().UnixMilli()); bDone {
			slSamples = append(slSamples, s)
			szRefCpu, f64RefMem := refCpuMem(t)
			t.Logf("표본 %d: cpu=%.1f mem=%.1f | 비교 cpu=%s mem=%.1f (앞 %.1f)", len(slSamples), s.M_f64Cpu, s.M_f64Mem, szRefCpu, f64RefMem, f64PrevMem)
			if f64Lo, f64Hi := min(f64PrevMem, f64RefMem), max(f64PrevMem, f64RefMem); s.M_f64Mem < f64Lo-3 || s.M_f64Mem > f64Hi+3 {
				t.Fatalf("memory %.1f vs %.1f~%.1f", s.M_f64Mem, f64Lo, f64Hi)
			}
			f64PrevMem = f64RefMem
			if len(slSamples) > 1 && (s.M_f64Cpu < 0 || s.M_f64Cpu > 100) {
				t.Fatalf("cpu = %.1f", s.M_f64Cpu)
			}
			if s.M_pDisk != nil {
				for _, m := range s.M_pDisk.M_slMounts {
					t.Logf("  disk %s %.0f%% free %d KB / %d KB", m.M_szMount, m.M_f64Pct, m.M_i64FreeKb, m.M_i64SizeKb)
				}
				t.Logf("  비교 Get-PSDrive: %s", psOut(t, `Get-CimInstance Win32_LogicalDisk -Filter 'DriveType=3' | % { "$($_.DeviceID) used "+[math]::Round(100*($_.Size-$_.FreeSpace)/$_.Size,1)+"% free "+[int64]($_.FreeSpace/1024)+" KB" }`))
			}
		}
	}
	t.Logf("첫 출력 줄들:\n%s", strings.Join(raw[:min(len(raw), 6)], "\n"))
	// 출력을 닫으면(채널 끊김) PowerShell 이 스스로 끝나는지
	_ = pOut.Close()
	chDone := make(chan error, 1)
	go func() { chDone <- cmd.Wait() }()
	select {
	case err := <-chDone:
		t.Logf("출력을 닫은 뒤 끝남: %v", err)
	case <-time.After(10 * time.Second):
		_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run() // 이 시험이 띄운 cmd 와 그 아래 PowerShell 만
		t.Fatalf("출력을 닫아도 PowerShell 이 끝나지 않음, stderr=%q", bufErr.String())
	}
	// cmd 가 끝나도 PowerShell 이 남았는지
	time.Sleep(500 * time.Millisecond)
	szLeft := psOut(t, `@(Get-CimInstance Win32_Process -Filter "Name='powershell.exe'" | ? { $_.CommandLine -like '*-EncodedCommand*' -and $_.ParentProcessId -eq `+strconv.Itoa(cmd.Process.Pid)+` }).Count`)
	t.Logf("남은 모니터 PowerShell: %s", szLeft)
	if n, _ := strconv.Atoi(szLeft); n != 0 {
		t.Fatal("PowerShell left running")
	}
}

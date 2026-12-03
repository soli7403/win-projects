// Package monitor 는 SSH 서버의 CPU·메모리 사용률을 주기적으로 읽어 1시간 보관한다 (spec/behavior/monitor.md, D183).
//
// 읽는 방법: 터미널과 별개의 exec 채널 하나를 열어 두고, 서버의 sh 반복문이 주기마다 /proc/stat 첫 줄과
// /proc/meminfo 의 필요한 줄을 내보낸다(셸 내장 read 만 써서 주기마다 새로 뜨는 프로세스는 sleep 하나뿐).
// 메인 창에는 아무것도 입력하지 않는다.
package monitor

import (
	"encoding/base64"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

// G_ciIntervalMin·G_ciIntervalMax·G_ciIntervalDefault 는 읽는 주기(초)의 범위와 기본값이다 (설정 monitorIntervalSec).
const (
	G_ciIntervalMin     = 1
	G_ciIntervalMax     = 60
	G_ciIntervalDefault = 5
)

// ClampInterval 은 주기를 1~60초로 맞춘다. 0 이하면 기본값.
func ClampInterval(iSec int) int {
	if iSec <= 0 {
		return G_ciIntervalDefault
	}
	if iSec < G_ciIntervalMin {
		return G_ciIntervalMin
	}
	if iSec > G_ciIntervalMax {
		return G_ciIntervalMax
	}
	return iSec
}

// G_ciDiskEverySec 는 디스크 용량(df)을 읽는 간격(초)이다. 용량은 천천히 변하므로 1분에 한 번(첫 표본에는 바로).
const G_ciDiskEverySec = 60

// diskEvery 는 몇 번째 표본마다 디스크 용량을 읽을지다(약 60초마다).
func diskEvery(iSec int) int {
	return (G_ciDiskEverySec + iSec - 1) / iSec
}

// Command 는 유닉스 계열 서버에서 실행할 명령이다. 로그인 셸이 csh·fish 여도 되게 `sh -c '…'` 로 감싼다.
// 처음에 `uname -s` 로 OS 를 보고 그 OS 의 방법으로 읽는다(D187):
//   - Darwin(macOS): "I <iostat 마지막 줄: us sy id …>"(1초 동안 잰 CPU %), "S hw.memsize: …", "V <vm_stat 한 줄>"
//   - FreeBSD: "S kern.cp_time: user nice sys intr idle", "S hw.physmem: …", "S hw.pagesize: …", "S vm.stats.vm.v_free_count: …" 등
//   - 그 밖(Linux, WSL, Cygwin·Git Bash 처럼 /proc 가 있는 것): "C cpu  user nice system idle iowait irq softirq steal …", "M MemTotal: 16316604"
//
// 공통: "D <df -Pk 한 줄>"(약 60초마다, D186), "E"(표본 끝). macOS 는 iostat 가 1초를 쓰므로 그만큼 덜 잔다.
func Command(iIntervalSec int) string {
	iSec := ClampInterval(iIntervalSec)
	return fmt.Sprintf(`sh -c 'o=$(uname -s 2>/dev/null); i=0; while :; do case $o in `+
		`Darwin) echo "I $(iostat -n 0 -c 2 -w 1 2>/dev/null | tail -n 1)"; `+
		`sysctl hw.memsize 2>/dev/null | while read -r l; do echo "S $l"; done; `+
		`vm_stat 2>/dev/null | while read -r l; do echo "V $l"; done;; `+
		`FreeBSD) sysctl kern.cp_time hw.physmem hw.pagesize vm.stats.vm.v_free_count vm.stats.vm.v_inactive_count 2>/dev/null | while read -r l; do echo "S $l"; done;; `+
		`*) read -r l < /proc/stat && echo "C $l"; `+
		`while read -r k v u; do case $k in MemTotal:|MemAvailable:|MemFree:|Buffers:|Cached:) echo "M $k $v";; esac; done < /proc/meminfo;; `+
		`esac; `+
		`if [ $((i %% %d)) -eq 0 ]; then df -Pk 2>/dev/null | while read -r d; do echo "D $d"; done; fi; i=$((i+1)); `+
		`echo E; case $o in Darwin) sleep %d;; *) sleep %d;; esac; done'`, diskEvery(iSec), iSec-1, iSec)
}

// g_cszWindowsScript 는 Windows 서버(OpenSSH, 기본 셸 cmd·PowerShell)에서 도는 PowerShell 반복문이다(D187).
// 줄 모양은 리눅스와 같게 맞춘다: CPU 는 성능 카운터 원시값(_Total 의 쉼 시간·시각, 100ns)을 "C cpu 바쁨 0 0 쉼 …" 으로,
// 메모리는 Win32_OperatingSystem 의 KB 값을 MemTotal·MemAvailable 로, 디스크는 로컬 디스크(DriveType 3)를 df -Pk 모양으로.
// 성능 카운터 이름은 Windows 언어에 따라 바뀌므로(Get-Counter) 쓰지 않고 WMI 클래스를 쓴다. %[1]d = 디스크 주기, %[2]d = 초.
// 채널이 닫혀 출력에 쓰지 못하면(파이프 끊김) 반복문 전체를 감싼 try 가 받아 끝낸다 — 서버에 PowerShell 이 남지 않게.
// [Console]::Out 과 FileStream 은 파이프 끊김(ERROR_NO_DATA)을 조용히 버리므로(.NET Framework) 표준 출력 핸들을
// 파이프 스트림(AnonymousPipeClientStream — 끊기면 IOException)으로 열어 쓴다.
// 파이프가 아니거나 핸들을 못 얻으면 [Console]::Out 으로 쓴다(값은 나오지만 끊긴 뒤 스스로 끝나지는 않는다).
const g_cszWindowsScript = `$ErrorActionPreference='SilentlyContinue';` +
	`try{$st=[Console]::OpenStandardOutput();$h=$st.GetType().GetField('_handle','NonPublic,Instance').GetValue($st);` +
	`$ps=New-Object IO.Pipes.AnonymousPipeClientStream([IO.Pipes.PipeDirection]::Out,(New-Object Microsoft.Win32.SafeHandles.SafePipeHandle($h.DangerousGetHandle(),$false)));` +
	`$w=New-Object IO.StreamWriter($ps,(New-Object Text.ASCIIEncoding))}catch{$w=$null};` +
	`if(-not $w){$w=[Console]::Out};$i=0;try{while($true){` +
	`$p=Get-CimInstance Win32_PerfRawData_PerfOS_Processor -Filter "Name='_Total'";` +
	`if($p){$w.WriteLine('C cpu '+([uint64]$p.Timestamp_Sys100NS-[uint64]$p.PercentProcessorTime)+' 0 0 '+$p.PercentProcessorTime+' 0 0 0 0')};` +
	`$o=Get-CimInstance Win32_OperatingSystem;` +
	`if($o){$w.WriteLine('M MemTotal: '+$o.TotalVisibleMemorySize);$w.WriteLine('M MemAvailable: '+$o.FreePhysicalMemory)};` +
	`if($i%%%[1]d -eq 0){Get-CimInstance Win32_LogicalDisk -Filter 'DriveType=3'|ForEach-Object{` +
	`$s=[int64]($_.Size/1024);$f=[int64]($_.FreeSpace/1024);` +
	`if($s -gt 0){$u=$s-$f;$w.WriteLine('D '+$_.DeviceID+' '+$s+' '+$u+' '+$f+' '+[math]::Ceiling($u*100/$s)+'%% '+$_.DeviceID)}}};` +
	`$i++;$w.WriteLine('E');$w.Flush();Start-Sleep -Seconds %[2]d}}catch{exit 1}`

// WindowsCommand 는 Windows 서버에서 실행할 명령이다. 기본 셸이 cmd 든 PowerShell 이든 따옴표가 깨지지 않게
// 스크립트를 -EncodedCommand(UTF-16LE base64)로 넘긴다. sh 명령이 아무 출력 없이 끝나면 이것으로 다시 시도한다(Manager).
func WindowsCommand(iIntervalSec int) string {
	iSec := ClampInterval(iIntervalSec)
	szScript := fmt.Sprintf(g_cszWindowsScript, diskEvery(iSec), iSec)
	slUnits := utf16.Encode([]rune(szScript))
	bufScript := make([]byte, 0, 2*len(slUnits))
	for _, u16 := range slUnits {
		bufScript = append(bufScript, byte(u16), byte(u16>>8))
	}
	return "powershell -NoProfile -NonInteractive -EncodedCommand " + base64.StdEncoding.EncodeToString(bufScript)
}

// MountUse 는 마운트 지점 하나의 용량 사용률이다(df -P 의 Use%).
type MountUse struct {
	M_szMount   string  `json:"mount"`
	M_f64Pct    float64 `json:"pct"`
	M_i64SizeKb int64   `json:"sizeKb"`
	M_i64FreeKb int64   `json:"freeKb"`
}

// DiskUse 는 그 표본 때 읽은 디스크 용량이다. 사용률이 높은 순.
type DiskUse struct {
	M_slMounts []MountUse `json:"mounts"`
}

// g_mapVirtualFs 는 디스크가 아닌(가상·메모리) 파일시스템 이름이다 — df 의 첫 열.
var g_mapVirtualFs = map[string]bool{
	"tmpfs": true, "devtmpfs": true, "udev": true, "overlay": true, "shm": true, "none": true,
	"rootfs": true, "efivarfs": true, "squashfs": true, "devfs": true, "map": true,
}

// isRealMount 는 디스크 용량으로 볼 마운트인지다: 가상 파일시스템, loop(snap 등), /proc·/sys·/run·/dev·/snap 아래, 크기 0 은 뺀다.
func isRealMount(szFs string, szMount string, i64SizeKb int64) bool {
	if i64SizeKb <= 0 || g_mapVirtualFs[szFs] || strings.HasPrefix(szFs, "/dev/loop") {
		return false
	}
	for _, szPrefix := range []string{"/proc", "/sys", "/run", "/dev", "/snap"} {
		if szMount == szPrefix || strings.HasPrefix(szMount, szPrefix+"/") {
			return false
		}
	}
	// macOS: /System/Volumes 아래의 시스템용 APFS 볼륨(Preboot·VM·Update·xarts 등)은 빼고 사용자 데이터 볼륨(Data)만 (D187)
	if strings.HasPrefix(szMount, "/System/Volumes/") && szMount != "/System/Volumes/Data" {
		return false
	}
	return true
}

// parseDfLine 은 df -P 한 줄("Filesystem 1024-blocks Used Available Capacity Mounted on")이다. 머리줄·모양이 다르면 false.
// 마운트 지점에 공백이 있으면 여섯째 칸부터 이어 붙인다.
func parseDfLine(szLine string) (szFs string, use MountUse, bOk bool) {
	slFields := strings.Fields(szLine)
	if len(slFields) < 6 || !strings.HasSuffix(slFields[4], "%") {
		return "", MountUse{}, false
	}
	i64Size, errSize := strconv.ParseInt(slFields[1], 10, 64)
	i64Free, errFree := strconv.ParseInt(slFields[3], 10, 64)
	f64Pct, errPct := strconv.ParseFloat(strings.TrimSuffix(slFields[4], "%"), 64)
	if errSize != nil || errFree != nil || errPct != nil {
		return "", MountUse{}, false
	}
	return slFields[0], MountUse{M_szMount: strings.Join(slFields[5:], " "), M_f64Pct: f64Pct, M_i64SizeKb: i64Size, M_i64FreeKb: i64Free}, true
}

// summarizeDisk 는 df 줄들에서 실제 디스크만 남기고(같은 장치를 여러 곳에 마운트했으면 가장 짧은 마운트 하나) 사용률 높은 순으로 정렬한다.
func summarizeDisk(slLines []string) *DiskUse {
	mapByFs := map[string]MountUse{}
	slOrder := []string{}
	for _, szLine := range slLines {
		szFs, use, bOk := parseDfLine(szLine)
		if !bOk || !isRealMount(szFs, use.M_szMount, use.M_i64SizeKb) {
			continue
		}
		if prev, bHave := mapByFs[szFs]; bHave {
			if len(use.M_szMount) < len(prev.M_szMount) {
				mapByFs[szFs] = use
			}
			continue
		}
		mapByFs[szFs] = use
		slOrder = append(slOrder, szFs)
	}
	pDisk := &DiskUse{M_slMounts: []MountUse{}}
	for _, szFs := range slOrder {
		pDisk.M_slMounts = append(pDisk.M_slMounts, mapByFs[szFs])
	}
	sort.SliceStable(pDisk.M_slMounts, func(i, j int) bool { return pDisk.M_slMounts[i].M_f64Pct > pDisk.M_slMounts[j].M_f64Pct })
	return pDisk
}

// cpuTimes 는 /proc/stat 첫 줄의 누적 시간(전체·쉼)이다.
type cpuTimes struct {
	u64Total uint64
	u64Idle  uint64
}

// parseCpuLine 은 "cpu  user nice system idle iowait irq softirq steal …" 를 읽는다.
// 전체 = user+nice+system+idle+iowait+irq+softirq+steal (guest 는 user 에 이미 들어 있어 뺀다), 쉼 = idle+iowait.
func parseCpuLine(szLine string) (cpuTimes, bool) {
	slFields := strings.Fields(szLine)
	if len(slFields) < 5 || slFields[0] != "cpu" {
		return cpuTimes{}, false
	}
	var arrVal [8]uint64
	for iIdx := 0; iIdx < 8 && iIdx+1 < len(slFields); iIdx++ {
		u64, errParse := strconv.ParseUint(slFields[iIdx+1], 10, 64)
		if errParse != nil {
			return cpuTimes{}, false
		}
		arrVal[iIdx] = u64
	}
	var times cpuTimes
	for _, u64 := range arrVal {
		times.u64Total += u64
	}
	times.u64Idle = arrVal[3] + arrVal[4]
	return times, true
}

// cpuPercent 는 두 표본 사이의 CPU 사용률(0~100)이다. 차이가 없으면 false.
func cpuPercent(prev cpuTimes, cur cpuTimes) (float64, bool) {
	if cur.u64Total <= prev.u64Total || cur.u64Idle < prev.u64Idle {
		return 0, false
	}
	f64Total := float64(cur.u64Total - prev.u64Total)
	f64Idle := float64(cur.u64Idle - prev.u64Idle)
	return clampPercent((f64Total - f64Idle) / f64Total * 100), true
}

// memPercent 는 메모리 사용률(0~100)이다: (MemTotal − MemAvailable) / MemTotal.
// MemAvailable 이 없는 옛 커널(3.14 전)은 MemFree + Buffers + Cached 를 쓸 수 있는 양으로 본다.
func memPercent(mapKb map[string]uint64) (float64, bool) {
	u64Total := mapKb["MemTotal:"]
	if u64Total == 0 {
		return 0, false
	}
	u64Avail, bHave := mapKb["MemAvailable:"]
	if !bHave {
		u64Avail = mapKb["MemFree:"] + mapKb["Buffers:"] + mapKb["Cached:"]
	}
	if u64Avail > u64Total {
		u64Avail = u64Total
	}
	return clampPercent(float64(u64Total-u64Avail) / float64(u64Total) * 100), true
}

// parseCpTime 은 FreeBSD kern.cp_time("user nice sys intr idle", 누적 틱)이다. 쉼 = idle.
func parseCpTime(szValue string) (cpuTimes, bool) {
	slFields := strings.Fields(szValue)
	if len(slFields) < 5 {
		return cpuTimes{}, false
	}
	var times cpuTimes
	for iIdx, szField := range slFields[:5] {
		u64, errParse := strconv.ParseUint(szField, 10, 64)
		if errParse != nil {
			return cpuTimes{}, false
		}
		times.u64Total += u64
		if iIdx == 4 {
			times.u64Idle = u64
		}
	}
	return times, true
}

// parseIostatCpu 는 macOS `iostat -n 0` 의 마지막 줄("us sy id 1m 5m 15m")에서 CPU 사용률(100 − id)을 읽는다.
func parseIostatCpu(szLine string) (float64, bool) {
	slFields := strings.Fields(szLine)
	if len(slFields) < 3 {
		return 0, false
	}
	f64Idle, errParse := strconv.ParseFloat(slFields[2], 64)
	if errParse != nil {
		return 0, false
	}
	return clampPercent(100 - f64Idle), true
}

// bytesPercent 는 전체·쓸 수 있는 양(같은 단위)으로 사용률을 낸다.
func bytesPercent(u64Total uint64, u64Avail uint64) (float64, bool) {
	if u64Total == 0 {
		return 0, false
	}
	if u64Avail > u64Total {
		u64Avail = u64Total
	}
	return clampPercent(float64(u64Total-u64Avail) / float64(u64Total) * 100), true
}

// sysctlUint 은 "S 이름: 값" 으로 받은 sysctl 값 하나다.
func (pParser *parser) sysctlUint(szName string) uint64 {
	u64, _ := strconv.ParseUint(strings.TrimSpace(pParser.mapSys[szName]), 10, 64)
	return u64
}

// otherMemPercent 는 /proc/meminfo 가 없는 OS 의 메모리 사용률이다(D187).
//   - FreeBSD: 전체 hw.physmem(바이트), 쓸 수 있는 양 = (free + inactive) 페이지 × hw.pagesize
//   - macOS: 전체 hw.memsize(바이트), 쓸 수 있는 양 = (free + inactive + speculative) 페이지 × vm_stat 의 페이지 크기
func (pParser *parser) otherMemPercent() (float64, bool) {
	if u64Total := pParser.sysctlUint("hw.physmem"); u64Total > 0 {
		u64Page := pParser.sysctlUint("hw.pagesize")
		if u64Page == 0 {
			u64Page = 4096
		}
		return bytesPercent(u64Total, (pParser.sysctlUint("vm.stats.vm.v_free_count")+pParser.sysctlUint("vm.stats.vm.v_inactive_count"))*u64Page)
	}
	if u64Total := pParser.sysctlUint("hw.memsize"); u64Total > 0 && len(pParser.mapVm) > 0 {
		u64Page := pParser.u64VmPage
		if u64Page == 0 {
			u64Page = 4096
		}
		return bytesPercent(u64Total, (pParser.mapVm["Pages free"]+pParser.mapVm["Pages inactive"]+pParser.mapVm["Pages speculative"])*u64Page)
	}
	return 0, false
}

// feedVmStat 은 macOS vm_stat 한 줄이다: 머리줄 "Mach Virtual Memory Statistics: (page size of 16384 bytes)", "Pages free:   12345."
func (pParser *parser) feedVmStat(szLine string) {
	if iAt := strings.Index(szLine, "page size of "); iAt >= 0 {
		slFields := strings.Fields(szLine[iAt+len("page size of "):])
		if len(slFields) > 0 {
			pParser.u64VmPage, _ = strconv.ParseUint(slFields[0], 10, 64)
		}
		return
	}
	iColon := strings.LastIndex(szLine, ":")
	if iColon < 0 {
		return
	}
	if u64, errParse := strconv.ParseUint(strings.TrimSuffix(strings.TrimSpace(szLine[iColon+1:]), "."), 10, 64); errParse == nil {
		pParser.mapVm[strings.TrimSpace(szLine[:iColon])] = u64
	}
}

func clampPercent(f64 float64) float64 {
	if f64 < 0 {
		return 0
	}
	if f64 > 100 {
		return 100
	}
	return float64(int(f64*10+0.5)) / 10 // 소수 첫째 자리
}

// Sample 은 표본 하나다. CPU 는 첫 표본에 없다(사용률은 두 표본의 차이). 값이 없으면 -1.
type Sample struct {
	M_i64At  int64   `json:"t"`   // 받은 시각(Unix 밀리초)
	M_f64Cpu float64 `json:"cpu"` // CPU 사용률 0~100, 없으면 -1
	M_f64Mem float64 `json:"mem"` // 메모리 사용률 0~100, 없으면 -1
	// M_pDisk 는 디스크 용량이다 — df 를 읽은 표본(약 60초마다)에만 실린다.
	M_pDisk *DiskUse `json:"disk,omitempty"`
}

// parser 는 반복문 출력 줄을 받아 "E" 마다 표본을 만든다.
type parser struct {
	prevCpu  cpuTimes
	bHaveCpu bool
	curCpu   cpuTimes
	bCurCpu  bool
	mapKb    map[string]uint64
	// 리눅스가 아닌 OS(D187): sysctl 값("S"), macOS vm_stat("V")과 페이지 크기, iostat 로 바로 잰 CPU("I")
	mapSys    map[string]string
	mapVm     map[string]uint64
	u64VmPage uint64
	f64Direct float64
	bDirect   bool
	slDf      []string // 이번 표본의 df 줄들("D " 뒤)
	bDf       bool     // 이번 표본에 df 를 읽었는지(머리줄만 와도)
	iBlocks   int      // 받은 "E" 수
	iGood     int      // 값이 하나라도 있었던 표본 수
}

func newParser() *parser {
	pParser := &parser{}
	pParser.resetBlock()
	return pParser
}

// resetBlock 은 표본 하나의 값을 비운다(이전 CPU 누적값은 남긴다).
func (pParser *parser) resetBlock() {
	pParser.bCurCpu = false
	pParser.mapKb = map[string]uint64{}
	pParser.mapSys = map[string]string{}
	pParser.mapVm = map[string]uint64{}
	pParser.bDirect = false
	pParser.slDf, pParser.bDf = nil, false
}

// feedLine 은 한 줄을 넣는다. 표본이 끝났으면(E) 표본과 true. i64Now 는 그때의 시각(밀리초).
func (pParser *parser) feedLine(szLine string, i64Now int64) (Sample, bool) {
	szLine = strings.TrimRight(szLine, "\r\n")
	switch {
	case strings.HasPrefix(szLine, "C "):
		pParser.curCpu, pParser.bCurCpu = parseCpuLine(szLine[2:])
	case strings.HasPrefix(szLine, "M "):
		slFields := strings.Fields(szLine[2:])
		if len(slFields) >= 2 {
			if u64, errParse := strconv.ParseUint(slFields[1], 10, 64); errParse == nil {
				pParser.mapKb[slFields[0]] = u64
			}
		}
	case strings.HasPrefix(szLine, "S "):
		if szName, szValue, bCut := strings.Cut(szLine[2:], ":"); bCut {
			pParser.mapSys[strings.TrimSpace(szName)] = strings.TrimSpace(szValue)
		}
	case strings.HasPrefix(szLine, "V "):
		pParser.feedVmStat(szLine[2:])
	case strings.HasPrefix(szLine, "I "):
		pParser.f64Direct, pParser.bDirect = parseIostatCpu(szLine[2:])
	case strings.HasPrefix(szLine, "D "):
		pParser.bDf = true
		pParser.slDf = append(pParser.slDf, szLine[2:])
	case szLine == "E":
		sample := Sample{M_i64At: i64Now, M_f64Cpu: -1, M_f64Mem: -1}
		// CPU: 누적값(리눅스 /proc/stat·Windows 카운터 "C", FreeBSD kern.cp_time)이면 두 표본의 차이, macOS 는 iostat 가 잰 값 그대로
		curCpu, bCur := pParser.curCpu, pParser.bCurCpu
		if !bCur {
			if szCpTime, bHave := pParser.mapSys["kern.cp_time"]; bHave {
				curCpu, bCur = parseCpTime(szCpTime)
			}
		}
		if bCur {
			if pParser.bHaveCpu {
				if f64, bOk := cpuPercent(pParser.prevCpu, curCpu); bOk {
					sample.M_f64Cpu = f64
				}
			}
			pParser.prevCpu, pParser.bHaveCpu = curCpu, true
		} else if pParser.bDirect {
			sample.M_f64Cpu = pParser.f64Direct
		}
		if f64, bOk := memPercent(pParser.mapKb); bOk {
			sample.M_f64Mem = f64
		} else if f64, bOk := pParser.otherMemPercent(); bOk {
			sample.M_f64Mem = f64
		}
		pParser.iBlocks++
		if bCur || sample.M_f64Cpu >= 0 || sample.M_f64Mem >= 0 {
			pParser.iGood++
		}
		if pParser.bDf {
			sample.M_pDisk = summarizeDisk(pParser.slDf)
		}
		pParser.resetBlock()
		return sample, true
	}
	return Sample{}, false
}

// unsupported 는 표본이 왔는데 값이 하나도 없었는지다(읽는 방법이 없는 OS — AIX·Solaris·장비 셸 등).
func (pParser *parser) unsupported() bool {
	return pParser.iBlocks > 0 && pParser.iGood == 0
}

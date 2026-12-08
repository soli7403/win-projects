//go:build windows

package transport

import (
	"debug/pe"
	"encoding/binary"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 로컬 터미널 셸의 현재 폴더 읽기 (behavior/file-panel.md §2.6, D217).
//
// Windows 는 다른 프로세스의 현재 폴더를 알려 주는 공개 함수가 없어, 프로세스 환경 블록(PEB)의
// 시작 정보(RTL_USER_PROCESS_PARAMETERS.CurrentDirectory)를 읽는다. 같은 사용자의 프로세스면 읽을 수 있다.
//
// 셸마다 뜻이 다르다:
//   - cmd.exe·bash 등: `cd` 하면 프로세스의 현재 폴더가 바뀐다 → 셸 자신의 폴더.
//   - PowerShell(powershell.exe·pwsh.exe): `cd`(Set-Location)해도 프로세스의 현재 폴더는 **바뀌지 않는다**(시작 폴더 그대로).
//     대신 PowerShell 이 띄운 프로그램은 그때의 위치를 현재 폴더로 받는다 → 지금 돌고 있는 콘솔 프로그램의 폴더.
//     돌고 있는 프로그램이 없으면(프롬프트에서 기다리는 중) 여기서는 알 수 없다 — 화면의 프롬프트에서 읽는다(화면 쪽).
//   - wsl.exe: 리눅스 안의 폴더라 알 수 없다.
//   - 셸 안에서 다른 셸을 띄웠으면(cmd 안의 powershell 등) 안쪽 셸로 따라 들어간다.

// g_ciCwdMaxDepth 는 안쪽 셸로 따라 들어가는 최대 단계다.
const g_ciCwdMaxDepth = 4

// g_ciCwdMaxBytes 는 읽는 경로의 최대 길이(바이트, UTF-16)다. 넘으면 잘못 읽은 것으로 본다.
const g_ciCwdMaxBytes = 2 * 32768

// g_ciSubsystemConsole 은 PE 머리의 "콘솔 프로그램" 값이다 (IMAGE_SUBSYSTEM_WINDOWS_CUI).
const g_ciSubsystemConsole = 3

// winProc 은 프로세스 목록의 한 항목이다.
type winProc struct {
	dwPid    uint32
	dwParent uint32
	szExe    string // 실행 파일 이름(소문자, 폴더 없음)
}

// ShellCwd 는 이 로컬 터미널의 셸이 지금 있는 폴더를 돌려준다. 알 수 없으면 false.
func (pLocal *LocalConn) ShellCwd() (string, bool) {
	pLocal.mtxProcess.Lock()
	if pLocal.bProcClosed {
		pLocal.mtxProcess.Unlock()
		return "", false
	}
	dwPid, errPid := windows.GetProcessId(pLocal.hProcess)
	pLocal.mtxProcess.Unlock()
	if errPid != nil || dwPid == 0 {
		return "", false
	}
	return shellCwdOfPid(dwPid)
}

// shellCwdOfPid 는 셸 프로세스 dwPid 에서 시작해 현재 폴더를 고른다.
func shellCwdOfPid(dwPid uint32) (string, bool) {
	slProcs := listWinProcs()
	szExe := ""
	for _, proc := range slProcs {
		if proc.dwPid == dwPid {
			szExe = proc.szExe
			break
		}
	}
	return resolveShellCwd(winProc{dwPid: dwPid, szExe: szExe}, slProcs, 0)
}

// resolveShellCwd 는 셸 하나에서 현재 폴더를 고른다 (위 설명의 규칙).
func resolveShellCwd(shell winProc, slProcs []winProc, iDepth int) (string, bool) {
	child, bChild := newestConsoleChild(shell.dwPid, slProcs)
	if bChild && isShellExe(child.szExe) && iDepth < g_ciCwdMaxDepth {
		return resolveShellCwd(child, slProcs, iDepth+1)
	}
	switch {
	case isWslExe(shell.szExe):
		return "", false
	case isPowerShellExe(shell.szExe):
		if !bChild {
			return "", false
		}
		return processCwd(child.dwPid)
	}
	return processCwd(shell.dwPid)
}

func isPowerShellExe(szExe string) bool {
	return szExe == "powershell.exe" || szExe == "pwsh.exe"
}

func isWslExe(szExe string) bool {
	return szExe == "wsl.exe" || szExe == "wslhost.exe"
}

// isShellExe 는 안으로 따라 들어갈 셸인지 본다.
func isShellExe(szExe string) bool {
	switch szExe {
	case "cmd.exe", "powershell.exe", "pwsh.exe", "bash.exe", "sh.exe", "zsh.exe", "fish.exe", "nu.exe", "wsl.exe":
		return true
	}
	return false
}

// listWinProcs 는 지금 떠 있는 프로세스 목록이다 (실패하면 빈 목록).
func listWinProcs() []winProc {
	hSnap, errSnap := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if errSnap != nil {
		return nil
	}
	defer windows.CloseHandle(hSnap)
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	var slOut []winProc
	for errNext := windows.Process32First(hSnap, &entry); errNext == nil; errNext = windows.Process32Next(hSnap, &entry) {
		slOut = append(slOut, winProc{
			dwPid:    entry.ProcessID,
			dwParent: entry.ParentProcessID,
			szExe:    strings.ToLower(windows.UTF16ToString(entry.ExeFile[:])),
		})
	}
	return slOut
}

// newestConsoleChild 는 dwParent 가 띄운 프로세스 가운데 가장 나중에 뜬 콘솔 프로그램이다.
// 창 프로그램(메모장 등 — 셸이 기다리지 않는다)과 콘솔 호스트는 뺀다.
// 부모보다 먼저 뜬 프로세스는 번호가 다시 쓰인 것이므로 뺀다.
func newestConsoleChild(dwParent uint32, slProcs []winProc) (winProc, bool) {
	i64ParentAt, bParent := procCreatedAt(dwParent)
	if !bParent {
		return winProc{}, false
	}
	var best winProc
	var i64BestAt int64
	bFound := false
	for _, proc := range slProcs {
		if proc.dwParent != dwParent || proc.dwPid == dwParent || proc.szExe == "conhost.exe" || proc.szExe == "openconsole.exe" {
			continue
		}
		i64At, bOk := procCreatedAt(proc.dwPid)
		if !bOk || i64At < i64ParentAt || !isConsoleProcess(proc.dwPid) {
			continue
		}
		if !bFound || i64At > i64BestAt {
			best, i64BestAt, bFound = proc, i64At, true
		}
	}
	return best, bFound
}

// procCreatedAt 은 프로세스가 뜬 시각(나노초)이다. 열 수 없거나 이미 끝났으면 false.
func procCreatedAt(dwPid uint32) (int64, bool) {
	hProc, errOpen := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, dwPid)
	if errOpen != nil {
		return 0, false
	}
	defer windows.CloseHandle(hProc)
	var ftCreate, ftExit, ftKernel, ftUser windows.Filetime
	if errTimes := windows.GetProcessTimes(hProc, &ftCreate, &ftExit, &ftKernel, &ftUser); errTimes != nil {
		return 0, false
	}
	var dwCode uint32
	if errCode := windows.GetExitCodeProcess(hProc, &dwCode); errCode != nil || dwCode != 259 { // 259 = STILL_ACTIVE
		return 0, false
	}
	return ftCreate.Nanoseconds(), true
}

// isConsoleProcess 는 프로세스의 실행 파일이 콘솔 프로그램인지(PE 머리의 subsystem) 본다. 알 수 없으면 false.
func isConsoleProcess(dwPid uint32) bool {
	hProc, errOpen := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, dwPid)
	if errOpen != nil {
		return false
	}
	defer windows.CloseHandle(hProc)
	arrPath := make([]uint16, 32768)
	dwLen := uint32(len(arrPath))
	if errName := windows.QueryFullProcessImageName(hProc, 0, &arrPath[0], &dwLen); errName != nil {
		return false
	}
	pFile, errPe := pe.Open(windows.UTF16ToString(arrPath[:dwLen]))
	if errPe != nil {
		return false
	}
	defer pFile.Close()
	switch header := pFile.OptionalHeader.(type) {
	case *pe.OptionalHeader64:
		return header.Subsystem == g_ciSubsystemConsole
	case *pe.OptionalHeader32:
		return header.Subsystem == g_ciSubsystemConsole
	}
	return false
}

// processCwd 는 다른 프로세스의 현재 폴더를 그 프로세스의 PEB 에서 읽는다. 읽을 수 없으면 false.
// 끝의 `\` 는 뗀다(드라이브 뿌리 `C:\` 는 그대로).
func processCwd(dwPid uint32) (string, bool) {
	hProc, errOpen := windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION|windows.PROCESS_VM_READ, false, dwPid)
	if errOpen != nil {
		return "", false
	}
	defer windows.CloseHandle(hProc)
	// PROCESS_BASIC_INFORMATION 은 포인터 크기 값 6개다(둘째가 PEB 주소). 다른 프로세스의 주소를 Go 포인터 필드에
	// 담지 않으려고 구조체 대신 정수 배열로 받는다.
	var arrInfo [6]uintptr
	var dwRet uint32
	if errQuery := windows.NtQueryInformationProcess(hProc, windows.ProcessBasicInformation,
		unsafe.Pointer(&arrInfo[0]), uint32(unsafe.Sizeof(arrInfo)), &dwRet); errQuery != nil || arrInfo[1] == 0 {
		return "", false
	}
	uPeb := arrInfo[1]
	uParams, bParams := readRemotePtr(hProc, uPeb+unsafe.Offsetof(windows.PEB{}.ProcessParameters))
	if !bParams || uParams == 0 {
		return "", false
	}
	// CurrentDirectory.DosPath 는 {Length uint16, MaximumLength uint16, Buffer *uint16} 다.
	uDosPath := uParams + unsafe.Offsetof(windows.RTL_USER_PROCESS_PARAMETERS{}.CurrentDirectory)
	bLen, bLenOk := readRemote(hProc, uDosPath, 2)
	uBuf, bBufOk := readRemotePtr(hProc, uDosPath+unsafe.Offsetof(windows.NTUnicodeString{}.Buffer))
	if !bLenOk || !bBufOk || uBuf == 0 {
		return "", false
	}
	iBytes := int(binary.LittleEndian.Uint16(bLen))
	if iBytes < 2 || iBytes > g_ciCwdMaxBytes || iBytes%2 != 0 {
		return "", false
	}
	bPath, bPathOk := readRemote(hProc, uBuf, uintptr(iBytes))
	if !bPathOk {
		return "", false
	}
	arrPath := make([]uint16, iBytes/2)
	for iIdx := range arrPath {
		arrPath[iIdx] = binary.LittleEndian.Uint16(bPath[iIdx*2:])
	}
	szPath := windows.UTF16ToString(arrPath)
	if !filepath.IsAbs(szPath) {
		return "", false
	}
	if len(szPath) > 3 {
		szPath = strings.TrimRight(szPath, `\`)
	}
	return szPath, true
}

// readRemote 는 다른 프로세스의 메모리 iSize 바이트를 읽는다.
func readRemote(hProc windows.Handle, uAddr uintptr, iSize uintptr) ([]byte, bool) {
	bBuf := make([]byte, iSize)
	var iRead uintptr
	if errRead := windows.ReadProcessMemory(hProc, uAddr, &bBuf[0], iSize, &iRead); errRead != nil || iRead != iSize {
		return nil, false
	}
	return bBuf, true
}

// readRemotePtr 는 다른 프로세스의 메모리에서 포인터 크기 정수 하나를 읽는다.
func readRemotePtr(hProc windows.Handle, uAddr uintptr) (uintptr, bool) {
	bBuf, bOk := readRemote(hProc, uAddr, unsafe.Sizeof(uintptr(0)))
	if !bOk {
		return 0, false
	}
	if len(bBuf) == 8 {
		return uintptr(binary.LittleEndian.Uint64(bBuf)), true
	}
	return uintptr(binary.LittleEndian.Uint32(bBuf)), true
}

//go:build windows

package transport

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// realDir 는 시험용 임시 폴더의 실제 경로다(짧은 이름 `NABLE~1` 등을 푼다 — 셸이 보는 경로와 견주려고).
func realDir(t *testing.T) string {
	t.Helper()
	szDir, errEval := filepath.EvalSymlinks(t.TempDir())
	if errEval != nil {
		t.Fatal(errEval)
	}
	return szDir
}

func sameDir(szA string, szB string) bool {
	return strings.EqualFold(filepath.Clean(szA), filepath.Clean(szB))
}

// openShell 은 ConPTY 위에 셸을 띄우고 출력을 읽어 버린다(읽지 않으면 셸이 멈춘다).
func openShell(t *testing.T, szShell string, slArgs []string, szCwd string) *LocalConn {
	t.Helper()
	pConn, errOpen := OpenLocal(LocalOptions{Shell: szShell, Args: slArgs, Cwd: szCwd, Cols: 120, Rows: 32,
		Env: append(os.Environ(), "TERM=xterm-256color")})
	if errOpen != nil {
		t.Fatal(errOpen)
	}
	t.Cleanup(func() { _ = pConn.Close() })
	go func() {
		bBuf := make([]byte, 4096)
		for {
			if _, errRead := pConn.Read(bBuf); errRead != nil {
				return
			}
		}
	}()
	return pConn
}

// waitCwd 는 ShellCwd 가 szWant 가 될 때까지(입력한 명령이 셸에서 실행될 때까지) 기다린다.
func waitCwd(t *testing.T, pConn *LocalConn, szStep string, szWant string) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	var szGot string
	var bOk bool
	for time.Now().Before(deadline) {
		if szGot, bOk = pConn.ShellCwd(); bOk && sameDir(szGot, szWant) {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("%s: ShellCwd = %q %v, 기대 %q", szStep, szGot, bOk, szWant)
}

// waitUnknown 은 ShellCwd 가 "모름"이 될 때까지 기다린다.
func waitUnknown(t *testing.T, pConn *LocalConn, szStep string) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	var szGot string
	bOk := true
	for time.Now().Before(deadline) {
		if szGot, bOk = pConn.ShellCwd(); !bOk {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("%s: ShellCwd = %q %v, 기대 모름", szStep, szGot, bOk)
}

// 다른 프로세스의 현재 폴더 읽기: 이 시험 프로세스 자신의 폴더와 같아야 한다 (PEB 위치·구조 확인).
func TestProcessCwdOfSelf(t *testing.T) {
	szWant, errWd := os.Getwd()
	if errWd != nil {
		t.Fatal(errWd)
	}
	szGot, bOk := processCwd(uint32(os.Getpid()))
	if !bOk || !sameDir(szGot, szWant) {
		t.Fatalf("processCwd(자신) = %q %v, 기대 %q", szGot, bOk, szWant)
	}
	if _, bOk := processCwd(0); bOk {
		t.Fatal("없는 프로세스는 모름이어야 함")
	}
}

// cmd.exe: cd 하면 셸 자신의 폴더가 바뀐다. 프로그램이 도는 중에도 같다.
func TestLocalShellCwdCmd(t *testing.T) {
	szCmd := os.Getenv("ComSpec")
	if szCmd == "" {
		szCmd = `C:\Windows\System32\cmd.exe`
	}
	szStart, szNext := realDir(t), realDir(t)
	pConn := openShell(t, szCmd, nil, szStart)
	waitCwd(t, pConn, "시작 폴더", szStart)
	if errWrite := pConn.Write([]byte("cd /d \"" + szNext + "\"\r")); errWrite != nil {
		t.Fatal(errWrite)
	}
	waitCwd(t, pConn, "cd 한 뒤", szNext)
	_ = pConn.Write([]byte("ping -n 30 127.0.0.1\r"))
	time.Sleep(1 * time.Second)
	waitCwd(t, pConn, "프로그램이 도는 중", szNext)
}

// PowerShell: cd 해도 프로세스의 폴더가 안 바뀌므로 프롬프트에서는 "모름"(화면의 프롬프트에서 읽는다),
// 프로그램이 돌고 있으면 그 프로그램이 받은 폴더(= 그때 셸의 위치).
func TestLocalShellCwdPowerShell(t *testing.T) {
	szPs, errLook := exec.LookPath("powershell.exe")
	if errLook != nil {
		t.Skip("powershell.exe 가 없다")
	}
	szStart, szNext := realDir(t), realDir(t)
	pConn := openShell(t, szPs, []string{"-NoLogo", "-NoProfile"}, szStart)
	waitUnknown(t, pConn, "프롬프트")
	_ = pConn.Write([]byte("cd '" + szNext + "'\r"))
	_ = pConn.Write([]byte("ping -n 6 127.0.0.1\r")) // 5초쯤 돈다
	waitCwd(t, pConn, "프로그램이 도는 중", szNext)
	waitUnknown(t, pConn, "프로그램이 끝난 뒤(다시 프롬프트)")
}

// 셸 안에서 다른 셸을 띄우면 안쪽 셸로 따라 들어간다: PowerShell 안의 cmd 에서 cd 한 폴더.
func TestLocalShellCwdNestedShell(t *testing.T) {
	szPs, errLook := exec.LookPath("powershell.exe")
	if errLook != nil {
		t.Skip("powershell.exe 가 없다")
	}
	szStart, szNext := realDir(t), realDir(t)
	pConn := openShell(t, szPs, []string{"-NoLogo", "-NoProfile"}, szStart)
	_ = pConn.Write([]byte("cmd\r"))
	waitCwd(t, pConn, "안쪽 cmd", szStart)
	_ = pConn.Write([]byte("cd /d \"" + szNext + "\"\r"))
	waitCwd(t, pConn, "안쪽 cmd 에서 cd", szNext)
}

func TestShellExeNames(t *testing.T) {
	if !isPowerShellExe("pwsh.exe") || isPowerShellExe("cmd.exe") || !isWslExe("wsl.exe") || !isShellExe("bash.exe") || isShellExe("node.exe") {
		t.Fatal("셸 이름 판정이 다름")
	}
}

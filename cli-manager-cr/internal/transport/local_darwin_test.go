//go:build darwin

package transport

import (
	"os"
	"strings"
	"testing"
	"time"
)

// readUntil 은 출력에 szWant 가 나올 때까지 읽는다. 시간 안에 못 찾으면 실패.
func readUntil(t *testing.T, pLocal *LocalConn, szWant string) string {
	t.Helper()
	chOut := make(chan string, 64)
	go func() {
		bBuf := make([]byte, 4096)
		for {
			iRead, errRead := pLocal.Read(bBuf)
			if iRead > 0 {
				chOut <- string(bBuf[:iRead])
			}
			if errRead != nil {
				close(chOut)
				return
			}
		}
	}()
	var sb strings.Builder
	tmDeadline := time.After(10 * time.Second)
	for {
		select {
		case szChunk, bOk := <-chOut:
			sb.WriteString(szChunk)
			if strings.Contains(sb.String(), szWant) {
				return sb.String()
			}
			if !bOk {
				t.Fatalf("셸이 먼저 끝났습니다. 출력: %q", sb.String())
			}
		case <-tmDeadline:
			t.Fatalf("%q 를 찾지 못했습니다. 출력: %q", szWant, sb.String())
		}
	}
}

func openTestShell(t *testing.T, slArgs []string) *LocalConn {
	t.Helper()
	pLocal, errOpen := OpenLocal(LocalOptions{
		Shell: "/bin/sh",
		Args:  slArgs,
		Cwd:   t.TempDir(),
		Cols:  80,
		Rows:  24,
		Env:   []string{"PATH=/usr/bin:/bin", "TERM=xterm-256color", "HOME=" + os.TempDir()},
	})
	if errOpen != nil {
		t.Fatalf("OpenLocal: %v", errOpen)
	}
	return pLocal
}

// TestDarwinLocalEchoResize 는 셸에 명령을 보내 출력이 오는지, 크기 바꾸기가 셸에 보이는지 본다.
func TestDarwinLocalEchoResize(t *testing.T) {
	pLocal := openTestShell(t, nil)
	defer pLocal.Close()
	if errResize := pLocal.Resize(100, 30); errResize != nil {
		t.Fatalf("Resize: %v", errResize)
	}
	// 표지를 따옴표로 쪼개 에코와 구별한다. stty size 는 "줄 칸" 이다.
	if errWrite := pLocal.Write([]byte("echo DT_''OK $(stty size)\n")); errWrite != nil {
		t.Fatalf("Write: %v", errWrite)
	}
	readUntil(t, pLocal, "DT_OK 30 100")
}

// TestDarwinLocalExitCode 는 셸이 코드 3 으로 끝나면 종료 문구에 코드가 들어가는지 본다.
func TestDarwinLocalExitCode(t *testing.T) {
	pLocal := openTestShell(t, []string{"-c", "exit 3"})
	defer pLocal.Close()
	bBuf := make([]byte, 256)
	tmDeadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(tmDeadline) {
		if _, errRead := pLocal.Read(bBuf); errRead != nil {
			if !strings.Contains(errRead.Error(), "3") {
				t.Fatalf("종료 문구에 코드가 없습니다: %v", errRead)
			}
			return
		}
	}
	t.Fatal("셸이 끝났는데 Read 가 오류를 내지 않았습니다")
}

// TestDarwinLocalCloseWakesRead 는 읽는 중에 Close 하면 Read 가 풀리고, 두 번 닫아도 되는지 본다.
func TestDarwinLocalCloseWakesRead(t *testing.T) {
	pLocal := openTestShell(t, nil)
	chDone := make(chan error, 1)
	go func() {
		bBuf := make([]byte, 256)
		for {
			if _, errRead := pLocal.Read(bBuf); errRead != nil {
				chDone <- errRead
				return
			}
		}
	}()
	time.Sleep(200 * time.Millisecond)
	_ = pLocal.Close()
	_ = pLocal.Close()
	select {
	case <-chDone:
	case <-time.After(5 * time.Second):
		t.Fatal("Close 뒤에도 Read 가 풀리지 않았습니다")
	}
	select {
	case <-pLocal.chExited:
	case <-time.After(5 * time.Second):
		t.Fatal("Close 뒤에도 셸 프로세스가 끝나지 않았습니다")
	}
}

// TestLoginArgv0AndLocale 는 로그인 셸 이름과 글자 설정 보충을 본다.
func TestLoginArgv0AndLocale(t *testing.T) {
	if szGot := loginArgv0("/bin/zsh"); szGot != "-zsh" {
		t.Fatalf("loginArgv0 = %q", szGot)
	}
	if slGot := withUtf8Locale([]string{"PATH=/bin"}); slGot[len(slGot)-1] != "LC_CTYPE=UTF-8" {
		t.Fatalf("LC_CTYPE 를 넣지 않았습니다: %v", slGot)
	}
	if slGot := withUtf8Locale([]string{"LANG=ko_KR.UTF-8"}); len(slGot) != 1 {
		t.Fatalf("LANG 이 있는데 더 넣었습니다: %v", slGot)
	}
}

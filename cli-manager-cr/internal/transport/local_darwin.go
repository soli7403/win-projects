//go:build darwin

package transport

/*
#include <stdlib.h>
#include <fcntl.h>
#include <errno.h>
#include <unistd.h>

// dtOpenPty 는 가상 터미널 주 장치를 열고 짝 장치 이름을 채운다. 실패하면 -1 (errno 그대로).
static int dtOpenPty(char *pName, size_t iNameLen) {
	int iFd = posix_openpt(O_RDWR | O_NOCTTY);
	if (iFd < 0) {
		return -1;
	}
	if (grantpt(iFd) != 0 || unlockpt(iFd) != 0 || ptsname_r(iFd, pName, iNameLen) != 0) {
		int iSaved = errno;
		close(iFd);
		errno = iSaved;
		return -1;
	}
	return iFd;
}
*/
import "C"

import (
	"dariterm/internal/i18n"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// macOS 로컬 터미널: 가상 터미널(pty) 위에 셸을 로그인 셸로 띄운다 (D203, protocols.md §6).
const (
	g_ciPtyNameLen      = 128
	g_cdurHangupGrace   = 500 * time.Millisecond // SIGHUP 뒤 SIGKILL 까지 기다리는 시간
	g_cdurExitCodeWait  = 2 * time.Second        // 출력이 끝난 뒤 종료 코드를 기다리는 시간
	g_cszUtf8CtypeValue = "UTF-8"
)

// LocalConn 은 가상 터미널 위에서 도는 셸 하나다.
type LocalConn struct {
	pMaster   *os.File
	pCmd      *exec.Cmd
	chExited  chan struct{} // 셸 프로세스가 끝나면 닫힌다
	iExitCode int           // chExited 가 닫힌 뒤에만 읽는다
	onceClose sync.Once
	mtxState  sync.Mutex
	bClosed   bool // 사용자가 닫았다 (mtxState 로 보호)
}

// OpenLocal 은 셸을 가상 터미널 위에 띄운다.
func OpenLocal(opts LocalOptions) (*LocalConn, error) {
	if opts.Cols < 2 {
		opts.Cols = 120
	}
	if opts.Rows < 2 {
		opts.Rows = 32
	}
	arrName := make([]byte, g_ciPtyNameLen)
	// 열고 나서 close-on-exec 를 걸 때까지 다른 고루틴이 프로세스를 띄우면 이 장치를 물려받는다 — 포크 잠금으로 그 틈을 막는다.
	syscall.ForkLock.RLock()
	iFd, errOpen := C.dtOpenPty((*C.char)(unsafe.Pointer(&arrName[0])), C.size_t(len(arrName)))
	if iFd >= 0 {
		unix.CloseOnExec(int(iFd))
	}
	syscall.ForkLock.RUnlock()
	if iFd < 0 {
		return nil, i18n.Errorf("be.pty.create", nil, "code", errOpen)
	}
	szSlave := string(arrName[:clen(arrName)])
	// 비차단으로 두면 Go 의 대기열(kqueue)에 올라가 Close 가 진행 중인 Read 를 깨운다.
	_ = unix.SetNonblock(int(iFd), true)
	pMaster := os.NewFile(uintptr(iFd), "/dev/ptmx")

	pSlave, errSlave := os.OpenFile(szSlave, os.O_RDWR|syscall.O_NOCTTY, 0)
	if errSlave != nil {
		_ = pMaster.Close()
		return nil, i18n.Errorf("be.pty.attach", nil, "error", errSlave)
	}
	defer pSlave.Close() // 셸이 받아 간 뒤에는 이쪽 복사본이 필요 없다
	if errSize := setWinsize(pSlave, opts.Cols, opts.Rows); errSize != nil {
		_ = pMaster.Close()
		return nil, i18n.Errorf("be.pty.resize", nil, "error", errSize)
	}

	pCmd := &exec.Cmd{
		Path:   opts.Shell,
		Args:   append([]string{loginArgv0(opts.Shell)}, opts.Args...),
		Dir:    opts.Cwd,
		Env:    withUtf8Locale(opts.Env),
		Stdin:  pSlave,
		Stdout: pSlave,
		Stderr: pSlave,
		// 새 세션의 우두머리가 되고 이 가상 터미널을 제어 터미널로 삼는다 (Ctrl+C·작업 제어).
		SysProcAttr: &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0},
	}
	if errStart := pCmd.Start(); errStart != nil {
		_ = pMaster.Close()
		return nil, i18n.Errorf("be.shell.startFailed", nil, "error", errStart)
	}
	pLocal := &LocalConn{pMaster: pMaster, pCmd: pCmd, chExited: make(chan struct{})}
	go pLocal.go_waitExit()
	return pLocal, nil
}

// go_waitExit 는 셸이 끝나기를 기다려 종료 코드를 남긴다 (좀비 프로세스를 남기지 않는다).
func (pLocal *LocalConn) go_waitExit() {
	_ = pLocal.pCmd.Wait()
	if pState := pLocal.pCmd.ProcessState; pState != nil {
		pLocal.iExitCode = pState.ExitCode()
	}
	close(pLocal.chExited)
}

// clen 은 C 문자열 버퍼에서 NUL 앞까지의 길이다.
func clen(arrBuf []byte) int {
	for iIndex, bChar := range arrBuf {
		if bChar == 0 {
			return iIndex
		}
	}
	return len(arrBuf)
}

// loginArgv0 은 로그인 셸로 띄우는 관례대로 셸 이름 앞에 '-' 를 붙인다 (예: -zsh).
// 파인더에서 띄운 앱은 PATH 가 짧아 /etc/zprofile(path_helper·Homebrew)을 읽어야 터미널 앱과 같은 환경이 된다.
func loginArgv0(szShell string) string {
	return "-" + filepath.Base(szShell)
}

// withUtf8Locale 은 글자 설정(LANG·LC_ALL·LC_CTYPE)이 하나도 없으면 LC_CTYPE=UTF-8 을 더한다 (한글 입력·출력이 깨지지 않게).
func withUtf8Locale(slEnv []string) []string {
	for _, szPair := range slEnv {
		for _, szKey := range []string{"LANG=", "LC_ALL=", "LC_CTYPE="} {
			if strings.HasPrefix(szPair, szKey) && len(szPair) > len(szKey) {
				return slEnv
			}
		}
	}
	return append(slEnv, "LC_CTYPE="+g_cszUtf8CtypeValue)
}

// setWinsize 는 가상 터미널의 글자 칸 크기를 정한다.
func setWinsize(pFile *os.File, iCols int, iRows int) error {
	pConn, errConn := pFile.SyscallConn()
	if errConn != nil {
		return errConn
	}
	var errSet error
	errCtrl := pConn.Control(func(uiFd uintptr) {
		errSet = unix.IoctlSetWinsize(int(uiFd), unix.TIOCSWINSZ, &unix.Winsize{Row: uint16(iRows), Col: uint16(iCols)})
	})
	if errCtrl != nil {
		return errCtrl
	}
	return errSet
}

// Read 는 셸 출력을 읽는다. 셸이 끝나면 종료 이유(코드 포함)를 오류로 돌려준다.
func (pLocal *LocalConn) Read(bBuf []byte) (int, error) {
	iRead, errRead := pLocal.pMaster.Read(bBuf)
	if iRead > 0 {
		return iRead, nil
	}
	if errRead == nil {
		return 0, nil
	}
	return 0, pLocal.exitReason()
}

// exitReason 은 셸 종료 이유 문구를 만든다 (protocols.md §6). 사용자가 닫았으면 일반 문구다.
func (pLocal *LocalConn) exitReason() error {
	pLocal.mtxState.Lock()
	bClosed := pLocal.bClosed
	pLocal.mtxState.Unlock()
	if bClosed {
		return i18n.Errorf("be.shell.exited", nil)
	}
	select {
	case <-pLocal.chExited:
		if pLocal.iExitCode != 0 {
			return i18n.Errorf("be.shell.exitedCode", nil, "code", pLocal.iExitCode)
		}
	case <-time.After(g_cdurExitCodeWait):
	}
	return i18n.Errorf("be.shell.exited", nil)
}

// Write 는 입력(UTF-8 바이트)을 셸로 보낸다.
func (pLocal *LocalConn) Write(bData []byte) error {
	for len(bData) > 0 {
		iWritten, errWrite := pLocal.pMaster.Write(bData)
		if errWrite != nil {
			return errWrite
		}
		bData = bData[iWritten:]
	}
	return nil
}

// Resize 는 가상 터미널 크기를 바꾼다 (셸은 SIGWINCH 를 받는다).
func (pLocal *LocalConn) Resize(iCols int, iRows int) error {
	if iCols < 2 || iRows < 2 {
		return nil
	}
	pLocal.mtxState.Lock()
	bClosed := pLocal.bClosed
	pLocal.mtxState.Unlock()
	if bClosed {
		return nil // 닫은 뒤의 크기 바꾸기는 할 일이 없다
	}
	if errSize := setWinsize(pLocal.pMaster, iCols, iRows); errSize != nil && !errors.Is(errSize, os.ErrClosed) {
		return i18n.Errorf("be.pty.resize", nil, "error", errSize)
	}
	return nil
}

// Close 는 셸을 끝내고 장치를 닫는다 (사용자가 닫을 때). 여러 번 불러도 된다.
// 먼저 SIGHUP(터미널이 끊겼을 때와 같음)을 보내고, 끝나지 않으면 잠시 뒤 SIGKILL 로 끝낸다.
func (pLocal *LocalConn) Close() error {
	pLocal.onceClose.Do(func() {
		pLocal.mtxState.Lock()
		pLocal.bClosed = true
		pLocal.mtxState.Unlock()
		bExited := false
		select {
		case <-pLocal.chExited:
			bExited = true // 셸이 이미 끝나 회수됐다 — 그 번호가 다른 그룹에 다시 쓰였을 수 있어 신호를 보내지 않는다
		default:
		}
		if pProcess := pLocal.pCmd.Process; pProcess != nil && !bExited {
			// 셸은 세션 우두머리라 프로세스 그룹 번호가 자기 pid 다.
			_ = syscall.Kill(-pProcess.Pid, syscall.SIGHUP)
			go func(pDone chan struct{}, iPid int) {
				select {
				case <-pDone:
				case <-time.After(g_cdurHangupGrace):
					_ = syscall.Kill(-iPid, syscall.SIGKILL)
				}
			}(pLocal.chExited, pProcess.Pid)
		}
		_ = pLocal.pMaster.Close()
	})
	return nil
}

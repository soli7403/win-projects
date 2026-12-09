package monitor

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// onceRunner 는 명령마다 정해 둔 출력을 내보내는 가짜 연결이다. bHang 이면 출력 뒤에 채널을 닫을 때까지 끝나지 않는다.
type onceRunner struct {
	fnOut    func(szCommand string) (string, bool)
	errStart error
	iStops   atomic.Int32 // 닫기는 읽기마다 다른 고루틴에서 온다(KI-029)
	slCmds   []string
}

func (pRun *onceRunner) StartStream(szCommand string) (io.Reader, func(), error) {
	if pRun.errStart != nil {
		return nil, nil, pRun.errStart
	}
	pRun.slCmds = append(pRun.slCmds, szCommand)
	szOut, bHang := pRun.fnOut(szCommand)
	pRead, pWrite := io.Pipe()
	go func() {
		_, _ = pWrite.Write([]byte(szOut))
		if !bHang {
			_ = pWrite.Close()
		}
	}()
	return pRead, func() { pRun.iStops.Add(1); _ = pWrite.Close() }, nil
}

const g_cszOnceLinux = "C cpu  100 0 100 700 100 0 0 0 0 0\nM MemTotal: 1000\nM MemAvailable: 250\n" +
	"D Filesystem 1024-blocks Used Available Capacity Mounted on\nD /dev/sda1 1000 900 100 90% /\nE\n" +
	"C cpu  200 0 200 1300 100 0 0 0 0 0\nM MemTotal: 1000\nM MemAvailable: 500\nE\n"

// 표본 둘을 받아 CPU(차이)·메모리(새 값)·디스크(첫 표본)를 모으고 채널을 닫는다.
func TestReadOnceLinux(t *testing.T) {
	pRun := &onceRunner{fnOut: func(string) (string, bool) { return g_cszOnceLinux, true }}
	sample, errRead := ReadOnce(context.Background(), pRun)
	if errRead != nil {
		t.Fatal(errRead)
	}
	if sample.M_f64Cpu != 25 || sample.M_f64Mem != 50 || sample.M_pDisk == nil || len(sample.M_pDisk.M_slMounts) != 1 {
		t.Fatalf("표본 = %+v disk=%+v", sample, sample.M_pDisk)
	}
	if len(pRun.slCmds) != 1 || !strings.Contains(pRun.slCmds[0], "sleep 1") {
		t.Fatalf("명령 = %v", pRun.slCmds)
	}
}

// 유닉스 명령이 아무것도 내지 않으면 Windows 명령으로 한 번 더 해 본다.
func TestReadOnceFallsBackToWindows(t *testing.T) {
	pRun := &onceRunner{fnOut: func(szCommand string) (string, bool) {
		if strings.HasPrefix(szCommand, "powershell") {
			return g_cszOnceLinux, true
		}
		return "", false
	}}
	sample, errRead := ReadOnce(context.Background(), pRun)
	if errRead != nil || sample.M_f64Cpu != 25 || len(pRun.slCmds) != 2 {
		t.Fatalf("표본 = %+v, 오류 = %v, 명령 %d개", sample, errRead, len(pRun.slCmds))
	}
}

// 값이 없는 OS, 시한, 채널 거부.
func TestReadOnceFailures(t *testing.T) {
	pNone := &onceRunner{fnOut: func(string) (string, bool) { return "E\nE\n", true }}
	if _, errRead := ReadOnce(context.Background(), pNone); !errors.Is(errRead, ErrNoSample) {
		t.Fatalf("값 없는 OS: %v", errRead)
	}
	pHang := &onceRunner{fnOut: func(string) (string, bool) { return "", true }}
	ctx, fnCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer fnCancel()
	if _, errRead := ReadOnce(ctx, pHang); !errors.Is(errRead, ErrNoSample) {
		t.Fatalf("시한: %v", errRead)
	}
	errRefused := errors.New("refused")
	if _, errRead := ReadOnce(context.Background(), &onceRunner{errStart: errRefused}); !errors.Is(errRead, errRefused) {
		t.Fatalf("거부: %v", errRead)
	}
}

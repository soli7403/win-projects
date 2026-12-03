package sshconn

import (
	"bytes"
	"errors"
	"io"
	"sync"
	"time"
)

// G_ciExecOutputMax 는 OutputTimeout 이 모으는 표준 출력의 상한(바이트)이다. 넘는 출력은 버린다.
const G_ciExecOutputMax = 64 * 1024

// ErrExecTimeout 은 OutputTimeout 의 명령이 시간 안에 끝나지 않았다는 뜻이다.
var ErrExecTimeout = errors.New("ssh exec: timeout")

// limitedBuffer 는 상한까지만 모으는 출력 버퍼다 (넘는 출력은 받은 것으로 치고 버린다).
type limitedBuffer struct {
	mtxData sync.Mutex
	buf     bytes.Buffer
	iMax    int
}

func (pBuf *limitedBuffer) Write(bData []byte) (int, error) {
	pBuf.mtxData.Lock()
	defer pBuf.mtxData.Unlock()
	if iRoom := pBuf.iMax - pBuf.buf.Len(); iRoom > 0 {
		if len(bData) > iRoom {
			pBuf.buf.Write(bData[:iRoom])
		} else {
			pBuf.buf.Write(bData)
		}
	}
	return len(bData), nil
}

func (pBuf *limitedBuffer) Bytes() []byte {
	pBuf.mtxData.Lock()
	defer pBuf.mtxData.Unlock()
	return append([]byte(nil), pBuf.buf.Bytes()...)
}

// OutputTimeout 은 이 연결에서 터미널 채널과 별개의 exec 채널로 명령 하나를 실행하고 표준 출력을 돌려준다.
// 원격 쪽은 사용자의 로그인 셸로 `셸 -c 명령` 을 실행한다(PTY 없음 — 에코·프롬프트가 섞이지 않는다).
// 서버 OS 백그라운드 읽기(behavior/session.md §5.2, D180)에 쓴다.
//   - 서버가 채널을 더 열지 못하게 하면(MaxSessions 1 등) 채널 열기 오류.
//   - durTimeout 안에 끝나지 않으면 채널을 닫고 ErrExecTimeout.
//   - 종료 코드가 0 이 아니어도 출력이 있으면 출력을 돌려준다(오류 nil) — 마지막 명령의 결과로 판단하지 않는다.
func (pConn *Conn) OutputTimeout(szCommand string, durTimeout time.Duration) ([]byte, error) {
	session, errSession := pConn.Client.NewSession()
	if errSession != nil {
		return nil, errSession
	}
	defer session.Close()
	pOut := &limitedBuffer{iMax: G_ciExecOutputMax}
	session.Stdout = pOut
	chDone := make(chan error, 1)
	go func() { chDone <- session.Run(szCommand) }()
	timer := time.NewTimer(durTimeout)
	defer timer.Stop()
	select {
	case errRun := <-chDone:
		bOut := pOut.Bytes()
		if errRun != nil && len(bOut) == 0 {
			return nil, errRun
		}
		return bOut, nil
	case <-timer.C:
		_ = session.Close() // Run 을 끝낸다
		return nil, ErrExecTimeout
	}
}

// StartStream 은 이 연결에서 터미널 채널과 별개의 exec 채널로 **끝나지 않는** 명령을 시작하고 표준 출력을 돌려준다.
// 서버 모니터링(behavior/monitor.md, D183)이 주기마다 값을 내보내는 셸 반복문에 쓴다.
// fnStop 은 채널을 닫는다 — 원격 반복문은 다음에 쓰다가 끝난다. 채널 열기가 거부되면(MaxSessions 1 등) 그 오류.
func (pConn *Conn) StartStream(szCommand string) (io.Reader, func(), error) {
	session, errSession := pConn.Client.NewSession()
	if errSession != nil {
		return nil, nil, errSession
	}
	pOut, errPipe := session.StdoutPipe()
	if errPipe != nil {
		_ = session.Close()
		return nil, nil, errPipe
	}
	if errStart := session.Start(szCommand); errStart != nil {
		_ = session.Close()
		return nil, nil, errStart
	}
	var onceStop sync.Once
	fnStop := func() { onceStop.Do(func() { _ = session.Close() }) }
	return pOut, fnStop, nil
}

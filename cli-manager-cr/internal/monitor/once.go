package monitor

import (
	"bufio"
	"context"
	"errors"
	"time"
)

// ErrNoSample 은 한 번 읽기에서 값을 얻지 못했다는 뜻이다(읽는 방법이 없는 OS, 시한).
var ErrNoSample = errors.New("monitor: no sample")

// ReadOnce 는 모니터 창 없이 CPU·메모리·디스크를 한 번 읽는다 (AI 연결의 get_metrics, D220).
// 모니터링과 같은 명령(Command — 값을 읽기만 한다)을 1초 주기로 별개 채널에 띄워 표본 둘을 받고 닫는다
// (CPU 사용률은 두 표본의 차이다). 디스크는 첫 표본에 온다. 유닉스 명령이 표본 없이 끝나면 Windows 명령으로 한 번 더 해 본다.
// ctx 가 끝나거나 값이 없으면 ErrNoSample, 채널을 열지 못하면 그 오류.
func ReadOnce(ctx context.Context, runner StreamRunner) (Sample, error) {
	sample, bAny, errRun := readOnceWith(ctx, runner, Command(1))
	if errRun == nil && !bAny && ctx.Err() == nil {
		sample, bAny, errRun = readOnceWith(ctx, runner, WindowsCommand(1))
	}
	if errRun == nil && !bAny { // 어느 명령에도 표본이 없다(출력 없이 끝나는 서버) — 0 을 수치처럼 내주지 않는다
		return Sample{}, ErrNoSample
	}
	return sample, errRun
}

// readOnceWith 는 명령 하나로 읽는다. bAny 는 표본("E")이 하나라도 왔는지다.
func readOnceWith(ctx context.Context, runner StreamRunner, szCommand string) (Sample, bool, error) {
	pOut, fnStop, errStart := runner.StartStream(szCommand)
	if errStart != nil {
		return Sample{}, false, errStart
	}
	chStop := make(chan struct{})
	defer close(chStop)
	go func() {
		select {
		case <-ctx.Done():
		case <-chStop:
		}
		fnStop() // Scan 을 끝낸다(다 읽고 돌아갈 때도 채널을 닫는다)
	}()
	pParser := newParser()
	pScan := bufio.NewScanner(pOut)
	pScan.Buffer(make([]byte, 4096), 64*1024)
	result := Sample{M_f64Cpu: -1, M_f64Mem: -1}
	bHave := false
	for pScan.Scan() {
		sample, bDone := pParser.feedLine(pScan.Text(), time.Now().UnixMilli())
		if !bDone {
			continue
		}
		if pParser.unsupported() {
			return Sample{}, true, ErrNoSample
		}
		bHave = true
		result.M_i64At = sample.M_i64At
		if sample.M_f64Cpu >= 0 {
			result.M_f64Cpu = sample.M_f64Cpu
		}
		if sample.M_f64Mem >= 0 {
			result.M_f64Mem = sample.M_f64Mem
		}
		if sample.M_pDisk != nil {
			result.M_pDisk = sample.M_pDisk
		}
		if pParser.iBlocks >= 2 { // 둘째 표본이면 CPU 까지 나온다(안 나오는 OS 는 그대로 -1)
			return result, true, nil
		}
	}
	if bHave && (result.M_f64Cpu >= 0 || result.M_f64Mem >= 0) {
		return result, true, nil // 표본 하나만 받고 끊겼다 — 있는 값만
	}
	if bHave || ctx.Err() != nil {
		return Sample{}, bHave, ErrNoSample
	}
	return Sample{}, false, nil // 표본이 하나도 없다 — 부르는 쪽이 다른 명령으로 해 본다
}

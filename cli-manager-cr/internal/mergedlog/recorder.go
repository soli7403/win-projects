package mergedlog

import (
	"bufio"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// g_durFlush 는 파일로 계속 쓰기가 디스크에 내려 쓰는 간격이다.
var g_durFlush = time.Second

// g_ciRecQueue 는 파일로 계속 쓰기 대기열의 묶음 수 한도다(20ms 묶음 × 1024 ≈ 20초분). 차면 줄을 버리고 세어,
// 자리가 나면 파일에 skip 표시 줄로 남긴다 — 디스크가 느려도 세션 출력을 붙잡지 않는다(KI-017).
const g_ciRecQueue = 1024

// g_durRecCloseWait 는 파일로 계속 쓰기를 멈출 때 남은 줄을 다 쓰기를 기다리는 최대 시간이다(멈춘 디스크에 앱 종료가 매이지 않게).
var g_durRecCloseWait = 5 * time.Second

// FormatLine 은 저장·파일로 계속 쓰기의 줄 하나다(spec/behavior/merged-log.md §5):
// `YYYY-MM-DD HH:MM:SS.mmm  이름  글` + "\n". 시각은 pLoc 시간대.
func FormatLine(line Line, pLoc *time.Location) string {
	return time.UnixMilli(line.M_i64Time).In(pLoc).Format("2006-01-02 15:04:05.000") + "  " + line.M_szLabel + "  " + line.M_szText + "\n"
}

// recorder 는 파일로 계속 쓰기다. 줄은 전용 고루틴(go_writeLoop)이 버퍼에 쓰고 1초마다(그리고 닫을 때) 디스크에 내려 쓴다.
// write 는 대기열에 넣기만 하고 기다리지 않는다 — Manager 가 잠금을 쥔 채 부르므로 디스크를 기다리면 모든 세션 출력이 멈춘다(KI-017).
type recorder struct {
	szPath    string
	pFile     *os.File
	chLines   chan []Line
	chStop    chan struct{}
	chDone    chan struct{} // 쓰기 고루틴이 남은 줄을 쓰고 파일을 닫으면 닫힌다
	iDropped  atomic.Int64  // 대기열이 차서 버린 줄 수(아직 파일에 표시하지 않음)
	fnError   func(pRecorder *recorder, errWrite error)
	fnSkip    func(iCount int) Line // 버린 줄 수의 표시 줄
	onceClose sync.Once
}

// newRecorder 는 파일을 새로 만들고(있으면 비운다) 쓰기 고루틴을 띄운다. 쓰기·내려 쓰기·닫기 오류는 처음 한 번 fnError 로 알린다
// (쓰기 고루틴에서 부른다 — fnError 는 그 고루틴을 기다리는 잠금을 잡으면 안 된다).
func newRecorder(szPath string, fnError func(*recorder, error), fnSkip func(int) Line) (*recorder, error) {
	pFile, errCreate := os.Create(szPath)
	if errCreate != nil {
		return nil, errCreate
	}
	pRecorder := &recorder{szPath: szPath, pFile: pFile, chLines: make(chan []Line, g_ciRecQueue),
		chStop: make(chan struct{}), chDone: make(chan struct{}), fnError: fnError, fnSkip: fnSkip}
	go pRecorder.go_writeLoop(g_durFlush)
	return pRecorder, nil
}

// write 는 줄들을 대기열에 넣는다. 자리가 없으면 버리고 센다. 기다리지 않는다.
func (pRecorder *recorder) write(slLines []Line) {
	select {
	case pRecorder.chLines <- slLines:
	default:
		pRecorder.iDropped.Add(int64(len(slLines)))
	}
}

// close 는 멈추라고 알리고 바로 돌아간다. 쓰기 고루틴은 대기열에 남은 줄을 쓰고 파일을 닫은 뒤 돌려준 채널을 닫는다.
func (pRecorder *recorder) close() <-chan struct{} {
	pRecorder.onceClose.Do(func() { close(pRecorder.chStop) })
	return pRecorder.chDone
}

func (pRecorder *recorder) go_writeLoop(durFlush time.Duration) {
	defer close(pRecorder.chDone)
	pWriter := bufio.NewWriterSize(pRecorder.pFile, 64*1024)
	ticker := time.NewTicker(durFlush)
	defer ticker.Stop()
	var errFirst error
	fail := func(errNow error) {
		if errNow != nil && errFirst == nil {
			errFirst = errNow
			if pRecorder.fnError != nil {
				pRecorder.fnError(pRecorder, errNow)
			}
		}
	}
	writeLines := func(slLines []Line) {
		if errFirst != nil {
			return
		}
		if iDropped := pRecorder.iDropped.Swap(0); iDropped > 0 && pRecorder.fnSkip != nil {
			slLines = append([]Line{pRecorder.fnSkip(int(iDropped))}, slLines...)
		}
		for _, line := range slLines {
			if _, errWrite := io.WriteString(pWriter, FormatLine(line, time.Local)); errWrite != nil {
				fail(errWrite)
				return
			}
		}
	}
	for {
		select {
		case slLines := <-pRecorder.chLines:
			writeLines(slLines)
		case <-ticker.C:
			if errFirst == nil && pWriter.Buffered() > 0 {
				fail(pWriter.Flush()) // 내려 쓰기 실패도 곧바로 알린다(새 줄을 기다리지 않음)
			}
		case <-pRecorder.chStop:
			for bDrain := true; bDrain; {
				select {
				case slLines := <-pRecorder.chLines:
					writeLines(slLines)
				default:
					bDrain = false
				}
			}
			writeLines(nil) // 버린 줄이 남았으면 표시 줄을 쓴다
			if errFirst == nil {
				fail(pWriter.Flush())
			}
			fail(pRecorder.pFile.Close())
			return
		}
	}
}

// waitRecorder 는 멈춘 기록이 끝나길 최대 g_durRecCloseWait 기다린다(nil 이면 바로).
func waitRecorder(chDone <-chan struct{}) {
	if chDone == nil {
		return
	}
	select {
	case <-chDone:
	case <-time.After(g_durRecCloseWait):
	}
}

package mergedlog

import (
	"bufio"
	"io"
	"os"
	"sync"
	"time"
)

// g_durFlush 는 파일로 계속 쓰기가 디스크에 내려 쓰는 간격이다.
var g_durFlush = time.Second

// FormatLine 은 저장·파일로 계속 쓰기의 줄 하나다(spec/behavior/merged-log.md §5):
// `YYYY-MM-DD HH:MM:SS.mmm  이름  글` + "\n". 시각은 pLoc 시간대.
func FormatLine(line Line, pLoc *time.Location) string {
	return time.UnixMilli(line.M_i64Time).In(pLoc).Format("2006-01-02 15:04:05.000") + "  " + line.M_szLabel + "  " + line.M_szText + "\n"
}

// recorder 는 파일로 계속 쓰기다. 줄은 버퍼에 쓰고 1초마다(그리고 닫을 때) 디스크에 내려 쓴다.
type recorder struct {
	mtxData   sync.Mutex
	szPath    string
	pFile     *os.File
	pWriter   *bufio.Writer
	errLast   error
	chStop    chan struct{}
	onceClose sync.Once
}

func newRecorder(szPath string) (*recorder, error) {
	pFile, errCreate := os.Create(szPath)
	if errCreate != nil {
		return nil, errCreate
	}
	pRecorder := &recorder{szPath: szPath, pFile: pFile, pWriter: bufio.NewWriterSize(pFile, 64*1024), chStop: make(chan struct{})}
	go pRecorder.go_flushLoop()
	return pRecorder, nil
}

func (pRecorder *recorder) go_flushLoop() {
	ticker := time.NewTicker(g_durFlush)
	defer ticker.Stop()
	for {
		select {
		case <-pRecorder.chStop:
			return
		case <-ticker.C:
			pRecorder.mtxData.Lock()
			if pRecorder.errLast == nil && pRecorder.pWriter != nil {
				pRecorder.errLast = pRecorder.pWriter.Flush()
			}
			pRecorder.mtxData.Unlock()
		}
	}
}

// write 는 줄들을 버퍼에 쓴다. 앞서 내려 쓰기가 실패했으면 그 오류를 돌려준다.
func (pRecorder *recorder) write(slLines []Line) error {
	pRecorder.mtxData.Lock()
	defer pRecorder.mtxData.Unlock()
	if pRecorder.errLast != nil {
		return pRecorder.errLast
	}
	for _, line := range slLines {
		if _, errWrite := io.WriteString(pRecorder.pWriter, FormatLine(line, time.Local)); errWrite != nil {
			pRecorder.errLast = errWrite
			return errWrite
		}
	}
	return nil
}

// close 는 남은 것을 쓰고 파일을 닫는다.
func (pRecorder *recorder) close() error {
	var errResult error
	pRecorder.onceClose.Do(func() {
		close(pRecorder.chStop)
		pRecorder.mtxData.Lock()
		defer pRecorder.mtxData.Unlock()
		errFlush := pRecorder.pWriter.Flush()
		errClose := pRecorder.pFile.Close()
		switch {
		case pRecorder.errLast != nil:
			errResult = pRecorder.errLast
		case errFlush != nil:
			errResult = errFlush
		default:
			errResult = errClose
		}
		pRecorder.pWriter = nil
	})
	return errResult
}

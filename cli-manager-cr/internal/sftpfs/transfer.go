package sftpfs

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pkg/sftp"
)

// G_cdurProgressInterval 은 진행 이벤트 최소 간격이다 (protocols.md §3 업로드).
const G_cdurProgressInterval = 150 * time.Millisecond

// EmitFunc 은 이벤트 발행 함수다.
type EmitFunc func(szEvent string, anyData ...any)

// Transfer 는 전송 항목 하나다 (spec/ipc.md §4 transfer.update).
type Transfer struct {
	M_szId         string `json:"id"`
	M_szSessionId  string `json:"sessionId"`
	M_szName       string `json:"name"`
	M_szDirection  string `json:"direction"` // upload | download
	M_i64Bytes     int64  `json:"bytes"`
	M_i64Total     int64  `json:"total"`
	M_szState      string `json:"state"`           // queued | running | done | error | canceled
	M_szPhase      string `json:"phase,omitempty"` // verify = 이어 보낸 파일을 확인하는 중 (D176)
	M_szError      string `json:"error,omitempty"`
	M_szRemotePath string `json:"remotePath"`
	M_szLocalPath  string `json:"localPath,omitempty"`
}

// job 은 큐에 들어가는 전송 한 건이다.
type job struct {
	transfer  *Transfer
	run       func(pCtl *jobCtl) error
	done      chan error
	pQueue    *Queue
	bCanceled atomic.Bool
}

// jobCtl 은 실행 중인 전송이 진행·단계를 알리고 취소를 보는 창구다.
type jobCtl struct {
	fnReport   func(i64Bytes int64)
	fnPhase    func(szPhase string)
	fnCanceled func() bool
}

// 취소할 전송을 id 로 찾는다 (대기 중·실행 중인 것만 들어 있다).
var (
	g_mtxJobs sync.Mutex
	g_mapJobs = map[string]*job{}
)

// CancelTransfer 는 전송 목록의 전송 하나를 취소한다 (D176). 대기 중이면 시작하지 않고, 실행 중이면 멈추고 쓰던 임시 파일을 지운다.
// 같은 묶음(올리기·받기 한 번)의 남은 파일도 시작하지 않는다. 끝났거나 모르는 id 면 아무 일도 없다.
func CancelTransfer(szId string) {
	g_mtxJobs.Lock()
	pJob := g_mapJobs[szId]
	g_mtxJobs.Unlock()
	if pJob == nil {
		return
	}
	pJob.bCanceled.Store(true)
	pQueue := pJob.pQueue
	pQueue.mtxData.Lock()
	bPending := false
	for iIdx, pWaiting := range pQueue.slPending {
		if pWaiting == pJob {
			pQueue.slPending = append(pQueue.slPending[:iIdx], pQueue.slPending[iIdx+1:]...)
			bPending = true
			break
		}
	}
	pQueue.mtxData.Unlock()
	if bPending {
		pQueue.finishJob(pJob, ErrTransferCanceled)
	}
}

// Queue 는 세션 하나의 전송 큐다. 한 번에 하나씩 순서대로 처리한다 (protocols.md §3).
type Queue struct {
	mtxData   sync.Mutex
	emit      EmitFunc
	slPending []*job
	bRunning  bool
	szSession string
}

// NewQueue 는 세션용 전송 큐를 만든다.
func NewQueue(szSessionId string, emit EmitFunc) *Queue {
	return &Queue{emit: emit, szSession: szSessionId}
}

// enqueue 는 작업을 넣고 완료 채널을 돌려준다.
func (pQueue *Queue) enqueue(pTransfer *Transfer, fnRun func(pCtl *jobCtl) error) chan error {
	pJob := &job{transfer: pTransfer, run: fnRun, done: make(chan error, 1), pQueue: pQueue}
	g_mtxJobs.Lock()
	g_mapJobs[pTransfer.M_szId] = pJob
	g_mtxJobs.Unlock()
	// 큐에 들어간 전송은 대기 중(queued)이다 (spec/ui/sftp-snippets.md).
	if pTransfer.M_szState == "" {
		pTransfer.M_szState = "queued"
	}
	pQueue.emitTransfer(pTransfer)
	pQueue.mtxData.Lock()
	pQueue.slPending = append(pQueue.slPending, pJob)
	if !pQueue.bRunning {
		pQueue.bRunning = true
		go pQueue.work()
	}
	pQueue.mtxData.Unlock()
	return pJob.done
}

func (pQueue *Queue) work() {
	for {
		pQueue.mtxData.Lock()
		if len(pQueue.slPending) == 0 {
			pQueue.bRunning = false
			pQueue.mtxData.Unlock()
			return
		}
		pJob := pQueue.slPending[0]
		pQueue.slPending = pQueue.slPending[1:]
		pQueue.mtxData.Unlock()
		pQueue.runJob(pJob)
	}
}

// runJob 은 한 작업을 실행하며 진행 이벤트를 150ms 간격으로 보낸다.
func (pQueue *Queue) runJob(pJob *job) {
	pTransfer := pJob.transfer
	pTransfer.M_szState = "running"
	pQueue.emitTransfer(pTransfer)
	tLast := time.Now()
	errRun := pJob.run(&jobCtl{
		fnReport: func(iBytes int64) {
			pTransfer.M_i64Bytes = iBytes
			if time.Since(tLast) >= G_cdurProgressInterval {
				tLast = time.Now()
				pQueue.emitTransfer(pTransfer)
			}
		},
		fnPhase: func(szPhase string) {
			pTransfer.M_szPhase = szPhase
			pQueue.emitTransfer(pTransfer)
		},
		fnCanceled: pJob.bCanceled.Load,
	})
	pQueue.finishJob(pJob, errRun)
}

// finishJob 은 전송의 끝 상태(done·error·canceled)를 알리고 기다리는 쪽에 결과를 넘긴다.
func (pQueue *Queue) finishJob(pJob *job, errRun error) {
	pTransfer := pJob.transfer
	pTransfer.M_szPhase = ""
	switch {
	case errors.Is(errRun, ErrTransferCanceled) || (errRun != nil && pJob.bCanceled.Load()):
		pTransfer.M_szState = "canceled"
		errRun = ErrTransferCanceled
	case errRun != nil:
		pTransfer.M_szState = "error"
		pTransfer.M_szError = errRun.Error()
	default:
		pTransfer.M_szState = "done"
		if pTransfer.M_i64Total > 0 {
			pTransfer.M_i64Bytes = pTransfer.M_i64Total
		}
	}
	g_mtxJobs.Lock()
	delete(g_mapJobs, pTransfer.M_szId)
	g_mtxJobs.Unlock()
	pQueue.emitTransfer(pTransfer)
	pJob.done <- errRun
}

func (pQueue *Queue) emitTransfer(pTransfer *Transfer) {
	if pQueue.emit == nil {
		return
	}
	snapshot := *pTransfer
	pQueue.emit("transfer.update", snapshot)
}

// newTransferId 는 전송 id(16진 32자)를 만든다.
func newTransferId() string {
	bRand := make([]byte, 16)
	_, _ = rand.Read(bRand)
	return fmt.Sprintf("%x", bRand)
}

// Service 는 한 세션의 파일 패널 기능 묶음이다 (SSH 는 SFTP, 로컬 터미널은 이 PC). 클라이언트는 연결이 바뀌면 다시 받는다.
type Service struct {
	Fs    *Fs
	Queue *Queue
	be    Backend
	// szFsKey 는 같은 파일시스템인지 비교하는 값이다 (로컬은 "local", SSH 는 "ssh:" + 접속 대상).
	szFsKey string
	// mtxCopy 는 이 세션이 걸린 끌어 놓기 복사 작업을 하나씩 돌린다 (file-panel.md §2.5).
	mtxCopy sync.Mutex
	// fnAsk 는 이어 보내기 질문을 사용자에게 묻는 함수다 (없으면 이어 보내지 않는다, D176).
	fnAsk ResumeAskFunc
}

// SetResumeAsk 는 이어 보내기 질문 창구를 정한다.
func (pService *Service) SetResumeAsk(fnAsk ResumeAskFunc) { pService.fnAsk = fnAsk }

// SetExec 는 서버에서 명령을 실행하는 함수를 정한다 (이어 보낸 파일의 checksum 을 서버에서 계산하는 데 쓴다, D176).
func (pService *Service) SetExec(fnExec func(szCommand string) ([]byte, error)) {
	if be, bSftp := pService.be.(sftpBackend); bSftp && be.pHash != nil {
		be.pHash.mtxData.Lock()
		be.pHash.fnExec = fnExec
		be.pHash.mtxData.Unlock()
	}
}

// newBatch 는 한 번에 시작한 전송 묶음의 이어 보내기 상태를 만든다.
func (pService *Service) newBatch(bMulti bool) *transferBatch {
	return &transferBatch{fnAsk: pService.fnAsk, szSession: pService.SessionId(), bMulti: bMulti, fnNotify: func(szText string) {
		if pService.Queue.emit != nil {
			pService.Queue.emit("toast", map[string]any{"kind": "info", "text": szText})
		}
	}}
}

// manyFiles 는 경로들이 파일 하나가 아닌지(여러 개이거나 폴더가 있는지) 본다.
func manyFiles(be Backend, slPaths []string) bool {
	if len(slPaths) != 1 {
		return true
	}
	info, errStat := be.Stat(slPaths[0])
	return errStat == nil && info.IsDir()
}

// NewService 는 sftp 클라이언트와 세션 큐로 기능 묶음을 만든다. szTarget 은 접속 대상(사용자@호스트:포트)이다.
func NewService(szSessionId string, client *sftp.Client, emit EmitFunc, szTarget string) *Service {
	pFs := NewFs(client)
	return &Service{Fs: pFs, Queue: NewQueue(szSessionId, emit), be: pFs.be, szFsKey: "ssh:" + szTarget}
}

// NewLocalService 는 로컬 터미널 세션용 기능 묶음이다 (이 PC 파일시스템). szStart 는 시작 폴더.
func NewLocalService(szSessionId string, szStart string, emit EmitFunc) *Service {
	pFs := NewLocalFs(szStart)
	return &Service{Fs: pFs, Queue: NewQueue(szSessionId, emit), be: pFs.be, szFsKey: "local"}
}

// SessionId 는 이 묶음의 세션 id 다.
func (pService *Service) SessionId() string { return pService.Queue.szSession }

// UploadPaths 는 로컬 파일·폴더를 원격 폴더 아래로 올린다. 한 파일이라도 실패하면 거기서 오류로 끝낸다.
// 사용자가 전송을 취소하면 남은 파일을 올리지 않고 오류 없이 끝낸다 (D176).
// 반환은 올린 원격 경로 배열이다.
func (pService *Service) UploadPaths(slLocal []string, szRemoteDir string) ([]string, error) {
	return pService.UploadPathsGuarded(slLocal, szRemoteDir, nil)
}

// ErrGuarded 는 옮기려는 이 PC 쪽 경로가 보호된 곳이라 전송을 그만뒀다는 오류다.
var ErrGuarded = errors.New("protected path")

// guard 는 옮기기 직전에 이 PC 쪽 경로를 본다. 맞은편도 이 PC 이면(로컬 터미널) 그쪽도 본다.
func (pBatch *transferBatch) guard(szLocal string, bOtherLocal bool, szOther string) error {
	if pBatch == nil || pBatch.fnGuard == nil {
		return nil
	}
	if errGuard := pBatch.fnGuard(szLocal); errGuard != nil {
		return fmt.Errorf("%w: %v", ErrGuarded, errGuard)
	}
	if bOtherLocal {
		if errGuard := pBatch.fnGuard(szOther); errGuard != nil {
			return fmt.Errorf("%w: %v", ErrGuarded, errGuard)
		}
	}
	return nil
}

// UploadPathsGuarded 는 UploadPaths 와 같되, 폴더 안의 항목까지 하나하나 fnGuard 로 본 뒤에 올린다.
// 걸리는 항목을 만나면 거기서 오류(ErrGuarded)로 끝낸다.
func (pService *Service) UploadPathsGuarded(slLocal []string, szRemoteDir string, fnGuard func(string) error) ([]string, error) {
	var slOut []string
	pBatch := pService.newBatch(manyFiles(LocalBackend{}, slLocal))
	pBatch.fnGuard = fnGuard
	for _, szLocal := range slLocal {
		szRemote, errPlan := planTarget(LocalBackend{}, "local", szLocal, pService.be, pService.szFsKey, szRemoteDir)
		if errPlan != nil {
			return slOut, errPlan
		}
		if errBuild := pService.uploadOne(szLocal, szRemote, &slOut, pBatch); errBuild != nil {
			if errors.Is(errBuild, ErrTransferCanceled) {
				return slOut, nil
			}
			return slOut, errBuild
		}
	}
	return slOut, nil
}

// uploadOne 은 파일이면 작업 하나를, 폴더면 원격 폴더를 만들고 안을 재귀로 올린다.
func (pService *Service) uploadOne(szLocal string, szRemote string, pslOut *[]string, pBatch *transferBatch) error {
	if errGuard := pBatch.guard(szLocal, pService.szFsKey == "local", szRemote); errGuard != nil {
		return errGuard
	}
	info, errStat := os.Stat(szLocal)
	if errStat != nil {
		return errStat
	}
	if info.IsDir() {
		if errMkdir := pService.be.MkdirAll(szRemote); errMkdir != nil {
			return errMkdir
		}
		entries, errRead := os.ReadDir(szLocal)
		if errRead != nil {
			return errRead
		}
		for _, entry := range entries {
			if errChild := pService.uploadOne(filepath.Join(szLocal, entry.Name()), pService.be.Join(szRemote, entry.Name()), pslOut, pBatch); errChild != nil {
				return errChild
			}
		}
		return nil
	}
	pTransfer := &Transfer{M_szId: newTransferId(), M_szSessionId: pService.Queue.szSession, M_szName: info.Name(),
		M_szDirection: "upload", M_i64Total: info.Size(), M_szRemotePath: szRemote, M_szLocalPath: szLocal}
	errRun := <-pService.Queue.enqueue(pTransfer, func(pCtl *jobCtl) error {
		return pService.uploadFile(szLocal, szRemote, pCtl, pBatch)
	})
	if errRun != nil {
		return errRun
	}
	*pslOut = append(*pslOut, szRemote)
	return nil
}

// uploadFile 은 로컬 파일 하나를 원격에 쓴다. 끊겨서 남은 임시 파일이 있으면 이어 쓴다 (D176).
func (pService *Service) uploadFile(szLocal string, szRemote string, pCtl *jobCtl, pBatch *transferBatch) error {
	return queueCopy(LocalBackend{}, szLocal, "local", pService.be, szRemote, pService.szFsKey, pCtl, pBatch).run()
}

// queueCopy 는 전송 큐의 파일 하나를 옮기는 전송을 만든다 (진행·단계·취소는 pCtl 로).
func queueCopy(srcBe Backend, szSrc string, szSrcKey string, dstBe Backend, szDst string, szDstKey string, pCtl *jobCtl, pBatch *transferBatch) resumeCopy {
	pReader := &progressReader{report: pCtl.fnReport, canceled: pCtl.fnCanceled}
	return resumeCopy{
		srcBe: srcBe, szSrc: szSrc, szSrcKey: szSrcKey, dstBe: dstBe, szDst: szDst, szDstKey: szDstKey, pBatch: pBatch,
		errCanceled: ErrTransferCanceled, fnCanceled: pCtl.fnCanceled, fnPhase: pCtl.fnPhase,
		fnSkip: func(i64Bytes int64) {
			pReader.n = i64Bytes
			if pCtl.fnReport != nil {
				pCtl.fnReport(i64Bytes)
			}
		},
		fnCopy: func(dst io.Writer, src io.Reader) error {
			pReader.r = src
			_, errCopy := io.Copy(dst, pReader)
			return errCopy
		},
	}
}

// DownloadPaths 는 원격 파일·폴더를 로컬 폴더 아래로 받는다. 개별 파일 실패는 그 항목에만 표시하고 계속한다.
// 반환은 저장한 로컬 폴더 경로다.
func (pService *Service) DownloadPaths(slRemote []string, szLocalDir string) (string, error) {
	return pService.DownloadPathsGuarded(slRemote, szLocalDir, nil)
}

// DownloadPathsGuarded 는 DownloadPaths 와 같되, 받는 자리 하나하나를 쓰기 직전에 fnGuard 로 본다.
// 걸리는 자리를 만나면 거기서 오류(ErrGuarded)로 끝낸다.
func (pService *Service) DownloadPathsGuarded(slRemote []string, szLocalDir string, fnGuard func(string) error) (string, error) {
	pBatch := pService.newBatch(manyFiles(pService.be, slRemote))
	pBatch.fnGuard = fnGuard
	for _, szRemote := range slRemote {
		szLocal, errPlan := planTarget(pService.be, pService.szFsKey, szRemote, LocalBackend{}, "local", szLocalDir)
		if errPlan != nil {
			return szLocalDir, errPlan
		}
		// 서버의 파일 이름에 든 경로 글자(Linux 에서는 "..\..\x" 도 이름이다)로 받는 폴더 밖에 쓰지 않는다.
		if filepath.Clean(filepath.Dir(szLocal)) != filepath.Clean(szLocalDir) {
			return szLocalDir, fmt.Errorf("unsafe file name from the server: %q", szRemote)
		}
		if errBuild := pService.downloadOne(szRemote, szLocal, pBatch); errBuild != nil {
			return szLocalDir, errBuild
		}
	}
	return szLocalDir, nil
}

// safeLocalName 은 서버가 준 파일 이름이 이 PC 에서 이름 하나로만 쓰이는지다(경로 구분 글자·드라이브 표시·"."·".." 가 없다).
func safeLocalName(szName string) bool {
	return szName != "" && szName != "." && szName != ".." && !strings.ContainsAny(szName, `/\:`)
}

// downloadOne 은 원격 파일이면 작업 하나를, 폴더면 로컬 폴더를 만들고 재귀로 받는다.
// 사용자가 전송을 취소한 뒤에는 묶음의 남은 파일을 시작하지 않는다 (D176).
func (pService *Service) downloadOne(szRemote string, szLocal string, pBatch *transferBatch) error {
	if pBatch.bStop.Load() {
		return nil
	}
	if errGuard := pBatch.guard(szLocal, pService.szFsKey == "local", szRemote); errGuard != nil {
		return errGuard
	}
	info, errStat := pService.be.Stat(szRemote)
	if errStat != nil {
		return errStat
	}
	if info.IsDir() {
		if errMkdir := os.MkdirAll(szLocal, 0o700); errMkdir != nil {
			return errMkdir
		}
		infos, errRead := pService.be.ReadDir(szRemote)
		if errRead != nil {
			return errRead
		}
		for _, child := range infos {
			if !safeLocalName(child.Name()) { // 받는 폴더 밖을 가리키는 이름은 받지 않는다
				continue
			}
			if errChild := pService.downloadOne(pService.be.Join(szRemote, child.Name()), filepath.Join(szLocal, child.Name()), pBatch); errors.Is(errChild, ErrGuarded) {
				return errChild // 보호된 자리 — 묶음을 그만둔다(다른 실패는 그 항목에만 남기고 계속한다)
			}
		}
		return nil
	}
	pTransfer := &Transfer{M_szId: newTransferId(), M_szSessionId: pService.Queue.szSession, M_szName: info.Name(),
		M_szDirection: "download", M_i64Total: info.Size(), M_szRemotePath: szRemote, M_szLocalPath: szLocal}
	// 다운로드는 개별 실패를 항목에만 남기고 계속한다.
	errRun := <-pService.Queue.enqueue(pTransfer, func(pCtl *jobCtl) error {
		return pService.downloadFile(szRemote, szLocal, pCtl, pBatch)
	})
	if errors.Is(errRun, ErrTransferCanceled) {
		pBatch.bStop.Store(true)
	}
	return nil
}

// downloadFile 은 원격 파일 하나를 로컬에 쓴다. 끊겨서 남은 임시 파일이 있으면 이어 쓴다 (D176).
func (pService *Service) downloadFile(szRemote string, szLocal string, pCtl *jobCtl, pBatch *transferBatch) error {
	if errMkdir := os.MkdirAll(filepath.Dir(szLocal), 0o700); errMkdir != nil {
		return errMkdir
	}
	// 새 파일은 소유자 전용(0600)으로 만든다.
	return queueCopy(pService.be, szRemote, pService.szFsKey, privateLocal{}, szLocal, "local", pCtl, pBatch).run()
}

// copyPlain 은 이어 보내지 않는 파일 하나 전송이다 (편집용 임시 사본, 붙여넣기용 dt- 이름 — 다시 보내면 이름이 달라 이을 수 없다).
// 실패하면 임시 파일을 지운다.
func copyPlain(srcBe Backend, szSrc string, dstBe Backend, szDst string) error {
	src, errOpen := srcBe.OpenRead(szSrc)
	if errOpen != nil {
		return errOpen
	}
	defer src.Close()
	return writeReplace(dstBe, szDst, func(dst io.Writer) error {
		_, errCopy := io.Copy(dst, src)
		return errCopy
	})
}

// progressReader 는 읽은 바이트를 누적해 알리고, 취소되면 멈춘다.
type progressReader struct {
	r        io.Reader
	n        int64
	report   func(int64)
	canceled func() bool
}

func (pReader *progressReader) Read(bBuf []byte) (int, error) {
	if pReader.canceled != nil && pReader.canceled() {
		return 0, ErrTransferCanceled
	}
	nRead, errRead := pReader.r.Read(bBuf)
	pReader.n += int64(nRead)
	if nRead > 0 && pReader.report != nil {
		pReader.report(pReader.n)
	}
	return nRead, errRead
}

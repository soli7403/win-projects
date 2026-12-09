package sftpfs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// 이어 보내기 (D176, spec/protocols.md §3 "이어 보내기").

// breakBackend 는 쓰기가 i64Limit 바이트를 넘으면 끊긴 것처럼 실패하게 하고(음수면 끊지 않음), 쓴 바이트를 센다.
// bRemote 면 서버인 척한다 (이 PC 가 아니므로 checksum 을 바로 계산하지 못한다).
type breakBackend struct {
	Backend
	i64Limit   int64
	bRemote    bool
	i64Written atomic.Int64
}

func (pBe *breakBackend) IsLocal() bool { return !pBe.bRemote && pBe.Backend.IsLocal() }

func (pBe *breakBackend) OpenWrite(szPath string) (io.WriteCloser, error) {
	w, errOpen := pBe.Backend.OpenWrite(szPath)
	if errOpen != nil {
		return nil, errOpen
	}
	return &breakWriter{WriteCloser: w, pBe: pBe}, nil
}

func (pBe *breakBackend) OpenWriteAt(szPath string, i64Off int64) (io.WriteCloser, error) {
	w, errOpen := pBe.Backend.OpenWriteAt(szPath, i64Off)
	if errOpen != nil {
		return nil, errOpen
	}
	return &breakWriter{WriteCloser: w, pBe: pBe}, nil
}

type breakWriter struct {
	io.WriteCloser
	pBe   *breakBackend
	i64In int64
}

func (pW *breakWriter) Write(bData []byte) (int, error) {
	if i64Limit := pW.pBe.i64Limit; i64Limit >= 0 && pW.i64In+int64(len(bData)) > i64Limit {
		nPart, _ := pW.WriteCloser.Write(bData[:i64Limit-pW.i64In])
		pW.i64In += int64(nPart)
		pW.pBe.i64Written.Add(int64(nPart))
		return nPart, errBroken
	}
	nWritten, errWrite := pW.WriteCloser.Write(bData)
	pW.i64In += int64(nWritten)
	pW.pBe.i64Written.Add(int64(nWritten))
	return nWritten, errWrite
}

// sumBackend 는 서버에서 checksum 을 계산할 수 있는 서버인 척한다 (디스크의 파일을 읽어 계산).
type sumBackend struct {
	*breakBackend
	iCalls atomic.Int32
}

func (pBe *sumBackend) remoteSum(szPath string) (string, bool) {
	pBe.iCalls.Add(1)
	bData, errRead := os.ReadFile(szPath)
	if errRead != nil {
		return "", false
	}
	bSum := sha256.Sum256(bData)
	return hex.EncodeToString(bSum[:]), true
}

// askLog 는 이어 보내기 질문을 기록하고 정해 둔 답을 돌려준다.
type askLog struct {
	mtxData    sync.Mutex
	mapReply   map[string]ResumeReply
	slAsked    []ResumeQuestion
	slNotified []string
}

func (pLog *askLog) batch(bMulti bool) *transferBatch {
	return &transferBatch{bMulti: bMulti, szSession: "s",
		fnAsk: func(question ResumeQuestion) ResumeReply {
			pLog.mtxData.Lock()
			defer pLog.mtxData.Unlock()
			pLog.slAsked = append(pLog.slAsked, question)
			return pLog.mapReply[question.Kind]
		},
		fnNotify: func(szText string) {
			pLog.mtxData.Lock()
			defer pLog.mtxData.Unlock()
			pLog.slNotified = append(pLog.slNotified, szText)
		}}
}

func (pLog *askLog) kinds() string {
	pLog.mtxData.Lock()
	defer pLog.mtxData.Unlock()
	slKinds := make([]string, len(pLog.slAsked))
	for iIdx, question := range pLog.slAsked {
		slKinds[iIdx] = question.Kind
	}
	return strings.Join(slKinds, ",")
}

func randomBytes(iSize int) []byte {
	bData := make([]byte, iSize)
	rand.New(rand.NewSource(int64(iSize))).Read(bData)
	return bData
}

// partsIn 은 폴더에 남은 임시 파일 경로들이다.
func partsIn(t *testing.T, szDir string) []string {
	t.Helper()
	slEntries, errRead := os.ReadDir(szDir)
	if errRead != nil {
		t.Fatal(errRead)
	}
	var slOut []string
	for _, entry := range slEntries {
		if IsPartName(entry.Name()) {
			slOut = append(slOut, filepath.Join(szDir, entry.Name()))
		}
	}
	return slOut
}

// resumeFixture 는 이 PC 의 원본(3MB)과, 2MB 를 쓰고 끊기는 대상 폴더를 만든다.
type resumeFixture struct {
	szSrc  string
	szDst  string
	szDir  string
	bData  []byte
	pBe    *breakBackend
	pLog   *askLog
	dstBe  Backend
	szPart string
}

const (
	g_ciTestSize  = 3 << 20
	g_ciTestBreak = 2 << 20
)

func newResumeFixture(t *testing.T, bRemote bool) *resumeFixture {
	t.Helper()
	szSrcDir, szDstDir := t.TempDir(), t.TempDir()
	pFix := &resumeFixture{szSrc: filepath.Join(szSrcDir, "big.bin"), szDst: filepath.Join(szDstDir, "big.bin"), szDir: szDstDir,
		bData: randomBytes(g_ciTestSize), pLog: &askLog{mapReply: map[string]ResumeReply{}}}
	mustWrite(t, pFix.szSrc, pFix.bData)
	pFix.pBe = &breakBackend{Backend: LocalBackend{}, i64Limit: g_ciTestBreak, bRemote: bRemote}
	pFix.dstBe = pFix.pBe
	return pFix
}

func (pFix *resumeFixture) copy(fnCanceled func() bool) error {
	return queueCopy(LocalBackend{}, pFix.szSrc, "local", pFix.dstBe, pFix.szDst, "ssh:test", &jobCtl{fnCanceled: fnCanceled}, pFix.pLog.batch(false)).run()
}

// breakOnce 는 한 번 보내다 끊기게 하고, 남은 임시 파일(2MB)을 확인한 뒤 끊김을 푼다.
func (pFix *resumeFixture) breakOnce(t *testing.T) {
	t.Helper()
	if errFirst := pFix.copy(nil); !errors.Is(errFirst, errBroken) {
		t.Fatalf("처음 전송은 끊겨야 함: %v", errFirst)
	}
	slParts := partsIn(t, pFix.szDir)
	if len(slParts) != 1 {
		t.Fatalf("끊기면 임시 파일이 하나 남아야 함: %v", slParts)
	}
	pFix.szPart = slParts[0]
	if info, errStat := os.Stat(pFix.szPart); errStat != nil || info.Size() != g_ciTestBreak {
		t.Fatalf("임시 파일 크기: %v %v", info, errStat)
	}
	if _, errStat := os.Stat(pFix.szDst); !errors.Is(errStat, os.ErrNotExist) {
		t.Fatal("끊긴 전송은 대상 이름의 파일을 만들지 않아야 함")
	}
	if len(pFix.pLog.slAsked) != 0 {
		t.Fatalf("임시 파일이 없을 때는 묻지 않아야 함: %v", pFix.pLog.slAsked)
	}
	pFix.pBe.i64Limit = -1
	pFix.pBe.i64Written.Store(0)
}

// 끊긴 뒤 다시 보내면 묻고, "이어 보내기"면 끝 10K 를 뺀 자리부터만 쓴다. 이 PC ↔ 이 PC 는 checksum 을 바로 계산하므로 더 묻지 않는다.
func TestResumeContinuesFromPart(t *testing.T) {
	pFix := newResumeFixture(t, false)
	pFix.breakOnce(t)
	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyResume}
	if errSecond := pFix.copy(nil); errSecond != nil {
		t.Fatal(errSecond)
	}
	mustEqualFile(t, pFix.szDst, pFix.bData)
	noPartLeft(t, pFix.szDir)
	if want := int64(g_ciTestSize - g_ciTestBreak + G_ci64ResumeTail); pFix.pBe.i64Written.Load() != want {
		t.Fatalf("이어 쓴 바이트 = %d, 기대 %d", pFix.pBe.i64Written.Load(), want)
	}
	if pFix.pLog.kinds() != G_cszAskResume {
		t.Fatalf("질문 = %q", pFix.pLog.kinds())
	}
	if question := pFix.pLog.slAsked[0]; question.Name != "big.bin" || question.SrcSize != g_ciTestSize || question.DstSize != g_ciTestBreak || question.Multi {
		t.Fatalf("질문 내용: %+v", question)
	}
}

// "지우고 새로 보내기"면 처음부터 다 쓴다.
func TestResumeFreshRewritesAll(t *testing.T) {
	pFix := newResumeFixture(t, false)
	pFix.breakOnce(t)
	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyFresh}
	if errSecond := pFix.copy(nil); errSecond != nil {
		t.Fatal(errSecond)
	}
	mustEqualFile(t, pFix.szDst, pFix.bData)
	noPartLeft(t, pFix.szDir)
	if pFix.pBe.i64Written.Load() != g_ciTestSize {
		t.Fatalf("새로 보내면 전체를 써야 함: %d", pFix.pBe.i64Written.Load())
	}
}

// 답 없이 닫으면 그 파일은 멈추고 임시 파일은 그대로 남는다.
func TestResumeNoAnswerKeepsPart(t *testing.T) {
	pFix := newResumeFixture(t, false)
	pFix.breakOnce(t)
	if errSecond := pFix.copy(nil); !errors.Is(errSecond, ErrResumeLater) {
		t.Fatalf("오류 = %v", errSecond)
	}
	if info, errStat := os.Stat(pFix.szPart); errStat != nil || info.Size() != g_ciTestBreak {
		t.Fatalf("임시 파일이 그대로여야 함: %v %v", info, errStat)
	}
}

// 임시 파일 끝 10K 가 원본과 다르면 이어 보내지 않고, 알린 뒤 처음부터 보낸다.
func TestResumeTailDiffersStartsOver(t *testing.T) {
	pFix := newResumeFixture(t, false)
	pFix.breakOnce(t)
	bPart, _ := os.ReadFile(pFix.szPart)
	bPart[len(bPart)-100] ^= 0xff
	mustWrite(t, pFix.szPart, bPart)
	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyResume}
	if errSecond := pFix.copy(nil); errSecond != nil {
		t.Fatal(errSecond)
	}
	mustEqualFile(t, pFix.szDst, pFix.bData)
	noPartLeft(t, pFix.szDir)
	if pFix.pBe.i64Written.Load() != g_ciTestSize || len(pFix.pLog.slNotified) != 1 {
		t.Fatalf("처음부터 보내고 한 번 알려야 함: 쓴 바이트 %d, 알림 %v", pFix.pBe.i64Written.Load(), pFix.pLog.slNotified)
	}
}

// 끝 10K 는 같지만 앞쪽이 다르면 마지막 checksum 에서 걸린다: 실패, 임시 파일 삭제, 원래 있던 대상 파일은 그대로.
func TestResumeChecksumMismatchDeletesPart(t *testing.T) {
	pFix := newResumeFixture(t, false)
	mustWrite(t, pFix.szDst, []byte("old target"))
	if errFirst := pFix.copy(nil); !errors.Is(errFirst, errBroken) {
		t.Fatalf("처음 전송은 끊겨야 함: %v", errFirst)
	}
	pFix.pBe.i64Limit = -1
	szPart := partsIn(t, pFix.szDir)[0]
	bPart, _ := os.ReadFile(szPart)
	bPart[1000] ^= 0xff
	mustWrite(t, szPart, bPart)
	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyResume}
	errSecond := pFix.copy(nil)
	if errSecond == nil || errors.Is(errSecond, errBroken) || errors.Is(errSecond, ErrResumeLater) {
		t.Fatalf("checksum 이 다르면 실패해야 함: %v", errSecond)
	}
	mustEqualFile(t, pFix.szDst, []byte("old target"))
	noPartLeft(t, pFix.szDir)
}

// 서버에서 checksum 을 계산할 수 없으면 묻는다(양쪽 크기 포함). "확인"이면 다시 읽어 비교한다 — 다르면 실패·삭제.
func TestResumeAsksBeforeReadingBack(t *testing.T) {
	pFix := newResumeFixture(t, true)
	pFix.breakOnce(t)
	bPart, _ := os.ReadFile(pFix.szPart)
	bPart[1000] ^= 0xff
	mustWrite(t, pFix.szPart, bPart)
	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyResume}
	pFix.pLog.mapReply[G_cszAskVerify] = ResumeReply{Choice: G_cszReplyVerify}
	if errSecond := pFix.copy(nil); errSecond == nil {
		t.Fatal("다시 읽어 확인하면 다른 것을 찾아 실패해야 함")
	}
	if pFix.pLog.kinds() != G_cszAskResume+","+G_cszAskVerify {
		t.Fatalf("질문 = %q", pFix.pLog.kinds())
	}
	if question := pFix.pLog.slAsked[1]; question.SrcSize != g_ciTestSize || question.DstSize != g_ciTestSize {
		t.Fatalf("확인 질문의 크기: %+v", question)
	}
	noPartLeft(t, pFix.szDir)
}

// "확인하지 않음"이면 다시 읽지 않고 그대로 완료한다.
func TestResumeSkipVerifyCompletes(t *testing.T) {
	pFix := newResumeFixture(t, true)
	pFix.breakOnce(t)
	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyResume}
	pFix.pLog.mapReply[G_cszAskVerify] = ResumeReply{Choice: G_cszReplySkip}
	if errSecond := pFix.copy(nil); errSecond != nil {
		t.Fatal(errSecond)
	}
	mustEqualFile(t, pFix.szDst, pFix.bData)
	noPartLeft(t, pFix.szDir)
}

// 확인 질문을 답 없이 닫으면 완료하지 않고 임시 파일(다 받은 것)을 남긴다.
func TestResumeVerifyNoAnswerKeepsPart(t *testing.T) {
	pFix := newResumeFixture(t, true)
	pFix.breakOnce(t)
	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyResume}
	if errSecond := pFix.copy(nil); !errors.Is(errSecond, ErrResumeLater) {
		t.Fatalf("오류 = %v", errSecond)
	}
	if info, errStat := os.Stat(pFix.szPart); errStat != nil || info.Size() != g_ciTestSize {
		t.Fatalf("다 받은 임시 파일이 남아야 함: %v %v", info, errStat)
	}
}

// 서버에서 checksum 을 계산할 수 있으면 확인을 묻지 않는다.
func TestResumeServerChecksumNoQuestion(t *testing.T) {
	pFix := newResumeFixture(t, true)
	pSum := &sumBackend{breakBackend: pFix.pBe}
	pFix.dstBe = pSum
	pFix.breakOnce(t)
	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyResume}
	if errSecond := pFix.copy(nil); errSecond != nil {
		t.Fatal(errSecond)
	}
	mustEqualFile(t, pFix.szDst, pFix.bData)
	if pFix.pLog.kinds() != G_cszAskResume || pSum.iCalls.Load() != 1 {
		t.Fatalf("질문 = %q, 서버 계산 %d번", pFix.pLog.kinds(), pSum.iCalls.Load())
	}
}

// 임시 파일이 1MB 이하이면 묻지 않고 처음부터 보낸다.
func TestResumeSmallPartStartsOver(t *testing.T) {
	pFix := newResumeFixture(t, false)
	pFix.pBe.i64Limit = G_ci64ResumeMin + 1
	if errFirst := pFix.copy(nil); !errors.Is(errFirst, errBroken) {
		t.Fatalf("처음 전송은 끊겨야 함: %v", errFirst)
	}
	szPart := partsIn(t, pFix.szDir)[0]
	mustWrite(t, szPart, pFix.bData[:G_ci64ResumeMin])
	pFix.pBe.i64Limit = -1
	pFix.pBe.i64Written.Store(0)
	if errSecond := pFix.copy(nil); errSecond != nil {
		t.Fatal(errSecond)
	}
	mustEqualFile(t, pFix.szDst, pFix.bData)
	if len(pFix.pLog.slAsked) != 0 || pFix.pBe.i64Written.Load() != g_ciTestSize {
		t.Fatalf("묻지 않고 전체를 써야 함: 질문 %v, 쓴 바이트 %d", pFix.pLog.slAsked, pFix.pBe.i64Written.Load())
	}
}

// 조금 쓰다 끊기면(1MB 이하) 임시 파일을 남기지 않는다.
func TestBreakEarlyLeavesNoPart(t *testing.T) {
	pFix := newResumeFixture(t, false)
	pFix.pBe.i64Limit = 4096
	if errFirst := pFix.copy(nil); !errors.Is(errFirst, errBroken) {
		t.Fatalf("끊겨야 함: %v", errFirst)
	}
	noPartLeft(t, pFix.szDir)
}

// 원본이 바뀌면(수정 시각) 임시 이름이 달라 예전 임시 파일에 잇지 않는다.
func TestResumeSourceChangedUsesNewPart(t *testing.T) {
	pFix := newResumeFixture(t, false)
	pFix.breakOnce(t)
	tLater := time.Now().Add(time.Hour)
	if errTouch := os.Chtimes(pFix.szSrc, tLater, tLater); errTouch != nil {
		t.Fatal(errTouch)
	}
	if errSecond := pFix.copy(nil); errSecond != nil {
		t.Fatal(errSecond)
	}
	mustEqualFile(t, pFix.szDst, pFix.bData)
	if len(pFix.pLog.slAsked) != 0 || pFix.pBe.i64Written.Load() != g_ciTestSize {
		t.Fatalf("묻지 않고 전체를 써야 함: 질문 %v, 쓴 바이트 %d", pFix.pLog.slAsked, pFix.pBe.i64Written.Load())
	}
}

// 사용자가 취소하면 크기와 상관없이 임시 파일을 지운다.
func TestCancelDeletesPart(t *testing.T) {
	pFix := newResumeFixture(t, false)
	pFix.pBe.i64Limit = -1
	fnCanceled := func() bool { return pFix.pBe.i64Written.Load() >= g_ciTestBreak }
	if errRun := pFix.copy(fnCanceled); !errors.Is(errRun, ErrTransferCanceled) {
		t.Fatalf("오류 = %v", errRun)
	}
	noPartLeft(t, pFix.szDir)
	if _, errStat := os.Stat(pFix.szDst); !errors.Is(errStat, os.ErrNotExist) {
		t.Fatal("취소한 전송은 대상 파일을 만들지 않아야 함")
	}
}

// 실제 SFTP 로: 올리다 끊기고 → 이어 올리고(서버 계산 없음 → 다시 읽어 확인) → 받다 끊기고 → 이어 받는다.
func TestResumeOverSftp(t *testing.T) {
	szRemote, szLocal := t.TempDir(), t.TempDir()
	svc := NewService("s", newPipeClient(t, szRemote), nil, "u@h:22")
	pBe := &breakBackend{Backend: svc.be, i64Limit: g_ciTestBreak}
	svc.be = pBe
	bData := randomBytes(g_ciTestSize)
	mustWrite(t, filepath.Join(szLocal, "up.bin"), bData)
	pLog := &askLog{mapReply: map[string]ResumeReply{
		G_cszAskResume: {Choice: G_cszReplyResume}, G_cszAskVerify: {Choice: G_cszReplyVerify}}}

	if errUp := svc.uploadFile(filepath.Join(szLocal, "up.bin"), "up.bin", &jobCtl{}, pLog.batch(false)); !errors.Is(errUp, errBroken) {
		t.Fatalf("올리기는 끊겨야 함: %v", errUp)
	}
	pBe.i64Limit = -1
	pBe.i64Written.Store(0)
	var i64Reported int64
	pCtl := &jobCtl{fnReport: func(i64Bytes int64) { i64Reported = i64Bytes }}
	if errUp := svc.uploadFile(filepath.Join(szLocal, "up.bin"), "up.bin", pCtl, pLog.batch(false)); errUp != nil {
		t.Fatal(errUp)
	}
	mustEqualFile(t, filepath.Join(szRemote, "up.bin"), bData)
	noPartLeft(t, szRemote)
	if want := int64(g_ciTestSize - g_ciTestBreak + G_ci64ResumeTail); pBe.i64Written.Load() != want || i64Reported != g_ciTestSize {
		t.Fatalf("이어 올린 바이트 = %d(기대 %d), 진행 = %d", pBe.i64Written.Load(), want, i64Reported)
	}
	if pLog.kinds() != G_cszAskResume+","+G_cszAskVerify {
		t.Fatalf("질문 = %q", pLog.kinds())
	}

	// 받기: 이 PC 에 2MB 까지만 받은 임시 파일을 만들어 두고 이어 받는다.
	szDown := filepath.Join(szLocal, "down.bin")
	infoRemote, errStat := svc.be.Stat("up.bin")
	if errStat != nil {
		t.Fatal(errStat)
	}
	szPart := resumePartPath(privateLocal{}, szDown, svc.szFsKey, "up.bin", infoRemote)
	mustWrite(t, szPart, bData[:g_ciTestBreak])
	pLog.slAsked = nil
	if errDown := svc.downloadFile("up.bin", szDown, &jobCtl{}, pLog.batch(false)); errDown != nil {
		t.Fatal(errDown)
	}
	mustEqualFile(t, szDown, bData)
	noPartLeft(t, szLocal)
	if pLog.kinds() != G_cszAskResume+","+G_cszAskVerify {
		t.Fatalf("받기 질문 = %q", pLog.kinds())
	}
}

// 전송 목록의 취소: 실행 중인 올리기를 멈추고 임시 파일을 지우며, 묶음의 남은 파일은 시작하지 않고 오류 없이 끝난다.
func TestCancelTransferStopsBatch(t *testing.T) {
	szRemote, szLocal := t.TempDir(), t.TempDir()
	var mtxSeen sync.Mutex
	mapState := map[string]string{}
	chRunning := make(chan string, 4)
	fnEmit := func(szEvent string, anyData ...any) {
		if szEvent != "transfer.update" {
			return
		}
		info := anyData[0].(Transfer)
		mtxSeen.Lock()
		szBefore := mapState[info.M_szName]
		mapState[info.M_szName] = info.M_szState
		mtxSeen.Unlock()
		if info.M_szState == "running" && szBefore != "running" {
			chRunning <- info.M_szId
		}
	}
	svc := NewService("s", newPipeClient(t, szRemote), fnEmit, "u@h:22")
	pGate := &gateBackend{Backend: svc.be, chFirst: make(chan struct{}), chRelease: make(chan struct{})}
	svc.be = pGate
	mustWrite(t, filepath.Join(szLocal, "a.bin"), bytes.Repeat([]byte("0123456789abcdef"), 16*1024))
	mustWrite(t, filepath.Join(szLocal, "b.bin"), []byte("second"))
	chDone := make(chan error, 1)
	var slUploaded []string
	go func() {
		slOut, errUp := svc.UploadPaths([]string{filepath.Join(szLocal, "a.bin"), filepath.Join(szLocal, "b.bin")}, "")
		slUploaded = slOut
		chDone <- errUp
	}()
	szId := <-chRunning
	<-pGate.chFirst
	CancelTransfer(szId)
	close(pGate.chRelease)
	if errUp := <-chDone; errUp != nil {
		t.Fatalf("취소는 오류가 아니어야 함: %v", errUp)
	}
	mtxSeen.Lock()
	defer mtxSeen.Unlock()
	if mapState["a.bin"] != "canceled" || mapState["b.bin"] != "" || len(slUploaded) != 0 {
		t.Fatalf("상태: %v, 올린 것: %v", mapState, slUploaded)
	}
	noPartLeft(t, szRemote)
	if slEntries, _ := os.ReadDir(szRemote); len(slEntries) != 0 {
		t.Fatalf("서버에 남은 것이 없어야 함: %v", slEntries)
	}
	CancelTransfer(szId) // 끝난 전송은 아무 일도 없다
}

// 끌어 놓기 복사도 끊기면 임시 파일을 남기고, 다시 놓으면 이어 보낸다.
func TestCopyJobResumes(t *testing.T) {
	szLocal, szRemote := t.TempDir(), t.TempDir()
	bData := randomBytes(g_ciTestSize)
	mustWrite(t, filepath.Join(szLocal, "big.bin"), bData)
	svcL := NewLocalService("l", szLocal, nil)
	svcR := NewService("r", newPipeClient(t, szRemote), nil, "u@r:22")
	pBe := &breakBackend{Backend: svcR.be, i64Limit: g_ciTestBreak}
	svcR.be = pBe
	pLog := &askLog{mapReply: map[string]ResumeReply{
		G_cszAskResume: {Choice: G_cszReplyResume}, G_cszAskVerify: {Choice: G_cszReplySkip}}}
	svcR.SetResumeAsk(pLog.batch(false).fnAsk)
	fnCopy := func() CopyJob {
		pWatch := newJobWatcher()
		start, errStart := StartCopy(CopyRequest{Src: svcL, Paths: []string{filepath.Join(szLocal, "big.bin")}, Dst: svcR, DstDir: "", Overwrite: true, Emit: pWatch.emit})
		if errStart != nil || start.M_szJobId == "" {
			t.Fatalf("시작 실패: %+v %v", start, errStart)
		}
		return pWatch.wait(t)
	}
	if job := fnCopy(); job.M_szState != "error" {
		t.Fatalf("처음은 끊겨야 함: %+v", job)
	}
	if len(partsIn(t, szRemote)) != 1 {
		t.Fatal("끊기면 임시 파일이 남아야 함")
	}
	pBe.i64Limit = -1
	pBe.i64Written.Store(0)
	if job := fnCopy(); job.M_szState != "done" || job.M_i64Bytes != g_ciTestSize {
		t.Fatalf("이어 보내 끝나야 함: %+v", job)
	}
	mustEqualFile(t, filepath.Join(szRemote, "big.bin"), bData)
	noPartLeft(t, szRemote)
	if want := int64(g_ciTestSize - g_ciTestBreak + G_ci64ResumeTail); pBe.i64Written.Load() != want {
		t.Fatalf("이어 쓴 바이트 = %d, 기대 %d", pBe.i64Written.Load(), want)
	}
	if question := pLog.slAsked[0]; question.Multi {
		t.Fatalf("파일 하나짜리 복사는 Multi 가 아니어야 함: %+v", question)
	}
}

// "남은 파일에도 같게 적용"한 답은 같은 묶음에서 다시 묻지 않는다.
func TestBatchRemembersAnswer(t *testing.T) {
	pLog := &askLog{mapReply: map[string]ResumeReply{G_cszAskResume: {Choice: G_cszReplyFresh, All: true}, G_cszAskVerify: {Choice: G_cszReplySkip}}}
	pBatch := pLog.batch(true)
	for iTry := 0; iTry < 3; iTry++ {
		if pBatch.decide(G_cszAskResume, "a", 2, 1) != G_cszReplyFresh || pBatch.decide(G_cszAskVerify, "a", 2, 2) != G_cszReplySkip {
			t.Fatal("답이 달라짐")
		}
	}
	if pLog.kinds() != "resume,verify,verify,verify" {
		t.Fatalf("질문 = %q", pLog.kinds())
	}
	var pNone *transferBatch
	if pNone.decide(G_cszAskResume, "a", 2, 1) != G_cszReplyFresh || pNone.decide(G_cszAskVerify, "a", 2, 2) != G_cszReplySkip {
		t.Fatal("물을 곳이 없으면 새로 보내고 확인은 건너뛴다")
	}
}

// 서버 checksum: sha256sum·shasum 출력 해석, 한 번 실패하면 그 연결에서는 다시 실행하지 않는다.
func TestRemoteHash(t *testing.T) {
	szSum := strings.Repeat("ab", 32)
	for szOut, szWant := range map[string]string{
		szSum + "  /tmp/a.bin\n":          szSum,
		`\` + szSum + "  /tmp/a\\\\b.bin": szSum,
		strings.ToUpper(szSum) + " *x":    szSum,
		szSum:                             szSum,
		"sha256sum: command not found":    "",
		szSum[:60] + "  x":                "",
		szSum + "zz":                      "",
		"":                                "",
	} {
		if szGot := parseHashLine(szOut); szGot != szWant {
			t.Fatalf("parseHashLine(%q) = %q", szOut, szGot)
		}
	}
	var slCommands []string
	bFail := false
	pHash := &remoteHash{fnExec: func(szCommand string) ([]byte, error) {
		if strings.HasPrefix(szCommand, "printf '%s' ") {
			return []byte(g_cszQuoteProbe), nil // POSIX 셸: 인용한 글을 그대로 돌려준다
		}
		slCommands = append(slCommands, szCommand)
		if bFail {
			return nil, errors.New("exit status 127")
		}
		return []byte(szSum + "  x\n"), nil
	}}
	if szGot, bOk := pHash.sum("/data/it's.bin"); !bOk || szGot != szSum {
		t.Fatalf("sum = %q %v", szGot, bOk)
	}
	if !strings.Contains(slCommands[0], `sha256sum '/data/it'\''s.bin'`) || !strings.Contains(slCommands[0], "shasum -a 256") {
		t.Fatalf("명령: %s", slCommands[0])
	}
	if _, bOk := pHash.sum("relative.bin"); bOk || len(slCommands) != 1 {
		t.Fatal("절대 경로가 아니면 실행하지 않는다")
	}
	bFail = true
	if _, bOk := pHash.sum("/data/a.bin"); bOk {
		t.Fatal("실패하면 bOk=false")
	}
	bFail = false
	if _, bOk := pHash.sum("/data/a.bin"); bOk || len(slCommands) != 2 {
		t.Fatalf("한 번 실패한 연결에서는 다시 실행하지 않는다: %d번", len(slCommands))
	}
	var pNil *remoteHash
	if _, bOk := pNil.sum("/a"); bOk {
		t.Fatal("창구가 없으면 bOk=false")
	}
}

// 작은따옴표 인용이 통하지 않는 셸(cmd.exe·pwsh·fish)에는 인용이 필요한 이름을 넘기지 않는다 (KI-030).
func TestRemoteHashQuoteProbe(t *testing.T) {
	szSum := strings.Repeat("c", 64)
	for szShell, fnProbe := range map[string]func() ([]byte, error){
		"cmd":   func() ([]byte, error) { return []byte("'dt a\r\n"), nil },                                    // 작은따옴표가 글자 그대로 나온다
		"fish":  func() ([]byte, error) { return []byte(strings.Replace(g_cszQuoteProbe, `\\`, `\`, 1)), nil }, // 역슬래시 둘이 하나로
		"error": func() ([]byte, error) { return nil, errors.New("exit status 1") },
	} {
		var slCommands []string
		iProbes := 0
		pHash := &remoteHash{fnExec: func(szCommand string) ([]byte, error) {
			if strings.HasPrefix(szCommand, "printf '%s' ") {
				iProbes++
				return fnProbe()
			}
			slCommands = append(slCommands, szCommand)
			return []byte(szSum + "  x\n"), nil
		}}
		for _, szPath := range []string{"/d/a&calc.exe", "/d/it's", "/d/a b", "/d/$(id)", "/d/a;b", "/d/`x`", "/d/a|b", "/d/%PATH%"} {
			if _, bOk := pHash.sum(szPath); bOk {
				t.Errorf("%s: %q 를 넘겼다", szShell, szPath)
			}
			if _, bOk := pHash.sumMany([]string{"/d/plain", szPath}); bOk {
				t.Errorf("%s: sumMany 가 %q 를 넘겼다", szShell, szPath)
			}
		}
		if len(slCommands) != 0 {
			t.Errorf("%s: 명령이 나갔다: %v", szShell, slCommands)
		}
		if iProbes != 1 {
			t.Errorf("%s: 인용 확인은 연결마다 한 번이다: %d번", szShell, iProbes)
		}
		// 어느 셸에서도 한 낱말인 경로는 확인 없이 넘긴다 (한글 이름 포함)
		for _, szPlain := range []string{"/data/app-1.2_x/a.log", "/data/한글.txt", "/home/u@h/a+b:c"} {
			if szGot, bOk := pHash.sum(szPlain); !bOk || szGot != szSum {
				t.Errorf("%s: %q = %q %v", szShell, szPlain, szGot, bOk)
			}
		}
	}
	for szPath, bWant := range map[string]bool{"/a/b.c": true, "/a b": false, "/a'b": false, "/a\tb": false, "": false, "/a*": false, "/a\\b": false, "/a=b": false} {
		if bGot := shellPlainPath(szPath); bGot != bWant {
			t.Errorf("shellPlainPath(%q) = %v", szPath, bGot)
		}
	}
}

// 끌어 놓기 복사로 서버 → 이 PC 를 이어 받는다 (서버 파일을 중간부터 읽는 경로).
func TestCopyJobResumesDownload(t *testing.T) {
	szLocal, szRemote := t.TempDir(), t.TempDir()
	bData := randomBytes(g_ciTestSize)
	mustWrite(t, filepath.Join(szRemote, "big.bin"), bData)
	svcL := NewLocalService("l", szLocal, nil)
	svcR := NewService("r", newPipeClient(t, szRemote), nil, "u@r:22")
	pBe := &breakBackend{Backend: svcL.be, i64Limit: -1}
	svcL.be = pBe
	pLog := &askLog{mapReply: map[string]ResumeReply{
		G_cszAskResume: {Choice: G_cszReplyResume}, G_cszAskVerify: {Choice: G_cszReplyVerify}}}
	svcL.SetResumeAsk(pLog.batch(false).fnAsk)
	infoRemote, errStat := svcR.be.Stat("big.bin")
	if errStat != nil {
		t.Fatal(errStat)
	}
	szDst := filepath.Join(szLocal, "big.bin")
	mustWrite(t, resumePartPath(svcL.be, szDst, svcR.szFsKey, "big.bin", infoRemote), bData[:g_ciTestBreak])
	pWatch := newJobWatcher()
	start, errStart := StartCopy(CopyRequest{Src: svcR, Paths: []string{"big.bin"}, Dst: svcL, DstDir: szLocal, Overwrite: true, Emit: pWatch.emit})
	if errStart != nil || start.M_szJobId == "" {
		t.Fatalf("시작 실패: %+v %v", start, errStart)
	}
	if job := pWatch.wait(t); job.M_szState != "done" || job.M_i64Bytes != g_ciTestSize {
		t.Fatalf("이어 받아 끝나야 함: %+v", job)
	}
	mustEqualFile(t, szDst, bData)
	noPartLeft(t, szLocal)
	if want := int64(g_ciTestSize - g_ciTestBreak + G_ci64ResumeTail); pBe.i64Written.Load() != want {
		t.Fatalf("이어 쓴 바이트 = %d, 기대 %d", pBe.i64Written.Load(), want)
	}
	if pLog.kinds() != G_cszAskResume+","+G_cszAskVerify {
		t.Fatalf("질문 = %q", pLog.kinds())
	}
}

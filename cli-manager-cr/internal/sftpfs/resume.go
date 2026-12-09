package sftpfs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"

	"dariterm/internal/i18n"
)

// 이어 보내기 (spec/protocols.md §3 "이어 보내기", D176).
// 전송이 끊기면 임시 파일을 남기고, 같은 원본을 같은 곳에 다시 보낼 때 남은 데서부터 잇는다.
// 임시 이름의 8자리는 무작위가 아니라 원본(파일시스템·경로·크기·수정 시각)에서 만들어, 다음 전송이 같은 이름을 찾는다.

const (
	// G_ci64ResumeMin 보다 큰 임시 파일만 이어 보낸다. 이하이면 묻지 않고 지우고 처음부터 보낸다.
	G_ci64ResumeMin = 1 << 20
	// G_ci64ResumeTail 은 이어 보낼 때 임시 파일 끝에서 버리고 다시 쓰는 길이다. 이 구간이 원본과 같은지 먼저 본다.
	G_ci64ResumeTail = 10 * 1024
)

// 이어 보내기 질문의 종류와 답 (ui.request kind `resume`·`verify`, spec/ipc.md §3).
const (
	G_cszAskResume    = "resume" // 이어 보낼까, 지우고 새로 보낼까
	G_cszAskVerify    = "verify" // 서버에서 checksum 을 계산할 수 없다 — 다시 읽어 확인할까
	G_cszReplyResume  = "resume"
	G_cszReplyFresh   = "fresh"
	G_cszReplyVerify  = "verify"
	G_cszReplySkip    = "skip"
	G_cszPhaseVerify  = "verify"
	g_cszRemoteHashOk = "0123456789abcdef"
)

// ErrTransferCanceled 는 사용자가 전송 목록에서 전송을 취소했을 때의 오류다.
var ErrTransferCanceled = i18n.NewError("be.transfer.canceled")

// ErrResumeLater 는 이어 보내기 질문을 답 없이 닫았을 때의 오류다. 임시 파일은 남는다.
var ErrResumeLater = i18n.NewError("be.resume.later")

// ResumeQuestion 은 이어 보내기 도중 사용자에게 묻는 질문이다.
type ResumeQuestion struct {
	Kind      string // G_cszAskResume | G_cszAskVerify
	SessionId string
	Name      string
	// SrcSize 는 보내는 쪽(원본) 크기, DstSize 는 받는 쪽 임시 파일의 지금 크기다.
	SrcSize int64
	DstSize int64
	// Multi 는 같은 묶음에 다른 파일이 더 있을 수 있는지다 ("남은 파일에도 같게 적용" 을 보일지).
	Multi bool
}

// ResumeReply 는 질문의 답이다. Choice 가 비면 답 없이 닫은 것이다 (임시 파일을 남기고 그 파일을 멈춘다).
type ResumeReply struct {
	Choice string
	All    bool
}

// ResumeAskFunc 은 질문을 보이고 답을 기다린다.
type ResumeAskFunc func(question ResumeQuestion) ResumeReply

// transferBatch 는 한 번에 시작한 전송 묶음(올리기 한 번, 받기 한 번, 복사 작업 하나)의 이어 보내기 답을 기억한다.
type transferBatch struct {
	fnAsk     ResumeAskFunc
	fnNotify  func(szText string)
	szSession string
	bMulti    bool
	// fnGuard 는 이 PC 쪽 경로를 옮기기 직전에 본다(AI 연결의 보호 경로, D220). nil 이면 보지 않는다.
	fnGuard func(szLocalPath string) error
	// bStop 은 묶음의 남은 파일을 시작하지 않게 한다 (전송 취소).
	bStop atomic.Bool

	mtxData  sync.Mutex
	mapSaved map[string]string
}

// decide 는 "남은 파일에도 같게" 로 기억한 답이 있으면 그것을, 없으면 물어서 답을 돌려준다.
// 물을 곳이 없으면 이어 보내지 않고(새로 보냄), 다시 읽는 확인도 하지 않는다.
func (pBatch *transferBatch) decide(szKind string, szName string, i64Src int64, i64Dst int64) string {
	if pBatch == nil || pBatch.fnAsk == nil {
		if szKind == G_cszAskResume {
			return G_cszReplyFresh
		}
		return G_cszReplySkip
	}
	pBatch.mtxData.Lock()
	szSaved := pBatch.mapSaved[szKind]
	pBatch.mtxData.Unlock()
	if szSaved != "" {
		return szSaved
	}
	reply := pBatch.fnAsk(ResumeQuestion{Kind: szKind, SessionId: pBatch.szSession, Name: szName, SrcSize: i64Src, DstSize: i64Dst, Multi: pBatch.bMulti})
	if reply.All && reply.Choice != "" {
		pBatch.mtxData.Lock()
		if pBatch.mapSaved == nil {
			pBatch.mapSaved = map[string]string{}
		}
		pBatch.mapSaved[szKind] = reply.Choice
		pBatch.mtxData.Unlock()
	}
	return reply.Choice
}

func (pBatch *transferBatch) notify(szText string) {
	if pBatch != nil && pBatch.fnNotify != nil {
		pBatch.fnNotify(szText)
	}
}

// remoteHash 는 서버에서 SHA-256 을 계산한다 (같은 SSH 연결로 `sha256sum`·`shasum` 실행).
// 한 번 안 되면 그 연결에서는 다시 시도하지 않는다 (SFTP 전용 계정, Windows 서버, 장비 등).
type remoteHash struct {
	mtxData      sync.Mutex
	fnExec       func(szCommand string) ([]byte, error)
	bUnsupported bool
	// iQuote 는 이 서버의 셸이 작은따옴표 인용을 POSIX 처럼 다루는지다: 0 아직 모름 · 1 그렇다 · 2 아니다(cmd.exe·pwsh·fish 등).
	iQuote int
}

// g_cszQuoteProbe 는 셸의 작은따옴표 인용을 시험하는 글이다. POSIX 셸(sh·bash·zsh·dash·ksh)은 `printf '%s' '<인용한 글>'` 에
// 이 글을 그대로 돌려준다. cmd.exe(작은따옴표가 인용이 아님)·pwsh(`'` 를 `”` 로 씀)·fish(`\\` 가 `\` 로 줄어듦)는 다르게 답하거나 실패한다.
// 그런 셸에서 조각이 명령으로 읽혀도 해가 없게 골랐다(`&` 뒤는 cmd 의 주석 rem, 나머지는 없는 명령 이름).
const g_cszQuoteProbe = "dt a&rem b;c|d$(e)`f`\\g\\\\h'i\"j*?~#!%PATH%"

// shellQuote 는 POSIX 셸의 작은따옴표 인용이다.
func shellQuote(szText string) string {
	return "'" + strings.ReplaceAll(szText, "'", `'\''`) + "'"
}

// shellPlainPath 는 어느 셸에서도 한 낱말로 읽히는 경로인지 본다 (글자·숫자와 `/ . _ - : + @` 만).
// 이런 경로는 인용이 통하지 않는 셸에 넘겨도 명령으로 끼어들 글자가 없다.
func shellPlainPath(szPath string) bool {
	for _, ch := range szPath {
		if !unicode.IsLetter(ch) && !unicode.IsDigit(ch) && !strings.ContainsRune("/._-:+@", ch) {
			return false
		}
	}
	return szPath != ""
}

// canPass 는 szPath 를 서버 명령의 인자로 넘겨도 되는지 본다 (KI-030, red team 2026-12-09).
// 파일 이름은 남이 지을 수 있으므로, 인용이 필요한 이름은 그 서버의 셸이 POSIX 인용을 지키는 것을 확인한 뒤에만 넘긴다.
// 확인은 연결마다 한 번 한다. 넘길 수 없으면 호출자가 SFTP 로 읽어 계산한다.
func (pHash *remoteHash) canPass(szPath string) bool {
	if !strings.HasPrefix(szPath, "/") || strings.ContainsAny(szPath, "\r\n\x00") {
		return false // 절대 경로만(옵션으로 읽히지 않게), 줄바꿈이 든 이름은 다루지 않는다
	}
	if shellPlainPath(szPath) {
		return true
	}
	pHash.mtxData.Lock()
	fnExec, iQuote := pHash.fnExec, pHash.iQuote
	pHash.mtxData.Unlock()
	if iQuote == 0 && fnExec != nil {
		iQuote = 2
		if bOut, errExec := fnExec("printf '%s' " + shellQuote(g_cszQuoteProbe)); errExec == nil && string(bOut) == g_cszQuoteProbe {
			iQuote = 1
		}
		pHash.mtxData.Lock()
		pHash.iQuote = iQuote
		pHash.mtxData.Unlock()
	}
	return iQuote == 1
}

// sum 은 szPath 의 SHA-256(16진 소문자)을 돌려준다. 계산할 수 없으면 bOk=false.
func (pHash *remoteHash) sum(szPath string) (string, bool) {
	if pHash == nil {
		return "", false
	}
	pHash.mtxData.Lock()
	fnExec, bUnsupported := pHash.fnExec, pHash.bUnsupported
	pHash.mtxData.Unlock()
	if fnExec == nil || bUnsupported || !pHash.canPass(szPath) {
		return "", false
	}
	szArg := shellQuote(szPath)
	bOut, errExec := fnExec("sha256sum " + szArg + " 2>/dev/null || shasum -a 256 " + szArg + " 2>/dev/null")
	szSum := parseHashLine(string(bOut))
	if errExec != nil || szSum == "" {
		pHash.mtxData.Lock()
		pHash.bUnsupported = true
		pHash.mtxData.Unlock()
		return "", false
	}
	return szSum, true
}

// parseHashLine 은 `<64자리 16진>  <이름>` 줄에서 해시를 꺼낸다. 이름에 특수 문자가 있으면 줄이 `\` 로 시작한다.
func parseHashLine(szOut string) string {
	szLine := strings.TrimPrefix(strings.TrimSpace(szOut), `\`)
	if len(szLine) < sha256.Size*2 {
		return ""
	}
	szSum := strings.ToLower(szLine[:sha256.Size*2])
	if strings.Trim(szSum, g_cszRemoteHashOk) != "" {
		return ""
	}
	if szRest := szLine[sha256.Size*2:]; szRest != "" && szRest[0] != ' ' && szRest[0] != '\t' {
		return ""
	}
	return szSum
}

// resumePartPath 는 원본에서 정해지는 임시 파일 경로다: "<대상 이름>.dtpart-<8자리 16진>".
// 원본의 경로·크기·수정 시각이 같으면 같은 이름이고, 원본이 바뀌면 다른 이름이라 예전 임시 파일에 잇지 않는다.
func resumePartPath(be Backend, szPath string, szSrcKey string, szSrc string, infoSrc fs.FileInfo) string {
	bSum := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%d\x00%d", szSrcKey, szSrc, infoSrc.Size(), infoSrc.ModTime().UnixNano())))
	return be.Join(be.Dir(szPath), fmt.Sprintf("%s%s%x", partStem(be, szPath), G_cszPartMark, bSum[:4]))
}

// 같은 임시 파일을 두 전송이 함께 쓰지 않게 한다 (같은 원본을 같은 곳에 동시에 보내는 경우 — 뒤의 것은 무작위 이름으로 보낸다).
var (
	g_mtxPartBusy sync.Mutex
	g_mapPartBusy = map[string]bool{}
)

func lockPart(szKey string) bool {
	g_mtxPartBusy.Lock()
	defer g_mtxPartBusy.Unlock()
	if g_mapPartBusy[szKey] {
		return false
	}
	g_mapPartBusy[szKey] = true
	return true
}

func unlockPart(szKey string) {
	g_mtxPartBusy.Lock()
	defer g_mtxPartBusy.Unlock()
	delete(g_mapPartBusy, szKey)
}

// resumeCopy 는 파일 하나를 임시 이름에 쓰고 대상 이름으로 바꾸는 전송이다. 남은 임시 파일이 있으면 이어 쓴다.
type resumeCopy struct {
	srcBe    Backend
	szSrc    string
	szSrcKey string
	dstBe    Backend
	szDst    string
	szDstKey string
	pBatch   *transferBatch
	// errCanceled 는 사용자가 취소했을 때 fnCopy 가 돌려주는 오류다. 이 오류로 끝나면 임시 파일을 지운다.
	errCanceled error
	fnCanceled  func() bool
	// fnCopy 는 src 를 dst 로 옮기며 진행을 세고 취소를 본다.
	fnCopy func(dst io.Writer, src io.Reader) error
	// fnSkip 은 이어 보내며 건너뛴 바이트(이미 가 있는 양)를 진행에 반영한다.
	fnSkip func(i64Bytes int64)
	// fnPhase 는 확인 단계의 시작(G_cszPhaseVerify)과 끝("")을 알린다.
	fnPhase func(szPhase string)
}

// run 은 전송을 한다. 실패했을 때 임시 파일은: 취소·checksum 다름·크기 다름이면 지우고, 그 밖(끊김 등)이면 남긴다.
//
// writeReplace 처럼 다음 경우는 대상 이름에 바로 쓴다 (이어 보내기 없음):
// 대상이 일반 파일이 아니다 · 기존 파일에 쓰기 권한이 없다 · 임시 파일을 만들 수 없다 · 소유자·권한을 맞출 수 없다.
func (rc resumeCopy) run() error {
	infoSrc, errSrc := rc.srcBe.Stat(rc.szSrc)
	if errSrc != nil {
		return errSrc
	}
	infoOld, errOld := rc.dstBe.Lstat(rc.szDst)
	bExists := errOld == nil
	if bExists && (!infoOld.Mode().IsRegular() || infoOld.Mode().Perm()&0o200 == 0) {
		return rc.direct()
	}
	szPart := resumePartPath(rc.dstBe, rc.szDst, rc.szSrcKey, rc.szSrc, infoSrc)
	szBusyKey := rc.szDstKey + "\x00" + szPart
	if !lockPart(szBusyKey) {
		return writeReplace(rc.dstBe, rc.szDst, rc.copyAll)
	}
	defer unlockPart(szBusyKey)

	i64Off, errPlan := rc.planResume(szPart, infoSrc)
	if errPlan != nil {
		return errPlan
	}
	var dst io.WriteCloser
	if i64Off > 0 {
		dstAt, errAt := rc.dstBe.OpenWriteAt(szPart, i64Off)
		if errAt != nil {
			return errAt
		}
		dst = dstAt
	} else {
		dstNew, errCreate := rc.dstBe.OpenWrite(szPart)
		if errCreate != nil {
			return rc.direct()
		}
		if bExists && !matchOld(rc.dstBe, szPart, infoOld) {
			_ = dstNew.Close()
			_ = rc.dstBe.RemoveFile(szPart)
			return rc.direct()
		}
		dst = dstNew
	}
	src, errOpen := rc.srcBe.OpenReadAt(rc.szSrc, i64Off)
	if errOpen != nil {
		_ = dst.Close()
		rc.dropSmall(szPart)
		return errOpen
	}
	if i64Off > 0 && rc.fnSkip != nil {
		rc.fnSkip(i64Off)
	}
	errWrite := rc.fnCopy(dst, src)
	_ = src.Close()
	if errClose := dst.Close(); errWrite == nil {
		errWrite = errClose
	}
	if errWrite != nil {
		if rc.isCanceled(errWrite) {
			_ = rc.dstBe.RemoveFile(szPart)
		} else {
			rc.dropSmall(szPart)
		}
		return errWrite
	}
	if i64Off > 0 {
		if errVerify := rc.verify(szPart, infoSrc); errVerify != nil {
			if rc.isCanceled(errVerify) {
				_ = rc.dstBe.RemoveFile(szPart)
			}
			return errVerify
		}
	}
	if errSwap := rc.dstBe.Replace(szPart, rc.szDst); errSwap != nil {
		// 기존 파일이 사라진 채 실패했으면(덮어쓰는 이름 바꾸기가 없는 서버) 임시 파일이 하나 남은 사본이므로 지우지 않는다.
		_, errNow := rc.dstBe.Lstat(rc.szDst)
		if !(bExists && errors.Is(errNow, os.ErrNotExist)) {
			_ = rc.dstBe.RemoveFile(szPart)
		}
		return errSwap
	}
	return nil
}

func (rc resumeCopy) isCanceled(errRun error) bool {
	return (rc.errCanceled != nil && errors.Is(errRun, rc.errCanceled)) || (rc.fnCanceled != nil && rc.fnCanceled())
}

// copyAll 은 원본을 처음부터 w 로 옮긴다.
func (rc resumeCopy) copyAll(w io.Writer) error {
	src, errOpen := rc.srcBe.OpenRead(rc.szSrc)
	if errOpen != nil {
		return errOpen
	}
	defer src.Close()
	return rc.fnCopy(w, src)
}

func (rc resumeCopy) direct() error { return writeDirect(rc.dstBe, rc.szDst, rc.copyAll) }

// dropSmall 은 이어 보낼 만큼 크지 않은 임시 파일을 지운다 (연결이 끊겼으면 지우지 못하고 남는다 — 다음 전송이 지운다).
func (rc resumeCopy) dropSmall(szPart string) {
	if infoPart, errPart := rc.dstBe.Lstat(szPart); errPart == nil && infoPart.Size() <= G_ci64ResumeMin {
		_ = rc.dstBe.RemoveFile(szPart)
	}
}

// planResume 은 남은 임시 파일을 보고 어디서부터 쓸지 정한다. 0 이면 처음부터 (임시 파일이 있었으면 지운 뒤).
func (rc resumeCopy) planResume(szPart string, infoSrc fs.FileInfo) (int64, error) {
	infoPart, errPart := rc.dstBe.Lstat(szPart)
	if errPart != nil {
		return 0, nil
	}
	i64Have := infoPart.Size()
	if !infoPart.Mode().IsRegular() || i64Have <= G_ci64ResumeMin || i64Have > infoSrc.Size() {
		_ = rc.dstBe.RemoveFile(szPart)
		return 0, nil
	}
	szName := rc.dstBe.Base(rc.szDst)
	switch rc.pBatch.decide(G_cszAskResume, szName, infoSrc.Size(), i64Have) {
	case G_cszReplyResume:
		i64Off := i64Have - G_ci64ResumeTail
		bSame, errTail := sameRange(rc.srcBe, rc.szSrc, rc.dstBe, szPart, i64Off, G_ci64ResumeTail)
		if errTail != nil {
			return 0, errTail
		}
		if !bSame {
			rc.pBatch.notify(i18n.T("be.resume.tailDiff", "name", szName))
			_ = rc.dstBe.RemoveFile(szPart)
			return 0, nil
		}
		return i64Off, nil
	case G_cszReplyFresh:
		_ = rc.dstBe.RemoveFile(szPart)
		return 0, nil
	default:
		return 0, ErrResumeLater
	}
}

// verify 는 이어 보낸 임시 파일이 원본과 같은지 본다: 크기 → checksum(SHA-256).
// 크기나 checksum 이 다르면 임시 파일을 지우고 오류. 서버에서 계산할 수 없으면 묻고, 답에 따라 다시 읽어 계산하거나 확인 없이 끝낸다.
func (rc resumeCopy) verify(szPart string, infoSrc fs.FileInfo) error {
	if rc.fnPhase != nil {
		rc.fnPhase(G_cszPhaseVerify)
		defer rc.fnPhase("")
	}
	infoPart, errPart := rc.dstBe.Lstat(szPart)
	if errPart != nil {
		return errPart
	}
	szName := rc.dstBe.Base(rc.szDst)
	if infoPart.Size() != infoSrc.Size() {
		_ = rc.dstBe.RemoveFile(szPart)
		return i18n.Errorf("be.resume.sizeDiff", nil, "name", szName, "src", infoSrc.Size(), "dst", infoPart.Size())
	}
	szSrcSum, bSrc, errSrcSum := rc.quickSum(rc.srcBe, rc.szSrc)
	if errSrcSum != nil {
		return errSrcSum
	}
	szDstSum, bDst, errDstSum := rc.quickSum(rc.dstBe, szPart)
	if errDstSum != nil {
		return errDstSum
	}
	if !bSrc || !bDst {
		switch rc.pBatch.decide(G_cszAskVerify, szName, infoSrc.Size(), infoPart.Size()) {
		case G_cszReplyVerify:
		case G_cszReplySkip:
			return nil
		default:
			return ErrResumeLater
		}
		if !bSrc {
			if szSrcSum, errSrcSum = rc.readSum(rc.srcBe, rc.szSrc); errSrcSum != nil {
				return errSrcSum
			}
		}
		if !bDst {
			if szDstSum, errDstSum = rc.readSum(rc.dstBe, szPart); errDstSum != nil {
				return errDstSum
			}
		}
	}
	if szSrcSum != szDstSum {
		_ = rc.dstBe.RemoveFile(szPart)
		return i18n.Errorf("be.resume.hashDiff", nil, "name", szName)
	}
	return nil
}

// quickSum 은 다시 내려받지 않고 구할 수 있는 checksum 이다: 이 PC 파일은 읽어서, 서버 파일은 서버에서 계산한다.
func (rc resumeCopy) quickSum(be Backend, szPath string) (string, bool, error) {
	if be.IsLocal() {
		szSum, errSum := rc.readSum(be, szPath)
		return szSum, errSum == nil, errSum
	}
	if hasher, bHas := be.(interface{ remoteSum(string) (string, bool) }); bHas {
		szSum, bOk := hasher.remoteSum(szPath)
		return szSum, bOk, nil
	}
	return "", false, nil
}

// readSum 은 파일을 끝까지 읽어 SHA-256 을 계산한다 (서버 파일이면 SFTP 로 다시 읽는다).
func (rc resumeCopy) readSum(be Backend, szPath string) (string, error) {
	src, errOpen := be.OpenRead(szPath)
	if errOpen != nil {
		return "", errOpen
	}
	defer src.Close()
	hashSum := sha256.New()
	bBuf := make([]byte, 256*1024)
	for {
		if rc.fnCanceled != nil && rc.fnCanceled() {
			return "", rc.errCanceled
		}
		nRead, errRead := src.Read(bBuf)
		hashSum.Write(bBuf[:nRead])
		if errRead == io.EOF {
			return hex.EncodeToString(hashSum.Sum(nil)), nil
		}
		if errRead != nil {
			return "", errRead
		}
	}
}

func (be sftpBackend) remoteSum(szPath string) (string, bool) { return be.pHash.sum(szPath) }

// sameRange 는 두 파일의 [i64Off, i64Off+i64Len) 구간이 같은지 본다.
func sameRange(beA Backend, szA string, beB Backend, szB string, i64Off int64, i64Len int64) (bool, error) {
	bA, errA := readRange(beA, szA, i64Off, i64Len)
	if errA != nil {
		return false, errA
	}
	bB, errB := readRange(beB, szB, i64Off, i64Len)
	if errB != nil {
		return false, errB
	}
	return bytes.Equal(bA, bB), nil
}

// readRange 는 파일의 i64Off 부터 i64Len 바이트를 읽는다. 파일이 그보다 짧으면 읽은 만큼만.
func readRange(be Backend, szPath string, i64Off int64, i64Len int64) ([]byte, error) {
	src, errOpen := be.OpenReadAt(szPath, i64Off)
	if errOpen != nil {
		return nil, errOpen
	}
	defer src.Close()
	return io.ReadAll(io.LimitReader(src, i64Len))
}

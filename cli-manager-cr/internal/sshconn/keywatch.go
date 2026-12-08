package sshconn

import (
	"io"
	"sync"

	"dariterm/internal/i18n"

	"golang.org/x/crypto/ssh"
)

// SSH 키 로그인이 안 돼 비밀번호로 넘어가는 까닭 (protocols.md §2.2 "키에서 비밀번호로 넘어갈 때", D177).
//
// x/crypto/ssh 는 키마다 먼저 서버에 "이 키를 받느냐"고 묻고(publickey 질의), 서버가 받는다고 답할 때만 서명한다.
// 그래서 서명기를 감싸 서명이 불렸는지 보면 "서버가 키를 거부했다(= 서버에 공개 키가 등록되지 않았다)"를 알 수 있다.

// 까닭의 종류.
const (
	g_cszKeyReasonRejected   = "rejected"   // 키를 보냈지만 서버가 받지 않음 — 공개 키 미등록
	g_cszKeyReasonNotAllowed = "notAllowed" // 서버가 키 방식(publickey)을 받지 않음
	g_cszKeyReasonMissing    = "missing"    // 키 로그인을 하려 했지만 쓸 키가 없음
	g_cszKeyReasonUnreadable = "unreadable" // 개인 키를 읽지 못함
	g_cszKeyReasonPartial    = "partial"    // 서버가 키를 받고도 비밀번호를 더 요구함
)

// keyWatch 는 한 접속에서 키 로그인이 어떻게 됐는지 기록한다.
type keyWatch struct {
	mtxData sync.Mutex
	// bExpect 는 키 로그인을 하려던 접속인지다 (계정에 개인 키가 있거나 인증 방식이 key·agent).
	bExpect bool
	// bSource 는 꺼낼 키가 있었는지다 (계정의 개인 키, 또는 key·agent 방식일 때 에이전트).
	bSource bool
	// bTried 는 서버가 키 방식을 받아 키를 꺼냈는지, iOffered 는 꺼낸 키 수다.
	bTried   bool
	iOffered int
	// szUnreadable 은 개인 키를 읽지 못한 까닭이다.
	szUnreadable string
	// bAccepted 는 서버가 키를 받아 서명을 요청했는지다.
	bAccepted bool
	bNoticed  bool
	// slOffered 는 서버에 보낸 공개 키다(같은 키는 한 번). 거부 안내·로그인 뒤 원인 진단에 쓴다 (D216).
	slOffered []ssh.PublicKey
}

func newKeyWatch(tgt *Target, bAgent bool) *keyWatch {
	bAgentUsed := bAgent && (tgt.AuthType == "key" || tgt.AuthType == "agent")
	return &keyWatch{
		bExpect: len(tgt.PrivateKey) > 0 || tgt.AuthType == "key" || bAgentUsed,
		bSource: len(tgt.PrivateKey) > 0 || bAgentUsed,
	}
}

// signers 는 키를 꺼내는 함수를 감싸 꺼낸 키 수를 세고, 서명기를 감싼다.
func (pWatch *keyWatch) signers(fnLoad func() ([]ssh.Signer, error)) func() ([]ssh.Signer, error) {
	return func() ([]ssh.Signer, error) {
		slSigners, errLoad := fnLoad()
		pWatch.mtxData.Lock()
		pWatch.bTried = true
		pWatch.iOffered += len(slSigners)
		for _, signer := range slSigners {
			pWatch.addOfferedLocked(signer.PublicKey())
		}
		pWatch.mtxData.Unlock()
		slWatched := make([]ssh.Signer, len(slSigners))
		for iIdx, signer := range slSigners {
			slWatched[iIdx] = pWatch.wrap(signer)
		}
		return slWatched, errLoad
	}
}

// addOfferedLocked 는 보낸 공개 키를 남긴다(같은 키는 한 번). mtxData 를 잡은 채로 부른다.
func (pWatch *keyWatch) addOfferedLocked(pub ssh.PublicKey) {
	if pub == nil {
		return
	}
	szFp := ssh.FingerprintSHA256(pub)
	for _, prev := range pWatch.slOffered {
		if ssh.FingerprintSHA256(prev) == szFp {
			return
		}
	}
	pWatch.slOffered = append(pWatch.slOffered, pub)
}

// rejectedKeys 는 서버가 받지 않은 키들이다 — 까닭이 "거부"일 때만, 아니면 nil (로그인 뒤 원인 진단용, D216).
func (pWatch *keyWatch) rejectedKeys() []ssh.PublicKey {
	if pWatch.kind() != g_cszKeyReasonRejected {
		return nil
	}
	pWatch.mtxData.Lock()
	defer pWatch.mtxData.Unlock()
	return append([]ssh.PublicKey(nil), pWatch.slOffered...)
}

// unreadable 은 개인 키를 읽지 못했음을 남긴다.
func (pWatch *keyWatch) unreadable(errParse error) {
	pWatch.mtxData.Lock()
	defer pWatch.mtxData.Unlock()
	pWatch.szUnreadable = errParse.Error()
}

func (pWatch *keyWatch) accepted() {
	pWatch.mtxData.Lock()
	defer pWatch.mtxData.Unlock()
	pWatch.bAccepted = true
}

// kind 는 지금까지의 기록으로 본 까닭이다. 키 로그인을 하려던 접속이 아니면 빈 값.
func (pWatch *keyWatch) kind() string {
	if pWatch == nil {
		return ""
	}
	pWatch.mtxData.Lock()
	defer pWatch.mtxData.Unlock()
	switch {
	case !pWatch.bExpect:
		return ""
	case pWatch.bAccepted:
		return g_cszKeyReasonPartial
	case pWatch.szUnreadable != "" && pWatch.iOffered == 0:
		return g_cszKeyReasonUnreadable
	case !pWatch.bSource:
		return g_cszKeyReasonMissing
	case !pWatch.bTried:
		return g_cszKeyReasonNotAllowed
	case pWatch.iOffered == 0:
		return g_cszKeyReasonMissing
	default:
		return g_cszKeyReasonRejected
	}
}

// reason 은 비밀번호 창·터미널에 보일 안내 문구다. 키 로그인을 하려던 접속이 아니면 빈 값.
func (pWatch *keyWatch) reason() string {
	switch pWatch.kind() {
	case g_cszKeyReasonRejected:
		pWatch.mtxData.Lock()
		szKeys := DescribeKeys(pWatch.slOffered)
		pWatch.mtxData.Unlock()
		return i18n.T("be.ssh.keyRejected", "keys", szKeys)
	case g_cszKeyReasonNotAllowed:
		return i18n.T("be.ssh.keyNotAllowed")
	case g_cszKeyReasonMissing:
		return i18n.T("be.ssh.keyMissing")
	case g_cszKeyReasonUnreadable:
		pWatch.mtxData.Lock()
		szWhy := pWatch.szUnreadable
		pWatch.mtxData.Unlock()
		return i18n.T("be.ssh.keyUnreadable", "error", szWhy)
	case g_cszKeyReasonPartial:
		return i18n.T("be.ssh.keyPartial")
	}
	return ""
}

// noticeOnce 는 까닭을 터미널에 한 번만 보낸다 (저장된 비밀번호로 넘어가 창이 뜨지 않는 경우도 남도록).
func (pWatch *keyWatch) noticeOnce(szTitle string, notice func(string)) string {
	szReason := pWatch.reason()
	if szReason == "" || notice == nil {
		return szReason
	}
	pWatch.mtxData.Lock()
	bFirst := !pWatch.bNoticed
	pWatch.bNoticed = true
	pWatch.mtxData.Unlock()
	if bFirst {
		notice(i18n.T("be.ssh.keyFallback", "name", szTitle, "reason", szReason))
	}
	return szReason
}

// wrap 은 서명을 감지하는 서명기다. x/crypto 가 쓰는 서명 방식 선택(MultiAlgorithmSigner·AlgorithmSigner)을 그대로 살린다 —
// 잃으면 RSA 키가 SHA-1(ssh-rsa)로만 서명해 요즘 서버에서 거부된다.
func (pWatch *keyWatch) wrap(signer ssh.Signer) ssh.Signer {
	switch s := signer.(type) {
	case ssh.MultiAlgorithmSigner:
		return &watchedMultiSigner{watchedAlgorithmSigner{watchedSigner{s, pWatch}, s}, s}
	case ssh.AlgorithmSigner:
		return &watchedAlgorithmSigner{watchedSigner{s, pWatch}, s}
	default:
		return &watchedSigner{signer, pWatch}
	}
}

type watchedSigner struct {
	ssh.Signer
	pWatch *keyWatch
}

func (pSigner *watchedSigner) Sign(rand io.Reader, bData []byte) (*ssh.Signature, error) {
	pSigner.pWatch.accepted()
	return pSigner.Signer.Sign(rand, bData)
}

type watchedAlgorithmSigner struct {
	watchedSigner
	algorithm ssh.AlgorithmSigner
}

func (pSigner *watchedAlgorithmSigner) SignWithAlgorithm(rand io.Reader, bData []byte, szAlgorithm string) (*ssh.Signature, error) {
	pSigner.pWatch.accepted()
	return pSigner.algorithm.SignWithAlgorithm(rand, bData, szAlgorithm)
}

type watchedMultiSigner struct {
	watchedAlgorithmSigner
	multi ssh.MultiAlgorithmSigner
}

func (pSigner *watchedMultiSigner) Algorithms() []string { return pSigner.multi.Algorithms() }

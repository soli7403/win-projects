package sshconn

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"encoding/pem"
	"errors"
	"net"
	"strings"
	"sync"
	"testing"

	"dariterm/internal/i18n"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// SSH 키 로그인이 안 돼 비밀번호로 넘어갈 때 까닭을 비밀번호 창에 알린다 (D177, protocols.md §2.2).

// keyServer 는 키·비밀번호 인증을 고를 수 있는 시험 서버다.
type keyServer struct {
	mtxData     sync.Mutex
	allowed     []ssh.PublicKey // 받는 공개 키 (nil 이면 키 방식 자체를 받지 않음)
	bNoKey      bool            // 키 방식을 아예 받지 않는다
	bPartial    bool            // 키를 받고도 비밀번호를 더 요구한 뒤에 통과
	slAlgos     []string        // 서명에 쓰인 방식
	iKeyQueries int
}

func (pSrv *keyServer) start(t *testing.T) int {
	t.Helper()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	hostSigner, _ := ssh.NewSignerFromKey(priv)
	passwordCb := func(c ssh.ConnMetadata, pw []byte) (*ssh.Permissions, error) {
		if c.User() == g_szUser && string(pw) == g_szPass {
			return nil, nil
		}
		return nil, errors.New("denied")
	}
	cfg := &ssh.ServerConfig{PasswordCallback: passwordCb}
	if !pSrv.bNoKey {
		cfg.PublicKeyCallback = func(c ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			pSrv.mtxData.Lock()
			pSrv.iKeyQueries++
			pSrv.mtxData.Unlock()
			for _, allowed := range pSrv.allowed {
				if bytes.Equal(allowed.Marshal(), key.Marshal()) {
					if pSrv.bPartial {
						return nil, &ssh.PartialSuccessError{Next: ssh.ServerAuthCallbacks{PasswordCallback: passwordCb}}
					}
					return nil, nil
				}
			}
			return nil, errors.New("unknown key")
		}
	}
	cfg.AddHostKey(hostSigner)
	ln, errListen := net.Listen("tcp", "127.0.0.1:0")
	if errListen != nil {
		t.Fatal(errListen)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, errAccept := ln.Accept()
			if errAccept != nil {
				return
			}
			go serveConn(c, cfg)
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

// newEd25519 는 OpenSSH 형식 개인 키와 공개 키를 만든다.
func newEd25519(t *testing.T) ([]byte, ssh.PublicKey) {
	t.Helper()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	block, errMarshal := ssh.MarshalPrivateKey(priv, "")
	if errMarshal != nil {
		t.Fatal(errMarshal)
	}
	signer, _ := ssh.NewSignerFromKey(priv)
	return pem.EncodeToMemory(block), signer.PublicKey()
}

// connectKey 는 tgt 로 접속하고 받은 안내 줄과 비밀번호 창의 까닭들을 돌려준다.
func connectKey(t *testing.T, tgt *Target) (*Conn, error, []string, *fakePrompt) {
	t.Helper()
	prev := g_fnAvailableAgents
	g_fnAvailableAgents = func() []agent.ExtendedAgent { return nil } // 이 PC 의 에이전트를 쓰지 않는다
	t.Cleanup(func() { g_fnAvailableAgents = prev })
	var mtxNotice sync.Mutex
	var slNotices []string
	prompt := &fakePrompt{password: g_szPass, approve: true}
	conn, errConnect := Connect(tgt, &memStore{m: map[string]string{}}, prompt, func(szLine string) {
		mtxNotice.Lock()
		defer mtxNotice.Unlock()
		slNotices = append(slNotices, szLine)
	})
	if conn != nil {
		t.Cleanup(func() { _ = conn.Close() })
	}
	return conn, errConnect, slNotices, prompt
}

func keyTarget(iPort int, bKey []byte, szAuth string) *Target {
	return &Target{Title: "web-1", Host: "127.0.0.1", Port: iPort, Username: g_szUser, AuthType: szAuth, PrivateKey: bKey}
}

func onlyReason(t *testing.T, prompt *fakePrompt, szWant string) {
	t.Helper()
	if len(prompt.reasons) != 1 || prompt.reasons[0] != szWant {
		t.Fatalf("비밀번호 창의 까닭 = %q, 기대 %q", prompt.reasons, szWant)
	}
}

// 키를 보냈는데 서버가 받지 않음(공개 키 미등록) → 비밀번호 창에 "키 로그인 실패 + 제목 표시줄 우클릭으로 등록" 안내.
func TestKeyRejectedReasonInPasswordDialog(t *testing.T) {
	bKey, pub := newEd25519(t)
	_, other := newEd25519(t)
	pSrv := &keyServer{allowed: []ssh.PublicKey{other}}
	conn, errConnect, slNotices, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
	if errConnect != nil {
		t.Fatal(errConnect)
	}
	onlyReason(t, prompt, i18n.T("be.ssh.keyRejected", "keys", DescribeKey(pub)))
	if !strings.Contains(prompt.reasons[0], "공개 키를 이 서버에 등록") || !strings.Contains(prompt.reasons[0], "제목 표시줄") {
		t.Fatalf("등록 방법(제목 표시줄 우클릭)이 있어야 함: %s", prompt.reasons[0])
	}
	// 보낸 키(종류·지문)를 알리고, 로그인 뒤 진단할 수 있게 거부된 키를 연결에 남긴다 (D216).
	if !strings.Contains(prompt.reasons[0], "ED25519 "+ssh.FingerprintSHA256(pub)) {
		t.Fatalf("보낸 키의 종류·지문이 있어야 함: %s", prompt.reasons[0])
	}
	if len(conn.RejectedKeys) != 1 || ssh.FingerprintSHA256(conn.RejectedKeys[0]) != ssh.FingerprintSHA256(pub) {
		t.Fatalf("거부된 키 = %v", conn.RejectedKeys)
	}
	if pSrv.iKeyQueries == 0 {
		t.Fatal("키를 서버에 보내지 않았음")
	}
	for _, szLine := range slNotices {
		if strings.Contains(szLine, prompt.reasons[0]) {
			t.Fatalf("창이 뜨면 터미널에는 같은 안내를 내지 않는다: %q", slNotices)
		}
	}
}

// 인증 방식이 password 라도 계정에 키가 있으면 키를 먼저 쓰므로 같은 안내가 나온다.
func TestKeyRejectedWithPasswordAuthType(t *testing.T) {
	bKey, pub := newEd25519(t)
	pSrv := &keyServer{}
	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "password"))
	if errConnect != nil {
		t.Fatal(errConnect)
	}
	onlyReason(t, prompt, i18n.T("be.ssh.keyRejected", "keys", DescribeKey(pub)))
}

// 서버가 키 방식을 받지 않음 → 등록 안내 없이 "이 서버는 키 로그인을 받지 않습니다".
func TestKeyNotAllowedReason(t *testing.T) {
	bKey, _ := newEd25519(t)
	pSrv := &keyServer{bNoKey: true}
	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
	if errConnect != nil {
		t.Fatal(errConnect)
	}
	onlyReason(t, prompt, i18n.T("be.ssh.keyNotAllowed"))
}

// 인증 방식이 key 인데 쓸 키가 없음(계정에 키 없음, 에이전트 없음).
func TestKeyMissingReason(t *testing.T) {
	pSrv := &keyServer{}
	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), nil, "key"))
	if errConnect != nil {
		t.Fatal(errConnect)
	}
	onlyReason(t, prompt, i18n.T("be.ssh.keyMissing"))
}

// 개인 키를 읽지 못함 → 까닭에 읽지 못한 이유가 붙는다.
func TestKeyUnreadableReason(t *testing.T) {
	pSrv := &keyServer{}
	_, errConnect, slNotices, prompt := connectKey(t, keyTarget(pSrv.start(t), []byte("not a key"), "key"))
	if errConnect != nil {
		t.Fatal(errConnect)
	}
	if len(prompt.reasons) != 1 || !strings.HasPrefix(prompt.reasons[0], strings.SplitN(i18n.T("be.ssh.keyUnreadable", "error", ""), ":", 2)[0]) {
		t.Fatalf("까닭 = %q", prompt.reasons)
	}
	if len(slNotices) == 0 {
		t.Fatal("키를 읽지 못한 안내(기존)가 터미널에 있어야 함")
	}
}

// 키를 받고도 비밀번호를 더 요구하는 서버 → "키는 확인됐다"고 알린다(실패라고 하지 않는다).
func TestKeyPartialReason(t *testing.T) {
	bKey, pub := newEd25519(t)
	pSrv := &keyServer{allowed: []ssh.PublicKey{pub}, bPartial: true}
	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
	if errConnect != nil {
		t.Fatal(errConnect)
	}
	onlyReason(t, prompt, i18n.T("be.ssh.keyPartial"))
}

// 키를 받으면 비밀번호를 묻지 않는다.
func TestKeyAcceptedNoQuestion(t *testing.T) {
	bKey, pub := newEd25519(t)
	pSrv := &keyServer{allowed: []ssh.PublicKey{pub}}
	conn, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
	if errConnect != nil || prompt.asked != 0 {
		t.Fatalf("키로 바로 들어가야 함: %v, 물은 횟수 %d", errConnect, prompt.asked)
	}
	if conn.RejectedKeys != nil || conn.DiagnoseRejectedKeys() != "" {
		t.Fatalf("키로 들어오면 진단하지 않는다: %v", conn.RejectedKeys)
	}
}

// 키 로그인을 하려던 접속이 아니면(비밀번호 방식, 키 없음) 까닭이 없다.
func TestPasswordOnlyHasNoReason(t *testing.T) {
	pSrv := &keyServer{}
	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), nil, "password"))
	if errConnect != nil {
		t.Fatal(errConnect)
	}
	onlyReason(t, prompt, "")
}

// 저장된 비밀번호로 넘어가면 창이 뜨지 않으므로 터미널에 한 줄 남긴다.
func TestSavedPasswordFallbackNotice(t *testing.T) {
	bKey, pub := newEd25519(t)
	pSrv := &keyServer{}
	tgt := keyTarget(pSrv.start(t), bKey, "key")
	tgt.Password = g_szPass
	conn, errConnect, slNotices, prompt := connectKey(t, tgt)
	if errConnect != nil || prompt.asked != 0 {
		t.Fatalf("저장된 비밀번호로 들어가야 함: %v, 물은 횟수 %d", errConnect, prompt.asked)
	}
	if len(conn.RejectedKeys) != 1 {
		t.Fatalf("저장된 비밀번호로 넘어가도 거부된 키를 남긴다(D216): %v", conn.RejectedKeys)
	}
	szWant := i18n.T("be.ssh.keyFallback", "name", "web-1", "reason", i18n.T("be.ssh.keyRejected", "keys", DescribeKey(pub)))
	iFound := 0
	for _, szLine := range slNotices {
		if szLine == szWant {
			iFound++
		}
	}
	if iFound != 1 {
		t.Fatalf("터미널 안내가 한 번 있어야 함: %q", slNotices)
	}
}

// 서명기를 감싸도 RSA 키가 SHA-2 로 서명한다 (감싸기가 서명 방식 선택을 지우면 ssh-rsa(SHA-1)로 떨어진다).
func TestWatchedSignerKeepsRSASha2(t *testing.T) {
	rsaKey, errGen := rsa.GenerateKey(rand.Reader, 2048)
	if errGen != nil {
		t.Fatal(errGen)
	}
	signer, _ := ssh.NewSignerFromKey(rsaKey)
	pWatch := &keyWatch{bExpect: true}
	watched := pWatch.wrap(signer)
	multi, bMulti := watched.(ssh.MultiAlgorithmSigner)
	if _, bOrigMulti := signer.(ssh.MultiAlgorithmSigner); bOrigMulti && !bMulti {
		t.Fatal("MultiAlgorithmSigner 를 잃음")
	}
	alg, bAlg := watched.(ssh.AlgorithmSigner)
	if !bAlg {
		t.Fatal("AlgorithmSigner 를 잃음")
	}
	if bMulti && len(multi.Algorithms()) == 0 {
		t.Fatal("서명 방식 목록이 비었음")
	}
	sig, errSign := alg.SignWithAlgorithm(rand.Reader, []byte("data"), ssh.KeyAlgoRSASHA256)
	if errSign != nil || sig.Format != ssh.KeyAlgoRSASHA256 || !pWatch.bAccepted {
		t.Fatalf("SHA-256 서명: %v %v, 감지 %v", sig, errSign, pWatch.bAccepted)
	}
	// 실제 서버에 RSA 키로 들어간다.
	block, _ := ssh.MarshalPrivateKey(rsaKey, "")
	pSrv := &keyServer{allowed: []ssh.PublicKey{signer.PublicKey()}}
	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), pem.EncodeToMemory(block), "key"))
	if errConnect != nil || prompt.asked != 0 {
		t.Fatalf("RSA 키로 바로 들어가야 함: %v, 물은 횟수 %d", errConnect, prompt.asked)
	}
}

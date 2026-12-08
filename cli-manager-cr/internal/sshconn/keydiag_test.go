package sshconn

import (
	"crypto/rand"
	"crypto/rsa"
	"strings"
	"testing"
	"time"

	"dariterm/internal/i18n"

	"golang.org/x/crypto/ssh"
)

// 키가 거부돼 비밀번호로 들어간 뒤 서버에서 원인을 찾는다 (D216, protocols.md §2.2).
// 출력 모양은 2026-12-07 실서버(Rocky 9.5, crypto policy FIPS:OSPP)에서 일반 사용자로 읽은 것과 같다.

func rsaPub(t *testing.T, iBits int) ssh.PublicKey {
	t.Helper()
	key, errGen := rsa.GenerateKey(rand.Reader, iBits)
	if errGen != nil {
		t.Fatal(errGen)
	}
	pub, errPub := ssh.NewPublicKey(&key.PublicKey)
	if errPub != nil {
		t.Fatal(errPub)
	}
	return pub
}

// diagOut 은 진단 명령의 출력이다. ak 는 authorized_keys 에 든 키(nil 이면 파일 없음), 나머지는 바꿀 부분.
type diagOut struct {
	ak       []ssh.PublicKey
	sshMode  string // ~/.ssh 의 권한 글자
	akOwner  string // authorized_keys 의 uid
	label    string // authorized_keys 의 SELinux 레이블
	selinux  string
	conf     string // @@CONF 아래 줄들
	noEnd    bool
	noAkFile bool
}

func (d diagOut) String() string {
	if d.sshMode == "" {
		d.sshMode = "drwx------."
	}
	if d.akOwner == "" {
		d.akOwner = "1001"
	}
	if d.label == "" {
		d.label = "unconfined_u:object_r:ssh_home_t:s0"
	}
	var sb strings.Builder
	sb.WriteString("@@UID\n1001\n@@HOME\n/home/mds\n@@AK\n")
	if d.noAkFile {
		sb.WriteString("missing\n")
	} else {
		sb.WriteString("present\n")
		for _, pub := range d.ak {
			sb.WriteString(strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub))) + " nable@pc\n")
		}
	}
	sb.WriteString("@@LS\n/home/mds\ndrwx------. 16 1001 1002 4096 Dec  7 00:46 /home/mds\n")
	sb.WriteString("/home/mds/.ssh\n" + d.sshMode + "  2 1001 1002 4096 Dec  7 00:45 /home/mds/.ssh\n")
	if d.noAkFile {
		sb.WriteString("/home/mds/.ssh/authorized_keys\nnone\n")
	} else {
		sb.WriteString("/home/mds/.ssh/authorized_keys\n-rw-------.  1 " + d.akOwner + " 1002 105 Dec  7 00:46 /home/mds/.ssh/authorized_keys\n")
	}
	sb.WriteString("@@SE\n" + d.selinux + "\n@@LBL\nunconfined_u:object_r:ssh_home_t:s0 /home/mds/.ssh\n")
	if !d.noAkFile {
		sb.WriteString(d.label + " /home/mds/.ssh/authorized_keys\n")
	}
	sb.WriteString("@@CONF\n" + d.conf)
	if !d.noEnd {
		sb.WriteString("@@END\n")
	}
	return sb.String()
}

const g_szFipsConf = "PubkeyAcceptedAlgorithms ecdsa-sha2-nistp384,ecdsa-sha2-nistp521,rsa-sha2-256,rsa-sha2-512\nRequiredRSASize 3072\n"

func mustDiag(t *testing.T, szOut string, key ssh.PublicKey) keyDiagFinding {
	t.Helper()
	finding, bOk := diagnoseKeyOutput(szOut, []ssh.PublicKey{key})
	if !bOk {
		t.Fatal("진단 결과가 있어야 함")
	}
	return finding
}

// 2026-12-07 첫 원인: FIPS:OSPP 정책이 ED25519 를 받지 않는다 — 등록돼 있어도.
func TestKeyDiagTypeNotAllowed(t *testing.T) {
	_, pub := newEd25519(t)
	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, selinux: "Enforcing", conf: g_szFipsConf}.String(), pub)
	if finding.Kind != g_cszKeyDiagType || finding.Allowed != "ECDSA P-384, ECDSA P-521, RSA ≥3072" {
		t.Fatalf("결과 = %+v", finding)
	}
	szMsg := finding.message("mds")
	if szMsg != i18n.T("be.ssh.keyDiagType", "type", "ED25519", "allowed", "ECDSA P-384, ECDSA P-521, RSA ≥3072") ||
		!strings.Contains(szMsg, "이 서버는 ED25519 키를 받지 않습니다") || !strings.Contains(szMsg, "SSH 키 만들기") {
		t.Fatalf("안내 = %s", szMsg)
	}
}

// RSA 는 서버의 최소 크기보다 작으면 안 된다.
func TestKeyDiagRsaTooSmall(t *testing.T) {
	pub := rsaPub(t, 2048)
	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, conf: g_szFipsConf}.String(), pub)
	if finding.Kind != g_cszKeyDiagRsaSize || finding.MinBits != 3072 || finding.Bits != 2048 {
		t.Fatalf("결과 = %+v", finding)
	}
}

// 2026-12-07 두 번째 원인: RSA 키(종류는 통과)가 authorized_keys 에 없다.
func TestKeyDiagNotRegistered(t *testing.T) {
	pub := rsaPub(t, 3072)
	_, other := newEd25519(t)
	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{other}, conf: g_szFipsConf}.String(), pub)
	if finding.Kind != g_cszKeyDiagNotRegistered {
		t.Fatalf("결과 = %+v", finding)
	}
	szMsg := finding.message("mds")
	if !strings.Contains(szMsg, "RSA 3072 "+ssh.FingerprintSHA256(pub)) || !strings.Contains(szMsg, "공개 키를 이 서버에 등록") {
		t.Fatalf("안내 = %s", szMsg)
	}
}

func TestKeyDiagNoFile(t *testing.T) {
	_, pub := newEd25519(t)
	if finding := mustDiag(t, diagOut{noAkFile: true}.String(), pub); finding.Kind != g_cszKeyDiagNoFile {
		t.Fatalf("결과 = %+v", finding)
	}
}

// 등록돼 있는데 ~/.ssh 를 그룹이 쓸 수 있다 → sshd(StrictModes)가 무시.
func TestKeyDiagPermission(t *testing.T) {
	_, pub := newEd25519(t)
	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, sshMode: "drwxrwxr-x."}.String(), pub)
	if finding.Kind != g_cszKeyDiagPerm || finding.Path != "~/.ssh" || finding.Mode != "drwxrwxr-x." {
		t.Fatalf("결과 = %+v", finding)
	}
	if szMsg := finding.message("mds"); !strings.Contains(szMsg, "chmod go-w ~/.ssh") {
		t.Fatalf("안내 = %s", szMsg)
	}
}

// 소유자가 로그인 사용자도 root 도 아니다. root 소유는 sshd 가 받으므로 문제 삼지 않는다.
func TestKeyDiagOwner(t *testing.T) {
	_, pub := newEd25519(t)
	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, akOwner: "1005"}.String(), pub)
	if finding.Kind != g_cszKeyDiagOwner || finding.Path != "~/.ssh/authorized_keys" || finding.Owner != "1005" {
		t.Fatalf("결과 = %+v", finding)
	}
	if szMsg := finding.message("mds"); !strings.Contains(szMsg, "sudo chown mds ~/.ssh/authorized_keys") {
		t.Fatalf("안내 = %s", szMsg)
	}
	if finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, akOwner: "0"}.String(), pub); finding.Kind != g_cszKeyDiagUnknown {
		t.Fatalf("root 소유는 문제가 아님: %+v", finding)
	}
}

// SELinux 가 켜져 있고 레이블이 ssh_home_t 가 아니다(파일을 직접 만들거나 옮긴 경우).
func TestKeyDiagSelinuxLabel(t *testing.T) {
	_, pub := newEd25519(t)
	out := diagOut{ak: []ssh.PublicKey{pub}, selinux: "Enforcing", label: "unconfined_u:object_r:user_home_t:s0"}
	finding := mustDiag(t, out.String(), pub)
	if finding.Kind != g_cszKeyDiagSelinux || finding.Path != "~/.ssh/authorized_keys" {
		t.Fatalf("결과 = %+v", finding)
	}
	if szMsg := finding.message("mds"); !strings.Contains(szMsg, "restorecon -Rv ~/.ssh") {
		t.Fatalf("안내 = %s", szMsg)
	}
	out.selinux = "Permissive"
	if finding := mustDiag(t, out.String(), pub); finding.Kind != g_cszKeyDiagUnknown {
		t.Fatalf("SELinux 가 꺼져 있으면 레이블은 보지 않는다: %+v", finding)
	}
}

// 읽을 수 있는 것으로는 원인을 찾지 못함 → 서버 기록을 보라고 안내.
func TestKeyDiagUnknown(t *testing.T) {
	_, pub := newEd25519(t)
	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, selinux: "Enforcing"}.String(), pub)
	if finding.Kind != g_cszKeyDiagUnknown {
		t.Fatalf("결과 = %+v", finding)
	}
	if szMsg := finding.message("mds"); !strings.Contains(szMsg, "/var/log/secure") {
		t.Fatalf("안내 = %s", szMsg)
	}
}

// 출력이 끝(@@END)까지 오지 않았으면 판단하지 않는다.
func TestKeyDiagIncompleteOutput(t *testing.T) {
	_, pub := newEd25519(t)
	if _, bOk := diagnoseKeyOutput(diagOut{noEnd: true}.String(), []ssh.PublicKey{pub}); bOk {
		t.Fatal("끝까지 오지 않은 출력으로 판단하면 안 됨")
	}
	if _, bOk := diagnoseKeyOutput("", []ssh.PublicKey{pub}); bOk {
		t.Fatal("빈 출력")
	}
}

// sshd 방식 목록: 패턴·+·^·- 와 옛 이름 PubkeyAcceptedKeyTypes, 처음 읽은 값.
func TestKeyDiagAlgorithmList(t *testing.T) {
	slEd := []string{ssh.KeyAlgoED25519}
	slRsa := []string{ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256, ssh.KeyAlgoRSA}
	cases := []struct {
		szList string
		slAlgo []string
		bWant  bool
	}{
		{"ecdsa-sha2-nistp384,rsa-sha2-512", slEd, false},
		{"ecdsa-sha2-nistp384,rsa-sha2-512", slRsa, true},
		{"ssh-ed25519*,rsa-sha2-*", slEd, true},
		{"+ssh-dss", slEd, true},
		{"^ssh-ed25519", slEd, true},
		{"-ssh-ed25519", slEd, false},
		{"-ssh-rsa", slRsa, true},
		{"", slEd, true},
	}
	for _, c := range cases {
		if bGot := algorithmsAllow(c.szList, c.slAlgo); bGot != c.bWant {
			t.Errorf("algorithmsAllow(%q, %v) = %v", c.szList, c.slAlgo, bGot)
		}
	}
	_, pub := newEd25519(t)
	szConf := "PubkeyAcceptedKeyTypes ssh-ed25519\nPubkeyAcceptedAlgorithms rsa-sha2-512\n"
	if finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, conf: szConf}.String(), pub); finding.Kind != g_cszKeyDiagUnknown {
		t.Fatalf("옛 이름의 처음 값(ED25519 허용)을 써야 함: %+v", finding)
	}
}

// 진단 명령은 어떤 로그인 셸에서도 한 줄 sh -c '…' 이다: 안에 작은따옴표·느낌표(csh)·줄바꿈이 없다.
func TestKeyDiagCommandPortable(t *testing.T) {
	szInner := strings.TrimSuffix(strings.TrimPrefix(G_cszKeyDiagCommand, "sh -c '"), "'")
	if szInner == G_cszKeyDiagCommand || strings.ContainsAny(szInner, "'!\n\r") {
		t.Fatalf("명령 = %s", G_cszKeyDiagCommand)
	}
	for _, szMark := range []string{"@@UID", "@@HOME", "@@AK", "@@LS", "@@SE", "@@LBL", "@@CONF", "@@END"} {
		if !strings.Contains(szInner, szMark) {
			t.Fatalf("%s 가 없음", szMark)
		}
	}
}

func TestDescribeKey(t *testing.T) {
	_, ed := newEd25519(t)
	if szGot := DescribeKey(ed); szGot != "ED25519 "+ssh.FingerprintSHA256(ed) {
		t.Fatalf("ED25519 = %s", szGot)
	}
	rsa3072 := rsaPub(t, 3072)
	if szGot := DescribeKey(rsa3072); szGot != "RSA 3072 "+ssh.FingerprintSHA256(rsa3072) {
		t.Fatalf("RSA = %s", szGot)
	}
	if szGot := DescribeKeys([]ssh.PublicKey{ed, ed, ed, ed}); strings.Count(szGot, "ED25519") != 3 || !strings.HasSuffix(szGot, "…") {
		t.Fatalf("여러 키 = %s", szGot)
	}
}

// 서버가 exec 채널을 주지 않으면(시험 서버) 진단 없이 넘어가고, 오래 기다리지 않는다.
func TestKeyDiagNoExecIsSilent(t *testing.T) {
	bKey, _ := newEd25519(t)
	pSrv := &keyServer{}
	conn, errConnect, _, _ := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
	if errConnect != nil || len(conn.RejectedKeys) != 1 {
		t.Fatalf("비밀번호로 들어가고 거부된 키가 있어야 함: %v %v", errConnect, conn.RejectedKeys)
	}
	prev := g_durKeyDiag
	g_durKeyDiag = 2 * time.Second
	t.Cleanup(func() { g_durKeyDiag = prev })
	tStart := time.Now()
	if szMsg := conn.DiagnoseRejectedKeys(); szMsg != "" {
		t.Fatalf("명령을 못 돌렸으면 안내가 없어야 함: %s", szMsg)
	}
	if time.Since(tStart) > 3*time.Second {
		t.Fatal("너무 오래 기다림")
	}
}

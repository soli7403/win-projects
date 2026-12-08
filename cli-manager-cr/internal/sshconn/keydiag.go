package sshconn

import (
	"crypto/rsa"
	"path"
	"strconv"
	"strings"
	"time"

	"dariterm/internal/i18n"

	"golang.org/x/crypto/ssh"
)

// SSH 키 로그인이 거부돼 비밀번호로 들어간 뒤, 서버에서 거부 원인을 찾아 해결 방법과 함께 알린다
// (protocols.md §2.2 "로그인 뒤 원인 진단", D216).
//
// SSH 표준은 서버가 키를 거부한 이유를 클라이언트에 알려 주지 않는다. 그래서 비밀번호로 로그인한 연결에서
// 터미널과 별개의 exec 채널로 **일반 사용자 권한으로 읽을 수 있는 것만** 읽어 원인을 고른다:
//   - 서버가 받는 키 종류(PubkeyAcceptedAlgorithms)·RSA 최소 크기(RequiredRSASize) — sshd 설정은 보통 root 만 읽지만,
//     RHEL 계열의 암호 정책 파일(/etc/crypto-policies/back-ends/opensshserver.config)은 누구나 읽는다.
//   - ~/.ssh/authorized_keys 에 보낸 키의 지문이 있는지
//   - 홈·~/.ssh·authorized_keys 의 권한(다른 사용자가 쓸 수 있으면 sshd 가 무시한다)·소유자
//   - SELinux 가 켜져 있으면 ~/.ssh·authorized_keys 의 레이블(ssh_home_t 가 아니면 sshd 가 읽지 못한다)

// G_cszKeyDiagCommand 는 진단에 읽을 것들을 표지 줄(@@…)로 나눠 내보내는 명령이다.
//   - 사용자의 로그인 셸이 무엇이든(bash·zsh·csh·fish) 바깥을 sh -c '…' 한 줄로 감싼다.
//     안에는 작은따옴표·느낌표(csh 기록 치환)·줄바꿈을 쓰지 않는다.
//   - 실패해도 다음 항목으로 넘어간다(없는 파일·명령은 오류를 버린다).
const G_cszKeyDiagCommand = `sh -c '` +
	`f="$HOME/.ssh/authorized_keys"; ` +
	`echo "@@UID"; id -u; ` +
	`echo "@@HOME"; echo "$HOME"; ` +
	`echo "@@AK"; if [ -f "$f" ]; then echo present; cat "$f" 2>/dev/null; else echo missing; fi; ` +
	`echo "@@LS"; for p in "$HOME" "$HOME/.ssh" "$f"; do echo "$p"; ls -ldn "$p" 2>/dev/null || echo none; done; ` +
	`echo "@@SE"; getenforce 2>/dev/null; ` +
	`echo "@@LBL"; for p in "$HOME/.ssh" "$f"; do ls -Zd "$p" 2>/dev/null; done; ` +
	`echo "@@CONF"; for c in /etc/ssh/sshd_config.d/*.conf /etc/ssh/sshd_config /etc/crypto-policies/back-ends/opensshserver.config; do ` +
	`if [ -r "$c" ]; then grep -iE "^(PubkeyAcceptedAlgorithms|PubkeyAcceptedKeyTypes|RequiredRSASize)[[:space:]]" "$c" 2>/dev/null; fi; done; ` +
	`echo "@@END"'`

// g_durKeyDiag 는 진단 명령의 시한이다. 넘으면 진단 없이 넘어간다(로그인은 그대로).
var g_durKeyDiag = 5 * time.Second

// 진단 결과의 종류.
const (
	g_cszKeyDiagType          = "type"          // 서버 정책이 이 키 종류를 받지 않음
	g_cszKeyDiagRsaSize       = "rsaSize"       // RSA 키가 서버의 최소 크기보다 작음
	g_cszKeyDiagNoFile        = "noFile"        // ~/.ssh/authorized_keys 가 없음
	g_cszKeyDiagNotRegistered = "notRegistered" // authorized_keys 에 이 키가 없음
	g_cszKeyDiagPerm          = "perm"          // 홈·~/.ssh·authorized_keys 를 다른 사용자가 쓸 수 있음
	g_cszKeyDiagOwner         = "owner"         // 소유자가 로그인 사용자(또는 root)가 아님
	g_cszKeyDiagSelinux       = "selinux"       // SELinux 레이블이 ssh_home_t 가 아님
	g_cszKeyDiagUnknown       = "unknown"       // 읽을 수 있는 것으로는 원인을 찾지 못함
)

// keyDiagFinding 은 진단 결과 하나다.
type keyDiagFinding struct {
	Kind    string
	Key     ssh.PublicKey
	Allowed string // type: 서버가 받는 키(사람이 읽는 이름)
	MinBits int    // rsaSize
	Bits    int    // rsaSize
	Path    string // perm·owner·selinux: ~ 로 줄인 경로
	Mode    string // perm: ls 의 권한 글자
	Owner   string // owner: 숫자 uid
	Label   string // selinux
}

// DiagnoseRejectedKeys 는 키가 거부돼 비밀번호로 로그인한 연결이면 서버에서 원인을 찾아 터미널에 보일 안내 한 줄을 돌려준다.
// 거부된 키가 없거나(키로 들어왔거나 키 로그인을 하려던 접속이 아님), 명령을 못 돌렸으면(채널 거부·시간 초과) 빈 글자.
func (pConn *Conn) DiagnoseRejectedKeys() string {
	if pConn == nil || len(pConn.RejectedKeys) == 0 {
		return ""
	}
	bOut, errRun := pConn.OutputTimeout(G_cszKeyDiagCommand, g_durKeyDiag)
	if errRun != nil || len(bOut) == 0 {
		return ""
	}
	finding, bOk := diagnoseKeyOutput(string(bOut), pConn.RejectedKeys)
	if !bOk {
		return ""
	}
	return finding.message(pConn.Username)
}

// keyDiagInput 은 진단 명령의 출력을 나눈 것이다.
type keyDiagInput struct {
	szUid      string
	szHome     string
	bAkPresent bool
	bAkSeen    bool            // @@AK 를 읽었다
	mAkFps     map[string]bool // authorized_keys 의 지문
	slLs       []lsEntry       // 홈·~/.ssh·authorized_keys 순
	bSelinux   bool            // getenforce = Enforcing
	slLabels   []labelEntry
	mConf      map[string]string // 소문자 키워드 → 첫 값
	bEnd       bool
}

type lsEntry struct {
	szPath  string
	szMode  string // 예: drwx------.
	szOwner string // 숫자 uid
	bExists bool
}

type labelEntry struct {
	szPath  string
	szLabel string
}

// parseKeyDiag 는 G_cszKeyDiagCommand 의 출력을 읽는다.
func parseKeyDiag(szOut string) keyDiagInput {
	in := keyDiagInput{mAkFps: map[string]bool{}, mConf: map[string]string{}}
	szSection := ""
	var szLsPath string
	bAkFirst := false
	for _, szRaw := range strings.Split(strings.ReplaceAll(szOut, "\r\n", "\n"), "\n") {
		szLine := strings.TrimRight(szRaw, "\r")
		if strings.HasPrefix(szLine, "@@") {
			szSection = strings.TrimSpace(szLine[2:])
			bAkFirst = szSection == "AK"
			if szSection == "END" {
				in.bEnd = true
			}
			continue
		}
		szTrim := strings.TrimSpace(szLine)
		switch szSection {
		case "UID":
			if szTrim != "" && in.szUid == "" {
				in.szUid = szTrim
			}
		case "HOME":
			if szTrim != "" && in.szHome == "" {
				in.szHome = szTrim
			}
		case "AK":
			if bAkFirst {
				bAkFirst = false
				in.bAkSeen = true
				in.bAkPresent = szTrim == "present"
				continue
			}
			if szTrim == "" || strings.HasPrefix(szTrim, "#") {
				continue
			}
			if pub, _, _, _, errParse := ssh.ParseAuthorizedKey([]byte(szTrim)); errParse == nil {
				in.mAkFps[ssh.FingerprintSHA256(pub)] = true
			}
		case "LS":
			if szTrim == "" {
				continue
			}
			if szLsPath == "" {
				szLsPath = szTrim
				continue
			}
			entry := lsEntry{szPath: szLsPath}
			if szTrim != "none" {
				if slFields := strings.Fields(szTrim); len(slFields) >= 3 {
					entry.szMode, entry.szOwner, entry.bExists = slFields[0], slFields[2], true
				}
			}
			in.slLs = append(in.slLs, entry)
			szLsPath = ""
		case "SE":
			if strings.EqualFold(szTrim, "Enforcing") {
				in.bSelinux = true
			}
		case "LBL":
			if slFields := strings.Fields(szTrim); len(slFields) >= 2 {
				entry := labelEntry{szPath: slFields[len(slFields)-1]}
				for _, szField := range slFields[:len(slFields)-1] {
					if strings.Count(szField, ":") >= 2 {
						entry.szLabel = szField
					}
				}
				if entry.szLabel != "" {
					in.slLabels = append(in.slLabels, entry)
				}
			}
		case "CONF":
			slFields := strings.Fields(szTrim)
			if len(slFields) < 2 {
				continue
			}
			szKey := strings.ToLower(slFields[0])
			if szKey == "pubkeyacceptedkeytypes" { // 옛 이름
				szKey = "pubkeyacceptedalgorithms"
			}
			if _, bSeen := in.mConf[szKey]; !bSeen { // sshd 는 처음 읽은 값을 쓴다
				in.mConf[szKey] = strings.Join(slFields[1:], " ")
			}
		}
	}
	return in
}

// diagnoseKeyOutput 은 진단 출력과 거부된 키로 원인을 고른다. 출력이 끝까지 오지 않았으면 false.
// 키가 여럿이면(에이전트) 첫 키(계정의 키가 먼저다)로 본다.
func diagnoseKeyOutput(szOut string, slKeys []ssh.PublicKey) (keyDiagFinding, bool) {
	in := parseKeyDiag(szOut)
	if !in.bEnd || len(slKeys) == 0 {
		return keyDiagFinding{}, false
	}
	key := slKeys[0]
	finding := keyDiagFinding{Key: key}
	// 1) 서버 정책이 이 키 종류·크기를 받지 않는다 — 등록돼 있어도 안 된다.
	if szList, bOk := in.mConf["pubkeyacceptedalgorithms"]; bOk && !algorithmsAllow(szList, keyAlgorithms(key)) {
		finding.Kind = g_cszKeyDiagType
		finding.Allowed = readableAlgorithms(szList, in.mConf["requiredrsasize"])
		return finding, true
	}
	if iBits := rsaBits(key); iBits > 0 {
		if iMin, errAtoi := strconv.Atoi(strings.TrimSpace(in.mConf["requiredrsasize"])); errAtoi == nil && iBits < iMin {
			finding.Kind, finding.MinBits, finding.Bits = g_cszKeyDiagRsaSize, iMin, iBits
			return finding, true
		}
	}
	// 2) 등록돼 있지 않다.
	if in.bAkSeen && !in.bAkPresent {
		finding.Kind = g_cszKeyDiagNoFile
		return finding, true
	}
	if in.bAkSeen && !in.mAkFps[ssh.FingerprintSHA256(key)] {
		finding.Kind = g_cszKeyDiagNotRegistered
		return finding, true
	}
	// 3) 등록돼 있는데 sshd 가 파일을 쓰지 못한다: 권한·소유자 → SELinux.
	for _, entry := range in.slLs {
		if !entry.bExists {
			continue
		}
		if len(entry.szMode) >= 9 && (entry.szMode[5] == 'w' || entry.szMode[8] == 'w') {
			finding.Kind, finding.Path, finding.Mode = g_cszKeyDiagPerm, shortHome(entry.szPath, in.szHome), entry.szMode
			return finding, true
		}
		if in.szUid != "" && entry.szOwner != in.szUid && entry.szOwner != "0" {
			finding.Kind, finding.Path, finding.Owner = g_cszKeyDiagOwner, shortHome(entry.szPath, in.szHome), entry.szOwner
			return finding, true
		}
	}
	if in.bSelinux {
		for _, entry := range in.slLabels {
			if !strings.Contains(entry.szLabel, ":ssh_home_t:") {
				finding.Kind, finding.Path, finding.Label = g_cszKeyDiagSelinux, shortHome(entry.szPath, in.szHome), entry.szLabel
				return finding, true
			}
		}
	}
	finding.Kind = g_cszKeyDiagUnknown
	return finding, true
}

// message 는 진단 결과를 터미널 안내 한 줄로 만든다.
func (finding keyDiagFinding) message(szUser string) string {
	szKey := DescribeKey(finding.Key)
	switch finding.Kind {
	case g_cszKeyDiagType:
		return i18n.T("be.ssh.keyDiagType", "type", algorithmName(finding.Key.Type()), "allowed", finding.Allowed)
	case g_cszKeyDiagRsaSize:
		return i18n.T("be.ssh.keyDiagRsaSize", "min", finding.MinBits, "bits", finding.Bits)
	case g_cszKeyDiagNoFile:
		return i18n.T("be.ssh.keyDiagNoFile", "key", szKey)
	case g_cszKeyDiagNotRegistered:
		return i18n.T("be.ssh.keyDiagNotRegistered", "key", szKey)
	case g_cszKeyDiagPerm:
		return i18n.T("be.ssh.keyDiagPerm", "path", finding.Path, "mode", finding.Mode)
	case g_cszKeyDiagOwner:
		return i18n.T("be.ssh.keyDiagOwner", "path", finding.Path, "owner", finding.Owner, "user", szUser)
	case g_cszKeyDiagSelinux:
		return i18n.T("be.ssh.keyDiagSelinux", "path", finding.Path, "label", finding.Label)
	}
	return i18n.T("be.ssh.keyDiagUnknown", "key", szKey)
}

// keyAlgorithms 는 이 키로 서명할 수 있는 방식들이다 (서버의 PubkeyAcceptedAlgorithms 와 견준다).
func keyAlgorithms(pub ssh.PublicKey) []string {
	if pub.Type() == ssh.KeyAlgoRSA {
		return []string{ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256, ssh.KeyAlgoRSA}
	}
	return []string{pub.Type()}
}

// algorithmsAllow 는 sshd 의 방식 목록(쉼표, * ? 패턴)이 이 키의 방식 중 하나라도 받는지다.
// 목록이 +(기본에 더함)·^(앞에 붙임)로 시작하면 기본 목록을 모르니 받는다고 본다. -(기본에서 뺌)이면 모두 빠질 때만 받지 않는다.
func algorithmsAllow(szList string, slAlgos []string) bool {
	szList = strings.TrimSpace(szList)
	if szList == "" || strings.HasPrefix(szList, "+") || strings.HasPrefix(szList, "^") {
		return true
	}
	if strings.HasPrefix(szList, "-") {
		for _, szAlgo := range slAlgos {
			if !matchAnyPattern(szList[1:], szAlgo) {
				return true
			}
		}
		return false
	}
	for _, szAlgo := range slAlgos {
		if matchAnyPattern(szList, szAlgo) {
			return true
		}
	}
	return false
}

func matchAnyPattern(szList string, szAlgo string) bool {
	for _, szPattern := range strings.Split(szList, ",") {
		szPattern = strings.TrimSpace(szPattern)
		if szPattern == "" || strings.HasPrefix(szPattern, "!") {
			continue
		}
		if bMatch, _ := path.Match(szPattern, szAlgo); bMatch {
			return true
		}
	}
	return false
}

// readableAlgorithms 는 sshd 의 방식 목록을 사람이 읽는 키 이름으로 바꾼다 (같은 이름은 한 번). 예: "ECDSA P-384, ECDSA P-521, RSA ≥3072".
func readableAlgorithms(szList string, szRsaMin string) string {
	var slNames []string
	mSeen := map[string]bool{}
	for _, szAlgo := range strings.Split(strings.TrimLeft(strings.TrimSpace(szList), "+-^"), ",") {
		szAlgo = strings.TrimSpace(szAlgo)
		if szAlgo == "" || strings.HasPrefix(szAlgo, "!") {
			continue
		}
		szName := algorithmName(szAlgo)
		if szName == "RSA" {
			if iMin, errAtoi := strconv.Atoi(strings.TrimSpace(szRsaMin)); errAtoi == nil && iMin > 0 {
				szName = "RSA ≥" + strconv.Itoa(iMin)
			}
		}
		if !mSeen[szName] {
			mSeen[szName] = true
			slNames = append(slNames, szName)
		}
	}
	return strings.Join(slNames, ", ")
}

// algorithmName 은 서명 방식의 사람이 읽는 키 이름이다. 모르는 것은 그대로.
func algorithmName(szAlgo string) string {
	switch {
	case szAlgo == ssh.KeyAlgoED25519:
		return "ED25519"
	case szAlgo == ssh.KeyAlgoRSA || strings.HasPrefix(szAlgo, "rsa-sha2-"):
		return "RSA"
	case strings.HasPrefix(szAlgo, "ecdsa-sha2-nistp"):
		return "ECDSA P-" + strings.TrimPrefix(szAlgo, "ecdsa-sha2-nistp")
	case szAlgo == ssh.KeyAlgoDSA:
		return "DSA"
	}
	return szAlgo
}

// rsaBits 는 RSA 키의 비트 수다. RSA 가 아니면 0.
func rsaBits(pub ssh.PublicKey) int {
	if pub.Type() != ssh.KeyAlgoRSA {
		return 0
	}
	if crypto, bOk := pub.(ssh.CryptoPublicKey); bOk {
		if rsaPub, bRsa := crypto.CryptoPublicKey().(*rsa.PublicKey); bRsa {
			return rsaPub.N.BitLen()
		}
	}
	return 0
}

// DescribeKey 는 공개 키를 사람이 읽는 한 줄로 쓴다. 예: "RSA 4096 SHA256:Et/U…", "ED25519 SHA256:RIlI…".
func DescribeKey(pub ssh.PublicKey) string {
	if pub == nil {
		return ""
	}
	szName := algorithmName(pub.Type())
	if iBits := rsaBits(pub); iBits > 0 {
		szName += " " + strconv.Itoa(iBits)
	}
	return szName + " " + ssh.FingerprintSHA256(pub)
}

// DescribeKeys 는 여러 키를 ", " 로 잇는다(최대 3개, 넘으면 " 외 N개" 대신 "…").
func DescribeKeys(slKeys []ssh.PublicKey) string {
	var slParts []string
	for iIdx, pub := range slKeys {
		if iIdx == 3 {
			slParts = append(slParts, "…")
			break
		}
		slParts = append(slParts, DescribeKey(pub))
	}
	return strings.Join(slParts, ", ")
}

// shortHome 은 홈 경로를 ~ 로 줄인다.
func shortHome(szPath string, szHome string) string {
	if szHome != "" && szHome != "/" {
		if szPath == szHome {
			return "~"
		}
		if strings.HasPrefix(szPath, szHome+"/") {
			return "~" + szPath[len(szHome):]
		}
	}
	return szPath
}

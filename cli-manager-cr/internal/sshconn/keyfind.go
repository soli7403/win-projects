package sshconn

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/ssh"
)

// 저장된 키가 어느 파일에서 왔는지 찾기 (spec/ipc.md key.matchFile, ui/host-editor.md §1.2, D169).
// 키 파일 이름을 기록하기(D168) 전에 저장한 서버는 이름이 없어서, 키 파일 선택 창이 여는 폴더(~/.ssh)의
// 파일을 볼트의 키와 비교해 같은 키가 든 파일의 이름을 찾는다.

// g_ciKeyFileMax 는 비교할 파일의 최대 크기다. 키 파일은 수 KB 라 이보다 크면 키가 아니다.
const g_ciKeyFileMax = 64 * 1024

// keyFindSkip 은 키가 아닌 것이 분명한 ~/.ssh 의 파일 이름(소문자, 접두어)이다.
var keyFindSkip = []string{"known_hosts", "authorized_keys", "config", "environment"}

// normalizeKeyText 는 비교용으로 줄바꿈을 LF 로 맞추고 앞뒤 공백을 뗀다.
func normalizeKeyText(szText string) string {
	return strings.TrimSpace(strings.ReplaceAll(szText, "\r\n", "\n"))
}

// keyFingerprint 는 개인 키(OpenSSH·PEM·PPK)의 공개 키 지문이다. 읽지 못하면 "".
// 암호가 걸린 OpenSSH 키는 암호 없이도 공개 키를 읽는다(PublicKeyOf).
func keyFingerprint(szPrivate string, szPassphrase string) string {
	_, szFp, errPub := PublicKeyOf(szPrivate, szPassphrase, "")
	if errPub != nil {
		return ""
	}
	return szFp
}

// FindKeyFile 은 szDir 의 파일 중 szPrivate 와 같은 키가 든 파일의 이름을 돌려준다. 없으면 "".
// 순서: ① 내용이 같은 파일(줄바꿈·앞뒤 공백 무시) ② 공개 키 지문이 같은 개인 키 파일(형식이 달라도 같은 키)
// ③ 지문이 같은 `.pub` 파일이 있고 그 짝(`.pub` 을 뗀 이름)의 파일이 있으면 그 짝의 이름.
// 같은 순서 안에서는 이름 순(os.ReadDir) 첫 파일. 하위 폴더는 보지 않는다.
func FindKeyFile(szDir string, szPrivate string, szPassphrase string) string {
	szTarget := normalizeKeyText(szPrivate)
	if szTarget == "" {
		return ""
	}
	slEntries, errDir := os.ReadDir(szDir)
	if errDir != nil {
		return ""
	}
	type candidate struct {
		szName string
		szText string
	}
	var slPrivate, slPublic []candidate
	mapFiles := map[string]bool{}
	for _, entry := range slEntries {
		if !entry.Type().IsRegular() {
			continue
		}
		szName := entry.Name()
		mapFiles[szName] = true
		szLower := strings.ToLower(szName)
		bSkip := false
		for _, szPrefix := range keyFindSkip {
			if strings.HasPrefix(szLower, szPrefix) {
				bSkip = true
				break
			}
		}
		if bSkip {
			continue
		}
		info, errInfo := entry.Info()
		if errInfo != nil || info.Size() == 0 || info.Size() > g_ciKeyFileMax {
			continue
		}
		bData, errRead := os.ReadFile(filepath.Join(szDir, szName))
		if errRead != nil {
			continue
		}
		if strings.HasSuffix(szLower, ".pub") {
			slPublic = append(slPublic, candidate{szName, string(bData)})
		} else {
			slPrivate = append(slPrivate, candidate{szName, string(bData)})
		}
	}
	// ① 내용이 같다.
	for _, cand := range slPrivate {
		if normalizeKeyText(cand.szText) == szTarget {
			return cand.szName
		}
	}
	szFp := keyFingerprint(szPrivate, szPassphrase)
	if szFp == "" {
		return ""
	}
	// ② 지문이 같은 개인 키 파일. 같은 키 암호를 먼저 쓰고, 안 되면 암호 없이(공개 키가 들어 있는 형식).
	for _, cand := range slPrivate {
		if keyFingerprint(cand.szText, szPassphrase) == szFp || keyFingerprint(cand.szText, "") == szFp {
			return cand.szName
		}
	}
	// ③ 지문이 같은 .pub 의 짝 파일.
	for _, cand := range slPublic {
		pub, _, _, _, errParse := ssh.ParseAuthorizedKey([]byte(cand.szText))
		if errParse != nil || ssh.FingerprintSHA256(pub) != szFp {
			continue
		}
		szPair := cand.szName[:len(cand.szName)-len(".pub")]
		if mapFiles[szPair] {
			return szPair
		}
	}
	return ""
}

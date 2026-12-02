package sshconn

import (
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

// writeFiles 는 시험 폴더에 파일들을 만든다.
func writeFiles(t *testing.T, mapFiles map[string]string) string {
	t.Helper()
	szDir := t.TempDir()
	for szName, szText := range mapFiles {
		if errWrite := os.WriteFile(filepath.Join(szDir, szName), []byte(szText), 0o600); errWrite != nil {
			t.Fatal(errWrite)
		}
	}
	return szDir
}

func newKey(t *testing.T, szPassphrase string) GeneratedKey {
	t.Helper()
	key, errGen := GenerateKey(G_cszKeyEd25519, 0, "kai@pc", szPassphrase)
	if errGen != nil {
		t.Fatal(errGen)
	}
	return key
}

// ① 내용이 같은 파일 (줄바꿈이 CRLF 여도). config·known_hosts 등은 보지 않는다.
func TestFindKeyFileSameText(t *testing.T) {
	key := newKey(t, "")
	other := newKey(t, "")
	szDir := writeFiles(t, map[string]string{
		"config":         key.PrivateKey, // 이름 순으로 먼저 오지만 키가 아닌 이름이라 건너뛴다
		"a_other":        other.PrivateKey,
		"id_ed25519":     strings.ReplaceAll(key.PrivateKey, "\n", "\r\n"),
		"id_ed25519.pub": key.PublicKey + "\n",
	})
	if szGot := FindKeyFile(szDir, key.PrivateKey, ""); szGot != "id_ed25519" {
		t.Fatalf("= %q, id_ed25519 를 기대", szGot)
	}
}

// ② 형식이 달라도(볼트는 암호 건 OpenSSH, 파일은 암호 없는 같은 키) 지문이 같으면 그 파일.
func TestFindKeyFileByFingerprint(t *testing.T) {
	key := newKey(t, "pp")
	raw, errRaw := ssh.ParseRawPrivateKeyWithPassphrase([]byte(key.PrivateKey), []byte("pp"))
	if errRaw != nil {
		t.Fatal(errRaw)
	}
	block, errMarshal := ssh.MarshalPrivateKey(raw, "")
	if errMarshal != nil {
		t.Fatal(errMarshal)
	}
	szPlain := string(pem.EncodeToMemory(block))
	szDir := writeFiles(t, map[string]string{"prod.pem": szPlain, "zz_other": newKey(t, "").PrivateKey})
	if szGot := FindKeyFile(szDir, key.PrivateKey, "pp"); szGot != "prod.pem" {
		t.Fatalf("= %q, prod.pem 을 기대", szGot)
	}
}

// ③ 개인 키 파일을 읽지 못해도 지문이 같은 .pub 이 있으면 그 짝 파일 이름. 짝이 없으면 찾지 못함.
func TestFindKeyFileByPubPair(t *testing.T) {
	key := newKey(t, "")
	szDir := writeFiles(t, map[string]string{"work": "읽을 수 없는 형식", "work.pub": key.PublicKey + "\n", "lonely.pub": key.PublicKey})
	if szGot := FindKeyFile(szDir, key.PrivateKey, ""); szGot != "work" {
		t.Fatalf("= %q, work 를 기대", szGot)
	}
	szOnlyPub := writeFiles(t, map[string]string{"lonely.pub": key.PublicKey})
	if szGot := FindKeyFile(szOnlyPub, key.PrivateKey, ""); szGot != "" {
		t.Fatalf("짝 파일이 없으면 \"\": %q", szGot)
	}
}

// 같은 키가 없거나, 폴더가 없거나, 키가 비면 "".
func TestFindKeyFileNone(t *testing.T) {
	key := newKey(t, "")
	szDir := writeFiles(t, map[string]string{"other": newKey(t, "").PrivateKey, "big": strings.Repeat("x", g_ciKeyFileMax+1)})
	for _, tc := range []struct{ dir, key string }{
		{szDir, key.PrivateKey},
		{filepath.Join(szDir, "없는 폴더"), key.PrivateKey},
		{szDir, "  "},
	} {
		if szGot := FindKeyFile(tc.dir, tc.key, ""); szGot != "" {
			t.Errorf("%q: = %q, \"\" 를 기대", tc.dir, szGot)
		}
	}
}

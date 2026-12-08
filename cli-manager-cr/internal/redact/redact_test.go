package redact

import (
	"strings"
	"testing"
)

func TestLineMasksCommonSecrets(t *testing.T) {
	pMasker, slBad := New(nil)
	if len(slBad) != 0 {
		t.Fatalf("bad = %v", slBad)
	}
	for _, tc := range []struct{ szIn, szSecret string }{
		{"DB_PASSWORD=hunter2", "hunter2"},
		{`export API_KEY="abc123def"`, "abc123def"},
		{`  "password": "p@ss w0rd",`, "p@ss w0rd"},
		{"spring.datasource.password: s3cr3t", "s3cr3t"},
		{"Authorization: Bearer abcdefghijklmnopqrstuvwxyz", "abcdefghijklmnopqrstuvwxyz"},
		{"curl -H 'Authorization: Basic dXNlcjpwYXNz' http://x", "dXNlcjpwYXNz"},
		{"postgres://app:topsecret@db.internal:5432/x", "topsecret"},
		{"mysql -uroot -pMyPass123 db", "MyPass123"},
		{"tool --password MyPass123 --host x", "MyPass123"},
		{"aws key AKIAABCDEFGHIJKLMNOP here", "AKIAABCDEFGHIJKLMNOP"},
		{"token ghp_abcdefghijklmnopqrstuvwxyz0123 used", "ghp_abcdefghijklmnopqrstuvwxyz0123"},
		{"jwt eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U", "dozjgNryP4J3jVmNHl0w5N"},
		{"sshpass -p hunter2 ssh a@b", "hunter2"},
	} {
		szOut := pMasker.Line(tc.szIn)
		if strings.Contains(szOut, tc.szSecret) || !strings.Contains(szOut, G_cszMask) {
			t.Errorf("Line(%q) = %q — secret %q not masked", tc.szIn, szOut, tc.szSecret)
		}
	}
}

func TestLineKeepsOrdinaryText(t *testing.T) {
	pMasker, _ := New(nil)
	for _, szIn := range []string{
		"Password: ",
		"password required for user kai",
		"total 48",
		"-rw-r--r-- 1 kai kai 1024 Dec  8 10:00 token_list.txt",
		"[dariterm:exit=0:abc123]",
		"http://example.com:8080/path",
		"12:30:01 INFO request done in 12ms",
	} {
		if szOut := pMasker.Line(szIn); szOut != szIn {
			t.Errorf("Line(%q) = %q — changed", szIn, szOut)
		}
	}
}

func TestCustomPatterns(t *testing.T) {
	pMasker, slBad := New([]string{`CUST-\d{6}`, "(", "", "x*"})
	if len(slBad) != 2 {
		t.Fatalf("bad = %v, want the unreadable one and the one matching empty text", slBad)
	}
	if szOut := pMasker.Line("id CUST-123456 ok"); szOut != "id *** ok" {
		t.Fatalf("got %q", szOut)
	}
}

func TestNilMasker(t *testing.T) {
	var pMasker *Masker
	if pMasker.Line("password=x") != "password=x" || pMasker.Stream()("password=x") != "password=x" {
		t.Fatal("nil masker must not change text")
	}
}

func TestKeyBlock(t *testing.T) {
	pMasker, _ := New(nil)
	fnMask := pMasker.Stream()
	slIn := []string{"$ cat id_ed25519", "-----BEGIN OPENSSH PRIVATE KEY-----", "b3BlbnNzaC1rZXktdjEAAAAA", "AAAAC3NzaC1lZDI1NTE5",
		"-----END OPENSSH PRIVATE KEY-----", "$ echo done"}
	slWant := []string{"$ cat id_ed25519", G_cszKeyLine, G_cszKeyLine, G_cszKeyLine, G_cszKeyLine, "$ echo done"}
	for iIdx, szIn := range slIn {
		if szOut := fnMask(szIn); szOut != slWant[iIdx] {
			t.Errorf("line %d: %q, want %q", iIdx, szOut, slWant[iIdx])
		}
	}
}

func TestKeyBlockWithoutEndStops(t *testing.T) {
	var tracker KeyTracker
	if !tracker.Track("-----BEGIN RSA PRIVATE KEY-----") {
		t.Fatal("begin line")
	}
	for iIdx := 0; iIdx < g_ciKeyBlockMax; iIdx++ {
		if !tracker.Track("AAAA") {
			t.Fatalf("line %d should still be inside", iIdx)
		}
	}
	if tracker.Track("ordinary output") {
		t.Fatal("the block must end after the limit")
	}
}

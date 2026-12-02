package importer

import (
	"os"
	"path/filepath"
	"testing"
)

// 가져오기가 키를 볼트에 넣으면 서버에 그 키 파일의 이름(경로 없이)을 keyFile 로 남긴다 (D168).
// 키를 넣지 못했으면(파일 없음·볼트 잠김) keyFile 을 두지 않는다.
func TestApplyRecordsKeyFileName(t *testing.T) {
	dir := t.TempDir()
	szKeyPath := filepath.Join(dir, "id_ed25519")
	if errWrite := os.WriteFile(szKeyPath, []byte("KEYDATA"), 0o600); errWrite != nil {
		t.Fatal(errWrite)
	}
	slCands := []Candidate{
		{M_szName: "ok", M_host: HostDraft{M_szProtocol: "ssh", M_szHost: "10.0.0.1", M_szAuthType: "key"}, M_szKeyFile: szKeyPath},
		{M_szName: "missing", M_host: HostDraft{M_szProtocol: "ssh", M_szHost: "10.0.0.2", M_szAuthType: "key"}, M_szKeyFile: filepath.Join(dir, "nope.pem")},
	}
	out, errApply := ApplyCandidates(slCands, "", nil, nil, &fakeKeys{bOpen: true})
	if errApply != nil {
		t.Fatal(errApply)
	}
	if out.Hosts[0]["keyFile"] != "id_ed25519" {
		t.Fatalf("keyFile = %v, id_ed25519 를 기대", out.Hosts[0]["keyFile"])
	}
	if _, bHas := out.Hosts[1]["keyFile"]; bHas {
		t.Fatalf("키를 읽지 못한 서버에는 keyFile 이 없어야 한다: %v", out.Hosts[1]["keyFile"])
	}

	outLocked, errLocked := ApplyCandidates(slCands[:1], "", nil, nil, &fakeKeys{bOpen: false})
	if errLocked != nil {
		t.Fatal(errLocked)
	}
	if _, bHas := outLocked.Hosts[0]["keyFile"]; bHas {
		t.Fatalf("볼트가 잠겨 키를 넣지 못하면 keyFile 이 없어야 한다: %v", outLocked.Hosts[0]["keyFile"])
	}
}

// keyFileBase 는 Windows·유닉스 경로 모두에서 파일 이름만 남긴다.
func TestKeyFileBase(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{`C:\Users\kai\.ssh\id_rsa`, "id_rsa"},
		{"/home/kai/.ssh/web.pem", "web.pem"},
		{`D:\keys/mixed\prod.ppk`, "prod.ppk"},
		{"plain.pem", "plain.pem"},
		{"", ""},
	} {
		if szGot := keyFileBase(tc.in); szGot != tc.want {
			t.Errorf("%q → %q, %q 를 기대", tc.in, szGot, tc.want)
		}
	}
}

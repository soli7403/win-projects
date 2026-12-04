package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"dariterm/internal/sshconn"
)

// key.matchFile 의 본체: 보관함 키 계정의 키와 같은 파일 이름, 비밀번호 계정은 "", 잠기면 오류 (D169).
func TestMatchKeyFile(t *testing.T) {
	pService, errNew := NewService(t.TempDir(), nil)
	if errNew != nil {
		t.Fatal(errNew)
	}
	t.Cleanup(func() { _ = pService.Close() }) // 감시 고루틴이 남아 다른 시험의 전역 가짜 창을 닫지 않게 (KI-016)
	pRouter := pService.Router()
	if _, errSetup := pRouter.Invoke("vault.setup", `["correct-horse-1"]`); errSetup != nil {
		t.Fatal(errSetup)
	}
	key, errGen := sshconn.GenerateKey("ed25519", 0, "kai@pc", "")
	if errGen != nil {
		t.Fatal(errGen)
	}
	bInput, _ := json.Marshal([]any{map[string]any{"name": "web1", "kind": "key", "privateKey": key.PrivateKey}})
	szSaved, errSave := pRouter.Invoke("cred.save", string(bInput))
	if errSave != nil {
		t.Fatal(errSave)
	}
	var cred struct{ Id string }
	_ = json.Unmarshal([]byte(szSaved), &cred)

	szDir := t.TempDir()
	if errWrite := os.WriteFile(filepath.Join(szDir, "id_web"), []byte(key.PrivateKey), 0o600); errWrite != nil {
		t.Fatal(errWrite)
	}
	if szName, errMatch := pService.matchKeyFile(cred.Id, szDir); errMatch != nil || szName != "id_web" {
		t.Fatalf("= %q %v, id_web 을 기대", szName, errMatch)
	}

	szPw, _ := pRouter.Invoke("cred.save", `[{"name":"pw","kind":"password","password":"x"}]`)
	var pw struct{ Id string }
	_ = json.Unmarshal([]byte(szPw), &pw)
	if szName, errMatch := pService.matchKeyFile(pw.Id, szDir); errMatch != nil || szName != "" {
		t.Fatalf("비밀번호 계정은 \"\": %q %v", szName, errMatch)
	}

	// 채널도 같은 결과(실제 ~/.ssh 를 보므로 값은 따지지 않고 오류만 본다).
	if _, errInvoke := pRouter.Invoke("key.matchFile", `["`+cred.Id+`"]`); errInvoke != nil {
		t.Fatalf("key.matchFile: %v", errInvoke)
	}

	if _, errLock := pRouter.Invoke("vault.lock", `[]`); errLock != nil {
		t.Fatal(errLock)
	}
	if _, errMatch := pService.matchKeyFile(cred.Id, szDir); errMatch == nil {
		t.Fatal("잠긴 보관함에서는 오류여야 한다")
	}
}

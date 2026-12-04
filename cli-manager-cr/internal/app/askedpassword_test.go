package app

import (
	"strings"
	"testing"

	"dariterm/internal/i18n"
	"dariterm/internal/vault"
)

// 시험용: 보관함을 연 서비스와 서버 목록.
func askedService(t *testing.T, slHosts []map[string]any) *Service {
	t.Helper()
	pService, errNew := NewService(t.TempDir(), nil)
	if errNew != nil {
		t.Fatal(errNew)
	}
	t.Cleanup(func() { _ = pService.Close() }) // 감시 고루틴이 남아 다른 시험의 전역 가짜 창을 닫지 않게 (KI-016)
	if _, errSetup := pService.Router().Invoke("vault.setup", `["correct-horse-1"]`); errSetup != nil {
		t.Fatal(errSetup)
	}
	if errPatch := pService.pStore.Patch(map[string]any{"hosts": slHosts}); errPatch != nil {
		t.Fatal(errPatch)
	}
	return pService
}

func saveCred(t *testing.T, pService *Service, input vault.SaveInput) vault.CredMeta {
	t.Helper()
	meta, errSave := pService.pVault.Save(input)
	if errSave != nil {
		t.Fatal(errSave)
	}
	return meta
}

func metaOf(pService *Service, szId string) (vault.CredMeta, bool) {
	for _, meta := range pService.pVault.List() {
		if meta.M_szId == szId {
			return meta, true
		}
	}
	return vault.CredMeta{}, false
}

func hostField(t *testing.T, pService *Service, szId string, szKey string) any {
	t.Helper()
	slHosts, _ := loadMapArray(pService, "hosts")
	for _, mapHost := range slHosts {
		if mapHost["id"] == szId {
			return mapHost[szKey]
		}
	}
	t.Fatalf("서버 %s 없음", szId)
	return nil
}

func sp(sz string) *string { return &sz }

// 키 계정이 연결된 서버: 물은 비밀번호를 저장하지 않고 키 계정·서버 설정을 그대로 둔다 (D172).
func TestAskedPasswordKeepsKeyAccount(t *testing.T) {
	pService := askedService(t, nil)
	key := saveCred(t, pService, vault.SaveInput{M_szName: "공통 키", M_szKind: "key", M_pszPrivateKey: sp("-----BEGIN OPENSSH PRIVATE KEY-----\nAAAA\n-----END OPENSSH PRIVATE KEY-----")})
	_ = pService.pStore.Patch(map[string]any{"hosts": []map[string]any{
		{"id": "h1", "alias": "web1", "authType": "key", "credentialId": key.M_szId, "username": "kai"},
		{"id": "h2", "alias": "web2", "authType": "key", "credentialId": key.M_szId, "username": "kai"},
	}})
	szNotice := pService.saveAskedPassword(hostRecord{M_szId: "h1", M_szAlias: "web1", M_szAuthType: "key", M_szCredentialId: key.M_szId, M_szUsername: "kai"}, "kai", "pw1")
	if !strings.Contains(szNotice, "공통 키") || szNotice == i18n.T("be.ssh.pwSaved") {
		t.Fatalf("안내 = %q", szNotice)
	}
	if meta, bOk := metaOf(pService, key.M_szId); !bOk || meta.M_szKind != "key" || meta.M_szName != "공통 키" {
		t.Fatalf("키 계정이 바뀌었다: %+v", meta)
	}
	if len(pService.pVault.List()) != 1 {
		t.Fatalf("계정이 새로 생기면 안 된다: %d", len(pService.pVault.List()))
	}
	if hostField(t, pService, "h1", "credentialId") != key.M_szId || hostField(t, pService, "h1", "authType") != "key" {
		t.Fatal("서버 설정이 바뀌었다")
	}
}

// 여러 서버가 함께 쓰는 비밀번호 계정: 공통 계정은 그대로, 이 서버에만 새 계정을 연결한다 (D172).
func TestAskedPasswordKeepsSharedPassword(t *testing.T) {
	pService := askedService(t, nil)
	shared := saveCred(t, pService, vault.SaveInput{M_szName: "배포 계정", M_szKind: "password", M_pszUsername: sp("deploy"), M_pszPassword: sp("common-pw")})
	_ = pService.pStore.Patch(map[string]any{"hosts": []map[string]any{
		{"id": "h1", "alias": "web1", "authType": "password", "credentialId": shared.M_szId, "username": "deploy"},
		{"id": "h2", "alias": "web2", "authType": "password", "credentialId": shared.M_szId, "username": "deploy"},
	}})
	szNotice := pService.saveAskedPassword(hostRecord{M_szId: "h1", M_szAlias: "web1", M_szAuthType: "password", M_szCredentialId: shared.M_szId, M_szUsername: "deploy"}, "deploy", "web1-pw")
	if !strings.Contains(szNotice, "배포 계정") {
		t.Fatalf("안내 = %q", szNotice)
	}
	if body, _ := pService.pVault.Get(shared.M_szId); body == nil || body.M_szPassword != "common-pw" {
		t.Fatal("공통 계정의 비밀번호가 바뀌었다")
	}
	if meta, _ := metaOf(pService, shared.M_szId); meta.M_szName != "배포 계정" {
		t.Fatalf("공통 계정 이름이 바뀌었다: %q", meta.M_szName)
	}
	szNew, _ := hostField(t, pService, "h1", "credentialId").(string)
	if szNew == "" || szNew == shared.M_szId {
		t.Fatalf("h1 은 새 계정이어야 한다: %q", szNew)
	}
	if body, _ := pService.pVault.Get(szNew); body == nil || body.M_szPassword != "web1-pw" {
		t.Fatal("새 계정에 비밀번호가 없다")
	}
	if hostField(t, pService, "h2", "credentialId") != shared.M_szId {
		t.Fatal("다른 서버의 계정이 바뀌었다")
	}
}

// 이 서버만 쓰는 비밀번호 계정은 그 계정을 갱신하고, 계정이 없던 키 서버는 새 비밀번호 계정 + 인증 password 로 (전과 같음).
func TestAskedPasswordOwnAccount(t *testing.T) {
	pService := askedService(t, nil)
	own := saveCred(t, pService, vault.SaveInput{M_szName: "web1", M_szKind: "password", M_pszPassword: sp("old")})
	_ = pService.pStore.Patch(map[string]any{"hosts": []map[string]any{
		{"id": "h1", "alias": "web1", "authType": "password", "credentialId": own.M_szId},
		{"id": "h3", "alias": "web3", "authType": "key", "credentialId": nil},
	}})
	if szNotice := pService.saveAskedPassword(hostRecord{M_szId: "h1", M_szAlias: "web1", M_szAuthType: "password", M_szCredentialId: own.M_szId}, "kai", "new"); szNotice != i18n.T("be.ssh.pwSaved") {
		t.Fatalf("안내 = %q", szNotice)
	}
	if body, _ := pService.pVault.Get(own.M_szId); body == nil || body.M_szPassword != "new" || hostField(t, pService, "h1", "credentialId") != own.M_szId {
		t.Fatal("자기 계정을 갱신해야 한다")
	}
	pService.saveAskedPassword(hostRecord{M_szId: "h3", M_szAlias: "web3", M_szAuthType: "key"}, "kai", "pw3")
	if hostField(t, pService, "h3", "authType") != "password" || hostField(t, pService, "h3", "credentialId") == nil {
		t.Fatal("계정 없던 서버는 새 계정 + password")
	}
}

// 전 버전이 망가뜨린 키 계정(kind=password, 개인 키 있음, 키 인증 서버가 씀)은 보관함을 열 때 key 로 되돌린다.
// 키에서 비밀번호로 바꾼 서버의 계정(개인 키가 남아 있어도 서버 인증 password)은 건드리지 않는다.
func TestRepairKeyCredsOnUnlock(t *testing.T) {
	pService := askedService(t, nil)
	szKey := "-----BEGIN OPENSSH PRIVATE KEY-----\nAAAA\n-----END OPENSSH PRIVATE KEY-----"
	broken := saveCred(t, pService, vault.SaveInput{M_szName: "키 A", M_szKind: "key", M_pszPrivateKey: sp(szKey)})
	// 전 버전의 동작을 흉내 낸다: 같은 id 로 kind=password, 이름=별칭, 비밀번호 저장.
	saveCred(t, pService, vault.SaveInput{M_szId: broken.M_szId, M_szName: "DC1_MSD02(224)", M_szKind: "password", M_pszPassword: sp("pw")})
	switched := saveCred(t, pService, vault.SaveInput{M_szName: "web9", M_szKind: "key", M_pszPrivateKey: sp(szKey)})
	saveCred(t, pService, vault.SaveInput{M_szId: switched.M_szId, M_szKind: "password", M_pszPassword: sp("pw9")})
	_ = pService.pStore.Patch(map[string]any{"hosts": []map[string]any{
		{"id": "h1", "alias": "DC1_MSD02(224)", "authType": "key", "credentialId": broken.M_szId},
		{"id": "h9", "alias": "web9", "authType": "password", "credentialId": switched.M_szId},
	}})
	pRouter := pService.Router()
	if _, errLock := pRouter.Invoke("vault.lock", `[]`); errLock != nil {
		t.Fatal(errLock)
	}
	if szOk, errUnlock := pRouter.Invoke("vault.unlock", `["correct-horse-1"]`); errUnlock != nil || szOk != "true" {
		t.Fatalf("잠금 해제: %s %v", szOk, errUnlock)
	}
	if meta, _ := metaOf(pService, broken.M_szId); meta.M_szKind != "key" || meta.M_szName != "DC1_MSD02(224)" {
		t.Fatalf("망가진 키 계정이 되돌려져야 한다: %+v", meta)
	}
	if body, _ := pService.pVault.Get(broken.M_szId); body == nil || body.M_szPrivateKey != szKey {
		t.Fatal("개인 키가 그대로여야 한다")
	}
	if meta, _ := metaOf(pService, switched.M_szId); meta.M_szKind != "password" {
		t.Fatalf("서버가 password 로 쓰는 계정은 그대로여야 한다: %+v", meta)
	}
	if slAgain := pService.repairKeyCreds(); len(slAgain) != 0 {
		t.Fatalf("두 번째는 할 일이 없어야 한다: %v", slAgain)
	}
}

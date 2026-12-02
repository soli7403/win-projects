package app

import (
	"strconv"
	"strings"

	"dariterm/internal/i18n"
	"dariterm/internal/vault"
)

// 비밀번호 계정으로 잘못 바뀐 SSH 키 계정 되돌리기 (D172).
// D172 전의 saveCredentialForHost 는 접속 때 물은 비밀번호를 저장하면서 서버에 연결된 계정의 id 로
// kind=password·이름=서버 별칭을 써서, 키 계정이 비밀번호 계정으로 바뀌었다(개인 키·키 암호는 그대로 남음).
// 보관함이 열릴 때 그런 계정을 찾아 kind 를 key 로 되돌린다.
//
// 되돌리는 조건(셋 다): kind 가 password · 비밀 객체에 개인 키가 있음 · 그 계정을 인증 key 인 서버가 쓰고 있음.
// 마지막 조건 덕분에, 사용자가 서버를 키에서 비밀번호로 바꾸며 같은 계정을 다시 쓴 경우(개인 키가 남아 있어도
// 서버 인증이 password)는 건드리지 않는다. 이름은 알 수 없어 그대로 둔다(안내에서 [이름]으로 바꾸라고 알린다).

// repairKeyCreds 는 되돌린 계정 이름 목록을 돌려준다. 보관함이 잠겨 있으면 아무것도 하지 않는다.
func (pService *Service) repairKeyCreds() []string {
	slHosts, errHosts := loadMapArray(pService, "hosts")
	if errHosts != nil {
		return nil
	}
	mapKeyUsers := map[string]bool{}
	for _, mapHost := range slHosts {
		szCred, _ := mapHost["credentialId"].(string)
		if szAuth, _ := mapHost["authType"].(string); szAuth == "key" && szCred != "" {
			mapKeyUsers[szCred] = true
		}
	}
	var slRepaired []string
	for _, meta := range pService.pVault.List() {
		if meta.M_szKind != "password" || !mapKeyUsers[meta.M_szId] {
			continue
		}
		pBody, errGet := pService.pVault.Get(meta.M_szId)
		if errGet != nil || pBody == nil || strings.TrimSpace(pBody.M_szPrivateKey) == "" {
			continue
		}
		if _, errSave := pService.pVault.Save(vault.SaveInput{M_szId: meta.M_szId, M_szKind: "key"}); errSave != nil {
			continue
		}
		slRepaired = append(slRepaired, meta.M_szName)
	}
	return slRepaired
}

// repairKeyCredsAndNotify 는 되돌리고, 되돌린 것이 있으면 화면에 안내 토스트를 보낸다.
func (pService *Service) repairKeyCredsAndNotify() {
	slNames := pService.repairKeyCreds()
	if len(slNames) == 0 {
		return
	}
	pService.pRouter.Emit("toast", map[string]any{
		"kind": "info",
		"text": i18n.T("be.cred.keyRepaired", "count", strconv.Itoa(len(slNames)), "names", strings.Join(slNames, ", ")),
	})
}

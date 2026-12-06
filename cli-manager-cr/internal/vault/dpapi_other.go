//go:build !windows && !darwin

package vault

import (
	"dariterm/internal/i18n"
)

// G_bOsUnlockSupported 는 이 플랫폼에서 OS 잠금 해제를 쓸 수 없음을 나타낸다 (1차 범위는 Windows).
const G_bOsUnlockSupported = false

// G_cszOsUnlockKind 는 쓰이지 않는다 (G_bOsUnlockSupported 가 false 면 상태에 넣지 않는다).
const G_cszOsUnlockKind = ""

// osWrappedOf 는 쓰지 않는 자리다 — 값을 비워 두기만 한다.
func osWrappedOf(pfile *vaultFile) *string { return &pfile.M_szOsWrappedWin }

var errOsUnlockUnsupported = i18n.NewError("be.vault.osUnsupported")

// dpapiProtect 는 이 플랫폼에서 항상 실패한다.
func dpapiProtect(bPlain []byte) ([]byte, error) {
	return nil, errOsUnlockUnsupported
}

// dpapiUnprotect 는 이 플랫폼에서 항상 실패한다.
func dpapiUnprotect(bCipher []byte) ([]byte, error) {
	return nil, errOsUnlockUnsupported
}

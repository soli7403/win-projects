//go:build darwin

package vault

import (
	"bytes"
	"os"
	"testing"
)

// TestDarwinKeychainRoundTrip 은 실제 로그인 키체인에 시험용 항목을 만들어 감싸기·풀기를 본다.
// 사용자의 키체인을 건드리므로 DARITERM_KEYCHAIN_TEST=1 일 때만 돌고, 시험용 계정 이름을 쓰며 끝나면 지운다.
func TestDarwinKeychainRoundTrip(t *testing.T) {
	if os.Getenv("DARITERM_KEYCHAIN_TEST") != "1" {
		t.Skip("DARITERM_KEYCHAIN_TEST=1 일 때만 실제 키체인을 쓴다")
	}
	szSaved := g_szKeychainAccount
	g_szKeychainAccount = "os-unlock-key-test"
	defer func() {
		if errDelete := keychainDelete(); errDelete != nil {
			t.Errorf("시험 항목 정리 실패: %v", errDelete)
		}
		g_szKeychainAccount = szSaved
	}()
	_ = keychainDelete()

	if _, errNone := dpapiUnprotect(make([]byte, 64)); errNone == nil {
		t.Fatal("키체인 항목이 없는데 풀렸습니다")
	}
	bVaultKey := bytes.Repeat([]byte{7}, g_ciKeyLen)
	bWrapped, errProtect := dpapiProtect(bVaultKey)
	if errProtect != nil {
		t.Fatalf("dpapiProtect: %v", errProtect)
	}
	bGot, errUnprotect := dpapiUnprotect(bWrapped)
	if errUnprotect != nil || !bytes.Equal(bGot, bVaultKey) {
		t.Fatalf("dpapiUnprotect = %v, %v", bGot, errUnprotect)
	}
	// 두 번째 감싸기는 같은 감쌈 키를 다시 쓴다(항목이 늘지 않는다) — 앞의 값도 계속 풀려야 한다.
	if _, errAgain := dpapiProtect(bVaultKey); errAgain != nil {
		t.Fatalf("두 번째 dpapiProtect: %v", errAgain)
	}
	if _, errOld := dpapiUnprotect(bWrapped); errOld != nil {
		t.Fatalf("앞서 감싼 값이 풀리지 않습니다: %v", errOld)
	}
	bWrapped[len(bWrapped)-1] ^= 0xFF
	if _, errBad := dpapiUnprotect(bWrapped); errBad == nil {
		t.Fatal("변조한 값이 풀렸습니다")
	}
}

// TestDarwinOsWrappedField 는 맥이 osWrappedMac 필드를 쓰고 kind 가 macos 인지 본다.
func TestDarwinOsWrappedField(t *testing.T) {
	file := vaultFile{}
	*osWrappedOf(&file) = "x"
	if file.M_szOsWrappedMac != "x" || file.M_szOsWrappedWin != "" {
		t.Fatalf("맥 필드가 아닙니다: %+v", file)
	}
	if G_cszOsUnlockKind != "macos" {
		t.Fatalf("kind = %q", G_cszOsUnlockKind)
	}
}

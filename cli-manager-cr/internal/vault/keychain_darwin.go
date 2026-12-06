//go:build darwin

package vault

/*
#cgo LDFLAGS: -framework Security -framework CoreFoundation
#include <stdlib.h>
#include <string.h>
#include <Security/Security.h>

// dtKeychainQuery 는 서비스·계정으로 일반 암호 항목을 찾는 질의를 만든다 (부른 쪽이 CFRelease).
static CFMutableDictionaryRef dtKeychainQuery(const char *pService, const char *pAccount) {
	CFMutableDictionaryRef pQuery = CFDictionaryCreateMutable(NULL, 0, &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
	CFStringRef szService = CFStringCreateWithCString(NULL, pService, kCFStringEncodingUTF8);
	CFStringRef szAccount = CFStringCreateWithCString(NULL, pAccount, kCFStringEncodingUTF8);
	if (pQuery == NULL || szService == NULL || szAccount == NULL) {
		if (pQuery != NULL) CFRelease(pQuery);
		if (szService != NULL) CFRelease(szService);
		if (szAccount != NULL) CFRelease(szAccount);
		return NULL;
	}
	CFDictionarySetValue(pQuery, kSecClass, kSecClassGenericPassword);
	CFDictionarySetValue(pQuery, kSecAttrService, szService);
	CFDictionarySetValue(pQuery, kSecAttrAccount, szAccount);
	CFRelease(szService);
	CFRelease(szAccount);
	return pQuery;
}

// dtKeychainRead 는 항목의 값을 malloc 한 버퍼로 돌려준다 (Go 가 free). 반환은 OSStatus.
static int dtKeychainRead(const char *pService, const char *pAccount, void **ppOut, int *piLen) {
	*ppOut = NULL;
	*piLen = 0;
	CFMutableDictionaryRef pQuery = dtKeychainQuery(pService, pAccount);
	if (pQuery == NULL) {
		return (int)errSecAllocate;
	}
	CFDictionarySetValue(pQuery, kSecReturnData, kCFBooleanTrue);
	CFDictionarySetValue(pQuery, kSecMatchLimit, kSecMatchLimitOne);
	CFTypeRef pResult = NULL;
	OSStatus iStatus = SecItemCopyMatching(pQuery, &pResult);
	CFRelease(pQuery);
	if (iStatus != errSecSuccess) {
		return (int)iStatus;
	}
	if (pResult == NULL || CFGetTypeID(pResult) != CFDataGetTypeID()) {
		if (pResult != NULL) {
			CFRelease(pResult);
		}
		return (int)errSecDecode;
	}
	CFIndex iLen = CFDataGetLength((CFDataRef)pResult);
	if (iLen > 0) {
		*ppOut = malloc((size_t)iLen);
		if (*ppOut == NULL) {
			CFRelease(pResult);
			return (int)errSecAllocate;
		}
		memcpy(*ppOut, CFDataGetBytePtr((CFDataRef)pResult), (size_t)iLen);
		*piLen = (int)iLen;
	}
	CFRelease(pResult);
	return 0;
}

// dtKeychainAdd 는 항목을 새로 만든다. 반환은 OSStatus (이미 있으면 errSecDuplicateItem).
static int dtKeychainAdd(const char *pService, const char *pAccount, const char *pLabel, const void *pData, int iLen) {
	CFMutableDictionaryRef pQuery = dtKeychainQuery(pService, pAccount);
	if (pQuery == NULL) {
		return (int)errSecAllocate;
	}
	CFDataRef pValue = CFDataCreate(NULL, (const UInt8 *)pData, (CFIndex)iLen);
	CFStringRef szLabel = CFStringCreateWithCString(NULL, pLabel, kCFStringEncodingUTF8);
	if (pValue == NULL || szLabel == NULL) {
		if (pValue != NULL) CFRelease(pValue);
		if (szLabel != NULL) CFRelease(szLabel);
		CFRelease(pQuery);
		return (int)errSecAllocate;
	}
	CFDictionarySetValue(pQuery, kSecValueData, pValue);
	CFDictionarySetValue(pQuery, kSecAttrLabel, szLabel);
	OSStatus iStatus = SecItemAdd(pQuery, NULL);
	CFRelease(pValue);
	CFRelease(szLabel);
	CFRelease(pQuery);
	return (int)iStatus;
}

// dtKeychainDelete 는 항목을 지운다. 반환은 OSStatus.
static int dtKeychainDelete(const char *pService, const char *pAccount) {
	CFMutableDictionaryRef pQuery = dtKeychainQuery(pService, pAccount);
	if (pQuery == NULL) {
		return (int)errSecAllocate;
	}
	OSStatus iStatus = SecItemDelete(pQuery);
	CFRelease(pQuery);
	return (int)iStatus;
}
*/
import "C"

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"dariterm/internal/i18n"
	"unsafe"
)

// macOS 의 OS 잠금 해제 (data/vault.md §7, D205).
// 로그인 키체인의 일반 암호 항목에 무작위 32바이트 "감쌈 키" 를 두고, 볼트 키를 그 키로 AES-256-GCM 감싸
// vault.json 의 osWrappedMac 에 둔다. 키체인은 맥 로그인 계정 암호로 보호되고, 비밀값은 명령줄 인자로 넘기지 않는다.
// (함수 이름 dpapiProtect·dpapiUnprotect 는 Windows 판과 맞춘 것이다.)

// G_bOsUnlockSupported 는 이 플랫폼에서 OS 잠금 해제(키체인)를 쓸 수 있는지 나타낸다.
const G_bOsUnlockSupported = true

// G_cszOsUnlockKind 는 OS 잠금 해제 방식 이름이다 (화면이 문구를 고른다).
const G_cszOsUnlockKind = "macos"

const (
	g_cszKeychainService = "DariTerm"
	g_cszKeychainLabel   = "DariTerm app unlock key"
	g_cszOsWrapAad       = "os-unlock-mac"
	g_ciErrSecNotFound   = -25300 // errSecItemNotFound
	g_ciErrSecDuplicate  = -25299 // errSecDuplicateItem
)

// g_szKeychainAccount 는 키체인 항목의 계정 이름이다 (시험은 다른 이름을 쓴다).
var g_szKeychainAccount = "os-unlock-key"

// osWrappedOf 는 이 OS 의 감싼 볼트 키 필드(osWrappedMac)를 가리킨다.
func osWrappedOf(pfile *vaultFile) *string { return &pfile.M_szOsWrappedMac }

// keychainError 는 키체인 상태 코드를 오류로 바꾼다.
func keychainError(iStatus int) error {
	return i18n.Errorf("be.vault.keychain", nil, "code", iStatus)
}

// keychainRead 는 감쌈 키를 읽는다. 없으면 (nil, false, nil).
func keychainRead() ([]byte, bool, error) {
	pService := C.CString(g_cszKeychainService)
	defer C.free(unsafe.Pointer(pService))
	pAccount := C.CString(g_szKeychainAccount)
	defer C.free(unsafe.Pointer(pAccount))
	var pOut unsafe.Pointer
	var iLen C.int
	iStatus := int(C.dtKeychainRead(pService, pAccount, &pOut, &iLen))
	if iStatus == g_ciErrSecNotFound {
		return nil, false, nil
	}
	if iStatus != 0 {
		return nil, false, keychainError(iStatus)
	}
	if pOut == nil {
		return nil, true, nil
	}
	defer func() {
		C.memset(pOut, 0, C.size_t(iLen)) // C 힙에 감쌈 키가 남지 않게
		C.free(pOut)
	}()
	return C.GoBytes(pOut, iLen), true, nil
}

// keychainAdd 는 감쌈 키 항목을 만든다. 이미 있으면 g_ciErrSecDuplicate 상태 오류.
func keychainAdd(bKey []byte) int {
	pService := C.CString(g_cszKeychainService)
	defer C.free(unsafe.Pointer(pService))
	pAccount := C.CString(g_szKeychainAccount)
	defer C.free(unsafe.Pointer(pAccount))
	pLabel := C.CString(g_cszKeychainLabel)
	defer C.free(unsafe.Pointer(pLabel))
	pData := C.CBytes(bKey)
	defer func() {
		C.memset(pData, 0, C.size_t(len(bKey)))
		C.free(pData)
	}()
	return int(C.dtKeychainAdd(pService, pAccount, pLabel, pData, C.int(len(bKey))))
}

// keychainDelete 는 감쌈 키 항목을 지운다 (시험 정리용). 없으면 nil.
func keychainDelete() error {
	pService := C.CString(g_cszKeychainService)
	defer C.free(unsafe.Pointer(pService))
	pAccount := C.CString(g_szKeychainAccount)
	defer C.free(unsafe.Pointer(pAccount))
	if iStatus := int(C.dtKeychainDelete(pService, pAccount)); iStatus != 0 && iStatus != g_ciErrSecNotFound {
		return keychainError(iStatus)
	}
	return nil
}

// wrapKey 는 감쌈 키를 돌려준다. bCreate 면 없을 때 새로 만들어 키체인에 넣는다.
func wrapKey(bCreate bool) ([]byte, error) {
	bKey, bFound, errRead := keychainRead()
	if errRead != nil {
		return nil, errRead
	}
	if bFound && len(bKey) == g_ciKeyLen {
		return bKey, nil
	}
	if bFound || !bCreate {
		// 길이가 틀린 항목은 쓰지 않는다 (덮어쓰면 다른 데이터 폴더의 감싼 값이 풀리지 않게 된다).
		return nil, errOsUnlockUnavailable
	}
	bNew, errNew := newRandomKey()
	if errNew != nil {
		return nil, errNew
	}
	if iStatus := keychainAdd(bNew); iStatus != 0 {
		wipe(bNew)
		if iStatus == g_ciErrSecDuplicate {
			// 그 사이 다른 실행이 먼저 만들었다 — 그것을 쓴다.
			return wrapKey(false)
		}
		return nil, keychainError(iStatus)
	}
	return bNew, nil
}

var errOsUnlockUnavailable = i18n.NewError("be.vault.osUnsupported")

// newGcm 은 감쌈 키의 AES-256-GCM 을 만든다.
func newGcm(bKey []byte) (cipher.AEAD, error) {
	block, errAes := aes.NewCipher(bKey)
	if errAes != nil {
		return nil, errAes
	}
	return cipher.NewGCM(block)
}

// dpapiProtect 는 bPlain(볼트 키)을 키체인의 감쌈 키로 감싼다. 결과는 nonce ‖ 암호문 ‖ 태그.
func dpapiProtect(bPlain []byte) ([]byte, error) {
	bKey, errKey := wrapKey(true)
	if errKey != nil {
		return nil, errKey
	}
	defer wipe(bKey)
	aead, errGcm := newGcm(bKey)
	if errGcm != nil {
		return nil, errGcm
	}
	bNonce := make([]byte, aead.NonceSize())
	if _, errRand := rand.Read(bNonce); errRand != nil {
		return nil, errRand
	}
	return aead.Seal(bNonce, bNonce, bPlain, []byte(g_cszOsWrapAad)), nil
}

// dpapiUnprotect 는 dpapiProtect 의 결과를 푼다. 키체인 항목이 없거나 값이 맞지 않으면 오류.
func dpapiUnprotect(bCipher []byte) ([]byte, error) {
	bKey, errKey := wrapKey(false)
	if errKey != nil {
		return nil, errKey
	}
	defer wipe(bKey)
	aead, errGcm := newGcm(bKey)
	if errGcm != nil {
		return nil, errGcm
	}
	if len(bCipher) < aead.NonceSize()+aead.Overhead() {
		return nil, errCipherShort
	}
	iNonce := aead.NonceSize()
	return aead.Open(nil, bCipher[:iNonce], bCipher[iNonce:], []byte(g_cszOsWrapAad))
}

//go:build darwin

package app

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation -framework ApplicationServices
#include <IOKit/IOKitLib.h>
#include <CoreFoundation/CoreFoundation.h>
#include <ApplicationServices/ApplicationServices.h>

// dtIdleNanos 는 마지막 키보드·마우스 입력 이후 나노초다 (IOHIDSystem 의 HIDIdleTime). 모르면 -1.
static long long dtIdleNanos(void) {
	io_iterator_t hIter = 0;
	if (IOServiceGetMatchingServices(MACH_PORT_NULL, IOServiceMatching("IOHIDSystem"), &hIter) != KERN_SUCCESS) {
		return -1;
	}
	io_registry_entry_t hEntry = IOIteratorNext(hIter);
	IOObjectRelease(hIter);
	if (hEntry == 0) {
		return -1;
	}
	long long llNanos = -1;
	CFTypeRef pValue = IORegistryEntryCreateCFProperty(hEntry, CFSTR("HIDIdleTime"), kCFAllocatorDefault, 0);
	if (pValue != NULL) {
		if (CFGetTypeID(pValue) == CFNumberGetTypeID()) {
			CFNumberGetValue((CFNumberRef)pValue, kCFNumberSInt64Type, &llNanos);
		} else if (CFGetTypeID(pValue) == CFDataGetTypeID() && CFDataGetLength((CFDataRef)pValue) == sizeof(llNanos)) {
			CFDataGetBytes((CFDataRef)pValue, CFRangeMake(0, sizeof(llNanos)), (UInt8 *)&llNanos);
		}
		CFRelease(pValue);
	}
	IOObjectRelease(hEntry);
	return llNanos;
}

// dtScreenLocked 는 로그인 세션의 화면이 잠겼으면 1, 아니면 0, 모르면 -1.
static int dtScreenLocked(void) {
	CFDictionaryRef pSession = CGSessionCopyCurrentDictionary();
	if (pSession == NULL) {
		return -1;
	}
	int iLocked = 0;
	CFTypeRef pValue = CFDictionaryGetValue(pSession, CFSTR("CGSSessionScreenIsLocked"));
	if (pValue != NULL && CFGetTypeID(pValue) == CFBooleanGetTypeID() && CFBooleanGetValue((CFBooleanRef)pValue)) {
		iLocked = 1;
	}
	CFRelease(pSession);
	return iLocked;
}
*/
import "C"

// macOS 의 자리 비움·화면 잠금 감지 (lifecycle.md §2, D206). 자동 잠금이 Windows 와 같은 규칙으로 동작한다.

// g_ciNanosPerMilli 는 나노초 → 밀리초 나눗수다.
const g_ciNanosPerMilli = 1000000

// idleMillisOS 는 마지막 키보드·마우스 입력 이후 밀리초를 돌려준다. 알 수 없으면 bOk=false.
func idleMillisOS() (int64, bool) {
	i64Nanos := int64(C.dtIdleNanos())
	if i64Nanos < 0 {
		return 0, false
	}
	return i64Nanos / g_ciNanosPerMilli, true
}

// desktopLockedOS 는 로그인 화면이 잠겼는지(잠금 화면·사용자 전환) 본다. 모르면 잠기지 않은 것으로 본다.
func desktopLockedOS() bool {
	return C.dtScreenLocked() == 1
}

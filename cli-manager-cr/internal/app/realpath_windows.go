//go:build windows

package app

import (
	"strings"

	"golang.org/x/sys/windows"
)

// realPath 는 경로를 열어 그것이 실제로 가리키는 경로를 얻는다 — 심볼릭 링크와 junction(폴더 연결)을 모두 푼다.
// Go 1.23 부터 filepath.EvalSymlinks 는 Windows 의 junction 을 풀지 않으므로(`C:\Documents and Settings`,
// 사용자 폴더의 `Application Data` 등) AI 연결의 보호 경로 검사에는 이것을 쓴다 (D220).
// 없는 경로·열 수 없는 경로는 오류, 네트워크 공유로 풀리면 errRealNetwork.
func realPath(szPath string) (string, error) {
	pName, errName := windows.UTF16PtrFromString(szPath)
	if errName != nil {
		return "", errName
	}
	// 접근 권한 0(속성만) + BACKUP_SEMANTICS(폴더도 연다). 링크는 따라간다.
	hFile, errOpen := windows.CreateFile(pName, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if errOpen != nil {
		return "", errOpen
	}
	defer windows.CloseHandle(hFile)
	slBuf := make([]uint16, 512)
	for {
		u32Len, errFinal := windows.GetFinalPathNameByHandle(hFile, &slBuf[0], uint32(len(slBuf)), 0)
		if errFinal != nil {
			return "", errFinal
		}
		if u32Len < uint32(len(slBuf)) {
			slBuf = slBuf[:u32Len]
			break
		}
		slBuf = make([]uint16, u32Len+1)
	}
	szReal := windows.UTF16ToString(slBuf)
	if strings.HasPrefix(szReal, `\\?\UNC\`) {
		return "", errRealNetwork
	}
	szReal = strings.TrimPrefix(szReal, `\\?\`)
	if len(szReal) < 2 || szReal[1] != ':' { // 드라이브 글자가 아닌 볼륨(장치 경로)
		return "", errRealNetwork
	}
	return szReal, nil
}

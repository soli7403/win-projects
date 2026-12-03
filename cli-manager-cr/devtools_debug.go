//go:build !production

package main

import (
	"os"
	"strconv"
)

// debugBrowserArgs 는 개발 빌드(production 태그 없음)에서만 WebView2 원격 디버그 포트를 연다 —
// 화면 자동 확인(Edge/Playwright 를 CDP 로 붙이기)용. 환경 변수 DARITERM_DEVTOOLS_PORT 에 포트 번호가 있을 때만.
// 운영 빌드(tools/build.ps1, -tags production)에는 이 파일이 들어가지 않는다(devtools_prod.go).
func debugBrowserArgs() []string {
	szPort := os.Getenv("DARITERM_DEVTOOLS_PORT")
	if iPort, errAtoi := strconv.Atoi(szPort); errAtoi == nil && iPort > 0 && iPort < 65536 {
		return []string{"--remote-debugging-port=" + szPort}
	}
	return nil
}

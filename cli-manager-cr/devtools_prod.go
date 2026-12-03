//go:build production

package main

// debugBrowserArgs 는 운영 빌드에서는 아무것도 열지 않는다 (devtools_debug.go 참고).
func debugBrowserArgs() []string { return nil }

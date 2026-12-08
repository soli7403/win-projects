//go:build !windows

package app

import "path/filepath"

// realPath 는 경로의 링크를 모두 푼 실제 경로다. 없는 경로면 오류 (Windows 쪽은 realpath_windows.go).
func realPath(szPath string) (string, error) {
	return filepath.EvalSymlinks(szPath)
}

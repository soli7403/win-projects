//go:build darwin

package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// 맥 PATH 보충 (D211, KI-027):
// Finder·Dock 으로 띄운 맥 앱은 launchd 의 짧은 PATH(/usr/bin:/bin:/usr/sbin:/sbin)를 받는다. 그래서 앱이 실행하는 외부 명령 —
// AWS 가져오기의 `aws`, 프록시 명령(`/bin/sh -c`)의 `cloudflared`·`ncat` 등 — 이 Homebrew·/usr/local 에 설치돼 있어도 찾지 못한다.
// 시작할 때 맥 터미널이 쓰는 목록(/etc/paths, /etc/paths.d/*)과 Homebrew 폴더 가운데 실제로 있는 폴더를 PATH 뒤에 덧붙인다
// (앞에 두면 시스템 명령이 가려질 수 있다). 로컬 터미널은 로그인 셸이 PATH 를 다시 만들므로 영향이 없다.

// g_cszEtcPaths·g_cszEtcPathsDir 은 맥의 path_helper 가 읽는 PATH 목록 파일·폴더다.
const (
	g_cszEtcPaths    = "/etc/paths"
	g_cszEtcPathsDir = "/etc/paths.d"
)

// g_slMacExtraPaths 는 /etc/paths 에 없을 수 있는 Homebrew 폴더다(Apple Silicon 은 /opt/homebrew, Intel 은 /usr/local).
var g_slMacExtraPaths = []string{"/opt/homebrew/bin", "/opt/homebrew/sbin", "/usr/local/bin", "/usr/local/sbin"}

// extendMacPath 는 프로세스의 PATH 에 맥의 일반 명령 폴더를 덧붙인다. 실패해도 PATH 를 그대로 둔다.
func extendMacPath() {
	slCandidates := readPathList(g_cszEtcPaths)
	slFiles, errGlob := filepath.Glob(filepath.Join(g_cszEtcPathsDir, "*"))
	if errGlob == nil {
		sort.Strings(slFiles) // path_helper 처럼 이름 순서
		for _, szFile := range slFiles {
			slCandidates = append(slCandidates, readPathList(szFile)...)
		}
	}
	slCandidates = append(slCandidates, g_slMacExtraPaths...)
	szMerged := mergePathList(os.Getenv("PATH"), slCandidates, isDirPath)
	if szMerged != os.Getenv("PATH") {
		_ = os.Setenv("PATH", szMerged) // 실패하면 짧은 PATH 그대로 — 외부 명령을 못 찾을 뿐이다
	}
}

// readPathList 는 PATH 목록 파일(한 줄에 폴더 하나)을 읽는다. 빈 줄·# 주석은 건너뛰고, 읽을 수 없으면 빈 목록이다.
func readPathList(szFile string) []string {
	byData, errRead := os.ReadFile(szFile)
	if errRead != nil {
		return nil
	}
	var slOut []string
	for _, szLine := range strings.Split(string(byData), "\n") {
		szLine = strings.TrimSpace(szLine)
		if szLine == "" || strings.HasPrefix(szLine, "#") {
			continue
		}
		slOut = append(slOut, szLine)
	}
	return slOut
}

// isDirPath 는 경로가 있는 폴더인지다.
func isDirPath(szPath string) bool {
	pInfo, errStat := os.Stat(szPath)
	return errStat == nil && pInfo.IsDir()
}

// mergePathList 는 szPath(콜론으로 나눈 목록) 뒤에 slExtra 가운데 절대 경로이고 fnIsDir 가 참이며 아직 없는 폴더를 차례로 붙인다.
// szPath 가 비면 붙인 폴더만으로 만든다.
func mergePathList(szPath string, slExtra []string, fnIsDir func(string) bool) string {
	mSeen := map[string]bool{}
	var slOut []string
	for _, szDir := range strings.Split(szPath, string(os.PathListSeparator)) {
		if szDir == "" {
			continue
		}
		slOut = append(slOut, szDir)
		mSeen[filepath.Clean(szDir)] = true
	}
	for _, szDir := range slExtra {
		if !filepath.IsAbs(szDir) {
			continue
		}
		szClean := filepath.Clean(szDir)
		if mSeen[szClean] || !fnIsDir(szClean) {
			continue
		}
		mSeen[szClean] = true
		slOut = append(slOut, szClean)
	}
	return strings.Join(slOut, string(os.PathListSeparator))
}

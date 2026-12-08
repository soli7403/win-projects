//go:build windows

package app

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 로컬 터미널의 sftp.cwd (file-panel.md §2.6, D217): 실제 셸(ConPTY)을 띄워
//   - 화면이 프롬프트에서 읽어 넘긴 폴더가 실제 폴더면 그것을 돌려주고,
//   - 없는 폴더를 넘기면 쓰지 않으며,
//   - 프로그램이 도는 중이면(화면에 프롬프트가 없음) 셸 프로세스에서 읽은 폴더를 돌려준다.
func TestSftpCwdLocalTerminal(t *testing.T) {
	em := &testEmitter{chAsk: make(chan map[string]any, 8), chToast: make(chan map[string]any, 8)}
	pService, errNew := NewService(t.TempDir(), em)
	if errNew != nil {
		t.Fatal(errNew)
	}
	pRouter := pService.Router()
	realTemp := func() string {
		szDir, errEval := filepath.EvalSymlinks(t.TempDir())
		if errEval != nil {
			t.Fatal(errEval)
		}
		return szDir
	}
	szStart, szOther := realTemp(), realTemp()
	jsonOf := func(anyValue any) string {
		bJson, _ := json.Marshal(anyValue)
		return string(bJson)
	}

	szInfo, errOpen := pRouter.Invoke("session.open", `[{"adhoc":{"host":"","protocol":"local","cwd":`+jsonOf(szStart)+`}}]`)
	if errOpen != nil {
		t.Fatal(errOpen)
	}
	var info struct {
		M_szId string `json:"id"`
	}
	_ = json.Unmarshal([]byte(szInfo), &info)
	if info.M_szId == "" {
		t.Fatalf("세션 id 없음: %s", szInfo)
	}
	defer func() { _, _ = pRouter.Invoke("session.close", `["`+info.M_szId+`"]`) }()
	deadline := time.Now().Add(15 * time.Second)
	for {
		pSession, errGet := pService.pSessions.Get(info.M_szId)
		if errGet == nil && pSession.Snapshot().M_szState == "connected" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("connected 상태가 되지 않음")
		}
		time.Sleep(20 * time.Millisecond)
	}
	cwdOf := func(szHint string) string {
		t.Helper()
		szOut, errCwd := pRouter.Invoke("sftp.cwd", `["`+info.M_szId+`",`+jsonOf(szHint)+`]`)
		if errCwd != nil {
			t.Fatalf("sftp.cwd 오류: %v", errCwd)
		}
		var szDir string
		_ = json.Unmarshal([]byte(szOut), &szDir)
		return szDir
	}
	same := func(szA string, szB string) bool {
		return strings.EqualFold(filepath.Clean(szA), filepath.Clean(szB))
	}

	// 1) 화면의 프롬프트에서 읽은 폴더(끝의 `\` 는 정리된다).
	if szGot := cwdOf(szOther + `\`); !same(szGot, szOther) || strings.HasSuffix(szGot, `\`) {
		t.Fatalf("프롬프트 폴더: %q, 기대 %q", szGot, szOther)
	}
	// 2) 없는 폴더·상대 경로는 쓰지 않는다 — 셸에서 읽은 값(PowerShell 프롬프트면 빈 글자, cmd 면 시작 폴더).
	for _, szBad := range []string{filepath.Join(szOther, "no-such-dir"), "work"} {
		if szGot := cwdOf(szBad); szGot != "" && !same(szGot, szStart) {
			t.Fatalf("잘못된 폴더 %q 를 넘겼는데 %q", szBad, szGot)
		}
	}
	// 3) 프로그램이 도는 중: 화면에 프롬프트가 없어 빈 값을 넘겨도 셸에서 읽는다.
	pService.TermInput(info.M_szId, `cd "`+szOther+`"`+"\r")
	pService.TermInput(info.M_szId, "ping -n 8 127.0.0.1\r")
	deadline = time.Now().Add(20 * time.Second)
	for !same(cwdOf(""), szOther) {
		if time.Now().After(deadline) {
			t.Fatalf("프로그램이 도는 중: %q, 기대 %q", cwdOf(""), szOther)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

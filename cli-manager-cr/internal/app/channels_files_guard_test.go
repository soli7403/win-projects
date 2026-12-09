package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dariterm/internal/sftpfs"
	"dariterm/internal/vault"
)

// 독립 red team 검증(2026-12-09)에서 나온 문제의 회귀 시험 — 편집·비교 채널의 경계.

// 앱이 잠겨 있으면 파일 내용을 읽고 쓰는 채널은 거절한다. 풀면 다시 된다.
func TestFilesChannelsRefuseWhileLocked(t *testing.T) {
	pService, _, pHost, szId, szDir := filesSetup(t)
	szFile, szOther := filepath.Join(szDir, "secret.conf"), filepath.Join(szDir, "other.conf")
	filesWrite(t, szFile, []byte("token = abc\n"))
	filesWrite(t, szOther, []byte("token = xyz\n"))
	pRouter := pService.Router()
	if _, errSetup := pRouter.Invoke("vault.setup", `["correct-horse-1"]`); errSetup != nil {
		t.Fatal(errSetup)
	}
	if _, errLock := pRouter.Invoke("vault.lock", "[]"); errLock != nil {
		t.Fatal(errLock)
	}
	pHost.mtxData.Lock()
	pHost.szSaveAs = filepath.Join(szDir, "leak.txt")
	pHost.mtxData.Unlock()
	ref, refOther := filesRef(szId, szFile), filesRef(szId, szOther)
	save := map[string]any{"text": "pwned\n", "encoding": "utf-8", "eol": "lf", "name": "a.txt"}
	for szChannel, slArgs := range map[string][]any{
		"editor.open":    {ref},
		"edit.open":      {ref, ""},
		"edit.save":      {ref, save},
		"edit.saveLocal": {save},
		"compare.probe":  {ref, refOther},
		"compare.open":   {map[string]any{"a": ref, "b": refOther, "mode": "text", "isDir": false}},
		"compare.text":   {ref, refOther, "", ""},
		"compare.binary": {ref, refOther, true, "job-1"},
		"compare.tree":   {filesRef(szId, szDir), filesRef(szId, szDir), "text", "job-2"},
	} {
		errCall := filesCall(t, pService, szChannel, nil, slArgs...)
		if !errors.Is(errCall, vault.ErrLocked) {
			t.Errorf("%s: 잠겼는데 거절하지 않았다: %v", szChannel, errCall)
		}
	}
	if bGot, _ := os.ReadFile(szFile); string(bGot) != "token = abc\n" {
		t.Errorf("잠긴 동안 파일이 바뀌었다: %q", bGot)
	}
	if _, errLeak := os.Stat(filepath.Join(szDir, "leak.txt")); errLeak == nil {
		t.Error("잠긴 동안 이 PC 에 사본을 썼다")
	}
	if iEditor, iCompare := pHost.opened(); iEditor != 0 || iCompare != 0 {
		t.Errorf("잠긴 동안 창을 띄웠다: %d %d", iEditor, iCompare)
	}
	// 풀면 다시 된다
	if _, errUnlock := pRouter.Invoke("vault.unlock", `["correct-horse-1"]`); errUnlock != nil {
		t.Fatal(errUnlock)
	}
	var opened struct {
		M_File sftpfs.TextFile `json:"file"`
	}
	if errOpen := filesCall(t, pService, "edit.open", &opened, ref, ""); errOpen != nil || opened.M_File.M_szText != "token = abc\n" {
		t.Errorf("푼 뒤: %v %+v", errOpen, opened.M_File)
	}
}

// 저장: 연 때의 내용 해시를 돌려보내면 같은 시각·크기의 변경도 잡는다. 저장 결과의 해시로 이어서 저장한다.
func TestEditSaveChecksContentHash(t *testing.T) {
	pService, _, _, szId, szDir := filesSetup(t)
	szFile := filepath.Join(szDir, "app.conf")
	filesWrite(t, szFile, []byte("port=1\n"))
	var opened struct {
		M_File sftpfs.TextFile `json:"file"`
	}
	if errOpen := filesCall(t, pService, "edit.open", &opened, filesRef(szId, szFile), ""); errOpen != nil || len(opened.M_File.M_szSum) != 64 {
		t.Fatalf("%v %+v", errOpen, opened.M_File)
	}
	info, _ := os.Stat(szFile)
	filesWrite(t, szFile, []byte("port=2\n"))
	_ = os.Chtimes(szFile, info.ModTime(), info.ModTime())

	var res editSaveResult
	args := map[string]any{"text": "port=9\n", "encoding": "utf-8", "eol": "lf", "check": true, "mtime": opened.M_File.M_i64Mtime, "size": opened.M_File.M_i64Size, "sum": opened.M_File.M_szSum}
	if errSave := filesCall(t, pService, "edit.save", &res, filesRef(szId, szFile), args); errSave != nil || res.M_szConflict != "changed" {
		t.Fatalf("같은 시각·크기의 변경: %+v %v", res, errSave)
	}
	// [덮어쓰기] → 결과의 해시로 다시 저장
	delete(args, "check")
	res = editSaveResult{}
	if errSave := filesCall(t, pService, "edit.save", &res, filesRef(szId, szFile), args); errSave != nil || !res.M_bOk || len(res.M_szSum) != 64 || res.M_szPath != szFile {
		t.Fatalf("덮어쓰기: %+v %v", res, errSave)
	}
	next := map[string]any{"text": "port=10\n", "encoding": "utf-8", "eol": "lf", "check": true, "mtime": res.M_i64Mtime, "size": res.M_i64Size, "sum": res.M_szSum}
	res = editSaveResult{}
	if errSave := filesCall(t, pService, "edit.save", &res, filesRef(szId, szFile), next); errSave != nil || !res.M_bOk {
		t.Fatalf("이어서 저장: %+v %v", res, errSave)
	}
}

// 다른 이름으로 저장: `~` 는 홈으로 풀고, 전체 경로가 아니면 거절한다. 모르는 인코딩·줄 끝도 거절한다.
func TestEditSaveRejectsBadPathAndArgs(t *testing.T) {
	pService, _, _, szId, szDir := filesSetup(t)
	args := map[string]any{"text": "x\n", "encoding": "utf-8", "eol": "lf", "newOnly": true}
	for _, szPath := range []string{"relative.txt", "sub/relative.txt", "./a.txt", "~"} {
		if errSave := filesCall(t, pService, "edit.save", nil, filesRef(szId, szPath), args); errSave == nil {
			t.Errorf("%q 를 받았다", szPath)
		}
	}
	if _, errCwd := os.Stat("relative.txt"); errCwd == nil {
		_ = os.Remove("relative.txt")
		t.Error("상대 경로가 작업 폴더에 써졌다")
	}
	szFile := filepath.Join(szDir, "a.txt")
	for _, mBad := range []map[string]any{
		{"text": "x\n", "encoding": "klingon", "eol": "lf"},
		{"text": "x\n", "encoding": "utf-8", "eol": "cr"},
		{"text": "x\n", "eol": "lf"},
	} {
		if errSave := filesCall(t, pService, "edit.save", nil, filesRef(szId, szFile), mBad); errSave == nil {
			t.Errorf("%v 를 받았다", mBad)
		}
		if errLocal := filesCall(t, pService, "edit.saveLocal", nil, mBad); errLocal == nil {
			t.Errorf("saveLocal 이 %v 를 받았다", mBad)
		}
	}
	if _, errStat := os.Stat(szFile); errStat == nil {
		t.Error("거절했는데 파일을 만들었다")
	}
	// 홈 아래로 푼다 (실제로 쓰지는 않게, 이미 있는 이름에 newOnly 로)
	szHome, errHome := os.UserHomeDir()
	if errHome != nil {
		t.Skip("홈 폴더를 모른다")
	}
	slHome, _ := os.ReadDir(szHome)
	for _, entry := range slHome {
		if entry.Type().IsRegular() {
			var res editSaveResult
			if errSave := filesCall(t, pService, "edit.save", &res, filesRef(szId, "~/"+entry.Name()), args); errSave != nil || res.M_szConflict != "exists" {
				t.Errorf("~/%s: %+v %v", entry.Name(), res, errSave)
			}
			break
		}
	}
}

// 저장하지 않은 파일 수는 0 이상 상한 이하로 맞춘다.
func TestEditorDirtyClamped(t *testing.T) {
	pService, _, _, _, _ := filesSetup(t)
	for iIn, iWant := range map[int]int{-5: 0, 3: 3, 2147483647: g_ciEditorDirtyMax, 4294967297: g_ciEditorDirtyMax} {
		if errDirty := filesCall(t, pService, "editor.dirty", nil, iIn); errDirty != nil || pService.EditorDirtyCount() != iWant {
			t.Errorf("%d → %d (%v)", iIn, pService.EditorDirtyCount(), errDirty)
		}
	}
}

// 취소가 시작 요청보다 먼저 와도 그 작업은 멈춘다. 방식이 틀리면 거절한다.
func TestCompareCancelBeforeStartAndBadMode(t *testing.T) {
	pService, _, _, szId, szDir := filesSetup(t)
	szA, szB := filepath.Join(szDir, "a"), filepath.Join(szDir, "b")
	filesWrite(t, filepath.Join(szA, "f.txt"), []byte("1\n"))
	filesWrite(t, filepath.Join(szB, "f.txt"), []byte("1\n"))
	if errCancel := filesCall(t, pService, "compare.cancel", nil, "job-early"); errCancel != nil {
		t.Fatal(errCancel)
	}
	errTree := filesCall(t, pService, "compare.tree", nil, filesRef(szId, szA), filesRef(szId, szB), "text", "job-early")
	if errTree == nil || !strings.Contains(errTree.Error(), "취소") && !strings.Contains(strings.ToLower(errTree.Error()), "cancel") {
		t.Errorf("먼저 온 취소: %v", errTree)
	}
	// 같은 id 로 다시 하면 돈다 (한 번 쓴 취소는 지운다)
	var tree sftpfs.TreeResult
	if errAgain := filesCall(t, pService, "compare.tree", &tree, filesRef(szId, szA), filesRef(szId, szB), "text", "job-early"); errAgain != nil || tree.M_iSame != 1 {
		t.Errorf("다시: %v %+v", errAgain, tree)
	}
	if errMode := filesCall(t, pService, "compare.tree", nil, filesRef(szId, szA), filesRef(szId, szB), "fuzzy", "job-3"); errMode == nil {
		t.Error("모르는 방식을 받았다")
	}
	if errFile := filesCall(t, pService, "compare.tree", nil, filesRef(szId, filepath.Join(szA, "f.txt")), filesRef(szId, szB), "text", "job-4"); errFile == nil {
		t.Error("파일을 폴더로 비교했다")
	}
	// 기억하는 취소는 쌓이지 않는다
	for iIdx := 0; iIdx < g_ciCanceledKeep*3; iIdx++ {
		_ = filesCall(t, pService, "compare.cancel", nil, "never-"+strings.Repeat("x", iIdx%7)+string(rune('a'+iIdx%26)))
	}
	pService.pFiles.mtxData.Lock()
	iKept := len(pService.pFiles.slCanceled)
	pService.pFiles.mtxData.Unlock()
	if iKept > g_ciCanceledKeep {
		t.Errorf("먼저 온 취소가 %d개 쌓였다", iKept)
	}
}

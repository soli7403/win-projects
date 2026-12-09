package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"dariterm/internal/session"
	"dariterm/internal/sftpfs"
)

// 편집·비교 채널 시험 (spec/behavior/editor.md, compare.md, spec/ipc.md "편집·비교").
// 로컬 터미널 세션(이 PC 의 파일)으로 채널 → sftpfs 까지 실제로 읽고 쓴다.

// filesEmitter 는 이벤트 이름을 모아 두는 가짜 발행기다.
type filesEmitter struct {
	mtxData  sync.Mutex
	slEvents []string
}

func (pEmit *filesEmitter) Emit(szEvent string, anyData ...any) {
	pEmit.mtxData.Lock()
	defer pEmit.mtxData.Unlock()
	pEmit.slEvents = append(pEmit.slEvents, szEvent)
}

func (pEmit *filesEmitter) count(szEvent string) int {
	pEmit.mtxData.Lock()
	defer pEmit.mtxData.Unlock()
	iCount := 0
	for _, szGot := range pEmit.slEvents {
		if szGot == szEvent {
			iCount++
		}
	}
	return iCount
}

// filesHost 는 편집 창·비교 창 노릇을 하는 가짜다.
type filesHost struct {
	mtxData   sync.Mutex
	iEditor   int
	iCompare  int
	szSaveAs  string // 저장 대화상자가 돌려줄 경로 (비면 취소)
	szAskName string // 대화상자에 채워진 이름
}

func (pHost *filesHost) OpenEditorWindow() {
	pHost.mtxData.Lock()
	defer pHost.mtxData.Unlock()
	pHost.iEditor++
}

func (pHost *filesHost) OpenCompareWindow() {
	pHost.mtxData.Lock()
	defer pHost.mtxData.Unlock()
	pHost.iCompare++
}

func (pHost *filesHost) SaveEditorFileAs(szTitle string, szDefaultName string) (string, bool) {
	pHost.mtxData.Lock()
	defer pHost.mtxData.Unlock()
	pHost.szAskName = szDefaultName
	return pHost.szSaveAs, pHost.szSaveAs != ""
}

func (pHost *filesHost) opened() (int, int) {
	pHost.mtxData.Lock()
	defer pHost.mtxData.Unlock()
	return pHost.iEditor, pHost.iCompare
}

// filesSetup 은 로컬 터미널 세션 하나와 가짜 창을 둔 서비스를 만든다. 돌려주는 값: 서비스, 발행기, 창, 세션 id, 시험 폴더.
func filesSetup(t *testing.T) (*Service, *filesEmitter, *filesHost, string, string) {
	t.Helper()
	pEmit := &filesEmitter{}
	pService, errNew := NewService(t.TempDir(), pEmit)
	if errNew != nil {
		t.Fatal(errNew)
	}
	t.Cleanup(func() { _ = pService.Close() })
	pHost := &filesHost{}
	SetFileWindowsHost(pHost)
	t.Cleanup(func() { SetFileWindowsHost(nil) })
	info, _ := mcpOpenShell(t, pService, session.Info{M_szProtocol: "local", M_szTitle: "PowerShell", M_szTarget: "pwsh"})
	return pService, pEmit, pHost, info.M_szId, t.TempDir()
}

// filesArgs 는 인자들을 JSON 배열로 만든다.
func filesArgs(t *testing.T, slArgs ...any) string {
	t.Helper()
	bJson, errJson := json.Marshal(slArgs)
	if errJson != nil {
		t.Fatal(errJson)
	}
	return string(bJson)
}

// filesCall 은 채널을 불러 결과를 pOut 에 푼다. 오류면 그 오류를 돌려준다.
func filesCall(t *testing.T, pService *Service, szChannel string, pOut any, slArgs ...any) error {
	t.Helper()
	szOut, errInvoke := pService.Router().Invoke(szChannel, filesArgs(t, slArgs...))
	if errInvoke != nil {
		return errInvoke
	}
	if pOut != nil {
		if errJson := json.Unmarshal([]byte(szOut), pOut); errJson != nil {
			t.Fatalf("%s: %v (%s)", szChannel, errJson, szOut)
		}
	}
	return nil
}

func filesWrite(t *testing.T, szPath string, bData []byte) {
	t.Helper()
	if errMk := os.MkdirAll(filepath.Dir(szPath), 0o755); errMk != nil {
		t.Fatal(errMk)
	}
	if errWrite := os.WriteFile(szPath, bData, 0o644); errWrite != nil {
		t.Fatal(errWrite)
	}
}

func filesRef(szId string, szPath string) map[string]string {
	return map[string]string{"sessionId": szId, "path": szPath}
}

// 편집 창 열기: 창을 띄우고 대기 목록에 넣는다. 창이 한 번 가져가면 비운다. 열 수 없는 파일은 창을 띄우기 전에 거절한다.
func TestEditorOpenQueuesAndRefuses(t *testing.T) {
	pService, pEmit, pHost, szId, szDir := filesSetup(t)
	szFile := filepath.Join(szDir, "app.conf")
	filesWrite(t, szFile, []byte("port = 8080\n"))

	if errOpen := filesCall(t, pService, "editor.open", nil, filesRef(szId, szFile)); errOpen != nil {
		t.Fatal(errOpen)
	}
	if iEditor, _ := pHost.opened(); iEditor != 1 || pEmit.count("editor.request") != 1 {
		t.Fatalf("창 열기 %d번, 알림 %d번", iEditor, pEmit.count("editor.request"))
	}
	var slTaken []fileSide
	if errTake := filesCall(t, pService, "editor.take", &slTaken); errTake != nil {
		t.Fatal(errTake)
	}
	if len(slTaken) != 1 || slTaken[0].M_szName != "app.conf" || slTaken[0].M_szTitle != "PowerShell" || !slTaken[0].M_bLocal || slTaken[0].M_szPath != szFile {
		t.Fatalf("가져간 것 = %+v", slTaken)
	}
	if errTake := filesCall(t, pService, "editor.take", &slTaken); errTake != nil || len(slTaken) != 0 {
		t.Fatalf("두 번째로 가져간 것 = %+v, %v", slTaken, errTake)
	}

	// 폴더·이진 파일·한도 초과는 거절한다 (창을 띄우지 않는다).
	szBin := filepath.Join(szDir, "a.bin")
	filesWrite(t, szBin, []byte{0x7f, 'E', 'L', 'F', 0, 0, 0, 1})
	szBig := filepath.Join(szDir, "big.log")
	filesWrite(t, szBig, nil)
	if errTrunc := os.Truncate(szBig, sftpfs.G_ciTextMax+1); errTrunc != nil {
		t.Fatal(errTrunc)
	}
	for _, szPath := range []string{szDir, szBin, szBig, filepath.Join(szDir, "none.txt")} {
		if errOpen := filesCall(t, pService, "editor.open", nil, filesRef(szId, szPath)); errOpen == nil {
			t.Fatalf("%s: 거절하지 않았다", szPath)
		}
	}
	if iEditor, _ := pHost.opened(); iEditor != 1 {
		t.Fatalf("거절한 파일에 창을 띄웠다: %d", iEditor)
	}
	// 모르는 세션·빈 경로
	if errOpen := filesCall(t, pService, "editor.open", nil, filesRef("no-such", szFile)); errOpen == nil {
		t.Fatal("모르는 세션을 받았다")
	}
	if errOpen := filesCall(t, pService, "editor.open", nil, filesRef(szId, "")); errOpen == nil {
		t.Fatal("빈 경로를 받았다")
	}
}

// 창이 없으면(등록 전) 열지 못한다고 알린다.
func TestEditorOpenWithoutWindowHost(t *testing.T) {
	pService, _, _, szId, szDir := filesSetup(t)
	SetFileWindowsHost(nil)
	szFile := filepath.Join(szDir, "a.txt")
	filesWrite(t, szFile, []byte("a\n"))
	if errOpen := filesCall(t, pService, "editor.open", nil, filesRef(szId, szFile)); errOpen == nil {
		t.Fatal("창이 없는데 열었다")
	}
}

// 읽기·저장: 인코딩·줄 끝을 지키고, 연 뒤에 바뀐 파일·이미 있는 이름·쓸 수 없는 글자는 오류가 아니라 conflict 로 알린다.
func TestEditOpenAndSave(t *testing.T) {
	pService, _, _, szId, szDir := filesSetup(t)
	szFile := filepath.Join(szDir, "note.txt")
	filesWrite(t, szFile, []byte("first\r\nsecond\r\n"))

	var opened struct {
		M_Side fileSide        `json:"side"`
		M_File sftpfs.TextFile `json:"file"`
	}
	if errOpen := filesCall(t, pService, "edit.open", &opened, filesRef(szId, szFile), ""); errOpen != nil {
		t.Fatal(errOpen)
	}
	if opened.M_File.M_szText != "first\nsecond\n" || opened.M_File.M_szEol != "crlf" || opened.M_File.M_szEncoding != "utf-8" || opened.M_Side.M_szName != "note.txt" {
		t.Fatalf("읽은 것 = %+v", opened)
	}

	save := func(szPath string, mArgs map[string]any) editSaveResult {
		t.Helper()
		var res editSaveResult
		if errSave := filesCall(t, pService, "edit.save", &res, filesRef(szId, szPath), mArgs); errSave != nil {
			t.Fatal(errSave)
		}
		return res
	}
	// 그대로 저장: 줄 끝 CRLF 유지
	res := save(szFile, map[string]any{"text": "first\nsecond\nthird\n", "encoding": "utf-8", "eol": "crlf", "check": true, "mtime": opened.M_File.M_i64Mtime, "size": opened.M_File.M_i64Size})
	if !res.M_bOk || res.M_i64Size != int64(len("first\r\nsecond\r\nthird\r\n")) {
		t.Fatalf("저장 결과 = %+v", res)
	}
	if bGot, _ := os.ReadFile(szFile); string(bGot) != "first\r\nsecond\r\nthird\r\n" {
		t.Fatalf("파일 = %q", bGot)
	}
	// 옛 표식으로 다시 저장하면 "연 뒤에 바뀜" — 파일은 그대로
	if res = save(szFile, map[string]any{"text": "x\n", "encoding": "utf-8", "eol": "lf", "check": true, "mtime": opened.M_File.M_i64Mtime, "size": opened.M_File.M_i64Size}); res.M_bOk || res.M_szConflict != "changed" {
		t.Fatalf("충돌 결과 = %+v", res)
	}
	if bGot, _ := os.ReadFile(szFile); !strings.HasPrefix(string(bGot), "first") {
		t.Fatalf("충돌인데 파일을 썼다: %q", bGot)
	}
	// 확인 없이(덮어쓰기)
	if res = save(szFile, map[string]any{"text": "x\n", "encoding": "utf-8", "eol": "lf"}); !res.M_bOk {
		t.Fatalf("덮어쓰기 결과 = %+v", res)
	}
	// 다른 이름으로: 이미 있으면 exists, 없으면 만든다
	if res = save(szFile, map[string]any{"text": "y\n", "encoding": "utf-8", "eol": "lf", "newOnly": true}); res.M_szConflict != "exists" {
		t.Fatalf("있는 이름 결과 = %+v", res)
	}
	szNew := filepath.Join(szDir, "copy.txt")
	if res = save(szNew, map[string]any{"text": "y\n", "encoding": "utf-8", "eol": "lf", "newOnly": true}); !res.M_bOk {
		t.Fatalf("새 이름 결과 = %+v", res)
	}
	// 그 인코딩으로 쓸 수 없는 글자: 줄·글자를 알리고 쓰지 않는다
	if res = save(szNew, map[string]any{"text": "ok\n한글\n", "encoding": "latin1", "eol": "lf"}); res.M_szConflict != "encoding" || res.M_iLine != 2 || res.M_szChar != "한" {
		t.Fatalf("인코딩 결과 = %+v", res)
	}
	if bGot, _ := os.ReadFile(szNew); string(bGot) != "y\n" {
		t.Fatalf("쓸 수 없는데 파일을 썼다: %q", bGot)
	}
	// CP949 로 저장하고 그 인코딩으로 다시 읽는다
	if res = save(szNew, map[string]any{"text": "한글\n", "encoding": "cp949", "eol": "lf"}); !res.M_bOk || res.M_i64Size != 5 {
		t.Fatalf("cp949 저장 결과 = %+v", res)
	}
	if errOpen := filesCall(t, pService, "edit.open", &opened, filesRef(szId, szNew), "cp949"); errOpen != nil || opened.M_File.M_szText != "한글\n" || opened.M_File.M_bBad {
		t.Fatalf("cp949 로 읽은 것 = %+v, %v", opened.M_File, errOpen)
	}
	// 같은 파일을 UTF-8 로 읽으라고 하면 깨진 글자가 있다고 알린다
	if errOpen := filesCall(t, pService, "edit.open", &opened, filesRef(szId, szNew), "utf-8"); errOpen != nil || !opened.M_File.M_bBad {
		t.Fatalf("utf-8 로 읽은 것 = %+v, %v", opened.M_File, errOpen)
	}

	var encodings struct {
		M_slEncodings []string `json:"encodings"`
		M_iLimit      int      `json:"limit"`
	}
	if errEnc := filesCall(t, pService, "edit.encodings", &encodings); errEnc != nil || len(encodings.M_slEncodings) < 5 || encodings.M_iLimit != sftpfs.G_ciTextMax {
		t.Fatalf("인코딩 목록 = %+v, %v", encodings, errEnc)
	}
}

// 이 PC 에 사본 저장: 저장 대화상자가 준 경로에 쓴다. 취소·쓸 수 없는 글자는 conflict.
func TestEditSaveLocal(t *testing.T) {
	pService, _, pHost, _, szDir := filesSetup(t)
	var res editSaveResult
	// 쓸 수 없는 글자는 대화상자를 띄우기 전에 알린다
	if errSave := filesCall(t, pService, "edit.saveLocal", &res, map[string]any{"text": "한\n", "encoding": "latin1", "eol": "lf", "name": "a.txt"}); errSave != nil || res.M_szConflict != "encoding" || pHost.szAskName != "" {
		t.Fatalf("결과 = %+v, %v, 물은 이름 %q", res, errSave, pHost.szAskName)
	}
	// 취소
	res = editSaveResult{}
	if errSave := filesCall(t, pService, "edit.saveLocal", &res, map[string]any{"text": "a\n", "encoding": "utf-8", "eol": "lf", "name": "../../evil/a.txt"}); errSave != nil || res.M_szConflict != "canceled" {
		t.Fatalf("취소 결과 = %+v, %v", res, errSave)
	}
	// 대화상자에는 폴더를 뗀 이름만 채운다
	if pHost.szAskName != "a.txt" {
		t.Fatalf("대화상자에 채운 이름 = %q", pHost.szAskName)
	}
	szOut := filepath.Join(szDir, "saved.txt")
	pHost.mtxData.Lock()
	pHost.szSaveAs = szOut
	pHost.mtxData.Unlock()
	res = editSaveResult{}
	if errSave := filesCall(t, pService, "edit.saveLocal", &res, map[string]any{"text": "a\nb\n", "encoding": "utf-8-bom", "eol": "crlf", "name": "a.txt"}); errSave != nil || !res.M_bOk || res.M_szPath != szOut {
		t.Fatalf("저장 결과 = %+v, %v", res, errSave)
	}
	if bGot, _ := os.ReadFile(szOut); string(bGot) != "\xEF\xBB\xBFa\r\nb\r\n" {
		t.Fatalf("파일 = %q", bGot)
	}
}

// 저장하지 않은 파일 수: 편집 창이 알리고, 창이 닫히면 0 이 된다.
func TestEditorDirtyCount(t *testing.T) {
	pService, _, _, _, _ := filesSetup(t)
	if pService.EditorDirtyCount() != 0 {
		t.Fatal("처음부터 0 이 아니다")
	}
	if errDirty := filesCall(t, pService, "editor.dirty", nil, 2); errDirty != nil || pService.EditorDirtyCount() != 2 {
		t.Fatalf("수 = %d, %v", pService.EditorDirtyCount(), errDirty)
	}
	pService.EditorWindowClosed()
	if pService.EditorDirtyCount() != 0 {
		t.Fatal("창이 닫혔는데 남았다")
	}
}

// 비교: 미리 알아보기 → 열기(대기 목록) → text(거절 포함) · binary · 폴더.
func TestCompareChannels(t *testing.T) {
	pService, pEmit, pHost, szId, szDir := filesSetup(t)
	szA := filepath.Join(szDir, "a", "app.conf")
	szB := filepath.Join(szDir, "b", "app.conf")
	filesWrite(t, szA, []byte("port = 8080\nname = a\n"))
	filesWrite(t, szB, []byte("port = 8080\nname = b\n"))
	filesWrite(t, filepath.Join(szDir, "a", "same.txt"), []byte("same\n"))
	filesWrite(t, filepath.Join(szDir, "b", "same.txt"), []byte("same\n"))
	filesWrite(t, filepath.Join(szDir, "a", "only-a.txt"), []byte("a\n"))
	szBin := filepath.Join(szDir, "b", "logo.bin")
	filesWrite(t, szBin, []byte{0, 1, 2, 3})
	szBig := filepath.Join(szDir, "big.log")
	filesWrite(t, szBig, nil)
	if errTrunc := os.Truncate(szBig, sftpfs.G_ciTextMax+1); errTrunc != nil {
		t.Fatal(errTrunc)
	}

	var probe struct {
		M_A      sftpfs.TextProbe `json:"a"`
		M_B      sftpfs.TextProbe `json:"b"`
		M_iLimit int              `json:"limit"`
	}
	if errProbe := filesCall(t, pService, "compare.probe", &probe, filesRef(szId, szBig), filesRef(szId, szBin)); errProbe != nil {
		t.Fatal(errProbe)
	}
	if !probe.M_A.M_bTooLarge || !probe.M_B.M_bBinary || probe.M_B.M_bTooLarge || probe.M_iLimit != sftpfs.G_ciTextMax {
		t.Fatalf("알아본 것 = %+v", probe)
	}

	// 열기: 방식이 틀리면 거절, 맞으면 창을 띄우고 대기 목록에
	if errOpen := filesCall(t, pService, "compare.open", nil, map[string]any{"a": filesRef(szId, szA), "b": filesRef(szId, szB), "mode": "fast"}); errOpen == nil {
		t.Fatal("모르는 방식을 받았다")
	}
	if errOpen := filesCall(t, pService, "compare.open", nil, map[string]any{"a": filesRef(szId, szA), "b": filesRef(szId, szB), "mode": "text"}); errOpen != nil {
		t.Fatal(errOpen)
	}
	if _, iCompare := pHost.opened(); iCompare != 1 || pEmit.count("compare.request") != 1 {
		t.Fatalf("창 열기 %d번, 알림 %d번", iCompare, pEmit.count("compare.request"))
	}
	var slTaken []compareRequest
	if errTake := filesCall(t, pService, "compare.take", &slTaken); errTake != nil || len(slTaken) != 1 || slTaken[0].M_szMode != "text" || slTaken[0].M_A.M_szPath != szA || slTaken[0].M_B.M_szName != "app.conf" {
		t.Fatalf("가져간 것 = %+v, %v", slTaken, errTake)
	}
	if errTake := filesCall(t, pService, "compare.take", &slTaken); errTake != nil || len(slTaken) != 0 {
		t.Fatalf("두 번째로 가져간 것 = %+v", slTaken)
	}

	// text: 양쪽 글을 준다
	var text struct {
		M_szRefused string           `json:"refused"`
		M_szSide    string           `json:"side"`
		M_pA        *sftpfs.TextFile `json:"a"`
		M_pB        *sftpfs.TextFile `json:"b"`
	}
	if errText := filesCall(t, pService, "compare.text", &text, filesRef(szId, szA), filesRef(szId, szB), "", ""); errText != nil {
		t.Fatal(errText)
	}
	if text.M_szRefused != "" || text.M_pA == nil || text.M_pB == nil || text.M_pA.M_szText != "port = 8080\nname = a\n" || text.M_pB.M_szText != "port = 8080\nname = b\n" {
		t.Fatalf("text = %+v", text)
	}
	// 한도 초과·이진은 오류가 아니라 거절로 (어느 쪽인지와 함께)
	for _, tc := range []struct {
		szA, szB, szRefused, szSide string
	}{{szBig, szB, "tooLarge", "a"}, {szA, szBin, "binary", "b"}} {
		text.M_szRefused, text.M_szSide = "", ""
		if errText := filesCall(t, pService, "compare.text", &text, filesRef(szId, tc.szA), filesRef(szId, tc.szB)); errText != nil || text.M_szRefused != tc.szRefused || text.M_szSide != tc.szSide {
			t.Fatalf("거절 = %+v, %v (기대 %s·%s)", text, errText, tc.szRefused, tc.szSide)
		}
	}

	// binary: 다르면 checksum 을 건너뛰고, force 면 계산한다
	var bin sftpfs.BinaryResult
	if errBin := filesCall(t, pService, "compare.binary", &bin, filesRef(szId, szA), filesRef(szId, szB), false, "job-1"); errBin != nil {
		t.Fatal(errBin)
	}
	if bin.M_szVerdict != "diff" || bin.M_bSumDone || bin.M_Head.M_bSame || bin.M_i64SizeA != bin.M_i64SizeB {
		t.Fatalf("binary = %+v", bin)
	}
	if errBin := filesCall(t, pService, "compare.binary", &bin, filesRef(szId, szA), filesRef(szId, szB), true, "job-2"); errBin != nil || !bin.M_bSumDone || len(bin.M_szSumA) != 64 || bin.M_szSumA == bin.M_szSumB {
		t.Fatalf("binary(force) = %+v, %v", bin, errBin)
	}
	if errBin := filesCall(t, pService, "compare.binary", &bin, filesRef(szId, szA), filesRef(szId, szA), false, ""); errBin != nil || bin.M_szVerdict != "same" || !bin.M_bSumDone {
		t.Fatalf("binary(같은 파일) = %+v, %v", bin, errBin)
	}

	// 폴더
	var tree sftpfs.TreeResult
	if errTree := filesCall(t, pService, "compare.tree", &tree, filesRef(szId, filepath.Join(szDir, "a")), filesRef(szId, filepath.Join(szDir, "b")), "text", "job-3"); errTree != nil {
		t.Fatal(errTree)
	}
	if tree.M_iSame != 1 || tree.M_iDiff != 1 || tree.M_iOnlyA != 1 || tree.M_iOnlyB != 1 || tree.M_bTruncated {
		t.Fatalf("폴더 = %+v", tree)
	}
	if errTree := filesCall(t, pService, "compare.tree", &tree, filesRef(szId, szA), filesRef(szId, szB), "text", ""); errTree == nil {
		t.Fatal("파일을 폴더로 비교했다")
	}

	// 끝난(없는) 작업의 취소는 조용히 넘어간다. 창이 닫혀도 문제없다.
	if errCancel := filesCall(t, pService, "compare.cancel", nil, "job-1"); errCancel != nil {
		t.Fatal(errCancel)
	}
	pService.CompareWindowClosed()
	pService.pFiles.mtxData.Lock()
	iLeft := len(pService.pFiles.mapCompare)
	pService.pFiles.mtxData.Unlock()
	if iLeft != 0 {
		t.Fatalf("끝난 작업이 남았다: %d", iLeft)
	}
}

package sftpfs

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// 독립 red team 검증(2026-12-09)에서 나온 문제의 회귀 시험 — 편집기 저장·파일/폴더 비교의 경계.

// guardBackend 는 이 PC 파일시스템 위에 "읽을 수 없음"·"특수 파일"·"크기를 0 으로 알림"·"바꿔치기 실패"를 흉내 낸다.
type guardBackend struct {
	LocalBackend
	mapDeny    map[string]bool        // 읽기(목록·열기)가 권한 오류로 실패하는 경로
	mapMode    map[string]fs.FileMode // Stat·Lstat·ReadDir 가 알리는 종류를 바꿀 경로
	bZeroSize  bool                   // ReadDir 가 모든 파일의 크기를 0 으로 알린다 (/proc 류)
	iSwapFails int                    // Replace 가 실패할 횟수
	bSwapLoses bool                   // Replace 가 실패하면서 대상 파일을 지운다 (덮어쓰는 이름 바꾸기가 없는 서버)
	bSwapCuts  bool                   // Replace 가 실패하면서 연결이 끊긴다 — 그 뒤 Stat·Lstat·RemoveFile 이 실패
	errConn    error                  // 끊긴 연결의 오류 (Stat·Lstat·RemoveFile)
	mapDangle  map[string]bool        // Lstat 은 링크로, Stat 은 "없음"으로 알리는 경로 (끊어진 링크 — 링크를 못 만드는 PC 용)
}

type dangleInfo struct{ szName string }

func (info dangleInfo) Name() string       { return info.szName }
func (info dangleInfo) Size() int64        { return 0 }
func (info dangleInfo) Mode() fs.FileMode  { return fs.ModeSymlink | 0o777 }
func (info dangleInfo) ModTime() time.Time { return time.Time{} }
func (info dangleInfo) IsDir() bool        { return false }
func (info dangleInfo) Sys() any           { return nil }

func (be *guardBackend) RemoveFile(szPath string) error {
	if be.errConn != nil {
		return be.errConn
	}
	return be.LocalBackend.RemoveFile(szPath)
}

type guardInfo struct {
	fs.FileInfo
	pMode *fs.FileMode
	bZero bool
}

func (info guardInfo) Mode() fs.FileMode {
	if info.pMode != nil {
		return *info.pMode
	}
	return info.FileInfo.Mode()
}

func (info guardInfo) IsDir() bool { return info.Mode().IsDir() }

func (info guardInfo) Size() int64 {
	if info.bZero && !info.IsDir() {
		return 0
	}
	return info.FileInfo.Size()
}

func (be *guardBackend) wrap(szPath string, info fs.FileInfo, bZero bool) fs.FileInfo {
	out := guardInfo{FileInfo: info, bZero: bZero}
	if mode, bHas := be.mapMode[szPath]; bHas {
		out.pMode = &mode
	}
	return out
}

func (be *guardBackend) Stat(szPath string) (fs.FileInfo, error) {
	if be.errConn != nil {
		return nil, be.errConn
	}
	info, errStat := be.LocalBackend.Stat(szPath)
	if errStat != nil {
		return nil, errStat
	}
	return be.wrap(szPath, info, false), nil
}

func (be *guardBackend) Lstat(szPath string) (fs.FileInfo, error) {
	if be.errConn != nil {
		return nil, be.errConn
	}
	if be.mapDangle[szPath] {
		return dangleInfo{szName: filepath.Base(szPath)}, nil
	}
	info, errStat := be.LocalBackend.Lstat(szPath)
	if errStat != nil {
		return nil, errStat
	}
	return be.wrap(szPath, info, false), nil
}

func (be *guardBackend) ReadDir(szPath string) ([]fs.FileInfo, error) {
	if be.mapDeny[szPath] {
		return nil, &fs.PathError{Op: "open", Path: szPath, Err: fs.ErrPermission}
	}
	slInfos, errRead := be.LocalBackend.ReadDir(szPath)
	if errRead != nil {
		return nil, errRead
	}
	// 서버가 주는 순서는 정해져 있지 않다 — 거꾸로 돌려줘도 결과가 같아야 한다.
	sort.Slice(slInfos, func(iA int, iB int) bool { return slInfos[iA].Name() > slInfos[iB].Name() })
	for iIdx, info := range slInfos {
		slInfos[iIdx] = be.wrap(filepath.Join(szPath, info.Name()), info, be.bZeroSize)
	}
	return slInfos, nil
}

func (be *guardBackend) OpenRead(szPath string) (io.ReadCloser, error) {
	if be.mapDeny[szPath] {
		return nil, &fs.PathError{Op: "open", Path: szPath, Err: fs.ErrPermission}
	}
	return be.LocalBackend.OpenRead(szPath)
}

func (be *guardBackend) OpenReadAt(szPath string, i64Off int64) (io.ReadCloser, error) {
	if be.mapDeny[szPath] {
		return nil, &fs.PathError{Op: "open", Path: szPath, Err: fs.ErrPermission}
	}
	return be.LocalBackend.OpenReadAt(szPath, i64Off)
}

func (be *guardBackend) Replace(szOld string, szNew string) error {
	if be.iSwapFails > 0 {
		be.iSwapFails--
		if be.bSwapLoses {
			_ = os.Remove(szNew)
		}
		if be.bSwapCuts {
			be.errConn = errors.New("connection lost")
		}
		return errors.New("rename refused")
	}
	return be.LocalBackend.Replace(szOld, szNew)
}

func guardSvc(be *guardBackend) *Service {
	return &Service{Fs: &Fs{be: be}, Queue: NewQueue("guard", nil), be: be, szFsKey: "local"}
}

func entryOf(t *testing.T, res *TreeResult, szRel string) TreeEntry {
	t.Helper()
	for _, entry := range res.M_slEntries {
		if entry.M_szPath == szRel {
			return entry
		}
	}
	t.Fatalf("항목이 없다: %s", szRel)
	return TreeEntry{}
}

func relPaths(res *TreeResult) []string {
	slOut := make([]string, 0, len(res.M_slEntries))
	for _, entry := range res.M_slEntries {
		slOut = append(slOut, entry.M_szPath)
	}
	return slOut
}

// 줄 끝은 많은 쪽을 따르고, 섞였으면 알린다.
func TestDetectEolMixed(t *testing.T) {
	for szText, slWant := range map[string][]any{
		"a\nb\n":           {G_cszEolLf, false},
		"a\r\nb\r\n":       {G_cszEolCrlf, false},
		"a\nb\nc\r\nd\n":   {G_cszEolLf, true},   // 셸 스크립트에 CRLF 한 줄 — LF 로 본다
		"a\r\nb\r\nc\nd":   {G_cszEolCrlf, true}, // CRLF 가 많다
		"a\r\nb\n":         {G_cszEolCrlf, true}, // 같은 수면 CRLF
		"a\rb\n":           {G_cszEolLf, true},   // 혼자 있는 CR
		"":                 {G_cszEolLf, false},
		"no newline":       {G_cszEolLf, false},
		"a\r\n\r\nb\r\n\n": {G_cszEolCrlf, true},
	} {
		szEol, bMixed := detectEol(szText)
		if szEol != slWant[0] || bMixed != slWant[1] {
			t.Errorf("detectEol(%q) = %s %v", szText, szEol, bMixed)
		}
	}
	szDir := t.TempDir()
	szPath := filepath.Join(szDir, "mixed.sh")
	writeFile(t, szPath, []byte("#!/bin/sh\necho a\r\necho b\n"))
	file, errRead := NewLocalFs("").ReadText(szPath, "", nil)
	if errRead != nil || !file.M_bMixedEol || file.M_szEol != G_cszEolLf {
		t.Fatalf("%v %+v", errRead, file)
	}
	if file.M_szSum != textSum([]byte("#!/bin/sh\necho a\r\necho b\n")) || len(file.M_szSum) != 64 {
		t.Errorf("sum: %s", file.M_szSum)
	}
}

// 수정 시각·크기가 같아도 내용이 바뀌었으면 저장하지 않는다 (SFTP 의 수정 시각은 초 단위다).
func TestWriteTextChecksContent(t *testing.T) {
	szDir := t.TempDir()
	pFs := NewLocalFs("")
	szPath := filepath.Join(szDir, "conf")
	writeFile(t, szPath, []byte("port=1\n"))
	file, _ := pFs.ReadText(szPath, "", nil)
	stamp := TextStamp{M_i64Mtime: file.M_i64Mtime, M_i64Size: file.M_i64Size, M_szSum: file.M_szSum}
	tOld := time.UnixMilli(file.M_i64Mtime)

	// 남이 같은 크기로 바꾸고 수정 시각도 같다
	writeFile(t, szPath, []byte("port=2\n"))
	if errTime := os.Chtimes(szPath, tOld, tOld); errTime != nil {
		t.Fatal(errTime)
	}
	if _, errSave := pFs.WriteText(szPath, "port=9\n", "utf-8", G_cszEolLf, &stamp, false); !errors.Is(errSave, ErrTextChanged) {
		t.Fatalf("같은 시각·크기의 변경을 놓쳤다: %v", errSave)
	}
	if bKeep, _ := os.ReadFile(szPath); string(bKeep) != "port=2\n" {
		t.Fatalf("남의 변경을 덮어썼다: %q", bKeep)
	}
	// 해시 없이 보내는 호출(예전 방식)은 시각·크기만 본다
	stampOld := TextStamp{M_i64Mtime: file.M_i64Mtime, M_i64Size: file.M_i64Size}
	if _, errSave := pFs.WriteText(szPath, "port=3\n", "utf-8", G_cszEolLf, &stampOld, false); errSave != nil {
		t.Fatalf("해시 없는 저장: %v", errSave)
	}
	// 시각만 바뀌고 내용이 같으면 바뀐 것이 아니다 (touch)
	fileNow, _ := pFs.ReadText(szPath, "", nil)
	stampNow := TextStamp{M_i64Mtime: fileNow.M_i64Mtime, M_i64Size: fileNow.M_i64Size, M_szSum: fileNow.M_szSum}
	tLater := time.UnixMilli(fileNow.M_i64Mtime).Add(5 * time.Second)
	_ = os.Chtimes(szPath, tLater, tLater)
	stampSaved, errTouch := pFs.WriteText(szPath, "port=4\n", "utf-8", G_cszEolLf, &stampNow, false)
	if errTouch != nil {
		t.Fatalf("시각만 바뀐 파일: %v", errTouch)
	}
	// 저장이 돌려준 표시로 곧바로 다시 저장할 수 있다
	if stampSaved.M_szSum != textSum([]byte("port=4\n")) || stampSaved.M_i64Size != 7 {
		t.Errorf("stamp %+v", stampSaved)
	}
	if _, errAgain := pFs.WriteText(szPath, "port=5\n", "utf-8", G_cszEolLf, &stampSaved, false); errAgain != nil {
		t.Errorf("이어서 저장: %v", errAgain)
	}
	// 크기가 다르면 읽지 않고도 바뀐 것
	writeFile(t, szPath, []byte("port=12345\n"))
	if _, errSize := pFs.WriteText(szPath, "x", "utf-8", G_cszEolLf, &stampSaved, false); !errors.Is(errSize, ErrTextChanged) {
		t.Errorf("크기: %v", errSize)
	}
}

// 모르는 인코딩·줄 끝은 UTF-8·LF 로 바꿔 쓰지 않고 거절한다.
func TestWriteTextRejectsUnknownArgs(t *testing.T) {
	szDir := t.TempDir()
	pFs := NewLocalFs("")
	szPath := filepath.Join(szDir, "a.txt")
	writeFile(t, szPath, []byte("keep"))
	for _, slArg := range [][2]string{{"klingon", G_cszEolLf}, {"", G_cszEolLf}, {"utf-8", "cr"}, {"utf-8", ""}, {"UTF-8", G_cszEolLf}} {
		if _, errSave := pFs.WriteText(szPath, "new", slArg[0], slArg[1], nil, false); !errors.Is(errSave, ErrTextBadArg) {
			t.Errorf("%v: %v", slArg, errSave)
		}
	}
	if bKeep, _ := os.ReadFile(szPath); string(bKeep) != "keep" {
		t.Errorf("파일이 바뀌었다: %q", bKeep)
	}
	if _, errKr := pFs.WriteText(szPath, "한글", "euc-kr", G_cszEolLf, nil, false); errKr != nil {
		t.Errorf("euc-kr 은 cp949 로 쓴다: %v", errKr)
	}
}

// 장치·파이프 같은 특수 파일은 열지도, 쓰지도, 비교하지도 않는다.
func TestSpecialFilesRefused(t *testing.T) {
	szDir := t.TempDir()
	szPipe, szPlain := filepath.Join(szDir, "pipe"), filepath.Join(szDir, "plain")
	writeFile(t, szPipe, []byte("x"))
	writeFile(t, szPlain, []byte("x"))
	be := &guardBackend{mapMode: map[string]fs.FileMode{szPipe: fs.ModeNamedPipe | 0o644}}
	svc := guardSvc(be)
	if _, errProbe := svc.Fs.ProbeText(szPipe); !errors.Is(errProbe, ErrTextNotRegular) {
		t.Errorf("probe: %v", errProbe)
	}
	if _, errRead := svc.Fs.ReadText(szPipe, "", nil); !errors.Is(errRead, ErrTextNotRegular) {
		t.Errorf("read: %v", errRead)
	}
	if _, errWrite := svc.Fs.WriteText(szPipe, "y", "utf-8", G_cszEolLf, nil, false); !errors.Is(errWrite, ErrTextNotRegular) {
		t.Errorf("write: %v", errWrite)
	}
	if bKeep, _ := os.ReadFile(szPipe); string(bKeep) != "x" {
		t.Errorf("특수 파일에 썼다: %q", bKeep)
	}
	for _, slPair := range [][2]string{{szPipe, szPlain}, {szPlain, szPipe}} {
		if _, errCmp := CompareBinary(CompareSide{svc, slPair[0]}, CompareSide{svc, slPair[1]}, true, nil); !errors.Is(errCmp, ErrTextNotRegular) {
			t.Errorf("compare %v: %v", slPair, errCmp)
		}
	}
}

// 폴더 비교의 순서는 경로 조각 단위다 — 폴더의 아래 항목이 그 폴더 바로 뒤에 온다.
func TestCompareTreeSegmentOrder(t *testing.T) {
	slRel := []string{"build.ps1", "build/out/a", "build-x", "build", "build/out", "a/b", "a", "a.b", "a b"}
	sort.Slice(slRel, func(iA int, iB int) bool { return relLess(slRel[iA], slRel[iB]) })
	if szGot := strings.Join(slRel, "|"); szGot != "a|a/b|a b|a.b|build|build/out|build/out/a|build-x|build.ps1" {
		t.Errorf("순서: %s", szGot)
	}
	szA, szB := t.TempDir(), t.TempDir()
	for _, szRoot := range []string{szA, szB} {
		writeFile(t, filepath.Join(szRoot, "build", "out", "a.o"), []byte("1"))
		writeFile(t, filepath.Join(szRoot, "build-x"), []byte("1"))
		writeFile(t, filepath.Join(szRoot, "build.ps1"), []byte("1"))
	}
	svc := guardSvc(&guardBackend{})
	res, errCmp := CompareTree(CompareSide{svc, szA}, CompareSide{svc, szB}, G_cszCompareBinary, nil)
	if errCmp != nil {
		t.Fatal(errCmp)
	}
	if szGot := strings.Join(relPaths(res), "|"); szGot != "build|build/out|build/out/a.o|build-x|build.ps1" {
		t.Errorf("항목 순서: %s", szGot)
	}
	// 셈은 파일과 한쪽에만 있는 폴더만 — 양쪽에 다 있는 폴더는 세지 않는다
	if res.M_iSame != 3 || res.M_iDiff+res.M_iOnlyA+res.M_iOnlyB+res.M_iUnread != 0 {
		t.Errorf("셈: %+v", res)
	}
}

// 상한에 걸려도 양쪽에 다 있는 파일이 "한쪽에만"으로 보이지 않는다.
func TestCompareTreeCutHasNoFalseOnly(t *testing.T) {
	iKeep := g_iCompareTreeBudget
	g_iCompareTreeBudget = 10
	defer func() { g_iCompareTreeBudget = iKeep }()

	szA, szB := t.TempDir(), t.TempDir()
	for iIdx := 0; iIdx < 30; iIdx++ {
		for _, szRoot := range []string{szA, szB} {
			writeFile(t, filepath.Join(szRoot, fmt.Sprintf("f%02d", iIdx)), []byte("same"))
		}
	}
	// 오른쪽에만 앞쪽 이름 3개가 더 있다 → 오른쪽이 더 일찍 끊긴다
	for _, szName := range []string{"a1", "a2", "a3"} {
		writeFile(t, filepath.Join(szB, szName), []byte("only"))
	}
	for _, be := range []*guardBackend{{}, {bZeroSize: true}} {
		svc := guardSvc(be)
		res, errCmp := CompareTree(CompareSide{svc, szA}, CompareSide{svc, szB}, G_cszCompareBinary, nil)
		if errCmp != nil {
			t.Fatal(errCmp)
		}
		if !res.M_bTruncated {
			t.Error("상한에 걸렸다고 알려야 한다")
		}
		if res.M_iOnlyA != 0 || res.M_iOnlyB != 3 || res.M_iDiff != 0 {
			t.Errorf("거짓 '한쪽에만': onlyA=%d onlyB=%d diff=%d %v", res.M_iOnlyA, res.M_iOnlyB, res.M_iDiff, relPaths(res))
		}
		// 오른쪽이 훑은 데(a1 a2 a3 f00…f06)까지만 보인다
		if szLast := res.M_slEntries[len(res.M_slEntries)-1].M_szPath; szLast != "f06" || res.M_iSame != 7 {
			t.Errorf("끊긴 곳: %s same=%d", szLast, res.M_iSame)
		}
	}
}

// 읽을 수 없는 폴더·파일은 그 항목만 "읽지 못함"으로 두고 나머지를 비교한다.
func TestCompareTreeUnread(t *testing.T) {
	szA, szB := t.TempDir(), t.TempDir()
	for _, szRoot := range []string{szA, szB} {
		writeFile(t, filepath.Join(szRoot, "ok.txt"), []byte("same"))
		writeFile(t, filepath.Join(szRoot, "secret", "key"), []byte("k"))
		writeFile(t, filepath.Join(szRoot, "secret", "sub", "deep"), []byte("d"))
		writeFile(t, filepath.Join(szRoot, "locked.bin"), bytes.Repeat([]byte("z"), 100))
		writeFile(t, filepath.Join(szRoot, "zz.txt"), []byte("tail"))
	}
	be := &guardBackend{mapDeny: map[string]bool{filepath.Join(szA, "secret"): true, filepath.Join(szB, "locked.bin"): true}}
	svcA, svcB := guardSvc(be), guardSvc(be)
	for _, szMode := range []string{G_cszCompareText, G_cszCompareBinary} {
		res, errCmp := CompareTree(CompareSide{svcA, szA}, CompareSide{svcB, szB}, szMode, nil)
		if errCmp != nil {
			t.Fatalf("%s: 항목 하나 때문에 전체가 실패했다: %v", szMode, errCmp)
		}
		if szGot := strings.Join(relPaths(res), "|"); szGot != "locked.bin|ok.txt|secret|zz.txt" {
			t.Errorf("%s: 읽지 못한 폴더의 아래가 보인다: %s", szMode, szGot)
		}
		if entryOf(t, res, "secret").M_szStatus != G_cszCmpUnread || entryOf(t, res, "locked.bin").M_szStatus != G_cszCmpUnread {
			t.Errorf("%s: %+v", szMode, res.M_slEntries)
		}
		if res.M_iUnread != 2 || res.M_iSame != 2 || res.M_iOnlyA+res.M_iOnlyB+res.M_iDiff != 0 {
			t.Errorf("%s: 셈 %+v", szMode, res)
		}
	}
	// 비교하려는 폴더 자체를 못 읽으면 오류다
	beRoot := &guardBackend{mapDeny: map[string]bool{szA: true}}
	if _, errRoot := CompareTree(CompareSide{guardSvc(beRoot), szA}, CompareSide{guardSvc(beRoot), szB}, G_cszCompareText, nil); !errors.Is(errRoot, fs.ErrPermission) {
		t.Errorf("root: %v", errRoot)
	}
}

// 서버가 알린 크기를 믿지 않는다 — /proc 처럼 크기 0 으로 보이는 파일도 내용으로 비교한다.
func TestCompareTreeZeroSizeFiles(t *testing.T) {
	szA, szB := t.TempDir(), t.TempDir()
	bLong := bytes.Repeat([]byte("L"), G_ciCompareEdge*3)
	bLongOther := append(append([]byte{}, bLong[:G_ciCompareEdge*2]...), bytes.Repeat([]byte("M"), G_ciCompareEdge)...)
	writeFile(t, filepath.Join(szA, "cmdline"), []byte("nginx -g daemon off"))
	writeFile(t, filepath.Join(szB, "cmdline"), []byte("nginx -c /etc/x.conf"))
	writeFile(t, filepath.Join(szA, "same"), []byte("identical"))
	writeFile(t, filepath.Join(szB, "same"), []byte("identical"))
	writeFile(t, filepath.Join(szA, "long"), bLong)
	writeFile(t, filepath.Join(szB, "long"), bLongOther)
	svc := guardSvc(&guardBackend{bZeroSize: true})
	for _, szMode := range []string{G_cszCompareText, G_cszCompareBinary} {
		res, errCmp := CompareTree(CompareSide{svc, szA}, CompareSide{svc, szB}, szMode, nil)
		if errCmp != nil {
			t.Fatal(errCmp)
		}
		if entryOf(t, res, "cmdline").M_szStatus != G_cszCmpDiff || entryOf(t, res, "same").M_szStatus != G_cszCmpSame || entryOf(t, res, "long").M_szStatus != G_cszCmpDiff {
			t.Errorf("%s: %+v", szMode, res.M_slEntries)
		}
	}
}

// 링크 ↔ 진짜 폴더는 건너뛰고, 폴더 쪽의 아래 항목을 "한쪽에만"으로 보이지 않는다.
func TestCompareTreeLinkAgainstDir(t *testing.T) {
	szA, szB := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(szA, "data", "x"), []byte("1"))
	writeFile(t, filepath.Join(szB, "data"), []byte("link"))
	writeFile(t, filepath.Join(szA, "dev"), []byte("1"))
	writeFile(t, filepath.Join(szB, "dev"), []byte("1"))
	be := &guardBackend{mapMode: map[string]fs.FileMode{
		filepath.Join(szB, "data"): fs.ModeSymlink | 0o777,
		filepath.Join(szA, "dev"):  fs.ModeDevice | 0o600,
	}}
	svc := guardSvc(be)
	res, errCmp := CompareTree(CompareSide{svc, szA}, CompareSide{svc, szB}, G_cszCompareBinary, nil)
	if errCmp != nil {
		t.Fatal(errCmp)
	}
	if szGot := strings.Join(relPaths(res), "|"); szGot != "data|dev" {
		t.Errorf("항목: %s", szGot)
	}
	if entryOf(t, res, "data").M_szStatus != G_cszCmpSkip || entryOf(t, res, "dev").M_szStatus != G_cszCmpSkip {
		t.Errorf("%+v", res.M_slEntries)
	}
	if res.M_iSame+res.M_iDiff+res.M_iOnlyA+res.M_iOnlyB+res.M_iUnread != 0 {
		t.Errorf("건너뛴 항목은 세지 않는다: %+v", res)
	}
}

func TestCompareTreeBadArgs(t *testing.T) {
	szA, szB := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(szA, "f"), []byte("1"))
	svc := localSvc(t, "s1")
	if _, errMode := CompareTree(CompareSide{svc, szA}, CompareSide{svc, szB}, "fuzzy", nil); !errors.Is(errMode, ErrCompareBadMode) {
		t.Errorf("mode: %v", errMode)
	}
	if _, errFile := CompareTree(CompareSide{svc, filepath.Join(szA, "f")}, CompareSide{svc, szB}, G_cszCompareText, nil); !errors.Is(errFile, ErrCompareNotDir) {
		t.Errorf("file: %v", errFile)
	}
}

// 서버 명령을 기다리는 중에도 취소가 듣는다.
func TestWaitRemoteCancel(t *testing.T) {
	ctl := &CompareCtl{}
	chHold := make(chan struct{})
	defer close(chHold)
	go func() {
		time.Sleep(150 * time.Millisecond)
		ctl.Cancel()
	}()
	tStart := time.Now()
	_, _, errWait := waitRemote(ctl, func() (string, bool) {
		<-chHold // 서버 명령이 끝나지 않는다
		return "", false
	})
	if !errors.Is(errWait, ErrCompareCanceled) || time.Since(tStart) > 3*time.Second {
		t.Errorf("%v %v", errWait, time.Since(tStart))
	}
	if szGot, bOk, errOk := waitRemote(nil, func() (string, bool) { return "sum", true }); szGot != "sum" || !bOk || errOk != nil {
		t.Errorf("%s %v %v", szGot, bOk, errOk)
	}
}

// 바꿔치기가 실패해 원래 이름이 사라졌으면 임시 파일을 남기고 그 이름을 알린다. 잠깐의 실패는 다시 해 본다.
func TestWriteReplacePartLeftAndRetry(t *testing.T) {
	szDir := t.TempDir()
	szPath := filepath.Join(szDir, "conf")
	fnWrite := func(w io.Writer) error {
		_, errW := w.Write([]byte("new"))
		return errW
	}
	// 두 번 실패하고 되는 경우 (백신이 잠깐 잡고 있던 파일)
	writeFile(t, szPath, []byte("old"))
	beRetry := &guardBackend{iSwapFails: 2}
	if errSave := writeReplace(beRetry, szPath, fnWrite); errSave != nil {
		t.Fatalf("다시 해 보지 않았다: %v", errSave)
	}
	if bGot, _ := os.ReadFile(szPath); string(bGot) != "new" {
		t.Errorf("내용: %q", bGot)
	}
	// 끝내 실패했고 원래 파일은 그대로 → 임시 파일을 지우고 원래 오류
	beFail := &guardBackend{iSwapFails: 100}
	errFail := writeReplace(beFail, szPath, fnWrite)
	var pLeft *PartLeftError
	if errFail == nil || errors.As(errFail, &pLeft) {
		t.Fatalf("원래 파일이 남았으면 평범한 오류다: %v", errFail)
	}
	slLeft, _ := os.ReadDir(szDir)
	if len(slLeft) != 1 {
		t.Errorf("임시 파일이 남았다: %v", slLeft)
	}
	// 원래 이름이 사라진 채 실패 → 내용은 임시 파일에만 있다
	beLose := &guardBackend{iSwapFails: 100, bSwapLoses: true}
	errLose := writeReplace(beLose, szPath, fnWrite)
	if !errors.As(errLose, &pLeft) {
		t.Fatalf("PartLeftError 가 아니다: %v", errLose)
	}
	if bPart, errPart := os.ReadFile(pLeft.M_szPart); errPart != nil || string(bPart) != "new" || !IsPartName(filepath.Base(pLeft.M_szPart)) {
		t.Errorf("임시 파일: %q %v %s", bPart, errPart, pLeft.M_szPart)
	}
}

// 바꿔치기가 실패한 뒤 연결이 끊겨 원래 파일이 있는지 알 수 없으면, 임시 파일을 하나 남은 사본으로 보고 그 이름을 알린다
// (red team 재확인 2026-12-09 — Remove 뒤 Rename 하는 서버에서 그 사이 끊기면 원본은 사라지고 내용은 임시 파일에만 있다).
func TestWriteReplacePartLeftWhenCut(t *testing.T) {
	szDir := t.TempDir()
	szPath := filepath.Join(szDir, "conf")
	writeFile(t, szPath, []byte("old"))
	be := &guardBackend{iSwapFails: 100, bSwapLoses: true, bSwapCuts: true}
	errCut := writeReplace(be, szPath, func(w io.Writer) error {
		_, errW := w.Write([]byte("new"))
		return errW
	})
	var pLeft *PartLeftError
	if !errors.As(errCut, &pLeft) {
		t.Fatalf("PartLeftError 가 아니다: %v", errCut)
	}
	if bPart, errPart := os.ReadFile(pLeft.M_szPart); errPart != nil || string(bPart) != "new" {
		t.Errorf("임시 파일: %q %v", bPart, errPart)
	}
}

// 한도(10MB)를 넘게 저장한 파일도 다음 저장의 내용 확인이 파일 전체를 본다 — 잘라 읽어 거짓 "바뀜"이 되지 않는다.
func TestWriteTextOverLimitSavesAgain(t *testing.T) {
	szDir := t.TempDir()
	pFs := NewLocalFs("")
	szPath := filepath.Join(szDir, "big.txt")
	writeFile(t, szPath, []byte("a\n"))
	file, _ := pFs.ReadText(szPath, "", nil)
	stamp := TextStamp{M_i64Mtime: file.M_i64Mtime, M_i64Size: file.M_i64Size, M_szSum: file.M_szSum}
	szBig := strings.Repeat("0123456789abcdef\n", (G_ciTextMax/17)+1000)
	stampBig, errBig := pFs.WriteText(szPath, szBig, "utf-8", G_cszEolLf, &stamp, false)
	if errBig != nil || stampBig.M_i64Size <= G_ciTextMax {
		t.Fatalf("큰 저장: %v %d", errBig, stampBig.M_i64Size)
	}
	if _, errAgain := pFs.WriteText(szPath, szBig+"x\n", "utf-8", G_cszEolLf, &stampBig, false); errAgain != nil {
		t.Fatalf("한도를 넘은 파일을 다시 저장하지 못했다: %v", errAgain)
	}
}

// 저장 직전 Stat 이 "없음"이 아닌 이유로 실패하면 "다른 곳에서 바뀜"이 아니라 그 오류를 돌려준다 (ipc.md edit.save).
func TestWriteTextStatErrorIsNotChanged(t *testing.T) {
	szDir := t.TempDir()
	szPath := filepath.Join(szDir, "conf")
	writeFile(t, szPath, []byte("x\n"))
	be := &guardBackend{errConn: errors.New("connection lost")}
	pFs := &Fs{be: be}
	stamp := TextStamp{M_i64Size: 2, M_szSum: textSum([]byte("x\n"))}
	_, errSave := pFs.WriteText(szPath, "y\n", "utf-8", G_cszEolLf, &stamp, false)
	if errSave == nil || errors.Is(errSave, ErrTextChanged) {
		t.Fatalf("연결 오류를 바뀜으로 알렸다: %v", errSave)
	}
}

// 다른 이름으로 저장의 대상이 끊어진 링크면 "이미 있음"으로 묻는다 — 링크를 따라가 엉뚱한 곳에 만들지 않는다.
func TestWriteTextNewOnlyDanglingLink(t *testing.T) {
	szDir := t.TempDir()
	szLink := filepath.Join(szDir, "report.txt")
	szTarget := filepath.Join(szDir, "nowhere", "authorized_keys")
	if errLink := os.Symlink(szTarget, szLink); errLink != nil {
		t.Skipf("이 PC 에서 링크를 만들 수 없다: %v", errLink)
	}
	_, errSave := NewLocalFs("").WriteText(szLink, "k\n", "utf-8", G_cszEolLf, nil, true)
	if !errors.Is(errSave, ErrTextExists) {
		t.Fatalf("끊어진 링크를 없는 것으로 봤다: %v", errSave)
	}
	if _, errT := os.Stat(szTarget); errT == nil {
		t.Fatal("링크가 가리키는 곳에 파일을 만들었다")
	}
}

// 끊어진 링크(링크를 만들 수 없는 PC 에서도 돌게 가짜로): 새 이름 저장은 "이미 있음", 덮어쓰기를 골라도 쓰지 않는다
// — 쓰면 링크를 따라가 가리키는 곳에 새 파일이 생긴다 (red team 3차 2026-12-09).
func TestWriteTextDanglingLinkNeverFollowed(t *testing.T) {
	szDir := t.TempDir()
	szPath := filepath.Join(szDir, "report.txt")
	be := &guardBackend{mapDangle: map[string]bool{szPath: true}}
	pFs := &Fs{be: be}
	if _, errNew := pFs.WriteText(szPath, "k\n", "utf-8", G_cszEolLf, nil, true); !errors.Is(errNew, ErrTextExists) {
		t.Fatalf("새 이름 저장: %v", errNew)
	}
	if _, errOver := pFs.WriteText(szPath, "k\n", "utf-8", G_cszEolLf, nil, false); !errors.Is(errOver, ErrTextNotRegular) {
		t.Fatalf("덮어쓰기가 링크를 따라갔다: %v", errOver)
	}
	if _, errT := os.Stat(szPath); errT == nil {
		t.Fatal("파일을 만들었다")
	}
}

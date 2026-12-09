package sftpfs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dariterm/internal/textenc"
)

func localSvc(t *testing.T, szId string) *Service {
	t.Helper()
	return NewLocalService(szId, "", nil)
}

func writeFile(t *testing.T, szPath string, bData []byte) {
	t.Helper()
	if errMk := os.MkdirAll(filepath.Dir(szPath), 0o755); errMk != nil {
		t.Fatal(errMk)
	}
	if errWrite := os.WriteFile(szPath, bData, 0o644); errWrite != nil {
		t.Fatal(errWrite)
	}
}

func pattern(iLen int, bySeed byte) []byte {
	bOut := make([]byte, iLen)
	for iIdx := range bOut {
		bOut[iIdx] = byte(iIdx*7) + bySeed
	}
	return bOut
}

func TestReadTextDetectAndEol(t *testing.T) {
	szDir := t.TempDir()
	pFs := NewLocalFs("")
	bCp949, _ := textenc.Encode("한글\r\n둘째 줄\r\n", "cp949")
	szPath := filepath.Join(szDir, "a.txt")
	writeFile(t, szPath, bCp949)

	file, errRead := pFs.ReadText(szPath, "", []string{"cp949"})
	if errRead != nil {
		t.Fatal(errRead)
	}
	if file.M_szEncoding != "cp949" || file.M_szEol != G_cszEolCrlf || file.M_szText != "한글\n둘째 줄\n" || file.M_bBad {
		t.Errorf("%+v", file)
	}
	// 틀린 인코딩으로 다시 열면 깨진 것으로 표시
	fileBad, _ := pFs.ReadText(szPath, "utf-8", nil)
	if !fileBad.M_bBad || fileBad.M_szEncoding != "utf-8" {
		t.Errorf("bad=%v enc=%s", fileBad.M_bBad, fileBad.M_szEncoding)
	}
}

func TestReadTextRefuses(t *testing.T) {
	szDir := t.TempDir()
	pFs := NewLocalFs("")
	szBin := filepath.Join(szDir, "bin")
	writeFile(t, szBin, []byte{'a', 0, 'b'})
	if _, errBin := pFs.ReadText(szBin, "", nil); !errors.Is(errBin, ErrTextBinary) {
		t.Errorf("binary: %v", errBin)
	}
	szBig := filepath.Join(szDir, "big")
	writeFile(t, szBig, bytes.Repeat([]byte("x"), G_ciTextMax+1))
	if _, errBig := pFs.ReadText(szBig, "", nil); !errors.Is(errBig, ErrTextTooLarge) {
		t.Errorf("big: %v", errBig)
	}
	szEdge := filepath.Join(szDir, "edge")
	writeFile(t, szEdge, bytes.Repeat([]byte("x"), G_ciTextMax))
	if _, errEdge := pFs.ReadText(szEdge, "", nil); errEdge != nil {
		t.Errorf("한도와 같은 크기는 열려야 한다: %v", errEdge)
	}
	if _, errDir := pFs.ReadText(szDir, "", nil); !errors.Is(errDir, ErrTextIsDir) {
		t.Errorf("dir: %v", errDir)
	}
	// UTF-16 은 NUL 이 있어도 글 파일
	bU16, _ := textenc.Encode("abc", textenc.G_cszUtf16Le)
	szU16 := filepath.Join(szDir, "u16")
	writeFile(t, szU16, bU16)
	file, errU16 := pFs.ReadText(szU16, "", nil)
	if errU16 != nil || file.M_szText != "abc" || file.M_szEncoding != textenc.G_cszUtf16Le {
		t.Errorf("utf16: %v %+v", errU16, file)
	}
	probe, _ := pFs.ProbeText(szBin)
	if !probe.M_bBinary || probe.M_bTooLarge || probe.M_i64Size != 3 {
		t.Errorf("probe %+v", probe)
	}
}

func TestWriteText(t *testing.T) {
	szDir := t.TempDir()
	pFs := NewLocalFs("")
	szPath := filepath.Join(szDir, "w.txt")
	writeFile(t, szPath, []byte("old\n"))
	file, _ := pFs.ReadText(szPath, "", nil)
	stamp := TextStamp{M_i64Mtime: file.M_i64Mtime, M_i64Size: file.M_i64Size}

	stampNew, errWrite := pFs.WriteText(szPath, "한글\n줄\n", "cp949", G_cszEolCrlf, &stamp, false)
	if errWrite != nil {
		t.Fatal(errWrite)
	}
	bGot, _ := os.ReadFile(szPath)
	bWant, _ := textenc.Encode("한글\r\n줄\r\n", "cp949")
	if !bytes.Equal(bGot, bWant) || stampNew.M_i64Size != int64(len(bWant)) {
		t.Errorf("got %q", bGot)
	}
	// 예전 표시로 다시 저장하면 충돌
	if _, errOld := pFs.WriteText(szPath, "x", "utf-8", G_cszEolLf, &stamp, false); !errors.Is(errOld, ErrTextChanged) {
		t.Errorf("changed: %v", errOld)
	}
	// 새 이름으로만: 이미 있으면 거절, 없으면 만든다
	if _, errExists := pFs.WriteText(szPath, "x", "utf-8", G_cszEolLf, nil, true); !errors.Is(errExists, ErrTextExists) {
		t.Errorf("exists: %v", errExists)
	}
	szNew := filepath.Join(szDir, "new.txt")
	if _, errNew := pFs.WriteText(szNew, "x", "utf-8", G_cszEolLf, nil, true); errNew != nil {
		t.Errorf("new: %v", errNew)
	}
	// 쓸 수 없는 글자: 파일을 건드리지 않는다
	var pUnsupported *textenc.UnsupportedError
	if _, errEnc := pFs.WriteText(szNew, "a\n😀", "cp949", G_cszEolLf, nil, false); !errors.As(errEnc, &pUnsupported) || pUnsupported.M_iLine != 2 {
		t.Errorf("unsupported: %v", errEnc)
	}
	if bKeep, _ := os.ReadFile(szNew); string(bKeep) != "x" {
		t.Errorf("파일이 바뀌었다: %q", bKeep)
	}
	// 사라진 파일에 기대 표시로 저장하면 충돌
	_ = os.Remove(szNew)
	if _, errGone := pFs.WriteText(szNew, "x", "utf-8", G_cszEolLf, &stamp, false); !errors.Is(errGone, ErrTextChanged) {
		t.Errorf("gone: %v", errGone)
	}
	// 임시 파일이 남지 않는다
	slLeft, _ := os.ReadDir(szDir)
	for _, entry := range slLeft {
		if IsPartName(entry.Name()) {
			t.Errorf("임시 파일이 남았다: %s", entry.Name())
		}
	}
}

func TestCompareBinaryEdges(t *testing.T) {
	szDir := t.TempDir()
	svc := localSvc(t, "s1")
	slCases := []struct {
		szName               string
		bA, bB               []byte
		szVerdict            string
		bHead, bTail, bSum   bool
		iHeadDiff, iTailDiff int
	}{
		{"빈 파일 둘", nil, nil, G_cszCmpSame, true, true, true, -1, -1},
		{"5KB 미만 같음", pattern(100, 0), pattern(100, 0), G_cszCmpSame, true, true, true, -1, -1},
		{"정확히 5120 같음", pattern(G_ciCompareEdge, 0), pattern(G_ciCompareEdge, 0), G_cszCmpSame, true, true, true, -1, -1},
		{"10KB 미만 같음(구간 겹침)", pattern(8000, 0), pattern(8000, 0), G_cszCmpSame, true, true, true, -1, -1},
		{"앞이 다름", pattern(20000, 0), func() []byte { b := pattern(20000, 0); b[10] ^= 0xFF; return b }(), G_cszCmpDiff, false, true, false, 10, -1},
		{"뒤가 다름", pattern(20000, 0), func() []byte { b := pattern(20000, 0); b[19999] ^= 0xFF; return b }(), G_cszCmpDiff, true, false, false, -1, G_ciCompareEdge - 1},
		{"가운데만 다름", pattern(20000, 0), func() []byte { b := pattern(20000, 0); b[10000] ^= 0xFF; return b }(), G_cszCmpDiff, true, true, true, -1, -1},
		{"크기 다름(앞은 같음)", pattern(100, 0), pattern(120, 0), G_cszCmpDiff, false, false, false, 100, 100},
	}
	for iIdx, c := range slCases {
		szA, szB := filepath.Join(szDir, fmt.Sprintf("a%d", iIdx)), filepath.Join(szDir, fmt.Sprintf("b%d", iIdx))
		writeFile(t, szA, c.bA)
		writeFile(t, szB, c.bB)
		res, errCmp := CompareBinary(CompareSide{svc, szA}, CompareSide{svc, szB}, false, nil)
		if errCmp != nil {
			t.Fatalf("%s: %v", c.szName, errCmp)
		}
		if res.M_szVerdict != c.szVerdict || res.M_Head.M_bSame != c.bHead || res.M_Tail.M_bSame != c.bTail || res.M_bSumDone != c.bSum ||
			res.M_Head.M_iFirstDiff != c.iHeadDiff || res.M_Tail.M_iFirstDiff != c.iTailDiff {
			t.Errorf("%s: verdict=%s head=%v(%d) tail=%v(%d) sum=%v", c.szName, res.M_szVerdict, res.M_Head.M_bSame, res.M_Head.M_iFirstDiff,
				res.M_Tail.M_bSame, res.M_Tail.M_iFirstDiff, res.M_bSumDone)
		}
		if res.M_bSumDone {
			bSum := sha256.Sum256(c.bA)
			if res.M_szSumA != hex.EncodeToString(bSum[:]) {
				t.Errorf("%s: sumA %s", c.szName, res.M_szSumA)
			}
		}
	}
	// 이미 달라도 요청하면 checksum 을 계산한다
	szA, szB := filepath.Join(szDir, "a4"), filepath.Join(szDir, "b4")
	res, _ := CompareBinary(CompareSide{svc, szA}, CompareSide{svc, szB}, true, nil)
	if !res.M_bSumDone || res.M_szSumA == res.M_szSumB || res.M_szVerdict != G_cszCmpDiff {
		t.Errorf("force sum: %+v", res)
	}
	// 구간이 시작하는 자리
	if res.M_Tail.M_i64OffA != 20000-G_ciCompareEdge || res.M_Head.M_i64OffA != 0 {
		t.Errorf("offsets %d %d", res.M_Head.M_i64OffA, res.M_Tail.M_i64OffA)
	}
	// 폴더는 거절
	if _, errDir := CompareBinary(CompareSide{svc, szDir}, CompareSide{svc, szA}, false, nil); errDir == nil {
		t.Error("폴더는 비교할 수 없다")
	}
}

func TestCompareBinaryCancel(t *testing.T) {
	szDir := t.TempDir()
	svc := localSvc(t, "s1")
	szA, szB := filepath.Join(szDir, "a"), filepath.Join(szDir, "b")
	writeFile(t, szA, pattern(600*1024, 0))
	writeFile(t, szB, pattern(600*1024, 0))
	ctl := &CompareCtl{}
	iCalls := 0
	ctl.Progress = func(szPhase string, i64Done int64, i64Total int64) {
		iCalls++
		ctl.Cancel()
	}
	if _, errCmp := CompareBinary(CompareSide{svc, szA}, CompareSide{svc, szB}, false, ctl); !errors.Is(errCmp, ErrCompareCanceled) {
		t.Errorf("got %v", errCmp)
	}
	if iCalls == 0 {
		t.Error("진행 알림이 없다")
	}
}

func buildTrees(t *testing.T) (string, string) {
	szA, szB := filepath.Join(t.TempDir(), "A"), filepath.Join(t.TempDir(), "B")
	writeFile(t, filepath.Join(szA, "same.txt"), []byte("same"))
	writeFile(t, filepath.Join(szB, "same.txt"), []byte("same"))
	writeFile(t, filepath.Join(szA, "diff.txt"), []byte("aaaa"))
	writeFile(t, filepath.Join(szB, "diff.txt"), []byte("bbbb"))
	writeFile(t, filepath.Join(szA, "size.txt"), []byte("a"))
	writeFile(t, filepath.Join(szB, "size.txt"), []byte("bb"))
	writeFile(t, filepath.Join(szA, "onlyA.txt"), []byte("a"))
	writeFile(t, filepath.Join(szB, "onlyB.txt"), []byte("b"))
	writeFile(t, filepath.Join(szA, "sub", "deep", "x.bin"), pattern(20000, 0))
	writeFile(t, filepath.Join(szB, "sub", "deep", "x.bin"), pattern(20000, 0))
	bMid := pattern(20000, 0)
	bMid[10000] ^= 0xFF
	writeFile(t, filepath.Join(szA, "sub", "mid.bin"), pattern(20000, 0))
	writeFile(t, filepath.Join(szB, "sub", "mid.bin"), bMid)
	writeFile(t, filepath.Join(szA, "kind"), []byte("file"))
	writeFile(t, filepath.Join(szB, "kind", "inner.txt"), []byte("dir"))
	writeFile(t, filepath.Join(szA, "skip.txt.dtpart-0a1b2c3d"), []byte("part"))
	return szA, szB
}

func TestCompareTree(t *testing.T) {
	szA, szB := buildTrees(t)
	svcA, svcB := localSvc(t, "s1"), localSvc(t, "s2")
	mapWant := map[string]string{
		"same.txt": G_cszCmpSame, "diff.txt": G_cszCmpDiff, "size.txt": G_cszCmpDiff, "onlyA.txt": G_cszCmpOnlyA, "onlyB.txt": G_cszCmpOnlyB,
		"sub": G_cszCmpSame, "sub/deep": G_cszCmpSame, "sub/deep/x.bin": G_cszCmpSame, "sub/mid.bin": G_cszCmpDiff,
		"kind": G_cszCmpType, "kind/inner.txt": G_cszCmpOnlyB,
	}
	for _, szMode := range []string{G_cszCompareText, G_cszCompareBinary} {
		res, errCmp := CompareTree(CompareSide{svcA, szA}, CompareSide{svcB, szB}, szMode, nil)
		if errCmp != nil {
			t.Fatalf("%s: %v", szMode, errCmp)
		}
		if len(res.M_slEntries) != len(mapWant) || res.M_bTruncated {
			t.Errorf("%s: %d entries truncated=%v", szMode, len(res.M_slEntries), res.M_bTruncated)
		}
		szPrev := ""
		for _, entry := range res.M_slEntries {
			if entry.M_szStatus != mapWant[entry.M_szPath] {
				t.Errorf("%s: %s = %s want %s", szMode, entry.M_szPath, entry.M_szStatus, mapWant[entry.M_szPath])
			}
			if entry.M_szPath <= szPrev || strings.Contains(entry.M_szPath, `\`) {
				t.Errorf("%s: 순서·구분자 %q", szMode, entry.M_szPath)
			}
			szPrev = entry.M_szPath
		}
		if res.M_iSame != 2 || res.M_iDiff != 4 || res.M_iOnlyA != 1 || res.M_iOnlyB != 2 {
			t.Errorf("%s: same=%d diff=%d onlyA=%d onlyB=%d", szMode, res.M_iSame, res.M_iDiff, res.M_iOnlyA, res.M_iOnlyB)
		}
	}
}

func TestCompareTreeLimitAndCancel(t *testing.T) {
	szA, szB := t.TempDir(), t.TempDir()
	for iIdx := 0; iIdx < 30; iIdx++ {
		writeFile(t, filepath.Join(szA, fmt.Sprintf("f%02d", iIdx)), []byte("x"))
	}
	svc := localSvc(t, "s1")
	scan, errScan := scanTree(svc.be, szA, nil, 0)
	if errScan != nil || !scan.bFull || scan.bCut || len(scan.mapNode) != 30 {
		t.Errorf("scan: %d full=%v cut=%v err=%v", len(scan.mapNode), scan.bFull, scan.bCut, errScan)
	}
	ctl := &CompareCtl{}
	ctl.Cancel()
	if _, errCmp := CompareTree(CompareSide{svc, szA}, CompareSide{svc, szB}, G_cszCompareBinary, ctl); !errors.Is(errCmp, ErrCompareCanceled) {
		t.Errorf("cancel: %v", errCmp)
	}
	// 파일을 폴더로 비교하면 오류
	if _, errFile := CompareTree(CompareSide{svc, filepath.Join(szA, "f00")}, CompareSide{svc, szB}, G_cszCompareBinary, nil); errFile == nil {
		t.Error("파일은 폴더 비교 대상이 아니다")
	}
}

func TestSumMany(t *testing.T) {
	szSumA, szSumB := strings.Repeat("a", 64), strings.Repeat("b", 64)
	var szSeen string
	pHash := &remoteHash{fnExec: func(szCommand string) ([]byte, error) {
		if strings.HasPrefix(szCommand, "printf '%s' ") {
			return []byte(g_cszQuoteProbe), nil
		}
		szSeen = szCommand
		return []byte(szSumA + "  /d/a\n" + szSumB + "  /d/it's\n"), nil
	}}
	slSums, bOk := pHash.sumMany([]string{"/d/a", "/d/it's"})
	if !bOk || slSums[0] != szSumA || slSums[1] != szSumB {
		t.Errorf("%v %v", slSums, bOk)
	}
	if !strings.Contains(szSeen, `'/d/it'\''s'`) {
		t.Errorf("따옴표 처리: %s", szSeen)
	}
	// 줄 수가 다르면 믿지 않는다
	pShort := &remoteHash{fnExec: func(string) ([]byte, error) { return []byte(szSumA + "  /d/a\n"), nil }}
	if _, bShort := pShort.sumMany([]string{"/d/a", "/d/b"}); bShort {
		t.Error("줄 수가 모자라면 실패여야 한다")
	}
	// 줄 수가 맞아도 이름이 요청한 것과 다르면 믿지 않는다 (앞 명령이 일부만 내고 실패한 뒤 뒤 명령이 이어 낸 경우)
	pMixed := &remoteHash{fnExec: func(string) ([]byte, error) {
		return []byte(szSumA + "  /d/a\n" + szSumB + "  /d/a\n"), nil
	}}
	if _, bMixed := pMixed.sumMany([]string{"/d/a", "/d/b"}); bMixed {
		t.Error("이름이 다르면 실패여야 한다")
	}
	// 이진 방식 표시(*)가 붙은 줄은 받는다
	pStar := &remoteHash{fnExec: func(string) ([]byte, error) { return []byte(szSumA + " */d/a\n"), nil }}
	if slStar, bStar := pStar.sumMany([]string{"/d/a"}); !bStar || slStar[0] != szSumA {
		t.Errorf("이진 표시: %v %v", slStar, bStar)
	}
	// 상대 경로·줄바꿈이 든 이름은 셸에 넘기지 않는다
	if _, bRel := pHash.sumMany([]string{"rel"}); bRel {
		t.Error("상대 경로")
	}
	if _, bNl := pHash.sumMany([]string{"/a\nb"}); bNl {
		t.Error("줄바꿈")
	}
}

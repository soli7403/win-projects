package sftpfs

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

// 파일·폴더 비교 (spec/behavior/compare.md). 두 쪽은 서로 다른 세션(서버·이 PC)일 수 있다.
//   - binary: 크기 → 첫 5KB → 마지막 5KB → checksum(SHA-256)
//   - 폴더: 아래 폴더까지 훑어 상대 경로로 짝을 지어 한쪽에만·같음·다름

// G_ciCompareEdge 는 binary 비교에서 앞·뒤로 읽는 크기(5KB)다.
const G_ciCompareEdge = 5 * 1024

// 폴더 비교의 상한: 항목 수(양쪽을 합친 상대 경로 수), 깊이.
const (
	G_ciCompareTreeMax   = 5000
	G_ciCompareDepthMax  = 20
	g_ciSumBatchFiles    = 100
	g_ciSumBatchPathSize = 16 * 1024
)

// 비교 방식.
const (
	G_cszCompareText   = "text"
	G_cszCompareBinary = "binary"
)

// 폴더 비교 항목의 상태.
const (
	G_cszCmpSame  = "same"
	G_cszCmpDiff  = "diff"
	G_cszCmpOnlyA = "onlyA"
	G_cszCmpOnlyB = "onlyB"
	G_cszCmpType  = "type" // 한쪽은 파일, 한쪽은 폴더
	G_cszCmpSkip  = "skip" // 링크·특수 파일 — 내용을 비교하지 않았다
	// G_cszCmpUnread 는 읽을 수 없어(권한 없음 · 훑은 뒤 사라짐) 비교하지 못한 파일·폴더다.
	G_cszCmpUnread = "unread"
)

// ErrCompareCanceled 는 사용자가 비교를 취소했다는 뜻이다.
var ErrCompareCanceled = errors.New("compare canceled")

// ErrCompareNotDir 는 폴더 비교의 한쪽이 폴더가 아니라는 뜻이다.
var ErrCompareNotDir = errors.New("not a directory")

// ErrCompareBadMode 는 비교 방식이 text·binary 가 아니라는 뜻이다.
var ErrCompareBadMode = errors.New("unknown compare mode")

// CompareSide 는 비교하는 한쪽이다.
type CompareSide struct {
	Svc  *Service
	Path string
}

// CompareCtl 은 비교 한 번의 취소 표시와 진행 알림이다. nil 이어도 된다.
type CompareCtl struct {
	bCanceled atomic.Bool
	// Progress 는 진행을 알린다: szPhase 는 "sumA"·"sumB"(읽은 바이트/전체) 또는 "scan"·"files"(끝낸 수/전체).
	Progress func(szPhase string, i64Done int64, i64Total int64)
}

// Cancel 은 비교를 멈추게 한다.
func (pCtl *CompareCtl) Cancel() {
	if pCtl != nil {
		pCtl.bCanceled.Store(true)
	}
}

func (pCtl *CompareCtl) canceled() bool { return pCtl != nil && pCtl.bCanceled.Load() }

func (pCtl *CompareCtl) progress(szPhase string, i64Done int64, i64Total int64) {
	if pCtl != nil && pCtl.Progress != nil {
		pCtl.Progress(szPhase, i64Done, i64Total)
	}
}

// EdgeResult 는 앞 또는 뒤 5KB 구간의 비교 결과다.
type EdgeResult struct {
	M_bSame bool `json:"same"`
	// M_iFirstDiff 는 구간 안에서 처음 다른 자리(0부터), 같으면 -1. 길이만 다르면 짧은 쪽의 길이.
	M_iFirstDiff int `json:"firstDiff"`
	// M_i64OffA·B 는 구간이 파일에서 시작하는 자리, M_szA·B 는 구간의 바이트(base64)다.
	M_i64OffA int64  `json:"offA"`
	M_i64OffB int64  `json:"offB"`
	M_szA     string `json:"a"`
	M_szB     string `json:"b"`
}

// BinaryResult 는 binary 비교 결과다.
type BinaryResult struct {
	M_i64SizeA int64      `json:"sizeA"`
	M_i64SizeB int64      `json:"sizeB"`
	M_Head     EdgeResult `json:"head"`
	M_Tail     EdgeResult `json:"tail"`
	// M_bSumDone 은 checksum 을 계산했다는 뜻이다. 앞에서 이미 다르면 bForceSum 일 때만 계산한다.
	M_bSumDone bool   `json:"sumDone"`
	M_szSumA   string `json:"sumA"`
	M_szSumB   string `json:"sumB"`
	// M_szVerdict 는 판정이다: same(크기·앞·뒤·checksum 모두 같음) · diff.
	M_szVerdict string `json:"verdict"`
}

// firstDiff 는 두 바이트열이 처음 다른 자리다. 같으면 -1.
func firstDiff(bA []byte, bB []byte) int {
	iMin := len(bA)
	if len(bB) < iMin {
		iMin = len(bB)
	}
	for iIdx := 0; iIdx < iMin; iIdx++ {
		if bA[iIdx] != bB[iIdx] {
			return iIdx
		}
	}
	if len(bA) != len(bB) {
		return iMin
	}
	return -1
}

func compareEdge(a CompareSide, i64OffA int64, b CompareSide, i64OffB int64) (EdgeResult, error) {
	bA, errA := readRange(a.Svc.be, a.Path, i64OffA, G_ciCompareEdge)
	if errA != nil {
		return EdgeResult{}, errA
	}
	bB, errB := readRange(b.Svc.be, b.Path, i64OffB, G_ciCompareEdge)
	if errB != nil {
		return EdgeResult{}, errB
	}
	iDiff := firstDiff(bA, bB)
	return EdgeResult{
		M_bSame: iDiff < 0, M_iFirstDiff: iDiff, M_i64OffA: i64OffA, M_i64OffB: i64OffB,
		M_szA: base64.StdEncoding.EncodeToString(bA), M_szB: base64.StdEncoding.EncodeToString(bB),
	}, nil
}

// tailOffset 은 마지막 5KB 구간이 시작하는 자리다 (파일이 그보다 작으면 0).
func tailOffset(i64Size int64) int64 {
	if i64Size > G_ciCompareEdge {
		return i64Size - G_ciCompareEdge
	}
	return 0
}

// CompareBinary 는 두 파일을 binary 방식으로 비교한다.
// checksum 은 크기·앞·뒤가 모두 같을 때 계산하고, 이미 다르면 bForceSum 일 때만 계산한다(큰 파일에서 헛일을 줄인다).
func CompareBinary(a CompareSide, b CompareSide, bForceSum bool, pCtl *CompareCtl) (*BinaryResult, error) {
	infoA, errA := a.Svc.be.Stat(a.Path)
	if errA != nil {
		return nil, errA
	}
	infoB, errB := b.Svc.be.Stat(b.Path)
	if errB != nil {
		return nil, errB
	}
	if infoA.IsDir() || infoB.IsDir() {
		return nil, ErrTextIsDir
	}
	// 장치·파이프 같은 특수 파일은 읽기가 끝나지 않거나 서버 쪽에서 막힌다 (red team 2026-12-09).
	if !infoA.Mode().IsRegular() || !infoB.Mode().IsRegular() {
		return nil, ErrTextNotRegular
	}
	res := &BinaryResult{M_i64SizeA: infoA.Size(), M_i64SizeB: infoB.Size()}
	var errEdge error
	if res.M_Head, errEdge = compareEdge(a, 0, b, 0); errEdge != nil {
		return nil, errEdge
	}
	if res.M_Tail, errEdge = compareEdge(a, tailOffset(res.M_i64SizeA), b, tailOffset(res.M_i64SizeB)); errEdge != nil {
		return nil, errEdge
	}
	bEarlyDiff := res.M_i64SizeA != res.M_i64SizeB || !res.M_Head.M_bSame || !res.M_Tail.M_bSame
	if !bEarlyDiff || bForceSum {
		var errSum error
		if res.M_szSumA, errSum = fileSum(a, res.M_i64SizeA, "sumA", pCtl); errSum != nil {
			return nil, errSum
		}
		if res.M_szSumB, errSum = fileSum(b, res.M_i64SizeB, "sumB", pCtl); errSum != nil {
			return nil, errSum
		}
		res.M_bSumDone = true
	}
	res.M_szVerdict = G_cszCmpDiff
	if !bEarlyDiff && res.M_bSumDone && res.M_szSumA == res.M_szSumB {
		res.M_szVerdict = G_cszCmpSame
	}
	return res, nil
}

// fileSum 은 파일의 SHA-256 이다: 서버 파일은 서버에서 계산하고(sha256sum·shasum), 안 되면 SFTP 로 끝까지 읽어 계산한다.
func fileSum(side CompareSide, i64Size int64, szPhase string, pCtl *CompareCtl) (string, error) {
	if pCtl.canceled() {
		return "", ErrCompareCanceled
	}
	if hasher, bHas := side.Svc.be.(interface{ remoteSum(string) (string, bool) }); bHas && !side.Svc.be.IsLocal() {
		szSum, bOk, errWait := waitRemote(pCtl, func() (string, bool) { return hasher.remoteSum(side.Path) })
		if errWait != nil {
			return "", errWait
		}
		if bOk {
			return szSum, nil
		}
	}
	return readSumProgress(side.Svc.be, side.Path, i64Size, szPhase, pCtl)
}

// waitRemote 는 서버 명령(fnCall)을 기다리되 취소되면 곧바로 ErrCompareCanceled 로 돌아온다.
// 서버 명령은 중간에 멈출 길이 없어(exec 채널의 표준 출력을 끝까지 받는다) 서버에서는 끝날 때까지 돌고, 그 결과는 버린다.
func waitRemote[T any](pCtl *CompareCtl, fnCall func() (T, bool)) (T, bool, error) {
	type reply struct {
		val T
		bOk bool
	}
	chDone := make(chan reply, 1)
	go func() {
		val, bOk := fnCall()
		chDone <- reply{val, bOk}
	}()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case got := <-chDone:
			return got.val, got.bOk, nil
		case <-tick.C:
			if pCtl.canceled() {
				var zero T
				return zero, false, ErrCompareCanceled
			}
		}
	}
}

// readSumProgress 는 파일을 끝까지 읽어 SHA-256 을 계산한다 (진행 알림·취소).
func readSumProgress(be Backend, szPath string, i64Size int64, szPhase string, pCtl *CompareCtl) (string, error) {
	src, errOpen := be.OpenRead(szPath)
	if errOpen != nil {
		return "", errOpen
	}
	defer src.Close()
	hashSum := sha256.New()
	bBuf := make([]byte, 256*1024)
	i64Done := int64(0)
	for {
		if pCtl.canceled() {
			return "", ErrCompareCanceled
		}
		nRead, errRead := src.Read(bBuf)
		hashSum.Write(bBuf[:nRead])
		i64Done += int64(nRead)
		if szPhase != "" {
			pCtl.progress(szPhase, i64Done, i64Size)
		}
		if errRead == io.EOF {
			return hex.EncodeToString(hashSum.Sum(nil)), nil
		}
		if errRead != nil {
			return "", errRead
		}
	}
}

// sumMany 는 서버에서 여러 파일의 SHA-256 을 한 번에 계산한다 (왕복을 줄인다). 결과는 slPaths 와 같은 순서다.
// 하나라도 못 구하면 bOk=false — 호출자가 파일마다 따로 구한다.
func (pHash *remoteHash) sumMany(slPaths []string) ([]string, bool) {
	if pHash == nil || len(slPaths) == 0 {
		return nil, false
	}
	pHash.mtxData.Lock()
	fnExec, bUnsupported := pHash.fnExec, pHash.bUnsupported
	pHash.mtxData.Unlock()
	if fnExec == nil || bUnsupported {
		return nil, false
	}
	var sbArgs strings.Builder
	for _, szPath := range slPaths {
		if !pHash.canPass(szPath) {
			return nil, false // 인용이 통하는지 모르는 셸에는 넘기지 않는다 (resume.go canPass)
		}
		sbArgs.WriteString(" " + shellQuote(szPath))
	}
	szArgs := sbArgs.String()
	bOut, errExec := fnExec("sha256sum" + szArgs + " 2>/dev/null || shasum -a 256" + szArgs + " 2>/dev/null")
	if errExec != nil {
		return nil, false
	}
	slLines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(bOut), "\r\n", "\n")), "\n")
	if len(slLines) != len(slPaths) {
		return nil, false
	}
	slSums := make([]string, len(slLines))
	for iIdx, szLine := range slLines {
		// 줄의 이름이 요청한 경로와 같아야 한다 — 앞 명령이 몇 개만 내고 실패한 뒤 뒤 명령이 또 몇 개를 내면
		// 줄 수는 맞아도 다른 파일의 해시가 끼어든다. 이름을 `\` 로 꾸민 줄(특수 문자)은 견줄 수 없어 믿지 않는다.
		szSum := parseHashLine(szLine)
		if szSum == "" || strings.HasPrefix(szLine, `\`) || !strings.HasSuffix(szLine, slPaths[iIdx]) {
			return nil, false
		}
		if szName := strings.TrimLeft(szLine[len(szSum):], " \t*"); szName != slPaths[iIdx] {
			return nil, false
		}
		slSums[iIdx] = szSum
	}
	return slSums, true
}

func (be sftpBackend) remoteSumMany(slPaths []string) ([]string, bool) {
	return be.pHash.sumMany(slPaths)
}

// TreeEntry 는 폴더 비교의 항목 하나다.
type TreeEntry struct {
	// M_szPath 는 비교한 폴더 기준 상대 경로다 (구분자는 언제나 "/").
	M_szPath   string `json:"path"`
	M_bIsDir   bool   `json:"isDir"`
	M_szStatus string `json:"status"`
	M_i64SizeA int64  `json:"sizeA"`
	M_i64SizeB int64  `json:"sizeB"`
	// M_szBy 는 파일 짝을 판정한 방식이다 (text·binary). text 방식에서 한도를 넘는 파일은 binary 로 판정한다.
	M_szBy string `json:"by,omitempty"`
}

// TreeResult 는 폴더 비교 결과다.
type TreeResult struct {
	M_slEntries []TreeEntry `json:"entries"`
	// M_bTruncated 는 항목 수·깊이 상한에 걸려 다 훑지 못했다는 뜻이다.
	M_bTruncated bool `json:"truncated"`
	M_iSame      int  `json:"same"`
	M_iDiff      int  `json:"diff"`
	M_iOnlyA     int  `json:"onlyA"`
	M_iOnlyB     int  `json:"onlyB"`
	// M_iUnread 는 읽을 수 없어 비교하지 못한 항목 수다 — 0 이 아니면 "같다"고 말하지 않는다.
	M_iUnread int `json:"unread"`
}

// g_iCompareTreeBudget 은 한쪽에서 훑는 항목 수의 상한이다 (시험에서 줄여 본다).
var g_iCompareTreeBudget = G_ciCompareTreeMax

// treeNode 는 훑은 항목 하나다.
type treeNode struct {
	bIsDir   bool
	bRegular bool
	// bUnread 는 폴더인데 안을 읽지 못했다는 뜻이다 (권한 없음 등) — 그 아래는 비교하지 않는다.
	bUnread bool
	i64Size int64
}

// special 은 링크·장치·파이프처럼 내용을 비교하지 않는 항목인지다.
func (node treeNode) special() bool { return !node.bIsDir && !node.bRegular }

// treeScan 은 한쪽 폴더를 훑은 결과다.
type treeScan struct {
	mapNode map[string]treeNode
	// bFull 은 상한(항목 수·깊이)에 걸리지 않고 다 훑었다는 뜻이다.
	bFull bool
	// bCut 는 항목 수 상한에 걸려 멈췄다는 뜻이고, szLast 는 그때 마지막으로 넣은 상대 경로다.
	// 훑는 순서(relLess)로 szLast 까지는 빠짐없이 훑었다.
	bCut   bool
	szLast string
}

// relLess 는 상대 경로의 순서다: "/" 로 나눈 조각끼리 견주고, 폴더는 그 아래 항목보다 앞이다.
// 글자 그대로 정렬하면 `-`·`.` 이 `/` 보다 앞이라 "build/out" 이 "build.ps1" 뒤로 가서 다른 폴더 아래처럼 보인다.
// scanTree 가 폴더마다 이름순으로 훑으므로 이 순서가 곧 훑는 순서다.
func relLess(szA string, szB string) bool {
	slA, slB := strings.Split(szA, "/"), strings.Split(szB, "/")
	for iIdx := 0; iIdx < len(slA) && iIdx < len(slB); iIdx++ {
		if slA[iIdx] != slB[iIdx] {
			return slA[iIdx] < slB[iIdx]
		}
	}
	return len(slA) < len(slB)
}

// isUnreadable 은 그 항목만 "읽지 못함"으로 두고 비교를 이어 갈 오류인지 본다 (권한 없음 · 훑은 뒤 사라짐).
// 연결 끊김 같은 그 밖의 오류는 비교 전체를 멈춘다.
func isUnreadable(errIn error) bool {
	return errors.Is(errIn, fs.ErrPermission) || errors.Is(errIn, fs.ErrNotExist)
}

// scanTree 는 폴더 아래를 훑어 상대 경로 → 항목 표를 만든다. 링크는 따라가지 않는다. 쓰는 중인 임시 파일은 뺀다.
// 폴더마다 이름순으로 훑는다 — 서버가 주는 순서는 정해져 있지 않아, 상한에 걸렸을 때 양쪽이 서로 다른 데서 끊기지 않게 한다.
// 읽을 수 없는 아래 폴더는 그 폴더만 표시하고 이어 간다. i64Base 는 진행 알림에 더할 수(먼저 훑은 쪽의 항목 수)다.
func scanTree(be Backend, szRoot string, pCtl *CompareCtl, i64Base int64) (*treeScan, error) {
	scan := &treeScan{mapNode: map[string]treeNode{}, bFull: true}
	iBudget := g_iCompareTreeBudget
	var fnWalk func(szDir string, szRel string, iDepth int) error
	fnWalk = func(szDir string, szRel string, iDepth int) error {
		if pCtl.canceled() {
			return ErrCompareCanceled
		}
		slInfos, errRead := be.ReadDir(szDir)
		if errRead != nil {
			if szRel == "" || !isUnreadable(errRead) {
				return errRead
			}
			node := scan.mapNode[szRel]
			node.bUnread = true
			scan.mapNode[szRel] = node
			return nil
		}
		sort.Slice(slInfos, func(iA int, iB int) bool { return slInfos[iA].Name() < slInfos[iB].Name() })
		for _, info := range slInfos {
			if scan.bCut {
				return nil
			}
			szName := info.Name()
			if szName == "." || szName == ".." || IsPartName(szName) {
				continue
			}
			if iBudget <= 0 {
				scan.bCut, scan.bFull = true, false
				return nil
			}
			iBudget--
			szChildRel := szName
			if szRel != "" {
				szChildRel = szRel + "/" + szName
			}
			bLink := info.Mode()&fs.ModeSymlink != 0
			node := treeNode{bIsDir: info.IsDir() && !bLink, bRegular: info.Mode().IsRegular(), i64Size: info.Size()}
			scan.mapNode[szChildRel] = node
			scan.szLast = szChildRel
			pCtl.progress("scan", i64Base+int64(len(scan.mapNode)), 0)
			if !node.bIsDir {
				continue
			}
			if iDepth+1 >= G_ciCompareDepthMax {
				scan.bFull = false
				continue
			}
			if errSub := fnWalk(be.Join(szDir, szName), szChildRel, iDepth+1); errSub != nil {
				return errSub
			}
		}
		return nil
	}
	errWalk := fnWalk(szRoot, "", 0)
	return scan, errWalk
}

// trimCut 는 항목 수 상한에 걸린 쪽이 있으면, 양쪽 모두 "끝까지 훑은 데"까지만 남긴다.
// 한쪽만 더 훑은 범위를 남기면 그 항목들이 반대쪽에 없는 것처럼("한쪽에만") 보인다 (red team 2026-12-09).
func trimCut(scanA *treeScan, scanB *treeScan) {
	szCut, bCut := "", false
	for _, scan := range []*treeScan{scanA, scanB} {
		if scan.bCut && (!bCut || relLess(scan.szLast, szCut)) {
			szCut, bCut = scan.szLast, true
		}
	}
	if !bCut {
		return
	}
	for _, scan := range []*treeScan{scanA, scanB} {
		for szRel := range scan.mapNode {
			if relLess(szCut, szRel) {
				delete(scan.mapNode, szRel)
			}
		}
	}
}

// underHidden 은 szRel 의 윗폴더 가운데 아래를 비교하지 않기로 한 것(mapHide)이 있는지 본다.
func underHidden(szRel string, mapHide map[string]bool) bool {
	for {
		iCut := strings.LastIndex(szRel, "/")
		if iCut < 0 {
			return false
		}
		szRel = szRel[:iCut]
		if mapHide[szRel] {
			return true
		}
	}
}

// relJoin 은 비교한 폴더와 상대 경로("/" 구분)로 그 파일시스템의 경로를 만든다.
func relJoin(be Backend, szRoot string, szRel string) string {
	szOut := szRoot
	for _, szPart := range strings.Split(szRel, "/") {
		szOut = be.Join(szOut, szPart)
	}
	return szOut
}

// CompareTree 는 두 폴더를 아래 폴더까지 비교한다. szMode 는 파일 짝의 판정 방식(text·binary)이다.
//   - text: 크기가 다르면 다름, 같으면 내용을 읽어 비교. 한도(G_ciTextMax)를 넘는 파일은 binary 로 판정한다.
//   - binary: 크기 → 첫 5KB → 마지막 5KB → checksum.
//
// 읽을 수 없는 파일·폴더는 그 항목만 unread 로 두고 이어 간다. 링크·특수 파일은 skip.
func CompareTree(a CompareSide, b CompareSide, szMode string, pCtl *CompareCtl) (*TreeResult, error) {
	if szMode != G_cszCompareText && szMode != G_cszCompareBinary {
		return nil, ErrCompareBadMode
	}
	for _, side := range []CompareSide{a, b} {
		info, errStat := side.Svc.be.Stat(side.Path)
		if errStat != nil {
			return nil, errStat
		}
		if !info.IsDir() {
			return nil, ErrCompareNotDir
		}
	}
	scanA, errA := scanTree(a.Svc.be, a.Path, pCtl, 0)
	if errA != nil {
		return nil, errA
	}
	scanB, errB := scanTree(b.Svc.be, b.Path, pCtl, int64(len(scanA.mapNode)))
	if errB != nil {
		return nil, errB
	}
	res := &TreeResult{M_bTruncated: !scanA.bFull || !scanB.bFull}
	trimCut(scanA, scanB)
	mapA, mapB := scanA.mapNode, scanB.mapNode
	slRel := make([]string, 0, len(mapA)+len(mapB))
	for szRel := range mapA {
		slRel = append(slRel, szRel)
	}
	for szRel := range mapB {
		if _, bInA := mapA[szRel]; !bInA {
			slRel = append(slRel, szRel)
		}
	}
	sort.Slice(slRel, func(iA int, iB int) bool { return relLess(slRel[iA], slRel[iB]) })
	res.M_slEntries = make([]TreeEntry, 0, len(slRel))
	mapHide := map[string]bool{} // 아래를 비교하지 않는 폴더(읽지 못함 · 한쪽이 링크)
	var slPairs []int            // 내용을 비교할 파일 짝의 M_slEntries 자리
	for _, szRel := range slRel {
		if underHidden(szRel, mapHide) {
			continue // 한쪽만 훑은 폴더의 아래 — "한쪽에만"으로 보이면 거짓이다
		}
		nodeA, bInA := mapA[szRel]
		nodeB, bInB := mapB[szRel]
		entry := TreeEntry{M_szPath: szRel, M_bIsDir: nodeA.bIsDir || nodeB.bIsDir, M_i64SizeA: nodeA.i64Size, M_i64SizeB: nodeB.i64Size}
		switch {
		case !bInB:
			entry.M_szStatus = G_cszCmpOnlyA
		case !bInA:
			entry.M_szStatus = G_cszCmpOnlyB
		case nodeA.special() || nodeB.special():
			entry.M_szStatus = G_cszCmpSkip
			mapHide[szRel] = entry.M_bIsDir // 링크 ↔ 진짜 폴더: 폴더 쪽의 아래 항목은 보이지 않는다
		case nodeA.bIsDir != nodeB.bIsDir:
			entry.M_szStatus = G_cszCmpType
		case nodeA.bIsDir:
			entry.M_szStatus = G_cszCmpSame // 아래 항목의 결과로 화면이 다시 칠한다
			if nodeA.bUnread || nodeB.bUnread {
				entry.M_szStatus = G_cszCmpUnread
				mapHide[szRel] = true
			}
		case nodeA.i64Size != nodeB.i64Size:
			entry.M_szStatus, entry.M_szBy = G_cszCmpDiff, szMode
		default:
			slPairs = append(slPairs, len(res.M_slEntries))
		}
		if entry.M_bIsDir {
			entry.M_i64SizeA, entry.M_i64SizeB = 0, 0
		}
		res.M_slEntries = append(res.M_slEntries, entry)
	}
	if errPairs := compareTreePairs(a, b, szMode, res.M_slEntries, slPairs, pCtl); errPairs != nil {
		return nil, errPairs
	}
	for _, entry := range res.M_slEntries {
		if entry.M_bIsDir && entry.M_szStatus == G_cszCmpSame {
			continue
		}
		switch entry.M_szStatus {
		case G_cszCmpSame:
			res.M_iSame++
		case G_cszCmpDiff, G_cszCmpType:
			res.M_iDiff++
		case G_cszCmpOnlyA:
			res.M_iOnlyA++
		case G_cszCmpOnlyB:
			res.M_iOnlyB++
		case G_cszCmpUnread:
			res.M_iUnread++
		}
	}
	return res, nil
}

// comparePair 는 크기가 같다고 알려진 파일 짝 하나를 판정한다. bNeedSum 이면 앞뒤가 같아 checksum 으로 마저 봐야 한다.
// 서버가 알린 크기는 믿지 않는다 — /proc 처럼 크기 0 으로 보이는 파일도 내용이 있다 (red team 2026-12-09).
func comparePair(sideA CompareSide, sideB CompareSide, szMode string, i64Size int64) (string, string, bool, error) {
	if szMode == G_cszCompareText && i64Size <= G_ciTextMax {
		bA, errA := readRange(sideA.Svc.be, sideA.Path, 0, G_ciTextMax+1)
		if errA != nil {
			return "", "", false, errA
		}
		bB, errB := readRange(sideB.Svc.be, sideB.Path, 0, G_ciTextMax+1)
		if errB != nil {
			return "", "", false, errB
		}
		if len(bA) <= G_ciTextMax && len(bB) <= G_ciTextMax {
			if bytes.Equal(bA, bB) {
				return G_cszCmpSame, G_cszCompareText, false, nil
			}
			return G_cszCmpDiff, G_cszCompareText, false, nil
		}
		// 알린 크기보다 길어 한도를 넘는다 → binary 로 판정한다
	}
	bHeadA, errHeadA := readRange(sideA.Svc.be, sideA.Path, 0, G_ciCompareEdge)
	if errHeadA != nil {
		return "", "", false, errHeadA
	}
	bHeadB, errHeadB := readRange(sideB.Svc.be, sideB.Path, 0, G_ciCompareEdge)
	if errHeadB != nil {
		return "", "", false, errHeadB
	}
	if !bytes.Equal(bHeadA, bHeadB) {
		return G_cszCmpDiff, G_cszCompareBinary, false, nil
	}
	if len(bHeadA) < G_ciCompareEdge {
		return G_cszCmpSame, G_cszCompareBinary, false, nil // 앞 5KB 안에서 파일이 끝났다 — 전체를 본 것이다
	}
	if i64Size > G_ciCompareEdge {
		bTail, errTail := sameRange(sideA.Svc.be, sideA.Path, sideB.Svc.be, sideB.Path, tailOffset(i64Size), G_ciCompareEdge)
		if errTail != nil {
			return "", "", false, errTail
		}
		if !bTail {
			return G_cszCmpDiff, G_cszCompareBinary, false, nil
		}
	}
	return "", G_cszCompareBinary, true, nil
}

// compareTreePairs 는 크기가 같은 파일 짝들의 내용을 비교해 상태를 채운다.
func compareTreePairs(a CompareSide, b CompareSide, szMode string, slEntries []TreeEntry, slPairs []int, pCtl *CompareCtl) error {
	var slNeedSum []int
	for iDone, iAt := range slPairs {
		if pCtl.canceled() {
			return ErrCompareCanceled
		}
		pEntry := &slEntries[iAt]
		sideA := CompareSide{Svc: a.Svc, Path: relJoin(a.Svc.be, a.Path, pEntry.M_szPath)}
		sideB := CompareSide{Svc: b.Svc, Path: relJoin(b.Svc.be, b.Path, pEntry.M_szPath)}
		szStatus, szBy, bNeedSum, errPair := comparePair(sideA, sideB, szMode, pEntry.M_i64SizeA)
		switch {
		case errPair != nil && isUnreadable(errPair):
			pEntry.M_szStatus = G_cszCmpUnread
		case errPair != nil:
			return errPair
		case bNeedSum:
			pEntry.M_szBy = szBy
			slNeedSum = append(slNeedSum, iAt)
			continue
		default:
			pEntry.M_szStatus, pEntry.M_szBy = szStatus, szBy
		}
		pCtl.progress("files", int64(iDone+1), int64(len(slPairs)))
	}
	if len(slNeedSum) == 0 {
		return nil
	}
	slSumA, errSumA := treeSums(a, slEntries, slNeedSum, pCtl)
	if errSumA != nil {
		return errSumA
	}
	slSumB, errSumB := treeSums(b, slEntries, slNeedSum, pCtl)
	if errSumB != nil {
		return errSumB
	}
	for iIdx, iAt := range slNeedSum {
		switch {
		case slSumA[iIdx] == "" || slSumB[iIdx] == "":
			slEntries[iAt].M_szStatus = G_cszCmpUnread
		case slSumA[iIdx] == slSumB[iIdx]:
			slEntries[iAt].M_szStatus = G_cszCmpSame
		default:
			slEntries[iAt].M_szStatus = G_cszCmpDiff
		}
	}
	pCtl.progress("files", int64(len(slPairs)), int64(len(slPairs)))
	return nil
}

// treeSums 는 한쪽의 파일들(slAt 이 가리키는 항목)의 SHA-256 을 구한다. 서버는 여러 파일을 묶어 한 번에, 안 되면 하나씩.
// 읽을 수 없는 파일의 자리는 빈 문자열이다.
func treeSums(side CompareSide, slEntries []TreeEntry, slAt []int, pCtl *CompareCtl) ([]string, error) {
	slPaths := make([]string, len(slAt))
	for iIdx, iAt := range slAt {
		slPaths[iIdx] = relJoin(side.Svc.be, side.Path, slEntries[iAt].M_szPath)
	}
	slSums := make([]string, len(slPaths))
	many, bMany := side.Svc.be.(interface {
		remoteSumMany([]string) ([]string, bool)
	})
	for iFrom := 0; iFrom < len(slPaths); {
		if pCtl.canceled() {
			return nil, ErrCompareCanceled
		}
		iTo, iBytes := iFrom, 0
		for iTo < len(slPaths) && iTo-iFrom < g_ciSumBatchFiles && (iTo == iFrom || iBytes+len(slPaths[iTo]) <= g_ciSumBatchPathSize) {
			iBytes += len(slPaths[iTo])
			iTo++
		}
		bDone := false
		if bMany && !side.Svc.be.IsLocal() {
			slBatch, bOk, errWait := waitRemote(pCtl, func() ([]string, bool) { return many.remoteSumMany(slPaths[iFrom:iTo]) })
			if errWait != nil {
				return nil, errWait
			}
			if bOk {
				copy(slSums[iFrom:iTo], slBatch)
				bDone = true
			}
		}
		for iIdx := iFrom; !bDone && iIdx < iTo; iIdx++ {
			szSum, errSum := fileSum(CompareSide{Svc: side.Svc, Path: slPaths[iIdx]}, 0, "", pCtl)
			if errSum != nil {
				if isUnreadable(errSum) {
					continue
				}
				return nil, errSum
			}
			slSums[iIdx] = szSum
		}
		iFrom = iTo
	}
	return slSums, nil
}

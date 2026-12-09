package app

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"dariterm/internal/i18n"
	"dariterm/internal/sftpfs"
	"dariterm/internal/textenc"
	"dariterm/internal/vault"
)

// 내장 편집기(spec/behavior/editor.md)와 파일·폴더 비교(spec/behavior/compare.md)의 채널.
// 둘 다 별도 창이다(편집 창 `?view=editor`, 비교 창 `?view=compare`). 창은 main 패키지가 만든다(FileWindowsHost).
// 본창이 "이 파일을 열어라"·"이 둘을 비교하라"를 요청하면 여기 대기 목록에 넣고 창을 띄운다 — 창의 화면이
// 준비되면(또는 이미 떠 있으면 이벤트를 받고) 대기 목록을 가져간다(창이 뜨는 중에 온 요청을 잃지 않는다).

// FileWindowsHost 는 편집 창·비교 창을 다루는 main 패키지 쪽 구현이다 (Wails v3 창).
type FileWindowsHost interface {
	OpenEditorWindow()  // 없으면 만들고, 있으면 보이고 앞으로
	OpenCompareWindow() // 없으면 만들고, 있으면 보이고 앞으로
	// SaveEditorFileAs 는 편집 창 위에 저장 대화상자를 연다. 취소면 bOk=false.
	SaveEditorFileAs(szTitle string, szDefaultName string) (string, bool)
}

var (
	g_mtxFileWindowsHost sync.Mutex
	g_pFileWindowsHost   FileWindowsHost
)

// SetFileWindowsHost 는 main.go 가 시작 때 편집 창·비교 창 구현을 등록한다.
func SetFileWindowsHost(host FileWindowsHost) {
	g_mtxFileWindowsHost.Lock()
	defer g_mtxFileWindowsHost.Unlock()
	g_pFileWindowsHost = host
}

func fileWindowsHost() FileWindowsHost {
	g_mtxFileWindowsHost.Lock()
	defer g_mtxFileWindowsHost.Unlock()
	return g_pFileWindowsHost
}

// g_durCompareProgress 는 비교 진행 이벤트를 보내는 최소 간격이다.
const g_durCompareProgress = 100 * time.Millisecond

// fileRef 는 세션의 파일(또는 폴더) 하나다.
type fileRef struct {
	M_szSessionId string `json:"sessionId"`
	M_szPath      string `json:"path"`
}

// fileSide 는 창에 보이는 한쪽의 정보다.
type fileSide struct {
	M_szSessionId string `json:"sessionId"`
	M_szPath      string `json:"path"`
	M_szName      string `json:"name"`
	M_szTitle     string `json:"title"` // 세션 제목
	M_bLocal      bool   `json:"local"` // 이 PC 의 파일(로컬 터미널)
	M_szEnv       string `json:"env,omitempty"`
}

// compareRequest 는 비교 한 건이다.
type compareRequest struct {
	M_A      fileSide `json:"a"`
	M_B      fileSide `json:"b"`
	M_szMode string   `json:"mode"` // text·binary
	M_bIsDir bool     `json:"isDir"`
}

// filesState 는 편집 창·비교 창의 대기 목록과 돌고 있는 비교다.
type filesState struct {
	mtxData    sync.Mutex
	slEditor   []fileSide
	slCompare  []compareRequest
	mapCompare map[string]*sftpfs.CompareCtl
	// slCanceled 는 아직 시작하지 않은 작업 id 에 온 취소다 (취소가 시작 요청보다 먼저 닿는 경우 — 최근 것만 기억한다).
	slCanceled []string
	iDirty     atomic.Int32
}

// g_ciEditorDirtyMax 는 편집 창이 알리는 "저장하지 않은 파일 수"의 상한이다 (그 밖의 값은 이 범위로 맞춘다).
const g_ciEditorDirtyMax = 1000

// g_ciCanceledKeep 은 먼저 온 취소를 기억하는 개수다.
const g_ciCanceledKeep = 32

// EditorDirtyCount 는 편집 창에서 저장하지 않은 파일 수다 (창을 닫을 때 묻는 데 쓴다).
func (pService *Service) EditorDirtyCount() int {
	if pService.pFiles == nil {
		return 0
	}
	return int(pService.pFiles.iDirty.Load())
}

// EditorWindowClosed 는 편집 창이 닫혔을 때다: 저장하지 않은 수를 지운다.
func (pService *Service) EditorWindowClosed() {
	if pService.pFiles != nil {
		pService.pFiles.iDirty.Store(0)
	}
}

// CompareWindowClosed 는 비교 창이 닫혔을 때다: 돌고 있는 비교를 모두 멈춘다.
func (pService *Service) CompareWindowClosed() {
	if pService.pFiles == nil {
		return
	}
	pService.pFiles.mtxData.Lock()
	defer pService.pFiles.mtxData.Unlock()
	for _, pCtl := range pService.pFiles.mapCompare {
		pCtl.Cancel()
	}
}

// fileSideOf 는 세션 id·경로로 창에 보일 한쪽 정보를 만든다. 그 세션이 파일 패널을 쓸 수 없으면 오류.
func (pService *Service) fileSideOf(ref fileRef) (fileSide, *sftpfs.Service, error) {
	svc, errSvc := pService.sftpFor(ref.M_szSessionId)
	if errSvc != nil {
		return fileSide{}, nil, errSvc
	}
	side := fileSide{M_szSessionId: ref.M_szSessionId, M_szPath: ref.M_szPath, M_szName: svc.Fs.Backend().Base(ref.M_szPath), M_bLocal: svc.Fs.Backend().IsLocal()}
	if pSession, errGet := pService.pSessions.Get(ref.M_szSessionId); errGet == nil {
		info := pSession.Snapshot()
		side.M_szTitle, side.M_szEnv = info.M_szTitle, info.M_szEnv
	}
	return side, svc, nil
}

// encodingCandidates 는 UTF-8 이 아닌 파일의 인코딩을 판정할 때 차례로 시도할 후보다:
// 그 세션 서버의 인코딩 설정 → 화면 언어에서 흔한 것.
func (pService *Service) encodingCandidates(szSessionId string) []string {
	var slOut []string
	if pSession, errGet := pService.pSessions.Get(szSessionId); errGet == nil {
		if pszHost := pSession.Snapshot().M_pszHostId; pszHost != nil {
			if record, bFound := pService.findHost(*pszHost); bFound && record.M_szEncoding != "" {
				slOut = append(slOut, record.M_szEncoding)
			}
		}
	}
	switch i18n.Lang() {
	case "ko":
		slOut = append(slOut, "cp949")
	case "ja":
		slOut = append(slOut, "shift_jis", "euc-jp")
	case "zh":
		slOut = append(slOut, "gbk")
	case "tw":
		slOut = append(slOut, "big5")
	}
	return slOut
}

// textLimitMb 는 글 파일 한도를 MB 로 적은 것이다 (안내 문구용).
func textLimitMb() string {
	return strconv.Itoa(sftpfs.G_ciTextMax / (1024 * 1024))
}

// textError 는 글 파일 오류를 사용자 문구로 바꾼다.
func textError(errIn error) error {
	switch {
	case errors.Is(errIn, sftpfs.ErrTextTooLarge):
		return i18n.Errorf("be.text.tooLarge", nil, "limit", textLimitMb())
	case errors.Is(errIn, sftpfs.ErrTextBinary):
		return i18n.NewError("be.text.binary")
	case errors.Is(errIn, sftpfs.ErrTextIsDir):
		return i18n.NewError("be.text.isDir")
	case errors.Is(errIn, sftpfs.ErrCompareCanceled):
		return i18n.NewError("be.cmp.canceled")
	case errors.Is(errIn, sftpfs.ErrTextNotRegular):
		return i18n.NewError("be.text.notRegular")
	case errors.Is(errIn, sftpfs.ErrTextBadArg):
		return i18n.NewError("be.text.badArg")
	case errors.Is(errIn, sftpfs.ErrTextBadPath):
		return i18n.NewError("be.text.badPath")
	case errors.Is(errIn, sftpfs.ErrCompareNotDir):
		return i18n.NewError("be.cmp.notDir")
	case errors.Is(errIn, sftpfs.ErrCompareBadMode):
		return i18n.Errorf("be.arg.badFormat", nil, "n", 3)
	}
	var pLeft *sftpfs.PartLeftError
	if errors.As(errIn, &pLeft) {
		return i18n.Errorf("be.text.partLeft", nil, "path", pLeft.M_szPart, "error", pLeft.Unwrap().Error())
	}
	return errIn
}

// filesLocked 는 앱이 잠겨 있으면 오류를 돌려준다. 편집 창·비교 창은 잠기면 화면을 가리지만, 가려진 창의 화면 코드나
// 그 채널을 부를 수 있는 다른 창이 파일 내용을 읽고 쓰지 못하게 채널에서도 막는다 (red team 2026-12-09, D235).
func (pService *Service) filesLocked() error {
	if pService.vaultLocked() {
		return vault.ErrLocked
	}
	return nil
}

// editSaveArgs 는 edit.save·edit.saveLocal 의 저장 내용이다.
type editSaveArgs struct {
	M_szText     string `json:"text"`
	M_szEncoding string `json:"encoding"`
	M_szEol      string `json:"eol"`
	// M_bCheck 면 M_i64Mtime·M_i64Size 가 지금 파일과 같을 때만 쓴다(연 뒤에 바뀌었는지).
	// M_szSum(연 때의 내용 SHA-256)이 있으면 시각 대신 내용으로 본다 — 같은 초·같은 크기의 변경도 잡는다.
	M_bCheck   bool   `json:"check"`
	M_i64Mtime int64  `json:"mtime"`
	M_i64Size  int64  `json:"size"`
	M_szSum    string `json:"sum"`
	// M_bNewOnly 면 그 이름이 이미 있을 때 쓰지 않는다(다른 이름으로 저장).
	M_bNewOnly bool `json:"newOnly"`
	// M_szName 은 이 PC 에 저장할 때 대화상자에 채울 이름이다.
	M_szName string `json:"name"`
}

// editSaveResult 는 저장 결과다. 쓰지 못한 까닭이 사용자가 고를 일이면 오류가 아니라 M_szConflict 로 알린다.
type editSaveResult struct {
	M_bOk bool `json:"ok"`
	// M_szConflict: changed(연 뒤에 파일이 바뀜) · exists(그 이름이 이미 있음) · encoding(그 인코딩으로 쓸 수 없는 글자) · canceled(대화상자 취소)
	M_szConflict string `json:"conflict,omitempty"`
	M_iLine      int    `json:"line,omitempty"` // encoding: 그 글자가 있는 줄
	M_szChar     string `json:"char,omitempty"` // encoding: 그 글자
	M_i64Mtime   int64  `json:"mtime,omitempty"`
	M_i64Size    int64  `json:"size,omitempty"`
	M_szSum      string `json:"sum,omitempty"`  // 저장한 내용의 SHA-256 (다음 저장 때 돌려보낸다)
	M_szPath     string `json:"path,omitempty"` // 저장한 경로 (`~` 를 푼 실제 경로 · 이 PC 에 저장한 경로)
}

// saveConflict 는 저장 오류 가운데 사용자가 고를 일을 결과로 바꾼다. 그 밖의 오류는 bHandled=false.
func saveConflict(errSave error) (editSaveResult, bool) {
	var pUnsupported *textenc.UnsupportedError
	switch {
	case errors.Is(errSave, sftpfs.ErrTextChanged):
		return editSaveResult{M_szConflict: "changed"}, true
	case errors.Is(errSave, sftpfs.ErrTextExists):
		return editSaveResult{M_szConflict: "exists"}, true
	case errors.As(errSave, &pUnsupported):
		return editSaveResult{M_szConflict: "encoding", M_iLine: pUnsupported.M_iLine, M_szChar: pUnsupported.M_szChar}, true
	}
	return editSaveResult{}, false
}

func (pService *Service) registerFiles() {
	pService.pFiles = &filesState{mapCompare: map[string]*sftpfs.CompareCtl{}}
	pRouter, pFiles := pService.pRouter, pService.pFiles

	argRef := func(slArgs []json.RawMessage, iIndex int) (fileRef, error) {
		var ref fileRef
		if errArg := argInto(slArgs, iIndex, &ref); errArg != nil {
			return ref, errArg
		}
		if ref.M_szSessionId == "" || ref.M_szPath == "" {
			return ref, i18n.Errorf("be.arg.badFormat", nil, "n", iIndex+1)
		}
		return ref, nil
	}

	// ── 편집 창 ──
	pRouter.Handle("editor.open", func(slArgs []json.RawMessage) (any, error) {
		if errLocked := pService.filesLocked(); errLocked != nil {
			return nil, errLocked
		}
		ref, errRef := argRef(slArgs, 0)
		if errRef != nil {
			return nil, errRef
		}
		side, svc, errSide := pService.fileSideOf(ref)
		if errSide != nil {
			return nil, errSide
		}
		// 열 수 없는 파일은 창을 띄우기 전에 알린다.
		probe, errProbe := svc.Fs.ProbeText(ref.M_szPath)
		switch {
		case errProbe != nil:
			return nil, textError(errProbe)
		case probe.M_bIsDir:
			return nil, textError(sftpfs.ErrTextIsDir)
		case probe.M_bTooLarge:
			return nil, textError(sftpfs.ErrTextTooLarge)
		case probe.M_bBinary:
			return nil, textError(sftpfs.ErrTextBinary)
		}
		host := fileWindowsHost()
		if host == nil {
			return nil, i18n.NewError("be.files.noWindow")
		}
		pFiles.mtxData.Lock()
		pFiles.slEditor = append(pFiles.slEditor, side)
		pFiles.mtxData.Unlock()
		host.OpenEditorWindow()
		pRouter.Emit("editor.request")
		return nil, nil
	})
	pRouter.Handle("editor.take", func(slArgs []json.RawMessage) (any, error) {
		pFiles.mtxData.Lock()
		defer pFiles.mtxData.Unlock()
		slOut := pFiles.slEditor
		pFiles.slEditor = nil
		if slOut == nil {
			slOut = []fileSide{}
		}
		return slOut, nil
	})
	pRouter.Handle("editor.dirty", func(slArgs []json.RawMessage) (any, error) {
		var iCount int
		if errArg := argInto(slArgs, 0, &iCount); errArg != nil {
			return nil, errArg
		}
		pFiles.iDirty.Store(int32(min(max(iCount, 0), g_ciEditorDirtyMax)))
		return nil, nil
	})
	pRouter.Handle("edit.encodings", func(slArgs []json.RawMessage) (any, error) {
		return map[string]any{"encodings": textenc.G_cslFileEncodings, "limit": sftpfs.G_ciTextMax}, nil
	})
	pRouter.Handle("edit.open", func(slArgs []json.RawMessage) (any, error) {
		if errLocked := pService.filesLocked(); errLocked != nil {
			return nil, errLocked
		}
		ref, errRef := argRef(slArgs, 0)
		if errRef != nil {
			return nil, errRef
		}
		szEncoding := ""
		if len(slArgs) > 1 {
			szEncoding, _ = argString(slArgs, 1)
		}
		side, svc, errSide := pService.fileSideOf(ref)
		if errSide != nil {
			return nil, errSide
		}
		file, errRead := svc.Fs.ReadText(ref.M_szPath, szEncoding, pService.encodingCandidates(ref.M_szSessionId))
		if errRead != nil {
			return nil, textError(errRead)
		}
		return map[string]any{"side": side, "file": file}, nil
	})
	pRouter.Handle("edit.save", func(slArgs []json.RawMessage) (any, error) {
		if errLocked := pService.filesLocked(); errLocked != nil {
			return nil, errLocked
		}
		ref, errRef := argRef(slArgs, 0)
		if errRef != nil {
			return nil, errRef
		}
		var args editSaveArgs
		if errArg := argInto(slArgs, 1, &args); errArg != nil {
			return nil, errArg
		}
		svc, errSvc := pService.sftpFor(ref.M_szSessionId)
		if errSvc != nil {
			return nil, errSvc
		}
		// 다른 이름으로 저장은 사용자가 경로를 적는다: `~` 는 홈으로 풀고, 전체 경로가 아니면 거절한다
		// (서버가 상대 경로를 어디 기준으로 풀지 알 수 없다).
		szPath, errPath := svc.Fs.SavePath(ref.M_szPath)
		if errPath != nil {
			return nil, textError(errPath)
		}
		var pExpect *sftpfs.TextStamp
		if args.M_bCheck {
			pExpect = &sftpfs.TextStamp{M_i64Mtime: args.M_i64Mtime, M_i64Size: args.M_i64Size, M_szSum: args.M_szSum}
		}
		stamp, errWrite := svc.Fs.WriteText(szPath, args.M_szText, args.M_szEncoding, args.M_szEol, pExpect, args.M_bNewOnly)
		if errWrite != nil {
			if res, bHandled := saveConflict(errWrite); bHandled {
				return res, nil
			}
			return nil, textError(errWrite)
		}
		return editSaveResult{M_bOk: true, M_i64Mtime: stamp.M_i64Mtime, M_i64Size: stamp.M_i64Size, M_szSum: stamp.M_szSum, M_szPath: szPath}, nil
	})
	pRouter.Handle("edit.saveLocal", func(slArgs []json.RawMessage) (any, error) {
		if errLocked := pService.filesLocked(); errLocked != nil {
			return nil, errLocked
		}
		var args editSaveArgs
		if errArg := argInto(slArgs, 0, &args); errArg != nil {
			return nil, errArg
		}
		// 쓸 수 없는 글자는 저장할 곳을 묻기 전에 알린다.
		bData, errEncode := sftpfs.EncodeText(args.M_szText, args.M_szEncoding, args.M_szEol)
		if errEncode != nil {
			if res, bHandled := saveConflict(errEncode); bHandled {
				return res, nil
			}
			return nil, textError(errEncode)
		}
		host := fileWindowsHost()
		if host == nil {
			return nil, i18n.NewError("be.files.noWindow")
		}
		szPath, bOk := host.SaveEditorFileAs(i18n.T("be.edit.saveLocalTitle"), filepath.Base(args.M_szName))
		if !bOk {
			return editSaveResult{M_szConflict: "canceled"}, nil
		}
		if errWrite := os.WriteFile(szPath, bData, 0o644); errWrite != nil {
			return nil, errWrite
		}
		return editSaveResult{M_bOk: true, M_szPath: szPath}, nil
	})

	// ── 비교 창 ──
	pRouter.Handle("compare.probe", func(slArgs []json.RawMessage) (any, error) {
		if errLocked := pService.filesLocked(); errLocked != nil {
			return nil, errLocked
		}
		refA, errA := argRef(slArgs, 0)
		if errA != nil {
			return nil, errA
		}
		refB, errB := argRef(slArgs, 1)
		if errB != nil {
			return nil, errB
		}
		_, svcA, errSideA := pService.fileSideOf(refA)
		if errSideA != nil {
			return nil, errSideA
		}
		_, svcB, errSideB := pService.fileSideOf(refB)
		if errSideB != nil {
			return nil, errSideB
		}
		probeA, errProbeA := svcA.Fs.ProbeText(refA.M_szPath)
		if errProbeA != nil {
			return nil, textError(errProbeA)
		}
		probeB, errProbeB := svcB.Fs.ProbeText(refB.M_szPath)
		if errProbeB != nil {
			return nil, textError(errProbeB)
		}
		return map[string]any{"a": probeA, "b": probeB, "limit": sftpfs.G_ciTextMax}, nil
	})
	pRouter.Handle("compare.open", func(slArgs []json.RawMessage) (any, error) {
		if errLocked := pService.filesLocked(); errLocked != nil {
			return nil, errLocked
		}
		var args struct {
			M_A      fileRef `json:"a"`
			M_B      fileRef `json:"b"`
			M_szMode string  `json:"mode"`
			M_bIsDir bool    `json:"isDir"`
		}
		if errArg := argInto(slArgs, 0, &args); errArg != nil {
			return nil, errArg
		}
		if args.M_szMode != sftpfs.G_cszCompareText && args.M_szMode != sftpfs.G_cszCompareBinary {
			return nil, i18n.Errorf("be.arg.badFormat", nil, "n", 1)
		}
		sideA, _, errA := pService.fileSideOf(args.M_A)
		if errA != nil {
			return nil, errA
		}
		sideB, _, errB := pService.fileSideOf(args.M_B)
		if errB != nil {
			return nil, errB
		}
		host := fileWindowsHost()
		if host == nil {
			return nil, i18n.NewError("be.files.noWindow")
		}
		pFiles.mtxData.Lock()
		pFiles.slCompare = append(pFiles.slCompare, compareRequest{M_A: sideA, M_B: sideB, M_szMode: args.M_szMode, M_bIsDir: args.M_bIsDir})
		pFiles.mtxData.Unlock()
		host.OpenCompareWindow()
		pRouter.Emit("compare.request")
		return nil, nil
	})
	pRouter.Handle("compare.take", func(slArgs []json.RawMessage) (any, error) {
		pFiles.mtxData.Lock()
		defer pFiles.mtxData.Unlock()
		slOut := pFiles.slCompare
		pFiles.slCompare = nil
		if slOut == nil {
			slOut = []compareRequest{}
		}
		return slOut, nil
	})
	pRouter.Handle("compare.text", func(slArgs []json.RawMessage) (any, error) {
		if errLocked := pService.filesLocked(); errLocked != nil {
			return nil, errLocked
		}
		refA, errA := argRef(slArgs, 0)
		if errA != nil {
			return nil, errA
		}
		refB, errB := argRef(slArgs, 1)
		if errB != nil {
			return nil, errB
		}
		slEnc := []string{"", ""}
		for iIdx := range slEnc {
			if len(slArgs) > 2+iIdx {
				slEnc[iIdx], _ = argString(slArgs, 2+iIdx)
			}
		}
		slFiles := make([]*sftpfs.TextFile, 2)
		for iIdx, ref := range []fileRef{refA, refB} {
			svc, errSvc := pService.sftpFor(ref.M_szSessionId)
			if errSvc != nil {
				return nil, errSvc
			}
			file, errRead := svc.Fs.ReadText(ref.M_szPath, slEnc[iIdx], pService.encodingCandidates(ref.M_szSessionId))
			// 한도를 넘거나 글 파일이 아니면 오류가 아니라 "binary 로 비교하라"는 답으로 알린다 (compare.md §3).
			szRefused := ""
			switch {
			case errors.Is(errRead, sftpfs.ErrTextTooLarge):
				szRefused = "tooLarge"
			case errors.Is(errRead, sftpfs.ErrTextBinary):
				szRefused = "binary"
			case errRead != nil:
				return nil, textError(errRead)
			}
			if szRefused != "" {
				return map[string]any{"refused": szRefused, "side": []string{"a", "b"}[iIdx], "limit": sftpfs.G_ciTextMax}, nil
			}
			slFiles[iIdx] = file
		}
		return map[string]any{"a": slFiles[0], "b": slFiles[1], "limit": sftpfs.G_ciTextMax}, nil
	})
	// runCompare 는 비교 한 번을 작업 id 로 등록하고(취소·진행 알림) 돌린다.
	runCompare := func(szJob string, fnRun func(pCtl *sftpfs.CompareCtl) (any, error)) (any, error) {
		pCtl := &sftpfs.CompareCtl{}
		var mtxLast sync.Mutex
		tLast := time.Time{}
		pCtl.Progress = func(szPhase string, i64Done int64, i64Total int64) {
			mtxLast.Lock()
			bSend := time.Since(tLast) >= g_durCompareProgress || (i64Total > 0 && i64Done >= i64Total)
			if bSend {
				tLast = time.Now()
			}
			mtxLast.Unlock()
			if bSend {
				pRouter.Emit("compare.progress", map[string]any{"id": szJob, "phase": szPhase, "done": i64Done, "total": i64Total})
			}
		}
		if szJob != "" {
			pFiles.mtxData.Lock()
			pFiles.mapCompare[szJob] = pCtl
			for iIdx, szCanceled := range pFiles.slCanceled {
				if szCanceled == szJob {
					pCtl.Cancel() // 취소가 시작보다 먼저 왔다
					pFiles.slCanceled = append(pFiles.slCanceled[:iIdx], pFiles.slCanceled[iIdx+1:]...)
					break
				}
			}
			pFiles.mtxData.Unlock()
			defer func() {
				pFiles.mtxData.Lock()
				delete(pFiles.mapCompare, szJob)
				pFiles.mtxData.Unlock()
			}()
		}
		anyOut, errRun := fnRun(pCtl)
		if errRun != nil {
			return nil, textError(errRun)
		}
		return anyOut, nil
	}
	argSides := func(slArgs []json.RawMessage) (sftpfs.CompareSide, sftpfs.CompareSide, error) {
		var slSides [2]sftpfs.CompareSide
		for iIdx := range slSides {
			ref, errRef := argRef(slArgs, iIdx)
			if errRef != nil {
				return slSides[0], slSides[1], errRef
			}
			svc, errSvc := pService.sftpFor(ref.M_szSessionId)
			if errSvc != nil {
				return slSides[0], slSides[1], errSvc
			}
			slSides[iIdx] = sftpfs.CompareSide{Svc: svc, Path: ref.M_szPath}
		}
		return slSides[0], slSides[1], nil
	}
	pRouter.Handle("compare.binary", func(slArgs []json.RawMessage) (any, error) {
		if errLocked := pService.filesLocked(); errLocked != nil {
			return nil, errLocked
		}
		sideA, sideB, errSides := argSides(slArgs)
		if errSides != nil {
			return nil, errSides
		}
		bForce, szJob := false, ""
		if len(slArgs) > 2 {
			bForce, _ = argBool(slArgs, 2)
		}
		if len(slArgs) > 3 {
			szJob, _ = argString(slArgs, 3)
		}
		return runCompare(szJob, func(pCtl *sftpfs.CompareCtl) (any, error) {
			return sftpfs.CompareBinary(sideA, sideB, bForce, pCtl)
		})
	})
	pRouter.Handle("compare.tree", func(slArgs []json.RawMessage) (any, error) {
		if errLocked := pService.filesLocked(); errLocked != nil {
			return nil, errLocked
		}
		sideA, sideB, errSides := argSides(slArgs)
		if errSides != nil {
			return nil, errSides
		}
		szMode, errMode := argString(slArgs, 2)
		if errMode != nil {
			return nil, errMode
		}
		szJob := ""
		if len(slArgs) > 3 {
			szJob, _ = argString(slArgs, 3)
		}
		return runCompare(szJob, func(pCtl *sftpfs.CompareCtl) (any, error) {
			return sftpfs.CompareTree(sideA, sideB, szMode, pCtl)
		})
	})
	pRouter.Handle("compare.cancel", func(slArgs []json.RawMessage) (any, error) {
		szJob, errJob := argString(slArgs, 0)
		if errJob != nil {
			return nil, errJob
		}
		pFiles.mtxData.Lock()
		pCtl, bRunning := pFiles.mapCompare[szJob]
		if !bRunning && szJob != "" {
			// 아직 시작하지 않은 작업이다 — 시작할 때 곧바로 멈추게 기억해 둔다.
			pFiles.slCanceled = append(pFiles.slCanceled, szJob)
			if len(pFiles.slCanceled) > g_ciCanceledKeep {
				pFiles.slCanceled = pFiles.slCanceled[len(pFiles.slCanceled)-g_ciCanceledKeep:]
			}
		}
		pFiles.mtxData.Unlock()
		pCtl.Cancel()
		return nil, nil
	})
}

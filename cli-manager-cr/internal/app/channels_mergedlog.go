package app

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strconv"
	"sync"
	"time"

	"dariterm/internal/i18n"
	"dariterm/internal/mergedlog"
)

// 통합 로그 (spec/behavior/merged-log.md, D188·D190): 세션 창 최대 4개의 출력을 별도 창(통합 로그 창)에 합쳐 보인다.
// 세션이 서버에서 읽은 출력을 읽는 즉시(출력 탭) 백엔드가 줄로 나눠 20ms 마다 통합 로그 창에만 보낸다 — 본창을 거치지 않는다.
// 창은 main 패키지가 만든다(MergedLogHost).

// MergedLogHost 는 통합 로그 창을 다루는 main 패키지 쪽 구현이다 (Wails v3 창).
type MergedLogHost interface {
	OpenMergedLogWindow()      // 없으면 만들고, 있으면 보이고 앞으로
	CloseMergedLogWindow()     // 있으면 닫는다(묻지 않는다)
	MergedLogWindowOpen() bool // 떠 있는지
	MergedLogDockSide() string // 본창에 붙은 쪽(left·right·top·bottom), 떠 있으면 "" (D189)
	// SendMergedLogLines 는 묶음 하나를 통합 로그 창에만 보낸다(이벤트 mlog.lines). 창이 없으면 버린다.
	SendMergedLogLines(batch mergedlog.Batch)
	// FocusMainWindow 는 본창을 보이고 앞으로 가져온다(줄을 두 번 눌러 세션 창으로 갈 때).
	FocusMainWindow()
	MainWindowMinimised() bool // 본창이 최소화돼 있는지(신호 감시를 쉬게 — 모니터 호스트가 없을 때 씀, KI-021 ①)
	SaveFileAs(szTitle string, szDefaultName string, szFilterName string, szPattern string) (string, bool)
}

var (
	g_mtxMergedLogHost sync.Mutex
	g_pMergedLogHost   MergedLogHost
)

// SetMergedLogHost 는 main.go 가 시작 때 통합 로그 창 구현을 등록한다.
func SetMergedLogHost(host MergedLogHost) {
	g_mtxMergedLogHost.Lock()
	defer g_mtxMergedLogHost.Unlock()
	g_pMergedLogHost = host
}

func mergedLogHost() MergedLogHost {
	g_mtxMergedLogHost.Lock()
	defer g_mtxMergedLogHost.Unlock()
	return g_pMergedLogHost
}

// g_durMergedLogSaveIdle 는 [저장] 이 이어 쓰기 없이 이만큼 지나면 버리는 시간이다 — 화면이 저장 도중 다시 읽혀
// saveEnd 가 오지 않을 때 파일 핸들·버퍼가 앱 종료까지 남지 않게(KI-019). 화면은 쉬지 않고 이어 보내므로 넉넉하다. 시험에서 줄인다.
var g_durMergedLogSaveIdle = 60 * time.Second

// mergedLogState 는 통합 로그 관리자와 저장 중인 파일들이다.
type mergedLogState struct {
	pMgr     *mergedlog.Manager
	mtxSave  sync.Mutex
	mSaves   map[string]*mergedLogSave
	iSaveSeq int
	bClosed  bool // 앱을 끝냈다 — 새 저장을 받지 않는다(KI-019)
}

// mergedLogSave 는 [저장] 한 번에 여는 파일이다(화면이 나눠 보낸 글을 이어 쓴다).
type mergedLogSave struct {
	szPath  string
	pFile   *os.File
	pWriter *bufio.Writer
	pIdle   *time.Timer // 이어 쓰기가 오지 않으면 버린다(g_durMergedLogSaveIdle)
}

// abortLocked 는 다 쓰지 못한 저장을 버린다: 파일을 닫고 지운다(잘린 파일을 완전한 것으로 오인하지 않게, KI-019). mtxSave 를 잡고 부른다.
func (pState *mergedLogState) abortLocked(szToken string) {
	pSave := pState.mSaves[szToken]
	if pSave == nil {
		return
	}
	delete(pState.mSaves, szToken)
	pSave.pIdle.Stop()
	_ = pSave.pFile.Close()
	_ = os.Remove(pSave.szPath)
}

// abortAllSaves 는 다 쓰지 못한 저장을 모두 버린다(통합 로그 창이 닫힘·새 저장 시작).
func (pState *mergedLogState) abortAllSaves() {
	pState.mtxSave.Lock()
	defer pState.mtxSave.Unlock()
	for szToken := range pState.mSaves {
		pState.abortLocked(szToken)
	}
}

// MergedLogWindowClosed 는 통합 로그 창이 닫힐 때 main 패키지가 부른다: 모든 칸을 빼고 파일로 계속 쓰기를 멈추고,
// 저장 도중이던 파일은 지운다(창이 없어 saveEnd 가 오지 않는다, KI-019).
func (pService *Service) MergedLogWindowClosed() {
	if pService.pMergedLog == nil {
		return
	}
	pService.pMergedLog.pMgr.RemoveAll()
	pService.pMergedLog.abortAllSaves()
}

// MergedLog 는 통합 로그 관리자다.
func (pService *Service) MergedLog() *mergedlog.Manager {
	if pService.pMergedLog == nil {
		return nil
	}
	return pService.pMergedLog.pMgr
}

// mergedLogSource 는 세션 id → 통합 로그가 보는 세션 모습이다.
func (pService *Service) mergedLogSource(szSessionId string) (mergedlog.SessionView, bool) {
	pSession, errGet := pService.pSessions.Get(szSessionId)
	if errGet != nil {
		return mergedlog.SessionView{}, false
	}
	info := pSession.Snapshot()
	return mergedlog.SessionView{M_szTitle: info.M_szTitle, M_szTarget: info.M_szTarget, M_szColor: info.M_szColor, M_szEnv: info.M_szEnv,
		M_bConnected: info.M_szState == "connected"}, true
}

// g_mMergedLogMarkKeys 는 표시 줄 종류 → 문구 키다(spec/ui/merged-log.md §3). 키는 글자 그대로 둔다(문구 키 시험이 찾는다).
var g_mMergedLogMarkKeys = map[string]string{
	mergedlog.G_cszKindStart:  "be.mlog.mark.start",
	mergedlog.G_cszKindEnd:    "be.mlog.mark.end",
	mergedlog.G_cszKindClosed: "be.mlog.mark.closed",
	mergedlog.G_cszKindDown:   "be.mlog.mark.down",
	mergedlog.G_cszKindUp:     "be.mlog.mark.up",
	mergedlog.G_cszKindAlt:    "be.mlog.mark.alt",
	mergedlog.G_cszKindSkip:   "be.mlog.mark.skip",
}

// mergedLogMark 는 표시 줄의 글이다(화면 언어). 모르는 종류면 종류 이름 그대로.
func mergedLogMark(szKind string, szName string, iCount int) string {
	szKey, bOk := g_mMergedLogMarkKeys[szKind]
	if !bOk {
		return szKind
	}
	return i18n.T(szKey, "name", szName, "count", strconv.Itoa(iCount))
}

func (pService *Service) registerMergedLog() {
	pState := &mergedLogState{mSaves: map[string]*mergedLogSave{}}
	pState.pMgr = mergedlog.NewManager(pService.mergedLogSource,
		func(szEvent string, anyData ...any) { pService.pRouter.Emit(szEvent, anyData...) }, mergedLogMark)
	pState.pMgr.SetSender(func(batch mergedlog.Batch) {
		if host := mergedLogHost(); host != nil {
			host.SendMergedLogLines(batch)
		}
	})
	pService.pMergedLog = pState
	// 세션이 서버에서 읽은 출력을 화면용 묶음보다 먼저 받는다(D190) — 칸에 없는 세션은 Feed 가 바로 돌아간다.
	// 사용자 입력은 TermInput, 연결 상태는 session.state 를 보낼 때 알린다(app.go).
	// 탭은 하나뿐이라 AI 연결의 출력 버퍼와 한 함수로 묶어 건다(installOutputTap, channels_mcp.go, D219).
	pService.installOutputTap()
	pRouter := pService.pRouter

	// mlog.list: 통합 로그 창이 열릴 때 칸 목록·파일로 계속 쓰기·붙은 쪽을 받는다.
	pRouter.Handle("mlog.list", func(slArgs []json.RawMessage) (any, error) {
		state := pState.pMgr.List()
		szDock := ""
		if host := mergedLogHost(); host != nil {
			szDock = host.MergedLogDockSide()
		}
		return map[string]any{"slots": state.M_slSlots, "max": state.M_iMax, "recording": state.M_szRecording, "recError": state.M_szRecError, "dock": szDock}, nil
	})

	// mlog.add: 세션을 넣고 통합 로그 창을 띄운다. 결과 {ok?, already?, full?}. 연결되지 않은 세션은 오류.
	pRouter.Handle("mlog.add", func(slArgs []json.RawMessage) (any, error) {
		szId, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		pSession, errGet := pService.pSessions.Get(szId)
		if errGet != nil {
			return nil, errGet
		}
		if info := pSession.Snapshot(); info.M_szState != "connected" {
			return nil, i18n.NewError("be.mlog.notConnected")
		}
		host := mergedLogHost()
		if host != nil {
			host.OpenMergedLogWindow() // 창을 먼저 — 넣는 순간의 start 표시 줄이 창으로 가게
		}
		_, errAdd := pState.pMgr.Add(szId)
		switch {
		case errors.Is(errAdd, mergedlog.ErrFull):
			return map[string]any{"full": true}, nil
		case errors.Is(errAdd, mergedlog.ErrAlready):
			return map[string]any{"already": true}, nil
		case errAdd != nil:
			return nil, errAdd
		}
		return map[string]any{"ok": true}, nil
	})

	// mlog.remove: 칸 하나를 뺀다(통합 로그 창의 ✕, 세션 창 아이콘을 다시 누름).
	pRouter.Handle("mlog.remove", func(slArgs []json.RawMessage) (any, error) {
		szId, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		pState.pMgr.Remove(szId, mergedlog.G_cszKindEnd)
		return nil, nil
	})

	// mlog.ack: 통합 로그 창이 묶음 seq 까지 처리했다는 알림(많은 출력에서 줄을 버릴지 정함).
	pRouter.Handle("mlog.ack", func(slArgs []json.RawMessage) (any, error) {
		var dSeq float64
		if errArg := argInto(slArgs, 0, &dSeq); errArg != nil {
			return nil, errArg
		}
		pState.pMgr.Ack(int64(dSeq))
		return nil, nil
	})

	// mlog.window: "open" | "close" | "status". close 는 모든 칸을 빼고 창을 닫는다(묻지 않는다).
	pRouter.Handle("mlog.window", func(slArgs []json.RawMessage) (any, error) {
		szOp, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		host := mergedLogHost()
		if host == nil {
			return map[string]any{"open": false, "count": pState.pMgr.Count()}, nil
		}
		switch szOp {
		case "open":
			host.OpenMergedLogWindow()
		case "close":
			pState.pMgr.RemoveAll()
			host.CloseMergedLogWindow()
		}
		return map[string]any{"open": host.MergedLogWindowOpen(), "count": pState.pMgr.Count()}, nil
	})

	// mlog.focus: 줄을 두 번 누름 — 본창을 앞으로 하고 본창 화면에 그 세션을 고르게 알린다(세션이 없으면 아무것도 않음).
	pRouter.Handle("mlog.focus", func(slArgs []json.RawMessage) (any, error) {
		szId, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		if _, errGet := pService.pSessions.Get(szId); errGet != nil {
			return false, nil
		}
		if host := mergedLogHost(); host != nil {
			host.FocusMainWindow()
		}
		pRouter.Emit("mlog.focus", map[string]any{"sessionId": szId})
		return true, nil
	})

	// mlog.record: "start" (저장 대화상자 → 그 파일에 이어 쓰기) | "stop". 결과는 쓰는 경로(취소·멈춤이면 "").
	pRouter.Handle("mlog.record", func(slArgs []json.RawMessage) (any, error) {
		szOp, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		if szOp != "start" {
			pState.pMgr.StopRecording()
			return "", nil
		}
		host := mergedLogHost()
		if host == nil {
			return nil, errors.New("no window")
		}
		szPath, bOk := host.SaveFileAs(i18n.T("be.mlog.recordTitle"), mergedLogFileName(time.Now()), i18n.T("be.mlog.fileFilter"), "*.log;*.txt")
		if !bOk {
			return "", nil
		}
		if errStart := pState.pMgr.StartRecording(szPath); errStart != nil {
			return nil, errStart
		}
		return szPath, nil
	})

	// mlog.saveBegin: [저장] — 저장 대화상자를 열고 파일을 만든다. 결과는 이어 쓰기 표(token), 취소면 null.
	pRouter.Handle("mlog.saveBegin", func(slArgs []json.RawMessage) (any, error) {
		host := mergedLogHost()
		if host == nil {
			return nil, errors.New("no window")
		}
		szPath, bOk := host.SaveFileAs(i18n.T("be.mlog.saveTitle"), mergedLogFileName(time.Now()), i18n.T("be.mlog.fileFilter"), "*.log;*.txt")
		if !bOk {
			return nil, nil
		}
		pState.mtxSave.Lock()
		defer pState.mtxSave.Unlock()
		if pState.bClosed {
			return nil, errors.New("mlog: closed")
		}
		// 앞 저장이 끝나지 않았으면(화면이 저장 도중 다시 읽힘) 버린다 — 저장은 창 하나에서 한 번에 하나다.
		for szOld := range pState.mSaves {
			pState.abortLocked(szOld)
		}
		pFile, errCreate := os.Create(szPath)
		if errCreate != nil {
			return nil, errCreate
		}
		pState.iSaveSeq++
		szToken := "save-" + strconv.Itoa(pState.iSaveSeq)
		pSave := &mergedLogSave{szPath: szPath, pFile: pFile, pWriter: bufio.NewWriterSize(pFile, 256*1024)}
		pSave.pIdle = time.AfterFunc(g_durMergedLogSaveIdle, func() {
			pState.mtxSave.Lock()
			defer pState.mtxSave.Unlock()
			if pState.mSaves[szToken] == pSave {
				pState.abortLocked(szToken)
			}
		})
		pState.mSaves[szToken] = pSave
		return szToken, nil
	})

	// mlog.saveChunk: (token, 글) — 화면이 5000줄씩 만든 글을 이어 쓴다. 쓰기에 실패하면 파일을 닫고 지운 뒤 오류(KI-019).
	pRouter.Handle("mlog.saveChunk", func(slArgs []json.RawMessage) (any, error) {
		szToken, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		szText, errText := argString(slArgs, 1)
		if errText != nil {
			return nil, errText
		}
		pState.mtxSave.Lock()
		defer pState.mtxSave.Unlock()
		pSave := pState.mSaves[szToken]
		if pSave == nil {
			return nil, errors.New("mlog: unknown save")
		}
		if _, errWrite := io.WriteString(pSave.pWriter, szText); errWrite != nil {
			pState.abortLocked(szToken)
			return nil, errWrite
		}
		pSave.pIdle.Reset(g_durMergedLogSaveIdle)
		return nil, nil
	})

	// mlog.saveEnd: (token, 취소?) — 남은 것을 쓰고 닫는다. 결과는 저장한 경로. 취소면 지운다.
	// 이미 버린 저장(쓰기 실패·유휴 시한·창 닫힘)의 취소는 할 일이 없으므로 오류가 아니다. 쓰다 실패하면 파일을 지운다.
	pRouter.Handle("mlog.saveEnd", func(slArgs []json.RawMessage) (any, error) {
		szToken, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		bCancel, _ := argBool(slArgs, 1)
		pState.mtxSave.Lock()
		pSave := pState.mSaves[szToken]
		delete(pState.mSaves, szToken)
		pState.mtxSave.Unlock()
		if pSave == nil {
			if bCancel {
				return nil, nil
			}
			return nil, errors.New("mlog: unknown save")
		}
		pSave.pIdle.Stop()
		errFlush := pSave.pWriter.Flush()
		errClose := pSave.pFile.Close()
		if bCancel || errFlush != nil || errClose != nil {
			_ = os.Remove(pSave.szPath)
		}
		switch {
		case bCancel:
			return nil, nil
		case errFlush != nil:
			return nil, errFlush
		case errClose != nil:
			return nil, errClose
		}
		return pSave.szPath, nil
	})
}

// mergedLogFileName 은 저장 대화상자의 기본 이름이다: merged-log-YYYYMMDD-HHMMSS.log
func mergedLogFileName(tNow time.Time) string {
	return "merged-log-" + tNow.Format("20060102-150405") + ".log"
}

// stopMergedLog 는 앱을 끝낼 때 칸을 비우고 파일로 계속 쓰기를 멈추고, 저장 도중이던 파일은 지운다(다 쓰지 못한 파일, KI-019).
// 이 뒤로는 새 저장·칸 넣기·파일로 계속 쓰기를 받지 않는다. 지우지 못한 파일은 오류로 돌려준다(종료는 그대로 이어 간다).
func (pService *Service) stopMergedLog() error {
	if pService.pMergedLog == nil {
		return nil
	}
	pState := pService.pMergedLog
	pState.pMgr.Close() // 파일로 계속 쓰기는 남은 줄을 다 쓰고 닫을 때까지 기다린다
	pState.pMgr.RemoveAll()
	pState.mtxSave.Lock()
	defer pState.mtxSave.Unlock()
	pState.bClosed = true
	var slErrs []error
	for szToken, pSave := range pState.mSaves {
		delete(pState.mSaves, szToken)
		pSave.pIdle.Stop()
		if errClose := pSave.pFile.Close(); errClose != nil {
			slErrs = append(slErrs, errClose)
		}
		if errRemove := os.Remove(pSave.szPath); errRemove != nil && !errors.Is(errRemove, os.ErrNotExist) {
			slErrs = append(slErrs, errRemove)
		}
	}
	return errors.Join(slErrs...)
}

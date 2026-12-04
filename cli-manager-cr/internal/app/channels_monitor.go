package app

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"time"

	"dariterm/internal/i18n"
	"dariterm/internal/monitor"
)

// 서버 모니터링 (spec/behavior/monitor.md, D183): SSH 세션의 CPU·메모리를 별개 채널로 주기적으로 읽어
// 별도 창(모니터 창)에 최대 6대까지 꺾은선으로 보인다. 창은 main 패키지가 만든다(MonitorHost).

// g_cszSettingMonitorInterval 은 읽는 주기(초, 1~60, 기본 5) 설정 키다.
const g_cszSettingMonitorInterval = "monitorIntervalSec"

// g_durHeartbeatLimit 는 본창 화면의 "살아 있음" 신호가 이만큼 끊기면 본창 화면이 죽은 것으로 보고 모니터 창을 닫는 시간이다.
// 본창이 최소화돼 있으면 보지 않는다(최소화된 WebView 는 타이머가 늦어진다). 시험에서 줄인다.
var g_durHeartbeatLimit = 30 * time.Second

// MonitorHost 는 모니터 창과 파일 저장 대화상자를 다루는 main 패키지 쪽 구현이다 (Wails v3 창).
type MonitorHost interface {
	OpenMonitorWindow()        // 없으면 만들고, 있으면 보이고 앞으로
	CloseMonitorWindow()       // 있으면 닫는다(묻지 않는다)
	MonitorWindowOpen() bool   // 모니터 창이 떠 있는지
	MainWindowMinimised() bool // 본창이 최소화돼 있는지(신호 감시를 쉬게)
	SaveFileAs(szTitle string, szDefaultName string, szFilterName string, szPattern string) (string, bool)
	DockSide() string // 모니터 창이 본창에 붙은 쪽(left·right·top·bottom), 떠 있으면 "" (D184)
}

var (
	g_mtxMonitorHost sync.Mutex
	g_pMonitorHost   MonitorHost
)

// SetMonitorHost 는 main.go 가 시작 때 모니터 창 구현을 등록한다.
func SetMonitorHost(host MonitorHost) {
	g_mtxMonitorHost.Lock()
	defer g_mtxMonitorHost.Unlock()
	g_pMonitorHost = host
}

func monitorHost() MonitorHost {
	g_mtxMonitorHost.Lock()
	defer g_mtxMonitorHost.Unlock()
	return g_pMonitorHost
}

// monitorState 는 모니터 관리자와 본창 신호 감시다.
type monitorState struct {
	pMgr      *monitor.Manager
	mtxBeat   sync.Mutex
	tLastBeat time.Time
	chStop    chan struct{}
	onceStop  sync.Once
}

// Monitor 는 모니터 관리자다 (main 패키지의 창 닫기 확인이 칸 수를 본다).
func (pService *Service) Monitor() *monitor.Manager {
	if pService.pMonitor == nil {
		return nil
	}
	return pService.pMonitor.pMgr
}

// monitorSource 는 세션 id → 모니터가 보는 세션 모습이다. SSH 이고 연결돼 있을 때만 Runner 가 있다.
func (pService *Service) monitorSource(szSessionId string) (monitor.SessionView, bool) {
	pSession, errGet := pService.pSessions.Get(szSessionId)
	if errGet != nil {
		return monitor.SessionView{}, false
	}
	// 끊김(closed)·재접속 중이면 Runner 없이 돌려준다 — 세션이 남아 있는 한 기다린다(세션을 닫으면 Get 이 실패한다).
	info := pSession.Snapshot()
	view := monitor.SessionView{M_szTitle: info.M_szTitle, M_szTarget: info.M_szTarget, M_szServerKey: monitorServerKey(info.M_pszHostId, info.M_szTarget),
		M_szColor: info.M_szColor, M_szEnv: info.M_szEnv}
	if info.M_szState == "connected" {
		if runner, bOk := pSession.Transport().(monitor.StreamRunner); bOk {
			view.Runner = runner
		}
	}
	return view, true
}

func (pService *Service) registerMonitor() {
	pState := &monitorState{chStop: make(chan struct{}), tLastBeat: time.Now()}
	pState.pMgr = monitor.NewManager(pService.settingInt(g_cszSettingMonitorInterval, monitor.G_ciIntervalDefault),
		pService.monitorSource, func(szEvent string, anyData ...any) { pService.pRouter.Emit(szEvent, anyData...) })
	pService.pMonitor = pState
	pRouter := pService.pRouter

	// monitor.list: 모니터 창이 열릴 때 지금 칸들과 1시간치 표본, 주기를 받는다.
	pRouter.Handle("monitor.list", func(slArgs []json.RawMessage) (any, error) {
		szDock := ""
		if host := monitorHost(); host != nil {
			szDock = host.DockSide()
		}
		return map[string]any{"interval": pState.pMgr.Interval(), "slots": pState.pMgr.List(true), "dock": szDock}, nil
	})

	// monitor.add: 세션을 빈 첫 칸에 넣고 모니터 창을 띄운다. 결과 {slot, already?, full?, title?}:
	//   - already: 그 서버를 이미 모니터링 중(같은 창이든 같은 서버의 다른 창이든) — 새 칸 없이 창만 앞으로, title 은 그 칸의 서버 이름
	//   - full: 6칸이 다 참 — 아무것도 하지 않는다
	// 화면은 already·full 이면 알림 창을 띄운다(오류가 아니라 결과로 돌려준다).
	pRouter.Handle("monitor.add", func(slArgs []json.RawMessage) (any, error) {
		szId, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		pSession, errGet := pService.pSessions.Get(szId)
		if errGet != nil {
			return nil, errGet
		}
		if info := pSession.Snapshot(); info.M_szProtocol != "ssh" {
			return nil, i18n.NewError("be.mon.notSsh")
		}
		iSlot, errAdd := pState.pMgr.Add(szId)
		if errors.Is(errAdd, monitor.ErrFull) {
			return map[string]any{"slot": -1, "full": true}, nil
		}
		if errors.Is(errAdd, monitor.ErrAlready) {
			szTitle := ""
			for _, slot := range pState.pMgr.List(false) {
				if slot.M_iSlot == iSlot {
					szTitle = slot.M_szTitle
				}
			}
			if host := monitorHost(); host != nil {
				host.OpenMonitorWindow()
			}
			return map[string]any{"slot": iSlot, "already": true, "title": szTitle}, nil
		}
		if errAdd != nil {
			return nil, errAdd
		}
		if host := monitorHost(); host != nil {
			host.OpenMonitorWindow()
		}
		return map[string]any{"slot": iSlot}, nil
	})

	// monitor.remove: 칸 하나를 멈춘다(모니터 창의 칸 ✕).
	pRouter.Handle("monitor.remove", func(slArgs []json.RawMessage) (any, error) {
		szId, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		pState.pMgr.Remove(szId)
		return nil, nil
	})

	// monitor.window: "open" | "close" | "status". close 는 모든 모니터링을 멈추고 창을 닫는다(묻는 것은 화면이 먼저 한다).
	pRouter.Handle("monitor.window", func(slArgs []json.RawMessage) (any, error) {
		szOp, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		host := monitorHost()
		if host == nil {
			return map[string]any{"open": false, "count": pState.pMgr.Count()}, nil
		}
		switch szOp {
		case "open":
			host.OpenMonitorWindow()
		case "close":
			pState.pMgr.RemoveAll()
			host.CloseMonitorWindow()
		}
		return map[string]any{"open": host.MonitorWindowOpen(), "count": pState.pMgr.Count()}, nil
	})

	// monitor.export: 칸 하나의 표본을 .xlsx 로 저장한다. 저장한 경로, 취소면 null.
	pRouter.Handle("monitor.export", func(slArgs []json.RawMessage) (any, error) {
		szId, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		slSamples, szTitle, bOk := pState.pMgr.Samples(szId)
		if !bOk {
			return nil, monitor.ErrNotFound
		}
		host := monitorHost()
		if host == nil {
			return nil, errors.New("no window")
		}
		szName := safeFileName(szTitle) + "-monitor-" + time.Now().Format("20060102-150405") + ".xlsx"
		szPath, bSave := host.SaveFileAs(i18n.T("be.mon.exportTitle"), szName, "Excel (*.xlsx)", "*.xlsx")
		if !bSave {
			return nil, nil
		}
		if !strings.HasSuffix(strings.ToLower(szPath), ".xlsx") {
			szPath += ".xlsx"
		}
		pFile, errCreate := os.Create(szPath)
		if errCreate != nil {
			return nil, errCreate
		}
		errWrite := monitor.WriteXlsx(pFile, szTitle,
			[3]string{i18n.T("be.mon.colTime"), i18n.T("be.mon.colCpu"), i18n.T("be.mon.colMem")}, slSamples, time.Local)
		errClose := pFile.Close()
		if errWrite != nil {
			return nil, errWrite
		}
		if errClose != nil {
			return nil, errClose
		}
		return szPath, nil
	})

	// app.heartbeat: 본창 화면이 2초마다 보내는 "살아 있음" 신호 (본창 화면만 죽으면 모니터 창을 닫는다).
	pRouter.Handle("app.heartbeat", func(slArgs []json.RawMessage) (any, error) {
		pState.mtxBeat.Lock()
		pState.tLastBeat = time.Now()
		pState.mtxBeat.Unlock()
		return nil, nil
	})
	// 감시 고루틴(watchHeartbeat)은 NewService 가 통합 로그까지 등록한 뒤 띄운다(KI-021 ②).
}

// watchHeartbeat 는 모니터 창이나 통합 로그 창이 떠 있는 동안 본창 신호를 본다.
// 끊기면 모니터링을 멈추고 모니터 창을 닫고, 통합 로그도 비우고 그 창을 닫는다 (D183·D188).
func (pService *Service) watchHeartbeat(pState *monitorState, durLimit time.Duration) {
	ticker := time.NewTicker(durLimit / 6)
	defer ticker.Stop()
	for {
		select {
		case <-pState.chStop:
			return
		case <-ticker.C:
		}
		host := monitorHost()
		logHost := mergedLogHost()
		bMonitorOpen := host != nil && host.MonitorWindowOpen()
		bLogOpen := logHost != nil && logHost.MergedLogWindowOpen()
		if !bMonitorOpen && !bLogOpen {
			continue
		}
		// 본창 최소화는 등록된 호스트 어느 쪽이든 알려 준다(통합 로그 창만 등록된 경우도 감시, KI-021 ①).
		bMinimised := false
		if host != nil {
			bMinimised = host.MainWindowMinimised()
		} else if logHost != nil {
			bMinimised = logHost.MainWindowMinimised()
		}
		if bMinimised {
			pState.mtxBeat.Lock()
			pState.tLastBeat = time.Now() // 되살린 뒤 바로 닫지 않게
			pState.mtxBeat.Unlock()
			continue
		}
		pState.mtxBeat.Lock()
		durSilent := time.Since(pState.tLastBeat)
		pState.mtxBeat.Unlock()
		if durSilent > durLimit {
			if bMonitorOpen {
				pState.pMgr.RemoveAll()
				host.CloseMonitorWindow()
			}
			if bLogOpen {
				if pService.pMergedLog != nil {
					pService.pMergedLog.pMgr.RemoveAll()
				}
				logHost.CloseMergedLogWindow()
			}
		}
	}
}

// stopMonitor 는 앱을 끝낼 때 모니터링과 감시를 멈춘다.
func (pService *Service) stopMonitor() {
	if pService.pMonitor == nil {
		return
	}
	pService.pMonitor.onceStop.Do(func() { close(pService.pMonitor.chStop) })
	pService.pMonitor.pMgr.RemoveAll()
}

// applyMonitorInterval 은 설정의 주기를 관리자에 맞춘다(store.patch 뒤).
func (pService *Service) applyMonitorInterval() {
	if pService.pMonitor != nil {
		pService.pMonitor.pMgr.SetInterval(pService.settingInt(g_cszSettingMonitorInterval, monitor.G_ciIntervalDefault))
	}
}

// monitorServerKey 는 "같은 서버"를 가리는 열쇠다: 저장된 서버면 서버 항목 id, 아니면 접속 대상(대소문자 무시).
func monitorServerKey(pszHostId *string, szTarget string) string {
	if pszHostId != nil && *pszHostId != "" {
		return "host:" + *pszHostId
	}
	return "target:" + strings.ToLower(strings.TrimSpace(szTarget))
}

// safeFileName 은 파일 이름에 못 쓰는 글자를 바꾼다.
func safeFileName(sz string) string {
	sz = strings.Map(func(r rune) rune {
		if r < 0x20 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, strings.TrimSpace(sz))
	if sz == "" {
		return "server"
	}
	return sz
}

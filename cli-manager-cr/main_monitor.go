package main

import (
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/application"

	"dariterm/internal/app"
	"dariterm/internal/i18n"
)

// 모니터 창 (spec/ui/monitor.md, D183): 보조 창(main_auxwin.go)의 하나. 화면은 `?view=monitor`.
//   - ✕: 모니터링이 있으면 "N개를 모두 멈추고 닫을까요?" 를 묻고, 닫으면 모두 멈춘다.
//   - 붙을 때 칸 하나 크기로 줄인다(칸 배치가 있음, D184).

// g_cszMonitorWindow 는 모니터 창의 이름이다.
const g_cszMonitorWindow = "monitor"

// 모니터 창 최소 크기(논리 단위). 붙였을 때 한 줄(세로·가로)로 세울 수 있게 작게 둔다.
const (
	g_ciMonitorMinW = 260
	g_ciMonitorMinH = 160
)

// monitorWindow 는 app.MonitorHost 구현이다.
type monitorWindow struct {
	*auxWindow
}

func newMonitorWindow(pHost *lifecycleWindow, fnSiblings func() []*auxWindow) *monitorWindow {
	pMon := &monitorWindow{}
	pMon.auxWindow = &auxWindow{pHost: pHost, fnSiblings: fnSiblings, cfg: auxWindowConfig{
		szName:        g_cszMonitorWindow,
		szTitleKey:    "be.mon.windowTitle",
		szURL:         "/?view=monitor",
		szStateFile:   "monitor-window.json",
		iWidth:        1200,
		iHeight:       440,
		iMinW:         g_ciMonitorMinW, // 좌우에 붙여 한 줄로 세울 수 있게 좁게(D184)
		iMinH:         g_ciMonitorMinH,
		iStateMinW:    400,
		iStateMinH:    200,
		bSlotShrink:   true,
		szDockEvent:   "monitor.dock",
		szWindowEvent: "monitor.window",
		fnConfirmClose: func(pWin *application.WebviewWindow) bool {
			pMgr := pHost.pService.Monitor()
			return pMgr == nil || pMgr.Count() == 0 || pMon.confirmStop(pWin, pMgr.Count())
		},
		fnOnClosed: func() {
			if pMgr := pHost.pService.Monitor(); pMgr != nil {
				pMgr.RemoveAll()
			}
		},
	}}
	return pMon
}

// confirmStop 은 "모니터링 N개를 모두 멈추고 창을 닫을까요?" 를 묻는다. 닫기면 true.
func (pMon *monitorWindow) confirmStop(pWin *application.WebviewWindow, iCount int) bool {
	szClose, szCancel := i18n.T("be.mon.closeOk"), i18n.T("common.cancel")
	dlg := pMon.pHost.pApp.Dialog.Question().
		SetTitle(i18n.T("be.mon.windowTitle")).
		SetMessage(i18n.T("be.mon.closeAsk", "count", strconv.Itoa(iCount))).
		AttachToWindow(pWin)
	// 묻는 동안 창이 확인 없이 닫히면(본창의 닫기 버튼·신호 감시) 기다림을 끝낸다 — 그 닫기가 처리한다.
	fnGone := func() bool {
		pMon.mtxData.Lock()
		bQuiet := pMon.bQuietEnd
		pMon.mtxData.Unlock()
		return bQuiet || pMon.current() != pWin
	}
	return askOkCancel(dlg, szClose, szCancel, fnGone) == szClose
}

// OpenMonitorWindow 는 모니터 창이 없으면 만들고, 있으면 보이고 앞으로 가져온다.
func (pMon *monitorWindow) OpenMonitorWindow() { pMon.open() }

// CloseMonitorWindow 는 모니터 창이 있으면 묻지 않고 닫는다(본창의 닫기 버튼·신호 감시).
func (pMon *monitorWindow) CloseMonitorWindow() { pMon.close() }

// MonitorWindowOpen 은 모니터 창이 떠 있는지다.
func (pMon *monitorWindow) MonitorWindowOpen() bool { return pMon.isOpen() }

// MainWindowMinimised 는 본창이 최소화돼 있는지다.
func (pMon *monitorWindow) MainWindowMinimised() bool { return pMon.mainMinimised() }

// SaveFileAs 는 저장 대화상자를 연다(모니터 창이 있으면 그 창 위에). 취소면 bOk=false.
func (pMon *monitorWindow) SaveFileAs(szTitle string, szDefaultName string, szFilterName string, szPattern string) (string, bool) {
	return pMon.saveFileAs(szTitle, szDefaultName, szFilterName, szPattern)
}

var _ app.MonitorHost = (*monitorWindow)(nil)

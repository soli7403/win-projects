package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"dariterm/internal/app"
	"dariterm/internal/i18n"
)

// 모니터 창 (spec/ui/monitor.md, D183): 본창과 별개의 Wails v3 창. 화면은 같은 프런트를 `?view=monitor` 로 연다.
//   - 본창에서 열고 닫는다(app.MonitorHost). 이미 있으면 앞으로 가져온다.
//   - ✕: 모니터링이 있으면 "N개를 모두 멈추고 닫을까요?" 를 묻고, 닫으면 모두 멈춘다.
//   - 본창을 닫으면 앱 전체가 끝나며(main.go) 이 창도 함께 끝난다. 앱이 죽으면 같은 프로세스라 함께 없어진다.

// g_cszMonitorWindow 는 모니터 창의 이름이다.
const g_cszMonitorWindow = "monitor"

// 모니터 창 최소 크기(논리 단위). 붙였을 때 한 줄(세로·가로)로 세울 수 있게 작게 둔다.
const (
	g_ciMonitorMinW = 260
	g_ciMonitorMinH = 160
)

// monitorWindowState 는 모니터 창의 마지막 위치·크기다 (데이터 폴더 monitor-window.json).
type monitorWindowState struct {
	M_iX int `json:"x"`
	M_iY int `json:"y"`
	M_iW int `json:"w"`
	M_iH int `json:"h"`
	// M_szDock 은 본창에 붙어 있던 쪽(left·right·top·bottom, 떠 있으면 빈 문자열, D184).
	M_szDock string `json:"dock,omitempty"`
}

// monitorWindow 는 app.MonitorHost 구현이다.
type monitorWindow struct {
	mtxData   sync.Mutex
	pHost     *lifecycleWindow
	pWin      *application.WebviewWindow
	bQuietEnd bool   // 프로그램이 닫는 중(묻지 않는다)
	szDock    string // 본창에 붙은 쪽(D184), 떠 있으면 ""
	lastDock  rect   // 마지막으로 붙여 둔 사각형(크기를 바꿨는지 알려고)
	bMoving   bool   // 이번 끌기에서 WM_MOVING 자석을 거쳤다(Windows)
	szPending string // 끄는 도중 자석이 붙인 쪽 — 놓으면 그쪽에 붙인다
	floatSize rect   // 붙기 전(떠 있을 때) 크기 — 떼면 되돌린다(W·H 만 씀)
}

func (pMon *monitorWindow) statePath() string {
	return filepath.Join(pMon.pHost.szDataDir, "monitor-window.json")
}

func (pMon *monitorWindow) loadState() (monitorWindowState, bool) {
	bData, errRead := os.ReadFile(pMon.statePath())
	if errRead != nil {
		return monitorWindowState{}, false
	}
	var ws monitorWindowState
	if json.Unmarshal(bData, &ws) != nil || ws.M_iW < 400 || ws.M_iH < 200 {
		return monitorWindowState{}, false
	}
	return ws, true
}

func (pMon *monitorWindow) saveState(pWin *application.WebviewWindow) {
	if pWin.IsMinimised() || pWin.IsMaximised() {
		return
	}
	iX, iY := pWin.Position()
	iW, iH := pWin.Size()
	if bData, errJson := json.MarshalIndent(monitorWindowState{M_iX: iX, M_iY: iY, M_iW: iW, M_iH: iH, M_szDock: pMon.DockSide()}, "", "  "); errJson == nil {
		_ = os.WriteFile(pMon.statePath(), bData, 0o600)
	}
}

func (pMon *monitorWindow) current() *application.WebviewWindow {
	pMon.mtxData.Lock()
	defer pMon.mtxData.Unlock()
	return pMon.pWin
}

// OpenMonitorWindow 는 모니터 창이 없으면 만들고, 있으면 보이고 앞으로 가져온다.
func (pMon *monitorWindow) OpenMonitorWindow() {
	if pWin := pMon.current(); pWin != nil {
		pWin.Restore()
		pWin.Show()
		pWin.Focus()
		return
	}
	opt := application.WebviewWindowOptions{
		Name:                       g_cszMonitorWindow,
		Title:                      i18n.T("be.mon.windowTitle"),
		Width:                      1200,
		Height:                     440,
		MinWidth:                   g_ciMonitorMinW, // 좌우에 붙여 한 줄로 세울 수 있게 좁게(D184)
		MinHeight:                  g_ciMonitorMinH,
		URL:                        "/?view=monitor",
		DefaultContextMenuDisabled: true,
	}
	szSavedDock := ""
	if ws, bOk := pMon.loadState(); bOk {
		opt.Width, opt.Height = ws.M_iW, ws.M_iH
		opt.InitialPosition = application.WindowXY
		opt.X, opt.Y = ws.M_iX, ws.M_iY
		if isDockSide(ws.M_szDock) {
			szSavedDock = ws.M_szDock
		}
	}
	pWin := pMon.pHost.pApp.Window.NewWithOptions(opt)
	pMon.mtxData.Lock()
	pMon.pWin = pWin
	pMon.bQuietEnd = false
	pMon.szDock = ""
	pMon.mtxData.Unlock()

	// 자석 붙이기(D184): 끌기·크기 조절을 놓았을 때 본창 가장자리 가까이면 붙인다. 다시 열 때는 붙어 있던 쪽에 붙인다.
	pWin.OnWindowEvent(events.Windows.WindowEndMove, func(*application.WindowEvent) { pMon.onDragEnd(pWin) })
	pWin.OnWindowEvent(events.Windows.WindowEndResize, func(*application.WindowEvent) { pMon.onDragEnd(pWin) })
	var onceDock sync.Once
	pWin.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		onceDock.Do(func() {
			if szSavedDock != "" {
				pMon.dockTo(pWin, szSavedDock, true)
			}
		})
	})

	pWin.RegisterHook(events.Common.WindowClosing, func(pEvent *application.WindowEvent) {
		pMon.mtxData.Lock()
		bQuiet := pMon.bQuietEnd
		pMon.mtxData.Unlock()
		pMgr := pMon.pHost.pService.Monitor()
		if !bQuiet && !pMon.pHost.closing() && pMgr != nil && pMgr.Count() > 0 && !pMon.confirmStop(pWin, pMgr.Count()) {
			pEvent.Cancel()
			return
		}
		pMon.saveState(pWin)
		if pMgr != nil {
			pMgr.RemoveAll()
		}
		pMon.mtxData.Lock()
		if pMon.pWin == pWin {
			pMon.pWin = nil
		}
		pMon.mtxData.Unlock()
		pMon.emitWindow(false)
	})
	pWin.Show()
	pWin.Focus()
	pMon.emitWindow(true)
}

// DockSide 는 모니터 창이 본창에 붙은 쪽이다(떠 있거나 창이 없으면 "") (app.MonitorHost).
func (pMon *monitorWindow) DockSide() string {
	pMon.mtxData.Lock()
	defer pMon.mtxData.Unlock()
	if pMon.pWin == nil {
		return ""
	}
	return pMon.szDock
}

// mainUsable 은 본창이 붙일 수 있는 상태인지다(최대화·최소화가 아니고 보이는 사각형을 읽을 수 있음).
func (pMon *monitorWindow) mainUsable() (rect, bool) {
	pMain := pMon.pHost.main()
	if pMain == nil || pMain.IsMinimised() || pMain.IsMaximised() {
		return rect{}, false
	}
	return visibleRect(pMain)
}

// onDragEnd 는 모니터 창을 끌거나 크기를 바꾼 뒤 놓았을 때다: 붙어 있다가 크기만 바꿨으면 그 쪽에 다시 맞추고,
// 아니면 본창 가장자리와의 거리로 붙일지 뗄지 정한다.
func (pMon *monitorWindow) onDragEnd(pWin *application.WebviewWindow) {
	mon, bOk := visibleRect(pWin)
	if !bOk {
		return
	}
	pMon.mtxData.Lock()
	szDock, last := pMon.szDock, pMon.lastDock
	bMoving, szPending := pMon.bMoving, pMon.szPending
	pMon.bMoving, pMon.szPending = false, ""
	pMon.mtxData.Unlock()
	if bMoving {
		// 끄는 도중 자석(WM_MOVING)이 정한 쪽대로: 붙었으면 그쪽에 맞추고, 아니면 뗀다.
		if szPending != "" {
			// 붙는 방향(세로 한 줄·가로 한 줄)이 바뀌면 칸 하나 크기로 줄인다(D184): 좌우면 폭을, 상하면 높이를.
			if bVertical(szPending) != bVertical(szDock) || szDock == "" {
				pMon.shrinkToSlot(pWin, szDock, szPending)
			}
			pMon.dockTo(pWin, szPending, true)
		} else {
			if szDock != "" {
				pMon.restoreFloatSize(pWin) // 붙어 있다가 떨어졌다 — 붙기 전 크기로
			}
			pMon.setDock("")
		}
		return
	}
	if szDock != "" && (mon.W != last.W || mon.H != last.H) && absInt(mon.X-last.X) <= G_ciDockSnap+last.W && absInt(mon.Y-last.Y) <= G_ciDockSnap+last.H {
		pMon.dockTo(pWin, szDock, true) // 붙은 채로 크기만 바꿨다
		return
	}
	main, bMain := pMon.mainUsable()
	szSide := ""
	if bMain {
		szSide = snapSide(mon, main, G_ciDockSnap)
	}
	if szSide == "" {
		pMon.setDock("")
		return
	}
	pMon.dockTo(pWin, szSide, true)
}

// dockTo 는 모니터 창을 본창의 szSide 쪽에 붙인다.
// bMakeRoom 이면(사용자가 놓았을 때·다시 열 때) 화면에 자리가 모자랄 때 본창을 줄여 자리를 만든다.
// 본창을 따라갈 때(followMain)는 본창을 건드리지 않고 모니터 창만 맞춘다.
// bVertical 은 그쪽에 붙으면 칸이 세로 한 줄로 서는지다(좌우). 떠 있으면 false.
func bVertical(szSide string) bool { return szSide == g_cszDockLeft || szSide == g_cszDockRight }

// shrinkToSlot 은 모니터 창을 칸 하나 크기로 줄인다 — 좌우에 붙을 때는 폭을, 상하에 붙을 때는 높이를 (사용자 "좌우로 붙을 때
// 모니터링 창의 폭이 하나의 cpu & mem 모니터링 크기로 줄어들어야 한다", D184). 칸 하나의 크기는 지금 배치에서 구한다(slotSize).
func (pMon *monitorWindow) shrinkToSlot(pWin *application.WebviewWindow, szFrom string, szTo string) {
	mon, bOk := visibleRect(pWin)
	if !bOk {
		return
	}
	if szFrom == "" {
		pMon.mtxData.Lock()
		pMon.floatSize = mon // 떼면 이 크기로 되돌린다
		pMon.mtxData.Unlock()
	}
	iSlotW, iSlotH := slotSize(szFrom, mon)
	if bVertical(szTo) {
		mon.W = iSlotW
	} else {
		mon.H = iSlotH
	}
	setVisibleRect(pWin, mon)
}

// restoreFloatSize 는 떼었을 때 붙기 전 크기로 되돌린다(왼쪽 위 자리는 그대로). 모르면 그대로 둔다.
func (pMon *monitorWindow) restoreFloatSize(pWin *application.WebviewWindow) {
	pMon.mtxData.Lock()
	size := pMon.floatSize
	pMon.mtxData.Unlock()
	mon, bOk := visibleRect(pWin)
	if !bOk || size.W <= 0 || size.H <= 0 {
		return
	}
	mon.W, mon.H = size.W, size.H
	setVisibleRect(pWin, mon)
}

func (pMon *monitorWindow) dockTo(pWin *application.WebviewWindow, szSide string, bMakeRoom bool) {
	main, bMain := pMon.mainUsable()
	mon, bMon := visibleRect(pWin)
	if !bMain || !bMon {
		return
	}
	pMain := pMon.pHost.main()
	work, bWork := workArea(pMain)
	if !bWork {
		work = rect{X: -1 << 20, Y: -1 << 20, W: 1 << 21, H: 1 << 21} // 모르면 자리 제한 없음
	}
	iMinW, iMinH := physicalMinSize(pWin, g_ciMonitorMinW, g_ciMonitorMinH)
	iMainMinW, iMainMinH := physicalMinSize(pMain, 900, 560)
	target, newMain, bMainChanged, bOk := fitDock(szSide, mon, main, work, iMinW, iMinH, iMainMinW, iMainMinH, bMakeRoom)
	if !bOk {
		pMon.setDock("")
		return
	}
	if bMainChanged {
		setVisibleRect(pMain, newMain) // 본창의 이동·크기 이벤트로 followMain 이 다시 맞춘다(같은 결과)
	}
	setVisibleRect(pWin, target)
	if after, bAfter := visibleRect(pWin); bAfter {
		target = after
	}
	pMon.mtxData.Lock()
	pMon.lastDock = target
	pMon.mtxData.Unlock()
	pMon.setDock(szSide)
}

// followMain 은 본창을 옮기거나 크기를 바꿨을 때, 붙어 있으면 따라가게 한다.
func (pMon *monitorWindow) followMain() {
	pWin := pMon.current()
	if pWin == nil || pMon.DockSide() == "" {
		return
	}
	if _, bMain := pMon.mainUsable(); !bMain {
		return // 최대화·최소화 동안은 두고, 되돌리면 다시 맞춘다
	}
	pMon.dockTo(pWin, pMon.DockSide(), false)
}

// setDock 은 붙은 쪽을 바꾸고, 바뀌었으면 모니터 창 화면에 알린다(칸 배치를 바꾸게).
func (pMon *monitorWindow) setDock(szSide string) {
	pMon.mtxData.Lock()
	bChanged := pMon.szDock != szSide
	pMon.szDock = szSide
	pMon.mtxData.Unlock()
	if bChanged {
		if pService := pMon.pHost.pService; pService != nil {
			pService.Router().Emit("monitor.dock", map[string]any{"side": szSide})
		}
	}
}

// emitWindow 는 모니터 창이 열리고 닫힌 것을 본창 화면에 알린다(위쪽 아이콘의 켜진 모양).
func (pMon *monitorWindow) emitWindow(bOpen bool) {
	if pService := pMon.pHost.pService; pService != nil {
		pService.Router().Emit("monitor.window", map[string]any{"open": bOpen})
	}
}

// confirmStop 은 "모니터링 N개를 모두 멈추고 창을 닫을까요?" 를 묻는다. 닫기면 true.
func (pMon *monitorWindow) confirmStop(pWin *application.WebviewWindow, iCount int) bool {
	szClose, szCancel := i18n.T("be.mon.closeOk"), i18n.T("common.cancel")
	szChoice := ""
	dlg := pMon.pHost.pApp.Dialog.Question().
		SetTitle(i18n.T("be.mon.windowTitle")).
		SetMessage(i18n.T("be.mon.closeAsk", "count", strconv.Itoa(iCount))).
		AttachToWindow(pWin)
	dlg.AddButton(szClose).OnClick(func() { szChoice = szClose })
	dlg.AddButton(szCancel).OnClick(func() { szChoice = szCancel }).SetAsDefault().SetAsCancel()
	dlg.Show()
	return szChoice == szClose
}

// CloseMonitorWindow 는 모니터 창이 있으면 묻지 않고 닫는다(본창의 닫기 버튼·신호 감시).
func (pMon *monitorWindow) CloseMonitorWindow() {
	pWin := pMon.current()
	if pWin == nil {
		return
	}
	pMon.mtxData.Lock()
	pMon.bQuietEnd = true
	pMon.mtxData.Unlock()
	pWin.Close()
}

// MonitorWindowOpen 은 모니터 창이 떠 있는지다.
func (pMon *monitorWindow) MonitorWindowOpen() bool {
	return pMon.current() != nil
}

// MainWindowMinimised 는 본창이 최소화돼 있는지다.
func (pMon *monitorWindow) MainWindowMinimised() bool {
	if pMain := pMon.pHost.main(); pMain != nil {
		return pMain.IsMinimised()
	}
	return false
}

// SaveFileAs 는 저장 대화상자를 연다(모니터 창이 있으면 그 창 위에). 취소면 bOk=false.
func (pMon *monitorWindow) SaveFileAs(szTitle string, szDefaultName string, szFilterName string, szPattern string) (string, bool) {
	opt := &application.SaveFileDialogOptions{
		Title:     szTitle,
		Directory: documentsDir(),
		Filename:  szDefaultName,
		Filters:   []application.FileFilter{{DisplayName: szFilterName, Pattern: szPattern}},
	}
	if pWin := pMon.current(); pWin != nil {
		opt.Window = pWin
	} else if pMain := pMon.pHost.main(); pMain != nil {
		opt.Window = pMain
	}
	szPath, errDialog := pMon.pHost.pApp.Dialog.SaveFileWithOptions(opt).PromptForSingleSelection()
	if errDialog != nil || szPath == "" {
		return "", false
	}
	return szPath, true
}

var _ app.MonitorHost = (*monitorWindow)(nil)

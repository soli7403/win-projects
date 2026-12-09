package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"dariterm/internal/i18n"
)

// 보조 창 (모니터 창 D183, 통합 로그 창 D188): 본창과 별개의 Wails v3 창. 화면은 같은 프런트를 `?view=…` 로 연다.
//   - 본창에서 열고 닫는다. 이미 있으면 앞으로 가져온다. 창 종류마다 하나만.
//   - 자석 붙이기(D184): 본창 가장자리에 붙고, 본창을 따라간다. 두 보조 창은 같은 쪽에 붙지 않는다(D189).
//   - 본창을 닫으면 앱 전체가 끝나며(main.go) 보조 창도 함께 끝난다.

// auxWindowConfig 는 보조 창 종류마다 다른 것이다.
type auxWindowConfig struct {
	szName        string // Wails 창 이름
	szTitleKey    string // 창 제목 문구 키
	szURL         string // 화면 주소(?view=…)
	szStateFile   string // 데이터 폴더의 위치·크기 파일
	iWidth        int    // 처음 크기
	iHeight       int
	iMinW         int // 최소 크기(논리 단위)
	iMinH         int
	iStateMinW    int // 이보다 작게 저장된 크기는 버린다
	iStateMinH    int
	bNoDock       bool   // 본창에 붙지 않는 창(편집 창·비교 창) — 자석 붙이기를 하지 않는다
	bSlotShrink   bool   // 붙을 때 칸 하나 크기로 줄이고, 떼면 되돌린다(모니터 창 — 칸 배치가 있음)
	szDockEvent   string // 붙은 쪽이 바뀔 때 화면에 보내는 이벤트
	szWindowEvent string // 창이 열리고 닫힐 때 본창 화면에 보내는 이벤트
	// fnConfirmClose 는 사용자가 ✕ 로 닫을 때 물어 볼지 정한다. false 면 닫지 않는다. nil 이면 묻지 않는다.
	fnConfirmClose func(pWin *application.WebviewWindow) bool
	// fnOnClosed 는 창이 닫힐 때 한다(모니터링·통합 로그 칸 비우기 등).
	fnOnClosed func()
}

// auxWindowState 는 보조 창의 마지막 위치·크기다(데이터 폴더의 json).
type auxWindowState struct {
	M_iX int `json:"x"`
	M_iY int `json:"y"`
	M_iW int `json:"w"`
	M_iH int `json:"h"`
	// M_szDock 은 본창에 붙어 있던 쪽(left·right·top·bottom, 떠 있으면 빈 문자열, D184).
	M_szDock string `json:"dock,omitempty"`
	// M_iFloatW·M_iFloatH 는 붙기 전(떠 있을 때) 크기다 — 앱을 다시 띄운 뒤 떼어도 그 크기로 되돌린다(bSlotShrink, KI-021 ⑤).
	M_iFloatW int `json:"floatW,omitempty"`
	M_iFloatH int `json:"floatH,omitempty"`
}

// auxWindow 는 보조 창 하나다.
type auxWindow struct {
	cfg        auxWindowConfig
	pHost      *lifecycleWindow
	fnSiblings func() []*auxWindow // 다른 보조 창들(같은 쪽에 붙지 않게, D189)

	// mtxOpen 은 open 을 한 번에 하나씩 돌게 한다 — 확인(창이 없음)과 만들기·대입 사이에 다른 open 이 끼면 창이 둘 생긴다(KI-018).
	// mtxData 보다 먼저 잡는다(그 반대 순서로 잡는 곳은 없다).
	mtxOpen sync.Mutex
	// mtxDock 은 붙이기 판단·실행(onDragEnd·settleDrop·followMain·다시 열 때 붙이기)을 한 번에 하나씩 돌게 한다 —
	// Wails 는 창 이벤트마다 새 고루틴을 띄워, 본창 따라가기와 놓기가 엇갈리면 창 자리와 붙은 쪽(szDock)이 어긋난다.
	// mtxData 보다 먼저 잡는다. 잡은 채 주 스레드를 부르지만(InvokeSync) 주 스레드는 이 락을 잡지 않는다.
	mtxDock   sync.Mutex
	mtxData   sync.Mutex
	pWin      *application.WebviewWindow
	bQuietEnd bool   // 프로그램이 닫는 중(묻지 않는다)
	szDock    string // 본창에 붙은 쪽(D184), 떠 있으면 ""
	lastDock  rect   // 마지막으로 붙여 둔 사각형(크기를 바꿨는지 알려고)
	bMoving   bool   // 이번 끌기에서 WM_MOVING 자석을 거쳤다(Windows)
	szPending string // 끄는 도중 자석이 붙인 쪽 — 놓으면 그쪽에 붙인다
	floatSize rect   // 붙기 전(떠 있을 때) 크기 — 떼면 되돌린다(W·H 만 씀, bSlotShrink 일 때)
}

func (pAux *auxWindow) statePath() string {
	return filepath.Join(pAux.pHost.szDataDir, pAux.cfg.szStateFile)
}

func (pAux *auxWindow) loadState() (auxWindowState, bool) {
	byData, errRead := os.ReadFile(pAux.statePath())
	if errRead != nil {
		return auxWindowState{}, false
	}
	var ws auxWindowState
	if json.Unmarshal(byData, &ws) != nil || ws.M_iW < pAux.cfg.iStateMinW || ws.M_iH < pAux.cfg.iStateMinH {
		return auxWindowState{}, false
	}
	return ws, true
}

func (pAux *auxWindow) saveState(pWin *application.WebviewWindow) {
	if pWin.IsMinimised() || pWin.IsMaximised() {
		return
	}
	iX, iY := pWin.Position()
	iW, iH := pWin.Size()
	ws := auxWindowState{M_iX: iX, M_iY: iY, M_iW: iW, M_iH: iH, M_szDock: pAux.DockSide()}
	pAux.mtxData.Lock()
	if ws.M_szDock != "" && pAux.floatSize.W > 0 && pAux.floatSize.H > 0 {
		ws.M_iFloatW, ws.M_iFloatH = pAux.floatSize.W, pAux.floatSize.H
	}
	pAux.mtxData.Unlock()
	if byData, errJson := json.MarshalIndent(ws, "", "  "); errJson == nil {
		_ = os.WriteFile(pAux.statePath(), byData, 0o600)
	}
}

func (pAux *auxWindow) current() *application.WebviewWindow {
	pAux.mtxData.Lock()
	defer pAux.mtxData.Unlock()
	return pAux.pWin
}

// open 은 창이 없으면 만들고, 있으면 보이고 앞으로 가져온다.
func (pAux *auxWindow) open() {
	pAux.mtxOpen.Lock()
	defer pAux.mtxOpen.Unlock()
	if pWin := pAux.current(); pWin != nil {
		pWin.Restore()
		pWin.Show()
		pWin.Focus()
		return
	}
	opt := application.WebviewWindowOptions{
		Name:                       pAux.cfg.szName,
		Title:                      i18n.T(pAux.cfg.szTitleKey),
		Width:                      pAux.cfg.iWidth,
		Height:                     pAux.cfg.iHeight,
		MinWidth:                   pAux.cfg.iMinW,
		MinHeight:                  pAux.cfg.iMinH,
		URL:                        pAux.cfg.szURL,
		DefaultContextMenuDisabled: true,
	}
	szSavedDock := ""
	floatSize := rect{}
	if ws, bOk := pAux.loadState(); bOk {
		opt.Width, opt.Height = ws.M_iW, ws.M_iH
		opt.InitialPosition = application.WindowXY
		opt.X, opt.Y = ws.M_iX, ws.M_iY
		if isDockSide(ws.M_szDock) && !pAux.cfg.bNoDock {
			szSavedDock = ws.M_szDock
			if ws.M_iFloatW >= pAux.cfg.iStateMinW && ws.M_iFloatH >= pAux.cfg.iStateMinH {
				floatSize = rect{W: ws.M_iFloatW, H: ws.M_iFloatH}
			}
		}
	}
	pWin := pAux.pHost.pApp.Window.NewWithOptions(opt)
	pAux.mtxData.Lock()
	pAux.pWin = pWin
	pAux.bQuietEnd = false
	pAux.szDock = ""
	pAux.lastDock = rect{}
	pAux.bMoving, pAux.szPending = false, "" // 앞 창의 끌기 도중 상태를 새 창에 넘기지 않는다
	pAux.floatSize = floatSize
	pAux.mtxData.Unlock()

	// 자석 붙이기(D184): 끌기·크기 조절을 놓았을 때 본창 가장자리 가까이면 붙인다. 다시 열 때는 붙어 있던 쪽에 붙인다
	// (그쪽에 다른 보조 창이 붙어 있으면 떠 있는 채로, D189). 놓은 때를 아는 방법은 OS 마다 다르다(watchDragEnd).
	if !pAux.cfg.bNoDock {
		watchDragEnd(pAux, pWin)
	}
	var onceDock sync.Once
	pWin.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		onceDock.Do(func() {
			if szSavedDock != "" && !pAux.blockedSides()[szSavedDock] {
				pAux.mtxDock.Lock()
				defer pAux.mtxDock.Unlock()
				if pAux.current() != pWin {
					return
				}
				pAux.dockTo(pWin, szSavedDock, true)
			}
		})
	})

	pWin.RegisterHook(events.Common.WindowClosing, func(pEvent *application.WindowEvent) {
		pAux.mtxData.Lock()
		bQuiet := pAux.bQuietEnd
		pAux.mtxData.Unlock()
		if !bQuiet && !pAux.pHost.closing() && pAux.cfg.fnConfirmClose != nil && !pAux.cfg.fnConfirmClose(pWin) {
			pEvent.Cancel()
			return
		}
		pAux.mtxData.Lock()
		bCurrent := pAux.pWin == pWin
		pAux.mtxData.Unlock()
		if !bCurrent {
			return // 지금 창이 아니다 — 지금 창의 칸·기록을 지우지 않는다(KI-018)
		}
		pAux.saveState(pWin)
		if pAux.cfg.fnOnClosed != nil {
			pAux.cfg.fnOnClosed()
		}
		pAux.mtxData.Lock()
		if pAux.pWin == pWin {
			pAux.pWin = nil
		}
		pAux.mtxData.Unlock()
		pAux.emitWindow(false)
	})
	pWin.Show()
	pWin.Focus()
	pAux.emitWindow(true)
}

// close 는 창이 있으면 묻지 않고 닫는다(본창의 버튼·신호 감시).
func (pAux *auxWindow) close() {
	pWin := pAux.current()
	if pWin == nil {
		return
	}
	pAux.mtxData.Lock()
	pAux.bQuietEnd = true
	pAux.mtxData.Unlock()
	pWin.Close()
}

// isOpen 은 창이 떠 있는지다.
func (pAux *auxWindow) isOpen() bool {
	return pAux.current() != nil
}

// DockSide 는 창이 본창에 붙은 쪽이다(떠 있거나 창이 없으면 "").
func (pAux *auxWindow) DockSide() string {
	pAux.mtxData.Lock()
	defer pAux.mtxData.Unlock()
	if pAux.pWin == nil {
		return ""
	}
	return pAux.szDock
}

// blockedSides 는 다른 보조 창이 이미 붙어 있는 쪽이다 — 그쪽에는 붙지 않는다(D189).
func (pAux *auxWindow) blockedSides() map[string]bool {
	mBlocked := map[string]bool{}
	if pAux.fnSiblings == nil {
		return mBlocked
	}
	for _, pOther := range pAux.fnSiblings() {
		if pOther == nil || pOther == pAux {
			continue
		}
		if szSide := pOther.DockSide(); szSide != "" {
			mBlocked[szSide] = true
		}
	}
	return mBlocked
}

// mainUsable 은 본창이 붙일 수 있는 상태인지다(최대화·최소화가 아니고 보이는 사각형을 읽을 수 있음).
func (pAux *auxWindow) mainUsable() (rect, bool) {
	pMain := pAux.pHost.main()
	if pMain == nil || pMain.IsMinimised() || pMain.IsMaximised() {
		return rect{}, false
	}
	return visibleRect(pMain)
}

// onDragEnd 는 창을 끌거나 크기를 바꾼 뒤 놓았을 때다: 붙어 있다가 크기만 바꿨으면 그 쪽에 다시 맞추고,
// 아니면 본창 가장자리와의 거리로 붙일지 뗄지 정한다.
func (pAux *auxWindow) onDragEnd(pWin *application.WebviewWindow) {
	pAux.mtxDock.Lock()
	defer pAux.mtxDock.Unlock()
	if pAux.current() != pWin {
		return // 닫힌 앞 창의 늦은 이벤트 — 새 창의 상태를 건드리지 않는다
	}
	// 끄는 도중 상태는 창을 읽지 못해도 비운다 — 다음 끌기로 넘기지 않는다.
	pAux.mtxData.Lock()
	szDock, last := pAux.szDock, pAux.lastDock
	bMoving, szPending := pAux.bMoving, pAux.szPending
	pAux.bMoving, pAux.szPending = false, ""
	pAux.mtxData.Unlock()
	mon, bOk := visibleRect(pWin)
	if !bOk {
		return
	}
	if bMoving {
		// 끄는 도중 자석(WM_MOVING)이 정한 쪽대로
		pAux.applyDrop(pWin, szDock, szPending)
		return
	}
	if szDock != "" && resizedInPlace(mon, last) {
		pAux.dockTo(pWin, szDock, true) // 붙은 채로 크기만 바꿨다
		return
	}
	main, bMain := pAux.mainUsable()
	szSide := ""
	if bMain {
		szSide = snapSide(mon, main, G_ciDockSnap, pAux.blockedSides())
	}
	if szSide == "" {
		pAux.setDock("")
		return
	}
	pAux.dockTo(pWin, szSide, true)
}

// applyDrop 은 놓을 때 정해진 쪽(szPending, ""=뗌)대로 한다: 붙었으면 그쪽에 맞추고, 아니면 뗀다. szDock 은 놓기 전 붙어 있던 쪽.
// mtxDock 을 잡고 부른다.
func (pAux *auxWindow) applyDrop(pWin *application.WebviewWindow, szDock string, szPending string) {
	if szPending == "" {
		if szDock != "" && pAux.cfg.bSlotShrink {
			pAux.restoreFloatSize(pWin) // 붙어 있다가 떨어졌다 — 붙기 전 크기로
		}
		pAux.setDock("")
		return
	}
	// 붙는 방향(세로 한 줄·가로 한 줄)이 바뀌면 칸 하나 크기로 줄인다(D184, 모니터 창만): 좌우면 폭을, 상하면 높이를.
	if pAux.cfg.bSlotShrink && (bVertical(szPending) != bVertical(szDock) || szDock == "") {
		pAux.shrinkToSlot(pWin, szDock, szPending)
	}
	pAux.dockTo(pWin, szPending, true)
}

// resizedInPlace 는 붙어 있던 자리(last)에서 크기만 바꿨는지다(자리를 크게 벗어나지 않음).
func resizedInPlace(mon rect, last rect) bool {
	return (mon.W != last.W || mon.H != last.H) && absInt(mon.X-last.X) <= G_ciDockSnap+last.W && absInt(mon.Y-last.Y) <= G_ciDockSnap+last.H
}

// bVertical 은 그쪽에 붙으면 칸이 세로 한 줄로 서는지다(좌우). 떠 있으면 false.
func bVertical(szSide string) bool { return szSide == g_cszDockLeft || szSide == g_cszDockRight }

// shrinkToSlot 은 모니터 창을 칸 하나 크기로 줄인다 — 좌우에 붙을 때는 폭을, 상하에 붙을 때는 높이를 (사용자 "좌우로 붙을 때
// 모니터링 창의 폭이 하나의 cpu & mem 모니터링 크기로 줄어들어야 한다", D184). 칸 하나의 크기는 지금 배치에서 구한다(slotSize).
func (pAux *auxWindow) shrinkToSlot(pWin *application.WebviewWindow, szFrom string, szTo string) {
	mon, bOk := visibleRect(pWin)
	if !bOk {
		return
	}
	if szFrom == "" {
		pAux.mtxData.Lock()
		pAux.floatSize = mon // 떼면 이 크기로 되돌린다
		pAux.mtxData.Unlock()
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
func (pAux *auxWindow) restoreFloatSize(pWin *application.WebviewWindow) {
	pAux.mtxData.Lock()
	size := pAux.floatSize
	pAux.mtxData.Unlock()
	mon, bOk := visibleRect(pWin)
	if !bOk || size.W <= 0 || size.H <= 0 {
		return
	}
	mon.W, mon.H = size.W, size.H
	setVisibleRect(pWin, mon)
}

// dockTo 는 창을 본창의 szSide 쪽에 붙인다.
// bMakeRoom 이면(사용자가 놓았을 때·다시 열 때) 화면에 자리가 모자랄 때 본창을 줄여 자리를 만든다.
// 본창을 따라갈 때(followMain)는 본창을 건드리지 않고 이 창만 맞춘다.
func (pAux *auxWindow) dockTo(pWin *application.WebviewWindow, szSide string, bMakeRoom bool) {
	main, bMain := pAux.mainUsable()
	mon, bMon := visibleRect(pWin)
	if !bMain || !bMon {
		return
	}
	pMain := pAux.pHost.main()
	work, bWork := workArea(pMain)
	if !bWork {
		work = rect{X: -1 << 20, Y: -1 << 20, W: 1 << 21, H: 1 << 21} // 모르면 자리 제한 없음
	}
	iMinW, iMinH := physicalMinSize(pWin, pAux.cfg.iMinW, pAux.cfg.iMinH)
	iMainMinW, iMainMinH := physicalMinSize(pMain, 900, 560)
	target, newMain, bMainChanged, bOk := fitDock(szSide, mon, main, work, iMinW, iMinH, iMainMinW, iMainMinH, bMakeRoom)
	if !bOk {
		pAux.setDock("")
		return
	}
	if bMainChanged {
		setVisibleRect(pMain, newMain) // 본창의 이동·크기 이벤트로 followMain 이 다시 맞춘다(같은 결과)
	}
	setVisibleRect(pWin, target)
	if after, bAfter := visibleRect(pWin); bAfter {
		target = after
	}
	pAux.mtxData.Lock()
	pAux.lastDock = target
	pAux.mtxData.Unlock()
	pAux.setDock(szSide)
}

// followMain 은 본창을 옮기거나 크기를 바꿨을 때, 붙어 있으면 따라가게 한다.
func (pAux *auxWindow) followMain() {
	pAux.mtxDock.Lock()
	defer pAux.mtxDock.Unlock()
	pWin := pAux.current()
	if pWin == nil || pAux.DockSide() == "" {
		return
	}
	if _, bMain := pAux.mainUsable(); !bMain {
		return // 최대화·최소화 동안은 두고, 되돌리면 다시 맞춘다
	}
	pAux.dockTo(pWin, pAux.DockSide(), false)
}

// setDock 은 붙은 쪽을 바꾸고, 바뀌었으면 화면에 알린다(모니터 창은 칸 배치를 바꾼다).
func (pAux *auxWindow) setDock(szSide string) {
	pAux.mtxData.Lock()
	bChanged := pAux.szDock != szSide
	pAux.szDock = szSide
	pAux.mtxData.Unlock()
	if bChanged {
		if pService := pAux.pHost.pService; pService != nil {
			pService.Router().Emit(pAux.cfg.szDockEvent, map[string]any{"side": szSide})
		}
	}
}

// emitWindow 는 창이 열리고 닫힌 것을 본창 화면에 알린다(위쪽 아이콘의 켜진 모양).
func (pAux *auxWindow) emitWindow(bOpen bool) {
	if pService := pAux.pHost.pService; pService != nil {
		pService.Router().Emit(pAux.cfg.szWindowEvent, map[string]any{"open": bOpen})
	}
}

// saveFileAs 는 저장 대화상자를 연다(이 창이 있으면 그 위에, 없으면 본창 위에). 취소면 bOk=false.
func (pAux *auxWindow) saveFileAs(szTitle string, szDefaultName string, szFilterName string, szPattern string) (string, bool) {
	opt := &application.SaveFileDialogOptions{
		Title:     szTitle,
		Directory: documentsDir(),
		Filename:  szDefaultName,
		Filters:   []application.FileFilter{{DisplayName: szFilterName, Pattern: szPattern}},
	}
	if pWin := pAux.current(); pWin != nil {
		opt.Window = pWin
	} else if pMain := pAux.pHost.main(); pMain != nil {
		opt.Window = pMain
	}
	szPath, errDialog := pAux.pHost.pApp.Dialog.SaveFileWithOptions(opt).PromptForSingleSelection()
	if errDialog != nil || szPath == "" {
		return "", false
	}
	return szPath, true
}

// mainMinimised 는 본창이 최소화돼 있는지다.
func (pAux *auxWindow) mainMinimised() bool {
	if pMain := pAux.pHost.main(); pMain != nil {
		return pMain.IsMinimised()
	}
	return false
}

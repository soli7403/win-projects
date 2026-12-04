package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"dariterm/internal/app"
	"dariterm/internal/mergedlog"
)

// 통합 로그 창 (spec/ui/merged-log.md, D188): 보조 창(main_auxwin.go)의 하나. 화면은 `?view=mergedlog`.
//   - ✕ 로 닫을 때 묻지 않는다. 닫으면 모든 칸을 빼고 파일로 계속 쓰기도 멈춘다.
//   - 붙을 때 크기를 칸 하나로 줄이지 않는다(칸 배치가 없음, D189).
//   - 줄 묶음(mlog.lines)은 이 창에만 보낸다 — 본창은 받지 않는다.

// g_cszMergedLogWindow 는 통합 로그 창의 이름이다.
const g_cszMergedLogWindow = "mergedlog"

// mergedLogWindow 는 app.MergedLogHost 구현이다.
type mergedLogWindow struct {
	*auxWindow
}

func newMergedLogWindow(pHost *lifecycleWindow, fnSiblings func() []*auxWindow) *mergedLogWindow {
	return &mergedLogWindow{auxWindow: &auxWindow{pHost: pHost, fnSiblings: fnSiblings, cfg: auxWindowConfig{
		szName:        g_cszMergedLogWindow,
		szTitleKey:    "be.mlog.windowTitle",
		szURL:         "/?view=mergedlog",
		szStateFile:   "mergedlog-window.json",
		iWidth:        1000,
		iHeight:       520,
		iMinW:         360,
		iMinH:         200,
		iStateMinW:    360,
		iStateMinH:    200,
		szDockEvent:   "mlog.dock",
		szWindowEvent: "mlog.window",
		fnOnClosed: func() {
			if pHost.pService != nil {
				pHost.pService.MergedLogWindowClosed() // 칸·파일로 계속 쓰기·저장 도중 파일 정리 (KI-019)
			}
		},
	}}}
}

// OpenMergedLogWindow 는 통합 로그 창이 없으면 만들고, 있으면 보이고 앞으로 가져온다.
func (pLog *mergedLogWindow) OpenMergedLogWindow() { pLog.open() }

// CloseMergedLogWindow 는 통합 로그 창이 있으면 묻지 않고 닫는다.
func (pLog *mergedLogWindow) CloseMergedLogWindow() { pLog.close() }

// MergedLogWindowOpen 은 통합 로그 창이 떠 있는지다.
func (pLog *mergedLogWindow) MergedLogWindowOpen() bool { return pLog.isOpen() }

// MergedLogDockSide 는 통합 로그 창이 본창에 붙은 쪽이다.
func (pLog *mergedLogWindow) MergedLogDockSide() string { return pLog.DockSide() }

// SendMergedLogLines 는 줄 묶음을 통합 로그 창에만 보낸다(이벤트 mlog.lines — 값은 다른 이벤트처럼 배열 하나).
func (pLog *mergedLogWindow) SendMergedLogLines(batch mergedlog.Batch) {
	pWin := pLog.current()
	if pWin == nil {
		return
	}
	pWin.DispatchWailsEvent(&application.CustomEvent{Name: "mlog.lines", Data: []any{batch}})
}

// FocusMainWindow 는 본창을 보이고 앞으로 가져온다(최대화 상태는 그대로).
func (pLog *mergedLogWindow) FocusMainWindow() {
	pMain := pLog.pHost.main()
	if pMain == nil {
		return
	}
	if pMain.IsMinimised() {
		pMain.Restore()
	}
	pMain.Show()
	pMain.Focus()
}

// MainWindowMinimised 는 본창이 최소화돼 있는지다.
func (pLog *mergedLogWindow) MainWindowMinimised() bool { return pLog.mainMinimised() }

// SaveFileAs 는 저장 대화상자를 연다(통합 로그 창이 있으면 그 창 위에). 취소면 bOk=false.
func (pLog *mergedLogWindow) SaveFileAs(szTitle string, szDefaultName string, szFilterName string, szPattern string) (string, bool) {
	return pLog.saveFileAs(szTitle, szDefaultName, szFilterName, szPattern)
}

var _ app.MergedLogHost = (*mergedLogWindow)(nil)

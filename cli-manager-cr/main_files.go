package main

import (
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/application"

	"dariterm/internal/app"
	"dariterm/internal/i18n"
)

// 편집 창(spec/ui/editor.md)과 비교 창(spec/ui/compare.md): 보조 창(main_auxwin.go)의 하나씩. 화면은 `?view=editor`·`?view=compare`.
//   - 본창에 붙지 않는다(bNoDock) — 넓게 쓰는 창이라 자석 붙이기가 맞지 않는다.
//   - 편집 창 ✕: 저장하지 않은 파일이 있으면 "저장하지 않고 닫을까요?" 를 묻는다. 본창을 닫을 때도 같다.
//   - 비교 창 ✕: 묻지 않는다. 돌고 있는 비교는 멈춘다.

const (
	g_cszEditorWindow  = "editor"
	g_cszCompareWindow = "compare"
)

// fileWindows 는 app.FileWindowsHost 구현이다.
type fileWindows struct {
	pHost    *lifecycleWindow
	pEditor  *auxWindow
	pCompare *auxWindow
}

func newFileWindows(pHost *lifecycleWindow) *fileWindows {
	pWins := &fileWindows{pHost: pHost}
	pWins.pEditor = &auxWindow{pHost: pHost, cfg: auxWindowConfig{
		szName:        g_cszEditorWindow,
		szTitleKey:    "be.edit.windowTitle",
		szURL:         "/?view=editor",
		szStateFile:   "editor-window.json",
		iWidth:        1100,
		iHeight:       760,
		iMinW:         480,
		iMinH:         320,
		iStateMinW:    480,
		iStateMinH:    320,
		bNoDock:       true,
		szDockEvent:   "editor.dock",
		szWindowEvent: "editor.window",
		fnConfirmClose: func(pWin *application.WebviewWindow) bool {
			return pWins.confirmDiscard(pWin)
		},
		fnOnClosed: func() {
			if pHost.pService != nil {
				pHost.pService.EditorWindowClosed()
			}
		},
	}}
	pWins.pCompare = &auxWindow{pHost: pHost, cfg: auxWindowConfig{
		szName:        g_cszCompareWindow,
		szTitleKey:    "be.cmp.windowTitle",
		szURL:         "/?view=compare",
		szStateFile:   "compare-window.json",
		iWidth:        1280,
		iHeight:       800,
		iMinW:         560,
		iMinH:         320,
		iStateMinW:    560,
		iStateMinH:    320,
		bNoDock:       true,
		szDockEvent:   "compare.dock",
		szWindowEvent: "compare.window",
		fnOnClosed: func() {
			if pHost.pService != nil {
				pHost.pService.CompareWindowClosed()
			}
		},
	}}
	return pWins
}

// confirmDiscard 는 편집 창에 저장하지 않은 파일이 있으면 pOver 창 위에서 "저장하지 않고 닫을까요?" 를 묻는다.
// 닫아도 되면 true(저장하지 않은 것이 없거나 사용자가 닫기로 함).
func (pWins *fileWindows) confirmDiscard(pOver *application.WebviewWindow) bool {
	pService := pWins.pHost.pService
	if pService == nil || pWins.pEditor.current() == nil {
		return true
	}
	iCount := pService.EditorDirtyCount()
	if iCount == 0 {
		return true
	}
	szClose, szCancel := i18n.T("be.edit.closeOk"), i18n.T("common.cancel")
	dlg := pWins.pHost.pApp.Dialog.Question().
		SetTitle(i18n.T("be.edit.windowTitle")).
		SetMessage(i18n.T("be.edit.closeAsk", "count", strconv.Itoa(iCount)))
	if pOver != nil {
		dlg.AttachToWindow(pOver)
	}
	return askOkCancel(dlg, szClose, szCancel, nil) == szClose
}

// OpenEditorWindow 는 편집 창이 없으면 만들고, 있으면 보이고 앞으로 가져온다.
func (pWins *fileWindows) OpenEditorWindow() { pWins.pEditor.open() }

// OpenCompareWindow 는 비교 창이 없으면 만들고, 있으면 보이고 앞으로 가져온다.
func (pWins *fileWindows) OpenCompareWindow() { pWins.pCompare.open() }

// SaveEditorFileAs 는 편집 창 위에 저장 대화상자를 연다. 취소면 bOk=false.
func (pWins *fileWindows) SaveEditorFileAs(szTitle string, szDefaultName string) (string, bool) {
	return pWins.pEditor.saveFileAs(szTitle, szDefaultName, i18n.T("be.edit.allFiles"), "*.*")
}

var _ app.FileWindowsHost = (*fileWindows)(nil)

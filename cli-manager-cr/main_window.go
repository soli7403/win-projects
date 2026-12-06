package main

import (
	"dariterm/internal/i18n"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"

	"dariterm/internal/app"
)

// lifecycleWindow 는 창 상태, 종료 확인, 백업 대화상자를 Wails v3 창 API 로 구현한다 (lifecycle.md §4·§5, app.BackupDialogs).
type lifecycleWindow struct {
	mtxData   sync.Mutex
	pApp      *application.App
	pMain     *application.WebviewWindow
	szDataDir string
	pService  *app.Service
	bClosing  bool // 종료를 확정했다 — 그 뒤의 창 닫기는 묻지 않는다
	// bAsking 은 닫기 확인을 묻는 중이다 — 그동안 온 닫기(⌘Q 를 또 누름 등)는 또 묻지 않고 멈춘다(맥 시트는 기다리므로, D209).
	bAsking atomic.Bool
}

// main 은 본창을 돌려준다 (만들기 전이면 nil).
func (pWin *lifecycleWindow) main() *application.WebviewWindow {
	pWin.mtxData.Lock()
	defer pWin.mtxData.Unlock()
	return pWin.pMain
}

// closing 은 종료를 확정했는지다.
func (pWin *lifecycleWindow) closing() bool {
	pWin.mtxData.Lock()
	defer pWin.mtxData.Unlock()
	return pWin.bClosing
}

// markClosing 은 종료를 확정한다.
func (pWin *lifecycleWindow) markClosing() {
	pWin.mtxData.Lock()
	defer pWin.mtxData.Unlock()
	pWin.bClosing = true
}

// rememberWindow 는 설정 "창 크기·위치 기억"을 읽는다 (기본 켬).
func rememberWindow(pService *app.Service) bool {
	szStore, errStore := pService.Router().Invoke("store.get", "[]")
	if errStore != nil {
		return true
	}
	var mapStore struct {
		Settings struct {
			RememberWindow *bool `json:"rememberWindow"`
		} `json:"settings"`
	}
	if errJson := json.Unmarshal([]byte(szStore), &mapStore); errJson != nil || mapStore.Settings.RememberWindow == nil {
		return true
	}
	return *mapStore.Settings.RememberWindow
}

// initialWindow 는 시작 때 창 크기와 최대화 여부를 정한다 (설정이 꺼져 있으면 기본값).
func initialWindow(pService *app.Service, szDataDir string) (iW int, iH int, bMaximised bool, ws app.WindowState) {
	iW, iH = app.G_ciWindowDefaultW, app.G_ciWindowDefaultH
	if !rememberWindow(pService) {
		return iW, iH, false, ws
	}
	ws, bHave := app.LoadWindowState(szDataDir)
	if !bHave || !ws.Valid() {
		return iW, iH, false, app.WindowState{}
	}
	return ws.M_iW, ws.M_iH, ws.M_bMaximised, ws
}

// placeWindow 는 화면이 준비되면 저장된 위치를 적용한다 (화면 밖이면 가운데, lifecycle.md §4).
func (pWin *lifecycleWindow) placeWindow(ws app.WindowState) {
	pMain := pWin.main()
	if pMain == nil {
		return
	}
	if !rememberWindow(pWin.pService) || !ws.M_bHasPos {
		pMain.Center()
		return
	}
	iScreenW, iScreenH := 0, 0
	if pPrimary := pWin.pApp.Screen.GetPrimary(); pPrimary != nil {
		iScreenW, iScreenH = pPrimary.Size.Width, pPrimary.Size.Height
	}
	iX, iY, bCenter := app.StartupPlacement(ws, iScreenW, iScreenH)
	if bCenter {
		pMain.Center()
		return
	}
	pMain.SetPosition(iX, iY)
}

// beforeClose 는 창 닫기 요청을 처리한다. 세션이 있으면 확인하고, 취소하면 true(닫지 않음)를 돌려준다.
func (pWin *lifecycleWindow) beforeClose() bool {
	pService := pWin.pService
	slConnected := app.ConnectedSessions(pService.SessionInfos())
	if app.NeedsCloseConfirm(len(slConnected)) {
		if !pWin.bAsking.CompareAndSwap(false, true) {
			return true // 이미 묻는 중
		}
		defer pWin.bAsking.Store(false)
		szQuit, szCancel := i18n.T("be.close.quit"), i18n.T("common.cancel")
		dlg := pWin.pApp.Dialog.Question().
			SetTitle("DariTerm").
			SetMessage(app.CloseConfirmText(len(slConnected), app.CountKeepSessions(slConnected)))
		if pMain := pWin.main(); pMain != nil {
			if runtime.GOOS == "darwin" {
				// 맥: 시트는 본창에 붙어 나온다 — 최소화·가린(⌘H) 채 ⌘Q·Dock 종료를 하면 보이지 않으므로 앞으로 가져온다.
				pMain.UnMinimise()
				pMain.Show()
				pMain.Focus()
			}
			dlg.AttachToWindow(pMain)
		}
		szChoice := askOkCancel(dlg, szQuit, szCancel, nil) // 맥은 시트가 닫힐 때까지 기다린다(D209)
		if !app.IsQuitChoice(szChoice, false) {
			return true
		}
		pWin.markClosing() // 묻기를 풀기 전에 종료를 확정 — 그 사이 온 ⌘Q 가 또 묻지 않게
	}
	if rememberWindow(pService) {
		pWin.saveWindow()
	}
	return false
}

// quitIfNothingToAsk 는 맥의 종료 요청(⌘Q·Dock·로그아웃, 주 스레드)에서 부른다: 물을 것이 없으면(연결된 세션 없음)
// 창 상태를 저장하고 종료를 확정해 true — 그러면 로그아웃·재시동이 이 앱 때문에 취소되지 않는다. 물을 것이 있으면 false.
func (pWin *lifecycleWindow) quitIfNothingToAsk() bool {
	if pWin.pService == nil {
		return true
	}
	if app.NeedsCloseConfirm(len(app.ConnectedSessions(pWin.pService.SessionInfos()))) {
		return false
	}
	if rememberWindow(pWin.pService) {
		pWin.saveWindow() // 주 스레드에서는 InvokeSync 가 그 자리에서 돈다
	}
	pWin.markClosing()
	return true
}

// saveWindow 는 닫기 직전의 창 상태를 window.json 에 저장한다 (최대화면 일반 상태를 보존).
func (pWin *lifecycleWindow) saveWindow() {
	pMain := pWin.main()
	if pMain == nil {
		return
	}
	prev, bHave := app.LoadWindowState(pWin.szDataDir)
	bMaximised := pMain.IsMaximised()
	iX, iY := pMain.Position()
	iW, iH := pMain.Size()
	_ = app.SaveWindowState(pWin.szDataDir, app.CloseState(prev, bHave, iX, iY, iW, iH, bMaximised))
}

// SaveFile 은 백업 저장 대화상자를 연다 (기본 폴더는 문서 폴더). 취소하면 bOk=false.
func (pWin *lifecycleWindow) SaveFile(szDefaultName string, szFilterName string, szPattern string) (string, bool) {
	opt := &application.SaveFileDialogOptions{
		Title:     i18n.T("be.dlg.saveBackup"),
		Directory: documentsDir(),
		Filename:  szDefaultName,
		Filters:   []application.FileFilter{{DisplayName: szFilterName, Pattern: szPattern}},
	}
	if pMain := pWin.main(); pMain != nil {
		opt.Window = pMain
	}
	szPath, errDialog := pWin.pApp.Dialog.SaveFileWithOptions(opt).PromptForSingleSelection()
	if errDialog != nil || szPath == "" {
		return "", false
	}
	return szPath, true
}

// OpenFile 은 백업 열기 대화상자를 연다. 취소하면 bOk=false.
func (pWin *lifecycleWindow) OpenFile(szFilterName string, szPattern string) (string, bool) {
	opt := &application.OpenFileDialogOptions{
		Title:          i18n.T("be.dlg.openBackup"),
		CanChooseFiles: true,
		Filters:        []application.FileFilter{{DisplayName: szFilterName, Pattern: szPattern}},
	}
	if pMain := pWin.main(); pMain != nil {
		opt.Window = pMain
	}
	szPath, errDialog := pWin.pApp.Dialog.OpenFileWithOptions(opt).PromptForSingleSelection()
	if errDialog != nil || szPath == "" {
		return "", false
	}
	return szPath, true
}

// documentsDir 는 문서 폴더 경로를 돌려준다 (없으면 홈 폴더).
func documentsDir() string {
	szHome, errHome := os.UserHomeDir()
	if errHome != nil {
		return ""
	}
	szDocs := filepath.Join(szHome, "Documents")
	if info, errStat := os.Stat(szDocs); errStat == nil && info.IsDir() {
		return szDocs
	}
	return szHome
}

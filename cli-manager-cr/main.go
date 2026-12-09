package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"log/slog"
	"runtime"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"dariterm/internal/app"
)

//go:embed all:frontend/dist
var gfsAssets embed.FS

// g_cszMainWindow 는 본창의 이름이다 (Wails v3 창 이름, D182).
const g_cszMainWindow = "main"

// Emitter 는 백엔드 이벤트를 Wails 이벤트로 보낸다. 앱이 시작되기 전에 온 이벤트는 버린다.
type Emitter struct {
	mtxData sync.Mutex
	pApp    *application.App
	bReady  bool
}

// Emit 은 이벤트 이름과 값들을 프런트로 보낸다 (spec/ipc.md §4).
// 값이 여러 개인 이벤트(session.data 등)도 있으므로 값들은 **언제나 배열 하나**로 싣는다 —
// 프런트 어댑터(ipc/backend.ts)가 그 배열을 펼쳐 콜백 인자로 준다(v2 의 EventsOn 과 같은 모양).
func (pEmitter *Emitter) Emit(szEvent string, anyData ...any) {
	pEmitter.mtxData.Lock()
	pApp, bReady := pEmitter.pApp, pEmitter.bReady
	pEmitter.mtxData.Unlock()
	if !bReady || pApp == nil {
		return
	}
	if anyData == nil {
		anyData = []any{}
	}
	pApp.Event.Emit(szEvent, anyData)
}

func (pEmitter *Emitter) setApp(pApp *application.App) {
	pEmitter.mtxData.Lock()
	defer pEmitter.mtxData.Unlock()
	pEmitter.pApp = pApp
}

func (pEmitter *Emitter) setReady() {
	pEmitter.mtxData.Lock()
	defer pEmitter.mtxData.Unlock()
	pEmitter.bReady = true
}

// App 은 프런트에 노출하는 4개 메서드다 (spec/ipc.md §1).
// 프런트는 Wails v3 런타임으로 `main.App.Invoke` 처럼 이름으로 부른다(ipc/backend.ts). 바인딩 대상은 main 패키지의 App 이어야 한다.
type App struct {
	pService *app.Service
}

// Invoke 는 요청-응답 채널을 처리한다.
func (pApp *App) Invoke(szChannel string, szArgsJson string) (string, error) {
	return pApp.pService.Router().Invoke(szChannel, szArgsJson)
}

// TermInput 은 터미널 입력을 세션으로 보낸다.
func (pApp *App) TermInput(szSessionId string, szText string) {
	pApp.pService.TermInput(szSessionId, szText)
}

// TermResize 는 터미널 크기를 세션으로 보낸다.
func (pApp *App) TermResize(szSessionId string, iCols int, iRows int) {
	pApp.pService.TermResize(szSessionId, iCols, iRows)
}

// Reply 는 ui.request 질문에 대한 답을 전한다.
func (pApp *App) Reply(szRequestId string, szValueJson string) {
	pApp.pService.Router().Reply(szRequestId, szValueJson)
}

func main() {
	extendMacPath() // 맥: Finder 로 띄운 앱의 짧은 PATH 에 Homebrew 등을 덧붙인다 (D211, KI-027)
	if szVer := productVersion(gbyWailsJson); szVer != "" {
		app.G_cszAppVersion = szVer // 버전은 wails.json 한 곳 (D82)
	}
	szDataDir, errDir := app.DataDir()
	if errDir != nil {
		log.Fatalf("cannot open data folder: %v", errDir)
	}
	// 같은 데이터 폴더의 앱이 이미 떠 있으면 그 창을 앞으로 가져오게 알리고 끝낸다 — 데이터를 열기 전에 (D174, KI-014).
	szLockId := instanceLockId(szDataDir)
	if handOffToRunning(szLockId) {
		return
	}
	fsDist, errSub := fs.Sub(gfsAssets, "frontend/dist")
	if errSub != nil {
		log.Fatalf("assets: %v", errSub)
	}
	pApp := &App{}
	// 보조 창들(모니터 창 D183, 통합 로그 창 D188 — 아래에서 만든다). 창 메시지 가로채기가 끄는 도중 자석에 쓰고(D184),
	// 서로 같은 쪽에 붙지 않게 본다(D189). 앱이 돌기(Run) 전에 채운다.
	var slAuxWins []*auxWindow
	auxWins := func() []*auxWindow { return slAuxWins }
	emitter := &Emitter{}
	winHost := &lifecycleWindow{szDataDir: szDataDir}

	// 데이터를 열기 전에 Wails 앱을 만든다: 그 사이에 같은 폴더의 앱이 떠서 잠금을 잡았으면
	// application.New 가 첫 앱에 알리고 이 프로세스를 끝낸다(SingleInstance).
	wailsApp := application.New(application.Options{
		Name:     "DariTerm",
		Services: []application.Service{application.NewService(pApp)},
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(fsDist),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: szLockId,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				winHost.bringToFront()
			},
		},
		LogLevel: slog.LevelError,
		// 맥: ⌘Q·Dock 의 "종료"·로그아웃도 본창 닫기와 같은 길(연결된 세션이 있으면 묻기)로 보낸다 (D209).
		// 주 스레드에서 불리므로 여기서 묻지 않고 본창 닫기를 따로 띄운 뒤 이번 종료는 멈춘다.
		ShouldQuit: func() bool {
			if runtime.GOOS != "darwin" || winHost.closing() {
				return true
			}
			pMain := winHost.main()
			if pMain != nil && winHost.pService != nil && winHost.pService.EditorDirtyCount() > 0 {
				go pMain.Close() // 편집 창에 저장하지 않은 파일이 있다 — 본창 닫기 확인으로
				return false
			}
			if pMain == nil || winHost.quitIfNothingToAsk() {
				return true
			}
			go pMain.Close() // 연결된 세션이 있다 — 본창 닫기 확인으로
			return false
		},
		Windows: application.WindowsOptions{
			AdditionalBrowserArgs: debugBrowserArgs(), // 개발 빌드에서만 값이 있다
			WndProcInterceptor:    dockInterceptor(auxWins),
		},
		OnShutdown: func() {
			if winHost.pService == nil {
				return
			}
			if errClose := winHost.pService.Close(); errClose != nil {
				log.Printf("save on exit failed: %v", errClose)
			}
		},
	})
	emitter.setApp(wailsApp)
	if pMenu := appMenu(); pMenu != nil {
		wailsApp.Menu.SetApplicationMenu(pMenu) // 맥 메뉴 막대 (D209)
	}

	pService, errService := app.NewService(szDataDir, emitter)
	if errService != nil {
		log.Fatalf("%v", errService)
	}
	pApp.pService = pService
	winHost.pService = pService
	winHost.pApp = wailsApp
	pService.SetBackupDialogs(winHost)

	iWidth, iHeight, bMaximised, wsSaved := initialWindow(pService, szDataDir)
	startState := application.WindowStateNormal
	if bMaximised {
		startState = application.WindowStateMaximised
	}
	mainWin := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      g_cszMainWindow,
		Title:     "DariTerm",
		Width:     iWidth,
		Height:    iHeight,
		MinWidth:  900,
		MinHeight: 560,
		URL:       "/",
		// 화면이 우클릭을 직접 다룬다(칸 메뉴·붙여넣기). WebView 기본 메뉴(뒤로·새로 고침·검사)는 v2 처럼 끈다.
		DefaultContextMenuDisabled: true,
		StartState:                 startState,
	})
	winHost.pMain = mainWin
	app.SetWindowControl(&wailsWindow{pWin: winHost})
	pMonitorWin := newMonitorWindow(winHost, auxWins)
	app.SetMonitorHost(pMonitorWin) // 서버 모니터링 창 (D183)
	pMergedLogWin := newMergedLogWindow(winHost, auxWins)
	app.SetMergedLogHost(pMergedLogWin) // 통합 로그 창 (D188)
	slAuxWins = []*auxWindow{pMonitorWin.auxWindow, pMergedLogWin.auxWindow}
	// 편집 창·비교 창은 본창에 붙지 않으므로 자석 목록(slAuxWins)에 넣지 않는다.
	pFileWins := newFileWindows(winHost)
	app.SetFileWindowsHost(pFileWins)
	// 보조 창이 본창에 붙어 있으면 본창을 옮기거나 크기를 바꿀 때 따라간다 (자석, D184·D189).
	for _, evt := range []events.WindowEventType{events.Common.WindowDidMove, events.Common.WindowDidResize, events.Common.WindowRestore} {
		mainWin.OnWindowEvent(evt, func(*application.WindowEvent) {
			for _, pAux := range slAuxWins {
				pAux.followMain()
			}
		})
	}

	// 앱이 시작되면 이벤트를 보내기 시작한다(v2 의 OnStartup 자리).
	wailsApp.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		emitter.setReady()
	})
	// 화면이 준비되면 저장된 위치를 적용한다(v2 의 OnDomReady 자리). 새로 고침마다 오므로 한 번만.
	var oncePlace sync.Once
	mainWin.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		oncePlace.Do(func() {
			emitter.setReady()
			winHost.placeWindow(wsSaved)
		})
	})
	// 본창 닫기: 연결된 세션이 있으면 묻고, 닫기로 하면 앱 전체를 끝낸다(다른 창이 떠 있어도 — 모니터 창 등, D182).
	mainWin.RegisterHook(events.Common.WindowClosing, func(pEvent *application.WindowEvent) {
		if winHost.closing() {
			return
		}
		if !pFileWins.confirmDiscard(mainWin) || winHost.beforeClose() {
			pEvent.Cancel()
			return
		}
		winHost.markClosing()
		pEvent.Cancel()
		go wailsApp.Quit()
	})

	if errRun := wailsApp.Run(); errRun != nil {
		log.Fatalf("app run failed: %v", errRun)
	}
}

// wailsWindow 는 창 동작(최대화 토글, 원래 크기, OS 알림)을 Wails 창 API 로 한다.
type wailsWindow struct {
	pWin *lifecycleWindow
	// 알림 준비는 처음 알림을 띄울 때 한 번만 한다 (트리거를 쓰지 않는 사용자에게는 레지스트리를 쓰지 않는다, D145).
	onceNotify sync.Once
	pNotifier  *notifications.NotificationService
	errNotify  error
}

// Notify 는 OS 알림을 띄운다 (출력 트리거, D145). Windows 는 알림 센터의 토스트다.
func (pWin *wailsWindow) Notify(szTitle string, szBody string) error {
	if pWin.pWin.main() == nil {
		return errors.New("app not started")
	}
	pWin.onceNotify.Do(func() {
		pWin.pNotifier = notifications.New()
		pWin.errNotify = pWin.pNotifier.ServiceStartup(context.Background(), application.ServiceOptions{})
		// macOS 는 앱이 처음 알림을 띄우기 전에 사용자에게 허락을 받아야 한다 — 처음 한 번만 묻는다 (D206).
		// 앱 묶음(DariTerm.app, 묶음 식별자)으로 실행할 때만 된다.
		if pWin.errNotify == nil && runtime.GOOS == "darwin" {
			if bOk, errCheck := pWin.pNotifier.CheckNotificationAuthorization(); errCheck == nil && !bOk {
				_, _ = pWin.pNotifier.RequestNotificationAuthorization()
			}
		}
	})
	if pWin.errNotify != nil {
		return pWin.errNotify
	}
	if bOk, errAuth := pWin.pNotifier.CheckNotificationAuthorization(); errAuth != nil || !bOk {
		return errors.New("notifications unavailable")
	}
	return pWin.pNotifier.SendNotification(notifications.NotificationOptions{
		ID:    fmt.Sprintf("dariterm-%d", time.Now().UnixNano()),
		Title: szTitle,
		Body:  szBody,
	})
}

// ToggleMaximise 는 최대화 ↔ 복원을 바꾼다 (진짜 전체 화면 아님, spec/ipc.md §2).
func (pWin *wailsWindow) ToggleMaximise() {
	if pMain := pWin.pWin.main(); pMain != nil {
		pMain.ToggleMaximise()
	}
}

// ResetWindow 는 최대화를 풀고 1440×900 으로 가운데에 둔다 (lifecycle.md §4 [원래 크기로]).
func (pWin *wailsWindow) ResetWindow() {
	if pMain := pWin.pWin.main(); pMain != nil {
		pMain.UnMaximise()
		pMain.SetSize(1440, 900)
		pMain.Center()
	}
}

//go:build darwin

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// appMenu 는 맥 메뉴 막대다 (D209). 메뉴를 주지 않으면 Wails 기본 메뉴가 붙는데, 거기에는
// 보기 > 새로 고침(⌘R·⇧⌘R — 앱이 쓰지 않는 ⌘ 키는 메뉴로 넘어가 터미널에서 누르면 화면 전체가 다시 읽힌다),
// 화면 확대·축소(⌘+·⌘-·⌘0, 글자 크기 단축키와 겹침), 파일 > 닫기(⌘W — 본창이면 앱 종료),
// 도움말 > Learn More(앱 화면이 wails.io 로 바뀜)가 들어 있다. 그래서 필요한 것만 둔다:
//   - 앱: 정보·서비스·가리기·종료(⌘Q — ShouldQuit 이 본창 닫기 확인으로 보낸다)
//   - 편집: 입력 칸의 ⌘C·⌘V·⌘X·⌘A·⌘Z 가 이 메뉴로 동작한다(터미널 칸은 화면이 먼저 받는다)
//   - 윈도우: 최소화(⌘M)·확대/축소·전체 화면(⌃⌘F)·모두 앞으로
func appMenu() *application.Menu {
	pMenu := application.NewMenu()
	pMenu.AddRole(application.AppMenu)
	pMenu.AddRole(application.EditMenu)
	pWindow := pMenu.AddSubmenu("Window")
	pWindow.AddRole(application.Minimise)
	pWindow.AddRole(application.Zoom)
	pWindow.AddRole(application.ToggleFullscreen)
	pWindow.AddSeparator()
	pWindow.AddRole(application.Front)
	return pMenu
}

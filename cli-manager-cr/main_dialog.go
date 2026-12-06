package main

import (
	"runtime"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// g_cdurDialogGonePoll 은 맥에서 시트를 기다리는 동안 "창이 이미 없어졌나"를 보는 간격이다.
const g_cdurDialogGonePoll = 300 * time.Millisecond

// askOkCancel 은 질문 대화상자에 [szOk]·[szCancel](기본·Esc) 버튼을 달아 띄우고, 누른 버튼의 글을 돌려준다
// (버튼 없이 닫히면 ""). 창 닫기 확인(본창·모니터 창)이 쓴다.
//
// Windows 는 Show 가 버튼을 누를 때까지 기다리지만, 맥은 창에 붙은 시트를 띄우고 바로 돌아온다(Wails 의 macosDialog.show 가
// InvokeAsync) — 그래서 맥에서는 버튼 콜백이 올 때까지 기다린다 (D209). 맥에서 주 스레드가 부르면 시트를 그릴 수 없어
// 교착하므로 주 스레드에서 부르지 않는다(창 닫기 훅은 이벤트 고루틴에서 돈다).
// fnGone 이 nil 이 아니면 기다리는 동안 그것이 true 가 될 때(시트가 붙은 창이 다른 길로 닫힘) "" 로 끝낸다 —
// 창이 사라지면 시트의 콜백이 오지 않을 수 있다.
func askOkCancel(dlg *application.MessageDialog, szOk string, szCancel string, fnGone func() bool) string {
	chChoice := make(chan string, 2) // 콜백이 막히지 않게(한 번만 오지만 여유를 둔다)
	dlg.AddButton(szOk).OnClick(func() { chChoice <- szOk })
	dlg.AddButton(szCancel).OnClick(func() { chChoice <- szCancel }).SetAsDefault().SetAsCancel()
	dlg.Show()
	if runtime.GOOS != "darwin" {
		select {
		case szChoice := <-chChoice:
			return szChoice
		default:
			return "" // 버튼 없이 닫혔다
		}
	}
	if fnGone == nil {
		return <-chChoice // 시트는 버튼을 눌러야만 닫힌다(Esc = 취소 버튼)
	}
	pTicker := time.NewTicker(g_cdurDialogGonePoll)
	defer pTicker.Stop()
	for {
		select {
		case szChoice := <-chChoice:
			return szChoice
		case <-pTicker.C:
			if fnGone() {
				return ""
			}
		}
	}
}

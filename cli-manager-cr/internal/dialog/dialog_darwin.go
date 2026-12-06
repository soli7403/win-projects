//go:build darwin

package dialog

import (
	"dariterm/internal/i18n"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// macOS 의 파일·폴더 선택 창은 Wails 대화상자(NSOpenPanel)로 연다 (D202). Wails 가 주 스레드로 넘겨 열고 결과를 기다린다.
// 앱이 아직 없으면(시험 등) 지원 안 함 오류다.
// ⚠ 주 스레드(메뉴·트레이 콜백 등)에서 부르면 결과를 기다리다 교착한다 — IPC·세션 고루틴에서만 부른다.
// 창에 붙은 시트가 아니라 따로 뜬 패널로 연다(어느 창에서 불렀는지 이 패키지는 모른다).

var errNoApp = i18n.NewError("be.dialog.unsupported")

// newOpenDialog 는 공통 설정을 넣은 열기 대화상자 옵션을 만든다. 앱이 없으면 nil.
func newOpenDialog(szTitle string, szInitial string) (*application.App, *application.OpenFileDialogOptions) {
	pApp := application.Get()
	if pApp == nil {
		return nil, nil
	}
	return pApp, &application.OpenFileDialogOptions{
		Title:           szTitle,
		Message:         szTitle, // 맥 열기 창은 제목 줄이 없어 안내 글로도 보인다
		Directory:       szInitial,
		ResolvesAliases: true,
	}
}

// OpenFiles 는 여러 파일을 고르는 대화상자다. 취소하면 빈 목록.
func OpenFiles(szTitle string) ([]string, error) {
	pApp, pOpt := newOpenDialog(szTitle, "")
	if pApp == nil {
		return nil, errNoApp
	}
	pOpt.CanChooseFiles = true
	pOpt.AllowsMultipleSelection = true
	return pApp.Dialog.OpenFileWithOptions(pOpt).PromptForMultipleSelection()
}

// ChooseDir 는 폴더 선택 대화상자다. 취소하면 빈 문자열과 nil.
func ChooseDir(szTitle string, szInitial string, bAllowNew bool) (string, error) {
	pApp, pOpt := newOpenDialog(szTitle, szInitial)
	if pApp == nil {
		return "", errNoApp
	}
	pOpt.CanChooseDirectories = true
	pOpt.CanCreateDirectories = bAllowNew
	return pApp.Dialog.OpenFileWithOptions(pOpt).PromptForSingleSelection()
}

// OpenKeyFile 은 개인 키 파일을 고르는 대화상자다 (숨김 파일 표시, 시작 폴더 ~/.ssh). 취소하면 빈 문자열.
func OpenKeyFile(szTitle string, szInitial string) (string, error) {
	pApp, pOpt := newOpenDialog(szTitle, szInitial)
	if pApp == nil {
		return "", errNoApp
	}
	pOpt.CanChooseFiles = true
	pOpt.ShowHiddenFiles = true
	return pApp.Dialog.OpenFileWithOptions(pOpt).PromptForSingleSelection()
}

// OpenFileOf 는 정한 종류의 파일 하나를 고르는 대화상자다. szFilter 는 "설명|*.확장자" 꼴(여러 개는 | 로 잇는다). 취소하면 빈 문자열.
func OpenFileOf(szTitle string, szInitial string, szFilter string) (string, error) {
	pApp, pOpt := newOpenDialog(szTitle, szInitial)
	if pApp == nil {
		return "", errNoApp
	}
	pOpt.CanChooseFiles = true
	pOpt.Filters = parseFilter(szFilter)
	return pApp.Dialog.OpenFileWithOptions(pOpt).PromptForSingleSelection()
}

// parseFilter 는 "설명|패턴|설명|패턴" 을 짝지어 Wails 필터로 바꾼다.
// 모든 파일(*.*·*) 짝이 하나라도 있으면 거르지 않는다(nil) — 맥 열기 창에는 종류를 고르는 칸이 없어,
// Windows 의 "모든 파일" 선택지를 살리려면 거르지 않는 수밖에 없다.
func parseFilter(szFilter string) []application.FileFilter {
	slParts := strings.Split(szFilter, "|")
	var slFilters []application.FileFilter
	for iIndex := 0; iIndex+1 < len(slParts); iIndex += 2 {
		szPattern := strings.TrimSpace(slParts[iIndex+1])
		if szPattern == "" || szPattern == "*.*" || szPattern == "*" {
			return nil
		}
		slFilters = append(slFilters, application.FileFilter{DisplayName: strings.TrimSpace(slParts[iIndex]), Pattern: szPattern})
	}
	return slFilters
}

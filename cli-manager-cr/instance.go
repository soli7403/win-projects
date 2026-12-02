package main

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// 같은 데이터 폴더로는 DariTerm 을 하나만 실행한다 (spec/behavior/lifecycle.md §1, D174, KI-014).
// 앱마다 store.json·vault.json 을 시작할 때 읽어 메모리에 두고 저장할 때 통째로 쓰므로,
// 같은 폴더로 둘이 뜨면 나중에 쓴 쪽이 다른 쪽의 저장을 지운다.
//
//   - 잠금 id 는 데이터 폴더 경로에서 만든다: 스토어판·설치판·개발 빌드가 같은 폴더를 쓰면 하나만 뜨고,
//     DARITERM_DATA 로 폴더를 따로 주면 따로 뜬다.
//   - 두 번째 실행은 데이터를 열기 **전에** 이미 떠 있는 앱에 알리고 끝난다(handOffToRunning, OS 별 파일).
//   - 첫 앱은 Wails SingleInstanceLock 으로 그 알림을 받아 창을 앞으로 가져온다(bringToFront).

// instanceLockId 는 데이터 폴더의 잠금 id 다. 대소문자·끝 구분자·`.`/`..` 차이는 같은 폴더로 본다(Windows 경로는 대소문자를 가리지 않는다).
func instanceLockId(szDataDir string) string {
	szNorm := strings.ToLower(filepath.Clean(szDataDir))
	bSum := sha256.Sum256([]byte(szNorm))
	return "dariterm-" + hex.EncodeToString(bSum[:8])
}

// singleInstanceLock 은 Wails 에 넘길 잠금 설정이다. 두 번째 실행이 오면 이 앱의 창을 앞으로 가져온다.
func singleInstanceLock(szLockId string, pWin *lifecycleWindow) *options.SingleInstanceLock {
	return &options.SingleInstanceLock{
		UniqueId: szLockId,
		OnSecondInstanceLaunch: func(options.SecondInstanceData) {
			pWin.bringToFront()
		},
	}
}

// bringToFront 는 최소화돼 있으면 되살리고, 숨겨져 있으면 보이고, 다른 창 뒤에 있으면 앞으로 가져온다.
// Windows 는 다른 프로세스가 앞으로 가져오기를 막으므로 잠깐 "항상 위"를 켰다 끈다.
func (pWin *lifecycleWindow) bringToFront() {
	ctxApp := pWin.context()
	if ctxApp == nil {
		return
	}
	runtime.WindowUnminimise(ctxApp)
	runtime.WindowShow(ctxApp)
	runtime.WindowSetAlwaysOnTop(ctxApp, true)
	runtime.WindowSetAlwaysOnTop(ctxApp, false)
}

# Wails v3 로 옮기고, 서버 모니터링 창(별도 창) 만들기

**Status**: done
**Started**: 2026-12-03 11:00
**Last update**: 2026-12-03 13:13
**Active agent**: main
**Branch**: feat/wails-v3-monitor

---

## Context

- 사용자 요청: 서버 CPU·메모리 모니터링(제목 표시줄 와드 아이콘 → 모달리스 창, 최대 6대, 5초(1~60) 주기 꺾은선, 툴팁, 1시간 보관, Excel 내보내기, 세션 닫을 때 확인). 아래 패널안 대신 "branch 를 만들어서 v3 업데이트 후 구현하자."
- 추가 요구: 본창에서 모니터 창이 없으면 띄우고 있으면 닫기, 본창을 닫거나 crash 되면 모니터 창도 끝남(본창 화면만 죽는 경우는 2초 신호·10초 감시).
- 범위 1단계: Wails v2.17.1 → v3.1.0 이전(main 패키지 4개 파일 + frontend/src/ipc/backend.ts + 빌드·배포 스크립트). 단일 실행(D174)은 v2 내부 이름에 맞춘 구현이라 다시 짬.
- 범위 2단계: 모니터링(별도 창).
- 기준: main `2431d2b`. 커밋은 사용자 요청 때만.

---

## Plan

- [x] 1. v3.1.0 API 확인(application.New, 창 옵션, 이벤트, 단일 실행, 대화상자, 알림, 화면, 에셋, JS 런타임 호출)
- [x] 2. main 패키지 v3 로 옮기기 + 화면 어댑터(@wailsio/runtime)
- [x] 3. 빌드(syso·아이콘·버전 정보), wails.json 버전 읽기, Makefile·NSIS·MSIX 스크립트
- [x] 4. 회귀 확인: go test, vitest, 실행(창 상태·종료 확인·단일 실행·알림·백업 대화상자)
- [x] 5. 모니터링 설계 확정 → 명세
- [x] 6. 모니터링 백엔드(SSH 채널 반복 읽기, /proc 해석, 주기, xlsx) + 시험
- [x] 7. 모니터 창(별도 창, 6칸, SVG 그래프, 툴팁, 토글, 본창 종료·신호 감시) + 시험
- [x] 8. 문구 10개 언어·명세·도움말·결정·CHANGELOG
- [x] 10. (사용자 추가 요청) 그래프 하나·글자색·자석 붙이기(D184): main_dock*.go(+test), main_monitor.go·main.go, monitor.list dock·monitor.dock 이벤트, MonitorWindow 배치 3가지, 명세 ui/monitor.md §3·ipc·도움말·D184·CHANGELOG
- [x] 11. (사용자 추가 요청) 디스크 용량 — 가장 찬 마운트 하나를 칸 머리에, 80% 주황·90% 빨강, 툴팁 전체(D186): probe.go df -P(약 1분마다), monitor.ts latestDisk·diskLevel, MonitorWindow 디스크 span, 문구 10개 언어, 명세 behavior/ui monitor.md, 도움말, 시험
- [x] 12. (사용자 추가 요청) OS 별 명령(D187): sh 반복문 안 uname 갈래(macOS iostat·sysctl·vm_stat, FreeBSD sysctl), sh 가 표본 없이 끝나면 Windows PowerShell(-EncodedCommand, WMI), df -Pk, 해석 확장, os_test.go(가짜 도구로 sh 갈래·이 PC PowerShell 실제 실행), 문구 10개 언어, 명세 behavior §2.1, 도움말
- [x] 13. 스토어 패키지 신원으로 v3 개발 빌드 시험(Invoke-CommandInDesktopPackage, 사용자 환경 변수로 임시 데이터 — 끝나고 지움): store=true·업데이트 확인 latest·알림 표시·단일 실행·첫 실행·로컬 터미널·모니터 창·닫기 확인 "종료/취소"·종료 저장 모두 OK. localStorage 3가지(도움말 정렬·크기, 스니펫 비율)는 origin 이 바뀌어 한 번 초기화됨
- [x] 14. 실서버(Rocky 9) 모니터링 확인: realserver_test.go — 메모리·디스크·CPU·간격·뒷정리 OK. 임시 키는 로컬에서 지웠고 서버 authorized_keys 줄은 사용자가 지움
- [x] 9. 검증·빌드 ✓ · 실서버(Rocky 9) ✓ · 스토어 패키지 신원 ✓ · 계획서·병합은 2026-12-03-commit-merge-v3-monitor.md

---

## Files touched

- v3 이전: `go.mod`·`go.sum`(wails v2 → v3.1.0), `main.go`(application.New·창·이벤트·닫기 훅·알림 지연 시작), `main_window.go`(창 API·대화상자), `instance.go`·`instance_windows.go`(+test)·`instance_other.go`(v3 이름 `-sim`, `WorkingDir`), 새 `devtools_debug.go`·`devtools_prod.go`(개발 빌드만 WebView2 디버그 포트)
- 화면: `frontend/src/ipc/backend.ts`(@wailsio/runtime, `main.App.*`, 이벤트 배열 펼치기), 새 `backend.v3.test.ts`, `package.json`(@wailsio/runtime 3.1.0)
- 빌드: 새 `tools/build.ps1`(화면 → 리소스 → go build, `-Dev`), `tools/installer.ps1`(makensis 직접), `tools/msix.ps1`, `.gitignore`(tmp-res, *.syso), `tools/notices/main.go`(npm 라이선스를 Go 모듈에서), `THIRD_PARTY_NOTICES.md`·`frontend/src/generated/third-party-notices.md`
- 모니터링: 새 `internal/monitor/`(probe·manager·xlsx·test), `internal/app/channels_monitor.go`(+test), `internal/sshconn/exec.go`(StartStream)·`keygen_test.go`(실제 SSH exec 통합 시험), `internal/app/ssh_app.go`, `app.go`·`channels_session.go`·`store.go`, 새 `main_monitor.go`, `main.go`
- 화면: 새 `state/monitor.ts`, `screens/MonitorWindow.tsx`(+test), `main.tsx`(?view=monitor), `App.tsx`(구독·heartbeat), `state/app.ts`(boot 재시도), `state/workspace.ts`(닫기 확인), `Shell.tsx`(위쪽 아이콘), `Panes.tsx`(와드 아이콘), `SettingsConnection.tsx`, `types.ts`·`defaults.ts`·`backend.ts`·`fakeBackend.ts`, `app.css`, 계약 고정 파일, 도움말 시험 2개, SettingsAbout 시험(v3)
- 문서: spec/behavior/monitor.md·ui/monitor.md(새), README·ipc·store·settings·panes·lifecycle·help, locales 10개(33키)·help ko/en, decisions D182·D183, CHANGELOG, CLAUDE.md, host-settings/05

---

## Notes / decisions

- v3 단일 실행의 Windows 알림은 메시지 전용 창을 FindWindow 로 찾아 실패 + 앞으로 가져올 권한 없음 → 우리 handOffToRunning 을 유지(이름만 v3: `wails-app-{id}-sim`).
- 이벤트: 백엔드는 값들을 언제나 배열 하나로 Emit → 프런트 eventArgs 로 펼침.
- 실제 앱 확인(개발 빌드 + CDP 9333 + 임시 DARITERM_DATA): 첫 실행·보관함 만들기·로컬 PowerShell 입력/출력·전송량·닫기 확인·종료 때 window.json/store.json 저장·위치 복원·단일 실행 OK.
- 닫기 확인 버튼이 매니페스트 없는 exe 에서는 예/아니요(MessageBox 대체). 운영 exe(매니페스트 포함)에서 "종료/취소" 인지는 수동 확인.
- exe 버전 정보 문자열이 FileVersionInfo 에 비어 보임 — v2 도 같은 winres 호출이라 이전 문제 아님.
- **실수**: installer.ps1 시험으로 build/dist/DariTerm-1.2.0-amd64-installer.exe(배포본 로컬 사본)를 v3 빌드로 덮어씀. 원본은 공개 릴리스 저장소·SHA256 은 docs/releases/1.2.0.md.

- 시험용 무인증 SSH 서버를 백그라운드로 띄우는 것은 권한 판단에서 거절됨 → 실서버 확인은 시험 서버로.
- 신호 감시 시험이 다른 서비스의 감시 고루틴 때문에 가끔 실패 → 시작할 때 시한 고정.

## Resume hint

- 자석 고침(사용자 "마그네틱 기능이 안되는데?"): 본창 위에 겹쳐 같은 가장자리에 맞춰 놓는 "안쪽" 붙이기 + 작업 영역에 자리가 모자라면 모니터 줄이기 → 본창 줄이기(fitDock). 사용자 상황(본창 150~1890, 화면 2560, 모니터 1016) 그대로 재현해 확인.
- 일반 자석 창(사용자 "일반적인 자석 창처럼"): WndProcInterceptor 로 WM_MOVING 에서 magnetSnap(끄는 도중 딱 붙음), 놓으면 그쪽 크기·배치. 붙었을 때도 6칸. 실제 마우스 흉내는 다른 창에 입력이 갈 수 있어 중단 — 사용자 확인 필요.
- 자석 확인: 실제 앱에서 창을 옮긴 뒤 WM_EXITSIZEMOVE 를 보내 놓기를 흉내 — 오른쪽(1393 에 틈 없이, 높이 같음)·아래(폭 같음)·따라가기·떼기 좌표로 확인. 실제 마우스 끌기는 사용자.
- 남은 것: 실서버 확인(kai-test-vm-02, 임시 키), 머지 여부 결정 뒤 계획서. 그 밖은 완료. v3 소스는 `C:\Users\nable\go\pkg\mod\github.com\wailsapp\wails\v3@v3.1.0`.

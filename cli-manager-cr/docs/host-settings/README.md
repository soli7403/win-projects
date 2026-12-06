# 호스트 설치·설정 기록 (cli-manager-cr)

이 PC(개발·빌드 PC)에 설치하거나 바꾼 것을 모두 적는다(공통 규칙 ../../../CLAUDE.md §8). 비밀값은 넣지 않는다.

| 번호 | 문서 | 내용 | 상태 |
|---|---|---|---|
| 01 | [01_installer-build.md](./01_installer-build.md) | Windows 설치 파일 빌드용 NSIS | 설치됨 |
| 02 | [02_license-signing-key.md](./02_license-signing-key.md) | 업무용 라이선스 서명 비밀키 위치(값은 기록하지 않음) | 생성됨 — 2026-11-14 이메일 백업 |
| 03 | [03_msix.md](./03_msix.md) | Microsoft Store 패키지(MSIX) 빌드 — Windows SDK·FFmpeg(기존), 시험 서명 인증서 | 인증서 생성됨 |
| 04 | [04_msstore-cli.md](./04_msstore-cli.md) | Microsoft Store Developer CLI(msstore) — 업데이트 자동 제출 | 설치됨, 보류(자격 증명 미설정 — D82) |
| 05 | [05_build-toolchain.md](./05_build-toolchain.md) | 빌드 도구 Go · Wails CLI · Node.js 버전과 의존성 올리는 법 | Go 1.27.4 · Wails v2.17.1 (2026-11-25) |
| 06 | [06_gcc-race.md](./06_gcc-race.md) | C 컴파일러 gcc — `go test -race` 용(앱 빌드에는 필요 없음) | 설치됨 16.2.0 (2026-11-27, 이 저장소의 주 PC 는 16.1.0 이 이미 있었음) |
| 07 | [07_claude-code-cli.md](./07_claude-code-cli.md) | Claude Code CLI(`claude`) — PowerShell·로컬 탭에서 직접 사용(앱 빌드에는 필요 없음) | 설치됨 2.1.334 (2026-12-03), 로그인은 사용자 |
| 08 | [08_jq-harness-hooks.md](./08_jq-harness-hooks.md) | jq — 저장소 Claude Code hook(명령 기록·결함 리뷰·설계 추적 알림)용(앱 빌드에는 필요 없음) | 설치됨 1.8.2 (2026-12-04) |
| 09 | [09_video-tts-key.md](./09_video-tts-key.md) | 사용법 영상 음성용 사용자 환경 변수 `GEMINI_API_KEY`(값은 기록하지 않음, 앱 빌드에는 필요 없음) | 설정됨 (2026-12-05) |
| 10 | [10_macos-dev.md](./10_macos-dev.md) | **맥(macOS) 개발·빌드 PC** — Node.js(Homebrew), Xcode 명령줄 도구, `tools/build-macos.sh` | Node.js 26.14.0 설치됨 (2026-12-05, 맥 PC) |

## 패키지 목록

| 관리자 | 패키지 | 버전 | 용도 | 문서 |
|---|---|---|---|---|
| winget | `NSIS.NSIS` | 3.13 | makensis (설치 파일 만들기 — `tools/installer.ps1` 이 직접 부른다, D182) | 01 |
| winget | `Microsoft.WindowsSDK.10.0.26100` | 10.0.26100.7705 | makeappx·signtool (MSIX 만들기·시험 서명). 이미 있었음 | 03 |
| winget (msstore) | `9P53PC5S0PHJ` (Microsoft Store Developer CLI) | 0.4.4 | `msstore publish` 로 스토어 업데이트 제출 | 04 |
| winget | `Gyan.FFmpeg` | 7.1.1 | 타일 아이콘 크기 변환. 이미 있었음 | 03 |
| winget | `GoLang.Go` | 1.27.4 | Go 빌드 도구(관리자 권한 MSI) | 05 |
| go install | `github.com/wailsapp/wails/v2/cmd/wails` | v2.17.1 | (2026-12-03 부터 쓰지 않음 — Wails v3 는 `tools/build.ps1`, D182) | 05 |
| winget | `BrechtSanders.WinLibs.POSIX.UCRT` | 16.2.0-14.0.0-r3 | MinGW-w64 gcc — `go test -race` 의 cgo | 06 |
| 설치 스크립트 | Claude Code (`https://claude.ai/install.ps1`) | 2.1.334 (자동 업데이트) | `claude` CLI | 07 |
| winget | `jqlang.jq` | 1.8.2 | Claude Code hook 의 JSON 읽기·쓰기 | 08 |
| brew (맥 PC) | `node` | 26.14.0 | 맥에서 화면 빌드·시험 (npm 11.21.3 포함) | 10 |
| npx (맥 PC) | Playwright WebKit `webkit-2388`·`ffmpeg-1013` | playwright-core 1.65.0 | WebKit 에서 화면 자동 확인(앱 빌드에는 필요 없음) | 10 |

## 스크립트

- [setup.ps1](./setup.ps1): 위 패키지를 없을 때만 설치한다(여러 번 실행해도 같다).
- [check.ps1](./check.ps1): 설치 상태를 점검한다.
- 맥 PC: [setup-macos.sh](./setup-macos.sh)(없을 때만 설치) · [check-macos.sh](./check-macos.sh)(점검) — 문서 10.

## 변경 이력

| 날짜 | 내용 |
|---|---|
| 2026-11-14 | NSIS 3.13 설치(winget), 설치 파일 빌드 도입 (D76) |
| 2026-11-14 | 라이선스 서명 키 쌍 생성(비밀키는 `%USERPROFILE%\.dariterm-signing\`, D78) |
| 2026-11-14 | Microsoft Store Developer CLI 0.4.4 설치(winget msstore 원본, D82). .NET 9 는 필요 없어 설치 안 함 |
| 2026-11-14 | MSIX 시험 서명 인증서 생성(`Cert:\CurrentUser\My`, "DariTerm MSIX test", D81) |
| 2026-11-25 | Go 1.26.2 → 1.27.4 (winget), Wails CLI v2.10.2 → v2.17.1 (go install), 빌드 도구 문서 05 추가 (D124-1) |
| 2026-11-27 | MinGW-w64 gcc 16.2.0 설치(winget WinLibs), `go test -race ./...` 가 돌게 됨 — 문서 06. 이 저장소의 주 PC(E:\work)에는 16.1.0-r4 가 이미 있어 설치하지 않고 기록·스크립트만 반영. `CGO_ENABLED` 기본값이 1 로 바뀜(앱 의존성에 cgo 없음, 배포 빌드 영향 없음) |
| 2026-12-03 | Claude Code CLI 2.1.334 설치(공식 설치 스크립트, 사용자 범위 `%USERPROFILE%\.local\bin`) — 문서 07. 앱 빌드와는 관계없음, 로그인은 사용자가 `claude` 를 실행해 직접 |
| 2026-12-04 | jq 1.8.2 설치(winget, 사용자 범위) — 문서 08. 하네스 최종판 적용의 선행 도구. 없어서 hook `cmdhist.sh`·`review-reminder.sh` 가 그동안 동작하지 않았음 |
| 2026-12-05 | 사용자 환경 변수 `GEMINI_API_KEY` 설정(사용자가 준 키, 값은 기록하지 않음) — 문서 09. 사용법 영상 내레이션용(D197) |
| 2026-12-05 | **맥 PC**: Node.js 26.14.0 설치(`brew install node`), `frontend/node_modules` 설치(npm ci) — 문서 10. 맥 지원 작업(D199~D206)의 화면 빌드·시험용. Xcode·Homebrew·Go 는 이미 있었음 |
| 2026-12-06 | **맥 PC**: Playwright WebKit 브라우저(322MB, `~/Library/Caches/ms-playwright`) 내려받음 — 문서 10. 맥 웹뷰 엔진에서 화면이 오류 없이 도는지 확인용 |
| 2026-12-06 | **맥 PC**: 사용자 지시로 설치된 `/Applications/DariTerm.app` 을 `build/bin` 새 빌드(자석 D208 등 포함)로 바꿈 — 문서 10 |

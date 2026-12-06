# 10. 맥(macOS) 개발·빌드 환경

- 기록일: 2026-12-05 (D199~D206, 계획서 [2026-12-05-1](../import-plans/2026-12-05-1-macos-support.md))
- 대상 PC: Apple Silicon 맥(arm64, macOS 27, 메모리 24GB). Windows 빌드 PC 의 01~09 와 따로 관리한다.

## 무엇을 설치했나

| 도구 | 버전 | 설치 방법 | 용도 | 비고 |
|---|---|---|---|---|
| Node.js (npm 포함) | 26.14.0 (npm 11.21.3) | `brew install node` | 화면 빌드(`npm run build`)·타입 검사·vitest | **2026-12-05 이번에 설치** |
| Go | 1.27.4 | `go.mod` 의 `go` 줄을 보고 Go 가 스스로 받음(툴체인 자동 다운로드) | 백엔드 빌드·시험 | 따로 설치하지 않았음 |
| Xcode 명령줄 도구 | Apple clang 21.0.0 | 이미 있었음(`/Applications/Xcode.app`) | cgo(맥 시스템 기능 연동)·`codesign`·`iconutil`·`sips` | 설치하지 않았음 |
| Homebrew | 7.0.19 | 이미 있었음 | 위 Node.js 설치 | 설치하지 않았음 |
| Playwright WebKit (+ ffmpeg) | webkit-2388 · ffmpeg-1013 (playwright-core 1.65.0) | `cd frontend && npx playwright-core install webkit` → `~/Library/Caches/ms-playwright` (322MB) | 맥 웹뷰와 같은 엔진(WebKit)에서 화면 빌드를 자동 확인 — 잠긴 화면에서도 됨 | **2026-12-06 설치**, 앱 빌드에는 필요 없음 |

비밀값은 없다. 앱 서명은 임시(ad-hoc) 서명이라 인증서·계정을 쓰지 않는다.

## 쓰는 법

```bash
cd cli-manager-cr
(cd frontend && npm ci)          # 처음 한 번 (node_modules)
bash tools/build-macos.sh        # = make app-mac → build/bin/DariTerm.app
bash tools/build-macos.sh --dev  # 개발 빌드 → build/bin/DariTerm-dev.app (묶음 식별자 com.dariterm.app.dev)
open build/bin/DariTerm.app      # 데이터 폴더: ~/Library/Application Support/DariTerm/data
```

- 맥 빌드는 **cgo 가 켜져 있어야 한다**(D200, 클립보드·잠금 감지·키체인이 맥 시스템 기능을 C 로 부른다). 스크립트가 `CGO_ENABLED=1` 을 넣는다.
- 링크할 때 `ld: warning: ... built for newer 'macOS' version` 경고가 나오지만 Wails 가 넣는 최소 버전(11.0)과 Go 의 최소 버전(13.0)이 달라서 생기는 것으로 동작에는 상관없다.
- 실제 키체인 시험: `DARITERM_KEYCHAIN_TEST=1 go test ./internal/vault -run DarwinKeychain` (시험용 항목 `DariTerm`/`os-unlock-key-test` 를 만들고 지운다). **화면이 잠겨 있으면 맥이 키체인 사용을 막아 -25308 로 실패한다**.

## 되돌리기

```bash
brew uninstall node
rm -rf ~/Library/Caches/ms-playwright
rm -rf cli-manager-cr/frontend/node_modules
```

## 스크립트

- [setup-macos.sh](./setup-macos.sh): 없을 때만 설치(여러 번 실행해도 같다).
- [check-macos.sh](./check-macos.sh): 설치 상태 점검.

## 설치된 앱 바꾸기 기록

- 2026-12-06: 사용자 지시로 `/Applications/DariTerm.app`(10:04 빌드, 자석 수정 전)을 끄고 `build/bin/DariTerm.app`(13:23 빌드, D208~D212 포함)으로 바꿈(`ditto`). 데이터 폴더(`~/Library/Application Support/DariTerm/data`)는 그대로. 옛 앱은 세션 임시 폴더에 옮겨 둠(되돌리려면 같은 방법으로 다시 넣는다).

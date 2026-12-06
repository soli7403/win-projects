# 2026-12-05-1 맥(macOS) 지원 — 빈 동작을 맥 구현으로 채우기

- 작성: 2026-12-05, 구현 세션(이 저장소 코드만 보고 씀)
- 요청: "안되거나 빈 동작인 것을 맥 전용으로 구현 → 맥용으로 수정하고 실행" (사용자)
- 결정: D199~D206 (docs/decisions.md)
- 앞선 결정: D5(1차 대상은 Windows, 맥 전용 기능은 후순위) — 이번 작업으로 맥을 **두 번째 대상**으로 올린다. Windows 동작은 바꾸지 않는다.

## 0. 현황 (분석 결과)

맥(Apple Silicon)에서 Go 빌드·실행은 되지만 아래가 빈 동작(자리표시자)이었다.

| # | 영역 | 지금 맥 동작 | 원인 파일 |
|---|---|---|---|
| 1 | 외부로 열기(링크·로그 폴더·SFTP 파일) | 리눅스 명령 `xdg-open` 을 불러 조용히 실패 (**버그, KI-024**) | `internal/app/channels_shell.go` |
| 2 | 클립보드(글자·파일 목록·그림) | 쓰기 오류, 읽기 항상 빈 값 | `internal/clipboard/clipboard_other.go` |
| 3 | 파일·폴더 선택 창 4종 | "지원 안 함" 오류 | `internal/dialog/dialog_other.go` |
| 4 | 로컬 터미널 | 항상 실패 | `internal/transport/local_other.go` |
| 5 | 단축키 | Ctrl 기준, ⌘ 키는 무시 | `frontend/src/lib/keys.ts`, `screens/TerminalView.tsx` |
| 6 | OS 계정으로 보관함 열기 | 쓸 수 없음 | `internal/vault/dpapi_other.go` |
| 7 | 자동 잠금(자리 비움·화면 잠금) | 감지 못 함 | `internal/app/lifecycle_other.go` |
| 8 | OS 알림 | 앱 묶음(.app) 없으면 실패 | `main.go` (Wails 알림은 묶음 식별자 필요) |
| 9 | 맥 빌드·묶음 | 없음 | `tools/build.ps1` 는 Windows 전용 |
| 10 | 계약 시험 `vault.status` | 맥에서 실패 (고정값이 Windows 응답) | `internal/app/contract_test.go` |

## 1. 원칙

- **Windows 동작은 그대로**. 맥 코드는 `_darwin.go` 파일(빌드 태그)로만 넣고, 공통 파일은 OS 분기가 꼭 필요한 곳만 고친다.
- 기존 `_other.go` 자리표시자는 `!windows && !darwin` (리눅스 등)으로 좁혀 남긴다.
- **맥 빌드는 cgo 를 쓴다**(D200): 맥 시스템 기능(NSPasteboard·IOKit·CoreGraphics·Security)을 C 연동으로 부른다. Windows 빌드는 지금처럼 `CGO_ENABLED=0`.
- 새 외부 라이브러리를 넣지 않는다(가상 터미널도 `golang.org/x/sys/unix` 로 직접).
- 데이터 형식: 보관함에 새 필드 `osWrappedMac` 하나만 더한다(기존 필드 의미 그대로, 다른 OS 는 무시).

## 2. 단계별 설계

### 2.1 외부로 열기 (D199, KI-024)
- `openWithShell`: `runtime.GOOS == "darwin"` 이면 `open <대상>`. Windows 갈래 그대로, 그 밖은 `xdg-open`.

### 2.2 클립보드 (D201)
- 새 파일 `internal/clipboard/clipboard_darwin.go` (cgo, AppKit `NSPasteboard`):
  - `ReadText`·`WriteText`: `NSPasteboardTypeString`.
  - `Files`: 파인더에서 복사한 파일 URL 목록(`readObjectsForClasses:[NSURL]` + 파일 URL 만) 중 실제로 있는 것.
  - `HasImage`·`ImagePNG`: PNG 가 있으면 그대로, TIFF 만 있으면 `NSBitmapImageRep` 로 PNG 변환. 없으면 `ErrNoImage`.
- `clipboard_other.go` 태그 → `!windows && !darwin`.

### 2.3 파일·폴더 선택 창 (D202)
- 새 파일 `internal/dialog/dialog_darwin.go`: Wails v3 대화상자(`application.Get().Dialog`)로 구현. Wails 가 맥 주 스레드로 넘겨 열고 결과를 기다린다(백업 대화상자와 같은 방식).
  - `OpenFiles`: 여러 파일. `ChooseDir`: 폴더만·새 폴더 허용 여부·시작 폴더. `OpenKeyFile`: 숨김 파일 보이기·시작 폴더(~/.ssh). `OpenFileOf`: `"설명|패턴|설명|패턴"` 필터를 짝지어 `AddFilter`.
  - 앱이 아직 없으면(시험 등) 기존 "지원 안 함" 오류.
- `dialog_other.go` 태그 → `!windows && !darwin`.

### 2.4 로컬 터미널 (D203)
- 새 파일 `internal/transport/local_darwin.go`: `/dev/ptmx` 를 열고 `TIOCPTYGRANT`·`TIOCPTYUNLK`·`TIOCPTYGNAME` 으로 짝 장치를 얻어 셸을 새 세션(`Setsid`·`Setctty`)으로 띄운다.
  - **로그인 셸로**: 터미널 앱 관례대로 `argv[0]` 을 `-zsh` 꼴로 줘 `/etc/zprofile`(PATH, Homebrew)을 읽게 한다 — 파인더에서 띄운 앱은 PATH 가 짧다.
  - 글자 설정이 하나도 없으면(`LANG`·`LC_ALL`·`LC_CTYPE`) `LC_CTYPE=UTF-8` 을 넣어 한글이 깨지지 않게.
  - `Resize`: `TIOCSWINSZ`. `Read`: 셸이 끝나 EIO/EOF 가 오면 종료 코드를 기다려 Windows 와 같은 문구(`be.shell.exited`/`exitedCode`).
  - `Close`: 프로세스 그룹에 SIGHUP → 짧게 기다린 뒤 SIGKILL, 장치 닫기. 여러 번 불러도 안전.
- `local_other.go` 태그 → `!windows && !darwin`.

### 2.5 ⌘ 키 (D204)
- `lib/keys.ts`: `IS_MAC`(userAgent 에 Mac). 맥에서는 **⌘ 를 앱 단축키의 Ctrl 로** 본다 — `comboOf` 는 ⌘ 를 `Ctrl+` 로, 진짜 Ctrl 이 끼면 빈 글자(셸로 보냄: Ctrl+C·Ctrl+K·Ctrl+R 등). 저장 형식(`Ctrl+…`)은 그대로라 동기화한 Windows 설정과 호환.
  - `comboText` 는 맥에서 `Ctrl`→`⌘`, `Alt`→`⌥`, `Shift`→`⇧` 로 보인다.
- `TerminalView.tsx`: 맥에서 ⌘C 복사(선택 있을 때), ⌘V 붙여넣기(기존 붙여넣기 흐름), ⌘⌥V 그림 붙여넣기, 링크 열기는 ⌘+클릭, 글자 크기는 ⌘+휠. 그 밖의 ⌘ 조합은 터미널로 보내지 않는다(메뉴의 ⌘Q·⌘W 등은 맥이 처리).
- 시험: `keys.test.ts` 에 맥 갈래.

### 2.6 보관함 — 키체인 (D205)
- 새 파일 `internal/vault/keychain_darwin.go` (cgo, Security 프레임워크): 키체인의 일반 암호 항목(서비스 `DariTerm`, 계정 `os-unlock-key`)에 **무작위 32바이트 감쌈 키**를 두고, 볼트 키를 AES-256-GCM 으로 감싸 `osWrappedMac` 에 base64 로 저장. 항목이 없으면 켤 때 만든다. 비밀값은 명령줄 인자로 넘기지 않는다(`security` 명령을 쓰지 않는 까닭).
- `vault`: OS 별 필드 접근을 OS 파일로(`osWrappedField`), `G_cszOsUnlockKind` 를 OS 파일로(`windows`/`macos`). 백업 가져오기·동기화 헤더에서 `osWrappedMac` 도 비운다.
- 화면: `osUnlockKind` 가 `macos` 면 문구 "macOS 키체인으로 열기" 등(새 문구 3개 × 10개 언어).
- 명세 `spec/data/vault.md` 에 필드 한 줄 추가.

### 2.7 자동 잠금 감지 (D206)
- 새 파일 `internal/app/lifecycle_darwin.go` (cgo): 자리 비움 = IOKit `IOHIDSystem` 의 `HIDIdleTime`(나노초→밀리초), 화면 잠금 = CoreGraphics `CGSessionCopyCurrentDictionary` 의 `CGSSessionScreenIsLocked`.
- `lifecycle_other.go` 태그 → `!windows && !darwin`.

### 2.8 알림 (D206 에 함께)
- `main.go` `Notify`: 맥에서 권한이 아직 없으면 한 번 권한을 요청(`RequestNotificationAuthorization`). Windows 갈래 그대로. 앱 묶음으로 실행할 때만 동작.

### 2.9 맥 빌드·앱 묶음 (D200)
- `tools/build-macos.sh` (= `make app-mac`): 화면 빌드(npm) → `go build`(cgo, production 태그) → `build/bin/DariTerm.app` (Info.plist: 이름·버전 `wails.json`, 묶음 식별자 `com.dariterm.app`, 아이콘 `build/appicon.png` → icns) → 임시 서명(ad-hoc, 이 맥에서만). `-Dev` 대신 `--dev`(개발 태그).
- 정식 서명·공증(Apple 개발자 계정)은 하지 않는다 — 사용자 결정 사항.

### 2.10 계약 시험
- `vault.status` 비교 전에 `osUnlockAvailable`·`osUnlockKind` 를 OS 기준 고정값으로 맞춘다(맥은 `macos`, 그 밖 Windows 가 아니면 키 없음).

## 3. 호스트 준비
- 이 맥에 Node.js 가 없다 → Homebrew 로 `node` 설치. `docs/host-settings/10_macos-dev.md` + `setup-macos.sh`(멱등) + `check-macos.sh` 기록.

## 4. 검증 (2026-12-06 결과)
- 맥: `go vet ./...` 깨끗, `go test -race ./...` 23개 패키지 모두 통과 (로컬 터미널 echo·`stty size`·종료 코드·읽는 중 닫기·두 번 닫기, 클립보드 한글 왕복, 대화상자 거르개, 잠금 감지).
- Windows 교차: `GOOS=windows CGO_ENABLED=0 go build ./... && go vet ./...` 통과. 리눅스 `internal/...` 교차 빌드 통과.
- 화면: `npx tsc --noEmit` 통과, vitest 77개 파일·581개 통과(맥 키 조합·기호·`macKeyText` 시험 추가).
- WebKit(맥 웹뷰 엔진, Playwright): 화면 빌드를 가짜 백엔드로 띄워 첫 실행(언어 → 사용 용도 → 비밀번호 → 복구 코드) → 본 화면, ⌘K 빠른 연결 열림, 진짜 Ctrl+K 는 무반응(셸로 감), 맥 기호 표기 확인, 스크립트 오류 0.
- 앱: `bash tools/build-macos.sh` → `build/bin/DariTerm.app`(18MB, arm64, 임시 서명) 실행, 창 생성 확인(데이터 폴더 `~/Library/Application Support/DariTerm/data`).
- **확인하지 못함**: 이 맥의 화면이 잠겨 있어(자리 비움) 실제 창 화면 캡처와 키체인 왕복(-25308, 맥이 잠긴 화면에서 키체인 사용을 막음)은 잠금을 푼 뒤 해야 한다 — `DARITERM_KEYCHAIN_TEST=1 go test ./internal/vault -run DarwinKeychain`.
- 결함 검토(code-defect-reviewer, 새 Go 파일 6개): 지적 반영(클립보드 직렬화·UTF-8·크기 상한, 키체인 호출을 잠금 밖으로·키 바이트 지우기·NULL 검사, pty `ForkLock`·끝난 셸에 신호 안 보냄·닫은 뒤 크기 바꾸기). 남은 1건은 KI-025.

## 5. 남는 것 (이번 범위 밖)
- 정식 서명·공증·배포 파일(dmg), 맥용 업데이트 안내, 도움말·설명서의 맥 표기·그림, ⌘Q 로 끌 때 "연결된 세션 있음" 확인.
- 인텔 맥(x86_64)·유니버설 빌드 — 지금은 Apple Silicon(arm64)만 만든다.
- KI-025(셸 종료 뒤 터미널을 쥔 자손이 남으면 종료 표시가 늦음).

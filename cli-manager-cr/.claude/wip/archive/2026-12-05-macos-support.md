# 맥(macOS) 지원 — 빈 동작을 맥 구현으로 채우고 앱으로 실행

**Status**: done
**Started**: 2026-12-05 09:40
**Last update**: 2026-12-06
**Active agent**: main
**Branch**: main

---

## Context

- 사용자 요청: "맥용으로 수정하고 실행해줘. 계획은 세운 후 실행. 파일 수정과 생성은 자동으로."
- 범위 / 결정사항: 계획서 [docs/import-plans/2026-12-05-1-macos-support.md](../../docs/import-plans/2026-12-05-1-macos-support.md), 결정 D199~D206. Windows 동작은 바꾸지 않는다.
- 영향 받는 모듈: internal/{app,clipboard,dialog,transport,vault}, main.go, frontend(keys·TerminalView·Lock·SettingsSecurity), locales, tools/build-macos.sh

---

## Plan

- [x] 0. 호스트 준비: Node.js 설치 + docs/host-settings/10 기록
- [x] 1. 외부로 열기 `open` (KI-024)
- [x] 2. 클립보드 맥 구현 (cgo NSPasteboard) + 시험
- [x] 3. 파일·폴더 선택 창 (Wails 대화상자)
- [x] 4. 로컬 터미널 (pty) + 시험
- [x] 5. 자동 잠금 감지 (IOKit·CoreGraphics)
- [x] 6. 보관함 키체인 + 화면 문구 10개 언어 + 명세 한 줄
- [x] 7. ⌘ 키 (keys.ts·TerminalView) + 화면 시험
- [x] 8. 알림 권한 요청 (main.go)
- [x] 9. 계약 시험 OS 별 고정값
- [x] 10. 맥 빌드 스크립트·앱 묶음 (tools/build-macos.sh, make app-mac)
- [x] 11. 검증: go build/vet/test (맥·Windows 교차), tsc, vitest
- [x] 12. 앱 실행 확인
- [x] 13. 문서: decisions D199~D206, known-issues KI-024, CLAUDE.md 빠른 명령, CHANGELOG

---

## Files touched

- `docs/import-plans/2026-12-05-1-macos-support.md` (created)
- `internal/app/channels_shell.go`, `internal/app/lifecycle_darwin.go`(+test, created), `internal/app/lifecycle_other.go`, `internal/app/contract_test.go`
- `internal/clipboard/clipboard_darwin.go`(+test, created), `clipboard_other.go`
- `internal/dialog/dialog_darwin.go`(+test, created), `dialog_other.go`
- `internal/transport/local_darwin.go`(+test, created), `local_other.go`
- `internal/vault/keychain_darwin.go`(+test, created), `types.go`, `backup.go`, `sync.go`, `vault.go`, `ops.go`, `dpapi_windows.go`, `dpapi_other.go`
- `main.go`, `locales/*.json`(10개)
- `frontend/src/lib/{keys.ts,keys.test.ts,shortcuts.ts}`, `frontend/src/i18n/index.ts`, `frontend/src/screens/{TerminalView,Lock,SettingsSecurity,Panes,QuickPalette}.tsx`
- `tools/build-macos.sh`(created), `Makefile`
- `docs/host-settings/{10_macos-dev.md,setup-macos.sh,check-macos.sh}`(created), `docs/host-settings/README.md`
- `docs/decisions.md`(D199~D206), `.claude/known-issues.md`(KI-024 resolved, KI-025 active), `spec/data/vault.md`, `CHANGELOG.md`, `CLAUDE.md`, `../CLAUDE.md`

---

## Notes / decisions

- [2026-12-05 09:40] 맥 빌드는 cgo 사용(D200). 기존 `_other.go` 는 `!windows && !darwin` 으로 좁힌다.

---

## Resume hint

- 완료. 남은 확인: 화면 잠금을 푼 뒤 창 화면·키체인 시험(계획서 §4). 커밋은 사용자 요청 시 성격별로.
- 주의사항: Windows 쪽은 `GOOS=windows go build ./... && GOOS=windows go vet ./...` 로 깨지지 않았는지 매번 확인.

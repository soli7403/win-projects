# 계획서 2026-12-03-1 적용 — Wails v3.1.0 이전 + 서버 모니터링

**Status**: done
**Started**: 2026-12-03
**Last update**: 2026-12-03
**Active agent**: main
**Branch**: main

---

## Context

- 사용자 요청: "2026-12-03-1-wails-v3-server-monitor.md 적용해서 wails 버전 업과 기능을 추가해줘."
- 범위: 계획서 부록 G 패치(94개 파일, 수정 67 + 새 27)를 §C.1 로 꺼내 `git apply`, §C.2 의존성, §C.3 검증
- 관련 문서: [docs/import-plans/2026-12-03-1-wails-v3-server-monitor.md](../../docs/import-plans/2026-12-03-1-wails-v3-server-monitor.md)

---

## Plan

- [x] 1. §C.0 전제 확인 (D180 있음·D182 없음·v2.17.1·internal/monitor 없음)
- [x] 2. §C.1 패치 꺼내기(SHA256 대조) + `git apply --check` + 적용
- [x] 3. §C.2 `go mod download`, `npm ci`
- [x] 4. §C.3 `go build`·`go vet`·`go test`, `tsc`·`npm test`(기대 75 파일 561개)
- [x] 5. `tools/build.ps1` 로 `build/bin/dariterm.exe` 빌드
- [x] 6. 결과 보고 (수동 확인 §F 는 사용자)

---

## Files touched

- (패치 94개 파일 — 계획서 §D 참고)
- `internal/monitor/manager.go` (modified — `Manager.durRetry` 필드, run 의 재시도 대기 3곳)
- `internal/app/channels_monitor.go` (modified — `watchHeartbeat(pState, durLimit)`)

---

## Notes / decisions

- [2026-12-03] 커밋·push 는 요청 없으므로 하지 않음
- [2026-12-03] 패치 SHA256 일치, `git apply` 결과 수정 67 + 새 27. tsc 오류 없음, vitest 75 파일 561개 통과
- [2026-12-03] 발견: 이 PC 는 gcc 가 있어 `go test -race` 를 돌렸더니 internal/monitor(TestManager* 3~4개)·internal/app(TestMonitorHeartbeatWatchdog)에서 DATA RACE — 앞 시험이 남긴 고루틴이 패키지 변수 `g_durRetry`·`g_durHeartbeatLimit` 를 읽는 동안 다음 시험이 값을 바꿈(원본 PC 는 gcc 가 없어 -race 를 못 돌림). 운영에서는 값이 바뀌지 않아 앱 동작 결함은 아님
- [2026-12-03] 수정: 값을 고루틴을 띄우는 쪽에서 읽음 — `NewManager` 가 `durRetry` 로 고정, `watchHeartbeat` 는 한계를 인자로. 동작 같음. 수정 뒤 `go test -race ./...` 전부 통과
- [2026-12-03] `tools/build.ps1` → build/bin/dariterm.exe (20,119,040 B) 성공

---

## Resume hint

- 완료. 남은 것은 계획서 §F 수동 확인(사용자)과 커밋(요청 시, 계획서 §E 처럼 성격별 4개 + race 수정)

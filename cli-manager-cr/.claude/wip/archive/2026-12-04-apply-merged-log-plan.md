# 2026-12-04-1 통합 로그 계획서 적용·시험

**Status**: done
**Started**: 2026-12-04
**Last update**: 2026-12-04
**Active agent**: main
**Branch**: main

---

## Context

- 사용자 요청: "오늘 update한 import-plans 아래 md파일 적용하고 테스트 해줘."
- 대상: [docs/import-plans/2026-12-04-1-merged-log.md](../../docs/import-plans/2026-12-04-1-merged-log.md) (D188~D191, 패치·그림이 부록 G 에)
- 범위: §C.1 꺼내기·적용 → §C.2 검증(go build/vet/test, tsc, vitest, tools/build.ps1)

---

## Plan

- [x] 1. §C.0 전제 확인 (D187 있음, D188 없음, internal/mergedlog 없음)
- [x] 2. §C.1 패치·그림 꺼내기 → SHA256 대조 → git apply
- [x] 3. go build / vet / test
- [x] 4. tsc / vitest (기대 77 파일 577 개)
- [x] 5. tools/build.ps1
- [x] 6. 결과 보고 (수동 확인 §F 는 사용자)

---

## Files touched

- (패치가 만드는 68개 텍스트 + 그림 2장)

---

## Resume hint

패치를 아직 적용하지 않았으면 §C.1 부터. 적용했으면 `git status --short` 로 확인 후 §C.2.

## Notes

- `channels_monitor.go` hunk 는 로컬 race 수정(fc9fd26, `watchHeartbeat(pState, durLimit)`)과 문맥이 달라 `--exclude` 로 빼고 손으로 같은 내용 반영 (race 수정 유지).
- tsc OK, vitest 77 파일 577 개 통과.
- go build/vet OK. `go test -race ./...` 첫 실행(vitest·빌드와 동시)에서 session `TestStartTrafficEmitsAndStops`·monitor `TestWindowsCommandValuesAndExit` 실패 → 한가할 때 다시 돌려 22 패키지 전부 통과, 전자 30회 반복 통과. KI-016 으로 기록(패치와 무관).
- tools/build.ps1 → build/bin/dariterm.exe 성공. 수동 확인(계획서 §F)은 사용자.

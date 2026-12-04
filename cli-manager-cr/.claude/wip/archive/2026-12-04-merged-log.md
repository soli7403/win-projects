# 통합 로그 창 (세션 출력 최대 4개를 한 창에 합쳐 보기) + 계획서 2026-12-04-1

**Status**: done
**Started**: 2026-12-04
**Last update**: 2026-12-04
**Active agent**: main
**Branch**: main (사용자: 브랜치 안 씀)

---

## Context

- 사용자 요청(2026-12-03~04 대화): 모니터링 창처럼 본창 위쪽 "통합 로그" 아이콘으로 빈 창을 띄우고, 세션 창 머리의 아이콘을 누르면 그 세션 출력이 통합 로그 창에 복사돼 섞여 보인다. 최대 4개. 창 위쪽에 모으는 세션 목록(✕ 누르면 즉시 빠짐, 세션 아이콘을 다시 눌러도 빠짐). 이름을 누르면 누른 것만 강조. 1200 TPS(최대 4×1200) 견뎌야 함. 자석 붙이기도 모니터 창처럼. "권장 제안대로 하고 계획서를 작성해줘."
- 결정 D188(통합 로그)·D189(보조 창 자석 공통화·같은 쪽 막기). 명세 spec/behavior/merged-log.md·spec/ui/merged-log.md.
- 계획서: docs/import-plans/2026-12-04-1-merged-log.md (기준 커밋 943aa6d). 뒤의 D190·D191 까지 합쳐 다시 만들었고 그림은 md 안에 base64(옆 폴더 없앰). (처음 판: 옆 폴더 img(도움말 screen.png 2장). 파일 비교는 별도 계획서(설계 미정).

---

## Plan

- [x] 1. 모니터 창 구현 파악 (main_monitor.go, main_dock*.go, MonitorWindow.tsx, state/monitor.ts, Panes/Shell, ipc)
- [x] 2. 명세 (spec/behavior/merged-log.md, spec/ui/merged-log.md, ipc.md, settings.md, panes.md, store.md, lifecycle.md, monitor.md §3, README)
- [x] 3. Go: internal/mergedlog(칸·줄 중계·처리 알림·건너뜀·파일로 계속 쓰기), channels_mergedlog.go, 보조 창 공통화(main_auxwin.go)·통합 로그 창(main_mergedlog.go)·같은 쪽 막기
- [x] 4. 프런트: state/mergedLog.ts(OutputLines 재사용 줄 만들기·150ms 묶음·down/up), lib/mergedLines.ts(보관소·필터·일시 정지), screens/MergedLogWindow.tsx, 아이콘 2곳, 설정 필드, fakeBackend
- [x] 5. 문구 10개 언어(화면 37키 + 백엔드 12키), 도움말 ko/en 주제 `merged-log` + 설정 요약, screen.png 다시 찍음
- [x] 6. 시험: go vet·go test ./... 통과(-race 는 gcc 없음), tsc, vitest 77개 파일 580개 통과(도움말 주제 수 31→32 시험 2개 고침) + 실제 앱 성능·자석
- [x] 7. decisions D188·D189, CHANGELOG, CLAUDE.md 인덱스
- [x] 8. 계획서 조립 + 기준 커밋 worktree 에 적용 시험
- [ ] 9. 성격별 커밋은 사용자 요청 시

---

## Files touched

- spec/behavior/merged-log.md, spec/ui/merged-log.md (created); spec/README.md, ipc.md, ui/settings.md, ui/panes.md, ui/monitor.md, data/store.md, behavior/lifecycle.md (modified)
- internal/mergedlog/{manager.go,recorder.go,manager_test.go} (created)
- internal/app/channels_mergedlog.go, channels_mergedlog_test.go (created); app.go, channels_session.go, channels_monitor.go(heartbeat) (modified)
- internal/store/store.go (mergedLogMaxLines), frontend/src/ipc/contract/store.get*.json (갱신)
- main_auxwin.go, main_mergedlog.go (created); main_monitor.go(얇게), main_dock.go·main_dock_windows.go·main_dock_other.go·main_dock_test.go(막힌 쪽), main.go
- frontend/src/state/mergedLog.ts, lib/mergedLines.ts(+test), screens/MergedLogWindow.tsx(+test) (created); App.tsx, main.tsx, ipc/backend.ts, ipc/types.ts, ipc/fakeBackend.ts, lib/defaults.ts, screens/Panes.tsx, Shell.tsx, SettingsConnection.tsx, styles/app.css (modified)
- locales/*.json(10), locales/help/{ko,en}.md, locales/help/img/{ko,en}/screen.png
- docs/decisions.md, CHANGELOG.md, CLAUDE.md

---

## Notes / decisions

- [2026-12-04] 줄 꺼내기는 xterm 버퍼 대신 출력 트리거의 OutputLines 재사용(숨은 탭 출력도 받음, alt screen·\r 처리 시험됨). 색은 버리고 키워드 강조로.
- [2026-12-04] 줄은 DispatchWailsEvent 로 통합 로그 창에만. ack 20묶음·대기열 64 넘으면 skip.
- [2026-12-04] 표시 줄 글은 백엔드가 be.mlog.mark.* 로 만든다(파일·창 같은 글). 키는 글자 그대로(i18n 키 시험이 소스에서 찾음).
- [2026-12-04] 실제 앱(dariterm-dev + CDP 9333 + 임시 DARITERM_DATA, 로컬 PowerShell 4개): 4×1200 목표 → 4379줄/초 받음, 본창 지연 p95 8ms(없을 때 5ms)·100fps, 로그 창 59MB / 4×5000 목표 → 17694줄/초, 본창 p95 8ms·최대 23ms, 로그 창 48MB(20만 줄), 번호 연속 빠짐 0.
- [2026-12-04] 실제 앱 자석: 모니터 오른쪽 붙음 → 통합 로그 오른쪽 놓으면 그대로 → 왼쪽 붙음(폭 그대로) → 본창 옮기면 둘 다 따라감.
- [2026-12-04] 실제 앱 화면에서 한글 이름 칸이 잘려(글자 수로 폭 계산) 표시 폭(textWidth, 한글·한자 2칸)으로 고침.
- [2026-12-04] 사용자 설명서(docs/manual)는 배포 때(dariterm-release) 함께 고친다 — 모니터링도 아직 안 들어가 있음.

---

## Resume hint

- 끝남. 커밋은 사용자 요청 시(성격별: feat(mergedlog)·feat(app)·docs).

# 통합 로그: 백엔드가 읽는 즉시 큐로 (본창·12ms 묶음을 거치지 않음) + 입력 에코 숨김 (계획서는 2026-12-04-1 에 합침)

**Status**: done (D190 + D191)
**Started**: 2026-12-04
**Last update**: 2026-12-04
**Active agent**: main
**Branch**: main

---

## Context

- 사용자 요청: "통합 로그를 위한 받는 모듈(queue)을 추가해서, 세션에서 로그를 받자마자 통합 로그가 설정되어 있으면 통합 로그로 데이터를 복사해서 보내고 나머지는 그대로 … 통합 로그는 받는 queue 에서 것만 화면에 … 사용자 입력은 안 보여 주고." → "서버에서 오는 대로 출력할 수 있으면 된다. 앱에서 출력 때문에 묶여서 뭉텡이로 한 세션씩 출력되는 것을 개선하기 위해서."
- 결정 D190·D191. 계획서: 처음 docs/import-plans/2026-12-04-2-merged-log-direct.md(기준 9b213ee)로 썼다가 사용자 "2개를 합쳐줘"로 2026-12-04-1-merged-log.md(기준 943aa6d) 하나로 합침.

---

## Plan

- [x] 1. 세션 출력·상태·입력 경로 확인 (internal/session, app.go)
- [x] 2. Go: splitter.go(+test), Manager.Feed/Input/SessionState·20ms 큐·flushLocked, session.Manager.SetOutputTap(+tap_test), app.go(TermInput·session.state), mlog.push 삭제
- [x] 3. 프런트: state/mergedLog.ts 줄 만들기 제거, 시험 3개 제거(Go 로), fakeBackend mlogFeed — vitest 77/577
- [x] 4. 명세(behavior 다시 씀·ipc·ui)·도움말 ko/en·결정 D190·CHANGELOG·CLAUDE.md
- [x] 5. 실제 앱: 순서(줄 단위 섞임 p50 1줄), 입력 에코(명령 줄 없음·결과만), 성능(4×5000 → 17628줄/초, 본창 p95 3ms), 메모리(45MB/20만 줄)
- [x] 6. 계획서 조립·자체 시험, build/bin/dariterm.exe 다시 빌드
- [ ] 7. 커밋은 요청 시

---

## Files touched

- internal/mergedlog/splitter.go·splitter_test.go (created), manager.go·manager_test.go (modified)
- internal/session/manager.go(SetOutputTap)·session.go(writeOutput 탭)·tap_test.go(created)
- internal/app/app.go(TermInput·session.state)·channels_mergedlog.go(탭 연결, mlog.push 삭제)·channels_mergedlog_test.go
- frontend/src/state/mergedLog.ts, screens/MergedLogWindow.test.tsx, ipc/fakeBackend.ts
- spec/behavior/merged-log.md, spec/ipc.md, spec/ui/merged-log.md, locales/help/{ko,en}.md, docs/decisions.md, CHANGELOG.md, CLAUDE.md

---

## Notes / decisions

- [2026-12-04] 확인한 실서버 로그의 1초 덩어리는 서버 tail -F 의 1초 확인 간격(덩어리 간격 p50 1000ms) — 앱 고침으로는 안 줄어 도움말에 `tail -F -s 0.1`.
- [2026-12-04] 처음엔 모든 입력을 에코 표시로 봤더니 탭 클릭(초점 알림 ESC[I/ESC[O)에도 로그 줄이 빠짐 → ESC 로 시작하는 입력은 무시.
- [2026-12-04] Windows 로컬 터미널은 크기가 바뀌면 ConPTY 가 화면을 다시 보내 한 화면 정도의 줄이 다시 나옴(번호가 뒤로 감) — SSH 는 없음, 한계로 명세에.
- [2026-12-04] (D191, 사용자 "개선할 수 있지 않나?") ConPTY 다시 그리기를 거름: 원문 `ESC[?25l ESC[H … ESC[K\r\n … ESC[?25h` — 커서 숨김 + 커서 옮김/화면 지우기 = 다시 그리기 구간, 최근 보낸 줄과 순서대로 맞춰 버림, 반쪽 줄 버림, 빈 줄 버림. 실제 앱 크기 변경 18번 → 다시 나옴 0·빠짐 0. 같은 계획서 -2 에 합침(splitter.go·manager.go·redraw_test.go).
- [2026-12-04] 통합 로그 창 216MB 로 보인 것은 시험용 가로채기 배열 때문 — 지우면 45MB, 비우기 뒤 13MB.

---

## Resume hint

- 끝남. 커밋은 사용자 요청 시(feat(mergedlog)·docs 로 나눔).

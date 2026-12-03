# 터미널에서 고른 글을 Claude 에게 묻기 (설치된 claude CLI 사용, D181)

**Status**: cancelled (롤백)
**Started**: 2026-12-03 09:20
**Last update**: 2026-12-03 10:00
**Active agent**: main
**Branch**: main

---

## Context

- 사용자 요청: "이 프로그램에서 어떻게 claude와 연동할 수 있나?" → 제안 2번(앱 기능 "Claude 에게 묻기") "2번으로 진행해줘."
- 방식: 이 PC 에 설치된 Claude Code CLI(`claude -p`, 구독 로그인)를 DariTerm 백엔드가 뒤에서 실행 — API 키·비용 없음. 도구 전부 끔(`--tools ""`), `--safe-mode`, 빈 작업 폴더, stream-json 으로 실시간 답.
- 흐름: 터미널 글 고름 → 우클릭 "Claude 에게 묻기" → 창(보낼 글 미리보기·비밀값 가림·질문) → 답 실시간 → 답 속 명령 줄 [창에 입력](확인 창, 자동 실행 없음).
- 설정에서 켜야 동작(기본 꺼짐). CLI 없음·로그인 안 됨·연결 시간 초과(VPN) 안내.
- 계획서: docs/import-plans/2026-12-03-1-ask-claude.md (기준: 2431d2b)

---

## Plan

- [x] 1. 코드 구조 파악(터미널 우클릭 메뉴, 설정, 이벤트 발행, 세션 입력, 확인 창)
- [x] 2. 백엔드 `internal/aiask` (CLI 찾기, 실행, stream-json 파싱, 취소) + 앱 채널 + 시험
- [x] 3. 프런트: 우클릭 메뉴, 묻기 창, 비밀값 가림, 명령 줄 [창에 입력], 설정 항목 + 시험
- [x] 4. 문구 10개 언어
- [x] 5. 명세·도움말·결정 D181·CHANGELOG·CLAUDE.md 인덱스
- [x] 6. 검증: go test, tsc, vitest, wails build, 실제 CLI 로 한 번
- [x] 7. 계획서 + 2431d2b worktree 적용 시험

---

## Files touched

- 계획서 §D 의 44개(수정 36 + 새 파일 8) — `internal/aiask/`, `internal/app/channels_ask*.go`, `frontend/src/lib/askClaude.ts`, `frontend/src/screens/AskClaudeDialog*.tsx`, `spec/behavior/ask-claude.md` 등
- 계획서 `docs/import-plans/2026-12-03-1-ask-claude.md` (패치 SHA256 7452f475…, 머리글 ✦ 버튼 추가 뒤 다시 만듦)
- (계획서 밖) `docs/host-settings/07_claude-code-cli.md`·README·setup.ps1·check.ps1 — 이 PC 의 CLI 설치 기록

---

## Notes / decisions

- 실제 CLI 2.1.334 로 TestRealClaude 통과(VPN 끔). Markdown 이 섞여 시스템 지시에 "평문" 추가.
- 화면은 vite + 가짜 백엔드 + Edge 로 메뉴·창·답·확인 창 확인. 실제 앱에서 끝까지는 사용자 확인(계획서 §F).
- 로그인 안 된 CLI 의 실제 오류 문구는 모름 — 분류는 추정, 아니면 "묻지 못했습니다" + 원문.

## Resume hint

- 완료 후 같은 날 **사용자 지시로 전부 롤백**: "오늘 수정사항은 롤백해줘. 생각보다 쓸 일이 없겠다. cli 로 claude 창에 붙여 넣기하고 물어보는 것이 더 낫겠다. 대화 유지도 되고." — 코드·명세·문구·결정 D181·계획서 2026-12-03-1 을 모두 되돌렸다(커밋 안 했던 것, 2431d2b 상태로). D181 번호는 쓰지 않은 것으로 본다. Claude CLI 설치와 docs/host-settings/07 은 남김(CLI 를 직접 쓰므로). 다시 만들 일이 있으면 이 기록의 Context·Notes 를 참고.

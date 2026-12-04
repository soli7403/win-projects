# go-harness-template 최종판(2026-12-04) 적용

**Status**: done
**Started**: 2026-12-04
**Last update**: 2026-12-04
**Active agent**: main
**Branch**: main

---

## Context

- 사용자 요청: "go-harness-template-additions.md과 go-harness-template-update.md 설정을 이 프로젝트에 적용해줘."
- update.md 가 additions 를 흡수한 최종판 → update.md 기준. 0.2 점검: 1·3·6·8·9·10절은 이미 적용됨.
- 남은 것: §2.0 최상위 제약, §8 시험·검증 항목, §12 설계 추적(도구·hook·에이전트·규칙 문서). 선행 도구 jq 없음(기존 hook 도 동작 안 하던 상태).
- 해당 없음으로 정함(D192): §11 logx(데스크톱 앱), §5 Edit/Write ask(자동 허용 규칙과 충돌), §12.4 첫 영역(clean-room spec/ 과 관계 정리 필요).

---

## Plan

- [x] 1. jq 설치 + cli-manager-cr/docs/host-settings 기록(08, README, setup.ps1, check.ps1)
- [x] 2. §2.0 최상위 제약 → 루트 CLAUDE.md, §8 문구 정리
- [x] 3. §8 시험·검증 → docs/12_engineering-rules.md
- [x] 4. §12 파일 꺼내기(docs/design-trace.md, agent, hook, tools/spec/*.py) + hook 등록(루트·cli-manager-cr settings) + CLAUDE.md 표
- [x] 5. D192 결정 기록
- [x] 6. §13 확인(bash -n, py_compile, spec_trace, hook 시험, settings JSON) + 문서 2개를 docs/harness/ 로 이동

---

## Files touched

---

## Resume hint

Plan 의 첫 `[ ]` 부터. 0.2 점검 스크립트는 update.md §0.2.
- `.claude/settings.json`, `cli-manager-cr/.claude/settings.json` (spec-reminder hook 등록)
- `.claude/hooks/spec-reminder.sh`, `.claude/tools/spec/*.py`(Windows 수정), `.claude/tools/README.md`, `.claude/agents/design-doc-verifier.md`
- `CLAUDE.md`(최상위 제약·§0 표·§8), `docs/12_engineering-rules.md`, `docs/design-trace.md`, `docs/harness/`(문서 2개 이동 + README), `.gitattributes`
- `cli-manager-cr/docs/host-settings/{08_jq-harness-hooks.md,README.md,setup.ps1,check.ps1}`, `cli-manager-cr/docs/decisions.md` D192

## Notes

- 부록 스크립트 원본은 Windows 에서 hook 알림이 나오지 않았다(경로 `\`·드라이브 대소문자·cp949 출력·`C:` 콜론) — 임시 저장소(스크래치)로 재현 후 수정, 코드·설계문서·마커 위치 위반·--changed·--strict 모두 확인.
- jq 는 설치 전 떠 있던 Claude Code 에는 PATH 가 반영되지 않음 → 새 세션부터 hook 동작. cmdhist 가 동작하기 시작하므로 루트 docs/commands-history.md 가 기록되기 시작한다.

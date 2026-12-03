# Wails v3·서버 모니터링 — 성격별 커밋, 계획서, main 병합, 브랜치 지우기

**Status**: done
**Started**: 2026-12-03 15:10
**Last update**: 2026-12-03 15:30
**Active agent**: main
**Branch**: feat/wails-v3-monitor → main (병합 뒤 지움)

---

## Context

- 사용자 요청: "성격별로 나누어 커밋하고 커밋하면서 import-plans 에 최대한 상세하게 적어줘. 커밋이 완료되면 메인에 merge 하고... brand(브랜치)는 사용하지 않을 것이다. 완료 후 오늘 만들어진 import-plans 의 md 만 공유한다." + "공유하는 md 파일은 모든 것이 다 들어 있어야 한다. 그렇지 않으면 앱의 동작이 어긋난다."
- 범위: 2026-12-03 작업 전부(D182 v3 이전, D183~D187 모니터링). 기준은 main 2431d2b(= git 사본 계획서 1~7 적용 상태).
- 계획서는 md 하나만 공유되므로 2431d2b 이후 main 에 들어간 모든 파일(코드·문서·문구·시험·작업 기록)을 패치로 담는다 — 바이너리 변경 없음. 빌드 템플릿(build/windows/*)은 git 에 있고 바뀌지 않았으며, 무시되는 build/windows/installer/{resources,tmp} 는 installer.ps1 이 매번 만든다.
- `docs/import-plans/2026-12-02-7-remote-os-info.zip` 은 이 작업과 무관한 미추적 파일 — 커밋하지 않았다.

---

## Plan

- [x] 1. 병합 뒤 상태에 맞게 문서 고치기(브랜치 언급, `wails build` → `tools/build.ps1`, CHANGELOG, host-settings, Makefile app 대상, D182 에 스토어 패키지 신원 확인)
- [x] 2. 커밋 c4e1b7d feat(monitor): internal/monitor + sshconn StartStream
- [x] 3. 커밋 89f98e1 feat(app): Wails v3 이전 + 모니터 창·자석·와드 아이콘
- [x] 4. 커밋 7137ef9 build: tools/build.ps1·installer·msix·notices·.gitignore·고지·Makefile
- [x] 5. 커밋 573c127 docs: spec·decisions·help·CHANGELOG·CLAUDE.md·host-settings·WIP
- [x] 6. 계획서 2026-12-03-1 (2431d2b 사본에 계획서만으로 적용 → 내용 같음, go vet/build/test·tsc·vitest 561 통과) → 커밋 97287d9
- [x] 7. main 에 --no-ff 병합 51128ff(처음 기본 영어 메시지로 들어가 한글로 고침), 브랜치 지움. 병합이 94개 파일을 CRLF 로 써 계약 시험이 깨져 → 지우고 `git -c core.autocrlf=false checkout`. 전체 검증 OK(go test 전 패키지, tsc, vitest 75/561, tools/build.ps1)
- [x] 8. 사용자 "모든 것이 다 들어 있어야" → 작업 기록(.claude/wip)까지 계획서 패치에 넣어 다시 만들고 다시 적용 시험 → 커밋
- [x] 9. 메모리(빌드 방법·CRLF·git 사본 순서) 갱신

---

## Files touched

- 2431d2b..main 의 모든 파일 — 계획서 docs/import-plans/2026-12-03-1-wails-v3-server-monitor.md 부록 G 참고

---

## Resume hint

- 완료. git 쪽 적용 순서 2026-12-02-1 → … → 7 → 2026-12-03-1.

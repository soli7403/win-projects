# <Task title — 한 줄 요약>

**Status**: in-progress
**Started**: YYYY-MM-DD HH:MM
**Last update**: YYYY-MM-DD HH:MM
**Active agent**: <agent name or `main`>
**Branch**: <git branch or `-`>

---

## Context

<2~3문장으로 작성>
- 사용자 요청: ...
- 범위 / 결정사항: ...
- 관련 문서: [docs/0X_xxx.md](../../docs/0X_xxx.md)
- 영향 받는 모듈/바이너리: ...

---

## Plan

- [ ] 1. <첫 단계 — 보통 docs 확인 / 코드 grep>
- [ ] 2. <두 번째 단계>
- [ ] 3. <세 번째 단계>
- [ ] 4. <빌드 / 검증 단계>
- [ ] 5. <테스트 단계>
- [ ] 6. 독립 red team 검증(독립 worker 를 새로 만들어 영역별로 — 제품 코드는 고치지 않고 임시 시험·코드 읽기) → 나온 문제 수정 → 다시 확인 (기능 작업이면 항상, ../CLAUDE.md §8)
- [ ] 7. <문서·계획서 마무리>

체크 마크 의미:
- `[ ]` 미시작
- `[~]` 진행 중 (paused 시 `(paused: 사유)` 추가)
- `[x]` 완료

---

## Files touched

<수정/생성 시마다 추가>
- `path/to/file.go` (modified, line XX 부근)
- `path/to/other.sql` (created)

---

## Notes / decisions

<timestamp와 함께 기록>
- [YYYY-MM-DD HH:MM] 결정사항: ...
- [YYYY-MM-DD HH:MM] 발견: ...
- [YYYY-MM-DD HH:MM] 블로커: ...

---

## Resume hint

<세션이 끊겼을 때 다음 세션이 즉시 이어갈 수 있도록 1~2문장으로>
- 다음 단계: ...
- 주의사항: ...
- 사용자 확인 필요: ...

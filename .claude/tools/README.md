# tools/ — skill 보조 스크립트 보관소

`.claude/skills/` 의 절차가 호출하는 실행 스크립트(주로 Python/bash)를 여기에 둔다.

- skill 은 "무엇을 왜 어떻게" 하는 절차(문서), tools 는 "실제 스캔/변환"을 하는 실행부.
- 예: `find_unguarded_log.py`, `audit_naming.py` 등 코드베이스 전체 스캔 스크립트.
- 스크립트는 프로젝트 루트 기준 상대 경로로 동작하도록 작성 (`.claude/tools/foo.py <path>`).

## 들어 있는 것

| 파일 | 역할 |
|---|---|
| `spec/spec_trace.py` | 설계 추적 검사 — `<project>/docs/design/*.md` 요구사항 ID ↔ 코드·시험 머리 마커 `SPEC:` 양방향 확인(W1~W8), `--changed`(바뀐 파일에 걸린 ID), `--file`(hook 용), `--strict`(경고 있으면 종료 코드 1). 규칙 [docs/design-trace.md](../../docs/design-trace.md) |
| `spec/check_design_marker_placement.py` | Go 파일의 마커가 빌드를 깨는 자리(cgo preamble·`//go:build` 직후 등, M1~M6)에 있는지 검사 |

두 스크립트는 go-harness-template 최종판(2026-12-04) 부록 A 에서 꺼낸 것에 Windows 수정을 더했다(D192): 상대 경로를 `/` 로, 드라이브 글자 대소문자 무시, 출력 UTF-8 고정, 검사기 결과의 `C:` 콜론 처리.

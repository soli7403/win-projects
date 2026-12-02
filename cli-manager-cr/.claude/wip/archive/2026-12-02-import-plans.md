# 2026-12-02 import-plans 7건 적용

**Status**: done
**Started**: 2026-12-02
**Last update**: 2026-12-02
**Active agent**: main
**Branch**: main

---

## Context

- 사용자 요청: "오늘 올라간 import-plans의 md 파일을 순서대로 적용해줘."
- 범위: docs/import-plans/2026-12-02-1~7 (D167~D180, KI-013·KI-014)
- 각 계획서 §C 의 꺼내기 스크립트 + 편집, 검증은 계획서 §C.2

---

## Plan

- [x] 1. 2026-12-02-1 도움말 원본 글·제목 스타일 (D167)
- [x] 2. 2026-12-02-2 SSH 키·계정 묶음 (D168~D173, KI-014 등록)
- [x] 3. 2026-12-02-3 단일 실행 (D174, KI-014)
- [x] 4. 2026-12-02-4 클립보드 열기 재시도 (D175, KI-013)
- [x] 5. 2026-12-02-5 SFTP 이어 보내기·취소 (D176)
- [x] 6. 2026-12-02-6 키 로그인 실패 까닭 (D177)
- [x] 7. 2026-12-02-7 서버 OS 표시 (D178·D180)
- [x] 8. 전체 검증 (go build, go test -race, tsc, vitest, wails build)

---

## Files touched

- 각 계획서 §B·§D 와 부록 패치에 적힌 파일 그대로 (git status 참고)
- `locales/help/img/{ko,en}/screen.png` — 계획서 -7 의 그림 폴더가 없어 `npm run help:capture -- --only screen` 으로 다시 찍음

---

## Notes / decisions

- [2026-12-02] 7건 모두 패치 해시 일치, git apply --check 통과 후 적용. vitest 520→533→539→541→548 (각 계획서 기대치와 같음). go test -race ./... 전체 통과, 클립보드 -count=100 통과, wails build 성공
- [2026-12-02] go test 중 "file being used by another process"(test exe 잠금)로 두 번 빌드 실패 — 단독 재실행·전체 재실행에서 통과, 코드 문제 아님

---

## Resume hint

- 끝남. 남은 것은 각 계획서 §F/§G 의 앱 수동 확인(사용자)

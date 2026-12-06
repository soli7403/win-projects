# 맥 화면(UI) 전체 점검

**Status**: done
**Started**: 2026-12-06
**Last update**: 2026-12-06
**Active agent**: main
**Branch**: main

---

## Context

- 사용자 요청: "다른 ui적인 문제가 없나 모두 살펴봐줘." (직전: 보조 창 자석 KI-026·D208 수정)
- 사용 중인 /Applications/DariTerm.app 은 건드리지 않는다. 확인은 build/bin 앱 + 임시 데이터 폴더(DARITERM_DATA) 또는 WebKit 가짜 백엔드.

---

## Plan

- [x] 1. 맥 고유: 앱 메뉴(편집 ⌘C/⌘V/⌘A·⌘Q·⌘W), 창 틀·제목 막대, 최소 크기, 보조 창
- [x] 2. 화면 코드의 Windows 전제(글꼴·경로·키·문구) grep
- [x] 3. WebKit 가짜 백엔드로 화면별 캡처·확인
- [x] 4. 실제 앱 창 캡처 — 화면 기록 권한이 없어 못 함(`could not create image from display`). build/bin 앱은 다시 빌드·실행 확인, 창 확인은 사용자
- [x] 5. 고칠 것 수정·시험·문서(D209, CHANGELOG) — tsc·vitest 588 통과, build/bin 앱 다시 빌드
- [x] 6. 맥용 도움말(D210) + 맥 PATH 보충(D211, KI-027) — vitest 598 통과, 결함 검토 문제 없음
- [x] 7. 맥용 사용 설명서(D212) — DariTerm-user-manual-macos.{ko,en}.{html,pdf}, 맥 그림 20장, user-guide 맥 부록, 가져오기 안내 칸 쪼개짐·설명서 링크 오인 고침

---

## Files touched

- main_dialog.go(new), main_menu_darwin.go(new), main_menu_other.go(new), main.go(ShouldQuit·메뉴), main_window.go(beforeClose·quitIfNothingToAsk), main_monitor.go(confirmStop)
- docs/decisions.md(D209), CHANGELOG.md(맥 절 고침)
- frontend: QuickPalette(⇧Enter), lib/shortcuts.ts, i18n/index.ts(@mac), locales/*.json(@mac 14개), styles/app.css(viewport 배경), lib/fonts.ts(+test, new), lib/keys.ts(isDeleteKey·deleteKeyText)+test, TerminalView, MergedLogWindow, Sidebar, SftpList, styles/tokens.css

---

## Resume hint

- 끝(D209~D212, KI-027). 남은 것은 사용자 몫: 실제 맥 앱 창 확인, 릴리스 초안의 맥 zip 교체, Windows PC 에서 Windows 설명서 PDF·fig7 다시 만들기, 커밋.

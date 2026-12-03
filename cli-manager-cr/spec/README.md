# 명세 인덱스 (구현자의 유일한 기준)

> **화면 문구 용어 (D60, 2026-11-13 / D67, 2026-11-14: "보관함" → 앱 잠금 용어 — 잠금 해제됨·앱 잠김·앱 잠그기·암호화해 저장 / D68, 2026-11-14: 마스터 비밀번호 → 앱 잠금 비밀번호)**: 화면에 보이는 문구는 [../docs/wording-proposal.md](../docs/wording-proposal.md) 의 용어로 바뀌었다(볼트→보관함, 스니펫→명령 모음, 동시 입력→일괄 입력, 칸·패널→창, 분할→나누기 등). 각 문서의 따옴표 안 문구는 바뀐 말이고, 설명 문장의 개념어(칸·분할 등)는 같은 뜻으로 읽는다.

> 작성자: 명세 작성자 / 구현자는 이 폴더 밖의 기존 코드를 보지 않는다 ([../CLAUDE.md](../CLAUDE.md) clean-room 규칙).
> 문서 상태: `todo` 아직 없음 · `draft` 작성 중 · `ready` 구현 가능 · `verified` 대조 완료.

## 문서 목록

| 문서 | 내용 | 상태 |
|---|---|---|
| 00-overview.md | 제품 범위, 용어, 지원 프로토콜, 비목표 | ready |
| ipc.md | 프런트↔백엔드 채널·요청/응답·이벤트 계약 | ready |
| data/store.md | 서버·폴더·스니펫·설정·레이아웃 저장 형식과 기본값 | ready |
| data/vault.md | 볼트 형식, 암호 매개변수, 잠금 해제·복구·변경 절차 | ready |
| data/sync-backup.md | git 동기화 파일 형식, 백업 내보내기·가져오기 | ready |
| ui/tokens.md | 색상(라이트/다크), 간격, 글꼴, 크기, 애니메이션 수치 | ready |
| ui/shell.md | 제목 표시줄·탭 막대·사이드바·작업 영역·우측 패널·상태 표시줄 배치와 동작 | ready |
| ui/panes.md | 분할·확대·빈 칸·드래그 이동·동시 입력·세션 상태 표시 | ready |
| ui/sidebar.md | 서버/폴더 트리, 검색, 컨텍스트 메뉴, 드래그 정렬 | ready |
| ui/dialogs.md | 공통 모달·메뉴, 빠른 접속, 위치 선택, 인증 요청, 가져오기 화면, 동기화 패널 | ready |
| ui/host-editor.md | 서버 편집·폴더 편집 대화상자 | ready |
| import.md | PuTTY·ssh config·AWS 읽기 규칙, 적용 규칙 | ready |
| ui/settings.md | 설정 화면의 모든 항목·기본값·문구·정보/단축키 | ready |
| ui/help.md | 도움말 창: 여는 곳·검색·목록 순서·본문 형식·질문 카드·그림·크기 조절 (2026-11-27, D155~D159) | ready |
| ui/lock.md | 잠금 화면, 최초 설정, 복구 코드 흐름 | ready |
| ui/sftp-snippets.md | 우측 패널의 SFTP 탐색기, 미리보기, 전송 상태, 스니펫 | ready |
| behavior/file-panel.md | 로컬 터미널 파일 탐색, 탭 간 끌어 놓기 복사(서버↔서버는 임시 폴더 경유), 창 맨 아래 복사 작업 목록 | ready |
| behavior/shortcuts.md | 전체 단축키와 조건 (비활성 상황 포함) | ready |
| behavior/terminal.md | 붙여넣기·복사·검색·글꼴 확대·위험 명령 가드·자동 재접속·벨·로그 | ready |
| behavior/session.md | 접속 수명주기, 재접속, 세션 유지(tmux), 점프 호스트, 포워딩 | ready |
| behavior/zmodem.md | ZMODEM 파일 전송(서버의 sz·rz): 시작 감지, 받기·보내기, 진행 표시, 취소, 한도 (D114) | ready |
| behavior/ssh-keys.md | SSH 키 만들기(Ed25519·RSA)·공개 키 보기·열린 연결로 서버 authorized_keys 에 등록 (2026-11-28, D162) | ready |
| behavior/monitor.md | 서버 모니터링: SSH 별개 exec 채널의 셸 반복문으로 CPU·메모리를 주기(1~60초)마다 읽기, 최대 6대, 1시간 보관, 상태·다시 시도, 모니터 창과 본창(신호 감시), Excel 내보내기 (2026-12-03, D183) | ready |
| ui/monitor.md | 본창의 모니터 아이콘(위쪽·창 머리글)·닫기 확인과 별도 모니터 창(6칸 꺾은선·툴팁) (2026-12-03, D183) | ready |
| behavior/serial-tools.md | 시리얼 칸의 HEX 보기·HEX 보내기·XMODEM(체크섬·CRC·1K) 보내기·받기 (2026-11-28, D163·D164) | ready |
| behavior/license.md | 사용 용도(개인/업무 30일 평가), 회사 PC 안내, 시작 알림, 업무용 라이선스 키 형식·확인 (D78) | ready |
| behavior/i18n.md | 10개 언어, 첫 실행 언어 선택, OS 언어 맞추기, 언어 파일(locales/*.json), 즉시 바꾸기 (D75) | ready |
| behavior/lifecycle.md | 시작 순서, 자동 잠금, 레이아웃 복원, 첫 실행 가져오기 제안, 업데이트 확인 | ready |
| protocols.md | SSH/SFTP/텔넷/시리얼/로컬 PTY 의 사용자 관찰 동작과 한도 | ready |
| acceptance/ | 화면별 수용 시나리오(조건 → 기대 결과) — 01~04 파일 | ready |

## 작성 완료 기준 (명세 단계 종료 조건)

- [ ] 모든 문서가 `ready` 이고 코드 표현이 없다 ([../docs/clean-room-protocol.md](../docs/clean-room-protocol.md) §2)
- [x] 화면마다 스크린샷 기준 배치·수치가 기록되었다 (스크린샷은 `spec/ui/shots/`, 주요 화면 23장)
- [ ] 수용 시나리오가 화면별로 최소 5개 이상
- [ ] `QUESTIONS.md` 에 미답변 질문이 없다

## 알려진 공백 (명세 작성자가 아직 확인하지 못한 것 — 구현자는 추측하지 말고 QUESTIONS.md 에 적는다)

- **화면 스크린샷**: 기준 화면 23장을 `spec/ui/shots/` 에 찍었다(가짜 데이터, 터미널 본문 비어 있음). 주요 치수 15종은 측정으로 명세와 일치함을 확인했다. **남은 것**: 실제 SSH 출력이 있는 화면, 한글 입력, 호버·드래그 같은 동적 상태, 라이트 테마의 나머지 화면은 구현 후 나란히 비교한다.
- ~~Windows 클립보드 세부~~ → 해결(protocols.md §3 클립보드).
- ~~SSH 에이전트 세부~~ → 해결(protocols.md §2.2: Windows 는 OpenSSH 파이프만).
- ~~tmux 감지~~ → 해결(behavior/session.md §7.1).
- **저장 데이터 접근 도우미**: 서버 접속 시각 갱신 외 저장 데이터 일부 변경 동작(예: 서버 일부 필드 갱신)의 세부.
- **아이콘 대응표**: 화면별 아이콘은 이름으로만 적었다(폴더, 새로고침 등). 같은 의미면 범용 아이콘 세트의 어느 것이든 된다.
- **UI 문구 원문**: 화면에 보이는 문구를 그대로 적었다. 법적 검토 항목(docs/clean-room-protocol.md §4)에 포함.

## 현재 상태 요약 (2026-11-10)

- 문서는 `ready`(2026-11-11): 구현자 에이전트 6명이 `spec/` 만으로 백엔드·프런트를 구현해 실제 앱에서 통합 점검을 마쳤고, 구현 중 올라온 질문 26건은 모두 본문에 반영해 닫았다. **남은 것**: 코드 표현 혼입 샘플 정독, 배포 전 법적 확인(UI 문구 원문·알고리즘 설명 수준·LICENSE).
- 코드 표현 혼입 1차 점검: 코드 조각·원본 채널 이름·내부 식별자 검색 결과 없음(데이터 파일 이름만 언급).

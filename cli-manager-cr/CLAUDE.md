# cli-manager-cr (제품명 `DariTerm`, 옛 임시 이름 TermGo) — clean-room 재작성 프로젝트

> 공통 규칙(WIP, Known Issues, Fix Protocol, 커밋, 코딩 표준)은 [../CLAUDE.md](../CLAUDE.md).
> 이 프로젝트는 기존 `cli-manager`(BrightTerm v1.1.0 이식물)와 **코드를 공유하지 않는** 독자 구현이다.

> **📌 작업 위치 (사용자 지시, 2026-11-12, 결정 D54)**: 앞으로 **소스 수정과 빌드는 무조건 이 폴더(`cli-manager-cr`)에서** 한다. `cli-manager` 는 고치지 않는다. 실행 파일은 `build/bin/dariterm.exe` (`tools/build.ps1` — Wails v3, D182. 2026-12-03 부터 `wails build` 는 쓰지 않는다). 원본을 읽은 세션이 이 지시로 구현하는 경우는 [docs/clean-room-log.md](./docs/clean-room-log.md) 에 남긴다.

## ⛔ Clean-room 규칙 (이 폴더에서 일하는 모든 세션·에이전트에 적용, 최우선)

목적: 라이선스·소유권 정리. 구현자가 원본 코드의 표현을 보지 않은 채 **명세(`spec/`)만 보고** 구현한다.

**구현자(이 폴더에서 시작한 세션)는 다음을 열람·검색·복사·참조하지 않는다.**
- `../cli-manager/**` 전체 (코드, `third_party/`, `docs/porting-brief.md`, 빌드 산출물 `frontend/dist`, `build/bin` 포함). **이 폴더는 2026-11-13 삭제됐다(D65). git 이력에서 열람·복원(`git show`·`git checkout` 등)하는 것도 같은 금지 대상이다.**
- BrightTerm 저장소(`Yeosup/BrightTerm`)의 **모든 태그·브랜치** (v1.1.0 포함)
- `spec/` 에 없는 내용을 기존 코드에서 "확인"하는 행위 — 명세가 모호하면 **추측하지 말고** `spec/QUESTIONS.md` 에 질문을 적고 멈춘다. 답은 명세 작성자가 `spec/` 에 반영한다.

**허용**: `spec/**`, 이 폴더의 코드, 공개 라이브러리 문서(xterm.js, Go 표준·x/crypto, Wails 등), 공통 규칙 `../CLAUDE.md`·`../docs/`.

**명세 작성자(기존 코드를 읽은 사람/세션)는**
- `spec/` 에 **동작·데이터 형식·수치·문구**만 쓴다. 코드 조각, 함수·변수·CSS 클래스·파일 구조 이름, 알고리즘의 구현 표현을 옮겨 적지 않는다.
- 구현 세션을 겸하지 않는다. (이미 원본을 읽었으므로 이 폴더의 코드를 쓰지 않는다. 명세 수정·질문 답변만 한다.)
- 명세의 각 문서 머리에 작성 방식(관찰/기존 코드 기반)과 일자를 적는다.

**강제 수단**: [.claude/settings.json](./.claude/settings.json) 의 `permissions.deny` 로 위 경로 읽기를 막는다 (최선의 방어일 뿐, 우회될 수 있으니 규칙을 지킨다). 위반(실수로 열람 포함)을 발견하면 `docs/clean-room-log.md` 에 기록하고 해당 부분은 명세 작성자가 다시 쓰게 한다.

> 법적 효력은 보장되지 않는다. 실제 배포·고지 정리 전에 전문가 확인을 받는다. `LICENSE` 는 **YangHun Lee (kai) 단독 독점 라이선스(All rights reserved, 소스 비공개)**이고(결정 D64, 저작권자 표기는 여권 영문 이름 + 평소 이름. 설치 정보의 게시자는 DariTerm, D76), 사용 허락은 **개인 무료 · 업무용 사용자별 유료**(문의 soli97403@gmail.com)다(D73·D74). 화면·안내 문구는 10개 언어이고 문구는 `locales/<언어>.json` 에만 둔다(D75, spec/behavior/i18n.md), 참고한 BrightTerm v1.1.0(MIT)과 오픈소스 구성 요소의 고지는 [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)와 정보 화면에 둔다(D63·D64). 의존성을 바꾸면 `make notices` 로 고지를 다시 만든다. 이 프로젝트에는 원본 코드가 없다는 전제다. clean-room 위반이 발견되면 그 부분을 다시 쓰기 전까지 이 전제가 깨진 것으로 보고 `docs/clean-room-log.md` 에 기록한다.

---

## 1. 목표

기존 앱과 **같은 UI flow·설정·외형·동작**의 터미널 앱을 독자 코드로 만든다. 대상 플랫폼은 Windows 우선, 코드는 OS 중립 ([../CLAUDE.md](../CLAUDE.md) §8).

| 층 | 방침 |
|---|---|
| 프런트엔드 | **React 로 새로 작성**(Wails 웹뷰), 터미널은 xterm.js. 외형은 `spec/ui/` 의 수치·색·배치 명세를 따른다 |
| 백엔드 | Go (`internal/…`). 데이터 파일(store.json, vault.json) 형식은 `spec/data/` 의 호환 명세를 따른다 |
| IPC | `spec/ipc.md` 의 채널·페이로드 계약 |

## 2. 문서 인덱스

| 파일 | 용도 |
|---|---|
| **[spec/README.md](./spec/README.md)** | **명세 인덱스 — 구현자의 유일한 기준** |
| [spec/QUESTIONS.md](./spec/QUESTIONS.md) | 구현자 → 명세 작성자 질문 큐 |
| [docs/clean-room-protocol.md](./docs/clean-room-protocol.md) | 역할·절차·체크리스트 |
| [docs/implementer-start.md](./docs/implementer-start.md) | 구현자 새 세션 시작 절차와 첫 메시지 |
| [docs/decisions.md](./docs/decisions.md) | 결정 기록 |
| [CHANGELOG.md](./CHANGELOG.md) | 버전 이력 (배포할 때마다 한 절) |
| [.claude/skills/dariterm-release/SKILL.md](./.claude/skills/dariterm-release/SKILL.md) | **배포 절차 skill** (`dariterm-release`): 검증 → 성격별 커밋 → 버전 올림·MSIX·설치 파일 → 배포 문서·스토어 문구·설명서·도움말 → push → 릴리스 저장소 게시(Chrome)·확인 → Partner Center 제출 안내 (1.2.0 배포에서 검증, D161·D166) |
| [docs/releases/](./docs/releases/1.3.0.md) | 버전별 배포 안내(배포 파일·SHA256·설치·업그레이드·배포 전 확인). 최신 [1.3.0](./docs/releases/1.3.0.md) (D194, 2026-12-04, MSIX + 설치 파일 — 모니터링·통합 로그·Wails v3, 스토어 스크린샷 9장, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.2.0](./docs/releases/1.2.0.md) (D161, 2026-11-28, MSIX + 설치 파일, 같은 날 SSH 키 D162·시리얼 HEX D163·XMODEM D164 를 넣어 다시 만듦 D166, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.1.0](./docs/releases/1.1.0.md) (D123-1, 2026-11-25 에 11-25 변경을 합쳐 다시 만듦 D133, MSIX 만, 2026-11-25 스토어 제출·인증 끝남), 이전 [1.0.0](./docs/releases/1.0.0.md) (D106-1) |
| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). [2026-12-05-1](./docs/import-plans/2026-12-05-1-macos-support.md): **맥(macOS) 지원**(D199~D206) — 외부 열기 `open`(KI-024), 클립보드·파일 선택 창·로컬 터미널(pty, 로그인 셸)·⌘ 단축키·키체인 보관함 열기(`osWrappedMac`)·자동 잠금 감지·알림, 맥 빌드 `tools/build-macos.sh`(cgo, `.app`, 임시 서명). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014). [2026-12-02-4](./docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md): **클립보드를 다른 프로그램이 잠깐 잡고 있으면 최대 0.5초 기다렸다 연다** — 복사 직후 붙여넣기가 가끔 비던 것·클립보드 시험이 흔들리던 것(D175, KI-013). [2026-12-02-5](./docs/import-plans/2026-12-02-5-sftp-resume.md): **끊긴 파일 전송을 이어 보내기**(같은 파일을 다시 보내면 묻는다 → 끝 10K 확인 → 끝나면 checksum, 서버에서 못 구하면 묻는다) + 전송 목록 [취소] 버튼(D176). [2026-12-02-6](./docs/import-plans/2026-12-02-6-ssh-key-fallback-reason.md): **SSH 키 로그인이 안 돼 비밀번호로 넘어갈 때 까닭을 비밀번호 창에**(거부 → 제목 표시줄 우클릭으로 등록 안내) + 키를 못 읽으면 비밀번호로 넘어감(D177). [2026-12-02-7](./docs/import-plans/2026-12-02-7-remote-os-info.md): **창 제목 줄에 서버 OS**(`Rocky 9.8` 처럼 짧게, 처음엔 `unknown`) — 누르고 확인하면 **지금 창의 셸에** 명령을 입력해 읽고(별도 채널 없음 → MaxSessions=1 서버도 됨) 서버 항목 `os` 에 저장(D178). SSH 는 창이 열릴 때 **백그라운드(별개 exec 채널)** 에서 한 번 읽어 바뀌면 갱신하고(달라졌으면 메인 창에 안내 한 줄) 메인 창에는 입력하지 않는다, 못 읽으면 그대로(D179 → D180). [2026-12-03-1](./docs/import-plans/2026-12-03-1-wails-v3-server-monitor.md): **Wails v3.1.0 으로 이전(D182, 빌드는 `tools/build.ps1`)** + **서버 모니터링**(D183~D187 — 별도 모니터 창 6칸, CPU·메모리 한 그래프·디스크 가장 찬 곳, 자석 붙이기, Excel 차트, Linux·macOS·FreeBSD·Windows 명령). [2026-12-04-1](./docs/import-plans/2026-12-04-1-merged-log.md): **통합 로그**(D188 — 세션 창 최대 4개의 출력을 별도 창에, 위쪽 목록 강조·✕, 필터·저장·파일로 계속 쓰기) + **보조 창 자석 공통화·같은 쪽 막기**(D189) + **줄을 백엔드가 서버 출력을 읽는 즉시 줄 단위로**(12ms 묶음 앞 출력 탭 → 줄 나누기 → 20ms 큐, 본창 경로 없앰)·**사용자 입력 에코 빼기**(D190) + **Windows 로컬 터미널(ConPTY)이 다시 그린 화면 거르기**(D191) — 처음 -1·-2 두 계획서로 썼다가 하나로 합침, 도움말 그림 2장은 md 안에 base64. [2026-12-07-1](./docs/import-plans/2026-12-07-1-ssh-key-login.md) **SSH 키 로그인 묶음**: **서버 편집을 다시 열 때 계정 이름이 별칭과 다르면 "저장된 계정 사용"으로**(그 계정을 쓰는 서버가 하나여도 — 전에는 "이 서버에만 저장"으로 열려 거기서 키를 넣으면 공유 계정을 덮어썼다, D215) · **키가 거부돼 비밀번호로 로그인하면 서버에서 원인을 찾아 "키 로그인 실패 까닭: … 해결: …" 한 줄로**(키 종류 정책·RSA 최소 크기·미등록·권한·소유자·SELinux, 비밀번호 창에 보낸 키 종류·지문, D216). [2026-12-07-2](./docs/import-plans/2026-12-07-2-shell-cwd.md) **터미널 셸의 현재 폴더**: **파일 패널의 항목을 터미널 칸·탭에 놓으면 그 셸이 지금 있는 폴더로 복사**(전에는 마지막으로 본 폴더·없으면 홈 — SSH 는 별개 exec 채널로 `/proc` 을 읽어 tmux 창 → 앞에서 도는 프로그램 → 로그인 셸 순, Windows 로컬 터미널은 화면의 프롬프트 → 셸 프로세스, 새 채널 `sftp.cwd`, D217) · **파일 패널을 열면 그 터미널 셸의 현재 폴더로**(열린 채 탭을 오갈 때는 보던 폴더 그대로, D218). [2026-12-08-1](./docs/import-plans/2026-12-08-1-mcp-http.md) **AI 연결(MCP)**: 떠 있는 앱이 `127.0.0.1` 의 HTTP 로 MCP 서버가 되어 **claude CLI 가 허용된 세션의 출력을 읽는다**(읽기 전용 도구 5개 — 세션 목록·출력 읽기·검색·서버 목록·로그 경로, 기본 꺼짐·토큰·세션별 "AI 에 보이기"·잠기면 거절·접근 기록, 설정은 이 PC 전용 `mcp.json`, 새 패키지 `internal/mcpserver`·`internal/outbuf`, 공식 Go SDK, D219) + **2차: AI 가 세션을 다룬다**(도구 12개 추가 — 출력 기다리기·입력 줄에 쓰기·명령 실행·파일 목록/읽기/올리기/내려받기·세션 열기/닫기·세션 상태·서버 수치·합친 출력. 권한 두 겹: 설정 "AI 가 세션을 다루게 허용" + 세션별 "AI 제어 허용"(창에 `AI ✎`), 하기 전에 화면의 승인 창 — 운영 세션·위험 명령·열기는 언제나, 이 PC 의 데이터 폴더·`.ssh` 등은 파일 도구로 못 건드림, 독립 red team 검증 반영, D220) + **등록 내용에 gemini·codex 추가**(설정에서 도구 Claude · Gemini · Codex 를 고른다 — gemini 는 `gemini mcp add …` 한 줄, codex 는 `~/.codex/config.toml` 에 붙여 넣을 세 줄, D221) + **SSH 리버스 터널 안내**(AI 도구가 SSH 로 접속한 서버에서 돌 때 — 설정에 `RemoteForward {포트} 127.0.0.1:{포트}` 한 줄과 [줄 복사], 절차는 도움말, D222). [2026-12-08-2](./docs/import-plans/2026-12-08-2-mcp-feedback.md) **AI 연결 — 쓰는 AI 쪽 의견 반영**: 중단 도구 `interrupt`(Ctrl+C, 입력 줄에 올려 둔 글도 버림, D223) · 오래된 출력(켤 때 화면의 지난 출력 넘기기 `mcp.seed`, 로그 파일 읽기 `read_log`·`search_log`, 버퍼 용량 표시, D224) · `run_command` 의 종료 코드(명령 끝 표식, 늦게 끝나면 `wait_for_output`·`read_output` 이 알림, D225) · 제어 수준 `type`·`ask`·`query` 와 환경별 기본 수준(조회 명령 판정은 허용 목록 `internal/mcpserver/query.go`, D226) · 비밀값 가리기(새 패키지 `internal/redact`, D227) · 세션 사이 전송 `sftp_transfer`(D228) · **묻기는 제어 수준이 정한다**(설정 "실행 전에 묻기" 토글을 없애고 넷째 수준 `auto`(위험한 것만 묻기)로, 옛 `noConfirm` 은 읽을 때 옮김, 응답 첫 줄에 승인 경로, D229) · 조회 명령을 `;`·`&&`·`||` 로 이은 것도 모두 조회면 묻지 않음, 프롬프트에서의 중단 사유를 사실대로(D230) · 인자 `.` 을 위험 명령으로 보던 오판정 고침, `;` 로 끝나는 명령의 종료 코드(D231). 도구는 읽기 11개 + 다루기 10개, 독립 red team 검증 반영. [2026-12-09-1](./docs/import-plans/2026-12-09-1-text-editor-file-compare.md) **내장 글 편집기 + 파일·폴더 비교**: 파일 패널 우클릭 [편집]으로 서버·이 PC 의 글 파일을 **별도 편집 창**(탭 여러 개, CodeMirror 6)에서 편집·찾기·저장·다른 이름으로 저장, **인코딩 바꿔 다시 열기**(새 패키지 `internal/textenc`)·언어별 색, 임시 파일 + 바꿔치기 저장·크기 + SHA-256 충돌 확인(D232) · 한 패널에서 "비교 대상으로 지정" → 다른 패널에서 "비교..." 로 **비교 창**: text 10MB 까지 줄 단위 좌우 비교(넘으면 거절하고 binary 안내), binary 는 크기·앞뒤 5KB·SHA-256, 폴더 목록 비교(D233) · 한도 10MB 유지 + 자체 줄 diff(D234) · 두 창은 자석 없는 보조 창(D235) · 독립 red team 검증 반영(서버 checksum 인용 KI-030, 잠금 거절 등, D236). [2026-12-09-2](./docs/import-plans/2026-12-09-2-host-ai-tab.md) **서버 수정 "AI 연결" 탭**: 서버의 AI 도구가 이 PC 의 AI 연결(MCP)에 닿는 데 필요한 SSH 원격 포워딩(RemoteForward)을 토글 하나로 — 포워딩 목록의 `mcp: true` 항목(접속할 때 종류 R, 서버의 `127.0.0.1:{서버 쪽 포트}` → 이 PC 의 그때 AI 연결 포트), 탭에 필요한 까닭·서버 쪽 포트·서버에서 실행할 등록 명령, 포트 포워딩 탭에 안내와 고칠 수 없는 "이 PC 의 AI 연결" 줄, AI 연결이 꺼져 있으면 접속 안내 한 줄(D237). [2026-12-09-3](./docs/import-plans/2026-12-09-3-tab-overflow.md) **탭이 많아 넘칠 때**: 탭 구역만 좌우로 스크롤(마우스 휠)하고 + · SFTP 는 늘 보이게, 넘칠 때만 탭 줄 오른쪽에 ‹ ›(넘기기)와 ˅(그 그룹의 탭 목록), 선택 탭이 바뀌거나 옮겨지면 그 탭을 보이는 곳으로, 탭·파일을 끌어 탭 구역 양 끝에 대면 저절로 스크롤, 잠기면 떠 있던 메뉴를 닫음 — 계산은 `frontend/src/lib/tabScroll.ts`, 화면은 `screens/TabBar.tsx`, 실제 브라우저 배치 확인은 `frontend/scripts/tab-overflow-check.mjs`(탭 막대의 스타일·구조를 고치면 돌린다)(D238) |
| [docs/host-settings/](./docs/host-settings/README.md) | 빌드 PC 에 설치한 도구(NSIS 등), 라이선스 서명 비밀키 위치, 점검·설치 스크립트 |
| [.claude/known-issues.md](./.claude/known-issues.md) | 알려진 지뢰 |

## 3. 작업 순서

1. **명세 단계** (명세 작성자): `spec/` 문서 작성 → 완료 기준은 `spec/README.md` 의 체크리스트
2. **구현 단계** (구현자, 새 세션): 명세만 보고 구현. 모호하면 `QUESTIONS.md`
3. **대조 단계**: 구현을 기존 앱과 화면 단위로 나란히 실행해 차이를 **관찰**하고, 차이는 명세 수정 → 구현 수정 순으로 반영 (구현자가 기존 코드를 열어 맞추지 않는다)
4. **새 기능·화면을 바꿀 때 도움말도 함께 고친다**: 본문 `locales/help/{ko,en}.md`(id 는 언어마다 같게), 화면이 바뀌면 frontend 에서 `npm run help:capture` 로 그림을 다시 찍는다(spec/ui/help.md, D155·D158).
5. **완료 보고 전에 독립 red team 검증을 한다 (항상, 2026-12-09 사용자 지시, [../CLAUDE.md](../CLAUDE.md) §8)**: 자동 시험·빌드가 통과한 뒤, **독립 worker 를 새로 만들어**(구현 세션의 맥락을 물려받지 않는 새 에이전트, 영역별로 여럿을 동시에) 그 worker 가 제품 코드를 고치지 않고 임시 시험(`*_redteam_test.go`·`*.redteam.test.ts`, 끝나면 지움)과 코드 읽기로 문제를 찾는다. 고친 뒤 다시 확인하고, 결과는 계획서(docs/import-plans)의 검증 절·결정 기록·WIP 에 적는다. 에이전트에게도 clean-room 규칙을 그대로 알린다.

## 4. 빠른 명령

```bash
go build ./...
go test -race ./...
(cd frontend && npx tsc --noEmit)
(cd frontend && npm test)   # vitest 5. npx vitest 직접 실행은 소문자 드라이브(e:\)에서 실패 — run-vitest.mjs 가 맞춘다 (D124-1)
powershell -File tools/build.ps1 [-Dev]   # (= make app) Wails v3(D182): 화면(npm run build) → exe 리소스(syso) → go build → build/bin/dariterm.exe. -Dev 는 build/bin/dariterm-dev.exe(DARITERM_DEVTOOLS_PORT 로 WebView2 디버그 포트)
make installer VERSION=x.y.z  # Windows 설치 파일 → build/dist/DariTerm-<버전>-amd64-installer.exe (NSIS 필요, D76, docs/host-settings/01). VERSION 생략 시 지금 버전
make msix VERSION=x.y.z  # 버전 올리고 Microsoft Store 패키지 → build/dist/DariTerm-<버전>.0.msix → Partner Center 에 수동 업로드 (D81·D82, docs/store/README.md §3)
# make store-publish VERSION=x.y.z  # (보류) msstore CLI 자동 제출 — Entra 결제 계정이 필요해 쓰지 않음 (D82)
# 버전은 wails.json info.productVersion 한 곳(D82). 이 PC 의 make 는 mingw32-make
bash tools/build-macos.sh [--dev]   # (= make app-mac) 맥 PC(D200): 화면 → go build(cgo) → build/bin/DariTerm.app(-dev) → 임시 서명. 환경은 docs/host-settings/10
```

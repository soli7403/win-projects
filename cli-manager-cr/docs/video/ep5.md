# 5회 · 반복 입력 자동화 — 유튜브 업로드 자료

- 영상: `build/video/ep5-ko.mp4`(1:50), `build/video/ep5-en.mp4`(1:42) · 음성 Gemini `Kore` · 썸네일 `build/video/ep5-{ko,en}-thumb.png`(1280×720)
- 자막: [ep5-ko.srt](./ep5-ko.srt), [ep5-en.srt](./ep5-en.srt) — 영상에 자막이 이미 들어가 있다. 올리면 검색·번역용으로 쓰인다(화면 자막과 겹치지 않게 "자막 기본 끔" 권장)
- 챕터 시각은 `ep5-{ko,en}-chapters.txt` 를 그대로 붙인다(영상을 다시 만들면 바뀐다 — `node scripts/video/ytdoc.mjs ep5` 로 이 문서를 다시 만든다)
- 공개 범위·업로드는 사용자가 정한다. 다른 제품 이름은 설명 본문에만 쓰고 태그에는 넣지 않는다.
- 이 문서는 `frontend/scripts/video/ytdoc.mjs` 가 대본(`scenes/ep5.mjs` 의 `yt`)으로 만든다 — 고칠 때는 대본을 고친다.

## 한국어

**제목**

```
DariTerm 사용법 5 · 반복 입력 자동화 (로그인 스크립트·sudo 비밀번호·출력 트리거·매크로 녹화)
```

**설명**

```
서버에 들어갈 때마다 치던 sudo 와 비밀번호, 로그를 지켜보다 놓치는 오류, 매번 같은 순서로 치는 명령 — 자동으로 처리하는 방법을 보여 드립니다.

0:00 소개
0:12 로그인 스크립트
0:31 출력 트리거
0:44 접속하면 자동으로
1:01 매크로
1:17 매크로 녹화
1:37 다음 회

▶ 이 영상에 나오는 것
- 로그인 스크립트: 서버 수정 > 자동화 — "기다릴 글자"가 나오면 "보낼 글자"를 입력(sudo -i, 비밀번호 물음 등)
- sudo·su 비밀번호는 [보관함 값]으로 — 서버 목록 파일에 평문으로 남지 않음
- 출력 트리거: 출력에 정한 글자(예: OutOfMemoryError)가 나오면 알림·소리·자동 응답(서버별 또는 모든 연결)
- 매크로: 출력을 기다렸다가 다음 입력을 보내는 여러 단계 명령
- 매크로 녹화: 지금 창에 치는 입력을 그대로 매크로로

▶ 설치 (Windows 10/11)
Microsoft Store: https://apps.microsoft.com/detail/9N8WBPMRNBWV
개인 사용 무료 · 업무용은 사용자별 라이선스

※ 이 영상은 Windows 판 기준입니다. 화면의 서버 이름·주소는 예시 데이터이며 실제가 아닙니다.
※ 다음 회: 접속 경로 — 경유 서버, 포트 포워딩 정보·전송량, SSH 키

#DariTerm #SSH #터미널
```

**태그**

```
DariTerm, SSH 클라이언트, 자동화, 로그인 스크립트, 매크로, 출력 트리거, 터미널, Windows 터미널, 리눅스 서버
```

## English

**Title**

```
DariTerm tutorial 5 · Automating repeated input (login scripts, sudo password, output triggers, macro recording)
```

**Description**

```
The sudo and password you type on every login, the error you miss while watching a log, the commands you always type in the same order — here is how DariTerm handles them for you.

0:00 Intro
0:11 Login script
0:31 Output trigger
0:43 On connect
0:58 Macros
1:14 Recording a macro
1:29 Next

What you will see
- Login script: Edit server > Automation — when the "wait for" text appears, the "send" text is typed (sudo -i, password prompts…)
- sudo/su passwords come from a [Vault value], never stored in plain text in the server list
- Output triggers: when a word such as OutOfMemoryError appears, notify, play a sound or auto-reply (per server or for all connections)
- Macros: multi-step input that waits for output before sending the next step
- Macro recording: what you type in the current pane becomes a macro

Get it (Windows 10/11)
Microsoft Store: https://apps.microsoft.com/detail/9N8WBPMRNBWV
Free for personal use · per-user license for business use

This video shows the Windows version. Server names and addresses on screen are sample data.
Next: connection paths — jump hosts, port forwarding status and traffic, SSH keys.

#DariTerm #SSH #terminal
```

**Tags**

```
DariTerm, SSH client, automation, login script, macro, output trigger, terminal, Windows terminal, Linux server
```

# 2회 · 여러 서버에 한 번에 명령 — 유튜브 업로드 자료

- 영상: `build/video/ep2-ko.mp4`(1:30), `build/video/ep2-en.mp4`(1:25) · 음성 Gemini `Kore` · 썸네일 `build/video/ep2-{ko,en}-thumb.png`(1280×720)
- 자막: [ep2-ko.srt](./ep2-ko.srt), [ep2-en.srt](./ep2-en.srt) — 영상에 자막이 이미 들어가 있다. 올리면 검색·번역용으로 쓰인다(화면 자막과 겹치지 않게 "자막 기본 끔" 권장)
- 챕터 시각은 `ep2-{ko,en}-chapters.txt` 를 그대로 붙인다(영상을 다시 만들면 바뀐다 — `node scripts/video/ytdoc.mjs ep2` 로 이 문서를 다시 만든다)
- 공개 범위·업로드는 사용자가 정한다. 다른 제품 이름은 설명 본문에만 쓰고 태그에는 넣지 않는다.
- 이 문서는 `frontend/scripts/video/ytdoc.mjs` 가 대본(`scenes/ep2.mjs` 의 `yt`)으로 만든다 — 고칠 때는 대본을 고친다.

## 한국어

**제목**

```
DariTerm 사용법 2 · 여러 서버에 한 번에 명령 (창 나누기·일괄 입력·명령 모음·운영 서버 보호)
```

**설명**

```
서버 여러 대에 같은 명령을 넣을 때 쓰는 기능 — 창 나누기, 일괄 입력, 명령 모음, 운영 서버 위험 명령 확인을 보여 드립니다.

0:00 소개
0:11 같은 서버 하나 더
0:26 여러 서버를 한 화면에
0:36 일괄 입력
0:51 명령 모음
1:07 운영 서버 보호
1:17 다음 회

▶ 이 영상에 나오는 것
- Ctrl+Shift+D / Ctrl+Shift+E: 같은 서버를 오른쪽·아래에 하나 더(로그를 보며 작업)
- Ctrl+Shift+T 새 탭 → 빠른 연결에서 Ctrl+Enter 오른쪽 · Shift+Enter 아래로 서버 세 대를 한 화면에
- Ctrl+Shift+B 일괄 입력: 한 번 친 명령이 보이는 모든 창에, 결과를 나란히 비교
- 명령 모음: 저장해 둔 명령을 클릭 한 번으로, {{이름}} 변수는 실행할 때 값을 물음
- 운영 서버 보호: 재시작·삭제 같은 위험 명령은 보내기 전에 한 번 더 확인

▶ 설치 (Windows 10/11)
Microsoft Store: https://apps.microsoft.com/detail/9N8WBPMRNBWV
개인 사용 무료 · 업무용은 사용자별 라이선스

※ 이 영상은 Windows 판 기준입니다. 화면의 서버 이름·주소는 예시 데이터이며 실제가 아닙니다.
※ 다음 회: 파일 옮기기 — PC ↔ 서버, 서버 ↔ 서버, 끊긴 전송 이어 보내기

#DariTerm #SSH #터미널
```

**태그**

```
DariTerm, SSH 클라이언트, 터미널, Windows 터미널, 일괄 입력, 창 나누기, 명령 모음, 서버 관리, 리눅스 서버
```

## English

**Title**

```
DariTerm tutorial 2 · One command, many servers (split panes, broadcast, snippets, production guard)
```

**Description**

```
Features for running the same command on several servers: split panes, broadcast input, snippets and the production guard.

0:00 Intro
0:11 Same server, second pane
0:23 Several servers side by side
0:34 Broadcast input
0:47 Snippets
1:01 Production guard
1:12 Next

What you will see
- Ctrl+Shift+D / Ctrl+Shift+E: the same server again on the right or below (watch a log while you work)
- Ctrl+Shift+T new tab, then Ctrl+Enter (right) and Shift+Enter (below) in quick connect for three servers on one screen
- Ctrl+Shift+B broadcast: one command to every visible pane, results side by side
- Snippets: saved commands in one click; {{name}} variables ask for a value when run
- Production guard: risky commands such as restart or delete ask before they are sent

Get it (Windows 10/11)
Microsoft Store: https://apps.microsoft.com/detail/9N8WBPMRNBWV
Free for personal use · per-user license for business use

This video shows the Windows version. Server names and addresses on screen are sample data.
Next: moving files — PC ↔ server, server ↔ server and resuming interrupted copies.

#DariTerm #SSH #terminal
```

**Tags**

```
DariTerm, SSH client, terminal, Windows terminal, broadcast input, split panes, snippets, server management, Linux server
```

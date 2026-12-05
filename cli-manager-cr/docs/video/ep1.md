# 1회 · 5분 만에 옮겨 오기 — 유튜브 업로드 자료

- 영상: `build/video/ep1-ko.mp4`(1:47), `build/video/ep1-en.mp4`(1:31) · 음성 Gemini `Kore` · 썸네일 `build/video/ep1-{ko,en}-thumb.png`(1280×720)
- 자막: [ep1-ko.srt](./ep1-ko.srt), [ep1-en.srt](./ep1-en.srt) — 영상에 자막이 이미 들어가 있다. 올리면 검색·번역용으로 쓰인다(화면 자막과 겹치지 않게 "자막 기본 끔" 권장)
- 챕터 시각은 `ep1-{ko,en}-chapters.txt` 를 그대로 붙인다(영상을 다시 만들면 바뀐다 — `node scripts/video/ytdoc.mjs ep1` 로 이 문서를 다시 만든다)
- 공개 범위·업로드는 사용자가 정한다. 다른 제품 이름은 설명 본문에만 쓰고 태그에는 넣지 않는다.
- 이 문서는 `frontend/scripts/video/ytdoc.mjs` 가 대본(`scenes/ep1.mjs` 의 `yt`)으로 만든다 — 고칠 때는 대본을 고친다.

## 한국어

**제목**

```
DariTerm 사용법 1 · 5분 만에 옮겨 오기 (PuTTY·SecureCRT·SSH config 서버 목록 가져오기)
```

**설명**

```
쓰던 터미널 프로그램의 서버 목록을 DariTerm 으로 가져와 정리하고, 바로 접속하는 데까지 보여 드립니다.

0:00 소개
0:11 서버 목록 가져오기
1:03 빠른 연결
1:19 앱 잠금
1:35 다음 회

▶ 이 영상에 나오는 것
- 가져오기: PuTTY 저장 세션 · SecureCRT 세션 폴더 · ~/.ssh/config 를 한 번에 찾아 목록으로(비밀번호는 옮기지 않음)
- 넣을 폴더 이름 정하기, SecureCRT 폴더 구조·경유(점프) 서버 연결도 그대로
- 이름이 prod·stg·dev 로 시작하면 운영·기능테스트·개발 환경으로 자동 표시(운영은 빨간 줄)
- Ctrl+K 빠른 연결: 이름 일부만 쳐서 접속, 목록에 없는 서버는 user@host 로 한 번만 연결
- 앱 잠금: 연결은 그대로 둔 채 화면만 잠그고, 앱 잠금 비밀번호로 다시 열기

▶ 설치 (Windows 10/11)
Microsoft Store: https://apps.microsoft.com/detail/9N8WBPMRNBWV
개인 사용 무료 · 업무용은 사용자별 라이선스

※ 이 영상은 Windows 판 기준입니다. 화면의 서버 이름·주소는 예시 데이터이며 실제가 아닙니다.
※ 다음 회: 여러 서버에 한 번에 명령 — 창 나누기·일괄 입력·명령 모음

#DariTerm #SSH #터미널
```

**태그**

```
DariTerm, SSH 클라이언트, 터미널, Windows 터미널, 서버 목록 가져오기, ssh config, 빠른 연결, 서버 관리, 리눅스 서버
```

## English

**Title**

```
DariTerm tutorial 1 · Move over in 5 minutes (import servers from PuTTY, SecureCRT and SSH config)
```

**Description**

```
Bring the server list from your old terminal into DariTerm, organize it and connect right away.

0:00 Intro
0:11 Import your servers
0:53 Quick connect
1:05 App lock
1:17 Next

What you will see
- Import: PuTTY saved sessions, SecureCRT session folders and ~/.ssh/config found in one step (passwords are not copied)
- Pick a folder name; SecureCRT folders and jump-host routes come along
- Names starting with prod, stg or dev are tagged as production, staging or development (production in red)
- Ctrl+K quick connect: type part of a name; type user@host to connect once without saving
- App lock: lock the screen while connections stay open, unlock with the app password

Get it (Windows 10/11)
Microsoft Store: https://apps.microsoft.com/detail/9N8WBPMRNBWV
Free for personal use · per-user license for business use

This video shows the Windows version. Server names and addresses on screen are sample data.
Next: one command, many servers — split panes, broadcast and snippets.

#DariTerm #SSH #terminal
```

**Tags**

```
DariTerm, SSH client, terminal, Windows terminal, import servers, ssh config, quick connect, server management, Linux server
```

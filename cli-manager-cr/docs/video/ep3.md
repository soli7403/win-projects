# 3회 · 파일 옮기기 — 유튜브 업로드 자료

- 영상: `build/video/ep3-ko.mp4`(1:35), `build/video/ep3-en.mp4`(1:29) · 음성 Gemini `Kore` · 썸네일 `build/video/ep3-{ko,en}-thumb.png`(1280×720)
- 자막: [ep3-ko.srt](./ep3-ko.srt), [ep3-en.srt](./ep3-en.srt) — 영상에 자막이 이미 들어가 있다. 올리면 검색·번역용으로 쓰인다(화면 자막과 겹치지 않게 "자막 기본 끔" 권장)
- 챕터 시각은 `ep3-{ko,en}-chapters.txt` 를 그대로 붙인다(영상을 다시 만들면 바뀐다 — `node scripts/video/ytdoc.mjs ep3` 로 이 문서를 다시 만든다)
- 공개 범위·업로드는 사용자가 정한다. 다른 제품 이름은 설명 본문에만 쓰고 태그에는 넣지 않는다.
- 이 문서는 `frontend/scripts/video/ytdoc.mjs` 가 대본(`scenes/ep3.mjs` 의 `yt`)으로 만든다 — 고칠 때는 대본을 고친다.

## 한국어

**제목**

```
DariTerm 사용법 3 · 파일 옮기기 (PC ↔ 서버 끌어 놓기·끊긴 전송 이어 보내기·서버 ↔ 서버 복사)
```

**설명**

```
별도 파일 전송 프로그램 없이 터미널 옆 파일 창에서 끌어 놓기로 파일을 옮기는 방법 — PC ↔ 서버, 끊긴 전송 이어 보내기, 서버 ↔ 서버 복사와 취소를 보여 드립니다.

0:00 소개
0:11 파일 창
0:26 PC ↔ 서버
0:44 끊긴 전송 이어 보내기
1:03 서버 → 서버
1:21 다음 회

▶ 이 영상에 나오는 것
- Ctrl+Shift+S: 접속한 서버의 파일 창을 옆에 열기(다시 로그인하지 않음)
- 로컬 터미널을 오른쪽 화면에 열고 파일 창을 켜면 이 PC 의 파일
- 반대쪽 파일 창에 끌어 놓으면 복사, 진행은 창 아래 복사 목록에
- 연결이 끊겨도 받은 만큼 남겨 두고, 같은 파일을 다시 놓으면 "이어서 전송" → 끝나면 checksum 확인
- 다른 서버의 터미널 창에 끌어 놓으면 서버끼리 복사(이 PC 를 거쳐서), 목록의 [취소]로 멈춤

▶ 설치 (Windows 10/11)
Microsoft Store: https://apps.microsoft.com/detail/9N8WBPMRNBWV
개인 사용 무료 · 업무용은 사용자별 라이선스

※ 이 영상은 Windows 판 기준입니다. 화면의 서버 이름·주소는 예시 데이터이며 실제가 아닙니다.
※ 다음 회: 장애 볼 때 — 서버 모니터링과 통합 로그

#DariTerm #SSH #터미널
```

**태그**

```
DariTerm, SSH 클라이언트, SFTP, 파일 전송, 터미널, Windows 터미널, 이어 보내기, 서버 관리, 리눅스 서버
```

## English

**Title**

```
DariTerm tutorial 3 · Moving files (PC ↔ server drag and drop, resuming interrupted copies, server ↔ server)
```

**Description**

```
Move files by drag and drop in the file panel next to your terminal, with no separate transfer program: PC ↔ server, resuming an interrupted copy, server ↔ server copies and cancel.

0:00 Intro
0:11 File panel
0:23 PC ↔ server
0:40 Resume an interrupted copy
0:58 Server → server
1:15 Next

What you will see
- Ctrl+Shift+S: open the connected server's file panel alongside (no second login)
- Open a local terminal on the right and turn on its file panel to see this PC
- Drag onto the other file panel to copy; progress shows in the copy list at the bottom
- A dropped connection keeps what arrived; drop the same file again and choose Resume, then the checksum is verified
- Drop on another server's terminal to copy between servers (via this PC); Cancel in the list stops it

Get it (Windows 10/11)
Microsoft Store: https://apps.microsoft.com/detail/9N8WBPMRNBWV
Free for personal use · per-user license for business use

This video shows the Windows version. Server names and addresses on screen are sample data.
Next: when something breaks — server monitor and merged log.

#DariTerm #SSH #terminal
```

**Tags**

```
DariTerm, SSH client, SFTP, file transfer, terminal, Windows terminal, resume transfer, server management, Linux server
```

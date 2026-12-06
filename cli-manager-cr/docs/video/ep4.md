# 4회 · 장애 볼 때: 모니터링 + 통합 로그 — 유튜브 업로드 자료

- 영상: `build/video/ep4-ko.mp4`(2:01), `build/video/ep4-en.mp4`(1:58) · 음성 Gemini `Kore` · 썸네일 `build/video/ep4-{ko,en}-thumb.png`(1280×720)
- 자막: [ep4-ko.srt](./ep4-ko.srt), [ep4-en.srt](./ep4-en.srt) — 영상에 자막이 이미 들어가 있다. 올리면 검색·번역용으로 쓰인다(화면 자막과 겹치지 않게 "자막 기본 끔" 권장)
- 챕터 시각은 `ep4-{ko,en}-chapters.txt` 를 그대로 붙인다(영상을 다시 만들면 바뀐다 — `node scripts/video/ytdoc.mjs ep4` 로 이 문서를 다시 만든다)
- 공개 범위·업로드는 사용자가 정한다. 다른 제품 이름은 설명 본문에만 쓰고 태그에는 넣지 않는다.
- 이 문서는 `frontend/scripts/video/ytdoc.mjs` 가 대본(`scenes/ep4.mjs` 의 `yt`)으로 만든다 — 고칠 때는 대본을 고친다.

## 한국어

**제목**

```
DariTerm 사용법 4 · 장애 볼 때 — 서버 6대 모니터링·Excel 내보내기·통합 로그·ERROR 필터
```

**설명**

```
장애가 났을 때 서버 여러 대의 상태와 로그를 한눈에 보는 방법 — 서버 모니터링 창과 통합 로그 창을 보여 드립니다.

0:00 소개
0:11 창 머리글의 두 단추
0:22 서버 6대 한눈에
0:44 Excel 로 내보내기
0:54 통합 로그
1:05 ERROR 필터
1:15 일시 정지
1:26 파일로 계속 쓰기
1:36 다음 회

▶ 이 영상에 나오는 것
- 창 머리글의 단추 하나로 그 서버를 모니터 창·통합 로그 창에 넣기
- 모니터 창: 서버 6대까지 CPU(파랑)·메모리(초록) 그래프, 디스크는 가장 찬 곳 하나(80% 주황·90% 빨강)
- 터미널에 명령을 입력하지 않고 따로 읽음
- Excel 로 내보내기: 최근 1시간 기록을 차트가 든 Excel 파일로
- 통합 로그: 세션 창 최대 4개의 출력을 받은 순서대로 한 창에 — 필터(정규식·제외), 일시 정지, 저장, 파일로 계속 쓰기

▶ 설치 (Windows 10/11)
Microsoft Store: https://apps.microsoft.com/detail/9N8WBPMRNBWV
개인 사용 무료 · 업무용은 사용자별 라이선스

※ 이 영상은 Windows 판 기준입니다. 화면의 서버 이름·주소는 예시 데이터이며 실제가 아닙니다.
※ 다음 회: 반복 입력 자동화 — 로그인 스크립트, 출력 트리거, 매크로

#DariTerm #SSH #터미널
```

**태그**

```
DariTerm, SSH 클라이언트, 서버 모니터링, 통합 로그, 로그 보기, 장애 대응, 터미널, Windows 터미널, 리눅스 서버
```

## English

**Title**

```
DariTerm tutorial 4 · Troubleshooting — six-server monitor, Excel export, merged log and ERROR filter
```

**Description**

```
See the state and logs of many servers at a glance when something breaks: the server monitor window and the merged log window.

0:00 Intro
0:11 Two buttons in the pane header
0:21 Six servers at a glance
0:40 Export to Excel
0:51 Merged log
1:01 ERROR filter
1:12 Pause
1:22 Keep writing to a file
1:33 Next

What you will see
- One button in the pane header adds that server to the monitor or the merged log
- Monitor window: up to six servers, CPU (blue) and memory (green) graphs, the fullest disk (orange from 80%, red from 90%)
- Reads its data separately — nothing is typed into your terminal
- Export to Excel: the last hour as an Excel file with charts
- Merged log: output from up to four panes in arrival order — filter (regex, exclude), pause, save, keep writing to a file

Get it (Windows 10/11)
Microsoft Store: https://apps.microsoft.com/detail/9N8WBPMRNBWV
Free for personal use · per-user license for business use

This video shows the Windows version. Server names and addresses on screen are sample data.
Next: automating repeated input — login scripts, output triggers and macros.

#DariTerm #SSH #terminal
```

**Tags**

```
DariTerm, SSH client, server monitoring, merged log, log viewer, troubleshooting, terminal, Windows terminal, Linux server
```

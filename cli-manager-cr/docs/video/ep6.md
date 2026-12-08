# 6회 · 접속 경로: 경유 서버·포트 포워딩·SSH 키 — 유튜브 업로드 자료

- 영상: `build/video/ep6-ko.mp4`(2:03), `build/video/ep6-en.mp4`(1:55) · 음성 Gemini `Kore` · 썸네일 `build/video/ep6-{ko,en}-thumb.png`(1280×720)
- 자막: [ep6-ko.srt](./ep6-ko.srt), [ep6-en.srt](./ep6-en.srt) — 영상에 자막이 이미 들어가 있다. 올리면 검색·번역용으로 쓰인다(화면 자막과 겹치지 않게 "자막 기본 끔" 권장)
- 챕터 시각은 `ep6-{ko,en}-chapters.txt` 를 그대로 붙인다(영상을 다시 만들면 바뀐다 — `node scripts/video/ytdoc.mjs ep6` 로 이 문서를 다시 만든다)
- 공개 범위·업로드는 사용자가 정한다. 다른 제품 이름은 설명 본문에만 쓰고 태그에는 넣지 않는다.
- 이 문서는 `frontend/scripts/video/ytdoc.mjs` 가 대본(`scenes/ep6.mjs` 의 `yt`)으로 만든다 — 고칠 때는 대본을 고친다.

## 한국어

**제목**

```
DariTerm 사용법 6 · 접속 경로 — 경유 서버(ProxyJump), 포트 포워딩 상태·전송량, SSH 키 만들기·등록
```

**설명**

```
경유 서버를 거쳐 접속하고, 포트 포워딩이 지금 살아 있는지·누가 쓰고 있는지·얼마나 오갔는지 창 머리글에서 바로 확인하고, SSH 키를 만들어 서버에 등록하는 방법을 보여 드립니다.

0:00 소개
0:14 경유 서버
0:41 포워딩 상태·전송량 한눈에
1:23 SSH 키 만들기·등록
1:50 다음 회

▶ 이 영상에 나오는 것
- 경유 서버(ProxyJump): 서버 수정 > 고급에서 고르면 접속할 때 거쳐 감
- 접속하면 터미널에 포워딩마다 결과 한 줄(실패는 빨강)
- 창 머리글의 ⇄ 숫자 — 포워딩 개수, 실패가 있으면 경고색
- 포워딩 정보 창: 종류·듣는 주소·대상·상태(연결 수)·전송량(↑ 보낸 양 · ↓ 받은 양, 접속 뒤 누적), [새로고침]·[복사]
- 제목 줄 우클릭 > 공개 키를 이 서버에 등록… — 그 자리에서 SSH 키를 만들고 authorized_keys 에 추가, 다음 접속부터 키로 로그인

▶ 설치 (Windows 10/11)
Microsoft Store: https://apps.microsoft.com/detail/9N8WBPMRNBWV
개인 사용 무료 · 업무용은 사용자별 라이선스

※ 이 영상은 Windows 판 기준입니다. 화면의 서버 이름·주소는 예시 데이터이며 실제가 아닙니다.
※ 다음 회: 안전하게 쓰기 — 앱 잠금·복구 코드, 백업·복원, 여러 PC 동기화

#DariTerm #SSH #터미널
```

**태그**

```
DariTerm, SSH 클라이언트, 포트 포워딩, SSH 터널, ProxyJump, 경유 서버, SSH 키, 터미널, Windows 터미널
```

## English

**Title**

```
DariTerm tutorial 6 · Connection paths — jump hosts (ProxyJump), port forwarding status and traffic, SSH keys
```

**Description**

```
Connect through a jump host, check right from the pane header whether your port forwards are up, who is using them and how much went through, and create an SSH key and install it on a server.

0:00 Intro
0:13 Jump host
0:40 Forwarding status and traffic
1:18 Create and install an SSH key
1:42 Next

What you will see
- Jump host (ProxyJump): pick it in Edit server > Advanced and connections go through it
- On connect, one result line per forward in the terminal (failures in red)
- The ⇄ number in the pane header — forward count, warning color if any failed
- Forwarding window: type, listen address, destination, status (connections) and traffic (↑ sent, ↓ received since connecting), Refresh and Copy
- Right-click the title bar > Install public key on this server… — create an SSH key on the spot, add it to authorized_keys and log in with it next time

Get it (Windows 10/11)
Microsoft Store: https://apps.microsoft.com/detail/9N8WBPMRNBWV
Free for personal use · per-user license for business use

This video shows the Windows version. Server names and addresses on screen are sample data.
Next: staying safe — app lock and recovery code, backup and restore, sync across PCs.

#DariTerm #SSH #terminal
```

**Tags**

```
DariTerm, SSH client, port forwarding, SSH tunnel, ProxyJump, jump host, SSH key, terminal, Windows terminal
```

# 7회 · 안전하게 쓰기: 잠금·백업·동기화 — 유튜브 업로드 자료

- 영상: `build/video/ep7-ko.mp4`(1:56), `build/video/ep7-en.mp4`(1:39) · 음성 Gemini `Kore` · 썸네일 `build/video/ep7-{ko,en}-thumb.png`(1280×720)
- 자막: [ep7-ko.srt](./ep7-ko.srt), [ep7-en.srt](./ep7-en.srt) — 영상에 자막이 이미 들어가 있다. 올리면 검색·번역용으로 쓰인다(화면 자막과 겹치지 않게 "자막 기본 끔" 권장)
- 챕터 시각은 `ep7-{ko,en}-chapters.txt` 를 그대로 붙인다(영상을 다시 만들면 바뀐다 — `node scripts/video/ytdoc.mjs ep7` 로 이 문서를 다시 만든다)
- 공개 범위·업로드는 사용자가 정한다. 다른 제품 이름은 설명 본문에만 쓰고 태그에는 넣지 않는다.
- 이 문서는 `frontend/scripts/video/ytdoc.mjs` 가 대본(`scenes/ep7.mjs` 의 `yt`)으로 만든다 — 고칠 때는 대본을 고친다.

## 한국어

**제목**

```
DariTerm 사용법 7 · 안전하게 쓰기 — 앱 잠금·복구 코드·자동 잠금·백업·복원·여러 PC 동기화
```

**설명**

```
서버 비밀번호와 SSH 키를 안전하게 지키고, PC 를 바꿔도 그대로 쓰는 방법 — 앱 잠금과 복구 코드, 자동 잠금, 백업·복원, git 동기화를 보여 드립니다.

0:00 소개
0:11 앱 잠금·복구 코드
0:41 자동 잠금
0:55 백업·복원
1:10 여러 PC 동기화
1:31 마치며

▶ 이 영상에 나오는 것
- 상태 표시줄의 자물쇠: 연결은 그대로 둔 채 화면만 잠금
- 비밀번호를 잊으면 처음 받은 24자리 복구 코드로 다시 정하기(저장된 계정 유지)
- 설정 > 보안: 입력이 없거나 Windows 잠금·절전이면 자동 잠금, Windows 로그인으로 열기
- 설정 > 백업: 서버 목록·설정·명령 모음 + 암호화된 계정을 파일 하나로, 다른 PC 에서 가져오기
- 설정 > git 동기화: 비공개 저장소에 앱 잠금 비밀번호로 암호화한 파일 하나만 올려 여러 PC 를 맞춤

▶ 설치 (Windows 10/11)
Microsoft Store: https://apps.microsoft.com/detail/9N8WBPMRNBWV
개인 사용 무료 · 업무용은 사용자별 라이선스

※ 이 영상은 Windows 판 기준입니다. 화면의 서버 이름·주소는 예시 데이터이며 실제가 아닙니다.

#DariTerm #SSH #터미널
```

**태그**

```
DariTerm, SSH 클라이언트, 보안, 앱 잠금, 백업, 동기화, 비밀번호 관리, 터미널, Windows 터미널
```

## English

**Title**

```
DariTerm tutorial 7 · Staying safe — app lock, recovery code, auto-lock, backup and restore, sync across PCs
```

**Description**

```
Keep your server passwords and SSH keys safe and take them with you to a new PC: app lock and recovery code, auto-lock, backup and restore, and git sync.

0:00 Intro
0:11 App lock and recovery code
0:34 Auto-lock
0:44 Backup and restore
0:56 Sync across PCs
1:14 Wrap-up

What you will see
- The lock in the status bar hides the screen while connections stay open
- Forgot the password? Reset it with the 24-character recovery code you got at setup (saved accounts are kept)
- Settings > Security: auto-lock when idle or when Windows locks or sleeps; unlock with your Windows sign-in
- Settings > Backup: server list, settings, snippets and encrypted accounts in one file; import it on another PC
- Settings > git sync: a private repository holds a single file encrypted with your app password, keeping several PCs in step

Get it (Windows 10/11)
Microsoft Store: https://apps.microsoft.com/detail/9N8WBPMRNBWV
Free for personal use · per-user license for business use

This video shows the Windows version. Server names and addresses on screen are sample data.

#DariTerm #SSH #terminal
```

**Tags**

```
DariTerm, SSH client, security, app lock, backup, sync, password manager, terminal, Windows terminal
```

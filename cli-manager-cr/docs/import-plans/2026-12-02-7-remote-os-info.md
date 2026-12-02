# 2026-12-02-7 창 제목 줄에 서버 OS 표시 — SSH 는 창이 열릴 때 백그라운드로, 누르면 지금 창에서 읽어 저장

> 작성: 2026-12-02 · 결정 **D178·D180**(중간 판 D179 는 D180 으로 바뀜) · 적용 대상: git 저장소 1.2.0 에 **2026-12-02-1 → -2 → -3 → -4 → -5 → -6 을 차례로 적용한 상태**
> 이 계획서 하나와 옆 폴더 `2026-12-02-7-remote-os-info/`(도움말 그림 2장)로 적용할 수 있다. 바뀌는 33개 텍스트 파일(수정 28 + 새 파일 5)의 패치가 끝의 **부록**에 있고, 꺼내서 `git apply` 하는 명령이 §C 에 있다. 그림 2장은 §C.1 끝에서 복사한다. §D 는 파일마다 무엇이 왜 바뀌는지의 설명이고, 줄 단위 내용은 부록의 패치가 전부다.

---

## A. 요청

사용자 요청(2026-12-02, 순서대로):

1. "서버의 제목 표시줄에 지금은 ssh 로그인 정보가 나오는데, 옆에 os 정보를 함께 출력할 수 있나? log in 후에 읽어 와서. 처음에는 unknown 이고."
2. "unknown 이거나 서버 버전을 버튼으로 만들고, 클릭하면 현재 본문에서 os 정보를 읽어오는 명령을 실행하면 어때? 눌리면 서버 정보를 읽어올 거냐는 yes or no 창을 띄워서 yes 를 누르면 읽어오게. 읽어온 서버 종류는 저장하고, 다음에 자동으로 읽어오거나 메뉴얼로 읽어오면 update 하게."
3. "버튼을 누르면 **명시적으로 현재 창에서 실행**하도록 해줘. 그래서 **MaxSessions=1 도 문제 없도록**."
4. "os 정보가 **길지 않게** 표시되도록 해줘." → "**"rocky 9.8" 정도로**.." → "**대소문자는 일반적인 OS 정보 출력을 따라** 가면 된다."
5. (처음 판을 빌드해 써 본 뒤) "os 버전을 **처음 접속했을 때, 자동으로 읽어오지 못하는데?**" — 처음 판(D178)은 누를 때만 읽었다.
6. "**자동 읽기를 실패하면 unknown 으로 보여주면 된다.** 수정 후 md 파일 업데이트하고, 컴파일 해줘." → D179(접속 직후 메인 창에 자동 입력).
7. "**ssh 이면 백그라운드로 처리해줘. 메인에서는 아예 실행하지 말고. 메인 창에서는 사용자의 입력으로만 실행하게.** ssh 백그라운드로 버전을 읽어오면 메인 창에 update 해주고." → "ssh 같은 경우 **창이 열릴 때마다 백그라운드에서 한 번** 실행하게 해줘." → "**백그라운드에서 읽어서 os 버전이 바뀌었으면 메인 창에도 알려줘야 한다.**" → **D180**(D179 를 바꿈 — 메인 창 자동 입력은 없앰).

같은 기능이라 계획서는 이 하나로 다시 만들었다. 아래는 최종 상태(D178 + D180)만 적는다.

대상은 창(칸) 머리글 — `● [개발] mds-컴파일 kai@192.168.12.81:22 … ↑0 B ↓99 B` 의 `kai@…:22` 옆이다.

## B. 정한 것 (D178, 백그라운드 읽기 D180)

| 항목 | 결정 |
|---|---|
| 어디에 | 창 머리글의 접속 대상 문자열 **바로 오른쪽** 작은 알약 버튼(포트 포워딩 버튼보다 왼쪽). SSH·텔넷·시리얼. **로컬 터미널에는 없다**(이 PC) |
| 보이는 값 | 저장된 서버면 서버 항목 `os.name` → 이 세션에서 읽은 값(세션 정보 `remoteOs`, 저장 안 하는 즉석 접속용) → 없으면 **`unknown`**(모든 언어 같은 글자, 점선·기울임) |
| 짧게 | os-release 의 `NAME`(낱말 `Linux`·`GNU/Linux` 를 빼고, RHEL·SLES 등은 표로) + `VERSION_ID` — `Rocky 9.8`, `Ubuntu 22.04`, `CentOS 7`, `Debian 12`, `RHEL 9.4`, `Arch`. os-release 가 없으면 uname — `FreeBSD 14.1`, `macOS`, `Linux 3.10`. **대소문자는 OS 가 내는 그대로**. 20글자 상한(넘으면 `…`), 버튼은 최대 16글자 폭 말줄임, 머리글 폭 320px 이하면 숨김 |
| 긴 설명 | `PRETTY_NAME · uname -srm`(예 `Rocky Linux 9.8 (Blue Onyx) · Linux 5.14.0-570.el9.x86_64 x86_64`) — 툴팁에만 |
| 버튼으로 읽기 (메인 창) | 버튼 → 확인 창(보낼 명령 줄을 그대로 보임, [읽기]/[취소]) → [읽기] 면 **지금 창의 셸에 한 줄 입력** → 출력의 `__DT_OS_B__`~`__DT_OS_E__` 사이를 5초 동안 기다려 읽는다. 별도 채널을 열지 않는다 → `MaxSessions 1` 서버·텔넷·시리얼도 같은 방법. **메인 창에 입력하는 것은 이 경우뿐이다** |
| 백그라운드 읽기 (D180, SSH) | SSH 창이 열려 **처음 접속에 성공하면 한 번**(재접속 때는 안 함), 같은 명령을 터미널과 **별개의 exec 채널**로 실행해(PTY 없음, 표준 출력 64KB 까지, 10초) 표지 사이를 같은 규칙으로 읽는다. 메인 창·화면·세션 로그에는 아무것도 없고 알림도 없다. 읽으면 머리글을 바꾸고(remoteOs + session.state), 저장된 서버는 이름·긴 설명이 **바뀌었을 때만** 저장(창을 열 때마다 store.json 을 쓰지 않게). **저장돼 있던 이름과 달라졌으면 메인 창에 노랑 안내 한 줄** `● 서버 OS 가 바뀌었습니다: {이전} → {새 이름}`(화면 출력만, 셸에는 보내지 않음 — 처음 읽은 것·긴 설명만 바뀐 것은 안내 없음). 즉석 접속도 읽는다(저장·안내 없음) |
| 백그라운드 실패 | 채널 거부(`MaxSessions 1` 등)·시간 초과·표지 없음·알 수 없음 → **아무것도 하지 않는다**: 저장된 값이 있으면 그 값, 없으면 `unknown`. 버튼으로 읽으면 된다 |
| 명령 줄 | `` printf '%s\n' __DT_OS_"B"__; grep -sE '^(NAME|VERSION_ID|PRETTY_NAME)=' /etc/os-release; uname -srm; printf '%s\n' __DT_OS_"E"__`` — 앞 공백(bash·zsh 기록 제외 설정이면 기록에 안 남음), 표지를 따옴표로 쪼개 **에코와 구별**, csh·tcsh 를 위해 리다이렉션 없이 `grep -s` |
| 저장 | 저장된 서버면 서버 항목 `os: {name, detail, readAt}` (다시 읽으면 덮어씀) + `store.changed`. 서버 편집으로 저장해도 남는다(편집은 원래 항목을 펼쳐서 덮으므로) |
| 결과 알림 | 성공 ok `서버 OS: {이름} — 서버 항목에 저장했습니다`(즉석 접속은 `서버 OS: {이름}`), 실패 error `서버 OS 를 읽지 못했습니다: {까닭}` |
| 자동으로 읽지 않는 것 | 텔넷·시리얼 — 별개 채널이 없다. 버튼으로만(메인 창에 입력) |
| 고르지 않은 안 | D179: 접속 직후 메인 창에 자동 입력(로그인 스크립트 뒤, tmux 보다 먼저) — 사용자가 "메인에서는 아예 실행하지 말고"로 바꿈 · 재접속 때마다 백그라운드로 다시 읽기 — 사용자가 "창이 열릴 때마다 한 번" · 짧은 이름을 os-release `ID`(소문자 `rocky 9.8`)로 — 사용자가 대소문자는 OS 출력 그대로 라고 함 |
| 한계 | 버튼: 셸이 아닌 상태(vim·less)면 그 프로그램에 글자가 들어간다(확인 창에서 알림). 셸 없는 장비·Windows cmd·PowerShell 은 표지가 안 나와 시간 초과(백그라운드도 같음 — 그대로 둠). 백그라운드 exec 는 서버의 sshd 로그에 명령 실행으로 남는다 |

---

## C. 적용 순서

작업 위치: **git 저장소 최상위**. 이 계획서는 `cli-manager-cr/docs/import-plans/2026-12-02-7-remote-os-info.md`, 그림은 `cli-manager-cr/docs/import-plans/2026-12-02-7-remote-os-info/img/{ko,en}/screen.png` 에 둔다.

### C.0 전제 확인

```powershell
Select-String -Path cli-manager-cr/docs/decisions.md -Pattern '^\| D177 ' | Measure-Object | % Count     # 1 (2026-12-02-6 적용됨)
Select-String -Path cli-manager-cr/docs/decisions.md -Pattern '^\| D178 ' | Measure-Object | % Count     # 0 (아직 안 함)
Test-Path cli-manager-cr/internal/session/osprobe.go                                                       # False
```

### C.1 패치 꺼내기 + 적용 + 그림 복사 (PowerShell)

```powershell
$plan = 'cli-manager-cr/docs/import-plans/2026-12-02-7-remote-os-info.md'
$text = [IO.File]::ReadAllText((Resolve-Path $plan), [Text.Encoding]::UTF8) -replace "`r`n", "`n"
$utf8 = New-Object Text.UTF8Encoding($false)
$rx = [regex]'(?s)<!-- FILE: (?<path>[^ ]+) -->\n~{8}[a-z]*\n(?<body>.*?)\n~{8}\n'
foreach ($m in $rx.Matches($text)) {
  $path = $m.Groups['path'].Value
  [IO.File]::WriteAllText((Join-Path (Get-Location) $path), $m.Groups['body'].Value + "`n", $utf8)
  "{0}  {1}" -f (Get-FileHash $path -Algorithm SHA256).Hash.ToLower(), $path
}
git apply --check --ignore-whitespace remote-os-info.patch
git apply --ignore-whitespace remote-os-info.patch
Remove-Item remote-os-info.patch
# 도움말 그림(창 제목 줄에 OS 알약이 보이는 첫 화면)
foreach ($l in 'ko','en') {
  Copy-Item "cli-manager-cr/docs/import-plans/2026-12-02-7-remote-os-info/img/$l/screen.png" "cli-manager-cr/locales/help/img/$l/screen.png" -Force
}
git status --short   # 수정 29(텍스트 27 + 그림 2) + 새 파일 4
```

bash:

```bash
python3 - <<'PY'   # python3 이 Store 별칭뿐인 Windows 는 python
import re, hashlib
t = open('cli-manager-cr/docs/import-plans/2026-12-02-7-remote-os-info.md', encoding='utf-8').read().replace('\r\n', '\n')
for m in re.finditer(r'(?s)<!-- FILE: (\S+) -->\n~{8}[a-z]*\n(.*?)\n~{8}\n', t):
    p, body = m.group(1), m.group(2) + '\n'
    open(p, 'w', encoding='utf-8', newline='\n').write(body)
    print(hashlib.sha256(body.encode('utf-8')).hexdigest(), p)
PY
git apply --check --ignore-whitespace remote-os-info.patch && git apply --ignore-whitespace remote-os-info.patch && rm remote-os-info.patch
for l in ko en; do cp "cli-manager-cr/docs/import-plans/2026-12-02-7-remote-os-info/img/$l/screen.png" "cli-manager-cr/locales/help/img/$l/screen.png"; done
```

꺼낸 패치의 SHA256 (LF): `887f5eca98e228b36ef6e43bcc19aef80d6a52696ab14cef012af3effd152e8e`

그림의 SHA256:

| 파일 | SHA256 |
|---|---|
| `img/ko/screen.png` → `locales/help/img/ko/screen.png` | `06085eebb1f2a2ffd3d65e0d1eadb00bb0d8649b4737ec7955c54497e9e66cf9` |
| `img/en/screen.png` → `locales/help/img/en/screen.png` | `3eb59bf15f21266a0b1c14485cd4c43893d81a84faa955036506c2b658cd03d8` |

그림을 그 PC 에서 다시 찍어도 된다: `cd cli-manager-cr/frontend; npm run help:capture -- --only screen`(패치가 데모 서버 `web-01` 에 `os` 를 넣어 `Ubuntu 24.04` 로 보인다).

### C.2 검증

```powershell
cd cli-manager-cr
go build ./... ; go vet ./...
go test -race ./...                                  # internal/session 에 새 시험 9개(osprobe_test.go)
cd frontend; npx tsc --noEmit; npm test; cd ..       # 기대 73개 파일 548개 (새 파일 Panes.os.test.tsx 7개)
wails build
```

---

## D. 파일별 설명

### D.1 백엔드

| 파일 | 바뀌는 것 |
|---|---|
| `internal/session/osprobe.go` (**새 파일**) | 명령 줄 `G_cszOsProbeCommand`, 표지 `__DT_OS_B__`·`__DT_OS_E__`, 시한 `g_durOsProbeTimeout`(버튼 5초)·`g_durOsAutoTimeout`(백그라운드 10초, 시험용 변수). `osProbe.feed` — 출력 조각을 모아(64KB 상한) ANSI·CR 을 지운 글에서 표지 사이를 찾으면 한 번 보낸다. `ParseOsProbe` — NAME·VERSION_ID·PRETTY_NAME·uname 줄로 `OsInfo{Name, Detail}`. `ShortOsName`(NAME 표 + `Linux`·`GNU/Linux` 낱말 빼기), `shortUnameName`(Darwin → macOS, `-` 앞, Linux 는 주.부), 20글자 상한 `clipRunes`. **버튼**: `ReadOs` = `startOsProbe`(연결·전송 중·HEX 보기·이미 읽는 중 확인 → 서버 인코딩으로 명령 + CR 을 메인 창에 보냄, 전송량에 듦, 사용자 입력 시각 갱신) + `waitOsProbe`(5초 → remoteOs + session.state). **백그라운드(D180)**: `BackgroundRunner` 인터페이스(`BackgroundOutput(명령, 시한)`), `startBackgroundOs(conn, gen)` — `cfg.AutoReadOs` 이고 연결이 BackgroundRunner 이면 **창마다 한 번**(`osBgDone`) 고루틴에서 `readOsWith`(별개 채널 실행 → 표지 사이 → 파싱) → 아직 같은 연결이면 remoteOs + session.state → `cfg.OnOsRead` — **돌려준 글이 있으면 메인 창에 노랑 안내 한 줄**(`\r\n` + `● …`, 화면 출력만) |
| `internal/session/osprobe_test.go` (**새 파일**) | 9개: 이름 규칙 11가지 + 알 수 없음 · 명령 줄에 표지·리다이렉션 없음, 앞 공백 · **프런트 `OS_PROBE_COMMAND` 와 같은지**(TS 파일을 읽어 비교) · 버튼: 가짜 연결로 실제 흐름(에코 + 두 조각에 걸친 표지 + ANSI 색 → `Rocky 9.8`, 출력은 화면에 그대로) · **백그라운드: 별개 채널로 같은 명령, 메인 창에는 tmux 한 줄만, 화면에도 없음, remoteOs 갱신, 창마다 한 번** · **OnOsRead 가 글을 돌려주면 메인 창에 노랑 `● 서버 OS 가 바뀌었습니다: …` 한 줄, 셸에는 보내지 않음** · **백그라운드 채널 거부면 오류로만 알리고 remoteOs 비어 있음·메인 창 입력 없음, 표지 없는 출력은 오류** · **끄거나 BackgroundRunner 가 아니면(텔넷·시리얼) 아무것도 안 함** · 버튼 시간 초과 뒤 다시 읽기, 닫힌 세션 오류 |
| `internal/session/session.go` | `Session.osProbe`·`osBgDone` 필드, 읽기 루프에서 글자로 푼 출력마다 `feedOsProbe`(로그인 스크립트 다음), `connect` 끝(읽기 루프를 띄운 뒤)에서 `startBackgroundOs(conn, iGen)` |
| `internal/session/types.go` | `Info.M_szRemoteOs` (`remoteOs`, 비면 싣지 않음), `OpenConfig.AutoReadOs`·`OnOsRead func(OsInfo, error) string`(돌려준 글 = 메인 창 안내) |
| `internal/sshconn/exec.go` (**새 파일**) | `Conn.OutputTimeout(명령, 시한)` — exec 채널(PTY 없음), 표준 출력 64KB 까지(`limitedBuffer`), 시한이면 채널을 닫고 `ErrExecTimeout`, 종료 코드가 0 이 아니어도 출력이 있으면 돌려줌, 채널 열기 거부는 그 오류 |
| `internal/app/ssh_app.go` | `sshSession.BackgroundOutput` → `conn.OutputTimeout` (session.BackgroundRunner) |
| `internal/app/channels_session.go` | `hostOsRecord{name, detail, readAt}`, `hostRecord.M_pOs`(`os`). 채널 `session.readOs` — `ReadOs` 뒤 저장된 서버면 `patchHost(id, {"os": …})`(store.changed), 결과를 돌려준다. `openSession` — **SSH 면 `AutoReadOs`**(즉석 접속 포함), 저장된 서버면 `OnOsRead` 가 성공이고 이름·긴 설명이 저장된 것과 **다를 때만** patchHost(실패는 무시), 저장돼 있던 **짧은 이름이 달라졌으면** `be.os.changed` 글을 돌려준다(메인 창 안내) |

### D.2 화면

| 파일 | 바뀌는 것 |
|---|---|
| `frontend/src/lib/osProbe.ts` (**새 파일**) | `OS_PROBE_COMMAND`(확인 창에 보일 명령, 백엔드와 같아야 함), `hasOsButton`(로컬 제외), `shownOs`(서버 항목 → 세션 → 없음) |
| `frontend/src/screens/Panes.tsx` | `PaneOsButton` — 이름/`unknown`/읽는 중 `…`, 툴팁 여러 줄(이름·긴 설명·읽은 때·누르기 안내), 연결 안 됐으면 비활성, 확인 창(`detail` 에 명령) → `session.readOs` → 알림. 머리글에서 접속 대상 바로 뒤에 둔다. 백그라운드 결과는 session.state(remoteOs)·store.changed(서버 항목)로 와서 따로 할 일이 없다 |
| `frontend/src/styles/app.css` | `.pane-os`(18px 알약, 최대 16ch 말줄임, `unknown` 점선·기울임, 320px 이하 칸에서 숨김) |
| `frontend/src/ipc/types.ts` | `SessionInfo.remoteOs?`, `HostOs`, `Host.os?` |
| `frontend/src/ipc/fakeBackend.ts` | 가짜 `session.readOs`(명령과 결과를 터미널에 보이고 서버 항목에 저장) — 개발 서버·그림 찍기용 |
| `frontend/scripts/help-capture.mjs` | 데모 서버 `web-01` 에 `os`(`Ubuntu 24.04`) — 도움말 첫 화면 그림에 OS 가 보이게 |
| `frontend/src/screens/Panes.os.test.tsx` (**새 파일**) | 7개: 값 고르기 순서 · 로컬 없음 · unknown → 확인 창(제목·버튼·명령) → `session.readOs` → ok 알림 · 취소면 안 보냄 · 저장된 값과 툴팁 · 연결 안 됐으면 비활성이지만 값은 보임 · 실패 알림 |

### D.3 문구 — `locales/*.json` (10개 언어)

새 키 20개. 화면 13개(`pane.trafficTitle` 뒤): `pane.osUnknown`(모든 언어 `unknown`) · `pane.osTitle` · `pane.osTitleUnknown` · `pane.osReadAt` · `pane.osClick` · `pane.osNeedConnect` · `pane.osReading` · `os.confirmTitle` · `os.confirmBody` · `os.confirmOk` · `os.saved` · `os.read` · `os.failed`. 백엔드 7개(`be.serial.notConnected` 뒤): `be.os.notConnected` · `be.os.busy` · `be.os.running` · `be.os.sendFailed` · `be.os.timeout` · `be.os.unknown` · `be.os.changed`(`서버 OS 가 바뀌었습니다: {old} → {new}`).

### D.4 명세·도움말·기록

| 파일 | 바뀌는 것 |
|---|---|
| `spec/ui/panes.md` | §2.1 머리글 순서에 서버 OS 버튼, 새 §2.8 "서버 OS 표시·읽기"(언제·값·모양·툴팁·확인 창·결과·SSH 는 창이 열릴 때 백그라운드로) |
| `spec/behavior/session.md` | §1 세션 정보 `remoteOs`, 새 §5.2 "서버 OS 읽기"(왜 지금 창에서·보내는 글·읽기·짧은 이름 규칙과 표·긴 설명·반영·오류·**메인 창 입력은 버튼뿐**·**백그라운드 읽기**·한계) |
| `spec/ipc.md` §2 | `session.readOs` |
| `spec/data/store.md` §3 | 서버 항목 `os`(SSH 는 창이 열릴 때 백그라운드로 읽어 바뀌면 덮어씀) |
| `locales/help/ko.md`·`en.md` | "탭·창 나누기" 아래 소제목 "서버 OS 보기" / "Server OS"(SSH 는 백그라운드 자동, 못 읽으면 그대로) |
| `locales/help/img/{ko,en}/screen.png` | 첫 화면 그림 다시 찍음(제목 줄에 `Ubuntu 24.04`) — 패치에 없고 옆 폴더에서 복사(§C.1) |
| `docs/decisions.md` D178·D179(취소선, D180 으로 바뀜)·D180, `CHANGELOG.md` 미배포 "새 기능" 첫 줄, `CLAUDE.md` 계획서 인덱스 | — |

---

## E. 검증 (원본 PC 에서 한 것)

- 작업 폴더 = git 1.2.0 + 2026-12-02-1~6 적용 상태(로컬 git `cf95f2b`).
- `go build`·`go vet` 오류 없음, `go test ./...` 통과(새 시험 9개 포함). `-race` 는 gcc 가 없어 못 돌렸다.
- `npx tsc --noEmit` 오류 없음, vitest 73개 파일 548개 통과.
- `wails build` 성공(`build/bin/dariterm.exe`).
- 화면: vite + 가짜 백엔드 + Edge 로 도움말 첫 화면을 찍어 제목 줄의 `deploy@10.0.0.11:22` 옆에 `Ubuntu 24.04` 알약이 보이는 것을 확인(옆 폴더 그림).
- **하지 못한 것**: 실제 서버에서의 확인 — 버튼 읽기, 백그라운드 exec(`OutputTimeout`), `MaxSessions 1` 서버(이 PC 에 sshd·WSL 없음, 시험은 가짜 연결로), csh·fish·busybox 등 여러 셸에서의 실제 실행.
- 패치 자체 시험: 2026-12-02-6 까지 적용한 사본(로컬 git `cf95f2b` 를 꺼낸 것)에 이 계획서와 옆 폴더만 넣고 §C.1 실행 → 원본 PC 와 바뀐 파일 모두 같음.

## F. 적용 뒤 수동 확인

| # | 조작 | 기대 |
|---|---|---|
| 1 | OS 를 아직 모르는 저장된 Linux 서버(SSH) 창을 연다 | 처음엔 점선 알약 `unknown`, 곧(보통 1초 안) `Rocky 9.8` 처럼 바뀐다. **터미널에는 아무것도 입력되거나 찍히지 않는다**, 알림 없음. 서버 항목에 저장된다 |
| 2 | 1 의 서버에 tmux 세션 유지가 켜져 있을 때 | 같음(메인 창에는 tmux 한 줄만) |
| 3 | 셸 프롬프트에서 알약을 누름 | 확인 창 "서버 OS 읽기" — 본문 안내와 상세 상자에 보낼 명령 줄. [취소] 면 아무 일도 없다 |
| 4 | 3 에서 [읽기] | 터미널에 명령 줄과 결과가 보이고 알림 "서버 OS: Rocky 9.8 — 서버 항목에 저장했습니다" |
| 5 | 창을 닫고 같은 서버 창을 다시 연다 | 처음부터 `Rocky 9.8`. 백그라운드로 다시 읽지만 값이 같으면 저장하지 않는다(툴팁의 "읽은 때" 그대로) |
| 5a | 연결을 끊었다 다시 연결(재접속) | 백그라운드로 다시 읽지 않는다(창마다 한 번) |
| 5b | `/etc/ssh/sshd_config` 에 `MaxSessions 1` 인 서버의 창을 연다 | 백그라운드는 거부되어 `unknown`(또는 저장된 값) 그대로, 알림 없음. 버튼으로 읽으면 메인 창에서 읽힌다 |
| 5c | 셸이 없는 SSH 장비(스위치 CLI 등) | 화면에 아무것도 나오지 않고 `unknown` 그대로 |
| 5d | 저장된 OS 가 `CentOS 7` 인 서버(store.json 의 그 서버 `os.name` 을 고쳐 흉내 내도 됨)의 창을 연다 | 곧 메인 창에 노랑 `● 서버 OS 가 바뀌었습니다: CentOS 7 → Rocky 9.8` 한 줄, 알약이 `Rocky 9.8`. 셸에는 아무것도 입력되지 않는다 |
| 6 | vim 을 띄운 채로 알약을 눌러 [읽기] | 5초 뒤 알림 "서버 OS 를 읽지 못했습니다: 5초 안에 결과가 오지 않았습니다 …"(vim 에 글자가 들어갔으므로 `:q!` 로 나온다). 저장된 값은 그대로 |
| 7 | 텔넷·시리얼(셸이 있는 장비) | 자동으로 읽지 않는다. 버튼으로는 같은 동작. 시리얼의 Enter 설정(CR/LF/CRLF)대로 보낸다 |
| 8 | 로컬 터미널 | 알약이 없다 |
| 9 | 칸을 좁게 나눔(머리글 320px 이하) | 알약이 숨는다 |
| 10 | 빠른 접속(저장 안 한 SSH 서버) | 백그라운드로 읽어 알약이 바뀐다(저장 안 함). 버튼으로 읽으면 알림은 "서버 OS: {이름}" |
| 11 | 서버 편집으로 그 서버를 저장 | 읽은 OS 가 그대로 남는다 |

---

## G. 부록 — 패치 전문

`<!-- FILE: 경로 -->` 다음의 `~~~~~~~~` 사이가 패치 전부다(저장소 최상위 기준). §C.1 로 꺼낸다.

<!-- FILE: remote-os-info.patch -->
~~~~~~~~diff
diff --git a/cli-manager-cr/CHANGELOG.md b/cli-manager-cr/CHANGELOG.md
index c503fab..7bd8be7 100644
--- a/cli-manager-cr/CHANGELOG.md
+++ b/cli-manager-cr/CHANGELOG.md
@@ -8,6 +8,7 @@
 ## 미배포 (2026-12-02 작업분, 버전 미정)
 
 ### 새 기능
+- **창 제목 줄에 서버 OS 를 보인다**: `사용자@주소:포트` 옆에 `Rocky 9.8` 처럼 짧게(처음에는 `unknown`). 누르고 확인하면 지금 창의 셸에 명령을 입력해 읽고(별도 연결을 열지 않아 세션을 하나만 허용하는 서버도 된다), 서버 항목에 저장해 다음 접속부터 바로 보인다. 다시 누르면 새로 읽는다. SSH·텔넷·시리얼. SSH 는 창이 열릴 때 백그라운드에서 한 번 자동으로 읽는다 — 창에는 아무것도 입력되지 않는다(못 읽으면 그대로). 저장돼 있던 OS 와 달라졌으면 창에 "서버 OS 가 바뀌었습니다: 이전 → 새 이름" 을 알린다. (D178·D180)
 - **끊긴 파일 전송을 이어서 보낸다**: 올리기·받기·끌어 놓기 복사가 연결 끊김으로 중단되면 임시 파일을 남기고, 같은 파일을 같은 곳에 다시 보내면 "이어서 전송 / 지우고 새로 전송"을 묻는다. 이어 보낼 때는 남은 파일의 끝부분이 원본과 같은지 먼저 확인하고, 끝나면 checksum 으로 원본과 같은지 확인한다(다르면 실패 처리하고 받은 파일을 지움). 서버에서 checksum 을 계산할 수 없으면 확인할지 묻는다. 남은 파일이 1MB 이하이면 묻지 않고 처음부터 보낸다. 서버 → 서버 복사는 잇지 않는다. (D176)
 - **전송 목록에 [취소] 버튼**: 파일 패널의 올리기·받기를 도중에 멈출 수 있다. 취소하면 쓰던 임시 파일을 지우고, 함께 시작한 남은 파일도 보내지 않는다. (D176)
 - **DariTerm 은 한 번에 하나만 실행된다**: 이미 떠 있을 때 다시 실행하면 떠 있던 창이 앞으로 온다. 두 개가 함께 떠서 서버 목록·보관함의 변경이 서로 지워지던 문제를 막는다(이 버전부터 — 1.2.0 이하와 함께 띄우는 경우는 막지 못한다). (D174, KI-014)
diff --git a/cli-manager-cr/CLAUDE.md b/cli-manager-cr/CLAUDE.md
index ea8ffc5..cc13995 100644
--- a/cli-manager-cr/CLAUDE.md
+++ b/cli-manager-cr/CLAUDE.md
@@ -49,7 +49,7 @@
 | [CHANGELOG.md](./CHANGELOG.md) | 버전 이력 (배포할 때마다 한 절) |
 | [.claude/skills/dariterm-release/SKILL.md](./.claude/skills/dariterm-release/SKILL.md) | **배포 절차 skill** (`dariterm-release`): 검증 → 성격별 커밋 → 버전 올림·MSIX·설치 파일 → 배포 문서·스토어 문구·설명서·도움말 → push → 릴리스 저장소 게시(Chrome)·확인 → Partner Center 제출 안내 (1.2.0 배포에서 검증, D161·D166) |
 | [docs/releases/](./docs/releases/1.2.0.md) | 버전별 배포 안내(배포 파일·SHA256·설치·업그레이드·배포 전 확인). 최신 [1.2.0](./docs/releases/1.2.0.md) (D161, 2026-11-28, MSIX + 설치 파일, 같은 날 SSH 키 D162·시리얼 HEX D163·XMODEM D164 를 넣어 다시 만듦 D166, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.1.0](./docs/releases/1.1.0.md) (D123-1, 2026-11-25 에 11-25 변경을 합쳐 다시 만듦 D133, MSIX 만, 2026-11-25 스토어 제출·인증 끝남), 이전 [1.0.0](./docs/releases/1.0.0.md) (D106-1) |
-| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014). [2026-12-02-4](./docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md): **클립보드를 다른 프로그램이 잠깐 잡고 있으면 최대 0.5초 기다렸다 연다** — 복사 직후 붙여넣기가 가끔 비던 것·클립보드 시험이 흔들리던 것(D175, KI-013). [2026-12-02-5](./docs/import-plans/2026-12-02-5-sftp-resume.md): **끊긴 파일 전송을 이어 보내기**(같은 파일을 다시 보내면 묻는다 → 끝 10K 확인 → 끝나면 checksum, 서버에서 못 구하면 묻는다) + 전송 목록 [취소] 버튼(D176). [2026-12-02-6](./docs/import-plans/2026-12-02-6-ssh-key-fallback-reason.md): **SSH 키 로그인이 안 돼 비밀번호로 넘어갈 때 까닭을 비밀번호 창에**(거부 → 제목 표시줄 우클릭으로 등록 안내) + 키를 못 읽으면 비밀번호로 넘어감(D177) |
+| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014). [2026-12-02-4](./docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md): **클립보드를 다른 프로그램이 잠깐 잡고 있으면 최대 0.5초 기다렸다 연다** — 복사 직후 붙여넣기가 가끔 비던 것·클립보드 시험이 흔들리던 것(D175, KI-013). [2026-12-02-5](./docs/import-plans/2026-12-02-5-sftp-resume.md): **끊긴 파일 전송을 이어 보내기**(같은 파일을 다시 보내면 묻는다 → 끝 10K 확인 → 끝나면 checksum, 서버에서 못 구하면 묻는다) + 전송 목록 [취소] 버튼(D176). [2026-12-02-6](./docs/import-plans/2026-12-02-6-ssh-key-fallback-reason.md): **SSH 키 로그인이 안 돼 비밀번호로 넘어갈 때 까닭을 비밀번호 창에**(거부 → 제목 표시줄 우클릭으로 등록 안내) + 키를 못 읽으면 비밀번호로 넘어감(D177). [2026-12-02-7](./docs/import-plans/2026-12-02-7-remote-os-info.md): **창 제목 줄에 서버 OS**(`Rocky 9.8` 처럼 짧게, 처음엔 `unknown`) — 누르고 확인하면 **지금 창의 셸에** 명령을 입력해 읽고(별도 채널 없음 → MaxSessions=1 서버도 됨) 서버 항목 `os` 에 저장(D178). SSH 는 창이 열릴 때 **백그라운드(별개 exec 채널)** 에서 한 번 읽어 바뀌면 갱신하고(달라졌으면 메인 창에 안내 한 줄) 메인 창에는 입력하지 않는다, 못 읽으면 그대로(D179 → D180) |
 | [docs/host-settings/](./docs/host-settings/README.md) | 빌드 PC 에 설치한 도구(NSIS 등), 라이선스 서명 비밀키 위치, 점검·설치 스크립트 |
 | [.claude/known-issues.md](./.claude/known-issues.md) | 알려진 지뢰 |
 
diff --git a/cli-manager-cr/docs/decisions.md b/cli-manager-cr/docs/decisions.md
index c902419..8112654 100644
--- a/cli-manager-cr/docs/decisions.md
+++ b/cli-manager-cr/docs/decisions.md
@@ -206,3 +206,6 @@
 | D175 | 2026-12-02 | **클립보드를 열 때 다른 프로그램이 잡고 있으면 잠깐 기다렸다 다시 연다(KI-013)**: 사용자 요청 "KI-013 도 테스트 해서 수정해줘". 재현: `go test -count=100 ./internal/clipboard/` 에서 `TestClipboardInfoIsFastForText` 가 6번 `empty` 로 실패(패키지 하나만 돌려도). 진단: 쓰기 직후 KakaoTalk(클립보드 기록을 읽는 프로그램)이 클립보드를 열어, 다시 열기가 300번 중 186번 막혔다(보통 0.5ms, 가장 길게 19ms, `OpenClipboard` 오류 "Access is denied"). `openClip` 은 쉬지 않고 10번만 다시 시도해 몇 µs 만에 포기했고, `GetInfo` 는 읽기 오류를 "비어 있음"으로 판정했다 — 시험만이 아니라 앱의 붙여넣기(clip.info·clip.read)도 복사 직후에 같은 이유로 빈 결과가 날 수 있었다. 고침(`internal/clipboard/clipboard_windows.go`): 5ms 간격으로 최대 0.5초 다시 시도(`g_cdurOpenRetry`·`g_cdurOpenTimeout`), 열린 클립보드는 연 스레드에 묶이므로 닫을 때까지 `runtime.LockOSThread`. 시험 2개(다른 스레드가 자기 창으로 60ms 잡아도 기다려 읽음, 0.8초 잡으면 약 0.5초에 오류) — 고치기 전 코드에서는 둘 다 실패. 고친 뒤 100번 반복·다른 프로세스가 클립보드를 계속 읽는 동안 40번 반복·`go test ./...` 3번 모두 통과 | 시험만 따로 돌리기(`-p 1`)·시험 쪽 재시도는 고르지 않았다 — 원인이 다른 프로그램이라 `-p 1` 로도 실패했고, 앱의 붙여넣기도 같은 경로를 쓴다. 기다리는 시간은 못 열 때만 생기고 최대 0.5초(붙여넣기가 멈춘 듯 보이지 않을 만큼, 잰 최댓값 19ms 의 25배). 계획서 docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md |
 | D176 | 2026-12-02 | **끊긴 파일 전송을 이어 보낸다 + 전송 목록에 [취소]**: 사용자 질문 "현재는 파일을 올리다 중단되면 삭제하고 있다. resume 하게 하려면?" 에 방법을 답한 뒤 사용자가 정함 — ① 사용자가 취소하면 삭제(끊김·오류면 남김) ② "다시 시도" 버튼 없음 ③ 이어 보낼 파일이 있으면 창으로 묻는다(이어서 전송 / 지우고 새로 전송) ④ 1MB 보다 크면 끝 10K 를 버리고 다시 쓰되 그 10K 가 원본과 같은지 확인 ⑤ 이어 보냈으면 끝에 checksum 확인 — 서버에서 `sha256sum` 을 실행(A), 안 되면 모달(양쪽 크기 표시)로 묻고 확인하면 다시 읽어 계산(B), 확인하지 않으면 확인 없이 완료 ⑥ checksum·크기가 다르면 실패 + 삭제 ⑦ 여러 파일은 "남은 파일에도 같게 적용", 모달 중 끊김·앱 닫힘은 남김, A 가 안 된 연결은 다시 시도 안 함 ⑧ [올리기] 경로("전송" 상자)에 취소 추가. 구현: `internal/sftpfs/resume.go` `resumeCopy`(업로드·다운로드·끌어 놓기 복사가 공통으로 씀) — 임시 이름의 8자리를 무작위 대신 SHA-256(원본 파일시스템 키·경로·크기·수정 시각) 앞 4바이트로(`resumePartPath`), `Backend` 에 `OpenReadAt`·`OpenWriteAt`, 서버 checksum 은 `remoteHash`(같은 SSH 연결의 exec 채널, `sshconn.Conn.Output`), 질문은 기존 `ui.request` 에 kind `resume`·`verify`(전송 중 그 파일 차례에 묻는다), 전송 큐 취소 `CancelTransfer`(`sftp.cancelTransfer`), 전송 정보에 `phase`(verify). 끝 10K 확인이 뜻이 있는 근거: SFTP 클라이언트를 동시 쓰기 옵션 없이 만들어(`sshconn/sftp.go`) pkg/sftp v1.13.13 이 조각마다 응답을 받고 다음을 보내므로 임시 파일 중간에 빈 곳이 생기지 않는다. Go 시험 21개(`resume_test.go` — 끊김 뒤 잇기·새로 보내기·답 없음·끝 다름·checksum 다름·서버 계산 없음 → 묻기·1MB 이하·원본 바뀜·취소 삭제·실제 SFTP 파이프 올리기/받기·큐 취소·복사 작업 올리기/받기), 화면 시험 6개(`Resume.test.tsx`), 문구 19개 × 10개 언어 | 답이 없던 항목은 권장안으로 정함: 끝 10K 가 다르면 알리고 처음부터, 1MB 이하는 묻지 않고 처음부터, 받기·끌어 놓기 복사도 같은 규칙. 처음 제안한 "시작 전에 검사해 한 번에 묻기(2단계 호출)" 대신 전송 중에 묻는다 — 폴더는 시작 전에 서버의 임시 파일을 모두 찾아야 하고(파일마다 조회), checksum 질문은 어차피 전송 중에 물어야 해 같은 장치를 썼다. 서버 → 서버 복사는 잇지 않는다(이 PC 의 임시 사본을 끝나면 지우는 구조). 편집 뒤 다시 올리기·붙여넣기용 `dt-` 올리기도 잇지 않는다(이름이 매번 다름). 남는 것: 원본이 바뀐 뒤 버려진 예전 임시 파일은 자동으로 치우지 않는다(파일 목록에 보이므로 직접 지운다), B 확인 중에는 진행률 없이 "확인 중"만 보인다, 앱 화면에서 두 창이 실제로 뜨는 것은 계획서 §F. 실제 서버 확인(2026-12-02, Linux 5.14 el9·coreutils 8.32, 64MB·150MB 더미, 실서버 시험 `realserver_test.go` 8가지 — SSH 연결을 실제로 끊음): 남은 임시 파일이 원본 앞부분과 같음(빈 곳 없음), 이어 올리기 진행 시작 = 남은 크기 − 10240, 서버 `sha256sum` 1번, 앞부분 망가짐 → checksum 실패·삭제·기존 대상 그대로, 끝부분 망가짐 → 알리고 처음부터, 새로 전송, 답 없음 → 남김, 서버 계산 불가 → 묻고 다시 읽어 확인, 전송 목록 취소 → 서버에 아무것도 안 남음, 이어 받기 모두 통과. 계획서 docs/import-plans/2026-12-02-5-sftp-resume.md |
 | D177 | 2026-12-02 | **SSH 키 로그인이 안 돼 비밀번호로 넘어갈 때 까닭을 비밀번호 창에 보인다 + 등록 메뉴 위치를 "제목 표시줄 우클릭"으로 적는다**: 사용자 보고 "kai-test-vm-02 에 key 를 설정했는데 log-in 할 때마다 비번을 묻는다" — 원인은 서버가 samsung-key 를 받지 않음(공개 키 미등록 추정, 이 서버의 공개 키 로그인 자체는 정상), 키 계정이라 물은 비밀번호도 저장하지 않음(D172). 앱은 그 까닭을 어디에도 보이지 않았다. 사용자 요청: "key 로그인이 실패해서 password 로그인한다고 알려줘. key 가 없어서 실패하면 등록하라고도", "왜 password log-in 하는지 알 수가 없잖아", "암호를 묻는 창에 정보로 알려줘", "key log in 이 실패했다는 정보가 password log in 할 때 함께 나오는 것이 명확", "모호하게 하지 말고 제목 표시줄에서 우클릭하라고 명시적으로". 구현: `internal/sshconn/keywatch.go` `keyWatch` — x/crypto v0.59 는 키마다 서버에 먼저 묻고(publickey 질의) 서버가 받을 때만 서명하므로, 서명기를 감싸(MultiAlgorithmSigner·AlgorithmSigner 를 그대로 살려 RSA SHA-2 선택 유지) 서명 여부로 거부를 안다. 까닭 5가지: 거부(등록 안내) · 서버가 publickey 를 안 받음 · 쓸 키 없음 · 개인 키를 못 읽음 · 부분 성공(키 확인 뒤 비밀번호 더 요구). `Prompter.Password` 에 까닭 인자, `ui.request password` 에 `reason`, 비밀번호 창 위쪽 안내 상자. 저장된 비밀번호로 넘어가 창이 안 뜨면 터미널에 한 번. 함께 고침: 개인 키를 읽지 못하면(형식 오류·키 암호 3번 틀림) 접속이 "no key found" 로 끝나던 것을 명세(protocols.md §2.2 1 "이 방법은 건너뜀")대로 비밀번호로 넘어가게. "우클릭 > 공개 키를 이 서버에 등록…" 이 모호하다는 지적으로 `be.ssh.pwNotSavedKey`·`key.publicHelp`·도움말·시나리오를 "SSH 창 맨 위의 제목 표시줄을 우클릭" 으로(터미널 안 우클릭은 기본 설정에서 붙여넣기). Go 시험 11개(`keywatch_test.go`, 시험 서버로 거부·publickey 없음·키 없음·못 읽음·부분 성공·키 통과·비밀번호 전용·저장된 비밀번호·RSA SHA-2), 화면 시험 2개, 문구 6개 추가 + 2개 고침 × 10개 언어 | 터미널에만 알리는 안은 고르지 않았다(사용자: 창에 함께 나와야 명확). 창이 뜰 때 터미널에도 같은 줄을 내는 안은 중복이라 뺐다. "공개 키 미등록"은 클라이언트가 확정할 수 없다(서버의 권한·StrictModes·AuthorizedKeysFile 설정으로도 거부된다) — 그래서 "등록되어 있지 않은 것 같습니다" 로 적었다. 계획서 docs/import-plans/2026-12-02-6-ssh-key-fallback-reason.md |
+| D178 | 2026-12-02 | **창 머리글(제목 줄)에 서버 OS 를 보이고, 누르면 지금 창에서 읽는다**: 사용자 요청 "서버의 제목 표시줄에 ssh 로그인 정보 옆에 os 정보를 함께, log in 후에 읽어 와서, 처음에는 unknown" → "unknown 이거나 서버 버전을 버튼으로 만들고, 클릭하면 yes/no 창, yes 면 읽어 오게. 읽어 온 서버 종류는 저장하고 다시 읽으면 update" → "버튼을 누르면 명시적으로 현재 창에서 실행하도록 해줘. 그래서 MaxSessions=1 도 문제 없도록" → "os 정보가 길지 않게", "Rocky 9.8 정도로", "대소문자는 일반적인 OS 정보 출력을 따라". 구현: `internal/session/osprobe.go` `Session.ReadOs` — 셸에 한 줄(앞 공백으로 셸 기록 제외, 표지는 따옴표로 쪼개 에코와 구별, csh·tcsh 를 위해 리다이렉션 없이 `grep -s`)을 입력하고 출력에서 `__DT_OS_B__`~`__DT_OS_E__` 사이를 5초 동안 기다려 읽는다. 짧은 이름은 os-release 의 NAME(낱말 Linux·GNU/Linux 를 빼고 RHEL·SLES 등은 표로) + VERSION_ID, 없으면 uname(FreeBSD 14.1, macOS, Linux 3.10), 20글자 상한. 긴 설명(PRETTY_NAME · uname -srm)은 툴팁. 채널 `session.readOs`, 서버 항목 `os {name, detail, readAt}`(patchHost + store.changed), 세션 정보 `remoteOs`(즉석 접속용). 프런트 `PaneOsButton`(최대 16글자 말줄임, 320px 이하 칸은 숨김), 확인 창에 보낼 명령 그대로. SSH·텔넷·시리얼(로컬 없음). Go 시험 5개(이름 규칙 11가지·에코에 표지 없음·프런트 명령과 같음·조각난 표지와 ANSI·시간 초과 뒤 다시), 화면 시험 7개, 문구 19개 × 10개 언어 | 접속할 때 SSH 별도 채널(exec)로 자동으로 읽는 안은 고르지 않았다 — 사용자가 "현재 창에서 실행", MaxSessions=1 서버에서 채널이 거부된다. 셸에 자동으로 입력하는 안도 사용자가 모르는 입력이 되어 빼고, 누를 때만 읽는다. 짧은 이름을 os-release ID(소문자 rocky 9.8)로 하는 안은 사용자 지시("대소문자는 일반적인 OS 정보 출력")로 NAME 기반으로 바꿨다. Windows cmd·PowerShell·셸 없는 장비는 표지가 나오지 않아 시간 초과로 끝난다(알림). 계획서 docs/import-plans/2026-12-02-7-remote-os-info.md |
+| D179 | 2026-12-02 | ~~**서버 OS 를 처음 접속할 때 자동으로 읽는다 (D178 보완)**~~ — **같은 날 D180 으로 바뀜(메인 창 자동 입력은 없앰)**: 사용자 지적 "os 버전을 처음 접속했을 때 자동으로 읽어오지 못하는데?"(D178 은 누를 때만 읽었다), 이어서 "자동 읽기를 실패하면 unknown 으로 보여주면 된다". 구현: 저장된 SSH 서버이고 서버 항목에 `os` 가 없으면 `OpenConfig.AutoReadOs`·`OnOsRead`(app 이 성공만 patchHost) — `Session.startAutoOs` 가 접속 후 처리 시점(`scheduleStartup`, 로그인 스크립트가 끝난 뒤)에 명령을 **tmux 한 줄·자동 실행 명령보다 먼저** 지금 창에 보내고 15초 기다린다(셸이 뜨기 전에 미리 입력되므로 손으로 읽을 때의 5초보다 길게). 세션마다 한 번, 사용자 입력으로 치지 않음, 알림 없음. 실패하면 아무것도 저장하지 않아 `unknown` 그대로이고 다음 접속 때 다시 읽는다. Go 시험 3개 추가(tmux 보다 먼저·한 번만, 끈 세션은 보내지 않음, 시간 초과 뒤 버튼 읽기) | 텔넷·시리얼은 자동으로 읽지 않는다 — 텔넷은 접속 직후가 로그인 프롬프트일 수 있어 명령이 사용자 이름으로 들어가고, 시리얼은 장비 콘솔이 많다. 실패를 기록해 다시 자동으로 읽지 않는 안은 사용자 지시("실패하면 unknown 으로")에 따라 고르지 않았다 — 셸이 없는 SSH 장비(스위치 등)는 접속할 때마다 명령 한 줄이 입력되고 그 장비의 오류가 한 줄 보인다. 설정으로 끄는 항목은 두지 않았다. 계획서 docs/import-plans/2026-12-02-7-remote-os-info.md(D178 과 한 계획서) |
+| D180 | 2026-12-02 | **SSH 는 서버 OS 를 창이 열릴 때 백그라운드(별개 exec 채널)에서 한 번 읽는다 — 메인 창에는 사용자가 누를 때만 입력 (D179 를 바꿈)**: D179(접속 직후 메인 창에 자동 입력)를 써 본 사용자 지시 "ssh 이면 백그라운드로 처리해줘. 메인에서는 아예 실행하지 말고. 메인 창에서는 사용자의 입력으로만 실행하게. ssh 백그라운드로 버전을 읽어오면 메인 창에 update 해주고", 이어서 "ssh 같은 경우 창이 열릴 때마다 백그라운드에서 한 번 실행하게 해줘". 구현: `sshconn.Conn.OutputTimeout`(새 `internal/sshconn/exec.go` — exec 채널, 표준 출력 64KB 까지, 시한이면 채널을 닫고 ErrExecTimeout, 종료 코드가 0 이 아니어도 출력이 있으면 돌려줌), `sshSession.BackgroundOutput`(session.BackgroundRunner), `Session.startBackgroundOs` — 처음 접속에 성공하면(창마다 한 번, `osBgDone`) 같은 명령을 별개 채널로 실행해 표지 사이를 읽고(10초) remoteOs·session.state 갱신 → `OnOsRead`. app 은 SSH 면 저장 여부와 관계없이 `AutoReadOs`, 저장된 서버는 이름·긴 설명이 바뀌었을 때만 patchHost(창을 열 때마다 store.json 을 다시 쓰지 않게). 이어서 사용자 지시 "백그라운드에서 읽어서 os 버전이 바뀌었으면 메인 창에도 알려줘야 한다" — `OnOsRead` 가 안내 글을 돌려주면 세션이 메인 창(화면)에 노랑 안내 한 줄 `● 서버 OS 가 바뀌었습니다: {old} → {new}`(`be.os.changed`, 10개 언어)을 쓴다. 저장돼 있던 짧은 이름과 다를 때만(처음 읽은 것·긴 설명만 바뀐 것·즉석 접속은 안내 없음), 셸에는 보내지 않는다. D179 의 메인 창 자동 입력(`startAutoOs`, `scheduleStartup` 의 호출)은 없앴다. 버튼(`session.readOs`)은 그대로 메인 창에 입력. 실패(MaxSessions 1 로 채널 거부·시간 초과·표지 없음)는 아무것도 하지 않음 — 저장된 값 또는 unknown. Go 시험: 자동 읽기 3개를 바꿈(별개 채널로 읽고 메인 창엔 tmux 한 줄만·화면에도 없음·창마다 한 번, 채널 거부면 unknown·메인 창 입력 없음·표지 없는 출력은 오류, 끄거나 BackgroundRunner 가 아니면 아무것도 안 함) + 바뀜 안내 줄 시험 1개 | 재접속 때마다 다시 읽는 안은 사용자 지시("창이 열릴 때마다 한 번")로 고르지 않았다. 텔넷·시리얼은 별개 채널이 없어 백그라운드로 읽지 않는다(버튼으로만). `MaxSessions 1` 서버는 백그라운드로 못 읽으므로 버튼으로 읽는다. exec 채널은 서버의 sshd 로그에 명령 실행으로 남는다. 실제 서버에서 OutputTimeout 을 돌려 보지는 못했다(이 PC 에 sshd 없음). 계획서 docs/import-plans/2026-12-02-7-remote-os-info.md(D178 과 한 계획서) |
diff --git a/cli-manager-cr/frontend/scripts/help-capture.mjs b/cli-manager-cr/frontend/scripts/help-capture.mjs
index 3a24615..b104149 100644
--- a/cli-manager-cr/frontend/scripts/help-capture.mjs
+++ b/cli-manager-cr/frontend/scripts/help-capture.mjs
@@ -105,6 +105,8 @@ function demoData(lang, theme, cred) {
         baseHost(ID.web, {
           groupId: ID.gSvc, alias: 'web-01', host: '10.0.0.11', username: 'deploy', credentialId: cred.deploy, env: 'prod', tags: ['web'], favorite: true,
           lastUsedAt: now - 60_000, notes: tx.webNote, sort: 1,
+          // 창 제목 줄의 서버 OS(D178)가 "unknown" 대신 읽은 값으로 보이게.
+          os: { name: 'Ubuntu 24.04', detail: 'Ubuntu 24.04 LTS · Linux 6.8.0-45-generic x86_64', readAt: now - 3_600_000 },
           proxy: { type: 'command', host: '', port: 0, username: '', command: 'ssh -W %h:%p bastion.example.com' },
           forwards: [
             { id: randomUUID(), type: 'L', bindHost: '127.0.0.1', bindPort: 15432, destHost: 'db.internal', destPort: 5432 },
diff --git a/cli-manager-cr/frontend/src/ipc/fakeBackend.ts b/cli-manager-cr/frontend/src/ipc/fakeBackend.ts
index 818ba15..591d642 100644
--- a/cli-manager-cr/frontend/src/ipc/fakeBackend.ts
+++ b/cli-manager-cr/frontend/src/ipc/fakeBackend.ts
@@ -4,6 +4,7 @@ import type { Backend, EventHandler, EventName } from './backend';
 import type { CredMeta, SessionInfo, Store, VaultStatus } from './types';
 import { DEFAULT_SETTINGS } from '../lib/defaults';
 import { createFakeSftp } from './fakeSftp';
+import { OS_PROBE_COMMAND } from '../lib/osProbe';
 
 const RECOVERY_ALPHABET = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789';
 
@@ -275,6 +276,21 @@ export function createFakeBackend(): Backend {
     'session.xmodemCancel': () => undefined,
     'session.ack': () => undefined,
     'session.forwards': () => [],
+    // 서버 OS 읽기(D178) 흉내: 지금 창에 명령과 결과를 보이고, 저장된 서버면 서버 항목의 os 에 저장한다.
+    'session.readOs': ([id]) => {
+      const s = sessions.get(String(id));
+      if (!s || s.state !== 'connected') throw new Error('연결되어 있지 않습니다');
+      const os = { name: 'Ubuntu 24.04', detail: 'Ubuntu 24.04 LTS · Linux 6.8.0-45-generic x86_64', readAt: Date.now() };
+      emit('session.data', s.id, `${OS_PROBE_COMMAND}\r\n__DT_OS_B__\r\nNAME="Ubuntu"\r\nVERSION_ID="24.04"\r\nPRETTY_NAME="Ubuntu 24.04 LTS"\r\nLinux 6.8.0-45-generic x86_64\r\n__DT_OS_E__\r\n` + DEMO_PROMPT);
+      const next = { ...s, remoteOs: os.name };
+      sessions.set(s.id, next);
+      emit('session.state', next);
+      if (s.hostId) {
+        store.hosts = store.hosts.map((h) => (h.id === s.hostId ? { ...h, os } : h));
+        emit('store.changed');
+      }
+      return os;
+    },
     'clip.writeText': () => undefined,
     'clip.readText': () => '',
     'clip.info': () => ({ type: 'empty' }),
diff --git a/cli-manager-cr/frontend/src/ipc/types.ts b/cli-manager-cr/frontend/src/ipc/types.ts
index 2feea9d..00dde0e 100644
--- a/cli-manager-cr/frontend/src/ipc/types.ts
+++ b/cli-manager-cr/frontend/src/ipc/types.ts
@@ -73,6 +73,8 @@ export interface Host {
   notes?: string;
   favorite?: boolean;
   lastUsedAt?: number;
+  /** 창 머리글의 [OS 읽기]로 읽은 서버 OS(store.md §3 os, D178). 읽은 적이 없으면 없다. 다시 읽으면 덮어쓴다. */
+  os?: HostOs;
   sort: number;
 }
 
@@ -255,6 +257,18 @@ export interface SessionInfo {
   keepSession?: boolean;
   /** 지금 연결에 설정한 포트 포워딩과 그 결과(session.md §1). 없으면 필드가 없다. */
   forwards?: ForwardInfo[];
+  /** 이 세션에서 [OS 읽기]로 읽은 서버 OS 의 짧은 이름(session.md §1, D178). 저장하지 않는 빠른 접속에서도 보이기 위한 사본. */
+  remoteOs?: string;
+}
+
+/** 서버 항목에 저장한 읽은 OS(store.md §3 hosts[].os, D178). session.readOs 의 결과도 같은 모양이다. */
+export interface HostOs {
+  /** 머리글에 보이는 짧은 이름 — OS 가 내는 대소문자 그대로("Rocky 9.8", "Ubuntu 22.04", "FreeBSD 14.1"). */
+  name: string;
+  /** 긴 설명(PRETTY_NAME · uname -srm). 마우스를 올리면 보인다. */
+  detail?: string;
+  /** 읽은 시각(ms). */
+  readAt: number;
 }
 
 /** 포트 포워딩 하나의 설정 결과(session.md §1 forwards, D136). */
diff --git a/cli-manager-cr/frontend/src/lib/osProbe.ts b/cli-manager-cr/frontend/src/lib/osProbe.ts
new file mode 100644
index 0000000..5b34eed
--- /dev/null
+++ b/cli-manager-cr/frontend/src/lib/osProbe.ts
@@ -0,0 +1,20 @@
+// 창 머리글의 서버 OS 표시·읽기 (ui/panes.md §2.8, D178).
+import type { Host, HostOs, SessionInfo } from '../ipc/types';
+
+/**
+ * 확인 창에 보이는, 지금 창의 셸에 입력할 명령 줄. 백엔드 `internal/session/osprobe.go` 의 G_cszOsProbeCommand 와
+ * 같아야 한다(osprobe_test.go 의 TestOsProbeCommandMatchesFrontend 가 확인한다). 앞의 공백은 셸 기록에 남지 않게.
+ */
+export const OS_PROBE_COMMAND = ` printf '%s\\n' __DT_OS_"B"__; grep -sE '^(NAME|VERSION_ID|PRETTY_NAME)=' /etc/os-release; uname -srm; printf '%s\\n' __DT_OS_"E"__`;
+
+/** OS 버튼을 두는 세션인가: 셸에 명령을 입력할 수 있는 원격 세션(SSH·텔넷·시리얼). 로컬 터미널은 이 PC 라 두지 않는다. */
+export function hasOsButton(info: SessionInfo | undefined): boolean {
+  return !!info && info.protocol !== 'local';
+}
+
+/** 머리글에 보일 OS: 저장된 서버의 값 → 이 세션에서 읽은 값(빠른 접속) → 없음(undefined = "unknown"). */
+export function shownOs(info: SessionInfo, host: Host | undefined): HostOs | undefined {
+  if (host?.os?.name) return host.os;
+  if (info.remoteOs) return { name: info.remoteOs, readAt: 0 };
+  return undefined;
+}
diff --git a/cli-manager-cr/frontend/src/screens/Panes.os.test.tsx b/cli-manager-cr/frontend/src/screens/Panes.os.test.tsx
new file mode 100644
index 0000000..168738b
--- /dev/null
+++ b/cli-manager-cr/frontend/src/screens/Panes.os.test.tsx
@@ -0,0 +1,97 @@
+// 창 머리글의 서버 OS 버튼 (D178, spec/ui/panes.md §2.8): unknown → 확인 → 지금 창에서 읽기 → 저장된 값 표시.
+import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
+import { act, cleanup, fireEvent, render, screen } from '@testing-library/react';
+import { setBackend, type Backend } from '../ipc/backend';
+import { PaneOsButton } from './Panes';
+import { useApp } from '../state/app';
+import { useUi } from '../state/ui';
+import type { Host, SessionInfo, Store } from '../ipc/types';
+import { OS_PROBE_COMMAND, hasOsButton, shownOs } from '../lib/osProbe';
+import { DEFAULT_SETTINGS } from '../lib/defaults';
+
+const info = { id: 's1', hostId: 'h1', title: 'mds', protocol: 'ssh', target: 'kai@192.168.12.81:22', state: 'connected', canSftp: true } as SessionInfo;
+const host = { id: 'h1', alias: 'mds', protocol: 'ssh' } as Host;
+
+function setHosts(hosts: Host[]) {
+  useApp.setState({ store: { ...(useApp.getState().store ?? ({} as Store)), settings: { ...DEFAULT_SETTINGS }, hosts } as Store });
+}
+
+let invoke: ReturnType<typeof vi.fn>;
+let toasts: { kind: string; text: string }[];
+
+beforeEach(() => {
+  toasts = [];
+  invoke = vi.fn(async () => ({ name: 'Rocky 9.8', detail: 'Rocky Linux 9.8 (Blue Onyx)', readAt: 1 }));
+  setBackend({ invoke: invoke as unknown as Backend['invoke'], termInput: () => undefined, termResize: () => undefined, reply: () => undefined, on: () => () => undefined });
+  useApp.setState({ pushToast: (t: { kind: string; text: string }) => toasts.push(t) } as never);
+  setHosts([host]);
+});
+
+afterEach(() => cleanup());
+
+describe('shownOs·hasOsButton', () => {
+  it('저장된 서버의 값 → 세션에서 읽은 값 → 없음', () => {
+    expect(shownOs(info, { ...host, os: { name: 'Rocky 9.8', readAt: 5 } })?.name).toBe('Rocky 9.8');
+    expect(shownOs({ ...info, remoteOs: 'Ubuntu 22.04' }, undefined)?.name).toBe('Ubuntu 22.04');
+    expect(shownOs(info, host)).toBeUndefined();
+  });
+  it('로컬 터미널에는 두지 않는다', () => {
+    expect(hasOsButton(info)).toBe(true);
+    expect(hasOsButton({ ...info, protocol: 'telnet' })).toBe(true);
+    expect(hasOsButton({ ...info, protocol: 'serial' })).toBe(true);
+    expect(hasOsButton({ ...info, protocol: 'local' })).toBe(false);
+    expect(hasOsButton(undefined)).toBe(false);
+  });
+});
+
+describe('PaneOsButton', () => {
+  it('읽은 적이 없으면 unknown, 누르면 명령을 보여 주는 확인 창 → [읽기] 면 session.readOs', async () => {
+    const confirm = vi.fn(async () => true);
+    useUi.setState({ confirm } as never);
+    render(<PaneOsButton info={info} />);
+    const btn = screen.getByTestId('pane-os');
+    expect(btn.textContent).toBe('unknown');
+    expect(btn.className).toContain('unknown');
+    await act(async () => fireEvent.click(btn));
+    expect(confirm).toHaveBeenCalledWith(expect.objectContaining({ title: '서버 OS 읽기', okText: '읽기', detail: OS_PROBE_COMMAND.trim() }));
+    expect(invoke).toHaveBeenCalledWith('session.readOs', ['s1']);
+    expect(toasts).toEqual([{ kind: 'ok', text: '서버 OS: Rocky 9.8 — 서버 항목에 저장했습니다' }]);
+  });
+
+  it('[취소] 면 아무것도 보내지 않는다', async () => {
+    useUi.setState({ confirm: vi.fn(async () => false) } as never);
+    render(<PaneOsButton info={info} />);
+    await act(async () => fireEvent.click(screen.getByTestId('pane-os')));
+    expect(invoke).not.toHaveBeenCalled();
+  });
+
+  it('저장된 값이 있으면 그 짧은 이름, 툴팁에 긴 설명과 읽은 때', () => {
+    setHosts([{ ...host, os: { name: 'Rocky 9.8', detail: 'Rocky Linux 9.8 (Blue Onyx) · Linux 5.14.0 x86_64', readAt: Date.UTC(2026, 11, 2) } }]);
+    render(<PaneOsButton info={info} />);
+    const btn = screen.getByTestId('pane-os');
+    expect(btn.textContent).toBe('Rocky 9.8');
+    expect(btn.className).toBe('pane-os');
+    const title = btn.getAttribute('title') ?? '';
+    expect(title.split('\n')[0]).toBe('서버 OS: Rocky 9.8');
+    expect(title).toContain('Rocky Linux 9.8 (Blue Onyx) · Linux 5.14.0 x86_64');
+    expect(title).toContain('읽은 때:');
+  });
+
+  it('연결돼 있지 않으면 누를 수 없지만 저장된 값은 보인다', () => {
+    setHosts([{ ...host, os: { name: 'CentOS 7', readAt: 1 } }]);
+    render(<PaneOsButton info={{ ...info, state: 'reconnecting' }} />);
+    const btn = screen.getByTestId('pane-os') as HTMLButtonElement;
+    expect(btn.disabled).toBe(true);
+    expect(btn.textContent).toBe('CentOS 7');
+  });
+
+  it('실패하면 까닭을 오류 알림으로', async () => {
+    useUi.setState({ confirm: vi.fn(async () => true) } as never);
+    invoke.mockRejectedValueOnce(new Error('5초 안에 결과가 오지 않았습니다'));
+    render(<PaneOsButton info={info} />);
+    await act(async () => fireEvent.click(screen.getByTestId('pane-os')));
+    expect(toasts[0].kind).toBe('error');
+    expect(toasts[0].text).toContain('서버 OS 를 읽지 못했습니다: ');
+    expect(toasts[0].text).toContain('5초 안에 결과가 오지 않았습니다');
+  });
+});
diff --git a/cli-manager-cr/frontend/src/screens/Panes.tsx b/cli-manager-cr/frontend/src/screens/Panes.tsx
index 64dd539..a385dda 100644
--- a/cli-manager-cr/frontend/src/screens/Panes.tsx
+++ b/cli-manager-cr/frontend/src/screens/Panes.tsx
@@ -12,7 +12,8 @@ import { TerminalView, termHandles, pasteFromClipboard, targetsFor, selectAllInP
 import { forceImagePaste, uploadAndInsert } from '../state/paste';
 import { getBackend, errorMessage } from '../ipc/backend';
 import type { MenuItem } from '../state/ui';
-import type { SessionInfo } from '../ipc/types';
+import type { HostOs, SessionInfo } from '../ipc/types';
+import { OS_PROBE_COMMAND, hasOsButton, shownOs } from '../lib/osProbe';
 import { isFileDrag, hoverStart, hoverEnd, dropFiles } from './fileDrag';
 // 이 파일은 t 를 지역 변수 이름으로 쓰므로 번역 함수는 tr 로 가져온다(D75).
 import { relabel, t as tr } from '../i18n';
@@ -145,6 +146,57 @@ export function PaneTraffic({ sessionId, live }: { sessionId: string; live: bool
   );
 }
 
+/**
+ * 창 머리글의 서버 OS 버튼 (ui/panes.md §2.8, D178): 대상 주소 옆에 짧은 OS 이름("Rocky 9.8"), 읽은 적이 없으면 "unknown".
+ * 누르면 예/아니요 확인 → [읽기]를 고르면 지금 창의 셸에 명령을 입력해 읽는다(별도 SSH 채널을 쓰지 않아 MaxSessions=1 서버도 된다).
+ * 저장된 서버면 서버 항목에 저장되고(다시 읽으면 덮어씀), 다음 접속부터 처음부터 보인다. 연결돼 있지 않으면 누를 수 없다.
+ */
+export function PaneOsButton({ info }: { info: SessionInfo }) {
+  const host = useApp((s) => (info.hostId ? s.store?.hosts.find((h) => h.id === info.hostId) : undefined));
+  const [busy, setBusy] = useState(false);
+  const os = shownOs(info, host);
+  const connected = info.state === 'connected';
+  const lines = busy
+    ? [tr('pane.osReading')]
+    : [
+        os ? tr('pane.osTitle', { name: os.name }) : tr('pane.osTitleUnknown'),
+        ...(os?.detail ? [os.detail] : []),
+        ...(os?.readAt ? [tr('pane.osReadAt', { when: new Date(os.readAt).toLocaleString() })] : []),
+        connected ? tr('pane.osClick') : tr('pane.osNeedConnect'),
+      ];
+  const read = async () => {
+    if (!connected || busy) return;
+    const ok = await useUi.getState().confirm({
+      title: tr('os.confirmTitle'),
+      body: tr('os.confirmBody'),
+      detail: OS_PROBE_COMMAND.trim(),
+      okText: tr('os.confirmOk'),
+    });
+    if (!ok) return;
+    setBusy(true);
+    try {
+      const r = await getBackend().invoke<HostOs>('session.readOs', [info.id]);
+      useApp.getState().pushToast({ kind: 'ok', text: tr(info.hostId ? 'os.saved' : 'os.read', { name: r.name }) });
+    } catch (e) {
+      useApp.getState().pushToast({ kind: 'error', text: tr('os.failed', { error: errorMessage(e) }) });
+    } finally {
+      setBusy(false);
+    }
+  };
+  return (
+    <button
+      className={`pane-os${os ? '' : ' unknown'}`}
+      title={lines.join('\n')}
+      aria-label={lines[0]}
+      disabled={!connected || busy}
+      onClick={() => void read()}
+      data-testid="pane-os"
+    >
+      {busy ? '…' : os?.name ?? tr('pane.osUnknown')}
+    </button>
+  );
+}
+
 function PaneView({ tab, pane, total }: { tab: Tab; pane: PaneNode; total: number }) {
   const entry = useWorkspace((s) => (pane.sessionId ? s.sessions[pane.sessionId] : undefined));
   const focused = tab.focusedPane === pane.id;
@@ -301,6 +353,7 @@ function PaneView({ tab, pane, total }: { tab: Tab; pane: PaneNode; total: numbe
         <span className="pane-title">{relabel(info?.title) ?? tr('pane.empty')}</span>
         {linkInput && hasSession && <Link size={12} color="var(--warn)" aria-label={tr('pane.broadcasting')} className="pane-link" />}
         {info && <span className="faint small pane-target">{info.target}</span>}
+        {hasOsButton(info) && <PaneOsButton info={info!} />}
         {forwards.length > 0 && (
           <button
             className={`pane-fwd${fwdFailed ? ' failed' : ''}`}
diff --git a/cli-manager-cr/frontend/src/styles/app.css b/cli-manager-cr/frontend/src/styles/app.css
index 6752fe6..b403576 100644
--- a/cli-manager-cr/frontend/src/styles/app.css
+++ b/cli-manager-cr/frontend/src/styles/app.css
@@ -356,6 +356,17 @@ button { font: inherit; color: inherit; }
 }
 .pane-fwd:hover { background: var(--hover); color: var(--fg); }
 .pane-fwd.failed { border-color: var(--warn); color: var(--warn); }
+/* 창 머리글의 서버 OS 버튼 (ui/panes.md §2.8, D178): 대상 주소 옆의 작은 알약. 길어지지 않게 최대 폭 + 말줄임,
+   칸이 좁으면(320px 아래) 통째로 숨긴다. 읽은 적이 없으면("unknown") 점선 테두리·기울임. */
+.pane-os {
+  flex: none; max-width: 16ch; height: 18px; padding: 0 7px; border-radius: 9px; border: 1px solid var(--border);
+  background: transparent; color: var(--fg-2); font: inherit; font-size: 11px; line-height: 16px; cursor: pointer;
+  white-space: nowrap; overflow: hidden; text-overflow: ellipsis;
+}
+.pane-os:hover:not(:disabled) { background: var(--hover); color: var(--fg); border-color: var(--accent); }
+.pane-os:disabled { cursor: default; opacity: 0.6; }
+.pane-os.unknown { border-style: dashed; color: var(--fg-3); font-style: italic; }
+@container pane-head (max-width: 320px) { .pane-os { display: none; } }
 .fwd-info { width: 100%; border-collapse: collapse; font-size: 12.5px; }
 .fwd-info th { text-align: left; font-weight: 600; color: var(--fg-2); padding: 6px 8px; border-bottom: 1px solid var(--border); white-space: nowrap; }
 .fwd-info td { padding: 6px 8px; border-bottom: 1px solid var(--border); vertical-align: top; }
diff --git a/cli-manager-cr/internal/app/channels_session.go b/cli-manager-cr/internal/app/channels_session.go
index 645ce72..7e22fb9 100644
--- a/cli-manager-cr/internal/app/channels_session.go
+++ b/cli-manager-cr/internal/app/channels_session.go
@@ -26,6 +26,7 @@ type hostRecord struct {
 	M_bKeepSession     bool              `json:"keepSession"`
 	M_szTmuxName       string            `json:"tmuxName"`
 	M_szStartupCommand string            `json:"startupCommand"`
+	M_pOs              *hostOsRecord     `json:"os"` // 읽은 서버 OS (D178). SSH 는 접속 때 백그라운드로 다시 읽어 바뀌면 갱신한다(D180)
 	M_szEncoding       string            `json:"encoding"`
 	M_szLocalCwd       string            `json:"-"`
 	M_pSerial          *serialRecord     `json:"serial"`
@@ -125,6 +126,13 @@ type adhocArgs struct {
 	M_szProtocol string `json:"protocol"`
 }
 
+// hostOsRecord 는 서버 항목에 저장하는 읽은 OS 다 (store.md §3 hosts[].os, D178).
+type hostOsRecord struct {
+	M_szName    string `json:"name"`             // 머리글에 보이는 짧은 이름 ("Rocky 9.8")
+	M_szDetail  string `json:"detail,omitempty"` // 긴 설명 (PRETTY_NAME · uname -srm)
+	M_i64ReadAt int64  `json:"readAt"`           // 읽은 시각 (ms)
+}
+
 // errNotImplemented 는 아직 구현하지 않은 프로토콜의 접속 시도 오류다.
 func errNotImplemented(szProtocol string) error {
 	return i18n.Errorf("be.proto.unsupported", nil, "name", szProtocol)
@@ -189,6 +197,27 @@ func (pService *Service) registerSession() {
 		}
 		return pSession.Forwards(), nil
 	})
+	// session.readOs: 창 머리글의 OS 버튼 → 확인 뒤. 지금 창의 셸에 명령을 입력해 서버 OS 를 읽고(D178),
+	// 저장된 서버면 서버 항목의 os 에 저장한다(다시 읽으면 덮어쓴다). 읽은 값 {name, detail, readAt} 을 돌려준다.
+	pRouter.Handle("session.readOs", func(slArgs []json.RawMessage) (any, error) {
+		szId, errArg := argString(slArgs, 0)
+		if errArg != nil {
+			return nil, errArg
+		}
+		pSession, errGet := pService.pSessions.Get(szId)
+		if errGet != nil {
+			return nil, errGet
+		}
+		info, errRead := pSession.ReadOs()
+		if errRead != nil {
+			return nil, errRead
+		}
+		result := hostOsRecord{M_szName: info.Name, M_szDetail: info.Detail, M_i64ReadAt: time.Now().UnixMilli()}
+		if pszHostId := pSession.Snapshot().M_pszHostId; pszHostId != nil && *pszHostId != "" {
+			pService.patchHost(*pszHostId, map[string]any{"os": result})
+		}
+		return result, nil
+	})
 	pRouter.Handle("local.tmuxAvailable", func(slArgs []json.RawMessage) (any, error) {
 		return session.TmuxAvailable(), nil
 	})
@@ -256,6 +285,34 @@ func (pService *Service) openSession(args sessionOpenArgs) (session.Info, error)
 	cfg.StartupInput, cfg.StartupDelay = startupInputOf(record)
 	cfg.LoginScript = loginScriptOf(record)
 	cfg.ResolveSecret = resolveSecret
+	// 서버 OS 백그라운드 읽기(D180): SSH 면 접속할 때마다 터미널과 별개의 exec 채널로 읽는다(메인 창에는 입력하지 않는다).
+	// 저장된 서버면 읽은 값이 저장된 것과 다를 때만 서버 항목에 저장한다(접속마다 store.json 을 다시 쓰지 않게).
+	// 실패하면 아무것도 남기지 않는다 — 머리글은 저장된 값 또는 unknown 그대로.
+	// 텔넷·시리얼은 별개 채널이 없어 하지 않는다(버튼으로만, 메인 창에 입력).
+	if record.M_szProtocol == "ssh" {
+		cfg.AutoReadOs = true
+		if bHasSaved {
+			szHostId := record.M_szId
+			cfg.OnOsRead = func(osInfo session.OsInfo, errRead error) string {
+				if errRead != nil {
+					return ""
+				}
+				szOld := ""
+				if current, bOk := pService.findHost(szHostId); bOk && current.M_pOs != nil {
+					if current.M_pOs.M_szName == osInfo.Name && current.M_pOs.M_szDetail == osInfo.Detail {
+						return "" // 바뀐 것 없음
+					}
+					szOld = current.M_pOs.M_szName
+				}
+				pService.patchHost(szHostId, map[string]any{"os": hostOsRecord{M_szName: osInfo.Name, M_szDetail: osInfo.Detail, M_i64ReadAt: time.Now().UnixMilli()}})
+				// 알고 있던 OS(짧은 이름)가 달라졌으면 메인 창에 알린다. 처음 읽은 것(unknown → 값)·긴 설명만 바뀐 것(커널 업데이트)은 머리글만 바뀐다.
+				if szOld != "" && szOld != osInfo.Name {
+					return i18n.T("be.os.changed", "old", szOld, "new", osInfo.Name)
+				}
+				return ""
+			}
+		}
+	}
 	info, errOpen := pService.pSessions.Open(cfg)
 	if errOpen == nil && args.M_iCols > 0 && args.M_iRows > 0 {
 		// 열 때 지정한 크기는 접속 직후 프로토콜에 알린다 (session.md §8).
diff --git a/cli-manager-cr/internal/app/ssh_app.go b/cli-manager-cr/internal/app/ssh_app.go
index cae7d64..171257d 100644
--- a/cli-manager-cr/internal/app/ssh_app.go
+++ b/cli-manager-cr/internal/app/ssh_app.go
@@ -33,6 +33,13 @@ func (pSess *sshSession) LoginSecret() string {
 	return pSess.password
 }
 
+// BackgroundOutput 은 터미널 채널과 별개의 exec 채널로 명령을 실행해 표준 출력을 돌려준다 (session.BackgroundRunner).
+// 서버 OS 백그라운드 읽기에 쓴다(D180) — 메인 창에는 아무것도 입력하지 않는다.
+func (pSess *sshSession) BackgroundOutput(szCommand string, durTimeout time.Duration) (string, error) {
+	bOut, errRun := pSess.conn.OutputTimeout(szCommand, durTimeout)
+	return string(bOut), errRun
+}
+
 // Forwards 는 이 연결에 설정한 포트 포워딩과 그 결과, 지금 이어져 있는 연결 수다 (session.ForwardReporter).
 func (pSess *sshSession) Forwards() []session.ForwardInfo {
 	return forwardInfos(pSess.forwards)
diff --git a/cli-manager-cr/internal/session/osprobe.go b/cli-manager-cr/internal/session/osprobe.go
new file mode 100644
index 0000000..46c795e
--- /dev/null
+++ b/cli-manager-cr/internal/session/osprobe.go
@@ -0,0 +1,362 @@
+package session
+
+import (
+	"dariterm/internal/i18n"
+	"strings"
+	"sync"
+	"time"
+)
+
+// 서버 OS 읽기 (ui/panes.md §2.8, session.md §5.2, D178).
+// 사용자가 창 머리글의 OS 버튼을 누르고 확인하면 **지금 창의 셸에** 명령 한 줄을 입력하고,
+// 출력에서 시작·끝 표지 사이를 읽어 OS 이름을 얻는다. SSH 의 별도 채널을 열지 않으므로
+// 서버가 세션(채널)을 하나만 허용해도(MaxSessions=1) 되고, 텔넷·시리얼에서도 같은 방법이다.
+
+// g_durOsProbeTimeout 은 명령을 보낸 뒤 끝 표지를 기다리는 시간이다 (시험에서 줄이려고 변수).
+var g_durOsProbeTimeout = 5 * time.Second
+
+// 출력의 시작·끝 표지. 보내는 명령에는 `__DT_OS_"B"__` 처럼 따옴표로 쪼개 적으므로,
+// 서버가 되돌려 보이는 명령 줄(에코)에는 이어진 표지가 나오지 않고 printf 의 출력에만 나온다.
+const (
+	G_cszOsProbeBegin = "__DT_OS_B__"
+	G_cszOsProbeEnd   = "__DT_OS_E__"
+)
+
+// G_cszOsProbeCommand 는 셸에 입력하는 한 줄이다 (끝에 Enter 를 붙여 보낸다).
+//   - 앞의 공백: HISTCONTROL=ignorespace(bash)·HIST_IGNORE_SPACE(zsh)면 기록에 남지 않는다.
+//   - 리다이렉션(2>/dev/null)을 쓰지 않는다 — csh·tcsh(FreeBSD root 의 기본 셸)는 문법이 달라 줄 전체가 실패한다.
+//     grep -s 가 파일이 없을 때의 오류를 숨긴다.
+//   - sh·bash·zsh·ksh·ash(busybox)·fish·csh·tcsh 에서 같은 뜻이다.
+const G_cszOsProbeCommand = ` printf '%s\n' __DT_OS_"B"__; grep -sE '^(NAME|VERSION_ID|PRETTY_NAME)=' /etc/os-release; uname -srm; printf '%s\n' __DT_OS_"E"__`
+
+// g_ciOsProbeBufMax 는 표지를 찾으며 모아 두는 출력의 상한(바이트)이다. 넘으면 앞부분을 버린다.
+const g_ciOsProbeBufMax = 64 * 1024
+
+// g_ciOsNameMaxRunes 는 짧은 이름의 최대 글자 수다. 넘으면 잘라 "…" 를 붙인다 (머리글이 길어지지 않게).
+const g_ciOsNameMaxRunes = 20
+
+// OsInfo 는 읽은 서버 OS 다 (store.md §3 hosts[].os 의 name·detail).
+type OsInfo struct {
+	// Name 은 머리글에 보이는 짧은 이름이다 (예: "Rocky 9.8", "Ubuntu 22.04", "FreeBSD 14.1").
+	Name string `json:"name"`
+	// Detail 은 마우스를 올리면 보이는 긴 설명이다 (PRETTY_NAME 과 uname -srm, " · " 로 잇는다).
+	Detail string `json:"detail,omitempty"`
+}
+
+// osProbe 는 진행 중인 OS 읽기 하나다. 읽기 루프가 feed 로 출력을 넣는다.
+type osProbe struct {
+	mtxData sync.Mutex
+	sbBuf   strings.Builder
+	chDone  chan string // 표지 사이의 글(ANSI 와 CR 을 지운 것). 한 번만 보낸다
+	bDone   bool
+}
+
+// feed 는 화면 출력 조각을 모으고, 시작·끝 표지가 모두 오면 그 사이 글을 chDone 으로 보낸다.
+func (pProbe *osProbe) feed(szText string) {
+	pProbe.mtxData.Lock()
+	defer pProbe.mtxData.Unlock()
+	if pProbe.bDone || szText == "" {
+		return
+	}
+	pProbe.sbBuf.WriteString(szText)
+	szAll := pProbe.sbBuf.String()
+	if len(szAll) > g_ciOsProbeBufMax {
+		// 표지가 조각 경계에 걸쳐 있을 수 있으므로 뒤쪽은 넉넉히 남긴다.
+		szAll = szAll[len(szAll)-g_ciOsProbeBufMax/2:]
+		pProbe.sbBuf.Reset()
+		pProbe.sbBuf.WriteString(szAll)
+	}
+	szBody, bOk := osProbeBlock(szAll)
+	if !bOk {
+		return
+	}
+	pProbe.bDone = true
+	pProbe.chDone <- szBody
+}
+
+// osProbeBlock 은 출력에서 시작 표지 뒤 ~ 끝 표지 앞의 글을 꺼낸다 (ANSI 시퀀스·CR 을 지운 뒤).
+func osProbeBlock(szOut string) (string, bool) {
+	szClean := StripForLog(szOut)
+	iBegin := strings.Index(szClean, G_cszOsProbeBegin)
+	if iBegin < 0 {
+		return "", false
+	}
+	szRest := szClean[iBegin+len(G_cszOsProbeBegin):]
+	iEnd := strings.Index(szRest, G_cszOsProbeEnd)
+	if iEnd < 0 {
+		return "", false
+	}
+	return szRest[:iEnd], true
+}
+
+// ParseOsProbe 는 표지 사이의 글에서 OS 를 읽는다. 알 수 없으면 false.
+// 짧은 이름은 OS 가 스스로 내는 이름의 대소문자를 그대로 쓴다.
+//   - /etc/os-release 가 있으면 NAME·VERSION_ID 로(ShortOsName): "Rocky Linux"+"9.8" → "Rocky 9.8". PRETTY_NAME 은 긴 설명에.
+//   - 없으면(FreeBSD·macOS·옛 리눅스) uname -srm 으로: "FreeBSD 14.1-RELEASE amd64" → "FreeBSD 14.1".
+func ParseOsProbe(szBlock string) (OsInfo, bool) {
+	var szName, szVersion, szPretty, szUname string
+	for _, szLine := range strings.Split(szBlock, "\n") {
+		szLine = strings.TrimSpace(szLine)
+		switch {
+		case szLine == "":
+		case strings.HasPrefix(szLine, "NAME="):
+			szName = osReleaseValue(szLine[len("NAME="):])
+		case strings.HasPrefix(szLine, "VERSION_ID="):
+			szVersion = osReleaseValue(szLine[len("VERSION_ID="):])
+		case strings.HasPrefix(szLine, "PRETTY_NAME="):
+			szPretty = osReleaseValue(szLine[len("PRETTY_NAME="):])
+		case szUname == "" && isUnameLine(szLine):
+			szUname = szLine
+		}
+	}
+	info := OsInfo{}
+	if szName != "" {
+		info.Name = ShortOsName(szName, szVersion)
+	} else if szUname != "" {
+		info.Name = shortUnameName(szUname)
+	}
+	if info.Name == "" {
+		return OsInfo{}, false
+	}
+	slDetail := []string{}
+	if szPretty != "" {
+		slDetail = append(slDetail, szPretty)
+	}
+	if szUname != "" {
+		slDetail = append(slDetail, szUname)
+	}
+	info.Detail = strings.Join(slDetail, " · ")
+	info.Name = clipRunes(info.Name, g_ciOsNameMaxRunes)
+	return info, true
+}
+
+// osReleaseValue 는 os-release 의 값에서 따옴표를 벗긴다.
+func osReleaseValue(szValue string) string {
+	szValue = strings.TrimSpace(szValue)
+	if len(szValue) >= 2 && (szValue[0] == '"' || szValue[0] == '\'') && szValue[len(szValue)-1] == szValue[0] {
+		szValue = szValue[1 : len(szValue)-1]
+	}
+	return strings.TrimSpace(szValue)
+}
+
+// isUnameLine 은 uname -srm 출력처럼 보이는 줄인지 본다 (셸의 오류 줄 "uname: …", "fish: …" 와 명령 에코는 뺀다).
+func isUnameLine(szLine string) bool {
+	if strings.Contains(szLine, ":") || strings.Contains(szLine, "__DT_OS_") || strings.Contains(szLine, "printf") {
+		return false
+	}
+	slFields := strings.Fields(szLine)
+	return len(slFields) >= 2 && len(slFields) <= 4
+}
+
+// g_mapOsShortName 은 NAME 이 길어 흔히 줄여 부르는 배포판의 짧은 이름이다 (그 밖은 "Linux" 낱말만 뺀다).
+var g_mapOsShortName = map[string]string{
+	"Red Hat Enterprise Linux":        "RHEL",
+	"Red Hat Enterprise Linux Server": "RHEL",
+	"SUSE Linux Enterprise Server":    "SLES",
+	"Oracle Linux Server":             "Oracle Linux",
+	"Amazon Linux":                    "Amazon Linux",
+}
+
+// ShortOsName 은 os-release 의 NAME·VERSION_ID 로 머리글에 쓸 짧은 이름을 만든다 (대소문자는 NAME 그대로).
+// "Rocky Linux"+"9.8" → "Rocky 9.8", "Debian GNU/Linux"+"12" → "Debian 12", "CentOS Linux"+"7" → "CentOS 7",
+// "Red Hat Enterprise Linux"+"9.4" → "RHEL 9.4", "Arch Linux"+"" → "Arch".
+func ShortOsName(szName string, szVersion string) string {
+	szShort, bOk := g_mapOsShortName[szName]
+	if !bOk {
+		slKeep := []string{}
+		for _, szWord := range strings.Fields(szName) {
+			if szWord == "Linux" || szWord == "GNU/Linux" {
+				continue
+			}
+			slKeep = append(slKeep, szWord)
+		}
+		szShort = strings.Join(slKeep, " ")
+		if szShort == "" {
+			szShort = szName // NAME 이 "Linux" 하나뿐인 경우
+		}
+	}
+	if szVersion != "" {
+		szShort += " " + szVersion
+	}
+	return szShort
+}
+
+// shortUnameName 은 uname -srm 한 줄로 짧은 이름을 만든다 (대소문자는 uname 그대로).
+// "FreeBSD 14.1-RELEASE amd64" → "FreeBSD 14.1", "Darwin 23.5.0 arm64" → "macOS", "Linux 3.10.0-1160.el7.x86_64 x86_64" → "Linux 3.10".
+func shortUnameName(szUname string) string {
+	slFields := strings.Fields(szUname)
+	szSys := slFields[0]
+	if szSys == "Darwin" {
+		return "macOS" // Darwin 버전은 macOS 버전과 다르다 — 이름만
+	}
+	if len(slFields) < 2 {
+		return szSys
+	}
+	szRel := slFields[1]
+	if iDash := strings.IndexByte(szRel, '-'); iDash > 0 {
+		szRel = szRel[:iDash]
+	}
+	if szSys == "Linux" {
+		// 커널 버전은 "주.부" 까지만
+		if slParts := strings.SplitN(szRel, ".", 3); len(slParts) >= 2 {
+			szRel = slParts[0] + "." + slParts[1]
+		}
+	}
+	return szSys + " " + szRel
+}
+
+// clipRunes 는 글자 수가 넘으면 잘라 "…" 를 붙인다.
+func clipRunes(szText string, iMax int) string {
+	slRunes := []rune(szText)
+	if len(slRunes) <= iMax {
+		return szText
+	}
+	return strings.TrimSpace(string(slRunes[:iMax-1])) + "…"
+}
+
+// feedOsProbe 는 읽기 루프가 화면 출력 조각마다 부른다. 진행 중인 OS 읽기가 있으면 넘긴다.
+func (pSession *Session) feedOsProbe(szText string) {
+	pSession.mtxData.Lock()
+	pProbe := pSession.osProbe
+	pSession.mtxData.Unlock()
+	if pProbe != nil {
+		pProbe.feed(szText)
+	}
+}
+
+// ReadOs 는 지금 창의 셸에 OS 를 읽는 명령을 입력하고 결과를 기다린다 (D178).
+// 연결돼 있지 않거나, 파일 전송(ZMODEM·XMODEM) 중이거나, HEX 보기 중이거나, 이미 읽는 중이면 오류.
+// 끝 표지가 시간 안에 오지 않으면(셸 프롬프트가 아닌 상태·명령이 없는 장비) be.os.timeout,
+// 왔는데 OS 를 알 수 없으면 be.os.unknown. 성공하면 세션 정보의 remoteOs 를 바꾸고 session.state 를 보낸다.
+func (pSession *Session) ReadOs() (OsInfo, error) {
+	pProbe, errStart := pSession.startOsProbe()
+	if errStart != nil {
+		return OsInfo{}, errStart
+	}
+	return pSession.waitOsProbe(pProbe, g_durOsProbeTimeout)
+}
+
+// g_durOsAutoTimeout 은 백그라운드 읽기(exec 채널)의 시한이다.
+var g_durOsAutoTimeout = 10 * time.Second
+
+// BackgroundRunner 는 터미널과 별개의 채널로 명령을 실행해 표준 출력을 돌려줄 수 있는 Transport 다 (SSH 의 exec 채널).
+type BackgroundRunner interface {
+	BackgroundOutput(szCommand string, durTimeout time.Duration) (string, error)
+}
+
+// startBackgroundOs 는 창(세션)이 열려 처음 접속에 성공했을 때 한 번 서버 OS 를 **백그라운드에서** 읽는다 (D180).
+// 재접속 때는 다시 읽지 않는다(사용자 지시 "창이 열릴 때마다 백그라운드에서 한 번").
+// cfg.AutoReadOs 이고 연결이 BackgroundRunner(SSH)일 때만. 같은 명령을 터미널과 별개의 exec 채널로 실행하므로
+// 메인 창에는 아무것도 입력되지 않고 보이지도 않는다 — 메인 창에는 사용자가 [OS 읽기]를 누를 때만 입력한다.
+// 읽으면 세션 정보 remoteOs 를 바꿔 session.state 를 보내고 cfg.OnOsRead 로 알린다(돌려준 글이 있으면 메인 창에 안내 한 줄 — 저장된 OS 와 달라졌을 때). 실패(채널 거부·시간 초과·알 수 없음)는
+// OnOsRead 에 오류로만 알리고 화면에는 아무것도 하지 않는다(머리글은 그대로 — 모르면 unknown).
+func (pSession *Session) startBackgroundOs(conn Transport, iGen int) {
+	if !pSession.cfg.AutoReadOs {
+		return
+	}
+	runner, bOk := conn.(BackgroundRunner)
+	if !bOk {
+		return
+	}
+	pSession.mtxData.Lock()
+	if pSession.osBgDone {
+		pSession.mtxData.Unlock()
+		return // 창(세션)마다 한 번 — 재접속해도 다시 읽지 않는다
+	}
+	pSession.osBgDone = true
+	pSession.mtxData.Unlock()
+	go func() {
+		info, errRead := readOsWith(runner)
+		if !pSession.isCurrent(iGen) {
+			return // 그 사이 닫혔거나 다시 접속했다
+		}
+		if errRead == nil {
+			pSession.mtxData.Lock()
+			pSession.info.M_szRemoteOs = info.Name
+			pSession.mtxData.Unlock()
+			pSession.publishState()
+		}
+		if pSession.cfg.OnOsRead == nil {
+			return
+		}
+		if szNotice := pSession.cfg.OnOsRead(info, errRead); szNotice != "" && pSession.isCurrent(iGen) {
+			// 저장된 OS 와 달라졌다: 메인 창에 안내 한 줄(화면 출력만 — 셸에는 아무것도 보내지 않는다).
+			pSession.writeOutput("\r\n" + notice(G_cszColorWarn, szNotice))
+		}
+	}()
+}
+
+// readOsWith 는 별개 채널에서 OS 를 읽는 명령을 실행하고 출력의 표지 사이를 읽는다.
+func readOsWith(runner BackgroundRunner) (OsInfo, error) {
+	szOut, errRun := runner.BackgroundOutput(G_cszOsProbeCommand, g_durOsAutoTimeout)
+	if errRun != nil {
+		return OsInfo{}, errRun
+	}
+	szBlock, bOk := osProbeBlock(szOut)
+	if !bOk {
+		return OsInfo{}, i18n.NewError("be.os.unknown")
+	}
+	info, bOk := ParseOsProbe(szBlock)
+	if !bOk {
+		return OsInfo{}, i18n.NewError("be.os.unknown")
+	}
+	return info, nil
+}
+
+// startOsProbe 는 읽기를 등록하고 명령 줄을 지금 창에 보낸다. 사용자가 누른 입력으로 친다(session.md §4 사용자 종료 판단).
+// 연결돼 있지 않거나, 파일 전송(ZMODEM·XMODEM) 중이거나, HEX 보기 중이거나, 이미 읽는 중이면 오류.
+func (pSession *Session) startOsProbe() (*osProbe, error) {
+	conn := pSession.Transport()
+	if conn == nil {
+		return nil, i18n.NewError("be.os.notConnected")
+	}
+	if pSession.zActive.Load() || pSession.xm.Load() != nil || pSession.hexView.Load() {
+		return nil, i18n.NewError("be.os.busy")
+	}
+	pProbe := &osProbe{chDone: make(chan string, 1)}
+	pSession.mtxData.Lock()
+	if pSession.osProbe != nil {
+		pSession.mtxData.Unlock()
+		return nil, i18n.NewError("be.os.running")
+	}
+	pSession.osProbe = pProbe
+	pSession.tLastInput = time.Now()
+	pSession.mtxData.Unlock()
+	if errSend := pSession.send(conn, Encode(pSession.cfg.Encoding, G_cszOsProbeCommand+"\r")); errSend != nil {
+		pSession.clearOsProbe(pProbe)
+		return nil, i18n.Errorf("be.os.sendFailed", errSend, "error", errSend.Error())
+	}
+	return pProbe, nil
+}
+
+// clearOsProbe 는 끝난 읽기를 세션에서 뗀다 (그 사이 다른 읽기가 걸렸으면 두고).
+func (pSession *Session) clearOsProbe(pProbe *osProbe) {
+	pSession.mtxData.Lock()
+	if pSession.osProbe == pProbe {
+		pSession.osProbe = nil
+	}
+	pSession.mtxData.Unlock()
+}
+
+// waitOsProbe 는 끝 표지를 기다려 OS 를 읽는다. 성공하면 세션 정보의 remoteOs 를 바꾸고 session.state 를 보낸다.
+// 끝 표지가 시간 안에 오지 않으면(셸 프롬프트가 아닌 상태·명령이 없는 장비) be.os.timeout, 왔는데 OS 를 알 수 없으면 be.os.unknown.
+func (pSession *Session) waitOsProbe(pProbe *osProbe, durTimeout time.Duration) (OsInfo, error) {
+	defer pSession.clearOsProbe(pProbe)
+	timer := time.NewTimer(durTimeout)
+	defer timer.Stop()
+	var szBlock string
+	select {
+	case szBlock = <-pProbe.chDone:
+	case <-timer.C:
+		return OsInfo{}, i18n.NewError("be.os.timeout")
+	}
+	info, bOk := ParseOsProbe(szBlock)
+	if !bOk {
+		return OsInfo{}, i18n.NewError("be.os.unknown")
+	}
+	pSession.mtxData.Lock()
+	pSession.info.M_szRemoteOs = info.Name
+	pSession.mtxData.Unlock()
+	pSession.publishState()
+	return info, nil
+}
diff --git a/cli-manager-cr/internal/session/osprobe_test.go b/cli-manager-cr/internal/session/osprobe_test.go
new file mode 100644
index 0000000..2b1e629
--- /dev/null
+++ b/cli-manager-cr/internal/session/osprobe_test.go
@@ -0,0 +1,327 @@
+package session
+
+import (
+	"errors"
+	"os"
+	"path/filepath"
+	"strings"
+	"sync"
+	"testing"
+	"time"
+)
+
+// 서버 OS 읽기 (D178): 짧은 이름은 OS 가 내는 대소문자 그대로, 길지 않게.
+func TestParseOsProbe(t *testing.T) {
+	slCases := []struct {
+		szName   string
+		szBlock  string
+		szWant   string
+		szDetail string
+	}{
+		{"rocky", "NAME=\"Rocky Linux\"\nVERSION_ID=\"9.8\"\nPRETTY_NAME=\"Rocky Linux 9.8 (Blue Onyx)\"\nLinux 5.14.0-570.el9.x86_64 x86_64\n",
+			"Rocky 9.8", "Rocky Linux 9.8 (Blue Onyx) · Linux 5.14.0-570.el9.x86_64 x86_64"},
+		{"ubuntu", "PRETTY_NAME=\"Ubuntu 22.04.4 LTS\"\nNAME=\"Ubuntu\"\nVERSION_ID=\"22.04\"\nLinux 6.5.0-41-generic x86_64\n",
+			"Ubuntu 22.04", "Ubuntu 22.04.4 LTS · Linux 6.5.0-41-generic x86_64"},
+		{"centos7", "NAME=\"CentOS Linux\"\nVERSION_ID=\"7\"\nPRETTY_NAME=\"CentOS Linux 7 (Core)\"\nLinux 3.10.0-1160.el7.x86_64 x86_64\n", "CentOS 7", ""},
+		{"debian", "PRETTY_NAME=\"Debian GNU/Linux 12 (bookworm)\"\nNAME=\"Debian GNU/Linux\"\nVERSION_ID=\"12\"\n", "Debian 12", "Debian GNU/Linux 12 (bookworm)"},
+		{"rhel", "NAME=\"Red Hat Enterprise Linux\"\nVERSION_ID=\"9.4\"\n", "RHEL 9.4", ""},
+		{"arch no version", "NAME=\"Arch Linux\"\nPRETTY_NAME=\"Arch Linux\"\n", "Arch", ""},
+		{"alpine unquoted", "NAME=\"Alpine Linux\"\nVERSION_ID=3.19.1\n", "Alpine 3.19.1", ""},
+		{"freebsd uname", "FreeBSD 14.1-RELEASE amd64\n", "FreeBSD 14.1", "FreeBSD 14.1-RELEASE amd64"},
+		{"macos uname", "Darwin 23.5.0 arm64\n", "macOS", ""},
+		{"old linux", "grep: /etc/os-release: No such file or directory\nLinux 2.6.32-754.el6.x86_64 x86_64\n", "Linux 2.6", ""},
+		{"long name clipped", "NAME=\"Some Very Long Distribution Name\"\nVERSION_ID=\"2024.10.1\"\n", "Some Very Long Dist…", ""},
+	}
+	for _, c := range slCases {
+		info, bOk := ParseOsProbe(c.szBlock)
+		if !bOk || info.Name != c.szWant {
+			t.Errorf("%s: 이름 %q (ok=%v), 기대 %q", c.szName, info.Name, bOk, c.szWant)
+		}
+		if c.szDetail != "" && info.Detail != c.szDetail {
+			t.Errorf("%s: 설명 %q, 기대 %q", c.szName, info.Detail, c.szDetail)
+		}
+		if n := len([]rune(info.Name)); n > g_ciOsNameMaxRunes {
+			t.Errorf("%s: 이름이 %d 글자 — %d 글자를 넘으면 안 됨", c.szName, n, g_ciOsNameMaxRunes)
+		}
+	}
+	// 명령이 없는 장비(오류만 나옴)는 알 수 없음
+	if _, bOk := ParseOsProbe("sh: grep: not found\nsh: uname: not found\n"); bOk {
+		t.Error("OS 를 알 수 없는 출력은 false 여야 함")
+	}
+}
+
+// 서버가 되돌려 보이는 명령 줄(에코)에는 이어진 표지가 없어야 한다 — 표지 사이를 명령 줄로 착각하지 않게.
+func TestOsProbeCommandEchoHasNoMarker(t *testing.T) {
+	if strings.Contains(G_cszOsProbeCommand, G_cszOsProbeBegin) || strings.Contains(G_cszOsProbeCommand, G_cszOsProbeEnd) {
+		t.Fatal("명령 줄에 표지가 그대로 들어 있으면 에코를 결과로 읽는다")
+	}
+	if strings.Contains(G_cszOsProbeCommand, "2>") || strings.Contains(G_cszOsProbeCommand, ">/dev/null") {
+		t.Fatal("csh·tcsh 에서 실패하는 리다이렉션을 쓰지 않는다")
+	}
+	if !strings.HasPrefix(G_cszOsProbeCommand, " ") {
+		t.Fatal("셸 기록에 남지 않게 앞에 공백")
+	}
+}
+
+// 확인 창이 보여 주는 명령(프런트 OS_PROBE_COMMAND)이 실제로 보내는 명령과 같아야 한다.
+func TestOsProbeCommandMatchesFrontend(t *testing.T) {
+	bSrc, errRead := os.ReadFile(filepath.Join("..", "..", "frontend", "src", "lib", "osProbe.ts"))
+	if errRead != nil {
+		t.Fatal(errRead)
+	}
+	// TS 템플릿 문자열 안에서는 역슬래시를 두 번 쓴다.
+	szWant := "export const OS_PROBE_COMMAND = `" + strings.ReplaceAll(G_cszOsProbeCommand, `\`, `\\`) + "`;"
+	if !strings.Contains(strings.ReplaceAll(string(bSrc), "\r\n", "\n"), szWant) {
+		t.Fatalf("frontend/src/lib/osProbe.ts 의 OS_PROBE_COMMAND 가 다름 — 기대:\n%s", szWant)
+	}
+}
+
+// 지금 창에 명령을 입력하고, 에코 + ANSI 색 + 조각으로 나뉜 표지를 거쳐 결과를 읽는다.
+func TestReadOsTypesIntoShell(t *testing.T) {
+	rec := &eventRecorder{}
+	pManager := NewManager(rec.emit)
+	transport := newFakeTransport()
+	info, errOpen := pManager.Open(sshConfig(func(func(string)) (Transport, error) { return transport, nil }, false))
+	if errOpen != nil {
+		t.Fatal(errOpen)
+	}
+	waitUntil(t, func() bool { return rec.hasState(G_cszStateConnected) }, time.Second)
+	pSession, _ := pManager.Get(info.M_szId)
+
+	type result struct {
+		info OsInfo
+		err  error
+	}
+	chResult := make(chan result, 1)
+	go func() {
+		osInfo, errRead := pSession.ReadOs()
+		chResult <- result{osInfo, errRead}
+	}()
+	waitUntil(t, func() bool {
+		transport.mtxData.Lock()
+		defer transport.mtxData.Unlock()
+		return len(transport.slWrites) > 0
+	}, time.Second)
+	transport.mtxData.Lock()
+	szSent := transport.slWrites[0]
+	transport.mtxData.Unlock()
+	if szSent != G_cszOsProbeCommand+"\r" {
+		t.Fatalf("보낸 입력 %q", szSent)
+	}
+	// 에코(표지 없음) → 표지가 두 조각에 걸쳐 옴 → 색 입힌 줄 → 끝 표지 → 프롬프트
+	transport.chIn <- []byte(G_cszOsProbeCommand + "\r\n__DT_OS")
+	transport.chIn <- []byte("_B__\r\nNAME=\"Rocky Linux\"\r\nVERSION_ID=\"9.8\"\r\n\x1b[1mLinux 5.14.0 x86_64\x1b[0m\r\n__DT_OS_E__\r\n[kai@juniper ~]$ ")
+	select {
+	case r := <-chResult:
+		if r.err != nil || r.info.Name != "Rocky 9.8" {
+			t.Fatalf("결과 %+v, 오류 %v", r.info, r.err)
+		}
+	case <-time.After(2 * time.Second):
+		t.Fatal("결과가 오지 않음")
+	}
+	if pSession.Snapshot().M_szRemoteOs != "Rocky 9.8" {
+		t.Fatal("세션 정보 remoteOs 가 바뀌어야 함")
+	}
+	// 출력은 화면에 그대로 간다 (지금 창에서 실행했음이 보인다)
+	waitUntil(t, func() bool { return strings.Contains(rec.output(), "[kai@juniper ~]$") }, time.Second)
+	pManager.Close(info.M_szId)
+}
+
+// bgTransport 는 별개 채널(exec)로 명령을 실행할 수 있는 가짜 SSH 연결이다 (session.BackgroundRunner).
+type bgTransport struct {
+	*fakeTransport
+	mtxBg    sync.Mutex
+	slCmds   []string
+	szOut    string
+	errOut   error
+	chCalled chan struct{}
+}
+
+func newBgTransport(szOut string, errOut error) *bgTransport {
+	return &bgTransport{fakeTransport: newFakeTransport(), szOut: szOut, errOut: errOut, chCalled: make(chan struct{}, 8)}
+}
+
+func (pBg *bgTransport) BackgroundOutput(szCommand string, durTimeout time.Duration) (string, error) {
+	pBg.mtxBg.Lock()
+	pBg.slCmds = append(pBg.slCmds, szCommand)
+	pBg.mtxBg.Unlock()
+	pBg.chCalled <- struct{}{}
+	return pBg.szOut, pBg.errOut
+}
+
+func (pBg *bgTransport) mainWrites() int {
+	pBg.mtxData.Lock()
+	defer pBg.mtxData.Unlock()
+	return len(pBg.slWrites)
+}
+
+// 백그라운드 읽기(D180): SSH 는 창이 열릴 때 한 번 별개 채널로 읽고 메인 창에는 아무것도 보내지 않는다. 읽으면 머리글(remoteOs)을 바꾼다.
+func TestBackgroundOsOncePerWindow(t *testing.T) {
+	rec := &eventRecorder{}
+	pManager := NewManager(rec.emit)
+	// exec 출력에는 에코가 없고, .bashrc 가 찍은 글이 앞에 섞일 수 있다
+	transport := newBgTransport("Welcome!\n__DT_OS_B__\nNAME=\"Rocky Linux\"\nVERSION_ID=\"9.8\"\nPRETTY_NAME=\"Rocky Linux 9.8 (Blue Onyx)\"\nLinux 5.14.0 x86_64\n__DT_OS_E__\n", nil)
+	type result struct {
+		info OsInfo
+		err  error
+	}
+	chResult := make(chan result, 4)
+	cfg := sshConfig(func(func(string)) (Transport, error) { return transport, nil }, true)
+	cfg.StartupInput = "tmux new -A -s main\r"
+	cfg.StartupDelay = time.Millisecond
+	cfg.AutoReadOs = true
+	cfg.OnOsRead = func(info OsInfo, errRead error) string { chResult <- result{info, errRead}; return "" }
+	info, errOpen := pManager.Open(cfg)
+	if errOpen != nil {
+		t.Fatal(errOpen)
+	}
+	select {
+	case r := <-chResult:
+		if r.err != nil || r.info.Name != "Rocky 9.8" || r.info.Detail != "Rocky Linux 9.8 (Blue Onyx) · Linux 5.14.0 x86_64" {
+			t.Fatalf("결과 %+v, 오류 %v", r.info, r.err)
+		}
+	case <-time.After(2 * time.Second):
+		t.Fatal("백그라운드 읽기 결과가 오지 않음")
+	}
+	pSession, _ := pManager.Get(info.M_szId)
+	waitUntil(t, func() bool { return pSession.Snapshot().M_szRemoteOs == "Rocky 9.8" }, time.Second)
+	transport.mtxBg.Lock()
+	szCmd := transport.slCmds[0]
+	transport.mtxBg.Unlock()
+	if szCmd != G_cszOsProbeCommand {
+		t.Fatalf("별개 채널로 보낸 명령 %q", szCmd)
+	}
+	// 메인 창에는 tmux 한 줄만 (OS 명령은 없다)
+	time.Sleep(30 * time.Millisecond)
+	transport.mtxData.Lock()
+	szMain := strings.Join(transport.slWrites, "")
+	transport.mtxData.Unlock()
+	if strings.Contains(szMain, "__DT_OS_") || szMain != cfg.StartupInput {
+		t.Fatalf("메인 창에 OS 명령이 들어가면 안 됨: %q", szMain)
+	}
+	if strings.Contains(rec.output(), "__DT_OS_") {
+		t.Fatal("화면에도 보이면 안 됨")
+	}
+	// 창마다 한 번: 같은 세션의 다음 접속(재접속)에서는 다시 읽지 않는다
+	pSession.mtxData.Lock()
+	iGen := pSession.gen
+	pSession.mtxData.Unlock()
+	pSession.startBackgroundOs(transport, iGen)
+	time.Sleep(50 * time.Millisecond)
+	if n := len(transport.chCalled); n != 1 {
+		t.Fatalf("창마다 한 번만 읽어야 함: %d번", n)
+	}
+	pManager.Close(info.M_szId)
+}
+
+// 백그라운드로 읽은 OS 가 저장된 것과 다르면(OnOsRead 가 글을 돌려주면) 메인 창에 안내 한 줄 — 화면 출력만, 셸에는 보내지 않는다.
+func TestBackgroundOsChangeNotice(t *testing.T) {
+	rec := &eventRecorder{}
+	pManager := NewManager(rec.emit)
+	transport := newBgTransport("__DT_OS_B__\nNAME=\"Rocky Linux\"\nVERSION_ID=\"9.8\"\n__DT_OS_E__\n", nil)
+	cfg := sshConfig(func(func(string)) (Transport, error) { return transport, nil }, false)
+	cfg.AutoReadOs = true
+	cfg.OnOsRead = func(info OsInfo, errRead error) string {
+		return "서버 OS 가 바뀌었습니다: CentOS 7 → " + info.Name
+	}
+	info, _ := pManager.Open(cfg)
+	waitUntil(t, func() bool {
+		return strings.Contains(rec.output(), "서버 OS 가 바뀌었습니다: CentOS 7 → Rocky 9.8")
+	}, 2*time.Second)
+	if !strings.Contains(rec.output(), G_cszColorWarn+"● 서버 OS 가 바뀌었습니다") {
+		t.Fatal("노랑 안내 줄(● …)이어야 함")
+	}
+	if transport.mainWrites() != 0 {
+		t.Fatal("안내는 화면에만 — 셸에 입력하면 안 됨")
+	}
+	pManager.Close(info.M_szId)
+}
+
+// 별개 채널이 거부되거나(MaxSessions 1) 실패하면 오류로만 알리고 메인 창·머리글은 그대로(unknown).
+func TestBackgroundOsFailureLeavesUnknown(t *testing.T) {
+	rec := &eventRecorder{}
+	pManager := NewManager(rec.emit)
+	transport := newBgTransport("", errors.New("ssh: rejected: administratively prohibited (open failed)"))
+	chErr := make(chan error, 1)
+	cfg := sshConfig(func(func(string)) (Transport, error) { return transport, nil }, false)
+	cfg.AutoReadOs = true
+	cfg.OnOsRead = func(_ OsInfo, errRead error) string { chErr <- errRead; return "" }
+	info, _ := pManager.Open(cfg)
+	select {
+	case errRead := <-chErr:
+		if errRead == nil {
+			t.Fatal("오류여야 함")
+		}
+	case <-time.After(2 * time.Second):
+		t.Fatal("결과가 오지 않음")
+	}
+	pSession, _ := pManager.Get(info.M_szId)
+	if pSession.Snapshot().M_szRemoteOs != "" {
+		t.Fatal("실패하면 remoteOs 가 비어 있어야 함 (unknown)")
+	}
+	if transport.mainWrites() != 0 {
+		t.Fatal("실패해도 메인 창에 입력하면 안 됨")
+	}
+	// 출력에 표지가 없으면(셸이 아닌 장비) 알 수 없음
+	if _, errRead := readOsWith(newBgTransport("% Invalid input\n", nil)); errRead == nil {
+		t.Fatal("표지 없는 출력은 오류")
+	}
+	pManager.Close(info.M_szId)
+}
+
+// AutoReadOs 를 끄거나 별개 채널이 없는 연결(텔넷·시리얼)은 아무것도 하지 않는다.
+func TestBackgroundOsOffOrUnsupported(t *testing.T) {
+	for _, bAuto := range []bool{false, true} {
+		rec := &eventRecorder{}
+		pManager := NewManager(rec.emit)
+		var transport Transport
+		var pBg *bgTransport
+		if bAuto {
+			transport = newFakeTransport() // BackgroundRunner 아님 (텔넷·시리얼)
+		} else {
+			pBg = newBgTransport("__DT_OS_B__\nNAME=\"Ubuntu\"\n__DT_OS_E__\n", nil)
+			transport = pBg
+		}
+		bCalled := false
+		cfg := sshConfig(func(func(string)) (Transport, error) { return transport, nil }, false)
+		cfg.AutoReadOs = bAuto
+		cfg.OnOsRead = func(OsInfo, error) string { bCalled = true; return "" }
+		info, _ := pManager.Open(cfg)
+		waitUntil(t, func() bool { return rec.hasState(G_cszStateConnected) }, time.Second)
+		time.Sleep(50 * time.Millisecond)
+		if bCalled {
+			t.Fatalf("auto=%v: 읽으면 안 됨", bAuto)
+		}
+		if pBg != nil && len(pBg.chCalled) != 0 {
+			t.Fatal("꺼져 있으면 별개 채널도 쓰지 않는다")
+		}
+		pManager.Close(info.M_szId)
+	}
+}
+
+// 끝 표지가 오지 않으면(셸이 아닌 상태) 시간 초과, 그 뒤 다시 읽을 수 있다.
+func TestReadOsTimeoutThenRetry(t *testing.T) {
+	durSaved := g_durOsProbeTimeout
+	g_durOsProbeTimeout = 100 * time.Millisecond
+	defer func() { g_durOsProbeTimeout = durSaved }()
+
+	rec := &eventRecorder{}
+	pManager := NewManager(rec.emit)
+	transport := newFakeTransport()
+	info, _ := pManager.Open(sshConfig(func(func(string)) (Transport, error) { return transport, nil }, false))
+	waitUntil(t, func() bool { return rec.hasState(G_cszStateConnected) }, time.Second)
+	pSession, _ := pManager.Get(info.M_szId)
+	_, errFirst := pSession.ReadOs()
+	if errFirst == nil {
+		t.Fatal("시간 초과 오류여야 함")
+	}
+	_, errSecond := pSession.ReadOs()
+	if errSecond == nil || errSecond.Error() != errFirst.Error() {
+		t.Fatalf("두 번째도 같은 시간 초과여야 함 (진행 중 표시가 남아 '이미 읽는 중'이 되면 안 됨): %v / %v", errFirst, errSecond)
+	}
+	pManager.Close(info.M_szId)
+	// 닫힌 세션은 연결 없음
+	if _, errRead := pSession.ReadOs(); errRead == nil {
+		t.Fatal("닫힌 세션은 오류여야 함")
+	}
+}
diff --git a/cli-manager-cr/internal/session/session.go b/cli-manager-cr/internal/session/session.go
index 600edde..080bd51 100644
--- a/cli-manager-cr/internal/session/session.go
+++ b/cli-manager-cr/internal/session/session.go
@@ -50,6 +50,8 @@ type Session struct {
 	zCancel      atomic.Bool    // 사용자가 ZMODEM 전송을 취소했다
 	traffic      trafficCounter // 세션을 연 뒤 연결에서 읽은·쓴 바이트 (traffic.go, D160)
 	xmodemState                 // HEX 보기·XMODEM 전송 (serialtools.go, D163·D164)
+	osProbe      *osProbe       // 진행 중인 서버 OS 읽기 (osprobe.go, D178). 없으면 nil
+	osBgDone     bool           // 이 창(세션)에서 OS 백그라운드 읽기를 이미 했다 (D180, 재접속해도 다시 하지 않는다)
 }
 
 // G_cdurUserExitWindow 는 서버가 셸을 끝냈을 때 "사용자가 끝낸 것"으로 보는 시간 창이다 (session.md §4).
@@ -192,6 +194,8 @@ func (pSession *Session) connect() {
 	// 읽기 루프보다 먼저 건다: 접속 직후 이미 와 있는 출력(첫 프롬프트)을 스크립트가 놓치지 않게.
 	pSession.startLogin(conn, iGen)
 	go pSession.readLoop(conn, iGen)
+	// 서버 OS 를 터미널과 별개의 채널로 읽는다(SSH, 창마다 한 번, D180). 메인 창에는 입력하지 않는다.
+	pSession.startBackgroundOs(conn, iGen)
 }
 
 // onConnectFailed 는 접속 실패를 처리한다: 자동 재접속 규칙이 맞으면 예약, 아니면 error 상태.
@@ -384,6 +388,7 @@ func (pSession *Session) readLoop(conn Transport, iGen int) {
 				szScreen := pSession.decoder.Decode(bScreen)
 				pSession.writeOutput(szScreen)
 				pSession.feedLogin(conn, szScreen, iGen)
+				pSession.feedOsProbe(szScreen)
 			}
 			if bMangled && time.Since(tmMangledNotice) >= G_durZmodemMangledNotice {
 				// 시작 표시가 깨져서 왔다(tmux·screen 안): 전송은 될 수 없으니 까닭과 끝내는 방법을 알린다.
diff --git a/cli-manager-cr/internal/session/types.go b/cli-manager-cr/internal/session/types.go
index 58d77d0..1ddb960 100644
--- a/cli-manager-cr/internal/session/types.go
+++ b/cli-manager-cr/internal/session/types.go
@@ -44,6 +44,9 @@ type Info struct {
 	M_slForwards []ForwardInfo `json:"forwards,omitempty"`
 	// M_bHexView 는 받은 출력을 HEX 로 보이는 중인지다 (serial-tools.md §1, D163). 꺼져 있으면 싣지 않는다.
 	M_bHexView bool `json:"hexView,omitempty"`
+	// M_szRemoteOs 는 이 세션에서 [OS 읽기]로 읽은 서버 OS 의 짧은 이름이다 (session.md §1, D178). 읽기 전에는 싣지 않는다.
+	// 저장된 서버의 값은 서버 항목(hosts[].os)에 있고, 이것은 저장하지 않는 빠른 접속에서도 보이기 위한 사본이다.
+	M_szRemoteOs string `json:"remoteOs,omitempty"`
 }
 
 // ForwardInfo 는 포트 포워딩 하나의 설정 결과다 (session.md §1 forwards).
@@ -92,6 +95,13 @@ type OpenConfig struct {
 	StartupDelay time.Duration
 	// OpenDelay 는 열기 후 접속을 시작하기까지의 대기다 (기본 30ms, 프런트가 터미널을 등록할 시간).
 	OpenDelay time.Duration
+	// AutoReadOs 가 true 면 창(세션)마다 처음 접속에 성공했을 때 한 번 서버 OS 를 터미널과 별개의 채널로 읽는다(연결이 BackgroundRunner 일 때, SSH, D180).
+	// 메인 창에는 입력하지 않는다.
+	AutoReadOs bool
+	// OnOsRead 는 백그라운드 읽기의 결과다 (성공이면 오류 nil). nil 이면 부르지 않는다.
+	// 돌려준 글이 있으면 메인 창(터미널)에 안내 한 줄로 보인다 — 저장된 OS 와 달라졌을 때 알리는 데 쓴다(D180).
+	// 화면에 쓰는 것이고 셸에 입력하지 않는다.
+	OnOsRead func(info OsInfo, errRead error) string
 	// OnClose 는 세션을 닫을 때 한 번 부른다 (다이얼러가 들고 있던 계정 사본 지우기 등). nil 이면 부르지 않는다.
 	OnClose func()
 }
diff --git a/cli-manager-cr/internal/sshconn/exec.go b/cli-manager-cr/internal/sshconn/exec.go
new file mode 100644
index 0000000..c61a983
--- /dev/null
+++ b/cli-manager-cr/internal/sshconn/exec.go
@@ -0,0 +1,71 @@
+package sshconn
+
+import (
+	"bytes"
+	"errors"
+	"sync"
+	"time"
+)
+
+// G_ciExecOutputMax 는 OutputTimeout 이 모으는 표준 출력의 상한(바이트)이다. 넘는 출력은 버린다.
+const G_ciExecOutputMax = 64 * 1024
+
+// ErrExecTimeout 은 OutputTimeout 의 명령이 시간 안에 끝나지 않았다는 뜻이다.
+var ErrExecTimeout = errors.New("ssh exec: timeout")
+
+// limitedBuffer 는 상한까지만 모으는 출력 버퍼다 (넘는 출력은 받은 것으로 치고 버린다).
+type limitedBuffer struct {
+	mtxData sync.Mutex
+	buf     bytes.Buffer
+	iMax    int
+}
+
+func (pBuf *limitedBuffer) Write(bData []byte) (int, error) {
+	pBuf.mtxData.Lock()
+	defer pBuf.mtxData.Unlock()
+	if iRoom := pBuf.iMax - pBuf.buf.Len(); iRoom > 0 {
+		if len(bData) > iRoom {
+			pBuf.buf.Write(bData[:iRoom])
+		} else {
+			pBuf.buf.Write(bData)
+		}
+	}
+	return len(bData), nil
+}
+
+func (pBuf *limitedBuffer) Bytes() []byte {
+	pBuf.mtxData.Lock()
+	defer pBuf.mtxData.Unlock()
+	return append([]byte(nil), pBuf.buf.Bytes()...)
+}
+
+// OutputTimeout 은 이 연결에서 터미널 채널과 별개의 exec 채널로 명령 하나를 실행하고 표준 출력을 돌려준다.
+// 원격 쪽은 사용자의 로그인 셸로 `셸 -c 명령` 을 실행한다(PTY 없음 — 에코·프롬프트가 섞이지 않는다).
+// 서버 OS 백그라운드 읽기(behavior/session.md §5.2, D180)에 쓴다.
+//   - 서버가 채널을 더 열지 못하게 하면(MaxSessions 1 등) 채널 열기 오류.
+//   - durTimeout 안에 끝나지 않으면 채널을 닫고 ErrExecTimeout.
+//   - 종료 코드가 0 이 아니어도 출력이 있으면 출력을 돌려준다(오류 nil) — 마지막 명령의 결과로 판단하지 않는다.
+func (pConn *Conn) OutputTimeout(szCommand string, durTimeout time.Duration) ([]byte, error) {
+	session, errSession := pConn.Client.NewSession()
+	if errSession != nil {
+		return nil, errSession
+	}
+	defer session.Close()
+	pOut := &limitedBuffer{iMax: G_ciExecOutputMax}
+	session.Stdout = pOut
+	chDone := make(chan error, 1)
+	go func() { chDone <- session.Run(szCommand) }()
+	timer := time.NewTimer(durTimeout)
+	defer timer.Stop()
+	select {
+	case errRun := <-chDone:
+		bOut := pOut.Bytes()
+		if errRun != nil && len(bOut) == 0 {
+			return nil, errRun
+		}
+		return bOut, nil
+	case <-timer.C:
+		_ = session.Close() // Run 을 끝낸다
+		return nil, ErrExecTimeout
+	}
+}
diff --git a/cli-manager-cr/locales/de.json b/cli-manager-cr/locales/de.json
index 72ca4b7..566eca8 100644
--- a/cli-manager-cr/locales/de.json
+++ b/cli-manager-cr/locales/de.json
@@ -343,6 +343,19 @@
   "pane.empty": "Leerer Bereich",
   "pane.broadcasting": "Eingabe an alle aktiv",
   "pane.trafficTitle": "Datenmenge seit dem Öffnen der Sitzung — gesendet (Eingabe) {out} · empfangen (Ausgabe) {in}",
+  "pane.osUnknown": "unknown",
+  "pane.osTitle": "Server-Betriebssystem: {name}",
+  "pane.osTitleUnknown": "Server-Betriebssystem: noch nicht gelesen",
+  "pane.osReadAt": "Gelesen am: {when}",
+  "pane.osClick": "Klicken zum Lesen — gibt einen Befehl in dieses Terminal ein",
+  "pane.osNeedConnect": "Verfügbar, sobald verbunden",
+  "pane.osReading": "Server-Betriebssystem wird gelesen…",
+  "os.confirmTitle": "Server-Betriebssystem lesen",
+  "os.confirmBody": "Den folgenden Befehl in die Shell dieses Terminals eingeben, um das Server-Betriebssystem zu lesen? Befehl und Ausgabe erscheinen im Terminal. Nur an einer Shell-Eingabeaufforderung verwenden — ist ein Programm wie vim geöffnet, geht der Text an dieses Programm.",
+  "os.confirmOk": "Lesen",
+  "os.saved": "Server-Betriebssystem: {name} — im Servereintrag gespeichert",
+  "os.read": "Server-Betriebssystem: {name}",
+  "os.failed": "Server-Betriebssystem konnte nicht gelesen werden: {error}",
   "pane.imageLocalTitle": "Zwischenablagebild speichern und Pfad eingeben (Strg+Alt+V)",
   "pane.imageServerTitle": "Zwischenablagebild auf Server laden und Pfad eingeben (Strg+Alt+V)",
   "pane.pasteImage": "Bild einfügen",
@@ -1079,6 +1092,13 @@
   "be.key.notKey": "Dieses Konto ist kein SSH-Schlüssel",
   "be.key.readFailed": "Privater Schlüssel konnte nicht gelesen werden",
   "be.serial.notConnected": "Nicht verbunden",
+  "be.os.notConnected": "Nicht verbunden",
+  "be.os.busy": "Eine Dateiübertragung oder HEX-Ansicht läuft",
+  "be.os.running": "Wird bereits gelesen",
+  "be.os.sendFailed": "Befehl konnte nicht gesendet werden ({error})",
+  "be.os.timeout": "Kein Ergebnis innerhalb von 5 Sekunden. An einer Shell-Eingabeaufforderung erneut versuchen (Geräte ohne Shell können nicht gelesen werden)",
+  "be.os.unknown": "Das Betriebssystem ließ sich aus der Ausgabe nicht erkennen",
+  "be.os.changed": "Server-Betriebssystem geändert: {old} → {new}",
   "be.xm.busy": "Eine andere Dateiübertragung läuft",
   "be.xm.waitReceiver": "XMODEM senden: {name} — starten Sie den Empfang am Gerät (Strg+C bricht ab)",
   "be.xm.waitSender": "XMODEM empfangen: {name} — starten Sie das Senden am Gerät (Strg+C bricht ab)",
diff --git a/cli-manager-cr/locales/en.json b/cli-manager-cr/locales/en.json
index 03b63e2..ce5c10a 100644
--- a/cli-manager-cr/locales/en.json
+++ b/cli-manager-cr/locales/en.json
@@ -343,6 +343,19 @@
   "pane.empty": "Empty pane",
   "pane.broadcasting": "Broadcasting input",
   "pane.trafficTitle": "Traffic since the session opened — sent (input) {out} · received (output) {in}",
+  "pane.osUnknown": "unknown",
+  "pane.osTitle": "Server OS: {name}",
+  "pane.osTitleUnknown": "Server OS: not read yet",
+  "pane.osReadAt": "Read at: {when}",
+  "pane.osClick": "Click to read — types a command into this terminal",
+  "pane.osNeedConnect": "Available once connected",
+  "pane.osReading": "Reading the server OS…",
+  "os.confirmTitle": "Read server OS",
+  "os.confirmBody": "Type the command below into the shell of this terminal to read the server OS? The command and its output appear in the terminal. Use it only at a shell prompt — if a program such as vim is open, the text goes to that program.",
+  "os.confirmOk": "Read",
+  "os.saved": "Server OS: {name} — saved to the server entry",
+  "os.read": "Server OS: {name}",
+  "os.failed": "Could not read the server OS: {error}",
   "pane.imageLocalTitle": "Save clipboard image and type its path (Ctrl+Alt+V)",
   "pane.imageServerTitle": "Upload clipboard image to server and type its path (Ctrl+Alt+V)",
   "pane.pasteImage": "Paste image",
@@ -1079,6 +1092,13 @@
   "be.key.notKey": "This account is not an SSH key",
   "be.key.readFailed": "Could not read the private key",
   "be.serial.notConnected": "Not connected",
+  "be.os.notConnected": "Not connected",
+  "be.os.busy": "A file transfer or HEX view is in progress",
+  "be.os.running": "Already reading",
+  "be.os.sendFailed": "Could not send the command ({error})",
+  "be.os.timeout": "No result within 5 seconds. Try again at a shell prompt (devices without a shell cannot be read)",
+  "be.os.unknown": "Could not tell the OS from the output",
+  "be.os.changed": "Server OS changed: {old} → {new}",
   "be.xm.busy": "Another file transfer is in progress",
   "be.xm.waitReceiver": "XMODEM send: {name} — start receiving on the device (Ctrl+C to cancel)",
   "be.xm.waitSender": "XMODEM receive: {name} — start sending on the device (Ctrl+C to cancel)",
diff --git a/cli-manager-cr/locales/es.json b/cli-manager-cr/locales/es.json
index 472af45..56ba4f7 100644
--- a/cli-manager-cr/locales/es.json
+++ b/cli-manager-cr/locales/es.json
@@ -343,6 +343,19 @@
   "pane.empty": "Panel vacío",
   "pane.broadcasting": "Entrada simultánea activa",
   "pane.trafficTitle": "Tráfico desde que se abrió la sesión — enviado (entrada) {out} · recibido (salida) {in}",
+  "pane.osUnknown": "unknown",
+  "pane.osTitle": "SO del servidor: {name}",
+  "pane.osTitleUnknown": "SO del servidor: aún no leído",
+  "pane.osReadAt": "Leído: {when}",
+  "pane.osClick": "Haga clic para leer — escribe un comando en este terminal",
+  "pane.osNeedConnect": "Disponible una vez conectado",
+  "pane.osReading": "Leyendo el SO del servidor…",
+  "os.confirmTitle": "Leer el SO del servidor",
+  "os.confirmBody": "¿Escribir el comando siguiente en el shell de este terminal para leer el SO del servidor? El comando y su salida aparecen en el terminal. Úselo solo en un prompt del shell: si hay un programa como vim abierto, el texto irá a ese programa.",
+  "os.confirmOk": "Leer",
+  "os.saved": "SO del servidor: {name} — guardado en la entrada del servidor",
+  "os.read": "SO del servidor: {name}",
+  "os.failed": "No se pudo leer el SO del servidor: {error}",
   "pane.imageLocalTitle": "Guardar imagen del portapapeles y escribir su ruta (Ctrl+Alt+V)",
   "pane.imageServerTitle": "Subir imagen al servidor y escribir su ruta (Ctrl+Alt+V)",
   "pane.pasteImage": "Pegar imagen",
@@ -1079,6 +1092,13 @@
   "be.key.notKey": "Esta cuenta no es una clave SSH",
   "be.key.readFailed": "No se pudo leer la clave privada",
   "be.serial.notConnected": "No conectado",
+  "be.os.notConnected": "No conectado",
+  "be.os.busy": "Hay una transferencia de archivos o una vista HEX en curso",
+  "be.os.running": "Ya se está leyendo",
+  "be.os.sendFailed": "No se pudo enviar el comando ({error})",
+  "be.os.timeout": "Sin resultado en 5 segundos. Inténtelo de nuevo en un prompt del shell (los dispositivos sin shell no se pueden leer)",
+  "be.os.unknown": "No se pudo determinar el SO a partir de la salida",
+  "be.os.changed": "El SO del servidor cambió: {old} → {new}",
   "be.xm.busy": "Hay otra transferencia de archivos en curso",
   "be.xm.waitReceiver": "Envío XMODEM: {name} — inicie la recepción en el dispositivo (Ctrl+C para cancelar)",
   "be.xm.waitSender": "Recepción XMODEM: {name} — inicie el envío en el dispositivo (Ctrl+C para cancelar)",
diff --git a/cli-manager-cr/locales/fr.json b/cli-manager-cr/locales/fr.json
index 60bb6d7..ed12d3e 100644
--- a/cli-manager-cr/locales/fr.json
+++ b/cli-manager-cr/locales/fr.json
@@ -343,6 +343,19 @@
   "pane.empty": "Volet vide",
   "pane.broadcasting": "Saisie groupée active",
   "pane.trafficTitle": "Trafic depuis l'ouverture de la session — envoyé (saisie) {out} · reçu (sortie) {in}",
+  "pane.osUnknown": "unknown",
+  "pane.osTitle": "OS du serveur : {name}",
+  "pane.osTitleUnknown": "OS du serveur : pas encore lu",
+  "pane.osReadAt": "Lu le : {when}",
+  "pane.osClick": "Cliquer pour lire — saisit une commande dans ce terminal",
+  "pane.osNeedConnect": "Disponible une fois connecté",
+  "pane.osReading": "Lecture de l’OS du serveur…",
+  "os.confirmTitle": "Lire l’OS du serveur",
+  "os.confirmBody": "Saisir la commande ci-dessous dans le shell de ce terminal pour lire l’OS du serveur ? La commande et sa sortie s’affichent dans le terminal. À utiliser uniquement à une invite du shell — si un programme comme vim est ouvert, le texte ira à ce programme.",
+  "os.confirmOk": "Lire",
+  "os.saved": "OS du serveur : {name} — enregistré dans l’entrée du serveur",
+  "os.read": "OS du serveur : {name}",
+  "os.failed": "Impossible de lire l’OS du serveur : {error}",
   "pane.imageLocalTitle": "Enregistrer l’image et saisir son chemin (Ctrl+Alt+V)",
   "pane.imageServerTitle": "Envoyer l’image sur le serveur et saisir son chemin (Ctrl+Alt+V)",
   "pane.pasteImage": "Coller l’image",
@@ -1079,6 +1092,13 @@
   "be.key.notKey": "Ce compte n’est pas une clé SSH",
   "be.key.readFailed": "Impossible de lire la clé privée",
   "be.serial.notConnected": "Non connecté",
+  "be.os.notConnected": "Non connecté",
+  "be.os.busy": "Un transfert de fichier ou un affichage HEX est en cours",
+  "be.os.running": "Lecture déjà en cours",
+  "be.os.sendFailed": "Impossible d’envoyer la commande ({error})",
+  "be.os.timeout": "Aucun résultat en 5 secondes. Réessayez à une invite du shell (les appareils sans shell ne peuvent pas être lus)",
+  "be.os.unknown": "Impossible de déterminer l’OS à partir de la sortie",
+  "be.os.changed": "L’OS du serveur a changé : {old} → {new}",
   "be.xm.busy": "Un autre transfert de fichier est en cours",
   "be.xm.waitReceiver": "Envoi XMODEM : {name} — lancez la réception sur l’appareil (Ctrl+C pour annuler)",
   "be.xm.waitSender": "Réception XMODEM : {name} — lancez l’envoi sur l’appareil (Ctrl+C pour annuler)",
diff --git a/cli-manager-cr/locales/help/en.md b/cli-manager-cr/locales/help/en.md
index 0cd31df..9b7afc3 100644
--- a/cli-manager-cr/locales/help/en.md
+++ b/cli-manager-cr/locales/help/en.md
@@ -110,6 +110,16 @@ Server passwords, keys, and jump-server and proxy accounts are stored in the **v
 - The chain icon at the top left types into the panes of **all visible tabs**.
 - With Settings > Connection "Restore last layout" on, the next launch reconnects with the same tabs and panes.
 
+### Server OS
+
+The title bar at the top of a pane shows the server OS briefly, such as `Rocky 9.8`, next to `user@address:port`. Until it has been read it shows `unknown`.
+
+- Click `unknown` (or the OS name) and choose **[Read]** in the confirmation: a command that reads the OS is **typed into the shell of this pane**, and its output appears in the terminal. No extra connection is opened, so it also works on servers that allow only one session.
+- For SSH it is read **automatically in the background** once when the pane opens — it uses a channel separate from the terminal, so nothing is typed into the pane. If it differs from the saved OS (for example after a reinstall), the pane shows a line such as `● Server OS changed: CentOS 7 → Rocky 9.8`. If the server does not allow another channel (MaxSessions 1, etc.) the value stays as it was (`unknown` or the saved one); use the button then. Telnet and serial are read only with the button.
+- The OS is saved to the server entry and shown from the start of the next connection. Click again to read it anew.
+- Click only at a shell prompt — if a program such as vim is open, the text goes to that program. Devices without a shell end with "Could not read" after 5 seconds.
+- Hover to see the long name (for example `Rocky Linux 9.8 (Blue Onyx)`), the kernel and when it was read. Local terminals do not have it.
+
 ## Jump servers {#jump}
 
 A jump server (bastion, ProxyJump) is an SSH server you go through to reach servers that are not reachable directly.
diff --git a/cli-manager-cr/locales/help/ko.md b/cli-manager-cr/locales/help/ko.md
index 1f47dbb..d769821 100644
--- a/cli-manager-cr/locales/help/ko.md
+++ b/cli-manager-cr/locales/help/ko.md
@@ -110,6 +110,16 @@ DariTerm 은 한 번에 하나만 실행됩니다. 이미 떠 있을 때 다시
 - 왼쪽 위 쇠사슬 아이콘은 화면에 보이는 **모든 탭**의 창에 함께 입력합니다.
 - 설정 > 연결 "마지막 화면 배치 복원"을 켜면 다음 실행 때 같은 탭과 창 배치로 다시 연결합니다.
 
+### 서버 OS 보기
+
+창 맨 위 제목 줄의 `사용자@주소:포트` 옆에 서버 OS 가 `Rocky 9.8` 처럼 짧게 보입니다. 아직 읽지 않았으면 `unknown` 입니다.
+
+- `unknown`(또는 OS 이름)을 누르고 확인 창에서 **[읽기]** 를 고르면, **지금 창의 셸에** OS 를 읽는 명령이 입력되고 결과가 터미널에 그대로 보입니다. 따로 연결을 더 열지 않으므로 세션을 하나만 허용하는 서버에서도 됩니다.
+- SSH 는 **창이 열릴 때 백그라운드에서 자동으로** 한 번 읽습니다 — 터미널과 별개의 연결 통로를 쓰므로 창에는 아무것도 입력되지 않습니다. 저장돼 있던 OS 와 다르면(서버를 새로 설치하는 등) 창에 `● 서버 OS 가 바뀌었습니다: CentOS 7 → Rocky 9.8` 처럼 알려 줍니다. 서버가 통로를 더 열지 못하게 하면(MaxSessions 1 등) 그대로(`unknown` 또는 저장된 값) 두고, 버튼으로 읽으면 됩니다. 텔넷·시리얼은 버튼으로만 읽습니다.
+- 읽은 OS 는 서버 항목에 저장되어 다음 접속부터 처음부터 보입니다. 다시 누르면 새로 읽어 바꿉니다.
+- 셸 프롬프트에서만 누르세요 — vim 같은 프로그램이 떠 있으면 그 프로그램에 글자가 들어갑니다. 셸이 없는 장비는 5초 뒤 "읽지 못했습니다"로 끝납니다.
+- 마우스를 올리면 긴 이름(예: `Rocky Linux 9.8 (Blue Onyx)`)과 커널, 읽은 때가 보입니다. 로컬 터미널에는 없습니다.
+
 ## 경유 서버 (점프 호스트) {#jump}
 
 밖에서 바로 들어갈 수 없는 서버에 접속하려고 먼저 거쳐 가는 SSH 서버입니다(ProxyJump).
diff --git a/cli-manager-cr/locales/ja.json b/cli-manager-cr/locales/ja.json
index 1fa30c1..2377b64 100644
--- a/cli-manager-cr/locales/ja.json
+++ b/cli-manager-cr/locales/ja.json
@@ -343,6 +343,19 @@
   "pane.empty": "空のペイン",
   "pane.broadcasting": "一括入力中",
   "pane.trafficTitle": "転送量（セッションを開いてから）— 送信（入力）{out}・受信（出力）{in}",
+  "pane.osUnknown": "unknown",
+  "pane.osTitle": "サーバー OS: {name}",
+  "pane.osTitleUnknown": "サーバー OS: まだ読み取っていません",
+  "pane.osReadAt": "読み取った日時: {when}",
+  "pane.osClick": "クリックで読み取り — このターミナルにコマンドを入力します",
+  "pane.osNeedConnect": "接続後に読み取れます",
+  "pane.osReading": "サーバー OS を読み取り中…",
+  "os.confirmTitle": "サーバー OS の読み取り",
+  "os.confirmBody": "このターミナルのシェルに下のコマンドを入力してサーバー OS を読み取りますか? コマンドと結果はターミナルにそのまま表示されます。シェルのプロンプトでのみ使ってください — vim などのプログラムが開いていると、そのプログラムに入力されます。",
+  "os.confirmOk": "読み取る",
+  "os.saved": "サーバー OS: {name} — サーバー項目に保存しました",
+  "os.read": "サーバー OS: {name}",
+  "os.failed": "サーバー OS を読み取れませんでした: {error}",
   "pane.imageLocalTitle": "クリップボード画像を保存してパスを入力 (Ctrl+Alt+V)",
   "pane.imageServerTitle": "クリップボード画像 → サーバーへアップロードしてパスを入力 (Ctrl+Alt+V)",
   "pane.pasteImage": "画像を貼り付け",
@@ -1079,6 +1092,13 @@
   "be.key.notKey": "SSH キーのアカウントではありません",
   "be.key.readFailed": "秘密キーを読み取れませんでした",
   "be.serial.notConnected": "接続されていません",
+  "be.os.notConnected": "接続されていません",
+  "be.os.busy": "ファイル転送中か HEX 表示中です",
+  "be.os.running": "すでに読み取り中です",
+  "be.os.sendFailed": "コマンドを送れませんでした ({error})",
+  "be.os.timeout": "5 秒以内に結果が来ませんでした。シェルのプロンプトでもう一度押してください (シェルのない機器は読み取れません)",
+  "be.os.unknown": "出力から OS を判別できませんでした",
+  "be.os.changed": "サーバー OS が変わりました: {old} → {new}",
   "be.xm.busy": "別のファイル転送が進行中です",
   "be.xm.waitReceiver": "XMODEM 送信: {name} — 機器側で受信を開始してください (Ctrl+C でキャンセル)",
   "be.xm.waitSender": "XMODEM 受信: {name} — 機器側で送信を開始してください (Ctrl+C でキャンセル)",
diff --git a/cli-manager-cr/locales/ko.json b/cli-manager-cr/locales/ko.json
index 0f59f9a..6b19141 100644
--- a/cli-manager-cr/locales/ko.json
+++ b/cli-manager-cr/locales/ko.json
@@ -343,6 +343,19 @@
   "pane.empty": "빈 창",
   "pane.broadcasting": "일괄 입력 중",
   "pane.trafficTitle": "전송량 (세션을 연 뒤) — 보냄(입력) {out} · 받음(출력) {in}",
+  "pane.osUnknown": "unknown",
+  "pane.osTitle": "서버 OS: {name}",
+  "pane.osTitleUnknown": "서버 OS: 아직 읽지 않음",
+  "pane.osReadAt": "읽은 때: {when}",
+  "pane.osClick": "눌러서 읽기 — 지금 창에 명령을 입력합니다",
+  "pane.osNeedConnect": "연결된 뒤에 읽을 수 있습니다",
+  "pane.osReading": "서버 OS 를 읽는 중…",
+  "os.confirmTitle": "서버 OS 읽기",
+  "os.confirmBody": "지금 창의 셸에 아래 명령을 입력해 서버 OS 를 읽을까요? 명령과 결과가 터미널에 그대로 보입니다. 셸 프롬프트에서만 쓰세요 — vim 같은 프로그램이 떠 있으면 그 프로그램에 입력됩니다.",
+  "os.confirmOk": "읽기",
+  "os.saved": "서버 OS: {name} — 서버 항목에 저장했습니다",
+  "os.read": "서버 OS: {name}",
+  "os.failed": "서버 OS 를 읽지 못했습니다: {error}",
   "pane.imageLocalTitle": "클립보드 이미지를 저장하고 경로 입력 (Ctrl+Alt+V)",
   "pane.imageServerTitle": "클립보드 이미지 → 서버 업로드 후 경로 입력 (Ctrl+Alt+V)",
   "pane.pasteImage": "이미지 붙여넣기",
@@ -1079,6 +1092,13 @@
   "be.key.notKey": "SSH 키 계정이 아닙니다",
   "be.key.readFailed": "개인 키를 읽지 못했습니다",
   "be.serial.notConnected": "연결되어 있지 않습니다",
+  "be.os.notConnected": "연결되어 있지 않습니다",
+  "be.os.busy": "파일 전송 중이거나 HEX 로 보는 중입니다",
+  "be.os.running": "이미 읽는 중입니다",
+  "be.os.sendFailed": "명령을 보내지 못했습니다 ({error})",
+  "be.os.timeout": "5초 안에 결과가 오지 않았습니다. 셸 프롬프트에서 다시 눌러 보세요 (셸이 없는 장비는 읽을 수 없습니다)",
+  "be.os.unknown": "출력에서 OS 를 알아내지 못했습니다",
+  "be.os.changed": "서버 OS 가 바뀌었습니다: {old} → {new}",
   "be.xm.busy": "다른 파일 전송이 진행 중입니다",
   "be.xm.waitReceiver": "XMODEM 보내기: {name} — 장치에서 받기를 시작하세요 (Ctrl+C 로 취소)",
   "be.xm.waitSender": "XMODEM 받기: {name} — 장치에서 보내기를 시작하세요 (Ctrl+C 로 취소)",
diff --git a/cli-manager-cr/locales/pt.json b/cli-manager-cr/locales/pt.json
index 57d490f..c054cce 100644
--- a/cli-manager-cr/locales/pt.json
+++ b/cli-manager-cr/locales/pt.json
@@ -343,6 +343,19 @@
   "pane.empty": "Painel vazio",
   "pane.broadcasting": "Entrada simultânea ativa",
   "pane.trafficTitle": "Tráfego desde a abertura da sessão — enviado (entrada) {out} · recebido (saída) {in}",
+  "pane.osUnknown": "unknown",
+  "pane.osTitle": "SO do servidor: {name}",
+  "pane.osTitleUnknown": "SO do servidor: ainda não lido",
+  "pane.osReadAt": "Lido em: {when}",
+  "pane.osClick": "Clique para ler — digita um comando neste terminal",
+  "pane.osNeedConnect": "Disponível após conectar",
+  "pane.osReading": "Lendo o SO do servidor…",
+  "os.confirmTitle": "Ler o SO do servidor",
+  "os.confirmBody": "Digitar o comando abaixo no shell deste terminal para ler o SO do servidor? O comando e a saída aparecem no terminal. Use apenas em um prompt do shell — se um programa como o vim estiver aberto, o texto vai para esse programa.",
+  "os.confirmOk": "Ler",
+  "os.saved": "SO do servidor: {name} — salvo no item do servidor",
+  "os.read": "SO do servidor: {name}",
+  "os.failed": "Não foi possível ler o SO do servidor: {error}",
   "pane.imageLocalTitle": "Salvar imagem e digitar o caminho (Ctrl+Alt+V)",
   "pane.imageServerTitle": "Enviar imagem ao servidor e digitar o caminho (Ctrl+Alt+V)",
   "pane.pasteImage": "Colar imagem",
@@ -1079,6 +1092,13 @@
   "be.key.notKey": "Esta conta não é uma chave SSH",
   "be.key.readFailed": "Não foi possível ler a chave privada",
   "be.serial.notConnected": "Não conectado",
+  "be.os.notConnected": "Não conectado",
+  "be.os.busy": "Há uma transferência de arquivo ou visualização HEX em andamento",
+  "be.os.running": "Já está lendo",
+  "be.os.sendFailed": "Não foi possível enviar o comando ({error})",
+  "be.os.timeout": "Sem resultado em 5 segundos. Tente de novo em um prompt do shell (dispositivos sem shell não podem ser lidos)",
+  "be.os.unknown": "Não foi possível identificar o SO pela saída",
+  "be.os.changed": "O SO do servidor mudou: {old} → {new}",
   "be.xm.busy": "Outra transferência de arquivo está em andamento",
   "be.xm.waitReceiver": "Envio XMODEM: {name} — inicie o recebimento no dispositivo (Ctrl+C para cancelar)",
   "be.xm.waitSender": "Recebimento XMODEM: {name} — inicie o envio no dispositivo (Ctrl+C para cancelar)",
diff --git a/cli-manager-cr/locales/ru.json b/cli-manager-cr/locales/ru.json
index 7da0dfd..b9e1cd3 100644
--- a/cli-manager-cr/locales/ru.json
+++ b/cli-manager-cr/locales/ru.json
@@ -343,6 +343,19 @@
   "pane.empty": "Пустая панель",
   "pane.broadcasting": "Идёт ввод во все панели",
   "pane.trafficTitle": "Трафик с открытия сеанса — отправлено (ввод) {out} · получено (вывод) {in}",
+  "pane.osUnknown": "unknown",
+  "pane.osTitle": "ОС сервера: {name}",
+  "pane.osTitleUnknown": "ОС сервера: ещё не прочитана",
+  "pane.osReadAt": "Прочитано: {when}",
+  "pane.osClick": "Нажмите, чтобы прочитать — команда будет введена в этот терминал",
+  "pane.osNeedConnect": "Доступно после подключения",
+  "pane.osReading": "Чтение ОС сервера…",
+  "os.confirmTitle": "Прочитать ОС сервера",
+  "os.confirmBody": "Ввести команду ниже в оболочку этого терминала, чтобы прочитать ОС сервера? Команда и её вывод появятся в терминале. Используйте только в приглашении оболочки — если открыта программа вроде vim, текст попадёт в неё.",
+  "os.confirmOk": "Прочитать",
+  "os.saved": "ОС сервера: {name} — сохранено в записи сервера",
+  "os.read": "ОС сервера: {name}",
+  "os.failed": "Не удалось прочитать ОС сервера: {error}",
   "pane.imageLocalTitle": "Сохранить изображение из буфера и ввести путь (Ctrl+Alt+V)",
   "pane.imageServerTitle": "Загрузить изображение на сервер и ввести путь (Ctrl+Alt+V)",
   "pane.pasteImage": "Вставить изображение",
@@ -1079,6 +1092,13 @@
   "be.key.notKey": "Эта учётная запись не является SSH-ключом",
   "be.key.readFailed": "Не удалось прочитать закрытый ключ",
   "be.serial.notConnected": "Нет подключения",
+  "be.os.notConnected": "Нет подключения",
+  "be.os.busy": "Идёт передача файла или просмотр в HEX",
+  "be.os.running": "Чтение уже идёт",
+  "be.os.sendFailed": "Не удалось отправить команду ({error})",
+  "be.os.timeout": "Нет результата за 5 секунд. Повторите в приглашении оболочки (устройства без оболочки прочитать нельзя)",
+  "be.os.unknown": "Не удалось определить ОС по выводу",
+  "be.os.changed": "ОС сервера изменилась: {old} → {new}",
   "be.xm.busy": "Идёт другая передача файла",
   "be.xm.waitReceiver": "Отправка XMODEM: {name} — запустите приём на устройстве (Ctrl+C — отмена)",
   "be.xm.waitSender": "Приём XMODEM: {name} — запустите отправку на устройстве (Ctrl+C — отмена)",
diff --git a/cli-manager-cr/locales/tw.json b/cli-manager-cr/locales/tw.json
index fcef0aa..747a938 100644
--- a/cli-manager-cr/locales/tw.json
+++ b/cli-manager-cr/locales/tw.json
@@ -343,6 +343,19 @@
   "pane.empty": "空白窗格",
   "pane.broadcasting": "正在批次輸入",
   "pane.trafficTitle": "流量（工作階段開啟以來）— 傳送（輸入）{out} · 接收（輸出）{in}",
+  "pane.osUnknown": "unknown",
+  "pane.osTitle": "伺服器 OS：{name}",
+  "pane.osTitleUnknown": "伺服器 OS：尚未讀取",
+  "pane.osReadAt": "讀取時間：{when}",
+  "pane.osClick": "按一下讀取 — 會在此終端機輸入命令",
+  "pane.osNeedConnect": "連線後才能讀取",
+  "pane.osReading": "正在讀取伺服器 OS…",
+  "os.confirmTitle": "讀取伺服器 OS",
+  "os.confirmBody": "要在此終端機的 shell 輸入下列命令以讀取伺服器 OS 嗎？命令與結果會直接顯示在終端機中。請只在 shell 提示字元下使用 — 若開著 vim 等程式，文字會輸入到該程式。",
+  "os.confirmOk": "讀取",
+  "os.saved": "伺服器 OS：{name} — 已儲存到伺服器項目",
+  "os.read": "伺服器 OS：{name}",
+  "os.failed": "無法讀取伺服器 OS：{error}",
   "pane.imageLocalTitle": "儲存剪貼簿圖片並輸入路徑 (Ctrl+Alt+V)",
   "pane.imageServerTitle": "剪貼簿圖片 → 上傳到伺服器後輸入路徑 (Ctrl+Alt+V)",
   "pane.pasteImage": "貼上圖片",
@@ -1079,6 +1092,13 @@
   "be.key.notKey": "此帳戶不是 SSH 金鑰",
   "be.key.readFailed": "無法讀取私密金鑰",
   "be.serial.notConnected": "未連線",
+  "be.os.notConnected": "未連線",
+  "be.os.busy": "正在傳輸檔案或以 HEX 檢視",
+  "be.os.running": "已在讀取中",
+  "be.os.sendFailed": "無法傳送命令 ({error})",
+  "be.os.timeout": "5 秒內沒有結果。請在 shell 提示字元下再按一次 (沒有 shell 的裝置無法讀取)",
+  "be.os.unknown": "無法從輸出判斷 OS",
+  "be.os.changed": "伺服器 OS 已變更：{old} → {new}",
   "be.xm.busy": "另一個檔案傳輸正在進行",
   "be.xm.waitReceiver": "XMODEM 傳送: {name} — 請在裝置上開始接收 (Ctrl+C 取消)",
   "be.xm.waitSender": "XMODEM 接收: {name} — 請在裝置上開始傳送 (Ctrl+C 取消)",
diff --git a/cli-manager-cr/locales/zh.json b/cli-manager-cr/locales/zh.json
index 5f5faa5..3ff2c5c 100644
--- a/cli-manager-cr/locales/zh.json
+++ b/cli-manager-cr/locales/zh.json
@@ -343,6 +343,19 @@
   "pane.empty": "空窗格",
   "pane.broadcasting": "正在批量输入",
   "pane.trafficTitle": "流量（会话打开以来）— 发送（输入）{out} · 接收（输出）{in}",
+  "pane.osUnknown": "unknown",
+  "pane.osTitle": "服务器 OS：{name}",
+  "pane.osTitleUnknown": "服务器 OS：尚未读取",
+  "pane.osReadAt": "读取时间：{when}",
+  "pane.osClick": "点击读取 — 会在此终端输入命令",
+  "pane.osNeedConnect": "连接后才能读取",
+  "pane.osReading": "正在读取服务器 OS…",
+  "os.confirmTitle": "读取服务器 OS",
+  "os.confirmBody": "要在此终端的 shell 中输入下面的命令来读取服务器 OS 吗？命令和结果会直接显示在终端中。请只在 shell 提示符下使用 — 如果打开了 vim 等程序，文字会输入到该程序。",
+  "os.confirmOk": "读取",
+  "os.saved": "服务器 OS：{name} — 已保存到服务器条目",
+  "os.read": "服务器 OS：{name}",
+  "os.failed": "无法读取服务器 OS：{error}",
   "pane.imageLocalTitle": "保存剪贴板图片并输入路径 (Ctrl+Alt+V)",
   "pane.imageServerTitle": "剪贴板图片 → 上传到服务器后输入路径 (Ctrl+Alt+V)",
   "pane.pasteImage": "粘贴图片",
@@ -1079,6 +1092,13 @@
   "be.key.notKey": "此账户不是 SSH 密钥",
   "be.key.readFailed": "无法读取私钥",
   "be.serial.notConnected": "未连接",
+  "be.os.notConnected": "未连接",
+  "be.os.busy": "正在传输文件或以 HEX 查看",
+  "be.os.running": "已在读取中",
+  "be.os.sendFailed": "无法发送命令 ({error})",
+  "be.os.timeout": "5 秒内没有结果。请在 shell 提示符下再试一次 (没有 shell 的设备无法读取)",
+  "be.os.unknown": "无法从输出判断 OS",
+  "be.os.changed": "服务器 OS 已变更：{old} → {new}",
   "be.xm.busy": "另一个文件传输正在进行",
   "be.xm.waitReceiver": "XMODEM 发送: {name} — 请在设备上开始接收 (Ctrl+C 取消)",
   "be.xm.waitSender": "XMODEM 接收: {name} — 请在设备上开始发送 (Ctrl+C 取消)",
diff --git a/cli-manager-cr/spec/behavior/session.md b/cli-manager-cr/spec/behavior/session.md
index a04e6f3..36feb1e 100644
--- a/cli-manager-cr/spec/behavior/session.md
+++ b/cli-manager-cr/spec/behavior/session.md
@@ -20,6 +20,8 @@
 | keepSession | 세션 유지가 적용되는 서버면 true |
 | forwards | (2026-11-27, D136) **지금 연결**에 설정한 포트 포워딩과 그 결과의 배열. 포워딩이 없는 서버·SSH 가 아닌 세션은 필드가 없다. 항목: `type`(`L`/`R`/`D`), `bind`(듣는 주소 `호스트:포트` — L·D 는 이 PC, R 은 서버), `dest`(대상 `호스트:포트`, D 는 없음), `error`(실패했으면 그 까닭, 성공이면 없음), `conns`(이 포워딩으로 지금 이어져 있는 연결 수 — 세션 정보에 실릴 때는 접속 직후라 늘 0 이고, 지금 값은 `session.forwards` 로 묻는다, 2026-11-27 D142). 접속에 성공할 때마다 새로 채운다(재접속하면 그때의 결과). 화면은 상태가 연결됨일 때만 쓴다(ui/panes.md §2.6) |
 
+| remoteOs | (2026-12-02, D178) 이 세션에서 [OS 읽기](§5.2)로 읽은 서버 OS 의 짧은 이름. 읽기 전에는 필드가 없다. 저장된 서버의 값은 서버 항목 `os`(data/store.md §3)에 있고, 이것은 저장하지 않는 즉석 접속에서도 보이기 위한 사본이다 |
+
 **target 문자열**: SSH/텔넷 `[사용자@]호스트:포트`, 시리얼 `{장치} @ {속도}`(없으면 `? @ 9600`), 로컬 `로컬 · {시작 폴더, 비면 ~}`.
 
 즉석 접속 기본값: 인증 `ask`, 인코딩 utf-8, 터미널 종류 xterm-256color, keepalive 30초, 포트 비면 SSH 22 / 텔넷 23. 로컬은 시작 폴더만.
@@ -99,6 +101,35 @@
 - 세션을 닫거나 연결이 끊기면 스크립트도 끝난다. 다시 연결되면 처음부터 다시 한다.
 - **보안**: `send` 는 store.json 에 평문으로 남고 git 동기화·백업에도 들어간다. 화면 도움말에 비밀번호를 직접 적지 말고 `{{password}}` 를 쓰라고 적는다(ui/host-editor.md §1.4a).
 
+## 5.2 서버 OS 읽기 (2026-12-02, D178)
+
+창 머리글의 OS 버튼(ui/panes.md §2.8)을 누르고 확인하면 **지금 창의 셸에 명령 한 줄을 입력**하고 출력에서 OS 를 읽는다. 원본 앱에 없던 기능이다.
+
+- **왜 지금 창에서**: SSH 의 별도 채널(exec)을 열지 않으므로 서버가 세션(채널)을 하나만 허용해도(`MaxSessions 1`) 되고, 텔넷·시리얼에서도 같은 방법이다(사용자 지시). 명령과 결과는 터미널에 그대로 보이고 세션 로그에도 남는다.
+- **보내는 글**(끝에 CR): `` printf '%s\n' __DT_OS_"B"__; grep -sE '^(NAME|VERSION_ID|PRETTY_NAME)=' /etc/os-release; uname -srm; printf '%s\n' __DT_OS_"E"__``
+  - 앞에 공백 하나 — bash 의 `HISTCONTROL=ignorespace`·zsh 의 `HIST_IGNORE_SPACE` 면 셸 기록에 남지 않는다.
+  - 표지는 따옴표로 쪼개 적는다 — 서버가 되돌려 보이는 명령 줄(에코)에는 이어진 표지(`__DT_OS_B__`)가 나오지 않고 printf 의 출력에만 나온다.
+  - 리다이렉션(`2>/dev/null`)을 쓰지 않는다 — csh·tcsh 에서는 문법이 달라 줄 전체가 실패한다. 파일이 없을 때의 오류는 `grep -s` 가 숨긴다. sh·bash·zsh·ksh·ash·fish·csh·tcsh 에서 같은 뜻이다.
+  - 서버 인코딩으로 바꿔 보내고 보낸 양은 전송량(§8)에 든다. 사용자 입력으로 친다(§4 의 사용자 종료 판단). 로그인 스크립트가 도는 중이어도 멈추지 않는다.
+- **읽기**: 보낸 뒤 서버 출력(ANSI 제어 시퀀스와 CR 을 지운 글)에서 `__DT_OS_B__` 뒤 ~ `__DT_OS_E__` 앞을 꺼낸다. 출력은 조각으로 와도 이어 붙여 찾고, 최근 64KB 까지만 모은다. **5초** 안에 끝 표지가 오지 않으면 실패(`5초 안에 결과가 오지 않았습니다. 셸 프롬프트에서 다시 눌러 보세요 (셸이 없는 장비는 읽을 수 없습니다)`).
+- **짧은 이름**(머리글에 보이는 값, OS 가 내는 대소문자 그대로, **20글자**를 넘으면 19글자 + `…`):
+  - `NAME=` 이 있으면 `NAME` + 공백 + `VERSION_ID`(없으면 이름만). `NAME` 은 아래 표에 있으면 그 이름, 아니면 낱말 `Linux`·`GNU/Linux` 를 뺀다(남는 게 없으면 그대로). 예: `Rocky Linux`·`9.8` → `Rocky 9.8`, `Ubuntu`·`22.04` → `Ubuntu 22.04`, `CentOS Linux`·`7` → `CentOS 7`, `Debian GNU/Linux`·`12` → `Debian 12`, `Arch Linux`·(없음) → `Arch`.
+
+    | NAME | 짧은 이름 |
+    |---|---|
+    | Red Hat Enterprise Linux, Red Hat Enterprise Linux Server | RHEL |
+    | SUSE Linux Enterprise Server | SLES |
+    | Oracle Linux Server | Oracle Linux |
+    | Amazon Linux | Amazon Linux |
+  - 없으면 `uname -srm` 줄(낱말 2~4개, `:` 가 없는 첫 줄)로: 첫 낱말이 `Darwin` 이면 `macOS`(Darwin 버전은 macOS 버전과 달라 이름만), 아니면 `{첫 낱말} {둘째 낱말의 첫 '-' 앞}` 이고 `Linux` 는 버전을 `주.부` 까지. 예: `FreeBSD 14.1-RELEASE amd64` → `FreeBSD 14.1`, `Linux 3.10.0-1160.el7.x86_64 x86_64` → `Linux 3.10`.
+  - 둘 다 없으면 실패(`출력에서 OS 를 알아내지 못했습니다`).
+- **긴 설명**: `PRETTY_NAME` 과 `uname -srm` 줄을 ` · ` 로 이은 것(있는 것만). 툴팁에 보인다.
+- **결과 반영**: 세션 정보 `remoteOs` 를 바꾸고 `session.state` 를 보낸다. 저장된 서버면 서버 항목 `os` 에 `{name, detail, readAt}` 를 저장하고(있으면 덮어쓴다) `store.changed` 를 보낸다.
+- **못 읽는 때**(오류): 연결이 없음 `연결되어 있지 않습니다` · ZMODEM·XMODEM 전송 중이거나 HEX 로 보는 중 `파일 전송 중이거나 HEX 로 보는 중입니다` · 같은 세션에서 이미 읽는 중 `이미 읽는 중입니다` · 보내기 실패 `명령을 보내지 못했습니다 ({오류})`.
+- **위의 "지금 창에 입력"은 사용자가 버튼을 눌렀을 때만이다.** 메인 창에 앱이 스스로 입력하는 일은 없다(D180).
+- **백그라운드 읽기**(2026-12-02, D180, SSH 만): 창(세션)이 열려 **처음 접속에 성공하면 한 번**, 같은 명령을 터미널과 **별개의 exec 채널**로 실행한다(원격의 로그인 셸이 `셸 -c 명령` 으로 실행, PTY 없음 → 에코·프롬프트가 섞이지 않는다). 재접속 때는 다시 하지 않는다. 출력(표준 출력, 64KB 까지)에서 표지 사이를 위와 같은 규칙으로 읽는다(`.bashrc` 가 찍은 글이 앞에 섞여도 표지로 가린다). 시한 **10초**. 종료 코드가 0 이 아니어도 출력이 있으면 읽는다. 메인 창에는 아무것도 보내지 않고 화면·세션 로그에도 남지 않는다. 사용자 입력으로 치지 않는다. 즉석 접속도 한다(저장은 하지 않음). 성공하면 세션 정보 `remoteOs` 를 바꿔 `session.state` 를 보내고, 저장된 서버면 서버 항목 `os` 의 이름·긴 설명이 **바뀌었을 때만** `{name, detail, readAt}` 로 저장한다(창을 열 때마다 store.json 을 다시 쓰지 않게 — 같으면 `readAt` 도 그대로). 알림 창은 없다. **저장돼 있던 이름(짧은 이름)과 달라졌으면** 메인 창(터미널 화면)에 안내 한 줄 `● 서버 OS 가 바뀌었습니다: {이전} → {새 이름}`(노랑, §3 안내 줄 모양, 앞에 줄바꿈) — 화면 출력이고 셸에는 아무것도 보내지 않는다. 처음 읽은 것(저장된 값 없음)·긴 설명만 바뀐 것(커널 업데이트)·즉석 접속은 안내하지 않는다. **실패하면**(서버가 채널을 더 열지 않음 — `MaxSessions 1` 등, 시간 초과, 표지 없음, 알 수 없음) **아무것도 하지 않는다** — 머리글은 저장된 값, 없으면 `unknown`. 텔넷·시리얼은 별개 채널이 없어 백그라운드로 읽지 않는다.
+- **한계**: 셸이 아닌 상태(vim·less·비밀번호 입력 중)에서는 그 프로그램에 글자가 들어간다 — 확인 창에서 알린다. 셸이 없는 장비(스위치 CLI 등)·Windows `cmd`·PowerShell 은 표지가 나오지 않아 시간 초과로 끝난다.
+
 ## 6. 세션 로그
 - 설정 "터미널 출력 기록"(`sessionLog`)이 켜져 있을 때 **세션을 열 때 한 번** 로그 폴더(`<데이터 폴더>\logs`)에 `{표시 이름}-{YYYYMMDD-HHmmss}.log` 를 **새로 만든다**(권한 소유자 전용, 열린 뒤에 설정을 켠 경우는 아래). 같은 이름이 이미 있으면 `.log` 앞에 `-2`, `-3`, … 을 붙여 없는 이름으로 만든다(세션 하나에 파일 하나). 1000번까지 시도해도 못 만들면 로그 없이 연다.
 - 파일 이름의 표시 이름: 별칭의 `\ / : * ? " < > |` 와 제어 문자는 `_` 로 바꾸고, 앞뒤 공백·점을 지우며, 80자로 자른다. 비면 `session`.
diff --git a/cli-manager-cr/spec/data/store.md b/cli-manager-cr/spec/data/store.md
index 439faf2..73eab9a 100644
--- a/cli-manager-cr/spec/data/store.md
+++ b/cli-manager-cr/spec/data/store.md
@@ -64,6 +64,7 @@
 | notes | 문자열(선택) | |
 | favorite | 불리언(선택) | |
 | lastUsedAt | 숫자(선택) | 밀리초 타임스탬프 |
+| os | 객체(선택) | (2026-12-02, D178) 창 머리글의 [OS 읽기]로 읽은 서버 OS(ui/panes.md §2.8, behavior/session.md §5.2): `name`(짧은 이름, 예 `Rocky 9.8`), `detail`(선택, 긴 설명 `PRETTY_NAME · uname -srm`), `readAt`(읽은 시각, 밀리초). 읽은 적이 없으면 없다. SSH 는 창이 열릴 때 백그라운드로 읽어 이름·긴 설명이 바뀌었으면 덮어쓴다(D180, 실패하면 그대로). 버튼으로 다시 읽으면 통째로 덮어쓴다. 서버 편집으로 저장해도 그대로 남는다(편집 화면에는 없다). 원래 앱은 이 필드를 모른다 |
 | sort | 숫자 | 정렬 키. 새 서버는 생성 시각(밀리초) |
 
 ## 4. 설정 (settings)
diff --git a/cli-manager-cr/spec/ipc.md b/cli-manager-cr/spec/ipc.md
index 25f5ebd..ede7f2d 100644
--- a/cli-manager-cr/spec/ipc.md
+++ b/cli-manager-cr/spec/ipc.md
@@ -52,6 +52,7 @@
 | `session.close` | id | 없음. SFTP 캐시도 정리 |
 | `session.reconnect` | id | 없음 |
 | `session.forwards` | id | (2026-11-27, D142) 지금 연결의 포트 포워딩 배열 — 세션 정보의 `forwards` 와 같은 모양이고 `conns` 가 **묻는 순간의** 연결 수, `up`·`down` 이 접속한 뒤 지금까지의 바이트 수(D151, protocols.md §2.5)다. 연결이 없거나 포워딩이 없거나 모르는 id 면 빈 배열(오류 아님). 포트 포워딩 정보 창을 **열 때 한 번**, 그리고 그 창의 [새로고침]을 누를 때 묻는다(주기적으로 묻지 않는다) |
+| `session.readOs` | id | (2026-12-02, D178) **지금 창의 셸에** OS 를 읽는 명령을 입력하고 결과를 기다린다(최대 5초, behavior/session.md §5.2). 결과 `{name, detail?, readAt}`(store.md §3 `os` 와 같은 모양). 저장된 서버면 서버 항목 `os` 에 저장하고 `store.changed`, 세션 정보 `remoteOs` 를 바꿔 `session.state`. 못 읽으면 오류(까닭 문구) |
 | `session.setHexView` | id, on(bool) | (2026-11-28, D163) 받은 출력을 HEX 로 보일지. 세션 정보 `hexView` 로 알린다 (behavior/serial-tools.md §1) |
 | `session.sendHex` | id, text | (D163) 16진 입력을 바이트로 바꿔 인코딩 없이 보낸다. 결과는 보낸 바이트 수. 16진이 아니면 오류 "16진 바이트가 아닙니다 …" (serial-tools.md §2) |
 | `session.xmodemSend` | id, {oneK?: bool} | (D164) 파일 고르기 창 → XMODEM 보내기 시작. 고르면 true, 취소면 false. 전송은 뒤에서 하고 진행·결과는 터미널 출력으로 (serial-tools.md §3) |
diff --git a/cli-manager-cr/spec/ui/panes.md b/cli-manager-cr/spec/ui/panes.md
index e493645..b4dd792 100644
--- a/cli-manager-cr/spec/ui/panes.md
+++ b/cli-manager-cr/spec/ui/panes.md
@@ -26,7 +26,8 @@
   7. **크게 보기/원래대로** — 탭에 칸이 2개 이상일 때만. 툴팁 "최대화 (Ctrl+Shift+Enter)" / "복원 (Ctrl+Shift+Enter)". 아이콘은 두 상태의 **윤곽이 달라야** 한다(2026-11-23 사용자 지시, D121): 평소에는 **빈 사각형 하나**, 크게 보는 중에는 **겹친 사각형 두 개**(Windows 창의 최대화·복원 버튼과 같은 관례). 크게 보는 중에는 버튼을 **켜진 모양**(강조색 옅은 바탕 + 강조색 아이콘, 다른 켜진 아이콘 버튼과 같은 모양)으로 보여 다른 칸이 가려져 있음을 알린다.
   8. **닫기** — 툴팁 "닫기"
 - 머리글은 칸이 2개 이상일 때 **끌어서 옮길 수 있다**(§7).
-- **포트 포워딩 버튼**(2026-11-27, D137): 접속 대상 문자열 바로 오른쪽 — §2.6.
+- **서버 OS 버튼**(2026-12-02, D178): 접속 대상 문자열 바로 오른쪽(로컬 터미널 제외) — §2.8.
+- **포트 포워딩 버튼**(2026-11-27, D137): 서버 OS 버튼 오른쪽 — §2.6.
 - **전송량**(2026-11-27, D160): 가운데 빈 공간 뒤, 오른쪽 버튼들 바로 왼쪽 — §2.7.
 
 ### 2.2 본문
@@ -91,6 +92,18 @@
 - **제목줄이 흔들리지 않게**: `↑값`·`↓값` 두 칸은 **고정 폭 6글자(화살표 + 5글자), 왼쪽 맞춤, 고정폭 숫자**, 칸 사이 6px 라 값이 바뀌어도 폭이 그대로다(남는 폭은 칸 뒤로 가서 화살표와 숫자가 붙어 있다). 환경 태그도 줄어들거나 꺾이지 않는다. 요소는 줄어들지 않고, 공간이 모자라면 제목·접속 대상이 먼저 말줄임으로 준다. **머리글 폭이 360px 이하이면 통째로 숨긴다**(좁은 분할 칸).
 - 툴팁(접근성 이름도 같음): `전송량 (세션을 연 뒤) — 보냄(입력) {보낸 양} · 받음(출력) {받은 양}` — 여기는 기존 바이트 표기(dialogs.md §1.5, `12.3 KB`).
 
+### 2.8 서버 OS 표시·읽기 (2026-12-02, D178)
+
+원본 앱에 없던 기능이다(사용자 요청: 제목 줄의 SSH 로그인 정보 옆에 OS 정보. 처음에는 unknown, 버튼을 눌러 확인한 뒤 **지금 창에서** 명령을 실행해 읽고, 읽은 값은 저장해 다시 읽으면 갱신. "OS 정보가 길지 않게", "Rocky 9.8 정도로", "대소문자는 일반적인 OS 정보 출력을 따라").
+
+- **언제 보이나**: 칸에 SSH·텔넷·시리얼 세션이 있으면 늘(상태와 무관). **로컬 터미널에는 없다**(이 PC 다).
+- **값**: 저장된 서버면 서버 항목의 `os.name`(data/store.md §3) → 이 세션에서 읽은 값(세션 정보 `remoteOs`, 저장하지 않는 즉석 접속용) → 없으면 **`unknown`**(모든 언어에서 이 글자). 저장된 값은 다음 접속부터 처음부터 보인다.
+- **모양**: 접속 대상 문자열 바로 오른쪽의 작은 알약 버튼 — 높이 18px, 글자 11px, 테두리 `--border`, 글자 `--fg-2`, **최대 폭 16글자, 넘으면 말줄임**. `unknown` 은 점선 테두리·기울임·흐린 글자(`--fg-3`). 호버하면 바탕 `--hover`, 테두리 강조색. **머리글 폭이 320px 이하이면 숨긴다**. 읽는 동안 글자는 `…`.
+- **툴팁**(줄마다): `서버 OS: {이름}`(없으면 `서버 OS: 아직 읽지 않음`) · 긴 설명(있으면, `PRETTY_NAME · uname -srm`) · `읽은 때: {날짜 시각}`(저장된 값만) · `눌러서 읽기 — 지금 창에 명령을 입력합니다`(연결 안 됐으면 `연결된 뒤에 읽을 수 있습니다`). 접근성 이름은 첫 줄.
+- **누르기**: 연결됨이 아니거나 읽는 중이면 누를 수 없다(저장된 값은 그대로 보인다). 누르면 확인 창 — 제목 `서버 OS 읽기`, 본문 `지금 창의 셸에 아래 명령을 입력해 서버 OS 를 읽을까요? 명령과 결과가 터미널에 그대로 보입니다. 셸 프롬프트에서만 쓰세요 — vim 같은 프로그램이 떠 있으면 그 프로그램에 입력됩니다.`, 상세 상자에 **보낼 명령 줄 그대로**, 버튼 [읽기]·[취소]. [읽기]면 `session.readOs`(spec/ipc.md §2) — 동작은 behavior/session.md §5.2.
+- **결과**: 성공하면 알림(ok) `서버 OS: {이름} — 서버 항목에 저장했습니다`(즉석 접속은 `서버 OS: {이름}`), 실패하면 알림(error) `서버 OS 를 읽지 못했습니다: {까닭}`. 실패해도 저장된 값은 그대로 둔다.
+- **SSH 는 창이 열릴 때 백그라운드에서 읽는다**(2026-12-02, D180 — 사용자 지시 "ssh 이면 백그라운드로 처리해줘. 메인에서는 아예 실행하지 말고. 메인 창에서는 사용자의 입력으로만", "창이 열릴 때마다 백그라운드에서 한 번"): SSH 창이 열려 처음 접속되면 터미널과 별개의 채널로 한 번 읽는다(behavior/session.md §5.2 "백그라운드 읽기"). 메인 창에는 아무것도 입력되지 않고 보이지 않으며 알림도 없다. 읽으면 알약이 바뀐다(저장된 서버는 값이 바뀌었을 때 저장). **저장돼 있던 OS 이름과 달라졌으면 메인 창에 안내 한 줄**(노랑, 화면 출력만): `● 서버 OS 가 바뀌었습니다: {이전} → {새 이름}`(사용자 지시 "백그라운드에서 읽어서 os 버전이 바뀌었으면 메인 창에도 알려줘야 한다"). 처음 읽은 것(`unknown` → 값)과 긴 설명만 바뀐 것(커널)은 알약만 바뀐다. **실패하면 그대로** — 저장된 값이 있으면 그 값, 없으면 `unknown`. 텔넷·시리얼은 자동으로 읽지 않는다 — 버튼으로만(메인 창에 입력).
+
 ### 2.5 파일 끌어 놓기
 - 칸 위로 **파일**을 끌어오면 칸 전체에 안내 오버레이가 뜬다. 문구: SFTP 가능 → "서버({업로드 폴더 설정값})로 업로드하고 경로를 입력합니다", 로컬 → "파일 경로를 입력합니다 (이미지는 저장 후 경로)", 그 외 → "파일 경로를 입력합니다". 칸 밖으로 나가면 사라진다.
 - 놓으면 파일을 업로드(또는 경로만)하여 그 경로를 터미널에 입력한다(behavior/terminal.md §4). 운영체제가 파일 경로를 알려 주지 않는 환경에서는 경로를 얻지 못해 아무 일도 일어나지 않을 수 있다(알려진 제약, 별도 대응 필요).
~~~~~~~~

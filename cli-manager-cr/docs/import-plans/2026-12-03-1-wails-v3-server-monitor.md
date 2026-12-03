# 2026-12-03-1 Wails v3.1.0 으로 이전 + 서버 모니터링(CPU·메모리·디스크, 별도 모니터 창, 자석 붙이기, Excel 차트, OS 별 명령)

> 작성: 2026-12-03 · 결정 **D182**(Wails v3 이전) · **D183**(서버 모니터링) · **D184**(한 그래프·글자색·자석 붙이기·서버당 하나·눈금선·테두리 색) · **D185**(Excel 꺾은선 차트) · **D186**(디스크 용량 가장 찬 곳 하나) · **D187**(OS 별 명령) — D181 은 롤백한 "Claude 에게 묻기"에 썼다가 버린 번호라 없다.
> 적용 대상: git 저장소 1.2.0 에 **2026-12-02-1 → -2 → -3 → -4 → -5 → -6 → -7 을 차례로 적용한 상태**(원본 PC 의 로컬 git `2431d2b`).
> **이 계획서 하나로 적용한다** — 바뀌는 **94개 텍스트 파일(수정 67 + 새 파일 27)** — 원본 PC 의 main 에 들어간 것 전부(코드·문구·시험·빌드 스크립트·고지·명세·도움말·결정·작업 기록, 이 계획서 자신만 빼고) — 의 패치가 끝의 **부록 G** 에 있고, 꺼내서 `git apply` 하는 명령이 §C 에 있다. 그림·바이너리 변경은 없다(옆 폴더 없음). §D 는 파일마다 무엇이 왜 바뀌는지의 설명이고, 줄 단위 내용은 부록의 패치가 전부다.
> 두 주제(v3 이전, 모니터링)를 한 계획서로 묶은 까닭: 모니터 창이 v3 의 여러 창 기능 위에서만 동작하고, `main.go`·`backend.ts`·`App.tsx` 등이 두 변경을 함께 담고 있어 따로 적용할 수 없다. 원본 PC 에서는 성격별 4개 커밋(아래 §E)으로 나눠 넣었다.

---

## A. 요청 (2026-12-03, 순서대로)

1. (스케치와 함께) "제목 표시줄에 **와드 같은 아이콘**을 만들고 아이콘을 클릭하면 **모달리스 창**을 띄워서 … 주기적으로 **5초 간격(간격은 설정에서 조절. 1~60)** 으로 **메모리와 cpu** 를 읽어서 **꺾은선 그래프**로 표시 해주도록 **100 기준**으로. … 하나의 창에서 보여 줘도 된다. **마우스를 올리면 툴팁으로 시간과 %**. 창은 하나만 띄우고 **최대 6개의 서버**. 6개가 차면 와드 아이콘을 누르면 알람 창을 띄워준다. 아무것도 없을 때 누르면 새로 창이 뜨고 6분할 된 것 중에 맨 처음에 들어간다. 모니터링 데이터 **저장 시간은 1시간**. 서버 이름 옆에 아이콘이 있어서 **export to excel**. cpu 와 메모리는 전체 cpu 와 메모리 기준으로 100%. 연결된 세션 창을 닫으면 모니터링도 같이 닫히는데, **모니터링이 있으면 … 닫을 거냐고 물어보고**." — "로딩도 많이 걸리는지 확인하고"
2. "walis v3 에서 모달리스 창이 가능 한지 검토해줘." → "본창을 닫으면 모니터링 창이 끝나게는 할 수 있나?" → "**본창에서 모니터링 창이 없으면 띄워야 하고 있으면 닫을 수 있어야** 한다. 또 **본창이 crash 되면 모니터링 창도 종료**되어야 한다."
3. "**branch 를 만들어서 v3 업데이트 후 구현하자.**" (검토 때는 v2 를 두고 본창 아래 패널로 넣는 안을 권했으나 사용자가 v3 를 골랐다 — D182)
4. (써 본 뒤) "**cpu 와 메모리를 하나의 창에** 그려주고, 제목줄에 있는 cpu, 메모리 **글씨를 그래프의 색과 일치**시켜줘. 창을 **마그네틱**으로 만들어줘. **좌우에 붙이면** 모니터링을 한 서버씩 **세로로** … 메인 창의 크기에 따라 변경되도록, **상하에 붙이면** 한 서버씩 **가로로** …"
5. "마그네틱 기능이 안되는데?" → (스크린샷) "위 아래로 붙으면 가로 6개가 보이지 않는다. … 외쪽과 오른쪽 가장자리로 가도 창이 자동으로 붙지 않는다. 위, 아래도 마우스를 놓아야 붙는다." → "**일반적인 자석 창처럼** 만들어줘." → "좌, 우로 붙을 때, 모니터링 창의 **폭이 하나의 cpu & mem 모니터링 크기로 줄어들어야** 하는데…"
6. (스크린샷) "msa01(213) 서버가 2개 들어가면 안된다. **서버 1개에 모니터링은 1개만** 허용하도록 한다. 두 번째로 버튼을 누르면 **이미 모니터링 중이라는 알림창**."
7. "각 그래프에 **외곽선**을 그려주고, 상하를 **4개로 나누어서(25%씩)** 줄을 그어줘. 눈으로 봐도 대충 알 수 있도록."
8. "모니터링 **테두리 색을 각 서버의 세션 테두리 색과 일치**시켜줘."
9. "excel 로 export 할 때 cpu 와 메모리의 **꺾은선 그래프를 excel 안에** 그려 줄 수 있나? excel 의 데이터를 이용해서." → "**hh:mm:ss** 여야 한다. 우리가 초 단위 데이터이니."
10. (디스크 질문 뒤) "용량은 막대 대신 **'가장 찬 곳 하나'만 머리에 짧게** 보이게 추가해줘. 디스크는 여러 개라서 의미가 없을 것 같아." + "제안처럼 **위험도는 색으로** 표시해주고."
11. "이 cpu&메모리&디스크는 linux 에서만 동작하나?" → "**os 를 보고 각 os 맞는 명령어를 사용하도록** 수정해줘."
12. (v3 문제 점검 뒤) 스토어 패키지·실서버 확인 → "windows 의 경우, 여기서 확인하면 되지 않나?" → "아니 **명령어만 확인**해봐. 실제 읽어오는 명령에 문제 없는지."
13. "성격별로 나누어 커밋하고 … import-plans 에 최대한 상세하게 적어줘. 커밋이 완료되면 메인에 merge 하고 … 브랜치는 사용하지 않을 것이다."

아래는 최종 상태만 적는다.

---

## B. 정한 것

| 항목 | 결정 |
|---|---|
| **Wails v3 (D182)** | `github.com/wailsapp/wails/v2 v2.17.1` → **`github.com/wailsapp/wails/v3 v3.1.0`**, 프런트 **`@wailsio/runtime` 3.1.0**. 바뀌는 것은 main 패키지와 화면 어댑터뿐 — 서비스 `App` 의 4개 메서드(`Invoke`·`TermInput`·`TermResize`·`Reply`)와 채널·이벤트 이름은 그대로다. 화면 코드는 v2 모양 어댑터 덕에 안 바뀐다 |
| v3 본창 | `application.New`(서비스 App, 에셋 `BundledAssetFileServer(frontend/dist)`, SingleInstance, Windows 옵션 `WndProcInterceptor`·`AdditionalBrowserArgs`) → `Window.NewWithOptions`(이름 `main`, 크기·최대화·최소 크기 그대로, WebView 기본 우클릭 메뉴 끔) |
| 닫기 확인 | `RegisterHook(events.Common.WindowClosing)` — 세션이 있으면 묻고(버튼 "종료/취소", 매니페스트 있는 exe), 닫기면 `go wailsApp.Quit()` — **모니터 창이 있어도 앱 전체 종료** |
| 단일 실행 (D174 유지) | v3 의 Windows 알림은 메시지 전용 창을 FindWindow 로 찾아 실패하고 앞으로 가져올 권한도 넘기지 않는다 → **우리 넘겨주기 `handOffToRunning` 을 그대로**, 이름만 v3 규약 `wails-app-{id}-sim`·`workingDir`. 첫 앱의 잠금은 v3 SingleInstance |
| 이벤트 | 백엔드는 값들을 언제나 **배열 하나**로 Emit, 프런트 `eventArgs` 가 펼쳐 v2 처럼 콜백 인자로 |
| OS 알림 (D145) | v3 notifications 서비스를 **처음 알림 때 시작**(안 쓰는 사용자에게 레지스트리를 쓰지 않게) |
| 시작 재시도 | 첫 실행이 아닌데 첫 호출이 한 번 실패해 언어 선택 화면이 뜬 일이 한 번 있어(재현 안 됨) 시작 때 저장 데이터 읽기를 **3번까지** 다시 시도 |
| 개발 빌드 | `-tags production` 이 **아닐 때만** 환경 변수 `DARITERM_DEVTOOLS_PORT` 로 WebView2 원격 디버그 포트 — Edge/Playwright 로 실제 앱 화면을 자동 확인(운영 빌드에는 그 코드가 없다) |
| 빌드 | `wails build` 대신 **`tools/build.ps1`(= `make app`)**: 화면 빌드 → `wails3 generate syso`(아이콘·버전·매니페스트, `go run …/v3/cmd/wails3@v3.1.0` — 설치 안 함) → `go build -tags production -trimpath -ldflags "-w -s -H windowsgui"` → `build/bin/dariterm.exe`. `-Dev` 는 `build/bin/dariterm-dev.exe`. 설치 파일은 `makensis` 직접(`tools/installer.ps1`), MSIX 는 `tools/build.ps1` 을 부른다 |
| 업그레이드 영향 | 화면 origin 이 `wails://wails` → `http://wails.localhost` 로 바뀌어 **localStorage 의 화면 설정 3가지(도움말 정렬·도움말 창 크기·스니펫 칸 비율)가 한 번 기본값**으로. 서버·설정·보관함은 파일이라 영향 없음 |
| **모니터링 (D183)** | SSH 세션만. 동시에 **최대 6대**, 칸 0~5, 넣을 때 빈 첫 칸. **서버 하나에 하나**(D184) — 같은 서버 = 저장된 서버면 서버 항목 id, 즉석 접속이면 `user@host:port`(대소문자 무시). 이미 있으면 새 칸 없이 모니터 창을 앞으로 + "이미 모니터링 중" 알림. 이 판정은 6칸이 찼는지보다 먼저 |
| 읽는 방법 | 세션의 SSH 연결에서 **터미널과 별개의 exec 채널 하나**(칸마다)를 열어 두고 서버의 반복문이 주기마다 값을 내보낸다 — 메인 창·화면·세션 로그에는 아무것도 없다. `MaxSessions 1` 서버는 채널이 거부돼 `refused`(10초마다 다시 시도) |
| 주기·보관 | 설정 > 연결 **서버 모니터링 주기(초)** `monitorIntervalSec` 1~60, 기본 5. 바꾸면 읽는 중인 칸을 새 주기로 다시 시작. 표본은 받은 시각과 함께 **1시간** 보관, 앱을 끄거나 칸을 닫으면 사라짐 |
| 값 | CPU % = 두 표본 사이 (전체 − 쉼)/전체(모든 코어 합, 0~100, 첫 표본엔 없음). 메모리 % = (전체 − 쓸 수 있는 양)/전체(캐시는 쓸 수 있는 양). 소수 첫째 자리, 없으면 −1 |
| **OS 별 (D187)** | 먼저 **유닉스용 sh 반복문**(로그인 셸이 csh·fish 여도 되게 `sh -c '…'`) — 처음에 `uname -s` 로 갈래: **Linux**(그 밖 — /proc 가 있는 WSL·Cygwin·Git Bash 포함) `/proc/stat`·`/proc/meminfo` · **Darwin** `iostat -n 0 -c 2 -w 1` 마지막 줄 100−id(1초 잰 값, 그만큼 덜 잠) + `sysctl hw.memsize` + `vm_stat`(free+inactive+speculative 페이지) · **FreeBSD** `sysctl kern.cp_time hw.physmem hw.pagesize vm.stats.vm.v_free_count vm.stats.vm.v_inactive_count`. 이 채널이 **표본 없이 끝나면**(sh 가 없는 Windows 서버) **Windows 용 PowerShell**(`powershell -NoProfile -NonInteractive -EncodedCommand <UTF-16LE base64>` — WMI `Win32_PerfRawData_PerfOS_Processor`(_Total) 원시값 차이, `Win32_OperatingSystem` TotalVisibleMemorySize·FreePhysicalMemory, `Win32_LogicalDisk` DriveType 3) 으로 다시 연다. 한쪽이 표본을 보내면 그 뒤로는 그 명령만, 연결이 살아 있는데 둘 다 표본 없이 끝나면 `unsupported`. 모든 갈래가 같은 줄 모양(`C`·`M`·`S`·`V`·`I`·`D`·`E`)이라 해석은 하나. 서버 항목에 저장된 OS(D178)는 보지 않는다(unknown 이거나 낡았을 수 있어서) |
| Windows 뒷정리 | .NET Framework 의 `[Console]::Out`·FileStream 은 끊긴 파이프 오류(ERROR_NO_DATA)를 조용히 버려 칸을 닫아도 서버에 PowerShell 이 남았다 → 표준 출력 핸들을 **`AnonymousPipeClientStream`** 으로 열어 쓰고 쓰기 오류면 `exit` |
| **디스크 (D186)** | 같은 반복문에서 ⌈60/주기⌉ 번째 표본마다(약 1분, **첫 표본은 바로**) `df -Pk`(BSD·macOS 의 512바이트 단위를 피하려 `-k`). 가상 파일시스템(tmpfs·devtmpfs·udev·overlay·shm·none·rootfs·efivarfs·squashfs·devfs·map)·`/dev/loop*`·`/proc`·`/sys`·`/run`·`/dev`·`/snap` 아래·크기 0·macOS `/System/Volumes/*`(Data 만 남김) 빼고, 같은 장치는 가장 짧은 마운트 하나, 사용률 높은 순 |
| 디스크 표시 | 칸 머리에 **가장 찬 마운트 하나** `/var 93%` — 보통 흐린 글자, **80% 이상 주황, 90% 이상 빨강**. 툴팁에 모든 마운트(`/var  93% · 남은 3.5 GB / 50.0 GB`). 그래프·Excel 에는 넣지 않는다. 디스크 I/O(바쁨)는 넣지 않는다 |
| **모니터 창** | 별도 **모달리스 창 하나**(`?view=monitor`, 제목 "DariTerm — 서버 모니터링", 최소 260×160, 위치·크기·붙은 쪽은 데이터 폴더 `monitor-window.json`). 본창 왼쪽 위 아이콘 줄의 **Activity 아이콘**으로 열고 닫기(모니터링이 있으면 닫을 때 묻는다 — "멈추고 닫기"). 본창을 닫으면 함께 닫힌다. **본창이 죽으면**: 본창 화면이 2초마다 `app.heartbeat`, 30초 동안 없으면 백엔드가 앱을 끝낸다(최소화 중엔 감시하지 않음) |
| 칸 (6칸 고정) | 머리: 서버 이름(굵게)·접속 대상(흐리게)·**`CPU 37%`(파랑 `#4f8cff`) `메모리 62%`(초록 `#22c55e`)**·디스크·[Excel] 아이콘·[멈춤 ✕]. 그래프 **하나에 두 선**, 세로 0~100%, **외곽선 + 25% 간격 점선 3개(75·50·25%) + 왼쪽 눈금 글자**, 가로는 처음 표본부터 지금(최소 5분·최대 1시간, 1초마다 흐름), 값이 없거나 주기의 2.5배보다 길게 끊기면 선을 끊는다. 마우스: 가장 가까운 표본에 세로 점선·두 점·툴팁 `14:03:25 · CPU 37% · 메모리 62%`. **칸 테두리 = 세션 창 테두리**(운영 prod 면 빨강, 아니면 세션 색, 없으면 기본). 상태 글: 연결 기다리는 중 / MaxSessions 거부 / 이 OS 는 모니터링할 수 없음 |
| 와드 아이콘 | SSH 창 머리글(서버 OS 옆)의 심전도 모양. 연결됨 "이 서버를 모니터링", 모니터링 중(켜짐, 같은 서버면 다른 창에서도 켜짐) "모니터링 중 — 누르면 모니터링 창을 앞으로", 연결 안 됨 비활성. 6칸이 차 있으면 "모니터링은 최대 6개까지" 알림 |
| 세션 닫기 | 모니터링 중인 세션 창을 닫으면 먼저 묻고("{이름} 를 모니터링하고 있습니다 …"), 닫으면 그 칸도 멈춘다(`session.close` 가 칸을 뺀다) |
| **자석 붙이기 (D184)** | 모니터 창을 끄는 도중 본창 가장자리 **24px** 안(바깥 옆 또는 본창 위에 겹쳐 그 가장자리에 맞춤)이면 **WM_MOVING 에서 바로 딱 붙는다**. 놓으면 그쪽에 맞춰 크기·배치: **좌우 = 서버 한 칸 폭의 세로 한 줄(높이는 본창과 같게)**, **위아래 = 가로 한 줄(폭은 본창과 같게)**. 작업 영역에 자리가 모자라면 모니터 창을 줄이고(최대 폭 1/4·높이 1/3), 그래도 모자라면 본창을 줄인다. 본창을 옮기거나 크기를 바꾸면(이동 끝·크기 끝·복원) 따라간다. 멀리 끌어 놓으면 떨어져 붙기 전 크기의 6칸으로. 좌표는 DWM 의 보이는 사각형(그림자 제외) 기준. Windows 만(다른 OS 는 붙이지 않음) |
| **Excel (D183·D185)** | `.xlsx` 를 직접 만든다(외부 라이브러리 없음): 시트에 **시각**(이 PC 시간대 실제 날짜 값, 서식 `yyyy-mm-dd hh:mm:ss`)·**CPU (%)**·**메모리 (%)**, 머리글은 화면 언어. **꺾은선 차트**(E2~S24): 두 계열이 시트 범위를 가리킴(값을 고치면 차트도 바뀜), 제목 서버 이름, 가로축 시각 **`hh:mm:ss`**(날짜 축으로 바뀌지 않게 고정 — 날짜 축이면 하루 단위로 묶여 모든 점이 한 자리에 몰린다), 세로축 0~100 25% 점선, 범례 아래, 빈 칸은 선을 끊음. 표본이 없으면 차트 없음 |
| 부하 | 서버: 주기마다 셸 내장 `read` 로 /proc 를 읽고 새 프로세스는 `sleep` 하나(디스크 주기엔 `df` 하나) — 실측 약 0.3% CPU. 표본 하나 약 150바이트. 이 PC: 모니터 창 WebView 렌더러 약 84MB(창을 닫으면 반환) |
| 고르지 않은 안 | v2 유지 + 본창 아래 패널(모니터를 앱 밖으로 못 꺼냄) · CPU·메모리 그래프 두 개(처음 판 — D184 에서 하나로) · 놓을 때만 붙기(사용자 "일반적인 자석 창처럼") · 디스크 마운트마다 막대(사용자 "가장 찬 곳 하나만") · 디스크 I/O · 서버 항목의 OS 로 명령 고르기 · Windows 에서 `Get-Counter`(카운터 이름이 Windows 언어마다 다름) |

---

## C. 적용 순서

작업 위치: **git 저장소 최상위**. 이 계획서는 `cli-manager-cr/docs/import-plans/2026-12-03-1-wails-v3-server-monitor.md` 에 둔다.

### C.0 전제 확인

```powershell
Select-String -Path cli-manager-cr/docs/decisions.md -Pattern '^\| D180 ' | Measure-Object | % Count     # 1 (2026-12-02-7 적용됨)
Select-String -Path cli-manager-cr/docs/decisions.md -Pattern '^\| D182 ' | Measure-Object | % Count     # 0 (아직 안 함)
Select-String -Path cli-manager-cr/go.mod -Pattern 'wailsapp/wails/v2 v2.17.1' | Measure-Object | % Count # 1
Test-Path cli-manager-cr/internal/monitor                                                                  # False
```

### C.1 패치 꺼내기 + 적용 (PowerShell)

```powershell
$plan = 'cli-manager-cr/docs/import-plans/2026-12-03-1-wails-v3-server-monitor.md'
$text = [IO.File]::ReadAllText((Resolve-Path $plan), [Text.Encoding]::UTF8) -replace "`r`n", "`n"
$utf8 = New-Object Text.UTF8Encoding($false)
$rx = [regex]'(?s)<!-- FILE: (?<path>[^ ]+) -->\n~{8}[a-z]*\n(?<body>.*?)\n~{8}\n'
foreach ($m in $rx.Matches($text)) {
  $path = $m.Groups['path'].Value
  [IO.File]::WriteAllText((Join-Path (Get-Location) $path), $m.Groups['body'].Value + "`n", $utf8)
  "{0}  {1}" -f (Get-FileHash $path -Algorithm SHA256).Hash.ToLower(), $path
}
git apply --check --ignore-whitespace v3-monitor.patch
git apply --ignore-whitespace v3-monitor.patch
Remove-Item v3-monitor.patch
git status --short   # 수정 67 + 새 파일 27 (새 폴더 internal/monitor/ 는 한 줄로 보인다)
```

bash:

```bash
python3 - <<'PY'   # python3 이 Store 별칭뿐인 Windows 는 python
import re, hashlib
t = open('cli-manager-cr/docs/import-plans/2026-12-03-1-wails-v3-server-monitor.md', encoding='utf-8').read().replace('\r\n', '\n')
for m in re.finditer(r'(?s)<!-- FILE: (\S+) -->\n~{8}[a-z]*\n(.*?)\n~{8}\n', t):
    p, body = m.group(1), m.group(2) + '\n'
    open(p, 'w', encoding='utf-8', newline='\n').write(body)
    print(hashlib.sha256(body.encode('utf-8')).hexdigest(), p)
PY
git apply --check --ignore-whitespace v3-monitor.patch && git apply --ignore-whitespace v3-monitor.patch && rm v3-monitor.patch
```

꺼낸 패치의 SHA256 (LF): `86ccc4caacf6bc8a9ad10629b482182ddc60871faacd495cdbb2da77287f1928`

### C.2 의존성 받기 (패치 뒤 꼭)

```powershell
cd cli-manager-cr
go mod download                 # wails/v3 v3.1.0 과 그 의존성(go.sum 은 패치에 있음)
cd frontend; npm ci; cd ..      # @wailsio/runtime 3.1.0 (package-lock.json 은 패치에 있음)
```

- **Wails v2 CLI(`wails`)는 더 쓰지 않는다.** v3 CLI(`wails3`)도 설치하지 않는다 — `tools/build.ps1`·`installer.ps1` 이 `go run github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0 generate …` 로 그때 받아 쓴다(Go 모듈 캐시).
- **패치 밖 파일은 바꾸지 않았다**: 빌드 템플릿 `build/appicon.png`·`build/windows/{icon.ico,info.json,wails.exe.manifest}`·`build/windows/installer/{project.nsi,wails_tools.nsh}`·`build/windows/msix/AppxManifest.xml`·`wails.json` 은 git 에 있는 그대로 쓴다(`tools/build.ps1` 이 `info.json`·매니페스트의 자리표시를 `wails.json` 값으로 채운 임시 사본 `build/windows/tmp-res/` 를 만든다). 무시되는 `build/windows/installer/resources/license.txt`·`installer/tmp/MicrosoftEdgeWebview2Setup.exe` 는 `tools/installer.ps1` 이 매번 만든다. 그림·바이너리 변경은 없다.
- 설치 파일은 지금처럼 NSIS(`makensis`)가 필요하다 — `tools/installer.ps1` 이 직접 부른다(`docs/host-settings/01`). MSIX 는 지금처럼 Windows SDK·ffmpeg.
- `docs/host-settings/07_claude-code-cli.md`·`setup.ps1`·`check.ps1` 의 Claude Code CLI 는 **선택**(빌드와 무관, 원본 PC 에 설치한 기록). `setup.ps1` 을 돌리면 공식 설치 스크립트로 설치한다 — 원치 않으면 그 부분을 건너뛴다.

### C.3 검증

```powershell
cd cli-manager-cr
go build ./... ; go vet ./...
go test ./...                                       # gcc 가 있으면 -race. 새 패키지 internal/monitor, 새 시험 channels_monitor_test·main_dock_test·sshconn TestStartStreamMonitor
cd frontend; npx tsc --noEmit; npm test; cd ..      # 기대 75개 파일 561개 (새 MonitorWindow.test.tsx·backend.v3.test.ts)
powershell -File tools/build.ps1                    # = make app → build/bin/dariterm.exe
```

- `internal/monitor` 의 `TestWindowsCommandValuesAndExit`·`TestWindowsCommandLocal`(Windows 만)은 이 PC 에서 PowerShell 을 실제로 돌려 약 15초 걸린다. `-short` 면 건너뛴다.
- `TestStartStreamMonitor`(sshconn)·`TestCommandBranchesWithFakeTools`(monitor)는 `sh`(Git Bash 등)가 있어야 돈다 — 없으면 건너뛴다.
- **`TestContractChannels` 가 `store.get: 응답이 고정 파일과 다릅니다` 로 실패하면** 줄 끝 문제다 — `core.autocrlf=true` 인 저장소에서 `git apply` 가 고정 파일 `frontend/src/ipc/contract/*.json` 을 CRLF 로 쓰면 바이트 비교가 깨진다(내용은 같다). LF 로 바꾸고 다시 돌린다: PowerShell `Get-ChildItem cli-manager-cr/frontend/src/ipc/contract/*.json | % { $t = [IO.File]::ReadAllText($_.FullName) -replace "`r`n", "`n"; [IO.File]::WriteAllText($_.FullName, $t, (New-Object Text.UTF8Encoding($false))) }` · bash `sed -i 's/
$//' cli-manager-cr/frontend/src/ipc/contract/*.json`
- 실서버 시험은 따로: `$env:DT_HOST='<서버>'; $env:DT_USER='<계정>'; $env:DT_KEY='<개인 키>'; go test -tags realserver -count=1 -v -run TestRealServer ./internal/monitor/`

---

## D. 파일별 설명

### D.1 Wails v3 이전 (D182)

| 파일 | 바뀌는 것 |
|---|---|
| `go.mod`·`go.sum` | `wailsapp/wails/v2 v2.17.1` → `wailsapp/wails/v3 v3.1.0`, 간접 의존성 정리(echo·go-webview2 등 v2 전용 빠짐, coder/websocket·purego 등) |
| `main.go` | v3 진입점: 단일 실행 넘겨주기 → `application.New`(Name·Description·Services `App`·Assets `BundledAssetFileServer`·SingleInstance·Windows `{AdditionalBrowserArgs: debugBrowserArgs(), WndProcInterceptor: dockInterceptor(…)}`) → 본창 → `WindowClosing` 훅(닫기 확인 → `go Quit()`) → 모니터 창 관리자(`newMonitorWindow`, `app.SetMonitorHost`) → 본창 DidMove·DidResize·Restore 에서 `followMain()`. OS 알림 `wailsWindow.Notify` 는 notifications 서비스를 처음 알림 때 `ServiceStartup` |
| `main_window.go` | 창 API(최대화 토글·원래 크기·위치 복원 `WindowRuntimeReady`·대화상자·화면 정보)를 v3 로 |
| `instance.go`·`instance_windows.go`·`instance_other.go`·`instance_windows_test.go` | 넘겨주기 대상 이름을 v3 규약 `wails-app-{id}-sim`, 작업 폴더 `workingDir` 로 |
| `devtools_debug.go` (**새**, `!production`) | `debugBrowserArgs()` — `DARITERM_DEVTOOLS_PORT` 가 있으면 `--remote-debugging-port=<포트>` |
| `devtools_prod.go` (**새**, `production`) | 빈 `debugBrowserArgs()` |
| `frontend/package.json`·`package-lock.json` | `@wailsio/runtime` 3.1.0 |
| `frontend/src/ipc/backend.ts` | v3 어댑터 `loadWailsV3` — `Call.ByName("main.App.<메서드>")`, `Events.On` 콜백 데이터를 `eventArgs` 로 펼침, 실제 앱 판별은 `window._wails.invoke` |
| `frontend/src/ipc/backend.v3.test.ts` (**새**) | `eventArgs`(배열·값 하나·없음)와 어댑터 호출 모양 |
| `frontend/src/main.tsx` | `?view=monitor` 면 모니터 창 화면(`MonitorApp`), 아니면 본창 |
| `frontend/src/state/app.ts` | 시작 때 `store.get` 등 첫 읽기를 3번까지 다시 시도 |
| `frontend/src/screens/SettingsAbout.test.tsx` | 정보 화면의 오픈소스 목록에 `github.com/wailsapp/wails/v3`(v2 대신) |
| `frontend/src/lib/help.test.ts`·`screens/HelpDialog.test.tsx` | 도움말 주제 30 → 31개, `monitor` 는 `log` 다음 |

### D.2 모니터링 백엔드 — `internal/monitor` (새 패키지, D183·D185~D187)

| 파일 | 바뀌는 것 |
|---|---|
| `probe.go` (**새**) | 주기 범위 `ClampInterval`(1~60, 0 이하 → 5). `Command(주기)` — 유닉스 sh 반복문(OS 갈래, 디스크 주기 `diskEvery`, macOS 는 `sleep 주기-1`). `g_cszWindowsScript`·`WindowsCommand(주기)` — PowerShell 반복문을 UTF-16LE base64 로. 해석기 `parser.feedLine`: `C cpu …`(리눅스·Windows 누적), `M 키: KB`(리눅스·Windows 메모리), `S 이름: 값`(sysctl), `V …`(vm_stat, 페이지 크기 머리줄), `I us sy id`(iostat), `D <df 줄>`, `E`(표본 끝 → `Sample{t, cpu, mem, disk?}`). `cpuPercent`·`memPercent`(MemAvailable 없으면 MemFree+Buffers+Cached)·`parseCpTime`·`parseIostatCpu`·`otherMemPercent`(FreeBSD·macOS)·`summarizeDisk`/`isRealMount`/`parseDfLine`. `unsupported()` = 표본은 왔는데 값이 하나도 없음 |
| `manager.go` (**새**) | `Manager` — 칸 6개(`G_ciSlots`), 상태 `running`·`waiting`·`refused`·`unsupported`, `Add`(같은 서버 `ErrAlready`, 가득 `ErrFull`)·`Remove`·`RemoveAll`·`Count`·`Has`·`SetInterval`(다시 시작)·`List`·`Samples`. 칸마다 고루틴 `run`: 세션 연결 대기(2초) → `StartStream(명령)` → `readStream` → 끊기면 다시. **명령 바꾸기**: 표본 없이 끝나면(연결은 살아 있음) sh ↔ Windows, 표본을 보낸 명령은 고정, 둘 다 실패면 `unsupported`. 1시간 넘은 표본 버림. 이벤트 `monitor.state`·`monitor.sample` |
| `xlsx.go` (**새**) | `WriteXlsx` — OOXML 을 직접(zip): 시트(시각 날짜 서식·CPU·메모리, 빈 값은 빈 칸), 꺾은선 차트(`chart1.xml`, 계열 2개가 시트 범위 참조, 가로축 `c:catAx` + `c:auto val="0"` + `hh:mm:ss`, 세로축 0~100 major 25), drawing·관계·콘텐츠 형식 |
| `monitor_test.go` (**새**) | CPU·메모리 계산, 명령 모양, 해석기 표본, 관리자(칸·가득·재사용·세션 닫힘·주기 변경), refused·unsupported, 1시간 보관, xlsx(파일 구조·차트 부품·날짜 값), 서버당 하나, 디스크 요약 |
| `os_test.go` (**새**) | FreeBSD·macOS 해석, 명령의 OS 갈래·Windows 스크립트(base64 풀어 확인), sh 실패 → PowerShell 로 바꿈, 둘 다 실패 → unsupported, 한 번 된 명령은 끊겨도 안 바꿈, **가짜 `uname`·`iostat`·`sysctl`·`vm_stat`·`df` 로 Darwin·FreeBSD 갈래를 실제 sh 에서**, 이 PC PowerShell 실행(Windows) |
| `wincmd_windows_test.go` (**새**, Windows) | `cmd /c` 로 Windows 명령을 돌려 같은 때의 포맷 카운터·사용 가능 메모리·논리 디스크와 비교(메모리 ±3%), **출력을 닫으면 PowerShell 이 스스로 끝나는지**(남은 자식 PowerShell 0) |
| `realserver_test.go` (**새**, 태그 `realserver`) | 실서버: 관리자 전체 흐름(명령 하나·running·간격), 메모리 = `free -k`(±3%), 가장 찬 디스크 = `df -Pk`, CPU ≈ `vmstat 1 2`(±15%), 멈춘 뒤 반복문이 남지 않음 |
| `internal/sshconn/exec.go` | `Conn.StartStream(명령)` — exec 채널을 열어 표준 출력 Reader 와 닫기 함수를 돌려준다(끝나지 않는 명령용) |
| `internal/sshconn/keygen_test.go` | `TestStartStreamMonitor` — 시험용 SSH 서버(이 PC 의 sh) 위에서 관리자로 표본 3개 |

### D.3 앱 연결 (D183·D184)

| 파일 | 바뀌는 것 |
|---|---|
| `main_monitor.go` (**새**) | `monitorWindow`(`MonitorHost` 구현): `Open`(없으면 만들고 앞으로, 최소 260×160, `monitor-window.json` 의 위치·크기·붙은 쪽 복원)·`Close`·`IsOpen`·`DockSide`·`SaveFileAs`(xlsx 저장 대화상자). 모니터 창의 닫기 훅(모니터링이 있으면 묻고 모두 멈춤), 이동·크기 끝(`WindowEndMove`/`EndResize`)에서 `onDragEnd` → 붙일 쪽이면 `dockTo`(좌우면 `shrinkToSlot` 로 한 칸 폭), 떨어지면 `restoreFloatSize`. `followMain`(본창이 움직이면 따라감), `setDock`(이벤트 `monitor.dock`), 상태 저장 |
| `main_dock.go` (**새**) | 순수 계산: `rect`, `G_ciDockSnap = 24`, `snapSide`(바깥·안쪽 가장자리, 가장 가까운 쪽), `magnetSnap`(끄는 중 붙은 사각형), `fitDock`(작업 영역 안에서 붙은 크기 — 모니터 최대 폭 1/4·높이 1/3, 모자라면 본창 줄이기), `slotSize`(한 칸 크기), `bVertical` |
| `main_dock_windows.go` (**새**) | DWM 확장 프레임으로 보이는 사각형 읽기·놓기(`SetWindowPos`), 작업 영역, 물리 최소 크기, `dockInterceptor` — `WM_MOVING`(0x0216)에서 `magnetSnap` 으로 끄는 사각형을 바꿔 **끄는 도중에 붙는다** |
| `main_dock_other.go` (**새**) | 다른 OS: 붙이지 않음(빈 구현) |
| `main_dock_test.go` (**새**) | snapSide(바깥·안쪽·멀리), magnetSnap, fitDock(오른쪽·아래·자리 모자람 → 본창 줄이기, 사용자 상황 1890~2560 재현), slotSize |
| `internal/app/channels_monitor.go` (**새**) | 채널 `monitor.list`(칸·주기·붙은 쪽, 표본 포함)·`monitor.add`(`{slot, already?, full?, title?}`, SSH 아니면 오류)·`monitor.remove`·`monitor.window`(`open`·`close`·`status`)·`monitor.export`·`app.heartbeat`. `monitorServerKey`(서버 항목 id 또는 `target:` 소문자). 세션 출처(제목·대상·색·환경·exec 러너). 신호 감시: 2초 신호, 30초 없으면 앱 끝냄(최소화 중 건너뜀, 시한은 고루틴 시작 때 고정). 설정 `monitorIntervalSec` 바뀌면 `SetInterval` |
| `internal/app/channels_monitor_test.go` (**새**) | 채널 흐름(넣기·이미·가득·빼기·창·SSH 아님), 서버 열쇠, 신호 감시 |
| `internal/app/app.go` | 모니터 관리자 만들기·채널 등록, `SetMonitorHost` |
| `internal/app/channels_session.go` | `session.close` 가 그 칸을 뺀다 |
| `internal/app/ssh_app.go` | `sshSession.StartStream` → `conn.StartStream`(monitor.StreamRunner) |
| `internal/store/store.go` | 기본 설정 `monitorIntervalSec: 5` |

### D.4 화면

| 파일 | 바뀌는 것 |
|---|---|
| `frontend/src/state/monitor.ts` (**새**) | 상태 저장소(칸·표본·주기·붙은 쪽·창 열림), `MONITOR_SLOTS`, `monitorServerKey`, `slotBorderColor`(prod → `var(--danger)`, 아니면 세션 색), `addMonitor`(already·full 알림 창), `toggleMonitorWindow`(닫을 때 확인), `confirmMonitorClose`(모니터링 중 세션 닫기 확인), 이벤트 구독, `MonitorMount`·`latestDisk`·`diskLevel`(≥90 danger, ≥80 warn) |
| `frontend/src/screens/MonitorWindow.tsx` (**새**) | `MonitorApp`(모니터 창 화면, 구독), `MonitorGrid`(항상 6칸, 배치 grid·vertical·horizontal = `data-layout`), `SlotCard`(머리·값 색·디스크 span·툴팁·Excel·멈춤·상태 글·테두리 색), `Chart`(SVG 두 선, 외곽선, 눈금선 `data-testid=mon-gridline` 3개, `.mon-ticks`, 마우스 툴팁 — 오른쪽 절반이면 왼쪽으로 펼침). 계산 함수 `timeDomain`·`lineSegments`·`nearestSample`·`diskTip` |
| `frontend/src/screens/MonitorWindow.test.tsx` (**새**) | 그래프 계산, 6칸·값·툴팁, 붙은 배치, 디스크(가장 최근 df·색·툴팁), 테두리 색, 와드 아이콘 알림, 세션 닫기 확인 |
| `frontend/src/App.tsx` | 모니터 이벤트 구독, 2초마다 `app.heartbeat` |
| `frontend/src/screens/Panes.tsx` | `PaneMonitorButton`(와드 아이콘, 서버 열쇠로 켜짐) — 서버 OS 알약 옆 |
| `frontend/src/screens/Shell.tsx` | 왼쪽 위 아이콘 줄에 Activity 아이콘(모니터 창 토글, 열려 있으면 켜짐) |
| `frontend/src/state/workspace.ts` | 세션 창을 닫을 때 모니터링 중이면 `confirmMonitorClose` |
| `frontend/src/screens/SettingsConnection.tsx` | "서버 모니터링 주기 (초)" 숫자 칸(1~60) |
| `frontend/src/ipc/types.ts`·`lib/defaults.ts` | 설정 `monitorIntervalSec` |
| `frontend/src/ipc/contract/store.get*.json` | 계약 고정 파일에 `monitorIntervalSec: 5` |
| `frontend/src/ipc/fakeBackend.ts` | 가짜 `monitor.*`(표본 흉내, 칸마다 디스크 58·84·93%, `__dtFakeDock` 로 붙은 쪽 흉내) — 개발 서버·화면 캡처용 |
| `frontend/src/styles/app.css` | `mon-*` 스타일(격자·세로·가로 배치, 칸, 값 색 `.mon-v.cpu #4f8cff`·`.mon-v.mem #22c55e`, `.mon-v.disk`/`.warn`/`.danger`, 그래프·눈금·툴팁, 와드 아이콘) |

### D.5 문구 — `locales/*.json` (10개 언어, 36키)

화면 27개: `mon.tool` · `mon.toolOpenTitle` · `mon.toolCloseTitle` · `mon.paneAdd` · `mon.paneOn` · `mon.paneNeedConnect` · `mon.fullTitle` · `mon.full` · `mon.already` · `mon.closeTitle` · `mon.closeAsk` · `mon.closeOk` · `mon.sessionCloseTitle` · `mon.sessionCloseAsk` · `mon.sessionCloseOk` · `mon.mem` · `mon.diskTitle` · `mon.diskRow` · `mon.tip` · `mon.export` · `mon.remove` · `mon.empty` · `mon.stateWaiting` · `mon.stateRefused` · `mon.stateUnsupported` · `mon.intervalLabel` · `mon.intervalHelp`.
백엔드 9개: `be.mon.windowTitle` · `be.mon.closeAsk` · `be.mon.closeOk` · `be.mon.exportTitle` · `be.mon.colTime` · `be.mon.colCpu` · `be.mon.colMem` · `be.mon.notSsh` · `be.mon.full`.
한국어 값 예: `mon.already` "{name} 서버는 이미 모니터링 중입니다. 서버 하나에 모니터링은 하나만 할 수 있습니다.", `mon.diskRow` "{mount}  {pct}% · 남은 {free} / {size}", `mon.stateUnsupported` "이 서버의 OS 는 모니터링할 수 없습니다 (Linux·macOS·FreeBSD·Windows 만)". 10개 언어 값은 부록 패치에 전부 있다.

### D.6 빌드 도구·고지

| 파일 | 바뀌는 것 |
|---|---|
| `tools/build.ps1` (**새**) | 화면 빌드(`npm run build`) → `wails.json` 의 버전·회사·저작권으로 `build/windows/info.json`·`wails.exe.manifest` 자리표시를 채운 임시 사본 → `wails3 generate syso`(go run) → `go build -tags production -trimpath -ldflags "-w -s -H windowsgui" -o build/bin/dariterm.exe`. `-Dev` 는 production 태그 없이 `dariterm-dev.exe` |
| `tools/installer.ps1` | `wails build -nsis` 대신: `tools/build.ps1` → `wails_tools.nsh` 제품 정보를 wails.json 에서 → WebView2 설치 도우미 생성(wails3) → `makensis` |
| `tools/msix.ps1` | 앱 빌드를 `tools/build.ps1` 로 |
| `Makefile` | `app` 대상(= tools/build.ps1) |
| `tools/notices/main.go` | npm `@wailsio/runtime` 의 라이선스 원문을 같은 저장소의 Go 모듈(wails/v3)에서 읽는다(npm 패키지에 LICENSE 가 없어서) |
| `THIRD_PARTY_NOTICES.md`·`frontend/src/generated/third-party-notices.md` | `make notices` 로 다시 만든 고지(v2 전용 모듈 빠지고 v3·새 의존성) |
| `.gitignore` | `build/windows/tmp-res/`(build.ps1 의 임시 리소스), `*.syso` |

### D.7 명세·도움말·기록

| 파일 | 바뀌는 것 |
|---|---|
| `spec/behavior/monitor.md` (**새**) | §1 대상(SSH, 6대, 서버당 하나, OS), §2 읽는 방법(명령·주기·값·디스크) + **§2.1 OS 별**(표, 명령 바꾸기, Windows 뒷정리), §3 상태와 다시 시도, §4 모니터 창과 본창(열고 닫기·신호 감시), §5 Excel(열·차트), §6 한계(실서버 확인 결과 포함) |
| `spec/ui/monitor.md` (**새**) | §1 본창(와드 아이콘·위쪽 아이콘·설정 칸), §2 모니터 창(칸 머리·디스크·그래프·툴팁·테두리), §3 자석 붙이기 |
| `spec/ipc.md` | v3 호출 규약, 채널 `monitor.*`·`app.heartbeat`, 이벤트 `monitor.state`·`monitor.sample`(`disk?`)·`monitor.window`·`monitor.dock` |
| `spec/data/store.md`·`spec/ui/settings.md` | `monitorIntervalSec` |
| `spec/ui/panes.md` | 머리글에 와드 아이콘 |
| `spec/behavior/lifecycle.md` | 닫기 확인 대화상자 — v3 는 지정한 버튼 이름(종료/취소)을 쓴다(공용 컨트롤 v6 매니페스트가 있으면 TaskDialog, 없으면 예/아니요 메시지 상자) |
| `spec/ui/help.md`·`spec/README.md` | 도움말 주제 31개(#monitor), 명세 목록에 monitor 2개 |
| `locales/help/ko.md`·`en.md` | 새 주제 "서버 모니터링 {#monitor}" / "Server monitor" — 아이콘, 열고 닫기, 주기·보관, 그래프·Excel, 디스크 용량(색), 자석 붙이기, 별개 통로·MaxSessions, OS 자동, 닫기 확인 |
| `docs/decisions.md` | D182~D187 |
| `CHANGELOG.md` | 미배포 절 — 새 기능(모니터링·그래프·자석·Excel·디스크·OS), 바뀐 것(v3, localStorage 3가지 초기화, `make app`) |
| `CLAUDE.md` | 실행 파일은 `tools/build.ps1`, 빠른 명령(`wails build` 줄 지움, `make app`), 계획서 인덱스에 이 계획서 |
| `locales/README.md` | 빌드 명령 |
| `docs/host-settings/05_build-toolchain.md`·`README.md` | Wails v2 CLI 는 더 쓰지 않음, v3 CLI 는 설치하지 않음(go run), NSIS 는 installer.ps1 이 직접 |
| `.claude/wip/archive/2026-12-03-*.md` (**새** 3개) | 작업 기록: v3·모니터링(`wails-v3-monitor`), 롤백한 "Claude 에게 묻기"(`ask-claude`), 이 커밋·병합·계획서(`commit-merge-v3-monitor`) — 앱 동작과 무관, 기록용 |
| `docs/host-settings/07_claude-code-cli.md` (**새**)·`setup.ps1`·`check.ps1` | Claude Code CLI 설치 기록(선택 — 빌드와 무관. Cisco AnyConnect VPN 이 켜져 있으면 연결 시간 초과) |

---

## E. 검증 (원본 PC 에서 한 것)

- 작업 폴더 = git 1.2.0 + 2026-12-02-1~7 적용 상태(로컬 git `2431d2b`). 브랜치 `feat/wails-v3-monitor` 에서 작업해 성격별 4개 커밋(`feat(monitor)` 패키지 → `feat(app)` v3 이전·모니터 창 → `build` 스크립트·고지 → `docs`) + 이 계획서 커밋으로 넣고 main 에 병합, 브랜치는 지웠다.
- `go build`·`go vet` 오류 없음, `go test ./...` 통과. `-race` 는 이 PC 에 gcc 가 없어 못 돌렸다.
- `npx tsc --noEmit` 오류 없음, vitest **75개 파일 561개** 통과.
- `tools/build.ps1` 성공(`build/bin/dariterm.exe`, 매니페스트 포함), `-Dev` 성공, 설치 파일 빌드 성공.
- **실제 앱**(개발 빌드 + 임시 데이터 + CDP): 첫 실행·보관함·로컬 터미널 입출력·전송량·닫기 확인·종료 저장·위치 복원·단일 실행, 모니터 창 열고 닫기.
- **스토어 패키지 신원**(설치된 스토어판 1.2.0 의 신원을 `Invoke-CommandInDesktopPackage` 로 빌려 v3 개발 빌드 실행 — 스토어판은 바꾸지 않음): 스토어 판정 true · 업데이트 확인 `latest` · Windows 알림이 DariTerm 이름·아이콘으로 표시 · 두 번째 실행은 떠 있던 창을 앞으로 · 첫 실행·보관함·로컬 터미널·모니터 창 · 닫기 확인 "종료/취소" · 종료 저장. (패키지 안에서는 호출한 프로세스의 환경 변수가 전달되지 않아 데이터 폴더는 사용자 환경 변수 `DARITERM_DATA` 로 잠시 따로 두고 지웠다. `cmd` 를 거쳐 띄우면 패키지 신원을 잃는다.)
- **실서버**(Rocky Linux 9, 커널 5.14, `realserver_test.go`): 유닉스 명령 하나로 running(Windows 로 바꾸지 않음), 주기 1초에 평균 간격 1.00초, 메모리 17.0% = `free -k` 17.0%, 가장 찬 디스크 `/var/log 48%` = `df -Pk`(마운트 10개), CPU 4.7% ≈ `vmstat` 0%, 멈춘 뒤 서버에 반복문 0개.
- **Windows 명령**(이 PC 에서 `cmd /c`): 메모리 79.5% ≈ 사용 가능 메모리 카운터 79.5~79.7%, C: 남은 KB 같음(사용률 29% — df 처럼 올림), CPU 는 주기 평균이라 순간 포맷 카운터와 표본마다 다르지만 평균이 비슷, 출력을 닫으면 곧 끝나 남는 PowerShell 0개.
- **macOS·FreeBSD**: 가짜 `uname`·`iostat`·`sysctl`·`vm_stat`·`df` 로 sh 갈래를 실제 sh 에서 돌려 확인. **실제 macOS·FreeBSD·Windows SSH 서버에서는 확인하지 않았다.**
- 자석 붙이기: `WM_EXITSIZEMOVE` 흉내와 좌표로 오른쪽·아래·따라가기·떼기·사용자 상황(본창 150~1890, 화면 2560) 확인, 실제 마우스 끌기는 사용자가 확인("잘 붙는 것 같다").
- Excel: 만든 파일을 Excel 16 에서 열어(COM) 차트를 그림으로 내보내 `hh:mm:ss` 가로축과 두 선 확인.
- 부하: 서버 약 0.3% CPU, 모니터 창 렌더러 약 84MB.
- **패치 자체 시험**: `2431d2b` 를 `git worktree` 로 꺼낸 사본에 이 계획서만 넣고 §C.1 실행 → 원본 PC 의 병합 결과와 94개 파일 모두 같음(`go vet ./... · go build -tags production · go test -short ./... 전부 통과, tsc 오류 없음, vitest 75개 파일 561개 통과. 이 사본도 core.autocrlf=true 라 계약 고정 파일 2개가 CRLF 로 써져 TestContractChannels 가 한 번 실패 → §C.3 의 LF 변환 뒤 통과`).

## F. 적용 뒤 수동 확인

| # | 조작 | 기대 |
|---|---|---|
| 1 | 새 빌드를 실행(스토어판·이전 빌드는 닫고 — KI-014) | 평소처럼 뜬다. 도움말 정렬·도움말 창 크기·스니펫 칸 비율만 기본값 |
| 2 | 다시 한 번 실행 | 새 창이 뜨지 않고 떠 있던 창이 앞으로 |
| 3 | 세션이 열린 채 본창 ✕ | "연결된 세션 N개 …" 확인 창, 버튼 **종료/취소** |
| 4 | Linux 서버 SSH 창 머리글의 와드(심전도) 아이콘 | 모니터 창이 뜨고 첫 칸에 그 서버. 몇 초 뒤 `CPU n%`(파랑)·`메모리 n%`(초록)·디스크 `/x n%`, 그래프에 두 선. 터미널에는 아무것도 입력되지 않는다 |
| 5 | 같은 서버 아이콘을 다시(또는 같은 서버의 다른 창에서) | "이미 모니터링 중입니다" 알림, 새 칸 없음 |
| 6 | 서버 6대를 넣은 뒤 7번째 | "모니터링은 최대 6개까지" 알림 |
| 7 | 그래프에 마우스 | 세로 점선·두 점·툴팁 `hh:mm:ss · CPU n% · 메모리 n%` |
| 8 | 디스크 표시에 마우스 | 모든 마운트의 사용률·남은 용량. 80% 이상이면 주황, 90% 이상 빨강 |
| 9 | 칸의 Excel 아이콘 | 저장 대화상자 → `.xlsx` 를 Excel 로 열면 시각·CPU·메모리 열과 꺾은선 차트(가로축 `hh:mm:ss`) |
| 10 | 운영(prod) 서버·색을 정한 서버 | 칸 테두리가 세션 창 테두리와 같은 색 |
| 11 | 모니터 창을 본창 오른쪽(또는 왼쪽) 가장자리로 끌기 | 끄는 도중 딱 붙고, 놓으면 서버 한 칸 폭의 세로 한 줄·본창 높이 |
| 12 | 위·아래 가장자리로 | 가로 한 줄, 6칸이 모두 보인다 |
| 13 | 본창을 옮기거나 크기를 바꿈 | 모니터 창이 따라간다 |
| 14 | 모니터 창을 멀리 끌어 놓음 | 떨어져 붙기 전 크기의 6칸 |
| 15 | 설정 > 연결 > 서버 모니터링 주기 = 1 | 1초마다 점이 늘어남 |
| 16 | 모니터링 중인 세션 창 닫기 | "모니터링하고 있습니다 … 닫을까요?" → 닫으면 칸도 빔 |
| 17 | 왼쪽 위 Activity 아이콘(모니터링 있음) | "모니터링 N개를 모두 멈추고 창을 닫을까요?" → 멈추고 닫기 |
| 18 | 본창 ✕(모니터 창 열림) | 둘 다 닫힘 |
| 19 | `MaxSessions 1` 서버 | 칸에 "서버가 채널을 더 열지 못하게 합니다 …" 다시 시도 |
| 20 | macOS·FreeBSD·Windows(OpenSSH) 서버가 있으면 | 값이 나온다(원본 PC 는 실서버 확인 못 함). Windows 는 칸을 닫은 뒤 서버 작업 관리자에 `powershell.exe -EncodedCommand …` 가 남지 않는지 |
| 21 | 출력 트리거의 Windows 알림(D145) | 알림 센터에 DariTerm 이름으로 |

---

## G. 부록 — 패치 전문

`<!-- FILE: 경로 -->` 다음의 `~~~~~~~~` 사이가 패치 전부다(저장소 최상위 기준, LF). §C.1 로 꺼낸다.

<!-- FILE: v3-monitor.patch -->
~~~~~~~~diff
diff --git a/cli-manager-cr/.claude/wip/archive/2026-12-03-ask-claude.md b/cli-manager-cr/.claude/wip/archive/2026-12-03-ask-claude.md
new file mode 100644
index 0000000000000000000000000000000000000000..4040feb7af0dd5dd62f0e197c206c77b530950af
--- /dev/null
+++ b/cli-manager-cr/.claude/wip/archive/2026-12-03-ask-claude.md
@@ -0,0 +1,49 @@
+# 터미널에서 고른 글을 Claude 에게 묻기 (설치된 claude CLI 사용, D181)
+
+**Status**: cancelled (롤백)
+**Started**: 2026-12-03 09:20
+**Last update**: 2026-12-03 10:00
+**Active agent**: main
+**Branch**: main
+
+---
+
+## Context
+
+- 사용자 요청: "이 프로그램에서 어떻게 claude와 연동할 수 있나?" → 제안 2번(앱 기능 "Claude 에게 묻기") "2번으로 진행해줘."
+- 방식: 이 PC 에 설치된 Claude Code CLI(`claude -p`, 구독 로그인)를 DariTerm 백엔드가 뒤에서 실행 — API 키·비용 없음. 도구 전부 끔(`--tools ""`), `--safe-mode`, 빈 작업 폴더, stream-json 으로 실시간 답.
+- 흐름: 터미널 글 고름 → 우클릭 "Claude 에게 묻기" → 창(보낼 글 미리보기·비밀값 가림·질문) → 답 실시간 → 답 속 명령 줄 [창에 입력](확인 창, 자동 실행 없음).
+- 설정에서 켜야 동작(기본 꺼짐). CLI 없음·로그인 안 됨·연결 시간 초과(VPN) 안내.
+- 계획서: docs/import-plans/2026-12-03-1-ask-claude.md (기준: 2431d2b)
+
+---
+
+## Plan
+
+- [x] 1. 코드 구조 파악(터미널 우클릭 메뉴, 설정, 이벤트 발행, 세션 입력, 확인 창)
+- [x] 2. 백엔드 `internal/aiask` (CLI 찾기, 실행, stream-json 파싱, 취소) + 앱 채널 + 시험
+- [x] 3. 프런트: 우클릭 메뉴, 묻기 창, 비밀값 가림, 명령 줄 [창에 입력], 설정 항목 + 시험
+- [x] 4. 문구 10개 언어
+- [x] 5. 명세·도움말·결정 D181·CHANGELOG·CLAUDE.md 인덱스
+- [x] 6. 검증: go test, tsc, vitest, wails build, 실제 CLI 로 한 번
+- [x] 7. 계획서 + 2431d2b worktree 적용 시험
+
+---
+
+## Files touched
+
+- 계획서 §D 의 44개(수정 36 + 새 파일 8) — `internal/aiask/`, `internal/app/channels_ask*.go`, `frontend/src/lib/askClaude.ts`, `frontend/src/screens/AskClaudeDialog*.tsx`, `spec/behavior/ask-claude.md` 등
+- 계획서 `docs/import-plans/2026-12-03-1-ask-claude.md` (패치 SHA256 7452f475…, 머리글 ✦ 버튼 추가 뒤 다시 만듦)
+- (계획서 밖) `docs/host-settings/07_claude-code-cli.md`·README·setup.ps1·check.ps1 — 이 PC 의 CLI 설치 기록
+
+---
+
+## Notes / decisions
+
+- 실제 CLI 2.1.334 로 TestRealClaude 통과(VPN 끔). Markdown 이 섞여 시스템 지시에 "평문" 추가.
+- 화면은 vite + 가짜 백엔드 + Edge 로 메뉴·창·답·확인 창 확인. 실제 앱에서 끝까지는 사용자 확인(계획서 §F).
+- 로그인 안 된 CLI 의 실제 오류 문구는 모름 — 분류는 추정, 아니면 "묻지 못했습니다" + 원문.
+
+## Resume hint
+
+- 완료 후 같은 날 **사용자 지시로 전부 롤백**: "오늘 수정사항은 롤백해줘. 생각보다 쓸 일이 없겠다. cli 로 claude 창에 붙여 넣기하고 물어보는 것이 더 낫겠다. 대화 유지도 되고." — 코드·명세·문구·결정 D181·계획서 2026-12-03-1 을 모두 되돌렸다(커밋 안 했던 것, 2431d2b 상태로). D181 번호는 쓰지 않은 것으로 본다. Claude CLI 설치와 docs/host-settings/07 은 남김(CLI 를 직접 쓰므로). 다시 만들 일이 있으면 이 기록의 Context·Notes 를 참고.
diff --git a/cli-manager-cr/.claude/wip/archive/2026-12-03-commit-merge-v3-monitor.md b/cli-manager-cr/.claude/wip/archive/2026-12-03-commit-merge-v3-monitor.md
new file mode 100644
index 0000000000000000000000000000000000000000..d261f33e759102d2f723f53c43a3fa06e5997c1b
--- /dev/null
+++ b/cli-manager-cr/.claude/wip/archive/2026-12-03-commit-merge-v3-monitor.md
@@ -0,0 +1,42 @@
+# Wails v3·서버 모니터링 — 성격별 커밋, 계획서, main 병합, 브랜치 지우기
+
+**Status**: done
+**Started**: 2026-12-03 15:10
+**Last update**: 2026-12-03 15:30
+**Active agent**: main
+**Branch**: feat/wails-v3-monitor → main (병합 뒤 지움)
+
+---
+
+## Context
+
+- 사용자 요청: "성격별로 나누어 커밋하고 커밋하면서 import-plans 에 최대한 상세하게 적어줘. 커밋이 완료되면 메인에 merge 하고... brand(브랜치)는 사용하지 않을 것이다. 완료 후 오늘 만들어진 import-plans 의 md 만 공유한다." + "공유하는 md 파일은 모든 것이 다 들어 있어야 한다. 그렇지 않으면 앱의 동작이 어긋난다."
+- 범위: 2026-12-03 작업 전부(D182 v3 이전, D183~D187 모니터링). 기준은 main 2431d2b(= git 사본 계획서 1~7 적용 상태).
+- 계획서는 md 하나만 공유되므로 2431d2b 이후 main 에 들어간 모든 파일(코드·문서·문구·시험·작업 기록)을 패치로 담는다 — 바이너리 변경 없음. 빌드 템플릿(build/windows/*)은 git 에 있고 바뀌지 않았으며, 무시되는 build/windows/installer/{resources,tmp} 는 installer.ps1 이 매번 만든다.
+- `docs/import-plans/2026-12-02-7-remote-os-info.zip` 은 이 작업과 무관한 미추적 파일 — 커밋하지 않았다.
+
+---
+
+## Plan
+
+- [x] 1. 병합 뒤 상태에 맞게 문서 고치기(브랜치 언급, `wails build` → `tools/build.ps1`, CHANGELOG, host-settings, Makefile app 대상, D182 에 스토어 패키지 신원 확인)
+- [x] 2. 커밋 c4e1b7d feat(monitor): internal/monitor + sshconn StartStream
+- [x] 3. 커밋 89f98e1 feat(app): Wails v3 이전 + 모니터 창·자석·와드 아이콘
+- [x] 4. 커밋 7137ef9 build: tools/build.ps1·installer·msix·notices·.gitignore·고지·Makefile
+- [x] 5. 커밋 573c127 docs: spec·decisions·help·CHANGELOG·CLAUDE.md·host-settings·WIP
+- [x] 6. 계획서 2026-12-03-1 (2431d2b 사본에 계획서만으로 적용 → 내용 같음, go vet/build/test·tsc·vitest 561 통과) → 커밋 97287d9
+- [x] 7. main 에 --no-ff 병합 51128ff(처음 기본 영어 메시지로 들어가 한글로 고침), 브랜치 지움. 병합이 94개 파일을 CRLF 로 써 계약 시험이 깨져 → 지우고 `git -c core.autocrlf=false checkout`. 전체 검증 OK(go test 전 패키지, tsc, vitest 75/561, tools/build.ps1)
+- [x] 8. 사용자 "모든 것이 다 들어 있어야" → 작업 기록(.claude/wip)까지 계획서 패치에 넣어 다시 만들고 다시 적용 시험 → 커밋
+- [x] 9. 메모리(빌드 방법·CRLF·git 사본 순서) 갱신
+
+---
+
+## Files touched
+
+- 2431d2b..main 의 모든 파일 — 계획서 docs/import-plans/2026-12-03-1-wails-v3-server-monitor.md 부록 G 참고
+
+---
+
+## Resume hint
+
+- 완료. git 쪽 적용 순서 2026-12-02-1 → … → 7 → 2026-12-03-1.
diff --git a/cli-manager-cr/.claude/wip/archive/2026-12-03-wails-v3-monitor.md b/cli-manager-cr/.claude/wip/archive/2026-12-03-wails-v3-monitor.md
new file mode 100644
index 0000000000000000000000000000000000000000..eb4090d72a652e8a3a10b023716981454dcf0dbb
--- /dev/null
+++ b/cli-manager-cr/.claude/wip/archive/2026-12-03-wails-v3-monitor.md
@@ -0,0 +1,68 @@
+# Wails v3 로 옮기고, 서버 모니터링 창(별도 창) 만들기
+
+**Status**: done
+**Started**: 2026-12-03 11:00
+**Last update**: 2026-12-03 13:13
+**Active agent**: main
+**Branch**: feat/wails-v3-monitor
+
+---
+
+## Context
+
+- 사용자 요청: 서버 CPU·메모리 모니터링(제목 표시줄 와드 아이콘 → 모달리스 창, 최대 6대, 5초(1~60) 주기 꺾은선, 툴팁, 1시간 보관, Excel 내보내기, 세션 닫을 때 확인). 아래 패널안 대신 "branch 를 만들어서 v3 업데이트 후 구현하자."
+- 추가 요구: 본창에서 모니터 창이 없으면 띄우고 있으면 닫기, 본창을 닫거나 crash 되면 모니터 창도 끝남(본창 화면만 죽는 경우는 2초 신호·10초 감시).
+- 범위 1단계: Wails v2.17.1 → v3.1.0 이전(main 패키지 4개 파일 + frontend/src/ipc/backend.ts + 빌드·배포 스크립트). 단일 실행(D174)은 v2 내부 이름에 맞춘 구현이라 다시 짬.
+- 범위 2단계: 모니터링(별도 창).
+- 기준: main `2431d2b`. 커밋은 사용자 요청 때만.
+
+---
+
+## Plan
+
+- [x] 1. v3.1.0 API 확인(application.New, 창 옵션, 이벤트, 단일 실행, 대화상자, 알림, 화면, 에셋, JS 런타임 호출)
+- [x] 2. main 패키지 v3 로 옮기기 + 화면 어댑터(@wailsio/runtime)
+- [x] 3. 빌드(syso·아이콘·버전 정보), wails.json 버전 읽기, Makefile·NSIS·MSIX 스크립트
+- [x] 4. 회귀 확인: go test, vitest, 실행(창 상태·종료 확인·단일 실행·알림·백업 대화상자)
+- [x] 5. 모니터링 설계 확정 → 명세
+- [x] 6. 모니터링 백엔드(SSH 채널 반복 읽기, /proc 해석, 주기, xlsx) + 시험
+- [x] 7. 모니터 창(별도 창, 6칸, SVG 그래프, 툴팁, 토글, 본창 종료·신호 감시) + 시험
+- [x] 8. 문구 10개 언어·명세·도움말·결정·CHANGELOG
+- [x] 10. (사용자 추가 요청) 그래프 하나·글자색·자석 붙이기(D184): main_dock*.go(+test), main_monitor.go·main.go, monitor.list dock·monitor.dock 이벤트, MonitorWindow 배치 3가지, 명세 ui/monitor.md §3·ipc·도움말·D184·CHANGELOG
+- [x] 11. (사용자 추가 요청) 디스크 용량 — 가장 찬 마운트 하나를 칸 머리에, 80% 주황·90% 빨강, 툴팁 전체(D186): probe.go df -P(약 1분마다), monitor.ts latestDisk·diskLevel, MonitorWindow 디스크 span, 문구 10개 언어, 명세 behavior/ui monitor.md, 도움말, 시험
+- [x] 12. (사용자 추가 요청) OS 별 명령(D187): sh 반복문 안 uname 갈래(macOS iostat·sysctl·vm_stat, FreeBSD sysctl), sh 가 표본 없이 끝나면 Windows PowerShell(-EncodedCommand, WMI), df -Pk, 해석 확장, os_test.go(가짜 도구로 sh 갈래·이 PC PowerShell 실제 실행), 문구 10개 언어, 명세 behavior §2.1, 도움말
+- [x] 13. 스토어 패키지 신원으로 v3 개발 빌드 시험(Invoke-CommandInDesktopPackage, 사용자 환경 변수로 임시 데이터 — 끝나고 지움): store=true·업데이트 확인 latest·알림 표시·단일 실행·첫 실행·로컬 터미널·모니터 창·닫기 확인 "종료/취소"·종료 저장 모두 OK. localStorage 3가지(도움말 정렬·크기, 스니펫 비율)는 origin 이 바뀌어 한 번 초기화됨
+- [x] 14. 실서버(Rocky 9) 모니터링 확인: realserver_test.go — 메모리·디스크·CPU·간격·뒷정리 OK. 임시 키는 로컬에서 지웠고 서버 authorized_keys 줄은 사용자가 지움
+- [x] 9. 검증·빌드 ✓ · 실서버(Rocky 9) ✓ · 스토어 패키지 신원 ✓ · 계획서·병합은 2026-12-03-commit-merge-v3-monitor.md
+
+---
+
+## Files touched
+
+- v3 이전: `go.mod`·`go.sum`(wails v2 → v3.1.0), `main.go`(application.New·창·이벤트·닫기 훅·알림 지연 시작), `main_window.go`(창 API·대화상자), `instance.go`·`instance_windows.go`(+test)·`instance_other.go`(v3 이름 `-sim`, `WorkingDir`), 새 `devtools_debug.go`·`devtools_prod.go`(개발 빌드만 WebView2 디버그 포트)
+- 화면: `frontend/src/ipc/backend.ts`(@wailsio/runtime, `main.App.*`, 이벤트 배열 펼치기), 새 `backend.v3.test.ts`, `package.json`(@wailsio/runtime 3.1.0)
+- 빌드: 새 `tools/build.ps1`(화면 → 리소스 → go build, `-Dev`), `tools/installer.ps1`(makensis 직접), `tools/msix.ps1`, `.gitignore`(tmp-res, *.syso), `tools/notices/main.go`(npm 라이선스를 Go 모듈에서), `THIRD_PARTY_NOTICES.md`·`frontend/src/generated/third-party-notices.md`
+- 모니터링: 새 `internal/monitor/`(probe·manager·xlsx·test), `internal/app/channels_monitor.go`(+test), `internal/sshconn/exec.go`(StartStream)·`keygen_test.go`(실제 SSH exec 통합 시험), `internal/app/ssh_app.go`, `app.go`·`channels_session.go`·`store.go`, 새 `main_monitor.go`, `main.go`
+- 화면: 새 `state/monitor.ts`, `screens/MonitorWindow.tsx`(+test), `main.tsx`(?view=monitor), `App.tsx`(구독·heartbeat), `state/app.ts`(boot 재시도), `state/workspace.ts`(닫기 확인), `Shell.tsx`(위쪽 아이콘), `Panes.tsx`(와드 아이콘), `SettingsConnection.tsx`, `types.ts`·`defaults.ts`·`backend.ts`·`fakeBackend.ts`, `app.css`, 계약 고정 파일, 도움말 시험 2개, SettingsAbout 시험(v3)
+- 문서: spec/behavior/monitor.md·ui/monitor.md(새), README·ipc·store·settings·panes·lifecycle·help, locales 10개(33키)·help ko/en, decisions D182·D183, CHANGELOG, CLAUDE.md, host-settings/05
+
+---
+
+## Notes / decisions
+
+- v3 단일 실행의 Windows 알림은 메시지 전용 창을 FindWindow 로 찾아 실패 + 앞으로 가져올 권한 없음 → 우리 handOffToRunning 을 유지(이름만 v3: `wails-app-{id}-sim`).
+- 이벤트: 백엔드는 값들을 언제나 배열 하나로 Emit → 프런트 eventArgs 로 펼침.
+- 실제 앱 확인(개발 빌드 + CDP 9333 + 임시 DARITERM_DATA): 첫 실행·보관함 만들기·로컬 PowerShell 입력/출력·전송량·닫기 확인·종료 때 window.json/store.json 저장·위치 복원·단일 실행 OK.
+- 닫기 확인 버튼이 매니페스트 없는 exe 에서는 예/아니요(MessageBox 대체). 운영 exe(매니페스트 포함)에서 "종료/취소" 인지는 수동 확인.
+- exe 버전 정보 문자열이 FileVersionInfo 에 비어 보임 — v2 도 같은 winres 호출이라 이전 문제 아님.
+- **실수**: installer.ps1 시험으로 build/dist/DariTerm-1.2.0-amd64-installer.exe(배포본 로컬 사본)를 v3 빌드로 덮어씀. 원본은 공개 릴리스 저장소·SHA256 은 docs/releases/1.2.0.md.
+
+- 시험용 무인증 SSH 서버를 백그라운드로 띄우는 것은 권한 판단에서 거절됨 → 실서버 확인은 시험 서버로.
+- 신호 감시 시험이 다른 서비스의 감시 고루틴 때문에 가끔 실패 → 시작할 때 시한 고정.
+
+## Resume hint
+
+- 자석 고침(사용자 "마그네틱 기능이 안되는데?"): 본창 위에 겹쳐 같은 가장자리에 맞춰 놓는 "안쪽" 붙이기 + 작업 영역에 자리가 모자라면 모니터 줄이기 → 본창 줄이기(fitDock). 사용자 상황(본창 150~1890, 화면 2560, 모니터 1016) 그대로 재현해 확인.
+- 일반 자석 창(사용자 "일반적인 자석 창처럼"): WndProcInterceptor 로 WM_MOVING 에서 magnetSnap(끄는 도중 딱 붙음), 놓으면 그쪽 크기·배치. 붙었을 때도 6칸. 실제 마우스 흉내는 다른 창에 입력이 갈 수 있어 중단 — 사용자 확인 필요.
+- 자석 확인: 실제 앱에서 창을 옮긴 뒤 WM_EXITSIZEMOVE 를 보내 놓기를 흉내 — 오른쪽(1393 에 틈 없이, 높이 같음)·아래(폭 같음)·따라가기·떼기 좌표로 확인. 실제 마우스 끌기는 사용자.
+- 남은 것: 실서버 확인(kai-test-vm-02, 임시 키), 머지 여부 결정 뒤 계획서. 그 밖은 완료. v3 소스는 `C:\Users\nable\go\pkg\mod\github.com\wailsapp\wails\v3@v3.1.0`.
diff --git a/cli-manager-cr/.gitignore b/cli-manager-cr/.gitignore
index 006049d3a588b5d51900fd2fcd9cf6961a631181..9d2cee577755cc4ea6bc9adcf1e47acb1c1b8c15 100644
--- a/cli-manager-cr/.gitignore
+++ b/cli-manager-cr/.gitignore
@@ -5,6 +5,8 @@ build/bin/
 frontend/wailsjs/
 # 설치 파일 빌드 중간물 (tools/installer.ps1, D76)
 build/windows/installer/tmp/
+build/windows/tmp-res/
+*.syso
 build/windows/installer/resources/license.txt
 
 # 라이선스 서명 비밀키는 저장소에 두지 않는다 (D78, docs/host-settings/02)
diff --git a/cli-manager-cr/CHANGELOG.md b/cli-manager-cr/CHANGELOG.md
index 7bd8be73e45564cfde69687effa260084ef78c5d..e3490902aa7f40e772c82d0b0ee768d1ca8eefb6 100644
--- a/cli-manager-cr/CHANGELOG.md
+++ b/cli-manager-cr/CHANGELOG.md
@@ -5,9 +5,20 @@
 
 ---
 
-## 미배포 (2026-12-02 작업분, 버전 미정)
+## 미배포 (2026-12-02~03 작업분, 버전 미정)
 
 ### 새 기능
+- **서버 모니터링**: SSH 창 머리글의 모니터 아이콘(심전도 모양)을 누르면 그 서버의 CPU·메모리 사용률을 별도 모니터링 창에서 꺾은선으로 본다(최대 6대, 서버 하나에 하나 — 이미 모니터링 중이면 알림, 주기 1~60초·기본 5초는 설정 > 연결, 최근 1시간 보관, 마우스를 올리면 시각·%). 터미널에는 아무것도 입력하지 않고 별개 채널로 읽는다. 왼쪽 위 아이콘으로 모니터링 창을 열고 닫으며, 본창을 닫으면 함께 닫힌다. 모니터링 중인 세션을 닫으면 먼저 묻는다. (D183)
+- 모니터링 칸마다 CPU(파랑)·메모리(초록)를 **한 그래프**에 그리고 머리의 값 글자색을 선 색과 맞췄다. 그래프에 외곽선과 25% 간격 눈금선(75·50·25%)을 긋고, 칸 테두리 색은 그 서버의 세션 창 테두리 색과 같다(운영 서버는 빨강). (D184)
+- **자석 붙이기**: 모니터링 창을 본창 가장자리 가까이 끌면 붙는다 — 좌우는 서버 한 칸 폭의 세로 한 줄, 위아래는 가로 한 줄로 바뀌고, 본창을 옮기거나 크기를 바꾸면 따라간다. 떼면 원래 크기의 6칸으로 돌아간다. (D184)
+- **Excel 로 내보내기**: 칸 머리의 아이콘으로 최근 1시간 값을 `.xlsx` 로 저장한다 — 시각(`hh:mm:ss`)·CPU·메모리 열과, 그 데이터를 쓰는 꺾은선 차트가 함께 들어간다. (D183·D185)
+- **디스크 용량**: 칸 머리에 가장 많이 찬 디스크 하나만 `/var 93%` 처럼 보인다(약 1분마다 읽음, 80% 이상 주황·90% 이상 빨강). 마우스를 올리면 모든 디스크의 사용률과 남은 용량. (D186)
+- 모니터링은 **서버 OS 에 맞는 명령으로** 읽는다 — Linux·macOS·FreeBSD·Windows(OpenSSH 서버). 그 밖의 OS 는 "모니터링할 수 없습니다" 로 멈춘다. (D187)
+
+### 바뀐 것
+- 앱 틀을 **Wails v3** 로 옮겼다 — 창을 여러 개 띄울 수 있게. 화면·동작은 그대로다. 업그레이드 뒤 도움말 정렬·도움말 창 크기·스니펫 칸 비율만 한 번 기본값으로 돌아간다. 빌드는 `tools/build.ps1`(`make app`). (D182)
+
+### 새 기능 (창 제목 줄 OS·이어 보내기 등)
 - **창 제목 줄에 서버 OS 를 보인다**: `사용자@주소:포트` 옆에 `Rocky 9.8` 처럼 짧게(처음에는 `unknown`). 누르고 확인하면 지금 창의 셸에 명령을 입력해 읽고(별도 연결을 열지 않아 세션을 하나만 허용하는 서버도 된다), 서버 항목에 저장해 다음 접속부터 바로 보인다. 다시 누르면 새로 읽는다. SSH·텔넷·시리얼. SSH 는 창이 열릴 때 백그라운드에서 한 번 자동으로 읽는다 — 창에는 아무것도 입력되지 않는다(못 읽으면 그대로). 저장돼 있던 OS 와 달라졌으면 창에 "서버 OS 가 바뀌었습니다: 이전 → 새 이름" 을 알린다. (D178·D180)
 - **끊긴 파일 전송을 이어서 보낸다**: 올리기·받기·끌어 놓기 복사가 연결 끊김으로 중단되면 임시 파일을 남기고, 같은 파일을 같은 곳에 다시 보내면 "이어서 전송 / 지우고 새로 전송"을 묻는다. 이어 보낼 때는 남은 파일의 끝부분이 원본과 같은지 먼저 확인하고, 끝나면 checksum 으로 원본과 같은지 확인한다(다르면 실패 처리하고 받은 파일을 지움). 서버에서 checksum 을 계산할 수 없으면 확인할지 묻는다. 남은 파일이 1MB 이하이면 묻지 않고 처음부터 보낸다. 서버 → 서버 복사는 잇지 않는다. (D176)
 - **전송 목록에 [취소] 버튼**: 파일 패널의 올리기·받기를 도중에 멈출 수 있다. 취소하면 쓰던 임시 파일을 지우고, 함께 시작한 남은 파일도 보내지 않는다. (D176)
diff --git a/cli-manager-cr/CLAUDE.md b/cli-manager-cr/CLAUDE.md
index cc13995e057dda4a0cf58234b9075a5e0f63a25a..0c2e6ba409bfad6aa2aea01f3609515599046c5d 100644
--- a/cli-manager-cr/CLAUDE.md
+++ b/cli-manager-cr/CLAUDE.md
@@ -3,7 +3,7 @@
 > 공통 규칙(WIP, Known Issues, Fix Protocol, 커밋, 코딩 표준)은 [../CLAUDE.md](../CLAUDE.md).
 > 이 프로젝트는 기존 `cli-manager`(BrightTerm v1.1.0 이식물)와 **코드를 공유하지 않는** 독자 구현이다.
 
-> **📌 작업 위치 (사용자 지시, 2026-11-12, 결정 D54)**: 앞으로 **소스 수정과 빌드는 무조건 이 폴더(`cli-manager-cr`)에서** 한다. `cli-manager` 는 고치지 않는다. 실행 파일은 `build/bin/dariterm.exe` (`wails build`). 원본을 읽은 세션이 이 지시로 구현하는 경우는 [docs/clean-room-log.md](./docs/clean-room-log.md) 에 남긴다.
+> **📌 작업 위치 (사용자 지시, 2026-11-12, 결정 D54)**: 앞으로 **소스 수정과 빌드는 무조건 이 폴더(`cli-manager-cr`)에서** 한다. `cli-manager` 는 고치지 않는다. 실행 파일은 `build/bin/dariterm.exe` (`tools/build.ps1` — Wails v3, D182. 2026-12-03 부터 `wails build` 는 쓰지 않는다). 원본을 읽은 세션이 이 지시로 구현하는 경우는 [docs/clean-room-log.md](./docs/clean-room-log.md) 에 남긴다.
 
 ## ⛔ Clean-room 규칙 (이 폴더에서 일하는 모든 세션·에이전트에 적용, 최우선)
 
@@ -49,7 +49,7 @@
 | [CHANGELOG.md](./CHANGELOG.md) | 버전 이력 (배포할 때마다 한 절) |
 | [.claude/skills/dariterm-release/SKILL.md](./.claude/skills/dariterm-release/SKILL.md) | **배포 절차 skill** (`dariterm-release`): 검증 → 성격별 커밋 → 버전 올림·MSIX·설치 파일 → 배포 문서·스토어 문구·설명서·도움말 → push → 릴리스 저장소 게시(Chrome)·확인 → Partner Center 제출 안내 (1.2.0 배포에서 검증, D161·D166) |
 | [docs/releases/](./docs/releases/1.2.0.md) | 버전별 배포 안내(배포 파일·SHA256·설치·업그레이드·배포 전 확인). 최신 [1.2.0](./docs/releases/1.2.0.md) (D161, 2026-11-28, MSIX + 설치 파일, 같은 날 SSH 키 D162·시리얼 HEX D163·XMODEM D164 를 넣어 다시 만듦 D166, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.1.0](./docs/releases/1.1.0.md) (D123-1, 2026-11-25 에 11-25 변경을 합쳐 다시 만듦 D133, MSIX 만, 2026-11-25 스토어 제출·인증 끝남), 이전 [1.0.0](./docs/releases/1.0.0.md) (D106-1) |
-| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014). [2026-12-02-4](./docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md): **클립보드를 다른 프로그램이 잠깐 잡고 있으면 최대 0.5초 기다렸다 연다** — 복사 직후 붙여넣기가 가끔 비던 것·클립보드 시험이 흔들리던 것(D175, KI-013). [2026-12-02-5](./docs/import-plans/2026-12-02-5-sftp-resume.md): **끊긴 파일 전송을 이어 보내기**(같은 파일을 다시 보내면 묻는다 → 끝 10K 확인 → 끝나면 checksum, 서버에서 못 구하면 묻는다) + 전송 목록 [취소] 버튼(D176). [2026-12-02-6](./docs/import-plans/2026-12-02-6-ssh-key-fallback-reason.md): **SSH 키 로그인이 안 돼 비밀번호로 넘어갈 때 까닭을 비밀번호 창에**(거부 → 제목 표시줄 우클릭으로 등록 안내) + 키를 못 읽으면 비밀번호로 넘어감(D177). [2026-12-02-7](./docs/import-plans/2026-12-02-7-remote-os-info.md): **창 제목 줄에 서버 OS**(`Rocky 9.8` 처럼 짧게, 처음엔 `unknown`) — 누르고 확인하면 **지금 창의 셸에** 명령을 입력해 읽고(별도 채널 없음 → MaxSessions=1 서버도 됨) 서버 항목 `os` 에 저장(D178). SSH 는 창이 열릴 때 **백그라운드(별개 exec 채널)** 에서 한 번 읽어 바뀌면 갱신하고(달라졌으면 메인 창에 안내 한 줄) 메인 창에는 입력하지 않는다, 못 읽으면 그대로(D179 → D180) |
+| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014). [2026-12-02-4](./docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md): **클립보드를 다른 프로그램이 잠깐 잡고 있으면 최대 0.5초 기다렸다 연다** — 복사 직후 붙여넣기가 가끔 비던 것·클립보드 시험이 흔들리던 것(D175, KI-013). [2026-12-02-5](./docs/import-plans/2026-12-02-5-sftp-resume.md): **끊긴 파일 전송을 이어 보내기**(같은 파일을 다시 보내면 묻는다 → 끝 10K 확인 → 끝나면 checksum, 서버에서 못 구하면 묻는다) + 전송 목록 [취소] 버튼(D176). [2026-12-02-6](./docs/import-plans/2026-12-02-6-ssh-key-fallback-reason.md): **SSH 키 로그인이 안 돼 비밀번호로 넘어갈 때 까닭을 비밀번호 창에**(거부 → 제목 표시줄 우클릭으로 등록 안내) + 키를 못 읽으면 비밀번호로 넘어감(D177). [2026-12-02-7](./docs/import-plans/2026-12-02-7-remote-os-info.md): **창 제목 줄에 서버 OS**(`Rocky 9.8` 처럼 짧게, 처음엔 `unknown`) — 누르고 확인하면 **지금 창의 셸에** 명령을 입력해 읽고(별도 채널 없음 → MaxSessions=1 서버도 됨) 서버 항목 `os` 에 저장(D178). SSH 는 창이 열릴 때 **백그라운드(별개 exec 채널)** 에서 한 번 읽어 바뀌면 갱신하고(달라졌으면 메인 창에 안내 한 줄) 메인 창에는 입력하지 않는다, 못 읽으면 그대로(D179 → D180). [2026-12-03-1](./docs/import-plans/2026-12-03-1-wails-v3-server-monitor.md): **Wails v3.1.0 으로 이전(D182, 빌드는 `tools/build.ps1`)** + **서버 모니터링**(D183~D187 — 별도 모니터 창 6칸, CPU·메모리 한 그래프·디스크 가장 찬 곳, 자석 붙이기, Excel 차트, Linux·macOS·FreeBSD·Windows 명령) |
 | [docs/host-settings/](./docs/host-settings/README.md) | 빌드 PC 에 설치한 도구(NSIS 등), 라이선스 서명 비밀키 위치, 점검·설치 스크립트 |
 | [.claude/known-issues.md](./.claude/known-issues.md) | 알려진 지뢰 |
 
@@ -67,7 +67,7 @@ go build ./...
 go test -race ./...
 (cd frontend && npx tsc --noEmit)
 (cd frontend && npm test)   # vitest 5. npx vitest 직접 실행은 소문자 드라이브(e:\)에서 실패 — run-vitest.mjs 가 맞춘다 (D124-1)
-wails build    # 프런트(npm run build)까지 함께 빌드 → build/bin/dariterm.exe (wails.json frontend:build)
+powershell -File tools/build.ps1 [-Dev]   # (= make app) Wails v3(D182): 화면(npm run build) → exe 리소스(syso) → go build → build/bin/dariterm.exe. -Dev 는 build/bin/dariterm-dev.exe(DARITERM_DEVTOOLS_PORT 로 WebView2 디버그 포트)
 make installer VERSION=x.y.z  # Windows 설치 파일 → build/dist/DariTerm-<버전>-amd64-installer.exe (NSIS 필요, D76, docs/host-settings/01). VERSION 생략 시 지금 버전
 make msix VERSION=x.y.z  # 버전 올리고 Microsoft Store 패키지 → build/dist/DariTerm-<버전>.0.msix → Partner Center 에 수동 업로드 (D81·D82, docs/store/README.md §3)
 # make store-publish VERSION=x.y.z  # (보류) msstore CLI 자동 제출 — Entra 결제 계정이 필요해 쓰지 않음 (D82)
diff --git a/cli-manager-cr/Makefile b/cli-manager-cr/Makefile
index 9b6d40a3418c8eaa519069c9b159e843a8813636..246d4313aca2f0938cd35628058dd5d08daca199 100644
--- a/cli-manager-cr/Makefile
+++ b/cli-manager-cr/Makefile
@@ -1,5 +1,9 @@
 # notices: 의존성을 바꾼 뒤 오픈소스 고지(THIRD_PARTY_NOTICES.md + 앱 복사본)를 다시 만든다 (D64).
-.PHONY: build test vet tidy notices
+.PHONY: build test vet tidy notices app
+
+# app: 실행 파일 build/bin/dariterm.exe (Wails v3 — 화면 빌드 → 아이콘·버전 리소스 → go build, D182). 개발 빌드는 tools/build.ps1 -Dev
+app:
+	powershell -NoProfile -ExecutionPolicy Bypass -File tools/build.ps1
 
 build:
 	go build ./...
diff --git a/cli-manager-cr/THIRD_PARTY_NOTICES.md b/cli-manager-cr/THIRD_PARTY_NOTICES.md
index 07ad187f1a6a461128522622f999b3ea4fa85474..3f4516bf639f8071d6f4507d63417f50234de39a 100644
--- a/cli-manager-cr/THIRD_PARTY_NOTICES.md
+++ b/cli-manager-cr/THIRD_PARTY_NOTICES.md
@@ -42,19 +42,18 @@ DariTerm 실행 파일에는 아래 오픈소스 구성 요소가 들어 있습
 | 종류 | 이름 | 버전 | 라이선스 |
 |---|---|---|---|
 | Go | Go 표준 라이브러리·런타임 | go1.27.4 | BSD |
+| Go | git.sr.ht/~jackmordaunt/go-toast/v2 | v2.0.3 | MIT |
+| Go | github.com/go-ole/go-ole | v1.3.0 | MIT |
+| Go | github.com/godbus/dbus/v5 | v5.2.4 | BSD |
 | Go | github.com/kr/fs | v0.1.0 | BSD |
-| Go | github.com/leaanthony/go-ansi-parser | v1.6.1 | MIT |
-| Go | github.com/leaanthony/slicer | v1.6.0 | MIT |
-| Go | github.com/leaanthony/u | v1.1.1 | MIT |
-| Go | github.com/pkg/errors | v0.9.1 | BSD |
 | Go | github.com/pkg/sftp | v1.13.13 | BSD |
-| Go | github.com/rivo/uniseg | v0.4.7 | MIT |
-| Go | github.com/wailsapp/go-webview2 | v1.0.23 | MIT |
-| Go | github.com/wailsapp/wails/v2 | v2.17.1 | MIT |
+| Go | github.com/wailsapp/wails/v3 | v3.1.0 | MIT |
 | Go | go.bug.st/serial | v1.8.0 | BSD |
 | Go | golang.org/x/crypto | v0.59.0 | BSD |
 | Go | golang.org/x/sys | v0.50.0 | BSD |
+| Go | golang.org/x/term | v0.48.0 | BSD |
 | Go | golang.org/x/text | v0.44.0 | BSD |
+| npm | @wailsio/runtime | 3.1.0 | MIT |
 | npm | @xterm/addon-fit | 0.11.0 | MIT |
 | npm | @xterm/addon-search | 0.16.0 | MIT |
 | npm | @xterm/addon-web-links | 0.12.0 | MIT |
@@ -98,44 +97,22 @@ THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
 OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
 ~~~~
 
-### github.com/kr/fs v0.1.0
+### git.sr.ht/~jackmordaunt/go-toast/v2 v2.0.3
 
 ~~~~
-Copyright (c) 2012 The Go Authors. All rights reserved.
+This project is dual-licensed under the UNLICENSE or
+the MIT license with the SPDX identifier:
 
-Redistribution and use in source and binary forms, with or without
-modification, are permitted provided that the following conditions are
-met:
+SPDX-License-Identifier: Unlicense OR MIT
 
-   * Redistributions of source code must retain the above copyright
-notice, this list of conditions and the following disclaimer.
-   * Redistributions in binary form must reproduce the above
-copyright notice, this list of conditions and the following disclaimer
-in the documentation and/or other materials provided with the
-distribution.
-   * Neither the name of Google Inc. nor the names of its
-contributors may be used to endorse or promote products derived from
-this software without specific prior written permission.
+You may use the project under the terms of either license.
 
-THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
-"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
-LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
-A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
-OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
-SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
-LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
-DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
-THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
-(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
-OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
-~~~~
+Both licenses are reproduced below.
 
-### github.com/leaanthony/go-ansi-parser v1.6.1
+----
+The MIT License (MIT)
 
-~~~~
-MIT License
-
-Copyright (c) 2021-Present Lea Anthony
+Copyright (c) 2023 Jack Mordaunt
 
 Permission is hereby granted, free of charge, to any person obtaining a copy
 of this software and associated documentation files (the "Software"), to deal
@@ -144,36 +121,66 @@ to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 copies of the Software, and to permit persons to whom the Software is
 furnished to do so, subject to the following conditions:
 
-The above copyright notice and this permission notice shall be included in all
-copies or substantial portions of the Software.
+The above copyright notice and this permission notice shall be included in
+all copies or substantial portions of the Software.
 
 THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
-OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
-SOFTWARE.
+OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
+THE SOFTWARE.
+---
+
+---
+The UNLICENSE
+
+This is free and unencumbered software released into the public domain.
+
+Anyone is free to copy, modify, publish, use, compile, sell, or
+distribute this software, either in source code form or as a compiled
+binary, for any purpose, commercial or non-commercial, and by any
+means.
+
+In jurisdictions that recognize copyright laws, the author or authors
+of this software dedicate any and all copyright interest in the
+software to the public domain. We make this dedication for the benefit
+of the public at large and to the detriment of our heirs and
+successors. We intend this dedication to be an overt act of
+relinquishment in perpetuity of all present and future rights to this
+software under copyright law.
+
+THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
+EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
+MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.
+IN NO EVENT SHALL THE AUTHORS BE LIABLE FOR ANY CLAIM, DAMAGES OR
+OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE,
+ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR
+OTHER DEALINGS IN THE SOFTWARE.
+
+For more information, please refer to <https://unlicense.org/>
+---
 ~~~~
 
-### github.com/leaanthony/slicer v1.6.0
+### github.com/go-ole/go-ole v1.3.0
 
 ~~~~
-MIT License
+The MIT License (MIT)
 
-Copyright (c) 2019 Lea Anthony
+Copyright © 2013-2017 Yasuhiro Matsumoto, <mattn.jp@gmail.com>
 
-Permission is hereby granted, free of charge, to any person obtaining a copy
-of this software and associated documentation files (the "Software"), to deal
-in the Software without restriction, including without limitation the rights
-to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
-copies of the Software, and to permit persons to whom the Software is
-furnished to do so, subject to the following conditions:
+Permission is hereby granted, free of charge, to any person obtaining a copy of
+this software and associated documentation files (the “Software”), to deal in
+the Software without restriction, including without limitation the rights to
+use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies
+of the Software, and to permit persons to whom the Software is furnished to do
+so, subject to the following conditions:
 
 The above copyright notice and this permission notice shall be included in all
 copies or substantial portions of the Software.
 
-THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
+THE SOFTWARE IS PROVIDED “AS IS”, WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
@@ -182,57 +189,65 @@ OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 SOFTWARE.
 ~~~~
 
-### github.com/leaanthony/u v1.1.1
+### github.com/godbus/dbus/v5 v5.2.4
 
 ~~~~
-MIT License
+Copyright (c) 2013, Georg Reinke (<guelfey at gmail dot com>), Google
+All rights reserved.
 
-Copyright (c) 2023-Present Lea Anthony
+Redistribution and use in source and binary forms, with or without
+modification, are permitted provided that the following conditions
+are met:
 
-Permission is hereby granted, free of charge, to any person obtaining a copy
-of this software and associated documentation files (the "Software"), to deal
-in the Software without restriction, including without limitation the rights
-to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
-copies of the Software, and to permit persons to whom the Software is
-furnished to do so, subject to the following conditions:
+1. Redistributions of source code must retain the above copyright notice,
+this list of conditions and the following disclaimer.
 
-The above copyright notice and this permission notice shall be included in all
-copies or substantial portions of the Software.
+2. Redistributions in binary form must reproduce the above copyright
+notice, this list of conditions and the following disclaimer in the
+documentation and/or other materials provided with the distribution.
 
-THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
-IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
-FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
-AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
-LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
-OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
-SOFTWARE.
+THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
+"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
+LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
+A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
+HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
+SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED
+TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR
+PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF
+LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING
+NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
+SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
 ~~~~
 
-### github.com/pkg/errors v0.9.1
+### github.com/kr/fs v0.1.0
 
 ~~~~
-Copyright (c) 2015, Dave Cheney <dave@cheney.net>
-All rights reserved.
+Copyright (c) 2012 The Go Authors. All rights reserved.
 
 Redistribution and use in source and binary forms, with or without
-modification, are permitted provided that the following conditions are met:
-
-* Redistributions of source code must retain the above copyright notice, this
-  list of conditions and the following disclaimer.
-
-* Redistributions in binary form must reproduce the above copyright notice,
-  this list of conditions and the following disclaimer in the documentation
-  and/or other materials provided with the distribution.
-
-THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
-AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
-IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
-DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
-FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
-DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
-SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
-CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
-OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
+modification, are permitted provided that the following conditions are
+met:
+
+   * Redistributions of source code must retain the above copyright
+notice, this list of conditions and the following disclaimer.
+   * Redistributions in binary form must reproduce the above
+copyright notice, this list of conditions and the following disclaimer
+in the documentation and/or other materials provided with the
+distribution.
+   * Neither the name of Google Inc. nor the names of its
+contributors may be used to endorse or promote products derived from
+this software without specific prior written permission.
+
+THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
+"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
+LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
+A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
+OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
+SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
+LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
+DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
+THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
+(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
 OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
 ~~~~
 
@@ -250,60 +265,7 @@ Redistribution and use in source and binary forms, with or without modification,
 THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
 ~~~~
 
-### github.com/rivo/uniseg v0.4.7
-
-~~~~
-MIT License
-
-Copyright (c) 2019 Oliver Kuederle
-
-Permission is hereby granted, free of charge, to any person obtaining a copy
-of this software and associated documentation files (the "Software"), to deal
-in the Software without restriction, including without limitation the rights
-to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
-copies of the Software, and to permit persons to whom the Software is
-furnished to do so, subject to the following conditions:
-
-The above copyright notice and this permission notice shall be included in all
-copies or substantial portions of the Software.
-
-THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
-IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
-FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
-AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
-LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
-OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
-SOFTWARE.
-~~~~
-
-### github.com/wailsapp/go-webview2 v1.0.23
-
-~~~~
-MIT License
-
-Copyright (c) 2020 John Chadwick
-Some portions Copyright (c) 2017 Serge Zaitsev
-
-Permission is hereby granted, free of charge, to any person obtaining a copy
-of this software and associated documentation files (the "Software"), to deal
-in the Software without restriction, including without limitation the rights
-to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
-copies of the Software, and to permit persons to whom the Software is
-furnished to do so, subject to the following conditions:
-
-The above copyright notice and this permission notice shall be included in all
-copies or substantial portions of the Software.
-
-THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
-IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
-FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
-AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
-LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
-OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
-SOFTWARE.
-~~~~
-
-### github.com/wailsapp/wails/v2 v2.17.1
+### github.com/wailsapp/wails/v3 v3.1.0
 
 ~~~~
 MIT License
@@ -429,6 +391,38 @@ THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
 OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
 ~~~~
 
+### golang.org/x/term v0.48.0
+
+~~~~
+Copyright 2009 The Go Authors.
+
+Redistribution and use in source and binary forms, with or without
+modification, are permitted provided that the following conditions are
+met:
+
+   * Redistributions of source code must retain the above copyright
+notice, this list of conditions and the following disclaimer.
+   * Redistributions in binary form must reproduce the above
+copyright notice, this list of conditions and the following disclaimer
+in the documentation and/or other materials provided with the
+distribution.
+   * Neither the name of Google LLC nor the names of its
+contributors may be used to endorse or promote products derived from
+this software without specific prior written permission.
+
+THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
+"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
+LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
+A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
+OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
+SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
+LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
+DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
+THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
+(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
+OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
+~~~~
+
 ### golang.org/x/text v0.44.0
 
 ~~~~
@@ -461,6 +455,32 @@ THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
 OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
 ~~~~
 
+### @wailsio/runtime 3.1.0
+
+~~~~
+MIT License
+
+Copyright (c) 2018-Present Lea Anthony
+
+Permission is hereby granted, free of charge, to any person obtaining a copy
+of this software and associated documentation files (the "Software"), to deal
+in the Software without restriction, including without limitation the rights
+to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
+copies of the Software, and to permit persons to whom the Software is
+furnished to do so, subject to the following conditions:
+
+The above copyright notice and this permission notice shall be included in all
+copies or substantial portions of the Software.
+
+THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
+IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
+FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
+AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
+LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
+OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
+SOFTWARE.
+~~~~
+
 ### @xterm/addon-fit 0.11.0
 
 ~~~~
diff --git a/cli-manager-cr/devtools_debug.go b/cli-manager-cr/devtools_debug.go
new file mode 100644
index 0000000000000000000000000000000000000000..93a9bd808eea9879d95666e3efda54134a36738d
--- /dev/null
+++ b/cli-manager-cr/devtools_debug.go
@@ -0,0 +1,19 @@
+//go:build !production
+
+package main
+
+import (
+	"os"
+	"strconv"
+)
+
+// debugBrowserArgs 는 개발 빌드(production 태그 없음)에서만 WebView2 원격 디버그 포트를 연다 —
+// 화면 자동 확인(Edge/Playwright 를 CDP 로 붙이기)용. 환경 변수 DARITERM_DEVTOOLS_PORT 에 포트 번호가 있을 때만.
+// 운영 빌드(tools/build.ps1, -tags production)에는 이 파일이 들어가지 않는다(devtools_prod.go).
+func debugBrowserArgs() []string {
+	szPort := os.Getenv("DARITERM_DEVTOOLS_PORT")
+	if iPort, errAtoi := strconv.Atoi(szPort); errAtoi == nil && iPort > 0 && iPort < 65536 {
+		return []string{"--remote-debugging-port=" + szPort}
+	}
+	return nil
+}
diff --git a/cli-manager-cr/devtools_prod.go b/cli-manager-cr/devtools_prod.go
new file mode 100644
index 0000000000000000000000000000000000000000..5e97d282490352d90f5310bdc1f965d125f46e8c
--- /dev/null
+++ b/cli-manager-cr/devtools_prod.go
@@ -0,0 +1,6 @@
+//go:build production
+
+package main
+
+// debugBrowserArgs 는 운영 빌드에서는 아무것도 열지 않는다 (devtools_debug.go 참고).
+func debugBrowserArgs() []string { return nil }
diff --git a/cli-manager-cr/docs/decisions.md b/cli-manager-cr/docs/decisions.md
index 81126543bf31b8e615be6277812a2b6a7bd6fcc6..4d496cb0f6cc2b636708f448cc7cf14f63de4e38 100644
--- a/cli-manager-cr/docs/decisions.md
+++ b/cli-manager-cr/docs/decisions.md
@@ -209,3 +209,9 @@
 | D178 | 2026-12-02 | **창 머리글(제목 줄)에 서버 OS 를 보이고, 누르면 지금 창에서 읽는다**: 사용자 요청 "서버의 제목 표시줄에 ssh 로그인 정보 옆에 os 정보를 함께, log in 후에 읽어 와서, 처음에는 unknown" → "unknown 이거나 서버 버전을 버튼으로 만들고, 클릭하면 yes/no 창, yes 면 읽어 오게. 읽어 온 서버 종류는 저장하고 다시 읽으면 update" → "버튼을 누르면 명시적으로 현재 창에서 실행하도록 해줘. 그래서 MaxSessions=1 도 문제 없도록" → "os 정보가 길지 않게", "Rocky 9.8 정도로", "대소문자는 일반적인 OS 정보 출력을 따라". 구현: `internal/session/osprobe.go` `Session.ReadOs` — 셸에 한 줄(앞 공백으로 셸 기록 제외, 표지는 따옴표로 쪼개 에코와 구별, csh·tcsh 를 위해 리다이렉션 없이 `grep -s`)을 입력하고 출력에서 `__DT_OS_B__`~`__DT_OS_E__` 사이를 5초 동안 기다려 읽는다. 짧은 이름은 os-release 의 NAME(낱말 Linux·GNU/Linux 를 빼고 RHEL·SLES 등은 표로) + VERSION_ID, 없으면 uname(FreeBSD 14.1, macOS, Linux 3.10), 20글자 상한. 긴 설명(PRETTY_NAME · uname -srm)은 툴팁. 채널 `session.readOs`, 서버 항목 `os {name, detail, readAt}`(patchHost + store.changed), 세션 정보 `remoteOs`(즉석 접속용). 프런트 `PaneOsButton`(최대 16글자 말줄임, 320px 이하 칸은 숨김), 확인 창에 보낼 명령 그대로. SSH·텔넷·시리얼(로컬 없음). Go 시험 5개(이름 규칙 11가지·에코에 표지 없음·프런트 명령과 같음·조각난 표지와 ANSI·시간 초과 뒤 다시), 화면 시험 7개, 문구 19개 × 10개 언어 | 접속할 때 SSH 별도 채널(exec)로 자동으로 읽는 안은 고르지 않았다 — 사용자가 "현재 창에서 실행", MaxSessions=1 서버에서 채널이 거부된다. 셸에 자동으로 입력하는 안도 사용자가 모르는 입력이 되어 빼고, 누를 때만 읽는다. 짧은 이름을 os-release ID(소문자 rocky 9.8)로 하는 안은 사용자 지시("대소문자는 일반적인 OS 정보 출력")로 NAME 기반으로 바꿨다. Windows cmd·PowerShell·셸 없는 장비는 표지가 나오지 않아 시간 초과로 끝난다(알림). 계획서 docs/import-plans/2026-12-02-7-remote-os-info.md |
 | D179 | 2026-12-02 | ~~**서버 OS 를 처음 접속할 때 자동으로 읽는다 (D178 보완)**~~ — **같은 날 D180 으로 바뀜(메인 창 자동 입력은 없앰)**: 사용자 지적 "os 버전을 처음 접속했을 때 자동으로 읽어오지 못하는데?"(D178 은 누를 때만 읽었다), 이어서 "자동 읽기를 실패하면 unknown 으로 보여주면 된다". 구현: 저장된 SSH 서버이고 서버 항목에 `os` 가 없으면 `OpenConfig.AutoReadOs`·`OnOsRead`(app 이 성공만 patchHost) — `Session.startAutoOs` 가 접속 후 처리 시점(`scheduleStartup`, 로그인 스크립트가 끝난 뒤)에 명령을 **tmux 한 줄·자동 실행 명령보다 먼저** 지금 창에 보내고 15초 기다린다(셸이 뜨기 전에 미리 입력되므로 손으로 읽을 때의 5초보다 길게). 세션마다 한 번, 사용자 입력으로 치지 않음, 알림 없음. 실패하면 아무것도 저장하지 않아 `unknown` 그대로이고 다음 접속 때 다시 읽는다. Go 시험 3개 추가(tmux 보다 먼저·한 번만, 끈 세션은 보내지 않음, 시간 초과 뒤 버튼 읽기) | 텔넷·시리얼은 자동으로 읽지 않는다 — 텔넷은 접속 직후가 로그인 프롬프트일 수 있어 명령이 사용자 이름으로 들어가고, 시리얼은 장비 콘솔이 많다. 실패를 기록해 다시 자동으로 읽지 않는 안은 사용자 지시("실패하면 unknown 으로")에 따라 고르지 않았다 — 셸이 없는 SSH 장비(스위치 등)는 접속할 때마다 명령 한 줄이 입력되고 그 장비의 오류가 한 줄 보인다. 설정으로 끄는 항목은 두지 않았다. 계획서 docs/import-plans/2026-12-02-7-remote-os-info.md(D178 과 한 계획서) |
 | D180 | 2026-12-02 | **SSH 는 서버 OS 를 창이 열릴 때 백그라운드(별개 exec 채널)에서 한 번 읽는다 — 메인 창에는 사용자가 누를 때만 입력 (D179 를 바꿈)**: D179(접속 직후 메인 창에 자동 입력)를 써 본 사용자 지시 "ssh 이면 백그라운드로 처리해줘. 메인에서는 아예 실행하지 말고. 메인 창에서는 사용자의 입력으로만 실행하게. ssh 백그라운드로 버전을 읽어오면 메인 창에 update 해주고", 이어서 "ssh 같은 경우 창이 열릴 때마다 백그라운드에서 한 번 실행하게 해줘". 구현: `sshconn.Conn.OutputTimeout`(새 `internal/sshconn/exec.go` — exec 채널, 표준 출력 64KB 까지, 시한이면 채널을 닫고 ErrExecTimeout, 종료 코드가 0 이 아니어도 출력이 있으면 돌려줌), `sshSession.BackgroundOutput`(session.BackgroundRunner), `Session.startBackgroundOs` — 처음 접속에 성공하면(창마다 한 번, `osBgDone`) 같은 명령을 별개 채널로 실행해 표지 사이를 읽고(10초) remoteOs·session.state 갱신 → `OnOsRead`. app 은 SSH 면 저장 여부와 관계없이 `AutoReadOs`, 저장된 서버는 이름·긴 설명이 바뀌었을 때만 patchHost(창을 열 때마다 store.json 을 다시 쓰지 않게). 이어서 사용자 지시 "백그라운드에서 읽어서 os 버전이 바뀌었으면 메인 창에도 알려줘야 한다" — `OnOsRead` 가 안내 글을 돌려주면 세션이 메인 창(화면)에 노랑 안내 한 줄 `● 서버 OS 가 바뀌었습니다: {old} → {new}`(`be.os.changed`, 10개 언어)을 쓴다. 저장돼 있던 짧은 이름과 다를 때만(처음 읽은 것·긴 설명만 바뀐 것·즉석 접속은 안내 없음), 셸에는 보내지 않는다. D179 의 메인 창 자동 입력(`startAutoOs`, `scheduleStartup` 의 호출)은 없앴다. 버튼(`session.readOs`)은 그대로 메인 창에 입력. 실패(MaxSessions 1 로 채널 거부·시간 초과·표지 없음)는 아무것도 하지 않음 — 저장된 값 또는 unknown. Go 시험: 자동 읽기 3개를 바꿈(별개 채널로 읽고 메인 창엔 tmux 한 줄만·화면에도 없음·창마다 한 번, 채널 거부면 unknown·메인 창 입력 없음·표지 없는 출력은 오류, 끄거나 BackgroundRunner 가 아니면 아무것도 안 함) + 바뀜 안내 줄 시험 1개 | 재접속 때마다 다시 읽는 안은 사용자 지시("창이 열릴 때마다 한 번")로 고르지 않았다. 텔넷·시리얼은 별개 채널이 없어 백그라운드로 읽지 않는다(버튼으로만). `MaxSessions 1` 서버는 백그라운드로 못 읽으므로 버튼으로 읽는다. exec 채널은 서버의 sshd 로그에 명령 실행으로 남는다. 실제 서버에서 OutputTimeout 을 돌려 보지는 못했다(이 PC 에 sshd 없음). 계획서 docs/import-plans/2026-12-02-7-remote-os-info.md(D178 과 한 계획서) |
+| D182 | 2026-12-03 | **Wails v2.17.1 → v3.1.0 으로 옮긴다 (브랜치 feat/wails-v3-monitor 에서 작업해 2026-12-03 main 에 병합, 브랜치는 지움 — 사용자 "커밋이 완료되면 메인에 merge … 브랜치는 사용하지 않을 것이다")**: 서버 모니터링을 별도 창(모달리스)으로 띄우려면 창을 여러 개 만들 수 있는 v3 가 필요 — 사용자 지시 "branch 를 만들어서 v3 업데이트 후 구현하자"(v3 검토 때 정식판이 나온 지 약 한 달·보안 권고 하나 일부만 고침이라 아래 패널안을 권했으나 사용자가 v3 를 골랐다). **옮긴 방식**: main 패키지만 바뀐다 — `application.New`(서비스 `App` 4개 메서드 그대로, 에셋 `BundledAssetFileServer(frontend/dist)`), 본창 `Window.NewWithOptions`(이름 main, 크기·최대화·최소 크기 그대로, WebView 기본 우클릭 메뉴 끔), 닫기 확인은 `WindowClosing` 훅(세션이 있으면 묻고, 닫기면 `Quit` — 다른 창이 있어도 앱 전체 종료), 창 위치 복원은 `WindowRuntimeReady`, 대화상자·화면 정보·창 동작은 v3 API, OS 알림은 notifications 서비스를 **처음 알림 때 시작**(D145 처럼 안 쓰는 사용자에게 레지스트리를 쓰지 않게). **단일 실행(D174)**: v3 의 Windows 알림은 메시지 전용 창을 FindWindow 로 찾아 실패하고 앞으로 가져올 권한도 넘기지 않아, 우리 넘겨주기(`handOffToRunning`)를 그대로 두고 이름만 v3 에 맞춤(`wails-app-{id}-sim`, `workingDir`), 첫 앱의 잠금은 v3 SingleInstance. **이벤트**: 백엔드는 값들을 언제나 배열 하나로 보내고 프런트 어댑터가 펼친다(화면 코드는 그대로). **프런트**: `@wailsio/runtime` 3.1.0 의 `Call.ByName("main.App.*")`·`Events.On`, 실제 앱 판별은 `window._wails.invoke`. **빌드**: `wails build` 대신 `tools/build.ps1`(화면 빌드 → `wails3 generate syso` 로 아이콘·버전·매니페스트 → `go build -tags production -trimpath -ldflags "-w -s -H windowsgui"`, v3 Taskfile 과 같은 플래그, `-Dev` 는 개발 빌드), 설치 파일은 `makensis` 를 직접(`wails_tools.nsh` 제품 정보를 wails.json 에서, WebView2 설치 도우미는 wails3 CLI 에서), MSIX 는 build.ps1 을 부름. wails.json 은 버전·제품 정보를 두는 우리 설정 파일로 남긴다(D82). **개발 빌드만** `DARITERM_DEVTOOLS_PORT` 로 WebView2 디버그 포트를 열어 실제 앱 화면을 Edge/Playwright 로 자동 확인할 수 있다(v2 는 못 열었음, 운영 빌드에는 그 코드가 없음). 고지(D64)는 npm `@wailsio/runtime` 의 라이선스 원문을 같은 저장소의 Go 모듈에서 읽게 고쳐 다시 만듦. 확인: 실제 앱(개발 빌드 + 임시 데이터)으로 첫 실행·보관함·로컬 터미널 입출력·전송량·닫기 확인·종료 저장·위치 복원·단일 실행, 설치 파일 빌드. **스토어 패키지 신원으로도 확인**(2026-12-03, 설치된 스토어판 1.2.0 의 신원을 `Invoke-CommandInDesktopPackage` 로 빌려 v3 개발 빌드를 실행 — 스토어판은 바꾸지 않음, 데이터 폴더는 사용자 환경 변수 `DARITERM_DATA` 로 잠시 따로 두고 지움): 스토어 판정 true · 업데이트 확인 `latest` · Windows 알림이 DariTerm 이름·아이콘으로 표시 · 두 번째 실행은 떠 있던 창을 앞으로 · 첫 실행·보관함·로컬 터미널·모니터 창 · 닫기 확인 버튼 "종료/취소" · 종료 때 저장. 화면 origin 이 `wails://wails` → `http://wails.localhost` 로 바뀌어 localStorage 에 두던 화면 설정 3가지(도움말 정렬·도움말 창 크기·스니펫 칸 비율)는 업그레이드 뒤 한 번 기본값으로 돌아간다(서버·설정·보관함은 파일이라 영향 없음). exe 버전 정보 문자열이 비어 있는 것은 v2 스토어판 1.2.0 도 같아 이번 변경과 무관. 첫 실행이 아닌데 첫 호출이 한 번 실패해 언어 선택 화면이 뜬 일이 한 번 있어(재현 안 됨) 시작 때 저장 데이터 읽기를 3번까지 다시 시도한다. | v2 아래 패널안은 모니터를 앱 밖으로 꺼낼 수 없다. v3 는 2026-10 정식판·매주 새 판이라 스토어 배포 전 실서버·설치·업데이트를 다시 확인해야 한다(계획서 §F). 매니페스트 없는 exe 에서는 닫기 확인 버튼이 예/아니요로 대체됨 |
+| D183 | 2026-12-03 | **서버 모니터링: SSH 서버의 CPU·메모리를 별도 모니터 창에서 꺾은선으로 (최대 6대)**: 사용자 요청 — 제목 표시줄에 와드 아이콘, 누르면 모달리스 창, 5초(설정 1~60) 주기로 CPU·메모리를 100% 기준 꺾은선, 마우스를 올리면 시각·% 툴팁, 창은 하나·최대 6대·꽉 차면 알림, 비어 있으면 새 창의 첫 칸, 1시간 보관, 서버 이름 옆 Excel 내보내기, 세션 창을 닫으면 모니터링도 닫히되 먼저 묻기 / 본창에서 모니터 창을 열고 닫기 / 본창을 닫거나 crash 되면 모니터 창도 끝남. **정한 것**: (a) 칸마다 SSH 연결의 **별개 exec 채널 하나**에서 `sh -c` 반복문이 셸 내장 read 로 `/proc/stat`·`/proc/meminfo` 를 읽어 내보낸다(주기마다 새 프로세스는 sleep 하나, 표본 약 150바이트) — 메인 창 입력 없음, `MaxSessions 1` 은 안 됨(다시 시도), 리눅스만. (b) CPU 는 전체 코어 합의 (전체−쉼)/전체, 메모리는 (MemTotal−MemAvailable)/MemTotal(옛 커널은 MemFree+Buffers+Cached). (c) 칸 6개 고정 3열×2행, 빈 칸 자리 유지, 같은 세션은 그 칸. (d) 가로축은 처음 표본부터 지금(최소 5분·최대 1시간), 끊긴 구간은 선을 끊는다. (e) 본창 위쪽 아이콘으로 창 열기/닫기(닫으면 모두 멈춤, 있으면 묻기), 창 머리글 와드 아이콘으로 넣기. (f) 본창 닫기 = 앱 종료(모니터 창도), 본창 화면만 죽은 경우는 2초 `app.heartbeat` 를 30초 못 받으면(최소화 중 제외) 모니터 창을 닫음. (g) Excel 은 외부 라이브러리 없이 최소 xlsx(날짜 서식 시각·CPU·메모리). 시험: Go 계산·관리자·xlsx·채널·신호 감시 + **실제 SSH exec 채널 위에서 셸 반복문(이 PC 의 sh)으로 표본 받기**, 화면 계산·격자·툴팁·꽉 참 알림·닫기 확인, 실제 앱(개발 빌드)에서 모니터 창 열기·닫기. 명세 behavior/monitor.md·ui/monitor.md. 같은 날 고침: 같은 서버를 창 두 개로 열고 각각 누르면 칸이 두 개 생기던 것 → 사용자 "서버 1개에 모니터링은 1개만 허용, 두 번째로 누르면 이미 모니터링 중이라는 알림 창" — 같은 서버 열쇠(저장된 서버 id, 즉석 접속은 접속 대상)로 막고 `monitor.add` 가 `already`·`full` 을 결과로 돌려 화면이 알림 창을 띄운다(이미 모니터링 중 판정이 먼저). | 리눅스 실서버에서의 확인은 아직(이 PC 에 sshd 없음, 시험용 무인증 SSH 서버를 띄우는 것은 권한 판단에서 막힘 — 시험 서버 kai-test-vm-02 로 확인 예정). 모니터 창 칸 수·보관 시간은 고정 |
+| D184 | 2026-12-03 | **모니터 창: CPU·메모리를 한 그래프에, 글자색을 선 색과 같게, 본창 가장자리에 자석으로 붙이기**: 사용자 요청 "cpu와 메모리를 하나의 창에 그려주고, 제목줄에 있는 cpu, 메모리 글씨를 그리는 그래프의 색과 일치시켜줘. 창을 마그네틱으로 만들어줘. 좌우에 붙이면 모니터링을 한 서버씩 세로로 ui를 변경해서 붙여주고, 메인 창의 크기에 따라 변경되도록, 상하에 붙이면 한 서버씩 가로로 ui를 설정해줘. 마찬가지로 크기에 따라 변하도록." **정한 것**: (a) 칸마다 그래프 하나에 CPU(파랑)·메모리(초록) 두 선, 칸 머리의 `CPU nn%`·`메모리 nn%` 와 툴팁 값을 같은 색으로. (b) 붙이기는 **놓을 때만**(v3 `WindowEndMove`·`WindowEndResize` — v3 는 놓는 순간 둘을 섞어 내므로 둘 다 '놓음'으로 봄) 보이는 테두리끼리 24px 안이고 그 가장자리를 따라 겹치면 가장 가까운 쪽에. 끄는 동안 당기지 않는다(창이 손에서 튀지 않게). (c) 좌우는 본창 높이·위치에, 상하는 본창 폭·위치에 맞추고 모니터 쪽 크기(좌우의 폭, 상하의 높이)는 사용자가 정한 대로. (d) 붙은 동안 본창의 `WindowDidMove`·`WindowDidResize`·`WindowRestore` 마다 따라감, 본창이 최대화·최소화면 두었다가 되돌리면 맞춤. (e) Windows 는 보이지 않는 크기 조절 테두리 때문에 `GetWindowRect` 로 맞대면 틈이 생겨 DWM 확장 프레임 경계로 재고 `SetWindowPos` 로 맞춘다(다른 OS 는 Wails 경계 그대로). (f) 붙은 쪽에 따라 화면 배치: 좌우 = 쓰는 칸만 세로 한 줄, 상하 = 가로 한 줄, 떠 있음 = 6칸 3×2. 이벤트 `monitor.dock`, `monitor.list` 의 `dock`, `monitor-window.json` 에 붙은 쪽을 기억해 다시 열 때 붙임. (g) 최소 크기를 640×300 → 260×160 으로(한 줄로 세울 수 있게). 확인: 붙이기 계산 시험, 화면 배치 시험, **실제 앱에서 놓기를 흉내 내(창을 옮긴 뒤 WM_EXITSIZEMOVE) 오른쪽·아래 붙이기·본창 따라가기·떼기**를 좌표로 확인. **같은 날 고침**(사용자 보고 "마그네틱 기능이 안되는데?"): 사용자는 본창 오른쪽 바깥에 자리가 모자라(본창 오른쪽 1890, 화면 2560, 모니터 폭 1016) 모니터 창을 본창 **위에 겹쳐 오른쪽 끝을 맞춰** 놓았는데, 처음 판은 바깥 가장자리만 봐서 붙지 않았다 → (h) 안쪽 가장자리 맞춤도 붙이고, (i) 작업 영역에 자리가 모자라면 모니터 창을 남은 자리로 줄이고, 그래도 모자라면 본창을 줄여 자리를 만든다(모니터는 좌우면 본창 폭 1/4·상하면 높이 1/3 까지, 본창 최소 900×560). 따라갈 때는 본창을 건드리지 않는다. 사용자 상황을 실제 앱에서 그대로 재현해 오른쪽 1890~2560 에 높이를 맞춰 붙는 것, 화면 끝까지 넓은 본창은 2160→1620 으로 줄고 모니터 540 이 붙는 것을 확인. **다시 고침**(사용자 "위아래로 붙으면 가로 6개가 보이지 않는다, 끌어서 좌우 가장자리로 가도 자동으로 붙지 않는다, 위아래도 놓아야 붙는다" → "일반적인 자석 창처럼 만들어줘"): (j) 끄는 도중 자석 — v3 `WindowsOptions.WndProcInterceptor` 로 모니터 창의 WM_MOVING 을 받아, 가장자리가 본창 바깥 가장자리 24px 안이면 크기 그대로 딱 붙이고(가로·세로 따로, 붙은 변의 끝 맞춤) 붙은 쪽을 기억 → 놓으면 그쪽에 크기·배치를 맞춘다(`magnetSnap`). (k) 붙었을 때도 6칸 고정(가로 6열 / 세로 6행). 실제 마우스 끌기를 흉내 내 확인하려 했으나 다른 창에 입력이 갈 수 있어 그만두었다 — 끄는 도중 자석은 계산 시험으로만 확인, 실제 끌기는 사용자 확인. (l) 사용자 "좌우로 붙을 때 폭이 하나의 cpu & mem 모니터링 크기로 줄어들어야 하는데 상하로만 길어진다" → 붙는 방향이 바뀌면 칸 하나 크기로 줄인다(좌우는 폭: 3×2 에서 ÷3·가로 6칸에서 ÷6, 상하는 높이: 3×2 에서 ÷2·세로 6칸에서 ÷6, `slotSize`), 떼면 붙기 전 크기로 되돌린다. | 끄는 동안 자석처럼 당기는 방식은 OS 의 끌기 반복과 다투어 창이 떨려서 놓을 때만 정함. 실제 마우스로 끄는 확인은 사용자 |
+| D185 | 2026-12-03 | **모니터링 Excel 내보내기에 꺾은선 차트를 넣는다**: 사용자 질문 "excel 로 export 할 때 cpu 와 메모리의 꺾은선 그래프를 excel 안에 그려 줄 수 있나? excel 의 데이터를 이용해서" → 이어서 "hh:mm:ss 여야 한다. 우리가 초 단위 데이터이니." **정한 것**: 외부 라이브러리 없이 DrawingML 차트 부분(xl/drawings·xl/charts)을 더해, 시트 A·B·C 열 범위를 가리키는 꺾은선 차트(CPU 파랑 4F8CFF·메모리 초록 22C55E — 모니터 창과 같은 색)를 표 오른쪽에. 가로축 시각 `hh:mm:ss`, 세로 0~100% 25% 간격(모니터 창과 같게), 빈 칸은 끊김, 캐시 값도 넣어 다시 계산하지 않는 프로그램에서도 그려지게. 가로축을 글자 축으로 고정(auto=0) — 처음 판을 Excel 16 으로 열어 보니 날짜 축으로 자동 전환돼 모든 점이 00:00:00 한 자리에 몰려서 고침. 확인: 1시간(5초, 720점, 2분 30초 끊김) 예시 파일을 Excel 로 열어 차트 1개·계열 2개·`=SERIES('DC1_MSA01(213)'!$B$1,…!$A$2:$A$691,…)`·그림. | 끊긴 시간은 행이 없어 가로축에서 건너뛴다(시간 비례 축이 아님) — 시간 비례로 그리려면 분산형 차트가 필요하지만 Excel 의 꺾은선이 더 익숙해 꺾은선으로 |
+| D186 | 2026-12-03 | **모니터 칸 머리에 디스크 용량 — 가장 찬 마운트 하나, 위험도는 색**: 사용자 "디스크는 여러개라서 의미가 없을 것 같아 … 용량은 막대 대신 '가장 찬 곳 하나'만 머리에 짧게", "위험도는 색으로". 같은 exec 채널의 루프에서 약 1분마다(첫 표본은 바로) `df -P` 를 함께 읽고, 가상 파일시스템·loop·/proc·/sys·/run·/dev·/snap·같은 장치 중복을 빼 사용률 높은 순으로 표본에 싣는다. 화면은 `CPU · 메모리` 옆에 `/var 93%` 하나만, 80% 이상 주황·90% 이상 빨강, 나머지 마운트는 툴팁. 그래프·Excel 에는 넣지 않는다(용량은 천천히 변하고 마운트가 여러 개). 디스크 바쁨(I/O, `/proc/diskstats`)은 넣지 않는다 — 장치마다 달라 한 숫자로 보이기 어렵다. 부하: df 한 번이 1분에 한 번 더해질 뿐 | spec/behavior/monitor.md §2·§6, spec/ui/monitor.md §2 |
+| D187 | 2026-12-03 | **서버 모니터링을 OS 에 맞는 명령으로 — Linux·macOS·FreeBSD·Windows**: 사용자 "os 를 보고 각 os 맞는 명령어를 사용하도록". 유닉스는 sh 반복문 안에서 `uname -s` 로 갈래(macOS: iostat·sysctl hw.memsize·vm_stat, FreeBSD: sysctl kern.cp_time·hw.physmem·v_free/v_inactive, 그 밖: /proc), sh 채널이 표본 없이 끝나면 Windows 용 PowerShell(WMI 원시 카운터·Win32_OperatingSystem·Win32_LogicalDisk, -EncodedCommand)로 바꿔 본다. 모든 갈래가 같은 줄 모양으로 내보내 해석은 하나. 서버 항목의 저장된 OS(D178)를 보지 않는 까닭: unknown 이거나 낡았을 수 있고, 서버 안에서 직접 보는 쪽이 틀리지 않는다. df 는 `-Pk`(BSD·macOS 의 512바이트 단위 방지). Windows 는 `Get-Counter` 대신 WMI — 카운터 이름이 Windows 언어마다 다르다. macOS 는 누적 CPU 카운터를 명령으로 얻을 수 없어 iostat 로 1초를 재고 그만큼 덜 잔다 | spec/behavior/monitor.md §1·§2.1·§6 |
diff --git a/cli-manager-cr/docs/host-settings/05_build-toolchain.md b/cli-manager-cr/docs/host-settings/05_build-toolchain.md
index 4538fd46fb23bbf9a05a902c61e013110b1af145..3f74b696c5bf84d4536ac61db67d5012f0db1ef1 100644
--- a/cli-manager-cr/docs/host-settings/05_build-toolchain.md
+++ b/cli-manager-cr/docs/host-settings/05_build-toolchain.md
@@ -7,11 +7,12 @@
 | 도구 | 버전 | 설치 방법 | 위치 |
 |---|---|---|---|
 | Go | **1.27.4** (2026-11-25, 1.26.2 에서 올림) | `winget upgrade --id GoLang.Go -e` (관리자 권한, MSI) | `C:\Program Files\Go` |
-| Wails CLI | **v2.17.1** (2026-11-25, v2.10.2 에서 올림) | `go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1` | `%USERPROFILE%\go\bin\wails.exe` |
+| Wails CLI (v2) | ~~v2.17.1~~ — **2026-12-03 부터 쓰지 않는다**(앱이 Wails v3 로 옮겨 main 에 병합, D182). 설치돼 있어도 해는 없다 | (예전) `go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1` | `%USERPROFILE%\go\bin\wails.exe` |
+| Wails v3 CLI (2026-12-03, D182) | v3.1.0 — **설치하지 않는다** | `tools/build.ps1`·`installer.ps1` 이 `go run github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0 generate …`(syso, webview2bootstrapper)로 그때 받아 쓴다(Go 모듈 캐시) | — |
 | Node.js | 24.14.1 (바꾸지 않음) | 원래 설치돼 있음 | — |
 | gcc (MinGW-w64) | 16.2.0 (2026-11-27) | `go test -race` 에만 필요 — [06_gcc-race.md](./06_gcc-race.md) | winget 패키지 폴더 |
 
-- Wails CLI 버전은 `go.mod` 의 `github.com/wailsapp/wails/v2` 와 같게 맞춘다(다르면 `wails build` 가 경고한다).
+- Wails v3 의 생성 도구(`wails3 generate syso`·`webview2bootstrapper`)는 `tools/build.ps1`·`installer.ps1` 이 `go.mod` 의 `github.com/wailsapp/wails/v3` 와 같은 버전으로 `go run` 한다 — 따로 설치하지 않는다.
 - `go.mod` 의 `go` 지시문도 설치한 Go 와 같게 둔다(지금 `go 1.27.4`). 낮은 Go 로 빌드하면 `GOTOOLCHAIN=auto` 가 1.27.4 를 내려받는다.
 - Go 를 올리면 열려 있던 터미널·VS Code 는 새 PATH 를 못 볼 수 있다 — 새로 연다.
 
@@ -19,10 +20,9 @@
 
 ```bash
 go get -u ./... && go mod tidy
-go install github.com/wailsapp/wails/v2/cmd/wails@<go.mod 의 wails 버전>
 (cd frontend && npm outdated)   # 바꿀 것을 보고 npm install --save-exact <패키지>@latest
 make notices                    # 오픈소스 고지 다시 만들기
-go test -race ./... && (cd frontend && npx tsc --noEmit && npm test) && wails build
+go test -race ./... && (cd frontend && npx tsc --noEmit && npm test) && powershell -File tools/build.ps1
 ```
 
 - 프런트 테스트는 `npm test`(= `node run-vitest.mjs run`)로 돌린다. Vitest 5 는 작업 경로가 소문자 드라이브(`e:\`, Git Bash 의 `/e/...`)이면 실패하므로 `run-vitest.mjs` 가 드라이브 문자를 대문자로 맞춘다. `npx vitest` 를 직접 쓰려면 `E:\` 경로에서 실행한다.
diff --git a/cli-manager-cr/docs/host-settings/07_claude-code-cli.md b/cli-manager-cr/docs/host-settings/07_claude-code-cli.md
new file mode 100644
index 0000000000000000000000000000000000000000..e3d95b53d55b510b3e4a88a56eeaacdf23835f4e
--- /dev/null
+++ b/cli-manager-cr/docs/host-settings/07_claude-code-cli.md
@@ -0,0 +1,42 @@
+# 07. Claude Code CLI (`claude`)
+
+> 2026-12-03 기록. 사용자 요청("claude cli를 설치해줘").
+> 앱 빌드·시험에는 필요 없다. PowerShell·DariTerm 로컬 탭에서 Claude Code 를 직접 쓰기 위한 것이고,
+> 같은 날 DariTerm 안에서 CLI 를 부르는 "Claude 에게 묻기" 기능을 만들었다가 사용자 지시로 롤백했다 — 터미널 출력을 복사해 `claude` 창에 붙여 넣어 묻는 편이 대화도 이어져 낫다는 판단.
+
+## 무엇을
+
+| 항목 | 값 |
+|---|---|
+| 설치 방법 | 공식 설치 스크립트(native build): `irm https://claude.ai/install.ps1 \| iex` |
+| 버전 | 2.1.334 (2026-12-03 설치). 이후에는 CLI 가 스스로 업데이트한다 |
+| 위치 | `%USERPROFILE%\.local\bin\claude.exe` |
+| PATH | 설치 스크립트가 사용자 PATH 에 `%USERPROFILE%\.local\bin` 을 넣는다. 설치 전에 열려 있던 PowerShell·VS Code·DariTerm 은 다시 열어야 `claude` 가 잡힌다 |
+| 관리자 권한 | 필요 없음 |
+| 로그인 | 처음 `claude` 를 실행하면 브라우저로 Claude 계정(Pro/Max) 로그인. 자격 증명은 CLI 가 사용자 프로필에 보관한다 — 이 문서·스크립트에는 넣지 않는다 |
+
+VS Code 확장의 Claude Code 는 확장 안에 들어 있는 별도 실행 파일이라, 이 설치와 관계없이 동작한다.
+
+## 쓰는 법
+
+```powershell
+claude                                   # 대화형
+claude -p "질문"                         # 한 번 묻고 끝
+Get-Content .\error.log | claude -p "오류 원인 설명"
+claude --version
+```
+
+## 문제 해결
+
+- **"Unable to connect to Anthropic services / Connection to platform.claude.com timed out after 10 seconds"** (2026-12-03 한 번 겪음):
+  국가 제한이 아니다(한국은 지원 국가). 이 PC 는 Cisco AnyConnect VPN(이더넷 3)이 IPv6 기본 경로 `::/0` 만 두고 IPv6 주소는 주지 않아
+  IPv6 연결은 항상 실패하고, 같은 때 `curl` 도 한동안 11초씩 걸렸다가 곧 0.4초로 돌아왔다(IPv4 TCP·TLS 정상, 프록시 없음).
+  **사용자가 VPN 을 끄자 정상 동작했다 — 원인은 VPN(확인됨).** 같은 때 VS Code 확장의 Claude Code 는 VPN 이 켜져 있어도 동작했다.
+  대처: CLI 를 쓸 때는 VPN 을 끈다. VPN 을 켜 둔 채 써야 하면 IT 에 `claude.ai`·`claude.com`·`anthropic.com` 을 터널에서 빼 달라(split tunnel)고
+  요청한다. 어댑터의 IPv6 끄기·IPv4 우선 정책 같은 PC 설정 변경은 관리자 권한이 필요하고 VPN 이 되돌릴 수 있어 하지 않았다.
+- 로그인: VS Code 확장과 같은 `%USERPROFILE%\.claude\` 를 쓰므로, 확장에서 이미 로그인했다면 CLI 는 따로 로그인하지 않아도 된다.
+
+## 지우기
+
+`%USERPROFILE%\.local\bin\claude.exe` 를 지우고 사용자 PATH 에서 `%USERPROFILE%\.local\bin` 을 뺀다
+(설정·로그인은 `%USERPROFILE%\.claude\` 에 있다 — VS Code 확장과 함께 쓰므로 지우지 않는다).
diff --git a/cli-manager-cr/docs/host-settings/README.md b/cli-manager-cr/docs/host-settings/README.md
index bf486b121abb59726cee5c2951f220f87126b1b2..fef81c93083549a83dd02de2b357f696db375af5 100644
--- a/cli-manager-cr/docs/host-settings/README.md
+++ b/cli-manager-cr/docs/host-settings/README.md
@@ -10,18 +10,20 @@
 | 04 | [04_msstore-cli.md](./04_msstore-cli.md) | Microsoft Store Developer CLI(msstore) — 업데이트 자동 제출 | 설치됨, 보류(자격 증명 미설정 — D82) |
 | 05 | [05_build-toolchain.md](./05_build-toolchain.md) | 빌드 도구 Go · Wails CLI · Node.js 버전과 의존성 올리는 법 | Go 1.27.4 · Wails v2.17.1 (2026-11-25) |
 | 06 | [06_gcc-race.md](./06_gcc-race.md) | C 컴파일러 gcc — `go test -race` 용(앱 빌드에는 필요 없음) | 설치됨 16.2.0 (2026-11-27, 이 저장소의 주 PC 는 16.1.0 이 이미 있었음) |
+| 07 | [07_claude-code-cli.md](./07_claude-code-cli.md) | Claude Code CLI(`claude`) — PowerShell·로컬 탭에서 직접 사용(앱 빌드에는 필요 없음) | 설치됨 2.1.334 (2026-12-03), 로그인은 사용자 |
 
 ## 패키지 목록
 
 | 관리자 | 패키지 | 버전 | 용도 | 문서 |
 |---|---|---|---|---|
-| winget | `NSIS.NSIS` | 3.13 | `wails build -nsis` 의 makensis (설치 파일 만들기) | 01 |
+| winget | `NSIS.NSIS` | 3.13 | makensis (설치 파일 만들기 — `tools/installer.ps1` 이 직접 부른다, D182) | 01 |
 | winget | `Microsoft.WindowsSDK.10.0.26100` | 10.0.26100.7705 | makeappx·signtool (MSIX 만들기·시험 서명). 이미 있었음 | 03 |
 | winget (msstore) | `9P53PC5S0PHJ` (Microsoft Store Developer CLI) | 0.4.4 | `msstore publish` 로 스토어 업데이트 제출 | 04 |
 | winget | `Gyan.FFmpeg` | 7.1.1 | 타일 아이콘 크기 변환. 이미 있었음 | 03 |
 | winget | `GoLang.Go` | 1.27.4 | Go 빌드 도구(관리자 권한 MSI) | 05 |
-| go install | `github.com/wailsapp/wails/v2/cmd/wails` | v2.17.1 | `wails build` (go.mod 의 wails 버전과 같게) | 05 |
+| go install | `github.com/wailsapp/wails/v2/cmd/wails` | v2.17.1 | (2026-12-03 부터 쓰지 않음 — Wails v3 는 `tools/build.ps1`, D182) | 05 |
 | winget | `BrechtSanders.WinLibs.POSIX.UCRT` | 16.2.0-14.0.0-r3 | MinGW-w64 gcc — `go test -race` 의 cgo | 06 |
+| 설치 스크립트 | Claude Code (`https://claude.ai/install.ps1`) | 2.1.334 (자동 업데이트) | `claude` CLI | 07 |
 
 ## 스크립트
 
@@ -38,3 +40,4 @@
 | 2026-11-14 | MSIX 시험 서명 인증서 생성(`Cert:\CurrentUser\My`, "DariTerm MSIX test", D81) |
 | 2026-11-25 | Go 1.26.2 → 1.27.4 (winget), Wails CLI v2.10.2 → v2.17.1 (go install), 빌드 도구 문서 05 추가 (D124-1) |
 | 2026-11-27 | MinGW-w64 gcc 16.2.0 설치(winget WinLibs), `go test -race ./...` 가 돌게 됨 — 문서 06. 이 저장소의 주 PC(E:\work)에는 16.1.0-r4 가 이미 있어 설치하지 않고 기록·스크립트만 반영. `CGO_ENABLED` 기본값이 1 로 바뀜(앱 의존성에 cgo 없음, 배포 빌드 영향 없음) |
+| 2026-12-03 | Claude Code CLI 2.1.334 설치(공식 설치 스크립트, 사용자 범위 `%USERPROFILE%\.local\bin`) — 문서 07. 앱 빌드와는 관계없음, 로그인은 사용자가 `claude` 를 실행해 직접 |
diff --git a/cli-manager-cr/docs/host-settings/check.ps1 b/cli-manager-cr/docs/host-settings/check.ps1
index 07e90b30d22b120d0b2274d534fef799bc78300a..ce913af071fec5e9d84f977805465ee74993df54 100644
--- a/cli-manager-cr/docs/host-settings/check.ps1
+++ b/cli-manager-cr/docs/host-settings/check.ps1
@@ -29,4 +29,7 @@ if (Test-Path $msstore) {
     $ErrorActionPreference = $eapSaved
     Write-Host ("[INFO] msstore credentials  " + $(if ($iInfo -eq 0) { 'configured' } else { 'not set (run msstore reconfigure, docs/store/README.md section 3)' }))
 }
+# Claude Code CLI (07_claude-code-cli.md) - optional, not needed for builds: INFO only
+$claudeExe = Join-Path $env:USERPROFILE '.local\bin\claude.exe'
+Write-Host ("[INFO] Claude Code CLI  " + $(if (Test-Path $claudeExe) { (& $claudeExe --version) } else { 'not installed (optional, 07_claude-code-cli.md)' }))
 if (-not $ok) { exit 1 }
diff --git a/cli-manager-cr/docs/host-settings/setup.ps1 b/cli-manager-cr/docs/host-settings/setup.ps1
index 37f886ca0fd22dc16e8e5bdc9a187e22f5b6bb26..64719e5a38ae1342cb1c757fbb13ffa79786a22b 100644
--- a/cli-manager-cr/docs/host-settings/setup.ps1
+++ b/cli-manager-cr/docs/host-settings/setup.ps1
@@ -53,3 +53,11 @@ if (Test-Path $msstore) {
 } else {
     winget install --id 9P53PC5S0PHJ --source msstore --silent --accept-source-agreements --accept-package-agreements
 }
+
+# Claude Code CLI (07_claude-code-cli.md): official installer, per-user, no admin. Login is done by the user (run claude).
+$claudeExe = Join-Path $env:USERPROFILE '.local\bin\claude.exe'
+if (Test-Path $claudeExe) {
+    Write-Host "Claude Code CLI: already installed"
+} else {
+    Invoke-RestMethod https://claude.ai/install.ps1 | Invoke-Expression
+}
diff --git a/cli-manager-cr/frontend/package-lock.json b/cli-manager-cr/frontend/package-lock.json
index 83fe50d2b1019baca17f8dfcb9827ceac3561c8e..443f504d806d1ed61e0502346f05bf1e472e003e 100644
--- a/cli-manager-cr/frontend/package-lock.json
+++ b/cli-manager-cr/frontend/package-lock.json
@@ -8,6 +8,7 @@
       "name": "dariterm-frontend",
       "version": "0.1.0",
       "dependencies": {
+        "@wailsio/runtime": "3.1.0",
         "@xterm/addon-fit": "0.11.0",
         "@xterm/addon-search": "0.16.0",
         "@xterm/addon-web-links": "0.12.0",
@@ -913,6 +914,12 @@
         "url": "https://opencollective.com/vitest"
       }
     },
+    "node_modules/@wailsio/runtime": {
+      "version": "3.1.0",
+      "resolved": "https://registry.npmjs.org/@wailsio/runtime/-/runtime-3.1.0.tgz",
+      "integrity": "sha512-noEAedvRyO8TLCrqhGwzrp+mbMxAIDa2rYmdJQOzvJV9MxgaZeXAJGNBiMiKMTSSy4ESOtQi4VH/5heSzi6ZmA==",
+      "license": "MIT"
+    },
     "node_modules/@xterm/addon-fit": {
       "version": "0.11.0",
       "resolved": "https://registry.npmjs.org/@xterm/addon-fit/-/addon-fit-0.11.0.tgz",
diff --git a/cli-manager-cr/frontend/package.json b/cli-manager-cr/frontend/package.json
index 211526449ddab37e680d88c93dc631908a1f8064..67212ac36d41211e5221b62fac03e075046d29c2 100644
--- a/cli-manager-cr/frontend/package.json
+++ b/cli-manager-cr/frontend/package.json
@@ -11,6 +11,7 @@
     "help:capture": "node scripts/help-capture.mjs"
   },
   "dependencies": {
+    "@wailsio/runtime": "3.1.0",
     "@xterm/addon-fit": "0.11.0",
     "@xterm/addon-search": "0.16.0",
     "@xterm/addon-web-links": "0.12.0",
diff --git a/cli-manager-cr/frontend/src/App.tsx b/cli-manager-cr/frontend/src/App.tsx
index dfa9a19ed5a7ed45a5298d7b9372001974bc96b1..1151dd5098cedb6d33af34ad4626d6a88dc9bd02 100644
--- a/cli-manager-cr/frontend/src/App.tsx
+++ b/cli-manager-cr/frontend/src/App.tsx
@@ -23,6 +23,7 @@ import { RequestDialogs } from './screens/RequestDialogs';
 import { startLayoutPersistence } from "./state/layoutSave";
 import { startImportSuggestion } from "./state/importSuggest";
 import { subscribeUpdateEvents, useUpdate } from './state/update';
+import { subscribeMonitorEvents } from './state/monitor';
 import { Settings } from './screens/Settings';
 import { ImportDialog } from './screens/ImportDialog';
 import { HelpDialog } from './screens/HelpDialog';
@@ -33,6 +34,12 @@ import { LanguagePicker } from './screens/LanguagePicker';
 import { UsagePicker } from './screens/UsagePicker';
 import { runStartupNotice, useLicense } from './state/license';
 
+/** 본창 화면의 "살아 있음" 신호(2초마다). 화면만 죽으면 백엔드가 모니터 창을 닫는다 (D183). */
+function startHeartbeat(): () => void {
+  const id = window.setInterval(() => void getBackend().invoke('app.heartbeat').catch(() => undefined), 2000);
+  return () => window.clearInterval(id);
+}
+
 export function App() {
   const t = useT();
   // 언어가 바뀌면 전체를 다시 그린다(다시 마운트하지 않으므로 터미널은 그대로). D75.
@@ -65,6 +72,8 @@ export function App() {
         startTriggers(),
         startMacros(),
         subscribeUpdateEvents(),
+        subscribeMonitorEvents(),
+        startHeartbeat(),
         b.on('ui.request', (r: UiRequest) => useRequests.getState().push(r)),
       ];
       // OS 언어(백엔드가 알려 줌)는 첫 실행 언어 선택의 기본값과, 고르기 전 화면 언어로 쓴다.
diff --git a/cli-manager-cr/frontend/src/generated/third-party-notices.md b/cli-manager-cr/frontend/src/generated/third-party-notices.md
index 07ad187f1a6a461128522622f999b3ea4fa85474..3f4516bf639f8071d6f4507d63417f50234de39a 100644
--- a/cli-manager-cr/frontend/src/generated/third-party-notices.md
+++ b/cli-manager-cr/frontend/src/generated/third-party-notices.md
@@ -42,19 +42,18 @@ DariTerm 실행 파일에는 아래 오픈소스 구성 요소가 들어 있습
 | 종류 | 이름 | 버전 | 라이선스 |
 |---|---|---|---|
 | Go | Go 표준 라이브러리·런타임 | go1.27.4 | BSD |
+| Go | git.sr.ht/~jackmordaunt/go-toast/v2 | v2.0.3 | MIT |
+| Go | github.com/go-ole/go-ole | v1.3.0 | MIT |
+| Go | github.com/godbus/dbus/v5 | v5.2.4 | BSD |
 | Go | github.com/kr/fs | v0.1.0 | BSD |
-| Go | github.com/leaanthony/go-ansi-parser | v1.6.1 | MIT |
-| Go | github.com/leaanthony/slicer | v1.6.0 | MIT |
-| Go | github.com/leaanthony/u | v1.1.1 | MIT |
-| Go | github.com/pkg/errors | v0.9.1 | BSD |
 | Go | github.com/pkg/sftp | v1.13.13 | BSD |
-| Go | github.com/rivo/uniseg | v0.4.7 | MIT |
-| Go | github.com/wailsapp/go-webview2 | v1.0.23 | MIT |
-| Go | github.com/wailsapp/wails/v2 | v2.17.1 | MIT |
+| Go | github.com/wailsapp/wails/v3 | v3.1.0 | MIT |
 | Go | go.bug.st/serial | v1.8.0 | BSD |
 | Go | golang.org/x/crypto | v0.59.0 | BSD |
 | Go | golang.org/x/sys | v0.50.0 | BSD |
+| Go | golang.org/x/term | v0.48.0 | BSD |
 | Go | golang.org/x/text | v0.44.0 | BSD |
+| npm | @wailsio/runtime | 3.1.0 | MIT |
 | npm | @xterm/addon-fit | 0.11.0 | MIT |
 | npm | @xterm/addon-search | 0.16.0 | MIT |
 | npm | @xterm/addon-web-links | 0.12.0 | MIT |
@@ -98,44 +97,22 @@ THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
 OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
 ~~~~
 
-### github.com/kr/fs v0.1.0
+### git.sr.ht/~jackmordaunt/go-toast/v2 v2.0.3
 
 ~~~~
-Copyright (c) 2012 The Go Authors. All rights reserved.
+This project is dual-licensed under the UNLICENSE or
+the MIT license with the SPDX identifier:
 
-Redistribution and use in source and binary forms, with or without
-modification, are permitted provided that the following conditions are
-met:
+SPDX-License-Identifier: Unlicense OR MIT
 
-   * Redistributions of source code must retain the above copyright
-notice, this list of conditions and the following disclaimer.
-   * Redistributions in binary form must reproduce the above
-copyright notice, this list of conditions and the following disclaimer
-in the documentation and/or other materials provided with the
-distribution.
-   * Neither the name of Google Inc. nor the names of its
-contributors may be used to endorse or promote products derived from
-this software without specific prior written permission.
+You may use the project under the terms of either license.
 
-THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
-"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
-LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
-A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
-OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
-SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
-LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
-DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
-THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
-(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
-OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
-~~~~
+Both licenses are reproduced below.
 
-### github.com/leaanthony/go-ansi-parser v1.6.1
+----
+The MIT License (MIT)
 
-~~~~
-MIT License
-
-Copyright (c) 2021-Present Lea Anthony
+Copyright (c) 2023 Jack Mordaunt
 
 Permission is hereby granted, free of charge, to any person obtaining a copy
 of this software and associated documentation files (the "Software"), to deal
@@ -144,36 +121,66 @@ to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 copies of the Software, and to permit persons to whom the Software is
 furnished to do so, subject to the following conditions:
 
-The above copyright notice and this permission notice shall be included in all
-copies or substantial portions of the Software.
+The above copyright notice and this permission notice shall be included in
+all copies or substantial portions of the Software.
 
 THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
-OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
-SOFTWARE.
+OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
+THE SOFTWARE.
+---
+
+---
+The UNLICENSE
+
+This is free and unencumbered software released into the public domain.
+
+Anyone is free to copy, modify, publish, use, compile, sell, or
+distribute this software, either in source code form or as a compiled
+binary, for any purpose, commercial or non-commercial, and by any
+means.
+
+In jurisdictions that recognize copyright laws, the author or authors
+of this software dedicate any and all copyright interest in the
+software to the public domain. We make this dedication for the benefit
+of the public at large and to the detriment of our heirs and
+successors. We intend this dedication to be an overt act of
+relinquishment in perpetuity of all present and future rights to this
+software under copyright law.
+
+THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
+EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
+MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.
+IN NO EVENT SHALL THE AUTHORS BE LIABLE FOR ANY CLAIM, DAMAGES OR
+OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE,
+ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR
+OTHER DEALINGS IN THE SOFTWARE.
+
+For more information, please refer to <https://unlicense.org/>
+---
 ~~~~
 
-### github.com/leaanthony/slicer v1.6.0
+### github.com/go-ole/go-ole v1.3.0
 
 ~~~~
-MIT License
+The MIT License (MIT)
 
-Copyright (c) 2019 Lea Anthony
+Copyright © 2013-2017 Yasuhiro Matsumoto, <mattn.jp@gmail.com>
 
-Permission is hereby granted, free of charge, to any person obtaining a copy
-of this software and associated documentation files (the "Software"), to deal
-in the Software without restriction, including without limitation the rights
-to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
-copies of the Software, and to permit persons to whom the Software is
-furnished to do so, subject to the following conditions:
+Permission is hereby granted, free of charge, to any person obtaining a copy of
+this software and associated documentation files (the “Software”), to deal in
+the Software without restriction, including without limitation the rights to
+use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies
+of the Software, and to permit persons to whom the Software is furnished to do
+so, subject to the following conditions:
 
 The above copyright notice and this permission notice shall be included in all
 copies or substantial portions of the Software.
 
-THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
+THE SOFTWARE IS PROVIDED “AS IS”, WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
@@ -182,57 +189,65 @@ OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 SOFTWARE.
 ~~~~
 
-### github.com/leaanthony/u v1.1.1
+### github.com/godbus/dbus/v5 v5.2.4
 
 ~~~~
-MIT License
+Copyright (c) 2013, Georg Reinke (<guelfey at gmail dot com>), Google
+All rights reserved.
 
-Copyright (c) 2023-Present Lea Anthony
+Redistribution and use in source and binary forms, with or without
+modification, are permitted provided that the following conditions
+are met:
 
-Permission is hereby granted, free of charge, to any person obtaining a copy
-of this software and associated documentation files (the "Software"), to deal
-in the Software without restriction, including without limitation the rights
-to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
-copies of the Software, and to permit persons to whom the Software is
-furnished to do so, subject to the following conditions:
+1. Redistributions of source code must retain the above copyright notice,
+this list of conditions and the following disclaimer.
 
-The above copyright notice and this permission notice shall be included in all
-copies or substantial portions of the Software.
+2. Redistributions in binary form must reproduce the above copyright
+notice, this list of conditions and the following disclaimer in the
+documentation and/or other materials provided with the distribution.
 
-THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
-IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
-FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
-AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
-LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
-OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
-SOFTWARE.
+THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
+"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
+LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
+A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
+HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
+SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED
+TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR
+PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF
+LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING
+NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
+SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
 ~~~~
 
-### github.com/pkg/errors v0.9.1
+### github.com/kr/fs v0.1.0
 
 ~~~~
-Copyright (c) 2015, Dave Cheney <dave@cheney.net>
-All rights reserved.
+Copyright (c) 2012 The Go Authors. All rights reserved.
 
 Redistribution and use in source and binary forms, with or without
-modification, are permitted provided that the following conditions are met:
-
-* Redistributions of source code must retain the above copyright notice, this
-  list of conditions and the following disclaimer.
-
-* Redistributions in binary form must reproduce the above copyright notice,
-  this list of conditions and the following disclaimer in the documentation
-  and/or other materials provided with the distribution.
-
-THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
-AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
-IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
-DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
-FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
-DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
-SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
-CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
-OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
+modification, are permitted provided that the following conditions are
+met:
+
+   * Redistributions of source code must retain the above copyright
+notice, this list of conditions and the following disclaimer.
+   * Redistributions in binary form must reproduce the above
+copyright notice, this list of conditions and the following disclaimer
+in the documentation and/or other materials provided with the
+distribution.
+   * Neither the name of Google Inc. nor the names of its
+contributors may be used to endorse or promote products derived from
+this software without specific prior written permission.
+
+THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
+"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
+LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
+A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
+OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
+SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
+LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
+DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
+THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
+(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
 OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
 ~~~~
 
@@ -250,60 +265,7 @@ Redistribution and use in source and binary forms, with or without modification,
 THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
 ~~~~
 
-### github.com/rivo/uniseg v0.4.7
-
-~~~~
-MIT License
-
-Copyright (c) 2019 Oliver Kuederle
-
-Permission is hereby granted, free of charge, to any person obtaining a copy
-of this software and associated documentation files (the "Software"), to deal
-in the Software without restriction, including without limitation the rights
-to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
-copies of the Software, and to permit persons to whom the Software is
-furnished to do so, subject to the following conditions:
-
-The above copyright notice and this permission notice shall be included in all
-copies or substantial portions of the Software.
-
-THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
-IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
-FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
-AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
-LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
-OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
-SOFTWARE.
-~~~~
-
-### github.com/wailsapp/go-webview2 v1.0.23
-
-~~~~
-MIT License
-
-Copyright (c) 2020 John Chadwick
-Some portions Copyright (c) 2017 Serge Zaitsev
-
-Permission is hereby granted, free of charge, to any person obtaining a copy
-of this software and associated documentation files (the "Software"), to deal
-in the Software without restriction, including without limitation the rights
-to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
-copies of the Software, and to permit persons to whom the Software is
-furnished to do so, subject to the following conditions:
-
-The above copyright notice and this permission notice shall be included in all
-copies or substantial portions of the Software.
-
-THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
-IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
-FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
-AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
-LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
-OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
-SOFTWARE.
-~~~~
-
-### github.com/wailsapp/wails/v2 v2.17.1
+### github.com/wailsapp/wails/v3 v3.1.0
 
 ~~~~
 MIT License
@@ -429,6 +391,38 @@ THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
 OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
 ~~~~
 
+### golang.org/x/term v0.48.0
+
+~~~~
+Copyright 2009 The Go Authors.
+
+Redistribution and use in source and binary forms, with or without
+modification, are permitted provided that the following conditions are
+met:
+
+   * Redistributions of source code must retain the above copyright
+notice, this list of conditions and the following disclaimer.
+   * Redistributions in binary form must reproduce the above
+copyright notice, this list of conditions and the following disclaimer
+in the documentation and/or other materials provided with the
+distribution.
+   * Neither the name of Google LLC nor the names of its
+contributors may be used to endorse or promote products derived from
+this software without specific prior written permission.
+
+THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
+"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
+LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
+A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
+OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
+SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
+LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
+DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
+THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
+(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
+OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
+~~~~
+
 ### golang.org/x/text v0.44.0
 
 ~~~~
@@ -461,6 +455,32 @@ THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
 OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
 ~~~~
 
+### @wailsio/runtime 3.1.0
+
+~~~~
+MIT License
+
+Copyright (c) 2018-Present Lea Anthony
+
+Permission is hereby granted, free of charge, to any person obtaining a copy
+of this software and associated documentation files (the "Software"), to deal
+in the Software without restriction, including without limitation the rights
+to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
+copies of the Software, and to permit persons to whom the Software is
+furnished to do so, subject to the following conditions:
+
+The above copyright notice and this permission notice shall be included in all
+copies or substantial portions of the Software.
+
+THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
+IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
+FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
+AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
+LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
+OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
+SOFTWARE.
+~~~~
+
 ### @xterm/addon-fit 0.11.0
 
 ~~~~
diff --git a/cli-manager-cr/frontend/src/ipc/backend.ts b/cli-manager-cr/frontend/src/ipc/backend.ts
index d9e25991dd43fc7680451c62ce4da02d5b9fd316..a4d3ca6b6830a1eed8795d04461f2c06f039075f 100644
--- a/cli-manager-cr/frontend/src/ipc/backend.ts
+++ b/cli-manager-cr/frontend/src/ipc/backend.ts
@@ -1,7 +1,8 @@
 // 프런트↔백엔드 어댑터. 근거: spec/ipc.md §1, §4.
-// 백엔드는 Wails 가 노출하는 전역 객체로 호출한다. 전역 객체의 정확한 이름과 이벤트 구독 함수는
-// 명세에 없으므로(spec/QUESTIONS.md Q1) 아래 실제 어댑터는 Wails v2 관례(window.go.main.App, window.runtime)를 가정한다.
-// 해당 전역이 없으면 가짜 백엔드(fakeBackend.ts)를 쓴다(개발 서버·테스트).
+// 백엔드는 Wails v3 런타임(@wailsio/runtime)으로 부른다(D182): 메서드는 이름(`main.App.Invoke` 등)으로 부르고,
+// 이벤트는 Events.On 으로 받는다. 백엔드는 이벤트 값들을 언제나 배열 하나로 실어 보내므로(main.go Emitter)
+// 여기서 펼쳐 콜백 인자로 준다 — 화면 코드는 v2 때와 같은 (…args) 모양으로 받는다.
+// Wails 가 넣는 전역(window._wails.invoke)이 없으면 가짜 백엔드(fakeBackend.ts)를 쓴다(개발 서버·테스트).
 
 import { t } from '../i18n';
 import { createInputQueue } from './inputQueue';
@@ -17,7 +18,11 @@ export type EventName =
   | 'store.changed'
   | 'toast'
   | 'sync.status'
-  | 'update.available';
+  | 'update.available'
+  | 'monitor.state'
+  | 'monitor.sample'
+  | 'monitor.window'
+  | 'monitor.dock';
 
 export type EventHandler = (...args: any[]) => void;
 
@@ -48,11 +53,36 @@ interface WailsRuntime {
 
 declare global {
   interface Window {
-    go?: { main?: { App?: WailsAppBinding } };
-    runtime?: WailsRuntime;
+    /** Wails v3 가 창마다 넣는 전역. invoke 가 있으면 실제 앱 안이다. */
+    _wails?: { invoke?: unknown };
   }
 }
 
+/** 백엔드 Go 메서드의 이름(Wails v3 바인딩: 패키지.타입.메서드). */
+const APP_METHOD = (name: keyof WailsAppBinding) => `main.App.${name}`;
+
+/** 이벤트 값(배열 하나)을 콜백 인자로 펼친다. 배열이 아니면(다른 출처) 그 값 하나로. */
+export function eventArgs(data: unknown): unknown[] {
+  if (Array.isArray(data)) return data;
+  return data === undefined || data === null ? [] : [data];
+}
+
+/** @wailsio/runtime 을 v2 모양의 바인딩·런타임으로 감싼다. 런타임은 실제 앱 안에서만 불러온다(가짜 백엔드·시험에서는 안 씀). */
+async function loadWailsV3(): Promise<{ app: WailsAppBinding; runtime: WailsRuntime }> {
+  const { Call, Events } = await import('@wailsio/runtime');
+  const call = (name: keyof WailsAppBinding, ...args: unknown[]) => Call.ByName(APP_METHOD(name), ...args) as Promise<any>;
+  const app: WailsAppBinding = {
+    Invoke: (channel, argsJson) => call('Invoke', channel, argsJson),
+    TermInput: (sessionId, text) => call('TermInput', sessionId, text),
+    TermResize: (sessionId, cols, rows) => void call('TermResize', sessionId, cols, rows).catch(() => undefined),
+    Reply: (requestId, valueJson) => void call('Reply', requestId, valueJson).catch(() => undefined),
+  };
+  const runtime: WailsRuntime = {
+    EventsOn: (event, cb) => Events.On(event, (ev: { data: unknown }) => cb(...eventArgs(ev.data))),
+  };
+  return { app, runtime };
+}
+
 function errorMessage(e: unknown): string {
   if (typeof e === 'string') return e;
   if (e && typeof e === 'object' && 'message' in e) return String((e as { message: unknown }).message);
@@ -96,7 +126,7 @@ export function setBackend(b: Backend | null): void {
 }
 
 export function isRealBackend(): boolean {
-  return typeof window !== 'undefined' && !!window.go?.main?.App;
+  return typeof window !== 'undefined' && !!window._wails?.invoke;
 }
 
 /**
@@ -110,7 +140,8 @@ export function initBackend(): Promise<void> {
   if (!initPromise) {
     initPromise = (async () => {
       if (isRealBackend()) {
-        current = createWailsBackend(window.go!.main!.App!, window.runtime);
+        const { app, runtime } = await loadWailsV3();
+        current = createWailsBackend(app, runtime);
         return;
       }
       const { createFakeBackend } = await import('./fakeBackend');
diff --git a/cli-manager-cr/frontend/src/ipc/backend.v3.test.ts b/cli-manager-cr/frontend/src/ipc/backend.v3.test.ts
new file mode 100644
index 0000000000000000000000000000000000000000..06ba2d64fe88390bd174bb6250e9a9be07f0d183
--- /dev/null
+++ b/cli-manager-cr/frontend/src/ipc/backend.v3.test.ts
@@ -0,0 +1,38 @@
+// Wails v3 어댑터(D182): 백엔드는 이벤트 값들을 배열 하나로 보내고, 어댑터가 펼쳐 콜백 인자로 준다.
+import { describe, expect, it, vi } from 'vitest';
+import { createWailsBackend, eventArgs, isRealBackend } from './backend';
+
+describe('eventArgs', () => {
+  it('배열이면 펼치고, 값 하나면 그 값만, 없으면 빈 인자', () => {
+    expect(eventArgs(['s1', 'data'])).toEqual(['s1', 'data']);
+    expect(eventArgs([{ id: 's1' }])).toEqual([{ id: 's1' }]);
+    expect(eventArgs([])).toEqual([]);
+    expect(eventArgs({ kind: 'ok' })).toEqual([{ kind: 'ok' }]);
+    expect(eventArgs(null)).toEqual([]);
+    expect(eventArgs(undefined)).toEqual([]);
+  });
+});
+
+describe('createWailsBackend', () => {
+  it('Invoke 의 JSON 을 풀고, 이벤트 콜백에 펼친 인자를 준다', async () => {
+    const app = {
+      Invoke: vi.fn(async () => '{"ok":true}'),
+      TermInput: vi.fn(async () => undefined),
+      TermResize: vi.fn(),
+      Reply: vi.fn(),
+    };
+    let fire: ((...a: unknown[]) => void) | undefined;
+    const runtime = { EventsOn: vi.fn((_e: string, cb: (...a: unknown[]) => void) => { fire = cb; return () => undefined; }) };
+    const b = createWailsBackend(app, runtime);
+    expect(await b.invoke('store.get', [1])).toEqual({ ok: true });
+    expect(app.Invoke).toHaveBeenCalledWith('store.get', '[1]');
+    const seen: unknown[][] = [];
+    b.on('session.data', (...a) => seen.push(a));
+    fire?.(...eventArgs(['s1', 'hello']));
+    expect(seen).toEqual([['s1', 'hello']]);
+  });
+
+  it('Wails 전역(window._wails.invoke)이 없으면 실제 백엔드가 아니다', () => {
+    expect(isRealBackend()).toBe(false);
+  });
+});
diff --git a/cli-manager-cr/frontend/src/ipc/contract/store.get.afterNullPatch.json b/cli-manager-cr/frontend/src/ipc/contract/store.get.afterNullPatch.json
index 2accc1ba7e61b4b9c5a3150a3ec39c319f50d27c..fbc58e9bf27ad826c1bfe6497da526b9ffc0f089 100644
--- a/cli-manager-cr/frontend/src/ipc/contract/store.get.afterNullPatch.json
+++ b/cli-manager-cr/frontend/src/ipc/contract/store.get.afterNullPatch.json
@@ -35,6 +35,7 @@
     "licenseKey": "",
     "lineHeight": 1.15,
     "maxVerticalSplits": 3,
+    "monitorIntervalSec": 5,
     "osc52Copy": true,
     "recentCollapsed": false,
     "rememberWindow": true,
diff --git a/cli-manager-cr/frontend/src/ipc/contract/store.get.json b/cli-manager-cr/frontend/src/ipc/contract/store.get.json
index 2accc1ba7e61b4b9c5a3150a3ec39c319f50d27c..fbc58e9bf27ad826c1bfe6497da526b9ffc0f089 100644
--- a/cli-manager-cr/frontend/src/ipc/contract/store.get.json
+++ b/cli-manager-cr/frontend/src/ipc/contract/store.get.json
@@ -35,6 +35,7 @@
     "licenseKey": "",
     "lineHeight": 1.15,
     "maxVerticalSplits": 3,
+    "monitorIntervalSec": 5,
     "osc52Copy": true,
     "recentCollapsed": false,
     "rememberWindow": true,
diff --git a/cli-manager-cr/frontend/src/ipc/fakeBackend.ts b/cli-manager-cr/frontend/src/ipc/fakeBackend.ts
index 591d642760e7bd9dec064f90e7b7f90b0c8ade48..f89957daf504fa0b805e402784b97226dc95f2f2 100644
--- a/cli-manager-cr/frontend/src/ipc/fakeBackend.ts
+++ b/cli-manager-cr/frontend/src/ipc/fakeBackend.ts
@@ -114,6 +114,10 @@ export function createFakeBackend(): Backend {
   const lines = new Map<string, string>(); // 세션별 입력 중인 줄(흉내 터미널)
   let seq = 0;
 
+  let monSlots: { slot: number; sessionId: string; title: string; target: string; serverKey: string; state: string }[] = [];
+  const monSamples = new Map<string, { t: number; cpu: number; mem: number }[]>();
+  let monTimer: ReturnType<typeof setInterval> | undefined;
+  let monWindowOpen = false;
   const emit = (event: EventName, ...args: unknown[]) => {
     listeners.get(event)?.forEach((h) => h(...args));
     // 세션 전송량 흉내(D160): 실제 백엔드는 1초마다 묶어 보내지만 가짜는 출력·입력 때마다 곧바로 보낸다.
@@ -276,6 +280,56 @@ export function createFakeBackend(): Backend {
     'session.xmodemCancel': () => undefined,
     'session.ack': () => undefined,
     'session.forwards': () => [],
+    // 서버 모니터링(D183) 흉내: 칸을 넣으면 1초마다 가짜 표본을 monitor.sample 로 보낸다.
+    // 붙은 쪽은 화면 확인 스크립트가 window.__dtFakeDock 으로 정할 수 있다(가짜 백엔드에서만).
+    'monitor.list': () => ({ interval: 5, dock: String((globalThis as Record<string, unknown>).__dtFakeDock ?? ''), slots: monSlots.map((m) => ({ ...m, samples: monSamples.get(m.sessionId) ?? [] })) }),
+    'monitor.add': ([id]) => {
+      const sid = String(id);
+      const s = sessions.get(sid);
+      if (!s) throw new Error('세션이 없습니다');
+      const key = s.hostId ? `host:${s.hostId}` : `target:${s.target.toLowerCase()}`;
+      const have = monSlots.find((m) => m.sessionId === sid || m.serverKey === key);
+      if (have) return { slot: have.slot, already: true, title: have.title };
+      const used = new Set(monSlots.map((m) => m.slot));
+      const slot = [0, 1, 2, 3, 4, 5].find((i) => !used.has(i));
+      if (slot === undefined) return { slot: -1, full: true };
+      monSlots.push({ slot, sessionId: sid, title: s.title, target: s.target, serverKey: key, state: 'running' });
+      monSamples.set(sid, []);
+      emit('monitor.state', monSlots);
+      monWindowOpen = true;
+      emit('monitor.window', { open: true });
+      if (!monTimer) {
+        monTimer = setInterval(() => {
+          for (const m of monSlots) {
+            const sample: { t: number; cpu: number; mem: number; disk?: { mounts: { mount: string; pct: number; sizeKb: number; freeKb: number }[] } } = { t: Date.now(), cpu: Math.round(20 + 60 * Math.random()), mem: Math.round(40 + 20 * Math.random()) };
+            // 디스크 용량 흉내: 칸마다 다른 사용률(보통·주황·빨강을 보이게)
+            if ((monSamples.get(m.sessionId)?.length ?? 0) % 10 === 0) {
+              const top = [58, 84, 93][m.slot % 3];
+              sample.disk = { mounts: [{ mount: m.slot % 3 === 0 ? '/' : '/var', pct: top, sizeKb: 52403200, freeKb: Math.round(52403200 * (1 - top / 100)) }, { mount: '/boot', pct: 39, sizeKb: 1038336, freeKb: 638336 }] };
+            }
+            monSamples.get(m.sessionId)?.push(sample);
+            emit('monitor.sample', m.sessionId, sample);
+          }
+        }, 1000);
+      }
+      return { slot };
+    },
+    'monitor.remove': ([id]) => {
+      monSlots = monSlots.filter((m) => m.sessionId !== String(id));
+      emit('monitor.state', monSlots);
+    },
+    'monitor.window': ([op]) => {
+      if (op === 'open') monWindowOpen = true;
+      if (op === 'close') {
+        monWindowOpen = false;
+        monSlots = [];
+        emit('monitor.state', monSlots);
+      }
+      if (op !== 'status') emit('monitor.window', { open: monWindowOpen });
+      return { open: monWindowOpen, count: monSlots.length };
+    },
+    'monitor.export': () => null,
+    'app.heartbeat': () => undefined,
     // 서버 OS 읽기(D178) 흉내: 지금 창에 명령과 결과를 보이고, 저장된 서버면 서버 항목의 os 에 저장한다.
     'session.readOs': ([id]) => {
       const s = sessions.get(String(id));
diff --git a/cli-manager-cr/frontend/src/ipc/types.ts b/cli-manager-cr/frontend/src/ipc/types.ts
index 00dde0eb62327f6a99b106556dd7699769ee32df..278c3dec17cc15a51abf6349b9fde159bf4db4e0 100644
--- a/cli-manager-cr/frontend/src/ipc/types.ts
+++ b/cli-manager-cr/frontend/src/ipc/types.ts
@@ -210,6 +210,8 @@ export interface Settings {
   licenseKey: string;
   /** 회사 PC 안내를 이미 보였는지. */
   domainNoticeDone: boolean;
+  /** 서버 모니터링 주기(초, 1~60, behavior/monitor.md, D183). */
+  monitorIntervalSec: number;
   [extra: string]: unknown;
 }
 
diff --git a/cli-manager-cr/frontend/src/lib/defaults.ts b/cli-manager-cr/frontend/src/lib/defaults.ts
index 14edb0760fb6a5044e28bad6097e31adcb1c56cc..19d6d7f99a8b1d77945351eb4072cc1ee0fd34f7 100644
--- a/cli-manager-cr/frontend/src/lib/defaults.ts
+++ b/cli-manager-cr/frontend/src/lib/defaults.ts
@@ -67,6 +67,7 @@ export const DEFAULT_SETTINGS: Settings = {
   usageSince: 0,
   licenseKey: '',
   domainNoticeDone: false,
+  monitorIntervalSec: 5,
 };
 
 /** label 은 문구 키(D75) — 그릴 때 t() 로 바꾼다. */
diff --git a/cli-manager-cr/frontend/src/lib/help.test.ts b/cli-manager-cr/frontend/src/lib/help.test.ts
index 1902e5c86354b46d098df25c6a23f16ad731a8f5..5507669aa52f9e65f2c8d04ff52c73dc3075e736 100644
--- a/cli-manager-cr/frontend/src/lib/help.test.ts
+++ b/cli-manager-cr/frontend/src/lib/help.test.ts
@@ -85,8 +85,9 @@ describe('원본 본문과 1.2.0 주제', () => {
   const headings = (list: HelpTopic[], id: string) =>
     byId(list, id).blocks.filter((b): b is Extract<HelpBlock, { kind: 'h' }> => b.kind === 'h').map((b) => b.text);
 
-  it('항목은 30개이고, ssh-keys 는 agent 다음·serial-tools 는 serial 다음이다', () => {
-    expect(kt).toHaveLength(30);
+  it('항목은 31개이고, ssh-keys 는 agent 다음·serial-tools 는 serial 다음·monitor 는 log 다음이다', () => {
+    expect(kt).toHaveLength(31);
+    expect(ids[ids.indexOf('log') + 1]).toBe('monitor');
     expect(ids[ids.indexOf('agent') + 1]).toBe('ssh-keys');
     expect(ids[ids.indexOf('serial') + 1]).toBe('serial-tools');
   });
diff --git a/cli-manager-cr/frontend/src/main.tsx b/cli-manager-cr/frontend/src/main.tsx
index 68466acc68d0c3deb5ff456075628ab406679a87..0e3ab1f0a80e3199f4363bb911883acebc03a4f8 100644
--- a/cli-manager-cr/frontend/src/main.tsx
+++ b/cli-manager-cr/frontend/src/main.tsx
@@ -2,13 +2,17 @@ import { StrictMode } from 'react';
 import { createRoot } from 'react-dom/client';
 import './styles/app.css';
 import { App } from './App';
+import { MonitorApp } from './screens/MonitorWindow';
 import { installHelpCapture } from './lib/helpCapture';
 
 // 도움말 그림 자동 캡처 때만(데모 프로필의 화면 저장소 표시) 화면을 여는 손잡이를 단다. D158.
 installHelpCapture();
 
+// 같은 화면 코드로 두 창을 연다: 본창, 모니터 창(?view=monitor, D183).
+const isMonitor = new URLSearchParams(window.location.search).get('view') === 'monitor';
+
 createRoot(document.getElementById('root')!).render(
   <StrictMode>
-    <App />
+    {isMonitor ? <MonitorApp /> : <App />}
   </StrictMode>,
 );
diff --git a/cli-manager-cr/frontend/src/screens/HelpDialog.test.tsx b/cli-manager-cr/frontend/src/screens/HelpDialog.test.tsx
index 58d1008884ea964784ec01af3a3b26007e7be038..0a5e036a8a469c3e3ccb14cef73a963bb019ff68 100644
--- a/cli-manager-cr/frontend/src/screens/HelpDialog.test.tsx
+++ b/cli-manager-cr/frontend/src/screens/HelpDialog.test.tsx
@@ -54,7 +54,7 @@ describe('도움말 창 — 정렬·질문 카드·그림 (D156~D158)', () => {
     expect(screen.getByRole('button', { name: '가나다순' }).getAttribute('aria-pressed')).toBe('true');
     const sorted = listTitles();
     expect(sorted[0]).toBe('개인용·업무용과 업데이트');
-    expect(sorted.length).toBe(30);
+    expect(sorted.length).toBe(31);
     cleanup();
     render(<HelpDialog />);
     expect(listTitles()).toEqual(sorted);
diff --git a/cli-manager-cr/frontend/src/screens/MonitorWindow.test.tsx b/cli-manager-cr/frontend/src/screens/MonitorWindow.test.tsx
new file mode 100644
index 0000000000000000000000000000000000000000..0e1c422eebf942b909729760caa4b3aad7465a14
--- /dev/null
+++ b/cli-manager-cr/frontend/src/screens/MonitorWindow.test.tsx
@@ -0,0 +1,181 @@
+// 서버 모니터링 (D183, spec/ui/monitor.md): 그래프 계산, 6칸 격자, 와드 아이콘의 꽉 참 알림, 모니터링 중인 창 닫기 확인.
+import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
+import { act, cleanup, fireEvent, render, screen } from '@testing-library/react';
+import { setBackend, type Backend } from '../ipc/backend';
+import { MonitorGrid, lineSegments, nearestSample, timeDomain } from './MonitorWindow';
+import { addMonitor, confirmMonitorClose, diskLevel, useMonitor, type MonitorSample } from '../state/monitor';
+import { useUi } from '../state/ui';
+import { useApp } from '../state/app';
+
+const s = (t: number, cpu: number, mem: number): MonitorSample => ({ t, cpu, mem });
+
+describe('그래프 계산', () => {
+  it('가로 범위는 처음 표본부터 지금까지, 최소 5분·최대 1시간', () => {
+    const now = 10 * 60 * 60 * 1000;
+    expect(timeDomain([s(now - 60_000, 1, 1)], now)).toEqual([now - 5 * 60_000, now]);
+    expect(timeDomain([s(now - 20 * 60_000, 1, 1)], now)).toEqual([now - 20 * 60_000, now]);
+    expect(timeDomain([s(now - 3 * 60 * 60_000, 1, 1)], now)).toEqual([now - 60 * 60_000, now]);
+  });
+  it('값이 없거나(-1) 주기의 2.5배보다 길게 끊기면 선을 끊는다', () => {
+    const list = [s(0, -1, 50), s(5000, 10, 50), s(10000, 20, 50), s(60000, 30, 50), s(65000, 40, 50)];
+    expect(lineSegments(list, 'cpu', 5).map((seg) => seg.map((x) => x.cpu))).toEqual([[10, 20], [30, 40]]);
+    expect(lineSegments(list, 'mem', 5).map((seg) => seg.length)).toEqual([3, 2]);
+  });
+  it('가장 가까운 표본', () => {
+    expect(nearestSample([s(0, 1, 1), s(5000, 2, 2), s(10000, 3, 3)], 6000)?.cpu).toBe(2);
+  });
+});
+
+describe('모니터 창 격자', () => {
+  beforeEach(() => {
+    setBackend({ invoke: vi.fn(async () => undefined) as unknown as Backend['invoke'], termInput: () => undefined, termResize: () => undefined, reply: () => undefined, on: () => () => undefined });
+  });
+  afterEach(() => cleanup());
+  it('6칸 고정 — 쓰는 칸은 서버 이름·지금 값, 나머지는 빈 칸. 마우스를 올리면 시각과 %', () => {
+    const now = Date.now();
+    useMonitor.setState({
+      interval: 5,
+      slots: [{ slot: 1, sessionId: 's1', title: 'web-01', target: 'kai@10.0.0.11:22', state: 'running' }],
+      samples: { s1: [s(now - 5000, -1, 61), s(now, 37, 62)] },
+    });
+    render(<MonitorGrid />);
+    expect(screen.getAllByTestId('mon-slot')).toHaveLength(1);
+    expect(screen.getAllByTestId('mon-slot-empty')).toHaveLength(5);
+    // 비어 있지 않은 칸은 두 번째 자리(slot 1)
+    const cells = document.querySelectorAll('.mon-grid-wrap > div');
+    expect(cells[1].getAttribute('data-testid')).toBe('mon-slot');
+    expect(screen.getByText('web-01')).toBeTruthy();
+    // 지금 값: CPU 는 파랑, 메모리는 초록(그래프 선 색과 같은 클래스)
+    const nowEl = screen.getByTestId('mon-now');
+    expect(nowEl.querySelector('.mon-v.cpu')?.textContent).toBe('CPU 37%');
+    expect(nowEl.querySelector('.mon-v.mem')?.textContent).toBe('메모리 62%');
+    // 그래프는 칸마다 하나, 두 선(CPU·메모리)
+    expect(screen.getAllByTestId('mon-chart')).toHaveLength(1);
+    const svg = screen.getByTestId('mon-chart').querySelector('svg')!;
+    expect(svg.querySelectorAll('polyline.cpu').length).toBeGreaterThan(0);
+    expect(svg.querySelectorAll('polyline.mem').length).toBeGreaterThan(0);
+    // 25% 씩 4칸: 가로줄 3개(25·50·75%)와 눈금 글자
+    expect(svg.querySelectorAll('[data-testid=mon-gridline]')).toHaveLength(3);
+    expect(screen.getByTestId('mon-chart').querySelector('.mon-ticks')?.textContent).toBe('75%50%25%');
+    svg.getBoundingClientRect = () => ({ left: 0, width: 300, top: 0, height: 90, right: 300, bottom: 90, x: 0, y: 0, toJSON: () => ({}) });
+    fireEvent.mouseMove(svg, { clientX: 300 });
+    expect(screen.getByRole('tooltip').textContent).toMatch(/CPU 37% · 메모리 62%/);
+  });
+  it('본창 좌우에 붙으면 6칸을 세로 한 줄로, 위아래에 붙으면 가로 한 줄로 (D184)', () => {
+    const now = Date.now();
+    const slots = [
+      { slot: 3, sessionId: 'b', title: 'db-01', target: '', state: 'running' as const },
+      { slot: 0, sessionId: 'a', title: 'web-01', target: '', state: 'running' as const },
+    ];
+    useMonitor.setState({ interval: 5, slots, samples: { a: [s(now, 10, 20)], b: [s(now, 30, 40)] }, dock: 'right' });
+    const { unmount } = render(<MonitorGrid />);
+    const wrap = document.querySelector('.mon-grid-wrap')!;
+    expect(wrap.getAttribute('data-layout')).toBe('vertical');
+    // 빈 칸도 자리를 지킨다: 0번 web-01, 3번 db-01, 나머지 빈 칸 4개
+    expect(screen.queryAllByTestId('mon-slot-empty')).toHaveLength(4);
+    const cells = [...document.querySelectorAll('.mon-grid-wrap > div')].map((e) => e.querySelector('b')?.textContent ?? '');
+    expect(cells).toEqual(['web-01', '', '', 'db-01', '', '']);
+    unmount();
+    useMonitor.setState({ dock: 'bottom' });
+    render(<MonitorGrid />);
+    expect(document.querySelector('.mon-grid-wrap')!.getAttribute('data-layout')).toBe('horizontal');
+    useMonitor.setState({ dock: '' });
+  });
+});
+
+describe('디스크 용량 (가장 찬 곳 하나)', () => {
+  afterEach(() => cleanup());
+  const mnt = (mount: string, pct: number) => ({ mount, pct, sizeKb: 52428800, freeKb: Math.round(52428800 * (1 - pct / 100)) });
+  it('가장 최근 df 의 첫 마운트만 머리에, 90% 이상 빨강·80% 이상 주황, 툴팁에 전체', () => {
+    const now = Date.now();
+    useMonitor.setState({
+      dock: '',
+      interval: 5,
+      slots: [
+        { slot: 0, sessionId: 'a', title: 'a', target: '', state: 'running' },
+        { slot: 1, sessionId: 'b', title: 'b', target: '', state: 'running' },
+        { slot: 2, sessionId: 'c', title: 'c', target: '', state: 'running' },
+        { slot: 3, sessionId: 'd', title: 'd', target: '', state: 'running' },
+      ],
+      samples: {
+        // 예전 df(/ 99%)보다 나중 df(/var 93%)가 쓰인다 — df 가 없는 표본은 건너뛴다
+        a: [{ ...s(now - 10000, 10, 20), disk: { mounts: [mnt('/', 99)] } }, { ...s(now - 5000, 10, 20), disk: { mounts: [mnt('/var', 93), mnt('/boot', 39)] } }, s(now, 10, 20)],
+        b: [{ ...s(now, 10, 20), disk: { mounts: [mnt('/data', 84)] } }],
+        c: [{ ...s(now, 10, 20), disk: { mounts: [mnt('/', 58)] } }],
+        d: [s(now, 10, 20)],
+      },
+    });
+    render(<MonitorGrid />);
+    const disks = screen.getAllByTestId('mon-disk');
+    expect(disks).toHaveLength(3); // d 는 아직 df 를 못 읽어 없다
+    expect(disks[0].textContent).toBe('/var 93%');
+    expect(disks[0].className).toContain('danger');
+    expect(disks[1].className).toContain('warn');
+    expect(disks[2].className).not.toMatch(/warn|danger/);
+    const tip = disks[0].getAttribute('title')!.split('\n');
+    expect(tip).toHaveLength(3);
+    expect(tip[1]).toContain('/var');
+    expect(tip[1]).toContain('93%');
+    expect(tip[1]).toContain('GB');
+    expect(tip[2]).toContain('/boot');
+  });
+  it('diskLevel 경계', () => {
+    expect(diskLevel(79.9)).toBe('');
+    expect(diskLevel(80)).toBe('warn');
+    expect(diskLevel(90)).toBe('danger');
+  });
+});
+
+describe('칸 테두리 색', () => {
+  afterEach(() => cleanup());
+  it('세션 창 테두리와 같다: 운영이면 빨강, 아니면 세션 색, 없으면 기본', () => {
+    useMonitor.setState({
+      dock: '',
+      interval: 5,
+      slots: [
+        { slot: 0, sessionId: 'p', title: 'prod-01', target: '', state: 'running', env: 'prod', color: '#22c55e' },
+        { slot: 1, sessionId: 'c', title: 'dev-01', target: '', state: 'running', color: '#a855f7' },
+        { slot: 2, sessionId: 'n', title: 'plain', target: '', state: 'running' },
+      ],
+      samples: {},
+    });
+    render(<MonitorGrid />);
+    const cards = screen.getAllByTestId('mon-slot');
+    expect(cards[0].style.borderColor).toBe('var(--danger)');
+    expect(cards[1].style.boxShadow).toContain('rgb(168, 85, 247)'); // #a855f7
+    expect(cards[2].getAttribute('style')).toBeNull();
+  });
+});
+
+describe('본창 동작', () => {
+  let invoke: ReturnType<typeof vi.fn>;
+  beforeEach(() => {
+    invoke = vi.fn(async () => undefined);
+    setBackend({ invoke: invoke as unknown as Backend['invoke'], termInput: () => undefined, termResize: () => undefined, reply: () => undefined, on: () => () => undefined });
+    useApp.setState({ pushToast: () => undefined } as never);
+  });
+  it('와드 아이콘: 넣으면 알림 없음, 6개가 차 있으면·이미 모니터링 중이면 알림 창 (판정은 백엔드)', async () => {
+    const confirm = vi.fn(async () => true);
+    useUi.setState({ confirm } as never);
+    invoke.mockResolvedValueOnce({ slot: 0 });
+    await act(async () => addMonitor('new'));
+    expect(invoke).toHaveBeenCalledWith('monitor.add', ['new']);
+    expect(confirm).not.toHaveBeenCalled();
+    invoke.mockResolvedValueOnce({ slot: -1, full: true });
+    await act(async () => addMonitor('seventh'));
+    expect(confirm).toHaveBeenLastCalledWith(expect.objectContaining({ noCancel: true, body: expect.stringContaining('6') }));
+    // 서버 하나에 모니터링은 하나: 같은 서버의 다른 창에서 누르면 "이미 모니터링 중"
+    invoke.mockResolvedValueOnce({ slot: 2, already: true, title: 'DC1_MSA01(213)' });
+    await act(async () => addMonitor('other-pane-same-server'));
+    expect(confirm).toHaveBeenLastCalledWith(expect.objectContaining({ noCancel: true, body: expect.stringContaining('DC1_MSA01(213) 서버는 이미 모니터링 중') }));
+  });
+  it('모니터링 중인 세션을 닫을 때만 묻는다', async () => {
+    const confirm = vi.fn(async () => false);
+    useUi.setState({ confirm } as never);
+    useMonitor.setState({ slots: [{ slot: 0, sessionId: 's1', title: 'web-01', target: '', state: 'running' }], samples: {} });
+    expect(await confirmMonitorClose(['s9'])).toBe(true);
+    expect(confirm).not.toHaveBeenCalled();
+    expect(await confirmMonitorClose(['s1', 's9'])).toBe(false);
+    expect(confirm).toHaveBeenCalledWith(expect.objectContaining({ body: expect.stringContaining('web-01') }));
+  });
+});
diff --git a/cli-manager-cr/frontend/src/screens/MonitorWindow.tsx b/cli-manager-cr/frontend/src/screens/MonitorWindow.tsx
new file mode 100644
index 0000000000000000000000000000000000000000..59de74c36b267c2a7fdda54d31520732e2fd39a4
--- /dev/null
+++ b/cli-manager-cr/frontend/src/screens/MonitorWindow.tsx
@@ -0,0 +1,228 @@
+// 모니터 창 (별도 Wails v3 창, `?view=monitor`). 근거: spec/ui/monitor.md (D183).
+// 6칸(3열×2행) 고정. 칸마다 머리(서버 이름·접속 대상·지금 값·Excel·✕)와 CPU·메모리 꺾은선(0~100%).
+// 마우스를 올리면 가장 가까운 표본의 시각과 % 를 툴팁으로 보인다.
+import { useEffect, useMemo, useRef, useState } from 'react';
+import { FileSpreadsheet, X, Activity } from 'lucide-react';
+import { initBackend, getBackend, errorMessage } from '../ipc/backend';
+import { MONITOR_SLOTS, diskLevel, latestDisk, slotBorderColor, subscribeMonitorEvents, useMonitor, type MonitorMount, type MonitorSample, type MonitorSlot } from '../state/monitor';
+import { useLang, isLang, t } from '../i18n';
+import type { Store } from '../ipc/types';
+
+/** 그래프의 가로 범위: 처음 표본부터 지금까지, 최소 5분·최대 1시간. */
+export function timeDomain(samples: MonitorSample[], now: number): [number, number] {
+  const end = Math.max(now, samples.length ? samples[samples.length - 1].t : now);
+  const first = samples.length ? samples[0].t : end;
+  const span = Math.min(60 * 60 * 1000, Math.max(5 * 60 * 1000, end - first));
+  return [end - span, end];
+}
+
+/** 꺾은선 조각들: 값이 없거나(-1) 표본 사이가 주기의 2.5배보다 길면(끊김) 선을 끊는다. */
+export function lineSegments(samples: MonitorSample[], key: 'cpu' | 'mem', intervalSec: number): MonitorSample[][] {
+  const gap = Math.max(2.5 * intervalSec * 1000, 3000);
+  const out: MonitorSample[][] = [];
+  let cur: MonitorSample[] = [];
+  let prevT = -Infinity;
+  for (const s of samples) {
+    if (s[key] < 0 || s.t - prevT > gap) {
+      if (cur.length) out.push(cur);
+      cur = [];
+    }
+    if (s[key] >= 0) cur.push(s);
+    prevT = s.t;
+  }
+  if (cur.length) out.push(cur);
+  return out;
+}
+
+/** x 위치(0~1)에 가장 가까운 표본. */
+export function nearestSample(samples: MonitorSample[], t: number): MonitorSample | undefined {
+  let best: MonitorSample | undefined;
+  for (const s of samples) if (!best || Math.abs(s.t - t) < Math.abs(best.t - t)) best = s;
+  return best;
+}
+
+/** KB → 읽기 쉬운 크기(GB 는 소수 한 자리). */
+const fmtKb = (kb: number) => (kb >= 1024 * 1024 ? `${(kb / 1024 / 1024).toFixed(1)} GB` : `${Math.round(kb / 1024)} MB`);
+
+/** 디스크 툴팁: 모든 마운트 지점의 사용률·남은 용량(사용률 높은 순). */
+export function diskTip(mounts: MonitorMount[]): string {
+  return [t('mon.diskTitle'), ...mounts.map((m) => t('mon.diskRow', { mount: m.mount, pct: Math.round(m.pct), free: fmtKb(m.freeKb), size: fmtKb(m.sizeKb) }))].join('\n');
+}
+
+const fmtPct = (v: number) => (v < 0 ? '–' : `${Math.round(v)}%`);
+const fmtTime = (ms: number) => new Date(ms).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false });
+
+const W = 300;
+const H = 90;
+
+/** 칸 하나의 그래프: CPU(파랑)·메모리(초록) 두 선을 한 그림에 그린다 (D184). */
+function Chart({ samples, interval, now }: { samples: MonitorSample[]; interval: number; now: number }) {
+  const [hover, setHover] = useState<MonitorSample | undefined>();
+  const ref = useRef<SVGSVGElement>(null);
+  const [t0, t1] = timeDomain(samples, now);
+  const x = (tm: number) => ((tm - t0) / (t1 - t0)) * W;
+  const y = (v: number) => H - (v / 100) * H;
+  const cpuSegs = useMemo(() => lineSegments(samples, 'cpu', interval), [samples, interval]);
+  const memSegs = useMemo(() => lineSegments(samples, 'mem', interval), [samples, interval]);
+  const onMove = (e: React.MouseEvent) => {
+    const r = ref.current?.getBoundingClientRect();
+    if (!r || !samples.length) return;
+    const tm = t0 + ((e.clientX - r.left) / r.width) * (t1 - t0);
+    setHover(nearestSample(samples, tm));
+  };
+  const line = (seg: MonitorSample[], kind: 'cpu' | 'mem', i: number) => (
+    <polyline key={`${kind}-${i}`} className={`mon-line ${kind}`} points={seg.map((p) => `${x(p.t).toFixed(1)},${y(p[kind]).toFixed(1)}`).join(' ')} />
+  );
+  return (
+    <div className="mon-chart" data-testid="mon-chart">
+      <svg ref={ref} viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="none" onMouseMove={onMove} onMouseLeave={() => setHover(undefined)} role="img" aria-label={`CPU · ${t('mon.mem')}`}>
+        {/* 25% 씩 4칸 — 눈으로 대략 읽게(D184). 외곽선은 svg 테두리(CSS) */}
+        {[25, 50, 75].map((v) => <line key={v} className="mon-grid" x1={0} x2={W} y1={y(v)} y2={y(v)} data-testid="mon-gridline" />)}
+        {memSegs.map((seg, i) => line(seg, 'mem', i))}
+        {cpuSegs.map((seg, i) => line(seg, 'cpu', i))}
+        {hover && (
+          <>
+            <line className="mon-cursor" x1={x(hover.t)} x2={x(hover.t)} y1={0} y2={H} />
+            {hover.mem >= 0 && <circle className="mon-dot mem" cx={x(hover.t)} cy={y(hover.mem)} r={2.5} />}
+            {hover.cpu >= 0 && <circle className="mon-dot cpu" cx={x(hover.t)} cy={y(hover.cpu)} r={2.5} />}
+          </>
+        )}
+      </svg>
+      {/* 눈금 글자: 줄 왼쪽 끝(그림 비율과 상관없이 글자가 찌그러지지 않게 HTML 로) */}
+      <div className="mon-ticks" aria-hidden="true">
+        {[75, 50, 25].map((v) => (
+          <span key={v} style={{ top: `${100 - v}%` }}>
+            {v}%
+          </span>
+        ))}
+      </div>
+      {hover && (
+        // 오른쪽 절반이면 왼쪽으로 펼쳐 좁은 칸(좌우에 붙인 창)에서도 잘리지 않게 한다
+        <div className="mon-tip" role="tooltip" style={x(hover.t) / W > 0.5 ? { right: `${(1 - x(hover.t) / W) * 100}%` } : { left: `${(x(hover.t) / W) * 100}%` }}>
+          <span>{fmtTime(hover.t)}</span> · <span className="mon-v cpu">CPU {fmtPct(hover.cpu)}</span> · <span className="mon-v mem">{t('mon.mem')} {fmtPct(hover.mem)}</span>
+        </div>
+      )}
+    </div>
+  );
+}
+
+const STATE_TEXT = {
+  waiting: 'mon.stateWaiting',
+  refused: 'mon.stateRefused',
+  unsupported: 'mon.stateUnsupported',
+} as const;
+
+function SlotCard({ slot, samples, interval, now }: { slot: MonitorSlot; samples: MonitorSample[]; interval: number; now: number }) {
+  const last = samples[samples.length - 1];
+  const borderColor = slotBorderColor(slot);
+  const mounts = latestDisk(samples);
+  const [error, setError] = useState('');
+  const exportXlsx = async () => {
+    setError('');
+    try {
+      await getBackend().invoke('monitor.export', [slot.sessionId]);
+    } catch (e) {
+      setError(errorMessage(e));
+    }
+  };
+  return (
+    // 칸 테두리를 그 서버 세션 창의 테두리 색과 같게(운영이면 빨강, 아니면 세션 색). 1px 테두리 + 안쪽 1px 로 세션 창처럼 또렷하게.
+    <div
+      className="mon-slot"
+      data-testid="mon-slot"
+      style={borderColor ? { borderColor, boxShadow: `0 0 0 1px ${borderColor} inset` } : undefined}
+    >
+      <div className="mon-head">
+        <div className="mon-name" title={slot.target}>
+          <b>{slot.title}</b> <span className="faint">{slot.target}</span>
+        </div>
+        {/* 글자색을 그래프 선 색과 맞춘다(CPU 파랑, 메모리 초록, D184) */}
+        <div className="mon-now" data-testid="mon-now">
+          <span className="mon-v cpu">CPU {last ? fmtPct(last.cpu) : '–'}</span>
+          <span className="mon-v mem">{t('mon.mem')} {last ? fmtPct(last.mem) : '–'}</span>
+          {/* 디스크: 가장 많이 찬 마운트 하나만(D186), 위험도는 색 — 90% 이상 빨강, 80% 이상 주황. 나머지는 툴팁 */}
+          {mounts && mounts.length > 0 && (
+            <span className={`mon-v disk ${diskLevel(mounts[0].pct)}`} title={diskTip(mounts)} data-testid="mon-disk">
+              {mounts[0].mount} {Math.round(mounts[0].pct)}%
+            </span>
+          )}
+        </div>
+        <button className="icon-btn small" title={t('mon.export')} aria-label={t('mon.export')} disabled={!samples.length} onClick={() => void exportXlsx()}>
+          <FileSpreadsheet size={13} />
+        </button>
+        <button className="icon-btn small" title={t('mon.remove')} aria-label={t('mon.remove')} onClick={() => void getBackend().invoke('monitor.remove', [slot.sessionId])}>
+          <X size={13} />
+        </button>
+      </div>
+      {slot.state !== 'running' && <div className="mon-state">{t(STATE_TEXT[slot.state])}</div>}
+      {error && <div className="mon-state error">{error}</div>}
+      <Chart samples={samples} interval={interval} now={now} />
+    </div>
+  );
+}
+
+/**
+ * 모니터 창의 본문(시험에서 바로 그린다). 칸 배치는 붙은 쪽에 따라(D184):
+ *   - 떠 있음: 6칸 고정 3열×2행(빈 칸 자리 유지)
+ *   - 본창 좌우에 붙음: 6칸을 한 서버씩 세로 한 줄로(창 높이를 나눠 씀)
+ *   - 본창 위아래에 붙음: 6칸을 한 서버씩 가로 한 줄로(창 폭을 나눠 씀)
+ *   빈 칸도 자리를 지킨다(2026-12-03 사용자 "위 아래로 붙으면 가로 6개가 보이지 않는다").
+ */
+export function MonitorGrid() {
+  const dock = useMonitor((s) => s.dock);
+  const slots = useMonitor((s) => s.slots);
+  const samples = useMonitor((s) => s.samples);
+  const interval = useMonitor((s) => s.interval);
+  const [now, setNow] = useState(() => Date.now());
+  useEffect(() => {
+    const id = window.setInterval(() => setNow(Date.now()), 1000);
+    return () => window.clearInterval(id);
+  }, []);
+  const layout = dock === 'left' || dock === 'right' ? 'vertical' : dock === 'top' || dock === 'bottom' ? 'horizontal' : 'grid';
+  // 언제나 6칸 고정(칸 번호 자리) — 배치만 3×2 / 세로 한 줄 / 가로 한 줄
+  const cells: (MonitorSlot | undefined)[] = Array.from({ length: MONITOR_SLOTS }, (_, i) => slots.find((s) => s.slot === i));
+  return (
+    <div className={`mon-grid-wrap ${layout}`} data-layout={layout} style={layout === 'grid' ? undefined : ({ '--mon-n': String(cells.length) } as React.CSSProperties)}>
+      {cells.map((slot, i) =>
+        slot ? (
+          <SlotCard key={slot.sessionId} slot={slot} samples={samples[slot.sessionId] ?? []} interval={interval} now={now} />
+        ) : (
+          <div key={`empty-${i}`} className="mon-slot empty" data-testid="mon-slot-empty">
+            <Activity size={16} />
+            <span>{t('mon.empty')}</span>
+          </div>
+        ),
+      )}
+    </div>
+  );
+}
+
+/** 모니터 창의 루트: 백엔드·언어·테마를 준비하고 이벤트를 받는다. */
+export function MonitorApp() {
+  const [ready, setReady] = useState(false);
+  useLang((s) => s.lang);
+  useEffect(() => {
+    let off = () => undefined as void;
+    let cancelled = false;
+    (async () => {
+      await initBackend();
+      if (cancelled) return;
+      const store = await getBackend().invoke<Store>('store.get').catch(() => undefined);
+      const lang = store?.settings.language;
+      if (isLang(lang)) useLang.getState().setLang(lang);
+      document.documentElement.dataset.theme = String(store?.settings.theme ?? 'dark');
+      off = subscribeMonitorEvents();
+      setReady(true);
+    })();
+    return () => {
+      cancelled = true;
+      off();
+    };
+  }, []);
+  if (!ready) return null;
+  return (
+    <div className="mon-app">
+      <MonitorGrid />
+    </div>
+  );
+}
diff --git a/cli-manager-cr/frontend/src/screens/Panes.tsx b/cli-manager-cr/frontend/src/screens/Panes.tsx
index a385ddaba88f6dfc5c8ab59caa979d5d5d139016..c4826e6ffd550dd799cacec6ec0ec458efc1282e 100644
--- a/cli-manager-cr/frontend/src/screens/Panes.tsx
+++ b/cli-manager-cr/frontend/src/screens/Panes.tsx
@@ -1,6 +1,6 @@
 // 칸·분할 화면. 근거: spec/ui/panes.md §2, §4(크기 조절), §7(끌어 놓기), spec/ui/tokens.md §3(칸·분할선).
 import { useRef, useState, type DragEvent, type PointerEvent as RPointerEvent, type ReactNode } from 'react';
-import { Link, Rows2, Square, RotateCw, X, Search, ZoomIn, Image as ImageIcon, ArrowLeftRight } from 'lucide-react';
+import { Link, Rows2, Square, RotateCw, X, Search, ZoomIn, Image as ImageIcon, ArrowLeftRight, Activity } from 'lucide-react';
 import type { LayoutNode, PaneNode, SplitNode, Dir } from '../lib/layout';
 import { edgeToSplit, edgeZone, findPane, paneIds, type Edge } from '../lib/layout';
 import { groupOf, useWorkspace, type Tab } from "../state/workspace";
@@ -14,6 +14,7 @@ import { getBackend, errorMessage } from '../ipc/backend';
 import type { MenuItem } from '../state/ui';
 import type { HostOs, SessionInfo } from '../ipc/types';
 import { OS_PROBE_COMMAND, hasOsButton, shownOs } from '../lib/osProbe';
+import { addMonitor, monitorServerKey, useMonitor } from '../state/monitor';
 import { isFileDrag, hoverStart, hoverEnd, dropFiles } from './fileDrag';
 // 이 파일은 t 를 지역 변수 이름으로 쓰므로 번역 함수는 tr 로 가져온다(D75).
 import { relabel, t as tr } from '../i18n';
@@ -146,6 +147,32 @@ export function PaneTraffic({ sessionId, live }: { sessionId: string; live: bool
   );
 }
 
+/**
+ * 창 머리글의 와드(모니터) 아이콘 (ui/monitor.md §1, D183): SSH 창에만. 누르면 이 서버를 모니터 창의 빈 첫 칸에 넣고 창을 띄운다
+ * (모니터 창이 없으면 새로 뜨고 1번 칸). 이미 모니터링 중이면 켜진 모양이고 누르면 모니터 창을 앞으로. 6개가 차면 알림 창.
+ */
+export function PaneMonitorButton({ info }: { info: SessionInfo }) {
+  // 같은 서버를 연 다른 창이 모니터링 중이어도 켜진 모양(서버 하나에 모니터링 하나)
+  const key = monitorServerKey(info);
+  const watched = useMonitor((s) => s.slots.some((x) => x.sessionId === info.id || (!!x.serverKey && x.serverKey === key)));
+  const connected = info.state === 'connected';
+  const title = watched ? tr('mon.paneOn') : connected ? tr('mon.paneAdd') : tr('mon.paneNeedConnect');
+  return (
+    <button
+      className={`icon-btn small pane-mon${watched ? ' on' : ''}`}
+      title={title}
+      aria-label={title}
+      aria-pressed={watched}
+      disabled={!connected && !watched}
+      data-testid="pane-monitor"
+      onMouseDown={(e) => e.stopPropagation()}
+      onClick={() => void addMonitor(info.id)}
+    >
+      <Activity size={12} />
+    </button>
+  );
+}
+
 /**
  * 창 머리글의 서버 OS 버튼 (ui/panes.md §2.8, D178): 대상 주소 옆에 짧은 OS 이름("Rocky 9.8"), 읽은 적이 없으면 "unknown".
  * 누르면 예/아니요 확인 → [읽기]를 고르면 지금 창의 셸에 명령을 입력해 읽는다(별도 SSH 채널을 쓰지 않아 MaxSessions=1 서버도 된다).
@@ -354,6 +381,7 @@ function PaneView({ tab, pane, total }: { tab: Tab; pane: PaneNode; total: numbe
         {linkInput && hasSession && <Link size={12} color="var(--warn)" aria-label={tr('pane.broadcasting')} className="pane-link" />}
         {info && <span className="faint small pane-target">{info.target}</span>}
         {hasOsButton(info) && <PaneOsButton info={info!} />}
+        {info?.protocol === 'ssh' && <PaneMonitorButton info={info} />}
         {forwards.length > 0 && (
           <button
             className={`pane-fwd${fwdFailed ? ' failed' : ''}`}
diff --git a/cli-manager-cr/frontend/src/screens/SettingsAbout.test.tsx b/cli-manager-cr/frontend/src/screens/SettingsAbout.test.tsx
index c8e9ed5b36f49e42da659dce028eb30c5b1274ee..738474fad768726fe48dda871bf31b0f07d2cdce 100644
--- a/cli-manager-cr/frontend/src/screens/SettingsAbout.test.tsx
+++ b/cli-manager-cr/frontend/src/screens/SettingsAbout.test.tsx
@@ -39,7 +39,7 @@ describe('정보 화면 — 참고한 프로젝트 고지 (D63)', () => {
     // 내 코드는 독점 라이선스(D64), 오픈소스 구성 요소 고지가 앱 안에 있다.
     expect(screen.getByText('독점 소프트웨어 · Copyright © 2026 YangHun Lee (kai). All rights reserved.')).toBeTruthy();
     const oss = detailText(container, '오픈소스 라이선스 보기');
-    expect(oss).toContain('github.com/wailsapp/wails/v2');
+    expect(oss).toContain('github.com/wailsapp/wails/v3');
     expect(oss).toContain('@xterm/xterm');
   });
 });
diff --git a/cli-manager-cr/frontend/src/screens/SettingsConnection.tsx b/cli-manager-cr/frontend/src/screens/SettingsConnection.tsx
index 92159895c9dc262d190c8f94e48ad7e9f4717917..d04522a5ceed8c68a66af418ab1cada3e12f1ea7 100644
--- a/cli-manager-cr/frontend/src/screens/SettingsConnection.tsx
+++ b/cli-manager-cr/frontend/src/screens/SettingsConnection.tsx
@@ -1,12 +1,14 @@
 // 설정 4 · 연결. 근거: spec/ui/settings.md §4, spec/behavior/lifecycle.md §3.
 // 세션 로그 항목은 "로그" 구역(SettingsLog.tsx)으로 옮겼다 (D120).
-import { ToggleRow } from '../ui/Controls';
-import { useSetting, Group } from './Settings';
+import { Field, ToggleRow } from '../ui/Controls';
+import { NumberField, useSetting, Group } from './Settings';
+import { saveSettings } from '../state/settings';
 import { t } from '../i18n';
 
 export function SettingsConnection() {
   const [autoReconnect, setAutoReconnect] = useSetting('autoReconnect');
   const [restoreLayout, setRestoreLayout] = useSetting('restoreLayout');
+  const [monitorSec] = useSetting('monitorIntervalSec');
 
   return (
     <Group>
@@ -22,6 +24,17 @@ export function SettingsConnection() {
         checked={restoreLayout}
         onChange={setRestoreLayout}
       />
+      {/* 서버 모니터링 주기 (ui/settings.md §4, D183) */}
+      <Field label={t('mon.intervalLabel')} help={t('mon.intervalHelp')}>
+        <NumberField
+          label={t('mon.intervalLabel')}
+          value={Number(monitorSec) || 5}
+          min={1}
+          max={60}
+          fallback={5}
+          onCommit={(v) => void saveSettings({ monitorIntervalSec: v })}
+        />
+      </Field>
     </Group>
   );
 }
diff --git a/cli-manager-cr/frontend/src/screens/Shell.tsx b/cli-manager-cr/frontend/src/screens/Shell.tsx
index 27024852ebd2fc7d49f8e386c47f1486541acdb5..006e930dd53a161feba577b1411a852fd5e9d6de 100644
--- a/cli-manager-cr/frontend/src/screens/Shell.tsx
+++ b/cli-manager-cr/frontend/src/screens/Shell.tsx
@@ -3,7 +3,7 @@
 import { useEffect, useRef, useState } from 'react';
 import { formatDuration } from "../lib/format";
 import { findPane } from '../lib/layout';
-import { CircleHelp, Code, Link, Lock as LockIcon, LockOpen, PanelLeft, Settings, Unlink } from 'lucide-react';
+import { CircleHelp, Code, Link, Lock as LockIcon, LockOpen, PanelLeft, Settings, Unlink, Activity } from 'lucide-react';
 import { TabBar, TAB_MIME } from './TabBar';
 import { PaneTree } from './Panes';
 import { useWorkspace, isSplit } from '../state/workspace';
@@ -21,6 +21,7 @@ import { toggleRecording, useMacros } from '../state/macros';
 // 이 파일은 t 를 지역 변수 이름으로 쓰므로 번역 함수는 tr 로 가져온다(D75).
 import { relabel, t as tr, type MsgId } from '../i18n';
 import { usageShort, useUsageView } from './LicensePanel';
+import { toggleMonitorWindow, useMonitor } from '../state/monitor';
 
 /** 왼쪽 위 아이콘 묶음: 서버 목록 · 명령 모음 · 일괄 입력 · 설정 (앱 잠그기는 오른쪽 아래 상태 표시줄, D67). 서버 목록이 열려 있으면 가로, 접혀 있으면 세로 막대. */
 export function ToolRow({ vertical }: { vertical: boolean }) {
@@ -29,6 +30,7 @@ export function ToolRow({ vertical }: { vertical: boolean }) {
   const snippetsOpen = useUi((s) => s.snippetsOpen);
   const pushToast = useApp((s) => s.pushToast);
   const linkInput = useUi((s) => s.linkInput);
+  const monitorOpen = useMonitor((s) => s.windowOpen);
   const toggleLink = () => {
     useUi.getState().toggleLinkInput();
     pushToast({ kind: 'info', text: linkInput ? tr('shell.linkOff') : tr('shell.linkOn') });
@@ -73,6 +75,16 @@ export function ToolRow({ vertical }: { vertical: boolean }) {
       <button className="icon-btn" title={tr('settings.title')} aria-label={tr('settings.title')} onClick={() => useUi.getState().openSettings()}>
         <Settings size={16} />
       </button>
+      {/* 서버 모니터링 창 열기/닫기 (ui/monitor.md §1, D183) */}
+      <button
+        className={`icon-btn${monitorOpen ? ' on' : ''}`}
+        title={monitorOpen ? tr('mon.toolCloseTitle') : tr('mon.toolOpenTitle')}
+        aria-label={tr('mon.tool')}
+        aria-pressed={monitorOpen}
+        onClick={() => void toggleMonitorWindow()}
+      >
+        <Activity size={16} />
+      </button>
       {/* 도움말 (ui/help.md §1, D155) */}
       <button className="icon-btn" title={tr('help.title')} aria-label={tr('help.title')} onClick={() => useUi.getState().openHelp()}>
         <CircleHelp size={16} />
diff --git a/cli-manager-cr/frontend/src/state/app.ts b/cli-manager-cr/frontend/src/state/app.ts
index 4b530ad8aac3efb3f83e08ecfc792c67eaca3c9c..54d25ed8b354904f35b877eae7f5d288e70288a1 100644
--- a/cli-manager-cr/frontend/src/state/app.ts
+++ b/cli-manager-cr/frontend/src/state/app.ts
@@ -70,7 +70,17 @@ export const useApp = create<AppState>((set, get) => ({
 
   async boot() {
     try {
-      await Promise.all([get().refreshStore(), get().refreshVault()]);
+      // 창이 막 뜬 순간의 첫 호출이 한 번 실패하는 경우가 있어(Wails v3 실제 앱에서 한 번 관찰, D182) 짧게 다시 시도한다.
+      // 끝내 실패하면 지금처럼 알림을 띄운다.
+      for (let attempt = 0; ; attempt++) {
+        try {
+          await Promise.all([get().refreshStore(), get().refreshVault()]);
+          break;
+        } catch (e) {
+          if (attempt >= 3) throw e;
+          await new Promise((r) => setTimeout(r, 400));
+        }
+      }
     } catch (e) {
       get().pushToast({ kind: 'error', text: errorMessage(e) });
     } finally {
diff --git a/cli-manager-cr/frontend/src/state/monitor.ts b/cli-manager-cr/frontend/src/state/monitor.ts
new file mode 100644
index 0000000000000000000000000000000000000000..6104b269b77bd3ebdec8ae3bfb0964ee928e383a
--- /dev/null
+++ b/cli-manager-cr/frontend/src/state/monitor.ts
@@ -0,0 +1,169 @@
+// 서버 모니터링 상태 (본창·모니터 창 공통). 근거: spec/behavior/monitor.md, spec/ui/monitor.md (D183).
+// 백엔드가 monitor.state(칸 목록)·monitor.sample(표본 하나)·monitor.window(창 열림) 이벤트를 보낸다.
+import { create } from 'zustand';
+import { getBackend, errorMessage } from '../ipc/backend';
+import { useUi } from './ui';
+import { useApp } from './app';
+import { t } from '../i18n';
+
+/** 마운트 지점 하나의 디스크 용량(df -P). */
+export interface MonitorMount {
+  mount: string;
+  pct: number;
+  sizeKb: number;
+  freeKb: number;
+}
+
+/** 표본 하나. 값이 없으면 -1 (CPU 는 첫 표본에 없다). disk 는 df 를 읽은 표본(약 1분마다)에만 있다. */
+export interface MonitorSample {
+  t: number;
+  cpu: number;
+  mem: number;
+  disk?: { mounts: MonitorMount[] };
+}
+
+/** 가장 최근에 읽은 디스크 용량(사용률 높은 순). 없으면 undefined. */
+export function latestDisk(samples: MonitorSample[]): MonitorMount[] | undefined {
+  for (let i = samples.length - 1; i >= 0; i--) if (samples[i].disk) return samples[i].disk!.mounts;
+  return undefined;
+}
+
+/** 디스크 사용률의 위험도: 90% 이상 danger(빨강), 80% 이상 warn(주황), 그 밖 ''. */
+export function diskLevel(pct: number): '' | 'warn' | 'danger' {
+  return pct >= 90 ? 'danger' : pct >= 80 ? 'warn' : '';
+}
+
+export type MonitorSlotState = 'running' | 'waiting' | 'refused' | 'unsupported';
+
+export interface MonitorSlot {
+  slot: number;
+  sessionId: string;
+  title: string;
+  target: string;
+  /** 같은 서버를 가리는 열쇠(저장된 서버 id 또는 접속 대상) — 서버 하나에 모니터링 하나. */
+  serverKey?: string;
+  /** 세션 색(서버·폴더 색)과 환경 — 칸 테두리를 세션 창 테두리와 같게. */
+  color?: string;
+  env?: string;
+  state: MonitorSlotState;
+  error?: string;
+  samples?: MonitorSample[];
+}
+
+/** 같은 서버를 가리는 열쇠(백엔드 monitorServerKey 와 같은 규칙): 저장된 서버면 서버 항목 id, 아니면 접속 대상(소문자). */
+export function monitorServerKey(info: { hostId?: string | null; target: string }): string {
+  return info.hostId ? `host:${info.hostId}` : `target:${info.target.trim().toLowerCase()}`;
+}
+
+/** 칸 테두리 색: 세션 창 테두리와 같은 규칙 — 운영(prod)이면 빨강, 아니면 세션 색, 없으면 기본(undefined). */
+export function slotBorderColor(slot: { color?: string; env?: string }): string | undefined {
+  if (slot.env === 'prod') return 'var(--danger)';
+  return slot.color || undefined;
+}
+
+/** 동시에 모니터링할 수 있는 서버 수. */
+export const MONITOR_SLOTS = 6;
+/** 보관 시간(밀리초). */
+export const MONITOR_KEEP_MS = 60 * 60 * 1000;
+
+/** 모니터 창이 본창에 붙은 쪽(자석, D184). 빈 문자열은 떠 있음. */
+export type MonitorDock = '' | 'left' | 'right' | 'top' | 'bottom';
+
+interface MonitorStore {
+  dock: MonitorDock;
+  slots: MonitorSlot[];
+  samples: Record<string, MonitorSample[]>;
+  interval: number;
+  windowOpen: boolean;
+  setSlots(slots: MonitorSlot[]): void;
+  addSample(sessionId: string, s: MonitorSample): void;
+  load(): Promise<void>;
+}
+
+export const useMonitor = create<MonitorStore>((set) => ({
+  dock: '',
+  slots: [],
+  samples: {},
+  interval: 5,
+  windowOpen: false,
+  setSlots(slots) {
+    set((st) => {
+      const keep: Record<string, MonitorSample[]> = {};
+      for (const s of slots) keep[s.sessionId] = st.samples[s.sessionId] ?? [];
+      return { slots: slots.map(({ samples: _s, ...rest }) => rest), samples: keep };
+    });
+  },
+  addSample(sessionId, s) {
+    set((st) => {
+      if (!st.slots.some((x) => x.sessionId === sessionId)) return st;
+      const cut = s.t - MONITOR_KEEP_MS;
+      const list = [...(st.samples[sessionId] ?? []), s].filter((x) => x.t >= cut);
+      return { samples: { ...st.samples, [sessionId]: list } };
+    });
+  },
+  async load() {
+    const r = await getBackend().invoke<{ interval: number; slots: MonitorSlot[]; dock?: MonitorDock }>('monitor.list');
+    const samples: Record<string, MonitorSample[]> = {};
+    for (const s of r.slots) samples[s.sessionId] = s.samples ?? [];
+    set({ interval: r.interval, slots: r.slots.map(({ samples: _s, ...rest }) => rest), samples, dock: r.dock ?? '' });
+  },
+}));
+
+/** 이벤트 구독. 해제 함수를 돌려준다. */
+export function subscribeMonitorEvents(): () => void {
+  const b = getBackend();
+  const offs = [
+    b.on('monitor.state', (slots: MonitorSlot[]) => useMonitor.getState().setSlots(slots ?? [])),
+    b.on('monitor.sample', (sessionId: string, s: MonitorSample) => useMonitor.getState().addSample(sessionId, s)),
+    b.on('monitor.window', (w: { open: boolean }) => useMonitor.setState({ windowOpen: !!w?.open })),
+    b.on('monitor.dock', (d: { side?: MonitorDock }) => useMonitor.setState({ dock: d?.side ?? '' })),
+  ];
+  void useMonitor.getState().load().catch(() => undefined);
+  void b.invoke<{ open: boolean }>('monitor.window', ['status']).then((r) => useMonitor.setState({ windowOpen: !!r?.open })).catch(() => undefined);
+  return () => offs.forEach((off) => off());
+}
+
+/**
+ * 본창 창 머리글의 와드 아이콘: 세션을 모니터링에 넣고 모니터 창을 띄운다.
+ * 서버 하나에 모니터링은 하나 — 그 서버를 이미 모니터링 중이면(같은 창이든 같은 서버의 다른 창이든) 알림 창(모니터 창은 앞으로).
+ * 6개가 차면 알림 창. 판정은 백엔드가 한다(monitor.add 의 already·full).
+ */
+export async function addMonitor(sessionId: string): Promise<void> {
+  try {
+    const r = await getBackend().invoke<{ slot: number; already?: boolean; full?: boolean; title?: string }>('monitor.add', [sessionId]);
+    if (r?.already) {
+      await useUi.getState().confirm({ title: t('mon.fullTitle'), body: t('mon.already', { name: r.title ?? '' }), noCancel: true });
+    } else if (r?.full) {
+      await useUi.getState().confirm({ title: t('mon.fullTitle'), body: t('mon.full', { max: MONITOR_SLOTS }), noCancel: true });
+    }
+  } catch (e) {
+    useApp.getState().pushToast({ kind: 'error', text: errorMessage(e) });
+  }
+}
+
+/** 본창 위쪽 아이콘: 모니터 창이 없으면 띄우고, 있으면(모니터링이 있으면 물은 뒤) 닫는다. */
+export async function toggleMonitorWindow(): Promise<void> {
+  const b = getBackend();
+  const st = await b.invoke<{ open: boolean; count: number }>('monitor.window', ['status']);
+  if (!st.open) {
+    await b.invoke('monitor.window', ['open']);
+    return;
+  }
+  if (st.count > 0) {
+    const ok = await useUi.getState().confirm({ title: t('mon.closeTitle'), body: t('mon.closeAsk', { count: st.count }), okText: t('mon.closeOk') });
+    if (!ok) return;
+  }
+  await b.invoke('monitor.window', ['close']);
+}
+
+/** 세션(창)을 닫기 전에: 모니터링 중인 세션이 있으면 묻는다. 닫아도 되면 true. */
+export async function confirmMonitorClose(sessionIds: string[]): Promise<boolean> {
+  const watched = useMonitor.getState().slots.filter((s) => sessionIds.includes(s.sessionId));
+  if (watched.length === 0) return true;
+  return useUi.getState().confirm({
+    title: t('mon.sessionCloseTitle'),
+    body: t('mon.sessionCloseAsk', { name: watched.map((s) => s.title).join(', ') }),
+    okText: t('mon.sessionCloseOk'),
+    danger: true,
+  });
+}
diff --git a/cli-manager-cr/frontend/src/state/workspace.ts b/cli-manager-cr/frontend/src/state/workspace.ts
index 81534099768b100ca910e006a206f3fa3883d4e1..49102d360377f100db87a555e460b628cc5c7b12 100644
--- a/cli-manager-cr/frontend/src/state/workspace.ts
+++ b/cli-manager-cr/frontend/src/state/workspace.ts
@@ -10,6 +10,7 @@ import { useApp } from './app';
 import { useTraffic } from './traffic';
 import { relabel, t } from '../i18n';
 import { ackOutput } from '../lib/outputAck';
+import { confirmMonitorClose } from './monitor';
 
 export interface Tab {
   id: string;
@@ -335,6 +336,8 @@ export const useWorkspace = create<WorkspaceState>((set, get) => ({
     const s = get();
     const tab = tabOf(s, tabId);
     if (!tab) return;
+    // 모니터링 중인 세션이 있으면 묻는다 — 닫으면 모니터링도 멈춘다 (D183).
+    if (!force && !(await confirmMonitorClose(sessionsIn(tab.root)))) return;
     for (const sid of sessionsIn(tab.root)) {
       try {
         await getBackend().invoke('session.close', [sid]);
@@ -413,13 +416,13 @@ export const useWorkspace = create<WorkspaceState>((set, get) => ({
   },
 
   async closePane(paneId, force = false) {
-    void force;
     const s = get();
     const tid = tabIdOfPane(s.tabs, paneId);
     if (!tid) return;
     const tab = tabOf(s, tid)!;
     const pane = findPane(tab.root, paneId)!;
     const sid = pane.sessionId;
+    if (sid && !force && !(await confirmMonitorClose([sid]))) return;
     if (sid) {
       try {
         await getBackend().invoke('session.close', [sid]);
diff --git a/cli-manager-cr/frontend/src/styles/app.css b/cli-manager-cr/frontend/src/styles/app.css
index b4035764a87efd4c1a52243c6a720a643e355572..d233c6c29bb148b34619946c68c61bad3e31afcb 100644
--- a/cli-manager-cr/frontend/src/styles/app.css
+++ b/cli-manager-cr/frontend/src/styles/app.css
@@ -420,3 +420,37 @@ button { font: inherit; color: inherit; }
   padding: 5px; border-radius: 8px; background: var(--panel); border: 1px solid var(--border); box-shadow: var(--shadow);
 }
 .find-bar .input { width: 220px; height: 28px; }
+
+/* 서버 모니터링 (ui/monitor.md, D183·D184): 창 머리글 아이콘, 모니터 창의 칸과 꺾은선 */
+.pane-mon.on { color: var(--accent); }
+.mon-app { height: 100vh; display: flex; flex-direction: column; background: var(--bg); color: var(--fg); padding: 6px; box-sizing: border-box; }
+.mon-grid-wrap { flex: 1; min-height: 0; display: grid; gap: 6px; }
+.mon-grid-wrap.grid { grid-template-columns: repeat(3, minmax(0, 1fr)); grid-template-rows: repeat(2, minmax(0, 1fr)); }
+.mon-grid-wrap.vertical { grid-template-columns: minmax(0, 1fr); grid-template-rows: repeat(var(--mon-n), minmax(0, 1fr)); }
+.mon-grid-wrap.horizontal { grid-template-columns: repeat(var(--mon-n), minmax(0, 1fr)); grid-template-rows: minmax(0, 1fr); }
+.mon-slot { border: 1px solid var(--border); border-radius: 8px; background: var(--panel); display: flex; flex-direction: column; min-height: 0; min-width: 0; padding: 5px 7px; gap: 3px; }
+.mon-slot.empty { align-items: center; justify-content: center; color: var(--fg-3); border-style: dashed; font-size: 12px; gap: 6px; text-align: center; }
+.mon-head { display: flex; align-items: center; gap: 6px; font-size: 12px; min-width: 0; flex-wrap: wrap; row-gap: 2px; }
+.mon-name { flex: 1 1 120px; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
+.mon-now { display: flex; gap: 8px; font-variant-numeric: tabular-nums; white-space: nowrap; font-weight: 600; }
+.mon-v.cpu { color: #4f8cff; }
+.mon-v.mem { color: #22c55e; }
+/* 디스크 용량(가장 찬 곳 하나): 보통 글자색, 80% 이상 주황, 90% 이상 빨강 (D186) */
+.mon-v.disk { color: var(--fg-2); }
+.mon-v.disk.warn { color: var(--warn); }
+.mon-v.disk.danger { color: var(--danger); }
+.mon-state { font-size: 11px; color: var(--fg-3); }
+.mon-state.error { color: var(--danger); }
+.mon-chart { position: relative; flex: 1; min-height: 36px; display: flex; flex-direction: column; }
+.mon-chart svg { flex: 1; width: 100%; min-height: 0; background: var(--panel-2); border: 1px solid var(--fg-3); border-radius: 4px; box-sizing: border-box; }
+.mon-grid { stroke: var(--fg-3); stroke-opacity: 0.55; stroke-width: 1; stroke-dasharray: 4 3; vector-effect: non-scaling-stroke; }
+/* 눈금 글자(75·50·25%): 그래프 왼쪽 끝, 줄 바로 위 — 최신 값이 그려지는 오른쪽과 겹치지 않게 */
+.mon-ticks { position: absolute; inset: 0; pointer-events: none; }
+.mon-ticks span { position: absolute; left: 4px; transform: translateY(-100%); font-size: 9px; line-height: 1; color: var(--fg-3); font-variant-numeric: tabular-nums; }
+.mon-line { fill: none; stroke-width: 1.5; vector-effect: non-scaling-stroke; }
+.mon-line.cpu { stroke: #4f8cff; }
+.mon-line.mem { stroke: #22c55e; }
+.mon-dot.cpu { fill: #4f8cff; }
+.mon-dot.mem { fill: #22c55e; }
+.mon-cursor { stroke: var(--fg-3); stroke-width: 1; vector-effect: non-scaling-stroke; stroke-dasharray: 2 2; }
+.mon-tip { position: absolute; top: 4px; background: var(--panel); border: 1px solid var(--border); border-radius: 6px; padding: 3px 6px; font-size: 11px; white-space: nowrap; pointer-events: none; font-variant-numeric: tabular-nums; z-index: 2; }
diff --git a/cli-manager-cr/go.mod b/cli-manager-cr/go.mod
index 0d53783a34ac91d6e94009a93da73d29d3af17f8..6207b9057c0481d7786a3886b667950fdf390281 100644
--- a/cli-manager-cr/go.mod
+++ b/cli-manager-cr/go.mod
@@ -4,7 +4,7 @@ go 1.27.4
 
 require (
 	github.com/pkg/sftp v1.13.13
-	github.com/wailsapp/wails/v2 v2.17.1
+	github.com/wailsapp/wails/v3 v3.1.0
 	go.bug.st/serial v1.8.0
 	golang.org/x/crypto v0.59.0
 	golang.org/x/sys v0.50.0
@@ -13,29 +13,10 @@ require (
 
 require (
 	git.sr.ht/~jackmordaunt/go-toast/v2 v2.0.3 // indirect
-	github.com/bep/debounce v1.2.1 // indirect
-	github.com/gabriel-vasile/mimetype v1.4.16 // indirect
+	github.com/coder/websocket v1.8.14 // indirect
+	github.com/ebitengine/purego v0.11.1 // indirect
 	github.com/go-ole/go-ole v1.3.0 // indirect
 	github.com/godbus/dbus/v5 v5.2.4 // indirect
-	github.com/google/uuid v1.6.0 // indirect
-	github.com/gorilla/websocket v1.5.3 // indirect
-	github.com/jchv/go-winloader v0.0.0-20250406163304-c1995be93bd1 // indirect
 	github.com/kr/fs v0.1.0 // indirect
-	github.com/labstack/echo/v4 v4.16.6 // indirect
-	github.com/labstack/gommon v0.5.0 // indirect
-	github.com/leaanthony/go-ansi-parser v1.6.1 // indirect
-	github.com/leaanthony/gosod v1.0.4 // indirect
-	github.com/leaanthony/slicer v1.6.0 // indirect
-	github.com/leaanthony/u v1.1.1 // indirect
-	github.com/mattn/go-colorable v0.1.16 // indirect
-	github.com/mattn/go-isatty v0.0.24 // indirect
-	github.com/pkg/browser v0.0.0-20240102092130-5ac0b6a4141c // indirect
-	github.com/pkg/errors v0.9.1 // indirect
-	github.com/rivo/uniseg v0.4.7 // indirect
-	github.com/samber/lo v1.53.0 // indirect
-	github.com/tkrajina/go-reflector v0.5.8 // indirect
-	github.com/valyala/bytebufferpool v1.0.0 // indirect
-	github.com/valyala/fasttemplate v1.2.2 // indirect
-	github.com/wailsapp/go-webview2 v1.0.23 // indirect
-	golang.org/x/net v0.63.0 // indirect
+	golang.org/x/term v0.48.0 // indirect
 )
diff --git a/cli-manager-cr/go.sum b/cli-manager-cr/go.sum
index e6dc4207d6b7c6cbacdd2074f0b98d641a8efcff..c75ca4627b7615b8d3b7126edbc80e9f394495fe 100644
--- a/cli-manager-cr/go.sum
+++ b/cli-manager-cr/go.sum
@@ -1,76 +1,29 @@
 git.sr.ht/~jackmordaunt/go-toast/v2 v2.0.3 h1:N3IGoHHp9pb6mj1cbXbuaSXV/UMKwmbKLf53nQmtqMA=
 git.sr.ht/~jackmordaunt/go-toast/v2 v2.0.3/go.mod h1:QtOLZGz8olr4qH2vWK0QH0w0O4T9fEIjMuWpKUsH7nc=
-github.com/bep/debounce v1.2.1 h1:v67fRdBA9UQu2NhLFXrSg0Brw7CexQekrBwDMM8bzeY=
-github.com/bep/debounce v1.2.1/go.mod h1:H8yggRPQKLUhUoqrJC1bO2xNya7vanpDl7xR3ISbCJ0=
+github.com/coder/websocket v1.8.14 h1:9L0p0iKiNOibykf283eHkKUHHrpG7f65OE3BhhO7v9g=
+github.com/coder/websocket v1.8.14/go.mod h1:NX3SzP+inril6yawo5CQXx8+fk145lPDC6pumgx0mVg=
 github.com/davecgh/go-spew v1.1.1 h1:vj9j/u1bqnvCEfJOwUhtlOARqs3+rkHYY13jYWTU97c=
 github.com/davecgh/go-spew v1.1.1/go.mod h1:J7Y8YcW2NihsgmVo/mv3lAwl/skON4iLHjSsI+c5H38=
-github.com/gabriel-vasile/mimetype v1.4.16 h1:5izNFuvA37st1dDRAcA7TtmngBmRgiIPDmTtiEvjx1E=
-github.com/gabriel-vasile/mimetype v1.4.16/go.mod h1:3oFFwxX8kTklZwzIl2aQEDZT0lKY8xH92ST88bAwba4=
+github.com/ebitengine/purego v0.11.1 h1:2zpWRSQNVKN4eKsKO9eM1ILDgWfYMY9GwqRmK6XeQ/0=
+github.com/ebitengine/purego v0.11.1/go.mod h1:DCHPP08djqhNSoTfImcnHYQRZmd0qhakvrozqaEYhGQ=
 github.com/go-ole/go-ole v1.3.0 h1:Dt6ye7+vXGIKZ7Xtk4s6/xVdGDQynvom7xCFEdWr6uE=
 github.com/go-ole/go-ole v1.3.0/go.mod h1:5LS6F96DhAwUc7C+1HLexzMXY1xGRSryjyPPKW6zv78=
 github.com/godbus/dbus/v5 v5.2.4 h1:F2gUCy++NMIxGmo9J+z5le/+ZC8W1OgeR51P4i9ZB/U=
 github.com/godbus/dbus/v5 v5.2.4/go.mod h1:3AAv2+hPq5rdnr5txxxRwiGjPXamgoIHgz9FPBfOp3c=
-github.com/google/uuid v1.6.0 h1:NIvaJDMOsjHA8n1jAhLSgzrAzy1Hgr+hNrb57e+94F0=
-github.com/google/uuid v1.6.0/go.mod h1:TIyPZe4MgqvfeYDBFedMoGGpEw/LqOeaOT+nhxU+yHo=
-github.com/gorilla/websocket v1.5.3 h1:saDtZ6Pbx/0u+bgYQ3q96pZgCzfhKXGPqt7kZ72aNNg=
-github.com/gorilla/websocket v1.5.3/go.mod h1:YR8l580nyteQvAITg2hZ9XVh4b55+EU/adAjf1fMHhE=
-github.com/jchv/go-winloader v0.0.0-20250406163304-c1995be93bd1 h1:njuLRcjAuMKr7kI3D85AXWkw6/+v9PwtV6M6o11sWHQ=
-github.com/jchv/go-winloader v0.0.0-20250406163304-c1995be93bd1/go.mod h1:alcuEEnZsY1WQsagKhZDsoPCRoOijYqhZvPwLG0kzVs=
 github.com/kr/fs v0.1.0 h1:Jskdu9ieNAYnjxsi0LbQp1ulIKZV1LAFgK1tWhpZgl8=
 github.com/kr/fs v0.1.0/go.mod h1:FFnZGqtBN9Gxj7eW1uZ42v5BccTP0vu6NEaFoC2HwRg=
-github.com/labstack/echo/v4 v4.16.6 h1:uEk8Rx5OXXykG3PPaR7UaxZKey+3LFrjoX7acUQFmCw=
-github.com/labstack/echo/v4 v4.16.6/go.mod h1:V/EQaTVHYJH92QhbQe7kFQ4mjgcjxLQQUQtAN87zZdw=
-github.com/labstack/gommon v0.5.0 h1:6VSQ2NOzsnEJ5W6+84E0RbcaDDmgB6NIAzWCczTEe6c=
-github.com/labstack/gommon v0.5.0/go.mod h1:Rzlg7HHy1maLfzBYGg9NZcVuz1sA68HHhLjhcEllYE0=
-github.com/leaanthony/debme v1.2.1 h1:9Tgwf+kjcrbMQ4WnPcEIUcQuIZYqdWftzZkBr+i/oOc=
-github.com/leaanthony/debme v1.2.1/go.mod h1:3V+sCm5tYAgQymvSOfYQ5Xx2JCr+OXiD9Jkw3otUjiA=
-github.com/leaanthony/go-ansi-parser v1.6.1 h1:xd8bzARK3dErqkPFtoF9F3/HgN8UQk0ed1YDKpEz01A=
-github.com/leaanthony/go-ansi-parser v1.6.1/go.mod h1:+vva/2y4alzVmmIEpk9QDhA7vLC5zKDTRwfZGOp3IWU=
-github.com/leaanthony/gosod v1.0.4 h1:YLAbVyd591MRffDgxUOU1NwLhT9T1/YiwjKZpkNFeaI=
-github.com/leaanthony/gosod v1.0.4/go.mod h1:GKuIL0zzPj3O1SdWQOdgURSuhkF+Urizzxh26t9f1cw=
-github.com/leaanthony/slicer v1.6.0 h1:1RFP5uiPJvT93TAHi+ipd3NACobkW53yUiBqZheE/Js=
-github.com/leaanthony/slicer v1.6.0/go.mod h1:o/Iz29g7LN0GqH3aMjWAe90381nyZlDNquK+mtH2Fj8=
-github.com/leaanthony/u v1.1.1 h1:TUFjwDGlNX+WuwVEzDqQwC2lOv0P4uhTQw7CMFdiK7M=
-github.com/leaanthony/u v1.1.1/go.mod h1:9+o6hejoRljvZ3BzdYlVL0JYCwtnAsVuN9pVTQcaRfI=
-github.com/matryer/is v1.4.0/go.mod h1:8I/i5uYgLzgsgEloJE1U6xx5HkBQpAZvepWuujKwMRU=
-github.com/matryer/is v1.4.1 h1:55ehd8zaGABKLXQUe2awZ99BD/PTc2ls+KV/dXphgEQ=
-github.com/matryer/is v1.4.1/go.mod h1:8I/i5uYgLzgsgEloJE1U6xx5HkBQpAZvepWuujKwMRU=
-github.com/mattn/go-colorable v0.1.16 h1:+2YjeAe7xP1OQbZW1jERPWWCDLlNqFNCvjiqGiAt84A=
-github.com/mattn/go-colorable v0.1.16/go.mod h1:6LmQG8QLFO4G5z1gPvYEzlUgJ2wF+stgPZH1UqBm1s8=
-github.com/mattn/go-isatty v0.0.24 h1:tGZZoVgT/KiqK1c8ocVLeDS8BSWMRd47J3Lbz7vsReI=
-github.com/mattn/go-isatty v0.0.24/go.mod h1:nMCL3Zebbrt45jsMDgnfIwz6ydEQApk5oEI3HqDio6A=
-github.com/pkg/browser v0.0.0-20240102092130-5ac0b6a4141c h1:+mdjkGKdHQG3305AYmdv1U2eRNDiU2ErMBj1gwrq8eQ=
-github.com/pkg/browser v0.0.0-20240102092130-5ac0b6a4141c/go.mod h1:7rwL4CYBLnjLxUqIJNnCWiEdr3bn6IUYi15bNlnbCCU=
-github.com/pkg/errors v0.9.1 h1:FEBLx1zS214owpjy7qsBeixbURkuhQAwrK5UwLGTwt4=
-github.com/pkg/errors v0.9.1/go.mod h1:bwawxfHBFNV+L2hUp1rHADufV3IMtnDRdf1r5NINEl0=
 github.com/pkg/sftp v1.13.13 h1:lfbNTnT3zEilT8XxmwBBb5sdqJJBTunll5OVNCZPwrs=
 github.com/pkg/sftp v1.13.13/go.mod h1:uNkH9roSXglNJqM+glJJi+TQXQUm0fXFWqCFmT8hsN0=
 github.com/pmezard/go-difflib v1.0.0 h1:4DBwDE0NGyQoBHbLQYPwSUPoCMWR5BEzIk/f1lZbAQM=
 github.com/pmezard/go-difflib v1.0.0/go.mod h1:iKH77koFhYxTK1pcRnkKkqfTogsbg7gZNVY4sRDYZ/4=
-github.com/rivo/uniseg v0.2.0/go.mod h1:J6wj4VEh+S6ZtnVlnTBMWIodfgj8LQOQFoIToxlJtxc=
-github.com/rivo/uniseg v0.4.7 h1:WUdvkW8uEhrYfLC4ZzdpI2ztxP1I582+49Oc5Mq64VQ=
-github.com/rivo/uniseg v0.4.7/go.mod h1:FN3SvrM+Zdj16jyLfmOkMNblXMcoc8DfTHruCPUcx88=
-github.com/samber/lo v1.53.0 h1:t975lj2py4kJPQ6haz1QMgtId2gtmfktACxIXArw3HM=
-github.com/samber/lo v1.53.0/go.mod h1:4+MXEGsJzbKGaUEQFKBq2xtfuznW9oz/WrgyzMzRoM0=
 github.com/stretchr/testify v1.11.1 h1:7s2iGBzp5EwR7/aIZr8ao5+dra3wiQyKjjFuvgVKu7U=
 github.com/stretchr/testify v1.11.1/go.mod h1:wZwfW3scLgRK+23gO65QZefKpKQRnfz6sD981Nm4B6U=
-github.com/tkrajina/go-reflector v0.5.8 h1:yPADHrwmUbMq4RGEyaOUpz2H90sRsETNVpjzo3DLVQQ=
-github.com/tkrajina/go-reflector v0.5.8/go.mod h1:ECbqLgccecY5kPmPmXg1MrHW585yMcDkVl6IvJe64T4=
-github.com/valyala/bytebufferpool v1.0.0 h1:GqA5TC/0021Y/b9FG4Oi9Mr3q7XYx6KllzawFIhcdPw=
-github.com/valyala/bytebufferpool v1.0.0/go.mod h1:6bBcMArwyJ5K/AmCkWv1jt77kVWyCJ6HpOuEn7z0Csc=
-github.com/valyala/fasttemplate v1.2.2 h1:lxLXG0uE3Qnshl9QyaK6XJxMXlQZELvChBOCmQD0Loo=
-github.com/valyala/fasttemplate v1.2.2/go.mod h1:KHLXt3tVN2HBp8eijSv/kGJopbvo7S+qRAEEKiv+SiQ=
-github.com/wailsapp/go-webview2 v1.0.23 h1:jmv8qhz1lHibCc79bMM/a/FqOnnzOGEisLav+a0b9P0=
-github.com/wailsapp/go-webview2 v1.0.23/go.mod h1:qJmWAmAmaniuKGZPWwne+uor3AHMB5PFhqiK0Bbj8kc=
-github.com/wailsapp/wails/v2 v2.17.1 h1:RyswsftvVwjBcZy/ccfM2FuSeWRH/2WTTJUet4jlKUU=
-github.com/wailsapp/wails/v2 v2.17.1/go.mod h1:oj2ZhYZ3ob7KKOtmYtfm6v5pmacg8IKdA+qY2J1/iWQ=
+github.com/wailsapp/wails/v3 v3.1.0 h1:ld0AXSicXiTTsIvmTq3qNn9FzCP8vIHRSJdkRLgaAo8=
+github.com/wailsapp/wails/v3 v3.1.0/go.mod h1:tzDY3W1jzN3ksSqfGalTt7K3PwnGfIqtl+IgIXlXz0I=
 go.bug.st/serial v1.8.0 h1:ZtnmN8aYXtPlTghwSvDWPHKBHL9TM6oFDa+KpSn4SQE=
 go.bug.st/serial v1.8.0/go.mod h1:d0MmS16Qt9b1m06yoYRNUXhRRTJV5Qg2S5EKqQtnayQ=
 golang.org/x/crypto v0.59.0 h1:xS2jhqYbzNrpvkWP2YTDf4TJwBy3ykR03i8vFDxEc7c=
 golang.org/x/crypto v0.59.0/go.mod h1:veDyUwATGs3c+vN3VfTbzViMGXeTBk3WyhBOkn+F/4U=
-golang.org/x/net v0.63.0 h1:HCoTmNh9EpD1PpK8gBNFY4gcTY4N+KQEO8ylfIKqFJ0=
-golang.org/x/net v0.63.0/go.mod h1:15JLg3IX1bLjHK264EZQEbIpTiR/KVLuo9CTRWd0pig=
-golang.org/x/sys v0.0.0-20200810151505-1b9f1253b3ed/go.mod h1:h1NjWce9XRLGQEsW7wpKNCjG9DtNlClVuFLEZdDNbEs=
 golang.org/x/sys v0.1.0/go.mod h1:oPkhp1MJrh7nUepCBck5+mAzfO9JrbApNNgaTdGDITg=
 golang.org/x/sys v0.50.0 h1:dkKZEFTEKaLr1sjhs0WiKqoi8Jj5nHbS3Njmx1UoMJs=
 golang.org/x/sys v0.50.0/go.mod h1:hNLxWAXmnKAxqDtdwIYC4bM9oQPEecfsnNMuSxOs3og=
diff --git a/cli-manager-cr/instance.go b/cli-manager-cr/instance.go
index 7496e3bb8baa103b10e23d0bb2948a8c00349249..dae6547becd45a54e8feca4303a4033ae22ee3c3 100644
--- a/cli-manager-cr/instance.go
+++ b/cli-manager-cr/instance.go
@@ -5,9 +5,6 @@ import (
 	"encoding/hex"
 	"path/filepath"
 	"strings"
-
-	"github.com/wailsapp/wails/v2/pkg/options"
-	"github.com/wailsapp/wails/v2/pkg/runtime"
 )
 
 // 같은 데이터 폴더로는 DariTerm 을 하나만 실행한다 (spec/behavior/lifecycle.md §1, D174, KI-014).
@@ -17,7 +14,7 @@ import (
 //   - 잠금 id 는 데이터 폴더 경로에서 만든다: 스토어판·설치판·개발 빌드가 같은 폴더를 쓰면 하나만 뜨고,
 //     DARITERM_DATA 로 폴더를 따로 주면 따로 뜬다.
 //   - 두 번째 실행은 데이터를 열기 **전에** 이미 떠 있는 앱에 알리고 끝난다(handOffToRunning, OS 별 파일).
-//   - 첫 앱은 Wails SingleInstanceLock 으로 그 알림을 받아 창을 앞으로 가져온다(bringToFront).
+//   - 첫 앱은 Wails v3 SingleInstance 로 잠금을 잡고 그 알림을 받아 창을 앞으로 가져온다(bringToFront, main.go).
 
 // instanceLockId 는 데이터 폴더의 잠금 id 다. 대소문자·끝 구분자·`.`/`..` 차이는 같은 폴더로 본다(Windows 경로는 대소문자를 가리지 않는다).
 func instanceLockId(szDataDir string) string {
@@ -26,25 +23,17 @@ func instanceLockId(szDataDir string) string {
 	return "dariterm-" + hex.EncodeToString(bSum[:8])
 }
 
-// singleInstanceLock 은 Wails 에 넘길 잠금 설정이다. 두 번째 실행이 오면 이 앱의 창을 앞으로 가져온다.
-func singleInstanceLock(szLockId string, pWin *lifecycleWindow) *options.SingleInstanceLock {
-	return &options.SingleInstanceLock{
-		UniqueId: szLockId,
-		OnSecondInstanceLaunch: func(options.SecondInstanceData) {
-			pWin.bringToFront()
-		},
-	}
-}
-
 // bringToFront 는 최소화돼 있으면 되살리고, 숨겨져 있으면 보이고, 다른 창 뒤에 있으면 앞으로 가져온다.
-// Windows 는 다른 프로세스가 앞으로 가져오기를 막으므로 잠깐 "항상 위"를 켰다 끈다.
+// Windows 는 다른 프로세스가 앞으로 가져오기를 막으므로 잠깐 "항상 위"를 켰다 끈다
+// (두 번째 실행이 넘겨준 권한 AllowSetForegroundWindow 와 함께, instance_windows.go).
 func (pWin *lifecycleWindow) bringToFront() {
-	ctxApp := pWin.context()
-	if ctxApp == nil {
+	pMain := pWin.main()
+	if pMain == nil {
 		return
 	}
-	runtime.WindowUnminimise(ctxApp)
-	runtime.WindowShow(ctxApp)
-	runtime.WindowSetAlwaysOnTop(ctxApp, true)
-	runtime.WindowSetAlwaysOnTop(ctxApp, false)
+	pMain.Restore()
+	pMain.Show()
+	pMain.SetAlwaysOnTop(true)
+	pMain.SetAlwaysOnTop(false)
+	pMain.Focus()
 }
diff --git a/cli-manager-cr/instance_other.go b/cli-manager-cr/instance_other.go
index 7da2948cad72a93ff9e6993ec6dc618b0b6ed46d..7a122ae96629ca3bec4db857574a7edfdf539d08 100644
--- a/cli-manager-cr/instance_other.go
+++ b/cli-manager-cr/instance_other.go
@@ -2,8 +2,8 @@
 
 package main
 
-// handOffToRunning 은 Windows 밖에서는 아무것도 하지 않는다. 대신 wails.Run 의 SingleInstanceLock(Linux 는 D-Bus,
-// macOS 는 Wails 의 방식)이 두 번째 실행을 막고 첫 앱에 알린다 — 데이터를 연 뒤이지만 저장 전에 끝난다.
+// handOffToRunning 은 Windows 밖에서는 아무것도 하지 않는다. 대신 application.New 의 SingleInstance(Linux 는 D-Bus,
+// macOS 는 Wails 의 방식)가 두 번째 실행을 막고 첫 앱에 알린다 — 데이터를 열기 전에 끝난다(main.go 순서).
 func handOffToRunning(szLockId string) bool {
 	return false
 }
diff --git a/cli-manager-cr/instance_windows.go b/cli-manager-cr/instance_windows.go
index 3fd7135a3af5dcbbafef1c0ea373aabf316eee2a..5cc9703f53995ead858c52376192e948753be04a 100644
--- a/cli-manager-cr/instance_windows.go
+++ b/cli-manager-cr/instance_windows.go
@@ -9,13 +9,15 @@ import (
 	"time"
 	"unsafe"
 
-	"github.com/wailsapp/wails/v2/pkg/options"
+	"github.com/wailsapp/wails/v3/pkg/application"
 	"golang.org/x/sys/windows"
 )
 
-// Wails v2 의 단일 실행 잠금과 같은 이름·메시지를 쓴다(wails/v2/internal/frontend/desktop/windows/single_instance.go):
-// 뮤텍스 "wails-app-{id}sim", 메시지 창 클래스 "wails-app-{id}-sic"·이름 "wails-app-{id}-siw",
-// WM_COPYDATA 의 dwData 1542 에 SecondInstanceData JSON(UTF-16).
+// Wails v3 의 단일 실행 잠금과 같은 이름·메시지를 쓴다(wails/v3/pkg/application/single_instance_windows.go, D182):
+// 뮤텍스 "wails-app-{id}-sim", 메시지 창 클래스 "wails-app-{id}-sic"·이름 "wails-app-{id}-siw",
+// WM_COPYDATA 의 dwData 1542 에 SecondInstanceData JSON(UTF-16, 암호화 없음).
+// v3 도 두 번째 실행을 스스로 알리지만 메시지 전용 창을 FindWindow 로 찾아 못 찾고, 앞으로 가져올 권한도 넘기지 않으므로
+// 데이터를 열기 전에 이 코드가 먼저 넘겨준다.
 const (
 	g_ciWmCopyData          = 0x004A
 	g_cuiSingleInstanceData = 1542
@@ -45,7 +47,7 @@ type copyDataStruct struct {
 // 떠 있는 중이므로 true(두 번째로 데이터를 열지 않는다).
 func handOffToRunning(szLockId string) bool {
 	szBase := "wails-app-" + szLockId
-	hMutex, errOpen := windows.OpenMutex(windows.SYNCHRONIZE, false, windows.StringToUTF16Ptr(szBase+"sim"))
+	hMutex, errOpen := windows.OpenMutex(windows.SYNCHRONIZE, false, windows.StringToUTF16Ptr(szBase+"-sim"))
 	if errOpen != nil {
 		return false // 없음(ERROR_FILE_NOT_FOUND) 또는 열 수 없음: 첫 앱으로 뜬다
 	}
@@ -89,8 +91,8 @@ func sendSecondInstance(hWnd uintptr) {
 	if _, _, _ = g_procWindowPid.Call(hWnd, uintptr(unsafe.Pointer(&uiPid))); uiPid != 0 {
 		_, _, _ = g_procAllowFg.Call(uintptr(uiPid))
 	}
-	data := options.SecondInstanceData{Args: os.Args[1:]}
-	data.WorkingDirectory, _ = os.Getwd()
+	data := application.SecondInstanceData{Args: os.Args[1:]}
+	data.WorkingDir, _ = os.Getwd()
 	bJson, errJson := json.Marshal(data)
 	if errJson != nil {
 		return
diff --git a/cli-manager-cr/instance_windows_test.go b/cli-manager-cr/instance_windows_test.go
index cb71699e948040ea9bbbd0bdcf09f2573dd3103d..46ae258272cafb8d271b027f1c4c57a5b393bdfe 100644
--- a/cli-manager-cr/instance_windows_test.go
+++ b/cli-manager-cr/instance_windows_test.go
@@ -18,7 +18,7 @@ func TestHandOffToRunning(t *testing.T) {
 	if handOffToRunning(szId) {
 		t.Fatal("떠 있는 앱이 없으면 false")
 	}
-	hMutex, errCreate := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr("wails-app-"+szId+"sim"))
+	hMutex, errCreate := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr("wails-app-"+szId+"-sim"))
 	if errCreate != nil {
 		t.Fatal(errCreate)
 	}
diff --git a/cli-manager-cr/internal/app/app.go b/cli-manager-cr/internal/app/app.go
index 4473f1c936e6a9f2e5fc18a5d93653cf19b38332..097b5e3207863bea3710eddbcaea4a93d1c65aa5 100644
--- a/cli-manager-cr/internal/app/app.go
+++ b/cli-manager-cr/internal/app/app.go
@@ -32,6 +32,7 @@ type Service struct {
 	pUpdate   *updateState
 	pLock     *lockState
 	pLogClean *logclean.Cleaner
+	pMonitor  *monitorState // 서버 모니터링 (D183)
 }
 
 // G_ciSessionLogKeepDaysDefault 는 설정 sessionLogKeepDays 의 기본값이다 (data/store.md, session.md §6).
@@ -101,6 +102,7 @@ func NewService(szDataDir string, emitter ipc.Emitter) (*Service, error) {
 	pService.startSyncLoop()
 	pService.registerSftp()
 	pService.registerClipboard()
+	pService.registerMonitor()
 	pService.startLogClean()
 	return pService, nil
 }
@@ -130,6 +132,7 @@ func (pService *Service) Router() *ipc.Router {
 
 // Close 는 종료 시 store 를 즉시 저장하고 볼트를 잠근다.
 func (pService *Service) Close() error {
+	pService.stopMonitor()
 	pService.stopSync()
 	pService.stopAutoLock()
 	pService.stopUpdate()
@@ -165,6 +168,7 @@ func (pService *Service) registerStore() {
 		bAnsiBefore := pService.settingBool("sessionLogAnsi", false)
 		errPatch := pService.pStore.Patch(mapPatch)
 		pService.applyLanguage()
+		pService.applyMonitorInterval()
 		if bLogNow := pService.settingBool("sessionLog", false); bLogNow != bLogBefore {
 			// "터미널 출력 기록"을 바꾸면 열려 있는 세션에도 곧바로 적용한다 (session.md §6, D99).
 			pService.pSessions.SetLogging(bLogNow)
diff --git a/cli-manager-cr/internal/app/channels_monitor.go b/cli-manager-cr/internal/app/channels_monitor.go
new file mode 100644
index 0000000000000000000000000000000000000000..537d3122013fe2d29d90315a3ae65528a8756959
--- /dev/null
+++ b/cli-manager-cr/internal/app/channels_monitor.go
@@ -0,0 +1,290 @@
+package app
+
+import (
+	"encoding/json"
+	"errors"
+	"os"
+	"strings"
+	"sync"
+	"time"
+
+	"dariterm/internal/i18n"
+	"dariterm/internal/monitor"
+)
+
+// 서버 모니터링 (spec/behavior/monitor.md, D183): SSH 세션의 CPU·메모리를 별개 채널로 주기적으로 읽어
+// 별도 창(모니터 창)에 최대 6대까지 꺾은선으로 보인다. 창은 main 패키지가 만든다(MonitorHost).
+
+// g_cszSettingMonitorInterval 은 읽는 주기(초, 1~60, 기본 5) 설정 키다.
+const g_cszSettingMonitorInterval = "monitorIntervalSec"
+
+// g_durHeartbeatLimit 는 본창 화면의 "살아 있음" 신호가 이만큼 끊기면 본창 화면이 죽은 것으로 보고 모니터 창을 닫는 시간이다.
+// 본창이 최소화돼 있으면 보지 않는다(최소화된 WebView 는 타이머가 늦어진다). 시험에서 줄인다.
+var g_durHeartbeatLimit = 30 * time.Second
+
+// MonitorHost 는 모니터 창과 파일 저장 대화상자를 다루는 main 패키지 쪽 구현이다 (Wails v3 창).
+type MonitorHost interface {
+	OpenMonitorWindow()        // 없으면 만들고, 있으면 보이고 앞으로
+	CloseMonitorWindow()       // 있으면 닫는다(묻지 않는다)
+	MonitorWindowOpen() bool   // 모니터 창이 떠 있는지
+	MainWindowMinimised() bool // 본창이 최소화돼 있는지(신호 감시를 쉬게)
+	SaveFileAs(szTitle string, szDefaultName string, szFilterName string, szPattern string) (string, bool)
+	DockSide() string // 모니터 창이 본창에 붙은 쪽(left·right·top·bottom), 떠 있으면 "" (D184)
+}
+
+var (
+	g_mtxMonitorHost sync.Mutex
+	g_pMonitorHost   MonitorHost
+)
+
+// SetMonitorHost 는 main.go 가 시작 때 모니터 창 구현을 등록한다.
+func SetMonitorHost(host MonitorHost) {
+	g_mtxMonitorHost.Lock()
+	defer g_mtxMonitorHost.Unlock()
+	g_pMonitorHost = host
+}
+
+func monitorHost() MonitorHost {
+	g_mtxMonitorHost.Lock()
+	defer g_mtxMonitorHost.Unlock()
+	return g_pMonitorHost
+}
+
+// monitorState 는 모니터 관리자와 본창 신호 감시다.
+type monitorState struct {
+	pMgr      *monitor.Manager
+	mtxBeat   sync.Mutex
+	tLastBeat time.Time
+	chStop    chan struct{}
+	onceStop  sync.Once
+}
+
+// Monitor 는 모니터 관리자다 (main 패키지의 창 닫기 확인이 칸 수를 본다).
+func (pService *Service) Monitor() *monitor.Manager {
+	if pService.pMonitor == nil {
+		return nil
+	}
+	return pService.pMonitor.pMgr
+}
+
+// monitorSource 는 세션 id → 모니터가 보는 세션 모습이다. SSH 이고 연결돼 있을 때만 Runner 가 있다.
+func (pService *Service) monitorSource(szSessionId string) (monitor.SessionView, bool) {
+	pSession, errGet := pService.pSessions.Get(szSessionId)
+	if errGet != nil {
+		return monitor.SessionView{}, false
+	}
+	// 끊김(closed)·재접속 중이면 Runner 없이 돌려준다 — 세션이 남아 있는 한 기다린다(세션을 닫으면 Get 이 실패한다).
+	info := pSession.Snapshot()
+	view := monitor.SessionView{M_szTitle: info.M_szTitle, M_szTarget: info.M_szTarget, M_szServerKey: monitorServerKey(info.M_pszHostId, info.M_szTarget),
+		M_szColor: info.M_szColor, M_szEnv: info.M_szEnv}
+	if info.M_szState == "connected" {
+		if runner, bOk := pSession.Transport().(monitor.StreamRunner); bOk {
+			view.Runner = runner
+		}
+	}
+	return view, true
+}
+
+func (pService *Service) registerMonitor() {
+	pState := &monitorState{chStop: make(chan struct{}), tLastBeat: time.Now()}
+	pState.pMgr = monitor.NewManager(pService.settingInt(g_cszSettingMonitorInterval, monitor.G_ciIntervalDefault),
+		pService.monitorSource, func(szEvent string, anyData ...any) { pService.pRouter.Emit(szEvent, anyData...) })
+	pService.pMonitor = pState
+	pRouter := pService.pRouter
+
+	// monitor.list: 모니터 창이 열릴 때 지금 칸들과 1시간치 표본, 주기를 받는다.
+	pRouter.Handle("monitor.list", func(slArgs []json.RawMessage) (any, error) {
+		szDock := ""
+		if host := monitorHost(); host != nil {
+			szDock = host.DockSide()
+		}
+		return map[string]any{"interval": pState.pMgr.Interval(), "slots": pState.pMgr.List(true), "dock": szDock}, nil
+	})
+
+	// monitor.add: 세션을 빈 첫 칸에 넣고 모니터 창을 띄운다. 결과 {slot, already?, full?, title?}:
+	//   - already: 그 서버를 이미 모니터링 중(같은 창이든 같은 서버의 다른 창이든) — 새 칸 없이 창만 앞으로, title 은 그 칸의 서버 이름
+	//   - full: 6칸이 다 참 — 아무것도 하지 않는다
+	// 화면은 already·full 이면 알림 창을 띄운다(오류가 아니라 결과로 돌려준다).
+	pRouter.Handle("monitor.add", func(slArgs []json.RawMessage) (any, error) {
+		szId, errArg := argString(slArgs, 0)
+		if errArg != nil {
+			return nil, errArg
+		}
+		pSession, errGet := pService.pSessions.Get(szId)
+		if errGet != nil {
+			return nil, errGet
+		}
+		if info := pSession.Snapshot(); info.M_szProtocol != "ssh" {
+			return nil, i18n.NewError("be.mon.notSsh")
+		}
+		iSlot, errAdd := pState.pMgr.Add(szId)
+		if errors.Is(errAdd, monitor.ErrFull) {
+			return map[string]any{"slot": -1, "full": true}, nil
+		}
+		if errors.Is(errAdd, monitor.ErrAlready) {
+			szTitle := ""
+			for _, slot := range pState.pMgr.List(false) {
+				if slot.M_iSlot == iSlot {
+					szTitle = slot.M_szTitle
+				}
+			}
+			if host := monitorHost(); host != nil {
+				host.OpenMonitorWindow()
+			}
+			return map[string]any{"slot": iSlot, "already": true, "title": szTitle}, nil
+		}
+		if errAdd != nil {
+			return nil, errAdd
+		}
+		if host := monitorHost(); host != nil {
+			host.OpenMonitorWindow()
+		}
+		return map[string]any{"slot": iSlot}, nil
+	})
+
+	// monitor.remove: 칸 하나를 멈춘다(모니터 창의 칸 ✕).
+	pRouter.Handle("monitor.remove", func(slArgs []json.RawMessage) (any, error) {
+		szId, errArg := argString(slArgs, 0)
+		if errArg != nil {
+			return nil, errArg
+		}
+		pState.pMgr.Remove(szId)
+		return nil, nil
+	})
+
+	// monitor.window: "open" | "close" | "status". close 는 모든 모니터링을 멈추고 창을 닫는다(묻는 것은 화면이 먼저 한다).
+	pRouter.Handle("monitor.window", func(slArgs []json.RawMessage) (any, error) {
+		szOp, errArg := argString(slArgs, 0)
+		if errArg != nil {
+			return nil, errArg
+		}
+		host := monitorHost()
+		if host == nil {
+			return map[string]any{"open": false, "count": pState.pMgr.Count()}, nil
+		}
+		switch szOp {
+		case "open":
+			host.OpenMonitorWindow()
+		case "close":
+			pState.pMgr.RemoveAll()
+			host.CloseMonitorWindow()
+		}
+		return map[string]any{"open": host.MonitorWindowOpen(), "count": pState.pMgr.Count()}, nil
+	})
+
+	// monitor.export: 칸 하나의 표본을 .xlsx 로 저장한다. 저장한 경로, 취소면 null.
+	pRouter.Handle("monitor.export", func(slArgs []json.RawMessage) (any, error) {
+		szId, errArg := argString(slArgs, 0)
+		if errArg != nil {
+			return nil, errArg
+		}
+		slSamples, szTitle, bOk := pState.pMgr.Samples(szId)
+		if !bOk {
+			return nil, monitor.ErrNotFound
+		}
+		host := monitorHost()
+		if host == nil {
+			return nil, errors.New("no window")
+		}
+		szName := safeFileName(szTitle) + "-monitor-" + time.Now().Format("20060102-150405") + ".xlsx"
+		szPath, bSave := host.SaveFileAs(i18n.T("be.mon.exportTitle"), szName, "Excel (*.xlsx)", "*.xlsx")
+		if !bSave {
+			return nil, nil
+		}
+		if !strings.HasSuffix(strings.ToLower(szPath), ".xlsx") {
+			szPath += ".xlsx"
+		}
+		pFile, errCreate := os.Create(szPath)
+		if errCreate != nil {
+			return nil, errCreate
+		}
+		errWrite := monitor.WriteXlsx(pFile, szTitle,
+			[3]string{i18n.T("be.mon.colTime"), i18n.T("be.mon.colCpu"), i18n.T("be.mon.colMem")}, slSamples, time.Local)
+		errClose := pFile.Close()
+		if errWrite != nil {
+			return nil, errWrite
+		}
+		if errClose != nil {
+			return nil, errClose
+		}
+		return szPath, nil
+	})
+
+	// app.heartbeat: 본창 화면이 2초마다 보내는 "살아 있음" 신호 (본창 화면만 죽으면 모니터 창을 닫는다).
+	pRouter.Handle("app.heartbeat", func(slArgs []json.RawMessage) (any, error) {
+		pState.mtxBeat.Lock()
+		pState.tLastBeat = time.Now()
+		pState.mtxBeat.Unlock()
+		return nil, nil
+	})
+	go pService.watchHeartbeat(pState)
+}
+
+// watchHeartbeat 는 모니터 창이 떠 있는 동안 본창 신호를 본다. 끊기면 모니터링을 멈추고 모니터 창을 닫는다.
+func (pService *Service) watchHeartbeat(pState *monitorState) {
+	durLimit := g_durHeartbeatLimit // 시작할 때 값으로 고정한다(시험이 바꾼 값을 다른 서비스가 읽지 않게)
+	ticker := time.NewTicker(durLimit / 6)
+	defer ticker.Stop()
+	for {
+		select {
+		case <-pState.chStop:
+			return
+		case <-ticker.C:
+		}
+		host := monitorHost()
+		if host == nil || !host.MonitorWindowOpen() {
+			continue
+		}
+		if host.MainWindowMinimised() {
+			pState.mtxBeat.Lock()
+			pState.tLastBeat = time.Now() // 되살린 뒤 바로 닫지 않게
+			pState.mtxBeat.Unlock()
+			continue
+		}
+		pState.mtxBeat.Lock()
+		durSilent := time.Since(pState.tLastBeat)
+		pState.mtxBeat.Unlock()
+		if durSilent > durLimit {
+			pState.pMgr.RemoveAll()
+			host.CloseMonitorWindow()
+		}
+	}
+}
+
+// stopMonitor 는 앱을 끝낼 때 모니터링과 감시를 멈춘다.
+func (pService *Service) stopMonitor() {
+	if pService.pMonitor == nil {
+		return
+	}
+	pService.pMonitor.onceStop.Do(func() { close(pService.pMonitor.chStop) })
+	pService.pMonitor.pMgr.RemoveAll()
+}
+
+// applyMonitorInterval 은 설정의 주기를 관리자에 맞춘다(store.patch 뒤).
+func (pService *Service) applyMonitorInterval() {
+	if pService.pMonitor != nil {
+		pService.pMonitor.pMgr.SetInterval(pService.settingInt(g_cszSettingMonitorInterval, monitor.G_ciIntervalDefault))
+	}
+}
+
+// monitorServerKey 는 "같은 서버"를 가리는 열쇠다: 저장된 서버면 서버 항목 id, 아니면 접속 대상(대소문자 무시).
+func monitorServerKey(pszHostId *string, szTarget string) string {
+	if pszHostId != nil && *pszHostId != "" {
+		return "host:" + *pszHostId
+	}
+	return "target:" + strings.ToLower(strings.TrimSpace(szTarget))
+}
+
+// safeFileName 은 파일 이름에 못 쓰는 글자를 바꾼다.
+func safeFileName(sz string) string {
+	sz = strings.Map(func(r rune) rune {
+		if r < 0x20 || strings.ContainsRune(`<>:"/\|?*`, r) {
+			return '_'
+		}
+		return r
+	}, strings.TrimSpace(sz))
+	if sz == "" {
+		return "server"
+	}
+	return sz
+}
diff --git a/cli-manager-cr/internal/app/channels_monitor_test.go b/cli-manager-cr/internal/app/channels_monitor_test.go
new file mode 100644
index 0000000000000000000000000000000000000000..8913a7fe4481555d187ef7b3ea6e7a7cd8bbe245
--- /dev/null
+++ b/cli-manager-cr/internal/app/channels_monitor_test.go
@@ -0,0 +1,118 @@
+package app
+
+import (
+	"strings"
+	"sync"
+	"testing"
+	"time"
+)
+
+// fakeMonitorHost 는 모니터 창 대신 상태만 기록한다.
+type fakeMonitorHost struct {
+	mtxData    sync.Mutex
+	bOpen      bool
+	bMinimised bool
+	iOpens     int
+	iCloses    int
+}
+
+func (pHost *fakeMonitorHost) OpenMonitorWindow() {
+	pHost.mtxData.Lock()
+	defer pHost.mtxData.Unlock()
+	pHost.bOpen = true
+	pHost.iOpens++
+}
+func (pHost *fakeMonitorHost) CloseMonitorWindow() {
+	pHost.mtxData.Lock()
+	defer pHost.mtxData.Unlock()
+	pHost.bOpen = false
+	pHost.iCloses++
+}
+func (pHost *fakeMonitorHost) MonitorWindowOpen() bool {
+	pHost.mtxData.Lock()
+	defer pHost.mtxData.Unlock()
+	return pHost.bOpen
+}
+func (pHost *fakeMonitorHost) MainWindowMinimised() bool {
+	pHost.mtxData.Lock()
+	defer pHost.mtxData.Unlock()
+	return pHost.bMinimised
+}
+func (pHost *fakeMonitorHost) SaveFileAs(string, string, string, string) (string, bool) {
+	return "", false
+}
+func (pHost *fakeMonitorHost) DockSide() string { return "" }
+
+func TestMonitorWindowChannel(t *testing.T) {
+	pHost := &fakeMonitorHost{}
+	SetMonitorHost(pHost)
+	defer SetMonitorHost(nil)
+	pService, errNew := NewService(t.TempDir(), nil)
+	if errNew != nil {
+		t.Fatal(errNew)
+	}
+	defer pService.Close()
+	if szOut, err := pService.Router().Invoke("monitor.window", `["open"]`); err != nil || !strings.Contains(szOut, `"open":true`) {
+		t.Fatalf("open = %s %v", szOut, err)
+	}
+	if szOut, _ := pService.Router().Invoke("monitor.window", `["close"]`); !strings.Contains(szOut, `"open":false`) || pHost.iCloses != 1 {
+		t.Fatalf("close = %s closes=%d", szOut, pHost.iCloses)
+	}
+	if _, err := pService.Router().Invoke("monitor.add", `["no-such-session"]`); err == nil {
+		t.Fatal("unknown session should fail")
+	}
+	if szOut, _ := pService.Router().Invoke("monitor.list", `[]`); !strings.Contains(szOut, `"interval":5`) || !strings.Contains(szOut, `"slots":[]`) {
+		t.Fatalf("list = %s", szOut)
+	}
+	// 설정 주기를 바꾸면 관리자에 반영된다
+	if _, err := pService.Router().Invoke("store.patch", `[{"settings":{"monitorIntervalSec":99}}]`); err != nil {
+		t.Fatal(err)
+	}
+	if iSec := pService.Monitor().Interval(); iSec != 60 {
+		t.Fatalf("interval = %d, want clamped 60", iSec)
+	}
+}
+
+func TestMonitorHeartbeatWatchdog(t *testing.T) {
+	durSaved := g_durHeartbeatLimit
+	g_durHeartbeatLimit = 300 * time.Millisecond
+	defer func() { g_durHeartbeatLimit = durSaved }()
+	pHost := &fakeMonitorHost{}
+	SetMonitorHost(pHost)
+	defer SetMonitorHost(nil)
+	pService, errNew := NewService(t.TempDir(), nil)
+	if errNew != nil {
+		t.Fatal(errNew)
+	}
+	defer pService.Close()
+	_, _ = pService.Router().Invoke("monitor.window", `["open"]`)
+
+	// 신호가 오는 동안은 열려 있다
+	tEnd := time.Now().Add(700 * time.Millisecond)
+	for time.Now().Before(tEnd) {
+		_, _ = pService.Router().Invoke("app.heartbeat", `[]`)
+		time.Sleep(50 * time.Millisecond)
+	}
+	if !pHost.MonitorWindowOpen() {
+		t.Fatal("closed while heartbeats were arriving")
+	}
+	// 최소화돼 있으면 신호가 없어도 닫지 않는다
+	pHost.mtxData.Lock()
+	pHost.bMinimised = true
+	pHost.mtxData.Unlock()
+	time.Sleep(600 * time.Millisecond)
+	if !pHost.MonitorWindowOpen() {
+		t.Fatal("closed while main window was minimised")
+	}
+	// 본창 화면이 멈추면(신호 없음) 모니터 창을 닫는다
+	pHost.mtxData.Lock()
+	pHost.bMinimised = false
+	pHost.mtxData.Unlock()
+	tEnd = time.Now().Add(2 * time.Second)
+	for time.Now().Before(tEnd) && pHost.MonitorWindowOpen() {
+		time.Sleep(20 * time.Millisecond)
+	}
+	if pHost.MonitorWindowOpen() {
+		t.Fatal("monitor window should close when the main window stops sending heartbeats")
+	}
+}
diff --git a/cli-manager-cr/internal/app/channels_session.go b/cli-manager-cr/internal/app/channels_session.go
index 7e22fb99648046d7ee4e32a75e14bada43aa749d..5b24a9df0280d96cc9b2e631e557c701b9d8960d 100644
--- a/cli-manager-cr/internal/app/channels_session.go
+++ b/cli-manager-cr/internal/app/channels_session.go
@@ -153,6 +153,9 @@ func (pService *Service) registerSession() {
 		if errArg != nil {
 			return nil, errArg
 		}
+		if pService.pMonitor != nil {
+			pService.pMonitor.pMgr.Remove(szId) // 세션을 닫으면 그 모니터링도 닫는다 (D183)
+		}
 		pService.pSessions.Close(szId)
 		return nil, nil
 	})
diff --git a/cli-manager-cr/internal/app/ssh_app.go b/cli-manager-cr/internal/app/ssh_app.go
index 171257d8ac10cf8b2eb2d82b231fcf870cdf3b10..b078079a24377045e0734f4fe1fd8c1a4d14203b 100644
--- a/cli-manager-cr/internal/app/ssh_app.go
+++ b/cli-manager-cr/internal/app/ssh_app.go
@@ -40,6 +40,12 @@ func (pSess *sshSession) BackgroundOutput(szCommand string, durTimeout time.Dura
 	return string(bOut), errRun
 }
 
+// StartStream 은 터미널 채널과 별개의 exec 채널로 끝나지 않는 명령을 시작한다 (monitor.StreamRunner, D183).
+// 서버 모니터링에 쓴다 — 메인 창에는 아무것도 입력하지 않는다.
+func (pSess *sshSession) StartStream(szCommand string) (io.Reader, func(), error) {
+	return pSess.conn.StartStream(szCommand)
+}
+
 // Forwards 는 이 연결에 설정한 포트 포워딩과 그 결과, 지금 이어져 있는 연결 수다 (session.ForwardReporter).
 func (pSess *sshSession) Forwards() []session.ForwardInfo {
 	return forwardInfos(pSess.forwards)
diff --git a/cli-manager-cr/internal/monitor/manager.go b/cli-manager-cr/internal/monitor/manager.go
new file mode 100644
index 0000000000000000000000000000000000000000..cbf6c19c7840108949fd3c015895cfc31f4c24f3
--- /dev/null
+++ b/cli-manager-cr/internal/monitor/manager.go
@@ -0,0 +1,419 @@
+package monitor
+
+import (
+	"bufio"
+	"context"
+	"errors"
+	"io"
+	"sync"
+	"time"
+)
+
+// G_ciSlots 는 동시에 모니터링할 수 있는 서버 수다.
+const G_ciSlots = 6
+
+// G_durKeep 는 표본을 보관하는 시간이다.
+const G_durKeep = time.Hour
+
+// g_durRetry 는 연결이 없거나 끊겼을 때 다시 시도하는 간격이다. 시험에서 줄인다.
+var g_durRetry = 2 * time.Second
+
+// 슬롯 상태.
+const (
+	G_cszStateRunning     = "running"     // 읽는 중
+	G_cszStateWaiting     = "waiting"     // 세션이 연결되기를 기다림(끊김·재접속 중)
+	G_cszStateRefused     = "refused"     // 서버가 채널을 더 열지 못하게 함(MaxSessions 1 등) — 다시 시도한다
+	G_cszStateUnsupported = "unsupported" // 읽는 방법이 없는 OS(리눅스·macOS·FreeBSD·Windows 밖) — 멈춘다
+)
+
+// 오류.
+var (
+	ErrFull      = errors.New("monitor: all slots are in use")
+	ErrNotFound  = errors.New("monitor: no such session")
+	ErrNotStream = errors.New("monitor: session cannot open a background channel")
+	// ErrAlready 는 그 서버를 이미 모니터링 중이라는 뜻이다(같은 세션이든, 같은 서버의 다른 창이든). 칸 번호도 함께 돌려준다.
+	ErrAlready = errors.New("monitor: this server is already monitored")
+)
+
+// StreamRunner 는 끝나지 않는 명령을 별개 채널로 시작할 수 있는 연결이다 (SSH).
+type StreamRunner interface {
+	StartStream(szCommand string) (io.Reader, func(), error)
+}
+
+// SessionView 는 모니터가 세션에서 보는 것이다.
+type SessionView struct {
+	M_szTitle  string
+	M_szTarget string
+	// M_szServerKey 는 "같은 서버"를 가리는 열쇠다 — 저장된 서버면 서버 항목 id, 아니면 접속 대상. 서버 하나에 모니터링은 하나만(D183).
+	M_szServerKey string
+	// M_szColor·M_szEnv 는 세션 창 테두리와 같은 색을 칸 테두리에 쓰려고 싣는다(서버 색, 환경 — prod 면 빨강).
+	M_szColor string
+	M_szEnv   string
+	Runner    StreamRunner // 지금 연결이 없으면(끊김·재접속 중) nil
+}
+
+// Source 는 세션 id 로 지금 상태를 돌려준다. 세션이 닫혔으면 false.
+type Source func(szSessionId string) (SessionView, bool)
+
+// SlotInfo 는 monitor.state 이벤트·monitor.list 결과의 슬롯 하나다.
+type SlotInfo struct {
+	M_iSlot       int      `json:"slot"`
+	M_szSessionId string   `json:"sessionId"`
+	M_szTitle     string   `json:"title"`
+	M_szTarget    string   `json:"target"`
+	M_szServerKey string   `json:"serverKey"`
+	M_szColor     string   `json:"color,omitempty"`
+	M_szEnv       string   `json:"env,omitempty"`
+	M_szState     string   `json:"state"`
+	M_szError     string   `json:"error,omitempty"`
+	M_slSamples   []Sample `json:"samples,omitempty"` // monitor.list 에만 싣는다
+}
+
+type entry struct {
+	iSlot       int
+	szSessionId string
+	szTitle     string
+	szTarget    string
+	szServerKey string
+	szColor     string
+	szEnv       string
+	szState     string
+	szError     string
+	slSamples   []Sample
+	fnCancel    context.CancelFunc
+	chDone      chan struct{}
+}
+
+// Manager 는 슬롯 6개와 그 표본을 가진다.
+type Manager struct {
+	mtxData      sync.Mutex
+	arrSlots     [G_ciSlots]*entry
+	iIntervalSec int
+	fnSource     Source
+	fnEmit       func(szEvent string, anyData ...any)
+	fnNow        func() time.Time
+}
+
+// NewManager 는 빈 관리자를 만든다. fnEmit 은 monitor.sample·monitor.state 이벤트를 보낸다.
+func NewManager(iIntervalSec int, fnSource Source, fnEmit func(szEvent string, anyData ...any)) *Manager {
+	return &Manager{iIntervalSec: ClampInterval(iIntervalSec), fnSource: fnSource, fnEmit: fnEmit, fnNow: time.Now}
+}
+
+// Add 는 세션을 비어 있는 첫 칸에 넣고 칸 번호를 돌려준다. 다 차면 ErrFull.
+// 그 서버를 이미 모니터링 중이면(같은 세션이든 같은 서버의 다른 창이든) 그 칸 번호와 ErrAlready — 새 칸을 만들지 않는다.
+// 이 판정은 다 찼는지보다 먼저 한다.
+func (pMgr *Manager) Add(szSessionId string) (int, error) {
+	view, bOk := pMgr.fnSource(szSessionId)
+	if !bOk {
+		return -1, ErrNotFound
+	}
+	pMgr.mtxData.Lock()
+	for _, pEntry := range pMgr.arrSlots {
+		if pEntry != nil && (pEntry.szSessionId == szSessionId || (view.M_szServerKey != "" && pEntry.szServerKey == view.M_szServerKey)) {
+			pMgr.mtxData.Unlock()
+			return pEntry.iSlot, ErrAlready
+		}
+	}
+	iFree := -1
+	for iIdx, pEntry := range pMgr.arrSlots {
+		if pEntry == nil {
+			iFree = iIdx
+			break
+		}
+	}
+	if iFree < 0 {
+		pMgr.mtxData.Unlock()
+		return -1, ErrFull
+	}
+	ctx, fnCancel := context.WithCancel(context.Background())
+	pEntry := &entry{iSlot: iFree, szSessionId: szSessionId, szTitle: view.M_szTitle, szTarget: view.M_szTarget,
+		szServerKey: view.M_szServerKey, szColor: view.M_szColor, szEnv: view.M_szEnv, szState: G_cszStateWaiting, fnCancel: fnCancel, chDone: make(chan struct{})}
+	pMgr.arrSlots[iFree] = pEntry
+	pMgr.mtxData.Unlock()
+	pMgr.emitState()
+	go pMgr.run(ctx, pEntry)
+	return iFree, nil
+}
+
+// Remove 는 세션의 모니터링을 멈추고 칸을 비운다. 없으면 아무것도 하지 않는다.
+func (pMgr *Manager) Remove(szSessionId string) {
+	pMgr.mtxData.Lock()
+	var pFound *entry
+	for iIdx, pEntry := range pMgr.arrSlots {
+		if pEntry != nil && pEntry.szSessionId == szSessionId {
+			pFound = pEntry
+			pMgr.arrSlots[iIdx] = nil
+		}
+	}
+	pMgr.mtxData.Unlock()
+	if pFound == nil {
+		return
+	}
+	pFound.fnCancel()
+	pMgr.emitState()
+}
+
+// RemoveAll 은 모든 모니터링을 멈춘다. 멈춘 수를 돌려준다.
+func (pMgr *Manager) RemoveAll() int {
+	pMgr.mtxData.Lock()
+	var slStop []*entry
+	for iIdx, pEntry := range pMgr.arrSlots {
+		if pEntry != nil {
+			slStop = append(slStop, pEntry)
+			pMgr.arrSlots[iIdx] = nil
+		}
+	}
+	pMgr.mtxData.Unlock()
+	for _, pEntry := range slStop {
+		pEntry.fnCancel()
+	}
+	if len(slStop) > 0 {
+		pMgr.emitState()
+	}
+	return len(slStop)
+}
+
+// Count 는 쓰는 칸 수다.
+func (pMgr *Manager) Count() int {
+	pMgr.mtxData.Lock()
+	defer pMgr.mtxData.Unlock()
+	iCount := 0
+	for _, pEntry := range pMgr.arrSlots {
+		if pEntry != nil {
+			iCount++
+		}
+	}
+	return iCount
+}
+
+// Has 는 세션을 모니터링 중인지다.
+func (pMgr *Manager) Has(szSessionId string) bool {
+	pMgr.mtxData.Lock()
+	defer pMgr.mtxData.Unlock()
+	for _, pEntry := range pMgr.arrSlots {
+		if pEntry != nil && pEntry.szSessionId == szSessionId {
+			return true
+		}
+	}
+	return false
+}
+
+// Interval 은 지금 주기(초)다.
+func (pMgr *Manager) Interval() int {
+	pMgr.mtxData.Lock()
+	defer pMgr.mtxData.Unlock()
+	return pMgr.iIntervalSec
+}
+
+// SetInterval 은 주기를 바꾼다. 바뀌면 읽는 중인 칸을 새 주기로 다시 시작한다(표본은 그대로).
+func (pMgr *Manager) SetInterval(iSec int) {
+	iSec = ClampInterval(iSec)
+	pMgr.mtxData.Lock()
+	if iSec == pMgr.iIntervalSec {
+		pMgr.mtxData.Unlock()
+		return
+	}
+	pMgr.iIntervalSec = iSec
+	var slRestart []*entry
+	for _, pEntry := range pMgr.arrSlots {
+		if pEntry != nil {
+			slRestart = append(slRestart, pEntry)
+		}
+	}
+	pMgr.mtxData.Unlock()
+	for _, pOld := range slRestart {
+		pOld.fnCancel()
+		<-pOld.chDone
+		pMgr.mtxData.Lock()
+		if pMgr.arrSlots[pOld.iSlot] != pOld { // 그 사이에 빠졌다
+			pMgr.mtxData.Unlock()
+			continue
+		}
+		ctx, fnCancel := context.WithCancel(context.Background())
+		pNew := &entry{iSlot: pOld.iSlot, szSessionId: pOld.szSessionId, szTitle: pOld.szTitle, szTarget: pOld.szTarget, szServerKey: pOld.szServerKey, szColor: pOld.szColor, szEnv: pOld.szEnv,
+			szState: G_cszStateWaiting, slSamples: pOld.slSamples, fnCancel: fnCancel, chDone: make(chan struct{})}
+		pMgr.arrSlots[pOld.iSlot] = pNew
+		pMgr.mtxData.Unlock()
+		go pMgr.run(ctx, pNew)
+	}
+	if len(slRestart) > 0 {
+		pMgr.emitState()
+	}
+}
+
+// List 는 칸들과 표본을 돌려준다(빈 칸은 빠진다).
+func (pMgr *Manager) List(bWithSamples bool) []SlotInfo {
+	pMgr.mtxData.Lock()
+	defer pMgr.mtxData.Unlock()
+	slOut := []SlotInfo{}
+	for _, pEntry := range pMgr.arrSlots {
+		if pEntry == nil {
+			continue
+		}
+		info := SlotInfo{M_iSlot: pEntry.iSlot, M_szSessionId: pEntry.szSessionId, M_szTitle: pEntry.szTitle,
+			M_szTarget: pEntry.szTarget, M_szServerKey: pEntry.szServerKey, M_szColor: pEntry.szColor, M_szEnv: pEntry.szEnv,
+			M_szState: pEntry.szState, M_szError: pEntry.szError}
+		if bWithSamples {
+			info.M_slSamples = append([]Sample(nil), pEntry.slSamples...)
+		}
+		slOut = append(slOut, info)
+	}
+	return slOut
+}
+
+// Samples 는 세션의 표본(보관 중인 1시간)과 제목을 돌려준다. 없으면 false.
+func (pMgr *Manager) Samples(szSessionId string) ([]Sample, string, bool) {
+	pMgr.mtxData.Lock()
+	defer pMgr.mtxData.Unlock()
+	for _, pEntry := range pMgr.arrSlots {
+		if pEntry != nil && pEntry.szSessionId == szSessionId {
+			return append([]Sample(nil), pEntry.slSamples...), pEntry.szTitle, true
+		}
+	}
+	return nil, "", false
+}
+
+func (pMgr *Manager) emitState() {
+	if pMgr.fnEmit != nil {
+		pMgr.fnEmit("monitor.state", pMgr.List(false))
+	}
+}
+
+// setState 는 칸이 아직 그 항목이면 상태를 바꾸고 알린다.
+func (pMgr *Manager) setState(pEntry *entry, szState string, szError string) {
+	pMgr.mtxData.Lock()
+	if pMgr.arrSlots[pEntry.iSlot] != pEntry || (pEntry.szState == szState && pEntry.szError == szError) {
+		pMgr.mtxData.Unlock()
+		return
+	}
+	pEntry.szState, pEntry.szError = szState, szError
+	pMgr.mtxData.Unlock()
+	pMgr.emitState()
+}
+
+// addSample 은 표본을 넣고 1시간보다 오래된 것은 버린 뒤 monitor.sample 을 보낸다.
+func (pMgr *Manager) addSample(pEntry *entry, sample Sample) {
+	pMgr.mtxData.Lock()
+	if pMgr.arrSlots[pEntry.iSlot] != pEntry {
+		pMgr.mtxData.Unlock()
+		return
+	}
+	pEntry.slSamples = append(pEntry.slSamples, sample)
+	i64Cut := sample.M_i64At - G_durKeep.Milliseconds()
+	iDrop := 0
+	for iDrop < len(pEntry.slSamples) && pEntry.slSamples[iDrop].M_i64At < i64Cut {
+		iDrop++
+	}
+	if iDrop > 0 {
+		pEntry.slSamples = append([]Sample(nil), pEntry.slSamples[iDrop:]...)
+	}
+	pMgr.mtxData.Unlock()
+	if pMgr.fnEmit != nil {
+		pMgr.fnEmit("monitor.sample", pEntry.szSessionId, sample)
+	}
+}
+
+// run 은 칸 하나의 읽기 반복이다: 연결을 기다려 채널을 열고, 끊기면 다시 연다. 세션이 닫히면 칸을 비운다.
+//
+// 명령(D187): 처음엔 유닉스용 sh 반복문(Command — 그 안에서 uname 으로 OS 를 고른다). 표본이 하나도 없이 끝나면
+// (sh 가 없는 Windows 서버) Windows 용 PowerShell(WindowsCommand)로 바꿔 본다. 한쪽이 표본을 보내면 그 뒤로는 그 명령만 쓰고,
+// 연결이 살아 있는데 두 명령 모두 표본 없이 끝나면 "지원 안 함"으로 멈춘다.
+func (pMgr *Manager) run(ctx context.Context, pEntry *entry) {
+	defer close(pEntry.chDone)
+	bWindows := false // 지금 쓰는 명령이 Windows 용인지
+	bKnown := false   // 이 명령이 표본을 보낸 적이 있는지(그러면 바꾸지 않는다)
+	iEmpty := 0       // 연결이 살아 있는데 표본 없이 끝난 연속 횟수
+	for ctx.Err() == nil {
+		view, bOk := pMgr.fnSource(pEntry.szSessionId)
+		if !bOk {
+			pMgr.Remove(pEntry.szSessionId) // 세션이 닫혔다
+			return
+		}
+		if view.Runner == nil {
+			pMgr.setState(pEntry, G_cszStateWaiting, "")
+			if !sleepCtx(ctx, g_durRetry) {
+				return
+			}
+			continue
+		}
+		szCommand := Command(pMgr.Interval())
+		if bWindows {
+			szCommand = WindowsCommand(pMgr.Interval())
+		}
+		pOut, fnStop, errStart := view.Runner.StartStream(szCommand)
+		if errStart != nil {
+			pMgr.setState(pEntry, G_cszStateRefused, errStart.Error())
+			if !sleepCtx(ctx, 5*g_durRetry) {
+				return
+			}
+			continue
+		}
+		bUnsupported, bAny := pMgr.readStream(ctx, pEntry, pOut, fnStop)
+		if bUnsupported {
+			pMgr.setState(pEntry, G_cszStateUnsupported, "")
+			return
+		}
+		if bAny {
+			bKnown, iEmpty = true, 0
+		} else if !bKnown && ctx.Err() == nil {
+			// 표본 없이 끝났다 — 연결이 끊긴 게 아니면 명령이 그 서버에서 돌지 않은 것이다
+			if viewNow, bOpen := pMgr.fnSource(pEntry.szSessionId); bOpen && viewNow.Runner != nil {
+				iEmpty++
+				if iEmpty >= 2 {
+					pMgr.setState(pEntry, G_cszStateUnsupported, "")
+					return
+				}
+				bWindows = !bWindows
+				continue
+			}
+		}
+		if !sleepCtx(ctx, g_durRetry) {
+			return
+		}
+	}
+}
+
+// readStream 은 채널이 끝나거나 ctx 가 끝날 때까지 표본을 읽는다.
+// bUnsupported: 표본은 왔는데 값이 하나도 없음(읽는 방법이 없는 OS), bAny: 표본("E")이 하나라도 왔음.
+func (pMgr *Manager) readStream(ctx context.Context, pEntry *entry, pOut io.Reader, fnStop func()) (bUnsupported bool, bAny bool) {
+	defer fnStop()
+	chStop := make(chan struct{})
+	defer close(chStop)
+	go func() {
+		select {
+		case <-ctx.Done():
+			fnStop() // Scan 을 끝낸다
+		case <-chStop:
+		}
+	}()
+	pParser := newParser()
+	pScan := bufio.NewScanner(pOut)
+	pScan.Buffer(make([]byte, 4096), 64*1024)
+	bRunning := false
+	for pScan.Scan() {
+		sample, bDone := pParser.feedLine(pScan.Text(), pMgr.fnNow().UnixMilli())
+		if !bDone {
+			continue
+		}
+		if pParser.unsupported() {
+			return true, true
+		}
+		if !bRunning {
+			pMgr.setState(pEntry, G_cszStateRunning, "")
+			bRunning = true
+		}
+		pMgr.addSample(pEntry, sample)
+	}
+	return pParser.unsupported(), pParser.iBlocks > 0
+}
+
+func sleepCtx(ctx context.Context, dur time.Duration) bool {
+	timer := time.NewTimer(dur)
+	defer timer.Stop()
+	select {
+	case <-ctx.Done():
+		return false
+	case <-timer.C:
+		return true
+	}
+}
diff --git a/cli-manager-cr/internal/monitor/monitor_test.go b/cli-manager-cr/internal/monitor/monitor_test.go
new file mode 100644
index 0000000000000000000000000000000000000000..8e94c6dbd5612de0a16f3ee54e08045e0d210038
--- /dev/null
+++ b/cli-manager-cr/internal/monitor/monitor_test.go
@@ -0,0 +1,401 @@
+package monitor
+
+import (
+	"archive/zip"
+	"bytes"
+	"errors"
+	"io"
+	"math"
+	"os"
+	"strings"
+	"sync"
+	"testing"
+	"time"
+)
+
+func TestParseCpuAndPercent(t *testing.T) {
+	prev, bOk := parseCpuLine("cpu  100 0 100 700 100 0 0 0 0 0")
+	if !bOk || prev.u64Total != 1000 || prev.u64Idle != 800 {
+		t.Fatalf("prev = %+v %v", prev, bOk)
+	}
+	cur, _ := parseCpuLine("cpu  200 0 200 1300 100 0 0 0 0 0") // +800 전체, +600 쉼 → 25%
+	if f64, bOk := cpuPercent(prev, cur); !bOk || f64 != 25 {
+		t.Fatalf("cpu%% = %v %v", f64, bOk)
+	}
+	if _, bOk := cpuPercent(cur, cur); bOk {
+		t.Fatal("same sample should not give a value")
+	}
+	if _, bOk := parseCpuLine("cpu0 1 2 3 4"); bOk {
+		t.Fatal("per-core line is not the total")
+	}
+}
+
+func TestMemPercent(t *testing.T) {
+	if f64, _ := memPercent(map[string]uint64{"MemTotal:": 1000, "MemAvailable:": 250}); f64 != 75 {
+		t.Fatalf("mem = %v", f64)
+	}
+	// MemAvailable 이 없는 옛 커널: MemFree+Buffers+Cached
+	if f64, _ := memPercent(map[string]uint64{"MemTotal:": 1000, "MemFree:": 100, "Buffers:": 50, "Cached:": 350}); f64 != 50 {
+		t.Fatalf("old kernel mem = %v", f64)
+	}
+	if _, bOk := memPercent(map[string]uint64{}); bOk {
+		t.Fatal("no MemTotal")
+	}
+}
+
+func TestCommandShape(t *testing.T) {
+	szCmd := Command(0)
+	for _, szWant := range []string{"sh -c '", "/proc/stat", "/proc/meminfo", "sleep 5", "echo E"} {
+		if !strings.Contains(szCmd, szWant) {
+			t.Fatalf("command missing %q: %s", szWant, szCmd)
+		}
+	}
+	if strings.Count(szCmd, "'") != 2 {
+		t.Fatalf("command must have exactly one single-quoted body: %s", szCmd)
+	}
+	if !strings.Contains(Command(99), "sleep 60") || !strings.Contains(Command(1), "sleep 1") {
+		t.Fatal("interval not clamped")
+	}
+}
+
+const g_cszBlock1 = "C cpu  100 0 100 700 100 0 0 0 0 0\nM MemTotal: 1000\nM MemAvailable: 250\nE\n"
+const g_cszBlock2 = "C cpu  200 0 200 1300 100 0 0 0 0 0\nM MemTotal: 1000\nM MemAvailable: 500\nE\n"
+
+func TestParserSamples(t *testing.T) {
+	pParser := newParser()
+	var slGot []Sample
+	for _, szLine := range strings.Split(g_cszBlock1+g_cszBlock2, "\n") {
+		if sample, bDone := pParser.feedLine(szLine, 42); bDone {
+			slGot = append(slGot, sample)
+		}
+	}
+	if len(slGot) != 2 || slGot[0].M_f64Cpu != -1 || slGot[0].M_f64Mem != 75 || slGot[1].M_f64Cpu != 25 || slGot[1].M_f64Mem != 50 {
+		t.Fatalf("samples = %+v", slGot)
+	}
+	pBad := newParser()
+	pBad.feedLine("E", 1)
+	if !pBad.unsupported() {
+		t.Fatal("empty block should mean unsupported")
+	}
+}
+
+// fakeRunner 는 정해 둔 출력을 내고 닫히면 끝나는 스트림이다.
+type fakeRunner struct {
+	mtxData  sync.Mutex
+	szOut    string
+	errStart error
+	iStarts  int
+	slCmds   []string
+	bHold    bool // true 면 출력 뒤 닫힐 때까지 기다린다
+}
+
+func (pRun *fakeRunner) StartStream(szCommand string) (io.Reader, func(), error) {
+	pRun.mtxData.Lock()
+	pRun.iStarts++
+	pRun.slCmds = append(pRun.slCmds, szCommand)
+	pRun.mtxData.Unlock()
+	if pRun.errStart != nil {
+		return nil, nil, pRun.errStart
+	}
+	pReader, pWriter := io.Pipe()
+	chStop := make(chan struct{})
+	var once sync.Once
+	go func() {
+		_, _ = io.WriteString(pWriter, pRun.szOut)
+		if pRun.bHold {
+			<-chStop
+		}
+		_ = pWriter.Close()
+	}()
+	return pReader, func() { once.Do(func() { close(chStop); _ = pReader.Close() }) }, nil
+}
+
+type events struct {
+	mtxData sync.Mutex
+	slNames []string
+	chAny   chan struct{}
+}
+
+func (pEv *events) emit(szEvent string, anyData ...any) {
+	pEv.mtxData.Lock()
+	pEv.slNames = append(pEv.slNames, szEvent)
+	pEv.mtxData.Unlock()
+	select {
+	case pEv.chAny <- struct{}{}:
+	default:
+	}
+}
+
+func waitFor(t *testing.T, fnCond func() bool) {
+	t.Helper()
+	tEnd := time.Now().Add(3 * time.Second)
+	for time.Now().Before(tEnd) {
+		if fnCond() {
+			return
+		}
+		time.Sleep(10 * time.Millisecond)
+	}
+	t.Fatal("timeout")
+}
+
+func TestManagerSlotsAndSamples(t *testing.T) {
+	g_durRetry = 20 * time.Millisecond
+	pRun := &fakeRunner{szOut: g_cszBlock1 + g_cszBlock2, bHold: true}
+	mapOpen := map[string]bool{"s1": true, "s2": true, "s3": true, "s4": true, "s5": true, "s6": true, "s7": true}
+	var mtxOpen sync.Mutex
+	src := func(szId string) (SessionView, bool) {
+		mtxOpen.Lock()
+		defer mtxOpen.Unlock()
+		if !mapOpen[szId] {
+			return SessionView{}, false
+		}
+		return SessionView{M_szTitle: "web-" + szId, M_szTarget: "kai@" + szId, Runner: pRun}, true
+	}
+	pEv := &events{chAny: make(chan struct{}, 1)}
+	pMgr := NewManager(5, src, pEv.emit)
+	defer pMgr.RemoveAll()
+
+	if iSlot, err := pMgr.Add("s1"); err != nil || iSlot != 0 {
+		t.Fatalf("first add = %d %v", iSlot, err)
+	}
+	if iSlot, _ := pMgr.Add("s1"); iSlot != 0 {
+		t.Fatal("same session should keep its slot")
+	}
+	waitFor(t, func() bool { sl, _, _ := pMgr.Samples("s1"); return len(sl) == 2 })
+	slSamples, szTitle, _ := pMgr.Samples("s1")
+	if szTitle != "web-s1" || slSamples[1].M_f64Cpu != 25 {
+		t.Fatalf("samples = %+v %s", slSamples, szTitle)
+	}
+	if !strings.Contains(pRun.slCmds[0], "sleep 5") {
+		t.Fatalf("interval not in command: %s", pRun.slCmds[0])
+	}
+	for _, szId := range []string{"s2", "s3", "s4", "s5", "s6"} {
+		if _, err := pMgr.Add(szId); err != nil {
+			t.Fatal(err)
+		}
+	}
+	if _, err := pMgr.Add("s7"); !errors.Is(err, ErrFull) {
+		t.Fatalf("7th add = %v", err)
+	}
+	pMgr.Remove("s3")
+	if iSlot, _ := pMgr.Add("s7"); iSlot != 2 {
+		t.Fatalf("freed slot reused = %d", iSlot)
+	}
+	// 세션이 닫히면 칸이 비워진다
+	mtxOpen.Lock()
+	delete(mapOpen, "s2")
+	mtxOpen.Unlock()
+	pMgr.SetInterval(7) // 다시 시작하면서 세션을 다시 본다
+	waitFor(t, func() bool { return !pMgr.Has("s2") })
+	if pMgr.Interval() != 7 {
+		t.Fatal("interval not set")
+	}
+	if iRemoved := pMgr.RemoveAll(); iRemoved != 5 {
+		t.Fatalf("removed = %d", iRemoved)
+	}
+}
+
+func TestManagerRefusedAndUnsupported(t *testing.T) {
+	g_durRetry = 20 * time.Millisecond
+	pRefused := &fakeRunner{errStart: errors.New("ssh: rejected: administratively prohibited")}
+	pMgr := NewManager(5, func(string) (SessionView, bool) { return SessionView{Runner: pRefused}, true }, nil)
+	_, _ = pMgr.Add("r")
+	waitFor(t, func() bool { sl := pMgr.List(false); return len(sl) == 1 && sl[0].M_szState == G_cszStateRefused })
+	pMgr.RemoveAll()
+
+	pNoProc := &fakeRunner{szOut: "E\n", bHold: true}
+	pMgr2 := NewManager(5, func(string) (SessionView, bool) { return SessionView{Runner: pNoProc}, true }, nil)
+	_, _ = pMgr2.Add("u")
+	waitFor(t, func() bool { sl := pMgr2.List(false); return len(sl) == 1 && sl[0].M_szState == G_cszStateUnsupported })
+	pMgr2.RemoveAll()
+}
+
+func TestKeepOneHour(t *testing.T) {
+	pRun := &fakeRunner{}
+	pMgr := NewManager(5, func(string) (SessionView, bool) { return SessionView{Runner: pRun}, true }, nil)
+	pEntry := &entry{iSlot: 0, szSessionId: "k"}
+	pMgr.arrSlots[0] = pEntry
+	i64Base := time.Now().UnixMilli()
+	pMgr.addSample(pEntry, Sample{M_i64At: i64Base})
+	pMgr.addSample(pEntry, Sample{M_i64At: i64Base + 30*60*1000})
+	pMgr.addSample(pEntry, Sample{M_i64At: i64Base + 61*60*1000})
+	if sl, _, _ := pMgr.Samples("k"); len(sl) != 2 || sl[0].M_i64At != i64Base+30*60*1000 {
+		t.Fatalf("kept = %+v", sl)
+	}
+}
+
+func TestWriteXlsx(t *testing.T) {
+	var buf bytes.Buffer
+	t0 := time.Date(2026, 12, 3, 14, 3, 25, 0, time.UTC)
+	slSamples := []Sample{{M_i64At: t0.UnixMilli(), M_f64Cpu: -1, M_f64Mem: 62.5}, {M_i64At: t0.Add(5 * time.Second).UnixMilli(), M_f64Cpu: 37.2, M_f64Mem: 63}}
+	if err := WriteXlsx(&buf, "web-01 [prod]", [3]string{"시각", "CPU (%)", "메모리 (%)"}, slSamples, time.UTC); err != nil {
+		t.Fatal(err)
+	}
+	pZip, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
+	if err != nil {
+		t.Fatal(err)
+	}
+	mapFiles := map[string]string{}
+	for _, pFile := range pZip.File {
+		pRc, _ := pFile.Open()
+		bData, _ := io.ReadAll(pRc)
+		_ = pRc.Close()
+		mapFiles[pFile.Name] = string(bData)
+	}
+	szSheet := mapFiles["xl/worksheets/sheet1.xml"]
+	for _, szWant := range []string{"<t>메모리 (%)</t>", "<v>62.5</v>", "<v>37.2</v>", `<c r="A2" s="1"><v>46359.58570602</v>`} {
+		if !strings.Contains(szSheet, szWant) {
+			t.Fatalf("sheet missing %q:\n%s", szWant, szSheet)
+		}
+	}
+	if strings.Contains(szSheet, `<c r="B2">`) {
+		t.Fatal("missing cpu should leave the cell empty")
+	}
+	if !strings.Contains(mapFiles["xl/workbook.xml"], `name="web-01 _prod_"`) {
+		t.Fatalf("sheet name: %s", mapFiles["xl/workbook.xml"])
+	}
+	for _, szName := range []string{"[Content_Types].xml", "_rels/.rels", "xl/_rels/workbook.xml.rels", "xl/styles.xml"} {
+		if mapFiles[szName] == "" {
+			t.Fatalf("missing part %s", szName)
+		}
+	}
+}
+
+// 서버 하나에 모니터링은 하나: 같은 서버(열쇠가 같음)의 다른 세션을 넣으면 그 칸과 ErrAlready, 새 칸 없음.
+// 같은 세션을 다시 넣어도 ErrAlready. 이 판정은 다 찼는지보다 먼저다.
+func TestManagerOnePerServer(t *testing.T) {
+	g_durRetry = 20 * time.Millisecond
+	pRun := &fakeRunner{szOut: g_cszBlock1, bHold: true}
+	mapKey := map[string]string{"a1": "host:h1", "a2": "host:h1", "b": "host:h2", "c": "target:kai@x:22", "d": "target:kai@x:22"}
+	pMgr := NewManager(5, func(szId string) (SessionView, bool) {
+		return SessionView{M_szTitle: "t-" + szId, M_szServerKey: mapKey[szId], Runner: pRun}, true
+	}, nil)
+	defer pMgr.RemoveAll()
+	if iSlot, err := pMgr.Add("a1"); err != nil || iSlot != 0 {
+		t.Fatalf("a1 = %d %v", iSlot, err)
+	}
+	if iSlot, err := pMgr.Add("a2"); !errors.Is(err, ErrAlready) || iSlot != 0 {
+		t.Fatalf("same server other session = %d %v", iSlot, err)
+	}
+	if iSlot, err := pMgr.Add("a1"); !errors.Is(err, ErrAlready) || iSlot != 0 {
+		t.Fatalf("same session again = %d %v", iSlot, err)
+	}
+	_, _ = pMgr.Add("b")
+	_, _ = pMgr.Add("c")
+	if _, err := pMgr.Add("d"); !errors.Is(err, ErrAlready) {
+		t.Fatalf("same ad-hoc target = %v", err)
+	}
+	if pMgr.Count() != 3 {
+		t.Fatalf("count = %d", pMgr.Count())
+	}
+	if sl := pMgr.List(false); sl[0].M_szServerKey != "host:h1" {
+		t.Fatalf("serverKey not listed: %+v", sl[0])
+	}
+}
+
+// TestWriteXlsxChartParts 는 표본이 있으면 꺾은선 차트(시트 데이터 범위를 가리킴, 가로 hh:mm:ss)가 들어가는지 본다 (D185).
+func TestWriteXlsxChartParts(t *testing.T) {
+	var buf bytes.Buffer
+	t0 := time.Date(2026, 12, 3, 14, 0, 0, 0, time.UTC)
+	slSamples := []Sample{{M_i64At: t0.UnixMilli(), M_f64Cpu: -1, M_f64Mem: 50}, {M_i64At: t0.Add(5 * time.Second).UnixMilli(), M_f64Cpu: 30, M_f64Mem: 51}}
+	if err := WriteXlsx(&buf, "it's web", [3]string{"시각", "CPU (%)", "메모리 (%)"}, slSamples, time.UTC); err != nil {
+		t.Fatal(err)
+	}
+	pZip, _ := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
+	mapFiles := map[string]string{}
+	for _, pFile := range pZip.File {
+		pRc, _ := pFile.Open()
+		bData, _ := io.ReadAll(pRc)
+		_ = pRc.Close()
+		mapFiles[pFile.Name] = string(bData)
+	}
+	szChart := mapFiles["xl/charts/chart1.xml"]
+	for _, szWant := range []string{"<c:lineChart>", "&apos;it&apos;&apos;s web&apos;!$B$2:$B$3", "!$C$2:$C$3", "!$A$2:$A$3", `formatCode="hh:mm:ss"`, `<c:max val="100"/>`, `<c:majorUnit val="25"/>`, "4F8CFF", "22C55E", `<c:dispBlanksAs val="gap"/>`} {
+		if !strings.Contains(szChart, szWant) && !strings.Contains(szChart, strings.ReplaceAll(szWant, "&apos;", "'")) {
+			t.Fatalf("chart missing %q", szWant)
+		}
+	}
+	if !strings.Contains(mapFiles["xl/worksheets/sheet1.xml"], `<drawing r:id="rId1"/>`) || mapFiles["xl/drawings/drawing1.xml"] == "" ||
+		!strings.Contains(mapFiles["[Content_Types].xml"], "drawingml.chart+xml") {
+		t.Fatal("drawing parts missing")
+	}
+	// 표본이 없으면 차트를 넣지 않는다
+	var empty bytes.Buffer
+	_ = WriteXlsx(&empty, "x", [3]string{"a", "b", "c"}, nil, time.UTC)
+	pEmpty, _ := zip.NewReader(bytes.NewReader(empty.Bytes()), int64(empty.Len()))
+	for _, pFile := range pEmpty.File {
+		if strings.Contains(pFile.Name, "chart") {
+			t.Fatal("chart without samples")
+		}
+	}
+}
+
+// TestWriteXlsxSampleFile 은 DT_XLSX_OUT 경로에 1시간 분량 예시 파일을 쓴다(Excel 로 열어 보는 수동 확인용, 기본은 건너뜀).
+func TestWriteXlsxSampleFile(t *testing.T) {
+	szOut := os.Getenv("DT_XLSX_OUT")
+	if szOut == "" {
+		t.Skip("DT_XLSX_OUT 일 때만")
+	}
+	t0 := time.Date(2026, 12, 3, 13, 0, 0, 0, time.Local)
+	var slSamples []Sample
+	for i := 0; i < 720; i++ {
+		if i >= 300 && i < 330 { // 2분 30초 끊김
+			continue
+		}
+		cpu := 20 + 15*math.Sin(float64(i)/40) + float64(i%7)
+		if i == 0 {
+			cpu = -1
+		}
+		slSamples = append(slSamples, Sample{M_i64At: t0.Add(time.Duration(i) * 5 * time.Second).UnixMilli(), M_f64Cpu: math.Round(cpu*10) / 10, M_f64Mem: 60 + 5*math.Cos(float64(i)/90)})
+	}
+	pFile, err := os.Create(szOut)
+	if err != nil {
+		t.Fatal(err)
+	}
+	defer pFile.Close()
+	if err := WriteXlsx(pFile, "DC1_MSA01(213)", [3]string{"시각", "CPU (%)", "메모리 (%)"}, slSamples, time.Local); err != nil {
+		t.Fatal(err)
+	}
+}
+
+// 디스크 용량(D186): df -P 줄에서 실제 디스크만, 같은 장치는 가장 짧은 마운트 하나, 사용률 높은 순.
+func TestSummarizeDisk(t *testing.T) {
+	slLines := []string{
+		"Filesystem     1024-blocks      Used Available Capacity Mounted on",
+		"devtmpfs           4096000         0   4096000       0% /dev",
+		"tmpfs              8000000      1000   7999000       1% /run",
+		"/dev/mapper/rl-root 52403200 30000000 22403200      58% /",
+		"/dev/sda1           1038336    400000    638336      39% /boot",
+		"/dev/mapper/rl-var  20961280 19000000   1961280      91% /var",
+		"/dev/mapper/rl-var  20961280 19000000   1961280      91% /var/lib/docker/bind",
+		"/dev/loop3            65536     65536         0     100% /snap/core/123",
+		"overlay            52403200 30000000  22403200      58% /var/lib/docker/overlay2/x/merged",
+		"//nas/share       1000000    500000    500000      50% /mnt/my share",
+	}
+	pDisk := summarizeDisk(slLines)
+	slGot := []string{}
+	for _, m := range pDisk.M_slMounts {
+		slGot = append(slGot, m.M_szMount)
+	}
+	if strings.Join(slGot, "|") != "/var|/|/mnt/my share|/boot" {
+		t.Fatalf("mounts = %q", slGot)
+	}
+	if pDisk.M_slMounts[0].M_f64Pct != 91 || pDisk.M_slMounts[0].M_i64FreeKb != 1961280 || pDisk.M_slMounts[0].M_i64SizeKb != 20961280 {
+		t.Fatalf("top = %+v", pDisk.M_slMounts[0])
+	}
+	// 파서: df 를 읽은 표본에만 disk 가 실린다
+	pParser := newParser()
+	var slSamples []Sample
+	for _, szLine := range strings.Split(g_cszBlock1+"D Filesystem 1024-blocks Used Available Capacity Mounted on\nD /dev/sda1 100 80 20 80% /\nE\n"+g_cszBlock2, "\n") {
+		if sample, bDone := pParser.feedLine(szLine, 1); bDone {
+			slSamples = append(slSamples, sample)
+		}
+	}
+	if len(slSamples) != 3 || slSamples[0].M_pDisk != nil || slSamples[1].M_pDisk == nil || slSamples[1].M_pDisk.M_slMounts[0].M_f64Pct != 80 || slSamples[2].M_pDisk != nil {
+		t.Fatalf("disk per sample = %+v", slSamples)
+	}
+	// 명령: 주기 5초면 12번째 표본마다(60초), 60초 주기면 매번
+	if !strings.Contains(Command(5), "$((i % 12))") || !strings.Contains(Command(60), "$((i % 1))") || !strings.Contains(Command(5), "df -P") {
+		t.Fatalf("command = %s", Command(5))
+	}
+}
diff --git a/cli-manager-cr/internal/monitor/os_test.go b/cli-manager-cr/internal/monitor/os_test.go
new file mode 100644
index 0000000000000000000000000000000000000000..b141a54d59ffbcc0cba91f43b9d103bf84260984
--- /dev/null
+++ b/cli-manager-cr/internal/monitor/os_test.go
@@ -0,0 +1,292 @@
+package monitor
+
+import (
+	"bufio"
+	"encoding/base64"
+	"io"
+	"os"
+	"os/exec"
+	"path/filepath"
+	"runtime"
+	"strings"
+	"sync"
+	"testing"
+	"time"
+	"unicode/utf16"
+)
+
+// OS 별 명령(D187): 유닉스 sh 반복문 안의 uname 갈래, Windows PowerShell, 그리고 sh 가 없을 때 바꿔 보기.
+
+func feedAll(pParser *parser, szOut string) []Sample {
+	var slSamples []Sample
+	for _, szLine := range strings.Split(szOut, "\n") {
+		if sample, bDone := pParser.feedLine(szLine, 1); bDone {
+			slSamples = append(slSamples, sample)
+		}
+	}
+	return slSamples
+}
+
+func TestParserFreeBSD(t *testing.T) {
+	szBlock := func(u64User, u64Idle string) string {
+		return "S kern.cp_time: " + u64User + " 0 100 0 " + u64Idle + "\nS hw.physmem: 8589934592\nS hw.pagesize: 4096\n" +
+			"S vm.stats.vm.v_free_count: 524288\nS vm.stats.vm.v_inactive_count: 524288\n" +
+			"D zroot/ROOT/default 100 91 9 91% /\nE\n"
+	}
+	slSamples := feedAll(newParser(), szBlock("100", "800")+szBlock("400", "1500"))
+	if len(slSamples) != 2 {
+		t.Fatalf("samples = %+v", slSamples)
+	}
+	// CPU: 첫 표본 없음, 둘째 = (300+0)/(300+700)=30%. 메모리: 쓸 수 있음 (524288+524288)×4K = 4G / 8G → 50%
+	if slSamples[0].M_f64Cpu != -1 || slSamples[1].M_f64Cpu != 30 || slSamples[1].M_f64Mem != 50 {
+		t.Fatalf("freebsd = %+v", slSamples)
+	}
+	if slSamples[0].M_pDisk == nil || slSamples[0].M_pDisk.M_slMounts[0].M_szMount != "/" {
+		t.Fatalf("zfs disk = %+v", slSamples[0].M_pDisk)
+	}
+}
+
+func TestParserMacOS(t *testing.T) {
+	szOut := "I   7  3 90  1.80 1.75 1.70\nS hw.memsize: 17179869184\n" +
+		"V Mach Virtual Memory Statistics: (page size of 16384 bytes)\nV Pages free:                              131072.\n" +
+		"V Pages active:                            500000.\nV Pages inactive:                          131072.\nV Pages speculative:                        65536.\n" +
+		"D /dev/disk3s1s1 100 10 90 10% /\nD /dev/disk3s5 100 85 15 85% /System/Volumes/Data\nD /dev/disk3s6 100 99 1 99% /System/Volumes/VM\nE\n"
+	slSamples := feedAll(newParser(), szOut)
+	// CPU 는 iostat 가 잰 값(100 − 90) 그대로 — 첫 표본부터. 메모리: 쓸 수 있음 (131072+131072+65536)×16K = 5G / 16G → 68.8%
+	if len(slSamples) != 1 || slSamples[0].M_f64Cpu != 10 || slSamples[0].M_f64Mem != 68.8 {
+		t.Fatalf("mac = %+v", slSamples)
+	}
+	// /System/Volumes/VM 은 빼고 Data 를 가장 찬 곳으로
+	pDisk := slSamples[0].M_pDisk
+	if pDisk == nil || len(pDisk.M_slMounts) != 2 || pDisk.M_slMounts[0].M_szMount != "/System/Volumes/Data" {
+		t.Fatalf("mac disk = %+v", pDisk)
+	}
+	// iostat 가 없으면(빈 줄) CPU 만 없다
+	if slSamples := feedAll(newParser(), "I \nS hw.memsize: 100\nV Pages free: 1.\nE\n"); slSamples[0].M_f64Cpu != -1 || slSamples[0].M_f64Mem < 0 {
+		t.Fatalf("mac without iostat = %+v", slSamples)
+	}
+}
+
+func TestCommandHasOsBranches(t *testing.T) {
+	szCmd := Command(5)
+	for _, szWant := range []string{"uname -s", "Darwin)", "FreeBSD)", "kern.cp_time", "vm_stat", "iostat -n 0 -c 2 -w 1", "/proc/stat", "df -Pk", "Darwin) sleep 4", "*) sleep 5"} {
+		if !strings.Contains(szCmd, szWant) {
+			t.Fatalf("command missing %q: %s", szWant, szCmd)
+		}
+	}
+	// Windows: -EncodedCommand 를 풀면 같은 주기·디스크 주기의 PowerShell 스크립트
+	szWin := WindowsCommand(5)
+	szB64 := strings.TrimPrefix(szWin, "powershell -NoProfile -NonInteractive -EncodedCommand ")
+	bufRaw, errDecode := base64.StdEncoding.DecodeString(szB64)
+	if errDecode != nil || len(bufRaw)%2 != 0 {
+		t.Fatalf("encoded = %v", errDecode)
+	}
+	slUnits := make([]uint16, len(bufRaw)/2)
+	for iIdx := range slUnits {
+		slUnits[iIdx] = uint16(bufRaw[2*iIdx]) | uint16(bufRaw[2*iIdx+1])<<8
+	}
+	szScript := string(utf16.Decode(slUnits))
+	for _, szWant := range []string{"Start-Sleep -Seconds 5}}catch{exit 1}", "$i%12 -eq 0", "Win32_PerfRawData_PerfOS_Processor", "TotalVisibleMemorySize", "DriveType=3", "+'% '+"} {
+		if !strings.Contains(szScript, szWant) {
+			t.Fatalf("script missing %q: %s", szWant, szScript)
+		}
+	}
+}
+
+// cmdRunner 는 명령마다 다른 출력을 주는 가짜 연결이다.
+type cmdRunner struct {
+	mtxData sync.Mutex
+	fnOut   func(szCommand string) (szOut string, bHold bool)
+	slCmds  []string
+}
+
+func (pRun *cmdRunner) StartStream(szCommand string) (io.Reader, func(), error) {
+	pRun.mtxData.Lock()
+	pRun.slCmds = append(pRun.slCmds, szCommand)
+	pRun.mtxData.Unlock()
+	szOut, bHold := pRun.fnOut(szCommand)
+	pReader, pWriter := io.Pipe()
+	chStop := make(chan struct{})
+	var once sync.Once
+	go func() {
+		_, _ = io.WriteString(pWriter, szOut)
+		if bHold {
+			<-chStop
+		}
+		_ = pWriter.Close()
+	}()
+	return pReader, func() { once.Do(func() { close(chStop); _ = pReader.Close() }) }, nil
+}
+
+func (pRun *cmdRunner) commands() []string {
+	pRun.mtxData.Lock()
+	defer pRun.mtxData.Unlock()
+	return append([]string(nil), pRun.slCmds...)
+}
+
+func TestManagerFallsBackToWindows(t *testing.T) {
+	g_durRetry = 20 * time.Millisecond
+	// sh 가 없는 서버: sh 명령은 아무 출력 없이 끝나고, PowerShell 은 표본을 보낸다
+	pRun := &cmdRunner{fnOut: func(szCommand string) (string, bool) {
+		if strings.HasPrefix(szCommand, "powershell ") {
+			return g_cszBlock1 + g_cszBlock2, true
+		}
+		return "", false
+	}}
+	pMgr := NewManager(5, func(string) (SessionView, bool) { return SessionView{Runner: pRun}, true }, nil)
+	defer pMgr.RemoveAll()
+	_, _ = pMgr.Add("w")
+	waitFor(t, func() bool { sl, _, _ := pMgr.Samples("w"); return len(sl) == 2 })
+	if sl := pMgr.List(false); sl[0].M_szState != G_cszStateRunning {
+		t.Fatalf("state = %+v", sl)
+	}
+	slCmds := pRun.commands()
+	if len(slCmds) != 2 || !strings.HasPrefix(slCmds[0], "sh -c ") || !strings.HasPrefix(slCmds[1], "powershell ") {
+		t.Fatalf("commands = %q", slCmds)
+	}
+}
+
+func TestManagerNoCommandWorksIsUnsupported(t *testing.T) {
+	g_durRetry = 20 * time.Millisecond
+	pRun := &cmdRunner{fnOut: func(string) (string, bool) { return "", false }}
+	pMgr := NewManager(5, func(string) (SessionView, bool) { return SessionView{Runner: pRun}, true }, nil)
+	defer pMgr.RemoveAll()
+	_, _ = pMgr.Add("x")
+	waitFor(t, func() bool { sl := pMgr.List(false); return len(sl) == 1 && sl[0].M_szState == G_cszStateUnsupported })
+	if iCmds := len(pRun.commands()); iCmds != 2 {
+		t.Fatalf("tried %d commands, want sh then powershell", iCmds)
+	}
+}
+
+func TestManagerKeepsWorkingCommandAfterDrop(t *testing.T) {
+	g_durRetry = 20 * time.Millisecond
+	// 리눅스 서버에서 채널이 한 번 표본을 보낸 뒤 끊기고, 다음엔 표본 없이 끊겨도 Windows 로 바꾸지 않는다
+	var mtxN sync.Mutex
+	iN := 0
+	pRun := &cmdRunner{fnOut: func(string) (string, bool) {
+		mtxN.Lock()
+		defer mtxN.Unlock()
+		iN++
+		if iN == 1 {
+			return g_cszBlock1, false
+		}
+		return "", false
+	}}
+	pMgr := NewManager(5, func(string) (SessionView, bool) { return SessionView{Runner: pRun}, true }, nil)
+	defer pMgr.RemoveAll()
+	_, _ = pMgr.Add("l")
+	waitFor(t, func() bool { return len(pRun.commands()) >= 4 })
+	for _, szCmd := range pRun.commands() {
+		if !strings.HasPrefix(szCmd, "sh -c ") {
+			t.Fatalf("switched command after it worked: %q", szCmd)
+		}
+	}
+	if sl := pMgr.List(false); sl[0].M_szState == G_cszStateUnsupported {
+		t.Fatal("must not give up on a server that worked")
+	}
+}
+
+// TestCommandBranchesWithFakeTools 는 sh 반복문의 Darwin·FreeBSD 갈래를 가짜 uname·iostat·sysctl·vm_stat·df 로 실제 sh 에서 돌린다.
+func TestCommandBranchesWithFakeTools(t *testing.T) {
+	if _, errSh := exec.LookPath("sh"); errSh != nil {
+		t.Skip("no sh")
+	}
+	szDir := t.TempDir()
+	mapTools := map[string]string{
+		"uname":  `echo "$FAKE_OS"`,
+		"iostat": `printf '    cpu    load average\n us sy id   1m   5m   15m\n  5  3 92  1.80 1.75 1.70\n  7  3 90  1.80 1.75 1.70\n'`,
+		"sysctl": `n=$(cat "$FAKE_DIR/cnt" 2>/dev/null || echo 0); n=$((n+1)); echo $n > "$FAKE_DIR/cnt"
+for a in "$@"; do case $a in
+kern.cp_time) echo "kern.cp_time: $((100*n)) 0 0 0 $((300*n))";;
+hw.physmem) echo "hw.physmem: 8589934592";;
+hw.pagesize) echo "hw.pagesize: 4096";;
+vm.stats.vm.v_free_count) echo "vm.stats.vm.v_free_count: 524288";;
+vm.stats.vm.v_inactive_count) echo "vm.stats.vm.v_inactive_count: 524288";;
+hw.memsize) echo "hw.memsize: 17179869184";;
+esac; done`,
+		"vm_stat": `printf 'Mach Virtual Memory Statistics: (page size of 16384 bytes)\nPages free:      131072.\nPages inactive:      131072.\nPages speculative:      65536.\n'`,
+		"df":      `printf 'Filesystem 1024-blocks Used Available Capacity Mounted on\n/dev/disk1 100 70 30 70%% /\n'`,
+	}
+	for szName, szBody := range mapTools {
+		if errWrite := os.WriteFile(filepath.Join(szDir, szName), []byte("#!/bin/sh\n"+szBody+"\n"), 0o755); errWrite != nil {
+			t.Fatal(errWrite)
+		}
+	}
+	szSep := ":"
+	if runtime.GOOS == "windows" {
+		szSep = ";"
+	}
+	for _, tc := range []struct {
+		szOs   string
+		f64Cpu float64 // 둘째 표본의 CPU
+		f64Mem float64
+	}{
+		{"Darwin", 10, 68.8},
+		{"FreeBSD", 25, 50},
+	} {
+		_ = os.Remove(filepath.Join(szDir, "cnt"))
+		cmd := exec.Command("sh", "-c", Command(1))
+		cmd.Env = append(os.Environ(), "PATH="+szDir+szSep+os.Getenv("PATH"), "FAKE_OS="+tc.szOs, "FAKE_DIR="+filepath.ToSlash(szDir))
+		pOut, errPipe := cmd.StdoutPipe()
+		if errPipe != nil {
+			t.Fatal(errPipe)
+		}
+		if errStart := cmd.Start(); errStart != nil {
+			t.Fatal(errStart)
+		}
+		pParser := newParser()
+		var slSamples []Sample
+		pScan := bufio.NewScanner(pOut)
+		for len(slSamples) < 2 && pScan.Scan() {
+			if sample, bDone := pParser.feedLine(pScan.Text(), 1); bDone {
+				slSamples = append(slSamples, sample)
+			}
+		}
+		_ = cmd.Process.Kill()
+		_ = cmd.Wait()
+		if len(slSamples) != 2 || slSamples[1].M_f64Cpu != tc.f64Cpu || slSamples[1].M_f64Mem != tc.f64Mem {
+			t.Fatalf("%s samples = %+v", tc.szOs, slSamples)
+		}
+		if slSamples[0].M_pDisk == nil || slSamples[0].M_pDisk.M_slMounts[0].M_f64Pct != 70 {
+			t.Fatalf("%s disk = %+v", tc.szOs, slSamples[0].M_pDisk)
+		}
+	}
+}
+
+// TestWindowsCommandLocal 는 이 PC(Windows)에서 PowerShell 명령을 실제로 돌려 CPU·메모리·디스크 표본이 오는지 본다.
+func TestWindowsCommandLocal(t *testing.T) {
+	if runtime.GOOS != "windows" || testing.Short() {
+		t.Skip("windows only")
+	}
+	// SSH 서버가 cmd 로 실행하는 것과 같게 cmd /c 로
+	cmd := exec.Command("cmd", "/c", WindowsCommand(1))
+	pOut, errPipe := cmd.StdoutPipe()
+	if errPipe != nil {
+		t.Fatal(errPipe)
+	}
+	if errStart := cmd.Start(); errStart != nil {
+		t.Fatal(errStart)
+	}
+	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
+	chSamples := make(chan []Sample, 1)
+	go func() {
+		pParser := newParser()
+		var slSamples []Sample
+		pScan := bufio.NewScanner(pOut)
+		for len(slSamples) < 2 && pScan.Scan() {
+			if sample, bDone := pParser.feedLine(pScan.Text(), 1); bDone {
+				slSamples = append(slSamples, sample)
+			}
+		}
+		chSamples <- slSamples
+	}()
+	select {
+	case slSamples := <-chSamples:
+		if len(slSamples) != 2 || slSamples[1].M_f64Cpu < 0 || slSamples[0].M_f64Mem <= 0 || slSamples[0].M_pDisk == nil || len(slSamples[0].M_pDisk.M_slMounts) == 0 {
+			t.Fatalf("windows samples = %+v", slSamples)
+		}
+		t.Logf("cpu %.1f%% mem %.1f%% disk %+v", slSamples[1].M_f64Cpu, slSamples[0].M_f64Mem, slSamples[0].M_pDisk.M_slMounts)
+	case <-time.After(60 * time.Second):
+		t.Fatal("no samples from PowerShell")
+	}
+}
diff --git a/cli-manager-cr/internal/monitor/probe.go b/cli-manager-cr/internal/monitor/probe.go
new file mode 100644
index 0000000000000000000000000000000000000000..f85bf2c2c56d180f1d72b70778fdb89c30b72f54
--- /dev/null
+++ b/cli-manager-cr/internal/monitor/probe.go
@@ -0,0 +1,443 @@
+// Package monitor 는 SSH 서버의 CPU·메모리 사용률을 주기적으로 읽어 1시간 보관한다 (spec/behavior/monitor.md, D183).
+//
+// 읽는 방법: 터미널과 별개의 exec 채널 하나를 열어 두고, 서버의 sh 반복문이 주기마다 /proc/stat 첫 줄과
+// /proc/meminfo 의 필요한 줄을 내보낸다(셸 내장 read 만 써서 주기마다 새로 뜨는 프로세스는 sleep 하나뿐).
+// 메인 창에는 아무것도 입력하지 않는다.
+package monitor
+
+import (
+	"encoding/base64"
+	"fmt"
+	"sort"
+	"strconv"
+	"strings"
+	"unicode/utf16"
+)
+
+// G_ciIntervalMin·G_ciIntervalMax·G_ciIntervalDefault 는 읽는 주기(초)의 범위와 기본값이다 (설정 monitorIntervalSec).
+const (
+	G_ciIntervalMin     = 1
+	G_ciIntervalMax     = 60
+	G_ciIntervalDefault = 5
+)
+
+// ClampInterval 은 주기를 1~60초로 맞춘다. 0 이하면 기본값.
+func ClampInterval(iSec int) int {
+	if iSec <= 0 {
+		return G_ciIntervalDefault
+	}
+	if iSec < G_ciIntervalMin {
+		return G_ciIntervalMin
+	}
+	if iSec > G_ciIntervalMax {
+		return G_ciIntervalMax
+	}
+	return iSec
+}
+
+// G_ciDiskEverySec 는 디스크 용량(df)을 읽는 간격(초)이다. 용량은 천천히 변하므로 1분에 한 번(첫 표본에는 바로).
+const G_ciDiskEverySec = 60
+
+// diskEvery 는 몇 번째 표본마다 디스크 용량을 읽을지다(약 60초마다).
+func diskEvery(iSec int) int {
+	return (G_ciDiskEverySec + iSec - 1) / iSec
+}
+
+// Command 는 유닉스 계열 서버에서 실행할 명령이다. 로그인 셸이 csh·fish 여도 되게 `sh -c '…'` 로 감싼다.
+// 처음에 `uname -s` 로 OS 를 보고 그 OS 의 방법으로 읽는다(D187):
+//   - Darwin(macOS): "I <iostat 마지막 줄: us sy id …>"(1초 동안 잰 CPU %), "S hw.memsize: …", "V <vm_stat 한 줄>"
+//   - FreeBSD: "S kern.cp_time: user nice sys intr idle", "S hw.physmem: …", "S hw.pagesize: …", "S vm.stats.vm.v_free_count: …" 등
+//   - 그 밖(Linux, WSL, Cygwin·Git Bash 처럼 /proc 가 있는 것): "C cpu  user nice system idle iowait irq softirq steal …", "M MemTotal: 16316604"
+//
+// 공통: "D <df -Pk 한 줄>"(약 60초마다, D186), "E"(표본 끝). macOS 는 iostat 가 1초를 쓰므로 그만큼 덜 잔다.
+func Command(iIntervalSec int) string {
+	iSec := ClampInterval(iIntervalSec)
+	return fmt.Sprintf(`sh -c 'o=$(uname -s 2>/dev/null); i=0; while :; do case $o in `+
+		`Darwin) echo "I $(iostat -n 0 -c 2 -w 1 2>/dev/null | tail -n 1)"; `+
+		`sysctl hw.memsize 2>/dev/null | while read -r l; do echo "S $l"; done; `+
+		`vm_stat 2>/dev/null | while read -r l; do echo "V $l"; done;; `+
+		`FreeBSD) sysctl kern.cp_time hw.physmem hw.pagesize vm.stats.vm.v_free_count vm.stats.vm.v_inactive_count 2>/dev/null | while read -r l; do echo "S $l"; done;; `+
+		`*) read -r l < /proc/stat && echo "C $l"; `+
+		`while read -r k v u; do case $k in MemTotal:|MemAvailable:|MemFree:|Buffers:|Cached:) echo "M $k $v";; esac; done < /proc/meminfo;; `+
+		`esac; `+
+		`if [ $((i %% %d)) -eq 0 ]; then df -Pk 2>/dev/null | while read -r d; do echo "D $d"; done; fi; i=$((i+1)); `+
+		`echo E; case $o in Darwin) sleep %d;; *) sleep %d;; esac; done'`, diskEvery(iSec), iSec-1, iSec)
+}
+
+// g_cszWindowsScript 는 Windows 서버(OpenSSH, 기본 셸 cmd·PowerShell)에서 도는 PowerShell 반복문이다(D187).
+// 줄 모양은 리눅스와 같게 맞춘다: CPU 는 성능 카운터 원시값(_Total 의 쉼 시간·시각, 100ns)을 "C cpu 바쁨 0 0 쉼 …" 으로,
+// 메모리는 Win32_OperatingSystem 의 KB 값을 MemTotal·MemAvailable 로, 디스크는 로컬 디스크(DriveType 3)를 df -Pk 모양으로.
+// 성능 카운터 이름은 Windows 언어에 따라 바뀌므로(Get-Counter) 쓰지 않고 WMI 클래스를 쓴다. %[1]d = 디스크 주기, %[2]d = 초.
+// 채널이 닫혀 출력에 쓰지 못하면(파이프 끊김) 반복문 전체를 감싼 try 가 받아 끝낸다 — 서버에 PowerShell 이 남지 않게.
+// [Console]::Out 과 FileStream 은 파이프 끊김(ERROR_NO_DATA)을 조용히 버리므로(.NET Framework) 표준 출력 핸들을
+// 파이프 스트림(AnonymousPipeClientStream — 끊기면 IOException)으로 열어 쓴다.
+// 파이프가 아니거나 핸들을 못 얻으면 [Console]::Out 으로 쓴다(값은 나오지만 끊긴 뒤 스스로 끝나지는 않는다).
+const g_cszWindowsScript = `$ErrorActionPreference='SilentlyContinue';` +
+	`try{$st=[Console]::OpenStandardOutput();$h=$st.GetType().GetField('_handle','NonPublic,Instance').GetValue($st);` +
+	`$ps=New-Object IO.Pipes.AnonymousPipeClientStream([IO.Pipes.PipeDirection]::Out,(New-Object Microsoft.Win32.SafeHandles.SafePipeHandle($h.DangerousGetHandle(),$false)));` +
+	`$w=New-Object IO.StreamWriter($ps,(New-Object Text.ASCIIEncoding))}catch{$w=$null};` +
+	`if(-not $w){$w=[Console]::Out};$i=0;try{while($true){` +
+	`$p=Get-CimInstance Win32_PerfRawData_PerfOS_Processor -Filter "Name='_Total'";` +
+	`if($p){$w.WriteLine('C cpu '+([uint64]$p.Timestamp_Sys100NS-[uint64]$p.PercentProcessorTime)+' 0 0 '+$p.PercentProcessorTime+' 0 0 0 0')};` +
+	`$o=Get-CimInstance Win32_OperatingSystem;` +
+	`if($o){$w.WriteLine('M MemTotal: '+$o.TotalVisibleMemorySize);$w.WriteLine('M MemAvailable: '+$o.FreePhysicalMemory)};` +
+	`if($i%%%[1]d -eq 0){Get-CimInstance Win32_LogicalDisk -Filter 'DriveType=3'|ForEach-Object{` +
+	`$s=[int64]($_.Size/1024);$f=[int64]($_.FreeSpace/1024);` +
+	`if($s -gt 0){$u=$s-$f;$w.WriteLine('D '+$_.DeviceID+' '+$s+' '+$u+' '+$f+' '+[math]::Ceiling($u*100/$s)+'%% '+$_.DeviceID)}}};` +
+	`$i++;$w.WriteLine('E');$w.Flush();Start-Sleep -Seconds %[2]d}}catch{exit 1}`
+
+// WindowsCommand 는 Windows 서버에서 실행할 명령이다. 기본 셸이 cmd 든 PowerShell 이든 따옴표가 깨지지 않게
+// 스크립트를 -EncodedCommand(UTF-16LE base64)로 넘긴다. sh 명령이 아무 출력 없이 끝나면 이것으로 다시 시도한다(Manager).
+func WindowsCommand(iIntervalSec int) string {
+	iSec := ClampInterval(iIntervalSec)
+	szScript := fmt.Sprintf(g_cszWindowsScript, diskEvery(iSec), iSec)
+	slUnits := utf16.Encode([]rune(szScript))
+	bufScript := make([]byte, 0, 2*len(slUnits))
+	for _, u16 := range slUnits {
+		bufScript = append(bufScript, byte(u16), byte(u16>>8))
+	}
+	return "powershell -NoProfile -NonInteractive -EncodedCommand " + base64.StdEncoding.EncodeToString(bufScript)
+}
+
+// MountUse 는 마운트 지점 하나의 용량 사용률이다(df -P 의 Use%).
+type MountUse struct {
+	M_szMount   string  `json:"mount"`
+	M_f64Pct    float64 `json:"pct"`
+	M_i64SizeKb int64   `json:"sizeKb"`
+	M_i64FreeKb int64   `json:"freeKb"`
+}
+
+// DiskUse 는 그 표본 때 읽은 디스크 용량이다. 사용률이 높은 순.
+type DiskUse struct {
+	M_slMounts []MountUse `json:"mounts"`
+}
+
+// g_mapVirtualFs 는 디스크가 아닌(가상·메모리) 파일시스템 이름이다 — df 의 첫 열.
+var g_mapVirtualFs = map[string]bool{
+	"tmpfs": true, "devtmpfs": true, "udev": true, "overlay": true, "shm": true, "none": true,
+	"rootfs": true, "efivarfs": true, "squashfs": true, "devfs": true, "map": true,
+}
+
+// isRealMount 는 디스크 용량으로 볼 마운트인지다: 가상 파일시스템, loop(snap 등), /proc·/sys·/run·/dev·/snap 아래, 크기 0 은 뺀다.
+func isRealMount(szFs string, szMount string, i64SizeKb int64) bool {
+	if i64SizeKb <= 0 || g_mapVirtualFs[szFs] || strings.HasPrefix(szFs, "/dev/loop") {
+		return false
+	}
+	for _, szPrefix := range []string{"/proc", "/sys", "/run", "/dev", "/snap"} {
+		if szMount == szPrefix || strings.HasPrefix(szMount, szPrefix+"/") {
+			return false
+		}
+	}
+	// macOS: /System/Volumes 아래의 시스템용 APFS 볼륨(Preboot·VM·Update·xarts 등)은 빼고 사용자 데이터 볼륨(Data)만 (D187)
+	if strings.HasPrefix(szMount, "/System/Volumes/") && szMount != "/System/Volumes/Data" {
+		return false
+	}
+	return true
+}
+
+// parseDfLine 은 df -P 한 줄("Filesystem 1024-blocks Used Available Capacity Mounted on")이다. 머리줄·모양이 다르면 false.
+// 마운트 지점에 공백이 있으면 여섯째 칸부터 이어 붙인다.
+func parseDfLine(szLine string) (szFs string, use MountUse, bOk bool) {
+	slFields := strings.Fields(szLine)
+	if len(slFields) < 6 || !strings.HasSuffix(slFields[4], "%") {
+		return "", MountUse{}, false
+	}
+	i64Size, errSize := strconv.ParseInt(slFields[1], 10, 64)
+	i64Free, errFree := strconv.ParseInt(slFields[3], 10, 64)
+	f64Pct, errPct := strconv.ParseFloat(strings.TrimSuffix(slFields[4], "%"), 64)
+	if errSize != nil || errFree != nil || errPct != nil {
+		return "", MountUse{}, false
+	}
+	return slFields[0], MountUse{M_szMount: strings.Join(slFields[5:], " "), M_f64Pct: f64Pct, M_i64SizeKb: i64Size, M_i64FreeKb: i64Free}, true
+}
+
+// summarizeDisk 는 df 줄들에서 실제 디스크만 남기고(같은 장치를 여러 곳에 마운트했으면 가장 짧은 마운트 하나) 사용률 높은 순으로 정렬한다.
+func summarizeDisk(slLines []string) *DiskUse {
+	mapByFs := map[string]MountUse{}
+	slOrder := []string{}
+	for _, szLine := range slLines {
+		szFs, use, bOk := parseDfLine(szLine)
+		if !bOk || !isRealMount(szFs, use.M_szMount, use.M_i64SizeKb) {
+			continue
+		}
+		if prev, bHave := mapByFs[szFs]; bHave {
+			if len(use.M_szMount) < len(prev.M_szMount) {
+				mapByFs[szFs] = use
+			}
+			continue
+		}
+		mapByFs[szFs] = use
+		slOrder = append(slOrder, szFs)
+	}
+	pDisk := &DiskUse{M_slMounts: []MountUse{}}
+	for _, szFs := range slOrder {
+		pDisk.M_slMounts = append(pDisk.M_slMounts, mapByFs[szFs])
+	}
+	sort.SliceStable(pDisk.M_slMounts, func(i, j int) bool { return pDisk.M_slMounts[i].M_f64Pct > pDisk.M_slMounts[j].M_f64Pct })
+	return pDisk
+}
+
+// cpuTimes 는 /proc/stat 첫 줄의 누적 시간(전체·쉼)이다.
+type cpuTimes struct {
+	u64Total uint64
+	u64Idle  uint64
+}
+
+// parseCpuLine 은 "cpu  user nice system idle iowait irq softirq steal …" 를 읽는다.
+// 전체 = user+nice+system+idle+iowait+irq+softirq+steal (guest 는 user 에 이미 들어 있어 뺀다), 쉼 = idle+iowait.
+func parseCpuLine(szLine string) (cpuTimes, bool) {
+	slFields := strings.Fields(szLine)
+	if len(slFields) < 5 || slFields[0] != "cpu" {
+		return cpuTimes{}, false
+	}
+	var arrVal [8]uint64
+	for iIdx := 0; iIdx < 8 && iIdx+1 < len(slFields); iIdx++ {
+		u64, errParse := strconv.ParseUint(slFields[iIdx+1], 10, 64)
+		if errParse != nil {
+			return cpuTimes{}, false
+		}
+		arrVal[iIdx] = u64
+	}
+	var times cpuTimes
+	for _, u64 := range arrVal {
+		times.u64Total += u64
+	}
+	times.u64Idle = arrVal[3] + arrVal[4]
+	return times, true
+}
+
+// cpuPercent 는 두 표본 사이의 CPU 사용률(0~100)이다. 차이가 없으면 false.
+func cpuPercent(prev cpuTimes, cur cpuTimes) (float64, bool) {
+	if cur.u64Total <= prev.u64Total || cur.u64Idle < prev.u64Idle {
+		return 0, false
+	}
+	f64Total := float64(cur.u64Total - prev.u64Total)
+	f64Idle := float64(cur.u64Idle - prev.u64Idle)
+	return clampPercent((f64Total - f64Idle) / f64Total * 100), true
+}
+
+// memPercent 는 메모리 사용률(0~100)이다: (MemTotal − MemAvailable) / MemTotal.
+// MemAvailable 이 없는 옛 커널(3.14 전)은 MemFree + Buffers + Cached 를 쓸 수 있는 양으로 본다.
+func memPercent(mapKb map[string]uint64) (float64, bool) {
+	u64Total := mapKb["MemTotal:"]
+	if u64Total == 0 {
+		return 0, false
+	}
+	u64Avail, bHave := mapKb["MemAvailable:"]
+	if !bHave {
+		u64Avail = mapKb["MemFree:"] + mapKb["Buffers:"] + mapKb["Cached:"]
+	}
+	if u64Avail > u64Total {
+		u64Avail = u64Total
+	}
+	return clampPercent(float64(u64Total-u64Avail) / float64(u64Total) * 100), true
+}
+
+// parseCpTime 은 FreeBSD kern.cp_time("user nice sys intr idle", 누적 틱)이다. 쉼 = idle.
+func parseCpTime(szValue string) (cpuTimes, bool) {
+	slFields := strings.Fields(szValue)
+	if len(slFields) < 5 {
+		return cpuTimes{}, false
+	}
+	var times cpuTimes
+	for iIdx, szField := range slFields[:5] {
+		u64, errParse := strconv.ParseUint(szField, 10, 64)
+		if errParse != nil {
+			return cpuTimes{}, false
+		}
+		times.u64Total += u64
+		if iIdx == 4 {
+			times.u64Idle = u64
+		}
+	}
+	return times, true
+}
+
+// parseIostatCpu 는 macOS `iostat -n 0` 의 마지막 줄("us sy id 1m 5m 15m")에서 CPU 사용률(100 − id)을 읽는다.
+func parseIostatCpu(szLine string) (float64, bool) {
+	slFields := strings.Fields(szLine)
+	if len(slFields) < 3 {
+		return 0, false
+	}
+	f64Idle, errParse := strconv.ParseFloat(slFields[2], 64)
+	if errParse != nil {
+		return 0, false
+	}
+	return clampPercent(100 - f64Idle), true
+}
+
+// bytesPercent 는 전체·쓸 수 있는 양(같은 단위)으로 사용률을 낸다.
+func bytesPercent(u64Total uint64, u64Avail uint64) (float64, bool) {
+	if u64Total == 0 {
+		return 0, false
+	}
+	if u64Avail > u64Total {
+		u64Avail = u64Total
+	}
+	return clampPercent(float64(u64Total-u64Avail) / float64(u64Total) * 100), true
+}
+
+// sysctlUint 은 "S 이름: 값" 으로 받은 sysctl 값 하나다.
+func (pParser *parser) sysctlUint(szName string) uint64 {
+	u64, _ := strconv.ParseUint(strings.TrimSpace(pParser.mapSys[szName]), 10, 64)
+	return u64
+}
+
+// otherMemPercent 는 /proc/meminfo 가 없는 OS 의 메모리 사용률이다(D187).
+//   - FreeBSD: 전체 hw.physmem(바이트), 쓸 수 있는 양 = (free + inactive) 페이지 × hw.pagesize
+//   - macOS: 전체 hw.memsize(바이트), 쓸 수 있는 양 = (free + inactive + speculative) 페이지 × vm_stat 의 페이지 크기
+func (pParser *parser) otherMemPercent() (float64, bool) {
+	if u64Total := pParser.sysctlUint("hw.physmem"); u64Total > 0 {
+		u64Page := pParser.sysctlUint("hw.pagesize")
+		if u64Page == 0 {
+			u64Page = 4096
+		}
+		return bytesPercent(u64Total, (pParser.sysctlUint("vm.stats.vm.v_free_count")+pParser.sysctlUint("vm.stats.vm.v_inactive_count"))*u64Page)
+	}
+	if u64Total := pParser.sysctlUint("hw.memsize"); u64Total > 0 && len(pParser.mapVm) > 0 {
+		u64Page := pParser.u64VmPage
+		if u64Page == 0 {
+			u64Page = 4096
+		}
+		return bytesPercent(u64Total, (pParser.mapVm["Pages free"]+pParser.mapVm["Pages inactive"]+pParser.mapVm["Pages speculative"])*u64Page)
+	}
+	return 0, false
+}
+
+// feedVmStat 은 macOS vm_stat 한 줄이다: 머리줄 "Mach Virtual Memory Statistics: (page size of 16384 bytes)", "Pages free:   12345."
+func (pParser *parser) feedVmStat(szLine string) {
+	if iAt := strings.Index(szLine, "page size of "); iAt >= 0 {
+		slFields := strings.Fields(szLine[iAt+len("page size of "):])
+		if len(slFields) > 0 {
+			pParser.u64VmPage, _ = strconv.ParseUint(slFields[0], 10, 64)
+		}
+		return
+	}
+	iColon := strings.LastIndex(szLine, ":")
+	if iColon < 0 {
+		return
+	}
+	if u64, errParse := strconv.ParseUint(strings.TrimSuffix(strings.TrimSpace(szLine[iColon+1:]), "."), 10, 64); errParse == nil {
+		pParser.mapVm[strings.TrimSpace(szLine[:iColon])] = u64
+	}
+}
+
+func clampPercent(f64 float64) float64 {
+	if f64 < 0 {
+		return 0
+	}
+	if f64 > 100 {
+		return 100
+	}
+	return float64(int(f64*10+0.5)) / 10 // 소수 첫째 자리
+}
+
+// Sample 은 표본 하나다. CPU 는 첫 표본에 없다(사용률은 두 표본의 차이). 값이 없으면 -1.
+type Sample struct {
+	M_i64At  int64   `json:"t"`   // 받은 시각(Unix 밀리초)
+	M_f64Cpu float64 `json:"cpu"` // CPU 사용률 0~100, 없으면 -1
+	M_f64Mem float64 `json:"mem"` // 메모리 사용률 0~100, 없으면 -1
+	// M_pDisk 는 디스크 용량이다 — df 를 읽은 표본(약 60초마다)에만 실린다.
+	M_pDisk *DiskUse `json:"disk,omitempty"`
+}
+
+// parser 는 반복문 출력 줄을 받아 "E" 마다 표본을 만든다.
+type parser struct {
+	prevCpu  cpuTimes
+	bHaveCpu bool
+	curCpu   cpuTimes
+	bCurCpu  bool
+	mapKb    map[string]uint64
+	// 리눅스가 아닌 OS(D187): sysctl 값("S"), macOS vm_stat("V")과 페이지 크기, iostat 로 바로 잰 CPU("I")
+	mapSys    map[string]string
+	mapVm     map[string]uint64
+	u64VmPage uint64
+	f64Direct float64
+	bDirect   bool
+	slDf      []string // 이번 표본의 df 줄들("D " 뒤)
+	bDf       bool     // 이번 표본에 df 를 읽었는지(머리줄만 와도)
+	iBlocks   int      // 받은 "E" 수
+	iGood     int      // 값이 하나라도 있었던 표본 수
+}
+
+func newParser() *parser {
+	pParser := &parser{}
+	pParser.resetBlock()
+	return pParser
+}
+
+// resetBlock 은 표본 하나의 값을 비운다(이전 CPU 누적값은 남긴다).
+func (pParser *parser) resetBlock() {
+	pParser.bCurCpu = false
+	pParser.mapKb = map[string]uint64{}
+	pParser.mapSys = map[string]string{}
+	pParser.mapVm = map[string]uint64{}
+	pParser.bDirect = false
+	pParser.slDf, pParser.bDf = nil, false
+}
+
+// feedLine 은 한 줄을 넣는다. 표본이 끝났으면(E) 표본과 true. i64Now 는 그때의 시각(밀리초).
+func (pParser *parser) feedLine(szLine string, i64Now int64) (Sample, bool) {
+	szLine = strings.TrimRight(szLine, "\r\n")
+	switch {
+	case strings.HasPrefix(szLine, "C "):
+		pParser.curCpu, pParser.bCurCpu = parseCpuLine(szLine[2:])
+	case strings.HasPrefix(szLine, "M "):
+		slFields := strings.Fields(szLine[2:])
+		if len(slFields) >= 2 {
+			if u64, errParse := strconv.ParseUint(slFields[1], 10, 64); errParse == nil {
+				pParser.mapKb[slFields[0]] = u64
+			}
+		}
+	case strings.HasPrefix(szLine, "S "):
+		if szName, szValue, bCut := strings.Cut(szLine[2:], ":"); bCut {
+			pParser.mapSys[strings.TrimSpace(szName)] = strings.TrimSpace(szValue)
+		}
+	case strings.HasPrefix(szLine, "V "):
+		pParser.feedVmStat(szLine[2:])
+	case strings.HasPrefix(szLine, "I "):
+		pParser.f64Direct, pParser.bDirect = parseIostatCpu(szLine[2:])
+	case strings.HasPrefix(szLine, "D "):
+		pParser.bDf = true
+		pParser.slDf = append(pParser.slDf, szLine[2:])
+	case szLine == "E":
+		sample := Sample{M_i64At: i64Now, M_f64Cpu: -1, M_f64Mem: -1}
+		// CPU: 누적값(리눅스 /proc/stat·Windows 카운터 "C", FreeBSD kern.cp_time)이면 두 표본의 차이, macOS 는 iostat 가 잰 값 그대로
+		curCpu, bCur := pParser.curCpu, pParser.bCurCpu
+		if !bCur {
+			if szCpTime, bHave := pParser.mapSys["kern.cp_time"]; bHave {
+				curCpu, bCur = parseCpTime(szCpTime)
+			}
+		}
+		if bCur {
+			if pParser.bHaveCpu {
+				if f64, bOk := cpuPercent(pParser.prevCpu, curCpu); bOk {
+					sample.M_f64Cpu = f64
+				}
+			}
+			pParser.prevCpu, pParser.bHaveCpu = curCpu, true
+		} else if pParser.bDirect {
+			sample.M_f64Cpu = pParser.f64Direct
+		}
+		if f64, bOk := memPercent(pParser.mapKb); bOk {
+			sample.M_f64Mem = f64
+		} else if f64, bOk := pParser.otherMemPercent(); bOk {
+			sample.M_f64Mem = f64
+		}
+		pParser.iBlocks++
+		if bCur || sample.M_f64Cpu >= 0 || sample.M_f64Mem >= 0 {
+			pParser.iGood++
+		}
+		if pParser.bDf {
+			sample.M_pDisk = summarizeDisk(pParser.slDf)
+		}
+		pParser.resetBlock()
+		return sample, true
+	}
+	return Sample{}, false
+}
+
+// unsupported 는 표본이 왔는데 값이 하나도 없었는지다(읽는 방법이 없는 OS — AIX·Solaris·장비 셸 등).
+func (pParser *parser) unsupported() bool {
+	return pParser.iBlocks > 0 && pParser.iGood == 0
+}
diff --git a/cli-manager-cr/internal/monitor/realserver_test.go b/cli-manager-cr/internal/monitor/realserver_test.go
new file mode 100644
index 0000000000000000000000000000000000000000..b109c81ee7f7e0985b12e5e05850678445ad8bff
--- /dev/null
+++ b/cli-manager-cr/internal/monitor/realserver_test.go
@@ -0,0 +1,190 @@
+//go:build realserver
+
+package monitor
+
+// 실제 SSH 서버에서 모니터링 명령을 돌려 CPU·메모리·디스크 값이 서버가 직접 보이는 값과 맞는지 확인한다 (D183·D186·D187).
+// 평소 시험에는 들어가지 않는다.
+//
+//	DT_HOST=<서버> DT_USER=<계정> DT_KEY=<개인 키 파일>   (또는 DT_PASS=<비밀번호>)
+//	go test -tags realserver -count=1 -v -run TestRealServer ./internal/monitor/
+
+import (
+	"io"
+	"math"
+	"net"
+	"os"
+	"strconv"
+	"strings"
+	"sync"
+	"testing"
+	"time"
+
+	"golang.org/x/crypto/ssh"
+)
+
+func realDial(t *testing.T) *ssh.Client {
+	t.Helper()
+	szHost, szUser := os.Getenv("DT_HOST"), os.Getenv("DT_USER")
+	if szHost == "" || szUser == "" {
+		t.Skip("DT_HOST·DT_USER 가 없음")
+	}
+	var slAuth []ssh.AuthMethod
+	if szKey := os.Getenv("DT_KEY"); szKey != "" {
+		bKey, errRead := os.ReadFile(szKey)
+		if errRead != nil {
+			t.Fatal(errRead)
+		}
+		signer, errParse := ssh.ParsePrivateKey(bKey)
+		if errParse != nil {
+			t.Fatal(errParse)
+		}
+		slAuth = append(slAuth, ssh.PublicKeys(signer))
+	}
+	if szPass := os.Getenv("DT_PASS"); szPass != "" {
+		slAuth = append(slAuth, ssh.Password(szPass))
+	}
+	if !strings.Contains(szHost, ":") {
+		szHost = net.JoinHostPort(szHost, "22")
+	}
+	client, errDial := ssh.Dial("tcp", szHost, &ssh.ClientConfig{User: szUser, Auth: slAuth,
+		HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 10 * time.Second})
+	if errDial != nil {
+		t.Fatalf("접속 실패: %v", errDial)
+	}
+	t.Cleanup(func() { _ = client.Close() })
+	return client
+}
+
+// realRunner 는 앱의 StartStream 과 같게 명령마다 exec 채널을 하나 연다.
+type realRunner struct {
+	client *ssh.Client
+	mtx    sync.Mutex
+	slCmds []string
+}
+
+func (pRun *realRunner) StartStream(szCommand string) (io.Reader, func(), error) {
+	pRun.mtx.Lock()
+	pRun.slCmds = append(pRun.slCmds, szCommand)
+	pRun.mtx.Unlock()
+	session, errSession := pRun.client.NewSession()
+	if errSession != nil {
+		return nil, nil, errSession
+	}
+	pOut, errPipe := session.StdoutPipe()
+	if errPipe != nil {
+		_ = session.Close()
+		return nil, nil, errPipe
+	}
+	if errStart := session.Start(szCommand); errStart != nil {
+		_ = session.Close()
+		return nil, nil, errStart
+	}
+	var once sync.Once
+	return pOut, func() { once.Do(func() { _ = session.Close() }) }, nil
+}
+
+func realOutput(t *testing.T, client *ssh.Client, szCommand string) string {
+	t.Helper()
+	session, errSession := client.NewSession()
+	if errSession != nil {
+		t.Fatal(errSession)
+	}
+	defer session.Close()
+	bOut, errRun := session.Output(szCommand)
+	if errRun != nil {
+		t.Fatalf("%s: %v", szCommand, errRun)
+	}
+	return string(bOut)
+}
+
+func TestRealServer(t *testing.T) {
+	client := realDial(t)
+	t.Logf("server: %s", strings.TrimSpace(realOutput(t, client, "uname -srm; head -1 /etc/os-release 2>/dev/null")))
+
+	// 1) 관리자 전체 흐름(주기 1초): 유닉스 명령 하나로 표본이 와야 하고 Windows 명령으로 바꾸지 않아야 한다
+	pRun := &realRunner{client: client}
+	pMgr := NewManager(1, func(string) (SessionView, bool) { return SessionView{Runner: pRun}, true }, nil)
+	defer pMgr.RemoveAll()
+	if _, errAdd := pMgr.Add("real"); errAdd != nil {
+		t.Fatal(errAdd)
+	}
+	timeEnd := time.Now().Add(30 * time.Second)
+	var slSamples []Sample
+	for time.Now().Before(timeEnd) {
+		slSamples, _, _ = pMgr.Samples("real")
+		if len(slSamples) >= 4 {
+			break
+		}
+		time.Sleep(200 * time.Millisecond)
+	}
+	slInfo := pMgr.List(false)
+	t.Logf("state=%s samples=%d", slInfo[0].M_szState, len(slSamples))
+	for _, sample := range slSamples {
+		t.Logf("  cpu=%.1f mem=%.1f disk=%v", sample.M_f64Cpu, sample.M_f64Mem, sample.M_pDisk != nil)
+	}
+	if slInfo[0].M_szState != G_cszStateRunning || len(slSamples) < 4 {
+		t.Fatalf("not running: %+v", slInfo)
+	}
+	pRun.mtx.Lock()
+	slCmds := append([]string(nil), pRun.slCmds...)
+	pRun.mtx.Unlock()
+	if len(slCmds) != 1 || !strings.HasPrefix(slCmds[0], "sh -c ") {
+		t.Fatalf("commands = %d, first %.20q", len(slCmds), slCmds[0])
+	}
+	// 시각 간격이 주기(1초)와 비슷한지
+	f64Gap := float64(slSamples[len(slSamples)-1].M_i64At-slSamples[1].M_i64At) / float64(len(slSamples)-2) / 1000
+	t.Logf("평균 간격 %.2fs", f64Gap)
+	if f64Gap < 0.8 || f64Gap > 2.5 {
+		t.Fatalf("interval = %.2fs", f64Gap)
+	}
+	last := slSamples[len(slSamples)-1]
+	if last.M_f64Cpu < 0 || last.M_f64Cpu > 100 || last.M_f64Mem <= 0 || slSamples[0].M_pDisk == nil || len(slSamples[0].M_pDisk.M_slMounts) == 0 {
+		t.Fatalf("values: %+v", slSamples)
+	}
+
+	// 2) 메모리: 서버의 free 가 보이는 available 과 맞는지 (±3%)
+	var u64Total, u64Avail uint64
+	for _, szLine := range strings.Split(realOutput(t, client, "free -k"), "\n") {
+		slFields := strings.Fields(szLine)
+		if len(slFields) >= 7 && slFields[0] == "Mem:" {
+			u64Total, _ = strconv.ParseUint(slFields[1], 10, 64)
+			u64Avail, _ = strconv.ParseUint(slFields[6], 10, 64)
+		}
+	}
+	if u64Total > 0 {
+		f64Free := float64(u64Total-u64Avail) / float64(u64Total) * 100
+		t.Logf("메모리: 모니터 %.1f%% / free %.1f%%", last.M_f64Mem, f64Free)
+		if math.Abs(f64Free-last.M_f64Mem) > 3 {
+			t.Fatalf("memory differs: monitor %.1f vs free %.1f", last.M_f64Mem, f64Free)
+		}
+	}
+
+	// 3) 디스크: 가장 찬 곳이 df -Pk 의 같은 마운트 사용률과 같은지
+	pDisk := slSamples[0].M_pDisk
+	for _, mount := range pDisk.M_slMounts {
+		t.Logf("  disk %s %.0f%% free %d KB / %d KB", mount.M_szMount, mount.M_f64Pct, mount.M_i64FreeKb, mount.M_i64SizeKb)
+	}
+	szDf := realOutput(t, client, "df -Pk "+pDisk.M_slMounts[0].M_szMount+" | tail -n 1")
+	if !strings.Contains(szDf, strconv.Itoa(int(pDisk.M_slMounts[0].M_f64Pct))+"%") {
+		t.Fatalf("df top mount %+v vs %q", pDisk.M_slMounts[0], szDf)
+	}
+
+	// 4) CPU: 서버의 vmstat 1 2 둘째 줄(100 − id)과 대략 맞는지 — 순간값이라 ±15%
+	slVm := strings.Split(strings.TrimSpace(realOutput(t, client, "vmstat 1 2")), "\n")
+	slFields := strings.Fields(slVm[len(slVm)-1])
+	if len(slFields) >= 15 {
+		f64Idle, _ := strconv.ParseFloat(slFields[14], 64)
+		slNow, _, _ := pMgr.Samples("real")
+		f64Cpu := slNow[len(slNow)-1].M_f64Cpu
+		t.Logf("CPU: 모니터 %.1f%% / vmstat %.0f%%", f64Cpu, 100-f64Idle)
+		if math.Abs((100-f64Idle)-f64Cpu) > 15 {
+			t.Fatalf("cpu differs: monitor %.1f vs vmstat %.0f", f64Cpu, 100-f64Idle)
+		}
+	}
+
+	// 5) 멈추면 서버에 반복문이 남지 않는다(채널을 닫으면 sh 가 끝나야 한다)
+	pMgr.RemoveAll()
+	time.Sleep(2 * time.Second)
+	szLeft := realOutput(t, client, `ps -eo args | grep -c "[w]hile :; do case" || true`)
+	t.Logf("남은 반복문: %s", strings.TrimSpace(szLeft))
+}
diff --git a/cli-manager-cr/internal/monitor/wincmd_windows_test.go b/cli-manager-cr/internal/monitor/wincmd_windows_test.go
new file mode 100644
index 0000000000000000000000000000000000000000..36b838c985a56dc1e7080ad0115348fb28adaa6e
--- /dev/null
+++ b/cli-manager-cr/internal/monitor/wincmd_windows_test.go
@@ -0,0 +1,78 @@
+package monitor
+
+// Windows 명령(D187)을 SSH 서버(Win32-OpenSSH)가 하듯 cmd /c 로 이 PC 에서 돌려, 읽은 값을 같은 때의 다른 출처
+// (포맷된 성능 카운터·사용 가능 메모리·논리 디스크)와 비교하고, 출력이 끊기면(채널 닫힘) PowerShell 이 스스로 끝나는지 본다.
+
+import (
+	"bufio"
+	"os/exec"
+	"strconv"
+	"strings"
+	"testing"
+	"time"
+)
+
+func psOut(t *testing.T, szScript string) string {
+	bOut, err := exec.Command("powershell", "-NoProfile", "-Command", szScript).Output()
+	if err != nil {
+		t.Fatal(err)
+	}
+	return strings.TrimSpace(string(bOut))
+}
+
+func TestWindowsCommandValuesAndExit(t *testing.T) {
+	if testing.Short() {
+		t.Skip("short")
+	}
+	cmd := exec.Command("cmd", "/c", WindowsCommand(2))
+	pOut, _ := cmd.StdoutPipe()
+	var bufErr strings.Builder
+	cmd.Stderr = &bufErr
+	if err := cmd.Start(); err != nil {
+		t.Fatal(err)
+	}
+	pParser := newParser()
+	pScan := bufio.NewScanner(pOut)
+	var raw []string
+	var slSamples []Sample
+	for len(slSamples) < 5 && pScan.Scan() {
+		raw = append(raw, pScan.Text())
+		if s, bDone := pParser.feedLine(pScan.Text(), time.Now().UnixMilli()); bDone {
+			slSamples = append(slSamples, s)
+			// 같은 때의 다른 출처: CPU(포맷 카운터, 언어 무관 WMI), 메모리(사용 가능 MB 카운터 = 작업 관리자)
+			ref := psOut(t, `$f=Get-CimInstance Win32_PerfFormattedData_PerfOS_Processor -Filter "Name='_Total'";$m=Get-CimInstance Win32_PerfFormattedData_PerfOS_Memory;$o=Get-CimInstance Win32_OperatingSystem;"$($f.PercentProcessorTime) "+[math]::Round(100*(1-($m.AvailableKBytes/$o.TotalVisibleMemorySize)),1)`)
+			t.Logf("표본 %d: cpu=%.1f mem=%.1f | 비교 cpu=%s mem=%s", len(slSamples), s.M_f64Cpu, s.M_f64Mem, strings.Fields(ref)[0], strings.Fields(ref)[1])
+			if f64Ref, _ := strconv.ParseFloat(strings.Fields(ref)[1], 64); s.M_f64Mem < f64Ref-3 || s.M_f64Mem > f64Ref+3 {
+				t.Fatalf("memory %.1f vs %.1f", s.M_f64Mem, f64Ref)
+			}
+			if len(slSamples) > 1 && (s.M_f64Cpu < 0 || s.M_f64Cpu > 100) {
+				t.Fatalf("cpu = %.1f", s.M_f64Cpu)
+			}
+			if s.M_pDisk != nil {
+				for _, m := range s.M_pDisk.M_slMounts {
+					t.Logf("  disk %s %.0f%% free %d KB / %d KB", m.M_szMount, m.M_f64Pct, m.M_i64FreeKb, m.M_i64SizeKb)
+				}
+				t.Logf("  비교 Get-PSDrive: %s", psOut(t, `Get-CimInstance Win32_LogicalDisk -Filter 'DriveType=3' | % { "$($_.DeviceID) used "+[math]::Round(100*($_.Size-$_.FreeSpace)/$_.Size,1)+"% free "+[int64]($_.FreeSpace/1024)+" KB" }`))
+			}
+		}
+	}
+	t.Logf("첫 출력 줄들:\n%s", strings.Join(raw[:min(len(raw), 6)], "\n"))
+	// 출력을 닫으면(채널 끊김) PowerShell 이 스스로 끝나는지
+	_ = pOut.Close()
+	chDone := make(chan error, 1)
+	go func() { chDone <- cmd.Wait() }()
+	select {
+	case err := <-chDone:
+		t.Logf("출력을 닫은 뒤 끝남: %v", err)
+	case <-time.After(10 * time.Second):
+		_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run() // 이 시험이 띄운 cmd 와 그 아래 PowerShell 만
+		t.Fatalf("출력을 닫아도 PowerShell 이 끝나지 않음, stderr=%q", bufErr.String())
+	}
+	// cmd 가 끝나도 PowerShell 이 남았는지
+	time.Sleep(500 * time.Millisecond)
+	szLeft := psOut(t, `@(Get-CimInstance Win32_Process -Filter "Name='powershell.exe'" | ? { $_.CommandLine -like '*-EncodedCommand*' -and $_.ParentProcessId -eq `+strconv.Itoa(cmd.Process.Pid)+` }).Count`)
+	t.Logf("남은 모니터 PowerShell: %s", szLeft)
+	if n, _ := strconv.Atoi(szLeft); n != 0 {
+		t.Fatal("PowerShell left running")
+	}
+}
diff --git a/cli-manager-cr/internal/monitor/xlsx.go b/cli-manager-cr/internal/monitor/xlsx.go
new file mode 100644
index 0000000000000000000000000000000000000000..3ea9e81bc835b12a6cffd03a43a36d818f31e0c4
--- /dev/null
+++ b/cli-manager-cr/internal/monitor/xlsx.go
@@ -0,0 +1,249 @@
+package monitor
+
+import (
+	"archive/zip"
+	"fmt"
+	"io"
+	"strings"
+	"time"
+)
+
+// WriteXlsx 는 표본을 Excel 통합 문서(.xlsx, 시트 하나)로 쓴다 (D183 "export to excel").
+// 열: 시각(날짜·시각 서식, 이 PC 의 시간대) · CPU (%) · 메모리 (%). 값이 없는 칸은 비운다.
+// 표 오른쪽에 **꺾은선 차트**(CPU 파랑·메모리 초록, 세로 0~100% 25% 간격, 가로 hh:mm:ss)를 넣는다 — 차트는 시트의 데이터 범위를
+// 가리키므로 Excel 에서 값을 고치면 차트도 바뀐다(2026-12-03 사용자 "excel 의 데이터를 이용해서 꺾은선 그래프를", D185).
+// 외부 라이브러리 없이 최소 OOXML(SpreadsheetML + DrawingML 차트)만 쓴다.
+func WriteXlsx(w io.Writer, szSheet string, slHeader [3]string, slSamples []Sample, loc *time.Location) error {
+	if loc == nil {
+		loc = time.Local
+	}
+	pZip := zip.NewWriter(w)
+	files := []xlsxPart{
+		{"[Content_Types].xml", g_cszContentTypes},
+		{"_rels/.rels", g_cszRootRels},
+		{"xl/workbook.xml", fmt.Sprintf(g_cszWorkbook, xmlEscape(sheetName(szSheet)))},
+		{"xl/_rels/workbook.xml.rels", g_cszWorkbookRels},
+		{"xl/styles.xml", g_cszStyles},
+		{"xl/worksheets/sheet1.xml", sheetXml(slHeader, slSamples, loc)},
+	}
+	if len(slSamples) > 0 {
+		files[0].szBody = g_cszContentTypesChart
+		files = append(files,
+			xlsxPart{"xl/worksheets/_rels/sheet1.xml.rels", g_cszSheetRels},
+			xlsxPart{"xl/drawings/drawing1.xml", g_cszDrawing},
+			xlsxPart{"xl/drawings/_rels/drawing1.xml.rels", g_cszDrawingRels},
+			xlsxPart{"xl/charts/chart1.xml", chartXml(sheetName(szSheet), slHeader, slSamples, loc)},
+		)
+	}
+	for _, file := range files {
+		pFile, errCreate := pZip.Create(file.szName)
+		if errCreate != nil {
+			return errCreate
+		}
+		if _, errWrite := io.WriteString(pFile, file.szBody); errWrite != nil {
+			return errWrite
+		}
+	}
+	return pZip.Close()
+}
+
+// xlsxPart 는 통합 문서 안의 파일 하나다.
+type xlsxPart struct {
+	szName string
+	szBody string
+}
+
+// sheetName 은 시트 이름 규칙(31자, []:*?/\ 금지)에 맞춘다.
+func sheetName(sz string) string {
+	sz = strings.Map(func(r rune) rune {
+		if strings.ContainsRune(`[]:*?/\`, r) {
+			return '_'
+		}
+		return r
+	}, strings.TrimSpace(sz))
+	if sz == "" {
+		sz = "monitor"
+	}
+	if r := []rune(sz); len(r) > 31 {
+		sz = string(r[:31])
+	}
+	return sz
+}
+
+// excelSerial 은 시각을 Excel 날짜 일련번호(1900 체계, 1899-12-30 기준 일수)로 바꾼다.
+func excelSerial(t time.Time, loc *time.Location) float64 {
+	tLocal := t.In(loc)
+	tWall := time.Date(tLocal.Year(), tLocal.Month(), tLocal.Day(), tLocal.Hour(), tLocal.Minute(), tLocal.Second(), 0, time.UTC)
+	tBase := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
+	return tWall.Sub(tBase).Hours() / 24
+}
+
+func sheetXml(slHeader [3]string, slSamples []Sample, loc *time.Location) string {
+	var sb strings.Builder
+	sb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
+		`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
+		`<cols><col min="1" max="1" width="21" customWidth="1"/><col min="2" max="3" width="13" customWidth="1"/></cols><sheetData>`)
+	sb.WriteString(`<row r="1">`)
+	for iCol, szHead := range slHeader {
+		fmt.Fprintf(&sb, `<c r="%c1" t="inlineStr" s="2"><is><t>%s</t></is></c>`, 'A'+iCol, xmlEscape(szHead))
+	}
+	sb.WriteString(`</row>`)
+	for iIdx, sample := range slSamples {
+		iRow := iIdx + 2
+		fmt.Fprintf(&sb, `<row r="%d"><c r="A%d" s="1"><v>%.8f</v></c>`, iRow, iRow, excelSerial(time.UnixMilli(sample.M_i64At), loc))
+		if sample.M_f64Cpu >= 0 {
+			fmt.Fprintf(&sb, `<c r="B%d"><v>%.1f</v></c>`, iRow, sample.M_f64Cpu)
+		}
+		if sample.M_f64Mem >= 0 {
+			fmt.Fprintf(&sb, `<c r="C%d"><v>%.1f</v></c>`, iRow, sample.M_f64Mem)
+		}
+		sb.WriteString(`</row>`)
+	}
+	sb.WriteString(`</sheetData>`)
+	if len(slSamples) > 0 {
+		sb.WriteString(`<drawing r:id="rId1"/>`) // 꺾은선 차트(xl/drawings/drawing1.xml)
+	}
+	sb.WriteString(`</worksheet>`)
+	return sb.String()
+}
+
+func xmlEscape(sz string) string {
+	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(sz)
+}
+
+const g_cszContentTypes = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
+	`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
+	`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
+	`<Default Extension="xml" ContentType="application/xml"/>` +
+	`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
+	`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
+	`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` +
+	`</Types>`
+
+const g_cszRootRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
+	`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
+	`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>` +
+	`</Relationships>`
+
+const g_cszWorkbook = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
+	`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
+	`<sheets><sheet name="%s" sheetId="1" r:id="rId1"/></sheets></workbook>`
+
+const g_cszWorkbookRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
+	`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
+	`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>` +
+	`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` +
+	`</Relationships>`
+
+// 서식 0: 기본, 1: 날짜·시각(yyyy-mm-dd hh:mm:ss), 2: 굵게(머리글).
+const g_cszStyles = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
+	`<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
+	`<numFmts count="1"><numFmt numFmtId="164" formatCode="yyyy\-mm\-dd\ hh:mm:ss"/></numFmts>` +
+	`<fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts>` +
+	`<fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills>` +
+	`<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>` +
+	`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
+	`<cellXfs count="3"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>` +
+	`<xf numFmtId="164" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>` +
+	`<xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/></cellXfs>` +
+	`<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles>` +
+	`</styleSheet>`
+
+// ── 꺾은선 차트 (D185) ──────────────────────────────────────────────
+
+// sheetRef 는 수식에 쓰는 시트 이름이다('이름', 작은따옴표는 두 번).
+func sheetRef(szSheet string) string {
+	return "'" + strings.ReplaceAll(szSheet, "'", "''") + "'"
+}
+
+// chartXml 은 시트의 A(시각)·B(CPU)·C(메모리) 열을 가리키는 꺾은선 차트다.
+// 가로축은 글자 축(시각 hh:mm:ss — 초 단위 표본이라, 점이 많으면 건너뛰어 표시). auto=0 으로 Excel 이 날짜 축으로 바꾸지 않게 한다
+// (날짜 축이면 하루 단위로 묶여 모든 점이 한 자리에 몰린다 — Excel 16 으로 확인), 세로축은 0~100% 25% 간격, 빈 칸은 선을 끊는다.
+// 캐시 값(numCache)도 함께 넣어 차트를 다시 계산하지 않는 프로그램에서도 그려지게 한다.
+func chartXml(szSheet string, slHeader [3]string, slSamples []Sample, loc *time.Location) string {
+	iLast := len(slSamples) + 1
+	szRef := xmlEscape(sheetRef(szSheet))
+	iSkip := len(slSamples) / 10
+	if iSkip < 1 {
+		iSkip = 1
+	}
+	var sb strings.Builder
+	sb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
+		`<c:chartSpace xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
+		`<c:roundedCorners val="0"/><c:chart>`)
+	fmt.Fprintf(&sb, `<c:title><c:tx><c:rich><a:bodyPr/><a:p><a:pPr><a:defRPr sz="1200" b="1"/></a:pPr><a:r><a:rPr lang="ko-KR" sz="1200" b="1"/><a:t>%s</a:t></a:r></a:p></c:rich></c:tx><c:overlay val="0"/></c:title>`, xmlEscape(szSheet))
+	sb.WriteString(`<c:autoTitleDeleted val="0"/><c:plotArea><c:layout/><c:lineChart><c:grouping val="standard"/><c:varyColors val="0"/>`)
+	type series struct {
+		iIdx    int
+		szCol   string
+		szName  string
+		szColor string
+		fnValue func(Sample) float64
+	}
+	for _, ser := range []series{
+		{0, "B", slHeader[1], "4F8CFF", func(s Sample) float64 { return s.M_f64Cpu }},
+		{1, "C", slHeader[2], "22C55E", func(s Sample) float64 { return s.M_f64Mem }},
+	} {
+		fmt.Fprintf(&sb, `<c:ser><c:idx val="%d"/><c:order val="%d"/>`, ser.iIdx, ser.iIdx)
+		fmt.Fprintf(&sb, `<c:tx><c:strRef><c:f>%s!$%s$1</c:f><c:strCache><c:ptCount val="1"/><c:pt idx="0"><c:v>%s</c:v></c:pt></c:strCache></c:strRef></c:tx>`,
+			szRef, ser.szCol, xmlEscape(ser.szName))
+		fmt.Fprintf(&sb, `<c:spPr><a:ln w="19050" cap="rnd"><a:solidFill><a:srgbClr val="%s"/></a:solidFill><a:round/></a:ln></c:spPr><c:marker><c:symbol val="none"/></c:marker>`, ser.szColor)
+		fmt.Fprintf(&sb, `<c:cat><c:numRef><c:f>%s!$A$2:$A$%d</c:f><c:numCache><c:formatCode>hh:mm:ss</c:formatCode><c:ptCount val="%d"/>`, szRef, iLast, len(slSamples))
+		for iIdx, sample := range slSamples {
+			fmt.Fprintf(&sb, `<c:pt idx="%d"><c:v>%.8f</c:v></c:pt>`, iIdx, excelSerial(time.UnixMilli(sample.M_i64At), loc))
+		}
+		sb.WriteString(`</c:numCache></c:numRef></c:cat>`)
+		fmt.Fprintf(&sb, `<c:val><c:numRef><c:f>%s!$%s$2:$%s$%d</c:f><c:numCache><c:formatCode>0.0</c:formatCode><c:ptCount val="%d"/>`, szRef, ser.szCol, ser.szCol, iLast, len(slSamples))
+		for iIdx, sample := range slSamples {
+			if f64 := ser.fnValue(sample); f64 >= 0 {
+				fmt.Fprintf(&sb, `<c:pt idx="%d"><c:v>%.1f</c:v></c:pt>`, iIdx, f64)
+			}
+		}
+		sb.WriteString(`</c:numCache></c:numRef></c:val><c:smooth val="0"/></c:ser>`)
+	}
+	sb.WriteString(`<c:marker val="1"/><c:axId val="500000001"/><c:axId val="500000002"/></c:lineChart>`)
+	fmt.Fprintf(&sb, `<c:catAx><c:axId val="500000001"/><c:scaling><c:orientation val="minMax"/></c:scaling><c:delete val="0"/><c:axPos val="b"/>`+
+		`<c:numFmt formatCode="hh:mm:ss" sourceLinked="0"/><c:majorTickMark val="out"/><c:minorTickMark val="none"/><c:tickLblPos val="nextTo"/>`+
+		`<c:crossAx val="500000002"/><c:crosses val="autoZero"/><c:auto val="0"/><c:lblAlgn val="ctr"/><c:lblOffset val="100"/>`+
+		`<c:tickLblSkip val="%d"/><c:tickMarkSkip val="%d"/><c:noMultiLvlLbl val="0"/></c:catAx>`, iSkip, iSkip)
+	sb.WriteString(`<c:valAx><c:axId val="500000002"/><c:scaling><c:orientation val="minMax"/><c:max val="100"/><c:min val="0"/></c:scaling><c:delete val="0"/><c:axPos val="l"/>` +
+		`<c:majorGridlines><c:spPr><a:ln w="6350"><a:solidFill><a:srgbClr val="BFBFBF"/></a:solidFill><a:prstDash val="dash"/></a:ln></c:spPr></c:majorGridlines>` +
+		`<c:numFmt formatCode="0&quot;%&quot;" sourceLinked="0"/><c:majorTickMark val="out"/><c:minorTickMark val="none"/><c:tickLblPos val="nextTo"/>` +
+		`<c:crossAx val="500000001"/><c:crosses val="autoZero"/><c:crossBetween val="between"/><c:majorUnit val="25"/></c:valAx>`)
+	sb.WriteString(`<c:spPr><a:noFill/><a:ln w="9525"><a:solidFill><a:srgbClr val="7F7F7F"/></a:solidFill></a:ln></c:spPr>`) // 그림 영역 외곽선
+	sb.WriteString(`</c:plotArea><c:legend><c:legendPos val="b"/><c:overlay val="0"/></c:legend><c:plotVisOnly val="1"/><c:dispBlanksAs val="gap"/></c:chart></c:chartSpace>`)
+	return sb.String()
+}
+
+const g_cszContentTypesChart = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
+	`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
+	`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
+	`<Default Extension="xml" ContentType="application/xml"/>` +
+	`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
+	`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
+	`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` +
+	`<Override PartName="/xl/drawings/drawing1.xml" ContentType="application/vnd.openxmlformats-officedocument.drawing+xml"/>` +
+	`<Override PartName="/xl/charts/chart1.xml" ContentType="application/vnd.openxmlformats-officedocument.drawingml.chart+xml"/>` +
+	`</Types>`
+
+const g_cszSheetRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
+	`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
+	`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/drawing" Target="../drawings/drawing1.xml"/>` +
+	`</Relationships>`
+
+const g_cszDrawingRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
+	`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
+	`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/chart" Target="../charts/chart1.xml"/>` +
+	`</Relationships>`
+
+// g_cszDrawing 은 차트를 표 오른쪽(E2 ~ S24)에 둔다.
+const g_cszDrawing = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
+	`<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">` +
+	`<xdr:twoCellAnchor editAs="oneCell">` +
+	`<xdr:from><xdr:col>4</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>1</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from>` +
+	`<xdr:to><xdr:col>19</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>24</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:to>` +
+	`<xdr:graphicFrame macro=""><xdr:nvGraphicFramePr><xdr:cNvPr id="2" name="Chart 1"/><xdr:cNvGraphicFramePr/></xdr:nvGraphicFramePr>` +
+	`<xdr:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/></xdr:xfrm>` +
+	`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/chart">` +
+	`<c:chart xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" r:id="rId1"/>` +
+	`</a:graphicData></a:graphic></xdr:graphicFrame><xdr:clientData/></xdr:twoCellAnchor></xdr:wsDr>`
diff --git a/cli-manager-cr/internal/sshconn/exec.go b/cli-manager-cr/internal/sshconn/exec.go
index c61a983d919a9ffc996fd52f12d821a9c41287ff..adfbc9ceeef6e6475a839bc63bba37a605f7bfd0 100644
--- a/cli-manager-cr/internal/sshconn/exec.go
+++ b/cli-manager-cr/internal/sshconn/exec.go
@@ -3,6 +3,7 @@ package sshconn
 import (
 	"bytes"
 	"errors"
+	"io"
 	"sync"
 	"time"
 )
@@ -69,3 +70,25 @@ func (pConn *Conn) OutputTimeout(szCommand string, durTimeout time.Duration) ([]
 		return nil, ErrExecTimeout
 	}
 }
+
+// StartStream 은 이 연결에서 터미널 채널과 별개의 exec 채널로 **끝나지 않는** 명령을 시작하고 표준 출력을 돌려준다.
+// 서버 모니터링(behavior/monitor.md, D183)이 주기마다 값을 내보내는 셸 반복문에 쓴다.
+// fnStop 은 채널을 닫는다 — 원격 반복문은 다음에 쓰다가 끝난다. 채널 열기가 거부되면(MaxSessions 1 등) 그 오류.
+func (pConn *Conn) StartStream(szCommand string) (io.Reader, func(), error) {
+	session, errSession := pConn.Client.NewSession()
+	if errSession != nil {
+		return nil, nil, errSession
+	}
+	pOut, errPipe := session.StdoutPipe()
+	if errPipe != nil {
+		_ = session.Close()
+		return nil, nil, errPipe
+	}
+	if errStart := session.Start(szCommand); errStart != nil {
+		_ = session.Close()
+		return nil, nil, errStart
+	}
+	var onceStop sync.Once
+	fnStop := func() { onceStop.Do(func() { _ = session.Close() }) }
+	return pOut, fnStop, nil
+}
diff --git a/cli-manager-cr/internal/sshconn/keygen_test.go b/cli-manager-cr/internal/sshconn/keygen_test.go
index d8d11f4523af5a5c3360aa68e966ef94ed854b81..27752543a4055c37326b7008a2c26fbda91f1b8b 100644
--- a/cli-manager-cr/internal/sshconn/keygen_test.go
+++ b/cli-manager-cr/internal/sshconn/keygen_test.go
@@ -11,7 +11,10 @@ import (
 	"strings"
 	"testing"
 
+	"dariterm/internal/monitor"
 	"golang.org/x/crypto/ssh"
+	"sync"
+	"time"
 )
 
 func TestGenerateKeyEd25519ParsesAndMatchesPublic(t *testing.T) {
@@ -211,3 +214,51 @@ func TestInstallPublicKeyReportsServerError(t *testing.T) {
 		t.Fatal("실패를 알려야 한다")
 	}
 }
+
+// TestStartStreamMonitor 는 실제 SSH exec 채널 위에서 모니터링 명령(셸 반복문)을 돌려 CPU·메모리 표본이 오는지 본다 (D183).
+// 이 PC 의 sh 가 /proc/stat·/proc/meminfo 를 주지 않으면(리눅스·Git Bash 가 아니면) 건너뛴다.
+func TestStartStreamMonitor(t *testing.T) {
+	if _, errLook := exec.LookPath("sh"); errLook != nil {
+		t.Skip("sh 가 없다")
+	}
+	if bOut, errProc := exec.Command("sh", "-c", "head -1 /proc/stat").Output(); errProc != nil || !strings.HasPrefix(string(bOut), "cpu") {
+		t.Skip("/proc/stat 이 없다")
+	}
+	client, stop := startExecServer(t, filepath.ToSlash(t.TempDir()))
+	defer stop()
+	pConn := &Conn{Client: client}
+	var samples []monitor.Sample
+	var mtxSamples sync.Mutex
+	pMgr := monitor.NewManager(1, func(string) (monitor.SessionView, bool) {
+		return monitor.SessionView{M_szTitle: "local-sh", Runner: pConn}, true
+	}, func(szEvent string, anyData ...any) {
+		if szEvent == "monitor.sample" && len(anyData) == 2 {
+			mtxSamples.Lock()
+			samples = append(samples, anyData[1].(monitor.Sample))
+			mtxSamples.Unlock()
+		}
+	})
+	if _, errAdd := pMgr.Add("s"); errAdd != nil {
+		t.Fatal(errAdd)
+	}
+	defer pMgr.RemoveAll()
+	tEnd := time.Now().Add(10 * time.Second)
+	for time.Now().Before(tEnd) {
+		mtxSamples.Lock()
+		iCount := len(samples)
+		mtxSamples.Unlock()
+		if iCount >= 3 {
+			break
+		}
+		time.Sleep(100 * time.Millisecond)
+	}
+	mtxSamples.Lock()
+	defer mtxSamples.Unlock()
+	if len(samples) < 3 {
+		t.Fatalf("samples = %+v", samples)
+	}
+	if samples[0].M_f64Cpu != -1 || samples[2].M_f64Cpu < 0 || samples[2].M_f64Cpu > 100 || samples[2].M_f64Mem <= 0 || samples[2].M_f64Mem > 100 {
+		t.Fatalf("values = %+v", samples)
+	}
+	t.Logf("samples: %+v", samples)
+}
diff --git a/cli-manager-cr/internal/store/store.go b/cli-manager-cr/internal/store/store.go
index a480af7074b13160f6c5b7a3007a91e478ebd2d7..b688702c566fd99fb07c7a2a1d7ad5356ec6c575 100644
--- a/cli-manager-cr/internal/store/store.go
+++ b/cli-manager-cr/internal/store/store.go
@@ -77,6 +77,8 @@ var g_mapSettingsDefault = map[string]any{
 	"usageSince":       0,
 	"licenseKey":       "",
 	"domainNoticeDone": false,
+	// D183: 서버 모니터링 주기(초, 1~60). 모니터 창의 칸마다 이 주기로 CPU·메모리를 읽는다 (behavior/monitor.md).
+	"monitorIntervalSec": 5,
 }
 
 // g_slArrayKeys 는 값이 항상 배열이어야 하는 최상위 키다 (data/store.md §1).
diff --git a/cli-manager-cr/locales/README.md b/cli-manager-cr/locales/README.md
index c30514b0b8fe35fd24d0759bd767187f2eb0ce39..57528663438864eaecf48723e735ee052caa67d9 100644
--- a/cli-manager-cr/locales/README.md
+++ b/cli-manager-cr/locales/README.md
@@ -15,4 +15,4 @@ DariTerm 화면과 안내 문구의 언어별 파일입니다(결정 D75, 명세
 - 꾸밈은 `<b>굵게</b>`, `<k>키·입력 예시</k>` 만 쓴다.
 - 새 문구: `ko.json` 에 키를 추가하고 **10개 파일 모두에** 같은 키를 넣는다. 빠지거나 자리표시자가 다르면 테스트가 실패한다
   (`frontend: npx vitest run src/i18n`, `go test ./internal/i18n`).
-- 고친 뒤 `wails build` 하면 실행 파일에 들어간다.
+- 고친 뒤 `tools/build.ps1`(= `make app`) 로 빌드하면 실행 파일에 들어간다.
diff --git a/cli-manager-cr/locales/de.json b/cli-manager-cr/locales/de.json
index 566eca808f30c33e5feaa38aad1463c889afa7b1..ac1600604d01baff3c8e99d1ee8c62bcb56a0388 100644
--- a/cli-manager-cr/locales/de.json
+++ b/cli-manager-cr/locales/de.json
@@ -191,6 +191,33 @@
   "conn.autoReconnectDesc": "Bis zu 5 Versuche mit wachsenden Abständen von 2, 4, 8, 16 und 30 Sekunden",
   "conn.restoreLayout": "Letzte Anordnung wiederherstellen",
   "conn.restoreLayoutDesc": "Speichert beim Beenden offene Tabs und die Anordnung und verbindet beim nächsten Start erneut. Passwörter und Bildschirminhalte werden nicht gespeichert, einmalige SSH-Verbindungen außerhalb der Liste nicht wiederhergestellt",
+  "mon.tool": "Servermonitor",
+  "mon.toolOpenTitle": "Servermonitor-Fenster öffnen",
+  "mon.toolCloseTitle": "Servermonitor-Fenster schließen",
+  "mon.paneAdd": "Diesen Server überwachen (CPU und Speicher)",
+  "mon.paneOn": "Wird überwacht — klicken, um das Monitorfenster nach vorne zu holen",
+  "mon.paneNeedConnect": "Kann nach dem Verbinden überwacht werden",
+  "mon.fullTitle": "Überwachung",
+  "mon.full": "Es können höchstens {max} Server überwacht werden. Schließen Sie im Monitorfenster einen anderen Server und versuchen Sie es erneut.",
+  "mon.already": "{name} wird bereits überwacht. Pro Server ist nur eine Überwachung möglich.",
+  "mon.closeTitle": "Monitorfenster schließen",
+  "mon.closeAsk": "Alle {count} Überwachungen beenden und das Fenster schließen?",
+  "mon.closeOk": "Beenden und schließen",
+  "mon.sessionCloseTitle": "Überwachtes Fenster",
+  "mon.sessionCloseAsk": "{name} wird überwacht. Beim Schließen des Fensters endet auch die Überwachung. Schließen?",
+  "mon.sessionCloseOk": "Schließen",
+  "mon.mem": "Speicher",
+  "mon.diskTitle": "Festplattenbelegung (jede Minute gelesen)",
+  "mon.diskRow": "{mount}  {pct}% · {free} frei von {size}",
+  "mon.tip": "{time} · CPU {cpu} · Speicher {mem}",
+  "mon.export": "Nach Excel exportieren (letzte Stunde)",
+  "mon.remove": "Überwachung beenden",
+  "mon.empty": "Leer — klicken Sie auf das Monitorsymbol in der Kopfzeile eines SSH-Fensters",
+  "mon.stateWaiting": "Warte auf die Verbindung…",
+  "mon.stateRefused": "Der Server erlaubt keinen weiteren Kanal (MaxSessions) — neuer Versuch läuft",
+  "mon.stateUnsupported": "Das Betriebssystem dieses Servers kann nicht überwacht werden (nur Linux, macOS, FreeBSD und Windows)",
+  "mon.intervalLabel": "Intervall des Servermonitors (Sekunden)",
+  "mon.intervalHelp": "Jeder Server im Monitorfenster wird in diesem Abstand gelesen (1–60, Standard 5)",
   "conn.sessionLog": "Terminalausgabe protokollieren",
   "conn.sessionLogDesc": "Speichert die Terminalausgabe als Textdatei (offene Verbindungen werden ab dem Einschalten mit aufgezeichnet)",
   "conn.logKeepDays": "Sitzungsprotokolle aufbewahren (Tage)",
@@ -1099,6 +1126,15 @@
   "be.os.timeout": "Kein Ergebnis innerhalb von 5 Sekunden. An einer Shell-Eingabeaufforderung erneut versuchen (Geräte ohne Shell können nicht gelesen werden)",
   "be.os.unknown": "Das Betriebssystem ließ sich aus der Ausgabe nicht erkennen",
   "be.os.changed": "Server-Betriebssystem geändert: {old} → {new}",
+  "be.mon.windowTitle": "DariTerm — Servermonitor",
+  "be.mon.closeAsk": "Alle {count} Überwachungen beenden und das Fenster schließen?",
+  "be.mon.closeOk": "Beenden und schließen",
+  "be.mon.exportTitle": "Überwachungsdaten exportieren",
+  "be.mon.colTime": "Zeit",
+  "be.mon.colCpu": "CPU (%)",
+  "be.mon.colMem": "Speicher (%)",
+  "be.mon.notSsh": "Nur SSH-Verbindungen können überwacht werden",
+  "be.mon.full": "Es können höchstens {max} Server überwacht werden",
   "be.xm.busy": "Eine andere Dateiübertragung läuft",
   "be.xm.waitReceiver": "XMODEM senden: {name} — starten Sie den Empfang am Gerät (Strg+C bricht ab)",
   "be.xm.waitSender": "XMODEM empfangen: {name} — starten Sie das Senden am Gerät (Strg+C bricht ab)",
diff --git a/cli-manager-cr/locales/en.json b/cli-manager-cr/locales/en.json
index ce5c10aa0a98be3cb7bf1d0371be6ffe4275f735..aa223ff3b90f04985cfb7676918321f3c017aef2 100644
--- a/cli-manager-cr/locales/en.json
+++ b/cli-manager-cr/locales/en.json
@@ -191,6 +191,33 @@
   "conn.autoReconnectDesc": "Retries up to 5 times at growing intervals of 2, 4, 8, 16 and 30 seconds",
   "conn.restoreLayout": "Restore last layout",
   "conn.restoreLayoutDesc": "Saves open tabs and pane layout on exit and reconnects to the same servers next time. Passwords and screen contents are not saved, and one-off SSH connections not in the list are not restored",
+  "mon.tool": "Server monitor",
+  "mon.toolOpenTitle": "Open the server monitor window",
+  "mon.toolCloseTitle": "Close the server monitor window",
+  "mon.paneAdd": "Monitor this server (CPU and memory)",
+  "mon.paneOn": "Monitoring — click to bring the monitor window to the front",
+  "mon.paneNeedConnect": "Can be monitored once connected",
+  "mon.fullTitle": "Monitoring",
+  "mon.full": "You can monitor up to {max} servers. Close another server in the monitor window and try again.",
+  "mon.already": "{name} is already being monitored. Each server can have only one monitor.",
+  "mon.closeTitle": "Close monitor window",
+  "mon.closeAsk": "Stop all {count} monitors and close the window?",
+  "mon.closeOk": "Stop and close",
+  "mon.sessionCloseTitle": "Monitored pane",
+  "mon.sessionCloseAsk": "{name} is being monitored. Closing the pane also stops monitoring. Close it?",
+  "mon.sessionCloseOk": "Close",
+  "mon.mem": "Memory",
+  "mon.diskTitle": "Disk usage (read every minute)",
+  "mon.diskRow": "{mount}  {pct}% · {free} free of {size}",
+  "mon.tip": "{time} · CPU {cpu} · Memory {mem}",
+  "mon.export": "Export to Excel (last hour)",
+  "mon.remove": "Stop monitoring",
+  "mon.empty": "Empty — click the monitor icon on an SSH pane header",
+  "mon.stateWaiting": "Waiting for the connection…",
+  "mon.stateRefused": "The server does not allow another channel (MaxSessions) — retrying",
+  "mon.stateUnsupported": "This server's OS cannot be monitored (Linux, macOS, FreeBSD and Windows only)",
+  "mon.intervalLabel": "Server monitor interval (seconds)",
+  "mon.intervalHelp": "Each server in the monitor window is read at this interval (1–60, default 5)",
   "conn.sessionLog": "Log terminal output",
   "conn.sessionLogDesc": "Saves terminal output to text files (open connections start recording when you turn this on)",
   "conn.logKeepDays": "Keep session logs (days)",
@@ -1099,6 +1126,15 @@
   "be.os.timeout": "No result within 5 seconds. Try again at a shell prompt (devices without a shell cannot be read)",
   "be.os.unknown": "Could not tell the OS from the output",
   "be.os.changed": "Server OS changed: {old} → {new}",
+  "be.mon.windowTitle": "DariTerm — Server monitor",
+  "be.mon.closeAsk": "Stop all {count} monitors and close the window?",
+  "be.mon.closeOk": "Stop and close",
+  "be.mon.exportTitle": "Export monitoring data",
+  "be.mon.colTime": "Time",
+  "be.mon.colCpu": "CPU (%)",
+  "be.mon.colMem": "Memory (%)",
+  "be.mon.notSsh": "Only SSH connections can be monitored",
+  "be.mon.full": "You can monitor up to {max} servers",
   "be.xm.busy": "Another file transfer is in progress",
   "be.xm.waitReceiver": "XMODEM send: {name} — start receiving on the device (Ctrl+C to cancel)",
   "be.xm.waitSender": "XMODEM receive: {name} — start sending on the device (Ctrl+C to cancel)",
diff --git a/cli-manager-cr/locales/es.json b/cli-manager-cr/locales/es.json
index 56ba4f7afdcfa34745588fb3fdda444d7553ddb0..be6cc7effe61f1a5acfa22d762df0ac2e0622b3e 100644
--- a/cli-manager-cr/locales/es.json
+++ b/cli-manager-cr/locales/es.json
@@ -191,6 +191,33 @@
   "conn.autoReconnectDesc": "Hasta 5 intentos con intervalos crecientes de 2, 4, 8, 16 y 30 segundos",
   "conn.restoreLayout": "Restaurar la última disposición",
   "conn.restoreLayoutDesc": "Guarda las pestañas y la disposición al salir y vuelve a conectar a los mismos servidores la próxima vez. No guarda contraseñas ni el contenido de la pantalla, y no restaura conexiones SSH puntuales que no estén en la lista",
+  "mon.tool": "Monitor de servidores",
+  "mon.toolOpenTitle": "Abrir la ventana del monitor",
+  "mon.toolCloseTitle": "Cerrar la ventana del monitor",
+  "mon.paneAdd": "Supervisar este servidor (CPU y memoria)",
+  "mon.paneOn": "En supervisión: haga clic para traer al frente la ventana del monitor",
+  "mon.paneNeedConnect": "Se puede supervisar una vez conectado",
+  "mon.fullTitle": "Supervisión",
+  "mon.full": "Puede supervisar hasta {max} servidores. Cierre otro servidor en la ventana del monitor e inténtelo de nuevo.",
+  "mon.already": "{name} ya se está supervisando. Cada servidor solo puede tener una supervisión.",
+  "mon.closeTitle": "Cerrar la ventana del monitor",
+  "mon.closeAsk": "¿Detener las {count} supervisiones y cerrar la ventana?",
+  "mon.closeOk": "Detener y cerrar",
+  "mon.sessionCloseTitle": "Panel supervisado",
+  "mon.sessionCloseAsk": "{name} se está supervisando. Al cerrar el panel también se detiene la supervisión. ¿Cerrarlo?",
+  "mon.sessionCloseOk": "Cerrar",
+  "mon.mem": "Memoria",
+  "mon.diskTitle": "Uso del disco (leído cada minuto)",
+  "mon.diskRow": "{mount}  {pct}% · {free} libres de {size}",
+  "mon.tip": "{time} · CPU {cpu} · Memoria {mem}",
+  "mon.export": "Exportar a Excel (última hora)",
+  "mon.remove": "Detener supervisión",
+  "mon.empty": "Vacío: haga clic en el icono del monitor en el encabezado de un panel SSH",
+  "mon.stateWaiting": "Esperando la conexión…",
+  "mon.stateRefused": "El servidor no permite otro canal (MaxSessions): reintentando",
+  "mon.stateUnsupported": "No se puede supervisar el sistema operativo de este servidor (solo Linux, macOS, FreeBSD y Windows)",
+  "mon.intervalLabel": "Intervalo del monitor (segundos)",
+  "mon.intervalHelp": "Cada servidor de la ventana del monitor se lee con este intervalo (1–60, 5 por defecto)",
   "conn.sessionLog": "Registrar la salida del terminal",
   "conn.sessionLogDesc": "Guarda la salida del terminal en archivos de texto (las conexiones abiertas se registran desde que se activa)",
   "conn.logKeepDays": "Conservar registros de sesión (días)",
@@ -1099,6 +1126,15 @@
   "be.os.timeout": "Sin resultado en 5 segundos. Inténtelo de nuevo en un prompt del shell (los dispositivos sin shell no se pueden leer)",
   "be.os.unknown": "No se pudo determinar el SO a partir de la salida",
   "be.os.changed": "El SO del servidor cambió: {old} → {new}",
+  "be.mon.windowTitle": "DariTerm — Monitor de servidores",
+  "be.mon.closeAsk": "¿Detener las {count} supervisiones y cerrar la ventana?",
+  "be.mon.closeOk": "Detener y cerrar",
+  "be.mon.exportTitle": "Exportar datos de supervisión",
+  "be.mon.colTime": "Hora",
+  "be.mon.colCpu": "CPU (%)",
+  "be.mon.colMem": "Memoria (%)",
+  "be.mon.notSsh": "Solo se pueden supervisar conexiones SSH",
+  "be.mon.full": "Puede supervisar hasta {max} servidores",
   "be.xm.busy": "Hay otra transferencia de archivos en curso",
   "be.xm.waitReceiver": "Envío XMODEM: {name} — inicie la recepción en el dispositivo (Ctrl+C para cancelar)",
   "be.xm.waitSender": "Recepción XMODEM: {name} — inicie el envío en el dispositivo (Ctrl+C para cancelar)",
diff --git a/cli-manager-cr/locales/fr.json b/cli-manager-cr/locales/fr.json
index ed12d3e812018f561ae91dc012fb35a0b58db4bc..6f146224466ccbf66ab359db2bb7ce49b700246a 100644
--- a/cli-manager-cr/locales/fr.json
+++ b/cli-manager-cr/locales/fr.json
@@ -191,6 +191,33 @@
   "conn.autoReconnectDesc": "Jusqu’à 5 tentatives à intervalles croissants de 2, 4, 8, 16 et 30 secondes",
   "conn.restoreLayout": "Restaurer la dernière disposition",
   "conn.restoreLayoutDesc": "Enregistre les onglets et la disposition à la fermeture et se reconnecte aux mêmes serveurs au prochain lancement. Les mots de passe et le contenu de l’écran ne sont pas enregistrés, et les connexions SSH ponctuelles hors liste ne sont pas restaurées",
+  "mon.tool": "Moniteur de serveurs",
+  "mon.toolOpenTitle": "Ouvrir la fenêtre du moniteur",
+  "mon.toolCloseTitle": "Fermer la fenêtre du moniteur",
+  "mon.paneAdd": "Surveiller ce serveur (CPU et mémoire)",
+  "mon.paneOn": "Surveillé — cliquer pour afficher la fenêtre du moniteur",
+  "mon.paneNeedConnect": "Peut être surveillé une fois connecté",
+  "mon.fullTitle": "Surveillance",
+  "mon.full": "Vous pouvez surveiller au plus {max} serveurs. Fermez un autre serveur dans la fenêtre du moniteur et réessayez.",
+  "mon.already": "{name} est déjà surveillé. Chaque serveur ne peut avoir qu'une seule surveillance.",
+  "mon.closeTitle": "Fermer la fenêtre du moniteur",
+  "mon.closeAsk": "Arrêter les {count} surveillances et fermer la fenêtre ?",
+  "mon.closeOk": "Arrêter et fermer",
+  "mon.sessionCloseTitle": "Volet surveillé",
+  "mon.sessionCloseAsk": "{name} est surveillé. Fermer le volet arrête aussi la surveillance. Le fermer ?",
+  "mon.sessionCloseOk": "Fermer",
+  "mon.mem": "Mémoire",
+  "mon.diskTitle": "Utilisation du disque (lue chaque minute)",
+  "mon.diskRow": "{mount}  {pct}% · {free} libres sur {size}",
+  "mon.tip": "{time} · CPU {cpu} · Mémoire {mem}",
+  "mon.export": "Exporter vers Excel (dernière heure)",
+  "mon.remove": "Arrêter la surveillance",
+  "mon.empty": "Vide — cliquez sur l'icône du moniteur dans l'en-tête d'un volet SSH",
+  "mon.stateWaiting": "En attente de la connexion…",
+  "mon.stateRefused": "Le serveur n'autorise pas d'autre canal (MaxSessions) — nouvelle tentative",
+  "mon.stateUnsupported": "Le système de ce serveur ne peut pas être surveillé (Linux, macOS, FreeBSD et Windows uniquement)",
+  "mon.intervalLabel": "Intervalle du moniteur (secondes)",
+  "mon.intervalHelp": "Chaque serveur de la fenêtre du moniteur est lu à cet intervalle (1–60, 5 par défaut)",
   "conn.sessionLog": "Journaliser la sortie du terminal",
   "conn.sessionLogDesc": "Enregistre la sortie du terminal dans des fichiers texte (les connexions ouvertes sont enregistrées dès l'activation)",
   "conn.logKeepDays": "Conserver les journaux de session (jours)",
@@ -1099,6 +1126,15 @@
   "be.os.timeout": "Aucun résultat en 5 secondes. Réessayez à une invite du shell (les appareils sans shell ne peuvent pas être lus)",
   "be.os.unknown": "Impossible de déterminer l’OS à partir de la sortie",
   "be.os.changed": "L’OS du serveur a changé : {old} → {new}",
+  "be.mon.windowTitle": "DariTerm — Moniteur de serveurs",
+  "be.mon.closeAsk": "Arrêter les {count} surveillances et fermer la fenêtre ?",
+  "be.mon.closeOk": "Arrêter et fermer",
+  "be.mon.exportTitle": "Exporter les données de surveillance",
+  "be.mon.colTime": "Heure",
+  "be.mon.colCpu": "CPU (%)",
+  "be.mon.colMem": "Mémoire (%)",
+  "be.mon.notSsh": "Seules les connexions SSH peuvent être surveillées",
+  "be.mon.full": "Vous pouvez surveiller au plus {max} serveurs",
   "be.xm.busy": "Un autre transfert de fichier est en cours",
   "be.xm.waitReceiver": "Envoi XMODEM : {name} — lancez la réception sur l’appareil (Ctrl+C pour annuler)",
   "be.xm.waitSender": "Réception XMODEM : {name} — lancez l’envoi sur l’appareil (Ctrl+C pour annuler)",
diff --git a/cli-manager-cr/locales/help/en.md b/cli-manager-cr/locales/help/en.md
index 9b7afc35ceffdc6a7983340f423575fb17c42486..a79b01cd1d4883bdc1ed7f99655549b0f8c7dd21 100644
--- a/cli-manager-cr/locales/help/en.md
+++ b/cli-manager-cr/locales/help/en.md
@@ -321,6 +321,19 @@ Turn it on in Settings > **Logs**.
 - Timestamp each line, keep ANSI as received (with colors), flush interval, retention (old files are deleted automatically).
 - Connections already open start logging from that moment.
 
+## Server monitor {#monitor}
+
+Watch **CPU and memory usage** of servers connected over SSH (Linux, macOS, FreeBSD, Windows) as line charts in a separate window — up to 6 servers at once.
+
+- Click the **monitor icon** on an SSH pane header (next to the server OS, a heartbeat shape) to put that server in the first free slot of the monitor window and open it. If all 6 slots are in use you only get a notice — close another server with ✕ in the monitor window and try again.
+- The same icon in the top-left icon row opens and closes the monitor window. Closing it stops all monitors (you are asked first if any are running).
+- Values are read every Settings > Connection > **Server monitor interval** (1–60 seconds, default 5) and only the **last hour** is kept. CPU is usage across all cores; memory is real usage excluding cache (0–100%).
+- Each slot draws CPU (blue) and memory (green) in one chart, and the current values on the slot header use the same colors. Hover over a chart to see the time and percentages. The **Excel icon** on a slot header saves the last hour to an `.xlsx` file.
+- **Disk usage**: the slot header shows only the fullest disk, like `/var 93%` (read about once a minute) — orange at 80% or more, red at 90% or more. Hover over it to see usage and free space for every disk.
+- **Magnetic docking**: drag the monitor window close to an edge of the main window and release to dock it there. Docked left or right, servers stack vertically one per row; docked at the top or bottom, they line up horizontally. A docked window follows the main window as it moves or resizes. Drag it away to undock and return to the 6-slot grid.
+- Nothing is typed into the terminal while reading — it uses a separate channel on the connection, so servers that allow only one channel (MaxSessions 1) cannot be monitored. The server OS is detected automatically and read with commands for that OS — Linux, macOS, FreeBSD and Windows (OpenSSH server) only.
+- Closing a monitored pane asks first and stops its monitor. Closing the DariTerm main window also closes the monitor window.
+
 ## Importing from other apps {#import}
 
 **[Import]** in the sidebar. Check what you want and click [Import n].
@@ -381,7 +394,7 @@ Settings (the gear) are saved as soon as you change them.
 | Shortcuts | Key per command, use shortcuts |
 | Output rules | Keyword highlighting, output triggers, Windows notifications |
 | File transfer | Server folder for uploaded images, upload cleanup, temp folder for server-to-server copy, ZMODEM |
-| Connection | Reconnect when disconnected, restore last layout |
+| Connection | Reconnect when disconnected, restore last layout, server monitor interval |
 | Logs | Output log and its options |
 | git sync / Security / Backup / About | Sync; auto lock, Windows sign-in, saved accounts; backup; version, license, update check |
 
diff --git a/cli-manager-cr/locales/help/ko.md b/cli-manager-cr/locales/help/ko.md
index d769821a45e1de14f340ab1aaddcffd471de2b83..75618a4b4891b52893af0e16a8acb28545682459 100644
--- a/cli-manager-cr/locales/help/ko.md
+++ b/cli-manager-cr/locales/help/ko.md
@@ -321,6 +321,19 @@ systemctl restart {{서비스}} --no-block {{옵션:-q}}
 - 줄마다 시각 붙이기, ANSI 그대로 저장(색까지), 내려 쓰기 주기, 보관 기간(지난 파일 자동 삭제).
 - 켜면 이미 열린 연결도 그때부터 기록합니다.
 
+## 서버 모니터링 {#monitor}
+
+SSH 로 접속한 서버(Linux·macOS·FreeBSD·Windows)의 **CPU·메모리 사용률**을 별도 창에서 꺾은선으로 봅니다. 최대 6대까지 함께 봅니다.
+
+- SSH 창 머리글의 **모니터 아이콘**(서버 OS 옆, 심전도 모양)을 누르면 그 서버가 모니터링 창의 빈 첫 칸에 들어가고 창이 뜹니다. 6대가 차 있으면 알림만 뜹니다 — 모니터링 창에서 다른 서버의 ✕ 를 누른 뒤 다시 하세요.
+- 왼쪽 위 아이콘 줄의 같은 아이콘으로 모니터링 창을 열고 닫습니다. 닫으면 모든 모니터링이 멈춥니다(모니터링이 있으면 먼저 묻습니다).
+- 값은 설정 > 연결 > **서버 모니터링 주기**(1~60초, 기본 5초)마다 읽고 **최근 1시간**만 보관합니다. CPU 는 모든 코어를 합친 사용률, 메모리는 캐시를 뺀 실제 사용량 기준입니다(0~100%).
+- 칸마다 그래프 하나에 CPU(파랑)·메모리(초록) 두 선을 그리고, 칸 머리의 지금 값도 같은 색으로 보입니다. 그래프에 마우스를 올리면 그때의 시각과 % 가 보입니다. 칸 머리의 **Excel 아이콘**으로 최근 1시간 값을 `.xlsx` 로 저장합니다.
+- **디스크 용량**: 칸 머리에 가장 많이 찬 디스크 하나만 `/var 93%` 처럼 보입니다(약 1분마다 읽음). 80% 이상이면 주황, 90% 이상이면 빨강입니다. 마우스를 올리면 모든 디스크의 사용률과 남은 용량이 보입니다.
+- **자석 붙이기**: 모니터링 창을 본창 가장자리 가까이 끌어 놓으면 그쪽에 붙습니다. 좌우에 붙이면 서버가 한 줄씩 세로로, 위아래에 붙이면 가로로 늘어서고, 본창을 옮기거나 크기를 바꾸면 따라갑니다. 멀리 끌어 놓으면 떨어져 6칸 배치로 돌아갑니다.
+- 읽는 동안 터미널 창에는 아무것도 입력되지 않습니다 — 터미널과 별개의 연결 통로를 씁니다. 그래서 통로를 하나만 허용하는 서버(MaxSessions 1)는 모니터링할 수 없습니다. 서버 OS 는 자동으로 알아보고 그 OS 에 맞는 명령으로 읽습니다 — Linux·macOS·FreeBSD·Windows(OpenSSH 서버) 만 됩니다.
+- 모니터링 중인 창을 닫으면 먼저 묻고, 닫으면 그 모니터링도 멈춥니다. DariTerm 본창을 닫으면 모니터링 창도 함께 닫힙니다.
+
 ## 다른 프로그램에서 가져오기 {#import}
 
 사이드바 **[가져오기]**. 찾은 항목을 체크하고 [n개 가져오기].
@@ -381,7 +394,7 @@ systemctl restart {{서비스}} --no-block {{옵션:-q}}
 | 단축키 | 명령별 키, 단축키 사용 |
 | 출력 규칙 | 키워드 강조, 출력 트리거, Windows 알림 |
 | 파일 전송 | 이미지를 올릴 서버 폴더, 오래된 업로드 정리, 서버 간 복사 임시 폴더, ZMODEM |
-| 연결 | 끊기면 다시 연결, 마지막 화면 배치 복원 |
+| 연결 | 끊기면 다시 연결, 마지막 화면 배치 복원, 서버 모니터링 주기 |
 | 로그 | 출력 기록과 그 방식 |
 | git 동기화 / 보안 / 백업 / 정보 | 동기화, 자동 잠금·Windows 로그인·저장된 계정, 백업, 버전·라이선스·업데이트 확인 |
 
diff --git a/cli-manager-cr/locales/ja.json b/cli-manager-cr/locales/ja.json
index 2377b644c4efbfc98fc875187ce1a4ff45a9f672..44bdebd8db3c4755ff517fab07a0bcbc6514b30c 100644
--- a/cli-manager-cr/locales/ja.json
+++ b/cli-manager-cr/locales/ja.json
@@ -191,6 +191,33 @@
   "conn.autoReconnectDesc": "切断時は 2・4・8・16・30 秒と間隔を延ばしながら最大 5 回再接続します",
   "conn.restoreLayout": "前回の画面配置を復元",
   "conn.restoreLayoutDesc": "終了時に開いているタブとペイン配置を保存し、次回起動時に同じサーバーへ再接続します。パスワードや画面の内容は保存せず、一覧にない一時的な SSH 接続は復元しません",
+  "mon.tool": "サーバー監視",
+  "mon.toolOpenTitle": "サーバー監視ウィンドウを開く",
+  "mon.toolCloseTitle": "サーバー監視ウィンドウを閉じる",
+  "mon.paneAdd": "このサーバーを監視 (CPU・メモリ)",
+  "mon.paneOn": "監視中 — クリックで監視ウィンドウを前面へ",
+  "mon.paneNeedConnect": "接続後に監視できます",
+  "mon.fullTitle": "監視",
+  "mon.full": "監視できるのは最大 {max} 台です。監視ウィンドウで他のサーバーを閉じてから再試行してください。",
+  "mon.already": "{name} はすでに監視中です。1 台のサーバーに監視は 1 つだけです。",
+  "mon.closeTitle": "監視ウィンドウを閉じる",
+  "mon.closeAsk": "監視 {count} 件をすべて停止してウィンドウを閉じますか?",
+  "mon.closeOk": "停止して閉じる",
+  "mon.sessionCloseTitle": "監視中のペイン",
+  "mon.sessionCloseAsk": "{name} を監視しています。ペインを閉じると監視も停止します。閉じますか?",
+  "mon.sessionCloseOk": "閉じる",
+  "mon.mem": "メモリ",
+  "mon.diskTitle": "ディスク使用率 (1 分ごとに読み取り)",
+  "mon.diskRow": "{mount}  {pct}% · 空き {free} / {size}",
+  "mon.tip": "{time} · CPU {cpu} · メモリ {mem}",
+  "mon.export": "Excel にエクスポート (直近 1 時間)",
+  "mon.remove": "監視を停止",
+  "mon.empty": "空き — SSH ペインの見出しの監視アイコンを押してください",
+  "mon.stateWaiting": "接続を待っています…",
+  "mon.stateRefused": "サーバーが追加チャネルを許可していません (MaxSessions) — 再試行中",
+  "mon.stateUnsupported": "このサーバーの OS は監視できません (Linux・macOS・FreeBSD・Windows のみ)",
+  "mon.intervalLabel": "サーバー監視の間隔 (秒)",
+  "mon.intervalHelp": "監視ウィンドウの各サーバーをこの間隔で読み取ります (1~60、既定 5)",
   "conn.sessionLog": "ターミナル出力の記録",
   "conn.sessionLogDesc": "ターミナル出力をテキストファイルに残します（オンにすると開いている接続もその時点から記録）",
   "conn.logKeepDays": "ログの保存期間 (日)",
@@ -1099,6 +1126,15 @@
   "be.os.timeout": "5 秒以内に結果が来ませんでした。シェルのプロンプトでもう一度押してください (シェルのない機器は読み取れません)",
   "be.os.unknown": "出力から OS を判別できませんでした",
   "be.os.changed": "サーバー OS が変わりました: {old} → {new}",
+  "be.mon.windowTitle": "DariTerm — サーバー監視",
+  "be.mon.closeAsk": "監視 {count} 件をすべて停止してウィンドウを閉じますか?",
+  "be.mon.closeOk": "停止して閉じる",
+  "be.mon.exportTitle": "監視データのエクスポート",
+  "be.mon.colTime": "時刻",
+  "be.mon.colCpu": "CPU (%)",
+  "be.mon.colMem": "メモリ (%)",
+  "be.mon.notSsh": "SSH 接続のみ監視できます",
+  "be.mon.full": "監視できるのは最大 {max} 台です",
   "be.xm.busy": "別のファイル転送が進行中です",
   "be.xm.waitReceiver": "XMODEM 送信: {name} — 機器側で受信を開始してください (Ctrl+C でキャンセル)",
   "be.xm.waitSender": "XMODEM 受信: {name} — 機器側で送信を開始してください (Ctrl+C でキャンセル)",
diff --git a/cli-manager-cr/locales/ko.json b/cli-manager-cr/locales/ko.json
index 6b1914108658071f0095923677ca8ddce9921685..da3fdcbd7ad9e7347900df701ced4cbae764cdc2 100644
--- a/cli-manager-cr/locales/ko.json
+++ b/cli-manager-cr/locales/ko.json
@@ -191,6 +191,33 @@
   "conn.autoReconnectDesc": "연결이 끊기면 2·4·8·16·30초로 간격을 늘리며 최대 5번 재연결합니다",
   "conn.restoreLayout": "마지막 화면 배치 복원",
   "conn.restoreLayoutDesc": "종료할 때 열린 탭과 창 배치를 저장하고, 다음 실행 때 같은 서버로 다시 연결합니다. 비밀번호·화면 내용은 저장하지 않으며, 목록에 없는 일회성 SSH 연결은 복원하지 않습니다",
+  "mon.tool": "서버 모니터링",
+  "mon.toolOpenTitle": "서버 모니터링 창 열기",
+  "mon.toolCloseTitle": "서버 모니터링 창 닫기",
+  "mon.paneAdd": "이 서버를 모니터링 (CPU·메모리)",
+  "mon.paneOn": "모니터링 중 — 누르면 모니터링 창을 앞으로",
+  "mon.paneNeedConnect": "연결된 뒤 모니터링할 수 있습니다",
+  "mon.fullTitle": "모니터링",
+  "mon.full": "모니터링은 최대 {max}개까지입니다. 모니터링 창에서 다른 서버를 닫고 다시 시도하세요.",
+  "mon.already": "{name} 서버는 이미 모니터링 중입니다. 서버 하나에 모니터링은 하나만 할 수 있습니다.",
+  "mon.closeTitle": "모니터링 창 닫기",
+  "mon.closeAsk": "모니터링 {count}개를 모두 멈추고 창을 닫을까요?",
+  "mon.closeOk": "멈추고 닫기",
+  "mon.sessionCloseTitle": "모니터링 중인 창",
+  "mon.sessionCloseAsk": "{name} 를 모니터링하고 있습니다. 창을 닫으면 모니터링도 멈춥니다. 닫을까요?",
+  "mon.sessionCloseOk": "닫기",
+  "mon.mem": "메모리",
+  "mon.diskTitle": "디스크 사용률 (1분마다 읽음)",
+  "mon.diskRow": "{mount}  {pct}% · 남은 {free} / {size}",
+  "mon.tip": "{time} · CPU {cpu} · 메모리 {mem}",
+  "mon.export": "Excel 로 내보내기 (최근 1시간)",
+  "mon.remove": "모니터링 멈춤",
+  "mon.empty": "비어 있음 — SSH 창 머리글의 모니터 아이콘을 누르세요",
+  "mon.stateWaiting": "연결을 기다리는 중…",
+  "mon.stateRefused": "서버가 채널을 더 열지 못하게 합니다 (MaxSessions) — 다시 시도하는 중",
+  "mon.stateUnsupported": "이 서버의 OS 는 모니터링할 수 없습니다 (Linux·macOS·FreeBSD·Windows 만)",
+  "mon.intervalLabel": "서버 모니터링 주기 (초)",
+  "mon.intervalHelp": "모니터링 창의 서버마다 이 간격으로 CPU·메모리를 읽습니다 (1~60, 기본 5)",
   "conn.sessionLog": "터미널 출력 기록",
   "conn.sessionLogDesc": "터미널 출력을 텍스트 파일로 남깁니다 (켜면 열려 있는 연결도 그때부터 기록)",
   "conn.logKeepDays": "로그 보관 기간 (일)",
@@ -1099,6 +1126,15 @@
   "be.os.timeout": "5초 안에 결과가 오지 않았습니다. 셸 프롬프트에서 다시 눌러 보세요 (셸이 없는 장비는 읽을 수 없습니다)",
   "be.os.unknown": "출력에서 OS 를 알아내지 못했습니다",
   "be.os.changed": "서버 OS 가 바뀌었습니다: {old} → {new}",
+  "be.mon.windowTitle": "DariTerm — 서버 모니터링",
+  "be.mon.closeAsk": "모니터링 {count}개를 모두 멈추고 창을 닫을까요?",
+  "be.mon.closeOk": "멈추고 닫기",
+  "be.mon.exportTitle": "모니터링 내보내기",
+  "be.mon.colTime": "시각",
+  "be.mon.colCpu": "CPU (%)",
+  "be.mon.colMem": "메모리 (%)",
+  "be.mon.notSsh": "SSH 연결만 모니터링할 수 있습니다",
+  "be.mon.full": "모니터링은 최대 {max}개까지입니다",
   "be.xm.busy": "다른 파일 전송이 진행 중입니다",
   "be.xm.waitReceiver": "XMODEM 보내기: {name} — 장치에서 받기를 시작하세요 (Ctrl+C 로 취소)",
   "be.xm.waitSender": "XMODEM 받기: {name} — 장치에서 보내기를 시작하세요 (Ctrl+C 로 취소)",
diff --git a/cli-manager-cr/locales/pt.json b/cli-manager-cr/locales/pt.json
index c054cce20ebe63189ea04e7f11ea405ae3d764bc..92bad0adc9c7bbced08cf9a0f79778428d1088fb 100644
--- a/cli-manager-cr/locales/pt.json
+++ b/cli-manager-cr/locales/pt.json
@@ -191,6 +191,33 @@
   "conn.autoReconnectDesc": "Até 5 tentativas com intervalos crescentes de 2, 4, 8, 16 e 30 segundos",
   "conn.restoreLayout": "Restaurar o último layout",
   "conn.restoreLayoutDesc": "Salva abas e layout ao sair e reconecta aos mesmos servidores na próxima vez. Senhas e conteúdo da tela não são salvos, e conexões SSH avulsas fora da lista não são restauradas",
+  "mon.tool": "Monitor de servidores",
+  "mon.toolOpenTitle": "Abrir a janela do monitor",
+  "mon.toolCloseTitle": "Fechar a janela do monitor",
+  "mon.paneAdd": "Monitorar este servidor (CPU e memória)",
+  "mon.paneOn": "Em monitoramento — clique para trazer a janela do monitor para a frente",
+  "mon.paneNeedConnect": "Pode ser monitorado depois de conectar",
+  "mon.fullTitle": "Monitoramento",
+  "mon.full": "Você pode monitorar até {max} servidores. Feche outro servidor na janela do monitor e tente de novo.",
+  "mon.already": "{name} já está sendo monitorado. Cada servidor pode ter apenas um monitoramento.",
+  "mon.closeTitle": "Fechar a janela do monitor",
+  "mon.closeAsk": "Parar os {count} monitoramentos e fechar a janela?",
+  "mon.closeOk": "Parar e fechar",
+  "mon.sessionCloseTitle": "Painel monitorado",
+  "mon.sessionCloseAsk": "{name} está sendo monitorado. Fechar o painel também para o monitoramento. Fechar?",
+  "mon.sessionCloseOk": "Fechar",
+  "mon.mem": "Memória",
+  "mon.diskTitle": "Uso do disco (lido a cada minuto)",
+  "mon.diskRow": "{mount}  {pct}% · {free} livres de {size}",
+  "mon.tip": "{time} · CPU {cpu} · Memória {mem}",
+  "mon.export": "Exportar para Excel (última hora)",
+  "mon.remove": "Parar monitoramento",
+  "mon.empty": "Vazio — clique no ícone do monitor no cabeçalho de um painel SSH",
+  "mon.stateWaiting": "Aguardando a conexão…",
+  "mon.stateRefused": "O servidor não permite outro canal (MaxSessions) — tentando de novo",
+  "mon.stateUnsupported": "O sistema operacional deste servidor não pode ser monitorado (somente Linux, macOS, FreeBSD e Windows)",
+  "mon.intervalLabel": "Intervalo do monitor (segundos)",
+  "mon.intervalHelp": "Cada servidor da janela do monitor é lido neste intervalo (1–60, padrão 5)",
   "conn.sessionLog": "Registrar a saída do terminal",
   "conn.sessionLogDesc": "Salva a saída do terminal em arquivos de texto (as conexões abertas passam a ser registradas ao ativar)",
   "conn.logKeepDays": "Manter logs de sessão (dias)",
@@ -1099,6 +1126,15 @@
   "be.os.timeout": "Sem resultado em 5 segundos. Tente de novo em um prompt do shell (dispositivos sem shell não podem ser lidos)",
   "be.os.unknown": "Não foi possível identificar o SO pela saída",
   "be.os.changed": "O SO do servidor mudou: {old} → {new}",
+  "be.mon.windowTitle": "DariTerm — Monitor de servidores",
+  "be.mon.closeAsk": "Parar os {count} monitoramentos e fechar a janela?",
+  "be.mon.closeOk": "Parar e fechar",
+  "be.mon.exportTitle": "Exportar dados de monitoramento",
+  "be.mon.colTime": "Hora",
+  "be.mon.colCpu": "CPU (%)",
+  "be.mon.colMem": "Memória (%)",
+  "be.mon.notSsh": "Somente conexões SSH podem ser monitoradas",
+  "be.mon.full": "Você pode monitorar até {max} servidores",
   "be.xm.busy": "Outra transferência de arquivo está em andamento",
   "be.xm.waitReceiver": "Envio XMODEM: {name} — inicie o recebimento no dispositivo (Ctrl+C para cancelar)",
   "be.xm.waitSender": "Recebimento XMODEM: {name} — inicie o envio no dispositivo (Ctrl+C para cancelar)",
diff --git a/cli-manager-cr/locales/ru.json b/cli-manager-cr/locales/ru.json
index b9e1cd3e18b296850c4424126dcf97c29bb64bd7..395d81d30382c01e8a8bd7d7185cda4a7a63ebf4 100644
--- a/cli-manager-cr/locales/ru.json
+++ b/cli-manager-cr/locales/ru.json
@@ -191,6 +191,33 @@
   "conn.autoReconnectDesc": "До 5 попыток с растущими интервалами 2, 4, 8, 16 и 30 секунд",
   "conn.restoreLayout": "Восстанавливать последнюю раскладку",
   "conn.restoreLayoutDesc": "При выходе сохраняет вкладки и раскладку и при следующем запуске переподключается к тем же серверам. Пароли и содержимое экрана не сохраняются, разовые SSH-подключения вне списка не восстанавливаются",
+  "mon.tool": "Мониторинг серверов",
+  "mon.toolOpenTitle": "Открыть окно мониторинга",
+  "mon.toolCloseTitle": "Закрыть окно мониторинга",
+  "mon.paneAdd": "Наблюдать за этим сервером (ЦП и память)",
+  "mon.paneOn": "Идёт мониторинг — щёлкните, чтобы вывести окно мониторинга вперёд",
+  "mon.paneNeedConnect": "Мониторинг доступен после подключения",
+  "mon.fullTitle": "Мониторинг",
+  "mon.full": "Можно наблюдать не более чем за {max} серверами. Закройте другой сервер в окне мониторинга и повторите.",
+  "mon.already": "За {name} уже ведётся наблюдение. Для одного сервера возможно только одно наблюдение.",
+  "mon.closeTitle": "Закрыть окно мониторинга",
+  "mon.closeAsk": "Остановить все наблюдения ({count}) и закрыть окно?",
+  "mon.closeOk": "Остановить и закрыть",
+  "mon.sessionCloseTitle": "Окно под наблюдением",
+  "mon.sessionCloseAsk": "За {name} ведётся наблюдение. При закрытии окна мониторинг тоже остановится. Закрыть?",
+  "mon.sessionCloseOk": "Закрыть",
+  "mon.mem": "Память",
+  "mon.diskTitle": "Заполнение диска (читается раз в минуту)",
+  "mon.diskRow": "{mount}  {pct}% · свободно {free} из {size}",
+  "mon.tip": "{time} · ЦП {cpu} · Память {mem}",
+  "mon.export": "Экспорт в Excel (последний час)",
+  "mon.remove": "Остановить мониторинг",
+  "mon.empty": "Пусто — нажмите значок мониторинга в заголовке окна SSH",
+  "mon.stateWaiting": "Ожидание подключения…",
+  "mon.stateRefused": "Сервер не разрешает ещё один канал (MaxSessions) — повтор",
+  "mon.stateUnsupported": "ОС этого сервера не поддерживает мониторинг (только Linux, macOS, FreeBSD и Windows)",
+  "mon.intervalLabel": "Интервал мониторинга (секунды)",
+  "mon.intervalHelp": "Каждый сервер в окне мониторинга опрашивается с этим интервалом (1–60, по умолчанию 5)",
   "conn.sessionLog": "Записывать вывод терминала",
   "conn.sessionLogDesc": "Сохраняет вывод терминала в текстовые файлы (открытые подключения записываются с момента включения)",
   "conn.logKeepDays": "Хранить журналы сеансов (дней)",
@@ -1099,6 +1126,15 @@
   "be.os.timeout": "Нет результата за 5 секунд. Повторите в приглашении оболочки (устройства без оболочки прочитать нельзя)",
   "be.os.unknown": "Не удалось определить ОС по выводу",
   "be.os.changed": "ОС сервера изменилась: {old} → {new}",
+  "be.mon.windowTitle": "DariTerm — Мониторинг серверов",
+  "be.mon.closeAsk": "Остановить все наблюдения ({count}) и закрыть окно?",
+  "be.mon.closeOk": "Остановить и закрыть",
+  "be.mon.exportTitle": "Экспорт данных мониторинга",
+  "be.mon.colTime": "Время",
+  "be.mon.colCpu": "ЦП (%)",
+  "be.mon.colMem": "Память (%)",
+  "be.mon.notSsh": "Наблюдать можно только за SSH-подключениями",
+  "be.mon.full": "Можно наблюдать не более чем за {max} серверами",
   "be.xm.busy": "Идёт другая передача файла",
   "be.xm.waitReceiver": "Отправка XMODEM: {name} — запустите приём на устройстве (Ctrl+C — отмена)",
   "be.xm.waitSender": "Приём XMODEM: {name} — запустите отправку на устройстве (Ctrl+C — отмена)",
diff --git a/cli-manager-cr/locales/tw.json b/cli-manager-cr/locales/tw.json
index 747a938eaad0f98a9f79f720585ebc45ed1f3c69..5b77e70f89de9fcdd99a07f33ff347a37e611669 100644
--- a/cli-manager-cr/locales/tw.json
+++ b/cli-manager-cr/locales/tw.json
@@ -191,6 +191,33 @@
   "conn.autoReconnectDesc": "中斷後依 2、4、8、16、30 秒逐步延長間隔，最多重新連線 5 次",
   "conn.restoreLayout": "還原上次的版面配置",
   "conn.restoreLayoutDesc": "結束時儲存開啟的分頁與窗格配置，下次啟動時重新連線到相同伺服器。不儲存密碼與畫面內容，也不還原清單外的一次性 SSH 連線",
+  "mon.tool": "伺服器監控",
+  "mon.toolOpenTitle": "開啟伺服器監控視窗",
+  "mon.toolCloseTitle": "關閉伺服器監控視窗",
+  "mon.paneAdd": "監控此伺服器（CPU、記憶體）",
+  "mon.paneOn": "監控中 — 按下即可將監控視窗移到前景",
+  "mon.paneNeedConnect": "連線後即可監控",
+  "mon.fullTitle": "監控",
+  "mon.full": "最多可監控 {max} 台伺服器。請在監控視窗中關閉其他伺服器後再試一次。",
+  "mon.already": "{name} 已在監控中。每台伺服器只能有一個監控。",
+  "mon.closeTitle": "關閉監控視窗",
+  "mon.closeAsk": "要停止全部 {count} 個監控並關閉視窗嗎？",
+  "mon.closeOk": "停止並關閉",
+  "mon.sessionCloseTitle": "正在監控的窗格",
+  "mon.sessionCloseAsk": "正在監控 {name}。關閉窗格也會停止監控。要關閉嗎？",
+  "mon.sessionCloseOk": "關閉",
+  "mon.mem": "記憶體",
+  "mon.diskTitle": "磁碟使用率（每分鐘讀取）",
+  "mon.diskRow": "{mount}  {pct}% · 可用 {free} / {size}",
+  "mon.tip": "{time} · CPU {cpu} · 記憶體 {mem}",
+  "mon.export": "匯出到 Excel（最近 1 小時）",
+  "mon.remove": "停止監控",
+  "mon.empty": "空 — 請按 SSH 窗格標題列上的監控圖示",
+  "mon.stateWaiting": "正在等待連線…",
+  "mon.stateRefused": "伺服器不允許開啟更多通道 (MaxSessions) — 正在重試",
+  "mon.stateUnsupported": "無法監控此伺服器的作業系統（僅限 Linux、macOS、FreeBSD、Windows）",
+  "mon.intervalLabel": "伺服器監控間隔（秒）",
+  "mon.intervalHelp": "監控視窗中的每台伺服器以此間隔讀取 CPU、記憶體（1~60，預設 5）",
   "conn.sessionLog": "記錄終端機輸出",
   "conn.sessionLogDesc": "將終端機輸出存成文字檔（開啟後，已開啟的連線也從此刻開始記錄）",
   "conn.logKeepDays": "記錄保留天數",
@@ -1099,6 +1126,15 @@
   "be.os.timeout": "5 秒內沒有結果。請在 shell 提示字元下再按一次 (沒有 shell 的裝置無法讀取)",
   "be.os.unknown": "無法從輸出判斷 OS",
   "be.os.changed": "伺服器 OS 已變更：{old} → {new}",
+  "be.mon.windowTitle": "DariTerm — 伺服器監控",
+  "be.mon.closeAsk": "要停止全部 {count} 個監控並關閉視窗嗎？",
+  "be.mon.closeOk": "停止並關閉",
+  "be.mon.exportTitle": "匯出監控資料",
+  "be.mon.colTime": "時間",
+  "be.mon.colCpu": "CPU (%)",
+  "be.mon.colMem": "記憶體 (%)",
+  "be.mon.notSsh": "只能監控 SSH 連線",
+  "be.mon.full": "最多可監控 {max} 台伺服器",
   "be.xm.busy": "另一個檔案傳輸正在進行",
   "be.xm.waitReceiver": "XMODEM 傳送: {name} — 請在裝置上開始接收 (Ctrl+C 取消)",
   "be.xm.waitSender": "XMODEM 接收: {name} — 請在裝置上開始傳送 (Ctrl+C 取消)",
diff --git a/cli-manager-cr/locales/zh.json b/cli-manager-cr/locales/zh.json
index 3ff2c5c2892944a4a28203e42cf68cfa31596d8e..6fcc1190b48373e812b9bd21bae68eaf037b5fbd 100644
--- a/cli-manager-cr/locales/zh.json
+++ b/cli-manager-cr/locales/zh.json
@@ -191,6 +191,33 @@
   "conn.autoReconnectDesc": "断开后按 2、4、8、16、30 秒逐步延长间隔，最多重连 5 次",
   "conn.restoreLayout": "恢复上次的布局",
   "conn.restoreLayoutDesc": "退出时保存打开的标签页和窗格布局，下次启动时重新连接相同服务器。不保存密码和屏幕内容，也不恢复列表外的一次性 SSH 连接",
+  "mon.tool": "服务器监控",
+  "mon.toolOpenTitle": "打开服务器监控窗口",
+  "mon.toolCloseTitle": "关闭服务器监控窗口",
+  "mon.paneAdd": "监控此服务器（CPU、内存）",
+  "mon.paneOn": "监控中 — 点击将监控窗口置于前台",
+  "mon.paneNeedConnect": "连接后即可监控",
+  "mon.fullTitle": "监控",
+  "mon.full": "最多可监控 {max} 台服务器。请在监控窗口中关闭其他服务器后重试。",
+  "mon.already": "{name} 已在监控中。每台服务器只能有一个监控。",
+  "mon.closeTitle": "关闭监控窗口",
+  "mon.closeAsk": "要停止全部 {count} 个监控并关闭窗口吗？",
+  "mon.closeOk": "停止并关闭",
+  "mon.sessionCloseTitle": "正在监控的窗格",
+  "mon.sessionCloseAsk": "正在监控 {name}。关闭窗格也会停止监控。要关闭吗？",
+  "mon.sessionCloseOk": "关闭",
+  "mon.mem": "内存",
+  "mon.diskTitle": "磁盘使用率（每分钟读取）",
+  "mon.diskRow": "{mount}  {pct}% · 可用 {free} / {size}",
+  "mon.tip": "{time} · CPU {cpu} · 内存 {mem}",
+  "mon.export": "导出到 Excel（最近 1 小时）",
+  "mon.remove": "停止监控",
+  "mon.empty": "空 — 请点击 SSH 窗格标题栏上的监控图标",
+  "mon.stateWaiting": "正在等待连接…",
+  "mon.stateRefused": "服务器不允许打开更多通道 (MaxSessions) — 正在重试",
+  "mon.stateUnsupported": "无法监控此服务器的操作系统（仅限 Linux、macOS、FreeBSD、Windows）",
+  "mon.intervalLabel": "服务器监控间隔（秒）",
+  "mon.intervalHelp": "监控窗口中的每台服务器按此间隔读取 CPU、内存（1~60，默认 5）",
   "conn.sessionLog": "记录终端输出",
   "conn.sessionLogDesc": "将终端输出保存为文本文件（开启后，已打开的连接也从此刻开始记录）",
   "conn.logKeepDays": "日志保留天数",
@@ -1099,6 +1126,15 @@
   "be.os.timeout": "5 秒内没有结果。请在 shell 提示符下再试一次 (没有 shell 的设备无法读取)",
   "be.os.unknown": "无法从输出判断 OS",
   "be.os.changed": "服务器 OS 已变更：{old} → {new}",
+  "be.mon.windowTitle": "DariTerm — 服务器监控",
+  "be.mon.closeAsk": "要停止全部 {count} 个监控并关闭窗口吗？",
+  "be.mon.closeOk": "停止并关闭",
+  "be.mon.exportTitle": "导出监控数据",
+  "be.mon.colTime": "时间",
+  "be.mon.colCpu": "CPU (%)",
+  "be.mon.colMem": "内存 (%)",
+  "be.mon.notSsh": "只能监控 SSH 连接",
+  "be.mon.full": "最多可监控 {max} 台服务器",
   "be.xm.busy": "另一个文件传输正在进行",
   "be.xm.waitReceiver": "XMODEM 发送: {name} — 请在设备上开始接收 (Ctrl+C 取消)",
   "be.xm.waitSender": "XMODEM 接收: {name} — 请在设备上开始发送 (Ctrl+C 取消)",
diff --git a/cli-manager-cr/main.go b/cli-manager-cr/main.go
index c3a9fe8ef870b47ecf4ecca2bfe2c3b23dfc89de..81127bacd50e885859641b3ad630e24164bfad6c 100644
--- a/cli-manager-cr/main.go
+++ b/cli-manager-cr/main.go
@@ -5,15 +5,15 @@ import (
 	"embed"
 	"errors"
 	"fmt"
+	"io/fs"
 	"log"
+	"log/slog"
 	"sync"
 	"time"
 
-	"github.com/wailsapp/wails/v2"
-	"github.com/wailsapp/wails/v2/pkg/logger"
-	"github.com/wailsapp/wails/v2/pkg/options"
-	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
-	"github.com/wailsapp/wails/v2/pkg/runtime"
+	"github.com/wailsapp/wails/v3/pkg/application"
+	"github.com/wailsapp/wails/v3/pkg/events"
+	"github.com/wailsapp/wails/v3/pkg/services/notifications"
 
 	"dariterm/internal/app"
 )
@@ -21,31 +21,46 @@ import (
 //go:embed all:frontend/dist
 var gfsAssets embed.FS
 
-// Emitter 는 백엔드 이벤트를 Wails 이벤트로 보낸다. 시작 전에 온 이벤트는 버린다.
+// g_cszMainWindow 는 본창의 이름이다 (Wails v3 창 이름, D182).
+const g_cszMainWindow = "main"
+
+// Emitter 는 백엔드 이벤트를 Wails 이벤트로 보낸다. 앱이 시작되기 전에 온 이벤트는 버린다.
 type Emitter struct {
 	mtxData sync.Mutex
-	ctxApp  context.Context
+	pApp    *application.App
+	bReady  bool
 }
 
 // Emit 은 이벤트 이름과 값들을 프런트로 보낸다 (spec/ipc.md §4).
-// 값이 여러 개인 이벤트(session.data 등)는 인자를 따로 넘긴다 (프런트의 EventsOn 콜백 인자와 같다).
+// 값이 여러 개인 이벤트(session.data 등)도 있으므로 값들은 **언제나 배열 하나**로 싣는다 —
+// 프런트 어댑터(ipc/backend.ts)가 그 배열을 펼쳐 콜백 인자로 준다(v2 의 EventsOn 과 같은 모양).
 func (pEmitter *Emitter) Emit(szEvent string, anyData ...any) {
 	pEmitter.mtxData.Lock()
-	ctxApp := pEmitter.ctxApp
+	pApp, bReady := pEmitter.pApp, pEmitter.bReady
 	pEmitter.mtxData.Unlock()
-	if ctxApp != nil {
-		runtime.EventsEmit(ctxApp, szEvent, anyData...)
+	if !bReady || pApp == nil {
+		return
+	}
+	if anyData == nil {
+		anyData = []any{}
 	}
+	pApp.Event.Emit(szEvent, anyData)
 }
 
-func (pEmitter *Emitter) setContext(ctxApp context.Context) {
+func (pEmitter *Emitter) setApp(pApp *application.App) {
 	pEmitter.mtxData.Lock()
 	defer pEmitter.mtxData.Unlock()
-	pEmitter.ctxApp = ctxApp
+	pEmitter.pApp = pApp
+}
+
+func (pEmitter *Emitter) setReady() {
+	pEmitter.mtxData.Lock()
+	defer pEmitter.mtxData.Unlock()
+	pEmitter.bReady = true
 }
 
 // App 은 프런트에 노출하는 4개 메서드다 (spec/ipc.md §1).
-// 프런트는 window.go.main.App 으로 부른다. Wails Bind 대상은 main 패키지의 App 이어야 한다.
+// 프런트는 Wails v3 런타임으로 `main.App.Invoke` 처럼 이름으로 부른다(ipc/backend.ts). 바인딩 대상은 main 패키지의 App 이어야 한다.
 type App struct {
 	pService *app.Service
 }
@@ -83,86 +98,136 @@ func main() {
 	if handOffToRunning(szLockId) {
 		return
 	}
+	fsDist, errSub := fs.Sub(gfsAssets, "frontend/dist")
+	if errSub != nil {
+		log.Fatalf("assets: %v", errSub)
+	}
+	pApp := &App{}
+	var pMonitorWin *monitorWindow // 모니터 창(아래에서 만든다) — 창 메시지 가로채기가 끄는 도중 자석에 쓴다(D184)
 	emitter := &Emitter{}
+	winHost := &lifecycleWindow{szDataDir: szDataDir}
+
+	// 데이터를 열기 전에 Wails 앱을 만든다: 그 사이에 같은 폴더의 앱이 떠서 잠금을 잡았으면
+	// application.New 가 첫 앱에 알리고 이 프로세스를 끝낸다(SingleInstance).
+	wailsApp := application.New(application.Options{
+		Name:     "DariTerm",
+		Services: []application.Service{application.NewService(pApp)},
+		Assets: application.AssetOptions{
+			Handler: application.BundledAssetFileServer(fsDist),
+		},
+		SingleInstance: &application.SingleInstanceOptions{
+			UniqueID: szLockId,
+			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
+				winHost.bringToFront()
+			},
+		},
+		LogLevel: slog.LevelError,
+		Windows: application.WindowsOptions{
+			AdditionalBrowserArgs: debugBrowserArgs(), // 개발 빌드에서만 값이 있다
+			WndProcInterceptor:    dockInterceptor(func() *monitorWindow { return pMonitorWin }),
+		},
+		OnShutdown: func() {
+			if winHost.pService == nil {
+				return
+			}
+			if errClose := winHost.pService.Close(); errClose != nil {
+				log.Printf("save on exit failed: %v", errClose)
+			}
+		},
+	})
+	emitter.setApp(wailsApp)
+
 	pService, errService := app.NewService(szDataDir, emitter)
 	if errService != nil {
 		log.Fatalf("%v", errService)
 	}
-	pApp := &App{pService: pService}
-	winHost := &lifecycleWindow{szDataDir: szDataDir, pService: pService}
+	pApp.pService = pService
+	winHost.pService = pService
+	winHost.pApp = wailsApp
 	pService.SetBackupDialogs(winHost)
+
 	iWidth, iHeight, bMaximised, wsSaved := initialWindow(pService, szDataDir)
-	startState := options.Normal
+	startState := application.WindowStateNormal
 	if bMaximised {
-		startState = options.Maximised
+		startState = application.WindowStateMaximised
 	}
-	app.SetWindowControl(&wailsWindow{em: emitter})
-
-	errRun := wails.Run(&options.App{
-		Title:            "DariTerm",
-		Width:            iWidth,
-		WindowStartState: startState,
-		Height:           iHeight,
-		MinWidth:         900,
-		MinHeight:        560,
-		AssetServer: &assetserver.Options{
-			Assets: gfsAssets,
-		},
-		Bind:               []any{pApp},
-		SingleInstanceLock: singleInstanceLock(szLockId, winHost),
-		OnStartup: func(ctxApp context.Context) {
-			emitter.setContext(ctxApp)
-			winHost.setContext(ctxApp)
-		},
-		OnDomReady: func(ctxApp context.Context) {
+	mainWin := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
+		Name:      g_cszMainWindow,
+		Title:     "DariTerm",
+		Width:     iWidth,
+		Height:    iHeight,
+		MinWidth:  900,
+		MinHeight: 560,
+		URL:       "/",
+		// 화면이 우클릭을 직접 다룬다(칸 메뉴·붙여넣기). WebView 기본 메뉴(뒤로·새로 고침·검사)는 v2 처럼 끈다.
+		DefaultContextMenuDisabled: true,
+		StartState:                 startState,
+	})
+	winHost.pMain = mainWin
+	app.SetWindowControl(&wailsWindow{pWin: winHost})
+	pMonitorWin = &monitorWindow{pHost: winHost}
+	app.SetMonitorHost(pMonitorWin) // 서버 모니터링 창 (D183)
+	// 모니터 창이 본창에 붙어 있으면 본창을 옮기거나 크기를 바꿀 때 따라간다 (자석, D184).
+	for _, evt := range []events.WindowEventType{events.Common.WindowDidMove, events.Common.WindowDidResize, events.Common.WindowRestore} {
+		mainWin.OnWindowEvent(evt, func(*application.WindowEvent) { pMonitorWin.followMain() })
+	}
+
+	// 앱이 시작되면 이벤트를 보내기 시작한다(v2 의 OnStartup 자리).
+	wailsApp.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
+		emitter.setReady()
+	})
+	// 화면이 준비되면 저장된 위치를 적용한다(v2 의 OnDomReady 자리). 새로 고침마다 오므로 한 번만.
+	var oncePlace sync.Once
+	mainWin.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
+		oncePlace.Do(func() {
+			emitter.setReady()
 			winHost.placeWindow(wsSaved)
-		},
-		OnBeforeClose: func(ctxApp context.Context) bool {
-			return winHost.beforeClose(pService)
-		},
-		OnShutdown: func(ctxApp context.Context) {
-			if errClose := pService.Close(); errClose != nil {
-				log.Printf("save on exit failed: %v", errClose)
-			}
-		},
-		LogLevel: logger.ERROR,
+		})
 	})
-	if errRun != nil {
+	// 본창 닫기: 연결된 세션이 있으면 묻고, 닫기로 하면 앱 전체를 끝낸다(다른 창이 떠 있어도 — 모니터 창 등, D182).
+	mainWin.RegisterHook(events.Common.WindowClosing, func(pEvent *application.WindowEvent) {
+		if winHost.closing() {
+			return
+		}
+		if winHost.beforeClose() {
+			pEvent.Cancel()
+			return
+		}
+		winHost.markClosing()
+		pEvent.Cancel()
+		go wailsApp.Quit()
+	})
+
+	if errRun := wailsApp.Run(); errRun != nil {
 		log.Fatalf("app run failed: %v", errRun)
 	}
 }
 
-// context 는 시작 뒤의 Wails 컨텍스트를 돌려준다 (없으면 nil).
-func (pEmitter *Emitter) context() context.Context {
-	pEmitter.mtxData.Lock()
-	defer pEmitter.mtxData.Unlock()
-	return pEmitter.ctxApp
-}
-
-// wailsWindow 는 창 동작(최대화 토글, 원래 크기, OS 알림)을 Wails 런타임으로 한다.
+// wailsWindow 는 창 동작(최대화 토글, 원래 크기, OS 알림)을 Wails 창 API 로 한다.
 type wailsWindow struct {
-	em *Emitter
-	// 알림 준비는 처음 알림을 띄울 때 한 번만 한다 (트리거를 쓰지 않는 사용자에게는 레지스트리를 쓰지 않는다).
+	pWin *lifecycleWindow
+	// 알림 준비는 처음 알림을 띄울 때 한 번만 한다 (트리거를 쓰지 않는 사용자에게는 레지스트리를 쓰지 않는다, D145).
 	onceNotify sync.Once
+	pNotifier  *notifications.NotificationService
 	errNotify  error
 }
 
 // Notify 는 OS 알림을 띄운다 (출력 트리거, D145). Windows 는 알림 센터의 토스트다.
 func (pWin *wailsWindow) Notify(szTitle string, szBody string) error {
-	ctxApp := pWin.em.context()
-	if ctxApp == nil {
+	if pWin.pWin.main() == nil {
 		return errors.New("app not started")
 	}
 	pWin.onceNotify.Do(func() {
-		pWin.errNotify = runtime.InitializeNotifications(ctxApp)
+		pWin.pNotifier = notifications.New()
+		pWin.errNotify = pWin.pNotifier.ServiceStartup(context.Background(), application.ServiceOptions{})
 	})
 	if pWin.errNotify != nil {
 		return pWin.errNotify
 	}
-	if !runtime.IsNotificationAvailable(ctxApp) {
+	if bOk, errAuth := pWin.pNotifier.CheckNotificationAuthorization(); errAuth != nil || !bOk {
 		return errors.New("notifications unavailable")
 	}
-	return runtime.SendNotification(ctxApp, runtime.NotificationOptions{
+	return pWin.pNotifier.SendNotification(notifications.NotificationOptions{
 		ID:    fmt.Sprintf("dariterm-%d", time.Now().UnixNano()),
 		Title: szTitle,
 		Body:  szBody,
@@ -171,16 +236,16 @@ func (pWin *wailsWindow) Notify(szTitle string, szBody string) error {
 
 // ToggleMaximise 는 최대화 ↔ 복원을 바꾼다 (진짜 전체 화면 아님, spec/ipc.md §2).
 func (pWin *wailsWindow) ToggleMaximise() {
-	if ctxApp := pWin.em.context(); ctxApp != nil {
-		runtime.WindowToggleMaximise(ctxApp)
+	if pMain := pWin.pWin.main(); pMain != nil {
+		pMain.ToggleMaximise()
 	}
 }
 
 // ResetWindow 는 최대화를 풀고 1440×900 으로 가운데에 둔다 (lifecycle.md §4 [원래 크기로]).
 func (pWin *wailsWindow) ResetWindow() {
-	if ctxApp := pWin.em.context(); ctxApp != nil {
-		runtime.WindowUnmaximise(ctxApp)
-		runtime.WindowSetSize(ctxApp, 1440, 900)
-		runtime.WindowCenter(ctxApp)
+	if pMain := pWin.pWin.main(); pMain != nil {
+		pMain.UnMaximise()
+		pMain.SetSize(1440, 900)
+		pMain.Center()
 	}
 }
diff --git a/cli-manager-cr/main_dock.go b/cli-manager-cr/main_dock.go
new file mode 100644
index 0000000000000000000000000000000000000000..78b8cc632fde2202835c7abb5c2c1ba8b5b7859d
--- /dev/null
+++ b/cli-manager-cr/main_dock.go
@@ -0,0 +1,234 @@
+package main
+
+// 모니터 창 자석 붙이기 (spec/ui/monitor.md §3, D184): 모니터 창을 본창 가장자리 가까이에 놓으면 그쪽에 붙는다.
+//   - 좌우에 붙으면 본창 높이에 맞추고(모니터 창 폭은 그대로), 상하에 붙으면 본창 폭에 맞춘다(높이는 그대로).
+//   - 붙은 동안 본창을 옮기거나 크기를 바꾸면 따라간다. 멀리 끌어 놓으면 떨어진다.
+// 좌표는 화면 픽셀이고 "보이는 창 테두리" 기준이다(Windows 의 보이지 않는 크기 조절 테두리를 뺀 것 — main_dock_windows.go).
+
+// G_ciDockSnap 은 붙는 거리(픽셀)다.
+const G_ciDockSnap = 24
+
+// 붙은 쪽(모니터 창이 본창의 어느 쪽에 있는지). 빈 문자열은 떠 있음.
+const (
+	g_cszDockLeft   = "left"
+	g_cszDockRight  = "right"
+	g_cszDockTop    = "top"
+	g_cszDockBottom = "bottom"
+)
+
+// rect 는 창의 보이는 사각형이다.
+type rect struct {
+	X, Y, W, H int
+}
+
+func (r rect) right() int  { return r.X + r.W }
+func (r rect) bottom() int { return r.Y + r.H }
+
+func absInt(i int) int {
+	if i < 0 {
+		return -i
+	}
+	return i
+}
+
+// overlap 은 두 구간 [a0,a1)·[b0,b1) 이 겹치는 길이다.
+func overlap(a0, a1, b0, b1 int) int {
+	lo, hi := a0, a1
+	if b0 > lo {
+		lo = b0
+	}
+	if b1 < hi {
+		hi = b1
+	}
+	if hi < lo {
+		return 0
+	}
+	return hi - lo
+}
+
+// snapSide 는 모니터 창(mon)의 가장자리가 본창(main) 가장자리에서 iSnap 안에 있으면 그쪽을, 아니면 "" 을 돌려준다.
+// 두 경우를 본다: ① 바깥 — 모니터 창을 본창 바깥 가장자리 옆에 놓음(모니터 오른쪽 끝 ≈ 본창 왼쪽 끝 → left)
+// ② 안쪽 — 모니터 창을 본창 위에 겹쳐 그 가장자리에 맞춰 놓음(모니터 오른쪽 끝 ≈ 본창 오른쪽 끝 → right).
+// 화면에 본창 바깥 자리가 모자라면 사용자는 ②처럼 놓는다(2026-12-03 사용자 보고 "마그네틱 기능이 안되는데?").
+// 그 가장자리를 따라 조금이라도 겹쳐 있어야 한다. 여러 쪽이 가까우면 가장 가까운 쪽.
+func snapSide(mon rect, main rect, iSnap int) string {
+	szBest, iBest := "", iSnap+1
+	try := func(szSide string, iDist int, iOver int) {
+		if iOver > 0 && iDist <= iSnap && iDist < iBest {
+			szBest, iBest = szSide, iDist
+		}
+	}
+	iVert := overlap(mon.Y, mon.bottom(), main.Y, main.bottom())
+	iHorz := overlap(mon.X, mon.right(), main.X, main.right())
+	// ① 바깥
+	try(g_cszDockLeft, absInt(mon.right()-main.X), iVert)
+	try(g_cszDockRight, absInt(mon.X-main.right()), iVert)
+	try(g_cszDockTop, absInt(mon.bottom()-main.Y), iHorz)
+	try(g_cszDockBottom, absInt(mon.Y-main.bottom()), iHorz)
+	// ② 안쪽(겹쳐 있을 때만)
+	if iVert > 0 && iHorz > 0 {
+		try(g_cszDockLeft, absInt(mon.X-main.X), iVert)
+		try(g_cszDockRight, absInt(mon.right()-main.right()), iVert)
+		try(g_cszDockTop, absInt(mon.Y-main.Y), iHorz)
+		try(g_cszDockBottom, absInt(mon.bottom()-main.bottom()), iHorz)
+	}
+	return szBest
+}
+
+// magnetSnap 은 끄는 도중의 일반 자석 창 동작이다(2026-12-03 사용자 "일반적인 자석 창처럼 만들어줘", D184):
+// 모니터 창(mon)의 가장자리가 본창(main)의 바깥 가장자리에 iSnap 안으로 다가가면 크기는 그대로 둔 채 딱 붙인다.
+//   - 가로(왼쪽·오른쪽)와 세로(위·아래)를 따로 본다 — 모서리에서는 둘 다 붙는다.
+//   - 붙은 변을 따라 끝도 맞춘다(좌우로 붙었으면 위끝·아래끝, 상하로 붙었으면 왼끝·오른끝이 iSnap 안이면).
+//
+// 돌려주는 값: 붙인 사각형, 붙은 쪽(둘 다면 더 가까운 쪽, 없으면 "").
+func magnetSnap(mon rect, main rect, iSnap int) (rect, string) {
+	r := mon
+	// 그 변을 따라 가까이 있어야 한다(조금 떨어져 있어도 iSnap 안이면).
+	bNearVert := overlap(mon.Y-iSnap, mon.bottom()+iSnap, main.Y, main.bottom()) > 0
+	bNearHorz := overlap(mon.X-iSnap, mon.right()+iSnap, main.X, main.right()) > 0
+
+	szSideX, iDx := "", 0
+	if bNearVert {
+		if d := main.X - mon.right(); absInt(d) <= iSnap { // 모니터 오른쪽 끝 → 본창 왼쪽 끝
+			szSideX, iDx = g_cszDockLeft, d
+		}
+		if d := main.right() - mon.X; absInt(d) <= iSnap && (szSideX == "" || absInt(d) < absInt(iDx)) {
+			szSideX, iDx = g_cszDockRight, d
+		}
+	}
+	szSideY, iDy := "", 0
+	if bNearHorz {
+		if d := main.Y - mon.bottom(); absInt(d) <= iSnap {
+			szSideY, iDy = g_cszDockTop, d
+		}
+		if d := main.bottom() - mon.Y; absInt(d) <= iSnap && (szSideY == "" || absInt(d) < absInt(iDy)) {
+			szSideY, iDy = g_cszDockBottom, d
+		}
+	}
+	if szSideX != "" {
+		r.X += iDx
+	}
+	if szSideY != "" {
+		r.Y += iDy
+	}
+	szSide := szSideX
+	if szSideY != "" && (szSideX == "" || absInt(iDy) < absInt(iDx)) {
+		szSide = szSideY
+	}
+	// 붙은 변을 따라 끝 맞추기(모서리에서 둘 다 붙었으면 하지 않는다)
+	switch {
+	case szSideX != "" && szSideY == "":
+		if absInt(r.Y-main.Y) <= iSnap {
+			r.Y = main.Y
+		} else if absInt(r.bottom()-main.bottom()) <= iSnap {
+			r.Y = main.bottom() - r.H
+		}
+	case szSideY != "" && szSideX == "":
+		if absInt(r.X-main.X) <= iSnap {
+			r.X = main.X
+		} else if absInt(r.right()-main.right()) <= iSnap {
+			r.X = main.right() - r.W
+		}
+	}
+	return r, szSide
+}
+
+// slotSize 는 지금 배치(szFrom)에서 칸 하나(서버 하나의 CPU·메모리 그래프)의 크기다.
+// 떠 있음 = 3열×2행, 좌우에 붙음 = 세로 6행, 상하에 붙음 = 가로 6열(MonitorWindow.tsx 의 배치와 같다).
+func slotSize(szFrom string, mon rect) (int, int) {
+	switch szFrom {
+	case g_cszDockLeft, g_cszDockRight:
+		return mon.W, mon.H / 6
+	case g_cszDockTop, g_cszDockBottom:
+		return mon.W / 6, mon.H
+	}
+	return mon.W / 3, mon.H / 2
+}
+
+// fitDock 은 붙인 모습을 화면 작업 영역(work) 안에 맞춘다. 본창 바깥 자리가 모자라면:
+//  1. 모니터 창을 남은 자리로 줄이고(최소 iMinW·iMinH 까지),
+//  2. 그래도 모자라면 bShrinkMain 일 때 본창을 줄여 자리를 만든다(본창 최소 iMainMinW·iMainMinH 까지).
+//
+// 돌려주는 값: 모니터 사각형, 본창 사각형(바뀌었으면 bMainChanged), 붙일 수 있는지.
+func fitDock(szSide string, mon rect, main rect, work rect, iMinW, iMinH, iMainMinW, iMainMinH int, bShrinkMain bool) (rect, rect, bool, bool) {
+	monW, monH := maxInt(mon.W, iMinW), maxInt(mon.H, iMinH)
+	switch szSide {
+	case g_cszDockLeft, g_cszDockRight:
+		iSpace := work.right() - main.right()
+		if szSide == g_cszDockLeft {
+			iSpace = main.X - work.X
+		}
+		bMainChanged := false
+		if monW > iSpace {
+			if iSpace >= iMinW || !bShrinkMain {
+				monW = maxInt(iSpace, iMinW) // 줄일 수 없으면 최소 크기로(화면 밖으로 조금 나갈 수 있음)
+			} else {
+				// 본창을 줄일 때는 모니터 폭을 본창의 1/4 로 제한한다(한 줄 세로 배치에 넓을 필요가 없다)
+				monW = minInt(monW, maxInt(iMinW, main.W/4))
+				iGive := maxInt(0, minInt(monW-iSpace, main.W-iMainMinW)) // 본창이 내어 줄 폭
+				if iSpace+iGive < iMinW {
+					return mon, main, false, false
+				}
+				monW = iSpace + iGive
+				main.W -= iGive
+				if szSide == g_cszDockLeft {
+					main.X += iGive
+				}
+				bMainChanged = true
+			}
+		}
+		r := rect{X: main.right(), Y: main.Y, W: monW, H: maxInt(main.H, iMinH)}
+		if szSide == g_cszDockLeft {
+			r.X = main.X - monW
+		}
+		return r, main, bMainChanged, true
+	case g_cszDockTop, g_cszDockBottom:
+		iSpace := work.bottom() - main.bottom()
+		if szSide == g_cszDockTop {
+			iSpace = main.Y - work.Y
+		}
+		bMainChanged := false
+		if monH > iSpace {
+			if iSpace >= iMinH || !bShrinkMain {
+				monH = maxInt(iSpace, iMinH)
+			} else {
+				monH = minInt(monH, maxInt(iMinH, main.H/3)) // 위아래는 본창 높이의 1/3 까지
+				iGive := maxInt(0, minInt(monH-iSpace, main.H-iMainMinH))
+				if iSpace+iGive < iMinH {
+					return mon, main, false, false
+				}
+				monH = iSpace + iGive
+				main.H -= iGive
+				if szSide == g_cszDockTop {
+					main.Y += iGive
+				}
+				bMainChanged = true
+			}
+		}
+		r := rect{X: main.X, Y: main.bottom(), W: maxInt(main.W, iMinW), H: monH}
+		if szSide == g_cszDockTop {
+			r.Y = main.Y - monH
+		}
+		return r, main, bMainChanged, true
+	}
+	return mon, main, false, false
+}
+
+func minInt(a, b int) int {
+	if a < b {
+		return a
+	}
+	return b
+}
+
+func maxInt(a, b int) int {
+	if a > b {
+		return a
+	}
+	return b
+}
+
+// isDockSide 는 저장된 값이 붙은 쪽 이름인지다.
+func isDockSide(sz string) bool {
+	return sz == g_cszDockLeft || sz == g_cszDockRight || sz == g_cszDockTop || sz == g_cszDockBottom
+}
diff --git a/cli-manager-cr/main_dock_other.go b/cli-manager-cr/main_dock_other.go
new file mode 100644
index 0000000000000000000000000000000000000000..63be0faa55ade65571faf7b4e86ecf671f3786f4
--- /dev/null
+++ b/cli-manager-cr/main_dock_other.go
@@ -0,0 +1,40 @@
+//go:build !windows
+
+package main
+
+import "github.com/wailsapp/wails/v3/pkg/application"
+
+// Windows 밖에서는 Wails 의 창 경계를 그대로 쓴다(보이지 않는 테두리 보정 없음).
+
+func visibleRect(pWin *application.WebviewWindow) (rect, bool) {
+	if pWin == nil {
+		return rect{}, false
+	}
+	b := pWin.Bounds()
+	return rect{X: b.X, Y: b.Y, W: b.Width, H: b.Height}, true
+}
+
+func setVisibleRect(pWin *application.WebviewWindow, r rect) {
+	if pWin != nil {
+		pWin.SetBounds(application.Rect{X: r.X, Y: r.Y, Width: r.W, Height: r.H})
+	}
+}
+
+func physicalMinSize(pWin *application.WebviewWindow, iW, iH int) (int, int) { return iW, iH }
+
+func workArea(pWin *application.WebviewWindow) (rect, bool) {
+	if pWin == nil {
+		return rect{}, false
+	}
+	pScreen, errScreen := pWin.GetScreen()
+	if errScreen != nil || pScreen == nil {
+		return rect{}, false
+	}
+	w := pScreen.WorkArea
+	return rect{X: w.X, Y: w.Y, W: w.Width, H: w.Height}, true
+}
+
+// dockInterceptor 는 Windows 밖에서는 쓰지 않는다(놓을 때만 붙인다).
+func dockInterceptor(fnMon func() *monitorWindow) func(hWnd uintptr, uiMsg uint32, wParam, lParam uintptr) (uintptr, bool) {
+	return nil
+}
diff --git a/cli-manager-cr/main_dock_test.go b/cli-manager-cr/main_dock_test.go
new file mode 100644
index 0000000000000000000000000000000000000000..c4f1a146b0676cdb5b66728136832c81e990ebcf
--- /dev/null
+++ b/cli-manager-cr/main_dock_test.go
@@ -0,0 +1,117 @@
+package main
+
+import "testing"
+
+// 본창 (100,100) 1000×600 → 오른쪽 1100, 아래 700.
+var g_rcMain = rect{X: 100, Y: 100, W: 1000, H: 600}
+
+func TestSnapSide(t *testing.T) {
+	cases := []struct {
+		szName string
+		mon    rect
+		szWant string
+	}{
+		{"바깥 왼쪽", rect{X: -210, Y: 300, W: 300, H: 200}, g_cszDockLeft},
+		{"바깥 오른쪽", rect{X: 1115, Y: 150, W: 300, H: 200}, g_cszDockRight},
+		{"바깥 위", rect{X: 400, Y: -105, W: 500, H: 200}, g_cszDockTop},
+		{"바깥 아래", rect{X: 400, Y: 720, W: 500, H: 200}, g_cszDockBottom},
+		{"너무 멂", rect{X: 1200, Y: 150, W: 300, H: 200}, ""},
+		{"가장자리를 따라 안 겹침", rect{X: 1105, Y: 900, W: 300, H: 200}, ""},
+		{"두 쪽이 가까우면 더 가까운 쪽", rect{X: 1090, Y: 695, W: 300, H: 200}, g_cszDockBottom},
+		// 사용자 보고 상황: 본창 위에 겹쳐 오른쪽 끝을 본창 오른쪽 끝에 맞춤
+		{"안쪽 오른쪽", rect{X: 600, Y: 350, W: 507, H: 200}, g_cszDockRight},
+		{"안쪽 왼쪽", rect{X: 110, Y: 300, W: 300, H: 150}, g_cszDockLeft},
+		{"안쪽 아래", rect{X: 400, Y: 495, W: 300, H: 200}, g_cszDockBottom},
+		{"안쪽 가운데는 안 붙음", rect{X: 400, Y: 300, W: 300, H: 200}, ""},
+	}
+	for _, tc := range cases {
+		if szGot := snapSide(tc.mon, g_rcMain, G_ciDockSnap); szGot != tc.szWant {
+			t.Errorf("%s: got %q want %q", tc.szName, szGot, tc.szWant)
+		}
+	}
+}
+
+func TestFitDock(t *testing.T) {
+	wide := rect{X: 0, Y: 0, W: 3000, H: 2000}
+	mon := rect{W: 320, H: 240}
+	// 자리가 넉넉하면 모니터 크기 그대로, 본창 높이·폭에 맞춤
+	if r, _, bChanged, bOk := fitDock(g_cszDockRight, mon, g_rcMain, wide, 260, 160, 900, 560, true); !bOk || bChanged || r != (rect{X: 1100, Y: 100, W: 320, H: 600}) {
+		t.Errorf("right roomy = %+v %v %v", r, bChanged, bOk)
+	}
+	if r, _, _, _ := fitDock(g_cszDockLeft, mon, g_rcMain, rect{X: -1000, Y: 0, W: 4000, H: 2000}, 260, 160, 900, 560, true); r != (rect{X: -220, Y: 100, W: 320, H: 600}) {
+		t.Errorf("left roomy = %+v", r)
+	}
+	if r, _, _, _ := fitDock(g_cszDockBottom, mon, g_rcMain, wide, 260, 160, 900, 560, true); r != (rect{X: 100, Y: 700, W: 1000, H: 240}) {
+		t.Errorf("bottom roomy = %+v", r)
+	}
+	// 오른쪽 자리 300 → 모니터를 300 으로 줄인다(최소 260 보다 큼)
+	work := rect{X: 0, Y: 0, W: 1400, H: 1000}
+	if r, _, bChanged, _ := fitDock(g_cszDockRight, rect{W: 500, H: 240}, g_rcMain, work, 260, 160, 900, 560, true); bChanged || r.W != 300 || r.X != 1100 {
+		t.Errorf("shrink monitor = %+v %v", r, bChanged)
+	}
+	// 오른쪽 자리 100 → 본창을 줄여 자리를 만든다(본창 최소 900: 1000→900 이면 100 더 → 모니터 200 < 260 이라 실패)
+	work = rect{X: 0, Y: 0, W: 1200, H: 1000}
+	if _, _, _, bOk := fitDock(g_cszDockRight, rect{W: 500, H: 240}, g_rcMain, work, 260, 160, 900, 560, true); bOk {
+		t.Error("should fail when even the shrunk main leaves no room")
+	}
+	// 본창이 더 넓으면(1400) 내어 줄 수 있다: 모니터는 본창의 1/4(350)로 제한, 자리 100 + 본창 250
+	bigMain := rect{X: 100, Y: 100, W: 1400, H: 600}
+	work = rect{X: 0, Y: 0, W: 1600, H: 1000}
+	r, newMain, bChanged, bOk := fitDock(g_cszDockRight, rect{W: 500, H: 240}, bigMain, work, 260, 160, 900, 560, true)
+	if !bOk || !bChanged || newMain.W != 1150 || r.X != 1250 || r.W != 350 || r.right() != work.right() {
+		t.Errorf("make room = mon %+v main %+v %v %v", r, newMain, bChanged, bOk)
+	}
+	// 본창을 따라갈 때는 본창을 건드리지 않는다
+	if _, m, bChanged, bOk := fitDock(g_cszDockRight, rect{W: 500, H: 240}, bigMain, work, 260, 160, 900, 560, false); !bOk || bChanged || m != bigMain {
+		t.Errorf("follow must not touch main: %+v %v", m, bChanged)
+	}
+	// 왼쪽에 자리를 만들면 본창이 오른쪽으로 밀린다
+	r, newMain, _, _ = fitDock(g_cszDockLeft, rect{W: 500, H: 240}, rect{X: 100, Y: 100, W: 1400, H: 600}, rect{X: 0, Y: 0, W: 1600, H: 1000}, 260, 160, 900, 560, true)
+	if r.X != 0 || r.W != 350 || newMain.X != 350 || newMain.right() != 1500 {
+		t.Errorf("left make room = mon %+v main %+v", r, newMain)
+	}
+	if !isDockSide("left") || isDockSide("middle") || isDockSide("") {
+		t.Error("isDockSide")
+	}
+}
+
+func TestMagnetSnap(t *testing.T) {
+	cases := []struct {
+		szName string
+		mon    rect
+		want   rect
+		szSide string
+	}{
+		// 본창 (100,100)-(1100,700)
+		{"오른쪽 바깥에 다가감 → 딱 붙고 크기 그대로", rect{X: 1115, Y: 300, W: 300, H: 200}, rect{X: 1100, Y: 300, W: 300, H: 200}, g_cszDockRight},
+		{"왼쪽 바깥(겹쳐 들어와도 iSnap 안이면)", rect{X: -190, Y: 300, W: 300, H: 200}, rect{X: -200, Y: 300, W: 300, H: 200}, g_cszDockLeft},
+		{"아래 바깥 + 왼끝 맞춤", rect{X: 110, Y: 715, W: 500, H: 200}, rect{X: 100, Y: 700, W: 500, H: 200}, g_cszDockBottom},
+		{"위 바깥 + 오른끝 맞춤", rect{X: 590, Y: -90, W: 500, H: 200}, rect{X: 600, Y: -100, W: 500, H: 200}, g_cszDockTop},
+		{"오른쪽 + 위끝 맞춤", rect{X: 1110, Y: 112, W: 300, H: 200}, rect{X: 1100, Y: 100, W: 300, H: 200}, g_cszDockRight},
+		{"멀면 그대로", rect{X: 1200, Y: 300, W: 300, H: 200}, rect{X: 1200, Y: 300, W: 300, H: 200}, ""},
+		{"변을 따라 멀면(세로로 떨어짐) 안 붙음", rect{X: 1105, Y: 800, W: 300, H: 200}, rect{X: 1105, Y: 800, W: 300, H: 200}, ""},
+		{"모서리: 둘 다 붙고 더 가까운 쪽", rect{X: 1110, Y: 705, W: 300, H: 200}, rect{X: 1100, Y: 700, W: 300, H: 200}, g_cszDockBottom},
+	}
+	for _, tc := range cases {
+		got, szSide := magnetSnap(tc.mon, g_rcMain, G_ciDockSnap)
+		if got != tc.want || szSide != tc.szSide {
+			t.Errorf("%s: got %+v %q want %+v %q", tc.szName, got, szSide, tc.want, tc.szSide)
+		}
+	}
+}
+
+func TestSlotSize(t *testing.T) {
+	mon := rect{W: 1200, H: 600}
+	if w, h := slotSize("", mon); w != 400 || h != 300 {
+		t.Errorf("floating 3x2 = %d %d", w, h)
+	}
+	if w, h := slotSize(g_cszDockTop, mon); w != 200 || h != 600 {
+		t.Errorf("horizontal 6 = %d %d", w, h)
+	}
+	if w, h := slotSize(g_cszDockRight, mon); w != 1200 || h != 100 {
+		t.Errorf("vertical 6 = %d %d", w, h)
+	}
+	if !bVertical(g_cszDockLeft) || bVertical(g_cszDockTop) || bVertical("") {
+		t.Error("bVertical")
+	}
+}
diff --git a/cli-manager-cr/main_dock_windows.go b/cli-manager-cr/main_dock_windows.go
new file mode 100644
index 0000000000000000000000000000000000000000..3e608df2bb62ba47e923ce9ba96b08076a19cdd7
--- /dev/null
+++ b/cli-manager-cr/main_dock_windows.go
@@ -0,0 +1,158 @@
+//go:build windows
+
+package main
+
+import (
+	"syscall"
+	"unsafe"
+
+	"github.com/wailsapp/wails/v3/pkg/application"
+)
+
+// Windows 10/11 창에는 보이지 않는 크기 조절 테두리(좌·우·아래 약 7px)가 있어 GetWindowRect 로 맞대면 틈이 생긴다.
+// DWM 의 "확장 프레임 경계"(보이는 테두리)로 재고, 그 차이만큼 더해 SetWindowPos 한다. 단위는 실제 화면 픽셀.
+
+var (
+	g_procGetWindowRect = syscall.NewLazyDLL("user32.dll").NewProc("GetWindowRect")
+	g_procSetWindowPos  = syscall.NewLazyDLL("user32.dll").NewProc("SetWindowPos")
+	g_procDwmGetAttr    = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
+	g_procMonitorFromWn = syscall.NewLazyDLL("user32.dll").NewProc("MonitorFromWindow")
+	g_procGetMonitorInf = syscall.NewLazyDLL("user32.dll").NewProc("GetMonitorInfoW")
+)
+
+// monitorInfo 는 MONITORINFO 다.
+type monitorInfo struct {
+	cbSize    uint32
+	rcMonitor winRect
+	rcWork    winRect
+	dwFlags   uint32
+}
+
+// workArea 는 창이 있는 모니터의 작업 영역(작업 표시줄 뺀 곳, 화면 픽셀)이다.
+func workArea(pWin *application.WebviewWindow) (rect, bool) {
+	if pWin == nil || pWin.NativeWindow() == nil {
+		return rect{}, false
+	}
+	hMon, _, _ := g_procMonitorFromWn.Call(uintptr(pWin.NativeWindow()), 2) // MONITOR_DEFAULTTONEAREST
+	if hMon == 0 {
+		return rect{}, false
+	}
+	info := monitorInfo{cbSize: uint32(unsafe.Sizeof(monitorInfo{}))}
+	if r, _, _ := g_procGetMonitorInf.Call(hMon, uintptr(unsafe.Pointer(&info))); r == 0 {
+		return rect{}, false
+	}
+	w := info.rcWork
+	return rect{X: int(w.iLeft), Y: int(w.iTop), W: int(w.iRight - w.iLeft), H: int(w.iBottom - w.iTop)}, true
+}
+
+const (
+	g_ciDwmaExtendedFrameBounds = 9
+	g_cuSwpNoZOrder             = 0x0004
+	g_cuSwpNoActivate           = 0x0010
+)
+
+type winRect struct{ iLeft, iTop, iRight, iBottom int32 }
+
+// outerAndVisible 는 창의 바깥 사각형(GetWindowRect)과 보이는 사각형(DWM)을 돌려준다. 실패하면 bOk=false.
+func outerAndVisible(pWin *application.WebviewWindow) (winRect, winRect, uintptr, bool) {
+	if pWin == nil {
+		return winRect{}, winRect{}, 0, false
+	}
+	pNative := pWin.NativeWindow()
+	if pNative == nil {
+		return winRect{}, winRect{}, 0, false
+	}
+	hWnd := uintptr(pNative)
+	var outer, visible winRect
+	if r, _, _ := g_procGetWindowRect.Call(hWnd, uintptr(unsafe.Pointer(&outer))); r == 0 {
+		return winRect{}, winRect{}, 0, false
+	}
+	visible = outer
+	if errLoad := g_procDwmGetAttr.Find(); errLoad == nil {
+		if hr, _, _ := g_procDwmGetAttr.Call(hWnd, g_ciDwmaExtendedFrameBounds, uintptr(unsafe.Pointer(&visible)), unsafe.Sizeof(visible)); hr != 0 {
+			visible = outer
+		}
+	}
+	return outer, visible, hWnd, true
+}
+
+// visibleRect 는 창의 보이는 사각형(화면 픽셀)이다.
+func visibleRect(pWin *application.WebviewWindow) (rect, bool) {
+	_, visible, _, bOk := outerAndVisible(pWin)
+	if !bOk {
+		return rect{}, false
+	}
+	return rect{X: int(visible.iLeft), Y: int(visible.iTop), W: int(visible.iRight - visible.iLeft), H: int(visible.iBottom - visible.iTop)}, true
+}
+
+// setVisibleRect 는 창의 보이는 사각형이 r 이 되게 옮기고 크기를 바꾼다(활성화하지 않음).
+func setVisibleRect(pWin *application.WebviewWindow, r rect) {
+	outer, visible, hWnd, bOk := outerAndVisible(pWin)
+	if !bOk {
+		return
+	}
+	iL := int(visible.iLeft - outer.iLeft)
+	iT := int(visible.iTop - outer.iTop)
+	iR := int(outer.iRight - visible.iRight)
+	iB := int(outer.iBottom - visible.iBottom)
+	application.InvokeSync(func() {
+		_, _, _ = g_procSetWindowPos.Call(hWnd, 0, uintptr(r.X-iL), uintptr(r.Y-iT), uintptr(r.W+iL+iR), uintptr(r.H+iT+iB),
+			g_cuSwpNoZOrder|g_cuSwpNoActivate)
+	})
+}
+
+// physicalMinSize 는 모니터 창 최소 크기(논리 단위)를 화면 픽셀로 바꾼다.
+func physicalMinSize(pWin *application.WebviewWindow, iW, iH int) (int, int) {
+	if pWin == nil {
+		return iW, iH
+	}
+	if pScreen, errScreen := pWin.GetScreen(); errScreen == nil && pScreen != nil && pScreen.ScaleFactor > 0 {
+		return int(float32(iW) * pScreen.ScaleFactor), int(float32(iH) * pScreen.ScaleFactor)
+	}
+	return iW, iH
+}
+
+// g_cuWmMoving 은 WM_MOVING 이다(끄는 동안 창이 옮겨질 자리를 lParam 의 RECT 로 알려 주고, 고치면 그 자리로 간다).
+const g_cuWmMoving = 0x0216
+
+// dockInterceptor 는 Wails 의 창 메시지 가로채기(WindowsOptions.WndProcInterceptor)다.
+// 모니터 창의 WM_MOVING 에서 자석 붙이기를 한다 — 끄는 도중에 본창 가장자리에 딱 붙는다(D184).
+// 메시지는 그대로 Wails 에 넘긴다(위치만 RECT 에서 고친다).
+func dockInterceptor(fnMon func() *monitorWindow) func(hWnd uintptr, uiMsg uint32, wParam, lParam uintptr) (uintptr, bool) {
+	return func(hWnd uintptr, uiMsg uint32, wParam, lParam uintptr) (uintptr, bool) {
+		if uiMsg != g_cuWmMoving || lParam == 0 {
+			return 0, false
+		}
+		if pMon := fnMon(); pMon != nil {
+			pMon.onMoving(hWnd, (*winRect)(unsafe.Add(unsafe.Pointer(nil), lParam))) // lParam 은 시스템이 준 RECT 주소
+		}
+		return 0, false
+	}
+}
+
+// onMoving 은 모니터 창을 끄는 중 옮겨질 자리(pRect, 바깥 사각형)를 자석 붙이기로 고친다.
+func (pMon *monitorWindow) onMoving(hWnd uintptr, pRect *winRect) {
+	pWin := pMon.current()
+	if pWin == nil || pWin.NativeWindow() == nil || uintptr(pWin.NativeWindow()) != hWnd {
+		return
+	}
+	outer, visible, _, bOk := outerAndVisible(pWin)
+	if !bOk {
+		return
+	}
+	iL, iT := int(visible.iLeft-outer.iLeft), int(visible.iTop-outer.iTop)
+	iR, iB := int(outer.iRight-visible.iRight), int(outer.iBottom-visible.iBottom)
+	prop := rect{X: int(pRect.iLeft) + iL, Y: int(pRect.iTop) + iT,
+		W: int(pRect.iRight-pRect.iLeft) - iL - iR, H: int(pRect.iBottom-pRect.iTop) - iT - iB}
+	main, bMain := pMon.mainUsable()
+	szSide := ""
+	if bMain {
+		iSnap, _ := physicalMinSize(pWin, G_ciDockSnap, 0)
+		prop, szSide = magnetSnap(prop, main, iSnap)
+	}
+	pMon.mtxData.Lock()
+	pMon.bMoving, pMon.szPending = true, szSide
+	pMon.mtxData.Unlock()
+	pRect.iLeft, pRect.iTop = int32(prop.X-iL), int32(prop.Y-iT)
+	pRect.iRight, pRect.iBottom = int32(prop.right()+iR), int32(prop.bottom()+iB)
+}
diff --git a/cli-manager-cr/main_monitor.go b/cli-manager-cr/main_monitor.go
new file mode 100644
index 0000000000000000000000000000000000000000..91f9d8ae76ba18eb0b52fc62edb96004929385e3
--- /dev/null
+++ b/cli-manager-cr/main_monitor.go
@@ -0,0 +1,383 @@
+package main
+
+import (
+	"encoding/json"
+	"os"
+	"path/filepath"
+	"strconv"
+	"sync"
+
+	"github.com/wailsapp/wails/v3/pkg/application"
+	"github.com/wailsapp/wails/v3/pkg/events"
+
+	"dariterm/internal/app"
+	"dariterm/internal/i18n"
+)
+
+// 모니터 창 (spec/ui/monitor.md, D183): 본창과 별개의 Wails v3 창. 화면은 같은 프런트를 `?view=monitor` 로 연다.
+//   - 본창에서 열고 닫는다(app.MonitorHost). 이미 있으면 앞으로 가져온다.
+//   - ✕: 모니터링이 있으면 "N개를 모두 멈추고 닫을까요?" 를 묻고, 닫으면 모두 멈춘다.
+//   - 본창을 닫으면 앱 전체가 끝나며(main.go) 이 창도 함께 끝난다. 앱이 죽으면 같은 프로세스라 함께 없어진다.
+
+// g_cszMonitorWindow 는 모니터 창의 이름이다.
+const g_cszMonitorWindow = "monitor"
+
+// 모니터 창 최소 크기(논리 단위). 붙였을 때 한 줄(세로·가로)로 세울 수 있게 작게 둔다.
+const (
+	g_ciMonitorMinW = 260
+	g_ciMonitorMinH = 160
+)
+
+// monitorWindowState 는 모니터 창의 마지막 위치·크기다 (데이터 폴더 monitor-window.json).
+type monitorWindowState struct {
+	M_iX int `json:"x"`
+	M_iY int `json:"y"`
+	M_iW int `json:"w"`
+	M_iH int `json:"h"`
+	// M_szDock 은 본창에 붙어 있던 쪽(left·right·top·bottom, 떠 있으면 빈 문자열, D184).
+	M_szDock string `json:"dock,omitempty"`
+}
+
+// monitorWindow 는 app.MonitorHost 구현이다.
+type monitorWindow struct {
+	mtxData   sync.Mutex
+	pHost     *lifecycleWindow
+	pWin      *application.WebviewWindow
+	bQuietEnd bool   // 프로그램이 닫는 중(묻지 않는다)
+	szDock    string // 본창에 붙은 쪽(D184), 떠 있으면 ""
+	lastDock  rect   // 마지막으로 붙여 둔 사각형(크기를 바꿨는지 알려고)
+	bMoving   bool   // 이번 끌기에서 WM_MOVING 자석을 거쳤다(Windows)
+	szPending string // 끄는 도중 자석이 붙인 쪽 — 놓으면 그쪽에 붙인다
+	floatSize rect   // 붙기 전(떠 있을 때) 크기 — 떼면 되돌린다(W·H 만 씀)
+}
+
+func (pMon *monitorWindow) statePath() string {
+	return filepath.Join(pMon.pHost.szDataDir, "monitor-window.json")
+}
+
+func (pMon *monitorWindow) loadState() (monitorWindowState, bool) {
+	bData, errRead := os.ReadFile(pMon.statePath())
+	if errRead != nil {
+		return monitorWindowState{}, false
+	}
+	var ws monitorWindowState
+	if json.Unmarshal(bData, &ws) != nil || ws.M_iW < 400 || ws.M_iH < 200 {
+		return monitorWindowState{}, false
+	}
+	return ws, true
+}
+
+func (pMon *monitorWindow) saveState(pWin *application.WebviewWindow) {
+	if pWin.IsMinimised() || pWin.IsMaximised() {
+		return
+	}
+	iX, iY := pWin.Position()
+	iW, iH := pWin.Size()
+	if bData, errJson := json.MarshalIndent(monitorWindowState{M_iX: iX, M_iY: iY, M_iW: iW, M_iH: iH, M_szDock: pMon.DockSide()}, "", "  "); errJson == nil {
+		_ = os.WriteFile(pMon.statePath(), bData, 0o600)
+	}
+}
+
+func (pMon *monitorWindow) current() *application.WebviewWindow {
+	pMon.mtxData.Lock()
+	defer pMon.mtxData.Unlock()
+	return pMon.pWin
+}
+
+// OpenMonitorWindow 는 모니터 창이 없으면 만들고, 있으면 보이고 앞으로 가져온다.
+func (pMon *monitorWindow) OpenMonitorWindow() {
+	if pWin := pMon.current(); pWin != nil {
+		pWin.Restore()
+		pWin.Show()
+		pWin.Focus()
+		return
+	}
+	opt := application.WebviewWindowOptions{
+		Name:                       g_cszMonitorWindow,
+		Title:                      i18n.T("be.mon.windowTitle"),
+		Width:                      1200,
+		Height:                     440,
+		MinWidth:                   g_ciMonitorMinW, // 좌우에 붙여 한 줄로 세울 수 있게 좁게(D184)
+		MinHeight:                  g_ciMonitorMinH,
+		URL:                        "/?view=monitor",
+		DefaultContextMenuDisabled: true,
+	}
+	szSavedDock := ""
+	if ws, bOk := pMon.loadState(); bOk {
+		opt.Width, opt.Height = ws.M_iW, ws.M_iH
+		opt.InitialPosition = application.WindowXY
+		opt.X, opt.Y = ws.M_iX, ws.M_iY
+		if isDockSide(ws.M_szDock) {
+			szSavedDock = ws.M_szDock
+		}
+	}
+	pWin := pMon.pHost.pApp.Window.NewWithOptions(opt)
+	pMon.mtxData.Lock()
+	pMon.pWin = pWin
+	pMon.bQuietEnd = false
+	pMon.szDock = ""
+	pMon.mtxData.Unlock()
+
+	// 자석 붙이기(D184): 끌기·크기 조절을 놓았을 때 본창 가장자리 가까이면 붙인다. 다시 열 때는 붙어 있던 쪽에 붙인다.
+	pWin.OnWindowEvent(events.Windows.WindowEndMove, func(*application.WindowEvent) { pMon.onDragEnd(pWin) })
+	pWin.OnWindowEvent(events.Windows.WindowEndResize, func(*application.WindowEvent) { pMon.onDragEnd(pWin) })
+	var onceDock sync.Once
+	pWin.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
+		onceDock.Do(func() {
+			if szSavedDock != "" {
+				pMon.dockTo(pWin, szSavedDock, true)
+			}
+		})
+	})
+
+	pWin.RegisterHook(events.Common.WindowClosing, func(pEvent *application.WindowEvent) {
+		pMon.mtxData.Lock()
+		bQuiet := pMon.bQuietEnd
+		pMon.mtxData.Unlock()
+		pMgr := pMon.pHost.pService.Monitor()
+		if !bQuiet && !pMon.pHost.closing() && pMgr != nil && pMgr.Count() > 0 && !pMon.confirmStop(pWin, pMgr.Count()) {
+			pEvent.Cancel()
+			return
+		}
+		pMon.saveState(pWin)
+		if pMgr != nil {
+			pMgr.RemoveAll()
+		}
+		pMon.mtxData.Lock()
+		if pMon.pWin == pWin {
+			pMon.pWin = nil
+		}
+		pMon.mtxData.Unlock()
+		pMon.emitWindow(false)
+	})
+	pWin.Show()
+	pWin.Focus()
+	pMon.emitWindow(true)
+}
+
+// DockSide 는 모니터 창이 본창에 붙은 쪽이다(떠 있거나 창이 없으면 "") (app.MonitorHost).
+func (pMon *monitorWindow) DockSide() string {
+	pMon.mtxData.Lock()
+	defer pMon.mtxData.Unlock()
+	if pMon.pWin == nil {
+		return ""
+	}
+	return pMon.szDock
+}
+
+// mainUsable 은 본창이 붙일 수 있는 상태인지다(최대화·최소화가 아니고 보이는 사각형을 읽을 수 있음).
+func (pMon *monitorWindow) mainUsable() (rect, bool) {
+	pMain := pMon.pHost.main()
+	if pMain == nil || pMain.IsMinimised() || pMain.IsMaximised() {
+		return rect{}, false
+	}
+	return visibleRect(pMain)
+}
+
+// onDragEnd 는 모니터 창을 끌거나 크기를 바꾼 뒤 놓았을 때다: 붙어 있다가 크기만 바꿨으면 그 쪽에 다시 맞추고,
+// 아니면 본창 가장자리와의 거리로 붙일지 뗄지 정한다.
+func (pMon *monitorWindow) onDragEnd(pWin *application.WebviewWindow) {
+	mon, bOk := visibleRect(pWin)
+	if !bOk {
+		return
+	}
+	pMon.mtxData.Lock()
+	szDock, last := pMon.szDock, pMon.lastDock
+	bMoving, szPending := pMon.bMoving, pMon.szPending
+	pMon.bMoving, pMon.szPending = false, ""
+	pMon.mtxData.Unlock()
+	if bMoving {
+		// 끄는 도중 자석(WM_MOVING)이 정한 쪽대로: 붙었으면 그쪽에 맞추고, 아니면 뗀다.
+		if szPending != "" {
+			// 붙는 방향(세로 한 줄·가로 한 줄)이 바뀌면 칸 하나 크기로 줄인다(D184): 좌우면 폭을, 상하면 높이를.
+			if bVertical(szPending) != bVertical(szDock) || szDock == "" {
+				pMon.shrinkToSlot(pWin, szDock, szPending)
+			}
+			pMon.dockTo(pWin, szPending, true)
+		} else {
+			if szDock != "" {
+				pMon.restoreFloatSize(pWin) // 붙어 있다가 떨어졌다 — 붙기 전 크기로
+			}
+			pMon.setDock("")
+		}
+		return
+	}
+	if szDock != "" && (mon.W != last.W || mon.H != last.H) && absInt(mon.X-last.X) <= G_ciDockSnap+last.W && absInt(mon.Y-last.Y) <= G_ciDockSnap+last.H {
+		pMon.dockTo(pWin, szDock, true) // 붙은 채로 크기만 바꿨다
+		return
+	}
+	main, bMain := pMon.mainUsable()
+	szSide := ""
+	if bMain {
+		szSide = snapSide(mon, main, G_ciDockSnap)
+	}
+	if szSide == "" {
+		pMon.setDock("")
+		return
+	}
+	pMon.dockTo(pWin, szSide, true)
+}
+
+// dockTo 는 모니터 창을 본창의 szSide 쪽에 붙인다.
+// bMakeRoom 이면(사용자가 놓았을 때·다시 열 때) 화면에 자리가 모자랄 때 본창을 줄여 자리를 만든다.
+// 본창을 따라갈 때(followMain)는 본창을 건드리지 않고 모니터 창만 맞춘다.
+// bVertical 은 그쪽에 붙으면 칸이 세로 한 줄로 서는지다(좌우). 떠 있으면 false.
+func bVertical(szSide string) bool { return szSide == g_cszDockLeft || szSide == g_cszDockRight }
+
+// shrinkToSlot 은 모니터 창을 칸 하나 크기로 줄인다 — 좌우에 붙을 때는 폭을, 상하에 붙을 때는 높이를 (사용자 "좌우로 붙을 때
+// 모니터링 창의 폭이 하나의 cpu & mem 모니터링 크기로 줄어들어야 한다", D184). 칸 하나의 크기는 지금 배치에서 구한다(slotSize).
+func (pMon *monitorWindow) shrinkToSlot(pWin *application.WebviewWindow, szFrom string, szTo string) {
+	mon, bOk := visibleRect(pWin)
+	if !bOk {
+		return
+	}
+	if szFrom == "" {
+		pMon.mtxData.Lock()
+		pMon.floatSize = mon // 떼면 이 크기로 되돌린다
+		pMon.mtxData.Unlock()
+	}
+	iSlotW, iSlotH := slotSize(szFrom, mon)
+	if bVertical(szTo) {
+		mon.W = iSlotW
+	} else {
+		mon.H = iSlotH
+	}
+	setVisibleRect(pWin, mon)
+}
+
+// restoreFloatSize 는 떼었을 때 붙기 전 크기로 되돌린다(왼쪽 위 자리는 그대로). 모르면 그대로 둔다.
+func (pMon *monitorWindow) restoreFloatSize(pWin *application.WebviewWindow) {
+	pMon.mtxData.Lock()
+	size := pMon.floatSize
+	pMon.mtxData.Unlock()
+	mon, bOk := visibleRect(pWin)
+	if !bOk || size.W <= 0 || size.H <= 0 {
+		return
+	}
+	mon.W, mon.H = size.W, size.H
+	setVisibleRect(pWin, mon)
+}
+
+func (pMon *monitorWindow) dockTo(pWin *application.WebviewWindow, szSide string, bMakeRoom bool) {
+	main, bMain := pMon.mainUsable()
+	mon, bMon := visibleRect(pWin)
+	if !bMain || !bMon {
+		return
+	}
+	pMain := pMon.pHost.main()
+	work, bWork := workArea(pMain)
+	if !bWork {
+		work = rect{X: -1 << 20, Y: -1 << 20, W: 1 << 21, H: 1 << 21} // 모르면 자리 제한 없음
+	}
+	iMinW, iMinH := physicalMinSize(pWin, g_ciMonitorMinW, g_ciMonitorMinH)
+	iMainMinW, iMainMinH := physicalMinSize(pMain, 900, 560)
+	target, newMain, bMainChanged, bOk := fitDock(szSide, mon, main, work, iMinW, iMinH, iMainMinW, iMainMinH, bMakeRoom)
+	if !bOk {
+		pMon.setDock("")
+		return
+	}
+	if bMainChanged {
+		setVisibleRect(pMain, newMain) // 본창의 이동·크기 이벤트로 followMain 이 다시 맞춘다(같은 결과)
+	}
+	setVisibleRect(pWin, target)
+	if after, bAfter := visibleRect(pWin); bAfter {
+		target = after
+	}
+	pMon.mtxData.Lock()
+	pMon.lastDock = target
+	pMon.mtxData.Unlock()
+	pMon.setDock(szSide)
+}
+
+// followMain 은 본창을 옮기거나 크기를 바꿨을 때, 붙어 있으면 따라가게 한다.
+func (pMon *monitorWindow) followMain() {
+	pWin := pMon.current()
+	if pWin == nil || pMon.DockSide() == "" {
+		return
+	}
+	if _, bMain := pMon.mainUsable(); !bMain {
+		return // 최대화·최소화 동안은 두고, 되돌리면 다시 맞춘다
+	}
+	pMon.dockTo(pWin, pMon.DockSide(), false)
+}
+
+// setDock 은 붙은 쪽을 바꾸고, 바뀌었으면 모니터 창 화면에 알린다(칸 배치를 바꾸게).
+func (pMon *monitorWindow) setDock(szSide string) {
+	pMon.mtxData.Lock()
+	bChanged := pMon.szDock != szSide
+	pMon.szDock = szSide
+	pMon.mtxData.Unlock()
+	if bChanged {
+		if pService := pMon.pHost.pService; pService != nil {
+			pService.Router().Emit("monitor.dock", map[string]any{"side": szSide})
+		}
+	}
+}
+
+// emitWindow 는 모니터 창이 열리고 닫힌 것을 본창 화면에 알린다(위쪽 아이콘의 켜진 모양).
+func (pMon *monitorWindow) emitWindow(bOpen bool) {
+	if pService := pMon.pHost.pService; pService != nil {
+		pService.Router().Emit("monitor.window", map[string]any{"open": bOpen})
+	}
+}
+
+// confirmStop 은 "모니터링 N개를 모두 멈추고 창을 닫을까요?" 를 묻는다. 닫기면 true.
+func (pMon *monitorWindow) confirmStop(pWin *application.WebviewWindow, iCount int) bool {
+	szClose, szCancel := i18n.T("be.mon.closeOk"), i18n.T("common.cancel")
+	szChoice := ""
+	dlg := pMon.pHost.pApp.Dialog.Question().
+		SetTitle(i18n.T("be.mon.windowTitle")).
+		SetMessage(i18n.T("be.mon.closeAsk", "count", strconv.Itoa(iCount))).
+		AttachToWindow(pWin)
+	dlg.AddButton(szClose).OnClick(func() { szChoice = szClose })
+	dlg.AddButton(szCancel).OnClick(func() { szChoice = szCancel }).SetAsDefault().SetAsCancel()
+	dlg.Show()
+	return szChoice == szClose
+}
+
+// CloseMonitorWindow 는 모니터 창이 있으면 묻지 않고 닫는다(본창의 닫기 버튼·신호 감시).
+func (pMon *monitorWindow) CloseMonitorWindow() {
+	pWin := pMon.current()
+	if pWin == nil {
+		return
+	}
+	pMon.mtxData.Lock()
+	pMon.bQuietEnd = true
+	pMon.mtxData.Unlock()
+	pWin.Close()
+}
+
+// MonitorWindowOpen 은 모니터 창이 떠 있는지다.
+func (pMon *monitorWindow) MonitorWindowOpen() bool {
+	return pMon.current() != nil
+}
+
+// MainWindowMinimised 는 본창이 최소화돼 있는지다.
+func (pMon *monitorWindow) MainWindowMinimised() bool {
+	if pMain := pMon.pHost.main(); pMain != nil {
+		return pMain.IsMinimised()
+	}
+	return false
+}
+
+// SaveFileAs 는 저장 대화상자를 연다(모니터 창이 있으면 그 창 위에). 취소면 bOk=false.
+func (pMon *monitorWindow) SaveFileAs(szTitle string, szDefaultName string, szFilterName string, szPattern string) (string, bool) {
+	opt := &application.SaveFileDialogOptions{
+		Title:     szTitle,
+		Directory: documentsDir(),
+		Filename:  szDefaultName,
+		Filters:   []application.FileFilter{{DisplayName: szFilterName, Pattern: szPattern}},
+	}
+	if pWin := pMon.current(); pWin != nil {
+		opt.Window = pWin
+	} else if pMain := pMon.pHost.main(); pMain != nil {
+		opt.Window = pMain
+	}
+	szPath, errDialog := pMon.pHost.pApp.Dialog.SaveFileWithOptions(opt).PromptForSingleSelection()
+	if errDialog != nil || szPath == "" {
+		return "", false
+	}
+	return szPath, true
+}
+
+var _ app.MonitorHost = (*monitorWindow)(nil)
diff --git a/cli-manager-cr/main_window.go b/cli-manager-cr/main_window.go
index 9fcde152a9de1870a7eb5912f69e8554dfc97089..444cc8d74222fbc93064e761f4bf9ad2c8077f79 100644
--- a/cli-manager-cr/main_window.go
+++ b/cli-manager-cr/main_window.go
@@ -1,38 +1,46 @@
 package main
 
 import (
-	"context"
 	"dariterm/internal/i18n"
 	"encoding/json"
 	"os"
 	"path/filepath"
 	"sync"
 
-	"github.com/wailsapp/wails/v2/pkg/runtime"
+	"github.com/wailsapp/wails/v3/pkg/application"
 
 	"dariterm/internal/app"
 )
 
-// lifecycleWindow 는 창 상태, 종료 확인, 백업 대화상자를 Wails 런타임으로 구현한다 (lifecycle.md §4·§5, app.BackupDialogs).
+// lifecycleWindow 는 창 상태, 종료 확인, 백업 대화상자를 Wails v3 창 API 로 구현한다 (lifecycle.md §4·§5, app.BackupDialogs).
 type lifecycleWindow struct {
 	mtxData   sync.Mutex
-	ctxApp    context.Context
+	pApp      *application.App
+	pMain     *application.WebviewWindow
 	szDataDir string
 	pService  *app.Service
+	bClosing  bool // 종료를 확정했다 — 그 뒤의 창 닫기는 묻지 않는다
 }
 
-// setContext 는 시작 때 Wails 컨텍스트를 받는다.
-func (pWin *lifecycleWindow) setContext(ctxApp context.Context) {
+// main 은 본창을 돌려준다 (만들기 전이면 nil).
+func (pWin *lifecycleWindow) main() *application.WebviewWindow {
 	pWin.mtxData.Lock()
 	defer pWin.mtxData.Unlock()
-	pWin.ctxApp = ctxApp
+	return pWin.pMain
 }
 
-// context 는 현재 Wails 컨텍스트를 돌려준다.
-func (pWin *lifecycleWindow) context() context.Context {
+// closing 은 종료를 확정했는지다.
+func (pWin *lifecycleWindow) closing() bool {
 	pWin.mtxData.Lock()
 	defer pWin.mtxData.Unlock()
-	return pWin.ctxApp
+	return pWin.bClosing
+}
+
+// markClosing 은 종료를 확정한다.
+func (pWin *lifecycleWindow) markClosing() {
+	pWin.mtxData.Lock()
+	defer pWin.mtxData.Unlock()
+	pWin.bClosing = true
 }
 
 // rememberWindow 는 설정 "창 크기·위치 기억"을 읽는다 (기본 켬).
@@ -67,44 +75,43 @@ func initialWindow(pService *app.Service, szDataDir string) (iW int, iH int, bMa
 
 // placeWindow 는 화면이 준비되면 저장된 위치를 적용한다 (화면 밖이면 가운데, lifecycle.md §4).
 func (pWin *lifecycleWindow) placeWindow(ws app.WindowState) {
-	ctxApp := pWin.context()
-	if ctxApp == nil {
+	pMain := pWin.main()
+	if pMain == nil {
 		return
 	}
 	if !rememberWindow(pWin.pService) || !ws.M_bHasPos {
-		runtime.WindowCenter(ctxApp)
+		pMain.Center()
 		return
 	}
 	iScreenW, iScreenH := 0, 0
-	if slScreens, errScreens := runtime.ScreenGetAll(ctxApp); errScreens == nil {
-		for _, screen := range slScreens {
-			if screen.IsPrimary {
-				iScreenW, iScreenH = screen.Width, screen.Height
-			}
-		}
+	if pPrimary := pWin.pApp.Screen.GetPrimary(); pPrimary != nil {
+		iScreenW, iScreenH = pPrimary.Size.Width, pPrimary.Size.Height
 	}
 	iX, iY, bCenter := app.StartupPlacement(ws, iScreenW, iScreenH)
 	if bCenter {
-		runtime.WindowCenter(ctxApp)
+		pMain.Center()
 		return
 	}
-	runtime.WindowSetPosition(ctxApp, iX, iY)
+	pMain.SetPosition(iX, iY)
 }
 
 // beforeClose 는 창 닫기 요청을 처리한다. 세션이 있으면 확인하고, 취소하면 true(닫지 않음)를 돌려준다.
-func (pWin *lifecycleWindow) beforeClose(pService *app.Service) bool {
-	ctxApp := pWin.context()
+func (pWin *lifecycleWindow) beforeClose() bool {
+	pService := pWin.pService
 	slConnected := app.ConnectedSessions(pService.SessionInfos())
 	if app.NeedsCloseConfirm(len(slConnected)) {
-		szChoice, errDialog := runtime.MessageDialog(ctxApp, runtime.MessageDialogOptions{
-			Type:          runtime.QuestionDialog,
-			Title:         "DariTerm",
-			Message:       app.CloseConfirmText(len(slConnected), app.CountKeepSessions(slConnected)),
-			Buttons:       []string{i18n.T("be.close.quit"), i18n.T("common.cancel")},
-			DefaultButton: i18n.T("common.cancel"),
-			CancelButton:  i18n.T("common.cancel"),
-		})
-		if !app.IsQuitChoice(szChoice, errDialog != nil) {
+		szQuit, szCancel := i18n.T("be.close.quit"), i18n.T("common.cancel")
+		szChoice := ""
+		dlg := pWin.pApp.Dialog.Question().
+			SetTitle("DariTerm").
+			SetMessage(app.CloseConfirmText(len(slConnected), app.CountKeepSessions(slConnected)))
+		if pMain := pWin.main(); pMain != nil {
+			dlg.AttachToWindow(pMain)
+		}
+		dlg.AddButton(szQuit).OnClick(func() { szChoice = szQuit })
+		dlg.AddButton(szCancel).OnClick(func() { szChoice = szCancel }).SetAsDefault().SetAsCancel()
+		dlg.Show() // 버튼 콜백까지 끝난 뒤 돌아온다
+		if !app.IsQuitChoice(szChoice, false) {
 			return true
 		}
 	}
@@ -116,22 +123,29 @@ func (pWin *lifecycleWindow) beforeClose(pService *app.Service) bool {
 
 // saveWindow 는 닫기 직전의 창 상태를 window.json 에 저장한다 (최대화면 일반 상태를 보존).
 func (pWin *lifecycleWindow) saveWindow() {
-	ctxApp := pWin.context()
+	pMain := pWin.main()
+	if pMain == nil {
+		return
+	}
 	prev, bHave := app.LoadWindowState(pWin.szDataDir)
-	bMaximised := runtime.WindowIsMaximised(ctxApp)
-	iX, iY := runtime.WindowGetPosition(ctxApp)
-	iW, iH := runtime.WindowGetSize(ctxApp)
+	bMaximised := pMain.IsMaximised()
+	iX, iY := pMain.Position()
+	iW, iH := pMain.Size()
 	_ = app.SaveWindowState(pWin.szDataDir, app.CloseState(prev, bHave, iX, iY, iW, iH, bMaximised))
 }
 
 // SaveFile 은 백업 저장 대화상자를 연다 (기본 폴더는 문서 폴더). 취소하면 bOk=false.
 func (pWin *lifecycleWindow) SaveFile(szDefaultName string, szFilterName string, szPattern string) (string, bool) {
-	szPath, errDialog := runtime.SaveFileDialog(pWin.context(), runtime.SaveDialogOptions{
-		Title:            i18n.T("be.dlg.saveBackup"),
-		DefaultDirectory: documentsDir(),
-		DefaultFilename:  szDefaultName,
-		Filters:          []runtime.FileFilter{{DisplayName: szFilterName, Pattern: szPattern}},
-	})
+	opt := &application.SaveFileDialogOptions{
+		Title:     i18n.T("be.dlg.saveBackup"),
+		Directory: documentsDir(),
+		Filename:  szDefaultName,
+		Filters:   []application.FileFilter{{DisplayName: szFilterName, Pattern: szPattern}},
+	}
+	if pMain := pWin.main(); pMain != nil {
+		opt.Window = pMain
+	}
+	szPath, errDialog := pWin.pApp.Dialog.SaveFileWithOptions(opt).PromptForSingleSelection()
 	if errDialog != nil || szPath == "" {
 		return "", false
 	}
@@ -140,10 +154,15 @@ func (pWin *lifecycleWindow) SaveFile(szDefaultName string, szFilterName string,
 
 // OpenFile 은 백업 열기 대화상자를 연다. 취소하면 bOk=false.
 func (pWin *lifecycleWindow) OpenFile(szFilterName string, szPattern string) (string, bool) {
-	szPath, errDialog := runtime.OpenFileDialog(pWin.context(), runtime.OpenDialogOptions{
-		Title:   i18n.T("be.dlg.openBackup"),
-		Filters: []runtime.FileFilter{{DisplayName: szFilterName, Pattern: szPattern}},
-	})
+	opt := &application.OpenFileDialogOptions{
+		Title:          i18n.T("be.dlg.openBackup"),
+		CanChooseFiles: true,
+		Filters:        []application.FileFilter{{DisplayName: szFilterName, Pattern: szPattern}},
+	}
+	if pMain := pWin.main(); pMain != nil {
+		opt.Window = pMain
+	}
+	szPath, errDialog := pWin.pApp.Dialog.OpenFileWithOptions(opt).PromptForSingleSelection()
 	if errDialog != nil || szPath == "" {
 		return "", false
 	}
diff --git a/cli-manager-cr/spec/README.md b/cli-manager-cr/spec/README.md
index 1da72391a0534fb34fa457d34c88194233ed1c63..bcae418de933468d52f872dcf73d5676499a6cb8 100644
--- a/cli-manager-cr/spec/README.md
+++ b/cli-manager-cr/spec/README.md
@@ -31,6 +31,8 @@
 | behavior/session.md | 접속 수명주기, 재접속, 세션 유지(tmux), 점프 호스트, 포워딩 | ready |
 | behavior/zmodem.md | ZMODEM 파일 전송(서버의 sz·rz): 시작 감지, 받기·보내기, 진행 표시, 취소, 한도 (D114) | ready |
 | behavior/ssh-keys.md | SSH 키 만들기(Ed25519·RSA)·공개 키 보기·열린 연결로 서버 authorized_keys 에 등록 (2026-11-28, D162) | ready |
+| behavior/monitor.md | 서버 모니터링: SSH 별개 exec 채널의 셸 반복문으로 CPU·메모리를 주기(1~60초)마다 읽기, 최대 6대, 1시간 보관, 상태·다시 시도, 모니터 창과 본창(신호 감시), Excel 내보내기 (2026-12-03, D183) | ready |
+| ui/monitor.md | 본창의 모니터 아이콘(위쪽·창 머리글)·닫기 확인과 별도 모니터 창(6칸 꺾은선·툴팁) (2026-12-03, D183) | ready |
 | behavior/serial-tools.md | 시리얼 칸의 HEX 보기·HEX 보내기·XMODEM(체크섬·CRC·1K) 보내기·받기 (2026-11-28, D163·D164) | ready |
 | behavior/license.md | 사용 용도(개인/업무 30일 평가), 회사 PC 안내, 시작 알림, 업무용 라이선스 키 형식·확인 (D78) | ready |
 | behavior/i18n.md | 10개 언어, 첫 실행 언어 선택, OS 언어 맞추기, 언어 파일(locales/*.json), 즉시 바꾸기 (D75) | ready |
diff --git a/cli-manager-cr/spec/behavior/lifecycle.md b/cli-manager-cr/spec/behavior/lifecycle.md
index 659b5aaebd34ab2390195f372a62bc708452444a..966e92b90351aa68dfbe482faa2a5d7f57da9835 100644
--- a/cli-manager-cr/spec/behavior/lifecycle.md
+++ b/cli-manager-cr/spec/behavior/lifecycle.md
@@ -39,6 +39,7 @@
 
 ## 5. 종료
 - 창을 닫을 때 **연결된 세션이 하나라도 있으면** 확인 대화상자(운영체제 질문 대화상자): 제목 "DariTerm", 본문 `연결된 세션 {n}개가 있습니다. 모두 닫고 종료할까요?` + (세션 유지 중인 연결이 있으면 빈 줄 뒤에) `세션 유지(tmux) 중인 창 {k}개는 앱을 닫아도 안의 프로그램이 계속 실행되고, 다시 열면 그 화면에 그대로 붙습니다. 완전히 끝내려면 그 창에서 exit 를 입력하세요.`, 버튼 [종료] [취소](기본값·취소 키 = 취소). 취소하면 종료하지 않는다.
+  - (2026-12-03, Wails v3 로 옮김 D182) v3 는 질문 대화상자에 **지정한 버튼 이름**(종료/취소)을 쓰고(공용 컨트롤 v6 매니페스트가 있을 때 TaskDialog, 없으면 예/아니요 메시지 상자로 대체) 누른 버튼의 콜백으로 결과를 받는다. **본창을 닫으면 다른 창(모니터 창)이 떠 있어도 앱 전체를 끝낸다**(behavior/monitor.md §4). 아래 v2 때의 판정 규칙은 그대로 둔다(예/아니요 대체에서도 맞다).
   - **구현 주의(Windows)**: 앱 런타임(Wails)의 Windows 질문 대화상자는 지정한 버튼 이름을 쓰지 않고 **시스템 버튼("예(Y)"/"아니요(N)")으로 표시하며, 선택 결과로 `"Yes"` / `"No"` 문자열을 돌려준다**(비 Windows 는 지정한 이름을 돌려줄 수 있다). 따라서 "종료 선택"의 판정은 반환값이 `"종료"`, `"Yes"`, `"예"`, `"예(Y)"` 중 하나인 경우로 한다. 반환값이 이들 중 하나도 아니거나 오류면 취소로 본다. (이 판정이 틀리면 확인에서 "예"를 눌러도 앱이 종료되지 않는다 — 통합 점검에서 발견된 결함.)
   - 이 판정은 반드시 **순수 함수로 분리해 단위 테스트**한다.
   - **종료 정리**: 종료를 확인하면 모든 세션 정리(로컬 셸 자식 프로세스 종료, SSH 연결 닫기)를 시도하되 **최대 약 3초만 기다리고**, 그래도 끝나지 않으면 정리를 두고 종료를 우선한다(앱이 종료되지 않는 것이 더 큰 결함). 단 **로컬 셸 자식 프로세스는 앱 종료 뒤에 남지 않아야 한다**(종료 때 강제 종료하거나 앱과 수명을 묶는다).
diff --git a/cli-manager-cr/spec/behavior/monitor.md b/cli-manager-cr/spec/behavior/monitor.md
new file mode 100644
index 0000000000000000000000000000000000000000..59c0e06be435763b5f288a0eb955b1aff9cf0baf
--- /dev/null
+++ b/cli-manager-cr/spec/behavior/monitor.md
@@ -0,0 +1,76 @@
+# 서버 모니터링 (CPU·메모리·디스크)
+
+> 작성: 2026-12-03, 이 저장소에서 새로 설계한 기능(기존 앱에 없음, D183). 작성 방식: 새 설계.
+> 화면은 [../ui/monitor.md](../ui/monitor.md). 모니터 창은 본창과 별개의 창이라 Wails v3 가 필요하다(D182).
+
+## 1. 대상
+
+- **SSH 세션만**. 텔넷·시리얼·로컬 터미널은 안 된다(채널 `monitor.add` 오류 "SSH 연결만 모니터링할 수 있습니다").
+- 동시에 **최대 6개**. 칸은 0~5 번, 넣을 때 **비어 있는 첫 칸**.
+- **서버 하나에 모니터링은 하나**(2026-12-03 사용자 "서버 1개에 모니터링은 1개만 허용"): 같은 서버 = 저장된 서버면 서버 항목 id 가 같음, 저장하지 않은 즉석 접속이면 접속 대상(`user@host:port`, 대소문자 무시)이 같음. 그 서버를 이미 모니터링 중이면(같은 창을 다시 누르든, 같은 서버를 연 다른 창이든) 새 칸을 만들지 않고 모니터 창을 앞으로 가져오며 화면은 "이미 모니터링 중" 알림 창을 띄운다. 이 판정은 6칸이 찼는지보다 먼저 한다.
+- 서버 OS: **Linux·macOS·FreeBSD·Windows**(2026-12-03, D187 — 사용자 "os 를 보고 각 os 에 맞는 명령어를 사용하도록", 처음엔 리눅스만). 그 밖(AIX·Solaris·OpenBSD·장비 셸 등)은 칸 상태 `unsupported` 로 멈춘다. OS 별 방법은 §2.1.
+
+## 2. 읽는 방법
+
+- 세션의 SSH 연결에서 **터미널과 별개의 exec 채널을 하나 열어 둔다**(칸마다 하나). 메인 창·화면·세션 로그에는 아무것도 들어가지 않는다.
+- 서버에서 도는 명령(로그인 셸이 csh·fish 여도 되게 `sh -c '…'`). 아래는 리눅스 갈래만 보인 것이고, 실제로는 `uname -s` 로 macOS·FreeBSD 갈래를 고르며 df 는 `df -Pk` 다(§2.1, D187):
+  `i=0; while :; do read -r l < /proc/stat && echo "C $l"; while read -r k v u; do case $k in MemTotal:|MemAvailable:|MemFree:|Buffers:|Cached:) echo "M $k $v";; esac; done < /proc/meminfo; if [ $((i % K)) -eq 0 ]; then df -P 2>/dev/null | while read -r d; do echo "D $d"; done; fi; i=$((i+1)); echo E; sleep N; done`
+  — 셸 내장 `read` 로만 읽어 주기마다 새로 뜨는 프로세스는 `sleep` 하나. 표본 하나에 약 150바이트.
+  - **디스크 용량**(2026-12-03, D186): K = ⌈60 / N⌉ 번째 표본마다(약 1분에 한 번, **첫 표본에는 바로**) `df -P` 를 함께 읽는다. 용량은 천천히 변하므로 CPU·메모리처럼 자주 읽지 않는다.
+- 주기 N 은 설정 `monitorIntervalSec`(1~60초, 기본 5). 바꾸면 읽는 중인 칸을 새 주기로 다시 시작한다(그때까지의 표본은 그대로).
+- 값:
+  - **CPU %** = 두 표본 사이에서 (전체 − 쉼) / 전체 × 100. 전체 = `/proc/stat` 첫 줄(모든 코어 합) user+nice+system+idle+iowait+irq+softirq+steal, 쉼 = idle+iowait. 코어 수와 상관없이 0~100. **첫 표본에는 없다**(차이가 필요).
+  - **메모리 %** = (MemTotal − MemAvailable) / MemTotal × 100. MemAvailable 이 없는 옛 커널(3.14 전)은 MemFree+Buffers+Cached 를 쓸 수 있는 양으로 본다. 캐시는 사용으로 치지 않는다(`free` 의 available 기준).
+  - 소수 첫째 자리. 없는 값은 −1.
+  - **디스크 %** = 마운트 지점마다 `df -P` 의 Capacity(Use%). 실제 디스크만 남긴다: 파일시스템이 tmpfs·devtmpfs·udev·overlay·shm·none·rootfs·efivarfs·squashfs·devfs·map 이거나 `/dev/loop*` 이면 빼고, 마운트가 `/proc`·`/sys`·`/run`·`/dev`·`/snap` 아래이거나 크기 0 이면 뺀다. 같은 장치를 여러 곳에 마운트했으면(bind mount) 가장 짧은 마운트 하나만. 사용률 높은 순으로 정렬해 그 표본에 싣는다(크기·남은 양 KB 와 함께). df 를 못 읽으면(없거나 실패) 디스크만 없고 CPU·메모리는 그대로.
+- 표본은 받은 시각(이 PC)과 함께 **1시간** 보관한다(1시간보다 오래된 것은 버림). 앱을 끄거나 칸을 닫으면 사라진다.
+
+### 2.1 OS 별 읽는 방법 (2026-12-03, D187)
+
+명령은 두 가지다. 먼저 **유닉스용 sh 반복문**을 연다(위 §2 의 명령에 갈래를 더한 것). 반복문은 처음에 `uname -s` 로 OS 를 보고 갈래를 고른다. 이 채널이 **표본 없이 바로 끝나면**(sh 가 없는 Windows 서버 — cmd 가 "sh 를 찾을 수 없음") **Windows 용 PowerShell 명령**으로 다시 연다. 한쪽이 표본을 보내면 그 뒤로는(끊겨 다시 열어도) 그 명령만 쓴다. 연결이 살아 있는데 두 명령 모두 표본 없이 끝나면 `unsupported`. 서버 항목에 저장된 OS(D178)는 보지 않는다 — 모르거나(`unknown`) 바뀌었을 수 있어서.
+
+| OS (`uname -s`) | CPU % | 메모리 % (캐시는 쓸 수 있는 양으로) | 디스크 |
+|---|---|---|---|
+| Linux(그 밖 — WSL·Cygwin·Git Bash 처럼 `/proc` 가 있는 것 포함) | `/proc/stat` 첫 줄, 두 표본의 차이(§2) | `/proc/meminfo` (§2) | `df -Pk` |
+| Darwin (macOS) | 표본마다 `iostat -n 0 -c 2 -w 1` 의 마지막 줄 `us sy id …` 에서 100 − id (1초 동안 잰 값, **첫 표본부터 있다**). 그 1초만큼 `sleep` 을 줄인다(주기 1초면 0) | 전체 = `sysctl hw.memsize`(바이트), 쓸 수 있는 양 = `vm_stat` 의 (Pages free + Pages inactive + Pages speculative) × 페이지 크기(`vm_stat` 머리줄 "page size of N bytes", 없으면 4096) | `df -Pk`, `/System/Volumes/` 아래는 `Data` 말고 뺀다(Preboot·VM·Update 등 시스템 볼륨) |
+| FreeBSD | `sysctl kern.cp_time`(누적 틱 user nice sys intr idle), 두 표본의 차이, 쉼 = idle | 전체 = `hw.physmem`, 쓸 수 있는 양 = (`vm.stats.vm.v_free_count` + `v_inactive_count`) × `hw.pagesize` | `df -Pk` |
+| Windows (OpenSSH 서버, 기본 셸 cmd 든 PowerShell 이든) | WMI `Win32_PerfRawData_PerfOS_Processor`(`_Total`)의 쉼 시간 원시값과 시각(100ns)으로 두 표본의 차이. 성능 카운터 이름(`Get-Counter`)은 Windows 언어마다 달라 쓰지 않는다 | `Win32_OperatingSystem` 의 TotalVisibleMemorySize · FreePhysicalMemory(KB, 작업 관리자의 "사용 가능") | `Win32_LogicalDisk` 중 로컬 디스크(DriveType 3), 이름은 `C:` 처럼 |
+
+- 모든 갈래가 같은 줄 모양으로 내보내 같은 해석을 탄다(리눅스 모양 CPU·메모리 줄, sysctl `이름: 값` 줄, `vm_stat` 줄, iostat 줄, df 줄, 표본 끝).
+- Windows 명령은 `powershell -NoProfile -NonInteractive -EncodedCommand <UTF-16LE base64>` — 기본 셸이 cmd 든 PowerShell 이든 따옴표가 깨지지 않게. PowerShell 하나가 떠 있고 주기마다 WMI 를 세 번(디스크 주기엔 네 번) 묻는다.
+- **채널이 닫히면 PowerShell 이 스스로 끝난다**: 리눅스 sh 는 끊긴 출력에 쓰면 SIGPIPE 로 끝나지만, Windows 의 PowerShell(.NET Framework)은 `[Console]::Out`·FileStream 모두 끊긴 파이프 오류를 조용히 버려 칸을 닫아도 서버에 PowerShell 이 남는다(SSH 연결이 끊길 때까지). 그래서 표준 출력을 파이프 스트림(`AnonymousPipeClientStream`)으로 열어 쓰고, 쓰기 오류가 나면 반복문을 끝낸다. 파이프가 아니면 `[Console]::Out` 으로 쓴다. 확인(2026-12-03, 이 PC — SSH 서버 없이 `cmd /c` 로): 메모리는 같은 때의 사용 가능 메모리 카운터와 ±0.2%, 디스크 C: 의 남은 KB 가 같음, CPU 는 5초 평균이 포맷 카운터와 비슷(순간값이라 표본마다 다름), 출력을 닫으면 곧 끝나 남는 PowerShell 없음 (`wincmd_windows_test.go`).
+- `df` 는 `-k` 를 붙인다 — `-P` 만 쓰면 BSD·macOS 는 512바이트 단위다.
+
+## 3. 상태와 다시 시도
+
+| 상태 | 뜻 | 다음 |
+|---|---|---|
+| `running` | 표본을 받는 중 | — |
+| `waiting` | 세션이 연결돼 있지 않음(끊김·재접속 중) | 2초마다 다시 보고, 연결되면 채널을 다시 연다. 끊긴 동안은 표본이 없다(그래프가 끊긴다) |
+| `refused` | 서버가 채널을 더 열지 못하게 함(`MaxSessions 1` 등) | 10초마다 다시 시도 |
+| `unsupported` | 표본이 왔는데 값이 하나도 없음(읽는 방법이 없는 OS), 또는 연결이 살아 있는데 유닉스용·Windows 용 명령이 모두 표본 없이 끝남 | 멈춘다 |
+
+- 채널이 끝나면(서버 쪽에서 끝남) 2초 뒤 다시 연다.
+- **세션을 닫으면 그 모니터링도 닫힌다**(칸이 빈다). 본창에서 모니터링 중인 세션을 닫을 때는 먼저 묻는다(ui/monitor.md §3).
+
+## 4. 모니터 창과 본창
+
+- 모니터 창은 본창에서 연다(위쪽 아이콘, 창 머리글의 와드 아이콘). 이미 있으면 앞으로 가져온다. 창은 **하나만**.
+- 모니터 창을 닫으면(✕ 또는 본창 위쪽 아이콘) **모든 모니터링을 멈춘다**. 모니터링이 있으면 먼저 묻는다.
+- **본창을 닫으면 앱 전체가 끝나며 모니터 창도 끝난다**(Wails v3 `Quit`). 앱이 죽으면 같은 프로세스라 함께 없어진다.
+- **본창 화면만 죽은 경우**(렌더러가 멈추거나 죽고 앱은 살아 있음): 본창 화면이 2초마다 `app.heartbeat` 를 보낸다. 모니터 창이 떠 있고 본창이 최소화돼 있지 않은데 **30초** 넘게 신호가 없으면 모든 모니터링을 멈추고 모니터 창을 닫는다(최소화된 WebView 는 타이머가 늦어지므로 최소화 중에는 보지 않는다).
+
+## 5. Excel 내보내기
+
+- 칸마다. 그 칸의 보관 중인 표본(최근 1시간)을 `.xlsx` 하나(시트 하나)로 저장한다. 저장 대화상자(제목 "모니터링 내보내기", 기본 폴더 문서, 기본 이름 `<서버 이름>-monitor-<YYYYMMDD-HHMMSS>.xlsx`).
+- 열: **시각**(이 PC 시간대, `yyyy-mm-dd hh:mm:ss` 날짜 서식의 실제 날짜 값) · **CPU (%)** · **메모리 (%)**. 값이 없는 칸은 비운다. 머리글은 화면 언어.
+- **꺾은선 차트**(2026-12-03, D185 — 사용자 "excel 의 데이터를 이용해서 cpu 와 메모리의 꺾은선 그래프를"): 표 오른쪽(E2~S24)에 Excel 차트 하나. 계열 두 개가 시트의 데이터 범위를 가리킨다(CPU = B열 파랑, 메모리 = C열 초록, 가로 = A열 시각) — Excel 에서 값을 고치면 차트도 바뀐다. 제목은 서버 이름, 가로축은 시각 `hh:mm:ss`(초 단위 표본, 점이 많으면 약 10개만 표시), 세로축 0~100% 25% 간격 점선, 범례는 아래, 빈 칸은 선을 끊는다. 가로축은 날짜 축으로 바뀌지 않게 고정한다(날짜 축이면 하루 단위로 묶여 모든 점이 한 자리에 몰린다). 표본이 없으면 차트를 넣지 않는다. 표본 사이가 끊긴 시간(행이 없음)은 가로축에서 건너뛴다.
+- 외부 라이브러리 없이 최소 OOXML(SpreadsheetML + DrawingML 차트)로 쓴다. Excel 16 으로 열어 차트 1개·계열 2개·참조 범위·그림을 확인.
+
+## 6. 한계
+
+- **OS**: Linux·macOS·FreeBSD·Windows 만(§2.1, D187). macOS·FreeBSD 는 가짜 `uname`·`iostat`·`sysctl`·`vm_stat`·`df` 로 sh 갈래를, Windows 는 이 PC 에서 PowerShell 명령을 직접 돌려 시험했다 — 실제 macOS·FreeBSD·Windows SSH 서버에서는 아직 확인하지 않았다. OpenBSD·NetBSD(`kern.cp_time` 모양이 다름)·AIX·Solaris 는 `unsupported`.
+
+- 실제 서버 확인(2026-12-03): Rocky Linux 9(커널 5.14) 시험 서버에서 `go test -tags realserver ./internal/monitor/`(`realserver_test.go`, DT_HOST·DT_USER·DT_KEY) — 유닉스 명령 하나로 `running`(Windows 명령으로 바꾸지 않음), 주기 1초에 평균 간격 1.00초, 메모리 17.0% = `free -k` 17.0%, 디스크 가장 찬 곳 `/var/log 48%` = `df -Pk` 와 같음(10개 마운트), CPU 는 `vmstat` 과 ±15% 안, 멈춘 뒤 서버에 반복문이 남지 않음. macOS·FreeBSD·Windows 실서버는 아직 확인하지 않았다(§2.1).
+- 채널은 서버의 sshd 로그에 exec 로 남는다.
+- 경유 서버(점프 호스트) 뒤의 서버도 같은 연결로 되지만, 채널 수 제한은 대상 서버의 `MaxSessions` 를 따른다.
diff --git a/cli-manager-cr/spec/data/store.md b/cli-manager-cr/spec/data/store.md
index 73eab9adc9aff10b8384686dd6e80cc7f638072e..b8364c20fb138876112a955b31d819d5e3ba08a9 100644
--- a/cli-manager-cr/spec/data/store.md
+++ b/cli-manager-cr/spec/data/store.md
@@ -119,6 +119,7 @@
 | syncRepo | 빈 문자열 | git 동기화 저장소 주소 |
 | syncAuto | true | 자동 동기화 |
 | osc52Copy | true | 원격의 OSC 52 클립보드 쓰기 허용 |
+| monitorIntervalSec | 5 | 서버 모니터링 주기(초, 1~60) ([../behavior/monitor.md](../behavior/monitor.md), 2026-12-03 D183) |
 | sidebarWidth | 260 | px |
 | favoritesCollapsed | false | 사이드바 "즐겨찾기" 구역을 접어 두었는지 ([../ui/sidebar.md](../ui/sidebar.md) §3, D131) |
 | recentCollapsed | false | 사이드바 "최근 사용" 구역을 접어 두었는지 (같은 곳) |
diff --git a/cli-manager-cr/spec/ipc.md b/cli-manager-cr/spec/ipc.md
index ede7f2d14d6cb5d0c95df4ed5ff11794c15f3887..46ad0da62840badae552ef79359d411453d7735e 100644
--- a/cli-manager-cr/spec/ipc.md
+++ b/cli-manager-cr/spec/ipc.md
@@ -13,7 +13,7 @@
 | `TermResize(sessionId, cols, rows)` | | 터미널 크기. 응답 없음 |
 | `Reply(requestId, valueJson)` | | 백엔드가 낸 질문(`ui.request`)에 대한 답. 응답 없음 |
 
-**프런트에서 부르는 방법(Wails v2 규약, 고정)**: 위 4개 메서드는 Go 의 `main` 패키지에 있는 구조체 `App` 에 바인딩하며, 프런트에서는 전역 객체 `window.go.main.App.Invoke(...)`, `.TermInput(...)`, `.TermResize(...)`, `.Reply(...)` 로 부른다. 이벤트 구독은 `window.runtime.EventsOn(이벤트이름, 콜백)` 이고 **구독 해제 함수를 돌려준다**. 백엔드는 이벤트를 `EventsEmit(이름, 인자…)` 로 보내며 **값이 여러 개인 이벤트는 인자를 따로따로 전달**한다(객체 하나로 묶지 않는다): `session.data` 는 콜백이 `(세션 id, 텍스트)` 두 인자, `vault.changed` 는 `(불리언)`, 나머지는 §4 표의 값 하나(객체)를 첫 인자로 받는다. 값이 없는 이벤트(`store.changed`)는 인자 없음.
+**프런트에서 부르는 방법(Wails v3 규약, 2026-12-03 D182 — 처음에는 v2 의 `window.go.main.App`·`window.runtime.EventsOn`)**: 위 4개 메서드는 Go 의 `main` 패키지에 있는 구조체 `App` 을 서비스로 등록하며, 프런트는 `@wailsio/runtime` 의 `Call.ByName("main.App.Invoke", …)`(TermInput·TermResize·Reply 도 같은 이름 규칙)로 부른다. 실제 앱 안인지는 Wails 가 창마다 넣는 전역 `window._wails.invoke` 로 안다(없으면 가짜 백엔드). 이벤트 구독은 `Events.On(이름, 콜백)` 이고 구독 해제 함수를 돌려준다. **백엔드는 이벤트 값들을 언제나 배열 하나로 싣고**(`app.Event.Emit(이름, [값…])`), 프런트 어댑터가 그 배열을 펼쳐 콜백 인자로 준다 — 화면 코드는 값이 여러 개인 이벤트를 인자 따로따로 받는다: `session.data` 는 `(세션 id, 텍스트)`, `vault.changed` 는 `(불리언)`, `monitor.sample` 은 `(세션 id, 표본)`, 나머지는 §4 표의 값 하나(객체)를 첫 인자로 받는다. 값이 없는 이벤트(`store.changed`)는 인자 없음. 창은 본창(`main`)과 모니터 창(`monitor`, 같은 화면 코드를 `?view=monitor` 로 엶) 둘이고 이벤트는 두 창 모두에 간다.
 
 백엔드→프런트는 Wails **이벤트**로 보낸다(§4).
 
@@ -83,6 +83,12 @@
 | `app.openExternal` | URL | 없음. **`http://` 또는 `https://` 로 시작하는 주소만** 기본 브라우저로 연다, 그 외는 무시 |
 | `app.resetWindow` | | 없음 |
 | `app.toggleFullScreen` | | 없음. **창 최대화 ↔ 복원 토글**(진짜 전체 화면 아님) |
+| `monitor.list` | | (2026-12-03, D183) `{interval, dock, slots: [{slot, sessionId, title, target, state, error?, samples: [{t, cpu, mem, disk?}]}]}` — 모니터 창이 열릴 때. 빈 칸은 빠진다. state = running/waiting/refused/unsupported, 값이 없으면 −1 (behavior/monitor.md) |
+| `monitor.add` | 세션 id | (D183) `{slot, already?, full?, title?}` — 빈 첫 칸에 넣고 모니터 창을 띄운다. 그 **서버**를 이미 모니터링 중이면 `{slot, already: true, title}`(새 칸 없음, 창만 앞으로), 6개가 차면 `{slot: -1, full: true}` — 화면이 알림 창을 띄운다. SSH 가 아니면 오류 "SSH 연결만 모니터링할 수 있습니다". 칸 정보에는 `serverKey`(저장된 서버 `host:{id}`, 즉석 접속 `target:{접속 대상 소문자}`)가 실린다 |
+| `monitor.remove` | 세션 id | (D183) 없음. 그 칸을 멈추고 비운다 |
+| `monitor.window` | `"open"` \| `"close"` \| `"status"` | (D183) `{open, count}` — close 는 모든 모니터링을 멈추고 창을 닫는다(묻는 것은 화면이 먼저) |
+| `monitor.export` | 세션 id | (D183) 저장한 경로 또는 null(취소). 그 칸의 표본을 .xlsx 로(behavior/monitor.md §5) |
+| `app.heartbeat` | | (D183) 없음. 본창 화면이 2초마다 보내는 "살아 있음" 신호(behavior/monitor.md §4) |
 | `app.notify` | 제목, 본문 | `boolean` — OS 알림(Windows 알림 센터)을 띄웠으면 true, 띄울 수 없는 환경이면 false, 실패하면 오류. 처음 부를 때 한 번 알림 준비를 한다. 출력 트리거가 앱 창에 포커스가 없을 때 쓴다 (behavior/terminal.md §10, 2026-11-27 D145) |
 
 ### SFTP·붙여넣기
@@ -160,4 +166,8 @@
 | `store.changed` | | 백엔드가 저장 데이터를 바꿨을 때(가져오기·동기화·비밀번호 저장 등) — 프런트가 다시 읽는다 |
 | `toast` | `{kind: ok\|error\|info, text}` | 백엔드가 띄우는 알림 |
 | `sync.status` | 동기화 상태 — **`sync.run` 의 결과와 같은 형태** `{state, message?, lastSync?, changed?}` | 동기화 종료마다 |
+| `monitor.state` | 칸 목록(표본 없이, `monitor.list` 의 slots 모양) (D183) | 칸을 넣고 빼거나 상태가 바뀔 때 |
+| `monitor.sample` | 세션 id, `{t, cpu, mem, disk?}` (D183 · `disk` = `{mounts: [{mount, pct, sizeKb, freeKb}]}` 사용률 높은 순, df 를 읽은 표본(약 1분마다)에만 D186) | 칸마다 표본 하나를 받을 때(주기마다) |
+| `monitor.window` | `{open}` (D183) | 모니터 창이 열리고 닫힐 때(본창 위쪽 아이콘의 켜진 모양) |
+| `monitor.dock` | `{side}` — `left`·`right`·`top`·`bottom`, 떠 있으면 빈 문자열 (D184) | 모니터 창이 본창에 붙거나 떨어질 때(칸 배치, ui/monitor.md §3). `monitor.list` 의 `dock` 도 같은 값 |
 | `update.available` | `{version, url, announce, store?}` | 새 버전 발견(announce 는 처음 발견했거나 수동 확인일 때 true. store 는 Microsoft Store 에서 찾았을 때만 true 로 붙는다) |
diff --git a/cli-manager-cr/spec/ui/help.md b/cli-manager-cr/spec/ui/help.md
index d100f011e8350c5e27ba20491010e5a0ae8e9721..edf0f742223ac4e1f74a32c9067d7531cc6ce488 100644
--- a/cli-manager-cr/spec/ui/help.md
+++ b/cli-manager-cr/spec/ui/help.md
@@ -76,7 +76,7 @@
   - **그림**(D158): 한 줄 전체가 `![설명](파일)` 이면 그림이다. 파일 이름은 영문 소문자·숫자·`-` 와 확장자 `.png`·`.webp`·`.jpg` 만(경로·대문자는 그림이 아니라 글자로 남는다). 설명은 그림 아래 글과 검색에 쓴다.
     - 그림 파일: `locales/help/img/<언어>/<파일>`. 그 언어에 없으면 `en`, 그다음 `ko` 의 같은 이름 파일을 쓴다. 빌드할 때 앱에 함께 묶인다(인터넷 없이 보인다).
     - 그림은 손으로 찍지 않고 **자동 캡처**(`frontend` 에서 `npm run help:capture`, §7)로 만든다.
-- 항목(2026-11-27, 2026-11-28 에 ssh-keys·serial-tools 를 더해 30개): start, screen, servers, connect, auth, vault, terminal, tabs, jump, proxy, forward, agent, ssh-keys, tmux, serial, serial-tools, sftp, zmodem, snippets, macros, login-script, highlight, triggers, log, import, sync, shortcuts, settings, license, faq.
+- 항목(2026-11-27, 2026-11-28 에 ssh-keys·serial-tools, 2026-12-03 에 monitor(D183)를 더해 31개): start, screen, servers, connect, auth, vault, terminal, tabs, jump, proxy, forward, agent, ssh-keys, tmux, serial, serial-tools, sftp, zmodem, snippets, macros, login-script, highlight, triggers, log, monitor, import, sync, shortcuts, settings, license, faq.
 
 ## 6. 수용 기준
 
diff --git a/cli-manager-cr/spec/ui/monitor.md b/cli-manager-cr/spec/ui/monitor.md
new file mode 100644
index 0000000000000000000000000000000000000000..4ff1b619fd5dbcd95f09ad74ac429ed877f3a742
--- /dev/null
+++ b/cli-manager-cr/spec/ui/monitor.md
@@ -0,0 +1,47 @@
+# 서버 모니터링 화면 (본창 아이콘 · 모니터 창)
+
+> 작성: 2026-12-03, 새 설계(D183). 같은 날 그래프 하나·글자색·자석 붙이기로 고침(D184). 동작은 [../behavior/monitor.md](../behavior/monitor.md).
+
+## 1. 본창
+
+- **위쪽 아이콘 줄**(서버 목록·명령 모음·일괄 입력·설정 다음, 도움말 앞): 심전도 모양 아이콘 "서버 모니터링". 툴팁은 창이 없으면 "서버 모니터링 창 열기", 있으면 "서버 모니터링 창 닫기". 모니터 창이 떠 있는 동안 켜진 모양.
+  - 누르면 창이 없으면 띄운다(빈 6칸). 있으면 닫는다 — 모니터링이 있으면 먼저 확인 창(제목 "모니터링 창 닫기", 본문 "모니터링 {n}개를 모두 멈추고 창을 닫을까요?", [멈추고 닫기]).
+- **창 머리글**(SSH 칸만, 서버 OS 알약 바로 오른쪽): 같은 모양의 작은 아이콘(와드).
+  - 툴팁: 연결됨 "이 서버를 모니터링 (CPU·메모리)", 모니터링 중 "모니터링 중 — 누르면 모니터링 창을 앞으로", 연결 안 됨 "연결된 뒤 모니터링할 수 있습니다"(비활성).
+  - 누르면 이 세션을 빈 첫 칸에 넣고 모니터 창을 띄운다(없으면 새로 뜨고 1번 칸). 모니터링 중이면 켜진 모양.
+  - **그 서버를 이미 모니터링 중이면**(같은 서버를 연 다른 창 포함) 알림 창(제목 "모니터링", 본문 "{서버 이름} 서버는 이미 모니터링 중입니다. 서버 하나에 모니터링은 하나만 할 수 있습니다.", 버튼 하나) — 새 칸을 만들지 않고 모니터 창을 앞으로. 같은 서버를 연 다른 창의 아이콘도 켜진 모양.
+  - **6개가 차 있으면** 알림 창(제목 "모니터링", 본문 "모니터링은 최대 6개까지입니다. 모니터링 창에서 다른 서버를 닫고 다시 시도하세요.", 버튼 하나)만 띄우고 넣지 않는다.
+- **모니터링 중인 세션의 칸·탭을 닫을 때** 확인 창(제목 "모니터링 중인 창", 본문 "{이름} 를 모니터링하고 있습니다. 창을 닫으면 모니터링도 멈춥니다. 닫을까요?", 위험색 [닫기]). 닫으면 그 칸도 빈다.
+- 설정 > 연결: 필드 **서버 모니터링 주기 (초)**(숫자 1~60, 비면 5, 도움말 "모니터링 창의 서버마다 이 간격으로 CPU·메모리를 읽습니다 (1~60, 기본 5)") — 값 `monitorIntervalSec`.
+
+## 2. 모니터 창
+
+- 본창과 별개의 창(작업 표시줄에 따로 보일 수 있다). 제목 "DariTerm — 서버 모니터링". 기본 1200×440, 최소 260×160(붙였을 때 한 줄로 세울 수 있게). 마지막 위치·크기와 **붙어 있던 쪽**을 데이터 폴더 `monitor-window.json` 에 기억한다(최소화·최대화 상태로 닫으면 위치는 기억하지 않음). 다시 열 때 붙어 있던 쪽에 붙인다.
+- 본문은 언제나 **6칸 고정**(칸 위치는 칸 번호 그대로, 빈 칸도 자리를 지킨다). 배치만 §3 의 붙은 쪽에 따라: **떠 있으면 3열 × 2행**, **본창 좌우에 붙으면 세로 한 줄(6행)**, **위아래에 붙으면 가로 한 줄(6열)** — 창 높이·폭을 6으로 나눈다(처음 판은 쓰는 칸만 보였다 — 사용자 "위 아래로 붙으면 가로 6개가 보이지 않는다"). 창 크기가 바뀌면(본창을 따라 바뀌어도) 칸 크기가 함께 바뀐다.
+- **빈 칸**: 점선 테두리, 가운데 아이콘과 "비어 있음 — SSH 창 머리글의 모니터 아이콘을 누르세요".
+- **쓰는 칸**:
+  - **테두리 색은 그 서버 세션 창의 테두리와 같다**(2026-12-03 사용자 요청): 환경이 운영(prod)이면 빨강, 아니면 세션 색(서버 색, 없으면 폴더 색), 둘 다 없으면 기본 테두리. 세션 창처럼 1px 테두리 + 안쪽 1px 로 또렷하게. 칸을 넣을 때의 색이다(칸 정보 `color`·`env`).
+  - 머리: 서버 이름(굵게) + 접속 대상(흐리게, 넘치면 말줄임) · 지금 값 **`CPU 37%`(파랑) `메모리 62%`(초록)** — 글자색이 그래프 선 색과 같다 · **디스크 `/var 93%`**(2026-12-03, D186 — 사용자 "용량은 막대 대신 '가장 찬 곳 하나'만 머리에 짧게", "위험도는 색으로"): 가장 최근에 읽은 df 에서 **가장 많이 찬 마운트 하나**의 이름과 %(반올림). 글자색은 보통 흐린 글자색, **80% 이상 주황**(`--warn`), **90% 이상 빨강**(`--danger`). 마우스를 올리면 툴팁에 모든 마운트(사용률 높은 순) — 첫 줄 "디스크 사용률 (1분마다 읽음)", 다음 줄마다 `/var  93% · 남은 3.5 GB / 50.0 GB`(1 GB 이상은 GB 소수 한 자리, 아래는 MB). 아직 df 를 못 읽었거나 실제 디스크가 없으면 안 보인다. 그래프는 그리지 않는다(디스크가 여러 개라 선으로는 의미가 없다) · [Excel 로 내보내기 (최근 1시간)] 아이콘(표본이 없으면 비활성) · [모니터링 멈춤] ✕.
+  - 상태가 `running` 이 아니면 머리 아래 작은 글: "연결을 기다리는 중…" / "서버가 채널을 더 열지 못하게 합니다 (MaxSessions) — 다시 시도하는 중" / "이 서버의 OS 는 모니터링할 수 없습니다 (Linux·macOS·FreeBSD·Windows 만)"(D187). 내보내기 실패는 빨간 작은 글.
+  - **그래프 하나에 두 선**(CPU 파랑 `#4f8cff`, 메모리 초록 `#22c55e`, 처음 판은 그래프 두 개 — D184 에서 하나로): 세로 0~100%. 그래프에 **외곽선**(흐린 글자색 1px)을 긋고, 세로를 **25% 씩 4칸**으로 나누는 점선(25·50·75%)과 그 줄 위 왼쪽 끝에 작은 눈금 글자 `75%`·`50%`·`25%`(최신 값이 그려지는 오른쪽과 겹치지 않게) — 사용자 "외곽선을 그려주고, 상하를 4개로 나누어서(25%씩) 줄을 그어줘. 눈으로 봐도 대충 알 수 있도록", 가로는 처음 표본부터 지금까지(최소 5분, 최대 1시간 — 1초마다 오른쪽으로 흐른다). 값이 없거나 표본 사이가 주기의 2.5배보다 길면(끊김) 선을 끊는다.
+  - 그래프에 마우스를 올리면 가장 가까운 표본에 세로 점선과 두 점, 툴팁 `14:03:25 · CPU 37% · 메모리 62%`(24시간제, 값은 선 색). 마우스가 오른쪽 절반이면 툴팁을 왼쪽으로 펼친다(좁은 칸에서 잘리지 않게).
+- ✕(창 닫기)는 §1 의 닫기와 같다(모니터링이 있으면 묻는다).
+- 테마·언어는 본창 설정을 따른다(창을 열 때 읽음).
+
+## 3. 자석 붙이기 (2026-12-03, D184)
+
+- **끄는 도중(일반 자석 창, Windows)**: 모니터 창의 가장자리가 본창의 바깥 가장자리에 24px 안으로 다가가면, 크기는 그대로 둔 채 그 가장자리에 **딱 붙는다**(가로·세로 따로, 모서리면 둘 다). 붙은 변을 따라 끝도 맞춘다(좌우로 붙었으면 위끝 또는 아래끝, 상하로 붙었으면 왼끝 또는 오른끝이 24px 안이면). 더 끌어 멀어지면 떨어진다. 창 메시지 WM_MOVING 에서 옮겨질 자리를 고친다(2026-12-03 사용자 "끌어도 자동으로 붙지 않는다", "일반적인 자석 창처럼 만들어줘").
+- **놓았을 때**: 끄는 도중 붙어 있던 쪽이 있으면 아래처럼 그쪽에 맞춘다(크기·배치). 끄는 도중 붙지 않았으면 떨어진다. (Windows 밖이나 크기만 바꾼 경우는 아래 거리 규칙으로 정한다.)
+- 모니터 창을 끌거나 크기를 바꾼 뒤 **놓았을 때**, 보이는 테두리끼리의 거리가 **24px 안**이고 그 가장자리를 따라 조금이라도 겹치면 본창의 그쪽(왼쪽·오른쪽·위·아래)에 붙는다. 여러 쪽이 가까우면 가장 가까운 쪽. 두 경우를 본다:
+  - **바깥**: 모니터 창을 본창 가장자리 바깥 옆에 놓음(모니터 오른쪽 끝 ≈ 본창 왼쪽 끝 → 왼쪽).
+  - **안쪽**: 모니터 창을 본창 위에 겹쳐 그 가장자리에 맞춰 놓음(모니터 오른쪽 끝 ≈ 본창 오른쪽 끝 → 오른쪽). 화면에 본창 바깥 자리가 모자라면 이렇게 놓게 된다(2026-12-03 사용자 보고 "마그네틱 기능이 안되는데?" — 처음 판은 바깥만 봤다).
+  - **좌우**: 모니터 창이 본창 옆에 틈 없이 붙고, 위·높이를 본창과 같게 하고, **폭을 칸 하나 폭으로 줄인다**(떠 있던 3×2 배치에서 왔으면 폭 ÷ 3, 위아래 가로 6칸에서 왔으면 ÷ 6. 이미 좌우에 붙어 있던 창을 반대쪽으로 옮기면 폭 그대로) — 사용자 "좌우로 붙을 때 모니터링 창의 폭이 하나의 cpu & mem 모니터링 크기로 줄어들어야 한다".
+  - 같은 방식으로 **상하**에 붙을 때는 높이를 칸 하나 높이로 줄인다(3×2 에서 ÷ 2, 세로 6칸에서 ÷ 6).
+  - 붙어 있다가 끌어서 **떼면 붙기 전(떠 있을 때) 크기로 되돌린다**(왼쪽 위 자리는 놓은 곳).
+  - **상하**: 본창 위·아래에 붙고, 왼쪽·폭을 본창과 같게 한다(높이는 위 규칙대로 칸 하나 높이).
+  - Windows 창의 보이지 않는 크기 조절 테두리 때문에 틈이 생기지 않게, 보이는 테두리(DWM 확장 프레임) 기준으로 맞춘다.
+- **화면(작업 표시줄을 뺀 작업 영역)에 자리가 모자라면**: ① 모니터 창을 남은 폭(상하는 높이)으로 줄인다(최소 260×160 까지). ② 그래도 모자라면 **본창을 줄여 자리를 만든다** — 이때 모니터 창은 좌우면 본창 폭의 1/4, 상하면 본창 높이의 1/3 까지로 하고, 본창은 최소 크기(900×560)보다 작게 하지 않는다. 그래도 안 되면 붙지 않는다. 본창을 따라갈 때는 본창 크기를 바꾸지 않는다(모니터 창만 맞추고, 모자라면 최소 크기로 화면 밖에 조금 나갈 수 있다).
+- 붙은 동안 **본창을 옮기거나 크기를 바꾸면 따라간다**(높이·폭도). 본창이 최대화·최소화된 동안은 두고, 되돌리면 다시 맞춘다.
+- 붙은 채로 모니터 창의 크기만 바꾸면(좌우면 폭, 상하면 높이) 그 크기로 다시 붙는다.
+- **멀리 끌어 놓으면 떨어진다**(떠 있는 6칸 배치로 돌아감). 붙을지는 놓을 때만 정한다(끄는 동안 당기지 않는다).
+- 붙은 쪽이 바뀌면 이벤트 `monitor.dock` 으로 화면에 알려 칸 배치를 바꾼다(§2).
diff --git a/cli-manager-cr/spec/ui/panes.md b/cli-manager-cr/spec/ui/panes.md
index b4dd792d2bebb5f8fa8c9b889c60d75bf991a185..f735b92ed752329244bf81bfe79095e249d28449 100644
--- a/cli-manager-cr/spec/ui/panes.md
+++ b/cli-manager-cr/spec/ui/panes.md
@@ -17,6 +17,7 @@
 - 세션에 색이 있으면 머리글 배경을 그 색으로 옅게 칠하고(포커스된 칸 22%, 아닌 칸 12% 혼합) 아래 경계선을 그 색으로 한다.
 - 오른쪽 버튼들(해당할 때만, 왼쪽→오른쪽): 
   1. **다시 접속** — 세션 상태가 연결됨이 아닐 때
+  - (2026-12-03, D183) 이 버튼들과 별개로 **서버 OS 알약 바로 오른쪽**에 SSH 칸만 모니터(와드) 아이콘 — ui/monitor.md §1
   2. **이미지 붙여넣기** — SFTP 가능하거나 로컬 세션일 때. 툴팁: 로컬 "클립보드 이미지를 저장하고 경로 입력 (Ctrl+Alt+V)", 원격 "클립보드 이미지 → 서버 업로드 후 경로 입력 (Ctrl+Alt+V)"
   3. **찾기** — 툴팁 "찾기 (Ctrl+Shift+F)"
   4. (SFTP 버튼 없음 — 탭 막대 맨 오른쪽으로 옮김, ui/sftp-snippets.md §1)
diff --git a/cli-manager-cr/spec/ui/settings.md b/cli-manager-cr/spec/ui/settings.md
index 9a95fbcac8592ab9b8e688f0b4fda4699b8c3248..a71dc2f711833a2a1fbd0f46a467e8840d01af6e 100644
--- a/cli-manager-cr/spec/ui/settings.md
+++ b/cli-manager-cr/spec/ui/settings.md
@@ -91,6 +91,7 @@
 - 카드 토글:
   1. **끊기면 자동 재접속** — "연결이 끊기면 2·4·8·16·30초로 간격을 늘리며 최대 5번 재연결합니다"
   2. **탭·분할 레이아웃 복원** — "종료할 때 열린 탭과 창 배치를 저장하고, 다음 실행 때 같은 서버로 다시 연결합니다. 비밀번호·화면 내용은 저장하지 않으며, 목록에 없는 일회성 SSH 연결은 복원하지 않습니다"
+- 같은 카드 아래 필드 **서버 모니터링 주기 (초)**(2026-12-03, D183, ui/monitor.md §1) — 숫자 1~60, 비면 5, 도움말 "모니터링 창의 서버마다 이 간격으로 CPU·메모리를 읽습니다 (1~60, 기본 5)". 값 `monitorIntervalSec`.
 
 ## 4a. 로그
 (2026-11-23, D120. 항목의 동작은 behavior/session.md §6.)
diff --git a/cli-manager-cr/tools/build.ps1 b/cli-manager-cr/tools/build.ps1
new file mode 100644
index 0000000000000000000000000000000000000000..155f9cea059b156e7ac8c6edfb90bc18fd945607
--- /dev/null
+++ b/cli-manager-cr/tools/build.ps1
@@ -0,0 +1,70 @@
+# DariTerm 빌드 (Wails v3, D182): 화면 빌드 → exe 리소스(아이콘·버전 정보·매니페스트) → go build → build\bin\dariterm.exe
+# v2 의 `wails build` 를 대신한다. 플래그는 Wails v3 의 Windows Taskfile(운영 빌드)과 같다.
+#   powershell -NoProfile -ExecutionPolicy Bypass -File tools/build.ps1 [-Ldflags "<더할 -X 값>"] [-SkipFrontend] [-Dev]
+# -Dev: 개발 빌드 build\bin\dariterm-dev.exe (production 태그 없음 — 환경 변수 DARITERM_DEVTOOLS_PORT 로 WebView2 디버그 포트를
+#       열 수 있다, devtools_debug.go). 리소스(매니페스트)는 같아서 대화상자 모양 등이 운영 빌드와 같다. 배포하지 않는다.
+# 버전·회사·저작권은 wails.json 의 info 한 곳(D82)에서 읽어 build\windows\info.json·wails.exe.manifest 의 자리표시를 채운다.
+param(
+  [string]$Ldflags = '',
+  [switch]$SkipFrontend,
+  [switch]$Dev
+)
+$ErrorActionPreference = 'Stop'
+$root = Split-Path $PSScriptRoot -Parent
+$g_szWails3 = 'github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0'
+
+Push-Location $root
+try {
+  if (-not $SkipFrontend) {
+    Push-Location frontend
+    try {
+      npm run build
+      if ($LASTEXITCODE -ne 0) { throw "frontend build 실패 ($LASTEXITCODE)" }
+    } finally { Pop-Location }
+  }
+
+  # 자리표시 채우기 ({{.Info.ProductVersion}} 등 — v2 형식 그대로 둔 파일)
+  $cfg = [IO.File]::ReadAllText((Join-Path $root 'wails.json'), [Text.Encoding]::UTF8) | ConvertFrom-Json
+  $map = @{
+    '{{.Name}}'                = $cfg.name
+    '{{.Info.ProductVersion}}' = $cfg.info.productVersion
+    '{{.Info.CompanyName}}'    = $cfg.info.companyName
+    '{{.Info.ProductName}}'    = $cfg.info.productName
+    '{{.Info.Copyright}}'      = $cfg.info.copyright
+    '{{.Info.Comments}}'       = $cfg.info.comments
+  }
+  $tmp = Join-Path $root 'build\windows\tmp-res'
+  New-Item -ItemType Directory -Force $tmp | Out-Null
+  $utf8 = New-Object Text.UTF8Encoding($false)
+  foreach ($name in 'info.json', 'wails.exe.manifest') {
+    $text = [IO.File]::ReadAllText((Join-Path $root "build\windows\$name"), [Text.Encoding]::UTF8)
+    foreach ($k in $map.Keys) { $text = $text.Replace($k, [string]$map[$k]) }
+    if ($text -match '\{\{') { throw "$name 에 채우지 못한 자리표시가 있습니다" }
+    [IO.File]::WriteAllText((Join-Path $tmp $name), $text, $utf8)
+  }
+
+  # exe 리소스: 루트 패키지 폴더의 .syso 를 go build 가 함께 링크한다. 빌드 뒤 지운다(git 에 넣지 않음).
+  $syso = Join-Path $root 'rsrc_windows_amd64.syso'
+  go run $g_szWails3 generate syso -arch amd64 -icon build/windows/icon.ico `
+    -manifest (Join-Path $tmp 'wails.exe.manifest') -info (Join-Path $tmp 'info.json') -out $syso
+  if ($LASTEXITCODE -ne 0) { throw "syso 생성 실패 ($LASTEXITCODE)" }
+
+  try {
+    New-Item -ItemType Directory -Force (Join-Path $root 'build\bin') | Out-Null
+    $env:CGO_ENABLED = '0'
+    $out = 'build/bin/dariterm.exe'
+    if ($Dev) {
+      $out = 'build/bin/dariterm-dev.exe'
+      go build -buildvcs=false -ldflags "-H windowsgui $Ldflags" -o $out .
+    } else {
+      go build -tags production -trimpath -buildvcs=false -ldflags "-w -s -H windowsgui $Ldflags" -o $out .
+    }
+    if ($LASTEXITCODE -ne 0) { throw "go build 실패 ($LASTEXITCODE)" }
+  } finally {
+    Remove-Item $syso -ErrorAction SilentlyContinue
+    Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue
+  }
+  Get-Item $out | Select-Object FullName, Length, LastWriteTime | Format-List
+} finally {
+  Pop-Location
+}
diff --git a/cli-manager-cr/tools/installer.ps1 b/cli-manager-cr/tools/installer.ps1
index 75ab113687b0754a6bc5d5361dc72376e3e5e971..6ff057f06c6c33812f1b81443147d972d98c8e0e 100644
--- a/cli-manager-cr/tools/installer.ps1
+++ b/cli-manager-cr/tools/installer.ps1
@@ -1,8 +1,10 @@
 ﻿# DariTerm Windows 설치 파일 만들기 (결정 D76).
 # 결과: build\dist\DariTerm-<버전>-amd64-installer.exe
-#       (wails 가 만든 build\bin\DariTerm-amd64-installer.exe 를 버전 이름으로 복사한다. build\bin 은 다음 빌드 때 비워지지만
-#        build\dist 는 그대로라 MSIX(tools\msix.ps1)와 이전 버전 결과물이 함께 남는다)
-# 필요: Wails CLI, NSIS 3 (makensis). 설치 방법은 docs/host-settings/01_installer-build.md.
+#       (makensis 가 만든 build\bin\DariTerm-amd64-installer.exe 를 버전 이름으로 복사한다. build\dist 에는 MSIX(tools\msix.ps1)와
+#        이전 버전 결과물이 함께 남는다)
+# 필요: Go·Node(tools\build.ps1), NSIS 3 (makensis). 설치 방법은 docs/host-settings/01_installer-build.md.
+# Wails v3 로 옮긴 뒤(D182)에는 `wails build -nsis` 가 없어 직접 한다: 앱 빌드(tools\build.ps1) → wails_tools.nsh 의 제품 정보를
+# wails.json 값으로 맞춤 → WebView2 설치 도우미 준비 → makensis.
 # 사용: 저장소 루트에서  powershell -ExecutionPolicy Bypass -File tools\installer.ps1 [-Version x.y.z]
 #       (또는 make installer / make installer VERSION=0.1.1 — 이 PC 의 make 는 mingw32-make)
 # -Version: 버전을 올린 뒤 만든다(wails.json 한 곳, D82, 지금보다 커야 함).
@@ -31,10 +33,32 @@ $text = [System.IO.File]::ReadAllText((Join-Path $root 'LICENSE'), [System.Text.
 [System.IO.File]::WriteAllText((Join-Path $res 'license.txt'), $text, (New-Object System.Text.UTF8Encoding($true)))
 
 . (Join-Path $PSScriptRoot 'build-config.ps1')   # $DariTermLdflags: 업데이트를 묻는 릴리스 저장소 (D135)
-wails build -clean -nsis -ldflags $DariTermLdflags
-if ($LASTEXITCODE -ne 0) { throw "wails build 실패 ($LASTEXITCODE)" }
+& (Join-Path $PSScriptRoot 'build.ps1') -Ldflags $DariTermLdflags
 
-$ver = ([IO.File]::ReadAllText((Join-Path $root 'wails.json'), [Text.Encoding]::UTF8) | ConvertFrom-Json).info.productVersion
+$cfg = [IO.File]::ReadAllText((Join-Path $root 'wails.json'), [Text.Encoding]::UTF8) | ConvertFrom-Json
+$ver = $cfg.info.productVersion
+
+# wails_tools.nsh 의 제품 정보(v2 는 빌드마다 다시 만들었다)를 wails.json 값으로 맞춘다.
+$nsh = Join-Path $root 'build\windows\installer\wails_tools.nsh'
+$nshText = [IO.File]::ReadAllText($nsh, [Text.Encoding]::UTF8)
+$defs = @{ 'INFO_PROJECTNAME' = $cfg.name; 'INFO_COMPANYNAME' = $cfg.info.companyName; 'INFO_PRODUCTNAME' = $cfg.info.productName;
+           'INFO_PRODUCTVERSION' = $ver; 'INFO_COPYRIGHT' = $cfg.info.copyright }
+foreach ($k in $defs.Keys) {
+    $v = [string]$defs[$k]
+    $nshText = [regex]::Replace($nshText, "(!define $k "")[^""]*("")", { param($m) $m.Groups[1].Value + $v + $m.Groups[2].Value })
+}
+[IO.File]::WriteAllText($nsh, $nshText, (New-Object Text.UTF8Encoding($false)))
+
+# WebView2 설치 도우미(PC 에 WebView2 가 없으면 설치 파일이 깐다) — 없을 때만 Wails v3 CLI 에 든 것을 꺼낸다.
+$wvDir = Join-Path $root 'build\windows\installer\tmp'
+if (-not (Test-Path (Join-Path $wvDir 'MicrosoftEdgeWebview2Setup.exe'))) {
+    go run github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0 generate webview2bootstrapper -dir $wvDir
+    if ($LASTEXITCODE -ne 0) { throw "webview2 bootstrapper 실패 ($LASTEXITCODE)" }
+}
+
+$exe = Join-Path $root 'build\bin\dariterm.exe'
+makensis "-DARG_WAILS_AMD64_BINARY=$exe" (Join-Path $root 'build\windows\installer\project.nsi')
+if ($LASTEXITCODE -ne 0) { throw "makensis 실패 ($LASTEXITCODE)" }
 $dist = Join-Path $root 'build\dist'
 New-Item -ItemType Directory -Force $dist | Out-Null
 $out = Join-Path $dist "DariTerm-$ver-amd64-installer.exe"
diff --git a/cli-manager-cr/tools/msix.ps1 b/cli-manager-cr/tools/msix.ps1
index 8b45fd01e2d50f68f63637f923ad4022de2b0d9d..68701034a47da42ab9923ca7a2d44447b939f621 100644
--- a/cli-manager-cr/tools/msix.ps1
+++ b/cli-manager-cr/tools/msix.ps1
@@ -14,7 +14,7 @@ Set-Location $root
 if ($Version) {
   & (Join-Path $PSScriptRoot 'set-version.ps1') -Version $Version
 }
-# 결과물은 build\dist\ 에 둔다. wails build -clean 은 build\bin 을 비우므로 거기 두면 다음 빌드(설치 파일 등)에 지워진다.
+# 결과물은 build\dist\ 에 둔다(build\bin 은 빌드 산출물 자리).
 $dist = Join-Path $root 'build\dist'
 New-Item -ItemType Directory -Force $dist | Out-Null
 
@@ -27,9 +27,8 @@ $signtool = Join-Path $sdk.FullName 'x64\signtool.exe'
 $wails = Get-Content (Join-Path $root 'wails.json') -Raw -Encoding UTF8 | ConvertFrom-Json
 $ver = "$($wails.info.productVersion).0"
 
-# 1) 앱 빌드 (스토어판도 같은 실행 파일. 업데이트 확인은 배포 저장소가 없어 꺼져 있다 — D80)
-wails build -clean
-if ($LASTEXITCODE -ne 0) { throw "wails build 실패 ($LASTEXITCODE)" }
+# 1) 앱 빌드 (스토어판도 같은 실행 파일. 업데이트 확인은 배포 저장소가 없어 꺼져 있다 — D80). Wails v3 는 tools\build.ps1 (D182)
+& (Join-Path $PSScriptRoot 'build.ps1')
 
 # 2) 패키지 폴더 구성
 $layout = Join-Path $root 'build\msix-layout'
diff --git a/cli-manager-cr/tools/notices/main.go b/cli-manager-cr/tools/notices/main.go
index 618b76c1663690dc364a92db56124cf35830fc44..48ed4ecd5b9e0a4e3c730ca26e30a4430f875474 100644
--- a/cli-manager-cr/tools/notices/main.go
+++ b/cli-manager-cr/tools/notices/main.go
@@ -164,7 +164,11 @@ func npmPackages(szFrontendDir string) ([]component, error) {
 		}
 		slTexts, err := licenseTexts(szDir)
 		if err != nil {
-			return nil, fmt.Errorf("npm %s: %w", szName, err)
+			// npm 패키지에 라이선스 파일이 없지만 같은 저장소의 Go 모듈에 있는 경우(같은 라이선스).
+			slTexts, err = licenseFromGoModule(szName, err)
+			if err != nil {
+				return nil, fmt.Errorf("npm %s: %w", szName, err)
+			}
 		}
 		slOut = append(slOut, component{
 			szKind: "npm", szName: szName, szVersion: pPkg.M_szVersion,
@@ -196,6 +200,26 @@ func readPackageJson(szPath string) (*packageJson, error) {
 	return &pPkg, nil
 }
 
+// g_mapNpmLicenseFromGo 는 라이선스 파일 없이 배포되는 npm 패키지 → 같은 저장소의 Go 모듈이다.
+// @wailsio/runtime 은 wailsapp/wails 저장소의 화면 런타임으로 package.json 의 license 가 MIT 이고,
+// 저장소의 LICENSE 원문은 Go 모듈 github.com/wailsapp/wails/v3 에 들어 있다 (D182).
+var g_mapNpmLicenseFromGo = map[string]string{
+	"@wailsio/runtime": "github.com/wailsapp/wails/v3",
+}
+
+// licenseFromGoModule 은 g_mapNpmLicenseFromGo 에 있는 npm 패키지의 라이선스 원문을 그 Go 모듈 폴더에서 읽는다. 없으면 errOrig.
+func licenseFromGoModule(szNpm string, errOrig error) ([]string, error) {
+	szModule, bOk := g_mapNpmLicenseFromGo[szNpm]
+	if !bOk {
+		return nil, errOrig
+	}
+	arrDir, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", szModule).Output()
+	if err != nil {
+		return nil, fmt.Errorf("go list -m %s: %w", szModule, err)
+	}
+	return licenseTexts(strings.TrimSpace(string(arrDir)))
+}
+
 // licenseTexts 는 폴더 바로 아래의 LICENSE·LICENCE·COPYING·NOTICE 파일 원문을 이름순으로 읽는다.
 func licenseTexts(szDir string) ([]string, error) {
 	slEntries, err := os.ReadDir(szDir)
~~~~~~~~

# 서버 모니터링 (CPU·메모리·디스크)

> 작성: 2026-12-03, 이 저장소에서 새로 설계한 기능(기존 앱에 없음, D183). 작성 방식: 새 설계.
> 화면은 [../ui/monitor.md](../ui/monitor.md). 모니터 창은 본창과 별개의 창이라 Wails v3 가 필요하다(D182).

## 1. 대상

- **SSH 세션만**. 텔넷·시리얼·로컬 터미널은 안 된다(채널 `monitor.add` 오류 "SSH 연결만 모니터링할 수 있습니다").
- 동시에 **최대 6개**. 칸은 0~5 번, 넣을 때 **비어 있는 첫 칸**.
- **서버 하나에 모니터링은 하나**(2026-12-03 사용자 "서버 1개에 모니터링은 1개만 허용"): 같은 서버 = 저장된 서버면 서버 항목 id 가 같음, 저장하지 않은 즉석 접속이면 접속 대상(`user@host:port`, 대소문자 무시)이 같음. 그 서버를 이미 모니터링 중이면(같은 창을 다시 누르든, 같은 서버를 연 다른 창이든) 새 칸을 만들지 않고 모니터 창을 앞으로 가져오며 화면은 "이미 모니터링 중" 알림 창을 띄운다. 이 판정은 6칸이 찼는지보다 먼저 한다.
- 서버 OS: **Linux·macOS·FreeBSD·Windows**(2026-12-03, D187 — 사용자 "os 를 보고 각 os 에 맞는 명령어를 사용하도록", 처음엔 리눅스만). 그 밖(AIX·Solaris·OpenBSD·장비 셸 등)은 칸 상태 `unsupported` 로 멈춘다. OS 별 방법은 §2.1.

## 2. 읽는 방법

- 세션의 SSH 연결에서 **터미널과 별개의 exec 채널을 하나 열어 둔다**(칸마다 하나). 메인 창·화면·세션 로그에는 아무것도 들어가지 않는다.
- 서버에서 도는 명령(로그인 셸이 csh·fish 여도 되게 `sh -c '…'`). 아래는 리눅스 갈래만 보인 것이고, 실제로는 `uname -s` 로 macOS·FreeBSD 갈래를 고르며 df 는 `df -Pk` 다(§2.1, D187):
  `i=0; while :; do read -r l < /proc/stat && echo "C $l"; while read -r k v u; do case $k in MemTotal:|MemAvailable:|MemFree:|Buffers:|Cached:) echo "M $k $v";; esac; done < /proc/meminfo; if [ $((i % K)) -eq 0 ]; then df -P 2>/dev/null | while read -r d; do echo "D $d"; done; fi; i=$((i+1)); echo E; sleep N; done`
  — 셸 내장 `read` 로만 읽어 주기마다 새로 뜨는 프로세스는 `sleep` 하나. 표본 하나에 약 150바이트.
  - **디스크 용량**(2026-12-03, D186): K = ⌈60 / N⌉ 번째 표본마다(약 1분에 한 번, **첫 표본에는 바로**) `df -P` 를 함께 읽는다. 용량은 천천히 변하므로 CPU·메모리처럼 자주 읽지 않는다.
- 주기 N 은 설정 `monitorIntervalSec`(1~60초, 기본 5). 바꾸면 읽는 중인 칸을 새 주기로 다시 시작한다(그때까지의 표본은 그대로).
- 값:
  - **CPU %** = 두 표본 사이에서 (전체 − 쉼) / 전체 × 100. 전체 = `/proc/stat` 첫 줄(모든 코어 합) user+nice+system+idle+iowait+irq+softirq+steal, 쉼 = idle+iowait. 코어 수와 상관없이 0~100. **첫 표본에는 없다**(차이가 필요).
  - **메모리 %** = (MemTotal − MemAvailable) / MemTotal × 100. MemAvailable 이 없는 옛 커널(3.14 전)은 MemFree+Buffers+Cached 를 쓸 수 있는 양으로 본다. 캐시는 사용으로 치지 않는다(`free` 의 available 기준).
  - 소수 첫째 자리. 없는 값은 −1.
  - **디스크 %** = 마운트 지점마다 `df -P` 의 Capacity(Use%). 실제 디스크만 남긴다: 파일시스템이 tmpfs·devtmpfs·udev·overlay·shm·none·rootfs·efivarfs·squashfs·devfs·map 이거나 `/dev/loop*` 이면 빼고, 마운트가 `/proc`·`/sys`·`/run`·`/dev`·`/snap` 아래이거나 크기 0 이면 뺀다. 같은 장치를 여러 곳에 마운트했으면(bind mount) 가장 짧은 마운트 하나만. 사용률 높은 순으로 정렬해 그 표본에 싣는다(크기·남은 양 KB 와 함께). df 를 못 읽으면(없거나 실패) 디스크만 없고 CPU·메모리는 그대로.
- 표본은 받은 시각(이 PC)과 함께 **1시간** 보관한다(1시간보다 오래된 것은 버림). 앱을 끄거나 칸을 닫으면 사라진다.

### 2.1 OS 별 읽는 방법 (2026-12-03, D187)

명령은 두 가지다. 먼저 **유닉스용 sh 반복문**을 연다(위 §2 의 명령에 갈래를 더한 것). 반복문은 처음에 `uname -s` 로 OS 를 보고 갈래를 고른다. 이 채널이 **표본 없이 바로 끝나면**(sh 가 없는 Windows 서버 — cmd 가 "sh 를 찾을 수 없음") **Windows 용 PowerShell 명령**으로 다시 연다. 한쪽이 표본을 보내면 그 뒤로는(끊겨 다시 열어도) 그 명령만 쓴다. 연결이 살아 있는데 두 명령 모두 표본 없이 끝나면 `unsupported`. 서버 항목에 저장된 OS(D178)는 보지 않는다 — 모르거나(`unknown`) 바뀌었을 수 있어서.

| OS (`uname -s`) | CPU % | 메모리 % (캐시는 쓸 수 있는 양으로) | 디스크 |
|---|---|---|---|
| Linux(그 밖 — WSL·Cygwin·Git Bash 처럼 `/proc` 가 있는 것 포함) | `/proc/stat` 첫 줄, 두 표본의 차이(§2) | `/proc/meminfo` (§2) | `df -Pk` |
| Darwin (macOS) | 표본마다 `iostat -n 0 -c 2 -w 1` 의 마지막 줄 `us sy id …` 에서 100 − id (1초 동안 잰 값, **첫 표본부터 있다**). 그 1초만큼 `sleep` 을 줄인다(주기 1초면 0) | 전체 = `sysctl hw.memsize`(바이트), 쓸 수 있는 양 = `vm_stat` 의 (Pages free + Pages inactive + Pages speculative) × 페이지 크기(`vm_stat` 머리줄 "page size of N bytes", 없으면 4096) | `df -Pk`, `/System/Volumes/` 아래는 `Data` 말고 뺀다(Preboot·VM·Update 등 시스템 볼륨) |
| FreeBSD | `sysctl kern.cp_time`(누적 틱 user nice sys intr idle), 두 표본의 차이, 쉼 = idle | 전체 = `hw.physmem`, 쓸 수 있는 양 = (`vm.stats.vm.v_free_count` + `v_inactive_count`) × `hw.pagesize` | `df -Pk` |
| Windows (OpenSSH 서버, 기본 셸 cmd 든 PowerShell 이든) | WMI `Win32_PerfRawData_PerfOS_Processor`(`_Total`)의 쉼 시간 원시값과 시각(100ns)으로 두 표본의 차이. 성능 카운터 이름(`Get-Counter`)은 Windows 언어마다 달라 쓰지 않는다 | `Win32_OperatingSystem` 의 TotalVisibleMemorySize · FreePhysicalMemory(KB, 작업 관리자의 "사용 가능") | `Win32_LogicalDisk` 중 로컬 디스크(DriveType 3), 이름은 `C:` 처럼 |

- 모든 갈래가 같은 줄 모양으로 내보내 같은 해석을 탄다(리눅스 모양 CPU·메모리 줄, sysctl `이름: 값` 줄, `vm_stat` 줄, iostat 줄, df 줄, 표본 끝).
- Windows 명령은 `powershell -NoProfile -NonInteractive -EncodedCommand <UTF-16LE base64>` — 기본 셸이 cmd 든 PowerShell 이든 따옴표가 깨지지 않게. PowerShell 하나가 떠 있고 주기마다 WMI 를 세 번(디스크 주기엔 네 번) 묻는다.
- **채널이 닫히면 PowerShell 이 스스로 끝난다**: 리눅스 sh 는 끊긴 출력에 쓰면 SIGPIPE 로 끝나지만, Windows 의 PowerShell(.NET Framework)은 `[Console]::Out`·FileStream 모두 끊긴 파이프 오류를 조용히 버려 칸을 닫아도 서버에 PowerShell 이 남는다(SSH 연결이 끊길 때까지). 그래서 표준 출력을 파이프 스트림(`AnonymousPipeClientStream`)으로 열어 쓰고, 쓰기 오류가 나면 반복문을 끝낸다. 파이프가 아니면 `[Console]::Out` 으로 쓴다. 확인(2026-12-03, 이 PC — SSH 서버 없이 `cmd /c` 로): 메모리는 같은 때의 사용 가능 메모리 카운터와 ±0.2%, 디스크 C: 의 남은 KB 가 같음, CPU 는 5초 평균이 포맷 카운터와 비슷(순간값이라 표본마다 다름), 출력을 닫으면 곧 끝나 남는 PowerShell 없음 (`wincmd_windows_test.go`).
- `df` 는 `-k` 를 붙인다 — `-P` 만 쓰면 BSD·macOS 는 512바이트 단위다.

## 3. 상태와 다시 시도

| 상태 | 뜻 | 다음 |
|---|---|---|
| `running` | 표본을 받는 중 | — |
| `waiting` | 세션이 연결돼 있지 않음(끊김·재접속 중) | 2초마다 다시 보고, 연결되면 채널을 다시 연다. 끊긴 동안은 표본이 없다(그래프가 끊긴다) |
| `refused` | 서버가 채널을 더 열지 못하게 함(`MaxSessions 1` 등) | 10초마다 다시 시도 |
| `unsupported` | 표본이 왔는데 값이 하나도 없음(읽는 방법이 없는 OS), 또는 연결이 살아 있는데 유닉스용·Windows 용 명령이 모두 표본 없이 끝남 | 멈춘다 |

- 채널이 끝나면(서버 쪽에서 끝남) 2초 뒤 다시 연다.
- **세션을 닫으면 그 모니터링도 닫힌다**(칸이 빈다). 본창에서 모니터링 중인 세션을 닫을 때는 먼저 묻는다(ui/monitor.md §3).

## 4. 모니터 창과 본창

- 모니터 창은 본창에서 연다(위쪽 아이콘, 창 머리글의 와드 아이콘). 이미 있으면 앞으로 가져온다. 창은 **하나만**.
- 모니터 창을 닫으면(✕ 또는 본창 위쪽 아이콘) **모든 모니터링을 멈춘다**. 모니터링이 있으면 먼저 묻는다.
- **본창을 닫으면 앱 전체가 끝나며 모니터 창도 끝난다**(Wails v3 `Quit`). 앱이 죽으면 같은 프로세스라 함께 없어진다.
- **본창 화면만 죽은 경우**(렌더러가 멈추거나 죽고 앱은 살아 있음): 본창 화면이 2초마다 `app.heartbeat` 를 보낸다. 모니터 창이 떠 있고 본창이 최소화돼 있지 않은데 **30초** 넘게 신호가 없으면 모든 모니터링을 멈추고 모니터 창을 닫는다(최소화된 WebView 는 타이머가 늦어지므로 최소화 중에는 보지 않는다).

## 5. Excel 내보내기

- 칸마다. 그 칸의 보관 중인 표본(최근 1시간)을 `.xlsx` 하나(시트 하나)로 저장한다. 저장 대화상자(제목 "모니터링 내보내기", 기본 폴더 문서, 기본 이름 `<서버 이름>-monitor-<YYYYMMDD-HHMMSS>.xlsx`).
- 열: **시각**(이 PC 시간대, `yyyy-mm-dd hh:mm:ss` 날짜 서식의 실제 날짜 값) · **CPU (%)** · **메모리 (%)**. 값이 없는 칸은 비운다. 머리글은 화면 언어.
- **꺾은선 차트**(2026-12-03, D185 — 사용자 "excel 의 데이터를 이용해서 cpu 와 메모리의 꺾은선 그래프를"): 표 오른쪽(E2~S24)에 Excel 차트 하나. 계열 두 개가 시트의 데이터 범위를 가리킨다(CPU = B열 파랑, 메모리 = C열 초록, 가로 = A열 시각) — Excel 에서 값을 고치면 차트도 바뀐다. 제목은 서버 이름, 가로축은 시각 `hh:mm:ss`(초 단위 표본, 점이 많으면 약 10개만 표시), 세로축 0~100% 25% 간격 점선, 범례는 아래, 빈 칸은 선을 끊는다. 가로축은 날짜 축으로 바뀌지 않게 고정한다(날짜 축이면 하루 단위로 묶여 모든 점이 한 자리에 몰린다). 표본이 없으면 차트를 넣지 않는다. 표본 사이가 끊긴 시간(행이 없음)은 가로축에서 건너뛴다.
- 외부 라이브러리 없이 최소 OOXML(SpreadsheetML + DrawingML 차트)로 쓴다. Excel 16 으로 열어 차트 1개·계열 2개·참조 범위·그림을 확인.

## 6. 한계

- **OS**: Linux·macOS·FreeBSD·Windows 만(§2.1, D187). macOS·FreeBSD 는 가짜 `uname`·`iostat`·`sysctl`·`vm_stat`·`df` 로 sh 갈래를, Windows 는 이 PC 에서 PowerShell 명령을 직접 돌려 시험했다 — 실제 macOS·FreeBSD·Windows SSH 서버에서는 아직 확인하지 않았다. OpenBSD·NetBSD(`kern.cp_time` 모양이 다름)·AIX·Solaris 는 `unsupported`.

- 실제 서버 확인(2026-12-03): Rocky Linux 9(커널 5.14) 시험 서버에서 `go test -tags realserver ./internal/monitor/`(`realserver_test.go`, DT_HOST·DT_USER·DT_KEY) — 유닉스 명령 하나로 `running`(Windows 명령으로 바꾸지 않음), 주기 1초에 평균 간격 1.00초, 메모리 17.0% = `free -k` 17.0%, 디스크 가장 찬 곳 `/var/log 48%` = `df -Pk` 와 같음(10개 마운트), CPU 는 `vmstat` 과 ±15% 안, 멈춘 뒤 서버에 반복문이 남지 않음. macOS·FreeBSD·Windows 실서버는 아직 확인하지 않았다(§2.1).
- 채널은 서버의 sshd 로그에 exec 로 남는다.
- 경유 서버(점프 호스트) 뒤의 서버도 같은 연결로 되지만, 채널 수 제한은 대상 서버의 `MaxSessions` 를 따른다.

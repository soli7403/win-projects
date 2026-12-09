# Known Issues — cli-manager-cr

규칙(status·경고·dismiss 처리)은 [루트 known-issues](../../.claude/known-issues.md). KI 번호는 레포 전체에서 이어진다.

---

## ✅ ACTIVE

### KI-028: `TestStartStreamMonitor` 가 전체 시험 부하에서 가끔 시간 초과
- **Status**: active
- **Severity**: low (시험만 — 앱 동작과 무관)
- **Module**: internal/sshconn/keygen_test.go (`TestStartStreamMonitor`)
- **Trigger areas**: `go test -race ./...` 전체 실행, 배포 전 검증
- **증상**: 2026-12-06 1.3.0 다시 빌드 전 검증에서 `samples = []` 로 실패(10.25초). 같은 시험만 `-count=5` 로 돌리면 모두 통과.
- **원인(추정)**: 시험 안 exec 서버로 모니터 표본 3개를 10초 안에 받기를 기다리는데, `-race` 전체 실행에서 다른 꾸러미와 CPU 를 나누면 첫 표본이 늦다.
- **할 일**: 기다리는 시간을 늘리거나 표본 주기를 시험용으로 줄인다.
- **History**: 2026-12-06 발견(active).

### KI-023: 명령 모음의 일반 명령은 운영 서버에서도 위험 명령 확인 없이 실행됨
- **Status**: active
- **Severity**: medium (명세대로의 동작 — 명세 빈틈 후보)
- **Module**: frontend (명령 모음 실행), spec/behavior/terminal.md §6·§7·§11
- **Trigger areas**: 명령 모음(스니펫) 실행, 운영(prod) 서버, 일괄 입력
- **증상**: 명령 모음의 일반 명령(매크로가 아닌 것)을 누르면 `systemctl restart nginx` 같은 위험 패턴이어도 운영 서버에 확인 창 없이 바로 실행된다. 같은 명령을 직접 치거나 붙여넣거나 매크로로 보내면 "운영 서버 위험 명령" 확인이 뜬다.
- **원인**: 명세 §6 가드는 직접 친 Enter·붙여넣기(§4)·매크로(§11)에만 적용되고, §7 명령 모음 입력에는 검사 규칙이 없다. 구현은 명세를 따른 것. 예시 데이터의 "서비스 재시작"(`systemctl restart {{service}}`)이 그대로 통과한다.
- **제안**: 명령 모음도 매크로처럼 "대상 중 하나라도 운영 서버이고 보낼 글자가 위험 패턴에 맞으면 한 번 확인"을 적용 — 명세 작성자 답을 받아 반영(spec/QUESTIONS.md Q27).
- **History**:
  - 2026-12-05: 사용법 영상 2회 촬영 준비 중 발견(D195 작업). 영상에서는 위험 명령 확인을 직접 입력으로 보이고, 명령 모음 예시는 변수 든 로그 명령으로 바꿈


### KI-025: 맥 로컬 터미널 — 셸이 끝나도 터미널을 쥔 백그라운드 자손이 남으면 탭이 "종료"로 늦게 바뀜
- **Status**: active
- **Severity**: low (맥에서만)
- **Module**: backend (internal/transport/local_darwin.go)
- **Trigger areas**: 맥 로컬 터미널, `nohup … &`·SIGHUP 을 무시하는 백그라운드 작업
- **증상**: 로컬 셸에서 `exit` 해도, 그 셸이 띄운 백그라운드 프로그램이 SIGHUP 을 무시하고 터미널(표준 입력)을 계속 쥐고 있으면 탭이 "셸이 종료되었습니다"로 바뀌지 않는다. 탭을 닫으면 정리된다(고루틴·장치 누수는 없음).
- **원인**: 종료를 가상 터미널 주 장치의 EOF/EIO 로만 알아챈다. 짝 장치를 쥔 프로세스가 남으면 EOF 가 오지 않는다.
- **제안**: 셸이 끝난 뒤 일정 시간(예: 2초) 출력이 없으면 주 장치를 닫는다 — 그 프로그램의 남은 출력을 잃을 수 있어 보류(D203).
- **History**:
  - 2026-12-05: 맥 지원 결함 검토(code-defect-reviewer)에서 발견, 출력 손실을 피하려고 그대로 둠

## ⏸️ DISMISSED

(없음)

## ✔️ RESOLVED

### KI-030: 서버에서 checksum 을 계산할 때 파일 이름이 명령으로 실행될 수 있음 (POSIX 가 아닌 셸)
- **Status**: resolved
- **Severity**: high (보안 — 남이 지은 파일 이름으로 서버에서 명령 실행)
- **Module**: backend (internal/sftpfs/resume.go `remoteHash`, compare.go `sumMany`)
- **Trigger areas**: 이어 보내기 뒤 checksum 확인(D176), 파일 비교 binary·폴더 비교(D233), 로그인 셸이 cmd.exe·PowerShell·fish 인 SSH 서버(Windows OpenSSH 등)
- **증상**: 서버 파일의 SHA-256 을 `sha256sum '<경로>' || shasum -a 256 '<경로>'` 로 구하면서 경로를 작은따옴표로 감싸 넘겼다. 작은따옴표 인용은 POSIX 셸(sh·bash·zsh·dash·ksh)에서만 안전하다. cmd.exe 는 작은따옴표가 인용이 아니라서 이름에 든 `&`·`|` 뒤가 명령으로 실행되고, PowerShell(`'` 는 `''` 로 써야 함)·fish(작은따옴표 안의 `\\` 가 줄어듦)도 이름을 다르게 읽는다. 남이 올려 둔 `a&calc.exe` 같은 이름의 파일을 사용자가 비교하거나 이어 받으면 그 서버에서 사용자의 권한으로 명령이 돈다.
- **원인**: 인용 방식이 서버의 로그인 셸에 달려 있는데 셸을 확인하지 않았다. 2026-12-02 의 이어 보내기(D176) 때부터 있던 코드이고, 비교 기능이 같은 창구를 여러 파일에 쓰면서 드러났다.
- **수정**: `remoteHash.canPass` — ① 글자·숫자와 `/ . _ - : + @` 만으로 된 경로는 어느 셸에서도 한 낱말이라 그대로 넘긴다. ② 그 밖의 이름은 연결마다 한 번 `printf '%s' '<시험 글>'` 을 보내 **그 글이 그대로 돌아올 때만**(= POSIX 인용이 통하는 셸) 넘긴다. ③ 아니면 서버 명령을 쓰지 않고 SFTP 로 읽어 계산한다(느려질 뿐 결과는 같다). 줄바꿈·NUL 이 든 이름과 상대 경로는 전부터 넘기지 않았다. 여러 파일을 한 번에 구할 때는 답의 줄마다 이름이 요청한 경로와 같은지도 본다.
- **검증**: `TestRemoteHashQuoteProbe`(cmd·fish·실패하는 셸 흉내 — 인용이 필요한 이름 8가지에서 명령이 한 번도 나가지 않음, 확인은 연결마다 한 번), `TestSumMany`(이름 불일치·이진 표시).
- **History**:
  - 2026-12-09: 편집기·파일 비교 작업의 독립 red team 검증(백엔드 worker)이 cmd.exe 모의 시험으로 확인 → 같은 날 수정

### KI-029: `go test -race` 에서 internal/monitor 시험이 DATA RACE 로 실패 (시험 도우미)
- **Status**: resolved
- **Severity**: low (제품 코드 아님 — 시험만)
- **Module**: backend 시험 (internal/monitor/once_test.go)
- **Trigger areas**: `go test -race ./...`, 모니터 "한 번 읽기" 시험(`TestReadOnceFallsBackToWindows` 등)
- **증상**: `CGO_ENABLED=1 go test -race ./internal/monitor/` 가 `WARNING: DATA RACE` 로 실패한다(2번 가운데 2번). `-race` 없이는 통과한다.
- **원인**: 시험용 가짜 실행기 `onceRunner.StartStream` 이 돌려주는 멈춤 함수가 `pRun.iStops++` 를 잠금 없이 한다. 한 번 읽기는 명령마다 다른 고루틴에서 멈춤 함수를 부르므로 두 고루틴이 같은 값을 고친다.
- **수정**: `iStops` 를 `atomic.Int32` 로 바꾸고 `Add(1)` 로 센다. `-race -count=3` 통과.
- **History**:
  - 2026-12-09: 편집기·파일 비교 작업의 전체 `-race` 검증에서 발견(그 작업과 무관한 기존 시험, 커밋 05b96df) → 같은 날 수정

### KI-027: 맥에서 Finder 로 띄운 앱이 Homebrew 명령(aws·cloudflared 등)을 찾지 못함
- **Status**: resolved
- **Severity**: medium (맥에서만)
- **Module**: main (main_path_darwin.go)
- **Trigger areas**: 맥, AWS 가져오기(`aws` 실행), 프록시 명령(`/bin/sh -c`), 그 밖에 앱이 실행하는 외부 명령
- **증상**: 터미널에서는 되는 `aws`·`cloudflared` 가 앱에서는 "찾을 수 없음"으로 실패한다(터미널에서 띄운 앱은 된다).
- **원인**: Finder·Dock 으로 띄운 맥 앱은 launchd 의 짧은 PATH(`/usr/bin:/bin:/usr/sbin:/sbin`)를 받는다. Homebrew(`/opt/homebrew/bin`)·`/usr/local/bin` 이 빠져 있다. 로컬 터미널은 로그인 셸이라 영향이 없었다(D203).
- **수정**: D211 — 시작할 때 `/etc/paths`·`/etc/paths.d/*`·Homebrew 폴더 가운데 있는 폴더를 PATH 뒤에 덧붙인다.
- **History**:
  - 2026-12-06: 맥 화면 점검 중 도움말을 쓰며 발견(가져오기 `exec.CommandContext(ctx, "aws", …)`) → 수정(D211)

### KI-026: 맥에서 모니터링·통합 로그 창이 본창에 자석처럼 붙지 않음
- **Status**: resolved
- **Severity**: medium (맥에서만)
- **Module**: main (main_auxwin.go, main_dock_*.go)
- **Trigger areas**: 맥, 보조 창(모니터링·통합 로그) 끌기·크기 조절
- **증상**: 보조 창을 본창 가장자리에 놓아도 붙지 않고, 본창을 옮겨도 따라오지 않는다.
- **원인**: 놓았을 때 붙일지 정하는 `onDragEnd` 가 Windows 전용 이벤트(`events.Windows.WindowEndMove`/`WindowEndResize`)에만 연결돼 맥에서는 불리지 않았다. 끄는 도중 자석(WM_MOVING)도 Windows 전용. 또 Wails 맥 `SetBounds` 는 높이가 바뀌면 창 위쪽이 밀려 좌우에 붙일 때 자리가 어긋난다.
- **수정**: D208 — 움직임이 멈추고 마우스를 놓으면 붙이기, 맥 창 위치는 `setFrame` 한 번으로.
- **History**:
  - 2026-12-06: 사용자 보고("통합 로그와 모니터링 창이 마그네틱으로 작동 안하는데?") → 원인 확인·수정(D208)

### KI-024: 맥에서 링크·로그 폴더·SFTP 파일 "열기"가 조용히 실패
- **Status**: resolved
- **Severity**: medium (맥에서만)
- **Module**: backend (internal/app/channels_shell.go `openWithShell`)
- **Trigger areas**: 맥(macOS) 빌드, 외부로 열기(링크 ⌘+클릭, 로그 폴더 열기, SFTP 파일 열기, 스토어 페이지)
- **증상**: 맥에서 링크를 열거나 로그 폴더 열기를 눌러도 아무 일도 없고 오류도 안 보인다.
- **원인**: Windows 가 아니면 모두 리눅스 명령 `xdg-open` 을 불렀다. 맥에는 그 명령이 없고, 오류는 `_ =` 로 버려졌다.
- **해결**: darwin 이면 `open` 을 부른다(D199).
- **History**:
  - 2026-12-05: 맥 동작 분석에서 발견, 같은 날 해결(D199, 계획서 2026-12-05-1)


### KI-022: 파일 창이 가리키는 세션이 목록에서 막 빠지면 화면 전체가 "화면 오류"로 바뀜
- **Status**: resolved
- **Severity**: medium
- **Module**: frontend (screens/SftpPanel.tsx)
- **Trigger areas**: 파일 창(SFTP·로컬 파일)이 열린 채 탭·세션 닫기
- **증상**: 파일 창이 열린 그룹에서 탭을 닫는 순간 "화면 오류가 발생했습니다 — Cannot read properties of undefined (reading 'protocol')" 로 앱 화면 전체가 오류 경계로 바뀌었다.
- **원인**: 포커스 칸의 세션 id 는 남았는데 세션 목록에서는 이미 빠진 순간, 상태 문구를 고르는 곳이 `info!.protocol` 을 읽었다(`sftpOk` 가 거짓이라 "지원하지 않는 세션" 분기로 들어감).
- **History**:
  - 2026-12-05: 매뉴얼 그림 촬영 스크립트가 탭을 연달아 닫다가 발견(D195 작업)
  - 2026-12-05: 세션 정보가 없으면 "연결 기다리는 중" 으로 보이게 함, `info!` 제거. tsc·vitest 577 통과

### KI-017: 통합 로그 "파일로 계속 쓰기" 중 디스크가 느리면 모든 세션 출력이 멈출 수 있음
- **Status**: resolved
- **Severity**: medium (확인 — 코드 경로. 실제 멈춤 시간은 디스크 조건에 따름)
- **Module**: internal/mergedlog (manager.go `deliverLocked`·`flushLocked`, recorder.go `write`·`go_flushLoop`·`close`), internal/session/session.go `writeOutput`(탭 동기 호출)
- **Trigger areas**: 통합 로그 파일로 계속 쓰기, 세션 출력 탭, 네트워크 드라이브·백신 검사·USB
- **증상**: (추정 시나리오) 기록 파일이 느린 디스크에 있으면 모든 세션의 터미널 출력·입력 처리와 `mlog.*`·`session.close` 가 같이 멈춘다.
- **원인**: 20ms 타이머 `flush` 가 `Manager.mtxData` 를 잡은 채 `recorder.write` 를 부르고, `write` 는 recorder 락을 기다린다 — 그 락을 1초 `go_flushLoop` 가 디스크 `Flush` 동안 쥔다(64KB 가 차면 `write` 자체도 디스크 쓰기). 출력 탭 `Feed` 는 세션 읽기 고루틴에서 **동기로** 같은 `Manager.mtxData` 를 잡는다. 부수: 같은 경로로 `StartRecording` 을 다시 하면 `os.Create` 가 잠금 밖에서 파일을 먼저 잘라 앞 recorder 의 버퍼가 엉뚱한 위치에 써짐 · 주기 Flush 실패는 `errLast` 에만 남아 새 줄이 올 때까지 "기록 중"으로 보임.
- **대처(고칠 방향)**: 파일 쓰기를 전용 고루틴(채널·버퍼 한도·누락 표시)으로 옮겨 `Manager` 락 밖에서. 파일 열기는 기존 recorder 를 닫은 뒤 / `O_EXCL`. Flush 실패를 상태(`szRecErr`)로 올림.
- **History**:
  - 2026-12-04: 발견(리뷰 4건이 같은 경로 지적 — recorder·mergedlog/manager·session/manager·session/session)
  - 2026-12-04: resolved — D193 기록 파일 쓰기를 전용 고루틴(대기열 1024 묶음, 차면 버리고 skip 표시 줄)으로, Manager 잠금 안에서는 넣기만. 시작·멈춤 직렬화(앞 파일을 닫은 뒤 새 파일), 내려 쓰기 실패 즉시 recError. 시험 TestRecorderWriteNeverBlocks·TestRecordingFlushErrorSurfaces·TestRecordingRestartSamePath

### KI-018: 보조 창(모니터·통합 로그)을 동시에 열면 창이 두 개 생기고 하나는 닫을 수 없음
- **Status**: resolved
- **Severity**: medium (확인 — 코드. 실제 겹침 빈도는 추정: 아이콘 연타, `mlog.add` 와 `mlog.window` 가 겹칠 때)
- **Module**: main_auxwin.go `open()`
- **Trigger areas**: 보조 창 열기(모니터 창·통합 로그 창), D189 공통 코드
- **증상**: 창이 둘 뜨고 앞 창은 `close()`·`isOpen()`·`SendMergedLogLines` 대상에서 빠진다. 그 창을 닫으면 닫힘 훅이 `RemoveAll` 로 살아 있는 창의 칸·기록을 지운다.
- **원인**: `current()==nil` 확인과 `NewWithOptions` → `pWin` 대입이 한 락 구간이 아니다(IPC 는 호출마다 고루틴). 옛 모니터 창 코드부터 있던 것을 공통화하며 두 창이 함께 쓰게 됐다.
- **대처(고칠 방향)**: `open` 을 전용 뮤텍스로 직렬화하고 그 안에서 다시 확인. 같은 김에 `open()` 에서 `bMoving`·`szPending`·`lastDock` 도 초기화.
- **History**:
  - 2026-12-04: 발견(리뷰 4건 — main_auxwin·main_monitor·main_mergedlog·main)
  - 2026-12-04: resolved — D193 `open` 을 창마다 mtxOpen 으로 직렬화, 닫힘 훅은 지금 창일 때만 정리, 새 창에서 lastDock·bMoving·szPending 초기화. Wails 창이 필요해 자동 시험 없음 — 앱에서 아이콘 연타로 확인할 것

### KI-019: 통합 로그 [저장]이 실패하거나 창이 닫히면 잘린 파일·파일 핸들이 남음
- **Status**: resolved
- **Severity**: medium (확인 — 코드)
- **Module**: internal/app/channels_mergedlog.go (`mlog.saveBegin`·`saveChunk`·`saveEnd`, `stopMergedLog`)
- **Trigger areas**: 통합 로그 저장, 통합 로그 창 닫기·화면 리로드, 앱 종료
- **증상**: ① 쓰기 실패 시 파일을 닫고 항목만 지워 잘린 `.log` 가 남고, 뒤이은 `saveEnd(취소)` 는 `unknown save` 로 실패 — 사용자는 실패를 보지만 잘린 파일을 완전한 것으로 오인할 수 있다. ② 저장 도중 창이 닫히면 `saveEnd` 가 안 와 파일 핸들·256KB 버퍼가 앱 종료까지 남는다. ③ 종료 루프의 `Flush`·`Close` 오류를 버린다.
- **대처(고칠 방향)**: 실패 분기에서 `os.Remove`, 창 닫힘·새 `saveBegin`·유휴 시한에 미완 저장 정리, 종료 뒤 `saveBegin`·`mlog.add`·`mlog.record` 거부(closed 플래그).
- **History**:
  - 2026-12-04: 발견(리뷰 3건 — channels_mergedlog·app·mergedlog/manager)
  - 2026-12-04: resolved — D193 실패·창 닫힘·새 저장·60초 유휴·앱 종료 때 미완 파일 삭제, 이미 버린 저장의 취소는 오류 아님, 종료 뒤 거부(ErrClosed), 종료 오류를 Service.Close 로. 시험 TestMergedLogSaveCleanup·TestManagerRejectsAfterClose

### KI-020: 통합 로그 줄 나누기가 깨진·닫히지 않은 이스케이프 시퀀스에서 출력을 삼킴
- **Status**: resolved
- **Severity**: medium (통합 로그의 줄 누락·깨짐. 터미널 화면은 영향 없음)
- **Module**: internal/mergedlog/splitter.go (`Feed` 상태기계, `push`)
- **Trigger areas**: 통합 로그 줄 나누기, tmux·특수 프로그램 출력, 아주 긴 줄
- **증상**: ① `ESC ]`(OSC)가 BEL·`ESC \` 없이 끊기면 그 뒤 출력·개행이 BEL 이 올 때까지 모두 사라짐 ② CSI 중간의 ESC·개행을 파라미터로 먹어 뒤 글이 깨짐(`\x1b[\nls\n` → `s`) ③ ESC 다음 글자를 다시 처리하지 않고 버림(`\x1b\n` → 개행 소실) ④ DCS·APC 등(`ESC P`·`ESC _`)을 몰라 tmux 패스스루가 글자로 나옴(추정) ⑤ 개행 없는 2000자 넘는 줄은 글자마다 2000자를 복사 — 측정: 400만 자 0.3초(보통 줄보다 8~9배), 출력 탭이 동기라 그만큼 그 세션 출력이 늦어짐 ⑥ 프로그램이 커서를 숨긴 채 끝나면 이후 `clear` 마다 다시 그리기 판정이 켜져 같은 글의 줄이 걸러질 수 있음(추정) ⑦ 다시 연결 때 feedState 의 `iRedrawSeq`·`iMatch` 를 초기화하지 않음.
- **대처(고칠 방향)**: OSC·문자열 상태에 길이 상한과 CAN/SUB/ESC 취소 규칙, CSI 안의 C0·ESC 는 시퀀스 밖으로 되돌려 다시 처리, ESC 기본 분기에서 같은 글자 재처리, DCS·SOS·PM·APC 문자열 상태 추가, 긴 줄은 2배까지 쌓았다 한 번에 자르기, 대체 화면 종료·다시 연결 때 커서·맞춤 상태 초기화. 각 입력을 splitter_test 에 넣는다.
- **History**:
  - 2026-12-04: 발견(리뷰 splitter·mergedlog/manager). ⑤ 는 임시 측정으로 확인(리뷰의 "수십 초 정지"는 과장 — 13MB 한 줄 ≈ 1초)
  - 2026-12-04: resolved — D193 ①~⑦ 모두(상태기계 step 재처리, DCS·SOS·PM·APC, OSC 개행·문자열 64K 한도, 긴 줄 2배 뒤 한 번에 자르기, 커서 숨김 잊기, 다시 연결 초기화). 시험 TestSplitterBrokenSequences·LongLineCost·CursorHiddenReset·TestReconnectResetsRedrawMatch

### KI-021: 통합 로그·보조 창의 시작·종료 순서 경계 (낮음 묶음)
- **Status**: resolved
- **Severity**: low (운영 순서에서는 거의 발현하지 않음 — 일부 추정)
- **Module**: internal/app (channels_monitor.go `watchHeartbeat`, app.go·channels_mergedlog.go `pMergedLog`, channels_session.go `session.close`), internal/session/traffic.go, main_auxwin.go, main_dock_windows.go
- **Trigger areas**: 앱 시작·종료 순서, 세션 닫기와 통합 로그 넣기가 겹칠 때, 보조 창 위치 복원
- **증상·원인**: ① `watchHeartbeat` 의 `if host == nil || …` 때문에 모니터 호스트가 없고 통합 로그 창만 있으면 감시 안 함(시험·등록 순서 변경 때) ② `pService.pMergedLog` 를 감시 고루틴·세션 콜백이 동기화 없이 읽음(등록이 고루틴 시작 뒤) ③ `session.close` 의 `Remove` 와 `Close` 사이에 `mlog.add` 가 끼면 닫힌 세션이 칸에 남음(추정) ④ `StopTraffic` 이 2초 시한을 넘기면 "돌아온 뒤 보내지 않음" 보장이 깨짐(주석과 다름) ⑤ 보조 창 `floatSize` 가 저장되지 않아 앱을 다시 띄운 뒤 떼면 칸 크기로 남음(옛 동작과 같음) ⑥ `main_dock_windows.go:127` `unsafe.Add(unsafe.Pointer(nil), lParam)` 은 의도가 불분명한 변환(동작은 함) ⑦ 끊김·재접속 안내 문구(`writeOutputUnlockedNotice`)는 출력 탭을 거치지 않아 통합 로그에 없음 — 표시 줄 `down`/`up` 만(의도인지 명세에 적을 것)
- **대처(고칠 방향)**: ① 조건을 `!bMonitorOpen && !bLogOpen` 으로 + 최소화 판정 nil 가드 ② 감시 고루틴을 등록 끝에 시작하거나 atomic ③ 닫기와 넣기를 한 락으로 ④ 주석 정정 + emit 전 `chStop` 확인 ⑤ 위치 파일에 떠 있을 때 크기 저장 ⑥ `(*winRect)(unsafe.Pointer(lParam))` + 주석 ⑦ 명세 §7 에 한 줄 또는 잠금 밖 탭 경로
- **History**:
  - 2026-12-04: 발견(리뷰 channels_monitor·app·channels_session·traffic·main_auxwin·main_dock·main_dock_windows·session/session)
  - 2026-12-04: resolved — D193 ① 감시 조건·최소화 판정 ② 감시 고루틴을 등록 끝에 ③ `session.Manager.Detach` 로 목록에서 먼저 빼기(시험 TestDetachRemovesWithoutClosing) ④ 보내기 직전 멈춤 확인 + 주석 정정 ⑤ 위치 파일 floatW·floatH ⑥ `*(**winRect)(unsafe.Pointer(&lParam))` ⑦ 명세 §2 에 의도로 적음

### KI-016: 부하가 큰 PC 에서 `go test -race ./...` 의 시험 3개가 가끔 실패함
- **Status**: resolved
- **Severity**: low (시험이 흔들림 — 앱 동작 영향은 앱 종료 때 전송량 보고 한 번 정도)
- **Module**: internal/session (traffic.go `StopTraffic`, traffic_test.go), internal/monitor (wincmd_windows_test.go), internal/app (*_test.go 의 `NewService`, channels_monitor_test.go)
- **Trigger areas**: vitest·빌드와 `go test ./...` 를 동시에 돌릴 때, 세션 전송량 보고·Windows 모니터 명령·본창 신호 감시를 고칠 때, app 시험에서 `NewService` 를 새로 쓸 때
- **증상**: (2026-12-04, CPU 100%·메모리 98% 상태) ① `TestStartTrafficEmitsAndStops` — `멈춘 뒤에는 보내지 않아야 함: 1 → 2` ② `TestWindowsCommandValuesAndExit` — `memory 98.1 vs 93.4` ③ `TestMonitorHeartbeatWatchdog` — `closed while heartbeats were arriving`. 한가할 때 다시 돌리면 전부 통과.
- **원인**: ① `StopTraffic` 이 `chStop` 을 닫기만 하고 보고 고루틴이 끝나길 기다리지 않았다 — 보내던 보고가 멈춘 뒤에 끝났다. ② 모니터 명령의 메모리 값을 그 뒤 한 순간의 비교 값과만 견줘, 그 사이 메모리가 움직이면 허용 오차를 넘었다. ③ app 시험 6개 파일(8곳)이 `NewService` 를 닫지 않아 본창 신호 감시 고루틴(한계 30초)이 남았고, 이 고루틴들이 **전역 가짜 모니터 호스트**를 보므로 패키지 실행이 30초를 넘으면(부하 때) 다른 시험이 연 창을 "신호 끊김"으로 닫았다. 운영에서는 Service 가 하나라 ③ 은 해당 없음.
- **대처**: 아래 수정으로 해결. app 시험에서 `NewService` 를 쓰면 `t.Cleanup(func() { _ = pService.Close() })` 를 붙인다.
- **History**:
  - 2026-12-04: 발견 — 2026-12-04-1 통합 로그 계획서 적용 뒤 vitest·build.ps1 과 동시에 `go test -race ./...` 를 돌렸을 때(①② 는 그 패치가 건드리지 않은 코드, ③ 은 수정 뒤 부하 재시험에서 나옴)
  - 2026-12-04: resolved — ① `trafficLoop.chDone` + `StopTraffic` 이 고루틴 종료를 최대 2초 기다림, 회귀 시험 `TestStopTrafficWaitsForInFlightReport`(느린 emit 중 멈춤 — 고치기 전 코드에서 실패 확인) ② 표본 앞·뒤 비교 값 범위 ±3 으로 판정 ③ 닫지 않던 `NewService` 8곳에 `t.Cleanup(Close)`, 감시 시험 한계 300ms → 1초. vitest 를 함께 돌린 부하 상태에서 `go test -race ./...` 22 패키지 전부 통과(app 120초), 전송량 시험 20회 반복 통과

### KI-013: 클립보드 시험이 `go test -race ./...` 전체 실행에서 가끔 실패함
- **Status**: resolved
- **Severity**: low (시험이 흔들림 — 조사해 보니 앱의 붙여넣기도 복사 직후 가끔 빈 결과가 날 수 있었다)
- **Module**: internal/clipboard (clipboard_windows.go `openClip`, clipboard_windows_test.go)
- **Trigger areas**: `go test ./...`·`make test` 전체 실행, 클립보드 코드를 고칠 때
- **증상**: `TestClipboardInfoIsFastForText` 가 가끔 `텍스트 판정이어야 함: {M_szType:empty …}` 로 실패. 그 패키지만 다시 돌리면 통과한다(2026-11-27, 3번 연속 통과).
- **원인(확인)**: 클립보드 기록을 읽는 다른 프로그램(이 PC 에서는 KakaoTalk)이 내용이 바뀔 때마다 클립보드를 잠깐 연다(쓰기 직후 다시 열기가 300번 중 186번 막힘, 보통 0.5ms·가장 길게 19ms). `openClip` 은 쉬지 않고 10번만 다시 시도해 몇 µs 만에 포기했고, `GetInfo` 는 읽기 실패를 empty 로 판정했다. 이 저장소의 다른 시험은 클립보드를 쓰지 않는다(전체 실행과는 무관 — 패키지 하나만 100번 돌려도 6번 실패).
- **대처**: (D175 로 해결) 클립보드를 0.5초 넘게 잡고 있는 프로그램이 있으면 여전히 실패한다 — 그때는 그 프로그램을 찾아 본다(`GetOpenClipboardWindow` → 프로세스).
- **History**:
  - 2026-11-27: 다른 작업 폴더의 계획서들(2026-11-27-7·-10·-14)이 "clipboard KI-013 재실행 통과"로 적어 둔 것을 이 저장소에서도 재현해 등록
  - 2026-12-02: resolved — D175 `openClip` 이 5ms 간격으로 최대 0.5초 다시 시도하고, 닫을 때까지 OS 스레드에 고정. 시험 2개 추가(다른 스레드가 클립보드를 잡은 상황). 고친 뒤 패키지 100번·경쟁 프로세스와 40번·`go test ./...` 3번 통과. 계획서 docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md

### KI-014: 같은 데이터 폴더로 DariTerm 을 두 개 띄우면 저장이 서로 지워짐
- **Status**: resolved
- **Severity**: high (서버 목록·설정·계정 연결이 말없이 되돌려짐)
- **Module**: main.go(단일 실행 잠금 없음), internal/store(store.go — 메모리의 전체 목록을 통째로 씀), internal/vault
- **Trigger areas**: 스토어판·설치판·개발 빌드를 함께 띄울 때, 앱 시작·저장·창 배치 저장, 데이터 파일(store.json·vault.json)을 다루는 코드
- **증상**: 한 앱에서 고친 서버 설정이 나중에 다시 열면 예전 값으로 돌아가 있다. 2026-12-02: 스토어판 1.2.0(11-30 부터 실행)과 새 빌드를 함께 띄운 동안 새 빌드에서 저장한 DC1_MSD02(224) 의 계정 연결이 사라졌다(store.json = 비밀번호·계정 없음, 볼트에는 10:19:58 의 비밀번호 항목이 연결 없이 남음).
- **원인**: 앱마다 `%APPDATA%\DariTerm\data\store.json`(스토어판도 가상화 없이 같은 파일)을 시작할 때 읽어 메모리에 두고, 무엇이든 저장할 때(서버 저장·마지막 접속 시각·창 배치) 메모리의 전체 내용으로 파일을 다시 쓴다. 다른 앱이 쓴 내용을 다시 읽지 않는다. Wails 단일 실행 잠금(SingleInstanceLock)을 쓰지 않는다.
- **대처**: DariTerm 은 하나만 띄운다(작업 관리자에서 `dariterm.exe` 가 하나인지, 스토어판 경로 `C:\Program Files\WindowsApps\…` 가 함께 떠 있지 않은지 확인). 고치려면 ① 같은 데이터 폴더당 한 개만 실행(두 번째 실행은 기존 창을 앞으로) ② 쓰기 전에 파일이 밖에서 바뀌었는지 보고 다시 읽기. 이미 배포된 1.2.0 은 ① 이 없어 ② 가 있어야 섞여 떠도 덜 잃는다.
- **History**:
  - 2026-12-02: D168~D170 확인 중 발견(계획서 2026-12-02-2-ssh-key-account §A — D170 조사). 사용자에게 보고하고 수정 제안 — 답 대기
  - 2026-12-02: resolved — D174 같은 데이터 폴더로는 하나만 실행(Wails SingleInstanceLock + 데이터를 열기 전 검사, 다시 실행하면 기존 창을 앞으로). 남는 것: 이 검사가 없는 1.2.0 이하와 함께 띄우는 경우는 막지 못한다(그 앱이 먼저 떠 있으면 새 앱이 알아채지 못함). 계획서 docs/import-plans/2026-12-02-3-single-instance.md

### KI-015: 접속 때 물은 비밀번호를 저장하면 키 계정·공통 계정이 그 서버의 비밀번호 계정으로 바뀜
- **Status**: resolved
- **Severity**: high (공통 계정·SSH 키 계정이 말없이 바뀌어 목록에서 사라진 것처럼 보이고, 같은 계정을 쓰는 다른 서버에도 영향)
- **Module**: internal/app/ssh_app.go (전 saveCredentialForHost)
- **Trigger areas**: SSH 접속 중 비밀번호 요청 창의 "암호화해 저장", 계정 공유("저장된 계정 사용"), SSH 키 만들기·등록
- **증상**: 키 계정(또는 공통 비밀번호 계정)을 쓰는 서버에 접속할 때 비밀번호를 묻고 "저장"하면, 그 계정이 "{서버 별칭} · 비밀번호" 로 바뀐다. 2026-12-02 이 PC: 10:53:25 DC1_MSP01(215) 키 계정(4대 공유), 10:55:20 새로 만든 키 A → "DC1_MSD02(224)".
- **원인**: 연결된 계정의 id 로 kind=password·이름=별칭을 저장했다. 개인 키 필드는 건드리지 않아 비밀 객체에 남았다.
- **History**:
  - 2026-12-02: 사용자 보고("만든 ssh 키(A)가 안 보이는데?", "공통 비밀번호를 사용하려고 만든 것인데, 없어지면 안 되지 않나?")로 발견
  - 2026-12-02: resolved — D172 `saveAskedPassword`(키 계정은 저장 안 함, 공통 계정은 그대로 두고 새 계정) + `repairKeyCreds`(볼트가 열릴 때 되돌림). 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md


### KI-012: ZMODEM 이 실제 lrzsz 와 맞대어 보지 않았고, 응답 없는 서버·tmux 에서 전송 상태로 남음
- **Status**: resolved
- **Severity**: medium
- **Module**: internal/zmodem, internal/session (zmodem.go, session.go)
- **Trigger areas**: ZMODEM 전송(sz·rz), 전송 중 취소, tmux·screen 안의 전송
- **증상**: (1) 자동 테스트는 이 구현끼리만 맞물려 실제 `sz`·`rz` 와 형식이 어긋날 수 있다 (2) 서버 쪽 프로그램이 응답 없이 멈추면 세션이 전송 상태로 남는다 (3) tmux 안에서는 대개 동작하지 않는다
- **원인**: ZMODEM 구현(D114) 때 lrzsz 가 있는 서버가 없었고, 엔진의 읽기에 시한이 없었다. tmux 는 시작 표시의 제어 문자(ZDLE)를 빼고 전달한다
- **History**:
  - 2026-11-23: ZMODEM 구현(D114) 때 검증의 한계로 기록 (docs/import-plans/2026-11-23-zmodem.md §2.3)
  - 2026-11-25: 시험 서버에 lrzsz 0.12.20 을 설치해 맞대어 봄 — 형식은 맞음(15B~40MB SHA256 일치). 받는 중 취소 시 데이터가 화면에 쏟아지는 결함을 찾아 고침(D123-2), 응답 시한 60초·즉시 취소·tmux 안내(D125). resolved. docs/import-plans/2026-11-25-1-zmodem-lrzsz-abort-stall-tmux.md
  - 2026-11-25: 앱에서 수동 검증(계획서 §H) 완료 — 사용자 확인

### KI-011: 찾기 막대가 열린 동안 찾은 글자가 클립보드에 계속 복사되고, 출력 중에는 강조가 늦게 갱신됨
- **Status**: resolved
- **Severity**: medium
- **Module**: frontend (screens/TerminalView.tsx — FindBar, 선택 시 자동 복사)
- **Trigger areas**: 터미널 찾기, 선택 시 자동 복사(copyOnSelect), 출력이 이어지는 세션
- **증상**(코드로 확인, 앱에서 재현해 보지는 않음):
  1. "선택 시 자동 복사"가 켜져 있으면(기본값) 찾기에서 글자를 칠 때·다음/이전을 누를 때마다 현재 항목이 클립보드에 복사된다. 출력이 이어지는 세션에서는 출력이 0.2초 멈출 때마다 다시 복사돼, 다른 곳에서 복사해 둔 내용이 덮인다.
  2. 출력이 0.2초 넘게 멈추지 않으면 새로 들어온 줄의 일치 항목은 강조되지 않는다(멈추면 한꺼번에 갱신).
  3. 찾기 막대가 열린 동안 마우스로 다른 곳을 선택해도, 출력이 멈추면 선택이 일치 항목으로 바뀐다.
  4. 강조는 버퍼 맨 위(가장 오래된 줄)부터 1000개까지만 한다. 흔한 낱말이면 최근 줄은 강조되지 않는다(다음/이전 이동은 된다).
- **원인**: 검색 애드온(@xterm/addon-search 0.16)이 현재 항목을 터미널 "선택"으로 표시하고, 출력이 올 때마다 0.2초 뒤(출력이 이어지면 계속 미룸) 전체를 다시 찾아 다시 선택한다. 앱의 자동 복사는 선택이 바뀌면 누가 선택했는지 가리지 않고 복사한다.
- **History**:
  - 2026-11-18: 사용자 질문("로그가 계속 출력중에 찾기를 하면 어떻게 되나?")으로 코드 확인 중 발견
  - 2026-11-23: 사용자 요청("KI-011을 수정해줘")으로 수정 (D120-1). 검색 애드온에 강조를 맡기지 않아 출력마다 다시 찾아 선택하던 동작을 없애고(1·3), 찾은 항목은 `lib/termFind.ts` 가 보이는 줄 0.1초 간격·스크롤 막대 최근 1000줄 1초 간격으로 직접 그린다(2·4). 자동 복사는 마우스 선택을 끝냈을 때만(`lib/copyOnSelect.ts`). 테스트 `termFind.test.ts`·`copyOnSelect.test.ts`. 앱에서의 수동 확인은 아직

### KI-010: 오른쪽 클릭·Ctrl+V 붙여넣기가 0.3~0.8초 늦음
- **Status**: resolved
- **Severity**: medium
- **Module**: internal/clipboard (clipboard_windows.go)
- **Trigger areas**: clip.info, 붙여넣기, 클립보드 파일 목록
- **증상**: 오른쪽 클릭(기본 설정에서는 붙여넣기)과 Ctrl+V 가 눈에 띄게 늦었다.
- **원인**: clip.info 가 파일 목록을 확인하려고 붙여넣기마다 `powershell.exe` 를 새로 띄웠다(이 PC 측정 0.3~0.85초). 클립보드에 텍스트만 있어도 거쳤다.
- **History**:
  - 2026-11-16: 사용자 보고("마우스 오른쪽 버튼으로 복사하는 것이 느린데")
  - 2026-11-16: CF_HDROP 을 Win32(IsClipboardFormatAvailable → GetClipboardData → DragQueryFileW)로 바로 읽도록 수정, 없으면 즉시 반환 (D91)

### KI-009: 텔넷·시리얼 끊김 이유가 원래 오류 대신 고정 문구
- **Status**: resolved
- **Severity**: low
- **Module**: internal/transport (telnet.go, serial.go)
- **Trigger areas**: 텔넷·시리얼 끊김 안내 문구
- **증상**: 끊긴 원인(소켓 오류 등)이 아니라 "연결이 종료되었습니다" / "포트가 닫혔습니다" 만 보인다.
- **원인**: spec/protocols.md §4·§5 가 고정 문구를 요구한다.
- **History**:
  - 2026-11-16: 세션·전송 계층 점검(docs/import-plans/2026-11-16-session-transport-issues.md §8)에서 발견. 명세대로의 동작이라 dismissed (사유: 명세의 고정 문구).
  - 2026-11-25: 사용자 요청("KI-009 도 직접적인 원인을 끊김 안내 문구에 적어줘. 사용자가 확인할 수 있게")으로 수정 (D127). 텔넷·시리얼이 읽기·쓰기 오류를 버리지 않고 이유에 붙인다(`internal/transport/closecause.go` `telnetClosed`·`serialClosed`): 텔넷은 "서버가 연결을 닫았습니다" 또는 "네트워크 오류 ({까닭})", 시리얼은 "포트가 닫혔습니다 ({까닭})". `errors.Is(…, ErrRemoteClosed/ErrPortClosed)` 는 그대로 참. 명세 spec/protocols.md §4·§5 도 고쳤다. 테스트 `closecause_test.go` 6개. 실제 장비(텔넷 서버·시리얼 장치)에서의 문구 확인은 계획서 docs/import-plans/2026-11-25-4-ki009-close-reason.md §H

### KI-001: 같은 별칭 세션을 같은 분에 열면 세션 로그가 한 파일에 섞임
- **Status**: resolved
- **Severity**: medium
- **Module**: internal/session (log.go)
- **Trigger areas**: 세션 로그 파일 이름·열기
- **증상**: `{별칭}-{YYYYMMDD-HHmm}.log` 를 이어 쓰기로 열어 같은 분에 연 세션들의 출력이 한 파일에 번갈아 섞였다.
- **원인**: 이름이 분 단위 + `O_APPEND|O_CREATE`.
- **History**:
  - 2026-11-16: 발견, 계획서 docs/import-plans/2026-11-16-log-filename-collision.md
  - 2026-11-16: 초 단위 이름 + 겹치면 `-2`… 접미, `O_EXCL` 로 새 파일만 만들도록 수정(log.go), 명세 session.md §6 개정 (D85)

### KI-002: SSH keepalive 가 조용히 끊긴 연결을 몇 분 뒤에야 감지
- **Status**: resolved
- **Severity**: high
- **Module**: internal/sshconn (keepalive_forward.go, client.go)
- **Trigger areas**: SSH keepalive, 끊김 감지·자동 재접속
- **증상**: 상대가 FIN/RST 없이 사라지면 "4번 실패" 가 세어지지 않고 OS TCP 시한까지 멈춰 있었다.
- **원인**: `SendRequest(wantReply=true)` 에 시한이 없어 응답이 안 오면 루프가 막혔다. 닫은 뒤에도 루프가 살아 있었다.
- **History**:
  - 2026-11-16: 발견(통합 계획서 §1)
  - 2026-11-16: 요청마다 keepalive 간격만큼 시한(keepaliveOnce), Conn 닫힘 신호로 루프 종료, Close 는 Once (D86)

### KI-003: 시리얼 로컬 에코가 장치가 뭔가 보낼 때까지 안 보임
- **Status**: resolved
- **Severity**: high
- **Module**: internal/transport (serial.go)
- **Trigger areas**: 시리얼 Read·로컬 에코
- **증상**: 조용한 장치에서 입력한 글자가 화면에 안 나오다가 장치가 데이터를 보내면 한꺼번에 나왔다.
- **원인**: 포트 Read 에 시한이 없어 대기 중인 에코를 내보낼 기회가 없었다.
- **History**:
  - 2026-11-16: 발견(통합 계획서 §2)
  - 2026-11-16: 읽기 시한 50ms, 시한마다 대기 에코를 먼저 내보냄. 흐름 제어 미적용 안내 문구도 서버 편집에 추가 (D87)

### KI-004: 세션 로그에 ANSI 조각이 남고, 로그 쓰기가 읽기 고루틴에서 동기 디스크 I/O
- **Status**: resolved
- **Severity**: medium
- **Module**: internal/session (log.go)
- **Trigger areas**: 세션 로그 내용·성능
- **증상**: `[31m` 같은 조각이 로그에 남았다. 느린 디스크에서 로그가 켜진 세션 출력이 밀렸다.
- **원인**: 묶음 단위로만 정규식 제거(경계에서 잘린 시퀀스), 묶음마다 `WriteString`.
- **History**:
  - 2026-11-16: 발견(통합 계획서 §3·§10)
  - 2026-11-16: 미완성 시퀀스 꼬리 보관(최대 256B) + bufio 64KB, 1초마다·닫을 때 flush (D88)

### KI-005: 로컬 셸 Close 뒤 닫힌 프로세스 핸들 사용
- **Status**: resolved
- **Severity**: medium
- **Module**: internal/transport (local_windows.go)
- **Trigger areas**: 로컬(ConPTY) 세션 닫기
- **증상**: 닫은 뒤 읽기 고루틴의 exitReason 이 이미 닫힌 hProcess 로 Wait/GetExitCode 를 불렀다(핸들 값 재사용 위험).
- **원인**: Close 가 핸들을 닫는 것과 exitReason 의 사용 사이에 배타가 없었다.
- **History**:
  - 2026-11-16: 발견(통합 계획서 §4)
  - 2026-11-16: mtxProcess 로 배타 + 닫힘 표시, Terminate 를 잠금 밖에서 먼저, 닫은 입력 핸들에 쓰지 않음 (D89)

### KI-006: 닫은 세션의 session.data 가 한두 번 더 옴
- **Status**: resolved
- **Severity**: low
- **Module**: internal/session (session.go, batch.go)
- **Trigger areas**: 세션 닫기, 접속 실패 안내
- **증상**: 닫은 직후 그 id 로 출력 이벤트가 오고, 닫은 뒤 늦게 끝난 접속 시도의 실패 안내가 나갔다.
- **원인**: readLoop 의 마지막 조각, onConnectFailed 가 세대 검사 전에 안내를 썼다.
- **History**:
  - 2026-11-16: 발견(통합 계획서 §7)
  - 2026-11-16: isCurrent(세대·닫힘) 검사, Batcher.Close 로 닫은 뒤 Add 무시 (D84)

### KI-007: 로그 파일 별칭이 길거나 제어 문자를 품으면 열기 실패·이상한 이름
- **Status**: resolved
- **Severity**: low
- **Module**: internal/session (log.go)
- **Trigger areas**: 세션 로그 파일 이름
- **증상**: 아주 긴 별칭은 경로 한도로 로그 없이 열렸고, 탭·개행이 파일 이름에 들어갔다.
- **원인**: 금지 문자만 바꾸고 길이·제어 문자·끝 공백/점을 다루지 않았다.
- **History**:
  - 2026-11-16: 발견(통합 계획서 §9)
  - 2026-11-16: 제어 문자 치환, 앞뒤 공백·점 제거, 80자 자름, 비면 `session` (D88)

### KI-008: 한 세션의 고속 출력이 앱 전체를 느리게 함
- **Status**: resolved
- **Severity**: high
- **Module**: internal/session, internal/app, frontend (state/workspace.ts, screens/TerminalView.tsx)
- **Trigger areas**: 출력 전달 경로(session.data), xterm 렌더링
- **증상**: 초당 수 MB 출력 세션이 있으면 다른 탭의 입력·출력·UI 가 같이 느려지고 메모리가 불어났다.
- **원인**: 역압 없이 읽는 만큼 프런트로 보냄 + JS 스레드 하나 + DOM 렌더러 + 숨은 탭도 즉시 처리.
- **History**:
  - 2026-11-16: 발견, 계획서 docs/import-plans/2026-11-16-output-backpressure.md
  - 2026-11-16: ack 크레딧(512KB/128KB, 안전 시한 3초) + 묶음 256KB 상한 + WebGL 렌더러(실패 시 DOM) + 숨은 탭 100ms 몰아쓰기 (D84)

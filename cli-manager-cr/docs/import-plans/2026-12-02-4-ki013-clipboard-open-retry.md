# 2026-12-02-4 클립보드를 다른 프로그램이 잠깐 잡고 있으면 기다렸다 연다 (KI-013)

> 작성: 2026-12-02 · 결정 **D175** · 알려진 지뢰 **KI-013 → resolved** · 적용 대상: git 저장소 1.2.0 에 **2026-12-02-1(도움말) → 2026-12-02-2(SSH 키·계정 묶음) → 2026-12-02-3(단일 실행) 을 차례로 적용한 상태**
> 이 계획서 하나로 적용할 수 있다. 바뀌는 7개 파일(코드 2 + 명세 1 + 기록 4, 새 파일 없음)의 패치가 끝의 **부록**에 있고, 꺼내서 `git apply` 하는 명령이 §C 에 있다. 파일마다 바뀌는 내용은 §D 에 모두 보인다.

---

## A. 요청과 원인

- KI-013(2026-11-27 등록): `TestClipboardInfoIsFastForText` 가 `go test -race ./...` 전체 실행에서 가끔 `텍스트 판정이어야 함: {M_szType:empty …}` 로 실패하고, 다시 돌리면 통과. 등록 당시 원인은 "전체 실행이 패키지를 동시에 돌려서"라는 **추정**이었다.
- 2026-12-02 사용자 요청: **"KI-013 도 테스트 해서 수정해줘."**
- 재현: 전체 실행과 상관없이 **패키지 하나만 돌려도** 실패한다 — `go test -count=100 ./internal/clipboard/` 에서 6번 실패. 이 저장소에서 클립보드를 쓰는 시험은 이 패키지뿐이다(다른 시험과 겹친 것이 원인이 아님).
- 진단(임시 시험으로 잼): 쓰기 직후 클립보드를 다시 열면 **300번 중 186번 막혔다**. 막힌 시간은 보통 0.5ms, 가장 길게 19ms. `OpenClipboard` 오류는 "Access is denied", 그 순간 클립보드를 연 창(`GetOpenClipboardWindow`)의 프로세스는 **KakaoTalkUI.exe** — 클립보드 기록을 읽는 프로그램이 내용이 바뀔 때마다 클립보드를 잠깐 연다. Windows 의 클립보드 기록, 원격 데스크톱, 다른 메신저도 같은 일을 한다.
- 원인: `internal/clipboard/clipboard_windows.go` `openClip` 이 열기를 **쉬지 않고 10번만** 다시 시도해 몇 µs 만에 포기했다. `GetInfo`(info.go)는 읽기 오류를 무시하고 다음 판정으로 넘어가 결국 `empty` 를 돌려줬다.
- **시험만의 문제가 아니었다**: 앱의 붙여넣기(오른쪽 클릭·Ctrl+V → `clip.info`·`clip.read`)도 같은 함수를 거친다. 복사한 직후 붙여넣으면 가끔 아무것도 붙지 않거나 "클립보드를 열 수 없습니다" 가 날 수 있었다(이 PC 처럼 클립보드를 보는 프로그램이 떠 있으면).
- 덧붙여 찾은 것: 열린 클립보드는 **연 스레드에 묶인다**. Go 는 고루틴을 OS 스레드 사이에서 옮길 수 있어, 열기와 닫기가 다른 스레드에서 불리면 `CloseClipboard` 가 실패하고 클립보드가 열린 채 남을 수 있다.

## B. 정한 것 (D175)

| 항목 | 결정 |
|---|---|
| 다시 시도 | 열지 못하면 **5ms 간격으로 최대 0.5초** 다시 시도(`g_cdurOpenRetry`·`g_cdurOpenTimeout`). 첫 시도는 기다리지 않는다 — 기다림은 못 열었을 때만 생긴다. 0.5초 = 잰 최댓값 19ms 의 25배, 붙여넣기가 멈춘 듯 보이지 않을 만큼 |
| 그래도 못 열면 | 전과 같은 오류 `be.clip.open`("클립보드를 열 수 없습니다") |
| 스레드 | `openClip` 이 `runtime.LockOSThread` 하고, 돌려준 닫기 함수가 `CloseClipboard` 뒤에 `UnlockOSThread`. 못 열고 끝날 때도 푼다. 잠금은 겹쳐 걸 수 있어 이미 잠긴 스레드에서 불러도 된다 |
| 범위 | `openClip` 을 쓰는 모든 곳 — `ReadText`·`WriteText`·`Files`(시험의 `writeFileDrop` 도). `HasImage`(열지 않음)·`ImagePNG`(PowerShell)는 그대로 |
| 시험 | 새 시험 2개. 다른 OS 스레드가 **자기 창(메시지 전용 STATIC)으로** 클립보드를 잡는다 — 창 없이(0) 열면 같은 프로세스의 다른 스레드는 막히지 않아 다른 프로그램과 같은 상황이 안 된다(해 보고 확인). ① 60ms 잡아도 `ReadText` 가 기다려 읽음 ② 0.8초 잡으면 약 0.5초에 오류. 잡는 쪽도 쓰기 직후 다른 프로그램과 겹칠 수 있어 1초까지 다시 시도하고, 못 잡으면 Skip |
| 명세 | spec/protocols.md §3 "클립보드(Windows) 세부" 에 "열기" 한 줄 |
| 고르지 않은 안 | 클립보드 시험만 따로 돌리기(`-p 1`·별도 단계) — 원인이 다른 프로그램이라 패키지 하나만 돌려도 실패했고, 앱의 붙여넣기는 그대로 남는다. 시험 쪽에서만 재시도 — 같은 이유 |

---

## C. 적용 순서

작업 위치: **git 저장소 최상위**. 이 계획서는 `cli-manager-cr/docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md` 에 둔다.

### C.0 전제 확인

```powershell
Select-String -Path cli-manager-cr/docs/decisions.md -Pattern '^\| D174 ' | Measure-Object | % Count                  # 1 (2026-12-02-3 적용됨)
Select-String -Path cli-manager-cr/docs/decisions.md -Pattern '^\| D175 ' | Measure-Object | % Count                  # 0 (아직 안 함)
Select-String -Path cli-manager-cr/internal/clipboard/clipboard_windows.go -Pattern 'iTry < 10' | Measure-Object | % Count   # 1 (옛 openClip)
```

### C.1 패치 꺼내기 + 적용 (PowerShell)

```powershell
$plan = 'cli-manager-cr/docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md'
$text = [IO.File]::ReadAllText((Resolve-Path $plan), [Text.Encoding]::UTF8) -replace "`r`n", "`n"
$utf8 = New-Object Text.UTF8Encoding($false)
$rx = [regex]'(?s)<!-- FILE: (?<path>[^ ]+) -->\n~{8}[a-z]*\n(?<body>.*?)\n~{8}\n'
foreach ($m in $rx.Matches($text)) {
  $path = $m.Groups['path'].Value
  [IO.File]::WriteAllText((Join-Path (Get-Location) $path), $m.Groups['body'].Value + "`n", $utf8)
  "{0}  {1}" -f (Get-FileHash $path -Algorithm SHA256).Hash.ToLower(), $path
}
git apply --check --ignore-whitespace ki013-clipboard.patch
git apply --ignore-whitespace ki013-clipboard.patch
Remove-Item ki013-clipboard.patch
git status --short   # 수정 7 (CHANGELOG.md, CLAUDE.md, .claude/known-issues.md, docs/decisions.md, clipboard_windows.go, clipboard_windows_test.go, spec/protocols.md)
```

bash:

```bash
python3 - <<'PY'   # python3 이 Store 별칭뿐인 Windows 는 python
import re, hashlib
t = open('cli-manager-cr/docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md', encoding='utf-8').read().replace('\r\n', '\n')
for m in re.finditer(r'(?s)<!-- FILE: (\S+) -->\n~{8}[a-z]*\n(.*?)\n~{8}\n', t):
    p, body = m.group(1), m.group(2) + '\n'
    open(p, 'w', encoding='utf-8', newline='\n').write(body)
    print(hashlib.sha256(body.encode('utf-8')).hexdigest(), p)
PY
git apply --check --ignore-whitespace ki013-clipboard.patch && git apply --ignore-whitespace ki013-clipboard.patch && rm ki013-clipboard.patch
```

꺼낸 패치의 SHA256 (LF): `64f11bee9f460148d11fe10baf58275783d64b100194d7eb4f835cc13d5aab45`

### C.2 검증

```powershell
cd cli-manager-cr
go build ./... ; go vet ./... ; $env:GOOS='linux'; go vet ./... ; Remove-Item Env:GOOS
go test -race ./...                                                    # 새 시험 TestClipboardWaitsWhileOtherHolds, TestClipboardOpenGivesUp
go test -race -count=100 ./internal/clipboard/                         # KI-013 재현 조건 — 고치기 전에는 100번 중 몇 번씩 실패
```

프런트엔드는 바뀌지 않는다. 앱 빌드(`wails build`)는 붙여넣기를 직접 확인할 때만(§F).

### C.3 (선택) 이 PC 에서 고치기 전 상태를 재현해 보기

클립보드를 보는 프로그램(메신저, Windows 클립보드 기록 `Win+V` 켜짐 등)이 떠 있는 PC 에서, **패치를 적용하기 전에** `go test -count=100 ./internal/clipboard/` → 몇 번 `empty` 로 실패. 그런 프로그램이 없는 PC 에서는 잘 안 나온다. 그때는 아래처럼 다른 프로세스가 클립보드를 계속 읽게 하면 경쟁이 생긴다(원본 PC 에서 고친 뒤 이 상태로 40번 통과):

```powershell
$job = Start-Job { Add-Type -AssemblyName System.Windows.Forms; $end=(Get-Date).AddSeconds(60); while((Get-Date) -lt $end){ try { $null=[System.Windows.Forms.Clipboard]::GetText() } catch {} } }
Start-Sleep 3; go test -count=40 ./internal/clipboard/; Receive-Job $job -Wait; Remove-Job $job
```

---

## D. 파일별 상세

### D.1 `internal/clipboard/clipboard_windows.go` — 열기 재시도 + 스레드 고정

옛 `openClip` 은 `for iTry := 0; iTry < 10; iTry++ { OpenClipboard }` 로 쉬지 않고 10번. 바꾼 뒤: 스레드를 고정하고, 열릴 때까지 5ms 쉬며 0.5초까지. 닫기 함수가 스레드 고정을 푼다.

```diff
diff --git a/cli-manager-cr/internal/clipboard/clipboard_windows.go b/cli-manager-cr/internal/clipboard/clipboard_windows.go
index 9e606f6..22935e7 100644
--- a/cli-manager-cr/internal/clipboard/clipboard_windows.go
+++ b/cli-manager-cr/internal/clipboard/clipboard_windows.go
@@ -8,8 +8,10 @@ import (
 	"encoding/base64"
 	"os"
 	"os/exec"
+	"runtime"
 	"strings"
 	"syscall"
+	"time"
 	"unicode/utf16"
 	"unsafe"
 
@@ -45,14 +47,31 @@ var (
 // ErrNoImage 는 클립보드에 이미지가 없을 때의 오류다.
 var ErrNoImage = i18n.NewError("be.clip.noImage")
 
-// openClip 은 클립보드를 열고 닫는 함수를 돌려준다. 열지 못하면 오류.
+// 클립보드 열기 재시도 (KI-013). 클립보드 기록을 읽는 프로그램(이 PC 에서는 KakaoTalk)이 내용이 바뀔 때마다
+// 클립보드를 잠깐 연다 — 쓰기 직후 다시 열면 열 번에 여섯 번꼴로 막혔고, 막힌 시간은 보통 0.5ms·가장 길게 19ms 였다.
+const (
+	g_cdurOpenRetry   = 5 * time.Millisecond
+	g_cdurOpenTimeout = 500 * time.Millisecond
+)
+
+// openClip 은 클립보드를 열고 닫는 함수를 돌려준다. 다른 프로그램이 열고 있으면 g_cdurOpenTimeout 까지 기다리고, 그래도 못 열면 오류.
+// 열린 클립보드는 연 스레드에 묶이므로(다른 스레드의 CloseClipboard 는 실패한다) 닫을 때까지 고루틴을 OS 스레드에 고정한다.
 func openClip() (func(), error) {
-	for iTry := 0; iTry < 10; iTry++ {
-		r, _, _ := g_procOpenClipboard.Call(0)
-		if r != 0 {
-			return func() { g_procCloseClipboard.Call() }, nil
+	runtime.LockOSThread()
+	tDeadline := time.Now().Add(g_cdurOpenTimeout)
+	for {
+		if r, _, _ := g_procOpenClipboard.Call(0); r != 0 {
+			return func() {
+				g_procCloseClipboard.Call()
+				runtime.UnlockOSThread()
+			}, nil
+		}
+		if time.Now().After(tDeadline) {
+			break
 		}
+		time.Sleep(g_cdurOpenRetry)
 	}
+	runtime.UnlockOSThread()
 	return nil, i18n.NewError("be.clip.open")
 }
 
```

### D.2 `internal/clipboard/clipboard_windows_test.go` — 시험 2개

`holdClipboard`: 다른 OS 스레드가 메시지 전용 창을 만들어 그 창으로 클립보드를 연다(다른 프로그램 흉내). `TestClipboardWaitsWhileOtherHolds`(60ms 잡힘 → 기다려 읽음, 30ms 이상 기다렸는지도 봄), `TestClipboardOpenGivesUp`(0.8초 잡힘 → 0.5~0.75초에 오류). 기존 시험 3개는 그대로.

```diff
diff --git a/cli-manager-cr/internal/clipboard/clipboard_windows_test.go b/cli-manager-cr/internal/clipboard/clipboard_windows_test.go
index 147a75f..3bbaa5c 100644
--- a/cli-manager-cr/internal/clipboard/clipboard_windows_test.go
+++ b/cli-manager-cr/internal/clipboard/clipboard_windows_test.go
@@ -5,9 +5,18 @@ package clipboard
 import (
 	"os"
 	"path/filepath"
+	"runtime"
 	"testing"
 	"time"
 	"unicode/utf16"
+	"unsafe"
+
+	"golang.org/x/sys/windows"
+)
+
+var (
+	g_procCreateWindowExW = g_modUser32.NewProc("CreateWindowExW")
+	g_procDestroyWindow   = g_modUser32.NewProc("DestroyWindow")
 )
 
 // keepUserClipboard 는 시험 전 클립보드 텍스트를 기억했다가 끝나면 되돌린다 (개발 PC 의 클립보드를 망치지 않게).
@@ -92,6 +101,78 @@ func TestClipboardInfoIsFastForText(t *testing.T) {
 	}
 }
 
+// holdClipboard 는 다른 OS 스레드에서 클립보드를 열어 durHold 동안 잡고 있는다 (클립보드 기록 프로그램 흉내, KI-013).
+// 자기 창(메시지 전용)으로 연다 — 창 없이(0) 열면 같은 프로세스의 다른 스레드는 막히지 않아 다른 프로그램과 같은 상황이 안 된다.
+// 잡았으면 true 로 돌아오고(놓을 때까지는 t.Cleanup 이 기다린다), 1초 안에 잡지 못하면 false.
+// 쓰기 직후에는 클립보드 기록 프로그램이 먼저 열고 있을 수 있어 이쪽도 잠깐 다시 시도한다.
+func holdClipboard(t *testing.T, durHold time.Duration) bool {
+	t.Helper()
+	chHeld := make(chan bool, 1)
+	chDone := make(chan struct{})
+	go func() {
+		defer close(chDone)
+		runtime.LockOSThread()
+		defer runtime.UnlockOSThread()
+		const ciHwndMessage = ^uintptr(2) // HWND_MESSAGE = (HWND)-3
+		pszClass, _ := windows.UTF16PtrFromString("STATIC")
+		hWnd, _, _ := g_procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(pszClass)), 0, 0, 0, 0, 0, 0, ciHwndMessage, 0, 0, 0)
+		if hWnd == 0 {
+			chHeld <- false
+			return
+		}
+		defer g_procDestroyWindow.Call(hWnd)
+		for tDeadline := time.Now().Add(time.Second); ; time.Sleep(time.Millisecond) {
+			if r, _, _ := g_procOpenClipboard.Call(hWnd); r != 0 {
+				break
+			}
+			if time.Now().After(tDeadline) {
+				chHeld <- false
+				return
+			}
+		}
+		chHeld <- true
+		time.Sleep(durHold)
+		g_procCloseClipboard.Call()
+	}()
+	t.Cleanup(func() { <-chDone })
+	return <-chHeld
+}
+
+// 다른 프로그램이 클립보드를 잠깐 열고 있어도 읽기는 기다렸다가 성공해야 한다 (KI-013 — 예전에는 바로 실패해 empty 로 판정).
+func TestClipboardWaitsWhileOtherHolds(t *testing.T) {
+	keepUserClipboard(t)
+	want := "held then read"
+	if err := WriteText(want); err != nil {
+		t.Skipf("클립보드를 쓸 수 없는 환경: %v", err)
+	}
+	if !holdClipboard(t, 60*time.Millisecond) {
+		t.Skip("다른 스레드가 클립보드를 잡지 못한 환경")
+	}
+	tStart := time.Now()
+	got, err := ReadText()
+	if err != nil || got != want {
+		t.Fatalf("잡혀 있던 클립보드를 기다려 읽어야 함: %q %v (%v)", got, err, time.Since(tStart))
+	}
+	if durWait := time.Since(tStart); durWait < 30*time.Millisecond {
+		t.Fatalf("다른 스레드가 잡은 동안 기다리지 않음(시험 전제가 깨짐): %v", durWait)
+	}
+}
+
+// 오래 잡혀 있으면 정해진 시간(g_cdurOpenTimeout) 뒤에 오류로 끝나야 한다 (붙여넣기가 멈춰 있지 않게).
+func TestClipboardOpenGivesUp(t *testing.T) {
+	keepUserClipboard(t)
+	if !holdClipboard(t, g_cdurOpenTimeout+300*time.Millisecond) {
+		t.Skip("다른 스레드가 클립보드를 잡지 못한 환경")
+	}
+	tStart := time.Now()
+	if _, err := ReadText(); err == nil {
+		t.Fatalf("다른 스레드가 잡고 있는데 열림 (%v)", time.Since(tStart))
+	}
+	if durWait := time.Since(tStart); durWait < g_cdurOpenTimeout || durWait > g_cdurOpenTimeout+250*time.Millisecond {
+		t.Fatalf("포기까지 걸린 시간: %v (기대 약 %v)", durWait, g_cdurOpenTimeout)
+	}
+}
+
 // 탐색기에서 복사한 파일 목록을 Win32 로 읽고, 디스크에 없는 경로는 뺀다 (한글·공백 경로 포함).
 func TestClipboardFilesFromHDrop(t *testing.T) {
 	keepUserClipboard(t)
```

### D.3 명세 `spec/protocols.md`

```diff
diff --git a/cli-manager-cr/spec/protocols.md b/cli-manager-cr/spec/protocols.md
index 1ff5a54..ab1ce18 100644
--- a/cli-manager-cr/spec/protocols.md
+++ b/cli-manager-cr/spec/protocols.md
@@ -130,6 +130,7 @@
   - 올린 뒤 백그라운드로 **오래된 파일 정리**: 설정 `uploadCleanupDays` > 0 이면 업로드 폴더에서 이름이 `dt-` 로 시작하고 수정 시각이 그 일수보다 오래된 파일만 삭제.
 - **로컬 세션용 저장(saveForPrompt)**: 파일이면 원래 경로를 그대로 돌려준다. 이미지(클립보드/버퍼)면 이 PC 의 업로드 폴더(홈 치환, 권한 소유자 전용으로 생성)에 같은 규칙의 이름(`dt-…`)으로 저장하고 그 경로를 돌려준다. 같은 방식으로 오래된 `tg-` 파일 정리.
 - **클립보드(Windows) 세부**:
+  - 열기: 클립보드 기록을 읽는 다른 프로그램(메신저 등)이 내용이 바뀔 때마다 잠깐 열어 두므로, 열지 못하면 5ms 간격으로 최대 0.5초 다시 시도한다. 그래도 못 열면 오류 "클립보드를 열 수 없습니다"(복사 직후 붙여넣기가 비지 않게, KI-013).
   - 텍스트: 앱 런타임의 클립보드 텍스트 읽기/쓰기.
   - 파일 목록: 탐색기에서 복사한 파일(CF_HDROP 형식)의 경로들. **디스크에 실제로 존재하는 파일만** 남기고, 하나라도 남으면 종류는 `files`. 붙여넣기(Ctrl+V·오른쪽 클릭)마다 판정하므로 별도 프로세스 없이 바로 읽는다(파일 목록 형식이 없으면 클립보드를 열지도 않는다).
   - 이미지 유무: 클립보드에 비트맵(CF_DIB 형식)이 있는지.
```

### D.4 결정·이력·지뢰·인덱스

KI-013 은 ACTIVE 에서 RESOLVED 맨 위로 옮기고 원인을 "추정"에서 "확인"으로 고쳤다. ACTIVE 는 비어 "(없음)".

```diff
diff --git a/cli-manager-cr/docs/decisions.md b/cli-manager-cr/docs/decisions.md
index 915ed5b..02fbf3e 100644
--- a/cli-manager-cr/docs/decisions.md
+++ b/cli-manager-cr/docs/decisions.md
@@ -203,3 +203,4 @@
 | D172 | 2026-12-02 | **접속 때 물은 비밀번호 저장이 키 계정·공통 계정을 덮어쓰지 않게 하고, 이미 바뀐 키 계정을 되돌린다**: 사용자가 [SSH 키 만들기]로 키 A 를 만들고 서버 수정 > 저장된 계정 사용 > A 로 저장한 뒤 접속하자 비밀번호를 물었고(키를 서버에 아직 등록하지 않음), 입력·저장하니 A 가 목록에서 사라졌다 — "공통 비밀번호를 사용하려고 만든 것인데, 없어지면 안 되지 않나?". 원인: `internal/app/ssh_app.go` `saveCredentialForHost` 가 서버에 연결된 계정의 id 로 kind=password·이름=별칭을 저장해 키 A 가 "DC1_MSD02(224) · 비밀번호" 가 됐다(10:55:20). MSP01 의 키 계정(4대 공유)도 10:53:25 에 같은 일. 개인 키는 nil 입력이라 비밀 객체에 남았다. 고침: `saveAskedPassword` — 키 계정이면 저장 안 함 + 공개 키 등록 안내, 다른 서버도 쓰는 비밀번호 계정이면 그대로 두고 새 계정을 이 서버에만 연결, 이 서버만 쓰는 비밀번호 계정이면 갱신(전과 같음). 되돌리기 `repairKeyCreds`(credrepair.go): 볼트가 열릴 때 kind=password + 개인 키 있음 + 인증 key 서버가 씀 → kind=key, 토스트. 문구 4개(10개 언어), Go 시험 4개 | 사용자 선택(AskUserQuestion): "D172 키 계정 덮어쓰기 막기 + 되돌리기". 키 계정 서버에서 물은 비밀번호를 새 계정으로 저장하고 인증을 password 로 바꾸는 안은 고르지 않았다 — 사용자가 고른 키 설정을 말없이 바꾼다. 되돌리기 조건에 "인증 key 서버가 씀"을 넣은 까닭: 서버를 키에서 비밀번호로 바꾸며 같은 계정을 다시 쓴 경우에도 개인 키가 남아 있어 그것만으로는 가릴 수 없다. 되돌린 키 A 의 원래 이름은 남아 있지 않다(볼트 .bak 도 이미 바뀐 뒤). D171(같은 키면 계정 안 나눔)·KI-014(단일 실행)·만든 키 안내는 이번에 하지 않음. 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
 | D173 | 2026-12-02 | **접속 중 안내를 한 줄씩 줄바꿈으로 끝내고, 물은 비밀번호 저장 안내를 셸 출력보다 먼저 낸다**: D172 의 안내 "이 서버는 SSH 키 계정 "samsung-key"을(를) 씁니다. … 다음부" 가 앞뒤로 잘려 보였다(사용자 보고). 원인: 접속 중 안내(Dialer 의 notify)는 받은 글자를 그대로 터미널에 썼고(`pSession.writeOutput`), 비밀번호 저장 안내는 셸을 연 **뒤**에 나왔다. 접속이 끝나면 세션이 "접속 중" 줄을 지우려고 `\r\x1b[2K` 를 쓰는데(session.go, session.md §3), 줄바꿈 없는 긴 안내는 두 줄로 꺾인 상태라 마지막 줄이 지워졌다. 경유 서버·프록시·에이전트 전달 안내도 같은 경로였다. 고침: `session.DialNotice` — 줄바꿈으로 끝나지 않는 안내는 `● ` + 정보 색 + CRLF 로 감싼다(포트 포워딩처럼 이미 꾸민 글은 그대로), Dialer 에 이 함수를 거쳐 넘긴다. `afterSshLogin` 은 셸을 열기 전으로 옮겼다. 시험 1개 | 안내마다 호출하는 쪽에서 감싸는 안은 고르지 않았다(sshconn 의 여러 곳·앞으로 더할 안내 모두 같은 실수를 할 수 있다). 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
 | D174 | 2026-12-02 | **같은 데이터 폴더로는 DariTerm 을 하나만 실행한다(KI-014)**: 앱마다 store.json·vault.json 을 시작할 때 읽어 메모리에 두고 저장할 때 통째로 써서, 같은 폴더로 둘이 뜨면 나중에 쓴 쪽이 다른 쪽 저장을 지웠다(2026-12-02 스토어판 1.2.0 + 새 빌드 → MSD02 계정 연결 사라짐). 사용자 지시 "하나만 뜨도록 수정해줘". Wails v2.17.1 의 `SingleInstanceLock` 을 쓰되, Wails 는 `wails.Run` 안에서(= `app.NewService` 가 데이터를 연 뒤) 검사하므로 `main` 에서 **데이터를 열기 전에** 같은 잠금을 미리 본다(`instance_windows.go` `handOffToRunning`: Wails 와 같은 이름의 뮤텍스를 `OpenMutex` 로 보기만 하고, 있으면 Wails 의 메시지 창 — 메시지 전용 창이라 `FindWindowEx(HWND_MESSAGE)` — 에 같은 모양의 `WM_COPYDATA` 를 보내고 끝남 — 보내기 전에 `AllowSetForegroundWindow(첫 앱 pid)` 로 맨 앞으로 가져올 권한을 넘긴다. 넘기지 않으면 Windows 가 막아 작업 표시줄 아이콘만 깜빡였다(사용자 보고, 시험으로 재현·확인). 첫 앱은 `OnSecondInstanceLaunch` 에서 창을 앞으로(되살리기·보이기·잠깐 항상 위). 잠금 id = `dariterm-` + SHA-256(소문자·정리한 데이터 폴더 경로) 앞 8바이트 — 스토어판·설치판·개발 빌드가 같은 폴더면 하나, `DARITERM_DATA` 로 따로 주면 따로. Windows 밖은 Wails 의 잠금에 맡긴다(데이터를 연 뒤 검사하지만 저장 전에 끝남). 실제 확인: 임시 데이터 폴더로 두 번 실행 → 두 번째가 0.08초에 종료 코드 0, 첫 앱 유지. 다른 창으로 덮은 뒤 두 번째 실행 → 맨 앞 창이 첫 앱(권한 넘기기 전에는 아님) | 여러 프로세스를 허용하며 저장 직전에 다시 읽어 항목 단위로 합치는 안은 고르지 않았다 — store·vault·창 배치·git 동기화·백업을 모두 프로세스 사이에서 맞춰야 하는 큰 작업이고(사용자 질문 "여러 프로세스로 띄우려면 많이 수정해야 하나?"에 며칠 규모로 답함), 탭·창 나누기로 충분하다. 1.2.0 이하가 함께 떠 있는 경우는 막지 못한다(그 버전에 잠금이 없음) — 저장 전 외부 변경 확인은 이번 범위 밖. 계획서 docs/import-plans/2026-12-02-3-single-instance.md |
+| D175 | 2026-12-02 | **클립보드를 열 때 다른 프로그램이 잡고 있으면 잠깐 기다렸다 다시 연다(KI-013)**: 사용자 요청 "KI-013 도 테스트 해서 수정해줘". 재현: `go test -count=100 ./internal/clipboard/` 에서 `TestClipboardInfoIsFastForText` 가 6번 `empty` 로 실패(패키지 하나만 돌려도). 진단: 쓰기 직후 KakaoTalk(클립보드 기록을 읽는 프로그램)이 클립보드를 열어, 다시 열기가 300번 중 186번 막혔다(보통 0.5ms, 가장 길게 19ms, `OpenClipboard` 오류 "Access is denied"). `openClip` 은 쉬지 않고 10번만 다시 시도해 몇 µs 만에 포기했고, `GetInfo` 는 읽기 오류를 "비어 있음"으로 판정했다 — 시험만이 아니라 앱의 붙여넣기(clip.info·clip.read)도 복사 직후에 같은 이유로 빈 결과가 날 수 있었다. 고침(`internal/clipboard/clipboard_windows.go`): 5ms 간격으로 최대 0.5초 다시 시도(`g_cdurOpenRetry`·`g_cdurOpenTimeout`), 열린 클립보드는 연 스레드에 묶이므로 닫을 때까지 `runtime.LockOSThread`. 시험 2개(다른 스레드가 자기 창으로 60ms 잡아도 기다려 읽음, 0.8초 잡으면 약 0.5초에 오류) — 고치기 전 코드에서는 둘 다 실패. 고친 뒤 100번 반복·다른 프로세스가 클립보드를 계속 읽는 동안 40번 반복·`go test ./...` 3번 모두 통과 | 시험만 따로 돌리기(`-p 1`)·시험 쪽 재시도는 고르지 않았다 — 원인이 다른 프로그램이라 `-p 1` 로도 실패했고, 앱의 붙여넣기도 같은 경로를 쓴다. 기다리는 시간은 못 열 때만 생기고 최대 0.5초(붙여넣기가 멈춘 듯 보이지 않을 만큼, 잰 최댓값 19ms 의 25배). 계획서 docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md |
diff --git a/cli-manager-cr/CHANGELOG.md b/cli-manager-cr/CHANGELOG.md
index 0e70c37..1cf3fc6 100644
--- a/cli-manager-cr/CHANGELOG.md
+++ b/cli-manager-cr/CHANGELOG.md
@@ -15,6 +15,7 @@
 - **도움말 본문**을 처음 쓴 원래 글로 바꿨다 — 명령 모음의 "변수", 매크로의 "단축키" 같은 소제목과 예시가 더 들어 있다. 1.2.0 의 "SSH 키 만들기와 서버에 등록", "시리얼 HEX 보기·HEX 보내기·XMODEM" 항목은 그대로다. (D167)
 
 ### 수정
+- 복사한 직후 붙여넣기(오른쪽 클릭·Ctrl+V)가 가끔 아무것도 붙지 않던 문제 — 클립보드 기록을 읽는 다른 프로그램(메신저 등)이 클립보드를 잠깐 잡고 있으면 곧바로 포기했다. 이제 잠깐(최대 0.5초) 기다렸다 읽는다. (D175, KI-013)
 - 접속할 때 터미널에 나오는 안내(경유 서버·프록시·비밀번호 저장 등)가 긴 경우 앞뒤가 잘려 보이던 문제 — 안내마다 `●` 로 시작하는 한 줄로 나온다. (D173)
 - **접속할 때 물은 비밀번호를 "저장"하면, 그 서버가 쓰던 SSH 키 계정이나 여러 서버가 함께 쓰는 공통 계정이 그 서버의 비밀번호 계정으로 바뀌던 문제**: 키 계정이면 저장하지 않고 공개 키 등록을 안내하고, 공통 계정이면 그대로 둔 채 그 서버 전용 계정을 따로 만든다. 이미 바뀐 키 계정은 보관함을 열 때 키 계정으로 되돌리고 알린다. (D172)
 - 도움말 창에서 항목 제목이 본문 소제목만 한 크기(14px)로 작게 보이던 문제. (D167)
diff --git a/cli-manager-cr/.claude/known-issues.md b/cli-manager-cr/.claude/known-issues.md
index 8c5731a..06f597f 100644
--- a/cli-manager-cr/.claude/known-issues.md
+++ b/cli-manager-cr/.claude/known-issues.md
@@ -6,16 +6,7 @@
 
 ## ✅ ACTIVE
 
-### KI-013: 클립보드 시험이 `go test -race ./...` 전체 실행에서 가끔 실패함
-- **Status**: active
-- **Severity**: low (시험만, 앱 동작과 무관)
-- **Module**: internal/clipboard (clipboard_windows_test.go)
-- **Trigger areas**: `go test ./...`·`make test` 전체 실행, 클립보드 코드를 고칠 때
-- **증상**: `TestClipboardInfoIsFastForText` 가 가끔 `텍스트 판정이어야 함: {M_szType:empty …}` 로 실패. 그 패키지만 다시 돌리면 통과한다(2026-11-27, 3번 연속 통과).
-- **원인(추정)**: 시험이 실제 Windows 클립보드를 쓴다. 전체 실행은 패키지를 동시에 돌리므로 다른 시험이나 PC 의 다른 프로그램이 같은 순간 클립보드를 바꾸면 흔들린다.
-- **대처**: 실패하면 `go test -race ./internal/clipboard/` 로 다시 돌려 확인한다. 고치려면 클립보드 시험만 따로(`-p 1` 또는 별도 단계) 돌리게 하거나, 쓰기 직후 읽기를 몇 번 재시도하게 한다.
-- **History**:
-  - 2026-11-27: 다른 작업 폴더의 계획서들(2026-11-27-7·-10·-14)이 "clipboard KI-013 재실행 통과"로 적어 둔 것을 이 저장소에서도 재현해 등록
+(없음)
 
 ## ⏸️ DISMISSED
 
@@ -23,6 +14,18 @@
 
 ## ✔️ RESOLVED
 
+### KI-013: 클립보드 시험이 `go test -race ./...` 전체 실행에서 가끔 실패함
+- **Status**: resolved
+- **Severity**: low (시험이 흔들림 — 조사해 보니 앱의 붙여넣기도 복사 직후 가끔 빈 결과가 날 수 있었다)
+- **Module**: internal/clipboard (clipboard_windows.go `openClip`, clipboard_windows_test.go)
+- **Trigger areas**: `go test ./...`·`make test` 전체 실행, 클립보드 코드를 고칠 때
+- **증상**: `TestClipboardInfoIsFastForText` 가 가끔 `텍스트 판정이어야 함: {M_szType:empty …}` 로 실패. 그 패키지만 다시 돌리면 통과한다(2026-11-27, 3번 연속 통과).
+- **원인(확인)**: 클립보드 기록을 읽는 다른 프로그램(이 PC 에서는 KakaoTalk)이 내용이 바뀔 때마다 클립보드를 잠깐 연다(쓰기 직후 다시 열기가 300번 중 186번 막힘, 보통 0.5ms·가장 길게 19ms). `openClip` 은 쉬지 않고 10번만 다시 시도해 몇 µs 만에 포기했고, `GetInfo` 는 읽기 실패를 empty 로 판정했다. 이 저장소의 다른 시험은 클립보드를 쓰지 않는다(전체 실행과는 무관 — 패키지 하나만 100번 돌려도 6번 실패).
+- **대처**: (D175 로 해결) 클립보드를 0.5초 넘게 잡고 있는 프로그램이 있으면 여전히 실패한다 — 그때는 그 프로그램을 찾아 본다(`GetOpenClipboardWindow` → 프로세스).
+- **History**:
+  - 2026-11-27: 다른 작업 폴더의 계획서들(2026-11-27-7·-10·-14)이 "clipboard KI-013 재실행 통과"로 적어 둔 것을 이 저장소에서도 재현해 등록
+  - 2026-12-02: resolved — D175 `openClip` 이 5ms 간격으로 최대 0.5초 다시 시도하고, 닫을 때까지 OS 스레드에 고정. 시험 2개 추가(다른 스레드가 클립보드를 잡은 상황). 고친 뒤 패키지 100번·경쟁 프로세스와 40번·`go test ./...` 3번 통과. 계획서 docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md
+
 ### KI-014: 같은 데이터 폴더로 DariTerm 을 두 개 띄우면 저장이 서로 지워짐
 - **Status**: resolved
 - **Severity**: high (서버 목록·설정·계정 연결이 말없이 되돌려짐)
diff --git a/cli-manager-cr/CLAUDE.md b/cli-manager-cr/CLAUDE.md
index b190359..cf8520d 100644
--- a/cli-manager-cr/CLAUDE.md
+++ b/cli-manager-cr/CLAUDE.md
@@ -49,7 +49,7 @@
 | [CHANGELOG.md](./CHANGELOG.md) | 버전 이력 (배포할 때마다 한 절) |
 | [.claude/skills/dariterm-release/SKILL.md](./.claude/skills/dariterm-release/SKILL.md) | **배포 절차 skill** (`dariterm-release`): 검증 → 성격별 커밋 → 버전 올림·MSIX·설치 파일 → 배포 문서·스토어 문구·설명서·도움말 → push → 릴리스 저장소 게시(Chrome)·확인 → Partner Center 제출 안내 (1.2.0 배포에서 검증, D161·D166) |
 | [docs/releases/](./docs/releases/1.2.0.md) | 버전별 배포 안내(배포 파일·SHA256·설치·업그레이드·배포 전 확인). 최신 [1.2.0](./docs/releases/1.2.0.md) (D161, 2026-11-28, MSIX + 설치 파일, 같은 날 SSH 키 D162·시리얼 HEX D163·XMODEM D164 를 넣어 다시 만듦 D166, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.1.0](./docs/releases/1.1.0.md) (D123-1, 2026-11-25 에 11-25 변경을 합쳐 다시 만듦 D133, MSIX 만, 2026-11-25 스토어 제출·인증 끝남), 이전 [1.0.0](./docs/releases/1.0.0.md) (D106-1) |
-| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014) |
+| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014). [2026-12-02-4](./docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md): **클립보드를 다른 프로그램이 잠깐 잡고 있으면 최대 0.5초 기다렸다 연다** — 복사 직후 붙여넣기가 가끔 비던 것·클립보드 시험이 흔들리던 것(D175, KI-013) |
 | [docs/host-settings/](./docs/host-settings/README.md) | 빌드 PC 에 설치한 도구(NSIS 등), 라이선스 서명 비밀키 위치, 점검·설치 스크립트 |
 | [.claude/known-issues.md](./.claude/known-issues.md) | 알려진 지뢰 |
 
```

---

## E. 검증 (원본 PC 에서 한 것)

- 작업 폴더 = git 1.2.0 + 2026-12-02-1·2·3 적용 상태. KakaoTalk 이 떠 있는 PC.
- 고치기 전: `go test -count=100 ./internal/clipboard/` → `TestClipboardInfoIsFastForText` 6번 실패(`empty`). 새 시험 2개를 옛 `openClip` 에 돌리면 둘 다 실패(약 4ms 만에 포기).
- 고친 뒤: 같은 명령 100번 실패 0·Skip 0. 다른 프로세스가 클립보드를 60초 동안 약 450만 번 읽는 동안 40번 실패 0. `go test ./...` 3번 모두 통과.
- `go build`·`go vet`(windows·linux) 오류 없음. `-race` 는 이 PC 에 gcc 가 없어 돌리지 못했다 — git 쪽에서 `go test -race` 로 확인한다.
- 패치 자체 시험: 2026-12-02-3 까지 적용한 사본에 이 계획서만 넣고 §C.1 실행 → 원본 PC 와 7개 파일 같음(줄바꿈 제외), 그 사본에서 `go test ./internal/clipboard/` 통과.

## F. 적용 뒤 수동 확인

| # | 조작 | 기대 |
|---|---|---|
| 1 | 메신저(KakaoTalk 등)나 Windows 클립보드 기록(`Win+V`)을 켠 채 DariTerm 세션에서 다른 프로그램의 글자를 복사하고 **곧바로** 오른쪽 클릭(또는 Ctrl+V) — 여러 번 | 매번 붙는다(전에는 가끔 아무것도 안 붙음) |
| 2 | 탐색기에서 파일을 복사하고 곧바로 SFTP 가 열린 SSH 세션에 붙여넣기 | 파일 올리기로 판정(전과 같음) |
| 3 | 터미널에서 글자를 선택해 복사(선택 시 자동 복사) → 메모장에 붙여넣기 | 붙는다(쓰기 쪽도 같은 재시도) |

---

## G. 부록 — 패치 전문

`<!-- FILE: 경로 -->` 다음의 `~~~~~~~~` 사이가 패치 전부다(저장소 최상위 기준). §C.1 로 꺼낸다.

<!-- FILE: ki013-clipboard.patch -->
~~~~~~~~diff
diff --git a/cli-manager-cr/.claude/known-issues.md b/cli-manager-cr/.claude/known-issues.md
index 8c5731a..06f597f 100644
--- a/cli-manager-cr/.claude/known-issues.md
+++ b/cli-manager-cr/.claude/known-issues.md
@@ -6,16 +6,7 @@
 
 ## ✅ ACTIVE
 
-### KI-013: 클립보드 시험이 `go test -race ./...` 전체 실행에서 가끔 실패함
-- **Status**: active
-- **Severity**: low (시험만, 앱 동작과 무관)
-- **Module**: internal/clipboard (clipboard_windows_test.go)
-- **Trigger areas**: `go test ./...`·`make test` 전체 실행, 클립보드 코드를 고칠 때
-- **증상**: `TestClipboardInfoIsFastForText` 가 가끔 `텍스트 판정이어야 함: {M_szType:empty …}` 로 실패. 그 패키지만 다시 돌리면 통과한다(2026-11-27, 3번 연속 통과).
-- **원인(추정)**: 시험이 실제 Windows 클립보드를 쓴다. 전체 실행은 패키지를 동시에 돌리므로 다른 시험이나 PC 의 다른 프로그램이 같은 순간 클립보드를 바꾸면 흔들린다.
-- **대처**: 실패하면 `go test -race ./internal/clipboard/` 로 다시 돌려 확인한다. 고치려면 클립보드 시험만 따로(`-p 1` 또는 별도 단계) 돌리게 하거나, 쓰기 직후 읽기를 몇 번 재시도하게 한다.
-- **History**:
-  - 2026-11-27: 다른 작업 폴더의 계획서들(2026-11-27-7·-10·-14)이 "clipboard KI-013 재실행 통과"로 적어 둔 것을 이 저장소에서도 재현해 등록
+(없음)
 
 ## ⏸️ DISMISSED
 
@@ -23,6 +14,18 @@
 
 ## ✔️ RESOLVED
 
+### KI-013: 클립보드 시험이 `go test -race ./...` 전체 실행에서 가끔 실패함
+- **Status**: resolved
+- **Severity**: low (시험이 흔들림 — 조사해 보니 앱의 붙여넣기도 복사 직후 가끔 빈 결과가 날 수 있었다)
+- **Module**: internal/clipboard (clipboard_windows.go `openClip`, clipboard_windows_test.go)
+- **Trigger areas**: `go test ./...`·`make test` 전체 실행, 클립보드 코드를 고칠 때
+- **증상**: `TestClipboardInfoIsFastForText` 가 가끔 `텍스트 판정이어야 함: {M_szType:empty …}` 로 실패. 그 패키지만 다시 돌리면 통과한다(2026-11-27, 3번 연속 통과).
+- **원인(확인)**: 클립보드 기록을 읽는 다른 프로그램(이 PC 에서는 KakaoTalk)이 내용이 바뀔 때마다 클립보드를 잠깐 연다(쓰기 직후 다시 열기가 300번 중 186번 막힘, 보통 0.5ms·가장 길게 19ms). `openClip` 은 쉬지 않고 10번만 다시 시도해 몇 µs 만에 포기했고, `GetInfo` 는 읽기 실패를 empty 로 판정했다. 이 저장소의 다른 시험은 클립보드를 쓰지 않는다(전체 실행과는 무관 — 패키지 하나만 100번 돌려도 6번 실패).
+- **대처**: (D175 로 해결) 클립보드를 0.5초 넘게 잡고 있는 프로그램이 있으면 여전히 실패한다 — 그때는 그 프로그램을 찾아 본다(`GetOpenClipboardWindow` → 프로세스).
+- **History**:
+  - 2026-11-27: 다른 작업 폴더의 계획서들(2026-11-27-7·-10·-14)이 "clipboard KI-013 재실행 통과"로 적어 둔 것을 이 저장소에서도 재현해 등록
+  - 2026-12-02: resolved — D175 `openClip` 이 5ms 간격으로 최대 0.5초 다시 시도하고, 닫을 때까지 OS 스레드에 고정. 시험 2개 추가(다른 스레드가 클립보드를 잡은 상황). 고친 뒤 패키지 100번·경쟁 프로세스와 40번·`go test ./...` 3번 통과. 계획서 docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md
+
 ### KI-014: 같은 데이터 폴더로 DariTerm 을 두 개 띄우면 저장이 서로 지워짐
 - **Status**: resolved
 - **Severity**: high (서버 목록·설정·계정 연결이 말없이 되돌려짐)
diff --git a/cli-manager-cr/CHANGELOG.md b/cli-manager-cr/CHANGELOG.md
index 0e70c37..1cf3fc6 100644
--- a/cli-manager-cr/CHANGELOG.md
+++ b/cli-manager-cr/CHANGELOG.md
@@ -15,6 +15,7 @@
 - **도움말 본문**을 처음 쓴 원래 글로 바꿨다 — 명령 모음의 "변수", 매크로의 "단축키" 같은 소제목과 예시가 더 들어 있다. 1.2.0 의 "SSH 키 만들기와 서버에 등록", "시리얼 HEX 보기·HEX 보내기·XMODEM" 항목은 그대로다. (D167)
 
 ### 수정
+- 복사한 직후 붙여넣기(오른쪽 클릭·Ctrl+V)가 가끔 아무것도 붙지 않던 문제 — 클립보드 기록을 읽는 다른 프로그램(메신저 등)이 클립보드를 잠깐 잡고 있으면 곧바로 포기했다. 이제 잠깐(최대 0.5초) 기다렸다 읽는다. (D175, KI-013)
 - 접속할 때 터미널에 나오는 안내(경유 서버·프록시·비밀번호 저장 등)가 긴 경우 앞뒤가 잘려 보이던 문제 — 안내마다 `●` 로 시작하는 한 줄로 나온다. (D173)
 - **접속할 때 물은 비밀번호를 "저장"하면, 그 서버가 쓰던 SSH 키 계정이나 여러 서버가 함께 쓰는 공통 계정이 그 서버의 비밀번호 계정으로 바뀌던 문제**: 키 계정이면 저장하지 않고 공개 키 등록을 안내하고, 공통 계정이면 그대로 둔 채 그 서버 전용 계정을 따로 만든다. 이미 바뀐 키 계정은 보관함을 열 때 키 계정으로 되돌리고 알린다. (D172)
 - 도움말 창에서 항목 제목이 본문 소제목만 한 크기(14px)로 작게 보이던 문제. (D167)
diff --git a/cli-manager-cr/CLAUDE.md b/cli-manager-cr/CLAUDE.md
index b190359..cf8520d 100644
--- a/cli-manager-cr/CLAUDE.md
+++ b/cli-manager-cr/CLAUDE.md
@@ -49,7 +49,7 @@
 | [CHANGELOG.md](./CHANGELOG.md) | 버전 이력 (배포할 때마다 한 절) |
 | [.claude/skills/dariterm-release/SKILL.md](./.claude/skills/dariterm-release/SKILL.md) | **배포 절차 skill** (`dariterm-release`): 검증 → 성격별 커밋 → 버전 올림·MSIX·설치 파일 → 배포 문서·스토어 문구·설명서·도움말 → push → 릴리스 저장소 게시(Chrome)·확인 → Partner Center 제출 안내 (1.2.0 배포에서 검증, D161·D166) |
 | [docs/releases/](./docs/releases/1.2.0.md) | 버전별 배포 안내(배포 파일·SHA256·설치·업그레이드·배포 전 확인). 최신 [1.2.0](./docs/releases/1.2.0.md) (D161, 2026-11-28, MSIX + 설치 파일, 같은 날 SSH 키 D162·시리얼 HEX D163·XMODEM D164 를 넣어 다시 만듦 D166, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.1.0](./docs/releases/1.1.0.md) (D123-1, 2026-11-25 에 11-25 변경을 합쳐 다시 만듦 D133, MSIX 만, 2026-11-25 스토어 제출·인증 끝남), 이전 [1.0.0](./docs/releases/1.0.0.md) (D106-1) |
-| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014) |
+| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014). [2026-12-02-4](./docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md): **클립보드를 다른 프로그램이 잠깐 잡고 있으면 최대 0.5초 기다렸다 연다** — 복사 직후 붙여넣기가 가끔 비던 것·클립보드 시험이 흔들리던 것(D175, KI-013) |
 | [docs/host-settings/](./docs/host-settings/README.md) | 빌드 PC 에 설치한 도구(NSIS 등), 라이선스 서명 비밀키 위치, 점검·설치 스크립트 |
 | [.claude/known-issues.md](./.claude/known-issues.md) | 알려진 지뢰 |
 
diff --git a/cli-manager-cr/docs/decisions.md b/cli-manager-cr/docs/decisions.md
index 915ed5b..02fbf3e 100644
--- a/cli-manager-cr/docs/decisions.md
+++ b/cli-manager-cr/docs/decisions.md
@@ -203,3 +203,4 @@
 | D172 | 2026-12-02 | **접속 때 물은 비밀번호 저장이 키 계정·공통 계정을 덮어쓰지 않게 하고, 이미 바뀐 키 계정을 되돌린다**: 사용자가 [SSH 키 만들기]로 키 A 를 만들고 서버 수정 > 저장된 계정 사용 > A 로 저장한 뒤 접속하자 비밀번호를 물었고(키를 서버에 아직 등록하지 않음), 입력·저장하니 A 가 목록에서 사라졌다 — "공통 비밀번호를 사용하려고 만든 것인데, 없어지면 안 되지 않나?". 원인: `internal/app/ssh_app.go` `saveCredentialForHost` 가 서버에 연결된 계정의 id 로 kind=password·이름=별칭을 저장해 키 A 가 "DC1_MSD02(224) · 비밀번호" 가 됐다(10:55:20). MSP01 의 키 계정(4대 공유)도 10:53:25 에 같은 일. 개인 키는 nil 입력이라 비밀 객체에 남았다. 고침: `saveAskedPassword` — 키 계정이면 저장 안 함 + 공개 키 등록 안내, 다른 서버도 쓰는 비밀번호 계정이면 그대로 두고 새 계정을 이 서버에만 연결, 이 서버만 쓰는 비밀번호 계정이면 갱신(전과 같음). 되돌리기 `repairKeyCreds`(credrepair.go): 볼트가 열릴 때 kind=password + 개인 키 있음 + 인증 key 서버가 씀 → kind=key, 토스트. 문구 4개(10개 언어), Go 시험 4개 | 사용자 선택(AskUserQuestion): "D172 키 계정 덮어쓰기 막기 + 되돌리기". 키 계정 서버에서 물은 비밀번호를 새 계정으로 저장하고 인증을 password 로 바꾸는 안은 고르지 않았다 — 사용자가 고른 키 설정을 말없이 바꾼다. 되돌리기 조건에 "인증 key 서버가 씀"을 넣은 까닭: 서버를 키에서 비밀번호로 바꾸며 같은 계정을 다시 쓴 경우에도 개인 키가 남아 있어 그것만으로는 가릴 수 없다. 되돌린 키 A 의 원래 이름은 남아 있지 않다(볼트 .bak 도 이미 바뀐 뒤). D171(같은 키면 계정 안 나눔)·KI-014(단일 실행)·만든 키 안내는 이번에 하지 않음. 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
 | D173 | 2026-12-02 | **접속 중 안내를 한 줄씩 줄바꿈으로 끝내고, 물은 비밀번호 저장 안내를 셸 출력보다 먼저 낸다**: D172 의 안내 "이 서버는 SSH 키 계정 "samsung-key"을(를) 씁니다. … 다음부" 가 앞뒤로 잘려 보였다(사용자 보고). 원인: 접속 중 안내(Dialer 의 notify)는 받은 글자를 그대로 터미널에 썼고(`pSession.writeOutput`), 비밀번호 저장 안내는 셸을 연 **뒤**에 나왔다. 접속이 끝나면 세션이 "접속 중" 줄을 지우려고 `\r\x1b[2K` 를 쓰는데(session.go, session.md §3), 줄바꿈 없는 긴 안내는 두 줄로 꺾인 상태라 마지막 줄이 지워졌다. 경유 서버·프록시·에이전트 전달 안내도 같은 경로였다. 고침: `session.DialNotice` — 줄바꿈으로 끝나지 않는 안내는 `● ` + 정보 색 + CRLF 로 감싼다(포트 포워딩처럼 이미 꾸민 글은 그대로), Dialer 에 이 함수를 거쳐 넘긴다. `afterSshLogin` 은 셸을 열기 전으로 옮겼다. 시험 1개 | 안내마다 호출하는 쪽에서 감싸는 안은 고르지 않았다(sshconn 의 여러 곳·앞으로 더할 안내 모두 같은 실수를 할 수 있다). 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
 | D174 | 2026-12-02 | **같은 데이터 폴더로는 DariTerm 을 하나만 실행한다(KI-014)**: 앱마다 store.json·vault.json 을 시작할 때 읽어 메모리에 두고 저장할 때 통째로 써서, 같은 폴더로 둘이 뜨면 나중에 쓴 쪽이 다른 쪽 저장을 지웠다(2026-12-02 스토어판 1.2.0 + 새 빌드 → MSD02 계정 연결 사라짐). 사용자 지시 "하나만 뜨도록 수정해줘". Wails v2.17.1 의 `SingleInstanceLock` 을 쓰되, Wails 는 `wails.Run` 안에서(= `app.NewService` 가 데이터를 연 뒤) 검사하므로 `main` 에서 **데이터를 열기 전에** 같은 잠금을 미리 본다(`instance_windows.go` `handOffToRunning`: Wails 와 같은 이름의 뮤텍스를 `OpenMutex` 로 보기만 하고, 있으면 Wails 의 메시지 창 — 메시지 전용 창이라 `FindWindowEx(HWND_MESSAGE)` — 에 같은 모양의 `WM_COPYDATA` 를 보내고 끝남 — 보내기 전에 `AllowSetForegroundWindow(첫 앱 pid)` 로 맨 앞으로 가져올 권한을 넘긴다. 넘기지 않으면 Windows 가 막아 작업 표시줄 아이콘만 깜빡였다(사용자 보고, 시험으로 재현·확인). 첫 앱은 `OnSecondInstanceLaunch` 에서 창을 앞으로(되살리기·보이기·잠깐 항상 위). 잠금 id = `dariterm-` + SHA-256(소문자·정리한 데이터 폴더 경로) 앞 8바이트 — 스토어판·설치판·개발 빌드가 같은 폴더면 하나, `DARITERM_DATA` 로 따로 주면 따로. Windows 밖은 Wails 의 잠금에 맡긴다(데이터를 연 뒤 검사하지만 저장 전에 끝남). 실제 확인: 임시 데이터 폴더로 두 번 실행 → 두 번째가 0.08초에 종료 코드 0, 첫 앱 유지. 다른 창으로 덮은 뒤 두 번째 실행 → 맨 앞 창이 첫 앱(권한 넘기기 전에는 아님) | 여러 프로세스를 허용하며 저장 직전에 다시 읽어 항목 단위로 합치는 안은 고르지 않았다 — store·vault·창 배치·git 동기화·백업을 모두 프로세스 사이에서 맞춰야 하는 큰 작업이고(사용자 질문 "여러 프로세스로 띄우려면 많이 수정해야 하나?"에 며칠 규모로 답함), 탭·창 나누기로 충분하다. 1.2.0 이하가 함께 떠 있는 경우는 막지 못한다(그 버전에 잠금이 없음) — 저장 전 외부 변경 확인은 이번 범위 밖. 계획서 docs/import-plans/2026-12-02-3-single-instance.md |
+| D175 | 2026-12-02 | **클립보드를 열 때 다른 프로그램이 잡고 있으면 잠깐 기다렸다 다시 연다(KI-013)**: 사용자 요청 "KI-013 도 테스트 해서 수정해줘". 재현: `go test -count=100 ./internal/clipboard/` 에서 `TestClipboardInfoIsFastForText` 가 6번 `empty` 로 실패(패키지 하나만 돌려도). 진단: 쓰기 직후 KakaoTalk(클립보드 기록을 읽는 프로그램)이 클립보드를 열어, 다시 열기가 300번 중 186번 막혔다(보통 0.5ms, 가장 길게 19ms, `OpenClipboard` 오류 "Access is denied"). `openClip` 은 쉬지 않고 10번만 다시 시도해 몇 µs 만에 포기했고, `GetInfo` 는 읽기 오류를 "비어 있음"으로 판정했다 — 시험만이 아니라 앱의 붙여넣기(clip.info·clip.read)도 복사 직후에 같은 이유로 빈 결과가 날 수 있었다. 고침(`internal/clipboard/clipboard_windows.go`): 5ms 간격으로 최대 0.5초 다시 시도(`g_cdurOpenRetry`·`g_cdurOpenTimeout`), 열린 클립보드는 연 스레드에 묶이므로 닫을 때까지 `runtime.LockOSThread`. 시험 2개(다른 스레드가 자기 창으로 60ms 잡아도 기다려 읽음, 0.8초 잡으면 약 0.5초에 오류) — 고치기 전 코드에서는 둘 다 실패. 고친 뒤 100번 반복·다른 프로세스가 클립보드를 계속 읽는 동안 40번 반복·`go test ./...` 3번 모두 통과 | 시험만 따로 돌리기(`-p 1`)·시험 쪽 재시도는 고르지 않았다 — 원인이 다른 프로그램이라 `-p 1` 로도 실패했고, 앱의 붙여넣기도 같은 경로를 쓴다. 기다리는 시간은 못 열 때만 생기고 최대 0.5초(붙여넣기가 멈춘 듯 보이지 않을 만큼, 잰 최댓값 19ms 의 25배). 계획서 docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md |
diff --git a/cli-manager-cr/internal/clipboard/clipboard_windows.go b/cli-manager-cr/internal/clipboard/clipboard_windows.go
index 9e606f6..22935e7 100644
--- a/cli-manager-cr/internal/clipboard/clipboard_windows.go
+++ b/cli-manager-cr/internal/clipboard/clipboard_windows.go
@@ -8,8 +8,10 @@ import (
 	"encoding/base64"
 	"os"
 	"os/exec"
+	"runtime"
 	"strings"
 	"syscall"
+	"time"
 	"unicode/utf16"
 	"unsafe"
 
@@ -45,14 +47,31 @@ var (
 // ErrNoImage 는 클립보드에 이미지가 없을 때의 오류다.
 var ErrNoImage = i18n.NewError("be.clip.noImage")
 
-// openClip 은 클립보드를 열고 닫는 함수를 돌려준다. 열지 못하면 오류.
+// 클립보드 열기 재시도 (KI-013). 클립보드 기록을 읽는 프로그램(이 PC 에서는 KakaoTalk)이 내용이 바뀔 때마다
+// 클립보드를 잠깐 연다 — 쓰기 직후 다시 열면 열 번에 여섯 번꼴로 막혔고, 막힌 시간은 보통 0.5ms·가장 길게 19ms 였다.
+const (
+	g_cdurOpenRetry   = 5 * time.Millisecond
+	g_cdurOpenTimeout = 500 * time.Millisecond
+)
+
+// openClip 은 클립보드를 열고 닫는 함수를 돌려준다. 다른 프로그램이 열고 있으면 g_cdurOpenTimeout 까지 기다리고, 그래도 못 열면 오류.
+// 열린 클립보드는 연 스레드에 묶이므로(다른 스레드의 CloseClipboard 는 실패한다) 닫을 때까지 고루틴을 OS 스레드에 고정한다.
 func openClip() (func(), error) {
-	for iTry := 0; iTry < 10; iTry++ {
-		r, _, _ := g_procOpenClipboard.Call(0)
-		if r != 0 {
-			return func() { g_procCloseClipboard.Call() }, nil
+	runtime.LockOSThread()
+	tDeadline := time.Now().Add(g_cdurOpenTimeout)
+	for {
+		if r, _, _ := g_procOpenClipboard.Call(0); r != 0 {
+			return func() {
+				g_procCloseClipboard.Call()
+				runtime.UnlockOSThread()
+			}, nil
+		}
+		if time.Now().After(tDeadline) {
+			break
 		}
+		time.Sleep(g_cdurOpenRetry)
 	}
+	runtime.UnlockOSThread()
 	return nil, i18n.NewError("be.clip.open")
 }
 
diff --git a/cli-manager-cr/internal/clipboard/clipboard_windows_test.go b/cli-manager-cr/internal/clipboard/clipboard_windows_test.go
index 147a75f..3bbaa5c 100644
--- a/cli-manager-cr/internal/clipboard/clipboard_windows_test.go
+++ b/cli-manager-cr/internal/clipboard/clipboard_windows_test.go
@@ -5,9 +5,18 @@ package clipboard
 import (
 	"os"
 	"path/filepath"
+	"runtime"
 	"testing"
 	"time"
 	"unicode/utf16"
+	"unsafe"
+
+	"golang.org/x/sys/windows"
+)
+
+var (
+	g_procCreateWindowExW = g_modUser32.NewProc("CreateWindowExW")
+	g_procDestroyWindow   = g_modUser32.NewProc("DestroyWindow")
 )
 
 // keepUserClipboard 는 시험 전 클립보드 텍스트를 기억했다가 끝나면 되돌린다 (개발 PC 의 클립보드를 망치지 않게).
@@ -92,6 +101,78 @@ func TestClipboardInfoIsFastForText(t *testing.T) {
 	}
 }
 
+// holdClipboard 는 다른 OS 스레드에서 클립보드를 열어 durHold 동안 잡고 있는다 (클립보드 기록 프로그램 흉내, KI-013).
+// 자기 창(메시지 전용)으로 연다 — 창 없이(0) 열면 같은 프로세스의 다른 스레드는 막히지 않아 다른 프로그램과 같은 상황이 안 된다.
+// 잡았으면 true 로 돌아오고(놓을 때까지는 t.Cleanup 이 기다린다), 1초 안에 잡지 못하면 false.
+// 쓰기 직후에는 클립보드 기록 프로그램이 먼저 열고 있을 수 있어 이쪽도 잠깐 다시 시도한다.
+func holdClipboard(t *testing.T, durHold time.Duration) bool {
+	t.Helper()
+	chHeld := make(chan bool, 1)
+	chDone := make(chan struct{})
+	go func() {
+		defer close(chDone)
+		runtime.LockOSThread()
+		defer runtime.UnlockOSThread()
+		const ciHwndMessage = ^uintptr(2) // HWND_MESSAGE = (HWND)-3
+		pszClass, _ := windows.UTF16PtrFromString("STATIC")
+		hWnd, _, _ := g_procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(pszClass)), 0, 0, 0, 0, 0, 0, ciHwndMessage, 0, 0, 0)
+		if hWnd == 0 {
+			chHeld <- false
+			return
+		}
+		defer g_procDestroyWindow.Call(hWnd)
+		for tDeadline := time.Now().Add(time.Second); ; time.Sleep(time.Millisecond) {
+			if r, _, _ := g_procOpenClipboard.Call(hWnd); r != 0 {
+				break
+			}
+			if time.Now().After(tDeadline) {
+				chHeld <- false
+				return
+			}
+		}
+		chHeld <- true
+		time.Sleep(durHold)
+		g_procCloseClipboard.Call()
+	}()
+	t.Cleanup(func() { <-chDone })
+	return <-chHeld
+}
+
+// 다른 프로그램이 클립보드를 잠깐 열고 있어도 읽기는 기다렸다가 성공해야 한다 (KI-013 — 예전에는 바로 실패해 empty 로 판정).
+func TestClipboardWaitsWhileOtherHolds(t *testing.T) {
+	keepUserClipboard(t)
+	want := "held then read"
+	if err := WriteText(want); err != nil {
+		t.Skipf("클립보드를 쓸 수 없는 환경: %v", err)
+	}
+	if !holdClipboard(t, 60*time.Millisecond) {
+		t.Skip("다른 스레드가 클립보드를 잡지 못한 환경")
+	}
+	tStart := time.Now()
+	got, err := ReadText()
+	if err != nil || got != want {
+		t.Fatalf("잡혀 있던 클립보드를 기다려 읽어야 함: %q %v (%v)", got, err, time.Since(tStart))
+	}
+	if durWait := time.Since(tStart); durWait < 30*time.Millisecond {
+		t.Fatalf("다른 스레드가 잡은 동안 기다리지 않음(시험 전제가 깨짐): %v", durWait)
+	}
+}
+
+// 오래 잡혀 있으면 정해진 시간(g_cdurOpenTimeout) 뒤에 오류로 끝나야 한다 (붙여넣기가 멈춰 있지 않게).
+func TestClipboardOpenGivesUp(t *testing.T) {
+	keepUserClipboard(t)
+	if !holdClipboard(t, g_cdurOpenTimeout+300*time.Millisecond) {
+		t.Skip("다른 스레드가 클립보드를 잡지 못한 환경")
+	}
+	tStart := time.Now()
+	if _, err := ReadText(); err == nil {
+		t.Fatalf("다른 스레드가 잡고 있는데 열림 (%v)", time.Since(tStart))
+	}
+	if durWait := time.Since(tStart); durWait < g_cdurOpenTimeout || durWait > g_cdurOpenTimeout+250*time.Millisecond {
+		t.Fatalf("포기까지 걸린 시간: %v (기대 약 %v)", durWait, g_cdurOpenTimeout)
+	}
+}
+
 // 탐색기에서 복사한 파일 목록을 Win32 로 읽고, 디스크에 없는 경로는 뺀다 (한글·공백 경로 포함).
 func TestClipboardFilesFromHDrop(t *testing.T) {
 	keepUserClipboard(t)
diff --git a/cli-manager-cr/spec/protocols.md b/cli-manager-cr/spec/protocols.md
index 1ff5a54..ab1ce18 100644
--- a/cli-manager-cr/spec/protocols.md
+++ b/cli-manager-cr/spec/protocols.md
@@ -130,6 +130,7 @@
   - 올린 뒤 백그라운드로 **오래된 파일 정리**: 설정 `uploadCleanupDays` > 0 이면 업로드 폴더에서 이름이 `dt-` 로 시작하고 수정 시각이 그 일수보다 오래된 파일만 삭제.
 - **로컬 세션용 저장(saveForPrompt)**: 파일이면 원래 경로를 그대로 돌려준다. 이미지(클립보드/버퍼)면 이 PC 의 업로드 폴더(홈 치환, 권한 소유자 전용으로 생성)에 같은 규칙의 이름(`dt-…`)으로 저장하고 그 경로를 돌려준다. 같은 방식으로 오래된 `tg-` 파일 정리.
 - **클립보드(Windows) 세부**:
+  - 열기: 클립보드 기록을 읽는 다른 프로그램(메신저 등)이 내용이 바뀔 때마다 잠깐 열어 두므로, 열지 못하면 5ms 간격으로 최대 0.5초 다시 시도한다. 그래도 못 열면 오류 "클립보드를 열 수 없습니다"(복사 직후 붙여넣기가 비지 않게, KI-013).
   - 텍스트: 앱 런타임의 클립보드 텍스트 읽기/쓰기.
   - 파일 목록: 탐색기에서 복사한 파일(CF_HDROP 형식)의 경로들. **디스크에 실제로 존재하는 파일만** 남기고, 하나라도 남으면 종류는 `files`. 붙여넣기(Ctrl+V·오른쪽 클릭)마다 판정하므로 별도 프로세스 없이 바로 읽는다(파일 목록 형식이 없으면 클립보드를 열지도 않는다).
   - 이미지 유무: 클립보드에 비트맵(CF_DIB 형식)이 있는지.
~~~~~~~~

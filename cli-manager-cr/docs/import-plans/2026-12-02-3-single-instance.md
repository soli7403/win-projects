# 2026-12-02-3 같은 데이터 폴더로는 DariTerm 을 하나만 실행 (KI-014)

> 작성: 2026-12-02 · 결정 **D174** · 알려진 지뢰 **KI-014 → resolved** · 적용 대상: git 저장소 1.2.0 에 **2026-12-02-1(도움말) → 2026-12-02-2(SSH 키·계정 묶음) 를 차례로 적용한 상태**
> 이 계획서 하나로 적용할 수 있다. 바뀌는 13개 파일(수정 8 + 새 파일 5)의 패치가 끝의 **부록**에 있고, 꺼내서 `git apply` 하는 명령이 §C 에 있다. 파일마다 바뀌는 내용은 §D 에 모두 보인다.

---

## A. 요청과 원인

- 2026-12-02, 스토어판 DariTerm 1.2.0(11-30 부터 실행)과 새 빌드를 함께 띄운 동안 새 빌드에서 저장한 서버 DC1_MSD02(224) 의 계정 연결이 사라졌다(KI-014 로 등록).
- 원인: 앱마다 `%APPDATA%\DariTerm\data\store.json`·`vault.json` 을 시작할 때 읽어 메모리에 두고, 무엇이든 저장할 때(서버 저장·마지막 접속 시각·창 배치) **메모리의 전체 내용으로 파일을 다시 쓴다**. 다른 앱이 쓴 것을 다시 읽지 않는다. 스토어판(MSIX)도 가상화 없이 같은 파일을 쓴다. 중복 실행을 막는 장치가 없었다(`main.go` 에 단일 실행 잠금 없음).
- 사용자 질문 "DariTerm 과 같은 터미널들은 보통 중복 실행을 허용하나?" → 설정을 파일 하나로 메모리에 두는 앱(MobaXterm 기본, Electron 계열)은 막거나 한 프로세스로 묶고, 허용하는 앱(PuTTY·Xshell·SecureCRT)은 세션을 하나씩 따로 저장한다고 답함. → 사용자 지시 **"하나만 뜨도록 수정해줘."**
- 이어서 "여러 프로세스로 띄우려면 많이 수정해야 하나?" → store·vault·창 배치·git 동기화·백업을 프로세스 사이에서 맞춰야 해 며칠 규모·데이터 위험, 지금은 하나만 + 탭·창 나누기가 맞다고 답함(Wails v2 는 창 하나, 여러 창은 v3 이전 필요).

## B. 정한 것 (D174)

| 항목 | 결정 |
|---|---|
| 범위 | **같은 데이터 폴더당 하나**. 잠금 id = `dariterm-` + SHA-256(소문자·`filepath.Clean` 한 데이터 폴더 경로) 앞 8바이트(16진 16자). 스토어판·설치판·개발 빌드가 같은 폴더면 하나만, `DARITERM_DATA` 로 따로 주면 따로 |
| 두 번째 실행 | 데이터를 **열기 전에** 확인하고, 떠 있는 앱에 알린 뒤 아무것도 열지 않고 끝난다(종료 코드 0) |
| 첫 앱 | 알림을 받으면 창을 앞으로: 되살리기(최소화였으면) · 보이기 · 잠깐 "항상 위" 켰다 끄기(Windows 는 다른 프로세스의 앞으로 가져오기를 막기 때문) |
| 구현 | Wails v2.17.1 `options.SingleInstanceLock{UniqueId, OnSecondInstanceLaunch}`. Wails 는 이 검사를 `wails.Run` 안(= `app.NewService` 가 데이터를 연 뒤)에서 하므로, `main` 에서 **먼저** 같은 잠금을 본다(`handOffToRunning`) |
| Windows 의 미리 보기 | Wails 와 같은 이름: 뮤텍스 `wails-app-{id}sim` 을 `OpenMutex` 로 **열어 보기만**(만들면 첫 앱일 때 Wails 가 "이미 있음"으로 착각한다). 있으면 Wails 의 알림 창(클래스 `wails-app-{id}-sic`, 이름 `wails-app-{id}-siw`, **메시지 전용 창이라 `FindWindowEx(HWND_MESSAGE, …)`** 로 찾음 — `FindWindow` 로는 못 찾는다)에 `WM_COPYDATA`(dwData 1542, `SecondInstanceData` JSON UTF-16)를 보낸다. **보내기 전에 `AllowSetForegroundWindow(첫 앱 pid)`** — Windows 는 뒤에 있는 프로세스가 스스로 맨 앞으로 오는 것을 막고 그 권한은 사용자가 방금 실행한 두 번째 앱에 있다. 이것이 없으면 첫 앱의 `SetForegroundWindow` 가 막혀 **작업 표시줄 아이콘만 깜빡인다**(첫 빌드에서 사용자가 겪음 — "화면을 앞으로 가져오지 못하는데?", "아래줄의 실행되는 아이콘만 색이 변한다"). 첫 앱이 시작하는 중이라 창이 아직 없으면 최대 5초 기다리고, 그래도 없으면 그냥 끝난다(같은 폴더를 두 번째로 열지 않음) |
| 다른 OS | `instance_other.go` 는 아무것도 하지 않고 Wails 의 잠금(Linux D-Bus 등)에 맡긴다 — 데이터를 연 뒤 검사하지만 저장 전에 끝난다 |
| 남는 것 | 이 검사가 없는 **1.2.0 이하**가 먼저 떠 있으면 알아채지 못한다. 저장 직전 외부 변경 확인은 범위 밖 |
| 고르지 않은 안 | 여러 프로세스 허용 + 저장 전 다시 읽어 항목 단위 합치기(A 의 둘째 질문) |

---

## C. 적용 순서

작업 위치: **git 저장소 최상위**. 이 계획서는 `cli-manager-cr/docs/import-plans/2026-12-02-3-single-instance.md` 에 둔다.

### C.0 전제 확인

```powershell
Select-String -Path cli-manager-cr/docs/decisions.md -Pattern '^\| D173 ' | Measure-Object | % Count   # 1 (2026-12-02-2 적용됨)
Select-String -Path cli-manager-cr/main.go -Pattern 'SingleInstanceLock' | Measure-Object | % Count     # 0 (아직 안 함)
Select-String -Path cli-manager-cr/go.mod -Pattern 'wailsapp/wails/v2 v2.17.1'                          # 1줄 (다른 버전이면 §B 의 이름·메시지가 같은지 Wails 소스로 확인)
```

### C.1 패치 꺼내기 + 적용 (PowerShell)

```powershell
$plan = 'cli-manager-cr/docs/import-plans/2026-12-02-3-single-instance.md'
$text = [IO.File]::ReadAllText((Resolve-Path $plan), [Text.Encoding]::UTF8) -replace "`r`n", "`n"
$utf8 = New-Object Text.UTF8Encoding($false)
$rx = [regex]'(?s)<!-- FILE: (?<path>[^ ]+) -->\n~{8}[a-z]*\n(?<body>.*?)\n~{8}\n'
foreach ($m in $rx.Matches($text)) {
  $path = $m.Groups['path'].Value
  [IO.File]::WriteAllText((Join-Path (Get-Location) $path), $m.Groups['body'].Value + "`n", $utf8)
  "{0}  {1}" -f (Get-FileHash $path -Algorithm SHA256).Hash.ToLower(), $path
}
git apply --check --ignore-whitespace single-instance.patch
git apply --ignore-whitespace single-instance.patch
Remove-Item single-instance.patch
git status --short   # 수정 8 + 새 파일 5 (instance.go, instance_windows.go, instance_other.go, instance_test.go, instance_windows_test.go)
```

bash:

```bash
python3 - <<'PY'   # python3 이 Store 별칭뿐인 Windows 는 python
import re, hashlib
t = open('cli-manager-cr/docs/import-plans/2026-12-02-3-single-instance.md', encoding='utf-8').read().replace('\r\n', '\n')
for m in re.finditer(r'(?s)<!-- FILE: (\S+) -->\n~{8}[a-z]*\n(.*?)\n~{8}\n', t):
    p, body = m.group(1), m.group(2) + '\n'
    open(p, 'w', encoding='utf-8', newline='\n').write(body)
    print(hashlib.sha256(body.encode('utf-8')).hexdigest(), p)
PY
git apply --check --ignore-whitespace single-instance.patch && git apply --ignore-whitespace single-instance.patch && rm single-instance.patch
```

꺼낸 패치의 SHA256 (LF): `abfeb97d4327ec0bb9bc2e707c4cc63c2e0556cef1177ef1fdac2837b5d98590`

### C.2 검증

```powershell
cd cli-manager-cr
go build ./... ; go vet ./... ; $env:GOOS='linux'; go vet ./... ; Remove-Item Env:GOOS
go test -race ./...           # 새 시험 TestInstanceLockId, TestHandOffToRunning(Windows)
cd frontend; npx tsc --noEmit; npm test; cd ..    # 도움말만 바뀜, 기대 70개 파일 533개
wails build
```

### C.3 실제 두 번 실행 (원본 PC 에서 한 방법 — 쓰고 있는 앱과 데이터를 건드리지 않게)

```powershell
go run github.com/wailsapp/wails/v2/cmd/wails@v2.17.1 build -o dariterm-sitest.exe   # 또는 wails build -o …
$exe = (Resolve-Path build\bin\dariterm-sitest.exe).Path
$tmp = Join-Path $env:TEMP ("dariterm-si-" + [guid]::NewGuid().ToString('N').Substring(0,8)); New-Item -ItemType Directory $tmp | Out-Null
$env:DARITERM_DATA = $tmp
$p1 = Start-Process $exe -PassThru; Start-Sleep -Seconds 6
$sw = [Diagnostics.Stopwatch]::StartNew(); $p2 = Start-Process $exe -PassThru; $null = $p2.WaitForExit(15000); $sw.Stop()
"첫 앱 살아 있음: $(-not $p1.HasExited) / 두 번째 끝남 $([math]::Round($sw.Elapsed.TotalSeconds,2))초, 코드 $($p2.ExitCode)"
Stop-Process -Id $p1.Id -Force; Remove-Item Env:DARITERM_DATA; Remove-Item -Recurse -Force $tmp; Remove-Item $exe
```

기대: 첫 앱 살아 있음 True, 두 번째는 1초 안에 코드 0 으로 끝남(알림 창을 못 찾으면 약 5초). 원본 PC 결과: **0.08초, 코드 0**.

앞으로 오는지(맨 앞 창의 프로세스가 첫 앱인지) 숫자로 보기 — 첫 앱을 띄우고 다른 창(메모장)으로 덮은 뒤 두 번째 실행:

```powershell
Add-Type @"
using System; using System.Runtime.InteropServices;
public static class Fg { [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
  [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
  public static uint Pid() { uint p; GetWindowThreadProcessId(GetForegroundWindow(), out p); return p; } }
"@
# ($exe, $tmp, DARITERM_DATA 는 위와 같이)
$a = Start-Process $exe -PassThru; Start-Sleep 6
$n = Start-Process notepad.exe -PassThru; Start-Sleep 2
$b = Start-Process $exe -PassThru; $null = $b.WaitForExit(15000); Start-Sleep 2
"맨 앞이 첫 앱: $([Fg]::Pid() -eq $a.Id)"
Stop-Process -Id $n.Id,$a.Id -Force
```

원본 PC 결과: 권한 넘기기 전 빌드 **False**(맨 앞이 다른 창), 넘긴 뒤 **True**.

---

## D. 파일별 상세

### D.1 `main.go` — 데이터를 열기 전 검사, Wails 잠금 설정

```diff
--- a/cli-manager-cr/main.go
+++ b/cli-manager-cr/main.go
@@ -78,6 +78,11 @@
 	if errDir != nil {
 		log.Fatalf("cannot open data folder: %v", errDir)
 	}
+	// 같은 데이터 폴더의 앱이 이미 떠 있으면 그 창을 앞으로 가져오게 알리고 끝낸다 — 데이터를 열기 전에 (D174, KI-014).
+	szLockId := instanceLockId(szDataDir)
+	if handOffToRunning(szLockId) {
+		return
+	}
 	emitter := &Emitter{}
 	pService, errService := app.NewService(szDataDir, emitter)
 	if errService != nil {
@@ -103,7 +108,8 @@
 		AssetServer: &assetserver.Options{
 			Assets: gfsAssets,
 		},
-		Bind: []any{pApp},
+		Bind:               []any{pApp},
+		SingleInstanceLock: singleInstanceLock(szLockId, winHost),
 		OnStartup: func(ctxApp context.Context) {
 			emitter.setContext(ctxApp)
 			winHost.setContext(ctxApp)
```

### D.2 `instance.go` (새 파일) — 잠금 id, Wails 설정, 창 앞으로

```diff
--- /dev/null
+++ b/cli-manager-cr/instance.go
@@ -0,0 +1,50 @@
+package main
+
+import (
+	"crypto/sha256"
+	"encoding/hex"
+	"path/filepath"
+	"strings"
+
+	"github.com/wailsapp/wails/v2/pkg/options"
+	"github.com/wailsapp/wails/v2/pkg/runtime"
+)
+
+// 같은 데이터 폴더로는 DariTerm 을 하나만 실행한다 (spec/behavior/lifecycle.md §1, D174, KI-014).
+// 앱마다 store.json·vault.json 을 시작할 때 읽어 메모리에 두고 저장할 때 통째로 쓰므로,
+// 같은 폴더로 둘이 뜨면 나중에 쓴 쪽이 다른 쪽의 저장을 지운다.
+//
+//   - 잠금 id 는 데이터 폴더 경로에서 만든다: 스토어판·설치판·개발 빌드가 같은 폴더를 쓰면 하나만 뜨고,
+//     DARITERM_DATA 로 폴더를 따로 주면 따로 뜬다.
+//   - 두 번째 실행은 데이터를 열기 **전에** 이미 떠 있는 앱에 알리고 끝난다(handOffToRunning, OS 별 파일).
+//   - 첫 앱은 Wails SingleInstanceLock 으로 그 알림을 받아 창을 앞으로 가져온다(bringToFront).
+
+// instanceLockId 는 데이터 폴더의 잠금 id 다. 대소문자·끝 구분자·`.`/`..` 차이는 같은 폴더로 본다(Windows 경로는 대소문자를 가리지 않는다).
+func instanceLockId(szDataDir string) string {
+	szNorm := strings.ToLower(filepath.Clean(szDataDir))
+	bSum := sha256.Sum256([]byte(szNorm))
+	return "dariterm-" + hex.EncodeToString(bSum[:8])
+}
+
+// singleInstanceLock 은 Wails 에 넘길 잠금 설정이다. 두 번째 실행이 오면 이 앱의 창을 앞으로 가져온다.
+func singleInstanceLock(szLockId string, pWin *lifecycleWindow) *options.SingleInstanceLock {
+	return &options.SingleInstanceLock{
+		UniqueId: szLockId,
+		OnSecondInstanceLaunch: func(options.SecondInstanceData) {
+			pWin.bringToFront()
+		},
+	}
+}
+
+// bringToFront 는 최소화돼 있으면 되살리고, 숨겨져 있으면 보이고, 다른 창 뒤에 있으면 앞으로 가져온다.
+// Windows 는 다른 프로세스가 앞으로 가져오기를 막으므로 잠깐 "항상 위"를 켰다 끈다.
+func (pWin *lifecycleWindow) bringToFront() {
+	ctxApp := pWin.context()
+	if ctxApp == nil {
+		return
+	}
+	runtime.WindowUnminimise(ctxApp)
+	runtime.WindowShow(ctxApp)
+	runtime.WindowSetAlwaysOnTop(ctxApp, true)
+	runtime.WindowSetAlwaysOnTop(ctxApp, false)
+}
```

### D.3 `instance_windows.go` (새 파일) — 떠 있는 앱에 넘겨주기

```diff
--- /dev/null
+++ b/cli-manager-cr/instance_windows.go
@@ -0,0 +1,108 @@
+//go:build windows
+
+package main
+
+import (
+	"encoding/json"
+	"os"
+	"syscall"
+	"time"
+	"unsafe"
+
+	"github.com/wailsapp/wails/v2/pkg/options"
+	"golang.org/x/sys/windows"
+)
+
+// Wails v2 의 단일 실행 잠금과 같은 이름·메시지를 쓴다(wails/v2/internal/frontend/desktop/windows/single_instance.go):
+// 뮤텍스 "wails-app-{id}sim", 메시지 창 클래스 "wails-app-{id}-sic"·이름 "wails-app-{id}-siw",
+// WM_COPYDATA 의 dwData 1542 에 SecondInstanceData JSON(UTF-16).
+const (
+	g_ciWmCopyData          = 0x004A
+	g_cuiSingleInstanceData = 1542
+)
+
+// g_durHandOffWait 는 첫 앱이 막 뜨는 중이라 메시지 창이 아직 없을 때 기다리는 최대 시간이다. 시험에서 줄일 수 있게 변수로 둔다.
+var g_durHandOffWait = 5 * time.Second
+
+var (
+	g_procFindWindowW   = syscall.NewLazyDLL("user32.dll").NewProc("FindWindowW")
+	g_procFindWindowExW = syscall.NewLazyDLL("user32.dll").NewProc("FindWindowExW")
+	g_procSendMessage   = syscall.NewLazyDLL("user32.dll").NewProc("SendMessageW")
+	g_procWindowPid     = syscall.NewLazyDLL("user32.dll").NewProc("GetWindowThreadProcessId")
+	g_procAllowFg       = syscall.NewLazyDLL("user32.dll").NewProc("AllowSetForegroundWindow")
+)
+
+// copyDataStruct 는 COPYDATASTRUCT 다.
+type copyDataStruct struct {
+	dwData uintptr
+	cbData uint32
+	lpData uintptr
+}
+
+// handOffToRunning 은 같은 잠금 id 의 앱이 이미 떠 있으면 그 앱에 알리고 true 를 돌려준다(호출한 쪽은 바로 끝낸다).
+// 뮤텍스는 열어 보기만 한다(만들지 않는다) — 만들면 이 앱이 첫 앱일 때 Wails 의 잠금이 "이미 있음"으로 착각한다.
+// 뮤텍스는 있는데 메시지 창이 아직 없으면(첫 앱이 시작하는 중) 잠깐 기다린다. 끝내 못 찾아도 같은 폴더의 앱이
+// 떠 있는 중이므로 true(두 번째로 데이터를 열지 않는다).
+func handOffToRunning(szLockId string) bool {
+	szBase := "wails-app-" + szLockId
+	hMutex, errOpen := windows.OpenMutex(windows.SYNCHRONIZE, false, windows.StringToUTF16Ptr(szBase+"sim"))
+	if errOpen != nil {
+		return false // 없음(ERROR_FILE_NOT_FOUND) 또는 열 수 없음: 첫 앱으로 뜬다
+	}
+	_ = windows.CloseHandle(hMutex)
+	pszClass := windows.StringToUTF16Ptr(szBase + "-sic")
+	pszWindow := windows.StringToUTF16Ptr(szBase + "-siw")
+	tDeadline := time.Now().Add(g_durHandOffWait)
+	for {
+		hWnd := findMessageWindow(pszClass, pszWindow)
+		if hWnd != 0 {
+			sendSecondInstance(hWnd)
+			return true
+		}
+		if time.Now().After(tDeadline) {
+			return true
+		}
+		time.Sleep(200 * time.Millisecond)
+	}
+}
+
+// g_cuMessageParent 는 HWND_MESSAGE(-3)다. Wails 의 알림 창은 메시지 전용 창이라 FindWindow 로는 찾지 못하고,
+// FindWindowEx 에 이 부모를 줘야 찾는다(Win32 문서). 혹시 모를 경우를 위해 FindWindow 도 한 번 본다.
+const g_cuMessageParent = ^uintptr(2)
+
+// findMessageWindow 는 첫 앱의 알림 창을 찾는다. 없으면 0.
+func findMessageWindow(pszClass *uint16, pszWindow *uint16) uintptr {
+	hWnd, _, _ := g_procFindWindowExW.Call(g_cuMessageParent, 0, uintptr(unsafe.Pointer(pszClass)), uintptr(unsafe.Pointer(pszWindow)))
+	if hWnd != 0 {
+		return hWnd
+	}
+	hWnd, _, _ = g_procFindWindowW.Call(uintptr(unsafe.Pointer(pszClass)), uintptr(unsafe.Pointer(pszWindow)))
+	return hWnd
+}
+
+// sendSecondInstance 는 Wails 가 읽는 모양으로 "두 번째 실행" 알림을 보낸다.
+// 보내기 전에 첫 앱에 "창을 맨 앞으로 가져와도 된다"는 권한을 넘긴다(AllowSetForegroundWindow): Windows 는 뒤에 있는
+// 프로세스가 스스로 맨 앞으로 오는 것을 막고, 그 권한은 사용자가 방금 실행한 이 프로세스에 있다. 넘기지 않으면 첫 앱의
+// SetForegroundWindow 가 막혀 창이 앞으로 오지 않는다(2026-12-02 사용자 보고 "화면을 앞으로 가져오지 못하는데?").
+func sendSecondInstance(hWnd uintptr) {
+	var uiPid uint32
+	if _, _, _ = g_procWindowPid.Call(hWnd, uintptr(unsafe.Pointer(&uiPid))); uiPid != 0 {
+		_, _, _ = g_procAllowFg.Call(uintptr(uiPid))
+	}
+	data := options.SecondInstanceData{Args: os.Args[1:]}
+	data.WorkingDirectory, _ = os.Getwd()
+	bJson, errJson := json.Marshal(data)
+	if errJson != nil {
+		return
+	}
+	slUtf16, errUtf := syscall.UTF16FromString(string(bJson))
+	if errUtf != nil {
+		return
+	}
+	cds := copyDataStruct{
+		dwData: g_cuiSingleInstanceData,
+		cbData: uint32(len(slUtf16) * 2),
+		lpData: uintptr(unsafe.Pointer(&slUtf16[0])),
+	}
+	_, _, _ = g_procSendMessage.Call(hWnd, g_ciWmCopyData, 0, uintptr(unsafe.Pointer(&cds)))
+}
```

### D.4 `instance_other.go` (새 파일)

```diff
--- /dev/null
+++ b/cli-manager-cr/instance_other.go
@@ -0,0 +1,9 @@
+//go:build !windows
+
+package main
+
+// handOffToRunning 은 Windows 밖에서는 아무것도 하지 않는다. 대신 wails.Run 의 SingleInstanceLock(Linux 는 D-Bus,
+// macOS 는 Wails 의 방식)이 두 번째 실행을 막고 첫 앱에 알린다 — 데이터를 연 뒤이지만 저장 전에 끝난다.
+func handOffToRunning(szLockId string) bool {
+	return false
+}
```

### D.5 시험 (새 파일 2개)

```diff
--- /dev/null
+++ b/cli-manager-cr/instance_test.go
@@ -0,0 +1,24 @@
+package main
+
+import (
+	"path/filepath"
+	"strings"
+	"testing"
+)
+
+// 같은 데이터 폴더는 표기가 달라도 같은 잠금 id, 다른 폴더는 다른 id (D174).
+func TestInstanceLockId(t *testing.T) {
+	szDir := filepath.Join("C:", "Users", "kai", "AppData", "Roaming", "DariTerm", "data")
+	szId := instanceLockId(szDir)
+	if !strings.HasPrefix(szId, "dariterm-") || len(szId) != len("dariterm-")+16 {
+		t.Fatalf("id 모양 = %q", szId)
+	}
+	for _, szSame := range []string{strings.ToUpper(szDir), szDir + string(filepath.Separator), filepath.Join(szDir, "x", "..")} {
+		if szGot := instanceLockId(szSame); szGot != szId {
+			t.Errorf("%q → %q, %q 와 같아야 한다", szSame, szGot, szId)
+		}
+	}
+	if instanceLockId(filepath.Join(szDir, "other")) == szId {
+		t.Fatal("다른 폴더는 다른 id 여야 한다")
+	}
+}
--- /dev/null
+++ b/cli-manager-cr/instance_windows_test.go
@@ -0,0 +1,36 @@
+//go:build windows
+
+package main
+
+import (
+	"fmt"
+	"os"
+	"testing"
+	"time"
+
+	"golang.org/x/sys/windows"
+)
+
+// 같은 id 의 앱이 없으면 넘겨주지 않고(첫 앱으로 뜸), 뮤텍스가 있으면(다른 앱이 떠 있거나 뜨는 중) 넘겨준다.
+// 메시지 창이 없어도 기다린 뒤 넘겨준 것으로 본다 — 같은 폴더의 데이터를 두 번째로 열지 않는다 (D174).
+func TestHandOffToRunning(t *testing.T) {
+	szId := fmt.Sprintf("dariterm-test-%d-%d", os.Getpid(), time.Now().UnixNano())
+	if handOffToRunning(szId) {
+		t.Fatal("떠 있는 앱이 없으면 false")
+	}
+	hMutex, errCreate := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr("wails-app-"+szId+"sim"))
+	if errCreate != nil {
+		t.Fatal(errCreate)
+	}
+	defer windows.CloseHandle(hMutex)
+	durSaved := g_durHandOffWait
+	g_durHandOffWait = 300 * time.Millisecond
+	defer func() { g_durHandOffWait = durSaved }()
+	tStart := time.Now()
+	if !handOffToRunning(szId) {
+		t.Fatal("같은 id 의 뮤텍스가 있으면 true")
+	}
+	if time.Since(tStart) > 3*time.Second {
+		t.Fatalf("너무 오래 기다림: %v", time.Since(tStart))
+	}
+}
```

### D.6 명세·도움말

```diff
--- a/cli-manager-cr/spec/behavior/lifecycle.md
+++ b/cli-manager-cr/spec/behavior/lifecycle.md
@@ -3,6 +3,7 @@
 > 작성 방식: 기존 앱 동작 열람. 작성일 2026-11-10. 상태: **draft**.
 
 ## 1. 시작
+0. **한 개만 실행**(2026-12-02, D174 — 전에는 막지 않아, 같은 데이터 폴더로 둘이 뜨면 나중에 저장한 쪽이 store.json 을 통째로 덮어 다른 쪽 저장을 지웠다, KI-014): 데이터 폴더(§1 의 1)를 정한 뒤, **열기 전에** 같은 데이터 폴더로 떠 있는 DariTerm 이 있는지 본다. 있으면 그 앱에 알리고 아무것도 열지 않은 채 바로 끝난다. 알리기 전에 그 앱에 "맨 앞으로 와도 된다"는 권한을 넘긴다(Windows 는 뒤에 있는 앱이 스스로 맨 앞으로 오는 것을 막아, 넘기지 않으면 작업 표시줄 아이콘만 깜빡인다). 알림을 받은 앱은 창을 앞으로 가져온다(최소화돼 있으면 되살리고, 다른 창 뒤에 있으면 맨 앞으로). "같은 데이터 폴더"는 경로를 대소문자·끝 구분자를 무시하고 비교한다 — 스토어판·설치판·개발 빌드도 같은 폴더면 하나만 뜨고, 환경 변수 `DARITERM_DATA` 로 폴더를 따로 주면 따로 뜬다. 이 검사가 없는 이전 버전(1.2.0 이하)이 떠 있으면 알아채지 못한다. 첫 앱이 막 시작하는 중이면 최대 5초 기다렸다가 알리고, 그래도 연락이 안 되면 그냥 끝난다(같은 폴더를 두 번째로 열지 않는다).
 1. 데이터 폴더를 열고(data/sync-backup.md §1) store·vault 를 읽는다. 읽기에 실패하면(깨짐, data/sync-backup.md §1) 앱이 오류를 보이고 시작하지 않는다.
 2. 창을 연다(§4). 시작 후 백그라운드 작업 3개를 돌린다: 자동 잠금 검사(§2), 업데이트 확인(§6), git 동기화 주기(data/sync-backup.md §5.5).
 3. 화면 쪽 시작 흐름은 ui/shell.md §6.
--- a/cli-manager-cr/locales/help/ko.md
+++ b/cli-manager-cr/locales/help/ko.md
@@ -18,6 +18,8 @@
 4. **복구 코드 저장** — 24자리 코드가 **한 번만** 보입니다. 비밀번호를 잊었을 때 이 코드로만 되살릴 수 있으니 안전한 곳에 적어 두세요.
 
 > PuTTY·SecureCRT·Xshell 을 쓰던 PC 라면 저장된 세션을 가져오라고 안내합니다(→ 가져오기).
+
+DariTerm 은 한 번에 하나만 실행됩니다. 이미 떠 있을 때 다시 실행하면 새로 뜨지 않고 떠 있던 창이 앞으로 옵니다 — 두 개가 같은 서버 목록·보관함을 동시에 고치면 한쪽의 변경이 지워지기 때문입니다. 창을 여러 개 쓰려면 탭과 창 나누기를 쓰세요.
 
 ## 화면 둘러보기 {#screen}
 
--- a/cli-manager-cr/locales/help/en.md
+++ b/cli-manager-cr/locales/help/en.md
@@ -18,6 +18,8 @@
 4. **Save the recovery code** — the 24-character code is shown **only once**. It is the only way back if you forget the password, so keep it somewhere safe.
 
 > If this PC used PuTTY, SecureCRT or Xshell, DariTerm offers to import the saved sessions (→ Import).
+
+Only one DariTerm runs at a time. Starting it again while it is open brings the open window to the front instead of starting a second copy — two copies editing the same server list and vault at once would erase each other's changes. Use tabs and split panes for more views.
 
 ## A tour of the window {#screen}
 
```

### D.7 결정·이력·지뢰·인덱스

```diff
--- a/cli-manager-cr/docs/decisions.md
+++ b/cli-manager-cr/docs/decisions.md
@@ -202,3 +202,4 @@
 | D170 | 2026-12-02 | **"저장된 계정 사용"(공유 키 계정)에서도 키 파일 이름을 보이고, 모를 때는 기록하는 방법을 안내한다**: 사용자가 DC1_MSP01(215) 에서 "저장된 계정 사용"으로 키 계정을 골라 [저장하고 연결]했더니 다시 열어도 "저장된 키 사용 중" 그대로였다(1.2.0 을 끄고 새 앱만으로도). D168 규칙상 공유 계정이면 keyFile 을 비우고 화면에도 이름을 보이지 않았다. 계정의 파일 이름 = 그 계정을 쓰는 서버 중 keyFile 이 있는 첫 서버의 값(`lib/hostSave.ts` `credKeyFile`), 없으면 key.matchFile(D169). 공유 모드에서 키 계정을 고르면 드롭다운 아래에 "저장된 키 파일: {이름}", 저장하면 이 서버 keyFile 로. 이 서버 전용 모드도 같은 계정을 쓰는 다른 서버의 이름을 쓴다. 이름을 모르면 안내 문구 2개(10개 언어: `host.keyOwnUnknown`·`host.keySharedUnknown`). 시험 화면 3개 | 계정별 이름을 볼트 항목이나 store.json 의 새 최상위 키에 두는 안은 고르지 않았다(볼트는 원래 앱 호환 형식, 새 최상위 키는 동기화·백업 범위를 따로 정해야 함) — 서버 keyFile 에서 모으면 동기화도 그대로 따라간다. MSP01 의 키는 기능 전(09:30)에 ~/.ssh 밖에서 고른 것이라 이름을 알 곳이 없어, 한 번 다시 골라야 한다(안내가 그 방법을 보인다). 조사 중 확인: 1.2.0(스토어판)과 새 앱을 함께 띄우면 나중에 쓴 쪽이 store.json 을 통째로 덮어 MSD02 의 계정 연결이 끊겼다 — 단일 실행 잠금은 별도. 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
 | D172 | 2026-12-02 | **접속 때 물은 비밀번호 저장이 키 계정·공통 계정을 덮어쓰지 않게 하고, 이미 바뀐 키 계정을 되돌린다**: 사용자가 [SSH 키 만들기]로 키 A 를 만들고 서버 수정 > 저장된 계정 사용 > A 로 저장한 뒤 접속하자 비밀번호를 물었고(키를 서버에 아직 등록하지 않음), 입력·저장하니 A 가 목록에서 사라졌다 — "공통 비밀번호를 사용하려고 만든 것인데, 없어지면 안 되지 않나?". 원인: `internal/app/ssh_app.go` `saveCredentialForHost` 가 서버에 연결된 계정의 id 로 kind=password·이름=별칭을 저장해 키 A 가 "DC1_MSD02(224) · 비밀번호" 가 됐다(10:55:20). MSP01 의 키 계정(4대 공유)도 10:53:25 에 같은 일. 개인 키는 nil 입력이라 비밀 객체에 남았다. 고침: `saveAskedPassword` — 키 계정이면 저장 안 함 + 공개 키 등록 안내, 다른 서버도 쓰는 비밀번호 계정이면 그대로 두고 새 계정을 이 서버에만 연결, 이 서버만 쓰는 비밀번호 계정이면 갱신(전과 같음). 되돌리기 `repairKeyCreds`(credrepair.go): 볼트가 열릴 때 kind=password + 개인 키 있음 + 인증 key 서버가 씀 → kind=key, 토스트. 문구 4개(10개 언어), Go 시험 4개 | 사용자 선택(AskUserQuestion): "D172 키 계정 덮어쓰기 막기 + 되돌리기". 키 계정 서버에서 물은 비밀번호를 새 계정으로 저장하고 인증을 password 로 바꾸는 안은 고르지 않았다 — 사용자가 고른 키 설정을 말없이 바꾼다. 되돌리기 조건에 "인증 key 서버가 씀"을 넣은 까닭: 서버를 키에서 비밀번호로 바꾸며 같은 계정을 다시 쓴 경우에도 개인 키가 남아 있어 그것만으로는 가릴 수 없다. 되돌린 키 A 의 원래 이름은 남아 있지 않다(볼트 .bak 도 이미 바뀐 뒤). D171(같은 키면 계정 안 나눔)·KI-014(단일 실행)·만든 키 안내는 이번에 하지 않음. 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
 | D173 | 2026-12-02 | **접속 중 안내를 한 줄씩 줄바꿈으로 끝내고, 물은 비밀번호 저장 안내를 셸 출력보다 먼저 낸다**: D172 의 안내 "이 서버는 SSH 키 계정 "samsung-key"을(를) 씁니다. … 다음부" 가 앞뒤로 잘려 보였다(사용자 보고). 원인: 접속 중 안내(Dialer 의 notify)는 받은 글자를 그대로 터미널에 썼고(`pSession.writeOutput`), 비밀번호 저장 안내는 셸을 연 **뒤**에 나왔다. 접속이 끝나면 세션이 "접속 중" 줄을 지우려고 `\r\x1b[2K` 를 쓰는데(session.go, session.md §3), 줄바꿈 없는 긴 안내는 두 줄로 꺾인 상태라 마지막 줄이 지워졌다. 경유 서버·프록시·에이전트 전달 안내도 같은 경로였다. 고침: `session.DialNotice` — 줄바꿈으로 끝나지 않는 안내는 `● ` + 정보 색 + CRLF 로 감싼다(포트 포워딩처럼 이미 꾸민 글은 그대로), Dialer 에 이 함수를 거쳐 넘긴다. `afterSshLogin` 은 셸을 열기 전으로 옮겼다. 시험 1개 | 안내마다 호출하는 쪽에서 감싸는 안은 고르지 않았다(sshconn 의 여러 곳·앞으로 더할 안내 모두 같은 실수를 할 수 있다). 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
+| D174 | 2026-12-02 | **같은 데이터 폴더로는 DariTerm 을 하나만 실행한다(KI-014)**: 앱마다 store.json·vault.json 을 시작할 때 읽어 메모리에 두고 저장할 때 통째로 써서, 같은 폴더로 둘이 뜨면 나중에 쓴 쪽이 다른 쪽 저장을 지웠다(2026-12-02 스토어판 1.2.0 + 새 빌드 → MSD02 계정 연결 사라짐). 사용자 지시 "하나만 뜨도록 수정해줘". Wails v2.17.1 의 `SingleInstanceLock` 을 쓰되, Wails 는 `wails.Run` 안에서(= `app.NewService` 가 데이터를 연 뒤) 검사하므로 `main` 에서 **데이터를 열기 전에** 같은 잠금을 미리 본다(`instance_windows.go` `handOffToRunning`: Wails 와 같은 이름의 뮤텍스를 `OpenMutex` 로 보기만 하고, 있으면 Wails 의 메시지 창 — 메시지 전용 창이라 `FindWindowEx(HWND_MESSAGE)` — 에 같은 모양의 `WM_COPYDATA` 를 보내고 끝남 — 보내기 전에 `AllowSetForegroundWindow(첫 앱 pid)` 로 맨 앞으로 가져올 권한을 넘긴다. 넘기지 않으면 Windows 가 막아 작업 표시줄 아이콘만 깜빡였다(사용자 보고, 시험으로 재현·확인). 첫 앱은 `OnSecondInstanceLaunch` 에서 창을 앞으로(되살리기·보이기·잠깐 항상 위). 잠금 id = `dariterm-` + SHA-256(소문자·정리한 데이터 폴더 경로) 앞 8바이트 — 스토어판·설치판·개발 빌드가 같은 폴더면 하나, `DARITERM_DATA` 로 따로 주면 따로. Windows 밖은 Wails 의 잠금에 맡긴다(데이터를 연 뒤 검사하지만 저장 전에 끝남). 실제 확인: 임시 데이터 폴더로 두 번 실행 → 두 번째가 0.08초에 종료 코드 0, 첫 앱 유지. 다른 창으로 덮은 뒤 두 번째 실행 → 맨 앞 창이 첫 앱(권한 넘기기 전에는 아님) | 여러 프로세스를 허용하며 저장 직전에 다시 읽어 항목 단위로 합치는 안은 고르지 않았다 — store·vault·창 배치·git 동기화·백업을 모두 프로세스 사이에서 맞춰야 하는 큰 작업이고(사용자 질문 "여러 프로세스로 띄우려면 많이 수정해야 하나?"에 며칠 규모로 답함), 탭·창 나누기로 충분하다. 1.2.0 이하가 함께 떠 있는 경우는 막지 못한다(그 버전에 잠금이 없음) — 저장 전 외부 변경 확인은 이번 범위 밖. 계획서 docs/import-plans/2026-12-02-3-single-instance.md |
--- a/cli-manager-cr/CHANGELOG.md
+++ b/cli-manager-cr/CHANGELOG.md
@@ -8,6 +8,7 @@
 ## 미배포 (2026-12-02 작업분, 버전 미정)
 
 ### 새 기능
+- **DariTerm 은 한 번에 하나만 실행된다**: 이미 떠 있을 때 다시 실행하면 떠 있던 창이 앞으로 온다. 두 개가 함께 떠서 서버 목록·보관함의 변경이 서로 지워지던 문제를 막는다(이 버전부터 — 1.2.0 이하와 함께 띄우는 경우는 막지 못한다). (D174, KI-014)
 - **서버 편집 > 로그인에서 고른 키 파일 이름이 보인다**: [키 파일 선택]으로 고른 파일이 "저장된 키 파일: id_ed25519" 처럼 버튼 옆에 남아, 다시 열어도 어떤 키를 골랐는지 알 수 있다. 가져오기로 넣은 키도 파일 이름이 남는다. 이 기능 전에 저장한 서버는 `.ssh` 폴더에서 같은 키가 든 파일을 찾아 이름을 보여 주고, 저장하면 기억한다. "저장된 계정 사용"으로 키 계정을 골라도 그 계정의 파일 이름이 보인다. 이름을 모를 때는 기록하는 방법을 안내한다. (D168·D169·D170)
 
 ### 바뀐 것
--- a/cli-manager-cr/.claude/known-issues.md
+++ b/cli-manager-cr/.claude/known-issues.md
@@ -5,17 +5,6 @@
 ---
 
 ## ✅ ACTIVE
-
-### KI-014: 같은 데이터 폴더로 DariTerm 을 두 개 띄우면 저장이 서로 지워짐
-- **Status**: active
-- **Severity**: high (서버 목록·설정·계정 연결이 말없이 되돌려짐)
-- **Module**: main.go(단일 실행 잠금 없음), internal/store(store.go — 메모리의 전체 목록을 통째로 씀), internal/vault
-- **Trigger areas**: 스토어판·설치판·개발 빌드를 함께 띄울 때, 앱 시작·저장·창 배치 저장, 데이터 파일(store.json·vault.json)을 다루는 코드
-- **증상**: 한 앱에서 고친 서버 설정이 나중에 다시 열면 예전 값으로 돌아가 있다. 2026-12-02: 스토어판 1.2.0(11-30 부터 실행)과 새 빌드를 함께 띄운 동안 새 빌드에서 저장한 DC1_MSD02(224) 의 계정 연결이 사라졌다(store.json = 비밀번호·계정 없음, 볼트에는 10:19:58 의 비밀번호 항목이 연결 없이 남음).
-- **원인**: 앱마다 `%APPDATA%\DariTerm\data\store.json`(스토어판도 가상화 없이 같은 파일)을 시작할 때 읽어 메모리에 두고, 무엇이든 저장할 때(서버 저장·마지막 접속 시각·창 배치) 메모리의 전체 내용으로 파일을 다시 쓴다. 다른 앱이 쓴 내용을 다시 읽지 않는다. Wails 단일 실행 잠금(SingleInstanceLock)을 쓰지 않는다.
-- **대처**: DariTerm 은 하나만 띄운다(작업 관리자에서 `dariterm.exe` 가 하나인지, 스토어판 경로 `C:\Program Files\WindowsApps\…` 가 함께 떠 있지 않은지 확인). 고치려면 ① 같은 데이터 폴더당 한 개만 실행(두 번째 실행은 기존 창을 앞으로) ② 쓰기 전에 파일이 밖에서 바뀌었는지 보고 다시 읽기. 이미 배포된 1.2.0 은 ① 이 없어 ② 가 있어야 섞여 떠도 덜 잃는다.
-- **History**:
-  - 2026-12-02: D168~D170 확인 중 발견(계획서 2026-12-02-2-ssh-key-account §A — D170 조사). 사용자에게 보고하고 수정 제안 — 답 대기
 
 ### KI-013: 클립보드 시험이 `go test -race ./...` 전체 실행에서 가끔 실패함
 - **Status**: active
@@ -33,6 +22,18 @@
 (없음)
 
 ## ✔️ RESOLVED
+
+### KI-014: 같은 데이터 폴더로 DariTerm 을 두 개 띄우면 저장이 서로 지워짐
+- **Status**: resolved
+- **Severity**: high (서버 목록·설정·계정 연결이 말없이 되돌려짐)
+- **Module**: main.go(단일 실행 잠금 없음), internal/store(store.go — 메모리의 전체 목록을 통째로 씀), internal/vault
+- **Trigger areas**: 스토어판·설치판·개발 빌드를 함께 띄울 때, 앱 시작·저장·창 배치 저장, 데이터 파일(store.json·vault.json)을 다루는 코드
+- **증상**: 한 앱에서 고친 서버 설정이 나중에 다시 열면 예전 값으로 돌아가 있다. 2026-12-02: 스토어판 1.2.0(11-30 부터 실행)과 새 빌드를 함께 띄운 동안 새 빌드에서 저장한 DC1_MSD02(224) 의 계정 연결이 사라졌다(store.json = 비밀번호·계정 없음, 볼트에는 10:19:58 의 비밀번호 항목이 연결 없이 남음).
+- **원인**: 앱마다 `%APPDATA%\DariTerm\data\store.json`(스토어판도 가상화 없이 같은 파일)을 시작할 때 읽어 메모리에 두고, 무엇이든 저장할 때(서버 저장·마지막 접속 시각·창 배치) 메모리의 전체 내용으로 파일을 다시 쓴다. 다른 앱이 쓴 내용을 다시 읽지 않는다. Wails 단일 실행 잠금(SingleInstanceLock)을 쓰지 않는다.
+- **대처**: DariTerm 은 하나만 띄운다(작업 관리자에서 `dariterm.exe` 가 하나인지, 스토어판 경로 `C:\Program Files\WindowsApps\…` 가 함께 떠 있지 않은지 확인). 고치려면 ① 같은 데이터 폴더당 한 개만 실행(두 번째 실행은 기존 창을 앞으로) ② 쓰기 전에 파일이 밖에서 바뀌었는지 보고 다시 읽기. 이미 배포된 1.2.0 은 ① 이 없어 ② 가 있어야 섞여 떠도 덜 잃는다.
+- **History**:
+  - 2026-12-02: D168~D170 확인 중 발견(계획서 2026-12-02-2-ssh-key-account §A — D170 조사). 사용자에게 보고하고 수정 제안 — 답 대기
+  - 2026-12-02: resolved — D174 같은 데이터 폴더로는 하나만 실행(Wails SingleInstanceLock + 데이터를 열기 전 검사, 다시 실행하면 기존 창을 앞으로). 남는 것: 이 검사가 없는 1.2.0 이하와 함께 띄우는 경우는 막지 못한다(그 앱이 먼저 떠 있으면 새 앱이 알아채지 못함). 계획서 docs/import-plans/2026-12-02-3-single-instance.md
 
 ### KI-015: 접속 때 물은 비밀번호를 저장하면 키 계정·공통 계정이 그 서버의 비밀번호 계정으로 바뀜
 - **Status**: resolved
--- a/cli-manager-cr/CLAUDE.md
+++ b/cli-manager-cr/CLAUDE.md
@@ -49,7 +49,7 @@
 | [CHANGELOG.md](./CHANGELOG.md) | 버전 이력 (배포할 때마다 한 절) |
 | [.claude/skills/dariterm-release/SKILL.md](./.claude/skills/dariterm-release/SKILL.md) | **배포 절차 skill** (`dariterm-release`): 검증 → 성격별 커밋 → 버전 올림·MSIX·설치 파일 → 배포 문서·스토어 문구·설명서·도움말 → push → 릴리스 저장소 게시(Chrome)·확인 → Partner Center 제출 안내 (1.2.0 배포에서 검증, D161·D166) |
 | [docs/releases/](./docs/releases/1.2.0.md) | 버전별 배포 안내(배포 파일·SHA256·설치·업그레이드·배포 전 확인). 최신 [1.2.0](./docs/releases/1.2.0.md) (D161, 2026-11-28, MSIX + 설치 파일, 같은 날 SSH 키 D162·시리얼 HEX D163·XMODEM D164 를 넣어 다시 만듦 D166, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.1.0](./docs/releases/1.1.0.md) (D123-1, 2026-11-25 에 11-25 변경을 합쳐 다시 만듦 D133, MSIX 만, 2026-11-25 스토어 제출·인증 끝남), 이전 [1.0.0](./docs/releases/1.0.0.md) (D106-1) |
-| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173) |
+| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014) |
 | [docs/host-settings/](./docs/host-settings/README.md) | 빌드 PC 에 설치한 도구(NSIS 등), 라이선스 서명 비밀키 위치, 점검·설치 스크립트 |
 | [.claude/known-issues.md](./.claude/known-issues.md) | 알려진 지뢰 |
 
```

---

## E. 검증 (원본 PC 에서 한 것)

- 작업 폴더 = git 1.2.0 + 2026-12-02-1·2 적용 상태.
- `go build`·`go vet`(windows·linux) 오류 없음, `go test ./...` 20개 패키지 통과(새 시험 2개). `-race` 는 gcc 없음.
- `npx tsc --noEmit` 오류 없음, vitest 70개 파일 533개.
- 실제 두 번 실행(§C.3): 두 번째가 0.08초에 종료 코드 0, 첫 앱 유지. 다른 창으로 덮은 뒤 두 번째 실행: 맨 앞 창이 첫 앱 — `AllowSetForegroundWindow` 넣기 전 False, 넣은 뒤 True. 쓰고 있던 다른 DariTerm(다른 데이터 폴더·이전 빌드)은 영향 없음.
- 패치 자체 시험: git 사본 + -1·-2 를 계획서대로 적용한 사본에 이 계획서만 넣고 §C.1 실행 → 원본 PC 와 13개 파일 같음(줄바꿈 제외).

## F. 적용 뒤 수동 확인

| # | 조작 | 기대 |
|---|---|---|
| 1 | DariTerm 실행 → 다른 프로그램 창을 앞에 둔 채 바탕 화면 바로 가기·시작 메뉴로 한 번 더 실행 | 새 창이 뜨지 않고 떠 있던 창이 맨 앞으로(작업 표시줄 아이콘만 깜빡이면 실패) |
| 2 | 1 에서 떠 있던 창을 최소화한 뒤 다시 실행 | 창이 되살아나 맨 앞으로 |
| 3 | 작업 관리자 | `dariterm.exe` 가 하나 |
| 4 | `DARITERM_DATA` 를 다른 폴더로 주고 실행 | 따로 하나 더 뜸(다른 데이터) |
| 5 | (참고) 1.2.0 스토어판이 먼저 떠 있을 때 새 버전 실행 | 둘 다 뜬다 — 이전 버전에는 잠금이 없다. 스토어판을 끄고 쓴다 |

---

## G. 부록 — 패치 전문

`<!-- FILE: 경로 -->` 다음의 `~~~~~~~~` 사이가 패치 전부다(저장소 최상위 기준). §C.1 로 꺼낸다.

<!-- FILE: single-instance.patch -->
~~~~~~~~diff
--- a/cli-manager-cr/.claude/known-issues.md
+++ b/cli-manager-cr/.claude/known-issues.md
@@ -5,17 +5,6 @@
 ---
 
 ## ✅ ACTIVE
-
-### KI-014: 같은 데이터 폴더로 DariTerm 을 두 개 띄우면 저장이 서로 지워짐
-- **Status**: active
-- **Severity**: high (서버 목록·설정·계정 연결이 말없이 되돌려짐)
-- **Module**: main.go(단일 실행 잠금 없음), internal/store(store.go — 메모리의 전체 목록을 통째로 씀), internal/vault
-- **Trigger areas**: 스토어판·설치판·개발 빌드를 함께 띄울 때, 앱 시작·저장·창 배치 저장, 데이터 파일(store.json·vault.json)을 다루는 코드
-- **증상**: 한 앱에서 고친 서버 설정이 나중에 다시 열면 예전 값으로 돌아가 있다. 2026-12-02: 스토어판 1.2.0(11-30 부터 실행)과 새 빌드를 함께 띄운 동안 새 빌드에서 저장한 DC1_MSD02(224) 의 계정 연결이 사라졌다(store.json = 비밀번호·계정 없음, 볼트에는 10:19:58 의 비밀번호 항목이 연결 없이 남음).
-- **원인**: 앱마다 `%APPDATA%\DariTerm\data\store.json`(스토어판도 가상화 없이 같은 파일)을 시작할 때 읽어 메모리에 두고, 무엇이든 저장할 때(서버 저장·마지막 접속 시각·창 배치) 메모리의 전체 내용으로 파일을 다시 쓴다. 다른 앱이 쓴 내용을 다시 읽지 않는다. Wails 단일 실행 잠금(SingleInstanceLock)을 쓰지 않는다.
-- **대처**: DariTerm 은 하나만 띄운다(작업 관리자에서 `dariterm.exe` 가 하나인지, 스토어판 경로 `C:\Program Files\WindowsApps\…` 가 함께 떠 있지 않은지 확인). 고치려면 ① 같은 데이터 폴더당 한 개만 실행(두 번째 실행은 기존 창을 앞으로) ② 쓰기 전에 파일이 밖에서 바뀌었는지 보고 다시 읽기. 이미 배포된 1.2.0 은 ① 이 없어 ② 가 있어야 섞여 떠도 덜 잃는다.
-- **History**:
-  - 2026-12-02: D168~D170 확인 중 발견(계획서 2026-12-02-2-ssh-key-account §A — D170 조사). 사용자에게 보고하고 수정 제안 — 답 대기
 
 ### KI-013: 클립보드 시험이 `go test -race ./...` 전체 실행에서 가끔 실패함
 - **Status**: active
@@ -33,6 +22,18 @@
 (없음)
 
 ## ✔️ RESOLVED
+
+### KI-014: 같은 데이터 폴더로 DariTerm 을 두 개 띄우면 저장이 서로 지워짐
+- **Status**: resolved
+- **Severity**: high (서버 목록·설정·계정 연결이 말없이 되돌려짐)
+- **Module**: main.go(단일 실행 잠금 없음), internal/store(store.go — 메모리의 전체 목록을 통째로 씀), internal/vault
+- **Trigger areas**: 스토어판·설치판·개발 빌드를 함께 띄울 때, 앱 시작·저장·창 배치 저장, 데이터 파일(store.json·vault.json)을 다루는 코드
+- **증상**: 한 앱에서 고친 서버 설정이 나중에 다시 열면 예전 값으로 돌아가 있다. 2026-12-02: 스토어판 1.2.0(11-30 부터 실행)과 새 빌드를 함께 띄운 동안 새 빌드에서 저장한 DC1_MSD02(224) 의 계정 연결이 사라졌다(store.json = 비밀번호·계정 없음, 볼트에는 10:19:58 의 비밀번호 항목이 연결 없이 남음).
+- **원인**: 앱마다 `%APPDATA%\DariTerm\data\store.json`(스토어판도 가상화 없이 같은 파일)을 시작할 때 읽어 메모리에 두고, 무엇이든 저장할 때(서버 저장·마지막 접속 시각·창 배치) 메모리의 전체 내용으로 파일을 다시 쓴다. 다른 앱이 쓴 내용을 다시 읽지 않는다. Wails 단일 실행 잠금(SingleInstanceLock)을 쓰지 않는다.
+- **대처**: DariTerm 은 하나만 띄운다(작업 관리자에서 `dariterm.exe` 가 하나인지, 스토어판 경로 `C:\Program Files\WindowsApps\…` 가 함께 떠 있지 않은지 확인). 고치려면 ① 같은 데이터 폴더당 한 개만 실행(두 번째 실행은 기존 창을 앞으로) ② 쓰기 전에 파일이 밖에서 바뀌었는지 보고 다시 읽기. 이미 배포된 1.2.0 은 ① 이 없어 ② 가 있어야 섞여 떠도 덜 잃는다.
+- **History**:
+  - 2026-12-02: D168~D170 확인 중 발견(계획서 2026-12-02-2-ssh-key-account §A — D170 조사). 사용자에게 보고하고 수정 제안 — 답 대기
+  - 2026-12-02: resolved — D174 같은 데이터 폴더로는 하나만 실행(Wails SingleInstanceLock + 데이터를 열기 전 검사, 다시 실행하면 기존 창을 앞으로). 남는 것: 이 검사가 없는 1.2.0 이하와 함께 띄우는 경우는 막지 못한다(그 앱이 먼저 떠 있으면 새 앱이 알아채지 못함). 계획서 docs/import-plans/2026-12-02-3-single-instance.md
 
 ### KI-015: 접속 때 물은 비밀번호를 저장하면 키 계정·공통 계정이 그 서버의 비밀번호 계정으로 바뀜
 - **Status**: resolved
--- a/cli-manager-cr/CHANGELOG.md
+++ b/cli-manager-cr/CHANGELOG.md
@@ -8,6 +8,7 @@
 ## 미배포 (2026-12-02 작업분, 버전 미정)
 
 ### 새 기능
+- **DariTerm 은 한 번에 하나만 실행된다**: 이미 떠 있을 때 다시 실행하면 떠 있던 창이 앞으로 온다. 두 개가 함께 떠서 서버 목록·보관함의 변경이 서로 지워지던 문제를 막는다(이 버전부터 — 1.2.0 이하와 함께 띄우는 경우는 막지 못한다). (D174, KI-014)
 - **서버 편집 > 로그인에서 고른 키 파일 이름이 보인다**: [키 파일 선택]으로 고른 파일이 "저장된 키 파일: id_ed25519" 처럼 버튼 옆에 남아, 다시 열어도 어떤 키를 골랐는지 알 수 있다. 가져오기로 넣은 키도 파일 이름이 남는다. 이 기능 전에 저장한 서버는 `.ssh` 폴더에서 같은 키가 든 파일을 찾아 이름을 보여 주고, 저장하면 기억한다. "저장된 계정 사용"으로 키 계정을 골라도 그 계정의 파일 이름이 보인다. 이름을 모를 때는 기록하는 방법을 안내한다. (D168·D169·D170)
 
 ### 바뀐 것
--- a/cli-manager-cr/CLAUDE.md
+++ b/cli-manager-cr/CLAUDE.md
@@ -49,7 +49,7 @@
 | [CHANGELOG.md](./CHANGELOG.md) | 버전 이력 (배포할 때마다 한 절) |
 | [.claude/skills/dariterm-release/SKILL.md](./.claude/skills/dariterm-release/SKILL.md) | **배포 절차 skill** (`dariterm-release`): 검증 → 성격별 커밋 → 버전 올림·MSIX·설치 파일 → 배포 문서·스토어 문구·설명서·도움말 → push → 릴리스 저장소 게시(Chrome)·확인 → Partner Center 제출 안내 (1.2.0 배포에서 검증, D161·D166) |
 | [docs/releases/](./docs/releases/1.2.0.md) | 버전별 배포 안내(배포 파일·SHA256·설치·업그레이드·배포 전 확인). 최신 [1.2.0](./docs/releases/1.2.0.md) (D161, 2026-11-28, MSIX + 설치 파일, 같은 날 SSH 키 D162·시리얼 HEX D163·XMODEM D164 를 넣어 다시 만듦 D166, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.1.0](./docs/releases/1.1.0.md) (D123-1, 2026-11-25 에 11-25 변경을 합쳐 다시 만듦 D133, MSIX 만, 2026-11-25 스토어 제출·인증 끝남), 이전 [1.0.0](./docs/releases/1.0.0.md) (D106-1) |
-| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173) |
+| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014) |
 | [docs/host-settings/](./docs/host-settings/README.md) | 빌드 PC 에 설치한 도구(NSIS 등), 라이선스 서명 비밀키 위치, 점검·설치 스크립트 |
 | [.claude/known-issues.md](./.claude/known-issues.md) | 알려진 지뢰 |
 
--- a/cli-manager-cr/docs/decisions.md
+++ b/cli-manager-cr/docs/decisions.md
@@ -202,3 +202,4 @@
 | D170 | 2026-12-02 | **"저장된 계정 사용"(공유 키 계정)에서도 키 파일 이름을 보이고, 모를 때는 기록하는 방법을 안내한다**: 사용자가 DC1_MSP01(215) 에서 "저장된 계정 사용"으로 키 계정을 골라 [저장하고 연결]했더니 다시 열어도 "저장된 키 사용 중" 그대로였다(1.2.0 을 끄고 새 앱만으로도). D168 규칙상 공유 계정이면 keyFile 을 비우고 화면에도 이름을 보이지 않았다. 계정의 파일 이름 = 그 계정을 쓰는 서버 중 keyFile 이 있는 첫 서버의 값(`lib/hostSave.ts` `credKeyFile`), 없으면 key.matchFile(D169). 공유 모드에서 키 계정을 고르면 드롭다운 아래에 "저장된 키 파일: {이름}", 저장하면 이 서버 keyFile 로. 이 서버 전용 모드도 같은 계정을 쓰는 다른 서버의 이름을 쓴다. 이름을 모르면 안내 문구 2개(10개 언어: `host.keyOwnUnknown`·`host.keySharedUnknown`). 시험 화면 3개 | 계정별 이름을 볼트 항목이나 store.json 의 새 최상위 키에 두는 안은 고르지 않았다(볼트는 원래 앱 호환 형식, 새 최상위 키는 동기화·백업 범위를 따로 정해야 함) — 서버 keyFile 에서 모으면 동기화도 그대로 따라간다. MSP01 의 키는 기능 전(09:30)에 ~/.ssh 밖에서 고른 것이라 이름을 알 곳이 없어, 한 번 다시 골라야 한다(안내가 그 방법을 보인다). 조사 중 확인: 1.2.0(스토어판)과 새 앱을 함께 띄우면 나중에 쓴 쪽이 store.json 을 통째로 덮어 MSD02 의 계정 연결이 끊겼다 — 단일 실행 잠금은 별도. 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
 | D172 | 2026-12-02 | **접속 때 물은 비밀번호 저장이 키 계정·공통 계정을 덮어쓰지 않게 하고, 이미 바뀐 키 계정을 되돌린다**: 사용자가 [SSH 키 만들기]로 키 A 를 만들고 서버 수정 > 저장된 계정 사용 > A 로 저장한 뒤 접속하자 비밀번호를 물었고(키를 서버에 아직 등록하지 않음), 입력·저장하니 A 가 목록에서 사라졌다 — "공통 비밀번호를 사용하려고 만든 것인데, 없어지면 안 되지 않나?". 원인: `internal/app/ssh_app.go` `saveCredentialForHost` 가 서버에 연결된 계정의 id 로 kind=password·이름=별칭을 저장해 키 A 가 "DC1_MSD02(224) · 비밀번호" 가 됐다(10:55:20). MSP01 의 키 계정(4대 공유)도 10:53:25 에 같은 일. 개인 키는 nil 입력이라 비밀 객체에 남았다. 고침: `saveAskedPassword` — 키 계정이면 저장 안 함 + 공개 키 등록 안내, 다른 서버도 쓰는 비밀번호 계정이면 그대로 두고 새 계정을 이 서버에만 연결, 이 서버만 쓰는 비밀번호 계정이면 갱신(전과 같음). 되돌리기 `repairKeyCreds`(credrepair.go): 볼트가 열릴 때 kind=password + 개인 키 있음 + 인증 key 서버가 씀 → kind=key, 토스트. 문구 4개(10개 언어), Go 시험 4개 | 사용자 선택(AskUserQuestion): "D172 키 계정 덮어쓰기 막기 + 되돌리기". 키 계정 서버에서 물은 비밀번호를 새 계정으로 저장하고 인증을 password 로 바꾸는 안은 고르지 않았다 — 사용자가 고른 키 설정을 말없이 바꾼다. 되돌리기 조건에 "인증 key 서버가 씀"을 넣은 까닭: 서버를 키에서 비밀번호로 바꾸며 같은 계정을 다시 쓴 경우에도 개인 키가 남아 있어 그것만으로는 가릴 수 없다. 되돌린 키 A 의 원래 이름은 남아 있지 않다(볼트 .bak 도 이미 바뀐 뒤). D171(같은 키면 계정 안 나눔)·KI-014(단일 실행)·만든 키 안내는 이번에 하지 않음. 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
 | D173 | 2026-12-02 | **접속 중 안내를 한 줄씩 줄바꿈으로 끝내고, 물은 비밀번호 저장 안내를 셸 출력보다 먼저 낸다**: D172 의 안내 "이 서버는 SSH 키 계정 "samsung-key"을(를) 씁니다. … 다음부" 가 앞뒤로 잘려 보였다(사용자 보고). 원인: 접속 중 안내(Dialer 의 notify)는 받은 글자를 그대로 터미널에 썼고(`pSession.writeOutput`), 비밀번호 저장 안내는 셸을 연 **뒤**에 나왔다. 접속이 끝나면 세션이 "접속 중" 줄을 지우려고 `\r\x1b[2K` 를 쓰는데(session.go, session.md §3), 줄바꿈 없는 긴 안내는 두 줄로 꺾인 상태라 마지막 줄이 지워졌다. 경유 서버·프록시·에이전트 전달 안내도 같은 경로였다. 고침: `session.DialNotice` — 줄바꿈으로 끝나지 않는 안내는 `● ` + 정보 색 + CRLF 로 감싼다(포트 포워딩처럼 이미 꾸민 글은 그대로), Dialer 에 이 함수를 거쳐 넘긴다. `afterSshLogin` 은 셸을 열기 전으로 옮겼다. 시험 1개 | 안내마다 호출하는 쪽에서 감싸는 안은 고르지 않았다(sshconn 의 여러 곳·앞으로 더할 안내 모두 같은 실수를 할 수 있다). 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
+| D174 | 2026-12-02 | **같은 데이터 폴더로는 DariTerm 을 하나만 실행한다(KI-014)**: 앱마다 store.json·vault.json 을 시작할 때 읽어 메모리에 두고 저장할 때 통째로 써서, 같은 폴더로 둘이 뜨면 나중에 쓴 쪽이 다른 쪽 저장을 지웠다(2026-12-02 스토어판 1.2.0 + 새 빌드 → MSD02 계정 연결 사라짐). 사용자 지시 "하나만 뜨도록 수정해줘". Wails v2.17.1 의 `SingleInstanceLock` 을 쓰되, Wails 는 `wails.Run` 안에서(= `app.NewService` 가 데이터를 연 뒤) 검사하므로 `main` 에서 **데이터를 열기 전에** 같은 잠금을 미리 본다(`instance_windows.go` `handOffToRunning`: Wails 와 같은 이름의 뮤텍스를 `OpenMutex` 로 보기만 하고, 있으면 Wails 의 메시지 창 — 메시지 전용 창이라 `FindWindowEx(HWND_MESSAGE)` — 에 같은 모양의 `WM_COPYDATA` 를 보내고 끝남 — 보내기 전에 `AllowSetForegroundWindow(첫 앱 pid)` 로 맨 앞으로 가져올 권한을 넘긴다. 넘기지 않으면 Windows 가 막아 작업 표시줄 아이콘만 깜빡였다(사용자 보고, 시험으로 재현·확인). 첫 앱은 `OnSecondInstanceLaunch` 에서 창을 앞으로(되살리기·보이기·잠깐 항상 위). 잠금 id = `dariterm-` + SHA-256(소문자·정리한 데이터 폴더 경로) 앞 8바이트 — 스토어판·설치판·개발 빌드가 같은 폴더면 하나, `DARITERM_DATA` 로 따로 주면 따로. Windows 밖은 Wails 의 잠금에 맡긴다(데이터를 연 뒤 검사하지만 저장 전에 끝남). 실제 확인: 임시 데이터 폴더로 두 번 실행 → 두 번째가 0.08초에 종료 코드 0, 첫 앱 유지. 다른 창으로 덮은 뒤 두 번째 실행 → 맨 앞 창이 첫 앱(권한 넘기기 전에는 아님) | 여러 프로세스를 허용하며 저장 직전에 다시 읽어 항목 단위로 합치는 안은 고르지 않았다 — store·vault·창 배치·git 동기화·백업을 모두 프로세스 사이에서 맞춰야 하는 큰 작업이고(사용자 질문 "여러 프로세스로 띄우려면 많이 수정해야 하나?"에 며칠 규모로 답함), 탭·창 나누기로 충분하다. 1.2.0 이하가 함께 떠 있는 경우는 막지 못한다(그 버전에 잠금이 없음) — 저장 전 외부 변경 확인은 이번 범위 밖. 계획서 docs/import-plans/2026-12-02-3-single-instance.md |
--- /dev/null
+++ b/cli-manager-cr/instance.go
@@ -0,0 +1,50 @@
+package main
+
+import (
+	"crypto/sha256"
+	"encoding/hex"
+	"path/filepath"
+	"strings"
+
+	"github.com/wailsapp/wails/v2/pkg/options"
+	"github.com/wailsapp/wails/v2/pkg/runtime"
+)
+
+// 같은 데이터 폴더로는 DariTerm 을 하나만 실행한다 (spec/behavior/lifecycle.md §1, D174, KI-014).
+// 앱마다 store.json·vault.json 을 시작할 때 읽어 메모리에 두고 저장할 때 통째로 쓰므로,
+// 같은 폴더로 둘이 뜨면 나중에 쓴 쪽이 다른 쪽의 저장을 지운다.
+//
+//   - 잠금 id 는 데이터 폴더 경로에서 만든다: 스토어판·설치판·개발 빌드가 같은 폴더를 쓰면 하나만 뜨고,
+//     DARITERM_DATA 로 폴더를 따로 주면 따로 뜬다.
+//   - 두 번째 실행은 데이터를 열기 **전에** 이미 떠 있는 앱에 알리고 끝난다(handOffToRunning, OS 별 파일).
+//   - 첫 앱은 Wails SingleInstanceLock 으로 그 알림을 받아 창을 앞으로 가져온다(bringToFront).
+
+// instanceLockId 는 데이터 폴더의 잠금 id 다. 대소문자·끝 구분자·`.`/`..` 차이는 같은 폴더로 본다(Windows 경로는 대소문자를 가리지 않는다).
+func instanceLockId(szDataDir string) string {
+	szNorm := strings.ToLower(filepath.Clean(szDataDir))
+	bSum := sha256.Sum256([]byte(szNorm))
+	return "dariterm-" + hex.EncodeToString(bSum[:8])
+}
+
+// singleInstanceLock 은 Wails 에 넘길 잠금 설정이다. 두 번째 실행이 오면 이 앱의 창을 앞으로 가져온다.
+func singleInstanceLock(szLockId string, pWin *lifecycleWindow) *options.SingleInstanceLock {
+	return &options.SingleInstanceLock{
+		UniqueId: szLockId,
+		OnSecondInstanceLaunch: func(options.SecondInstanceData) {
+			pWin.bringToFront()
+		},
+	}
+}
+
+// bringToFront 는 최소화돼 있으면 되살리고, 숨겨져 있으면 보이고, 다른 창 뒤에 있으면 앞으로 가져온다.
+// Windows 는 다른 프로세스가 앞으로 가져오기를 막으므로 잠깐 "항상 위"를 켰다 끈다.
+func (pWin *lifecycleWindow) bringToFront() {
+	ctxApp := pWin.context()
+	if ctxApp == nil {
+		return
+	}
+	runtime.WindowUnminimise(ctxApp)
+	runtime.WindowShow(ctxApp)
+	runtime.WindowSetAlwaysOnTop(ctxApp, true)
+	runtime.WindowSetAlwaysOnTop(ctxApp, false)
+}
--- /dev/null
+++ b/cli-manager-cr/instance_other.go
@@ -0,0 +1,9 @@
+//go:build !windows
+
+package main
+
+// handOffToRunning 은 Windows 밖에서는 아무것도 하지 않는다. 대신 wails.Run 의 SingleInstanceLock(Linux 는 D-Bus,
+// macOS 는 Wails 의 방식)이 두 번째 실행을 막고 첫 앱에 알린다 — 데이터를 연 뒤이지만 저장 전에 끝난다.
+func handOffToRunning(szLockId string) bool {
+	return false
+}
--- /dev/null
+++ b/cli-manager-cr/instance_test.go
@@ -0,0 +1,24 @@
+package main
+
+import (
+	"path/filepath"
+	"strings"
+	"testing"
+)
+
+// 같은 데이터 폴더는 표기가 달라도 같은 잠금 id, 다른 폴더는 다른 id (D174).
+func TestInstanceLockId(t *testing.T) {
+	szDir := filepath.Join("C:", "Users", "kai", "AppData", "Roaming", "DariTerm", "data")
+	szId := instanceLockId(szDir)
+	if !strings.HasPrefix(szId, "dariterm-") || len(szId) != len("dariterm-")+16 {
+		t.Fatalf("id 모양 = %q", szId)
+	}
+	for _, szSame := range []string{strings.ToUpper(szDir), szDir + string(filepath.Separator), filepath.Join(szDir, "x", "..")} {
+		if szGot := instanceLockId(szSame); szGot != szId {
+			t.Errorf("%q → %q, %q 와 같아야 한다", szSame, szGot, szId)
+		}
+	}
+	if instanceLockId(filepath.Join(szDir, "other")) == szId {
+		t.Fatal("다른 폴더는 다른 id 여야 한다")
+	}
+}
--- /dev/null
+++ b/cli-manager-cr/instance_windows.go
@@ -0,0 +1,108 @@
+//go:build windows
+
+package main
+
+import (
+	"encoding/json"
+	"os"
+	"syscall"
+	"time"
+	"unsafe"
+
+	"github.com/wailsapp/wails/v2/pkg/options"
+	"golang.org/x/sys/windows"
+)
+
+// Wails v2 의 단일 실행 잠금과 같은 이름·메시지를 쓴다(wails/v2/internal/frontend/desktop/windows/single_instance.go):
+// 뮤텍스 "wails-app-{id}sim", 메시지 창 클래스 "wails-app-{id}-sic"·이름 "wails-app-{id}-siw",
+// WM_COPYDATA 의 dwData 1542 에 SecondInstanceData JSON(UTF-16).
+const (
+	g_ciWmCopyData          = 0x004A
+	g_cuiSingleInstanceData = 1542
+)
+
+// g_durHandOffWait 는 첫 앱이 막 뜨는 중이라 메시지 창이 아직 없을 때 기다리는 최대 시간이다. 시험에서 줄일 수 있게 변수로 둔다.
+var g_durHandOffWait = 5 * time.Second
+
+var (
+	g_procFindWindowW   = syscall.NewLazyDLL("user32.dll").NewProc("FindWindowW")
+	g_procFindWindowExW = syscall.NewLazyDLL("user32.dll").NewProc("FindWindowExW")
+	g_procSendMessage   = syscall.NewLazyDLL("user32.dll").NewProc("SendMessageW")
+	g_procWindowPid     = syscall.NewLazyDLL("user32.dll").NewProc("GetWindowThreadProcessId")
+	g_procAllowFg       = syscall.NewLazyDLL("user32.dll").NewProc("AllowSetForegroundWindow")
+)
+
+// copyDataStruct 는 COPYDATASTRUCT 다.
+type copyDataStruct struct {
+	dwData uintptr
+	cbData uint32
+	lpData uintptr
+}
+
+// handOffToRunning 은 같은 잠금 id 의 앱이 이미 떠 있으면 그 앱에 알리고 true 를 돌려준다(호출한 쪽은 바로 끝낸다).
+// 뮤텍스는 열어 보기만 한다(만들지 않는다) — 만들면 이 앱이 첫 앱일 때 Wails 의 잠금이 "이미 있음"으로 착각한다.
+// 뮤텍스는 있는데 메시지 창이 아직 없으면(첫 앱이 시작하는 중) 잠깐 기다린다. 끝내 못 찾아도 같은 폴더의 앱이
+// 떠 있는 중이므로 true(두 번째로 데이터를 열지 않는다).
+func handOffToRunning(szLockId string) bool {
+	szBase := "wails-app-" + szLockId
+	hMutex, errOpen := windows.OpenMutex(windows.SYNCHRONIZE, false, windows.StringToUTF16Ptr(szBase+"sim"))
+	if errOpen != nil {
+		return false // 없음(ERROR_FILE_NOT_FOUND) 또는 열 수 없음: 첫 앱으로 뜬다
+	}
+	_ = windows.CloseHandle(hMutex)
+	pszClass := windows.StringToUTF16Ptr(szBase + "-sic")
+	pszWindow := windows.StringToUTF16Ptr(szBase + "-siw")
+	tDeadline := time.Now().Add(g_durHandOffWait)
+	for {
+		hWnd := findMessageWindow(pszClass, pszWindow)
+		if hWnd != 0 {
+			sendSecondInstance(hWnd)
+			return true
+		}
+		if time.Now().After(tDeadline) {
+			return true
+		}
+		time.Sleep(200 * time.Millisecond)
+	}
+}
+
+// g_cuMessageParent 는 HWND_MESSAGE(-3)다. Wails 의 알림 창은 메시지 전용 창이라 FindWindow 로는 찾지 못하고,
+// FindWindowEx 에 이 부모를 줘야 찾는다(Win32 문서). 혹시 모를 경우를 위해 FindWindow 도 한 번 본다.
+const g_cuMessageParent = ^uintptr(2)
+
+// findMessageWindow 는 첫 앱의 알림 창을 찾는다. 없으면 0.
+func findMessageWindow(pszClass *uint16, pszWindow *uint16) uintptr {
+	hWnd, _, _ := g_procFindWindowExW.Call(g_cuMessageParent, 0, uintptr(unsafe.Pointer(pszClass)), uintptr(unsafe.Pointer(pszWindow)))
+	if hWnd != 0 {
+		return hWnd
+	}
+	hWnd, _, _ = g_procFindWindowW.Call(uintptr(unsafe.Pointer(pszClass)), uintptr(unsafe.Pointer(pszWindow)))
+	return hWnd
+}
+
+// sendSecondInstance 는 Wails 가 읽는 모양으로 "두 번째 실행" 알림을 보낸다.
+// 보내기 전에 첫 앱에 "창을 맨 앞으로 가져와도 된다"는 권한을 넘긴다(AllowSetForegroundWindow): Windows 는 뒤에 있는
+// 프로세스가 스스로 맨 앞으로 오는 것을 막고, 그 권한은 사용자가 방금 실행한 이 프로세스에 있다. 넘기지 않으면 첫 앱의
+// SetForegroundWindow 가 막혀 창이 앞으로 오지 않는다(2026-12-02 사용자 보고 "화면을 앞으로 가져오지 못하는데?").
+func sendSecondInstance(hWnd uintptr) {
+	var uiPid uint32
+	if _, _, _ = g_procWindowPid.Call(hWnd, uintptr(unsafe.Pointer(&uiPid))); uiPid != 0 {
+		_, _, _ = g_procAllowFg.Call(uintptr(uiPid))
+	}
+	data := options.SecondInstanceData{Args: os.Args[1:]}
+	data.WorkingDirectory, _ = os.Getwd()
+	bJson, errJson := json.Marshal(data)
+	if errJson != nil {
+		return
+	}
+	slUtf16, errUtf := syscall.UTF16FromString(string(bJson))
+	if errUtf != nil {
+		return
+	}
+	cds := copyDataStruct{
+		dwData: g_cuiSingleInstanceData,
+		cbData: uint32(len(slUtf16) * 2),
+		lpData: uintptr(unsafe.Pointer(&slUtf16[0])),
+	}
+	_, _, _ = g_procSendMessage.Call(hWnd, g_ciWmCopyData, 0, uintptr(unsafe.Pointer(&cds)))
+}
--- /dev/null
+++ b/cli-manager-cr/instance_windows_test.go
@@ -0,0 +1,36 @@
+//go:build windows
+
+package main
+
+import (
+	"fmt"
+	"os"
+	"testing"
+	"time"
+
+	"golang.org/x/sys/windows"
+)
+
+// 같은 id 의 앱이 없으면 넘겨주지 않고(첫 앱으로 뜸), 뮤텍스가 있으면(다른 앱이 떠 있거나 뜨는 중) 넘겨준다.
+// 메시지 창이 없어도 기다린 뒤 넘겨준 것으로 본다 — 같은 폴더의 데이터를 두 번째로 열지 않는다 (D174).
+func TestHandOffToRunning(t *testing.T) {
+	szId := fmt.Sprintf("dariterm-test-%d-%d", os.Getpid(), time.Now().UnixNano())
+	if handOffToRunning(szId) {
+		t.Fatal("떠 있는 앱이 없으면 false")
+	}
+	hMutex, errCreate := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr("wails-app-"+szId+"sim"))
+	if errCreate != nil {
+		t.Fatal(errCreate)
+	}
+	defer windows.CloseHandle(hMutex)
+	durSaved := g_durHandOffWait
+	g_durHandOffWait = 300 * time.Millisecond
+	defer func() { g_durHandOffWait = durSaved }()
+	tStart := time.Now()
+	if !handOffToRunning(szId) {
+		t.Fatal("같은 id 의 뮤텍스가 있으면 true")
+	}
+	if time.Since(tStart) > 3*time.Second {
+		t.Fatalf("너무 오래 기다림: %v", time.Since(tStart))
+	}
+}
--- a/cli-manager-cr/locales/help/en.md
+++ b/cli-manager-cr/locales/help/en.md
@@ -18,6 +18,8 @@
 4. **Save the recovery code** — the 24-character code is shown **only once**. It is the only way back if you forget the password, so keep it somewhere safe.
 
 > If this PC used PuTTY, SecureCRT or Xshell, DariTerm offers to import the saved sessions (→ Import).
+
+Only one DariTerm runs at a time. Starting it again while it is open brings the open window to the front instead of starting a second copy — two copies editing the same server list and vault at once would erase each other's changes. Use tabs and split panes for more views.
 
 ## A tour of the window {#screen}
 
--- a/cli-manager-cr/locales/help/ko.md
+++ b/cli-manager-cr/locales/help/ko.md
@@ -18,6 +18,8 @@
 4. **복구 코드 저장** — 24자리 코드가 **한 번만** 보입니다. 비밀번호를 잊었을 때 이 코드로만 되살릴 수 있으니 안전한 곳에 적어 두세요.
 
 > PuTTY·SecureCRT·Xshell 을 쓰던 PC 라면 저장된 세션을 가져오라고 안내합니다(→ 가져오기).
+
+DariTerm 은 한 번에 하나만 실행됩니다. 이미 떠 있을 때 다시 실행하면 새로 뜨지 않고 떠 있던 창이 앞으로 옵니다 — 두 개가 같은 서버 목록·보관함을 동시에 고치면 한쪽의 변경이 지워지기 때문입니다. 창을 여러 개 쓰려면 탭과 창 나누기를 쓰세요.
 
 ## 화면 둘러보기 {#screen}
 
--- a/cli-manager-cr/main.go
+++ b/cli-manager-cr/main.go
@@ -78,6 +78,11 @@
 	if errDir != nil {
 		log.Fatalf("cannot open data folder: %v", errDir)
 	}
+	// 같은 데이터 폴더의 앱이 이미 떠 있으면 그 창을 앞으로 가져오게 알리고 끝낸다 — 데이터를 열기 전에 (D174, KI-014).
+	szLockId := instanceLockId(szDataDir)
+	if handOffToRunning(szLockId) {
+		return
+	}
 	emitter := &Emitter{}
 	pService, errService := app.NewService(szDataDir, emitter)
 	if errService != nil {
@@ -103,7 +108,8 @@
 		AssetServer: &assetserver.Options{
 			Assets: gfsAssets,
 		},
-		Bind: []any{pApp},
+		Bind:               []any{pApp},
+		SingleInstanceLock: singleInstanceLock(szLockId, winHost),
 		OnStartup: func(ctxApp context.Context) {
 			emitter.setContext(ctxApp)
 			winHost.setContext(ctxApp)
--- a/cli-manager-cr/spec/behavior/lifecycle.md
+++ b/cli-manager-cr/spec/behavior/lifecycle.md
@@ -3,6 +3,7 @@
 > 작성 방식: 기존 앱 동작 열람. 작성일 2026-11-10. 상태: **draft**.
 
 ## 1. 시작
+0. **한 개만 실행**(2026-12-02, D174 — 전에는 막지 않아, 같은 데이터 폴더로 둘이 뜨면 나중에 저장한 쪽이 store.json 을 통째로 덮어 다른 쪽 저장을 지웠다, KI-014): 데이터 폴더(§1 의 1)를 정한 뒤, **열기 전에** 같은 데이터 폴더로 떠 있는 DariTerm 이 있는지 본다. 있으면 그 앱에 알리고 아무것도 열지 않은 채 바로 끝난다. 알리기 전에 그 앱에 "맨 앞으로 와도 된다"는 권한을 넘긴다(Windows 는 뒤에 있는 앱이 스스로 맨 앞으로 오는 것을 막아, 넘기지 않으면 작업 표시줄 아이콘만 깜빡인다). 알림을 받은 앱은 창을 앞으로 가져온다(최소화돼 있으면 되살리고, 다른 창 뒤에 있으면 맨 앞으로). "같은 데이터 폴더"는 경로를 대소문자·끝 구분자를 무시하고 비교한다 — 스토어판·설치판·개발 빌드도 같은 폴더면 하나만 뜨고, 환경 변수 `DARITERM_DATA` 로 폴더를 따로 주면 따로 뜬다. 이 검사가 없는 이전 버전(1.2.0 이하)이 떠 있으면 알아채지 못한다. 첫 앱이 막 시작하는 중이면 최대 5초 기다렸다가 알리고, 그래도 연락이 안 되면 그냥 끝난다(같은 폴더를 두 번째로 열지 않는다).
 1. 데이터 폴더를 열고(data/sync-backup.md §1) store·vault 를 읽는다. 읽기에 실패하면(깨짐, data/sync-backup.md §1) 앱이 오류를 보이고 시작하지 않는다.
 2. 창을 연다(§4). 시작 후 백그라운드 작업 3개를 돌린다: 자동 잠금 검사(§2), 업데이트 확인(§6), git 동기화 주기(data/sync-backup.md §5.5).
 3. 화면 쪽 시작 흐름은 ui/shell.md §6.
~~~~~~~~


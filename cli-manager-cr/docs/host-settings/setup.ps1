# 빌드 PC 준비(멱등): 없으면 설치한다. 목록은 README.md 의 패키지 목록과 같다.
$ErrorActionPreference = 'Stop'

# Build toolchain (05_build-toolchain.md): Go 1.27.4, Wails CLI v2.17.1 (same as go.mod)
$goWant = 'go1.27.4'
$goNow = if (Get-Command go -ErrorAction SilentlyContinue) { (go env GOVERSION) } else { '' }
if ($goNow -eq $goWant) {
    Write-Host "Go: already $goWant"
} elseif ($goNow) {
    winget upgrade --id GoLang.Go -e --version 1.27.4 --silent --accept-source-agreements --accept-package-agreements
} else {
    winget install --id GoLang.Go -e --version 1.27.4 --silent --accept-source-agreements --accept-package-agreements
}
$wailsWant = 'v2.17.1'
$wailsNow = if (Get-Command wails -ErrorAction SilentlyContinue) { (wails version 2>$null | Select-Object -First 1) } else { '' }
if ($wailsNow -eq $wailsWant) {
    Write-Host "Wails CLI: already $wailsWant"
} else {
    go install "github.com/wailsapp/wails/v2/cmd/wails@$wailsWant"
}

# C compiler for go test -race (06_gcc-race.md): MinGW-w64 gcc from WinLibs
if (Get-Command gcc -ErrorAction SilentlyContinue) {
    Write-Host "gcc: already installed"
} else {
    winget install --id BrechtSanders.WinLibs.POSIX.UCRT -e --source winget --silent --accept-source-agreements --accept-package-agreements
}

$nsis = Join-Path ${env:ProgramFiles(x86)} 'NSIS\makensis.exe'
if (Test-Path $nsis) {
    Write-Host "NSIS: already installed ($nsis)"
} else {
    winget install --id NSIS.NSIS -e --silent --accept-source-agreements --accept-package-agreements
}

# MSIX (03_msix.md): Windows SDK(makeappx, signtool), FFmpeg
$sdk = Get-ChildItem "${env:ProgramFiles(x86)}\Windows Kits\10\bin" -Directory -ErrorAction SilentlyContinue | Where-Object { Test-Path (Join-Path $_.FullName 'x64\makeappx.exe') }
if ($sdk) {
    Write-Host "Windows SDK: already installed"
} else {
    winget install --id Microsoft.WindowsSDK.10.0.26100 -e --silent --accept-source-agreements --accept-package-agreements
}
if (Get-Command ffmpeg -ErrorAction SilentlyContinue) {
    Write-Host "FFmpeg: already installed"
} else {
    winget install --id Gyan.FFmpeg -e --silent --accept-source-agreements --accept-package-agreements
}

# Store update publishing (04_msstore-cli.md): Microsoft Store Developer CLI. Credentials are set by the user (msstore reconfigure).
$msstore = Join-Path $env:LOCALAPPDATA 'Microsoft\WindowsApps\MSStore.exe'
if (Test-Path $msstore) {
    Write-Host "Microsoft Store Developer CLI: already installed"
} else {
    winget install --id 9P53PC5S0PHJ --source msstore --silent --accept-source-agreements --accept-package-agreements
}

# jq for Claude Code hooks (08_jq-harness-hooks.md): per-user, no admin
if (Get-Command jq -ErrorAction SilentlyContinue) {
    Write-Host "jq: already installed"
} else {
    winget install --id jqlang.jq -e --silent --accept-source-agreements --accept-package-agreements
}

# Claude Code CLI (07_claude-code-cli.md): official installer, per-user, no admin. Login is done by the user (run claude).
$claudeExe = Join-Path $env:USERPROFILE '.local\bin\claude.exe'
if (Test-Path $claudeExe) {
    Write-Host "Claude Code CLI: already installed"
} else {
    Invoke-RestMethod https://claude.ai/install.ps1 | Invoke-Expression
}

# Video narration key (09_video-tts-key.md): a secret, so this script does not set it. The user sets GEMINI_API_KEY (user scope) by hand.

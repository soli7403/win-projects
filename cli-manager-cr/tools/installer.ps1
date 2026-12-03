# DariTerm Windows 설치 파일 만들기 (결정 D76).
# 결과: build\dist\DariTerm-<버전>-amd64-installer.exe
#       (makensis 가 만든 build\bin\DariTerm-amd64-installer.exe 를 버전 이름으로 복사한다. build\dist 에는 MSIX(tools\msix.ps1)와
#        이전 버전 결과물이 함께 남는다)
# 필요: Go·Node(tools\build.ps1), NSIS 3 (makensis). 설치 방법은 docs/host-settings/01_installer-build.md.
# Wails v3 로 옮긴 뒤(D182)에는 `wails build -nsis` 가 없어 직접 한다: 앱 빌드(tools\build.ps1) → wails_tools.nsh 의 제품 정보를
# wails.json 값으로 맞춤 → WebView2 설치 도우미 준비 → makensis.
# 사용: 저장소 루트에서  powershell -ExecutionPolicy Bypass -File tools\installer.ps1 [-Version x.y.z]
#       (또는 make installer / make installer VERSION=0.1.1 — 이 PC 의 make 는 mingw32-make)
# -Version: 버전을 올린 뒤 만든다(wails.json 한 곳, D82, 지금보다 커야 함).
param([string]$Version)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

if ($Version) {
    & (Join-Path $PSScriptRoot 'set-version.ps1') -Version $Version
}

# makensis 가 PATH 에 없으면 기본 설치 위치를 붙인다.
if (-not (Get-Command makensis -ErrorAction SilentlyContinue)) {
    $nsis = Join-Path ${env:ProgramFiles(x86)} 'NSIS'
    if (-not (Test-Path (Join-Path $nsis 'makensis.exe'))) {
        throw "NSIS(makensis)를 찾을 수 없습니다. docs/host-settings/01_installer-build.md 를 보고 설치하세요."
    }
    $env:PATH = "$env:PATH;$nsis"
}

# 사용권 동의 화면 원문: LICENSE 를 UTF-8 BOM 으로 복사(NSIS 가 한글을 깨지 않게).
$res = Join-Path $root 'build\windows\installer\resources'
New-Item -ItemType Directory -Force $res | Out-Null
$text = [System.IO.File]::ReadAllText((Join-Path $root 'LICENSE'), [System.Text.Encoding]::UTF8)
[System.IO.File]::WriteAllText((Join-Path $res 'license.txt'), $text, (New-Object System.Text.UTF8Encoding($true)))

. (Join-Path $PSScriptRoot 'build-config.ps1')   # $DariTermLdflags: 업데이트를 묻는 릴리스 저장소 (D135)
& (Join-Path $PSScriptRoot 'build.ps1') -Ldflags $DariTermLdflags

$cfg = [IO.File]::ReadAllText((Join-Path $root 'wails.json'), [Text.Encoding]::UTF8) | ConvertFrom-Json
$ver = $cfg.info.productVersion

# wails_tools.nsh 의 제품 정보(v2 는 빌드마다 다시 만들었다)를 wails.json 값으로 맞춘다.
$nsh = Join-Path $root 'build\windows\installer\wails_tools.nsh'
$nshText = [IO.File]::ReadAllText($nsh, [Text.Encoding]::UTF8)
$defs = @{ 'INFO_PROJECTNAME' = $cfg.name; 'INFO_COMPANYNAME' = $cfg.info.companyName; 'INFO_PRODUCTNAME' = $cfg.info.productName;
           'INFO_PRODUCTVERSION' = $ver; 'INFO_COPYRIGHT' = $cfg.info.copyright }
foreach ($k in $defs.Keys) {
    $v = [string]$defs[$k]
    $nshText = [regex]::Replace($nshText, "(!define $k "")[^""]*("")", { param($m) $m.Groups[1].Value + $v + $m.Groups[2].Value })
}
[IO.File]::WriteAllText($nsh, $nshText, (New-Object Text.UTF8Encoding($false)))

# WebView2 설치 도우미(PC 에 WebView2 가 없으면 설치 파일이 깐다) — 없을 때만 Wails v3 CLI 에 든 것을 꺼낸다.
$wvDir = Join-Path $root 'build\windows\installer\tmp'
if (-not (Test-Path (Join-Path $wvDir 'MicrosoftEdgeWebview2Setup.exe'))) {
    go run github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0 generate webview2bootstrapper -dir $wvDir
    if ($LASTEXITCODE -ne 0) { throw "webview2 bootstrapper 실패 ($LASTEXITCODE)" }
}

$exe = Join-Path $root 'build\bin\dariterm.exe'
makensis "-DARG_WAILS_AMD64_BINARY=$exe" (Join-Path $root 'build\windows\installer\project.nsi')
if ($LASTEXITCODE -ne 0) { throw "makensis 실패 ($LASTEXITCODE)" }
$dist = Join-Path $root 'build\dist'
New-Item -ItemType Directory -Force $dist | Out-Null
$out = Join-Path $dist "DariTerm-$ver-amd64-installer.exe"
Copy-Item (Join-Path $root 'build\bin\DariTerm-amd64-installer.exe') $out -Force
Write-Host "installer: $out"

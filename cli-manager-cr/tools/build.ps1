# DariTerm 빌드 (Wails v3, D182): 화면 빌드 → exe 리소스(아이콘·버전 정보·매니페스트) → go build → build\bin\dariterm.exe
# v2 의 `wails build` 를 대신한다. 플래그는 Wails v3 의 Windows Taskfile(운영 빌드)과 같다.
#   powershell -NoProfile -ExecutionPolicy Bypass -File tools/build.ps1 [-Ldflags "<더할 -X 값>"] [-SkipFrontend] [-Dev]
# -Dev: 개발 빌드 build\bin\dariterm-dev.exe (production 태그 없음 — 환경 변수 DARITERM_DEVTOOLS_PORT 로 WebView2 디버그 포트를
#       열 수 있다, devtools_debug.go). 리소스(매니페스트)는 같아서 대화상자 모양 등이 운영 빌드와 같다. 배포하지 않는다.
# 버전·회사·저작권은 wails.json 의 info 한 곳(D82)에서 읽어 build\windows\info.json·wails.exe.manifest 의 자리표시를 채운다.
param(
  [string]$Ldflags = '',
  [switch]$SkipFrontend,
  [switch]$Dev
)
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
$g_szWails3 = 'github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0'

Push-Location $root
try {
  if (-not $SkipFrontend) {
    Push-Location frontend
    try {
      npm run build
      if ($LASTEXITCODE -ne 0) { throw "frontend build 실패 ($LASTEXITCODE)" }
    } finally { Pop-Location }
  }

  # 자리표시 채우기 ({{.Info.ProductVersion}} 등 — v2 형식 그대로 둔 파일)
  $cfg = [IO.File]::ReadAllText((Join-Path $root 'wails.json'), [Text.Encoding]::UTF8) | ConvertFrom-Json
  $map = @{
    '{{.Name}}'                = $cfg.name
    '{{.Info.ProductVersion}}' = $cfg.info.productVersion
    '{{.Info.CompanyName}}'    = $cfg.info.companyName
    '{{.Info.ProductName}}'    = $cfg.info.productName
    '{{.Info.Copyright}}'      = $cfg.info.copyright
    '{{.Info.Comments}}'       = $cfg.info.comments
  }
  $tmp = Join-Path $root 'build\windows\tmp-res'
  New-Item -ItemType Directory -Force $tmp | Out-Null
  $utf8 = New-Object Text.UTF8Encoding($false)
  foreach ($name in 'info.json', 'wails.exe.manifest') {
    $text = [IO.File]::ReadAllText((Join-Path $root "build\windows\$name"), [Text.Encoding]::UTF8)
    foreach ($k in $map.Keys) { $text = $text.Replace($k, [string]$map[$k]) }
    if ($text -match '\{\{') { throw "$name 에 채우지 못한 자리표시가 있습니다" }
    [IO.File]::WriteAllText((Join-Path $tmp $name), $text, $utf8)
  }

  # exe 리소스: 루트 패키지 폴더의 .syso 를 go build 가 함께 링크한다. 빌드 뒤 지운다(git 에 넣지 않음).
  $syso = Join-Path $root 'rsrc_windows_amd64.syso'
  go run $g_szWails3 generate syso -arch amd64 -icon build/windows/icon.ico `
    -manifest (Join-Path $tmp 'wails.exe.manifest') -info (Join-Path $tmp 'info.json') -out $syso
  if ($LASTEXITCODE -ne 0) { throw "syso 생성 실패 ($LASTEXITCODE)" }

  try {
    New-Item -ItemType Directory -Force (Join-Path $root 'build\bin') | Out-Null
    $env:CGO_ENABLED = '0'
    $out = 'build/bin/dariterm.exe'
    if ($Dev) {
      $out = 'build/bin/dariterm-dev.exe'
      go build -buildvcs=false -ldflags "-H windowsgui $Ldflags" -o $out .
    } else {
      go build -tags production -trimpath -buildvcs=false -ldflags "-w -s -H windowsgui $Ldflags" -o $out .
    }
    if ($LASTEXITCODE -ne 0) { throw "go build 실패 ($LASTEXITCODE)" }
  } finally {
    Remove-Item $syso -ErrorAction SilentlyContinue
    Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue
  }
  Get-Item $out | Select-Object FullName, Length, LastWriteTime | Format-List
} finally {
  Pop-Location
}

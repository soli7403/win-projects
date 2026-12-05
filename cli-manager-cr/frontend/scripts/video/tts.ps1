# 사용법 영상 음성 (Windows 오프라인 음성, 밖으로 아무것도 보내지 않는다 — 계획서 §5).
# 입력 JSON: [{ "id": "s01", "text": "읽을 글" }, ...]  →  <OutDir>\<id>.wav (22kHz 16bit mono)
# 사용: powershell -NoProfile -File tts.ps1 -InFile lines.json -OutDir out -Voice "Microsoft Heami Desktop" -Rate 1
param(
  [Parameter(Mandatory = $true)][string]$InFile,
  [Parameter(Mandatory = $true)][string]$OutDir,
  [string]$Voice = 'Microsoft Heami Desktop',
  [int]$Rate = 1
)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Speech
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
$lines = Get-Content -Raw -Encoding UTF8 -Path $InFile | ConvertFrom-Json
$fmt = New-Object System.Speech.AudioFormat.SpeechAudioFormatInfo(22050, [System.Speech.AudioFormat.AudioBitsPerSample]::Sixteen, [System.Speech.AudioFormat.AudioChannel]::Mono)
foreach ($l in $lines) {
  $s = New-Object System.Speech.Synthesis.SpeechSynthesizer
  try {
    $s.SelectVoice($Voice)
    $s.Rate = $Rate
    $s.SetOutputToWaveFile((Join-Path $OutDir ($l.id + '.wav')), $fmt)
    $s.Speak([string]$l.text)
  } finally {
    $s.Dispose()
  }
}
Write-Output ("tts: " + @($lines).Count + " lines")

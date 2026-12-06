#!/usr/bin/env bash
# DariTerm 맥(macOS) 빌드 (D200) — tools/build.ps1 의 맥 판.
#   화면(npm run build) → go build(cgo) → build/bin/DariTerm.app 묶음(Info.plist·아이콘) → 임시 서명(ad-hoc, 이 맥에서만)
# 쓰는 법:
#   tools/build-macos.sh                  # 배포 설정(production 태그) → build/bin/DariTerm.app
#   tools/build-macos.sh --dev            # 개발 설정 → build/bin/DariTerm-dev.app (묶음 식별자도 따로)
#   tools/build-macos.sh --skip-frontend  # 화면 빌드를 건너뛴다(frontend/dist 가 이미 있을 때)
# 필요한 것: Go, Node.js(npm), Xcode 명령줄 도구(clang·codesign·iconutil). docs/host-settings/10_macos-dev.md
# 정식 서명·공증(Apple 개발자 계정)은 하지 않는다 — 다른 맥에서는 "확인되지 않은 개발자" 경고가 난다.
set -euo pipefail

g_szRoot="$(cd "$(dirname "$0")/.." && pwd)"
g_bDev=0
g_bSkipFrontend=0
for szArg in "$@"; do
  case "$szArg" in
    --dev) g_bDev=1 ;;
    --skip-frontend) g_bSkipFrontend=1 ;;
    *) echo "알 수 없는 인자: $szArg" >&2; exit 2 ;;
  esac
done

# 링크 경고(오브젝트가 더 새 macOS 용)를 없애고, 맞춘 최소 버전을 Info.plist 에도 적는다.
g_szMinMacos="13.0" # Go 1.27 의 최소 macOS
export MACOSX_DEPLOYMENT_TARGET="$g_szMinMacos"
export CGO_ENABLED=1

cd "$g_szRoot"
if [ "$g_bSkipFrontend" -eq 0 ]; then
  (cd frontend && npm run build)
fi
if [ -z "$(ls -A frontend/dist 2>/dev/null | grep -v '^\.gitkeep$' || true)" ]; then
  echo "frontend/dist 가 비어 있습니다 — --skip-frontend 없이 다시 실행하세요" >&2
  exit 1
fi

# 이름·버전·저작권은 wails.json 한 곳에서 읽는다 (D82). plutil 은 JSON 도 읽는다.
szVersion="$(plutil -extract info.productVersion raw -o - wails.json)"
szCopyright="$(plutil -extract info.copyright raw -o - wails.json)"
szProduct="$(plutil -extract info.productName raw -o - wails.json)"

if [ "$g_bDev" -eq 1 ]; then
  szAppName="${szProduct}-dev"
  szBundleId="com.dariterm.app.dev"
  slGoFlags=(-buildvcs=false)
else
  szAppName="$szProduct"
  szBundleId="com.dariterm.app"
  slGoFlags=(-tags production -trimpath -buildvcs=false -ldflags "-w -s")
fi
szExe="dariterm"
szApp="build/bin/${szAppName}.app"

rm -rf "$szApp"
mkdir -p "$szApp/Contents/MacOS" "$szApp/Contents/Resources"
go build "${slGoFlags[@]}" -o "$szApp/Contents/MacOS/$szExe" .

# 아이콘: build/appicon.png(1024px) → icon.icns
szIconTmp="$(mktemp -d)"
trap 'rm -rf "$szIconTmp"' EXIT
szIconSet="$szIconTmp/icon.iconset"
mkdir -p "$szIconSet"
for iSize in 16 32 128 256 512; do
  sips -z "$iSize" "$iSize" build/appicon.png --out "$szIconSet/icon_${iSize}x${iSize}.png" >/dev/null
  iDouble=$((iSize * 2))
  sips -z "$iDouble" "$iDouble" build/appicon.png --out "$szIconSet/icon_${iSize}x${iSize}@2x.png" >/dev/null
done
iconutil -c icns "$szIconSet" -o "$szApp/Contents/Resources/icon.icns"

cat > "$szApp/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleName</key><string>${szAppName}</string>
  <key>CFBundleDisplayName</key><string>${szAppName}</string>
  <key>CFBundleIdentifier</key><string>${szBundleId}</string>
  <key>CFBundleExecutable</key><string>${szExe}</string>
  <key>CFBundleIconFile</key><string>icon</string>
  <key>CFBundleVersion</key><string>${szVersion}</string>
  <key>CFBundleShortVersionString</key><string>${szVersion}</string>
  <key>LSMinimumSystemVersion</key><string>${g_szMinMacos}</string>
  <key>LSApplicationCategoryType</key><string>public.app-category.developer-tools</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>NSHumanReadableCopyright</key><string>${szCopyright}</string>
</dict>
</plist>
PLIST
plutil -lint "$szApp/Contents/Info.plist" >/dev/null

# 임시 서명: 묶음 식별자로 알림·키체인이 앱을 알아보게 한다(이 맥에서만 유효).
codesign --force --deep --sign - --identifier "$szBundleId" "$szApp"
codesign --verify "$szApp"

echo "만든 앱: $g_szRoot/$szApp ($(du -sh "$szApp" | cut -f1), 버전 $szVersion, $(uname -m))"

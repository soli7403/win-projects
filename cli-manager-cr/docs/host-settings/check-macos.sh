#!/usr/bin/env bash
# 맥 개발·빌드 환경 점검 (docs/host-settings/10_macos-dev.md). 빠진 것이 있으면 종료 코드 1.
set -uo pipefail

g_szRepoRoot="$(cd "$(dirname "$0")/../.." && pwd)"
g_iMissing=0

checkTool() {
  local szName="$1" szCmd="$2"
  if szOut="$(eval "$szCmd" 2>/dev/null)"; then
    printf '  [있음] %-22s %s\n' "$szName" "$(echo "$szOut" | head -1)"
  else
    printf '  [없음] %s\n' "$szName"
    g_iMissing=1
  fi
}

echo "맥 개발 환경 점검"
checkTool "Xcode 명령줄 도구" "xcode-select -p"
checkTool "clang" "clang --version"
checkTool "codesign" "command -v codesign"
checkTool "iconutil" "command -v iconutil"
checkTool "Homebrew" "brew --version"
checkTool "Node.js" "node -v"
checkTool "npm" "npm -v"
checkTool "Go" "(cd '$g_szRepoRoot' && go version)"
if [ -d "$g_szRepoRoot/frontend/node_modules" ]; then
  echo "  [있음] frontend/node_modules"
else
  echo "  [없음] frontend/node_modules (setup-macos.sh 또는 npm ci)"
  g_iMissing=1
fi
if ls "$HOME/Library/Caches/ms-playwright" 2>/dev/null | grep -q '^webkit-'; then
  echo "  [있음] Playwright WebKit ($(ls "$HOME/Library/Caches/ms-playwright" | grep '^webkit-'))"
else
  echo "  [없음] Playwright WebKit (선택 — 화면 확인용)"
fi
exit "$g_iMissing"

#!/usr/bin/env bash
# 맥 개발·빌드 환경 준비 (docs/host-settings/10_macos-dev.md). 이미 있으면 건너뛴다 — 여러 번 실행해도 같다.
set -euo pipefail

g_szRepoRoot="$(cd "$(dirname "$0")/../.." && pwd)"

if ! xcode-select -p >/dev/null 2>&1; then
  echo "Xcode 명령줄 도구가 없습니다 — 설치 창을 엽니다(끝나면 다시 실행)."
  xcode-select --install || true
  exit 1
fi

if ! command -v brew >/dev/null 2>&1; then
  echo "Homebrew 가 없습니다. https://brew.sh 안내대로 설치한 뒤 다시 실행하세요." >&2
  exit 1
fi

if command -v node >/dev/null 2>&1; then
  echo "Node.js 있음: $(node -v)"
else
  echo "Node.js 설치 (brew install node)"
  brew install node
fi

if [ -d "$g_szRepoRoot/frontend/node_modules" ]; then
  echo "frontend/node_modules 있음"
else
  echo "화면 패키지 설치 (npm ci)"
  (cd "$g_szRepoRoot/frontend" && npm ci --no-audit --no-fund)
fi

if [ -d "$HOME/Library/Caches/ms-playwright" ] && ls "$HOME/Library/Caches/ms-playwright" | grep -q '^webkit-'; then
  echo "Playwright WebKit 있음"
else
  echo "Playwright WebKit 내려받기 (화면 확인용)"
  (cd "$g_szRepoRoot/frontend" && npx playwright-core install webkit)
fi

echo "준비 끝 — 빌드: bash tools/build-macos.sh"

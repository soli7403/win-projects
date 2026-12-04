#!/usr/bin/env bash
# PostToolUse(Edit|Write|MultiEdit) hook — 설계 추적 알림 (경고만, 차단하지 않음).
# 방금 고친 파일이 설계 마커(SPEC:)를 단 코드·시험이거나 [<서비스>/]docs/design/*.md 이면,
# 걸린 설계 ID 와 재검증 방법을 컨텍스트로 넣는다. Go 파일은 마커 위치(M1~M6)도 검사해 위반을 알린다.
# 규칙: docs/design-trace.md · 도구: .claude/tools/spec/spec_trace.py
input="$(cat)"
fpath="$(printf '%s' "$input" | jq -r '.tool_input.file_path // ""' 2>/dev/null)"
[ -n "$fpath" ] || exit 0
dir="$(cd "$(dirname "$0")/../tools/spec" && pwd)"
msg="$(python3 "$dir/spec_trace.py" --file "$fpath" 2>/dev/null)"
case "$fpath" in
  *.go)
    if grep -q -m1 -E 'SPEC:|@design:' "$fpath" 2>/dev/null; then
      v="$(python3 "$dir/check_design_marker_placement.py" "$fpath" 2>/dev/null)"
      [ -n "$v" ] && msg="${msg:+$msg
}마커 위치 위반 (빌드·build tag 가 깨질 수 있음 — 고칠 것): $v"
    fi ;;
esac
[ -n "$msg" ] || exit 0
jq -cn --arg ctx "SPEC-TRACE: $msg" '{hookSpecificOutput:{hookEventName:"PostToolUse",additionalContext:$ctx}}'

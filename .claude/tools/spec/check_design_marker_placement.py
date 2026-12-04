#!/usr/bin/env python3
r"""check_design_marker_placement.py — 코드측 설계 마커(`@design:` · `SPEC:`) 배치 결정론 검사 (설계 추적, docs/design-trace.md).

마커는 주석이라 원칙적으로 컴파일과 무관하지만, 다음 위치에 넣으면 빌드가 깨지거나 build_tag 분기가 무시된다.
본 검사기는 그 위치를 결정론으로 찾는다 (spec_trace.py W7 · hook spec-reminder.sh).

  M1  cgo preamble — `import "C"` 바로 위 주석 블록은 C 소스로 컴파일된다. 그 안의 마커 → C 컴파일 실패.
  M2  //go:build — 제약 줄(+ `// +build`) 바로 다음 줄은 빈 줄이어야 한다. 아니면 제약이 문서 주석으로 바뀌어 무시된다.
  M3  //go:build 앞 — 제약 앞에는 빈 줄·`//` 줄 주석만 허용. 블록 주석(`/* */`)·코드가 앞서면 제약이 무시된다.
  M4  //export — cgo export 지시자와 `func` 사이에 빈 줄이 끼면 export 가 깨진다.
  M5  C/C++ 매크로 — `\` 로 이어지는 줄 바로 다음에 마커 줄을 넣으면 매크로가 깨진다.
  M6  형식 — `@design:` anchor 에 라인번호 키(`#L<n>` · `:<n>`) 금지 (코드가 바뀌면 줄 번호가 어긋남), `SPEC:` 뒤 ID 비어 있음 금지.

사용: check_design_marker_placement.py <file>...   (마커가 없는 파일은 M2~M4 도 검사하지 않고 통과 — 마커 편집 시에만 강제)
      check_design_marker_placement.py --all <file>...  (마커 유무와 무관하게 M2~M4 구조 검사 — 자체 시험용)
종료 코드: 0 = 위반 없음 · 1 = 위반 있음(stdout 에 `<file>:<line>: [Mx] 사유`) · 2 = 내부 오류
"""
import os
import re
import sys

for _stream in (sys.stdout, sys.stderr):  # Windows 는 파이프 출력이 cp949 — hook·jq 가 UTF-8 로 읽게 고정 (D192)
    try:
        _stream.reconfigure(encoding="utf-8")
    except (AttributeError, ValueError):
        pass

GO_EXT = (".go",)
C_EXT = (".c", ".cc", ".cpp", ".cxx", ".h", ".hh", ".hpp")
MARKER_RE = re.compile(r"(@design\s*:|\bSPEC\s*:)")
DESIGN_RE = re.compile(r"@design\s*:\s*(\S*)")
SPEC_RE = re.compile(r"\bSPEC\s*:\s*(\S*)")
LINE_KEY_RE = re.compile(r"(#L\d+(?:-L?\d+)?(?=$|[\s,)])|:\d+\s*$|:\d+[,#)])")   # #L12·#L12-L20·:123 — slug {#L2-cache} 는 비대상


def is_marker(line):
    s = line.strip()
    return (s.startswith("//") or s.startswith("/*") or s.startswith("*")) and MARKER_RE.search(s) is not None


def check_format(path, lines, out):
    for i, l in enumerate(lines, 1):
        if not is_marker(l):
            continue
        m = DESIGN_RE.search(l)
        if m:
            anchor = m.group(1)
            if not anchor:
                out.append("%s:%d: [M6] @design: 뒤 anchor 비어 있음" % (path, i))
            elif LINE_KEY_RE.search(anchor):
                out.append("%s:%d: [M6] @design anchor 에 라인번호 키 금지 — 심볼·섹션 anchor 만: %s" % (path, i, anchor))
        m = SPEC_RE.search(l)
        if m and not m.group(1):
            out.append("%s:%d: [M6] SPEC: 뒤 ID 비어 있음" % (path, i))


def cgo_preamble_ranges(lines):
    """`import "C"` 직전 주석 블록의 (start, end) 0-based 포함 범위 목록."""
    ranges = []
    for idx, l in enumerate(lines):
        if l.strip() != 'import "C"':
            continue
        j = idx - 1
        if j < 0:
            continue
        if lines[j].rstrip().endswith("*/"):
            k = j
            while k >= 0 and "/*" not in lines[k]:
                k -= 1
            if k >= 0:
                ranges.append((k, j))
        elif lines[j].lstrip().startswith("//"):
            k = j
            while k - 1 >= 0 and lines[k - 1].lstrip().startswith("//"):
                k -= 1
            ranges.append((k, j))
    return ranges


def check_go(path, lines, out):
    # M1
    for a, b in cgo_preamble_ranges(lines):
        for i in range(a, b + 1):
            if MARKER_RE.search(lines[i]):
                out.append("%s:%d: [M1] cgo preamble(import \"C\" 직전 주석 블록) 안 마커 — C 소스로 컴파일되어 빌드 실패. "
                           "import \"C\" 와 떨어진 위치(예: package 선언 위 또는 함수 바로 위)로 옮길 것" % (path, i + 1))
    # M2 · M3
    pkg = next((i for i, l in enumerate(lines) if re.match(r"^package\s+\w+", l)), None)
    cons = [i for i, l in enumerate(lines) if (pkg is None or i < pkg) and (l.startswith("//go:build") or l.startswith("// +build"))]
    if cons:
        last = max(cons)
        nxt = last + 1
        if nxt < len(lines) and lines[nxt].strip() != "":
            out.append("%s:%d: [M2] //go:build 제약 바로 다음 줄은 빈 줄이어야 함 — 아니면 제약이 무시되어 build_tag 분기 깨짐" % (path, nxt + 1))
        first = min(cons)
        in_block = False
        for i in range(0, first):
            s = lines[i].strip()
            if in_block:
                if "*/" in s:
                    in_block = False
                continue
            if s == "" or s.startswith("//"):
                continue
            if s.startswith("/*"):
                out.append("%s:%d: [M3] //go:build 앞에 블록 주석 — 제약이 무시됨. 빈 줄·// 줄 주석만 허용" % (path, i + 1))
                in_block = "*/" not in s
                continue
            out.append("%s:%d: [M3] //go:build 앞에 코드·비주석 줄 — 제약이 무시됨" % (path, i + 1))
            break
    # M4
    for i, l in enumerate(lines):
        if l.startswith("//export "):
            j = i + 1
            while j < len(lines) and lines[j].lstrip().startswith("//"):
                j += 1
            if j < len(lines) and not lines[j].startswith("func "):
                out.append("%s:%d: [M4] //export 와 func 사이에 빈 줄·비주석 줄 — cgo export 깨짐" % (path, j + 1))


def check_c(path, lines, out):
    for i in range(1, len(lines)):
        if is_marker(lines[i]) and lines[i - 1].rstrip().endswith("\\"):
            out.append("%s:%d: [M5] `\\` 로 이어지는 매크로 중간 마커 — 매크로 깨짐" % (path, i + 1))


def check_file(path, force_all=False):
    out = []
    try:
        with open(path, encoding="utf-8", errors="replace") as f:
            text = f.read()
    except OSError as e:
        return None, str(e)
    lines = text.split("\n")
    has_marker = MARKER_RE.search(text) is not None   # 블록 주석 안(접두 없는 줄)의 마커도 감지
    if not has_marker and not force_all:
        return out, None
    check_format(path, lines, out)
    if path.endswith(GO_EXT):
        check_go(path, lines, out)
    elif path.endswith(C_EXT):
        check_c(path, lines, out)
    return out, None


def main(argv):
    force_all = "--all" in argv
    files = [a for a in argv if not a.startswith("--")]
    if not files:
        print(__doc__)
        return 2
    violations, err = [], False
    for p in files:
        if not os.path.isfile(p) or not p.endswith(GO_EXT + C_EXT):
            continue
        out, e = check_file(p, force_all)
        if e:
            print("[check_design_marker_placement] 읽기 실패 %s: %s" % (p, e), file=sys.stderr)
            err = True
            continue
        violations.extend(out)
    for v in violations:
        print(v)
    if violations:
        return 1
    return 2 if err else 0


if __name__ == "__main__":
    try:
        sys.exit(main(sys.argv[1:]))
    except Exception as e:  # 내부 예외는 위반(rc=1)과 구분해 rc=2 — hook 이 fail-open 처리(O-001)
        print("[check_design_marker_placement] 내부 오류: %r" % (e,), file=sys.stderr)
        sys.exit(2)

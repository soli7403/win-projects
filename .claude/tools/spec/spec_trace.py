#!/usr/bin/env python3
"""spec_trace.py — 설계문서 ↔ 코드 ↔ 시험 추적 검사 (재귀적 검증의 결정론 부분).

설계문서 <서버>/docs/design/*.md (단일 서비스 레포는 루트 docs/design/*.md — 서버 이름 `.`) 의 요구사항 표(첫 칸 = ID `XX-YYY-NN`, 「구현」·「시험」 칸 = 백틱 파일 경로)와
코드·시험 파일 머리 마커(`SPEC: ID, …` · `@design: docs/design/<영역>.md`)를 양방향으로 맞춰 본다.
규칙·형식: docs/design-trace.md

  spec_trace.py [--server <서버>]...      검사 (기본: docs/design/ 가 있는 서버 전부, 루트에 있으면 `.` 포함) — 경고 목록 + 요약
  spec_trace.py --changed [--server …]   git 에서 바뀐 파일 → 걸린 ID → 다시 볼 설계 행·코드·시험 (재검증 대상)
  spec_trace.py --file <경로>            파일 하나에 걸린 ID·설계문서 (hook 용, 짧게)
  --strict                               경고가 있으면 종료 코드 1 (기본은 경고만 — 항상 0)

경고 코드
  W1 코드 마커의 ID 가 설계문서에 없음            W2 설계 행의 구현·시험 파일이 없음
  W3 설계 행이 가리키는 파일에 그 ID 마커가 없음   W4 마커를 단 파일이 그 ID 설계 행 목록에 없음
  W5 시험이 없음 (시험 칸이 비었거나 「없음」)     W6 @design 경로가 없음
  W7 마커 위치 위반 (검사기 M1~M6, Go)        W8 ID 중복 정의
"""
import argparse
import glob
import json
import os
import re
import subprocess
import sys

for _stream in (sys.stdout, sys.stderr):  # Windows 는 파이프 출력이 cp949 — hook·jq 가 UTF-8 로 읽게 고정 (D192)
    try:
        _stream.reconfigure(encoding="utf-8")
    except (AttributeError, ValueError):
        pass

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "..", ".."))
HERE = os.path.dirname(os.path.abspath(__file__))
ID_RE = r"[A-Z]{2,4}-[A-Z]{2,5}-\d{2}"
ROW_RE = re.compile(r"^\|\s*(" + ID_RE + r")\s*\|")
SPEC_RE = re.compile(r"\bSPEC:\s*((?:" + ID_RE + r")(?:\s*,\s*" + ID_RE + r")*)")
DESIGN_RE = re.compile(r"@design:\s*(\S+)")
PATH_RE = re.compile(r"`([^`\s]+)`")
CODE_EXT = (".go", ".js", ".css", ".sql", ".sh", ".py", ".html", ".swift", ".cpp", ".h", ".ts")
SKIP_DIRS = {"vendor", "node_modules", ".git", "docs", "reference", "import-files", "bin", "dist", "build", ".claude"}
HEAD_LINES = 40  # 마커는 파일 머리에만
NO_TEST = ("", "-", "없음", "N/A")


def rel(szPath, szBase):
    """상대 경로를 `/` 로 — Windows 의 `\` 로 만든 키가 설계문서·git 의 `/` 경로와 어긋나지 않게 (D192)."""
    return os.path.relpath(szPath, szBase).replace(os.sep, "/")


def same_prefix(szPath, szRoot):
    """szPath 가 szRoot 아래인지 — Windows 는 드라이브 글자·대소문자를 가리지 않는다 (`e:\…` 와 `E:\…`, D192)."""
    return os.path.normcase(szPath).startswith(os.path.normcase(szRoot) + os.sep)


def servers_with_design(slWant):
    """검사할 서버 폴더 목록. 루트에 docs/design/ 이 있으면 `.`(단일 서비스 레포) 도 서버로 본다."""
    if slWant:
        return [s.rstrip("/") or "." for s in slWant]
    slOut = sorted(d for d in os.listdir(ROOT)
                   if not d.startswith(".") and os.path.isdir(os.path.join(ROOT, d, "docs", "design")))
    if os.path.isdir(os.path.join(ROOT, "docs", "design")):
        slOut.insert(0, ".")
    return slOut


def other_servers(szServer):
    """szServer 가 루트(`.`)일 때 건너뛸 하위 서버 폴더 (자기 docs/design/ 이 있는 폴더)."""
    if szServer != ".":
        return set()
    return {d for d in os.listdir(ROOT) if not d.startswith(".") and os.path.isdir(os.path.join(ROOT, d, "docs", "design"))}


def server_rel(szServer, szRepo):
    """레포 기준 경로 → 서버 기준 경로 (그 서버 밖이면 None)."""
    if szServer == ".":
        return None if szRepo.split("/")[0] in other_servers(".") else szRepo
    return szRepo[len(szServer) + 1:] if szRepo.startswith(szServer + "/") else None


def split_row(szLine):
    return [c.strip() for c in szLine.strip().strip("|").split("|")]


def parse_design(szServer):
    """설계문서 → {ID: {doc, line, title, impl[], test[], status, raw_test}}"""
    mSpec, slWarn = {}, []
    for szDoc in sorted(glob.glob(os.path.join(ROOT, szServer, "docs", "design", "*.md"))):
        szRel = rel(szDoc, os.path.join(ROOT, szServer))
        slHead, bFence = None, False
        for iNo, szLine in enumerate(open(szDoc, encoding="utf-8"), 1):
            if szLine.lstrip().startswith("```"):
                bFence = not bFence  # 코드 블록 안의 예시 표는 정의가 아님
                continue
            if bFence:
                continue
            if szLine.startswith("|") and "ID" in szLine and ("구현" in szLine or "시험" in szLine):
                slHead = split_row(szLine)
                continue
            m = ROW_RE.match(szLine)
            if not m or not slHead:
                continue
            slCell = split_row(szLine)
            mCol = {slHead[i]: slCell[i] if i < len(slCell) else "" for i in range(len(slHead))}
            szId = m.group(1)
            if szId in mSpec:
                slWarn.append(("W8", f"{szRel}:{iNo}", f"{szId} 가 {mSpec[szId]['doc']}:{mSpec[szId]['line']} 에도 정의됨"))
                continue
            fnPaths = lambda szCell: [p for p in PATH_RE.findall(szCell) if "/" in p or "." in p]
            szTest = next((v for k, v in mCol.items() if "시험" in k), "")
            mSpec[szId] = {"doc": szRel, "line": iNo, "title": next((v for k, v in mCol.items() if "요구" in k), ""),
                           "impl": fnPaths(next((v for k, v in mCol.items() if "구현" in k), "")), "test": fnPaths(szTest),
                           "raw_test": szTest.strip(), "status": next((v for k, v in mCol.items() if "상태" in k), "").strip()}
    return mSpec, slWarn


def expand(szServer, szPath):
    """서버 기준 경로(글롭 허용) → 실제 파일 목록 (서버 기준 상대). 함수·심볼 표기(`file.go` Func)는 경로만."""
    slHit = glob.glob(os.path.join(ROOT, szServer, szPath))
    return sorted(rel(p, os.path.join(ROOT, szServer)) for p in slHit if os.path.isfile(p))


def scan_markers(szServer):
    """코드·시험 파일 머리 마커 → {파일: {ids:set, design:[...], line:int}}"""
    mOut = {}
    szBase = os.path.normpath(os.path.join(ROOT, szServer))
    setOther = other_servers(szServer)
    for szDir, slDirs, slFiles in os.walk(szBase):
        slDirs[:] = [d for d in slDirs if d not in SKIP_DIRS and not d.startswith(".")
                     and not (szDir == szBase and d in setOther)]
        for szName in slFiles:
            if not szName.endswith(CODE_EXT):
                continue
            szPath = os.path.join(szDir, szName)
            try:
                with open(szPath, encoding="utf-8", errors="replace") as f:
                    slHead = [next(f, "") for _ in range(HEAD_LINES)]
            except OSError:
                continue
            setIds, slDesign, iLine = set(), [], 0
            for i, szLine in enumerate(slHead, 1):
                m = SPEC_RE.search(szLine)
                if m:
                    setIds.update(x.strip() for x in m.group(1).split(","))
                    iLine = iLine or i
                m = DESIGN_RE.search(szLine)
                if m:
                    slDesign.append(m.group(1).rstrip("*/").strip())
            if setIds or slDesign:
                mOut[rel(szPath, szBase)] = {"ids": setIds, "design": slDesign, "line": iLine}
    return mOut


def placement(szServer, slFiles):
    """마커 위치 검사기 check_design_marker_placement.py (Go 파일만 의미 있음)"""
    slGo = [os.path.join(ROOT, szServer, f) for f in slFiles if f.endswith(".go")]
    if not slGo:
        return []
    r = subprocess.run([sys.executable, os.path.join(HERE, "check_design_marker_placement.py")] + slGo, capture_output=True, text=True, encoding="utf-8", errors="replace")
    if r.returncode == 2:
        return []  # 검사기 내부 오류는 통과 — 고칠 수 없는 위반으로 작업을 막지 않게
    slOut = []
    for szLine in r.stdout.splitlines():
        m = re.match(r"^(.*?):(\d+):(.*)$", szLine)  # 경로의 드라이브 콜론(C:\…)에서 자르지 않게 (D192)
        if m:
            slOut.append(("W7", rel(m.group(1), os.path.join(ROOT, szServer)) + ":" + m.group(2), m.group(3).strip()))
    return slOut


def check(szServer):
    mSpec, slWarn = parse_design(szServer)
    mMark = scan_markers(szServer)
    mListed = {}  # 파일 → 그 파일을 구현·시험 목록에 둔 ID
    for szId, s in mSpec.items():
        for szKind in ("impl", "test"):
            for szPath in s[szKind]:
                slHit = expand(szServer, szPath.split("#")[0])
                if not slHit:
                    slWarn.append(("W2", f"{s['doc']}:{s['line']}", f"{szId} {('구현' if szKind == 'impl' else '시험')} 파일 없음: {szPath}"))
                for szFile in slHit:
                    mListed.setdefault(szFile, set()).add(szId)
                    if szId not in mMark.get(szFile, {}).get("ids", set()):
                        slWarn.append(("W3", f"{s['doc']}:{s['line']}", f"{szId} → {szFile} 에 마커 「SPEC: … {szId}」 없음"))
        if s["raw_test"] in NO_TEST and not s["status"].startswith(("폐기", "미구현")):
            slWarn.append(("W5", f"{s['doc']}:{s['line']}", f"{szId} 시험 없음"))
    for szFile, m in sorted(mMark.items()):
        for szId in sorted(m["ids"]):
            if szId not in mSpec:
                slWarn.append(("W1", f"{szFile}:{m['line']}", f"{szId} 가 설계문서에 없음"))
            elif szId not in mListed.get(szFile, set()):
                slWarn.append(("W4", f"{szFile}:{m['line']}", f"{szId} 설계 행({mSpec[szId]['doc']}:{mSpec[szId]['line']}) 구현·시험 목록에 이 파일이 없음"))
        for szDoc in m["design"]:
            if not os.path.isfile(os.path.join(ROOT, szServer, szDoc)):
                slWarn.append(("W6", f"{szFile}:{m['line']}", f"@design 경로 없음: {szDoc}"))
    slWarn += placement(szServer, list(mMark))
    iImpl = sum(1 for i in mSpec if any(i in m["ids"] for f, m in mMark.items() if not is_test(f)))
    iTest = sum(1 for i in mSpec if any(i in m["ids"] for f, m in mMark.items() if is_test(f)))
    return mSpec, mMark, slWarn, iImpl, iTest


def is_test(szFile):
    """시험 파일 — Go `_test.go`, `tests/`·`test/`(PlatformIO)·`Tests/`(Swift) 폴더, `test_*` 이름(C++·Python), `.test.js`, 이름에 check."""
    szBase = os.path.basename(szFile)
    szPath = "/" + szFile
    return (szFile.endswith("_test.go") or "/tests/" in szPath or "/test/" in szPath or "Tests/" in szPath
            or szBase.startswith("test_") or "check" in szBase or szFile.endswith(".test.js"))


def changed_files():
    slOut = set()
    for slCmd in (["git", "diff", "--name-only", "HEAD"], ["git", "ls-files", "-o", "--exclude-standard"]):
        r = subprocess.run(slCmd, cwd=ROOT, capture_output=True, text=True, encoding="utf-8", errors="replace")
        slOut.update(l.strip() for l in r.stdout.splitlines() if l.strip())
    return sorted(slOut)


def cmd_changed(slServers):
    slChanged = changed_files()
    for szServer in slServers:
        mSpec, _ = parse_design(szServer)
        mMark = scan_markers(szServer)
        setIds, slWhy = set(), []
        for szRepo in slChanged:
            szRel = server_rel(szServer, szRepo)
            if szRel is None:
                continue
            if szRel.startswith("docs/design/") and szRel.endswith(".md"):
                slHit = [i for i, s in mSpec.items() if s["doc"] == szRel]
                setIds.update(slHit); slWhy.append(f"설계 {szRel} → {len(slHit)}개 ID")
            elif szRel in mMark:
                setIds.update(mMark[szRel]["ids"]); slWhy.append(f"코드 {szRel} → {', '.join(sorted(mMark[szRel]['ids']))}")
        print(f"== {szServer} — 바뀐 파일에 걸린 ID {len(setIds)}개")
        for w in slWhy:
            print("  " + w)
        for szId in sorted(setIds):
            s = mSpec.get(szId)
            if not s:
                print(f"  {szId}: 설계문서에 없음 (W1)"); continue
            slFiles = sorted(f for f, m in mMark.items() if szId in m["ids"])
            print(f"  {szId} {s['title'][:60]}  ({s['doc']}:{s['line']})")
            print(f"      다시 볼 코드·시험: {', '.join(slFiles) or '없음'}")
        if setIds:
            print("  → 설계 행 문장이 코드 동작과 맞는지 design-doc-verifier 로 재검증 (ID 목록·기준선 git HEAD 를 넘긴다)")


def cmd_file(szPath):
    szAbs = os.path.abspath(szPath)
    if not same_prefix(szAbs, ROOT):
        return
    szRepo = os.path.normpath(szAbs)[len(ROOT) + 1:].replace(os.sep, "/")
    szTop = szRepo.split("/")[0]
    if "/" in szRepo and szTop in other_servers("."):
        szServer, szRel = szTop, szRepo[len(szTop) + 1:]
    elif os.path.isdir(os.path.join(ROOT, "docs", "design")):
        szServer, szRel = ".", szRepo
    else:
        return
    mSpec, _ = parse_design(szServer)
    if szRel.startswith("docs/design/"):
        slIds = [i for i, s in mSpec.items() if s["doc"] == szRel]
        print(f"설계문서 {szRepo} 수정 — ID {len(slIds)}개({', '.join(slIds[:8])}{' …' if len(slIds) > 8 else ''})의 코드·시험이 문장과 맞는지 다시 볼 것: "
              f"python3 .claude/tools/spec/spec_trace.py --changed --server {szServer}")
        return
    mMark = scan_markers(szServer).get(szRel)
    if not mMark or not mMark["ids"]:
        return
    slOut = []
    for szId in sorted(mMark["ids"]):
        s = mSpec.get(szId)
        slOut.append(f"{szId} — {s['title'][:50]} ({s['doc']}:{s['line']})" if s else f"{szId} — 설계문서에 없음(W1)")
    print(f"{szRepo} 는 설계 요구사항 {len(slOut)}개를 구현·시험한다: " + " · ".join(slOut)
          + " — 동작을 바꿨으면 그 설계 행 문장·시험을 맞추고, 작업 끝에 spec_trace --changed 로 재검증 대상 확인.")


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--server", action="append", default=[])
    ap.add_argument("--changed", action="store_true")
    ap.add_argument("--file")
    ap.add_argument("--strict", action="store_true")
    ap.add_argument("--json", action="store_true")
    a = ap.parse_args()
    if a.file:
        cmd_file(a.file); return 0
    slServers = servers_with_design(a.server)
    if a.changed:
        cmd_changed(slServers); return 0
    iWarn = 0
    for szServer in slServers:
        mSpec, mMark, slWarn, iImpl, iTest = check(szServer)
        iWarn += len(slWarn)
        if a.json:
            print(json.dumps({"server": szServer, "specs": len(mSpec), "marked_files": len(mMark), "impl": iImpl, "test": iTest,
                              "warnings": [{"code": c, "at": w, "msg": m} for c, w, m in slWarn]}, ensure_ascii=False))
            continue
        print(f"== {szServer}: 설계 ID {len(mSpec)}개 · 마커 파일 {len(mMark)}개 · 구현 연결 {iImpl}/{len(mSpec)} · 시험 연결 {iTest}/{len(mSpec)} · 경고 {len(slWarn)}")
        for c, w, m in sorted(slWarn):
            print(f"  {c} {w}  {m}")
    return 1 if (a.strict and iWarn) else 0


if __name__ == "__main__":
    sys.exit(main())

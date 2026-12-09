// 줄 단위 비교 계산 (비교 창의 text 비교). 근거: spec/behavior/compare.md §3.
// @codemirror/merge 의 기본 계산은 글자 단위라, 큰 파일에서 차이가 조금만 흩어져 있어도 "전부 다름" 한 덩어리로 뭉갠다.
// 그래서 줄 단위로 먼저 맞추고(양쪽에 한 번씩만 나오는 줄을 기준점으로 → 그 사이는 Myers), 바뀐 줄 묶음 안에서만
// 글자 단위 비교를 돌려 MergeView 의 diffConfig.override 로 넘긴다.
import { Change, diff as charDiff } from '@codemirror/merge';

export interface LineDiffOptions {
  /** 줄 안의 공백(빈칸·탭)을 모두 뺀 것이 같으면 같은 줄로 본다. */
  ignoreWhitespace?: boolean;
}

/** 바뀐 줄 범위(0부터, to 는 미포함). 한쪽이 비면 from === to. */
export interface LineRange {
  fromA: number;
  toA: number;
  fromB: number;
  toB: number;
}

/** 이보다 작은 구간은 기준점을 찾지 않고 바로 Myers 로 맞춘다(줄 수 합). */
const SMALL_RANGE = 4000;
/** Myers 가 한 구간에서 따라가는 최대 차이 수. 넘으면 그 구간을 통째로 "바뀜"으로 둔다. */
const MAX_D = 1500;
/** 비교 한 번에 쓰는 일의 양 상한(대략 줄 비교 횟수). 넘으면 남은 구간은 통째로 "바뀜". */
const WORK_BUDGET = 60_000_000;
/** 바뀐 줄 묶음의 글자 수 합이 이보다 작을 때만 글자 단위로 다시 비교한다. */
const INLINE_MAX = 20_000;

interface Lines {
  /** 줄 글(줄 끝 제외). */
  text: string[];
  /** 줄이 시작하는 글자 자리. starts[n] 은 마지막 줄 뒤(= 길이 + 1). */
  starts: number[];
}

export function splitLines(s: string): Lines {
  const text: string[] = [];
  const starts: number[] = [];
  let at = 0;
  for (;;) {
    const nl = s.indexOf('\n', at);
    starts.push(at);
    if (nl < 0) {
      text.push(s.slice(at));
      break;
    }
    text.push(s.slice(at, nl));
    at = nl + 1;
  }
  starts.push(s.length + 1);
  return { text, starts };
}

function lineKey(line: string, opts: LineDiffOptions): string {
  return opts.ignoreWhitespace ? line.replace(/\s+/g, '') : line;
}

/** 같은 줄에 같은 번호를 준다. */
function lineIds(a: string[], b: string[], opts: LineDiffOptions): [Int32Array, Int32Array] {
  const ids = new Map<string, number>();
  const idOf = (line: string) => {
    const key = lineKey(line, opts);
    let id = ids.get(key);
    if (id === undefined) {
      id = ids.size;
      ids.set(key, id);
    }
    return id;
  };
  const ia = new Int32Array(a.length);
  const ib = new Int32Array(b.length);
  for (let i = 0; i < a.length; i++) ia[i] = idOf(a[i]);
  for (let i = 0; i < b.length; i++) ib[i] = idOf(b[i]);
  return [ia, ib];
}

class Differ {
  /** 지워진 A 줄, 더해진 B 줄 표시. */
  readonly delA: Uint8Array;
  readonly insB: Uint8Array;
  private budget = WORK_BUDGET;

  constructor(
    private readonly a: Int32Array,
    private readonly b: Int32Array,
  ) {
    this.delA = new Uint8Array(a.length);
    this.insB = new Uint8Array(b.length);
  }

  run(): void {
    const stack: number[] = [0, this.a.length, 0, this.b.length];
    while (stack.length) {
      let bHi = stack.pop()!;
      let bLo = stack.pop()!;
      let aHi = stack.pop()!;
      let aLo = stack.pop()!;
      const { a, b } = this;
      while (aLo < aHi && bLo < bHi && a[aLo] === b[bLo]) {
        aLo++;
        bLo++;
      }
      while (aLo < aHi && bLo < bHi && a[aHi - 1] === b[bHi - 1]) {
        aHi--;
        bHi--;
      }
      if (aLo === aHi || bLo === bHi) {
        this.markAll(aLo, aHi, bLo, bHi);
        continue;
      }
      if (aHi - aLo + (bHi - bLo) > SMALL_RANGE && this.splitByAnchors(aLo, aHi, bLo, bHi, stack)) continue;
      if (!this.myers(aLo, aHi, bLo, bHi)) this.markAll(aLo, aHi, bLo, bHi);
    }
  }

  private markAll(aLo: number, aHi: number, bLo: number, bHi: number): void {
    this.delA.fill(1, aLo, aHi);
    this.insB.fill(1, bLo, bHi);
  }

  /**
   * 구간 안에서 양쪽에 한 번씩만 나오는 줄을 찾아, 순서가 어긋나지 않는 가장 긴 묶음을 기준점으로 삼는다.
   * 기준점 사이 구간을 stack 에 넣고 true. 기준점이 없으면 false.
   */
  private splitByAnchors(aLo: number, aHi: number, bLo: number, bHi: number, stack: number[]): boolean {
    const { a, b } = this;
    // 일의 양 상한: 기준점이 구간마다 하나씩만 나오게 만든 입력은 나누기만으로 줄 수의 제곱만큼 돈다.
    if (this.budget < 0) return false;
    this.budget -= aHi - aLo + (bHi - bLo);
    // id → A 에서의 자리(-2 = 여러 번), B 에서의 자리
    const posA = new Map<number, number>();
    for (let i = aLo; i < aHi; i++) posA.set(a[i], posA.has(a[i]) ? -2 : i);
    const posB = new Map<number, number>();
    for (let j = bLo; j < bHi; j++) if (posA.has(b[j])) posB.set(b[j], posB.has(b[j]) ? -2 : j);
    // B 순서대로 (A 자리) 를 늘어놓고, A 자리가 늘어나는 가장 긴 부분열을 고른다.
    const seqA: number[] = [];
    const seqB: number[] = [];
    for (let j = bLo; j < bHi; j++) {
      if (posB.get(b[j]) !== j) continue;
      const i = posA.get(b[j])!;
      if (i < 0) continue;
      seqA.push(i);
      seqB.push(j);
    }
    if (!seqA.length) return false;
    const tails: number[] = []; // 길이 k+1 인 부분열의 마지막 원소 자리(seq 색인)
    const prev = new Int32Array(seqA.length);
    for (let k = 0; k < seqA.length; k++) {
      let lo = 0;
      let hi = tails.length;
      while (lo < hi) {
        const mid = (lo + hi) >> 1;
        if (seqA[tails[mid]] < seqA[k]) lo = mid + 1;
        else hi = mid;
      }
      prev[k] = lo > 0 ? tails[lo - 1] : -1;
      tails[lo] = k;
    }
    const anchors: number[] = [];
    for (let k = tails[tails.length - 1]; k >= 0; k = prev[k]) anchors.push(k);
    // anchors 는 뒤에서 앞 순서. 기준점 사이 구간을 넣는다.
    let endA = aHi;
    let endB = bHi;
    for (const k of anchors) {
      const i = seqA[k];
      const j = seqB[k];
      if (i + 1 < endA || j + 1 < endB) stack.push(i + 1, endA, j + 1, endB);
      endA = i;
      endB = j;
    }
    if (aLo < endA || bLo < endB) stack.push(aLo, endA, bLo, endB);
    return true;
  }

  /** Myers O(ND). 차이가 MAX_D 를 넘거나 일의 양 상한에 걸리면 false. */
  private myers(aLo: number, aHi: number, bLo: number, bHi: number): boolean {
    const { a, b } = this;
    const n = aHi - aLo;
    const m = bHi - bLo;
    const max = Math.min(n + m, MAX_D);
    const off = max + 1;
    const v = new Int32Array(2 * max + 3);
    const trace: Int32Array[] = [];
    for (let d = 0; d <= max; d++) {
      trace.push(v.slice(off - d, off + d + 1)); // 색인 k + d
      if ((this.budget -= 2 * d + 1) < 0) return false;
      for (let k = -d; k <= d; k += 2) {
        let x = k === -d || (k !== d && v[off + k - 1] < v[off + k + 1]) ? v[off + k + 1] : v[off + k - 1] + 1;
        let y = x - k;
        const x0 = x;
        while (x < n && y < m && a[aLo + x] === b[bLo + y]) {
          x++;
          y++;
        }
        this.budget -= x - x0;
        v[off + k] = x;
        if (x >= n && y >= m) {
          this.backtrack(trace, d, aLo, bLo, n, m);
          return true;
        }
      }
    }
    return false;
  }

  private backtrack(trace: Int32Array[], dEnd: number, aLo: number, bLo: number, n: number, m: number): void {
    let x = n;
    let y = m;
    for (let d = dEnd; d > 0; d--) {
      const vp = trace[d]; // d 번째 단계에 들어갈 때의 값, 색인 k + d
      const k = x - y;
      const prevK = k === -d || (k !== d && vp[k - 1 + d] < vp[k + 1 + d]) ? k + 1 : k - 1;
      const prevX = vp[prevK + d];
      const prevY = prevX - prevK;
      if (prevK === k + 1) this.insB[bLo + prevY] = 1; // 아래로: B 의 줄이 더해짐
      else this.delA[aLo + prevX] = 1; // 오른쪽으로: A 의 줄이 지워짐
      x = prevX;
      y = prevY;
    }
  }

  ranges(): LineRange[] {
    const { delA, insB, a, b } = this;
    const out: LineRange[] = [];
    let i = 0;
    let j = 0;
    const nA = delA.length;
    const nB = insB.length;
    while (i < nA || j < nB) {
      if (i < nA && j < nB && !delA[i] && !insB[j]) {
        i++;
        j++;
        continue;
      }
      const fromA = i;
      const fromB = j;
      for (;;) {
        if (i < nA && delA[i]) i++;
        else if (j < nB && insB[j]) j++;
        else break;
      }
      if (i === fromA && j === fromB) {
        // 표시가 어긋났다(있어서는 안 됨) — 남은 것을 통째로 바뀐 것으로 두고 끝낸다.
        out.push({ fromA, toA: nA, fromB, toB: nB });
        break;
      }
      let r: LineRange = { fromA, toA: i, fromB, toB: j };
      // 한쪽에만 줄이 더해진(지워진) 범위는, 바로 뒤에 범위의 첫 줄과 같은 줄이 이어지는 동안 아래로 민다.
      // 빈 줄 여럿 가운데 하나가 더해진 경우 범위가 "같은 빈 줄 앞"에 놓이면, 화면 라이브러리가 그 범위를 다음 줄부터로
      // 읽어 표시가 사라지고 그 아래가 한 줄씩 어긋난다 (red team 2026-12-09).
      if (r.fromA === r.toA) {
        while (r.toB < nB && r.toA < nA && !insB[r.toB] && !delA[r.toA] && b[r.fromB] === b[r.toB]) {
          r = { fromA: r.fromA + 1, toA: r.toA + 1, fromB: r.fromB + 1, toB: r.toB + 1 };
        }
      } else if (r.fromB === r.toB) {
        while (r.toA < nA && r.toB < nB && !delA[r.toA] && !insB[r.toB] && a[r.fromA] === a[r.toA]) {
          r = { fromA: r.fromA + 1, toA: r.toA + 1, fromB: r.fromB + 1, toB: r.toB + 1 };
        }
      }
      i = r.toA;
      j = r.toB;
      out.push(r);
    }
    return out;
  }
}

/** 두 글의 바뀐 줄 범위. */
export function diffLineRanges(aLines: string[], bLines: string[], opts: LineDiffOptions = {}): LineRange[] {
  const [ia, ib] = lineIds(aLines, bLines, opts);
  const differ = new Differ(ia, ib);
  differ.run();
  return differ.ranges();
}

/** 비교 한 번의 결과. */
export interface LineDiffResult {
  /** MergeView 에 넘기는 글자 자리 바뀜(공백 무시 때는 공백만 다른 줄의 바뀜도 들어 있다 — 좌표를 맞추려고). */
  changes: Change[];
  /** 다른 곳(줄 범위). 공백만 다른 줄은 들어 있지 않다. */
  ranges: LineRange[];
  /** 다른 곳마다의 시작 자리(글자) — [이전]·[다음]이 서는 곳. */
  startsA: number[];
  startsB: number[];
  /** 공백만 달라 "같은 줄"로 본 줄의 시작 자리(글자) — 화면이 바뀜 표시를 지운다. */
  wsOnlyA: number[];
  wsOnlyB: number[];
}

/**
 * 두 글을 줄 단위로 맞추고, 작은 바뀐 묶음은 글자 단위로 다시 나눈다.
 * 공백 무시 때 공백만 다른 줄도 changes 에는 넣는다: 화면 라이브러리는 "안 바뀐 구간"의 글자 수가 양쪽이 같다고 보고
 * 줄 맞춤·접기를 계산하므로, 빼면 한쪽만 펼쳐지거나 빈 칸이 끼어든다 (red team 2026-12-09). 대신 ranges·wsOnly 로 가려낸다.
 */
export function computeLineDiff(a: string, b: string, opts: LineDiffOptions = {}): LineDiffResult {
  const res: LineDiffResult = { changes: [], ranges: [], startsA: [], startsB: [], wsOnlyA: [], wsOnlyB: [] };
  if (a === b) return res;
  const la = splitLines(a);
  const lb = splitLines(b);
  const ranges = diffLineRanges(la.text, lb.text, opts);
  res.ranges = ranges;
  const out = res.changes;
  // 같은 줄로 맞춘 구간 [iFrom, iTo) ↔ [jFrom, …) 에서 공백만 다른 줄을 바뀜으로 넣는다.
  const sameStretch = (iFrom: number, iTo: number, jFrom: number) => {
    if (!opts.ignoreWhitespace) return;
    for (let i = iFrom, j = jFrom; i < iTo; i++, j++) {
      const ta = la.text[i];
      const tb = lb.text[j];
      if (ta === tb || tb === undefined) continue;
      let pre = 0;
      const max = Math.min(ta.length, tb.length);
      while (pre < max && ta.charCodeAt(pre) === tb.charCodeAt(pre)) pre++;
      let suf = 0;
      while (suf < max - pre && ta.charCodeAt(ta.length - 1 - suf) === tb.charCodeAt(tb.length - 1 - suf)) suf++;
      out.push(new Change(la.starts[i] + pre, la.starts[i] + ta.length - suf, lb.starts[j] + pre, lb.starts[j] + tb.length - suf));
      res.wsOnlyA.push(la.starts[i]);
      res.wsOnlyB.push(lb.starts[j]);
    }
  };
  let doneA = 0;
  let doneB = 0;
  for (const r of ranges) {
    sameStretch(doneA, r.fromA, doneB);
    doneA = r.toA;
    doneB = r.toB;
    let fromA = la.starts[r.fromA];
    let toA = la.starts[r.toA];
    let fromB = lb.starts[r.fromB];
    let toB = lb.starts[r.toB];
    // 파일 끝에 닿은 범위: 마지막 줄 뒤에는 줄 끝 글자가 없다. 한쪽만 줄이 더 있으면 그 앞의 줄 끝 글자를 범위에 넣는다.
    if (toA > a.length) {
      toA = a.length;
      if (fromA > a.length) fromA = a.length;
      else if (r.fromB === r.toB && r.fromA > 0) fromA -= 1;
    }
    if (toB > b.length) {
      toB = b.length;
      if (fromB > b.length) fromB = b.length;
      else if (r.fromA === r.toA && r.fromB > 0) fromB -= 1;
    }
    res.startsA.push(Math.min(la.starts[Math.min(r.fromA, la.text.length - 1)], a.length));
    res.startsB.push(Math.min(lb.starts[Math.min(r.fromB, lb.text.length - 1)], b.length));
    const lenA = toA - fromA;
    const lenB = toB - fromB;
    if (lenA === 0 && lenB === 0) continue;
    if (lenA > 0 && lenB > 0 && lenA + lenB <= INLINE_MAX) {
      const inner = charDiff(a.slice(fromA, toA), b.slice(fromB, toB), { scanLimit: 500 });
      if (inner.length) {
        for (const c of inner) out.push(new Change(fromA + c.fromA, fromA + c.toA, fromB + c.fromB, fromB + c.toB));
        continue;
      }
      // 글자로는 같다(있어서는 안 됨) — 통째로 표시
    }
    out.push(new Change(fromA, toA, fromB, toB));
  }
  sameStretch(doneA, la.text.length, doneB);
  return res;
}

/** MergeView 의 diffConfig.override 로 쓰는 비교 함수를 만든다. */
export function makeLineDiff(opts: LineDiffOptions = {}): (a: string, b: string) => readonly Change[] {
  return (a, b) => computeLineDiff(a, b, opts).changes;
}

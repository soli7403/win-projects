import { describe, expect, it } from 'vitest';
import { Chunk, type Change } from '@codemirror/merge';
import { Text } from '@codemirror/state';
import { computeLineDiff, diffLineRanges, makeLineDiff, splitLines } from './lineDiff';

/** 비교 결과를 A 에 적용하면 B 가 되는지(결과가 맞는 편집인지) 본다. */
function apply(a: string, b: string, changes: readonly Change[]): string {
  let out = '';
  let at = 0;
  for (const c of changes) {
    expect(c.fromA).toBeGreaterThanOrEqual(at);
    out += a.slice(at, c.fromA) + b.slice(c.fromB, c.toB);
    at = c.toA;
  }
  return out + a.slice(at);
}

function check(a: string, b: string, opts = {}): readonly Change[] {
  const changes = makeLineDiff(opts)(a, b);
  expect(apply(a, b, changes)).toBe(b);
  return changes;
}

describe('splitLines', () => {
  it('줄과 시작 자리', () => {
    expect(splitLines('a\nbc\n')).toEqual({ text: ['a', 'bc', ''], starts: [0, 2, 5, 6] });
    expect(splitLines('')).toEqual({ text: [''], starts: [0, 1] });
  });
});

describe('diffLineRanges', () => {
  it('같으면 없음', () => {
    expect(diffLineRanges(['a', 'b'], ['a', 'b'])).toEqual([]);
  });
  it('가운데 줄 바뀜·더함·지움', () => {
    expect(diffLineRanges(['a', 'b', 'c'], ['a', 'X', 'c'])).toEqual([{ fromA: 1, toA: 2, fromB: 1, toB: 2 }]);
    expect(diffLineRanges(['a', 'c'], ['a', 'b', 'c'])).toEqual([{ fromA: 1, toA: 1, fromB: 1, toB: 2 }]);
    expect(diffLineRanges(['a', 'b', 'c'], ['a', 'c'])).toEqual([{ fromA: 1, toA: 2, fromB: 1, toB: 1 }]);
  });
  it('떨어진 두 곳', () => {
    const a = ['1', '2', '3', '4', '5', '6'];
    const b = ['1', 'x', '3', '4', '5', 'y', '6'];
    expect(diffLineRanges(a, b)).toEqual([
      { fromA: 1, toA: 2, fromB: 1, toB: 2 },
      { fromA: 5, toA: 5, fromB: 5, toB: 6 },
    ]);
  });
  it('공백 차이 무시', () => {
    expect(diffLineRanges(['a  b', 'c'], [' a b ', 'c'])).toHaveLength(1);
    expect(diffLineRanges(['a  b', 'c'], [' a b ', 'c'], { ignoreWhitespace: true })).toEqual([]);
  });
});

describe('makeLineDiff', () => {
  it('적용하면 B 가 된다 — 파일 끝 경우들', () => {
    const cases: [string, string][] = [
      ['x', 'x\ny'],
      ['x\ny', 'x'],
      ['x\n', 'x'],
      ['x', 'x\n'],
      ['', 'a'],
      ['a', ''],
      ['x\na', 'x\nb\nc'],
      ['a\nb\nc\n', 'a\nB\nc\n'],
      ['a\nb\nc', 'c\nb\na'],
      ['one\ntwo\nthree\n', 'zero\none\nthree\nfour\n'],
    ];
    for (const [a, b] of cases) check(a, b);
  });
  it('같으면 빈 결과', () => {
    expect(makeLineDiff()('a\nb', 'a\nb')).toEqual([]);
  });
  it('바뀐 줄 안에서는 바뀐 글자만', () => {
    const changes = check('alpha\nport = 8080\nomega\n', 'alpha\nport = 9090\nomega\n');
    // 줄 전체(12자)가 아니라 숫자 부분만
    const size = changes.reduce((n, c) => n + (c.toA - c.fromA), 0);
    expect(size).toBeLessThan(6);
    expect(changes[0].fromA).toBeGreaterThanOrEqual('alpha\nport = '.length);
  });
  it('흩어진 차이를 한 덩어리로 뭉개지 않는다', () => {
    const a: string[] = [];
    for (let i = 0; i < 20000; i++) a.push(`line ${i} value=${(i * 7919) % 10007}`);
    const b = a.slice();
    for (let i = 100; i < 20000; i += 500) b[i] = `${b[i]} CHANGED`;
    b.splice(7777, 0, 'inserted line');
    const ranges = diffLineRanges(a, b);
    expect(ranges.length).toBe(41);
    check(a.join('\n'), b.join('\n'));
  });
  it('반복 줄이 많아도(기준점 없음) 맞는 편집을 낸다', () => {
    const a: string[] = [];
    const b: string[] = [];
    for (let i = 0; i < 6000; i++) {
      a.push(i % 3 === 0 ? '{' : i % 3 === 1 ? '  x' : '}');
      b.push(i % 3 === 0 ? '{' : i % 3 === 1 ? (i % 300 === 1 ? '  y' : '  x') : '}');
    }
    check(a.join('\n'), b.join('\n'));
  });
  // 혼자 돌리면 경우마다 3초 안이다(이 PC 에서 잰 값은 docs/decisions.md D234). 전체 시험은 여러 파일이 함께 돌아 느려지므로
  // 여기서는 "끝없이 늘어나지 않는다"만 본다 — 한도 10초. 잰 값은 DT_PERF=1 로 돌리면 오류 문구로 보인다.
  it('10MB·20만 줄 두 파일을 멈추지 않고 비교한다 (차이 1%·50%·전부 다름)', () => {
    const a: string[] = [];
    for (let i = 0; i < 200000; i++) a.push(`line ${i} value=${(i * 7919) % 10007} some text here for padding abcdefghij ${i % 13}`);
    const aText = a.join('\n');
    expect(aText.length).toBeGreaterThan(10_000_000);
    const mutate = (pct: number) => {
      const out: string[] = [];
      let s = 42;
      for (let i = 0; i < a.length; i++) {
        s = (s * 1103515245 + 12345) & 0x7fffffff;
        const r = (s % 10000) / 100;
        if (r < pct / 3) continue;
        if (r < (2 * pct) / 3) {
          out.push(`${a[i]} CHANGED`);
          continue;
        }
        if (r < pct) out.push(`new inserted line ${i}`);
        out.push(a[i]);
      }
      return out.join('\n');
    };
    const timings: string[] = [];
    for (const [label, bText] of [
      ['1%', mutate(1)],
      ['50%', mutate(50)],
      ['all', a.map((_, i) => `zz${i} other content entirely ${(i * 31) % 977}`).join('\n')],
    ] as const) {
      const t0 = performance.now();
      const changes = makeLineDiff()(aText, bText);
      const ms = performance.now() - t0;
      timings.push(`${label}: ${Math.round(ms)}ms, ${changes.length} changes`);
      expect(ms, timings.join(' | ')).toBeLessThan(10000);
      expect(apply(aText, bText, changes)).toBe(bText);
    }
    if ((globalThis as { process?: { env?: Record<string, string | undefined> } }).process?.env?.DT_PERF) throw new Error(`lineDiff 10MB — ${timings.join(' | ')}`);
  }, 60000);
});

// 독립 red team 검증(2026-12-09)에서 나온 문제의 회귀 시험.
describe('화면 라이브러리의 묶음(Chunk)으로 본 결과', () => {
  /** 묶음 밖의 줄은 양쪽이 짝마다 같아야 하고(공백 무시 때는 공백을 뺀 것이), 빈 묶음이 없어야 한다. */
  function chunkCheck(a: string, b: string, opts: { ignoreWhitespace?: boolean } = {}) {
    const ta = Text.of(a.split('\n'));
    const tb = Text.of(b.split('\n'));
    const chunks = Chunk.build(ta, tb, { override: makeLineDiff(opts) });
    const key = (s: string) => (opts.ignoreWhitespace ? s.replace(/\s+/g, '') : s);
    let posA = 0;
    let posB = 0;
    const outside = (endA: number, endB: number) => {
      const sa = a.slice(posA, Math.min(endA, a.length));
      const sb = b.slice(posB, Math.min(endB, b.length));
      expect(sa.split('\n').map(key)).toEqual(sb.split('\n').map(key));
    };
    for (const c of chunks) {
      expect(c.fromA < c.toA || c.fromB < c.toB, `빈 묶음 A[${c.fromA},${c.toA}) B[${c.fromB},${c.toB})`).toBe(true);
      outside(c.fromA, c.fromB);
      posA = c.toA;
      posB = c.toB;
    }
    outside(a.length + 1, b.length + 1);
    return chunks;
  }

  it('빈 줄 옆에 빈 줄을 더하거나 빼도 묶음이 비지 않고 아래 줄이 어긋나지 않는다', () => {
    const a = ['top1', 'foo', '', 'bar', 'x', 'y', 'z', 'last'].join('\n');
    const b = ['top2', 'foo', '', '', 'bar', 'x', 'y', 'z', 'last'].join('\n');
    expect(chunkCheck(a, b)).toHaveLength(2);
    expect(chunkCheck(b, a)).toHaveLength(2);
    // 범위는 같은 빈 줄들 뒤로 밀린다
    expect(diffLineRanges(['k', '', 'm'], ['k', '', '', 'm'])).toEqual([{ fromA: 2, toA: 2, fromB: 2, toB: 3 }]);
    expect(diffLineRanges(['k', '', '', 'm'], ['k', '', 'm'])).toEqual([{ fromA: 2, toA: 3, fromB: 2, toB: 2 }]);
  });

  it('무작위 입력(빈 줄·공백 변형 포함)에서 묶음 밖 줄이 언제나 짝이 맞는다', () => {
    const alphabet = ['a', 'b', '', '', ' a', 'a ', 'a  b', 'a b', 'ab', '\t'];
    let seed = 7;
    const rnd = (n: number) => {
      seed = (seed * 1103515245 + 12345) & 0x7fffffff;
      return seed % n;
    };
    for (let round = 0; round < 4000; round++) {
      const la = Array.from({ length: rnd(13) }, () => alphabet[rnd(alphabet.length)]);
      const lb = round % 2 ? Array.from({ length: rnd(13) }, () => alphabet[rnd(alphabet.length)]) : la.flatMap((x) => (rnd(4) === 0 ? [] : rnd(4) === 0 ? [x, alphabet[rnd(alphabet.length)]] : [x]));
      const a = la.join('\n');
      const b = lb.join('\n');
      for (const ignoreWhitespace of [false, true]) {
        check(a, b, { ignoreWhitespace });
        chunkCheck(a, b, { ignoreWhitespace });
      }
    }
  });
});

describe('computeLineDiff — 공백 무시', () => {
  it('공백을 모두 뺀 것이 같으면 같은 줄이다 (명세 compare.md §3)', () => {
    expect(diffLineRanges(['x = 1'], ['x=1'], { ignoreWhitespace: true })).toEqual([]);
    expect(diffLineRanges(['x = 1'], ['x=1'])).toHaveLength(1);
  });

  it('공백만 다른 줄은 다른 곳으로 세지 않지만, 좌표를 맞추려고 바뀜에는 넣는다', () => {
    const a = ['if (x) {', '    go();', '    stop();', '}', 'end'].join('\n');
    const b = ['if (x) {', '\tgo();', '\tstop();', '}', 'END'].join('\n');
    const r = computeLineDiff(a, b, { ignoreWhitespace: true });
    expect(r.ranges).toEqual([{ fromA: 4, toA: 5, fromB: 4, toB: 5 }]);
    expect(r.startsB).toEqual([b.indexOf('END')]);
    expect(r.wsOnlyA).toEqual([a.indexOf('    go'), a.indexOf('    stop')]);
    expect(r.wsOnlyB).toEqual([b.indexOf('\tgo'), b.indexOf('\tstop')]);
    // 바뀜을 적용하면 B 가 된다 = 안 바뀐 구간의 글자 수가 양쪽이 같다
    expect(apply(a, b, r.changes)).toBe(b);
    // 공백만 다른 줄의 바뀜은 다른 부분(들여쓰기)만 가리킨다
    expect(r.changes[0]).toMatchObject({ fromA: a.indexOf('    go'), toA: a.indexOf('go'), fromB: b.indexOf('\tgo'), toB: b.indexOf('go') });
    // 끄면 그 줄들도 다른 곳이다
    expect(computeLineDiff(a, b).ranges).toHaveLength(2);
    expect(computeLineDiff(a, b).wsOnlyA).toEqual([]);
  });
});

describe('일의 양 상한', () => {
  it('구간마다 기준점이 하나씩만 나오게 만든 입력에도 멈추지 않는다', () => {
    // S_i = S_{i-1} + [u_i, u_{i-1}], B 는 그 앞에 B 에만 있는 줄을 하나씩 — 기준점 나누기가 한 번에 한 줄씩만 줄어든다.
    const k = 16000;
    const a: string[] = [];
    const b: string[] = [];
    for (let i = 1; i <= k; i++) {
      a.push(`u${i}`, `u${i - 1}`);
      b.push(`only-b-${i}`, `u${i}`, `u${i - 1}`);
    }
    const t0 = performance.now();
    const changes = makeLineDiff()(a.join('\n'), b.join('\n'));
    const ms = performance.now() - t0;
    // 상한이 없으면 분 단위로 걸린다. 다른 시험과 함께 돌 때는 느려지므로(단독 6초대 → 9초대) 판정은 넉넉히 잡는다.
    expect(ms).toBeLessThan(30000);
    expect(apply(a.join('\n'), b.join('\n'), changes)).toBe(b.join('\n'));
  }, 60000);
});

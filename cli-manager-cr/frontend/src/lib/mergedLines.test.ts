import { describe, expect, it } from 'vitest';
import { LineStore, clampMaxLines, compileFilter, fmtClock, fmtSaveLine, textWidth, toMLine, type MLine } from './mergedLines';

const L = (sid: string, text: string, kind = '', t = 0): MLine => ({ sid, t, text, kind, label: sid });

describe('compileFilter', () => {
  const none = new Set<string>();
  it('plain text is case-insensitive, exclude inverts, marks always pass', () => {
    const f = compileFilter({ text: 'error', regex: false, exclude: false, hidden: none });
    expect(f.invalid).toBe(false);
    expect(f.match(L('a', 'DB ERROR timeout'))).toBe(true);
    expect(f.match(L('a', 'GET / 200'))).toBe(false);
    expect(f.match(L('a', '— a 끊김 —', 'down'))).toBe(true);
    const x = compileFilter({ text: 'error', regex: false, exclude: true, hidden: none });
    expect(x.match(L('a', 'DB ERROR timeout'))).toBe(false);
    expect(x.match(L('a', 'GET / 200'))).toBe(true);
  });
  it('regex, invalid regex does not filter text', () => {
    const f = compileFilter({ text: ' 5\\d\\d ', regex: true, exclude: false, hidden: none });
    expect(f.match(L('a', 'GET / 503 1ms'))).toBe(true);
    expect(f.match(L('a', 'GET / 200 1ms'))).toBe(false);
    const bad = compileFilter({ text: '(', regex: true, exclude: false, hidden: none });
    expect(bad.invalid).toBe(true);
    expect(bad.match(L('a', 'anything'))).toBe(true);
  });
  it('hidden sessions are dropped, including their marks; skip mark (no session) stays', () => {
    const f = compileFilter({ text: '', regex: false, exclude: false, hidden: new Set(['b']) });
    expect(f.match(L('b', 'x'))).toBe(false);
    expect(f.match(L('b', 'm', 'start'))).toBe(false);
    expect(f.match(L('', '— 3줄 건너뜀 —', 'skip'))).toBe(true);
  });
});

describe('LineStore', () => {
  it('keeps the newest lines with 10% slack and tracks trimmed view rows', () => {
    const st = new LineStore(1000);
    for (let i = 0; i < 2000; i++) st.append([L('a', `l${i}`)]);
    // 1000 + 1000(최소 여유) 까지는 지우지 않는다
    expect(st.total).toBe(2000);
    st.append([L('a', 'l2000')]);
    expect(st.total).toBe(1000);
    expect(st.at(0)?.text).toBe('l1001');
    expect(st.at(st.shown - 1)?.text).toBe('l2000');
    expect(st.viewTrimmed).toBe(1001);
    expect(st.viewAppended).toBe(2001);
  });
  it('filters, re-filters over everything kept', () => {
    const st = new LineStore();
    st.append([L('a', 'ok'), L('b', 'error 1'), L('a', 'error 2')]);
    st.setFilter(compileFilter({ text: 'error', regex: false, exclude: false, hidden: new Set() }).match);
    expect(st.shown).toBe(2);
    st.append([L('b', 'fine'), L('b', 'ERROR 3')]);
    expect(st.visible().map((l) => l.text)).toEqual(['error 1', 'error 2', 'ERROR 3']);
    st.setFilter(compileFilter({ text: '', regex: false, exclude: false, hidden: new Set(['b']) }).match);
    expect(st.visible().map((l) => l.text)).toEqual(['ok', 'error 2']);
    expect(st.total).toBe(5);
  });
  it('pause holds lines, resume applies them in order', () => {
    const st = new LineStore();
    st.append([L('a', '1')]);
    st.setPaused(true);
    st.append([L('a', '2'), L('a', '3')]);
    expect(st.shown).toBe(1);
    expect(st.heldCount).toBe(2);
    st.setPaused(false);
    expect(st.visible().map((l) => l.text)).toEqual(['1', '2', '3']);
    expect(st.heldCount).toBe(0);
  });
  it('setMax trims at once, clear empties', () => {
    const st = new LineStore(MAXL());
    for (let i = 0; i < 100; i++) st.append([L('a', String(i))]);
    st.setMax(10);
    expect(st.total).toBe(10);
    expect(st.at(0)?.text).toBe('90');
    st.clear();
    expect(st.total).toBe(0);
    expect(st.shown).toBe(0);
    st.append([L('a', 'x')]);
    expect(st.at(0)?.text).toBe('x');
  });
  it('handles 4800 lines per second for 60 seconds quickly', () => {
    const st = new LineStore(200000);
    const t0 = performance.now();
    for (let s = 0; s < 60 * 7; s++) {
      const batch: MLine[] = [];
      for (let i = 0; i < 700; i++) batch.push(L(`s${i % 4}`, `GET /api/order/${i} 200 12ms user=${s}`));
      st.append(batch);
    }
    const ms = performance.now() - t0;
    expect(st.total).toBeLessThanOrEqual(220000);
    expect(ms).toBeLessThan(3000);
  });
});

function MAXL() {
  return 1000;
}

describe('format', () => {
  it('clock and save line in local time', () => {
    const tm = new Date(2026, 11, 4, 9, 8, 7, 6).getTime();
    expect(fmtClock(tm)).toBe('09:08:07.006');
    expect(fmtSaveLine({ sid: 's', t: tm, text: 'GET /', kind: '', label: 'web (2)' })).toBe('2026-12-04 09:08:07.006  web (2)  GET /\n');
  });
  it('textWidth: 한글·한자는 두 칸', () => {
    expect(textWidth('web-01')).toBe(6);
    expect(textWidth('로컬 터미널 (2)')).toBe(15);
    expect(textWidth('合并')).toBe(4);
  });
  it('clampMaxLines and toMLine', () => {
    expect(clampMaxLines(undefined)).toBe(200000);
    expect(clampMaxLines(10)).toBe(50000);
    expect(clampMaxLines(5e6)).toBe(1000000);
    expect(toMLine(['s1', 5, 'x', '', 'web'])).toEqual({ sid: 's1', t: 5, text: 'x', kind: '', label: 'web' });
  });
});

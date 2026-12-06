import { describe, expect, it } from 'vitest';
import { termFontFamily } from './fonts';

describe('termFontFamily', () => {
  const def = "'Cascadia Mono', 'D2Coding', Consolas, 'Malgun Gothic', monospace";
  it('맥이 아니면 그대로', () => {
    expect(termFontFamily(def, false)).toBe(def);
    expect(termFontFamily(undefined, false)).toBeUndefined();
  });
  it('맥: 끝의 monospace 앞에 맥 글꼴을 끼운다', () => {
    expect(termFontFamily(def, true)).toBe("'Cascadia Mono', 'D2Coding', Consolas, 'Malgun Gothic', ui-monospace, 'SF Mono', Menlo, monospace");
  });
  it('맥: 이미 맥 글꼴이 있으면 그대로', () => {
    expect(termFontFamily('Menlo, monospace', true)).toBe('Menlo, monospace');
    expect(termFontFamily("'SF Mono'", true)).toBe("'SF Mono'");
  });
  it('맥: 일반 글꼴 이름이 없거나 비면 끝에 붙인다', () => {
    expect(termFontFamily('D2Coding', true)).toBe("D2Coding, ui-monospace, 'SF Mono', Menlo, monospace");
    expect(termFontFamily('', true)).toBe("ui-monospace, 'SF Mono', Menlo, monospace");
  });
});

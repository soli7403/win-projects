// 탭 구역 스타일의 약속 (D238, spec/ui/shell.md §2.1a, spec/ui/tokens.md §3).
// jsdom 은 배치를 계산하지 않아 화면 시험으로는 잡지 못하는 것들을 스타일 글로 지킨다.
// 실제 배치는 scripts/tab-overflow-check.mjs 가 브라우저로 확인한다(짧은 제목 탭 포함).
import { describe, expect, it } from 'vitest';
// 테스트 실행기는 가져온 css 를 빈 내용으로 바꾸므로 파일을 직접 읽는다. 이 프로젝트에는 node 타입이 없다.
// @ts-expect-error node:fs 의 타입 선언이 없다
import { readFileSync } from 'node:fs';

/** 이 파일 기준의 경로를 글자로 읽는다. */
function read(name: string): string {
  const path = decodeURIComponent(new URL(name, import.meta.url).pathname).replace(/^\/([A-Za-z]:)/, '$1');
  return String(readFileSync(path, 'utf8'));
}

const css = read('./app.css').replace(/\/\*[\s\S]*?\*\//g, '');

/** 선택자가 정확히 같은 규칙들의 선언을 모은다. */
function rule(selector: string): string {
  const out: string[] = [];
  for (const m of css.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
    if (m[1].split(',').some((s: string) => s.trim() === selector)) out.push(m[2]);
  }
  return out.join(';');
}

describe('탭 구역 스타일', () => {
  it('탭의 최소 폭은 고정 120px 이다', () => {
    expect(rule('.tab')).toMatch(/min-width:\s*120px/);
  });

  it('탭 구역 안의 탭에 다른 최소 폭을 주지 않는다 — %·min() 은 내용 너비 계산에서 0 으로 풀려 짧은 제목 탭 몇 개만으로 넘친다', () => {
    for (const m of css.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
      if (!/\.tab-strip\b/.test(m[1]) || !/\.tab\b(?!-)/.test(m[1])) continue;
      expect(m[2], m[1].trim()).not.toMatch(/min-width/);
    }
  });

  it('탭 구역은 코드로만 옮긴다(overflow hidden) — auto 면 끌 때 브라우저의 자동 스크롤이 겹친다', () => {
    const r = rule('.tab-strip');
    expect(r).toMatch(/overflow:\s*hidden/);
    expect(r).not.toMatch(/overflow(-x)?:\s*(auto|scroll)/);
    expect(r).toMatch(/min-width:\s*0/);
  });

  it('+ · SFTP 와 넘침 버튼은 줄어들지 않는다', () => {
    expect(rule('.tabbar > .icon-btn')).toMatch(/flex:\s*none/);
    expect(rule('.tab-nav')).toMatch(/flex:\s*none/);
    expect(rule('.tab-nav .icon-btn')).toMatch(/width:\s*22px/);
  });

  it('메뉴는 잠금 화면보다 위에 그려지므로(z-index) 잠긴 동안에는 그리지 않아야 한다 — App 이 지킨다', () => {
    const app = read('../App.tsx');
    expect(app).toMatch(/\{!locked && <ContextMenuHost \/>\}/);
    expect(app.match(/<ContextMenuHost \/>/g)).toHaveLength(1);
  });
});

// 도움말의 운영체제별 글·맥 단축키 표기·맥 그림 (D210).
import { describe, expect, it } from 'vitest';
import ko from '../../../locales/help/ko.md?raw';
import en from '../../../locales/help/en.md?raw';
import { forPlatform, helpImage, parseHelp, plainText, type HelpBlock, type HelpTopic } from './help';

const SRC = ['## T {#t}', '', '공통 Ctrl+Shift+F', '::: win', 'Windows 만', ':::', '::: mac', '맥만 Alt+방향키', ':::', '취소는 [[Ctrl+C]], 글자 Ctrl+= / - / 0'].join('\n');

/** 항목의 모든 글(제목·본문·표·그림 설명). */
const allText = (topics: HelpTopic[]) =>
  topics.map((x) => [x.title, ...x.blocks.map(blockWords)].join(' ')).join('\n');

function blockWords(b: HelpBlock): string {
  switch (b.kind) {
    case 'ul':
    case 'ol':
      return b.items.map((i) => [i.text, ...i.sub].join(' ')).join(' ');
    case 'table':
      return [...b.head, ...b.rows.flat()].join(' ');
    case 'qa':
      return `${b.q} ${b.a}`;
    case 'img':
      return b.alt;
    default:
      return b.text;
  }
}

describe('운영체제별 글 (D210)', () => {
  it('Windows 는 win 구역만, 표시 줄은 지우고 [[…]] 는 글 그대로', () => {
    expect(forPlatform(SRC, false)).toBe(['## T {#t}', '', '공통 Ctrl+Shift+F', 'Windows 만', '취소는 Ctrl+C, 글자 Ctrl+= / - / 0'].join('\n'));
  });

  it('맥은 mac 구역만, 단축키는 맥 기호, [[Ctrl+C]] 는 진짜 Ctrl(⌃C)', () => {
    expect(forPlatform(SRC, true)).toBe(['## T {#t}', '', '공통 ⇧⌘F', '맥만 ⌥방향키', '취소는 ⌃C, 글자 ⌘= / - / 0'].join('\n'));
  });

  it('표 줄도 구역으로 고를 수 있다(표가 이어진다)', () => {
    const src = ['## T {#t}', '', '| 키 | 일 |', '|---|---|', '| Ctrl+K | 빠른 연결 |', '::: win', '| F11 | 최대화 |', ':::', '::: mac', '| ⌃⌘F | 전체 화면 |', ':::'].join('\n');
    const [w] = parseHelp(forPlatform(src, false));
    const [m] = parseHelp(forPlatform(src, true));
    expect(w.blocks).toEqual([{ kind: 'table', head: ['키', '일'], rows: [['Ctrl+K', '빠른 연결'], ['F11', '최대화']] }]);
    expect(m.blocks).toEqual([{ kind: 'table', head: ['키', '일'], rows: [['⌘K', '빠른 연결'], ['⌃⌘F', '전체 화면']] }]);
  });

  it('실제 도움말: 구역 표시가 짝을 이루고, 맥 판에는 Ctrl+ 표기와 [[ ]] 가 남지 않는다', () => {
    for (const [lang, src] of [['ko', ko], ['en', en]] as const) {
      let open = false;
      for (const line of src.split('\n')) {
        const t = line.trim();
        if (/^:::\s*(win|mac)$/.test(t)) {
          expect(open, `${lang}: 구역 안에서 다시 열림 — ${t}`).toBe(false);
          open = true;
        } else if (t === ':::') {
          expect(open, `${lang}: 열지 않은 구역을 닫음`).toBe(true);
          open = false;
        }
      }
      expect(open, `${lang}: 닫히지 않은 구역`).toBe(false);
      const mac = allText(parseHelp(forPlatform(src, true)));
      expect(mac, lang).not.toMatch(/\bCtrl\+|\bAlt\+|\[\[|^:::/m);
      expect(allText(parseHelp(forPlatform(src, false))), lang).not.toMatch(/\[\[|^:::/m);
    }
  });

  it('맥 판에도 Windows 판과 같은 항목이 같은 순서로 있고, 맥 판에만 "맥에서 쓰기" 항목이 있다', () => {
    for (const src of [ko, en]) {
      const w = parseHelp(forPlatform(src, false)).map((x) => x.id);
      const m = parseHelp(forPlatform(src, true)).map((x) => x.id);
      expect(m.filter((id) => id !== 'mac')).toEqual(w);
      expect(m).toContain('mac');
      expect(w).not.toContain('mac');
    }
  });

  it('맥 판 한국어·영어의 항목 id 가 같은 순서로 같다', () => {
    expect(parseHelp(forPlatform(ko, true)).map((x) => x.id)).toEqual(parseHelp(forPlatform(en, true)).map((x) => x.id));
  });

  it('맥 판에는 Windows 전용 기능 안내가 없다', () => {
    const mac = plainText(allText(parseHelp(forPlatform(ko, true))));
    for (const w of ['Windows 로그인으로 열기', 'Windows 알림', 'Windows 를 잠그', 'Microsoft Store', 'F11']) expect(mac, w).not.toContain(w);
  });
});

describe('맥 그림 (D210)', () => {
  const imgs = { 'ko/a.png': '/k/a', 'ko/mac/a.png': '/km/a', 'en/mac/b.png': '/em/b', 'ko/b.png': '/k/b' };
  it('맥이면 mac 그림(그 언어 → 영어 → 한국어)을 먼저, 없으면 보통 그림', () => {
    expect(helpImage('ko', 'a.png', imgs, true)).toBe('/km/a');
    expect(helpImage('ko', 'b.png', imgs, true)).toBe('/em/b');
    expect(helpImage('de', 'a.png', imgs, true)).toBe('/km/a');
  });
  it('맥 판 본문이 가리키는 그림마다 그 언어의 맥 그림이 있다(npm run help:capture -- --mac)', () => {
    for (const [lang, src] of [['ko', ko], ['en', en]] as const) {
      const imgs = parseHelp(forPlatform(src, true)).flatMap((x) => x.blocks).filter((b): b is Extract<HelpBlock, { kind: 'img' }> => b.kind === 'img');
      expect(imgs.length, lang).toBeGreaterThanOrEqual(12);
      for (const b of imgs) expect(helpImage(lang, b.src, undefined, true), `${lang}/${b.src}`).toContain(`/${lang}/mac/`);
    }
  });
  it('Windows 는 mac 그림을 쓰지 않는다', () => {
    expect(helpImage('ko', 'a.png', imgs, false)).toBe('/k/a');
    expect(helpImage('ko', 'b.png', imgs, false)).toBe('/k/b');
  });
});

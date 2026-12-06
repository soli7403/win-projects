// 운영체제별 글 고르기 (D210): 도움말(locales/help/*.md)과 사용자 설명서(docs/scenarios*.md, tools/manual/build.mjs)가 함께 쓴다.
// "::: win" / "::: mac" 한 줄부터 ":::" 한 줄까지는 그 운영체제에서만 남기고, 맥이면 단축키 표기를 맥 기호로 바꾼다.
// 셸로 가는 진짜 Ctrl 은 "[[Ctrl+C]]" 로 적는다(Windows "Ctrl+C", 맥 "⌃C"). 화면 코드(React·i18n)에 기대지 않는다.

import { macKeyText } from './keys';

const PLATFORM_OPEN_RE = /^:::\s*(win|mac)\s*$/;
const SHELL_KEY_RE = /\[\[([^\]]+)\]\]/g;

/**
 * 본문을 운영체제에 맞춘다(D210): 다른 운영체제의 "::: win|mac … :::" 구역을 빼고 표시 줄을 지운다.
 * 맥이면 단축키를 맥 기호로, "[[Ctrl+C]]" 는 진짜 Ctrl(⌃C)로. Windows 면 "[[Ctrl+C]]" 는 "Ctrl+C".
 * 닫는 ":::" 가 없으면 파일 끝까지 그 구역이다.
 */
export function forPlatform(src: string, mac: boolean): string {
  const want = mac ? 'mac' : 'win';
  const out: string[] = [];
  let only: string | null = null;
  for (const line of src.replace(/\r\n/g, '\n').split('\n')) {
    const t = line.trim();
    const open = PLATFORM_OPEN_RE.exec(t);
    if (open) {
      only = open[1];
      continue;
    }
    if (t === ':::') {
      only = null;
      continue;
    }
    if (only !== null && only !== want) continue;
    if (!mac) {
      out.push(line.replace(SHELL_KEY_RE, '$1'));
      continue;
    }
    // 진짜 Ctrl 조각은 그대로 두고 나머지만 맥 기호로.
    let shown = '';
    let at = 0;
    for (const m of line.matchAll(SHELL_KEY_RE)) {
      shown += macKeyText(line.slice(at, m.index), true) + m[1].replace(/\bCtrl\+/g, '⌃');
      at = (m.index ?? 0) + m[0].length;
    }
    out.push(shown + macKeyText(line.slice(at), true));
  }
  return out.join('\n');
}

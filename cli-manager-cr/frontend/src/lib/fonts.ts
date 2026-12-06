// 터미널 글꼴 목록을 OS 에 맞게 보탠다 (D209).
// 기본 목록('Cascadia Mono', 'D2Coding', Consolas, 'Malgun Gothic', monospace)은 Windows 글꼴이라 맥에는 하나도 없어
// 끝의 monospace 로 떨어지는데, 맥 WebKit 의 monospace 는 Courier(세리프)다. 저장된 설정·사용자가 고친 목록에도 맞도록
// 그릴 때 맥 고정폭 글꼴을 끼워 넣는다 — 앞의 글꼴이 있으면 그것을 쓰고, 없을 때만 SF Mono·Menlo 로 간다.
import { IS_MAC } from './keys';

/** 맥에서 끼워 넣는 고정폭 글꼴. 한글은 Menlo 에 없어 시스템이 애플 산돌고딕 Neo 로 채운다. */
const MAC_MONO = ['ui-monospace', "'SF Mono'", 'Menlo'];
const GENERIC = /^(monospace|ui-monospace|sans-serif|serif|system-ui)$/i;

export function termFontFamily(family: string | undefined, mac: boolean = IS_MAC): string | undefined {
  if (!mac) return family;
  const parts = (family ?? '').split(',').map((s) => s.trim()).filter(Boolean);
  const names = parts.map((s) => s.replace(/^['"]|['"]$/g, '').toLowerCase());
  if (names.some((n) => n === 'sf mono' || n === 'menlo' || n === 'ui-monospace')) return family;
  const iGeneric = parts.findIndex((s) => GENERIC.test(s.replace(/^['"]|['"]$/g, '')));
  const out = iGeneric < 0 ? [...parts, ...MAC_MONO, 'monospace'] : [...parts.slice(0, iGeneric), ...MAC_MONO, ...parts.slice(iGeneric)];
  return out.join(', ');
}

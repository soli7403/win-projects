// 사용자 설명서 원문(docs/scenarios*.md)의 운영체제별 구역 (D212) — 도움말과 같은 규칙(platformText.ts).
import { describe, expect, it } from 'vitest';
import ko from '../../../docs/scenarios.md?raw';
import en from '../../../docs/scenarios.en.md?raw';
import { forPlatform } from './platformText';

describe('설명서 원문의 운영체제별 구역 (D212)', () => {
  for (const [lang, src] of [['ko', ko], ['en', en]] as const) {
    it(`${lang}: 구역 표시가 짝을 이루고 겹치지 않는다`, () => {
      let open = false;
      for (const line of src.split('\n')) {
        const t = line.trim();
        if (/^:::\s*(win|mac)$/.test(t)) {
          expect(open, t).toBe(false);
          open = true;
        } else if (t === ':::') {
          expect(open).toBe(true);
          open = false;
        }
      }
      expect(open).toBe(false);
    });

    it(`${lang}: 맥 판에는 Ctrl+·Alt+ 표기·[[ ]]·Windows 전용 안내가 남지 않는다`, () => {
      const mac = forPlatform(src, true);
      expect(mac).not.toMatch(/\bCtrl\+|\bAlt\+|\[\[|^:::|%APPDATA%|installer\.exe|DPAPI|Pageant|F11|WSL/m);
    });

    it(`${lang}: Windows 판에는 맥 전용 안내와 표시가 남지 않는다`, () => {
      const win = forPlatform(src, false);
      expect(win).not.toMatch(/\[\[|^:::|macos-arm64|⌘|Keychain|키체인/m);
      expect(win).toContain('installer.exe');
    });
  }
});

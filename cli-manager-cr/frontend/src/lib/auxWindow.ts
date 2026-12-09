// 편집 창·비교 창이 함께 쓰는 시작 코드: 백엔드 연결, 언어·테마·글꼴 적용, 보관함 잠금 따라가기.
// (모니터 창·통합 로그 창은 각자 같은 일을 한다 — 여기는 새 창 둘이 겹치지 않게 묶은 것이다.)
import { useEffect, useState } from 'react';
import { initBackend, getBackend } from '../ipc/backend';
import { useLang, isLang } from '../i18n';
import type { Store, VaultStatus } from '../ipc/types';
import { termFontFamily } from './fonts';
import { useUi } from '../state/ui';

export interface AuxWindowState {
  /** 백엔드와 설정을 읽었다. false 인 동안은 아무것도 그리지 않는다. */
  ready: boolean;
  /** 보관함이 잠겼다 — 창의 내용을 가린다. */
  locked: boolean;
}

function applySettings(store: Store | undefined): void {
  if (!store) return;
  const lang = store.settings.language;
  if (isLang(lang)) useLang.getState().setLang(lang);
  const root = document.documentElement;
  root.dataset.theme = String(store.settings.theme ?? 'dark');
  const font = termFontFamily(store.settings.fontFamily || undefined);
  if (font) root.style.setProperty('--cm-font', font);
  else root.style.removeProperty('--cm-font');
}

/**
 * 잠길 때 떠 있던 대화상자는 취소로 닫고 메뉴도 닫는다 — 잠금 화면 위에 파일 이름·경로가 남지 않고,
 * 잠긴 뒤 그 대화상자의 답으로 탭이 닫히거나 저장되지 않게 한다 (red team 재확인 2026-12-09).
 */
let dismissing = false; // 닫는 동안 바뀐 상태로 구독이 다시 부르는 것을 막는다
export function dismissOverlays(): void {
  if (dismissing) return;
  dismissing = true;
  try {
    if (useUi.getState().menu) useUi.getState().closeMenu();
    // 취소로 끝난 흐름이 곧바로 다음 대화상자를 띄울 수도 있다 — 빌 때까지(넉넉한 상한 안에서) 취소한다.
    for (let n = 0; n < 100; n++) {
      const first = useUi.getState().dialogs[0];
      if (!first) break;
      useUi.getState().settleDialog(first.kind === 'confirm' ? false : null);
    }
  } finally {
    dismissing = false;
  }
}

/** 보관함 상태를 읽는다. 끝내 못 읽으면 잠긴 것으로 본다(열림을 기본으로 두지 않는다). */
async function readVault(b: ReturnType<typeof getBackend>): Promise<VaultStatus | null> {
  for (let i = 0; i < 3; i++) {
    try {
      return await b.invoke<VaultStatus>('vault.status');
    } catch {
      await new Promise((r) => setTimeout(r, 200));
    }
  }
  return null;
}

export function useAuxWindow(): AuxWindowState {
  const [ready, setReady] = useState(false);
  const [locked, setLocked] = useState(false);
  useLang((s) => s.lang);
  useEffect(() => {
    let cancelled = false;
    let offs: (() => void)[] = [];
    (async () => {
      await initBackend();
      if (cancelled) return;
      const b = getBackend();
      const load = () =>
        b
          .invoke<Store>('store.get')
          .then(applySettings)
          .catch(() => undefined);
      await load();
      // 먼저 구독하고 상태를 읽는다 — 읽는 사이에 바뀐 잠금을 놓치지 않게. 읽는 중에 알림이 왔으면 그쪽이 더 새 값이다.
      let told = false;
      offs = [
        b.on('vault.changed', (open: boolean) => {
          told = true;
          setLocked(!open);
        }),
        b.on('store.changed', () => void load()),
      ];
      const vault = await readVault(b);
      if (cancelled) {
        offs.forEach((off) => off());
        return;
      }
      if (!told) setLocked(vault ? !!vault.initialized && !vault.unlocked : true);
      setReady(true);
      // 못 읽었으면 잠긴 것으로 둔 채 몇 초마다 다시 읽는다 — 보관함이 열려 있으면 잠금 알림이 오지 않아
      // 창이 계속 가려진 채 남는다 (red team 3차 2026-12-09). 알림이 오면 그만 읽는다.
      for (let wait = 2000; !vault && !told && !cancelled; wait = Math.min(wait * 2, 30000)) {
        await new Promise((r) => setTimeout(r, wait));
        if (told || cancelled) break;
        const again = await readVault(b);
        if (again && !told && !cancelled) {
          setLocked(!!again.initialized && !again.unlocked);
          break;
        }
      }
    })();
    return () => {
      cancelled = true;
      offs.forEach((off) => off());
    };
  }, []);
  // 잠긴 동안에는 떠 있던 것뿐 아니라 그 뒤에 생기는 대화상자·메뉴도 곧바로 취소한다
  // (잠기기 전에 보낸 저장의 답이 잠긴 뒤 충돌 물음을 띄우는 경우 등).
  useEffect(() => {
    if (!locked) return;
    dismissOverlays();
    return useUi.subscribe((s) => {
      if (s.dialogs.length || s.menu) dismissOverlays();
    });
  }, [locked]);
  return { ready, locked };
}

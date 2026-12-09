// 컨텍스트 메뉴 호스트. 근거: spec/ui/dialogs.md §1.3.
// 화면 밖으로 넘치면 가장자리에서 8px 안쪽으로 당기고, 바깥 누름·창 포커스 잃음·Esc·항목 선택으로 닫는다.
// below 메뉴(탭 목록, D238)는 위로 당기지 않고 아래 남은 높이 안에서 스크롤하며, 선택된 줄(✓)이 보이게 한다.
import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { Check } from 'lucide-react';
import { useUi } from '../state/ui';

/** below 메뉴의 최소 높이(px): 아래 남은 자리가 이보다 작으면 위로 당긴다. */
const BELOW_MIN = 160;

export function ContextMenuHost() {
  const menu = useUi((s) => s.menu);
  const close = useUi((s) => s.closeMenu);
  const ref = useRef<HTMLDivElement>(null);
  const [pos, setPos] = useState<{ left: number; top: number } | null>(null);

  useLayoutEffect(() => {
    if (!menu || !ref.current) {
      setPos(null);
      return;
    }
    const { offsetWidth: w, offsetHeight: h } = ref.current;
    const left = Math.max(8, Math.min(menu.x, window.innerWidth - w - 8));
    const top = Math.max(8, Math.min(menu.y, window.innerHeight - h - 8));
    setPos({ left, top });
    // 선택된 줄이 스크롤 밖이면 가운데쯤 오게 한다.
    const box = ref.current;
    const cur = box.querySelector<HTMLElement>('[aria-checked="true"]');
    if (cur && box.scrollHeight > box.clientHeight) box.scrollTop = Math.max(0, cur.offsetTop - (box.clientHeight - cur.offsetHeight) / 2);
  }, [menu]);

  // 메뉴 자리가 사라질 때(잠금 등) 떠 있던 메뉴를 닫는다 — 다시 나타났을 때 옛 메뉴가 되살아나지 않게.
  useEffect(() => () => useUi.getState().closeMenu(), []);

  useEffect(() => {
    if (!menu) return;
    const onDown = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) close();
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.stopPropagation();
        close();
      }
    };
    const onBlur = () => close();
    document.addEventListener('mousedown', onDown, true);
    window.addEventListener('keydown', onKey, true);
    window.addEventListener('blur', onBlur);
    return () => {
      document.removeEventListener('mousedown', onDown, true);
      window.removeEventListener('keydown', onKey, true);
      window.removeEventListener('blur', onBlur);
    };
  }, [menu, close]);

  if (!menu) return null;
  return (
    <div
      ref={ref}
      className="ctx-menu"
      role="menu"
      style={{
        left: pos?.left ?? menu.x,
        top: pos?.top ?? menu.y,
        visibility: pos ? 'visible' : 'hidden',
        maxHeight: menu.below ? Math.max(BELOW_MIN, window.innerHeight - menu.y - 8) : undefined,
      }}
      onContextMenu={(e) => e.preventDefault()}
    >
      {menu.items.map((it, i) =>
        it.separator ? (
          <div key={`sep-${i}`} className="ctx-sep" />
        ) : (
          <button
            key={`${it.label}-${i}`}
            role={it.checked === undefined ? 'menuitem' : 'menuitemradio'}
            className={`ctx-item${it.danger ? ' danger' : ''}${it.dot ? ' marked' : ''}`}
            aria-checked={it.checked === undefined ? undefined : it.checked}
            disabled={it.disabled}
            onClick={() => {
              close();
              it.onSelect?.();
            }}
          >
            {it.dot && <span className={`dot ${it.dot}`} />}
            <span className="ctx-label">{it.label}</span>
            {it.shortcut && <span className="kbd">{it.shortcut}</span>}
            {it.checked && <Check size={13} className="ctx-check" aria-hidden />}
          </button>
        ),
      )}
    </div>
  );
}

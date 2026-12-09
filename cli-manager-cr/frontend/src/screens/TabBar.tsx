// 제목 표시줄의 탭 막대. 근거: spec/ui/shell.md §2.1~§2.2, spec/ui/panes.md §6, §8.
// 탭이 많아 넘칠 때(가로 스크롤 · ‹ › ˅ · 선택 탭 보이기 · 끌면서 스크롤)는 §2.1a (D238).
import { useCallback, useEffect, useLayoutEffect, useRef, useState, type DragEvent, type MouseEvent, type WheelEvent } from 'react';
import { ChevronDown, ChevronLeft, ChevronRight, FolderTree, Radio, X } from 'lucide-react';
import { useWorkspace, tabTitle, detachPanes, groupOf, isSplit, type Tab } from '../state/workspace';
import { useUi, type MenuItem } from '../state/ui';
import { paneIds, findPane } from '../lib/layout';
import { isFileDrag, hoverStart, hoverEnd, dropFiles, tabSessionId } from './fileDrag';
import { focusActiveTerminal } from './TerminalView';
// 이 파일은 t 를 탭 변수 이름으로 많이 쓰므로 번역 함수는 tr 로 가져온다(D75).
import { t as tr } from '../i18n';
import { useShortcutLabels } from '../state/shortcuts';
import { AUTO_SPEED, activeMoved, edgeDirection, pageStep, revealDelta, scrollState, wheelStep, type ScrollState } from '../lib/tabScroll';

export const TAB_MIME = 'application/x-dariterm-tab';

/** 끌면서 스크롤: dragover 가 이만큼(ms) 없으면 멈춘다 — 끌기가 끝난 것을 못 들었을 때의 안전장치. */
const AUTO_IDLE_MS = 1500;
/** ‹ › 를 연달아 누르면 이 시간(ms) 안의 누름은 앞선 목표 위치에 이어 쌓는다(부드럽게 옮기는 도중의 위치에서 다시 재지 않게). */
const PAGE_CHAIN_MS = 500;
/** 다 보이지 않던 탭을 눌러 탭이 움직인 뒤, 이 시간(ms) 안에 그 탭의 X 에 떨어진 누름은 닫기로 치지 않는다. */
const CLOSE_GUARD_MS = 600;
/** 보이는 부분이 이보다 좁은 탭은 "X 자리만 보이는" 탭이다 — 그 X 누름은 닫기가 아니라 고르기. */
const SLIVER_PX = 48;
const NO_OVERFLOW: ScrollState = { overflow: false, atStart: true, atEnd: true, compact: false };

/** 탭의 상태 점: 칸 세션 상태를 합친다(shell.md §2.1). */
function tabDot(t: Tab, sessions: Record<string, { info: { state: string }; activity: boolean }>): string {
  const ids = paneIds(t.root)
    .map((pid) => findPane(t.root, pid)?.sessionId)
    .filter((x): x is string => !!x && !!sessions[x]);
  if (ids.length === 0) return 'closed';
  if (ids.some((id) => sessions[id].activity)) return 'activity';
  const states = ids.map((id) => sessions[id].info.state);
  const connected = states.filter((s) => s === 'connected').length;
  if (connected === ids.length) return 'connected';
  if (connected > 0) return 'reconnecting';
  if (states.some((s) => s === 'connecting' || s === 'reconnecting')) return 'connecting';
  if (states.includes('error')) return 'error';
  return 'closed';
}

/** 선택되지 않은 탭의 배경에 섞는 세션 색 비율(%)과 선택된 탭의 비율 (shell.md §2.1). */
const TINT_INACTIVE = 7;
const TINT_ACTIVE = 14;

/**
 * 탭의 색 표시(shell.md §2.1, D103).
 * 색 막대(bar)는 그룹에서 선택된 탭에만 둔다: 세션 색, 없으면 강조색.
 * 선택되지 않은 탭은 세션 색이 있을 때 옅은 배경(tint)만 가진다.
 */
export function tabMark(active: boolean, color: string | undefined): { bar?: string; tint?: string } {
  const c = color || (active ? 'var(--accent)' : undefined);
  if (!c) return {};
  return {
    bar: active ? c : undefined,
    tint: `color-mix(in srgb, ${c} ${active ? TINT_ACTIVE : TINT_INACTIVE}%, transparent)`,
  };
}

/** 탭 막대. group 을 주면 그 그룹의 탭만 보이는 열 안 탭 막대(화면 나누기, ui/shell.md §2.3). */
export function TabBar({ group }: { group?: 0 | 1 }) {
  const allTabs = useWorkspace((s) => s.tabs);
  const scLabels = useShortcutLabels();
  const g: 0 | 1 = group ?? 0;
  const split = isSplit(allTabs);
  const tabs = allTabs.filter((t) => groupOf(t) === g);
  const activeId = useWorkspace((s) => s.activeByGroup[g]);
  const moveTabToGroup = useWorkspace((s) => s.moveTabToGroup);
  const sftpOpen = useUi((s) => s.sftpOpen[g]);
  const toggleSftp = useUi((s) => s.toggleSftp);
  const mergeGroups = useWorkspace((s) => s.mergeGroups);
  const sessions = useWorkspace((s) => s.sessions);
  const activate = useWorkspace((s) => s.activateTab);
  const closeTab = useWorkspace((s) => s.closeTab);
  const renameTab = useWorkspace((s) => s.renameTab);
  const moveTab = useWorkspace((s) => s.moveTab);
  const toggleBroadcast = useWorkspace((s) => s.toggleBroadcast);
  const openMenu = useUi((s) => s.openMenu);
  const prompt = useUi((s) => s.prompt);
  // 파일 패널 항목을 끌고 탭 위에 있을 때: 0.5초 머물면 그 탭으로 전환, 놓으면 그 탭 세션의 마지막 폴더로 복사 (file-panel.md §2.2).
  const [fileOver, setFileOver] = useState<string | null>(null);
  const confirm = useUi((s) => s.confirm);
  const openQuick = useUi((s) => s.openQuick);
  const [dragOver, setDragOver] = useState<string | null>(null);

  // ── 탭이 많아 넘칠 때 (shell.md §2.1a, D238) ──
  const stripRef = useRef<HTMLDivElement>(null);
  const navRef = useRef<HTMLDivElement>(null);
  const [sc, setSc] = useState<ScrollState>(NO_OVERFLOW);
  const measure = useCallback(() => {
    const el = stripRef.current;
    if (!el) return;
    // 넘침은 넘침 버튼이 없을 때의 너비로 판정한다: 버튼 묶음의 오른쪽 끝까지가 탭 구역이 쓸 수 있는 자리다.
    const nav = navRef.current;
    const navWidth = nav ? Math.max(0, nav.getBoundingClientRect().right - el.getBoundingClientRect().right) : 0;
    const n = scrollState(el.scrollLeft, el.clientWidth, el.scrollWidth, navWidth);
    setSc((p) => (p.overflow === n.overflow && p.atStart === n.atStart && p.atEnd === n.atEnd && !!p.compact === !!n.compact ? p : n));
  }, []);
  /** 그 탭이 탭 구역 안에 다 보이는가. */
  const fullyVisible = useCallback((id: string) => {
    const el = stripRef.current;
    const tabEl = el && Array.from(el.children).find((c) => (c as HTMLElement).dataset.tabId === id);
    if (!el || !tabEl) return true;
    const view = el.getBoundingClientRect();
    const r = tabEl.getBoundingClientRect();
    return revealDelta(view.left, view.right, r.left, r.right) === 0;
  }, []);
  /** 그 탭이 잘려서 X 자리만 보이는가(보이는 부분이 SLIVER_PX 보다 좁다). */
  const sliver = useCallback((id: string) => {
    const el = stripRef.current;
    const tabEl = el && Array.from(el.children).find((c) => (c as HTMLElement).dataset.tabId === id);
    if (!el || !tabEl) return false;
    const view = el.getBoundingClientRect();
    const r = tabEl.getBoundingClientRect();
    return Math.min(r.right, view.right) - Math.max(r.left, view.left) < SLIVER_PX;
  }, []);
  /** 그 탭 전체가 보이도록 필요한 만큼만 스크롤한다. */
  const revealTab = useCallback(
    (id: string | null) => {
      const el = stripRef.current;
      if (!el || !id) return;
      const tabEl = Array.from(el.children).find((c) => (c as HTMLElement).dataset.tabId === id);
      if (!tabEl) return;
      const view = el.getBoundingClientRect();
      const r = tabEl.getBoundingClientRect();
      const d = revealDelta(view.left, view.right, r.left, r.right);
      if (d !== 0) {
        pageTarget.current.at = -1e9;
        el.scrollLeft += d;
      }
      measure();
    },
    [measure],
  );
  // 선택 탭이 바뀌었거나 선택 탭 자신이 자리를 옮겼으면(Ctrl+Shift+←/→, 끌어서) 보이는 곳으로.
  // 그 밖에는(다른 탭을 닫거나 출력이 와도) 사용자의 스크롤을 건드리지 않는다.
  const idsKey = tabs.map((t) => t.id).join('\n');
  const seen = useRef<{ active: string | null; ids: string[] }>({ active: null, ids: [] });
  useLayoutEffect(() => {
    const ids = idsKey ? idsKey.split('\n') : [];
    const prev = seen.current;
    seen.current = { active: activeId, ids };
    if (prev.active !== activeId || activeMoved(prev.ids, ids, activeId)) revealTab(activeId);
  }, [activeId, idsKey, revealTab]);
  // 탭 수·제목·배지가 바뀌면 넘침 여부가 달라진다. 그때만 잰다(너비가 바뀐 것은 아래 관찰자가 다음 그리기에 잰다).
  const widthKey = JSON.stringify(tabs.map((t) => [t.id, tabTitle(t, sessions), paneIds(t.root).length, !!t.broadcast]));
  const activeRef = useRef(activeId);
  activeRef.current = activeId;
  useLayoutEffect(() => {
    measure();
  }, [widthKey, measure]);
  // 넘침 버튼이 나타나거나 사라지면 탭 구역의 너비가 바뀐다 — 선택 탭이 보이게 다시 맞춘다.
  useLayoutEffect(() => {
    revealTab(activeRef.current);
  }, [sc.overflow, sc.compact, revealTab]);
  // 탭 막대의 너비가 바뀌면(창 크기·서버 목록 여닫기·화면 나누기·그룹 경계) 다시 재고 선택 탭이 보이게 맞춘다.
  // 탭 구역이 아니라 탭 막대를 지켜본다: 탭 구역은 넘침 버튼에 따라 스스로 너비가 바뀌므로, 그것을 지켜보면
  // 다른 관찰자(터미널 크기)의 처리 도중에 버튼이 바뀔 때 브라우저가 "ResizeObserver loop" 오류를 낸다.
  useEffect(() => {
    const el = stripRef.current?.parentElement;
    if (!el || typeof ResizeObserver === 'undefined') return;
    let width = el.clientWidth;
    let raf = 0;
    const ro = new ResizeObserver(() => {
      if (raf) return;
      // 재는 것은 다음 그리기로 미룬다(관찰자 처리 도중에 배치를 바꾸지 않게).
      raf = requestAnimationFrame(() => {
        raf = 0;
        if (el.clientWidth !== width) {
          width = el.clientWidth;
          revealTab(activeRef.current);
        }
        measure();
      });
    });
    ro.observe(el);
    return () => {
      ro.disconnect();
      if (raf) cancelAnimationFrame(raf);
    };
  }, [measure, revealTab]);

  const pageTarget = useRef({ left: 0, at: -1e9 });
  const onWheel = (e: WheelEvent<HTMLDivElement>) => {
    // Ctrl+휠은 확대·축소 몸짓이라 둔다.
    if (e.ctrlKey) return;
    const el = e.currentTarget;
    const d = wheelStep(e.deltaX, e.deltaY, e.deltaMode, el.clientWidth);
    if (d === 0) return;
    pageTarget.current.at = -1e9;
    el.scrollLeft += d;
  };
  const page = (dir: -1 | 1) => {
    const el = stripRef.current;
    if (!el) return;
    const now = performance.now();
    const pt = pageTarget.current;
    // 연달아 누르면 옮겨 가는 도중의 위치가 아니라 앞선 목표에 이어 쌓는다.
    const from = now - pt.at < PAGE_CHAIN_MS ? pt.left : el.scrollLeft;
    const left = Math.max(0, Math.min(from + dir * pageStep(el.clientWidth), el.scrollWidth - el.clientWidth));
    pageTarget.current = { left, at: now };
    if (typeof el.scrollTo === 'function') el.scrollTo({ left, behavior: 'smooth' });
    else el.scrollLeft = left;
  };
  // 다 보이지 않던 탭을 누르면 탭이 움직여 포인터 아래가 그 탭의 X 가 될 수 있다 — 이어진 누름을 닫기로 치지 않는다.
  const closeGuard = useRef({ id: '', until: 0 });
  const pressTab = (id: string) => {
    if (!fullyVisible(id)) closeGuard.current = { id, until: performance.now() + CLOSE_GUARD_MS };
    activate(id);
    // 이미 선택된 탭이 잘려 있을 때도 보이게 한다(선택이 바뀌면 위의 효과가 한 번 더 맞춘다).
    revealTab(id);
  };

  // 끌면서 스크롤: 탭·파일을 끌고 탭 구역의 가장자리에 머물면 그쪽으로.
  const auto = useRef({ dir: 0 as -1 | 0 | 1, raf: 0, last: 0, seen: 0, acc: 0 });
  const stopAuto = useCallback(() => {
    const a = auto.current;
    if (a.raf) cancelAnimationFrame(a.raf);
    a.raf = 0;
    a.dir = 0;
    a.acc = 0;
  }, []);
  const runAuto = useCallback(
    (dir: -1 | 0 | 1) => {
      const a = auto.current;
      a.seen = performance.now();
      if (dir === a.dir && (a.raf || dir === 0)) return;
      stopAuto();
      if (dir === 0) return;
      a.dir = dir;
      a.last = a.seen;
      const tick = (now: number) => {
        a.raf = 0;
        const el = stripRef.current;
        if (!el || a.dir === 0 || now - a.seen > AUTO_IDLE_MS) return stopAuto();
        const st = scrollState(el.scrollLeft, el.clientWidth, el.scrollWidth);
        if (!st.overflow || (a.dir < 0 ? st.atStart : st.atEnd)) return stopAuto();
        // 소수 픽셀을 모아 정수만큼만 옮긴다(화면 배율에 따라 소수 대입이 버려지는 것을 피한다).
        a.acc += (a.dir * AUTO_SPEED * Math.min(64, Math.max(0, now - a.last))) / 1000;
        a.last = now;
        const whole = Math.trunc(a.acc);
        if (whole !== 0) {
          pageTarget.current.at = -1e9;
          el.scrollLeft += whole;
          a.acc -= whole;
        }
        a.raf = requestAnimationFrame(tick);
      };
      a.raf = requestAnimationFrame(tick);
    },
    [stopAuto],
  );
  useEffect(() => {
    // 끌기가 어디서 끝나든(놓기·Esc·창 밖) 멈춘다.
    window.addEventListener('dragend', stopAuto, true);
    window.addEventListener('drop', stopAuto, true);
    return () => {
      window.removeEventListener('dragend', stopAuto, true);
      window.removeEventListener('drop', stopAuto, true);
      stopAuto();
    };
  }, [stopAuto]);
  // dragover 와 dragenter 를 같이 본다: 스크롤되는 동안에는 포인터 아래의 탭이 계속 바뀌어 브라우저가 dragover 대신
  // dragenter 를 보낸다. dragenter 를 받아 주지 않으면(preventDefault) 그 순간 놓은 것이 거부된다.
  const onStripDragOver = (e: DragEvent<HTMLDivElement>) => {
    if (!isFileDrag(e) && !e.dataTransfer.types.includes(TAB_MIME)) return;
    if (e.type === 'dragenter') e.preventDefault();
    const el = e.currentTarget;
    const r = el.getBoundingClientRect();
    runAuto(edgeDirection(e.clientX, r.left, r.right, scrollState(el.scrollLeft, el.clientWidth, el.scrollWidth)));
  };

  // 탭 목록(˅): 떠 있을 때 버튼을 다시 누르면 닫히기만 한다 — 메뉴는 바깥 누름(mousedown)으로 먼저 닫히므로,
  // 누르는 순간 이 목록이 떠 있었는지를 메뉴보다 먼저(window, 잡는 단계) 적어 두고, 이어진 click 은 다시 열지 않는다.
  const listBtn = useRef<HTMLButtonElement>(null);
  const listItems = useRef<MenuItem[] | null>(null);
  const skipListClick = useRef(false);
  useEffect(() => {
    const onDown = (e: globalThis.MouseEvent) => {
      const open = !!listItems.current && useUi.getState().menu?.items === listItems.current;
      skipListClick.current = open && !!listBtn.current?.contains(e.target as Node | null);
    };
    window.addEventListener('mousedown', onDown, true);
    return () => window.removeEventListener('mousedown', onDown, true);
  }, []);
  const openList = (btn: HTMLElement) => {
    const r = btn.getBoundingClientRect();
    const items: MenuItem[] = tabs.map((t) => ({
      label: tabTitle(t, sessions),
      dot: tabDot(t, sessions),
      checked: t.id === activeId,
      onSelect: () => {
        // 메뉴가 떠 있는 사이 닫힌 탭이면 아무것도 하지 않는다.
        if (!useWorkspace.getState().tabs.some((x) => x.id === t.id)) return;
        activate(t.id);
        revealTab(t.id);
        focusActiveTerminal();
      },
    }));
    listItems.current = items;
    openMenu(Math.round(r.left), Math.round(r.bottom + 2), items, { below: true });
  };
  const listOpen = useUi((s) => !!s.menu && s.menu.items === listItems.current);
  // 틈·위 여백에 놓기: 탭이 스스로 받지 못한 놓기는 포인터에 가장 가까운 탭 자리로 보낸다(막대까지 올라가 맨 뒤로 가지 않게).
  const onStripDrop = (e: DragEvent<HTMLDivElement>) => {
    if (!e.dataTransfer.getData(TAB_MIME)) return;
    let best: { id: string; d: number } | null = null;
    for (const c of Array.from(e.currentTarget.children)) {
      const id = (c as HTMLElement).dataset.tabId;
      if (!id) continue;
      const r = c.getBoundingClientRect();
      const d = e.clientX < r.left ? r.left - e.clientX : e.clientX > r.right ? e.clientX - r.right : 0;
      if (!best || d < best.d) best = { id, d };
    }
    const idx = best ? useWorkspace.getState().tabs.findIndex((x) => x.id === best!.id) : -1;
    if (idx >= 0) onDrop(e, idx);
  };

  const rename = async (t: Tab) => {
    const cur = tabTitle(t, sessions);
    const v = await prompt({ title: tr('tab.rename'), value: t.title ?? cur, okText: tr('common.ok') });
    if (v === null) return;
    renameTab(t.id, v);
  };

  const closeOthers = async (t: Tab) => {
    const others = useWorkspace.getState().tabs.filter((x) => x.id !== t.id);
    for (const o of others) await closeTab(o.id, true);
    useWorkspace.getState().activateTab(t.id);
  };

  const confirmClose = async (t: Tab) => {
    const count = paneIds(t.root).filter((pid) => findPane(t.root, pid)?.sessionId).length;
    if (count >= 2) {
      const ok = await confirm({
        title: tr('tab.close'),
        body: tr('tab.closeBody', { count }),
        okText: tr('common.close'),
        danger: true,
      });
      if (!ok) return;
    }
    await closeTab(t.id, true);
  };

  const menuFor = (t: Tab): MenuItem[] => {
    const panes = paneIds(t.root).length;
    return [
      { label: tr('tab.rename'), onSelect: () => void rename(t) },
      groupOf(t) === 0
        ? { label: tr('tab.toRight'), disabled: allTabs.length < 2, onSelect: () => moveTabToGroup(t.id, 1) }
        : { label: tr('tab.toLeft'), onSelect: () => moveTabToGroup(t.id, 0) },
      ...(split ? [{ label: tr('tab.merge'), onSelect: () => mergeGroups() } as MenuItem] : []),
      { label: t.broadcast ? tr('tab.broadcastOff') : tr('tab.broadcastOn'), shortcut: scLabels.broadcast || undefined, disabled: panes < 2, onSelect: () => toggleBroadcast(t.id) },
      { label: tr('tab.detach'), disabled: panes < 2, onSelect: () => detachPanes(t.id) },
      { separator: true },
      { label: tr('tab.closeOthers'), onSelect: () => void closeOthers(t) },
      { label: tr('tab.close'), shortcut: scLabels.closePane || undefined, danger: true, onSelect: () => void confirmClose(t) },
    ];
  };

  const onMiddle = (e: MouseEvent, t: Tab) => {
    if (e.button === 1) {
      e.preventDefault();
      void confirmClose(t);
    }
  };

  const onDragStart = (e: DragEvent, id: string) => {
    e.dataTransfer.setData(TAB_MIME, id);
    e.dataTransfer.effectAllowed = 'move';
  };
  const onDrop = (e: DragEvent, toIndex: number) => {
    const id = e.dataTransfer.getData(TAB_MIME);
    setDragOver(null);
    if (!id) return;
    e.preventDefault();
    e.stopPropagation();
    // 다른 그룹의 탭 위에 놓으면 그 그룹으로 옮겨 그 자리에 끼운다.
    moveTab(id, toIndex, split ? g : undefined);
  };
  // 탭 막대의 빈 곳에 놓기: 이 그룹의 맨 뒤로.
  const onDropEnd = (e: DragEvent) => {
    const id = e.dataTransfer.getData(TAB_MIME);
    setDragOver(null);
    if (!id) return;
    e.preventDefault();
    const last = tabs[tabs.length - 1];
    const idx = last ? useWorkspace.getState().tabs.findIndex((t) => t.id === last.id) + 1 : useWorkspace.getState().tabs.length;
    moveTab(id, idx, split ? g : undefined);
  };

  const showBadge = (t: Tab) => paneIds(t.root).length > 1;

  return (
    <div
      className={`tabbar${group !== undefined ? ' in-group' : ''}`}
      role="tablist"
      onDragOver={(e) => {
        if (group !== undefined && e.dataTransfer.types.includes(TAB_MIME)) e.preventDefault();
      }}
      onDrop={group !== undefined ? onDropEnd : undefined}
    >
      <div
        className="tab-strip"
        ref={stripRef}
        onScroll={measure}
        onWheel={onWheel}
        onDragOverCapture={onStripDragOver}
        onDragEnterCapture={onStripDragOver}
        onDrop={onStripDrop}
        onDragLeave={(e) => {
          if (!e.currentTarget.contains(e.relatedTarget as Node | null)) stopAuto();
        }}
      >
      {tabs.map((t) => {
        const i = allTabs.indexOf(t);
        const active = t.id === activeId;
        const focusedSid = t.focusedPane ? findPane(t.root, t.focusedPane)?.sessionId : null;
        const mark = tabMark(active, focusedSid ? sessions[focusedSid]?.info.color : undefined);
        const title = tabTitle(t, sessions);
        const dot = tabDot(t, sessions);
        return (
          <div
            key={t.id}
            role="tab"
            aria-selected={active}
            data-tab-id={t.id}
            title={title}
            className={`tab${active ? ' active' : ''}${dragOver === t.id ? ' drop' : ''}${fileOver === t.id ? ' file-over' : ''}`}
            draggable
            onDragStart={(e) => onDragStart(e, t.id)}
            onDragOver={(e) => {
              if (isFileDrag(e)) {
                e.preventDefault();
                e.stopPropagation();
                e.dataTransfer.dropEffect = 'copy';
                if (fileOver !== t.id) setFileOver(t.id);
                if (!active) hoverStart(`tab:${t.id}`, () => activate(t.id));
                return;
              }
              if (e.dataTransfer.types.includes(TAB_MIME)) {
                e.preventDefault();
                setDragOver(t.id);
              }
            }}
            onDragLeave={(e) => {
              setDragOver(null);
              if (!e.currentTarget.contains(e.relatedTarget as Node | null)) {
                setFileOver(null);
                hoverEnd(`tab:${t.id}`);
              }
            }}
            onDrop={(e) => {
              if (isFileDrag(e)) {
                e.preventDefault();
                e.stopPropagation();
                setFileOver(null);
                void dropFiles(tabSessionId(t.id), '');
                return;
              }
              onDrop(e, i);
            }}
            onMouseDown={(e) => {
              if (e.button === 0) pressTab(t.id);
              onMiddle(e, t);
            }}
            // 탭을 누르면 그 탭의 터미널로 바로 입력할 수 있게 포커스를 옮긴다.
            onClick={() => focusActiveTerminal()}
            onDoubleClick={() => void rename(t)}
            onContextMenu={(e) => {
              e.preventDefault();
              activate(t.id);
              openMenu(e.clientX, e.clientY, menuFor(t));
            }}
            style={mark.tint ? { background: mark.tint } : undefined}
          >
            {mark.bar && <span className="bar" style={{ background: mark.bar }} />}
            <span className={`dot ${dot}`} />
            <span className="title">{title}</span>
            {t.broadcast && <Radio size={12} color="var(--warn)" aria-label={tr('tab.broadcastAria')} />}
            {showBadge(t) && <span className="tab-badge">{paneIds(t.root).length}</span>}
            <button
              className="x"
              aria-label={tr('tab.close')}
              title={tr('tab.closeTitle')}
              onMouseDown={(e) => {
                e.stopPropagation();
                // 잘려서 X 만 보이는 탭: 이 누름은 닫기가 아니라 그 탭을 고르는 것이다.
                if (e.button === 0 && sliver(t.id)) pressTab(t.id);
              }}
              onClick={(e) => {
                e.stopPropagation();
                const g = closeGuard.current;
                if (g.id === t.id && performance.now() < g.until) {
                  closeGuard.current = { id: '', until: 0 };
                  return;
                }
                void confirmClose(t);
              }}
            >
              <X size={12} />
            </button>
          </div>
        );
      })}
      </div>
      {/* 넘칠 때만: ‹ › 는 한 쪽씩 옮기고 ˅ 는 이 그룹의 탭 목록을 띄운다. 여기에 놓는 것은 받지 않는다(D238). */}
      {sc.overflow && (
        // 마우스로 눌러도 포커스를 가져가지 않는다 — 이어서 치는 글자·Enter 가 터미널로 가게.
        <div className="tab-nav" ref={navRef} onDragOver={(e) => e.stopPropagation()} onMouseDown={(e) => e.preventDefault()}>
          {/* 버튼 셋을 다 두면 탭 구역이 탭 하나보다 좁아지는 아주 좁은 열에서는 ˅ 만 둔다 */}
          {!sc.compact && (
            <button className="icon-btn" title={tr('tab.scrollLeft')} aria-label={tr('tab.scrollLeft')} disabled={sc.atStart} onClick={() => page(-1)}>
              <ChevronLeft size={14} />
            </button>
          )}
          {!sc.compact && (
            <button className="icon-btn" title={tr('tab.scrollRight')} aria-label={tr('tab.scrollRight')} disabled={sc.atEnd} onClick={() => page(1)}>
              <ChevronRight size={14} />
            </button>
          )}
          <button
            className="icon-btn"
            title={tr('tab.list')}
            aria-label={tr('tab.list')}
            aria-haspopup="menu"
            aria-expanded={listOpen}
            ref={listBtn}
            onMouseLeave={() => {
              skipListClick.current = false;
            }}
            onClick={(e) => {
              if (skipListClick.current) {
                skipListClick.current = false;
                return;
              }
              // 키보드로 다시 누른 경우(바깥 누름이 없어 메뉴가 아직 떠 있다)도 닫기만 한다.
              if (listOpen) return useUi.getState().closeMenu();
              openList(e.currentTarget);
            }}
          >
            <ChevronDown size={14} />
          </button>
        </div>
      )}
      {/* + 는 이 탭 막대가 속한 그룹에 연다(포커스가 다른 그룹에 있어도, D119). */}
      <button className="icon-btn" title={tr('tab.newTitle')} aria-label={tr('tab.new')} onClick={() => openQuick(null, g)} style={{ marginLeft: 4, marginTop: 5 }}>
        <span style={{ fontSize: 16, lineHeight: 1 }}>+</span>
      </button>
      <button
        className={`icon-btn tab-sftp${sftpOpen ? ' on' : ''}`}
        title={scLabels.sftp ? `SFTP (${scLabels.sftp})` : 'SFTP'}
        aria-label="SFTP"
        aria-pressed={sftpOpen}
        onClick={() => toggleSftp(g)}
      >
        <FolderTree size={16} />
      </button>
    </div>
  );
}

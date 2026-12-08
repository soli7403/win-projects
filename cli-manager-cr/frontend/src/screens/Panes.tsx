// 칸·분할 화면. 근거: spec/ui/panes.md §2, §4(크기 조절), §7(끌어 놓기), spec/ui/tokens.md §3(칸·분할선).
import { useRef, useState, type DragEvent, type PointerEvent as RPointerEvent, type ReactNode } from 'react';
import { Link, Rows2, Square, RotateCw, X, Search, ZoomIn, Image as ImageIcon, ArrowLeftRight, Activity, ScrollText } from 'lucide-react';
import type { LayoutNode, PaneNode, SplitNode, Dir } from '../lib/layout';
import { edgeToSplit, edgeZone, findPane, paneIds, type Edge } from '../lib/layout';
import { groupOf, useWorkspace, type Tab } from "../state/workspace";
import { openHost, splitSameAs, canSplitMore } from '../state/actions';
import { useApp } from '../state/app';
import { useUi } from '../state/ui';
import { ENV_INFO } from '../lib/defaults';
import { TerminalView, termHandles, pasteFromClipboard, targetsFor, selectAllInPane, FIND_EVENT } from './TerminalView';
import { forceImagePaste, uploadAndInsert } from '../state/paste';
import { getBackend, errorMessage } from '../ipc/backend';
import type { MenuItem } from '../state/ui';
import type { HostOs, SessionInfo } from '../ipc/types';
import { OS_PROBE_COMMAND, hasOsButton, shownOs } from '../lib/osProbe';
import { addMonitor, monitorServerKey, useMonitor } from '../state/monitor';
import { toggleMergedLog, useMergedLog } from '../state/mergedLog';
import { useMcp, isShared, isControlled, levelOf, shareSession, controlSession, MCP_LEVELS } from '../state/mcp';
import { isFileDrag, hoverStart, hoverEnd, dropFiles } from './fileDrag';
// 이 파일은 t 를 지역 변수 이름으로 쓰므로 번역 함수는 tr 로 가져온다(D75).
import { relabel, t as tr } from '../i18n';
import { useShortcutLabels } from '../state/shortcuts';
import { ForwardsDialog } from './ForwardsDialog';
import { KeyInstallDialog } from './KeyDialogs';
import { HexSendDialog } from './HexSendDialog';
import { failedCount } from '../lib/forwards';
import { useSessionTraffic } from '../state/traffic';
import { formatBytes, formatBytesCompact } from '../lib/format';
import { macKeyText } from '../lib/keys';

const PANE_MIME = 'application/x-dariterm-pane';
/** 사이드바 서버 끌어 놓기 MIME(에이전트 B 가 dragstart 에서 설정). */
export const HOST_MIME = 'application/x-dariterm-host';

export function PaneTree({ tab }: { tab: Tab }) {
  const panes = paneIds(tab.root).length;
  if (tab.zoomed && findPane(tab.root, tab.zoomed)) {
    const z = findPane(tab.root, tab.zoomed)!;
    return <div className="pane-root"><PaneView tab={tab} pane={z} total={panes} /></div>;
  }
  return <div className="pane-root"><Node tab={tab} node={tab.root} total={panes} /></div>;
}

function Node({ tab, node, total }: { tab: Tab; node: LayoutNode; total: number }) {
  if (node.type === 'pane') return <PaneView tab={tab} pane={node} total={total} />;
  return <SplitView tab={tab} split={node} total={total} />;
}

function SplitView({ tab, split, total }: { tab: Tab; split: SplitNode; total: number }) {
  const ref = useRef<HTMLDivElement>(null);
  const resize = useWorkspace((s) => s.resizeSplit);
  const horizontal = split.dir === 'row';

  const onDividerDown = (boundary: number, e: RPointerEvent<HTMLDivElement>) => {
    e.preventDefault();
    const el = ref.current;
    if (!el) return;
    const size = horizontal ? el.clientWidth : el.clientHeight;
    let last = horizontal ? e.clientX : e.clientY;
    const move = (ev: PointerEvent) => {
      const cur = horizontal ? ev.clientX : ev.clientY;
      const deltaPct = ((cur - last) / size) * 100;
      if (Math.abs(deltaPct) < 0.0001) return;
      last = cur;
      resize(tab.id, split.id, boundary, deltaPct);
    };
    const up = () => {
      window.removeEventListener('pointermove', move);
      window.removeEventListener('pointerup', up);
      document.body.style.cursor = '';
    };
    document.body.style.cursor = horizontal ? 'col-resize' : 'row-resize';
    window.addEventListener('pointermove', move);
    window.addEventListener('pointerup', up);
  };

  const items: ReactNode[] = [];
  split.children.forEach((child, i) => {
    items.push(
      <div key={`c-${child.type === 'pane' ? child.id : child.id}`} className="pane-cell" style={{ flex: `0 0 calc(${split.sizes[i]}% - 2.5px)`, minWidth: 0, minHeight: 0, display: 'flex' }}>
        <Node tab={tab} node={child} total={total} />
      </div>,
    );
    if (i < split.children.length - 1) {
      items.push(
        <div
          key={`d-${i}`}
          className={`pane-divider ${horizontal ? 'h' : 'v'}`}
          onPointerDown={(e) => onDividerDown(i, e)}
          role="separator"
          aria-orientation={horizontal ? 'vertical' : 'horizontal'}
        />,
      );
    }
  });
  return (
    <div ref={ref} style={{ display: 'flex', flexDirection: horizontal ? 'row' : 'column', flex: 1, minWidth: 0, minHeight: 0 }}>
      {items}
    </div>
  );
}

/**
 * "원래대로" 아이콘: 겹친 사각형 두 개(Windows 창의 복원 버튼과 같은 모양). 선 굵기·모서리는 다른 머리글 아이콘(lucide)과 맞춘다.
 * 최대화의 빈 사각형 하나(Square)와 윤곽이 달라 12px 에서도 구분된다 (D121).
 */
function RestoreIcon({ size }: { size: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={2} strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" data-icon="restore">
      <rect x="3" y="8" width="13" height="13" rx="2" />
      <path d="M8 8V5a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2h-3" />
    </svg>
  );
}

/**
 * 창 머리글의 크게 보기/원래대로 버튼 (ui/panes.md §2.1 7번, D121).
 * 평소: 빈 사각형 하나. 크게 보는 중: 겹친 사각형 두 개 + 켜진 버튼 표시(강조색 바탕) — 다른 창이 가려져 있음을 알린다.
 */
export function PaneZoomButton({ zoomed, onToggle }: { zoomed: boolean; onToggle: () => void }) {
  return (
    <button
      className={`icon-btn small${zoomed ? ' on' : ''}`}
      title={zoomed ? tr('pane.restoreTitle') : tr('pane.maximizeTitle')}
      aria-label={tr('pane.maximize')}
      aria-pressed={zoomed}
      onClick={onToggle}
    >
      {zoomed ? <RestoreIcon size={12} /> : <Square size={12} data-icon="maximize" />}
    </button>
  );
}

/**
 * 창 머리글의 세션 전송량 (ui/panes.md §2.7, D160): `↑ 보낸 것 ↓ 받은 것`, 세션을 연 뒤 누적.
 * 이 세션의 값만 구독하므로 1초마다 값이 바뀌어도 이 작은 요소만 다시 그려진다.
 * 제목줄이 흔들리지 않게: 화살표+숫자 칸은 고정 폭(6글자, 왼쪽 맞춤, 고정폭 숫자)이고 줄어들지 않으며, 칸이 좁으면 CSS 가 통째로 숨긴다.
 */
export function PaneTraffic({ sessionId, live }: { sessionId: string; live: boolean }) {
  const traffic = useSessionTraffic(sessionId);
  const nIn = traffic?.in ?? 0;
  const nOut = traffic?.out ?? 0;
  const title = tr('pane.trafficTitle', { out: formatBytes(nOut), in: formatBytes(nIn) });
  return (
    <span className={`pane-traffic${live ? '' : ' idle'}`} title={title} aria-label={title} data-testid="pane-traffic">
      <span className="v" aria-hidden="true">↑{formatBytesCompact(nOut)}</span>
      <span className="v" aria-hidden="true">↓{formatBytesCompact(nIn)}</span>
    </span>
  );
}

/**
 * 창 머리글의 와드(모니터) 아이콘 (ui/monitor.md §1, D183): SSH 창에만. 누르면 이 서버를 모니터 창의 빈 첫 칸에 넣고 창을 띄운다
 * (모니터 창이 없으면 새로 뜨고 1번 칸). 이미 모니터링 중이면 켜진 모양이고 누르면 모니터 창을 앞으로. 6개가 차면 알림 창.
 */
export function PaneMonitorButton({ info }: { info: SessionInfo }) {
  // 같은 서버를 연 다른 창이 모니터링 중이어도 켜진 모양(서버 하나에 모니터링 하나)
  const key = monitorServerKey(info);
  const watched = useMonitor((s) => s.slots.some((x) => x.sessionId === info.id || (!!x.serverKey && x.serverKey === key)));
  const connected = info.state === 'connected';
  const title = watched ? tr('mon.paneOn') : connected ? tr('mon.paneAdd') : tr('mon.paneNeedConnect');
  return (
    <button
      className={`icon-btn small pane-mon${watched ? ' on' : ''}`}
      title={title}
      aria-label={title}
      aria-pressed={watched}
      disabled={!connected && !watched}
      data-testid="pane-monitor"
      onMouseDown={(e) => e.stopPropagation()}
      onClick={() => void addMonitor(info.id)}
    >
      <Activity size={12} />
    </button>
  );
}

/**
 * 창 머리글의 "AI 에 보이는 중" 표시 (ui/panes.md §2.9, D219): AI 연결(MCP)이 듣는 중이고 이 세션이 AI 에 보일 때만 나온다.
 * 이 세션만 켠 것이면 누르면 끈다. "모든 세션 보이기"로 보이는 것이면 누를 수 없다(설정에서 끈다).
 * AI 가 이 세션을 다룰 수 있으면(D220) 채워진 모양 "AI ✎" 이고, 누르면 제어 허용만 끈다(보이기는 그대로).
 */
export function PaneAiBadge({ info }: { info: SessionInfo }) {
  const shown = useMcp((s) => isShared(s, info.id));
  const ctl = useMcp((s) => isControlled(s, info.id));
  const all = useMcp((s) => s.allSessions);
  const level = useMcp((s) => levelOf(s, info.id));
  if (!shown) return null;
  // 다룰 수 있는 세션이면 도움말에 지금 수준도 보인다 (D226).
  const title = ctl ? `${tr('mcp.paneCtl')} · ${tr(`mcp.level.${level ?? 'ask'}`)}` : all ? tr('mcp.paneAll') : tr('mcp.paneOn');
  return (
    <button
      className={`pane-ai${ctl ? ' ctl' : ''}`}
      title={title}
      aria-label={title}
      disabled={all && !ctl}
      data-testid="pane-ai"
      onMouseDown={(e) => e.stopPropagation()}
      onClick={() => void (ctl ? controlSession(info.id, false) : shareSession(info.id, false))}
    >
      {ctl ? 'AI ✎' : 'AI'}
    </button>
  );
}

/**
 * 창 머리글의 통합 로그 아이콘 (ui/merged-log.md §1, D188): 모든 세션 종류. 누르면 이 창의 출력을 통합 로그에 넣고 통합 로그 창을 띄운다.
 * 들어 있으면 켜진 모양이고 누르면 즉시 뺀다(묻지 않는다). 연결되지 않았으면(들어 있지 않을 때) 비활성. 4개가 차면 알림 창.
 */
export function PaneMergedLogButton({ info }: { info: SessionInfo }) {
  const inLog = useMergedLog((s) => s.slots.some((x) => x.sessionId === info.id));
  const connected = info.state === 'connected';
  const title = inLog ? tr('mlog.paneOn') : connected ? tr('mlog.paneAdd') : tr('mlog.paneNeedConnect');
  return (
    <button
      className={`icon-btn small pane-mlog${inLog ? ' on' : ''}`}
      title={title}
      aria-label={title}
      aria-pressed={inLog}
      disabled={!connected && !inLog}
      data-testid="pane-mergedlog"
      onMouseDown={(e) => e.stopPropagation()}
      onClick={() => void toggleMergedLog(info.id)}
    >
      <ScrollText size={12} />
    </button>
  );
}

/**
 * 창 머리글의 서버 OS 버튼 (ui/panes.md §2.8, D178): 대상 주소 옆에 짧은 OS 이름("Rocky 9.8"), 읽은 적이 없으면 "unknown".
 * 누르면 예/아니요 확인 → [읽기]를 고르면 지금 창의 셸에 명령을 입력해 읽는다(별도 SSH 채널을 쓰지 않아 MaxSessions=1 서버도 된다).
 * 저장된 서버면 서버 항목에 저장되고(다시 읽으면 덮어씀), 다음 접속부터 처음부터 보인다. 연결돼 있지 않으면 누를 수 없다.
 */
export function PaneOsButton({ info }: { info: SessionInfo }) {
  const host = useApp((s) => (info.hostId ? s.store?.hosts.find((h) => h.id === info.hostId) : undefined));
  const [busy, setBusy] = useState(false);
  const os = shownOs(info, host);
  const connected = info.state === 'connected';
  const lines = busy
    ? [tr('pane.osReading')]
    : [
        os ? tr('pane.osTitle', { name: os.name }) : tr('pane.osTitleUnknown'),
        ...(os?.detail ? [os.detail] : []),
        ...(os?.readAt ? [tr('pane.osReadAt', { when: new Date(os.readAt).toLocaleString() })] : []),
        connected ? tr('pane.osClick') : tr('pane.osNeedConnect'),
      ];
  const read = async () => {
    if (!connected || busy) return;
    const ok = await useUi.getState().confirm({
      title: tr('os.confirmTitle'),
      body: tr('os.confirmBody'),
      detail: OS_PROBE_COMMAND.trim(),
      okText: tr('os.confirmOk'),
    });
    if (!ok) return;
    setBusy(true);
    try {
      const r = await getBackend().invoke<HostOs>('session.readOs', [info.id]);
      useApp.getState().pushToast({ kind: 'ok', text: tr(info.hostId ? 'os.saved' : 'os.read', { name: r.name }) });
    } catch (e) {
      useApp.getState().pushToast({ kind: 'error', text: tr('os.failed', { error: errorMessage(e) }) });
    } finally {
      setBusy(false);
    }
  };
  return (
    <button
      className={`pane-os${os ? '' : ' unknown'}`}
      title={lines.join('\n')}
      aria-label={lines[0]}
      disabled={!connected || busy}
      onClick={() => void read()}
      data-testid="pane-os"
    >
      {busy ? '…' : os?.name ?? tr('pane.osUnknown')}
    </button>
  );
}

function PaneView({ tab, pane, total }: { tab: Tab; pane: PaneNode; total: number }) {
  const entry = useWorkspace((s) => (pane.sessionId ? s.sessions[pane.sessionId] : undefined));
  const focused = tab.focusedPane === pane.id;
  const scLabels = useShortcutLabels();
  const info = entry?.info;
  const env = info?.env && info.env !== 'none' ? info.env : undefined;
  const color = info?.color;
  const isProd = env === 'prod';
  const dropRef = useRef<HTMLDivElement>(null);
  const focusPane = useWorkspace((s) => s.focusPane);
  const closePane = useWorkspace((s) => s.closePane);
  const toggleZoom = useWorkspace((s) => s.toggleZoom);
  const movePane = useWorkspace((s) => s.movePane);
  const swapPanes = useWorkspace((s) => s.swapPanes);
  const splitEmpty = useWorkspace((s) => s.splitEmpty);
  const openQuick = useUi((s) => s.openQuick);
  // 모든 창 동시 입력 중이면 칸 머리에 쇠사슬 표시 (보이는 창은 모두 대상)
  const linkInput = useUi((s) => s.linkInput);
  // 상하 분할 한도 (설정 maxVerticalSplits, 1~5)
  const maxSplits = useApp((s) => {
    const v = Number(s.store?.settings.maxVerticalSplits);
    return Number.isFinite(v) && v >= 1 ? Math.min(5, Math.floor(v)) : 3;
  });
  const canSplit = canSplitMore(tab.root, maxSplits);

  const splitSame = async (dir: Dir) => {
    if (info) await splitSameAs(info, dir, pane.id);
  };

  const onDragStart = (e: DragEvent<HTMLDivElement>) => {
    e.dataTransfer.setData(PANE_MIME, pane.id);
    e.dataTransfer.effectAllowed = 'move';
  };

  const dropZone = (e: DragEvent<HTMLDivElement>): Edge => {
    const r = e.currentTarget.getBoundingClientRect();
    return edgeZone((e.clientX - r.left) / r.width, (e.clientY - r.top) / r.height);
  };
  const setDrop = (z: Edge | null) => {
    if (dropRef.current) dropRef.current.dataset.zone = z ?? '';
  };
  const onDragOver = (e: DragEvent<HTMLDivElement>) => {
    // 파일 패널 항목: 0.5초 머물면 이 칸에 포커스(패널이 이 세션으로 바뀜), 놓으면 이 세션의 마지막 폴더로 복사 (file-panel.md §2.2).
    if (isFileDrag(e)) {
      if (!pane.sessionId) return;
      e.preventDefault();
      e.dataTransfer.dropEffect = 'copy';
      if (!focused) hoverStart(`pane:${pane.id}`, () => focusPane(pane.id));
      return;
    }
    const t = e.dataTransfer.types;
    if (!t.includes(PANE_MIME) && !t.includes(HOST_MIME) && !t.includes('Files')) return;
    e.preventDefault();
    setDrop(dropZone(e));
  };
  const onDrop = (e: DragEvent<HTMLDivElement>) => {
    setDrop(null);
    if (isFileDrag(e)) {
      if (!pane.sessionId) return;
      e.preventDefault();
      void dropFiles(pane.sessionId, '');
      return;
    }
    const zone = dropZone(e);
    const split = edgeToSplit(zone);
    // 서버를 칸으로 끌어 놓기(panes §7): 빈 칸 가운데 = 그 칸에서 열기, 가장자리 = 분할해 열기.
    const hostId = e.dataTransfer.getData(HOST_MIME);
    if (hostId) {
      e.preventDefault();
      if (!split && !pane.sessionId) void openHost(hostId, { kind: 'split', dir: 'row', paneId: pane.id });
      else if (split) void openHost(hostId, { kind: 'split', dir: split.dir, before: split.before, paneId: pane.id });
      return;
    }
    // 파일 끌어 놓기(panes §2.5): 경로를 얻을 수 있을 때만 동작한다.
    if (e.dataTransfer.files && e.dataTransfer.files.length && pane.sessionId) {
      e.preventDefault();
      const paths = Array.from(e.dataTransfer.files).map((f) => (f as File & { path?: string }).path).filter((x): x is string => !!x);
      if (paths.length) void uploadAndInsert(pane.sessionId, targetsFor(pane.id, pane.sessionId), { kind: 'files', paths });
      return;
    }
    const from = e.dataTransfer.getData(PANE_MIME);
    if (!from || from === pane.id) return;
    // 같은 탭 안에서만 칸을 옮긴다.
    if (!findPane(tab.root, from)) return;
    e.preventDefault();
    if (!split) swapPanes(tab.id, from, pane.id);
    else movePane(tab.id, from, pane.id, split.dir, split.before);
  };

  const hasSession = !!info;
  // 포트 포워딩 표시(§2.6): 연결된 동안, 설정된 포워딩이 있을 때만 머리글에 버튼을 둔다.
  const forwards = info?.state === 'connected' ? info.forwards ?? [] : [];
  const fwdFailed = failedCount(forwards);
  const [fwdOpen, setFwdOpen] = useState(false);
  const [keyOpen, setKeyOpen] = useState(false);
  const [hexOpen, setHexOpen] = useState(false);
  const invokeSession = (channel: string, args: unknown[] = []) => {
    if (!info) return;
    getBackend().invoke(channel, [info.id, ...args]).catch((e) => useApp.getState().pushToast({ kind: 'error', text: errorMessage(e) }));
  };
  const toolItems = paneToolItems(info, { invoke: invokeSession, openHex: () => setHexOpen(true), openKey: () => setKeyOpen(true) });
  const reconnect = async () => {
    if (!info) return;
    try {
      await getBackend().invoke('session.reconnect', [info.id]);
    } catch (e) {
      useApp.getState().pushToast({ kind: 'error', text: errorMessage(e) });
    }
  };
  // AI 연결(MCP)이 듣는 중일 때만 메뉴에 "AI 에 보이기"를 둔다 (D219). 모든 세션 보이기면 켜진 채 비활성.
  const mcpOn = useMcp((s) => s.listening);
  const mcpAll = useMcp((s) => s.allSessions);
  const aiShared = useMcp((s) => !!info && s.shared.includes(info.id));
  // 설정에서 "AI 가 세션을 다루게 허용"을 켰으면 그 아래 "AI 제어 허용"도 둔다 (D220).
  const mcpControl = useMcp((s) => s.control);
  const aiControlled = useMcp((s) => !!info && s.controlled.includes(info.id));
  // 제어를 허용한 세션에는 그 아래 수준 세 가지를 둔다 — 지금 수준에 ● (D226).
  const aiLevel = useMcp((s) => (info && s.controlled.includes(info.id) ? s.levels[info.id] ?? 'ask' : undefined));
  const aiItems: MenuItem[] = mcpOn && info
    ? [
        { label: aiShared || mcpAll ? tr('mcp.menuOn') : tr('mcp.menuOff'), disabled: mcpAll, onSelect: () => void shareSession(info.id, !aiShared) },
        ...(mcpControl ? [{ label: aiControlled ? tr('mcp.menuCtlOn') : tr('mcp.menuCtlOff'), onSelect: () => void controlSession(info.id, !aiControlled) }] : []),
        ...(mcpControl && aiControlled
          ? MCP_LEVELS.map((lv) => ({ label: `${aiLevel === lv ? '●' : '○'} ${tr(`mcp.level.${lv}`)}`, onSelect: () => void controlSession(info.id, true, lv) }))
          : []),
      ]
    : [];
  const menu: MenuItem[] = [
    { label: tr('common.copy'), shortcut: macKeyText('Ctrl+Shift+C'), disabled: !hasSession, onSelect: () => { const sel = termHandles.get(pane.id)?.getSelection(); if (sel) void getBackend().invoke('clip.writeText', [sel]).catch(() => undefined); } },
    { label: tr('paste.ok'), shortcut: macKeyText('Ctrl+V'), disabled: !hasSession, onSelect: () => { const t = termHandles.get(pane.id); if (t && pane.sessionId) void pasteFromClipboard(pane.id, pane.sessionId, t); } },
    { label: info?.canSftp || info?.protocol === 'local' ? tr('pane.pasteImagePath') : tr('pane.pasteImageServer'), shortcut: macKeyText('Ctrl+Alt+V'), disabled: !hasSession || (!info?.canSftp && info?.protocol !== 'local'), onSelect: () => { if (pane.sessionId) void forceImagePaste(pane.sessionId, targetsFor(pane.id, pane.sessionId)); } },
    { separator: true },
    { label: tr('pane.selectAll'), disabled: !hasSession, onSelect: () => selectAllInPane(pane.id) },
    { label: tr('pane.clear'), disabled: !hasSession, onSelect: () => termHandles.get(pane.id)?.clear() },
    { label: tr('pane.find'), shortcut: scLabels.find || undefined, disabled: !hasSession, onSelect: () => window.dispatchEvent(new CustomEvent(FIND_EVENT, { detail: pane.id })) },
    { separator: true },
    { label: tr('sc.splitRight'), shortcut: scLabels.splitRight || undefined, disabled: !info || !canSplit, onSelect: () => void splitSame('row') },
    { label: tr('sc.splitDown'), shortcut: scLabels.splitDown || undefined, disabled: !info || !canSplit, onSelect: () => void splitSame('col') },
    { label: info?.protocol === 'local' ? tr('pane.openFiles') : tr('pane.openSftp'), shortcut: scLabels.sftp || undefined, disabled: !info?.canSftp && info?.protocol !== 'local', onSelect: () => { focusPane(pane.id); useUi.getState().setSftpOpen(groupOf(tab), true); } },
    ...(forwards.length ? [{ label: tr('fwdinfo.menu', { count: forwards.length }), onSelect: () => setFwdOpen(true) }] : []),
    ...toolItems,
    ...aiItems,
    { label: tr('pane.reconnect'), disabled: !hasSession || entry?.info.state === 'connected', onSelect: () => void reconnect() },
    { separator: true },
    { label: tr('pane.close'), danger: true, onSelect: () => void closePane(pane.id) },
  ];
  return (
    <div
      ref={dropRef}
      className={`pane${focused ? ' focused' : ''}${isProd ? ' prod' : ''}`}
      style={{ borderColor: isProd ? 'var(--danger)' : focused ? (color ?? 'var(--accent)') : undefined, flex: 1, minWidth: 0, minHeight: 0 }}
      onMouseDown={() => focusPane(pane.id)}
      onContextMenu={(e) => {
        e.preventDefault();
        focusPane(pane.id);
        useUi.getState().openMenu(e.clientX, e.clientY, menu);
      }}
      onDragOver={onDragOver}
      onDragLeave={(e) => {
        setDrop(null);
        if (!e.currentTarget.contains(e.relatedTarget as Node | null)) hoverEnd(`pane:${pane.id}`);
      }}
      onDrop={onDrop}
    >
      <div
        className="pane-head"
        draggable={total >= 2}
        onDragStart={onDragStart}
        style={{ background: color ? `color-mix(in srgb, ${color} ${focused ? 22 : 12}%, var(--panel-2))` : undefined }}
      >
        <span className={`dot ${entry ? entry.info.state : 'closed'}`} />
        {env && <span className="env-tag" style={{ background: ENV_INFO[env].color }}>{tr(ENV_INFO[env].label)}</span>}
        <span className="pane-title">{relabel(info?.title) ?? tr('pane.empty')}</span>
        {linkInput && hasSession && <Link size={12} color="var(--warn)" aria-label={tr('pane.broadcasting')} className="pane-link" />}
        {info && <span className="faint small pane-target">{info.target}</span>}
        {hasOsButton(info) && <PaneOsButton info={info!} />}
        {info?.protocol === 'ssh' && <PaneMonitorButton info={info} />}
        {info && <PaneMergedLogButton info={info} />}
        {info && <PaneAiBadge info={info} />}
        {forwards.length > 0 && (
          <button
            className={`pane-fwd${fwdFailed ? ' failed' : ''}`}
            title={fwdFailed ? tr('fwdinfo.btnFailed', { count: forwards.length, failed: fwdFailed }) : tr('fwdinfo.btn', { count: forwards.length })}
            aria-label={tr('fwdinfo.btn', { count: forwards.length })}
            onClick={() => setFwdOpen(true)}
          >
            <ArrowLeftRight size={11} />
            {forwards.length}
          </button>
        )}
        <span className="spacer" />
        {info && <PaneTraffic sessionId={info.id} live={info.state === 'connected'} />}
        {hasSession && entry?.info.state !== 'connected' && (
          <button className="icon-btn small" title={tr('pane.reconnect')} aria-label={tr('pane.reconnect')} onClick={() => void reconnect()}><RotateCw size={12} /></button>
        )}
        {hasSession && (info?.protocol === 'local' || info?.canSftp) && (
          <button className="icon-btn small" title={info?.protocol === 'local' ? tr('pane.imageLocalTitle') : tr('pane.imageServerTitle')} aria-label={tr('pane.pasteImage')} onClick={() => { if (pane.sessionId) void forceImagePaste(pane.sessionId, targetsFor(pane.id, pane.sessionId)); }}><ImageIcon size={12} /></button>
        )}
        {hasSession && (
          <button className="icon-btn small" title={tr('pane.findTitle')} aria-label={tr('pane.find')} onClick={() => window.dispatchEvent(new CustomEvent(FIND_EVENT, { detail: pane.id }))}><Search size={12} /></button>
        )}
        {hasSession && (
          <>
            {/* 좌우 분할 아이콘은 두지 않는다. 상하 분할은 탭의 칸 수가 한도(설정 maxVerticalSplits)에 이르면 비활성 (ui/panes.md §2). */}
            <button className="icon-btn small" title={canSplit ? tr('pane.splitDownTitle') : tr('pane.splitDownMax', { max: maxSplits })} aria-label={tr('split.down')} disabled={!canSplit} onClick={() => splitEmpty(pane.id, 'col')}><Rows2 size={12} /></button>
          </>
        )}
        {total >= 2 && (
          <PaneZoomButton zoomed={!!tab.zoomed} onToggle={() => { focusPane(pane.id); toggleZoom(tab.id); }} />
        )}
        <button
          className="icon-btn small"
          title={tr('common.close')}
          aria-label={tr('common.close')}
          onClick={() => void closePane(pane.id)}
        >
          <X size={12} />
        </button>
      </div>
      <div className="pane-body">
        {hasSession ? (
          <TerminalView paneId={pane.id} sessionId={pane.sessionId!} focused={focused} />
        ) : (
          <div className="empty-pane">
            <div>{tr('pane.dropHint')}</div>
            <div className="faint">{tr('pane.dropHint2')}</div>
            <button className="btn" onClick={() => openQuick(pane.id)}><ZoomIn size={13} />{tr('pane.quick')}</button>
          </div>
        )}
        {total >= 2 && hasSession && <div className="pane-watermark">{relabel(info?.title)}</div>}
      </div>
      {(keyOpen || hexOpen) && info && (
        <div onMouseDown={(e) => e.stopPropagation()} onContextMenu={(e) => e.stopPropagation()}>
          {keyOpen && <KeyInstallDialog sessionId={info.id} target={info.target} hostId={info.hostId} onClose={() => setKeyOpen(false)} />}
          {hexOpen && <HexSendDialog sessionId={info.id} onClose={() => setHexOpen(false)} />}
        </div>
      )}
      {fwdOpen && info && forwards.length > 0 && (
        // 창 안의 클릭·우클릭이 칸으로 번지지 않게 막는다(칸 메뉴가 뜨거나 끌기가 시작되지 않게).
        <div onMouseDown={(e) => e.stopPropagation()} onContextMenu={(e) => e.stopPropagation()}>
          <ForwardsDialog sessionId={info.id} title={relabel(info.title) ?? ''} target={info.target} forwards={forwards} onClose={() => setFwdOpen(false)} />
        </div>
      )}
    </div>
  );
}

/** 칸 우클릭 메뉴의 세션 도구. 시리얼은 HEX·XMODEM(serial-tools.md, D163·D164), SSH 는 공개 키 등록(ssh-keys.md §3, D162).
 * 연결된 동안만 누를 수 있다. */
export function paneToolItems(
  info: SessionInfo | undefined,
  act: { invoke: (channel: string, args?: unknown[]) => void; openHex: () => void; openKey: () => void },
): MenuItem[] {
  const connected = info?.state === 'connected';
  if (info?.protocol === 'serial') {
    return [
      { separator: true },
      { label: info.hexView ? tr('serial.textView') : tr('serial.hexView'), disabled: !connected, onSelect: () => act.invoke('session.setHexView', [!info.hexView]) },
      { label: tr('serial.hexSend'), disabled: !connected, onSelect: act.openHex },
      { label: tr('serial.xmSend'), disabled: !connected, onSelect: () => act.invoke('session.xmodemSend', [{ oneK: false }]) },
      { label: tr('serial.xmSend1k'), disabled: !connected, onSelect: () => act.invoke('session.xmodemSend', [{ oneK: true }]) },
      { label: tr('serial.xmRecv'), disabled: !connected, onSelect: () => act.invoke('session.xmodemReceive') },
      { label: tr('serial.xmCancel'), disabled: !connected, onSelect: () => act.invoke('session.xmodemCancel') },
    ];
  }
  if (info?.protocol === 'ssh') return [{ label: tr('key.installMenu'), disabled: !connected, onSelect: act.openKey }];
  return [];
}

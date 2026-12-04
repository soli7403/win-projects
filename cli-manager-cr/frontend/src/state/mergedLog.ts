// 통합 로그 — 본창 쪽 (칸 상태·아이콘). 근거: spec/behavior/merged-log.md, spec/ui/merged-log.md (D188·D190).
// 칸 목록은 백엔드가 관리하고 mlog.state 로 알린다. 줄은 백엔드가 세션 출력을 읽는 즉시 만들어 통합 로그 창에 보낸다 —
// 본창은 줄을 만들거나 보내지 않는다(D190, 처음 판은 본창이 만들어 150ms 마다 보냈다).
import { create } from 'zustand';
import { getBackend, errorMessage } from '../ipc/backend';
import { findPaneBySession } from '../lib/layout';
import { useUi } from './ui';
import { useApp } from './app';
import { useWorkspace } from './workspace';
import { t } from '../i18n';

/** 동시에 통합 로그에 넣을 수 있는 세션 창 수. */
export const MERGED_LOG_SLOTS = 4;

/** 칸 하나(mlog.state 의 slots). */
export interface MergedLogSlot {
  sessionId: string;
  /** 이름 — 같은 제목이 있으면 "제목 (2)". */
  label: string;
  title: string;
  target: string;
  color?: string;
  env?: string;
  /** 넣은 시각(ms). */
  since: number;
}

/** mlog.state·mlog.list 의 값. */
export interface MergedLogState {
  slots: MergedLogSlot[];
  max: number;
  /** 파일로 계속 쓰는 경로(아니면 ""). */
  recording: string;
  recError?: string;
  dock?: string;
}

interface MergedLogStore {
  slots: MergedLogSlot[];
  recording: string;
  recError: string;
  windowOpen: boolean;
  setState(st: MergedLogState): void;
}

export const useMergedLog = create<MergedLogStore>((set) => ({
  slots: [],
  recording: '',
  recError: '',
  windowOpen: false,
  setState(st) {
    set({ slots: st?.slots ?? [], recording: st?.recording ?? '', recError: st?.recError ?? '' });
  },
}));

/** 줄 두 번 누름(mlog.focus): 그 세션의 탭·칸을 고르고 터미널에 포커스. */
function focusSession(sessionId: string): void {
  const ws = useWorkspace.getState();
  for (const tab of ws.tabs) {
    const pane = findPaneBySession(tab.root, sessionId);
    if (pane) {
      ws.focusPane(pane.id);
      // 칸이 그려진 뒤 터미널에 포커스(TerminalView 의 focused 가 받는다)
      return;
    }
  }
}

/** 본창: 이벤트 구독(칸 상태·창 열림·줄 두 번 누름). 해제 함수를 돌려준다. */
export function startMergedLog(): () => void {
  const b = getBackend();
  const apply = (st: MergedLogState) => useMergedLog.getState().setState(st);
  const offs = [
    b.on('mlog.state', (st: MergedLogState) => apply(st)),
    b.on('mlog.window', (w: { open: boolean }) => useMergedLog.setState({ windowOpen: !!w?.open })),
    b.on('mlog.focus', (f: { sessionId?: string }) => f?.sessionId && focusSession(f.sessionId)),
  ];
  void b.invoke<MergedLogState>('mlog.list').then(apply).catch(() => undefined);
  void b.invoke<{ open: boolean }>('mlog.window', ['status']).then((r) => useMergedLog.setState({ windowOpen: !!r?.open })).catch(() => undefined);
  return () => offs.forEach((off) => off());
}

/**
 * 세션 창 머리의 통합 로그 아이콘: 들어 있지 않으면 넣고 통합 로그 창을 띄운다(4개가 차면 알림 창),
 * 들어 있으면 즉시 뺀다(묻지 않는다).
 */
export async function toggleMergedLog(sessionId: string): Promise<void> {
  const b = getBackend();
  try {
    if (useMergedLog.getState().slots.some((s) => s.sessionId === sessionId)) {
      await b.invoke('mlog.remove', [sessionId]);
      return;
    }
    const r = await b.invoke<{ ok?: boolean; full?: boolean; already?: boolean }>('mlog.add', [sessionId]);
    if (r?.full) {
      await useUi.getState().confirm({ title: t('mlog.fullTitle'), body: t('mlog.full', { max: MERGED_LOG_SLOTS }), noCancel: true });
    }
  } catch (e) {
    useApp.getState().pushToast({ kind: 'error', text: errorMessage(e) });
  }
}

/** 본창 위쪽 아이콘: 통합 로그 창이 없으면 띄우고, 있으면 묻지 않고 닫는다. */
export async function toggleMergedLogWindow(): Promise<void> {
  const b = getBackend();
  try {
    const st = await b.invoke<{ open: boolean }>('mlog.window', ['status']);
    await b.invoke('mlog.window', [st.open ? 'close' : 'open']);
  } catch (e) {
    useApp.getState().pushToast({ kind: 'error', text: errorMessage(e) });
  }
}

// 서버 모니터링 상태 (본창·모니터 창 공통). 근거: spec/behavior/monitor.md, spec/ui/monitor.md (D183).
// 백엔드가 monitor.state(칸 목록)·monitor.sample(표본 하나)·monitor.window(창 열림) 이벤트를 보낸다.
import { create } from 'zustand';
import { getBackend, errorMessage } from '../ipc/backend';
import { useUi } from './ui';
import { useApp } from './app';
import { t } from '../i18n';

/** 마운트 지점 하나의 디스크 용량(df -P). */
export interface MonitorMount {
  mount: string;
  pct: number;
  sizeKb: number;
  freeKb: number;
}

/** 표본 하나. 값이 없으면 -1 (CPU 는 첫 표본에 없다). disk 는 df 를 읽은 표본(약 1분마다)에만 있다. */
export interface MonitorSample {
  t: number;
  cpu: number;
  mem: number;
  disk?: { mounts: MonitorMount[] };
}

/** 가장 최근에 읽은 디스크 용량(사용률 높은 순). 없으면 undefined. */
export function latestDisk(samples: MonitorSample[]): MonitorMount[] | undefined {
  for (let i = samples.length - 1; i >= 0; i--) if (samples[i].disk) return samples[i].disk!.mounts;
  return undefined;
}

/** 디스크 사용률의 위험도: 90% 이상 danger(빨강), 80% 이상 warn(주황), 그 밖 ''. */
export function diskLevel(pct: number): '' | 'warn' | 'danger' {
  return pct >= 90 ? 'danger' : pct >= 80 ? 'warn' : '';
}

export type MonitorSlotState = 'running' | 'waiting' | 'refused' | 'unsupported';

export interface MonitorSlot {
  slot: number;
  sessionId: string;
  title: string;
  target: string;
  /** 같은 서버를 가리는 열쇠(저장된 서버 id 또는 접속 대상) — 서버 하나에 모니터링 하나. */
  serverKey?: string;
  /** 세션 색(서버·폴더 색)과 환경 — 칸 테두리를 세션 창 테두리와 같게. */
  color?: string;
  env?: string;
  state: MonitorSlotState;
  error?: string;
  samples?: MonitorSample[];
}

/** 같은 서버를 가리는 열쇠(백엔드 monitorServerKey 와 같은 규칙): 저장된 서버면 서버 항목 id, 아니면 접속 대상(소문자). */
export function monitorServerKey(info: { hostId?: string | null; target: string }): string {
  return info.hostId ? `host:${info.hostId}` : `target:${info.target.trim().toLowerCase()}`;
}

/** 칸 테두리 색: 세션 창 테두리와 같은 규칙 — 운영(prod)이면 빨강, 아니면 세션 색, 없으면 기본(undefined). */
export function slotBorderColor(slot: { color?: string; env?: string }): string | undefined {
  if (slot.env === 'prod') return 'var(--danger)';
  return slot.color || undefined;
}

/** 동시에 모니터링할 수 있는 서버 수. */
export const MONITOR_SLOTS = 6;
/** 보관 시간(밀리초). */
export const MONITOR_KEEP_MS = 60 * 60 * 1000;

/** 모니터 창이 본창에 붙은 쪽(자석, D184). 빈 문자열은 떠 있음. */
export type MonitorDock = '' | 'left' | 'right' | 'top' | 'bottom';

interface MonitorStore {
  dock: MonitorDock;
  slots: MonitorSlot[];
  samples: Record<string, MonitorSample[]>;
  interval: number;
  windowOpen: boolean;
  setSlots(slots: MonitorSlot[]): void;
  addSample(sessionId: string, s: MonitorSample): void;
  load(): Promise<void>;
}

export const useMonitor = create<MonitorStore>((set) => ({
  dock: '',
  slots: [],
  samples: {},
  interval: 5,
  windowOpen: false,
  setSlots(slots) {
    set((st) => {
      const keep: Record<string, MonitorSample[]> = {};
      for (const s of slots) keep[s.sessionId] = st.samples[s.sessionId] ?? [];
      return { slots: slots.map(({ samples: _s, ...rest }) => rest), samples: keep };
    });
  },
  addSample(sessionId, s) {
    set((st) => {
      if (!st.slots.some((x) => x.sessionId === sessionId)) return st;
      const cut = s.t - MONITOR_KEEP_MS;
      const list = [...(st.samples[sessionId] ?? []), s].filter((x) => x.t >= cut);
      return { samples: { ...st.samples, [sessionId]: list } };
    });
  },
  async load() {
    const r = await getBackend().invoke<{ interval: number; slots: MonitorSlot[]; dock?: MonitorDock }>('monitor.list');
    const samples: Record<string, MonitorSample[]> = {};
    for (const s of r.slots) samples[s.sessionId] = s.samples ?? [];
    set({ interval: r.interval, slots: r.slots.map(({ samples: _s, ...rest }) => rest), samples, dock: r.dock ?? '' });
  },
}));

/** 이벤트 구독. 해제 함수를 돌려준다. */
export function subscribeMonitorEvents(): () => void {
  const b = getBackend();
  const offs = [
    b.on('monitor.state', (slots: MonitorSlot[]) => useMonitor.getState().setSlots(slots ?? [])),
    b.on('monitor.sample', (sessionId: string, s: MonitorSample) => useMonitor.getState().addSample(sessionId, s)),
    b.on('monitor.window', (w: { open: boolean }) => useMonitor.setState({ windowOpen: !!w?.open })),
    b.on('monitor.dock', (d: { side?: MonitorDock }) => useMonitor.setState({ dock: d?.side ?? '' })),
  ];
  void useMonitor.getState().load().catch(() => undefined);
  void b.invoke<{ open: boolean }>('monitor.window', ['status']).then((r) => useMonitor.setState({ windowOpen: !!r?.open })).catch(() => undefined);
  return () => offs.forEach((off) => off());
}

/**
 * 본창 창 머리글의 와드 아이콘: 세션을 모니터링에 넣고 모니터 창을 띄운다.
 * 서버 하나에 모니터링은 하나 — 그 서버를 이미 모니터링 중이면(같은 창이든 같은 서버의 다른 창이든) 알림 창(모니터 창은 앞으로).
 * 6개가 차면 알림 창. 판정은 백엔드가 한다(monitor.add 의 already·full).
 */
export async function addMonitor(sessionId: string): Promise<void> {
  try {
    const r = await getBackend().invoke<{ slot: number; already?: boolean; full?: boolean; title?: string }>('monitor.add', [sessionId]);
    if (r?.already) {
      await useUi.getState().confirm({ title: t('mon.fullTitle'), body: t('mon.already', { name: r.title ?? '' }), noCancel: true });
    } else if (r?.full) {
      await useUi.getState().confirm({ title: t('mon.fullTitle'), body: t('mon.full', { max: MONITOR_SLOTS }), noCancel: true });
    }
  } catch (e) {
    useApp.getState().pushToast({ kind: 'error', text: errorMessage(e) });
  }
}

/** 본창 위쪽 아이콘: 모니터 창이 없으면 띄우고, 있으면(모니터링이 있으면 물은 뒤) 닫는다. */
export async function toggleMonitorWindow(): Promise<void> {
  const b = getBackend();
  const st = await b.invoke<{ open: boolean; count: number }>('monitor.window', ['status']);
  if (!st.open) {
    await b.invoke('monitor.window', ['open']);
    return;
  }
  if (st.count > 0) {
    const ok = await useUi.getState().confirm({ title: t('mon.closeTitle'), body: t('mon.closeAsk', { count: st.count }), okText: t('mon.closeOk') });
    if (!ok) return;
  }
  await b.invoke('monitor.window', ['close']);
}

/** 세션(창)을 닫기 전에: 모니터링 중인 세션이 있으면 묻는다. 닫아도 되면 true. */
export async function confirmMonitorClose(sessionIds: string[]): Promise<boolean> {
  const watched = useMonitor.getState().slots.filter((s) => sessionIds.includes(s.sessionId));
  if (watched.length === 0) return true;
  return useUi.getState().confirm({
    title: t('mon.sessionCloseTitle'),
    body: t('mon.sessionCloseAsk', { name: watched.map((s) => s.title).join(', ') }),
    okText: t('mon.sessionCloseOk'),
    danger: true,
  });
}

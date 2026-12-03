// 모니터 창 (별도 Wails v3 창, `?view=monitor`). 근거: spec/ui/monitor.md (D183).
// 6칸(3열×2행) 고정. 칸마다 머리(서버 이름·접속 대상·지금 값·Excel·✕)와 CPU·메모리 꺾은선(0~100%).
// 마우스를 올리면 가장 가까운 표본의 시각과 % 를 툴팁으로 보인다.
import { useEffect, useMemo, useRef, useState } from 'react';
import { FileSpreadsheet, X, Activity } from 'lucide-react';
import { initBackend, getBackend, errorMessage } from '../ipc/backend';
import { MONITOR_SLOTS, diskLevel, latestDisk, slotBorderColor, subscribeMonitorEvents, useMonitor, type MonitorMount, type MonitorSample, type MonitorSlot } from '../state/monitor';
import { useLang, isLang, t } from '../i18n';
import type { Store } from '../ipc/types';

/** 그래프의 가로 범위: 처음 표본부터 지금까지, 최소 5분·최대 1시간. */
export function timeDomain(samples: MonitorSample[], now: number): [number, number] {
  const end = Math.max(now, samples.length ? samples[samples.length - 1].t : now);
  const first = samples.length ? samples[0].t : end;
  const span = Math.min(60 * 60 * 1000, Math.max(5 * 60 * 1000, end - first));
  return [end - span, end];
}

/** 꺾은선 조각들: 값이 없거나(-1) 표본 사이가 주기의 2.5배보다 길면(끊김) 선을 끊는다. */
export function lineSegments(samples: MonitorSample[], key: 'cpu' | 'mem', intervalSec: number): MonitorSample[][] {
  const gap = Math.max(2.5 * intervalSec * 1000, 3000);
  const out: MonitorSample[][] = [];
  let cur: MonitorSample[] = [];
  let prevT = -Infinity;
  for (const s of samples) {
    if (s[key] < 0 || s.t - prevT > gap) {
      if (cur.length) out.push(cur);
      cur = [];
    }
    if (s[key] >= 0) cur.push(s);
    prevT = s.t;
  }
  if (cur.length) out.push(cur);
  return out;
}

/** x 위치(0~1)에 가장 가까운 표본. */
export function nearestSample(samples: MonitorSample[], t: number): MonitorSample | undefined {
  let best: MonitorSample | undefined;
  for (const s of samples) if (!best || Math.abs(s.t - t) < Math.abs(best.t - t)) best = s;
  return best;
}

/** KB → 읽기 쉬운 크기(GB 는 소수 한 자리). */
const fmtKb = (kb: number) => (kb >= 1024 * 1024 ? `${(kb / 1024 / 1024).toFixed(1)} GB` : `${Math.round(kb / 1024)} MB`);

/** 디스크 툴팁: 모든 마운트 지점의 사용률·남은 용량(사용률 높은 순). */
export function diskTip(mounts: MonitorMount[]): string {
  return [t('mon.diskTitle'), ...mounts.map((m) => t('mon.diskRow', { mount: m.mount, pct: Math.round(m.pct), free: fmtKb(m.freeKb), size: fmtKb(m.sizeKb) }))].join('\n');
}

const fmtPct = (v: number) => (v < 0 ? '–' : `${Math.round(v)}%`);
const fmtTime = (ms: number) => new Date(ms).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false });

const W = 300;
const H = 90;

/** 칸 하나의 그래프: CPU(파랑)·메모리(초록) 두 선을 한 그림에 그린다 (D184). */
function Chart({ samples, interval, now }: { samples: MonitorSample[]; interval: number; now: number }) {
  const [hover, setHover] = useState<MonitorSample | undefined>();
  const ref = useRef<SVGSVGElement>(null);
  const [t0, t1] = timeDomain(samples, now);
  const x = (tm: number) => ((tm - t0) / (t1 - t0)) * W;
  const y = (v: number) => H - (v / 100) * H;
  const cpuSegs = useMemo(() => lineSegments(samples, 'cpu', interval), [samples, interval]);
  const memSegs = useMemo(() => lineSegments(samples, 'mem', interval), [samples, interval]);
  const onMove = (e: React.MouseEvent) => {
    const r = ref.current?.getBoundingClientRect();
    if (!r || !samples.length) return;
    const tm = t0 + ((e.clientX - r.left) / r.width) * (t1 - t0);
    setHover(nearestSample(samples, tm));
  };
  const line = (seg: MonitorSample[], kind: 'cpu' | 'mem', i: number) => (
    <polyline key={`${kind}-${i}`} className={`mon-line ${kind}`} points={seg.map((p) => `${x(p.t).toFixed(1)},${y(p[kind]).toFixed(1)}`).join(' ')} />
  );
  return (
    <div className="mon-chart" data-testid="mon-chart">
      <svg ref={ref} viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="none" onMouseMove={onMove} onMouseLeave={() => setHover(undefined)} role="img" aria-label={`CPU · ${t('mon.mem')}`}>
        {/* 25% 씩 4칸 — 눈으로 대략 읽게(D184). 외곽선은 svg 테두리(CSS) */}
        {[25, 50, 75].map((v) => <line key={v} className="mon-grid" x1={0} x2={W} y1={y(v)} y2={y(v)} data-testid="mon-gridline" />)}
        {memSegs.map((seg, i) => line(seg, 'mem', i))}
        {cpuSegs.map((seg, i) => line(seg, 'cpu', i))}
        {hover && (
          <>
            <line className="mon-cursor" x1={x(hover.t)} x2={x(hover.t)} y1={0} y2={H} />
            {hover.mem >= 0 && <circle className="mon-dot mem" cx={x(hover.t)} cy={y(hover.mem)} r={2.5} />}
            {hover.cpu >= 0 && <circle className="mon-dot cpu" cx={x(hover.t)} cy={y(hover.cpu)} r={2.5} />}
          </>
        )}
      </svg>
      {/* 눈금 글자: 줄 왼쪽 끝(그림 비율과 상관없이 글자가 찌그러지지 않게 HTML 로) */}
      <div className="mon-ticks" aria-hidden="true">
        {[75, 50, 25].map((v) => (
          <span key={v} style={{ top: `${100 - v}%` }}>
            {v}%
          </span>
        ))}
      </div>
      {hover && (
        // 오른쪽 절반이면 왼쪽으로 펼쳐 좁은 칸(좌우에 붙인 창)에서도 잘리지 않게 한다
        <div className="mon-tip" role="tooltip" style={x(hover.t) / W > 0.5 ? { right: `${(1 - x(hover.t) / W) * 100}%` } : { left: `${(x(hover.t) / W) * 100}%` }}>
          <span>{fmtTime(hover.t)}</span> · <span className="mon-v cpu">CPU {fmtPct(hover.cpu)}</span> · <span className="mon-v mem">{t('mon.mem')} {fmtPct(hover.mem)}</span>
        </div>
      )}
    </div>
  );
}

const STATE_TEXT = {
  waiting: 'mon.stateWaiting',
  refused: 'mon.stateRefused',
  unsupported: 'mon.stateUnsupported',
} as const;

function SlotCard({ slot, samples, interval, now }: { slot: MonitorSlot; samples: MonitorSample[]; interval: number; now: number }) {
  const last = samples[samples.length - 1];
  const borderColor = slotBorderColor(slot);
  const mounts = latestDisk(samples);
  const [error, setError] = useState('');
  const exportXlsx = async () => {
    setError('');
    try {
      await getBackend().invoke('monitor.export', [slot.sessionId]);
    } catch (e) {
      setError(errorMessage(e));
    }
  };
  return (
    // 칸 테두리를 그 서버 세션 창의 테두리 색과 같게(운영이면 빨강, 아니면 세션 색). 1px 테두리 + 안쪽 1px 로 세션 창처럼 또렷하게.
    <div
      className="mon-slot"
      data-testid="mon-slot"
      style={borderColor ? { borderColor, boxShadow: `0 0 0 1px ${borderColor} inset` } : undefined}
    >
      <div className="mon-head">
        <div className="mon-name" title={slot.target}>
          <b>{slot.title}</b> <span className="faint">{slot.target}</span>
        </div>
        {/* 글자색을 그래프 선 색과 맞춘다(CPU 파랑, 메모리 초록, D184) */}
        <div className="mon-now" data-testid="mon-now">
          <span className="mon-v cpu">CPU {last ? fmtPct(last.cpu) : '–'}</span>
          <span className="mon-v mem">{t('mon.mem')} {last ? fmtPct(last.mem) : '–'}</span>
          {/* 디스크: 가장 많이 찬 마운트 하나만(D186), 위험도는 색 — 90% 이상 빨강, 80% 이상 주황. 나머지는 툴팁 */}
          {mounts && mounts.length > 0 && (
            <span className={`mon-v disk ${diskLevel(mounts[0].pct)}`} title={diskTip(mounts)} data-testid="mon-disk">
              {mounts[0].mount} {Math.round(mounts[0].pct)}%
            </span>
          )}
        </div>
        <button className="icon-btn small" title={t('mon.export')} aria-label={t('mon.export')} disabled={!samples.length} onClick={() => void exportXlsx()}>
          <FileSpreadsheet size={13} />
        </button>
        <button className="icon-btn small" title={t('mon.remove')} aria-label={t('mon.remove')} onClick={() => void getBackend().invoke('monitor.remove', [slot.sessionId])}>
          <X size={13} />
        </button>
      </div>
      {slot.state !== 'running' && <div className="mon-state">{t(STATE_TEXT[slot.state])}</div>}
      {error && <div className="mon-state error">{error}</div>}
      <Chart samples={samples} interval={interval} now={now} />
    </div>
  );
}

/**
 * 모니터 창의 본문(시험에서 바로 그린다). 칸 배치는 붙은 쪽에 따라(D184):
 *   - 떠 있음: 6칸 고정 3열×2행(빈 칸 자리 유지)
 *   - 본창 좌우에 붙음: 6칸을 한 서버씩 세로 한 줄로(창 높이를 나눠 씀)
 *   - 본창 위아래에 붙음: 6칸을 한 서버씩 가로 한 줄로(창 폭을 나눠 씀)
 *   빈 칸도 자리를 지킨다(2026-12-03 사용자 "위 아래로 붙으면 가로 6개가 보이지 않는다").
 */
export function MonitorGrid() {
  const dock = useMonitor((s) => s.dock);
  const slots = useMonitor((s) => s.slots);
  const samples = useMonitor((s) => s.samples);
  const interval = useMonitor((s) => s.interval);
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const id = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(id);
  }, []);
  const layout = dock === 'left' || dock === 'right' ? 'vertical' : dock === 'top' || dock === 'bottom' ? 'horizontal' : 'grid';
  // 언제나 6칸 고정(칸 번호 자리) — 배치만 3×2 / 세로 한 줄 / 가로 한 줄
  const cells: (MonitorSlot | undefined)[] = Array.from({ length: MONITOR_SLOTS }, (_, i) => slots.find((s) => s.slot === i));
  return (
    <div className={`mon-grid-wrap ${layout}`} data-layout={layout} style={layout === 'grid' ? undefined : ({ '--mon-n': String(cells.length) } as React.CSSProperties)}>
      {cells.map((slot, i) =>
        slot ? (
          <SlotCard key={slot.sessionId} slot={slot} samples={samples[slot.sessionId] ?? []} interval={interval} now={now} />
        ) : (
          <div key={`empty-${i}`} className="mon-slot empty" data-testid="mon-slot-empty">
            <Activity size={16} />
            <span>{t('mon.empty')}</span>
          </div>
        ),
      )}
    </div>
  );
}

/** 모니터 창의 루트: 백엔드·언어·테마를 준비하고 이벤트를 받는다. */
export function MonitorApp() {
  const [ready, setReady] = useState(false);
  useLang((s) => s.lang);
  useEffect(() => {
    let off = () => undefined as void;
    let cancelled = false;
    (async () => {
      await initBackend();
      if (cancelled) return;
      const store = await getBackend().invoke<Store>('store.get').catch(() => undefined);
      const lang = store?.settings.language;
      if (isLang(lang)) useLang.getState().setLang(lang);
      document.documentElement.dataset.theme = String(store?.settings.theme ?? 'dark');
      off = subscribeMonitorEvents();
      setReady(true);
    })();
    return () => {
      cancelled = true;
      off();
    };
  }, []);
  if (!ready) return null;
  return (
    <div className="mon-app">
      <MonitorGrid />
    </div>
  );
}

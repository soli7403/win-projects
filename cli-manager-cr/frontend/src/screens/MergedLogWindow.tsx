// 통합 로그 창 (별도 Wails v3 창, `?view=mergedlog`). 근거: spec/ui/merged-log.md (D188).
// 위에서 아래로: 세션 목록 줄(알약: 색 점·이름·[끊김]·✕, 누르면 강조, 우클릭 숨기기) → 도구 줄(필터·일시 정지·비우기·저장·파일로 계속 쓰기)
// → 숨긴 세션 안내 → 줄 목록(가상 스크롤, 초당 최대 10번 갱신, 맨 아래 따라가기).
import { termFontFamily } from '../lib/fonts';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { ArrowDown, Lock, Pause, Play, ScrollText, X } from 'lucide-react';
import { initBackend, getBackend, errorMessage } from '../ipc/backend';
import { useLang, isLang, t } from '../i18n';
import type { HighlightRule, Store, VaultStatus } from '../ipc/types';
import { compileRules, findMatches, type CompiledRule } from '../lib/highlight';
import { LineStore, clampMaxLines, compileFilter, fmtClock, fmtSaveLine, textWidth, toMLine, type MLine } from '../lib/mergedLines';
import type { MergedLogSlot, MergedLogState } from '../state/mergedLog';
import { MERGED_LOG_SLOTS } from '../state/mergedLog';

/** 줄 높이(px) — CSS 의 .mlog-row 와 같다. */
export const ROW_H = 18;
/** 화면 갱신 간격(ms) — 초당 최대 10번. */
const TICK_MS = 100;
/** 저장할 때 한 번에 보내는 줄 수. */
const SAVE_CHUNK = 5000;

/** 알약·이름 색: 운영(prod)이면 빨강, 아니면 세션 색, 없으면 흐린 글자색 (세션 창 테두리와 같은 규칙). */
export function sessionColor(s: { color?: string; env?: string } | undefined): string {
  if (s?.env === 'prod') return 'var(--danger)';
  return s?.color || 'var(--fg-3)';
}

/** 화면에 그릴 줄 범위(가상 스크롤): 보이는 줄 앞뒤로 overscan 만큼 더. */
export function visibleRange(scrollTop: number, height: number, count: number, overscan = 10): [number, number] {
  const first = Math.max(0, Math.floor(scrollTop / ROW_H) - overscan);
  const last = Math.min(count, Math.ceil((scrollTop + height) / ROW_H) + overscan);
  return [first, last];
}

/** 글에 키워드 강조를 칠한 조각들. */
function Highlighted({ text, rules }: { text: string; rules: readonly CompiledRule[] }) {
  if (!rules.length) return <>{text}</>;
  const ms = findMatches(text, rules);
  if (!ms.length) return <>{text}</>;
  const out: React.ReactNode[] = [];
  let at = 0;
  ms.forEach((m, i) => {
    if (m.start > at) out.push(text.slice(at, m.start));
    out.push(
      <span key={i} style={m.background ? { background: m.color, color: '#fff' } : { color: m.color }}>
        {text.slice(m.start, m.end)}
      </span>,
    );
    at = m.end;
  });
  if (at < text.length) out.push(text.slice(at));
  return <>{out}</>;
}

interface Menu {
  x: number;
  y: number;
  sid: string;
}

/** 통합 로그 창 본문. */
export function MergedLogView() {
  const b = getBackend();
  const storeRef = useRef(new LineStore());
  const st = storeRef.current;
  const [slots, setSlots] = useState<MergedLogSlot[]>([]);
  const [recording, setRecording] = useState('');
  const [recError, setRecError] = useState('');
  const [status, setStatus] = useState<{
    text: string;
    error?: boolean;
  } | null>(null);
  const [locked, setLocked] = useState(false);
  const [rules, setRules] = useState<CompiledRule[]>([]);
  const [font, setFont] = useState<string | undefined>();
  // 화면 상태
  const [focusSid, setFocusSid] = useState<string | null>(null);
  const [hidden, setHidden] = useState<ReadonlySet<string>>(new Set());
  const [filterText, setFilterText] = useState('');
  const [regex, setRegex] = useState(false);
  const [exclude, setExclude] = useState(false);
  const [paused, setPaused] = useState(false);
  const [menu, setMenu] = useState<Menu | null>(null);
  // 가상 스크롤
  const listRef = useRef<HTMLDivElement>(null);
  const [scrollTop, setScrollTop] = useState(0);
  const [viewH, setViewH] = useState(400);
  const followRef = useRef(true);
  const [follow, setFollow] = useState(true);
  const unfollowAt = useRef(0);
  const trimmedSeen = useRef(0);
  const programmatic = useRef(false);
  const [, setTick] = useState(0);
  const shownVersion = useRef(-1);
  // 세션 id → 칸 정보(빠진 뒤에도 색을 쓰게 남긴다)
  const known = useRef(new Map<string, MergedLogSlot>());

  const filter = useMemo(() => compileFilter({ text: filterText, regex, exclude, hidden }), [filterText, regex, exclude, hidden]);
  useEffect(() => {
    st.setFilter(filter.match);
  }, [filter, st]);

  // 백엔드 이벤트
  useEffect(() => {
    const applyState = (s: MergedLogState) => {
      const list = s?.slots ?? [];
      for (const x of list) known.current.set(x.sessionId, x);
      setSlots(list);
      setRecording(s?.recording ?? '');
      if (s?.recError) setRecError(s.recError);
      // 빠진 칸의 숨기기·강조는 푼다
      const ids = new Set(list.map((x) => x.sessionId));
      setHidden((h) => (Array.from(h).some((id) => !ids.has(id)) ? new Set(Array.from(h).filter((id) => ids.has(id))) : h));
      setFocusSid((f) => (f && !ids.has(f) ? null : f));
    };
    const applySettings = async () => {
      const store = await b.invoke<Store>('store.get').catch(() => undefined);
      if (!store) return;
      st.setMax(clampMaxLines(store.settings.mergedLogMaxLines));
      setRules(compileRules(store.settings.highlightRules as HighlightRule[] | undefined));
      setFont(termFontFamily(store.settings.fontFamily || undefined));
    };
    const offs = [
      b.on('mlog.state', (s: MergedLogState) => applyState(s)),
      b.on('mlog.lines', (batch: { seq: number; lines: unknown[][] }) => {
        if (!batch?.lines) return;
        st.append(batch.lines.map(toMLine));
        void b.invoke('mlog.ack', [batch.seq]).catch(() => undefined);
      }),
      b.on('vault.changed', (open: boolean) => setLocked(!open)),
      b.on('store.changed', () => void applySettings()),
    ];
    void b
      .invoke<MergedLogState>('mlog.list')
      .then(applyState)
      .catch(() => undefined);
    void b
      .invoke<VaultStatus>('vault.status')
      .then((v) => setLocked(!!v?.initialized && !v.unlocked))
      .catch(() => undefined);
    void applySettings();
    return () => offs.forEach((off) => off());
  }, [b, st]);

  // 화면 갱신: 초당 최대 10번, 바뀐 것이 있을 때만
  useEffect(() => {
    const id = window.setInterval(() => {
      if (st.version === shownVersion.current) return;
      shownVersion.current = st.version;
      const el = listRef.current;
      // 앞에서 지운 줄만큼 스크롤 위치를 고쳐 보고 있는 줄이 밀리지 않게(따라가는 중이 아닐 때)
      const trimmed = st.viewTrimmed - trimmedSeen.current;
      trimmedSeen.current = st.viewTrimmed;
      if (el && trimmed > 0 && !followRef.current) {
        programmatic.current = true;
        el.scrollTop = Math.max(0, el.scrollTop - trimmed * ROW_H);
      }
      setTick((n) => n + 1);
    }, TICK_MS);
    return () => window.clearInterval(id);
  }, [st]);

  // 따라가는 중이면 그린 뒤 맨 아래로
  useEffect(() => {
    const el = listRef.current;
    if (!el) return;
    if (followRef.current && !paused) {
      const bottom = st.shown * ROW_H - el.clientHeight;
      if (bottom > 0 && Math.abs(el.scrollTop - bottom) > 1) {
        programmatic.current = true;
        el.scrollTop = bottom;
      }
    }
  });

  // 창 크기
  useEffect(() => {
    const el = listRef.current;
    if (!el) return;
    const ro = new ResizeObserver(() => setViewH(el.clientHeight));
    ro.observe(el);
    setViewH(el.clientHeight);
    return () => ro.disconnect();
  }, [locked]);

  const onScroll = () => {
    const el = listRef.current;
    if (!el) return;
    setScrollTop(el.scrollTop);
    if (programmatic.current) {
      programmatic.current = false;
      return;
    }
    const atBottom = el.scrollTop + el.clientHeight >= el.scrollHeight - ROW_H * 1.5;
    if (atBottom !== followRef.current) {
      followRef.current = atBottom;
      setFollow(atBottom);
      if (!atBottom) unfollowAt.current = st.viewAppended;
    }
  };

  const toBottom = () => {
    followRef.current = true;
    setFollow(true);
    const el = listRef.current;
    if (el) {
      programmatic.current = true;
      el.scrollTop = el.scrollHeight;
    }
  };

  const togglePause = () => {
    const next = !paused;
    st.setPaused(next);
    setPaused(next);
  };

  const flash = useCallback((text: string, error = false) => {
    setStatus({ text, error });
    window.setTimeout(() => setStatus((s) => (s?.text === text ? null : s)), 6000);
  }, []);

  const save = async () => {
    try {
      const token = await b.invoke<string | null>('mlog.saveBegin');
      if (!token) return;
      const all = st.visible();
      try {
        for (let i = 0; i < all.length; i += SAVE_CHUNK) {
          await b.invoke('mlog.saveChunk', [
            token,
            all
              .slice(i, i + SAVE_CHUNK)
              .map(fmtSaveLine)
              .join(''),
          ]);
        }
      } catch (e) {
        await b.invoke('mlog.saveEnd', [token, true]).catch(() => undefined);
        throw e;
      }
      const path = await b.invoke<string>('mlog.saveEnd', [token]);
      if (path) flash(t('mlog.saved', { path }));
    } catch (e) {
      flash(t('mlog.saveFailed', { error: errorMessage(e) }), true);
    }
  };

  const toggleRecord = async () => {
    try {
      if (recording) {
        await b.invoke('mlog.record', ['stop']);
      } else {
        setRecError('');
        await b.invoke('mlog.record', ['start']);
      }
    } catch (e) {
      setRecError(errorMessage(e));
    }
  };

  const remove = (sid: string) => void b.invoke('mlog.remove', [sid]).catch((e) => flash(errorMessage(e), true));
  const hide = (sid: string, on: boolean) =>
    setHidden((h) => {
      const n = new Set(h);
      if (on) n.add(sid);
      else n.delete(sid);
      return n;
    });
  const onlyThis = (sid: string) => setHidden(new Set(slots.map((s) => s.sessionId).filter((id) => id !== sid)));

  // 그릴 줄
  const count = st.shown;
  const [first, last] = visibleRange(scrollTop, viewH, count);
  const rows: { i: number; l: MLine }[] = [];
  for (let i = first; i < last; i++) {
    const l = st.at(i);
    if (l) rows.push({ i, l });
  }
  const labelW = Math.max(4, ...Array.from(known.current.values()).map((s) => textWidth(s.label)));
  const newCount = paused ? st.heldCount : follow ? 0 : Math.max(0, st.viewAppended - unfollowAt.current);
  const hiddenCount = slots.filter((s) => hidden.has(s.sessionId)).length;

  return (
    <div className="mlog-app" onClick={() => menu && setMenu(null)}>
      {/* 세션 목록 줄 */}
      <div className="mlog-chips" data-testid="mlog-chips">
        {slots.length === 0 && <span className="faint small">{t('mlog.empty')}</span>}
        {slots.map((s) => {
          const color = sessionColor(s);
          const isFocus = focusSid === s.sessionId;
          const isHidden = hidden.has(s.sessionId);
          const down = st.isDown(s.sessionId);
          return (
            <span
              key={s.sessionId}
              className={`mlog-chip${isFocus ? ' focus' : ''}${isHidden ? ' hidden' : ''}`}
              style={isFocus ? { borderColor: color } : undefined}
              title={t('mlog.chipTip', {
                target: s.target,
                time: fmtClock(s.since).slice(0, 8),
              })}
              data-testid="mlog-chip"
              onClick={() => setFocusSid(isFocus ? null : s.sessionId)}
              onContextMenu={(e) => {
                e.preventDefault();
                setMenu({ x: e.clientX, y: e.clientY, sid: s.sessionId });
              }}
            >
              <span className="mlog-dot" style={{ background: color }} />
              <span className="mlog-chip-name">{s.label}</span>
              {down && <span className="mlog-down">[{t('mlog.down')}]</span>}
              <button
                className="icon-btn small"
                title={t('mlog.remove')}
                aria-label={t('mlog.remove')}
                data-testid="mlog-chip-remove"
                onClick={(e) => {
                  e.stopPropagation();
                  remove(s.sessionId);
                }}
              >
                <X size={11} />
              </button>
            </span>
          );
        })}
        <span className="mlog-slots faint small">{`${slots.length}/${MERGED_LOG_SLOTS}`}</span>
      </div>

      {/* 도구 줄 */}
      <div className="mlog-tools">
        <input
          className={`mlog-filter${filter.invalid ? ' invalid' : ''}`}
          placeholder={t('mlog.filter')}
          value={filterText}
          onChange={(e) => setFilterText(e.target.value)}
          data-testid="mlog-filter"
        />
        <button className={`mlog-tog${regex ? ' on' : ''}`} title={t('mlog.regex')} aria-pressed={regex} onClick={() => setRegex(!regex)}>
          .*
        </button>
        <button className={`mlog-tog${exclude ? ' on' : ''}`} title={t('mlog.excludeTip')} aria-pressed={exclude} onClick={() => setExclude(!exclude)}>
          {t('mlog.exclude')}
        </button>
        <span className="mlog-sep" />
        <button className="btn small-btn" onClick={togglePause} data-testid="mlog-pause">
          {paused ? <Play size={12} /> : <Pause size={12} />} {paused ? t('mlog.resume') : t('mlog.pause')}
        </button>
        {paused && newCount > 0 && <span className="faint small">{t('mlog.newLines', { n: newCount.toLocaleString() })}</span>}
        <button className="btn small-btn" onClick={() => st.clear()} data-testid="mlog-clear">
          {t('mlog.clear')}
        </button>
        <button className="btn small-btn" onClick={() => void save()} disabled={count === 0} data-testid="mlog-save">
          {t('mlog.save')}
        </button>
        <button
          className={`btn small-btn${recording ? ' on' : ''}`}
          title={recording ? t('mlog.recording', { path: recording }) : undefined}
          aria-pressed={!!recording}
          onClick={() => void toggleRecord()}
          data-testid="mlog-record"
        >
          {t('mlog.record')}
        </button>
        <span className="mlog-grow" />
        {recError && <span className="mlog-err small">{t('mlog.recError', { error: recError })}</span>}
        {status && <span className={`small ${status.error ? 'mlog-err' : 'faint'}`}>{status.text}</span>}
        <span className="faint small mlog-count" data-testid="mlog-count" data-received={st.received}>
          {t('mlog.count', {
            shown: count.toLocaleString(),
            total: st.total.toLocaleString(),
          })}
        </span>
      </div>

      {/* 숨긴 세션 안내 */}
      {hiddenCount > 0 && (
        <div className="mlog-hiddenbar small">
          {t('mlog.hiddenBar', { n: hiddenCount })} ·{' '}
          <button className="btn link" onClick={() => setHidden(new Set())}>
            {t('mlog.showAll')}
          </button>
        </div>
      )}

      {/* 줄 목록 */}
      {locked ? (
        <div className="mlog-locked" data-testid="mlog-locked">
          <Lock size={20} />
          <span>{t('mlog.locked')}</span>
        </div>
      ) : (
        <div className="mlog-listwrap">
          <div className="mlog-list" ref={listRef} onScroll={onScroll} style={{ fontFamily: font }} data-testid="mlog-list">
            {count === 0 && (
              <div className="mlog-nolines faint">
                <ScrollText size={18} />
                <span>{t('mlog.noLines')}</span>
              </div>
            )}
            <div
              className="mlog-spacer"
              style={{
                height: count * ROW_H,
                minWidth: `${labelW + st.maxText + 18}ch`,
              }}
            >
              {rows.map(({ i, l }) => {
                const slot = known.current.get(l.sid);
                const dim = focusSid !== null && l.sid !== focusSid;
                const hl = focusSid !== null && l.sid === focusSid;
                const color = sessionColor(slot);
                return (
                  <div
                    key={i}
                    className={`mlog-row${l.kind ? ' mark' : ''}${dim ? ' dim' : ''}${hl ? ' hl' : ''}`}
                    style={{
                      top: i * ROW_H,
                      ...(hl
                        ? {
                            background: `color-mix(in srgb, ${color} 18%, transparent)`,
                          }
                        : null),
                    }}
                    onDoubleClick={() => l.sid && void b.invoke('mlog.focus', [l.sid]).catch(() => undefined)}
                    data-testid="mlog-row"
                  >
                    <span className="mlog-time">{fmtClock(l.t)}</span>
                    <span
                      className="mlog-label"
                      style={{
                        width: `${labelW}ch`,
                        color: l.kind ? undefined : color,
                      }}
                    >
                      {l.kind ? '' : l.label}
                    </span>
                    <span className="mlog-text">{l.kind ? l.text : <Highlighted text={l.text} rules={rules} />}</span>
                  </div>
                );
              })}
            </div>
          </div>
          {!follow && !paused && (
            <button className="mlog-tobottom btn small-btn" onClick={toBottom} data-testid="mlog-tobottom">
              <ArrowDown size={12} /> {t('mlog.toBottom', { n: newCount.toLocaleString() })}
            </button>
          )}
        </div>
      )}

      {menu && (
        <div className="ctx-menu mlog-menu" style={{ left: menu.x, top: menu.y }} onClick={(e) => e.stopPropagation()}>
          {hidden.has(menu.sid) ? (
            <button className="ctx-item" onClick={() => (hide(menu.sid, false), setMenu(null))}>
              {t('mlog.show')}
            </button>
          ) : (
            <button className="ctx-item" onClick={() => (hide(menu.sid, true), setMenu(null))}>
              {t('mlog.hide')}
            </button>
          )}
          <button className="ctx-item" onClick={() => (onlyThis(menu.sid), setMenu(null))}>
            {t('mlog.only')}
          </button>
        </div>
      )}
    </div>
  );
}

/** 통합 로그 창의 루트: 백엔드·언어·테마를 준비한다. */
export function MergedLogApp() {
  const [ready, setReady] = useState(false);
  useLang((s) => s.lang);
  useEffect(() => {
    let cancelled = false;
    (async () => {
      await initBackend();
      if (cancelled) return;
      const store = await getBackend()
        .invoke<Store>('store.get')
        .catch(() => undefined);
      const lang = store?.settings.language;
      if (isLang(lang)) useLang.getState().setLang(lang);
      document.documentElement.dataset.theme = String(store?.settings.theme ?? 'dark');
      setReady(true);
    })();
    return () => {
      cancelled = true;
    };
  }, []);
  if (!ready) return null;
  return <MergedLogView />;
}

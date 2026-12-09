// 비교 창 (별도 Wails v3 창, `?view=compare`). 근거: spec/behavior/compare.md, spec/ui/compare.md.
// 위에서 아래로: 머리 줄(뒤로 · 왼쪽 ↔ 오른쪽 · 방식) → 본문(text: 좌우 나란히 / binary: 판정 표 + 16진수 / 폴더: 항목 목록).
// 폴더 비교에서 파일을 열면 그 파일의 비교가 위에 쌓이고, [뒤로] 로 폴더 비교에 돌아온다.
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { ArrowLeft, ArrowLeftRight, ChevronDown, ChevronUp, File, Folder, Lock, Pencil } from 'lucide-react';
import { Compartment, RangeSet, type Extension } from '@codemirror/state';
import { Decoration, EditorView, GutterMarker, gutterLineClass } from '@codemirror/view';
import { MergeView } from '@codemirror/merge';
import { getBackend, errorMessage } from '../ipc/backend';
import { t } from '../i18n';
import { useApp } from '../state/app';
import { useUi } from '../state/ui';
import { ContextMenuHost } from '../ui/ContextMenu';
import { DialogHost } from '../ui/DialogHost';
import { Toasts } from '../ui/Toasts';
import { useAuxWindow } from '../lib/auxWindow';
import { cmBase } from '../lib/cmSetup';
import { detectLang } from '../lib/fileLang';
import { computeLineDiff } from '../lib/lineDiff';
import { FILE_ENCODINGS, encodingName, eolName } from '../lib/encodingNames';
import { formatBytes } from '../lib/sftpPath';
import { asciiOf, bytesOf, hexByte, hexRows, joinRel, treeRows, type TreeEntry, type TreeRow } from '../lib/compareView';
import type { FileSide } from './EditorWindow';
import '../styles/editor.css';

export type CompareMode = 'text' | 'binary';

export interface CompareRequest {
  a: FileSide;
  b: FileSide;
  mode: CompareMode;
  isDir: boolean;
}

interface TextFile {
  text: string;
  encoding: string;
  eol: string;
  bad: boolean;
  size: number;
}

interface TextReply {
  refused?: 'tooLarge' | 'binary';
  side?: 'a' | 'b';
  limit: number;
  a?: TextFile;
  b?: TextFile;
}

interface Edge {
  same: boolean;
  firstDiff: number;
  offA: number;
  offB: number;
  a: string;
  b: string;
}

interface BinaryReply {
  sizeA: number;
  sizeB: number;
  head: Edge;
  tail: Edge;
  sumDone: boolean;
  sumA: string;
  sumB: string;
  verdict: 'same' | 'diff';
}

interface TreeReply {
  entries: TreeEntry[];
  truncated: boolean;
  same: number;
  diff: number;
  onlyA: number;
  onlyB: number;
  /** 읽을 수 없어 비교하지 못한 항목 수. */
  unread?: number;
}

interface Progress {
  id: string;
  phase: string;
  done: number;
  total: number;
}

let jobSeq = 0;
const newJob = () => `cmp-${Date.now()}-${++jobSeq}`;
const refOf = (s: FileSide) => ({ sessionId: s.sessionId, path: s.path });
const toastErr = (e: unknown) => useApp.getState().pushToast({ kind: 'error', text: errorMessage(e) });
const mb = (bytes: number) => String(Math.round(bytes / (1024 * 1024)));
/** 비교 한 건을 가르는 열쇠 — 경로가 같아도 세션(서버)이 다르면 다른 비교다. */
const pairKey = (r: CompareRequest) => `${r.a.sessionId}:${r.a.path}|${r.b.sessionId}:${r.b.path}`;

function openInEditor(side: FileSide): void {
  void getBackend().invoke('editor.open', [refOf(side)]).catch(toastErr);
}

/** 백엔드의 진행 알림 가운데 내 작업 것만 받는다. */
function useProgress(job: string | null): Progress | null {
  const [progress, setProgress] = useState<Progress | null>(null);
  useEffect(() => {
    setProgress(null);
    if (!job) return;
    return getBackend().on('compare.progress', (p: Progress) => {
      if (p?.id === job) setProgress(p);
    });
  }, [job]);
  return progress;
}

function progressText(p: Progress | null): string {
  if (!p) return t('compare.working');
  switch (p.phase) {
    case 'sumA':
    case 'sumB':
      return t('compare.progressSum', { side: p.phase === 'sumA' ? t('compare.left') : t('compare.right'), done: formatBytes(p.done), total: formatBytes(p.total) });
    case 'scan':
      return t('compare.progressScan', { count: p.done });
    default:
      return t('compare.progressFiles', { done: p.done, total: p.total });
  }
}

function Working({ job, progress }: { job: string; progress: Progress | null }) {
  return (
    <div className="cmp-cover" data-testid="compare-working">
      <span>{progressText(progress)}</span>
      <button className="btn small-btn" onClick={() => void getBackend().invoke('compare.cancel', [job]).catch(() => undefined)}>
        {t('common.cancel')}
      </button>
    </div>
  );
}

// ───────────────────────── text ─────────────────────────

const wsOnlyLine = Decoration.line({ class: 'cmp-wsonly' });
const wsOnlyGutter = new (class extends GutterMarker {
  elementClass = 'cmp-wsonly-g';
})();

/** 공백만 달라 같은 줄로 본 줄(시작 자리 목록)의 바뀜 표시를 지우는 확장. */
function wsOnlyMarks(starts: readonly number[]): Extension {
  if (!starts.length) return [];
  return [
    EditorView.decorations.of(Decoration.set(starts.map((at) => wsOnlyLine.range(at)))),
    gutterLineClass.of(RangeSet.of(starts.map((at) => wsOnlyGutter.range(at)))),
  ];
}

function TextCompare({ req, onBinary }: { req: CompareRequest; onBinary: () => void }) {
  const b = getBackend();
  const [reply, setReply] = useState<TextReply | null>(null);
  const [error, setError] = useState('');
  const [enc, setEnc] = useState<[string, string]>(['', '']);
  const [ignoreWs, setIgnoreWs] = useState(false);
  const [langExt, setLangExt] = useState<Extension>([]);
  const hostRef = useRef<HTMLDivElement>(null);
  const mergeRef = useRef<MergeView | null>(null);
  const langComp = useRef(new Compartment()).current;

  useEffect(() => {
    let cancelled = false;
    setReply(null);
    setError('');
    b.invoke<TextReply>('compare.text', [refOf(req.a), refOf(req.b), enc[0], enc[1]])
      .then((r) => !cancelled && setReply(r))
      .catch((e) => !cancelled && setError(errorMessage(e)));
    return () => {
      cancelled = true;
    };
  }, [b, req, enc]);

  // 언어별 색: 오른쪽 파일 이름으로 정한다(같은 종류의 파일끼리 비교하는 것이 보통이다).
  useEffect(() => {
    let cancelled = false;
    const first = reply?.b?.text.slice(0, 200).split('\n')[0] ?? '';
    void detectLang(req.b.path, first)
      .load()
      .then((ext) => !cancelled && setLangExt(ext))
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [req.b.path, reply]);

  const data = reply?.a && reply.b ? { a: reply.a, b: reply.b } : null;
  // 줄 비교는 여기서 한 번 계산한다: 다른 곳의 수와 [이전]·[다음]이 서는 곳은 이 결과로 정한다
  // (공백 무시 때 공백만 다른 줄은 화면 라이브러리의 묶음에는 들어가지만 다른 곳으로 세지 않는다).
  const textA = data?.a.text;
  const textB = data?.b.text;
  const diff = useMemo(() => (textA === undefined || textB === undefined ? null : computeLineDiff(textA, textB, { ignoreWhitespace: ignoreWs })), [textA, textB, ignoreWs]);
  const chunks = diff ? diff.ranges.length : -1;
  useEffect(() => {
    if (!hostRef.current || !data || !diff) return;
    const ext = (wsOnly: readonly number[]) => [cmBase({ editable: false }), langComp.of(langExt), EditorView.editable.of(false), wsOnlyMarks(wsOnly)];
    const view = new MergeView({
      parent: hostRef.current,
      a: { doc: data.a.text, extensions: ext(diff.wsOnlyA) },
      b: { doc: data.b.text, extensions: ext(diff.wsOnlyB) },
      gutter: true,
      highlightChanges: true,
      collapseUnchanged: { margin: 3, minSize: 8 },
      diffConfig: { override: (x, y) => (x === data.a.text && y === data.b.text ? diff.changes : computeLineDiff(x, y, { ignoreWhitespace: ignoreWs }).changes) },
    });
    mergeRef.current = view;
    return () => {
      view.destroy();
      mergeRef.current = null;
    };
    // langExt 는 아래에서 따로 갈아 끼운다(비교를 다시 계산하지 않게).
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [data?.a, data?.b, diff]);
  useEffect(() => {
    const view = mergeRef.current;
    if (!view) return;
    view.a.dispatch({ effects: langComp.reconfigure(langExt) });
    view.b.dispatch({ effects: langComp.reconfigure(langExt) });
  }, [langExt, langComp, data?.a, data?.b, diff]);

  const jumped = useRef<unknown>(null); // 마지막으로 [이전]·[다음]을 쓴 비교 결과
  /** 다음(이전) 다른 곳으로 — 끝에서는 처음(끝)으로 돌아간다. */
  const jump = (next: boolean) => {
    const view = mergeRef.current?.b;
    const starts = diff?.startsB ?? [];
    if (!view || !starts.length) return;
    const head = view.state.selection.main.head;
    // 아직 한 번도 옮기지 않았으면 지금 자리의 다른 곳도 "다음"이다 — 첫 줄부터 다르면 첫 [다음]이 그것을 건너뛰지 않게.
    const fresh = jumped.current !== diff && head === 0; // 사용자가 자리를 옮겨 두었으면 그 뒤에서 찾는다
    jumped.current = diff;
    const at = next ? (starts.find((p) => (fresh ? p >= head : p > head)) ?? starts[0]) : ([...starts].reverse().find((p) => p < head) ?? starts[starts.length - 1]);
    const pos = Math.min(at, view.state.doc.length);
    view.focus();
    view.dispatch({ selection: { anchor: pos }, effects: EditorView.scrollIntoView(pos, { y: 'center' }) });
  };

  const encMenu = (el: HTMLElement, idx: 0 | 1, current: string) => {
    const r = el.getBoundingClientRect();
    useUi.getState().openMenu(
      r.left,
      r.bottom + 4,
      FILE_ENCODINGS.map((id) => ({
        label: `${id === current ? '✓ ' : '   '}${encodingName(id)}`,
        onSelect: () => setEnc((cur) => (idx === 0 ? [id, cur[1]] : [cur[0], id])),
      })),
    );
  };

  if (error) return <div className="cmp-cover" role="alert" data-testid="compare-error">{error}</div>;
  if (!reply) return <div className="cmp-cover">{t('common.loading')}</div>;
  if (reply.refused) {
    const name = (reply.side === 'a' ? req.a : req.b).name;
    return (
      <div className="cmp-cover" data-testid="compare-refused">
        <span>{reply.refused === 'tooLarge' ? t('compare.refusedLarge', { name, limit: mb(reply.limit) }) : t('compare.refusedBinary', { name })}</span>
        <span className="dim">{t('compare.useBinary')}</span>
        <button className="btn primary" onClick={onBinary} data-testid="compare-to-binary">
          {t('compare.toBinary')}
        </button>
      </div>
    );
  }
  if (!data) return null;
  const sideHead = (side: FileSide, file: TextFile, idx: 0 | 1) => (
    <div className="cmp-sidehead">
      <span className="name" title={`${side.path}\n${side.title}`}>{side.name}</span>
      <span className="dim">{formatBytes(file.size)}</span>
      <button className="cell btnlike" onClick={(ev) => encMenu(ev.currentTarget, idx, file.encoding)} title={t('editor.encodingTip')} data-testid={`compare-enc-${idx}`}>
        {encodingName(file.encoding)}
      </button>
      <span className="dim">{eolName(file.eol)}</span>
      {file.bad && <span className="warn">{t('compare.badEncoding')}</span>}
      <span className="flex" />
      <button className="icon-btn small" onClick={() => openInEditor(side)} title={t('compare.openInEditor')} aria-label={t('compare.openInEditor')}>
        <Pencil size={12} />
      </button>
    </div>
  );
  return (
    <div className="cmp-text">
      <div className="cmp-tools">
        <span className={`cmp-verdict ${chunks > 0 ? 'diff' : chunks === 0 ? 'same' : ''}`} data-testid="compare-text-verdict">
          {chunks > 0 ? t('compare.diffCount', { count: chunks }) : chunks === 0 ? t('compare.textSame') : t('common.loading')}
        </span>
        <button className="icon-btn" disabled={chunks <= 0} onClick={() => jump(false)} title={t('compare.prev')} aria-label={t('compare.prev')}>
          <ChevronUp size={15} />
        </button>
        <button className="icon-btn" disabled={chunks <= 0} onClick={() => jump(true)} title={t('compare.next')} aria-label={t('compare.next')}>
          <ChevronDown size={15} />
        </button>
        <label className="cmp-check">
          <input type="checkbox" checked={ignoreWs} onChange={(ev) => setIgnoreWs(ev.target.checked)} data-testid="compare-ignore-ws" />
          {t('compare.ignoreWs')}
        </label>
        {data.a.eol !== data.b.eol && <span className="dim">{t('compare.eolDiffers', { a: eolName(data.a.eol), b: eolName(data.b.eol) })}</span>}
      </div>
      <div className="cmp-sideheads">
        {sideHead(req.a, data.a, 0)}
        {sideHead(req.b, data.b, 1)}
      </div>
      <div ref={hostRef} className="cmp-merge" data-testid="compare-merge" />
    </div>
  );
}

// ───────────────────────── binary ─────────────────────────

function HexPane({ data, other, offset }: { data: Uint8Array; other: Uint8Array; offset: number }) {
  const rows = useMemo(() => hexRows(data, other, offset), [data, other, offset]);
  if (!rows.length) return <div className="cmp-hex empty">{t('compare.hexEmpty')}</div>;
  return (
    <div className="cmp-hex">
      {rows.map((r) => (
        <div key={r.offset} className="row">
          <span className="off">{r.offset.toString(16).padStart(8, '0')}</span>
          <span className="bytes">
            {r.bytes.map((v, i) => (
              <span key={i} className={r.diff.has(i) ? 'd' : undefined}>
                {hexByte(v)}
              </span>
            ))}
          </span>
          <span className="ascii">
            {r.bytes.map((v, i) => (
              <span key={i} className={r.diff.has(i) ? 'd' : undefined}>
                {asciiOf(v)}
              </span>
            ))}
          </span>
        </div>
      ))}
    </div>
  );
}

function EdgeView({ title, edge }: { title: string; edge: Edge }) {
  const [open, setOpen] = useState(!edge.same);
  const a = useMemo(() => bytesOf(edge.a), [edge.a]);
  const b = useMemo(() => bytesOf(edge.b), [edge.b]);
  return (
    <div className="cmp-edge">
      <button className="cmp-edgehead" onClick={() => setOpen(!open)} aria-expanded={open}>
        {open ? <ChevronDown size={14} /> : <ChevronUp size={14} style={{ transform: 'rotate(90deg)' }} />}
        <span>{title}</span>
        <span className={edge.same ? 'ok' : 'bad'}>{edge.same ? t('compare.same') : t('compare.differs')}</span>
        {!edge.same && <span className="dim">{t('compare.firstDiffAt', { a: (edge.offA + edge.firstDiff).toString(16), b: (edge.offB + edge.firstDiff).toString(16) })}</span>}
      </button>
      {open && (
        <div className="cmp-hexpair">
          <HexPane data={a} other={b} offset={edge.offA} />
          <HexPane data={b} other={a} offset={edge.offB} />
        </div>
      )}
    </div>
  );
}

function BinaryCompare({ req }: { req: CompareRequest }) {
  const b = getBackend();
  const [reply, setReply] = useState<BinaryReply | null>(null);
  const [error, setError] = useState('');
  const [job, setJob] = useState<string | null>(null);
  const progress = useProgress(job);
  // 지금 기다리는 작업. 다른 비교로 넘어간 뒤에 온 앞 작업의 답은 버린다.
  const jobRef = useRef<string | null>(null);

  const run = useCallback(
    (force: boolean) => {
      const id = newJob();
      jobRef.current = id;
      setJob(id);
      setError('');
      b.invoke<BinaryReply>('compare.binary', [refOf(req.a), refOf(req.b), force, id])
        .then((r) => jobRef.current === id && setReply(r))
        .catch((e) => jobRef.current === id && setError(errorMessage(e)))
        .finally(() => {
          if (jobRef.current !== id) return;
          jobRef.current = null;
          setJob(null);
        });
    },
    [b, req],
  );
  useEffect(() => {
    setReply(null);
    run(false);
    return () => {
      // 다른 비교로 넘어가거나 창의 내용이 바뀌면 돌던 checksum 계산을 멈춘다.
      const id = jobRef.current;
      jobRef.current = null;
      if (id) void b.invoke('compare.cancel', [id]).catch(() => undefined);
    };
  }, [b, run]);

  const copy = (text: string) => void b.invoke('clip.writeText', [text]).catch(toastErr);
  if (job && !reply) return <Working job={job} progress={progress} />;
  if (error && !reply) return <div className="cmp-cover" role="alert" data-testid="compare-error">{error}</div>;
  if (!reply) return null;
  const sizeSame = reply.sizeA === reply.sizeB;
  const sumSame = reply.sumDone && reply.sumA === reply.sumB;
  const mark = (same: boolean) => <td className={same ? 'ok' : 'bad'}>{same ? t('compare.same') : t('compare.differs')}</td>;
  return (
    <div className="cmp-binary" data-testid="compare-binary">
      <div className={`cmp-verdict big ${reply.verdict}`} data-testid="compare-binary-verdict">
        {reply.verdict === 'same' ? t('compare.binarySame') : t('compare.binaryDiff')}
      </div>
      {error && <div className="cmp-banner" role="alert">{error}</div>}
      <table className="cmp-table">
        <thead>
          <tr>
            <th />
            <th title={`${req.a.path}\n${req.a.title}`}>{t('compare.left')} — {req.a.name}</th>
            <th title={`${req.b.path}\n${req.b.title}`}>{t('compare.right')} — {req.b.name}</th>
            <th />
          </tr>
        </thead>
        <tbody>
          <tr>
            <th>{t('compare.size')}</th>
            <td>{reply.sizeA.toLocaleString()} B</td>
            <td>{reply.sizeB.toLocaleString()} B</td>
            {mark(sizeSame)}
          </tr>
          <tr>
            <th>{t('compare.head')}</th>
            <td colSpan={2} className="dim">{t('compare.edgeNote')}</td>
            {mark(reply.head.same)}
          </tr>
          <tr>
            <th>{t('compare.tail')}</th>
            <td colSpan={2} className="dim">{t('compare.edgeNote')}</td>
            {mark(reply.tail.same)}
          </tr>
          <tr>
            <th>SHA-256</th>
            {reply.sumDone ? (
              <>
                <td className="sum" title={t('compare.copySum')} onClick={() => copy(reply.sumA)} data-testid="compare-sum-a">{reply.sumA}</td>
                <td className="sum" title={t('compare.copySum')} onClick={() => copy(reply.sumB)}>{reply.sumB}</td>
                {mark(sumSame)}
              </>
            ) : (
              <>
                <td colSpan={2} className="dim">
                  {job ? progressText(progress) : t('compare.sumSkipped')}
                </td>
                <td>
                  {job ? (
                    <button className="btn small-btn" onClick={() => void b.invoke('compare.cancel', [job]).catch(() => undefined)}>
                      {t('common.cancel')}
                    </button>
                  ) : (
                    <button className="btn small-btn" onClick={() => run(true)} data-testid="compare-sum-run">
                      {t('compare.sumRun')}
                    </button>
                  )}
                </td>
              </>
            )}
          </tr>
        </tbody>
      </table>
      <EdgeView key={`h${reply.head.a.length}${reply.head.same}`} title={t('compare.head')} edge={reply.head} />
      <EdgeView key={`t${reply.tail.a.length}${reply.tail.same}`} title={t('compare.tail')} edge={reply.tail} />
    </div>
  );
}

// ───────────────────────── 폴더 ─────────────────────────

function statusText(row: TreeRow): string {
  switch (row.status) {
    case 'onlyA':
      return t('compare.onlyLeft');
    case 'onlyB':
      return t('compare.onlyRight');
    case 'type':
      return t('compare.typeDiffers');
    case 'skip':
      return t('compare.skipped');
    case 'unread':
      return t('compare.unread');
    case 'diff':
      return t('compare.differs');
    default:
      return row.isDir ? (row.differs ? t('compare.dirDiffers') : t('compare.same')) : t('compare.same');
  }
}

function TreeCompare({ req, onOpen }: { req: CompareRequest; onOpen: (entry: TreeEntry) => void }) {
  const b = getBackend();
  const [reply, setReply] = useState<TreeReply | null>(null);
  const [error, setError] = useState('');
  const [job, setJob] = useState<string | null>(null);
  const [onlyDiff, setOnlyDiff] = useState(true);
  const [picked, setPicked] = useState('');
  const progress = useProgress(job);

  useEffect(() => {
    const id = newJob();
    // 정리된 뒤(다른 비교로 넘어감)에 오는 답 — 취소된 비교의 "취소했습니다" 오류 포함 — 은 버린다.
    let gone = false;
    let done = false;
    setJob(id);
    setReply(null);
    setError('');
    b.invoke<TreeReply>('compare.tree', [refOf(req.a), refOf(req.b), req.mode, id])
      .then((r) => !gone && setReply(r))
      .catch((e) => !gone && setError(errorMessage(e)))
      .finally(() => {
        done = true;
        if (!gone) setJob(null);
      });
    return () => {
      gone = true;
      if (!done) void b.invoke('compare.cancel', [id]).catch(() => undefined);
    };
  }, [b, req]);

  const rows = useMemo(() => treeRows(reply?.entries ?? [], onlyDiff), [reply, onlyDiff]);
  if (job) return <Working job={job} progress={progress} />;
  if (error) return <div className="cmp-cover" role="alert" data-testid="compare-error">{error}</div>;
  if (!reply) return null;
  const unread = reply.unread ?? 0;
  // 읽지 못한 것이 있거나 일부만 비교했으면 "같습니다"라고 하지 않는다.
  const allSame = reply.diff + reply.onlyA + reply.onlyB + unread === 0;
  const summary = t('compare.treeSummary', { diff: reply.diff, onlyA: reply.onlyA, onlyB: reply.onlyB, same: reply.same });
  const canOpen = (r: TreeRow) => !r.isDir && (r.status === 'diff' || r.status === 'same');
  return (
    <div className="cmp-tree" data-testid="compare-tree">
      <div className="cmp-tools">
        <span className={`cmp-verdict ${allSame ? 'same' : 'diff'}`} data-testid="compare-tree-verdict">
          {allSame ? t(reply.truncated ? 'compare.treeSamePart' : 'compare.treeSame') : unread > 0 ? t('compare.treeSummaryUnread', { summary, unread }) : summary}
        </span>
        <label className="cmp-check">
          <input type="checkbox" checked={onlyDiff} onChange={(ev) => setOnlyDiff(ev.target.checked)} data-testid="compare-only-diff" />
          {t('compare.onlyDiff')}
        </label>
        <span className="dim">{t('compare.treeHint')}</span>
      </div>
      {reply.truncated && <div className="cmp-banner" data-testid="compare-truncated">{t('compare.truncated')}</div>}
      <div className="cmp-treehead">
        <span className="name">{t('sftp.colName')}</span>
        <span className="st">{t('compare.status')}</span>
        <span className="size">{t('compare.left')}</span>
        <span className="size">{t('compare.right')}</span>
      </div>
      <div className="cmp-treelist" role="listbox" aria-label={t('compare.treeList')}>
        {rows.length === 0 && <div className="cmp-cover">{t('compare.treeNoRows')}</div>}
        {rows.map((r) => (
          <div
            key={r.path}
            role="option"
            aria-selected={picked === r.path}
            className={`cmp-row st-${r.isDir && r.status === 'same' ? (r.differs ? 'dirdiff' : 'same') : r.status}${picked === r.path ? ' sel' : ''}`}
            title={r.path}
            onClick={() => setPicked(r.path)}
            onDoubleClick={() => canOpen(r) && onOpen(r)}
            data-testid="compare-row"
          >
            <span className="name" style={{ paddingLeft: 8 + r.depth * 16 }}>
              {r.isDir ? <Folder size={13} fill="var(--icon-folder)" color="var(--icon-folder)" /> : <File size={13} color="var(--fg-2)" />}
              <span>{r.name}</span>
            </span>
            <span className="st">
              {statusText(r)}
              {r.by === 'binary' && req.mode === 'text' && r.status !== 'onlyA' && r.status !== 'onlyB' ? ` · ${t('compare.byBinary')}` : ''}
            </span>
            <span className="size">{r.isDir || r.status === 'onlyB' ? '' : formatBytes(r.sizeA)}</span>
            <span className="size">{r.isDir || r.status === 'onlyA' ? '' : formatBytes(r.sizeB)}</span>
          </div>
        ))}
      </div>
    </div>
  );
}

// ───────────────────────── 창 ─────────────────────────

export function CompareScreen({ locked }: { locked: boolean }) {
  const b = getBackend();
  const [stack, setStack] = useState<CompareRequest[]>([]);
  const top = stack[stack.length - 1];
  const base = stack[0];

  // 본창의 요청을 가져온다: 창이 뜰 때 한 번, 그 뒤로는 알림이 올 때마다. 새 요청은 보던 것을 대신한다.
  useEffect(() => {
    const take = () =>
      void b
        .invoke<CompareRequest[]>('compare.take')
        .then((list) => {
          if (list?.length) setStack([list[list.length - 1]]);
        })
        .catch(() => undefined);
    const off = b.on('compare.request', take);
    take();
    return off;
  }, [b]);

  const setMode = (mode: CompareMode) => setStack((s) => (s.length ? [...s.slice(0, -1), { ...s[s.length - 1], mode }] : s));
  const openEntry = (entry: TreeEntry) => {
    if (!top) return;
    const side = (s: FileSide): FileSide => ({ ...s, path: joinRel(s.path, entry.path), name: entry.path.slice(entry.path.lastIndexOf('/') + 1) });
    setStack((s) => [...s, { a: side(top.a), b: side(top.b), mode: entry.by === 'binary' ? 'binary' : top.mode, isDir: false }]);
  };

  const sideLabel = (s: FileSide, label: string) => (
    <div className={`cmp-side${s.env === 'prod' ? ' prod' : ''}`} title={`${s.path}\n${s.title}`}>
      <span className="lbl">{label}</span>
      {/* 좁으면 경로의 앞쪽을 줄인다(글 방향을 뒤집어서) — bdi 가 경로 자체의 글자 순서는 지킨다. */}
      <span className="path">
        <bdi>{s.path}</bdi>
      </span>
      <span className="srv">{s.title}</span>
    </div>
  );

  return (
    <div className="cmp-app" data-testid="compare-app">
      {/* 잠긴 동안에는 경로·서버 이름도 보이지 않는다. */}
      <div className="cmp-head" style={locked ? { visibility: 'hidden' } : undefined} aria-hidden={locked || undefined}>
        {stack.length > 1 && (
          <button className="btn small-btn" onClick={() => setStack((s) => s.slice(0, -1))} data-testid="compare-back">
            <ArrowLeft size={13} /> {t('compare.back')}
          </button>
        )}
        {top && (
          <>
            {sideLabel(top.a, t('compare.left'))}
            <ArrowLeftRight size={15} color="var(--fg-3)" />
            {sideLabel(top.b, t('compare.right'))}
            <div className="cmp-modes" role="group" aria-label={t('compare.mode')}>
              {(['text', 'binary'] as const).map((m) => (
                <button
                  key={m}
                  className={`btn small-btn${top.mode === m ? ' primary' : ''}`}
                  // 폴더 비교는 방식을 바꾸면 다시 훑어야 하므로 여기서 바꾸지 않는다(본창에서 다시 고른다).
                  disabled={top.isDir && top.mode !== m}
                  onClick={() => setMode(m)}
                  data-testid={`compare-mode-${m}`}
                >
                  {m}
                </button>
              ))}
            </div>
          </>
        )}
      </div>
      <div className="cmp-body">
        {locked ? (
          <div className="cmp-cover" data-testid="compare-locked">
            <Lock size={20} />
            <span>{t('compare.locked')}</span>
          </div>
        ) : !top ? (
          <div className="cmp-cover">{t('compare.empty')}</div>
        ) : null}
        {/* 폴더 비교는 그 위에 파일 비교가 쌓여도, 잠겨도 그대로 둔다(감추기만) — 돌아오거나 풀렸을 때 다시 훑지 않는다. */}
        {base?.isDir && (
          <div className="cmp-layer" hidden={locked || top !== base}>
            <TreeCompare key={`${pairKey(base)}|${base.mode}`} req={base} onOpen={openEntry} />
          </div>
        )}
        {top && !top.isDir && (
          <div className="cmp-layer" hidden={locked}>
            {top.mode === 'text' ? <TextCompare key={pairKey(top)} req={top} onBinary={() => setMode('binary')} /> : <BinaryCompare key={pairKey(top)} req={top} />}
          </div>
        )}
      </div>
    </div>
  );
}

/** 비교 창 앱: 백엔드·언어·테마를 맞춘 뒤 본문을 그린다. */
export function CompareApp() {
  const { ready, locked } = useAuxWindow();
  if (!ready) return null;
  return (
    <>
      <CompareScreen locked={locked} />
      {/* 잠긴 동안에는 대화상자·메뉴·알림을 그리지 않는다(파일 이름·경로가 보이지 않게, auxWindow.dismissOverlays) */}
      {!locked && <DialogHost />}
      {!locked && <ContextMenuHost />}
      {!locked && <Toasts />}
    </>
  );
}

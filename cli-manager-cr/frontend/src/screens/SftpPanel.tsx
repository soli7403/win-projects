// SFTP 탭: 포커스 세션 대상, 상태 안내, 도구 막대, 목록, 끌어 놓기, 전송 목록.
// 근거: spec/ui/sftp-snippets.md §2.1~§2.6, spec/protocols.md §3.
import { useEffect, useMemo, useRef, useState, type DragEvent } from 'react';
import { AlertCircle, ArrowDown, ArrowUp, ArrowUpFromLine, Ban, Check, CircleAlert, FolderPlus, FolderTree, GitCompareArrows, House, RefreshCw, SquareTerminal, Upload, X } from 'lucide-react';
import { useWorkspace, type SessionEntry } from '../state/workspace';
import { findPane } from '../lib/layout';
import { formatBytes, transferPercent } from '../lib/sftpPath';
import { DEFAULT_SORT, nextSort, sortEntries, type SortKey, type SortState } from '../lib/sftpSort';
import { useCopyJobs } from '../state/copyJobs';
import { lastDir, isFileDrag, startFileDrag, dropFiles, shellDir } from './fileDrag';
import { isActiveTransfer, useTransfers, type TransferInfo } from '../state/transfers';
import { SftpList } from './SftpList';
import * as ops from './sftpOps';
import type { Entry } from './sftpOps';
import { errorMessage } from '../ipc/backend';
import { useUi } from '../state/ui';
import { liveMark, useCompareMark } from '../state/compareMark';
// 이 파일은 t 를 전송 항목 변수 이름으로 쓰므로 번역 함수는 tr 로 가져온다(D75).
import { t as tr } from '../i18n';

/** 세션별 마지막으로 본 경로(세션마다 기억, fileDrag.lastDir). 패널을 닫아도 유지된다. */
const lastPath = lastDir;
// 목록 정렬은 앱을 켜 둔 동안 모든 패널·폴더 이동에 이어진다 (sftp-snippets.md §2.3).
let lastSort: SortState = DEFAULT_SORT;

/** 그룹(없으면 포커스 그룹)의 선택 탭에서 포커스된 칸의 세션 id(없으면 null). */
function useFocusedSid(group?: 0 | 1): string | null {
  return useWorkspace((s) => {
    const tid = group === undefined ? s.activeTabId : s.activeByGroup[group];
    const t = s.tabs.find((x) => x.id === tid);
    return t?.focusedPane ? findPane(t.root, t.focusedPane)?.sessionId ?? null : null;
  });
}

interface State {
  path: string;
  /** 상위 폴더(루트면 path 와 같음)·구분자·이 PC 여부 */
  parent: string;
  sep: string;
  local: boolean;
  home: string;
  entries: Entry[];
  loading: boolean;
  error: string | null;
  selected: Set<string>;
  anchor: number | null;
}

const EMPTY: State = { path: '', parent: '', sep: '/', local: false, home: '', entries: [], loading: false, error: null, selected: new Set(), anchor: null };

/** onClose 를 주면 제목 줄 오른쪽 끝에 닫기(X)를 둔다 (SFTP 도크). */
export function SftpPanel({ group, onClose }: { group?: 0 | 1; onClose?: () => void } = {}) {
  const sid = useFocusedSid(group);
  const entry: SessionEntry | undefined = useWorkspace((s) => (sid ? s.sessions[sid] : undefined));
  // 비교 대상으로 지정한 것 (compare.md §2): 어느 패널에서 지정했든 열려 있는 모든 패널 아래에 보인다.
  const mark = liveMark(useCompareMark((s) => s.mark), useWorkspace((s) => s.sessions));
  const markTitle = useWorkspace((s) => (mark ? (s.sessions[mark.sessionId]?.info.title ?? '') : ''));
  const info = entry?.info;
  // SSH 는 SFTP, 로컬 터미널은 이 PC 파일시스템 (file-panel.md §1).
  const isLocal = info?.protocol === 'local';
  const sftpOk = !!info && ((info.canSftp && info.protocol === 'ssh') || isLocal);
  const connected = !!info && info.state === 'connected';
  const ready = !!sid && sftpOk && connected;

  const [st, setSt] = useState<State>(EMPTY);
  const [sort, setSort] = useState<SortState>(lastSort);
  const sortRef = useRef(sort);
  sortRef.current = sort;
  // 머리 줄 클릭: 정렬을 바꾸고 지금 목록을 다시 줄 세운다. 선택은 유지하고 Shift 범위의 기준 행만 푼다.
  const onSort = (key: SortKey) => {
    const next = nextSort(sortRef.current, key);
    lastSort = next;
    sortRef.current = next;
    setSort(next);
    setSt((x) => ({ ...x, entries: sortEntries(x.entries, next), anchor: null }));
  };
  const [pathDraft, setPathDraft] = useState('');
  /** 끌어 놓기 중인 대상 폴더와 종류(패널 항목 끌기면 file) */
  const [drop, setDrop] = useState<{ dir: string; file: boolean } | null>(null);
  const reqSeq = useRef(0);
  /** 패널을 막 열었는지(이 컴포넌트가 새로 그려진 뒤 첫 목록) — 그때는 셸의 현재 폴더로 연다 (D218). */
  const freshOpen = useRef(true);
  const stRef = useRef(st);
  stRef.current = st;

  const load = async (target: string | null, sidOverride?: string) => {
    const s = sidOverride ?? sid;
    if (!s) return;
    const seq = ++reqSeq.current;
    setSt((x) => ({ ...x, loading: true, error: null }));
    try {
      // 빈 경로는 백엔드가 시작 폴더(로컬 터미널의 시작 폴더, 서버는 홈)로 연다.
      let listing: Awaited<ReturnType<typeof ops.sftpList>>;
      if (target !== null) {
        listing = await ops.sftpList(s, target);
      } else {
        // 처음 폴더(file-panel.md §1, D218): 패널을 막 열었거나 이 세션을 본 적이 없으면 셸의 현재 폴더,
        // 그 밖(열린 채 다른 세션에서 돌아옴·다시 연결됨)에는 마지막으로 본 폴더. 모르면 마지막 폴더 → 시작 폴더.
        const last = lastPath.get(s) ?? '';
        const cwd = freshOpen.current || !last ? await shellDir(s) : '';
        if (seq !== reqSeq.current) return;
        // 셸의 폴더를 못 열면(읽기 권한 없음 등) 전 규칙으로 연다.
        const viaCwd = cwd && cwd !== last ? await ops.sftpList(s, cwd).catch(() => null) : null;
        listing = viaCwd ?? (await ops.sftpList(s, last));
      }
      if (seq !== reqSeq.current) return;
      // 첫 목록이 뜬 뒤에야 "막 열었음"을 내린다(버려진 요청이 내리면 다음 요청이 마지막 폴더로 열린다).
      freshOpen.current = false;
      lastPath.set(s, listing.path);
      setPathDraft(listing.path);
      setSt({
        path: listing.path, parent: listing.parent ?? listing.path, sep: listing.sep ?? '/', local: !!listing.local, home: '',
        entries: sortEntries(listing.entries, sortRef.current), loading: false, error: null, selected: new Set(), anchor: null,
      });
    } catch (e) {
      if (seq !== reqSeq.current) return;
      setSt((x) => ({ ...x, loading: false, error: errorMessage(e) }));
    }
  };

  // 포커스 세션이 바뀌거나 연결 상태가 바뀌면 그 세션 기준으로 다시 연다.
  useEffect(() => {
    setSt(EMPTY);
    setPathDraft('');
    reqSeq.current++;
    if (ready) void load(null);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [sid, ready]);

  // 업로드가 끝나고 그 원격 경로가 현재 폴더 아래이면 자동 새로고침(spec §2.2).
  const seenDone = useRef<Set<string> | null>(null);
  const transfers = useTransfers((s) => s.items);
  useEffect(() => {
    if (!sid) return;
    if (seenDone.current === null) {
      seenDone.current = new Set(transfers.filter((t) => t.state === 'done').map((t) => t.id));
      return;
    }
    for (const t of transfers) {
      if (t.state !== 'done' || seenDone.current.has(t.id)) continue;
      seenDone.current.add(t.id);
      const cur = stRef.current;
      const prefix = cur.path.endsWith(cur.sep) ? cur.path : cur.path + cur.sep;
      if (t.direction === 'upload' && t.sessionId === sid && t.remotePath.startsWith(prefix) && !t.remotePath.slice(prefix.length).includes(cur.sep)) {
        void load(cur.path);
      }
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [transfers, sid]);

  // 이 세션으로 들어오는 복사 작업이 끝나고 대상이 현재 폴더(또는 그 아래)면 새로고침 (file-panel.md §3).
  const jobs = useCopyJobs((s) => s.items);
  const seenJobs = useRef<Set<string> | null>(null);
  useEffect(() => {
    if (!sid) return;
    if (seenJobs.current === null) {
      seenJobs.current = new Set(jobs.filter((j) => j.state === 'done').map((j) => j.id));
      return;
    }
    for (const j of jobs) {
      if (j.state !== 'done' || seenJobs.current.has(j.id)) continue;
      seenJobs.current.add(j.id);
      const cur = stRef.current;
      const prefix = cur.path.endsWith(cur.sep) ? cur.path : cur.path + cur.sep;
      if (j.dstSession === sid && (j.dstDir === cur.path || j.dstDir.startsWith(prefix))) void load(cur.path);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [jobs, sid]);

  const refresh = () => void load(stRef.current.path || null);

  // 선택 규칙: 클릭=단일, Ctrl=추가/해제, Shift=앵커부터 범위(Ctrl 과 함께면 기존 선택에 추가).
  const onSelect = (index: number, mods: { ctrl: boolean; shift: boolean }) => {
    setSt((x) => {
      const paths = x.entries.map((e) => e.path);
      const target = paths[index];
      if (mods.shift && x.anchor !== null) {
        const [a, b] = [Math.min(x.anchor, index), Math.max(x.anchor, index)];
        const range = paths.slice(a, b + 1);
        const next = mods.ctrl ? new Set([...x.selected, ...range]) : new Set(range);
        return { ...x, selected: next };
      }
      if (mods.ctrl) {
        const next = new Set(x.selected);
        if (next.has(target)) next.delete(target);
        else next.add(target);
        return { ...x, selected: next, anchor: index };
      }
      return { ...x, selected: new Set([target]), anchor: index };
    });
  };

  const setSelection = (paths: string[]) => setSt((x) => ({ ...x, selected: new Set(paths) }));
  const selectAll = () => setSt((x) => ({ ...x, selected: new Set(x.entries.map((e) => e.path)) }));

  // 대상 규칙: 우클릭한 행이 선택에 속하면 선택 전체, 아니면 그 행만.
  const targetsOf = (e: Entry): Entry[] => {
    const cur = stRef.current;
    if (cur.selected.has(e.path)) return cur.entries.filter((x) => cur.selected.has(x.path));
    return [e];
  };

  const openEntry = (e: Entry) => {
    if (!sid) return;
    if (e.isDir) void load(e.path);
    else useUi.getState().openPreview(sid, e.path);
  };

  const navigate = (p: string) => void load(p);

  const onNewFolder = async () => {
    if (!sid) return;
    if (await ops.makeFolder(sid, st.path, st.sep)) refresh();
  };
  const onUpload = async () => {
    if (!sid) return;
    if (await ops.uploadViaPicker(sid, st.path)) refresh();
  };
  const onCd = () => {
    if (st.path) ops.cdTerminal(st.path, st.sep);
  };

  // 끌어 놓기 (file-panel.md §2): 패널 항목은 복사 작업, OS 파일은 업로드(로컬이면 복사).
  // dir 은 대상 폴더(폴더 행은 그 폴더, 파일 행·빈 곳은 현재 폴더). 브라우저에서 파일 경로를 얻을 수 없으면 아무 일도 없다(spec §2.3).
  const onDragOver = (e: DragEvent, dir: string) => {
    const file = isFileDrag(e);
    if (!ready || (!file && !Array.from(e.dataTransfer.types).includes('Files'))) return;
    e.preventDefault();
    e.stopPropagation();
    e.dataTransfer.dropEffect = 'copy';
    if (drop?.dir !== dir || drop.file !== file) setDrop({ dir, file });
  };
  const onDrop = async (e: DragEvent, dir: string) => {
    e.preventDefault();
    e.stopPropagation();
    setDrop(null);
    if (!ready || !sid) return;
    if (isFileDrag(e)) {
      void dropFiles(sid, dir);
      return;
    }
    const paths = Array.from(e.dataTransfer.files)
      .map((f) => (f as File & { path?: string }).path)
      .filter((p): p is string => !!p);
    if (await ops.uploadLocal(sid, dir, paths)) refresh();
  };
  const onRowDragStart = (e: DragEvent, entry: Entry) => {
    if (!sid) return;
    const items = targetsOf(entry);
    if (!stRef.current.selected.has(entry.path)) setSelection([entry.path]);
    startFileDrag(e, { sessionId: sid, dir: stRef.current.path, paths: items.map((x) => x.path) });
  };

  const transferList = useMemo<TransferInfo[]>(
    () => transfers.filter((t) => t.sessionId === sid).slice(0, 30),
    [transfers, sid],
  );

  let status: { text: string; sub?: string } | null = null;
  if (!sid) status = { text: tr('sftp.selectSession') };
  // 칸이 가리키는 세션이 막 닫혀(또는 아직 등록 전이라) 목록에 없을 때 — info 를 읽으면 화면 전체가 오류로 바뀐다.
  else if (!info) status = { text: tr('sftp.waitConnect') };
  else if (!sftpOk) status = { text: tr('sftp.unsupported'), sub: tr('sftp.protoSession', { proto: info.protocol.toUpperCase() }) };
  else if (!connected) status = { text: tr('sftp.waitConnect') };

  return (
    <div className="rpanel-sftp" style={{ display: 'flex', flexDirection: 'column', flex: 1, minHeight: 0 }}>
      {/* 제목 줄: 제목 · 새로고침 · 새 폴더 · 업로드 · cd · 닫기 (sftp-snippets.md §1·§2.2) */}
      <div className="rpanel-tabs">
        <span className="rpanel-tab on"><FolderTree size={14} />{isLocal ? tr('sftp.filesTab') : 'SFTP'}</span>
        <span className="spacer" />
        <button className="icon-btn small" title={tr('sftp.refresh')} aria-label={tr('sftp.refresh')} disabled={!ready} onClick={refresh}>
          <RefreshCw size={14} className={st.loading ? 'spin' : undefined} />
        </button>
        <button className="icon-btn small" title={tr('quick.newFolder')} aria-label={tr('quick.newFolder')} disabled={!ready} onClick={() => void onNewFolder()}>
          <FolderPlus size={14} />
        </button>
        <button className="icon-btn small" title={isLocal ? tr('sftp.importLocal') : tr('sftp.upload')} aria-label={tr('sftp.upload')} disabled={!ready} onClick={() => void onUpload()}>
          <Upload size={14} />
        </button>
        <button className="icon-btn small" title={tr('sftp.cdHere')} aria-label={tr('sftp.cdHere')} disabled={!ready} onClick={onCd}>
          <SquareTerminal size={14} />
        </button>
        {onClose && (
          <button className="icon-btn small" aria-label={tr('common.close')} title={tr('common.close')} onClick={onClose}>
            <X size={14} />
          </button>
        )}
      </div>
      {/* 경로 줄: 상위 폴더 · 홈 · 경로 입력 */}
      <div className="sftp-tools">
        <button className="icon-btn small" title={tr('sftp.parent')} aria-label={tr('sftp.parent')} disabled={!ready || st.parent === st.path} onClick={() => navigate(st.parent)}>
          <ArrowUp size={14} />
        </button>
        <button className="icon-btn small" title={tr('sftp.home')} aria-label={tr('sftp.home')} disabled={!ready} onClick={() => navigate('~')}>
          <House size={14} />
        </button>
        <input
          className="input mono sftp-path"
          aria-label={tr('sftp.path')}
          spellCheck={false}
          value={pathDraft}
          disabled={!ready}
          onChange={(e) => setPathDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter') {
              e.preventDefault();
              navigate(pathDraft.trim() || '~');
            }
          }}
        />
      </div>

      {status && (
        <div className="sftp-status">
          <div>{status.text}</div>
          {status.sub && <div className="faint">{status.sub}</div>}
        </div>
      )}

      {ready && st.error && (
        <div className="sftp-error" role="alert">
          <CircleAlert size={14} />
          <span>{st.error}</span>
        </div>
      )}

      {ready && (
        <div
          style={{ position: 'relative', flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column' }}
          onDragOver={(e) => onDragOver(e, st.path)}
          onDragLeave={(e) => {
            if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setDrop(null);
          }}
          onDrop={(e) => void onDrop(e, st.path)}
        >
          {sid && (
            <SftpList
              sid={sid}
              path={st.path}
              entries={st.entries}
              sort={sort}
              onSort={onSort}
              selected={st.selected}
              onSelect={onSelect}
              onSelectAll={selectAll}
              onRefresh={refresh}
              onOpen={openEntry}
              onNavigate={navigate}
              onError={() => undefined}
              targetsOf={targetsOf}
              setSelection={setSelection}
              parent={st.parent}
              sep={st.sep}
              local={st.local}
              dropDir={drop?.dir ?? null}
              onRowDragStart={onRowDragStart}
              onDirDragOver={onDragOver}
              onDirDrop={(e, dir) => void onDrop(e, dir)}
            />
          )}
          {drop && (
            <div className="sftp-drop">{drop.file || st.local ? tr('sftp.dropCopy', { dir: drop.dir }) : tr('sftp.dropUpload', { dir: drop.dir })}</div>
          )}
        </div>
      )}

      {mark && (
        <div className="sftp-cmpmark" data-testid="compare-mark" title={mark.path}>
          <GitCompareArrows size={13} />
          <span className="txt">{tr('compare.markLine', { name: mark.name, server: markTitle })}</span>
          <button className="icon-btn small" title={tr('compare.unmark')} aria-label={tr('compare.unmark')} onClick={() => useCompareMark.getState().setMark(null)}>
            <X size={12} />
          </button>
        </div>
      )}
      {sid && transferList.length > 0 && <TransferBox items={transferList} />}
    </div>
  );
}

function TransferBox({ items }: { items: TransferInfo[] }) {
  const clear = useTransfers((s) => s.clearFinished);
  return (
    <div className="transfers">
      <div className="transfers-head">
        <span>{tr('sftp.transfers')}</span>
        <span className="spacer" />
        <button className="btn link small-btn" onClick={clear}>{tr('sftp.clearList')}</button>
      </div>
      <div className="transfers-list">
        {items.map((t) => {
          const pct = transferPercent(t.bytes, t.total, t.state);
          const done = t.state === 'done';
          const error = t.state === 'error';
          const canceled = t.state === 'canceled';
          const active = isActiveTransfer(t);
          return (
            <div key={t.id} className="tr-row" title={error ? t.error : t.remotePath}>
              <div className="tr-line">
                {t.direction === 'upload' ? <ArrowUpFromLine size={13} /> : <ArrowDown size={13} />}
                <span className="name">{t.name}</span>
                {done && <Check size={13} color="var(--ok)" aria-label={tr('cj.doneAria')} />}
                {error && <AlertCircle size={13} color="var(--danger)" aria-label={tr('common.error')} />}
                {canceled && <span className="pct"><Ban size={12} aria-hidden /> {tr('cj.canceled')}</span>}
                {active && <span className="pct">{t.phase === 'verify' ? tr('sftp.verifying') : `${pct}%`}</span>}
                <span className="size">{formatBytes(t.total)}</span>
                {active && (
                  <button className="btn small-btn tr-cancel" title={tr('common.cancel')} onClick={() => ops.cancelTransfer(t.id)}>
                    {tr('common.cancel')}
                  </button>
                )}
              </div>
              <div className={`tr-bar${done ? ' done' : error ? ' error' : ''}`}>
                <div style={{ width: `${done ? 100 : error ? 100 : canceled ? 0 : pct}%` }} />
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}

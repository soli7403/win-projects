// 편집 창 (별도 Wails v3 창, `?view=editor`). 근거: spec/behavior/editor.md, spec/ui/editor.md.
// 위에서 아래로: 파일 탭 줄 → 도구 줄(저장·다른 이름으로·찾기·줄 이동·줄바꿈) → 안내 띠 → 편집 칸(CodeMirror 6) → 상태 줄(경로·줄/칸·언어·인코딩·줄 끝).
// 편집 칸은 하나이고 탭마다 편집 상태(EditorState)를 따로 들고 있다가 탭을 바꿀 때 갈아 끼운다(실행 취소 기록이 탭마다 남는다).
import { useCallback, useEffect, useRef, useState } from 'react';
import { ArrowDownToLine, FileText, Lock, Save, SaveAll, Search, WrapText, X } from 'lucide-react';
import { Compartment, EditorState, Prec, type Extension, type Text, type TransactionSpec } from '@codemirror/state';
import { EditorView, keymap, type ViewUpdate } from '@codemirror/view';
import { gotoLine, openSearchPanel } from '@codemirror/search';
import { getBackend, errorMessage } from '../ipc/backend';
import { t } from '../i18n';
import { useApp } from '../state/app';
import { useUi, type MenuItem } from '../state/ui';
import { ContextMenuHost } from '../ui/ContextMenu';
import { DialogHost } from '../ui/DialogHost';
import { Toasts } from '../ui/Toasts';
import { useAuxWindow } from '../lib/auxWindow';
import { cmBase } from '../lib/cmSetup';
import { FILE_LANGS, PLAIN, baseName, detectLang, langById } from '../lib/fileLang';
import { FILE_ENCODINGS, encodingName, eolName } from '../lib/encodingNames';
import '../styles/editor.css';

/** 백엔드가 주는 한쪽 정보(channels_files.go 의 fileSide). */
export interface FileSide {
  sessionId: string;
  path: string;
  name: string;
  title: string;
  local: boolean;
  env?: string;
}

interface TextFile {
  text: string;
  encoding: string;
  eol: string;
  bad: boolean;
  /** 줄 끝이 섞여 있었다(CRLF·LF, 혼자 있는 CR) — 저장하면 eol 하나로 통일된다. */
  mixedEol?: boolean;
  /** 읽은 바이트의 SHA-256 — 저장할 때 돌려보내 "연 뒤에 바뀌었는지"를 내용으로 본다. */
  sum?: string;
  mtime: number;
  size: number;
  readOnly: boolean;
}

interface SaveResult {
  ok: boolean;
  conflict?: 'changed' | 'exists' | 'encoding' | 'canceled';
  line?: number;
  char?: string;
  mtime?: number;
  size?: number;
  sum?: string;
  path?: string;
}

interface Tab {
  id: number;
  side: FileSide;
  encoding: string;
  eol: string;
  langId: string;
  bad: boolean;
  mixedEol: boolean;
  readOnly: boolean;
  mtime: number;
  size: number;
  sum: string;
  /** 글이 저장된 것과 다르다. 저장할 것이 있는지는 tabDirty(인코딩·줄 끝을 바꾼 것 포함)로 본다. */
  dirty: boolean;
  /** 파일에 저장돼 있는 인코딩·줄 끝 — 탭의 값이 이와 다르면 저장할 것이 있다. */
  savedEncoding: string;
  savedEol: string;
  loading: boolean;
  error?: string;
  /** 운영 서버의 파일을 저장해도 되는지 이미 물었다. */
  prodAsked: boolean;
}

let tabSeq = 0;

const toast = (kind: 'ok' | 'error' | 'info', text: string) => useApp.getState().pushToast({ kind, text });

/** 저장할 것이 있는지: 글을 고쳤거나, 저장 인코딩·줄 끝을 바꿨다. */
export function tabDirty(x: Pick<Tab, 'dirty' | 'encoding' | 'eol' | 'savedEncoding' | 'savedEol'>): boolean {
  return x.dirty || x.encoding !== x.savedEncoding || x.eol !== x.savedEol;
}

/** 같은 파일인지(세션·경로). */
function sameFile(a: FileSide, b: FileSide): boolean {
  return a.sessionId === b.sessionId && a.path === b.path;
}

/** 버튼 아래(또는 위)에 메뉴를 연다. */
function menuAt(el: HTMLElement, items: MenuItem[], above = false): void {
  const r = el.getBoundingClientRect();
  useUi.getState().openMenu(r.left, above ? r.top - 8 - items.length * 28 : r.bottom + 4, items);
}

export function EditorScreen({ locked }: { locked: boolean }) {
  const b = getBackend();
  const [tabs, setTabs] = useState<Tab[]>([]);
  const [activeId, setActiveId] = useState<number | null>(null);
  const [wrap, setWrap] = useState(false);
  const [cursor, setCursor] = useState({ line: 1, col: 1 });
  const [encodings, setEncodings] = useState<string[]>(FILE_ENCODINGS);
  const hostRef = useRef<HTMLDivElement>(null);
  const viewRef = useRef<EditorView | null>(null);
  const states = useRef(new Map<number, EditorState>());
  const savedDocs = useRef(new Map<number, Text>());
  const tabsRef = useRef(tabs);
  tabsRef.current = tabs;
  const activeRef = useRef(activeId);
  activeRef.current = activeId;
  const wrapRef = useRef(wrap);
  wrapRef.current = wrap;
  const lockedRef = useRef(locked);
  lockedRef.current = locked;
  // 저장을 보내고 답을 기다리는 탭 — 그 사이의 저장은 무시한다(내 저장끼리 "다른 곳에서 바뀜"으로 부딪치지 않게).
  const saving = useRef(new Set<number>());
  // 탭마다 읽기 요청의 순번 — 늦게 온 앞 요청의 답이 나중 것을 덮지 않게 한다.
  const loadSeq = useRef(new Map<number, number>());
  const langComp = useRef(new Compartment()).current;
  const wrapComp = useRef(new Compartment()).current;
  // 잠긴 동안 글 칸을 읽기 전용으로 — 가려 두기만 하면 포커스가 남은 칸에 보이지 않는 입력이 들어갈 수 있다 (red team 재확인 2026-12-09).
  const lockComp = useRef(new Compartment()).current;
  const lockExt = (on: boolean): Extension => (on ? Prec.highest([EditorView.editable.of(false), EditorState.readOnly.of(true)]) : []);
  // 편집 상태 안의 단축키는 만들 때의 함수를 붙잡으므로, 늘 최신 동작을 부르게 ref 를 거친다.
  const acts = useRef({ save: (_id: number) => {}, saveAs: (_id: number) => {} });

  const patchTab = useCallback((id: number, patch: Partial<Tab>) => {
    setTabs((ts) => ts.map((x) => (x.id === id ? { ...x, ...patch } : x)));
  }, []);
  const tabOf = (id: number | null) => tabsRef.current.find((x) => x.id === id);
  const active = tabs.find((x) => x.id === activeId);

  // ── 편집 칸 ──
  useEffect(() => {
    if (!hostRef.current) return;
    const view = new EditorView({ parent: hostRef.current, state: EditorState.create({ extensions: [cmBase({ editable: false })] }) });
    viewRef.current = view;
    return () => {
      view.destroy();
      viewRef.current = null;
    };
  }, []);

  /** 그 탭의 편집 상태를 편집 칸에 끼운다(활성 탭일 때만). */
  const show = useCallback((id: number | null) => {
    const view = viewRef.current;
    if (!view || activeRef.current !== id || id === null) return;
    const st = states.current.get(id);
    if (!st || view.state === st) return;
    view.setState(st);
    const head = st.selection.main.head;
    const line = st.doc.lineAt(head);
    setCursor({ line: line.number, col: head - line.from + 1 });
    if (!lockedRef.current) view.focus();
  }, []);

  useEffect(() => {
    show(activeId);
  }, [activeId, show]);

  /** 그 탭의 편집 상태에 변경을 적용한다(보이는 탭이면 편집 칸을 거쳐, 아니면 들고 있는 상태에). */
  const applyToTab = useCallback((id: number, spec: TransactionSpec) => {
    const st = states.current.get(id);
    if (!st) return;
    const view = viewRef.current;
    if (view && view.state === st) view.dispatch(spec);
    else states.current.set(id, st.update(spec).state);
  }, []);

  const onUpdate = useCallback(
    (id: number, u: ViewUpdate) => {
      states.current.set(id, u.state);
      if (u.docChanged) {
        const saved = savedDocs.current.get(id);
        // 길이가 같을 때만 내용을 견준다(실행 취소로 저장된 내용에 돌아온 경우) — 글자를 칠 때마다 큰 문서를 훑지 않는다.
        const dirty = !(saved && saved.length === u.state.doc.length && saved.eq(u.state.doc));
        // 마지막으로 그린 값(tabsRef)이 아니라 걸려 있는 갱신까지 반영한 값과 견준다 — 저장 답(dirty=false)이
        // 그려지기 전에 친 글자가 "이미 고침"으로 보고 지나가 표시 없이 남지 않게 (red team 재확인 2026-12-09).
        setTabs((ts) => (ts.some((x) => x.id === id && x.dirty !== dirty) ? ts.map((x) => (x.id === id ? { ...x, dirty } : x)) : ts));
      }
      if ((u.docChanged || u.selectionSet) && activeRef.current === id) {
        const head = u.state.selection.main.head;
        const line = u.state.doc.lineAt(head);
        setCursor({ line: line.number, col: head - line.from + 1 });
      }
    },
    [],
  );

  const makeState = useCallback(
    (id: number, text: string): EditorState =>
      EditorState.create({
        doc: text,
        extensions: [
          Prec.high(
            keymap.of([
              { key: 'Mod-s', run: () => (acts.current.save(id), true) },
              { key: 'Mod-Shift-s', run: () => (acts.current.saveAs(id), true) },
              { key: 'Mod-g', run: gotoLine },
              { key: 'Mod-h', run: openSearchPanel },
            ]),
          ),
          cmBase({ editable: true }),
          langComp.of([]),
          wrapComp.of(wrapRef.current ? EditorView.lineWrapping : []),
          lockComp.of(lockExt(lockedRef.current)),
          EditorView.updateListener.of((u) => onUpdate(id, u)),
        ],
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [langComp, wrapComp, onUpdate],
  );

  /** 언어의 색 묶음을 불러와 그 탭에 적용한다. */
  const setLang = useCallback(
    (id: number, langId: string) => {
      patchTab(id, { langId });
      void langById(langId)
        .load()
        .then((ext: Extension) => applyToTab(id, { effects: langComp.reconfigure(ext) }))
        .catch(() => undefined);
    },
    [applyToTab, langComp, patchTab],
  );

  /** 파일을 읽어 그 탭에 넣는다. encoding 이 비면 백엔드가 판정한다. */
  const loadInto = useCallback(
    async (id: number, side: FileSide, encoding: string, keepLang?: string) => {
      const seq = (loadSeq.current.get(id) ?? 0) + 1;
      loadSeq.current.set(id, seq);
      const stale = () => loadSeq.current.get(id) !== seq;
      patchTab(id, { loading: true, error: undefined });
      try {
        const r = await b.invoke<{ side: FileSide; file: TextFile }>('edit.open', [{ sessionId: side.sessionId, path: side.path }, encoding]);
        if (stale()) return;
        const st = makeState(id, r.file.text);
        states.current.set(id, st);
        savedDocs.current.set(id, st.doc);
        patchTab(id, {
          side: r.side,
          encoding: r.file.encoding,
          eol: r.file.eol,
          bad: r.file.bad,
          mixedEol: !!r.file.mixedEol,
          readOnly: r.file.readOnly,
          mtime: r.file.mtime,
          size: r.file.size,
          sum: r.file.sum ?? '',
          dirty: false,
          savedEncoding: r.file.encoding,
          savedEol: r.file.eol,
          loading: false,
        });
        show(id);
        setLang(id, keepLang ?? detectLang(side.path, st.doc.line(1).text).id);
      } catch (e) {
        if (!stale()) patchTab(id, { loading: false, error: errorMessage(e) });
      }
    },
    [b, makeState, patchTab, setLang, show],
  );

  const openFile = useCallback(
    (side: FileSide) => {
      const have = tabsRef.current.find((x) => sameFile(x.side, side));
      if (have) {
        setActiveId(have.id);
        return;
      }
      const id = ++tabSeq;
      const tab: Tab = { id, side, encoding: '', eol: 'lf', langId: PLAIN.id, bad: false, mixedEol: false, readOnly: false, mtime: 0, size: 0, sum: '', dirty: false, savedEncoding: '', savedEol: 'lf', loading: true, prodAsked: false };
      tabsRef.current = [...tabsRef.current, tab];
      setTabs((ts) => [...ts, tab]);
      setActiveId(id);
      activeRef.current = id;
      void loadInto(id, side, '');
    },
    [loadInto],
  );

  // 본창의 요청(파일 패널 "편집")을 가져온다: 창이 뜰 때 한 번, 그 뒤로는 알림이 올 때마다.
  useEffect(() => {
    const take = () =>
      void b
        .invoke<FileSide[]>('editor.take')
        .then((list) => (list ?? []).forEach(openFile))
        .catch(() => undefined);
    const off = b.on('editor.request', take);
    take();
    void b
      .invoke<{ encodings: string[] }>('edit.encodings')
      .then((r) => r?.encodings?.length && setEncodings(r.encodings))
      .catch(() => undefined);
    return off;
  }, [b, openFile]);

  // 저장하지 않은 파일 수를 백엔드에 알린다(창을 닫을 때 묻는 데 쓴다).
  const dirtyCount = tabs.filter(tabDirty).length;
  useEffect(() => {
    void b.invoke('editor.dirty', [dirtyCount]).catch(() => undefined);
  }, [b, dirtyCount]);

  // ── 저장 ──
  // 잠기면 모든 탭의 글 칸을 읽기 전용으로 바꾸고 포커스를 뺀다. 풀리면 되돌린다.
  useEffect(() => {
    for (const x of tabsRef.current) applyToTab(x.id, { effects: lockComp.reconfigure(lockExt(locked)) });
    if (locked) viewRef.current?.contentDOM.blur();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [locked]);

  // 잠겼다 풀리면, 잠긴 동안 읽지 못한 탭을 다시 읽는다.
  useEffect(() => {
    if (locked) return;
    for (const x of tabsRef.current) if (x.error && !x.loading) void loadInto(x.id, x.side, '', x.langId);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [locked]);

  /**
   * 저장이 끝났다: "저장된 글"은 **보낸 글**(sent)이다. 답을 기다리는 사이에 친 글은 저장되지 않았으므로
   * 지금 글과 다시 견줘 고침 표시를 정한다 (red team 2026-12-09 — 지금 글을 저장된 것으로 치면 묻지 않고 사라진다).
   */
  const markSaved = (id: number, r: SaveResult, sent: { doc: Text; encoding: string; eol: string }, patch: Partial<Tab> = {}) => {
    savedDocs.current.set(id, sent.doc);
    const now = states.current.get(id)?.doc;
    const dirty = !!now && !(now.length === sent.doc.length && now.eq(sent.doc));
    patchTab(id, { dirty, mtime: r.mtime ?? 0, size: r.size ?? 0, sum: r.sum ?? '', bad: false, mixedEol: false, savedEncoding: sent.encoding, savedEol: sent.eol, ...patch });
  };

  /** 운영 서버의 파일이면 그 탭에서 처음 쓸 때 한 번 확인한다. */
  const confirmProd = async (id: number, tab: Tab): Promise<boolean> => {
    if (tab.side.env !== 'prod' || tab.prodAsked) return true;
    const ok = await useUi.getState().confirm({
      title: t('editor.prodTitle'),
      body: t('editor.prodAsk', { name: tab.side.name, server: tab.side.title }),
      okText: t('common.save'),
      danger: true,
    });
    if (ok) patchTab(id, { prodAsked: true });
    return ok;
  };

  /** 읽지 못한 글자(U+FFFD)가 글에 남아 있으면 저장 전에 확인한다 — 저장하면 그 자리의 원래 바이트는 사라진다. */
  const confirmBad = async (tab: Tab, doc: Text): Promise<boolean> => {
    if (!tab.bad || !doc.toString().includes('\uFFFD')) return true;
    return useUi.getState().confirm({
      title: t('editor.badSaveTitle'),
      body: t('editor.badSaveAsk', { name: tab.side.name, encoding: encodingName(tab.savedEncoding || tab.encoding) }),
      okText: t('common.save'),
      danger: true,
    });
  };

  /** 그 인코딩으로 쓸 수 없는 글자를 알리고 그 줄로 간다. */
  const tellUnsupported = async (id: number, tab: Tab, r: SaveResult) => {
    const st = states.current.get(id);
    if (st && r.line && r.line >= 1 && r.line <= st.doc.lines) {
      const line = st.doc.line(r.line);
      const at = r.char ? line.text.indexOf(r.char) : -1;
      const from = line.from + Math.max(0, at);
      applyToTab(id, { selection: { anchor: from, head: at >= 0 ? from + (r.char?.length ?? 0) : from }, scrollIntoView: true });
    }
    await useUi.getState().confirm({
      title: t('editor.encodingFailTitle'),
      body: t('editor.encodingFail', { encoding: encodingName(tab.encoding), char: r.char ?? '', line: r.line ?? 0 }),
      detail: t('editor.encodingFailHint'),
      noCancel: true,
    });
  };

  const save = async (id: number, force = false): Promise<boolean> => {
    if (lockedRef.current || saving.current.has(id)) return false;
    saving.current.add(id);
    try {
      return await saveNow(id, force);
    } finally {
      saving.current.delete(id);
    }
  };

  const saveNow = async (id: number, force: boolean): Promise<boolean> => {
    let tab = tabOf(id);
    if (!tab || tab.loading || tab.error) return false;
    if (!(await confirmProd(id, tab))) return false;
    // 확인 창이 떠 있는 동안 글·설정이 바뀌었을 수 있다 — 보내기 직전의 것을 쓴다.
    tab = tabOf(id);
    const doc = states.current.get(id)?.doc;
    if (!tab || !doc || lockedRef.current) return false;
    if (!force && !(await confirmBad(tab, doc))) return false;
    const sent = { doc, encoding: tab.encoding, eol: tab.eol };
    const gen = loadSeq.current.get(id);
    try {
      const r = await b.invoke<SaveResult>('edit.save', [
        { sessionId: tab.side.sessionId, path: tab.side.path },
        { text: doc.toString(), encoding: sent.encoding, eol: sent.eol, check: !force, mtime: tab.mtime, size: tab.size, sum: tab.sum },
      ]);
      // 답을 기다리는 사이 탭을 다시 읽었으면(닫았으면) 이 답으로 탭을 덮지 않는다 — 다시 읽은 글에 새 파일의 표시를 붙이면
      // 다음 저장이 묻지 않고 방금 저장한 것을 옛 글로 되돌린다 (red team 재확인 2026-12-09). 표시가 옛 것이므로 다음 저장은 묻는다.
      if (loadSeq.current.get(id) !== gen) {
        if (r.ok) toast('ok', t('editor.saved', { name: tab.side.name }));
        return r.ok;
      }
      if (r.ok) {
        markSaved(id, r, sent);
        toast('ok', t('editor.saved', { name: tab.side.name }));
        return true;
      }
      if (r.conflict === 'encoding') {
        await tellUnsupported(id, tab, r);
        return false;
      }
      if (r.conflict === 'changed') {
        const pick = await useUi.getState().ask({
          title: t('editor.changedTitle'),
          body: t('editor.changedAsk', { name: tab.side.name }),
          okText: t('editor.overwrite'),
          noText: t('editor.reload'),
          danger: true,
        });
        if (pick === 'yes') return saveNow(id, true);
        if (pick === 'no') await loadInto(id, tab.side, tab.savedEncoding || tab.encoding, tab.langId);
      }
      return false;
    } catch (e) {
      toast('error', t('editor.saveFailed', { error: errorMessage(e) }));
      return false;
    }
  };

  /** 같은 세션의 다른 경로로 저장한다. 저장하면 탭이 새 파일을 가리킨다. */
  const saveAsRemote = async (id: number) => {
    if (lockedRef.current || saving.current.has(id)) return;
    saving.current.add(id);
    try {
      await saveAsNow(id);
    } finally {
      saving.current.delete(id);
    }
  };

  const saveAsNow = async (id: number) => {
    let tab = tabOf(id);
    if (!tab || tab.loading || tab.error) return;
    const next = await useUi.getState().prompt({ title: t('editor.saveAs'), label: t('editor.saveAsPath', { server: tab.side.title }), value: tab.side.path, okText: t('common.save') });
    const asked = next?.trim();
    if (!asked || asked === tab.side.path) return;
    // 운영 서버에 새 파일을 쓰는 것도 "처음 저장"이다.
    if (!(await confirmProd(id, tab))) return;
    tab = tabOf(id);
    const doc = states.current.get(id)?.doc;
    if (!tab || !doc || lockedRef.current) return;
    if (!(await confirmBad(tab, doc))) return;
    const sent = { doc, encoding: tab.encoding, eol: tab.eol };
    const body = { text: doc.toString(), encoding: sent.encoding, eol: sent.eol, check: false };
    const gen = loadSeq.current.get(id);
    try {
      let r = await b.invoke<SaveResult>('edit.save', [{ sessionId: tab.side.sessionId, path: asked }, { ...body, newOnly: true }]);
      if (r.conflict === 'exists') {
        const ok = await useUi.getState().confirm({ title: t('editor.saveAs'), body: t('editor.existsAsk', { path: asked }), okText: t('editor.overwrite'), danger: true });
        if (!ok) return;
        r = await b.invoke<SaveResult>('edit.save', [{ sessionId: tab.side.sessionId, path: asked }, body]);
      }
      if (r.conflict === 'encoding') {
        await tellUnsupported(id, tab, r);
        return;
      }
      if (!r.ok) return;
      if (loadSeq.current.get(id) !== gen) {
        toast('ok', t('editor.saved', { name: baseName(r.path || asked) })); // 그 사이 다시 읽음·닫음 — 탭은 건드리지 않는다
        return;
      }
      // 백엔드가 `~` 를 풀어 돌려준 실제 경로를 탭에 쓴다.
      const path = r.path || asked;
      const side = { ...tab.side, path, name: baseName(path) };
      markSaved(id, r, sent, { side, readOnly: false });
      setLang(id, detectLang(path, doc.line(1).text).id);
      toast('ok', t('editor.saved', { name: side.name }));
    } catch (e) {
      toast('error', t('editor.saveFailed', { error: errorMessage(e) }));
    }
  };

  /** 이 PC 에 사본을 저장한다(저장 대화상자). 탭은 원래 파일을 그대로 가리킨다. */
  const saveToPc = async (id: number) => {
    const tab = tabOf(id);
    const doc = states.current.get(id)?.doc;
    if (!tab || !doc || tab.loading || tab.error || lockedRef.current) return;
    if (!(await confirmBad(tab, doc))) return;
    try {
      const r = await b.invoke<SaveResult>('edit.saveLocal', [{ text: doc.toString(), encoding: tab.encoding, eol: tab.eol, name: tab.side.name }]);
      if (r.conflict === 'encoding') await tellUnsupported(id, tab, r);
      else if (r.ok) toast('ok', t('editor.savedLocal', { path: r.path ?? '' }));
    } catch (e) {
      toast('error', t('editor.saveFailed', { error: errorMessage(e) }));
    }
  };

  const saveAsMenu = (id: number, el: HTMLElement | null) => {
    const tab = tabOf(id);
    if (!tab || lockedRef.current) return;
    const items: MenuItem[] = [
      { label: t(tab.side.local ? 'editor.saveAsHereLocal' : 'editor.saveAsHere'), onSelect: () => void saveAsRemote(id) },
      ...(tab.side.local ? [] : [{ label: t('editor.saveAsPc'), onSelect: () => void saveToPc(id) }]),
    ];
    if (items.length === 1) void saveAsRemote(id);
    else if (el) menuAt(el, items);
    else useUi.getState().openMenu(window.innerWidth / 2 - 120, 80, items);
  };
  const saveAsBtn = useRef<HTMLButtonElement>(null);
  acts.current = { save: (id) => void save(id), saveAs: (id) => saveAsMenu(id, saveAsBtn.current) };

  // ── 탭 ──
  const closeTab = async (id: number) => {
    const tab = tabOf(id);
    if (!tab || lockedRef.current) return;
    if (tabDirty(tab)) {
      const pick = await useUi.getState().ask({
        title: t('editor.closeTitle'),
        body: t('editor.closeAsk', { name: tab.side.name }),
        okText: t('common.save'),
        noText: t('editor.dontSave'),
      });
      // 묻는 사이 잠겼으면 닫지 않는다(잠기면 대화상자는 취소로 닫히지만, 답이 먼저 와 있을 수 있다).
      if (pick === null || lockedRef.current) return;
      if (pick === 'yes' && !(await save(id))) return;
    }
    states.current.delete(id);
    savedDocs.current.delete(id);
    loadSeq.current.delete(id);
    const rest = tabsRef.current.filter((x) => x.id !== id);
    const at = tabsRef.current.findIndex((x) => x.id === id);
    tabsRef.current = rest;
    setTabs(rest);
    if (activeRef.current === id) {
      const next = rest[Math.min(at, rest.length - 1)]?.id ?? null;
      activeRef.current = next;
      setActiveId(next);
    }
  };

  const reopenWith = async (id: number, encoding: string) => {
    const tab = tabOf(id);
    // 저장 답을 기다리는 동안·잠긴 동안에는 다시 읽지 않는다(저장 전 내용이 읽혀 보일 수 있다).
    if (!tab || lockedRef.current || saving.current.has(id)) return;
    if (tabDirty(tab)) {
      const ok = await useUi.getState().confirm({ title: t('editor.reopenTitle'), body: t('editor.reopenAsk', { name: tab.side.name }), okText: t('editor.reopenOk'), danger: true });
      if (!ok || lockedRef.current || saving.current.has(id)) return;
    }
    await loadInto(id, tab.side, encoding, tab.langId);
  };

  const toggleWrap = () => {
    const next = !wrap;
    setWrap(next);
    wrapRef.current = next;
    for (const x of tabsRef.current) applyToTab(x.id, { effects: wrapComp.reconfigure(next ? EditorView.lineWrapping : []) });
  };

  // 글 칸 밖(찾기 칸·도구 줄·탭)에 포커스가 있을 때의 Ctrl+S — 웹뷰의 "페이지 저장"이 뜨지 않게 언제나 막는다.
  useEffect(() => {
    const onKey = (ev: KeyboardEvent) => {
      // 웹뷰의 새로 고침(F5 · Ctrl+R)은 막는다 — 창이 다시 그려지면 고친 탭이 묻지 않고 사라진다.
      if (ev.key === 'F5' || ((ev.ctrlKey || ev.metaKey) && ev.code === 'KeyR')) {
        ev.preventDefault();
        return;
      }
      // 글자(ev.key)가 아니라 자리(ev.code)로 본다 — 러시아어 같은 자판에서도 같은 키다.
      if (!(ev.ctrlKey || ev.metaKey) || ev.code !== 'KeyS') return;
      ev.preventDefault();
      if ((ev.target as HTMLElement | null)?.closest?.('.cm-content')) return; // 글 칸 안에서는 그쪽 단축키가 한다
      if (activeRef.current === null) return;
      if (ev.shiftKey) acts.current.saveAs(activeRef.current);
      else acts.current.save(activeRef.current);
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  // ── 상태 줄 메뉴 ──
  const encodingMenu = (el: HTMLElement) => {
    if (!active) return;
    const id = active.id;
    const mark = (on: boolean, label: string) => `${on ? '✓ ' : '   '}${label}`;
    menuAt(
      el,
      [
        { label: t('editor.reopenWith'), disabled: true },
        ...encodings.map((enc) => ({ label: mark(enc === active.encoding, encodingName(enc)), onSelect: () => void reopenWith(id, enc) })),
        { separator: true },
        { label: t('editor.saveWith'), disabled: true },
        ...encodings.map((enc) => ({
          label: mark(enc === active.encoding, encodingName(enc)),
          onSelect: () => {
            if (enc !== active.encoding) patchTab(id, { encoding: enc });
          },
        })),
      ],
      true,
    );
  };
  const eolMenu = (el: HTMLElement) => {
    if (!active) return;
    const id = active.id;
    menuAt(
      el,
      ['lf', 'crlf'].map((eol) => ({
        label: `${eol === active.eol ? '✓ ' : '   '}${eolName(eol)} — ${t(eol === 'crlf' ? 'editor.eolCrlf' : 'editor.eolLf')}`,
        onSelect: () => {
          if (eol !== active.eol) patchTab(id, { eol });
        },
      })),
      true,
    );
  };
  const langMenu = (el: HTMLElement) => {
    if (!active) return;
    const id = active.id;
    menuAt(
      el,
      FILE_LANGS.map((l) => ({
        label: `${l.id === active.langId ? '✓ ' : '   '}${l.id === PLAIN.id ? t('editor.langPlain') : l.name}`,
        onSelect: () => setLang(id, l.id),
      })),
      true,
    );
  };

  const run = (cmd: (v: EditorView) => boolean) => {
    const view = viewRef.current;
    if (!view || !active || active.loading || active.error) return;
    view.focus();
    cmd(view);
  };
  const usable = !!active && !active.loading && !active.error && !locked;
  const hideWhenLocked = locked ? ({ visibility: 'hidden' } as const) : undefined;
  const langLabel = active ? (active.langId === PLAIN.id ? t('editor.langPlain') : langById(active.langId).name) : '';

  return (
    <div className="edw-app" data-testid="editor-app">
      {/* 잠긴 동안에는 파일 이름·경로·서버 이름도 보이지 않고, 누를 수도 없다. */}
      <div className="edw-tabs" role="tablist" style={hideWhenLocked} aria-hidden={locked || undefined}>
        {tabs.map((x) => (
          <div
            key={x.id}
            role="tab"
            aria-selected={x.id === activeId}
            className={`edw-tab${x.id === activeId ? ' on' : ''}${x.side.env === 'prod' ? ' prod' : ''}`}
            title={`${x.side.path}\n${x.side.title}`}
            onClick={() => setActiveId(x.id)}
            onAuxClick={(ev) => ev.button === 1 && void closeTab(x.id)}
            data-testid="editor-tab"
          >
            <FileText size={13} />
            <span className="name">{x.side.name}</span>
            {tabDirty(x) && <span className="dot" title={t('editor.unsaved')} data-testid="editor-dirty" />}
            <button
              className="icon-btn small"
              title={t('common.close')}
              aria-label={t('common.close')}
              onClick={(ev) => {
                ev.stopPropagation();
                void closeTab(x.id);
              }}
            >
              <X size={12} />
            </button>
          </div>
        ))}
      </div>

      <div className="edw-tools" style={hideWhenLocked} aria-hidden={locked || undefined}>
        <button className="btn small-btn" disabled={!usable} onClick={() => active && void save(active.id)} title={t('editor.saveTip')} data-testid="editor-save">
          <Save size={13} /> {t('common.save')}
        </button>
        <button ref={saveAsBtn} className="btn small-btn" disabled={!usable} onClick={() => active && saveAsMenu(active.id, saveAsBtn.current)} title={t('editor.saveAsTip')} data-testid="editor-saveas">
          <SaveAll size={13} /> {t('editor.saveAs')}
        </button>
        <span className="edw-sep" />
        <button className="btn small-btn" disabled={!usable} onClick={() => run(openSearchPanel)} title={t('editor.findTip')} data-testid="editor-find">
          <Search size={13} /> {t('editor.find')}
        </button>
        <button className="btn small-btn" disabled={!usable} onClick={() => run(gotoLine)} title={t('editor.gotoTip')}>
          <ArrowDownToLine size={13} /> {t('editor.goto')}
        </button>
        <button className={`icon-btn${wrap ? ' on' : ''}`} onClick={toggleWrap} title={t('editor.wrap')} aria-label={t('editor.wrap')} aria-pressed={wrap}>
          <WrapText size={15} />
        </button>
        <span className="edw-flex" />
        {active?.side.env === 'prod' && <span className="edw-prod">{t('editor.prodBadge')}</span>}
        {active && <span className="edw-server" title={active.side.title}>{active.side.title}</span>}
      </div>

      {active?.bad && !active.error && !locked && (
        <div className="edw-banner warn" data-testid="editor-bad">
          <span>{t('editor.badEncoding', { encoding: encodingName(active.encoding) })}</span>
          <button className="btn small-btn" onClick={(ev) => encodingMenu(ev.currentTarget)}>
            {t('editor.changeEncoding')}
          </button>
        </div>
      )}
      {active?.mixedEol && !active.error && !locked && (
        <div className="edw-banner" data-testid="editor-mixed-eol">
          {t('editor.mixedEol', { eol: eolName(active.eol) })}
        </div>
      )}
      {active?.readOnly && !active.error && !locked && <div className="edw-banner">{t('editor.readOnly')}</div>}

      <div className="edw-body">
        <div ref={hostRef} className="edw-host" style={{ visibility: usable && !locked ? 'visible' : 'hidden' }} data-testid="editor-host" />
        {locked ? (
          <div className="edw-cover" data-testid="editor-locked">
            <Lock size={20} />
            <span>{t('editor.locked')}</span>
          </div>
        ) : !active ? (
          <div className="edw-cover">
            <FileText size={22} />
            <span>{t('editor.empty')}</span>
          </div>
        ) : active.loading ? (
          <div className="edw-cover">{t('common.loading')}</div>
        ) : active.error ? (
          <div className="edw-cover" role="alert" data-testid="editor-error">
            <span>{active.error}</span>
            <button className="btn small-btn" onClick={() => void loadInto(active.id, active.side, '', active.langId)}>
              {t('editor.retry')}
            </button>
          </div>
        ) : null}
      </div>

      <div className="edw-status" style={hideWhenLocked} aria-hidden={locked || undefined}>
        <span className="path" title={active?.side.path}>{active?.side.path ?? ''}</span>
        {usable && active && (
          <>
            <span className="cell">{t('editor.lineCol', { line: cursor.line, col: cursor.col })}</span>
            <button className="cell btnlike" onClick={(ev) => langMenu(ev.currentTarget)} title={t('editor.langTip')} data-testid="editor-lang">
              {langLabel}
            </button>
            <button className="cell btnlike" onClick={(ev) => encodingMenu(ev.currentTarget)} title={t('editor.encodingTip')} data-testid="editor-encoding">
              {encodingName(active.encoding)}
            </button>
            <button className="cell btnlike" onClick={(ev) => eolMenu(ev.currentTarget)} title={t('editor.eolTip')} data-testid="editor-eol">
              {eolName(active.eol)}
            </button>
          </>
        )}
      </div>
    </div>
  );
}

/** 편집 창 앱: 백엔드·언어·테마를 맞춘 뒤 본문을 그린다. */
export function EditorApp() {
  const { ready, locked } = useAuxWindow();
  if (!ready) return null;
  return (
    <>
      <EditorScreen locked={locked} />
      {/* 잠긴 동안에는 대화상자·메뉴·알림을 그리지 않는다(파일 이름·경로가 보이지 않게, auxWindow.dismissOverlays) */}
      {!locked && <DialogHost />}
      {!locked && <ContextMenuHost />}
      {!locked && <Toasts />}
    </>
  );
}

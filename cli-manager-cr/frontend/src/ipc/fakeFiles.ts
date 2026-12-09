// 가짜 백엔드의 편집·비교 채널(개발·테스트 전용). 채널 계약은 spec/ipc.md "편집·비교", 동작은 spec/behavior/editor.md·compare.md.
// fakeSftp.ts 의 가짜 파일 트리를 그대로 읽고 쓴다. 인코딩 변환·checksum 은 흉내다(checksum 은 SHA-256 이 아니라 흉내 값).
import type { FakeNode } from './fakeSftp';

/** 한 세션의 파일 트리에서 한 경로가 가리키는 곳. */
export interface FakePlace {
  sessionId: string;
  title: string;
  local: boolean;
  env?: string;
  sep: string;
  path: string;
  node?: FakeNode;
  children: (dir: string) => FakeNode[];
  put: (node: FakeNode) => void;
}

export interface FakeFilesDeps {
  place: (id: unknown, path: unknown) => FakePlace;
  emit: (event: 'editor.request' | 'compare.request' | 'compare.progress', ...args: unknown[]) => void;
}

const TEXT_MAX = 10 * 1024 * 1024;
const EDGE = 5120;
const TREE_MAX = 5000;

interface Ref {
  sessionId: string;
  path: string;
}

const enc = new TextEncoder();

function sideOf(p: FakePlace) {
  return { sessionId: p.sessionId, path: p.path, name: p.path.slice(p.path.lastIndexOf(p.sep) + 1), title: p.title, local: p.local, env: p.env };
}

function fileOf(p: FakePlace): FakeNode {
  if (!p.node) throw new Error(`경로를 찾을 수 없습니다: ${p.path}`);
  return p.node;
}

/** 글로 열 수 있는지: 폴더·한도 초과·이진이면 까닭을 돌려준다. */
function refusal(n: FakeNode): '' | 'isDir' | 'tooLarge' | 'binary' {
  if (n.isDir) return 'isDir';
  if (n.size > TEXT_MAX) return 'tooLarge';
  if (n.content === undefined || n.content.includes('\0')) return 'binary';
  return '';
}

/** 줄 끝 판정: 많은 쪽을 따르고(같은 수면 CRLF), 섞였거나 혼자 있는 CR 이 있으면 mixed (internal/sftpfs detectEol 과 같은 규칙). */
function detectEol(text: string): { eol: 'lf' | 'crlf'; mixed: boolean } {
  const count = (re: RegExp) => (text.match(re) ?? []).length;
  const crlf = count(/\r\n/g);
  const lfOnly = count(/\n/g) - crlf;
  const crOnly = count(/\r/g) - crlf;
  return { eol: crlf > 0 && crlf >= lfOnly ? 'crlf' : 'lf', mixed: (crlf > 0 && lfOnly > 0) || crOnly > 0 };
}

function textFile(n: FakeNode, encoding: string) {
  const text = n.content ?? '';
  const { eol, mixed } = detectEol(text);
  return {
    text: text.replace(/\r\n?/g, '\n'),
    encoding: encoding || 'utf-8',
    eol,
    mixedEol: mixed,
    sum: fakeSum(enc.encode(text)),
    bad: text.includes('\uFFFD'),
    mtime: n.mtime,
    size: n.size,
    readOnly: !(n.perm & 0o200),
  };
}

/** 한 바이트 인코딩(latin1)으로 쓸 수 없는 첫 글자. 가짜는 latin1 만 따진다. */
function unsupported(text: string, encoding: string): { line: number; char: string } | null {
  if (encoding !== 'latin1') return null;
  let line = 1;
  for (const ch of text) {
    if (ch === '\n') line++;
    else if ((ch.codePointAt(0) ?? 0) > 0xff) return { line, char: ch };
  }
  return null;
}

function bytesOfNode(n: FakeNode): Uint8Array {
  return enc.encode(n.content ?? `${n.name}:${n.size}`);
}

function b64(bytes: Uint8Array): string {
  let s = '';
  for (const v of bytes) s += String.fromCharCode(v);
  return btoa(s);
}

/** 흉내 checksum(64자리 16진수). 같은 내용이면 같은 값. */
function fakeSum(bytes: Uint8Array): string {
  let out = '';
  for (let round = 0; round < 8; round++) {
    let h = (0x811c9dc5 ^ (round * 0x9e3779b1)) >>> 0;
    for (const v of bytes) h = Math.imul(h ^ v, 0x01000193) >>> 0;
    out += h.toString(16).padStart(8, '0');
  }
  return out;
}

function edge(a: Uint8Array, b: Uint8Array, offA: number, offB: number) {
  let firstDiff = -1;
  const n = Math.max(a.length, b.length);
  for (let i = 0; i < n; i++) {
    if (a[i] !== b[i]) {
      firstDiff = i;
      break;
    }
  }
  return { same: firstDiff < 0, firstDiff, offA, offB, a: b64(a), b: b64(b) };
}

function sameBytes(a: Uint8Array, b: Uint8Array): boolean {
  return a.length === b.length && a.every((v, i) => v === b[i]);
}

/** 상대 경로의 순서: "/" 로 나눈 조각끼리 견주고, 폴더는 그 아래 항목보다 앞이다 (internal/sftpfs relLess). */
export function relLess(a: string, b: string): boolean {
  const pa = a.split('/');
  const pb = b.split('/');
  for (let i = 0; i < pa.length && i < pb.length; i++) if (pa[i] !== pb[i]) return pa[i] < pb[i];
  return pa.length < pb.length;
}

/** 가짜 파일 트리에서 "읽을 수 없는" 것: 권한이 하나도 없는(000) 파일·폴더. */
const unreadable = (n: FakeNode) => !n.isLink && (n.perm & 0o777) === 0;
const realDir = (n: FakeNode) => n.isDir && !n.isLink;

interface Scan {
  map: Map<string, FakeNode>;
  /** 항목 수 상한에 걸려 멈췄다 — last 까지는 빠짐없이 훑었다. */
  cut: boolean;
  last: string;
}

/** 폴더 아래를 상대 경로("/" 구분)로 훑는다. 폴더마다 이름순 — 이 순서가 relLess 다. 읽을 수 없는 폴더는 들어가지 않는다. */
function scan(p: FakePlace, limit: number): Scan {
  const out: Scan = { map: new Map(), cut: false, last: '' };
  const walk = (dir: string, rel: string) => {
    const kids = p.children(dir).sort((x, y) => (x.name < y.name ? -1 : x.name > y.name ? 1 : 0));
    for (const k of kids) {
      if (out.cut) return;
      if (out.map.size >= limit) {
        out.cut = true;
        return;
      }
      const r = rel ? `${rel}/${k.name}` : k.name;
      out.map.set(r, k);
      out.last = r;
      if (realDir(k) && !unreadable(k)) walk(k.path, r);
    }
  };
  walk(p.path, '');
  return out;
}

/** 한쪽이 상한에 걸렸으면 양쪽 모두 "끝까지 훑은 데"까지만 남긴다 — 더 훑은 쪽의 항목이 "한쪽에만"으로 보이지 않게. */
function trimCut(a: Scan, b: Scan): void {
  const cuts = [a, b].filter((x) => x.cut).map((x) => x.last);
  if (!cuts.length) return;
  const cut = cuts.reduce((m, x) => (relLess(x, m) ? x : m));
  for (const sc of [a, b]) for (const rel of [...sc.map.keys()]) if (relLess(cut, rel)) sc.map.delete(rel);
}

/** 저장할 경로가 전체 경로인지(서버는 / 로, 이 PC 는 드라이브나 / 로 시작). */
function absolutePath(path: string): boolean {
  return path.startsWith('/') || /^[A-Za-z]:[\\/]/.test(path) || path.startsWith('\\\\');
}

const FILE_ENCODING_IDS = ['utf-8', 'utf-8-bom', 'utf-16le', 'utf-16be', 'cp949', 'shift_jis', 'euc-jp', 'gbk', 'big5', 'latin1'];

/** 모르는 인코딩·줄 끝은 거절한다(UTF-8·LF 로 바꿔 쓰지 않는다). */
function checkSaveArgs(a: { encoding?: string; eol?: string }): void {
  if (!FILE_ENCODING_IDS.includes(a.encoding ?? '') || (a.eol !== 'lf' && a.eol !== 'crlf')) throw new Error('인코딩이나 줄 끝 값을 알 수 없습니다');
}

export function createFakeFiles(deps: FakeFilesDeps): Record<string, (args: unknown[]) => unknown> {
  let editorQueue: unknown[] = [];
  let compareQueue: unknown[] = [];
  const place = (ref: unknown) => {
    const r = (ref ?? {}) as Ref;
    return deps.place(r.sessionId, r.path);
  };
  const g = globalThis as Record<string, unknown>;

  const openText = (ref: unknown, encoding: unknown) => {
    const p = place(ref);
    const n = fileOf(p);
    const why = refusal(n);
    if (why === 'isDir') throw new Error('파일이 아니라 폴더입니다');
    if (why === 'tooLarge') throw new Error('10MB를 넘는 파일은 글로 열 수 없습니다');
    if (why === 'binary') throw new Error('글 파일이 아닙니다 (이진 데이터가 들어 있습니다)');
    return { side: sideOf(p), file: textFile(n, String(encoding ?? '')) };
  };

  return {
    // ── 편집 창 ──
    'editor.open': ([ref]) => {
      const p = place(ref);
      const why = refusal(fileOf(p));
      if (why === 'isDir') throw new Error('파일이 아니라 폴더입니다');
      if (why === 'tooLarge') throw new Error('10MB를 넘는 파일은 글로 열 수 없습니다');
      if (why === 'binary') throw new Error('글 파일이 아닙니다 (이진 데이터가 들어 있습니다)');
      editorQueue.push(sideOf(p));
      deps.emit('editor.request');
      return undefined;
    },
    // 촬영 손잡이 __dtFakeEditorFiles(Ref 배열): 따로 연 편집 창 페이지가 뜨자마자 그 파일들을 연다.
    'editor.take': () => {
      const seed = (Array.isArray(g.__dtFakeEditorFiles) ? g.__dtFakeEditorFiles : []) as Ref[];
      delete g.__dtFakeEditorFiles;
      const out = [...seed.map((r) => sideOf(place(r))), ...editorQueue];
      editorQueue = [];
      return out;
    },
    'editor.dirty': () => undefined,
    'edit.encodings': () => ({ encodings: FILE_ENCODING_IDS, limit: TEXT_MAX }),
    'edit.open': ([ref, encoding]) => openText(ref, encoding),
    // 검사 순서는 실제 백엔드(WriteText)와 같다: 인자 → 쓸 수 없는 글자 → 폴더 → 이미 있음 → 연 뒤에 바뀜.
    'edit.save': ([ref, raw]) => {
      const a = (raw ?? {}) as { text?: string; encoding?: string; eol?: string; check?: boolean; mtime?: number; size?: number; sum?: string; newOnly?: boolean };
      const path = String((ref as Ref | undefined)?.path ?? '');
      if (!absolutePath(path)) throw new Error('전체 경로로 적어 주세요 (맨 위 폴더부터, 홈 폴더는 ~ 로 시작)');
      const p = place(ref);
      checkSaveArgs(a);
      const bad = unsupported(a.text ?? '', a.encoding ?? '');
      if (bad) return { ok: false, conflict: 'encoding', line: bad.line, char: bad.char };
      const have = p.node;
      if (have?.isDir) throw new Error('파일이 아니라 폴더입니다');
      if (a.newOnly && have) return { ok: false, conflict: 'exists' };
      if (a.check) {
        // 지워졌으면 바뀐 것. 내용 해시가 오면 크기와 내용으로, 아니면 수정 시각·크기로 본다.
        if (!have || have.size !== a.size) return { ok: false, conflict: 'changed' };
        if (a.sum ? fakeSum(bytesOfNode(have)) !== a.sum : have.mtime !== a.mtime) return { ok: false, conflict: 'changed' };
      }
      const text = a.eol === 'crlf' ? (a.text ?? '').split('\n').join('\r\n') : (a.text ?? '');
      const node: FakeNode = {
        name: p.path.slice(p.path.lastIndexOf(p.sep) + 1),
        path: p.path,
        isDir: false,
        perm: have?.perm ?? 0o644,
        content: text,
        size: enc.encode(text).length,
        mtime: Math.max(Date.now(), (have?.mtime ?? 0) + 1),
      };
      p.put(node);
      return { ok: true, mtime: node.mtime, size: node.size, sum: fakeSum(enc.encode(text)), path: p.path };
    },
    // 저장 대화상자 대신 정해진 예시 경로에 저장한 것처럼.
    'edit.saveLocal': ([raw]) => {
      const a = (raw ?? {}) as { text?: string; encoding?: string; eol?: string; name?: string };
      checkSaveArgs(a);
      const bad = unsupported(a.text ?? '', a.encoding ?? '');
      if (bad) return { ok: false, conflict: 'encoding', line: bad.line, char: bad.char };
      return { ok: true, path: `C:\\Users\\demo\\Downloads\\${a.name ?? 'file.txt'}` };
    },

    // ── 비교 창 ──
    'compare.probe': ([a, b]) => {
      const probe = (ref: unknown) => {
        const n = fileOf(place(ref));
        const why = refusal(n);
        return { size: n.size, isDir: n.isDir, binary: why === 'binary', tooLarge: why === 'tooLarge' };
      };
      return { a: probe(a), b: probe(b), limit: TEXT_MAX };
    },
    'compare.open': ([raw]) => {
      const r = (raw ?? {}) as { a?: Ref; b?: Ref; mode?: string; isDir?: boolean };
      const a = place(r.a);
      const b = place(r.b);
      fileOf(a);
      fileOf(b);
      compareQueue.push({ a: sideOf(a), b: sideOf(b), mode: r.mode === 'binary' ? 'binary' : 'text', isDir: !!r.isDir });
      deps.emit('compare.request');
      return undefined;
    },
    // 촬영 손잡이 __dtFakeCompare({a, b, mode, isDir}): 따로 연 비교 창 페이지가 뜨자마자 그 비교를 보인다.
    'compare.take': () => {
      const seed = g.__dtFakeCompare as { a: Ref; b: Ref; mode?: string; isDir?: boolean } | undefined;
      delete g.__dtFakeCompare;
      const out = [...compareQueue];
      if (seed) out.unshift({ a: sideOf(place(seed.a)), b: sideOf(place(seed.b)), mode: seed.mode === 'binary' ? 'binary' : 'text', isDir: !!seed.isDir });
      compareQueue = [];
      return out;
    },
    'compare.text': ([a, b, encA, encB]) => {
      const na = fileOf(place(a));
      const nb = fileOf(place(b));
      for (const [side, n] of [['a', na], ['b', nb]] as const) {
        const why = refusal(n);
        if (why === 'isDir') throw new Error('파일이 아니라 폴더입니다');
        if (why) return { refused: why, side, limit: TEXT_MAX };
      }
      return { a: textFile(na, String(encA ?? '')), b: textFile(nb, String(encB ?? '')), limit: TEXT_MAX };
    },
    'compare.binary': ([a, b, force]) => {
      const na = fileOf(place(a));
      const nb = fileOf(place(b));
      if (na.isDir || nb.isDir) throw new Error('파일이 아니라 폴더입니다');
      const ba = bytesOfNode(na);
      const bb = bytesOfNode(nb);
      // 내용이 없는 가짜 파일은 목록의 크기를 그대로 보인다.
      const sizeA = na.content === undefined ? na.size : ba.length;
      const sizeB = nb.content === undefined ? nb.size : bb.length;
      const head = edge(ba.subarray(0, EDGE), bb.subarray(0, EDGE), 0, 0);
      const tail = edge(ba.subarray(Math.max(0, ba.length - EDGE)), bb.subarray(Math.max(0, bb.length - EDGE)), Math.max(0, sizeA - EDGE), Math.max(0, sizeB - EDGE));
      const early = sizeA === sizeB && head.same && tail.same;
      const sumDone = early || !!force;
      const sumA = sumDone ? fakeSum(ba) : '';
      const sumB = sumDone ? fakeSum(bb) : '';
      return { sizeA, sizeB, head, tail, sumDone, sumA, sumB, verdict: early && sumA === sumB ? 'same' : 'diff' };
    },
    // 판정 규칙은 실제 백엔드(CompareTree)와 같다.
    'compare.tree': ([a, b, mode, jobId]) => {
      if (mode !== 'text' && mode !== 'binary') throw new Error('인자 형식이 맞지 않습니다 (3번째)');
      const pa = place(a);
      const pb = place(b);
      if (!fileOf(pa).isDir || !fileOf(pb).isDir) throw new Error('폴더가 아닙니다');
      const limit = Number(g.__dtFakeTreeMax ?? TREE_MAX);
      const sa = scan(pa, limit);
      const sb = scan(pb, limit);
      const truncated = sa.cut || sb.cut;
      trimCut(sa, sb);
      deps.emit('compare.progress', { id: String(jobId ?? ''), phase: 'scan', done: sa.map.size + sb.map.size, total: 0 });
      const entries: Record<string, unknown>[] = [];
      const count = { same: 0, diff: 0, onlyA: 0, onlyB: 0, unread: 0 };
      const rels = [...new Set([...sa.map.keys(), ...sb.map.keys()])].sort((x, y) => (relLess(x, y) ? -1 : relLess(y, x) ? 1 : 0));
      const hidden: string[] = []; // 아래를 비교하지 않는 폴더(읽지 못함 · 한쪽이 링크)
      for (const rel of rels) {
        if (hidden.some((h) => rel.startsWith(`${h}/`))) continue;
        const x = sa.map.get(rel);
        const y = sb.map.get(rel);
        if (!x || !y) {
          const n = (x ?? y)!;
          const dir = realDir(n);
          count[x ? 'onlyA' : 'onlyB']++;
          entries.push({ path: rel, isDir: dir, status: x ? 'onlyA' : 'onlyB', sizeA: dir ? 0 : (x?.size ?? 0), sizeB: dir ? 0 : (y?.size ?? 0) });
          continue;
        }
        const dirX = realDir(x);
        const dirY = realDir(y);
        const isDir = dirX || dirY;
        const sizes = { sizeA: isDir ? 0 : x.size, sizeB: isDir ? 0 : y.size };
        if (x.isLink || y.isLink) {
          // 링크 ↔ 진짜 폴더: 폴더 쪽의 아래 항목은 보이지 않는다.
          if (isDir) hidden.push(rel);
          entries.push({ path: rel, isDir, status: 'skip', ...sizes });
          continue;
        }
        if (dirX !== dirY) {
          count.diff++;
          entries.push({ path: rel, isDir: true, status: 'type', ...sizes });
          continue;
        }
        if (dirX) {
          const unread = unreadable(x) || unreadable(y);
          if (unread) {
            count.unread++;
            hidden.push(rel);
          }
          entries.push({ path: rel, isDir: true, status: unread ? 'unread' : 'same', ...sizes });
          continue;
        }
        if (x.size !== y.size) {
          count.diff++;
          entries.push({ path: rel, isDir: false, status: 'diff', ...sizes, by: mode });
          continue;
        }
        if (unreadable(x) || unreadable(y)) {
          count.unread++;
          entries.push({ path: rel, isDir: false, status: 'unread', ...sizes });
          continue;
        }
        // text 방식은 바이트로 견준다(줄 끝·인코딩을 맞추지 않는다). 한도를 넘는 짝만 binary 로 판정한다.
        const by = mode === 'text' && x.size <= TEXT_MAX ? 'text' : 'binary';
        const same = sameBytes(bytesOfNode(x), bytesOfNode(y));
        count[same ? 'same' : 'diff']++;
        entries.push({ path: rel, isDir: false, status: same ? 'same' : 'diff', ...sizes, by });
      }
      return { entries, truncated, ...count };
    },
    'compare.cancel': () => undefined,
  };
}

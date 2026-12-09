// 비교 창의 계산 조각(화면과 떼어 시험한다). 근거: spec/behavior/compare.md, spec/ui/compare.md.

/** 백엔드가 주는 폴더 비교 항목(internal/sftpfs 의 TreeEntry). */
export interface TreeEntry {
  /** 비교한 폴더 기준 상대 경로("/" 구분). */
  path: string;
  isDir: boolean;
  /** unread: 읽을 수 없어(권한 없음 등) 비교하지 못했다. */
  status: 'same' | 'diff' | 'onlyA' | 'onlyB' | 'type' | 'skip' | 'unread';
  sizeA: number;
  sizeB: number;
  by?: 'text' | 'binary';
}

export interface TreeRow extends TreeEntry {
  name: string;
  depth: number;
  /** 폴더: 아래에 다른 것이 있다. 파일: 같지 않다. */
  differs: boolean;
}

/** 같지 않은 상태인지(건너뛴 것은 다르다고 치지 않는다. 읽지 못한 것은 같다고 할 수 없으므로 다른 쪽에 넣는다). */
export function isDifferent(status: TreeEntry['status']): boolean {
  return status !== 'same' && status !== 'skip';
}

/**
 * 폴더 비교 항목을 화면 줄로 바꾼다: 이름·깊이를 붙이고, 아래에 다른 것이 있는 폴더를 표시한다.
 * onlyDiff 면 같은 파일과, 아래가 모두 같은 폴더를 뺀다.
 */
export function treeRows(entries: readonly TreeEntry[], onlyDiff: boolean): TreeRow[] {
  const dirty = new Set<string>();
  for (const e of entries) {
    if (!isDifferent(e.status)) continue;
    let p = e.path;
    for (let cut = p.lastIndexOf('/'); cut > 0; cut = p.lastIndexOf('/')) {
      p = p.slice(0, cut);
      if (dirty.has(p)) break;
      dirty.add(p);
    }
  }
  const rows: TreeRow[] = [];
  for (const e of entries) {
    const differs = isDifferent(e.status) || (e.isDir && dirty.has(e.path));
    if (onlyDiff && !differs) continue;
    const cut = e.path.lastIndexOf('/');
    rows.push({ ...e, name: cut >= 0 ? e.path.slice(cut + 1) : e.path, depth: e.path.split('/').length - 1, differs });
  }
  return rows;
}

/** 비교한 폴더 경로와 상대 경로("/" 구분)로 그 파일의 경로를 만든다. 구분자는 폴더 경로에서 알아낸다(이 PC 의 Windows 경로면 \). */
export function joinRel(root: string, rel: string): string {
  const sep = root.includes('\\') && !root.includes('/') ? '\\' : '/';
  const base = root.length > 1 ? root.replace(/[\\/]+$/, '') : root;
  const tail = rel.split('/').join(sep);
  return base.endsWith(sep) ? base + tail : base + sep + tail;
}

/** base64 를 바이트로. */
export function bytesOf(b64: string): Uint8Array {
  const bin = atob(b64 || '');
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}

export interface HexRow {
  /** 파일에서의 자리(이 줄의 첫 바이트). */
  offset: number;
  /** 이 줄의 바이트(최대 16개). */
  bytes: number[];
  /** 다른 쪽과 다른 바이트의 줄 안 자리. */
  diff: Set<number>;
}

/** 16바이트씩 끊은 16진수 줄. other 와 다른 자리(또는 other 에 없는 자리)를 표시한다. */
export function hexRows(data: Uint8Array, other: Uint8Array, startOffset: number): HexRow[] {
  const rows: HexRow[] = [];
  for (let at = 0; at < data.length; at += 16) {
    const bytes = Array.from(data.subarray(at, at + 16));
    const diff = new Set<number>();
    bytes.forEach((v, i) => {
      if (at + i >= other.length || other[at + i] !== v) diff.add(i);
    });
    rows.push({ offset: startOffset + at, bytes, diff });
  }
  return rows;
}

export function hexByte(v: number): string {
  return v.toString(16).padStart(2, '0');
}

/** 보이는 ASCII 는 그대로, 그 밖은 점. */
export function asciiOf(v: number): string {
  return v >= 0x20 && v < 0x7f ? String.fromCharCode(v) : '.';
}

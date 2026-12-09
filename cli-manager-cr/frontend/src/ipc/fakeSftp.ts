// 가짜 백엔드의 SFTP 채널(개발·테스트 전용). 채널 계약은 spec/ipc.md §2 "SFTP·붙여넣기", 동작은 spec/protocols.md §3.
// 메모리 안의 가짜 파일 트리만 다룬다. 모든 이름·내용은 예시 데이터다.
import { IS_MAC } from '../lib/keys';
import type { SessionInfo } from './types';
import { isImageName } from '../lib/sftpPath';
import { createFakeFiles, type FakePlace } from './fakeFiles';
import { DEMO_APP_CONF, DEMO_DEPLOY_SH, DEMO_NGINX_LOCAL, DEMO_NGINX_SERVER, DEMO_RUN_SH_A, DEMO_RUN_SH_B, DEMO_SITE_CSS } from './fakeDemoFiles';

export interface FakeNode {
  name: string;
  path: string;
  isDir: boolean;
  isLink?: boolean;
  size: number;
  mtime: number;
  perm: number;
  content?: string;
}

export interface FakeSftpDeps {
  /** 세션 정보(없으면 undefined). */
  sessionOf: (id: string) => SessionInfo | undefined;
  /** 전송·복사 이벤트 발행. */
  emit: (event: 'transfer.update' | 'copyjob.update' | 'editor.request' | 'compare.request' | 'compare.progress', info?: unknown) => void;
  /** 백엔드 질문(ui.request) — 답(Reply 값)을 돌려준다. 없으면 질문하지 않는다. */
  ask?: (req: Record<string, unknown>) => Promise<unknown>;
}

const HOME = '/home/demo';
// 로컬 터미널의 파일 창(Windows 판, D195): 이 PC 의 폴더처럼 보이는 가짜 트리. 맥 브라우저(WebKit)로 열면 맥 폴더처럼(D212).
const LOCAL_SEP: '/' | '\\' = IS_MAC ? '/' : '\\';
const WIN_HOME = IS_MAC ? '/Users/demo' : 'C:\\Users\\demo';
/** 이 PC 쪽 경로를 홈에서부터 잇는다. */
const localPath = (...parts: string[]) => [WIN_HOME, ...parts].join(LOCAL_SEP);
const DAY = 86400000;
const MB = 1024 * 1024;

/** 한 파일 트리(서버 쪽 또는 이 PC 쪽). sep 은 경로 구분자. */
interface FakeFs {
  sep: '/' | '\\';
  home: string;
  nodes: Map<string, FakeNode>;
}

function nodeOf(dir: string, sep: string, name: string, over: Partial<FakeNode>): FakeNode {
  return { name, path: `${dir}${sep}${name}`, isDir: false, size: 0, mtime: Date.now(), perm: 0o644, ...over };
}

function seedTree(): Map<string, FakeNode> {
  const now = Date.now();
  const n = (name: string, over: Partial<FakeNode>) => nodeOf(HOME, '/', name, over);
  const nodes: FakeNode[] = [
    n('logs', { isDir: true, mtime: now - DAY, perm: 0o755 }),
    n('app.conf', { size: 2048, mtime: now - 3600000, content: 'port = 8080\nname = demo\n' }),
    n('shot.png', { size: 178 * 1024, mtime: new Date(2023, 10, 15).getTime() }),
    n('big.txt', { size: 600 * 1024, mtime: now - 7200000, content: 'x'.repeat(64) }),
    n('current', { isDir: true, isLink: true, mtime: now - DAY * 3, perm: 0o777 }),
  ];
  // 촬영 손잡이 __dtFakeRich(설명서 그림·영상): 서버 쪽에 파일을 더 둔다. 시험은 위 다섯 개를 기준으로 한다.
  if ((globalThis as Record<string, unknown>).__dtFakeRich) {
    nodes.push(
      n('releases', { isDir: true, mtime: now - DAY * 2, perm: 0o755 }),
      n('backup-2026-12-04.tar.gz', { size: 248 * MB, mtime: now - DAY }),
      n('deploy.sh', { size: DEMO_DEPLOY_SH.length, mtime: now - DAY * 3, perm: 0o755, content: DEMO_DEPLOY_SH }),
      n('nginx.conf', { size: DEMO_NGINX_SERVER.length, mtime: now - DAY * 9, content: DEMO_NGINX_SERVER }),
      // 폴더 비교 예시: 서버의 releases 와 이 PC 의 deploy.
      nodeOf(`${HOME}/releases`, '/', 'app.conf', { size: DEMO_APP_CONF.length, mtime: now - DAY * 2, content: DEMO_APP_CONF }),
      nodeOf(`${HOME}/releases`, '/', 'nginx.conf', { size: DEMO_NGINX_SERVER.length, mtime: now - DAY * 2, content: DEMO_NGINX_SERVER }),
      nodeOf(`${HOME}/releases`, '/', 'run.sh', { size: DEMO_RUN_SH_A.length, mtime: now - DAY * 2, perm: 0o755, content: DEMO_RUN_SH_A }),
      nodeOf(`${HOME}/releases`, '/', 'static', { isDir: true, mtime: now - DAY * 2, perm: 0o755 }),
      nodeOf(`${HOME}/releases/static`, '/', 'site.css', { size: DEMO_SITE_CSS.length, mtime: now - DAY * 2, content: DEMO_SITE_CSS }),
      nodeOf(`${HOME}/releases/static`, '/', 'logo.png', { size: 18 * 1024, mtime: now - DAY * 2 }),
      nodeOf(`${HOME}/logs`, '/', 'app.log', { size: 12 * MB, mtime: now - 600000 }),
      nodeOf(`${HOME}/logs`, '/', 'error.log', { size: 380 * 1024, mtime: now - 900000 }),
    );
  }
  const map = new Map<string, FakeNode>();
  map.set(HOME, { name: 'demo', path: HOME, isDir: true, size: 0, mtime: now, perm: 0o755 });
  for (const x of nodes) map.set(x.path, x);
  return map;
}

function seedWinTree(): Map<string, FakeNode> {
  const now = Date.now();
  const n = (dir: string, name: string, over: Partial<FakeNode>) => nodeOf(dir, LOCAL_SEP, name, over);
  const docs = localPath('Documents');
  const down = localPath('Downloads');
  const nodes: FakeNode[] = [
    n(WIN_HOME, 'Documents', { isDir: true, mtime: now - DAY * 4 }),
    n(WIN_HOME, 'Downloads', { isDir: true, mtime: now - 3600000 }),
    n(WIN_HOME, 'deploy', { isDir: true, mtime: now - DAY * 7 }),
    n(WIN_HOME, 'release-notes.md', { size: 47 * 1024, mtime: now - DAY * 2, content: '# release notes\n' }),
    n(docs, 'server-list.xlsx', { size: 64 * 1024, mtime: now - DAY * 5 }),
    n(docs, 'runbook.docx', { size: 220 * 1024, mtime: now - DAY * 12 }),
    n(down, 'app-1.8.2.tar.gz', { size: 86 * MB, mtime: now - 7200000 }),
    n(down, 'nginx.conf', { size: 5 * 1024, mtime: now - DAY, content: 'server {\n  listen 80;\n}\n' }),
    n(down, 'hotfix.patch', { size: 12 * 1024, mtime: now - 5400000, content: '--- a\n+++ b\n' }),
  ];
  // 촬영 손잡이 __dtFakeRich: 서버의 releases 와 견줄 이 PC 의 deploy 폴더, 서버 것과 조금 다른 nginx.conf.
  if ((globalThis as Record<string, unknown>).__dtFakeRich) {
    const dep = localPath('deploy');
    const st = localPath('deploy', 'static');
    const conf = nodes.find((x) => x.path === `${down}${LOCAL_SEP}nginx.conf`);
    if (conf) Object.assign(conf, { content: DEMO_NGINX_LOCAL, size: DEMO_NGINX_LOCAL.length });
    nodes.push(
      n(dep, 'app.conf', { size: DEMO_APP_CONF.length, mtime: now - DAY * 7, content: DEMO_APP_CONF }),
      n(dep, 'nginx.conf', { size: DEMO_NGINX_LOCAL.length, mtime: now - DAY * 7, content: DEMO_NGINX_LOCAL }),
      n(dep, 'run.sh', { size: DEMO_RUN_SH_B.length, mtime: now - DAY * 7, content: DEMO_RUN_SH_B }),
      n(dep, 'README.md', { size: 420, mtime: now - DAY * 7, content: '# deploy\n\nLocal working copy of the release files.\n' }),
      n(dep, 'static', { isDir: true, mtime: now - DAY * 7 }),
      n(st, 'site.css', { size: DEMO_SITE_CSS.length, mtime: now - DAY * 7, content: DEMO_SITE_CSS }),
    );
  }
  const map = new Map<string, FakeNode>();
  map.set(WIN_HOME, { name: 'demo', path: WIN_HOME, isDir: true, size: 0, mtime: now, perm: 0o755 });
  for (const x of nodes) map.set(x.path, x);
  return map;
}

/** 권한 문자열(drwxr-xr-x 형식). 첫 글자: 링크 l, 폴더 d, 그 외 -. */
export function permString(n: FakeNode): string {
  const first = n.isLink ? 'l' : n.isDir ? 'd' : '-';
  const bits = [0o400, 0o200, 0o100, 0o40, 0o20, 0o10, 0o4, 0o2, 0o1];
  const chars = 'rwxrwxrwx';
  return first + bits.map((b, i) => (n.perm & b ? chars[i] : '-')).join('');
}

function normalizeIn(fs: FakeFs, path: string): string {
  if (!path || path === '~') return fs.home;
  if (path.startsWith('~/') || path.startsWith('~\\')) return fs.home + fs.sep + path.slice(2);
  if (path.length > 3 && path.endsWith(fs.sep)) return path.slice(0, -1);
  return path;
}

const PNG_1x1 =
  'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==';

/**
 * 촬영 손잡이: window.__dtFakeTransferMs 가 있으면 전송·복사가 그 시간 동안 진행 막대를 채우며 끝난다(가짜 백엔드에서만).
 * window.__dtFakeDropAt(0~1)이 있으면 다음 끌어 놓기 복사 하나가 그 비율에서 "연결 끊김"으로 멈추고 받은 만큼 남긴다 —
 * 같은 파일을 같은 곳에 다시 놓으면 이어서 보낼지 묻는다(protocols.md §3 "이어 보내기", 사용법 영상 3회).
 */
function slowMs(): number {
  const v = Number((globalThis as Record<string, unknown>).__dtFakeTransferMs ?? 0);
  return Number.isFinite(v) && v > 0 ? v : 0;
}

export function createFakeSftp(deps: FakeSftpDeps): Record<string, (args: unknown[]) => unknown> {
  const remote: FakeFs = { sep: '/', home: HOME, nodes: seedTree() };
  const local: FakeFs = { sep: LOCAL_SEP, home: WIN_HOME, nodes: seedWinTree() };
  const tree = remote.nodes;
  let seq = 0;
  // 끊긴 복사가 남긴 받은 크기(대상 탭 제목|대상 경로 → 바이트)와 진행 중 작업의 멈추기.
  const partial = new Map<string, number>();
  const stops = new Map<string, () => void>();
  const lastJob = new Map<string, Record<string, unknown>>(); // 작업마다 마지막으로 보낸 정보(취소 때 그대로 실어 보낸다)

  const sshSession = (id: unknown): SessionInfo => {
    const info = deps.sessionOf(String(id));
    if (!info) throw new Error('세션을 찾을 수 없습니다');
    if (info.protocol === 'local') {
      if (info.state !== 'connected') throw new Error('연결되지 않았습니다');
      return info;
    }
    if (!info.canSftp || info.protocol !== 'ssh') throw new Error('SSH로 연결된 세션에서만 사용할 수 있습니다');
    if (info.state !== 'connected') throw new Error('연결되지 않았습니다');
    return info;
  };
  const fsOf = (info: SessionInfo): FakeFs => (info.protocol === 'local' ? local : remote);

  const need = (fs: FakeFs, path: string): FakeNode => {
    const n = fs.nodes.get(path);
    if (!n) throw new Error(`경로를 찾을 수 없습니다: ${path}`);
    return n;
  };

  const childrenOf = (fs: FakeFs, dir: string): FakeNode[] => {
    const prefix = dir.endsWith(fs.sep) ? dir : `${dir}${fs.sep}`;
    const out: FakeNode[] = [];
    for (const n of fs.nodes.values()) {
      if (n.path.startsWith(prefix) && !n.path.slice(prefix.length).includes(fs.sep) && n.path !== dir) out.push(n);
    }
    return out;
  };
  const parentOf = (fs: FakeFs, p: string) => p.slice(0, p.lastIndexOf(fs.sep)) || fs.sep;
  const baseOf = (fs: FakeFs, p: string) => p.slice(p.lastIndexOf(fs.sep) + 1);

  /** 진행을 단계로 나눠 보낸다(촬영 손잡이가 없으면 곧바로 끝). from 부터 시작, stopAt(바이트)에서 멈춘다. 돌려주는 값: 멈추기. */
  const progress = (total: number, step: (bytes: number, last: boolean) => void, from = 0, stopAt?: number, onStop?: (bytes: number) => void) => {
    const ms = slowMs();
    if (!ms) {
      step(total, true);
      return () => undefined;
    }
    const timers: ReturnType<typeof setTimeout>[] = [];
    const n = Math.max(4, Math.round(ms / 150));
    for (let i = 1; i <= n; i++) {
      const bytes = i === n ? total : Math.round(from + ((total - from) * i) / n);
      if (stopAt !== undefined && bytes >= stopAt) {
        timers.push(setTimeout(() => onStop?.(stopAt), Math.round((ms * i) / n)));
        break;
      }
      timers.push(setTimeout(() => step(bytes, i === n), Math.round((ms * i) / n)));
    }
    step(from, false);
    return () => timers.forEach(clearTimeout);
  };

  const transfer = (sessionId: string, name: string, direction: 'upload' | 'download', size: number, remotePath: string, localPath?: string) => {
    const id = `tr-${++seq}`;
    progress(size, (bytes, last) => deps.emit('transfer.update', { id, sessionId, name, direction, bytes, total: size, state: last ? 'done' : 'running', remotePath, localPath }));
    return id;
  };

  // 편집·비교 채널(fakeFiles.ts)이 쓰는 자리 찾기. 세션 id 가 demo- 로 시작하면 세션 없이 예시 트리를 가리킨다
  // (개발 서버에서 편집 창·비교 창 페이지를 따로 열 때 — 그 페이지에는 열린 세션이 없다).
  const place = (id: unknown, path: unknown): FakePlace => {
    const sid = String(id ?? '');
    const demo = sid.startsWith('demo-');
    const info = demo ? undefined : sshSession(id);
    const fs = demo ? (sid.startsWith('demo-local') ? local : remote) : fsOf(info!);
    const p = normalizeIn(fs, String(path ?? ''));
    return {
      sessionId: sid,
      title: info?.title ?? (fs === local ? ((globalThis as Record<string, unknown>).__dtFakeLang === 'ko' ? '이 PC' : 'This PC') : sid === 'demo-prod' ? 'web-prod-01' : 'web-stage-01'),
      local: fs === local,
      env: info?.env ?? (sid === 'demo-prod' ? 'prod' : undefined),
      sep: fs.sep,
      path: p,
      node: fs.nodes.get(p),
      children: (dir) => childrenOf(fs, dir),
      put: (node) => void fs.nodes.set(node.path, node),
    };
  };

  return {
    ...createFakeFiles({ place, emit: (event, info) => deps.emit(event, info) }),
    'sftp.home': ([id]) => fsOf(sshSession(id)).home,
    'sftp.list': ([id, path]) => {
      const fs = fsOf(sshSession(id));
      const p = normalizeIn(fs, String(path ?? ''));
      const dir = need(fs, p);
      if (!dir.isDir) throw new Error('폴더가 아닙니다');
      const entries = childrenOf(fs, p).map((n) => ({
        name: n.name,
        path: n.path,
        isDir: n.isDir,
        isLink: !!n.isLink,
        size: n.size,
        mtime: n.mtime,
        mode: n.perm,
        perm: permString(n),
      }));
      // 폴더 먼저, 그다음 이름 오름차순(대소문자 무시). spec/protocols.md §3 목록.
      entries.sort((a, b) => (a.isDir !== b.isDir ? (a.isDir ? -1 : 1) : a.name.toLowerCase().localeCompare(b.name.toLowerCase())));
      // 상위 폴더(맨 위면 자기 자신) — 패널의 위쪽 화살표가 쓴다.
      const up = parentOf(fs, p);
      return { path: p, parent: up.endsWith(':') ? `${up}\\` : up, entries };
    },
    'sftp.mkdir': ([id, path]) => {
      const fs = fsOf(sshSession(id));
      const p = normalizeIn(fs, String(path));
      if (fs.nodes.has(p)) throw new Error('이미 있습니다');
      need(fs, parentOf(fs, p));
      fs.nodes.set(p, { name: baseOf(fs, p), path: p, isDir: true, size: 0, mtime: Date.now(), perm: 0o755 });
      return undefined;
    },
    'sftp.rename': ([id, from, to]) => {
      const fs = fsOf(sshSession(id));
      const a = need(fs, normalizeIn(fs, String(from)));
      const dest = normalizeIn(fs, String(to));
      if (fs.nodes.has(dest)) throw new Error('같은 이름이 이미 있습니다');
      fs.nodes.delete(a.path);
      fs.nodes.set(dest, { ...a, path: dest, name: baseOf(fs, dest) });
      return undefined;
    },
    'sftp.remove': ([id, paths]) => {
      const fs = fsOf(sshSession(id));
      for (const raw of paths as string[]) {
        const p = normalizeIn(fs, raw);
        need(fs, p);
        for (const k of [...fs.nodes.keys()]) if (k === p || k.startsWith(`${p}${fs.sep}`)) fs.nodes.delete(k);
      }
      return undefined;
    },
    'sftp.chmod': ([id, path, mode]) => {
      const fs = fsOf(sshSession(id));
      need(fs, normalizeIn(fs, String(path))).perm = Number(mode) & 0o777;
      return undefined;
    },
    'sftp.upload': ([id, localPaths, remoteDir]) => {
      const info = sshSession(id);
      const fs = fsOf(info);
      const dir = normalizeIn(fs, String(remoteDir));
      need(fs, dir);
      const out: string[] = [];
      for (const lp of localPaths as string[]) {
        const name = lp.split(/[\\/]/).pop() ?? 'file';
        const size = local.nodes.get(lp)?.size ?? 1024;
        const dest = `${dir}${fs.sep}${name}`;
        fs.nodes.set(dest, { name, path: dest, isDir: false, size, mtime: Date.now(), perm: 0o644 });
        transfer(info.id, name, 'upload', size, dest, lp);
        out.push(dest);
      }
      return out;
    },
    // 터미널 셸의 현재 폴더(file-panel.md §2.6, D217): 가짜 백엔드에는 셸이 없어 늘 "모름" — 화면은 마지막으로 본 폴더로 넘어간다.
    'sftp.cwd': () => '',
    // 끌어 놓기 복사(file-panel.md §3): 세션 → 세션. 진행은 copyjob.update 로 창 맨 아래 복사 목록에 간다.
    'sftp.copy': ([srcId, paths, dstId, dir, overwrite]) => {
      const src = sshSession(srcId);
      const dst = sshSession(dstId);
      const sfs = fsOf(src);
      const dfs = fsOf(dst);
      const target = normalizeIn(dfs, String(dir ?? ''));
      need(dfs, target);
      const list = (paths as string[]).map((p) => need(sfs, normalizeIn(sfs, p)));
      // 서버 쪽 가짜 트리는 세션끼리 같이 쓰므로, 다른 서버로 보낼 때는 같은 이름이 있어도 다른 서버의 파일로 본다.
      const shared = sfs === dfs && src.id !== dst.id;
      const conflicts = shared ? [] : list.filter((n) => dfs.nodes.has(`${target}${dfs.sep}${n.name}`)).map((n) => n.name);
      if (conflicts.length && !overwrite) return { jobId: '', conflicts };
      const jobId = `cj-${++seq}`;
      const size = list.reduce((a, n) => a + (n.isDir ? 4 * MB : n.size), 0);
      const relay = src.protocol !== 'local' && dst.protocol !== 'local' && src.id !== dst.id;
      const total = relay ? size * 2 : size;
      const startedAt = Date.now();
      const job = {
        id: jobId, srcSession: src.id, srcTitle: src.title, srcDir: parentOf(sfs, list[0]?.path ?? sfs.home),
        dstSession: dst.id, dstTitle: dst.title, dstDir: target, name: list[0]?.name ?? '', count: list.length,
        files: list.length, filesDone: 0, bytes: 0, total, relay, phase: relay ? 'download' : dst.protocol === 'local' ? 'download' : 'upload', state: 'running', startedAt,
      };
      const send = (over: Record<string, unknown>) => {
        const info = { ...job, ...over };
        lastJob.set(jobId, info);
        deps.emit('copyjob.update', info);
      };
      const finish = () => {
        for (const n of list) dfs.nodes.set(`${target}${dfs.sep}${n.name}`, { ...n, path: `${target}${dfs.sep}${n.name}`, mtime: Date.now() });
        stops.delete(jobId);
        send({ bytes: total, filesDone: list.length, state: 'done', endedAt: Date.now() });
      };
      const key = `${dst.title}|${target}${dfs.sep}${list[0]?.name ?? ''}`;
      const run = (from: number, resumed: boolean) => {
        const g = globalThis as Record<string, unknown>;
        const dropAt = Number(g.__dtFakeDropAt ?? 0);
        delete g.__dtFakeDropAt;
        const stopAt = !relay && list.length === 1 && dropAt > 0 && dropAt < 1 ? Math.round(total * dropAt) : undefined;
        stops.set(jobId, progress(total, (bytes, last) => {
          if (!last) return send({ bytes, phase: relay && bytes >= size ? 'upload' : job.phase });
          if (!resumed) return finish();
          // 이어 보낸 파일은 바꾸기 전에 확인한다(phase verify).
          send({ bytes: total, phase: 'verify' });
          const t = setTimeout(finish, Math.min(1500, slowMs() / 3 || 0));
          stops.set(jobId, () => clearTimeout(t));
        }, from, stopAt, (bytes) => {
          stops.delete(jobId);
          partial.set(key, bytes);
          send({ bytes, state: 'error', error: 'connection lost (EOF)', endedAt: Date.now() });
        }));
      };
      const left = partial.get(key);
      if (left !== undefined && left > MB && left < total && deps.ask && !relay) {
        // 남은 임시 파일이 있다 — 이어서 보낼지 묻는다.
        send({ state: 'queued' });
        void deps.ask({ kind: 'resume', sessionTitle: dst.title, name: list[0].name, srcSize: total, dstSize: left, multi: list.length > 1 }).then((ans) => {
          const choice = (ans as { choice?: string } | null)?.choice;
          if (choice === 'resume') return run(Math.max(0, left - 10240), true);
          if (choice === 'fresh') {
            partial.delete(key);
            return run(0, false);
          }
          send({ state: 'error', error: '이어서 전송할지 정하지 않아 멈췄습니다. 남은 파일은 그대로 두었습니다', endedAt: Date.now() });
          return undefined;
        });
      } else run(0, false);
      if (left !== undefined && left <= MB) partial.delete(key);
      return { jobId, conflicts: [] };
    },
    'sftp.cancelCopy': ([jobId]) => {
      // 사용자가 취소하면 임시 파일을 지운다(이어 보내기 대상이 아니다).
      const stop = stops.get(String(jobId));
      if (!stop) return undefined;
      stop();
      stops.delete(String(jobId));
      deps.emit('copyjob.update', { ...lastJob.get(String(jobId)), id: String(jobId), state: 'canceled', endedAt: Date.now() });
      return undefined;
    },
    // 가짜 전송은 곧바로(또는 촬영 손잡이 시간 안에) 끝나므로 취소할 것이 없다.
    'sftp.cancelTransfer': () => undefined,
    // 로컬 파일 선택 대화상자는 가짜에서 항상 취소(빈 배열).
    'sftp.uploadPick': ([id]) => {
      sshSession(id);
      return [];
    },
    'sftp.download': ([id, paths, localDir]) => {
      const info = sshSession(id);
      const fs = fsOf(info);
      const dest = typeof localDir === 'string' && localDir ? localDir : localPath('Downloads');
      for (const raw of paths as string[]) {
        const n = need(fs, normalizeIn(fs, raw));
        transfer(info.id, n.name, 'download', n.size, n.path, `${dest}\\${n.name}`);
      }
      return dest;
    },
    'sftp.preview': ([id, path]) => {
      const fs = fsOf(sshSession(id));
      const n = need(fs, normalizeIn(fs, String(path)));
      if (n.isDir) return null;
      if (isImageName(n.name)) {
        // 20MB 이하 이미지만 미리보기(spec/protocols.md §3). 가짜 데이터는 1x1 PNG 로 대신한다.
        return n.size <= 20 * 1024 * 1024 ? { kind: 'image', data: PNG_1x1 } : null;
      }
      // 텍스트: 512KB 이하(NUL 없음). 가짜 트리에서는 content 가 있으면 텍스트로 본다.
      if (n.size > 512 * 1024 || n.content === undefined) return null;
      return { kind: 'text', data: n.content };
    },
    // 붙여넣기 원본: 클립보드 이미지·버퍼는 업로드 폴더에 새 이름으로, 파일 목록은 같은 이름으로 올린다(가짜 트리).
    'sftp.uploadForPrompt': ([id, origin]) => {
      const info = sshSession(id);
      const o = (origin ?? {}) as { kind?: string; paths?: string[]; name?: string };
      const dir = `${HOME}/.dariterm/uploads`;
      if (!tree.has(dir)) tree.set(dir, { name: 'uploads', path: dir, isDir: true, size: 0, mtime: Date.now(), perm: 0o700 });
      const names: string[] =
        o.kind === 'clipboardImage' ? ['clipboard.png']
        : o.kind === 'buffer' ? [o.name || 'buffer.bin']
        : (o.paths ?? []).map((p) => p.split(/[\/]/).pop() ?? 'file');
      const out: string[] = [];
      for (const name of names) {
        const remote = `${dir}/${name}`;
        tree.set(remote, { name, path: remote, isDir: false, size: 1024, mtime: Date.now(), perm: 0o600 });
        transfer(info.id, name, 'upload', 1024, remote, name);
        out.push(remote);
      }
      return out;
    },
    // 로컬 세션의 붙여넣기: 파일 목록은 원래 경로, 이미지·버퍼는 로컬 업로드 폴더에 저장한 경로를 돌려준다.
    'local.saveForPrompt': ([origin]) => {
      const o = (origin ?? {}) as { kind?: string; paths?: string[]; name?: string };
      if (o.kind === 'files') return o.paths ?? [];
      const name = o.kind === 'buffer' ? o.name || 'buffer.bin' : 'clipboard.png';
      return [localPath('.dariterm', 'uploads', name)];
    },
    'sftp.edit': ([id, path]) => {
      const info = sshSession(id);
      const fs = fsOf(info);
      const n = need(fs, normalizeIn(fs, String(path)));
      return IS_MAC ? `/private/var/folders/xx/T/dariterm-edit/demo/${n.name}` : `C:\\Users\\demo\\AppData\\Local\\Temp\\dariterm-edit\\demo\\${n.name}`;
    },
  };
}

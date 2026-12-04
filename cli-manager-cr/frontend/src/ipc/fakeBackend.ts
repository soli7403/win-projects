// 개발·테스트용 가짜 백엔드. 백엔드 없이 화면을 띄우기 위한 것이며 운영 빌드에서는 불리지 않는다.
// 데이터는 모두 가짜(예시 이름·주소)이고 메모리에만 있다. 채널 동작은 spec/ipc.md §2 를 따른다.
import type { Backend, EventHandler, EventName } from './backend';
import type { CredMeta, SessionInfo, Store, VaultStatus } from './types';
import { DEFAULT_SETTINGS } from '../lib/defaults';
import { createFakeSftp } from './fakeSftp';
import { OS_PROBE_COMMAND } from '../lib/osProbe';

const RECOVERY_ALPHABET = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789';

function randomCode(): string {
  const chars: string[] = [];
  for (let i = 0; i < 24; i++) {
    chars.push(RECOVERY_ALPHABET[Math.floor(Math.random() * RECOVERY_ALPHABET.length)]);
  }
  const s = chars.join('');
  return [0, 4, 8, 12, 16, 20].map((i) => s.slice(i, i + 4)).join('-');
}

function seedStore(): Store {
  const now = Date.now();
  return {
    version: 1,
    groups: [
      { id: 'g-prod', parentId: null, name: 'Production', env: 'prod', sort: 0 },
      { id: 'g-lab', parentId: null, name: 'Lab', sort: 1 },
      // 하위 폴더: 사이드바 점선 트리(D71)를 개발 서버에서 볼 수 있게 한다.
      { id: 'g-lab-net', parentId: 'g-lab', name: 'Network', sort: 2 },
    ],
    hosts: [
      mkHost('h-1', 'g-prod', 'web-prod-01', 'ssh', '10.0.0.11', 22, 'deploy', now - 1000),
      mkHost('h-2', 'g-prod', 'db-prod-01', 'ssh', '10.0.0.21', 2222, 'dba', now - 5000),
      mkHost('h-3', 'g-lab-net', 'lab-box', 'ssh', 'lab.example.test', 22, 'student', now - 9000),
      mkHost('h-4', null, 'switch-core', 'telnet', '192.168.1.1', 23, 'admin', now - 20000),
    ],
    snippets: [{ id: 's-1', name: '디스크 사용량', body: 'df -h', sendEnter: true }],
    knownHosts: [],
    settings: { ...DEFAULT_SETTINGS },
  };
}

/** 즉석 접속의 제목(실제 백엔드: 로컬은 "로컬 터미널", 사용자가 있으면 사용자@주소). */
function adhocTitle(a: { host: string; username?: string; protocol?: string }): string {
  if (a.protocol === 'local') return '로컬 터미널';
  return a.username ? `${a.username}@${a.host}` : a.host;
}

/** 즉석 접속의 대상 문자열(실제 백엔드: 사용자@주소:포트, 로컬은 "로컬 · 폴더"). */
function adhocTarget(a: { host: string; username?: string; port?: number; protocol?: string; cwd?: string }): string {
  if (a.protocol === 'local') return `로컬 · ${a.cwd || '~'}`;
  const port = a.port ?? (a.protocol === 'telnet' ? 23 : 22);
  return `${a.username ? a.username + '@' : ''}${a.host}:${port}`;
}

function effEnv(h: Store['hosts'][number]): SessionInfo['env'] {
  if (h.env) return h.env;
  return undefined;
}

function effColor(h: Store['hosts'][number]): string | undefined {
  return h.color;
}

function mkHost(
  id: string,
  groupId: string | null,
  alias: string,
  protocol: 'ssh' | 'telnet',
  host: string,
  port: number,
  username: string,
  lastUsedAt: number,
): Store['hosts'][number] {
  return {
    id,
    groupId,
    alias,
    protocol,
    host,
    port,
    username,
    authType: 'password',
    tags: [],
    encoding: 'utf-8',
    termType: 'xterm-256color',
    keepaliveSec: 30,
    forwards: [],
    lastUsedAt,
    sort: lastUsedAt,
  };
}

type Handler = (args: unknown[]) => unknown | Promise<unknown>;

// 흉내 터미널(개발 서버 전용, 실제 연결 아님): 프롬프트와 몇몇 명령의 고정 출력.
const DEMO_PROMPT = '\x1b[32mdeploy@web-prod-01\x1b[0m:\x1b[34m~\x1b[0m$ ';
const DEMO_OUTPUT: Record<string, string> = {
  'uptime -p': 'up 5 weeks, 6 days, 3 hours, 12 minutes',
  'df -h': [
    'Filesystem      Size  Used Avail Use% Mounted on',
    '/dev/sda1        80G   31G   46G  41% /',
    'tmpfs           3.9G     0  3.9G   0% /dev/shm',
    '/dev/sdb1       200G  122G   68G  65% /var/lib/app',
  ].join('\r\n'),
  'systemctl is-active nginx': '\x1b[32mactive\x1b[0m',
};

export function createFakeBackend(): Backend {
  let store: Store = seedStore();
  let vault = { initialized: false, unlocked: false, password: '', recoveryCode: '' };
  const creds: CredMeta[] = [{ id: 'c-1', name: '배포 계정', kind: 'password', username: 'deploy', updatedAt: Date.now() }];
  const listeners = new Map<EventName, Set<EventHandler>>();
  const sessions = new Map<string, SessionInfo>();
  const lines = new Map<string, string>(); // 세션별 입력 중인 줄(흉내 터미널)
  let seq = 0;

  let monSlots: { slot: number; sessionId: string; title: string; target: string; serverKey: string; state: string }[] = [];
  const monSamples = new Map<string, { t: number; cpu: number; mem: number }[]>();
  let monTimer: ReturnType<typeof setInterval> | undefined;
  let monWindowOpen = false;
  // 표본은 칸마다 기준값 둘레를 오르내리는 흐름으로 만든다(화면·그림이 실제처럼 보이게). 가끔 CPU 가 튄다.
  const monWalk = new Map<string, { cpu: number; mem: number; base: number }>();
  const monNext = (sid: string, slot: number, t: number) => {
    const w = monWalk.get(sid) ?? { cpu: 18 + slot * 9, mem: 38 + slot * 6, base: 18 + slot * 9 };
    w.cpu += (w.base - w.cpu) * 0.12 + (Math.random() - 0.5) * 9 + (Math.random() < 0.03 ? 35 : 0);
    w.cpu = Math.min(97, Math.max(2, w.cpu));
    w.mem = Math.min(92, Math.max(15, w.mem + (Math.random() - 0.48) * 1.2));
    monWalk.set(sid, w);
    return { t, cpu: Math.round(w.cpu * 10) / 10, mem: Math.round(w.mem * 10) / 10 };
  };
  // 통합 로그(D188) 흉내: 칸 목록만 관리하고, 받은 줄을 이름을 붙여 mlog.lines 로 돌려준다(가짜 백엔드엔 창이 하나라 그 창으로 간다).
  let mlogSlots: { sessionId: string; label: string; title: string; target: string; color?: string; env?: string; since: number }[] = [];
  let mlogOpen = false;
  let mlogSeq = 0;
  let mlogRecording = '';
  const mlogState = () => ({ slots: mlogSlots, max: 4, recording: mlogRecording });
  const mlogSend = (lines: unknown[][]) => emit('mlog.lines', { seq: ++mlogSeq, lines });
  // 백엔드는 세션 출력을 읽는 즉시 줄로 나눈다(D190) — 가짜에서는 session.data 를 보낼 때 줄바꿈으로만 나눠 흉내 낸다.
  const mlogFeed = (sid: string, text: string) => {
    const slot = mlogSlots.find((m) => m.sessionId === sid);
    if (!slot) return;
    const lines = text.split(/\r?\n/).slice(0, -1).map((l) => [sid, Date.now(), l.replace(/\x1b\[[0-9;?]*[A-Za-z]/g, ''), '', slot.label]);
    if (lines.length) mlogSend(lines);
  };
  const emit = (event: EventName, ...args: unknown[]) => {
    listeners.get(event)?.forEach((h) => h(...args));
    // 세션 전송량 흉내(D160): 실제 백엔드는 1초마다 묶어 보내지만 가짜는 출력·입력 때마다 곧바로 보낸다.
    if (event === 'session.data') {
      countTraffic(String(args[0]), String(args[1] ?? ''), '');
      mlogFeed(String(args[0]), String(args[1] ?? ''));
    }
  };
  const traffic = new Map<string, { in: number; out: number }>();
  const byteLength = (s: string) => new TextEncoder().encode(s).length;
  function countTraffic(id: string, received: string, sent: string) {
    if (!sessions.has(id)) return;
    const cur = traffic.get(id) ?? { in: 0, out: 0 };
    const next = { in: cur.in + byteLength(received), out: cur.out + byteLength(sent) };
    traffic.set(id, next);
    listeners.get('session.traffic')?.forEach((h) => h({ [id]: next }));
  }

  const vaultStatus = (): VaultStatus => ({
    initialized: vault.initialized,
    unlocked: vault.unlocked,
    osUnlockAvailable: true,
    osUnlockEnabled: false,
  });

  // 폴더의 환경·색은 서버 쪽 값이 없을 때 상속한다(가짜 백엔드 단순 구현).
  const groupOf = (h: Store['hosts'][number]) => store.groups.find((g) => g.id === h.groupId);
  const handlers: Record<string, Handler> = {
    'store.get': () => structuredClone(store),
    'store.patch': ([patch]) => {
      store = { ...store, ...(patch as object) } as Store;
      return undefined;
    },
    'vault.status': () => vaultStatus(),
    'vault.setup': ([pw]) => {
      if (vault.initialized) throw new Error('이미 앱 잠금 비밀번호가 설정되어 있습니다');
      vault = { initialized: true, unlocked: true, password: String(pw), recoveryCode: randomCode() };
      emit('vault.changed', true);
      return { recoveryCode: vault.recoveryCode };
    },
    'vault.unlock': ([pw]) => {
      if (!vault.initialized) return false;
      const ok = String(pw) === vault.password;
      if (ok) {
        vault.unlocked = true;
        emit('vault.changed', true);
      }
      return ok;
    },
    'vault.unlockOs': () => false,
    'vault.recover': ([code, pw]) => {
      if (String(code).toUpperCase() !== vault.recoveryCode) return false;
      vault.password = String(pw);
      vault.unlocked = true;
      emit('vault.changed', true);
      return true;
    },
    'vault.lock': () => {
      vault.unlocked = false;
      emit('vault.changed', false);
      return undefined;
    },
    'vault.changePassword': ([cur, next]) => {
      if (String(cur) !== vault.password) return false;
      vault.password = String(next);
      return true;
    },
    'vault.setOsUnlock': () => undefined,
    'cred.list': () => creds.map((c) => ({ ...c })),
    'cred.get': () => {
      if (!vault.unlocked) throw new Error('앱이 잠겨 있습니다');
      return null;
    },
    // 실제 백엔드와 같은 규칙: id 가 없으면 새로 만든다, 빠진 필드는 기존 값 유지, 빈 사용자 이름은 지운다.
    'cred.save': ([input]) => {
      const i = (input ?? {}) as { id?: string; name?: string; kind?: 'password' | 'key'; username?: string | null };
      const existing = i.id ? creds.find((c) => c.id === i.id) : undefined;
      const meta: CredMeta = {
        id: existing?.id ?? i.id ?? `c-${Date.now()}-${creds.length}`,
        name: i.name || existing?.name || '새 계정',
        kind: i.kind || existing?.kind || 'password',
        updatedAt: Date.now(),
      };
      const username = i.username === undefined || i.username === null ? existing?.username : i.username;
      if (username) meta.username = username;
      const at = creds.findIndex((c) => c.id === meta.id);
      if (at >= 0) creds.splice(at, 1);
      creds.push(meta);
      return { ...meta };
    },
    'cred.remove': ([id]) => {
      const at = creds.findIndex((c) => c.id === String(id));
      if (at >= 0) creds.splice(at, 1);
      return undefined;
    },
    'app.info': () => ({ version: '0.1.0-dev', platform: 'windows', dataDir: '(가짜 데이터)', domainJoined: false }),
    // 가짜 라이선스 확인: "DT1.test" 만 유효(개발·테스트용). 실제 확인은 백엔드 internal/license.
    'license.check': ([key]) => {
      const k = String(key ?? '').replace(/\s+/g, '');
      if (!k) return { state: 'none' };
      if (k === 'DT1.test') return { state: 'valid', id: 'DT-TEST-0001', org: 'ACME', seats: 5, maxMajor: 1, exp: '' };
      return { state: 'invalid' };
    },
    'app.openExternal': () => undefined,
    'app.toggleFullScreen': () => undefined,
    'app.titlebar': () => undefined,
    // 파일 선택 대화상자는 가짜에서 항상 취소(null)다.
    'dialog.chooseDir': () => null,
    'dialog.readKeyFile': () => null,
    'local.shells': () => [{ path: 'pwsh.exe', label: 'PowerShell 7' }],
    'local.tmuxAvailable': () => false,
    'serial.list': () => [],
    'sync.status': () => ({ configured: false, gitAvailable: true }),
    'update.status': () => null,
    'session.open': ([args]) => {
      const a = (args ?? {}) as { hostId?: string; adhoc?: { host: string; username?: string; port?: number; protocol?: 'ssh' | 'telnet' | 'local'; cwd?: string } };
      const host = a.hostId ? store.hosts.find((h) => h.id === a.hostId) : undefined;
      if (!host && !a.adhoc) throw new Error('서버를 찾을 수 없습니다');
      const id = `s-${++seq}`;
      const info: SessionInfo = host
        ? {
            id, hostId: host.id, title: host.alias, protocol: host.protocol,
            target: `${host.username ? host.username + '@' : ''}${host.host}:${host.port}`, env: effEnv(host) ?? groupOf(host)?.env, color: effColor(host) ?? groupOf(host)?.color, state: 'connecting', canSftp: host.protocol === 'ssh',
          }
        : {
            id, hostId: null, title: adhocTitle(a.adhoc!), protocol: a.adhoc!.protocol ?? 'ssh',
            target: adhocTarget(a.adhoc!), state: 'connecting', canSftp: (a.adhoc!.protocol ?? 'ssh') === 'ssh',
          };
      sessions.set(id, info);
      // 접속은 약 30ms 뒤에 시작한다(spec/ipc.md §2). 가짜 백엔드는 곧바로 연결됨으로 보낸다.
      setTimeout(() => {
        const s = { ...info, state: 'connected' as const, connectedAt: Date.now() };
        sessions.set(id, s);
        emit('session.state', s);
        // 화면 확인·설명서 그림용 흉내 출력(실제 연결 아님).
        emit('session.data', id, 'Welcome to Ubuntu 24.04 LTS (demo)\r\n\r\n' + DEMO_PROMPT);
      }, 30);
      return info;
    },
    'session.close': ([id]) => {
      sessions.delete(String(id));
      traffic.delete(String(id));
      return undefined;
    },
    'session.reconnect': () => undefined,
    // SSH 키(D162): 만들면 키 계정을 더하고, 공개 키는 고정된 시험용 값이다.
    'key.generate': ([input]) => {
      const i = (input ?? {}) as { name?: string; type?: string };
      if (!i.name?.trim()) throw new Error('키 이름을 입력하세요');
      const meta: CredMeta = { id: `k-${Date.now()}-${creds.length}`, name: i.name.trim(), kind: 'key', updatedAt: Date.now() };
      creds.push(meta);
      const kind = i.type === 'rsa' ? 'ssh-rsa' : 'ssh-ed25519';
      return { cred: { ...meta }, publicKey: `${kind} AAAAC3NzaC1lZDI1NTE5AAAAIFAKEKEYFORTESTS user@pc`, fingerprint: 'SHA256:fakeFingerprintForTests' };
    },
    'key.matchFile': () => '',
    'key.publicKey': () => ({ publicKey: 'ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIFAKEKEYFORTESTS user@pc', fingerprint: 'SHA256:fakeFingerprintForTests' }),
    'key.install': () => ({ status: 'added', fingerprint: 'SHA256:fakeFingerprintForTests' }),
    // 시리얼 도구(D163·D164): 화면 확인용으로 상태만 바꾼다.
    'session.setHexView': () => undefined,
    'session.sendHex': ([, text]) => String(text ?? '').split(/[\s,]+/).filter(Boolean).length,
    'session.xmodemSend': () => false,
    'session.xmodemReceive': () => false,
    'session.xmodemCancel': () => undefined,
    'session.ack': () => undefined,
    'session.forwards': () => [],
    // 서버 모니터링(D183) 흉내: 칸을 넣으면 1초마다 가짜 표본을 monitor.sample 로 보낸다.
    // 붙은 쪽은 화면 확인 스크립트가 window.__dtFakeDock 으로 정할 수 있다(가짜 백엔드에서만).
    'monitor.list': () => ({ interval: 5, dock: String((globalThis as Record<string, unknown>).__dtFakeDock ?? ''), slots: monSlots.map((m) => ({ ...m, samples: monSamples.get(m.sessionId) ?? [] })) }),
    'monitor.add': ([id]) => {
      const sid = String(id);
      const s = sessions.get(sid);
      if (!s) throw new Error('세션이 없습니다');
      const key = s.hostId ? `host:${s.hostId}` : `target:${s.target.toLowerCase()}`;
      const have = monSlots.find((m) => m.sessionId === sid || m.serverKey === key);
      if (have) return { slot: have.slot, already: true, title: have.title };
      const used = new Set(monSlots.map((m) => m.slot));
      const slot = [0, 1, 2, 3, 4, 5].find((i) => !used.has(i));
      if (slot === undefined) return { slot: -1, full: true };
      monSlots.push({ slot, sessionId: sid, title: s.title, target: s.target, serverKey: key, state: 'running' });
      monSamples.set(sid, []);
      emit('monitor.state', monSlots);
      // 화면 촬영 스크립트가 window.__dtFakeMonHistoryMin(분)을 정하면 그만큼 지난 기록을 5초 간격으로 미리 채운다(가짜 백엔드에서만).
      const histMin = Number((globalThis as Record<string, unknown>).__dtFakeMonHistoryMin ?? 0);
      for (let tPast = Date.now() - histMin * 60_000; histMin > 0 && tPast < Date.now(); tPast += 5000) {
        const sample = monNext(sid, slot, tPast);
        monSamples.get(sid)?.push(sample);
        emit('monitor.sample', sid, sample);
      }
      monWindowOpen = true;
      emit('monitor.window', { open: true });
      if (!monTimer) {
        monTimer = setInterval(() => {
          for (const m of monSlots) {
            const sample: { t: number; cpu: number; mem: number; disk?: { mounts: { mount: string; pct: number; sizeKb: number; freeKb: number }[] } } = monNext(m.sessionId, m.slot, Date.now());
            // 디스크 용량 흉내: 칸마다 다른 사용률(보통·주황·빨강을 보이게)
            if ((monSamples.get(m.sessionId)?.length ?? 0) % 10 === 0) {
              const top = [58, 84, 93][m.slot % 3];
              sample.disk = { mounts: [{ mount: m.slot % 3 === 0 ? '/' : '/var', pct: top, sizeKb: 52403200, freeKb: Math.round(52403200 * (1 - top / 100)) }, { mount: '/boot', pct: 39, sizeKb: 1038336, freeKb: 638336 }] };
            }
            monSamples.get(m.sessionId)?.push(sample);
            emit('monitor.sample', m.sessionId, sample);
          }
        }, 1000);
      }
      return { slot };
    },
    'monitor.remove': ([id]) => {
      monSlots = monSlots.filter((m) => m.sessionId !== String(id));
      emit('monitor.state', monSlots);
    },
    'monitor.window': ([op]) => {
      if (op === 'open') monWindowOpen = true;
      if (op === 'close') {
        monWindowOpen = false;
        monSlots = [];
        emit('monitor.state', monSlots);
      }
      if (op !== 'status') emit('monitor.window', { open: monWindowOpen });
      return { open: monWindowOpen, count: monSlots.length };
    },
    'monitor.export': () => null,
    'mlog.list': () => ({ ...mlogState(), dock: '' }),
    'mlog.add': ([id]) => {
      const sid = String(id);
      const s = sessions.get(sid);
      if (!s) throw new Error('세션이 없습니다');
      if (mlogSlots.some((m) => m.sessionId === sid)) return { already: true };
      if (mlogSlots.length >= 4) return { full: true };
      const same = mlogSlots.filter((m) => m.title === s.title).length;
      const label = same ? `${s.title} (${same + 1})` : s.title;
      mlogSlots = [...mlogSlots, { sessionId: sid, label, title: s.title, target: s.target, color: s.color, env: s.env, since: Date.now() }];
      if (!mlogOpen) {
        mlogOpen = true;
        emit('mlog.window', { open: true });
      }
      emit('mlog.state', mlogState());
      mlogSend([[sid, Date.now(), `— ${label} 모으기 시작 —`, 'start', label]]);
      return { ok: true };
    },
    'mlog.remove': ([id]) => {
      const slot = mlogSlots.find((m) => m.sessionId === String(id));
      if (!slot) return undefined;
      mlogSlots = mlogSlots.filter((m) => m !== slot);
      emit('mlog.state', mlogState());
      mlogSend([[slot.sessionId, Date.now(), `— ${slot.label} 빠짐 —`, 'end', slot.label]]);
      return undefined;
    },
    'mlog.ack': () => undefined,
    'mlog.window': ([op]) => {
      if (op === 'open') mlogOpen = true;
      if (op === 'close') {
        mlogOpen = false;
        mlogSlots = [];
        mlogRecording = '';
        emit('mlog.state', mlogState());
      }
      if (op !== 'status') emit('mlog.window', { open: mlogOpen });
      return { open: mlogOpen, count: mlogSlots.length };
    },
    'mlog.focus': ([id]) => {
      if (!sessions.has(String(id))) return false;
      emit('mlog.focus', { sessionId: String(id) });
      return true;
    },
    'mlog.record': ([op]) => {
      mlogRecording = op === 'start' ? 'C:\Users\demo\Documents\merged-log.log' : '';
      emit('mlog.state', mlogState());
      return mlogRecording;
    },
    'mlog.saveBegin': () => null,
    'mlog.saveChunk': () => undefined,
    'mlog.saveEnd': () => null,
    'app.heartbeat': () => undefined,
    // 화면 촬영용(스토어 스크린샷·설명서 그림): 세션이 서버에서 출력을 받은 것처럼 흘려 넣는다 — 터미널과 통합 로그에 함께 간다.
    // 가짜 백엔드에만 있다(실제 앱에는 이 채널이 없다).
    'demo.sessionData': ([id, text]) => {
      emit('session.data', String(id), String(text ?? ''));
      return undefined;
    },
    // 화면 촬영용: 통합 로그 창에 줄을 시각을 정해 보낸다([세션 id, 시각(ms), 글] 목록 — 이름은 칸에서 찾는다). 가짜 백엔드에만 있다.
    'demo.mlogLines': ([list]) => {
      const rows = (Array.isArray(list) ? list : []) as [string, number, string][];
      mlogSend(rows.map(([sid, at, text]) => [sid, at, text, '', mlogSlots.find((m) => m.sessionId === sid)?.label ?? sid]));
      return undefined;
    },
    // 서버 OS 읽기(D178) 흉내: 지금 창에 명령과 결과를 보이고, 저장된 서버면 서버 항목의 os 에 저장한다.
    'session.readOs': ([id]) => {
      const s = sessions.get(String(id));
      if (!s || s.state !== 'connected') throw new Error('연결되어 있지 않습니다');
      const os = { name: 'Ubuntu 24.04', detail: 'Ubuntu 24.04 LTS · Linux 6.8.0-45-generic x86_64', readAt: Date.now() };
      emit('session.data', s.id, `${OS_PROBE_COMMAND}\r\n__DT_OS_B__\r\nNAME="Ubuntu"\r\nVERSION_ID="24.04"\r\nPRETTY_NAME="Ubuntu 24.04 LTS"\r\nLinux 6.8.0-45-generic x86_64\r\n__DT_OS_E__\r\n` + DEMO_PROMPT);
      const next = { ...s, remoteOs: os.name };
      sessions.set(s.id, next);
      emit('session.state', next);
      if (s.hostId) {
        store.hosts = store.hosts.map((h) => (h.id === s.hostId ? { ...h, os } : h));
        emit('store.changed');
      }
      return os;
    },
    'clip.writeText': () => undefined,
    'clip.readText': () => '',
    'clip.info': () => ({ type: 'empty' }),
    'clip.hasImage': () => false,
    // C1 화면(설정·가져오기·동기화·백업·업데이트)용 가짜 응답. 가짜 데이터만 쓴다.
    'app.resetWindow': () => undefined,
    'app.openLogs': () => undefined,
    // 실제 백엔드 응답 모양(spec/ipc.md "가져오기 후보 객체"): 서버 정보는 host 객체 안에 있다.
    'import.scan': () => [
      { source: 'putty', name: 'prod-web02', host: { alias: 'prod-web02', protocol: 'ssh', host: '10.1.1.2', port: 22, username: 'ubuntu', authType: 'password', keepaliveSec: 30 } },
      { source: 'ssh-config', name: 'bastion', host: { alias: 'bastion', protocol: 'ssh', host: '203.0.113.9', port: 22, username: 'ec2-user', authType: 'key', keepaliveSec: 30 }, keyFile: '~/.ssh/bastion.pem' },
      { source: 'putty', name: 'serial-lab', host: { alias: 'serial-lab', protocol: 'serial', host: '', port: 0, authType: 'password', serial: { path: '/dev/ttyUSB0', baudRate: 115200 } } },
      { source: 'securecrt', name: 'gw_tunneling', folderPath: ['lab', 'tunnel'], host: { alias: 'gw_tunneling', protocol: 'ssh', host: '203.0.113.5', port: 22, username: 'ops', authType: 'password', keepaliveSec: 30 } },
    ],
    'import.scanXshell': () => [
      { source: 'xshell', name: 'db01', folderPath: ['LAB', 'DB'], host: { alias: 'db01', protocol: 'ssh', host: '10.0.0.21', port: 22, username: 'ops', authType: 'password', keepaliveSec: 60, notes: 'lab db' } },
    ],
    'import.scanSecureCrt': () => [
      { source: 'securecrt', name: 'web01', folderPath: ['MDS'], host: { alias: 'web01', protocol: 'ssh', host: '10.0.0.13', port: 22, username: 'ops', authType: 'password', keepaliveSec: 30 } },
    ],
    'import.scanAws': () => [
      { source: 'aws', name: 'app-01', host: { alias: 'app-01', protocol: 'ssh', host: '10.0.3.5', port: 22, username: 'ubuntu', authType: 'key', keepaliveSec: 30 }, jumpVia: '203.0.113.9', note: 'ap-northeast-2 · 키 파일 없음: app.pem' },
    ],
    'import.apply': ([list]) => ({ hosts: Array.isArray(list) ? list.length : 0, keys: 0, skipped: [] }),
    'sync.run': () => ({ state: 'ok', lastSync: Date.now(), changed: false }),
    'update.check': () => ({ status: 'latest' }),
    'update.install': () => ({ started: false }),
    'backup.export': () => false,
    'backup.import': () => false,
    // SFTP 채널(fakeSftp.ts). 세션 목록은 이 파일의 sessions 를 그대로 쓴다.
    ...createFakeSftp({
      sessionOf: (id) => sessions.get(id),
      emit: (event, info) => emit(event, info),
    }),
  };

  return {
    async invoke(channel, args = []) {
      const h = handlers[channel];
      if (!h) throw new Error(`구현되지 않은 채널: ${channel}`);
      return (await h(args)) as any;
    },
    termInput(sessionId, text) {
      countTraffic(sessionId, '', text);
      // 가짜 백엔드는 입력을 그대로 되돌려 준다(에코). Enter 면 몇몇 명령에 흉내 출력을 내고 프롬프트를 다시 보인다(스크린샷용).
      for (const ch of text) {
        if (ch !== '\r') {
          lines.set(sessionId, (lines.get(sessionId) ?? '') + ch);
          emit('session.data', sessionId, ch);
          continue;
        }
        const szCmd = (lines.get(sessionId) ?? '').trim();
        lines.set(sessionId, '');
        const szOut = szCmd === '' ? '' : (DEMO_OUTPUT[szCmd] ?? `${szCmd}: command not found (demo)`) + '\r\n';
        emit('session.data', sessionId, '\r\n' + szOut + DEMO_PROMPT);
      }
    },
    termResize() {
      /* 가짜 백엔드: 크기 변경은 무시 */
    },
    reply() {
      /* 가짜 백엔드: ui.request 를 만들지 않으므로 답할 것이 없다 */
    },
    on(event, handler) {
      let set = listeners.get(event);
      if (!set) {
        set = new Set();
        listeners.set(event, set);
      }
      set.add(handler);
      return () => set!.delete(handler);
    },
  };
}

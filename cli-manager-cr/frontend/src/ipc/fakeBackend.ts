// 개발·테스트용 가짜 백엔드. 백엔드 없이 화면을 띄우기 위한 것이며 운영 빌드에서는 불리지 않는다.
// 데이터는 모두 가짜(예시 이름·주소)이고 메모리에만 있다. 채널 동작은 spec/ipc.md §2 를 따른다.
import type { Backend, EventHandler, EventName } from './backend';
import type { CredMeta, ForwardInfo, SessionInfo, Store, VaultStatus } from './types';
import type { ImportCandidate } from './c1types';
import { DEFAULT_SETTINGS } from '../lib/defaults';
import { createFakeSftp } from './fakeSftp';
import { OS_PROBE_COMMAND } from '../lib/osProbe';
import { t } from '../i18n';
import { IS_MAC } from '../lib/keys';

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
    // 촬영 손잡이 __dtFakeLang: 따로 여는 창(편집 창·비교 창)의 도움말 그림을 그 언어로 찍는다(help-capture).
    settings: { ...DEFAULT_SETTINGS, ...(typeof (globalThis as Record<string, unknown>).__dtFakeLang === 'string' ? { language: String((globalThis as Record<string, unknown>).__dtFakeLang) } : {}) },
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

// 흉내 터미널(개발 서버 전용, 실제 연결 아님): 세션마다 프롬프트와 몇몇 명령의 출력.
// 설명서 그림·사용법 영상(Windows 판, D195)에서 창마다 다른 서버처럼 보이게 서버 이름으로 값을 조금씩 바꾼다.
const DEMO_PROMPT = '\x1b[32mdeploy@web-prod-01\x1b[0m:\x1b[34m~\x1b[0m$ ';

/** 이름에서 0~(n-1) 의 고정된 수(창마다 다른 값을 늘 같게). */
function seedOf(name: string, n: number): number {
  // 씨앗·곱수는 예시 서버(web-prod-01·02, api-prod-01, db-prod-01, app-prod-01)가 서로 다른 값을 받게 고른 것.
  let h = 86;
  for (const c of name) h = (h * 131 + c.charCodeAt(0)) >>> 0;
  return h % n;
}

/** 세션 정보로 프롬프트를 만든다. 로컬은 PowerShell(맥 브라우저면 zsh), 나머지는 사용자@서버. */
function promptFor(info: { protocol: string; title: string; target: string }): string {
  if (info.protocol === 'local') return IS_MAC ? 'demo@MacBook-Pro ~ % ' : 'PS C:\\Users\\demo> ';
  const user = /^([^@:]+)@/.exec(info.target)?.[1] ?? 'ops';
  const host = info.title.includes('@') ? info.title.split('@').pop()! : info.title;
  return `\x1b[32m${user}@${host}\x1b[0m:\x1b[34m~\x1b[0m$ `;
}

function bannerFor(info: { protocol: string; title: string; remoteOs?: string }): string {
  if (info.protocol === 'local') return IS_MAC ? 'Last login: Thu Dec  4 09:12:03 on ttys000\r\n' : 'PowerShell 7.5.4\r\n\r\n';
  if (info.protocol === 'telnet') return `\r\n${info.title} login successful\r\n\r\n`;
  const s = seedOf(info.title, 9);
  const last = `Last login: Thu Dec  4 0${s}:1${s}:3${s} 2026 from 192.0.2.${10 + s}\r\n`;
  // Rocky 서버(예시 데이터의 os)는 Rocky 의 로그인 안내로.
  if (info.remoteOs?.startsWith('Rocky')) return `Activate the web console with: systemctl enable --now cockpit.socket\r\n\r\n${last}`;
  return `Welcome to Ubuntu 24.04.1 LTS (GNU/Linux 6.8.0-45-generic x86_64)\r\n\r\n${last}`;
}

/** 명령 하나의 흉내 출력. 모르는 명령이면 undefined. */
function demoOutput(cmd: string, info: { protocol: string; title: string }): string | undefined {
  const s = seedOf(info.title, 7);
  if (info.protocol === 'local') {
    if (IS_MAC && /^ls$/.test(cmd)) return 'Desktop\t\tDocuments\tDownloads\tdeploy\t\trelease-notes.md';
    if (/^(dir|ls|Get-ChildItem)$/i.test(cmd)) {
      return [
        '',
        '    Directory: C:\\Users\\demo',
        '',
        'Mode                 LastWriteTime         Length Name',
        '----                 -------------         ------ ----',
        'd----          2026-12-01  오전 9:12                Documents',
        'd----          2026-12-04  오후 6:40                Downloads',
        'd----          2026-11-28  오전 11:03               deploy',
        '-a---          2026-12-03  오후 2:21          48213 release-notes.md',
        '',
      ].join('\r\n');
    }
    if (/^ssh /i.test(cmd)) return 'ssh: connect to host bastion.example.com port 22: Connection timed out';
    return undefined;
  }
  const out: Record<string, string> = {
    'uptime -p': `up ${2 + s} weeks, ${s} days, ${3 + s} hours, ${12 + s * 7} minutes`,
    uptime: ` 10:2${s}:0${s} up ${17 + s * 5} days,  ${3 + s}:1${s},  1 user,  load average: 0.${12 + s * 9}, 0.${20 + s * 6}, 0.${31 + s * 4}`,
    'df -h': [
      'Filesystem      Size  Used Avail Use% Mounted on',
      `/dev/sda1        80G   ${24 + s * 6}G   ${52 - s * 6}G  ${31 + s * 8}% /`,
      'tmpfs           3.9G     0  3.9G   0% /dev/shm',
      `/dev/sdb1       200G  ${98 + s * 14}G   ${92 - s * 14}G  ${52 + s * 7}% /var/lib/app`,
    ].join('\r\n'),
    'free -h': [
      '               total        used        free      shared  buff/cache   available',
      `Mem:            15Gi       ${4 + s}.${s}Gi       ${3 + (6 - s)}.2Gi       312Mi       6.1Gi        ${9 - s}.8Gi`,
      'Swap:          2.0Gi          0B       2.0Gi',
    ].join('\r\n'),
    'systemctl is-active nginx': s === 5 ? '\x1b[31mfailed\x1b[0m' : '\x1b[32mactive\x1b[0m',
    hostname: info.title.includes('@') ? info.title.split('@').pop()! : info.title,
    whoami: 'deploy',
    ls: '\x1b[34mlogs\x1b[0m  app.conf  big.txt  shot.png  \x1b[36mcurrent\x1b[0m',
    'tail -n 3 /var/log/app/error.log': [
      `2026-12-05 10:1${s}:02 WARN  slow query 1.${s}s on orders_by_user`,
      `2026-12-05 10:1${s}:41 ERROR payment gateway timeout after 3000ms (order=10${40 + s})`,
      `2026-12-05 10:2${s}:05 INFO  retry ok (order=10${40 + s})`,
    ].join('\r\n'),
    // 매크로 예시(배포 확인: cd → git pull → 상태)가 기다리는 출력.
    'cd /srv/app': '',
    'git pull': 'Already up to date.',
    'systemctl status app --no-pager': [
      '\x1b[32m●\x1b[0m app.service - Order service',
      '     Loaded: loaded (/etc/systemd/system/app.service; enabled; preset: enabled)',
      `     Active: \x1b[32mactive (running)\x1b[0m since Fri 2026-12-05 09:1${s}:44 KST; ${2 + s}h ${10 + s}min ago`,
      `   Main PID: 21${40 + s} (java)`,
      `     Memory: 1.${s}G`,
    ].join('\r\n'),
  };
  return out[cmd];
}

const BASE_IMPORT: ImportCandidate[] = [
  { source: 'putty', name: 'prod-web02', host: { alias: 'prod-web02', protocol: 'ssh', host: '10.1.1.2', port: 22, username: 'ubuntu', authType: 'password', keepaliveSec: 30 } },
  { source: 'ssh-config', name: 'bastion', host: { alias: 'bastion', protocol: 'ssh', host: '203.0.113.9', port: 22, username: 'ec2-user', authType: 'key', keepaliveSec: 30 }, keyFile: '~/.ssh/bastion.pem' },
  { source: 'putty', name: 'serial-lab', host: { alias: 'serial-lab', protocol: 'serial', host: '', port: 0, authType: 'password', serial: { path: '/dev/ttyUSB0', baudRate: 115200 } } },
  { source: 'securecrt', name: 'gw_tunneling', folderPath: ['lab', 'tunnel'], host: { alias: 'gw_tunneling', protocol: 'ssh', host: '203.0.113.5', port: 22, username: 'ops', authType: 'password', keepaliveSec: 30 } },
] as ImportCandidate[];
const RICH_IMPORT: ImportCandidate[] = [
  { source: 'putty', name: 'prod-web01', host: { alias: 'prod-web01', protocol: 'ssh', host: '10.1.1.1', port: 22, username: 'ubuntu', authType: 'password', keepaliveSec: 30 } },
  { source: 'putty', name: 'prod-db01', host: { alias: 'prod-db01', protocol: 'ssh', host: '10.1.2.1', port: 22, username: 'dba', authType: 'password', keepaliveSec: 30 }, jumpVia: '203.0.113.9' },
  { source: 'putty', name: 'stg-app01', host: { alias: 'stg-app01', protocol: 'ssh', host: '192.168.20.11', port: 22, username: 'deploy', authType: 'password', keepaliveSec: 30 } },
  { source: 'ssh-config', name: 'dev-build', host: { alias: 'dev-build', protocol: 'ssh', host: 'build.dev.example.com', port: 2222, username: 'ci', authType: 'key', keepaliveSec: 30 } },
] as ImportCandidate[];

export function createFakeBackend(): Backend {
  let store: Store = seedStore();
  let vault = { initialized: false, unlocked: false, password: '', recoveryCode: '' };
  const creds: CredMeta[] = [{ id: 'c-1', name: '배포 계정', kind: 'password', username: 'deploy', updatedAt: Date.now() }];
  const listeners = new Map<EventName, Set<EventHandler>>();
  const sessions = new Map<string, SessionInfo>();
  const lines = new Map<string, string>(); // 세션별 입력 중인 줄(흉내 터미널)
  const pending = new Map<string, (v: unknown) => void>(); // 답을 기다리는 ui.request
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
  // AI 연결(MCP, D219)
  const mcp = {
    enabled: false, port: 47821, allSessions: false, token: '', shared: [] as string[], control: false, controlled: [] as string[],
    // 제어 수준·환경별 기본값·비밀값 가리기·채워 넣은 지난 출력 (D224·D226·D227)
    levels: {} as Record<string, string>, envLevels: { prod: 'ask', stage: 'ask', perf: 'ask', dev: 'ask', device: 'ask', none: 'ask' } as Record<string, string>,
    mask: true, maskPatterns: [] as string[], seeded: {} as Record<string, string[]>,
  };
  const mcpStatus = () => {
    const url = `http://127.0.0.1:${mcp.port}/mcp`;
    return {
      enabled: mcp.enabled,
      port: mcp.port,
      allSessions: mcp.allSessions,
      listening: mcp.enabled,
      error: '',
      token: mcp.token,
      url,
      command: mcp.token ? `claude mcp add --transport http --scope user dariterm ${url} --header "Authorization: Bearer ${mcp.token}"` : '',
      // 도구별 등록 내용 (D221)
      commands: mcp.token
        ? {
            claude: `claude mcp add --transport http --scope user dariterm ${url} --header "Authorization: Bearer ${mcp.token}"`,
            gemini: `gemini mcp add --transport http --scope user dariterm ${url} --header "Authorization: Bearer ${mcp.token}"`,
            codex: `[mcp_servers.dariterm]\nurl = "${url}"\nhttp_headers = { "Authorization" = "Bearer ${mcp.token}" }`,
          }
        : {},
      shared: [...mcp.shared],
      control: mcp.control,
      controlled: [...mcp.controlled],
      levels: { ...mcp.levels },
      envLevels: { ...mcp.envLevels },
      mask: mcp.mask,
      maskPatterns: [...mcp.maskPatterns],
      maskBad: mcp.maskPatterns.filter((p) => {
        try {
          new RegExp(p);
          return false;
        } catch {
          return true;
        }
      }),
    };
  };
  const mcpEmit = () =>
    emit('mcp.state', { enabled: mcp.enabled, listening: mcp.enabled, allSessions: mcp.allSessions, shared: [...mcp.shared], control: mcp.control, controlled: [...mcp.controlled], levels: { ...mcp.levels } });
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
  // 포워딩 정보(D136·D142·D151) 흉내. n = 정보 창이 물은 횟수(0 = 세션 정보에 처음 실을 때).
  const fwdAsks = new Map<string, number>();
  // 접속 안내 줄 흉내(실제는 백엔드 session/messages.go): 경유 서버 · 포트 포워딩 결과(D136). 회색 "● …", 실패는 빨강.
  const connectNotes = (host: Store['hosts'][number] | undefined, fwds: ForwardInfo[] | undefined): string => {
    const gray = (s: string) => `\x1b[90m${s}\x1b[0m\r\n`;
    let out = '';
    const jump = host?.jumpHostId ? store.hosts.find((h) => h.id === host.jumpHostId) : undefined;
    if (jump) out += gray(`● ${t('be.ssh.viaJump', { name: jump.alias || jump.host })}`);
    if (!fwds?.length) return out;
    const failed = fwds.filter((f) => f.error).length;
    const head = failed ? t('be.fwd.headerFailed', { count: fwds.length, failed }) : t('be.fwd.header', { count: fwds.length });
    out += failed ? `\x1b[33m● ${head}\x1b[0m\r\n` : gray(`● ${head}`);
    const width = Math.max(...fwds.map((f) => f.bind.length));
    for (const f of fwds) {
      const line = `    ${f.type}  ${f.bind.padEnd(width)}`;
      if (f.error) out += `\x1b[31m${line}  ✕  ${t('be.fwd.failed', { error: f.error })}\x1b[0m\r\n`;
      else out += gray(`${line}  →  ${f.type === 'D' ? t('be.fwd.socks') : f.dest}`);
    }
    return out;
  };
  const forwardInfos = (list: Store['hosts'][number]['forwards'], n: number): ForwardInfo[] => {
    const fail = String((globalThis as Record<string, unknown>).__dtFakeForwardFail ?? '');
    return list.map((f, i) => {
      const bind = `${f.bindHost || (f.type === 'R' ? '0.0.0.0' : '127.0.0.1')}:${f.bindPort}`;
      const info: ForwardInfo = { type: f.type, bind };
      if (f.type !== 'D') info.dest = `${f.destHost}:${f.destPort}`;
      if (fail && fail === bind) {
        info.error = f.type === 'R' ? 'ssh: tcpip-forward request denied by peer' : `listen tcp ${bind}: bind: Only one usage of each socket address is normally permitted.`;
        return info;
      }
      if (n > 0) {
        // 첫 물음에 연결 1~2개, 물을 때마다 하나씩 늘고 바이트는 곱으로 커진다.
        info.conns = i === 2 ? 0 : Math.min(1 + i + (n - 1), 6);
        const k = i === 0 ? 1 : i === 1 ? 0.18 : 0.004;
        info.up = Math.round((310_000 + 260_000 * n * n) * k);
        info.down = Math.round((8_400_000 + 9_700_000 * n * n) * k);
      }
      return info;
    });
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
    ...(IS_MAC ? { osUnlockKind: 'macos' } : {}), // 맥 브라우저(WebKit)로 열면 맥 판처럼(도움말 맥 그림, D210)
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
    'app.info': () => ({ version: '0.1.0-dev', platform: IS_MAC ? 'darwin' : 'windows', dataDir: '(가짜 데이터)', domainJoined: false }),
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
      if (host?.protocol === 'local') {
        info.canSftp = false;
        info.target = `${store.settings.language === 'ko' ? '로컬' : 'Local'} · ${host.local?.cwd || '~'}`;
      }
      // 포트 포워딩(D136): 서버에 설정한 것을 세션 정보에 싣는다. 실패 흉내는 촬영 손잡이 __dtFakeForwardFail(듣는 주소).
      if (host && host.forwards?.length) info.forwards = forwardInfos(host.forwards, 0);
      sessions.set(id, info);
      // 접속은 약 30ms 뒤에 시작한다(spec/ipc.md §2). 가짜 백엔드는 곧바로 연결됨으로 보낸다.
      setTimeout(() => {
        const s = { ...info, state: 'connected' as const, connectedAt: Date.now() };
        sessions.set(id, s);
        emit('session.state', s);
        // 화면 확인·설명서 그림용 흉내 출력(실제 연결 아님).
        emit('session.data', id, connectNotes(host, info.forwards) + bannerFor({ ...info, remoteOs: host?.os?.name }) + promptFor(info));
      }, 30);
      return info;
    },
    'session.close': ([id]) => {
      sessions.delete(String(id));
      if (mcp.shared.includes(String(id)) || mcp.controlled.includes(String(id))) {
        mcp.shared = mcp.shared.filter((x) => x !== String(id));
        mcp.controlled = mcp.controlled.filter((x) => x !== String(id));
        delete mcp.levels[String(id)];
        mcpEmit();
      }
      traffic.delete(String(id));
      fwdAsks.delete(String(id));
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
    // 포워딩 정보 창(D142·D151): 물을 때마다 연결 수·바이트가 정해진 순서로 커진다(시각이 아니라 부른 횟수 기준 — 영상에서 늘 같게).
    'session.forwards': ([id]) => {
      const s = sessions.get(String(id));
      const host = s?.hostId ? store.hosts.find((h) => h.id === s.hostId) : undefined;
      if (!s || s.state !== 'connected' || !host?.forwards?.length) return [];
      const n = (fwdAsks.get(s.id) ?? 0) + 1;
      fwdAsks.set(s.id, n);
      return forwardInfos(host.forwards, n);
    },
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
    // AI 연결(MCP, D219): 실제로 듣지는 않고 상태만 흉내 낸다.
    'mcp.status': () => mcpStatus(),
    'mcp.configure': ([patch]) => {
      const p = (patch ?? {}) as { enabled?: boolean; port?: number; allSessions?: boolean; control?: boolean; envLevels?: Record<string, string>; mask?: boolean; maskPatterns?: string[] };
      if (p.envLevels) mcp.envLevels = { ...mcp.envLevels, ...p.envLevels };
      if (p.mask !== undefined) mcp.mask = p.mask;
      if (p.maskPatterns) mcp.maskPatterns = [...p.maskPatterns];
      if (p.port !== undefined && (p.port < 1024 || p.port > 65535)) throw new Error(t('be.mcp.badPort', { min: 1024, max: 65535 }));
      if (p.enabled !== undefined) mcp.enabled = p.enabled;
      if (p.port !== undefined) mcp.port = p.port;
      if (p.allSessions !== undefined) mcp.allSessions = p.allSessions;
      if (mcp.enabled && !mcp.token) mcp.token = 'f'.repeat(64);
      if (p.control !== undefined) mcp.control = p.control;
      if (!mcp.enabled) mcp.shared = [];
      if (!mcp.enabled || !mcp.control) {
        mcp.controlled = [];
        mcp.levels = {};
      }
      mcpEmit();
      return mcpStatus();
    },
    'mcp.resetToken': () => {
      mcp.token = mcp.token.startsWith('f') ? 'e'.repeat(64) : 'f'.repeat(64);
      return mcpStatus();
    },
    'mcp.share': ([id, on]) => {
      const sid = String(id);
      if (on && !sessions.has(sid)) throw new Error('세션이 없습니다');
      mcp.shared = on ? [...mcp.shared.filter((x) => x !== sid), sid] : mcp.shared.filter((x) => x !== sid);
      if (!on) {
        mcp.controlled = mcp.controlled.filter((x) => x !== sid);
        delete mcp.levels[sid];
      }
      mcpEmit();
      return undefined;
    },
    // 세션별 "AI 제어 허용"(D220): 설정에서 제어를 켜야 하고, 켜면 AI 에 보이기도 켜진다.
    'mcp.control': ([id, on, level]) => {
      const sid = String(id);
      if (on && !mcp.control) throw new Error(t('be.mcp.controlOff'));
      if (on && !sessions.has(sid)) throw new Error('세션이 없습니다');
      // 수준을 주지 않으면 그 세션의 환경에 정해 둔 기본 수준(이미 켜져 있으면 그대로) (D226).
      if (on) mcp.levels[sid] = level ? String(level) : mcp.levels[sid] ?? mcp.envLevels[sessions.get(sid)?.env || 'none'] ?? 'ask';
      else delete mcp.levels[sid];
      mcp.controlled = on ? [...mcp.controlled.filter((x) => x !== sid), sid] : mcp.controlled.filter((x) => x !== sid);
      if (on && !mcp.shared.includes(sid)) mcp.shared = [...mcp.shared, sid];
      mcpEmit();
      return undefined;
    },
    // 지난 출력 채워 넣기(D224): 세션마다 한 번만 받는다.
    'mcp.seed': ([id, lines]) => {
      const sid = String(id);
      if (!sessions.has(sid)) throw new Error('세션이 없습니다');
      if (!mcp.enabled || mcp.seeded[sid]) return false;
      mcp.seeded[sid] = (lines as string[]) ?? [];
      return true;
    },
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
      mlogSend([[sid, Date.now(), t('be.mlog.mark.start', { name: label }), 'start', label]]);
      return { ok: true };
    },
    'mlog.remove': ([id]) => {
      const slot = mlogSlots.find((m) => m.sessionId === String(id));
      if (!slot) return undefined;
      mlogSlots = mlogSlots.filter((m) => m !== slot);
      emit('mlog.state', mlogState());
      mlogSend([[slot.sessionId, Date.now(), t('be.mlog.mark.end', { name: slot.label }), 'end', slot.label]]);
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
      mlogRecording = op === 'start' ? (IS_MAC ? '/Users/demo/Documents/merged-log.log' : 'C:\\Users\\demo\\Documents\\merged-log.log') : '';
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
      emit('session.data', s.id, `${OS_PROBE_COMMAND}\r\n__DT_OS_B__\r\nNAME="Ubuntu"\r\nVERSION_ID="24.04"\r\nPRETTY_NAME="Ubuntu 24.04 LTS"\r\nLinux 6.8.0-45-generic x86_64\r\n__DT_OS_E__\r\n` + promptFor(s));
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
    // 촬영 손잡이(__dtFakeRich, 사용법 영상 1회): 옮겨 오는 사람의 흔한 목록처럼 더 보인다(PuTTY → ssh config → SecureCRT 순).
    // 맥 브라우저면 PuTTY 세션은 없다(PuTTY 는 Windows 레지스트리, D212).
    'import.scan': () => {
      const forOs = (list: ImportCandidate[]) => (IS_MAC ? list.filter((c) => c.source !== 'putty') : list);
      if (!(globalThis as Record<string, unknown>).__dtFakeRich) return forOs(BASE_IMPORT);
      const order = ['putty', 'ssh-config', 'securecrt'];
      return forOs([...BASE_IMPORT, ...RICH_IMPORT]).sort((a, b) => order.indexOf(a.source) - order.indexOf(b.source) || Number(a.host.protocol === 'serial') - Number(b.host.protocol === 'serial') || a.name.localeCompare(b.name));
    },
    'import.scanXshell': () => [
      { source: 'xshell', name: 'db01', folderPath: ['LAB', 'DB'], host: { alias: 'db01', protocol: 'ssh', host: '10.0.0.21', port: 22, username: 'ops', authType: 'password', keepaliveSec: 60, notes: 'lab db' } },
    ],
    'import.scanSecureCrt': () => [
      { source: 'securecrt', name: 'web01', folderPath: ['MDS'], host: { alias: 'web01', protocol: 'ssh', host: '10.0.0.13', port: 22, username: 'ops', authType: 'password', keepaliveSec: 30 } },
    ],
    'import.scanAws': () => [
      { source: 'aws', name: 'app-01', host: { alias: 'app-01', protocol: 'ssh', host: '10.0.3.5', port: 22, username: 'ubuntu', authType: 'key', keepaliveSec: 30 }, jumpVia: '203.0.113.9', note: 'ap-northeast-2 · 키 파일 없음: app.pem' },
    ],
    // spec/import.md §2 의 단순 흉내: 폴더·하위 폴더를 찾거나 만들고, 서버를 넣고(환경은 이름 앞머리), 경유 서버 주소를 잇는다. 키 파일은 읽지 않는다.
    'import.apply': ([list, folder]) => {
      const items = (Array.isArray(list) ? list : []) as ImportCandidate[];
      const groups = [...store.groups];
      const hosts = [...store.hosts];
      const skipped: string[] = [];
      const findOrMake = (parentId: string | null, name: string) => {
        const g = groups.find((x) => (x.parentId ?? null) === parentId && x.name === name);
        if (g) return g.id;
        const id = `g-imp-${++seq}`;
        groups.push({ id, parentId, name, env: 'none', sort: groups.length });
        return id;
      };
      const top = String(folder ?? '').trim() ? findOrMake(null, String(folder).trim()) : null;
      const made: Store['hosts'] = [];
      for (const c of items) {
        let gid = top;
        for (const name of c.folderPath ?? []) if (name) gid = findOrMake(gid, name);
        const h = c.host ?? {};
        const nm = c.name.toLowerCase();
        const env = /^(prod|prd|live|운영)/.test(nm) ? 'prod' : /^(stg|stage|staging|func|기능)/.test(nm) ? 'stage' : /^(perf|성능)/.test(nm) ? 'perf' : /^(dev|test|개발)/.test(nm) ? 'dev' : h.protocol === 'serial' ? 'device' : 'none';
        const nh = {
          id: `h-imp-${++seq}`, groupId: gid, alias: h.alias || c.name, protocol: h.protocol || 'ssh', host: h.host || '', port: h.port || 22,
          username: h.username || '', authType: h.authType === 'key' ? 'agent' : 'password', tags: [c.source], encoding: h.encoding || 'utf-8',
          termType: h.termType || 'xterm-256color', keepaliveSec: h.keepaliveSec || 30, forwards: h.forwards ?? [], sort: hosts.length, env,
          ...(h.serial ? { serial: h.serial } : {}), ...(h.notes ? { notes: h.notes } : {}),
        } as Store['hosts'][number];
        hosts.push(nh);
        made.push(nh);
      }
      items.forEach((c, i) => {
        if (!c.jumpVia) return;
        const j = made.find((x) => x.host === c.jumpVia) ?? hosts.find((x) => x.host === c.jumpVia);
        if (j && j.id !== made[i].id) made[i].jumpHostId = j.id;
        else skipped.push(`${c.name}: 점프 호스트 ${c.jumpVia} 를 찾지 못해 직접 접속으로 등록`);
      });
      store = { ...store, groups, hosts };
      emit('store.changed');
      return { hosts: items.length, keys: 0, skipped };
    },
    'sync.run': () => ({ state: 'ok', lastSync: Date.now(), changed: false }),
    'update.check': () => ({ status: 'latest' }),
    'update.install': () => ({ started: false }),
    // 저장 창 대신 정해진 예시 경로로 저장한 것처럼(화면 촬영용).
    'backup.export': () => (IS_MAC ? '/Users/demo/Documents/dariterm-backup-2026-12-05.dtbackup' : 'C:\\Users\\demo\\Documents\\dariterm-backup-2026-12-05.dtbackup'),
    'backup.import': () => false,
    // SFTP 채널(fakeSftp.ts). 세션 목록은 이 파일의 sessions 를 그대로 쓴다.
    ...createFakeSftp({
      sessionOf: (id) => sessions.get(id),
      emit: (event, info) => emit(event, info),
      ask: (req) =>
        new Promise((resolve) => {
          const requestId = `rq-${++seq}`;
          pending.set(requestId, resolve);
          emit('ui.request', { ...req, requestId });
        }),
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
        const info = sessions.get(sessionId);
        const ctx = info ?? { protocol: 'ssh', title: 'web-prod-01', target: 'deploy@web-prod-01:22' };
        // 출력이 빈 명령(cd 등)은 빈 줄 없이 프롬프트만.
        const szRes = szCmd === '' ? '' : demoOutput(szCmd, ctx) ?? `${szCmd}: command not found (demo)`;
        const szOut = szRes ? szRes + '\r\n' : '';
        // 실제 서버처럼 명령 출력은 입력 호출이 끝난 뒤에 온다 — 같은 호출 안에서 돌려주면
        // 출력을 기다리는 매크로가 단계를 넘기기 전에 출력을 받아 같은 단계를 되풀이한다.
        const szShow = '\r\n' + szOut + (info ? promptFor(info) : DEMO_PROMPT);
        queueMicrotask(() => emit('session.data', sessionId, szShow));
      }
    },
    termResize() {
      /* 가짜 백엔드: 크기 변경은 무시 */
    },
    reply(requestId, value) {
      // 가짜 백엔드는 SFTP 이어 보내기 질문(ui.request kind resume)만 만든다.
      const r = pending.get(requestId);
      pending.delete(requestId);
      r?.(value);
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

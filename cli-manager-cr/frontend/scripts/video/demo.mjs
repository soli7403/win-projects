// 설명서 그림·사용법 영상의 예시 데이터 (Windows 판, D195).
// 주소는 사설·예약 대역(10.x, 192.0.2.x, 203.0.113.x)과 example.com 만, 비밀값은 가짜다.

export const ID = {
  gProd: 'demo-g-prod',
  gStage: 'demo-g-stage',
  gNet: 'demo-g-net',
  web1: 'demo-h-web1',
  web2: 'demo-h-web2',
  api: 'demo-h-api',
  db: 'demo-h-db',
  bastion: 'demo-h-bastion',
  stg: 'demo-h-stg',
  sw: 'demo-h-sw',
  local: 'demo-h-local',
};

const TEXT = {
  ko: { prod: '운영', stage: '스테이징', net: '네트워크 장비', webNote: '운영 웹 서버 (예시)', snDisk: '디스크 사용량', snMem: '메모리 확인', snRestart: '서비스 재시작', snLog: '최근 오류 로그', mcDeploy: '배포 확인' },
  en: { prod: 'Production', stage: 'Staging', net: 'Network', webNote: 'Production web server (sample)', snDisk: 'Disk usage', snMem: 'Memory', snRestart: 'Restart a service', snLog: 'Recent errors', mcDeploy: 'Check deployment' },
};

const host = (id, over) => ({
  id, groupId: null, alias: '', protocol: 'ssh', host: '', port: 22, username: '', authType: 'password',
  tags: [], encoding: 'utf-8', termType: 'xterm-256color', keepaliveSec: 30, forwards: [], sort: 0, ...over,
});

let n = 0;
const uid = (p) => `demo-${p}-${++n}`;

export function demoData(lang, theme, cred, mac = false) {
  const tx = TEXT[lang] ?? TEXT.en;
  const now = Date.now();
  const os = (name, detail) => ({ name, detail, readAt: now - 3_600_000 });
  const rule = (over) => ({ id: uid('r'), regex: false, caseSensitive: false, notify: false, sound: false, replyOn: false, reply: '', replyEnter: false, enabled: true, ...over });
  const deploySteps = [
    { id: uid('m'), expect: '', send: 'cd /srv/app', enter: true },
    { id: uid('m'), expect: '$', send: 'git pull', enter: true },
    { id: uid('m'), expect: 'Already up to date', send: 'systemctl status app --no-pager', enter: true },
  ];
  return {
    store: {
      groups: [
        { id: ID.gProd, parentId: null, name: tx.prod, env: 'prod', sort: 1 },
        { id: ID.gStage, parentId: null, name: tx.stage, env: 'dev', sort: 2 },
        { id: ID.gNet, parentId: null, name: tx.net, sort: 3 },
      ],
      hosts: [
        host(ID.web1, {
          groupId: ID.gProd, alias: 'web-prod-01', host: '10.0.0.11', username: 'deploy', credentialId: cred.deploy, env: 'prod', tags: ['web'], favorite: true,
          lastUsedAt: now - 60_000, notes: tx.webNote, sort: 1, os: os('Ubuntu 24.04', 'Ubuntu 24.04.1 LTS · Linux 6.8.0-45-generic x86_64'),
          loginScript: [
            { id: uid('l'), expect: '$', send: 'sudo -i' },
            { id: uid('l'), expect: 'password', send: '', secretId: cred.su },
          ],
          triggerRules: [rule({ pattern: 'OutOfMemoryError', notify: true, sound: true })],
        }),
        host(ID.web2, { groupId: ID.gProd, alias: 'web-prod-02', host: '10.0.0.12', username: 'deploy', credentialId: cred.deploy, env: 'prod', tags: ['web'], lastUsedAt: now - 120_000, sort: 2, os: os('Ubuntu 24.04') }),
        host(ID.api, { groupId: ID.gProd, alias: 'api-prod-01', host: '10.0.1.21', username: 'deploy', credentialId: cred.deploy, env: 'prod', tags: ['api'], lastUsedAt: now - 300_000, sort: 3, os: os('Rocky 9.4') }),
        host(ID.db, {
          groupId: ID.gProd, alias: 'db-prod-01', host: '10.0.2.31', username: 'dba', env: 'prod', jumpHostId: ID.bastion, tags: ['db'], lastUsedAt: now - 3_600_000, sort: 4, os: os('Rocky 9.4'),
          forwards: [
            { id: uid('f'), type: 'L', bindHost: '127.0.0.1', bindPort: 15432, destHost: 'db.internal.example.com', destPort: 5432 },
            { id: uid('f'), type: 'R', bindHost: '0.0.0.0', bindPort: 8080, destHost: '127.0.0.1', destPort: 3000 },
            { id: uid('f'), type: 'D', bindHost: '127.0.0.1', bindPort: 1080, destHost: '', destPort: 0 },
          ],
        }),
        host(ID.bastion, { groupId: ID.gProd, alias: 'bastion', host: 'bastion.example.com', username: 'ops', authType: 'agent', lastUsedAt: now - 7_200_000, sort: 5 }),
        host(ID.stg, { groupId: ID.gStage, alias: 'stg-app-01', host: '192.168.10.50', username: 'dev', env: 'dev', lastUsedAt: now - 86_400_000, sort: 6 }),
        host(ID.sw, { groupId: ID.gNet, alias: 'core-switch', protocol: 'telnet', host: '10.0.9.1', port: 23, authType: 'ask', env: 'device', sort: 7 }),
        host(ID.local, { alias: mac ? 'zsh' : 'PowerShell', protocol: 'local', host: '', port: 0, local: { shell: mac ? '/bin/zsh' : 'pwsh.exe', cwd: '' }, lastUsedAt: now - 1_800_000, sort: 8 }),
      ],
      snippets: [
        { id: uid('s'), name: tx.snDisk, body: 'df -h', sendEnter: true },
        { id: uid('s'), name: tx.snMem, body: 'free -h', sendEnter: true },
        { id: uid('s'), name: tx.snRestart, body: 'systemctl restart {{service}}', sendEnter: true },
        { id: uid('s'), name: tx.snLog, body: 'tail -n {{lines:3}} /var/log/app/error.log', sendEnter: true },
        { id: uid('s'), name: tx.mcDeploy, body: deploySteps.map((s) => s.send).join('\n'), sendEnter: true, steps: deploySteps },
      ],
      appUi: { importSuggested: true },
    },
    settings: {
      language: lang,
      usage: 'personal',
      domainNoticeDone: true,
      theme,
      highlightRules: [
        { id: uid('k'), pattern: 'ERROR', color: '#ef4444', regex: false, caseSensitive: false, background: false, enabled: true },
        { id: uid('k'), pattern: 'WARN(ING)?', color: '#f59e0b', regex: true, caseSensitive: false, background: false, enabled: true },
      ],
      triggerRules: [rule({ pattern: 'BUILD SUCCESS', notify: true })],
      triggerOsNotify: true,
    },
  };
}

/** 보관함을 만들고 예시 데이터를 넣는다(첫 실행 화면을 건너뛴다). empty 면 서버·폴더 없이(옮겨 오기 전 모습). */
export async function seed(stage, theme = 'dark', { empty = false } = {}) {
  const cred = await stage.h(async (h) => {
    const st = await h.invoke('vault.status');
    if (!st.initialized) await h.invoke('vault.setup', ['Demo-password-9']);
    const deploy = await h.invoke('cred.save', [{ name: 'deploy (web)', kind: 'password', username: 'deploy', password: 'not-a-real-password' }]);
    const su = await h.invoke('cred.save', [{ name: 'sudo (web-prod-01)', kind: 'password', username: 'root', password: 'not-a-real-password' }]);
    return { deploy: deploy.id, su: su.id };
  });
  const data = demoData(stage.lang, theme, cred, stage.mac);
  if (empty) Object.assign(data.store, { groups: [], hosts: [] });
  await stage.h(async (h, d) => {
    await h.app.getState().patchStore(d.store);
    await h.saveSettings(d.settings);
    await h.app.getState().refreshVault();
  }, data);
  await stage.app.waitForSelector('.sidebar', { timeout: 15_000 });
  await stage.settle(500);
}

/** 보조 창(모니터링·통합 로그) 페이지에서 예시 세션을 연다. 돌려주는 값: 세션 id 목록. */
export async function openDemoSessions(stage, list) {
  return stage.h(async (h, a) => {
    // 보조 창은 본창과 달리 손잡이를 쓰기 전에 백엔드가 아직 초기화되지 않았을 수 있다.
    const { initBackend } = await import('/src/ipc/backend.ts');
    await initBackend();
    const { useLang } = await import('/src/i18n/index.ts');
    useLang.getState().setLang(a.lang);
    const ids = [];
    for (const x of a.list) ids.push((await h.invoke('session.open', [x])).id);
    await new Promise((r) => setTimeout(r, 300));
    return ids;
  }, { lang: stage.lang, list });
}

/** 통합 로그 예시 줄(세 서버의 로그가 받은 순서대로 섞인다). 시각을 정해 한 번에 보낸다. */
export function mlogRows([web, db, app], count = 46, end = Date.now()) {
  const pad = (v, w = 2) => String(v).padStart(w, '0');
  const paths = ['/api/orders', '/api/orders/1042', '/healthz', '/api/cart', '/static/app.js', '/api/login', '/api/products?page=2'];
  const codes = [200, 200, 200, 201, 304, 200, 404, 200, 502];
  const rows = [];
  let at = end - count * 180;
  for (let i = 0; i < count; i++) {
    at += 60 + ((i * 53) % 240);
    const d = new Date(at);
    const clock = `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}.${pad(d.getMilliseconds(), 3)}`;
    const k = (i * 7) % 3;
    let id;
    let line;
    if (k === 0) {
      id = web;
      line = `10.0.8.${20 + (i % 9)} - - "GET ${paths[i % paths.length]} HTTP/1.1" ${codes[i % codes.length]} ${512 + i * 37} ${3 + ((i * 7) % 40)}ms`;
    } else if (k === 1) {
      id = app;
      line = clock + (i % 11 === 4 ? ' ERROR' : i % 7 === 3 ? ' WARN ' : ' INFO ') + ' order-service ' +
        (i % 11 === 4 ? 'payment gateway timeout after 3000ms (order=1042, retry=1)' : i % 7 === 3 ? 'slow query 1.8s on orders_by_user' : `order ${1030 + i} created, total=${((i * 13) % 90) + 10}.00 USD`);
    } else {
      id = db;
      line = `${clock} [21${40 + (i % 9)}] LOG:  ` + (i % 8 === 2 ? 'checkpoint complete: wrote 1840 buffers (11.2%)' : `duration: ${((i * 7) % 60) + 2}.${i % 9}31 ms  statement: SELECT * FROM orders WHERE user_id = ${100 + i}`);
    }
    rows.push([id, at, line]);
  }
  return rows;
}

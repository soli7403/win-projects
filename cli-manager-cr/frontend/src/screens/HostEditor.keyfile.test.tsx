// 서버 편집 > 로그인 > 키 파일: 고른 키 파일의 이름을 보이고 저장한다 (D168, spec/ui/host-editor.md §1.2).
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import type { Backend, EventName } from '../ipc/backend';
import { setBackend } from '../ipc/backend';
import type { CredMeta, Host, Store } from '../ipc/types';
import { useApp } from '../state/app';
import { useUi } from '../state/ui';
import { useWorkspace } from '../state/workspace';
import { DEFAULT_SETTINGS } from '../lib/defaults';
import { keyFileName } from '../lib/hostSave';
import { HostEditor } from './HostEditor';

const KEY_TEXT = '-----BEGIN OPENSSH PRIVATE KEY-----\nAAAA\n-----END OPENSSH PRIVATE KEY-----\n';
const KEY_PATH = 'C:\\Users\\kai\\.ssh\\id_ed25519';

function host(id: string, extra: Partial<Host> = {}): Host {
  return {
    id, alias: 'web1', groupId: null, protocol: 'ssh', host: 'web1.example', port: 22, username: 'deploy',
    authType: 'key', tags: [], encoding: 'utf-8', termType: 'xterm-256color', keepaliveSec: 30,
    forwards: [], sort: 1, ...extra,
  };
}

const base = (hosts: Host[]): Store => ({ version: 1, groups: [], hosts, snippets: [], knownHosts: [], settings: { ...DEFAULT_SETTINGS }, layout: undefined });

/** 메모리 저장소 백엔드. [키 파일 선택]은 KEY_PATH 를 고른 것으로, key.matchFile 은 match 를 돌려준다. */
function testBackend(initial: Store, creds: CredMeta[], match = '') {
  let store: Store = structuredClone(initial);
  const calls: { channel: string; args: unknown[] }[] = [];
  const saved: CredMeta[] = [...creds];
  const invoke = vi.fn(async (channel: string, args: unknown[] = []) => {
    calls.push({ channel, args });
    switch (channel) {
      case 'store.get': return structuredClone(store);
      case 'store.patch': store = { ...store, ...(args[0] as object) } as Store; return undefined;
      case 'cred.list': return saved.map((c) => ({ ...c }));
      case 'cred.save': {
        const input = args[0] as { id?: string; name: string; kind: 'password' | 'key'; username?: string };
        const meta: CredMeta = { id: input.id ?? `c-new-${saved.length + 1}`, name: input.name, kind: input.kind, username: input.username, updatedAt: Date.now() };
        const i = saved.findIndex((c) => c.id === meta.id);
        if (i >= 0) saved[i] = meta; else saved.push(meta);
        return meta;
      }
      case 'dialog.readKeyFile': return { path: KEY_PATH, text: KEY_TEXT };
      case 'key.matchFile': return match;
      case 'local.shells': return [];
      case 'local.tmuxAvailable': return false;
      default: return undefined;
    }
  });
  const backend: Backend = {
    invoke: invoke as unknown as Backend['invoke'],
    termInput: () => undefined,
    termResize: () => undefined,
    reply: () => undefined,
    on: (_e: EventName, _h: (...a: unknown[]) => void) => () => undefined,
  };
  return { backend, calls, getStore: () => store };
}

async function open(hosts: Host[], creds: CredMeta[], hostId: string | null, match = '', unlocked = true) {
  const t = testBackend(base(hosts), creds, match);
  setBackend(t.backend);
  useApp.setState({
    booted: true,
    store: base(hosts),
    vault: { initialized: true, unlocked, osUnlockAvailable: false, osUnlockEnabled: false },
    toasts: [],
  });
  await act(async () => { await useApp.getState().refreshStore(); });
  useUi.getState().openEditor({ kind: 'host', hostId, groupId: null });
  render(<HostEditor hostId={hostId} groupId={null} />);
  fireEvent.click(screen.getByRole('tab', { name: '로그인' }));
  return t;
}

const status = () => screen.getByTestId('key-file-status').textContent;
const keyCred: CredMeta = { id: 'c-key', name: 'web1', kind: 'key', username: 'deploy', updatedAt: 1 };

describe('키 파일 이름 표시 (D168)', () => {
  beforeEach(() => {
    useUi.setState({ editor: null, dialogs: [], menu: null });
    useWorkspace.setState({ tabs: [], activeTabId: null, sessions: {}, writers: {} });
  });

  it('keyFileName: 경로에서 파일 이름만', () => {
    expect(keyFileName(KEY_PATH)).toBe('id_ed25519');
    expect(keyFileName('/home/kai/.ssh/web.pem')).toBe('web.pem');
    expect(keyFileName('plain.ppk')).toBe('plain.ppk');
  });

  it('저장된 키에 파일 이름이 있으면 그 이름을 보인다', async () => {
    await open([host('h1', { credentialId: 'c-key', keyFile: 'id_ed25519' })], [keyCred], 'h1');
    await waitFor(() => expect(status()).toBe('저장된 키 파일: id_ed25519'));
  });

  it('파일 이름이 기록되지 않은 저장된 키는 전처럼 "저장된 키 사용 중"', async () => {
    await open([host('h1', { credentialId: 'c-key' })], [keyCred], 'h1');
    await waitFor(() => expect(status()).toBe('저장된 키 사용 중'));
  });

  it('비밀번호 계정이 연결된 서버에서 키 파일로 바꾸면 "선택된 키 없음"(저장된 키로 보지 않는다)', async () => {
    const pw: CredMeta = { id: 'c-pw', name: 'web1', kind: 'password', username: 'deploy', updatedAt: 1 };
    await open([host('h1', { authType: 'password', credentialId: 'c-pw' })], [pw], 'h1');
    fireEvent.click(await screen.findByRole('button', { name: '키 파일' }));
    await waitFor(() => expect(status()).toBe('선택된 키 없음'));
  });

  it('[키 파일 선택]으로 고르면 파일 이름을 보이고, 저장하면 서버에 keyFile 로 남는다', async () => {
    const t = await open([host('h1', { credentialId: 'c-key', keyFile: 'old.pem' })], [keyCred], 'h1');
    fireEvent.click(screen.getByRole('button', { name: '키 파일 선택' }));
    await waitFor(() => expect(status()).toBe('id_ed25519 (저장하면 적용)'));
    fireEvent.click(screen.getByRole('button', { name: '저장' }));
    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
    const saved = t.getStore().hosts.find((h) => h.id === 'h1');
    expect(saved?.keyFile).toBe('id_ed25519');
    expect(t.calls.some((c) => c.channel === 'cred.save' && (c.args[0] as { privateKey?: string }).privateKey === KEY_TEXT.trim())).toBe(true);
  });

  it('고른 뒤 키 내용을 고치면 "붙여 넣은 키"로 보고 파일 이름을 저장하지 않는다', async () => {
    const t = await open([host('h1', { credentialId: 'c-key', keyFile: 'old.pem' })], [keyCred], 'h1');
    fireEvent.click(screen.getByRole('button', { name: '키 파일 선택' }));
    await waitFor(() => expect(status()).toContain('id_ed25519'));
    fireEvent.change(screen.getByPlaceholderText('-----BEGIN OPENSSH PRIVATE KEY-----'), { target: { value: KEY_TEXT + 'x' } });
    expect(status()).toBe('붙여 넣은 키 (저장하면 적용)');
    fireEvent.click(screen.getByRole('button', { name: '저장' }));
    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.keyFile).toBeUndefined();
  });

  it('키를 바꾸지 않고 저장하면 이름을 그대로 둔다', async () => {
    const t = await open([host('h1', { credentialId: 'c-key', keyFile: 'id_ed25519' })], [keyCred], 'h1');
    fireEvent.click(screen.getByRole('button', { name: '저장' }));
    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.keyFile).toBe('id_ed25519');
  });

  it('이름이 없는 저장된 키는 ~/.ssh 에서 같은 키를 찾아 보이고, 저장하면 기록한다 (D169)', async () => {
    const t = await open([host('h1', { credentialId: 'c-key' })], [keyCred], 'h1', 'id_rsa_msp');
    await waitFor(() => expect(status()).toBe('저장된 키 파일: id_rsa_msp'));
    expect(t.calls.some((c) => c.channel === 'key.matchFile' && (c.args as string[])[0] === 'c-key')).toBe(true);
    fireEvent.click(screen.getByRole('button', { name: '저장' }));
    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.keyFile).toBe('id_rsa_msp');
  });

  it('찾지 못하거나 보관함이 잠겨 있으면 "저장된 키 사용 중", 이름이 있으면 찾지 않는다 (D169)', async () => {
    const t1 = await open([host('h1', { credentialId: 'c-key' })], [keyCred], 'h1', '');
    await waitFor(() => expect(t1.calls.some((c) => c.channel === 'key.matchFile')).toBe(true));
    expect(status()).toBe('저장된 키 사용 중');
    cleanup();
    const t2 = await open([host('h1', { credentialId: 'c-key' })], [keyCred], 'h1', 'id_rsa_msp', false);
    await waitFor(() => expect(status()).toBe('저장된 키 사용 중'));
    expect(t2.calls.some((c) => c.channel === 'key.matchFile')).toBe(false);
    cleanup();
    const t3 = await open([host('h1', { credentialId: 'c-key', keyFile: 'id_ed25519' })], [keyCred], 'h1', 'other');
    await waitFor(() => expect(status()).toBe('저장된 키 파일: id_ed25519'));
    expect(t3.calls.some((c) => c.channel === 'key.matchFile')).toBe(false);
  });

  it('저장된 계정 사용: 고른 키 계정의 파일 이름(다른 서버의 keyFile)을 보이고, 저장하면 이 서버에도 남긴다 (D170)', async () => {
    const shared: CredMeta = { id: 'c-shared', name: '배포 키', kind: 'key', username: 'deploy', updatedAt: 1 };
    const t = await open([
      host('h1', { credentialId: 'c-shared' }),
      host('h2', { alias: 'web2', credentialId: 'c-shared', keyFile: 'deploy_ed25519' }),
    ], [shared], 'h1');
    await waitFor(() => expect(status()).toBe('저장된 키 파일: deploy_ed25519'));
    expect(t.calls.some((c) => c.channel === 'key.matchFile')).toBe(false);
    fireEvent.click(screen.getByRole('button', { name: '저장하고 연결' }));
    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.keyFile).toBe('deploy_ed25519');
    expect(t.calls.some((c) => c.channel === 'cred.save')).toBe(false);
  });

  it('저장된 계정 사용: 그 계정을 쓰는 서버가 이 서버 하나여도 다시 열면 "저장된 계정 사용"으로 연다 (D215)', async () => {
    const shared: CredMeta = { id: 'c-rsa', name: 'samsung rsa-4096', kind: 'key', username: '', updatedAt: 1 };
    const t = await open([host('h1', { credentialId: 'c-rsa' })], [shared], 'h1');
    await waitFor(() => expect(screen.getByRole('button', { name: '저장된 계정 사용' }).getAttribute('aria-pressed')).toBe('true'));
    expect(screen.getAllByRole('combobox').some((s) => (s as HTMLSelectElement).value === 'c-rsa')).toBe(true);
    fireEvent.click(screen.getByRole('button', { name: '저장' }));
    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.credentialId).toBe('c-rsa');
    expect(t.calls.some((c) => c.channel === 'cred.save')).toBe(false);
  });

  it('저장된 계정 사용: 이름을 모르면 ~/.ssh 에서 찾고, 그래도 없으면 기록 방법을 안내한다 (D170)', async () => {
    const shared: CredMeta = { id: 'c-shared', name: '배포 키', kind: 'key', username: 'deploy', updatedAt: 1 };
    const two = [host('h1', { credentialId: 'c-shared' }), host('h2', { alias: 'web2', credentialId: 'c-shared' })];
    const t1 = await open(two, [shared], 'h1', 'found_key');
    await waitFor(() => expect(status()).toBe('저장된 키 파일: found_key'));
    expect(t1.calls.some((c) => c.channel === 'key.matchFile' && (c.args as string[])[0] === 'c-shared')).toBe(true);
    cleanup();
    await open(two, [shared], 'h1', '');
    await waitFor(() => expect(screen.getByTestId('key-file-hint').textContent).toContain('"이 서버에만 저장"에서 [키 파일 선택]'));
  });

  it('이 서버 전용: 같은 계정을 쓰는 다른 서버에 이름이 있으면 그 이름, 모르면 안내 (D170)', async () => {
    await open([
      host('h1', { credentialId: 'c-key' }),
      host('h2', { alias: 'web1', credentialId: 'c-key', keyFile: 'msp_key' }),
    ], [keyCred], 'h1');
    await waitFor(() => expect(status()).toBe('저장된 키 파일: msp_key'));
    expect(screen.queryByTestId('key-file-hint')).toBeNull();
    cleanup();
    await open([host('h1', { credentialId: 'c-key' })], [keyCred], 'h1', '');
    await waitFor(() => expect(screen.getByTestId('key-file-hint').textContent).toContain('[키 파일 선택]으로 같은 파일을 고르고 저장하면'));
    expect(status()).toBe('저장된 키 사용 중');
  });

  it('인증 방식을 비밀번호로 바꿔 저장하면 keyFile 이 없어진다', async () => {
    const t = await open([host('h1', { credentialId: 'c-key', keyFile: 'id_ed25519' })], [keyCred], 'h1');
    fireEvent.click(await screen.findByRole('button', { name: '비밀번호' }));
    fireEvent.change(screen.getByPlaceholderText(/비밀번호|••/), { target: { value: 'pw' } });
    fireEvent.click(screen.getByRole('button', { name: '저장' }));
    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.keyFile).toBeUndefined();
  });
});

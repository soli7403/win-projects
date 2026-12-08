// 파일 패널 끌어 놓기 복사: 끄는 항목, 탭·칸 위에 머물면 전환, 놓으면 복사 작업 시작.
// 근거: spec/behavior/file-panel.md §2.
import type { DragEvent } from 'react';
import { getBackend, errorMessage } from '../ipc/backend';
import { useApp } from '../state/app';
import { useUi } from '../state/ui';
import { useWorkspace } from '../state/workspace';
import { findPane } from '../lib/layout';
import { cursorLine, promptDirOf } from '../lib/promptDir';
import { termOfSession } from './TerminalView';
import { t } from '../i18n';

export const FILE_MIME = 'application/x-dariterm-files';

interface FileDrag {
  sessionId: string;
  /** 끄는 항목들이 있는 폴더 */
  dir: string;
  paths: string[];
}

let g_drag: FileDrag | null = null;

/** 세션별 파일 패널에서 마지막으로 본 폴더(패널을 닫아도 유지). 탭·칸에 바로 놓을 때의 대상. */
export const lastDir = new Map<string, string>();

export function isFileDrag(e: DragEvent): boolean {
  return !!g_drag && Array.from(e.dataTransfer.types).includes(FILE_MIME);
}

export function startFileDrag(e: DragEvent, d: FileDrag): void {
  g_drag = d;
  e.dataTransfer.setData(FILE_MIME, '1');
  e.dataTransfer.effectAllowed = 'copy';
}

// 끌기 시작한 행은 탭이 바뀌면 사라져 dragend 를 못 받을 수 있어 창에서 정리한다.
function endDrag(): void {
  setTimeout(() => {
    g_drag = null;
  }, 0);
  hoverEnd();
}
if (typeof window !== 'undefined') {
  window.addEventListener('dragend', endDrag);
  window.addEventListener('drop', endDrag);
}

let g_hoverKey = '';
let g_hoverTimer: ReturnType<typeof setTimeout> | undefined;

/** 끄는 중 같은 대상 위에 0.5초 머물면 fn 을 부른다(탭 전환·칸 포커스). */
export function hoverStart(key: string, fn: () => void): void {
  if (g_hoverKey === key) return;
  hoverEnd();
  g_hoverKey = key;
  g_hoverTimer = setTimeout(fn, 500);
}

export function hoverEnd(key?: string): void {
  if (key && key !== g_hoverKey) return;
  clearTimeout(g_hoverTimer);
  g_hoverKey = '';
}

/** 파일 패널을 쓸 수 있는 세션(연결된 SSH 또는 로컬 터미널)인지. */
export function canBrowse(sid: string | null | undefined): boolean {
  const info = sid ? useWorkspace.getState().sessions[sid]?.info : undefined;
  return !!info && info.state === 'connected' && ((info.canSftp && info.protocol === 'ssh') || info.protocol === 'local');
}

/** 탭의 포커스 칸 세션. */
export function tabSessionId(tabId: string): string | null {
  const t = useWorkspace.getState().tabs.find((x) => x.id === tabId);
  if (!t?.focusedPane) return null;
  return findPane(t.root, t.focusedPane)?.sessionId || null;
}

/**
 * 로컬 터미널 화면의 프롬프트에 보이는 폴더(`PS C:\폴더>`, `C:\폴더>` — 커서가 있는 줄). 없으면 빈 글자.
 * PowerShell 은 `cd` 해도 프로세스의 현재 폴더가 바뀌지 않아 백엔드가 읽을 수 없으므로 화면에서 읽어 넘긴다 (file-panel.md §2.6).
 */
async function promptHint(sid: string): Promise<string> {
  const ws = useWorkspace.getState();
  if (ws.sessions[sid]?.info.protocol !== 'local') return '';
  // 다른 탭에 가려 화면에 없는 세션의 터미널도 살아 있다(출력을 계속 받는다).
  const term = termOfSession(sid);
  if (!term) return '';
  // 아직 화면에 쓰지 않은 출력(가려진 탭의 몰아쓰기 대기분 + 터미널의 쓰기 대기열)을 먼저 반영한다.
  ws.flushDeferred(sid);
  await new Promise<void>((done) => {
    const timer = setTimeout(done, PROMPT_SETTLE_MS);
    term.write('', () => {
      clearTimeout(timer);
      done();
    });
  });
  return promptDirOf(cursorLine(term));
}

/** 터미널이 밀린 출력을 다 쓸 때까지 기다리는 최대 시간(ms). 넘으면 지금 화면으로 읽는다. */
const PROMPT_SETTLE_MS = 300;

/**
 * 그 세션의 셸이 지금 있는 폴더(file-panel.md §2.6, D217). 알 수 없으면(백엔드가 빈 글자·오류) 빈 글자.
 * 파일 패널을 열 때의 처음 폴더(§1, D218)와 터미널 칸·탭에 놓을 때의 대상(§2.3)이 함께 쓴다.
 */
export async function shellDir(sid: string): Promise<string> {
  try {
    const hint = await promptHint(sid).catch(() => '');
    const cwd = await getBackend().invoke<string>('sftp.cwd', [sid, hint]);
    return typeof cwd === 'string' ? cwd : '';
  } catch {
    return '';
  }
}

/**
 * 터미널 칸·탭에 놓았을 때의 대상 폴더: 그 세션의 셸이 지금 있는 폴더(file-panel.md §2.3·§2.6, D217).
 * 알 수 없으면 전 규칙 — 파일 패널에서 마지막으로 본 폴더, 없으면 빈 값(= 시작 폴더).
 */
async function terminalDir(sid: string): Promise<string> {
  return (await shellDir(sid)) || lastDir.get(sid) || '';
}

/**
 * 끄는 항목을 dstSid 의 dir 로 복사하는 작업을 시작한다. dir 이 비면 터미널 칸·탭에 놓은 것이다
 * — 그 셸의 현재 폴더, 모르면 그 세션의 마지막 폴더, 없으면 시작 폴더.
 * 같은 이름이 있으면 확인 후 덮어쓴다. 진행은 창 맨 아래 복사 목록에 한 줄로 나온다.
 */
export async function dropFiles(dstSid: string | null, dir: string): Promise<void> {
  const d = g_drag;
  g_drag = null;
  hoverEnd();
  if (!d || d.paths.length === 0 || !dstSid) return;
  const toast = useApp.getState().pushToast;
  if (!canBrowse(dstSid)) {
    toast({ kind: 'error', text: t('drop.badTarget') });
    return;
  }
  const target = dir || (await terminalDir(dstSid));
  // 같은 폴더에 놓거나 끌던 폴더 자신 위에 놓으면 무시한다.
  if (d.sessionId === dstSid && (d.dir === target || d.paths.includes(target))) return;
  try {
    const b = getBackend();
    const r = await b.invoke<{ jobId: string; conflicts: string[] }>('sftp.copy', [d.sessionId, d.paths, dstSid, target, false]);
    if (r.conflicts.length > 0) {
      const first = r.conflicts.slice(0, 5).join(', ');
      const names = r.conflicts.length > 5 ? t('drop.andMore', { names: first, count: r.conflicts.length - 5 }) : first;
      const ok = await useUi.getState().confirm({
        title: t('drop.overwrite'),
        body: t('drop.conflictBody', { names }),
        detail: t('drop.overwriteAsk'),
        okText: t('drop.overwrite'),
        danger: true,
      });
      if (ok) await b.invoke('sftp.copy', [d.sessionId, d.paths, dstSid, target, true]);
    }
  } catch (e) {
    toast({ kind: 'error', text: t('drop.copyFailed', { error: errorMessage(e) }) });
  }
}

export function cancelCopy(jobId: string): void {
  void getBackend().invoke('sftp.cancelCopy', [jobId]).catch(() => undefined);
}

// AI 연결(MCP) 상태 (본창). 근거: spec/behavior/mcp.md, spec/ui/settings.md §9a (D219·D220).
// 백엔드가 127.0.0.1 에서 MCP 서버로 듣고, claude CLI 같은 AI 도구가 사용자가 고른 세션의 출력을 읽는다.
// 설정에서 "AI 가 세션을 다루게 허용"을 켜고 세션마다 "AI 제어 허용"을 켜면 입력·실행·파일 전송도 한다(D220).
// 토큰·등록 명령은 설정 화면이 mcp.status 로 그때그때 읽는다 — 이 저장소에는 두지 않는다.
import { create } from 'zustand';
import { getBackend, errorMessage } from '../ipc/backend';
import { useApp } from './app';
import { useWorkspace, openSessionFor } from './workspace';
import { findPaneBySession } from '../lib/layout';

/** 등록 방법을 보이는 AI 도구(D221). 설정 화면의 고르기 단추 순서다. */
export const MCP_TOOLS = ['claude', 'gemini', 'codex'] as const;
export type McpTool = (typeof MCP_TOOLS)[number];

/** mcp.status·mcp.configure·mcp.resetToken 의 결과. */
export interface McpStatus {
  enabled: boolean;
  port: number;
  allSessions: boolean;
  /** 실제로 듣고 있는지. 켰는데 false 면 error 에 까닭이 있다(포트 사용 중 등). */
  listening: boolean;
  error: string;
  token: string;
  url: string;
  /** claude CLI 에 등록하는 명령 한 줄(토큰 포함, commands.claude 와 같다). 토큰이 아직 없으면 빈 글자. */
  command: string;
  /** AI 도구별 등록 내용(D221). claude·gemini 는 명령 한 줄, codex 는 config.toml 에 넣을 내용. 토큰이 아직 없으면 비어 있다. */
  commands: Partial<Record<McpTool, string>>;
  /** "AI 에 보이기"를 켠 세션 id. */
  shared: string[];
  /** AI 가 세션을 다루게 허용(입력·실행·파일 전송·세션 열기·닫기). 기본 꺼짐 (D220). */
  control: boolean;
  /** 실행·전송·닫기 전에 앱 화면에서 묻기. 기본 켜짐. */
  confirm: boolean;
  /** "AI 제어 허용"을 켠 세션 id. */
  controlled: string[];
}

interface McpStore {
  enabled: boolean;
  listening: boolean;
  allSessions: boolean;
  shared: string[];
  control: boolean;
  controlled: string[];
}

export const useMcp = create<McpStore>(() => ({ enabled: false, listening: false, allSessions: false, shared: [], control: false, controlled: [] }));

function apply(s: Partial<McpStatus> | null | undefined): void {
  if (!s) return;
  useMcp.setState({
    enabled: !!s.enabled,
    listening: !!s.listening,
    allSessions: !!s.allSessions,
    shared: s.shared ?? [],
    control: !!s.control,
    controlled: s.controlled ?? [],
  });
}

/** 지금 상태를 읽는다(설정 화면이 열릴 때). */
export async function loadMcp(): Promise<McpStatus> {
  const s = await getBackend().invoke<McpStatus>('mcp.status');
  apply(s);
  return s;
}

/** 켬·포트·모든 세션·제어 허용·묻기 중 준 것만 바꾼다. */
export async function configureMcp(patch: { enabled?: boolean; port?: number; allSessions?: boolean; control?: boolean; confirm?: boolean }): Promise<McpStatus> {
  const s = await getBackend().invoke<McpStatus>('mcp.configure', [patch]);
  apply(s);
  return s;
}

/** 토큰을 새로 만든다. 옛 토큰으로 등록한 AI 도구는 다시 등록해야 한다. */
export async function resetMcpToken(): Promise<McpStatus> {
  const s = await getBackend().invoke<McpStatus>('mcp.resetToken');
  apply(s);
  return s;
}

/** 세션 하나를 AI 에 보이거나 감춘다. 감추면 제어 허용도 꺼진다. */
export async function shareSession(sessionId: string, on: boolean): Promise<void> {
  try {
    await getBackend().invoke('mcp.share', [sessionId, on]);
  } catch (e) {
    useApp.getState().pushToast({ kind: 'error', text: errorMessage(e) });
  }
}

/** 세션 하나에 "AI 제어 허용"을 켜거나 끈다. 켜면 AI 에 보이기도 켜진다 (D220). */
export async function controlSession(sessionId: string, on: boolean): Promise<void> {
  try {
    await getBackend().invoke('mcp.control', [sessionId, on]);
  } catch (e) {
    useApp.getState().pushToast({ kind: 'error', text: errorMessage(e) });
  }
}

/** 이 세션이 지금 AI 에 보이는지(듣는 중이고, 모든 세션 보이기이거나 이 세션을 켰을 때). */
export function isShared(st: McpStore, sessionId: string): boolean {
  return st.listening && (st.allSessions || st.shared.includes(sessionId));
}

/** 이 세션을 지금 AI 가 다룰 수 있는지(듣는 중이고, 설정에서 제어를 켰고, 이 세션에 허용했을 때). */
export function isControlled(st: McpStore, sessionId: string): boolean {
  return st.listening && st.control && st.controlled.includes(sessionId);
}

/** AI 가 낸 "세션 열기"(ui.request kind mcpOpen): 그 서버를 새 탭으로 열고 세션 id 를 답한다. 승인은 백엔드가 먼저 받았다. */
export async function mcpOpenSession(requestId: string, hostId: string): Promise<void> {
  const b = getBackend();
  try {
    const info = await openSessionFor(hostId);
    if (!info) {
      b.reply(requestId, { error: 'the session could not be opened' });
      return;
    }
    useWorkspace.getState().openInNewTab(info);
    b.reply(requestId, { sessionId: info.id });
  } catch (e) {
    b.reply(requestId, { error: errorMessage(e) });
  }
}

/** AI 가 낸 "세션 닫기"(ui.request kind mcpClose): 그 세션이 있는 칸을 닫고 true 를 답한다. 칸이 없으면 세션만 닫는다. */
export async function mcpCloseSession(requestId: string, sessionId: string): Promise<void> {
  const b = getBackend();
  try {
    const ws = useWorkspace.getState();
    const pane = ws.tabs.map((t) => findPaneBySession(t.root, sessionId)).find((p) => !!p);
    if (pane) await ws.closePane(pane.id, true);
    else {
      await b.invoke('session.close', [sessionId]);
      ws.removeSession(sessionId);
    }
    b.reply(requestId, true);
  } catch {
    b.reply(requestId, false);
  }
}

/** 이벤트 구독. 해제 함수를 돌려준다. */
export function subscribeMcpEvents(): () => void {
  const off = getBackend().on('mcp.state', (s: Partial<McpStatus>) => apply(s));
  void loadMcp().catch(() => undefined);
  return off;
}

// 백엔드 인증·확인 요청(ui.request) 큐. 근거: spec/ipc.md §3, spec/ui/dialogs.md §4.
// 요청은 순서대로 한 번에 하나씩 보이며, 응답은 Reply(requestId, 값JSON) 으로 돌려준다.
import { create } from 'zustand';
import { getBackend } from '../ipc/backend';

export type UiRequest =
  | { requestId: string; kind: 'hostkey'; sessionTitle: string; hostPort: string; keyType: string; fingerprint: string; changed: boolean; oldFingerprint?: string }
  /** reason: SSH 키 로그인이 안 돼 비밀번호로 넘어온 까닭(D177) — 창 위쪽 안내 상자로 보인다. */
  | { requestId: string; kind: 'password'; sessionTitle: string; prompt: string; username: string; allowSave: boolean; failed?: boolean; reason?: string }
  | { requestId: string; kind: 'keyboard'; sessionTitle: string; name: string; instructions: string; prompts: { prompt: string; echo: boolean }[] }
  | { requestId: string; kind: 'passphrase'; sessionTitle: string }
  | { requestId: string; kind: 'username'; sessionTitle: string }
  /** 이어 보내기(D176): resume = 남은 파일을 이을지, verify = 서버가 checksum 을 못 구할 때 다시 읽어 확인할지. 크기는 바이트. */
  | { requestId: string; kind: 'resume' | 'verify'; sessionTitle: string; name: string; srcSize: number; dstSize: number; multi: boolean }
  /**
   * AI 연결(MCP)의 승인 질문(D220, spec/behavior/mcp.md). action: type·run·list·read·upload·download·open·close.
   * target = 서버(user@host:port 등), env = 환경 표시(prod·stage·dev·빈 글), detail = 입력할 글·경로.
   * danger = 위험 명령 패턴에 걸림, toProgram = 프롬프트가 아니라 돌고 있는 프로그램에 입력, canRemember = "다시 묻지 않기"를 보일지, rememberWord = 그때 기억할 명령의 첫 낱말.
   * 답은 {ok, remember}. 닫기는 거절.
   */
  | { requestId: string; kind: 'mcpApprove'; action: string; sessionTitle: string; target: string; env: string; detail: string; danger: boolean; toProgram: boolean; canRemember: boolean; rememberWord?: string; exitMark?: boolean };

interface RequestState {
  queue: UiRequest[];
  push: (r: UiRequest) => void;
  /** 맨 앞 요청에 답한다. value=null 이면 취소. */
  answer: (value: unknown) => void;
  /** 그 id 의 요청이 맨 앞일 때만 답한다 — 창이 바뀌는 순간의 누름이 다음 질문에 들어가지 않게 (D220). */
  answerFor: (requestId: string, value: unknown) => void;
  /** 백엔드가 그 질문을 거뒀다(ui.requestGone — 시한·요청 취소). 답하지 않고 큐에서 뺀다. */
  drop: (requestId: string) => void;
}

export const useRequests = create<RequestState>((set, get) => ({
  queue: [],
  push: (r) => set((s) => ({ queue: [...s.queue, r] })),
  answer(value) {
    const [first, ...rest] = get().queue;
    if (!first) return;
    set({ queue: rest });
    getBackend().reply(first.requestId, value);
  },
  answerFor(requestId, value) {
    if (get().queue[0]?.requestId === requestId) get().answer(value);
  },
  drop: (requestId) => set((s) => ({ queue: s.queue.filter((r) => r.requestId !== requestId) })),
}));

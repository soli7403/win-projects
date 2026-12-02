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
  | { requestId: string; kind: 'resume' | 'verify'; sessionTitle: string; name: string; srcSize: number; dstSize: number; multi: boolean };

interface RequestState {
  queue: UiRequest[];
  push: (r: UiRequest) => void;
  /** 맨 앞 요청에 답한다. value=null 이면 취소. */
  answer: (value: unknown) => void;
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
}));

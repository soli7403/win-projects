// 프런트↔백엔드 어댑터. 근거: spec/ipc.md §1, §4.
// 백엔드는 Wails v3 런타임(@wailsio/runtime)으로 부른다(D182): 메서드는 이름(`main.App.Invoke` 등)으로 부르고,
// 이벤트는 Events.On 으로 받는다. 백엔드는 이벤트 값들을 언제나 배열 하나로 실어 보내므로(main.go Emitter)
// 여기서 펼쳐 콜백 인자로 준다 — 화면 코드는 v2 때와 같은 (…args) 모양으로 받는다.
// Wails 가 넣는 전역(window._wails.invoke)이 없으면 가짜 백엔드(fakeBackend.ts)를 쓴다(개발 서버·테스트).

import { t } from '../i18n';
import { createInputQueue } from './inputQueue';

export type EventName =
  | 'session.data'
  | 'session.state'
  | 'session.traffic'
  | 'ui.request'
  | 'ui.requestGone'
  | 'transfer.update'
  | 'copyjob.update'
  | 'vault.changed'
  | 'store.changed'
  | 'toast'
  | 'sync.status'
  | 'update.available'
  | 'monitor.state'
  | 'monitor.sample'
  | 'monitor.window'
  | 'monitor.dock'
  | 'mlog.state'
  | 'mlog.window'
  | 'mlog.dock'
  | 'mlog.lines'
  | 'mlog.focus'
  | 'mcp.state'
  | 'editor.request'
  | 'compare.request'
  | 'compare.progress';

export type EventHandler = (...args: any[]) => void;

export interface Backend {
  /** 요청-응답. 값이 없으면 undefined. 오류는 Error 로 거부된다. */
  invoke<T = any>(channel: string, args?: unknown[]): Promise<T>;
  /** 터미널 입력. 응답 없음. */
  termInput(sessionId: string, text: string): void;
  /** 터미널 크기. 응답 없음. */
  termResize(sessionId: string, cols: number, rows: number): void;
  /** 백엔드가 낸 ui.request 에 대한 답. 응답 없음. */
  reply(requestId: string, value: unknown): void;
  /** 이벤트 구독. 구독 해제 함수를 돌려준다. */
  on(event: EventName, handler: EventHandler): () => void;
}

interface WailsAppBinding {
  Invoke(channel: string, argsJson: string): Promise<string>;
  /** Wails 는 백엔드 처리가 끝나면 풀리는 Promise 를 돌려준다. */
  TermInput(sessionId: string, text: string): Promise<void> | void;
  TermResize(sessionId: string, cols: number, rows: number): void;
  Reply(requestId: string, valueJson: string): void;
}

interface WailsRuntime {
  EventsOn(event: string, cb: (...data: any[]) => void): () => void;
}

declare global {
  interface Window {
    /** Wails v3 가 창마다 넣는 전역. invoke 가 있으면 실제 앱 안이다. */
    _wails?: { invoke?: unknown };
  }
}

/** 백엔드 Go 메서드의 이름(Wails v3 바인딩: 패키지.타입.메서드). */
const APP_METHOD = (name: keyof WailsAppBinding) => `main.App.${name}`;

/** 이벤트 값(배열 하나)을 콜백 인자로 펼친다. 배열이 아니면(다른 출처) 그 값 하나로. */
export function eventArgs(data: unknown): unknown[] {
  if (Array.isArray(data)) return data;
  return data === undefined || data === null ? [] : [data];
}

/** @wailsio/runtime 을 v2 모양의 바인딩·런타임으로 감싼다. 런타임은 실제 앱 안에서만 불러온다(가짜 백엔드·시험에서는 안 씀). */
async function loadWailsV3(): Promise<{ app: WailsAppBinding; runtime: WailsRuntime }> {
  const { Call, Events } = await import('@wailsio/runtime');
  const call = (name: keyof WailsAppBinding, ...args: unknown[]) => Call.ByName(APP_METHOD(name), ...args) as Promise<any>;
  const app: WailsAppBinding = {
    Invoke: (channel, argsJson) => call('Invoke', channel, argsJson),
    TermInput: (sessionId, text) => call('TermInput', sessionId, text),
    TermResize: (sessionId, cols, rows) => void call('TermResize', sessionId, cols, rows).catch(() => undefined),
    Reply: (requestId, valueJson) => void call('Reply', requestId, valueJson).catch(() => undefined),
  };
  const runtime: WailsRuntime = {
    EventsOn: (event, cb) => Events.On(event, (ev: { data: unknown }) => cb(...eventArgs(ev.data))),
  };
  return { app, runtime };
}

function errorMessage(e: unknown): string {
  if (typeof e === 'string') return e;
  if (e && typeof e === 'object' && 'message' in e) return String((e as { message: unknown }).message);
  return String(e);
}

/** Wails 전역이 있을 때의 실제 어댑터. */
export function createWailsBackend(app: WailsAppBinding, runtime: WailsRuntime | undefined): Backend {
  // 세션별로 한 번에 한 호출만 띄워 입력 순서를 지킨다(inputQueue.ts).
  const sendInput = createInputQueue((sessionId, text) => app.TermInput(sessionId, text));
  return {
    async invoke<T = any>(channel: string, args: unknown[] = []): Promise<T> {
      let raw: string;
      try {
        raw = await app.Invoke(channel, JSON.stringify(args));
      } catch (e) {
        throw new Error(errorMessage(e));
      }
      return (raw ? JSON.parse(raw) : undefined) as T;
    },
    termInput: (sessionId, text) => sendInput(sessionId, text),
    termResize: (sessionId, cols, rows) => app.TermResize(sessionId, cols, rows),
    reply: (requestId, value) => app.Reply(requestId, JSON.stringify(value ?? null)),
    on(event, handler) {
      if (!runtime) return () => undefined;
      return runtime.EventsOn(event, handler);
    },
  };
}

let current: Backend | null = null;

/** 현재 백엔드. 앱 시작 시 initBackend 로 정한 뒤 사용한다. */
export function getBackend(): Backend {
  if (!current) throw new Error(t('backend.notReady'));
  return current;
}

export function setBackend(b: Backend | null): void {
  current = b;
}

export function isRealBackend(): boolean {
  return typeof window !== 'undefined' && !!window._wails?.invoke;
}

/**
 * Wails 전역이 있으면 실제 어댑터, 없으면 개발·테스트용 가짜 백엔드를 고른다.
 * 가짜 백엔드 모듈은 필요할 때만 불러온다(운영 번들에서 분리).
 */
let initPromise: Promise<void> | null = null;

export function initBackend(): Promise<void> {
  // StrictMode 의 이중 실행에도 백엔드를 한 번만 만든다.
  if (!initPromise) {
    initPromise = (async () => {
      if (isRealBackend()) {
        const { app, runtime } = await loadWailsV3();
        current = createWailsBackend(app, runtime);
        return;
      }
      const { createFakeBackend } = await import('./fakeBackend');
      current = createFakeBackend();
    })();
  }
  return initPromise;
}

export { errorMessage };

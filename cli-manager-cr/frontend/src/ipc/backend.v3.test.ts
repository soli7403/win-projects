// Wails v3 어댑터(D182): 백엔드는 이벤트 값들을 배열 하나로 보내고, 어댑터가 펼쳐 콜백 인자로 준다.
import { describe, expect, it, vi } from 'vitest';
import { createWailsBackend, eventArgs, isRealBackend } from './backend';

describe('eventArgs', () => {
  it('배열이면 펼치고, 값 하나면 그 값만, 없으면 빈 인자', () => {
    expect(eventArgs(['s1', 'data'])).toEqual(['s1', 'data']);
    expect(eventArgs([{ id: 's1' }])).toEqual([{ id: 's1' }]);
    expect(eventArgs([])).toEqual([]);
    expect(eventArgs({ kind: 'ok' })).toEqual([{ kind: 'ok' }]);
    expect(eventArgs(null)).toEqual([]);
    expect(eventArgs(undefined)).toEqual([]);
  });
});

describe('createWailsBackend', () => {
  it('Invoke 의 JSON 을 풀고, 이벤트 콜백에 펼친 인자를 준다', async () => {
    const app = {
      Invoke: vi.fn(async () => '{"ok":true}'),
      TermInput: vi.fn(async () => undefined),
      TermResize: vi.fn(),
      Reply: vi.fn(),
    };
    let fire: ((...a: unknown[]) => void) | undefined;
    const runtime = { EventsOn: vi.fn((_e: string, cb: (...a: unknown[]) => void) => { fire = cb; return () => undefined; }) };
    const b = createWailsBackend(app, runtime);
    expect(await b.invoke('store.get', [1])).toEqual({ ok: true });
    expect(app.Invoke).toHaveBeenCalledWith('store.get', '[1]');
    const seen: unknown[][] = [];
    b.on('session.data', (...a) => seen.push(a));
    fire?.(...eventArgs(['s1', 'hello']));
    expect(seen).toEqual([['s1', 'hello']]);
  });

  it('Wails 전역(window._wails.invoke)이 없으면 실제 백엔드가 아니다', () => {
    expect(isRealBackend()).toBe(false);
  });
});

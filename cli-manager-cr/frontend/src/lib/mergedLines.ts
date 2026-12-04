// 통합 로그 창의 줄 보관소: 최근 N줄 + 필터를 통과한 줄 목록 + 일시 정지 동안의 대기열.
// 근거: spec/behavior/merged-log.md §4, spec/ui/merged-log.md §2 (D188). 화면(가상 스크롤)과 따로 시험한다.

/** 줄 하나. kind 가 있으면 표시 줄(start·end·closed·down·up·alt·skip)이고 text 는 백엔드가 만든 표시 글. */
export interface MLine {
  sid: string;
  t: number;
  text: string;
  kind: string;
  label: string;
}

/** 백엔드가 보내는 줄 [세션 id, 시각, 글, 종류, 이름] → MLine. */
export function toMLine(raw: unknown[]): MLine {
  return { sid: String(raw[0] ?? ''), t: Number(raw[1] ?? 0), text: String(raw[2] ?? ''), kind: String(raw[3] ?? ''), label: String(raw[4] ?? '') };
}

export const MAX_LINES_DEFAULT = 200000;
export const MAX_LINES_MIN = 50000;
export const MAX_LINES_MAX = 1000000;

/** 설정 값 → 보관 줄 수(범위 밖·숫자가 아니면 기본/끝값). */
export function clampMaxLines(v: unknown): number {
  const n = typeof v === 'number' && Number.isFinite(v) ? Math.round(v) : MAX_LINES_DEFAULT;
  return Math.min(MAX_LINES_MAX, Math.max(MAX_LINES_MIN, n));
}

export interface FilterSpec {
  text: string;
  regex: boolean;
  /** 일치하는 줄을 뺀다(아니면 일치하는 줄만 남긴다). */
  exclude: boolean;
  /** 숨긴 세션들. */
  hidden: ReadonlySet<string>;
}

/** 필터를 줄 판정 함수로. 정규식이 틀리면 invalid=true 이고 글 필터는 걸지 않는다(숨기기는 건다). 표시 줄은 글 필터를 받지 않는다. */
export function compileFilter(f: FilterSpec): { match: (l: MLine) => boolean; invalid: boolean } {
  let test: ((s: string) => boolean) | null = null;
  let invalid = false;
  if (f.text) {
    if (f.regex) {
      try {
        const re = new RegExp(f.text, 'i');
        test = (s) => re.test(s);
      } catch {
        invalid = true;
      }
    } else {
      const needle = f.text.toLowerCase();
      test = (s) => s.toLowerCase().includes(needle);
    }
  }
  const hidden = f.hidden;
  const exclude = f.exclude;
  return {
    invalid,
    match: (l) => {
      if (l.sid && hidden.has(l.sid)) return false;
      if (!test || l.kind) return true;
      return test(l.text) !== exclude;
    },
  };
}

/**
 * 줄 보관소. 줄마다 "절대 번호"(받은 순서, 지워져도 바뀌지 않음)가 있고, view 는 필터를 통과한 절대 번호 목록이다.
 * 넘치면 오래된 줄을 한꺼번에(한도의 10%씩) 지워 비용을 나눈다.
 */
export class LineStore {
  private lines: MLine[] = [];
  /** lines[0] 의 절대 번호. */
  private base = 0;
  /** 필터를 통과한 줄의 절대 번호(오름차순). */
  private view: number[] = [];
  private match: (l: MLine) => boolean = () => true;
  private held: MLine[] = [];
  private paused = false;
  /** 바뀔 때마다 늘어난다(화면이 다시 그릴지 정한다). */
  version = 0;
  /** 지금까지 받은 줄 수(늘기만 함, 일시 정지 중 쌓인 것 포함) — 성능 확인용. */
  received = 0;
  /** 지금까지 view 에 들어온 줄 수(늘기만 함) — "새 줄 n개" 계산용. */
  viewAppended = 0;
  /** 지금까지 view 앞에서 지운 줄 수(늘기만 함) — 화면이 스크롤 위치를 고친다. */
  viewTrimmed = 0;
  /** 가장 긴 글 길이(가로 스크롤 폭). */
  maxText = 0;
  /** 지금 끊겨 있는 세션(down 표시 줄을 받았고 아직 up·start 가 없음) — 알약의 [끊김]. */
  private down = new Set<string>();

  constructor(private max = MAX_LINES_DEFAULT) {}

  get total(): number {
    return this.lines.length;
  }
  get shown(): number {
    return this.view.length;
  }
  /** 일시 정지 동안 쌓인 줄 수. */
  get heldCount(): number {
    return this.held.length;
  }
  get isPaused(): boolean {
    return this.paused;
  }

  /** view 의 i 번째 줄. */
  at(i: number): MLine | undefined {
    const abs = this.view[i];
    return abs === undefined ? undefined : this.lines[abs - this.base];
  }

  /** 지금 보이는(필터 적용) 모든 줄. */
  visible(): MLine[] {
    return this.view.map((abs) => this.lines[abs - this.base]);
  }

  /** 세션이 끊겨 있는지(표시 줄로 안다 — 일시 정지 중에도 바로 바뀐다). */
  isDown(sid: string): boolean {
    return this.down.has(sid);
  }

  append(batch: MLine[]): void {
    if (!batch.length) return;
    this.received += batch.length;
    for (const l of batch) {
      if (l.kind === 'down') this.down.add(l.sid);
      else if (l.kind === 'up' || l.kind === 'start' || l.kind === 'end' || l.kind === 'closed') this.down.delete(l.sid);
    }
    if (this.paused) {
      for (const l of batch) this.held.push(l);
      if (this.held.length > this.max) this.held.splice(0, this.held.length - this.max);
      this.version++;
      return;
    }
    this.add(batch);
  }

  private add(batch: MLine[]): void {
    for (const l of batch) {
      const abs = this.base + this.lines.length;
      this.lines.push(l);
      if (l.text.length > this.maxText) this.maxText = Math.min(l.text.length, 2000);
      if (this.match(l)) {
        this.view.push(abs);
        this.viewAppended++;
      }
    }
    this.trim(false);
    this.version++;
  }

  /** 한도를 넘으면 오래된 줄을 지운다(force 가 아니면 10% 여유를 두고 한꺼번에). */
  private trim(force: boolean): void {
    const slack = force ? 0 : Math.max(1000, Math.floor(this.max / 10));
    if (this.lines.length <= this.max + slack) return;
    const drop = this.lines.length - this.max;
    this.lines.splice(0, drop);
    this.base += drop;
    let cut = 0;
    while (cut < this.view.length && this.view[cut] < this.base) cut++;
    if (cut) {
      this.view.splice(0, cut);
      this.viewTrimmed += cut;
    }
  }

  setMax(max: number): void {
    this.max = max;
    this.trim(true);
    this.version++;
  }

  setFilter(match: (l: MLine) => boolean): void {
    this.match = match;
    this.view = [];
    for (let i = 0; i < this.lines.length; i++) if (match(this.lines[i])) this.view.push(this.base + i);
    this.version++;
  }

  /** 일시 정지: 받은 줄을 보관소에 넣지 않고 쌓아 둔다(화면이 멈춘다). 풀면 쌓인 줄을 넣는다. */
  setPaused(on: boolean): void {
    if (this.paused === on) return;
    this.paused = on;
    if (!on && this.held.length) {
      const held = this.held;
      this.held = [];
      this.add(held);
    }
    this.version++;
  }

  clear(): void {
    this.base += this.lines.length;
    this.lines = [];
    this.view = [];
    this.held = [];
    this.maxText = 0;
    this.version++;
  }
}

const WIDE = /[\u1100-\u115f\u2e80-\ua4cf\uac00-\ud7a3\uf900-\ufaff\ufe30-\ufe4f\uff00-\uff60\uffe0-\uffe6]/;

/** 고정폭 글꼴에서의 표시 폭(ch) — 한글·한자·전각은 두 칸. 이름 칸 폭을 정한다. */
export function textWidth(s: string): number {
  let w = 0;
  for (const ch of s) w += WIDE.test(ch) ? 2 : 1;
  return w;
}

const pad = (n: number, w = 2) => String(n).padStart(w, '0');

/** HH:MM:SS.mmm (이 PC 시간대). */
export function fmtClock(ms: number): string {
  const d = new Date(ms);
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}.${pad(d.getMilliseconds(), 3)}`;
}

/** 저장 줄: `YYYY-MM-DD HH:MM:SS.mmm  이름  글\n` (백엔드 FormatLine 과 같은 모양). */
export function fmtSaveLine(l: MLine): string {
  const d = new Date(l.t);
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${fmtClock(l.t)}  ${l.label}  ${l.text}\n`;
}

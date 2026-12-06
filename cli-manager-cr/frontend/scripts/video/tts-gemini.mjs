// 사용법 영상 음성 — Google Gemini API 음성 합성(사용자 계정, 2026-12-05). 대본 글만 Google 로 보내고 화면은 보내지 않는다.
// 키는 저장소에 두지 않는다: 환경 변수 GEMINI_API_KEY(Google AI Studio 에서 발급)에서만 읽는다.
// 모델은 GEMINI_TTS_MODEL 로 바꿀 수 있다(기본 아래 값 — 이름이 바뀌었으면 AI Studio 의 TTS 모델 이름으로).
// 응답은 PCM(16bit, 24kHz, mono) base64 라 wav 머리를 붙여 저장한다.
import fs from 'node:fs';
import path from 'node:path';

export const GEMINI_VOICES = { ko: 'Kore', en: 'Kore' };
const DEFAULT_MODEL = 'gemini-2.5-flash-preview-tts';
// 말투 지시(읽지 않고 따르기만 한다).
export const GEMINI_STYLE = {
  ko: '다음 문장을 소프트웨어 사용법 영상의 내레이션처럼 차분하고 친근하게, 또렷한 표준어로 읽어 주세요:',
  en: 'Read the following like a calm, friendly software tutorial narrator:',
};

export function geminiModel() {
  return process.env.GEMINI_TTS_MODEL || DEFAULT_MODEL;
}

// 429 응답이 알려 주는 기다릴 시간(RetryInfo.retryDelay, 예: "34s"). 없으면 null.
function retryDelayMs(text) {
  const m = /"retryDelay"\s*:\s*"(\d+(?:\.\d+)?)s"/.exec(text);
  return m ? Math.ceil(Number(m[1]) * 1000) : null;
}

export function geminiConfigured() {
  return !!process.env.GEMINI_API_KEY;
}

function wav(pcm, rate = 24000) {
  const h = Buffer.alloc(44);
  h.write('RIFF', 0);
  h.writeUInt32LE(36 + pcm.length, 4);
  h.write('WAVE', 8);
  h.write('fmt ', 12);
  h.writeUInt32LE(16, 16);
  h.writeUInt16LE(1, 20); // PCM
  h.writeUInt16LE(1, 22); // mono
  h.writeUInt32LE(rate, 24);
  h.writeUInt32LE(rate * 2, 28);
  h.writeUInt16LE(2, 32);
  h.writeUInt16LE(16, 34);
  h.write('data', 36);
  h.writeUInt32LE(pcm.length, 40);
  return Buffer.concat([h, pcm]);
}

// 여러 줄을 한 번에 읽힐 때 덧붙이는 지시 — 문단 사이 쉼에서 잘라 줄별 음성으로 나눈다.
const BATCH_HINT = {
  ko: '문단과 문단 사이에서는 2초씩 쉬어 주세요.',
  en: 'Pause for two seconds between paragraphs.',
};

async function request(url, key, text, name, label) {
  const body = {
    contents: [{ parts: [{ text }] }],
    generationConfig: { responseModalities: ['AUDIO'], speechConfig: { voiceConfig: { prebuiltVoiceConfig: { voiceName: name } } } },
  };
  let res;
  let errText = '';
  for (let attempt = 0; attempt < 6; attempt++) {
    res = await fetch(url, { method: 'POST', headers: { 'x-goog-api-key': key, 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
    if (res.status !== 429 && res.status < 500) break;
    errText = await res.text();
    // 하루 한도(무료 등급은 모델별 하루 10회)는 기다려도 소용없다 — 태평양 시각 자정(한국 17시)에 다시 채워진다.
    if (/per ?day/i.test(errText)) throw new Error(`Gemini 음성 하루 요청 한도를 다 썼습니다(무료 등급 하루 10회, 한국 시각 17시에 다시 채워짐). 원문: ${errText.slice(0, 400)}`);
    // 분당 한도는 서버가 알려 준 만큼(없으면 점점 길게) 기다린다.
    const wait = (retryDelayMs(errText) ?? 10000 * (attempt + 1)) + 1000;
    console.log(`tts(gemini): ${res.status}, ${Math.round(wait / 1000)}s 기다림 (${label})`);
    await new Promise((r) => setTimeout(r, wait));
  }
  if (!res.ok) throw new Error(`Gemini 음성 실패 ${res.status}: ${(errText || (await res.text())).slice(0, 600)}`);
  const j = await res.json();
  const data = j.candidates?.[0]?.content?.parts?.find((p) => p.inlineData)?.inlineData?.data;
  if (!data) throw new Error(`Gemini 음성 응답에 소리가 없습니다: ${JSON.stringify(j).slice(0, 300)}`);
  return Buffer.from(data, 'base64');
}

/**
 * 한 번에 읽힌 소리(PCM 16bit mono)를 n 조각으로 자른다.
 * 문단 사이 쉼이 문장 사이 쉼보다 길다는 보장이 없어(지시해도 지키지 않음), 글 길이 비율로 경계가 있을 시각을 예상하고
 * 그 근처의 쉼을 고른다(동적 계획법 — 예상 시각에서 멀수록, 쉼이 짧을수록 비용). 조각 길이가 글과 안 맞으면 null.
 */
export function splitPcm(pcm, texts, rate = 24000) {
  const n = texts.length;
  if (n === 1) return [pcm];
  const win = Math.round(rate * 0.02); // 20ms 창
  const nWin = Math.floor(pcm.length / 2 / win);
  const rms = new Float64Array(nWin);
  let peak = 0;
  for (let w = 0; w < nWin; w++) {
    let sum = 0;
    for (let i = 0; i < win; i++) {
      const v = pcm.readInt16LE((w * win + i) * 2);
      sum += v * v;
    }
    rms[w] = Math.sqrt(sum / win);
    if (rms[w] > peak) peak = rms[w];
  }
  const quiet = peak * 0.03; // 약 -30 dB 아래를 쉼으로 본다
  const runs = [];
  let start = -1;
  for (let w = 0; w <= nWin; w++) {
    const q = w < nWin && rms[w] < quiet;
    if (q && start < 0) start = w;
    if (!q && start >= 0) {
      runs.push({ a: start, b: w });
      start = -1;
    }
  }
  const first = runs[0]?.a === 0 ? runs[0].b : 0;
  const last = runs.at(-1)?.b === nWin ? runs.at(-1).a : nWin;
  const cand = runs.filter((r) => r.a > first && r.b < last && r.b - r.a >= 12); // 0.24초 이상 쉼만 후보
  if (cand.length < n - 1) return null;
  // 줄마다 무게 = 글자 수 + 줄 안 문장 끝마다 쉼 몫(약 1초어치 글자). 줄 사이에도 같은 몫.
  const chars = texts.map((t) => [...t.replace(/\s+/g, ' ').trim()].length);
  const totalChars = chars.reduce((x, y) => x + y, 0);
  const inner = texts.map((t) => Math.max(0, (t.trim().match(/[.!?。](\s|$)/g)?.length ?? 1) - 1));
  const pauses = inner.reduce((x, y) => x + y, 0) + (n - 1);
  const cps = totalChars / Math.max(1, (last - first) * 0.02 - pauses * 1.0); // 초당 글자 수
  const weight = chars.map((c, k) => c + inner[k] * cps);
  // 문단마다 길이가 글자 몫에 맞는지로 경계를 고른다(앞 오차가 뒤로 번지지 않게). 쉼이 짧을수록 벌점.
  // 문단 사이 쉼 길이는 모델마다 달라 전체 배율(scale)은 고른 경계로 실제 길이를 재어 몇 번 다시 맞춘다.
  const base = weight.map((w) => (w / cps) * 50); // 창 단위 예상 길이
  const pz = (r) => Math.max(0, 50 - (r.b - r.a)) / 12.5;
  const m = cand.length;
  const solve = (scale) => {
    const segCost = (a, b, k) => (Math.log(Math.max(1, b - a) / (base[k] * scale)) / 0.25) ** 2;
    const dp = Array.from({ length: n - 1 }, () => new Float64Array(m).fill(Infinity));
    const from = Array.from({ length: n - 1 }, () => new Int32Array(m).fill(-1));
    for (let j = 0; j < m; j++) dp[0][j] = segCost(first, cand[j].a, 0) + pz(cand[j]);
    for (let k = 1; k < n - 1; k++) {
      for (let j = k; j < m; j++) {
        for (let i = k - 1; i < j; i++) {
          if (dp[k - 1][i] === Infinity) continue;
          const v = dp[k - 1][i] + segCost(cand[i].b, cand[j].a, k) + pz(cand[j]);
          if (v < dp[k][j]) {
            dp[k][j] = v;
            from[k][j] = i;
          }
        }
      }
    }
    let j = -1;
    let best = Infinity;
    for (let x = 0; x < m; x++) {
      const v = dp[n - 2][x] + segCost(cand[x].b, last, n - 1);
      if (v < best) {
        best = v;
        j = x;
      }
    }
    if (j < 0) return null;
    const cuts = new Array(n - 1);
    for (let k = n - 2; k >= 0; k--) {
      cuts[k] = cand[j];
      j = from[k][j];
    }
    return { cuts, best };
  };
  // 배율을 몇 군데서 시작해 각각 맞춘 뒤 비용이 가장 낮은 것을 쓴다(한 곳에서만 시작하면 엉뚱한 쉼에 머물 수 있다).
  let pick = null;
  for (const start of [1, 0.85, 0.7, 0.55]) {
    let scale = start;
    let r = null;
    for (let it = 0; it < 6; it++) {
      r = solve(scale);
      if (!r) break;
      const speech = last - first - r.cuts.reduce((s, c) => s + (c.b - c.a), 0);
      const next = speech / base.reduce((x, y) => x + y, 0);
      if (Math.abs(next - scale) < 0.01) break;
      scale = next;
    }
    if (r && (!pick || r.best < pick.best)) pick = r;
  }
  if (!pick) return null;
  const cuts = pick.cuts;
  const pad = 3; // 앞뒤 60ms 남김
  const segs = [];
  for (let k = 0; k < n; k++) {
    const a = Math.max(0, (k === 0 ? first : cuts[k - 1].b) - pad);
    const b = Math.min(nWin, (k === n - 1 ? last : cuts[k].a) + pad);
    segs.push(pcm.subarray(a * win * 2, b * win * 2));
  }
  const per = segs.map((sg, k) => sg.length / weight[k]);
  const med = [...per].sort((x, y) => x - y)[Math.floor(n / 2)];
  if (per.some((v) => v < med * 0.55 || v > med * 1.8)) return null;
  return segs;
}

/**
 * lines: [{id, text}] → dir/<id>.wav.
 * 기본은 한 번의 요청으로 모두 읽히고 쉼에서 자른다(무료 등급 하루 10회 한도 절약). perLine 이면 한 줄씩 요청한다.
 */
export async function geminiSynthesize(lines, lang, dir, { voice, perLine = false, batchFile } = {}) {
  const key = process.env.GEMINI_API_KEY;
  if (!key) throw new Error('GEMINI_API_KEY 환경 변수가 없습니다 (docs/video/README.md "음성")');
  const model = geminiModel();
  const name = voice || GEMINI_VOICES[lang];
  const url = `https://generativelanguage.googleapis.com/v1beta/models/${model}:generateContent`;
  const style = GEMINI_STYLE[lang] ?? GEMINI_STYLE.en;
  if (!perLine && lines.length > 1) {
    const hint = BATCH_HINT[lang] ?? BATCH_HINT.en;
    // 받은 소리는 batchFile 에 남겨, 자르기가 실패해도 다시 요청하지 않고 다시 자를 수 있게 한다.
    let pcm;
    const saved = batchFile && fs.existsSync(batchFile);
    if (saved) pcm = fs.readFileSync(batchFile).subarray(44);
    else {
      pcm = await request(url, key, `${style.replace(/:$/, '')} ${hint}:\n\n${lines.map((l) => l.text).join('\n\n')}`, name, `${lines.length} lines`);
      if (batchFile) fs.writeFileSync(batchFile, wav(pcm));
    }
    fs.writeFileSync(path.join(dir, 'gemini-batch.wav'), wav(pcm));
    const segs = splitPcm(pcm, lines.map((l) => l.text));
    if (!segs) {
      // 자르지 못한 소리는 캐시에서 빼 둔다(.failed.wav) — 다음 실행은 새로 요청한다.
      // 자르기를 고친 뒤 같은 소리로 다시 해 보려면 이름을 되돌린다.
      const failed = batchFile && fs.existsSync(batchFile) ? batchFile.replace(/\.wav$/, '.failed.wav') : '';
      if (failed) fs.renameSync(batchFile, failed);
      throw new Error(`Gemini 음성을 문단별로 자르지 못했습니다(쉼이 모자라거나 길이가 글과 안 맞음). 받은 소리: ${path.join(dir, 'gemini-batch.wav')}${failed ? ` (캐시에서 뺌: ${path.basename(failed)})` : ''} — 다시 실행하면 새로 요청, 한 줄씩 요청하려면 --per-line`);
    }
    lines.forEach((l, k) => fs.writeFileSync(path.join(dir, `${l.id}.wav`), wav(segs[k])));
    console.log(`tts(gemini ${model} ${name}): ${lines.length} lines ${saved ? 'from saved batch' : 'in 1 request'}`);
    return;
  }
  for (const l of lines) fs.writeFileSync(path.join(dir, `${l.id}.wav`), wav(await request(url, key, `${style}\n${l.text}`, name, l.id)));
  console.log(`tts(gemini ${model} ${name}): ${lines.length} lines`);
}

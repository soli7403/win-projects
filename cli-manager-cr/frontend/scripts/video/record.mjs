#!/usr/bin/env node
// 사용법 영상 만들기 (Windows 판, D195) — 장면 대본 → 음성(Windows 오프라인) → 녹화(CDP 스크린캐스트) → ffmpeg 합치기.
// 쓰는 법 (frontend 폴더에서): npm run video -- ep0 [--lang ko] [--tts azure|windows] [--voice 이름] [--rate n] [--headed] [--fresh] [--per-line]
//   음성은 build/video/tts-cache/ 에 글·목소리·빠르기 별로 남겨 다시 쓴다(유료·한도 있는 서비스 절약). --fresh 면 새로 만든다.
//   --tts 기본: GEMINI_API_KEY 가 있으면 gemini, Azure 키(AZURE_SPEECH_KEY·AZURE_SPEECH_REGION)가 있으면 azure, 없으면 windows(오프라인 Heami/Zira)
//   --rate: azure 는 % (0 보통, 10 = 10% 빠르게), windows 는 -10~10
// 결과: ../build/video/<회차>-<언어>.mp4, .srt(자막), -chapters.txt(유튜브 챕터), -thumb.png(썸네일)
// 앱 화면은 개발 서버 가짜 데이터다. 장면 대본은 scenes/<회차>.mjs.
import fs from 'node:fs';
import path from 'node:path';
import { execFileSync } from 'node:child_process';
import crypto from 'node:crypto';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { ROOT, sleep, startServer, launch, openStage } from './stage.mjs';
import { AZURE_VOICES, azureConfigured, azureSynthesize } from './tts-azure.mjs';
import { GEMINI_VOICES, GEMINI_STYLE, geminiModel, geminiConfigured, geminiSynthesize } from './tts-gemini.mjs';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const VOICES = { ko: 'Microsoft Heami Desktop', en: 'Microsoft Zira Desktop' };

function parseArgs(argv) {
  const opt = { ep: argv[0], lang: 'ko', headed: false, rate: null, tts: geminiConfigured() ? 'gemini' : azureConfigured() ? 'azure' : 'windows', voice: '' };
  if (!opt.ep || opt.ep.startsWith('--')) throw new Error('회차를 주세요: npm run video -- ep0');
  for (let i = 1; i < argv.length; i++) {
    if (argv[i] === '--lang') opt.lang = argv[++i];
    else if (argv[i] === '--headed') opt.headed = true;
    else if (argv[i] === '--fresh') opt.fresh = true;
    else if (argv[i] === '--per-line') opt.perLine = true; // gemini: 한 줄씩 요청(기본은 한 번에 읽히고 쉼에서 자름)
    else if (argv[i] === '--rate') opt.rate = Number(argv[++i]);
    else if (argv[i] === '--tts') opt.tts = argv[++i];
    else if (argv[i] === '--voice') opt.voice = argv[++i];
    else throw new Error(`모르는 옵션: ${argv[i]}`);
  }
  return opt;
}

/** wav 길이(초): 헤더의 바이트율로 계산(22kHz 16bit mono). */
function wavSeconds(file) {
  const b = fs.readFileSync(file);
  const byteRate = b.readUInt32LE(28);
  let off = 12;
  while (off < b.length - 8) {
    const id = b.toString('ascii', off, off + 4);
    const size = b.readUInt32LE(off + 4);
    if (id === 'data') return size / byteRate;
    off += 8 + size;
  }
  return 0;
}

/** 대본의 읽을 글을 음성 파일로. 돌려주는 값: id → {file, sec}. */
async function synthesize(scene, lang, dir, opt) {
  const lines = scene.steps
    .map((s, i) => ({ id: `s${String(i + 1).padStart(2, '0')}`, text: (s.speak ?? s.sub)?.[lang] }))
    .filter((l) => l.text);
  // 같은 글·엔진·목소리·빠르기(·모델·말투)면 전에 만든 음성을 다시 쓴다.
  const cache = path.join(ROOT, 'build', 'video', 'tts-cache');
  fs.mkdirSync(cache, { recursive: true });
  const keyOf = (text) =>
    crypto
      .createHash('sha1')
      .update(JSON.stringify([opt.tts, opt.voice || '', opt.rate ?? null, lang, text, opt.tts === 'gemini' ? [geminiModel(), GEMINI_STYLE[lang] ?? GEMINI_STYLE.en] : null]))
      .digest('hex');
  const missing = [];
  for (const l of lines) {
    l.cached = path.join(cache, `${keyOf(l.text)}.wav`);
    if (!opt.fresh && fs.existsSync(l.cached)) fs.copyFileSync(l.cached, path.join(dir, `${l.id}.wav`));
    else missing.push(l);
  }
  if (lines.length > missing.length) console.log(`tts: ${lines.length - missing.length} lines from cache`);
  if (missing.length) {
    const todo = missing.map(({ id, text }) => ({ id, text }));
    const inFile = path.join(dir, 'lines.json');
    fs.writeFileSync(inFile, JSON.stringify(todo), 'utf8');
    if (opt.tts === 'gemini') await geminiSynthesize(todo, lang, dir, { voice: opt.voice, perLine: opt.perLine, batchFile: path.join(cache, `batch-${keyOf(todo.map((l) => l.text).join('\n\n'))}.wav`) });
    else if (opt.tts === 'azure') await azureSynthesize(todo, lang, dir, { voice: opt.voice, rate: opt.rate ?? 0 });
    else execFileSync('powershell', ['-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', path.join(HERE, 'tts.ps1'), '-InFile', inFile, '-OutDir', dir, '-Voice', opt.voice || VOICES[lang], '-Rate', String(opt.rate ?? 1)], { stdio: 'inherit' });
    for (const l of missing) fs.copyFileSync(path.join(dir, `${l.id}.wav`), l.cached);
  }
  const out = {};
  for (const l of lines) {
    const file = path.join(dir, `${l.id}.wav`);
    out[l.id] = { file, sec: wavSeconds(file) };
  }
  return out;
}

class Recorder {
  constructor(page, dir) {
    this.page = page;
    this.dir = dir;
    this.frames = [];
  }

  async start() {
    this.cdp = await this.page.context().newCDPSession(this.page);
    this.cdp.on('Page.screencastFrame', ({ data, sessionId }) => {
      const file = path.join(this.dir, `f${String(this.frames.length).padStart(6, '0')}.jpg`);
      fs.writeFileSync(file, Buffer.from(data, 'base64'));
      this.frames.push({ t: Date.now(), file });
      this.cdp.send('Page.screencastFrameAck', { sessionId }).catch(() => undefined);
    });
    await this.cdp.send('Page.startScreencast', { format: 'jpeg', quality: 92, maxWidth: 1920, maxHeight: 1080, everyNthFrame: 1 });
    // 화면이 바뀌지 않으면 프레임이 오지 않는다 — 첫 프레임을 받을 때까지 기다려 그 시각을 0 으로 한다.
    for (let i = 0; i < 50 && this.frames.length === 0; i++) await sleep(50);
    this.t0 = this.frames[0]?.t ?? Date.now();
    return this.t0;
  }

  async stop() {
    this.t1 = Date.now();
    await this.cdp.send('Page.stopScreencast').catch(() => undefined);
    await sleep(200);
  }
}

/** 장면 진행: 자막을 띄우고 음성 시각을 적고, 동작과 음성 중 긴 쪽만큼 머문다. */
class Director {
  constructor(st, lang, audio) {
    this.st = st;
    this.lang = lang;
    this.audio = audio;
    this.marks = []; // {at, file}
    this.subs = []; // {from, to, text}
    this.chapters = []; // {at, title}
    this.starts = []; // 단계마다 시작 시각
  }

  pick(v) {
    return v && typeof v === 'object' ? v[this.lang] ?? v.en : v;
  }

  async run(steps) {
    for (let i = 0; i < steps.length; i++) {
      const s = steps[i];
      const id = `s${String(i + 1).padStart(2, '0')}`;
      const start = Date.now();
      this.starts.push(start);
      if (s.chapter) this.chapters.push({ at: start, title: this.pick(s.chapter) });
      const sub = this.pick(s.sub);
      await this.st.ov('sub', s.card ? null : sub ?? null);
      if (s.card) await this.st.ov('card', { kicker: this.pick(s.card.kicker), title: this.pick(s.card.title), sub: this.pick(s.card.sub), foot: this.pick(s.card.foot) });
      const a = this.audio[id];
      const lead = s.lead ?? 250;
      if (a) this.marks.push({ at: start + lead, file: a.file });
      const voiceMs = a ? lead + a.sec * 1000 : 0;
      const t = Date.now();
      if (s.run) await s.run(this.st, this);
      const left = Math.max(voiceMs - (Date.now() - start), (s.min ?? 0) - (Date.now() - t), 0);
      await sleep(left + (s.after ?? 450));
      // 유튜브 챕터는 하나하나 10초 이상이어야 한다 — 챕터의 마지막 단계에서 모자란 만큼 더 머문다.
      const chapterEnds = i === steps.length - 1 || !!steps[i + 1].chapter;
      const chAt = this.chapters.at(-1)?.at;
      if (chapterEnds && chAt) await sleep(Math.max(0, 10500 - (Date.now() - chAt)));
      if (s.card && !s.keep) await this.st.ov('card', null);
      if (sub) this.subs.push({ from: start, to: Date.now(), text: sub });
      console.log(`  ${id} ${((Date.now() - start) / 1000).toFixed(1)}s ${sub ?? this.pick(s.card?.title) ?? ''}`);
    }
    await this.st.ov('sub', null);
  }
}

const ts = (ms, sep = ',') => {
  const v = Math.max(0, Math.round(ms));
  const h = Math.floor(v / 3_600_000);
  const m = Math.floor((v % 3_600_000) / 60_000);
  const s = Math.floor((v % 60_000) / 1000);
  return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}${sep}${String(v % 1000).padStart(3, '0')}`;
};
const chapterTs = (ms) => {
  const v = Math.max(0, Math.floor(ms / 1000));
  return `${Math.floor(v / 60)}:${String(v % 60).padStart(2, '0')}`;
};

function compose(rec, dir, marks, outFile) {
  // 프레임은 바뀔 때만 온다 — 다음 프레임까지를 그 프레임의 길이로 주고 30fps 로 다시 만든다.
  const list = [];
  const fr = rec.frames.filter((f) => f.t >= rec.t0);
  fr.forEach((f, i) => {
    const next = i + 1 < fr.length ? fr[i + 1].t : rec.t1;
    list.push(`file '${f.file.replace(/\\/g, '/')}'`, `duration ${Math.max(0.001, (next - f.t) / 1000).toFixed(3)}`);
  });
  list.push(`file '${fr[fr.length - 1].file.replace(/\\/g, '/')}'`);
  const listFile = path.join(dir, 'frames.txt');
  fs.writeFileSync(listFile, list.join('\n'), 'utf8');
  const args = ['-y', '-loglevel', 'error', '-f', 'concat', '-safe', '0', '-i', listFile];
  for (const m of marks) args.push('-i', m.file);
  const fc = marks.map((m, i) => `[${i + 1}:a]adelay=${Math.max(0, m.at - rec.t0)}:all=1[a${i}]`);
  fc.push(`${marks.map((_, i) => `[a${i}]`).join('')}amix=inputs=${marks.length}:normalize=0:duration=longest,loudnorm=I=-16:TP=-1.5:LRA=11,aresample=48000,apad[aout]`);
  args.push('-filter_complex', fc.join(';'), '-map', '0:v', '-map', '[aout]',
    '-vf', 'fps=30,scale=1920:1080:flags=lanczos,format=yuv420p', '-c:v', 'libx264', '-preset', 'medium', '-crf', '18',
    '-c:a', 'aac', '-b:a', '160k', '-ar', '48000', '-shortest', '-movflags', '+faststart', outFile);
  execFileSync('ffmpeg', args, { stdio: 'inherit' });
}

/** 썸네일 1280x720: 영상의 한 장면(thumb.step 단계 시작 + thumb.offset 초) 위에 제목을 얹는다. */
async function thumbnail(browser, thumb, lang, d, rec, dir, base) {
  const i = thumb.step - 1;
  const at = (d.starts[i] ?? rec.t0) - rec.t0 + (thumb.offset ?? 3) * 1000;
  const frame = path.join(dir, 'thumb-bg.png');
  execFileSync('ffmpeg', ['-y', '-loglevel', 'error', '-ss', String(at / 1000), '-i', `${base}.mp4`, '-frames:v', '1', frame]);
  const bg = fs.readFileSync(frame).toString('base64');
  const icon = fs.readFileSync(path.join(ROOT, 'build', 'appicon.png')).toString('base64');
  const pick = (v) => (v && typeof v === 'object' ? v[lang] ?? v.en : v ?? '');
  const page = await browser.newPage({ viewport: { width: 1280, height: 720 } });
  await page.setContent(`<!doctype html><html><head><meta charset="utf-8"><style>
body{margin:0;width:1280px;height:720px;overflow:hidden;font-family:'Malgun Gothic','Segoe UI',sans-serif}
.bg{position:absolute;inset:0;background:url(data:image/png;base64,${bg}) center/cover}
.sh{position:absolute;inset:0;background:linear-gradient(90deg,rgba(5,10,30,.94) 0%,rgba(5,10,30,.82) 46%,rgba(5,10,30,.15) 100%)}
.t{position:absolute;left:64px;top:110px;width:720px;color:#fff}
.k{display:flex;align-items:center;gap:14px;font:700 26px 'Segoe UI';color:#93c5fd;letter-spacing:.06em}
.k img{width:56px;height:56px}
h1{font:800 76px/1.12 'Malgun Gothic';margin:26px 0 18px;letter-spacing:-1px;text-shadow:0 4px 18px rgba(0,0,0,.5)}
h1 em{font-style:normal;color:#fbbf24}
p{font:600 30px/1.4 'Malgun Gothic';color:#e2e8f0;margin:0}
.w{position:absolute;left:64px;bottom:52px;font:700 22px 'Segoe UI';color:#0f172a;background:#fbbf24;padding:8px 16px;border-radius:8px}
</style></head><body><div class="bg"></div><div class="sh"></div>
<div class="t"><div class="k"><img src="data:image/png;base64,${icon}">${pick(thumb.kicker)}</div><h1>${pick(thumb.title)}</h1><p>${pick(thumb.sub)}</p></div>
<div class="w">${pick(thumb.badge)}</div></body></html>`);
  await page.screenshot({ path: `${base}-thumb.png` });
  await page.close();
}

async function main() {
  const opt = parseArgs(process.argv.slice(2));
  const scene = (await import(pathToFileURL(path.join(HERE, 'scenes', `${opt.ep}.mjs`)).href)).default;
  const outDir = path.join(ROOT, 'build', 'video');
  const work = path.join(outDir, 'work', `${opt.ep}-${opt.lang}`);
  fs.rmSync(work, { recursive: true, force: true });
  fs.mkdirSync(work, { recursive: true });
  const base = path.join(outDir, `${opt.ep}-${opt.lang}`);

  console.log(`[1/4] 음성 (${opt.tts}: ${opt.voice || ({ gemini: GEMINI_VOICES, azure: AZURE_VOICES }[opt.tts] ?? VOICES)[opt.lang]})`);
  const audio = await synthesize(scene, opt.lang, work, opt);

  const { server, url } = await startServer(5330);
  const browser = await launch(opt.headed);
  try {
    const st = await openStage(browser, url, { lang: opt.lang, strip: true });
    const d = new Director(st, opt.lang, audio);
    if (scene.setup) await scene.setup(st, d);
    await st.ov('cursor', true);
    console.log('[2/4] 녹화');
    const rec = new Recorder(st.page, work);
    // 첫 단계가 제목 카드면 녹화 전에 띄워 첫 프레임부터 카드가 보이게 한다.
    const c0 = scene.steps[0]?.card;
    if (c0) await st.ov('card', { kicker: d.pick(c0.kicker), title: d.pick(c0.title), sub: d.pick(c0.sub), foot: d.pick(c0.foot) });
    await rec.start();
    await d.run(scene.steps);
    await rec.stop();
    if (st.errors.length) console.warn(`  page errors: ${st.errors.join(' | ')}`);
    await st.close();

    console.log(`[3/4] 합치기 (프레임 ${rec.frames.length}개, ${((rec.t1 - rec.t0) / 1000).toFixed(1)}초)`);
    compose(rec, work, d.marks, `${base}.mp4`);

    console.log('[4/4] 자막·챕터·썸네일');
    if (scene.thumb) await thumbnail(browser, scene.thumb, opt.lang, d, rec, work, base);
    const srt = d.subs.map((s, i) => `${i + 1}\n${ts(s.from - rec.t0)} --> ${ts(s.to - rec.t0)}\n${s.text}\n`).join('\n');
    fs.writeFileSync(`${base}.srt`, srt, 'utf8');
    const ch = d.chapters.map((c, i) => `${i === 0 ? '0:00' : chapterTs(c.at - rec.t0)} ${c.title}`).join('\n');
    fs.writeFileSync(`${base}-chapters.txt`, ch + '\n', 'utf8');
    // 커밋하는 사본: 자막·챕터는 유튜브 자료(docs/video)에 둔다. 영상·썸네일은 build/video 에만(크다).
    const docs = path.join(ROOT, 'docs', 'video');
    fs.mkdirSync(docs, { recursive: true });
    fs.copyFileSync(`${base}.srt`, path.join(docs, `${opt.ep}-${opt.lang}.srt`));
    fs.copyFileSync(`${base}-chapters.txt`, path.join(docs, `${opt.ep}-${opt.lang}-chapters.txt`));
    console.log(`done: ${base}.mp4`);
  } finally {
    await browser.close().catch(() => undefined);
    await server.close();
  }
}

main().catch((e) => {
  console.error(`video failed: ${e.stack || e.message}`);
  process.exitCode = 1;
});

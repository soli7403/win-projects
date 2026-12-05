// 사용법 영상 음성 — Microsoft Azure 신경망 음성(사용자 선택, 2026-12-05). 대본 글만 Azure 로 보내고 화면은 보내지 않는다.
// 키는 저장소에 두지 않는다: 환경 변수 AZURE_SPEECH_KEY, AZURE_SPEECH_REGION(예: koreacentral)에서만 읽는다.
// REST: https://<region>.tts.speech.microsoft.com/cognitiveservices/v1 (SSML → 24kHz 16bit mono wav)
import fs from 'node:fs';
import path from 'node:path';

export const AZURE_VOICES = { ko: 'ko-KR-SunHiNeural', en: 'en-US-JennyNeural' };

export function azureConfigured() {
  return !!(process.env.AZURE_SPEECH_KEY && process.env.AZURE_SPEECH_REGION);
}

const xml = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

/** lines: [{id, text}] → dir/<id>.wav. rate: 말 빠르기(%, 0 = 보통, 10 = 10% 빠르게). */
export async function azureSynthesize(lines, lang, dir, { voice, rate = 0 } = {}) {
  const key = process.env.AZURE_SPEECH_KEY;
  const region = process.env.AZURE_SPEECH_REGION;
  if (!key || !region) throw new Error('AZURE_SPEECH_KEY·AZURE_SPEECH_REGION 환경 변수가 없습니다 (docs/video/README.md "음성")');
  const name = voice || AZURE_VOICES[lang];
  const locale = name.split('-').slice(0, 2).join('-');
  const url = `https://${region}.tts.speech.microsoft.com/cognitiveservices/v1`;
  for (const l of lines) {
    const ssml = `<speak version="1.0" xmlns="http://www.w3.org/2001/10/synthesis" xml:lang="${locale}"><voice name="${name}"><prosody rate="${rate >= 0 ? '+' : ''}${rate}%">${xml(l.text)}</prosody></voice></speak>`;
    let res;
    for (let attempt = 0; attempt < 3; attempt++) {
      res = await fetch(url, {
        method: 'POST',
        headers: {
          'Ocp-Apim-Subscription-Key': key,
          'Content-Type': 'application/ssml+xml',
          'X-Microsoft-OutputFormat': 'riff-24khz-16bit-mono-pcm',
          'User-Agent': 'dariterm-video',
        },
        body: ssml,
      });
      if (res.status !== 429 && res.status < 500) break;
      await new Promise((r) => setTimeout(r, 1500 * (attempt + 1)));
    }
    if (!res.ok) throw new Error(`Azure 음성 실패 ${res.status}: ${(await res.text()).slice(0, 200)}`);
    fs.writeFileSync(path.join(dir, `${l.id}.wav`), Buffer.from(await res.arrayBuffer()));
  }
  console.log(`tts(azure ${name}): ${lines.length} lines`);
}

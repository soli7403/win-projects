#!/usr/bin/env node
// 유튜브 업로드 자료 docs/video/<회차>.md 를 만든다 — 대본의 yt 항목 + 녹화가 남긴 챕터(docs/video/<회차>-<언어>-chapters.txt) + 영상 길이.
// 쓰는 법 (frontend 폴더에서): node scripts/video/ytdoc.mjs ep1 [ep2 …]   (영상을 다시 만든 뒤 실행 — 챕터 시각이 바뀐다)
import fs from 'node:fs';
import path from 'node:path';
import { execFileSync } from 'node:child_process';
import { fileURLToPath, pathToFileURL } from 'node:url';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(HERE, '..', '..', '..');
const DOCS = path.join(ROOT, 'docs', 'video');
const STORE = 'https://apps.microsoft.com/detail/9N8WBPMRNBWV';

const len = (file) => {
  try {
    const s = Math.round(Number(execFileSync('ffprobe', ['-v', 'error', '-show_entries', 'format=duration', '-of', 'csv=p=0', file]).toString().trim()));
    return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
  } catch {
    return '?';
  }
};

function block(lang, y, chapters) {
  const ko = lang === 'ko';
  const lines = [
    y.intro,
    '',
    chapters,
    '',
    ko ? '▶ 이 영상에 나오는 것' : 'What you will see',
    ...y.points.map((p) => `- ${p}`),
    '',
    ko ? '▶ 설치 (Windows 10/11)' : 'Get it (Windows 10/11)',
    `Microsoft Store: ${STORE}`,
    ko ? '개인 사용 무료 · 업무용은 사용자별 라이선스' : 'Free for personal use · per-user license for business use',
    '',
    ko ? '※ 이 영상은 Windows 판 기준입니다. 화면의 서버 이름·주소는 예시 데이터이며 실제가 아닙니다.' : 'This video shows the Windows version. Server names and addresses on screen are sample data.',
    ...(y.next ? [ko ? `※ 다음 회: ${y.next}` : `Next: ${y.next}`] : []),
    '',
    ko ? '#DariTerm #SSH #터미널' : '#DariTerm #SSH #terminal',
  ];
  return lines.join('\n');
}

async function one(ep) {
  const scene = (await import(pathToFileURL(path.join(HERE, 'scenes', `${ep}.mjs`)).href)).default;
  if (!scene.yt) throw new Error(`${ep}: 대본에 yt 항목이 없다`);
  const n = ep.replace(/^ep/, '');
  const ch = (lang) => fs.readFileSync(path.join(DOCS, `${ep}-${lang}-chapters.txt`), 'utf8').trim();
  const vid = (lang) => path.join(ROOT, 'build', 'video', `${ep}-${lang}.mp4`);
  const { ko, en } = scene.yt;
  const md = `# ${n}회 · ${ko.short} — 유튜브 업로드 자료

- 영상: \`build/video/${ep}-ko.mp4\`(${len(vid('ko'))}), \`build/video/${ep}-en.mp4\`(${len(vid('en'))}) · 음성 Gemini \`Kore\` · 썸네일 \`build/video/${ep}-{ko,en}-thumb.png\`(1280×720)
- 자막: [${ep}-ko.srt](./${ep}-ko.srt), [${ep}-en.srt](./${ep}-en.srt) — 영상에 자막이 이미 들어가 있다. 올리면 검색·번역용으로 쓰인다(화면 자막과 겹치지 않게 "자막 기본 끔" 권장)
- 챕터 시각은 \`${ep}-{ko,en}-chapters.txt\` 를 그대로 붙인다(영상을 다시 만들면 바뀐다 — \`node scripts/video/ytdoc.mjs ${ep}\` 로 이 문서를 다시 만든다)
- 공개 범위·업로드는 사용자가 정한다. 다른 제품 이름은 설명 본문에만 쓰고 태그에는 넣지 않는다.
- 이 문서는 \`frontend/scripts/video/ytdoc.mjs\` 가 대본(\`scenes/${ep}.mjs\` 의 \`yt\`)으로 만든다 — 고칠 때는 대본을 고친다.

## 한국어

**제목**

\`\`\`
${ko.title}
\`\`\`

**설명**

\`\`\`
${block('ko', ko, ch('ko'))}
\`\`\`

**태그**

\`\`\`
${ko.tags.join(', ')}
\`\`\`

## English

**Title**

\`\`\`
${en.title}
\`\`\`

**Description**

\`\`\`
${block('en', en, ch('en'))}
\`\`\`

**Tags**

\`\`\`
${en.tags.join(', ')}
\`\`\`
`;
  fs.writeFileSync(path.join(DOCS, `${ep}.md`), md, 'utf8');
  console.log(`docs/video/${ep}.md`);
}

for (const ep of process.argv.slice(2)) await one(ep);

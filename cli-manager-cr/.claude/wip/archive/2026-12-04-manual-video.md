# 매뉴얼 그림 가상 데이터로 다시 찍기 + 유튜브 사용법 영상

**Status**: in-progress
**Started**: 2026-12-04
**Last update**: 2026-12-06
**Active agent**: main
**Branch**: main

---

## Context

- 사용자 요청: "메뉴얼의 화면을 모두 가상데이터로 변경해서 화면을 캡처하고 유튜브용 사용법 동영상을 만들게 계획을 세워줘. 사용법은 유용하게 사용될 것 위주로 만들어야 한다." → 계획을 세움. 이어서 "새로운 세션에서 할 수 있도록 일단 저장해줘."
- **계획서(전체 내용)**: [.claude/plan/2026-12-04-manual-figures-youtube.md](../plan/2026-12-04-manual-figures-youtube.md) — 먼저 읽는다.
- 상태: 계획만 세움, **사용자가 "진행"을 아직 말하지 않았다**. 새 세션에서는 계획을 짧게 알리고 진행 여부를 확인한 뒤 1단계부터.
- 관련: 스토어 촬영 `tools/store/screenshots.mjs`, 매뉴얼 `tools/manual/build.mjs`, 가짜 백엔드 `frontend/src/ipc/fakeBackend.ts`·`fakeSftp.ts`, 도움말 촬영 `frontend/scripts/help-capture.mjs`.

---

## Plan

- [x] 0. 사용자 진행 지시 (2026-12-05 "기록하고 메뉴얼 화면 업데이트 및 영상을 만들어줘") — Windows 전용 기록 D195, §5 권장안대로
- [x] 0-1. 가짜 백엔드 보강: 세션별 프롬프트·인사말·명령 출력(로컬=PowerShell), 포워딩 정보·전송량(`session.forwards`, `__dtFakeForwardFail`), 파일 창 로컬=`C:\Users\demo` 트리, `sftp.copy` 끌어 놓기 복사, 촬영 손잡이 `__dtFakeRich`(서버 파일 더)·`__dtFakeTransferMs`(진행 막대) — tsc·vitest 577 통과
- [x] 1. `frontend/scripts/manual-figures.mjs`(npm run manual:figures, 계획의 tools/manual 대신 — playwright-core·vite 가 frontend 에 있어서) + 공용 무대 `frontend/scripts/video/stage.mjs`(Windows 11 제목 줄 + 앱 iframe + 커서·자막 표시층, 1536×864 @1.25 = 1920×1080, 촬영 때 WebGL 끔) + `demo.mjs`(예시 데이터) — ko·en fig1~10 같은 장면 촬영 완료
- [x] 2. `tools/manual/build.mjs` 표지 "Windows 10/11 · 예시 데이터", 그림 설명 갱신, ko·en HTML·PDF 다시 만듦, 남은 Edge 0
- [x] 2-1. 찍다 찾은 결함 수정: `SftpPanel.tsx` 세션이 목록에서 빠진 순간 `info!.protocol` 로 화면 전체 오류 → "연결 기다리는 중"
- [x] 3. 영상 도구 `frontend/scripts/video/`: `record.mjs`(npm run video -- <회차> --lang ko|en [--rate n]) · `tts.ps1` · `scenes/ep0.mjs` · 자막 띠·커서·단축키 표시층 · 썸네일(영상 장면 + 제목) · 자막/챕터 사본을 `docs/video/` 로 (D196)
- [x] 4. 0회(소개) 시범 영상 — Gemini `Kore` ko 1:17 · en 1:12. 사용자 "마음에 들었어. 모두 만들어줘." (2026-12-05)
- [~] 5. 1~7회 — 대본 `scenes/ep1~7.mjs` 모두 작성·Windows 음성 시험 녹화 통과. Gemini 완성: ep1~3 ko·en, ep4 ko·en, ep5 ko, ep6 ko. **남음: ep5 en, ep6 en, ep7 ko·en (요청 4회, 2026-12-06 17시 KST 이후)**
  - 2026-12-06: 일괄 소리 자르기를 "문단 길이가 글자 몫에 맞는지"로 바꿈(배율 여러 시작점에서 맞춤). 받아쓰기로 확인하니 옛 방식이 **ep2 ko·ep4 ko 에서 한 문장을 다음 장면 소리로 넘겼었다** → 받아 둔 소리로 다시 자르고 다시 녹화(요청 없음). 통합 로그 표시 줄 `— X 모으기 시작 —` 이 영어 화면에도 한국어로 나오던 것 → 가짜 백엔드가 `be.mlog.mark.*` 문구를 쓰게 고치고 ep0 en·ep4 en 다시 녹화
- [~] 6. `docs/video/` 유튜브 자료 — ep0~3 `ep<N>.md` 완성. ep4~7 은 두 언어 영상 뒤 `node scripts/video/ytdoc.mjs ep4 ep5 ep6 ep7`

---

## Files touched

- `.claude/plan/2026-12-04-manual-figures-youtube.md` (created, D195 범위 추가)
- `docs/decisions.md` (D195)
- `frontend/src/ipc/fakeBackend.ts`, `frontend/src/ipc/fakeSftp.ts`, `frontend/src/lib/helpCapture.ts`(openHost where·ws), `frontend/src/screens/SftpPanel.tsx`
- `frontend/scripts/manual-figures.mjs`, `frontend/scripts/video/{stage,demo}.mjs`, `frontend/package.json`
- `tools/manual/build.mjs`, `docs/manual/img{,-en}/fig1~10.png`, `docs/manual/DariTerm-user-manual.{ko,en}.{html,pdf}`
- `docs/host-settings/{09_video-tts-key.md,README.md,check.ps1,setup.ps1}`, `frontend/scripts/video/{tts-gemini,tts-azure}.mjs`
- `frontend/scripts/video/{record.mjs,tts.ps1,scenes/ep0.mjs}`, `docs/video/{README.md,ep0.md,ep0-*.srt,ep0-*-chapters.txt}`, `.gitignore`(build/video/), `docs/decisions.md`(D196), `.claude/known-issues.md`(KI-022 resolved), `../CLAUDE.md`(다음 KI-023)
- 2026-12-05: `frontend/scripts/video/{ytdoc.mjs,scenes/ep1~7.mjs}`, `docs/video/ep1~3.md`, `ep1~7-*.srt|chapters.txt`, `.claude/known-issues.md`(KI-023 active), `spec/QUESTIONS.md`(Q27), `../CLAUDE.md`(다음 KI-024), `docs/decisions.md`(D198)
- 2026-12-06: `frontend/scripts/video/tts-gemini.mjs`(splitPcm), `frontend/src/ipc/fakeBackend.ts`(통합 로그 표시 줄 문구), `docs/video/ep4.md`
- 가짜 백엔드(2026-12-05): 가져오기 적용·이어 보내기 질문·끊김·취소(`fakeSftp.ts`), 파일 목록 `parent`(위쪽 화살표), 명령 출력 비동기(매크로 되풀이 방지)·`git pull` 등 출력, 접속 안내 줄(경유 서버·포워딩 결과), `backup.export` 예시 경로, 통합 로그 기록 경로 이스케이프

---

## Notes / decisions

- [2026-12-04] 확인한 사실: 실제 사용 화면(흐림 처리)은 한국어 `docs/manual/img/fig1~8` 뿐. 영어 그림·그림 9·10 은 이미 가짜 데이터. 가짜 데이터는 예약 주소·example.com 이라 공개 가능.
- [2026-12-04] 가짜 백엔드로 못 보이는 것: ZMODEM(채널 없음), Windows 알림 센터·설치·하나만 실행, 보조 창 본창 붙기 → 정지 화면+자막 또는 합성.
- [2026-12-04] 도구: ffmpeg 7.1.1, 오프라인 음성 Microsoft Heami(ko-KR)·Zira(en-US). PDF 디코더(poppler) 없음 → PDF 쪽을 그림으로 못 봄.
- [2026-12-05] 사용자 요청으로 계획서 §3.1 추가: 6회에 포트 포워딩 정보(머리글 `⇄ N`·정보 창·연결 수·새로고침·복사)와 전송량(포워딩 ↑↓, 세션 머리글 ↑↓ 구분) 장면. 가짜 백엔드는 지금 `session.forwards` 가 빈 배열 → 6회 전에 손잡이 필요.
- 주의: 헤드리스 Edge 는 끝날 때 `taskkill /T` 로 나무째 끈다(안 그러면 수십 개 남음). 촬영 뒤 `Get-CimInstance Win32_Process -Filter "name='msedge.exe'" | ? CommandLine -match 'dariterm-'` 로 확인.
- 주의: `fakeBackend.ts` 를 고치면 vite 개발 서버를 다시 띄운다(안 그러면 보조 창이 빈 화면). 헤드리스는 타이머를 늦추므로 줄·표본은 시각을 정해 한 번에 보낸다.
- 영상 파일은 `build/video/`(커밋 안 함). 유튜브 업로드·공개, 외부 음성 서비스 사용은 사용자 승인 필요(공통 규칙 §8).
- [2026-12-05] Gemini 키 받음 → 사용자 환경 변수 `GEMINI_API_KEY`(host-settings 09, 값 없이). **무료 등급 음성 모델 하루 10회 요청 한도**(한국 17시 재충전) → `tts-gemini.mjs` 를 한 회차·한 언어 1회 요청 + 쉼에서 자르기(`splitPcm`, 못 자르면 `--per-line`)로, `record.mjs` 에 음성 캐시 `build/video/tts-cache/`(`--fresh`). 무대 열기 시한 90초(vite 첫 묶기).
- [2026-12-05] Gemini 일괄 음성이 앞 10초만 읽고 나머지 644초 무음으로 온 일이 있다(ep4 en) → 자르기 실패한 소리는 캐시에서 `.failed.wav` 로 빼게 고침. 4회 en 은 새 요청 필요.
- [2026-12-05] 가짜 백엔드가 명령 출력을 입력 호출 안에서 곧바로 돌려줘서 매크로가 같은 단계를 되풀이했다(실제 백엔드는 출력이 늘 나중에 와서 앱 문제 아님) → `queueMicrotask` 로 늦춤.
- 함께 열린 다른 작업: [2026-12-04-release-1.3.0.md](./2026-12-04-release-1.3.0.md) — 사용자의 스토어 제출 결과를 기다리는 중(그 뒤 릴리스 저장소 v1.3.0 게시).

---

## Resume hint

- **다음**: 17시(KST) 이후 Gemini 한도가 다시 채워지면 ep5 en, ep6 en, ep7 ko·en 만 남음(아래 명령의 회차만 바꿈). 옛 안내:
  `export GEMINI_API_KEY="$(powershell -NoProfile -Command "[Environment]::GetEnvironmentVariable('GEMINI_API_KEY','User')" | tr -d '
')"` 뒤
  `node scripts/video/record.mjs ep4 --lang en --tts gemini`, 이어서 ep5·ep6·ep7 의 ko·en (요청 7회). 끝나면 `node scripts/video/ytdoc.mjs ep4 ep5 ep6 ep7`, `docs/video/README.md` 회차 표 길이·상태 갱신, 이 WIP 를 done → archive.
- 만든 뒤 장면 확인: `ffmpeg -ss 12 -i build/video/epN-ko.mp4 -vf "fps=1/4.5,scale=640:-1,tile=3x7" -frames:v 1 sheet.png`.
- 사용자에게 알릴 것: KI-023(명령 모음 클릭이 운영 서버 위험 명령 확인을 거치지 않음, active)·Q27, Gemini 키는 영상 작업 뒤 삭제·교체 권장(대화에 노출됨), 유튜브 업로드는 사용자.
- 커밋은 요청 시(성격별: fix 가짜 백엔드·SftpPanel / feat 촬영 도구·대본 / docs 매뉴얼·영상 자료).

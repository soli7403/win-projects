# DariTerm 사용법 영상 (유튜브)

- 범위: **Windows 판만**(Windows 10/11, D195). 화면은 개발 서버 가짜 데이터(예약 주소·example.com)라 그대로 공개해도 된다.
- 계획: [../../.claude/plan/2026-12-04-manual-figures-youtube.md](../../.claude/plan/2026-12-04-manual-figures-youtube.md)
- **유튜브 업로드·공개는 사용자가 한다**(외부 공개, 공통 규칙 §8). 재생 목록 이름: "DariTerm 사용법".

## 회차

| 회차 | 길이 | 업로드 자료 | 상태 |
|---|---|---|---|
| 0 · 한눈에 보기 | ko 1:17 · en 1:13 | [ep0.md](./ep0.md) | 완성 (Gemini `Kore`, 사용자 확인 2026-12-05) |
| 1 · 5분 만에 옮겨 오기 | ko 1:47 · en 1:30 | [ep1.md](./ep1.md) | 완성 |
| 2 · 여러 서버에 한 번에 명령 | ko 1:30 · en 1:25 | [ep2.md](./ep2.md) | 완성 |
| 3 · 파일 옮기기 | ko 1:34 · en 1:28 | [ep3.md](./ep3.md) | 완성 |
| 4 · 장애 볼 때: 모니터링 + 통합 로그 | ko 2:01 · en 1:58 | [ep4.md](./ep4.md) | 완성 |
| 5 · 반복 입력 자동화 | ko 1:50 · en 1:42 | [ep5.md](./ep5.md) | 완성 |
| 6 · 접속 경로: 경유 서버·포트 포워딩·SSH 키 | ko 2:03 · en 1:55 | [ep6.md](./ep6.md) | 완성 |
| 7 · 안전하게 쓰기: 잠금·백업·동기화 | ko 1:56 · en 1:39 | [ep7.md](./ep7.md) | 완성 |

- 회차마다 `ep<N>-{ko,en}.srt`, `ep<N>-{ko,en}-chapters.txt` 가 이 폴더에 있다. 업로드 자료(`ep<N>.md`)는 두 언어 영상을 만든 뒤 `node scripts/video/ytdoc.mjs ep<N>` 으로 만든다(대본의 `yt` 항목 + 챕터 + 영상 길이).
- 0~7회 모두 Gemini `Kore` 음성으로 완성(2026-12-06). 화면이 바뀌면 그대로 `--tts gemini` 로 다시 만든다(음성 캐시를 다시 써서 요청 없음). **녹화는 한 번에 하나만** — 같은 회차를 동시에 돌리면 작업 폴더(`build/video/work/<회차>-<언어>/`)의 화면·음성이 섞인다(2026-12-06 대기 작업이 둘 겹쳐 5·6회 영어·7회 한국어를 다시 녹화함).

## 다시 만들기

앱 화면이 바뀌면 명령 한 줄로 다시 만든다(frontend 폴더에서).

```bash
npm run video -- ep0 --lang ko      # → ../build/video/ep0-ko.mp4, .srt, -chapters.txt, -thumb.png
npm run video -- ep0 --lang en
npm run video -- ep0 --lang ko --rate 2   # 말 빠르기(-10~10, 기본 1)
```

| 부품 | 파일 |
|---|---|
| 장면 대본(자막·읽을 글·동작) | `frontend/scripts/video/scenes/<회차>.mjs` |
| 무대(Windows 11 창 틀 + 앱 + 커서·단축키·자막 띠) | `frontend/scripts/video/stage.mjs` |
| 예시 데이터 | `frontend/scripts/video/demo.mjs` (+ 가짜 백엔드 `frontend/src/ipc/fake*.ts` 의 촬영 손잡이) |
| 음성 | `frontend/scripts/video/tts-gemini.mjs`(Gemini) · `tts-azure.mjs`(Azure) · `tts.ps1`(Windows 오프라인) — 아래 "음성" |
| 녹화·합치기 | `frontend/scripts/video/record.mjs` — CDP 스크린캐스트 → ffmpeg(H.264 CRF 18, 1920×1080 30fps, AAC, 음량 -16 LUFS) |

- 결과 영상·썸네일은 `build/video/`(커밋 안 함). 자막·챕터 사본은 이 폴더에 자동으로 복사된다.
- 필요한 도구: Microsoft Edge, ffmpeg(winget `Gyan.FFmpeg`), Node 24.
- 매뉴얼 그림도 같은 무대로 찍는다: `npm run manual:figures` → `docs/manual/img{,-en}/`.

## 음성

Windows 내장 음성(Heami)은 기계음이라 사용자가 바꾸기로 했다(2026-12-05). 음성 엔진은 `--tts` 로 고르고, 키는 **환경 변수로만** 읽는다(저장소·문서에 키를 적지 않는다). 대본 글만 해당 서비스로 나가고 화면은 보내지 않는다.

| `--tts` | 필요한 것 | 기본 목소리 | 비고 |
|---|---|---|---|
| `gemini` (권장) | `GEMINI_API_KEY` (Google AI Studio → Get API key) | `Kore` | 말투를 글로 지시(`tts-gemini.mjs` 의 STYLE). 모델 이름이 바뀌면 `GEMINI_TTS_MODEL` |
| `azure` | `AZURE_SPEECH_KEY`, `AZURE_SPEECH_REGION` (Azure Portal → Speech 서비스) | ko `ko-KR-SunHiNeural`, en `en-US-JennyNeural` | `--rate 10` = 10% 빠르게 |
| `windows` | 없음(오프라인) | ko Heami, en Zira | 기계음 |

- 기본값: Gemini 키가 있으면 `gemini`, Azure 키가 있으면 `azure`, 둘 다 없으면 `windows`.
- **Gemini 무료 등급 한도: 음성 모델 하루 10회 요청**(한국 시각 17시에 다시 채워짐, 2026-12-05 확인). 그래서 기본으로 **한 회차·한 언어를 요청 한 번**으로 읽히고(문단 사이 2초 쉼 지시) 쉼에서 잘라 줄별 음성으로 나눈다. 못 자르면 멈추고 받은 소리(`build/video/work/<회차>-<언어>/gemini-batch.wav`)를 남긴다. 그 소리는 캐시에서 `batch-….failed.wav` 로 빼 두므로 다시 실행하면 새로 요청한다(가끔 모델이 앞부분만 읽고 나머지를 무음으로 채운다 — 2026-12-05 4회 영어). 계속 실패하면 `--per-line`(줄마다 요청, 줄 수만큼 한도를 쓴다).
- 자르기 방식(2026-12-06): 모델이 지시한 2초 쉼을 지키지 않아 문단 사이 쉼이 문장 사이 쉼과 비슷할 때가 있다(0.5~1초). 그래서 경계는 "쉼이 길수록" + "문단마다 소리 길이가 글자 수 몫에 맞을수록" 좋게 동적 계획법으로 고르고, 말 빠르기 배율은 고른 경계로 잰 실제 길이로 다시 맞춘다(시작 배율 여러 개 중 비용이 가장 낮은 것). 처음 방식(전체 비율로 잡은 예상 위치에 가까운 쉼)은 2회·4회 한국어에서 문장 하나를 다음 장면으로 넘겼다 — 조각을 Gemini 일반 모델로 받아써서 확인했다.
- 챕터는 유튜브 규칙(챕터마다 10초 이상)에 맞게, 녹화 때 챕터 끝 단계에서 10.5초가 될 때까지 기다린다(`record.mjs`).
- 만든 음성은 `build/video/tts-cache/` 에 글·엔진·목소리·빠르기·모델·말투별로 남겨 **다시 쓴다** — 화면만 고쳐 다시 찍을 때는 요청하지 않는다. 대본 글을 바꾼 줄만 새로 만든다. 모두 새로 만들려면 `--fresh`.
- 목소리 바꾸기: `--voice Puck`(Gemini) · `--voice ko-KR-InJoonNeural`(Azure, 남성).
- 키 넣기(사용자 계정 환경 변수, PowerShell): `setx GEMINI_API_KEY "<키>"` → 새 터미널부터 적용. 넣으면 `docs/host-settings/` 에 "이 PC 에 GEMINI_API_KEY 환경 변수 있음"(값 없이)을 기록한다.
- 다른 길: Mac mini 의 macOS 내장 한국어 음성 Yuna(고음질판, `say -v Yuna -o x.aiff "글"`)도 오프라인으로 꽤 자연스럽다 — 필요하면 그 wav 를 `build/video/work/<회차>-<언어>/sNN.wav` 이름으로 넣는 방식을 붙인다.

## 화면과 실제 앱의 차이 (자막·설명에 밝힘)

- 브라우저 안에서 앱 화면 코드를 그대로 돌린 것이다. 창 틀(제목 줄)은 Windows 11 모양을 그려 넣었다.
- 모니터링·통합 로그는 실제로는 별도 창이다. 영상에서는 같은 자리에서 그 창 화면으로 바꿔 보인다.
- 커서·클릭 물결·단축키 표시·자막 띠는 영상용 표시다.
- 서버 출력(명령 결과, 5회 로그인 스크립트의 sudo 물음, 6회 경유·포워딩 안내 줄)은 가짜 백엔드가 실제 앱과 같은 문구로 흉내 낸 것이다. 출력 트리거·매크로·포워딩 정보 창은 실제 화면 코드가 그 출력에 반응한 그대로다.

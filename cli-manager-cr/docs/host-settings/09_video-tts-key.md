# 09. 사용법 영상 음성 — Gemini API 키 환경 변수

> 2026-12-05 기록. 사용자 요청("목소리가 맘에 들지 않는다 … gemini 계정도 있다", 이어 키를 줌) — 결정 D197.
> 앱 빌드·시험에는 필요 없다. 사용법 영상(`frontend/scripts/video/record.mjs`)의 내레이션을 Gemini 음성으로 만들 때만 쓴다.

## 무엇을

| 항목 | 값 |
|---|---|
| 설정 | 사용자 계정 환경 변수 `GEMINI_API_KEY` (**값은 여기 적지 않는다**) |
| 넣은 방법 | `[Environment]::SetEnvironmentVariable('GEMINI_API_KEY', '<키>', 'User')` (= `setx GEMINI_API_KEY "<키>"`) |
| 키 발급 | 사용자의 Google AI Studio(https://aistudio.google.com) → Get API key |
| 적용 | 새로 연 터미널부터. 이미 열린 셸에서는 `$env:GEMINI_API_KEY = [Environment]::GetEnvironmentVariable('GEMINI_API_KEY','User')` |
| 관리자 권한 | 필요 없음 |
| 선택 | `GEMINI_TTS_MODEL` — 음성 모델 이름을 바꿀 때만(기본 `gemini-2.5-flash-preview-tts`) |
| 다른 엔진 | Azure 를 쓰면 `AZURE_SPEECH_KEY`·`AZURE_SPEECH_REGION` (이 PC 에는 넣지 않음) |

- 키가 대화 기록에 한 번 나왔다(2026-12-05). 영상 작업이 끝나면 AI Studio 에서 키를 지우고 새로 만드는 것을 권했다.
- 무료 등급 한도(2026-12-05 확인): 음성 모델 **하루 10회 요청**, 태평양 시각 자정(한국 17시)에 다시 채워진다. 그래서 `record.mjs` 는 한 회차·한 언어를 요청 한 번으로 읽히고 쉼에서 잘라 쓰며, 만든 음성은 `build/video/tts-cache/` 에 남겨 다시 쓴다.

## 확인

```powershell
[bool][Environment]::GetEnvironmentVariable('GEMINI_API_KEY','User')   # True (값은 출력하지 않는다)
```

## 지우기

```powershell
[Environment]::SetEnvironmentVariable('GEMINI_API_KEY', $null, 'User')
```

그 뒤 `npm run video` 는 Windows 내장 음성(Heami/Zira)으로 돌아간다. AI Studio 쪽 키도 함께 지운다.

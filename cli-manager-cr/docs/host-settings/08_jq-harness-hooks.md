# 08. jq — Claude Code hook 용 JSON 도구

> 2026-12-04 기록. 사용자 요청("go-harness-template-additions.md과 go-harness-template-update.md 설정을 이 프로젝트에 적용해줘") — 하네스 최종판 §0.1 선행 도구.
> 앱 빌드·시험에는 필요 없다. 저장소의 Claude Code hook(`../../../.claude/hooks/*.sh`)이 hook 입력 JSON 을 읽고 알림 JSON 을 만들 때 쓴다.

## 왜

`cmdhist.sh`(명령 기록)·`review-reminder.sh`(결함 리뷰 알림)·`spec-reminder.sh`(설계 추적 알림, 2026-12-04 추가)가 모두 `jq` 를 부른다.
이 PC 에는 `jq` 가 없어 **두 hook 이 그동안 조용히 아무것도 하지 않았다**(review-reminder 는 `|| true` 로 오류를 삼킨다). 설치로 해결.

## 무엇을

| 항목 | 값 |
|---|---|
| 설치 방법 | `winget install --id jqlang.jq -e` |
| 버전 | 1.8.2 (2026-12-04) |
| 위치 | `%LOCALAPPDATA%\Microsoft\WinGet\Packages\jqlang.jq_Microsoft.Winget.Source_8wekyb3d8bbwe\jq.exe` |
| PATH | winget 이 위 폴더를 사용자 PATH 에 넣는다. **설치 전에 열려 있던 VS Code·Claude Code 는 다시 열어야** hook 이 `jq` 를 찾는다 |
| 관리자 권한 | 필요 없음 |

hook 이 쓰는 그 밖의 도구: `perl`·`bash`(Git for Windows 에 들어 있음), `python3` 3.9 이상(이 PC 는 3.11.9 — `spec-reminder.sh`·`.claude/tools/spec/*.py`).

## 확인

```powershell
jq --version                                   # jq-1.8.2
'{"tool_input":{"file_path":"x.go"}}' | bash ../../../.claude/hooks/review-reminder.sh   # 알림 JSON 한 줄
```

## 지우기

`winget uninstall --id jqlang.jq -e` (hook 들은 다시 아무것도 하지 않게 된다).

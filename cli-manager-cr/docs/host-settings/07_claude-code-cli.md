# 07. Claude Code CLI (`claude`)

> 2026-12-03 기록. 사용자 요청("claude cli를 설치해줘").
> 앱 빌드·시험에는 필요 없다. PowerShell·DariTerm 로컬 탭에서 Claude Code 를 직접 쓰기 위한 것이고,
> 같은 날 DariTerm 안에서 CLI 를 부르는 "Claude 에게 묻기" 기능을 만들었다가 사용자 지시로 롤백했다 — 터미널 출력을 복사해 `claude` 창에 붙여 넣어 묻는 편이 대화도 이어져 낫다는 판단.

## 무엇을

| 항목 | 값 |
|---|---|
| 설치 방법 | 공식 설치 스크립트(native build): `irm https://claude.ai/install.ps1 \| iex` |
| 버전 | 2.1.334 (2026-12-03 설치). 이후에는 CLI 가 스스로 업데이트한다 |
| 위치 | `%USERPROFILE%\.local\bin\claude.exe` |
| PATH | 설치 스크립트가 사용자 PATH 에 `%USERPROFILE%\.local\bin` 을 넣는다. 설치 전에 열려 있던 PowerShell·VS Code·DariTerm 은 다시 열어야 `claude` 가 잡힌다 |
| 관리자 권한 | 필요 없음 |
| 로그인 | 처음 `claude` 를 실행하면 브라우저로 Claude 계정(Pro/Max) 로그인. 자격 증명은 CLI 가 사용자 프로필에 보관한다 — 이 문서·스크립트에는 넣지 않는다 |

VS Code 확장의 Claude Code 는 확장 안에 들어 있는 별도 실행 파일이라, 이 설치와 관계없이 동작한다.

## 쓰는 법

```powershell
claude                                   # 대화형
claude -p "질문"                         # 한 번 묻고 끝
Get-Content .\error.log | claude -p "오류 원인 설명"
claude --version
```

## 문제 해결

- **"Unable to connect to Anthropic services / Connection to platform.claude.com timed out after 10 seconds"** (2026-12-03 한 번 겪음):
  국가 제한이 아니다(한국은 지원 국가). 이 PC 는 Cisco AnyConnect VPN(이더넷 3)이 IPv6 기본 경로 `::/0` 만 두고 IPv6 주소는 주지 않아
  IPv6 연결은 항상 실패하고, 같은 때 `curl` 도 한동안 11초씩 걸렸다가 곧 0.4초로 돌아왔다(IPv4 TCP·TLS 정상, 프록시 없음).
  **사용자가 VPN 을 끄자 정상 동작했다 — 원인은 VPN(확인됨).** 같은 때 VS Code 확장의 Claude Code 는 VPN 이 켜져 있어도 동작했다.
  대처: CLI 를 쓸 때는 VPN 을 끈다. VPN 을 켜 둔 채 써야 하면 IT 에 `claude.ai`·`claude.com`·`anthropic.com` 을 터널에서 빼 달라(split tunnel)고
  요청한다. 어댑터의 IPv6 끄기·IPv4 우선 정책 같은 PC 설정 변경은 관리자 권한이 필요하고 VPN 이 되돌릴 수 있어 하지 않았다.
- 로그인: VS Code 확장과 같은 `%USERPROFILE%\.claude\` 를 쓰므로, 확장에서 이미 로그인했다면 CLI 는 따로 로그인하지 않아도 된다.

## 지우기

`%USERPROFILE%\.local\bin\claude.exe` 를 지우고 사용자 PATH 에서 `%USERPROFILE%\.local\bin` 을 뺀다
(설정·로그인은 `%USERPROFILE%\.claude\` 에 있다 — VS Code 확장과 함께 쓰므로 지우지 않는다).

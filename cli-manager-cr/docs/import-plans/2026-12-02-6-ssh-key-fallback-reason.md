# 2026-12-02-6 SSH 키 로그인이 안 돼 비밀번호로 넘어갈 때 까닭을 비밀번호 창에 보이기

> 작성: 2026-12-02 · 결정 **D177** · 적용 대상: git 저장소 1.2.0 에 **2026-12-02-1 → -2 → -3 → -4 → -5 를 차례로 적용한 상태**
> 이 계획서 하나로 적용할 수 있다. 바뀌는 31개 파일(수정 28 + 새 파일 3)의 패치가 끝의 **부록**에 있고, 꺼내서 `git apply` 하는 명령이 §C 에 있다. §D 는 파일마다 무엇이 왜 바뀌는지의 설명이고, 줄 단위 내용은 부록의 패치가 전부다.

---

## A. 요청과 원인

- 사용자 보고(2026-12-02): **"서버에 key 를 설정했는데, log-in 할 때마다 비번을 묻는다. 원인은?"**
- 확인한 원인: 그 서버 항목은 키 계정(여러 서버가 함께 쓰는 SSH 키)에 연결돼 있었다. 앱은 키로 먼저 인증하는데 **서버가 그 키를 받지 않아**(서버의 `~/.ssh/authorized_keys` 에 공개 키가 없음 — 같은 서버에 다른 키로는 공개 키 로그인이 됐으므로 서버 설정은 정상) 비밀번호로 넘어갔다. 키 계정이라 물은 비밀번호는 저장하지 않는다(D172, 공통 계정 보호). 그래서 매번 묻는다.
- 인증 방식을 `password` → "키 파일"(`key`)로 바꿔도 같았다: 앱은 인증 방식이 `password` 여도 **계정에 개인 키가 있으면 키를 먼저** 쓰기 때문에(`internal/sshconn/auth.go` `authMethodsFor`) 서버에 보내는 것이 달라지지 않는다.
- 문제는 **그 까닭이 화면 어디에도 없다**는 것. 사용자 요청:
  - "key 로 log in 했을 때 실패하면 key 로그인이 실패해서 password log in 한다고 알려줘. key 가 없어서 실패하면 등록하라고도 알려줘."
  - "왜 password log-in 하는지 알 수가 없잖아." → "**암호를 묻는 창에 정보로 알려줘.**"
  - "지금도 log in 하면 화면에는 나온다(로그인 뒤의 '비밀번호는 저장하지 않았습니다' 안내). 단지 key log in 이 실패했다는 정보가 **password log in 할 때 함께** 나오는 것이 명확할 것 같다."
  - "아래와 같이 모호하게 하지 말고 **제목 표시줄에서 우클릭하라고 명시적으로** 적어줘. — ● 이 서버는 SSH 키 계정 "samsung-key"을(를) 씁니다. … — 우클릭 > 공개 키를 이 서버에 등록… 으로 키를 등록하면 다음부터 묻지 않습니다"
- 조사 중 함께 찾은 결함: 개인 키를 **읽지 못하면**(형식 오류, 키 암호 3번 틀림) 키 로더가 오류를 돌려줘 x/crypto 가 인증 전체를 멈추고 접속이 `ssh: handshake failed: ssh: no key found` 로 끝났다. 명세(spec/protocols.md §2.2 1 "끝내 못 읽으면 … 이 방법은 건너뜀")와 다르다.

## B. 정한 것 (D177)

| 항목 | 결정 |
|---|---|
| 어디에 보이나 | **비밀번호 요청 창 위쪽 안내 상자**(세션 제목 바로 아래, 실패 표시·입력란 위). `ui.request password` 에 `reason` 필드 |
| 터미널 | 창이 뜨면 내지 않는다(중복). **저장된 비밀번호로 넘어가 창이 안 뜰 때만** 터미널에 한 번 "{별칭}: {까닭}" |
| 언제 | 키 로그인을 하려던 접속(계정에 개인 키가 있거나 인증 방식이 `key`·`agent`)이 비밀번호로 넘어갈 때. 그 밖의 비밀번호 로그인에는 없다 |
| 판별 방법 | x/crypto v0.59 의 공개 키 인증은 키마다 먼저 "이 키를 받느냐"를 서버에 묻고(publickey 질의) **서버가 받는다고 답할 때만 서명**한다. 서명기를 감싸 서명이 불렸는지 보면 서버의 거부를 안다. 감쌀 때 `ssh.MultiAlgorithmSigner`·`ssh.AlgorithmSigner` 를 그대로 살린다 — 잃으면 RSA 키가 SHA-1(`ssh-rsa`)로만 서명해 요즘 서버에서 거부된다 |
| 까닭 5가지 | 아래 표 |
| 등록 메뉴 위치 | 안내에서 "우클릭" 대신 **"SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…""** 으로 적는다(터미널 안 우클릭은 기본 설정에서 붙여넣기). 기존 문구 `be.ssh.pwNotSavedKey`·`key.publicHelp`·도움말·시나리오도 같이 |
| 키를 못 읽을 때 | 접속을 멈추지 않고 다음 방법(비밀번호)으로 — 명세대로. **키 암호 창의 [취소]는 전처럼 접속을 멈춘다** |
| 고르지 않은 안 | 터미널에만 알리기(사용자: 창에 함께 나와야 명확). 창이 뜰 때 터미널에도 같은 줄(중복) |
| 한계 | "공개 키가 등록되어 있지 않다"는 클라이언트가 확정할 수 없다(서버의 권한·StrictModes·`AuthorizedKeysFile` 설정으로도 같은 거부가 온다) — 그래서 "등록되어 있지 않은 것 같습니다" |

| 경우 | 비밀번호 창 안내(ko) |
|---|---|
| 키를 보냈는데 서버가 받지 않음 | SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키를 받지 않았습니다 — 서버에 이 공개 키가 등록되어 있지 않은 것 같습니다. 로그인한 뒤 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 등록하면 다음부터 키로 로그인합니다. |
| 서버가 공개 키 인증을 받지 않음 | SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 이 서버는 키 로그인(publickey)을 받지 않습니다. |
| 쓸 키가 없음 | SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 쓸 키가 없습니다 — 서버 편집 > 로그인에서 키 파일이나 키 계정을 고르세요. |
| 개인 키를 읽지 못함 | SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 개인 키를 읽지 못했습니다: {오류} |
| 키를 받고도 비밀번호를 더 요구(부분 성공) | SSH 키는 확인됐습니다. 이 서버는 키와 비밀번호를 함께 요구해 비밀번호를 한 번 더 묻습니다. |

---

## C. 적용 순서

작업 위치: **git 저장소 최상위**. 이 계획서는 `cli-manager-cr/docs/import-plans/2026-12-02-6-ssh-key-fallback-reason.md` 에 둔다.

### C.0 전제 확인

```powershell
Select-String -Path cli-manager-cr/docs/decisions.md -Pattern '^\| D176 ' | Measure-Object | % Count     # 1 (2026-12-02-5 적용됨)
Select-String -Path cli-manager-cr/docs/decisions.md -Pattern '^\| D177 ' | Measure-Object | % Count     # 0 (아직 안 함)
Test-Path cli-manager-cr/internal/sshconn/keywatch.go                                                      # False
Select-String -Path cli-manager-cr/go.mod -Pattern 'golang.org/x/crypto v0.59.0'                          # 1줄 (다른 버전이면 §B "판별 방법"을 그 버전의 ssh/client_auth.go 로 다시 확인)
```

### C.1 패치 꺼내기 + 적용 (PowerShell)

```powershell
$plan = 'cli-manager-cr/docs/import-plans/2026-12-02-6-ssh-key-fallback-reason.md'
$text = [IO.File]::ReadAllText((Resolve-Path $plan), [Text.Encoding]::UTF8) -replace "`r`n", "`n"
$utf8 = New-Object Text.UTF8Encoding($false)
$rx = [regex]'(?s)<!-- FILE: (?<path>[^ ]+) -->\n~{8}[a-z]*\n(?<body>.*?)\n~{8}\n'
foreach ($m in $rx.Matches($text)) {
  $path = $m.Groups['path'].Value
  [IO.File]::WriteAllText((Join-Path (Get-Location) $path), $m.Groups['body'].Value + "`n", $utf8)
  "{0}  {1}" -f (Get-FileHash $path -Algorithm SHA256).Hash.ToLower(), $path
}
git apply --check --ignore-whitespace ssh-key-fallback.patch
git apply --ignore-whitespace ssh-key-fallback.patch
Remove-Item ssh-key-fallback.patch
git status --short   # 수정 28 + 새 파일 3 (internal/sshconn/keywatch.go, keywatch_test.go, frontend/src/screens/PasswordReason.test.tsx)
```

bash:

```bash
python3 - <<'PY'   # python3 이 Store 별칭뿐인 Windows 는 python
import re, hashlib
t = open('cli-manager-cr/docs/import-plans/2026-12-02-6-ssh-key-fallback-reason.md', encoding='utf-8').read().replace('\r\n', '\n')
for m in re.finditer(r'(?s)<!-- FILE: (\S+) -->\n~{8}[a-z]*\n(.*?)\n~{8}\n', t):
    p, body = m.group(1), m.group(2) + '\n'
    open(p, 'w', encoding='utf-8', newline='\n').write(body)
    print(hashlib.sha256(body.encode('utf-8')).hexdigest(), p)
PY
git apply --check --ignore-whitespace ssh-key-fallback.patch && git apply --ignore-whitespace ssh-key-fallback.patch && rm ssh-key-fallback.patch
```

꺼낸 패치의 SHA256 (LF): `91c426f276bc214359c73148234c1d8941204bceddbf15a1a9c558f4cb5a644f`

### C.2 검증

```powershell
cd cli-manager-cr
go build ./... ; go vet ./... ; $env:GOOS='linux'; go vet ./... ; Remove-Item Env:GOOS
go test -race ./...                                  # internal/sshconn 에 새 시험 11개(keywatch_test.go)
cd frontend; npx tsc --noEmit; npm test; cd ..       # 기대 72개 파일 541개 (새 파일 PasswordReason.test.tsx 2개)
wails build
```

---

## D. 파일별 설명

### D.1 백엔드 — `internal/sshconn`

| 파일 | 바뀌는 것 |
|---|---|
| `keywatch.go` (**새 파일**) | `keyWatch` — 한 접속의 키 로그인 기록: 키 로그인을 하려던 접속인지(`bExpect`), 꺼낼 키가 있었는지(`bSource`), 서버가 키 방식을 받아 키를 꺼냈는지·몇 개(`bTried`·`iOffered`), 읽지 못한 까닭(`szUnreadable`), 서버가 받아 서명을 요청했는지(`bAccepted`). `kind()` 의 판정 순서: 키 로그인 아님 → "" / 서명함 → partial / 못 읽었고 꺼낸 키 없음 → unreadable / 꺼낼 키 없음 → missing / 서버가 키 방식을 안 받음 → notAllowed / 그 밖 → rejected. `reason()` 이 문구, `noticeOnce()` 가 터미널 한 번. 서명기 감싸기 `watchedSigner`·`watchedAlgorithmSigner`·`watchedMultiSigner` |
| `auth.go` | `authMethodsFor` 가 `pWatch` 를 받아 키·에이전트 서명기를 `pWatch.signers(...)` 로 감싼다. 저장된 비밀번호는 `ssh.PasswordCallback` 으로 바꿔 쓰일 때 `noticeOnce`. 키보드-인터랙티브의 비밀번호 질문과 `askPassword` 가 까닭을 넘긴다. `keyLoader` 는 못 읽으면 `pWatch.unreadable` 을 남기고 **`nil, nil`**(다음 방법으로) — 키 암호 창 취소(`errCancelled`)는 그대로 오류 |
| `client.go` | `Connect` 가 `newKeyWatch` 를 만들어 1차 시도에 넘기고, 2차(비밀번호 직접 입력, 최대 4번)의 `askPasswordFor` 에 `pWatch.reason()` |
| `types.go` | `Prompter.Password` 에 마지막 인자 `szReason` |
| `sshconn_test.go` | `fakePrompt` 가 받은 까닭을 기록 |
| `keywatch_test.go` (**새 파일**) | 시험 서버(`keyServer` — 받을 공개 키, 키 방식 끄기, 부분 성공)로 11개: 거부(문구에 "공개 키를 이 서버에 등록"·"제목 표시줄", 터미널엔 같은 줄 없음) · 인증 방식 password 여도 거부 안내 · publickey 를 안 받는 서버 · 키 없음 · 못 읽음(이제 비밀번호로 넘어감) · 부분 성공 · 키 통과(묻지 않음) · 비밀번호 전용(까닭 없음) · 저장된 비밀번호(터미널 한 번) · RSA 키 감싸도 `rsa-sha2-256` 서명 + RSA 키로 실제 접속 |

### D.2 앱·화면

| 파일 | 바뀌는 것 |
|---|---|
| `internal/app/ssh_app.go` | `askPrompter.Password` 가 까닭이 있으면 `reason` 필드로 보낸다 |
| `frontend/src/state/requests.ts` | password 요청에 `reason?` |
| `frontend/src/screens/RequestDialogs.tsx` | `PasswordView`: 세션 제목 아래 `<div className="notice info" role="note">{reason}</div>` |
| `frontend/src/screens/PasswordReason.test.tsx` (**새 파일**) | 까닭이 있으면 안내 상자에 그대로, 없으면 상자 없음 |

### D.3 문구 — `locales/*.json` (10개 언어)

새 키 6개: `be.ssh.keyRejected` · `keyNotAllowed` · `keyMissing` · `keyUnreadable` · `keyPartial` · `keyFallback`(터미널용 "{name}: {reason}"). 고친 키 2개: `be.ssh.pwNotSavedKey`(로그인 뒤 "비밀번호는 저장하지 않았습니다" 안내), `key.publicHelp`(공개 키 창 도움말) — 둘 다 "SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…"".

### D.4 명세·도움말·기록

| 파일 | 바뀌는 것 |
|---|---|
| `spec/protocols.md` §2.2 | 1 의 "이 방법은 건너뜀"에 접속을 멈추지 않는다는 것, 새 항목 **"키에서 비밀번호로 넘어갈 때 까닭 알리기"**(판별·표·터미널 규칙), 키 계정 안내 문구의 메뉴 위치 |
| `spec/ipc.md` §3 | `password` 요청의 `reason?` |
| `spec/ui/dialogs.md` §4.2 | 안내 상자의 위치·모양 |
| `spec/behavior/ssh-keys.md` §3 | 안내 문구에서는 "제목 표시줄을 우클릭" 으로 적는다는 것 |
| `locales/help/ko.md`·`en.md` | 키 계정 안내·"서버에 등록" 단계의 메뉴 위치, "키 로그인이 안 되면" 한 줄 |
| `docs/scenarios.md`·`scenarios.en.md` | 20-2 메뉴 위치, 20-2a 키 로그인 실패 안내 |
| `docs/decisions.md` D177, `CHANGELOG.md` 미배포 "수정" 3줄, `CLAUDE.md` 계획서 인덱스 | — |

---

## E. 검증 (원본 PC 에서 한 것)

- 작업 폴더 = git 1.2.0 + 2026-12-02-1~5 적용 상태.
- `go build`·`go vet`(windows·linux) 오류 없음, `go test ./...` 20개 패키지 통과(기존 sshconn 시험 포함). `-race` 는 gcc 가 없어 못 돌렸다.
- `npx tsc --noEmit` 오류 없음, vitest 72개 파일 541개.
- `wails build` 성공.
- **실제 서버**(Linux 5.14 el9, OpenSSH): 서버에 등록되지 않은 Ed25519 키로 `Connect` → 비밀번호 창에 넘어온 까닭이 "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키를 받지 않았습니다 — … 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" …" (비밀번호 단계는 취소해 서버에는 키 시도만 남김). 터미널 안내 없음.
- **하지 못한 것**: 앱 화면에서 실제 비밀번호 창을 띄워 본 것(화면은 시험으로만), 부분 성공·publickey 를 안 받는 실제 서버(시험 서버로만).
- 패치 자체 시험: 2026-12-02-5 까지 적용한 사본에 이 계획서만 넣고 §C.1 실행 → 원본 PC 와 31개 파일 같음(줄바꿈 제외).

## F. 적용 뒤 수동 확인

| # | 조작 | 기대 |
|---|---|---|
| 1 | 공개 키를 등록하지 않은 서버에 키 계정(또는 키 파일)으로 접속 | 비밀번호 창 위쪽에 "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키를 받지 않았습니다 … 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" …" |
| 2 | 1 에서 비밀번호로 들어간 뒤 SSH 창 맨 위 **제목 표시줄을 우클릭** > 공개 키를 이 서버에 등록… → 그 키로 [등록] → 창을 닫고 다시 접속 | 비밀번호를 묻지 않고 키로 들어간다 |
| 3 | 1 의 서버가 키 계정을 쓰면 로그인 뒤 터미널 안내 | "… 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 키를 등록하면 다음부터 묻지 않습니다" |
| 4 | 비밀번호만 쓰는 서버(계정에 키 없음, 인증 방식 비밀번호)로 접속 | 비밀번호 창에 안내 상자가 없다(전과 같음) |
| 5 | 비밀번호도 저장돼 있는 서버에서 키가 거부되는 경우 | 창이 뜨지 않고 들어가며, 터미널 접속 안내에 "● {별칭}: SSH 키 로그인에 실패해 …" 한 줄 |
| 6 | 키 암호가 걸린 키로 접속해 키 암호 창에서 3번 틀림 | 접속이 끝나지 않고 비밀번호 창이 뜨며 "개인 키를 읽지 못했습니다: …" 안내. 키 암호 창에서 [취소]하면 접속이 멈춘다(전과 같음) |
| 7 | 공개 키 창(설정 > 보안 > 키 계정의 [공개 키]) 도움말 | "… 열린 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 바로 넣을 수도 있습니다." |

---

## G. 부록 — 패치 전문

`<!-- FILE: 경로 -->` 다음의 `~~~~~~~~` 사이가 패치 전부다(저장소 최상위 기준). §C.1 로 꺼낸다.

<!-- FILE: ssh-key-fallback.patch -->
~~~~~~~~diff
diff --git a/cli-manager-cr/CHANGELOG.md b/cli-manager-cr/CHANGELOG.md
index 6b2d9b1..c503fab 100644
--- a/cli-manager-cr/CHANGELOG.md
+++ b/cli-manager-cr/CHANGELOG.md
@@ -17,6 +17,9 @@
 - **도움말 본문**을 처음 쓴 원래 글로 바꿨다 — 명령 모음의 "변수", 매크로의 "단축키" 같은 소제목과 예시가 더 들어 있다. 1.2.0 의 "SSH 키 만들기와 서버에 등록", "시리얼 HEX 보기·HEX 보내기·XMODEM" 항목은 그대로다. (D167)
 
 ### 수정
+- **SSH 키 로그인이 안 돼 비밀번호를 물을 때 까닭을 알려 준다**: 비밀번호 창 위쪽에 "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키를 받지 않았습니다 …" 처럼 나오고, 서버에 공개 키를 등록하는 방법(SSH 창 맨 위의 제목 표시줄을 우클릭 > 공개 키를 이 서버에 등록…)도 함께 보인다. 서버가 키 로그인을 받지 않거나, 쓸 키가 없거나, 키를 읽지 못한 경우도 각각 알린다. (D177)
+- 개인 키를 읽지 못하면(키 암호를 3번 틀리는 등) 비밀번호로 넘어가지 않고 접속이 끝나던 문제. (D177)
+- "우클릭 > 공개 키를 이 서버에 등록…" 안내가 어디를 우클릭하라는 것인지 모호하던 것 — "SSH 창 맨 위의 제목 표시줄을 우클릭" 으로 적었다. (D177)
 - 복사한 직후 붙여넣기(오른쪽 클릭·Ctrl+V)가 가끔 아무것도 붙지 않던 문제 — 클립보드 기록을 읽는 다른 프로그램(메신저 등)이 클립보드를 잠깐 잡고 있으면 곧바로 포기했다. 이제 잠깐(최대 0.5초) 기다렸다 읽는다. (D175, KI-013)
 - 접속할 때 터미널에 나오는 안내(경유 서버·프록시·비밀번호 저장 등)가 긴 경우 앞뒤가 잘려 보이던 문제 — 안내마다 `●` 로 시작하는 한 줄로 나온다. (D173)
 - **접속할 때 물은 비밀번호를 "저장"하면, 그 서버가 쓰던 SSH 키 계정이나 여러 서버가 함께 쓰는 공통 계정이 그 서버의 비밀번호 계정으로 바뀌던 문제**: 키 계정이면 저장하지 않고 공개 키 등록을 안내하고, 공통 계정이면 그대로 둔 채 그 서버 전용 계정을 따로 만든다. 이미 바뀐 키 계정은 보관함을 열 때 키 계정으로 되돌리고 알린다. (D172)
diff --git a/cli-manager-cr/CLAUDE.md b/cli-manager-cr/CLAUDE.md
index 6d535a4..ea8ffc5 100644
--- a/cli-manager-cr/CLAUDE.md
+++ b/cli-manager-cr/CLAUDE.md
@@ -49,7 +49,7 @@
 | [CHANGELOG.md](./CHANGELOG.md) | 버전 이력 (배포할 때마다 한 절) |
 | [.claude/skills/dariterm-release/SKILL.md](./.claude/skills/dariterm-release/SKILL.md) | **배포 절차 skill** (`dariterm-release`): 검증 → 성격별 커밋 → 버전 올림·MSIX·설치 파일 → 배포 문서·스토어 문구·설명서·도움말 → push → 릴리스 저장소 게시(Chrome)·확인 → Partner Center 제출 안내 (1.2.0 배포에서 검증, D161·D166) |
 | [docs/releases/](./docs/releases/1.2.0.md) | 버전별 배포 안내(배포 파일·SHA256·설치·업그레이드·배포 전 확인). 최신 [1.2.0](./docs/releases/1.2.0.md) (D161, 2026-11-28, MSIX + 설치 파일, 같은 날 SSH 키 D162·시리얼 HEX D163·XMODEM D164 를 넣어 다시 만듦 D166, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.1.0](./docs/releases/1.1.0.md) (D123-1, 2026-11-25 에 11-25 변경을 합쳐 다시 만듦 D133, MSIX 만, 2026-11-25 스토어 제출·인증 끝남), 이전 [1.0.0](./docs/releases/1.0.0.md) (D106-1) |
-| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014). [2026-12-02-4](./docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md): **클립보드를 다른 프로그램이 잠깐 잡고 있으면 최대 0.5초 기다렸다 연다** — 복사 직후 붙여넣기가 가끔 비던 것·클립보드 시험이 흔들리던 것(D175, KI-013). [2026-12-02-5](./docs/import-plans/2026-12-02-5-sftp-resume.md): **끊긴 파일 전송을 이어 보내기**(같은 파일을 다시 보내면 묻는다 → 끝 10K 확인 → 끝나면 checksum, 서버에서 못 구하면 묻는다) + 전송 목록 [취소] 버튼(D176) |
+| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014). [2026-12-02-4](./docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md): **클립보드를 다른 프로그램이 잠깐 잡고 있으면 최대 0.5초 기다렸다 연다** — 복사 직후 붙여넣기가 가끔 비던 것·클립보드 시험이 흔들리던 것(D175, KI-013). [2026-12-02-5](./docs/import-plans/2026-12-02-5-sftp-resume.md): **끊긴 파일 전송을 이어 보내기**(같은 파일을 다시 보내면 묻는다 → 끝 10K 확인 → 끝나면 checksum, 서버에서 못 구하면 묻는다) + 전송 목록 [취소] 버튼(D176). [2026-12-02-6](./docs/import-plans/2026-12-02-6-ssh-key-fallback-reason.md): **SSH 키 로그인이 안 돼 비밀번호로 넘어갈 때 까닭을 비밀번호 창에**(거부 → 제목 표시줄 우클릭으로 등록 안내) + 키를 못 읽으면 비밀번호로 넘어감(D177) |
 | [docs/host-settings/](./docs/host-settings/README.md) | 빌드 PC 에 설치한 도구(NSIS 등), 라이선스 서명 비밀키 위치, 점검·설치 스크립트 |
 | [.claude/known-issues.md](./.claude/known-issues.md) | 알려진 지뢰 |
 
diff --git a/cli-manager-cr/docs/decisions.md b/cli-manager-cr/docs/decisions.md
index fab6879..c902419 100644
--- a/cli-manager-cr/docs/decisions.md
+++ b/cli-manager-cr/docs/decisions.md
@@ -205,3 +205,4 @@
 | D174 | 2026-12-02 | **같은 데이터 폴더로는 DariTerm 을 하나만 실행한다(KI-014)**: 앱마다 store.json·vault.json 을 시작할 때 읽어 메모리에 두고 저장할 때 통째로 써서, 같은 폴더로 둘이 뜨면 나중에 쓴 쪽이 다른 쪽 저장을 지웠다(2026-12-02 스토어판 1.2.0 + 새 빌드 → MSD02 계정 연결 사라짐). 사용자 지시 "하나만 뜨도록 수정해줘". Wails v2.17.1 의 `SingleInstanceLock` 을 쓰되, Wails 는 `wails.Run` 안에서(= `app.NewService` 가 데이터를 연 뒤) 검사하므로 `main` 에서 **데이터를 열기 전에** 같은 잠금을 미리 본다(`instance_windows.go` `handOffToRunning`: Wails 와 같은 이름의 뮤텍스를 `OpenMutex` 로 보기만 하고, 있으면 Wails 의 메시지 창 — 메시지 전용 창이라 `FindWindowEx(HWND_MESSAGE)` — 에 같은 모양의 `WM_COPYDATA` 를 보내고 끝남 — 보내기 전에 `AllowSetForegroundWindow(첫 앱 pid)` 로 맨 앞으로 가져올 권한을 넘긴다. 넘기지 않으면 Windows 가 막아 작업 표시줄 아이콘만 깜빡였다(사용자 보고, 시험으로 재현·확인). 첫 앱은 `OnSecondInstanceLaunch` 에서 창을 앞으로(되살리기·보이기·잠깐 항상 위). 잠금 id = `dariterm-` + SHA-256(소문자·정리한 데이터 폴더 경로) 앞 8바이트 — 스토어판·설치판·개발 빌드가 같은 폴더면 하나, `DARITERM_DATA` 로 따로 주면 따로. Windows 밖은 Wails 의 잠금에 맡긴다(데이터를 연 뒤 검사하지만 저장 전에 끝남). 실제 확인: 임시 데이터 폴더로 두 번 실행 → 두 번째가 0.08초에 종료 코드 0, 첫 앱 유지. 다른 창으로 덮은 뒤 두 번째 실행 → 맨 앞 창이 첫 앱(권한 넘기기 전에는 아님) | 여러 프로세스를 허용하며 저장 직전에 다시 읽어 항목 단위로 합치는 안은 고르지 않았다 — store·vault·창 배치·git 동기화·백업을 모두 프로세스 사이에서 맞춰야 하는 큰 작업이고(사용자 질문 "여러 프로세스로 띄우려면 많이 수정해야 하나?"에 며칠 규모로 답함), 탭·창 나누기로 충분하다. 1.2.0 이하가 함께 떠 있는 경우는 막지 못한다(그 버전에 잠금이 없음) — 저장 전 외부 변경 확인은 이번 범위 밖. 계획서 docs/import-plans/2026-12-02-3-single-instance.md |
 | D175 | 2026-12-02 | **클립보드를 열 때 다른 프로그램이 잡고 있으면 잠깐 기다렸다 다시 연다(KI-013)**: 사용자 요청 "KI-013 도 테스트 해서 수정해줘". 재현: `go test -count=100 ./internal/clipboard/` 에서 `TestClipboardInfoIsFastForText` 가 6번 `empty` 로 실패(패키지 하나만 돌려도). 진단: 쓰기 직후 KakaoTalk(클립보드 기록을 읽는 프로그램)이 클립보드를 열어, 다시 열기가 300번 중 186번 막혔다(보통 0.5ms, 가장 길게 19ms, `OpenClipboard` 오류 "Access is denied"). `openClip` 은 쉬지 않고 10번만 다시 시도해 몇 µs 만에 포기했고, `GetInfo` 는 읽기 오류를 "비어 있음"으로 판정했다 — 시험만이 아니라 앱의 붙여넣기(clip.info·clip.read)도 복사 직후에 같은 이유로 빈 결과가 날 수 있었다. 고침(`internal/clipboard/clipboard_windows.go`): 5ms 간격으로 최대 0.5초 다시 시도(`g_cdurOpenRetry`·`g_cdurOpenTimeout`), 열린 클립보드는 연 스레드에 묶이므로 닫을 때까지 `runtime.LockOSThread`. 시험 2개(다른 스레드가 자기 창으로 60ms 잡아도 기다려 읽음, 0.8초 잡으면 약 0.5초에 오류) — 고치기 전 코드에서는 둘 다 실패. 고친 뒤 100번 반복·다른 프로세스가 클립보드를 계속 읽는 동안 40번 반복·`go test ./...` 3번 모두 통과 | 시험만 따로 돌리기(`-p 1`)·시험 쪽 재시도는 고르지 않았다 — 원인이 다른 프로그램이라 `-p 1` 로도 실패했고, 앱의 붙여넣기도 같은 경로를 쓴다. 기다리는 시간은 못 열 때만 생기고 최대 0.5초(붙여넣기가 멈춘 듯 보이지 않을 만큼, 잰 최댓값 19ms 의 25배). 계획서 docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md |
 | D176 | 2026-12-02 | **끊긴 파일 전송을 이어 보낸다 + 전송 목록에 [취소]**: 사용자 질문 "현재는 파일을 올리다 중단되면 삭제하고 있다. resume 하게 하려면?" 에 방법을 답한 뒤 사용자가 정함 — ① 사용자가 취소하면 삭제(끊김·오류면 남김) ② "다시 시도" 버튼 없음 ③ 이어 보낼 파일이 있으면 창으로 묻는다(이어서 전송 / 지우고 새로 전송) ④ 1MB 보다 크면 끝 10K 를 버리고 다시 쓰되 그 10K 가 원본과 같은지 확인 ⑤ 이어 보냈으면 끝에 checksum 확인 — 서버에서 `sha256sum` 을 실행(A), 안 되면 모달(양쪽 크기 표시)로 묻고 확인하면 다시 읽어 계산(B), 확인하지 않으면 확인 없이 완료 ⑥ checksum·크기가 다르면 실패 + 삭제 ⑦ 여러 파일은 "남은 파일에도 같게 적용", 모달 중 끊김·앱 닫힘은 남김, A 가 안 된 연결은 다시 시도 안 함 ⑧ [올리기] 경로("전송" 상자)에 취소 추가. 구현: `internal/sftpfs/resume.go` `resumeCopy`(업로드·다운로드·끌어 놓기 복사가 공통으로 씀) — 임시 이름의 8자리를 무작위 대신 SHA-256(원본 파일시스템 키·경로·크기·수정 시각) 앞 4바이트로(`resumePartPath`), `Backend` 에 `OpenReadAt`·`OpenWriteAt`, 서버 checksum 은 `remoteHash`(같은 SSH 연결의 exec 채널, `sshconn.Conn.Output`), 질문은 기존 `ui.request` 에 kind `resume`·`verify`(전송 중 그 파일 차례에 묻는다), 전송 큐 취소 `CancelTransfer`(`sftp.cancelTransfer`), 전송 정보에 `phase`(verify). 끝 10K 확인이 뜻이 있는 근거: SFTP 클라이언트를 동시 쓰기 옵션 없이 만들어(`sshconn/sftp.go`) pkg/sftp v1.13.13 이 조각마다 응답을 받고 다음을 보내므로 임시 파일 중간에 빈 곳이 생기지 않는다. Go 시험 21개(`resume_test.go` — 끊김 뒤 잇기·새로 보내기·답 없음·끝 다름·checksum 다름·서버 계산 없음 → 묻기·1MB 이하·원본 바뀜·취소 삭제·실제 SFTP 파이프 올리기/받기·큐 취소·복사 작업 올리기/받기), 화면 시험 6개(`Resume.test.tsx`), 문구 19개 × 10개 언어 | 답이 없던 항목은 권장안으로 정함: 끝 10K 가 다르면 알리고 처음부터, 1MB 이하는 묻지 않고 처음부터, 받기·끌어 놓기 복사도 같은 규칙. 처음 제안한 "시작 전에 검사해 한 번에 묻기(2단계 호출)" 대신 전송 중에 묻는다 — 폴더는 시작 전에 서버의 임시 파일을 모두 찾아야 하고(파일마다 조회), checksum 질문은 어차피 전송 중에 물어야 해 같은 장치를 썼다. 서버 → 서버 복사는 잇지 않는다(이 PC 의 임시 사본을 끝나면 지우는 구조). 편집 뒤 다시 올리기·붙여넣기용 `dt-` 올리기도 잇지 않는다(이름이 매번 다름). 남는 것: 원본이 바뀐 뒤 버려진 예전 임시 파일은 자동으로 치우지 않는다(파일 목록에 보이므로 직접 지운다), B 확인 중에는 진행률 없이 "확인 중"만 보인다, 앱 화면에서 두 창이 실제로 뜨는 것은 계획서 §F. 실제 서버 확인(2026-12-02, Linux 5.14 el9·coreutils 8.32, 64MB·150MB 더미, 실서버 시험 `realserver_test.go` 8가지 — SSH 연결을 실제로 끊음): 남은 임시 파일이 원본 앞부분과 같음(빈 곳 없음), 이어 올리기 진행 시작 = 남은 크기 − 10240, 서버 `sha256sum` 1번, 앞부분 망가짐 → checksum 실패·삭제·기존 대상 그대로, 끝부분 망가짐 → 알리고 처음부터, 새로 전송, 답 없음 → 남김, 서버 계산 불가 → 묻고 다시 읽어 확인, 전송 목록 취소 → 서버에 아무것도 안 남음, 이어 받기 모두 통과. 계획서 docs/import-plans/2026-12-02-5-sftp-resume.md |
+| D177 | 2026-12-02 | **SSH 키 로그인이 안 돼 비밀번호로 넘어갈 때 까닭을 비밀번호 창에 보인다 + 등록 메뉴 위치를 "제목 표시줄 우클릭"으로 적는다**: 사용자 보고 "kai-test-vm-02 에 key 를 설정했는데 log-in 할 때마다 비번을 묻는다" — 원인은 서버가 samsung-key 를 받지 않음(공개 키 미등록 추정, 이 서버의 공개 키 로그인 자체는 정상), 키 계정이라 물은 비밀번호도 저장하지 않음(D172). 앱은 그 까닭을 어디에도 보이지 않았다. 사용자 요청: "key 로그인이 실패해서 password 로그인한다고 알려줘. key 가 없어서 실패하면 등록하라고도", "왜 password log-in 하는지 알 수가 없잖아", "암호를 묻는 창에 정보로 알려줘", "key log in 이 실패했다는 정보가 password log in 할 때 함께 나오는 것이 명확", "모호하게 하지 말고 제목 표시줄에서 우클릭하라고 명시적으로". 구현: `internal/sshconn/keywatch.go` `keyWatch` — x/crypto v0.59 는 키마다 서버에 먼저 묻고(publickey 질의) 서버가 받을 때만 서명하므로, 서명기를 감싸(MultiAlgorithmSigner·AlgorithmSigner 를 그대로 살려 RSA SHA-2 선택 유지) 서명 여부로 거부를 안다. 까닭 5가지: 거부(등록 안내) · 서버가 publickey 를 안 받음 · 쓸 키 없음 · 개인 키를 못 읽음 · 부분 성공(키 확인 뒤 비밀번호 더 요구). `Prompter.Password` 에 까닭 인자, `ui.request password` 에 `reason`, 비밀번호 창 위쪽 안내 상자. 저장된 비밀번호로 넘어가 창이 안 뜨면 터미널에 한 번. 함께 고침: 개인 키를 읽지 못하면(형식 오류·키 암호 3번 틀림) 접속이 "no key found" 로 끝나던 것을 명세(protocols.md §2.2 1 "이 방법은 건너뜀")대로 비밀번호로 넘어가게. "우클릭 > 공개 키를 이 서버에 등록…" 이 모호하다는 지적으로 `be.ssh.pwNotSavedKey`·`key.publicHelp`·도움말·시나리오를 "SSH 창 맨 위의 제목 표시줄을 우클릭" 으로(터미널 안 우클릭은 기본 설정에서 붙여넣기). Go 시험 11개(`keywatch_test.go`, 시험 서버로 거부·publickey 없음·키 없음·못 읽음·부분 성공·키 통과·비밀번호 전용·저장된 비밀번호·RSA SHA-2), 화면 시험 2개, 문구 6개 추가 + 2개 고침 × 10개 언어 | 터미널에만 알리는 안은 고르지 않았다(사용자: 창에 함께 나와야 명확). 창이 뜰 때 터미널에도 같은 줄을 내는 안은 중복이라 뺐다. "공개 키 미등록"은 클라이언트가 확정할 수 없다(서버의 권한·StrictModes·AuthorizedKeysFile 설정으로도 거부된다) — 그래서 "등록되어 있지 않은 것 같습니다" 로 적었다. 계획서 docs/import-plans/2026-12-02-6-ssh-key-fallback-reason.md |
diff --git a/cli-manager-cr/docs/scenarios.en.md b/cli-manager-cr/docs/scenarios.en.md
index 1d1499a..c0faa83 100644
--- a/cli-manager-cr/docs/scenarios.en.md
+++ b/cli-manager-cr/docs/scenarios.en.md
@@ -265,7 +265,8 @@ Every setting is saved as soon as you change it (no Save button).
 | # | Situation | What you do | What the app does |
 |---|---|---|---|
 | 20-1 | Create a key | Settings > Security > [Create SSH key] (name, Ed25519/RSA 4096, passphrase) | Saves a key account in the vault and opens the public key window (copy, fingerprint). |
-| 20-2 | Add it to a server | Right-click an SSH pane signed in with a password > Add public key to this server… | Adds one line to `~/.ssh/authorized_keys` over the current connection (unchanged if the key is there). With "Sign in to this server with this key from next time" on, the server settings switch to the key. |
+| 20-2 | Add it to a server | In an SSH pane signed in with a password, right-click the title bar at the top > Add public key to this server… | Adds one line to `~/.ssh/authorized_keys` over the current connection (unchanged if the key is there). With "Sign in to this server with this key from next time" on, the server settings switch to the key. |
+| 20-2a | Key sign-in failure notice | Connect with a key account to a server where the public key is not registered | The password dialog shows "SSH key sign-in failed, so signing in with a password. The server did not accept this key … right-click the title bar … "Add public key to this server…"" at the top. After 20-2, connecting again does not ask for a password. |
 | 20-3 | See the public key again | [Public key] on a key account | The public key line and fingerprint, with [Copy]. |
 | 20-4 | Server without sh | Add to a Windows OpenSSH server | "Could not add the public key on the server: …" — copy the public key and add it yourself. |
 
diff --git a/cli-manager-cr/docs/scenarios.md b/cli-manager-cr/docs/scenarios.md
index c74d55b..114a0b5 100644
--- a/cli-manager-cr/docs/scenarios.md
+++ b/cli-manager-cr/docs/scenarios.md
@@ -266,7 +266,8 @@
 | # | 상황 | 하는 일 | 앱 동작 |
 |---|---|---|---|
 | 20-1 | 키 만들기 | 설정 > 보안 > [SSH 키 만들기] (이름·Ed25519/RSA 4096·키 암호) | 보관함에 키 계정 저장 → 공개 키 창(복사·지문)을 곧바로 연다(spec/behavior/ssh-keys.md). |
-| 20-2 | 서버에 등록 | 비밀번호로 접속한 SSH 창 우클릭 > 공개 키를 이 서버에 등록… | 지금 연결로 `~/.ssh/authorized_keys` 에 한 줄 추가(같은 키가 있으면 그대로). "다음 접속부터 이 키로 로그인"이 켜져 있으면 서버 설정도 키로 바꾼다. |
+| 20-2 | 서버에 등록 | 비밀번호로 접속한 SSH 창 맨 위의 제목 표시줄 우클릭 > 공개 키를 이 서버에 등록… | 지금 연결로 `~/.ssh/authorized_keys` 에 한 줄 추가(같은 키가 있으면 그대로). "다음 접속부터 이 키로 로그인"이 켜져 있으면 서버 설정도 키로 바꾼다. |
+| 20-2a | 키 로그인 실패 안내 | 공개 키를 등록하지 않은 서버에 키 계정으로 접속 | 비밀번호 창 위쪽에 "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키를 받지 않았습니다 … 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…"" 안내. 20-2 로 등록한 뒤 다시 접속하면 비밀번호를 묻지 않는다. |
 | 20-3 | 공개 키 다시 보기 | 키 계정 줄의 [공개 키] | 공개 키 한 줄과 지문, [복사]. |
 | 20-4 | sh 없는 서버 | Windows OpenSSH 서버에 등록 | "서버에 공개 키를 등록하지 못했습니다: …" — 공개 키를 복사해 직접 넣는다. |
 
diff --git a/cli-manager-cr/frontend/src/screens/PasswordReason.test.tsx b/cli-manager-cr/frontend/src/screens/PasswordReason.test.tsx
new file mode 100644
index 0000000..0a94189
--- /dev/null
+++ b/cli-manager-cr/frontend/src/screens/PasswordReason.test.tsx
@@ -0,0 +1,34 @@
+// 비밀번호 창의 "키 로그인이 안 된 까닭" 안내(D177, spec/ui/dialogs.md §4.2).
+import { afterEach, beforeEach, describe, expect, it } from 'vitest';
+import { cleanup, render, screen } from '@testing-library/react';
+import { setBackend } from '../ipc/backend';
+import { createFakeBackend } from '../ipc/fakeBackend';
+import { useRequests, type UiRequest } from '../state/requests';
+import { RequestDialogs } from './RequestDialogs';
+
+function pwReq(reason?: string): UiRequest {
+  return { requestId: 'p1', kind: 'password', sessionTitle: 'web-1', prompt: 'deploy@10.0.0.5 비밀번호', username: 'deploy', allowSave: true, reason };
+}
+
+beforeEach(() => {
+  setBackend(createFakeBackend());
+  useRequests.setState({ queue: [] });
+});
+
+afterEach(() => cleanup());
+
+describe('비밀번호 창의 키 로그인 실패 안내', () => {
+  it('reason 이 있으면 창 위쪽 안내 상자에 그대로 보인다', () => {
+    const reason = 'SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키를 받지 않았습니다.';
+    useRequests.getState().push(pwReq(reason));
+    render(<RequestDialogs />);
+    expect(screen.getByTestId('pw-reason').textContent).toBe(reason);
+    expect(screen.getByRole('note')).toBeTruthy();
+  });
+
+  it('reason 이 없으면 안내 상자가 없다(평소 비밀번호 로그인)', () => {
+    useRequests.getState().push(pwReq());
+    render(<RequestDialogs />);
+    expect(screen.queryByTestId('pw-reason')).toBeNull();
+  });
+});
diff --git a/cli-manager-cr/frontend/src/screens/RequestDialogs.tsx b/cli-manager-cr/frontend/src/screens/RequestDialogs.tsx
index adc4875..716db1c 100644
--- a/cli-manager-cr/frontend/src/screens/RequestDialogs.tsx
+++ b/cli-manager-cr/frontend/src/screens/RequestDialogs.tsx
@@ -68,6 +68,7 @@ function PasswordView({ req, onAnswer, onCancel }: { req: Extract<UiRequest, { k
       foot={<><button className="btn" type="button" onClick={onCancel}>{t('common.cancel')}</button><button className="btn primary" type="submit" form="pw-form">{t('common.ok')}</button></>}>
       <form id="pw-form" onSubmit={submit} style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
         <div className="faint">[{req.sessionTitle}]</div>
+        {req.reason && <div className="notice info" role="note" data-testid="pw-reason" style={{ lineHeight: 1.6 }}>{req.reason}</div>}
         {req.failed && <div className="err-text">{t('auth.failed')}</div>}
         <Field label={req.prompt || t('cred.password')}>
           <input className="input" type="password" autoFocus value={pw} onChange={(e) => setPw(e.target.value)} />
diff --git a/cli-manager-cr/frontend/src/state/requests.ts b/cli-manager-cr/frontend/src/state/requests.ts
index 8ac7d84..e3d7d4a 100644
--- a/cli-manager-cr/frontend/src/state/requests.ts
+++ b/cli-manager-cr/frontend/src/state/requests.ts
@@ -5,7 +5,8 @@ import { getBackend } from '../ipc/backend';
 
 export type UiRequest =
   | { requestId: string; kind: 'hostkey'; sessionTitle: string; hostPort: string; keyType: string; fingerprint: string; changed: boolean; oldFingerprint?: string }
-  | { requestId: string; kind: 'password'; sessionTitle: string; prompt: string; username: string; allowSave: boolean; failed?: boolean }
+  /** reason: SSH 키 로그인이 안 돼 비밀번호로 넘어온 까닭(D177) — 창 위쪽 안내 상자로 보인다. */
+  | { requestId: string; kind: 'password'; sessionTitle: string; prompt: string; username: string; allowSave: boolean; failed?: boolean; reason?: string }
   | { requestId: string; kind: 'keyboard'; sessionTitle: string; name: string; instructions: string; prompts: { prompt: string; echo: boolean }[] }
   | { requestId: string; kind: 'passphrase'; sessionTitle: string }
   | { requestId: string; kind: 'username'; sessionTitle: string }
diff --git a/cli-manager-cr/internal/app/ssh_app.go b/cli-manager-cr/internal/app/ssh_app.go
index 11f261c..cae7d64 100644
--- a/cli-manager-cr/internal/app/ssh_app.go
+++ b/cli-manager-cr/internal/app/ssh_app.go
@@ -501,7 +501,7 @@ func (pPrompt *askPrompter) HostKey(szTitle string, szHostPort string, szKeyType
 }
 
 // Password 는 비밀번호 요청이다. 응답은 {password, save}.
-func (pPrompt *askPrompter) Password(szTitle string, szPrompt string, szUsername string, bFailed bool) (string, bool, bool) {
+func (pPrompt *askPrompter) Password(szTitle string, szPrompt string, szUsername string, bFailed bool, szReason string) (string, bool, bool) {
 	mapFields := map[string]any{
 		"sessionTitle": szTitle,
 		"prompt":       szPrompt,
@@ -511,6 +511,9 @@ func (pPrompt *askPrompter) Password(szTitle string, szPrompt string, szUsername
 	if bFailed {
 		mapFields["failed"] = true
 	}
+	if szReason != "" {
+		mapFields["reason"] = szReason // SSH 키 로그인이 안 돼 비밀번호로 넘어온 까닭 — 창에 안내로 보인다 (D177)
+	}
 	raw, bOk := pPrompt.ask("password", mapFields)
 	if !bOk {
 		return "", false, false
diff --git a/cli-manager-cr/internal/sshconn/auth.go b/cli-manager-cr/internal/sshconn/auth.go
index 230880d..9191b17 100644
--- a/cli-manager-cr/internal/sshconn/auth.go
+++ b/cli-manager-cr/internal/sshconn/auth.go
@@ -21,27 +21,34 @@ var errCancelled = i18n.NewError("be.cancelled")
 // authMethodsFor 는 protocols.md §2.2 의 순서로 인증 방법 목록을 만든다.
 // 순서: 개인 키 → 에이전트(agent·key 일 때) → 저장된 비밀번호 → 키보드-인터랙티브 → 비밀번호 직접 입력(최대 4번).
 // agentSigners 가 nil 이면 에이전트를 건너뛴다. notice 는 터미널 안내 줄을 보낸다.
-func authMethodsFor(tgt *Target, username string, prompt Prompter, agentSigners func() ([]ssh.Signer, error), asked *askedSecret, notice func(string)) []ssh.AuthMethod {
+// pWatch 는 키 로그인이 어떻게 됐는지 기록해, 비밀번호로 넘어갈 때 까닭을 알린다 (D177).
+func authMethodsFor(tgt *Target, username string, prompt Prompter, agentSigners func() ([]ssh.Signer, error), asked *askedSecret, notice func(string), pWatch *keyWatch) []ssh.AuthMethod {
 	var methods []ssh.AuthMethod
 	if len(tgt.PrivateKey) > 0 {
-		methods = append(methods, ssh.PublicKeysCallback(keyLoader(tgt, prompt, notice)))
+		methods = append(methods, ssh.PublicKeysCallback(pWatch.signers(keyLoader(tgt, prompt, notice, pWatch))))
 	}
 	if agentSigners != nil && (tgt.AuthType == "agent" || tgt.AuthType == "key") {
-		methods = append(methods, ssh.PublicKeysCallback(agentSigners))
+		methods = append(methods, ssh.PublicKeysCallback(pWatch.signers(agentSigners)))
 	}
 	if tgt.Password != "" {
-		methods = append(methods, ssh.Password(tgt.Password))
+		szSaved := tgt.Password
+		methods = append(methods, ssh.PasswordCallback(func() (string, error) {
+			// 저장된 비밀번호로 넘어가면 비밀번호 창이 뜨지 않으므로, 까닭을 터미널에 한 줄 남긴다.
+			pWatch.noticeOnce(tgt.Title, notice)
+			return szSaved, nil
+		}))
 	}
-	methods = append(methods, ssh.KeyboardInteractive(keyboardHandler(tgt, username, prompt, asked)))
+	methods = append(methods, ssh.KeyboardInteractive(keyboardHandler(tgt, username, prompt, asked, pWatch)))
 	// 비밀번호 직접 입력(최대 4번)은 Connect 에서 연결을 새로 맺어 가며 처리한다.
 	// x/crypto/ssh 는 같은 이름의 인증 방법을 한 연결에서 두 번 쓰지 않기 때문이다.
 	return methods
 }
 
 // askPassword 는 비밀번호 요청 창을 띄운다. 인증 성공 시 저장할지는 asked 에 남겨 두었다가 호출자가 판단한다.
-func askPassword(tgt *Target, username string, prompt Prompter, asked *askedSecret, bFailed bool) (string, error) {
+// szReason 은 SSH 키 로그인이 안 돼 비밀번호로 넘어온 까닭이다 — 창에 안내로 보인다(없으면 빈 값, D177).
+func askPassword(tgt *Target, username string, prompt Prompter, asked *askedSecret, bFailed bool, szReason string) (string, error) {
 	szPrompt := i18n.T("be.ssh.passwordPrompt", "user", username, "host", tgt.Host)
-	szPassword, bSave, bOk := prompt.Password(tgt.Title, szPrompt, username, bFailed)
+	szPassword, bSave, bOk := prompt.Password(tgt.Title, szPrompt, username, bFailed, szReason)
 	if !bOk {
 		return "", errCancelled
 	}
@@ -53,10 +60,10 @@ func askPassword(tgt *Target, username string, prompt Prompter, asked *askedSecr
 
 // keyboardHandler 는 키보드-인터랙티브 질문을 처리한다 (protocols.md §2.2 4번).
 // 질문 하나·에코 없음·"pass" 포함이면 비밀번호 요청으로 처리한다.
-func keyboardHandler(tgt *Target, username string, prompt Prompter, asked *askedSecret) ssh.KeyboardInteractiveChallenge {
+func keyboardHandler(tgt *Target, username string, prompt Prompter, asked *askedSecret, pWatch *keyWatch) ssh.KeyboardInteractiveChallenge {
 	return func(szUser string, szInstruction string, slQuestions []string, slEchos []bool) ([]string, error) {
 		if len(slQuestions) == 1 && !slEchos[0] && strings.Contains(strings.ToLower(slQuestions[0]), "pass") {
-			szPassword, errAsk := askPassword(tgt, username, prompt, asked, false)
+			szPassword, errAsk := askPassword(tgt, username, prompt, asked, false, pWatch.reason())
 			if errAsk != nil {
 				return nil, errAsk
 			}
@@ -75,7 +82,9 @@ func keyboardHandler(tgt *Target, username string, prompt Prompter, asked *asked
 }
 
 // keyLoader 는 개인 키를 읽는다. 암호가 걸려 있으면 저장된 암호 → 요청(최대 3번) 순으로 푼다 (protocols.md §2.2 1번).
-func keyLoader(tgt *Target, prompt Prompter, notice func(string)) func() ([]ssh.Signer, error) {
+// 읽지 못하면(형식 오류·암호 3번 틀림) 키 없이 다음 방법(비밀번호)으로 넘어간다 — 까닭은 비밀번호 창에 보인다 (D177).
+// 키 암호 창을 취소하면 접속을 멈춘다.
+func keyLoader(tgt *Target, prompt Prompter, notice func(string), pWatch *keyWatch) func() ([]ssh.Signer, error) {
 	return func() ([]ssh.Signer, error) {
 		signer, errParse := ParseKey(tgt.PrivateKey) // OpenSSH·PEM·PuTTY PPK 2·3 (D106)
 		if errParse == nil {
@@ -84,7 +93,8 @@ func keyLoader(tgt *Target, prompt Prompter, notice func(string)) func() ([]ssh.
 		var errMissing *ssh.PassphraseMissingError
 		if !errors.As(errParse, &errMissing) {
 			notice(i18n.T("be.ssh.keyParse", "error", errParse))
-			return nil, errParse
+			pWatch.unreadable(errParse)
+			return nil, nil
 		}
 		szPass := tgt.Passphrase
 		errLast := errParse
@@ -105,6 +115,7 @@ func keyLoader(tgt *Target, prompt Prompter, notice func(string)) func() ([]ssh.
 			szPass = ""
 		}
 		notice(i18n.T("be.ssh.keyParse", "error", errLast))
-		return nil, errLast
+		pWatch.unreadable(errLast)
+		return nil, nil
 	}
 }
diff --git a/cli-manager-cr/internal/sshconn/client.go b/cli-manager-cr/internal/sshconn/client.go
index 114d113..661db10 100644
--- a/cli-manager-cr/internal/sshconn/client.go
+++ b/cli-manager-cr/internal/sshconn/client.go
@@ -96,9 +96,11 @@ func Connect(tgt *Target, store HostKeyStore, prompt Prompter, notice func(strin
 	}
 
 	// 1차 시도: 키·에이전트·저장된 비밀번호·키보드-인터랙티브.
+	agentSigners := agentSignersFor()
+	pWatch := newKeyWatch(tgt, agentSigners != nil)
 	config := &ssh.ClientConfig{
 		User:            szUsername,
-		Auth:            authMethodsFor(tgt, szUsername, prompt, agentSignersFor(), asked, notice),
+		Auth:            authMethodsFor(tgt, szUsername, prompt, agentSigners, asked, notice, pWatch),
 		HostKeyCallback: hostKeyCallbackFor(tgt, store, prompt),
 		Timeout:         G_cdurConnectTimeout,
 	}
@@ -114,7 +116,7 @@ func Connect(tgt *Target, store HostKeyStore, prompt Prompter, notice func(strin
 	}
 	// 2차: 비밀번호 직접 입력. 실패할 때마다 연결을 새로 맺어 최대 4번 묻는다 (protocols.md §2.2 5번).
 	for iAttempt := 0; iAttempt < G_iPasswordMax; iAttempt++ {
-		szPassword, bSave, bOk := askPasswordFor(tgt, szUsername, prompt, asked, iAttempt > 0)
+		szPassword, bSave, bOk := askPasswordFor(tgt, szUsername, prompt, asked, iAttempt > 0, pWatch.reason())
 		if !bOk {
 			closeHops(hops)
 			return nil, errCancelled
@@ -155,9 +157,9 @@ func rememberWorking(tgt *Target, szUsername string, asked *askedSecret) {
 	}
 }
 
-// askPasswordFor 는 비밀번호 요청 창을 띄운다 (bFailed 면 실패 표시).
-func askPasswordFor(tgt *Target, username string, prompt Prompter, asked *askedSecret, bFailed bool) (string, bool, bool) {
-	szPassword, bSave, bOk := prompt.Password(tgt.Title, i18n.T("be.ssh.passwordPrompt", "user", username, "host", tgt.Host), username, bFailed)
+// askPasswordFor 는 비밀번호 요청 창을 띄운다 (bFailed 면 실패 표시, szReason 은 키에서 넘어온 까닭 — 창에 안내로, D177).
+func askPasswordFor(tgt *Target, username string, prompt Prompter, asked *askedSecret, bFailed bool, szReason string) (string, bool, bool) {
+	szPassword, bSave, bOk := prompt.Password(tgt.Title, i18n.T("be.ssh.passwordPrompt", "user", username, "host", tgt.Host), username, bFailed, szReason)
 	if !bOk {
 		return "", false, false
 	}
diff --git a/cli-manager-cr/internal/sshconn/keywatch.go b/cli-manager-cr/internal/sshconn/keywatch.go
new file mode 100644
index 0000000..1d5dc3b
--- /dev/null
+++ b/cli-manager-cr/internal/sshconn/keywatch.go
@@ -0,0 +1,179 @@
+package sshconn
+
+import (
+	"io"
+	"sync"
+
+	"dariterm/internal/i18n"
+
+	"golang.org/x/crypto/ssh"
+)
+
+// SSH 키 로그인이 안 돼 비밀번호로 넘어가는 까닭 (protocols.md §2.2 "키에서 비밀번호로 넘어갈 때", D177).
+//
+// x/crypto/ssh 는 키마다 먼저 서버에 "이 키를 받느냐"고 묻고(publickey 질의), 서버가 받는다고 답할 때만 서명한다.
+// 그래서 서명기를 감싸 서명이 불렸는지 보면 "서버가 키를 거부했다(= 서버에 공개 키가 등록되지 않았다)"를 알 수 있다.
+
+// 까닭의 종류.
+const (
+	g_cszKeyReasonRejected   = "rejected"   // 키를 보냈지만 서버가 받지 않음 — 공개 키 미등록
+	g_cszKeyReasonNotAllowed = "notAllowed" // 서버가 키 방식(publickey)을 받지 않음
+	g_cszKeyReasonMissing    = "missing"    // 키 로그인을 하려 했지만 쓸 키가 없음
+	g_cszKeyReasonUnreadable = "unreadable" // 개인 키를 읽지 못함
+	g_cszKeyReasonPartial    = "partial"    // 서버가 키를 받고도 비밀번호를 더 요구함
+)
+
+// keyWatch 는 한 접속에서 키 로그인이 어떻게 됐는지 기록한다.
+type keyWatch struct {
+	mtxData sync.Mutex
+	// bExpect 는 키 로그인을 하려던 접속인지다 (계정에 개인 키가 있거나 인증 방식이 key·agent).
+	bExpect bool
+	// bSource 는 꺼낼 키가 있었는지다 (계정의 개인 키, 또는 key·agent 방식일 때 에이전트).
+	bSource bool
+	// bTried 는 서버가 키 방식을 받아 키를 꺼냈는지, iOffered 는 꺼낸 키 수다.
+	bTried   bool
+	iOffered int
+	// szUnreadable 은 개인 키를 읽지 못한 까닭이다.
+	szUnreadable string
+	// bAccepted 는 서버가 키를 받아 서명을 요청했는지다.
+	bAccepted bool
+	bNoticed  bool
+}
+
+func newKeyWatch(tgt *Target, bAgent bool) *keyWatch {
+	bAgentUsed := bAgent && (tgt.AuthType == "key" || tgt.AuthType == "agent")
+	return &keyWatch{
+		bExpect: len(tgt.PrivateKey) > 0 || tgt.AuthType == "key" || bAgentUsed,
+		bSource: len(tgt.PrivateKey) > 0 || bAgentUsed,
+	}
+}
+
+// signers 는 키를 꺼내는 함수를 감싸 꺼낸 키 수를 세고, 서명기를 감싼다.
+func (pWatch *keyWatch) signers(fnLoad func() ([]ssh.Signer, error)) func() ([]ssh.Signer, error) {
+	return func() ([]ssh.Signer, error) {
+		slSigners, errLoad := fnLoad()
+		pWatch.mtxData.Lock()
+		pWatch.bTried = true
+		pWatch.iOffered += len(slSigners)
+		pWatch.mtxData.Unlock()
+		slWatched := make([]ssh.Signer, len(slSigners))
+		for iIdx, signer := range slSigners {
+			slWatched[iIdx] = pWatch.wrap(signer)
+		}
+		return slWatched, errLoad
+	}
+}
+
+// unreadable 은 개인 키를 읽지 못했음을 남긴다.
+func (pWatch *keyWatch) unreadable(errParse error) {
+	pWatch.mtxData.Lock()
+	defer pWatch.mtxData.Unlock()
+	pWatch.szUnreadable = errParse.Error()
+}
+
+func (pWatch *keyWatch) accepted() {
+	pWatch.mtxData.Lock()
+	defer pWatch.mtxData.Unlock()
+	pWatch.bAccepted = true
+}
+
+// kind 는 지금까지의 기록으로 본 까닭이다. 키 로그인을 하려던 접속이 아니면 빈 값.
+func (pWatch *keyWatch) kind() string {
+	if pWatch == nil {
+		return ""
+	}
+	pWatch.mtxData.Lock()
+	defer pWatch.mtxData.Unlock()
+	switch {
+	case !pWatch.bExpect:
+		return ""
+	case pWatch.bAccepted:
+		return g_cszKeyReasonPartial
+	case pWatch.szUnreadable != "" && pWatch.iOffered == 0:
+		return g_cszKeyReasonUnreadable
+	case !pWatch.bSource:
+		return g_cszKeyReasonMissing
+	case !pWatch.bTried:
+		return g_cszKeyReasonNotAllowed
+	case pWatch.iOffered == 0:
+		return g_cszKeyReasonMissing
+	default:
+		return g_cszKeyReasonRejected
+	}
+}
+
+// reason 은 비밀번호 창·터미널에 보일 안내 문구다. 키 로그인을 하려던 접속이 아니면 빈 값.
+func (pWatch *keyWatch) reason() string {
+	switch pWatch.kind() {
+	case g_cszKeyReasonRejected:
+		return i18n.T("be.ssh.keyRejected")
+	case g_cszKeyReasonNotAllowed:
+		return i18n.T("be.ssh.keyNotAllowed")
+	case g_cszKeyReasonMissing:
+		return i18n.T("be.ssh.keyMissing")
+	case g_cszKeyReasonUnreadable:
+		pWatch.mtxData.Lock()
+		szWhy := pWatch.szUnreadable
+		pWatch.mtxData.Unlock()
+		return i18n.T("be.ssh.keyUnreadable", "error", szWhy)
+	case g_cszKeyReasonPartial:
+		return i18n.T("be.ssh.keyPartial")
+	}
+	return ""
+}
+
+// noticeOnce 는 까닭을 터미널에 한 번만 보낸다 (저장된 비밀번호로 넘어가 창이 뜨지 않는 경우도 남도록).
+func (pWatch *keyWatch) noticeOnce(szTitle string, notice func(string)) string {
+	szReason := pWatch.reason()
+	if szReason == "" || notice == nil {
+		return szReason
+	}
+	pWatch.mtxData.Lock()
+	bFirst := !pWatch.bNoticed
+	pWatch.bNoticed = true
+	pWatch.mtxData.Unlock()
+	if bFirst {
+		notice(i18n.T("be.ssh.keyFallback", "name", szTitle, "reason", szReason))
+	}
+	return szReason
+}
+
+// wrap 은 서명을 감지하는 서명기다. x/crypto 가 쓰는 서명 방식 선택(MultiAlgorithmSigner·AlgorithmSigner)을 그대로 살린다 —
+// 잃으면 RSA 키가 SHA-1(ssh-rsa)로만 서명해 요즘 서버에서 거부된다.
+func (pWatch *keyWatch) wrap(signer ssh.Signer) ssh.Signer {
+	switch s := signer.(type) {
+	case ssh.MultiAlgorithmSigner:
+		return &watchedMultiSigner{watchedAlgorithmSigner{watchedSigner{s, pWatch}, s}, s}
+	case ssh.AlgorithmSigner:
+		return &watchedAlgorithmSigner{watchedSigner{s, pWatch}, s}
+	default:
+		return &watchedSigner{signer, pWatch}
+	}
+}
+
+type watchedSigner struct {
+	ssh.Signer
+	pWatch *keyWatch
+}
+
+func (pSigner *watchedSigner) Sign(rand io.Reader, bData []byte) (*ssh.Signature, error) {
+	pSigner.pWatch.accepted()
+	return pSigner.Signer.Sign(rand, bData)
+}
+
+type watchedAlgorithmSigner struct {
+	watchedSigner
+	algorithm ssh.AlgorithmSigner
+}
+
+func (pSigner *watchedAlgorithmSigner) SignWithAlgorithm(rand io.Reader, bData []byte, szAlgorithm string) (*ssh.Signature, error) {
+	pSigner.pWatch.accepted()
+	return pSigner.algorithm.SignWithAlgorithm(rand, bData, szAlgorithm)
+}
+
+type watchedMultiSigner struct {
+	watchedAlgorithmSigner
+	multi ssh.MultiAlgorithmSigner
+}
+
+func (pSigner *watchedMultiSigner) Algorithms() []string { return pSigner.multi.Algorithms() }
diff --git a/cli-manager-cr/internal/sshconn/keywatch_test.go b/cli-manager-cr/internal/sshconn/keywatch_test.go
new file mode 100644
index 0000000..988f75e
--- /dev/null
+++ b/cli-manager-cr/internal/sshconn/keywatch_test.go
@@ -0,0 +1,275 @@
+package sshconn
+
+import (
+	"bytes"
+	"crypto/ed25519"
+	"crypto/rand"
+	"crypto/rsa"
+	"encoding/pem"
+	"errors"
+	"net"
+	"strings"
+	"sync"
+	"testing"
+
+	"dariterm/internal/i18n"
+
+	"golang.org/x/crypto/ssh"
+	"golang.org/x/crypto/ssh/agent"
+)
+
+// SSH 키 로그인이 안 돼 비밀번호로 넘어갈 때 까닭을 비밀번호 창에 알린다 (D177, protocols.md §2.2).
+
+// keyServer 는 키·비밀번호 인증을 고를 수 있는 시험 서버다.
+type keyServer struct {
+	mtxData     sync.Mutex
+	allowed     []ssh.PublicKey // 받는 공개 키 (nil 이면 키 방식 자체를 받지 않음)
+	bNoKey      bool            // 키 방식을 아예 받지 않는다
+	bPartial    bool            // 키를 받고도 비밀번호를 더 요구한 뒤에 통과
+	slAlgos     []string        // 서명에 쓰인 방식
+	iKeyQueries int
+}
+
+func (pSrv *keyServer) start(t *testing.T) int {
+	t.Helper()
+	_, priv, _ := ed25519.GenerateKey(rand.Reader)
+	hostSigner, _ := ssh.NewSignerFromKey(priv)
+	passwordCb := func(c ssh.ConnMetadata, pw []byte) (*ssh.Permissions, error) {
+		if c.User() == g_szUser && string(pw) == g_szPass {
+			return nil, nil
+		}
+		return nil, errors.New("denied")
+	}
+	cfg := &ssh.ServerConfig{PasswordCallback: passwordCb}
+	if !pSrv.bNoKey {
+		cfg.PublicKeyCallback = func(c ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
+			pSrv.mtxData.Lock()
+			pSrv.iKeyQueries++
+			pSrv.mtxData.Unlock()
+			for _, allowed := range pSrv.allowed {
+				if bytes.Equal(allowed.Marshal(), key.Marshal()) {
+					if pSrv.bPartial {
+						return nil, &ssh.PartialSuccessError{Next: ssh.ServerAuthCallbacks{PasswordCallback: passwordCb}}
+					}
+					return nil, nil
+				}
+			}
+			return nil, errors.New("unknown key")
+		}
+	}
+	cfg.AddHostKey(hostSigner)
+	ln, errListen := net.Listen("tcp", "127.0.0.1:0")
+	if errListen != nil {
+		t.Fatal(errListen)
+	}
+	t.Cleanup(func() { _ = ln.Close() })
+	go func() {
+		for {
+			c, errAccept := ln.Accept()
+			if errAccept != nil {
+				return
+			}
+			go serveConn(c, cfg)
+		}
+	}()
+	return ln.Addr().(*net.TCPAddr).Port
+}
+
+// newEd25519 는 OpenSSH 형식 개인 키와 공개 키를 만든다.
+func newEd25519(t *testing.T) ([]byte, ssh.PublicKey) {
+	t.Helper()
+	_, priv, _ := ed25519.GenerateKey(rand.Reader)
+	block, errMarshal := ssh.MarshalPrivateKey(priv, "")
+	if errMarshal != nil {
+		t.Fatal(errMarshal)
+	}
+	signer, _ := ssh.NewSignerFromKey(priv)
+	return pem.EncodeToMemory(block), signer.PublicKey()
+}
+
+// connectKey 는 tgt 로 접속하고 받은 안내 줄과 비밀번호 창의 까닭들을 돌려준다.
+func connectKey(t *testing.T, tgt *Target) (*Conn, error, []string, *fakePrompt) {
+	t.Helper()
+	prev := g_fnAvailableAgents
+	g_fnAvailableAgents = func() []agent.ExtendedAgent { return nil } // 이 PC 의 에이전트를 쓰지 않는다
+	t.Cleanup(func() { g_fnAvailableAgents = prev })
+	var mtxNotice sync.Mutex
+	var slNotices []string
+	prompt := &fakePrompt{password: g_szPass, approve: true}
+	conn, errConnect := Connect(tgt, &memStore{m: map[string]string{}}, prompt, func(szLine string) {
+		mtxNotice.Lock()
+		defer mtxNotice.Unlock()
+		slNotices = append(slNotices, szLine)
+	})
+	if conn != nil {
+		t.Cleanup(func() { _ = conn.Close() })
+	}
+	return conn, errConnect, slNotices, prompt
+}
+
+func keyTarget(iPort int, bKey []byte, szAuth string) *Target {
+	return &Target{Title: "web-1", Host: "127.0.0.1", Port: iPort, Username: g_szUser, AuthType: szAuth, PrivateKey: bKey}
+}
+
+func onlyReason(t *testing.T, prompt *fakePrompt, szWant string) {
+	t.Helper()
+	if len(prompt.reasons) != 1 || prompt.reasons[0] != szWant {
+		t.Fatalf("비밀번호 창의 까닭 = %q, 기대 %q", prompt.reasons, szWant)
+	}
+}
+
+// 키를 보냈는데 서버가 받지 않음(공개 키 미등록) → 비밀번호 창에 "키 로그인 실패 + 제목 표시줄 우클릭으로 등록" 안내.
+func TestKeyRejectedReasonInPasswordDialog(t *testing.T) {
+	bKey, _ := newEd25519(t)
+	_, other := newEd25519(t)
+	pSrv := &keyServer{allowed: []ssh.PublicKey{other}}
+	_, errConnect, slNotices, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
+	if errConnect != nil {
+		t.Fatal(errConnect)
+	}
+	onlyReason(t, prompt, i18n.T("be.ssh.keyRejected"))
+	if !strings.Contains(prompt.reasons[0], "공개 키를 이 서버에 등록") || !strings.Contains(prompt.reasons[0], "제목 표시줄") {
+		t.Fatalf("등록 방법(제목 표시줄 우클릭)이 있어야 함: %s", prompt.reasons[0])
+	}
+	if pSrv.iKeyQueries == 0 {
+		t.Fatal("키를 서버에 보내지 않았음")
+	}
+	for _, szLine := range slNotices {
+		if strings.Contains(szLine, prompt.reasons[0]) {
+			t.Fatalf("창이 뜨면 터미널에는 같은 안내를 내지 않는다: %q", slNotices)
+		}
+	}
+}
+
+// 인증 방식이 password 라도 계정에 키가 있으면 키를 먼저 쓰므로 같은 안내가 나온다.
+func TestKeyRejectedWithPasswordAuthType(t *testing.T) {
+	bKey, _ := newEd25519(t)
+	pSrv := &keyServer{}
+	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "password"))
+	if errConnect != nil {
+		t.Fatal(errConnect)
+	}
+	onlyReason(t, prompt, i18n.T("be.ssh.keyRejected"))
+}
+
+// 서버가 키 방식을 받지 않음 → 등록 안내 없이 "이 서버는 키 로그인을 받지 않습니다".
+func TestKeyNotAllowedReason(t *testing.T) {
+	bKey, _ := newEd25519(t)
+	pSrv := &keyServer{bNoKey: true}
+	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
+	if errConnect != nil {
+		t.Fatal(errConnect)
+	}
+	onlyReason(t, prompt, i18n.T("be.ssh.keyNotAllowed"))
+}
+
+// 인증 방식이 key 인데 쓸 키가 없음(계정에 키 없음, 에이전트 없음).
+func TestKeyMissingReason(t *testing.T) {
+	pSrv := &keyServer{}
+	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), nil, "key"))
+	if errConnect != nil {
+		t.Fatal(errConnect)
+	}
+	onlyReason(t, prompt, i18n.T("be.ssh.keyMissing"))
+}
+
+// 개인 키를 읽지 못함 → 까닭에 읽지 못한 이유가 붙는다.
+func TestKeyUnreadableReason(t *testing.T) {
+	pSrv := &keyServer{}
+	_, errConnect, slNotices, prompt := connectKey(t, keyTarget(pSrv.start(t), []byte("not a key"), "key"))
+	if errConnect != nil {
+		t.Fatal(errConnect)
+	}
+	if len(prompt.reasons) != 1 || !strings.HasPrefix(prompt.reasons[0], strings.SplitN(i18n.T("be.ssh.keyUnreadable", "error", ""), ":", 2)[0]) {
+		t.Fatalf("까닭 = %q", prompt.reasons)
+	}
+	if len(slNotices) == 0 {
+		t.Fatal("키를 읽지 못한 안내(기존)가 터미널에 있어야 함")
+	}
+}
+
+// 키를 받고도 비밀번호를 더 요구하는 서버 → "키는 확인됐다"고 알린다(실패라고 하지 않는다).
+func TestKeyPartialReason(t *testing.T) {
+	bKey, pub := newEd25519(t)
+	pSrv := &keyServer{allowed: []ssh.PublicKey{pub}, bPartial: true}
+	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
+	if errConnect != nil {
+		t.Fatal(errConnect)
+	}
+	onlyReason(t, prompt, i18n.T("be.ssh.keyPartial"))
+}
+
+// 키를 받으면 비밀번호를 묻지 않는다.
+func TestKeyAcceptedNoQuestion(t *testing.T) {
+	bKey, pub := newEd25519(t)
+	pSrv := &keyServer{allowed: []ssh.PublicKey{pub}}
+	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
+	if errConnect != nil || prompt.asked != 0 {
+		t.Fatalf("키로 바로 들어가야 함: %v, 물은 횟수 %d", errConnect, prompt.asked)
+	}
+}
+
+// 키 로그인을 하려던 접속이 아니면(비밀번호 방식, 키 없음) 까닭이 없다.
+func TestPasswordOnlyHasNoReason(t *testing.T) {
+	pSrv := &keyServer{}
+	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), nil, "password"))
+	if errConnect != nil {
+		t.Fatal(errConnect)
+	}
+	onlyReason(t, prompt, "")
+}
+
+// 저장된 비밀번호로 넘어가면 창이 뜨지 않으므로 터미널에 한 줄 남긴다.
+func TestSavedPasswordFallbackNotice(t *testing.T) {
+	bKey, _ := newEd25519(t)
+	pSrv := &keyServer{}
+	tgt := keyTarget(pSrv.start(t), bKey, "key")
+	tgt.Password = g_szPass
+	_, errConnect, slNotices, prompt := connectKey(t, tgt)
+	if errConnect != nil || prompt.asked != 0 {
+		t.Fatalf("저장된 비밀번호로 들어가야 함: %v, 물은 횟수 %d", errConnect, prompt.asked)
+	}
+	szWant := i18n.T("be.ssh.keyFallback", "name", "web-1", "reason", i18n.T("be.ssh.keyRejected"))
+	iFound := 0
+	for _, szLine := range slNotices {
+		if szLine == szWant {
+			iFound++
+		}
+	}
+	if iFound != 1 {
+		t.Fatalf("터미널 안내가 한 번 있어야 함: %q", slNotices)
+	}
+}
+
+// 서명기를 감싸도 RSA 키가 SHA-2 로 서명한다 (감싸기가 서명 방식 선택을 지우면 ssh-rsa(SHA-1)로 떨어진다).
+func TestWatchedSignerKeepsRSASha2(t *testing.T) {
+	rsaKey, errGen := rsa.GenerateKey(rand.Reader, 2048)
+	if errGen != nil {
+		t.Fatal(errGen)
+	}
+	signer, _ := ssh.NewSignerFromKey(rsaKey)
+	pWatch := &keyWatch{bExpect: true}
+	watched := pWatch.wrap(signer)
+	multi, bMulti := watched.(ssh.MultiAlgorithmSigner)
+	if _, bOrigMulti := signer.(ssh.MultiAlgorithmSigner); bOrigMulti && !bMulti {
+		t.Fatal("MultiAlgorithmSigner 를 잃음")
+	}
+	alg, bAlg := watched.(ssh.AlgorithmSigner)
+	if !bAlg {
+		t.Fatal("AlgorithmSigner 를 잃음")
+	}
+	if bMulti && len(multi.Algorithms()) == 0 {
+		t.Fatal("서명 방식 목록이 비었음")
+	}
+	sig, errSign := alg.SignWithAlgorithm(rand.Reader, []byte("data"), ssh.KeyAlgoRSASHA256)
+	if errSign != nil || sig.Format != ssh.KeyAlgoRSASHA256 || !pWatch.bAccepted {
+		t.Fatalf("SHA-256 서명: %v %v, 감지 %v", sig, errSign, pWatch.bAccepted)
+	}
+	// 실제 서버에 RSA 키로 들어간다.
+	block, _ := ssh.MarshalPrivateKey(rsaKey, "")
+	pSrv := &keyServer{allowed: []ssh.PublicKey{signer.PublicKey()}}
+	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), pem.EncodeToMemory(block), "key"))
+	if errConnect != nil || prompt.asked != 0 {
+		t.Fatalf("RSA 키로 바로 들어가야 함: %v, 물은 횟수 %d", errConnect, prompt.asked)
+	}
+}
diff --git a/cli-manager-cr/internal/sshconn/sshconn_test.go b/cli-manager-cr/internal/sshconn/sshconn_test.go
index 890118f..59d9bb3 100644
--- a/cli-manager-cr/internal/sshconn/sshconn_test.go
+++ b/cli-manager-cr/internal/sshconn/sshconn_test.go
@@ -128,13 +128,15 @@ type fakePrompt struct {
 	password string
 	approve  bool
 	asked    int
+	reasons  []string // 비밀번호 창마다 받은 까닭 (D177)
 }
 
 func (p *fakePrompt) HostKey(string, string, string, string, bool, string) bool { return p.approve }
-func (p *fakePrompt) Password(string, string, string, bool) (string, bool, bool) {
+func (p *fakePrompt) Password(_ string, _ string, _ string, _ bool, szReason string) (string, bool, bool) {
 	p.mtxData.Lock()
 	defer p.mtxData.Unlock()
 	p.asked++
+	p.reasons = append(p.reasons, szReason)
 	return p.password, true, true
 }
 func (p *fakePrompt) Passphrase(string) (string, bool) { return "", false }
diff --git a/cli-manager-cr/internal/sshconn/types.go b/cli-manager-cr/internal/sshconn/types.go
index 10438eb..7389557 100644
--- a/cli-manager-cr/internal/sshconn/types.go
+++ b/cli-manager-cr/internal/sshconn/types.go
@@ -17,7 +17,8 @@ type Prompter interface {
 	// HostKey 는 호스트 키를 신뢰할지 묻는다.
 	HostKey(szSessionTitle string, szHostPort string, szKeyType string, szFingerprint string, bChanged bool, szOldFingerprint string) bool
 	// Password 는 비밀번호를 묻는다. 응답은 {password, save}.
-	Password(szSessionTitle string, szPrompt string, szUsername string, bFailed bool) (szPassword string, bSave bool, bOk bool)
+	// szReason 은 SSH 키 로그인이 안 돼 비밀번호로 넘어온 까닭이다 — 창에 안내로 보인다(없으면 빈 값, D177).
+	Password(szSessionTitle string, szPrompt string, szUsername string, bFailed bool, szReason string) (szPassword string, bSave bool, bOk bool)
 	// Passphrase 는 개인 키 암호를 묻는다.
 	Passphrase(szSessionTitle string) (string, bool)
 	// Username 은 사용자 이름을 묻는다.
diff --git a/cli-manager-cr/locales/de.json b/cli-manager-cr/locales/de.json
index e06f9f0..72ca4b7 100644
--- a/cli-manager-cr/locales/de.json
+++ b/cli-manager-cr/locales/de.json
@@ -825,7 +825,13 @@
   "be.jump.title": "{alias} Jump-Server",
   "be.jump.notFound": "Jump-Server nicht gefunden",
   "be.ssh.pwSaved": "Passwort verschlüsselt gespeichert",
-  "be.ssh.pwNotSavedKey": "Dieser Server verwendet das SSH-Schlüsselkonto „{name}“. Das Passwort wurde nicht gespeichert, um das gemeinsame Konto zu schützen — mit Rechtsklick > Öffentlichen Schlüssel auf diesem Server hinzufügen… wird künftig nicht mehr gefragt",
+  "be.ssh.pwNotSavedKey": "Dieser Server verwendet das SSH-Schlüsselkonto „{name}“. Das Passwort wurde nicht gespeichert, um das gemeinsame Konto zu schützen — Rechtsklick auf die Titelleiste oben in diesem SSH-Bereich > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“, dann wird künftig nicht mehr gefragt",
+  "be.ssh.keyRejected": "Die Anmeldung mit SSH-Schlüssel ist fehlgeschlagen, daher Anmeldung mit Passwort. Der Server hat diesen Schlüssel nicht angenommen — der öffentliche Schlüssel scheint auf dem Server nicht eingetragen zu sein. Klicken Sie nach der Anmeldung mit der rechten Maustaste auf die Titelleiste oben im SSH-Bereich > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“, dann wird künftig der Schlüssel verwendet.",
+  "be.ssh.keyNotAllowed": "Anmeldung mit SSH-Schlüssel nicht möglich, daher Anmeldung mit Passwort. Dieser Server akzeptiert keine Schlüssel-Anmeldung (publickey).",
+  "be.ssh.keyMissing": "Anmeldung mit SSH-Schlüssel nicht möglich, daher Anmeldung mit Passwort. Es ist kein Schlüssel vorhanden — wählen Sie unter Server bearbeiten > Anmeldung eine Schlüsseldatei oder ein Schlüsselkonto.",
+  "be.ssh.keyUnreadable": "Anmeldung mit SSH-Schlüssel nicht möglich, daher Anmeldung mit Passwort. Der private Schlüssel konnte nicht gelesen werden: {error}",
+  "be.ssh.keyPartial": "Der SSH-Schlüssel wurde akzeptiert. Dieser Server verlangt Schlüssel und Passwort, daher wird zusätzlich das Passwort abgefragt.",
+  "be.ssh.keyFallback": "{name}: {reason}",
   "be.ssh.pwSavedOwn": "Gemeinsames Konto „{name}“ unverändert gelassen und ein verschlüsseltes Passwort nur für diesen Server gespeichert",
   "be.ssh.pwOwnName": "{alias} Passwort",
   "be.cred.keyRepaired": "{count} SSH-Schlüsselkonto/-konten wiederhergestellt, die in Passwortkonten umgewandelt worden waren: {names}. Umbenennen unter Einstellungen > Sicherheit mit [Umbenennen]",
@@ -1102,7 +1108,7 @@
   "key.created": "SSH-Schlüssel erstellt: {name}",
   "key.showPublic": "Öffentlicher Schlüssel",
   "key.publicTitle": "Öffentlicher Schlüssel — {name}",
-  "key.publicHelp": "Fügen Sie diese Zeile auf einem Server zu ~/.ssh/authorized_keys hinzu, um sich mit diesem Schlüssel anzumelden. Oder klicken Sie mit der rechten Maustaste in einen offenen SSH-Bereich und wählen Sie „Öffentlichen Schlüssel auf diesem Server hinzufügen“.",
+  "key.publicHelp": "Fügen Sie diese Zeile auf einem Server zu ~/.ssh/authorized_keys hinzu, um sich mit diesem Schlüssel anzumelden. Oder klicken Sie mit der rechten Maustaste auf die Titelleiste oben in einem offenen SSH-Bereich > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“.",
   "key.fingerprint": "Fingerabdruck",
   "key.copied": "Öffentlicher Schlüssel kopiert",
   "key.installMenu": "Öffentlichen Schlüssel auf diesem Server hinzufügen…",
diff --git a/cli-manager-cr/locales/en.json b/cli-manager-cr/locales/en.json
index 7ca0256..03b63e2 100644
--- a/cli-manager-cr/locales/en.json
+++ b/cli-manager-cr/locales/en.json
@@ -825,7 +825,13 @@
   "be.jump.title": "{alias} jump server",
   "be.jump.notFound": "Jump server not found",
   "be.ssh.pwSaved": "Password saved encrypted",
-  "be.ssh.pwNotSavedKey": "This server uses the SSH key account \"{name}\". The password was not saved, to keep the shared account — use right-click > Add public key to this server… so it will not ask next time",
+  "be.ssh.pwNotSavedKey": "This server uses the SSH key account \"{name}\". The password was not saved, to keep the shared account — right-click the title bar at the top of this SSH pane > \"Add public key to this server…\" to register the key, and it will not ask next time",
+  "be.ssh.keyRejected": "SSH key sign-in failed, so signing in with a password. The server did not accept this key — its public key does not seem to be registered on the server. After signing in, right-click the title bar at the top of the SSH pane > \"Add public key to this server…\" to register it, and the key will be used next time.",
+  "be.ssh.keyNotAllowed": "SSH key sign-in is not possible, so signing in with a password. This server does not accept key sign-in (publickey).",
+  "be.ssh.keyMissing": "SSH key sign-in is not possible, so signing in with a password. There is no key to use — choose a key file or key account in Edit server > Login.",
+  "be.ssh.keyUnreadable": "SSH key sign-in is not possible, so signing in with a password. The private key could not be read: {error}",
+  "be.ssh.keyPartial": "The SSH key was accepted. This server requires both a key and a password, so it asks for the password as well.",
+  "be.ssh.keyFallback": "{name}: {reason}",
   "be.ssh.pwSavedOwn": "Kept the shared account \"{name}\" and saved an encrypted password for this server only",
   "be.ssh.pwOwnName": "{alias} password",
   "be.cred.keyRepaired": "Restored {count} SSH key account(s) that had been changed into password accounts: {names}. You can rename them with [Rename] in Settings > Security",
@@ -1102,7 +1108,7 @@
   "key.created": "SSH key created: {name}",
   "key.showPublic": "Public key",
   "key.publicTitle": "Public key — {name}",
-  "key.publicHelp": "Add this line to ~/.ssh/authorized_keys on a server to sign in with this key. You can also right-click an open SSH pane and choose \"Add public key to this server\".",
+  "key.publicHelp": "Add this line to ~/.ssh/authorized_keys on a server to sign in with this key. You can also right-click the title bar at the top of an open SSH pane > \"Add public key to this server…\".",
   "key.fingerprint": "Fingerprint",
   "key.copied": "Public key copied",
   "key.installMenu": "Add public key to this server…",
diff --git a/cli-manager-cr/locales/es.json b/cli-manager-cr/locales/es.json
index 8438e8f..472af45 100644
--- a/cli-manager-cr/locales/es.json
+++ b/cli-manager-cr/locales/es.json
@@ -825,7 +825,13 @@
   "be.jump.title": "Servidor de salto de {alias}",
   "be.jump.notFound": "No se encontró el servidor de salto",
   "be.ssh.pwSaved": "Contraseña guardada cifrada",
-  "be.ssh.pwNotSavedKey": "Este servidor usa la cuenta de clave SSH «{name}». No se guardó la contraseña para conservar la cuenta compartida — use clic derecho > Añadir clave pública a este servidor… para que no se vuelva a pedir",
+  "be.ssh.pwNotSavedKey": "Este servidor usa la cuenta de clave SSH «{name}». No se guardó la contraseña para conservar la cuenta compartida — haga clic derecho en la barra de título en la parte superior de este panel SSH > «Añadir clave pública a este servidor…» para que no se vuelva a pedir",
+  "be.ssh.keyRejected": "El inicio de sesión con clave SSH falló, así que se inicia sesión con contraseña. El servidor no aceptó esta clave — su clave pública no parece estar registrada en el servidor. Tras iniciar sesión, haga clic derecho en la barra de título en la parte superior del panel SSH > «Añadir clave pública a este servidor…» para registrarla y la próxima vez se usará la clave.",
+  "be.ssh.keyNotAllowed": "No se puede iniciar sesión con clave SSH, así que se inicia sesión con contraseña. Este servidor no acepta el inicio de sesión con clave (publickey).",
+  "be.ssh.keyMissing": "No se puede iniciar sesión con clave SSH, así que se inicia sesión con contraseña. No hay ninguna clave que usar — elija un archivo de clave o una cuenta de clave en Editar servidor > Inicio de sesión.",
+  "be.ssh.keyUnreadable": "No se puede iniciar sesión con clave SSH, así que se inicia sesión con contraseña. No se pudo leer la clave privada: {error}",
+  "be.ssh.keyPartial": "La clave SSH fue aceptada. Este servidor exige clave y contraseña, por eso pide también la contraseña.",
+  "be.ssh.keyFallback": "{name}: {reason}",
   "be.ssh.pwSavedOwn": "Se mantuvo la cuenta compartida «{name}» y se guardó cifrada una contraseña solo para este servidor",
   "be.ssh.pwOwnName": "Contraseña de {alias}",
   "be.cred.keyRepaired": "Se restauraron {count} cuenta(s) de clave SSH convertidas por error en cuentas de contraseña: {names}. Puede renombrarlas con [Renombrar] en Configuración > Seguridad",
@@ -1102,7 +1108,7 @@
   "key.created": "Clave SSH creada: {name}",
   "key.showPublic": "Clave pública",
   "key.publicTitle": "Clave pública — {name}",
-  "key.publicHelp": "Añada esta línea a ~/.ssh/authorized_keys en un servidor para iniciar sesión con esta clave. También puede hacer clic derecho en un panel SSH abierto y elegir «Añadir clave pública a este servidor».",
+  "key.publicHelp": "Añada esta línea a ~/.ssh/authorized_keys en un servidor para iniciar sesión con esta clave. También puede hacer clic derecho en la barra de título en la parte superior de un panel SSH abierto > «Añadir clave pública a este servidor…».",
   "key.fingerprint": "Huella",
   "key.copied": "Clave pública copiada",
   "key.installMenu": "Añadir clave pública a este servidor…",
diff --git a/cli-manager-cr/locales/fr.json b/cli-manager-cr/locales/fr.json
index 0d6f661..60bb6d7 100644
--- a/cli-manager-cr/locales/fr.json
+++ b/cli-manager-cr/locales/fr.json
@@ -825,7 +825,13 @@
   "be.jump.title": "Serveur de rebond de {alias}",
   "be.jump.notFound": "Serveur de rebond introuvable",
   "be.ssh.pwSaved": "Mot de passe enregistré chiffré",
-  "be.ssh.pwNotSavedKey": "Ce serveur utilise le compte de clé SSH « {name} ». Le mot de passe n'a pas été enregistré afin de préserver le compte partagé — clic droit > Ajouter la clé publique à ce serveur… pour ne plus être sollicité",
+  "be.ssh.pwNotSavedKey": "Ce serveur utilise le compte de clé SSH « {name} ». Le mot de passe n’a pas été enregistré afin de préserver le compte partagé — clic droit sur la barre de titre en haut de ce volet SSH > « Ajouter la clé publique à ce serveur… » pour ne plus être sollicité",
+  "be.ssh.keyRejected": "La connexion par clé SSH a échoué, connexion par mot de passe. Le serveur n’a pas accepté cette clé — sa clé publique ne semble pas enregistrée sur le serveur. Après la connexion, faites un clic droit sur la barre de titre en haut du volet SSH > « Ajouter la clé publique à ce serveur… » pour l’enregistrer ; la clé sera utilisée la prochaine fois.",
+  "be.ssh.keyNotAllowed": "Connexion par clé SSH impossible, connexion par mot de passe. Ce serveur n’accepte pas la connexion par clé (publickey).",
+  "be.ssh.keyMissing": "Connexion par clé SSH impossible, connexion par mot de passe. Aucune clé à utiliser — choisissez un fichier de clé ou un compte de clé dans Modifier le serveur > Connexion.",
+  "be.ssh.keyUnreadable": "Connexion par clé SSH impossible, connexion par mot de passe. Impossible de lire la clé privée : {error}",
+  "be.ssh.keyPartial": "La clé SSH a été acceptée. Ce serveur exige à la fois une clé et un mot de passe, il demande donc aussi le mot de passe.",
+  "be.ssh.keyFallback": "{name} : {reason}",
   "be.ssh.pwSavedOwn": "Compte partagé « {name} » conservé ; mot de passe chiffré enregistré pour ce serveur uniquement",
   "be.ssh.pwOwnName": "Mot de passe {alias}",
   "be.cred.keyRepaired": "{count} compte(s) de clé SSH transformé(s) par erreur en compte(s) de mot de passe restauré(s) : {names}. Renommez-les avec [Renommer] dans Paramètres > Sécurité",
@@ -1102,7 +1108,7 @@
   "key.created": "Clé SSH créée : {name}",
   "key.showPublic": "Clé publique",
   "key.publicTitle": "Clé publique — {name}",
-  "key.publicHelp": "Ajoutez cette ligne à ~/.ssh/authorized_keys sur un serveur pour vous connecter avec cette clé. Vous pouvez aussi faire un clic droit dans un volet SSH ouvert et choisir « Ajouter la clé publique à ce serveur ».",
+  "key.publicHelp": "Ajoutez cette ligne à ~/.ssh/authorized_keys sur un serveur pour vous connecter avec cette clé. Vous pouvez aussi faire un clic droit sur la barre de titre en haut d’un volet SSH ouvert > « Ajouter la clé publique à ce serveur… ».",
   "key.fingerprint": "Empreinte",
   "key.copied": "Clé publique copiée",
   "key.installMenu": "Ajouter la clé publique à ce serveur…",
diff --git a/cli-manager-cr/locales/help/en.md b/cli-manager-cr/locales/help/en.md
index 32084fe..0cd31df 100644
--- a/cli-manager-cr/locales/help/en.md
+++ b/cli-manager-cr/locales/help/en.md
@@ -63,7 +63,8 @@ Drag servers to move them between folders, or select several with Ctrl/Shift to
 - When asked for a password, check **"Encrypt and save, log in automatically next time"** to store it in the vault.
 - Key files can be OpenSSH format or PuTTY PPK (v2 and v3). Encrypted keys ask for the passphrase.
 - In Edit server > Sign-in, the file you pick with [Choose key file] is shown next to the button as **"Saved key file: id_ed25519"**, so you can see which key you chose when you open it again. For servers saved before this, DariTerm looks in your `.ssh` folder for the file with the same key, shows its name and remembers it when you save (while the vault is unlocked). With "Use saved account", picking a key account shows the name recorded on other servers that use it. If the name is unknown, follow the hint below it and pick the same file once under "Save for this server only". The key itself is stored encrypted in the vault, not read from the file, so moving or deleting the file does not affect connecting.
-- If a server that uses an SSH key account or a shared account asks for a password, the shared account is not changed. For a key account the password is not saved — add the key with right-click > **Add public key to this server…**. For a shared password account, a separate account is created for that server.
+- If a server that uses an SSH key account or a shared account asks for a password, the shared account is not changed. For a key account the password is not saved — add the key by **right-clicking the title bar** at the top of the SSH pane > **Add public key to this server…**. For a shared password account, a separate account is created for that server.
+- **When key sign-in does not work**, the password dialog shows why at the top. "The server did not accept this key" usually means the public key is not registered on the server — after signing in, right-click the title bar > **Add public key to this server…**. Other reasons: "This server does not accept key sign-in", "There is no key to use", "The private key could not be read", and for servers that need both, "The SSH key was accepted".
 - **SSH agent**: logs in with the keys loaded in the Windows OpenSSH agent or PuTTY's Pageant.
 - While the app is locked, no password or host-key windows are shown. If a reconnect needs something it does not have, it waits until you unlock and then continues.
 
@@ -161,7 +162,7 @@ Turn on Server editor > Advanced > **SSH agent forwarding** to use the keys in t
 How to switch a server from password to key sign-in.
 
 1. **Settings > Security > Saved accounts** > [Create SSH key]: enter a name, the type (Ed25519 recommended, RSA 4096 for older servers) and an optional passphrase, then [Create]. The key is stored encrypted in the vault.
-2. In a pane signed in to the server with a password, right-click > **Add public key to this server…**, pick the key and click [Add]. One line is added to `~/.ssh/authorized_keys` on the server (nothing changes if it is already there).
+2. In an SSH pane signed in to the server with a password, **right-click the title bar** at the top of the pane > **Add public key to this server…**, pick the key and click [Add]. One line is added to `~/.ssh/authorized_keys` on the server (nothing changes if it is already there).
 3. Leave "Sign in to this server with this key from next time" on to switch the server settings to key sign-in as well.
 
 - [Public key] on a key account shows the public key line and fingerprint to copy (for other servers, GitHub and so on).
diff --git a/cli-manager-cr/locales/help/ko.md b/cli-manager-cr/locales/help/ko.md
index cb982f2..1f47dbb 100644
--- a/cli-manager-cr/locales/help/ko.md
+++ b/cli-manager-cr/locales/help/ko.md
@@ -63,7 +63,8 @@ DariTerm 은 한 번에 하나만 실행됩니다. 이미 떠 있을 때 다시
 - 비밀번호를 물을 때 **"암호화해 저장하고 다음부터 자동 로그인"** 을 체크하면 보관함에 저장합니다.
 - 키 파일은 OpenSSH 형식과 PuTTY 의 PPK(v2·v3)를 읽습니다. 암호가 걸린 키는 키 암호를 묻습니다.
 - 서버 편집 > 로그인에서 [키 파일 선택]으로 고른 파일은 그 이름이 버튼 옆에 **"저장된 키 파일: id_ed25519"** 처럼 남아, 다음에 열어도 어떤 키를 골랐는지 볼 수 있습니다. 이 기능 전에 저장한 서버는 `.ssh` 폴더에서 같은 키가 든 파일을 찾아 이름을 보여 주고, 저장하면 기억합니다(보관함이 열려 있을 때). "저장된 계정 사용"으로 키 계정을 고르면 그 계정을 쓰는 다른 서버에 기록된 이름이 보입니다. 이름을 모를 때는 그 아래 안내대로 한 번 "이 서버에만 저장"에서 같은 파일을 고르면 됩니다. 키 내용은 파일이 아니라 보관함에 암호화되어 있으니 파일을 옮기거나 지워도 접속에는 영향이 없습니다.
-- SSH 키 계정이나 여러 서버가 함께 쓰는 공통 계정을 쓰는 서버에서 비밀번호를 물으면, 공통 계정은 바뀌지 않습니다. 키 계정이면 비밀번호를 저장하지 않으니 우클릭 > **공개 키를 이 서버에 등록…** 으로 키를 등록하세요. 공통 비밀번호 계정이면 그 서버 전용 계정이 따로 생깁니다.
+- SSH 키 계정이나 여러 서버가 함께 쓰는 공통 계정을 쓰는 서버에서 비밀번호를 물으면, 공통 계정은 바뀌지 않습니다. 키 계정이면 비밀번호를 저장하지 않으니 SSH 창 맨 위의 **제목 표시줄을 우클릭** > **공개 키를 이 서버에 등록…** 으로 키를 등록하세요. 공통 비밀번호 계정이면 그 서버 전용 계정이 따로 생깁니다.
+- **키 로그인이 안 되면** 비밀번호 창 위쪽에 까닭이 나옵니다. "서버가 이 키를 받지 않았습니다"는 서버에 공개 키가 등록되지 않은 경우가 대부분이니, 로그인한 뒤 제목 표시줄 우클릭 > **공개 키를 이 서버에 등록…** 으로 등록하세요. 그 밖에 "이 서버는 키 로그인을 받지 않습니다", "쓸 키가 없습니다", "개인 키를 읽지 못했습니다", 키와 비밀번호를 함께 쓰는 서버면 "SSH 키는 확인됐습니다"가 나옵니다.
 - **SSH 에이전트**: Windows OpenSSH 에이전트와 PuTTY 의 Pageant 에 올라간 키로 로그인합니다.
 - 앱이 잠긴 동안에는 비밀번호·키 확인 창을 띄우지 않습니다. 재연결에 필요한 값이 없으면 잠금을 풀 때까지 기다렸다가 이어서 연결합니다.
 
@@ -161,7 +162,7 @@ DariTerm 은 한 번에 하나만 실행됩니다. 이미 떠 있을 때 다시
 비밀번호 대신 키로 로그인하게 바꾸는 순서입니다.
 
 1. **설정 > 보안 > 저장된 계정**의 [SSH 키 만들기]: 이름, 종류(Ed25519 권장, 오래된 서버는 RSA 4096), 키 암호(선택)를 넣고 [만들기]. 키는 보관함에 암호화되어 저장됩니다.
-2. 비밀번호로 서버에 접속한 창에서 우클릭 > **공개 키를 이 서버에 등록…** → 키를 고르고 [등록]. 서버의 `~/.ssh/authorized_keys` 에 한 줄이 들어갑니다(이미 있으면 그대로).
+2. 비밀번호로 서버에 접속한 SSH 창 맨 위의 **제목 표시줄을 우클릭** > **공개 키를 이 서버에 등록…** → 키를 고르고 [등록]. 서버의 `~/.ssh/authorized_keys` 에 한 줄이 들어갑니다(이미 있으면 그대로).
 3. "다음 접속부터 이 서버에 이 키로 로그인"을 켜 두면 서버 설정도 키 로그인으로 바뀝니다.
 
 - 키 계정 줄의 [공개 키]로 공개 키 한 줄과 지문을 보고 복사할 수 있습니다(다른 서버·GitHub 등에 붙여 넣기).
diff --git a/cli-manager-cr/locales/ja.json b/cli-manager-cr/locales/ja.json
index 2756625..1fa30c1 100644
--- a/cli-manager-cr/locales/ja.json
+++ b/cli-manager-cr/locales/ja.json
@@ -825,7 +825,13 @@
   "be.jump.title": "{alias} の踏み台サーバー",
   "be.jump.notFound": "踏み台サーバーが見つかりません",
   "be.ssh.pwSaved": "パスワードを暗号化して保存しました",
-  "be.ssh.pwNotSavedKey": "このサーバーは SSH キーアカウント「{name}」を使います。共通アカウントを守るため、パスワードは保存しませんでした — 右クリック > 公開キーをこのサーバーに登録… でキーを登録すると次から聞かれません",
+  "be.ssh.pwNotSavedKey": "このサーバーは SSH キーアカウント「{name}」を使います。共通アカウントを守るため、パスワードは保存しませんでした — この SSH ペイン上部のタイトルバーを右クリック >「公開キーをこのサーバーに登録…」でキーを登録すると次から聞かれません",
+  "be.ssh.keyRejected": "SSH キーでのログインに失敗したため、パスワードでログインします。サーバーがこのキーを受け付けませんでした — このサーバーに公開キーが登録されていないようです。ログイン後、SSH ペイン上部のタイトルバーを右クリック >「公開キーをこのサーバーに登録…」で登録すると、次からキーでログインします。",
+  "be.ssh.keyNotAllowed": "SSH キーでログインできないため、パスワードでログインします。このサーバーはキーでのログイン(publickey)を受け付けません。",
+  "be.ssh.keyMissing": "SSH キーでログインできないため、パスワードでログインします。使えるキーがありません — サーバーの編集 > ログインでキーファイルかキーアカウントを選んでください。",
+  "be.ssh.keyUnreadable": "SSH キーでログインできないため、パスワードでログインします。秘密キーを読み込めませんでした: {error}",
+  "be.ssh.keyPartial": "SSH キーは確認されました。このサーバーはキーとパスワードの両方を求めるため、パスワードも聞かれます。",
+  "be.ssh.keyFallback": "{name}: {reason}",
   "be.ssh.pwSavedOwn": "共通アカウント「{name}」はそのままにし、このサーバー専用のパスワードを暗号化して保存しました",
   "be.ssh.pwOwnName": "{alias} パスワード",
   "be.cred.keyRepaired": "パスワードアカウントに誤って変わった SSH キーアカウント {count} 件を元に戻しました: {names}。設定 > セキュリティの [名前] で名前を変えられます",
@@ -1102,7 +1108,7 @@
   "key.created": "SSH キーを作成しました: {name}",
   "key.showPublic": "公開キー",
   "key.publicTitle": "公開キー — {name}",
-  "key.publicHelp": "この 1 行をサーバーの ~/.ssh/authorized_keys に追加すると、このキーで接続できます。開いている SSH ペインの右クリックメニュー「公開キーをこのサーバーに登録」でも追加できます。",
+  "key.publicHelp": "この 1 行をサーバーの ~/.ssh/authorized_keys に追加すると、このキーで接続できます。開いている SSH ペイン上部のタイトルバーを右クリック >「公開キーをこのサーバーに登録…」でも追加できます。",
   "key.fingerprint": "フィンガープリント",
   "key.copied": "公開キーをコピーしました",
   "key.installMenu": "公開キーをこのサーバーに登録…",
diff --git a/cli-manager-cr/locales/ko.json b/cli-manager-cr/locales/ko.json
index 746a17e..0f59f9a 100644
--- a/cli-manager-cr/locales/ko.json
+++ b/cli-manager-cr/locales/ko.json
@@ -825,7 +825,13 @@
   "be.jump.title": "{alias} 경유 서버",
   "be.jump.notFound": "경유 서버를 찾을 수 없습니다",
   "be.ssh.pwSaved": "비밀번호를 암호화해 저장했습니다",
-  "be.ssh.pwNotSavedKey": "이 서버는 SSH 키 계정 \"{name}\"을(를) 씁니다. 공통 계정을 지키려고 비밀번호는 저장하지 않았습니다 — 우클릭 > 공개 키를 이 서버에 등록… 으로 키를 등록하면 다음부터 묻지 않습니다",
+  "be.ssh.pwNotSavedKey": "이 서버는 SSH 키 계정 \"{name}\"을(를) 씁니다. 공통 계정을 지키려고 비밀번호는 저장하지 않았습니다 — 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > \"공개 키를 이 서버에 등록…\" 으로 키를 등록하면 다음부터 묻지 않습니다",
+  "be.ssh.keyRejected": "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키를 받지 않았습니다 — 서버에 이 공개 키가 등록되어 있지 않은 것 같습니다. 로그인한 뒤 SSH 창 맨 위의 제목 표시줄을 우클릭 > \"공개 키를 이 서버에 등록…\" 으로 등록하면 다음부터 키로 로그인합니다.",
+  "be.ssh.keyNotAllowed": "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 이 서버는 키 로그인(publickey)을 받지 않습니다.",
+  "be.ssh.keyMissing": "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 쓸 키가 없습니다 — 서버 편집 > 로그인에서 키 파일이나 키 계정을 고르세요.",
+  "be.ssh.keyUnreadable": "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 개인 키를 읽지 못했습니다: {error}",
+  "be.ssh.keyPartial": "SSH 키는 확인됐습니다. 이 서버는 키와 비밀번호를 함께 요구해 비밀번호를 한 번 더 묻습니다.",
+  "be.ssh.keyFallback": "{name}: {reason}",
   "be.ssh.pwSavedOwn": "공통 계정 \"{name}\"은(는) 그대로 두고, 이 서버 전용 비밀번호를 암호화해 저장했습니다",
   "be.ssh.pwOwnName": "{alias} 비밀번호",
   "be.cred.keyRepaired": "비밀번호 계정으로 잘못 바뀐 SSH 키 계정 {count}개를 되돌렸습니다: {names}. 설정 > 보안에서 [이름]으로 이름을 바꿀 수 있습니다",
@@ -1102,7 +1108,7 @@
   "key.created": "SSH 키를 만들었습니다: {name}",
   "key.showPublic": "공개 키",
   "key.publicTitle": "공개 키 — {name}",
-  "key.publicHelp": "이 한 줄을 서버의 ~/.ssh/authorized_keys 에 넣으면 이 키로 접속할 수 있습니다. 열린 SSH 창의 우클릭 메뉴 \"공개 키를 이 서버에 등록\"으로 바로 넣을 수도 있습니다.",
+  "key.publicHelp": "이 한 줄을 서버의 ~/.ssh/authorized_keys 에 넣으면 이 키로 접속할 수 있습니다. 열린 SSH 창 맨 위의 제목 표시줄을 우클릭 > \"공개 키를 이 서버에 등록…\" 으로 바로 넣을 수도 있습니다.",
   "key.fingerprint": "지문",
   "key.copied": "공개 키를 복사했습니다",
   "key.installMenu": "공개 키를 이 서버에 등록…",
diff --git a/cli-manager-cr/locales/pt.json b/cli-manager-cr/locales/pt.json
index bf4eb75..57d490f 100644
--- a/cli-manager-cr/locales/pt.json
+++ b/cli-manager-cr/locales/pt.json
@@ -825,7 +825,13 @@
   "be.jump.title": "Servidor de salto de {alias}",
   "be.jump.notFound": "Servidor de salto não encontrado",
   "be.ssh.pwSaved": "Senha salva criptografada",
-  "be.ssh.pwNotSavedKey": "Este servidor usa a conta de chave SSH \"{name}\". A senha não foi salva para preservar a conta compartilhada — use clique direito > Adicionar chave pública a este servidor… para não ser perguntado novamente",
+  "be.ssh.pwNotSavedKey": "Este servidor usa a conta de chave SSH \"{name}\". A senha não foi salva para preservar a conta compartilhada — clique com o botão direito na barra de título no topo deste painel SSH > \"Adicionar chave pública a este servidor…\" para não ser perguntado novamente",
+  "be.ssh.keyRejected": "O login com chave SSH falhou, então o login será feito com senha. O servidor não aceitou esta chave — a chave pública não parece estar registrada no servidor. Depois de entrar, clique com o botão direito na barra de título no topo do painel SSH > \"Adicionar chave pública a este servidor…\" para registrá-la, e na próxima vez a chave será usada.",
+  "be.ssh.keyNotAllowed": "Não é possível entrar com chave SSH, então o login será feito com senha. Este servidor não aceita login por chave (publickey).",
+  "be.ssh.keyMissing": "Não é possível entrar com chave SSH, então o login será feito com senha. Não há chave para usar — escolha um arquivo de chave ou uma conta de chave em Editar servidor > Login.",
+  "be.ssh.keyUnreadable": "Não é possível entrar com chave SSH, então o login será feito com senha. Não foi possível ler a chave privada: {error}",
+  "be.ssh.keyPartial": "A chave SSH foi aceita. Este servidor exige chave e senha, por isso pede também a senha.",
+  "be.ssh.keyFallback": "{name}: {reason}",
   "be.ssh.pwSavedOwn": "A conta compartilhada \"{name}\" foi mantida e uma senha criptografada foi salva só para este servidor",
   "be.ssh.pwOwnName": "Senha de {alias}",
   "be.cred.keyRepaired": "{count} conta(s) de chave SSH convertidas por engano em contas de senha foram restauradas: {names}. Renomeie com [Renomear] em Configurações > Segurança",
@@ -1102,7 +1108,7 @@
   "key.created": "Chave SSH criada: {name}",
   "key.showPublic": "Chave pública",
   "key.publicTitle": "Chave pública — {name}",
-  "key.publicHelp": "Adicione esta linha a ~/.ssh/authorized_keys em um servidor para entrar com esta chave. Você também pode clicar com o botão direito em um painel SSH aberto e escolher \"Adicionar chave pública a este servidor\".",
+  "key.publicHelp": "Adicione esta linha a ~/.ssh/authorized_keys em um servidor para entrar com esta chave. Você também pode clicar com o botão direito na barra de título no topo de um painel SSH aberto > \"Adicionar chave pública a este servidor…\".",
   "key.fingerprint": "Impressão digital",
   "key.copied": "Chave pública copiada",
   "key.installMenu": "Adicionar chave pública a este servidor…",
diff --git a/cli-manager-cr/locales/ru.json b/cli-manager-cr/locales/ru.json
index 3c681a1..7da0dfd 100644
--- a/cli-manager-cr/locales/ru.json
+++ b/cli-manager-cr/locales/ru.json
@@ -825,7 +825,13 @@
   "be.jump.title": "Промежуточный сервер {alias}",
   "be.jump.notFound": "Промежуточный сервер не найден",
   "be.ssh.pwSaved": "Пароль сохранён в зашифрованном виде",
-  "be.ssh.pwNotSavedKey": "Этот сервер использует учётную запись SSH-ключа «{name}». Пароль не сохранён, чтобы не изменить общую учётную запись — правый клик > Добавить открытый ключ на этот сервер…, и пароль больше не будут спрашивать",
+  "be.ssh.pwNotSavedKey": "Этот сервер использует учётную запись SSH-ключа «{name}». Пароль не сохранён, чтобы не изменить общую учётную запись — щёлкните правой кнопкой по заголовку вверху этой SSH-панели > «Добавить открытый ключ на этот сервер…», и пароль больше не будут спрашивать",
+  "be.ssh.keyRejected": "Вход по SSH-ключу не удался, поэтому выполняется вход по паролю. Сервер не принял этот ключ — похоже, открытый ключ не добавлен на сервер. После входа щёлкните правой кнопкой по заголовку вверху SSH-панели > «Добавить открытый ключ на этот сервер…», и в следующий раз будет использоваться ключ.",
+  "be.ssh.keyNotAllowed": "Вход по SSH-ключу невозможен, поэтому выполняется вход по паролю. Этот сервер не принимает вход по ключу (publickey).",
+  "be.ssh.keyMissing": "Вход по SSH-ключу невозможен, поэтому выполняется вход по паролю. Нет ключа для входа — выберите файл ключа или учётную запись ключа в разделе Изменить сервер > Вход.",
+  "be.ssh.keyUnreadable": "Вход по SSH-ключу невозможен, поэтому выполняется вход по паролю. Не удалось прочитать закрытый ключ: {error}",
+  "be.ssh.keyPartial": "SSH-ключ принят. Этот сервер требует и ключ, и пароль, поэтому также запрашивает пароль.",
+  "be.ssh.keyFallback": "{name}: {reason}",
   "be.ssh.pwSavedOwn": "Общая учётная запись «{name}» не изменена, пароль сохранён в зашифрованном виде только для этого сервера",
   "be.ssh.pwOwnName": "Пароль {alias}",
   "be.cred.keyRepaired": "Восстановлено учётных записей SSH-ключей, ошибочно превращённых в парольные: {count} ({names}). Переименовать можно кнопкой [Имя] в Настройки > Безопасность",
@@ -1102,7 +1108,7 @@
   "key.created": "SSH-ключ создан: {name}",
   "key.showPublic": "Открытый ключ",
   "key.publicTitle": "Открытый ключ — {name}",
-  "key.publicHelp": "Добавьте эту строку в ~/.ssh/authorized_keys на сервере, чтобы входить с этим ключом. Можно также щёлкнуть правой кнопкой в открытой SSH-панели и выбрать «Добавить открытый ключ на этот сервер».",
+  "key.publicHelp": "Добавьте эту строку в ~/.ssh/authorized_keys на сервере, чтобы входить с этим ключом. Можно также щёлкнуть правой кнопкой по заголовку вверху открытой SSH-панели > «Добавить открытый ключ на этот сервер…».",
   "key.fingerprint": "Отпечаток",
   "key.copied": "Открытый ключ скопирован",
   "key.installMenu": "Добавить открытый ключ на этот сервер…",
diff --git a/cli-manager-cr/locales/tw.json b/cli-manager-cr/locales/tw.json
index cfd1473..fcef0aa 100644
--- a/cli-manager-cr/locales/tw.json
+++ b/cli-manager-cr/locales/tw.json
@@ -825,7 +825,13 @@
   "be.jump.title": "{alias} 跳板伺服器",
   "be.jump.notFound": "找不到跳板伺服器",
   "be.ssh.pwSaved": "已加密儲存密碼",
-  "be.ssh.pwNotSavedKey": "此伺服器使用 SSH 金鑰帳戶「{name}」。為保護共用帳戶，未儲存密碼 — 右鍵 > 將公開金鑰新增到此伺服器… 註冊金鑰後下次不再詢問",
+  "be.ssh.pwNotSavedKey": "此伺服器使用 SSH 金鑰帳戶「{name}」。為保護共用帳戶,未儲存密碼 — 在此 SSH 窗格頂端的標題列按右鍵 >「將公開金鑰新增到此伺服器…」註冊金鑰後,下次不再詢問",
+  "be.ssh.keyRejected": "SSH 金鑰登入失敗,改用密碼登入。伺服器未接受此金鑰 — 伺服器上似乎沒有登記此公開金鑰。登入後在 SSH 窗格頂端的標題列按右鍵 >「將公開金鑰新增到此伺服器…」登記,下次即可用金鑰登入。",
+  "be.ssh.keyNotAllowed": "無法用 SSH 金鑰登入,改用密碼登入。此伺服器不接受金鑰登入(publickey)。",
+  "be.ssh.keyMissing": "無法用 SSH 金鑰登入,改用密碼登入。沒有可用的金鑰 — 請在 編輯伺服器 > 登入 中選擇金鑰檔案或金鑰帳戶。",
+  "be.ssh.keyUnreadable": "無法用 SSH 金鑰登入,改用密碼登入。無法讀取私密金鑰: {error}",
+  "be.ssh.keyPartial": "SSH 金鑰已通過驗證。此伺服器同時要求金鑰和密碼,因此還會詢問密碼。",
+  "be.ssh.keyFallback": "{name}: {reason}",
   "be.ssh.pwSavedOwn": "保留共用帳戶「{name}」不變，已為此伺服器單獨加密儲存密碼",
   "be.ssh.pwOwnName": "{alias} 密碼",
   "be.cred.keyRepaired": "已還原 {count} 個被誤改為密碼帳戶的 SSH 金鑰帳戶：{names}。可在 設定 > 安全性 中用 [重新命名] 重新命名",
@@ -1102,7 +1108,7 @@
   "key.created": "已建立 SSH 金鑰：{name}",
   "key.showPublic": "公開金鑰",
   "key.publicTitle": "公開金鑰 — {name}",
-  "key.publicHelp": "把這一行加入伺服器的 ~/.ssh/authorized_keys 即可用此金鑰登入。也可以在開啟的 SSH 窗格按右鍵選擇「將公開金鑰新增到此伺服器」。",
+  "key.publicHelp": "把這一行加入伺服器的 ~/.ssh/authorized_keys 即可用此金鑰登入。也可以在已開啟的 SSH 窗格頂端的標題列按右鍵 >「將公開金鑰新增到此伺服器…」直接新增。",
   "key.fingerprint": "指紋",
   "key.copied": "已複製公開金鑰",
   "key.installMenu": "將公開金鑰新增到此伺服器…",
diff --git a/cli-manager-cr/locales/zh.json b/cli-manager-cr/locales/zh.json
index 97bd103..5f5faa5 100644
--- a/cli-manager-cr/locales/zh.json
+++ b/cli-manager-cr/locales/zh.json
@@ -825,7 +825,13 @@
   "be.jump.title": "{alias} 跳板服务器",
   "be.jump.notFound": "找不到跳板服务器",
   "be.ssh.pwSaved": "已加密保存密码",
-  "be.ssh.pwNotSavedKey": "此服务器使用 SSH 密钥账户“{name}”。为保护公共账户，未保存密码 — 右键 > 将公钥添加到此服务器… 注册密钥后下次不再询问",
+  "be.ssh.pwNotSavedKey": "此服务器使用 SSH 密钥账户“{name}”。为保护公共账户,未保存密码 — 右键点击此 SSH 窗格顶部的标题栏 >“将公钥添加到此服务器…”登记密钥后,下次不再询问",
+  "be.ssh.keyRejected": "SSH 密钥登录失败,改用密码登录。服务器未接受此密钥 — 服务器上似乎没有登记此公钥。登录后右键点击 SSH 窗格顶部的标题栏 >“将公钥添加到此服务器…”进行登记,下次即可用密钥登录。",
+  "be.ssh.keyNotAllowed": "无法用 SSH 密钥登录,改用密码登录。此服务器不接受密钥登录(publickey)。",
+  "be.ssh.keyMissing": "无法用 SSH 密钥登录,改用密码登录。没有可用的密钥 — 请在 编辑服务器 > 登录 中选择密钥文件或密钥账户。",
+  "be.ssh.keyUnreadable": "无法用 SSH 密钥登录,改用密码登录。无法读取私钥: {error}",
+  "be.ssh.keyPartial": "SSH 密钥已通过验证。此服务器同时要求密钥和密码,因此还会询问密码。",
+  "be.ssh.keyFallback": "{name}: {reason}",
   "be.ssh.pwSavedOwn": "保留公共账户“{name}”不变，已为此服务器单独加密保存密码",
   "be.ssh.pwOwnName": "{alias} 密码",
   "be.cred.keyRepaired": "已恢复 {count} 个被误改为密码账户的 SSH 密钥账户：{names}。可在 设置 > 安全 中用 [重命名] 重命名",
@@ -1102,7 +1108,7 @@
   "key.created": "已创建 SSH 密钥：{name}",
   "key.showPublic": "公钥",
   "key.publicTitle": "公钥 — {name}",
-  "key.publicHelp": "把这一行加入服务器的 ~/.ssh/authorized_keys 即可用此密钥登录。也可以在打开的 SSH 窗格右键选择“将公钥添加到此服务器”。",
+  "key.publicHelp": "把这一行加入服务器的 ~/.ssh/authorized_keys 即可用此密钥登录。也可以右键点击已打开的 SSH 窗格顶部的标题栏 >“将公钥添加到此服务器…”直接添加。",
   "key.fingerprint": "指纹",
   "key.copied": "已复制公钥",
   "key.installMenu": "将公钥添加到此服务器…",
diff --git a/cli-manager-cr/spec/behavior/ssh-keys.md b/cli-manager-cr/spec/behavior/ssh-keys.md
index 3d06e48..d3e6d10 100644
--- a/cli-manager-cr/spec/behavior/ssh-keys.md
+++ b/cli-manager-cr/spec/behavior/ssh-keys.md
@@ -16,7 +16,7 @@
 - 공개 키는 보관함의 개인 키에서 다시 만든다. 암호가 걸린 OpenSSH 키는 암호 없이도 공개 키를 읽는다. PEM·PPK 키는 저장된 키 암호로 푼다.
 - 비밀번호 계정이면 오류 "SSH 키 계정이 아닙니다".
 
-## 3. 서버에 등록 (SSH 칸 우클릭 "공개 키를 이 서버에 등록…")
+## 3. 서버에 등록 (SSH 칸 우클릭 "공개 키를 이 서버에 등록…" — 안내 문구에서는 "SSH 창 맨 위의 제목 표시줄을 우클릭" 으로 적는다, D177)
 
 - 연결된 SSH 칸에서만 누를 수 있다(시리얼·텔넷·로컬에는 메뉴가 없다).
 - 창 "공개 키 등록 — {접속 대상}": 안내, "등록할 키"(보관함의 키 계정만), [SSH 키 만들기](§1 창을 열고, 만들면 그 키를 고른다), **저장된 서버의 칸이면** 토글 "다음 접속부터 이 서버에 이 키로 로그인"(기본 켬). 키 계정이 없으면 "보관함에 SSH 키가 없습니다. 먼저 키를 만드세요." 와 [등록] 꺼짐.
diff --git a/cli-manager-cr/spec/ipc.md b/cli-manager-cr/spec/ipc.md
index 8709e62..25f5ebd 100644
--- a/cli-manager-cr/spec/ipc.md
+++ b/cli-manager-cr/spec/ipc.md
@@ -138,7 +138,7 @@
 | kind | 요청 필드 | 응답 |
 |---|---|---|
 | `hostkey` | sessionTitle, hostPort, keyType, fingerprint, changed, oldFingerprint? | 불리언(신뢰) |
-| `password` | sessionTitle, prompt, username, allowSave, failed? | `{password, save}` |
+| `password` | sessionTitle, prompt, username, allowSave, failed?, reason?(SSH 키 로그인이 안 돼 비밀번호로 넘어온 까닭, 2026-12-02 D177 — protocols.md §2.2) | `{password, save}` |
 | `keyboard` | sessionTitle, name, instructions, prompts[`{prompt, echo}`] | 문자열 배열 |
 | `passphrase` | sessionTitle | 문자열 |
 | `username` | sessionTitle | 문자열 |
diff --git a/cli-manager-cr/spec/protocols.md b/cli-manager-cr/spec/protocols.md
index 9fe5d9b..4d2c028 100644
--- a/cli-manager-cr/spec/protocols.md
+++ b/cli-manager-cr/spec/protocols.md
@@ -36,13 +36,24 @@
 - **세션 사본**(2026-11-17): 세션은 접속에 성공할 때 쓴 계정(대상과 점프 서버마다 사용자 이름·비밀번호·개인 키·키 암호 — 볼트에서 읽은 것과 사용자가 입력해 **인증에 성공한** 것, 저장 여부와 무관)을 **그 세션의 메모리에만** 사본으로 둔다. 다시 접속할 때 볼트 값을 먼저 채우고, 비어 있는 필드는 사본으로 채운다(볼트가 열려 있으면 그사이 바꾼 계정이 반영되고 사본도 갱신된다). 세션을 닫으면 사본을 지운다(개인 키 바이트는 0 으로 덮어씀). 새로 연 세션은 사본이 없다. 볼트가 잠겨도 열린 세션을 유지하는 정책(lifecycle §2)과 같은 위험 수준으로 본다. 잠긴 볼트를 OS 계정(DPAPI) 등으로 몰래 여는 방법은 쓰지 않는다.
 - **볼트가 잠긴 동안에는 어떤 질문 창도 띄우지 않는다**(2026-11-17): 사용자 이름·비밀번호·키 암호·키보드-인터랙티브·호스트 키 요청이 필요해지면 접속을 멈추고 잠금 해제를 기다린다(session.md §4). 잠금 화면 뒤의 창에 자동으로 답하지 않는다. 볼트를 만들지 않았으면 지금처럼 묻는다.
 - **인증 방법을 다음 순서로 시도**한다.
-  1. 계정에 개인 키가 있으면 공개 키 인증. 키가 암호로 보호되어 있고 키 암호(passphrase)가 저장돼 있지 않거나 틀리면 "키 암호 입력" 요청을 **최대 3번**. 끝내 못 읽으면 터미널에 안내 "개인 키를 읽을 수 없습니다: {오류}" 를 보이고 이 방법은 건너뜀. **읽는 형식**(2026-11-23, D106): OpenSSH·PEM, 그리고 **PuTTY PPK 형식 2·3**(키 종류 RSA·Ed25519·ECDSA P-256/384/521, 암호화 없음 또는 AES-256-CBC, 형식 3 의 키 유도는 Argon2id·Argon2i). PPK 는 파일의 무결성 값(MAC)이 맞아야 읽으며, 암호가 틀리면 MAC 이 맞지 않으므로 키 암호를 다시 묻는다. DSA 키와 Argon2d 로 만든 PPK 는 읽지 않는다(안내 줄에 이유가 나온다).
+  1. 계정에 개인 키가 있으면 공개 키 인증. 키가 암호로 보호되어 있고 키 암호(passphrase)가 저장돼 있지 않거나 틀리면 "키 암호 입력" 요청을 **최대 3번**. 끝내 못 읽으면 터미널에 안내 "개인 키를 읽을 수 없습니다: {오류}" 를 보이고 이 방법은 건너뜀(**접속을 멈추지 않고 다음 방법으로** — 2026-12-02 D177, 전에는 접속이 "no key found" 오류로 끝났다. 키 암호 창을 취소하면 접속을 멈춘다). **읽는 형식**(2026-11-23, D106): OpenSSH·PEM, 그리고 **PuTTY PPK 형식 2·3**(키 종류 RSA·Ed25519·ECDSA P-256/384/521, 암호화 없음 또는 AES-256-CBC, 형식 3 의 키 유도는 Argon2id·Argon2i). PPK 는 파일의 무결성 값(MAC)이 맞아야 읽으며, 암호가 틀리면 MAC 이 맞지 않으므로 키 암호를 다시 묻는다. DSA 키와 Argon2d 로 만든 PPK 는 읽지 않는다(안내 줄에 이유가 나온다).
   2. 인증 방식이 `agent` 또는 `key` 이면 SSH 에이전트가 있을 때 에이전트 인증. **Windows 에서는 OpenSSH 에이전트의 이름 있는 파이프(`openssh-ssh-agent`)와 실행 중인 Pageant 를 차례로 보고, 연결되는 에이전트들의 키를 모두 시도한다**(2026-11-23, D107 — 전에는 OpenSSH 파이프에만 연결했다). Pageant 와는 PuTTY 공개 문서의 방식(공유 메모리에 요청을 쓰고 창 메시지로 알림, 응답을 30초까지 기다림)으로 주고받는다. 둘 다 없으면 이 방법은 건너뛴다. 한 에이전트가 답하지 않아도 나머지 에이전트의 키는 쓴다. 그 외 OS 는 환경 변수 `SSH_AUTH_SOCK` 의 소켓에 연결한다. 알려진 한계: 앱을 관리자 권한으로 실행하면 Pageant 가 요청을 거절할 수 있다(Pageant 는 요청한 쪽이 같은 사용자인지 확인한다).
   3. 계정에 비밀번호가 있으면 비밀번호 인증.
   4. 키보드-인터랙티브: 질문이 **하나이고 에코가 없고 질문에 "pass" 가 들어 있으면** 비밀번호 요청 화면으로 처리(아래), 그 외는 "추가 인증" 요청(서버가 준 안내문·질문·에코 여부 그대로).
   5. 비밀번호 직접 입력: 서버 이름·사용자 이름이 들어간 안내 `{사용자}@{호스트} 비밀번호` 로 비밀번호 요청. **실패하면 최대 4번까지 다시 묻는다.** 두 번째 시도부터 요청에 "실패" 표시(failed).
+- **키에서 비밀번호로 넘어갈 때 까닭 알리기**(2026-12-02 사용자 요청, D177): 키 로그인을 하려던 접속(계정에 개인 키가 있거나 인증 방식이 `key`·`agent`)이 비밀번호로 넘어가면, **비밀번호 요청(4의 비밀번호 화면·5)에 까닭(`reason`)을 실어** 창 위쪽에 안내로 보인다. 인증 방식이 `password` 여도 계정에 개인 키가 있으면 1 을 먼저 하므로 해당한다. 키 로그인을 하려던 접속이 아니면 까닭은 없다.
+  - 판별: 클라이언트는 키마다 먼저 "이 키를 받느냐"를 서버에 묻고(publickey 질의) **서버가 받는다고 답할 때만 서명한다** — 서명이 있었는지로 서버의 거부를 안다.
+
+    | 경우 | 안내 |
+    |---|---|
+    | 키를 보냈는데 서버가 받지 않음(서명 없음) | "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키를 받지 않았습니다 — 서버에 이 공개 키가 등록되어 있지 않은 것 같습니다. 로그인한 뒤 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 등록하면 다음부터 키로 로그인합니다." |
+    | 서버가 공개 키 인증 방식을 받지 않음 | "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 이 서버는 키 로그인(publickey)을 받지 않습니다." |
+    | 쓸 키가 없음(계정에 키 없음, `key`·`agent` 인데 에이전트도 없음·비어 있음) | "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 쓸 키가 없습니다 — 서버 편집 > 로그인에서 키 파일이나 키 계정을 고르세요." |
+    | 개인 키를 읽지 못함(형식 오류, 키 암호 3번 틀림) | "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 개인 키를 읽지 못했습니다: {오류}" |
+    | 서버가 키를 받고도 비밀번호를 더 요구(부분 성공) | "SSH 키는 확인됐습니다. 이 서버는 키와 비밀번호를 함께 요구해 비밀번호를 한 번 더 묻습니다." |
+  - 비밀번호 창이 뜨면 터미널에는 따로 내지 않는다. **저장된 비밀번호(3)로 넘어가 창이 뜨지 않으면** 터미널 안내로 한 번 "{별칭}: {안내}".
 - 비밀번호 요청 화면은 "암호화해 저장" 체크를 허용한다(allowSave). 인증에 **성공했을 때만** 저장 처리한다: 볼트가 열려 있고 저장된 서버일 때, 서버에 연결된 계정에 따라 다르게 저장한다(2026-12-02 D172 — 전에는 연결된 계정의 id 로 늘 "별칭 이름의 비밀번호 항목"을 써서, **키 계정이나 여러 서버가 함께 쓰는 공통 계정이 이 서버의 비밀번호 계정으로 바뀌었다**):
-  - **키 계정**이면 저장하지 않는다(볼트·서버 설정 그대로). 터미널 안내 "이 서버는 SSH 키 계정 "{이름}"을(를) 씁니다. 공통 계정을 지키려고 비밀번호는 저장하지 않았습니다 — 우클릭 > 공개 키를 이 서버에 등록… 으로 키를 등록하면 다음부터 묻지 않습니다".
+  - **키 계정**이면 저장하지 않는다(볼트·서버 설정 그대로). 터미널 안내 "이 서버는 SSH 키 계정 "{이름}"을(를) 씁니다. 공통 계정을 지키려고 비밀번호는 저장하지 않았습니다 — 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 키를 등록하면 다음부터 묻지 않습니다"(메뉴 위치를 "우클릭"이 아니라 제목 표시줄로 적는다 — 터미널 안의 우클릭은 기본 설정에서 붙여넣기다, D177).
   - **다른 서버도 쓰는 비밀번호 계정**(그 계정을 서버 계정·경유 서버 계정·프록시 계정으로 쓰는 다른 서버가 있음)이면 그 계정은 그대로 두고, 새 비밀번호 항목(이름 = 별칭, 그 이름의 계정이 이미 있으면 "{별칭} 비밀번호")을 만들어 이 서버에 연결한다. 안내 "공통 계정 "{이름}"은(는) 그대로 두고, 이 서버 전용 비밀번호를 암호화해 저장했습니다".
   - **이 서버만 쓰는 비밀번호 계정**이면 그 계정을 갱신(이름 = 별칭)한다. 연결된 계정이 없거나 볼트에 없으면 새로 만든다. 안내 "비밀번호를 암호화해 저장했습니다".
   - 저장했으면 서버의 계정 연결을 갱신하고, 서버 사용자 이름이 비어 있었으면 입력한 사용자 이름을 채우고, 인증 방식이 `ask`·빈 값·`key` 였으면 `password` 로 바꾼다. 저장 후 "데이터 변경됨" 이벤트를 보낸다.
diff --git a/cli-manager-cr/spec/ui/dialogs.md b/cli-manager-cr/spec/ui/dialogs.md
index 5a10b16..e5a2b9d 100644
--- a/cli-manager-cr/spec/ui/dialogs.md
+++ b/cli-manager-cr/spec/ui/dialogs.md
@@ -93,6 +93,7 @@
 - 본문: 세션 제목(흐리게), (비밀번호이고 직전 시도가 실패했으면 오류 "비밀번호가 틀렸거나 인증에 실패했습니다. 다시 입력하세요."), 필드(라벨: 비밀번호는 서버가 준 안내 문구, 키 암호는 "키 파일이 암호로 보호되어 있습니다", 사용자 이름은 "연결할 계정"). 입력창은 사용자 이름만 일반 글자, 나머지는 가려진 글자. 열릴 때 포커스.
 - 비밀번호 요청이고 저장 허용(allowSave)이면 체크박스 "암호화해 저장하고 다음부터 자동 로그인". 기본 체크 상태는 볼트가 열려 있으면 켜짐. **볼트가 잠겨 있으면** 체크박스는 흐리게 비활성이며 문구 끝에 "(앱 잠김)"을 붙이고 저장하지 않는다.
 - 버튼 [취소] [확인], Enter=확인. 결과: 비밀번호=`{입력값, 저장 여부}`, 그 외=입력 문자열, 취소=없음.
+- **키 로그인이 안 된 까닭**(2026-12-02, D177): 비밀번호 요청에 까닭(reason)이 있으면 세션 제목 바로 아래, 실패 표시·입력란보다 위에 **안내 상자**(info 색 바탕, 글자 그대로)로 보인다. 문구는 protocols.md §2.2 "키에서 비밀번호로 넘어갈 때 까닭 알리기" 의 표.
 
 ### 4.3 추가 인증 (keyboard-interactive)
 - 제목: 서버가 준 이름, 없으면 "추가 인증". 열쇠 아이콘. 본문: 세션 제목(흐리게), 서버 안내문(있으면), 서버가 준 프롬프트마다 필드(라벨=프롬프트). 입력을 에코하라는 프롬프트면 일반 글자, 아니면 가려진 글자. 첫 입력창에 포커스. 버튼 [취소] [확인]. 결과: 입력 문자열 배열(프롬프트 순서, 비면 빈 문자열).
~~~~~~~~

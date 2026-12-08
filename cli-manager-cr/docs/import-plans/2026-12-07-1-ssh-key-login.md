# 2026-12-07-1 SSH 키 로그인 묶음 — 공유 계정 다시 열기(D215) + 키 거부 원인 진단(D216)

> 작성: 2026-12-07 · 결정 **D215·D216** · 적용 대상: **git 저장소 최신(2026-12-07 사본 — 1.3.0·맥 지원, 결정 D214·계획서 2026-12-05-1 까지)**
> **이 md 하나만 있으면 적용된다.** 바뀌는 **25개 파일(수정 23 + 새 파일 2: `internal/sshconn/keydiag.go`·`keydiag_test.go`)** 의 패치가 끝의 **부록 H** 에 있고, 꺼내서 `git apply` 하는 명령이 §C 에 있다. 파일마다 바뀌는 내용은 §D 에 모두 보인다(부록과 같은 diff). 그림·바이너리는 없다.
> 같은 날 같은 주제(SSH 키 로그인)의 두 작업을 이 계획서 하나로 묶었다(처음 이름 `2026-12-07-1-shared-cred-reopen.md` 는 D215 만 담았다). 그날 실서버에서 조사한 사실은 §G 에 있다.

| 결정 | 무엇 | 파일 |
|---|---|---|
| D215 | 서버 편집을 다시 열 때 계정 이름이 서버 별칭과 다르면 "저장된 계정 사용"으로 연다 | `frontend/src/screens/HostEditor.tsx`, `HostEditor.keyfile.test.tsx`, `spec/ui/host-editor.md` |
| D216 | SSH 키가 거부돼 비밀번호로 로그인하면, 셸을 열기 전에 서버에서 원인을 찾아 "키 로그인 실패 까닭: … 해결: …" 한 줄을 터미널에 낸다. 비밀번호 창 안내에는 보낸 키(종류·지문) | `internal/sshconn/{keywatch,client,keydiag}.go`(+시험), `internal/app/ssh_app.go`, `locales/*.json` 10개, `locales/help/{ko,en}.md`, `spec/protocols.md` |
| 공통 | 결정·이력·인덱스 | `docs/decisions.md`, `CHANGELOG.md`, `CLAUDE.md` |

---

## A. 요청과 원인

### A.1 D215 — 고른 공유 계정이 다시 열면 "이 서버에만 저장"으로 보임

- 사용자 보고(서버 편집 창 화면 첨부): **"msa01-func-181 에서 samsung rsa-4096 를 선택하고 저장했는데, 다시 열어보면 저장된 계정 사용이 선택이 안 되어 있다."** 화면: 로그인 탭 > 계정 저장 방식 = "이 서버에만 저장", 키 파일 = "저장된 키 사용 중".
- 저장은 맞았다: `store.json` 의 그 서버는 `authType: key`, `credentialId` = 보관함 항목 "samsung rsa-4096"(kind `key`).
- 원인: 편집 창을 열 때 계정 저장 방식을 정하는 규칙(spec/ui/host-editor.md §1.2, `HostEditor.tsx` 가 `cred.list` 를 처음 받았을 때 한 번)이 **"계정 이름 ≠ 이 서버 별칭 그리고 같은 계정을 쓰는 서버가 2개 이상"** 이었다. 그날 만든 키 계정이라 이 서버 하나만 써서 "이 서버에만 저장"으로 열렸다.
- **보이는 것만의 문제가 아니었다**: 그렇게 열린 창에서 키를 붙여 넣거나 비밀번호를 넣고 저장하면 `frontend/src/lib/hostSave.ts` `buildHostFromForm` 이 "이 서버 전용 + 다른 서버가 안 쓰는 계정"으로 보고(`sharedElsewhere` = false → `reuse` = 그 계정 id) **그 공유 계정의 내용을 덮어쓰고 이름도 서버 별칭으로 바꿨다**.

### A.2 D216 — 키 로그인이 안 될 때 정확한 원인·해결이 안 보임

- 사용자 보고(msd-func01-186 의 비밀번호 창 화면 첨부): 창 위 안내가 "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키를 받지 않았습니다 — 서버에 이 공개 키가 등록되어 있지 않은 것 같습니다. …" 뿐 — **"정확한 문제와 해결 방법이 안 보이는데?"**
- SSH 표준(RFC 4252)은 서버가 키를 거부한 이유를 클라이언트에 알려 주지 않는다. 클라이언트가 받는 것은 "다른 방법을 써라(`publickey,password`)" 한 줄이다. 그래서 앱(D177)은 "서버가 키를 받지 않았다"까지만 알았다.
- 같은 날 msa01-func-181(Rocky 9.5, OpenSSH 8.7)에서 서버에 들어가 손으로 찾은 원인은 둘이었다(§G):
  1. 암호 정책 `FIPS:OSPP` — sshd 가 받는 키는 `ecdsa-sha2-nistp384,ecdsa-sha2-nistp521,rsa-sha2-256,rsa-sha2-512`, `RequiredRSASize 3072`. 등록된 키는 ED25519 → `/var/log/secure`: `userauth_pubkey: key type ssh-ed25519 not in PubkeyAcceptedAlgorithms`. 같은 키가 다른 서버(213·215·224·204)에서는 됐다.
  2. 그래서 RSA 4096 키 계정을 새로 만들어 서버에 지정했지만, **공개 키를 서버에 등록하지 않았다** → `Failed publickey for mds … RSA SHA256:Et/U…`. (서버 편집에서 키 계정을 고르고 저장해도 공개 키를 올리지 않는다 — 올리는 것은 제목 표시줄 우클릭 > "공개 키를 이 서버에 등록…" 뿐.) 사용자가 등록한 뒤(10:13) 키 로그인 성공(`Accepted publickey … RSA SHA256:Et/U…`).
- 두 원인 모두 **일반 사용자 권한으로 서버에서 읽을 수 있는 정보로 가릴 수 있었다**: RHEL 계열의 암호 정책 파일 `/etc/crypto-policies/back-ends/opensshserver.config` 는 누구나 읽는다(644, `sshd_config`·`sshd_config.d/`·`/var/log/secure` 는 root 전용). `~/.ssh/authorized_keys` 의 지문, 권한·SELinux 레이블도 읽힌다.
- 핸드셰이크의 `server-sig-algs`(RFC 8308)로 미리 알 수도 없다 — 181 은 `ssh-ed25519` 를 그 목록에 넣어 보내면서 실제로는 거부한다(OpenSSH 8.7 은 지원 목록을 보낸다).

## B. 정한 것

### B.1 D215

| 항목 | 결정 |
|---|---|
| 시작 규칙 | 편집으로 열 때 이 서버가 쓰는 계정이 있고 **계정 이름이 이 서버 별칭과 다르면** "저장된 계정 사용" + 그 계정 선택으로 연다. "같은 계정을 쓰는 서버 2개 이상" 조건은 뺀다 |
| 근거 | "이 서버에만 저장" 계정은 언제나 **서버 별칭을 이름으로** 만들어진다(`hostSave.ts` `saveAccount(…, i.alias, …)`). 이름이 별칭과 다르면 사용자가 따로 이름을 붙인 계정(보관함에서 만들었거나 [SSH 키 만들기]로 만든 것)이다 |
| 저장 | 바꾸지 않는다. 공유로 열린 채 저장하면 `credentialId` = 고른 계정, `cred.save` 없음(전과 같음) |
| 남는 경우 | 전용 계정을 쓰던 서버의 **별칭을 나중에 바꾸면** "저장된 계정 사용"으로 열린다. 같은 계정이 선택된 채라 접속은 같고, 새 비밀번호는 "이 서버에만 저장"으로 바꿔 넣는다 |
| 고르지 않은 안 | 계정에 "공유/전용" 표시를 따로 저장 — 볼트 형식은 원래 앱 호환이라 그대로. 저장할 때만 막기 — 열 때 잘못 보이는 것은 남는다 |
| 번호 | 처음에 git 사본을 받기 전의 작업 폴더에서 D192 로 붙였다가 git 의 D192(하네스)와 겹쳐 D215 |

### B.2 D216

| 항목 | 결정 |
|---|---|
| 비밀번호 창 | "서버가 받지 않음"의 안내를 바꾼다: "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키({보낸 키})를 받지 않았습니다. 로그인하면 서버에서 까닭을 확인해 터미널에 알려 드립니다 — 공개 키가 등록되지 않은 경우가 가장 많고, 그때는 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 등록하면 다음부터 키로 로그인합니다." {보낸 키} = 키마다 "종류 지문"(`RSA 4096 SHA256:…`, `ED25519 SHA256:…`, `ECDSA P-384 …`), ", " 로 잇고 3개를 넘으면 "…" |
| 언제 진단 | 그 거부로 넘어가 **비밀번호(창·저장된 비밀번호·키보드-인터랙티브)로 로그인에 성공했을 때만**. 키로 들어왔거나 키 로그인을 하려던 접속이 아니면 안 한다. 경유 서버의 거부는 진단하지 않는다 |
| 어디서·언제 | 그 연결에서 터미널과 **별개의 exec 채널**로, **셸을 열기 전에**(서버의 첫 출력보다 먼저 안내가 나오게, D173 과 같은 이유) 명령 하나. 시한 5초(`g_durKeyDiag`) |
| 명령 | `sh -c '…'` 한 줄(`G_cszKeyDiagCommand`) — 로그인 셸이 bash·zsh·csh·fish 여도 같은 뜻이 되게 안에 작은따옴표·느낌표(csh 기록 치환)·줄바꿈 없음. 표지 줄 `@@UID`·`@@HOME`·`@@AK`·`@@LS`·`@@SE`·`@@LBL`·`@@CONF`·`@@END` 로 나눈다 |
| 읽는 것 | 숫자 uid, `$HOME`, `~/.ssh/authorized_keys` 가 있는지(present/missing)와 내용, 홈·`~/.ssh`·`authorized_keys` 의 `ls -ldn`(권한 글자·숫자 소유자, 없으면 `none`), `getenforce`, `~/.ssh`·`authorized_keys` 의 `ls -Zd`, 읽을 수 있는 `/etc/ssh/sshd_config.d/*.conf` → `/etc/ssh/sshd_config` → `/etc/crypto-policies/back-ends/opensshserver.config` 에서 **줄 머리의** `PubkeyAcceptedAlgorithms`(옛 이름 `PubkeyAcceptedKeyTypes`)·`RequiredRSASize`(처음 나온 값 — sshd 처럼. 들여 쓴 Match 블록 안은 보지 않음) |
| 못 돌리면 | 채널 거부(MaxSessions 등)·시한·`@@END` 까지 안 옴 → **아무것도 내지 않는다**(비밀번호 창 안내만 남는다) |
| 원인 고르기 | 서버에 보낸 **첫 키**(계정의 키가 먼저, 에이전트 키는 뒤)로, 아래 표의 위에서부터 먼저 맞는 하나 |
| 해결 안내 | 실제 있는 메뉴(제목 표시줄 우클릭 > "공개 키를 이 서버에 등록…" > [SSH 키 만들기] — 등록 대화상자 안에 키 만들기 버튼이 있다) 또는 서버에서 칠 명령 |
| 문구 | 10개 언어. `be.ssh.keyRejected` 바꿈(`{keys}`), 새 `be.ssh.keyDiagType`·`keyDiagRsaSize`·`keyDiagNoFile`·`keyDiagNotRegistered`·`keyDiagPerm`·`keyDiagOwner`·`keyDiagSelinux`·`keyDiagUnknown`(`be.ssh.keyFallback` 바로 뒤) |
| 고르지 않은 안 | 핸드셰이크의 `server-sig-algs` 로 미리 판단 — 서버가 실제 정책과 다른 목록을 보낸다(181). 서버 로그를 읽기 — root 만 읽는다. 진단을 셸이 열린 뒤 백그라운드로 — 안내가 프롬프트 뒤에 섞인다. 키 로그인 실패 뒤 자동으로 공개 키 등록 — 서버 파일을 말없이 바꾸고, 키 종류가 막힌 서버에는 쓸모없다 |

원인 표(위에서부터, {키} = "종류 지문", {경로} = 홈을 `~` 로 줄인 것):

| 순서 | 조건 | 문구(ko) |
|---|---|---|
| 1 | 방식 목록이 이 키의 서명 방식을 하나도 받지 않음 — RSA 는 rsa-sha2-512·rsa-sha2-256·ssh-rsa 중 하나, 그 밖은 키 종류 그대로. 목록은 쉼표·`*`·`?` 패턴, `+`·`^` 로 시작하면 받는다고 보고, `-` 로 시작하면 모두 빠질 때만 받지 않음. `!` 패턴은 무시 | "키 로그인 실패 까닭: 이 서버는 {키 종류} 키를 받지 않습니다(서버가 받는 키: {받는 키}). 해결: 제목 표시줄 우클릭 > "공개 키를 이 서버에 등록…" > [SSH 키 만들기]로 서버가 받는 종류의 키를 새로 만들어 등록하세요. 서버 정책을 바꾸려면 서버 관리자에게 요청하세요." — {키 종류} `ED25519`·`RSA`·`ECDSA P-256`·`DSA`, {받는 키} 는 목록을 그 이름으로(같은 이름 한 번, RSA 는 최소 크기가 있으면 `RSA ≥3072`) |
| 2 | RSA 키 비트 수 < `RequiredRSASize` | "키 로그인 실패 까닭: 이 서버는 RSA 키를 {최소}비트 이상만 받습니다(보낸 키 {비트}비트). 해결: … [SSH 키 만들기]로 RSA {최소}비트 이상(4096 권장)이나 서버가 받는 다른 종류의 키를 새로 만들어 등록하세요." |
| 3 | `authorized_keys` 없음 | "키 로그인 실패 까닭: 서버에 ~/.ssh/authorized_keys 파일이 없어 등록된 키가 없습니다(보낸 키: {키}). 해결: 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 등록하세요." |
| 4 | `authorized_keys` 의 키(옵션 붙은 줄 포함, `#` 줄 무시) 중 같은 지문 없음 | "키 로그인 실패 까닭: 서버의 ~/.ssh/authorized_keys 에 이 키({키})가 없습니다. 해결: 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 등록하세요." |
| 5 | 홈 → `~/.ssh` → `authorized_keys` 순으로 그룹·기타가 쓸 수 있음(권한 글자 6·9번째 `w`) | "키 로그인 실패 까닭: 키는 등록돼 있지만 {경로} 를 다른 사용자도 쓸 수 있어({권한}) 서버(sshd)가 키를 무시합니다. 해결: 서버에서 chmod go-w {경로} (~/.ssh 는 700, authorized_keys 는 600 권장)." |
| 6 | 같은 순서로 소유자가 로그인 uid 도 0(root)도 아님 | "키 로그인 실패 까닭: 키는 등록돼 있지만 {경로} 의 소유자(uid {uid})가 로그인 사용자가 아니어서 서버(sshd)가 키를 무시합니다. 해결: 서버에서 sudo chown {사용자} {경로}" |
| 7 | `getenforce` = `Enforcing` 이고 `~/.ssh`·`authorized_keys` 레이블에 `:ssh_home_t:` 없음 | "키 로그인 실패 까닭: 키는 등록돼 있지만 SELinux 레이블이 맞지 않아({경로}: {레이블}) 서버(sshd)가 읽지 못합니다. 해결: 서버에서 restorecon -Rv ~/.ssh" |
| 8 | 그 밖 | "키 로그인 실패 까닭을 서버에서 찾지 못했습니다 — 키({키})는 등록돼 있고 권한도 맞습니다. 서버 관리자에게 sshd 기록(/var/log/secure 또는 /var/log/auth.log)에서 이 키를 확인해 달라고 하세요." |

남는 한계: `AuthorizedKeysFile` 을 바꾼 서버, root 만 읽는 `sshd_config` 로만 막힌 경우(`AllowUsers`·`DenyUsers`·`AuthenticationMethods` 등), 경유 서버의 거부는 8(찾지 못함)로 나온다. 비밀번호로 로그인할 때 셸이 진단 시간(보통 수십 ms, 최대 5초)만큼 늦게 열린다.

---

## C. 적용 순서

작업 위치: **git 저장소 최상위**. 이 계획서는 `cli-manager-cr/docs/import-plans/2026-12-07-1-ssh-key-login.md` 에 둔다.

### C.0 전제 확인

```powershell
Select-String -Path cli-manager-cr/docs/decisions.md -Pattern '^\| D214 ' | Measure-Object | % Count                  # 1 (2026-12-06 까지 들어감)
Select-String -Path cli-manager-cr/docs/decisions.md -Pattern '^\| D21[56] ' | Measure-Object | % Count              # 0 (아직 안 함)
Select-String -Path cli-manager-cr/frontend/src/screens/HostEditor.tsx -Pattern 'users >= 2' | Measure-Object | % Count   # 1 (옛 시작 규칙)
Test-Path cli-manager-cr/internal/sshconn/keydiag.go                                                                     # False
```

### C.1 패치 꺼내기 + 적용 (PowerShell)

```powershell
$plan = 'cli-manager-cr/docs/import-plans/2026-12-07-1-ssh-key-login.md'
$text = [IO.File]::ReadAllText((Resolve-Path $plan), [Text.Encoding]::UTF8) -replace "`r`n", "`n"
$utf8 = New-Object Text.UTF8Encoding($false)
$rx = [regex]'(?s)<!-- FILE: (?<path>[^ ]+) -->\n~{8}[a-z]*\n(?<body>.*?)\n~{8}\n'
foreach ($m in $rx.Matches($text)) {
  $path = $m.Groups['path'].Value
  [IO.File]::WriteAllText((Join-Path (Get-Location) $path), $m.Groups['body'].Value + "`n", $utf8)
  "{0}  {1}" -f (Get-FileHash $path -Algorithm SHA256).Hash.ToLower(), $path
}
git apply --check --ignore-whitespace ssh-key-login.patch
git -c core.autocrlf=false apply --ignore-whitespace ssh-key-login.patch     # LF 로 쓴다(아래 줄바꿈 안내)
Remove-Item ssh-key-login.patch
git status --short   # 수정 23 + 새 파일 2 (internal/sshconn/keydiag.go, keydiag_test.go)
```

bash:

```bash
python3 - <<'PY'   # python3 이 Store 별칭뿐인 Windows 는 python
import re, hashlib
t = open('cli-manager-cr/docs/import-plans/2026-12-07-1-ssh-key-login.md', encoding='utf-8').read().replace('\r\n', '\n')
for m in re.finditer(r'(?s)<!-- FILE: (\S+) -->\n~{8}[a-z]*\n(.*?)\n~{8}\n', t):
    p, body = m.group(1), m.group(2) + '\n'
    open(p, 'w', encoding='utf-8', newline='\n').write(body)
    print(hashlib.sha256(body.encode('utf-8')).hexdigest(), p)
PY
git apply --check --ignore-whitespace ssh-key-login.patch && git -c core.autocrlf=false apply --ignore-whitespace ssh-key-login.patch && rm ssh-key-login.patch
```

꺼낸 패치의 SHA256 (LF): `0b240117c8159396d443da2f4a952cb349fcaafd12d5350281de0e9e928e6ec0`

> 줄바꿈: `core.autocrlf=true` 인 사본에서 그냥 `git apply` 하면 바꾼 파일을 **CRLF** 로 쓴다(원본은 LF). 내용은 같지만 계약 시험이 줄바꿈에 민감할 수 있어 위처럼 `-c core.autocrlf=false` 로 적용한다.
>
> `git apply --check` 가 CHANGELOG.md·docs/decisions.md·CLAUDE.md 에서 실패하면 2026-12-07 사본 뒤에 git 쪽에서 같은 자리(CHANGELOG 맨 위, decisions 끝 행, CLAUDE.md 계획서 인덱스 행 끝)를 바꾼 것이다. 그 세 파일만 빼고 적용한 뒤(`git apply --exclude=cli-manager-cr/CHANGELOG.md --exclude=… `) §D.13 을 보고 손으로 넣는다. D215·D216 이 이미 다른 결정으로 쓰였으면 다음 빈 번호로 바꾼다 — 번호는 코드 주석·시험 이름·명세·결정·CHANGELOG 에 있다(화면 문구에는 없다).

### C.2 검증

```powershell
cd cli-manager-cr
go build ./... ; go vet ./...
go test ./internal/sshconn/ ./internal/app/        # 새 시험 13개(keydiag_test.go) + 키 거부 시험 4개 보강(keywatch_test.go)
go test ./...                                     # 전체 (gcc 가 있으면 -race)
cd frontend
npx tsc --noEmit
npm test        # PowerShell 에서 (Git Bash 는 모든 시험이 "failed to find the current suite")
cd ..
powershell -File tools/build.ps1                  # build/bin/dariterm.exe — §F 수동 확인용
```

새 시험:
- Go `internal/sshconn/keydiag_test.go`: `TestKeyDiagTypeNotAllowed`·`RsaTooSmall`·`NotRegistered`·`NoFile`·`Permission`·`Owner`·`SelinuxLabel`·`Unknown`·`IncompleteOutput`·`AlgorithmList`·`CommandPortable`·`TestDescribeKey`·`TestKeyDiagNoExecIsSilent`
- Go `keywatch_test.go` 보강: 거부 안내에 보낸 키 "ED25519 SHA256:…", `Conn.RejectedKeys`(창·저장된 비밀번호 경로), 키로 들어오면 `RejectedKeys` 없음·진단 안 함
- vitest `HostEditor.keyfile.test.tsx` › "저장된 계정 사용: 그 계정을 쓰는 서버가 이 서버 하나여도 다시 열면 "저장된 계정 사용"으로 연다 (D215)"

---

## D. 파일별 상세

경로는 `cli-manager-cr/` 아래. 각 diff 는 부록의 패치에서 그 파일 부분과 같다.

### D.1 `frontend/src/screens/HostEditor.tsx` — 시작 규칙에서 "2개 이상" 빼기 (D215)

`cred.list` 를 처음 받았을 때 한 번만(`modeDecided`) 정한다. `hosts` 는 아래(키 파일 이름 찾기 `credKeyFile`)에서 계속 쓰므로 그대로.

```diff
diff --git a/cli-manager-cr/frontend/src/screens/HostEditor.tsx b/cli-manager-cr/frontend/src/screens/HostEditor.tsx
index 79f4abf..584876e 100644
--- a/cli-manager-cr/frontend/src/screens/HostEditor.tsx
+++ b/cli-manager-cr/frontend/src/screens/HostEditor.tsx
@@ -165,7 +165,8 @@ export function HostEditor({ hostId, groupId }: Props) {
   const tmuxCardShown = isSsh || (isLocal && (!isWindows || isWslShell(localShell)));
   const tmuxOn = keepSession ?? (isNew && isLocal && tmuxAvail);
 
-  // 공유 계정 시작 규칙(§1.2): 계정 이름이 별칭과 다르고 같은 계정을 쓰는 서버가 2개 이상.
+  // 공유 계정 시작 규칙(§1.2, D215): 계정 이름이 별칭과 다르면 "저장된 계정 사용"으로 연다.
+  // 이 서버 전용 계정은 별칭을 이름으로 만들어지므로, 쓰는 서버가 하나뿐인 공유 계정도 공유로 본다.
   useEffect(() => {
     const b = getBackend();
     void b.invoke<CredMeta[]>('cred.list').then((list) => {
@@ -173,8 +174,7 @@ export function HostEditor({ hostId, groupId }: Props) {
       if (!modeDecided.current && original?.credentialId) {
         modeDecided.current = true;
         const cred = (list ?? []).find((c) => c.id === original.credentialId);
-        const users = hosts.filter((h) => h.credentialId === original.credentialId).length;
-        if (cred && cred.name !== original.alias && users >= 2) {
+        if (cred && cred.name !== original.alias) {
           setAccountMode('shared');
           setSharedCredId(original.credentialId);
         }
```

### D.2 `frontend/src/screens/HostEditor.keyfile.test.tsx` — 시험 1개 (D215)

파일 안의 `open()`(메모리 저장소 백엔드 + 편집 창 + 로그인 탭)·`host()` 를 그대로 쓴다. 계정 저장 방식 세그먼트는 `role="group"` 안의 버튼이고 고른 쪽이 `aria-pressed="true"`(`ui/Controls.tsx` `Segmented`). 로그인 탭에는 다른 `select` 가 있을 수 있어 "저장된 계정" 드롭다운은 값으로 찾는다.

```diff
diff --git a/cli-manager-cr/frontend/src/screens/HostEditor.keyfile.test.tsx b/cli-manager-cr/frontend/src/screens/HostEditor.keyfile.test.tsx
index f24c21b..53c75f3 100644
--- a/cli-manager-cr/frontend/src/screens/HostEditor.keyfile.test.tsx
+++ b/cli-manager-cr/frontend/src/screens/HostEditor.keyfile.test.tsx
@@ -173,6 +173,17 @@ describe('키 파일 이름 표시 (D168)', () => {
     expect(t.calls.some((c) => c.channel === 'cred.save')).toBe(false);
   });
 
+  it('저장된 계정 사용: 그 계정을 쓰는 서버가 이 서버 하나여도 다시 열면 "저장된 계정 사용"으로 연다 (D215)', async () => {
+    const shared: CredMeta = { id: 'c-rsa', name: 'samsung rsa-4096', kind: 'key', username: '', updatedAt: 1 };
+    const t = await open([host('h1', { credentialId: 'c-rsa' })], [shared], 'h1');
+    await waitFor(() => expect(screen.getByRole('button', { name: '저장된 계정 사용' }).getAttribute('aria-pressed')).toBe('true'));
+    expect(screen.getAllByRole('combobox').some((s) => (s as HTMLSelectElement).value === 'c-rsa')).toBe(true);
+    fireEvent.click(screen.getByRole('button', { name: '저장' }));
+    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
+    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.credentialId).toBe('c-rsa');
+    expect(t.calls.some((c) => c.channel === 'cred.save')).toBe(false);
+  });
+
   it('저장된 계정 사용: 이름을 모르면 ~/.ssh 에서 찾고, 그래도 없으면 기록 방법을 안내한다 (D170)', async () => {
     const shared: CredMeta = { id: 'c-shared', name: '배포 키', kind: 'key', username: 'deploy', updatedAt: 1 };
     const two = [host('h1', { credentialId: 'c-shared' }), host('h2', { alias: 'web2', credentialId: 'c-shared' })];
```

### D.3 명세 `spec/ui/host-editor.md` §1.2 (D215)

```diff
diff --git a/cli-manager-cr/spec/ui/host-editor.md b/cli-manager-cr/spec/ui/host-editor.md
index fd286b4..8c82ee6 100644
--- a/cli-manager-cr/spec/ui/host-editor.md
+++ b/cli-manager-cr/spec/ui/host-editor.md
@@ -31,7 +31,7 @@
 - 인증 방식이 비밀번호·개인 키일 때 **계정 저장 방식**(세그먼트): "이 서버에만 저장" / "저장된 계정 사용".
   - **공유 계정 선택**: 드롭다운 "저장된 계정"(첫 항목 "선택하세요", 항목은 `이름 (사용자) · 키|비밀번호`), 도움말 "같은 계정을 쓰는 서버 여러 대가 하나의 비밀번호를 공유합니다. 비밀번호를 바꾸면 모두 적용됩니다."
     - (2026-12-02, D170) 인증이 키 파일이고 고른 계정이 **키 계정**이면 드롭다운 아래에 그 계정의 키 파일 이름: 같은 계정을 쓰는 서버 중 `keyFile` 이 있는 첫 서버의 값(data/store.md §3), 없으면 보관함이 열려 있을 때 `key.matchFile` 로 `~/.ssh` 에서 찾은 이름 → **"저장된 키 파일: {이름}"**(열쇠 아이콘). 모르면 흐린 안내 "이 계정의 키 파일 이름이 기록되지 않았습니다. "이 서버에만 저장"에서 [키 파일 선택]으로 같은 파일을 고르고 저장하면 기록됩니다.". 저장하면 그 이름을 이 서버의 `keyFile` 로 둔다(모르면 없음).
-  - 편집으로 열 때 이 서버가 쓰는 계정이 있고 **계정 이름이 이 서버 별칭과 다르며 같은 계정을 쓰는 서버가 2개 이상**이면 처음부터 "저장된 계정 사용"으로 시작한다.
+  - 편집으로 열 때 이 서버가 쓰는 계정이 있고 **계정 이름이 이 서버 별칭과 다르면** 처음부터 "저장된 계정 사용"으로 시작한다(2026-12-07 D215 — 전에는 "같은 계정을 쓰는 서버가 2개 이상"도 요구해, 한 서버에서만 고른 공유 계정이 다시 열면 "이 서버에만 저장"으로 보였고 거기서 키를 넣으면 그 공유 계정을 덮어썼다).
   - **이 서버 전용 + 비밀번호**: 입력창 "비밀번호"(가려짐). 저장된 계정이 있으면 플레이스홀더 "••••••••  (저장됨)" 과 도움말 "저장된 비밀번호가 있습니다. 바꾸려면 새로 입력하세요.", 없으면 플레이스홀더 "비밀번호" 와 도움말 "비워 두면 처음 연결할 때 묻고, 저장 여부를 선택할 수 있습니다."
   - **이 서버 전용 + 개인 키**: [키 파일 선택] 버튼(파일 선택 창, `~/.ssh` 에서 시작) + 상태 글(2026-12-02 D168, 위에서부터 먼저 맞는 하나): 이번에 고른 파일이 있고 키 내용을 그 뒤 고치지 않았으면 **`{파일 이름} (저장하면 적용)`**(경로 없이, 열쇠 아이콘) / 키 내용 칸에 글자가 있으면 "붙여 넣은 키 (저장하면 적용)" / 저장된 키가 있고 파일 이름(data/store.md §3 `keyFile`, 없으면 같은 계정을 쓰는 다른 서버의 `keyFile` — 2026-12-02 D170)이 있으면 **"저장된 키 파일: {파일 이름}"**(열쇠 아이콘) / 저장된 키가 있고 파일 이름이 없으면(D168 전에 저장) 보관함이 열려 있을 때 `key.matchFile`(spec/ipc.md)로 `~/.ssh` 에서 같은 키가 든 파일을 찾아, 찾았으면 **"저장된 키 파일: {파일 이름}"**(2026-12-02 D169) / 못 찾았거나 보관함이 잠겼으면 "저장된 키 사용 중" + 그 아래 흐린 안내 "파일 이름이 기록되지 않은 키입니다. [키 파일 선택]으로 같은 파일을 고르고 저장하면 다음부터 이름이 보입니다."(D170, 키 내용 칸이 비어 있을 때) / 아니면 "선택된 키 없음"(흐린 글). "저장된 키"는 연결된 볼트 항목의 종류가 `key` 일 때다(목록을 아직 못 읽었으면 저장된 인증 방식이 `key` 인지로 본다) — 비밀번호 계정이 연결된 서버에서 인증을 키 파일로 바꾸면 "선택된 키 없음". 저장할 때 `keyFile`: 새 키를 저장했으면 고른 파일 이름(붙여 넣었거나 고친 키면 없음), 키를 바꾸지 않았고 같은 계정이면 원래 값(원래 값이 없으면 `key.matchFile` 로 찾은 이름, D169), 그 밖(다른 인증·공유 계정·로컬·시리얼)은 없음 / "또는 키 내용 붙여넣기"(4줄 입력, 플레이스홀더 `-----BEGIN OPENSSH PRIVATE KEY-----`) / "키 암호 (있으면)". 도움말 "OpenSSH, PEM, PuTTY PPK(v2·v3) 지원. 키 내용은 암호화되어 저장됩니다." PuTTY PPK 는 형식 2·3 모두 변환 없이 그대로 저장한다(2026-11-23, D106 — 전에는 v3 를 막고 변환을 안내했다).
   - **SSH 에이전트**: 안내 박스 "Windows에서는 OpenSSH 에이전트와 Pageant를, 그 외에는 SSH_AUTH_SOCK 에이전트를 사용합니다. 에이전트 인증이 실패하면 비밀번호를 묻습니다."
```

### D.4 `internal/sshconn/keywatch.go` — 보낸 키 기록, 거부 안내에 키 (D216)

- `keyWatch.slOffered`: `signers()` 가 꺼낸 서명기의 공개 키를 같은 지문은 한 번만 남긴다(`addOfferedLocked`, 계정 키·에이전트 키 모두).
- `rejectedKeys()`: 까닭이 "거부"(`g_cszKeyReasonRejected`)일 때만 보낸 키 사본, 아니면 nil.
- `reason()` 의 거부 문구에 `keys` = `DescribeKeys(slOffered)`.

```diff
diff --git a/cli-manager-cr/internal/sshconn/keywatch.go b/cli-manager-cr/internal/sshconn/keywatch.go
index 1d5dc3b..ef7d7eb 100644
--- a/cli-manager-cr/internal/sshconn/keywatch.go
+++ b/cli-manager-cr/internal/sshconn/keywatch.go
@@ -38,6 +38,8 @@ type keyWatch struct {
 	// bAccepted 는 서버가 키를 받아 서명을 요청했는지다.
 	bAccepted bool
 	bNoticed  bool
+	// slOffered 는 서버에 보낸 공개 키다(같은 키는 한 번). 거부 안내·로그인 뒤 원인 진단에 쓴다 (D216).
+	slOffered []ssh.PublicKey
 }
 
 func newKeyWatch(tgt *Target, bAgent bool) *keyWatch {
@@ -55,6 +57,9 @@ func (pWatch *keyWatch) signers(fnLoad func() ([]ssh.Signer, error)) func() ([]s
 		pWatch.mtxData.Lock()
 		pWatch.bTried = true
 		pWatch.iOffered += len(slSigners)
+		for _, signer := range slSigners {
+			pWatch.addOfferedLocked(signer.PublicKey())
+		}
 		pWatch.mtxData.Unlock()
 		slWatched := make([]ssh.Signer, len(slSigners))
 		for iIdx, signer := range slSigners {
@@ -64,6 +69,30 @@ func (pWatch *keyWatch) signers(fnLoad func() ([]ssh.Signer, error)) func() ([]s
 	}
 }
 
+// addOfferedLocked 는 보낸 공개 키를 남긴다(같은 키는 한 번). mtxData 를 잡은 채로 부른다.
+func (pWatch *keyWatch) addOfferedLocked(pub ssh.PublicKey) {
+	if pub == nil {
+		return
+	}
+	szFp := ssh.FingerprintSHA256(pub)
+	for _, prev := range pWatch.slOffered {
+		if ssh.FingerprintSHA256(prev) == szFp {
+			return
+		}
+	}
+	pWatch.slOffered = append(pWatch.slOffered, pub)
+}
+
+// rejectedKeys 는 서버가 받지 않은 키들이다 — 까닭이 "거부"일 때만, 아니면 nil (로그인 뒤 원인 진단용, D216).
+func (pWatch *keyWatch) rejectedKeys() []ssh.PublicKey {
+	if pWatch.kind() != g_cszKeyReasonRejected {
+		return nil
+	}
+	pWatch.mtxData.Lock()
+	defer pWatch.mtxData.Unlock()
+	return append([]ssh.PublicKey(nil), pWatch.slOffered...)
+}
+
 // unreadable 은 개인 키를 읽지 못했음을 남긴다.
 func (pWatch *keyWatch) unreadable(errParse error) {
 	pWatch.mtxData.Lock()
@@ -106,7 +135,10 @@ func (pWatch *keyWatch) kind() string {
 func (pWatch *keyWatch) reason() string {
 	switch pWatch.kind() {
 	case g_cszKeyReasonRejected:
-		return i18n.T("be.ssh.keyRejected")
+		pWatch.mtxData.Lock()
+		szKeys := DescribeKeys(pWatch.slOffered)
+		pWatch.mtxData.Unlock()
+		return i18n.T("be.ssh.keyRejected", "keys", szKeys)
 	case g_cszKeyReasonNotAllowed:
 		return i18n.T("be.ssh.keyNotAllowed")
 	case g_cszKeyReasonMissing:
```

### D.5 `internal/sshconn/client.go` — `Conn.RejectedKeys` (D216)

`Connect` 가 성공하는 두 곳(1차 시도 — 키·에이전트·저장된 비밀번호·키보드-인터랙티브, 2차 — 비밀번호 직접 입력)에서 `pWatch.rejectedKeys()` 를 넣는다. 구조체 필드 정렬은 gofmt 가 다시 맞춘 것(내용 변경 없음).

```diff
diff --git a/cli-manager-cr/internal/sshconn/client.go b/cli-manager-cr/internal/sshconn/client.go
index 661db10..03469f6 100644
--- a/cli-manager-cr/internal/sshconn/client.go
+++ b/cli-manager-cr/internal/sshconn/client.go
@@ -21,16 +21,18 @@ var ErrNoUsername = i18n.NewError("be.ssh.noUser")
 
 // Conn 은 대상 서버까지의 SSH 연결이다. 점프 호스트가 있으면 Hops 에 그 연결들을 가진다.
 type Conn struct {
-	Client     *ssh.Client
-	Hops       []*ssh.Client
-	Username   string
-	Asked      askedSecret // 대상 서버의 비밀번호 입력 결과 (인증 성공 후 저장 판단에 쓴다)
-	mtxSftp    sync.Mutex
-	sftpClient *sftp.Client
-	chClosed   chan struct{} // Close 때 닫힌다 (keepalive 루프 종료용)
-	onceClose  sync.Once
-	onceAgent  sync.Once // 에이전트 전달 채널 처리기는 연결마다 한 번만 등록한다 (D111)
-	errAgent   error     // onceAgent 의 결과
+	Client   *ssh.Client
+	Hops     []*ssh.Client
+	Username string
+	Asked    askedSecret // 대상 서버의 비밀번호 입력 결과 (인증 성공 후 저장 판단에 쓴다)
+	// RejectedKeys 는 서버가 받지 않아 비밀번호로 넘어간 키들이다 — 그렇게 로그인했을 때만 (로그인 뒤 원인 진단, D216).
+	RejectedKeys []ssh.PublicKey
+	mtxSftp      sync.Mutex
+	sftpClient   *sftp.Client
+	chClosed     chan struct{} // Close 때 닫힌다 (keepalive 루프 종료용)
+	onceClose    sync.Once
+	onceAgent    sync.Once // 에이전트 전달 채널 처리기는 연결마다 한 번만 등록한다 (D111)
+	errAgent     error     // onceAgent 의 결과
 }
 
 // Close 는 대상과 모든 점프 연결을 닫는다 (protocols.md §2.4). 두 번 불러도 안전하다.
@@ -107,7 +109,7 @@ func Connect(tgt *Target, store HostKeyStore, prompt Prompter, notice func(strin
 	client, errHandshake := handshake(conn, addr, config)
 	if errHandshake == nil {
 		rememberWorking(tgt, szUsername, asked)
-		return &Conn{Client: client, Hops: hops, Username: szUsername, Asked: *asked, chClosed: make(chan struct{})}, nil
+		return &Conn{Client: client, Hops: hops, Username: szUsername, Asked: *asked, RejectedKeys: pWatch.rejectedKeys(), chClosed: make(chan struct{})}, nil
 	}
 	if !isAuthFailure(errHandshake) {
 		_ = conn.Close()
@@ -136,7 +138,7 @@ func Connect(tgt *Target, store HostKeyStore, prompt Prompter, notice func(strin
 		client, errPw := handshake(nextConn, addr, cfgPw)
 		if errPw == nil {
 			rememberWorking(tgt, szUsername, asked)
-			return &Conn{Client: client, Hops: hops, Username: szUsername, Asked: *asked, chClosed: make(chan struct{})}, nil
+			return &Conn{Client: client, Hops: hops, Username: szUsername, Asked: *asked, RejectedKeys: pWatch.rejectedKeys(), chClosed: make(chan struct{})}, nil
 		}
 		if !isAuthFailure(errPw) {
 			closeHops(hops)
```

### D.6 `internal/sshconn/keydiag.go` — 새 파일: 진단 명령·해석·문구 (D216)

- `G_cszKeyDiagCommand`(명령), `g_durKeyDiag`(5초, 시험에서 바꿈)
- `(*Conn).DiagnoseRejectedKeys()` — `RejectedKeys` 가 없으면 빈 글자, `OutputTimeout`(exec.go, D180 과 같은 별개 채널) 실패·빈 출력·`@@END` 없음도 빈 글자
- `parseKeyDiag` — 표지 줄로 나눠 읽기. `@@LS` 는 "경로 줄 + ls 줄(또는 none)" 쌍, `@@LBL` 은 콜론이 2개 이상인 칸을 레이블로, `@@CONF` 는 키워드 소문자 + 처음 값(옛 이름 → 새 이름)
- `diagnoseKeyOutput` — §B.2 표의 순서
- `algorithmsAllow`·`matchAnyPattern`(`path.Match`)·`readableAlgorithms`·`algorithmName`·`rsaBits`·`DescribeKey(s)`·`shortHome`

```diff
diff --git a/cli-manager-cr/internal/sshconn/keydiag.go b/cli-manager-cr/internal/sshconn/keydiag.go
new file mode 100644
index 0000000..f27dacd
--- /dev/null
+++ b/cli-manager-cr/internal/sshconn/keydiag.go
@@ -0,0 +1,410 @@
+package sshconn
+
+import (
+	"crypto/rsa"
+	"path"
+	"strconv"
+	"strings"
+	"time"
+
+	"dariterm/internal/i18n"
+
+	"golang.org/x/crypto/ssh"
+)
+
+// SSH 키 로그인이 거부돼 비밀번호로 들어간 뒤, 서버에서 거부 원인을 찾아 해결 방법과 함께 알린다
+// (protocols.md §2.2 "로그인 뒤 원인 진단", D216).
+//
+// SSH 표준은 서버가 키를 거부한 이유를 클라이언트에 알려 주지 않는다. 그래서 비밀번호로 로그인한 연결에서
+// 터미널과 별개의 exec 채널로 **일반 사용자 권한으로 읽을 수 있는 것만** 읽어 원인을 고른다:
+//   - 서버가 받는 키 종류(PubkeyAcceptedAlgorithms)·RSA 최소 크기(RequiredRSASize) — sshd 설정은 보통 root 만 읽지만,
+//     RHEL 계열의 암호 정책 파일(/etc/crypto-policies/back-ends/opensshserver.config)은 누구나 읽는다.
+//   - ~/.ssh/authorized_keys 에 보낸 키의 지문이 있는지
+//   - 홈·~/.ssh·authorized_keys 의 권한(다른 사용자가 쓸 수 있으면 sshd 가 무시한다)·소유자
+//   - SELinux 가 켜져 있으면 ~/.ssh·authorized_keys 의 레이블(ssh_home_t 가 아니면 sshd 가 읽지 못한다)
+
+// G_cszKeyDiagCommand 는 진단에 읽을 것들을 표지 줄(@@…)로 나눠 내보내는 명령이다.
+//   - 사용자의 로그인 셸이 무엇이든(bash·zsh·csh·fish) 바깥을 sh -c '…' 한 줄로 감싼다.
+//     안에는 작은따옴표·느낌표(csh 기록 치환)·줄바꿈을 쓰지 않는다.
+//   - 실패해도 다음 항목으로 넘어간다(없는 파일·명령은 오류를 버린다).
+const G_cszKeyDiagCommand = `sh -c '` +
+	`f="$HOME/.ssh/authorized_keys"; ` +
+	`echo "@@UID"; id -u; ` +
+	`echo "@@HOME"; echo "$HOME"; ` +
+	`echo "@@AK"; if [ -f "$f" ]; then echo present; cat "$f" 2>/dev/null; else echo missing; fi; ` +
+	`echo "@@LS"; for p in "$HOME" "$HOME/.ssh" "$f"; do echo "$p"; ls -ldn "$p" 2>/dev/null || echo none; done; ` +
+	`echo "@@SE"; getenforce 2>/dev/null; ` +
+	`echo "@@LBL"; for p in "$HOME/.ssh" "$f"; do ls -Zd "$p" 2>/dev/null; done; ` +
+	`echo "@@CONF"; for c in /etc/ssh/sshd_config.d/*.conf /etc/ssh/sshd_config /etc/crypto-policies/back-ends/opensshserver.config; do ` +
+	`if [ -r "$c" ]; then grep -iE "^(PubkeyAcceptedAlgorithms|PubkeyAcceptedKeyTypes|RequiredRSASize)[[:space:]]" "$c" 2>/dev/null; fi; done; ` +
+	`echo "@@END"'`
+
+// g_durKeyDiag 는 진단 명령의 시한이다. 넘으면 진단 없이 넘어간다(로그인은 그대로).
+var g_durKeyDiag = 5 * time.Second
+
+// 진단 결과의 종류.
+const (
+	g_cszKeyDiagType          = "type"          // 서버 정책이 이 키 종류를 받지 않음
+	g_cszKeyDiagRsaSize       = "rsaSize"       // RSA 키가 서버의 최소 크기보다 작음
+	g_cszKeyDiagNoFile        = "noFile"        // ~/.ssh/authorized_keys 가 없음
+	g_cszKeyDiagNotRegistered = "notRegistered" // authorized_keys 에 이 키가 없음
+	g_cszKeyDiagPerm          = "perm"          // 홈·~/.ssh·authorized_keys 를 다른 사용자가 쓸 수 있음
+	g_cszKeyDiagOwner         = "owner"         // 소유자가 로그인 사용자(또는 root)가 아님
+	g_cszKeyDiagSelinux       = "selinux"       // SELinux 레이블이 ssh_home_t 가 아님
+	g_cszKeyDiagUnknown       = "unknown"       // 읽을 수 있는 것으로는 원인을 찾지 못함
+)
+
+// keyDiagFinding 은 진단 결과 하나다.
+type keyDiagFinding struct {
+	Kind    string
+	Key     ssh.PublicKey
+	Allowed string // type: 서버가 받는 키(사람이 읽는 이름)
+	MinBits int    // rsaSize
+	Bits    int    // rsaSize
+	Path    string // perm·owner·selinux: ~ 로 줄인 경로
+	Mode    string // perm: ls 의 권한 글자
+	Owner   string // owner: 숫자 uid
+	Label   string // selinux
+}
+
+// DiagnoseRejectedKeys 는 키가 거부돼 비밀번호로 로그인한 연결이면 서버에서 원인을 찾아 터미널에 보일 안내 한 줄을 돌려준다.
+// 거부된 키가 없거나(키로 들어왔거나 키 로그인을 하려던 접속이 아님), 명령을 못 돌렸으면(채널 거부·시간 초과) 빈 글자.
+func (pConn *Conn) DiagnoseRejectedKeys() string {
+	if pConn == nil || len(pConn.RejectedKeys) == 0 {
+		return ""
+	}
+	bOut, errRun := pConn.OutputTimeout(G_cszKeyDiagCommand, g_durKeyDiag)
+	if errRun != nil || len(bOut) == 0 {
+		return ""
+	}
+	finding, bOk := diagnoseKeyOutput(string(bOut), pConn.RejectedKeys)
+	if !bOk {
+		return ""
+	}
+	return finding.message(pConn.Username)
+}
+
+// keyDiagInput 은 진단 명령의 출력을 나눈 것이다.
+type keyDiagInput struct {
+	szUid      string
+	szHome     string
+	bAkPresent bool
+	bAkSeen    bool            // @@AK 를 읽었다
+	mAkFps     map[string]bool // authorized_keys 의 지문
+	slLs       []lsEntry       // 홈·~/.ssh·authorized_keys 순
+	bSelinux   bool            // getenforce = Enforcing
+	slLabels   []labelEntry
+	mConf      map[string]string // 소문자 키워드 → 첫 값
+	bEnd       bool
+}
+
+type lsEntry struct {
+	szPath  string
+	szMode  string // 예: drwx------.
+	szOwner string // 숫자 uid
+	bExists bool
+}
+
+type labelEntry struct {
+	szPath  string
+	szLabel string
+}
+
+// parseKeyDiag 는 G_cszKeyDiagCommand 의 출력을 읽는다.
+func parseKeyDiag(szOut string) keyDiagInput {
+	in := keyDiagInput{mAkFps: map[string]bool{}, mConf: map[string]string{}}
+	szSection := ""
+	var szLsPath string
+	bAkFirst := false
+	for _, szRaw := range strings.Split(strings.ReplaceAll(szOut, "\r\n", "\n"), "\n") {
+		szLine := strings.TrimRight(szRaw, "\r")
+		if strings.HasPrefix(szLine, "@@") {
+			szSection = strings.TrimSpace(szLine[2:])
+			bAkFirst = szSection == "AK"
+			if szSection == "END" {
+				in.bEnd = true
+			}
+			continue
+		}
+		szTrim := strings.TrimSpace(szLine)
+		switch szSection {
+		case "UID":
+			if szTrim != "" && in.szUid == "" {
+				in.szUid = szTrim
+			}
+		case "HOME":
+			if szTrim != "" && in.szHome == "" {
+				in.szHome = szTrim
+			}
+		case "AK":
+			if bAkFirst {
+				bAkFirst = false
+				in.bAkSeen = true
+				in.bAkPresent = szTrim == "present"
+				continue
+			}
+			if szTrim == "" || strings.HasPrefix(szTrim, "#") {
+				continue
+			}
+			if pub, _, _, _, errParse := ssh.ParseAuthorizedKey([]byte(szTrim)); errParse == nil {
+				in.mAkFps[ssh.FingerprintSHA256(pub)] = true
+			}
+		case "LS":
+			if szTrim == "" {
+				continue
+			}
+			if szLsPath == "" {
+				szLsPath = szTrim
+				continue
+			}
+			entry := lsEntry{szPath: szLsPath}
+			if szTrim != "none" {
+				if slFields := strings.Fields(szTrim); len(slFields) >= 3 {
+					entry.szMode, entry.szOwner, entry.bExists = slFields[0], slFields[2], true
+				}
+			}
+			in.slLs = append(in.slLs, entry)
+			szLsPath = ""
+		case "SE":
+			if strings.EqualFold(szTrim, "Enforcing") {
+				in.bSelinux = true
+			}
+		case "LBL":
+			if slFields := strings.Fields(szTrim); len(slFields) >= 2 {
+				entry := labelEntry{szPath: slFields[len(slFields)-1]}
+				for _, szField := range slFields[:len(slFields)-1] {
+					if strings.Count(szField, ":") >= 2 {
+						entry.szLabel = szField
+					}
+				}
+				if entry.szLabel != "" {
+					in.slLabels = append(in.slLabels, entry)
+				}
+			}
+		case "CONF":
+			slFields := strings.Fields(szTrim)
+			if len(slFields) < 2 {
+				continue
+			}
+			szKey := strings.ToLower(slFields[0])
+			if szKey == "pubkeyacceptedkeytypes" { // 옛 이름
+				szKey = "pubkeyacceptedalgorithms"
+			}
+			if _, bSeen := in.mConf[szKey]; !bSeen { // sshd 는 처음 읽은 값을 쓴다
+				in.mConf[szKey] = strings.Join(slFields[1:], " ")
+			}
+		}
+	}
+	return in
+}
+
+// diagnoseKeyOutput 은 진단 출력과 거부된 키로 원인을 고른다. 출력이 끝까지 오지 않았으면 false.
+// 키가 여럿이면(에이전트) 첫 키(계정의 키가 먼저다)로 본다.
+func diagnoseKeyOutput(szOut string, slKeys []ssh.PublicKey) (keyDiagFinding, bool) {
+	in := parseKeyDiag(szOut)
+	if !in.bEnd || len(slKeys) == 0 {
+		return keyDiagFinding{}, false
+	}
+	key := slKeys[0]
+	finding := keyDiagFinding{Key: key}
+	// 1) 서버 정책이 이 키 종류·크기를 받지 않는다 — 등록돼 있어도 안 된다.
+	if szList, bOk := in.mConf["pubkeyacceptedalgorithms"]; bOk && !algorithmsAllow(szList, keyAlgorithms(key)) {
+		finding.Kind = g_cszKeyDiagType
+		finding.Allowed = readableAlgorithms(szList, in.mConf["requiredrsasize"])
+		return finding, true
+	}
+	if iBits := rsaBits(key); iBits > 0 {
+		if iMin, errAtoi := strconv.Atoi(strings.TrimSpace(in.mConf["requiredrsasize"])); errAtoi == nil && iBits < iMin {
+			finding.Kind, finding.MinBits, finding.Bits = g_cszKeyDiagRsaSize, iMin, iBits
+			return finding, true
+		}
+	}
+	// 2) 등록돼 있지 않다.
+	if in.bAkSeen && !in.bAkPresent {
+		finding.Kind = g_cszKeyDiagNoFile
+		return finding, true
+	}
+	if in.bAkSeen && !in.mAkFps[ssh.FingerprintSHA256(key)] {
+		finding.Kind = g_cszKeyDiagNotRegistered
+		return finding, true
+	}
+	// 3) 등록돼 있는데 sshd 가 파일을 쓰지 못한다: 권한·소유자 → SELinux.
+	for _, entry := range in.slLs {
+		if !entry.bExists {
+			continue
+		}
+		if len(entry.szMode) >= 9 && (entry.szMode[5] == 'w' || entry.szMode[8] == 'w') {
+			finding.Kind, finding.Path, finding.Mode = g_cszKeyDiagPerm, shortHome(entry.szPath, in.szHome), entry.szMode
+			return finding, true
+		}
+		if in.szUid != "" && entry.szOwner != in.szUid && entry.szOwner != "0" {
+			finding.Kind, finding.Path, finding.Owner = g_cszKeyDiagOwner, shortHome(entry.szPath, in.szHome), entry.szOwner
+			return finding, true
+		}
+	}
+	if in.bSelinux {
+		for _, entry := range in.slLabels {
+			if !strings.Contains(entry.szLabel, ":ssh_home_t:") {
+				finding.Kind, finding.Path, finding.Label = g_cszKeyDiagSelinux, shortHome(entry.szPath, in.szHome), entry.szLabel
+				return finding, true
+			}
+		}
+	}
+	finding.Kind = g_cszKeyDiagUnknown
+	return finding, true
+}
+
+// message 는 진단 결과를 터미널 안내 한 줄로 만든다.
+func (finding keyDiagFinding) message(szUser string) string {
+	szKey := DescribeKey(finding.Key)
+	switch finding.Kind {
+	case g_cszKeyDiagType:
+		return i18n.T("be.ssh.keyDiagType", "type", algorithmName(finding.Key.Type()), "allowed", finding.Allowed)
+	case g_cszKeyDiagRsaSize:
+		return i18n.T("be.ssh.keyDiagRsaSize", "min", finding.MinBits, "bits", finding.Bits)
+	case g_cszKeyDiagNoFile:
+		return i18n.T("be.ssh.keyDiagNoFile", "key", szKey)
+	case g_cszKeyDiagNotRegistered:
+		return i18n.T("be.ssh.keyDiagNotRegistered", "key", szKey)
+	case g_cszKeyDiagPerm:
+		return i18n.T("be.ssh.keyDiagPerm", "path", finding.Path, "mode", finding.Mode)
+	case g_cszKeyDiagOwner:
+		return i18n.T("be.ssh.keyDiagOwner", "path", finding.Path, "owner", finding.Owner, "user", szUser)
+	case g_cszKeyDiagSelinux:
+		return i18n.T("be.ssh.keyDiagSelinux", "path", finding.Path, "label", finding.Label)
+	}
+	return i18n.T("be.ssh.keyDiagUnknown", "key", szKey)
+}
+
+// keyAlgorithms 는 이 키로 서명할 수 있는 방식들이다 (서버의 PubkeyAcceptedAlgorithms 와 견준다).
+func keyAlgorithms(pub ssh.PublicKey) []string {
+	if pub.Type() == ssh.KeyAlgoRSA {
+		return []string{ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256, ssh.KeyAlgoRSA}
+	}
+	return []string{pub.Type()}
+}
+
+// algorithmsAllow 는 sshd 의 방식 목록(쉼표, * ? 패턴)이 이 키의 방식 중 하나라도 받는지다.
+// 목록이 +(기본에 더함)·^(앞에 붙임)로 시작하면 기본 목록을 모르니 받는다고 본다. -(기본에서 뺌)이면 모두 빠질 때만 받지 않는다.
+func algorithmsAllow(szList string, slAlgos []string) bool {
+	szList = strings.TrimSpace(szList)
+	if szList == "" || strings.HasPrefix(szList, "+") || strings.HasPrefix(szList, "^") {
+		return true
+	}
+	if strings.HasPrefix(szList, "-") {
+		for _, szAlgo := range slAlgos {
+			if !matchAnyPattern(szList[1:], szAlgo) {
+				return true
+			}
+		}
+		return false
+	}
+	for _, szAlgo := range slAlgos {
+		if matchAnyPattern(szList, szAlgo) {
+			return true
+		}
+	}
+	return false
+}
+
+func matchAnyPattern(szList string, szAlgo string) bool {
+	for _, szPattern := range strings.Split(szList, ",") {
+		szPattern = strings.TrimSpace(szPattern)
+		if szPattern == "" || strings.HasPrefix(szPattern, "!") {
+			continue
+		}
+		if bMatch, _ := path.Match(szPattern, szAlgo); bMatch {
+			return true
+		}
+	}
+	return false
+}
+
+// readableAlgorithms 는 sshd 의 방식 목록을 사람이 읽는 키 이름으로 바꾼다 (같은 이름은 한 번). 예: "ECDSA P-384, ECDSA P-521, RSA ≥3072".
+func readableAlgorithms(szList string, szRsaMin string) string {
+	var slNames []string
+	mSeen := map[string]bool{}
+	for _, szAlgo := range strings.Split(strings.TrimLeft(strings.TrimSpace(szList), "+-^"), ",") {
+		szAlgo = strings.TrimSpace(szAlgo)
+		if szAlgo == "" || strings.HasPrefix(szAlgo, "!") {
+			continue
+		}
+		szName := algorithmName(szAlgo)
+		if szName == "RSA" {
+			if iMin, errAtoi := strconv.Atoi(strings.TrimSpace(szRsaMin)); errAtoi == nil && iMin > 0 {
+				szName = "RSA ≥" + strconv.Itoa(iMin)
+			}
+		}
+		if !mSeen[szName] {
+			mSeen[szName] = true
+			slNames = append(slNames, szName)
+		}
+	}
+	return strings.Join(slNames, ", ")
+}
+
+// algorithmName 은 서명 방식의 사람이 읽는 키 이름이다. 모르는 것은 그대로.
+func algorithmName(szAlgo string) string {
+	switch {
+	case szAlgo == ssh.KeyAlgoED25519:
+		return "ED25519"
+	case szAlgo == ssh.KeyAlgoRSA || strings.HasPrefix(szAlgo, "rsa-sha2-"):
+		return "RSA"
+	case strings.HasPrefix(szAlgo, "ecdsa-sha2-nistp"):
+		return "ECDSA P-" + strings.TrimPrefix(szAlgo, "ecdsa-sha2-nistp")
+	case szAlgo == ssh.KeyAlgoDSA:
+		return "DSA"
+	}
+	return szAlgo
+}
+
+// rsaBits 는 RSA 키의 비트 수다. RSA 가 아니면 0.
+func rsaBits(pub ssh.PublicKey) int {
+	if pub.Type() != ssh.KeyAlgoRSA {
+		return 0
+	}
+	if crypto, bOk := pub.(ssh.CryptoPublicKey); bOk {
+		if rsaPub, bRsa := crypto.CryptoPublicKey().(*rsa.PublicKey); bRsa {
+			return rsaPub.N.BitLen()
+		}
+	}
+	return 0
+}
+
+// DescribeKey 는 공개 키를 사람이 읽는 한 줄로 쓴다. 예: "RSA 4096 SHA256:Et/U…", "ED25519 SHA256:RIlI…".
+func DescribeKey(pub ssh.PublicKey) string {
+	if pub == nil {
+		return ""
+	}
+	szName := algorithmName(pub.Type())
+	if iBits := rsaBits(pub); iBits > 0 {
+		szName += " " + strconv.Itoa(iBits)
+	}
+	return szName + " " + ssh.FingerprintSHA256(pub)
+}
+
+// DescribeKeys 는 여러 키를 ", " 로 잇는다(최대 3개, 넘으면 " 외 N개" 대신 "…").
+func DescribeKeys(slKeys []ssh.PublicKey) string {
+	var slParts []string
+	for iIdx, pub := range slKeys {
+		if iIdx == 3 {
+			slParts = append(slParts, "…")
+			break
+		}
+		slParts = append(slParts, DescribeKey(pub))
+	}
+	return strings.Join(slParts, ", ")
+}
+
+// shortHome 은 홈 경로를 ~ 로 줄인다.
+func shortHome(szPath string, szHome string) string {
+	if szHome != "" && szHome != "/" {
+		if szPath == szHome {
+			return "~"
+		}
+		if strings.HasPrefix(szPath, szHome+"/") {
+			return "~" + szPath[len(szHome):]
+		}
+	}
+	return szPath
+}
```

### D.7 `internal/sshconn/keydiag_test.go` — 새 파일: 시험 13개 (D216)

출력 모양은 2026-12-07 실서버(181)에서 일반 사용자로 읽은 것과 같다(`diagOut` 이 만든다). `TestKeyDiagNoExecIsSilent` 는 exec 를 주지 않는 시험 서버(keywatch_test.go 의 `keyServer`)로, 진단 없이 3초 안에 끝나는지 본다.

```diff
diff --git a/cli-manager-cr/internal/sshconn/keydiag_test.go b/cli-manager-cr/internal/sshconn/keydiag_test.go
new file mode 100644
index 0000000..7aa5ec1
--- /dev/null
+++ b/cli-manager-cr/internal/sshconn/keydiag_test.go
@@ -0,0 +1,278 @@
+package sshconn
+
+import (
+	"crypto/rand"
+	"crypto/rsa"
+	"strings"
+	"testing"
+	"time"
+
+	"dariterm/internal/i18n"
+
+	"golang.org/x/crypto/ssh"
+)
+
+// 키가 거부돼 비밀번호로 들어간 뒤 서버에서 원인을 찾는다 (D216, protocols.md §2.2).
+// 출력 모양은 2026-12-07 실서버(Rocky 9.5, crypto policy FIPS:OSPP)에서 일반 사용자로 읽은 것과 같다.
+
+func rsaPub(t *testing.T, iBits int) ssh.PublicKey {
+	t.Helper()
+	key, errGen := rsa.GenerateKey(rand.Reader, iBits)
+	if errGen != nil {
+		t.Fatal(errGen)
+	}
+	pub, errPub := ssh.NewPublicKey(&key.PublicKey)
+	if errPub != nil {
+		t.Fatal(errPub)
+	}
+	return pub
+}
+
+// diagOut 은 진단 명령의 출력이다. ak 는 authorized_keys 에 든 키(nil 이면 파일 없음), 나머지는 바꿀 부분.
+type diagOut struct {
+	ak       []ssh.PublicKey
+	sshMode  string // ~/.ssh 의 권한 글자
+	akOwner  string // authorized_keys 의 uid
+	label    string // authorized_keys 의 SELinux 레이블
+	selinux  string
+	conf     string // @@CONF 아래 줄들
+	noEnd    bool
+	noAkFile bool
+}
+
+func (d diagOut) String() string {
+	if d.sshMode == "" {
+		d.sshMode = "drwx------."
+	}
+	if d.akOwner == "" {
+		d.akOwner = "1001"
+	}
+	if d.label == "" {
+		d.label = "unconfined_u:object_r:ssh_home_t:s0"
+	}
+	var sb strings.Builder
+	sb.WriteString("@@UID\n1001\n@@HOME\n/home/mds\n@@AK\n")
+	if d.noAkFile {
+		sb.WriteString("missing\n")
+	} else {
+		sb.WriteString("present\n")
+		for _, pub := range d.ak {
+			sb.WriteString(strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub))) + " nable@pc\n")
+		}
+	}
+	sb.WriteString("@@LS\n/home/mds\ndrwx------. 16 1001 1002 4096 Dec  7 00:46 /home/mds\n")
+	sb.WriteString("/home/mds/.ssh\n" + d.sshMode + "  2 1001 1002 4096 Dec  7 00:45 /home/mds/.ssh\n")
+	if d.noAkFile {
+		sb.WriteString("/home/mds/.ssh/authorized_keys\nnone\n")
+	} else {
+		sb.WriteString("/home/mds/.ssh/authorized_keys\n-rw-------.  1 " + d.akOwner + " 1002 105 Dec  7 00:46 /home/mds/.ssh/authorized_keys\n")
+	}
+	sb.WriteString("@@SE\n" + d.selinux + "\n@@LBL\nunconfined_u:object_r:ssh_home_t:s0 /home/mds/.ssh\n")
+	if !d.noAkFile {
+		sb.WriteString(d.label + " /home/mds/.ssh/authorized_keys\n")
+	}
+	sb.WriteString("@@CONF\n" + d.conf)
+	if !d.noEnd {
+		sb.WriteString("@@END\n")
+	}
+	return sb.String()
+}
+
+const g_szFipsConf = "PubkeyAcceptedAlgorithms ecdsa-sha2-nistp384,ecdsa-sha2-nistp521,rsa-sha2-256,rsa-sha2-512\nRequiredRSASize 3072\n"
+
+func mustDiag(t *testing.T, szOut string, key ssh.PublicKey) keyDiagFinding {
+	t.Helper()
+	finding, bOk := diagnoseKeyOutput(szOut, []ssh.PublicKey{key})
+	if !bOk {
+		t.Fatal("진단 결과가 있어야 함")
+	}
+	return finding
+}
+
+// 2026-12-07 첫 원인: FIPS:OSPP 정책이 ED25519 를 받지 않는다 — 등록돼 있어도.
+func TestKeyDiagTypeNotAllowed(t *testing.T) {
+	_, pub := newEd25519(t)
+	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, selinux: "Enforcing", conf: g_szFipsConf}.String(), pub)
+	if finding.Kind != g_cszKeyDiagType || finding.Allowed != "ECDSA P-384, ECDSA P-521, RSA ≥3072" {
+		t.Fatalf("결과 = %+v", finding)
+	}
+	szMsg := finding.message("mds")
+	if szMsg != i18n.T("be.ssh.keyDiagType", "type", "ED25519", "allowed", "ECDSA P-384, ECDSA P-521, RSA ≥3072") ||
+		!strings.Contains(szMsg, "이 서버는 ED25519 키를 받지 않습니다") || !strings.Contains(szMsg, "SSH 키 만들기") {
+		t.Fatalf("안내 = %s", szMsg)
+	}
+}
+
+// RSA 는 서버의 최소 크기보다 작으면 안 된다.
+func TestKeyDiagRsaTooSmall(t *testing.T) {
+	pub := rsaPub(t, 2048)
+	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, conf: g_szFipsConf}.String(), pub)
+	if finding.Kind != g_cszKeyDiagRsaSize || finding.MinBits != 3072 || finding.Bits != 2048 {
+		t.Fatalf("결과 = %+v", finding)
+	}
+}
+
+// 2026-12-07 두 번째 원인: RSA 키(종류는 통과)가 authorized_keys 에 없다.
+func TestKeyDiagNotRegistered(t *testing.T) {
+	pub := rsaPub(t, 3072)
+	_, other := newEd25519(t)
+	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{other}, conf: g_szFipsConf}.String(), pub)
+	if finding.Kind != g_cszKeyDiagNotRegistered {
+		t.Fatalf("결과 = %+v", finding)
+	}
+	szMsg := finding.message("mds")
+	if !strings.Contains(szMsg, "RSA 3072 "+ssh.FingerprintSHA256(pub)) || !strings.Contains(szMsg, "공개 키를 이 서버에 등록") {
+		t.Fatalf("안내 = %s", szMsg)
+	}
+}
+
+func TestKeyDiagNoFile(t *testing.T) {
+	_, pub := newEd25519(t)
+	if finding := mustDiag(t, diagOut{noAkFile: true}.String(), pub); finding.Kind != g_cszKeyDiagNoFile {
+		t.Fatalf("결과 = %+v", finding)
+	}
+}
+
+// 등록돼 있는데 ~/.ssh 를 그룹이 쓸 수 있다 → sshd(StrictModes)가 무시.
+func TestKeyDiagPermission(t *testing.T) {
+	_, pub := newEd25519(t)
+	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, sshMode: "drwxrwxr-x."}.String(), pub)
+	if finding.Kind != g_cszKeyDiagPerm || finding.Path != "~/.ssh" || finding.Mode != "drwxrwxr-x." {
+		t.Fatalf("결과 = %+v", finding)
+	}
+	if szMsg := finding.message("mds"); !strings.Contains(szMsg, "chmod go-w ~/.ssh") {
+		t.Fatalf("안내 = %s", szMsg)
+	}
+}
+
+// 소유자가 로그인 사용자도 root 도 아니다. root 소유는 sshd 가 받으므로 문제 삼지 않는다.
+func TestKeyDiagOwner(t *testing.T) {
+	_, pub := newEd25519(t)
+	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, akOwner: "1005"}.String(), pub)
+	if finding.Kind != g_cszKeyDiagOwner || finding.Path != "~/.ssh/authorized_keys" || finding.Owner != "1005" {
+		t.Fatalf("결과 = %+v", finding)
+	}
+	if szMsg := finding.message("mds"); !strings.Contains(szMsg, "sudo chown mds ~/.ssh/authorized_keys") {
+		t.Fatalf("안내 = %s", szMsg)
+	}
+	if finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, akOwner: "0"}.String(), pub); finding.Kind != g_cszKeyDiagUnknown {
+		t.Fatalf("root 소유는 문제가 아님: %+v", finding)
+	}
+}
+
+// SELinux 가 켜져 있고 레이블이 ssh_home_t 가 아니다(파일을 직접 만들거나 옮긴 경우).
+func TestKeyDiagSelinuxLabel(t *testing.T) {
+	_, pub := newEd25519(t)
+	out := diagOut{ak: []ssh.PublicKey{pub}, selinux: "Enforcing", label: "unconfined_u:object_r:user_home_t:s0"}
+	finding := mustDiag(t, out.String(), pub)
+	if finding.Kind != g_cszKeyDiagSelinux || finding.Path != "~/.ssh/authorized_keys" {
+		t.Fatalf("결과 = %+v", finding)
+	}
+	if szMsg := finding.message("mds"); !strings.Contains(szMsg, "restorecon -Rv ~/.ssh") {
+		t.Fatalf("안내 = %s", szMsg)
+	}
+	out.selinux = "Permissive"
+	if finding := mustDiag(t, out.String(), pub); finding.Kind != g_cszKeyDiagUnknown {
+		t.Fatalf("SELinux 가 꺼져 있으면 레이블은 보지 않는다: %+v", finding)
+	}
+}
+
+// 읽을 수 있는 것으로는 원인을 찾지 못함 → 서버 기록을 보라고 안내.
+func TestKeyDiagUnknown(t *testing.T) {
+	_, pub := newEd25519(t)
+	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, selinux: "Enforcing"}.String(), pub)
+	if finding.Kind != g_cszKeyDiagUnknown {
+		t.Fatalf("결과 = %+v", finding)
+	}
+	if szMsg := finding.message("mds"); !strings.Contains(szMsg, "/var/log/secure") {
+		t.Fatalf("안내 = %s", szMsg)
+	}
+}
+
+// 출력이 끝(@@END)까지 오지 않았으면 판단하지 않는다.
+func TestKeyDiagIncompleteOutput(t *testing.T) {
+	_, pub := newEd25519(t)
+	if _, bOk := diagnoseKeyOutput(diagOut{noEnd: true}.String(), []ssh.PublicKey{pub}); bOk {
+		t.Fatal("끝까지 오지 않은 출력으로 판단하면 안 됨")
+	}
+	if _, bOk := diagnoseKeyOutput("", []ssh.PublicKey{pub}); bOk {
+		t.Fatal("빈 출력")
+	}
+}
+
+// sshd 방식 목록: 패턴·+·^·- 와 옛 이름 PubkeyAcceptedKeyTypes, 처음 읽은 값.
+func TestKeyDiagAlgorithmList(t *testing.T) {
+	slEd := []string{ssh.KeyAlgoED25519}
+	slRsa := []string{ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256, ssh.KeyAlgoRSA}
+	cases := []struct {
+		szList string
+		slAlgo []string
+		bWant  bool
+	}{
+		{"ecdsa-sha2-nistp384,rsa-sha2-512", slEd, false},
+		{"ecdsa-sha2-nistp384,rsa-sha2-512", slRsa, true},
+		{"ssh-ed25519*,rsa-sha2-*", slEd, true},
+		{"+ssh-dss", slEd, true},
+		{"^ssh-ed25519", slEd, true},
+		{"-ssh-ed25519", slEd, false},
+		{"-ssh-rsa", slRsa, true},
+		{"", slEd, true},
+	}
+	for _, c := range cases {
+		if bGot := algorithmsAllow(c.szList, c.slAlgo); bGot != c.bWant {
+			t.Errorf("algorithmsAllow(%q, %v) = %v", c.szList, c.slAlgo, bGot)
+		}
+	}
+	_, pub := newEd25519(t)
+	szConf := "PubkeyAcceptedKeyTypes ssh-ed25519\nPubkeyAcceptedAlgorithms rsa-sha2-512\n"
+	if finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, conf: szConf}.String(), pub); finding.Kind != g_cszKeyDiagUnknown {
+		t.Fatalf("옛 이름의 처음 값(ED25519 허용)을 써야 함: %+v", finding)
+	}
+}
+
+// 진단 명령은 어떤 로그인 셸에서도 한 줄 sh -c '…' 이다: 안에 작은따옴표·느낌표(csh)·줄바꿈이 없다.
+func TestKeyDiagCommandPortable(t *testing.T) {
+	szInner := strings.TrimSuffix(strings.TrimPrefix(G_cszKeyDiagCommand, "sh -c '"), "'")
+	if szInner == G_cszKeyDiagCommand || strings.ContainsAny(szInner, "'!\n\r") {
+		t.Fatalf("명령 = %s", G_cszKeyDiagCommand)
+	}
+	for _, szMark := range []string{"@@UID", "@@HOME", "@@AK", "@@LS", "@@SE", "@@LBL", "@@CONF", "@@END"} {
+		if !strings.Contains(szInner, szMark) {
+			t.Fatalf("%s 가 없음", szMark)
+		}
+	}
+}
+
+func TestDescribeKey(t *testing.T) {
+	_, ed := newEd25519(t)
+	if szGot := DescribeKey(ed); szGot != "ED25519 "+ssh.FingerprintSHA256(ed) {
+		t.Fatalf("ED25519 = %s", szGot)
+	}
+	rsa3072 := rsaPub(t, 3072)
+	if szGot := DescribeKey(rsa3072); szGot != "RSA 3072 "+ssh.FingerprintSHA256(rsa3072) {
+		t.Fatalf("RSA = %s", szGot)
+	}
+	if szGot := DescribeKeys([]ssh.PublicKey{ed, ed, ed, ed}); strings.Count(szGot, "ED25519") != 3 || !strings.HasSuffix(szGot, "…") {
+		t.Fatalf("여러 키 = %s", szGot)
+	}
+}
+
+// 서버가 exec 채널을 주지 않으면(시험 서버) 진단 없이 넘어가고, 오래 기다리지 않는다.
+func TestKeyDiagNoExecIsSilent(t *testing.T) {
+	bKey, _ := newEd25519(t)
+	pSrv := &keyServer{}
+	conn, errConnect, _, _ := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
+	if errConnect != nil || len(conn.RejectedKeys) != 1 {
+		t.Fatalf("비밀번호로 들어가고 거부된 키가 있어야 함: %v %v", errConnect, conn.RejectedKeys)
+	}
+	prev := g_durKeyDiag
+	g_durKeyDiag = 2 * time.Second
+	t.Cleanup(func() { g_durKeyDiag = prev })
+	tStart := time.Now()
+	if szMsg := conn.DiagnoseRejectedKeys(); szMsg != "" {
+		t.Fatalf("명령을 못 돌렸으면 안내가 없어야 함: %s", szMsg)
+	}
+	if time.Since(tStart) > 3*time.Second {
+		t.Fatal("너무 오래 기다림")
+	}
+}
```

### D.8 `internal/sshconn/keywatch_test.go` — 기존 키 거부 시험 4개 보강 (D216)

```diff
diff --git a/cli-manager-cr/internal/sshconn/keywatch_test.go b/cli-manager-cr/internal/sshconn/keywatch_test.go
index 988f75e..aa94b29 100644
--- a/cli-manager-cr/internal/sshconn/keywatch_test.go
+++ b/cli-manager-cr/internal/sshconn/keywatch_test.go
@@ -120,17 +120,24 @@ func onlyReason(t *testing.T, prompt *fakePrompt, szWant string) {
 
 // 키를 보냈는데 서버가 받지 않음(공개 키 미등록) → 비밀번호 창에 "키 로그인 실패 + 제목 표시줄 우클릭으로 등록" 안내.
 func TestKeyRejectedReasonInPasswordDialog(t *testing.T) {
-	bKey, _ := newEd25519(t)
+	bKey, pub := newEd25519(t)
 	_, other := newEd25519(t)
 	pSrv := &keyServer{allowed: []ssh.PublicKey{other}}
-	_, errConnect, slNotices, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
+	conn, errConnect, slNotices, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
 	if errConnect != nil {
 		t.Fatal(errConnect)
 	}
-	onlyReason(t, prompt, i18n.T("be.ssh.keyRejected"))
+	onlyReason(t, prompt, i18n.T("be.ssh.keyRejected", "keys", DescribeKey(pub)))
 	if !strings.Contains(prompt.reasons[0], "공개 키를 이 서버에 등록") || !strings.Contains(prompt.reasons[0], "제목 표시줄") {
 		t.Fatalf("등록 방법(제목 표시줄 우클릭)이 있어야 함: %s", prompt.reasons[0])
 	}
+	// 보낸 키(종류·지문)를 알리고, 로그인 뒤 진단할 수 있게 거부된 키를 연결에 남긴다 (D216).
+	if !strings.Contains(prompt.reasons[0], "ED25519 "+ssh.FingerprintSHA256(pub)) {
+		t.Fatalf("보낸 키의 종류·지문이 있어야 함: %s", prompt.reasons[0])
+	}
+	if len(conn.RejectedKeys) != 1 || ssh.FingerprintSHA256(conn.RejectedKeys[0]) != ssh.FingerprintSHA256(pub) {
+		t.Fatalf("거부된 키 = %v", conn.RejectedKeys)
+	}
 	if pSrv.iKeyQueries == 0 {
 		t.Fatal("키를 서버에 보내지 않았음")
 	}
@@ -143,13 +150,13 @@ func TestKeyRejectedReasonInPasswordDialog(t *testing.T) {
 
 // 인증 방식이 password 라도 계정에 키가 있으면 키를 먼저 쓰므로 같은 안내가 나온다.
 func TestKeyRejectedWithPasswordAuthType(t *testing.T) {
-	bKey, _ := newEd25519(t)
+	bKey, pub := newEd25519(t)
 	pSrv := &keyServer{}
 	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "password"))
 	if errConnect != nil {
 		t.Fatal(errConnect)
 	}
-	onlyReason(t, prompt, i18n.T("be.ssh.keyRejected"))
+	onlyReason(t, prompt, i18n.T("be.ssh.keyRejected", "keys", DescribeKey(pub)))
 }
 
 // 서버가 키 방식을 받지 않음 → 등록 안내 없이 "이 서버는 키 로그인을 받지 않습니다".
@@ -203,10 +210,13 @@ func TestKeyPartialReason(t *testing.T) {
 func TestKeyAcceptedNoQuestion(t *testing.T) {
 	bKey, pub := newEd25519(t)
 	pSrv := &keyServer{allowed: []ssh.PublicKey{pub}}
-	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
+	conn, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
 	if errConnect != nil || prompt.asked != 0 {
 		t.Fatalf("키로 바로 들어가야 함: %v, 물은 횟수 %d", errConnect, prompt.asked)
 	}
+	if conn.RejectedKeys != nil || conn.DiagnoseRejectedKeys() != "" {
+		t.Fatalf("키로 들어오면 진단하지 않는다: %v", conn.RejectedKeys)
+	}
 }
 
 // 키 로그인을 하려던 접속이 아니면(비밀번호 방식, 키 없음) 까닭이 없다.
@@ -221,15 +231,18 @@ func TestPasswordOnlyHasNoReason(t *testing.T) {
 
 // 저장된 비밀번호로 넘어가면 창이 뜨지 않으므로 터미널에 한 줄 남긴다.
 func TestSavedPasswordFallbackNotice(t *testing.T) {
-	bKey, _ := newEd25519(t)
+	bKey, pub := newEd25519(t)
 	pSrv := &keyServer{}
 	tgt := keyTarget(pSrv.start(t), bKey, "key")
 	tgt.Password = g_szPass
-	_, errConnect, slNotices, prompt := connectKey(t, tgt)
+	conn, errConnect, slNotices, prompt := connectKey(t, tgt)
 	if errConnect != nil || prompt.asked != 0 {
 		t.Fatalf("저장된 비밀번호로 들어가야 함: %v, 물은 횟수 %d", errConnect, prompt.asked)
 	}
-	szWant := i18n.T("be.ssh.keyFallback", "name", "web-1", "reason", i18n.T("be.ssh.keyRejected"))
+	if len(conn.RejectedKeys) != 1 {
+		t.Fatalf("저장된 비밀번호로 넘어가도 거부된 키를 남긴다(D216): %v", conn.RejectedKeys)
+	}
+	szWant := i18n.T("be.ssh.keyFallback", "name", "web-1", "reason", i18n.T("be.ssh.keyRejected", "keys", DescribeKey(pub)))
 	iFound := 0
 	for _, szLine := range slNotices {
 		if szLine == szWant {
```

### D.9 `internal/app/ssh_app.go` — 셸 열기 전에 진단 (D216)

`sshDialer` 의 `dial` 안, `afterSshLogin`(물은 비밀번호 저장·접속 시각) 뒤 `OpenShellWith` 앞. `notify` 는 세션의 접속 중 안내(`DialNotice` 로 `● ` + 정보 색 + CRLF)다.

```diff
diff --git a/cli-manager-cr/internal/app/ssh_app.go b/cli-manager-cr/internal/app/ssh_app.go
index b078079..68f0c12 100644
--- a/cli-manager-cr/internal/app/ssh_app.go
+++ b/cli-manager-cr/internal/app/ssh_app.go
@@ -96,6 +96,10 @@ func (pService *Service) sshDialer(record hostRecord) (session.Dialer, func()) {
 		if allowSave {
 			pService.afterSshLogin(record, conn, notify)
 		}
+		// 키가 거부돼 비밀번호로 들어왔으면 서버에서 원인을 찾아 해결 방법과 함께 알린다(D216). 셸보다 먼저 — 서버 출력과 섞이지 않게.
+		if szDiag := conn.DiagnoseRejectedKeys(); szDiag != "" {
+			notify(szDiag)
+		}
 		shell, errShell := sshconn.OpenShellWith(conn, record.M_szTermType, 120, 32,
 			sshconn.ShellOptions{AgentForward: record.M_bAgentForward, Notice: notify})
 		if errShell != nil {
```

### D.10 문구 `locales/*.json` 10개 (D216)

언어마다 `be.ssh.keyRejected` 한 줄을 바꾸고 `be.ssh.keyFallback` 바로 뒤에 8줄을 넣는다. 메뉴 이름은 각 언어의 `key.installMenu`·`key.generate` 값과 같게 맞췄다(ko "공개 키를 이 서버에 등록…"·"SSH 키 만들기", en "Add public key to this server…"·"Create SSH key", ja "公開キーをこのサーバーに登録…"·"SSH キーを作成", zh "将公钥添加到此服务器…"·"创建 SSH 密钥", tw "將公開金鑰新增到此伺服器…"·"建立 SSH 金鑰", de "Öffentlichen Schlüssel auf diesem Server hinzufügen…"·"SSH-Schlüssel erstellen", fr "Ajouter la clé publique à ce serveur…"·"Créer une clé SSH", es "Añadir clave pública a este servidor…"·"Crear clave SSH", pt "Adicionar chave pública a este servidor…"·"Criar chave SSH", ru "Добавить открытый ключ на этот сервер…"·"Создать SSH-ключ"). 자리 표시: `keyRejected` {keys}, `keyDiagType` {type}·{allowed}, `keyDiagRsaSize` {min}·{bits}, `keyDiagNoFile`·`keyDiagNotRegistered`·`keyDiagUnknown` {key}, `keyDiagPerm` {path}·{mode}, `keyDiagOwner` {path}·{owner}·{user}, `keyDiagSelinux` {path}·{label}.

`locales/ko.json`

```diff
diff --git a/cli-manager-cr/locales/ko.json b/cli-manager-cr/locales/ko.json
index 7160b30..1d52c98 100644
--- a/cli-manager-cr/locales/ko.json
+++ b/cli-manager-cr/locales/ko.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "경유 서버를 찾을 수 없습니다",
   "be.ssh.pwSaved": "비밀번호를 암호화해 저장했습니다",
   "be.ssh.pwNotSavedKey": "이 서버는 SSH 키 계정 \"{name}\"을(를) 씁니다. 공통 계정을 지키려고 비밀번호는 저장하지 않았습니다 — 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > \"공개 키를 이 서버에 등록…\" 으로 키를 등록하면 다음부터 묻지 않습니다",
-  "be.ssh.keyRejected": "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키를 받지 않았습니다 — 서버에 이 공개 키가 등록되어 있지 않은 것 같습니다. 로그인한 뒤 SSH 창 맨 위의 제목 표시줄을 우클릭 > \"공개 키를 이 서버에 등록…\" 으로 등록하면 다음부터 키로 로그인합니다.",
+  "be.ssh.keyRejected": "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키({keys})를 받지 않았습니다. 로그인하면 서버에서 까닭을 확인해 터미널에 알려 드립니다 — 공개 키가 등록되지 않은 경우가 가장 많고, 그때는 SSH 창 맨 위의 제목 표시줄을 우클릭 > \"공개 키를 이 서버에 등록…\" 으로 등록하면 다음부터 키로 로그인합니다.",
   "be.ssh.keyNotAllowed": "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 이 서버는 키 로그인(publickey)을 받지 않습니다.",
   "be.ssh.keyMissing": "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 쓸 키가 없습니다 — 서버 편집 > 로그인에서 키 파일이나 키 계정을 고르세요.",
   "be.ssh.keyUnreadable": "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 개인 키를 읽지 못했습니다: {error}",
   "be.ssh.keyPartial": "SSH 키는 확인됐습니다. 이 서버는 키와 비밀번호를 함께 요구해 비밀번호를 한 번 더 묻습니다.",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "키 로그인 실패 까닭: 이 서버는 {type} 키를 받지 않습니다(서버가 받는 키: {allowed}). 해결: 제목 표시줄 우클릭 > \"공개 키를 이 서버에 등록…\" > [SSH 키 만들기]로 서버가 받는 종류의 키를 새로 만들어 등록하세요. 서버 정책을 바꾸려면 서버 관리자에게 요청하세요.",
+  "be.ssh.keyDiagRsaSize": "키 로그인 실패 까닭: 이 서버는 RSA 키를 {min}비트 이상만 받습니다(보낸 키 {bits}비트). 해결: 제목 표시줄 우클릭 > \"공개 키를 이 서버에 등록…\" > [SSH 키 만들기]로 RSA {min}비트 이상(4096 권장)이나 서버가 받는 다른 종류의 키를 새로 만들어 등록하세요.",
+  "be.ssh.keyDiagNoFile": "키 로그인 실패 까닭: 서버에 ~/.ssh/authorized_keys 파일이 없어 등록된 키가 없습니다(보낸 키: {key}). 해결: 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > \"공개 키를 이 서버에 등록…\" 으로 등록하세요.",
+  "be.ssh.keyDiagNotRegistered": "키 로그인 실패 까닭: 서버의 ~/.ssh/authorized_keys 에 이 키({key})가 없습니다. 해결: 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > \"공개 키를 이 서버에 등록…\" 으로 등록하세요.",
+  "be.ssh.keyDiagPerm": "키 로그인 실패 까닭: 키는 등록돼 있지만 {path} 를 다른 사용자도 쓸 수 있어({mode}) 서버(sshd)가 키를 무시합니다. 해결: 서버에서 chmod go-w {path} (~/.ssh 는 700, authorized_keys 는 600 권장).",
+  "be.ssh.keyDiagOwner": "키 로그인 실패 까닭: 키는 등록돼 있지만 {path} 의 소유자(uid {owner})가 로그인 사용자가 아니어서 서버(sshd)가 키를 무시합니다. 해결: 서버에서 sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "키 로그인 실패 까닭: 키는 등록돼 있지만 SELinux 레이블이 맞지 않아({path}: {label}) 서버(sshd)가 읽지 못합니다. 해결: 서버에서 restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "키 로그인 실패 까닭을 서버에서 찾지 못했습니다 — 키({key})는 등록돼 있고 권한도 맞습니다. 서버 관리자에게 sshd 기록(/var/log/secure 또는 /var/log/auth.log)에서 이 키를 확인해 달라고 하세요.",
   "be.ssh.pwSavedOwn": "공통 계정 \"{name}\"은(는) 그대로 두고, 이 서버 전용 비밀번호를 암호화해 저장했습니다",
   "be.ssh.pwOwnName": "{alias} 비밀번호",
   "be.cred.keyRepaired": "비밀번호 계정으로 잘못 바뀐 SSH 키 계정 {count}개를 되돌렸습니다: {names}. 설정 > 보안에서 [이름]으로 이름을 바꿀 수 있습니다",
```

`locales/en.json`

```diff
diff --git a/cli-manager-cr/locales/en.json b/cli-manager-cr/locales/en.json
index 7540627..e2eb7ce 100644
--- a/cli-manager-cr/locales/en.json
+++ b/cli-manager-cr/locales/en.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "Jump server not found",
   "be.ssh.pwSaved": "Password saved encrypted",
   "be.ssh.pwNotSavedKey": "This server uses the SSH key account \"{name}\". The password was not saved, to keep the shared account — right-click the title bar at the top of this SSH pane > \"Add public key to this server…\" to register the key, and it will not ask next time",
-  "be.ssh.keyRejected": "SSH key sign-in failed, so signing in with a password. The server did not accept this key — its public key does not seem to be registered on the server. After signing in, right-click the title bar at the top of the SSH pane > \"Add public key to this server…\" to register it, and the key will be used next time.",
+  "be.ssh.keyRejected": "SSH key sign-in failed, so signing in with a password. The server did not accept this key ({keys}). After you sign in, the cause is checked on the server and shown in the terminal — most often the public key is not registered; then right-click the title bar at the top of the SSH pane > \"Add public key to this server…\" to register it, and the key will be used next time.",
   "be.ssh.keyNotAllowed": "SSH key sign-in is not possible, so signing in with a password. This server does not accept key sign-in (publickey).",
   "be.ssh.keyMissing": "SSH key sign-in is not possible, so signing in with a password. There is no key to use — choose a key file or key account in Edit server > Login.",
   "be.ssh.keyUnreadable": "SSH key sign-in is not possible, so signing in with a password. The private key could not be read: {error}",
   "be.ssh.keyPartial": "The SSH key was accepted. This server requires both a key and a password, so it asks for the password as well.",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "Key sign-in failed because this server does not accept {type} keys (accepted: {allowed}). Fix: right-click the title bar > \"Add public key to this server…\" > [Create SSH key] to create a key of an accepted type and register it, or ask the server administrator to change the policy.",
+  "be.ssh.keyDiagRsaSize": "Key sign-in failed because this server accepts only RSA keys of {min} bits or more (the key has {bits} bits). Fix: right-click the title bar > \"Add public key to this server…\" > [Create SSH key] to create an RSA key of {min}+ bits (4096 recommended) or another accepted type and register it.",
+  "be.ssh.keyDiagNoFile": "Key sign-in failed because the server has no ~/.ssh/authorized_keys file, so no key is registered (key sent: {key}). Fix: right-click the title bar at the top of this SSH pane > \"Add public key to this server…\" to register it.",
+  "be.ssh.keyDiagNotRegistered": "Key sign-in failed because this key ({key}) is not in ~/.ssh/authorized_keys on the server. Fix: right-click the title bar at the top of this SSH pane > \"Add public key to this server…\" to register it.",
+  "be.ssh.keyDiagPerm": "Key sign-in failed: the key is registered, but {path} is writable by other users ({mode}), so the server (sshd) ignores it. Fix on the server: chmod go-w {path} (700 for ~/.ssh and 600 for authorized_keys are recommended).",
+  "be.ssh.keyDiagOwner": "Key sign-in failed: the key is registered, but {path} is owned by another user (uid {owner}), so the server (sshd) ignores it. Fix on the server: sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "Key sign-in failed: the key is registered, but its SELinux label is wrong ({path}: {label}), so the server (sshd) cannot read it. Fix on the server: restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "Could not find on the server why the key was refused — the key ({key}) is registered and the permissions are fine. Ask the server administrator to check the sshd log (/var/log/secure or /var/log/auth.log) for this key.",
   "be.ssh.pwSavedOwn": "Kept the shared account \"{name}\" and saved an encrypted password for this server only",
   "be.ssh.pwOwnName": "{alias} password",
   "be.cred.keyRepaired": "Restored {count} SSH key account(s) that had been changed into password accounts: {names}. You can rename them with [Rename] in Settings > Security",
```

`locales/ja.json`

```diff
diff --git a/cli-manager-cr/locales/ja.json b/cli-manager-cr/locales/ja.json
index aae8298..8682179 100644
--- a/cli-manager-cr/locales/ja.json
+++ b/cli-manager-cr/locales/ja.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "踏み台サーバーが見つかりません",
   "be.ssh.pwSaved": "パスワードを暗号化して保存しました",
   "be.ssh.pwNotSavedKey": "このサーバーは SSH キーアカウント「{name}」を使います。共通アカウントを守るため、パスワードは保存しませんでした — この SSH ペイン上部のタイトルバーを右クリック >「公開キーをこのサーバーに登録…」でキーを登録すると次から聞かれません",
-  "be.ssh.keyRejected": "SSH キーでのログインに失敗したため、パスワードでログインします。サーバーがこのキーを受け付けませんでした — このサーバーに公開キーが登録されていないようです。ログイン後、SSH ペイン上部のタイトルバーを右クリック >「公開キーをこのサーバーに登録…」で登録すると、次からキーでログインします。",
+  "be.ssh.keyRejected": "SSH キーでのログインに失敗したため、パスワードでログインします。サーバーがこのキー({keys})を受け付けませんでした。ログインするとサーバーで原因を確認してターミナルにお知らせします — 多くは公開キーが登録されていないためで、その場合は SSH ペイン上部のタイトルバーを右クリック >「公開キーをこのサーバーに登録…」で登録すると、次からキーでログインします。",
   "be.ssh.keyNotAllowed": "SSH キーでログインできないため、パスワードでログインします。このサーバーはキーでのログイン(publickey)を受け付けません。",
   "be.ssh.keyMissing": "SSH キーでログインできないため、パスワードでログインします。使えるキーがありません — サーバーの編集 > ログインでキーファイルかキーアカウントを選んでください。",
   "be.ssh.keyUnreadable": "SSH キーでログインできないため、パスワードでログインします。秘密キーを読み込めませんでした: {error}",
   "be.ssh.keyPartial": "SSH キーは確認されました。このサーバーはキーとパスワードの両方を求めるため、パスワードも聞かれます。",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "キーでのログインに失敗した原因: このサーバーは {type} キーを受け付けません(受け付けるキー: {allowed})。対処: タイトルバーを右クリック >「公開キーをこのサーバーに登録…」>[SSH キーを作成]で受け付けられる種類のキーを作成して登録してください。ポリシーの変更はサーバー管理者に依頼してください。",
+  "be.ssh.keyDiagRsaSize": "キーでのログインに失敗した原因: このサーバーは {min} ビット以上の RSA キーのみ受け付けます(送ったキーは {bits} ビット)。対処: タイトルバーを右クリック >「公開キーをこのサーバーに登録…」>[SSH キーを作成]で {min} ビット以上(4096 推奨)の RSA キーか、受け付けられる別の種類のキーを作成して登録してください。",
+  "be.ssh.keyDiagNoFile": "キーでのログインに失敗した原因: サーバーに ~/.ssh/authorized_keys ファイルがなく、キーが登録されていません(送ったキー: {key})。対処: この SSH ペイン上部のタイトルバーを右クリック >「公開キーをこのサーバーに登録…」で登録してください。",
+  "be.ssh.keyDiagNotRegistered": "キーでのログインに失敗した原因: サーバーの ~/.ssh/authorized_keys にこのキー({key})がありません。対処: この SSH ペイン上部のタイトルバーを右クリック >「公開キーをこのサーバーに登録…」で登録してください。",
+  "be.ssh.keyDiagPerm": "キーでのログインに失敗した原因: キーは登録されていますが、{path} が他のユーザーにも書き込み可能({mode})なため、サーバー(sshd)がキーを無視します。対処: サーバーで chmod go-w {path} (~/.ssh は 700、authorized_keys は 600 を推奨)。",
+  "be.ssh.keyDiagOwner": "キーでのログインに失敗した原因: キーは登録されていますが、{path} の所有者(uid {owner})がログインユーザーではないため、サーバー(sshd)がキーを無視します。対処: サーバーで sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "キーでのログインに失敗した原因: キーは登録されていますが、SELinux ラベルが正しくない({path}: {label})ため、サーバー(sshd)が読めません。対処: サーバーで restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "キーが拒否された原因をサーバーで見つけられませんでした — キー({key})は登録済みで、権限も正しいです。サーバー管理者に sshd のログ(/var/log/secure または /var/log/auth.log)でこのキーを確認するよう依頼してください。",
   "be.ssh.pwSavedOwn": "共通アカウント「{name}」はそのままにし、このサーバー専用のパスワードを暗号化して保存しました",
   "be.ssh.pwOwnName": "{alias} パスワード",
   "be.cred.keyRepaired": "パスワードアカウントに誤って変わった SSH キーアカウント {count} 件を元に戻しました: {names}。設定 > セキュリティの [名前] で名前を変えられます",
```

`locales/zh.json`

```diff
diff --git a/cli-manager-cr/locales/zh.json b/cli-manager-cr/locales/zh.json
index 1a2216e..1fbc31c 100644
--- a/cli-manager-cr/locales/zh.json
+++ b/cli-manager-cr/locales/zh.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "找不到跳板服务器",
   "be.ssh.pwSaved": "已加密保存密码",
   "be.ssh.pwNotSavedKey": "此服务器使用 SSH 密钥账户“{name}”。为保护公共账户,未保存密码 — 右键点击此 SSH 窗格顶部的标题栏 >“将公钥添加到此服务器…”登记密钥后,下次不再询问",
-  "be.ssh.keyRejected": "SSH 密钥登录失败,改用密码登录。服务器未接受此密钥 — 服务器上似乎没有登记此公钥。登录后右键点击 SSH 窗格顶部的标题栏 >“将公钥添加到此服务器…”进行登记,下次即可用密钥登录。",
+  "be.ssh.keyRejected": "SSH 密钥登录失败,改用密码登录。服务器不接受此密钥({keys})。登录后会在服务器上检查原因并显示在终端中 — 最常见的是未注册公钥,此时右键单击 SSH 窗格顶部的标题栏 >“将公钥添加到此服务器…”进行注册,下次即可用密钥登录。",
   "be.ssh.keyNotAllowed": "无法用 SSH 密钥登录,改用密码登录。此服务器不接受密钥登录(publickey)。",
   "be.ssh.keyMissing": "无法用 SSH 密钥登录,改用密码登录。没有可用的密钥 — 请在 编辑服务器 > 登录 中选择密钥文件或密钥账户。",
   "be.ssh.keyUnreadable": "无法用 SSH 密钥登录,改用密码登录。无法读取私钥: {error}",
   "be.ssh.keyPartial": "SSH 密钥已通过验证。此服务器同时要求密钥和密码,因此还会询问密码。",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "密钥登录失败原因: 此服务器不接受 {type} 密钥(接受的密钥: {allowed})。解决: 右键单击标题栏 >“将公钥添加到此服务器…”>[创建 SSH 密钥],创建服务器接受类型的新密钥并注册;如需更改策略,请联系服务器管理员。",
+  "be.ssh.keyDiagRsaSize": "密钥登录失败原因: 此服务器只接受 {min} 位及以上的 RSA 密钥(发送的密钥为 {bits} 位)。解决: 右键单击标题栏 >“将公钥添加到此服务器…”>[创建 SSH 密钥],创建 {min} 位及以上(推荐 4096)的 RSA 密钥或服务器接受的其他类型密钥并注册。",
+  "be.ssh.keyDiagNoFile": "密钥登录失败原因: 服务器上没有 ~/.ssh/authorized_keys 文件,未注册任何密钥(发送的密钥: {key})。解决: 右键单击此 SSH 窗格顶部的标题栏 >“将公钥添加到此服务器…”进行注册。",
+  "be.ssh.keyDiagNotRegistered": "密钥登录失败原因: 服务器的 ~/.ssh/authorized_keys 中没有此密钥({key})。解决: 右键单击此 SSH 窗格顶部的标题栏 >“将公钥添加到此服务器…”进行注册。",
+  "be.ssh.keyDiagPerm": "密钥登录失败原因: 密钥已注册,但其他用户也可写入 {path}({mode}),服务器(sshd)因此忽略该密钥。解决: 在服务器上执行 chmod go-w {path}(建议 ~/.ssh 为 700,authorized_keys 为 600)。",
+  "be.ssh.keyDiagOwner": "密钥登录失败原因: 密钥已注册,但 {path} 的所有者(uid {owner})不是登录用户,服务器(sshd)因此忽略该密钥。解决: 在服务器上执行 sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "密钥登录失败原因: 密钥已注册,但 SELinux 标签不正确({path}: {label}),服务器(sshd)无法读取。解决: 在服务器上执行 restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "未能在服务器上找到密钥被拒绝的原因 — 密钥({key})已注册且权限正确。请联系服务器管理员在 sshd 日志(/var/log/secure 或 /var/log/auth.log)中检查此密钥。",
   "be.ssh.pwSavedOwn": "保留公共账户“{name}”不变，已为此服务器单独加密保存密码",
   "be.ssh.pwOwnName": "{alias} 密码",
   "be.cred.keyRepaired": "已恢复 {count} 个被误改为密码账户的 SSH 密钥账户：{names}。可在 设置 > 安全 中用 [重命名] 重命名",
```

`locales/tw.json`

```diff
diff --git a/cli-manager-cr/locales/tw.json b/cli-manager-cr/locales/tw.json
index d61ec31..bc1f344 100644
--- a/cli-manager-cr/locales/tw.json
+++ b/cli-manager-cr/locales/tw.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "找不到跳板伺服器",
   "be.ssh.pwSaved": "已加密儲存密碼",
   "be.ssh.pwNotSavedKey": "此伺服器使用 SSH 金鑰帳戶「{name}」。為保護共用帳戶,未儲存密碼 — 在此 SSH 窗格頂端的標題列按右鍵 >「將公開金鑰新增到此伺服器…」註冊金鑰後,下次不再詢問",
-  "be.ssh.keyRejected": "SSH 金鑰登入失敗,改用密碼登入。伺服器未接受此金鑰 — 伺服器上似乎沒有登記此公開金鑰。登入後在 SSH 窗格頂端的標題列按右鍵 >「將公開金鑰新增到此伺服器…」登記,下次即可用金鑰登入。",
+  "be.ssh.keyRejected": "SSH 金鑰登入失敗,改用密碼登入。伺服器不接受此金鑰({keys})。登入後會在伺服器上檢查原因並顯示在終端機中 — 最常見的是未登錄公開金鑰,此時在 SSH 窗格頂端的標題列按右鍵 >「將公開金鑰新增到此伺服器…」進行登錄,下次即可用金鑰登入。",
   "be.ssh.keyNotAllowed": "無法用 SSH 金鑰登入,改用密碼登入。此伺服器不接受金鑰登入(publickey)。",
   "be.ssh.keyMissing": "無法用 SSH 金鑰登入,改用密碼登入。沒有可用的金鑰 — 請在 編輯伺服器 > 登入 中選擇金鑰檔案或金鑰帳戶。",
   "be.ssh.keyUnreadable": "無法用 SSH 金鑰登入,改用密碼登入。無法讀取私密金鑰: {error}",
   "be.ssh.keyPartial": "SSH 金鑰已通過驗證。此伺服器同時要求金鑰和密碼,因此還會詢問密碼。",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "金鑰登入失敗原因: 此伺服器不接受 {type} 金鑰(接受的金鑰: {allowed})。解決: 在標題列按右鍵 >「將公開金鑰新增到此伺服器…」>[建立 SSH 金鑰],建立伺服器接受類型的新金鑰並登錄;如需變更原則,請洽伺服器管理員。",
+  "be.ssh.keyDiagRsaSize": "金鑰登入失敗原因: 此伺服器只接受 {min} 位元以上的 RSA 金鑰(傳送的金鑰為 {bits} 位元)。解決: 在標題列按右鍵 >「將公開金鑰新增到此伺服器…」>[建立 SSH 金鑰],建立 {min} 位元以上(建議 4096)的 RSA 金鑰或伺服器接受的其他類型金鑰並登錄。",
+  "be.ssh.keyDiagNoFile": "金鑰登入失敗原因: 伺服器上沒有 ~/.ssh/authorized_keys 檔案,未登錄任何金鑰(傳送的金鑰: {key})。解決: 在此 SSH 窗格頂端的標題列按右鍵 >「將公開金鑰新增到此伺服器…」進行登錄。",
+  "be.ssh.keyDiagNotRegistered": "金鑰登入失敗原因: 伺服器的 ~/.ssh/authorized_keys 中沒有此金鑰({key})。解決: 在此 SSH 窗格頂端的標題列按右鍵 >「將公開金鑰新增到此伺服器…」進行登錄。",
+  "be.ssh.keyDiagPerm": "金鑰登入失敗原因: 金鑰已登錄,但其他使用者也可寫入 {path}({mode}),伺服器(sshd)因此忽略該金鑰。解決: 在伺服器上執行 chmod go-w {path}(建議 ~/.ssh 為 700,authorized_keys 為 600)。",
+  "be.ssh.keyDiagOwner": "金鑰登入失敗原因: 金鑰已登錄,但 {path} 的擁有者(uid {owner})不是登入使用者,伺服器(sshd)因此忽略該金鑰。解決: 在伺服器上執行 sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "金鑰登入失敗原因: 金鑰已登錄,但 SELinux 標籤不正確({path}: {label}),伺服器(sshd)無法讀取。解決: 在伺服器上執行 restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "無法在伺服器上找到金鑰被拒絕的原因 — 金鑰({key})已登錄且權限正確。請洽伺服器管理員在 sshd 記錄(/var/log/secure 或 /var/log/auth.log)中檢查此金鑰。",
   "be.ssh.pwSavedOwn": "保留共用帳戶「{name}」不變，已為此伺服器單獨加密儲存密碼",
   "be.ssh.pwOwnName": "{alias} 密碼",
   "be.cred.keyRepaired": "已還原 {count} 個被誤改為密碼帳戶的 SSH 金鑰帳戶：{names}。可在 設定 > 安全性 中用 [重新命名] 重新命名",
```

`locales/de.json`

```diff
diff --git a/cli-manager-cr/locales/de.json b/cli-manager-cr/locales/de.json
index bafe9ba..ba57000 100644
--- a/cli-manager-cr/locales/de.json
+++ b/cli-manager-cr/locales/de.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "Jump-Server nicht gefunden",
   "be.ssh.pwSaved": "Passwort verschlüsselt gespeichert",
   "be.ssh.pwNotSavedKey": "Dieser Server verwendet das SSH-Schlüsselkonto „{name}“. Das Passwort wurde nicht gespeichert, um das gemeinsame Konto zu schützen — Rechtsklick auf die Titelleiste oben in diesem SSH-Bereich > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“, dann wird künftig nicht mehr gefragt",
-  "be.ssh.keyRejected": "Die Anmeldung mit SSH-Schlüssel ist fehlgeschlagen, daher Anmeldung mit Passwort. Der Server hat diesen Schlüssel nicht angenommen — der öffentliche Schlüssel scheint auf dem Server nicht eingetragen zu sein. Klicken Sie nach der Anmeldung mit der rechten Maustaste auf die Titelleiste oben im SSH-Bereich > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“, dann wird künftig der Schlüssel verwendet.",
+  "be.ssh.keyRejected": "Die Anmeldung mit SSH-Schlüssel ist fehlgeschlagen, daher Anmeldung mit Passwort. Der Server hat diesen Schlüssel ({keys}) nicht akzeptiert. Nach der Anmeldung wird die Ursache auf dem Server geprüft und im Terminal angezeigt — meist ist der öffentliche Schlüssel nicht registriert; klicken Sie dann mit der rechten Maustaste auf die Titelleiste oben im SSH-Bereich > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“, um ihn zu registrieren. Beim nächsten Mal wird der Schlüssel verwendet.",
   "be.ssh.keyNotAllowed": "Anmeldung mit SSH-Schlüssel nicht möglich, daher Anmeldung mit Passwort. Dieser Server akzeptiert keine Schlüssel-Anmeldung (publickey).",
   "be.ssh.keyMissing": "Anmeldung mit SSH-Schlüssel nicht möglich, daher Anmeldung mit Passwort. Es ist kein Schlüssel vorhanden — wählen Sie unter Server bearbeiten > Anmeldung eine Schlüsseldatei oder ein Schlüsselkonto.",
   "be.ssh.keyUnreadable": "Anmeldung mit SSH-Schlüssel nicht möglich, daher Anmeldung mit Passwort. Der private Schlüssel konnte nicht gelesen werden: {error}",
   "be.ssh.keyPartial": "Der SSH-Schlüssel wurde akzeptiert. Dieser Server verlangt Schlüssel und Passwort, daher wird zusätzlich das Passwort abgefragt.",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "Schlüsselanmeldung fehlgeschlagen: Dieser Server akzeptiert keine {type}-Schlüssel (akzeptiert: {allowed}). Lösung: Rechtsklick auf die Titelleiste > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“ > [SSH-Schlüssel erstellen], einen Schlüssel eines akzeptierten Typs erstellen und registrieren — oder den Serveradministrator bitten, die Richtlinie zu ändern.",
+  "be.ssh.keyDiagRsaSize": "Schlüsselanmeldung fehlgeschlagen: Dieser Server akzeptiert nur RSA-Schlüssel mit mindestens {min} Bit (der Schlüssel hat {bits} Bit). Lösung: Rechtsklick auf die Titelleiste > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“ > [SSH-Schlüssel erstellen], einen RSA-Schlüssel mit mindestens {min} Bit (4096 empfohlen) oder einen anderen akzeptierten Typ erstellen und registrieren.",
+  "be.ssh.keyDiagNoFile": "Schlüsselanmeldung fehlgeschlagen: Auf dem Server gibt es keine Datei ~/.ssh/authorized_keys, daher ist kein Schlüssel registriert (gesendeter Schlüssel: {key}). Lösung: Rechtsklick auf die Titelleiste oben in diesem SSH-Bereich > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“.",
+  "be.ssh.keyDiagNotRegistered": "Schlüsselanmeldung fehlgeschlagen: Dieser Schlüssel ({key}) steht nicht in ~/.ssh/authorized_keys auf dem Server. Lösung: Rechtsklick auf die Titelleiste oben in diesem SSH-Bereich > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“.",
+  "be.ssh.keyDiagPerm": "Schlüsselanmeldung fehlgeschlagen: Der Schlüssel ist registriert, aber {path} ist für andere Benutzer beschreibbar ({mode}), daher ignoriert der Server (sshd) ihn. Lösung auf dem Server: chmod go-w {path} (empfohlen: 700 für ~/.ssh, 600 für authorized_keys).",
+  "be.ssh.keyDiagOwner": "Schlüsselanmeldung fehlgeschlagen: Der Schlüssel ist registriert, aber {path} gehört einem anderen Benutzer (uid {owner}), daher ignoriert der Server (sshd) ihn. Lösung auf dem Server: sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "Schlüsselanmeldung fehlgeschlagen: Der Schlüssel ist registriert, aber das SELinux-Label ist falsch ({path}: {label}), daher kann der Server (sshd) ihn nicht lesen. Lösung auf dem Server: restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "Auf dem Server wurde nicht gefunden, warum der Schlüssel abgelehnt wurde — der Schlüssel ({key}) ist registriert und die Berechtigungen stimmen. Bitten Sie den Serveradministrator, das sshd-Protokoll (/var/log/secure oder /var/log/auth.log) zu diesem Schlüssel zu prüfen.",
   "be.ssh.pwSavedOwn": "Gemeinsames Konto „{name}“ unverändert gelassen und ein verschlüsseltes Passwort nur für diesen Server gespeichert",
   "be.ssh.pwOwnName": "{alias} Passwort",
   "be.cred.keyRepaired": "{count} SSH-Schlüsselkonto/-konten wiederhergestellt, die in Passwortkonten umgewandelt worden waren: {names}. Umbenennen unter Einstellungen > Sicherheit mit [Umbenennen]",
```

`locales/fr.json`

```diff
diff --git a/cli-manager-cr/locales/fr.json b/cli-manager-cr/locales/fr.json
index 6018226..9247be6 100644
--- a/cli-manager-cr/locales/fr.json
+++ b/cli-manager-cr/locales/fr.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "Serveur de rebond introuvable",
   "be.ssh.pwSaved": "Mot de passe enregistré chiffré",
   "be.ssh.pwNotSavedKey": "Ce serveur utilise le compte de clé SSH « {name} ». Le mot de passe n’a pas été enregistré afin de préserver le compte partagé — clic droit sur la barre de titre en haut de ce volet SSH > « Ajouter la clé publique à ce serveur… » pour ne plus être sollicité",
-  "be.ssh.keyRejected": "La connexion par clé SSH a échoué, connexion par mot de passe. Le serveur n’a pas accepté cette clé — sa clé publique ne semble pas enregistrée sur le serveur. Après la connexion, faites un clic droit sur la barre de titre en haut du volet SSH > « Ajouter la clé publique à ce serveur… » pour l’enregistrer ; la clé sera utilisée la prochaine fois.",
+  "be.ssh.keyRejected": "La connexion par clé SSH a échoué, connexion par mot de passe. Le serveur n’a pas accepté cette clé ({keys}). Après la connexion, la cause est recherchée sur le serveur et affichée dans le terminal — le plus souvent la clé publique n’est pas enregistrée ; faites alors un clic droit sur la barre de titre en haut du volet SSH > « Ajouter la clé publique à ce serveur… » pour l’enregistrer, et la clé sera utilisée la prochaine fois.",
   "be.ssh.keyNotAllowed": "Connexion par clé SSH impossible, connexion par mot de passe. Ce serveur n’accepte pas la connexion par clé (publickey).",
   "be.ssh.keyMissing": "Connexion par clé SSH impossible, connexion par mot de passe. Aucune clé à utiliser — choisissez un fichier de clé ou un compte de clé dans Modifier le serveur > Connexion.",
   "be.ssh.keyUnreadable": "Connexion par clé SSH impossible, connexion par mot de passe. Impossible de lire la clé privée : {error}",
   "be.ssh.keyPartial": "La clé SSH a été acceptée. Ce serveur exige à la fois une clé et un mot de passe, il demande donc aussi le mot de passe.",
   "be.ssh.keyFallback": "{name} : {reason}",
+  "be.ssh.keyDiagType": "Échec de la connexion par clé : ce serveur n’accepte pas les clés {type} (acceptées : {allowed}). Solution : clic droit sur la barre de titre > « Ajouter la clé publique à ce serveur… » > [Créer une clé SSH] pour créer une clé d’un type accepté et l’enregistrer, ou demandez à l’administrateur du serveur de changer la politique.",
+  "be.ssh.keyDiagRsaSize": "Échec de la connexion par clé : ce serveur n’accepte que les clés RSA d’au moins {min} bits (la clé fait {bits} bits). Solution : clic droit sur la barre de titre > « Ajouter la clé publique à ce serveur… » > [Créer une clé SSH] pour créer une clé RSA d’au moins {min} bits (4096 recommandé) ou d’un autre type accepté, puis l’enregistrer.",
+  "be.ssh.keyDiagNoFile": "Échec de la connexion par clé : le serveur n’a pas de fichier ~/.ssh/authorized_keys, aucune clé n’est donc enregistrée (clé envoyée : {key}). Solution : clic droit sur la barre de titre en haut de ce volet SSH > « Ajouter la clé publique à ce serveur… ».",
+  "be.ssh.keyDiagNotRegistered": "Échec de la connexion par clé : cette clé ({key}) n’est pas dans ~/.ssh/authorized_keys sur le serveur. Solution : clic droit sur la barre de titre en haut de ce volet SSH > « Ajouter la clé publique à ce serveur… ».",
+  "be.ssh.keyDiagPerm": "Échec de la connexion par clé : la clé est enregistrée, mais {path} est modifiable par d’autres utilisateurs ({mode}), donc le serveur (sshd) l’ignore. Solution sur le serveur : chmod go-w {path} (700 pour ~/.ssh et 600 pour authorized_keys recommandés).",
+  "be.ssh.keyDiagOwner": "Échec de la connexion par clé : la clé est enregistrée, mais {path} appartient à un autre utilisateur (uid {owner}), donc le serveur (sshd) l’ignore. Solution sur le serveur : sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "Échec de la connexion par clé : la clé est enregistrée, mais son étiquette SELinux est incorrecte ({path} : {label}), donc le serveur (sshd) ne peut pas la lire. Solution sur le serveur : restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "Impossible de trouver sur le serveur pourquoi la clé a été refusée — la clé ({key}) est enregistrée et les permissions sont correctes. Demandez à l’administrateur du serveur de vérifier le journal sshd (/var/log/secure ou /var/log/auth.log) pour cette clé.",
   "be.ssh.pwSavedOwn": "Compte partagé « {name} » conservé ; mot de passe chiffré enregistré pour ce serveur uniquement",
   "be.ssh.pwOwnName": "Mot de passe {alias}",
   "be.cred.keyRepaired": "{count} compte(s) de clé SSH transformé(s) par erreur en compte(s) de mot de passe restauré(s) : {names}. Renommez-les avec [Renommer] dans Paramètres > Sécurité",
```

`locales/es.json`

```diff
diff --git a/cli-manager-cr/locales/es.json b/cli-manager-cr/locales/es.json
index a937150..3ef4fed 100644
--- a/cli-manager-cr/locales/es.json
+++ b/cli-manager-cr/locales/es.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "No se encontró el servidor de salto",
   "be.ssh.pwSaved": "Contraseña guardada cifrada",
   "be.ssh.pwNotSavedKey": "Este servidor usa la cuenta de clave SSH «{name}». No se guardó la contraseña para conservar la cuenta compartida — haga clic derecho en la barra de título en la parte superior de este panel SSH > «Añadir clave pública a este servidor…» para que no se vuelva a pedir",
-  "be.ssh.keyRejected": "El inicio de sesión con clave SSH falló, así que se inicia sesión con contraseña. El servidor no aceptó esta clave — su clave pública no parece estar registrada en el servidor. Tras iniciar sesión, haga clic derecho en la barra de título en la parte superior del panel SSH > «Añadir clave pública a este servidor…» para registrarla y la próxima vez se usará la clave.",
+  "be.ssh.keyRejected": "Falló el inicio de sesión con clave SSH; se inicia sesión con contraseña. El servidor no aceptó esta clave ({keys}). Tras iniciar sesión, se comprueba la causa en el servidor y se muestra en el terminal — lo más habitual es que la clave pública no esté registrada; en ese caso, haga clic derecho en la barra de título del panel SSH > «Añadir clave pública a este servidor…» para registrarla y la próxima vez se usará la clave.",
   "be.ssh.keyNotAllowed": "No se puede iniciar sesión con clave SSH, así que se inicia sesión con contraseña. Este servidor no acepta el inicio de sesión con clave (publickey).",
   "be.ssh.keyMissing": "No se puede iniciar sesión con clave SSH, así que se inicia sesión con contraseña. No hay ninguna clave que usar — elija un archivo de clave o una cuenta de clave en Editar servidor > Inicio de sesión.",
   "be.ssh.keyUnreadable": "No se puede iniciar sesión con clave SSH, así que se inicia sesión con contraseña. No se pudo leer la clave privada: {error}",
   "be.ssh.keyPartial": "La clave SSH fue aceptada. Este servidor exige clave y contraseña, por eso pide también la contraseña.",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "Falló el inicio de sesión con clave: este servidor no acepta claves {type} (aceptadas: {allowed}). Solución: clic derecho en la barra de título > «Añadir clave pública a este servidor…» > [Crear clave SSH] para crear una clave de un tipo aceptado y registrarla, o pida al administrador del servidor que cambie la política.",
+  "be.ssh.keyDiagRsaSize": "Falló el inicio de sesión con clave: este servidor solo acepta claves RSA de {min} bits o más (la clave tiene {bits} bits). Solución: clic derecho en la barra de título > «Añadir clave pública a este servidor…» > [Crear clave SSH] para crear una clave RSA de {min} bits o más (se recomienda 4096) u otro tipo aceptado y registrarla.",
+  "be.ssh.keyDiagNoFile": "Falló el inicio de sesión con clave: el servidor no tiene el archivo ~/.ssh/authorized_keys, así que no hay ninguna clave registrada (clave enviada: {key}). Solución: clic derecho en la barra de título de este panel SSH > «Añadir clave pública a este servidor…».",
+  "be.ssh.keyDiagNotRegistered": "Falló el inicio de sesión con clave: esta clave ({key}) no está en ~/.ssh/authorized_keys del servidor. Solución: clic derecho en la barra de título de este panel SSH > «Añadir clave pública a este servidor…».",
+  "be.ssh.keyDiagPerm": "Falló el inicio de sesión con clave: la clave está registrada, pero otros usuarios pueden escribir en {path} ({mode}), por lo que el servidor (sshd) la ignora. Solución en el servidor: chmod go-w {path} (se recomienda 700 para ~/.ssh y 600 para authorized_keys).",
+  "be.ssh.keyDiagOwner": "Falló el inicio de sesión con clave: la clave está registrada, pero {path} pertenece a otro usuario (uid {owner}), por lo que el servidor (sshd) la ignora. Solución en el servidor: sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "Falló el inicio de sesión con clave: la clave está registrada, pero su etiqueta SELinux es incorrecta ({path}: {label}), por lo que el servidor (sshd) no puede leerla. Solución en el servidor: restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "No se encontró en el servidor por qué se rechazó la clave — la clave ({key}) está registrada y los permisos son correctos. Pida al administrador del servidor que revise el registro de sshd (/var/log/secure o /var/log/auth.log) para esta clave.",
   "be.ssh.pwSavedOwn": "Se mantuvo la cuenta compartida «{name}» y se guardó cifrada una contraseña solo para este servidor",
   "be.ssh.pwOwnName": "Contraseña de {alias}",
   "be.cred.keyRepaired": "Se restauraron {count} cuenta(s) de clave SSH convertidas por error en cuentas de contraseña: {names}. Puede renombrarlas con [Renombrar] en Configuración > Seguridad",
```

`locales/pt.json`

```diff
diff --git a/cli-manager-cr/locales/pt.json b/cli-manager-cr/locales/pt.json
index a28eb90..a271b20 100644
--- a/cli-manager-cr/locales/pt.json
+++ b/cli-manager-cr/locales/pt.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "Servidor de salto não encontrado",
   "be.ssh.pwSaved": "Senha salva criptografada",
   "be.ssh.pwNotSavedKey": "Este servidor usa a conta de chave SSH \"{name}\". A senha não foi salva para preservar a conta compartilhada — clique com o botão direito na barra de título no topo deste painel SSH > \"Adicionar chave pública a este servidor…\" para não ser perguntado novamente",
-  "be.ssh.keyRejected": "O login com chave SSH falhou, então o login será feito com senha. O servidor não aceitou esta chave — a chave pública não parece estar registrada no servidor. Depois de entrar, clique com o botão direito na barra de título no topo do painel SSH > \"Adicionar chave pública a este servidor…\" para registrá-la, e na próxima vez a chave será usada.",
+  "be.ssh.keyRejected": "O login com chave SSH falhou; entrando com senha. O servidor não aceitou esta chave ({keys}). Depois do login, a causa é verificada no servidor e mostrada no terminal — o mais comum é a chave pública não estar registrada; nesse caso, clique com o botão direito na barra de título do painel SSH > \"Adicionar chave pública a este servidor…\" para registrá-la, e a chave será usada na próxima vez.",
   "be.ssh.keyNotAllowed": "Não é possível entrar com chave SSH, então o login será feito com senha. Este servidor não aceita login por chave (publickey).",
   "be.ssh.keyMissing": "Não é possível entrar com chave SSH, então o login será feito com senha. Não há chave para usar — escolha um arquivo de chave ou uma conta de chave em Editar servidor > Login.",
   "be.ssh.keyUnreadable": "Não é possível entrar com chave SSH, então o login será feito com senha. Não foi possível ler a chave privada: {error}",
   "be.ssh.keyPartial": "A chave SSH foi aceita. Este servidor exige chave e senha, por isso pede também a senha.",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "Falha no login com chave: este servidor não aceita chaves {type} (aceitas: {allowed}). Solução: clique com o botão direito na barra de título > \"Adicionar chave pública a este servidor…\" > [Criar chave SSH] para criar uma chave de um tipo aceito e registrá-la, ou peça ao administrador do servidor para mudar a política.",
+  "be.ssh.keyDiagRsaSize": "Falha no login com chave: este servidor só aceita chaves RSA de {min} bits ou mais (a chave tem {bits} bits). Solução: clique com o botão direito na barra de título > \"Adicionar chave pública a este servidor…\" > [Criar chave SSH] para criar uma chave RSA de {min} bits ou mais (4096 recomendado) ou de outro tipo aceito e registrá-la.",
+  "be.ssh.keyDiagNoFile": "Falha no login com chave: o servidor não tem o arquivo ~/.ssh/authorized_keys, então nenhuma chave está registrada (chave enviada: {key}). Solução: clique com o botão direito na barra de título deste painel SSH > \"Adicionar chave pública a este servidor…\".",
+  "be.ssh.keyDiagNotRegistered": "Falha no login com chave: esta chave ({key}) não está em ~/.ssh/authorized_keys no servidor. Solução: clique com o botão direito na barra de título deste painel SSH > \"Adicionar chave pública a este servidor…\".",
+  "be.ssh.keyDiagPerm": "Falha no login com chave: a chave está registrada, mas outros usuários podem gravar em {path} ({mode}), por isso o servidor (sshd) a ignora. Solução no servidor: chmod go-w {path} (recomendado 700 para ~/.ssh e 600 para authorized_keys).",
+  "be.ssh.keyDiagOwner": "Falha no login com chave: a chave está registrada, mas {path} pertence a outro usuário (uid {owner}), por isso o servidor (sshd) a ignora. Solução no servidor: sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "Falha no login com chave: a chave está registrada, mas o rótulo SELinux está incorreto ({path}: {label}), por isso o servidor (sshd) não consegue lê-la. Solução no servidor: restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "Não foi possível encontrar no servidor por que a chave foi recusada — a chave ({key}) está registrada e as permissões estão corretas. Peça ao administrador do servidor para verificar o log do sshd (/var/log/secure ou /var/log/auth.log) para esta chave.",
   "be.ssh.pwSavedOwn": "A conta compartilhada \"{name}\" foi mantida e uma senha criptografada foi salva só para este servidor",
   "be.ssh.pwOwnName": "Senha de {alias}",
   "be.cred.keyRepaired": "{count} conta(s) de chave SSH convertidas por engano em contas de senha foram restauradas: {names}. Renomeie com [Renomear] em Configurações > Segurança",
```

`locales/ru.json`

```diff
diff --git a/cli-manager-cr/locales/ru.json b/cli-manager-cr/locales/ru.json
index 19af3ca..96b7365 100644
--- a/cli-manager-cr/locales/ru.json
+++ b/cli-manager-cr/locales/ru.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "Промежуточный сервер не найден",
   "be.ssh.pwSaved": "Пароль сохранён в зашифрованном виде",
   "be.ssh.pwNotSavedKey": "Этот сервер использует учётную запись SSH-ключа «{name}». Пароль не сохранён, чтобы не изменить общую учётную запись — щёлкните правой кнопкой по заголовку вверху этой SSH-панели > «Добавить открытый ключ на этот сервер…», и пароль больше не будут спрашивать",
-  "be.ssh.keyRejected": "Вход по SSH-ключу не удался, поэтому выполняется вход по паролю. Сервер не принял этот ключ — похоже, открытый ключ не добавлен на сервер. После входа щёлкните правой кнопкой по заголовку вверху SSH-панели > «Добавить открытый ключ на этот сервер…», и в следующий раз будет использоваться ключ.",
+  "be.ssh.keyRejected": "Не удалось войти по SSH-ключу, вход по паролю. Сервер не принял этот ключ ({keys}). После входа причина будет проверена на сервере и показана в терминале — чаще всего открытый ключ не зарегистрирован; тогда щёлкните правой кнопкой по заголовку вверху панели SSH > «Добавить открытый ключ на этот сервер…», чтобы зарегистрировать его, и в следующий раз будет использован ключ.",
   "be.ssh.keyNotAllowed": "Вход по SSH-ключу невозможен, поэтому выполняется вход по паролю. Этот сервер не принимает вход по ключу (publickey).",
   "be.ssh.keyMissing": "Вход по SSH-ключу невозможен, поэтому выполняется вход по паролю. Нет ключа для входа — выберите файл ключа или учётную запись ключа в разделе Изменить сервер > Вход.",
   "be.ssh.keyUnreadable": "Вход по SSH-ключу невозможен, поэтому выполняется вход по паролю. Не удалось прочитать закрытый ключ: {error}",
   "be.ssh.keyPartial": "SSH-ключ принят. Этот сервер требует и ключ, и пароль, поэтому также запрашивает пароль.",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "Вход по ключу не удался: этот сервер не принимает ключи {type} (принимаются: {allowed}). Решение: правый щелчок по заголовку > «Добавить открытый ключ на этот сервер…» > [Создать SSH-ключ] — создайте ключ допустимого типа и зарегистрируйте его, либо попросите администратора сервера изменить политику.",
+  "be.ssh.keyDiagRsaSize": "Вход по ключу не удался: этот сервер принимает только RSA-ключи длиной не менее {min} бит (у ключа {bits} бит). Решение: правый щелчок по заголовку > «Добавить открытый ключ на этот сервер…» > [Создать SSH-ключ] — создайте RSA-ключ не менее {min} бит (рекомендуется 4096) или ключ другого допустимого типа и зарегистрируйте его.",
+  "be.ssh.keyDiagNoFile": "Вход по ключу не удался: на сервере нет файла ~/.ssh/authorized_keys, поэтому ни один ключ не зарегистрирован (отправленный ключ: {key}). Решение: правый щелчок по заголовку вверху этой панели SSH > «Добавить открытый ключ на этот сервер…».",
+  "be.ssh.keyDiagNotRegistered": "Вход по ключу не удался: этого ключа ({key}) нет в ~/.ssh/authorized_keys на сервере. Решение: правый щелчок по заголовку вверху этой панели SSH > «Добавить открытый ключ на этот сервер…».",
+  "be.ssh.keyDiagPerm": "Вход по ключу не удался: ключ зарегистрирован, но {path} доступен на запись другим пользователям ({mode}), поэтому сервер (sshd) его игнорирует. Решение на сервере: chmod go-w {path} (рекомендуется 700 для ~/.ssh и 600 для authorized_keys).",
+  "be.ssh.keyDiagOwner": "Вход по ключу не удался: ключ зарегистрирован, но владелец {path} — другой пользователь (uid {owner}), поэтому сервер (sshd) его игнорирует. Решение на сервере: sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "Вход по ключу не удался: ключ зарегистрирован, но метка SELinux неверна ({path}: {label}), поэтому сервер (sshd) не может его прочитать. Решение на сервере: restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "Не удалось найти на сервере, почему ключ был отклонён — ключ ({key}) зарегистрирован, права в порядке. Попросите администратора сервера проверить журнал sshd (/var/log/secure или /var/log/auth.log) для этого ключа.",
   "be.ssh.pwSavedOwn": "Общая учётная запись «{name}» не изменена, пароль сохранён в зашифрованном виде только для этого сервера",
   "be.ssh.pwOwnName": "Пароль {alias}",
   "be.cred.keyRepaired": "Восстановлено учётных записей SSH-ключей, ошибочно превращённых в парольные: {count} ({names}). Переименовать можно кнопкой [Имя] в Настройки > Безопасность",
```

### D.11 명세 `spec/protocols.md` §2.2 (D216)

거부 안내 행을 바꾸고, "로그인 뒤 원인 진단" 항목(읽는 것·순서·문구 8가지)을 비밀번호 저장 규칙 앞에 넣는다.

```diff
diff --git a/cli-manager-cr/spec/protocols.md b/cli-manager-cr/spec/protocols.md
index 4d2c028..9c38c30 100644
--- a/cli-manager-cr/spec/protocols.md
+++ b/cli-manager-cr/spec/protocols.md
@@ -46,12 +46,28 @@
 
     | 경우 | 안내 |
     |---|---|
-    | 키를 보냈는데 서버가 받지 않음(서명 없음) | "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키를 받지 않았습니다 — 서버에 이 공개 키가 등록되어 있지 않은 것 같습니다. 로그인한 뒤 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 등록하면 다음부터 키로 로그인합니다." |
+    | 키를 보냈는데 서버가 받지 않음(서명 없음) | "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키({보낸 키})를 받지 않았습니다. 로그인하면 서버에서 까닭을 확인해 터미널에 알려 드립니다 — 공개 키가 등록되지 않은 경우가 가장 많고, 그때는 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 등록하면 다음부터 키로 로그인합니다." — {보낸 키} 는 서버에 보낸 키마다 "종류 지문"(예: `RSA 4096 SHA256:Et/U…`, `ED25519 SHA256:RIlI…`, `ECDSA P-384 …`), ", " 로 잇고 3개를 넘으면 "…"(2026-12-07 D216) |
     | 서버가 공개 키 인증 방식을 받지 않음 | "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 이 서버는 키 로그인(publickey)을 받지 않습니다." |
     | 쓸 키가 없음(계정에 키 없음, `key`·`agent` 인데 에이전트도 없음·비어 있음) | "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 쓸 키가 없습니다 — 서버 편집 > 로그인에서 키 파일이나 키 계정을 고르세요." |
     | 개인 키를 읽지 못함(형식 오류, 키 암호 3번 틀림) | "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 개인 키를 읽지 못했습니다: {오류}" |
     | 서버가 키를 받고도 비밀번호를 더 요구(부분 성공) | "SSH 키는 확인됐습니다. 이 서버는 키와 비밀번호를 함께 요구해 비밀번호를 한 번 더 묻습니다." |
   - 비밀번호 창이 뜨면 터미널에는 따로 내지 않는다. **저장된 비밀번호(3)로 넘어가 창이 뜨지 않으면** 터미널 안내로 한 번 "{별칭}: {안내}".
+- **로그인 뒤 원인 진단**(2026-12-07 사용자 요청 "정확한 문제와 해결 방법이 안 보이는데?", D216): SSH 표준은 서버가 키를 거부한 이유를 알려 주지 않는다. 위 표의 "서버가 받지 않음"으로 넘어가 **비밀번호(창·저장된 비밀번호·키보드-인터랙티브)로 로그인에 성공하면**, 셸을 열기 **전에** 같은 연결의 터미널과 별개인 exec 채널로 명령 하나를 실행해(시한 5초) 원인을 고르고 터미널 안내 한 줄로 낸다(서버의 첫 출력보다 먼저). 키로 들어왔거나 키 로그인을 하려던 접속이 아니면 하지 않는다. 경유 서버(점프 호스트)의 거부는 진단하지 않는다.
+  - 명령은 사용자의 로그인 셸이 무엇이든 같은 뜻이 되게 `sh -c '…'` 한 줄로 감싸고(안에 작은따옴표·느낌표·줄바꿈 없음), **일반 사용자 권한으로 읽을 수 있는 것만** 읽는다: 숫자 uid, `$HOME`, `~/.ssh/authorized_keys` 가 있는지와 내용, 홈·`~/.ssh`·`authorized_keys` 의 `ls -ldn`(권한 글자·숫자 소유자), `getenforce`, `~/.ssh`·`authorized_keys` 의 `ls -Zd`(SELinux 레이블), 읽을 수 있는 `/etc/ssh/sshd_config.d/*.conf`·`/etc/ssh/sshd_config`·`/etc/crypto-policies/back-ends/opensshserver.config`(RHEL 계열 암호 정책, 누구나 읽음)에서 줄 머리의 `PubkeyAcceptedAlgorithms`(옛 이름 `PubkeyAcceptedKeyTypes`)·`RequiredRSASize`(그 순서로 처음 나온 값). 항목마다 표지 줄(`@@UID` … `@@END`)로 나누고, `@@END` 까지 오지 않았거나 명령을 못 돌렸으면(채널 거부·시한) **아무것도 내지 않는다**(비밀번호 창의 안내만 남는다).
+  - 원인은 서버에 보낸 첫 키(계정의 키가 먼저)로, 위에서부터 먼저 맞는 하나:
+
+    | 순서 | 조건 | 안내 |
+    |---|---|---|
+    | 1 | 방식 목록이 이 키의 서명 방식을 하나도 받지 않음(RSA 키는 rsa-sha2-512·rsa-sha2-256·ssh-rsa 중 하나, 그 밖은 키 종류 그대로. 목록은 쉼표·`*`·`?` 패턴, `+`·`^` 로 시작하면 기본 목록을 모르니 받는다고 보고, `-` 로 시작하면 모두 빠질 때만 받지 않음) | "키 로그인 실패 까닭: 이 서버는 {키 종류} 키를 받지 않습니다(서버가 받는 키: {받는 키}). 해결: 제목 표시줄 우클릭 > "공개 키를 이 서버에 등록…" > [SSH 키 만들기]로 서버가 받는 종류의 키를 새로 만들어 등록하세요. 서버 정책을 바꾸려면 서버 관리자에게 요청하세요." — {키 종류} `ED25519`·`RSA`·`ECDSA P-256`·`DSA`, {받는 키} 는 목록을 그 이름으로 바꿔 같은 이름은 한 번, RSA 는 최소 크기가 있으면 `RSA ≥3072` |
+    | 2 | RSA 키의 비트 수 < `RequiredRSASize` | "키 로그인 실패 까닭: 이 서버는 RSA 키를 {최소}비트 이상만 받습니다(보낸 키 {비트}비트). 해결: 제목 표시줄 우클릭 > "공개 키를 이 서버에 등록…" > [SSH 키 만들기]로 RSA {최소}비트 이상(4096 권장)이나 서버가 받는 다른 종류의 키를 새로 만들어 등록하세요." |
+    | 3 | `authorized_keys` 가 없음 | "키 로그인 실패 까닭: 서버에 ~/.ssh/authorized_keys 파일이 없어 등록된 키가 없습니다(보낸 키: {키}). 해결: 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 등록하세요." |
+    | 4 | `authorized_keys` 의 키(옵션이 붙은 줄 포함) 중 같은 지문이 없음 | "키 로그인 실패 까닭: 서버의 ~/.ssh/authorized_keys 에 이 키({키})가 없습니다. 해결: 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 등록하세요." |
+    | 5 | 홈·`~/.ssh`·`authorized_keys` 순으로, 그룹이나 다른 사용자가 쓸 수 있음(권한 글자 6·9번째가 `w`) | "키 로그인 실패 까닭: 키는 등록돼 있지만 {경로} 를 다른 사용자도 쓸 수 있어({권한}) 서버(sshd)가 키를 무시합니다. 해결: 서버에서 chmod go-w {경로} (~/.ssh 는 700, authorized_keys 는 600 권장)." |
+    | 6 | 같은 순서로, 소유자가 로그인 사용자의 uid 도 0(root)도 아님 | "키 로그인 실패 까닭: 키는 등록돼 있지만 {경로} 의 소유자(uid {uid})가 로그인 사용자가 아니어서 서버(sshd)가 키를 무시합니다. 해결: 서버에서 sudo chown {사용자} {경로}" |
+    | 7 | `getenforce` 가 `Enforcing` 이고 `~/.ssh`·`authorized_keys` 의 레이블에 `:ssh_home_t:` 가 없음 | "키 로그인 실패 까닭: 키는 등록돼 있지만 SELinux 레이블이 맞지 않아({경로}: {레이블}) 서버(sshd)가 읽지 못합니다. 해결: 서버에서 restorecon -Rv ~/.ssh" |
+    | 8 | 그 밖 | "키 로그인 실패 까닭을 서버에서 찾지 못했습니다 — 키({키})는 등록돼 있고 권한도 맞습니다. 서버 관리자에게 sshd 기록(/var/log/secure 또는 /var/log/auth.log)에서 이 키를 확인해 달라고 하세요." |
+
+    {키} 는 위 표의 "종류 지문", {경로} 는 홈을 `~` 로 줄인 것. 확인한 실제 경우(2026-12-07, Rocky 9.5): 암호 정책 `FIPS:OSPP` 가 ED25519 를 받지 않음 → 1, ED25519 대신 만든 RSA 4096 을 등록하지 않음 → 4.
 - 비밀번호 요청 화면은 "암호화해 저장" 체크를 허용한다(allowSave). 인증에 **성공했을 때만** 저장 처리한다: 볼트가 열려 있고 저장된 서버일 때, 서버에 연결된 계정에 따라 다르게 저장한다(2026-12-02 D172 — 전에는 연결된 계정의 id 로 늘 "별칭 이름의 비밀번호 항목"을 써서, **키 계정이나 여러 서버가 함께 쓰는 공통 계정이 이 서버의 비밀번호 계정으로 바뀌었다**):
   - **키 계정**이면 저장하지 않는다(볼트·서버 설정 그대로). 터미널 안내 "이 서버는 SSH 키 계정 "{이름}"을(를) 씁니다. 공통 계정을 지키려고 비밀번호는 저장하지 않았습니다 — 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 키를 등록하면 다음부터 묻지 않습니다"(메뉴 위치를 "우클릭"이 아니라 제목 표시줄로 적는다 — 터미널 안의 우클릭은 기본 설정에서 붙여넣기다, D177).
   - **다른 서버도 쓰는 비밀번호 계정**(그 계정을 서버 계정·경유 서버 계정·프록시 계정으로 쓰는 다른 서버가 있음)이면 그 계정은 그대로 두고, 새 비밀번호 항목(이름 = 별칭, 그 이름의 계정이 이미 있으면 "{별칭} 비밀번호")을 만들어 이 서버에 연결한다. 안내 "공통 계정 "{이름}"은(는) 그대로 두고, 이 서버 전용 비밀번호를 암호화해 저장했습니다".
```

### D.12 도움말 `locales/help/{ko,en}.md` (D216)

"키 로그인이 안 되면" 한 항목을 원인별 하위 목록으로 바꾼다(그림은 그대로).

```diff
diff --git a/cli-manager-cr/locales/help/ko.md b/cli-manager-cr/locales/help/ko.md
index 4c9bbac..af805c9 100644
--- a/cli-manager-cr/locales/help/ko.md
+++ b/cli-manager-cr/locales/help/ko.md
@@ -110,7 +110,12 @@ DariTerm 은 한 번에 하나만 실행됩니다. 이미 떠 있을 때 다시
 - 키 파일은 OpenSSH 형식과 PuTTY 의 PPK(v2·v3)를 읽습니다. 암호가 걸린 키는 키 암호를 묻습니다.
 - 서버 편집 > 로그인에서 [키 파일 선택]으로 고른 파일은 그 이름이 버튼 옆에 **"저장된 키 파일: id_ed25519"** 처럼 남아, 다음에 열어도 어떤 키를 골랐는지 볼 수 있습니다. 이 기능 전에 저장한 서버는 `.ssh` 폴더에서 같은 키가 든 파일을 찾아 이름을 보여 주고, 저장하면 기억합니다(보관함이 열려 있을 때). "저장된 계정 사용"으로 키 계정을 고르면 그 계정을 쓰는 다른 서버에 기록된 이름이 보입니다. 이름을 모를 때는 그 아래 안내대로 한 번 "이 서버에만 저장"에서 같은 파일을 고르면 됩니다. 키 내용은 파일이 아니라 보관함에 암호화되어 있으니 파일을 옮기거나 지워도 접속에는 영향이 없습니다.
 - SSH 키 계정이나 여러 서버가 함께 쓰는 공통 계정을 쓰는 서버에서 비밀번호를 물으면, 공통 계정은 바뀌지 않습니다. 키 계정이면 비밀번호를 저장하지 않으니 SSH 창 맨 위의 **제목 표시줄을 우클릭** > **공개 키를 이 서버에 등록…** 으로 키를 등록하세요. 공통 비밀번호 계정이면 그 서버 전용 계정이 따로 생깁니다.
-- **키 로그인이 안 되면** 비밀번호 창 위쪽에 까닭이 나옵니다. "서버가 이 키를 받지 않았습니다"는 서버에 공개 키가 등록되지 않은 경우가 대부분이니, 로그인한 뒤 제목 표시줄 우클릭 > **공개 키를 이 서버에 등록…** 으로 등록하세요. 그 밖에 "이 서버는 키 로그인을 받지 않습니다", "쓸 키가 없습니다", "개인 키를 읽지 못했습니다", 키와 비밀번호를 함께 쓰는 서버면 "SSH 키는 확인됐습니다"가 나옵니다.
+- **키 로그인이 안 되면** 비밀번호 창 위쪽에 까닭이 나옵니다. "서버가 이 키를 받지 않았습니다"에는 보낸 키의 종류와 지문(예: `RSA 4096 SHA256:…`)이 붙고, **비밀번호로 로그인하면 서버에서 정확한 원인을 찾아 터미널 맨 위에 "키 로그인 실패 까닭: … 해결: …" 한 줄로 알려 줍니다**:
+  - **공개 키가 등록되지 않음**(가장 흔함) → 제목 표시줄 우클릭 > **공개 키를 이 서버에 등록…**
+  - **서버가 그 키 종류를 받지 않음** — 예: 보안 정책(FIPS)이 걸린 서버는 ED25519 를 받지 않고, RSA 는 3072비트 이상만 받습니다. 서버가 받는 키 종류가 함께 나오니, 같은 메뉴의 **SSH 키 만들기**로 그 종류(예: RSA 4096)의 키를 만들어 등록하세요.
+  - **권한·소유자·SELinux 레이블** 문제면 서버에서 칠 명령(`chmod go-w …`, `restorecon -Rv ~/.ssh` 등)을 알려 줍니다.
+  - 원인을 찾지 못하면 서버 관리자에게 sshd 기록을 확인해 달라고 하라고 나옵니다. 서버의 설정 파일은 일반 사용자로 읽을 수 있는 것만 봅니다.
+- 그 밖에 비밀번호 창에는 "이 서버는 키 로그인을 받지 않습니다", "쓸 키가 없습니다", "개인 키를 읽지 못했습니다", 키와 비밀번호를 함께 쓰는 서버면 "SSH 키는 확인됐습니다"가 나옵니다.
 ::: win
 - **SSH 에이전트**: Windows OpenSSH 에이전트와 PuTTY 의 Pageant 에 올라간 키로 로그인합니다.
 :::
```

```diff
diff --git a/cli-manager-cr/locales/help/en.md b/cli-manager-cr/locales/help/en.md
index 9c91c93..263870d 100644
--- a/cli-manager-cr/locales/help/en.md
+++ b/cli-manager-cr/locales/help/en.md
@@ -110,7 +110,12 @@ Drag servers to move them between folders, or select several with ⌘/⇧-click
 - Key files can be OpenSSH format or PuTTY PPK (v2 and v3). Encrypted keys ask for the passphrase.
 - In Edit server > Sign-in, the file you pick with [Choose key file] is shown next to the button as **"Saved key file: id_ed25519"**, so you can see which key you chose when you open it again. For servers saved before this, DariTerm looks in your `.ssh` folder for the file with the same key, shows its name and remembers it when you save (while the vault is unlocked). With "Use saved account", picking a key account shows the name recorded on other servers that use it. If the name is unknown, follow the hint below it and pick the same file once under "Save for this server only". The key itself is stored encrypted in the vault, not read from the file, so moving or deleting the file does not affect connecting.
 - If a server that uses an SSH key account or a shared account asks for a password, the shared account is not changed. For a key account the password is not saved — add the key by **right-clicking the title bar** at the top of the SSH pane > **Add public key to this server…**. For a shared password account, a separate account is created for that server.
-- **When key sign-in does not work**, the password dialog shows why at the top. "The server did not accept this key" usually means the public key is not registered on the server — after signing in, right-click the title bar > **Add public key to this server…**. Other reasons: "This server does not accept key sign-in", "There is no key to use", "The private key could not be read", and for servers that need both, "The SSH key was accepted".
+- **When key sign-in does not work**, the password dialog shows why at the top. "The server did not accept this key" also shows the key type and fingerprint (e.g. `RSA 4096 SHA256:…`), and **once you sign in with the password, the exact cause is looked up on the server and shown at the top of the terminal as one line, "Key sign-in failed because … Fix: …"**:
+  - **The public key is not registered** (most common) → right-click the title bar > **Add public key to this server…**
+  - **The server does not accept that key type** — e.g. servers with a security policy (FIPS) do not accept ED25519, and accept RSA only from 3072 bits. The accepted key types are listed, so use **Create SSH key** in the same dialog to create a key of that type (e.g. RSA 4096) and register it.
+  - For **permissions, owner or SELinux label** problems, the command to run on the server (`chmod go-w …`, `restorecon -Rv ~/.ssh`, …) is shown.
+  - If no cause is found, you are asked to have the server administrator check the sshd log. Only server files a normal user can read are checked.
+- Other reasons in the password dialog: "This server does not accept key sign-in", "There is no key to use", "The private key could not be read", and for servers that need both, "The SSH key was accepted".
 ::: win
 - **SSH agent**: logs in with the keys loaded in the Windows OpenSSH agent or PuTTY's Pageant.
 :::
```

### D.13 결정·이력·인덱스

- `docs/decisions.md`: D214 아래에 D215·D216 두 행.
- `CHANGELOG.md`: 맨 위(1.3.0 macOS 판 절 위)에 새 절 `## 미배포 (2026-12-07~, 버전 미정)` — `### 새 기능`(D216) · `### 고침`(D215).
- `CLAUDE.md`: 문서 인덱스 `docs/import-plans/` 행 끝(2026-12-04-1 설명 뒤)에 이 계획서.

```diff
diff --git a/cli-manager-cr/docs/decisions.md b/cli-manager-cr/docs/decisions.md
index 527b3a2..8a1d798 100644
--- a/cli-manager-cr/docs/decisions.md
+++ b/cli-manager-cr/docs/decisions.md
@@ -242,3 +242,5 @@
 | D212 | 2026-12-06 | **맥용 사용 설명서**(사용자 요청 "맥용 메뉴얼 다시 만들어야 하지 않을까"): 원문은 Windows 판과 같은 `docs/scenarios{,.en}.md` 하나에 도움말과 같은 `::: win`/`::: mac` 구역·`[[Ctrl+C]]` 표기(D210)를 넣고, `node tools/manual/build.mjs <ko|en> --mac` 이 맥 구역을 골라 단축키를 ⌘ 기호로 바꿔 `docs/manual/DariTerm-user-manual-macos.<언어>.html/.pdf` 를 만든다(표지·안내·1·2·10장 머리 글 맥 판, PDF 는 맥이면 Chrome 원격 디버깅). 글 고르기 규칙은 `frontend/src/lib/platformText.ts` 한 곳(도구는 vite 로 읽음). 그림은 `npm run manual:figures -- --mac` — 맥 창 틀(신호등 단추)·WebKit, 가짜 백엔드가 맥 브라우저에서는 zsh·`/Users/demo`·PuTTY 없는 가져오기로 답함 → `docs/manual/img-mac`·`img-en-mac` 10장씩. 마크다운 설명서 `docs/manual/user-guide.{ko,en}.md` 는 GitHub 에서 그대로 읽히므로 구역 표기 대신 머리 안내 한 줄 + **맥 부록**(설치·키 대조표·다른 점). 함께 고침: ① 가져오기 창 안내가 flex 상자 안에서 글·코드 조각마다 칸으로 쪼개져 보이던 것(Windows 도 같음 — 글을 한 `<div>` 로 감쌈), ② 설명서 도구가 `[단추](설명)` 을 링크로 보고 괄호 설명을 지우던 것(5-3·11-3 — 이제 `./`·`http`·`#` 로 시작하는 주소만 링크) | 구역 표기가 든 `scenarios.md` 는 GitHub 표 미리 보기에서 `:::` 줄이 표를 끊는다(원문은 도구가 읽는 자료). Windows 판 설명서 PDF·그림 fig7 은 Windows PC 에서 다시 만든다(이 맥에는 Edge·맑은 고딕이 없어 모양이 달라짐) |
 | D213 | 2026-12-06 | **1.3.0 을 같은 번호로 다시 빌드하고 릴리스 초안 정리**: 사용자 "영상을 빼고 컴파일한 것과 help 파일들을 github release 에 올려줘" + 질문에 "지금 코드로 1.3.0 다시 빌드"·"초안에 올리기만"·"PDF 4개", 이어서 "ms 스토어용 설치 파일도 다시 만들어줘. 아직 ms store 에 올리지 않았다", "맥버전이 이미 올라가 있다. 충돌되지 않게", "Source code 는 빼는 것이", "설명을 영어를 메인으로". → 스토어 제출 전이라 맥 지원(D199~D211)·D212 를 넣은 지금 코드로 MSIX·설치 파일·zip 을 1.3.0 그대로 다시 만듦(12-04 해시는 올리지 않음, 새 해시는 [releases/1.3.0.md](./releases/1.3.0.md) §1). Windows 설명서 그림 20장·PDF 와 스토어 스크린샷 9장×2 도 다시 찍음(06-import 의 안내가 칸으로 쪼개져 있었음). 릴리스 저장소 v1.3.0 **초안**에 설명서 PDF 4개 첨부, 설명은 영어 먼저·한국어 뒤, 맥 zip·맥 설명 내용은 건드리지 않음. Windows 설치 파일(12.3MB)은 브라우저 도구 한 번 올리기 한도(10.4MB)를 넘어 사용자가 직접 끌어다 놓는다. GitHub 이 붙이는 Source code(zip/tar.gz)는 뺄 수 없어(저장소엔 README 뿐) 설명에 "앱 소스 아님" 안내 | 크기 약 2MB 증가는 앱 도움말의 맥 그림(D210) 때문 — Windows 빌드에서 맥 그림을 빼면 줄일 수 있음(후보). 게시(최신 지정)는 스토어 제출 뒤 사용자 지시로 |
 | D214 | 2026-12-06 | **스토어 "Windows 및 Xbox 이미지" 7종을 규칙에 맞춰 다시 만듦**: 사용자 "Windows 및 Xbox 이미지도 만들어줘". Microsoft Learn 규칙을 확인하니 16:9 슈퍼 히어로 아트는 **글자·앱 화면을 넣지 않아야** 하는데 기존 그림이 앱 스크린샷이었다 → `tools/store/logos.mjs` 를 아이콘 + 서버·연결 무늬(글자 없음) 배경으로 바꾸고, Xbox 브랜드 키 아트(584×800, 제목 필수)·Xbox 제목 히어로(1920×1080, 제목 필수 — 사용자 "실제 실행 이미지가 낫지 않나, 로고가 아니라" 에 따라 왼쪽 제목 + 오른쪽 실행 화면)·Xbox 추천 프로모션 정사각형(1080×1080, 제목 없이)을 더함. 모든 그림은 제목·아이콘을 위쪽 2/3 에(아래쪽 1/3 은 덮개 자리). 칸별 파일은 [store/README.md](./store/README.md) §2-5. 촬영용 Edge 는 `taskkill /T` 로 나무째 끔 | DariTerm 은 Xbox 를 지원하지 않아 Xbox 그림은 실제로 보이지 않을 수 있다(넣어도 무해) |
+| D215 | 2026-12-07 | **서버 편집을 다시 열 때 계정 이름이 별칭과 다르면 "저장된 계정 사용"으로 연다("2개 이상" 조건 뺌)**: 사용자 "msa01-func-181 에서 samsung rsa-4096 를 선택하고 저장했는데, 다시 열어보면 저장된 계정 사용이 선택이 안 되어 있다". 저장은 맞았다(서버 `credentialId` = 그 키 계정). 시작 규칙(spec/ui/host-editor.md §1.2)이 "계정 이름 ≠ 별칭 **그리고** 같은 계정을 쓰는 서버 2개 이상"이라, 한 서버에서만 고른 공유 계정은 "이 서버에만 저장"으로 열렸다. 그 상태에서 키·비밀번호를 넣고 저장하면 다른 서버가 안 쓰는 계정으로 보고 그 공유 계정을 덮어쓰고 이름을 별칭으로 바꿨다. **정한 것**: 이 서버 전용 계정은 언제나 별칭을 이름으로 만들어지므로 "이름 ≠ 별칭"만으로 공유로 본다. 확인: 서버 하나만 쓰는 공유 키 계정이 "저장된 계정 사용" + 그 계정 선택으로 열리고 저장해도 `cred.save` 가 없는 시험, 프런트 전체 시험 통과. 처음에는 git 사본을 받기 전의 로컬에서 D192 로 붙였다가 git 의 D192(하네스)와 겹쳐 D215 로 바꿨다. 계획서 docs/import-plans/2026-12-07-1-ssh-key-login.md(같은 날 D216 과 한 계획서, 처음 이름 2026-12-07-1-shared-cred-reopen.md) | 전용 계정을 쓰던 서버의 별칭을 나중에 바꾸면 "저장된 계정 사용"으로 열린다(같은 계정이 선택돼 접속은 같다). 새 비밀번호를 넣으려면 "이 서버에만 저장"으로 바꿔 넣으면 된다 |
+| D216 | 2026-12-07 | **SSH 키가 거부돼 비밀번호로 로그인하면 서버에서 원인을 찾아 해결 방법과 함께 알린다**: msd-func01-186 의 비밀번호 창("서버가 이 키를 받지 않았습니다 — 공개 키가 등록되지 않은 것 같습니다")을 보고 사용자 "정확한 문제와 해결 방법이 안 보이는데?". 같은 날 msa01-func-181 에서 손으로 찾은 원인은 둘이었다 — 암호 정책 `FIPS:OSPP` 가 ED25519 를 받지 않음(sshd 로그 `key type ssh-ed25519 not in PubkeyAcceptedAlgorithms`), 바꾼 RSA 4096 의 공개 키를 등록하지 않음. SSH 표준은 거부 이유를 클라이언트에 주지 않는다. **정한 것**: (a) 비밀번호 창 안내에 보낸 키 "종류 지문"을 붙이고 "로그인하면 까닭을 확인해 알린다"로. (b) 거부로 넘어가 비밀번호로 로그인에 성공하면 셸을 열기 전에 exec 채널로 `sh -c '…'` 한 줄(시한 5초)을 돌려 일반 사용자 권한으로 읽을 수 있는 것 — uid·홈, authorized_keys 내용, 홈·~/.ssh·authorized_keys 의 `ls -ldn`, `getenforce`·`ls -Zd`, 읽히는 sshd_config(.d)·RHEL 암호 정책 파일의 `PubkeyAcceptedAlgorithms`·`RequiredRSASize` — 를 읽고 순서대로 하나를 고른다: 키 종류 불가 → RSA 크기 → authorized_keys 없음 → 그 지문 없음 → 그룹·기타 쓰기 권한 → 소유자 → SELinux 레이블(Enforcing 일 때 ssh_home_t 아님) → 모름(sshd 기록 확인 안내). 해결은 실제 있는 메뉴(제목 표시줄 우클릭 > 공개 키를 이 서버에 등록… > SSH 키 만들기)나 서버에서 칠 명령으로. 못 돌리면 아무것도 내지 않는다. 문구 10개 언어(be.ssh.keyRejected 바꿈, be.ssh.keyDiag* 8개). 확인: 181 실서버에서 진단 명령을 그대로 돌린 출력으로 ED25519 → "이 서버는 ED25519 키를 받지 않습니다(서버가 받는 키: ECDSA P-384, ECDSA P-521, RSA ≥3072)", 등록 안 된 RSA 4096 → "authorized_keys 에 이 키가 없습니다" 확인. Go 시험 13개 추가(원인 8가지·끝까지 안 온 출력·방식 목록 패턴·명령 이식성·키 설명·exec 없는 서버) + 기존 키 거부 시험 4개에 보낸 키·RejectedKeys 확인. 계획서 docs/import-plans/2026-12-07-1-ssh-key-login.md(같은 날 D215 와 한 계획서) | 경유 서버의 거부·AuthorizedKeysFile 을 바꾼 서버·root 만 읽는 sshd_config 로만 막힌 경우(AllowUsers 등)는 "찾지 못함"으로 나온다. 비밀번호 로그인 때 셸이 진단 시간(보통 수십 ms, 최대 5초)만큼 늦게 열린다 |
```

```diff
diff --git a/cli-manager-cr/CHANGELOG.md b/cli-manager-cr/CHANGELOG.md
index 7ecf977..6edf419 100644
--- a/cli-manager-cr/CHANGELOG.md
+++ b/cli-manager-cr/CHANGELOG.md
@@ -5,6 +5,14 @@
 
 ---
 
+## 미배포 (2026-12-07~, 버전 미정)
+
+### 새 기능
+- **SSH 키 로그인이 안 될 때 정확한 원인과 해결 방법을 알려 준다**: 비밀번호 창의 안내에 보낸 키(종류·지문)가 붙고, 비밀번호로 로그인하면 서버에서 원인을 찾아 터미널 맨 위에 "키 로그인 실패 까닭: … 해결: …" 한 줄로 알린다 — 공개 키 미등록, 서버가 받지 않는 키 종류(예: FIPS 정책 서버의 ED25519)·RSA 최소 크기, 홈·~/.ssh·authorized_keys 권한·소유자, SELinux 레이블. 서버의 설정은 일반 사용자로 읽을 수 있는 것만 본다. (D216)
+
+### 고침
+- 서버 편집 > 로그인에서 "저장된 계정 사용"으로 고른 계정을 그 서버 하나만 쓰면, 다시 열 때 "이 서버에만 저장"으로 보이던 것을 고쳤다. 그 상태에서 키나 비밀번호를 넣고 저장하면 고른 공유 계정을 덮어쓰고 이름까지 바뀌었다. (D215)
+
 ## 1.3.0 macOS 판 (릴리스 초안, 미게시) — 맥(macOS) 지원
 
 `DariTerm-1.3.0-macos-arm64.zip` 을 공개 릴리스 저장소 v1.3.0 초안에 첨부해 두었다 — Windows 설치 파일과 함께 게시한다(D207, [docs/releases/1.3.0.md](./docs/releases/1.3.0.md)). 맥에서도 빌드·실행된다(`tools/build-macos.sh` → `build/bin/DariTerm.app`, Apple Silicon, 임시 서명 — 정식 서명·공증 전이라 다른 맥에서는 "확인되지 않은 개발자" 경고). Windows 판 동작은 바뀌지 않았다. 계획서 docs/import-plans/2026-12-05-1-macos-support.md, D199~D206.
```

```diff
diff --git a/cli-manager-cr/CLAUDE.md b/cli-manager-cr/CLAUDE.md
index 0390552..43ff89c 100644
--- a/cli-manager-cr/CLAUDE.md
+++ b/cli-manager-cr/CLAUDE.md
@@ -49,7 +49,7 @@
 | [CHANGELOG.md](./CHANGELOG.md) | 버전 이력 (배포할 때마다 한 절) |
 | [.claude/skills/dariterm-release/SKILL.md](./.claude/skills/dariterm-release/SKILL.md) | **배포 절차 skill** (`dariterm-release`): 검증 → 성격별 커밋 → 버전 올림·MSIX·설치 파일 → 배포 문서·스토어 문구·설명서·도움말 → push → 릴리스 저장소 게시(Chrome)·확인 → Partner Center 제출 안내 (1.2.0 배포에서 검증, D161·D166) |
 | [docs/releases/](./docs/releases/1.3.0.md) | 버전별 배포 안내(배포 파일·SHA256·설치·업그레이드·배포 전 확인). 최신 [1.3.0](./docs/releases/1.3.0.md) (D194, 2026-12-04, MSIX + 설치 파일 — 모니터링·통합 로그·Wails v3, 스토어 스크린샷 9장, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.2.0](./docs/releases/1.2.0.md) (D161, 2026-11-28, MSIX + 설치 파일, 같은 날 SSH 키 D162·시리얼 HEX D163·XMODEM D164 를 넣어 다시 만듦 D166, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.1.0](./docs/releases/1.1.0.md) (D123-1, 2026-11-25 에 11-25 변경을 합쳐 다시 만듦 D133, MSIX 만, 2026-11-25 스토어 제출·인증 끝남), 이전 [1.0.0](./docs/releases/1.0.0.md) (D106-1) |
-| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). [2026-12-05-1](./docs/import-plans/2026-12-05-1-macos-support.md): **맥(macOS) 지원**(D199~D206) — 외부 열기 `open`(KI-024), 클립보드·파일 선택 창·로컬 터미널(pty, 로그인 셸)·⌘ 단축키·키체인 보관함 열기(`osWrappedMac`)·자동 잠금 감지·알림, 맥 빌드 `tools/build-macos.sh`(cgo, `.app`, 임시 서명). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014). [2026-12-02-4](./docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md): **클립보드를 다른 프로그램이 잠깐 잡고 있으면 최대 0.5초 기다렸다 연다** — 복사 직후 붙여넣기가 가끔 비던 것·클립보드 시험이 흔들리던 것(D175, KI-013). [2026-12-02-5](./docs/import-plans/2026-12-02-5-sftp-resume.md): **끊긴 파일 전송을 이어 보내기**(같은 파일을 다시 보내면 묻는다 → 끝 10K 확인 → 끝나면 checksum, 서버에서 못 구하면 묻는다) + 전송 목록 [취소] 버튼(D176). [2026-12-02-6](./docs/import-plans/2026-12-02-6-ssh-key-fallback-reason.md): **SSH 키 로그인이 안 돼 비밀번호로 넘어갈 때 까닭을 비밀번호 창에**(거부 → 제목 표시줄 우클릭으로 등록 안내) + 키를 못 읽으면 비밀번호로 넘어감(D177). [2026-12-02-7](./docs/import-plans/2026-12-02-7-remote-os-info.md): **창 제목 줄에 서버 OS**(`Rocky 9.8` 처럼 짧게, 처음엔 `unknown`) — 누르고 확인하면 **지금 창의 셸에** 명령을 입력해 읽고(별도 채널 없음 → MaxSessions=1 서버도 됨) 서버 항목 `os` 에 저장(D178). SSH 는 창이 열릴 때 **백그라운드(별개 exec 채널)** 에서 한 번 읽어 바뀌면 갱신하고(달라졌으면 메인 창에 안내 한 줄) 메인 창에는 입력하지 않는다, 못 읽으면 그대로(D179 → D180). [2026-12-03-1](./docs/import-plans/2026-12-03-1-wails-v3-server-monitor.md): **Wails v3.1.0 으로 이전(D182, 빌드는 `tools/build.ps1`)** + **서버 모니터링**(D183~D187 — 별도 모니터 창 6칸, CPU·메모리 한 그래프·디스크 가장 찬 곳, 자석 붙이기, Excel 차트, Linux·macOS·FreeBSD·Windows 명령). [2026-12-04-1](./docs/import-plans/2026-12-04-1-merged-log.md): **통합 로그**(D188 — 세션 창 최대 4개의 출력을 별도 창에, 위쪽 목록 강조·✕, 필터·저장·파일로 계속 쓰기) + **보조 창 자석 공통화·같은 쪽 막기**(D189) + **줄을 백엔드가 서버 출력을 읽는 즉시 줄 단위로**(12ms 묶음 앞 출력 탭 → 줄 나누기 → 20ms 큐, 본창 경로 없앰)·**사용자 입력 에코 빼기**(D190) + **Windows 로컬 터미널(ConPTY)이 다시 그린 화면 거르기**(D191) — 처음 -1·-2 두 계획서로 썼다가 하나로 합침, 도움말 그림 2장은 md 안에 base64 |
+| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). [2026-12-05-1](./docs/import-plans/2026-12-05-1-macos-support.md): **맥(macOS) 지원**(D199~D206) — 외부 열기 `open`(KI-024), 클립보드·파일 선택 창·로컬 터미널(pty, 로그인 셸)·⌘ 단축키·키체인 보관함 열기(`osWrappedMac`)·자동 잠금 감지·알림, 맥 빌드 `tools/build-macos.sh`(cgo, `.app`, 임시 서명). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014). [2026-12-02-4](./docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md): **클립보드를 다른 프로그램이 잠깐 잡고 있으면 최대 0.5초 기다렸다 연다** — 복사 직후 붙여넣기가 가끔 비던 것·클립보드 시험이 흔들리던 것(D175, KI-013). [2026-12-02-5](./docs/import-plans/2026-12-02-5-sftp-resume.md): **끊긴 파일 전송을 이어 보내기**(같은 파일을 다시 보내면 묻는다 → 끝 10K 확인 → 끝나면 checksum, 서버에서 못 구하면 묻는다) + 전송 목록 [취소] 버튼(D176). [2026-12-02-6](./docs/import-plans/2026-12-02-6-ssh-key-fallback-reason.md): **SSH 키 로그인이 안 돼 비밀번호로 넘어갈 때 까닭을 비밀번호 창에**(거부 → 제목 표시줄 우클릭으로 등록 안내) + 키를 못 읽으면 비밀번호로 넘어감(D177). [2026-12-02-7](./docs/import-plans/2026-12-02-7-remote-os-info.md): **창 제목 줄에 서버 OS**(`Rocky 9.8` 처럼 짧게, 처음엔 `unknown`) — 누르고 확인하면 **지금 창의 셸에** 명령을 입력해 읽고(별도 채널 없음 → MaxSessions=1 서버도 됨) 서버 항목 `os` 에 저장(D178). SSH 는 창이 열릴 때 **백그라운드(별개 exec 채널)** 에서 한 번 읽어 바뀌면 갱신하고(달라졌으면 메인 창에 안내 한 줄) 메인 창에는 입력하지 않는다, 못 읽으면 그대로(D179 → D180). [2026-12-03-1](./docs/import-plans/2026-12-03-1-wails-v3-server-monitor.md): **Wails v3.1.0 으로 이전(D182, 빌드는 `tools/build.ps1`)** + **서버 모니터링**(D183~D187 — 별도 모니터 창 6칸, CPU·메모리 한 그래프·디스크 가장 찬 곳, 자석 붙이기, Excel 차트, Linux·macOS·FreeBSD·Windows 명령). [2026-12-04-1](./docs/import-plans/2026-12-04-1-merged-log.md): **통합 로그**(D188 — 세션 창 최대 4개의 출력을 별도 창에, 위쪽 목록 강조·✕, 필터·저장·파일로 계속 쓰기) + **보조 창 자석 공통화·같은 쪽 막기**(D189) + **줄을 백엔드가 서버 출력을 읽는 즉시 줄 단위로**(12ms 묶음 앞 출력 탭 → 줄 나누기 → 20ms 큐, 본창 경로 없앰)·**사용자 입력 에코 빼기**(D190) + **Windows 로컬 터미널(ConPTY)이 다시 그린 화면 거르기**(D191) — 처음 -1·-2 두 계획서로 썼다가 하나로 합침, 도움말 그림 2장은 md 안에 base64. [2026-12-07-1](./docs/import-plans/2026-12-07-1-ssh-key-login.md) **SSH 키 로그인 묶음**: **서버 편집을 다시 열 때 계정 이름이 별칭과 다르면 "저장된 계정 사용"으로**(그 계정을 쓰는 서버가 하나여도 — 전에는 "이 서버에만 저장"으로 열려 거기서 키를 넣으면 공유 계정을 덮어썼다, D215) · **키가 거부돼 비밀번호로 로그인하면 서버에서 원인을 찾아 "키 로그인 실패 까닭: … 해결: …" 한 줄로**(키 종류 정책·RSA 최소 크기·미등록·권한·소유자·SELinux, 비밀번호 창에 보낸 키 종류·지문, D216) |
 | [docs/host-settings/](./docs/host-settings/README.md) | 빌드 PC 에 설치한 도구(NSIS 등), 라이선스 서명 비밀키 위치, 점검·설치 스크립트 |
 | [.claude/known-issues.md](./.claude/known-issues.md) | 알려진 지뢰 |
 
```

---

## E. 검증 (원본 PC 에서 한 것)

- 기준: 사용자가 준 git 사본(2026-12-07)을 이 PC 의 작업 폴더에 내용 그대로 맞춘 커밋(로컬 `5e5c31e`, 두 폴더를 파일 내용으로 비교해 다른 것 0). 패치는 그 커밋과의 차이다(로컬 커밋 `09165ef`·`fdc5a3e`(D215), `a771b4a`·`e36f5dc`(D216) + 계획서 이름 바꿈).
- git 사본 상태에서 먼저: `go build`·`go vet`·`go test ./...` 통과, `tsc` 통과, vitest 80개 파일 604개 통과.
- D215·D216 을 넣은 뒤: `go build ./...`·`go vet ./internal/...`·`go test ./...` 통과, `tsc` 통과, vitest **80개 파일 605개** 통과(D215 시험 1개 더함). `tools/build.ps1` 로 `build/bin/dariterm.exe` 빌드.
- **실서버로 진단 확인**(181, Rocky 9.5, `FIPS:OSPP`, 일반 사용자 `mds`): `G_cszKeyDiagCommand` 를 그대로 서버에서 돌린 출력(`@@UID` 1001 … `@@CONF` 의 `PubkeyAcceptedAlgorithms ecdsa-sha2-nistp384,ecdsa-sha2-nistp521,rsa-sha2-256,rsa-sha2-512`·`RequiredRSASize 3072` … `@@END`)을 `diagnoseKeyOutput` 에 넣어:
  - 등록된 ED25519 → 1 "이 서버는 ED25519 키를 받지 않습니다(서버가 받는 키: ECDSA P-384, ECDSA P-521, RSA ≥3072)…"
  - 등록 안 된 RSA 4096 → 4 "서버의 ~/.ssh/authorized_keys 에 이 키(RSA 4096 SHA256:…)가 없습니다…"
  - 등록된 RSA 4096 → 8(찾지 못함) — 실제로는 이 키로 로그인이 되므로 진단까지 가지 않는다
- 앱으로 186 에서 터미널 줄이 나오는지는 사용자가 확인한다(§F 2).
- 모의 적용: 결과는 §E 끝 줄.
- 모의 적용 결과: 임시 `git worktree`(로컬 `5e5c31e` = git 사본)에 이 계획서만 넣고 §C.0·§C.1 명령을 그대로 실행 → 전제 확인 D214=1·D215/D216=0·`users >= 2`=1·keydiag.go 없음, 꺼낸 패치 SHA256 일치, `git apply --check`·`git -c core.autocrlf=false apply` 성공, 바뀐 25개 파일(새 파일 2 포함)이 원본 PC 와 **바이트까지 같다**(LF). 그 사본에서 `go vet ./internal/sshconn/ ./internal/app/` 통과, `go test ./internal/sshconn/ ./internal/app/` 통과. (`go build ./...` 는 새 사본에 화면 빌드 결과 `frontend/dist` 가 없어 루트 패키지의 embed 에서 멈춘다 — 패치와 무관, `tools/build.ps1` 이 화면부터 빌드한다.)

## F. 적용 뒤 수동 확인

| # | 조작 | 기대 |
|---|---|---|
| 1 | 서버 하나를 편집 > 로그인 > 키 파일 > "저장된 계정 사용" > 다른 서버가 안 쓰는 키 계정 선택 > 저장 → 다시 편집 | "저장된 계정 사용"이 눌려 있고 그 계정이 선택돼 있다(전에는 "이 서버에만 저장" + "저장된 키 사용 중"). 그대로 저장해도 보관함의 그 계정 이름·내용이 그대로 |
| 2 | 공개 키가 등록되지 않은 서버에 키 계정으로 접속 → 비밀번호 창 | 창 위 안내에 "서버가 이 키(RSA 4096 SHA256:…)를 받지 않았습니다. 로그인하면 서버에서 까닭을 확인해…" |
| 3 | 2에서 비밀번호로 로그인 | 터미널 맨 위(서버의 로그인 안내보다 먼저)에 "● 키 로그인 실패 까닭: 서버의 ~/.ssh/authorized_keys 에 이 키(…)가 없습니다. 해결: …" |
| 4 | FIPS 정책 서버(예: `update-crypto-policies --show` = `FIPS:OSPP`)에 ED25519 키 계정으로 접속 → 비밀번호로 로그인 | "이 서버는 ED25519 키를 받지 않습니다(서버가 받는 키: ECDSA P-384, ECDSA P-521, RSA ≥3072)…" |
| 5 | 4의 안내대로 제목 표시줄 우클릭 > "공개 키를 이 서버에 등록…" > [SSH 키 만들기] RSA 4096 → [등록] → 서버 편집에서 그 키 계정 선택 → 다시 접속 | 비밀번호 없이 키로 들어간다. 터미널에 "키 로그인 실패 까닭" 줄 없음 |
| 6 | 키로 바로 들어가는 서버에 접속 | 비밀번호 창·진단 줄 모두 없음(전과 같음) |
| 7 | 시험 서버에서 `chmod 775 ~/.ssh` 뒤 키 접속 → 비밀번호 로그인 | "~/.ssh 를 다른 사용자도 쓸 수 있어(drwxrwxr-x…)… chmod go-w ~/.ssh". 끝나면 `chmod 700 ~/.ssh` 로 되돌린다 |

---

## G. 같은 날 조사한 것 (기록)

같은 사용자의 서버 192.168.12.181(msa01-func-181, Rocky Linux 9.5, OpenSSH 8.7, 사용자 `mds`)에서 "공개 키를 저장했는데 키로 로그인이 안 된다"로 시작한 조사다. 서버에는 사용자가 알려 준 계정으로 비밀번호 로그인해 **읽기 명령만** 돌렸다(서버 설정은 바꾸지 않음).

### G.1 첫 번째 원인 — 서버 암호 정책이 ED25519 를 받지 않음

- `update-crypto-policies --show` = **`FIPS:OSPP`**, `sshd -T` 의 `pubkeyacceptedalgorithms` = `ecdsa-sha2-nistp384,ecdsa-sha2-nistp521,rsa-sha2-256,rsa-sha2-512`, `opensshserver.config` 에 `RequiredRSASize 3072`. `fips-mode-setup --check` 는 "FIPS mode is disabled. Inconsistent state detected." — 커널 FIPS 는 꺼져 있고 정책만 FIPS.
- 등록돼 있던 키(`samsung-key`)는 ED25519 → `userauth_pubkey: key type ssh-ed25519 not in PubkeyAcceptedAlgorithms [preauth]`. 같은 키가 213·215·224·204 에서는 됐다.
- 권한(700/700/600)·소유자·SELinux 레이블(`ssh_home_t`)은 정상.
- 사용자 질문에 답한 것: ED25519 가 보안이 더 높은 것은 아니다(약 128비트, ECDSA P-384 ≈ 192, RSA 3072 ≈ 128) — FIPS 인증 목록에 늦게 들어가(FIPS 186-5) RHEL 9 FIPS 정책이 SSH 에 허용하지 않을 뿐. RSA 4096 은 이 정책을 통과하고, DariTerm 의 RSA 서명은 `x/crypto` 가 `server-sig-algs` 를 보고 `rsa-sha2-512/256` 을 고르므로(`auth.go` 가 알고리즘을 제한하지 않음) 맞는다.

### G.2 두 번째 원인 — RSA 4096 공개 키가 서버에 등록되지 않음

- `Failed publickey for mds … RSA SHA256:Et/UEyrAzsn4KSOexFLrn756zmK58dSMVj95bKs8vao` — 키 종류는 통과, `authorized_keys` 에는 ED25519 한 줄뿐.
- **서버 편집에서 키 계정을 고르고 저장해도 서버에 공개 키를 올리지 않는다** — 올리는 것은 `key.install`(제목 표시줄 우클릭 > "공개 키를 이 서버에 등록…", `KeyDialogs.tsx`)뿐.
- 사용자가 처음 "공개 키를 이 서버에 등록…" 을 실행했을 때 안 됐다고 함. sshd 기록으로는 그 무렵 DariTerm 연결마다 접속 직후 명령 채널 1개(서버 OS 읽기, D180)만 있고 등록용 채널은 오지 않았다 → 앱 안에서 멈췄다. 후보: 창의 연결이 끊긴 상태("SSH로 연결된 창에서만 공개 키를 등록할 수 있습니다")·보관함 키에서 공개 키를 못 만듦·다른 서버 창. **화면 메시지를 받지 못해 확정하지 못함.** 그 뒤 01:13 UTC(10:13 KST)에 RSA 키가 `authorized_keys` 에 들어갔고 키 로그인 성공(`Accepted publickey … RSA SHA256:Et/U…`).

### G.3 그 뒤 처리

- G.1·G.2 를 앱이 스스로 찾게 한 것이 D216.
- 남은 제안(사용자 결정 대기, 구현 안 함): 키 로그인 실패 뒤 "이 키를 이 서버에 등록할까요?" 제안(D216 진단이 키 종류 불가면 대신 종류 안내), 끊긴 창에서 "공개 키를 이 서버에 등록…" 을 막거나 "먼저 다시 연결하세요" 안내.

---

## H. 부록 — 패치 전문

`<!-- FILE: 경로 -->` 다음의 `~~~~~~~~` 사이가 패치 전부다(저장소 최상위 기준, LF). §C.1 로 꺼낸다.

<!-- FILE: ssh-key-login.patch -->
~~~~~~~~diff
diff --git a/cli-manager-cr/CHANGELOG.md b/cli-manager-cr/CHANGELOG.md
index 7ecf977..6edf419 100644
--- a/cli-manager-cr/CHANGELOG.md
+++ b/cli-manager-cr/CHANGELOG.md
@@ -5,6 +5,14 @@
 
 ---
 
+## 미배포 (2026-12-07~, 버전 미정)
+
+### 새 기능
+- **SSH 키 로그인이 안 될 때 정확한 원인과 해결 방법을 알려 준다**: 비밀번호 창의 안내에 보낸 키(종류·지문)가 붙고, 비밀번호로 로그인하면 서버에서 원인을 찾아 터미널 맨 위에 "키 로그인 실패 까닭: … 해결: …" 한 줄로 알린다 — 공개 키 미등록, 서버가 받지 않는 키 종류(예: FIPS 정책 서버의 ED25519)·RSA 최소 크기, 홈·~/.ssh·authorized_keys 권한·소유자, SELinux 레이블. 서버의 설정은 일반 사용자로 읽을 수 있는 것만 본다. (D216)
+
+### 고침
+- 서버 편집 > 로그인에서 "저장된 계정 사용"으로 고른 계정을 그 서버 하나만 쓰면, 다시 열 때 "이 서버에만 저장"으로 보이던 것을 고쳤다. 그 상태에서 키나 비밀번호를 넣고 저장하면 고른 공유 계정을 덮어쓰고 이름까지 바뀌었다. (D215)
+
 ## 1.3.0 macOS 판 (릴리스 초안, 미게시) — 맥(macOS) 지원
 
 `DariTerm-1.3.0-macos-arm64.zip` 을 공개 릴리스 저장소 v1.3.0 초안에 첨부해 두었다 — Windows 설치 파일과 함께 게시한다(D207, [docs/releases/1.3.0.md](./docs/releases/1.3.0.md)). 맥에서도 빌드·실행된다(`tools/build-macos.sh` → `build/bin/DariTerm.app`, Apple Silicon, 임시 서명 — 정식 서명·공증 전이라 다른 맥에서는 "확인되지 않은 개발자" 경고). Windows 판 동작은 바뀌지 않았다. 계획서 docs/import-plans/2026-12-05-1-macos-support.md, D199~D206.
diff --git a/cli-manager-cr/CLAUDE.md b/cli-manager-cr/CLAUDE.md
index 0390552..43ff89c 100644
--- a/cli-manager-cr/CLAUDE.md
+++ b/cli-manager-cr/CLAUDE.md
@@ -49,7 +49,7 @@
 | [CHANGELOG.md](./CHANGELOG.md) | 버전 이력 (배포할 때마다 한 절) |
 | [.claude/skills/dariterm-release/SKILL.md](./.claude/skills/dariterm-release/SKILL.md) | **배포 절차 skill** (`dariterm-release`): 검증 → 성격별 커밋 → 버전 올림·MSIX·설치 파일 → 배포 문서·스토어 문구·설명서·도움말 → push → 릴리스 저장소 게시(Chrome)·확인 → Partner Center 제출 안내 (1.2.0 배포에서 검증, D161·D166) |
 | [docs/releases/](./docs/releases/1.3.0.md) | 버전별 배포 안내(배포 파일·SHA256·설치·업그레이드·배포 전 확인). 최신 [1.3.0](./docs/releases/1.3.0.md) (D194, 2026-12-04, MSIX + 설치 파일 — 모니터링·통합 로그·Wails v3, 스토어 스크린샷 9장, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.2.0](./docs/releases/1.2.0.md) (D161, 2026-11-28, MSIX + 설치 파일, 같은 날 SSH 키 D162·시리얼 HEX D163·XMODEM D164 를 넣어 다시 만듦 D166, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.1.0](./docs/releases/1.1.0.md) (D123-1, 2026-11-25 에 11-25 변경을 합쳐 다시 만듦 D133, MSIX 만, 2026-11-25 스토어 제출·인증 끝남), 이전 [1.0.0](./docs/releases/1.0.0.md) (D106-1) |
-| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). [2026-12-05-1](./docs/import-plans/2026-12-05-1-macos-support.md): **맥(macOS) 지원**(D199~D206) — 외부 열기 `open`(KI-024), 클립보드·파일 선택 창·로컬 터미널(pty, 로그인 셸)·⌘ 단축키·키체인 보관함 열기(`osWrappedMac`)·자동 잠금 감지·알림, 맥 빌드 `tools/build-macos.sh`(cgo, `.app`, 임시 서명). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014). [2026-12-02-4](./docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md): **클립보드를 다른 프로그램이 잠깐 잡고 있으면 최대 0.5초 기다렸다 연다** — 복사 직후 붙여넣기가 가끔 비던 것·클립보드 시험이 흔들리던 것(D175, KI-013). [2026-12-02-5](./docs/import-plans/2026-12-02-5-sftp-resume.md): **끊긴 파일 전송을 이어 보내기**(같은 파일을 다시 보내면 묻는다 → 끝 10K 확인 → 끝나면 checksum, 서버에서 못 구하면 묻는다) + 전송 목록 [취소] 버튼(D176). [2026-12-02-6](./docs/import-plans/2026-12-02-6-ssh-key-fallback-reason.md): **SSH 키 로그인이 안 돼 비밀번호로 넘어갈 때 까닭을 비밀번호 창에**(거부 → 제목 표시줄 우클릭으로 등록 안내) + 키를 못 읽으면 비밀번호로 넘어감(D177). [2026-12-02-7](./docs/import-plans/2026-12-02-7-remote-os-info.md): **창 제목 줄에 서버 OS**(`Rocky 9.8` 처럼 짧게, 처음엔 `unknown`) — 누르고 확인하면 **지금 창의 셸에** 명령을 입력해 읽고(별도 채널 없음 → MaxSessions=1 서버도 됨) 서버 항목 `os` 에 저장(D178). SSH 는 창이 열릴 때 **백그라운드(별개 exec 채널)** 에서 한 번 읽어 바뀌면 갱신하고(달라졌으면 메인 창에 안내 한 줄) 메인 창에는 입력하지 않는다, 못 읽으면 그대로(D179 → D180). [2026-12-03-1](./docs/import-plans/2026-12-03-1-wails-v3-server-monitor.md): **Wails v3.1.0 으로 이전(D182, 빌드는 `tools/build.ps1`)** + **서버 모니터링**(D183~D187 — 별도 모니터 창 6칸, CPU·메모리 한 그래프·디스크 가장 찬 곳, 자석 붙이기, Excel 차트, Linux·macOS·FreeBSD·Windows 명령). [2026-12-04-1](./docs/import-plans/2026-12-04-1-merged-log.md): **통합 로그**(D188 — 세션 창 최대 4개의 출력을 별도 창에, 위쪽 목록 강조·✕, 필터·저장·파일로 계속 쓰기) + **보조 창 자석 공통화·같은 쪽 막기**(D189) + **줄을 백엔드가 서버 출력을 읽는 즉시 줄 단위로**(12ms 묶음 앞 출력 탭 → 줄 나누기 → 20ms 큐, 본창 경로 없앰)·**사용자 입력 에코 빼기**(D190) + **Windows 로컬 터미널(ConPTY)이 다시 그린 화면 거르기**(D191) — 처음 -1·-2 두 계획서로 썼다가 하나로 합침, 도움말 그림 2장은 md 안에 base64 |
+| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). [2026-12-05-1](./docs/import-plans/2026-12-05-1-macos-support.md): **맥(macOS) 지원**(D199~D206) — 외부 열기 `open`(KI-024), 클립보드·파일 선택 창·로컬 터미널(pty, 로그인 셸)·⌘ 단축키·키체인 보관함 열기(`osWrappedMac`)·자동 잠금 감지·알림, 맥 빌드 `tools/build-macos.sh`(cgo, `.app`, 임시 서명). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014). [2026-12-02-4](./docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md): **클립보드를 다른 프로그램이 잠깐 잡고 있으면 최대 0.5초 기다렸다 연다** — 복사 직후 붙여넣기가 가끔 비던 것·클립보드 시험이 흔들리던 것(D175, KI-013). [2026-12-02-5](./docs/import-plans/2026-12-02-5-sftp-resume.md): **끊긴 파일 전송을 이어 보내기**(같은 파일을 다시 보내면 묻는다 → 끝 10K 확인 → 끝나면 checksum, 서버에서 못 구하면 묻는다) + 전송 목록 [취소] 버튼(D176). [2026-12-02-6](./docs/import-plans/2026-12-02-6-ssh-key-fallback-reason.md): **SSH 키 로그인이 안 돼 비밀번호로 넘어갈 때 까닭을 비밀번호 창에**(거부 → 제목 표시줄 우클릭으로 등록 안내) + 키를 못 읽으면 비밀번호로 넘어감(D177). [2026-12-02-7](./docs/import-plans/2026-12-02-7-remote-os-info.md): **창 제목 줄에 서버 OS**(`Rocky 9.8` 처럼 짧게, 처음엔 `unknown`) — 누르고 확인하면 **지금 창의 셸에** 명령을 입력해 읽고(별도 채널 없음 → MaxSessions=1 서버도 됨) 서버 항목 `os` 에 저장(D178). SSH 는 창이 열릴 때 **백그라운드(별개 exec 채널)** 에서 한 번 읽어 바뀌면 갱신하고(달라졌으면 메인 창에 안내 한 줄) 메인 창에는 입력하지 않는다, 못 읽으면 그대로(D179 → D180). [2026-12-03-1](./docs/import-plans/2026-12-03-1-wails-v3-server-monitor.md): **Wails v3.1.0 으로 이전(D182, 빌드는 `tools/build.ps1`)** + **서버 모니터링**(D183~D187 — 별도 모니터 창 6칸, CPU·메모리 한 그래프·디스크 가장 찬 곳, 자석 붙이기, Excel 차트, Linux·macOS·FreeBSD·Windows 명령). [2026-12-04-1](./docs/import-plans/2026-12-04-1-merged-log.md): **통합 로그**(D188 — 세션 창 최대 4개의 출력을 별도 창에, 위쪽 목록 강조·✕, 필터·저장·파일로 계속 쓰기) + **보조 창 자석 공통화·같은 쪽 막기**(D189) + **줄을 백엔드가 서버 출력을 읽는 즉시 줄 단위로**(12ms 묶음 앞 출력 탭 → 줄 나누기 → 20ms 큐, 본창 경로 없앰)·**사용자 입력 에코 빼기**(D190) + **Windows 로컬 터미널(ConPTY)이 다시 그린 화면 거르기**(D191) — 처음 -1·-2 두 계획서로 썼다가 하나로 합침, 도움말 그림 2장은 md 안에 base64. [2026-12-07-1](./docs/import-plans/2026-12-07-1-ssh-key-login.md) **SSH 키 로그인 묶음**: **서버 편집을 다시 열 때 계정 이름이 별칭과 다르면 "저장된 계정 사용"으로**(그 계정을 쓰는 서버가 하나여도 — 전에는 "이 서버에만 저장"으로 열려 거기서 키를 넣으면 공유 계정을 덮어썼다, D215) · **키가 거부돼 비밀번호로 로그인하면 서버에서 원인을 찾아 "키 로그인 실패 까닭: … 해결: …" 한 줄로**(키 종류 정책·RSA 최소 크기·미등록·권한·소유자·SELinux, 비밀번호 창에 보낸 키 종류·지문, D216) |
 | [docs/host-settings/](./docs/host-settings/README.md) | 빌드 PC 에 설치한 도구(NSIS 등), 라이선스 서명 비밀키 위치, 점검·설치 스크립트 |
 | [.claude/known-issues.md](./.claude/known-issues.md) | 알려진 지뢰 |
 
diff --git a/cli-manager-cr/docs/decisions.md b/cli-manager-cr/docs/decisions.md
index 527b3a2..8a1d798 100644
--- a/cli-manager-cr/docs/decisions.md
+++ b/cli-manager-cr/docs/decisions.md
@@ -242,3 +242,5 @@
 | D212 | 2026-12-06 | **맥용 사용 설명서**(사용자 요청 "맥용 메뉴얼 다시 만들어야 하지 않을까"): 원문은 Windows 판과 같은 `docs/scenarios{,.en}.md` 하나에 도움말과 같은 `::: win`/`::: mac` 구역·`[[Ctrl+C]]` 표기(D210)를 넣고, `node tools/manual/build.mjs <ko|en> --mac` 이 맥 구역을 골라 단축키를 ⌘ 기호로 바꿔 `docs/manual/DariTerm-user-manual-macos.<언어>.html/.pdf` 를 만든다(표지·안내·1·2·10장 머리 글 맥 판, PDF 는 맥이면 Chrome 원격 디버깅). 글 고르기 규칙은 `frontend/src/lib/platformText.ts` 한 곳(도구는 vite 로 읽음). 그림은 `npm run manual:figures -- --mac` — 맥 창 틀(신호등 단추)·WebKit, 가짜 백엔드가 맥 브라우저에서는 zsh·`/Users/demo`·PuTTY 없는 가져오기로 답함 → `docs/manual/img-mac`·`img-en-mac` 10장씩. 마크다운 설명서 `docs/manual/user-guide.{ko,en}.md` 는 GitHub 에서 그대로 읽히므로 구역 표기 대신 머리 안내 한 줄 + **맥 부록**(설치·키 대조표·다른 점). 함께 고침: ① 가져오기 창 안내가 flex 상자 안에서 글·코드 조각마다 칸으로 쪼개져 보이던 것(Windows 도 같음 — 글을 한 `<div>` 로 감쌈), ② 설명서 도구가 `[단추](설명)` 을 링크로 보고 괄호 설명을 지우던 것(5-3·11-3 — 이제 `./`·`http`·`#` 로 시작하는 주소만 링크) | 구역 표기가 든 `scenarios.md` 는 GitHub 표 미리 보기에서 `:::` 줄이 표를 끊는다(원문은 도구가 읽는 자료). Windows 판 설명서 PDF·그림 fig7 은 Windows PC 에서 다시 만든다(이 맥에는 Edge·맑은 고딕이 없어 모양이 달라짐) |
 | D213 | 2026-12-06 | **1.3.0 을 같은 번호로 다시 빌드하고 릴리스 초안 정리**: 사용자 "영상을 빼고 컴파일한 것과 help 파일들을 github release 에 올려줘" + 질문에 "지금 코드로 1.3.0 다시 빌드"·"초안에 올리기만"·"PDF 4개", 이어서 "ms 스토어용 설치 파일도 다시 만들어줘. 아직 ms store 에 올리지 않았다", "맥버전이 이미 올라가 있다. 충돌되지 않게", "Source code 는 빼는 것이", "설명을 영어를 메인으로". → 스토어 제출 전이라 맥 지원(D199~D211)·D212 를 넣은 지금 코드로 MSIX·설치 파일·zip 을 1.3.0 그대로 다시 만듦(12-04 해시는 올리지 않음, 새 해시는 [releases/1.3.0.md](./releases/1.3.0.md) §1). Windows 설명서 그림 20장·PDF 와 스토어 스크린샷 9장×2 도 다시 찍음(06-import 의 안내가 칸으로 쪼개져 있었음). 릴리스 저장소 v1.3.0 **초안**에 설명서 PDF 4개 첨부, 설명은 영어 먼저·한국어 뒤, 맥 zip·맥 설명 내용은 건드리지 않음. Windows 설치 파일(12.3MB)은 브라우저 도구 한 번 올리기 한도(10.4MB)를 넘어 사용자가 직접 끌어다 놓는다. GitHub 이 붙이는 Source code(zip/tar.gz)는 뺄 수 없어(저장소엔 README 뿐) 설명에 "앱 소스 아님" 안내 | 크기 약 2MB 증가는 앱 도움말의 맥 그림(D210) 때문 — Windows 빌드에서 맥 그림을 빼면 줄일 수 있음(후보). 게시(최신 지정)는 스토어 제출 뒤 사용자 지시로 |
 | D214 | 2026-12-06 | **스토어 "Windows 및 Xbox 이미지" 7종을 규칙에 맞춰 다시 만듦**: 사용자 "Windows 및 Xbox 이미지도 만들어줘". Microsoft Learn 규칙을 확인하니 16:9 슈퍼 히어로 아트는 **글자·앱 화면을 넣지 않아야** 하는데 기존 그림이 앱 스크린샷이었다 → `tools/store/logos.mjs` 를 아이콘 + 서버·연결 무늬(글자 없음) 배경으로 바꾸고, Xbox 브랜드 키 아트(584×800, 제목 필수)·Xbox 제목 히어로(1920×1080, 제목 필수 — 사용자 "실제 실행 이미지가 낫지 않나, 로고가 아니라" 에 따라 왼쪽 제목 + 오른쪽 실행 화면)·Xbox 추천 프로모션 정사각형(1080×1080, 제목 없이)을 더함. 모든 그림은 제목·아이콘을 위쪽 2/3 에(아래쪽 1/3 은 덮개 자리). 칸별 파일은 [store/README.md](./store/README.md) §2-5. 촬영용 Edge 는 `taskkill /T` 로 나무째 끔 | DariTerm 은 Xbox 를 지원하지 않아 Xbox 그림은 실제로 보이지 않을 수 있다(넣어도 무해) |
+| D215 | 2026-12-07 | **서버 편집을 다시 열 때 계정 이름이 별칭과 다르면 "저장된 계정 사용"으로 연다("2개 이상" 조건 뺌)**: 사용자 "msa01-func-181 에서 samsung rsa-4096 를 선택하고 저장했는데, 다시 열어보면 저장된 계정 사용이 선택이 안 되어 있다". 저장은 맞았다(서버 `credentialId` = 그 키 계정). 시작 규칙(spec/ui/host-editor.md §1.2)이 "계정 이름 ≠ 별칭 **그리고** 같은 계정을 쓰는 서버 2개 이상"이라, 한 서버에서만 고른 공유 계정은 "이 서버에만 저장"으로 열렸다. 그 상태에서 키·비밀번호를 넣고 저장하면 다른 서버가 안 쓰는 계정으로 보고 그 공유 계정을 덮어쓰고 이름을 별칭으로 바꿨다. **정한 것**: 이 서버 전용 계정은 언제나 별칭을 이름으로 만들어지므로 "이름 ≠ 별칭"만으로 공유로 본다. 확인: 서버 하나만 쓰는 공유 키 계정이 "저장된 계정 사용" + 그 계정 선택으로 열리고 저장해도 `cred.save` 가 없는 시험, 프런트 전체 시험 통과. 처음에는 git 사본을 받기 전의 로컬에서 D192 로 붙였다가 git 의 D192(하네스)와 겹쳐 D215 로 바꿨다. 계획서 docs/import-plans/2026-12-07-1-ssh-key-login.md(같은 날 D216 과 한 계획서, 처음 이름 2026-12-07-1-shared-cred-reopen.md) | 전용 계정을 쓰던 서버의 별칭을 나중에 바꾸면 "저장된 계정 사용"으로 열린다(같은 계정이 선택돼 접속은 같다). 새 비밀번호를 넣으려면 "이 서버에만 저장"으로 바꿔 넣으면 된다 |
+| D216 | 2026-12-07 | **SSH 키가 거부돼 비밀번호로 로그인하면 서버에서 원인을 찾아 해결 방법과 함께 알린다**: msd-func01-186 의 비밀번호 창("서버가 이 키를 받지 않았습니다 — 공개 키가 등록되지 않은 것 같습니다")을 보고 사용자 "정확한 문제와 해결 방법이 안 보이는데?". 같은 날 msa01-func-181 에서 손으로 찾은 원인은 둘이었다 — 암호 정책 `FIPS:OSPP` 가 ED25519 를 받지 않음(sshd 로그 `key type ssh-ed25519 not in PubkeyAcceptedAlgorithms`), 바꾼 RSA 4096 의 공개 키를 등록하지 않음. SSH 표준은 거부 이유를 클라이언트에 주지 않는다. **정한 것**: (a) 비밀번호 창 안내에 보낸 키 "종류 지문"을 붙이고 "로그인하면 까닭을 확인해 알린다"로. (b) 거부로 넘어가 비밀번호로 로그인에 성공하면 셸을 열기 전에 exec 채널로 `sh -c '…'` 한 줄(시한 5초)을 돌려 일반 사용자 권한으로 읽을 수 있는 것 — uid·홈, authorized_keys 내용, 홈·~/.ssh·authorized_keys 의 `ls -ldn`, `getenforce`·`ls -Zd`, 읽히는 sshd_config(.d)·RHEL 암호 정책 파일의 `PubkeyAcceptedAlgorithms`·`RequiredRSASize` — 를 읽고 순서대로 하나를 고른다: 키 종류 불가 → RSA 크기 → authorized_keys 없음 → 그 지문 없음 → 그룹·기타 쓰기 권한 → 소유자 → SELinux 레이블(Enforcing 일 때 ssh_home_t 아님) → 모름(sshd 기록 확인 안내). 해결은 실제 있는 메뉴(제목 표시줄 우클릭 > 공개 키를 이 서버에 등록… > SSH 키 만들기)나 서버에서 칠 명령으로. 못 돌리면 아무것도 내지 않는다. 문구 10개 언어(be.ssh.keyRejected 바꿈, be.ssh.keyDiag* 8개). 확인: 181 실서버에서 진단 명령을 그대로 돌린 출력으로 ED25519 → "이 서버는 ED25519 키를 받지 않습니다(서버가 받는 키: ECDSA P-384, ECDSA P-521, RSA ≥3072)", 등록 안 된 RSA 4096 → "authorized_keys 에 이 키가 없습니다" 확인. Go 시험 13개 추가(원인 8가지·끝까지 안 온 출력·방식 목록 패턴·명령 이식성·키 설명·exec 없는 서버) + 기존 키 거부 시험 4개에 보낸 키·RejectedKeys 확인. 계획서 docs/import-plans/2026-12-07-1-ssh-key-login.md(같은 날 D215 와 한 계획서) | 경유 서버의 거부·AuthorizedKeysFile 을 바꾼 서버·root 만 읽는 sshd_config 로만 막힌 경우(AllowUsers 등)는 "찾지 못함"으로 나온다. 비밀번호 로그인 때 셸이 진단 시간(보통 수십 ms, 최대 5초)만큼 늦게 열린다 |
diff --git a/cli-manager-cr/frontend/src/screens/HostEditor.keyfile.test.tsx b/cli-manager-cr/frontend/src/screens/HostEditor.keyfile.test.tsx
index f24c21b..53c75f3 100644
--- a/cli-manager-cr/frontend/src/screens/HostEditor.keyfile.test.tsx
+++ b/cli-manager-cr/frontend/src/screens/HostEditor.keyfile.test.tsx
@@ -173,6 +173,17 @@ describe('키 파일 이름 표시 (D168)', () => {
     expect(t.calls.some((c) => c.channel === 'cred.save')).toBe(false);
   });
 
+  it('저장된 계정 사용: 그 계정을 쓰는 서버가 이 서버 하나여도 다시 열면 "저장된 계정 사용"으로 연다 (D215)', async () => {
+    const shared: CredMeta = { id: 'c-rsa', name: 'samsung rsa-4096', kind: 'key', username: '', updatedAt: 1 };
+    const t = await open([host('h1', { credentialId: 'c-rsa' })], [shared], 'h1');
+    await waitFor(() => expect(screen.getByRole('button', { name: '저장된 계정 사용' }).getAttribute('aria-pressed')).toBe('true'));
+    expect(screen.getAllByRole('combobox').some((s) => (s as HTMLSelectElement).value === 'c-rsa')).toBe(true);
+    fireEvent.click(screen.getByRole('button', { name: '저장' }));
+    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
+    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.credentialId).toBe('c-rsa');
+    expect(t.calls.some((c) => c.channel === 'cred.save')).toBe(false);
+  });
+
   it('저장된 계정 사용: 이름을 모르면 ~/.ssh 에서 찾고, 그래도 없으면 기록 방법을 안내한다 (D170)', async () => {
     const shared: CredMeta = { id: 'c-shared', name: '배포 키', kind: 'key', username: 'deploy', updatedAt: 1 };
     const two = [host('h1', { credentialId: 'c-shared' }), host('h2', { alias: 'web2', credentialId: 'c-shared' })];
diff --git a/cli-manager-cr/frontend/src/screens/HostEditor.tsx b/cli-manager-cr/frontend/src/screens/HostEditor.tsx
index 79f4abf..584876e 100644
--- a/cli-manager-cr/frontend/src/screens/HostEditor.tsx
+++ b/cli-manager-cr/frontend/src/screens/HostEditor.tsx
@@ -165,7 +165,8 @@ export function HostEditor({ hostId, groupId }: Props) {
   const tmuxCardShown = isSsh || (isLocal && (!isWindows || isWslShell(localShell)));
   const tmuxOn = keepSession ?? (isNew && isLocal && tmuxAvail);
 
-  // 공유 계정 시작 규칙(§1.2): 계정 이름이 별칭과 다르고 같은 계정을 쓰는 서버가 2개 이상.
+  // 공유 계정 시작 규칙(§1.2, D215): 계정 이름이 별칭과 다르면 "저장된 계정 사용"으로 연다.
+  // 이 서버 전용 계정은 별칭을 이름으로 만들어지므로, 쓰는 서버가 하나뿐인 공유 계정도 공유로 본다.
   useEffect(() => {
     const b = getBackend();
     void b.invoke<CredMeta[]>('cred.list').then((list) => {
@@ -173,8 +174,7 @@ export function HostEditor({ hostId, groupId }: Props) {
       if (!modeDecided.current && original?.credentialId) {
         modeDecided.current = true;
         const cred = (list ?? []).find((c) => c.id === original.credentialId);
-        const users = hosts.filter((h) => h.credentialId === original.credentialId).length;
-        if (cred && cred.name !== original.alias && users >= 2) {
+        if (cred && cred.name !== original.alias) {
           setAccountMode('shared');
           setSharedCredId(original.credentialId);
         }
diff --git a/cli-manager-cr/internal/app/ssh_app.go b/cli-manager-cr/internal/app/ssh_app.go
index b078079..68f0c12 100644
--- a/cli-manager-cr/internal/app/ssh_app.go
+++ b/cli-manager-cr/internal/app/ssh_app.go
@@ -96,6 +96,10 @@ func (pService *Service) sshDialer(record hostRecord) (session.Dialer, func()) {
 		if allowSave {
 			pService.afterSshLogin(record, conn, notify)
 		}
+		// 키가 거부돼 비밀번호로 들어왔으면 서버에서 원인을 찾아 해결 방법과 함께 알린다(D216). 셸보다 먼저 — 서버 출력과 섞이지 않게.
+		if szDiag := conn.DiagnoseRejectedKeys(); szDiag != "" {
+			notify(szDiag)
+		}
 		shell, errShell := sshconn.OpenShellWith(conn, record.M_szTermType, 120, 32,
 			sshconn.ShellOptions{AgentForward: record.M_bAgentForward, Notice: notify})
 		if errShell != nil {
diff --git a/cli-manager-cr/internal/sshconn/client.go b/cli-manager-cr/internal/sshconn/client.go
index 661db10..03469f6 100644
--- a/cli-manager-cr/internal/sshconn/client.go
+++ b/cli-manager-cr/internal/sshconn/client.go
@@ -21,16 +21,18 @@ var ErrNoUsername = i18n.NewError("be.ssh.noUser")
 
 // Conn 은 대상 서버까지의 SSH 연결이다. 점프 호스트가 있으면 Hops 에 그 연결들을 가진다.
 type Conn struct {
-	Client     *ssh.Client
-	Hops       []*ssh.Client
-	Username   string
-	Asked      askedSecret // 대상 서버의 비밀번호 입력 결과 (인증 성공 후 저장 판단에 쓴다)
-	mtxSftp    sync.Mutex
-	sftpClient *sftp.Client
-	chClosed   chan struct{} // Close 때 닫힌다 (keepalive 루프 종료용)
-	onceClose  sync.Once
-	onceAgent  sync.Once // 에이전트 전달 채널 처리기는 연결마다 한 번만 등록한다 (D111)
-	errAgent   error     // onceAgent 의 결과
+	Client   *ssh.Client
+	Hops     []*ssh.Client
+	Username string
+	Asked    askedSecret // 대상 서버의 비밀번호 입력 결과 (인증 성공 후 저장 판단에 쓴다)
+	// RejectedKeys 는 서버가 받지 않아 비밀번호로 넘어간 키들이다 — 그렇게 로그인했을 때만 (로그인 뒤 원인 진단, D216).
+	RejectedKeys []ssh.PublicKey
+	mtxSftp      sync.Mutex
+	sftpClient   *sftp.Client
+	chClosed     chan struct{} // Close 때 닫힌다 (keepalive 루프 종료용)
+	onceClose    sync.Once
+	onceAgent    sync.Once // 에이전트 전달 채널 처리기는 연결마다 한 번만 등록한다 (D111)
+	errAgent     error     // onceAgent 의 결과
 }
 
 // Close 는 대상과 모든 점프 연결을 닫는다 (protocols.md §2.4). 두 번 불러도 안전하다.
@@ -107,7 +109,7 @@ func Connect(tgt *Target, store HostKeyStore, prompt Prompter, notice func(strin
 	client, errHandshake := handshake(conn, addr, config)
 	if errHandshake == nil {
 		rememberWorking(tgt, szUsername, asked)
-		return &Conn{Client: client, Hops: hops, Username: szUsername, Asked: *asked, chClosed: make(chan struct{})}, nil
+		return &Conn{Client: client, Hops: hops, Username: szUsername, Asked: *asked, RejectedKeys: pWatch.rejectedKeys(), chClosed: make(chan struct{})}, nil
 	}
 	if !isAuthFailure(errHandshake) {
 		_ = conn.Close()
@@ -136,7 +138,7 @@ func Connect(tgt *Target, store HostKeyStore, prompt Prompter, notice func(strin
 		client, errPw := handshake(nextConn, addr, cfgPw)
 		if errPw == nil {
 			rememberWorking(tgt, szUsername, asked)
-			return &Conn{Client: client, Hops: hops, Username: szUsername, Asked: *asked, chClosed: make(chan struct{})}, nil
+			return &Conn{Client: client, Hops: hops, Username: szUsername, Asked: *asked, RejectedKeys: pWatch.rejectedKeys(), chClosed: make(chan struct{})}, nil
 		}
 		if !isAuthFailure(errPw) {
 			closeHops(hops)
diff --git a/cli-manager-cr/internal/sshconn/keydiag.go b/cli-manager-cr/internal/sshconn/keydiag.go
new file mode 100644
index 0000000..f27dacd
--- /dev/null
+++ b/cli-manager-cr/internal/sshconn/keydiag.go
@@ -0,0 +1,410 @@
+package sshconn
+
+import (
+	"crypto/rsa"
+	"path"
+	"strconv"
+	"strings"
+	"time"
+
+	"dariterm/internal/i18n"
+
+	"golang.org/x/crypto/ssh"
+)
+
+// SSH 키 로그인이 거부돼 비밀번호로 들어간 뒤, 서버에서 거부 원인을 찾아 해결 방법과 함께 알린다
+// (protocols.md §2.2 "로그인 뒤 원인 진단", D216).
+//
+// SSH 표준은 서버가 키를 거부한 이유를 클라이언트에 알려 주지 않는다. 그래서 비밀번호로 로그인한 연결에서
+// 터미널과 별개의 exec 채널로 **일반 사용자 권한으로 읽을 수 있는 것만** 읽어 원인을 고른다:
+//   - 서버가 받는 키 종류(PubkeyAcceptedAlgorithms)·RSA 최소 크기(RequiredRSASize) — sshd 설정은 보통 root 만 읽지만,
+//     RHEL 계열의 암호 정책 파일(/etc/crypto-policies/back-ends/opensshserver.config)은 누구나 읽는다.
+//   - ~/.ssh/authorized_keys 에 보낸 키의 지문이 있는지
+//   - 홈·~/.ssh·authorized_keys 의 권한(다른 사용자가 쓸 수 있으면 sshd 가 무시한다)·소유자
+//   - SELinux 가 켜져 있으면 ~/.ssh·authorized_keys 의 레이블(ssh_home_t 가 아니면 sshd 가 읽지 못한다)
+
+// G_cszKeyDiagCommand 는 진단에 읽을 것들을 표지 줄(@@…)로 나눠 내보내는 명령이다.
+//   - 사용자의 로그인 셸이 무엇이든(bash·zsh·csh·fish) 바깥을 sh -c '…' 한 줄로 감싼다.
+//     안에는 작은따옴표·느낌표(csh 기록 치환)·줄바꿈을 쓰지 않는다.
+//   - 실패해도 다음 항목으로 넘어간다(없는 파일·명령은 오류를 버린다).
+const G_cszKeyDiagCommand = `sh -c '` +
+	`f="$HOME/.ssh/authorized_keys"; ` +
+	`echo "@@UID"; id -u; ` +
+	`echo "@@HOME"; echo "$HOME"; ` +
+	`echo "@@AK"; if [ -f "$f" ]; then echo present; cat "$f" 2>/dev/null; else echo missing; fi; ` +
+	`echo "@@LS"; for p in "$HOME" "$HOME/.ssh" "$f"; do echo "$p"; ls -ldn "$p" 2>/dev/null || echo none; done; ` +
+	`echo "@@SE"; getenforce 2>/dev/null; ` +
+	`echo "@@LBL"; for p in "$HOME/.ssh" "$f"; do ls -Zd "$p" 2>/dev/null; done; ` +
+	`echo "@@CONF"; for c in /etc/ssh/sshd_config.d/*.conf /etc/ssh/sshd_config /etc/crypto-policies/back-ends/opensshserver.config; do ` +
+	`if [ -r "$c" ]; then grep -iE "^(PubkeyAcceptedAlgorithms|PubkeyAcceptedKeyTypes|RequiredRSASize)[[:space:]]" "$c" 2>/dev/null; fi; done; ` +
+	`echo "@@END"'`
+
+// g_durKeyDiag 는 진단 명령의 시한이다. 넘으면 진단 없이 넘어간다(로그인은 그대로).
+var g_durKeyDiag = 5 * time.Second
+
+// 진단 결과의 종류.
+const (
+	g_cszKeyDiagType          = "type"          // 서버 정책이 이 키 종류를 받지 않음
+	g_cszKeyDiagRsaSize       = "rsaSize"       // RSA 키가 서버의 최소 크기보다 작음
+	g_cszKeyDiagNoFile        = "noFile"        // ~/.ssh/authorized_keys 가 없음
+	g_cszKeyDiagNotRegistered = "notRegistered" // authorized_keys 에 이 키가 없음
+	g_cszKeyDiagPerm          = "perm"          // 홈·~/.ssh·authorized_keys 를 다른 사용자가 쓸 수 있음
+	g_cszKeyDiagOwner         = "owner"         // 소유자가 로그인 사용자(또는 root)가 아님
+	g_cszKeyDiagSelinux       = "selinux"       // SELinux 레이블이 ssh_home_t 가 아님
+	g_cszKeyDiagUnknown       = "unknown"       // 읽을 수 있는 것으로는 원인을 찾지 못함
+)
+
+// keyDiagFinding 은 진단 결과 하나다.
+type keyDiagFinding struct {
+	Kind    string
+	Key     ssh.PublicKey
+	Allowed string // type: 서버가 받는 키(사람이 읽는 이름)
+	MinBits int    // rsaSize
+	Bits    int    // rsaSize
+	Path    string // perm·owner·selinux: ~ 로 줄인 경로
+	Mode    string // perm: ls 의 권한 글자
+	Owner   string // owner: 숫자 uid
+	Label   string // selinux
+}
+
+// DiagnoseRejectedKeys 는 키가 거부돼 비밀번호로 로그인한 연결이면 서버에서 원인을 찾아 터미널에 보일 안내 한 줄을 돌려준다.
+// 거부된 키가 없거나(키로 들어왔거나 키 로그인을 하려던 접속이 아님), 명령을 못 돌렸으면(채널 거부·시간 초과) 빈 글자.
+func (pConn *Conn) DiagnoseRejectedKeys() string {
+	if pConn == nil || len(pConn.RejectedKeys) == 0 {
+		return ""
+	}
+	bOut, errRun := pConn.OutputTimeout(G_cszKeyDiagCommand, g_durKeyDiag)
+	if errRun != nil || len(bOut) == 0 {
+		return ""
+	}
+	finding, bOk := diagnoseKeyOutput(string(bOut), pConn.RejectedKeys)
+	if !bOk {
+		return ""
+	}
+	return finding.message(pConn.Username)
+}
+
+// keyDiagInput 은 진단 명령의 출력을 나눈 것이다.
+type keyDiagInput struct {
+	szUid      string
+	szHome     string
+	bAkPresent bool
+	bAkSeen    bool            // @@AK 를 읽었다
+	mAkFps     map[string]bool // authorized_keys 의 지문
+	slLs       []lsEntry       // 홈·~/.ssh·authorized_keys 순
+	bSelinux   bool            // getenforce = Enforcing
+	slLabels   []labelEntry
+	mConf      map[string]string // 소문자 키워드 → 첫 값
+	bEnd       bool
+}
+
+type lsEntry struct {
+	szPath  string
+	szMode  string // 예: drwx------.
+	szOwner string // 숫자 uid
+	bExists bool
+}
+
+type labelEntry struct {
+	szPath  string
+	szLabel string
+}
+
+// parseKeyDiag 는 G_cszKeyDiagCommand 의 출력을 읽는다.
+func parseKeyDiag(szOut string) keyDiagInput {
+	in := keyDiagInput{mAkFps: map[string]bool{}, mConf: map[string]string{}}
+	szSection := ""
+	var szLsPath string
+	bAkFirst := false
+	for _, szRaw := range strings.Split(strings.ReplaceAll(szOut, "\r\n", "\n"), "\n") {
+		szLine := strings.TrimRight(szRaw, "\r")
+		if strings.HasPrefix(szLine, "@@") {
+			szSection = strings.TrimSpace(szLine[2:])
+			bAkFirst = szSection == "AK"
+			if szSection == "END" {
+				in.bEnd = true
+			}
+			continue
+		}
+		szTrim := strings.TrimSpace(szLine)
+		switch szSection {
+		case "UID":
+			if szTrim != "" && in.szUid == "" {
+				in.szUid = szTrim
+			}
+		case "HOME":
+			if szTrim != "" && in.szHome == "" {
+				in.szHome = szTrim
+			}
+		case "AK":
+			if bAkFirst {
+				bAkFirst = false
+				in.bAkSeen = true
+				in.bAkPresent = szTrim == "present"
+				continue
+			}
+			if szTrim == "" || strings.HasPrefix(szTrim, "#") {
+				continue
+			}
+			if pub, _, _, _, errParse := ssh.ParseAuthorizedKey([]byte(szTrim)); errParse == nil {
+				in.mAkFps[ssh.FingerprintSHA256(pub)] = true
+			}
+		case "LS":
+			if szTrim == "" {
+				continue
+			}
+			if szLsPath == "" {
+				szLsPath = szTrim
+				continue
+			}
+			entry := lsEntry{szPath: szLsPath}
+			if szTrim != "none" {
+				if slFields := strings.Fields(szTrim); len(slFields) >= 3 {
+					entry.szMode, entry.szOwner, entry.bExists = slFields[0], slFields[2], true
+				}
+			}
+			in.slLs = append(in.slLs, entry)
+			szLsPath = ""
+		case "SE":
+			if strings.EqualFold(szTrim, "Enforcing") {
+				in.bSelinux = true
+			}
+		case "LBL":
+			if slFields := strings.Fields(szTrim); len(slFields) >= 2 {
+				entry := labelEntry{szPath: slFields[len(slFields)-1]}
+				for _, szField := range slFields[:len(slFields)-1] {
+					if strings.Count(szField, ":") >= 2 {
+						entry.szLabel = szField
+					}
+				}
+				if entry.szLabel != "" {
+					in.slLabels = append(in.slLabels, entry)
+				}
+			}
+		case "CONF":
+			slFields := strings.Fields(szTrim)
+			if len(slFields) < 2 {
+				continue
+			}
+			szKey := strings.ToLower(slFields[0])
+			if szKey == "pubkeyacceptedkeytypes" { // 옛 이름
+				szKey = "pubkeyacceptedalgorithms"
+			}
+			if _, bSeen := in.mConf[szKey]; !bSeen { // sshd 는 처음 읽은 값을 쓴다
+				in.mConf[szKey] = strings.Join(slFields[1:], " ")
+			}
+		}
+	}
+	return in
+}
+
+// diagnoseKeyOutput 은 진단 출력과 거부된 키로 원인을 고른다. 출력이 끝까지 오지 않았으면 false.
+// 키가 여럿이면(에이전트) 첫 키(계정의 키가 먼저다)로 본다.
+func diagnoseKeyOutput(szOut string, slKeys []ssh.PublicKey) (keyDiagFinding, bool) {
+	in := parseKeyDiag(szOut)
+	if !in.bEnd || len(slKeys) == 0 {
+		return keyDiagFinding{}, false
+	}
+	key := slKeys[0]
+	finding := keyDiagFinding{Key: key}
+	// 1) 서버 정책이 이 키 종류·크기를 받지 않는다 — 등록돼 있어도 안 된다.
+	if szList, bOk := in.mConf["pubkeyacceptedalgorithms"]; bOk && !algorithmsAllow(szList, keyAlgorithms(key)) {
+		finding.Kind = g_cszKeyDiagType
+		finding.Allowed = readableAlgorithms(szList, in.mConf["requiredrsasize"])
+		return finding, true
+	}
+	if iBits := rsaBits(key); iBits > 0 {
+		if iMin, errAtoi := strconv.Atoi(strings.TrimSpace(in.mConf["requiredrsasize"])); errAtoi == nil && iBits < iMin {
+			finding.Kind, finding.MinBits, finding.Bits = g_cszKeyDiagRsaSize, iMin, iBits
+			return finding, true
+		}
+	}
+	// 2) 등록돼 있지 않다.
+	if in.bAkSeen && !in.bAkPresent {
+		finding.Kind = g_cszKeyDiagNoFile
+		return finding, true
+	}
+	if in.bAkSeen && !in.mAkFps[ssh.FingerprintSHA256(key)] {
+		finding.Kind = g_cszKeyDiagNotRegistered
+		return finding, true
+	}
+	// 3) 등록돼 있는데 sshd 가 파일을 쓰지 못한다: 권한·소유자 → SELinux.
+	for _, entry := range in.slLs {
+		if !entry.bExists {
+			continue
+		}
+		if len(entry.szMode) >= 9 && (entry.szMode[5] == 'w' || entry.szMode[8] == 'w') {
+			finding.Kind, finding.Path, finding.Mode = g_cszKeyDiagPerm, shortHome(entry.szPath, in.szHome), entry.szMode
+			return finding, true
+		}
+		if in.szUid != "" && entry.szOwner != in.szUid && entry.szOwner != "0" {
+			finding.Kind, finding.Path, finding.Owner = g_cszKeyDiagOwner, shortHome(entry.szPath, in.szHome), entry.szOwner
+			return finding, true
+		}
+	}
+	if in.bSelinux {
+		for _, entry := range in.slLabels {
+			if !strings.Contains(entry.szLabel, ":ssh_home_t:") {
+				finding.Kind, finding.Path, finding.Label = g_cszKeyDiagSelinux, shortHome(entry.szPath, in.szHome), entry.szLabel
+				return finding, true
+			}
+		}
+	}
+	finding.Kind = g_cszKeyDiagUnknown
+	return finding, true
+}
+
+// message 는 진단 결과를 터미널 안내 한 줄로 만든다.
+func (finding keyDiagFinding) message(szUser string) string {
+	szKey := DescribeKey(finding.Key)
+	switch finding.Kind {
+	case g_cszKeyDiagType:
+		return i18n.T("be.ssh.keyDiagType", "type", algorithmName(finding.Key.Type()), "allowed", finding.Allowed)
+	case g_cszKeyDiagRsaSize:
+		return i18n.T("be.ssh.keyDiagRsaSize", "min", finding.MinBits, "bits", finding.Bits)
+	case g_cszKeyDiagNoFile:
+		return i18n.T("be.ssh.keyDiagNoFile", "key", szKey)
+	case g_cszKeyDiagNotRegistered:
+		return i18n.T("be.ssh.keyDiagNotRegistered", "key", szKey)
+	case g_cszKeyDiagPerm:
+		return i18n.T("be.ssh.keyDiagPerm", "path", finding.Path, "mode", finding.Mode)
+	case g_cszKeyDiagOwner:
+		return i18n.T("be.ssh.keyDiagOwner", "path", finding.Path, "owner", finding.Owner, "user", szUser)
+	case g_cszKeyDiagSelinux:
+		return i18n.T("be.ssh.keyDiagSelinux", "path", finding.Path, "label", finding.Label)
+	}
+	return i18n.T("be.ssh.keyDiagUnknown", "key", szKey)
+}
+
+// keyAlgorithms 는 이 키로 서명할 수 있는 방식들이다 (서버의 PubkeyAcceptedAlgorithms 와 견준다).
+func keyAlgorithms(pub ssh.PublicKey) []string {
+	if pub.Type() == ssh.KeyAlgoRSA {
+		return []string{ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256, ssh.KeyAlgoRSA}
+	}
+	return []string{pub.Type()}
+}
+
+// algorithmsAllow 는 sshd 의 방식 목록(쉼표, * ? 패턴)이 이 키의 방식 중 하나라도 받는지다.
+// 목록이 +(기본에 더함)·^(앞에 붙임)로 시작하면 기본 목록을 모르니 받는다고 본다. -(기본에서 뺌)이면 모두 빠질 때만 받지 않는다.
+func algorithmsAllow(szList string, slAlgos []string) bool {
+	szList = strings.TrimSpace(szList)
+	if szList == "" || strings.HasPrefix(szList, "+") || strings.HasPrefix(szList, "^") {
+		return true
+	}
+	if strings.HasPrefix(szList, "-") {
+		for _, szAlgo := range slAlgos {
+			if !matchAnyPattern(szList[1:], szAlgo) {
+				return true
+			}
+		}
+		return false
+	}
+	for _, szAlgo := range slAlgos {
+		if matchAnyPattern(szList, szAlgo) {
+			return true
+		}
+	}
+	return false
+}
+
+func matchAnyPattern(szList string, szAlgo string) bool {
+	for _, szPattern := range strings.Split(szList, ",") {
+		szPattern = strings.TrimSpace(szPattern)
+		if szPattern == "" || strings.HasPrefix(szPattern, "!") {
+			continue
+		}
+		if bMatch, _ := path.Match(szPattern, szAlgo); bMatch {
+			return true
+		}
+	}
+	return false
+}
+
+// readableAlgorithms 는 sshd 의 방식 목록을 사람이 읽는 키 이름으로 바꾼다 (같은 이름은 한 번). 예: "ECDSA P-384, ECDSA P-521, RSA ≥3072".
+func readableAlgorithms(szList string, szRsaMin string) string {
+	var slNames []string
+	mSeen := map[string]bool{}
+	for _, szAlgo := range strings.Split(strings.TrimLeft(strings.TrimSpace(szList), "+-^"), ",") {
+		szAlgo = strings.TrimSpace(szAlgo)
+		if szAlgo == "" || strings.HasPrefix(szAlgo, "!") {
+			continue
+		}
+		szName := algorithmName(szAlgo)
+		if szName == "RSA" {
+			if iMin, errAtoi := strconv.Atoi(strings.TrimSpace(szRsaMin)); errAtoi == nil && iMin > 0 {
+				szName = "RSA ≥" + strconv.Itoa(iMin)
+			}
+		}
+		if !mSeen[szName] {
+			mSeen[szName] = true
+			slNames = append(slNames, szName)
+		}
+	}
+	return strings.Join(slNames, ", ")
+}
+
+// algorithmName 은 서명 방식의 사람이 읽는 키 이름이다. 모르는 것은 그대로.
+func algorithmName(szAlgo string) string {
+	switch {
+	case szAlgo == ssh.KeyAlgoED25519:
+		return "ED25519"
+	case szAlgo == ssh.KeyAlgoRSA || strings.HasPrefix(szAlgo, "rsa-sha2-"):
+		return "RSA"
+	case strings.HasPrefix(szAlgo, "ecdsa-sha2-nistp"):
+		return "ECDSA P-" + strings.TrimPrefix(szAlgo, "ecdsa-sha2-nistp")
+	case szAlgo == ssh.KeyAlgoDSA:
+		return "DSA"
+	}
+	return szAlgo
+}
+
+// rsaBits 는 RSA 키의 비트 수다. RSA 가 아니면 0.
+func rsaBits(pub ssh.PublicKey) int {
+	if pub.Type() != ssh.KeyAlgoRSA {
+		return 0
+	}
+	if crypto, bOk := pub.(ssh.CryptoPublicKey); bOk {
+		if rsaPub, bRsa := crypto.CryptoPublicKey().(*rsa.PublicKey); bRsa {
+			return rsaPub.N.BitLen()
+		}
+	}
+	return 0
+}
+
+// DescribeKey 는 공개 키를 사람이 읽는 한 줄로 쓴다. 예: "RSA 4096 SHA256:Et/U…", "ED25519 SHA256:RIlI…".
+func DescribeKey(pub ssh.PublicKey) string {
+	if pub == nil {
+		return ""
+	}
+	szName := algorithmName(pub.Type())
+	if iBits := rsaBits(pub); iBits > 0 {
+		szName += " " + strconv.Itoa(iBits)
+	}
+	return szName + " " + ssh.FingerprintSHA256(pub)
+}
+
+// DescribeKeys 는 여러 키를 ", " 로 잇는다(최대 3개, 넘으면 " 외 N개" 대신 "…").
+func DescribeKeys(slKeys []ssh.PublicKey) string {
+	var slParts []string
+	for iIdx, pub := range slKeys {
+		if iIdx == 3 {
+			slParts = append(slParts, "…")
+			break
+		}
+		slParts = append(slParts, DescribeKey(pub))
+	}
+	return strings.Join(slParts, ", ")
+}
+
+// shortHome 은 홈 경로를 ~ 로 줄인다.
+func shortHome(szPath string, szHome string) string {
+	if szHome != "" && szHome != "/" {
+		if szPath == szHome {
+			return "~"
+		}
+		if strings.HasPrefix(szPath, szHome+"/") {
+			return "~" + szPath[len(szHome):]
+		}
+	}
+	return szPath
+}
diff --git a/cli-manager-cr/internal/sshconn/keydiag_test.go b/cli-manager-cr/internal/sshconn/keydiag_test.go
new file mode 100644
index 0000000..7aa5ec1
--- /dev/null
+++ b/cli-manager-cr/internal/sshconn/keydiag_test.go
@@ -0,0 +1,278 @@
+package sshconn
+
+import (
+	"crypto/rand"
+	"crypto/rsa"
+	"strings"
+	"testing"
+	"time"
+
+	"dariterm/internal/i18n"
+
+	"golang.org/x/crypto/ssh"
+)
+
+// 키가 거부돼 비밀번호로 들어간 뒤 서버에서 원인을 찾는다 (D216, protocols.md §2.2).
+// 출력 모양은 2026-12-07 실서버(Rocky 9.5, crypto policy FIPS:OSPP)에서 일반 사용자로 읽은 것과 같다.
+
+func rsaPub(t *testing.T, iBits int) ssh.PublicKey {
+	t.Helper()
+	key, errGen := rsa.GenerateKey(rand.Reader, iBits)
+	if errGen != nil {
+		t.Fatal(errGen)
+	}
+	pub, errPub := ssh.NewPublicKey(&key.PublicKey)
+	if errPub != nil {
+		t.Fatal(errPub)
+	}
+	return pub
+}
+
+// diagOut 은 진단 명령의 출력이다. ak 는 authorized_keys 에 든 키(nil 이면 파일 없음), 나머지는 바꿀 부분.
+type diagOut struct {
+	ak       []ssh.PublicKey
+	sshMode  string // ~/.ssh 의 권한 글자
+	akOwner  string // authorized_keys 의 uid
+	label    string // authorized_keys 의 SELinux 레이블
+	selinux  string
+	conf     string // @@CONF 아래 줄들
+	noEnd    bool
+	noAkFile bool
+}
+
+func (d diagOut) String() string {
+	if d.sshMode == "" {
+		d.sshMode = "drwx------."
+	}
+	if d.akOwner == "" {
+		d.akOwner = "1001"
+	}
+	if d.label == "" {
+		d.label = "unconfined_u:object_r:ssh_home_t:s0"
+	}
+	var sb strings.Builder
+	sb.WriteString("@@UID\n1001\n@@HOME\n/home/mds\n@@AK\n")
+	if d.noAkFile {
+		sb.WriteString("missing\n")
+	} else {
+		sb.WriteString("present\n")
+		for _, pub := range d.ak {
+			sb.WriteString(strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub))) + " nable@pc\n")
+		}
+	}
+	sb.WriteString("@@LS\n/home/mds\ndrwx------. 16 1001 1002 4096 Dec  7 00:46 /home/mds\n")
+	sb.WriteString("/home/mds/.ssh\n" + d.sshMode + "  2 1001 1002 4096 Dec  7 00:45 /home/mds/.ssh\n")
+	if d.noAkFile {
+		sb.WriteString("/home/mds/.ssh/authorized_keys\nnone\n")
+	} else {
+		sb.WriteString("/home/mds/.ssh/authorized_keys\n-rw-------.  1 " + d.akOwner + " 1002 105 Dec  7 00:46 /home/mds/.ssh/authorized_keys\n")
+	}
+	sb.WriteString("@@SE\n" + d.selinux + "\n@@LBL\nunconfined_u:object_r:ssh_home_t:s0 /home/mds/.ssh\n")
+	if !d.noAkFile {
+		sb.WriteString(d.label + " /home/mds/.ssh/authorized_keys\n")
+	}
+	sb.WriteString("@@CONF\n" + d.conf)
+	if !d.noEnd {
+		sb.WriteString("@@END\n")
+	}
+	return sb.String()
+}
+
+const g_szFipsConf = "PubkeyAcceptedAlgorithms ecdsa-sha2-nistp384,ecdsa-sha2-nistp521,rsa-sha2-256,rsa-sha2-512\nRequiredRSASize 3072\n"
+
+func mustDiag(t *testing.T, szOut string, key ssh.PublicKey) keyDiagFinding {
+	t.Helper()
+	finding, bOk := diagnoseKeyOutput(szOut, []ssh.PublicKey{key})
+	if !bOk {
+		t.Fatal("진단 결과가 있어야 함")
+	}
+	return finding
+}
+
+// 2026-12-07 첫 원인: FIPS:OSPP 정책이 ED25519 를 받지 않는다 — 등록돼 있어도.
+func TestKeyDiagTypeNotAllowed(t *testing.T) {
+	_, pub := newEd25519(t)
+	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, selinux: "Enforcing", conf: g_szFipsConf}.String(), pub)
+	if finding.Kind != g_cszKeyDiagType || finding.Allowed != "ECDSA P-384, ECDSA P-521, RSA ≥3072" {
+		t.Fatalf("결과 = %+v", finding)
+	}
+	szMsg := finding.message("mds")
+	if szMsg != i18n.T("be.ssh.keyDiagType", "type", "ED25519", "allowed", "ECDSA P-384, ECDSA P-521, RSA ≥3072") ||
+		!strings.Contains(szMsg, "이 서버는 ED25519 키를 받지 않습니다") || !strings.Contains(szMsg, "SSH 키 만들기") {
+		t.Fatalf("안내 = %s", szMsg)
+	}
+}
+
+// RSA 는 서버의 최소 크기보다 작으면 안 된다.
+func TestKeyDiagRsaTooSmall(t *testing.T) {
+	pub := rsaPub(t, 2048)
+	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, conf: g_szFipsConf}.String(), pub)
+	if finding.Kind != g_cszKeyDiagRsaSize || finding.MinBits != 3072 || finding.Bits != 2048 {
+		t.Fatalf("결과 = %+v", finding)
+	}
+}
+
+// 2026-12-07 두 번째 원인: RSA 키(종류는 통과)가 authorized_keys 에 없다.
+func TestKeyDiagNotRegistered(t *testing.T) {
+	pub := rsaPub(t, 3072)
+	_, other := newEd25519(t)
+	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{other}, conf: g_szFipsConf}.String(), pub)
+	if finding.Kind != g_cszKeyDiagNotRegistered {
+		t.Fatalf("결과 = %+v", finding)
+	}
+	szMsg := finding.message("mds")
+	if !strings.Contains(szMsg, "RSA 3072 "+ssh.FingerprintSHA256(pub)) || !strings.Contains(szMsg, "공개 키를 이 서버에 등록") {
+		t.Fatalf("안내 = %s", szMsg)
+	}
+}
+
+func TestKeyDiagNoFile(t *testing.T) {
+	_, pub := newEd25519(t)
+	if finding := mustDiag(t, diagOut{noAkFile: true}.String(), pub); finding.Kind != g_cszKeyDiagNoFile {
+		t.Fatalf("결과 = %+v", finding)
+	}
+}
+
+// 등록돼 있는데 ~/.ssh 를 그룹이 쓸 수 있다 → sshd(StrictModes)가 무시.
+func TestKeyDiagPermission(t *testing.T) {
+	_, pub := newEd25519(t)
+	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, sshMode: "drwxrwxr-x."}.String(), pub)
+	if finding.Kind != g_cszKeyDiagPerm || finding.Path != "~/.ssh" || finding.Mode != "drwxrwxr-x." {
+		t.Fatalf("결과 = %+v", finding)
+	}
+	if szMsg := finding.message("mds"); !strings.Contains(szMsg, "chmod go-w ~/.ssh") {
+		t.Fatalf("안내 = %s", szMsg)
+	}
+}
+
+// 소유자가 로그인 사용자도 root 도 아니다. root 소유는 sshd 가 받으므로 문제 삼지 않는다.
+func TestKeyDiagOwner(t *testing.T) {
+	_, pub := newEd25519(t)
+	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, akOwner: "1005"}.String(), pub)
+	if finding.Kind != g_cszKeyDiagOwner || finding.Path != "~/.ssh/authorized_keys" || finding.Owner != "1005" {
+		t.Fatalf("결과 = %+v", finding)
+	}
+	if szMsg := finding.message("mds"); !strings.Contains(szMsg, "sudo chown mds ~/.ssh/authorized_keys") {
+		t.Fatalf("안내 = %s", szMsg)
+	}
+	if finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, akOwner: "0"}.String(), pub); finding.Kind != g_cszKeyDiagUnknown {
+		t.Fatalf("root 소유는 문제가 아님: %+v", finding)
+	}
+}
+
+// SELinux 가 켜져 있고 레이블이 ssh_home_t 가 아니다(파일을 직접 만들거나 옮긴 경우).
+func TestKeyDiagSelinuxLabel(t *testing.T) {
+	_, pub := newEd25519(t)
+	out := diagOut{ak: []ssh.PublicKey{pub}, selinux: "Enforcing", label: "unconfined_u:object_r:user_home_t:s0"}
+	finding := mustDiag(t, out.String(), pub)
+	if finding.Kind != g_cszKeyDiagSelinux || finding.Path != "~/.ssh/authorized_keys" {
+		t.Fatalf("결과 = %+v", finding)
+	}
+	if szMsg := finding.message("mds"); !strings.Contains(szMsg, "restorecon -Rv ~/.ssh") {
+		t.Fatalf("안내 = %s", szMsg)
+	}
+	out.selinux = "Permissive"
+	if finding := mustDiag(t, out.String(), pub); finding.Kind != g_cszKeyDiagUnknown {
+		t.Fatalf("SELinux 가 꺼져 있으면 레이블은 보지 않는다: %+v", finding)
+	}
+}
+
+// 읽을 수 있는 것으로는 원인을 찾지 못함 → 서버 기록을 보라고 안내.
+func TestKeyDiagUnknown(t *testing.T) {
+	_, pub := newEd25519(t)
+	finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, selinux: "Enforcing"}.String(), pub)
+	if finding.Kind != g_cszKeyDiagUnknown {
+		t.Fatalf("결과 = %+v", finding)
+	}
+	if szMsg := finding.message("mds"); !strings.Contains(szMsg, "/var/log/secure") {
+		t.Fatalf("안내 = %s", szMsg)
+	}
+}
+
+// 출력이 끝(@@END)까지 오지 않았으면 판단하지 않는다.
+func TestKeyDiagIncompleteOutput(t *testing.T) {
+	_, pub := newEd25519(t)
+	if _, bOk := diagnoseKeyOutput(diagOut{noEnd: true}.String(), []ssh.PublicKey{pub}); bOk {
+		t.Fatal("끝까지 오지 않은 출력으로 판단하면 안 됨")
+	}
+	if _, bOk := diagnoseKeyOutput("", []ssh.PublicKey{pub}); bOk {
+		t.Fatal("빈 출력")
+	}
+}
+
+// sshd 방식 목록: 패턴·+·^·- 와 옛 이름 PubkeyAcceptedKeyTypes, 처음 읽은 값.
+func TestKeyDiagAlgorithmList(t *testing.T) {
+	slEd := []string{ssh.KeyAlgoED25519}
+	slRsa := []string{ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256, ssh.KeyAlgoRSA}
+	cases := []struct {
+		szList string
+		slAlgo []string
+		bWant  bool
+	}{
+		{"ecdsa-sha2-nistp384,rsa-sha2-512", slEd, false},
+		{"ecdsa-sha2-nistp384,rsa-sha2-512", slRsa, true},
+		{"ssh-ed25519*,rsa-sha2-*", slEd, true},
+		{"+ssh-dss", slEd, true},
+		{"^ssh-ed25519", slEd, true},
+		{"-ssh-ed25519", slEd, false},
+		{"-ssh-rsa", slRsa, true},
+		{"", slEd, true},
+	}
+	for _, c := range cases {
+		if bGot := algorithmsAllow(c.szList, c.slAlgo); bGot != c.bWant {
+			t.Errorf("algorithmsAllow(%q, %v) = %v", c.szList, c.slAlgo, bGot)
+		}
+	}
+	_, pub := newEd25519(t)
+	szConf := "PubkeyAcceptedKeyTypes ssh-ed25519\nPubkeyAcceptedAlgorithms rsa-sha2-512\n"
+	if finding := mustDiag(t, diagOut{ak: []ssh.PublicKey{pub}, conf: szConf}.String(), pub); finding.Kind != g_cszKeyDiagUnknown {
+		t.Fatalf("옛 이름의 처음 값(ED25519 허용)을 써야 함: %+v", finding)
+	}
+}
+
+// 진단 명령은 어떤 로그인 셸에서도 한 줄 sh -c '…' 이다: 안에 작은따옴표·느낌표(csh)·줄바꿈이 없다.
+func TestKeyDiagCommandPortable(t *testing.T) {
+	szInner := strings.TrimSuffix(strings.TrimPrefix(G_cszKeyDiagCommand, "sh -c '"), "'")
+	if szInner == G_cszKeyDiagCommand || strings.ContainsAny(szInner, "'!\n\r") {
+		t.Fatalf("명령 = %s", G_cszKeyDiagCommand)
+	}
+	for _, szMark := range []string{"@@UID", "@@HOME", "@@AK", "@@LS", "@@SE", "@@LBL", "@@CONF", "@@END"} {
+		if !strings.Contains(szInner, szMark) {
+			t.Fatalf("%s 가 없음", szMark)
+		}
+	}
+}
+
+func TestDescribeKey(t *testing.T) {
+	_, ed := newEd25519(t)
+	if szGot := DescribeKey(ed); szGot != "ED25519 "+ssh.FingerprintSHA256(ed) {
+		t.Fatalf("ED25519 = %s", szGot)
+	}
+	rsa3072 := rsaPub(t, 3072)
+	if szGot := DescribeKey(rsa3072); szGot != "RSA 3072 "+ssh.FingerprintSHA256(rsa3072) {
+		t.Fatalf("RSA = %s", szGot)
+	}
+	if szGot := DescribeKeys([]ssh.PublicKey{ed, ed, ed, ed}); strings.Count(szGot, "ED25519") != 3 || !strings.HasSuffix(szGot, "…") {
+		t.Fatalf("여러 키 = %s", szGot)
+	}
+}
+
+// 서버가 exec 채널을 주지 않으면(시험 서버) 진단 없이 넘어가고, 오래 기다리지 않는다.
+func TestKeyDiagNoExecIsSilent(t *testing.T) {
+	bKey, _ := newEd25519(t)
+	pSrv := &keyServer{}
+	conn, errConnect, _, _ := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
+	if errConnect != nil || len(conn.RejectedKeys) != 1 {
+		t.Fatalf("비밀번호로 들어가고 거부된 키가 있어야 함: %v %v", errConnect, conn.RejectedKeys)
+	}
+	prev := g_durKeyDiag
+	g_durKeyDiag = 2 * time.Second
+	t.Cleanup(func() { g_durKeyDiag = prev })
+	tStart := time.Now()
+	if szMsg := conn.DiagnoseRejectedKeys(); szMsg != "" {
+		t.Fatalf("명령을 못 돌렸으면 안내가 없어야 함: %s", szMsg)
+	}
+	if time.Since(tStart) > 3*time.Second {
+		t.Fatal("너무 오래 기다림")
+	}
+}
diff --git a/cli-manager-cr/internal/sshconn/keywatch.go b/cli-manager-cr/internal/sshconn/keywatch.go
index 1d5dc3b..ef7d7eb 100644
--- a/cli-manager-cr/internal/sshconn/keywatch.go
+++ b/cli-manager-cr/internal/sshconn/keywatch.go
@@ -38,6 +38,8 @@ type keyWatch struct {
 	// bAccepted 는 서버가 키를 받아 서명을 요청했는지다.
 	bAccepted bool
 	bNoticed  bool
+	// slOffered 는 서버에 보낸 공개 키다(같은 키는 한 번). 거부 안내·로그인 뒤 원인 진단에 쓴다 (D216).
+	slOffered []ssh.PublicKey
 }
 
 func newKeyWatch(tgt *Target, bAgent bool) *keyWatch {
@@ -55,6 +57,9 @@ func (pWatch *keyWatch) signers(fnLoad func() ([]ssh.Signer, error)) func() ([]s
 		pWatch.mtxData.Lock()
 		pWatch.bTried = true
 		pWatch.iOffered += len(slSigners)
+		for _, signer := range slSigners {
+			pWatch.addOfferedLocked(signer.PublicKey())
+		}
 		pWatch.mtxData.Unlock()
 		slWatched := make([]ssh.Signer, len(slSigners))
 		for iIdx, signer := range slSigners {
@@ -64,6 +69,30 @@ func (pWatch *keyWatch) signers(fnLoad func() ([]ssh.Signer, error)) func() ([]s
 	}
 }
 
+// addOfferedLocked 는 보낸 공개 키를 남긴다(같은 키는 한 번). mtxData 를 잡은 채로 부른다.
+func (pWatch *keyWatch) addOfferedLocked(pub ssh.PublicKey) {
+	if pub == nil {
+		return
+	}
+	szFp := ssh.FingerprintSHA256(pub)
+	for _, prev := range pWatch.slOffered {
+		if ssh.FingerprintSHA256(prev) == szFp {
+			return
+		}
+	}
+	pWatch.slOffered = append(pWatch.slOffered, pub)
+}
+
+// rejectedKeys 는 서버가 받지 않은 키들이다 — 까닭이 "거부"일 때만, 아니면 nil (로그인 뒤 원인 진단용, D216).
+func (pWatch *keyWatch) rejectedKeys() []ssh.PublicKey {
+	if pWatch.kind() != g_cszKeyReasonRejected {
+		return nil
+	}
+	pWatch.mtxData.Lock()
+	defer pWatch.mtxData.Unlock()
+	return append([]ssh.PublicKey(nil), pWatch.slOffered...)
+}
+
 // unreadable 은 개인 키를 읽지 못했음을 남긴다.
 func (pWatch *keyWatch) unreadable(errParse error) {
 	pWatch.mtxData.Lock()
@@ -106,7 +135,10 @@ func (pWatch *keyWatch) kind() string {
 func (pWatch *keyWatch) reason() string {
 	switch pWatch.kind() {
 	case g_cszKeyReasonRejected:
-		return i18n.T("be.ssh.keyRejected")
+		pWatch.mtxData.Lock()
+		szKeys := DescribeKeys(pWatch.slOffered)
+		pWatch.mtxData.Unlock()
+		return i18n.T("be.ssh.keyRejected", "keys", szKeys)
 	case g_cszKeyReasonNotAllowed:
 		return i18n.T("be.ssh.keyNotAllowed")
 	case g_cszKeyReasonMissing:
diff --git a/cli-manager-cr/internal/sshconn/keywatch_test.go b/cli-manager-cr/internal/sshconn/keywatch_test.go
index 988f75e..aa94b29 100644
--- a/cli-manager-cr/internal/sshconn/keywatch_test.go
+++ b/cli-manager-cr/internal/sshconn/keywatch_test.go
@@ -120,17 +120,24 @@ func onlyReason(t *testing.T, prompt *fakePrompt, szWant string) {
 
 // 키를 보냈는데 서버가 받지 않음(공개 키 미등록) → 비밀번호 창에 "키 로그인 실패 + 제목 표시줄 우클릭으로 등록" 안내.
 func TestKeyRejectedReasonInPasswordDialog(t *testing.T) {
-	bKey, _ := newEd25519(t)
+	bKey, pub := newEd25519(t)
 	_, other := newEd25519(t)
 	pSrv := &keyServer{allowed: []ssh.PublicKey{other}}
-	_, errConnect, slNotices, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
+	conn, errConnect, slNotices, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
 	if errConnect != nil {
 		t.Fatal(errConnect)
 	}
-	onlyReason(t, prompt, i18n.T("be.ssh.keyRejected"))
+	onlyReason(t, prompt, i18n.T("be.ssh.keyRejected", "keys", DescribeKey(pub)))
 	if !strings.Contains(prompt.reasons[0], "공개 키를 이 서버에 등록") || !strings.Contains(prompt.reasons[0], "제목 표시줄") {
 		t.Fatalf("등록 방법(제목 표시줄 우클릭)이 있어야 함: %s", prompt.reasons[0])
 	}
+	// 보낸 키(종류·지문)를 알리고, 로그인 뒤 진단할 수 있게 거부된 키를 연결에 남긴다 (D216).
+	if !strings.Contains(prompt.reasons[0], "ED25519 "+ssh.FingerprintSHA256(pub)) {
+		t.Fatalf("보낸 키의 종류·지문이 있어야 함: %s", prompt.reasons[0])
+	}
+	if len(conn.RejectedKeys) != 1 || ssh.FingerprintSHA256(conn.RejectedKeys[0]) != ssh.FingerprintSHA256(pub) {
+		t.Fatalf("거부된 키 = %v", conn.RejectedKeys)
+	}
 	if pSrv.iKeyQueries == 0 {
 		t.Fatal("키를 서버에 보내지 않았음")
 	}
@@ -143,13 +150,13 @@ func TestKeyRejectedReasonInPasswordDialog(t *testing.T) {
 
 // 인증 방식이 password 라도 계정에 키가 있으면 키를 먼저 쓰므로 같은 안내가 나온다.
 func TestKeyRejectedWithPasswordAuthType(t *testing.T) {
-	bKey, _ := newEd25519(t)
+	bKey, pub := newEd25519(t)
 	pSrv := &keyServer{}
 	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "password"))
 	if errConnect != nil {
 		t.Fatal(errConnect)
 	}
-	onlyReason(t, prompt, i18n.T("be.ssh.keyRejected"))
+	onlyReason(t, prompt, i18n.T("be.ssh.keyRejected", "keys", DescribeKey(pub)))
 }
 
 // 서버가 키 방식을 받지 않음 → 등록 안내 없이 "이 서버는 키 로그인을 받지 않습니다".
@@ -203,10 +210,13 @@ func TestKeyPartialReason(t *testing.T) {
 func TestKeyAcceptedNoQuestion(t *testing.T) {
 	bKey, pub := newEd25519(t)
 	pSrv := &keyServer{allowed: []ssh.PublicKey{pub}}
-	_, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
+	conn, errConnect, _, prompt := connectKey(t, keyTarget(pSrv.start(t), bKey, "key"))
 	if errConnect != nil || prompt.asked != 0 {
 		t.Fatalf("키로 바로 들어가야 함: %v, 물은 횟수 %d", errConnect, prompt.asked)
 	}
+	if conn.RejectedKeys != nil || conn.DiagnoseRejectedKeys() != "" {
+		t.Fatalf("키로 들어오면 진단하지 않는다: %v", conn.RejectedKeys)
+	}
 }
 
 // 키 로그인을 하려던 접속이 아니면(비밀번호 방식, 키 없음) 까닭이 없다.
@@ -221,15 +231,18 @@ func TestPasswordOnlyHasNoReason(t *testing.T) {
 
 // 저장된 비밀번호로 넘어가면 창이 뜨지 않으므로 터미널에 한 줄 남긴다.
 func TestSavedPasswordFallbackNotice(t *testing.T) {
-	bKey, _ := newEd25519(t)
+	bKey, pub := newEd25519(t)
 	pSrv := &keyServer{}
 	tgt := keyTarget(pSrv.start(t), bKey, "key")
 	tgt.Password = g_szPass
-	_, errConnect, slNotices, prompt := connectKey(t, tgt)
+	conn, errConnect, slNotices, prompt := connectKey(t, tgt)
 	if errConnect != nil || prompt.asked != 0 {
 		t.Fatalf("저장된 비밀번호로 들어가야 함: %v, 물은 횟수 %d", errConnect, prompt.asked)
 	}
-	szWant := i18n.T("be.ssh.keyFallback", "name", "web-1", "reason", i18n.T("be.ssh.keyRejected"))
+	if len(conn.RejectedKeys) != 1 {
+		t.Fatalf("저장된 비밀번호로 넘어가도 거부된 키를 남긴다(D216): %v", conn.RejectedKeys)
+	}
+	szWant := i18n.T("be.ssh.keyFallback", "name", "web-1", "reason", i18n.T("be.ssh.keyRejected", "keys", DescribeKey(pub)))
 	iFound := 0
 	for _, szLine := range slNotices {
 		if szLine == szWant {
diff --git a/cli-manager-cr/locales/de.json b/cli-manager-cr/locales/de.json
index bafe9ba..ba57000 100644
--- a/cli-manager-cr/locales/de.json
+++ b/cli-manager-cr/locales/de.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "Jump-Server nicht gefunden",
   "be.ssh.pwSaved": "Passwort verschlüsselt gespeichert",
   "be.ssh.pwNotSavedKey": "Dieser Server verwendet das SSH-Schlüsselkonto „{name}“. Das Passwort wurde nicht gespeichert, um das gemeinsame Konto zu schützen — Rechtsklick auf die Titelleiste oben in diesem SSH-Bereich > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“, dann wird künftig nicht mehr gefragt",
-  "be.ssh.keyRejected": "Die Anmeldung mit SSH-Schlüssel ist fehlgeschlagen, daher Anmeldung mit Passwort. Der Server hat diesen Schlüssel nicht angenommen — der öffentliche Schlüssel scheint auf dem Server nicht eingetragen zu sein. Klicken Sie nach der Anmeldung mit der rechten Maustaste auf die Titelleiste oben im SSH-Bereich > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“, dann wird künftig der Schlüssel verwendet.",
+  "be.ssh.keyRejected": "Die Anmeldung mit SSH-Schlüssel ist fehlgeschlagen, daher Anmeldung mit Passwort. Der Server hat diesen Schlüssel ({keys}) nicht akzeptiert. Nach der Anmeldung wird die Ursache auf dem Server geprüft und im Terminal angezeigt — meist ist der öffentliche Schlüssel nicht registriert; klicken Sie dann mit der rechten Maustaste auf die Titelleiste oben im SSH-Bereich > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“, um ihn zu registrieren. Beim nächsten Mal wird der Schlüssel verwendet.",
   "be.ssh.keyNotAllowed": "Anmeldung mit SSH-Schlüssel nicht möglich, daher Anmeldung mit Passwort. Dieser Server akzeptiert keine Schlüssel-Anmeldung (publickey).",
   "be.ssh.keyMissing": "Anmeldung mit SSH-Schlüssel nicht möglich, daher Anmeldung mit Passwort. Es ist kein Schlüssel vorhanden — wählen Sie unter Server bearbeiten > Anmeldung eine Schlüsseldatei oder ein Schlüsselkonto.",
   "be.ssh.keyUnreadable": "Anmeldung mit SSH-Schlüssel nicht möglich, daher Anmeldung mit Passwort. Der private Schlüssel konnte nicht gelesen werden: {error}",
   "be.ssh.keyPartial": "Der SSH-Schlüssel wurde akzeptiert. Dieser Server verlangt Schlüssel und Passwort, daher wird zusätzlich das Passwort abgefragt.",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "Schlüsselanmeldung fehlgeschlagen: Dieser Server akzeptiert keine {type}-Schlüssel (akzeptiert: {allowed}). Lösung: Rechtsklick auf die Titelleiste > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“ > [SSH-Schlüssel erstellen], einen Schlüssel eines akzeptierten Typs erstellen und registrieren — oder den Serveradministrator bitten, die Richtlinie zu ändern.",
+  "be.ssh.keyDiagRsaSize": "Schlüsselanmeldung fehlgeschlagen: Dieser Server akzeptiert nur RSA-Schlüssel mit mindestens {min} Bit (der Schlüssel hat {bits} Bit). Lösung: Rechtsklick auf die Titelleiste > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“ > [SSH-Schlüssel erstellen], einen RSA-Schlüssel mit mindestens {min} Bit (4096 empfohlen) oder einen anderen akzeptierten Typ erstellen und registrieren.",
+  "be.ssh.keyDiagNoFile": "Schlüsselanmeldung fehlgeschlagen: Auf dem Server gibt es keine Datei ~/.ssh/authorized_keys, daher ist kein Schlüssel registriert (gesendeter Schlüssel: {key}). Lösung: Rechtsklick auf die Titelleiste oben in diesem SSH-Bereich > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“.",
+  "be.ssh.keyDiagNotRegistered": "Schlüsselanmeldung fehlgeschlagen: Dieser Schlüssel ({key}) steht nicht in ~/.ssh/authorized_keys auf dem Server. Lösung: Rechtsklick auf die Titelleiste oben in diesem SSH-Bereich > „Öffentlichen Schlüssel auf diesem Server hinzufügen…“.",
+  "be.ssh.keyDiagPerm": "Schlüsselanmeldung fehlgeschlagen: Der Schlüssel ist registriert, aber {path} ist für andere Benutzer beschreibbar ({mode}), daher ignoriert der Server (sshd) ihn. Lösung auf dem Server: chmod go-w {path} (empfohlen: 700 für ~/.ssh, 600 für authorized_keys).",
+  "be.ssh.keyDiagOwner": "Schlüsselanmeldung fehlgeschlagen: Der Schlüssel ist registriert, aber {path} gehört einem anderen Benutzer (uid {owner}), daher ignoriert der Server (sshd) ihn. Lösung auf dem Server: sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "Schlüsselanmeldung fehlgeschlagen: Der Schlüssel ist registriert, aber das SELinux-Label ist falsch ({path}: {label}), daher kann der Server (sshd) ihn nicht lesen. Lösung auf dem Server: restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "Auf dem Server wurde nicht gefunden, warum der Schlüssel abgelehnt wurde — der Schlüssel ({key}) ist registriert und die Berechtigungen stimmen. Bitten Sie den Serveradministrator, das sshd-Protokoll (/var/log/secure oder /var/log/auth.log) zu diesem Schlüssel zu prüfen.",
   "be.ssh.pwSavedOwn": "Gemeinsames Konto „{name}“ unverändert gelassen und ein verschlüsseltes Passwort nur für diesen Server gespeichert",
   "be.ssh.pwOwnName": "{alias} Passwort",
   "be.cred.keyRepaired": "{count} SSH-Schlüsselkonto/-konten wiederhergestellt, die in Passwortkonten umgewandelt worden waren: {names}. Umbenennen unter Einstellungen > Sicherheit mit [Umbenennen]",
diff --git a/cli-manager-cr/locales/en.json b/cli-manager-cr/locales/en.json
index 7540627..e2eb7ce 100644
--- a/cli-manager-cr/locales/en.json
+++ b/cli-manager-cr/locales/en.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "Jump server not found",
   "be.ssh.pwSaved": "Password saved encrypted",
   "be.ssh.pwNotSavedKey": "This server uses the SSH key account \"{name}\". The password was not saved, to keep the shared account — right-click the title bar at the top of this SSH pane > \"Add public key to this server…\" to register the key, and it will not ask next time",
-  "be.ssh.keyRejected": "SSH key sign-in failed, so signing in with a password. The server did not accept this key — its public key does not seem to be registered on the server. After signing in, right-click the title bar at the top of the SSH pane > \"Add public key to this server…\" to register it, and the key will be used next time.",
+  "be.ssh.keyRejected": "SSH key sign-in failed, so signing in with a password. The server did not accept this key ({keys}). After you sign in, the cause is checked on the server and shown in the terminal — most often the public key is not registered; then right-click the title bar at the top of the SSH pane > \"Add public key to this server…\" to register it, and the key will be used next time.",
   "be.ssh.keyNotAllowed": "SSH key sign-in is not possible, so signing in with a password. This server does not accept key sign-in (publickey).",
   "be.ssh.keyMissing": "SSH key sign-in is not possible, so signing in with a password. There is no key to use — choose a key file or key account in Edit server > Login.",
   "be.ssh.keyUnreadable": "SSH key sign-in is not possible, so signing in with a password. The private key could not be read: {error}",
   "be.ssh.keyPartial": "The SSH key was accepted. This server requires both a key and a password, so it asks for the password as well.",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "Key sign-in failed because this server does not accept {type} keys (accepted: {allowed}). Fix: right-click the title bar > \"Add public key to this server…\" > [Create SSH key] to create a key of an accepted type and register it, or ask the server administrator to change the policy.",
+  "be.ssh.keyDiagRsaSize": "Key sign-in failed because this server accepts only RSA keys of {min} bits or more (the key has {bits} bits). Fix: right-click the title bar > \"Add public key to this server…\" > [Create SSH key] to create an RSA key of {min}+ bits (4096 recommended) or another accepted type and register it.",
+  "be.ssh.keyDiagNoFile": "Key sign-in failed because the server has no ~/.ssh/authorized_keys file, so no key is registered (key sent: {key}). Fix: right-click the title bar at the top of this SSH pane > \"Add public key to this server…\" to register it.",
+  "be.ssh.keyDiagNotRegistered": "Key sign-in failed because this key ({key}) is not in ~/.ssh/authorized_keys on the server. Fix: right-click the title bar at the top of this SSH pane > \"Add public key to this server…\" to register it.",
+  "be.ssh.keyDiagPerm": "Key sign-in failed: the key is registered, but {path} is writable by other users ({mode}), so the server (sshd) ignores it. Fix on the server: chmod go-w {path} (700 for ~/.ssh and 600 for authorized_keys are recommended).",
+  "be.ssh.keyDiagOwner": "Key sign-in failed: the key is registered, but {path} is owned by another user (uid {owner}), so the server (sshd) ignores it. Fix on the server: sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "Key sign-in failed: the key is registered, but its SELinux label is wrong ({path}: {label}), so the server (sshd) cannot read it. Fix on the server: restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "Could not find on the server why the key was refused — the key ({key}) is registered and the permissions are fine. Ask the server administrator to check the sshd log (/var/log/secure or /var/log/auth.log) for this key.",
   "be.ssh.pwSavedOwn": "Kept the shared account \"{name}\" and saved an encrypted password for this server only",
   "be.ssh.pwOwnName": "{alias} password",
   "be.cred.keyRepaired": "Restored {count} SSH key account(s) that had been changed into password accounts: {names}. You can rename them with [Rename] in Settings > Security",
diff --git a/cli-manager-cr/locales/es.json b/cli-manager-cr/locales/es.json
index a937150..3ef4fed 100644
--- a/cli-manager-cr/locales/es.json
+++ b/cli-manager-cr/locales/es.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "No se encontró el servidor de salto",
   "be.ssh.pwSaved": "Contraseña guardada cifrada",
   "be.ssh.pwNotSavedKey": "Este servidor usa la cuenta de clave SSH «{name}». No se guardó la contraseña para conservar la cuenta compartida — haga clic derecho en la barra de título en la parte superior de este panel SSH > «Añadir clave pública a este servidor…» para que no se vuelva a pedir",
-  "be.ssh.keyRejected": "El inicio de sesión con clave SSH falló, así que se inicia sesión con contraseña. El servidor no aceptó esta clave — su clave pública no parece estar registrada en el servidor. Tras iniciar sesión, haga clic derecho en la barra de título en la parte superior del panel SSH > «Añadir clave pública a este servidor…» para registrarla y la próxima vez se usará la clave.",
+  "be.ssh.keyRejected": "Falló el inicio de sesión con clave SSH; se inicia sesión con contraseña. El servidor no aceptó esta clave ({keys}). Tras iniciar sesión, se comprueba la causa en el servidor y se muestra en el terminal — lo más habitual es que la clave pública no esté registrada; en ese caso, haga clic derecho en la barra de título del panel SSH > «Añadir clave pública a este servidor…» para registrarla y la próxima vez se usará la clave.",
   "be.ssh.keyNotAllowed": "No se puede iniciar sesión con clave SSH, así que se inicia sesión con contraseña. Este servidor no acepta el inicio de sesión con clave (publickey).",
   "be.ssh.keyMissing": "No se puede iniciar sesión con clave SSH, así que se inicia sesión con contraseña. No hay ninguna clave que usar — elija un archivo de clave o una cuenta de clave en Editar servidor > Inicio de sesión.",
   "be.ssh.keyUnreadable": "No se puede iniciar sesión con clave SSH, así que se inicia sesión con contraseña. No se pudo leer la clave privada: {error}",
   "be.ssh.keyPartial": "La clave SSH fue aceptada. Este servidor exige clave y contraseña, por eso pide también la contraseña.",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "Falló el inicio de sesión con clave: este servidor no acepta claves {type} (aceptadas: {allowed}). Solución: clic derecho en la barra de título > «Añadir clave pública a este servidor…» > [Crear clave SSH] para crear una clave de un tipo aceptado y registrarla, o pida al administrador del servidor que cambie la política.",
+  "be.ssh.keyDiagRsaSize": "Falló el inicio de sesión con clave: este servidor solo acepta claves RSA de {min} bits o más (la clave tiene {bits} bits). Solución: clic derecho en la barra de título > «Añadir clave pública a este servidor…» > [Crear clave SSH] para crear una clave RSA de {min} bits o más (se recomienda 4096) u otro tipo aceptado y registrarla.",
+  "be.ssh.keyDiagNoFile": "Falló el inicio de sesión con clave: el servidor no tiene el archivo ~/.ssh/authorized_keys, así que no hay ninguna clave registrada (clave enviada: {key}). Solución: clic derecho en la barra de título de este panel SSH > «Añadir clave pública a este servidor…».",
+  "be.ssh.keyDiagNotRegistered": "Falló el inicio de sesión con clave: esta clave ({key}) no está en ~/.ssh/authorized_keys del servidor. Solución: clic derecho en la barra de título de este panel SSH > «Añadir clave pública a este servidor…».",
+  "be.ssh.keyDiagPerm": "Falló el inicio de sesión con clave: la clave está registrada, pero otros usuarios pueden escribir en {path} ({mode}), por lo que el servidor (sshd) la ignora. Solución en el servidor: chmod go-w {path} (se recomienda 700 para ~/.ssh y 600 para authorized_keys).",
+  "be.ssh.keyDiagOwner": "Falló el inicio de sesión con clave: la clave está registrada, pero {path} pertenece a otro usuario (uid {owner}), por lo que el servidor (sshd) la ignora. Solución en el servidor: sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "Falló el inicio de sesión con clave: la clave está registrada, pero su etiqueta SELinux es incorrecta ({path}: {label}), por lo que el servidor (sshd) no puede leerla. Solución en el servidor: restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "No se encontró en el servidor por qué se rechazó la clave — la clave ({key}) está registrada y los permisos son correctos. Pida al administrador del servidor que revise el registro de sshd (/var/log/secure o /var/log/auth.log) para esta clave.",
   "be.ssh.pwSavedOwn": "Se mantuvo la cuenta compartida «{name}» y se guardó cifrada una contraseña solo para este servidor",
   "be.ssh.pwOwnName": "Contraseña de {alias}",
   "be.cred.keyRepaired": "Se restauraron {count} cuenta(s) de clave SSH convertidas por error en cuentas de contraseña: {names}. Puede renombrarlas con [Renombrar] en Configuración > Seguridad",
diff --git a/cli-manager-cr/locales/fr.json b/cli-manager-cr/locales/fr.json
index 6018226..9247be6 100644
--- a/cli-manager-cr/locales/fr.json
+++ b/cli-manager-cr/locales/fr.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "Serveur de rebond introuvable",
   "be.ssh.pwSaved": "Mot de passe enregistré chiffré",
   "be.ssh.pwNotSavedKey": "Ce serveur utilise le compte de clé SSH « {name} ». Le mot de passe n’a pas été enregistré afin de préserver le compte partagé — clic droit sur la barre de titre en haut de ce volet SSH > « Ajouter la clé publique à ce serveur… » pour ne plus être sollicité",
-  "be.ssh.keyRejected": "La connexion par clé SSH a échoué, connexion par mot de passe. Le serveur n’a pas accepté cette clé — sa clé publique ne semble pas enregistrée sur le serveur. Après la connexion, faites un clic droit sur la barre de titre en haut du volet SSH > « Ajouter la clé publique à ce serveur… » pour l’enregistrer ; la clé sera utilisée la prochaine fois.",
+  "be.ssh.keyRejected": "La connexion par clé SSH a échoué, connexion par mot de passe. Le serveur n’a pas accepté cette clé ({keys}). Après la connexion, la cause est recherchée sur le serveur et affichée dans le terminal — le plus souvent la clé publique n’est pas enregistrée ; faites alors un clic droit sur la barre de titre en haut du volet SSH > « Ajouter la clé publique à ce serveur… » pour l’enregistrer, et la clé sera utilisée la prochaine fois.",
   "be.ssh.keyNotAllowed": "Connexion par clé SSH impossible, connexion par mot de passe. Ce serveur n’accepte pas la connexion par clé (publickey).",
   "be.ssh.keyMissing": "Connexion par clé SSH impossible, connexion par mot de passe. Aucune clé à utiliser — choisissez un fichier de clé ou un compte de clé dans Modifier le serveur > Connexion.",
   "be.ssh.keyUnreadable": "Connexion par clé SSH impossible, connexion par mot de passe. Impossible de lire la clé privée : {error}",
   "be.ssh.keyPartial": "La clé SSH a été acceptée. Ce serveur exige à la fois une clé et un mot de passe, il demande donc aussi le mot de passe.",
   "be.ssh.keyFallback": "{name} : {reason}",
+  "be.ssh.keyDiagType": "Échec de la connexion par clé : ce serveur n’accepte pas les clés {type} (acceptées : {allowed}). Solution : clic droit sur la barre de titre > « Ajouter la clé publique à ce serveur… » > [Créer une clé SSH] pour créer une clé d’un type accepté et l’enregistrer, ou demandez à l’administrateur du serveur de changer la politique.",
+  "be.ssh.keyDiagRsaSize": "Échec de la connexion par clé : ce serveur n’accepte que les clés RSA d’au moins {min} bits (la clé fait {bits} bits). Solution : clic droit sur la barre de titre > « Ajouter la clé publique à ce serveur… » > [Créer une clé SSH] pour créer une clé RSA d’au moins {min} bits (4096 recommandé) ou d’un autre type accepté, puis l’enregistrer.",
+  "be.ssh.keyDiagNoFile": "Échec de la connexion par clé : le serveur n’a pas de fichier ~/.ssh/authorized_keys, aucune clé n’est donc enregistrée (clé envoyée : {key}). Solution : clic droit sur la barre de titre en haut de ce volet SSH > « Ajouter la clé publique à ce serveur… ».",
+  "be.ssh.keyDiagNotRegistered": "Échec de la connexion par clé : cette clé ({key}) n’est pas dans ~/.ssh/authorized_keys sur le serveur. Solution : clic droit sur la barre de titre en haut de ce volet SSH > « Ajouter la clé publique à ce serveur… ».",
+  "be.ssh.keyDiagPerm": "Échec de la connexion par clé : la clé est enregistrée, mais {path} est modifiable par d’autres utilisateurs ({mode}), donc le serveur (sshd) l’ignore. Solution sur le serveur : chmod go-w {path} (700 pour ~/.ssh et 600 pour authorized_keys recommandés).",
+  "be.ssh.keyDiagOwner": "Échec de la connexion par clé : la clé est enregistrée, mais {path} appartient à un autre utilisateur (uid {owner}), donc le serveur (sshd) l’ignore. Solution sur le serveur : sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "Échec de la connexion par clé : la clé est enregistrée, mais son étiquette SELinux est incorrecte ({path} : {label}), donc le serveur (sshd) ne peut pas la lire. Solution sur le serveur : restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "Impossible de trouver sur le serveur pourquoi la clé a été refusée — la clé ({key}) est enregistrée et les permissions sont correctes. Demandez à l’administrateur du serveur de vérifier le journal sshd (/var/log/secure ou /var/log/auth.log) pour cette clé.",
   "be.ssh.pwSavedOwn": "Compte partagé « {name} » conservé ; mot de passe chiffré enregistré pour ce serveur uniquement",
   "be.ssh.pwOwnName": "Mot de passe {alias}",
   "be.cred.keyRepaired": "{count} compte(s) de clé SSH transformé(s) par erreur en compte(s) de mot de passe restauré(s) : {names}. Renommez-les avec [Renommer] dans Paramètres > Sécurité",
diff --git a/cli-manager-cr/locales/help/en.md b/cli-manager-cr/locales/help/en.md
index 9c91c93..263870d 100644
--- a/cli-manager-cr/locales/help/en.md
+++ b/cli-manager-cr/locales/help/en.md
@@ -110,7 +110,12 @@ Drag servers to move them between folders, or select several with ⌘/⇧-click
 - Key files can be OpenSSH format or PuTTY PPK (v2 and v3). Encrypted keys ask for the passphrase.
 - In Edit server > Sign-in, the file you pick with [Choose key file] is shown next to the button as **"Saved key file: id_ed25519"**, so you can see which key you chose when you open it again. For servers saved before this, DariTerm looks in your `.ssh` folder for the file with the same key, shows its name and remembers it when you save (while the vault is unlocked). With "Use saved account", picking a key account shows the name recorded on other servers that use it. If the name is unknown, follow the hint below it and pick the same file once under "Save for this server only". The key itself is stored encrypted in the vault, not read from the file, so moving or deleting the file does not affect connecting.
 - If a server that uses an SSH key account or a shared account asks for a password, the shared account is not changed. For a key account the password is not saved — add the key by **right-clicking the title bar** at the top of the SSH pane > **Add public key to this server…**. For a shared password account, a separate account is created for that server.
-- **When key sign-in does not work**, the password dialog shows why at the top. "The server did not accept this key" usually means the public key is not registered on the server — after signing in, right-click the title bar > **Add public key to this server…**. Other reasons: "This server does not accept key sign-in", "There is no key to use", "The private key could not be read", and for servers that need both, "The SSH key was accepted".
+- **When key sign-in does not work**, the password dialog shows why at the top. "The server did not accept this key" also shows the key type and fingerprint (e.g. `RSA 4096 SHA256:…`), and **once you sign in with the password, the exact cause is looked up on the server and shown at the top of the terminal as one line, "Key sign-in failed because … Fix: …"**:
+  - **The public key is not registered** (most common) → right-click the title bar > **Add public key to this server…**
+  - **The server does not accept that key type** — e.g. servers with a security policy (FIPS) do not accept ED25519, and accept RSA only from 3072 bits. The accepted key types are listed, so use **Create SSH key** in the same dialog to create a key of that type (e.g. RSA 4096) and register it.
+  - For **permissions, owner or SELinux label** problems, the command to run on the server (`chmod go-w …`, `restorecon -Rv ~/.ssh`, …) is shown.
+  - If no cause is found, you are asked to have the server administrator check the sshd log. Only server files a normal user can read are checked.
+- Other reasons in the password dialog: "This server does not accept key sign-in", "There is no key to use", "The private key could not be read", and for servers that need both, "The SSH key was accepted".
 ::: win
 - **SSH agent**: logs in with the keys loaded in the Windows OpenSSH agent or PuTTY's Pageant.
 :::
diff --git a/cli-manager-cr/locales/help/ko.md b/cli-manager-cr/locales/help/ko.md
index 4c9bbac..af805c9 100644
--- a/cli-manager-cr/locales/help/ko.md
+++ b/cli-manager-cr/locales/help/ko.md
@@ -110,7 +110,12 @@ DariTerm 은 한 번에 하나만 실행됩니다. 이미 떠 있을 때 다시
 - 키 파일은 OpenSSH 형식과 PuTTY 의 PPK(v2·v3)를 읽습니다. 암호가 걸린 키는 키 암호를 묻습니다.
 - 서버 편집 > 로그인에서 [키 파일 선택]으로 고른 파일은 그 이름이 버튼 옆에 **"저장된 키 파일: id_ed25519"** 처럼 남아, 다음에 열어도 어떤 키를 골랐는지 볼 수 있습니다. 이 기능 전에 저장한 서버는 `.ssh` 폴더에서 같은 키가 든 파일을 찾아 이름을 보여 주고, 저장하면 기억합니다(보관함이 열려 있을 때). "저장된 계정 사용"으로 키 계정을 고르면 그 계정을 쓰는 다른 서버에 기록된 이름이 보입니다. 이름을 모를 때는 그 아래 안내대로 한 번 "이 서버에만 저장"에서 같은 파일을 고르면 됩니다. 키 내용은 파일이 아니라 보관함에 암호화되어 있으니 파일을 옮기거나 지워도 접속에는 영향이 없습니다.
 - SSH 키 계정이나 여러 서버가 함께 쓰는 공통 계정을 쓰는 서버에서 비밀번호를 물으면, 공통 계정은 바뀌지 않습니다. 키 계정이면 비밀번호를 저장하지 않으니 SSH 창 맨 위의 **제목 표시줄을 우클릭** > **공개 키를 이 서버에 등록…** 으로 키를 등록하세요. 공통 비밀번호 계정이면 그 서버 전용 계정이 따로 생깁니다.
-- **키 로그인이 안 되면** 비밀번호 창 위쪽에 까닭이 나옵니다. "서버가 이 키를 받지 않았습니다"는 서버에 공개 키가 등록되지 않은 경우가 대부분이니, 로그인한 뒤 제목 표시줄 우클릭 > **공개 키를 이 서버에 등록…** 으로 등록하세요. 그 밖에 "이 서버는 키 로그인을 받지 않습니다", "쓸 키가 없습니다", "개인 키를 읽지 못했습니다", 키와 비밀번호를 함께 쓰는 서버면 "SSH 키는 확인됐습니다"가 나옵니다.
+- **키 로그인이 안 되면** 비밀번호 창 위쪽에 까닭이 나옵니다. "서버가 이 키를 받지 않았습니다"에는 보낸 키의 종류와 지문(예: `RSA 4096 SHA256:…`)이 붙고, **비밀번호로 로그인하면 서버에서 정확한 원인을 찾아 터미널 맨 위에 "키 로그인 실패 까닭: … 해결: …" 한 줄로 알려 줍니다**:
+  - **공개 키가 등록되지 않음**(가장 흔함) → 제목 표시줄 우클릭 > **공개 키를 이 서버에 등록…**
+  - **서버가 그 키 종류를 받지 않음** — 예: 보안 정책(FIPS)이 걸린 서버는 ED25519 를 받지 않고, RSA 는 3072비트 이상만 받습니다. 서버가 받는 키 종류가 함께 나오니, 같은 메뉴의 **SSH 키 만들기**로 그 종류(예: RSA 4096)의 키를 만들어 등록하세요.
+  - **권한·소유자·SELinux 레이블** 문제면 서버에서 칠 명령(`chmod go-w …`, `restorecon -Rv ~/.ssh` 등)을 알려 줍니다.
+  - 원인을 찾지 못하면 서버 관리자에게 sshd 기록을 확인해 달라고 하라고 나옵니다. 서버의 설정 파일은 일반 사용자로 읽을 수 있는 것만 봅니다.
+- 그 밖에 비밀번호 창에는 "이 서버는 키 로그인을 받지 않습니다", "쓸 키가 없습니다", "개인 키를 읽지 못했습니다", 키와 비밀번호를 함께 쓰는 서버면 "SSH 키는 확인됐습니다"가 나옵니다.
 ::: win
 - **SSH 에이전트**: Windows OpenSSH 에이전트와 PuTTY 의 Pageant 에 올라간 키로 로그인합니다.
 :::
diff --git a/cli-manager-cr/locales/ja.json b/cli-manager-cr/locales/ja.json
index aae8298..8682179 100644
--- a/cli-manager-cr/locales/ja.json
+++ b/cli-manager-cr/locales/ja.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "踏み台サーバーが見つかりません",
   "be.ssh.pwSaved": "パスワードを暗号化して保存しました",
   "be.ssh.pwNotSavedKey": "このサーバーは SSH キーアカウント「{name}」を使います。共通アカウントを守るため、パスワードは保存しませんでした — この SSH ペイン上部のタイトルバーを右クリック >「公開キーをこのサーバーに登録…」でキーを登録すると次から聞かれません",
-  "be.ssh.keyRejected": "SSH キーでのログインに失敗したため、パスワードでログインします。サーバーがこのキーを受け付けませんでした — このサーバーに公開キーが登録されていないようです。ログイン後、SSH ペイン上部のタイトルバーを右クリック >「公開キーをこのサーバーに登録…」で登録すると、次からキーでログインします。",
+  "be.ssh.keyRejected": "SSH キーでのログインに失敗したため、パスワードでログインします。サーバーがこのキー({keys})を受け付けませんでした。ログインするとサーバーで原因を確認してターミナルにお知らせします — 多くは公開キーが登録されていないためで、その場合は SSH ペイン上部のタイトルバーを右クリック >「公開キーをこのサーバーに登録…」で登録すると、次からキーでログインします。",
   "be.ssh.keyNotAllowed": "SSH キーでログインできないため、パスワードでログインします。このサーバーはキーでのログイン(publickey)を受け付けません。",
   "be.ssh.keyMissing": "SSH キーでログインできないため、パスワードでログインします。使えるキーがありません — サーバーの編集 > ログインでキーファイルかキーアカウントを選んでください。",
   "be.ssh.keyUnreadable": "SSH キーでログインできないため、パスワードでログインします。秘密キーを読み込めませんでした: {error}",
   "be.ssh.keyPartial": "SSH キーは確認されました。このサーバーはキーとパスワードの両方を求めるため、パスワードも聞かれます。",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "キーでのログインに失敗した原因: このサーバーは {type} キーを受け付けません(受け付けるキー: {allowed})。対処: タイトルバーを右クリック >「公開キーをこのサーバーに登録…」>[SSH キーを作成]で受け付けられる種類のキーを作成して登録してください。ポリシーの変更はサーバー管理者に依頼してください。",
+  "be.ssh.keyDiagRsaSize": "キーでのログインに失敗した原因: このサーバーは {min} ビット以上の RSA キーのみ受け付けます(送ったキーは {bits} ビット)。対処: タイトルバーを右クリック >「公開キーをこのサーバーに登録…」>[SSH キーを作成]で {min} ビット以上(4096 推奨)の RSA キーか、受け付けられる別の種類のキーを作成して登録してください。",
+  "be.ssh.keyDiagNoFile": "キーでのログインに失敗した原因: サーバーに ~/.ssh/authorized_keys ファイルがなく、キーが登録されていません(送ったキー: {key})。対処: この SSH ペイン上部のタイトルバーを右クリック >「公開キーをこのサーバーに登録…」で登録してください。",
+  "be.ssh.keyDiagNotRegistered": "キーでのログインに失敗した原因: サーバーの ~/.ssh/authorized_keys にこのキー({key})がありません。対処: この SSH ペイン上部のタイトルバーを右クリック >「公開キーをこのサーバーに登録…」で登録してください。",
+  "be.ssh.keyDiagPerm": "キーでのログインに失敗した原因: キーは登録されていますが、{path} が他のユーザーにも書き込み可能({mode})なため、サーバー(sshd)がキーを無視します。対処: サーバーで chmod go-w {path} (~/.ssh は 700、authorized_keys は 600 を推奨)。",
+  "be.ssh.keyDiagOwner": "キーでのログインに失敗した原因: キーは登録されていますが、{path} の所有者(uid {owner})がログインユーザーではないため、サーバー(sshd)がキーを無視します。対処: サーバーで sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "キーでのログインに失敗した原因: キーは登録されていますが、SELinux ラベルが正しくない({path}: {label})ため、サーバー(sshd)が読めません。対処: サーバーで restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "キーが拒否された原因をサーバーで見つけられませんでした — キー({key})は登録済みで、権限も正しいです。サーバー管理者に sshd のログ(/var/log/secure または /var/log/auth.log)でこのキーを確認するよう依頼してください。",
   "be.ssh.pwSavedOwn": "共通アカウント「{name}」はそのままにし、このサーバー専用のパスワードを暗号化して保存しました",
   "be.ssh.pwOwnName": "{alias} パスワード",
   "be.cred.keyRepaired": "パスワードアカウントに誤って変わった SSH キーアカウント {count} 件を元に戻しました: {names}。設定 > セキュリティの [名前] で名前を変えられます",
diff --git a/cli-manager-cr/locales/ko.json b/cli-manager-cr/locales/ko.json
index 7160b30..1d52c98 100644
--- a/cli-manager-cr/locales/ko.json
+++ b/cli-manager-cr/locales/ko.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "경유 서버를 찾을 수 없습니다",
   "be.ssh.pwSaved": "비밀번호를 암호화해 저장했습니다",
   "be.ssh.pwNotSavedKey": "이 서버는 SSH 키 계정 \"{name}\"을(를) 씁니다. 공통 계정을 지키려고 비밀번호는 저장하지 않았습니다 — 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > \"공개 키를 이 서버에 등록…\" 으로 키를 등록하면 다음부터 묻지 않습니다",
-  "be.ssh.keyRejected": "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키를 받지 않았습니다 — 서버에 이 공개 키가 등록되어 있지 않은 것 같습니다. 로그인한 뒤 SSH 창 맨 위의 제목 표시줄을 우클릭 > \"공개 키를 이 서버에 등록…\" 으로 등록하면 다음부터 키로 로그인합니다.",
+  "be.ssh.keyRejected": "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키({keys})를 받지 않았습니다. 로그인하면 서버에서 까닭을 확인해 터미널에 알려 드립니다 — 공개 키가 등록되지 않은 경우가 가장 많고, 그때는 SSH 창 맨 위의 제목 표시줄을 우클릭 > \"공개 키를 이 서버에 등록…\" 으로 등록하면 다음부터 키로 로그인합니다.",
   "be.ssh.keyNotAllowed": "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 이 서버는 키 로그인(publickey)을 받지 않습니다.",
   "be.ssh.keyMissing": "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 쓸 키가 없습니다 — 서버 편집 > 로그인에서 키 파일이나 키 계정을 고르세요.",
   "be.ssh.keyUnreadable": "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 개인 키를 읽지 못했습니다: {error}",
   "be.ssh.keyPartial": "SSH 키는 확인됐습니다. 이 서버는 키와 비밀번호를 함께 요구해 비밀번호를 한 번 더 묻습니다.",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "키 로그인 실패 까닭: 이 서버는 {type} 키를 받지 않습니다(서버가 받는 키: {allowed}). 해결: 제목 표시줄 우클릭 > \"공개 키를 이 서버에 등록…\" > [SSH 키 만들기]로 서버가 받는 종류의 키를 새로 만들어 등록하세요. 서버 정책을 바꾸려면 서버 관리자에게 요청하세요.",
+  "be.ssh.keyDiagRsaSize": "키 로그인 실패 까닭: 이 서버는 RSA 키를 {min}비트 이상만 받습니다(보낸 키 {bits}비트). 해결: 제목 표시줄 우클릭 > \"공개 키를 이 서버에 등록…\" > [SSH 키 만들기]로 RSA {min}비트 이상(4096 권장)이나 서버가 받는 다른 종류의 키를 새로 만들어 등록하세요.",
+  "be.ssh.keyDiagNoFile": "키 로그인 실패 까닭: 서버에 ~/.ssh/authorized_keys 파일이 없어 등록된 키가 없습니다(보낸 키: {key}). 해결: 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > \"공개 키를 이 서버에 등록…\" 으로 등록하세요.",
+  "be.ssh.keyDiagNotRegistered": "키 로그인 실패 까닭: 서버의 ~/.ssh/authorized_keys 에 이 키({key})가 없습니다. 해결: 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > \"공개 키를 이 서버에 등록…\" 으로 등록하세요.",
+  "be.ssh.keyDiagPerm": "키 로그인 실패 까닭: 키는 등록돼 있지만 {path} 를 다른 사용자도 쓸 수 있어({mode}) 서버(sshd)가 키를 무시합니다. 해결: 서버에서 chmod go-w {path} (~/.ssh 는 700, authorized_keys 는 600 권장).",
+  "be.ssh.keyDiagOwner": "키 로그인 실패 까닭: 키는 등록돼 있지만 {path} 의 소유자(uid {owner})가 로그인 사용자가 아니어서 서버(sshd)가 키를 무시합니다. 해결: 서버에서 sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "키 로그인 실패 까닭: 키는 등록돼 있지만 SELinux 레이블이 맞지 않아({path}: {label}) 서버(sshd)가 읽지 못합니다. 해결: 서버에서 restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "키 로그인 실패 까닭을 서버에서 찾지 못했습니다 — 키({key})는 등록돼 있고 권한도 맞습니다. 서버 관리자에게 sshd 기록(/var/log/secure 또는 /var/log/auth.log)에서 이 키를 확인해 달라고 하세요.",
   "be.ssh.pwSavedOwn": "공통 계정 \"{name}\"은(는) 그대로 두고, 이 서버 전용 비밀번호를 암호화해 저장했습니다",
   "be.ssh.pwOwnName": "{alias} 비밀번호",
   "be.cred.keyRepaired": "비밀번호 계정으로 잘못 바뀐 SSH 키 계정 {count}개를 되돌렸습니다: {names}. 설정 > 보안에서 [이름]으로 이름을 바꿀 수 있습니다",
diff --git a/cli-manager-cr/locales/pt.json b/cli-manager-cr/locales/pt.json
index a28eb90..a271b20 100644
--- a/cli-manager-cr/locales/pt.json
+++ b/cli-manager-cr/locales/pt.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "Servidor de salto não encontrado",
   "be.ssh.pwSaved": "Senha salva criptografada",
   "be.ssh.pwNotSavedKey": "Este servidor usa a conta de chave SSH \"{name}\". A senha não foi salva para preservar a conta compartilhada — clique com o botão direito na barra de título no topo deste painel SSH > \"Adicionar chave pública a este servidor…\" para não ser perguntado novamente",
-  "be.ssh.keyRejected": "O login com chave SSH falhou, então o login será feito com senha. O servidor não aceitou esta chave — a chave pública não parece estar registrada no servidor. Depois de entrar, clique com o botão direito na barra de título no topo do painel SSH > \"Adicionar chave pública a este servidor…\" para registrá-la, e na próxima vez a chave será usada.",
+  "be.ssh.keyRejected": "O login com chave SSH falhou; entrando com senha. O servidor não aceitou esta chave ({keys}). Depois do login, a causa é verificada no servidor e mostrada no terminal — o mais comum é a chave pública não estar registrada; nesse caso, clique com o botão direito na barra de título do painel SSH > \"Adicionar chave pública a este servidor…\" para registrá-la, e a chave será usada na próxima vez.",
   "be.ssh.keyNotAllowed": "Não é possível entrar com chave SSH, então o login será feito com senha. Este servidor não aceita login por chave (publickey).",
   "be.ssh.keyMissing": "Não é possível entrar com chave SSH, então o login será feito com senha. Não há chave para usar — escolha um arquivo de chave ou uma conta de chave em Editar servidor > Login.",
   "be.ssh.keyUnreadable": "Não é possível entrar com chave SSH, então o login será feito com senha. Não foi possível ler a chave privada: {error}",
   "be.ssh.keyPartial": "A chave SSH foi aceita. Este servidor exige chave e senha, por isso pede também a senha.",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "Falha no login com chave: este servidor não aceita chaves {type} (aceitas: {allowed}). Solução: clique com o botão direito na barra de título > \"Adicionar chave pública a este servidor…\" > [Criar chave SSH] para criar uma chave de um tipo aceito e registrá-la, ou peça ao administrador do servidor para mudar a política.",
+  "be.ssh.keyDiagRsaSize": "Falha no login com chave: este servidor só aceita chaves RSA de {min} bits ou mais (a chave tem {bits} bits). Solução: clique com o botão direito na barra de título > \"Adicionar chave pública a este servidor…\" > [Criar chave SSH] para criar uma chave RSA de {min} bits ou mais (4096 recomendado) ou de outro tipo aceito e registrá-la.",
+  "be.ssh.keyDiagNoFile": "Falha no login com chave: o servidor não tem o arquivo ~/.ssh/authorized_keys, então nenhuma chave está registrada (chave enviada: {key}). Solução: clique com o botão direito na barra de título deste painel SSH > \"Adicionar chave pública a este servidor…\".",
+  "be.ssh.keyDiagNotRegistered": "Falha no login com chave: esta chave ({key}) não está em ~/.ssh/authorized_keys no servidor. Solução: clique com o botão direito na barra de título deste painel SSH > \"Adicionar chave pública a este servidor…\".",
+  "be.ssh.keyDiagPerm": "Falha no login com chave: a chave está registrada, mas outros usuários podem gravar em {path} ({mode}), por isso o servidor (sshd) a ignora. Solução no servidor: chmod go-w {path} (recomendado 700 para ~/.ssh e 600 para authorized_keys).",
+  "be.ssh.keyDiagOwner": "Falha no login com chave: a chave está registrada, mas {path} pertence a outro usuário (uid {owner}), por isso o servidor (sshd) a ignora. Solução no servidor: sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "Falha no login com chave: a chave está registrada, mas o rótulo SELinux está incorreto ({path}: {label}), por isso o servidor (sshd) não consegue lê-la. Solução no servidor: restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "Não foi possível encontrar no servidor por que a chave foi recusada — a chave ({key}) está registrada e as permissões estão corretas. Peça ao administrador do servidor para verificar o log do sshd (/var/log/secure ou /var/log/auth.log) para esta chave.",
   "be.ssh.pwSavedOwn": "A conta compartilhada \"{name}\" foi mantida e uma senha criptografada foi salva só para este servidor",
   "be.ssh.pwOwnName": "Senha de {alias}",
   "be.cred.keyRepaired": "{count} conta(s) de chave SSH convertidas por engano em contas de senha foram restauradas: {names}. Renomeie com [Renomear] em Configurações > Segurança",
diff --git a/cli-manager-cr/locales/ru.json b/cli-manager-cr/locales/ru.json
index 19af3ca..96b7365 100644
--- a/cli-manager-cr/locales/ru.json
+++ b/cli-manager-cr/locales/ru.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "Промежуточный сервер не найден",
   "be.ssh.pwSaved": "Пароль сохранён в зашифрованном виде",
   "be.ssh.pwNotSavedKey": "Этот сервер использует учётную запись SSH-ключа «{name}». Пароль не сохранён, чтобы не изменить общую учётную запись — щёлкните правой кнопкой по заголовку вверху этой SSH-панели > «Добавить открытый ключ на этот сервер…», и пароль больше не будут спрашивать",
-  "be.ssh.keyRejected": "Вход по SSH-ключу не удался, поэтому выполняется вход по паролю. Сервер не принял этот ключ — похоже, открытый ключ не добавлен на сервер. После входа щёлкните правой кнопкой по заголовку вверху SSH-панели > «Добавить открытый ключ на этот сервер…», и в следующий раз будет использоваться ключ.",
+  "be.ssh.keyRejected": "Не удалось войти по SSH-ключу, вход по паролю. Сервер не принял этот ключ ({keys}). После входа причина будет проверена на сервере и показана в терминале — чаще всего открытый ключ не зарегистрирован; тогда щёлкните правой кнопкой по заголовку вверху панели SSH > «Добавить открытый ключ на этот сервер…», чтобы зарегистрировать его, и в следующий раз будет использован ключ.",
   "be.ssh.keyNotAllowed": "Вход по SSH-ключу невозможен, поэтому выполняется вход по паролю. Этот сервер не принимает вход по ключу (publickey).",
   "be.ssh.keyMissing": "Вход по SSH-ключу невозможен, поэтому выполняется вход по паролю. Нет ключа для входа — выберите файл ключа или учётную запись ключа в разделе Изменить сервер > Вход.",
   "be.ssh.keyUnreadable": "Вход по SSH-ключу невозможен, поэтому выполняется вход по паролю. Не удалось прочитать закрытый ключ: {error}",
   "be.ssh.keyPartial": "SSH-ключ принят. Этот сервер требует и ключ, и пароль, поэтому также запрашивает пароль.",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "Вход по ключу не удался: этот сервер не принимает ключи {type} (принимаются: {allowed}). Решение: правый щелчок по заголовку > «Добавить открытый ключ на этот сервер…» > [Создать SSH-ключ] — создайте ключ допустимого типа и зарегистрируйте его, либо попросите администратора сервера изменить политику.",
+  "be.ssh.keyDiagRsaSize": "Вход по ключу не удался: этот сервер принимает только RSA-ключи длиной не менее {min} бит (у ключа {bits} бит). Решение: правый щелчок по заголовку > «Добавить открытый ключ на этот сервер…» > [Создать SSH-ключ] — создайте RSA-ключ не менее {min} бит (рекомендуется 4096) или ключ другого допустимого типа и зарегистрируйте его.",
+  "be.ssh.keyDiagNoFile": "Вход по ключу не удался: на сервере нет файла ~/.ssh/authorized_keys, поэтому ни один ключ не зарегистрирован (отправленный ключ: {key}). Решение: правый щелчок по заголовку вверху этой панели SSH > «Добавить открытый ключ на этот сервер…».",
+  "be.ssh.keyDiagNotRegistered": "Вход по ключу не удался: этого ключа ({key}) нет в ~/.ssh/authorized_keys на сервере. Решение: правый щелчок по заголовку вверху этой панели SSH > «Добавить открытый ключ на этот сервер…».",
+  "be.ssh.keyDiagPerm": "Вход по ключу не удался: ключ зарегистрирован, но {path} доступен на запись другим пользователям ({mode}), поэтому сервер (sshd) его игнорирует. Решение на сервере: chmod go-w {path} (рекомендуется 700 для ~/.ssh и 600 для authorized_keys).",
+  "be.ssh.keyDiagOwner": "Вход по ключу не удался: ключ зарегистрирован, но владелец {path} — другой пользователь (uid {owner}), поэтому сервер (sshd) его игнорирует. Решение на сервере: sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "Вход по ключу не удался: ключ зарегистрирован, но метка SELinux неверна ({path}: {label}), поэтому сервер (sshd) не может его прочитать. Решение на сервере: restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "Не удалось найти на сервере, почему ключ был отклонён — ключ ({key}) зарегистрирован, права в порядке. Попросите администратора сервера проверить журнал sshd (/var/log/secure или /var/log/auth.log) для этого ключа.",
   "be.ssh.pwSavedOwn": "Общая учётная запись «{name}» не изменена, пароль сохранён в зашифрованном виде только для этого сервера",
   "be.ssh.pwOwnName": "Пароль {alias}",
   "be.cred.keyRepaired": "Восстановлено учётных записей SSH-ключей, ошибочно превращённых в парольные: {count} ({names}). Переименовать можно кнопкой [Имя] в Настройки > Безопасность",
diff --git a/cli-manager-cr/locales/tw.json b/cli-manager-cr/locales/tw.json
index d61ec31..bc1f344 100644
--- a/cli-manager-cr/locales/tw.json
+++ b/cli-manager-cr/locales/tw.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "找不到跳板伺服器",
   "be.ssh.pwSaved": "已加密儲存密碼",
   "be.ssh.pwNotSavedKey": "此伺服器使用 SSH 金鑰帳戶「{name}」。為保護共用帳戶,未儲存密碼 — 在此 SSH 窗格頂端的標題列按右鍵 >「將公開金鑰新增到此伺服器…」註冊金鑰後,下次不再詢問",
-  "be.ssh.keyRejected": "SSH 金鑰登入失敗,改用密碼登入。伺服器未接受此金鑰 — 伺服器上似乎沒有登記此公開金鑰。登入後在 SSH 窗格頂端的標題列按右鍵 >「將公開金鑰新增到此伺服器…」登記,下次即可用金鑰登入。",
+  "be.ssh.keyRejected": "SSH 金鑰登入失敗,改用密碼登入。伺服器不接受此金鑰({keys})。登入後會在伺服器上檢查原因並顯示在終端機中 — 最常見的是未登錄公開金鑰,此時在 SSH 窗格頂端的標題列按右鍵 >「將公開金鑰新增到此伺服器…」進行登錄,下次即可用金鑰登入。",
   "be.ssh.keyNotAllowed": "無法用 SSH 金鑰登入,改用密碼登入。此伺服器不接受金鑰登入(publickey)。",
   "be.ssh.keyMissing": "無法用 SSH 金鑰登入,改用密碼登入。沒有可用的金鑰 — 請在 編輯伺服器 > 登入 中選擇金鑰檔案或金鑰帳戶。",
   "be.ssh.keyUnreadable": "無法用 SSH 金鑰登入,改用密碼登入。無法讀取私密金鑰: {error}",
   "be.ssh.keyPartial": "SSH 金鑰已通過驗證。此伺服器同時要求金鑰和密碼,因此還會詢問密碼。",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "金鑰登入失敗原因: 此伺服器不接受 {type} 金鑰(接受的金鑰: {allowed})。解決: 在標題列按右鍵 >「將公開金鑰新增到此伺服器…」>[建立 SSH 金鑰],建立伺服器接受類型的新金鑰並登錄;如需變更原則,請洽伺服器管理員。",
+  "be.ssh.keyDiagRsaSize": "金鑰登入失敗原因: 此伺服器只接受 {min} 位元以上的 RSA 金鑰(傳送的金鑰為 {bits} 位元)。解決: 在標題列按右鍵 >「將公開金鑰新增到此伺服器…」>[建立 SSH 金鑰],建立 {min} 位元以上(建議 4096)的 RSA 金鑰或伺服器接受的其他類型金鑰並登錄。",
+  "be.ssh.keyDiagNoFile": "金鑰登入失敗原因: 伺服器上沒有 ~/.ssh/authorized_keys 檔案,未登錄任何金鑰(傳送的金鑰: {key})。解決: 在此 SSH 窗格頂端的標題列按右鍵 >「將公開金鑰新增到此伺服器…」進行登錄。",
+  "be.ssh.keyDiagNotRegistered": "金鑰登入失敗原因: 伺服器的 ~/.ssh/authorized_keys 中沒有此金鑰({key})。解決: 在此 SSH 窗格頂端的標題列按右鍵 >「將公開金鑰新增到此伺服器…」進行登錄。",
+  "be.ssh.keyDiagPerm": "金鑰登入失敗原因: 金鑰已登錄,但其他使用者也可寫入 {path}({mode}),伺服器(sshd)因此忽略該金鑰。解決: 在伺服器上執行 chmod go-w {path}(建議 ~/.ssh 為 700,authorized_keys 為 600)。",
+  "be.ssh.keyDiagOwner": "金鑰登入失敗原因: 金鑰已登錄,但 {path} 的擁有者(uid {owner})不是登入使用者,伺服器(sshd)因此忽略該金鑰。解決: 在伺服器上執行 sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "金鑰登入失敗原因: 金鑰已登錄,但 SELinux 標籤不正確({path}: {label}),伺服器(sshd)無法讀取。解決: 在伺服器上執行 restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "無法在伺服器上找到金鑰被拒絕的原因 — 金鑰({key})已登錄且權限正確。請洽伺服器管理員在 sshd 記錄(/var/log/secure 或 /var/log/auth.log)中檢查此金鑰。",
   "be.ssh.pwSavedOwn": "保留共用帳戶「{name}」不變，已為此伺服器單獨加密儲存密碼",
   "be.ssh.pwOwnName": "{alias} 密碼",
   "be.cred.keyRepaired": "已還原 {count} 個被誤改為密碼帳戶的 SSH 金鑰帳戶：{names}。可在 設定 > 安全性 中用 [重新命名] 重新命名",
diff --git a/cli-manager-cr/locales/zh.json b/cli-manager-cr/locales/zh.json
index 1a2216e..1fbc31c 100644
--- a/cli-manager-cr/locales/zh.json
+++ b/cli-manager-cr/locales/zh.json
@@ -919,12 +919,20 @@
   "be.jump.notFound": "找不到跳板服务器",
   "be.ssh.pwSaved": "已加密保存密码",
   "be.ssh.pwNotSavedKey": "此服务器使用 SSH 密钥账户“{name}”。为保护公共账户,未保存密码 — 右键点击此 SSH 窗格顶部的标题栏 >“将公钥添加到此服务器…”登记密钥后,下次不再询问",
-  "be.ssh.keyRejected": "SSH 密钥登录失败,改用密码登录。服务器未接受此密钥 — 服务器上似乎没有登记此公钥。登录后右键点击 SSH 窗格顶部的标题栏 >“将公钥添加到此服务器…”进行登记,下次即可用密钥登录。",
+  "be.ssh.keyRejected": "SSH 密钥登录失败,改用密码登录。服务器不接受此密钥({keys})。登录后会在服务器上检查原因并显示在终端中 — 最常见的是未注册公钥,此时右键单击 SSH 窗格顶部的标题栏 >“将公钥添加到此服务器…”进行注册,下次即可用密钥登录。",
   "be.ssh.keyNotAllowed": "无法用 SSH 密钥登录,改用密码登录。此服务器不接受密钥登录(publickey)。",
   "be.ssh.keyMissing": "无法用 SSH 密钥登录,改用密码登录。没有可用的密钥 — 请在 编辑服务器 > 登录 中选择密钥文件或密钥账户。",
   "be.ssh.keyUnreadable": "无法用 SSH 密钥登录,改用密码登录。无法读取私钥: {error}",
   "be.ssh.keyPartial": "SSH 密钥已通过验证。此服务器同时要求密钥和密码,因此还会询问密码。",
   "be.ssh.keyFallback": "{name}: {reason}",
+  "be.ssh.keyDiagType": "密钥登录失败原因: 此服务器不接受 {type} 密钥(接受的密钥: {allowed})。解决: 右键单击标题栏 >“将公钥添加到此服务器…”>[创建 SSH 密钥],创建服务器接受类型的新密钥并注册;如需更改策略,请联系服务器管理员。",
+  "be.ssh.keyDiagRsaSize": "密钥登录失败原因: 此服务器只接受 {min} 位及以上的 RSA 密钥(发送的密钥为 {bits} 位)。解决: 右键单击标题栏 >“将公钥添加到此服务器…”>[创建 SSH 密钥],创建 {min} 位及以上(推荐 4096)的 RSA 密钥或服务器接受的其他类型密钥并注册。",
+  "be.ssh.keyDiagNoFile": "密钥登录失败原因: 服务器上没有 ~/.ssh/authorized_keys 文件,未注册任何密钥(发送的密钥: {key})。解决: 右键单击此 SSH 窗格顶部的标题栏 >“将公钥添加到此服务器…”进行注册。",
+  "be.ssh.keyDiagNotRegistered": "密钥登录失败原因: 服务器的 ~/.ssh/authorized_keys 中没有此密钥({key})。解决: 右键单击此 SSH 窗格顶部的标题栏 >“将公钥添加到此服务器…”进行注册。",
+  "be.ssh.keyDiagPerm": "密钥登录失败原因: 密钥已注册,但其他用户也可写入 {path}({mode}),服务器(sshd)因此忽略该密钥。解决: 在服务器上执行 chmod go-w {path}(建议 ~/.ssh 为 700,authorized_keys 为 600)。",
+  "be.ssh.keyDiagOwner": "密钥登录失败原因: 密钥已注册,但 {path} 的所有者(uid {owner})不是登录用户,服务器(sshd)因此忽略该密钥。解决: 在服务器上执行 sudo chown {user} {path}",
+  "be.ssh.keyDiagSelinux": "密钥登录失败原因: 密钥已注册,但 SELinux 标签不正确({path}: {label}),服务器(sshd)无法读取。解决: 在服务器上执行 restorecon -Rv ~/.ssh",
+  "be.ssh.keyDiagUnknown": "未能在服务器上找到密钥被拒绝的原因 — 密钥({key})已注册且权限正确。请联系服务器管理员在 sshd 日志(/var/log/secure 或 /var/log/auth.log)中检查此密钥。",
   "be.ssh.pwSavedOwn": "保留公共账户“{name}”不变，已为此服务器单独加密保存密码",
   "be.ssh.pwOwnName": "{alias} 密码",
   "be.cred.keyRepaired": "已恢复 {count} 个被误改为密码账户的 SSH 密钥账户：{names}。可在 设置 > 安全 中用 [重命名] 重命名",
diff --git a/cli-manager-cr/spec/protocols.md b/cli-manager-cr/spec/protocols.md
index 4d2c028..9c38c30 100644
--- a/cli-manager-cr/spec/protocols.md
+++ b/cli-manager-cr/spec/protocols.md
@@ -46,12 +46,28 @@
 
     | 경우 | 안내 |
     |---|---|
-    | 키를 보냈는데 서버가 받지 않음(서명 없음) | "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키를 받지 않았습니다 — 서버에 이 공개 키가 등록되어 있지 않은 것 같습니다. 로그인한 뒤 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 등록하면 다음부터 키로 로그인합니다." |
+    | 키를 보냈는데 서버가 받지 않음(서명 없음) | "SSH 키 로그인에 실패해 비밀번호로 로그인합니다. 서버가 이 키({보낸 키})를 받지 않았습니다. 로그인하면 서버에서 까닭을 확인해 터미널에 알려 드립니다 — 공개 키가 등록되지 않은 경우가 가장 많고, 그때는 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 등록하면 다음부터 키로 로그인합니다." — {보낸 키} 는 서버에 보낸 키마다 "종류 지문"(예: `RSA 4096 SHA256:Et/U…`, `ED25519 SHA256:RIlI…`, `ECDSA P-384 …`), ", " 로 잇고 3개를 넘으면 "…"(2026-12-07 D216) |
     | 서버가 공개 키 인증 방식을 받지 않음 | "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 이 서버는 키 로그인(publickey)을 받지 않습니다." |
     | 쓸 키가 없음(계정에 키 없음, `key`·`agent` 인데 에이전트도 없음·비어 있음) | "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 쓸 키가 없습니다 — 서버 편집 > 로그인에서 키 파일이나 키 계정을 고르세요." |
     | 개인 키를 읽지 못함(형식 오류, 키 암호 3번 틀림) | "SSH 키 로그인을 할 수 없어 비밀번호로 로그인합니다. 개인 키를 읽지 못했습니다: {오류}" |
     | 서버가 키를 받고도 비밀번호를 더 요구(부분 성공) | "SSH 키는 확인됐습니다. 이 서버는 키와 비밀번호를 함께 요구해 비밀번호를 한 번 더 묻습니다." |
   - 비밀번호 창이 뜨면 터미널에는 따로 내지 않는다. **저장된 비밀번호(3)로 넘어가 창이 뜨지 않으면** 터미널 안내로 한 번 "{별칭}: {안내}".
+- **로그인 뒤 원인 진단**(2026-12-07 사용자 요청 "정확한 문제와 해결 방법이 안 보이는데?", D216): SSH 표준은 서버가 키를 거부한 이유를 알려 주지 않는다. 위 표의 "서버가 받지 않음"으로 넘어가 **비밀번호(창·저장된 비밀번호·키보드-인터랙티브)로 로그인에 성공하면**, 셸을 열기 **전에** 같은 연결의 터미널과 별개인 exec 채널로 명령 하나를 실행해(시한 5초) 원인을 고르고 터미널 안내 한 줄로 낸다(서버의 첫 출력보다 먼저). 키로 들어왔거나 키 로그인을 하려던 접속이 아니면 하지 않는다. 경유 서버(점프 호스트)의 거부는 진단하지 않는다.
+  - 명령은 사용자의 로그인 셸이 무엇이든 같은 뜻이 되게 `sh -c '…'` 한 줄로 감싸고(안에 작은따옴표·느낌표·줄바꿈 없음), **일반 사용자 권한으로 읽을 수 있는 것만** 읽는다: 숫자 uid, `$HOME`, `~/.ssh/authorized_keys` 가 있는지와 내용, 홈·`~/.ssh`·`authorized_keys` 의 `ls -ldn`(권한 글자·숫자 소유자), `getenforce`, `~/.ssh`·`authorized_keys` 의 `ls -Zd`(SELinux 레이블), 읽을 수 있는 `/etc/ssh/sshd_config.d/*.conf`·`/etc/ssh/sshd_config`·`/etc/crypto-policies/back-ends/opensshserver.config`(RHEL 계열 암호 정책, 누구나 읽음)에서 줄 머리의 `PubkeyAcceptedAlgorithms`(옛 이름 `PubkeyAcceptedKeyTypes`)·`RequiredRSASize`(그 순서로 처음 나온 값). 항목마다 표지 줄(`@@UID` … `@@END`)로 나누고, `@@END` 까지 오지 않았거나 명령을 못 돌렸으면(채널 거부·시한) **아무것도 내지 않는다**(비밀번호 창의 안내만 남는다).
+  - 원인은 서버에 보낸 첫 키(계정의 키가 먼저)로, 위에서부터 먼저 맞는 하나:
+
+    | 순서 | 조건 | 안내 |
+    |---|---|---|
+    | 1 | 방식 목록이 이 키의 서명 방식을 하나도 받지 않음(RSA 키는 rsa-sha2-512·rsa-sha2-256·ssh-rsa 중 하나, 그 밖은 키 종류 그대로. 목록은 쉼표·`*`·`?` 패턴, `+`·`^` 로 시작하면 기본 목록을 모르니 받는다고 보고, `-` 로 시작하면 모두 빠질 때만 받지 않음) | "키 로그인 실패 까닭: 이 서버는 {키 종류} 키를 받지 않습니다(서버가 받는 키: {받는 키}). 해결: 제목 표시줄 우클릭 > "공개 키를 이 서버에 등록…" > [SSH 키 만들기]로 서버가 받는 종류의 키를 새로 만들어 등록하세요. 서버 정책을 바꾸려면 서버 관리자에게 요청하세요." — {키 종류} `ED25519`·`RSA`·`ECDSA P-256`·`DSA`, {받는 키} 는 목록을 그 이름으로 바꿔 같은 이름은 한 번, RSA 는 최소 크기가 있으면 `RSA ≥3072` |
+    | 2 | RSA 키의 비트 수 < `RequiredRSASize` | "키 로그인 실패 까닭: 이 서버는 RSA 키를 {최소}비트 이상만 받습니다(보낸 키 {비트}비트). 해결: 제목 표시줄 우클릭 > "공개 키를 이 서버에 등록…" > [SSH 키 만들기]로 RSA {최소}비트 이상(4096 권장)이나 서버가 받는 다른 종류의 키를 새로 만들어 등록하세요." |
+    | 3 | `authorized_keys` 가 없음 | "키 로그인 실패 까닭: 서버에 ~/.ssh/authorized_keys 파일이 없어 등록된 키가 없습니다(보낸 키: {키}). 해결: 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 등록하세요." |
+    | 4 | `authorized_keys` 의 키(옵션이 붙은 줄 포함) 중 같은 지문이 없음 | "키 로그인 실패 까닭: 서버의 ~/.ssh/authorized_keys 에 이 키({키})가 없습니다. 해결: 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 등록하세요." |
+    | 5 | 홈·`~/.ssh`·`authorized_keys` 순으로, 그룹이나 다른 사용자가 쓸 수 있음(권한 글자 6·9번째가 `w`) | "키 로그인 실패 까닭: 키는 등록돼 있지만 {경로} 를 다른 사용자도 쓸 수 있어({권한}) 서버(sshd)가 키를 무시합니다. 해결: 서버에서 chmod go-w {경로} (~/.ssh 는 700, authorized_keys 는 600 권장)." |
+    | 6 | 같은 순서로, 소유자가 로그인 사용자의 uid 도 0(root)도 아님 | "키 로그인 실패 까닭: 키는 등록돼 있지만 {경로} 의 소유자(uid {uid})가 로그인 사용자가 아니어서 서버(sshd)가 키를 무시합니다. 해결: 서버에서 sudo chown {사용자} {경로}" |
+    | 7 | `getenforce` 가 `Enforcing` 이고 `~/.ssh`·`authorized_keys` 의 레이블에 `:ssh_home_t:` 가 없음 | "키 로그인 실패 까닭: 키는 등록돼 있지만 SELinux 레이블이 맞지 않아({경로}: {레이블}) 서버(sshd)가 읽지 못합니다. 해결: 서버에서 restorecon -Rv ~/.ssh" |
+    | 8 | 그 밖 | "키 로그인 실패 까닭을 서버에서 찾지 못했습니다 — 키({키})는 등록돼 있고 권한도 맞습니다. 서버 관리자에게 sshd 기록(/var/log/secure 또는 /var/log/auth.log)에서 이 키를 확인해 달라고 하세요." |
+
+    {키} 는 위 표의 "종류 지문", {경로} 는 홈을 `~` 로 줄인 것. 확인한 실제 경우(2026-12-07, Rocky 9.5): 암호 정책 `FIPS:OSPP` 가 ED25519 를 받지 않음 → 1, ED25519 대신 만든 RSA 4096 을 등록하지 않음 → 4.
 - 비밀번호 요청 화면은 "암호화해 저장" 체크를 허용한다(allowSave). 인증에 **성공했을 때만** 저장 처리한다: 볼트가 열려 있고 저장된 서버일 때, 서버에 연결된 계정에 따라 다르게 저장한다(2026-12-02 D172 — 전에는 연결된 계정의 id 로 늘 "별칭 이름의 비밀번호 항목"을 써서, **키 계정이나 여러 서버가 함께 쓰는 공통 계정이 이 서버의 비밀번호 계정으로 바뀌었다**):
   - **키 계정**이면 저장하지 않는다(볼트·서버 설정 그대로). 터미널 안내 "이 서버는 SSH 키 계정 "{이름}"을(를) 씁니다. 공통 계정을 지키려고 비밀번호는 저장하지 않았습니다 — 이 SSH 창 맨 위의 제목 표시줄을 우클릭 > "공개 키를 이 서버에 등록…" 으로 키를 등록하면 다음부터 묻지 않습니다"(메뉴 위치를 "우클릭"이 아니라 제목 표시줄로 적는다 — 터미널 안의 우클릭은 기본 설정에서 붙여넣기다, D177).
   - **다른 서버도 쓰는 비밀번호 계정**(그 계정을 서버 계정·경유 서버 계정·프록시 계정으로 쓰는 다른 서버가 있음)이면 그 계정은 그대로 두고, 새 비밀번호 항목(이름 = 별칭, 그 이름의 계정이 이미 있으면 "{별칭} 비밀번호")을 만들어 이 서버에 연결한다. 안내 "공통 계정 "{이름}"은(는) 그대로 두고, 이 서버 전용 비밀번호를 암호화해 저장했습니다".
diff --git a/cli-manager-cr/spec/ui/host-editor.md b/cli-manager-cr/spec/ui/host-editor.md
index fd286b4..8c82ee6 100644
--- a/cli-manager-cr/spec/ui/host-editor.md
+++ b/cli-manager-cr/spec/ui/host-editor.md
@@ -31,7 +31,7 @@
 - 인증 방식이 비밀번호·개인 키일 때 **계정 저장 방식**(세그먼트): "이 서버에만 저장" / "저장된 계정 사용".
   - **공유 계정 선택**: 드롭다운 "저장된 계정"(첫 항목 "선택하세요", 항목은 `이름 (사용자) · 키|비밀번호`), 도움말 "같은 계정을 쓰는 서버 여러 대가 하나의 비밀번호를 공유합니다. 비밀번호를 바꾸면 모두 적용됩니다."
     - (2026-12-02, D170) 인증이 키 파일이고 고른 계정이 **키 계정**이면 드롭다운 아래에 그 계정의 키 파일 이름: 같은 계정을 쓰는 서버 중 `keyFile` 이 있는 첫 서버의 값(data/store.md §3), 없으면 보관함이 열려 있을 때 `key.matchFile` 로 `~/.ssh` 에서 찾은 이름 → **"저장된 키 파일: {이름}"**(열쇠 아이콘). 모르면 흐린 안내 "이 계정의 키 파일 이름이 기록되지 않았습니다. "이 서버에만 저장"에서 [키 파일 선택]으로 같은 파일을 고르고 저장하면 기록됩니다.". 저장하면 그 이름을 이 서버의 `keyFile` 로 둔다(모르면 없음).
-  - 편집으로 열 때 이 서버가 쓰는 계정이 있고 **계정 이름이 이 서버 별칭과 다르며 같은 계정을 쓰는 서버가 2개 이상**이면 처음부터 "저장된 계정 사용"으로 시작한다.
+  - 편집으로 열 때 이 서버가 쓰는 계정이 있고 **계정 이름이 이 서버 별칭과 다르면** 처음부터 "저장된 계정 사용"으로 시작한다(2026-12-07 D215 — 전에는 "같은 계정을 쓰는 서버가 2개 이상"도 요구해, 한 서버에서만 고른 공유 계정이 다시 열면 "이 서버에만 저장"으로 보였고 거기서 키를 넣으면 그 공유 계정을 덮어썼다).
   - **이 서버 전용 + 비밀번호**: 입력창 "비밀번호"(가려짐). 저장된 계정이 있으면 플레이스홀더 "••••••••  (저장됨)" 과 도움말 "저장된 비밀번호가 있습니다. 바꾸려면 새로 입력하세요.", 없으면 플레이스홀더 "비밀번호" 와 도움말 "비워 두면 처음 연결할 때 묻고, 저장 여부를 선택할 수 있습니다."
   - **이 서버 전용 + 개인 키**: [키 파일 선택] 버튼(파일 선택 창, `~/.ssh` 에서 시작) + 상태 글(2026-12-02 D168, 위에서부터 먼저 맞는 하나): 이번에 고른 파일이 있고 키 내용을 그 뒤 고치지 않았으면 **`{파일 이름} (저장하면 적용)`**(경로 없이, 열쇠 아이콘) / 키 내용 칸에 글자가 있으면 "붙여 넣은 키 (저장하면 적용)" / 저장된 키가 있고 파일 이름(data/store.md §3 `keyFile`, 없으면 같은 계정을 쓰는 다른 서버의 `keyFile` — 2026-12-02 D170)이 있으면 **"저장된 키 파일: {파일 이름}"**(열쇠 아이콘) / 저장된 키가 있고 파일 이름이 없으면(D168 전에 저장) 보관함이 열려 있을 때 `key.matchFile`(spec/ipc.md)로 `~/.ssh` 에서 같은 키가 든 파일을 찾아, 찾았으면 **"저장된 키 파일: {파일 이름}"**(2026-12-02 D169) / 못 찾았거나 보관함이 잠겼으면 "저장된 키 사용 중" + 그 아래 흐린 안내 "파일 이름이 기록되지 않은 키입니다. [키 파일 선택]으로 같은 파일을 고르고 저장하면 다음부터 이름이 보입니다."(D170, 키 내용 칸이 비어 있을 때) / 아니면 "선택된 키 없음"(흐린 글). "저장된 키"는 연결된 볼트 항목의 종류가 `key` 일 때다(목록을 아직 못 읽었으면 저장된 인증 방식이 `key` 인지로 본다) — 비밀번호 계정이 연결된 서버에서 인증을 키 파일로 바꾸면 "선택된 키 없음". 저장할 때 `keyFile`: 새 키를 저장했으면 고른 파일 이름(붙여 넣었거나 고친 키면 없음), 키를 바꾸지 않았고 같은 계정이면 원래 값(원래 값이 없으면 `key.matchFile` 로 찾은 이름, D169), 그 밖(다른 인증·공유 계정·로컬·시리얼)은 없음 / "또는 키 내용 붙여넣기"(4줄 입력, 플레이스홀더 `-----BEGIN OPENSSH PRIVATE KEY-----`) / "키 암호 (있으면)". 도움말 "OpenSSH, PEM, PuTTY PPK(v2·v3) 지원. 키 내용은 암호화되어 저장됩니다." PuTTY PPK 는 형식 2·3 모두 변환 없이 그대로 저장한다(2026-11-23, D106 — 전에는 v3 를 막고 변환을 안내했다).
   - **SSH 에이전트**: 안내 박스 "Windows에서는 OpenSSH 에이전트와 Pageant를, 그 외에는 SSH_AUTH_SOCK 에이전트를 사용합니다. 에이전트 인증이 실패하면 비밀번호를 묻습니다."
~~~~~~~~

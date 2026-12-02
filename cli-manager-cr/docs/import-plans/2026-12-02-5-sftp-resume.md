# 2026-12-02-5 끊긴 파일 전송을 이어 보내기 + 전송 목록 [취소] 버튼

> 작성: 2026-12-02 · 결정 **D176** · 적용 대상: git 저장소 1.2.0 에 **2026-12-02-1(도움말) → -2(SSH 키·계정 묶음) → -3(단일 실행) → -4(KI-013 클립보드) 를 차례로 적용한 상태**
> 이 계획서 하나로 적용할 수 있다. 바뀌는 47개 파일(수정 43 + 새 파일 4)의 패치가 끝의 **부록**에 있고, 꺼내서 `git apply` 하는 명령이 §C 에 있다. §D 는 파일마다 무엇이 왜 바뀌는지의 설명이고, 줄 단위 내용은 부록의 패치가 전부다. 도움말·명세·문구(10개 언어)도 패치에 들어 있다.

---

## A. 요청과 지금까지의 동작

- 사용자 질문(2026-12-02): **"현재는 파일을 올리다 중단되면 삭제하고 있다. resume 하게 하려면 어떻게 해야 하나?"**
- 그때의 동작(D104): 올리기·받기·끌어 놓기 복사가 모두 `internal/sftpfs/atomic.go` `writeReplace` 하나를 거쳐 `<이름>.dtpart-<무작위 8자리>` 에 쓰고, 끝나면 대상 이름으로 바꾼다. 실패·취소·끊김이면 임시 파일을 지운다. 이름이 매번 무작위라 남겨도 다음 전송이 알아볼 수 없었다. `Backend` 의 쓰기는 "새로 만들거나 비우기"뿐이었다.
- 방법을 답한 뒤 사용자가 정한 것:

| # | 사용자 결정 |
|---|---|
| 1 | 사용자가 **취소하면 삭제**한다(끊김·오류면 남긴다) |
| 2 | "다시 시도" 버튼은 만들지 않는다 |
| 3 | 이어 보낼 파일이 있으면 **창을 띄워 묻는다**: 이어 보낼지, 삭제하고 새로 보낼지 |
| 4 | **1MB 보다 크면 끝 10K 를 버리고 다시 쓴다.** 이때 그 10K 가 보낸 파일과 같은지 확인한다 |
| 5 | 이어 보냈으면 마지막에 **checksum** 을 확인한다. 서버에서 계산(A)이 안 되면 **모달로 묻는다**(보내는 쪽·받는 쪽 크기 표시) — 확인하겠다면 다시 읽어 계산(B), 안 하겠다면 **확인 없이 완료** |
| 6 | checksum 이 다르면 전송 실패로 보고 삭제한다. 두 크기가 다르면 삭제한다 |
| 7 | 여러 파일이면 모달에 "남은 파일에도 같게 적용". 모달이 떠 있는 동안 끊기거나 앱을 닫으면 임시 파일을 남긴다. A 가 안 되는 서버는 같은 연결에서 다시 시도하지 않는다 |
| 8 | **[올리기] 버튼 경로에 취소를 넣는다** — 확인해 보니 파일 패널의 "전송" 상자(올리기 버튼·탐색기에서 끌어 놓기·받기)에는 취소가 없었고, 취소 버튼은 패널끼리 끌어 놓는 복사 작업 목록에만 있었다 |

- 답이 없던 항목은 권장안으로 정했다: 끝 10K 가 다르면 **알리고 처음부터** 보낸다 · 남은 것이 **1MB 이하면 묻지 않고 처음부터** · **받기(서버 → 이 PC)와 끌어 놓기 복사도 같은 규칙**.

## B. 정한 것 (D176)

| 항목 | 결정 |
|---|---|
| 임시 이름 | 형식은 그대로 `<대상 이름>.dtpart-<8자리 16진>`. 이어 보내는 전송은 8자리를 **원본에서** 만든다: SHA-256(`원본 파일시스템 키` NUL `원본 경로` NUL `크기` NUL `수정 시각 나노초`) 앞 4바이트. 같은 원본 → 같은 곳이면 같은 이름, 원본이 바뀌면 다른 이름(예전 임시 파일에 잇지 않는다) |
| 이어 보내는 전송 | 파일 패널의 올리기·받기, 끌어 놓기 복사(이 PC ↔ 서버, 이 PC ↔ 이 PC) |
| 잇지 않는 쓰기 | 서버 → 서버 복사(이 PC 의 임시 사본을 끝나면 지우는 구조), "이 PC 앱으로 편집" 뒤 다시 올리기, 터미널 붙여넣기용 `dt-` 올리기(이름이 매번 다름). 전처럼 무작위 이름 + 실패하면 삭제 |
| 실패했을 때 임시 파일 | 취소 → 삭제. 끊김·오류 → 남김(단 1MB 이하면 지움, 끊겨서 못 지우면 다음 전송이 지움). checksum·크기 다름 → 삭제. 질문에 답 없음 → 남김 |
| 묻는 시점 | **전송 중, 그 파일 차례에** 기존 `ui.request`(비밀번호·호스트 키와 같은 장치)로 묻는다. kind `resume`·`verify` |
| 끝 10K | 남은 크기 − 10,240 위치부터 다시 쓴다. 그 전에 임시 파일의 끝 10,240바이트를 원본의 같은 위치와 비교 |
| checksum | SHA-256. 이 PC 파일은 읽어서 계산. 서버 파일은 같은 SSH 연결의 exec 채널로 `sha256sum '<경로>' 2>/dev/null \|\| shasum -a 256 '<경로>' 2>/dev/null`. 처음부터 끊기지 않고 보낸 파일은 확인하지 않는다 |
| 확인 시점 | 대상 이름으로 바꾸기 **전**, 임시 파일에 대해. 그래서 다르더라도 원래 있던 대상 파일은 그대로다 |
| 전송 취소 | 새 채널 `sftp.cancelTransfer`(전송 id). 대기 중이면 시작하지 않고, 진행 중이면 멈추고 임시 파일 삭제. 같이 시작한 묶음의 남은 파일도 시작하지 않는다. 올리기 요청은 오류 없이 끝난다 |
| 고르지 않은 안 | 처음 제안한 "시작 전에 검사해 목록을 돌려주고 한 번에 묻기(2단계 호출)" — 폴더는 시작 전에 서버의 임시 파일을 파일마다 찾아야 하고, checksum 질문은 어차피 전송 중에 물어야 해 같은 장치를 썼다. "남은 파일에도 같게 적용"으로 한 번만 묻게 할 수 있다 |
| 남는 것 | ① 원본이 바뀐 뒤 버려진 예전 임시 파일은 자동으로 치우지 않는다(파일 목록에 보이므로 직접 지운다) ② B(다시 읽어 확인) 중에는 진행률 없이 "확인 중"만 보인다 ③ 질문 창은 10분 동안 답이 없으면 "답 없음"으로 처리한다(기존 `ui.request` 규칙) ④ 앱 화면에서 두 창이 실제로 뜨는 것은 확인하지 못했다(§F). 실제 서버로 끊고 잇는 동작은 확인했다(§E) |

### 끝 10K 확인이 뜻이 있는 근거

SFTP 클라이언트를 동시 쓰기 옵션 없이 만든다(`internal/sshconn/sftp.go` `sftp.NewClientPipe(stdout, stdin)`). pkg/sftp v1.13.13 은 이때 조각(32KB)마다 서버의 응답을 받고 다음 조각을 보낸다(`File.ReadFrom` 의 순차 경로). 그래서 끊긴 임시 파일은 **앞에서부터 빈 곳 없이** 차 있고, 크기가 곧 받은 양이다. **`UseConcurrentWrites` 를 켜면 이 전제가 깨진다** — 켜려면 이어 보내기의 위치 계산을 다시 설계해야 한다.

---

## C. 적용 순서

작업 위치: **git 저장소 최상위**. 이 계획서는 `cli-manager-cr/docs/import-plans/2026-12-02-5-sftp-resume.md` 에 둔다.

### C.0 전제 확인

```powershell
Select-String -Path cli-manager-cr/docs/decisions.md -Pattern '^\| D175 ' | Measure-Object | % Count          # 1 (2026-12-02-4 적용됨)
Select-String -Path cli-manager-cr/docs/decisions.md -Pattern '^\| D176 ' | Measure-Object | % Count          # 0 (아직 안 함)
Test-Path cli-manager-cr/internal/sftpfs/resume.go                                                              # False
Select-String -Path cli-manager-cr/go.mod -Pattern 'github.com/pkg/sftp v1.13.13'                              # 1줄 (다른 버전이면 §B "근거"를 그 버전 소스로 다시 확인)
Select-String -Path cli-manager-cr/internal/sshconn/sftp.go -SimpleMatch 'sftp.NewClientPipe(stdout, stdin)' | Measure-Object | % Count   # 1 (옵션 없이 만듦 — §B 근거)
```

### C.1 패치 꺼내기 + 적용 (PowerShell)

```powershell
$plan = 'cli-manager-cr/docs/import-plans/2026-12-02-5-sftp-resume.md'
$text = [IO.File]::ReadAllText((Resolve-Path $plan), [Text.Encoding]::UTF8) -replace "`r`n", "`n"
$utf8 = New-Object Text.UTF8Encoding($false)
$rx = [regex]'(?s)<!-- FILE: (?<path>[^ ]+) -->\n~{8}[a-z]*\n(?<body>.*?)\n~{8}\n'
foreach ($m in $rx.Matches($text)) {
  $path = $m.Groups['path'].Value
  [IO.File]::WriteAllText((Join-Path (Get-Location) $path), $m.Groups['body'].Value + "`n", $utf8)
  "{0}  {1}" -f (Get-FileHash $path -Algorithm SHA256).Hash.ToLower(), $path
}
git apply --check --ignore-whitespace sftp-resume.patch
git apply --ignore-whitespace sftp-resume.patch
Remove-Item sftp-resume.patch
git status --short   # 수정 43 + 새 파일 4 (internal/sftpfs/resume.go, resume_test.go, realserver_test.go, frontend/src/screens/Resume.test.tsx)
```

bash:

```bash
python3 - <<'PY'   # python3 이 Store 별칭뿐인 Windows 는 python
import re, hashlib
t = open('cli-manager-cr/docs/import-plans/2026-12-02-5-sftp-resume.md', encoding='utf-8').read().replace('\r\n', '\n')
for m in re.finditer(r'(?s)<!-- FILE: (\S+) -->\n~{8}[a-z]*\n(.*?)\n~{8}\n', t):
    p, body = m.group(1), m.group(2) + '\n'
    open(p, 'w', encoding='utf-8', newline='\n').write(body)
    print(hashlib.sha256(body.encode('utf-8')).hexdigest(), p)
PY
git apply --check --ignore-whitespace sftp-resume.patch && git apply --ignore-whitespace sftp-resume.patch && rm sftp-resume.patch
```

꺼낸 패치의 SHA256 (LF): `d2637158940916dde4d227431923344d47a21215c2b916b283eeaac89ad34b7d`

### C.2 검증

```powershell
cd cli-manager-cr
go build ./... ; go vet ./... ; $env:GOOS='linux'; go vet ./... ; Remove-Item Env:GOOS
go test -race ./...                                  # internal/sftpfs 에 새 시험 21개(resume_test.go). 실서버 시험은 §C.3
cd frontend; npx tsc --noEmit; npm test; cd ..       # 기대 71개 파일 539개 (새 파일 Resume.test.tsx 6개)
wails build
```

### C.3 (선택) 실제 서버로 시험

SSH 서버 하나(홈에 수백 MB 여유, `sha256sum` 있으면 좋음)로 끊고 잇는 동작을 자동으로 확인한다. 서버 홈 아래 `dt-resume-test-<무작위>` 폴더를 만들어 쓰고 끝나면 지운다. 연결을 끊을 때는 시험이 SSH 연결을 직접 닫는다.

```powershell
cd cli-manager-cr
$env:DT_HOST='<서버>'; $env:DT_USER='<계정>'; $env:DT_KEY='<개인 키 파일>'   # 키 대신 $env:DT_PASS='<비밀번호>' 도 된다
$env:DT_SIZE_MB='64'                                                          # 더미 파일 크기(기본 64)
go test -tags realserver -count=1 -v -run TestRealServer ./internal/sftpfs/
Remove-Item Env:DT_HOST,Env:DT_USER,Env:DT_KEY,Env:DT_PASS,Env:DT_SIZE_MB -ErrorAction SilentlyContinue
```

| # | 하위 시험 | 확인하는 것 |
|---|---|---|
| 1 | 끊긴 뒤 이어 올리기 | 40% 에서 SSH 를 끊음 → 대상 이름 파일 없음, 남은 임시 파일이 **원본 앞부분과 같음(빈 곳 없음)** → [이어서 전송] → 진행 시작 = 남은 크기 − 10,240, 서버 `sha256sum` 1번, 단계 verify, 서버 파일 sha256 = 원본 |
| 2 | 앞부분이 망가진 임시 파일 | 서버에서 1000바이트 위치를 `dd` 로 바꿈 → 이어 올린 뒤 checksum 오류, 임시 파일 삭제, **기존 대상 파일 그대로** |
| 3 | 끝부분이 망가진 임시 파일 | 끝 100바이트 앞을 바꿈 → 알림 1번 + 처음부터 |
| 4 | 지우고 새로 전송 | 처음부터, 확인(서버 명령) 없음 |
| 5 | 답 없이 닫음 | 오류, 임시 파일 크기 그대로 |
| 6 | 서버에서 checksum 못 구함 | (명령 실패를 흉내) resume·verify 두 번 묻고(양쪽 크기 = 원본 크기) 다시 읽어 확인, 같은 연결에서는 명령을 다시 실행하지 않음 |
| 7 | 전송 목록 취소 | `UploadPaths` 도중 `CancelTransfer` → canceled, 오류 없음, 서버 폴더 비어 있음 |
| 8 | 받다 끊긴 뒤 이어 받기 | 이 PC 에 임시 파일이 남고 → 이어 받기 진행 시작 = 남은 크기 − 10,240, 서버 `sha256sum` 1번, 내용 같음 |

---

## D. 파일별 설명

### D.1 백엔드 — `internal/sftpfs`

| 파일 | 바뀌는 것 |
|---|---|
| `resume.go` (**새 파일**) | 이어 보내기 전부. 아래 D.1.1 |
| `backend.go` | `Backend` 에 `OpenReadAt(경로, 위치)`·`OpenWriteAt(경로, 위치)`(있는 파일을 비우지 않고 그 위치부터). SFTP 는 열고 `Seek`(pkg/sftp 의 `Seek` 는 서버에 묻지 않고 다음 읽기·쓰기 위치만 바꾼다), 이 PC 는 `os.OpenFile` + `Seek`. `sftpBackend` 에 `pHash *remoteHash`(값 복사본들이 같은 것을 가리키게 포인터) |
| `fs.go` | `NewFs` 가 `remoteHash` 를 붙여 만든다 |
| `atomic.go` | 임시 이름의 "대상 이름 자르기"를 `partStem` 으로 뽑았다(무작위 이름 `partPath` 와 원본에서 만드는 `resumePartPath` 가 함께 쓴다). `writeReplace` 는 잇지 않는 쓰기 전용으로 남는다(동작 그대로) |
| `transfer.go` | ① 전송 큐 취소: `job` 에 취소 표시, 실행 함수가 `*jobCtl`(진행·단계·취소 여부)을 받는다, `CancelTransfer(id)`, 끝 처리를 `finishJob` 으로 모음(`canceled` 상태) ② 전송 정보에 `M_szPhase`(`phase`) ③ `Service.SetResumeAsk`·`SetExec`·`newBatch` ④ `uploadFile`·`downloadFile` 이 `queueCopy(...)` → `resumeCopy.run()` 을 쓴다 ⑤ 취소하면 올리기는 남은 파일을 올리지 않고 오류 없이 끝나고, 받기는 묶음의 남은 파일을 건너뛴다 ⑥ 잇지 않는 전송용 `copyPlain` |
| `copyjob.go` | 서버를 거치지 않는 복사는 `copyFile` 이 `resumeCopy` 로 보낸다(묶음은 대상 세션의 질문 창구, 없으면 원본 세션 것). 서버 → 서버(relay)는 `pBatch` 가 nil 이라 전과 같은 `writeReplace`. 확인 중에는 단계가 `verify` |
| `edit.go`, `prompt.go` | 편집용 받기·다시 올리기와 `dt-` 올리기는 `copyPlain`(잇지 않음). 터미널에 폴더를 끌어 놓는 올리기는 이름이 그대로라 이어 보낸다 |
| `resume_test.go` (**새 파일**) | 시험 21개. D.1.2 |
| `realserver_test.go` (**새 파일**, 빌드 태그 `realserver`) | 실제 SSH 서버로 하는 시험 8가지. 평소 `go test` 에는 들어가지 않는다. §C.3·§E |
| `atomic_test.go`, `sftpfs_test.go` | 바뀐 함수 모양에 맞춤(내용은 그대로) |

#### D.1.1 `resume.go` 의 흐름 (`resumeCopy.run`)

```text
원본 Stat → 대상이 일반 파일이 아니거나 쓰기 금지면 대상 이름에 바로 쓴다(전과 같음, 잇지 않음)
임시 경로 = resumePartPath(대상, 원본 키·경로·크기·수정 시각)
  └ 그 임시 파일을 다른 전송이 쓰는 중이면(lockPart 실패) 무작위 이름의 writeReplace 로 보낸다
planResume:
  임시 파일 없음                         → 0 (처음부터)
  일반 파일 아님 / 1MB 이하 / 원본보다 큼  → 지우고 0
  그 밖: 묻는다(resume)
     이어서 전송  → 끝 10,240바이트를 원본과 비교 — 같으면 (남은 크기 − 10,240), 다르면 알리고 지우고 0
     지우고 새로  → 지우고 0
     답 없음      → ErrResumeLater (임시 파일 그대로)
쓰기: 위치 0 이면 OpenWrite(+ 기존 파일과 소유자·권한 맞추기), 아니면 OpenWriteAt. 원본은 OpenReadAt(위치)
  실패: 취소면 임시 파일 삭제, 아니면 남김(1MB 이하는 삭제)
이어 보냈으면 verify:
  크기 다름 → 삭제 + 오류
  checksum: 이 PC 는 읽어서, 서버는 remoteSum(exec). 한쪽이라도 못 구하면 묻는다(verify)
     checksum 확인 → 못 구한 쪽을 SFTP 로 다시 읽어 계산     확인하지 않음 → 그대로 완료     답 없음 → ErrResumeLater
  다름 → 삭제 + 오류
Replace(임시 → 대상)  (실패 처리는 writeReplace 와 같음)
```

- `transferBatch`: 한 번에 시작한 묶음. `decide(종류, …)` 가 "남은 파일에도 같게"로 기억한 답이 있으면 그것을, 없으면 물은 답을 준다. 물을 곳이 없으면(시험·창구 없음) 이어 보내지 않고 확인도 건너뛴다.
- `remoteHash.sum`: 절대 경로만, 줄바꿈이 든 이름은 다루지 않는다(셸에 넘기므로). 경로는 작은따옴표로 감싸고 안의 `'` 는 `'\''`. 명령이 실패하거나 출력 맨 앞이 16진 64자리가 아니면 **그 연결에서는 다시 실행하지 않는다**(`bUnsupported`). `parseHashLine` 은 이름에 특수 문자가 있을 때 붙는 맨 앞 `\` 를 뗀다.
- 진행률: 이어 보낼 때 건너뛴 양을 `fnSkip` 으로 먼저 더해, 전송 목록·복사 작업의 퍼센트가 남은 데서부터 시작한다.
- 읽기·쓰기 방식은 호출한 쪽 것을 그대로 쓴다(`fnCopy`): 전송 큐는 읽는 쪽을 감싸 세고(`progressReader`), 복사 작업은 쓰는 쪽을 감싸 센다(`copyWriter` — 서버에서 읽을 때 pkg/sftp 의 동시 읽기 `WriteTo` 가 그대로 쓰인다. `WriteTo` 는 `Seek` 한 위치부터 읽는다).

#### D.1.2 시험 (`resume_test.go`)

`breakBackend`(쓰기가 정한 바이트를 넘으면 끊긴 것처럼 실패, 쓴 바이트를 셈, 서버인 척하기)와 `askLog`(질문 기록 + 정해 둔 답)로 3MB 파일을 2MB 에서 끊는다.

| 시험 | 확인하는 것 |
|---|---|
| `TestResumeContinuesFromPart` | 끊기면 2MB 임시 파일이 남고 대상은 안 생김 → 다시 보내면 묻고(이름·양쪽 크기), 이어 쓴 바이트 = 1MB + 10,240 |
| `TestResumeFreshRewritesAll` | "지우고 새로" → 전체를 다시 씀 |
| `TestResumeNoAnswerKeepsPart` | 답 없음 → `ErrResumeLater`, 임시 파일 그대로 |
| `TestResumeTailDiffersStartsOver` | 끝 10K 안의 한 바이트가 다름 → 알림 1번 + 처음부터 |
| `TestResumeChecksumMismatchDeletesPart` | 앞쪽 한 바이트가 다름(끝은 같음) → checksum 에서 실패, 임시 파일 삭제, **원래 있던 대상 파일 그대로** |
| `TestResumeAsksBeforeReadingBack` | 서버가 checksum 을 못 구함 → 확인 질문(양쪽 크기) → "확인"이면 다시 읽어 다른 것을 찾아 실패·삭제 |
| `TestResumeSkipVerifyCompletes` | "확인하지 않음" → 그대로 완료 |
| `TestResumeVerifyNoAnswerKeepsPart` | 확인 질문에 답 없음 → 다 받은 임시 파일을 남김 |
| `TestResumeServerChecksumNoQuestion` | 서버가 구할 수 있으면 확인을 묻지 않음 |
| `TestResumeSmallPartStartsOver` · `TestBreakEarlyLeavesNoPart` | 1MB 이하는 묻지 않고 처음부터 · 조금 쓰다 끊기면 남기지 않음 |
| `TestResumeSourceChangedUsesNewPart` | 원본의 수정 시각이 바뀌면 잇지 않음 |
| `TestCancelDeletesPart` | 취소하면 크기와 상관없이 삭제 |
| `TestResumeOverSftp` | 실제 SFTP(메모리 파이프)로 올리다 끊김 → 이어 올림(진행률이 전체에 닿음) → 이어 받음 |
| `TestCancelTransferStopsBatch` | 전송 목록 취소: `canceled`, 서버에 남은 것 없음, 둘째 파일은 시작하지 않음, 올리기 요청은 오류 없음 |
| `TestCopyJobResumes` · `TestCopyJobResumesDownload` | 끌어 놓기 복사의 올리기·받기 방향 |
| `TestBatchRemembersAnswer` · `TestRemoteHash` | "남은 파일에도 같게" · 명령 문장·출력 해석·한 번 실패하면 다시 실행 안 함 |

### D.2 앱 연결 — `internal/app`, `internal/sshconn`

| 파일 | 바뀌는 것 |
|---|---|
| `internal/sshconn/sftp.go` | `Conn.Output(명령)` — 같은 연결에 exec 채널을 열어 표준 출력을 돌려준다 |
| `internal/app/ssh_app.go` | `sshSession.ExecOutput` (위를 부른다) |
| `internal/app/channels_sftp.go` | `sftpFor` 가 서비스를 만들 때 `SetResumeAsk(resumeAsk(세션 제목))`, SSH 면 `SetExec`. `resumeAsk` 는 `ui.request` 로 묻고 답 `{choice, all}` 을 해석(없거나 못 읽으면 빈 답). 채널 `sftp.cancelTransfer` |

### D.3 화면 — `frontend/src`

| 파일 | 바뀌는 것 |
|---|---|
| `state/requests.ts` | `UiRequest` 에 kind `resume`·`verify` (`sessionTitle, name, srcSize, dstSize, multi`) |
| `screens/RequestDialogs.tsx` | `ResumeView` — 두 질문의 창. 크기는 `3.0 MB (3,145,728 B)`. 버튼 [지우고 새로 전송]/[이어서 전송], [확인하지 않음]/[checksum 확인]. `multi` 면 "남은 파일에도 같게 적용". 닫기는 `null` |
| `screens/SftpPanel.tsx` | 전송 상자: 진행·대기 중이면 [취소], 취소된 줄은 금지 표시 + "취소됨", 확인 중이면 % 대신 "확인 중" |
| `screens/sftpOps.ts` | `cancelTransfer(id)` |
| `state/transfers.ts`, `state/copyJobs.ts`, `screens/CopyJobs.tsx` | `phase`, 복사 작업 단계 `verify`("이어 보낸 파일 확인 중") |
| `styles/rightpanel.css` | `.tr-cancel` |
| `ipc/fakeSftp.ts` | 가짜 백엔드의 `sftp.cancelTransfer` |
| `screens/Resume.test.tsx` (**새 파일**) | 시험 6개: 두 질문 창의 문구·크기·답, "남은 파일에도 같게", Esc = null, 취소 버튼이 진행·대기 중에만 있고 `sftp.cancelTransfer` 를 부름, "확인 중" |

### D.4 문구 — `locales/*.json` (10개 언어, 19개 키)

`cj.verify` · `sftp.verifying` · `resume.title` `body` `sizes` `ask` `continue` `fresh` `all` · `verify.title` `body` `detail` `yes` `no` · `be.transfer.canceled` · `be.resume.later` `tailDiff` `sizeDiff` `hashDiff`. 올리기·받기 양쪽에 쓰이므로 "이어서 전송 / 보내는 쪽 · 받는 쪽"처럼 방향에 매이지 않게 썼다.

### D.5 명세·도움말·기록

| 파일 | 바뀌는 것 |
|---|---|
| `spec/protocols.md` §3 | "전송 취소", "파일 쓰기(임시 이름)"의 8자리·실패 때 처리, 새 항목 **"이어 보내기"**(1~6) |
| `spec/ipc.md` | 채널 `sftp.cancelTransfer`, `ui.request` kind `resume`·`verify`, `transfer.update` 의 `phase` |
| `spec/ui/dialogs.md` | §4.4 이어 보내기 창 |
| `spec/ui/sftp-snippets.md` §2.6 | 전송 목록의 [취소]·"취소됨"·"확인 중" |
| `spec/behavior/file-panel.md` | 복사 작업의 취소·실패 때 임시 파일, 단계 `verify` |
| `locales/help/ko.md`·`en.md` | "파일 주고받기 (SFTP)"에 5번(취소)과 소제목 "이어서 전송" |
| `docs/scenarios.md`·`scenarios.en.md` | 8-5a 이어서 전송 |
| `docs/decisions.md` D176, `CHANGELOG.md` 미배포 "새 기능" 2줄, `CLAUDE.md` 계획서 인덱스 | — |

---

## E. 검증 (원본 PC 에서 한 것)

- 작업 폴더 = git 1.2.0 + 2026-12-02-1·2·3·4 적용 상태.
- `go build`·`go vet`(windows·linux) 오류 없음. `go test ./...` 20개 패키지 통과, `internal/sftpfs` 는 3번·5번 반복도 통과. `-race` 는 이 PC 에 gcc 가 없어 돌리지 못했다 — git 쪽에서 `go test -race` 로 확인한다(전송 큐 취소·복사 작업에 고루틴이 있다).
- `npx tsc --noEmit` 오류 없음, vitest 71개 파일 539개.
- `wails build -o dariterm-resume.exe` 성공(쓰고 있던 `dariterm.exe` 는 건드리지 않음).
- 서버에 보내는 명령 문장: 코드가 만든 문장을 실제 bash 로 실행해 공백·작은따옴표가 든 경로에서 SHA-256 이 맞게 나오는 것, 없는 파일이면 실패로 처리되는 것을 확인.
- **실제 서버**(Linux 5.14 el9, OpenSSH sftp-server, coreutils 8.32 `sha256sum`): §C.3 의 8가지를 64MB·150MB 더미로 두 번 — 모두 통과. 서버의 시험 폴더는 두 번 다 남지 않았다. 숫자(150MB):

  | 항목 | 값 |
  |---|---|
  | 40% 에서 끊김 → 남은 임시 파일 | 62,881,792 바이트 = 원본 앞 62,881,792 바이트와 sha256 같음 |
  | 이어 올리기 | 진행 시작 62,871,552(= 남은 크기 − 10,240), 13.4초, 서버 `sha256sum` 1번 |
  | 이어 올리기 + 다시 읽어 확인(서버 계산 불가 흉내) | 22.8초 |
  | 이어 받기 | 진행 시작 = 남은 크기 − 10,240, 서버 `sha256sum` 1번 |
  | 끝부분 망가짐 | 알림 1번, 진행 시작 32,768(처음부터) |
  | 앞부분 망가짐 | "이어서 전송한 파일의 checksum 이 원본과 다릅니다. 받은 파일을 지웠습니다" |

- **하지 못한 것**: 앱 화면에서 두 창이 실제로 뜨는 것(시험은 질문 창구를 흉내 냈다), Windows OpenSSH·SFTP 전용 계정처럼 `sha256sum` 이 정말 없는 서버(6 은 명령 실패를 흉내). §F 로 확인한다.
- 패치 자체 시험: 2026-12-02-4 까지 적용한 사본에 이 계획서만 넣고 §C.1 실행 → 원본 PC 와 47개 파일 같음(줄바꿈 제외), 그 사본에서 `go test ./internal/sftpfs/ ./internal/app/ ./internal/i18n/` 통과.

## F. 적용 뒤 수동 확인

수백 MB 짜리 파일로 한다(끊을 시간이 있게). 끊는 방법: Wi-Fi 끄기·랜선 뽑기, 또는 서버에서 `pkill -u <계정> sshd`.

| # | 조작 | 기대 |
|---|---|---|
| 1 | 파일 패널 [올리기]로 큰 파일을 올리다 **연결을 끊는다** → 다시 연결해 서버 폴더를 본다 | 대상 이름의 파일은 없고(덮어쓰기였으면 전 내용 그대로) `이름.dtpart-xxxxxxxx` 가 받은 만큼의 크기로 남아 있다 |
| 2 | 같은 파일을 같은 폴더에 다시 올린다 | "이어서 전송" 창: 파일 이름, "보내는 쪽 … · 받는 쪽 …" 크기. [이어서 전송] → 전송 목록의 %가 남은 데서부터 시작 → 끝에 잠깐 "확인 중" → 완료. 서버에서 `sha256sum` 한 값이 이 PC 의 값과 같다. `.dtpart-` 가 남지 않는다 |
| 3 | 1 을 다시 만든 뒤 2 에서 [지우고 새로 전송] | 0% 부터 다시. 완료 뒤 파일이 같다 |
| 4 | 1 을 다시 만든 뒤 2 의 창을 Esc 로 닫는다 | 그 전송이 오류("이어서 전송할지 정하지 않아 멈췄습니다…")로 끝나고 `.dtpart-` 는 그대로. 다시 올리면 또 묻는다 |
| 5 | 올리는 도중 전송 목록의 **[취소]** | "취소됨". 서버에 `.dtpart-` 가 남지 않는다. 여러 파일을 올리던 중이면 남은 파일도 올라가지 않는다 |
| 6 | 1 을 만든 뒤 서버에서 임시 파일의 **앞부분**을 망가뜨린다(`printf 'XXXX' \| dd of=이름.dtpart-… bs=1 seek=1000 conv=notrunc`) → 다시 올려 [이어서 전송] | 끝난 뒤 checksum 이 달라 실패(오류 문구에 "checksum"), `.dtpart-` 삭제. 원래 있던 대상 파일은 그대로 |
| 7 | 6 과 같되 **끝부분**을 망가뜨린다(`seek` 을 파일 크기 − 100 으로) | 알림 "남아 있던 파일의 끝부분이 원본과 달라 처음부터 다시 전송합니다" 뒤 0% 부터 |
| 8 | `sha256sum` 을 쓸 수 없는 서버(SFTP 전용 계정, Windows OpenSSH 등)에서 1 → 2 | 이어 보낸 뒤 "이어서 전송한 파일 확인" 창(양쪽 크기 표시). [checksum 확인] → "확인 중"이 파일을 다시 읽는 동안 이어진 뒤 완료 / [확인하지 않음] → 바로 완료. 같은 연결에서 다른 파일을 이어 보내도 곧바로 이 창이 뜬다(명령을 다시 실행하지 않음) |
| 9 | 폴더(큰 파일 여러 개)를 올리다 끊고 다시 올린다 | 첫 창에 "남은 파일에도 같게 적용"이 보인다. 체크하고 답하면 나머지 파일은 묻지 않는다 |
| 10 | 받기(우클릭 > 다운로드)와 끌어 놓기 복사(이 PC 패널 ↔ 서버 패널)로 1~2 를 반복 | 같은 동작. 받기는 이 PC 폴더에 `.dtpart-` 가 남는다 |
| 11 | 서버 → 서버 복사를 끊는다 | 전과 같다(잇지 않음, 이 PC 임시 사본 삭제) |
| 12 | 1 MB 보다 작은 파일을 올리다 끊고 다시 올린다 | 묻지 않고 처음부터 |

---

## G. 부록 — 패치 전문

`<!-- FILE: 경로 -->` 다음의 `~~~~~~~~` 사이가 패치 전부다(저장소 최상위 기준). §C.1 로 꺼낸다.

<!-- FILE: sftp-resume.patch -->
~~~~~~~~diff
diff --git a/cli-manager-cr/CHANGELOG.md b/cli-manager-cr/CHANGELOG.md
index 1cf3fc6..6b2d9b1 100644
--- a/cli-manager-cr/CHANGELOG.md
+++ b/cli-manager-cr/CHANGELOG.md
@@ -8,6 +8,8 @@
 ## 미배포 (2026-12-02 작업분, 버전 미정)
 
 ### 새 기능
+- **끊긴 파일 전송을 이어서 보낸다**: 올리기·받기·끌어 놓기 복사가 연결 끊김으로 중단되면 임시 파일을 남기고, 같은 파일을 같은 곳에 다시 보내면 "이어서 전송 / 지우고 새로 전송"을 묻는다. 이어 보낼 때는 남은 파일의 끝부분이 원본과 같은지 먼저 확인하고, 끝나면 checksum 으로 원본과 같은지 확인한다(다르면 실패 처리하고 받은 파일을 지움). 서버에서 checksum 을 계산할 수 없으면 확인할지 묻는다. 남은 파일이 1MB 이하이면 묻지 않고 처음부터 보낸다. 서버 → 서버 복사는 잇지 않는다. (D176)
+- **전송 목록에 [취소] 버튼**: 파일 패널의 올리기·받기를 도중에 멈출 수 있다. 취소하면 쓰던 임시 파일을 지우고, 함께 시작한 남은 파일도 보내지 않는다. (D176)
 - **DariTerm 은 한 번에 하나만 실행된다**: 이미 떠 있을 때 다시 실행하면 떠 있던 창이 앞으로 온다. 두 개가 함께 떠서 서버 목록·보관함의 변경이 서로 지워지던 문제를 막는다(이 버전부터 — 1.2.0 이하와 함께 띄우는 경우는 막지 못한다). (D174, KI-014)
 - **서버 편집 > 로그인에서 고른 키 파일 이름이 보인다**: [키 파일 선택]으로 고른 파일이 "저장된 키 파일: id_ed25519" 처럼 버튼 옆에 남아, 다시 열어도 어떤 키를 골랐는지 알 수 있다. 가져오기로 넣은 키도 파일 이름이 남는다. 이 기능 전에 저장한 서버는 `.ssh` 폴더에서 같은 키가 든 파일을 찾아 이름을 보여 주고, 저장하면 기억한다. "저장된 계정 사용"으로 키 계정을 골라도 그 계정의 파일 이름이 보인다. 이름을 모를 때는 기록하는 방법을 안내한다. (D168·D169·D170)
 
diff --git a/cli-manager-cr/CLAUDE.md b/cli-manager-cr/CLAUDE.md
index cf8520d..6d535a4 100644
--- a/cli-manager-cr/CLAUDE.md
+++ b/cli-manager-cr/CLAUDE.md
@@ -49,7 +49,7 @@
 | [CHANGELOG.md](./CHANGELOG.md) | 버전 이력 (배포할 때마다 한 절) |
 | [.claude/skills/dariterm-release/SKILL.md](./.claude/skills/dariterm-release/SKILL.md) | **배포 절차 skill** (`dariterm-release`): 검증 → 성격별 커밋 → 버전 올림·MSIX·설치 파일 → 배포 문서·스토어 문구·설명서·도움말 → push → 릴리스 저장소 게시(Chrome)·확인 → Partner Center 제출 안내 (1.2.0 배포에서 검증, D161·D166) |
 | [docs/releases/](./docs/releases/1.2.0.md) | 버전별 배포 안내(배포 파일·SHA256·설치·업그레이드·배포 전 확인). 최신 [1.2.0](./docs/releases/1.2.0.md) (D161, 2026-11-28, MSIX + 설치 파일, 같은 날 SSH 키 D162·시리얼 HEX D163·XMODEM D164 를 넣어 다시 만듦 D166, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.1.0](./docs/releases/1.1.0.md) (D123-1, 2026-11-25 에 11-25 변경을 합쳐 다시 만듦 D133, MSIX 만, 2026-11-25 스토어 제출·인증 끝남), 이전 [1.0.0](./docs/releases/1.0.0.md) (D106-1) |
-| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014). [2026-12-02-4](./docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md): **클립보드를 다른 프로그램이 잠깐 잡고 있으면 최대 0.5초 기다렸다 연다** — 복사 직후 붙여넣기가 가끔 비던 것·클립보드 시험이 흔들리던 것(D175, KI-013) |
+| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173). [2026-12-02-3](./docs/import-plans/2026-12-02-3-single-instance.md): **같은 데이터 폴더로는 DariTerm 을 하나만 실행**, 다시 실행하면 떠 있던 창을 앞으로(D174, KI-014). [2026-12-02-4](./docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md): **클립보드를 다른 프로그램이 잠깐 잡고 있으면 최대 0.5초 기다렸다 연다** — 복사 직후 붙여넣기가 가끔 비던 것·클립보드 시험이 흔들리던 것(D175, KI-013). [2026-12-02-5](./docs/import-plans/2026-12-02-5-sftp-resume.md): **끊긴 파일 전송을 이어 보내기**(같은 파일을 다시 보내면 묻는다 → 끝 10K 확인 → 끝나면 checksum, 서버에서 못 구하면 묻는다) + 전송 목록 [취소] 버튼(D176) |
 | [docs/host-settings/](./docs/host-settings/README.md) | 빌드 PC 에 설치한 도구(NSIS 등), 라이선스 서명 비밀키 위치, 점검·설치 스크립트 |
 | [.claude/known-issues.md](./.claude/known-issues.md) | 알려진 지뢰 |
 
diff --git a/cli-manager-cr/docs/decisions.md b/cli-manager-cr/docs/decisions.md
index 02fbf3e..fab6879 100644
--- a/cli-manager-cr/docs/decisions.md
+++ b/cli-manager-cr/docs/decisions.md
@@ -204,3 +204,4 @@
 | D173 | 2026-12-02 | **접속 중 안내를 한 줄씩 줄바꿈으로 끝내고, 물은 비밀번호 저장 안내를 셸 출력보다 먼저 낸다**: D172 의 안내 "이 서버는 SSH 키 계정 "samsung-key"을(를) 씁니다. … 다음부" 가 앞뒤로 잘려 보였다(사용자 보고). 원인: 접속 중 안내(Dialer 의 notify)는 받은 글자를 그대로 터미널에 썼고(`pSession.writeOutput`), 비밀번호 저장 안내는 셸을 연 **뒤**에 나왔다. 접속이 끝나면 세션이 "접속 중" 줄을 지우려고 `\r\x1b[2K` 를 쓰는데(session.go, session.md §3), 줄바꿈 없는 긴 안내는 두 줄로 꺾인 상태라 마지막 줄이 지워졌다. 경유 서버·프록시·에이전트 전달 안내도 같은 경로였다. 고침: `session.DialNotice` — 줄바꿈으로 끝나지 않는 안내는 `● ` + 정보 색 + CRLF 로 감싼다(포트 포워딩처럼 이미 꾸민 글은 그대로), Dialer 에 이 함수를 거쳐 넘긴다. `afterSshLogin` 은 셸을 열기 전으로 옮겼다. 시험 1개 | 안내마다 호출하는 쪽에서 감싸는 안은 고르지 않았다(sshconn 의 여러 곳·앞으로 더할 안내 모두 같은 실수를 할 수 있다). 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
 | D174 | 2026-12-02 | **같은 데이터 폴더로는 DariTerm 을 하나만 실행한다(KI-014)**: 앱마다 store.json·vault.json 을 시작할 때 읽어 메모리에 두고 저장할 때 통째로 써서, 같은 폴더로 둘이 뜨면 나중에 쓴 쪽이 다른 쪽 저장을 지웠다(2026-12-02 스토어판 1.2.0 + 새 빌드 → MSD02 계정 연결 사라짐). 사용자 지시 "하나만 뜨도록 수정해줘". Wails v2.17.1 의 `SingleInstanceLock` 을 쓰되, Wails 는 `wails.Run` 안에서(= `app.NewService` 가 데이터를 연 뒤) 검사하므로 `main` 에서 **데이터를 열기 전에** 같은 잠금을 미리 본다(`instance_windows.go` `handOffToRunning`: Wails 와 같은 이름의 뮤텍스를 `OpenMutex` 로 보기만 하고, 있으면 Wails 의 메시지 창 — 메시지 전용 창이라 `FindWindowEx(HWND_MESSAGE)` — 에 같은 모양의 `WM_COPYDATA` 를 보내고 끝남 — 보내기 전에 `AllowSetForegroundWindow(첫 앱 pid)` 로 맨 앞으로 가져올 권한을 넘긴다. 넘기지 않으면 Windows 가 막아 작업 표시줄 아이콘만 깜빡였다(사용자 보고, 시험으로 재현·확인). 첫 앱은 `OnSecondInstanceLaunch` 에서 창을 앞으로(되살리기·보이기·잠깐 항상 위). 잠금 id = `dariterm-` + SHA-256(소문자·정리한 데이터 폴더 경로) 앞 8바이트 — 스토어판·설치판·개발 빌드가 같은 폴더면 하나, `DARITERM_DATA` 로 따로 주면 따로. Windows 밖은 Wails 의 잠금에 맡긴다(데이터를 연 뒤 검사하지만 저장 전에 끝남). 실제 확인: 임시 데이터 폴더로 두 번 실행 → 두 번째가 0.08초에 종료 코드 0, 첫 앱 유지. 다른 창으로 덮은 뒤 두 번째 실행 → 맨 앞 창이 첫 앱(권한 넘기기 전에는 아님) | 여러 프로세스를 허용하며 저장 직전에 다시 읽어 항목 단위로 합치는 안은 고르지 않았다 — store·vault·창 배치·git 동기화·백업을 모두 프로세스 사이에서 맞춰야 하는 큰 작업이고(사용자 질문 "여러 프로세스로 띄우려면 많이 수정해야 하나?"에 며칠 규모로 답함), 탭·창 나누기로 충분하다. 1.2.0 이하가 함께 떠 있는 경우는 막지 못한다(그 버전에 잠금이 없음) — 저장 전 외부 변경 확인은 이번 범위 밖. 계획서 docs/import-plans/2026-12-02-3-single-instance.md |
 | D175 | 2026-12-02 | **클립보드를 열 때 다른 프로그램이 잡고 있으면 잠깐 기다렸다 다시 연다(KI-013)**: 사용자 요청 "KI-013 도 테스트 해서 수정해줘". 재현: `go test -count=100 ./internal/clipboard/` 에서 `TestClipboardInfoIsFastForText` 가 6번 `empty` 로 실패(패키지 하나만 돌려도). 진단: 쓰기 직후 KakaoTalk(클립보드 기록을 읽는 프로그램)이 클립보드를 열어, 다시 열기가 300번 중 186번 막혔다(보통 0.5ms, 가장 길게 19ms, `OpenClipboard` 오류 "Access is denied"). `openClip` 은 쉬지 않고 10번만 다시 시도해 몇 µs 만에 포기했고, `GetInfo` 는 읽기 오류를 "비어 있음"으로 판정했다 — 시험만이 아니라 앱의 붙여넣기(clip.info·clip.read)도 복사 직후에 같은 이유로 빈 결과가 날 수 있었다. 고침(`internal/clipboard/clipboard_windows.go`): 5ms 간격으로 최대 0.5초 다시 시도(`g_cdurOpenRetry`·`g_cdurOpenTimeout`), 열린 클립보드는 연 스레드에 묶이므로 닫을 때까지 `runtime.LockOSThread`. 시험 2개(다른 스레드가 자기 창으로 60ms 잡아도 기다려 읽음, 0.8초 잡으면 약 0.5초에 오류) — 고치기 전 코드에서는 둘 다 실패. 고친 뒤 100번 반복·다른 프로세스가 클립보드를 계속 읽는 동안 40번 반복·`go test ./...` 3번 모두 통과 | 시험만 따로 돌리기(`-p 1`)·시험 쪽 재시도는 고르지 않았다 — 원인이 다른 프로그램이라 `-p 1` 로도 실패했고, 앱의 붙여넣기도 같은 경로를 쓴다. 기다리는 시간은 못 열 때만 생기고 최대 0.5초(붙여넣기가 멈춘 듯 보이지 않을 만큼, 잰 최댓값 19ms 의 25배). 계획서 docs/import-plans/2026-12-02-4-ki013-clipboard-open-retry.md |
+| D176 | 2026-12-02 | **끊긴 파일 전송을 이어 보낸다 + 전송 목록에 [취소]**: 사용자 질문 "현재는 파일을 올리다 중단되면 삭제하고 있다. resume 하게 하려면?" 에 방법을 답한 뒤 사용자가 정함 — ① 사용자가 취소하면 삭제(끊김·오류면 남김) ② "다시 시도" 버튼 없음 ③ 이어 보낼 파일이 있으면 창으로 묻는다(이어서 전송 / 지우고 새로 전송) ④ 1MB 보다 크면 끝 10K 를 버리고 다시 쓰되 그 10K 가 원본과 같은지 확인 ⑤ 이어 보냈으면 끝에 checksum 확인 — 서버에서 `sha256sum` 을 실행(A), 안 되면 모달(양쪽 크기 표시)로 묻고 확인하면 다시 읽어 계산(B), 확인하지 않으면 확인 없이 완료 ⑥ checksum·크기가 다르면 실패 + 삭제 ⑦ 여러 파일은 "남은 파일에도 같게 적용", 모달 중 끊김·앱 닫힘은 남김, A 가 안 된 연결은 다시 시도 안 함 ⑧ [올리기] 경로("전송" 상자)에 취소 추가. 구현: `internal/sftpfs/resume.go` `resumeCopy`(업로드·다운로드·끌어 놓기 복사가 공통으로 씀) — 임시 이름의 8자리를 무작위 대신 SHA-256(원본 파일시스템 키·경로·크기·수정 시각) 앞 4바이트로(`resumePartPath`), `Backend` 에 `OpenReadAt`·`OpenWriteAt`, 서버 checksum 은 `remoteHash`(같은 SSH 연결의 exec 채널, `sshconn.Conn.Output`), 질문은 기존 `ui.request` 에 kind `resume`·`verify`(전송 중 그 파일 차례에 묻는다), 전송 큐 취소 `CancelTransfer`(`sftp.cancelTransfer`), 전송 정보에 `phase`(verify). 끝 10K 확인이 뜻이 있는 근거: SFTP 클라이언트를 동시 쓰기 옵션 없이 만들어(`sshconn/sftp.go`) pkg/sftp v1.13.13 이 조각마다 응답을 받고 다음을 보내므로 임시 파일 중간에 빈 곳이 생기지 않는다. Go 시험 21개(`resume_test.go` — 끊김 뒤 잇기·새로 보내기·답 없음·끝 다름·checksum 다름·서버 계산 없음 → 묻기·1MB 이하·원본 바뀜·취소 삭제·실제 SFTP 파이프 올리기/받기·큐 취소·복사 작업 올리기/받기), 화면 시험 6개(`Resume.test.tsx`), 문구 19개 × 10개 언어 | 답이 없던 항목은 권장안으로 정함: 끝 10K 가 다르면 알리고 처음부터, 1MB 이하는 묻지 않고 처음부터, 받기·끌어 놓기 복사도 같은 규칙. 처음 제안한 "시작 전에 검사해 한 번에 묻기(2단계 호출)" 대신 전송 중에 묻는다 — 폴더는 시작 전에 서버의 임시 파일을 모두 찾아야 하고(파일마다 조회), checksum 질문은 어차피 전송 중에 물어야 해 같은 장치를 썼다. 서버 → 서버 복사는 잇지 않는다(이 PC 의 임시 사본을 끝나면 지우는 구조). 편집 뒤 다시 올리기·붙여넣기용 `dt-` 올리기도 잇지 않는다(이름이 매번 다름). 남는 것: 원본이 바뀐 뒤 버려진 예전 임시 파일은 자동으로 치우지 않는다(파일 목록에 보이므로 직접 지운다), B 확인 중에는 진행률 없이 "확인 중"만 보인다, 앱 화면에서 두 창이 실제로 뜨는 것은 계획서 §F. 실제 서버 확인(2026-12-02, Linux 5.14 el9·coreutils 8.32, 64MB·150MB 더미, 실서버 시험 `realserver_test.go` 8가지 — SSH 연결을 실제로 끊음): 남은 임시 파일이 원본 앞부분과 같음(빈 곳 없음), 이어 올리기 진행 시작 = 남은 크기 − 10240, 서버 `sha256sum` 1번, 앞부분 망가짐 → checksum 실패·삭제·기존 대상 그대로, 끝부분 망가짐 → 알리고 처음부터, 새로 전송, 답 없음 → 남김, 서버 계산 불가 → 묻고 다시 읽어 확인, 전송 목록 취소 → 서버에 아무것도 안 남음, 이어 받기 모두 통과. 계획서 docs/import-plans/2026-12-02-5-sftp-resume.md |
diff --git a/cli-manager-cr/docs/scenarios.en.md b/cli-manager-cr/docs/scenarios.en.md
index 9fcb0b5..1d1499a 100644
--- a/cli-manager-cr/docs/scenarios.en.md
+++ b/cli-manager-cr/docs/scenarios.en.md
@@ -140,6 +140,7 @@
 | 8-3 | File context menu | — | Open/Preview · Download (local: copy to another folder) · Edit with an app on this PC (auto-upload on save) · Type path into terminal · cd · Copy path · Rename · Change permissions (not on local Windows) · Delete (permanent-delete confirmation). |
 | 8-4 | Preview | Double-click a file | Text and images up to 512 KB. Otherwise "Preview is not available for this file". |
 | 8-5 | Upload | Drag files from Explorer onto the SFTP list | "Drop here to upload to …" → progress in the transfer list. While writing, DariTerm writes to `name.dtpart-xxxxxxxx` in the same folder and renames it when done — if the transfer drops or is cancelled, an existing file with the same name keeps its old content and permissions. A `.dtpart-` file left behind by a network drop must be deleted by hand (downloads, copies and edit-and-save work the same way). |
+| 8-5a | Resume a transfer | Upload a large file (several MB or more), cut the network → reconnect → upload the same file to the same folder again | When cut, `name.dtpart-xxxxxxxx` is kept. Uploading again shows the "Resume transfer" dialog (with both sizes) → [Resume] continues from where it stopped, [Delete and start over] sends everything again. When done, the checksum is verified ("Verifying" in the transfer list); if the server cannot calculate it, you are asked whether to verify. [Cancel] in the transfer list also deletes the temporary file. |
 | 8-6 | Server → server copy | Drag from one tab's SFTP list to another server's tab (terminal or list) | Asks before overwriting the same names. Copies through a temp folder on this PC (Settings > File transfer) and deletes the temp files afterwards. The **copy list** at the bottom shows phase, progress, [Cancel], [Clear finished]. A folder cannot be copied into itself. |
 | 8-7 | Clean up old uploads | Settings > File transfer | Deletes uploads starting with `dt-` after N days (default 7, 0 = off). |
 
diff --git a/cli-manager-cr/docs/scenarios.md b/cli-manager-cr/docs/scenarios.md
index b709e6d..c74d55b 100644
--- a/cli-manager-cr/docs/scenarios.md
+++ b/cli-manager-cr/docs/scenarios.md
@@ -141,6 +141,7 @@
 | 8-3 | 파일 우클릭 | — | 열기/미리보기 · 다운로드(로컬: 다른 폴더로 복사) · 이 PC 앱으로 편집(저장하면 자동 업로드) · 경로를 터미널에 입력 · cd · 경로 복사 · 이름 바꾸기 · 권한 바꾸기(Windows 로컬 제외) · 삭제(영구 삭제 확인). |
 | 8-4 | 미리보기 | 파일 더블클릭 | 텍스트·이미지(512KB 이하) 미리보기. 그 외 "미리보기를 지원하지 않는 파일입니다". |
 | 8-5 | 올리기 | 탐색기 파일을 SFTP 목록에 끌어 놓기 | "여기에 놓으면 … 로 업로드" → 전송 목록에 진행 표시. 쓰는 동안은 같은 폴더의 `이름.dtpart-xxxxxxxx` 에 쓰고 끝나면 원래 이름으로 바꾼다 — 중간에 끊기거나 취소해도 같은 이름의 기존 파일은 전 내용 그대로, 권한도 유지. 네트워크가 끊겨 못 지운 `.dtpart-` 파일은 직접 지운다(다운로드·복사·편집 저장도 같음). |
+| 8-5a | 이어서 전송 | 큰 파일(수 MB 이상)을 올리다 네트워크를 끊음 → 다시 연결 → 같은 파일을 같은 폴더에 다시 올림 | 끊기면 `이름.dtpart-xxxxxxxx` 가 남는다. 다시 올리면 "이어서 전송" 창(양쪽 크기 표시) → [이어서 전송]이면 남은 데서부터, [지우고 새로 전송]이면 처음부터. 끝나면 checksum 을 확인하고(전송 목록에 "확인 중"), 서버에서 계산할 수 없으면 확인할지 묻는다. 전송 목록의 [취소]를 누르면 임시 파일까지 지워진다. |
 | 8-6 | 서버 → 서버 복사 | 한 탭의 SFTP 목록에서 끌어 다른 탭(서버)의 터미널이나 목록에 놓기 | 같은 이름이 있으면 덮어쓰기 확인. 이 PC 임시 폴더를 거쳐 복사(설정 > 파일 전송), 끝나면 임시 파일 삭제. 창 맨 아래 **복사 목록**에 단계·진행률·[취소]·[끝난 항목 지우기]. 폴더를 자기 안으로는 복사 못 함. |
 | 8-7 | 오래된 업로드 정리 | 설정 > 파일 전송 | `dt-` 로 시작하는 업로드를 n일(기본 7, 0=끔) 뒤 삭제. |
 
diff --git a/cli-manager-cr/frontend/src/ipc/fakeSftp.ts b/cli-manager-cr/frontend/src/ipc/fakeSftp.ts
index ab94abf..f42bb0c 100644
--- a/cli-manager-cr/frontend/src/ipc/fakeSftp.ts
+++ b/cli-manager-cr/frontend/src/ipc/fakeSftp.ts
@@ -160,6 +160,8 @@ export function createFakeSftp(deps: FakeSftpDeps): Record<string, (args: unknow
       }
       return out;
     },
+    // 가짜 전송은 곧바로 끝나므로 취소할 것이 없다.
+    'sftp.cancelTransfer': () => undefined,
     // 로컬 파일 선택 대화상자는 가짜에서 항상 취소(빈 배열).
     'sftp.uploadPick': ([id]) => {
       sshSession(id);
diff --git a/cli-manager-cr/frontend/src/screens/CopyJobs.tsx b/cli-manager-cr/frontend/src/screens/CopyJobs.tsx
index cf9776f..851b038 100644
--- a/cli-manager-cr/frontend/src/screens/CopyJobs.tsx
+++ b/cli-manager-cr/frontend/src/screens/CopyJobs.tsx
@@ -10,6 +10,7 @@ const PHASE: Record<CopyJob['phase'], MsgId> = {
   download: 'cj.download',
   upload: 'cj.upload',
   copy: 'cj.copy',
+  verify: 'cj.verify',
 };
 
 export function CopyJobs() {
diff --git a/cli-manager-cr/frontend/src/screens/RequestDialogs.tsx b/cli-manager-cr/frontend/src/screens/RequestDialogs.tsx
index e12ebfe..adc4875 100644
--- a/cli-manager-cr/frontend/src/screens/RequestDialogs.tsx
+++ b/cli-manager-cr/frontend/src/screens/RequestDialogs.tsx
@@ -1,12 +1,13 @@
 // 인증·확인 요청 대화상자. 근거: spec/ui/dialogs.md §4.1~§4.3. 닫기(X·Esc·바깥)는 취소로 본다.
 import { useState, type FormEvent } from 'react';
-import { KeyRound, ShieldAlert, ShieldQuestion, User } from 'lucide-react';
+import { FileCheck2, History, KeyRound, ShieldAlert, ShieldQuestion, User } from 'lucide-react';
 import { useRequests, type UiRequest } from '../state/requests';
 import { useApp } from '../state/app';
 import { Modal } from '../ui/Modal';
 import { Field } from '../ui/Controls';
 import { Rich } from '../i18n/Rich';
 import { t } from '../i18n';
+import { formatBytes } from '../lib/sftpPath';
 
 type Answer = (v: unknown) => void;
 
@@ -24,6 +25,8 @@ function RequestView({ req, onAnswer, onCancel }: { req: UiRequest; onAnswer: An
     case 'hostkey': return <HostKeyView req={req} onAnswer={onAnswer} onCancel={onCancel} />;
     case 'password': return <PasswordView req={req} onAnswer={onAnswer} onCancel={onCancel} />;
     case 'keyboard': return <KeyboardView req={req} onAnswer={onAnswer} onCancel={onCancel} />;
+    case 'resume':
+    case 'verify': return <ResumeView req={req} onAnswer={onAnswer} onCancel={onCancel} />;
     default: return <SingleView req={req} onAnswer={onAnswer} onCancel={onCancel} />;
   }
 }
@@ -80,6 +83,44 @@ function PasswordView({ req, onAnswer, onCancel }: { req: Extract<UiRequest, { k
   );
 }
 
+/** 크기 표시: "3.0 MB (3,145,728 B)". */
+function sizeText(n: number): string {
+  return `${formatBytes(n)} (${n.toLocaleString('en-US')} B)`;
+}
+
+/**
+ * 이어 보내기 질문(D176, spec/ui/dialogs.md §4.4).
+ * resume: 남은 파일을 이을지([이어서 전송]) 지우고 새로 보낼지. verify: 서버가 checksum 을 못 구할 때 다시 읽어 확인할지.
+ * 답은 {choice, all}. 닫기(X·Esc·바깥)는 답 없음(null) — 그 파일을 멈추고 남은 파일을 그대로 둔다.
+ */
+function ResumeView({ req, onAnswer, onCancel }: { req: Extract<UiRequest, { kind: 'resume' | 'verify' }>; onAnswer: Answer; onCancel: () => void }) {
+  const [all, setAll] = useState(false);
+  const isResume = req.kind === 'resume';
+  const reply = (choice: string) => onAnswer({ choice, all: req.multi && all });
+  return (
+    <Modal title={t(isResume ? 'resume.title' : 'verify.title')} icon={isResume ? History : FileCheck2} size="sm" onClose={onCancel}
+      foot={
+        <>
+          <button className="btn" onClick={() => reply(isResume ? 'fresh' : 'skip')}>{t(isResume ? 'resume.fresh' : 'verify.no')}</button>
+          <button className="btn primary" autoFocus onClick={() => reply(isResume ? 'resume' : 'verify')}>{t(isResume ? 'resume.continue' : 'verify.yes')}</button>
+        </>
+      }>
+      <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
+        <div className="faint">[{req.sessionTitle}]</div>
+        <div className="selectable" style={{ lineHeight: 1.7 }}>{t(isResume ? 'resume.body' : 'verify.body', { name: req.name })}</div>
+        <div className="detail-box" data-testid="resume-sizes">{t('resume.sizes', { src: sizeText(req.srcSize), dst: sizeText(req.dstSize) })}</div>
+        <div style={{ lineHeight: 1.7 }}>{t(isResume ? 'resume.ask' : 'verify.detail')}</div>
+        {req.multi && (
+          <label style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
+            <input type="checkbox" checked={all} onChange={(e) => setAll(e.target.checked)} />
+            {t('resume.all')}
+          </label>
+        )}
+      </div>
+    </Modal>
+  );
+}
+
 function KeyboardView({ req, onAnswer, onCancel }: { req: Extract<UiRequest, { kind: 'keyboard' }>; onAnswer: Answer; onCancel: () => void }) {
   const [vals, setVals] = useState<string[]>(req.prompts.map(() => ''));
   const submit = (e: FormEvent) => {
diff --git a/cli-manager-cr/frontend/src/screens/Resume.test.tsx b/cli-manager-cr/frontend/src/screens/Resume.test.tsx
new file mode 100644
index 0000000..74e8b16
--- /dev/null
+++ b/cli-manager-cr/frontend/src/screens/Resume.test.tsx
@@ -0,0 +1,112 @@
+// 이어 보내기 질문 창과 전송 목록의 취소 버튼(D176, spec/ui/dialogs.md §4.4, spec/ui/sftp-snippets.md §2.6).
+import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
+import { cleanup, fireEvent, render, screen } from '@testing-library/react';
+import { setBackend, getBackend } from '../ipc/backend';
+import { createFakeBackend } from '../ipc/fakeBackend';
+import { useRequests, type UiRequest } from '../state/requests';
+import { useWorkspace } from '../state/workspace';
+import { useUi } from '../state/ui';
+import { useApp } from '../state/app';
+import { useTransfers, type TransferInfo } from '../state/transfers';
+import { RequestDialogs } from './RequestDialogs';
+import { SftpPanel } from './SftpPanel';
+import type { SessionInfo } from '../ipc/types';
+
+const wait = (ms: number) => new Promise((r) => setTimeout(r, ms));
+
+function ask(kind: 'resume' | 'verify', multi: boolean): UiRequest {
+  return { requestId: 'r1', kind, sessionTitle: 'web-1', name: 'backup.tar.gz', srcSize: 3145728, dstSize: 2097152, multi };
+}
+
+let reply: ReturnType<typeof vi.fn>;
+
+beforeEach(() => {
+  const b = createFakeBackend();
+  reply = vi.fn();
+  b.reply = reply as unknown as typeof b.reply;
+  setBackend(b);
+  useRequests.setState({ queue: [] });
+});
+
+afterEach(() => {
+  cleanup();
+  vi.restoreAllMocks();
+});
+
+describe('이어 보내기 질문 창', () => {
+  it('resume: 파일 이름·양쪽 크기를 보이고 [이어서 전송]은 resume 으로 답한다', () => {
+    useRequests.getState().push(ask('resume', false));
+    render(<RequestDialogs />);
+    expect(screen.getByText('전송하다 중단된 파일이 남아 있습니다: backup.tar.gz')).toBeTruthy();
+    expect(screen.getByTestId('resume-sizes').textContent).toBe('보내는 쪽 3.0 MB (3,145,728 B) · 받는 쪽 2.0 MB (2,097,152 B)');
+    expect(screen.queryByText('남은 파일에도 같게 적용')).toBeNull();
+    fireEvent.click(screen.getByRole('button', { name: '이어서 전송' }));
+    expect(reply).toHaveBeenCalledWith('r1', { choice: 'resume', all: false });
+    expect(useRequests.getState().queue.length).toBe(0);
+  });
+
+  it('resume: 여러 파일이면 "남은 파일에도 같게 적용"을 보이고, 체크한 채 [지우고 새로 전송]은 fresh + all', () => {
+    useRequests.getState().push(ask('resume', true));
+    render(<RequestDialogs />);
+    fireEvent.click(screen.getByLabelText('남은 파일에도 같게 적용'));
+    fireEvent.click(screen.getByRole('button', { name: '지우고 새로 전송' }));
+    expect(reply).toHaveBeenCalledWith('r1', { choice: 'fresh', all: true });
+  });
+
+  it('verify: [checksum 확인]은 verify, [확인하지 않음]은 skip 으로 답한다', () => {
+    useRequests.getState().push(ask('verify', false));
+    const view = render(<RequestDialogs />);
+    expect(screen.getByText('이어서 전송을 마쳤습니다: backup.tar.gz')).toBeTruthy();
+    expect(screen.getByTestId('resume-sizes').textContent).toContain('3,145,728 B');
+    fireEvent.click(screen.getByRole('button', { name: 'checksum 확인' }));
+    expect(reply).toHaveBeenLastCalledWith('r1', { choice: 'verify', all: false });
+    view.unmount();
+
+    useRequests.getState().push(ask('verify', false));
+    render(<RequestDialogs />);
+    fireEvent.click(screen.getByRole('button', { name: '확인하지 않음' }));
+    expect(reply).toHaveBeenLastCalledWith('r1', { choice: 'skip', all: false });
+  });
+
+  it('닫기(Esc)는 답 없음(null)이다 — 남은 파일을 그대로 둔다', () => {
+    useRequests.getState().push(ask('resume', false));
+    render(<RequestDialogs />);
+    fireEvent.keyDown(document, { key: 'Escape' });
+    expect(reply).toHaveBeenCalledWith('r1', null);
+  });
+});
+
+describe('전송 목록의 취소 버튼', () => {
+  async function openPanel(items: Partial<TransferInfo>[]): Promise<SessionInfo> {
+    const b = getBackend();
+    const info = await b.invoke<SessionInfo>('session.open', [{ adhoc: { host: '10.0.0.5', protocol: 'ssh', username: 'demo' } }]);
+    await wait(50);
+    const connected: SessionInfo = { ...info, state: 'connected', connectedAt: Date.now(), canSftp: true };
+    useWorkspace.setState({ tabs: [], activeTabId: null, sessions: {}, writers: {} });
+    useUi.setState({ sftpOpen: [true, false], snippetsOpen: false, preview: null, dialogs: [], menu: null });
+    useApp.setState({ store: await b.invoke('store.get') });
+    useWorkspace.getState().openInNewTab(connected);
+    useTransfers.setState({
+      items: items.map((t, i) => ({ id: `t${i}`, sessionId: connected.id, name: `f${i}.bin`, direction: 'upload', bytes: 50, total: 100, state: 'running', remotePath: `/f${i}.bin`, ...t })),
+    });
+    return connected;
+  }
+
+  it('진행 중·대기 중인 전송에만 [취소]가 있고, 누르면 sftp.cancelTransfer 를 부른다', async () => {
+    await openPanel([{ state: 'running' }, { state: 'queued' }, { state: 'done' }, { state: 'canceled' }, { state: 'error', error: 'x' }]);
+    const invoke = vi.spyOn(getBackend(), 'invoke');
+    render(<SftpPanel />);
+    const buttons = screen.getAllByRole('button', { name: '취소' });
+    expect(buttons.length).toBe(2);
+    fireEvent.click(buttons[0]);
+    expect(invoke).toHaveBeenCalledWith('sftp.cancelTransfer', ['t0']);
+    expect(screen.getByText('취소됨')).toBeTruthy();
+  });
+
+  it('확인 단계(phase verify)에서는 % 대신 "확인 중"을 보인다', async () => {
+    await openPanel([{ state: 'running', phase: 'verify' }]);
+    render(<SftpPanel />);
+    expect(screen.getByText('확인 중')).toBeTruthy();
+    expect(screen.queryByText('50%')).toBeNull();
+  });
+});
diff --git a/cli-manager-cr/frontend/src/screens/SftpPanel.tsx b/cli-manager-cr/frontend/src/screens/SftpPanel.tsx
index 4890601..7d29449 100644
--- a/cli-manager-cr/frontend/src/screens/SftpPanel.tsx
+++ b/cli-manager-cr/frontend/src/screens/SftpPanel.tsx
@@ -1,14 +1,14 @@
 // SFTP 탭: 포커스 세션 대상, 상태 안내, 도구 막대, 목록, 끌어 놓기, 전송 목록.
 // 근거: spec/ui/sftp-snippets.md §2.1~§2.6, spec/protocols.md §3.
 import { useEffect, useMemo, useRef, useState, type DragEvent } from 'react';
-import { AlertCircle, ArrowDown, ArrowUp, ArrowUpFromLine, Check, CircleAlert, FolderPlus, FolderTree, House, RefreshCw, SquareTerminal, Upload, X } from 'lucide-react';
+import { AlertCircle, ArrowDown, ArrowUp, ArrowUpFromLine, Ban, Check, CircleAlert, FolderPlus, FolderTree, House, RefreshCw, SquareTerminal, Upload, X } from 'lucide-react';
 import { useWorkspace, type SessionEntry } from '../state/workspace';
 import { findPane } from '../lib/layout';
 import { formatBytes, transferPercent } from '../lib/sftpPath';
 import { DEFAULT_SORT, nextSort, sortEntries, type SortKey, type SortState } from '../lib/sftpSort';
 import { useCopyJobs } from '../state/copyJobs';
 import { lastDir, isFileDrag, startFileDrag, dropFiles } from './fileDrag';
-import { useTransfers, type TransferInfo } from '../state/transfers';
+import { isActiveTransfer, useTransfers, type TransferInfo } from '../state/transfers';
 import { SftpList } from './SftpList';
 import * as ops from './sftpOps';
 import type { Entry } from './sftpOps';
@@ -363,6 +363,8 @@ function TransferBox({ items }: { items: TransferInfo[] }) {
           const pct = transferPercent(t.bytes, t.total, t.state);
           const done = t.state === 'done';
           const error = t.state === 'error';
+          const canceled = t.state === 'canceled';
+          const active = isActiveTransfer(t);
           return (
             <div key={t.id} className="tr-row" title={error ? t.error : t.remotePath}>
               <div className="tr-line">
@@ -370,11 +372,17 @@ function TransferBox({ items }: { items: TransferInfo[] }) {
                 <span className="name">{t.name}</span>
                 {done && <Check size={13} color="var(--ok)" aria-label={tr('cj.doneAria')} />}
                 {error && <AlertCircle size={13} color="var(--danger)" aria-label={tr('common.error')} />}
-                {!done && !error && <span className="pct">{pct}%</span>}
+                {canceled && <span className="pct"><Ban size={12} aria-hidden /> {tr('cj.canceled')}</span>}
+                {active && <span className="pct">{t.phase === 'verify' ? tr('sftp.verifying') : `${pct}%`}</span>}
                 <span className="size">{formatBytes(t.total)}</span>
+                {active && (
+                  <button className="btn small-btn tr-cancel" title={tr('common.cancel')} onClick={() => ops.cancelTransfer(t.id)}>
+                    {tr('common.cancel')}
+                  </button>
+                )}
               </div>
               <div className={`tr-bar${done ? ' done' : error ? ' error' : ''}`}>
-                <div style={{ width: `${done ? 100 : error ? 100 : pct}%` }} />
+                <div style={{ width: `${done ? 100 : error ? 100 : canceled ? 0 : pct}%` }} />
               </div>
             </div>
           );
diff --git a/cli-manager-cr/frontend/src/screens/sftpOps.ts b/cli-manager-cr/frontend/src/screens/sftpOps.ts
index dd280ac..ae0857e 100644
--- a/cli-manager-cr/frontend/src/screens/sftpOps.ts
+++ b/cli-manager-cr/frontend/src/screens/sftpOps.ts
@@ -83,6 +83,11 @@ export async function uploadLocal(sid: string, dir: string, localPaths: string[]
   }
 }
 
+/** 전송 목록의 전송 하나를 취소한다(D176). 쓰던 임시 파일은 지워지고, 같이 시작한 남은 파일도 시작하지 않는다. */
+export function cancelTransfer(transferId: string): void {
+  void getBackend().invoke('sftp.cancelTransfer', [transferId]).catch(() => undefined);
+}
+
 /** 다운로드: 폴더 선택 대화상자(백엔드) 후 저장. 취소면 아무 토스트도 없다. */
 export async function downloadPaths(sid: string, paths: string[], local = false): Promise<void> {
   try {
diff --git a/cli-manager-cr/frontend/src/state/copyJobs.ts b/cli-manager-cr/frontend/src/state/copyJobs.ts
index a932f49..25899f2 100644
--- a/cli-manager-cr/frontend/src/state/copyJobs.ts
+++ b/cli-manager-cr/frontend/src/state/copyJobs.ts
@@ -18,7 +18,7 @@ export interface CopyJob {
   /** 서버 → 서버면 받기 + 올리기 합(원본 크기의 2배) */
   total: number;
   relay: boolean;
-  phase: 'scan' | 'download' | 'upload' | 'copy';
+  phase: 'scan' | 'download' | 'upload' | 'copy' | 'verify';
   state: 'queued' | 'running' | 'done' | 'error' | 'canceled';
   error?: string;
   startedAt: number;
diff --git a/cli-manager-cr/frontend/src/state/requests.ts b/cli-manager-cr/frontend/src/state/requests.ts
index 4d31b56..8ac7d84 100644
--- a/cli-manager-cr/frontend/src/state/requests.ts
+++ b/cli-manager-cr/frontend/src/state/requests.ts
@@ -8,7 +8,9 @@ export type UiRequest =
   | { requestId: string; kind: 'password'; sessionTitle: string; prompt: string; username: string; allowSave: boolean; failed?: boolean }
   | { requestId: string; kind: 'keyboard'; sessionTitle: string; name: string; instructions: string; prompts: { prompt: string; echo: boolean }[] }
   | { requestId: string; kind: 'passphrase'; sessionTitle: string }
-  | { requestId: string; kind: 'username'; sessionTitle: string };
+  | { requestId: string; kind: 'username'; sessionTitle: string }
+  /** 이어 보내기(D176): resume = 남은 파일을 이을지, verify = 서버가 checksum 을 못 구할 때 다시 읽어 확인할지. 크기는 바이트. */
+  | { requestId: string; kind: 'resume' | 'verify'; sessionTitle: string; name: string; srcSize: number; dstSize: number; multi: boolean };
 
 interface RequestState {
   queue: UiRequest[];
diff --git a/cli-manager-cr/frontend/src/state/transfers.ts b/cli-manager-cr/frontend/src/state/transfers.ts
index f693f93..8ac6c4b 100644
--- a/cli-manager-cr/frontend/src/state/transfers.ts
+++ b/cli-manager-cr/frontend/src/state/transfers.ts
@@ -10,6 +10,8 @@ export interface TransferInfo {
   total: number;
   /** 진행 중·대기 중·완료·오류·취소 등. 진행 중·대기 중이 아닌 것을 "지우기"로 지운다. */
   state: string;
+  /** verify = 이어 보낸 파일을 확인하는 중(D176). */
+  phase?: string;
   error?: string;
   remotePath: string;
   localPath?: string;
diff --git a/cli-manager-cr/frontend/src/styles/rightpanel.css b/cli-manager-cr/frontend/src/styles/rightpanel.css
index 24980d9..f83c6ab 100644
--- a/cli-manager-cr/frontend/src/styles/rightpanel.css
+++ b/cli-manager-cr/frontend/src/styles/rightpanel.css
@@ -63,6 +63,7 @@
 .tr-line .name { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
 .tr-line .pct { color: var(--fg-2); font-size: 11.5px; white-space: nowrap; }
 .tr-line .size { color: var(--fg-3); font-size: 11.5px; white-space: nowrap; }
+.tr-line .tr-cancel { height: 20px; padding: 0 8px; font-size: 11.5px; flex: none; }
 .tr-bar { height: 4px; border-radius: 3px; background: var(--border); overflow: hidden; margin-top: 4px; }
 .tr-bar > div { height: 100%; background: var(--accent); transition: width 0.15s; }
 .tr-bar.done > div { background: var(--ok); }
diff --git a/cli-manager-cr/internal/app/channels_sftp.go b/cli-manager-cr/internal/app/channels_sftp.go
index f5c72a3..52956ed 100644
--- a/cli-manager-cr/internal/app/channels_sftp.go
+++ b/cli-manager-cr/internal/app/channels_sftp.go
@@ -33,6 +33,33 @@ type sftpClientProvider interface {
 	SftpClient() (*sftp.Client, error)
 }
 
+// sftpExecer 는 SSH 세션 전송이 가진 명령 실행 기능이다 (이어 보낸 파일의 checksum 을 서버에서 계산, D176).
+type sftpExecer interface {
+	ExecOutput(szCommand string) ([]byte, error)
+}
+
+// resumeAsk 는 이어 보내기 질문을 ui.request(kind `resume`·`verify`)로 묻는 함수를 만든다 (spec/ipc.md §3, D176).
+// 답이 없거나(닫기·10분 지남) 해석할 수 없으면 빈 답 — 그 파일을 멈추고 임시 파일을 남긴다.
+func (pService *Service) resumeAsk(szSessionTitle string) sftpfs.ResumeAskFunc {
+	return func(question sftpfs.ResumeQuestion) sftpfs.ResumeReply {
+		rawAnswer, bOk := pService.pRouter.Asker().Ask(question.Kind, map[string]any{
+			"sessionTitle": szSessionTitle,
+			"name":         question.Name,
+			"srcSize":      question.SrcSize,
+			"dstSize":      question.DstSize,
+			"multi":        question.Multi,
+		})
+		var answer struct {
+			Choice string `json:"choice"`
+			All    bool   `json:"all"`
+		}
+		if !bOk || json.Unmarshal(rawAnswer, &answer) != nil {
+			return sftpfs.ResumeReply{}
+		}
+		return sftpfs.ResumeReply{Choice: answer.Choice, All: answer.All}
+	}
+}
+
 // sftpFor 는 세션 id 의 파일 패널 기능을 돌려준다. SSH 세션은 SFTP, 로컬 터미널은 이 PC 파일시스템
 // (protocols.md §3, behavior/file-panel.md §1). 그 밖의 세션이면 오류.
 func (pService *Service) sftpFor(szId string) (*sftpfs.Service, error) {
@@ -55,6 +82,7 @@ func (pService *Service) sftpFor(szId string) (*sftpfs.Service, error) {
 			return entry.svc, nil
 		}
 		svc := sftpfs.NewLocalService(szId, localStartDir(info.M_szTarget), emit)
+		svc.SetResumeAsk(pService.resumeAsk(info.M_szTitle))
 		g_mapSftp[szId] = &sftpEntry{svc: svc}
 		return svc, nil
 	}
@@ -72,6 +100,10 @@ func (pService *Service) sftpFor(szId string) (*sftpfs.Service, error) {
 		return entry.svc, nil
 	}
 	svc := sftpfs.NewService(szId, client, emit, info.M_szTarget)
+	svc.SetResumeAsk(pService.resumeAsk(info.M_szTitle))
+	if execer, bExec := transport.(sftpExecer); bExec {
+		svc.SetExec(execer.ExecOutput)
+	}
 	g_mapSftp[szId] = &sftpEntry{client: client, svc: svc}
 	return svc, nil
 }
@@ -221,6 +253,14 @@ func (pService *Service) registerSftp() {
 		sftpfs.CancelCopy(szJob)
 		return nil, nil
 	})
+	pRouter.Handle("sftp.cancelTransfer", func(slArgs []json.RawMessage) (any, error) {
+		szTransfer, errTransfer := argString(slArgs, 0)
+		if errTransfer != nil {
+			return nil, errTransfer
+		}
+		sftpfs.CancelTransfer(szTransfer)
+		return nil, nil
+	})
 	pRouter.Handle("sftp.uploadPick", withSvc(func(svc *sftpfs.Service, slArgs []json.RawMessage) (any, error) {
 		szRemoteDir, errDir := argString(slArgs, 0)
 		if errDir != nil {
diff --git a/cli-manager-cr/internal/app/ssh_app.go b/cli-manager-cr/internal/app/ssh_app.go
index a4318d5..11f261c 100644
--- a/cli-manager-cr/internal/app/ssh_app.go
+++ b/cli-manager-cr/internal/app/ssh_app.go
@@ -567,3 +567,8 @@ func (pPrompt *askPrompter) Keyboard(szTitle string, szName string, szInstructio
 func (pSess *sshSession) SftpClient() (*sftp.Client, error) {
 	return pSess.conn.SftpClient()
 }
+
+// ExecOutput 은 이 SSH 연결에서 명령 하나를 실행한 출력이다 (이어 보낸 파일의 checksum 계산, D176).
+func (pSess *sshSession) ExecOutput(szCommand string) ([]byte, error) {
+	return pSess.conn.Output(szCommand)
+}
diff --git a/cli-manager-cr/internal/sftpfs/atomic.go b/cli-manager-cr/internal/sftpfs/atomic.go
index 3cf496f..46b3288 100644
--- a/cli-manager-cr/internal/sftpfs/atomic.go
+++ b/cli-manager-cr/internal/sftpfs/atomic.go
@@ -12,6 +12,8 @@ import (
 
 // 임시 이름으로 쓰고, 다 쓰면 대상 이름으로 바꾸는 파일 쓰기 (spec/protocols.md §3 "파일 쓰기", D104).
 // 전송이 중간에 끊기거나 취소돼도 대상 이름의 파일은 잘리지 않는다.
+// 파일 올리기·받기·끌어 놓기 복사는 끊겼을 때 임시 파일을 남겨 이어 보낸다 (resume.go, D176).
+// 이 파일의 writeReplace 는 이어 보내지 않는 쓰기(붙여넣기 이미지, 서버 → 서버 복사의 두 구간)에 쓴다.
 
 // G_cszPartMark 는 쓰는 중인 임시 파일 이름의 표시다: "<대상 이름>.dtpart-<8자리 16진>".
 const G_cszPartMark = ".dtpart-"
@@ -36,16 +38,21 @@ func IsPartName(szName string) bool {
 	return true
 }
 
-// partPath 는 szPath 와 같은 폴더의 임시 파일 경로를 만든다.
-func partPath(be Backend, szPath string) string {
+// partStem 은 임시 이름에 넣는 대상 이름이다 (길면 글자가 깨지지 않게 잘라 G_ciPartStemMax 바이트 이하로).
+func partStem(be Backend, szPath string) string {
 	szName := be.Base(szPath)
 	for len(szName) > G_ciPartStemMax {
 		_, nSize := utf8.DecodeLastRuneInString(szName)
 		szName = szName[:len(szName)-nSize]
 	}
+	return szName
+}
+
+// partPath 는 szPath 와 같은 폴더의 임시 파일 경로를 만든다 (8자리는 무작위 — 이어 보내지 않는 쓰기용. 이어 보내는 전송은 resumePartPath).
+func partPath(be Backend, szPath string) string {
 	bRand := make([]byte, 4)
 	_, _ = rand.Read(bRand)
-	return be.Join(be.Dir(szPath), fmt.Sprintf("%s%s%x", szName, G_cszPartMark, bRand))
+	return be.Join(be.Dir(szPath), fmt.Sprintf("%s%s%x", partStem(be, szPath), G_cszPartMark, bRand))
 }
 
 // writeDirect 는 대상 이름을 바로 열어(없으면 만들고, 있으면 비우고) 쓴다. 중간에 끊기면 잘린 파일이 남는다.
diff --git a/cli-manager-cr/internal/sftpfs/atomic_test.go b/cli-manager-cr/internal/sftpfs/atomic_test.go
index c5a9798..8fa807e 100644
--- a/cli-manager-cr/internal/sftpfs/atomic_test.go
+++ b/cli-manager-cr/internal/sftpfs/atomic_test.go
@@ -241,23 +241,23 @@ func TestPartName(t *testing.T) {
 func TestTransferKeepsOldUntilDone(t *testing.T) {
 	szRemote, szLocal := t.TempDir(), t.TempDir()
 	svc := NewService("s", newPipeClient(t, szRemote), nil, "u@h:22")
-	fnReport := func(int64) {}
+	pCtl := &jobCtl{}
 	mustWrite(t, filepath.Join(szRemote, "f.txt"), []byte("server old"))
 	// 폴더는 열 수는 있지만 읽으면 실패한다 (읽는 도중 끊김의 흉내).
-	if errUp := svc.uploadFile(t.TempDir(), "f.txt", fnReport); errUp == nil {
+	if errUp := svc.uploadFile(t.TempDir(), "f.txt", pCtl, nil); errUp == nil {
 		t.Fatal("폴더를 원본으로 올리면 실패해야 함")
 	}
 	mustEqualFile(t, filepath.Join(szRemote, "f.txt"), []byte("server old"))
 	noPartLeft(t, szRemote)
 
 	mustWrite(t, filepath.Join(szLocal, "up.txt"), []byte("local new"))
-	if errUp := svc.uploadFile(filepath.Join(szLocal, "up.txt"), "f.txt", fnReport); errUp != nil {
+	if errUp := svc.uploadFile(filepath.Join(szLocal, "up.txt"), "f.txt", pCtl, nil); errUp != nil {
 		t.Fatal(errUp)
 	}
 	mustEqualFile(t, filepath.Join(szRemote, "f.txt"), []byte("local new"))
 
 	mustWrite(t, filepath.Join(szLocal, "down.txt"), []byte("local old"))
-	if errDown := svc.downloadFile("f.txt", filepath.Join(szLocal, "down.txt"), fnReport); errDown != nil {
+	if errDown := svc.downloadFile("f.txt", filepath.Join(szLocal, "down.txt"), pCtl, nil); errDown != nil {
 		t.Fatal(errDown)
 	}
 	mustEqualFile(t, filepath.Join(szLocal, "down.txt"), []byte("local new"))
diff --git a/cli-manager-cr/internal/sftpfs/backend.go b/cli-manager-cr/internal/sftpfs/backend.go
index 821d209..4a44bf3 100644
--- a/cli-manager-cr/internal/sftpfs/backend.go
+++ b/cli-manager-cr/internal/sftpfs/backend.go
@@ -26,6 +26,9 @@ type Backend interface {
 	OpenRead(szPath string) (io.ReadCloser, error)
 	// OpenWrite 는 파일을 새로 만들거나 비우고 쓴다.
 	OpenWrite(szPath string) (io.WriteCloser, error)
+	// OpenReadAt 은 i64Off 바이트부터 읽는다. OpenWriteAt 은 이미 있는 파일을 비우지 않고 i64Off 부터 쓴다 (이어 보내기, D176).
+	OpenReadAt(szPath string, i64Off int64) (io.ReadCloser, error)
+	OpenWriteAt(szPath string, i64Off int64) (io.WriteCloser, error)
 	Mkdir(szPath string) error
 	MkdirAll(szPath string) error
 	Rename(szOld string, szNew string) error
@@ -46,6 +49,8 @@ type Backend interface {
 // sftpBackend 는 SFTP 클라이언트 위의 Backend 다.
 type sftpBackend struct {
 	client *sftp.Client
+	// pHash 는 서버에서 checksum 을 계산하는 창구다 (이어 보내기 확인, D176). 값 복사본들이 같은 것을 가리킨다.
+	pHash *remoteHash
 }
 
 func (be sftpBackend) IsLocal() bool                           { return false }
@@ -62,6 +67,28 @@ func (be sftpBackend) OpenRead(szPath string) (io.ReadCloser, error) {
 func (be sftpBackend) OpenWrite(szPath string) (io.WriteCloser, error) {
 	return be.client.OpenFile(szPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
 }
+func (be sftpBackend) OpenReadAt(szPath string, i64Off int64) (io.ReadCloser, error) {
+	file, errOpen := be.client.Open(szPath)
+	if errOpen != nil {
+		return nil, errOpen
+	}
+	if _, errSeek := file.Seek(i64Off, io.SeekStart); errSeek != nil {
+		_ = file.Close()
+		return nil, errSeek
+	}
+	return file, nil
+}
+func (be sftpBackend) OpenWriteAt(szPath string, i64Off int64) (io.WriteCloser, error) {
+	file, errOpen := be.client.OpenFile(szPath, os.O_WRONLY)
+	if errOpen != nil {
+		return nil, errOpen
+	}
+	if _, errSeek := file.Seek(i64Off, io.SeekStart); errSeek != nil {
+		_ = file.Close()
+		return nil, errSeek
+	}
+	return file, nil
+}
 func (be sftpBackend) Mkdir(szPath string) error               { return be.client.Mkdir(szPath) }
 func (be sftpBackend) MkdirAll(szPath string) error            { return be.client.MkdirAll(szPath) }
 func (be sftpBackend) Rename(szOld string, szNew string) error { return be.client.Rename(szOld, szNew) }
@@ -139,6 +166,25 @@ func (LocalBackend) OpenRead(szPath string) (io.ReadCloser, error) { return os.O
 func (LocalBackend) OpenWrite(szPath string) (io.WriteCloser, error) {
 	return os.OpenFile(szPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
 }
+func (LocalBackend) OpenReadAt(szPath string, i64Off int64) (io.ReadCloser, error) {
+	return openLocalAt(szPath, os.O_RDONLY, i64Off)
+}
+func (LocalBackend) OpenWriteAt(szPath string, i64Off int64) (io.WriteCloser, error) {
+	return openLocalAt(szPath, os.O_WRONLY, i64Off)
+}
+
+// openLocalAt 은 이미 있는 이 PC 파일을 열고 i64Off 로 옮긴다.
+func openLocalAt(szPath string, iFlag int, i64Off int64) (*os.File, error) {
+	file, errOpen := os.OpenFile(szPath, iFlag, 0)
+	if errOpen != nil {
+		return nil, errOpen
+	}
+	if _, errSeek := file.Seek(i64Off, io.SeekStart); errSeek != nil {
+		_ = file.Close()
+		return nil, errSeek
+	}
+	return file, nil
+}
 func (LocalBackend) Mkdir(szPath string) error                   { return os.Mkdir(szPath, 0o755) }
 func (LocalBackend) MkdirAll(szPath string) error                { return os.MkdirAll(szPath, 0o755) }
 func (LocalBackend) Rename(szOld string, szNew string) error     { return os.Rename(szOld, szNew) }
diff --git a/cli-manager-cr/internal/sftpfs/copyjob.go b/cli-manager-cr/internal/sftpfs/copyjob.go
index f9cfdc5..604892c 100644
--- a/cli-manager-cr/internal/sftpfs/copyjob.go
+++ b/cli-manager-cr/internal/sftpfs/copyjob.go
@@ -74,6 +74,10 @@ type copyRun struct {
 	emit      EmitFunc
 	tLast     time.Time
 	bCanceled atomic.Bool
+	// pBatch 가 있으면 끊긴 파일을 이어 보낸다 (D176). 서버 → 서버 복사는 이 PC 의 임시 사본을 거치고 그 사본을 끝나면 지우므로 잇지 않는다(nil).
+	pBatch   *transferBatch
+	szSrcKey string
+	szDstKey string
 }
 
 var (
@@ -213,6 +217,13 @@ func (pRun *copyRun) run(req CopyRequest, slTargets []string) error {
 		i64Bytes += nBytes
 	}
 	bRelay := pRun.job.M_bRelay
+	if !bRelay {
+		pRun.pBatch = req.Dst.newBatch(iFiles != 1)
+		if pRun.pBatch.fnAsk == nil {
+			pRun.pBatch.fnAsk = req.Src.fnAsk
+		}
+		pRun.szSrcKey, pRun.szDstKey = req.Src.szFsKey, req.Dst.szFsKey
+	}
 	pRun.update(func(pJob *CopyJob) {
 		pJob.M_iFiles, pJob.M_i64Total = iFiles, i64Bytes
 		if bRelay {
@@ -320,6 +331,24 @@ func (pRun *copyRun) copyTree(srcBe Backend, szSrc string, dstBe Backend, szDst
 
 // copyFile 은 파일 하나를 바이트 그대로 옮긴다 (줄바꿈·인코딩 변환 없음).
 func (pRun *copyRun) copyFile(srcBe Backend, szSrc string, dstBe Backend, szDst string) error {
+	if pRun.pBatch != nil {
+		// 임시 이름에 쓰고 끝까지 쓴 뒤에만 대상 이름으로 바꾼다 (D104). 끊기면 임시 파일을 남겨 다음에 잇고, 취소면 지운다 (D176).
+		return resumeCopy{
+			srcBe: srcBe, szSrc: szSrc, szSrcKey: pRun.szSrcKey, dstBe: dstBe, szDst: szDst, szDstKey: pRun.szDstKey, pBatch: pRun.pBatch,
+			errCanceled: ErrCopyCanceled, fnCanceled: pRun.bCanceled.Load,
+			fnSkip: func(i64Bytes int64) { pRun.progress(i64Bytes, 0) },
+			fnPhase: func(szPhase string) {
+				if szPhase == "" {
+					szPhase = "copy"
+				}
+				pRun.update(func(pJob *CopyJob) { pJob.M_szPhase = szPhase })
+			},
+			fnCopy: func(dst io.Writer, src io.Reader) error {
+				_, errCopy := io.Copy(&copyWriter{w: dst, pRun: pRun}, src)
+				return errCopy
+			},
+		}.run()
+	}
 	src, errOpen := srcBe.OpenRead(szSrc)
 	if errOpen != nil {
 		return errOpen
diff --git a/cli-manager-cr/internal/sftpfs/edit.go b/cli-manager-cr/internal/sftpfs/edit.go
index 9374fe5..dc7c71c 100644
--- a/cli-manager-cr/internal/sftpfs/edit.go
+++ b/cli-manager-cr/internal/sftpfs/edit.go
@@ -39,7 +39,7 @@ func (pService *Service) StartEdit(szRemote string, fnOpen func(string) error, f
 	}
 	szName := pService.be.Base(szRemote)
 	szLocal := filepath.Join(szDir, szName)
-	if errDown := pService.downloadFile(szRemote, szLocal, func(int64) {}); errDown != nil {
+	if errDown := copyPlain(pService.be, szRemote, privateLocal{}, szLocal); errDown != nil {
 		return "", errDown
 	}
 	tStart, errMod := pService.Fs.modTimeOf(szRemote)
@@ -79,7 +79,7 @@ func (pService *Service) watchEdit(watch *EditWatch, fnToast func(string, string
 		}
 		tSeen = info.ModTime()
 		time.Sleep(G_cdurEditSettle)
-		errUp := pService.uploadFile(watch.szLocal, watch.szRemote, func(int64) {})
+		errUp := copyPlain(LocalBackend{}, watch.szLocal, pService.be, watch.szRemote)
 		if errUp != nil {
 			fnToast("error", i18n.T("be.edit.uploadFailed", "error", errUp.Error()))
 			continue
diff --git a/cli-manager-cr/internal/sftpfs/fs.go b/cli-manager-cr/internal/sftpfs/fs.go
index 564c6c6..ad58658 100644
--- a/cli-manager-cr/internal/sftpfs/fs.go
+++ b/cli-manager-cr/internal/sftpfs/fs.go
@@ -63,7 +63,7 @@ type Fs struct {
 
 // NewFs 는 연결된 sftp 클라이언트를 감싼다.
 func NewFs(client *sftp.Client) *Fs {
-	return &Fs{be: sftpBackend{client: client}}
+	return &Fs{be: sftpBackend{client: client, pHash: &remoteHash{}}}
 }
 
 // NewLocalFs 는 이 PC 파일시스템 탐색기다. szStart 는 처음 여는 폴더(비거나 없으면 홈).
diff --git a/cli-manager-cr/internal/sftpfs/prompt.go b/cli-manager-cr/internal/sftpfs/prompt.go
index 06417e4..4407aeb 100644
--- a/cli-manager-cr/internal/sftpfs/prompt.go
+++ b/cli-manager-cr/internal/sftpfs/prompt.go
@@ -123,13 +123,13 @@ func (pService *Service) UploadPromptPaths(slLocal []string, szRemoteDir string,
 			return slOut, errStat
 		}
 		if info.IsDir() {
-			if errUp := pService.uploadOne(szLocal, path.Join(szRemoteDir, info.Name()), &slOut); errUp != nil {
+			if errUp := pService.uploadOne(szLocal, path.Join(szRemoteDir, info.Name()), &slOut, pService.newBatch(true)); errUp != nil {
 				return slOut, errUp
 			}
 			continue
 		}
 		szRemote := path.Join(szRemoteDir, PromptFileName(tNow, RandHex4(), info.Name()))
-		if errFile := pService.uploadFile(szLocal, szRemote, func(int64) {}); errFile != nil {
+		if errFile := copyPlain(LocalBackend{}, szLocal, pService.be, szRemote); errFile != nil {
 			return slOut, errFile
 		}
 		slOut = append(slOut, szRemote)
diff --git a/cli-manager-cr/internal/sftpfs/realserver_test.go b/cli-manager-cr/internal/sftpfs/realserver_test.go
new file mode 100644
index 0000000..8ca9099
--- /dev/null
+++ b/cli-manager-cr/internal/sftpfs/realserver_test.go
@@ -0,0 +1,421 @@
+//go:build realserver
+
+package sftpfs
+
+// 실제 SSH 서버로 이어 보내기를 확인한다 (D176, 계획서 2026-12-02-5 §F). 평소 시험에는 들어가지 않는다.
+//
+//	DT_HOST=<서버> DT_USER=<계정> DT_KEY=<개인 키 파일>   (또는 DT_PASS=<비밀번호>)
+//	go test -tags realserver -count=1 -v -run TestRealServer ./internal/sftpfs/
+//
+// 서버의 홈 아래 dt-resume-test-<무작위> 폴더를 만들어 쓰고 끝나면 지운다. DT_SIZE_MB 로 더미 파일 크기를 바꾼다(기본 64).
+
+import (
+	"crypto/rand"
+	"crypto/sha256"
+	"encoding/hex"
+	"errors"
+	"fmt"
+	"net"
+	"os"
+	"path"
+	"path/filepath"
+	"strconv"
+	"strings"
+	"sync"
+	"sync/atomic"
+	"testing"
+	"time"
+
+	"github.com/pkg/sftp"
+	"golang.org/x/crypto/ssh"
+)
+
+type realConn struct {
+	client *ssh.Client
+	svc    *Service
+	iExecs atomic.Int32
+}
+
+func realDial(t *testing.T, pLog *askLog) *realConn {
+	t.Helper()
+	szHost, szUser := os.Getenv("DT_HOST"), os.Getenv("DT_USER")
+	if szHost == "" || szUser == "" {
+		t.Skip("DT_HOST·DT_USER 가 없음")
+	}
+	var slAuth []ssh.AuthMethod
+	if szKey := os.Getenv("DT_KEY"); szKey != "" {
+		bKey, errRead := os.ReadFile(szKey)
+		if errRead != nil {
+			t.Fatal(errRead)
+		}
+		signer, errParse := ssh.ParsePrivateKey(bKey)
+		if errParse != nil {
+			t.Fatal(errParse)
+		}
+		slAuth = append(slAuth, ssh.PublicKeys(signer))
+	}
+	if szPass := os.Getenv("DT_PASS"); szPass != "" {
+		slAuth = append(slAuth, ssh.Password(szPass))
+	}
+	if !strings.Contains(szHost, ":") {
+		szHost = net.JoinHostPort(szHost, "22")
+	}
+	client, errDial := ssh.Dial("tcp", szHost, &ssh.ClientConfig{User: szUser, Auth: slAuth,
+		HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 10 * time.Second})
+	if errDial != nil {
+		t.Fatalf("접속 실패: %v", errDial)
+	}
+	t.Cleanup(func() { _ = client.Close() })
+	// 앱(internal/sshconn/sftp.go)과 같은 방식: 세션의 sftp 하위 시스템 + 옵션 없는 클라이언트.
+	session, errSession := client.NewSession()
+	if errSession != nil {
+		t.Fatal(errSession)
+	}
+	stdin, _ := session.StdinPipe()
+	stdout, _ := session.StdoutPipe()
+	if errSub := session.RequestSubsystem("sftp"); errSub != nil {
+		t.Fatal(errSub)
+	}
+	sftpClient, errClient := sftp.NewClientPipe(stdout, stdin)
+	if errClient != nil {
+		t.Fatal(errClient)
+	}
+	pConn := &realConn{client: client}
+	pConn.svc = NewService("real", sftpClient, nil, os.Getenv("DT_USER")+"@"+szHost)
+	pConn.svc.SetExec(func(szCommand string) ([]byte, error) {
+		pConn.iExecs.Add(1)
+		execSession, errExec := client.NewSession()
+		if errExec != nil {
+			return nil, errExec
+		}
+		defer execSession.Close()
+		return execSession.Output(szCommand)
+	})
+	if pLog != nil {
+		pConn.svc.SetResumeAsk(pLog.batch(false).fnAsk)
+	}
+	return pConn
+}
+
+// run 은 서버에서 명령을 실행한 출력이다 (확인·준비용).
+func (pConn *realConn) run(t *testing.T, szCommand string) string {
+	t.Helper()
+	session, errSession := pConn.client.NewSession()
+	if errSession != nil {
+		t.Fatal(errSession)
+	}
+	defer session.Close()
+	bOut, errRun := session.CombinedOutput(szCommand)
+	if errRun != nil {
+		t.Fatalf("서버 명령 실패 %q: %v\n%s", szCommand, errRun, bOut)
+	}
+	return strings.TrimSpace(string(bOut))
+}
+
+// breakAt 은 진행이 i64At 바이트를 넘으면 SSH 연결을 끊는 진행 함수를 만든다 (실제 끊김).
+func (pConn *realConn) breakAt(i64At int64, pi64Last *int64) *jobCtl {
+	var once sync.Once
+	return &jobCtl{fnReport: func(i64Bytes int64) {
+		*pi64Last = i64Bytes
+		if i64At >= 0 && i64Bytes >= i64At {
+			once.Do(func() { _ = pConn.client.Close() })
+		}
+	}}
+}
+
+func TestRealServer(t *testing.T) {
+	iSizeMb := 64
+	if szSize := os.Getenv("DT_SIZE_MB"); szSize != "" {
+		iSizeMb, _ = strconv.Atoi(szSize)
+	}
+	i64Size := int64(iSizeMb) << 20
+	i64Break := i64Size * 2 / 5
+
+	szLocalDir := t.TempDir()
+	szLocal := filepath.Join(szLocalDir, "dummy.bin")
+	bData := make([]byte, i64Size)
+	_, _ = rand.Read(bData)
+	mustWrite(t, szLocal, bData)
+	bSum := sha256.Sum256(bData)
+	szLocalSum := hex.EncodeToString(bSum[:])
+
+	pLog := &askLog{mapReply: map[string]ResumeReply{}}
+	pFirst := realDial(t, nil)
+	szHome := pFirst.run(t, "pwd")
+	bRand := make([]byte, 4)
+	_, _ = rand.Read(bRand)
+	szDir := path.Join(szHome, fmt.Sprintf("dt-resume-test-%x", bRand))
+	pFirst.run(t, "mkdir "+szDir)
+	t.Logf("서버: %s", pFirst.run(t, "uname -sr; sha256sum --version | head -1"))
+	t.Logf("시험 폴더 %s, 더미 %d MB (sha256 %s…), 끊는 위치 %d MB", szDir, iSizeMb, szLocalSum[:12], i64Break>>20)
+	szRemote := path.Join(szDir, "dummy.bin")
+	t.Cleanup(func() {
+		pLast := realDial(t, nil)
+		t.Logf("정리 전 폴더: %s", pLast.run(t, "ls -la "+szDir+" | tail -n +2"))
+		pLast.run(t, "rm -rf "+szDir)
+	})
+
+	// brokenUpload 는 올리다 연결을 끊고, 새 연결에서 남은 임시 파일의 경로와 크기를 돌려준다.
+	brokenUpload := func(t *testing.T) (*realConn, string, int64) {
+		t.Helper()
+		pConn := realDial(t, nil)
+		var i64Last int64
+		tStart := time.Now()
+		errUp := pConn.svc.uploadFile(szLocal, szRemote, pConn.breakAt(i64Break, &i64Last), pLog.batch(false))
+		if errUp == nil {
+			t.Fatal("연결을 끊었는데 올리기가 성공함")
+		}
+		t.Logf("끊김: %.1f MB 보낸 뒤 %v 만에 오류 — %v", float64(i64Last)/(1<<20), time.Since(tStart).Round(time.Millisecond), errUp)
+		pNext := realDial(t, pLog)
+		szList := pNext.run(t, "ls "+szDir)
+		var szPart string
+		for _, szName := range strings.Fields(szList) {
+			if IsPartName(szName) {
+				szPart = path.Join(szDir, szName)
+			}
+		}
+		if szPart == "" {
+			t.Fatalf("임시 파일이 남지 않음: %q", szList)
+		}
+		i64Have, _ := strconv.ParseInt(pNext.run(t, "stat -c %s "+szPart), 10, 64)
+		t.Logf("남은 임시 파일 %s = %d 바이트 (%.1f MB)", path.Base(szPart), i64Have, float64(i64Have)/(1<<20))
+		if i64Have <= G_ci64ResumeMin || i64Have > i64Size {
+			t.Fatalf("임시 파일 크기가 이상함: %d", i64Have)
+		}
+		// 빈 곳 없이 앞에서부터 차 있는지: 남은 부분 전체가 원본의 앞부분과 같아야 한다.
+		bHead := sha256.Sum256(bData[:i64Have])
+		if szServer := strings.Fields(pNext.run(t, "sha256sum "+szPart))[0]; szServer != hex.EncodeToString(bHead[:]) {
+			t.Fatalf("남은 임시 파일이 원본의 앞 %d 바이트와 다름", i64Have)
+		}
+		return pNext, szPart, i64Have
+	}
+	resetLog := func(szResume string, szVerify string) {
+		pLog.mtxData.Lock()
+		defer pLog.mtxData.Unlock()
+		pLog.slAsked, pLog.slNotified = nil, nil
+		pLog.mapReply = map[string]ResumeReply{G_cszAskResume: {Choice: szResume}, G_cszAskVerify: {Choice: szVerify}}
+	}
+	serverSum := func(pConn *realConn, szPath string) string {
+		return strings.Fields(pConn.run(t, "sha256sum "+szPath))[0]
+	}
+	noParts := func(pConn *realConn) {
+		t.Helper()
+		if szList := pConn.run(t, "ls "+szDir); strings.Contains(szList, G_cszPartMark) {
+			t.Fatalf("임시 파일이 남음: %s", szList)
+		}
+	}
+
+	t.Run("1_끊긴_뒤_이어_올리기_서버_checksum", func(t *testing.T) {
+		pConn, _, i64Have := brokenUpload(t)
+		if _, errStat := pConn.svc.be.Stat(szRemote); errStat == nil {
+			t.Fatal("끊긴 전송이 대상 이름의 파일을 만들었음")
+		}
+		resetLog(G_cszReplyResume, "")
+		var i64Last int64
+		var i64First int64 = -1
+		pCtl := pConn.breakAt(-1, &i64Last)
+		fnReport := pCtl.fnReport
+		pCtl.fnReport = func(i64Bytes int64) {
+			if i64First < 0 {
+				i64First = i64Bytes
+			}
+			fnReport(i64Bytes)
+		}
+		var slPhases []string
+		pCtl.fnPhase = func(szPhase string) { slPhases = append(slPhases, szPhase) }
+		tStart := time.Now()
+		if errUp := pConn.svc.uploadFile(szLocal, szRemote, pCtl, pLog.batch(false)); errUp != nil {
+			t.Fatal(errUp)
+		}
+		t.Logf("이어 올리기 %v, 진행 시작 %d(= 남은 크기 − 10240: %v) → 끝 %d, 단계 %q, 질문 %q, 서버 명령 %d번",
+			time.Since(tStart).Round(time.Millisecond), i64First, i64First == i64Have-G_ci64ResumeTail, i64Last, slPhases, pLog.kinds(), pConn.iExecs.Load())
+		if i64First != i64Have-G_ci64ResumeTail || i64Last != i64Size {
+			t.Fatalf("진행: 시작 %d, 끝 %d", i64First, i64Last)
+		}
+		if pLog.kinds() != G_cszAskResume {
+			t.Fatalf("질문 = %q (서버에서 checksum 을 구했으면 resume 만)", pLog.kinds())
+		}
+		if question := pLog.slAsked[0]; question.SrcSize != i64Size || question.DstSize != i64Have {
+			t.Fatalf("질문의 크기: %+v", question)
+		}
+		if pConn.iExecs.Load() != 1 || len(slPhases) != 2 || slPhases[0] != G_cszPhaseVerify {
+			t.Fatalf("서버 checksum 실행 %d번, 단계 %q", pConn.iExecs.Load(), slPhases)
+		}
+		if szSum := serverSum(pConn, szRemote); szSum != szLocalSum {
+			t.Fatalf("서버 파일 sha256 %s ≠ 원본 %s", szSum, szLocalSum)
+		}
+		noParts(pConn)
+	})
+
+	t.Run("2_앞부분이_망가진_임시_파일_checksum_다름", func(t *testing.T) {
+		pConn, szPart, _ := brokenUpload(t)
+		szOld := serverSum(pConn, szRemote) // 1 에서 올린 대상 파일
+		pConn.run(t, "printf 'XXXX' | dd of="+szPart+" bs=1 seek=1000 conv=notrunc 2>/dev/null")
+		resetLog(G_cszReplyResume, "")
+		var i64Last int64
+		errUp := pConn.svc.uploadFile(szLocal, szRemote, pConn.breakAt(-1, &i64Last), pLog.batch(false))
+		t.Logf("결과: %v", errUp)
+		if errUp == nil || !strings.Contains(errUp.Error(), "checksum") {
+			t.Fatalf("checksum 오류여야 함: %v", errUp)
+		}
+		noParts(pConn)
+		if serverSum(pConn, szRemote) != szOld {
+			t.Fatal("원래 있던 대상 파일이 바뀜")
+		}
+	})
+
+	t.Run("3_끝부분이_망가진_임시_파일_처음부터", func(t *testing.T) {
+		pConn, szPart, i64Have := brokenUpload(t)
+		pConn.run(t, fmt.Sprintf("printf 'XXXX' | dd of=%s bs=1 seek=%d conv=notrunc 2>/dev/null", szPart, i64Have-100))
+		resetLog(G_cszReplyResume, "")
+		var i64Last int64
+		var i64First int64 = -1
+		pCtl := pConn.breakAt(-1, &i64Last)
+		fnReport := pCtl.fnReport
+		pCtl.fnReport = func(i64Bytes int64) {
+			if i64First < 0 {
+				i64First = i64Bytes
+			}
+			fnReport(i64Bytes)
+		}
+		if errUp := pConn.svc.uploadFile(szLocal, szRemote, pCtl, pLog.batch(false)); errUp != nil {
+			t.Fatal(errUp)
+		}
+		t.Logf("알림 %q, 진행 시작 %d", pLog.slNotified, i64First)
+		if len(pLog.slNotified) != 1 || i64First > 64*1024 {
+			t.Fatalf("알리고 처음부터 보내야 함: 알림 %v, 시작 %d", pLog.slNotified, i64First)
+		}
+		if serverSum(pConn, szRemote) != szLocalSum {
+			t.Fatal("서버 파일이 원본과 다름")
+		}
+		noParts(pConn)
+	})
+
+	t.Run("4_지우고_새로_전송", func(t *testing.T) {
+		pConn, _, _ := brokenUpload(t)
+		resetLog(G_cszReplyFresh, "")
+		var i64Last int64
+		if errUp := pConn.svc.uploadFile(szLocal, szRemote, pConn.breakAt(-1, &i64Last), pLog.batch(false)); errUp != nil {
+			t.Fatal(errUp)
+		}
+		if pConn.iExecs.Load() != 0 || serverSum(pConn, szRemote) != szLocalSum {
+			t.Fatalf("새로 보낸 파일은 확인하지 않는다(서버 명령 %d번), 내용은 같아야 함", pConn.iExecs.Load())
+		}
+		noParts(pConn)
+	})
+
+	t.Run("5_답_없이_닫으면_임시_파일_그대로", func(t *testing.T) {
+		pConn, szPart, i64Have := brokenUpload(t)
+		resetLog("", "")
+		var i64Last int64
+		errUp := pConn.svc.uploadFile(szLocal, szRemote, pConn.breakAt(-1, &i64Last), pLog.batch(false))
+		if !errors.Is(errUp, ErrResumeLater) {
+			t.Fatalf("오류 = %v", errUp)
+		}
+		if szSize := pConn.run(t, "stat -c %s "+szPart); szSize != strconv.FormatInt(i64Have, 10) {
+			t.Fatalf("임시 파일 크기가 바뀜: %s", szSize)
+		}
+		pConn.run(t, "rm "+szPart)
+	})
+
+	t.Run("6_서버에서_checksum_못_구하면_묻고_다시_읽어_확인", func(t *testing.T) {
+		pConn, _, _ := brokenUpload(t)
+		pConn.svc.SetExec(func(string) ([]byte, error) {
+			pConn.iExecs.Add(1)
+			return nil, errors.New("exit status 127 (흉내: sha256sum 없음)")
+		})
+		resetLog(G_cszReplyResume, G_cszReplyVerify)
+		var i64Last int64
+		tStart := time.Now()
+		if errUp := pConn.svc.uploadFile(szLocal, szRemote, pConn.breakAt(-1, &i64Last), pLog.batch(false)); errUp != nil {
+			t.Fatal(errUp)
+		}
+		t.Logf("이어 올리기 + 다시 읽어 확인 %v, 질문 %q", time.Since(tStart).Round(time.Millisecond), pLog.kinds())
+		if pLog.kinds() != G_cszAskResume+","+G_cszAskVerify {
+			t.Fatalf("질문 = %q", pLog.kinds())
+		}
+		if question := pLog.slAsked[1]; question.SrcSize != i64Size || question.DstSize != i64Size {
+			t.Fatalf("확인 질문의 크기: %+v", question)
+		}
+		noParts(pConn)
+		// 같은 연결에서 한 번 더: 서버 명령을 다시 실행하지 않고 곧바로 묻는다.
+		iBefore := pConn.iExecs.Load()
+		if _, bOk := pConn.svc.be.(sftpBackend).remoteSum(szRemote); bOk || pConn.iExecs.Load() != iBefore {
+			t.Fatal("한 번 실패한 연결에서는 서버 명령을 다시 실행하지 않아야 함")
+		}
+	})
+
+	t.Run("7_전송_목록_취소는_임시_파일_삭제", func(t *testing.T) {
+		pConn := realDial(t, pLog)
+		pConn.run(t, "rm -f "+szRemote)
+		chRunning := make(chan string, 1)
+		var once sync.Once
+		var szState atomic.Value
+		pConn.svc.Queue.emit = func(szEvent string, anyData ...any) {
+			if szEvent != "transfer.update" {
+				return
+			}
+			info := anyData[0].(Transfer)
+			szState.Store(info.M_szState)
+			if info.M_szState == "running" && info.M_i64Bytes >= i64Break {
+				once.Do(func() { chRunning <- info.M_szId })
+			}
+		}
+		chDone := make(chan error, 1)
+		go func() {
+			_, errUp := pConn.svc.UploadPaths([]string{szLocal}, szDir)
+			chDone <- errUp
+		}()
+		CancelTransfer(<-chRunning)
+		if errUp := <-chDone; errUp != nil {
+			t.Fatalf("취소는 오류가 아니어야 함: %v", errUp)
+		}
+		szList := pConn.run(t, "ls -la "+szDir+" | tail -n +2")
+		t.Logf("상태 %v, 취소 뒤 폴더: %s", szState.Load(), szList)
+		if szState.Load() != "canceled" || strings.Contains(szList, "dummy") {
+			t.Fatalf("취소 뒤 서버에 아무것도 남지 않아야 함")
+		}
+	})
+
+	t.Run("8_받다_끊긴_뒤_이어_받기", func(t *testing.T) {
+		pUp := realDial(t, pLog)
+		resetLog(G_cszReplyFresh, "")
+		var i64Last int64
+		if errUp := pUp.svc.uploadFile(szLocal, szRemote, pUp.breakAt(-1, &i64Last), pLog.batch(false)); errUp != nil {
+			t.Fatal(errUp)
+		}
+		szDown := filepath.Join(szLocalDir, "down.bin")
+		pConn := realDial(t, nil)
+		if errDown := pConn.svc.downloadFile(szRemote, szDown, pConn.breakAt(i64Break, &i64Last), pLog.batch(false)); errDown == nil {
+			t.Fatal("연결을 끊었는데 받기가 성공함")
+		} else {
+			t.Logf("받기 끊김: %.1f MB 뒤 — %v", float64(i64Last)/(1<<20), errDown)
+		}
+		slParts := partsIn(t, szLocalDir)
+		if len(slParts) != 1 {
+			t.Fatalf("이 PC 에 임시 파일이 하나 남아야 함: %v", slParts)
+		}
+		infoPart, _ := os.Stat(slParts[0])
+		t.Logf("이 PC 에 남은 임시 파일 %s = %.1f MB", filepath.Base(slParts[0]), float64(infoPart.Size())/(1<<20))
+		pNext := realDial(t, pLog)
+		resetLog(G_cszReplyResume, "")
+		var i64First int64 = -1
+		pCtl := pNext.breakAt(-1, &i64Last)
+		fnReport := pCtl.fnReport
+		pCtl.fnReport = func(i64Bytes int64) {
+			if i64First < 0 {
+				i64First = i64Bytes
+			}
+			fnReport(i64Bytes)
+		}
+		if errDown := pNext.svc.downloadFile(szRemote, szDown, pCtl, pLog.batch(false)); errDown != nil {
+			t.Fatal(errDown)
+		}
+		t.Logf("이어 받기: 진행 시작 %d(= 남은 크기 − 10240: %v), 질문 %q, 서버 명령 %d번", i64First, i64First == infoPart.Size()-G_ci64ResumeTail, pLog.kinds(), pNext.iExecs.Load())
+		if i64First != infoPart.Size()-G_ci64ResumeTail || pLog.kinds() != G_cszAskResume || pNext.iExecs.Load() != 1 {
+			t.Fatal("이어 받기 동작이 기대와 다름")
+		}
+		mustEqualFile(t, szDown, bData)
+		noPartLeft(t, szLocalDir)
+	})
+}
diff --git a/cli-manager-cr/internal/sftpfs/resume.go b/cli-manager-cr/internal/sftpfs/resume.go
new file mode 100644
index 0000000..8f61196
--- /dev/null
+++ b/cli-manager-cr/internal/sftpfs/resume.go
@@ -0,0 +1,463 @@
+package sftpfs
+
+import (
+	"bytes"
+	"crypto/sha256"
+	"encoding/hex"
+	"errors"
+	"fmt"
+	"io"
+	"io/fs"
+	"os"
+	"strings"
+	"sync"
+	"sync/atomic"
+
+	"dariterm/internal/i18n"
+)
+
+// 이어 보내기 (spec/protocols.md §3 "이어 보내기", D176).
+// 전송이 끊기면 임시 파일을 남기고, 같은 원본을 같은 곳에 다시 보낼 때 남은 데서부터 잇는다.
+// 임시 이름의 8자리는 무작위가 아니라 원본(파일시스템·경로·크기·수정 시각)에서 만들어, 다음 전송이 같은 이름을 찾는다.
+
+const (
+	// G_ci64ResumeMin 보다 큰 임시 파일만 이어 보낸다. 이하이면 묻지 않고 지우고 처음부터 보낸다.
+	G_ci64ResumeMin = 1 << 20
+	// G_ci64ResumeTail 은 이어 보낼 때 임시 파일 끝에서 버리고 다시 쓰는 길이다. 이 구간이 원본과 같은지 먼저 본다.
+	G_ci64ResumeTail = 10 * 1024
+)
+
+// 이어 보내기 질문의 종류와 답 (ui.request kind `resume`·`verify`, spec/ipc.md §3).
+const (
+	G_cszAskResume    = "resume" // 이어 보낼까, 지우고 새로 보낼까
+	G_cszAskVerify    = "verify" // 서버에서 checksum 을 계산할 수 없다 — 다시 읽어 확인할까
+	G_cszReplyResume  = "resume"
+	G_cszReplyFresh   = "fresh"
+	G_cszReplyVerify  = "verify"
+	G_cszReplySkip    = "skip"
+	G_cszPhaseVerify  = "verify"
+	g_cszRemoteHashOk = "0123456789abcdef"
+)
+
+// ErrTransferCanceled 는 사용자가 전송 목록에서 전송을 취소했을 때의 오류다.
+var ErrTransferCanceled = i18n.NewError("be.transfer.canceled")
+
+// ErrResumeLater 는 이어 보내기 질문을 답 없이 닫았을 때의 오류다. 임시 파일은 남는다.
+var ErrResumeLater = i18n.NewError("be.resume.later")
+
+// ResumeQuestion 은 이어 보내기 도중 사용자에게 묻는 질문이다.
+type ResumeQuestion struct {
+	Kind      string // G_cszAskResume | G_cszAskVerify
+	SessionId string
+	Name      string
+	// SrcSize 는 보내는 쪽(원본) 크기, DstSize 는 받는 쪽 임시 파일의 지금 크기다.
+	SrcSize int64
+	DstSize int64
+	// Multi 는 같은 묶음에 다른 파일이 더 있을 수 있는지다 ("남은 파일에도 같게 적용" 을 보일지).
+	Multi bool
+}
+
+// ResumeReply 는 질문의 답이다. Choice 가 비면 답 없이 닫은 것이다 (임시 파일을 남기고 그 파일을 멈춘다).
+type ResumeReply struct {
+	Choice string
+	All    bool
+}
+
+// ResumeAskFunc 은 질문을 보이고 답을 기다린다.
+type ResumeAskFunc func(question ResumeQuestion) ResumeReply
+
+// transferBatch 는 한 번에 시작한 전송 묶음(올리기 한 번, 받기 한 번, 복사 작업 하나)의 이어 보내기 답을 기억한다.
+type transferBatch struct {
+	fnAsk     ResumeAskFunc
+	fnNotify  func(szText string)
+	szSession string
+	bMulti    bool
+	// bStop 은 묶음의 남은 파일을 시작하지 않게 한다 (전송 취소).
+	bStop atomic.Bool
+
+	mtxData  sync.Mutex
+	mapSaved map[string]string
+}
+
+// decide 는 "남은 파일에도 같게" 로 기억한 답이 있으면 그것을, 없으면 물어서 답을 돌려준다.
+// 물을 곳이 없으면 이어 보내지 않고(새로 보냄), 다시 읽는 확인도 하지 않는다.
+func (pBatch *transferBatch) decide(szKind string, szName string, i64Src int64, i64Dst int64) string {
+	if pBatch == nil || pBatch.fnAsk == nil {
+		if szKind == G_cszAskResume {
+			return G_cszReplyFresh
+		}
+		return G_cszReplySkip
+	}
+	pBatch.mtxData.Lock()
+	szSaved := pBatch.mapSaved[szKind]
+	pBatch.mtxData.Unlock()
+	if szSaved != "" {
+		return szSaved
+	}
+	reply := pBatch.fnAsk(ResumeQuestion{Kind: szKind, SessionId: pBatch.szSession, Name: szName, SrcSize: i64Src, DstSize: i64Dst, Multi: pBatch.bMulti})
+	if reply.All && reply.Choice != "" {
+		pBatch.mtxData.Lock()
+		if pBatch.mapSaved == nil {
+			pBatch.mapSaved = map[string]string{}
+		}
+		pBatch.mapSaved[szKind] = reply.Choice
+		pBatch.mtxData.Unlock()
+	}
+	return reply.Choice
+}
+
+func (pBatch *transferBatch) notify(szText string) {
+	if pBatch != nil && pBatch.fnNotify != nil {
+		pBatch.fnNotify(szText)
+	}
+}
+
+// remoteHash 는 서버에서 SHA-256 을 계산한다 (같은 SSH 연결로 `sha256sum`·`shasum` 실행).
+// 한 번 안 되면 그 연결에서는 다시 시도하지 않는다 (SFTP 전용 계정, Windows 서버, 장비 등).
+type remoteHash struct {
+	mtxData      sync.Mutex
+	fnExec       func(szCommand string) ([]byte, error)
+	bUnsupported bool
+}
+
+// sum 은 szPath 의 SHA-256(16진 소문자)을 돌려준다. 계산할 수 없으면 bOk=false.
+func (pHash *remoteHash) sum(szPath string) (string, bool) {
+	if pHash == nil {
+		return "", false
+	}
+	pHash.mtxData.Lock()
+	fnExec, bUnsupported := pHash.fnExec, pHash.bUnsupported
+	pHash.mtxData.Unlock()
+	// 셸에 넘기므로 절대 경로만 (옵션으로 읽히지 않게), 줄바꿈이 든 이름은 다루지 않는다.
+	if fnExec == nil || bUnsupported || !strings.HasPrefix(szPath, "/") || strings.ContainsAny(szPath, "\r\n\x00") {
+		return "", false
+	}
+	szArg := "'" + strings.ReplaceAll(szPath, "'", `'\''`) + "'"
+	bOut, errExec := fnExec("sha256sum " + szArg + " 2>/dev/null || shasum -a 256 " + szArg + " 2>/dev/null")
+	szSum := parseHashLine(string(bOut))
+	if errExec != nil || szSum == "" {
+		pHash.mtxData.Lock()
+		pHash.bUnsupported = true
+		pHash.mtxData.Unlock()
+		return "", false
+	}
+	return szSum, true
+}
+
+// parseHashLine 은 `<64자리 16진>  <이름>` 줄에서 해시를 꺼낸다. 이름에 특수 문자가 있으면 줄이 `\` 로 시작한다.
+func parseHashLine(szOut string) string {
+	szLine := strings.TrimPrefix(strings.TrimSpace(szOut), `\`)
+	if len(szLine) < sha256.Size*2 {
+		return ""
+	}
+	szSum := strings.ToLower(szLine[:sha256.Size*2])
+	if strings.Trim(szSum, g_cszRemoteHashOk) != "" {
+		return ""
+	}
+	if szRest := szLine[sha256.Size*2:]; szRest != "" && szRest[0] != ' ' && szRest[0] != '\t' {
+		return ""
+	}
+	return szSum
+}
+
+// resumePartPath 는 원본에서 정해지는 임시 파일 경로다: "<대상 이름>.dtpart-<8자리 16진>".
+// 원본의 경로·크기·수정 시각이 같으면 같은 이름이고, 원본이 바뀌면 다른 이름이라 예전 임시 파일에 잇지 않는다.
+func resumePartPath(be Backend, szPath string, szSrcKey string, szSrc string, infoSrc fs.FileInfo) string {
+	bSum := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%d\x00%d", szSrcKey, szSrc, infoSrc.Size(), infoSrc.ModTime().UnixNano())))
+	return be.Join(be.Dir(szPath), fmt.Sprintf("%s%s%x", partStem(be, szPath), G_cszPartMark, bSum[:4]))
+}
+
+// 같은 임시 파일을 두 전송이 함께 쓰지 않게 한다 (같은 원본을 같은 곳에 동시에 보내는 경우 — 뒤의 것은 무작위 이름으로 보낸다).
+var (
+	g_mtxPartBusy sync.Mutex
+	g_mapPartBusy = map[string]bool{}
+)
+
+func lockPart(szKey string) bool {
+	g_mtxPartBusy.Lock()
+	defer g_mtxPartBusy.Unlock()
+	if g_mapPartBusy[szKey] {
+		return false
+	}
+	g_mapPartBusy[szKey] = true
+	return true
+}
+
+func unlockPart(szKey string) {
+	g_mtxPartBusy.Lock()
+	defer g_mtxPartBusy.Unlock()
+	delete(g_mapPartBusy, szKey)
+}
+
+// resumeCopy 는 파일 하나를 임시 이름에 쓰고 대상 이름으로 바꾸는 전송이다. 남은 임시 파일이 있으면 이어 쓴다.
+type resumeCopy struct {
+	srcBe    Backend
+	szSrc    string
+	szSrcKey string
+	dstBe    Backend
+	szDst    string
+	szDstKey string
+	pBatch   *transferBatch
+	// errCanceled 는 사용자가 취소했을 때 fnCopy 가 돌려주는 오류다. 이 오류로 끝나면 임시 파일을 지운다.
+	errCanceled error
+	fnCanceled  func() bool
+	// fnCopy 는 src 를 dst 로 옮기며 진행을 세고 취소를 본다.
+	fnCopy func(dst io.Writer, src io.Reader) error
+	// fnSkip 은 이어 보내며 건너뛴 바이트(이미 가 있는 양)를 진행에 반영한다.
+	fnSkip func(i64Bytes int64)
+	// fnPhase 는 확인 단계의 시작(G_cszPhaseVerify)과 끝("")을 알린다.
+	fnPhase func(szPhase string)
+}
+
+// run 은 전송을 한다. 실패했을 때 임시 파일은: 취소·checksum 다름·크기 다름이면 지우고, 그 밖(끊김 등)이면 남긴다.
+//
+// writeReplace 처럼 다음 경우는 대상 이름에 바로 쓴다 (이어 보내기 없음):
+// 대상이 일반 파일이 아니다 · 기존 파일에 쓰기 권한이 없다 · 임시 파일을 만들 수 없다 · 소유자·권한을 맞출 수 없다.
+func (rc resumeCopy) run() error {
+	infoSrc, errSrc := rc.srcBe.Stat(rc.szSrc)
+	if errSrc != nil {
+		return errSrc
+	}
+	infoOld, errOld := rc.dstBe.Lstat(rc.szDst)
+	bExists := errOld == nil
+	if bExists && (!infoOld.Mode().IsRegular() || infoOld.Mode().Perm()&0o200 == 0) {
+		return rc.direct()
+	}
+	szPart := resumePartPath(rc.dstBe, rc.szDst, rc.szSrcKey, rc.szSrc, infoSrc)
+	szBusyKey := rc.szDstKey + "\x00" + szPart
+	if !lockPart(szBusyKey) {
+		return writeReplace(rc.dstBe, rc.szDst, rc.copyAll)
+	}
+	defer unlockPart(szBusyKey)
+
+	i64Off, errPlan := rc.planResume(szPart, infoSrc)
+	if errPlan != nil {
+		return errPlan
+	}
+	var dst io.WriteCloser
+	if i64Off > 0 {
+		dstAt, errAt := rc.dstBe.OpenWriteAt(szPart, i64Off)
+		if errAt != nil {
+			return errAt
+		}
+		dst = dstAt
+	} else {
+		dstNew, errCreate := rc.dstBe.OpenWrite(szPart)
+		if errCreate != nil {
+			return rc.direct()
+		}
+		if bExists && !matchOld(rc.dstBe, szPart, infoOld) {
+			_ = dstNew.Close()
+			_ = rc.dstBe.RemoveFile(szPart)
+			return rc.direct()
+		}
+		dst = dstNew
+	}
+	src, errOpen := rc.srcBe.OpenReadAt(rc.szSrc, i64Off)
+	if errOpen != nil {
+		_ = dst.Close()
+		rc.dropSmall(szPart)
+		return errOpen
+	}
+	if i64Off > 0 && rc.fnSkip != nil {
+		rc.fnSkip(i64Off)
+	}
+	errWrite := rc.fnCopy(dst, src)
+	_ = src.Close()
+	if errClose := dst.Close(); errWrite == nil {
+		errWrite = errClose
+	}
+	if errWrite != nil {
+		if rc.isCanceled(errWrite) {
+			_ = rc.dstBe.RemoveFile(szPart)
+		} else {
+			rc.dropSmall(szPart)
+		}
+		return errWrite
+	}
+	if i64Off > 0 {
+		if errVerify := rc.verify(szPart, infoSrc); errVerify != nil {
+			if rc.isCanceled(errVerify) {
+				_ = rc.dstBe.RemoveFile(szPart)
+			}
+			return errVerify
+		}
+	}
+	if errSwap := rc.dstBe.Replace(szPart, rc.szDst); errSwap != nil {
+		// 기존 파일이 사라진 채 실패했으면(덮어쓰는 이름 바꾸기가 없는 서버) 임시 파일이 하나 남은 사본이므로 지우지 않는다.
+		_, errNow := rc.dstBe.Lstat(rc.szDst)
+		if !(bExists && errors.Is(errNow, os.ErrNotExist)) {
+			_ = rc.dstBe.RemoveFile(szPart)
+		}
+		return errSwap
+	}
+	return nil
+}
+
+func (rc resumeCopy) isCanceled(errRun error) bool {
+	return (rc.errCanceled != nil && errors.Is(errRun, rc.errCanceled)) || (rc.fnCanceled != nil && rc.fnCanceled())
+}
+
+// copyAll 은 원본을 처음부터 w 로 옮긴다.
+func (rc resumeCopy) copyAll(w io.Writer) error {
+	src, errOpen := rc.srcBe.OpenRead(rc.szSrc)
+	if errOpen != nil {
+		return errOpen
+	}
+	defer src.Close()
+	return rc.fnCopy(w, src)
+}
+
+func (rc resumeCopy) direct() error { return writeDirect(rc.dstBe, rc.szDst, rc.copyAll) }
+
+// dropSmall 은 이어 보낼 만큼 크지 않은 임시 파일을 지운다 (연결이 끊겼으면 지우지 못하고 남는다 — 다음 전송이 지운다).
+func (rc resumeCopy) dropSmall(szPart string) {
+	if infoPart, errPart := rc.dstBe.Lstat(szPart); errPart == nil && infoPart.Size() <= G_ci64ResumeMin {
+		_ = rc.dstBe.RemoveFile(szPart)
+	}
+}
+
+// planResume 은 남은 임시 파일을 보고 어디서부터 쓸지 정한다. 0 이면 처음부터 (임시 파일이 있었으면 지운 뒤).
+func (rc resumeCopy) planResume(szPart string, infoSrc fs.FileInfo) (int64, error) {
+	infoPart, errPart := rc.dstBe.Lstat(szPart)
+	if errPart != nil {
+		return 0, nil
+	}
+	i64Have := infoPart.Size()
+	if !infoPart.Mode().IsRegular() || i64Have <= G_ci64ResumeMin || i64Have > infoSrc.Size() {
+		_ = rc.dstBe.RemoveFile(szPart)
+		return 0, nil
+	}
+	szName := rc.dstBe.Base(rc.szDst)
+	switch rc.pBatch.decide(G_cszAskResume, szName, infoSrc.Size(), i64Have) {
+	case G_cszReplyResume:
+		i64Off := i64Have - G_ci64ResumeTail
+		bSame, errTail := sameRange(rc.srcBe, rc.szSrc, rc.dstBe, szPart, i64Off, G_ci64ResumeTail)
+		if errTail != nil {
+			return 0, errTail
+		}
+		if !bSame {
+			rc.pBatch.notify(i18n.T("be.resume.tailDiff", "name", szName))
+			_ = rc.dstBe.RemoveFile(szPart)
+			return 0, nil
+		}
+		return i64Off, nil
+	case G_cszReplyFresh:
+		_ = rc.dstBe.RemoveFile(szPart)
+		return 0, nil
+	default:
+		return 0, ErrResumeLater
+	}
+}
+
+// verify 는 이어 보낸 임시 파일이 원본과 같은지 본다: 크기 → checksum(SHA-256).
+// 크기나 checksum 이 다르면 임시 파일을 지우고 오류. 서버에서 계산할 수 없으면 묻고, 답에 따라 다시 읽어 계산하거나 확인 없이 끝낸다.
+func (rc resumeCopy) verify(szPart string, infoSrc fs.FileInfo) error {
+	if rc.fnPhase != nil {
+		rc.fnPhase(G_cszPhaseVerify)
+		defer rc.fnPhase("")
+	}
+	infoPart, errPart := rc.dstBe.Lstat(szPart)
+	if errPart != nil {
+		return errPart
+	}
+	szName := rc.dstBe.Base(rc.szDst)
+	if infoPart.Size() != infoSrc.Size() {
+		_ = rc.dstBe.RemoveFile(szPart)
+		return i18n.Errorf("be.resume.sizeDiff", nil, "name", szName, "src", infoSrc.Size(), "dst", infoPart.Size())
+	}
+	szSrcSum, bSrc, errSrcSum := rc.quickSum(rc.srcBe, rc.szSrc)
+	if errSrcSum != nil {
+		return errSrcSum
+	}
+	szDstSum, bDst, errDstSum := rc.quickSum(rc.dstBe, szPart)
+	if errDstSum != nil {
+		return errDstSum
+	}
+	if !bSrc || !bDst {
+		switch rc.pBatch.decide(G_cszAskVerify, szName, infoSrc.Size(), infoPart.Size()) {
+		case G_cszReplyVerify:
+		case G_cszReplySkip:
+			return nil
+		default:
+			return ErrResumeLater
+		}
+		if !bSrc {
+			if szSrcSum, errSrcSum = rc.readSum(rc.srcBe, rc.szSrc); errSrcSum != nil {
+				return errSrcSum
+			}
+		}
+		if !bDst {
+			if szDstSum, errDstSum = rc.readSum(rc.dstBe, szPart); errDstSum != nil {
+				return errDstSum
+			}
+		}
+	}
+	if szSrcSum != szDstSum {
+		_ = rc.dstBe.RemoveFile(szPart)
+		return i18n.Errorf("be.resume.hashDiff", nil, "name", szName)
+	}
+	return nil
+}
+
+// quickSum 은 다시 내려받지 않고 구할 수 있는 checksum 이다: 이 PC 파일은 읽어서, 서버 파일은 서버에서 계산한다.
+func (rc resumeCopy) quickSum(be Backend, szPath string) (string, bool, error) {
+	if be.IsLocal() {
+		szSum, errSum := rc.readSum(be, szPath)
+		return szSum, errSum == nil, errSum
+	}
+	if hasher, bHas := be.(interface{ remoteSum(string) (string, bool) }); bHas {
+		szSum, bOk := hasher.remoteSum(szPath)
+		return szSum, bOk, nil
+	}
+	return "", false, nil
+}
+
+// readSum 은 파일을 끝까지 읽어 SHA-256 을 계산한다 (서버 파일이면 SFTP 로 다시 읽는다).
+func (rc resumeCopy) readSum(be Backend, szPath string) (string, error) {
+	src, errOpen := be.OpenRead(szPath)
+	if errOpen != nil {
+		return "", errOpen
+	}
+	defer src.Close()
+	hashSum := sha256.New()
+	bBuf := make([]byte, 256*1024)
+	for {
+		if rc.fnCanceled != nil && rc.fnCanceled() {
+			return "", rc.errCanceled
+		}
+		nRead, errRead := src.Read(bBuf)
+		hashSum.Write(bBuf[:nRead])
+		if errRead == io.EOF {
+			return hex.EncodeToString(hashSum.Sum(nil)), nil
+		}
+		if errRead != nil {
+			return "", errRead
+		}
+	}
+}
+
+func (be sftpBackend) remoteSum(szPath string) (string, bool) { return be.pHash.sum(szPath) }
+
+// sameRange 는 두 파일의 [i64Off, i64Off+i64Len) 구간이 같은지 본다.
+func sameRange(beA Backend, szA string, beB Backend, szB string, i64Off int64, i64Len int64) (bool, error) {
+	bA, errA := readRange(beA, szA, i64Off, i64Len)
+	if errA != nil {
+		return false, errA
+	}
+	bB, errB := readRange(beB, szB, i64Off, i64Len)
+	if errB != nil {
+		return false, errB
+	}
+	return bytes.Equal(bA, bB), nil
+}
+
+// readRange 는 파일의 i64Off 부터 i64Len 바이트를 읽는다. 파일이 그보다 짧으면 읽은 만큼만.
+func readRange(be Backend, szPath string, i64Off int64, i64Len int64) ([]byte, error) {
+	src, errOpen := be.OpenReadAt(szPath, i64Off)
+	if errOpen != nil {
+		return nil, errOpen
+	}
+	defer src.Close()
+	return io.ReadAll(io.LimitReader(src, i64Len))
+}
diff --git a/cli-manager-cr/internal/sftpfs/resume_test.go b/cli-manager-cr/internal/sftpfs/resume_test.go
new file mode 100644
index 0000000..7692948
--- /dev/null
+++ b/cli-manager-cr/internal/sftpfs/resume_test.go
@@ -0,0 +1,646 @@
+package sftpfs
+
+import (
+	"bytes"
+	"crypto/sha256"
+	"encoding/hex"
+	"errors"
+	"io"
+	"math/rand"
+	"os"
+	"path/filepath"
+	"strings"
+	"sync"
+	"sync/atomic"
+	"testing"
+	"time"
+)
+
+// 이어 보내기 (D176, spec/protocols.md §3 "이어 보내기").
+
+// breakBackend 는 쓰기가 i64Limit 바이트를 넘으면 끊긴 것처럼 실패하게 하고(음수면 끊지 않음), 쓴 바이트를 센다.
+// bRemote 면 서버인 척한다 (이 PC 가 아니므로 checksum 을 바로 계산하지 못한다).
+type breakBackend struct {
+	Backend
+	i64Limit   int64
+	bRemote    bool
+	i64Written atomic.Int64
+}
+
+func (pBe *breakBackend) IsLocal() bool { return !pBe.bRemote && pBe.Backend.IsLocal() }
+
+func (pBe *breakBackend) OpenWrite(szPath string) (io.WriteCloser, error) {
+	w, errOpen := pBe.Backend.OpenWrite(szPath)
+	if errOpen != nil {
+		return nil, errOpen
+	}
+	return &breakWriter{WriteCloser: w, pBe: pBe}, nil
+}
+
+func (pBe *breakBackend) OpenWriteAt(szPath string, i64Off int64) (io.WriteCloser, error) {
+	w, errOpen := pBe.Backend.OpenWriteAt(szPath, i64Off)
+	if errOpen != nil {
+		return nil, errOpen
+	}
+	return &breakWriter{WriteCloser: w, pBe: pBe}, nil
+}
+
+type breakWriter struct {
+	io.WriteCloser
+	pBe   *breakBackend
+	i64In int64
+}
+
+func (pW *breakWriter) Write(bData []byte) (int, error) {
+	if i64Limit := pW.pBe.i64Limit; i64Limit >= 0 && pW.i64In+int64(len(bData)) > i64Limit {
+		nPart, _ := pW.WriteCloser.Write(bData[:i64Limit-pW.i64In])
+		pW.i64In += int64(nPart)
+		pW.pBe.i64Written.Add(int64(nPart))
+		return nPart, errBroken
+	}
+	nWritten, errWrite := pW.WriteCloser.Write(bData)
+	pW.i64In += int64(nWritten)
+	pW.pBe.i64Written.Add(int64(nWritten))
+	return nWritten, errWrite
+}
+
+// sumBackend 는 서버에서 checksum 을 계산할 수 있는 서버인 척한다 (디스크의 파일을 읽어 계산).
+type sumBackend struct {
+	*breakBackend
+	iCalls atomic.Int32
+}
+
+func (pBe *sumBackend) remoteSum(szPath string) (string, bool) {
+	pBe.iCalls.Add(1)
+	bData, errRead := os.ReadFile(szPath)
+	if errRead != nil {
+		return "", false
+	}
+	bSum := sha256.Sum256(bData)
+	return hex.EncodeToString(bSum[:]), true
+}
+
+// askLog 는 이어 보내기 질문을 기록하고 정해 둔 답을 돌려준다.
+type askLog struct {
+	mtxData    sync.Mutex
+	mapReply   map[string]ResumeReply
+	slAsked    []ResumeQuestion
+	slNotified []string
+}
+
+func (pLog *askLog) batch(bMulti bool) *transferBatch {
+	return &transferBatch{bMulti: bMulti, szSession: "s",
+		fnAsk: func(question ResumeQuestion) ResumeReply {
+			pLog.mtxData.Lock()
+			defer pLog.mtxData.Unlock()
+			pLog.slAsked = append(pLog.slAsked, question)
+			return pLog.mapReply[question.Kind]
+		},
+		fnNotify: func(szText string) {
+			pLog.mtxData.Lock()
+			defer pLog.mtxData.Unlock()
+			pLog.slNotified = append(pLog.slNotified, szText)
+		}}
+}
+
+func (pLog *askLog) kinds() string {
+	pLog.mtxData.Lock()
+	defer pLog.mtxData.Unlock()
+	slKinds := make([]string, len(pLog.slAsked))
+	for iIdx, question := range pLog.slAsked {
+		slKinds[iIdx] = question.Kind
+	}
+	return strings.Join(slKinds, ",")
+}
+
+func randomBytes(iSize int) []byte {
+	bData := make([]byte, iSize)
+	rand.New(rand.NewSource(int64(iSize))).Read(bData)
+	return bData
+}
+
+// partsIn 은 폴더에 남은 임시 파일 경로들이다.
+func partsIn(t *testing.T, szDir string) []string {
+	t.Helper()
+	slEntries, errRead := os.ReadDir(szDir)
+	if errRead != nil {
+		t.Fatal(errRead)
+	}
+	var slOut []string
+	for _, entry := range slEntries {
+		if IsPartName(entry.Name()) {
+			slOut = append(slOut, filepath.Join(szDir, entry.Name()))
+		}
+	}
+	return slOut
+}
+
+// resumeFixture 는 이 PC 의 원본(3MB)과, 2MB 를 쓰고 끊기는 대상 폴더를 만든다.
+type resumeFixture struct {
+	szSrc  string
+	szDst  string
+	szDir  string
+	bData  []byte
+	pBe    *breakBackend
+	pLog   *askLog
+	dstBe  Backend
+	szPart string
+}
+
+const (
+	g_ciTestSize  = 3 << 20
+	g_ciTestBreak = 2 << 20
+)
+
+func newResumeFixture(t *testing.T, bRemote bool) *resumeFixture {
+	t.Helper()
+	szSrcDir, szDstDir := t.TempDir(), t.TempDir()
+	pFix := &resumeFixture{szSrc: filepath.Join(szSrcDir, "big.bin"), szDst: filepath.Join(szDstDir, "big.bin"), szDir: szDstDir,
+		bData: randomBytes(g_ciTestSize), pLog: &askLog{mapReply: map[string]ResumeReply{}}}
+	mustWrite(t, pFix.szSrc, pFix.bData)
+	pFix.pBe = &breakBackend{Backend: LocalBackend{}, i64Limit: g_ciTestBreak, bRemote: bRemote}
+	pFix.dstBe = pFix.pBe
+	return pFix
+}
+
+func (pFix *resumeFixture) copy(fnCanceled func() bool) error {
+	return queueCopy(LocalBackend{}, pFix.szSrc, "local", pFix.dstBe, pFix.szDst, "ssh:test", &jobCtl{fnCanceled: fnCanceled}, pFix.pLog.batch(false)).run()
+}
+
+// breakOnce 는 한 번 보내다 끊기게 하고, 남은 임시 파일(2MB)을 확인한 뒤 끊김을 푼다.
+func (pFix *resumeFixture) breakOnce(t *testing.T) {
+	t.Helper()
+	if errFirst := pFix.copy(nil); !errors.Is(errFirst, errBroken) {
+		t.Fatalf("처음 전송은 끊겨야 함: %v", errFirst)
+	}
+	slParts := partsIn(t, pFix.szDir)
+	if len(slParts) != 1 {
+		t.Fatalf("끊기면 임시 파일이 하나 남아야 함: %v", slParts)
+	}
+	pFix.szPart = slParts[0]
+	if info, errStat := os.Stat(pFix.szPart); errStat != nil || info.Size() != g_ciTestBreak {
+		t.Fatalf("임시 파일 크기: %v %v", info, errStat)
+	}
+	if _, errStat := os.Stat(pFix.szDst); !errors.Is(errStat, os.ErrNotExist) {
+		t.Fatal("끊긴 전송은 대상 이름의 파일을 만들지 않아야 함")
+	}
+	if len(pFix.pLog.slAsked) != 0 {
+		t.Fatalf("임시 파일이 없을 때는 묻지 않아야 함: %v", pFix.pLog.slAsked)
+	}
+	pFix.pBe.i64Limit = -1
+	pFix.pBe.i64Written.Store(0)
+}
+
+// 끊긴 뒤 다시 보내면 묻고, "이어 보내기"면 끝 10K 를 뺀 자리부터만 쓴다. 이 PC ↔ 이 PC 는 checksum 을 바로 계산하므로 더 묻지 않는다.
+func TestResumeContinuesFromPart(t *testing.T) {
+	pFix := newResumeFixture(t, false)
+	pFix.breakOnce(t)
+	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyResume}
+	if errSecond := pFix.copy(nil); errSecond != nil {
+		t.Fatal(errSecond)
+	}
+	mustEqualFile(t, pFix.szDst, pFix.bData)
+	noPartLeft(t, pFix.szDir)
+	if want := int64(g_ciTestSize - g_ciTestBreak + G_ci64ResumeTail); pFix.pBe.i64Written.Load() != want {
+		t.Fatalf("이어 쓴 바이트 = %d, 기대 %d", pFix.pBe.i64Written.Load(), want)
+	}
+	if pFix.pLog.kinds() != G_cszAskResume {
+		t.Fatalf("질문 = %q", pFix.pLog.kinds())
+	}
+	if question := pFix.pLog.slAsked[0]; question.Name != "big.bin" || question.SrcSize != g_ciTestSize || question.DstSize != g_ciTestBreak || question.Multi {
+		t.Fatalf("질문 내용: %+v", question)
+	}
+}
+
+// "지우고 새로 보내기"면 처음부터 다 쓴다.
+func TestResumeFreshRewritesAll(t *testing.T) {
+	pFix := newResumeFixture(t, false)
+	pFix.breakOnce(t)
+	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyFresh}
+	if errSecond := pFix.copy(nil); errSecond != nil {
+		t.Fatal(errSecond)
+	}
+	mustEqualFile(t, pFix.szDst, pFix.bData)
+	noPartLeft(t, pFix.szDir)
+	if pFix.pBe.i64Written.Load() != g_ciTestSize {
+		t.Fatalf("새로 보내면 전체를 써야 함: %d", pFix.pBe.i64Written.Load())
+	}
+}
+
+// 답 없이 닫으면 그 파일은 멈추고 임시 파일은 그대로 남는다.
+func TestResumeNoAnswerKeepsPart(t *testing.T) {
+	pFix := newResumeFixture(t, false)
+	pFix.breakOnce(t)
+	if errSecond := pFix.copy(nil); !errors.Is(errSecond, ErrResumeLater) {
+		t.Fatalf("오류 = %v", errSecond)
+	}
+	if info, errStat := os.Stat(pFix.szPart); errStat != nil || info.Size() != g_ciTestBreak {
+		t.Fatalf("임시 파일이 그대로여야 함: %v %v", info, errStat)
+	}
+}
+
+// 임시 파일 끝 10K 가 원본과 다르면 이어 보내지 않고, 알린 뒤 처음부터 보낸다.
+func TestResumeTailDiffersStartsOver(t *testing.T) {
+	pFix := newResumeFixture(t, false)
+	pFix.breakOnce(t)
+	bPart, _ := os.ReadFile(pFix.szPart)
+	bPart[len(bPart)-100] ^= 0xff
+	mustWrite(t, pFix.szPart, bPart)
+	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyResume}
+	if errSecond := pFix.copy(nil); errSecond != nil {
+		t.Fatal(errSecond)
+	}
+	mustEqualFile(t, pFix.szDst, pFix.bData)
+	noPartLeft(t, pFix.szDir)
+	if pFix.pBe.i64Written.Load() != g_ciTestSize || len(pFix.pLog.slNotified) != 1 {
+		t.Fatalf("처음부터 보내고 한 번 알려야 함: 쓴 바이트 %d, 알림 %v", pFix.pBe.i64Written.Load(), pFix.pLog.slNotified)
+	}
+}
+
+// 끝 10K 는 같지만 앞쪽이 다르면 마지막 checksum 에서 걸린다: 실패, 임시 파일 삭제, 원래 있던 대상 파일은 그대로.
+func TestResumeChecksumMismatchDeletesPart(t *testing.T) {
+	pFix := newResumeFixture(t, false)
+	mustWrite(t, pFix.szDst, []byte("old target"))
+	if errFirst := pFix.copy(nil); !errors.Is(errFirst, errBroken) {
+		t.Fatalf("처음 전송은 끊겨야 함: %v", errFirst)
+	}
+	pFix.pBe.i64Limit = -1
+	szPart := partsIn(t, pFix.szDir)[0]
+	bPart, _ := os.ReadFile(szPart)
+	bPart[1000] ^= 0xff
+	mustWrite(t, szPart, bPart)
+	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyResume}
+	errSecond := pFix.copy(nil)
+	if errSecond == nil || errors.Is(errSecond, errBroken) || errors.Is(errSecond, ErrResumeLater) {
+		t.Fatalf("checksum 이 다르면 실패해야 함: %v", errSecond)
+	}
+	mustEqualFile(t, pFix.szDst, []byte("old target"))
+	noPartLeft(t, pFix.szDir)
+}
+
+// 서버에서 checksum 을 계산할 수 없으면 묻는다(양쪽 크기 포함). "확인"이면 다시 읽어 비교한다 — 다르면 실패·삭제.
+func TestResumeAsksBeforeReadingBack(t *testing.T) {
+	pFix := newResumeFixture(t, true)
+	pFix.breakOnce(t)
+	bPart, _ := os.ReadFile(pFix.szPart)
+	bPart[1000] ^= 0xff
+	mustWrite(t, pFix.szPart, bPart)
+	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyResume}
+	pFix.pLog.mapReply[G_cszAskVerify] = ResumeReply{Choice: G_cszReplyVerify}
+	if errSecond := pFix.copy(nil); errSecond == nil {
+		t.Fatal("다시 읽어 확인하면 다른 것을 찾아 실패해야 함")
+	}
+	if pFix.pLog.kinds() != G_cszAskResume+","+G_cszAskVerify {
+		t.Fatalf("질문 = %q", pFix.pLog.kinds())
+	}
+	if question := pFix.pLog.slAsked[1]; question.SrcSize != g_ciTestSize || question.DstSize != g_ciTestSize {
+		t.Fatalf("확인 질문의 크기: %+v", question)
+	}
+	noPartLeft(t, pFix.szDir)
+}
+
+// "확인하지 않음"이면 다시 읽지 않고 그대로 완료한다.
+func TestResumeSkipVerifyCompletes(t *testing.T) {
+	pFix := newResumeFixture(t, true)
+	pFix.breakOnce(t)
+	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyResume}
+	pFix.pLog.mapReply[G_cszAskVerify] = ResumeReply{Choice: G_cszReplySkip}
+	if errSecond := pFix.copy(nil); errSecond != nil {
+		t.Fatal(errSecond)
+	}
+	mustEqualFile(t, pFix.szDst, pFix.bData)
+	noPartLeft(t, pFix.szDir)
+}
+
+// 확인 질문을 답 없이 닫으면 완료하지 않고 임시 파일(다 받은 것)을 남긴다.
+func TestResumeVerifyNoAnswerKeepsPart(t *testing.T) {
+	pFix := newResumeFixture(t, true)
+	pFix.breakOnce(t)
+	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyResume}
+	if errSecond := pFix.copy(nil); !errors.Is(errSecond, ErrResumeLater) {
+		t.Fatalf("오류 = %v", errSecond)
+	}
+	if info, errStat := os.Stat(pFix.szPart); errStat != nil || info.Size() != g_ciTestSize {
+		t.Fatalf("다 받은 임시 파일이 남아야 함: %v %v", info, errStat)
+	}
+}
+
+// 서버에서 checksum 을 계산할 수 있으면 확인을 묻지 않는다.
+func TestResumeServerChecksumNoQuestion(t *testing.T) {
+	pFix := newResumeFixture(t, true)
+	pSum := &sumBackend{breakBackend: pFix.pBe}
+	pFix.dstBe = pSum
+	pFix.breakOnce(t)
+	pFix.pLog.mapReply[G_cszAskResume] = ResumeReply{Choice: G_cszReplyResume}
+	if errSecond := pFix.copy(nil); errSecond != nil {
+		t.Fatal(errSecond)
+	}
+	mustEqualFile(t, pFix.szDst, pFix.bData)
+	if pFix.pLog.kinds() != G_cszAskResume || pSum.iCalls.Load() != 1 {
+		t.Fatalf("질문 = %q, 서버 계산 %d번", pFix.pLog.kinds(), pSum.iCalls.Load())
+	}
+}
+
+// 임시 파일이 1MB 이하이면 묻지 않고 처음부터 보낸다.
+func TestResumeSmallPartStartsOver(t *testing.T) {
+	pFix := newResumeFixture(t, false)
+	pFix.pBe.i64Limit = G_ci64ResumeMin + 1
+	if errFirst := pFix.copy(nil); !errors.Is(errFirst, errBroken) {
+		t.Fatalf("처음 전송은 끊겨야 함: %v", errFirst)
+	}
+	szPart := partsIn(t, pFix.szDir)[0]
+	mustWrite(t, szPart, pFix.bData[:G_ci64ResumeMin])
+	pFix.pBe.i64Limit = -1
+	pFix.pBe.i64Written.Store(0)
+	if errSecond := pFix.copy(nil); errSecond != nil {
+		t.Fatal(errSecond)
+	}
+	mustEqualFile(t, pFix.szDst, pFix.bData)
+	if len(pFix.pLog.slAsked) != 0 || pFix.pBe.i64Written.Load() != g_ciTestSize {
+		t.Fatalf("묻지 않고 전체를 써야 함: 질문 %v, 쓴 바이트 %d", pFix.pLog.slAsked, pFix.pBe.i64Written.Load())
+	}
+}
+
+// 조금 쓰다 끊기면(1MB 이하) 임시 파일을 남기지 않는다.
+func TestBreakEarlyLeavesNoPart(t *testing.T) {
+	pFix := newResumeFixture(t, false)
+	pFix.pBe.i64Limit = 4096
+	if errFirst := pFix.copy(nil); !errors.Is(errFirst, errBroken) {
+		t.Fatalf("끊겨야 함: %v", errFirst)
+	}
+	noPartLeft(t, pFix.szDir)
+}
+
+// 원본이 바뀌면(수정 시각) 임시 이름이 달라 예전 임시 파일에 잇지 않는다.
+func TestResumeSourceChangedUsesNewPart(t *testing.T) {
+	pFix := newResumeFixture(t, false)
+	pFix.breakOnce(t)
+	tLater := time.Now().Add(time.Hour)
+	if errTouch := os.Chtimes(pFix.szSrc, tLater, tLater); errTouch != nil {
+		t.Fatal(errTouch)
+	}
+	if errSecond := pFix.copy(nil); errSecond != nil {
+		t.Fatal(errSecond)
+	}
+	mustEqualFile(t, pFix.szDst, pFix.bData)
+	if len(pFix.pLog.slAsked) != 0 || pFix.pBe.i64Written.Load() != g_ciTestSize {
+		t.Fatalf("묻지 않고 전체를 써야 함: 질문 %v, 쓴 바이트 %d", pFix.pLog.slAsked, pFix.pBe.i64Written.Load())
+	}
+}
+
+// 사용자가 취소하면 크기와 상관없이 임시 파일을 지운다.
+func TestCancelDeletesPart(t *testing.T) {
+	pFix := newResumeFixture(t, false)
+	pFix.pBe.i64Limit = -1
+	fnCanceled := func() bool { return pFix.pBe.i64Written.Load() >= g_ciTestBreak }
+	if errRun := pFix.copy(fnCanceled); !errors.Is(errRun, ErrTransferCanceled) {
+		t.Fatalf("오류 = %v", errRun)
+	}
+	noPartLeft(t, pFix.szDir)
+	if _, errStat := os.Stat(pFix.szDst); !errors.Is(errStat, os.ErrNotExist) {
+		t.Fatal("취소한 전송은 대상 파일을 만들지 않아야 함")
+	}
+}
+
+// 실제 SFTP 로: 올리다 끊기고 → 이어 올리고(서버 계산 없음 → 다시 읽어 확인) → 받다 끊기고 → 이어 받는다.
+func TestResumeOverSftp(t *testing.T) {
+	szRemote, szLocal := t.TempDir(), t.TempDir()
+	svc := NewService("s", newPipeClient(t, szRemote), nil, "u@h:22")
+	pBe := &breakBackend{Backend: svc.be, i64Limit: g_ciTestBreak}
+	svc.be = pBe
+	bData := randomBytes(g_ciTestSize)
+	mustWrite(t, filepath.Join(szLocal, "up.bin"), bData)
+	pLog := &askLog{mapReply: map[string]ResumeReply{
+		G_cszAskResume: {Choice: G_cszReplyResume}, G_cszAskVerify: {Choice: G_cszReplyVerify}}}
+
+	if errUp := svc.uploadFile(filepath.Join(szLocal, "up.bin"), "up.bin", &jobCtl{}, pLog.batch(false)); !errors.Is(errUp, errBroken) {
+		t.Fatalf("올리기는 끊겨야 함: %v", errUp)
+	}
+	pBe.i64Limit = -1
+	pBe.i64Written.Store(0)
+	var i64Reported int64
+	pCtl := &jobCtl{fnReport: func(i64Bytes int64) { i64Reported = i64Bytes }}
+	if errUp := svc.uploadFile(filepath.Join(szLocal, "up.bin"), "up.bin", pCtl, pLog.batch(false)); errUp != nil {
+		t.Fatal(errUp)
+	}
+	mustEqualFile(t, filepath.Join(szRemote, "up.bin"), bData)
+	noPartLeft(t, szRemote)
+	if want := int64(g_ciTestSize - g_ciTestBreak + G_ci64ResumeTail); pBe.i64Written.Load() != want || i64Reported != g_ciTestSize {
+		t.Fatalf("이어 올린 바이트 = %d(기대 %d), 진행 = %d", pBe.i64Written.Load(), want, i64Reported)
+	}
+	if pLog.kinds() != G_cszAskResume+","+G_cszAskVerify {
+		t.Fatalf("질문 = %q", pLog.kinds())
+	}
+
+	// 받기: 이 PC 에 2MB 까지만 받은 임시 파일을 만들어 두고 이어 받는다.
+	szDown := filepath.Join(szLocal, "down.bin")
+	infoRemote, errStat := svc.be.Stat("up.bin")
+	if errStat != nil {
+		t.Fatal(errStat)
+	}
+	szPart := resumePartPath(privateLocal{}, szDown, svc.szFsKey, "up.bin", infoRemote)
+	mustWrite(t, szPart, bData[:g_ciTestBreak])
+	pLog.slAsked = nil
+	if errDown := svc.downloadFile("up.bin", szDown, &jobCtl{}, pLog.batch(false)); errDown != nil {
+		t.Fatal(errDown)
+	}
+	mustEqualFile(t, szDown, bData)
+	noPartLeft(t, szLocal)
+	if pLog.kinds() != G_cszAskResume+","+G_cszAskVerify {
+		t.Fatalf("받기 질문 = %q", pLog.kinds())
+	}
+}
+
+// 전송 목록의 취소: 실행 중인 올리기를 멈추고 임시 파일을 지우며, 묶음의 남은 파일은 시작하지 않고 오류 없이 끝난다.
+func TestCancelTransferStopsBatch(t *testing.T) {
+	szRemote, szLocal := t.TempDir(), t.TempDir()
+	var mtxSeen sync.Mutex
+	mapState := map[string]string{}
+	chRunning := make(chan string, 4)
+	fnEmit := func(szEvent string, anyData ...any) {
+		if szEvent != "transfer.update" {
+			return
+		}
+		info := anyData[0].(Transfer)
+		mtxSeen.Lock()
+		szBefore := mapState[info.M_szName]
+		mapState[info.M_szName] = info.M_szState
+		mtxSeen.Unlock()
+		if info.M_szState == "running" && szBefore != "running" {
+			chRunning <- info.M_szId
+		}
+	}
+	svc := NewService("s", newPipeClient(t, szRemote), fnEmit, "u@h:22")
+	pGate := &gateBackend{Backend: svc.be, chFirst: make(chan struct{}), chRelease: make(chan struct{})}
+	svc.be = pGate
+	mustWrite(t, filepath.Join(szLocal, "a.bin"), bytes.Repeat([]byte("0123456789abcdef"), 16*1024))
+	mustWrite(t, filepath.Join(szLocal, "b.bin"), []byte("second"))
+	chDone := make(chan error, 1)
+	var slUploaded []string
+	go func() {
+		slOut, errUp := svc.UploadPaths([]string{filepath.Join(szLocal, "a.bin"), filepath.Join(szLocal, "b.bin")}, "")
+		slUploaded = slOut
+		chDone <- errUp
+	}()
+	szId := <-chRunning
+	<-pGate.chFirst
+	CancelTransfer(szId)
+	close(pGate.chRelease)
+	if errUp := <-chDone; errUp != nil {
+		t.Fatalf("취소는 오류가 아니어야 함: %v", errUp)
+	}
+	mtxSeen.Lock()
+	defer mtxSeen.Unlock()
+	if mapState["a.bin"] != "canceled" || mapState["b.bin"] != "" || len(slUploaded) != 0 {
+		t.Fatalf("상태: %v, 올린 것: %v", mapState, slUploaded)
+	}
+	noPartLeft(t, szRemote)
+	if slEntries, _ := os.ReadDir(szRemote); len(slEntries) != 0 {
+		t.Fatalf("서버에 남은 것이 없어야 함: %v", slEntries)
+	}
+	CancelTransfer(szId) // 끝난 전송은 아무 일도 없다
+}
+
+// 끌어 놓기 복사도 끊기면 임시 파일을 남기고, 다시 놓으면 이어 보낸다.
+func TestCopyJobResumes(t *testing.T) {
+	szLocal, szRemote := t.TempDir(), t.TempDir()
+	bData := randomBytes(g_ciTestSize)
+	mustWrite(t, filepath.Join(szLocal, "big.bin"), bData)
+	svcL := NewLocalService("l", szLocal, nil)
+	svcR := NewService("r", newPipeClient(t, szRemote), nil, "u@r:22")
+	pBe := &breakBackend{Backend: svcR.be, i64Limit: g_ciTestBreak}
+	svcR.be = pBe
+	pLog := &askLog{mapReply: map[string]ResumeReply{
+		G_cszAskResume: {Choice: G_cszReplyResume}, G_cszAskVerify: {Choice: G_cszReplySkip}}}
+	svcR.SetResumeAsk(pLog.batch(false).fnAsk)
+	fnCopy := func() CopyJob {
+		pWatch := newJobWatcher()
+		start, errStart := StartCopy(CopyRequest{Src: svcL, Paths: []string{filepath.Join(szLocal, "big.bin")}, Dst: svcR, DstDir: "", Overwrite: true, Emit: pWatch.emit})
+		if errStart != nil || start.M_szJobId == "" {
+			t.Fatalf("시작 실패: %+v %v", start, errStart)
+		}
+		return pWatch.wait(t)
+	}
+	if job := fnCopy(); job.M_szState != "error" {
+		t.Fatalf("처음은 끊겨야 함: %+v", job)
+	}
+	if len(partsIn(t, szRemote)) != 1 {
+		t.Fatal("끊기면 임시 파일이 남아야 함")
+	}
+	pBe.i64Limit = -1
+	pBe.i64Written.Store(0)
+	if job := fnCopy(); job.M_szState != "done" || job.M_i64Bytes != g_ciTestSize {
+		t.Fatalf("이어 보내 끝나야 함: %+v", job)
+	}
+	mustEqualFile(t, filepath.Join(szRemote, "big.bin"), bData)
+	noPartLeft(t, szRemote)
+	if want := int64(g_ciTestSize - g_ciTestBreak + G_ci64ResumeTail); pBe.i64Written.Load() != want {
+		t.Fatalf("이어 쓴 바이트 = %d, 기대 %d", pBe.i64Written.Load(), want)
+	}
+	if question := pLog.slAsked[0]; question.Multi {
+		t.Fatalf("파일 하나짜리 복사는 Multi 가 아니어야 함: %+v", question)
+	}
+}
+
+// "남은 파일에도 같게 적용"한 답은 같은 묶음에서 다시 묻지 않는다.
+func TestBatchRemembersAnswer(t *testing.T) {
+	pLog := &askLog{mapReply: map[string]ResumeReply{G_cszAskResume: {Choice: G_cszReplyFresh, All: true}, G_cszAskVerify: {Choice: G_cszReplySkip}}}
+	pBatch := pLog.batch(true)
+	for iTry := 0; iTry < 3; iTry++ {
+		if pBatch.decide(G_cszAskResume, "a", 2, 1) != G_cszReplyFresh || pBatch.decide(G_cszAskVerify, "a", 2, 2) != G_cszReplySkip {
+			t.Fatal("답이 달라짐")
+		}
+	}
+	if pLog.kinds() != "resume,verify,verify,verify" {
+		t.Fatalf("질문 = %q", pLog.kinds())
+	}
+	var pNone *transferBatch
+	if pNone.decide(G_cszAskResume, "a", 2, 1) != G_cszReplyFresh || pNone.decide(G_cszAskVerify, "a", 2, 2) != G_cszReplySkip {
+		t.Fatal("물을 곳이 없으면 새로 보내고 확인은 건너뛴다")
+	}
+}
+
+// 서버 checksum: sha256sum·shasum 출력 해석, 한 번 실패하면 그 연결에서는 다시 실행하지 않는다.
+func TestRemoteHash(t *testing.T) {
+	szSum := strings.Repeat("ab", 32)
+	for szOut, szWant := range map[string]string{
+		szSum + "  /tmp/a.bin\n":          szSum,
+		`\` + szSum + "  /tmp/a\\\\b.bin": szSum,
+		strings.ToUpper(szSum) + " *x":    szSum,
+		szSum:                             szSum,
+		"sha256sum: command not found":    "",
+		szSum[:60] + "  x":                "",
+		szSum + "zz":                      "",
+		"":                                "",
+	} {
+		if szGot := parseHashLine(szOut); szGot != szWant {
+			t.Fatalf("parseHashLine(%q) = %q", szOut, szGot)
+		}
+	}
+	var slCommands []string
+	bFail := false
+	pHash := &remoteHash{fnExec: func(szCommand string) ([]byte, error) {
+		slCommands = append(slCommands, szCommand)
+		if bFail {
+			return nil, errors.New("exit status 127")
+		}
+		return []byte(szSum + "  x\n"), nil
+	}}
+	if szGot, bOk := pHash.sum("/data/it's.bin"); !bOk || szGot != szSum {
+		t.Fatalf("sum = %q %v", szGot, bOk)
+	}
+	if !strings.Contains(slCommands[0], `sha256sum '/data/it'\''s.bin'`) || !strings.Contains(slCommands[0], "shasum -a 256") {
+		t.Fatalf("명령: %s", slCommands[0])
+	}
+	if _, bOk := pHash.sum("relative.bin"); bOk || len(slCommands) != 1 {
+		t.Fatal("절대 경로가 아니면 실행하지 않는다")
+	}
+	bFail = true
+	if _, bOk := pHash.sum("/data/a.bin"); bOk {
+		t.Fatal("실패하면 bOk=false")
+	}
+	bFail = false
+	if _, bOk := pHash.sum("/data/a.bin"); bOk || len(slCommands) != 2 {
+		t.Fatalf("한 번 실패한 연결에서는 다시 실행하지 않는다: %d번", len(slCommands))
+	}
+	var pNil *remoteHash
+	if _, bOk := pNil.sum("/a"); bOk {
+		t.Fatal("창구가 없으면 bOk=false")
+	}
+}
+
+// 끌어 놓기 복사로 서버 → 이 PC 를 이어 받는다 (서버 파일을 중간부터 읽는 경로).
+func TestCopyJobResumesDownload(t *testing.T) {
+	szLocal, szRemote := t.TempDir(), t.TempDir()
+	bData := randomBytes(g_ciTestSize)
+	mustWrite(t, filepath.Join(szRemote, "big.bin"), bData)
+	svcL := NewLocalService("l", szLocal, nil)
+	svcR := NewService("r", newPipeClient(t, szRemote), nil, "u@r:22")
+	pBe := &breakBackend{Backend: svcL.be, i64Limit: -1}
+	svcL.be = pBe
+	pLog := &askLog{mapReply: map[string]ResumeReply{
+		G_cszAskResume: {Choice: G_cszReplyResume}, G_cszAskVerify: {Choice: G_cszReplyVerify}}}
+	svcL.SetResumeAsk(pLog.batch(false).fnAsk)
+	infoRemote, errStat := svcR.be.Stat("big.bin")
+	if errStat != nil {
+		t.Fatal(errStat)
+	}
+	szDst := filepath.Join(szLocal, "big.bin")
+	mustWrite(t, resumePartPath(svcL.be, szDst, svcR.szFsKey, "big.bin", infoRemote), bData[:g_ciTestBreak])
+	pWatch := newJobWatcher()
+	start, errStart := StartCopy(CopyRequest{Src: svcR, Paths: []string{"big.bin"}, Dst: svcL, DstDir: szLocal, Overwrite: true, Emit: pWatch.emit})
+	if errStart != nil || start.M_szJobId == "" {
+		t.Fatalf("시작 실패: %+v %v", start, errStart)
+	}
+	if job := pWatch.wait(t); job.M_szState != "done" || job.M_i64Bytes != g_ciTestSize {
+		t.Fatalf("이어 받아 끝나야 함: %+v", job)
+	}
+	mustEqualFile(t, szDst, bData)
+	noPartLeft(t, szLocal)
+	if want := int64(g_ciTestSize - g_ciTestBreak + G_ci64ResumeTail); pBe.i64Written.Load() != want {
+		t.Fatalf("이어 쓴 바이트 = %d, 기대 %d", pBe.i64Written.Load(), want)
+	}
+	if pLog.kinds() != G_cszAskResume+","+G_cszAskVerify {
+		t.Fatalf("질문 = %q", pLog.kinds())
+	}
+}
diff --git a/cli-manager-cr/internal/sftpfs/sftpfs_test.go b/cli-manager-cr/internal/sftpfs/sftpfs_test.go
index e4abe26..12017de 100644
--- a/cli-manager-cr/internal/sftpfs/sftpfs_test.go
+++ b/cli-manager-cr/internal/sftpfs/sftpfs_test.go
@@ -124,8 +124,8 @@ func TestQueueEmitsDoneInOrder(t *testing.T) {
 		}
 	}
 	q := NewQueue("s", emit)
-	chA := q.enqueue(&Transfer{M_szName: "a"}, func(report func(int64)) error { return nil })
-	chB := q.enqueue(&Transfer{M_szName: "b"}, func(report func(int64)) error { return nil })
+	chA := q.enqueue(&Transfer{M_szName: "a"}, func(pCtl *jobCtl) error { return nil })
+	chB := q.enqueue(&Transfer{M_szName: "b"}, func(pCtl *jobCtl) error { return nil })
 	<-chA
 	<-chB
 	mtxEmit.Lock()
diff --git a/cli-manager-cr/internal/sftpfs/transfer.go b/cli-manager-cr/internal/sftpfs/transfer.go
index 3a86db6..cba949f 100644
--- a/cli-manager-cr/internal/sftpfs/transfer.go
+++ b/cli-manager-cr/internal/sftpfs/transfer.go
@@ -2,11 +2,13 @@ package sftpfs
 
 import (
 	"crypto/rand"
+	"errors"
 	"fmt"
 	"io"
 	"os"
 	"path/filepath"
 	"sync"
+	"sync/atomic"
 	"time"
 
 	"github.com/pkg/sftp"
@@ -26,7 +28,8 @@ type Transfer struct {
 	M_szDirection  string `json:"direction"` // upload | download
 	M_i64Bytes     int64  `json:"bytes"`
 	M_i64Total     int64  `json:"total"`
-	M_szState      string `json:"state"` // queued | running | done | error | canceled
+	M_szState      string `json:"state"`           // queued | running | done | error | canceled
+	M_szPhase      string `json:"phase,omitempty"` // verify = 이어 보낸 파일을 확인하는 중 (D176)
 	M_szError      string `json:"error,omitempty"`
 	M_szRemotePath string `json:"remotePath"`
 	M_szLocalPath  string `json:"localPath,omitempty"`
@@ -34,9 +37,50 @@ type Transfer struct {
 
 // job 은 큐에 들어가는 전송 한 건이다.
 type job struct {
-	transfer *Transfer
-	run      func(report func(bytes int64)) error
-	done     chan error
+	transfer  *Transfer
+	run       func(pCtl *jobCtl) error
+	done      chan error
+	pQueue    *Queue
+	bCanceled atomic.Bool
+}
+
+// jobCtl 은 실행 중인 전송이 진행·단계를 알리고 취소를 보는 창구다.
+type jobCtl struct {
+	fnReport   func(i64Bytes int64)
+	fnPhase    func(szPhase string)
+	fnCanceled func() bool
+}
+
+// 취소할 전송을 id 로 찾는다 (대기 중·실행 중인 것만 들어 있다).
+var (
+	g_mtxJobs sync.Mutex
+	g_mapJobs = map[string]*job{}
+)
+
+// CancelTransfer 는 전송 목록의 전송 하나를 취소한다 (D176). 대기 중이면 시작하지 않고, 실행 중이면 멈추고 쓰던 임시 파일을 지운다.
+// 같은 묶음(올리기·받기 한 번)의 남은 파일도 시작하지 않는다. 끝났거나 모르는 id 면 아무 일도 없다.
+func CancelTransfer(szId string) {
+	g_mtxJobs.Lock()
+	pJob := g_mapJobs[szId]
+	g_mtxJobs.Unlock()
+	if pJob == nil {
+		return
+	}
+	pJob.bCanceled.Store(true)
+	pQueue := pJob.pQueue
+	pQueue.mtxData.Lock()
+	bPending := false
+	for iIdx, pWaiting := range pQueue.slPending {
+		if pWaiting == pJob {
+			pQueue.slPending = append(pQueue.slPending[:iIdx], pQueue.slPending[iIdx+1:]...)
+			bPending = true
+			break
+		}
+	}
+	pQueue.mtxData.Unlock()
+	if bPending {
+		pQueue.finishJob(pJob, ErrTransferCanceled)
+	}
 }
 
 // Queue 는 세션 하나의 전송 큐다. 한 번에 하나씩 순서대로 처리한다 (protocols.md §3).
@@ -54,8 +98,11 @@ func NewQueue(szSessionId string, emit EmitFunc) *Queue {
 }
 
 // enqueue 는 작업을 넣고 완료 채널을 돌려준다.
-func (pQueue *Queue) enqueue(pTransfer *Transfer, fnRun func(report func(int64)) error) chan error {
-	pJob := &job{transfer: pTransfer, run: fnRun, done: make(chan error, 1)}
+func (pQueue *Queue) enqueue(pTransfer *Transfer, fnRun func(pCtl *jobCtl) error) chan error {
+	pJob := &job{transfer: pTransfer, run: fnRun, done: make(chan error, 1), pQueue: pQueue}
+	g_mtxJobs.Lock()
+	g_mapJobs[pTransfer.M_szId] = pJob
+	g_mtxJobs.Unlock()
 	// 큐에 들어간 전송은 대기 중(queued)이다 (spec/ui/sftp-snippets.md).
 	if pTransfer.M_szState == "" {
 		pTransfer.M_szState = "queued"
@@ -92,22 +139,43 @@ func (pQueue *Queue) runJob(pJob *job) {
 	pTransfer.M_szState = "running"
 	pQueue.emitTransfer(pTransfer)
 	tLast := time.Now()
-	errRun := pJob.run(func(iBytes int64) {
-		pTransfer.M_i64Bytes = iBytes
-		if time.Since(tLast) >= G_cdurProgressInterval {
-			tLast = time.Now()
+	errRun := pJob.run(&jobCtl{
+		fnReport: func(iBytes int64) {
+			pTransfer.M_i64Bytes = iBytes
+			if time.Since(tLast) >= G_cdurProgressInterval {
+				tLast = time.Now()
+				pQueue.emitTransfer(pTransfer)
+			}
+		},
+		fnPhase: func(szPhase string) {
+			pTransfer.M_szPhase = szPhase
 			pQueue.emitTransfer(pTransfer)
-		}
+		},
+		fnCanceled: pJob.bCanceled.Load,
 	})
-	if errRun != nil {
+	pQueue.finishJob(pJob, errRun)
+}
+
+// finishJob 은 전송의 끝 상태(done·error·canceled)를 알리고 기다리는 쪽에 결과를 넘긴다.
+func (pQueue *Queue) finishJob(pJob *job, errRun error) {
+	pTransfer := pJob.transfer
+	pTransfer.M_szPhase = ""
+	switch {
+	case errors.Is(errRun, ErrTransferCanceled) || (errRun != nil && pJob.bCanceled.Load()):
+		pTransfer.M_szState = "canceled"
+		errRun = ErrTransferCanceled
+	case errRun != nil:
 		pTransfer.M_szState = "error"
 		pTransfer.M_szError = errRun.Error()
-	} else {
+	default:
 		pTransfer.M_szState = "done"
 		if pTransfer.M_i64Total > 0 {
 			pTransfer.M_i64Bytes = pTransfer.M_i64Total
 		}
 	}
+	g_mtxJobs.Lock()
+	delete(g_mapJobs, pTransfer.M_szId)
+	g_mtxJobs.Unlock()
 	pQueue.emitTransfer(pTransfer)
 	pJob.done <- errRun
 }
@@ -136,6 +204,38 @@ type Service struct {
 	szFsKey string
 	// mtxCopy 는 이 세션이 걸린 끌어 놓기 복사 작업을 하나씩 돌린다 (file-panel.md §2.5).
 	mtxCopy sync.Mutex
+	// fnAsk 는 이어 보내기 질문을 사용자에게 묻는 함수다 (없으면 이어 보내지 않는다, D176).
+	fnAsk ResumeAskFunc
+}
+
+// SetResumeAsk 는 이어 보내기 질문 창구를 정한다.
+func (pService *Service) SetResumeAsk(fnAsk ResumeAskFunc) { pService.fnAsk = fnAsk }
+
+// SetExec 는 서버에서 명령을 실행하는 함수를 정한다 (이어 보낸 파일의 checksum 을 서버에서 계산하는 데 쓴다, D176).
+func (pService *Service) SetExec(fnExec func(szCommand string) ([]byte, error)) {
+	if be, bSftp := pService.be.(sftpBackend); bSftp && be.pHash != nil {
+		be.pHash.mtxData.Lock()
+		be.pHash.fnExec = fnExec
+		be.pHash.mtxData.Unlock()
+	}
+}
+
+// newBatch 는 한 번에 시작한 전송 묶음의 이어 보내기 상태를 만든다.
+func (pService *Service) newBatch(bMulti bool) *transferBatch {
+	return &transferBatch{fnAsk: pService.fnAsk, szSession: pService.SessionId(), bMulti: bMulti, fnNotify: func(szText string) {
+		if pService.Queue.emit != nil {
+			pService.Queue.emit("toast", map[string]any{"kind": "info", "text": szText})
+		}
+	}}
+}
+
+// manyFiles 는 경로들이 파일 하나가 아닌지(여러 개이거나 폴더가 있는지) 본다.
+func manyFiles(be Backend, slPaths []string) bool {
+	if len(slPaths) != 1 {
+		return true
+	}
+	info, errStat := be.Stat(slPaths[0])
+	return errStat == nil && info.IsDir()
 }
 
 // NewService 는 sftp 클라이언트와 세션 큐로 기능 묶음을 만든다. szTarget 은 접속 대상(사용자@호스트:포트)이다.
@@ -154,15 +254,20 @@ func NewLocalService(szSessionId string, szStart string, emit EmitFunc) *Service
 func (pService *Service) SessionId() string { return pService.Queue.szSession }
 
 // UploadPaths 는 로컬 파일·폴더를 원격 폴더 아래로 올린다. 한 파일이라도 실패하면 거기서 오류로 끝낸다.
+// 사용자가 전송을 취소하면 남은 파일을 올리지 않고 오류 없이 끝낸다 (D176).
 // 반환은 올린 원격 경로 배열이다.
 func (pService *Service) UploadPaths(slLocal []string, szRemoteDir string) ([]string, error) {
 	var slOut []string
+	pBatch := pService.newBatch(manyFiles(LocalBackend{}, slLocal))
 	for _, szLocal := range slLocal {
 		szRemote, errPlan := planTarget(LocalBackend{}, "local", szLocal, pService.be, pService.szFsKey, szRemoteDir)
 		if errPlan != nil {
 			return slOut, errPlan
 		}
-		if errBuild := pService.uploadOne(szLocal, szRemote, &slOut); errBuild != nil {
+		if errBuild := pService.uploadOne(szLocal, szRemote, &slOut, pBatch); errBuild != nil {
+			if errors.Is(errBuild, ErrTransferCanceled) {
+				return slOut, nil
+			}
 			return slOut, errBuild
 		}
 	}
@@ -170,7 +275,7 @@ func (pService *Service) UploadPaths(slLocal []string, szRemoteDir string) ([]st
 }
 
 // uploadOne 은 파일이면 작업 하나를, 폴더면 원격 폴더를 만들고 안을 재귀로 올린다.
-func (pService *Service) uploadOne(szLocal string, szRemote string, pslOut *[]string) error {
+func (pService *Service) uploadOne(szLocal string, szRemote string, pslOut *[]string, pBatch *transferBatch) error {
 	info, errStat := os.Stat(szLocal)
 	if errStat != nil {
 		return errStat
@@ -184,7 +289,7 @@ func (pService *Service) uploadOne(szLocal string, szRemote string, pslOut *[]st
 			return errRead
 		}
 		for _, entry := range entries {
-			if errChild := pService.uploadOne(filepath.Join(szLocal, entry.Name()), pService.be.Join(szRemote, entry.Name()), pslOut); errChild != nil {
+			if errChild := pService.uploadOne(filepath.Join(szLocal, entry.Name()), pService.be.Join(szRemote, entry.Name()), pslOut, pBatch); errChild != nil {
 				return errChild
 			}
 		}
@@ -192,8 +297,8 @@ func (pService *Service) uploadOne(szLocal string, szRemote string, pslOut *[]st
 	}
 	pTransfer := &Transfer{M_szId: newTransferId(), M_szSessionId: pService.Queue.szSession, M_szName: info.Name(),
 		M_szDirection: "upload", M_i64Total: info.Size(), M_szRemotePath: szRemote, M_szLocalPath: szLocal}
-	errRun := <-pService.Queue.enqueue(pTransfer, func(report func(int64)) error {
-		return pService.uploadFile(szLocal, szRemote, report)
+	errRun := <-pService.Queue.enqueue(pTransfer, func(pCtl *jobCtl) error {
+		return pService.uploadFile(szLocal, szRemote, pCtl, pBatch)
 	})
 	if errRun != nil {
 		return errRun
@@ -202,28 +307,41 @@ func (pService *Service) uploadOne(szLocal string, szRemote string, pslOut *[]st
 	return nil
 }
 
-// uploadFile 은 로컬 파일 하나를 원격에 쓴다.
-func (pService *Service) uploadFile(szLocal string, szRemote string, report func(int64)) error {
-	src, errOpen := os.Open(szLocal)
-	if errOpen != nil {
-		return errOpen
+// uploadFile 은 로컬 파일 하나를 원격에 쓴다. 끊겨서 남은 임시 파일이 있으면 이어 쓴다 (D176).
+func (pService *Service) uploadFile(szLocal string, szRemote string, pCtl *jobCtl, pBatch *transferBatch) error {
+	return queueCopy(LocalBackend{}, szLocal, "local", pService.be, szRemote, pService.szFsKey, pCtl, pBatch).run()
+}
+
+// queueCopy 는 전송 큐의 파일 하나를 옮기는 전송을 만든다 (진행·단계·취소는 pCtl 로).
+func queueCopy(srcBe Backend, szSrc string, szSrcKey string, dstBe Backend, szDst string, szDstKey string, pCtl *jobCtl, pBatch *transferBatch) resumeCopy {
+	pReader := &progressReader{report: pCtl.fnReport, canceled: pCtl.fnCanceled}
+	return resumeCopy{
+		srcBe: srcBe, szSrc: szSrc, szSrcKey: szSrcKey, dstBe: dstBe, szDst: szDst, szDstKey: szDstKey, pBatch: pBatch,
+		errCanceled: ErrTransferCanceled, fnCanceled: pCtl.fnCanceled, fnPhase: pCtl.fnPhase,
+		fnSkip: func(i64Bytes int64) {
+			pReader.n = i64Bytes
+			if pCtl.fnReport != nil {
+				pCtl.fnReport(i64Bytes)
+			}
+		},
+		fnCopy: func(dst io.Writer, src io.Reader) error {
+			pReader.r = src
+			_, errCopy := io.Copy(dst, pReader)
+			return errCopy
+		},
 	}
-	defer src.Close()
-	return writeReplace(pService.be, szRemote, func(dst io.Writer) error {
-		_, errCopy := io.Copy(dst, &progressReader{r: src, report: report})
-		return errCopy
-	})
 }
 
 // DownloadPaths 는 원격 파일·폴더를 로컬 폴더 아래로 받는다. 개별 파일 실패는 그 항목에만 표시하고 계속한다.
 // 반환은 저장한 로컬 폴더 경로다.
 func (pService *Service) DownloadPaths(slRemote []string, szLocalDir string) (string, error) {
+	pBatch := pService.newBatch(manyFiles(pService.be, slRemote))
 	for _, szRemote := range slRemote {
 		szLocal, errPlan := planTarget(pService.be, pService.szFsKey, szRemote, LocalBackend{}, "local", szLocalDir)
 		if errPlan != nil {
 			return szLocalDir, errPlan
 		}
-		if errBuild := pService.downloadOne(szRemote, szLocal); errBuild != nil {
+		if errBuild := pService.downloadOne(szRemote, szLocal, pBatch); errBuild != nil {
 			return szLocalDir, errBuild
 		}
 	}
@@ -231,7 +349,11 @@ func (pService *Service) DownloadPaths(slRemote []string, szLocalDir string) (st
 }
 
 // downloadOne 은 원격 파일이면 작업 하나를, 폴더면 로컬 폴더를 만들고 재귀로 받는다.
-func (pService *Service) downloadOne(szRemote string, szLocal string) error {
+// 사용자가 전송을 취소한 뒤에는 묶음의 남은 파일을 시작하지 않는다 (D176).
+func (pService *Service) downloadOne(szRemote string, szLocal string, pBatch *transferBatch) error {
+	if pBatch.bStop.Load() {
+		return nil
+	}
 	info, errStat := pService.be.Stat(szRemote)
 	if errStat != nil {
 		return errStat
@@ -245,44 +367,57 @@ func (pService *Service) downloadOne(szRemote string, szLocal string) error {
 			return errRead
 		}
 		for _, child := range infos {
-			_ = pService.downloadOne(pService.be.Join(szRemote, child.Name()), filepath.Join(szLocal, child.Name()))
+			_ = pService.downloadOne(pService.be.Join(szRemote, child.Name()), filepath.Join(szLocal, child.Name()), pBatch)
 		}
 		return nil
 	}
 	pTransfer := &Transfer{M_szId: newTransferId(), M_szSessionId: pService.Queue.szSession, M_szName: info.Name(),
 		M_szDirection: "download", M_i64Total: info.Size(), M_szRemotePath: szRemote, M_szLocalPath: szLocal}
 	// 다운로드는 개별 실패를 항목에만 남기고 계속한다.
-	<-pService.Queue.enqueue(pTransfer, func(report func(int64)) error {
-		return pService.downloadFile(szRemote, szLocal, report)
+	errRun := <-pService.Queue.enqueue(pTransfer, func(pCtl *jobCtl) error {
+		return pService.downloadFile(szRemote, szLocal, pCtl, pBatch)
 	})
+	if errors.Is(errRun, ErrTransferCanceled) {
+		pBatch.bStop.Store(true)
+	}
 	return nil
 }
 
-// downloadFile 은 원격 파일 하나를 로컬에 쓴다.
-func (pService *Service) downloadFile(szRemote string, szLocal string, report func(int64)) error {
-	src, errOpen := pService.be.OpenRead(szRemote)
-	if errOpen != nil {
-		return errOpen
-	}
-	defer src.Close()
+// downloadFile 은 원격 파일 하나를 로컬에 쓴다. 끊겨서 남은 임시 파일이 있으면 이어 쓴다 (D176).
+func (pService *Service) downloadFile(szRemote string, szLocal string, pCtl *jobCtl, pBatch *transferBatch) error {
 	if errMkdir := os.MkdirAll(filepath.Dir(szLocal), 0o700); errMkdir != nil {
 		return errMkdir
 	}
 	// 새 파일은 소유자 전용(0600)으로 만든다.
-	return writeReplace(privateLocal{}, szLocal, func(dst io.Writer) error {
-		_, errCopy := io.Copy(dst, &progressReader{r: src, report: report})
+	return queueCopy(pService.be, szRemote, pService.szFsKey, privateLocal{}, szLocal, "local", pCtl, pBatch).run()
+}
+
+// copyPlain 은 이어 보내지 않는 파일 하나 전송이다 (편집용 임시 사본, 붙여넣기용 dt- 이름 — 다시 보내면 이름이 달라 이을 수 없다).
+// 실패하면 임시 파일을 지운다.
+func copyPlain(srcBe Backend, szSrc string, dstBe Backend, szDst string) error {
+	src, errOpen := srcBe.OpenRead(szSrc)
+	if errOpen != nil {
+		return errOpen
+	}
+	defer src.Close()
+	return writeReplace(dstBe, szDst, func(dst io.Writer) error {
+		_, errCopy := io.Copy(dst, src)
 		return errCopy
 	})
 }
 
-// progressReader 는 읽은 바이트를 누적해 알린다.
+// progressReader 는 읽은 바이트를 누적해 알리고, 취소되면 멈춘다.
 type progressReader struct {
-	r      io.Reader
-	n      int64
-	report func(int64)
+	r        io.Reader
+	n        int64
+	report   func(int64)
+	canceled func() bool
 }
 
 func (pReader *progressReader) Read(bBuf []byte) (int, error) {
+	if pReader.canceled != nil && pReader.canceled() {
+		return 0, ErrTransferCanceled
+	}
 	nRead, errRead := pReader.r.Read(bBuf)
 	pReader.n += int64(nRead)
 	if nRead > 0 && pReader.report != nil {
diff --git a/cli-manager-cr/internal/sshconn/sftp.go b/cli-manager-cr/internal/sshconn/sftp.go
index 663f609..39646ee 100644
--- a/cli-manager-cr/internal/sshconn/sftp.go
+++ b/cli-manager-cr/internal/sshconn/sftp.go
@@ -30,6 +30,8 @@ func (pConn *Conn) SftpClient() (*sftp.Client, error) {
 		_ = session.Close()
 		return nil, errSub
 	}
+	// 옵션 없이 만든다 — 쓰기는 조각마다 응답을 받고 다음을 보내므로, 끊긴 파일은 앞에서부터 빈 곳 없이 차 있다.
+	// 이어 보내기(D176)가 "남은 크기 = 받은 양"으로 보는 근거다. sftp.UseConcurrentWrites 를 켜면 이 전제가 깨진다.
 	client, errClient := sftp.NewClientPipe(stdout, stdin)
 	if errClient != nil {
 		_ = session.Close()
@@ -38,3 +40,14 @@ func (pConn *Conn) SftpClient() (*sftp.Client, error) {
 	pConn.sftpClient = client
 	return client, nil
 }
+
+// Output 은 이 연결에서 명령 하나를 실행하고 표준 출력을 돌려준다 (셸을 쓰는 터미널 채널과 별개의 exec 채널).
+// 이어 보낸 파일의 checksum 을 서버에서 계산하는 데 쓴다 (protocols.md §3 "이어 보내기", D176).
+func (pConn *Conn) Output(szCommand string) ([]byte, error) {
+	session, errSession := pConn.Client.NewSession()
+	if errSession != nil {
+		return nil, errSession
+	}
+	defer session.Close()
+	return session.Output(szCommand)
+}
diff --git a/cli-manager-cr/locales/de.json b/cli-manager-cr/locales/de.json
index 4f955c8..e06f9f0 100644
--- a/cli-manager-cr/locales/de.json
+++ b/cli-manager-cr/locales/de.json
@@ -411,6 +411,7 @@
   "cj.download": "Download in temporären Ordner",
   "cj.upload": "Upload zum Ziel",
   "cj.copy": "Wird kopiert",
+  "cj.verify": "Fortgesetzte Datei wird geprüft",
   "cj.list": "Übertragungen",
   "cj.running": "{count} Kopien laufen",
   "cj.allDone": "Kopieren abgeschlossen",
@@ -470,6 +471,19 @@
   "sftp.dropUpload": "Hier ablegen, um nach {dir} hochzuladen",
   "sftp.transfers": "Übertragungen",
   "sftp.clearList": "Leeren",
+  "sftp.verifying": "Wird geprüft",
+  "resume.title": "Übertragung fortsetzen",
+  "resume.body": "Eine unvollständig übertragene Datei ist noch vorhanden: {name}",
+  "resume.sizes": "Sendeseite {src} · Empfangsseite {dst}",
+  "resume.ask": "An der Abbruchstelle fortsetzen oder löschen und neu beginnen?",
+  "resume.continue": "Fortsetzen",
+  "resume.fresh": "Löschen und neu beginnen",
+  "resume.all": "Für die übrigen Dateien ebenso verfahren",
+  "verify.title": "Fortgesetzte Datei prüfen",
+  "verify.body": "Die fortgesetzte Übertragung ist abgeschlossen: {name}",
+  "verify.detail": "Der Server kann keine Prüfsumme berechnen. Zum Prüfen muss die ganze Datei erneut gelesen werden, das dauert. Prüfsumme prüfen?",
+  "verify.yes": "Prüfsumme prüfen",
+  "verify.no": "Nicht prüfen",
   "common.error": "Fehler",
   "folder.edit": "Ordner bearbeiten",
   "folder.namePlaceholder": "z. B. Acme GmbH",
@@ -837,6 +851,11 @@
   "be.copy.nothing": "Nichts zu kopieren",
   "be.copy.noDest": "Zielordner existiert nicht: {dir}",
   "be.copy.tempDir": "Temporärer Ordner kann nicht erstellt werden ({dir})",
+  "be.transfer.canceled": "Übertragung abgebrochen",
+  "be.resume.later": "Angehalten, weil nicht entschieden wurde, ob fortgesetzt wird. Die unvollständige Datei wurde behalten",
+  "be.resume.tailDiff": "Das Ende der unvollständigen Datei weicht von der Quelle ab, die Übertragung beginnt von vorn: {name}",
+  "be.resume.sizeDiff": "Die fortgesetzte Datei hat eine andere Größe als die Quelle (Sendeseite {src}, Empfangsseite {dst} Bytes). Die empfangene Datei wurde gelöscht: {name}",
+  "be.resume.hashDiff": "Die Prüfsumme der fortgesetzten Datei weicht von der Quelle ab. Die empfangene Datei wurde gelöscht: {name}",
   "be.copy.intoSelf": "Ein Ordner kann nicht in sich selbst kopiert werden: {name}",
   "be.edit.uploadFailed": "Upload fehlgeschlagen: {error}",
   "be.edit.uploaded": "{name} gespeichert → auf den Server hochgeladen",
diff --git a/cli-manager-cr/locales/en.json b/cli-manager-cr/locales/en.json
index fe3a7a3..7ca0256 100644
--- a/cli-manager-cr/locales/en.json
+++ b/cli-manager-cr/locales/en.json
@@ -411,6 +411,7 @@
   "cj.download": "Downloading to temp folder",
   "cj.upload": "Uploading to destination",
   "cj.copy": "Copying",
+  "cj.verify": "Verifying resumed file",
   "cj.list": "Transfers",
   "cj.running": "{count} copies in progress",
   "cj.allDone": "Copy complete",
@@ -470,6 +471,19 @@
   "sftp.dropUpload": "Drop here to upload to {dir}",
   "sftp.transfers": "Transfers",
   "sftp.clearList": "Clear",
+  "sftp.verifying": "Verifying",
+  "resume.title": "Resume transfer",
+  "resume.body": "A partly transferred file was left behind: {name}",
+  "resume.sizes": "Sending side {src} · Receiving side {dst}",
+  "resume.ask": "Resume from where it stopped, or delete it and start over?",
+  "resume.continue": "Resume",
+  "resume.fresh": "Delete and start over",
+  "resume.all": "Do the same for the remaining files",
+  "verify.title": "Verify resumed file",
+  "verify.body": "The resumed transfer has finished: {name}",
+  "verify.detail": "The server cannot calculate a checksum. Verifying means reading the whole file again, which takes time. Verify the checksum?",
+  "verify.yes": "Verify checksum",
+  "verify.no": "Do not verify",
   "common.error": "Error",
   "folder.edit": "Edit folder",
   "folder.namePlaceholder": "e.g. Acme Corp",
@@ -837,6 +851,11 @@
   "be.copy.nothing": "Nothing to copy",
   "be.copy.noDest": "Destination folder does not exist: {dir}",
   "be.copy.tempDir": "Cannot create the temp folder ({dir})",
+  "be.transfer.canceled": "Transfer canceled",
+  "be.resume.later": "Stopped because no choice was made about resuming. The partial file was kept",
+  "be.resume.tailDiff": "The end of the partial file differs from the source, so the transfer starts over: {name}",
+  "be.resume.sizeDiff": "The resumed file is not the same size as the source (sending side {src}, receiving side {dst} bytes). The received file was deleted: {name}",
+  "be.resume.hashDiff": "The checksum of the resumed file differs from the source. The received file was deleted: {name}",
   "be.copy.intoSelf": "Cannot copy a folder into itself: {name}",
   "be.edit.uploadFailed": "Upload failed: {error}",
   "be.edit.uploaded": "{name} saved → uploaded to the server",
diff --git a/cli-manager-cr/locales/es.json b/cli-manager-cr/locales/es.json
index 8d45375..8438e8f 100644
--- a/cli-manager-cr/locales/es.json
+++ b/cli-manager-cr/locales/es.json
@@ -411,6 +411,7 @@
   "cj.download": "Descargando a la carpeta temporal",
   "cj.upload": "Subiendo al destino",
   "cj.copy": "Copiando",
+  "cj.verify": "Verificando el archivo reanudado",
   "cj.list": "Transferencias",
   "cj.running": "{count} copias en curso",
   "cj.allDone": "Copia completada",
@@ -470,6 +471,19 @@
   "sftp.dropUpload": "Suelte aquí para subir a {dir}",
   "sftp.transfers": "Transferencias",
   "sftp.clearList": "Borrar",
+  "sftp.verifying": "Verificando",
+  "resume.title": "Reanudar transferencia",
+  "resume.body": "Quedó un archivo transferido a medias: {name}",
+  "resume.sizes": "Lado de envío {src} · Lado de recepción {dst}",
+  "resume.ask": "¿Reanudar desde donde se detuvo o eliminarlo y empezar de nuevo?",
+  "resume.continue": "Reanudar",
+  "resume.fresh": "Eliminar y empezar de nuevo",
+  "resume.all": "Hacer lo mismo con los archivos restantes",
+  "verify.title": "Verificar el archivo reanudado",
+  "verify.body": "La transferencia reanudada ha terminado: {name}",
+  "verify.detail": "El servidor no puede calcular una suma de comprobación. Para verificar hay que leer de nuevo todo el archivo, lo que lleva tiempo. ¿Verificar la suma de comprobación?",
+  "verify.yes": "Verificar suma de comprobación",
+  "verify.no": "No verificar",
   "common.error": "Error",
   "folder.edit": "Editar carpeta",
   "folder.namePlaceholder": "p. ej., Acme S.A.",
@@ -837,6 +851,11 @@
   "be.copy.nothing": "No hay nada que copiar",
   "be.copy.noDest": "La carpeta de destino no existe: {dir}",
   "be.copy.tempDir": "No se puede crear la carpeta temporal ({dir})",
+  "be.transfer.canceled": "Transferencia cancelada",
+  "be.resume.later": "Detenido porque no se eligió si reanudar. Se conservó el archivo parcial",
+  "be.resume.tailDiff": "El final del archivo parcial difiere del original, la transferencia empieza de nuevo: {name}",
+  "be.resume.sizeDiff": "El archivo reanudado no tiene el mismo tamaño que el original (lado de envío {src}, lado de recepción {dst} bytes). Se eliminó el archivo recibido: {name}",
+  "be.resume.hashDiff": "La suma de comprobación del archivo reanudado difiere del original. Se eliminó el archivo recibido: {name}",
   "be.copy.intoSelf": "No se puede copiar una carpeta dentro de sí misma: {name}",
   "be.edit.uploadFailed": "Error en la subida: {error}",
   "be.edit.uploaded": "{name} guardado → subido al servidor",
diff --git a/cli-manager-cr/locales/fr.json b/cli-manager-cr/locales/fr.json
index 3547a68..0d6f661 100644
--- a/cli-manager-cr/locales/fr.json
+++ b/cli-manager-cr/locales/fr.json
@@ -411,6 +411,7 @@
   "cj.download": "Réception dans le dossier temporaire",
   "cj.upload": "Envoi vers la destination",
   "cj.copy": "Copie en cours",
+  "cj.verify": "Vérification du fichier repris",
   "cj.list": "Transferts",
   "cj.running": "{count} copies en cours",
   "cj.allDone": "Copie terminée",
@@ -470,6 +471,19 @@
   "sftp.dropUpload": "Déposez ici pour envoyer dans {dir}",
   "sftp.transfers": "Transferts",
   "sftp.clearList": "Effacer",
+  "sftp.verifying": "Vérification",
+  "resume.title": "Reprendre le transfert",
+  "resume.body": "Un fichier partiellement transféré est resté : {name}",
+  "resume.sizes": "Côté envoi {src} · Côté réception {dst}",
+  "resume.ask": "Reprendre là où le transfert s’est arrêté, ou supprimer et recommencer ?",
+  "resume.continue": "Reprendre",
+  "resume.fresh": "Supprimer et recommencer",
+  "resume.all": "Faire de même pour les fichiers restants",
+  "verify.title": "Vérifier le fichier repris",
+  "verify.body": "Le transfert repris est terminé : {name}",
+  "verify.detail": "Le serveur ne peut pas calculer de somme de contrôle. La vérification oblige à relire tout le fichier, ce qui prend du temps. Vérifier la somme de contrôle ?",
+  "verify.yes": "Vérifier la somme de contrôle",
+  "verify.no": "Ne pas vérifier",
   "common.error": "Erreur",
   "folder.edit": "Modifier le dossier",
   "folder.namePlaceholder": "ex. Acme SA",
@@ -837,6 +851,11 @@
   "be.copy.nothing": "Rien à copier",
   "be.copy.noDest": "Le dossier de destination n’existe pas : {dir}",
   "be.copy.tempDir": "Impossible de créer le dossier temporaire ({dir})",
+  "be.transfer.canceled": "Transfert annulé",
+  "be.resume.later": "Arrêté, car aucun choix n’a été fait pour la reprise. Le fichier partiel a été conservé",
+  "be.resume.tailDiff": "La fin du fichier partiel diffère de la source, le transfert recommence depuis le début : {name}",
+  "be.resume.sizeDiff": "Le fichier repris n’a pas la même taille que la source (côté envoi {src}, côté réception {dst} octets). Le fichier reçu a été supprimé : {name}",
+  "be.resume.hashDiff": "La somme de contrôle du fichier repris diffère de la source. Le fichier reçu a été supprimé : {name}",
   "be.copy.intoSelf": "Impossible de copier un dossier dans lui-même : {name}",
   "be.edit.uploadFailed": "Échec de l’envoi : {error}",
   "be.edit.uploaded": "{name} enregistré → envoyé au serveur",
diff --git a/cli-manager-cr/locales/help/en.md b/cli-manager-cr/locales/help/en.md
index 145abf6..32084fe 100644
--- a/cli-manager-cr/locales/help/en.md
+++ b/cli-manager-cr/locales/help/en.md
@@ -203,6 +203,16 @@ In the right-click menu of a serial pane (while connected).
    - [Move terminal to this folder]: `cd` to the folder you are viewing
 3. **Server-to-server copy**: drag files from one server tab to another; progress appears in the copy list at the bottom.
 4. While transferring, files are written under a temporary name `name.dtpart-xxxxxxxx` and renamed when done, so an interrupted transfer leaves the original file intact.
+5. **[Cancel]** in the transfer list stops an upload or download. The temporary file is deleted and the remaining files started with it are not sent.
+
+### Resuming a transfer
+If the connection drops during a transfer, the temporary file (`.dtpart-`) is kept. **Send the same file to the same place again** and a dialog asks what to do.
+
+- **[Resume]**: continues from where it stopped. The end of the partial file is first compared with the source; if it differs, the transfer starts over.
+- **[Delete and start over]**: deletes the partial file and sends everything again.
+- A resumed file is checked against the source (checksum) when it finishes. If it differs, the transfer fails and the received file is deleted.
+- If the server cannot calculate a checksum (SFTP-only accounts and the like), you are asked whether to verify. Verifying reads the whole file again, so it takes time.
+- If the partial file is 1 MB or smaller, or the source has changed, the transfer starts over without asking. Server-to-server copies are not resumed.
 
 ## ZMODEM (sz · rz) {#zmodem}
 
diff --git a/cli-manager-cr/locales/help/ko.md b/cli-manager-cr/locales/help/ko.md
index 38070a0..cb982f2 100644
--- a/cli-manager-cr/locales/help/ko.md
+++ b/cli-manager-cr/locales/help/ko.md
@@ -203,6 +203,16 @@ DariTerm 은 한 번에 하나만 실행됩니다. 이미 떠 있을 때 다시
    - [터미널을 이 폴더로 이동]: 지금 폴더로 `cd`
 3. **서버에서 서버로 복사**: 한 탭의 파일을 다른 서버 탭으로 끌어 놓으면 창 아래 복사 목록에 진행이 보입니다.
 4. 전송 중에는 `이름.dtpart-xxxxxxxx` 임시 이름에 쓰고 끝나야 원래 이름으로 바꿉니다. 끊기면 원래 파일은 그대로 남습니다.
+5. 전송 목록의 **[취소]** 로 올리기·받기를 멈출 수 있습니다. 취소하면 쓰던 임시 파일은 지워지고, 함께 시작한 남은 파일도 보내지 않습니다.
+
+### 이어서 전송
+연결이 끊겨 전송이 중단되면 임시 파일(`.dtpart-`)이 남습니다. **같은 파일을 같은 곳에 다시 보내면** 창이 떠서 묻습니다.
+
+- **[이어서 전송]**: 남은 데서부터 이어 보냅니다. 남은 파일의 끝부분이 원본과 같은지 먼저 확인하고, 다르면 처음부터 다시 보냅니다.
+- **[지우고 새로 전송]**: 남은 파일을 지우고 처음부터 보냅니다.
+- 이어 보낸 파일은 끝난 뒤 원본과 같은지(checksum) 확인합니다. 다르면 전송 실패로 처리하고 받은 파일을 지웁니다.
+- 서버에서 checksum 을 계산할 수 없으면(SFTP 전용 계정 등) 확인할지 묻습니다. 확인하면 파일 전체를 다시 읽으므로 시간이 걸립니다.
+- 남은 파일이 1MB 이하이거나 원본이 바뀌었으면 묻지 않고 처음부터 보냅니다. 서버에서 서버로 복사는 이어 보내지 않습니다.
 
 ## ZMODEM (sz · rz) {#zmodem}
 
diff --git a/cli-manager-cr/locales/ja.json b/cli-manager-cr/locales/ja.json
index 8c5cf6b..2756625 100644
--- a/cli-manager-cr/locales/ja.json
+++ b/cli-manager-cr/locales/ja.json
@@ -411,6 +411,7 @@
   "cj.download": "一時フォルダーへ受信中",
   "cj.upload": "転送先へ送信中",
   "cj.copy": "コピー中",
+  "cj.verify": "再開したファイルを確認中",
   "cj.list": "転送一覧",
   "cj.running": "コピー {count} 件を実行中",
   "cj.allDone": "コピー完了",
@@ -470,6 +471,19 @@
   "sftp.dropUpload": "ここにドロップすると {dir} へアップロード",
   "sftp.transfers": "転送",
   "sftp.clearList": "消去",
+  "sftp.verifying": "確認中",
+  "resume.title": "転送の再開",
+  "resume.body": "転送が中断されたファイルが残っています: {name}",
+  "resume.sizes": "送信側 {src} · 受信側 {dst}",
+  "resume.ask": "続きから転送しますか、削除して最初から転送し直しますか?",
+  "resume.continue": "続きから転送",
+  "resume.fresh": "削除して最初から",
+  "resume.all": "残りのファイルにも同じように適用",
+  "verify.title": "再開したファイルの確認",
+  "verify.body": "再開した転送が完了しました: {name}",
+  "verify.detail": "サーバーでチェックサムを計算できません。確認するにはファイル全体を読み直すため時間がかかります。チェックサムを確認しますか?",
+  "verify.yes": "チェックサムを確認",
+  "verify.no": "確認しない",
   "common.error": "エラー",
   "folder.edit": "フォルダーを編集",
   "folder.namePlaceholder": "例: Acme 株式会社",
@@ -837,6 +851,11 @@
   "be.copy.nothing": "コピーする項目がありません",
   "be.copy.noDest": "転送先フォルダーがありません: {dir}",
   "be.copy.tempDir": "一時フォルダーを作成できません（{dir}）",
+  "be.transfer.canceled": "転送をキャンセルしました",
+  "be.resume.later": "再開するかどうかが選ばれなかったため停止しました。途中のファイルは残してあります",
+  "be.resume.tailDiff": "残っていたファイルの末尾が元のファイルと異なるため、最初から転送し直します: {name}",
+  "be.resume.sizeDiff": "再開したファイルのサイズが元のファイルと異なります(送信側 {src}、受信側 {dst} バイト)。受信したファイルを削除しました: {name}",
+  "be.resume.hashDiff": "再開したファイルのチェックサムが元のファイルと異なります。受信したファイルを削除しました: {name}",
   "be.copy.intoSelf": "フォルダーをそれ自身の中にコピーすることはできません: {name}",
   "be.edit.uploadFailed": "アップロードに失敗しました: {error}",
   "be.edit.uploaded": "{name} を保存 → サーバーへのアップロード完了",
diff --git a/cli-manager-cr/locales/ko.json b/cli-manager-cr/locales/ko.json
index 0729145..746a17e 100644
--- a/cli-manager-cr/locales/ko.json
+++ b/cli-manager-cr/locales/ko.json
@@ -411,6 +411,7 @@
   "cj.download": "임시 폴더로 받는 중",
   "cj.upload": "대상으로 올리는 중",
   "cj.copy": "복사 중",
+  "cj.verify": "이어 보낸 파일 확인 중",
   "cj.list": "전송 목록",
   "cj.running": "복사 {count}개 진행 중",
   "cj.allDone": "복사 완료",
@@ -470,6 +471,19 @@
   "sftp.dropUpload": "여기에 놓으면 {dir} (으)로 업로드",
   "sftp.transfers": "전송",
   "sftp.clearList": "지우기",
+  "sftp.verifying": "확인 중",
+  "resume.title": "이어서 전송",
+  "resume.body": "전송하다 중단된 파일이 남아 있습니다: {name}",
+  "resume.sizes": "보내는 쪽 {src} · 받는 쪽 {dst}",
+  "resume.ask": "남은 데서부터 이어서 전송할까요, 지우고 처음부터 다시 전송할까요?",
+  "resume.continue": "이어서 전송",
+  "resume.fresh": "지우고 새로 전송",
+  "resume.all": "남은 파일에도 같게 적용",
+  "verify.title": "이어서 전송한 파일 확인",
+  "verify.body": "이어서 전송을 마쳤습니다: {name}",
+  "verify.detail": "서버에서 checksum 을 계산할 수 없습니다. 확인하려면 파일 전체를 다시 읽어야 해서 시간이 걸립니다. checksum 을 확인할까요?",
+  "verify.yes": "checksum 확인",
+  "verify.no": "확인하지 않음",
   "common.error": "오류",
   "folder.edit": "폴더 수정",
   "folder.namePlaceholder": "예: 헤펠레코리아",
@@ -837,6 +851,11 @@
   "be.copy.nothing": "복사할 항목이 없습니다",
   "be.copy.noDest": "대상 폴더가 없습니다: {dir}",
   "be.copy.tempDir": "임시 폴더를 만들 수 없습니다 ({dir})",
+  "be.transfer.canceled": "전송을 취소했습니다",
+  "be.resume.later": "이어서 전송할지 정하지 않아 멈췄습니다. 남은 파일은 그대로 두었습니다",
+  "be.resume.tailDiff": "남아 있던 파일의 끝부분이 원본과 달라 처음부터 다시 전송합니다: {name}",
+  "be.resume.sizeDiff": "이어서 전송한 파일의 크기가 원본과 다릅니다(보내는 쪽 {src}, 받는 쪽 {dst} 바이트). 받은 파일을 지웠습니다: {name}",
+  "be.resume.hashDiff": "이어서 전송한 파일의 checksum 이 원본과 다릅니다. 받은 파일을 지웠습니다: {name}",
   "be.copy.intoSelf": "폴더를 자기 자신 안으로 복사할 수 없습니다: {name}",
   "be.edit.uploadFailed": "업로드 실패: {error}",
   "be.edit.uploaded": "{name} 저장됨 → 서버에 업로드 완료",
diff --git a/cli-manager-cr/locales/pt.json b/cli-manager-cr/locales/pt.json
index 10a09c1..bf4eb75 100644
--- a/cli-manager-cr/locales/pt.json
+++ b/cli-manager-cr/locales/pt.json
@@ -411,6 +411,7 @@
   "cj.download": "Baixando para a pasta temporária",
   "cj.upload": "Enviando ao destino",
   "cj.copy": "Copiando",
+  "cj.verify": "Verificando o arquivo retomado",
   "cj.list": "Transferências",
   "cj.running": "{count} cópias em andamento",
   "cj.allDone": "Cópia concluída",
@@ -470,6 +471,19 @@
   "sftp.dropUpload": "Solte aqui para enviar para {dir}",
   "sftp.transfers": "Transferências",
   "sftp.clearList": "Limpar",
+  "sftp.verifying": "Verificando",
+  "resume.title": "Retomar transferência",
+  "resume.body": "Ficou um arquivo transferido parcialmente: {name}",
+  "resume.sizes": "Lado de envio {src} · Lado de recebimento {dst}",
+  "resume.ask": "Retomar de onde parou ou excluir e começar de novo?",
+  "resume.continue": "Retomar",
+  "resume.fresh": "Excluir e começar de novo",
+  "resume.all": "Fazer o mesmo com os arquivos restantes",
+  "verify.title": "Verificar o arquivo retomado",
+  "verify.body": "A transferência retomada terminou: {name}",
+  "verify.detail": "O servidor não consegue calcular uma soma de verificação. Para verificar é preciso ler o arquivo inteiro de novo, o que leva tempo. Verificar a soma de verificação?",
+  "verify.yes": "Verificar soma de verificação",
+  "verify.no": "Não verificar",
   "common.error": "Erro",
   "folder.edit": "Editar pasta",
   "folder.namePlaceholder": "ex.: Acme Ltda.",
@@ -837,6 +851,11 @@
   "be.copy.nothing": "Nada para copiar",
   "be.copy.noDest": "A pasta de destino não existe: {dir}",
   "be.copy.tempDir": "Não é possível criar a pasta temporária ({dir})",
+  "be.transfer.canceled": "Transferência cancelada",
+  "be.resume.later": "Interrompido porque não foi escolhido se deveria retomar. O arquivo parcial foi mantido",
+  "be.resume.tailDiff": "O final do arquivo parcial difere do original, a transferência começa de novo: {name}",
+  "be.resume.sizeDiff": "O arquivo retomado não tem o mesmo tamanho do original (lado de envio {src}, lado de recebimento {dst} bytes). O arquivo recebido foi excluído: {name}",
+  "be.resume.hashDiff": "A soma de verificação do arquivo retomado difere do original. O arquivo recebido foi excluído: {name}",
   "be.copy.intoSelf": "Não é possível copiar uma pasta para dentro dela mesma: {name}",
   "be.edit.uploadFailed": "Falha no envio: {error}",
   "be.edit.uploaded": "{name} salvo → enviado ao servidor",
diff --git a/cli-manager-cr/locales/ru.json b/cli-manager-cr/locales/ru.json
index adbf0ed..3c681a1 100644
--- a/cli-manager-cr/locales/ru.json
+++ b/cli-manager-cr/locales/ru.json
@@ -411,6 +411,7 @@
   "cj.download": "Загрузка во временную папку",
   "cj.upload": "Отправка в место назначения",
   "cj.copy": "Копирование",
+  "cj.verify": "Проверка докачанного файла",
   "cj.list": "Передачи",
   "cj.running": "Идёт копирование: {count}",
   "cj.allDone": "Копирование завершено",
@@ -470,6 +471,19 @@
   "sftp.dropUpload": "Отпустите, чтобы загрузить в {dir}",
   "sftp.transfers": "Передачи",
   "sftp.clearList": "Очистить",
+  "sftp.verifying": "Проверка",
+  "resume.title": "Продолжение передачи",
+  "resume.body": "Остался не до конца переданный файл: {name}",
+  "resume.sizes": "Отправляющая сторона {src} · Принимающая сторона {dst}",
+  "resume.ask": "Продолжить с места остановки или удалить и начать заново?",
+  "resume.continue": "Продолжить",
+  "resume.fresh": "Удалить и начать заново",
+  "resume.all": "Поступить так же с остальными файлами",
+  "verify.title": "Проверка докачанного файла",
+  "verify.body": "Продолженная передача завершена: {name}",
+  "verify.detail": "Сервер не может вычислить контрольную сумму. Для проверки придётся заново прочитать весь файл, это займёт время. Проверить контрольную сумму?",
+  "verify.yes": "Проверить контрольную сумму",
+  "verify.no": "Не проверять",
   "common.error": "Ошибка",
   "folder.edit": "Изменить папку",
   "folder.namePlaceholder": "например, Acme",
@@ -837,6 +851,11 @@
   "be.copy.nothing": "Нечего копировать",
   "be.copy.noDest": "Папка назначения не существует: {dir}",
   "be.copy.tempDir": "Не удалось создать временную папку ({dir})",
+  "be.transfer.canceled": "Передача отменена",
+  "be.resume.later": "Остановлено: не выбрано, продолжать ли передачу. Частично переданный файл сохранён",
+  "be.resume.tailDiff": "Конец частично переданного файла отличается от исходного, передача начинается заново: {name}",
+  "be.resume.sizeDiff": "Размер докачанного файла отличается от исходного (отправляющая сторона {src}, принимающая сторона {dst} байт). Полученный файл удалён: {name}",
+  "be.resume.hashDiff": "Контрольная сумма докачанного файла отличается от исходной. Полученный файл удалён: {name}",
   "be.copy.intoSelf": "Нельзя скопировать папку внутрь неё самой: {name}",
   "be.edit.uploadFailed": "Ошибка загрузки: {error}",
   "be.edit.uploaded": "{name} сохранён → загружен на сервер",
diff --git a/cli-manager-cr/locales/tw.json b/cli-manager-cr/locales/tw.json
index 0fb4bdf..cfd1473 100644
--- a/cli-manager-cr/locales/tw.json
+++ b/cli-manager-cr/locales/tw.json
@@ -411,6 +411,7 @@
   "cj.download": "正在下載到暫存資料夾",
   "cj.upload": "正在上傳到目標",
   "cj.copy": "正在複製",
+  "cj.verify": "正在驗證續傳的檔案",
   "cj.list": "傳輸清單",
   "cj.running": "正在進行 {count} 個複製",
   "cj.allDone": "複製完成",
@@ -470,6 +471,19 @@
   "sftp.dropUpload": "拖放到此處將上傳到 {dir}",
   "sftp.transfers": "傳輸",
   "sftp.clearList": "清除",
+  "sftp.verifying": "驗證中",
+  "resume.title": "續傳",
+  "resume.body": "有傳輸中斷後留下的檔案: {name}",
+  "resume.sizes": "傳送端 {src} · 接收端 {dst}",
+  "resume.ask": "要從中斷處繼續傳輸,還是刪除後重新傳輸?",
+  "resume.continue": "繼續傳輸",
+  "resume.fresh": "刪除並重新傳輸",
+  "resume.all": "其餘檔案也比照辦理",
+  "verify.title": "驗證續傳的檔案",
+  "verify.body": "續傳已完成: {name}",
+  "verify.detail": "無法在伺服器上計算檢查碼。要驗證就必須重新讀取整個檔案,需要一些時間。要驗證檢查碼嗎?",
+  "verify.yes": "驗證檢查碼",
+  "verify.no": "不驗證",
   "common.error": "錯誤",
   "folder.edit": "編輯資料夾",
   "folder.namePlaceholder": "例如：Acme 公司",
@@ -837,6 +851,11 @@
   "be.copy.nothing": "沒有要複製的項目",
   "be.copy.noDest": "目標資料夾不存在：{dir}",
   "be.copy.tempDir": "無法建立暫存資料夾（{dir}）",
+  "be.transfer.canceled": "已取消傳輸",
+  "be.resume.later": "未選擇是否續傳,已停止。未傳完的檔案已保留",
+  "be.resume.tailDiff": "留下的檔案結尾與來源檔案不同,將從頭重新傳輸: {name}",
+  "be.resume.sizeDiff": "續傳的檔案大小與來源檔案不同(傳送端 {src}、接收端 {dst} 位元組)。已刪除接收到的檔案: {name}",
+  "be.resume.hashDiff": "續傳的檔案檢查碼與來源檔案不同。已刪除接收到的檔案: {name}",
   "be.copy.intoSelf": "不能將資料夾複製到其自身內：{name}",
   "be.edit.uploadFailed": "上傳失敗：{error}",
   "be.edit.uploaded": "{name} 已儲存 → 已上傳到伺服器",
diff --git a/cli-manager-cr/locales/zh.json b/cli-manager-cr/locales/zh.json
index 4b2200c..97bd103 100644
--- a/cli-manager-cr/locales/zh.json
+++ b/cli-manager-cr/locales/zh.json
@@ -411,6 +411,7 @@
   "cj.download": "正在下载到临时文件夹",
   "cj.upload": "正在上传到目标",
   "cj.copy": "正在复制",
+  "cj.verify": "正在校验续传的文件",
   "cj.list": "传输列表",
   "cj.running": "正在进行 {count} 个复制",
   "cj.allDone": "复制完成",
@@ -470,6 +471,19 @@
   "sftp.dropUpload": "拖放到此处将上传到 {dir}",
   "sftp.transfers": "传输",
   "sftp.clearList": "清除",
+  "sftp.verifying": "校验中",
+  "resume.title": "续传",
+  "resume.body": "存在传输中断后留下的文件: {name}",
+  "resume.sizes": "发送方 {src} · 接收方 {dst}",
+  "resume.ask": "要从中断处继续传输,还是删除后重新传输?",
+  "resume.continue": "继续传输",
+  "resume.fresh": "删除并重新传输",
+  "resume.all": "对其余文件也这样处理",
+  "verify.title": "校验续传的文件",
+  "verify.body": "续传已完成: {name}",
+  "verify.detail": "无法在服务器上计算校验和。要校验就必须重新读取整个文件,需要一些时间。要校验校验和吗?",
+  "verify.yes": "校验校验和",
+  "verify.no": "不校验",
   "common.error": "错误",
   "folder.edit": "编辑文件夹",
   "folder.namePlaceholder": "例如：Acme 公司",
@@ -837,6 +851,11 @@
   "be.copy.nothing": "没有要复制的项目",
   "be.copy.noDest": "目标文件夹不存在：{dir}",
   "be.copy.tempDir": "无法创建临时文件夹（{dir}）",
+  "be.transfer.canceled": "已取消传输",
+  "be.resume.later": "未选择是否续传,已停止。未传完的文件已保留",
+  "be.resume.tailDiff": "留下的文件末尾与源文件不同,将从头重新传输: {name}",
+  "be.resume.sizeDiff": "续传的文件大小与源文件不同(发送方 {src}、接收方 {dst} 字节)。已删除接收到的文件: {name}",
+  "be.resume.hashDiff": "续传的文件校验和与源文件不同。已删除接收到的文件: {name}",
   "be.copy.intoSelf": "不能将文件夹复制到其自身内：{name}",
   "be.edit.uploadFailed": "上传失败：{error}",
   "be.edit.uploaded": "{name} 已保存 → 已上传到服务器",
diff --git a/cli-manager-cr/spec/behavior/file-panel.md b/cli-manager-cr/spec/behavior/file-panel.md
index 189ae46..e203935 100644
--- a/cli-manager-cr/spec/behavior/file-panel.md
+++ b/cli-manager-cr/spec/behavior/file-panel.md
@@ -94,7 +94,7 @@
 - 줄 툴팁: 이름, 원본, "→ 대상", 서버→서버면 "(이 PC 임시 폴더 경유)", 실패면 원인.
 - 진행 갱신은 최소 150ms 간격. 상태가 바뀌면 즉시.
 - 창 폭 720px 이하에서는 원본·화살표·대상을 숨긴다.
-- 취소·실패: 지금 쓰던 파일은 임시 이름(`<이름>.dtpart-<8자리>`)이라 지우고, 대상 이름의 파일은 건드리지 않는다(새 파일은 생기지 않고, 덮어쓰던 파일은 전 내용 그대로). 이미 끝난 파일은 그대로. 연결이 끊겨 지우지 못한 임시 파일은 남는다(protocols.md §3 "파일 쓰기(임시 이름)", D104).
+- 취소·실패: 지금 쓰던 파일은 임시 이름(`<이름>.dtpart-<8자리>`)에 있고, 대상 이름의 파일은 건드리지 않는다(새 파일은 생기지 않고, 덮어쓰던 파일은 전 내용 그대로). 이미 끝난 파일은 그대로. **취소하면 임시 파일을 지운다. 끊김·오류면 남기고**(1MB 이하는 지움), 같은 파일을 같은 곳에 다시 놓으면 이어서 전송할지 묻는다 — 서버 → 서버 복사는 잇지 않고 전처럼 지운다(protocols.md §3 "파일 쓰기(임시 이름)"·"이어 보내기", D104·D176).
 - 개별 파일이 실패하면 **작업 전체를 멈추고** 실패로 표시한다.
 - 작업이 **완료**되면, 그 대상 세션의 패널이 대상 폴더(또는 그 하위)를 보고 있으면 목록을 새로고침한다.
 
@@ -121,7 +121,7 @@
 
 | 이벤트 | 내용 |
 |---|---|
-| 복사 작업 갱신 | `{id, 원본 세션, 원본 탭 제목, 원본 폴더, 대상 세션, 대상 탭 제목, 대상 폴더, 이름(첫 항목), 항목 수, 파일 수, 끝난 파일 수, 보낸 바이트, 전체 바이트, 서버→서버 여부, 단계(scan\|download\|upload\|copy), 상태(queued\|running\|done\|error\|canceled), 오류?, 시작 시각, 끝 시각?}` — 서버→서버면 전체 바이트는 받기+올리기 합(원본 크기의 2배) |
+| 복사 작업 갱신 | `{id, 원본 세션, 원본 탭 제목, 원본 폴더, 대상 세션, 대상 탭 제목, 대상 폴더, 이름(첫 항목), 항목 수, 파일 수, 끝난 파일 수, 보낸 바이트, 전체 바이트, 서버→서버 여부, 단계(scan\|download\|upload\|copy\|verify — verify 는 이어 보낸 파일을 확인하는 중, 표시 "이어 보낸 파일 확인 중", D176), 상태(queued\|running\|done\|error\|canceled), 오류?, 시작 시각, 끝 시각?}` — 서버→서버면 전체 바이트는 받기+올리기 합(원본 크기의 2배) |
 
 ## 6. 수용 시나리오
 
@@ -137,4 +137,4 @@
 10. CRLF·LF·NUL·0xFF 가 섞인 파일을 로컬→서버→서버→로컬로 복사 → 원본과 바이트 동일.
 11. 설정에서 임시 폴더를 `E:\tmp` 로 바꾸고 서버→서버 복사 → 진행 중 `E:\tmp` 아래 하위 폴더가 생겼다가 끝나면 사라짐.
 12. 텔넷 탭 위에 놓음 → 오류 토스트 "이 탭에는 복사할 수 없습니다 (연결된 SSH 또는 로컬 터미널만 가능)".
-13. 대상에 같은 이름 파일이 있는 상태에서 덮어쓰기 복사·업로드 도중 X(또는 네트워크 끊김) → 대상 이름의 파일은 전 내용 그대로. X 로 취소했으면 `.dtpart-` 임시 파일도 없음, 끊김이면 하나 남을 수 있음 (D104).
+13. 대상에 같은 이름 파일이 있는 상태에서 덮어쓰기 복사·업로드 도중 X(또는 네트워크 끊김) → 대상 이름의 파일은 전 내용 그대로. X 로 취소했으면 `.dtpart-` 임시 파일도 없음, 끊김이면 하나 남는다 (D104). 남은 것이 1MB 보다 크면 같은 파일을 다시 보낼 때 "이어서 전송" 창이 뜬다 (D176).
diff --git a/cli-manager-cr/spec/ipc.md b/cli-manager-cr/spec/ipc.md
index 26266ee..8709e62 100644
--- a/cli-manager-cr/spec/ipc.md
+++ b/cli-manager-cr/spec/ipc.md
@@ -95,6 +95,7 @@
 | `sftp.chmod` | id, 경로, 모드(숫자) | 없음 |
 | `sftp.upload` | id, 로컬 경로 배열, 원격 폴더 | 올린 원격 경로 배열 |
 | `sftp.uploadPick` | id, 원격 폴더 | 로컬 파일 선택 대화상자("업로드할 파일 선택", 여러 개) 후 업로드 → 경로 배열(취소하면 빈 배열) |
+| `sftp.cancelTransfer` | 전송 id | (2026-12-02, D176) 없음. 전송 목록의 전송 하나를 취소한다(protocols.md §3 "전송 취소"). 끝났거나 모르는 id 면 아무 일도 없다 |
 | `sftp.download` | id, 원격 경로 배열, 로컬 폴더(선택) | 저장한 폴더 경로. 폴더를 안 주면 폴더 선택 대화상자("저장할 폴더 선택", 시작 폴더 다운로드, 새 폴더 만들기 허용) — 취소하면 false |
 | `sftp.preview` | id, 경로 | `{kind: image\|text, data}` 또는 null |
 | `sftp.edit` | id, 경로 | 임시로 받은 로컬 경로 |
@@ -141,6 +142,9 @@
 | `keyboard` | sessionTitle, name, instructions, prompts[`{prompt, echo}`] | 문자열 배열 |
 | `passphrase` | sessionTitle | 문자열 |
 | `username` | sessionTitle | 문자열 |
+| `resume` | (2026-12-02, D176) sessionTitle, name(파일 이름), srcSize(보내는 쪽 = 원본 크기, 바이트), dstSize(받는 쪽 임시 파일의 지금 크기), multi(같은 묶음에 파일이 더 있을 수 있는지) | `{choice: "resume"\|"fresh", all: 불리언}` — 이어서 전송 / 지우고 새로 전송. `all` 은 남은 파일에도 같게 적용 |
+| `verify` | (D176) resume 과 같은 필드(dstSize 는 다 받은 크기) | `{choice: "verify"\|"skip", all}` — 다시 읽어 checksum 확인 / 확인하지 않고 완료 |
+`resume`·`verify` 의 "취소"(null·10분)는 "답 없음"이다 — 그 파일을 멈추고 임시 파일을 남긴다(protocols.md §3 "이어 보내기").
 화면은 ui/dialogs.md §4.
 
 ## 4. 이벤트 (백엔드 → 프런트)
@@ -150,7 +154,7 @@
 | `session.state` | 세션 정보. **`state` 값은 정확히 `connecting` · `connected` · `reconnecting` · `closed`(끊김) · `error`(실패)** — behavior/session.md §1 | 상태 변경(접속 중·연결됨·재접속·끊김·오류) |
 | `session.traffic` | (2026-11-27, D160) `{세션 id: {in, out}}` — 값이 바뀐 세션만. `in` 은 세션을 연 뒤 연결에서 받은 바이트, `out` 은 보낸 바이트(정수, 누적, 재접속해도 이어서) | **1초마다**, 바뀐 세션이 있을 때만(behavior/session.md §8) |
 | `ui.request` | 요청 객체 | §3 |
-| `transfer.update` | 전송 정보 `{id, sessionId, name, direction, bytes, total, state, error?, remotePath, localPath?}` | 전송 진행(최소 150ms 간격) |
+| `transfer.update` | 전송 정보 `{id, sessionId, name, direction, bytes, total, state, phase?, error?, remotePath, localPath?}` — `phase` 는 이어 보낸 파일을 확인하는 동안만 `verify`(D176) | 전송 진행(최소 150ms 간격) |
 | `vault.changed` | 불리언(열림 여부) | 볼트 열림/잠김 |
 | `store.changed` | | 백엔드가 저장 데이터를 바꿨을 때(가져오기·동기화·비밀번호 저장 등) — 프런트가 다시 읽는다 |
 | `toast` | `{kind: ok\|error\|info, text}` | 백엔드가 띄우는 알림 |
diff --git a/cli-manager-cr/spec/protocols.md b/cli-manager-cr/spec/protocols.md
index ab1ce18..9fe5d9b 100644
--- a/cli-manager-cr/spec/protocols.md
+++ b/cli-manager-cr/spec/protocols.md
@@ -113,14 +113,27 @@
 - **목록**: 경로가 비면 `~`. 실제 경로로 정규화(실패하면 입력 경로 그대로). **폴더 먼저, 그다음 이름 오름차순(대소문자 무시)**. 항목: 이름, 전체 경로, 폴더 여부, 링크 여부(링크이면 대상이 폴더인지 다시 확인해 폴더 여부를 갱신), 크기, 수정 시각(ms), 권한(하위 9비트 숫자), 권한 문자열(`drwxr-xr-x` 형식, 첫 글자 d/l/-).
 - **삭제**: 폴더는 안의 내용까지 재귀 삭제. 항목 중 하나라도 실패하면 즉시 오류로 중단.
 - **전송 큐**: 업로드·다운로드는 **세션마다 한 번에 하나씩** 순서대로 처리한다.
-- **업로드**: 로컬 파일은 원격 폴더 아래 같은 이름으로, 로컬 폴더는 원격에 폴더를 만들고(이미 있어도 무시) 안의 내용을 재귀로 올린다. 파일마다 전송 항목(대기→진행→완료/오류)을 만들고 진행률 이벤트를 **150ms 이상 간격**으로 보낸다. 한 파일이라도 실패하면 거기서 중단하고 오류.
+- **업로드**: 로컬 파일은 원격 폴더 아래 같은 이름으로, 로컬 폴더는 원격에 폴더를 만들고(이미 있어도 무시) 안의 내용을 재귀로 올린다. 파일마다 전송 항목(대기→진행→완료/오류/취소)을 만들고 진행률 이벤트를 **150ms 이상 간격**으로 보낸다. 한 파일이라도 실패하면 거기서 중단하고 오류.
 - **다운로드**: 원격 파일은 로컬 폴더 아래 같은 이름으로, 원격 폴더는 로컬에 폴더를 만들고 재귀로. **개별 파일 실패는 그 전송 항목에만 오류로 표시하고 계속**한다(전체는 중단하지 않음).
-- **파일 쓰기(임시 이름)** (2026-11-20 사용자 결정, D104): 업로드·다운로드·끌어 놓기 복사·편집 뒤 다시 올리기·붙여넣기용 올리기 모두 대상과 **같은 폴더**의 임시 이름 `<대상 이름>.dtpart-<무작위 8자리 16진 소문자>` 에 쓰고, **끝까지 쓰고 닫은 뒤에만** 대상 이름으로 바꾼다(대상이 있으면 대신한다). 대상 이름이 200바이트를 넘으면 임시 이름에는 앞 200바이트까지만(글자 경계에서 자름) 넣는다.
-  - 쓰기·닫기가 실패하거나 취소되면 임시 파일을 지우고 대상 이름의 파일은 건드리지 않는다(새 파일이면 생기지 않고, 덮어쓰기면 전 내용 그대로). 연결이 끊겨 지우지 못한 임시 파일은 남는다(자동으로 치우지 않는다).
+- **전송 취소** (2026-12-02, D176): 전송 목록의 전송 하나를 취소할 수 있다(`sftp.cancelTransfer`). 대기 중이면 시작하지 않고, 진행 중이면 멈추고 쓰던 임시 파일을 **지운다**. 상태는 `canceled`. 같이 시작한 묶음(업로드 한 번·다운로드 한 번)의 **남은 파일도 시작하지 않으며**, 업로드 요청은 오류 없이 그때까지 올린 경로만 돌려준다.
+- **파일 쓰기(임시 이름)** (2026-11-20 사용자 결정, D104): 업로드·다운로드·끌어 놓기 복사·편집 뒤 다시 올리기·붙여넣기용 올리기 모두 대상과 **같은 폴더**의 임시 이름 `<대상 이름>.dtpart-<8자리 16진 소문자>` 에 쓰고, **끝까지 쓰고 닫은 뒤에만** 대상 이름으로 바꾼다(대상이 있으면 대신한다). 대상 이름이 200바이트를 넘으면 임시 이름에는 앞 200바이트까지만(글자 경계에서 자름) 넣는다.
+  - 8자리는 **이어 보내는 전송**(업로드·다운로드·서버를 거치지 않는 끌어 놓기 복사)에서는 원본에서 정해진다: SHA-256(`원본 파일시스템 키` NUL `원본 경로` NUL `크기` NUL `수정 시각(나노초)`)의 앞 4바이트. 같은 원본을 같은 곳에 다시 보내면 같은 이름이고, 원본이 바뀌면 다른 이름이다. **이어 보내지 않는 쓰기**(편집 뒤 다시 올리기, 붙여넣기용 `dt-` 올리기, 서버 → 서버 복사의 두 구간, 같은 임시 파일을 다른 전송이 쓰고 있을 때)는 무작위 8자리다.
+  - 대상 이름의 파일은 전송이 끝나기 전에는 건드리지 않는다(새 파일이면 생기지 않고, 덮어쓰기면 전 내용 그대로). 실패했을 때 임시 파일: **사용자가 취소하면 지운다. 끊김·오류면 남긴다**(다음에 잇는다, 아래 "이어 보내기"). 단 남은 것이 1MB 이하이면 지운다(연결이 끊겨 지우지 못하면 남고, 같은 원본을 다시 보낼 때 지운다). 이어 보내지 않는 쓰기는 전처럼 실패하면 지운다.
   - 덮어쓸 때는 내용을 쓰기 **전에** 임시 파일의 권한 비트(setuid·setgid·sticky 포함)를 기존 파일과 같게 맞춘다.
   - 다음 경우는 임시 이름을 쓰지 않고 대상 이름에 바로 쓴다(전과 같은 동작): 대상이 일반 파일이 아님(심볼릭 링크 등), 기존 파일에 소유자 쓰기 권한이 없음, 임시 파일을 만들 수 없음, 임시 파일의 소유자·그룹이 기존 파일과 다르거나 권한 비트를 맞출 수 없음.
   - 서버의 이름 바꾸기는 `posix-rename@openssh.com` 확장이 있으면 그것을 쓴다. 없으면 표준 이름 바꾸기를 해 보고, 실패했고 대상이 있으면 대상을 지운 뒤 다시 바꾼다(이때 실패해 대상이 사라졌으면 임시 파일을 지우지 않는다). 이 PC 는 운영체제의 이름 바꾸기(대상이 있으면 대신함).
   - 패널의 "이름 바꾸기"는 이 규칙과 무관하다(대상이 있으면 실패).
+- **이어 보내기** (2026-12-02 사용자 결정, D176): 업로드·다운로드·끌어 놓기 복사(이 PC ↔ 서버, 이 PC ↔ 이 PC)에서 파일을 시작할 때 그 원본의 임시 파일이 남아 있으면:
+  1. 남은 크기가 **1MB(1,048,576바이트) 이하**이거나 원본보다 크면 묻지 않고 지우고 처음부터 보낸다.
+  2. 그보다 크면 **묻는다**(`ui.request` kind `resume`, ipc.md §3): 이어서 전송 / 지우고 새로 전송. 답 없이 닫으면 그 파일을 오류 "이어서 전송할지 정하지 않아 멈췄습니다. 남은 파일은 그대로 두었습니다" 로 끝내고 임시 파일은 그대로 둔다.
+  3. 이어서 전송: 임시 파일의 **끝 10KB(10,240바이트)** 를 원본의 같은 위치와 비교한다. 같으면 그 10KB 를 버리고(= 남은 크기 − 10KB 위치부터) 다시 쓴다. 진행률은 그 위치부터 시작한다. 다르면 알림 "남아 있던 파일의 끝부분이 원본과 달라 처음부터 다시 전송합니다: {이름}" 을 띄우고 지운 뒤 처음부터 보낸다.
+  4. 이어 보낸 파일은 대상 이름으로 바꾸기 **전에** 확인한다(전송 항목의 `phase` = `verify`, 복사 작업은 단계 `verify`):
+     - 크기가 원본과 다르면 임시 파일을 지우고 오류 "이어서 전송한 파일의 크기가 원본과 다릅니다(…). 받은 파일을 지웠습니다: {이름}".
+     - checksum(SHA-256): 이 PC 의 파일은 읽어서 계산한다. 서버의 파일은 **같은 SSH 연결에서 명령을 실행**해 계산한다 — `sha256sum '<경로>' 2>/dev/null || shasum -a 256 '<경로>' 2>/dev/null`(경로는 작은따옴표로 감싸고 안의 `'` 는 `'\''`, 절대 경로만). 출력 맨 앞의 16진 64자리(앞의 `\` 는 뗀다)가 값이다.
+     - 서버에서 계산할 수 없으면(명령 실패·출력이 해시가 아님·SFTP 전용 계정 등) **그 연결에서는 다시 시도하지 않고**, 묻는다(`ui.request` kind `verify`, 양쪽 크기 포함): checksum 확인 → 서버 파일을 SFTP 로 끝까지 다시 읽어 계산해 비교 / 확인하지 않음 → 확인 없이 완료. 답 없이 닫으면 2 와 같은 오류로 끝내고 임시 파일(다 받은 것)을 남긴다.
+     - checksum 이 다르면 임시 파일을 지우고 오류 "이어서 전송한 파일의 checksum 이 원본과 다릅니다. 받은 파일을 지웠습니다: {이름}". 대상 이름의 기존 파일은 그대로다.
+  5. 질문의 "남은 파일에도 같게 적용"을 켜고 답하면 같은 묶음(업로드 한 번·다운로드 한 번·복사 작업 하나)의 남은 파일에는 그 종류의 질문을 다시 하지 않는다. 이 체크는 묶음이 파일 하나가 아닐 때만 보인다.
+  6. 처음부터 끊기지 않고 보낸 파일은 확인(4)을 하지 않는다. 서버 → 서버 복사는 잇지 않는다(이 PC 의 임시 사본을 끝나면 지운다). "다시 시도" 버튼은 없다 — 같은 파일을 같은 곳에 다시 보내면 묻는다.
 - **미리보기**: 이미지 확장자(png, jpg, jpeg, gif, webp, bmp, svg)는 **20MB 이하**일 때 `data:` URL(base64)로, 그 외 파일은 **512KB 이하**이고 **NUL 바이트가 없을 때** 텍스트로. 조건에 맞지 않으면 "미리보기 없음".
 - **로컬 앱으로 편집**: 원격 파일을 임시 폴더(`<임시>/dariterm-edit/<무작위>/<파일명>`)에 내려받고(전송 항목 표시) 기본 프로그램으로 연다. 이후 **700ms 간격으로 수정 시각을 확인**해, 저장되어 시각이 바뀌면 0.4초 기다린 뒤 서버로 다시 올린다(성공 토스트 `{파일명} 저장됨 → 서버에 업로드 완료`, 실패 토스트 `업로드 실패: {오류}`). 세션이 사라지거나 **12시간**이 지나면 감시를 끝낸다.
 - **붙여넣기용 올리기(uploadForPrompt)**: 설정 `uploadDir`(기본 `~/.dariterm/uploads`)를 홈 치환해 폴더를 만들고(상위 포함) 올린다. 파일 이름 규칙:
diff --git a/cli-manager-cr/spec/ui/dialogs.md b/cli-manager-cr/spec/ui/dialogs.md
index 941b6a2..5a10b16 100644
--- a/cli-manager-cr/spec/ui/dialogs.md
+++ b/cli-manager-cr/spec/ui/dialogs.md
@@ -97,6 +97,11 @@
 ### 4.3 추가 인증 (keyboard-interactive)
 - 제목: 서버가 준 이름, 없으면 "추가 인증". 열쇠 아이콘. 본문: 세션 제목(흐리게), 서버 안내문(있으면), 서버가 준 프롬프트마다 필드(라벨=프롬프트). 입력을 에코하라는 프롬프트면 일반 글자, 아니면 가려진 글자. 첫 입력창에 포커스. 버튼 [취소] [확인]. 결과: 입력 문자열 배열(프롬프트 순서, 비면 빈 문자열).
 
+### 4.4 이어 보내기 (작게, 2026-12-02, D176)
+파일 전송 도중에 뜬다(protocols.md §3 "이어 보내기"). 공통: 세션 제목(흐리게), 파일 이름이 든 본문, 크기 줄(고정폭 박스) **"보내는 쪽 {크기} · 받는 쪽 {크기}"** — 크기는 `3.0 MB (3,145,728 B)` 처럼 읽기 쉬운 값과 바이트 수(천 단위 쉼표)를 함께, 질문 문구, (묶음에 파일이 더 있을 수 있으면) 체크박스 "남은 파일에도 같게 적용"(기본 꺼짐). [취소] 버튼은 없다. 닫기(X·Esc·바깥)는 **답 없음** — 그 파일을 멈추고 남은 파일을 그대로 둔다.
+- **이어서 전송**(kind `resume`): 제목 "이어서 전송"(시계 되감기 아이콘). 본문 "전송하다 중단된 파일이 남아 있습니다: {이름}". 질문 "남은 데서부터 이어서 전송할까요, 지우고 처음부터 다시 전송할까요?". 버튼 [지우고 새로 전송] [이어서 전송](주 버튼, 초기 포커스). 결과 `{choice: fresh|resume, all}`.
+- **이어서 전송한 파일 확인**(kind `verify`): 제목 "이어서 전송한 파일 확인"(파일 확인 아이콘). 본문 "이어서 전송을 마쳤습니다: {이름}". 질문 "서버에서 checksum 을 계산할 수 없습니다. 확인하려면 파일 전체를 다시 읽어야 해서 시간이 걸립니다. checksum 을 확인할까요?". 버튼 [확인하지 않음] [checksum 확인](주 버튼, 초기 포커스). 결과 `{choice: skip|verify, all}`.
+
 ## 5. 서버 가져오기
 
 크게 보기. 제목 "서버 가져오기"(다운로드 아이콘). 바닥: 왼쪽에 "{선택}/{전체}개 선택", 오른쪽 [취소] [{n}개 가져오기](주 버튼, 선택이 0이거나 진행 중이면 비활성, 진행 중 문구 "가져오는 중...").
diff --git a/cli-manager-cr/spec/ui/sftp-snippets.md b/cli-manager-cr/spec/ui/sftp-snippets.md
index 4033aac..2c681fd 100644
--- a/cli-manager-cr/spec/ui/sftp-snippets.md
+++ b/cli-manager-cr/spec/ui/sftp-snippets.md
@@ -72,8 +72,8 @@
 ### 2.6 전송 목록
 - 이 세션의 전송이 있을 때 목록 아래에 표시. 최신순 **최대 30개**.
 - 머리: "전송" + 오른쪽 링크 [지우기] → 진행 중·대기 중이 아닌 전송(완료·오류·취소)을 목록에서 지운다.
-- **전송 상태 값**(백엔드와 프런트가 **이 이름 그대로** 쓴다): `queued`(대기) · `running`(진행) · `done`(완료) · `error`(오류) · `canceled`(취소). 이 앱에는 취소 기능이 없어 백엔드는 `canceled` 를 보내지 않지만 값은 인식해야 하며, 완료·오류가 아닌 상태는 모두 퍼센트로 표시한다.
-- 행: 방향 아이콘(업로드 ↑ / 다운로드 ↓), 파일 이름, 상태(완료=초록 체크, 오류=빨간 경고, 그 외=`{퍼센트}%`), 전체 크기, 아래 진행 막대. 퍼센트 = 전송 바이트/전체(전체가 0 이면 완료일 때 100, 아니면 0). 툴팁: 오류가 있으면 오류 메시지, 없으면 원격 경로.
+- **전송 상태 값**(백엔드와 프런트가 **이 이름 그대로** 쓴다): `queued`(대기) · `running`(진행) · `done`(완료) · `error`(오류) · `canceled`(취소). 진행 중·대기 중(`queued`·`running`)인 전송은 퍼센트로 표시한다.
+- 행: 방향 아이콘(업로드 ↑ / 다운로드 ↓), 파일 이름, 상태(완료=초록 체크, 오류=빨간 경고, 취소=금지 표시 + "취소됨", 진행·대기=`{퍼센트}%` — 이어 보낸 파일을 확인하는 동안(`phase` = `verify`)은 "확인 중"), 전체 크기, **진행·대기 중이면 작은 글자 버튼 "취소"**(높이 20px, 툴팁 "취소" → `sftp.cancelTransfer`, 2026-12-02 D176), 아래 진행 막대(취소는 0%). 퍼센트 = 전송 바이트/전체(전체가 0 이면 완료일 때 100, 아니면 0). 툴팁: 오류가 있으면 오류 메시지, 없으면 원격 경로.
 
 ## 3. 미리보기 대화상자 (크게)
 - 제목: 파일 이름. 본문: 불러오는 중 "불러오는 중...", 미리보기 불가 "미리보기를 지원하지 않는 파일입니다 (이진 파일 또는 512KB 초과).", 이미지면 이미지(가운데), 텍스트면 고정폭 박스(최대 높이 화면의 60%, 스크롤).
~~~~~~~~

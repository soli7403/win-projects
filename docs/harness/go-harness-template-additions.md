# go-harness-template 추가분

> **2026-12-04 대체됨 → [go-harness-template-update.md](./go-harness-template-update.md)** (이 문서 내용 + update_final 이후 최종 상태 · 도구 원본 포함). 이 파일은 기록으로만 남긴다.

`go-harness-template.tar.gz`(2026-09-25)를 새 프로젝트에 적용한 **뒤에** 더 필요한 것만 모았다. 원본에 이미 있는 WIP·Known Issues·Fix Protocol·결함 리뷰어 설명은 반복하지 않는다. 내용은 그 템플릿으로 시작한 레포를 2026-11-09 까지 운영하며 쌓인 것이다.

**Claude 에게 시킬 때**: 이 파일을 새 프로젝트 루트에 두고 「go-harness-template-additions.md 대로 적용해줘」. 프로젝트에 해당 없는 절은 건너뛴다.

| 절 | 내용 | 적용 |
|---|---|---|
| 1 | 원본 결함 수정 | 필수 |
| 2 | CLAUDE.md 에 더할 규칙 | 필수 |
| 3 | `.gitignore` | 필수 |
| 4 | 코딩 표준 보완 | Go 프로젝트 |
| 5 | `permissions.ask` 추가 | 그 언어·파일을 쓸 때 |
| 6 | 문서 골격 (운영 안내·설계·결정·API) | 필수 |
| 7 | 빌드·배포 관습 | 상시 구동 서비스 |
| 8 | 구현 공통 규칙 | 해당 항목만 |
| 9 | 호스트 설정 기록 | 호스트에 설치·설정을 바꿀 때 |
| 10 | 서비스별 구조 | 서비스가 둘 이상일 때 |

---

## 1. 원본 결함 수정

원본 복사 직후 한 번 실행한다. 복사와 `<PLACEHOLDER>` 채우기는 원본 `README.md` §2 를 따른다.

```bash
# 템플릿 자체의 설명서 — 새 프로젝트에는 필요 없음
rm README.md

# 작성 템플릿을 agents/·skills/ 밖으로 옮긴다
mkdir -p .claude/templates .claude/skills
mv .claude/agents/_expert-template.md .claude/templates/agent-expert.md
mv .claude/skills/_template .claude/templates/skill

# 서브에이전트 도구 이름 갱신
perl -pi -e 's/\(Task tool,/(Agent tool,/' .claude/hooks/review-reminder.sh
```

그다음 손으로 고친다.

| 파일 | 고칠 것 | 이유 |
|---|---|---|
| `.claude/hooks/cmdhist.sh` | 아래 before/after 적용 | 원본은 macOS 에서 `stat -c` 가 실패해 mtime 이 늘 0 이다. **이미 수정 중인 파일을 다시 고친 턴이 기록에서 빠진다** (시험으로 확인) |
| `CLAUDE.md` §3 | `` `Task` tool `` → `Agent tool`, `_expert-template.md` 링크 → `.claude/templates/agent-expert.md` | 도구 이름 변경, 위 이동 반영 |
| `.claude/templates/agent-expert.md` | 머리 주석의 복사 명령 → `cp .claude/templates/agent-expert.md .claude/agents/<module>-expert.md` | 위 이동 반영 |
| `CLAUDE.md` §2, `docs/README.md` §2 | `01_architecture.md` 행 삭제 (또는 그 문서 작성) | 원본 tar 에 없는 파일이라 링크가 깨져 있다. 설계는 6절 `docs/plan.md` 로 |

```bash
# before (.claude/hooks/cmdhist.sh 42행)
mt="$(stat -c '%Y' "$REPO/$path" 2>/dev/null || echo 0)"
# after — macOS(BSD) 먼저, GNU 폴백
mt="$(stat -f '%m' "$REPO/$path" 2>/dev/null || stat -c '%Y' "$REPO/$path" 2>/dev/null || echo 0)"
```

템플릿을 옮기는 이유: `.claude/agents/`·`.claude/skills/` 안에 있으면 자리표시자 그대로 `<module>-expert`, `_template` 이라는 agent·skill 로 등록되어 목록에 뜨고 자동 호출 후보가 된다.

**선행 조건**: `jq`, `perl`, git 저장소(`git init`). 훅이 셋 다 쓴다.

---

## 2. CLAUDE.md 에 더할 규칙

Claude Code 메모리는 프로젝트 폴더별로 저장되어 새 프로젝트로 따라오지 않는다. 그래서 작업 선호를 CLAUDE.md 에 적어 둔다.

### 2.1 §6.3 교체

원본의 「AskUserQuestion 필수」를 아래로 바꾼다.

```markdown
### 6.3 다중 옵션이 있을 때
- 평소에는 **권장안을 골라 진행**하고, 고른 것과 이유를 응답에 한 줄로 밝힌다 (§8).
- 데이터 손실·운영 중단·호환성 파괴처럼 **되돌리기 어려운 차이**가 있으면 AskUserQuestion 으로 선택받는다 — 각 옵션의 trade-off 와 추천 옵션 `(Recommended)` + 이유.
```

### 2.2 §8·§9 추가

```markdown
## 8. 작업 방식

- **응답은 한국어로** 쓴다 (진행 문구·결과 요약·명령 설명 포함). 코드·명령·파일 경로는 원문 그대로.
- **기능 작업의 선택지는 묻지 말고 권장안으로 진행**하고, 고른 것은 응답에 한 줄 + `docs/decisions.md` 에 남긴다.
- **되돌리기 어렵거나 밖으로 나가는 일은 사용자에게 맡긴다** — sudo 배포, 운영 데이터·실제 돈이 걸린 전환, 외부 공개, 안전장치 끄기.
- 커밋·push 는 사용자가 요청할 때만 한다.

---

## 9. Git 커밋 규칙

- **커밋 메시지(제목·본문)는 무조건 한글로 쓴다.** 종류 접두어(`feat(ios):`, `fix(api):`, `docs:` 등)와 파일·함수·식별자 이름만 영문 그대로 둔다.
- 영문으로 커밋했는데 아직 push 전이면 한글 메시지로 다시 만든다.
- 커밋은 성격별로 나눈다 (서버 수정 / 앱 기능 / 문서 등).
```

### 2.3 §2 문서 인덱스에 행 추가

6절 문서와 8절 `docs/12_engineering-rules.md` 를 만들면 표에 등록한다.

---

## 3. `.gitignore`

원본 tar 에는 없다. 첫 커밋 전에 만든다. 안 쓰는 묶음은 지운다.

```gitignore
# macOS
.DS_Store

# 비밀 정보
.env
*.env
*.pem
*.p12
*.p8
*.mobileprovision

# Claude Code 로컬 설정
.claude/settings.local.json
__pycache__/

# Go
bin/
*.test
*.out
coverage.*

# Xcode / Swift (프로젝트를 XcodeGen 으로 생성할 때 .xcodeproj 도 제외)
xcuserdata/
DerivedData/
*.xcuserstate
.build/
.swiftpm/
*.xcodeproj/

# PlatformIO 펌웨어
.pio/
**/firmware/include/secrets.h
```

`deploy/config/*.env.example` 은 끝이 `.example` 이라 위 규칙에 걸리지 않아 커밋된다.

---

## 4. 코딩 표준 보완 (`docs/11_coding-standard.md`)

실제 코드에서 굳어진 내용으로 원본 표준을 고친다.

| 항목 | 원본 | 변경 |
|---|---|---|
| 패키지 이름 | snake_case | **소문자 한 단어** (`config`, `store`, `api`), 여러 단어가 꼭 필요할 때만 snake_case |
| goroutine 진입 함수 | `go_`·`GO_` 접두어 | **선택** — 최근 서비스 4개에서 사용 0건 |
| 타입 접두어 | 표 | `d`(float64)·`sl`·`m`·`pstr`·`arr` 를 실사용 예로 추가: `dLat`, `slItems`, `mByKey`, `pstrService`, `arrBytes` |
| 적용 대상 | `<소스 디렉터리>` | Go 전부. 펌웨어 C++ 도 같은 접두어. 셸 스크립트 전역·로컬도 같은 방식(`g_szDeployDir`, `szArg`) |
| 제외 | 예시 자리 | 생성 코드(sqlc·protobuf), 벤더링 코드, **Swift** (Swift 관례를 따름) |

---

## 5. `permissions.ask` 추가

원본의 `cmd/`·`internal/`·`pkg/`·`Makefile`·`build-*.sh` 에 더해, 그 프로젝트가 쓰는 것을 `Edit(...)`·`Write(...)` 짝으로 넣는다.

| 대상 | 패턴 |
|---|---|
| Go 모듈 | `go.mod` |
| Swift | `ios/**/*.swift` |
| DB 스키마 | `**/migrations/*.sql` |
| gRPC 계약 | `proto/**/*.proto` |
| 임베드 웹 UI | `internal/web/static/**` |
| 펌웨어 | `firmware/**/*.cpp`, `firmware/**/*.h`, `firmware/platformio.ini` |

---

## 6. 문서 골격

`docs/` 에 아래 파일을 둔다. `docs/README.md` 는 원본의 「모듈 분석 인덱스」 대신 **운영 안내**로 쓴다.

| 파일 | 역할 | 형식 |
|---|---|---|
| `docs/README.md` | 운영 안내 | 설치(`--dry-run` 먼저) · 접속 · 상태 확인·로그 경로 · 백업 · 설정 바꾸기 |
| `docs/plan.md` | **설계 원본** | 아래 형식. 계약(API·프로토콜)의 정본도 여기 |
| `docs/decisions.md` | 결정 기록 | 아래 형식 |
| `docs/api.md` | API 명세 | 메서드·경로·요청·응답·오류 코드 |

`docs/plan.md`·기능 설계 문서 형식:

```
0. 목표 / 범위 / 선행 조건
1. 파일 목록 (새 파일 · 수정 파일)
2. 설정 키 · 마이그레이션 · 쿼리
3. 코드 (패키지별 — 타입 → 공개 함수 → 핵심 본문)
4. API 명세 — api.md 에 옮길 표
5. 잡 · 스케줄 · 운영 명령
6. 테스트 계획 (단위 · 통합 · 실기기)
7. 배포 · 운영 (install.sh · 호스트 설정)
8. 결정 필요 사항 (사용자 확인 → decisions.md)
9. 완료 시 갱신할 문서
10. 구현 차이 (구현 후)
```

`docs/decisions.md` 형식:

```markdown
# <프로젝트> — 결정 기록

요구·설계와 다르게 했거나, 정해지지 않았던 것을 정한 기록. 번호는 계속 이어 붙인다 (지우지 않음 — 바꾸면 새 번호로 「D# 대체」).

| # | 날짜 | 결정 | 이유 · 대안 |
|---|---|---|---|
```

`CLAUDE.md` 에는 원본 산출물 표 아래 **`internal` 패키지 표**(패키지 · 내용)와 **「이 프로젝트의 규칙」 절**을 더한다. 규칙 절에는 어기면 사고가 나는 불변식만 짧게 적는다 (예: 「주문 POST 는 재시도 금지」).

오래 가는 프로젝트는 `.claude/wip/next-steps.md` 를 「새 세션은 여기부터」로 두고, 큰 작업은 `.claude/plan/` 계획 → `.claude/wip/` 체크포인트 순서로 진행한다. 체크포인트 각 단계에는 빌드·시험 결과를 한 줄로 남긴다.

---

## 7. 빌드·배포 관습

### Makefile

```makefile
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo 0.1.0-dev)
LDFLAGS := -s -w -X main.g_szVersion=$(VERSION)

.PHONY: build test install clean

build:
	@mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/<바이너리> ./cmd/<바이너리>

test:
	go vet ./...
	go test -race -count=1 ./...

install:
	bash deploy/install.sh

clean:
	rm -rf bin
```

### `deploy/`

```
deploy/
├── install.sh                   설치·배포
├── smoke.sh                     배포 뒤 점검 (선택)
├── launchd/com.<org>.<바이너리>.plist
└── config/<바이너리>.toml.example, <바이너리>.env.example
```

`install.sh` 는 **멱등**이고 `--dry-run` 을 지원하며, 이 순서를 따른다.

1. 의존 패키지 확인
2. 바이너리 빌드 (필요하면 서명)
3. `/etc/<프로젝트>/` 에 설정이 없으면 예제로 만들고 **멈춘다** (비밀값을 채운 뒤 다시 실행)
4. **새 바이너리의 `-check-config` 로 설정 검사 — 실패하면 아무것도 바꾸지 않고 멈춘다**
5. 바이너리·서비스 등록 설치 — **바뀌었을 때만 재시작**
6. 상태 주소 확인 + 수동으로 해야 할 일 안내

---

## 8. 구현 공통 규칙

해당되는 항목만 `docs/12_engineering-rules.md` 로 옮긴다. 이 레포의 known-issues·결정 기록·서버별 규칙에서 일반화한 것이다.

### 설정·비밀값

- 설정은 toml + env. **모르는 키는 거부**해 오타를 기동 때 잡는다. `deploy/config/*.toml.example` 이 곧 스키마다.
- 비밀값은 `/etc/<프로젝트>/*.env`(권한 600)에만 둔다. 코드·git·로그에 넣지 않는다. API 키가 든 URL 도 로그·오류 문구에 넣지 않는다.
- 호스트마다 다른 구성(감시 목록 등)은 코드에 박지 않고 설정에 둔다.

### 데이터·상태

- 마이그레이션은 **추가만** 한다 (`migrations/*.sql` 임베드). SQLite 는 CGO 없는 `modernc` 를 쓴다.
- 상태 전환은 **조건부 UPDATE**(`from → to`)로만 한다. 여러 경로가 겹쳐도 같은 일을 두 번 실행하지 않는다.
- 잡은 멱등으로 만든다. 기동 때 `running` 으로 남은 잡은 다시 실행될 수 있다.
- 원본 페이로드(JSON)는 보관한다. 파싱 버그를 나중에 되짚을 수 있다.
- 시각은 DB 에 UTC 고정 폭, API 에 RFC3339 로 두고, 날짜 경계·일일 잡만 현지 시간으로 계산한다.
- 재시작하면 바뀔 수 있는 외부 시스템의 번호를 저장하지 않는다. 안정된 식별자로 가리킨다.
- sqlc(1.31)를 쓰면 쿼리 파일은 ASCII 전용으로 쓴다. 멀티바이트가 있으면 위치가 밀린다. `BETWEEN sqlc.arg(a) AND sqlc.arg(b)` 는 인자가 빠지므로 `>=`·`<=` 로 쓰고, 생성 뒤 `Params` 필드 수를 확인한다.

### 외부 호출·계약

- 외부 호출은 인터페이스 뒤에 두고 테스트는 Fake 로 한다. 실제 바이너리·네트워크 시험은 `-tags integration`.
- **되돌릴 수 없는 요청**(주문·결제 등)은 전송 실패 시 재시도하지 않는다. 응답이 유실되면 `unknown` 으로 두고 조회로 맞춘다.
- 계약을 바꾸면 설계 문서·픽스처·서버·클라이언트를 **같은 변경**에서 고친다. 기존 필드의 의미는 바꾸지 않고 선택 필드·새 종류로만 더한다. gRPC 는 필드 번호를 재사용하지 않고 enum 0 은 UNSPECIFIED 로 둔다.
- 판정·규칙은 순수 함수로 분리해 단위 테스트한다.
- AI 모델에는 **범주형 판단**만 받고, 안전과 직결되는 숫자는 서버의 고정 대응표 + 안전 범위로 만든다. 모델 이름은 설정값으로 둔다.
- Go 는 다른 모듈의 `internal` 을 import 할 수 없다. 재사용할 때는 복사하고 출처를 주석으로 남긴다.

### 웹 UI

- 빌드 없는 HTML·CSS·JS 를 `go:embed` 로 서빙한다.
- 화면은 DOM API 로만 만든다. `innerHTML`·인라인 스크립트·style 속성은 금지하고 CSP 를 걸며, 이를 `web_test.go` 로 검사한다. 로그·제목 같은 외부 문자열은 남이 쓴 글이다.
- 가짜 엔진으로 띄우는 `make web-demo` 를 두어 화면을 확인한다.
- 밖에서 열리는 화면은 쓰기 기능을 최소로 하고, 세션·CSRF·IP 별 로그인 실패 제한을 둔다.

### macOS 상시 서비스

- **LaunchDaemon** 으로 등록한다. `brew services` 는 LaunchAgent 라 로그인해야 뜬다.
- **ad-hoc 서명 바이너리는 재빌드마다 전체 디스크 접근 권한이 풀린다** (cdhash 로 식별). 데몬은 `running` 인데 로그가 비고 포트가 안 열리는 증상으로 나타나며, 터미널 실행은 터미널 권한을 물려받아 드러나지 않는다. 자체 인증서 + 고정 식별자로 서명하고, 서명 뒤 **식별자와 인증서까지 확인**한다. `codesign --verify` 는 ad-hoc 도 통과시킨다.
- **외장 볼륨 경로에 `MkdirAll` 을 쓰지 않는다.** 언마운트되면 `/Volumes/X` 폴더가 사라지는데, `MkdirAll` 은 내장 디스크에 그 폴더를 새로 만들어 쓰기가 성공해 버린다. 볼륨의 마커 파일을 확인한 뒤 한 단계씩 `Mkdir` 한다.
- 리슨 주소를 특정 IP 에 묶으면 부팅 직후 네트워크가 늦게 오를 때 기동이 실패한다. 묶지 않을 때는 인증·방화벽·포트포워딩 금지로 막는다.

### iOS

- 프로젝트는 XcodeGen `project.yml` 로 생성한다. 공용 코드는 Swift 패키지(`ios/Shared/<Kit>`)에 둔다. 빌드 경고는 0 으로 유지한다.
- **시뮬레이터·`swift test` 통과를 믿지 않는다.** 푸시·ATS·실행 격리 문제는 실기기에서만 드러났다. 푸시는 앱 종료·백그라운드·포그라운드 3상태를 디버거 없이 확인한다.
- 완료 핸들러가 있는 delegate 콜백(`didReceive`·`willPresent` 등)은 `nonisolated … async` 판으로 구현하지 않는다. 백그라운드 스레드에서 핸들러가 불려 앱이 죽는다. `withCompletionHandler` 판으로 받아 `DispatchQueue.main.async` 안에서 처리한다.
- `@MainActor` 안에서 `PHPhotoLibrary.performChanges`·`BGTaskScheduler.register`·`expirationHandler` 블록을 만들면 다른 큐에서 실행될 때 SIGTRAP 으로 죽는다. 컴파일은 통과한다. `nonisolated static` 함수 + `@Sendable` 블록으로 만든다.
- APNs 는 sandbox/production 을 **기기별로 저장**하고 알림마다 호스트를 고른다. 서버 설정 하나로 정하면 설치 방식이 다른 기기는 못 받고 토큰까지 지워진다.
- 내부 CA 로 인증서를 고정하면 ATS 가 delegate 보다 먼저 거부한다. 그 도메인에 한정한 ATS 예외를 두고 검증은 delegate 가 맡는다.

---

## 9. 호스트 설정 기록

프로젝트가 호스트에 패키지 설치·서비스 등록·시스템 설정 변경을 한다면 `docs/host-settings/` 를 만든다. 빠진 변경은 재설치 때 사라지므로 **변경할 때마다 전부 반영**한다.

```
docs/host-settings/
├── README.md                복구 절차 · 호스트 정보 · 변경 설정 전체 표 · 수동 체크리스트 · 변경 이력
├── NN_<주제>.md             설정별 상세
├── Brewfile                 패키지 목록
├── setup.sh                 멱등 일괄 적용 (--dry-run 지원)
└── scripts/check-status.sh  현재 상태 점검
```

CLAUDE.md §8 에 한 줄 추가:

```markdown
- **호스트에 설치·설정·서비스 등록을 하면 전부 기록**한다: `docs/host-settings/` 의 번호 문서 + README 표·변경 이력 + Brewfile + `setup.sh` + `check-status.sh`.
```

비밀값은 넣지 않는다 (`docs/host-settings/secrets/` 를 쓴다면 `.gitignore` 에 추가).

---

## 10. 서비스별 구조 (서비스가 둘 이상일 때)

한 레포에 서비스가 둘 이상이면 **처음부터** 이 구조로 시작한다. 이 템플릿의 원 레포는 뒤늦게 나누느라 파일 90여 개를 옮기고 71개 파일의 링크를 다시 썼다.

```
<project>/
├── CLAUDE.md          서비스 목록 · 골격 · 공통 규칙만
├── docs/              공통 문서만 (코딩 표준, 공통 규칙, 호스트 설정, commands-history)
├── .claude/           settings·hooks·agents·skills·tools·templates + 공통 known-issues·wip·plan
└── <서비스>/
    ├── CLAUDE.md      산출물 · 문서 인덱스 · 빠른 명령 · 이 서비스의 규칙
    ├── docs/          6절 문서
    ├── .claude/       known-issues.md, wip/archive/, plan/
    └── go.mod, Makefile, cmd/, internal/, deploy/, ios/
```

hooks·agents·skills·settings 는 **루트에만** 둔다. Claude Code 는 실행 폴더의 `.claude` 설정만 읽는다.

원본 파일에서 고칠 것:

| 파일 | 변경 |
|---|---|
| 루트 `CLAUDE.md` | §1 → 서비스 목록 표(서비스·상태·역할·진입점), §2 → 위 골격 + 아래 「새 서비스 추가」, 맨 위에 「서비스 작업을 시작하면 먼저 그 서비스의 CLAUDE.md 를 읽는다」 |
| 루트 `CLAUDE.md` §4·§5 | wip·known-issues 위치를 서비스 작업은 `<서비스>/.claude/`, 호스트·공통 작업은 루트로 구분 |
| `.claude/known-issues.md` | 규칙과 호스트·공통 항목만 남기고 서비스별 파일 위치 표 추가. **KI 번호는 레포 전체에서 이어지게** 하고 다음 번호를 적어 둔다 |
| `.claude/wip/README.md` | 재개할 때 모두 스캔: `grep -l 'Status\*\*: in-progress' .claude/wip/*.md */.claude/wip/*.md`. README·`_template.md` 는 루트에만 |
| `.claude/plan/README.md` | 서비스 계획은 `<서비스>/.claude/plan/`, 공통 계획만 루트 |
| `.claude/agents/code-defect-reviewer.md` | 등록 항목 확인 경로를 `<서비스>/.claude/known-issues.md` (공통은 루트)로 |
| `.claude/templates/agent-expert.md` | WIP 경로를 `<서비스>/.claude/wip/` 로 |
| `.claude/settings.json` | `ask` 패턴에 `**/` 를 붙여 모든 서비스에 적용: `Edit(**/*.go)`, `Edit(**/go.mod)`, `Edit(**/*.swift)`, `Edit(**/Makefile)`, `Edit(**/migrations/*.sql)` … (`Write` 도 짝으로) |
| `.gitignore` | `bin/` 등 서비스별 산출물은 3절 패턴이 하위 폴더까지 적용된다. 서비스 고유 항목만 추가 |

서비스 `CLAUDE.md` 머리:

```markdown
# <서비스> — 작업 진입점 (Claude / 개발자용)

<한 줄 설명 — 무엇을 하고 어디서 듣는지>

> 레포 공통 규칙(WIP·Known Issues·Fix Protocol·커밋·코딩 표준)은 [루트 CLAUDE.md](../CLAUDE.md). 운영 안내 [docs/README.md](./docs/README.md), 알려진 지뢰 [.claude/known-issues.md](./.claude/known-issues.md).
```

서비스 `known-issues.md` 머리:

```markdown
# Known Issues — <서비스>

규칙(status·경고·dismiss 처리)은 [루트 known-issues](../../.claude/known-issues.md). KI 번호는 레포 전체에서 이어진다.
```

**새 서비스 추가 체크리스트** (루트 `CLAUDE.md` §2 에 넣는다):

1. 위 골격으로 폴더 생성, `<서비스>/CLAUDE.md` 작성
2. 루트 §1 표와 `.claude/known-issues.md` 표에 행 추가
3. 필요하면 `.gitignore` 추가 — 비밀값 파일은 처음부터 제외
4. 서비스 문서는 `<서비스>/docs/` 에만 둔다

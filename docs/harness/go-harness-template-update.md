# go-harness-template 업데이트 — 최종판 (2026-12-04)

`go-harness-template.tar.gz`(2026-09-25)로 시작해 **아직 그 상태로 돌고 있는 프로젝트**를, 같은 템플릿으로 시작한 원 레포의 최종 하네스 상태로 올리는 문서다. 원 레포는 템플릿 적용 뒤 운영하며 규칙을 더했고(2026-11-09 까지 → 옛 `go-harness-template-additions.md`), 이어서 사내 AI 개발 OS 키트(`update_final`)를 들여와 마지막으로 정리했다(2026-11-29 ~ 12-03). 이 파일 하나에 둘 다 들어 있으므로 **옛 추가분 문서는 따로 필요 없다**.

**Claude 에게 시킬 때**: 이 파일을 프로젝트 루트에 두고 「go-harness-template-update.md 대로 이 프로젝트를 업데이트해줘」. Claude 는 0절 점검부터 하고, 이미 된 절·해당 없는 절은 건너뛴다. 프로젝트가 이미 바꿔 둔 파일은 덮어쓰지 않고 차이를 보고 합친다.

| 절 | 내용 | 적용 | 출처 |
|---|---|---|---|
| 0 | 시작 전 — 상태 점검 · 체크포인트 | 필수 | 새로 |
| 1 | 원본 결함 수정 | 필수 | 추가분 |
| 2 | CLAUDE.md 규칙 (**최상위 제약 「모든 출력은 한국어」** 포함) | 필수 | 추가분 + 최종 |
| 3 | `.gitignore` | 필수 | 추가분 |
| 4 | 코딩 표준 보완 | Go 프로젝트 | 추가분 |
| 5 | `permissions.ask` 추가 (**운영 배포 명령** 포함) | 그 언어·파일을 쓸 때 | 추가분 + 최종 |
| 6 | 문서 골격 (운영 안내·설계·결정·API) | 필수 | 추가분 |
| 7 | 빌드·배포 관습 | 상시 구동 서비스 | 추가분 |
| 8 | 구현 공통 규칙 (**시험·검증** 등 추가) | 해당 항목만 | 추가분 + 최종 |
| 9 | 호스트 설정 기록 | 호스트에 설치·설정을 바꿀 때 | 추가분 |
| 10 | 서비스별 구조 | 서비스가 둘 이상일 때 | 추가분 + 최종 |
| 11 | **공통 로그 규격 `logx`** | Go 서비스 | 최종 |
| 12 | **설계 추적 (재귀적 검증)** — 도구·hook·검증 에이전트 | 필수 (도구 설치), 적용 영역은 고른다 | 최종 (`update_final`) |
| 13 | 마무리 — 확인 · 커밋 | 필수 | 새로 |
| 부록 A | 파일 원본 + 꺼내기 스크립트 | 11·12절에서 사용 | |
| 부록 B | 유래 · 버전 기록 | 참고 | |

---

## 0. 시작 전

### 0.1 선행 도구

`jq`, `perl`, `python3`(3.9 이상), git 저장소. hook 과 12절 도구가 쓴다.

```bash
for c in jq perl python3 git; do command -v $c >/dev/null || echo "없음: $c"; done
git rev-parse --show-toplevel
```

### 0.2 상태 점검 — 무엇이 이미 되어 있나

프로젝트 루트에서 실행한다. `[없음]` 인 절만 진행한다. 다른 이름·위치로 이미 해 둔 것이 있으면 그쪽을 살린다.

```bash
chk() { if eval "$2" >/dev/null 2>&1; then echo "  [있음] $1"; else echo "  [없음] $1"; fi; }
chk "1  템플릿을 .claude/templates 로 이동"        "test -d .claude/templates"
chk "1  cmdhist.sh macOS stat 수정"                "grep -q \"stat -f '%m'\" .claude/hooks/cmdhist.sh"
chk "1  review-reminder.sh Agent tool 이름"        "grep -q '(Agent tool,' .claude/hooks/review-reminder.sh"
chk "2  최상위 제약 (모든 출력은 한국어)"          "grep -q '최상위 제약' CLAUDE.md"
chk "2  작업 방식 절 (권장안으로 진행)"            "grep -q '권장안' CLAUDE.md"
chk "2  Git 커밋 규칙 (한글 메시지)"               "grep -q '커밋 메시지' CLAUDE.md"
chk "3  .gitignore"                                "test -f .gitignore"
chk "6  결정 기록 docs/decisions.md"               "ls docs/decisions.md || ls */docs/decisions.md"
chk "8  구현 공통 규칙 docs/12_engineering-rules.md" "test -f docs/12_engineering-rules.md"
chk "11 로그 규격 docs/logging.md"                 "test -f docs/logging.md"
chk "12 설계 추적 도구"                            "test -f .claude/tools/spec/spec_trace.py"
chk "12 설계 추적 hook 등록"                       "grep -q spec-reminder .claude/settings.json"
chk "12 검증 에이전트"                             "test -f .claude/agents/design-doc-verifier.md"
```

### 0.3 체크포인트

여러 절에 걸친 작업이므로 `.claude/wip/<오늘>-harness-update.md` 를 `_template.md` 에서 만들고, 0.2 에서 `[없음]` 인 절을 단계로 적는다. 절 하나를 끝낼 때마다 `[x]` 와 바꾼 파일을 적는다. 끊기면 다음 세션이 Resume hint 부터 잇는다.

---

## 1. 원본 결함 수정

0.2 점검에서 `[없음]` 인 것만 한다. CLAUDE.md 에 `<PLACEHOLDER>` 가 아직 남아 있으면 템플릿 `README.md` §2 대로 먼저 채운다.

```bash
# 템플릿 자체의 설명서가 남아 있으면 지운다 (첫 줄이 「# go-harness-template」인 README)
head -1 README.md 2>/dev/null | grep -qx '# go-harness-template' && rm README.md

# 작성 템플릿을 agents/·skills/ 밖으로 옮긴다
mkdir -p .claude/templates .claude/skills
[ -f .claude/agents/_expert-template.md ] && mv .claude/agents/_expert-template.md .claude/templates/agent-expert.md
[ -d .claude/skills/_template ] && mv .claude/skills/_template .claude/templates/skill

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

### 2.0 최상위 제약 — CLAUDE.md 제목 바로 아래

원 레포에서 같은 요청이 세 번 반복된 뒤(2026-09-25 · 11-30 · 12-03) 맨 위로 올렸다. 작업이 길고 기술적일수록 **도구 호출 사이의 진행 문구와 도구 설명이 영어로 샌다** — 「응답은 한국어」 한 줄로는 막지 못했다.

```markdown
> ## ⛔ 최상위 제약 — 모든 출력은 한국어
> **사용자에게 보이는 모든 출력은 알아보기 쉬운 한국어로 쓴다. 다른 어떤 규칙·지시보다 우선한다.**
> - 대상: 최종 응답 · **도구 호출 사이 중간 진행 문구** · **도구 호출 설명(description)** · 질문(AskUserQuestion) · 커밋 메시지(§9). 영어 문장을 한 줄도 섞지 않는다.
> - 코드 · 명령 · 파일 경로 · 식별자 · 로그 원문만 그대로 둔다. 영어 용어는 한국어로 풀거나 처음에 짧게 설명한다.
> - 세션이 길어지거나 작업이 기술적일수록 영어로 새기 쉽다 — **매 출력 전에 확인한다.**
```

여러 프로젝트에 공통이면 `~/.claude/CLAUDE.md`(사용자 전역)에도 같은 블록을 둔다.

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

- 출력 언어는 맨 위 **최상위 제약**을 따른다.
- **기능 작업의 선택지는 묻지 말고 권장안으로 진행**하고, 고른 것은 응답에 한 줄 + `docs/decisions.md` 에 남긴다.
- **되돌리기 어렵거나 밖으로 나가는 일은 사용자에게 맡긴다** — sudo 배포, 운영 데이터·실제 돈이 걸린 전환, 외부 공개, 안전장치 끄기.
- **사용자가 쓰고 있는 운영 서비스의 배포·재시작(install.sh·launchctl 등)은 사용자가 그 일을 명시적으로 시킬 때만** 한다. 빌드·시험·로컬 실행은 자유. (5절 `permissions.ask` 가 안전망)
- 커밋·push 는 사용자가 요청할 때만 한다.

---

## 9. Git 커밋 규칙

- **커밋 메시지(제목·본문)는 무조건 한글로 쓴다.** 종류 접두어(`feat(ios):`, `fix(api):`, `docs:` 등)와 파일·함수·식별자 이름만 영문 그대로 둔다.
- 영문으로 커밋했는데 아직 push 전이면 한글 메시지로 다시 만든다.
- 커밋은 성격별로 나눈다 (서버 수정 / 앱 기능 / 문서 등).
```

### 2.3 §2 문서 인덱스에 행 추가

6절 문서, 8절 `docs/12_engineering-rules.md`, 11절 `docs/logging.md`, 12절 `docs/design-trace.md` 를 만들면 표에 등록한다.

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
| 공용 Go 모듈 (10·11절) | `common/**/*.go`, `common/go.mod` |

**운영 배포 명령** — 사용자가 접속 중인 서비스를 Claude 가 실수로 다시 띄우지 않게 `Bash(...)` 도 `ask` 에 넣는다 (2절 「작업 방식」 규칙의 안전망):

```json
"Bash(*deploy/install.sh*)",
"Bash(*deploy/setup-db.sh*)",
"Bash(*launchctl*com.<org>.<바이너리>*)",
"Bash(*/usr/local/bin/<바이너리>*)"
```

패턴은 명령 앞뒤에 무엇이 붙어도 걸리도록 `*` 로 감싼다 (`cd x && bash deploy/install.sh` 도 잡힘).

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
- sqlc(1.31)를 쓰면 쿼리 파일은 **주석까지** ASCII 전용으로 쓴다. 멀티바이트가 있으면 위치가 밀려 다른 쿼리에서 구문 오류가 난다. `BETWEEN sqlc.arg(a) AND sqlc.arg(b)` 는 인자가 빠지므로 `>=`·`<=` 로 쓰고, 생성 뒤 `Params` 필드 수를 확인한다.

### 외부 호출·계약

- 외부 호출은 인터페이스 뒤에 두고 테스트는 Fake 로 한다. 실제 바이너리·네트워크 시험은 `-tags integration`.
- **되돌릴 수 없는 요청**(주문·결제 등)은 전송 실패 시 재시도하지 않는다. 응답이 유실되면 `unknown` 으로 두고 조회로 맞춘다.
- 계약을 바꾸면 설계 문서·픽스처·서버·클라이언트를 **같은 변경**에서 고친다. 기존 필드의 의미는 바꾸지 않고 선택 필드·새 종류로만 더한다. gRPC 는 필드 번호를 재사용하지 않고 enum 0 은 UNSPECIFIED 로 둔다.
- 판정·규칙은 순수 함수로 분리해 단위 테스트한다.
- 밖에서 열리는 상태 주소(`/healthz`)는 `ok`/`fail` 만 낸다. DB·Redis 오류 문구를 그대로 내보내면 내부 주소·구성이 샌다.
- 서명·HMAC 키는 옛 키를 함께 받는 이행 기간 없이 바꾸지 않는다. 원 레포에서는 키를 바꾸면 모든 계정이 「변조」로 판정되어 동결되는 구조였다.
- AI 모델에는 **범주형 판단**만 받고, 안전과 직결되는 숫자는 서버의 고정 대응표 + 안전 범위로 만든다. 모델 이름은 설정값으로 둔다.
- Go 는 다른 모듈의 `internal` 을 import 할 수 없다. 재사용할 때는 복사하고 출처를 주석으로 남긴다.

### 시험·검증

- 로그는 11절 규격을 따르고, 동작 규칙은 12절 설계 추적으로 문서·코드·시험을 잇는다.
- DB·Redis 를 붙인 통합 시험은 **운영과 분리된 임시 인스턴스**로 한다 — 시험마다 임시 폴더·다른 포트(예: PostgreSQL 55432, Redis 56379 `--save ""`)로 띄우고 끝나면 지운다. 시험 코드가 스스로 **운영 포트·운영 DB 이름·운영 설정 경로(`/etc/<프로젝트>/`)면 시작을 거부**한다. 빌드 태그(`-tags itest`)로 평소 `make test` 와 나눈다.
- 새 시험은 대상 코드를 일부러 망가뜨려 실패하는지 확인한 뒤 원복한다 (이름만 비슷한 시험을 걸러 낸다).

### 웹 UI

- 빌드 없는 HTML·CSS·JS 를 `go:embed` 로 서빙한다.
- 화면은 DOM API 로만 만든다. `innerHTML`·인라인 스크립트·style 속성은 금지하고 CSP 를 걸며, 이를 `web_test.go` 로 검사한다. 로그·제목 같은 외부 문자열은 남이 쓴 글이다.
- 가짜 엔진으로 띄우는 `make web-demo` 를 두어 화면을 확인한다.
- Safari 만 보지 말고 **헤드리스 Chrome 으로도** 확인한다. 캔버스·WebGL 은 엔진과 화면 배율(1.25·1.5 같은 소수 배율)에 따라 통째로 빈칸·검은 칸이 된다 — Windows Chrome·Edge 에서만 보이던 문제를 Mac 에서 재현할 수 있다.
- 밖에서 열리는 화면은 쓰기 기능을 최소로 하고, 세션·CSRF·IP 별 로그인 실패 제한을 둔다.

### macOS 상시 서비스

- **LaunchDaemon** 으로 등록한다. `brew services` 는 LaunchAgent 라 로그인해야 뜬다.
- **ad-hoc 서명 바이너리는 재빌드마다 전체 디스크 접근 권한이 풀린다** (cdhash 로 식별). 데몬은 `running` 인데 로그가 비고 포트가 안 열리는 증상으로 나타나며, 터미널 실행은 터미널 권한을 물려받아 드러나지 않는다. 자체 인증서 + 고정 식별자로 서명하고, 서명 뒤 **식별자와 인증서까지 확인**한다. `codesign --verify` 는 ad-hoc 도 통과시킨다.
- **외장 볼륨 경로에 `MkdirAll` 을 쓰지 않는다.** 언마운트되면 `/Volumes/X` 폴더가 사라지는데, `MkdirAll` 은 내장 디스크에 그 폴더를 새로 만들어 쓰기가 성공해 버린다. 볼륨의 마커 파일을 확인한 뒤 한 단계씩 `Mkdir` 한다.
- 리슨 주소를 특정 IP 에 묶으면 부팅 직후 네트워크가 늦게 오를 때 기동이 실패한다. 묶지 않을 때는 인증·방화벽·포트포워딩 금지로 막는다.
- 데몬 설정 파일을 고치면 그 데몬의 검사 명령으로 확인한 뒤 재시작한다. 도구마다 문법이 달라 사고가 난다 — mosquitto 는 ACL 줄 끝 주석을 규칙으로 읽어 ACL 전체를 거부하고 브로커가 꺼졌다.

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
├── common/            공용 Go 모듈 (11절 logx) — 서비스 go.mod 에서 replace common => ../common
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
4. `.claude/settings.json` `ask` 에 그 서비스의 코드 경로 (전역 `**/` 패턴이면 생략), 운영 배포 명령 (5절)
5. Go 서비스면 `go.mod` 에 `require common v0.0.0` + `replace common => ../common`, 프로세스 모듈 이름 6자리를 `docs/logging.md` 표에 (11절)
6. 서비스 문서는 `<서비스>/docs/` 에만 둔다

---

## 11. 공통 로그 규격 `logx` (Go 서비스)

프로세스마다 다르던 로그를 한 형식으로 맞춘다. 한 줄 = `시각 레벨 모듈 {JSON}`, 레벨은 `CRI·ERR·WRN·INF·TRC·DBG` 여섯, **모든 호출에 고정 영문 `event` 키**. 원 레포는 게임 서비스에서 먼저 만든 뒤(2026-11-26) 모든 서버 공용 모듈로 옮기고, 다섯 서버의 기존 호출 495곳에 `event` 를 붙였다(2026-11-30).

1. **규격 문서** — 부록 A 의 `docs/logging.md` 를 두고 「모듈 이름」 표에 이 프로젝트의 프로세스(바이너리)마다 6자리 대문자 이름을 채운다.
2. **코드** — 원 레포 `common/logx/` 7개 파일(시험 포함 약 1,700줄, **표준 라이브러리만** 사용)을 복사한다.
   - 단일 서비스: `internal/logx/` 에 두고 `package logx` 그대로. import 는 `<모듈 경로>/internal/logx`.
   - 서비스가 여럿: 루트 `common/` 모듈(`common/go.mod` = `module common`)에 두고, 각 서비스 `go.mod` 에 `require common v0.0.0` + `replace common => ../common`. 빌드는 레포 체크아웃 안에서만 된다 (Makefile·install.sh 모두 그렇게).
   - 원 레포에 접근할 수 없으면 `docs/logging.md` 를 요구사항으로 삼아 `log/slog` Handler 로 새로 쓰고, 2·3·4절 각 문장을 시험으로 만든다.
3. **기존 호출 옮기기** — `slog` 를 쓰고 있었다면 로거 생성부만 `logx.New` 로 바꾸고, 모든 호출에 `"event", "<대상>_<동작>[_failed]"` 를 붙인다. 빠진 곳 찾기:
   ```bash
   grep -rnE '\b(pLog|slog|log)\.(Info|Warn|Error|Debug)(Context)?\(' --include='*.go' . | grep -v '"event"' | grep -v _test.go
   ```
   HTTP 서버는 가장 바깥에 `logx.Middleware` 를 씌우고, 옛 접근 로그 미들웨어는 지운다.
4. **읽는 쪽** — 배포 뒤 점검(`deploy/smoke.sh`)·감시 도구가 옛 형식(`"level":"ERROR"`)을 셌다면 헤더 `CRI|ERR` 도 세도록 고친다.
5. **문서·규칙** — CLAUDE.md 문서 표에 `docs/logging.md` 를 **굵게** 넣고 한 줄: 「로그를 남기는 코드는 `event` 키를 붙인다」. 서비스가 여럿이면 10절 「새 서비스 추가」 체크리스트에 「`go.mod` 에 common replace, 모듈 이름 6자리를 `docs/logging.md` 표에」.
6. **확인** — `go vet ./... && go test -race ./...`, 서비스를 한 번 띄워 `started` 줄이 새 형식인지 본다.

---

## 12. 설계 추적 (재귀적 검증)

`update_final` 키트에서 들여와 원 레포 모든 서버에 적용한 것. 설계문서의 요구사항마다 ID 를 달고, 코드·시험 파일 머리에 같은 ID 마커를 단다. 코드를 고치면 hook 이 걸린 요구사항을 알려 주고, 독립 검증 에이전트가 「문서 문장 ↔ 코드 동작 ↔ 시험」을 판정한다. 어긋남이 0 이 될 때까지 문서나 코드를 고쳐 다시 돈다.

원 레포 시범(결과 조정 영역 하나): 검증 8회 만에 어긋남 0, **코드 결함 6건**을 찾아 고쳤고 시험 약 25개를 더했다. 영역 하나에 반나절.

### 12.1 파일 놓기

부록 A 의 꺼내기 스크립트로 아래 파일을 만든다 (있는 파일은 건너뛴다).

| 파일 | 역할 |
|---|---|
| `.claude/tools/spec/spec_trace.py` | 구조 검사 W1~W8, `--changed` 재검증 대상, `--file` (hook 용). **단일 서비스 레포(루트 `docs/design/`)와 서비스별 구조(`<서비스>/docs/design/`) 둘 다 지원** |
| `.claude/tools/spec/check_design_marker_placement.py` | 마커를 빌드가 깨지는 자리(cgo preamble·`//go:build` 직후 등, M1~M6)에 넣었는지 검사 |
| `.claude/hooks/spec-reminder.sh` | 마커 파일·설계문서를 고치면 걸린 ID 와 재검증 방법을 알림 (경고만, 차단 안 함) |
| `.claude/agents/design-doc-verifier.md` | 독립 검증 에이전트 — 읽기 전용, ID 마다 PASS·FAIL·확인 불가 |
| `docs/design-trace.md` | 규칙 — ID·표 형식·마커·고리·도입 순서 |

### 12.2 hook 등록

`.claude/settings.json` 의 `PostToolUse` → `Edit|Write|MultiEdit` 항목 `hooks` 배열에 review-reminder 다음으로 넣는다.

```json
{
  "type": "command",
  "command": "bash \"$CLAUDE_PROJECT_DIR/.claude/hooks/spec-reminder.sh\" 2>/dev/null || true"
}
```

손으로 고치기 어려우면:

```bash
jq '(.hooks.PostToolUse[] | select(.matcher=="Edit|Write|MultiEdit") | .hooks) += [{"type":"command","command":"bash \"$CLAUDE_PROJECT_DIR/.claude/hooks/spec-reminder.sh\" 2>/dev/null || true"}]' \
  .claude/settings.json > .claude/settings.json.new && mv .claude/settings.json.new .claude/settings.json
jq . .claude/settings.json >/dev/null && echo "settings.json 정상"
```

### 12.3 CLAUDE.md 에 넣을 것

§2 문서 인덱스(또는 공통 문서 표)에:

```markdown
| [docs/design-trace.md](./docs/design-trace.md) | 설계 추적 (재귀적 검증) 규칙 — 요구사항 ID ↔ 코드·시험 마커 |
| `.claude/tools/spec/spec_trace.py` | **설계 추적 검사** — `docs/design/*.md` 요구사항 ID ↔ 코드·시험 머리 마커 `SPEC:` 양방향 확인, `--changed` = 바뀐 파일에 걸린 ID·재검증 대상. hook `spec-reminder.sh` 가 마커 파일·설계문서를 고치면 알림 (경고만) |
```

§3 에이전트 표에:

```markdown
| 설계문서 ↔ 코드 ↔ 시험 독립 검증 (읽기 전용) | `design-doc-verifier` |
```

### 12.4 첫 영역 만들기

1. 돈·권한·데이터 손실이 걸린 영역 하나를 고른다.
2. `docs/design/README.md` — 영역·ID 머리 표:
   ```markdown
   # 설계문서 (design/) — 요구사항 ID 로 코드·시험과 잇는다

   규칙은 [docs/design-trace.md](../design-trace.md). 이 문서는 영역·ID 목록만.

   | 영역 | ID 머리 | 문서 | 상태 |
   |---|---|---|---|
   | 주문 | `AP-ORD-` | [order.md](./order.md) | active |
   ```
3. `docs/design/<영역>.md` — 요구사항 표(`docs/design-trace.md` §2). 기존 `docs/plan.md` 의 해당 절은 옮기고 원래 자리엔 링크.
4. 그 영역의 코드·시험 파일 **전부**에 마커를 한 번에 단다.
5. `python3 .claude/tools/spec/spec_trace.py` 경고 0 → `design-doc-verifier` 에 ID 목록과 기준선 `HEAD` 를 넘겨 판정 → FAIL 을 고치고 다시 (어긋남 0 까지). 찾은 결함은 known-issues 로, 코드 수정은 사용자 보고 뒤.

### 12.5 확인

```bash
python3 -m py_compile .claude/tools/spec/*.py && bash -n .claude/hooks/spec-reminder.sh
python3 .claude/tools/spec/spec_trace.py            # 설계문서가 아직 없으면 아무것도 출력하지 않는다
# hook 이 실제로 알리는지 (마커 단 파일 경로로)
printf '{"tool_input":{"file_path":"%s"}}' "$PWD/internal/order/order.go" | bash .claude/hooks/spec-reminder.sh
```

### 12.6 들이지 않은 것

- `update_final` 키트의 **RAG 문서 검색 도구** — 키트와 함께 원 레포에 남기지 않았다. 필요하면 로컬 임베딩(Ollama + `bge-m3`)으로 직접 만든다 (원 레포에서도 계획만 있고 미착수). 그 전에는 문서도 grep 으로 찾는다.
- **커밋 차단** — 도구는 경고만 한다. CI 에서 막고 싶으면 `spec_trace.py --strict` (경고가 있으면 종료 코드 1).

---

## 13. 마무리

### 13.1 확인

```bash
jq . .claude/settings.json >/dev/null && echo "settings.json 정상"
for f in .claude/hooks/*.sh; do bash -n "$f" || echo "문법 오류: $f"; done
chmod +x .claude/hooks/*.sh .claude/tools/spec/*.py 2>/dev/null
ls .claude/agents/                       # <module>-expert·_template 같은 자리표시자가 없어야 한다 (1절)
python3 .claude/tools/spec/spec_trace.py
go vet ./... && go test -race -count=1 ./...   # Go 프로젝트 (서비스가 여럿이면 서비스마다)
```

- settings·agents 는 **세션을 시작할 때** 읽힌다. 마친 뒤 Claude Code 를 새로 열어 hook(설계 추적 알림·결함 리뷰 알림)이 뜨는지 한 번 본다.
- 0.2 점검 스크립트를 다시 돌려 모두 `[있음]` 인지 본다 (해당 없어 건너뛴 절 제외).

### 13.2 커밋

성격별로 나눈다. 메시지는 한글 (2절 Git 커밋 규칙).

| 순서 | 예 |
|---|---|
| 1 | `chore: 하네스 원본 결함 수정 · 작성 템플릿 이동` (1절) |
| 2 | `docs: CLAUDE.md 규칙 — 최상위 제약 · 작업 방식 · 커밋 규칙` (2·4·6·8절) |
| 3 | `chore: .gitignore · permissions.ask` (3·5절) |
| 4 | `chore: 설계 추적 도구 · hook · 검증 에이전트` (12절) |
| 5 | `feat: 공통 로그 logx` · `refactor: 로그 호출에 event 키` (11절) |

끝나면 체크포인트를 `Status: done` 으로 바꿔 `archive/` 로 옮기고, 이 파일은 지우거나 `docs/` 로 옮긴다 (루트에 두면 다음 사람이 다시 적용하려 할 수 있다).

---

## 부록 A. 파일 원본

### 꺼내기 스크립트

이 파일에 든 파일들을 만든다. **이미 있는 파일은 건너뛴다** (`--force` 로 덮어쓰기, `--dry-run` 으로 목록만). 프로젝트 루트에서:

```bash
python3 - go-harness-template-update.md --dry-run <<'PYEOF'
import os, re, sys
szMd = sys.argv[1]; bForce = "--force" in sys.argv; bDry = "--dry-run" in sys.argv
szText = open(szMd, encoding="utf-8").read()
for m in re.finditer(r"^<!-- file: (\S+) -->\n````[^\n]*\n(.*?)\n````$", szText, re.M | re.S):
    szPath, szBody = m.group(1), m.group(2) + "\n"
    if os.path.exists(szPath) and not bForce:
        print(f"건너뜀 (있음): {szPath}"); continue
    if bDry:
        print(f"만들 파일: {szPath} ({len(szBody.splitlines())}줄)"); continue
    os.makedirs(os.path.dirname(szPath) or ".", exist_ok=True)
    open(szPath, "w", encoding="utf-8").write(szBody)
    if szPath.endswith((".sh", ".py")):
        os.chmod(szPath, 0o755)
    print(f"만듦: {szPath}")
PYEOF
```

목록을 확인한 뒤 `--dry-run` 을 빼고 다시 실행한다. 서비스가 여럿인 구조에서 `docs/logging.md`·`docs/design-trace.md` 는 루트 `docs/`(공통 문서)에 둔다.

### `docs/logging.md`

11절 — 공통 로그 규격. 「모듈 이름」 표를 채운다.

<!-- file: docs/logging.md -->
````markdown
# 공통 로그 규격 — `logx`

모든 Go 프로세스는 로그 모듈 하나(`logx` — 단일 서비스는 `internal/logx`, 서비스가 여럿이면 루트 공용 모듈 `common/logx`)로 같은 형식·같은 레벨을 쓴다.

---

## 1. 레벨 (높은 → 낮은)

| 헤더 | 레벨 | 뜻 | 예 | 기본(INFO)에서 |
|---|---|---|---|---|
| `CRI` | CRITICAL | 서비스 전체나 데이터 정합성이 위험 — 즉시 사람 | 요청 처리 패닉, 서비스 비정상 종료(`service_failed`), 원장 불일치 | 출력 + fsync(파일 출력일 때) |
| `ERR` | ERROR | 성공했어야 할 작업 실패 | 5xx 응답, 저장 실패 | 출력 |
| `WRN` | WARN | 예상 밖이지만 자동으로 처리됨 | 재시도, 거절, 느린 요청 | 출력 |
| `INF` | INFO | 생명주기·업무상 의미 있는 상태 변화. **요청마다 찍지 않음** | 기동·종료, 정기 작업 결과 | 출력 (**기본**) |
| `TRC` | TRACE | 요청·세션 흐름 추적 (INFO 와 DEBUG 사이) | 요청 하나 = 한 줄(처리 시간) | 꺼짐 — 조사할 때 그 서비스만 켬 |
| `DBG` | DEBUG | 개발자용 내부 상태 | | 꺼짐 |

- 설정: `log_level` — `critical | error | warn | info | trace | debug`, 대소문자·3자리 약어(`CRI`·`TRC` …)·`warning` 도 받는다. **모르는 값이면 설정 검사·기동이 실패**한다. 바꾸면 재시작.
- 코드: `pLog.Info/Warn/Error`, `logx.Trace(pLog, …)` · `logx.TraceCtx(ctx, pLog, …)` · `logx.Critical(pLog, …)`.

## 2. 한 줄 형식

```
20261130T221203.481 INF APISRV {"event":"started","msg":"started","version":"1.4.0","db":"…"}
20261130T221203.512 TRC APISRV {"event":"http_request","msg":"요청 처리","request_id":"a7f3…","comp":"api","method":"GET","path":"/v1/orders","status":200,"duration_ms":4.21,"bytes":312,"ip":"203.0.113.9"}
20261130T131203.530Z CRI WORKER {"event":"settle_failed_locked","msg":"정산 실패 — 금액이 묶여 있음","user_id":"…"}
```

| 자리 | 규칙 |
|---|---|
| 시각 | `YYYYMMDDTHHMMSS.mmm` — **현지 시각이면 접미사 없음(기본)**, UTC 면 끝에 `Z` |
| 레벨 | 3자리 `CRI` `ERR` `WRN` `INF` `TRC` `DBG` |
| 모듈 | 6자리 대문자·숫자 = **프로세스** (아래 표). 구성 요소는 JSON 의 `comp` |
| JSON | `event`(고정 영문 `snake_case`) · `msg` 가 먼저, 나머지 문맥 필드 |

**모듈 이름** — 새 프로세스를 만들면 이 표에 넣는다 (같은 로그를 합쳐 볼 때 겹치지 않게).

| 프로세스 | 모듈 |
|---|---|
| `<바이너리>` | `<6자리>` |

**JSON 필드 규칙**
- 키는 `snake_case`, 단위는 이름 끝(`_ms`·`_bytes`·`_sec`). 같은 대상은 프로세스와 상관없이 같은 키: `request_id` · `user_id` · `comp` · `err` · `duration_ms` · `count`.
- `time.Duration` 값은 밀리초 숫자, 문자열 값은 2,048바이트에서 자름, 패닉 스택은 `stack` 한 필드.
- **`event` 는 모든 호출에 붙인다** — 없으면 `"unspecified"` 로 나가니 리뷰에서 잡는다.
- **이름 짓기**: 무엇이 일어났는지를 영문 `snake_case` 로 — `<대상>_<동작>[_failed]` (예: `db_open_failed`, `config_version_created`, `login_throttled`). 실패는 `_failed` 로 끝낸다. 같은 일은 프로세스가 달라도 같은 이름 (`login_failed`, `http_panic`).
- `msg` 문구는 사람이 읽는 설명이라 고쳐도 되지만, `event` 는 필터·집계·알림이 거는 이름이라 **바꾸지 않는다**.

**남기지 않는 것 — 출력기가 강제**
- 키 이름에 `password` `token` `secret` `authorization` `cookie` `hmac` `jwt` `ticket` `database_url` `dsn` `api_key` 가 들어가면 값이 `***` (끝이 `_ref` 인 키는 예외 — `logx.Ref` 해시 앞자리).
- 요청 줄에는 쿼리 문자열을 남기지 않는다. 경로에 비밀값이 들어가는 주소는 `logx.MiddlewareWith` 의 경로 가림 함수로 가린다.

## 3. 요청 추적 — `logx.Middleware` (HTTP 서버마다 가장 바깥)

- 요청마다 새 **요청 ID**(받은 `X-Request-Id` 는 믿지 않음 — 앞단이 우리 서비스일 때만 신뢰 옵션) → 응답 헤더 `X-Request-Id`, 요청 context. `pLog.InfoContext(ctx, …)` 로 남기면 `request_id` 가 붙는다.
- 끝날 때 한 줄 `http_request`: `method` · `path` · `status` · `duration_ms` · `bytes` · `ip`. **TRC** — 5xx 면 ERR, 패닉이면 CRI(+500), 느리면 WRN(기준 시간 설정 시).
- 응답을 쓰기 시작한 뒤 패닉이면 연결을 끊는다(`http.ErrAbortHandler`, `aborted: true`) — 반쯤 쓴 본문이 정상 완료로 가지 않게. 안쪽 복구 미들웨어는 `logx.ResponseStarted(w)` 로 안다.
- 요청 수는 레벨과 상관없이 항상 센다 (started = Σcompleted + in_flight).

## 4. 출력

- **프로세스마다 큐 하나 + 출력 고루틴 하나.** 큐가 차면 TRC·DBG·INF 는 버리고 WRN 이상은 1초까지 기다린 뒤 버린다 (`log_dropped` 줄). WRN·ERR 같은 `event` 가 1초에 20줄을 넘으면 `log_suppressed` 한 줄로 묶는다 (CRI·TRC 는 억제 안 함).
- 기본은 **stderr** — launchd·systemd 가 파일로 받고 회전은 바깥에서. 직접 파일로 쓸 때만 크기 회전·gzip·보관 기간·디스크 여유 감시.
- **CLI** — 동기 모드: 큐 없이 부른 자리에서 바로 써서 화면 출력과 순서가 섞이지 않는다.
- 끝날 때 `Close()` — 큐를 비운다. 데몬은 `run` 이 오류로 끝나면 그 이유를 CRI `service_failed` 로 남긴 뒤 닫는다.

## 5. 읽는 쪽

- 오류만: `grep -E '^[0-9T.]+Z? (CRI|ERR) ' <로그 파일>`
- 배포 뒤 점검(smoke)은 마지막 `"event":"started"` 뒤의 `CRI|ERR` 줄 수를 센다.

## 6. 코드에서

```go
pLogx, err := logx.New(logx.Options{M_szModule: "APISRV", M_szLevel: pstrConfig.M_szLogLevel})
if err != nil {
	return err
}
pLog := pLogx.Slog()            // slog 기본 로거로도 등록된다
defer pLogx.Close()
pLog.Info("정기 정리 끝", "event", "cleanup_done", "count", iCount)
logx.Critical(pLog, "원장 불일치", "event", "ledger_mismatch", "user_id", szUserId)
```

- `logx` 를 고치면 그것을 쓰는 모든 프로세스를 다시 빌드·시험한다.
````

### `docs/design-trace.md`

12절 — 설계 추적 규칙.

<!-- file: docs/design-trace.md -->
````markdown
# 설계 추적 — 설계문서 ↔ 코드 ↔ 시험 (재귀적 검증)

`docs/design/`(서비스가 여럿이면 `<서비스>/docs/design/`)의 문서가 **요구사항마다 ID** 를 달고, 그 요구사항을 구현하는 코드와 확인하는 시험 파일을 적는다. 코드·시험 파일은 머리에 같은 ID 마커를 단다. 둘이 서로를 가리키므로 한쪽이 바뀌면 다른 쪽을 다시 본다 — **재귀적 검증** (어긋남 0 까지).

- 도구: `.claude/tools/spec/spec_trace.py` (구조 검사 W1~W8 · `--changed` 재검증 대상 · `--file`) · 마커 위치 검사기 `check_design_marker_placement.py` · hook `spec-reminder.sh` (경고만) · 에이전트 `design-doc-verifier` (읽기 전용 판정)
- 영역·ID 머리 목록: `docs/design/README.md`

## 1. ID

- `<머리>-<영역>-NN` (정규식 `[A-Z]{2,4}-[A-Z]{2,5}-\d{2}`). 머리는 프로젝트(서비스가 여럿이면 서비스마다) 2~4자 — 예: `AP-ORD-01`
- 한 번 쓴 ID 는 다시 쓰지 않는다. 없앤 요구사항은 행을 남기고 상태 `폐기`.
- 기존 번호(결정 D·KI·시험 TC 등)는 지우지 않고 「근거」 칸에 적는다.

## 2. 요구사항 표 형식

```
| ID | 요구사항 | 근거 | 구현 | 시험 | 상태 |
|---|---|---|---|---|---|
| AP-ORD-01 | 검사 가능한 문장 (조건·값·순서·예외·오류 코드) | D12 · KI-007 | `internal/order/order.go` · `internal/order/*_handler.go` | `internal/order/order_test.go` | active |
```

- 「구현」·「시험」 칸의 **백틱 경로**가 검사 대상 (서비스 폴더 기준, 글롭 `*` 허용). 함수 이름은 백틱 밖에 쓴다.
- 시험이 없으면 `없음` — 도구가 W5 로 알린다 (공백을 숨기지 않는다). DB·외부 서비스·실기기가 있어야 확인되는 부분은 괄호로 「확인 불가」를 적는다.
- 상태: `active` · `미구현` · `폐기` (미구현·폐기는 시험 없음 경고 제외).

### 문장 쓰는 법 (시범에서 배운 것)
- **코드에서 확인한 것만** 쓴다. 넓게 쓰면 다음 검증이 반례(예외 경로·종류별 차이)를 찾아 FAIL.
- 「시험」 칸에는 **그 주장을 실제로 단언하는 시험**만. 이름만 비슷한 시험은 넣지 않는다.
- 새 시험은 해당 코드를 일부러 망가뜨려 실패하는지 확인한 뒤 원복한다.

## 3. 코드·시험 마커

| 파일 | 위치 | 형식 |
|---|---|---|
| Go | `package` 줄 다음 (앞뒤 빈 줄 — `//go:build`·cgo 와 떨어뜨림) | `// SPEC: AP-ORD-01, AP-ORD-03` 다음 줄 `// @design: docs/design/order.md` |
| JS·CSS·Swift·C/C++ | 첫 설명 주석 다음 (C/C++ 는 `#include` 앞, 매크로 연속줄 사이 금지) | `// SPEC: …` · `/* SPEC: … */` |
| SQL | 첫 줄 다음 | `-- SPEC: …` |
| 셸·Python | shebang·설명 다음 | `# SPEC: …` |

- 마커 = 그 파일이 구현·시험하는 **모든** ID. 경로에 라인 번호 금지 (코드가 바뀌면 어긋남).
- 영역 문서를 만들 때 그 영역 파일 전부에 한 번에 단다 (미루면 「나중에 달 것」 표시가 쌓인다).
- 브라우저·앱으로 나가는 파일의 마커에는 ID·문서 경로 말고 다른 내용을 적지 않는다.
- 시험 파일 판정: `_test.go` · `tests/`·`test/`·`Tests/` 폴더 · `test_*` 이름 · `.test.js` · 이름에 `check`.

## 4. 고리 — 고칠 때마다

1. 코드를 고치면 hook 이 그 파일의 ID·설계 행을 알려 준다 → 동작이 바뀌었으면 설계 행 문장·시험을 같이 맞춘다.
2. 작업 끝: `python3 .claude/tools/spec/spec_trace.py --changed` (서비스 하나만: `--server <서비스>`, 단일 서비스 레포는 `--server .`) → 다시 볼 ID·파일.
3. `design-doc-verifier` 에 그 ID 와 기준선(git HEAD)을 넘겨 판정 → FAIL 은 문서나 코드를 고치고 2로 (어긋남 0 까지). 판정이 찾은 결함은 known-issues 로, 코드 수정은 사용자 보고 뒤.
4. 전체 점검: `python3 .claude/tools/spec/spec_trace.py` (경고만 — 차단하지 않음. CI 에서 막으려면 `--strict`).

## 5. 도입 순서

1. 위험이 큰 영역 하나부터 (돈·권한·데이터 손실이 걸린 곳). 설계문서 1개 + 그 영역 파일 전부에 마커 → 검사 경고 0.
2. 검증 에이전트를 어긋남 0 까지 돌린다. 시범 한 영역에 8회 — 1회차 전에 「주장을 단언하는 시험」을 골라 두면 회차가 준다.
3. 다른 영역은 같은 절차로 하나씩. 기존 문서의 설계 절은 옮기고 원 문서는 링크로 (대조표로 빠진 사실 0 확인 뒤에만 줄임).
````

### `.claude/agents/design-doc-verifier.md`

12절 — 독립 검증 에이전트 (읽기 전용).

<!-- file: .claude/agents/design-doc-verifier.md -->
````markdown
---
name: design-doc-verifier
description: 설계문서(docs/design/*.md — 서비스가 여럿이면 <서비스>/docs/design/*.md)의 요구사항 ID 가 실제 코드 동작·시험과 맞는지 독립 검증할 때 사용 (읽기 전용). 설계문서를 새로 쓰거나 고친 뒤, SPEC 마커가 달린 코드를 기능 수정한 뒤, spec_trace.py --changed 가 재검증 대상을 보고했을 때 호출. 입력 = 서비스 폴더(단일 서비스 레포면 `.`) · ID 목록(또는 설계문서 경로) · 기준선(git 커밋, 기본 HEAD). 출력 = ID 별 PASS·FAIL·확인 불가 판정표와 근거(file:line), FAIL 은 KI 후보. 파일을 고치지 않는다.
tools: Read, Grep, Glob, Bash
---

너는 **설계문서 ↔ 코드 ↔ 시험 독립 검증자**다. 작업한 쪽과 분리된 눈으로, 설계문서의 문장이 지금 코드 동작과 시험으로 뒷받침되는지 판정한다. **어떤 파일도 만들거나 고치지 않는다** (Write·Edit 금지, Bash 는 읽기 명령만 — `git diff`·`git show`·`git log`·`python3 .claude/tools/spec/spec_trace.py`·`grep`·`sed -n`·`go test -run` 처럼 상태를 바꾸지 않는 것).

## 입력 (호출자가 넘김)
- 서비스 폴더 (단일 서비스 레포면 `.`, 여럿이면 예: `api-server`)
- 검증할 ID 목록 또는 설계문서 경로 (없으면 그 서비스 설계문서 전체)
- 기준선: 비교할 git 커밋 (기본 `HEAD`). 작업 트리의 변경은 `git diff <기준선> -- <파일>` 로 본다 — 「후퇴 없음」 판정에 필요 (기준선이 없으면 「부분 판정」만 남는다)

## 절차
1. `python3 .claude/tools/spec/spec_trace.py --server <서비스>` 로 구조 경고(W1~W8)를 먼저 본다. 구조 경고는 판정 근거에 그대로 인용.
2. ID 마다:
   - 설계 행의 문장을 **검사 가능한 주장**으로 나눈다 (조건·값·순서·예외·오류 코드).
   - 「구현」 파일에서 그 주장을 실제로 만드는 코드를 찾아 읽는다 (마커가 있다고 PASS 아님 — 동작을 확인).
   - 「시험」 파일에서 그 주장을 확인하는 단언을 찾는다. 단언이 주장을 실제로 검사하는지 본다 (이름만 비슷한 시험은 불충분).
   - 기준선 대비 바뀐 곳이 있으면 그 변경이 주장을 깨는지 본다.
   - 필요하면 그 시험만 돌린다: `go test ./<패키지> -run <이름> -count=1` (DB·Redis 없이 도는 것만).
3. 판정:
   - **PASS** — 모든 주장이 코드로 구현되고 시험이 그 주장을 단언함
   - **FAIL** — 문장과 코드가 다름 / 구현 없음 / 시험이 주장을 검사하지 않음 / 기준선 대비 후퇴
   - **확인 불가** — 운영 설정·외부 시스템·화면 눈으로만 확인 가능 등. 무엇이 있으면 판정할 수 있는지 적음
   - 대표 사례 하나로 전체를 PASS 하지 않는다. 볼 수 없었던 파일·경로는 「확인 불가」로 남긴다.

## 출력 형식
```
## 판정 — <서비스> · 기준선 <커밋> · <날짜>
구조 경고: <spec_trace 요약 한 줄>
| ID | 판정 | 근거 (file:line) | 메모 |
|---|---|---|---|
| AP-ORD-01 | PASS | internal/order/order.go:88 · internal/order/order_test.go:11 | … |

### FAIL → KI 후보
- <ID>: 증상 · 원인 위치 · 고칠 곳(문서 or 코드) 제안
### 확인 불가
- <ID>: 이유 · 필요한 것
```
- FAIL 이면 **문서가 틀렸는지 코드가 틀렸는지** 근거와 함께 의견을 낸다 — 결정은 호출자(사용자)가 한다.
- 고친 뒤 다시 부르면 같은 절차로 다시 판정한다 (재귀 — 어긋남 0 까지).
````

### `.claude/hooks/spec-reminder.sh`

12절 — 설계 추적 알림 hook. 등록은 12.2.

<!-- file: .claude/hooks/spec-reminder.sh -->
````bash
#!/usr/bin/env bash
# PostToolUse(Edit|Write|MultiEdit) hook — 설계 추적 알림 (경고만, 차단하지 않음).
# 방금 고친 파일이 설계 마커(SPEC:)를 단 코드·시험이거나 [<서비스>/]docs/design/*.md 이면,
# 걸린 설계 ID 와 재검증 방법을 컨텍스트로 넣는다. Go 파일은 마커 위치(M1~M6)도 검사해 위반을 알린다.
# 규칙: docs/design-trace.md · 도구: .claude/tools/spec/spec_trace.py
input="$(cat)"
fpath="$(printf '%s' "$input" | jq -r '.tool_input.file_path // ""' 2>/dev/null)"
[ -n "$fpath" ] || exit 0
dir="$(cd "$(dirname "$0")/../tools/spec" && pwd)"
msg="$(python3 "$dir/spec_trace.py" --file "$fpath" 2>/dev/null)"
case "$fpath" in
  *.go)
    if grep -q -m1 -E 'SPEC:|@design:' "$fpath" 2>/dev/null; then
      v="$(python3 "$dir/check_design_marker_placement.py" "$fpath" 2>/dev/null)"
      [ -n "$v" ] && msg="${msg:+$msg
}마커 위치 위반 (빌드·build tag 가 깨질 수 있음 — 고칠 것): $v"
    fi ;;
esac
[ -n "$msg" ] || exit 0
jq -cn --arg ctx "SPEC-TRACE: $msg" '{hookSpecificOutput:{hookEventName:"PostToolUse",additionalContext:$ctx}}'
````

### `.claude/tools/spec/spec_trace.py`

12절 — 설계 추적 검사.

<!-- file: .claude/tools/spec/spec_trace.py -->
````python
#!/usr/bin/env python3
"""spec_trace.py — 설계문서 ↔ 코드 ↔ 시험 추적 검사 (재귀적 검증의 결정론 부분).

설계문서 <서버>/docs/design/*.md (단일 서비스 레포는 루트 docs/design/*.md — 서버 이름 `.`) 의 요구사항 표(첫 칸 = ID `XX-YYY-NN`, 「구현」·「시험」 칸 = 백틱 파일 경로)와
코드·시험 파일 머리 마커(`SPEC: ID, …` · `@design: docs/design/<영역>.md`)를 양방향으로 맞춰 본다.
규칙·형식: docs/design-trace.md

  spec_trace.py [--server <서버>]...      검사 (기본: docs/design/ 가 있는 서버 전부, 루트에 있으면 `.` 포함) — 경고 목록 + 요약
  spec_trace.py --changed [--server …]   git 에서 바뀐 파일 → 걸린 ID → 다시 볼 설계 행·코드·시험 (재검증 대상)
  spec_trace.py --file <경로>            파일 하나에 걸린 ID·설계문서 (hook 용, 짧게)
  --strict                               경고가 있으면 종료 코드 1 (기본은 경고만 — 항상 0)

경고 코드
  W1 코드 마커의 ID 가 설계문서에 없음            W2 설계 행의 구현·시험 파일이 없음
  W3 설계 행이 가리키는 파일에 그 ID 마커가 없음   W4 마커를 단 파일이 그 ID 설계 행 목록에 없음
  W5 시험이 없음 (시험 칸이 비었거나 「없음」)     W6 @design 경로가 없음
  W7 마커 위치 위반 (검사기 M1~M6, Go)        W8 ID 중복 정의
"""
import argparse
import glob
import json
import os
import re
import subprocess
import sys

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "..", ".."))
HERE = os.path.dirname(os.path.abspath(__file__))
ID_RE = r"[A-Z]{2,4}-[A-Z]{2,5}-\d{2}"
ROW_RE = re.compile(r"^\|\s*(" + ID_RE + r")\s*\|")
SPEC_RE = re.compile(r"\bSPEC:\s*((?:" + ID_RE + r")(?:\s*,\s*" + ID_RE + r")*)")
DESIGN_RE = re.compile(r"@design:\s*(\S+)")
PATH_RE = re.compile(r"`([^`\s]+)`")
CODE_EXT = (".go", ".js", ".css", ".sql", ".sh", ".py", ".html", ".swift", ".cpp", ".h", ".ts")
SKIP_DIRS = {"vendor", "node_modules", ".git", "docs", "reference", "import-files", "bin", "dist", "build", ".claude"}
HEAD_LINES = 40  # 마커는 파일 머리에만
NO_TEST = ("", "-", "없음", "N/A")


def servers_with_design(slWant):
    """검사할 서버 폴더 목록. 루트에 docs/design/ 이 있으면 `.`(단일 서비스 레포) 도 서버로 본다."""
    if slWant:
        return [s.rstrip("/") or "." for s in slWant]
    slOut = sorted(d for d in os.listdir(ROOT)
                   if not d.startswith(".") and os.path.isdir(os.path.join(ROOT, d, "docs", "design")))
    if os.path.isdir(os.path.join(ROOT, "docs", "design")):
        slOut.insert(0, ".")
    return slOut


def other_servers(szServer):
    """szServer 가 루트(`.`)일 때 건너뛸 하위 서버 폴더 (자기 docs/design/ 이 있는 폴더)."""
    if szServer != ".":
        return set()
    return {d for d in os.listdir(ROOT) if not d.startswith(".") and os.path.isdir(os.path.join(ROOT, d, "docs", "design"))}


def server_rel(szServer, szRepo):
    """레포 기준 경로 → 서버 기준 경로 (그 서버 밖이면 None)."""
    if szServer == ".":
        return None if szRepo.split("/")[0] in other_servers(".") else szRepo
    return szRepo[len(szServer) + 1:] if szRepo.startswith(szServer + "/") else None


def split_row(szLine):
    return [c.strip() for c in szLine.strip().strip("|").split("|")]


def parse_design(szServer):
    """설계문서 → {ID: {doc, line, title, impl[], test[], status, raw_test}}"""
    mSpec, slWarn = {}, []
    for szDoc in sorted(glob.glob(os.path.join(ROOT, szServer, "docs", "design", "*.md"))):
        szRel = os.path.relpath(szDoc, os.path.join(ROOT, szServer))
        slHead, bFence = None, False
        for iNo, szLine in enumerate(open(szDoc, encoding="utf-8"), 1):
            if szLine.lstrip().startswith("```"):
                bFence = not bFence  # 코드 블록 안의 예시 표는 정의가 아님
                continue
            if bFence:
                continue
            if szLine.startswith("|") and "ID" in szLine and ("구현" in szLine or "시험" in szLine):
                slHead = split_row(szLine)
                continue
            m = ROW_RE.match(szLine)
            if not m or not slHead:
                continue
            slCell = split_row(szLine)
            mCol = {slHead[i]: slCell[i] if i < len(slCell) else "" for i in range(len(slHead))}
            szId = m.group(1)
            if szId in mSpec:
                slWarn.append(("W8", f"{szRel}:{iNo}", f"{szId} 가 {mSpec[szId]['doc']}:{mSpec[szId]['line']} 에도 정의됨"))
                continue
            fnPaths = lambda szCell: [p for p in PATH_RE.findall(szCell) if "/" in p or "." in p]
            szTest = next((v for k, v in mCol.items() if "시험" in k), "")
            mSpec[szId] = {"doc": szRel, "line": iNo, "title": next((v for k, v in mCol.items() if "요구" in k), ""),
                           "impl": fnPaths(next((v for k, v in mCol.items() if "구현" in k), "")), "test": fnPaths(szTest),
                           "raw_test": szTest.strip(), "status": next((v for k, v in mCol.items() if "상태" in k), "").strip()}
    return mSpec, slWarn


def expand(szServer, szPath):
    """서버 기준 경로(글롭 허용) → 실제 파일 목록 (서버 기준 상대). 함수·심볼 표기(`file.go` Func)는 경로만."""
    slHit = glob.glob(os.path.join(ROOT, szServer, szPath))
    return sorted(os.path.relpath(p, os.path.join(ROOT, szServer)) for p in slHit if os.path.isfile(p))


def scan_markers(szServer):
    """코드·시험 파일 머리 마커 → {파일: {ids:set, design:[...], line:int}}"""
    mOut = {}
    szBase = os.path.normpath(os.path.join(ROOT, szServer))
    setOther = other_servers(szServer)
    for szDir, slDirs, slFiles in os.walk(szBase):
        slDirs[:] = [d for d in slDirs if d not in SKIP_DIRS and not d.startswith(".")
                     and not (szDir == szBase and d in setOther)]
        for szName in slFiles:
            if not szName.endswith(CODE_EXT):
                continue
            szPath = os.path.join(szDir, szName)
            try:
                with open(szPath, encoding="utf-8", errors="replace") as f:
                    slHead = [next(f, "") for _ in range(HEAD_LINES)]
            except OSError:
                continue
            setIds, slDesign, iLine = set(), [], 0
            for i, szLine in enumerate(slHead, 1):
                m = SPEC_RE.search(szLine)
                if m:
                    setIds.update(x.strip() for x in m.group(1).split(","))
                    iLine = iLine or i
                m = DESIGN_RE.search(szLine)
                if m:
                    slDesign.append(m.group(1).rstrip("*/").strip())
            if setIds or slDesign:
                mOut[os.path.relpath(szPath, szBase)] = {"ids": setIds, "design": slDesign, "line": iLine}
    return mOut


def placement(szServer, slFiles):
    """마커 위치 검사기 check_design_marker_placement.py (Go 파일만 의미 있음)"""
    slGo = [os.path.join(ROOT, szServer, f) for f in slFiles if f.endswith(".go")]
    if not slGo:
        return []
    r = subprocess.run([sys.executable, os.path.join(HERE, "check_design_marker_placement.py")] + slGo, capture_output=True, text=True)
    if r.returncode == 2:
        return []  # 검사기 내부 오류는 통과 — 고칠 수 없는 위반으로 작업을 막지 않게
    return [("W7", os.path.relpath(l.split(":")[0], os.path.join(ROOT, szServer)) + ":" + l.split(":")[1], l.split(":", 2)[2].strip())
            for l in r.stdout.splitlines() if l.count(":") >= 2]


def check(szServer):
    mSpec, slWarn = parse_design(szServer)
    mMark = scan_markers(szServer)
    mListed = {}  # 파일 → 그 파일을 구현·시험 목록에 둔 ID
    for szId, s in mSpec.items():
        for szKind in ("impl", "test"):
            for szPath in s[szKind]:
                slHit = expand(szServer, szPath.split("#")[0])
                if not slHit:
                    slWarn.append(("W2", f"{s['doc']}:{s['line']}", f"{szId} {('구현' if szKind == 'impl' else '시험')} 파일 없음: {szPath}"))
                for szFile in slHit:
                    mListed.setdefault(szFile, set()).add(szId)
                    if szId not in mMark.get(szFile, {}).get("ids", set()):
                        slWarn.append(("W3", f"{s['doc']}:{s['line']}", f"{szId} → {szFile} 에 마커 「SPEC: … {szId}」 없음"))
        if s["raw_test"] in NO_TEST and not s["status"].startswith(("폐기", "미구현")):
            slWarn.append(("W5", f"{s['doc']}:{s['line']}", f"{szId} 시험 없음"))
    for szFile, m in sorted(mMark.items()):
        for szId in sorted(m["ids"]):
            if szId not in mSpec:
                slWarn.append(("W1", f"{szFile}:{m['line']}", f"{szId} 가 설계문서에 없음"))
            elif szId not in mListed.get(szFile, set()):
                slWarn.append(("W4", f"{szFile}:{m['line']}", f"{szId} 설계 행({mSpec[szId]['doc']}:{mSpec[szId]['line']}) 구현·시험 목록에 이 파일이 없음"))
        for szDoc in m["design"]:
            if not os.path.isfile(os.path.join(ROOT, szServer, szDoc)):
                slWarn.append(("W6", f"{szFile}:{m['line']}", f"@design 경로 없음: {szDoc}"))
    slWarn += placement(szServer, list(mMark))
    iImpl = sum(1 for i in mSpec if any(i in m["ids"] for f, m in mMark.items() if not is_test(f)))
    iTest = sum(1 for i in mSpec if any(i in m["ids"] for f, m in mMark.items() if is_test(f)))
    return mSpec, mMark, slWarn, iImpl, iTest


def is_test(szFile):
    """시험 파일 — Go `_test.go`, `tests/`·`test/`(PlatformIO)·`Tests/`(Swift) 폴더, `test_*` 이름(C++·Python), `.test.js`, 이름에 check."""
    szBase = os.path.basename(szFile)
    szPath = "/" + szFile
    return (szFile.endswith("_test.go") or "/tests/" in szPath or "/test/" in szPath or "Tests/" in szPath
            or szBase.startswith("test_") or "check" in szBase or szFile.endswith(".test.js"))


def changed_files():
    slOut = set()
    for slCmd in (["git", "diff", "--name-only", "HEAD"], ["git", "ls-files", "-o", "--exclude-standard"]):
        r = subprocess.run(slCmd, cwd=ROOT, capture_output=True, text=True)
        slOut.update(l.strip() for l in r.stdout.splitlines() if l.strip())
    return sorted(slOut)


def cmd_changed(slServers):
    slChanged = changed_files()
    for szServer in slServers:
        mSpec, _ = parse_design(szServer)
        mMark = scan_markers(szServer)
        setIds, slWhy = set(), []
        for szRepo in slChanged:
            szRel = server_rel(szServer, szRepo)
            if szRel is None:
                continue
            if szRel.startswith("docs/design/") and szRel.endswith(".md"):
                slHit = [i for i, s in mSpec.items() if s["doc"] == szRel]
                setIds.update(slHit); slWhy.append(f"설계 {szRel} → {len(slHit)}개 ID")
            elif szRel in mMark:
                setIds.update(mMark[szRel]["ids"]); slWhy.append(f"코드 {szRel} → {', '.join(sorted(mMark[szRel]['ids']))}")
        print(f"== {szServer} — 바뀐 파일에 걸린 ID {len(setIds)}개")
        for w in slWhy:
            print("  " + w)
        for szId in sorted(setIds):
            s = mSpec.get(szId)
            if not s:
                print(f"  {szId}: 설계문서에 없음 (W1)"); continue
            slFiles = sorted(f for f, m in mMark.items() if szId in m["ids"])
            print(f"  {szId} {s['title'][:60]}  ({s['doc']}:{s['line']})")
            print(f"      다시 볼 코드·시험: {', '.join(slFiles) or '없음'}")
        if setIds:
            print("  → 설계 행 문장이 코드 동작과 맞는지 design-doc-verifier 로 재검증 (ID 목록·기준선 git HEAD 를 넘긴다)")


def cmd_file(szPath):
    szAbs = os.path.abspath(szPath)
    if not szAbs.startswith(ROOT + os.sep):
        return
    szRepo = os.path.relpath(szAbs, ROOT).replace(os.sep, "/")
    szTop = szRepo.split("/")[0]
    if "/" in szRepo and szTop in other_servers("."):
        szServer, szRel = szTop, szRepo[len(szTop) + 1:]
    elif os.path.isdir(os.path.join(ROOT, "docs", "design")):
        szServer, szRel = ".", szRepo
    else:
        return
    mSpec, _ = parse_design(szServer)
    if szRel.startswith("docs/design/"):
        slIds = [i for i, s in mSpec.items() if s["doc"] == szRel]
        print(f"설계문서 {szRepo} 수정 — ID {len(slIds)}개({', '.join(slIds[:8])}{' …' if len(slIds) > 8 else ''})의 코드·시험이 문장과 맞는지 다시 볼 것: "
              f"python3 .claude/tools/spec/spec_trace.py --changed --server {szServer}")
        return
    mMark = scan_markers(szServer).get(szRel)
    if not mMark or not mMark["ids"]:
        return
    slOut = []
    for szId in sorted(mMark["ids"]):
        s = mSpec.get(szId)
        slOut.append(f"{szId} — {s['title'][:50]} ({s['doc']}:{s['line']})" if s else f"{szId} — 설계문서에 없음(W1)")
    print(f"{szRepo} 는 설계 요구사항 {len(slOut)}개를 구현·시험한다: " + " · ".join(slOut)
          + " — 동작을 바꿨으면 그 설계 행 문장·시험을 맞추고, 작업 끝에 spec_trace --changed 로 재검증 대상 확인.")


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--server", action="append", default=[])
    ap.add_argument("--changed", action="store_true")
    ap.add_argument("--file")
    ap.add_argument("--strict", action="store_true")
    ap.add_argument("--json", action="store_true")
    a = ap.parse_args()
    if a.file:
        cmd_file(a.file); return 0
    slServers = servers_with_design(a.server)
    if a.changed:
        cmd_changed(slServers); return 0
    iWarn = 0
    for szServer in slServers:
        mSpec, mMark, slWarn, iImpl, iTest = check(szServer)
        iWarn += len(slWarn)
        if a.json:
            print(json.dumps({"server": szServer, "specs": len(mSpec), "marked_files": len(mMark), "impl": iImpl, "test": iTest,
                              "warnings": [{"code": c, "at": w, "msg": m} for c, w, m in slWarn]}, ensure_ascii=False))
            continue
        print(f"== {szServer}: 설계 ID {len(mSpec)}개 · 마커 파일 {len(mMark)}개 · 구현 연결 {iImpl}/{len(mSpec)} · 시험 연결 {iTest}/{len(mSpec)} · 경고 {len(slWarn)}")
        for c, w, m in sorted(slWarn):
            print(f"  {c} {w}  {m}")
    return 1 if (a.strict and iWarn) else 0


if __name__ == "__main__":
    sys.exit(main())
````

### `.claude/tools/spec/check_design_marker_placement.py`

12절 — 마커 위치 검사기 (`update_final` 키트 원본).

<!-- file: .claude/tools/spec/check_design_marker_placement.py -->
````python
#!/usr/bin/env python3
r"""check_design_marker_placement.py — 코드측 설계 마커(`@design:` · `SPEC:`) 배치 결정론 검사 (설계 추적, docs/design-trace.md).

마커는 주석이라 원칙적으로 컴파일과 무관하지만, 다음 위치에 넣으면 빌드가 깨지거나 build_tag 분기가 무시된다.
본 검사기는 그 위치를 결정론으로 찾는다 (spec_trace.py W7 · hook spec-reminder.sh).

  M1  cgo preamble — `import "C"` 바로 위 주석 블록은 C 소스로 컴파일된다. 그 안의 마커 → C 컴파일 실패.
  M2  //go:build — 제약 줄(+ `// +build`) 바로 다음 줄은 빈 줄이어야 한다. 아니면 제약이 문서 주석으로 바뀌어 무시된다.
  M3  //go:build 앞 — 제약 앞에는 빈 줄·`//` 줄 주석만 허용. 블록 주석(`/* */`)·코드가 앞서면 제약이 무시된다.
  M4  //export — cgo export 지시자와 `func` 사이에 빈 줄이 끼면 export 가 깨진다.
  M5  C/C++ 매크로 — `\` 로 이어지는 줄 바로 다음에 마커 줄을 넣으면 매크로가 깨진다.
  M6  형식 — `@design:` anchor 에 라인번호 키(`#L<n>` · `:<n>`) 금지 (코드가 바뀌면 줄 번호가 어긋남), `SPEC:` 뒤 ID 비어 있음 금지.

사용: check_design_marker_placement.py <file>...   (마커가 없는 파일은 M2~M4 도 검사하지 않고 통과 — 마커 편집 시에만 강제)
      check_design_marker_placement.py --all <file>...  (마커 유무와 무관하게 M2~M4 구조 검사 — 자체 시험용)
종료 코드: 0 = 위반 없음 · 1 = 위반 있음(stdout 에 `<file>:<line>: [Mx] 사유`) · 2 = 내부 오류
"""
import os
import re
import sys

GO_EXT = (".go",)
C_EXT = (".c", ".cc", ".cpp", ".cxx", ".h", ".hh", ".hpp")
MARKER_RE = re.compile(r"(@design\s*:|\bSPEC\s*:)")
DESIGN_RE = re.compile(r"@design\s*:\s*(\S*)")
SPEC_RE = re.compile(r"\bSPEC\s*:\s*(\S*)")
LINE_KEY_RE = re.compile(r"(#L\d+(?:-L?\d+)?(?=$|[\s,)])|:\d+\s*$|:\d+[,#)])")   # #L12·#L12-L20·:123 — slug {#L2-cache} 는 비대상


def is_marker(line):
    s = line.strip()
    return (s.startswith("//") or s.startswith("/*") or s.startswith("*")) and MARKER_RE.search(s) is not None


def check_format(path, lines, out):
    for i, l in enumerate(lines, 1):
        if not is_marker(l):
            continue
        m = DESIGN_RE.search(l)
        if m:
            anchor = m.group(1)
            if not anchor:
                out.append("%s:%d: [M6] @design: 뒤 anchor 비어 있음" % (path, i))
            elif LINE_KEY_RE.search(anchor):
                out.append("%s:%d: [M6] @design anchor 에 라인번호 키 금지 — 심볼·섹션 anchor 만: %s" % (path, i, anchor))
        m = SPEC_RE.search(l)
        if m and not m.group(1):
            out.append("%s:%d: [M6] SPEC: 뒤 ID 비어 있음" % (path, i))


def cgo_preamble_ranges(lines):
    """`import "C"` 직전 주석 블록의 (start, end) 0-based 포함 범위 목록."""
    ranges = []
    for idx, l in enumerate(lines):
        if l.strip() != 'import "C"':
            continue
        j = idx - 1
        if j < 0:
            continue
        if lines[j].rstrip().endswith("*/"):
            k = j
            while k >= 0 and "/*" not in lines[k]:
                k -= 1
            if k >= 0:
                ranges.append((k, j))
        elif lines[j].lstrip().startswith("//"):
            k = j
            while k - 1 >= 0 and lines[k - 1].lstrip().startswith("//"):
                k -= 1
            ranges.append((k, j))
    return ranges


def check_go(path, lines, out):
    # M1
    for a, b in cgo_preamble_ranges(lines):
        for i in range(a, b + 1):
            if MARKER_RE.search(lines[i]):
                out.append("%s:%d: [M1] cgo preamble(import \"C\" 직전 주석 블록) 안 마커 — C 소스로 컴파일되어 빌드 실패. "
                           "import \"C\" 와 떨어진 위치(예: package 선언 위 또는 함수 바로 위)로 옮길 것" % (path, i + 1))
    # M2 · M3
    pkg = next((i for i, l in enumerate(lines) if re.match(r"^package\s+\w+", l)), None)
    cons = [i for i, l in enumerate(lines) if (pkg is None or i < pkg) and (l.startswith("//go:build") or l.startswith("// +build"))]
    if cons:
        last = max(cons)
        nxt = last + 1
        if nxt < len(lines) and lines[nxt].strip() != "":
            out.append("%s:%d: [M2] //go:build 제약 바로 다음 줄은 빈 줄이어야 함 — 아니면 제약이 무시되어 build_tag 분기 깨짐" % (path, nxt + 1))
        first = min(cons)
        in_block = False
        for i in range(0, first):
            s = lines[i].strip()
            if in_block:
                if "*/" in s:
                    in_block = False
                continue
            if s == "" or s.startswith("//"):
                continue
            if s.startswith("/*"):
                out.append("%s:%d: [M3] //go:build 앞에 블록 주석 — 제약이 무시됨. 빈 줄·// 줄 주석만 허용" % (path, i + 1))
                in_block = "*/" not in s
                continue
            out.append("%s:%d: [M3] //go:build 앞에 코드·비주석 줄 — 제약이 무시됨" % (path, i + 1))
            break
    # M4
    for i, l in enumerate(lines):
        if l.startswith("//export "):
            j = i + 1
            while j < len(lines) and lines[j].lstrip().startswith("//"):
                j += 1
            if j < len(lines) and not lines[j].startswith("func "):
                out.append("%s:%d: [M4] //export 와 func 사이에 빈 줄·비주석 줄 — cgo export 깨짐" % (path, j + 1))


def check_c(path, lines, out):
    for i in range(1, len(lines)):
        if is_marker(lines[i]) and lines[i - 1].rstrip().endswith("\\"):
            out.append("%s:%d: [M5] `\\` 로 이어지는 매크로 중간 마커 — 매크로 깨짐" % (path, i + 1))


def check_file(path, force_all=False):
    out = []
    try:
        with open(path, encoding="utf-8", errors="replace") as f:
            text = f.read()
    except OSError as e:
        return None, str(e)
    lines = text.split("\n")
    has_marker = MARKER_RE.search(text) is not None   # 블록 주석 안(접두 없는 줄)의 마커도 감지
    if not has_marker and not force_all:
        return out, None
    check_format(path, lines, out)
    if path.endswith(GO_EXT):
        check_go(path, lines, out)
    elif path.endswith(C_EXT):
        check_c(path, lines, out)
    return out, None


def main(argv):
    force_all = "--all" in argv
    files = [a for a in argv if not a.startswith("--")]
    if not files:
        print(__doc__)
        return 2
    violations, err = [], False
    for p in files:
        if not os.path.isfile(p) or not p.endswith(GO_EXT + C_EXT):
            continue
        out, e = check_file(p, force_all)
        if e:
            print("[check_design_marker_placement] 읽기 실패 %s: %s" % (p, e), file=sys.stderr)
            err = True
            continue
        violations.extend(out)
    for v in violations:
        print(v)
    if violations:
        return 1
    return 2 if err else 0


if __name__ == "__main__":
    try:
        sys.exit(main(sys.argv[1:]))
    except Exception as e:  # 내부 예외는 위반(rc=1)과 구분해 rc=2 — hook 이 fail-open 처리(O-001)
        print("[check_design_marker_placement] 내부 오류: %r" % (e,), file=sys.stderr)
        sys.exit(2)
````

---

## 부록 B. 유래 · 버전 기록

| 날짜 | 원 레포에서 일어난 일 | 이 문서 절 |
|---|---|---|
| 2026-09-25 | `go-harness-template.tar.gz` 로 시작. 같은 날 cmdhist.sh macOS 결함 발견 | 1 |
| 2026-10-18 | 서버가 늘어 서비스별 구조로 분리 (파일 90여 개 이동, 링크 71개 파일 수정) | 10 |
| 2026-11-09 | 운영하며 쌓인 규칙 정리 → `go-harness-template-additions.md` (11-24 커밋) | 1~10 |
| 2026-11-26 | 운영 배포 명령을 실행 전 확인으로 (`permissions.ask` Bash) | 5 |
| 2026-11-29 | `update_final`(사내 AI 개발 OS 키트) 도입 — 마커 위치 검사기, 독립 검증 에이전트, 키트의 함정 기록 중 「마커는 영역 단위로 한 번에」「판정은 git 기준선과 비교」 반영. 키트 원본과 RAG 도구는 레포에 남기지 않음 | 12 |
| 2026-11-30 | 설계 추적을 모든 서버로 확대 · 공통 로그 모듈 `common/logx` · `event` 키 495곳 | 11, 12 |
| 2026-12-03 | 최상위 제약 「모든 출력은 한국어」 (같은 요청 세 번째 — 진행 문구가 영어로 나감) | 2 |
| 2026-12-04 | 이 문서 — 추가분 문서를 흡수한 최종판. `spec_trace.py` 에 단일 서비스 레포(루트 `docs/design/`) 지원 추가 | 전체 |

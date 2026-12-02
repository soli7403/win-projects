# 2026-12-02-1 도움말 원본 글 되살리기 · 도움말 제목 스타일 고침 (git 1.2.0 에 적용)

> 작성: 2026-12-02 · 결정 **D167** · 적용 대상: **git 저장소(1.2.0, decisions 끝 D166)** — 2026-11-26·27 계획서 23건과 11-28 의 SSH 키·시리얼 도구(D161~D166)가 이미 들어간 상태
> 이 계획서 하나로 적용할 수 있다. 바꿀 파일의 전문은 끝의 **부록**에 있고, 부록을 파일로 꺼내는 스크립트가 §C 에 있다. 같은 이름의 폴더 `2026-12-02-1-help-original-restore/` 에도 같은 파일이 있다(있으면 써도 되고, 없어도 된다).

---

## A. 배경 · 원인

### A.1 무엇을 비교했나
- **원본 PC**: 계획서 2026-11-26-1~3, 2026-11-27-1~20 을 만든 PC 의 작업 사본. 2026-11-27 15:19 에서 멈춤(버전 1.1.0 + 미배포분, 결정 D1~D160).
- **git**: 위 계획서 23건을 다른 PC 에서 순서대로 다시 구현하고(`.claude/wip/archive/2026-11-27-import-plans.md`), 11-28 에 SSH 키·시리얼 HEX·XMODEM 을 더해 1.2.0 으로 만든 저장소(D161~D166).
- 두 사본을 파일 단위로 비교했다(`node_modules`·`build`·`dist`·`wailsjs` 제외). 내용이 다른 파일 104개, git 에만 있는 항목 19개(1.2.0 기능), 원본 PC 에만 있는 항목 9개(개인 세션 파일·WIP 아카이브·계획서 zip — 옮기지 않음, §E).
- 결정 번호로는 원본 PC 에만 있는 결정이 **없다**(D1~D160 은 양쪽에 있고 문구만 다름).

### A.2 옮겨야 하는 것이 생긴 까닭
git 의 WIP 기록 `2026-11-27-import-plans.md` 의 메모:

> [2026-11-27] 도움말 본문 ko/en 은 계획서에 전체가 없어 직접 씀 — 다른 곳 원본이 있으면 교체

원본 PC 의 `locales/help/{ko,en}.md` 가 그 **원본**이다. 계획서 -17·-18 에는 본문 전체가 들어 있지 않아서, git 은 같은 30개 항목 틀을 두고 글을 새로 썼다(각 356줄). 원본은 381줄이고 git 판에 없는 **소제목**(`명령 모음과 변수 > ### 변수`, `매크로 > ### 단축키`), 예시, 설명이 더 있다.

### A.3 git 에서 찾은 화면 문제 (도움말 제목 크기)
`frontend/src/screens/HelpDialog.tsx` 와 `frontend/src/lib/help.ts` 는 양쪽이 바이트 단위로 같다. `HelpBody` 는 항목 제목을 `<h3>`, 본문의 `### 소제목` 을 `<h4>` 로 그린다(HelpDialog.tsx 185~186행):

```tsx
<article className="help-body selectable" aria-label={topic.title}>
  <h3><Inline text={topic.title} terms={terms} /></h3>
```

그런데 git 의 `frontend/src/styles/settings.css` 는 스타일을 `h2`·`h3` 에 준다:

```css
.help-body h2 { font-size: 17px; margin: 0 0 12px; }   /* 그려지는 h2 가 없다 */
.help-body h3 { font-size: 14px; margin: 16px 0 8px; } /* 항목 제목에 걸린다 */
```

그래서 git 판에서는 **항목 제목이 17px 이 아니라 14px 로 작게, 위에 16px 여백이 붙어** 보이고, `### 소제목`(h4)은 스타일이 없다. 하위 목록(`li > ul`)의 여백 규칙도 빠졌다. 원본 PC 의 CSS 는 `h3`·`h4`·`li > ul` 에 맞게 주었다. 도움말을 원본 글로 바꾸면 소제목(h4)이 실제로 쓰이므로 이 수정이 함께 필요하다.

### A.4 함께 고치는 작은 것
git 의 `frontend/src/lib/hostSave.ts` 에서 `applyHost` 의 문서 주석 `/** 서버 목록 반영(§1.5 8번)… */` 이 `cleanHostTriggers` 위로 밀려, 주석 두 개가 겹쳐 있고 `applyHost` 에는 주석이 없다(동작 영향 없음).

---

## B. 바꿀 것 요약

| # | 파일 | 바꾸는 방법 | 내용 |
|---|---|---|---|
| 1 | `locales/help/ko.md` | 부록 H.1 전문으로 교체 | 원본 글 + git 의 `ssh-keys`(agent 다음)·`serial-tools`(serial 다음) 주제를 git 글 그대로 끼움. 30개 항목, id·순서는 git 과 같음 |
| 2 | `locales/help/en.md` | 부록 H.2 전문으로 교체 | 위와 같음(영어) |
| 3 | `spec/ui/help.md` | 부록 H.3 전문으로 교체 | 원본 명세(자세한 판) + 1.2.0 주제 2개 + git 판에만 있던 문장 + 제목 태그(h3·h4) 명시 + HP11 |
| 4 | `frontend/src/lib/help.test.ts` | 부록 H.4 전문으로 교체 (diff §D.4) | 영어 `screen saver` → `screensaver`(원본 글), 원본 본문·1.2.0 주제를 지키는 시험 4개 추가 |
| 5 | `frontend/src/styles/settings.css` | 3곳 편집 (§D.3) | `.help-body h2`→`h3`, `h3`→`h4`, `li > ul` 추가 |
| 6 | `frontend/src/lib/hostSave.ts` | 주석 위치 (§D.5) | `applyHost` 주석을 제자리로 |
| 7 | `docs/decisions.md` | 행 추가 (§D.6) | D167 |
| 8 | `CHANGELOG.md` | 절 추가 (§D.7) | 미배포 절 |
| 9 | `CLAUDE.md` | 한 문장 교체 (§D.8) | import-plans 칸 끝의 "도움말 본문…새로 썼다(D155)" |

바꾸지 않는 것: `HelpDialog.tsx`·`help.ts`(양쪽 같음), 도움말 그림 `locales/help/img/**`(양쪽 같음, 그림 참조 12개도 같음), `HelpDialog.test.tsx`(git 판이 이미 30개를 기대), `help.followup.test.ts`(병합본으로 통과), Go 코드 전부, `locales/*.json`.

---

## C. 적용 순서

작업 위치: git 저장소의 `cli-manager-cr` 폴더. 이 계획서는 `docs/import-plans/2026-12-02-1-help-original-restore.md` 에 둔다.

### C.0 전제 확인

```powershell
# 1.2.0 이고 D166 까지 있고, 도움말 항목이 30개(ssh-keys·serial-tools 포함)인지
Select-String -Path wails.json -Pattern '"productVersion": "1.2.0"'
Select-String -Path docs/decisions.md -Pattern '^\| D166 ' | Measure-Object | % Count      # 1
(Select-String -Path locales/help/ko.md -Pattern '^## .*\{#[a-z0-9-]+\}').Count            # 30
Select-String -Path frontend/src/styles/settings.css -Pattern '^\.help-body h2 '           # 1줄 (이게 없으면 §D.3 을 눈으로 맞춘다)
```

### C.1 부록의 파일 꺼내기 (PowerShell)

부록 H 의 각 파일은 `<!-- FILE: 경로 -->` 다음 줄의 `~~~~~~~~` 와 다음 `~~~~~~~~` 사이에 있다. 아래 스크립트가 그대로 꺼내 쓴다(UTF-8, BOM 없음, 줄바꿈 LF). 이미 있는 파일은 덮어쓴다.

```powershell
$plan = 'docs/import-plans/2026-12-02-1-help-original-restore.md'
$text = [IO.File]::ReadAllText((Resolve-Path $plan), [Text.Encoding]::UTF8) -replace "`r`n", "`n"
$utf8 = New-Object Text.UTF8Encoding($false)
$rx = [regex]'(?s)<!-- FILE: (?<path>[^ ]+) -->\n~{8}[a-z]*\n(?<body>.*?)\n~{8}\n'
foreach ($m in $rx.Matches($text)) {
  $path = $m.Groups['path'].Value
  New-Item -ItemType Directory -Force (Split-Path $path) | Out-Null
  [IO.File]::WriteAllText((Join-Path (Get-Location) $path), $m.Groups['body'].Value + "`n", $utf8)
  "{0}  {1}" -f (Get-FileHash $path -Algorithm SHA256).Hash.ToLower(), $path
}
```

bash 로 할 때 (`python3` 이 Microsoft Store 별칭뿐인 Windows 에서는 `python3` 을 `python` 으로):

```bash
python3 - <<'PY'
import re, os, hashlib
t = open('docs/import-plans/2026-12-02-1-help-original-restore.md', encoding='utf-8').read().replace('\r\n', '\n')
for m in re.finditer(r'(?s)<!-- FILE: (\S+) -->\n~{8}[a-z]*\n(.*?)\n~{8}\n', t):
    p, body = m.group(1), m.group(2) + '\n'
    os.makedirs(os.path.dirname(p), exist_ok=True)
    open(p, 'w', encoding='utf-8', newline='\n').write(body)
    print(hashlib.sha256(body.encode('utf-8')).hexdigest(), p)
PY
```

나와야 하는 SHA256 (LF 기준):

| 파일 | SHA256 |
|---|---|
| `locales/help/ko.md` | `9ad6f1199bd1f4da45c3d7fb258ca1ba69ff88202d6956a0c7269928f2de22d2` |
| `locales/help/en.md` | `55a669b1f4d8e3016f252fb127f1af1f98c2750c9adb16dd6044edb7f75139d8` |
| `spec/ui/help.md` | `f53514291e1c6f9bc3803f83c830cdb658544716bcc9039ef88bbd5a9bf3b21b` |
| `frontend/src/lib/help.test.ts` | `ffd11b8838ee1cc4d47ebfbb82f564707c70b5effb4c2af0ca91ee416a4247c5` |

해시가 다르면 꺼내기가 잘못된 것이다(대개 줄바꿈). `git diff --stat` 으로 네 파일만 바뀌었는지 본다. 저장소가 `core.autocrlf=true` 이면 작업 사본은 CRLF 로 보일 수 있다 — 해시는 꺼낸 직후(LF)에 본다.

### C.2 ~ C.6
§D.3(CSS) → §D.5(hostSave) → §D.6(decisions) → §D.7(CHANGELOG) → §D.8(CLAUDE.md) 순서로 편집한다. 모두 문자열 바꾸기 한 번씩이다.

### C.7 검증

```powershell
cd frontend
npx tsc --noEmit
npm test            # vitest. Git Bash 말고 PowerShell 에서 (Git Bash 는 "failed to find the current suite" 로 모두 실패한 적이 있다)
cd ..
go build ./...      # Go 는 바뀌지 않았지만 wails build 전에 한 번
wails build         # 또는 이 저장소의 빌드 방법(wails CLI 가 없으면 go run github.com/wailsapp/wails/v2/cmd/wails@v2.17.1 build)
```

기대: tsc 오류 없음, vitest **69개 파일 520개 통과**(적용 전 516 + 새 시험 4). 원본 PC 에서 git 사본(2026-12-02 09:37 복사본)에 똑같이 적용해 이 숫자를 확인했다(§F).

---

## D. 파일별 상세

### D.1 `locales/help/ko.md`, `locales/help/en.md` (부록 H.1·H.2)

- 만든 방법: 원본 PC 의 원본 파일을 `## 제목 {#id}` 단위로 나누고, `agent` 항목 바로 뒤에 git 의 `ssh-keys` 항목, `serial` 항목 바로 뒤에 git 의 `serial-tools` 항목을 **git 글 그대로** 끼웠다. 그 밖의 28개 항목은 원본 글이다.
- 머리 주석(`<!-- … -->`)은 원본 것이다.
- 결과: 각 402줄(git 356, 원본 381), 항목 30개, id·순서는 git 과 같다(`start … agent, ssh-keys, tmux, serial, serial-tools, sftp … faq`).
- 그림 참조(`![설명](파일)`) 12개는 원본과 git 이 같고, 그림 파일 `locales/help/img/{ko,en}/*.png` 도 같다 → 그림은 건드리지 않는다.
- 제목이 바뀌는 항목(왼쪽 git → 오른쪽 원본). 다른 파일(설명서·문구·코드·시험)에서 이 제목을 가리키는 곳은 없음을 확인했다(`grep`, `locales/help` 밖). 설정 구역 → 항목 연결은 id 로 하므로 영향 없다.

**한국어** (`ko.md`)

| id | git 판 제목 | 적용 후 (원본) |
|---|---|---|
| `tabs` | 탭과 창 나누기 | 탭·창 나누기·일괄 입력 |
| `jump` | 경유 서버(점프 호스트) | 경유 서버 (점프 호스트) |
| `agent` | 에이전트와 키 파일 (SSH) | 에이전트 전달 |
| `serial` | 시리얼 연결 | 텔넷·시리얼·로컬 터미널 |
| `sftp` | 파일 전송 (SFTP) | 파일 주고받기 (SFTP) |
| `zmodem` | 터미널로 파일 받기·보내기 (ZMODEM) | ZMODEM (sz · rz) |
| `log` | 세션 로그 | 출력 기록 (로그) |
| `sync` | 동기화와 백업 | 백업과 동기화 |
| `settings` | 설정 | 설정 한눈에 |

**영어** (`en.md`)

| id | git 판 제목 | 적용 후 (원본) |
|---|---|---|
| `screen` | Around the window | A tour of the window |
| `tabs` | Tabs and split panes | Tabs, panes and broadcast input |
| `agent` | SSH agent and key files | Agent forwarding |
| `tmux` | Keeping sessions (tmux) | Keep session (tmux) |
| `serial` | Serial connections | Telnet, serial and local terminals |
| `zmodem` | Sending files in the terminal (ZMODEM) | ZMODEM (sz · rz) |
| `snippets` | Snippets and variables | Commands and variables |
| `log` | Session logs | Output log |
| `import` | Importing from other programs | Importing from other apps |
| `sync` | Sync and backup | Backup and sync |
| `shortcuts` | Keyboard shortcuts | Shortcuts |
| `settings` | Settings | Settings at a glance |
| `license` | Personal/business use and updates | Personal, business and updates |

- git 판에만 있던 1.2.0 관련 문장은 두 새 항목 안에만 있었다(기존 항목 본문에는 SSH 키·HEX·XMODEM 언급이 없음을 확인) → 빠지는 1.2.0 내용은 없다.

### D.2 `spec/ui/help.md` (부록 H.3)

원본 PC 의 명세(105줄, §1~§7: 여는 곳 표, 창 모양·크기 조절·정렬 단추 세부, 설정 구역 표, 검색 점수, 본문 형식, 수용 기준 HP1~HP10, 자동 캡처)를 바탕으로 다음을 고쳤다.
- 머리에 `> 고침: 2026-12-02 …` 한 줄.
- §3 표: `git 동기화 · 백업 | sync` 한 줄 → `git 동기화 | sync`, `보안 | vault`, `백업 | sync` (설정 구역 11개, 코드 `SETTINGS_HELP_TOPIC` 의 순서 sync·security·backup).
- §5 항목 목록: `ssh-keys`(agent 다음)·`serial-tools`(serial 다음)를 넣어 30개.
- git 판에만 있던 문장: 도움말 버튼 툴팁 "도움말", 단축키를 두지 않는 까닭(F1 은 터미널 안의 프로그램이 쓴다), 이름순 정렬의 악센트 무시·정렬 규칙이 없는 언어는 기본 비교, "HTML 은 그리지 않는다".
- §2 오른쪽: 제목은 h3, `###` 소제목은 h4 이고 17px·14px 스타일은 이 두 태그에 준다(§A.3 의 근거).
- §6 에 HP11(새 두 항목의 위치, 제목·소제목 크기).

### D.3 `frontend/src/styles/settings.css` — 3곳

```diff
@@ -92,11 +92,12 @@
 .help-item-snip { font-weight: 400; line-height: 1.4; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
 .help-main { flex: 1; min-width: 0; min-height: 0; overflow: auto; padding: 14px 20px 18px; display: flex; flex-direction: column; gap: 10px; }
 .help-body { font-size: 13px; line-height: 1.65; }
-.help-body h2 { font-size: 17px; margin: 0 0 12px; }
-.help-body h3 { font-size: 14px; margin: 16px 0 8px; }
+.help-body h3 { font-size: 17px; margin: 0 0 12px; }
+.help-body h4 { font-size: 14px; margin: 16px 0 8px; }
 .help-body p { margin: 0 0 10px; }
 .help-body ul, .help-body ol { margin: 0 0 10px; padding-left: 22px; }
 .help-body li { margin: 2px 0; }
+.help-body li > ul { margin: 2px 0 4px; }
 .help-body code { font-family: var(--mono, ui-monospace, monospace); font-size: 12px; padding: 1px 5px; border-radius: 4px; background: var(--hover); }
```

- git 이 더한 나머지 도움말 스타일(카드 `width: 820px`, `.modal-body` 세로 flex, `.help-item-title`, 표·코드 모양, `.set-side`)은 그대로 둔다. 원본 PC 의 CSS 와는 그 밖에도 다르지만(표 테두리·`mark` 색 등) 모양 차이일 뿐이라 옮기지 않는다.
- 맞춘 값: 원본은 h3 `margin: 0 0 10px; font-size: 17px`, h4 `margin: 16px 0 6px; font-size: 14px` 였다. git 의 여백(12px·8px)이 git 의 다른 간격과 맞아 그 값을 태그만 바꿔 쓴다.

### D.4 `frontend/src/lib/help.test.ts` (부록 H.4, git 판에 대한 diff)

```diff
--- a/frontend/src/lib/help.test.ts
+++ b/frontend/src/lib/help.test.ts
@@ -24,7 +24,7 @@
     expect(byId(kt, 'triggers').haystack).toContain('windows 알림');
     expect(byId(kt, 'import').haystack).toContain('proxyjump');
     expect(byId(kt, 'vault').haystack).toContain('화면 보호기');
-    expect(byId(et, 'vault').haystack).toContain('screen saver');
+    expect(byId(et, 'vault').haystack).toContain('screensaver'); // 원본 영어 본문은 붙여 쓴다(2026-12-02)
   });
 
   it('설정 구역마다 연결된 도움말 항목이 있다', () => {
@@ -77,3 +77,37 @@
     expect(markParts('abc', [])).toEqual([['abc', false]]);
   });
 });
+
+// 2026-12-02 (계획서 2026-12-02-1): 본문은 원래 쓴 글(소제목·예시 포함)에 1.2.0 주제 2개를 끼운 것이다.
+// 다시 짧은 글로 바뀌거나 새 주제가 빠지지 않게 지킨다.
+describe('원본 본문과 1.2.0 주제', () => {
+  const ids = kt.map((x) => x.id);
+  const headings = (list: HelpTopic[], id: string) =>
+    byId(list, id).blocks.filter((b): b is Extract<HelpBlock, { kind: 'h' }> => b.kind === 'h').map((b) => b.text);
+
+  it('항목은 30개이고, ssh-keys 는 agent 다음·serial-tools 는 serial 다음이다', () => {
+    expect(kt).toHaveLength(30);
+    expect(ids[ids.indexOf('agent') + 1]).toBe('ssh-keys');
+    expect(ids[ids.indexOf('serial') + 1]).toBe('serial-tools');
+  });
+
+  it('원본의 소제목이 있다 (명령 모음 > 변수, 매크로 > 단축키)', () => {
+    expect(headings(kt, 'snippets')).toContain('변수');
+    expect(headings(kt, 'macros')).toContain('단축키');
+    expect(headings(et, 'snippets')).toContain('Variables');
+    expect(headings(et, 'macros')).toContain('Shortcuts');
+  });
+
+  it('1.2.0 주제의 내용 (D162~D164)', () => {
+    expect(byId(kt, 'ssh-keys').haystack).toContain('authorized_keys');
+    expect(byId(kt, 'serial-tools').haystack).toContain('xmodem');
+    expect(byId(et, 'ssh-keys').haystack).toContain('authorized_keys');
+    expect(byId(et, 'serial-tools').haystack).toContain('xmodem');
+  });
+
+  it('프록시 명령 예시(cloudflared)를 검색하면 미리 보기에 그 낱말이 보인다', () => {
+    const hit = searchHelp(kt, 'cloudflared')[0];
+    expect(hit.topic.id).toBe('proxy');
+    expect(hit.snippet.toLowerCase()).toContain('cloudflared');
+  });
+});
```

- 첫 바뀜: 원본 영어 본문은 "screensaver"(붙여 씀)라 git 판 시험(`screen saver`)이 실패한다. 적용 전 확인에서 이 하나만 실패했다.
- 새 `describe` 는 원본 글(소제목)과 1.2.0 주제(위치·내용)가 다시 빠지지 않게 지킨다.

### D.5 `frontend/src/lib/hostSave.ts` — 주석 위치

before (git):
```ts
/** 서버 목록 반영(§1.5 8번): 새로 만들면 추가, 아니면 교체. */
/** 서버별 트리거 규칙 저장값: 찾을 글자가 빈 규칙은 빼고, 하나도 없으면 undefined(필드를 남기지 않는다, D149). */
export function cleanHostTriggers(rules: Host['triggerRules']): Host['triggerRules'] {
  const out = (rules ?? []).filter((r) => r.pattern !== '');
  return out.length ? out : undefined;
}

export function applyHost(hosts: Host[], next: Host, editing: boolean): Host[] {
```

after:
```ts
/** 서버별 트리거 규칙 저장값: 찾을 글자가 빈 규칙은 빼고, 하나도 없으면 undefined(필드를 남기지 않는다, D149). */
export function cleanHostTriggers(rules: Host['triggerRules']): Host['triggerRules'] {
  const out = (rules ?? []).filter((r) => r.pattern !== '');
  return out.length ? out : undefined;
}

/** 서버 목록 반영(§1.5 8번): 새로 만들면 추가, 아니면 교체. */
export function applyHost(hosts: Host[], next: Host, editing: boolean): Host[] {
```

### D.6 `docs/decisions.md` — 표 끝(D166 행 다음)에 한 행

```markdown
| D167 | 2026-12-02 | **도움말 본문을 원본 글로 되돌리고, 도움말 제목 스타일을 그려지는 태그에 맞춤**: 2026-11-27 계획서에 도움말 본문 전체가 없어 이 저장소에서 새로 쓴 `locales/help/{ko,en}.md`(D155)를, 계획서를 만든 PC 의 원본 글로 바꿨다. 원본에 없던 1.2.0 주제 `ssh-keys`(D162)·`serial-tools`(D163·D164)는 이 저장소의 글 그대로 agent·serial 다음에 끼워 항목 30개·id·순서를 유지했다. 도움말 창은 항목 제목을 h3, `###` 소제목을 h4 로 그리는데 `settings.css` 는 h2·h3 에 스타일을 주어 제목이 14px 로 작게 보였다 → `.help-body h3`(17px)·`h4`(14px)·`li > ul` 로 고침. 명세 `spec/ui/help.md` 도 원본의 자세한 판에 1.2.0 주제·HP11 을 더해 바꿈. 시험 `help.test.ts` 에 원본 소제목·새 주제 위치를 지키는 4개 추가 | 사용자 요청("git에 업데이트가 필요한 사항은 import-plans에 md파일로 최대한 자세하게"). 두 사본 비교(내용이 다른 파일 104개)에서 동작이 다른 곳은 도움말 CSS 하나였고, 나머지 코드는 같은 동작을 달리 쓴 것이었다(계획서 §E). 로컬 `be.proxy.cmdStart` 문구의 `{error}` 는 `i18n.Errorf` 가 원인을 이미 붙여 두 번 찍히므로 git 판이 맞다. 원본 PC 에서 git 사본에 적용해 tsc·vitest 69파일 520개 통과. 계획서 docs/import-plans/2026-12-02-1-help-original-restore.md |
```

### D.7 `CHANGELOG.md` — 맨 위 버전 절(`## 1.2.0 — 2026-11-28`) **앞에** 넣는다

```markdown
## 미배포 (2026-12-02 작업분, 버전 미정)

### 바뀐 것
- **도움말 본문**을 처음 쓴 원래 글로 바꿨다 — 명령 모음의 "변수", 매크로의 "단축키" 같은 소제목과 예시가 더 들어 있다. 1.2.0 의 "SSH 키 만들기와 서버에 등록", "시리얼 HEX 보기·HEX 보내기·XMODEM" 항목은 그대로다. (D167)

### 수정
- 도움말 창에서 항목 제목이 본문 소제목만 한 크기(14px)로 작게 보이던 문제. (D167)

```

> 1.2.0 을 **아직 스토어에 제출하지 않았고 릴리스 저장소에도 올리지 않았다면**, 위 절 대신 `## 1.2.0` 절의 "새 기능" 도움말 줄 끝과 "수정" 에 같은 내용을 넣고 1.2.0 을 같은 번호로 다시 만드는 방법(D133·D166 방식)도 있다. 이미 올렸으면 미배포 절로 두고 다음 버전에 넣는다. 어느 쪽인지는 적용하는 사람이 정한다.

### D.8 `CLAUDE.md` — import-plans 칸의 끝 문장

before:
```markdown
**도움말 본문 `locales/help/{ko,en}.md` 는 계획서에 전체가 없어 이 저장소에서 새로 썼다(D155)** |
```

after:
```markdown
**도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4** |
```

---

## E. 검토했지만 옮기지 않는 것

원본 PC 와 git 의 차이 중 아래는 **옮기지 않는다**. 같은 일을 다시 비교하지 않도록 남긴다.

| 영역 | 차이 | 판단 |
|---|---|---|
| Go `internal/sshconn/proxy_command*.go` | git 에만 `treeKiller`(Windows Job 객체로 cmd.exe 아래 프로세스까지 끝냄), `commandAddr` 모양, `ExpandProxyCommand` 쓰는 방식 | git 이 더 낫거나 같은 동작. 끝의 `%`·모르는 `%x` 를 그대로 두는 동작은 양쪽 같다(git 시험 `end%`) |
| `be.proxy.cmdStart` 문구 | 원본 `…실행하지 못했습니다: {error}` + 코드가 `"error", errStart.Error()` 를 넘김 / git 은 `{error}` 없음 | `i18n.Errorf(id, err, …)` 가 `"%s: %w"` 로 원인을 이미 붙인다(`internal/i18n/i18n.go` 173행). 원본 방식은 원인이 두 번 찍힌다 → **git 이 맞다** |
| `be.proxy.cmdTimeout` | 원본은 `io.EOF` 를 감쌈("…끝냈습니다: EOF"), git 은 nil | git 이 더 깔끔 |
| Go `internal/importer/apply.go` `linkJumpChain`, `securecrt.go`, `session/loginscript.go`, `sshconn/forward_count.go`, `app/lifecycle_windows.go` 등 | 함수 위치·주석·지역 변수 이름 | 동작 같음 |
| Go 시험(`jumpchain_test`, `loginscript_import_test`, `loginsecret_test`, `forward_count_test`, `proxy_command_test`, `inpackage_windows_test`) | 같은 경우를 다른 모양으로 시험 | 양쪽 모두 같은 동작을 덮는다 |
| 프런트 `state/triggers.ts` | 원본 `anyRules()` 검사 / git 은 `rules.length === 0` 검사 + `merged` 비었을 때 다시 합침 | 동작 같음 |
| `SettingsRules.tsx`, `LoginScriptTable.tsx`, `HostEditor.tsx`, `ForwardsDialog.tsx`, `hostForm.ts`, `forwards.ts`, `format.ts`, `macros.ts` | 구조·주석·아이콘(원본 `KeyRound` 아이콘 / git 🔑 글자) | 동작 같음. 보관함 값 칸의 아이콘 모양만 다르다 |
| `state/followups.test.ts`, `Automation.test.tsx`, `keys.test.ts`, `SettingsShortcuts.test.tsx` | 같은 시나리오를 다르게 씀 | 동작 같음 |
| `locales/*.json` 10개 | 원본에만 있는 키 0개. 값이 다른 키: ko 3 · en 12 · ja·zh 23 등 — 같은 뜻의 다른 번역(ja 는 원본 "ウィンドウ"/git "ペイン" 등) | git 이 1.2.0 으로 낸 문구를 유지. `be.proxy.cmdStart` 는 위 까닭으로 git 이 맞다 |
| 도움말 CSS 그 밖의 값 | 표 테두리·코드 바탕·`mark` 색·`.set-nav-help` 여백 | 모양 차이, git 유지 |
| `spec/` 의 다른 문서(behavior/terminal·session·lifecycle·shortcuts, data/store, import, ipc, protocols, ui/dialogs·host-editor·settings·shell) | 같은 내용을 다르게 씀. git 에는 1.2.0 내용이 더 있다 | git 유지 |
| `docs/decisions.md` D134~D160 행, `CHANGELOG.md`, `docs/manual/*`, `docs/scenarios*.md`, `docs/store/*`, `docs/host-settings/06_gcc-race.md` | 문구 차이, git 판이 1.2.0 기준으로 더 새롭다 | git 유지 |
| 원본 PC 에만 있는 파일 | Xshell 세션 `100.102.204.43 [GATEWAY].xsh`, 백업 `xbackup20260508.xts`(비밀번호가 들 수 있음), 루트 `.claude/launch.json`, WIP 아카이브 4건(git 은 1건으로 합침), 계획서 zip 2개 | 개인 파일·중복. 저장소에 넣지 않는다 |

---

## F. 검증 (원본 PC 에서 한 것)

git 사본(2026-12-02 09:37 복사본)을 임시 폴더에 복사하고, 원본 PC 의 `frontend/node_modules` 를 접합(`mklink /J`)으로 연결해(`package.json` 양쪽 같음) 시험했다.

| 단계 | 명령 | 결과 |
|---|---|---|
| 적용 전 | `node run-vitest.mjs run src/lib/help.test.ts src/lib/help.followup.test.ts src/screens/HelpDialog.test.tsx` | 3개 파일 44개 통과 |
| 도움말·명세·CSS·hostSave 적용, git 판 help.test.ts 그대로 | `node run-vitest.mjs run` | 520 중 1개 실패 — `screen saver` (§D.4) |
| 시험 고친 뒤 | `npx tsc --noEmit` / `node run-vitest.mjs run` | tsc 오류 없음 / **69개 파일 520개 통과** |

하지 않은 것: `wails build`, 앱 화면 확인(§G).

---

## G. 적용 뒤 수동 확인

| # | 조작 | 기대 |
|---|---|---|
| 1 | 왼쪽 위 물음표 → "처음 실행" | 항목 제목이 17px 굵게(본문 소제목보다 크게), 위쪽 여백 없이 |
| 2 | "명령 모음과 변수" | 소제목 "변수" 가 14px 로 본문과 구분돼 보인다 |
| 3 | 기능 순서 목록 | "에이전트 전달" 다음 "SSH 키 만들기와 서버에 등록", "텔넷·시리얼·로컬 터미널" 다음 "시리얼 HEX 보기·HEX 보내기·XMODEM" |
| 4 | 언어 English | 같은 위치에 "Create an SSH key and add it to a server", "Serial hex view, hex send and XMODEM" |
| 5 | 검색 `cloudflared` | "프록시와 프록시 명령" 이 첫 결과, 미리 보기에 cloudflared |
| 6 | spec/ui/help.md HP1~HP11 | 명세대로 |
| 7 | (선택) 도움말 그림 | 바뀐 화면이 없으므로 다시 찍지 않는다. 새 두 항목에는 그림이 없다(git 과 같음) |

---

## H. 부록 — 파일 전문

각 파일은 `<!-- FILE: 경로 -->` 줄 다음의 `~~~~~~~~` 사이가 내용 전부다(경로는 `cli-manager-cr` 기준). §C.1 스크립트로 꺼낸다.

### H.1 `locales/help/ko.md`

<!-- FILE: locales/help/ko.md -->
~~~~~~~~markdown
<!--
DariTerm 도움말 (설정 옆 [도움말] 창, D155). 문구를 고칠 때는 이 파일과 en.md 만 고친다.
형식: "## 제목 {#id}" 한 개가 한 항목이다. id 는 언어마다 같아야 한다(설정 화면의 도움말 연결에 쓴다).
쓸 수 있는 꾸밈: ### 소제목, 문단, "- " 목록, "1. " 번호 목록, 표(| a | b |), "> " 안내, **굵게**, `코드`, ``` 코드 블록.
"Q: 질문" 줄과 바로 아래 답 줄(빈 줄까지)은 질문 카드 하나(자주 묻는 질문).
"![설명](파일.png)" 한 줄은 그림: locales/help/img/<언어>/파일 (없으면 en → ko, 그래도 없으면 안 그림). 그림은 frontend 의 `npm run help:capture` 로 다시 찍는다.
-->

## 처음 실행 {#start}

DariTerm 은 서버에 접속해 일하는 사람을 위한 터미널 프로그램입니다. SSH·Telnet·시리얼 장비·이 PC 의 터미널(cmd, PowerShell, WSL)을 한 창에서 탭과 창 나누기로 함께 쓰고, 서버 비밀번호와 키는 암호화해 이 PC 에만 저장합니다.

처음 실행하면 네 단계를 거칩니다.

1. **언어 선택** — 10개 언어 중에서 고릅니다. 나중에 설정 > 화면 > 언어에서 바꿀 수 있습니다.
2. **사용 용도** — 개인용(무료, 기한 없음) 또는 업무용(30일 평가 뒤 라이선스).
3. **앱 잠금 비밀번호 만들기** — 8자 이상. 서버 비밀번호·키를 이 비밀번호로 암호화합니다. 어디에도 보내지 않습니다.
4. **복구 코드 저장** — 24자리 코드가 **한 번만** 보입니다. 비밀번호를 잊었을 때 이 코드로만 되살릴 수 있으니 안전한 곳에 적어 두세요.

> PuTTY·SecureCRT·Xshell 을 쓰던 PC 라면 저장된 세션을 가져오라고 안내합니다(→ 가져오기).

## 화면 둘러보기 {#screen}

- **왼쪽 위 아이콘**: 서버 목록 표시/숨김, 매크로&명령 모음, 모든 창 일괄 입력, 설정, **도움말**(이 창).
- **사이드바**: 위쪽은 서버 목록(즐겨찾기·최근 사용·서버 구역), 아래쪽은 매크로&명령 모음. 두 구역 사이의 경계를 끌어 높이를 바꿉니다. 사이드바 오른쪽 가장자리를 끌면 너비가 바뀝니다.
- **탭 막대**: 열린 연결. 지금 탭은 위쪽에 색 막대가 있습니다(서버 색, 없으면 파랑). 창을 여러 개로 나눈 탭에는 창 수 배지가 붙습니다.
- **창 머리글**: 서버 이름과 접속 대상. 포트 포워딩이 있으면 `⇄ N` 버튼이 보입니다. 오른쪽 버튼들 앞의 `↑1.2 K ↓34 M` 은 이 세션의 **전송량**(↑ 보낸 것 = 입력, ↓ 받은 것 = 출력, 세션을 연 뒤 누적)이고 1초마다 바뀝니다. 창이 좁으면 숨겨집니다.
- **상태 표시줄**: 지금 창의 연결 상태와 연결 시간, 사용 형태, 매크로 녹화 배지, 오른쪽 끝의 "잠금 해제됨"(누르면 바로 잠급니다).

![처음 화면 — 사이드바의 서버 목록과 매크로&명령 모음](screen.png)

## 서버 등록하기 {#servers}

1. 사이드바 **[서버 추가]** (또는 폴더 우클릭 > 여기에 서버 추가).
2. **일반** 탭: 프로토콜(SSH/Telnet/시리얼/로컬), 표시 이름, 주소, 포트, 사용자 이름, 폴더, 태그, 환경, 색, 메모.
   - 주소 칸에 `user@10.0.0.11:22` 처럼 넣으면 사용자·주소·포트로 나눠 채웁니다.
   - **환경**을 "운영"으로 정하면 빨간 테두리로 표시되고 위험한 명령 앞에서 한 번 더 묻습니다.
   - 서버에 색·환경을 정하지 않으면 **폴더의 색·환경을 물려받습니다**.
3. **로그인** 탭(SSH): 비밀번호 / 키 파일 / SSH 에이전트 / 접속할 때마다 입력. 다른 서버와 같은 계정을 쓰려면 "공유 계정"을 고릅니다.
4. **고급** 탭: 경유 서버, 프록시, 에이전트 전달, 연결 유지(tmux), 접속 후 실행할 명령, 인코딩, 터미널 종류, 연결 유지 신호(keepalive).
5. **포트 포워딩** 탭(SSH), **자동화** 탭(로그인 스크립트·이 서버의 출력 트리거).
6. **[저장]** 또는 **[저장하고 연결]**.

![서버 편집 > 일반 탭](servers.png)

서버를 끌어 다른 폴더로 옮기거나, 여러 개를 Ctrl·Shift 로 골라 한꺼번에 옮기고 지울 수 있습니다. 즐겨찾기·최근 사용 구역은 제목을 눌러 접습니다.

## 연결하기 {#connect}

- 사이드바에서 서버를 **더블클릭**하거나 우클릭 > 새로 열기 / 옆에 열기 / 아래 창으로 열기.
- **Ctrl+K**(빠른 연결): 이름·IP 일부를 치고 Enter. 저장하지 않은 서버도 `user@host:port` 로 바로 연결합니다.
- 빠른 연결에서 `>` 를 치면 명령이 나옵니다: 새 로컬 터미널, 설정 열기, 테마 전환, 앱 잠그기, 매크로 녹화 시작/정지 등.
- **Ctrl+Alt+T**: 이 PC 의 터미널.
- 연결이 끊기면 설정 > 연결 "연결이 끊기면 다시 연결"에 따라 2·4·8·16·30초 간격으로 다시 연결합니다. 멈춘 뒤에는 그 창에서 Enter 를 누르면 다시 연결합니다. 끊긴 까닭은 터미널에 한 줄로 나옵니다.

![빠른 연결(Ctrl+K)](connect.png)

## 로그인과 서버 키 확인 {#auth}

- **처음 연결하는 서버**는 키 지문을 보여 줍니다. 서버 관리자가 알려 준 값과 같으면 [믿고 연결]. 나중에 키가 바뀌면 경고가 뜨니, 이유를 모르면 연결하지 마세요.
- 비밀번호를 물을 때 **"암호화해 저장하고 다음부터 자동 로그인"** 을 체크하면 보관함에 저장합니다.
- 키 파일은 OpenSSH 형식과 PuTTY 의 PPK(v2·v3)를 읽습니다. 암호가 걸린 키는 키 암호를 묻습니다.
- **SSH 에이전트**: Windows OpenSSH 에이전트와 PuTTY 의 Pageant 에 올라간 키로 로그인합니다.
- 앱이 잠긴 동안에는 비밀번호·키 확인 창을 띄우지 않습니다. 재연결에 필요한 값이 없으면 잠금을 풀 때까지 기다렸다가 이어서 연결합니다.

## 보관함과 앱 잠금 {#vault}

서버 비밀번호·키·경유 서버와 프록시 계정은 **보관함**에 앱 잠금 비밀번호로 암호화해 저장합니다.

![설정 > 보안 — 자동 잠금과 저장된 계정](vault.png)

- **자동 잠금**: 설정 > 보안 > 자동 잠금(분). 그 시간 동안 입력이 없거나, **Windows 를 잠그거나**, 절전하면 앱을 잠급니다. 연결은 끊기지 않습니다. 0이면 끕니다.
- Windows 잠금은 **Windows 세션의 잠금 상태**로 판단합니다. 그래서 화면 보호기가 떠 있어도 Windows 가 실제로 잠기지 않았으면("다시 시작할 때 로그온 화면 표시"를 끈 화면 보호기) 앱도 잠그지 않습니다. 유휴 시간 조건은 그대로 적용됩니다.
- **Windows 로그인으로 열기**: 설정 > 보안에서 켜면 비밀번호 대신 Windows 계정으로 엽니다.
- **저장된 계정**: 설정 > 보안에서 이름을 바꾸거나 지웁니다. 어느 서버가 쓰는지 보입니다. 로그인 스크립트에 쓸 비밀번호 항목도 여기서 만듭니다.
- **비밀번호를 잊었을 때**: 잠금 화면 > "복구 코드로 재설정".

## 터미널 쓰기 {#terminal}

| 하고 싶은 일 | 방법 |
|---|---|
| 복사 | 마우스로 끌어 선택하면 바로 복사(또는 Ctrl+Shift+C) |
| 붙여넣기 | Ctrl+V 또는 마우스 오른쪽 클릭 |
| 캡처 이미지를 서버로 | 화면을 캡처한 뒤 Ctrl+V(또는 Ctrl+Alt+V) → 서버에 올리고 그 경로를 입력 |
| 파일 경로 넣기 | 탐색기에서 파일을 터미널로 끌어 놓기 |
| 글자 찾기 | Ctrl+Shift+F — 찾은 곳이 강조되고 스크롤 막대에 표시됩니다 |
| 글자 크기 | Ctrl+= 크게, Ctrl+- 작게, Ctrl+0 원래대로 |
| 실행 없이 줄바꿈 | Shift+Enter |

> 운영 서버 보호: 환경이 "운영"인 서버에서 `rm -rf`, `reboot`, `DROP TABLE` 같은 명령을 치거나 붙여넣으면 바로 실행하지 않고 다시 묻습니다. 패턴은 설정 > 입력에서 바꿉니다.

## 탭·창 나누기·일괄 입력 {#tabs}

| 하고 싶은 일 | 방법 |
|---|---|
| 같은 서버를 옆에 하나 더 | Ctrl+Shift+D(오른쪽), Ctrl+Shift+E(아래) |
| 창 사이 이동 | Alt+방향키 |
| 한 창만 크게 | Ctrl+Shift+Enter |
| 탭 이동 | Ctrl+Tab, Ctrl+1~9 |
| 여러 서버에 같은 입력 | Ctrl+Shift+B — 그 탭의 모든 창에 입력(일괄 입력) |
| 화면을 좌우 둘로 | 탭 우클릭 > 오른쪽 화면으로 보내기, 또는 탭을 오른쪽 가장자리로 끌어 놓기 |
| 탭 닫기 | Ctrl+Shift+W |

- 일괄 입력이 켜진 탭에서는 **명령 모음과 매크로도** 그 탭의 연결된 모든 창에서 실행됩니다.
- 왼쪽 위 쇠사슬 아이콘은 화면에 보이는 **모든 탭**의 창에 함께 입력합니다.
- 설정 > 연결 "마지막 화면 배치 복원"을 켜면 다음 실행 때 같은 탭과 창 배치로 다시 연결합니다.

## 경유 서버 (점프 호스트) {#jump}

밖에서 바로 들어갈 수 없는 서버에 접속하려고 먼저 거쳐 가는 SSH 서버입니다(ProxyJump).

- 서버 편집 > 고급 > **경유 서버**에서 등록한 SSH 서버를 고르거나 "직접 입력"으로 `user@host:port` 를 넣습니다.
- 경유 서버도 자기 경유 서버를 가질 수 있어 여러 단계로 이어집니다(5단계까지).
- 대상 서버의 인증은 이 PC 에서 직접 합니다. 경유 서버에 내 키·비밀번호를 두지 않습니다.
- 직접 입력한 경유 서버의 비밀번호는 `{표시 이름} 경유 서버` 라는 별도 보관함 항목에 저장합니다.
- SSH 에이전트 전달은 대상 서버에만 합니다.

## 프록시와 프록시 명령 {#proxy}

서버 편집 > 고급 > **프록시 경유**에서 고릅니다. 경유 서버가 있으면 맨 바깥 서버(이 PC 가 직접 연결하는 서버)의 프록시만 씁니다.

![서버 편집 > 고급 — 프록시 명령](proxy.png)

- **HTTP 프록시(CONNECT)**, **SOCKS5 프록시**: 주소·포트, 필요하면 사용자 이름과 비밀번호(보관함에 `{표시 이름} 프록시` 로 저장).
- **프록시 명령 (ProxyCommand)**: 서버까지의 통로를 외부 명령의 입출력으로 만듭니다. OpenSSH 의 ProxyCommand 와 같습니다.
  - `%h` 는 서버 주소, `%p` 는 포트, `%r` 은 사용자 이름, `%%` 는 `%` 로 바뀝니다.
  - 예: `ssh -W %h:%p bastion`, `ncat --proxy proxy:8080 %h %p`, `cloudflared access ssh --hostname %h`
  - Windows 에서는 명령 프롬프트(cmd)에서 실행한 것과 같습니다. 그 프로그램이 이 PC 에 설치돼 있어야 합니다.
  - 명령이 20초 안에 응답하지 않으면 끝내고, 명령이 바로 끝나면 그 프로그램이 낸 오류 끝부분을 연결 실패 안내에 붙입니다.
  - 안내 줄에는 프로그램 이름만 보입니다(인자에 비밀이 들 수 있어서).

## 포트 포워딩 {#forward}

서버 편집 > **포트 포워딩** 탭에서 추가합니다.

![서버 편집 > 포트 포워딩 탭](forward.png)

| 종류 | 뜻 |
|---|---|
| L (로컬) | 이 PC 의 포트로 들어온 연결을 서버 쪽 주소로 보냅니다 |
| R (원격) | 서버의 포트로 들어온 연결을 이 PC 쪽 주소로 보냅니다 |
| D (동적) | 이 PC 의 포트가 SOCKS 프록시가 됩니다(브라우저에 지정해 서버 쪽 망으로 접속) |

- 연결하면 터미널에 포워딩마다 한 줄씩 결과가 나옵니다.
- 창 머리글의 **`⇄ N`** 버튼(또는 창 우클릭 > 포트 포워딩 보기)을 누르면 목록이 나옵니다: 종류, 듣는 주소, 대상, 상태(동작 중/실패와 까닭), **지금 이어져 있는 연결 수**, **전송량**(↑ 보낸 바이트 · ↓ 받은 바이트, 연결한 뒤 누적).
- 숫자는 창을 열 때 한 번 읽습니다. 다시 보려면 [새로고침]. [복사]로 목록을 글자로 복사합니다.
- 전송량은 포워딩을 쓰는 프로그램 쪽에서 본 값입니다: ↑ 는 그 프로그램이 보낸 것, ↓ 는 받은 것. 동적(D)은 SOCKS 협상 몇 바이트도 함께 셉니다.

## 에이전트 전달 {#agent}

서버 편집 > 고급 > **SSH 에이전트 전달**을 켜면 이 PC 에이전트(Windows OpenSSH 에이전트 또는 Pageant)의 키를 서버 안에서 쓸 수 있습니다. 서버에서 또 다른 서버로 `ssh` 하거나 `git clone` 할 때 키를 서버에 복사하지 않아도 됩니다.

> 믿을 수 있는 서버에서만 켜세요. 그 서버의 관리자는 연결된 동안 내 에이전트에 서명을 요청할 수 있습니다.

## SSH 키 만들기와 서버에 등록 {#ssh-keys}

비밀번호 대신 키로 로그인하게 바꾸는 순서입니다.

1. **설정 > 보안 > 저장된 계정**의 [SSH 키 만들기]: 이름, 종류(Ed25519 권장, 오래된 서버는 RSA 4096), 키 암호(선택)를 넣고 [만들기]. 키는 보관함에 암호화되어 저장됩니다.
2. 비밀번호로 서버에 접속한 창에서 우클릭 > **공개 키를 이 서버에 등록…** → 키를 고르고 [등록]. 서버의 `~/.ssh/authorized_keys` 에 한 줄이 들어갑니다(이미 있으면 그대로).
3. "다음 접속부터 이 서버에 이 키로 로그인"을 켜 두면 서버 설정도 키 로그인으로 바뀝니다.

- 키 계정 줄의 [공개 키]로 공개 키 한 줄과 지문을 보고 복사할 수 있습니다(다른 서버·GitHub 등에 붙여 넣기).
- 등록은 서버에서 `sh` 로 실행합니다. Windows OpenSSH 서버처럼 `sh` 가 없으면 공개 키를 복사해 직접 넣으세요.

## 연결 유지 (tmux) {#tmux}

서버 편집 > 고급 > **연결 유지 (tmux)** 를 켜면 접속할 때 tmux 세션에 붙습니다. 앱을 닫거나 연결이 끊겨도 서버의 작업은 계속 돌고, 다시 열면 같은 화면으로 돌아옵니다.

- 서버에 tmux 가 있어야 합니다. 세션 이름은 비우면 표시 이름으로 정합니다.
- 완전히 끝내려면 그 창에서 `exit` 를 입력합니다.
- 로컬 터미널은 WSL 셸에서 쓸 수 있습니다.

## 텔넷·시리얼·로컬 터미널 {#serial}

- **텔넷**: 주소·포트(기본 23). 끊긴 까닭(서버가 닫음 / 네트워크 오류)을 터미널에 보여 줍니다.
- **시리얼**: 포트(COM), 속도, 데이터 비트, 패리티, 정지 비트, 흐름 제어(없음·XON/XOFF·RTS/CTS), Enter 가 보낼 글자(CR·LF·CRLF), 로컬 에코. 장치를 뽑으면 "포트가 닫혔습니다 (까닭)" 이 나오고 자동 재연결은 하지 않습니다.
- **로컬**: 이 PC 의 셸(cmd, PowerShell, WSL 등)과 시작 폴더.
- **인코딩**(SSH·텔넷·시리얼): UTF-8, EUC-KR, CP949, Shift_JIS, EUC-JP, GBK, Big5, Latin-1.

## 시리얼 HEX 보기·HEX 보내기·XMODEM {#serial-tools}

시리얼 창의 우클릭 메뉴에 있습니다(연결된 동안).

- **HEX 로 보기**: 받은 바이트를 `01 41 FF  |.A.|` 처럼 16진과 글자로 보입니다(한 줄 16바이트, 받은 조각마다 새 줄). 다시 누르면 "글자로 보기".
- **HEX 보내기…**: `01 03 00 00 00 0A C5 CD` 처럼 적은 바이트를 그대로 보냅니다(띄어 써도, 붙여 써도, `0x01,0x03` 도 됩니다). 창은 열려 있어 같은 값을 되풀이해 보낼 수 있습니다.
- **XMODEM 보내기 / XMODEM-1K 보내기**: 파일을 고른 뒤 장치에서 받기를 시작하세요(부트로더의 `loadx` 등). 1K 는 1024바이트 블록이라 빠릅니다(장치가 CRC 를 쓸 때만).
- **XMODEM 받기**: 저장할 이름을 고른 뒤 장치에서 보내기를 시작하세요. 마지막 블록 끝의 채움(0x1A)은 떼어 냅니다.
- 전송 중에는 키 입력이 장치로 가지 않습니다. **Ctrl+C** 나 "XMODEM 전송 취소"로 그만둡니다.

## 파일 주고받기 (SFTP) {#sftp}

1. SSH 로 연결한 뒤 **Ctrl+Shift+S**(또는 오른쪽 위 아이콘).
2. 오른쪽에 서버 파일 목록이 나옵니다.
   - 올리기: 탐색기 파일을 목록에 끌어 놓기
   - 받기·편집: 파일 우클릭 > 다운로드 / "이 PC 앱으로 편집"(저장하면 서버에 올라감)
   - 미리보기: 파일 더블클릭
   - 정렬: 이름·크기·수정일 머리를 누르기(폴더는 항상 위)
   - [터미널을 이 폴더로 이동]: 지금 폴더로 `cd`
3. **서버에서 서버로 복사**: 한 탭의 파일을 다른 서버 탭으로 끌어 놓으면 창 아래 복사 목록에 진행이 보입니다.
4. 전송 중에는 `이름.dtpart-xxxxxxxx` 임시 이름에 쓰고 끝나야 원래 이름으로 바꿉니다. 끊기면 원래 파일은 그대로 남습니다.

## ZMODEM (sz · rz) {#zmodem}

SFTP 를 쓸 수 없는 곳(경유 서버를 여러 번 거친 셸, `sudo`·`su` 로 바꾼 계정, 시리얼 장비)에서 파일을 주고받습니다.

- 서버에서 `sz 파일` → 이 PC 로 받습니다(설정 > 파일 전송의 폴더, 비면 다운로드 폴더).
- 서버에서 `rz` → 이 PC 에서 파일을 고르면 보냅니다.
- 전송 중 Ctrl+C 로 취소합니다. 서버가 60초 동안 응답하지 않으면 중단합니다.
- 서버에 `lrzsz` 같은 프로그램이 있어야 합니다. tmux 안에서는 대개 동작하지 않습니다.

## 명령 모음과 변수 {#snippets}

자주 쓰는 명령을 저장해 두고 클릭 한 번으로 입력합니다.

1. 왼쪽 위 `<>` 아이콘으로 매크로&명령 모음을 열고 **[새 명령]**.
2. 이름·명령(여러 줄 가능), "입력하고 바로 실행"(끝에 Enter).
3. 목록에서 누르면 지금 창에 입력합니다. 일괄 입력이 켜진 탭이면 그 탭의 모든 창에 들어갑니다.

### 변수
명령에 `{{이름}}` 을 적으면 누를 때 값을 묻습니다. 기본값은 `{{이름:값}}`.

```
systemctl restart {{서비스}} --no-block {{옵션:-q}}
```

`{{.Names}}` 처럼 점으로 시작하는 것은 변수가 아닙니다(docker 형식 그대로). 글자 그대로 쓰려면 `\{{이름}}`. 지난 값은 앱이 켜져 있는 동안 기억합니다.

> 명령·매크로는 암호화되지 않고 저장됩니다. 비밀번호를 적지 마세요.

## 매크로 {#macros}

매크로는 단계의 목록입니다. 앞 입력의 결과를 기다렸다가 다음 입력을 보냅니다. 목록에서 **파랑 "매크로 N단계"** 배지가 붙은 항목입니다.

![매크로&명령 모음 — 파랑 배지가 매크로](macros.png)

- **만들기**: [새 매크로]. 단계마다 *기다릴 글자*(비우면 출력이 0.5초 조용해질 때까지, 길어도 10초)와 *보낼 글자*, Enter 여부. 기다릴 글자가 30초 안에 나오지 않으면 멈춥니다.
- **녹화**: [매크로 녹화](동그라미)를 누르고 터미널에 평소처럼 입력한 뒤 다시 눌러 멈춥니다. Enter 마다 한 단계가 됩니다. 녹화 중에는 상태 표시줄에 빨간 배지가 보입니다.
- **실행**: 목록에서 누르면 지금 창에서 실행합니다. **일괄 입력이 켜진 탭이면 그 탭의 연결된 모든 창에서 따로따로 실행**합니다(창마다 자기 출력을 기다립니다). 이미 매크로가 도는 창은 건너뜁니다.
- **중지**: 도는 동안 항목의 [중지].
- 운영 서버 창이 대상에 하나라도 있고 위험한 명령이 들었으면 실행 전에 묻습니다.
- 제어 문자는 `\x03`(Ctrl+C), `\e`(Esc) 처럼 적습니다. 변수 `{{이름}}` 도 씁니다.

### 단축키
설정 > 단축키에 매크로 명령 세 개가 있습니다. 처음에는 키가 없습니다(vi·tmux 와 겹치지 않게). 원하는 키를 주세요.

| 명령 | 하는 일 |
|---|---|
| 매크로 녹화 시작/정지 | 지금 창의 입력을 녹화하거나 멈춥니다 |
| 마지막 매크로 다시 실행 | 마지막으로 실행한 매크로를 그때의 변수 값으로 지금 대상(일괄 입력이면 탭의 모든 창)에서 다시 실행 |
| 지금 창의 매크로 중지 | 지금 대상에서 도는 매크로를 멈춤 |

## 로그인 스크립트 {#login-script}

접속하자마자 하는 입력(`sudo su -`, 장비의 `enable` 등)을 자동으로 합니다. 서버 편집 > **자동화** 탭.

![서버 편집 > 자동화 — 로그인 스크립트와 이 서버의 출력 트리거](login-script.png)

- 단계마다 *기다릴 글자*와 *보낼 글자*. 서버 출력에 기다릴 글자가 나오면 보낼 글자 + Enter 를 보내고 다음 단계로 갑니다. 기다릴 글자가 비면 바로 보냅니다. 대소문자는 구분하지 않습니다.
- 접속할 때마다(재접속 포함) 처음부터 한 번씩 실행합니다. 한 단계가 20초 안에 넘어가지 않거나 직접 입력하면 멈춥니다.
- `{{password}}` 는 그 서버에 로그인할 때 쓴 비밀번호로 바뀝니다(SSH 비밀번호 로그인일 때).
- **보관함 값**: 로그인과 **다른** 비밀번호(su·enable 등)는 보낼 글자에 적지 말고 [보관함 값]에서 보관함 항목을 고르세요. 그 항목의 비밀번호를 보내며 파일에는 항목 id 만 남습니다.
  - 항목은 설정 > 보안 > 저장된 계정에서 만들거나 서버 편집에서 비밀번호를 저장해 만듭니다.
  - 앱이 잠긴 동안에도 그 연결에서 이미 한 번 읽은 값은 다시 쓸 수 있습니다. 읽은 적이 없으면 보내지 않고 멈춥니다.
- 스크립트가 끝나면 고급 탭의 "접속 후 실행할 명령"(또는 tmux 연결)을 보냅니다.

> 보낼 글자는 암호화되지 않고 저장됩니다. 비밀번호는 `{{password}}` 나 보관함 값을 쓰세요.

## 키워드 강조 {#highlight}

설정 > **출력 규칙** > 키워드 강조. 터미널 출력의 글자를 색으로 표시합니다(예: `ERROR` 빨강, `WARN` 노랑).

- 찾을 글자 또는 정규식, 대소문자 구분, 글자색 또는 바탕색.
- 앞에 있는 규칙이 우선합니다. 화면 표시만 바꾸고 로그·복사한 글자는 그대로입니다.

## 출력 트리거 {#triggers}

출력에 특정 글자가 나오면 알림·소리·자동 응답을 합니다. 보이지 않는 탭의 출력도 살핍니다.

![설정 > 출력 규칙 — 출력 트리거와 Windows 알림](triggers.png)

- **모든 연결의 규칙**: 설정 > 출력 규칙 > 출력 트리거.
- **이 서버의 규칙**: 서버 편집 > 자동화 > "이 서버의 출력 트리거". 그 서버에 연결한 창에서만 쓰고, 설정의 규칙과 함께 동작합니다. 서버를 저장할 때 함께 저장됩니다.
- 규칙마다: 찾을 글자(정규식 가능), 대소문자, **알림**, **소리**, **자동 응답**(보낼 글자, Enter).
- **Windows 알림**: "앱이 뒤에 있으면 Windows 알림도 띄우기"(기본 켬)를 켜 두면, 알림을 켠 규칙이 맞았을 때 DariTerm 창이 앞에 있지 않으면 Windows 알림 센터에도 띄웁니다. 한 번에 맞은 여러 줄은 알림 하나로 묶습니다.
- 같은 규칙은 한 창에서 1초에 한 번만. 자동 응답이 10초에 5번을 넘으면 그 창에서 그 규칙을 끕니다(끝없는 반복 방지).
- 운영 서버에는 자동 응답을 보내지 않습니다("운영 서버 위험 명령 경고"를 켠 경우). 내가 치고 있는 줄의 에코나 전체 화면 프로그램(vi 등) 안의 글자에는 반응하지 않습니다.

## 출력 기록 (로그) {#log}

설정 > **로그**에서 켭니다.

![설정 > 로그](log.png)

- 터미널 출력을 연결마다 텍스트 파일(`{표시 이름}-{날짜-시각}.log`)로 남깁니다. [로그 폴더 열기]로 위치를 엽니다.
- 줄마다 시각 붙이기, ANSI 그대로 저장(색까지), 내려 쓰기 주기, 보관 기간(지난 파일 자동 삭제).
- 켜면 이미 열린 연결도 그때부터 기록합니다.

## 다른 프로그램에서 가져오기 {#import}

사이드바 **[가져오기]**. 찾은 항목을 체크하고 [n개 가져오기].

| 가져올 곳 | 옮기는 것 |
|---|---|
| PuTTY | 저장된 세션(SSH·텔넷·시리얼), 인코딩, 키 파일 |
| SecureCRT | 세션 폴더와 폴더 구조, 포트 포워딩, 방화벽 세션(경유 서버) |
| Xshell | 내보내기 파일(.xts) 또는 세션 파일(.xsh)·세션 폴더, 포트 포워딩 |
| ssh config | Host 블록, IdentityFile, 포워딩, **ProxyJump(여러 단계)**, **ProxyCommand** |
| AWS EC2 | 모든 리전의 인스턴스, 사설 IP 서버는 같은 VPC 의 bastion 을 경유 서버로 |

- **ProxyJump 여러 단계**: `ProxyJump a,b` 는 대상 → b → a 순으로 이어집니다(대상의 경유 서버는 b, b 의 경유 서버는 a). 각 단계 서버가 함께 가져올 목록이나 기존 서버에 있어야 합니다. 이미 있던 서버의 경유 서버는 바꾸지 않고 알려 줍니다.
- **ProxyCommand**: 서버의 프록시 명령으로 옮깁니다. ProxyJump 가 함께 있으면 ProxyJump 를 씁니다.
- **로그인 스크립트**: SecureCRT 의 로그온 동작(Expect/Send)이 켜진 세션은 "옮기지 않음" 안내를 붙입니다. 서버 편집 > 자동화에서 다시 넣어 주세요.
- 비밀번호는 가져오지 않습니다. 처음 연결할 때 한 번 입력해 저장하면 됩니다.

## 백업과 동기화 {#sync}

- **백업**: 설정 > 백업 > [백업 내보내기]. 다른 PC 에서 [백업 가져오기] 후 원래 PC 의 앱 잠금 비밀번호로 엽니다.
- **git 동기화**: 설정 > git 동기화에 **비공개** git 저장소 주소를 넣으면 앱 잠금 비밀번호로 암호화한 파일 하나만 올려 여러 PC 의 서버 목록·설정·명령 모음을 맞춥니다. 저장소 인증은 이 PC 의 git 설정(SSH 키, credential helper)을 씁니다.

## 단축키 {#shortcuts}

설정 > **단축키**에서 명령마다 키를 바꾸거나 지웁니다. "단축키 사용"을 끄면 앱 단축키 전체가 꺼져 그 키들이 터미널(서버)로 갑니다(vi·tmux 와 겹칠 때). 다른 명령이 쓰던 키를 고르면 그 명령의 키는 비워집니다.

![설정 > 단축키](shortcuts.png)

| 기본 키 | 동작 |
|---|---|
| Ctrl+K | 빠른 연결 |
| Ctrl+Alt+T | 새 로컬 터미널 |
| Ctrl+Shift+W | 창 닫기 |
| Ctrl+Shift+D / E | 같은 서버를 오른쪽에 / 아래에 |
| Alt+방향키 | 창 이동 |
| Ctrl+Shift+Enter | 창 최대화 |
| Ctrl+Tab / Ctrl+1~9 | 탭 이동 |
| Ctrl+Shift+F | 터미널에서 찾기 |
| Ctrl+Shift+S | SFTP 창 |
| Ctrl+Shift+B | 일괄 입력 |
| Ctrl+Shift+L | 서버 목록 표시/숨김 |
| Ctrl+= / - / 0 | 글자 크기 |
| F11 | 창 최대화/복원 |
| (키 없음) | 매크로 녹화·다시 실행·중지 |

붙여넣기(Ctrl+V, Ctrl+Alt+V)·복사(Ctrl+Shift+C)는 바꿀 수 없고, 단축키를 꺼도 동작합니다.

## 설정 한눈에 {#settings}

설정(톱니바퀴)은 바꾸는 즉시 저장됩니다.

![설정 > 화면](settings.png)

| 구역 | 내용 |
|---|---|
| 화면 | 언어, 테마, 터미널 색상, 글꼴, 커서, 벨, 창 크기 기억, 창 나누기 최대 개수 |
| 입력 | 복사·붙여넣기 방식, 여러 줄 붙여넣기 확인, 운영 서버 위험 명령 경고와 패턴 |
| 단축키 | 명령별 키, 단축키 사용 |
| 출력 규칙 | 키워드 강조, 출력 트리거, Windows 알림 |
| 파일 전송 | 이미지를 올릴 서버 폴더, 오래된 업로드 정리, 서버 간 복사 임시 폴더, ZMODEM |
| 연결 | 끊기면 다시 연결, 마지막 화면 배치 복원 |
| 로그 | 출력 기록과 그 방식 |
| git 동기화 / 보안 / 백업 / 정보 | 동기화, 자동 잠금·Windows 로그인·저장된 계정, 백업, 버전·라이선스·업데이트 확인 |

## 개인용·업무용과 업데이트 {#license}

- **개인용**(학습·개인 프로젝트·취미)은 무료이고 기한이 없습니다.
- **업무용**(회사·기관·단체의 업무)은 30일 평가 뒤 사용하는 사람마다 라이선스가 필요합니다. 키는 설정 > 정보 > 사용 형태에 붙여 넣고 [적용].
- **업데이트 확인**: 설정 > 정보 > [업데이트 확인]. Microsoft Store 판은 스토어가, 설치 파일 판은 새 버전 페이지를 엽니다.
- 구매 문의: soli97403@gmail.com

## 자주 묻는 질문 {#faq}

질문마다 칸 하나로 나눠 두었습니다. 찾는 낱말을 검색 칸에 치면 그 낱말이 든 항목만 보입니다.

Q: 연결이 자꾸 끊겨요.
설정 > 연결 "연결이 끊기면 다시 연결"을 켜 두세요. 서버 편집 > 고급의 연결 유지 신호(keepalive) 간격을 줄이면 방화벽이 끊는 것을 막을 수 있습니다. 끊긴 까닭은 터미널에 나옵니다.

Q: 창을 닫아도 서버 작업이 계속 돌았으면 해요.
서버 편집 > 고급 > 연결 유지 (tmux).

Q: 다른 탭의 빌드가 끝나면 알고 싶어요.
출력 트리거에 `BUILD SUCCESS` 같은 글자를 넣고 알림을 켜세요. 앱이 뒤에 있으면 Windows 알림으로도 옵니다.

Q: `su -` 비밀번호를 자동으로 넣고 싶어요.
로그인 스크립트에서 기다릴 글자 `password` 단계의 [보관함 값]에 su 비밀번호 항목을 고르세요. 보낼 글자에 비밀번호를 적지 않아도 되고 파일에 평문으로 남지 않습니다.

Q: 회사 프록시 뒤라 SSH 가 안 돼요.
서버 편집 > 고급 > 프록시 경유에서 HTTP/SOCKS5 를 고르거나, 회사에서 쓰는 터널 프로그램(`ssh -W`, `cloudflared` 등)이 있으면 프록시 명령으로 지정하세요. `%h` 는 서버 주소, `%p` 는 포트, `%r` 은 사용자 이름으로 바뀝니다.

Q: 포트 포워딩으로 얼마나 주고받았는지 보고 싶어요.
창 머리글의 `⇄ N` 버튼을 누르면 포워딩마다 보낸·받은 양(접속한 뒤 누적)이 보입니다.

Q: 이 세션에서 얼마나 주고받았는지 보고 싶어요.
창 머리글 오른쪽의 `↑ … ↓ …` 가 세션을 연 뒤 보낸 양(입력)과 받은 양(출력)입니다. 마우스를 올리면 정확한 값이 보입니다. 재접속해도 이어서 세고, SFTP·포트 포워딩은 따로 셉니다. 창이 좁으면(머리글 360px 이하) 보이지 않으니 창을 넓히거나 한 창만 크게(Ctrl+Shift+Enter) 보세요.

Q: 화면 보호기만 떠도 앱이 잠겨요.
앱은 Windows 가 실제로 잠겼을 때만 따라 잠급니다. 그래도 잠기면 설정 > 보안 > 자동 잠금(분)을 확인하세요. 입력이 없는 시간으로도 잠깁니다.

Q: PPK 키가 안 읽혀요.
암호를 확인하세요. 안 되면 PuTTYgen > Conversions > Export OpenSSH key 로 바꿔 주세요.

Q: 내 정보가 어디로 전송되나요?
아니요. 서버 목록·비밀번호·키·라이선스 확인은 모두 이 PC 안에서만 처리합니다(git 동기화를 켜면 암호화한 파일만 내 저장소로 올라갑니다).
~~~~~~~~

### H.2 `locales/help/en.md`

<!-- FILE: locales/help/en.md -->
~~~~~~~~markdown
<!--
DariTerm help (the [Help] window next to Settings, D155). To change the text, edit only this file and ko.md.
Format: each "## Title {#id}" is one topic. The id must be the same in every language (Settings links to topics by id).
Allowed markup: ### subheading, paragraphs, "- " lists, "1. " numbered lists, tables (| a | b |), "> " notes, **bold**, `code`, ``` code blocks.
A "Q: question" line and the answer lines right below it (up to a blank line) make one question card (FAQ).
A "![caption](file.png)" line is a picture: locales/help/img/<lang>/file (falls back to en → ko; skipped if missing). Retake pictures with `npm run help:capture` in frontend.
-->

## First launch {#start}

DariTerm is a terminal app for people who work on servers. It puts SSH, Telnet, serial devices and this PC's terminals (cmd, PowerShell, WSL) in one window with tabs and split panes, and keeps server passwords and keys encrypted on this PC only.

The first launch has four steps.

1. **Language** — pick one of 10 languages. You can change it later in Settings > Appearance > Language.
2. **Usage** — Personal (free, no time limit) or Business (license after a 30-day evaluation).
3. **Create an app lock password** — at least 8 characters. Server passwords and keys are encrypted with it. It is never sent anywhere.
4. **Save the recovery code** — the 24-character code is shown **only once**. It is the only way back if you forget the password, so keep it somewhere safe.

> If this PC used PuTTY, SecureCRT or Xshell, DariTerm offers to import the saved sessions (→ Import).

## A tour of the window {#screen}

- **Top-left icons**: show/hide the server list, Macros & snippets, type into all panes, Settings, **Help** (this window).
- **Sidebar**: the server list on top (Favorites, Recent and Servers sections) and Macros & snippets below. Drag the border between them to change the height; drag the sidebar's right edge to change its width.
- **Tab bar**: open connections. The current tab has a color bar on top (the server color, or blue). Tabs split into several panes show a pane-count badge.
- **Pane header**: server name and target. If port forwarding is set, a `⇄ N` button appears. The `↑1.2 K ↓34 M` before the buttons on the right is this session's **traffic** (↑ sent = input, ↓ received = output, since the session opened), updated every second. It is hidden when the pane is narrow.
- **Status bar**: the current pane's connection state and duration, usage type, the macro recording badge, and "Unlocked" at the far right (click to lock now).

![Main window — server list and macros & snippets in the sidebar](screen.png)

## Adding servers {#servers}

1. **[Add server]** in the sidebar (or right-click a folder > Add server here).
2. **General** tab: protocol (SSH/Telnet/Serial/Local), display name, address, port, user name, folder, tags, environment, color, notes.
   - Typing `user@10.0.0.11:22` in the address box splits it into user, address and port.
   - Setting the **environment** to "Production" draws a red border and asks again before dangerous commands.
   - A server without its own color/environment **inherits the folder's**.
3. **Sign-in** tab (SSH): password / key file / SSH agent / ask every time. Choose "Shared account" to use the same account as other servers.
4. **Advanced** tab: jump server, proxy, agent forwarding, keep session (tmux), command after connecting, encoding, terminal type, keepalive.
5. **Port forwarding** tab (SSH) and **Automation** tab (login script and this server's output triggers).
6. **[Save]** or **[Save and connect]**.

![Server editor > General tab](servers.png)

Drag servers to move them between folders, or select several with Ctrl/Shift to move or delete them together. Click the Favorites/Recent titles to collapse those sections.

## Connecting {#connect}

- **Double-click** a server in the sidebar, or right-click > Open new / Open beside / Open below.
- **Ctrl+K** (Quick connect): type part of a name or IP and press Enter. Unsaved servers connect directly as `user@host:port`.
- Type `>` in Quick connect for commands: new local terminal, open settings, switch theme, lock the app, start/stop macro recording and more.
- **Ctrl+Alt+T**: a terminal on this PC.
- When a connection drops, DariTerm reconnects after 2, 4, 8, 16 and 30 seconds if Settings > Connection "Reconnect when disconnected" is on. After it stops, press Enter in the pane to reconnect. The reason for the disconnect is shown as a line in the terminal.

![Quick connect (Ctrl+K)](connect.png)

## Login and host keys {#auth}

- For a **server you connect to for the first time**, the key fingerprint is shown. If it matches what the server admin gave you, choose [Trust and connect]. If the key changes later you get a warning — do not connect if you do not know why.
- When asked for a password, check **"Encrypt and save, log in automatically next time"** to store it in the vault.
- Key files can be OpenSSH format or PuTTY PPK (v2 and v3). Encrypted keys ask for the passphrase.
- **SSH agent**: logs in with the keys loaded in the Windows OpenSSH agent or PuTTY's Pageant.
- While the app is locked, no password or host-key windows are shown. If a reconnect needs something it does not have, it waits until you unlock and then continues.

## Vault and app lock {#vault}

Server passwords, keys, and jump-server and proxy accounts are stored in the **vault**, encrypted with the app lock password.

![Settings > Security — auto-lock and saved accounts](vault.png)

- **Auto-lock**: Settings > Security > Auto-lock (minutes). The app locks after that much idle time, when **Windows is locked**, or on sleep. Connections stay open. 0 turns it off.
- Windows lock is detected from **the Windows session's lock state**. A screensaver alone (with "On resume, display logon screen" turned off) does not lock the app, because Windows itself is not locked. The idle-time rule still applies.
- **Unlock with Windows sign-in**: turn it on in Settings > Security to unlock with your Windows account instead of the password.
- **Saved accounts**: rename or delete them in Settings > Security; you can see which servers use each one. Create password items for login scripts here too.
- **Forgot the password**: lock screen > "Reset with recovery code".

## Using the terminal {#terminal}

| To do this | Do this |
|---|---|
| Copy | Drag to select — it is copied right away (or Ctrl+Shift+C) |
| Paste | Ctrl+V or right-click |
| Send a screenshot to the server | Capture the screen, then Ctrl+V (or Ctrl+Alt+V) → it is uploaded and its path is typed |
| Insert a file path | Drag a file from Explorer onto the terminal |
| Find text | Ctrl+Shift+F — matches are highlighted and marked on the scrollbar |
| Font size | Ctrl+= larger, Ctrl+- smaller, Ctrl+0 reset |
| New line without running | Shift+Enter |

> Production protection: on a server whose environment is "Production", typing or pasting commands such as `rm -rf`, `reboot` or `DROP TABLE` asks again instead of running right away. Change the patterns in Settings > Input.

## Tabs, panes and broadcast input {#tabs}

| To do this | Do this |
|---|---|
| Open the same server again beside it | Ctrl+Shift+D (right), Ctrl+Shift+E (below) |
| Move between panes | Alt+arrow keys |
| Maximize one pane | Ctrl+Shift+Enter |
| Switch tabs | Ctrl+Tab, Ctrl+1–9 |
| Type into several servers | Ctrl+Shift+B — input goes to every pane in the tab (broadcast) |
| Split the window left/right | Right-click a tab > Send to right side, or drag a tab to the right edge |
| Close a tab | Ctrl+Shift+W |

- In a tab with broadcast on, **commands and macros also run** in every connected pane of that tab.
- The chain icon at the top left types into the panes of **all visible tabs**.
- With Settings > Connection "Restore last layout" on, the next launch reconnects with the same tabs and panes.

## Jump servers {#jump}

A jump server (bastion, ProxyJump) is an SSH server you go through to reach servers that are not reachable directly.

- Server editor > Advanced > **Jump server**: choose a saved SSH server or "Enter manually" and type `user@host:port`.
- A jump server can have its own jump server, so chains of several hops work (up to 5).
- Authentication to the target happens from this PC. Your keys and passwords are not placed on the jump server.
- The password of a manually entered jump server is saved as a separate vault item named `{display name} jump server`.
- SSH agent forwarding applies to the target server only.

## Proxies and proxy commands {#proxy}

Choose in Server editor > Advanced > **Connect through a proxy**. With a jump server, only the proxy of the outermost server (the one this PC connects to) is used.

![Server editor > Advanced — proxy command](proxy.png)

- **HTTP proxy (CONNECT)** and **SOCKS5 proxy**: address and port, plus a user name and password if needed (saved in the vault as `{display name} proxy`).
- **Proxy command (ProxyCommand)**: the path to the server is the input/output of an external command, just like OpenSSH's ProxyCommand.
  - `%h` becomes the server address, `%p` the port, `%r` the user name, `%%` a literal `%`.
  - Examples: `ssh -W %h:%p bastion`, `ncat --proxy proxy:8080 %h %p`, `cloudflared access ssh --hostname %h`
  - On Windows it runs as if typed in Command Prompt (cmd). The program must be installed on this PC.
  - If the command does not respond within 20 seconds it is stopped; if it exits right away, the end of its error output is added to the connection error.
  - Status lines show only the program name (its arguments may contain secrets).

## Port forwarding {#forward}

Add forwards in Server editor > **Port forwarding**.

![Server editor > Port forwarding tab](forward.png)

| Type | Meaning |
|---|---|
| L (local) | Connections to a port on this PC go to an address on the server side |
| R (remote) | Connections to a port on the server go to an address on this PC's side |
| D (dynamic) | A port on this PC becomes a SOCKS proxy (point your browser at it to reach the server's network) |

- After connecting, the terminal shows one line per forward with its result.
- Click the **`⇄ N`** button in the pane header (or right-click the pane > View port forwarding) to see the list: type, listen address, destination, state (active / failed with the reason), **connections open now** and **traffic** (↑ bytes sent · ↓ bytes received since connecting).
- The numbers are read when the window opens. Click [Refresh] to update. [Copy] copies the list as text.
- Traffic is counted from the side of the program using the forward: ↑ is what it sent, ↓ what it received. Dynamic (D) forwards also count the few bytes of SOCKS negotiation.

## Agent forwarding {#agent}

Turn on Server editor > Advanced > **SSH agent forwarding** to use the keys in this PC's agent (Windows OpenSSH agent or Pageant) inside the server — for example to `ssh` further or `git clone` without copying keys to the server.

> Only turn it on for servers you trust. While connected, that server's administrator can ask your agent to sign.

## Create an SSH key and add it to a server {#ssh-keys}

How to switch a server from password to key sign-in.

1. **Settings > Security > Saved accounts** > [Create SSH key]: enter a name, the type (Ed25519 recommended, RSA 4096 for older servers) and an optional passphrase, then [Create]. The key is stored encrypted in the vault.
2. In a pane signed in to the server with a password, right-click > **Add public key to this server…**, pick the key and click [Add]. One line is added to `~/.ssh/authorized_keys` on the server (nothing changes if it is already there).
3. Leave "Sign in to this server with this key from next time" on to switch the server settings to key sign-in as well.

- [Public key] on a key account shows the public key line and fingerprint to copy (for other servers, GitHub and so on).
- Adding runs `sh` on the server. If the server has no `sh` (for example Windows OpenSSH), copy the public key and add it yourself.

## Keep session (tmux) {#tmux}

With Server editor > Advanced > **Keep session (tmux)** on, connecting attaches to a tmux session. Work on the server keeps running when you close the app or lose the connection, and reopening returns to the same screen.

- tmux must be installed on the server. An empty session name uses the display name.
- To end it completely, type `exit` in that pane.
- Local terminals can use it in a WSL shell.

## Telnet, serial and local terminals {#serial}

- **Telnet**: address and port (default 23). The reason for a disconnect (closed by the server / network error) is shown in the terminal.
- **Serial**: port (COM), speed, data bits, parity, stop bits, flow control (none, XON/XOFF, RTS/CTS), what Enter sends (CR, LF, CRLF), local echo. Unplugging the device shows "Port closed (reason)"; serial does not reconnect automatically.
- **Local**: a shell on this PC (cmd, PowerShell, WSL…) and a start folder.
- **Encoding** (SSH, Telnet, serial): UTF-8, EUC-KR, CP949, Shift_JIS, EUC-JP, GBK, Big5, Latin-1.

## Serial hex view, hex send and XMODEM {#serial-tools}

In the right-click menu of a serial pane (while connected).

- **Show as hex**: received bytes are shown as hex and text, like `01 41 FF  |.A.|` (16 bytes per line, each received chunk on a new line). Click again for "Show as text".
- **Send hex…**: sends bytes written like `01 03 00 00 00 0A C5 CD` as they are (spaced, run together or `0x01,0x03`). The window stays open so you can send the same value again.
- **Send with XMODEM / XMODEM-1K**: pick a file, then start receiving on the device (for example `loadx` in a boot loader). 1K uses 1024-byte blocks and is faster (only when the device uses CRC).
- **Receive with XMODEM**: pick a name to save as, then start sending on the device. The padding (0x1A) at the end of the last block is removed.
- During a transfer, keys are not sent to the device. Press **Ctrl+C** or "Cancel XMODEM transfer" to stop.

## File transfer (SFTP) {#sftp}

1. Connect with SSH, then press **Ctrl+Shift+S** (or the top-right icon).
2. The server's files appear on the right.
   - Upload: drag files from Explorer onto the list
   - Download / edit: right-click a file > Download / "Edit with an app on this PC" (saving uploads it back)
   - Preview: double-click a file
   - Sort: click the Name, Size or Modified header (folders stay on top)
   - [Move terminal to this folder]: `cd` to the folder you are viewing
3. **Server-to-server copy**: drag files from one server tab to another; progress appears in the copy list at the bottom.
4. While transferring, files are written under a temporary name `name.dtpart-xxxxxxxx` and renamed when done, so an interrupted transfer leaves the original file intact.

## ZMODEM (sz · rz) {#zmodem}

Transfer files where SFTP is not available (shells reached through several jump servers, accounts switched with `sudo`/`su`, serial devices).

- Run `sz file` on the server → it is received on this PC (the folder in Settings > File transfer, or Downloads if empty).
- Run `rz` on the server → choose files on this PC to send.
- Press Ctrl+C to cancel. The transfer stops if the server does not respond for 60 seconds.
- The server needs a program such as `lrzsz`. It usually does not work inside tmux.

## Commands and variables {#snippets}

Save commands you use often and type them with one click.

1. Open Macros & snippets with the `<>` icon at the top left and click **[New command]**.
2. Name, command (multiple lines allowed), and "Type and run" (adds Enter).
3. Click an item to type it into the current pane. In a tab with broadcast on, it goes to every pane in the tab.

### Variables
Put `{{name}}` in a command to be asked for the value when you run it. Give a default with `{{name:value}}`.

```
systemctl restart {{service}} --no-block {{options:-q}}
```

Names starting with a dot, such as `{{.Names}}`, are not variables (Docker format stays as is). To type the braces literally, write `\{{name}}`. Last values are remembered while the app is running.

> Commands and macros are stored unencrypted. Do not put passwords in them.

## Macros {#macros}

A macro is a list of steps. It waits for the result of one input before sending the next. Macros have a blue **"Macro · N steps"** badge in the list.

![Macros & snippets — the blue badge marks a macro](macros.png)

- **Create**: [New macro]. Each step has *wait for* text (empty = wait until output is quiet for 0.5 s, at most 10 s), *send* text and whether to press Enter. If the wait-for text does not appear within 30 seconds, the macro stops.
- **Record**: click [Record macro] (the circle), type in the terminal as usual, then click again to stop. Each Enter becomes a step. A red badge shows in the status bar while recording.
- **Run**: click it in the list to run it in the current pane. **In a tab with broadcast on, it runs separately in every connected pane of the tab** (each pane waits for its own output). Panes already running a macro are skipped.
- **Stop**: the item's [Stop] while it runs.
- If any target pane is a production server and the macro contains a dangerous command, you are asked first.
- Write control characters as `\x03` (Ctrl+C) or `\e` (Esc). Variables `{{name}}` work too.

### Shortcuts
Settings > Shortcuts has three macro commands. They have no key at first (to avoid clashing with vi and tmux) — assign your own.

| Command | What it does |
|---|---|
| Start/stop macro recording | Records the current pane's input, or stops |
| Run last macro again | Runs the last macro again with the same variable values in the current target (every pane of the tab with broadcast on) |
| Stop macro in this pane | Stops the macros running in the current target |

## Login script {#login-script}

Automates what you type right after connecting (`sudo su -`, `enable` on network devices…). Server editor > **Automation** tab.

![Server editor > Automation — login script and this server's output triggers](login-script.png)

- Each step has *wait for* and *send* text. When the wait-for text appears in the output, the send text plus Enter is sent and the script moves on. An empty wait-for sends immediately. Case is ignored.
- It runs once from the top on every connection (including reconnects). It stops if a step does not advance within 20 seconds or when you type yourself.
- `{{password}}` becomes the password you logged in to that server with (SSH password login).
- **Vault value**: for a password **different** from the login password (su, enable…), do not write it in the send text — choose a vault item in [Vault value]. That item's password is sent and only the item id is stored in the file.
  - Create items in Settings > Security > Saved accounts, or by saving a password in a server editor.
  - While the app is locked, a value already read once for that connection can be reused. If it was never read, nothing is sent and the script stops.
- When the script finishes, the Advanced tab's "command after connecting" (or the tmux attach) is sent.

> Send text is stored unencrypted. For passwords use `{{password}}` or a vault value.

## Keyword highlighting {#highlight}

Settings > **Output rules** > Keyword highlighting. Colors words in terminal output (for example `ERROR` red, `WARN` yellow).

- Text or regular expression, case sensitivity, text color or background.
- Earlier rules win. Only the display changes; logs and copied text are unchanged.

## Output triggers {#triggers}

When certain text appears in the output, notify, beep or reply automatically. Output of tabs you are not looking at is watched too.

![Settings > Output rules — output triggers and Windows notifications](triggers.png)

- **Rules for every connection**: Settings > Output rules > Output triggers.
- **Rules for one server**: Server editor > Automation > "Output triggers for this server". They apply only in panes connected to that server, together with the rules in Settings, and are saved with the server.
- Per rule: text (regex allowed), case, **notify**, **sound**, **auto reply** (text to send, Enter).
- **Windows notifications**: with "Also show a Windows notification when the app is in the background" on (default), a matching rule with notify on also shows a Windows notification when the DariTerm window is not in front. Several lines matched at once become one notification.
- The same rule fires at most once a second per pane. If its auto reply fires more than 5 times in 10 seconds, the rule is turned off for that pane (to stop endless loops).
- Auto replies are not sent to production servers (when the production command warning is on). Echo of the line you are typing and text inside full-screen programs (vi…) are ignored.

## Output log {#log}

Turn it on in Settings > **Logs**.

![Settings > Log](log.png)

- Saves terminal output per connection as a text file (`{display name}-{date-time}.log`). [Open log folder] opens the location.
- Timestamp each line, keep ANSI as received (with colors), flush interval, retention (old files are deleted automatically).
- Connections already open start logging from that moment.

## Importing from other apps {#import}

**[Import]** in the sidebar. Check what you want and click [Import n].

| From | What is imported |
|---|---|
| PuTTY | Saved sessions (SSH, Telnet, serial), encoding, key file |
| SecureCRT | Session folder and its folder structure, port forwarding, firewall sessions (jump servers) |
| Xshell | Export file (.xts) or session files (.xsh) / session folder, port forwarding |
| ssh config | Host blocks, IdentityFile, forwards, **ProxyJump (multiple hops)**, **ProxyCommand** |
| AWS EC2 | Instances in all regions; private-IP servers go through a bastion in the same VPC |

- **ProxyJump with several hops**: `ProxyJump a,b` is linked as target → b → a (the target's jump server is b, b's is a). Each hop must be in the import list or among existing servers. Jump servers of existing servers are not changed; you are told instead.
- **ProxyCommand**: becomes the server's proxy command. If ProxyJump is also set, ProxyJump is used.
- **Login scripts**: SecureCRT sessions with Logon Actions (Expect/Send) turned on get a "not imported" note. Add them again in Server editor > Automation.
- Passwords are not imported. Enter and save them once on first connect.

## Backup and sync {#sync}

- **Backup**: Settings > Backup > [Export backup]. On another PC, [Import backup] and unlock with the original PC's app lock password.
- **git sync**: enter a **private** git repository in Settings > git sync to keep server lists, settings and commands in step across PCs. Only one file encrypted with the app lock password is uploaded. Authentication uses this PC's git setup (SSH key, credential helper).

## Shortcuts {#shortcuts}

In Settings > **Shortcuts** you can change or clear the key of each command. Turning off "Use shortcuts" disables all app shortcuts so those keys go to the terminal (server) — useful when they clash with vi or tmux. Choosing a key used by another command clears that command's key.

![Settings > Shortcuts](shortcuts.png)

| Default key | Action |
|---|---|
| Ctrl+K | Quick connect |
| Ctrl+Alt+T | New local terminal |
| Ctrl+Shift+W | Close pane |
| Ctrl+Shift+D / E | Same server to the right / below |
| Alt+arrow keys | Move between panes |
| Ctrl+Shift+Enter | Maximize pane |
| Ctrl+Tab / Ctrl+1–9 | Switch tabs |
| Ctrl+Shift+F | Find in terminal |
| Ctrl+Shift+S | SFTP panel |
| Ctrl+Shift+B | Broadcast input |
| Ctrl+Shift+L | Show/hide server list |
| Ctrl+= / - / 0 | Font size |
| F11 | Maximize/restore window |
| (no key) | Macro record / run again / stop |

Paste (Ctrl+V, Ctrl+Alt+V) and copy (Ctrl+Shift+C) cannot be changed and keep working with shortcuts off.

## Settings at a glance {#settings}

Settings (the gear) are saved as soon as you change them.

![Settings > Appearance](settings.png)

| Section | Contents |
|---|---|
| Appearance | Language, theme, terminal colors, font, cursor, bell, remember window size, maximum panes |
| Input | Copy/paste behavior, multi-line paste confirmation, production command warning and patterns |
| Shortcuts | Key per command, use shortcuts |
| Output rules | Keyword highlighting, output triggers, Windows notifications |
| File transfer | Server folder for uploaded images, upload cleanup, temp folder for server-to-server copy, ZMODEM |
| Connection | Reconnect when disconnected, restore last layout |
| Logs | Output log and its options |
| git sync / Security / Backup / About | Sync; auto lock, Windows sign-in, saved accounts; backup; version, license, update check |

## Personal, business and updates {#license}

- **Personal** use (learning, personal projects, hobbies) is free with no time limit.
- **Business** use (work for a company, institution or organization) needs a license per user after a 30-day evaluation. Paste the key in Settings > About > Usage and click [Apply].
- **Check for updates**: Settings > About > [Check for updates]. The Microsoft Store version updates through the Store; the installer version opens the new release page.
- Purchases: soli97403@gmail.com

## FAQ {#faq}

Each question is a separate card. Type a word in the search box to see only the topics that contain it.

Q: My connection keeps dropping.
Keep Settings > Connection "Reconnect when disconnected" on. A shorter keepalive interval in Server editor > Advanced can stop firewalls from cutting idle connections. The reason is shown in the terminal.

Q: I want server work to keep running when I close the window.
Server editor > Advanced > Keep session (tmux).

Q: I want to know when a build in another tab finishes.
Add an output trigger for text like `BUILD SUCCESS` with notify on. With the app in the background you also get a Windows notification.

Q: I want the `su -` password typed automatically.
In the login script, choose your su password item in [Vault value] on the step waiting for `password`. You don't write the password in the send text, and it is not stored as plain text.

Q: SSH does not work behind the company proxy.
Choose HTTP or SOCKS5 in Server editor > Advanced > Connect through a proxy, or use your company's tunnel program (`ssh -W`, `cloudflared`…) as a proxy command. `%h` becomes the server address, `%p` the port and `%r` the user name.

Q: How much went through a port forward?
Click the `⇄ N` button in the pane header to see bytes sent and received per forward (since connecting).

Q: How much did this session send and receive?
The `↑ … ↓ …` on the right of the pane header shows bytes sent (input) and received (output) since the session opened. Hover it for exact values. It keeps counting across reconnects; SFTP and port forwards are counted separately. It is hidden in narrow panes (header 360px or less) — widen the pane or maximize it (Ctrl+Shift+Enter).

Q: The app locks while the screen saver is on.
The app locks only when Windows itself is locked. If it still locks, check Settings > Security > Auto-lock (minutes): the idle time also locks the app.

Q: My PPK key is not read.
Check the passphrase. If it still fails, convert it with PuTTYgen > Conversions > Export OpenSSH key.

Q: Is my information sent anywhere?
No. Server lists, passwords, keys and license checks are all handled on this PC only (with git sync on, only the encrypted file goes to your own repository).
~~~~~~~~

### H.3 `spec/ui/help.md`

<!-- FILE: spec/ui/help.md -->
~~~~~~~~markdown
# 도움말 창 (기능별 설명 · 검색)

> 작성: 2026-11-27 · 작성 방식: **원본에 없는 새 기능**이라 구현 세션이 직접 썼다(D106 이후의 방식) · 결정 D155
> 고침: 2026-11-27 — 목록 정렬(D156), 자주 묻는 질문 카드(D157), 그림과 자동 캡처(D158). 계획서 docs/import-plans/2026-11-27-18-help-sort-faq-images.md
> 고침: 2026-11-27 — 창 크기 조절, 그림 보기(전체/실제 크기), Esc 는 맨 위 겹만(D159). 계획서 docs/import-plans/2026-11-27-19-help-resize-image-viewer.md
> 고침: 2026-12-02 — 1.2.0 의 도움말 주제 2개(ssh-keys D162, serial-tools D163·D164)를 항목 목록에 넣고, 설정 구역 표를 11개 구역으로 나눔. 계획서 docs/import-plans/2026-12-02-1-help-original-restore.md

## 1. 여는 곳

| 곳 | 동작 |
|---|---|
| 왼쪽 위 아이콘 묶음의 **도움말**(물음표 동그라미, 툴팁 "도움말", 설정 오른쪽, ui/shell.md §2.0) | 첫 항목을 보이며 연다 |
| 설정 화면 왼쪽 아래 **"이 구역 도움말"**(ui/settings.md) | 설정을 닫고, 그 구역에 맞는 항목(§3)으로 연다. 도움말을 닫으면 설정이 같은 구역으로 다시 열린다 |

- 잠금 화면 동안은 열지 않는다. 단축키는 없다(F1 은 터미널 안의 프로그램이 쓴다).
- 설정 위에 겹쳐 띄우지 않는 까닭: 모달 두 개가 겹치면 Esc 한 번에 둘 다 닫혔다(D155 당시). D159 에서 Esc 는 맨 위 겹만 닫게 고쳤지만, 설정을 닫고 도움말만 띄우는 방식은 그대로 둔다(창 둘이 겹쳐 보이지 않게).

## 2. 창 모양 (크게 보기 모달)

- 제목 "도움말", 물음표 동그라미 아이콘. 기본 크기 820px × 화면 높이의 80%.
- **크기 조절**(D159): 카드 오른쪽 아래 모서리의 손잡이(빗금 두 줄, 마우스 모양 ↘↖, 제목 "끌어서 창 크기 조절 (두 번 누르면 원래 크기)").
  - 끌면 크기가 바뀐다. 카드는 가로 가운데·위쪽 고정이라 너비는 끈 거리의 2배, 높이는 끈 거리만큼 — 손잡이가 마우스를 따라온다. 본문·목록 높이는 카드를 따른다.
  - 최소 600 × 380, 최대 (앱 창 너비 − 40) × (앱 창 높이의 92% − 16). 앱 창이 더 작으면 최소가 이긴다.
  - 놓을 때 화면 저장소 `dariterm.helpSize`(`{w,h}`)에 저장하고 다음에 열 때 그 크기(지금 앱 창에 맞게 자름). 두 번 누르면 기본 크기로 돌아가고 저장값을 지운다.
  - 키보드: 손잡이에 포커스 뒤 방향키 20px, Shift+방향키 60px(바로 저장).
- **왼쪽 열**(250px): 위에 검색 칸(돋보기 아이콘, 플레이스홀더 "도움말 검색 (예: 매크로, 프록시 명령)", 열면 포커스), 그 아래 정렬 단추 두 개(검색어가 없을 때만), 그 아래 항목 목록.
  - **정렬 단추**(D156): `[기능 순서] [가나다순]` — 둘이 붙은 막대, 고른 쪽이 강조(`aria-pressed`). 무리 이름 "목록 순서". 이름순 단추의 글은 언어마다: ko 가나다순, en·de·fr·es·pt A–Z, ru А–Я, ja 名前順, zh 按名称, tw 依名稱.
    - 기능 순서: 본문 파일의 순서(처음 실행 → … → 자주 묻는 질문).
    - 이름순: **보이는 본문의 언어**(대체 언어면 영어)의 정렬 규칙으로 제목(꾸밈 기호를 뺀 글)을 정렬한다 — 한국어는 가나다, 영어는 ABC, 대소문자·악센트 무시, 숫자는 크기로. `tw` 는 `zh-TW` 로 정렬하고, 정렬 규칙을 쓸 수 없는 언어 코드면 기본 비교.
    - 고른 순서는 이 PC 의 화면 저장소(`dariterm.helpSort` = `feature`/`name`)에 남아 다음에 열 때도 쓴다. 읽을 수 없거나 모르는 값이면 기능 순서.
  - 검색어가 없으면 모든 항목을 고른 순서대로 제목만.
  - 검색어가 있으면 맞은 항목만 §4 의 순서로, 제목 아래에 흐린 두 줄 미리 보기(맞은 자리 둘레). 목록 위에 상태 줄 `{n}개 항목`, 하나도 없으면 `"{검색어}" 에 맞는 항목이 없습니다`.
  - 지금 보이는 항목은 강조(설정 내비게이션과 같은 모양, `aria-current`).
  - 검색 칸에서 Enter 는 첫 결과를 연다.
- **오른쪽**: 고른 항목의 제목(h3)과 본문. 본문의 `###` 소제목은 h4 로 그린다 — 제목 17px·소제목 14px 스타일은 이 두 태그에 준다(2026-12-02, git 판 CSS 가 h2·h3 에 주어 제목이 작게 보이던 것을 바로잡음). 글자를 선택해 복사할 수 있다. 고른 항목이 검색 결과에 없으면 첫 결과를 보인다.
- **강조**: 검색어의 낱말을 제목·목록·본문의 글자에서 노란 바탕으로 표시한다(대소문자 무시).
- 다른 언어의 본문을 대신 보이면 본문 위에 안내 "이 언어의 도움말이 아직 없어 영어로 보여 드립니다."
- **질문 카드**(D157): 본문의 질문·답 묶음은 테두리 있는 카드 하나씩으로 보인다. 위 줄은 파란 `Q` 표시 + 굵은 질문, 아래 줄은 회색 `A` 표시 + 답. 카드 사이 10px.
- **그림**(D158): 본문의 그림은 본문 폭 안, 높이 360px 까지 줄여 테두리와 함께 보이고 아래에 흐린 설명 한 줄. 그림 파일이 없으면 그 자리에 아무것도 그리지 않는다(설명도 없음).
  - 누르면(마우스 모양 돋보기 +, 제목 "눌러서 크게 보기") **그림 보기**(D159)가 열린다. D158 의 "본문 안에서 실제 크기로 펼치기"는 도움말 카드 폭에 잘려 그림 전체를 볼 수 없어서 바꿨다.
  - 그림 보기: 앱 창 전체를 덮는 어두운 겹. 위 줄에 설명, [실제 크기] 단추, 닫기 X. 처음에는 그림 **전체가 화면에 들어가게** 줄여 가운데에 보인다.
  - [실제 크기](또는 그림을 누르기)는 원래 크기로 보이고, 화면보다 크면 가로·세로로 스크롤해 끝까지 볼 수 있다. 단추는 [화면에 맞추기]로 바뀌어 다시 누르면 맞춘다.
  - Esc·X·어두운 곳 누르기는 그림 보기만 닫고 도움말은 그대로다(Esc 쌓임, ui/dialogs.md §1).

## 3. 설정 구역 → 항목

| 설정 구역 | 항목 id |
|---|---|
| 화면 | settings |
| 입력 | terminal |
| 단축키 | shortcuts |
| 출력 규칙 | triggers |
| 파일 전송 | sftp |
| 연결 | connect |
| 로그 | log |
| git 동기화 | sync |
| 보안 | vault |
| 백업 | sync |
| 정보 | license |

## 4. 검색

- 검색어를 공백으로 나눈 **모든 낱말**이 항목의 제목+본문(꾸밈 기호를 뺀 글자, 소문자)에 들어 있으면 맞은 것이다.
- 순서: 낱말마다 제목에 들어 있으면 100점, 본문에 나온 횟수만큼 1점씩 더한 점수가 높은 순. 같으면 본문 파일의 순서.
- 미리 보기: 첫 낱말이 처음 나온 자리(제목 뒤) 앞 30자부터 90자. 잘렸으면 앞뒤에 `…`.

## 5. 본문 파일

- 위치: `locales/help/<언어>.md`(언어 id 는 locales/*.json 과 같다). 화면 문구는 코드에 두지 않는다는 규칙(D75)에 따라 본문도 locales 아래에 둔다. 지금은 `ko.md`·`en.md` 두 개다. 그 언어 파일이 없으면 영어, 영어도 없으면 한국어를 보이고 §2 의 안내를 붙인다.
- 형식(작은 마크다운):
  - `## 제목 {#id}` 한 줄이 항목 하나를 시작한다. id 는 영문 소문자·숫자·`-` 이고 **언어마다 같고 같은 순서**다(§3 과 시험이 id 로 찾는다).
  - `### 소제목`, 문단(빈 줄로 나눔, 이어진 줄은 한 문단), `- ` 목록, `1. ` 번호 목록(두 칸 이상 들여 쓴 줄은 바로 위 항목의 하위), 표(`| a | b |`, 둘째 줄은 `---` 구분선), `> ` 안내 상자, ```` ``` ```` 코드 블록.
  - 글자 안의 꾸밈: `**굵게**`, `` `코드` ``. HTML 은 그리지 않는다(글자로 보인다).
  - 맨 앞의 `<!-- -->` 주석은 버린다(작성 안내용).
  - **질문**(D157): `Q: 질문` 으로 시작하는 줄과 그 바로 아래 줄들(빈 줄, 다음 `Q:` 줄, 항목 제목 전까지)이 질문·답 한 묶음이다. 답의 여러 줄은 한 문단으로 잇는다. 질문·답 모두 검색에 들어간다.
  - **그림**(D158): 한 줄 전체가 `![설명](파일)` 이면 그림이다. 파일 이름은 영문 소문자·숫자·`-` 와 확장자 `.png`·`.webp`·`.jpg` 만(경로·대문자는 그림이 아니라 글자로 남는다). 설명은 그림 아래 글과 검색에 쓴다.
    - 그림 파일: `locales/help/img/<언어>/<파일>`. 그 언어에 없으면 `en`, 그다음 `ko` 의 같은 이름 파일을 쓴다. 빌드할 때 앱에 함께 묶인다(인터넷 없이 보인다).
    - 그림은 손으로 찍지 않고 **자동 캡처**(`frontend` 에서 `npm run help:capture`, §7)로 만든다.
- 항목(2026-11-27, 2026-11-28 에 ssh-keys·serial-tools 를 더해 30개): start, screen, servers, connect, auth, vault, terminal, tabs, jump, proxy, forward, agent, ssh-keys, tmux, serial, serial-tools, sftp, zmodem, snippets, macros, login-script, highlight, triggers, log, import, sync, shortcuts, settings, license, faq.

## 6. 수용 기준

| # | 조작 | 기대 |
|---|---|---|
| HP1 | 왼쪽 위 도움말 | 창이 열리고 "처음 실행" 항목이 보인다 |
| HP2 | 검색 `프록시 명령` → Enter | 목록에 맞은 항목만, 첫 결과 "프록시와 프록시 명령"이 열리고 본문에 강조 |
| HP3 | 검색 `없는낱말xyz` | 상태 줄 `"없는낱말xyz" 에 맞는 항목이 없습니다` |
| HP4 | 설정 > 출력 규칙 > 이 구역 도움말 → 닫기 | "출력 트리거" 항목으로 열리고, 닫으면 설정의 출력 규칙으로 돌아간다 |
| HP5 | 언어 Deutsch 로 도움말 | 영어 본문과 대신 보인다는 안내 |
| HP6 | [가나다순] → 창을 닫고 다시 열기 | 첫 항목 "개인용·업무용과 업데이트", 다시 열어도 가나다순. [기능 순서] 로 "처음 실행" 이 맨 위 |
| HP7 | 영어에서 [A–Z] | 제목이 ABC 순 |
| HP8 | "자주 묻는 질문" | 질문 9개가 카드로 나뉘어 보인다(Q·A 표시) |
| HP9 | "프록시와 프록시 명령" 의 그림을 누르기 → [실제 크기] → [화면에 맞추기] → Esc | 그림 전체가 화면에 맞춰 보이고, 실제 크기·다시 맞춤, Esc 는 그림 보기만 닫는다 |
| HP10 | 오른쪽 아래 손잡이를 끌기 → 닫고 다시 열기 → 손잡이 두 번 누르기 | 크기가 마우스를 따라 바뀌고, 다시 열어도 그 크기, 두 번 누르면 기본 크기 |
| HP11 | 기능 순서 목록에서 "에이전트 전달" 다음, "텔넷·시리얼·로컬 터미널" 다음 (2026-12-02) | "SSH 키 만들기와 서버에 등록", "시리얼 HEX 보기·HEX 보내기·XMODEM" 이 있다. 모든 항목의 제목이 17px 굵게, "명령 모음과 변수" 의 "변수" 소제목이 14px 로 보인다 |

## 7. 그림 자동 캡처 (D158)

- 명령: `frontend` 폴더에서 `npm run help:capture` (옵션 `--langs ko,en`, `--only id,id`, `--theme dark|light`, `--headed`, `--port`). 새 의존성은 개발용 `playwright-core`(정확한 버전 고정) 하나이고, 브라우저는 따로 받지 않고 이 PC 의 Microsoft Edge 를 쓴다.
- 동작: vite 개발 서버로 화면을 띄우면 Wails 전역이 없어 **가짜 백엔드**(`src/ipc/fakeBackend.ts`, 메모리 안의 가짜 데이터)로 돈다. Edge 를 화면 없이 1280×820·배율 1 로 띄우고, 페이지를 열기 전에 화면 저장소에 `dariterm.helpCapture=1` 을 넣어 손잡이 `window.__dtHelpCapture`(`src/lib/helpCapture.ts`: ui·app 상태, saveSettings, invoke, openHost)를 받는다. 데모 데이터(예약 주소·example.com, 가짜 비밀)를 넣고 언어마다 화면을 열어 그 부분만 찍는다.
- 손잡이는 그 표시가 있을 때만 생긴다. 표시는 캡처 스크립트가 Playwright 의 빈 임시 프로필에서만 넣으므로 앱(WebView2)에는 생기지 않는다.
- 앱(WebView2)에 바로 붙지 않는 까닭: Wails v2.17.1 은 WebView2 브라우저 인자를 옵션으로 내주지 않고, `WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS` 도 먹지 않았다(Go 로더·`native_webview2loader` 모두 시험).
- 찍는 화면(12개 × ko·en): screen(창 전체, web-01 탭에서 `df -h`), servers(서버 편집 일반), proxy(고급 — 프록시 명령 칸을 가운데로), forward(포트 포워딩), login-script(자동화), connect(빠른 연결), macros(매크로&명령 모음), vault(설정 보안), triggers(설정 출력 규칙), shortcuts, settings(설정 화면), log.
- 그림 원본은 계획서 옆 폴더 `docs/import-plans/2026-11-27-18-help-sort-faq-images/img/` 에도 둔다(공유되는 곳은 import-plans 뿐). 그 폴더는 가져와 적용할 때만 쓰이고, 적용할 때 `locales/help/img/` 로 옮긴다. 다시 찍을 때는 `--copy-to ../docs/import-plans/2026-11-27-18-help-sort-faq-images/img` 로 두 곳을 함께 고친다.
- 화면을 바꾸면 다시 실행해 그림을 새로 만든다. 시험(`help.followup.test.ts`)이 본문이 가리키는 그림 파일이 ko·en 모두 있는지 본다.
~~~~~~~~

### H.4 `frontend/src/lib/help.test.ts`

<!-- FILE: frontend/src/lib/help.test.ts -->
~~~~~~~~ts
// 도움말 본문·검색(D155). 근거: spec/ui/help.md.
import { describe, expect, it } from 'vitest';
import ko from '../../../locales/help/ko.md?raw';
import en from '../../../locales/help/en.md?raw';
import { helpFor, markParts, parseHelp, searchHelp, searchTerms, SETTINGS_HELP_TOPIC, type HelpBlock, type HelpTopic } from './help';

const kt = parseHelp(ko);
const et = parseHelp(en);
const byId = (list: HelpTopic[], id: string) => list.find((x) => x.id === id)!;

describe('본문 (D155)', () => {
  it('한국어·영어의 항목 id 가 같은 순서로 같고, 겹치지 않으며, 항목마다 본문이 있다', () => {
    expect(kt.length).toBeGreaterThanOrEqual(25);
    expect(kt.map((x) => x.id)).toEqual(et.map((x) => x.id));
    expect(new Set(kt.map((x) => x.id)).size).toBe(kt.length);
    for (const t of [...kt, ...et]) expect(t.blocks.length, t.id).toBeGreaterThan(0);
  });

  it('이번에 넣은 기능이 도움말에 있다 (D145~D154)', () => {
    expect(byId(kt, 'proxy').haystack).toContain('%h');
    expect(byId(kt, 'forward').haystack).toContain('전송량');
    expect(byId(kt, 'macros').haystack).toContain('일괄 입력');
    expect(byId(kt, 'login-script').haystack).toContain('보관함 값');
    expect(byId(kt, 'triggers').haystack).toContain('windows 알림');
    expect(byId(kt, 'import').haystack).toContain('proxyjump');
    expect(byId(kt, 'vault').haystack).toContain('화면 보호기');
    expect(byId(et, 'vault').haystack).toContain('screensaver'); // 원본 영어 본문은 붙여 쓴다(2026-12-02)
  });

  it('설정 구역마다 연결된 도움말 항목이 있다', () => {
    const ids = new Set(kt.map((x) => x.id));
    for (const [section, id] of Object.entries(SETTINGS_HELP_TOPIC)) expect(ids.has(id), section).toBe(true);
  });

  it('표·목록·코드·안내를 읽는다', () => {
    const table = byId(kt, 'forward').blocks.find((b): b is Extract<HelpBlock, { kind: 'table' }> => b.kind === 'table')!;
    expect(table.head).toHaveLength(2);
    expect(table.rows).toHaveLength(3);
    const snip = byId(kt, 'snippets').blocks;
    expect(snip.some((b) => b.kind === 'code' && b.text.includes('{{서비스}}'))).toBe(true);
    expect(snip.some((b) => b.kind === 'note')).toBe(true);
    const list = byId(kt, 'servers').blocks.find((b) => b.kind === 'ol') as { items: { text: string; sub: string[] }[] };
    expect(list.items.some((item) => item.sub.length > 0)).toBe(true);
  });

  it('없는 언어는 영어 도움말을 쓰고 그렇다고 알린다', () => {
    const de = helpFor('de');
    expect(de.lang).toBe('en');
    expect(de.fallback).toBe(true);
    expect(helpFor('ko').fallback).toBe(false);
  });
});

describe('검색 (D155)', () => {
  it('모든 낱말이 든 항목만, 제목에 있으면 앞으로', () => {
    const hits = searchHelp(kt, '프록시 명령');
    expect(hits.length).toBeGreaterThan(0);
    expect(hits[0].topic.id).toBe('proxy');
    for (const h of hits) for (const w of ['프록시', '명령']) expect(h.topic.haystack).toContain(w);
  });

  it('대소문자를 가리지 않고, 빈 검색어는 결과가 없고, 없는 낱말은 빈 결과', () => {
    expect(searchHelp(et, 'PROXYCOMMAND').map((h) => h.topic.id)).toContain('proxy');
    expect(searchHelp(kt, '   ')).toEqual([]);
    expect(searchTerms('  a  B ')).toEqual(['a', 'b']);
    expect(searchHelp(kt, '없는낱말xyz')).toEqual([]);
  });

  it('미리 보기는 맞은 낱말 근처의 글이다', () => {
    const hit = searchHelp(kt, '보관함 값').find((h) => h.topic.id === 'login-script')!;
    expect(hit.snippet).toContain('보관함');
  });

  it('강조 조각: 정규식 특수 문자도 글자 그대로 찾는다', () => {
    expect(markParts('a %h b', ['%h'])).toEqual([['a ', false], ['%h', true], [' b', false]]);
    expect(markParts('x (y) z', ['(y)'])).toEqual([['x ', false], ['(y)', true], [' z', false]]);
    expect(markParts('abc', [])).toEqual([['abc', false]]);
  });
});

// 2026-12-02 (계획서 2026-12-02-1): 본문은 원래 쓴 글(소제목·예시 포함)에 1.2.0 주제 2개를 끼운 것이다.
// 다시 짧은 글로 바뀌거나 새 주제가 빠지지 않게 지킨다.
describe('원본 본문과 1.2.0 주제', () => {
  const ids = kt.map((x) => x.id);
  const headings = (list: HelpTopic[], id: string) =>
    byId(list, id).blocks.filter((b): b is Extract<HelpBlock, { kind: 'h' }> => b.kind === 'h').map((b) => b.text);

  it('항목은 30개이고, ssh-keys 는 agent 다음·serial-tools 는 serial 다음이다', () => {
    expect(kt).toHaveLength(30);
    expect(ids[ids.indexOf('agent') + 1]).toBe('ssh-keys');
    expect(ids[ids.indexOf('serial') + 1]).toBe('serial-tools');
  });

  it('원본의 소제목이 있다 (명령 모음 > 변수, 매크로 > 단축키)', () => {
    expect(headings(kt, 'snippets')).toContain('변수');
    expect(headings(kt, 'macros')).toContain('단축키');
    expect(headings(et, 'snippets')).toContain('Variables');
    expect(headings(et, 'macros')).toContain('Shortcuts');
  });

  it('1.2.0 주제의 내용 (D162~D164)', () => {
    expect(byId(kt, 'ssh-keys').haystack).toContain('authorized_keys');
    expect(byId(kt, 'serial-tools').haystack).toContain('xmodem');
    expect(byId(et, 'ssh-keys').haystack).toContain('authorized_keys');
    expect(byId(et, 'serial-tools').haystack).toContain('xmodem');
  });

  it('프록시 명령 예시(cloudflared)를 검색하면 미리 보기에 그 낱말이 보인다', () => {
    const hit = searchHelp(kt, 'cloudflared')[0];
    expect(hit.topic.id).toBe('proxy');
    expect(hit.snippet.toLowerCase()).toContain('cloudflared');
  });
});
~~~~~~~~

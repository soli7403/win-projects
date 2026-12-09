# 프런트엔드 ↔ 백엔드 계약 (IPC)

> 작성 방식: 기능 목록을 열람해 **새 이름 체계로 정의**한 계약. 작성일 2026-11-10. 상태: **draft**.
> 이 계약은 프런트(B 단계)와 백엔드(C 단계)를 따로 구현해도 맞물리도록 하는 인터페이스이다. 채널 이름은 이 프로젝트의 것이며 기존 앱과 다르다. 데이터 구조(필드)는 data/*.md 를 따른다.

## 1. 전송 방식 (Wails)

백엔드는 프런트에 다음 4개 메서드를 노출한다(전역 객체로 호출).
| 메서드 | 인자 | 설명 |
|---|---|---|
| `Invoke(channel, argsJson)` | 채널 이름, **JSON 배열 문자열** | 요청-응답. 결과는 JSON 문자열(값이 없으면 빈 문자열 → 프런트는 `undefined`). 오류는 거부(reject)되며 메시지 문자열을 쓴다 |
| `TermInput(sessionId, text)` | | 터미널 입력(UTF-8 문자열). 응답 없음. **한 세션의 입력은 보낸 순서대로 전송에 쓰인다**(호출 처리 순서를 앱 틀이 보장하지 않으므로 프런트가 세션별로 한 번에 한 호출만 보내고, 기다리는 동안 온 입력은 이어 붙여 다음 호출로 보낸다. 2026-11-17) |
| `TermResize(sessionId, cols, rows)` | | 터미널 크기. 응답 없음 |
| `Reply(requestId, valueJson)` | | 백엔드가 낸 질문(`ui.request`)에 대한 답. 응답 없음 |

**프런트에서 부르는 방법(Wails v3 규약, 2026-12-03 D182 — 처음에는 v2 의 `window.go.main.App`·`window.runtime.EventsOn`)**: 위 4개 메서드는 Go 의 `main` 패키지에 있는 구조체 `App` 을 서비스로 등록하며, 프런트는 `@wailsio/runtime` 의 `Call.ByName("main.App.Invoke", …)`(TermInput·TermResize·Reply 도 같은 이름 규칙)로 부른다. 실제 앱 안인지는 Wails 가 창마다 넣는 전역 `window._wails.invoke` 로 안다(없으면 가짜 백엔드). 이벤트 구독은 `Events.On(이름, 콜백)` 이고 구독 해제 함수를 돌려준다. **백엔드는 이벤트 값들을 언제나 배열 하나로 싣고**(`app.Event.Emit(이름, [값…])`), 프런트 어댑터가 그 배열을 펼쳐 콜백 인자로 준다 — 화면 코드는 값이 여러 개인 이벤트를 인자 따로따로 받는다: `session.data` 는 `(세션 id, 텍스트)`, `vault.changed` 는 `(불리언)`, `monitor.sample` 은 `(세션 id, 표본)`, 나머지는 §4 표의 값 하나(객체)를 첫 인자로 받는다. 값이 없는 이벤트(`store.changed`)는 인자 없음. 창은 본창(`main`)·모니터 창(`monitor`, 같은 화면 코드를 `?view=monitor` 로 엶)·통합 로그 창(`mergedlog`, `?view=mergedlog`, 2026-12-04 D188) 셋이고 이벤트는 모든 창에 간다. **예외: `mlog.lines` 는 통합 로그 창에만** 간다(Wails v3 의 창 하나에만 보내는 기능). 통합 로그의 줄은 백엔드가 세션 출력을 읽는 즉시 만든다 — 본창은 줄을 보내지 않는다(D190).

백엔드→프런트는 Wails **이벤트**로 보낸다(§4).

- 알 수 없는 채널: 오류 "구현되지 않은 채널: {채널}". 인자 JSON 해석 실패: "인자 해석 실패({채널}): …". 핸들러 내부에서 패닉이 나면 앱이 멈추지 않고 오류 "내부 오류({채널}): {내용}" 로 바꿔 돌려준다.
- 바이너리 인자는 `{"__b64": "<base64>"}` 객체로 감싼다(스니펫·붙여넣기 버퍼 등).
- 프런트 어댑터는 `Invoke` 거부 시 문자열 또는 오류 메시지를 `Error` 로 바꿔 던진다.

## 2. 요청 채널 (이름 → 인자 → 결과)

### 저장 데이터
| 채널 | 인자 | 결과 |
|---|---|---|
| `store.get` | | 저장 데이터 객체(data/store.md, settings 는 기본값 병합 후) |
| `store.patch` | 객체(최상위 키 → 값) | 없음. 키 단위로 덮어쓰기, 지연 저장 |

### 볼트·계정
| 채널 | 인자 | 결과 |
|---|---|---|
| `vault.status` | | `{initialized, unlocked, osUnlockAvailable, osUnlockEnabled, osUnlockKind?}` |
| `vault.setup` | 비밀번호 | `{recoveryCode}` / 오류 |
| `vault.unlock` | 비밀번호 | true/false |
| `vault.unlockOs` | | true/false |
| `vault.recover` | 복구 코드, 새 비밀번호 | true/false |
| `vault.lock` | | 없음 |
| `vault.changePassword` | 현재, 새 | true/false |
| `vault.setOsUnlock` | 불리언 | 없음 / 오류 |
| `cred.list` | | 계정 메타 배열 |
| `cred.get` | id | 비밀 객체 또는 null / 오류(잠김) |
| `cred.save` | 입력 객체(id?, name, kind, username?, password?, privateKey?, passphrase?; **빠졌거나 null 인 필드는 기존 값 유지, 빈 문자열은 지우기**) | 계정 메타 / 오류 |
| `cred.remove` | id | 없음 |

### 세션
| 채널 | 인자 | 결과 |
|---|---|---|
| `session.open` | `{hostId?, adhoc?, cols?, rows?}` (`adhoc`: host, cwd?, port?, username?, protocol?) | 세션 정보 `{id, hostId|null, title, protocol, target, color?, env?, state, connectedAt?, message?, canSftp, keepSession?, forwards?}`. 서버 id 도 즉석 정보도 없으면 오류 "서버를 찾을 수 없습니다". **연결은 바로 시작하지 않고 약 30ms 뒤** 시작한다(프런트가 터미널을 등록할 시간). **로컬 터미널**: 저장된 로컬 서버는 `hostId` 로 열고(셸·시작 폴더는 서버 설정의 `local` 값), 즉석 로컬은 `adhoc: {host: "", protocol: "local", cwd?: 시작 폴더}` 로 연다 — 즉석 로컬에는 셸 지정이 없고 기본 셸을 쓴다. 즉석 SSH/텔넷은 `{host, port?, username?, protocol?}` |
| `session.close` | id | 없음. SFTP 캐시도 정리 |
| `session.reconnect` | id | 없음 |
| `session.forwards` | id | (2026-11-27, D142) 지금 연결의 포트 포워딩 배열 — 세션 정보의 `forwards` 와 같은 모양이고 `conns` 가 **묻는 순간의** 연결 수, `up`·`down` 이 접속한 뒤 지금까지의 바이트 수(D151, protocols.md §2.5)다. 연결이 없거나 포워딩이 없거나 모르는 id 면 빈 배열(오류 아님). 포트 포워딩 정보 창을 **열 때 한 번**, 그리고 그 창의 [새로고침]을 누를 때 묻는다(주기적으로 묻지 않는다) |
| `session.readOs` | id | (2026-12-02, D178) **지금 창의 셸에** OS 를 읽는 명령을 입력하고 결과를 기다린다(최대 5초, behavior/session.md §5.2). 결과 `{name, detail?, readAt}`(store.md §3 `os` 와 같은 모양). 저장된 서버면 서버 항목 `os` 에 저장하고 `store.changed`, 세션 정보 `remoteOs` 를 바꿔 `session.state`. 못 읽으면 오류(까닭 문구) |
| `session.setHexView` | id, on(bool) | (2026-11-28, D163) 받은 출력을 HEX 로 보일지. 세션 정보 `hexView` 로 알린다 (behavior/serial-tools.md §1) |
| `session.sendHex` | id, text | (D163) 16진 입력을 바이트로 바꿔 인코딩 없이 보낸다. 결과는 보낸 바이트 수. 16진이 아니면 오류 "16진 바이트가 아닙니다 …" (serial-tools.md §2) |
| `session.xmodemSend` | id, {oneK?: bool} | (D164) 파일 고르기 창 → XMODEM 보내기 시작. 고르면 true, 취소면 false. 전송은 뒤에서 하고 진행·결과는 터미널 출력으로 (serial-tools.md §3) |
| `session.xmodemReceive` | id | (D164) 저장 창 → XMODEM 받기 시작. true / 취소 false |
| `session.xmodemCancel` | id | (D164) 진행 중인 XMODEM 전송 취소. 없으면 아무것도 안 함 |
| `key.generate` | {name, type?: ed25519\|rsa, bits?: 3072\|4096, passphrase?} | (2026-11-28, D162) 키를 만들어 보관함에 `key` 계정으로 저장. 결과 `{cred: 계정 메타, publicKey, fingerprint}`. 이름이 비면 오류 (behavior/ssh-keys.md §1) |
| `key.publicKey` | credId | (D162) 키 계정의 `{publicKey, fingerprint}`. 비밀번호 계정이면 오류 |
| `key.matchFile` | credId | (2026-12-02, D169) 키 계정의 키와 **같은 키가 든 파일의 이름**을 `~/.ssh`(키 파일 선택 창이 여는 폴더)에서 찾아 돌려준다. 없으면 `""`. 비교 순서: 내용이 같은 파일(줄바꿈·앞뒤 공백 무시) → 공개 키 지문이 같은 개인 키 파일 → 지문이 같은 `.pub` 의 짝(`.pub` 을 뗀 이름) 파일. 64KB 넘는 파일, `known_hosts`·`authorized_keys`·`config`·`environment` 로 시작하는 이름, 하위 폴더는 보지 않는다. 비밀번호 계정이면 `""`, 보관함이 잠겨 있으면 오류 (ui/host-editor.md §1.2) |
| `key.install` | sessionId, credId | (D162) 그 SSH 세션의 연결로 공개 키를 서버 `authorized_keys` 에 넣는다. 결과 `{status: added\|exists, fingerprint}`. SSH 가 아니면 오류 (ssh-keys.md §3) |
| `session.ack` | id, 처리한 출력 묶음 수(정수) | 없음. 프런트가 `session.data` 묶음을 터미널에 다 쓴 뒤 보낸다(출력 흐름 제어, behavior/session.md §8). 모르는 id·넘치는 수는 무시 |
| `local.shells` | | `[{path, label}]` (첫 항목이 기본) |
| `local.tmuxAvailable` | | 불리언 |
| `serial.list` | | `[{path, label}]` |

### 클립보드·대화상자·앱
| 채널 | 인자 | 결과 |
|---|---|---|
| `clip.writeText` / `clip.readText` | 텍스트 / | 없음 / 텍스트 |
| `clip.info` | | `{type: files\|text\|image\|empty, files?, text?}` — 우선순위: 존재하는 파일 목록 → 텍스트 → 이미지 → 비어 있음 |
| `clip.hasImage` | | 불리언 |
| `dialog.readKeyFile` | | `{path, text}` 또는 null(취소). 대화상자 제목 "개인 키 파일 선택", 시작 폴더 `~/.ssh`, 숨김 파일 표시 |
| `dialog.chooseDir` | | 경로 또는 null |
| `backup.export` / `backup.import` | | 경로 또는 false / true 또는 false (data/sync-backup.md §3) |
| `app.info` | | `{version, platform, dataDir, osLanguage, domainJoined, updateEnabled}` — osLanguage 는 OS 표시 언어를 지원 언어 id 로 맞춘 값(behavior/i18n.md §3, D75), domainJoined 는 회사 도메인 가입 PC 여부(behavior/license.md §4, D78), updateEnabled 는 업데이트 확인을 쓰는 빌드인지(lifecycle.md §6, D80) |
| `license.check` | 키 | `{state, id?,` `org?, seats?, maxMajor?, exp?}` (state = none / valid / invalid / expired / version) — 오프라인 서명 확인(D78) |
| `app.titlebar` | 배경색, 글자색 | 없음(현재 동작 없음, 창은 기본 프레임) |
| `app.openLogs` | | 없음. 로그 폴더(없으면 생성)를 탐색기로 연다 |
| `app.openExternal` | URL | 없음. **`http://` 또는 `https://` 로 시작하는 주소만** 기본 브라우저로 연다, 그 외는 무시 |
| `app.resetWindow` | | 없음 |
| `app.toggleFullScreen` | | 없음. **창 최대화 ↔ 복원 토글**(진짜 전체 화면 아님) |
| `monitor.list` | | (2026-12-03, D183) `{interval, dock, slots: [{slot, sessionId, title, target, state, error?, samples: [{t, cpu, mem, disk?}]}]}` — 모니터 창이 열릴 때. 빈 칸은 빠진다. state = running/waiting/refused/unsupported, 값이 없으면 −1 (behavior/monitor.md) |
| `monitor.add` | 세션 id | (D183) `{slot, already?, full?, title?}` — 빈 첫 칸에 넣고 모니터 창을 띄운다. 그 **서버**를 이미 모니터링 중이면 `{slot, already: true, title}`(새 칸 없음, 창만 앞으로), 6개가 차면 `{slot: -1, full: true}` — 화면이 알림 창을 띄운다. SSH 가 아니면 오류 "SSH 연결만 모니터링할 수 있습니다". 칸 정보에는 `serverKey`(저장된 서버 `host:{id}`, 즉석 접속 `target:{접속 대상 소문자}`)가 실린다 |
| `monitor.remove` | 세션 id | (D183) 없음. 그 칸을 멈추고 비운다 |
| `monitor.window` | `"open"` \| `"close"` \| `"status"` | (D183) `{open, count}` — close 는 모든 모니터링을 멈추고 창을 닫는다(묻는 것은 화면이 먼저) |
| `monitor.export` | 세션 id | (D183) 저장한 경로 또는 null(취소). 그 칸의 표본을 .xlsx 로(behavior/monitor.md §5) |
| `app.heartbeat` | | (D183) 없음. 본창 화면이 2초마다 보내는 "살아 있음" 신호(behavior/monitor.md §4). 통합 로그 창도 같은 신호로 닫는다(D188) |
| `mlog.list` | | (2026-12-04, D188) `{slots: [{sessionId, label, title, target, color?, env?, since}], max: 4, recording, recError?, dock}` — 통합 로그 창이 열릴 때. `recording` 은 파일로 계속 쓰는 경로(아니면 "") (behavior/merged-log.md) |
| `mlog.add` | 세션 id | (D188) `{ok}` 또는 `{full: true}`(4개 참) 또는 `{already: true}`. 넣기 전에 통합 로그 창을 띄운다. 연결되지 않은 세션은 오류 "연결된 뒤 통합 로그에 넣을 수 있습니다" |
| `mlog.remove` | 세션 id | (D188) 없음. 칸을 빼고 `end` 표시 줄 |
| `mlog.ack` | 묶음 번호 | (D188) 없음. 통합 로그 창이 `mlog.lines` 묶음을 처리했다는 알림(처리 안 된 묶음이 100개면 줄을 버리고 센다, D190) |
| `mlog.window` | `"open"` \| `"close"` \| `"status"` | (D188) `{open, count}` — close 는 모든 칸을 빼고(표시 줄 없음) 창을 닫는다. 묻지 않는다 |
| `mlog.focus` | 세션 id | (D188) 세션이 있으면 `true` — 본창을 앞으로 하고 `mlog.focus` 이벤트. 없으면 `false` |
| `mcp.status` | | (2026-12-08, D219, behavior/mcp.md) `{enabled, port, allSessions, listening, error, token, url, command, commands: {claude, gemini, codex}, shared: [세션 id], control, controlled: [세션 id]}` (D226·D227 에서 더한 값: `levels: {세션 id: 수준}`, `envLevels: {환경: 수준}`, `mask`, `maskPatterns: [정규식]`, `maskBad: [읽을 수 없는 패턴]`) — 설정 > AI 연결이 열릴 때. `control` = AI 가 세션을 다루게 허용, `confirm` = 실행 전에 묻기, `controlled` = "AI 제어 허용"을 켠 세션(D220). `error` 는 켜져 있는데 듣지 못한 까닭(없으면 ""), `command` 는 claude CLI 등록 명령(토큰이 아직 없으면 ""), `commands` 는 AI 도구별 등록 내용(D221, behavior/mcp.md §2 — claude·gemini 는 명령 한 줄, codex 는 `config.toml` 에 넣을 세 줄. `commands.claude` = `command`. 토큰이 아직 없으면 `{}`) |
| `mcp.configure` | `{enabled?, port?, allSessions?, control?, envLevels?, mask?, maskPatterns?}` (`confirm` 은 D229 에서 없앰. `envLevels` = `{prod?, stage?, perf?, dev?, device?, none?: 수준}` 준 환경만 바꿈 — 수준이 `type`·`ask`·`query`·`auto` 가 아니면 오류 `제어 수준 값이 잘못됐습니다`, D226. `mask` = 비밀값 가리기, `maskPatterns` = 사용자 정규식 배열(50개 넘으면 오류 `가리기 패턴은 {max}개까지 넣을 수 있습니다`), D227) | (D219) 준 것만 바꾸고 그대로 듣기를 맞춘 뒤 `mcp.status` 와 같은 값. 포트가 1024~65535 밖이면 오류 `포트는 {min}~{max} 사이여야 합니다`. 포트를 쓸 수 없는 것은 오류가 아니다(`listening: false` + `error`). 끝나면 `mcp.state` 이벤트 |
| `mcp.resetToken` | | (D219) 토큰을 새로 만들고 `mcp.status` 와 같은 값. 옛 토큰은 곧바로 거절된다 |
| `mcp.share` | 세션 id, 켬(bool) | (D219) 없음. 그 세션을 AI 에 보이거나 감춘다(저장하지 않는다). 켤 때 세션이 없으면 오류. 감추면 그 세션의 "AI 제어 허용"도 꺼진다(D220). 끝나면 `mcp.state` 이벤트 |
| `mcp.control` | 세션 id, 켬(bool), 수준(선택: `type`·`ask`·`query`·`auto` — 없으면 그 세션 환경의 기본 수준, 이미 켜진 세션에 주면 수준만 바꾼다. D226, behavior/mcp.md §10.4) | (2026-12-08, D220, behavior/mcp.md §6.1) 없음. 그 세션에 "AI 제어 허용"을 켜거나 끈다(저장하지 않는다). 켜면 "AI 에 보이기"도 켜진다. 설정의 다루기 허용이 꺼져 있으면 오류 `설정 > AI 연결에서 "AI 가 세션을 다루게 허용"을 먼저 켜세요`, 세션이 없으면 오류. 끄면 그 세션의 "다시 묻지 않기"도 지운다. 끝나면 `mcp.state` 이벤트 |
| `mcp.seed` | 세션 id, 줄 배열(문자열, 오래된 것부터) | (2026-12-08, D224, behavior/mcp.md §10.2) `true`(채움)·`false`(받지 않음 — 이미 채웠거나, 버퍼가 생긴 지 30초가 지났거나, 이미 읽어 간 줄이 있음). 그 세션의 출력 버퍼 맨 앞에 화면의 지난 출력을 넣는다. 세션이 없거나 AI 연결이 듣는 중이 아니면 오류 |
| `mlog.record` | `"start"` \| `"stop"` | (D188) start: 저장 대화상자 → 그 파일에 받는 모든 줄을 이어 쓰기, 결과는 경로(취소면 ""). stop: "" |
| `mlog.saveBegin` | | (D188) 저장 대화상자 → 파일을 만들고 이어 쓰기 표(`save-N`), 취소면 null |
| `mlog.saveChunk` | 표, 글 | (D188) 없음. 화면이 5000줄씩 만든 글(`YYYY-MM-DD HH:MM:SS.mmm  이름  글` 줄들, 줄 끝 LF)을 이어 쓴다 |
| `mlog.saveEnd` | 표, 취소? | (D188) 저장한 경로. 취소(true)면 파일을 지우고 null |
| `app.notify` | 제목, 본문 | `boolean` — OS 알림(Windows 알림 센터)을 띄웠으면 true, 띄울 수 없는 환경이면 false, 실패하면 오류. 처음 부를 때 한 번 알림 준비를 한다. 출력 트리거가 앱 창에 포커스가 없을 때 쓴다 (behavior/terminal.md §10, 2026-11-27 D145) |

### SFTP·붙여넣기
| 채널 | 인자 | 결과 |
|---|---|---|
| `sftp.home` | 세션 id | 서버 홈 경로 |
| `sftp.list` | id, 경로 | `{path, entries}` (data 구조: name, path, isDir, isLink, size, mtime, mode, perm) |
| `sftp.mkdir` | id, 경로 | 없음 |
| `sftp.rename` | id, 이전, 새 | 없음 |
| `sftp.remove` | id, 경로 배열 | 없음 |
| `sftp.chmod` | id, 경로, 모드(숫자) | 없음 |
| `sftp.upload` | id, 로컬 경로 배열, 원격 폴더 | 올린 원격 경로 배열 |
| `sftp.uploadPick` | id, 원격 폴더 | 로컬 파일 선택 대화상자("업로드할 파일 선택", 여러 개) 후 업로드 → 경로 배열(취소하면 빈 배열) |
| `sftp.cwd` | 세션 id, 프롬프트 폴더(선택) | (2026-12-07, D217) 그 세션 터미널 셸의 현재 폴더 문자열, 알 수 없으면 빈 문자열(오류 아님). 둘째 인자는 로컬 터미널에서 화면이 커서 줄의 프롬프트에서 읽은 폴더 — 실제로 있는 폴더일 때만 쓴다. 파일 패널 항목을 터미널 칸·탭에 놓을 때의 대상 폴더 (behavior/file-panel.md §2.3·§2.6) |
| `sftp.cancelTransfer` | 전송 id | (2026-12-02, D176) 없음. 전송 목록의 전송 하나를 취소한다(protocols.md §3 "전송 취소"). 끝났거나 모르는 id 면 아무 일도 없다 |
| `sftp.download` | id, 원격 경로 배열, 로컬 폴더(선택) | 저장한 폴더 경로. 폴더를 안 주면 폴더 선택 대화상자("저장할 폴더 선택", 시작 폴더 다운로드, 새 폴더 만들기 허용) — 취소하면 false |
| `sftp.preview` | id, 경로 | `{kind: image\|text, data}` 또는 null |
| `sftp.edit` | id, 경로 | 임시로 받은 로컬 경로 |
| `sftp.uploadForPrompt` | id, 원본(`{kind: clipboardImage}` / `{kind: files, paths}` / `{kind: buffer, name, data}`) | 올린 원격 경로 배열 |
| `local.saveForPrompt` | 원본 | 로컬 경로 배열 |

### 편집·비교 (2026-12-09, D232·D233)

동작은 behavior/editor.md · behavior/compare.md. **파일 참조**는 `{sessionId, path}`(둘 다 비면 안 된다), **한쪽 정보**는 `{sessionId, path, name, title, local, env?}`(`title` 세션 제목, `local` 이 PC 의 파일인지, `env` 세션 환경 — 운영이면 `prod`).
**글 파일**은 `{text, encoding, eol, bad, mixedEol, sum, mtime, size, readOnly}` — `text` 는 줄 끝을 `\n` 으로 맞춘 글, `encoding` 은 읽은 인코딩(behavior/editor.md §3 의 값), `eol` 은 `lf`·`crlf`(많은 쪽), `bad` 는 읽을 수 없는 글자가 있었는지, `mixedEol` 은 줄 끝이 섞여 있었는지, `sum` 은 읽은 바이트의 SHA-256(16진 소문자 64자), `mtime` 은 수정 시각(밀리초), `size` 는 바이트, `readOnly` 는 소유자 쓰기 권한이 없는지.

| 채널 | 인자 | 결과 |
|---|---|---|
| `editor.open` | 파일 참조 | 없음. 그 파일을 편집 창의 대기 목록에 넣고 창을 띄운(있으면 앞으로) 뒤 이벤트 `editor.request`. 폴더·10MB 초과·이진 파일·없는 파일·파일 패널을 못 쓰는 세션이면 오류(창을 띄우지 않는다) |
| `editor.take` | | 한쪽 정보 배열 — 대기 목록을 가져가고 비운다(없으면 빈 배열). 편집 창 화면이 뜰 때와 `editor.request` 를 받을 때 부른다 |
| `editor.dirty` | 수(정수) | 없음. 편집 창이 저장하지 않은 파일 수를 알린다(창·앱을 닫을 때 묻는 데 쓴다) |
| `edit.encodings` | | `{encodings: [인코딩 값…], limit}` — 파일 인코딩 목록(보이는 순서)과 글 파일 한도(바이트) |
| `edit.open` | 파일 참조, 인코딩(빈 문자열이면 자동 판정) | `{side: 한쪽 정보, file: 글 파일}`. 폴더·한도 초과·이진이면 오류 |
| `edit.save` | 파일 참조, `{text, encoding, eol, check?, mtime?, size?, sum?, newOnly?}` | `{ok, conflict?, line?, char?, mtime?, size?, sum?, path?}`. `check` 가 참이면 지금 파일이 연 때와 같을 때만 쓴다 — `sum` 이 있으면 크기와 내용 해시로(크기가 `size` 와 다르거나 지금 내용의 SHA-256 이 `sum` 과 다르면 바뀐 것), 없으면 수정 시각·크기(`mtime`·`size`)로 본다. 다르거나 파일이 없으면 `conflict: "changed"`. 경로는 전체 경로여야 하고 `~`·`~/…` 는 홈으로 푼다(그 밖의 상대 경로는 오류). 모르는 인코딩·줄 끝 값은 오류. 성공하면 `sum`(쓴 내용의 SHA-256)과 `path`(쓴 실제 경로)도 준다. `newOnly` 가 참이면 그 경로에 이미 있을 때 `conflict: "exists"`. 그 인코딩으로 쓸 수 없는 글자가 있으면 `conflict: "encoding"` 과 `line`(1부터)·`char`. conflict 일 때는 쓰지 않고 `ok` 는 거짓(오류가 아니다). 성공하면 새 `mtime`·`size`. 그 밖의 실패는 오류 |
| `edit.saveLocal` | `{text, encoding, eol, name}` | `{ok, conflict?, line?, char?, path?}`. 편집 창 위에 OS 저장 대화상자(제목 "이 PC에 사본 저장", 이름은 `name` 의 폴더를 뗀 것)를 열어 고른 곳에 쓴다 → `path`. 취소면 `conflict: "canceled"`, 쓸 수 없는 글자면 대화상자 없이 `conflict: "encoding"` |
| `compare.probe` | 파일 참조 A, 파일 참조 B | `{a, b, limit}` — 쪽마다 `{size, isDir, binary, tooLarge}`. 방식을 묻기 전에 text 로 비교할 수 있는지 알아본다 |
| `compare.open` | `{a: 파일 참조, b: 파일 참조, mode: "text"\|"binary", isDir}` | 없음. 비교 창의 대기 목록에 넣고 창을 띄운 뒤 이벤트 `compare.request`. 방식이 틀리거나 세션을 쓸 수 없으면 오류 |
| `compare.take` | | `[{a: 한쪽 정보, b: 한쪽 정보, mode, isDir}, …]` — 대기 목록을 가져가고 비운다. 화면은 마지막 것을 보인다 |
| `compare.text` | 파일 참조 A, B, 인코딩 A, 인코딩 B(빈 문자열이면 자동) | `{a: 글 파일, b: 글 파일, limit}` 또는 **거절** `{refused: "tooLarge"\|"binary", side: "a"\|"b", limit}`(오류가 아니다 — 화면이 binary 로 안내한다). 줄 비교는 화면이 한다 |
| `compare.binary` | 파일 참조 A, B, checksum 강제(bool), 작업 id | `{sizeA, sizeB, head, tail, sumDone, sumA, sumB, verdict}`. `head`·`tail` 은 `{same, firstDiff, offA, offB, a, b}` — `a`·`b` 는 그 구간의 바이트(base64), `offA`·`offB` 는 구간이 시작하는 자리, `firstDiff` 는 구간 안에서 처음 다른 자리(같으면 -1). `sumDone` 이 거짓이면 checksum 을 건너뛴 것(크기·앞·뒤에서 이미 다르고 강제가 아님). `verdict` 는 `same`·`diff` |
| `compare.tree` | 파일 참조 A, B, 방식(`text`·`binary` — 그 밖은 오류), 작업 id | `{entries, truncated, same, diff, onlyA, onlyB, unread}`. `entries` 는 `{path, isDir, status, sizeA, sizeB, by?}` 를 상대 경로(`/` 구분)의 **조각 단위 순서**(behavior/compare.md §5)로 — `status` 는 `same`·`diff`·`onlyA`·`onlyB`·`type`·`skip`·`unread`(읽지 못함), `by` 는 파일 짝을 판정한 방식. `isDir` 은 어느 한쪽이라도 (링크가 아닌) 폴더면 참(`type` 항목 포함). `unread` 는 읽지 못한 항목 수. 수는 파일과 **한쪽에만 있는 폴더**를 센다(양쪽에 있는 폴더는 세지 않는다. `type` 은 `diff` 에, `skip` 은 어디에도 세지 않는다) |
| `compare.cancel` | 작업 id | 없음. 돌고 있는 `compare.binary`·`compare.tree` 를 멈춘다 — 그 호출은 오류 "비교를 취소했습니다"로 끝난다. 아직 시작하지 않은 id 면 기억해 두었다가(최근 32개) 그 id 의 작업이 시작되자마자 멈춘다(취소가 시작 요청보다 먼저 닿는 경우) |

**잠금**: 보관함이 잠겨 있으면(만들어져 있고 열리지 않음) `editor.open` · `edit.open` · `edit.save` · `edit.saveLocal` · `compare.probe` · `compare.open` · `compare.text` · `compare.binary` · `compare.tree` 는 오류 "보관함이 잠겨 있습니다"로 끝난다(파일을 읽거나 쓰지 않는다). `editor.take` · `editor.dirty` · `edit.encodings` · `compare.take` · `compare.cancel` 은 잠겨도 된다. `editor.dirty` 의 수는 0~1000 으로 맞춘다.

### 가져오기 후보 객체 (import.scan / import.scanAws 결과, import.apply 입력)
후보 하나는 다음 JSON 객체다. **서버 정보는 평평하게 펼치지 않고 `host` 객체 안에 둔다.**
```
{ "source": "putty" | "securecrt" | "xshell" | "ssh-config" | "aws",
  "name": 문자열,
  "host": { "alias", "protocol", "host", "port", "username"?, "authType", "keepaliveSec"?, "encoding"?, "termType"?,
            "forwards"?, "serial"?, "startupCommand"?, "notes"? },   // data/store.md 서버 필드의 부분 집합
  "keyFile"?: 문자열(키 파일 경로),
  "jumpVia"?: 문자열(점프 호스트 주소),
  "jumpChain"?: 문자열 배열(경유 서버가 여러 단계일 때 바깥부터의 주소, 마지막이 jumpVia — D153),
  "note"?: 문자열,
  "folderPath"?: 문자열 배열(넣을 폴더 아래 하위 폴더, SecureCRT·Xshell) }
```
- 화면은 이 구조를 그대로 읽는다: 종류 열 = `host.protocol`(없으면 `ssh`), 주소 열 = `host.username`·`host.host`·`host.port`(시리얼은 `host.serial.path`·`host.serial.baudRate`), 이름 열 = `name`, 출처 = `source`, 중복 판정 = `host.host`·`host.port`·`host.username` 이 기존 서버와 같은지.
- `import.apply` 에는 사용자가 고른 **후보 객체를 변경 없이 그대로** 보내고, 두 번째 인자로 폴더 이름을 보낸다.
- 일반 원칙: 화면(프런트)은 이 문서와 data/*.md 의 JSON 구조를 **그대로** 쓴다. 필드를 평평하게 바꾸거나 이름을 바꾸는 중간 변환을 임의로 만들지 않는다. 구조가 불분명하면 추측하지 말고 QUESTIONS.md 에 올린다.

### 가져오기·동기화·업데이트
| 채널 | 인자 | 결과 |
|---|---|---|
| `import.scan` | | 후보 배열(PuTTY 레지스트리 + 기본 위치 SecureCRT + 기본 위치 Xshell + ssh config) — **후보 JSON 구조는 위 "가져오기 후보 객체"** |
| `import.scanSecureCrt` | 폴더 경로(선택) | 후보 배열(SecureCRT, import.md §1.5). 경로를 안 주면 폴더 선택 대화상자("SecureCRT 설정 폴더 선택", 시작 폴더는 기본 설정 폴더, 새 폴더 만들기 없음) — 취소하면 null |
| `import.scanXshell` | 경로(선택): 내보내기 파일(`.xts`), 세션 파일(`.xsh`) 또는 세션 폴더 | 후보 배열(Xshell, import.md §1.6) / 오류(메시지). 경로를 안 주면 파일 선택 대화상자("Xshell 내보내기 파일(.xts) 선택", 종류 `*.xts;*.xsh` 와 모든 파일, 시작 폴더는 홈) — 취소하면 null (2026-11-25, D128 · `.xsh` D129) |
| `import.scanAws` | 프로필(선택) | 후보 배열 / 오류(메시지) |
| `import.apply` | 후보 배열, 폴더 이름 | `{hosts, keys, skipped}` |
| `sync.run` | 모드(`""` / `pull-vault` / `overwrite`) | 상태 `{state, message?, lastSync?, changed?}` |
| `sync.status` | | `{configured, gitAvailable, last}` — **`last` 는 항상 객체**이며 동기화한 적이 없으면 `{"state":""}`(나머지 필드 생략). null 이 아니다 |
| `update.check` | | `{status: newer\|latest\|error\|unconfigured, version?, url?}` (수동 확인 — 새 버전이면 안내 이벤트에 "알림 필요" 표시) |
| `update.status` | | 마지막으로 발견한 새 버전 `{status, version, url, store?}` 또는 null |
| `update.install` | | `{started}` — Microsoft Store 설치본이면 Windows 의 업데이트 확인 창을 띄우고 곧바로 `started: true`(결과는 `toast` 이벤트). 그 밖의 실행은 아무 일도 하지 않고 `started: false` (lifecycle.md §6.1, D115) |

## 3. 인증·확인 요청 (백엔드가 묻는 방식)
백엔드가 `ui.request` 이벤트로 질문을 보내고 프런트가 `Reply(requestId, 값JSON)` 로 답한다. **요청 객체의 id 필드 이름은 `requestId`** 이며 `kind` 와 아래 표의 필드를 함께 가진다. **응답이 `null` 이거나 10분 안에 없으면 "취소"** 로 본다. 종류와 응답 값:
| kind | 요청 필드 | 응답 |
|---|---|---|
| `hostkey` | sessionTitle, hostPort, keyType, fingerprint, changed, oldFingerprint? | 불리언(신뢰) |
| `password` | sessionTitle, prompt, username, allowSave, failed?, reason?(SSH 키 로그인이 안 돼 비밀번호로 넘어온 까닭, 2026-12-02 D177 — protocols.md §2.2) | `{password, save}` |
| `keyboard` | sessionTitle, name, instructions, prompts[`{prompt, echo}`] | 문자열 배열 |
| `passphrase` | sessionTitle | 문자열 |
| `username` | sessionTitle | 문자열 |
| `resume` | (2026-12-02, D176) sessionTitle, name(파일 이름), srcSize(보내는 쪽 = 원본 크기, 바이트), dstSize(받는 쪽 임시 파일의 지금 크기), multi(같은 묶음에 파일이 더 있을 수 있는지) | `{choice: "resume"\|"fresh", all: 불리언}` — 이어서 전송 / 지우고 새로 전송. `all` 은 남은 파일에도 같게 적용 |
| `verify` | (D176) resume 과 같은 필드(dstSize 는 다 받은 크기) | `{choice: "verify"\|"skip", all}` — 다시 읽어 checksum 확인 / 확인하지 않고 완료 |
`resume`·`verify` 의 "취소"(null·10분)는 "답 없음"이다 — 그 파일을 멈추고 임시 파일을 남긴다(protocols.md §3 "이어 보내기").
화면은 ui/dialogs.md §4.

## 4. 이벤트 (백엔드 → 프런트)
| 이벤트 | 값 | 시점 |
|---|---|---|
| `session.data` | 세션 id, 텍스트 | 세션 출력. **약 12ms 단위로 묶어서** 보낸다(묶음 하나는 256KB 이하). 프런트는 묶음을 터미널에 쓴 뒤(또는 쓸 터미널이 없어 버린 뒤) `session.ack` 로 처리 개수를 알린다(behavior/session.md §8) |
| `session.state` | 세션 정보. **`state` 값은 정확히 `connecting` · `connected` · `reconnecting` · `closed`(끊김) · `error`(실패)** — behavior/session.md §1 | 상태 변경(접속 중·연결됨·재접속·끊김·오류) |
| `session.traffic` | (2026-11-27, D160) `{세션 id: {in, out}}` — 값이 바뀐 세션만. `in` 은 세션을 연 뒤 연결에서 받은 바이트, `out` 은 보낸 바이트(정수, 누적, 재접속해도 이어서) | **1초마다**, 바뀐 세션이 있을 때만(behavior/session.md §8) |
| `ui.request` | 요청 객체 | §3 |
| `transfer.update` | 전송 정보 `{id, sessionId, name, direction, bytes, total, state, phase?, error?, remotePath, localPath?}` — `phase` 는 이어 보낸 파일을 확인하는 동안만 `verify`(D176) | 전송 진행(최소 150ms 간격) |
| `vault.changed` | 불리언(열림 여부) | 볼트 열림/잠김 |
| `store.changed` | | 백엔드가 저장 데이터를 바꿨을 때(가져오기·동기화·비밀번호 저장 등) — 프런트가 다시 읽는다 |
| `toast` | `{kind: ok\|error\|info, text}` | 백엔드가 띄우는 알림 |
| `sync.status` | 동기화 상태 — **`sync.run` 의 결과와 같은 형태** `{state, message?, lastSync?, changed?}` | 동기화 종료마다 |
| `monitor.state` | 칸 목록(표본 없이, `monitor.list` 의 slots 모양) (D183) | 칸을 넣고 빼거나 상태가 바뀔 때 |
| `monitor.sample` | 세션 id, `{t, cpu, mem, disk?}` (D183 · `disk` = `{mounts: [{mount, pct, sizeKb, freeKb}]}` 사용률 높은 순, df 를 읽은 표본(약 1분마다)에만 D186) | 칸마다 표본 하나를 받을 때(주기마다) |
| `monitor.window` | `{open}` (D183) | 모니터 창이 열리고 닫힐 때(본창 위쪽 아이콘의 켜진 모양) |
| `monitor.dock` | `{side}` — `left`·`right`·`top`·`bottom`, 떠 있으면 빈 문자열 (D184) | 모니터 창이 본창에 붙거나 떨어질 때(칸 배치, ui/monitor.md §3). `monitor.list` 의 `dock` 도 같은 값 |
| `mlog.state` | `mlog.list` 의 모양에서 `dock` 뺀 것 (2026-12-04, D188) | 칸을 넣고 뺄 때, 파일로 계속 쓰기를 시작·멈추거나 오류로 멈출 때 |
| `mlog.window` | `{open}` (D188) | 통합 로그 창이 열리고 닫힐 때(본창 위쪽 아이콘의 켜진 모양) |
| `mlog.dock` | `{side}` (D189) | 통합 로그 창이 본창에 붙거나 떨어질 때 |
| `mlog.lines` | `{seq, lines: [[세션 id, 시각, 글, 종류, 이름], …]}` (D188) — 종류가 있으면 표시 줄(start·end·closed·down·up·alt·skip, 글은 화면 언어 문구) | **통합 로그 창에만**. 백엔드가 세션 출력을 읽어 만든 줄을 큐에 모아 20ms 안에(D190 — 처음 판 D188 은 본창이 150ms 마다 보낸 `mlog.push` 를 받을 때마다. `mlog.push` 는 없앴다). 처리 알림이 밀리면 버리고 다음 묶음 앞에 skip |
| `mlog.focus` | `{sessionId}` (D188) | 통합 로그 창에서 줄을 두 번 누를 때 — 본창이 그 세션의 탭·칸을 고른다 |
| `mcp.state` | `{enabled, listening, allSessions, shared: [세션 id], control, controlled: [세션 id], levels: {세션 id: 수준}}` (D219, `control`·`controlled` 는 D220, `levels` 는 D226) | AI 연결의 설정이나 세션별 허용이 바뀔 때(세션을 닫아 허용이 지워질 때 포함). **토큰은 싣지 않는다** |
| `editor.request` | (2026-12-09, D232) 없음 | 편집 창의 대기 목록에 파일이 들어왔을 때 — 편집 창이 `editor.take` 로 가져간다 |
| `editor.window` · `compare.window` | (D235) `{open}` | 편집 창·비교 창이 열리고 닫힐 때(보조 창 공통 — 지금 듣는 화면은 없다) |
| `compare.request` | (D233) 없음 | 비교 창의 대기 목록에 비교가 들어왔을 때 — 비교 창이 `compare.take` 로 가져간다 |
| `compare.progress` | (D233) `{id, phase, done, total}` — `id` 는 작업 id, `phase` 는 `sumA`·`sumB`(checksum, 바이트) · `scan`(폴더 훑기, done = 항목 수) · `files`(파일 짝, 개수) | 비교가 도는 동안(최소 100ms 간격, 끝 값은 언제나) |
| `update.available` | `{version, url, announce, store?}` | 새 버전 발견(announce 는 처음 발견했거나 수동 확인일 때 true. store 는 Microsoft Store 에서 찾았을 때만 true 로 붙는다) |

### AI 연결의 질문 (2026-12-08, D220)

백엔드가 `ui.request` 로 묻고 화면이 `Reply` 로 답하는 질문에 세 가지가 더해졌다(behavior/mcp.md §7). 셋 다 **시한이 있어**, 시한이 지나거나 AI 도구가 요청을 거두면 백엔드가 이벤트 **`ui.requestGone` `{requestId}`** 를 보내고 화면은 그 질문을 답하지 않고 닫는다.

| kind | 필드 | 답 | 시한 |
|---|---|---|---|
| `mcpApprove` | `action`(`type`·`run`·`list`·`read`·`upload`·`download`·`open`·`close`, D223·D228 에서 `interrupt`·`transfer` 추가), `exitMark`(실행 요청에 종료 코드 표식이 붙는다, D225), `sessionTitle`, `target`, `env`, `detail`(보낼 글·경로), `danger`, `toProgram`, `canRemember`, `rememberWord`("다시 묻지 않기"로 기억할 명령의 첫 낱말) | `{ok: bool, remember: bool}`. 닫기·거절은 `{ok:false}`. `remember` 는 `canRemember` 일 때만 뜻이 있다 | 120초 |
| `mcpOpen` | `hostId` | `{sessionId}` 또는 `{error}`. 화면은 창을 띄우지 않고 그 서버를 새 탭으로 열어 답한다(승인은 백엔드가 `mcpApprove` 로 먼저 받았다). 백엔드는 답의 세션이 그 서버의 것일 때만 허용을 붙인다 | 20초 |
| `mcpClose` | `sessionId` | `true`(닫음) 또는 `false`. 화면은 그 세션의 칸을 묻지 않고 닫는다 | 20초 |

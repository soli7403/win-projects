# 2026-12-02-2 SSH 키·계정 묶음 — 키 파일 이름 보이기, 공유 키 계정, 물은 비밀번호가 키·공통 계정을 덮어쓰던 문제, 접속 안내 잘림

> 작성: 2026-12-02 · 결정 **D168 · D169 · D170 · D172 · D173** · 알려진 지뢰 **KI-014 등록(active)**, **KI-015 등록·해결** · 적용 대상: git 저장소 1.2.0 에 **[2026-12-02-1-help-original-restore.md](./2026-12-02-1-help-original-restore.md)(D167)를 먼저 적용한 상태**
> 처음에 -2~-6 다섯 계획서로 나눠 썼다가(사용자 요청으로) 하나로 합쳤다. 다섯 개를 따로 적용할 필요는 없다 — 이 계획서 하나가 그 전부다.
> 이 계획서 하나로 적용할 수 있다. 바뀌는 40개 파일(`cli-manager-cr/` 아래 수정 31 + 새 파일 8, 저장소 최상위 `CLAUDE.md` 1)의 패치가 끝의 **부록**에 있고, 꺼내서 `git apply` 하는 명령이 §C 에 있다. 파일마다 바뀌는 내용은 §D 에 모두 보인다.
> **D172 는 이미 배포된 1.2.0 에도 있는 버그**(키·공통 계정이 비밀번호 계정으로 바뀜)를 고치고, 사용자의 보관함 데이터를 고친다(되돌리기). §B.4 를 먼저 읽는다.

---

## A. 흐름 — 무엇을 왜 고쳤나 (2026-12-02 하루, 사용자 보고 순서)

| 순서 | 사용자 보고 | 원인 | 결정 |
|---|---|---|---|
| 1 | 서버 수정 > 로그인(키 파일)에서 "키 파일을 이미 선택했는데 확인할 방법이 없다. 해당 키 파일을 보여줘." 이어서 "저장 위치가 아니라 키 파일 선택을 누르면 나오는 항목 중에 하나가 표시되면 된다." | 키는 볼트에 **내용만** 저장되고 파일 이름은 어디에도 없다. 화면은 계정만 있으면 고정 문구 "저장된 키 사용 중"(비밀번호 계정이어도) | **D168** 서버 항목 `keyFile`(파일 이름만) |
| 2 | 그 빌드로 DC1_MSP01(215) 를 열었더니 "동일한데?", "이 변경 전에 저장한 것이다" | D168 전에 저장한 서버는 `keyFile` 이 없다 | **D169** `key.matchFile` — `~/.ssh` 에서 같은 키가 든 파일을 찾아 이름 |
| 3 | "저장된 계정 사용"으로 키 계정을 고르고 [저장하고 연결] → 다시 열면 "그대로" | D168 규칙상 공유 계정이면 `keyFile` 을 비웠고 화면에도 이름이 없었다 | **D170** 계정의 파일 이름 = 그 계정을 쓰는 서버들의 `keyFile`, 모르면 안내 |
| 3' | (조사 중) 1.2.0 스토어판과 새 빌드를 함께 띄운 동안 새 빌드의 저장이 사라짐 | 두 앱이 같은 `store.json` 을 각자 메모리의 전체 목록으로 덮어씀, 단일 실행 잠금 없음 | **KI-014** 등록(고치지 않음, 사용자 선택 대기) |
| 4 | "[SSH 키 만들기]로 만든 키 A 를 저장된 계정 사용으로 골라 접속 → 비밀번호를 묻고 입력하면 A 가 안 보인다", "공통 비밀번호를 쓰려고 만든 것인데 없어지면 안 되지 않나?" | 접속 때 물은 비밀번호 저장(`saveCredentialForHost`)이 **연결된 계정의 id 로 kind=password·이름=별칭**을 써서 키·공통 계정을 그 서버의 비밀번호 계정으로 바꿈(1.2.0 에도 있는 버그) | **D172** 키·공통 계정은 덮어쓰지 않음 + 바뀐 키 계정 되돌리기, **KI-015**(resolved) |
| 5 | D172 안내 "이 서버는 SSH 키 계정 … 다음부" 가 앞뒤로 잘려 보임 | 접속 중 안내가 줄바꿈 없이 나가고, 접속이 끝나면 앱이 "지금 줄 지우기"(`\r\x1b[2K`)를 써 꺾인 둘째 줄이 지워짐. 비밀번호 안내는 셸을 연 뒤라 서버 출력과 섞임 | **D173** 접속 중 안내를 `● …` + CRLF 로, 비밀번호 저장은 셸 열기 전에 |

(D171 은 제안만 하고 쓰지 않았다 — 번호가 비어 있다.)

원본 PC 데이터로 확인한 것: `vault.json`·`store.json`(%APPDATA%\DariTerm\data) — MSP01 의 키 계정은 09:30 에 만들어졌고 그 파일은 `~/.ssh` 밖, 10:53 에 MSP01 키 계정·10:55 에 키 A 가 비밀번호 계정으로 바뀜, 스토어판 1.2.0(11-30 실행)이 같은 데이터 폴더를 씀.

## B. 정한 것

### B.1 D168 — 서버 항목 `keyFile` (파일 이름만)
- 저장 위치: **서버 항목**(store.json `hosts[]`)의 선택 필드 `keyFile`. 볼트 항목은 원래 앱과 같은 파일을 여는 호환 형식(data/vault.md)이라 필드를 늘리지 않는다. 경로는 저장·표시하지 않는다(사용자 지시).
- 저장 규칙(`lib/hostSave.ts` `keyFileAfterSave`): SSH·텔넷 + 인증 `key` 일 때만. 이 서버 전용 계정: 새 키를 저장했으면 [키 파일 선택]으로 고른 파일 이름(고른 뒤 키 내용을 고쳤거나 붙여 넣었으면 없음), 새 키 없이 같은 계정이면 원래 값. 공유 계정은 B.3. 그 밖 인증은 없음.
- 화면 상태 글(`KeyFileStatus`, 위에서부터 먼저 맞는 하나): 고른 직후 `{이름} (저장하면 적용)`(열쇠 아이콘) / 붙여 넣은 키 `붙여 넣은 키 (저장하면 적용)` / 저장된 키 + 이름 `저장된 키 파일: {이름}`(열쇠 아이콘) / 저장된 키만 `저장된 키 사용 중` / `선택된 키 없음`. "저장된 키"는 연결된 계정이 key 종류일 때(목록을 못 읽었으면 저장된 authType 이 key 인지) — 비밀번호 계정을 "저장된 키"로 보이던 문제도 고침.
- 가져오기(ssh config·PuTTY·SecureCRT·AWS)도 키를 볼트에 넣으면 `keyFile` = 그 파일 이름(`\`·`/` 모두 나눔표).

### B.2 D169 — `key.matchFile(credId)` (`~/.ssh` 에서 같은 키 파일 찾기)
- 볼트 키 계정의 키와 같은 키가 든 파일의 **이름**을 `~/.ssh`(키 파일 선택 창이 여는 폴더)에서 찾는다. 없으면 `""`, 비밀번호 계정 `""`, 볼트 잠김 오류.
- 순서: ① 내용 같음(CRLF/LF·앞뒤 공백 무시) ② 공개 키 지문 같은 개인 키 파일(볼트의 키 암호로 먼저, 안 되면 암호 없이) ③ 지문 같은 `.pub` 의 짝 파일. 하위 폴더·64KB 넘는 파일·빈 파일·`known_hosts`/`authorized_keys`/`config`/`environment` 로 시작하는 이름은 보지 않는다. 비교는 이 PC 안에서만.
- 화면은 이름을 모르는 키 계정이면(그리고 볼트가 열려 있으면) 한 번 묻는다. 결과는 계정 id 와 함께 둔다(공유 모드에서 계정을 바꾸면 다시 묻는다).

### B.3 D170 — "저장된 계정 사용"(공유 키 계정)
- 계정의 파일 이름 = **그 계정을 쓰는 서버 중 `keyFile` 이 있는 첫 서버의 값**(`credKeyFile`), 없으면 B.2.
- 공유 모드에서 키 계정을 고르면 드롭다운 아래 `저장된 키 파일: {이름}`, 저장하면 이 서버 `keyFile` 로. 모르면 안내 `host.keySharedUnknown`.
- 이 서버 전용 모드도 같은 순서(이 서버 → 같은 계정의 다른 서버 → B.2). 모르면 "저장된 키 사용 중" 아래 안내 `host.keyOwnUnknown`.
- 계정별 이름을 볼트나 store.json 새 최상위 키에 두지 않은 까닭: 볼트는 호환 형식, 새 최상위 키는 동기화·백업 범위를 따로 정해야 함. 서버 `keyFile` 은 이미 동기화된다.

### B.4 D172 — 물은 비밀번호 저장이 키·공통 계정을 덮어쓰지 않게 + 되돌리기 (사용자 선택: "막기 + 되돌리기")

| 서버에 연결된 계정 | 동작 (`saveAskedPassword`) | 터미널 안내 |
|---|---|---|
| **키 계정** | 저장하지 않음(볼트·서버 설정 그대로) | `be.ssh.pwNotSavedKey` — 공개 키 등록 안내 |
| **다른 서버도 쓰는 비밀번호 계정**(서버·경유 서버·프록시 계정 중 하나라도) | 그 계정 그대로, 새 계정(이름 = 별칭, 겹치면 `be.ssh.pwOwnName`)을 이 서버에만 연결 | `be.ssh.pwSavedOwn` |
| 이 서버만 쓰는 비밀번호 계정 | 갱신(전과 같음) | `be.ssh.pwSaved` |
| 없음 / 볼트에 없음 | 새 계정 | `be.ssh.pwSaved` |

저장했으면 서버 계정 연결 갱신, 사용자 이름이 비어 있으면 채움, 인증 `ask`·빈 값·`key` 면 `password`. 서버 목록을 못 읽으면 공유로 본다.

**되돌리기**(`repairKeyCreds`, 볼트가 열릴 때마다 — 잠금 해제 대기 세션을 다시 잇기 전): 종류 `password` + 비밀 객체에 개인 키 + **인증 `key` 인 서버가 씀** → 종류 `key`(이름·비밀 그대로). 셋째 조건은 서버를 키 → 비밀번호로 바꾸며 같은 계정을 다시 쓴 경우(개인 키가 남음)를 건드리지 않기 위해서. 되돌렸으면 토스트 `be.cred.keyRepaired`. 원래 이름은 남아 있지 않다(사용자가 [이름]으로 바꾼다).

### B.5 D173 — 접속 중 안내 모양·시점
- `session.DialNotice`: 줄바꿈으로 끝나지 않는 접속 중 안내(경유 서버·프록시·프록시 명령·에이전트 전달·비밀번호 저장)는 `● ` + 정보 색 + CRLF 로 감싼다. 이미 꾸민 여러 줄 글(포트 포워딩, D136)은 그대로. Dialer 에 넘기는 `notify` 가 이 함수를 거친다.
- `afterSshLogin`(비밀번호 저장·접속 시각)을 인증 직후, **셸을 열기 전**으로 옮겼다.

### B.6 KI-014 (등록만, 고치지 않음)
같은 데이터 폴더로 DariTerm 을 두 개 띄우면(예: 스토어판 + 설치판/개발 빌드) 나중에 쓴 쪽이 store.json 을 통째로 덮어 다른 쪽 저장을 지운다. 대처: 하나만 띄운다. 고치려면 단일 실행 잠금 + 쓰기 전 외부 변경 확인(사용자 결정 대기).

### B.7 화면·안내 문구 (10개 언어)

**ko**

- `host.keySavedName`: 저장된 키 파일: {name}
- `host.keyPicked`: {name} (저장하면 적용)
- `host.keyPasted`: 붙여 넣은 키 (저장하면 적용)
- `host.keyOwnUnknown`: 파일 이름이 기록되지 않은 키입니다. [키 파일 선택]으로 같은 파일을 고르고 저장하면 다음부터 이름이 보입니다.
- `host.keySharedUnknown`: 이 계정의 키 파일 이름이 기록되지 않았습니다. "이 서버에만 저장"에서 [키 파일 선택]으로 같은 파일을 고르고 저장하면 기록됩니다.
- `be.ssh.pwNotSavedKey`: 이 서버는 SSH 키 계정 "{name}"을(를) 씁니다. 공통 계정을 지키려고 비밀번호는 저장하지 않았습니다 — 우클릭 > 공개 키를 이 서버에 등록… 으로 키를 등록하면 다음부터 묻지 않습니다
- `be.ssh.pwSavedOwn`: 공통 계정 "{name}"은(는) 그대로 두고, 이 서버 전용 비밀번호를 암호화해 저장했습니다
- `be.ssh.pwOwnName`: {alias} 비밀번호
- `be.cred.keyRepaired`: 비밀번호 계정으로 잘못 바뀐 SSH 키 계정 {count}개를 되돌렸습니다: {names}. 설정 > 보안에서 [이름]으로 이름을 바꿀 수 있습니다

**en**

- `host.keySavedName`: Saved key file: {name}
- `host.keyPicked`: {name} (applied when you save)
- `host.keyPasted`: Pasted key (applied when you save)
- `host.keyOwnUnknown`: The file name of this key was not recorded. Pick the same file with [Choose key file] and save to show it from now on.
- `host.keySharedUnknown`: The key file name of this account was not recorded. Pick the same file with [Choose key file] under "Save for this server only" and save to record it.
- `be.ssh.pwNotSavedKey`: This server uses the SSH key account "{name}". The password was not saved, to keep the shared account — use right-click > Add public key to this server… so it will not ask next time
- `be.ssh.pwSavedOwn`: Kept the shared account "{name}" and saved an encrypted password for this server only
- `be.ssh.pwOwnName`: {alias} password
- `be.cred.keyRepaired`: Restored {count} SSH key account(s) that had been changed into password accounts: {names}. You can rename them with [Rename] in Settings > Security

**ja**

- `host.keySavedName`: 保存済みのキーファイル: {name}
- `host.keyPicked`: {name} (保存すると適用)
- `host.keyPasted`: 貼り付けたキー (保存すると適用)
- `host.keyOwnUnknown`: ファイル名が記録されていないキーです。[キーファイルを選択] で同じファイルを選んで保存すると、次から名前が表示されます。
- `host.keySharedUnknown`: このアカウントのキーファイル名は記録されていません。「このサーバーにのみ保存」で [キーファイルを選択] から同じファイルを選んで保存すると記録されます。
- `be.ssh.pwNotSavedKey`: このサーバーは SSH キーアカウント「{name}」を使います。共通アカウントを守るため、パスワードは保存しませんでした — 右クリック > 公開キーをこのサーバーに登録… でキーを登録すると次から聞かれません
- `be.ssh.pwSavedOwn`: 共通アカウント「{name}」はそのままにし、このサーバー専用のパスワードを暗号化して保存しました
- `be.ssh.pwOwnName`: {alias} パスワード
- `be.cred.keyRepaired`: パスワードアカウントに誤って変わった SSH キーアカウント {count} 件を元に戻しました: {names}。設定 > セキュリティの [名前] で名前を変えられます

**zh**

- `host.keySavedName`: 已保存的密钥文件：{name}
- `host.keyPicked`: {name}（保存后生效）
- `host.keyPasted`: 粘贴的密钥（保存后生效）
- `host.keyOwnUnknown`: 此密钥未记录文件名。用 [选择密钥文件] 选择同一文件并保存后，下次即可显示名称。
- `host.keySharedUnknown`: 此账户的密钥文件名未记录。在“仅为此服务器保存”中用 [选择密钥文件] 选择同一文件并保存即可记录。
- `be.ssh.pwNotSavedKey`: 此服务器使用 SSH 密钥账户“{name}”。为保护公共账户，未保存密码 — 右键 > 将公钥添加到此服务器… 注册密钥后下次不再询问
- `be.ssh.pwSavedOwn`: 保留公共账户“{name}”不变，已为此服务器单独加密保存密码
- `be.ssh.pwOwnName`: {alias} 密码
- `be.cred.keyRepaired`: 已恢复 {count} 个被误改为密码账户的 SSH 密钥账户：{names}。可在 设置 > 安全 中用 [重命名] 重命名

**tw**

- `host.keySavedName`: 已儲存的金鑰檔案：{name}
- `host.keyPicked`: {name}（儲存後生效）
- `host.keyPasted`: 貼上的金鑰（儲存後生效）
- `host.keyOwnUnknown`: 此金鑰未記錄檔名。用 [選擇金鑰檔] 選擇同一個檔案並儲存後，下次即可顯示名稱。
- `host.keySharedUnknown`: 此帳戶的金鑰檔名未記錄。在「僅為此伺服器儲存」中用 [選擇金鑰檔] 選擇同一個檔案並儲存即可記錄。
- `be.ssh.pwNotSavedKey`: 此伺服器使用 SSH 金鑰帳戶「{name}」。為保護共用帳戶，未儲存密碼 — 右鍵 > 將公開金鑰新增到此伺服器… 註冊金鑰後下次不再詢問
- `be.ssh.pwSavedOwn`: 保留共用帳戶「{name}」不變，已為此伺服器單獨加密儲存密碼
- `be.ssh.pwOwnName`: {alias} 密碼
- `be.cred.keyRepaired`: 已還原 {count} 個被誤改為密碼帳戶的 SSH 金鑰帳戶：{names}。可在 設定 > 安全性 中用 [重新命名] 重新命名

**de**

- `host.keySavedName`: Gespeicherte Schlüsseldatei: {name}
- `host.keyPicked`: {name} (wird beim Speichern übernommen)
- `host.keyPasted`: Eingefügter Schlüssel (wird beim Speichern übernommen)
- `host.keyOwnUnknown`: Der Dateiname dieses Schlüssels wurde nicht gespeichert. Wählen Sie dieselbe Datei mit [Schlüsseldatei wählen] und speichern Sie, dann wird er angezeigt.
- `host.keySharedUnknown`: Der Schlüsseldateiname dieses Kontos wurde nicht gespeichert. Wählen Sie unter „Nur für diesen Server“ dieselbe Datei mit [Schlüsseldatei wählen] und speichern Sie, um ihn zu speichern.
- `be.ssh.pwNotSavedKey`: Dieser Server verwendet das SSH-Schlüsselkonto „{name}“. Das Passwort wurde nicht gespeichert, um das gemeinsame Konto zu schützen — mit Rechtsklick > Öffentlichen Schlüssel auf diesem Server hinzufügen… wird künftig nicht mehr gefragt
- `be.ssh.pwSavedOwn`: Gemeinsames Konto „{name}“ unverändert gelassen und ein verschlüsseltes Passwort nur für diesen Server gespeichert
- `be.ssh.pwOwnName`: {alias} Passwort
- `be.cred.keyRepaired`: {count} SSH-Schlüsselkonto/-konten wiederhergestellt, die in Passwortkonten umgewandelt worden waren: {names}. Umbenennen unter Einstellungen > Sicherheit mit [Umbenennen]

**fr**

- `host.keySavedName`: Fichier de clé enregistré : {name}
- `host.keyPicked`: {name} (appliqué à l'enregistrement)
- `host.keyPasted`: Clé collée (appliquée à l'enregistrement)
- `host.keyOwnUnknown`: Le nom de fichier de cette clé n'a pas été enregistré. Choisissez le même fichier avec [Choisir un fichier de clé] et enregistrez pour l'afficher désormais.
- `host.keySharedUnknown`: Le nom du fichier de clé de ce compte n'a pas été enregistré. Choisissez le même fichier avec [Choisir un fichier de clé] dans « Pour ce serveur uniquement » et enregistrez pour l'enregistrer.
- `be.ssh.pwNotSavedKey`: Ce serveur utilise le compte de clé SSH « {name} ». Le mot de passe n'a pas été enregistré afin de préserver le compte partagé — clic droit > Ajouter la clé publique à ce serveur… pour ne plus être sollicité
- `be.ssh.pwSavedOwn`: Compte partagé « {name} » conservé ; mot de passe chiffré enregistré pour ce serveur uniquement
- `be.ssh.pwOwnName`: Mot de passe {alias}
- `be.cred.keyRepaired`: {count} compte(s) de clé SSH transformé(s) par erreur en compte(s) de mot de passe restauré(s) : {names}. Renommez-les avec [Renommer] dans Paramètres > Sécurité

**es**

- `host.keySavedName`: Archivo de clave guardado: {name}
- `host.keyPicked`: {name} (se aplica al guardar)
- `host.keyPasted`: Clave pegada (se aplica al guardar)
- `host.keyOwnUnknown`: No se registró el nombre de archivo de esta clave. Elija el mismo archivo con [Elegir archivo de clave] y guarde para verlo a partir de ahora.
- `host.keySharedUnknown`: No se registró el nombre del archivo de clave de esta cuenta. Elija el mismo archivo con [Elegir archivo de clave] en «Solo para este servidor» y guarde para registrarlo.
- `be.ssh.pwNotSavedKey`: Este servidor usa la cuenta de clave SSH «{name}». No se guardó la contraseña para conservar la cuenta compartida — use clic derecho > Añadir clave pública a este servidor… para que no se vuelva a pedir
- `be.ssh.pwSavedOwn`: Se mantuvo la cuenta compartida «{name}» y se guardó cifrada una contraseña solo para este servidor
- `be.ssh.pwOwnName`: Contraseña de {alias}
- `be.cred.keyRepaired`: Se restauraron {count} cuenta(s) de clave SSH convertidas por error en cuentas de contraseña: {names}. Puede renombrarlas con [Renombrar] en Configuración > Seguridad

**pt**

- `host.keySavedName`: Arquivo de chave salvo: {name}
- `host.keyPicked`: {name} (aplicado ao salvar)
- `host.keyPasted`: Chave colada (aplicada ao salvar)
- `host.keyOwnUnknown`: O nome do arquivo desta chave não foi registrado. Escolha o mesmo arquivo com [Escolher arquivo de chave] e salve para exibi-lo daqui em diante.
- `host.keySharedUnknown`: O nome do arquivo de chave desta conta não foi registrado. Escolha o mesmo arquivo com [Escolher arquivo de chave] em "Somente este servidor" e salve para registrá-lo.
- `be.ssh.pwNotSavedKey`: Este servidor usa a conta de chave SSH "{name}". A senha não foi salva para preservar a conta compartilhada — use clique direito > Adicionar chave pública a este servidor… para não ser perguntado novamente
- `be.ssh.pwSavedOwn`: A conta compartilhada "{name}" foi mantida e uma senha criptografada foi salva só para este servidor
- `be.ssh.pwOwnName`: Senha de {alias}
- `be.cred.keyRepaired`: {count} conta(s) de chave SSH convertidas por engano em contas de senha foram restauradas: {names}. Renomeie com [Renomear] em Configurações > Segurança

**ru**

- `host.keySavedName`: Сохранённый файл ключа: {name}
- `host.keyPicked`: {name} (применится при сохранении)
- `host.keyPasted`: Вставленный ключ (применится при сохранении)
- `host.keyOwnUnknown`: Имя файла этого ключа не записано. Выберите тот же файл кнопкой [Выбрать файл ключа] и сохраните — дальше имя будет видно.
- `host.keySharedUnknown`: Имя файла ключа этой учётной записи не записано. В режиме «Только для этого сервера» выберите тот же файл кнопкой [Выбрать файл ключа] и сохраните, чтобы записать его.
- `be.ssh.pwNotSavedKey`: Этот сервер использует учётную запись SSH-ключа «{name}». Пароль не сохранён, чтобы не изменить общую учётную запись — правый клик > Добавить открытый ключ на этот сервер…, и пароль больше не будут спрашивать
- `be.ssh.pwSavedOwn`: Общая учётная запись «{name}» не изменена, пароль сохранён в зашифрованном виде только для этого сервера
- `be.ssh.pwOwnName`: Пароль {alias}
- `be.cred.keyRepaired`: Восстановлено учётных записей SSH-ключей, ошибочно превращённых в парольные: {count} ({names}). Переименовать можно кнопкой [Имя] в Настройки > Безопасность

`{name}`·`{alias}`·`{count}`·`{names}` 는 그대로 둔다. 안내 안의 버튼·모드·메뉴 이름은 각 언어의 `host.pickKey`·`host.credOwn`·`key.installMenu`·`cred.rename` 값과 같게 맞췄다.

---

## C. 적용 순서

작업 위치: **git 저장소 최상위**. 이 계획서는 `cli-manager-cr/docs/import-plans/2026-12-02-2-ssh-key-account.md` 에 둔다.

### C.0 전제 확인

```powershell
Select-String -Path cli-manager-cr/docs/decisions.md -Pattern '^\| D167 ' | Measure-Object | % Count   # 1 (2026-12-02-1 적용됨)
Select-String -Path cli-manager-cr/docs/decisions.md -Pattern '^\| D168 ' | Measure-Object | % Count   # 0 (아직 안 함)
Select-String -Path CLAUDE.md -Pattern '다음 번호: KI-014'                                               # 1줄
Select-String -Path cli-manager-cr/CHANGELOG.md -Pattern '^## 미배포 \(2026-12-02 작업분'               # 1줄
```

옛 -2~-6 계획서를 이미 일부 적용했다면 이 계획서를 쓰지 말고 나머지 옛 계획서를 이어 적용한다(결과는 같다).

### C.1 패치 꺼내기 + 적용 (PowerShell)

```powershell
$plan = 'cli-manager-cr/docs/import-plans/2026-12-02-2-ssh-key-account.md'
$text = [IO.File]::ReadAllText((Resolve-Path $plan), [Text.Encoding]::UTF8) -replace "`r`n", "`n"
$utf8 = New-Object Text.UTF8Encoding($false)
$rx = [regex]'(?s)<!-- FILE: (?<path>[^ ]+) -->\n~{8}[a-z]*\n(?<body>.*?)\n~{8}\n'
foreach ($m in $rx.Matches($text)) {
  $path = $m.Groups['path'].Value
  [IO.File]::WriteAllText((Join-Path (Get-Location) $path), $m.Groups['body'].Value + "`n", $utf8)
  "{0}  {1}" -f (Get-FileHash $path -Algorithm SHA256).Hash.ToLower(), $path
}
git apply --check --ignore-whitespace ssh-key-account.patch
git apply --ignore-whitespace ssh-key-account.patch
Remove-Item ssh-key-account.patch
git status --short   # 수정 32 (최상위 CLAUDE.md 포함) + 새 파일 8
```

bash:

```bash
python3 - <<'PY'   # python3 이 Store 별칭뿐인 Windows 는 python
import re, hashlib
t = open('cli-manager-cr/docs/import-plans/2026-12-02-2-ssh-key-account.md', encoding='utf-8').read().replace('\r\n', '\n')
for m in re.finditer(r'(?s)<!-- FILE: (\S+) -->\n~{8}[a-z]*\n(.*?)\n~{8}\n', t):
    p, body = m.group(1), m.group(2) + '\n'
    open(p, 'w', encoding='utf-8', newline='\n').write(body)
    print(hashlib.sha256(body.encode('utf-8')).hexdigest(), p)
PY
git apply --check --ignore-whitespace ssh-key-account.patch && git apply --ignore-whitespace ssh-key-account.patch && rm ssh-key-account.patch
```

꺼낸 패치의 SHA256 (LF): `a57e6ff54b70a62e60f2703a20f06e8b17fda1d94d2561878eb43a7b22927160`

`--check` 가 실패하면 실패한 파일만 §D 를 보고 손으로 고친다(새 파일은 §D 의 diff 에 전문). Git Bash heredoc 은 백슬래시를 줄이므로, Go 문자열의 `"\n"` 등을 손으로 고칠 때는 편집기로 한다.

### C.2 검증

```powershell
cd cli-manager-cr
go build ./... ; go vet ./... ; $env:GOOS='linux'; go vet ./... ; Remove-Item Env:GOOS
go test -race ./...           # 새 Go 시험 12개. 클립보드 시험이 가끔 실패하면 KI-013(단독 재실행 통과)
cd frontend
npx tsc --noEmit
npm test                      # PowerShell 에서. 기대: 70개 파일 533개 통과 (2026-12-02-1 뒤 520 + 이번 13)
cd ..
wails build
```

**확인 전에 다른 DariTerm(특히 스토어판)을 끈다 — KI-014.**

---

## D. 파일별 상세

### D.1 키 파일 이름 (D168·D170) — 프런트

```diff
--- a/cli-manager-cr/frontend/src/ipc/types.ts
+++ b/cli-manager-cr/frontend/src/ipc/types.ts
@@ -46,6 +46,8 @@
   username: string;
   authType: AuthType;
   credentialId?: string | null;
+  /** 이 서버 전용 키를 불러온 파일의 이름(경로 없이, 표시용, store.md §3 keyFile, D168). 키 내용은 볼트에만 있다. */
+  keyFile?: string;
   jumpHostId?: string | null;
   jumpDirect?: unknown;
   /** 프록시 경유 설정(store.md §3 proxy). 없으면 바로 연결. */
--- a/cli-manager-cr/frontend/src/lib/hostSave.ts
+++ b/cli-manager-cr/frontend/src/lib/hostSave.ts
@@ -25,6 +25,12 @@
   sharedCredId: string | null;
   password: string;
   privateKey: string;
+  /**
+   * privateKey 를 [키 파일 선택]으로 불러왔고 그 뒤 고치지 않았으면 그 파일 이름(D168). 붙여 넣었거나 고쳤으면 비운다.
+   * 새 키 없이 저장된 키를 그대로 쓸 때는 ~/.ssh 에서 찾은 같은 키의 파일 이름(key.matchFile, D169) — 원래 이름이 없을 때만 쓰인다.
+   * 저장된 계정 사용(공유)이면 고른 키 계정의 파일 이름(다른 서버의 keyFile 또는 ~/.ssh 에서 찾은 이름, D170).
+   */
+  keyFile?: string;
   passphrase: string;
   encoding: Host['encoding'];
   termType: string;
@@ -64,6 +70,35 @@
   return meta.id;
 }
 
+/** 파일 경로에서 파일 이름만(Windows `\`·`/` 모두). 키 파일 표시용(D168). */
+export function keyFileName(path: string): string {
+  const parts = path.split(/[\\/]/);
+  return parts[parts.length - 1] ?? '';
+}
+
+/**
+ * 키 계정의 파일 이름(D170): 그 계정을 쓰는 서버 중 keyFile 이 있는 첫 서버의 값. 없으면 undefined.
+ * 계정은 볼트에 있고 볼트 형식은 바꾸지 않으므로(원래 앱과 호환), 이름은 서버 항목에서 모은다.
+ */
+export function credKeyFile(hosts: readonly Host[], credId: string | null | undefined): string | undefined {
+  if (!credId) return undefined;
+  return hosts.find((h) => h.credentialId === credId && h.keyFile)?.keyFile;
+}
+
+/**
+ * 저장할 keyFile(D168·D170): SSH·텔넷의 키 파일 인증일 때만 남긴다.
+ * 저장된 계정 사용(공유)이면 그 계정의 파일 이름(호출한 쪽이 keyFile 로 넘김, D170).
+ * 이 서버 전용이면: 새 키를 저장했으면 그 키를 불러온 파일 이름(붙여 넣었으면 없음), 새 키 없이 같은 계정을 계속 쓰면 원래 값.
+ */
+function keyFileAfterSave(i: SaveInput, newKeySaved: boolean, credentialId: string | null): string | undefined {
+  const isNet = i.protocol === 'ssh' || i.protocol === 'telnet';
+  if (!isNet || i.authType !== 'key' || !credentialId) return undefined;
+  if (i.accountMode === 'shared') return i.keyFile?.trim() || undefined;
+  if (newKeySaved) return i.keyFile?.trim() || undefined;
+  if (credentialId !== (i.original?.credentialId ?? null)) return undefined;
+  return i.original?.keyFile || i.keyFile?.trim() || undefined;
+}
+
 /** 저장을 수행하고 새 서버 객체를 돌려준다. 호출한 쪽이 목록 반영·대화상자 닫기를 맡는다. */
 export async function buildHostFromForm(i: SaveInput): Promise<Host> {
   const isNet = i.protocol === 'ssh' || i.protocol === 'telnet';
@@ -92,6 +127,7 @@
   // 매번 묻기는 저장된 계정 연결을 끊는다(§1.5 6번). 에이전트는 기존 연결 유지.
   if (isNet && i.authType === 'ask') credentialId = null;
   if (!isNet) credentialId = null;
+  const keyFile = keyFileAfterSave(i, !!ownSecret, credentialId);
 
   // 2) 점프 호스트(SSH 만, §1.5 7번).
   let jumpHostId: string | null = null;
@@ -172,6 +208,7 @@
     username: isNet ? trimmedUser : '',
     authType: isNet ? i.authType : 'ask',
     credentialId,
+    keyFile,
     jumpHostId,
     jumpDirect,
     proxy,
--- a/cli-manager-cr/frontend/src/screens/HostEditor.tsx
+++ b/cli-manager-cr/frontend/src/screens/HostEditor.tsx
@@ -1,5 +1,6 @@
 // 서버 편집 대화상자. 근거: spec/ui/host-editor.md §1.1~§1.6.
 import { useEffect, useRef, useState } from 'react';
+import { KeyRound } from 'lucide-react';
 import type { AuthType, CredMeta, EnvKind, Host, Protocol } from '../ipc/types';
 import { getBackend, errorMessage } from '../ipc/backend';
 import { useApp } from '../state/app';
@@ -13,7 +14,7 @@
   fallbackAlias, isWslShell, JUMP_DIRECT, portAfterProtocolChange, serialDefaultsFor,
   SERIAL_DEFAULTS, splitBastionInput, splitHostInput, tmuxPlaceholder, validateHostForm, proxyTypeOf, type ProxyConf, type ProxyType, type SerialOpts,
 } from '../lib/hostForm';
-import { applyHost, buildHostFromForm } from '../lib/hostSave';
+import { applyHost, buildHostFromForm, credKeyFile, keyFileName } from '../lib/hostSave';
 import { ForwardsTable, JumpDirectCard, ProxyCard, SerialFields } from './HostEditorParts';
 import { LoginScriptTable } from './LoginScriptTable';
 import { TriggerRuleList } from './SettingsRules';
@@ -99,7 +100,10 @@
   const [creds, setCreds] = useState<CredMeta[]>([]);
   const [password, setPassword] = useState('');
   const [privateKey, setPrivateKey] = useState('');
-  const [keyStatus, setKeyStatus] = useState('');
+  /** 이번에 [키 파일 선택]으로 불러온 파일의 이름과 그때의 내용(내용을 고치면 이름은 저장하지 않는다, D168). */
+  const [keyPick, setKeyPick] = useState<{ name: string; text: string } | null>(null);
+  /** 이름이 기록되지 않은 키 계정을 ~/.ssh 에서 찾은 결과(key.matchFile, D169). 어느 계정의 결과인지 함께 둔다(공유 계정을 바꿔 고를 수 있다, D170). */
+  const [keyMatch, setKeyMatch] = useState<{ credId: string; name: string } | null>(null);
   const [passphrase, setPassphrase] = useState('');
   const modeDecided = useRef(false);
 
@@ -226,7 +230,7 @@
       if (!r) return;
       if (target === 'own') {
         setPrivateKey(r.text);
-        setKeyStatus(r.path);
+        setKeyPick({ name: keyFileName(r.path), text: r.text });
       } else {
         setJump((j) => ({ ...j, keyText: r.text, keyStatus: t('host.keyLoaded') }));
       }
@@ -285,6 +289,9 @@
         sharedCredId,
         password,
         privateKey,
+        keyFile: accountMode === 'shared'
+          ? sharedKeyName
+          : keyPick && keyPick.text === privateKey ? keyPick.name : privateKey.trim() ? undefined : ownKeyName,
         passphrase,
         encoding: encoding as Host['encoding'],
         termType,
@@ -335,6 +342,29 @@
     { value: '', label: t('host.defaultShell', { name: shells[0]?.label ?? t('host.defaultShellName') }) },
     ...shells.map((s) => ({ value: s.path, label: s.label })),
   ];
+  // 이 서버에 저장된 키가 있는지(D168): 연결된 계정이 키 계정일 때. 계정 목록을 아직 못 읽었으면 저장된 인증 방식으로 본다.
+  const origCred = creds.find((c) => c.id === original?.credentialId);
+  const savedKey = !!original?.credentialId && (origCred ? origCred.kind === 'key' : original?.authType === 'key');
+  // 키 계정의 파일 이름(D170): 이 서버의 keyFile → 같은 계정을 쓰는 다른 서버의 keyFile → ~/.ssh 에서 찾은 이름(D169).
+  const matchedFor = (credId: string | null | undefined) => (credId && keyMatch?.credId === credId && keyMatch.name) || undefined;
+  const ownKeyName = savedKey ? original?.keyFile || credKeyFile(hosts, original?.credentialId) || matchedFor(original?.credentialId) : undefined;
+  const sharedCred = accountMode === 'shared' ? creds.find((c) => c.id === sharedCredId) : undefined;
+  const sharedIsKey = sharedCred?.kind === 'key';
+  const sharedKeyName = sharedIsKey ? credKeyFile(hosts, sharedCredId) || matchedFor(sharedCredId) : undefined;
+  // 이름을 모르는 키 계정이면 보관함의 키와 같은 파일을 ~/.ssh 에서 찾는다(D169·D170). 보관함이 잠기면 묻지 않는다.
+  const matchCredId = !vaultOpen
+    ? null
+    : accountMode === 'shared'
+      ? (sharedIsKey && !credKeyFile(hosts, sharedCredId) ? sharedCredId : null)
+      : (savedKey && !original?.keyFile && !credKeyFile(hosts, original?.credentialId) ? original?.credentialId ?? null : null);
+  useEffect(() => {
+    if (!matchCredId) return;
+    let live = true;
+    void getBackend().invoke<string>('key.matchFile', [matchCredId])
+      .then((name) => { if (live) setKeyMatch(name ? { credId: matchCredId, name } : null); })
+      .catch(() => undefined);
+    return () => { live = false; };
+  }, [matchCredId]);
   const credOptions = creds.map((c) => ({ value: c.id, label: `${c.name}${c.username ? ` (${c.username})` : ''} · ${c.kind === 'key' ? t('cred.key') : t('cred.password')}` }));
 
   return (
@@ -459,6 +489,14 @@
                   <option value="">{t('host.choose')}</option>
                   {credOptions.map((o) => <option key={o.value} value={o.value}>{o.label}</option>)}
                 </select>
+                {/* 고른 키 계정의 파일 이름(D170). 모르면 기록하는 방법을 안내한다. */}
+                {authType === 'key' && sharedIsKey && (
+                  <div style={{ marginTop: 6 }}>
+                    {sharedKeyName
+                      ? <KeyFileStatus picked={null} pasted={false} saved savedName={sharedKeyName} />
+                      : <div className="faint small" data-testid="key-file-hint">{t('host.keySharedUnknown')}</div>}
+                  </div>
+                )}
               </Field>
             )}
             {accountMode === 'own' && authType === 'password' && (
@@ -474,8 +512,17 @@
                 <Field label={t('host.keyFile')}>
                   <div style={{ display: 'flex', gap: 10, alignItems: 'center' }}>
                     <button type="button" className="btn small-btn" onClick={() => void pickKey('own')}>{t('host.pickKey')}</button>
-                    <span className="faint small">{keyStatus || (original?.credentialId ? t('host.keyInUse') : t('host.noKey'))}</span>
+                    <KeyFileStatus
+                      picked={keyPick && keyPick.text === privateKey ? keyPick.name : null}
+                      pasted={!!privateKey.trim()}
+                      saved={savedKey}
+                      savedName={ownKeyName}
+                    />
                   </div>
+                  {/* 저장된 키인데 파일 이름을 모르면(기능 전에 저장, ~/.ssh 에도 없음) 기록하는 방법을 안내한다(D170). */}
+                  {savedKey && !ownKeyName && !privateKey.trim() && (
+                    <div className="faint small" data-testid="key-file-hint" style={{ marginTop: 6 }}>{t('host.keyOwnUnknown')}</div>
+                  )}
                 </Field>
                 <Field label={t('host.keyPaste')} help={t('host.keyPasteHelp')}>
                   <textarea className="input mono" rows={4} style={{ height: 'auto', padding: 8 }} placeholder="-----BEGIN OPENSSH PRIVATE KEY-----" value={privateKey} onChange={(e) => setPrivateKey(e.target.value)} />
@@ -635,3 +682,34 @@
     </Modal>
   );
 }
+
+/**
+ * [키 파일 선택] 옆의 상태(spec/ui/host-editor.md §1.2, D168). 위에서부터 먼저 맞는 하나:
+ * 이번에 고른 파일 → 붙여 넣은 키 → 저장된 키(파일 이름이 있으면 이름) → 키 없음.
+ */
+export function KeyFileStatus({ picked, pasted, saved, savedName }: { picked: string | null; pasted: boolean; saved: boolean; savedName?: string }) {
+  let text: string;
+  let named = false;
+  if (picked) {
+    text = t('host.keyPicked', { name: picked });
+    named = true;
+  } else if (pasted) {
+    text = t('host.keyPasted');
+  } else if (saved && savedName) {
+    text = t('host.keySavedName', { name: savedName });
+    named = true;
+  } else {
+    text = saved ? t('host.keyInUse') : t('host.noKey');
+  }
+  return (
+    <span
+      className={named ? 'small' : 'faint small'}
+      data-testid="key-file-status"
+      title={text}
+      style={{ display: 'inline-flex', alignItems: 'center', gap: 6, minWidth: 0, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
+    >
+      {named && <KeyRound size={13} style={{ flex: 'none' }} aria-hidden />}
+      <span style={{ overflow: 'hidden', textOverflow: 'ellipsis' }}>{text}</span>
+    </span>
+  );
+}
--- a/cli-manager-cr/frontend/src/ipc/fakeBackend.ts
+++ b/cli-manager-cr/frontend/src/ipc/fakeBackend.ts
@@ -264,6 +264,7 @@
       const kind = i.type === 'rsa' ? 'ssh-rsa' : 'ssh-ed25519';
       return { cred: { ...meta }, publicKey: `${kind} AAAAC3NzaC1lZDI1NTE5AAAAIFAKEKEYFORTESTS user@pc`, fingerprint: 'SHA256:fakeFingerprintForTests' };
     },
+    'key.matchFile': () => '',
     'key.publicKey': () => ({ publicKey: 'ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIFAKEKEYFORTESTS user@pc', fingerprint: 'SHA256:fakeFingerprintForTests' }),
     'key.install': () => ({ status: 'added', fingerprint: 'SHA256:fakeFingerprintForTests' }),
     // 시리얼 도구(D163·D164): 화면 확인용으로 상태만 바꾼다.
```

- `HostEditor` 의 `save()` 안에서 쓰는 `sharedKeyName`·`ownKeyName` 은 본문 아래쪽에서 정의되지만 `save` 는 클릭 때 불리므로 그때는 정의돼 있다.

### D.2 `~/.ssh` 에서 같은 키 찾기 (D169) — Go

```diff
--- /dev/null
+++ b/cli-manager-cr/internal/sshconn/keyfind.go
@@ -0,0 +1,114 @@
+package sshconn
+
+import (
+	"os"
+	"path/filepath"
+	"strings"
+
+	"golang.org/x/crypto/ssh"
+)
+
+// 저장된 키가 어느 파일에서 왔는지 찾기 (spec/ipc.md key.matchFile, ui/host-editor.md §1.2, D169).
+// 키 파일 이름을 기록하기(D168) 전에 저장한 서버는 이름이 없어서, 키 파일 선택 창이 여는 폴더(~/.ssh)의
+// 파일을 볼트의 키와 비교해 같은 키가 든 파일의 이름을 찾는다.
+
+// g_ciKeyFileMax 는 비교할 파일의 최대 크기다. 키 파일은 수 KB 라 이보다 크면 키가 아니다.
+const g_ciKeyFileMax = 64 * 1024
+
+// keyFindSkip 은 키가 아닌 것이 분명한 ~/.ssh 의 파일 이름(소문자, 접두어)이다.
+var keyFindSkip = []string{"known_hosts", "authorized_keys", "config", "environment"}
+
+// normalizeKeyText 는 비교용으로 줄바꿈을 LF 로 맞추고 앞뒤 공백을 뗀다.
+func normalizeKeyText(szText string) string {
+	return strings.TrimSpace(strings.ReplaceAll(szText, "\r\n", "\n"))
+}
+
+// keyFingerprint 는 개인 키(OpenSSH·PEM·PPK)의 공개 키 지문이다. 읽지 못하면 "".
+// 암호가 걸린 OpenSSH 키는 암호 없이도 공개 키를 읽는다(PublicKeyOf).
+func keyFingerprint(szPrivate string, szPassphrase string) string {
+	_, szFp, errPub := PublicKeyOf(szPrivate, szPassphrase, "")
+	if errPub != nil {
+		return ""
+	}
+	return szFp
+}
+
+// FindKeyFile 은 szDir 의 파일 중 szPrivate 와 같은 키가 든 파일의 이름을 돌려준다. 없으면 "".
+// 순서: ① 내용이 같은 파일(줄바꿈·앞뒤 공백 무시) ② 공개 키 지문이 같은 개인 키 파일(형식이 달라도 같은 키)
+// ③ 지문이 같은 `.pub` 파일이 있고 그 짝(`.pub` 을 뗀 이름)의 파일이 있으면 그 짝의 이름.
+// 같은 순서 안에서는 이름 순(os.ReadDir) 첫 파일. 하위 폴더는 보지 않는다.
+func FindKeyFile(szDir string, szPrivate string, szPassphrase string) string {
+	szTarget := normalizeKeyText(szPrivate)
+	if szTarget == "" {
+		return ""
+	}
+	slEntries, errDir := os.ReadDir(szDir)
+	if errDir != nil {
+		return ""
+	}
+	type candidate struct {
+		szName string
+		szText string
+	}
+	var slPrivate, slPublic []candidate
+	mapFiles := map[string]bool{}
+	for _, entry := range slEntries {
+		if !entry.Type().IsRegular() {
+			continue
+		}
+		szName := entry.Name()
+		mapFiles[szName] = true
+		szLower := strings.ToLower(szName)
+		bSkip := false
+		for _, szPrefix := range keyFindSkip {
+			if strings.HasPrefix(szLower, szPrefix) {
+				bSkip = true
+				break
+			}
+		}
+		if bSkip {
+			continue
+		}
+		info, errInfo := entry.Info()
+		if errInfo != nil || info.Size() == 0 || info.Size() > g_ciKeyFileMax {
+			continue
+		}
+		bData, errRead := os.ReadFile(filepath.Join(szDir, szName))
+		if errRead != nil {
+			continue
+		}
+		if strings.HasSuffix(szLower, ".pub") {
+			slPublic = append(slPublic, candidate{szName, string(bData)})
+		} else {
+			slPrivate = append(slPrivate, candidate{szName, string(bData)})
+		}
+	}
+	// ① 내용이 같다.
+	for _, cand := range slPrivate {
+		if normalizeKeyText(cand.szText) == szTarget {
+			return cand.szName
+		}
+	}
+	szFp := keyFingerprint(szPrivate, szPassphrase)
+	if szFp == "" {
+		return ""
+	}
+	// ② 지문이 같은 개인 키 파일. 같은 키 암호를 먼저 쓰고, 안 되면 암호 없이(공개 키가 들어 있는 형식).
+	for _, cand := range slPrivate {
+		if keyFingerprint(cand.szText, szPassphrase) == szFp || keyFingerprint(cand.szText, "") == szFp {
+			return cand.szName
+		}
+	}
+	// ③ 지문이 같은 .pub 의 짝 파일.
+	for _, cand := range slPublic {
+		pub, _, _, _, errParse := ssh.ParseAuthorizedKey([]byte(cand.szText))
+		if errParse != nil || ssh.FingerprintSHA256(pub) != szFp {
+			continue
+		}
+		szPair := cand.szName[:len(cand.szName)-len(".pub")]
+		if mapFiles[szPair] {
+			return szPair
+		}
+	}
+	return ""
+}
--- a/cli-manager-cr/internal/app/channels_keys.go
+++ b/cli-manager-cr/internal/app/channels_keys.go
@@ -4,6 +4,7 @@
 	"encoding/json"
 	"os"
 	"os/user"
+	"path/filepath"
 	"strings"
 
 	"dariterm/internal/i18n"
@@ -85,6 +86,14 @@
 		}
 		return pService.publicKeyOf(szCredId)
 	})
+	pRouter.Handle("key.matchFile", func(slArgs []json.RawMessage) (any, error) {
+		szCredId, errArg := argString(slArgs, 0)
+		if errArg != nil {
+			return nil, errArg
+		}
+		szHome, _ := os.UserHomeDir()
+		return pService.matchKeyFile(szCredId, filepath.Join(szHome, ".ssh"))
+	})
 	pRouter.Handle("key.install", func(slArgs []json.RawMessage) (any, error) {
 		szSessionId, errArg := argString(slArgs, 0)
 		if errArg != nil {
@@ -118,6 +127,20 @@
 	})
 }
 
+// matchKeyFile 은 보관함 키 계정의 키와 같은 키가 든 파일을 szDir 에서 찾아 그 이름을 돌려준다 (D169).
+// 키 파일 선택 창(dialog.readKeyFile)이 여는 폴더와 같은 ~/.ssh 를 본다. 못 찾거나 키 계정이 아니면 "".
+// 보관함이 잠겨 있으면 오류(ErrLocked).
+func (pService *Service) matchKeyFile(szCredId string, szDir string) (string, error) {
+	pBody, errGet := pService.pVault.Get(szCredId)
+	if errGet != nil {
+		return "", errGet
+	}
+	if pBody == nil || strings.TrimSpace(pBody.M_szPrivateKey) == "" {
+		return "", nil
+	}
+	return sshconn.FindKeyFile(szDir, pBody.M_szPrivateKey, pBody.M_szPassphrase), nil
+}
+
 // publicKeyOf 는 보관함의 키 계정에서 공개 키 한 줄과 지문을 만든다. 주석은 만들 때와 같은 "사용자@컴퓨터" 다.
 func (pService *Service) publicKeyOf(szCredId string) (keyPublicResult, error) {
 	pBody, errGet := pService.pVault.Get(szCredId)
```

### D.3 가져오기의 `keyFile` (D168) — Go

```diff
--- a/cli-manager-cr/internal/importer/apply.go
+++ b/cli-manager-cr/internal/importer/apply.go
@@ -153,6 +153,14 @@
 	return out, nil
 }
 
+// keyFileBase 는 키 파일 경로에서 파일 이름만 돌려준다 (D168). 가져온 경로는 다른 OS 형식일 수 있어 `\` 와 `/` 를 모두 나눔표로 본다.
+func keyFileBase(szPath string) string {
+	if iSep := strings.LastIndexAny(szPath, `\/`); iSep >= 0 {
+		return szPath[iSep+1:]
+	}
+	return szPath
+}
+
 // findChildGroup 은 부모(빈 문자열이면 최상위) 아래 이름이 같은 폴더 id 를 찾는다.
 func findChildGroup(slGroups []map[string]any, szParentId string, szName string) string {
 	if szParentId == "" {
@@ -262,6 +270,7 @@
 	host := cand.M_host
 	szAuth := host.M_szAuthType
 	var pszCredId any
+	szKeyFileName := "" // 키를 볼트에 넣었으면 그 파일 이름 (서버의 keyFile, 표시용, D168)
 	if cand.M_szKeyFile != "" {
 		bKey, errRead := os.ReadFile(cand.M_szKeyFile)
 		if errRead != nil {
@@ -272,6 +281,7 @@
 				return nil, "", errSave
 			}
 			pszCredId = szCred
+			szKeyFileName = keyFileBase(cand.M_szKeyFile)
 			szAuth = "key"
 			pResult.M_iKeys++
 		}
@@ -346,6 +356,9 @@
 		"favorite":     false,
 		"sort":         iSort,
 	}
+	if szKeyFileName != "" {
+		mapHost["keyFile"] = szKeyFileName
+	}
 	if host.M_szStartupCommand != "" {
 		mapHost["startupCommand"] = host.M_szStartupCommand
 	}
```

### D.4 물은 비밀번호 저장·되돌리기 (D172) — Go

```diff
--- a/cli-manager-cr/internal/app/ssh_app.go
+++ b/cli-manager-cr/internal/app/ssh_app.go
@@ -79,6 +79,10 @@
 			return nil, errConnect
 		}
 		creds.remember(tgt)
+		// 물은 비밀번호 저장·접속 시각은 셸을 열기 전에 한다: 그 안내가 서버의 첫 출력(로그인 안내 등)과 섞이지 않게 (D173).
+		if allowSave {
+			pService.afterSshLogin(record, conn, notify)
+		}
 		shell, errShell := sshconn.OpenShellWith(conn, record.M_szTermType, 120, 32,
 			sshconn.ShellOptions{AgentForward: record.M_bAgentForward, Notice: notify})
 		if errShell != nil {
@@ -92,9 +96,6 @@
 			notify(szBlock)
 		}
 		conn.StartKeepalive(record.M_iKeepaliveSec, func() { _ = sess.Close() })
-		if allowSave {
-			pService.afterSshLogin(record, conn, notify)
-		}
 		return sess, nil
 	}
 	return dial, creds.clear
@@ -292,35 +293,100 @@
 // afterSshLogin 은 인증 성공 뒤 처리다: 입력한 비밀번호 저장, 서버 접속 시각 갱신 (protocols.md §2.2, session.md §5).
 func (pService *Service) afterSshLogin(record hostRecord, conn *sshconn.Conn, notify func(string)) {
 	if conn.Asked.Asked && conn.Asked.Save && pService.pVault.Status().M_bUnlocked {
-		if pService.saveCredentialForHost(record, conn) {
-			notify(i18n.T("be.ssh.pwSaved"))
+		if szNotice := pService.saveAskedPassword(record, conn.Username, conn.Asked.Password); szNotice != "" {
+			notify(szNotice)
 		}
 	}
 	pService.patchHost(record.M_szId, map[string]any{"lastUsedAt": time.Now().UnixMilli()})
 }
 
-// saveCredentialForHost 는 서버 별칭 이름의 비밀번호 항목을 만들거나 갱신하고 서버에 연결한다.
-func (pService *Service) saveCredentialForHost(record hostRecord, conn *sshconn.Conn) bool {
-	szPassword := conn.Asked.Password
+// saveAskedPassword 는 접속 때 물어 입력한 비밀번호를 "저장"으로 골랐을 때 보관함에 넣고, 터미널에 보일 안내를 돌려준다 (D172).
+// 서버에 연결된 계정을 함부로 덮어쓰지 않는다 — 전에는 그 계정의 id 로 kind=password·이름=별칭을 저장해,
+// 키 계정이나 여러 서버가 함께 쓰는 공통 계정이 이 서버의 비밀번호 계정으로 바뀌었다.
+//   - 연결된 계정이 키 계정: 저장하지 않는다(키·서버 설정 그대로). 공개 키 등록을 안내한다.
+//   - 연결된 계정이 다른 서버도 쓰는 비밀번호 계정: 그 계정은 그대로 두고, 이 서버 전용 계정을 새로 만들어 연결한다.
+//   - 연결된 계정이 이 서버만 쓰는 비밀번호 계정: 그 계정을 갱신한다(전과 같음).
+//   - 연결된 계정이 없거나 보관함에 없음: 새 계정을 만들어 연결한다.
+func (pService *Service) saveAskedPassword(record hostRecord, szUsername string, szPassword string) string {
+	var pCurrent *vault.CredMeta
+	if record.M_szCredentialId != "" {
+		for _, meta := range pService.pVault.List() {
+			if meta.M_szId == record.M_szCredentialId {
+				metaCopy := meta
+				pCurrent = &metaCopy
+				break
+			}
+		}
+	}
+	if pCurrent != nil && pCurrent.M_szKind == "key" {
+		return i18n.T("be.ssh.pwNotSavedKey", "name", pCurrent.M_szName)
+	}
+	szReuseId := ""
+	bShared := false
+	if pCurrent != nil {
+		bShared = pService.credUsedByOthers(pCurrent.M_szId, record.M_szId)
+		if !bShared {
+			szReuseId = pCurrent.M_szId
+		}
+	}
+	szName := record.M_szAlias
+	if szReuseId == "" && pService.credNameTaken(szName) {
+		szName = i18n.T("be.ssh.pwOwnName", "alias", record.M_szAlias)
+	}
 	meta, errSave := pService.pVault.Save(vault.SaveInput{
-		M_szId:        record.M_szCredentialId,
-		M_szName:      record.M_szAlias,
+		M_szId:        szReuseId,
+		M_szName:      szName,
 		M_szKind:      "password",
-		M_pszUsername: strPtrApp(conn.Username),
+		M_pszUsername: strPtrApp(szUsername),
 		M_pszPassword: strPtrApp(szPassword),
 	})
 	if errSave != nil {
-		return false
+		return ""
 	}
 	fields := map[string]any{"credentialId": meta.M_szId}
 	if record.M_szUsername == "" {
-		fields["username"] = conn.Username
-	}
-	if record.M_szAuthType == "ask" || record.M_szAuthType == "" {
+		fields["username"] = szUsername
+	}
+	if record.M_szAuthType == "ask" || record.M_szAuthType == "" || record.M_szAuthType == "key" {
 		fields["authType"] = "password"
 	}
 	pService.patchHost(record.M_szId, fields)
-	return true
+	if bShared {
+		return i18n.T("be.ssh.pwSavedOwn", "name", pCurrent.M_szName)
+	}
+	return i18n.T("be.ssh.pwSaved")
+}
+
+// credUsedByOthers 는 szHostId 가 아닌 다른 서버가 이 계정을 쓰는지 본다(서버 계정·경유 서버 계정·프록시 계정).
+func (pService *Service) credUsedByOthers(szCredId string, szHostId string) bool {
+	slHosts, errHosts := loadMapArray(pService, "hosts")
+	if errHosts != nil {
+		return true // 모르면 공유로 보고 덮어쓰지 않는다
+	}
+	for _, mapHost := range slHosts {
+		if mapHost["id"] == szHostId {
+			continue
+		}
+		if mapHost["credentialId"] == szCredId {
+			return true
+		}
+		for _, szSub := range []string{"jumpDirect", "proxy"} {
+			if mapSub, bOk := mapHost[szSub].(map[string]any); bOk && mapSub["credentialId"] == szCredId {
+				return true
+			}
+		}
+	}
+	return false
+}
+
+// credNameTaken 은 같은 이름의 계정이 이미 있는지 본다(새 계정 이름이 공통 계정과 겹치지 않게).
+func (pService *Service) credNameTaken(szName string) bool {
+	for _, meta := range pService.pVault.List() {
+		if meta.M_szName == szName {
+			return true
+		}
+	}
+	return false
 }
 
 func strPtrApp(szValue string) *string {
--- /dev/null
+++ b/cli-manager-cr/internal/app/credrepair.go
@@ -0,0 +1,60 @@
+package app
+
+import (
+	"strconv"
+	"strings"
+
+	"dariterm/internal/i18n"
+	"dariterm/internal/vault"
+)
+
+// 비밀번호 계정으로 잘못 바뀐 SSH 키 계정 되돌리기 (D172).
+// D172 전의 saveCredentialForHost 는 접속 때 물은 비밀번호를 저장하면서 서버에 연결된 계정의 id 로
+// kind=password·이름=서버 별칭을 써서, 키 계정이 비밀번호 계정으로 바뀌었다(개인 키·키 암호는 그대로 남음).
+// 보관함이 열릴 때 그런 계정을 찾아 kind 를 key 로 되돌린다.
+//
+// 되돌리는 조건(셋 다): kind 가 password · 비밀 객체에 개인 키가 있음 · 그 계정을 인증 key 인 서버가 쓰고 있음.
+// 마지막 조건 덕분에, 사용자가 서버를 키에서 비밀번호로 바꾸며 같은 계정을 다시 쓴 경우(개인 키가 남아 있어도
+// 서버 인증이 password)는 건드리지 않는다. 이름은 알 수 없어 그대로 둔다(안내에서 [이름]으로 바꾸라고 알린다).
+
+// repairKeyCreds 는 되돌린 계정 이름 목록을 돌려준다. 보관함이 잠겨 있으면 아무것도 하지 않는다.
+func (pService *Service) repairKeyCreds() []string {
+	slHosts, errHosts := loadMapArray(pService, "hosts")
+	if errHosts != nil {
+		return nil
+	}
+	mapKeyUsers := map[string]bool{}
+	for _, mapHost := range slHosts {
+		szCred, _ := mapHost["credentialId"].(string)
+		if szAuth, _ := mapHost["authType"].(string); szAuth == "key" && szCred != "" {
+			mapKeyUsers[szCred] = true
+		}
+	}
+	var slRepaired []string
+	for _, meta := range pService.pVault.List() {
+		if meta.M_szKind != "password" || !mapKeyUsers[meta.M_szId] {
+			continue
+		}
+		pBody, errGet := pService.pVault.Get(meta.M_szId)
+		if errGet != nil || pBody == nil || strings.TrimSpace(pBody.M_szPrivateKey) == "" {
+			continue
+		}
+		if _, errSave := pService.pVault.Save(vault.SaveInput{M_szId: meta.M_szId, M_szKind: "key"}); errSave != nil {
+			continue
+		}
+		slRepaired = append(slRepaired, meta.M_szName)
+	}
+	return slRepaired
+}
+
+// repairKeyCredsAndNotify 는 되돌리고, 되돌린 것이 있으면 화면에 안내 토스트를 보낸다.
+func (pService *Service) repairKeyCredsAndNotify() {
+	slNames := pService.repairKeyCreds()
+	if len(slNames) == 0 {
+		return
+	}
+	pService.pRouter.Emit("toast", map[string]any{
+		"kind": "info",
+		"text": i18n.T("be.cred.keyRepaired", "count", strconv.Itoa(len(slNames)), "names", strings.Join(slNames, ", ")),
+	})
+}
--- a/cli-manager-cr/internal/app/app.go
+++ b/cli-manager-cr/internal/app/app.go
@@ -59,6 +59,10 @@
 	pVault.SetOnLockChanged(func(bOpen bool) {
 		pService.pRouter.Emit("vault.changed", bOpen)
 		pService.onVaultLockChanged(bOpen)
+		if bOpen {
+			// 비밀번호 계정으로 잘못 바뀐 SSH 키 계정을 되돌린다 (D172, credrepair.go). 다시 접속하기 전에 한다.
+			pService.repairKeyCredsAndNotify()
+		}
 		if bOpen && pService.pSessions != nil {
 			// 잠금 해제를 기다리던 세션을 곧바로 다시 접속한다 (session.md §4).
 			go pService.pSessions.ResumeUnlockWaiters()
```

`ssh_app.go` 의 diff 에는 D173 의 `afterSshLogin` 위치 옮김도 들어 있다.

### D.5 접속 중 안내 (D173) — Go

```diff
--- a/cli-manager-cr/internal/session/messages.go
+++ b/cli-manager-cr/internal/session/messages.go
@@ -34,6 +34,16 @@
 // notice 는 색이 입혀진 안내 한 줄을 만든다 (줄 끝에 CRLF 를 붙인다).
 func notice(szColor string, szText string) string {
 	return szColor + "● " + szText + G_cszColorReset + "\r\n"
+}
+
+// DialNotice 는 접속 중(Dialer) 안내 한 줄을 터미널에 쓸 모양으로 만든다 (D173).
+// 이미 줄바꿈으로 끝나는 꾸민 글(MsgForwards 등)은 그대로, 아니면 "● " + 정보 색 + 줄바꿈으로 감싼다.
+// 전에는 꾸미지 않은 글이 줄바꿈 없이 그대로 나가, 뒤따르는 서버 출력(CR 로 줄 처음으로 돌아감)이 덮어써 긴 안내가 잘렸다.
+func DialNotice(szText string) string {
+	if szText == "" || strings.HasSuffix(szText, "\n") {
+		return szText
+	}
+	return notice(G_cszColorInfo, szText)
 }
 
 // MsgConnecting 은 접속 시작 안내다 (로컬 제외).
--- a/cli-manager-cr/internal/session/session.go
+++ b/cli-manager-cr/internal/session/session.go
@@ -140,7 +140,7 @@
 		pSession.writeOutput(MsgConnecting(szTitle, szTarget))
 	}
 
-	conn, errDial := pSession.cfg.Dialer(pSession.writeOutput)
+	conn, errDial := pSession.cfg.Dialer(func(szText string) { pSession.writeOutput(DialNotice(szText)) })
 
 	pSession.mtxData.Lock()
 	if iGen == pSession.gen {
```

### D.6 시험 (새 파일 6개)

- `frontend/src/screens/HostEditor.keyfile.test.tsx` — 13개: 파일 이름 함수, 저장된 이름 표시, 이름 없는 저장된 키, 비밀번호 계정 → 키 파일은 "선택된 키 없음", 고르고 저장하면 keyFile, 고친 키는 이름 없음, 그대로 저장하면 유지, `~/.ssh` 에서 찾은 이름 표시·저장, 못 찾음·잠김·이미 있음, 공유 계정 이름 표시·저장, 공유 계정 모를 때 찾기·안내, 전용 모드에서 같은 계정의 다른 서버 이름·안내, 비밀번호로 바꾸면 지움
- `internal/sshconn/keyfind_test.go` — 4개, `internal/app/keymatch_test.go` — 1개, `internal/importer/keyfile_test.go` — 2개, `internal/app/askedpassword_test.go` — 4개, `internal/session/dialnotice_test.go` — 1개

```diff
--- /dev/null
+++ b/cli-manager-cr/frontend/src/screens/HostEditor.keyfile.test.tsx
@@ -0,0 +1,208 @@
+// 서버 편집 > 로그인 > 키 파일: 고른 키 파일의 이름을 보이고 저장한다 (D168, spec/ui/host-editor.md §1.2).
+import { beforeEach, describe, expect, it, vi } from 'vitest';
+import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
+import type { Backend, EventName } from '../ipc/backend';
+import { setBackend } from '../ipc/backend';
+import type { CredMeta, Host, Store } from '../ipc/types';
+import { useApp } from '../state/app';
+import { useUi } from '../state/ui';
+import { useWorkspace } from '../state/workspace';
+import { DEFAULT_SETTINGS } from '../lib/defaults';
+import { keyFileName } from '../lib/hostSave';
+import { HostEditor } from './HostEditor';
+
+const KEY_TEXT = '-----BEGIN OPENSSH PRIVATE KEY-----\nAAAA\n-----END OPENSSH PRIVATE KEY-----\n';
+const KEY_PATH = 'C:\\Users\\kai\\.ssh\\id_ed25519';
+
+function host(id: string, extra: Partial<Host> = {}): Host {
+  return {
+    id, alias: 'web1', groupId: null, protocol: 'ssh', host: 'web1.example', port: 22, username: 'deploy',
+    authType: 'key', tags: [], encoding: 'utf-8', termType: 'xterm-256color', keepaliveSec: 30,
+    forwards: [], sort: 1, ...extra,
+  };
+}
+
+const base = (hosts: Host[]): Store => ({ version: 1, groups: [], hosts, snippets: [], knownHosts: [], settings: { ...DEFAULT_SETTINGS }, layout: undefined });
+
+/** 메모리 저장소 백엔드. [키 파일 선택]은 KEY_PATH 를 고른 것으로, key.matchFile 은 match 를 돌려준다. */
+function testBackend(initial: Store, creds: CredMeta[], match = '') {
+  let store: Store = structuredClone(initial);
+  const calls: { channel: string; args: unknown[] }[] = [];
+  const saved: CredMeta[] = [...creds];
+  const invoke = vi.fn(async (channel: string, args: unknown[] = []) => {
+    calls.push({ channel, args });
+    switch (channel) {
+      case 'store.get': return structuredClone(store);
+      case 'store.patch': store = { ...store, ...(args[0] as object) } as Store; return undefined;
+      case 'cred.list': return saved.map((c) => ({ ...c }));
+      case 'cred.save': {
+        const input = args[0] as { id?: string; name: string; kind: 'password' | 'key'; username?: string };
+        const meta: CredMeta = { id: input.id ?? `c-new-${saved.length + 1}`, name: input.name, kind: input.kind, username: input.username, updatedAt: Date.now() };
+        const i = saved.findIndex((c) => c.id === meta.id);
+        if (i >= 0) saved[i] = meta; else saved.push(meta);
+        return meta;
+      }
+      case 'dialog.readKeyFile': return { path: KEY_PATH, text: KEY_TEXT };
+      case 'key.matchFile': return match;
+      case 'local.shells': return [];
+      case 'local.tmuxAvailable': return false;
+      default: return undefined;
+    }
+  });
+  const backend: Backend = {
+    invoke: invoke as unknown as Backend['invoke'],
+    termInput: () => undefined,
+    termResize: () => undefined,
+    reply: () => undefined,
+    on: (_e: EventName, _h: (...a: unknown[]) => void) => () => undefined,
+  };
+  return { backend, calls, getStore: () => store };
+}
+
+async function open(hosts: Host[], creds: CredMeta[], hostId: string | null, match = '', unlocked = true) {
+  const t = testBackend(base(hosts), creds, match);
+  setBackend(t.backend);
+  useApp.setState({
+    booted: true,
+    store: base(hosts),
+    vault: { initialized: true, unlocked, osUnlockAvailable: false, osUnlockEnabled: false },
+    toasts: [],
+  });
+  await act(async () => { await useApp.getState().refreshStore(); });
+  useUi.getState().openEditor({ kind: 'host', hostId, groupId: null });
+  render(<HostEditor hostId={hostId} groupId={null} />);
+  fireEvent.click(screen.getByRole('tab', { name: '로그인' }));
+  return t;
+}
+
+const status = () => screen.getByTestId('key-file-status').textContent;
+const keyCred: CredMeta = { id: 'c-key', name: 'web1', kind: 'key', username: 'deploy', updatedAt: 1 };
+
+describe('키 파일 이름 표시 (D168)', () => {
+  beforeEach(() => {
+    useUi.setState({ editor: null, dialogs: [], menu: null });
+    useWorkspace.setState({ tabs: [], activeTabId: null, sessions: {}, writers: {} });
+  });
+
+  it('keyFileName: 경로에서 파일 이름만', () => {
+    expect(keyFileName(KEY_PATH)).toBe('id_ed25519');
+    expect(keyFileName('/home/kai/.ssh/web.pem')).toBe('web.pem');
+    expect(keyFileName('plain.ppk')).toBe('plain.ppk');
+  });
+
+  it('저장된 키에 파일 이름이 있으면 그 이름을 보인다', async () => {
+    await open([host('h1', { credentialId: 'c-key', keyFile: 'id_ed25519' })], [keyCred], 'h1');
+    await waitFor(() => expect(status()).toBe('저장된 키 파일: id_ed25519'));
+  });
+
+  it('파일 이름이 기록되지 않은 저장된 키는 전처럼 "저장된 키 사용 중"', async () => {
+    await open([host('h1', { credentialId: 'c-key' })], [keyCred], 'h1');
+    await waitFor(() => expect(status()).toBe('저장된 키 사용 중'));
+  });
+
+  it('비밀번호 계정이 연결된 서버에서 키 파일로 바꾸면 "선택된 키 없음"(저장된 키로 보지 않는다)', async () => {
+    const pw: CredMeta = { id: 'c-pw', name: 'web1', kind: 'password', username: 'deploy', updatedAt: 1 };
+    await open([host('h1', { authType: 'password', credentialId: 'c-pw' })], [pw], 'h1');
+    fireEvent.click(await screen.findByRole('button', { name: '키 파일' }));
+    await waitFor(() => expect(status()).toBe('선택된 키 없음'));
+  });
+
+  it('[키 파일 선택]으로 고르면 파일 이름을 보이고, 저장하면 서버에 keyFile 로 남는다', async () => {
+    const t = await open([host('h1', { credentialId: 'c-key', keyFile: 'old.pem' })], [keyCred], 'h1');
+    fireEvent.click(screen.getByRole('button', { name: '키 파일 선택' }));
+    await waitFor(() => expect(status()).toBe('id_ed25519 (저장하면 적용)'));
+    fireEvent.click(screen.getByRole('button', { name: '저장' }));
+    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
+    const saved = t.getStore().hosts.find((h) => h.id === 'h1');
+    expect(saved?.keyFile).toBe('id_ed25519');
+    expect(t.calls.some((c) => c.channel === 'cred.save' && (c.args[0] as { privateKey?: string }).privateKey === KEY_TEXT.trim())).toBe(true);
+  });
+
+  it('고른 뒤 키 내용을 고치면 "붙여 넣은 키"로 보고 파일 이름을 저장하지 않는다', async () => {
+    const t = await open([host('h1', { credentialId: 'c-key', keyFile: 'old.pem' })], [keyCred], 'h1');
+    fireEvent.click(screen.getByRole('button', { name: '키 파일 선택' }));
+    await waitFor(() => expect(status()).toContain('id_ed25519'));
+    fireEvent.change(screen.getByPlaceholderText('-----BEGIN OPENSSH PRIVATE KEY-----'), { target: { value: KEY_TEXT + 'x' } });
+    expect(status()).toBe('붙여 넣은 키 (저장하면 적용)');
+    fireEvent.click(screen.getByRole('button', { name: '저장' }));
+    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
+    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.keyFile).toBeUndefined();
+  });
+
+  it('키를 바꾸지 않고 저장하면 이름을 그대로 둔다', async () => {
+    const t = await open([host('h1', { credentialId: 'c-key', keyFile: 'id_ed25519' })], [keyCred], 'h1');
+    fireEvent.click(screen.getByRole('button', { name: '저장' }));
+    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
+    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.keyFile).toBe('id_ed25519');
+  });
+
+  it('이름이 없는 저장된 키는 ~/.ssh 에서 같은 키를 찾아 보이고, 저장하면 기록한다 (D169)', async () => {
+    const t = await open([host('h1', { credentialId: 'c-key' })], [keyCred], 'h1', 'id_rsa_msp');
+    await waitFor(() => expect(status()).toBe('저장된 키 파일: id_rsa_msp'));
+    expect(t.calls.some((c) => c.channel === 'key.matchFile' && (c.args as string[])[0] === 'c-key')).toBe(true);
+    fireEvent.click(screen.getByRole('button', { name: '저장' }));
+    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
+    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.keyFile).toBe('id_rsa_msp');
+  });
+
+  it('찾지 못하거나 보관함이 잠겨 있으면 "저장된 키 사용 중", 이름이 있으면 찾지 않는다 (D169)', async () => {
+    const t1 = await open([host('h1', { credentialId: 'c-key' })], [keyCred], 'h1', '');
+    await waitFor(() => expect(t1.calls.some((c) => c.channel === 'key.matchFile')).toBe(true));
+    expect(status()).toBe('저장된 키 사용 중');
+    cleanup();
+    const t2 = await open([host('h1', { credentialId: 'c-key' })], [keyCred], 'h1', 'id_rsa_msp', false);
+    await waitFor(() => expect(status()).toBe('저장된 키 사용 중'));
+    expect(t2.calls.some((c) => c.channel === 'key.matchFile')).toBe(false);
+    cleanup();
+    const t3 = await open([host('h1', { credentialId: 'c-key', keyFile: 'id_ed25519' })], [keyCred], 'h1', 'other');
+    await waitFor(() => expect(status()).toBe('저장된 키 파일: id_ed25519'));
+    expect(t3.calls.some((c) => c.channel === 'key.matchFile')).toBe(false);
+  });
+
+  it('저장된 계정 사용: 고른 키 계정의 파일 이름(다른 서버의 keyFile)을 보이고, 저장하면 이 서버에도 남긴다 (D170)', async () => {
+    const shared: CredMeta = { id: 'c-shared', name: '배포 키', kind: 'key', username: 'deploy', updatedAt: 1 };
+    const t = await open([
+      host('h1', { credentialId: 'c-shared' }),
+      host('h2', { alias: 'web2', credentialId: 'c-shared', keyFile: 'deploy_ed25519' }),
+    ], [shared], 'h1');
+    await waitFor(() => expect(status()).toBe('저장된 키 파일: deploy_ed25519'));
+    expect(t.calls.some((c) => c.channel === 'key.matchFile')).toBe(false);
+    fireEvent.click(screen.getByRole('button', { name: '저장하고 연결' }));
+    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
+    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.keyFile).toBe('deploy_ed25519');
+    expect(t.calls.some((c) => c.channel === 'cred.save')).toBe(false);
+  });
+
+  it('저장된 계정 사용: 이름을 모르면 ~/.ssh 에서 찾고, 그래도 없으면 기록 방법을 안내한다 (D170)', async () => {
+    const shared: CredMeta = { id: 'c-shared', name: '배포 키', kind: 'key', username: 'deploy', updatedAt: 1 };
+    const two = [host('h1', { credentialId: 'c-shared' }), host('h2', { alias: 'web2', credentialId: 'c-shared' })];
+    const t1 = await open(two, [shared], 'h1', 'found_key');
+    await waitFor(() => expect(status()).toBe('저장된 키 파일: found_key'));
+    expect(t1.calls.some((c) => c.channel === 'key.matchFile' && (c.args as string[])[0] === 'c-shared')).toBe(true);
+    cleanup();
+    await open(two, [shared], 'h1', '');
+    await waitFor(() => expect(screen.getByTestId('key-file-hint').textContent).toContain('"이 서버에만 저장"에서 [키 파일 선택]'));
+  });
+
+  it('이 서버 전용: 같은 계정을 쓰는 다른 서버에 이름이 있으면 그 이름, 모르면 안내 (D170)', async () => {
+    await open([
+      host('h1', { credentialId: 'c-key' }),
+      host('h2', { alias: 'web1', credentialId: 'c-key', keyFile: 'msp_key' }),
+    ], [keyCred], 'h1');
+    await waitFor(() => expect(status()).toBe('저장된 키 파일: msp_key'));
+    expect(screen.queryByTestId('key-file-hint')).toBeNull();
+    cleanup();
+    await open([host('h1', { credentialId: 'c-key' })], [keyCred], 'h1', '');
+    await waitFor(() => expect(screen.getByTestId('key-file-hint').textContent).toContain('[키 파일 선택]으로 같은 파일을 고르고 저장하면'));
+    expect(status()).toBe('저장된 키 사용 중');
+  });
+
+  it('인증 방식을 비밀번호로 바꿔 저장하면 keyFile 이 없어진다', async () => {
+    const t = await open([host('h1', { credentialId: 'c-key', keyFile: 'id_ed25519' })], [keyCred], 'h1');
+    fireEvent.click(await screen.findByRole('button', { name: '비밀번호' }));
+    fireEvent.change(screen.getByPlaceholderText(/비밀번호|••/), { target: { value: 'pw' } });
+    fireEvent.click(screen.getByRole('button', { name: '저장' }));
+    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
+    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.keyFile).toBeUndefined();
+  });
+});
--- /dev/null
+++ b/cli-manager-cr/internal/sshconn/keyfind_test.go
@@ -0,0 +1,93 @@
+package sshconn
+
+import (
+	"encoding/pem"
+	"os"
+	"path/filepath"
+	"strings"
+	"testing"
+
+	"golang.org/x/crypto/ssh"
+)
+
+// writeFiles 는 시험 폴더에 파일들을 만든다.
+func writeFiles(t *testing.T, mapFiles map[string]string) string {
+	t.Helper()
+	szDir := t.TempDir()
+	for szName, szText := range mapFiles {
+		if errWrite := os.WriteFile(filepath.Join(szDir, szName), []byte(szText), 0o600); errWrite != nil {
+			t.Fatal(errWrite)
+		}
+	}
+	return szDir
+}
+
+func newKey(t *testing.T, szPassphrase string) GeneratedKey {
+	t.Helper()
+	key, errGen := GenerateKey(G_cszKeyEd25519, 0, "kai@pc", szPassphrase)
+	if errGen != nil {
+		t.Fatal(errGen)
+	}
+	return key
+}
+
+// ① 내용이 같은 파일 (줄바꿈이 CRLF 여도). config·known_hosts 등은 보지 않는다.
+func TestFindKeyFileSameText(t *testing.T) {
+	key := newKey(t, "")
+	other := newKey(t, "")
+	szDir := writeFiles(t, map[string]string{
+		"config":         key.PrivateKey, // 이름 순으로 먼저 오지만 키가 아닌 이름이라 건너뛴다
+		"a_other":        other.PrivateKey,
+		"id_ed25519":     strings.ReplaceAll(key.PrivateKey, "\n", "\r\n"),
+		"id_ed25519.pub": key.PublicKey + "\n",
+	})
+	if szGot := FindKeyFile(szDir, key.PrivateKey, ""); szGot != "id_ed25519" {
+		t.Fatalf("= %q, id_ed25519 를 기대", szGot)
+	}
+}
+
+// ② 형식이 달라도(볼트는 암호 건 OpenSSH, 파일은 암호 없는 같은 키) 지문이 같으면 그 파일.
+func TestFindKeyFileByFingerprint(t *testing.T) {
+	key := newKey(t, "pp")
+	raw, errRaw := ssh.ParseRawPrivateKeyWithPassphrase([]byte(key.PrivateKey), []byte("pp"))
+	if errRaw != nil {
+		t.Fatal(errRaw)
+	}
+	block, errMarshal := ssh.MarshalPrivateKey(raw, "")
+	if errMarshal != nil {
+		t.Fatal(errMarshal)
+	}
+	szPlain := string(pem.EncodeToMemory(block))
+	szDir := writeFiles(t, map[string]string{"prod.pem": szPlain, "zz_other": newKey(t, "").PrivateKey})
+	if szGot := FindKeyFile(szDir, key.PrivateKey, "pp"); szGot != "prod.pem" {
+		t.Fatalf("= %q, prod.pem 을 기대", szGot)
+	}
+}
+
+// ③ 개인 키 파일을 읽지 못해도 지문이 같은 .pub 이 있으면 그 짝 파일 이름. 짝이 없으면 찾지 못함.
+func TestFindKeyFileByPubPair(t *testing.T) {
+	key := newKey(t, "")
+	szDir := writeFiles(t, map[string]string{"work": "읽을 수 없는 형식", "work.pub": key.PublicKey + "\n", "lonely.pub": key.PublicKey})
+	if szGot := FindKeyFile(szDir, key.PrivateKey, ""); szGot != "work" {
+		t.Fatalf("= %q, work 를 기대", szGot)
+	}
+	szOnlyPub := writeFiles(t, map[string]string{"lonely.pub": key.PublicKey})
+	if szGot := FindKeyFile(szOnlyPub, key.PrivateKey, ""); szGot != "" {
+		t.Fatalf("짝 파일이 없으면 \"\": %q", szGot)
+	}
+}
+
+// 같은 키가 없거나, 폴더가 없거나, 키가 비면 "".
+func TestFindKeyFileNone(t *testing.T) {
+	key := newKey(t, "")
+	szDir := writeFiles(t, map[string]string{"other": newKey(t, "").PrivateKey, "big": strings.Repeat("x", g_ciKeyFileMax+1)})
+	for _, tc := range []struct{ dir, key string }{
+		{szDir, key.PrivateKey},
+		{filepath.Join(szDir, "없는 폴더"), key.PrivateKey},
+		{szDir, "  "},
+	} {
+		if szGot := FindKeyFile(tc.dir, tc.key, ""); szGot != "" {
+			t.Errorf("%q: = %q, \"\" 를 기대", tc.dir, szGot)
+		}
+	}
+}
--- /dev/null
+++ b/cli-manager-cr/internal/app/keymatch_test.go
@@ -0,0 +1,60 @@
+package app
+
+import (
+	"encoding/json"
+	"os"
+	"path/filepath"
+	"testing"
+
+	"dariterm/internal/sshconn"
+)
+
+// key.matchFile 의 본체: 보관함 키 계정의 키와 같은 파일 이름, 비밀번호 계정은 "", 잠기면 오류 (D169).
+func TestMatchKeyFile(t *testing.T) {
+	pService, errNew := NewService(t.TempDir(), nil)
+	if errNew != nil {
+		t.Fatal(errNew)
+	}
+	pRouter := pService.Router()
+	if _, errSetup := pRouter.Invoke("vault.setup", `["correct-horse-1"]`); errSetup != nil {
+		t.Fatal(errSetup)
+	}
+	key, errGen := sshconn.GenerateKey("ed25519", 0, "kai@pc", "")
+	if errGen != nil {
+		t.Fatal(errGen)
+	}
+	bInput, _ := json.Marshal([]any{map[string]any{"name": "web1", "kind": "key", "privateKey": key.PrivateKey}})
+	szSaved, errSave := pRouter.Invoke("cred.save", string(bInput))
+	if errSave != nil {
+		t.Fatal(errSave)
+	}
+	var cred struct{ Id string }
+	_ = json.Unmarshal([]byte(szSaved), &cred)
+
+	szDir := t.TempDir()
+	if errWrite := os.WriteFile(filepath.Join(szDir, "id_web"), []byte(key.PrivateKey), 0o600); errWrite != nil {
+		t.Fatal(errWrite)
+	}
+	if szName, errMatch := pService.matchKeyFile(cred.Id, szDir); errMatch != nil || szName != "id_web" {
+		t.Fatalf("= %q %v, id_web 을 기대", szName, errMatch)
+	}
+
+	szPw, _ := pRouter.Invoke("cred.save", `[{"name":"pw","kind":"password","password":"x"}]`)
+	var pw struct{ Id string }
+	_ = json.Unmarshal([]byte(szPw), &pw)
+	if szName, errMatch := pService.matchKeyFile(pw.Id, szDir); errMatch != nil || szName != "" {
+		t.Fatalf("비밀번호 계정은 \"\": %q %v", szName, errMatch)
+	}
+
+	// 채널도 같은 결과(실제 ~/.ssh 를 보므로 값은 따지지 않고 오류만 본다).
+	if _, errInvoke := pRouter.Invoke("key.matchFile", `["`+cred.Id+`"]`); errInvoke != nil {
+		t.Fatalf("key.matchFile: %v", errInvoke)
+	}
+
+	if _, errLock := pRouter.Invoke("vault.lock", `[]`); errLock != nil {
+		t.Fatal(errLock)
+	}
+	if _, errMatch := pService.matchKeyFile(cred.Id, szDir); errMatch == nil {
+		t.Fatal("잠긴 보관함에서는 오류여야 한다")
+	}
+}
--- /dev/null
+++ b/cli-manager-cr/internal/importer/keyfile_test.go
@@ -0,0 +1,54 @@
+package importer
+
+import (
+	"os"
+	"path/filepath"
+	"testing"
+)
+
+// 가져오기가 키를 볼트에 넣으면 서버에 그 키 파일의 이름(경로 없이)을 keyFile 로 남긴다 (D168).
+// 키를 넣지 못했으면(파일 없음·볼트 잠김) keyFile 을 두지 않는다.
+func TestApplyRecordsKeyFileName(t *testing.T) {
+	dir := t.TempDir()
+	szKeyPath := filepath.Join(dir, "id_ed25519")
+	if errWrite := os.WriteFile(szKeyPath, []byte("KEYDATA"), 0o600); errWrite != nil {
+		t.Fatal(errWrite)
+	}
+	slCands := []Candidate{
+		{M_szName: "ok", M_host: HostDraft{M_szProtocol: "ssh", M_szHost: "10.0.0.1", M_szAuthType: "key"}, M_szKeyFile: szKeyPath},
+		{M_szName: "missing", M_host: HostDraft{M_szProtocol: "ssh", M_szHost: "10.0.0.2", M_szAuthType: "key"}, M_szKeyFile: filepath.Join(dir, "nope.pem")},
+	}
+	out, errApply := ApplyCandidates(slCands, "", nil, nil, &fakeKeys{bOpen: true})
+	if errApply != nil {
+		t.Fatal(errApply)
+	}
+	if out.Hosts[0]["keyFile"] != "id_ed25519" {
+		t.Fatalf("keyFile = %v, id_ed25519 를 기대", out.Hosts[0]["keyFile"])
+	}
+	if _, bHas := out.Hosts[1]["keyFile"]; bHas {
+		t.Fatalf("키를 읽지 못한 서버에는 keyFile 이 없어야 한다: %v", out.Hosts[1]["keyFile"])
+	}
+
+	outLocked, errLocked := ApplyCandidates(slCands[:1], "", nil, nil, &fakeKeys{bOpen: false})
+	if errLocked != nil {
+		t.Fatal(errLocked)
+	}
+	if _, bHas := outLocked.Hosts[0]["keyFile"]; bHas {
+		t.Fatalf("볼트가 잠겨 키를 넣지 못하면 keyFile 이 없어야 한다: %v", outLocked.Hosts[0]["keyFile"])
+	}
+}
+
+// keyFileBase 는 Windows·유닉스 경로 모두에서 파일 이름만 남긴다.
+func TestKeyFileBase(t *testing.T) {
+	for _, tc := range []struct{ in, want string }{
+		{`C:\Users\kai\.ssh\id_rsa`, "id_rsa"},
+		{"/home/kai/.ssh/web.pem", "web.pem"},
+		{`D:\keys/mixed\prod.ppk`, "prod.ppk"},
+		{"plain.pem", "plain.pem"},
+		{"", ""},
+	} {
+		if szGot := keyFileBase(tc.in); szGot != tc.want {
+			t.Errorf("%q → %q, %q 를 기대", tc.in, szGot, tc.want)
+		}
+	}
+}
--- /dev/null
+++ b/cli-manager-cr/internal/app/askedpassword_test.go
@@ -0,0 +1,165 @@
+package app
+
+import (
+	"strings"
+	"testing"
+
+	"dariterm/internal/i18n"
+	"dariterm/internal/vault"
+)
+
+// 시험용: 보관함을 연 서비스와 서버 목록.
+func askedService(t *testing.T, slHosts []map[string]any) *Service {
+	t.Helper()
+	pService, errNew := NewService(t.TempDir(), nil)
+	if errNew != nil {
+		t.Fatal(errNew)
+	}
+	if _, errSetup := pService.Router().Invoke("vault.setup", `["correct-horse-1"]`); errSetup != nil {
+		t.Fatal(errSetup)
+	}
+	if errPatch := pService.pStore.Patch(map[string]any{"hosts": slHosts}); errPatch != nil {
+		t.Fatal(errPatch)
+	}
+	return pService
+}
+
+func saveCred(t *testing.T, pService *Service, input vault.SaveInput) vault.CredMeta {
+	t.Helper()
+	meta, errSave := pService.pVault.Save(input)
+	if errSave != nil {
+		t.Fatal(errSave)
+	}
+	return meta
+}
+
+func metaOf(pService *Service, szId string) (vault.CredMeta, bool) {
+	for _, meta := range pService.pVault.List() {
+		if meta.M_szId == szId {
+			return meta, true
+		}
+	}
+	return vault.CredMeta{}, false
+}
+
+func hostField(t *testing.T, pService *Service, szId string, szKey string) any {
+	t.Helper()
+	slHosts, _ := loadMapArray(pService, "hosts")
+	for _, mapHost := range slHosts {
+		if mapHost["id"] == szId {
+			return mapHost[szKey]
+		}
+	}
+	t.Fatalf("서버 %s 없음", szId)
+	return nil
+}
+
+func sp(sz string) *string { return &sz }
+
+// 키 계정이 연결된 서버: 물은 비밀번호를 저장하지 않고 키 계정·서버 설정을 그대로 둔다 (D172).
+func TestAskedPasswordKeepsKeyAccount(t *testing.T) {
+	pService := askedService(t, nil)
+	key := saveCred(t, pService, vault.SaveInput{M_szName: "공통 키", M_szKind: "key", M_pszPrivateKey: sp("-----BEGIN OPENSSH PRIVATE KEY-----\nAAAA\n-----END OPENSSH PRIVATE KEY-----")})
+	_ = pService.pStore.Patch(map[string]any{"hosts": []map[string]any{
+		{"id": "h1", "alias": "web1", "authType": "key", "credentialId": key.M_szId, "username": "kai"},
+		{"id": "h2", "alias": "web2", "authType": "key", "credentialId": key.M_szId, "username": "kai"},
+	}})
+	szNotice := pService.saveAskedPassword(hostRecord{M_szId: "h1", M_szAlias: "web1", M_szAuthType: "key", M_szCredentialId: key.M_szId, M_szUsername: "kai"}, "kai", "pw1")
+	if !strings.Contains(szNotice, "공통 키") || szNotice == i18n.T("be.ssh.pwSaved") {
+		t.Fatalf("안내 = %q", szNotice)
+	}
+	if meta, bOk := metaOf(pService, key.M_szId); !bOk || meta.M_szKind != "key" || meta.M_szName != "공통 키" {
+		t.Fatalf("키 계정이 바뀌었다: %+v", meta)
+	}
+	if len(pService.pVault.List()) != 1 {
+		t.Fatalf("계정이 새로 생기면 안 된다: %d", len(pService.pVault.List()))
+	}
+	if hostField(t, pService, "h1", "credentialId") != key.M_szId || hostField(t, pService, "h1", "authType") != "key" {
+		t.Fatal("서버 설정이 바뀌었다")
+	}
+}
+
+// 여러 서버가 함께 쓰는 비밀번호 계정: 공통 계정은 그대로, 이 서버에만 새 계정을 연결한다 (D172).
+func TestAskedPasswordKeepsSharedPassword(t *testing.T) {
+	pService := askedService(t, nil)
+	shared := saveCred(t, pService, vault.SaveInput{M_szName: "배포 계정", M_szKind: "password", M_pszUsername: sp("deploy"), M_pszPassword: sp("common-pw")})
+	_ = pService.pStore.Patch(map[string]any{"hosts": []map[string]any{
+		{"id": "h1", "alias": "web1", "authType": "password", "credentialId": shared.M_szId, "username": "deploy"},
+		{"id": "h2", "alias": "web2", "authType": "password", "credentialId": shared.M_szId, "username": "deploy"},
+	}})
+	szNotice := pService.saveAskedPassword(hostRecord{M_szId: "h1", M_szAlias: "web1", M_szAuthType: "password", M_szCredentialId: shared.M_szId, M_szUsername: "deploy"}, "deploy", "web1-pw")
+	if !strings.Contains(szNotice, "배포 계정") {
+		t.Fatalf("안내 = %q", szNotice)
+	}
+	if body, _ := pService.pVault.Get(shared.M_szId); body == nil || body.M_szPassword != "common-pw" {
+		t.Fatal("공통 계정의 비밀번호가 바뀌었다")
+	}
+	if meta, _ := metaOf(pService, shared.M_szId); meta.M_szName != "배포 계정" {
+		t.Fatalf("공통 계정 이름이 바뀌었다: %q", meta.M_szName)
+	}
+	szNew, _ := hostField(t, pService, "h1", "credentialId").(string)
+	if szNew == "" || szNew == shared.M_szId {
+		t.Fatalf("h1 은 새 계정이어야 한다: %q", szNew)
+	}
+	if body, _ := pService.pVault.Get(szNew); body == nil || body.M_szPassword != "web1-pw" {
+		t.Fatal("새 계정에 비밀번호가 없다")
+	}
+	if hostField(t, pService, "h2", "credentialId") != shared.M_szId {
+		t.Fatal("다른 서버의 계정이 바뀌었다")
+	}
+}
+
+// 이 서버만 쓰는 비밀번호 계정은 그 계정을 갱신하고, 계정이 없던 키 서버는 새 비밀번호 계정 + 인증 password 로 (전과 같음).
+func TestAskedPasswordOwnAccount(t *testing.T) {
+	pService := askedService(t, nil)
+	own := saveCred(t, pService, vault.SaveInput{M_szName: "web1", M_szKind: "password", M_pszPassword: sp("old")})
+	_ = pService.pStore.Patch(map[string]any{"hosts": []map[string]any{
+		{"id": "h1", "alias": "web1", "authType": "password", "credentialId": own.M_szId},
+		{"id": "h3", "alias": "web3", "authType": "key", "credentialId": nil},
+	}})
+	if szNotice := pService.saveAskedPassword(hostRecord{M_szId: "h1", M_szAlias: "web1", M_szAuthType: "password", M_szCredentialId: own.M_szId}, "kai", "new"); szNotice != i18n.T("be.ssh.pwSaved") {
+		t.Fatalf("안내 = %q", szNotice)
+	}
+	if body, _ := pService.pVault.Get(own.M_szId); body == nil || body.M_szPassword != "new" || hostField(t, pService, "h1", "credentialId") != own.M_szId {
+		t.Fatal("자기 계정을 갱신해야 한다")
+	}
+	pService.saveAskedPassword(hostRecord{M_szId: "h3", M_szAlias: "web3", M_szAuthType: "key"}, "kai", "pw3")
+	if hostField(t, pService, "h3", "authType") != "password" || hostField(t, pService, "h3", "credentialId") == nil {
+		t.Fatal("계정 없던 서버는 새 계정 + password")
+	}
+}
+
+// 전 버전이 망가뜨린 키 계정(kind=password, 개인 키 있음, 키 인증 서버가 씀)은 보관함을 열 때 key 로 되돌린다.
+// 키에서 비밀번호로 바꾼 서버의 계정(개인 키가 남아 있어도 서버 인증 password)은 건드리지 않는다.
+func TestRepairKeyCredsOnUnlock(t *testing.T) {
+	pService := askedService(t, nil)
+	szKey := "-----BEGIN OPENSSH PRIVATE KEY-----\nAAAA\n-----END OPENSSH PRIVATE KEY-----"
+	broken := saveCred(t, pService, vault.SaveInput{M_szName: "키 A", M_szKind: "key", M_pszPrivateKey: sp(szKey)})
+	// 전 버전의 동작을 흉내 낸다: 같은 id 로 kind=password, 이름=별칭, 비밀번호 저장.
+	saveCred(t, pService, vault.SaveInput{M_szId: broken.M_szId, M_szName: "DC1_MSD02(224)", M_szKind: "password", M_pszPassword: sp("pw")})
+	switched := saveCred(t, pService, vault.SaveInput{M_szName: "web9", M_szKind: "key", M_pszPrivateKey: sp(szKey)})
+	saveCred(t, pService, vault.SaveInput{M_szId: switched.M_szId, M_szKind: "password", M_pszPassword: sp("pw9")})
+	_ = pService.pStore.Patch(map[string]any{"hosts": []map[string]any{
+		{"id": "h1", "alias": "DC1_MSD02(224)", "authType": "key", "credentialId": broken.M_szId},
+		{"id": "h9", "alias": "web9", "authType": "password", "credentialId": switched.M_szId},
+	}})
+	pRouter := pService.Router()
+	if _, errLock := pRouter.Invoke("vault.lock", `[]`); errLock != nil {
+		t.Fatal(errLock)
+	}
+	if szOk, errUnlock := pRouter.Invoke("vault.unlock", `["correct-horse-1"]`); errUnlock != nil || szOk != "true" {
+		t.Fatalf("잠금 해제: %s %v", szOk, errUnlock)
+	}
+	if meta, _ := metaOf(pService, broken.M_szId); meta.M_szKind != "key" || meta.M_szName != "DC1_MSD02(224)" {
+		t.Fatalf("망가진 키 계정이 되돌려져야 한다: %+v", meta)
+	}
+	if body, _ := pService.pVault.Get(broken.M_szId); body == nil || body.M_szPrivateKey != szKey {
+		t.Fatal("개인 키가 그대로여야 한다")
+	}
+	if meta, _ := metaOf(pService, switched.M_szId); meta.M_szKind != "password" {
+		t.Fatalf("서버가 password 로 쓰는 계정은 그대로여야 한다: %+v", meta)
+	}
+	if slAgain := pService.repairKeyCreds(); len(slAgain) != 0 {
+		t.Fatalf("두 번째는 할 일이 없어야 한다: %v", slAgain)
+	}
+}
--- /dev/null
+++ b/cli-manager-cr/internal/session/dialnotice_test.go
@@ -0,0 +1,22 @@
+package session
+
+import (
+	"strings"
+	"testing"
+)
+
+// 접속 중 안내는 줄바꿈으로 끝나게 감싸고, 이미 꾸민 여러 줄 글은 그대로 둔다 (D173).
+// 전에는 꾸미지 않은 글이 줄바꿈 없이 나가, 뒤따르는 서버 출력이 같은 줄을 덮어써 긴 안내가 잘렸다.
+func TestDialNotice(t *testing.T) {
+	szGot := DialNotice("이 서버는 SSH 키 계정을 씁니다")
+	if !strings.HasPrefix(szGot, G_cszColorInfo+"● ") || !strings.HasSuffix(szGot, "\r\n") || !strings.Contains(szGot, "이 서버는 SSH 키 계정을 씁니다") {
+		t.Fatalf("감싼 안내 = %q", szGot)
+	}
+	szBlock := MsgForwards([]ForwardInfo{{M_szType: "L", M_szBind: "127.0.0.1:8080", M_szDest: "db:5432"}})
+	if szSame := DialNotice(szBlock); szSame != szBlock {
+		t.Fatalf("꾸민 글은 그대로여야 한다: %q", szSame)
+	}
+	if DialNotice("") != "" {
+		t.Fatal("빈 글은 빈 글")
+	}
+}
```

### D.7 문구 — `locales/<언어>.json` 10개 (B.7 과 같음)

`host.keySavedName`·`host.keyPicked`·`host.keyPasted`·`host.keyOwnUnknown`·`host.keySharedUnknown` 은 `"host.keyInUse"` 줄 다음에, `be.ssh.pwNotSavedKey`·`be.ssh.pwSavedOwn`·`be.ssh.pwOwnName`·`be.cred.keyRepaired` 는 `"be.ssh.pwSaved"` 줄 다음에.

```diff
--- a/cli-manager-cr/locales/ko.json
+++ b/cli-manager-cr/locales/ko.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "저장된 비밀번호가 있습니다. 바꾸려면 새로 입력하세요.",
   "host.pwEmptyHelp": "비워 두면 처음 연결할 때 묻고, 저장 여부를 선택할 수 있습니다.",
   "host.keyInUse": "저장된 키 사용 중",
+  "host.keySavedName": "저장된 키 파일: {name}",
+  "host.keyPicked": "{name} (저장하면 적용)",
+  "host.keyPasted": "붙여 넣은 키 (저장하면 적용)",
+  "host.keyOwnUnknown": "파일 이름이 기록되지 않은 키입니다. [키 파일 선택]으로 같은 파일을 고르고 저장하면 다음부터 이름이 보입니다.",
+  "host.keySharedUnknown": "이 계정의 키 파일 이름이 기록되지 않았습니다. \"이 서버에만 저장\"에서 [키 파일 선택]으로 같은 파일을 고르고 저장하면 기록됩니다.",
   "host.keyPaste": "또는 키 내용 붙여넣기",
   "host.keyPasteHelp": "OpenSSH, PEM, PuTTY PPK(v2·v3) 지원. 키 내용은 암호화되어 저장됩니다.",
   "host.agentNote": "Windows에서는 OpenSSH 에이전트와 Pageant를, 그 외에는 SSH_AUTH_SOCK 에이전트를 사용합니다. 에이전트 인증이 실패하면 비밀번호를 묻습니다.",
@@ -806,6 +811,10 @@
   "be.jump.title": "{alias} 경유 서버",
   "be.jump.notFound": "경유 서버를 찾을 수 없습니다",
   "be.ssh.pwSaved": "비밀번호를 암호화해 저장했습니다",
+  "be.ssh.pwNotSavedKey": "이 서버는 SSH 키 계정 \"{name}\"을(를) 씁니다. 공통 계정을 지키려고 비밀번호는 저장하지 않았습니다 — 우클릭 > 공개 키를 이 서버에 등록… 으로 키를 등록하면 다음부터 묻지 않습니다",
+  "be.ssh.pwSavedOwn": "공통 계정 \"{name}\"은(는) 그대로 두고, 이 서버 전용 비밀번호를 암호화해 저장했습니다",
+  "be.ssh.pwOwnName": "{alias} 비밀번호",
+  "be.cred.keyRepaired": "비밀번호 계정으로 잘못 바뀐 SSH 키 계정 {count}개를 되돌렸습니다: {names}. 설정 > 보안에서 [이름]으로 이름을 바꿀 수 있습니다",
   "be.ssh.agentFwdNoAgent": "에이전트 전달: 이 PC에서 실행 중인 SSH 에이전트가 없어 전달하지 않습니다",
   "be.ssh.agentFwdRefused": "에이전트 전달을 켜지 못했습니다: {error}",
   "be.dlg.saveBackup": "백업 저장",
--- a/cli-manager-cr/locales/en.json
+++ b/cli-manager-cr/locales/en.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "A password is saved. Type a new one to change it.",
   "host.pwEmptyHelp": "Leave empty to be asked on first connection, where you can choose to save it.",
   "host.keyInUse": "Using saved key",
+  "host.keySavedName": "Saved key file: {name}",
+  "host.keyPicked": "{name} (applied when you save)",
+  "host.keyPasted": "Pasted key (applied when you save)",
+  "host.keyOwnUnknown": "The file name of this key was not recorded. Pick the same file with [Choose key file] and save to show it from now on.",
+  "host.keySharedUnknown": "The key file name of this account was not recorded. Pick the same file with [Choose key file] under \"Save for this server only\" and save to record it.",
   "host.keyPaste": "Or paste the key contents",
   "host.keyPasteHelp": "Supports OpenSSH, PEM and PuTTY PPK (v2 and v3). Key contents are stored encrypted.",
   "host.agentNote": "Uses the OpenSSH agent and Pageant on Windows, and the SSH_AUTH_SOCK agent elsewhere. If agent authentication fails, you are asked for a password.",
@@ -806,6 +811,10 @@
   "be.jump.title": "{alias} jump server",
   "be.jump.notFound": "Jump server not found",
   "be.ssh.pwSaved": "Password saved encrypted",
+  "be.ssh.pwNotSavedKey": "This server uses the SSH key account \"{name}\". The password was not saved, to keep the shared account — use right-click > Add public key to this server… so it will not ask next time",
+  "be.ssh.pwSavedOwn": "Kept the shared account \"{name}\" and saved an encrypted password for this server only",
+  "be.ssh.pwOwnName": "{alias} password",
+  "be.cred.keyRepaired": "Restored {count} SSH key account(s) that had been changed into password accounts: {names}. You can rename them with [Rename] in Settings > Security",
   "be.ssh.agentFwdNoAgent": "Agent forwarding: no SSH agent is running on this PC, so nothing is forwarded",
   "be.ssh.agentFwdRefused": "Agent forwarding could not be enabled: {error}",
   "be.dlg.saveBackup": "Save backup",
--- a/cli-manager-cr/locales/ja.json
+++ b/cli-manager-cr/locales/ja.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "パスワードが保存されています。変更するには新しく入力してください。",
   "host.pwEmptyHelp": "空にすると初回接続時に尋ね、保存するかを選べます。",
   "host.keyInUse": "保存済みのキーを使用中",
+  "host.keySavedName": "保存済みのキーファイル: {name}",
+  "host.keyPicked": "{name} (保存すると適用)",
+  "host.keyPasted": "貼り付けたキー (保存すると適用)",
+  "host.keyOwnUnknown": "ファイル名が記録されていないキーです。[キーファイルを選択] で同じファイルを選んで保存すると、次から名前が表示されます。",
+  "host.keySharedUnknown": "このアカウントのキーファイル名は記録されていません。「このサーバーにのみ保存」で [キーファイルを選択] から同じファイルを選んで保存すると記録されます。",
   "host.keyPaste": "またはキーの内容を貼り付け",
   "host.keyPasteHelp": "OpenSSH、PEM、PuTTY PPK（v2・v3）に対応。キーの内容は暗号化して保存されます。",
   "host.agentNote": "Windows では OpenSSH エージェントと Pageant を、それ以外では SSH_AUTH_SOCK のエージェントを使用します。エージェント認証に失敗するとパスワードを尋ねます。",
@@ -806,6 +811,10 @@
   "be.jump.title": "{alias} の踏み台サーバー",
   "be.jump.notFound": "踏み台サーバーが見つかりません",
   "be.ssh.pwSaved": "パスワードを暗号化して保存しました",
+  "be.ssh.pwNotSavedKey": "このサーバーは SSH キーアカウント「{name}」を使います。共通アカウントを守るため、パスワードは保存しませんでした — 右クリック > 公開キーをこのサーバーに登録… でキーを登録すると次から聞かれません",
+  "be.ssh.pwSavedOwn": "共通アカウント「{name}」はそのままにし、このサーバー専用のパスワードを暗号化して保存しました",
+  "be.ssh.pwOwnName": "{alias} パスワード",
+  "be.cred.keyRepaired": "パスワードアカウントに誤って変わった SSH キーアカウント {count} 件を元に戻しました: {names}。設定 > セキュリティの [名前] で名前を変えられます",
   "be.ssh.agentFwdNoAgent": "エージェント転送: この PC で SSH エージェントが動作していないため転送しません",
   "be.ssh.agentFwdRefused": "エージェント転送を有効にできませんでした: {error}",
   "be.dlg.saveBackup": "バックアップの保存",
--- a/cli-manager-cr/locales/zh.json
+++ b/cli-manager-cr/locales/zh.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "已保存密码。如需更改请重新输入。",
   "host.pwEmptyHelp": "留空则首次连接时询问，并可选择是否保存。",
   "host.keyInUse": "正在使用已保存的密钥",
+  "host.keySavedName": "已保存的密钥文件：{name}",
+  "host.keyPicked": "{name}（保存后生效）",
+  "host.keyPasted": "粘贴的密钥（保存后生效）",
+  "host.keyOwnUnknown": "此密钥未记录文件名。用 [选择密钥文件] 选择同一文件并保存后，下次即可显示名称。",
+  "host.keySharedUnknown": "此账户的密钥文件名未记录。在“仅为此服务器保存”中用 [选择密钥文件] 选择同一文件并保存即可记录。",
   "host.keyPaste": "或粘贴密钥内容",
   "host.keyPasteHelp": "支持 OpenSSH、PEM、PuTTY PPK（v2、v3）。密钥内容将加密保存。",
   "host.agentNote": "在 Windows 上使用 OpenSSH 代理和 Pageant，在其他系统上使用 SSH_AUTH_SOCK 代理。代理认证失败时会询问密码。",
@@ -806,6 +811,10 @@
   "be.jump.title": "{alias} 跳板服务器",
   "be.jump.notFound": "找不到跳板服务器",
   "be.ssh.pwSaved": "已加密保存密码",
+  "be.ssh.pwNotSavedKey": "此服务器使用 SSH 密钥账户“{name}”。为保护公共账户，未保存密码 — 右键 > 将公钥添加到此服务器… 注册密钥后下次不再询问",
+  "be.ssh.pwSavedOwn": "保留公共账户“{name}”不变，已为此服务器单独加密保存密码",
+  "be.ssh.pwOwnName": "{alias} 密码",
+  "be.cred.keyRepaired": "已恢复 {count} 个被误改为密码账户的 SSH 密钥账户：{names}。可在 设置 > 安全 中用 [重命名] 重命名",
   "be.ssh.agentFwdNoAgent": "代理转发：本机没有正在运行的 SSH 代理，未进行转发",
   "be.ssh.agentFwdRefused": "无法启用代理转发：{error}",
   "be.dlg.saveBackup": "保存备份",
--- a/cli-manager-cr/locales/tw.json
+++ b/cli-manager-cr/locales/tw.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "已儲存密碼。如需變更請重新輸入。",
   "host.pwEmptyHelp": "留空則首次連線時詢問，並可選擇是否儲存。",
   "host.keyInUse": "正在使用已儲存的金鑰",
+  "host.keySavedName": "已儲存的金鑰檔案：{name}",
+  "host.keyPicked": "{name}（儲存後生效）",
+  "host.keyPasted": "貼上的金鑰（儲存後生效）",
+  "host.keyOwnUnknown": "此金鑰未記錄檔名。用 [選擇金鑰檔] 選擇同一個檔案並儲存後，下次即可顯示名稱。",
+  "host.keySharedUnknown": "此帳戶的金鑰檔名未記錄。在「僅為此伺服器儲存」中用 [選擇金鑰檔] 選擇同一個檔案並儲存即可記錄。",
   "host.keyPaste": "或貼上金鑰內容",
   "host.keyPasteHelp": "支援 OpenSSH、PEM、PuTTY PPK（v2、v3）。金鑰內容將加密儲存。",
   "host.agentNote": "在 Windows 上使用 OpenSSH 代理程式和 Pageant，在其他系統上使用 SSH_AUTH_SOCK 代理程式。代理程式驗證失敗時會詢問密碼。",
@@ -806,6 +811,10 @@
   "be.jump.title": "{alias} 跳板伺服器",
   "be.jump.notFound": "找不到跳板伺服器",
   "be.ssh.pwSaved": "已加密儲存密碼",
+  "be.ssh.pwNotSavedKey": "此伺服器使用 SSH 金鑰帳戶「{name}」。為保護共用帳戶，未儲存密碼 — 右鍵 > 將公開金鑰新增到此伺服器… 註冊金鑰後下次不再詢問",
+  "be.ssh.pwSavedOwn": "保留共用帳戶「{name}」不變，已為此伺服器單獨加密儲存密碼",
+  "be.ssh.pwOwnName": "{alias} 密碼",
+  "be.cred.keyRepaired": "已還原 {count} 個被誤改為密碼帳戶的 SSH 金鑰帳戶：{names}。可在 設定 > 安全性 中用 [重新命名] 重新命名",
   "be.ssh.agentFwdNoAgent": "代理程式轉送：本機沒有執行中的 SSH 代理程式，未進行轉送",
   "be.ssh.agentFwdRefused": "無法啟用代理程式轉送：{error}",
   "be.dlg.saveBackup": "儲存備份",
--- a/cli-manager-cr/locales/de.json
+++ b/cli-manager-cr/locales/de.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "Ein Passwort ist gespeichert. Zum Ändern neu eingeben.",
   "host.pwEmptyHelp": "Leer lassen: beim ersten Verbinden wird gefragt, Speichern ist wählbar.",
   "host.keyInUse": "Gespeicherter Schlüssel wird verwendet",
+  "host.keySavedName": "Gespeicherte Schlüsseldatei: {name}",
+  "host.keyPicked": "{name} (wird beim Speichern übernommen)",
+  "host.keyPasted": "Eingefügter Schlüssel (wird beim Speichern übernommen)",
+  "host.keyOwnUnknown": "Der Dateiname dieses Schlüssels wurde nicht gespeichert. Wählen Sie dieselbe Datei mit [Schlüsseldatei wählen] und speichern Sie, dann wird er angezeigt.",
+  "host.keySharedUnknown": "Der Schlüsseldateiname dieses Kontos wurde nicht gespeichert. Wählen Sie unter „Nur für diesen Server“ dieselbe Datei mit [Schlüsseldatei wählen] und speichern Sie, um ihn zu speichern.",
   "host.keyPaste": "Oder Schlüsselinhalt einfügen",
   "host.keyPasteHelp": "Unterstützt OpenSSH, PEM und PuTTY PPK (v2 und v3). Der Schlüsselinhalt wird verschlüsselt gespeichert.",
   "host.agentNote": "Verwendet unter Windows den OpenSSH-Agenten und Pageant, sonst den Agenten aus SSH_AUTH_SOCK. Schlägt die Agent-Authentifizierung fehl, wird nach einem Passwort gefragt.",
@@ -806,6 +811,10 @@
   "be.jump.title": "{alias} Jump-Server",
   "be.jump.notFound": "Jump-Server nicht gefunden",
   "be.ssh.pwSaved": "Passwort verschlüsselt gespeichert",
+  "be.ssh.pwNotSavedKey": "Dieser Server verwendet das SSH-Schlüsselkonto „{name}“. Das Passwort wurde nicht gespeichert, um das gemeinsame Konto zu schützen — mit Rechtsklick > Öffentlichen Schlüssel auf diesem Server hinzufügen… wird künftig nicht mehr gefragt",
+  "be.ssh.pwSavedOwn": "Gemeinsames Konto „{name}“ unverändert gelassen und ein verschlüsseltes Passwort nur für diesen Server gespeichert",
+  "be.ssh.pwOwnName": "{alias} Passwort",
+  "be.cred.keyRepaired": "{count} SSH-Schlüsselkonto/-konten wiederhergestellt, die in Passwortkonten umgewandelt worden waren: {names}. Umbenennen unter Einstellungen > Sicherheit mit [Umbenennen]",
   "be.ssh.agentFwdNoAgent": "Agent-Weiterleitung: Auf diesem PC läuft kein SSH-Agent, es wird nichts weitergeleitet",
   "be.ssh.agentFwdRefused": "Agent-Weiterleitung konnte nicht aktiviert werden: {error}",
   "be.dlg.saveBackup": "Sicherung speichern",
--- a/cli-manager-cr/locales/fr.json
+++ b/cli-manager-cr/locales/fr.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "Un mot de passe est enregistré. Saisissez-en un nouveau pour le modifier.",
   "host.pwEmptyHelp": "Vide : il sera demandé à la première connexion, avec option d’enregistrement.",
   "host.keyInUse": "Clé enregistrée utilisée",
+  "host.keySavedName": "Fichier de clé enregistré : {name}",
+  "host.keyPicked": "{name} (appliqué à l'enregistrement)",
+  "host.keyPasted": "Clé collée (appliquée à l'enregistrement)",
+  "host.keyOwnUnknown": "Le nom de fichier de cette clé n'a pas été enregistré. Choisissez le même fichier avec [Choisir un fichier de clé] et enregistrez pour l'afficher désormais.",
+  "host.keySharedUnknown": "Le nom du fichier de clé de ce compte n'a pas été enregistré. Choisissez le même fichier avec [Choisir un fichier de clé] dans « Pour ce serveur uniquement » et enregistrez pour l'enregistrer.",
   "host.keyPaste": "Ou coller le contenu de la clé",
   "host.keyPasteHelp": "Prend en charge OpenSSH, PEM et PuTTY PPK (v2 et v3). Le contenu de la clé est stocké chiffré.",
   "host.agentNote": "Utilise l'agent OpenSSH et Pageant sous Windows, et l'agent SSH_AUTH_SOCK ailleurs. Si l'authentification par agent échoue, un mot de passe est demandé.",
@@ -806,6 +811,10 @@
   "be.jump.title": "Serveur de rebond de {alias}",
   "be.jump.notFound": "Serveur de rebond introuvable",
   "be.ssh.pwSaved": "Mot de passe enregistré chiffré",
+  "be.ssh.pwNotSavedKey": "Ce serveur utilise le compte de clé SSH « {name} ». Le mot de passe n'a pas été enregistré afin de préserver le compte partagé — clic droit > Ajouter la clé publique à ce serveur… pour ne plus être sollicité",
+  "be.ssh.pwSavedOwn": "Compte partagé « {name} » conservé ; mot de passe chiffré enregistré pour ce serveur uniquement",
+  "be.ssh.pwOwnName": "Mot de passe {alias}",
+  "be.cred.keyRepaired": "{count} compte(s) de clé SSH transformé(s) par erreur en compte(s) de mot de passe restauré(s) : {names}. Renommez-les avec [Renommer] dans Paramètres > Sécurité",
   "be.ssh.agentFwdNoAgent": "Transfert de l'agent : aucun agent SSH n'est en cours d'exécution sur ce PC, rien n'est transféré",
   "be.ssh.agentFwdRefused": "Impossible d'activer le transfert de l'agent : {error}",
   "be.dlg.saveBackup": "Enregistrer la sauvegarde",
--- a/cli-manager-cr/locales/es.json
+++ b/cli-manager-cr/locales/es.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "Hay una contraseña guardada. Escriba una nueva para cambiarla.",
   "host.pwEmptyHelp": "Vacío: se preguntará al conectar por primera vez y podrá guardarla.",
   "host.keyInUse": "Usando la clave guardada",
+  "host.keySavedName": "Archivo de clave guardado: {name}",
+  "host.keyPicked": "{name} (se aplica al guardar)",
+  "host.keyPasted": "Clave pegada (se aplica al guardar)",
+  "host.keyOwnUnknown": "No se registró el nombre de archivo de esta clave. Elija el mismo archivo con [Elegir archivo de clave] y guarde para verlo a partir de ahora.",
+  "host.keySharedUnknown": "No se registró el nombre del archivo de clave de esta cuenta. Elija el mismo archivo con [Elegir archivo de clave] en «Solo para este servidor» y guarde para registrarlo.",
   "host.keyPaste": "O pegue el contenido de la clave",
   "host.keyPasteHelp": "Admite OpenSSH, PEM y PuTTY PPK (v2 y v3). El contenido de la clave se guarda cifrado.",
   "host.agentNote": "Usa el agente de OpenSSH y Pageant en Windows, y el agente de SSH_AUTH_SOCK en otros sistemas. Si la autenticación con el agente falla, se pide una contraseña.",
@@ -806,6 +811,10 @@
   "be.jump.title": "Servidor de salto de {alias}",
   "be.jump.notFound": "No se encontró el servidor de salto",
   "be.ssh.pwSaved": "Contraseña guardada cifrada",
+  "be.ssh.pwNotSavedKey": "Este servidor usa la cuenta de clave SSH «{name}». No se guardó la contraseña para conservar la cuenta compartida — use clic derecho > Añadir clave pública a este servidor… para que no se vuelva a pedir",
+  "be.ssh.pwSavedOwn": "Se mantuvo la cuenta compartida «{name}» y se guardó cifrada una contraseña solo para este servidor",
+  "be.ssh.pwOwnName": "Contraseña de {alias}",
+  "be.cred.keyRepaired": "Se restauraron {count} cuenta(s) de clave SSH convertidas por error en cuentas de contraseña: {names}. Puede renombrarlas con [Renombrar] en Configuración > Seguridad",
   "be.ssh.agentFwdNoAgent": "Reenvío del agente: no hay ningún agente SSH en ejecución en este PC; no se reenvía nada",
   "be.ssh.agentFwdRefused": "No se pudo activar el reenvío del agente: {error}",
   "be.dlg.saveBackup": "Guardar copia de seguridad",
--- a/cli-manager-cr/locales/pt.json
+++ b/cli-manager-cr/locales/pt.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "Há uma senha salva. Digite uma nova para alterar.",
   "host.pwEmptyHelp": "Vazio: será perguntada na primeira conexão, com opção de salvar.",
   "host.keyInUse": "Usando a chave salva",
+  "host.keySavedName": "Arquivo de chave salvo: {name}",
+  "host.keyPicked": "{name} (aplicado ao salvar)",
+  "host.keyPasted": "Chave colada (aplicada ao salvar)",
+  "host.keyOwnUnknown": "O nome do arquivo desta chave não foi registrado. Escolha o mesmo arquivo com [Escolher arquivo de chave] e salve para exibi-lo daqui em diante.",
+  "host.keySharedUnknown": "O nome do arquivo de chave desta conta não foi registrado. Escolha o mesmo arquivo com [Escolher arquivo de chave] em \"Somente este servidor\" e salve para registrá-lo.",
   "host.keyPaste": "Ou cole o conteúdo da chave",
   "host.keyPasteHelp": "Suporta OpenSSH, PEM e PuTTY PPK (v2 e v3). O conteúdo da chave é salvo criptografado.",
   "host.agentNote": "Usa o agente OpenSSH e o Pageant no Windows, e o agente SSH_AUTH_SOCK nos demais sistemas. Se a autenticação pelo agente falhar, uma senha é solicitada.",
@@ -806,6 +811,10 @@
   "be.jump.title": "Servidor de salto de {alias}",
   "be.jump.notFound": "Servidor de salto não encontrado",
   "be.ssh.pwSaved": "Senha salva criptografada",
+  "be.ssh.pwNotSavedKey": "Este servidor usa a conta de chave SSH \"{name}\". A senha não foi salva para preservar a conta compartilhada — use clique direito > Adicionar chave pública a este servidor… para não ser perguntado novamente",
+  "be.ssh.pwSavedOwn": "A conta compartilhada \"{name}\" foi mantida e uma senha criptografada foi salva só para este servidor",
+  "be.ssh.pwOwnName": "Senha de {alias}",
+  "be.cred.keyRepaired": "{count} conta(s) de chave SSH convertidas por engano em contas de senha foram restauradas: {names}. Renomeie com [Renomear] em Configurações > Segurança",
   "be.ssh.agentFwdNoAgent": "Encaminhamento do agente: não há agente SSH em execução neste PC; nada é encaminhado",
   "be.ssh.agentFwdRefused": "Não foi possível ativar o encaminhamento do agente: {error}",
   "be.dlg.saveBackup": "Salvar backup",
--- a/cli-manager-cr/locales/ru.json
+++ b/cli-manager-cr/locales/ru.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "Пароль сохранён. Введите новый, чтобы изменить.",
   "host.pwEmptyHelp": "Пусто — пароль спросят при первом подключении и предложат сохранить.",
   "host.keyInUse": "Используется сохранённый ключ",
+  "host.keySavedName": "Сохранённый файл ключа: {name}",
+  "host.keyPicked": "{name} (применится при сохранении)",
+  "host.keyPasted": "Вставленный ключ (применится при сохранении)",
+  "host.keyOwnUnknown": "Имя файла этого ключа не записано. Выберите тот же файл кнопкой [Выбрать файл ключа] и сохраните — дальше имя будет видно.",
+  "host.keySharedUnknown": "Имя файла ключа этой учётной записи не записано. В режиме «Только для этого сервера» выберите тот же файл кнопкой [Выбрать файл ключа] и сохраните, чтобы записать его.",
   "host.keyPaste": "Или вставьте содержимое ключа",
   "host.keyPasteHelp": "Поддерживаются OpenSSH, PEM и PuTTY PPK (v2 и v3). Содержимое ключа хранится в зашифрованном виде.",
   "host.agentNote": "В Windows используются агент OpenSSH и Pageant, в остальных системах — агент SSH_AUTH_SOCK. Если аутентификация через агент не удалась, запрашивается пароль.",
@@ -806,6 +811,10 @@
   "be.jump.title": "Промежуточный сервер {alias}",
   "be.jump.notFound": "Промежуточный сервер не найден",
   "be.ssh.pwSaved": "Пароль сохранён в зашифрованном виде",
+  "be.ssh.pwNotSavedKey": "Этот сервер использует учётную запись SSH-ключа «{name}». Пароль не сохранён, чтобы не изменить общую учётную запись — правый клик > Добавить открытый ключ на этот сервер…, и пароль больше не будут спрашивать",
+  "be.ssh.pwSavedOwn": "Общая учётная запись «{name}» не изменена, пароль сохранён в зашифрованном виде только для этого сервера",
+  "be.ssh.pwOwnName": "Пароль {alias}",
+  "be.cred.keyRepaired": "Восстановлено учётных записей SSH-ключей, ошибочно превращённых в парольные: {count} ({names}). Переименовать можно кнопкой [Имя] в Настройки > Безопасность",
   "be.ssh.agentFwdNoAgent": "Перенаправление агента: на этом ПК не запущен SSH-агент, перенаправление не выполняется",
   "be.ssh.agentFwdRefused": "Не удалось включить перенаправление агента: {error}",
   "be.dlg.saveBackup": "Сохранить резервную копию",
```

### D.8 도움말 (`auth` 항목)

```diff
--- a/cli-manager-cr/locales/help/ko.md
+++ b/cli-manager-cr/locales/help/ko.md
@@ -60,6 +60,8 @@
 - **처음 연결하는 서버**는 키 지문을 보여 줍니다. 서버 관리자가 알려 준 값과 같으면 [믿고 연결]. 나중에 키가 바뀌면 경고가 뜨니, 이유를 모르면 연결하지 마세요.
 - 비밀번호를 물을 때 **"암호화해 저장하고 다음부터 자동 로그인"** 을 체크하면 보관함에 저장합니다.
 - 키 파일은 OpenSSH 형식과 PuTTY 의 PPK(v2·v3)를 읽습니다. 암호가 걸린 키는 키 암호를 묻습니다.
+- 서버 편집 > 로그인에서 [키 파일 선택]으로 고른 파일은 그 이름이 버튼 옆에 **"저장된 키 파일: id_ed25519"** 처럼 남아, 다음에 열어도 어떤 키를 골랐는지 볼 수 있습니다. 이 기능 전에 저장한 서버는 `.ssh` 폴더에서 같은 키가 든 파일을 찾아 이름을 보여 주고, 저장하면 기억합니다(보관함이 열려 있을 때). "저장된 계정 사용"으로 키 계정을 고르면 그 계정을 쓰는 다른 서버에 기록된 이름이 보입니다. 이름을 모를 때는 그 아래 안내대로 한 번 "이 서버에만 저장"에서 같은 파일을 고르면 됩니다. 키 내용은 파일이 아니라 보관함에 암호화되어 있으니 파일을 옮기거나 지워도 접속에는 영향이 없습니다.
+- SSH 키 계정이나 여러 서버가 함께 쓰는 공통 계정을 쓰는 서버에서 비밀번호를 물으면, 공통 계정은 바뀌지 않습니다. 키 계정이면 비밀번호를 저장하지 않으니 우클릭 > **공개 키를 이 서버에 등록…** 으로 키를 등록하세요. 공통 비밀번호 계정이면 그 서버 전용 계정이 따로 생깁니다.
 - **SSH 에이전트**: Windows OpenSSH 에이전트와 PuTTY 의 Pageant 에 올라간 키로 로그인합니다.
 - 앱이 잠긴 동안에는 비밀번호·키 확인 창을 띄우지 않습니다. 재연결에 필요한 값이 없으면 잠금을 풀 때까지 기다렸다가 이어서 연결합니다.
 
--- a/cli-manager-cr/locales/help/en.md
+++ b/cli-manager-cr/locales/help/en.md
@@ -60,6 +60,8 @@
 - For a **server you connect to for the first time**, the key fingerprint is shown. If it matches what the server admin gave you, choose [Trust and connect]. If the key changes later you get a warning — do not connect if you do not know why.
 - When asked for a password, check **"Encrypt and save, log in automatically next time"** to store it in the vault.
 - Key files can be OpenSSH format or PuTTY PPK (v2 and v3). Encrypted keys ask for the passphrase.
+- In Edit server > Sign-in, the file you pick with [Choose key file] is shown next to the button as **"Saved key file: id_ed25519"**, so you can see which key you chose when you open it again. For servers saved before this, DariTerm looks in your `.ssh` folder for the file with the same key, shows its name and remembers it when you save (while the vault is unlocked). With "Use saved account", picking a key account shows the name recorded on other servers that use it. If the name is unknown, follow the hint below it and pick the same file once under "Save for this server only". The key itself is stored encrypted in the vault, not read from the file, so moving or deleting the file does not affect connecting.
+- If a server that uses an SSH key account or a shared account asks for a password, the shared account is not changed. For a key account the password is not saved — add the key with right-click > **Add public key to this server…**. For a shared password account, a separate account is created for that server.
 - **SSH agent**: logs in with the keys loaded in the Windows OpenSSH agent or PuTTY's Pageant.
 - While the app is locked, no password or host-key windows are shown. If a reconnect needs something it does not have, it waits until you unlock and then continues.
 
```

### D.9 명세

```diff
--- a/cli-manager-cr/spec/data/store.md
+++ b/cli-manager-cr/spec/data/store.md
@@ -42,6 +42,7 @@
 | username | 문자열 | |
 | authType | `password` `key` `agent` `ask` | 새 서버 기본 `password` |
 | credentialId | 문자열 또는 null(선택) | 볼트 항목 id |
+| keyFile | 문자열(선택) | (2026-12-02, D168) 이 서버 전용 키를 불러온 **파일 이름**(경로 없이, 예: `id_ed25519`). 표시용(ui/host-editor.md §1.2)이고 접속에는 쓰지 않는다 — 키 내용은 볼트에만 있다. 인증이 `key` 일 때만 둔다 — 이 서버 전용 계정이면 고른 파일, 저장된 계정 사용(공유)이면 그 계정의 파일 이름(같은 계정을 쓰는 다른 서버의 `keyFile` 또는 `~/.ssh` 에서 찾은 이름, 2026-12-02 D170). 붙여 넣은 키·다른 인증이면 없다. 계정의 파일 이름은 따로 저장하지 않고 이 필드들에서 모은다(볼트 형식은 원래 앱 호환이라 그대로) |
 | jumpHostId | 문자열 또는 null(선택) | 점프 호스트 서버 id. 값이 `direct` 이면 jumpDirect 사용 |
 | jumpDirect | 객체(선택) | host, port, username, authType(`password`/`key`), credentialId(선택) |
 | agentForward | 불리언(선택) | SSH 에이전트 전달(2026-11-23, D111). 없으면 끔. SSH 만 쓴다 |
--- a/cli-manager-cr/spec/ui/host-editor.md
+++ b/cli-manager-cr/spec/ui/host-editor.md
@@ -30,9 +30,10 @@
 - **인증 방식**(세그먼트): 비밀번호 / 개인 키(열쇠 아이콘) / SSH 에이전트 (Pageant) / 매번 묻기
 - 인증 방식이 비밀번호·개인 키일 때 **계정 저장 방식**(세그먼트): "이 서버에만 저장" / "저장된 계정 사용".
   - **공유 계정 선택**: 드롭다운 "저장된 계정"(첫 항목 "선택하세요", 항목은 `이름 (사용자) · 키|비밀번호`), 도움말 "같은 계정을 쓰는 서버 여러 대가 하나의 비밀번호를 공유합니다. 비밀번호를 바꾸면 모두 적용됩니다."
+    - (2026-12-02, D170) 인증이 키 파일이고 고른 계정이 **키 계정**이면 드롭다운 아래에 그 계정의 키 파일 이름: 같은 계정을 쓰는 서버 중 `keyFile` 이 있는 첫 서버의 값(data/store.md §3), 없으면 보관함이 열려 있을 때 `key.matchFile` 로 `~/.ssh` 에서 찾은 이름 → **"저장된 키 파일: {이름}"**(열쇠 아이콘). 모르면 흐린 안내 "이 계정의 키 파일 이름이 기록되지 않았습니다. "이 서버에만 저장"에서 [키 파일 선택]으로 같은 파일을 고르고 저장하면 기록됩니다.". 저장하면 그 이름을 이 서버의 `keyFile` 로 둔다(모르면 없음).
   - 편집으로 열 때 이 서버가 쓰는 계정이 있고 **계정 이름이 이 서버 별칭과 다르며 같은 계정을 쓰는 서버가 2개 이상**이면 처음부터 "저장된 계정 사용"으로 시작한다.
   - **이 서버 전용 + 비밀번호**: 입력창 "비밀번호"(가려짐). 저장된 계정이 있으면 플레이스홀더 "••••••••  (저장됨)" 과 도움말 "저장된 비밀번호가 있습니다. 바꾸려면 새로 입력하세요.", 없으면 플레이스홀더 "비밀번호" 와 도움말 "비워 두면 처음 연결할 때 묻고, 저장 여부를 선택할 수 있습니다."
-  - **이 서버 전용 + 개인 키**: [키 파일 선택] 버튼 + 선택한 경로(없으면 저장된 키가 있을 때 "저장된 키 사용 중", 아니면 "선택된 키 없음") / "또는 키 내용 붙여넣기"(4줄 입력, 플레이스홀더 `-----BEGIN OPENSSH PRIVATE KEY-----`) / "키 암호 (있으면)". 도움말 "OpenSSH, PEM, PuTTY PPK(v2·v3) 지원. 키 내용은 암호화되어 저장됩니다." PuTTY PPK 는 형식 2·3 모두 변환 없이 그대로 저장한다(2026-11-23, D106 — 전에는 v3 를 막고 변환을 안내했다).
+  - **이 서버 전용 + 개인 키**: [키 파일 선택] 버튼(파일 선택 창, `~/.ssh` 에서 시작) + 상태 글(2026-12-02 D168, 위에서부터 먼저 맞는 하나): 이번에 고른 파일이 있고 키 내용을 그 뒤 고치지 않았으면 **`{파일 이름} (저장하면 적용)`**(경로 없이, 열쇠 아이콘) / 키 내용 칸에 글자가 있으면 "붙여 넣은 키 (저장하면 적용)" / 저장된 키가 있고 파일 이름(data/store.md §3 `keyFile`, 없으면 같은 계정을 쓰는 다른 서버의 `keyFile` — 2026-12-02 D170)이 있으면 **"저장된 키 파일: {파일 이름}"**(열쇠 아이콘) / 저장된 키가 있고 파일 이름이 없으면(D168 전에 저장) 보관함이 열려 있을 때 `key.matchFile`(spec/ipc.md)로 `~/.ssh` 에서 같은 키가 든 파일을 찾아, 찾았으면 **"저장된 키 파일: {파일 이름}"**(2026-12-02 D169) / 못 찾았거나 보관함이 잠겼으면 "저장된 키 사용 중" + 그 아래 흐린 안내 "파일 이름이 기록되지 않은 키입니다. [키 파일 선택]으로 같은 파일을 고르고 저장하면 다음부터 이름이 보입니다."(D170, 키 내용 칸이 비어 있을 때) / 아니면 "선택된 키 없음"(흐린 글). "저장된 키"는 연결된 볼트 항목의 종류가 `key` 일 때다(목록을 아직 못 읽었으면 저장된 인증 방식이 `key` 인지로 본다) — 비밀번호 계정이 연결된 서버에서 인증을 키 파일로 바꾸면 "선택된 키 없음". 저장할 때 `keyFile`: 새 키를 저장했으면 고른 파일 이름(붙여 넣었거나 고친 키면 없음), 키를 바꾸지 않았고 같은 계정이면 원래 값(원래 값이 없으면 `key.matchFile` 로 찾은 이름, D169), 그 밖(다른 인증·공유 계정·로컬·시리얼)은 없음 / "또는 키 내용 붙여넣기"(4줄 입력, 플레이스홀더 `-----BEGIN OPENSSH PRIVATE KEY-----`) / "키 암호 (있으면)". 도움말 "OpenSSH, PEM, PuTTY PPK(v2·v3) 지원. 키 내용은 암호화되어 저장됩니다." PuTTY PPK 는 형식 2·3 모두 변환 없이 그대로 저장한다(2026-11-23, D106 — 전에는 v3 를 막고 변환을 안내했다).
   - **SSH 에이전트**: 안내 박스 "Windows에서는 OpenSSH 에이전트와 Pageant를, 그 외에는 SSH_AUTH_SOCK 에이전트를 사용합니다. 에이전트 인증이 실패하면 비밀번호를 묻습니다."
   - **매번 묻기**: 안내 박스 "연결할 때마다 비밀번호를 묻습니다. 입력 창에서 "저장"을 선택하면 다음부터 자동으로 로그인됩니다."
 
--- a/cli-manager-cr/spec/import.md
+++ b/cli-manager-cr/spec/import.md
@@ -102,7 +102,7 @@
 1. **폴더**: 이름이 있으면 **같은 이름의 최상위 폴더**를 찾아 쓰고, 없으면 새 최상위 폴더(환경 `none`, 정렬 키=현재 폴더 수)를 만든다. 이름이 비면 폴더 없음(최상위).
    - **하위 폴더(`folderPath`)**: 후보에 `folderPath` 가 있으면 위 폴더(없으면 최상위)에서 시작해 이름마다 **같은 부모 아래 같은 이름의 폴더**를 찾아 쓰고, 없으면 새로 만든다(환경 `none`, 정렬 키=그때의 폴더 수). 같은 적용 안에서 만든 폴더도 다시 찾는다. 빈 이름은 건너뛴다. 서버는 마지막 폴더에 넣는다.
 2. 후보마다 서버를 만든다(새 UUID, 정렬 키=현재 서버 수에서 이어서).
-   - **키 파일**: `keyFile` 이 있으면 파일을 읽어 — 읽지 못하면 건너뛰기 목록에 `{이름}: 키 파일을 읽지 못함 ({경로})` 추가. 읽었고 **볼트가 열려 있으면** 볼트에 항목(이름 `{후보 이름} 키`, 종류 key, 사용자 이름=서버 사용자)으로 저장하고 서버에 연결(키 개수 +1). 볼트가 잠겨 있으면 복사하지 않는다.
+   - **키 파일**: `keyFile` 이 있으면 파일을 읽어 — 읽지 못하면 건너뛰기 목록에 `{이름}: 키 파일을 읽지 못함 ({경로})` 추가. 읽었고 **볼트가 열려 있으면** 볼트에 항목(이름 `{후보 이름} 키`, 종류 key, 사용자 이름=서버 사용자)으로 저장하고 서버에 연결(키 개수 +1). 이때 서버의 `keyFile` 에 그 파일 이름(경로 없이, `\`·`/` 모두 나눔표로 봄)을 둔다(2026-12-02, D168). 볼트가 잠겨 있으면 복사하지 않는다(keyFile 도 없음).
    - **환경**: 후보 이름(소문자)이 `prod`/`prd`/`live`/`운영` 으로 **시작**하면 prod, `stg`/`stage`/`staging`/`func`/`기능` 이면 stage(기능테스트), `perf`/`성능` 이면 perf(성능테스트), `dev`/`test`/`개발` 이면 dev, 그 외 프로토콜이 시리얼이면 device, 아니면 none.
    - **기본값**: 프로토콜 없으면 ssh, 포트 없으면 22, **인증**: 키 파일을 볼트에 저장했으면 `key`, 아니고 후보의 인증이 `key` 였으면 `agent`, 그 외 `password`. 별칭 없으면 후보 이름. 인코딩 없으면 utf-8, 터미널 종류 없으면 xterm-256color, 연결 유지 값이 없거나 0 이면 30, 포워딩 없으면 빈 목록.
    - **태그**: 출처 한 개(`putty`/`securecrt`/`xshell`/`ssh-config`/`aws`). **자동 실행 명령·시리얼·메모는 비어 있지 않을 때만** 복사. 후보에 로그인 스크립트 단계(`host.loginScript`, 각 `{expect, send}`)가 있으면 로컬이 아닌 서버에 `loginScript` 로 옮기고 단계마다 새 id 를 준다(2026-11-27, D150 — 지금은 이 단계를 채우는 가져오기가 없다).
--- a/cli-manager-cr/spec/ipc.md
+++ b/cli-manager-cr/spec/ipc.md
@@ -59,6 +59,7 @@
 | `session.xmodemCancel` | id | (D164) 진행 중인 XMODEM 전송 취소. 없으면 아무것도 안 함 |
 | `key.generate` | {name, type?: ed25519\|rsa, bits?: 3072\|4096, passphrase?} | (2026-11-28, D162) 키를 만들어 보관함에 `key` 계정으로 저장. 결과 `{cred: 계정 메타, publicKey, fingerprint}`. 이름이 비면 오류 (behavior/ssh-keys.md §1) |
 | `key.publicKey` | credId | (D162) 키 계정의 `{publicKey, fingerprint}`. 비밀번호 계정이면 오류 |
+| `key.matchFile` | credId | (2026-12-02, D169) 키 계정의 키와 **같은 키가 든 파일의 이름**을 `~/.ssh`(키 파일 선택 창이 여는 폴더)에서 찾아 돌려준다. 없으면 `""`. 비교 순서: 내용이 같은 파일(줄바꿈·앞뒤 공백 무시) → 공개 키 지문이 같은 개인 키 파일 → 지문이 같은 `.pub` 의 짝(`.pub` 을 뗀 이름) 파일. 64KB 넘는 파일, `known_hosts`·`authorized_keys`·`config`·`environment` 로 시작하는 이름, 하위 폴더는 보지 않는다. 비밀번호 계정이면 `""`, 보관함이 잠겨 있으면 오류 (ui/host-editor.md §1.2) |
 | `key.install` | sessionId, credId | (D162) 그 SSH 세션의 연결로 공개 키를 서버 `authorized_keys` 에 넣는다. 결과 `{status: added\|exists, fingerprint}`. SSH 가 아니면 오류 (ssh-keys.md §3) |
 | `session.ack` | id, 처리한 출력 묶음 수(정수) | 없음. 프런트가 `session.data` 묶음을 터미널에 다 쓴 뒤 보낸다(출력 흐름 제어, behavior/session.md §8). 모르는 id·넘치는 수는 무시 |
 | `local.shells` | | `[{path, label}]` (첫 항목이 기본) |
--- a/cli-manager-cr/spec/protocols.md
+++ b/cli-manager-cr/spec/protocols.md
@@ -41,7 +41,13 @@
   3. 계정에 비밀번호가 있으면 비밀번호 인증.
   4. 키보드-인터랙티브: 질문이 **하나이고 에코가 없고 질문에 "pass" 가 들어 있으면** 비밀번호 요청 화면으로 처리(아래), 그 외는 "추가 인증" 요청(서버가 준 안내문·질문·에코 여부 그대로).
   5. 비밀번호 직접 입력: 서버 이름·사용자 이름이 들어간 안내 `{사용자}@{호스트} 비밀번호` 로 비밀번호 요청. **실패하면 최대 4번까지 다시 묻는다.** 두 번째 시도부터 요청에 "실패" 표시(failed).
-- 비밀번호 요청 화면은 "암호화해 저장" 체크를 허용한다(allowSave). 인증에 **성공했을 때만** 저장 처리한다: 볼트가 열려 있고 저장된 서버일 때, 서버 별칭 이름의 비밀번호 항목을 저장(기존 계정이 있으면 갱신)하고 서버의 계정 연결을 갱신. 서버 사용자 이름이 비어 있었으면 입력한 사용자 이름을 채우고, 인증 방식이 `ask` 였으면 `password` 로 바꾼다. 저장 후 "데이터 변경됨" 이벤트를 보내고 터미널에 안내 "비밀번호를 암호화해 저장했습니다".
+- 비밀번호 요청 화면은 "암호화해 저장" 체크를 허용한다(allowSave). 인증에 **성공했을 때만** 저장 처리한다: 볼트가 열려 있고 저장된 서버일 때, 서버에 연결된 계정에 따라 다르게 저장한다(2026-12-02 D172 — 전에는 연결된 계정의 id 로 늘 "별칭 이름의 비밀번호 항목"을 써서, **키 계정이나 여러 서버가 함께 쓰는 공통 계정이 이 서버의 비밀번호 계정으로 바뀌었다**):
+  - **키 계정**이면 저장하지 않는다(볼트·서버 설정 그대로). 터미널 안내 "이 서버는 SSH 키 계정 "{이름}"을(를) 씁니다. 공통 계정을 지키려고 비밀번호는 저장하지 않았습니다 — 우클릭 > 공개 키를 이 서버에 등록… 으로 키를 등록하면 다음부터 묻지 않습니다".
+  - **다른 서버도 쓰는 비밀번호 계정**(그 계정을 서버 계정·경유 서버 계정·프록시 계정으로 쓰는 다른 서버가 있음)이면 그 계정은 그대로 두고, 새 비밀번호 항목(이름 = 별칭, 그 이름의 계정이 이미 있으면 "{별칭} 비밀번호")을 만들어 이 서버에 연결한다. 안내 "공통 계정 "{이름}"은(는) 그대로 두고, 이 서버 전용 비밀번호를 암호화해 저장했습니다".
+  - **이 서버만 쓰는 비밀번호 계정**이면 그 계정을 갱신(이름 = 별칭)한다. 연결된 계정이 없거나 볼트에 없으면 새로 만든다. 안내 "비밀번호를 암호화해 저장했습니다".
+  - 저장했으면 서버의 계정 연결을 갱신하고, 서버 사용자 이름이 비어 있었으면 입력한 사용자 이름을 채우고, 인증 방식이 `ask`·빈 값·`key` 였으면 `password` 로 바꾼다. 저장 후 "데이터 변경됨" 이벤트를 보낸다.
+  - **되돌리기**(D172): 볼트가 열릴 때마다, 종류가 `password` 인데 비밀 객체에 개인 키가 있고 그 계정을 인증 `key` 인 서버가 쓰는 항목은 종류를 `key` 로 되돌린다(전 버전이 망가뜨린 키 계정. 이름은 알 수 없어 그대로). 되돌린 것이 있으면 정보 토스트 "비밀번호 계정으로 잘못 바뀐 SSH 키 계정 {개수}개를 되돌렸습니다: {이름들}. 설정 > 보안에서 [이름]으로 이름을 바꿀 수 있습니다".
+  - **안내 시점·모양**(2026-12-02, D173): 위 저장 처리와 접속 시각 갱신은 인증이 끝난 직후, **셸을 열기 전에** 한다(안내가 서버의 첫 출력과 섞이지 않게). 접속 중 안내(경유 서버·프록시·프록시 명령·에이전트 전달·비밀번호 저장 등)는 줄바꿈으로 끝나지 않으면 `● {안내}`(정보 색) + CRLF 한 줄로 감싸 보인다(이미 꾸민 여러 줄 글 — 포트 포워딩 안내 — 는 그대로). 접속이 끝나면 지금 줄을 지우므로(session.md §3) 전에는 줄바꿈 없이 나간 긴 안내의 마지막 줄이 지워져 잘렸다.
 - 점프(베스천) 구간의 비밀번호는 **대상 서버의 계정을 덮어쓰지 않는다**: 저장된 서버를 베스천으로 쓸 때는 저장하지 않고, "직접 입력" 베스천은 이름 `{대상 표시 이름} 경유 서버` 의 별도 항목에만 저장하고 대상 서버의 `jumpDirect.credentialId` 만 갱신(즉석 연결(`adhoc-`)은 저장 안 함).
 
 ### 2.3 호스트 키 확인
```

### D.10 결정·이력·지뢰·인덱스

```diff
--- a/cli-manager-cr/docs/decisions.md
+++ b/cli-manager-cr/docs/decisions.md
@@ -197,3 +197,8 @@
 | D165 | 2026-11-28 | **세션 복원은 바꾸지 않음, 설명서를 1.2.0 기준으로**: "마지막 화면 배치 복원"(lifecycle.md §3, 기본 켬)이 이미 탭·분할·저장된 서버·로컬 셸을 다시 연다. 즉석 접속·화면 내용은 비밀번호·개인 정보 때문에 명세대로 복원하지 않는다. 사용 설명서(user-guide ko/en)·매뉴얼 원문(scenarios ko/en)이 1.0.0 기준이라 1.1.0·1.2.0 기능 절(자동화·포워딩·프록시·ZMODEM·SSH 키·시리얼 도구·도움말)을 넣고, 없어진 "바둑판으로"·바뀐 PPK 안내를 고치고, `tools/manual/build.mjs` 로 HTML·PDF 를 다시 만들었다(22개 영역). 도움말에 `ssh-keys`·`serial-tools` 두 주제(30개) | 추천 목록에서 "세션 복원 없음"은 잘못 본 것이었다(사용자에게 알림). 사용자 지시("수정했으면 메뉴얼과 help도 수정해줘") |
 | D166 | 2026-11-28 | **1.2.0 을 같은 번호로 다시 만듦**: D162~D165 를 넣고 `mingw32-make msix`(VERSION 없이)·`mingw32-make installer` → `DariTerm-1.2.0.0.msix`(8,146,439 바이트, SHA256 `CFF86FBE…871B4A8E`), `DariTerm-1.2.0-amd64-installer.exe`(9,791,879 바이트, SHA256 `135565D3…D211BC8A`, 업데이트 저장소 포함), zip(`5E065AF1…F4C5D78B`). D161 의 첫 패키지는 덮어써서 올리지 않는다. CHANGELOG 1.2.0·releases/1.2.0.md·listing(새 기능 영어 1,089자·한국어 613자로 다시 씀, 설명·기능 목록 16개)·store README §5 갱신 | 사용자 지시("이것도 1.2.0에 포함해줘"). 스토어 제출·릴리스 저장소 게시 전이라 D133 과 같이 번호를 올리지 않는다 |
 | D167 | 2026-12-02 | **도움말 본문을 원본 글로 되돌리고, 도움말 제목 스타일을 그려지는 태그에 맞춤**: 2026-11-27 계획서에 도움말 본문 전체가 없어 이 저장소에서 새로 쓴 `locales/help/{ko,en}.md`(D155)를, 계획서를 만든 PC 의 원본 글로 바꿨다. 원본에 없던 1.2.0 주제 `ssh-keys`(D162)·`serial-tools`(D163·D164)는 이 저장소의 글 그대로 agent·serial 다음에 끼워 항목 30개·id·순서를 유지했다. 도움말 창은 항목 제목을 h3, `###` 소제목을 h4 로 그리는데 `settings.css` 는 h2·h3 에 스타일을 주어 제목이 14px 로 작게 보였다 → `.help-body h3`(17px)·`h4`(14px)·`li > ul` 로 고침. 명세 `spec/ui/help.md` 도 원본의 자세한 판에 1.2.0 주제·HP11 을 더해 바꿈. 시험 `help.test.ts` 에 원본 소제목·새 주제 위치를 지키는 4개 추가 | 사용자 요청("git에 업데이트가 필요한 사항은 import-plans에 md파일로 최대한 자세하게"). 두 사본 비교(내용이 다른 파일 104개)에서 동작이 다른 곳은 도움말 CSS 하나였고, 나머지 코드는 같은 동작을 달리 쓴 것이었다(계획서 §E). 로컬 `be.proxy.cmdStart` 문구의 `{error}` 는 `i18n.Errorf` 가 원인을 이미 붙여 두 번 찍히므로 git 판이 맞다. 원본 PC 에서 git 사본에 적용해 tsc·vitest 69파일 520개 통과. 계획서 docs/import-plans/2026-12-02-1-help-original-restore.md |
+| D168 | 2026-12-02 | **서버 편집 > 로그인에 고른 키 파일 이름을 보인다**: 키는 볼트에 내용만 저장돼, 키 파일을 이미 골랐어도 다시 열면 "저장된 키 사용 중"만 보여 어떤 키인지 확인할 수 없었다(비밀번호 계정이어도 같은 문구). 서버 항목에 선택 필드 `keyFile`(파일 이름만, 경로 없음, 표시용 — data/store.md §3)을 두고, [키 파일 선택]으로 고른 파일 이름을 "저장된 키 파일: {이름}" 으로 보인다. 고른 직후는 "{이름} (저장하면 적용)", 붙여 넣거나 고친 키는 "붙여 넣은 키 (저장하면 적용)"(이름 저장 안 함). "저장된 키"는 연결된 볼트 항목이 key 종류일 때만. 가져오기(ssh config·PuTTY·SecureCRT·AWS)도 키를 볼트에 넣으면 keyFile 을 둔다. 문구 3개(10개 언어), 도움말 auth 항목 한 줄, 시험(화면 8개·Go 2개) | 사용자 요청("키파일을 선택했다면 해당 키파일을 보여줘서 이미 선택 했었다는 것을 확인 시켜줘", 이어서 "저장 위치가 아니라 키 파일 선택을 누르면 나오는 항목중에 하나가 표시 되면 된다" → 경로가 아니라 파일 이름). 볼트 항목에 두는 안은 볼트 형식이 원래 앱과의 호환 형식(data/vault.md)이라 고르지 않았다. 키 지문(`key.publicKey`)을 함께 보이는 안은 요청 범위 밖이라 넣지 않았다. 이미 저장된 서버는 이름이 없어 "저장된 키 사용 중" 그대로이고, 키 파일을 한 번 다시 고르면 남는다. 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
+| D169 | 2026-12-02 | **이름이 기록되지 않은 저장된 키는 `~/.ssh` 에서 같은 키 파일을 찾아 보인다**: D168 전에 저장한 서버는 `keyFile` 이 없어 여전히 "저장된 키 사용 중"만 보였다(사용자: DC1_MSP01(215) 스크린샷 + "동일한데?", "이 변경 전에 저장한 것이다"). 새 IPC `key.matchFile(credId)` — 볼트의 키와 `~/.ssh` 의 파일을 비교해(① 내용 같음 ② 공개 키 지문 같음 ③ 지문이 같은 `.pub` 의 짝 파일) 이름을 돌려준다(`internal/sshconn/keyfind.go` `FindKeyFile`, `internal/app/channels_keys.go` `matchKeyFile`). 서버 편집은 저장된 키에 이름이 없고 보관함이 열려 있으면 물어 "저장된 키 파일: {이름}" 으로 보이고, 저장하면 `keyFile` 로 남긴다. 시험: Go 5개(찾기 4·채널 1), 화면 2개 | 다시 고르게 하는 안(D168 그대로)은 저장된 서버마다 손이 가고 "확인"이 되지 않아 고르지 않았다. 폴더는 키 파일 선택 창이 여는 `~/.ssh` 하나만 본다(다른 폴더에서 골랐으면 못 찾음 — 그때는 한 번 다시 고르면 D168 로 남음). 파일 내용·지문 비교는 이 PC 안에서만 하고 아무것도 보내지 않는다. 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
+| D170 | 2026-12-02 | **"저장된 계정 사용"(공유 키 계정)에서도 키 파일 이름을 보이고, 모를 때는 기록하는 방법을 안내한다**: 사용자가 DC1_MSP01(215) 에서 "저장된 계정 사용"으로 키 계정을 골라 [저장하고 연결]했더니 다시 열어도 "저장된 키 사용 중" 그대로였다(1.2.0 을 끄고 새 앱만으로도). D168 규칙상 공유 계정이면 keyFile 을 비우고 화면에도 이름을 보이지 않았다. 계정의 파일 이름 = 그 계정을 쓰는 서버 중 keyFile 이 있는 첫 서버의 값(`lib/hostSave.ts` `credKeyFile`), 없으면 key.matchFile(D169). 공유 모드에서 키 계정을 고르면 드롭다운 아래에 "저장된 키 파일: {이름}", 저장하면 이 서버 keyFile 로. 이 서버 전용 모드도 같은 계정을 쓰는 다른 서버의 이름을 쓴다. 이름을 모르면 안내 문구 2개(10개 언어: `host.keyOwnUnknown`·`host.keySharedUnknown`). 시험 화면 3개 | 계정별 이름을 볼트 항목이나 store.json 의 새 최상위 키에 두는 안은 고르지 않았다(볼트는 원래 앱 호환 형식, 새 최상위 키는 동기화·백업 범위를 따로 정해야 함) — 서버 keyFile 에서 모으면 동기화도 그대로 따라간다. MSP01 의 키는 기능 전(09:30)에 ~/.ssh 밖에서 고른 것이라 이름을 알 곳이 없어, 한 번 다시 골라야 한다(안내가 그 방법을 보인다). 조사 중 확인: 1.2.0(스토어판)과 새 앱을 함께 띄우면 나중에 쓴 쪽이 store.json 을 통째로 덮어 MSD02 의 계정 연결이 끊겼다 — 단일 실행 잠금은 별도. 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
+| D172 | 2026-12-02 | **접속 때 물은 비밀번호 저장이 키 계정·공통 계정을 덮어쓰지 않게 하고, 이미 바뀐 키 계정을 되돌린다**: 사용자가 [SSH 키 만들기]로 키 A 를 만들고 서버 수정 > 저장된 계정 사용 > A 로 저장한 뒤 접속하자 비밀번호를 물었고(키를 서버에 아직 등록하지 않음), 입력·저장하니 A 가 목록에서 사라졌다 — "공통 비밀번호를 사용하려고 만든 것인데, 없어지면 안 되지 않나?". 원인: `internal/app/ssh_app.go` `saveCredentialForHost` 가 서버에 연결된 계정의 id 로 kind=password·이름=별칭을 저장해 키 A 가 "DC1_MSD02(224) · 비밀번호" 가 됐다(10:55:20). MSP01 의 키 계정(4대 공유)도 10:53:25 에 같은 일. 개인 키는 nil 입력이라 비밀 객체에 남았다. 고침: `saveAskedPassword` — 키 계정이면 저장 안 함 + 공개 키 등록 안내, 다른 서버도 쓰는 비밀번호 계정이면 그대로 두고 새 계정을 이 서버에만 연결, 이 서버만 쓰는 비밀번호 계정이면 갱신(전과 같음). 되돌리기 `repairKeyCreds`(credrepair.go): 볼트가 열릴 때 kind=password + 개인 키 있음 + 인증 key 서버가 씀 → kind=key, 토스트. 문구 4개(10개 언어), Go 시험 4개 | 사용자 선택(AskUserQuestion): "D172 키 계정 덮어쓰기 막기 + 되돌리기". 키 계정 서버에서 물은 비밀번호를 새 계정으로 저장하고 인증을 password 로 바꾸는 안은 고르지 않았다 — 사용자가 고른 키 설정을 말없이 바꾼다. 되돌리기 조건에 "인증 key 서버가 씀"을 넣은 까닭: 서버를 키에서 비밀번호로 바꾸며 같은 계정을 다시 쓴 경우에도 개인 키가 남아 있어 그것만으로는 가릴 수 없다. 되돌린 키 A 의 원래 이름은 남아 있지 않다(볼트 .bak 도 이미 바뀐 뒤). D171(같은 키면 계정 안 나눔)·KI-014(단일 실행)·만든 키 안내는 이번에 하지 않음. 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
+| D173 | 2026-12-02 | **접속 중 안내를 한 줄씩 줄바꿈으로 끝내고, 물은 비밀번호 저장 안내를 셸 출력보다 먼저 낸다**: D172 의 안내 "이 서버는 SSH 키 계정 "samsung-key"을(를) 씁니다. … 다음부" 가 앞뒤로 잘려 보였다(사용자 보고). 원인: 접속 중 안내(Dialer 의 notify)는 받은 글자를 그대로 터미널에 썼고(`pSession.writeOutput`), 비밀번호 저장 안내는 셸을 연 **뒤**에 나왔다. 접속이 끝나면 세션이 "접속 중" 줄을 지우려고 `\r\x1b[2K` 를 쓰는데(session.go, session.md §3), 줄바꿈 없는 긴 안내는 두 줄로 꺾인 상태라 마지막 줄이 지워졌다. 경유 서버·프록시·에이전트 전달 안내도 같은 경로였다. 고침: `session.DialNotice` — 줄바꿈으로 끝나지 않는 안내는 `● ` + 정보 색 + CRLF 로 감싼다(포트 포워딩처럼 이미 꾸민 글은 그대로), Dialer 에 이 함수를 거쳐 넘긴다. `afterSshLogin` 은 셸을 열기 전으로 옮겼다. 시험 1개 | 안내마다 호출하는 쪽에서 감싸는 안은 고르지 않았다(sshconn 의 여러 곳·앞으로 더할 안내 모두 같은 실수를 할 수 있다). 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
--- a/cli-manager-cr/CHANGELOG.md
+++ b/cli-manager-cr/CHANGELOG.md
@@ -7,10 +7,15 @@
 
 ## 미배포 (2026-12-02 작업분, 버전 미정)
 
+### 새 기능
+- **서버 편집 > 로그인에서 고른 키 파일 이름이 보인다**: [키 파일 선택]으로 고른 파일이 "저장된 키 파일: id_ed25519" 처럼 버튼 옆에 남아, 다시 열어도 어떤 키를 골랐는지 알 수 있다. 가져오기로 넣은 키도 파일 이름이 남는다. 이 기능 전에 저장한 서버는 `.ssh` 폴더에서 같은 키가 든 파일을 찾아 이름을 보여 주고, 저장하면 기억한다. "저장된 계정 사용"으로 키 계정을 골라도 그 계정의 파일 이름이 보인다. 이름을 모를 때는 기록하는 방법을 안내한다. (D168·D169·D170)
+
 ### 바뀐 것
 - **도움말 본문**을 처음 쓴 원래 글로 바꿨다 — 명령 모음의 "변수", 매크로의 "단축키" 같은 소제목과 예시가 더 들어 있다. 1.2.0 의 "SSH 키 만들기와 서버에 등록", "시리얼 HEX 보기·HEX 보내기·XMODEM" 항목은 그대로다. (D167)
 
 ### 수정
+- 접속할 때 터미널에 나오는 안내(경유 서버·프록시·비밀번호 저장 등)가 긴 경우 앞뒤가 잘려 보이던 문제 — 안내마다 `●` 로 시작하는 한 줄로 나온다. (D173)
+- **접속할 때 물은 비밀번호를 "저장"하면, 그 서버가 쓰던 SSH 키 계정이나 여러 서버가 함께 쓰는 공통 계정이 그 서버의 비밀번호 계정으로 바뀌던 문제**: 키 계정이면 저장하지 않고 공개 키 등록을 안내하고, 공통 계정이면 그대로 둔 채 그 서버 전용 계정을 따로 만든다. 이미 바뀐 키 계정은 보관함을 열 때 키 계정으로 되돌리고 알린다. (D172)
 - 도움말 창에서 항목 제목이 본문 소제목만 한 크기(14px)로 작게 보이던 문제. (D167)
 
 ## 1.2.0 — 2026-11-28
--- a/cli-manager-cr/.claude/known-issues.md
+++ b/cli-manager-cr/.claude/known-issues.md
@@ -5,6 +5,17 @@
 ---
 
 ## ✅ ACTIVE
+
+### KI-014: 같은 데이터 폴더로 DariTerm 을 두 개 띄우면 저장이 서로 지워짐
+- **Status**: active
+- **Severity**: high (서버 목록·설정·계정 연결이 말없이 되돌려짐)
+- **Module**: main.go(단일 실행 잠금 없음), internal/store(store.go — 메모리의 전체 목록을 통째로 씀), internal/vault
+- **Trigger areas**: 스토어판·설치판·개발 빌드를 함께 띄울 때, 앱 시작·저장·창 배치 저장, 데이터 파일(store.json·vault.json)을 다루는 코드
+- **증상**: 한 앱에서 고친 서버 설정이 나중에 다시 열면 예전 값으로 돌아가 있다. 2026-12-02: 스토어판 1.2.0(11-30 부터 실행)과 새 빌드를 함께 띄운 동안 새 빌드에서 저장한 DC1_MSD02(224) 의 계정 연결이 사라졌다(store.json = 비밀번호·계정 없음, 볼트에는 10:19:58 의 비밀번호 항목이 연결 없이 남음).
+- **원인**: 앱마다 `%APPDATA%\DariTerm\data\store.json`(스토어판도 가상화 없이 같은 파일)을 시작할 때 읽어 메모리에 두고, 무엇이든 저장할 때(서버 저장·마지막 접속 시각·창 배치) 메모리의 전체 내용으로 파일을 다시 쓴다. 다른 앱이 쓴 내용을 다시 읽지 않는다. Wails 단일 실행 잠금(SingleInstanceLock)을 쓰지 않는다.
+- **대처**: DariTerm 은 하나만 띄운다(작업 관리자에서 `dariterm.exe` 가 하나인지, 스토어판 경로 `C:\Program Files\WindowsApps\…` 가 함께 떠 있지 않은지 확인). 고치려면 ① 같은 데이터 폴더당 한 개만 실행(두 번째 실행은 기존 창을 앞으로) ② 쓰기 전에 파일이 밖에서 바뀌었는지 보고 다시 읽기. 이미 배포된 1.2.0 은 ① 이 없어 ② 가 있어야 섞여 떠도 덜 잃는다.
+- **History**:
+  - 2026-12-02: D168~D170 확인 중 발견(계획서 2026-12-02-2-ssh-key-account §A — D170 조사). 사용자에게 보고하고 수정 제안 — 답 대기
 
 ### KI-013: 클립보드 시험이 `go test -race ./...` 전체 실행에서 가끔 실패함
 - **Status**: active
@@ -22,6 +33,18 @@
 (없음)
 
 ## ✔️ RESOLVED
+
+### KI-015: 접속 때 물은 비밀번호를 저장하면 키 계정·공통 계정이 그 서버의 비밀번호 계정으로 바뀜
+- **Status**: resolved
+- **Severity**: high (공통 계정·SSH 키 계정이 말없이 바뀌어 목록에서 사라진 것처럼 보이고, 같은 계정을 쓰는 다른 서버에도 영향)
+- **Module**: internal/app/ssh_app.go (전 saveCredentialForHost)
+- **Trigger areas**: SSH 접속 중 비밀번호 요청 창의 "암호화해 저장", 계정 공유("저장된 계정 사용"), SSH 키 만들기·등록
+- **증상**: 키 계정(또는 공통 비밀번호 계정)을 쓰는 서버에 접속할 때 비밀번호를 묻고 "저장"하면, 그 계정이 "{서버 별칭} · 비밀번호" 로 바뀐다. 2026-12-02 이 PC: 10:53:25 DC1_MSP01(215) 키 계정(4대 공유), 10:55:20 새로 만든 키 A → "DC1_MSD02(224)".
+- **원인**: 연결된 계정의 id 로 kind=password·이름=별칭을 저장했다. 개인 키 필드는 건드리지 않아 비밀 객체에 남았다.
+- **History**:
+  - 2026-12-02: 사용자 보고("만든 ssh 키(A)가 안 보이는데?", "공통 비밀번호를 사용하려고 만든 것인데, 없어지면 안 되지 않나?")로 발견
+  - 2026-12-02: resolved — D172 `saveAskedPassword`(키 계정은 저장 안 함, 공통 계정은 그대로 두고 새 계정) + `repairKeyCreds`(볼트가 열릴 때 되돌림). 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md
+
 
 ### KI-012: ZMODEM 이 실제 lrzsz 와 맞대어 보지 않았고, 응답 없는 서버·tmux 에서 전송 상태로 남음
 - **Status**: resolved
--- a/cli-manager-cr/CLAUDE.md
+++ b/cli-manager-cr/CLAUDE.md
@@ -49,7 +49,7 @@
 | [CHANGELOG.md](./CHANGELOG.md) | 버전 이력 (배포할 때마다 한 절) |
 | [.claude/skills/dariterm-release/SKILL.md](./.claude/skills/dariterm-release/SKILL.md) | **배포 절차 skill** (`dariterm-release`): 검증 → 성격별 커밋 → 버전 올림·MSIX·설치 파일 → 배포 문서·스토어 문구·설명서·도움말 → push → 릴리스 저장소 게시(Chrome)·확인 → Partner Center 제출 안내 (1.2.0 배포에서 검증, D161·D166) |
 | [docs/releases/](./docs/releases/1.2.0.md) | 버전별 배포 안내(배포 파일·SHA256·설치·업그레이드·배포 전 확인). 최신 [1.2.0](./docs/releases/1.2.0.md) (D161, 2026-11-28, MSIX + 설치 파일, 같은 날 SSH 키 D162·시리얼 HEX D163·XMODEM D164 를 넣어 다시 만듦 D166, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.1.0](./docs/releases/1.1.0.md) (D123-1, 2026-11-25 에 11-25 변경을 합쳐 다시 만듦 D133, MSIX 만, 2026-11-25 스토어 제출·인증 끝남), 이전 [1.0.0](./docs/releases/1.0.0.md) (D106-1) |
-| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4** |
+| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173) |
 | [docs/host-settings/](./docs/host-settings/README.md) | 빌드 PC 에 설치한 도구(NSIS 등), 라이선스 서명 비밀키 위치, 점검·설치 스크립트 |
 | [.claude/known-issues.md](./.claude/known-issues.md) | 알려진 지뢰 |
 
--- a/CLAUDE.md
+++ b/CLAUDE.md
@@ -114,6 +114,6 @@
 
 > `cli-manager`(BrightTerm v1.1.0 이식물, 옛 TermGo)는 2026-11-13 사용자 지시로 폴더를 삭제했다. git 이력에는 남아 있지만 **clean-room 규칙상 이력에서도 열람·복원하지 않는다**.
 
-**KI 번호는 레포 전체에서 이어진다.** 다음 번호: KI-014.
+**KI 번호는 레포 전체에서 이어진다.** 다음 번호: KI-016.
 공통 항목은 `.claude/known-issues.md`, 프로젝트 항목은 `<project>/.claude/known-issues.md`.
 WIP 재개 시 모두 스캔: `grep -l 'Status\*\*: in-progress' .claude/wip/*.md */.claude/wip/*.md`
```

---

## E. 검증 (원본 PC 에서 한 것)

- 작업 폴더 = git 1.2.0 + 2026-12-02-1 적용 상태에서 D168~D173 을 차례로 구현(각 단계마다 아래 검증 + 빌드).
- 마지막 상태: `go build`·`go vet`(windows·linux) 오류 없음, `go test ./...` 20개 패키지 통과(클립보드 `TestClipboardInfoIsFastForText` 는 KI-013 으로 가끔 실패·단독 재실행 통과). `-race` 는 이 PC 에 gcc 가 없어 못 함.
- `npx tsc --noEmit` 오류 없음, vitest **70개 파일 533개 통과**. `wails build` 성공(`build/bin/dariterm.exe`).
- 패치 자체 시험: git 사본 + 2026-12-02-1 을 계획서대로 적용한 사본(최상위 CLAUDE.md 는 git 그대로)에 이 계획서만 넣고 §C.1 을 실행 → 원본 PC 와 40개 파일이 모두 같음(줄바꿈 제외).
- 실제 앱: D168 은 사용자가 확인(키를 다시 골라 저장하니 이름이 보임). D169·D170·D172 되돌리기·D173 은 §F 로 확인 필요.

## F. 적용 뒤 수동 확인 (다른 DariTerm 을 끄고)

| # | 조작 | 기대 |
|---|---|---|
| 1 | 서버 편집 > 로그인 > 키 파일 > [키 파일 선택] → `~/.ssh/id_ed25519` | 버튼 옆 `id_ed25519 (저장하면 적용)` → [저장] → 다시 열면 `저장된 키 파일: id_ed25519` |
| 2 | 이 변경 전에 저장했고 키 파일이 `~/.ssh` 에 있는 서버 열기(보관함 열림) | 잠깐 뒤 `저장된 키 파일: {이름}`, 저장하면 남음 |
| 3 | 키 파일이 `~/.ssh` 밖이었던 예전 서버 | `저장된 키 사용 중` + 아래 안내(같은 파일을 다시 고르면 기록) |
| 4 | 서버 A 에서 1 처럼 저장, 서버 B 에서 "저장된 계정 사용" > A 의 키 계정 | 드롭다운 아래 `저장된 키 파일: {이름}`, 저장하면 B 에도 남음 |
| 5 | 전 버전에서 키 계정이 비밀번호 계정으로 바뀐 데이터로 실행 | 토스트 "…SSH 키 계정 N개를 되돌렸습니다…", 설정 > 보안에서 `키` 배지 |
| 6 | [SSH 키 만들기]로 키 K → 키 미등록 서버 X 에 "저장된 계정 사용" > K → 접속 → 비밀번호 입력·저장 | 서버 출력보다 먼저 `● 이 서버는 SSH 키 계정 "K"을(를) 씁니다 … 다음부터 묻지 않습니다` 가 끝까지, K 는 키 계정 그대로 |
| 7 | 6 의 창에서 우클릭 > 공개 키를 이 서버에 등록… → 다시 접속 | 비밀번호 없이 접속 |
| 8 | 공통 비밀번호 계정 P 를 Y·Z 가 공유, Y 에서 다른 비밀번호를 입력·저장 | `● 공통 계정 "P"은(는) 그대로 두고 …`, Z 는 P 그대로 |
| 9 | 경유 서버를 거치는 서버 접속 | `● 경유 서버 … 를 거쳐 연결 중...` 이 한 줄 |
| 10 | 가져오기 > ssh config(IdentityFile 있음), 보관함 열림 | 가져온 서버의 로그인 탭에 `저장된 키 파일: {IdentityFile 이름}` |

---

## G. 부록 — 패치 전문

`<!-- FILE: 경로 -->` 다음의 `~~~~~~~~` 사이가 패치 전부다(저장소 최상위 기준, 패치 안의 경로는 `a/cli-manager-cr/…`, 최상위는 `a/CLAUDE.md`). §C.1 로 꺼낸다.

<!-- FILE: ssh-key-account.patch -->
~~~~~~~~diff
--- a/cli-manager-cr/.claude/known-issues.md
+++ b/cli-manager-cr/.claude/known-issues.md
@@ -5,6 +5,17 @@
 ---
 
 ## ✅ ACTIVE
+
+### KI-014: 같은 데이터 폴더로 DariTerm 을 두 개 띄우면 저장이 서로 지워짐
+- **Status**: active
+- **Severity**: high (서버 목록·설정·계정 연결이 말없이 되돌려짐)
+- **Module**: main.go(단일 실행 잠금 없음), internal/store(store.go — 메모리의 전체 목록을 통째로 씀), internal/vault
+- **Trigger areas**: 스토어판·설치판·개발 빌드를 함께 띄울 때, 앱 시작·저장·창 배치 저장, 데이터 파일(store.json·vault.json)을 다루는 코드
+- **증상**: 한 앱에서 고친 서버 설정이 나중에 다시 열면 예전 값으로 돌아가 있다. 2026-12-02: 스토어판 1.2.0(11-30 부터 실행)과 새 빌드를 함께 띄운 동안 새 빌드에서 저장한 DC1_MSD02(224) 의 계정 연결이 사라졌다(store.json = 비밀번호·계정 없음, 볼트에는 10:19:58 의 비밀번호 항목이 연결 없이 남음).
+- **원인**: 앱마다 `%APPDATA%\DariTerm\data\store.json`(스토어판도 가상화 없이 같은 파일)을 시작할 때 읽어 메모리에 두고, 무엇이든 저장할 때(서버 저장·마지막 접속 시각·창 배치) 메모리의 전체 내용으로 파일을 다시 쓴다. 다른 앱이 쓴 내용을 다시 읽지 않는다. Wails 단일 실행 잠금(SingleInstanceLock)을 쓰지 않는다.
+- **대처**: DariTerm 은 하나만 띄운다(작업 관리자에서 `dariterm.exe` 가 하나인지, 스토어판 경로 `C:\Program Files\WindowsApps\…` 가 함께 떠 있지 않은지 확인). 고치려면 ① 같은 데이터 폴더당 한 개만 실행(두 번째 실행은 기존 창을 앞으로) ② 쓰기 전에 파일이 밖에서 바뀌었는지 보고 다시 읽기. 이미 배포된 1.2.0 은 ① 이 없어 ② 가 있어야 섞여 떠도 덜 잃는다.
+- **History**:
+  - 2026-12-02: D168~D170 확인 중 발견(계획서 2026-12-02-2-ssh-key-account §A — D170 조사). 사용자에게 보고하고 수정 제안 — 답 대기
 
 ### KI-013: 클립보드 시험이 `go test -race ./...` 전체 실행에서 가끔 실패함
 - **Status**: active
@@ -22,6 +33,18 @@
 (없음)
 
 ## ✔️ RESOLVED
+
+### KI-015: 접속 때 물은 비밀번호를 저장하면 키 계정·공통 계정이 그 서버의 비밀번호 계정으로 바뀜
+- **Status**: resolved
+- **Severity**: high (공통 계정·SSH 키 계정이 말없이 바뀌어 목록에서 사라진 것처럼 보이고, 같은 계정을 쓰는 다른 서버에도 영향)
+- **Module**: internal/app/ssh_app.go (전 saveCredentialForHost)
+- **Trigger areas**: SSH 접속 중 비밀번호 요청 창의 "암호화해 저장", 계정 공유("저장된 계정 사용"), SSH 키 만들기·등록
+- **증상**: 키 계정(또는 공통 비밀번호 계정)을 쓰는 서버에 접속할 때 비밀번호를 묻고 "저장"하면, 그 계정이 "{서버 별칭} · 비밀번호" 로 바뀐다. 2026-12-02 이 PC: 10:53:25 DC1_MSP01(215) 키 계정(4대 공유), 10:55:20 새로 만든 키 A → "DC1_MSD02(224)".
+- **원인**: 연결된 계정의 id 로 kind=password·이름=별칭을 저장했다. 개인 키 필드는 건드리지 않아 비밀 객체에 남았다.
+- **History**:
+  - 2026-12-02: 사용자 보고("만든 ssh 키(A)가 안 보이는데?", "공통 비밀번호를 사용하려고 만든 것인데, 없어지면 안 되지 않나?")로 발견
+  - 2026-12-02: resolved — D172 `saveAskedPassword`(키 계정은 저장 안 함, 공통 계정은 그대로 두고 새 계정) + `repairKeyCreds`(볼트가 열릴 때 되돌림). 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md
+
 
 ### KI-012: ZMODEM 이 실제 lrzsz 와 맞대어 보지 않았고, 응답 없는 서버·tmux 에서 전송 상태로 남음
 - **Status**: resolved
--- a/cli-manager-cr/CHANGELOG.md
+++ b/cli-manager-cr/CHANGELOG.md
@@ -7,10 +7,15 @@
 
 ## 미배포 (2026-12-02 작업분, 버전 미정)
 
+### 새 기능
+- **서버 편집 > 로그인에서 고른 키 파일 이름이 보인다**: [키 파일 선택]으로 고른 파일이 "저장된 키 파일: id_ed25519" 처럼 버튼 옆에 남아, 다시 열어도 어떤 키를 골랐는지 알 수 있다. 가져오기로 넣은 키도 파일 이름이 남는다. 이 기능 전에 저장한 서버는 `.ssh` 폴더에서 같은 키가 든 파일을 찾아 이름을 보여 주고, 저장하면 기억한다. "저장된 계정 사용"으로 키 계정을 골라도 그 계정의 파일 이름이 보인다. 이름을 모를 때는 기록하는 방법을 안내한다. (D168·D169·D170)
+
 ### 바뀐 것
 - **도움말 본문**을 처음 쓴 원래 글로 바꿨다 — 명령 모음의 "변수", 매크로의 "단축키" 같은 소제목과 예시가 더 들어 있다. 1.2.0 의 "SSH 키 만들기와 서버에 등록", "시리얼 HEX 보기·HEX 보내기·XMODEM" 항목은 그대로다. (D167)
 
 ### 수정
+- 접속할 때 터미널에 나오는 안내(경유 서버·프록시·비밀번호 저장 등)가 긴 경우 앞뒤가 잘려 보이던 문제 — 안내마다 `●` 로 시작하는 한 줄로 나온다. (D173)
+- **접속할 때 물은 비밀번호를 "저장"하면, 그 서버가 쓰던 SSH 키 계정이나 여러 서버가 함께 쓰는 공통 계정이 그 서버의 비밀번호 계정으로 바뀌던 문제**: 키 계정이면 저장하지 않고 공개 키 등록을 안내하고, 공통 계정이면 그대로 둔 채 그 서버 전용 계정을 따로 만든다. 이미 바뀐 키 계정은 보관함을 열 때 키 계정으로 되돌리고 알린다. (D172)
 - 도움말 창에서 항목 제목이 본문 소제목만 한 크기(14px)로 작게 보이던 문제. (D167)
 
 ## 1.2.0 — 2026-11-28
--- a/cli-manager-cr/CLAUDE.md
+++ b/cli-manager-cr/CLAUDE.md
@@ -49,7 +49,7 @@
 | [CHANGELOG.md](./CHANGELOG.md) | 버전 이력 (배포할 때마다 한 절) |
 | [.claude/skills/dariterm-release/SKILL.md](./.claude/skills/dariterm-release/SKILL.md) | **배포 절차 skill** (`dariterm-release`): 검증 → 성격별 커밋 → 버전 올림·MSIX·설치 파일 → 배포 문서·스토어 문구·설명서·도움말 → push → 릴리스 저장소 게시(Chrome)·확인 → Partner Center 제출 안내 (1.2.0 배포에서 검증, D161·D166) |
 | [docs/releases/](./docs/releases/1.2.0.md) | 버전별 배포 안내(배포 파일·SHA256·설치·업그레이드·배포 전 확인). 최신 [1.2.0](./docs/releases/1.2.0.md) (D161, 2026-11-28, MSIX + 설치 파일, 같은 날 SSH 키 D162·시리얼 HEX D163·XMODEM D164 를 넣어 다시 만듦 D166, 스토어 제출·릴리스 저장소 게시는 사용자), 이전 [1.1.0](./docs/releases/1.1.0.md) (D123-1, 2026-11-25 에 11-25 변경을 합쳐 다시 만듦 D133, MSIX 만, 2026-11-25 스토어 제출·인증 끝남), 이전 [1.0.0](./docs/releases/1.0.0.md) (D106-1) |
-| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4** |
+| [docs/import-plans/](./docs/import-plans/) | 수정 계획서(원인·코드·테스트). 2026-11-16 의 3건은 구현 완료(D84~D90), 2026-11-17 의 2건도 구현 완료(D92~D94, 화면 보호기 오인 판정 안 C 만 보류), 2026-11-18 의 6건(터미널 찾기 수정 4건 — 버튼·강조 색 D96·스크롤 막대 표시·남는 표시, 잠금 화면 Caps Lock 안내 D97, 서버 timeout 뒤 자동 재연결 D98, 출력 기록 설정을 열린 세션에 곧바로 적용 D99, 로그 내려 쓰기 주기 설정 D100)은 1.0.0 에 빠져 있어 2026-11-23-import-1118-features.md 한 문서로 넣었다(설계·코드·패치 포함), 2026-11-19·20 의 3건도 구현 완료(D101~D105, 앱 수동 검증은 각 계획서의 수동 표), 2026-11-23 의 13건(PPK D106-2, Pageant D107-2, 시리얼 흐름 제어 D108, SOCKS 동적 포워딩 D109, 프록시 경유 D110, 에이전트 전달 D111, 로그 줄 시각 D112, 키워드 강조 D113, ZMODEM D114, 스토어 업데이트 D115, 바둑판 삭제 D116, 열 위치 선택 삭제 D117, 인코딩 EUC-JP·GBK·Big5 D118)도 코드 반영·자동 검증 완료(버전 1.1.0 에 포함, 앱 수동 검증은 각 계획서 §H). 이어서 KI-011 수정(D120-1)과 2026-11-23-1~4(+ 버튼 그룹 D119, 로그 구역·ANSI 저장 D120-2, 최대화 아이콘 D121, 창 수 배지 D122)도 반영. 2026-11-25 의 8건도 반영(ZMODEM 실제 lrzsz 검증·취소 뒤처리 D123-2·응답 시한·tmux 안내 D125, 찾기 클립보드는 D120-1 로 이미 반영, 단축키 설정 D126, 끊김 까닭 D127, Xshell 가져오기 D128·포워딩 D129, 왼쪽 열 너비 D130, 서버 목록 구역 접기 D131·구분선 D132 — 앱 수동 검증은 ZMODEM·Xshell(1·5·6) 완료, 나머지는 각 계획서 §H). 2026-11-26 의 3건(스토어 확인 PowerShell 을 패키지 안에서 D134, Xshell `.xsh` 파일 종류, 공개 릴리스 저장소로 업데이트 확인 D135)과 2026-11-27 의 20건(포워딩 정보·연결 수·전송량 D136·D137·D142·D143·D151, 명령 변수 D138, 로그인 스크립트 D139·보관함 값 D148, 출력 트리거 D140·Windows 알림 D145·서버별 D149, 매크로 D141·일괄 입력 D146·단축키 D147, gcc `-race` D144, 가져오기 로그인 스크립트 감지 D150, 프록시 명령 D152, ProxyJump 체인 D153, 화면 보호기 잠금 판정 D154, 도움말 창·정렬·FAQ·그림·크기 조절 D155~D159, 세션 전송량 D160)도 반영(앱 수동 검증은 각 계획서 §H). **도움말 본문 `locales/help/{ko,en}.md` 는 처음에 이 저장소에서 새로 썼다가(D155), 2026-12-02 에 계획서를 만든 PC 의 원본 글로 바꾸고 1.2.0 주제 2개를 끼웠다(D167, [2026-12-02-1](./docs/import-plans/2026-12-02-1-help-original-restore.md)). 도움말 제목 스타일은 h3·소제목 h4**. 이어서 [2026-12-02-2](./docs/import-plans/2026-12-02-2-ssh-key-account.md) **SSH 키·계정 묶음**(D168~D173, 처음에 -2~-6 다섯 계획서로 썼다가 하나로 합침): 서버 편집 > 로그인에 [키 파일 선택]으로 고른 **파일 이름**을 "저장된 키 파일: {이름}" 으로 보인다(서버 항목 `keyFile`, 경로 없이, D168) · 이름이 없는 예전 서버는 `key.matchFile` 로 `~/.ssh` 에서 같은 키 파일을 찾는다(D169) · "저장된 계정 사용"(공유 키 계정)에서도 계정의 파일 이름을 보이고 모르면 기록 방법을 안내(D170) · **접속 때 물은 비밀번호를 저장해도 키 계정·공통 계정을 덮어쓰지 않고**, 이미 바뀐 키 계정은 보관함을 열 때 되돌린다(D172, KI-015) · 접속 중 안내를 `● …` 한 줄(CRLF)로 감싸고 비밀번호 저장 안내를 셸 출력보다 먼저(D173) |
 | [docs/host-settings/](./docs/host-settings/README.md) | 빌드 PC 에 설치한 도구(NSIS 등), 라이선스 서명 비밀키 위치, 점검·설치 스크립트 |
 | [.claude/known-issues.md](./.claude/known-issues.md) | 알려진 지뢰 |
 
--- a/cli-manager-cr/docs/decisions.md
+++ b/cli-manager-cr/docs/decisions.md
@@ -197,3 +197,8 @@
 | D165 | 2026-11-28 | **세션 복원은 바꾸지 않음, 설명서를 1.2.0 기준으로**: "마지막 화면 배치 복원"(lifecycle.md §3, 기본 켬)이 이미 탭·분할·저장된 서버·로컬 셸을 다시 연다. 즉석 접속·화면 내용은 비밀번호·개인 정보 때문에 명세대로 복원하지 않는다. 사용 설명서(user-guide ko/en)·매뉴얼 원문(scenarios ko/en)이 1.0.0 기준이라 1.1.0·1.2.0 기능 절(자동화·포워딩·프록시·ZMODEM·SSH 키·시리얼 도구·도움말)을 넣고, 없어진 "바둑판으로"·바뀐 PPK 안내를 고치고, `tools/manual/build.mjs` 로 HTML·PDF 를 다시 만들었다(22개 영역). 도움말에 `ssh-keys`·`serial-tools` 두 주제(30개) | 추천 목록에서 "세션 복원 없음"은 잘못 본 것이었다(사용자에게 알림). 사용자 지시("수정했으면 메뉴얼과 help도 수정해줘") |
 | D166 | 2026-11-28 | **1.2.0 을 같은 번호로 다시 만듦**: D162~D165 를 넣고 `mingw32-make msix`(VERSION 없이)·`mingw32-make installer` → `DariTerm-1.2.0.0.msix`(8,146,439 바이트, SHA256 `CFF86FBE…871B4A8E`), `DariTerm-1.2.0-amd64-installer.exe`(9,791,879 바이트, SHA256 `135565D3…D211BC8A`, 업데이트 저장소 포함), zip(`5E065AF1…F4C5D78B`). D161 의 첫 패키지는 덮어써서 올리지 않는다. CHANGELOG 1.2.0·releases/1.2.0.md·listing(새 기능 영어 1,089자·한국어 613자로 다시 씀, 설명·기능 목록 16개)·store README §5 갱신 | 사용자 지시("이것도 1.2.0에 포함해줘"). 스토어 제출·릴리스 저장소 게시 전이라 D133 과 같이 번호를 올리지 않는다 |
 | D167 | 2026-12-02 | **도움말 본문을 원본 글로 되돌리고, 도움말 제목 스타일을 그려지는 태그에 맞춤**: 2026-11-27 계획서에 도움말 본문 전체가 없어 이 저장소에서 새로 쓴 `locales/help/{ko,en}.md`(D155)를, 계획서를 만든 PC 의 원본 글로 바꿨다. 원본에 없던 1.2.0 주제 `ssh-keys`(D162)·`serial-tools`(D163·D164)는 이 저장소의 글 그대로 agent·serial 다음에 끼워 항목 30개·id·순서를 유지했다. 도움말 창은 항목 제목을 h3, `###` 소제목을 h4 로 그리는데 `settings.css` 는 h2·h3 에 스타일을 주어 제목이 14px 로 작게 보였다 → `.help-body h3`(17px)·`h4`(14px)·`li > ul` 로 고침. 명세 `spec/ui/help.md` 도 원본의 자세한 판에 1.2.0 주제·HP11 을 더해 바꿈. 시험 `help.test.ts` 에 원본 소제목·새 주제 위치를 지키는 4개 추가 | 사용자 요청("git에 업데이트가 필요한 사항은 import-plans에 md파일로 최대한 자세하게"). 두 사본 비교(내용이 다른 파일 104개)에서 동작이 다른 곳은 도움말 CSS 하나였고, 나머지 코드는 같은 동작을 달리 쓴 것이었다(계획서 §E). 로컬 `be.proxy.cmdStart` 문구의 `{error}` 는 `i18n.Errorf` 가 원인을 이미 붙여 두 번 찍히므로 git 판이 맞다. 원본 PC 에서 git 사본에 적용해 tsc·vitest 69파일 520개 통과. 계획서 docs/import-plans/2026-12-02-1-help-original-restore.md |
+| D168 | 2026-12-02 | **서버 편집 > 로그인에 고른 키 파일 이름을 보인다**: 키는 볼트에 내용만 저장돼, 키 파일을 이미 골랐어도 다시 열면 "저장된 키 사용 중"만 보여 어떤 키인지 확인할 수 없었다(비밀번호 계정이어도 같은 문구). 서버 항목에 선택 필드 `keyFile`(파일 이름만, 경로 없음, 표시용 — data/store.md §3)을 두고, [키 파일 선택]으로 고른 파일 이름을 "저장된 키 파일: {이름}" 으로 보인다. 고른 직후는 "{이름} (저장하면 적용)", 붙여 넣거나 고친 키는 "붙여 넣은 키 (저장하면 적용)"(이름 저장 안 함). "저장된 키"는 연결된 볼트 항목이 key 종류일 때만. 가져오기(ssh config·PuTTY·SecureCRT·AWS)도 키를 볼트에 넣으면 keyFile 을 둔다. 문구 3개(10개 언어), 도움말 auth 항목 한 줄, 시험(화면 8개·Go 2개) | 사용자 요청("키파일을 선택했다면 해당 키파일을 보여줘서 이미 선택 했었다는 것을 확인 시켜줘", 이어서 "저장 위치가 아니라 키 파일 선택을 누르면 나오는 항목중에 하나가 표시 되면 된다" → 경로가 아니라 파일 이름). 볼트 항목에 두는 안은 볼트 형식이 원래 앱과의 호환 형식(data/vault.md)이라 고르지 않았다. 키 지문(`key.publicKey`)을 함께 보이는 안은 요청 범위 밖이라 넣지 않았다. 이미 저장된 서버는 이름이 없어 "저장된 키 사용 중" 그대로이고, 키 파일을 한 번 다시 고르면 남는다. 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
+| D169 | 2026-12-02 | **이름이 기록되지 않은 저장된 키는 `~/.ssh` 에서 같은 키 파일을 찾아 보인다**: D168 전에 저장한 서버는 `keyFile` 이 없어 여전히 "저장된 키 사용 중"만 보였다(사용자: DC1_MSP01(215) 스크린샷 + "동일한데?", "이 변경 전에 저장한 것이다"). 새 IPC `key.matchFile(credId)` — 볼트의 키와 `~/.ssh` 의 파일을 비교해(① 내용 같음 ② 공개 키 지문 같음 ③ 지문이 같은 `.pub` 의 짝 파일) 이름을 돌려준다(`internal/sshconn/keyfind.go` `FindKeyFile`, `internal/app/channels_keys.go` `matchKeyFile`). 서버 편집은 저장된 키에 이름이 없고 보관함이 열려 있으면 물어 "저장된 키 파일: {이름}" 으로 보이고, 저장하면 `keyFile` 로 남긴다. 시험: Go 5개(찾기 4·채널 1), 화면 2개 | 다시 고르게 하는 안(D168 그대로)은 저장된 서버마다 손이 가고 "확인"이 되지 않아 고르지 않았다. 폴더는 키 파일 선택 창이 여는 `~/.ssh` 하나만 본다(다른 폴더에서 골랐으면 못 찾음 — 그때는 한 번 다시 고르면 D168 로 남음). 파일 내용·지문 비교는 이 PC 안에서만 하고 아무것도 보내지 않는다. 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
+| D170 | 2026-12-02 | **"저장된 계정 사용"(공유 키 계정)에서도 키 파일 이름을 보이고, 모를 때는 기록하는 방법을 안내한다**: 사용자가 DC1_MSP01(215) 에서 "저장된 계정 사용"으로 키 계정을 골라 [저장하고 연결]했더니 다시 열어도 "저장된 키 사용 중" 그대로였다(1.2.0 을 끄고 새 앱만으로도). D168 규칙상 공유 계정이면 keyFile 을 비우고 화면에도 이름을 보이지 않았다. 계정의 파일 이름 = 그 계정을 쓰는 서버 중 keyFile 이 있는 첫 서버의 값(`lib/hostSave.ts` `credKeyFile`), 없으면 key.matchFile(D169). 공유 모드에서 키 계정을 고르면 드롭다운 아래에 "저장된 키 파일: {이름}", 저장하면 이 서버 keyFile 로. 이 서버 전용 모드도 같은 계정을 쓰는 다른 서버의 이름을 쓴다. 이름을 모르면 안내 문구 2개(10개 언어: `host.keyOwnUnknown`·`host.keySharedUnknown`). 시험 화면 3개 | 계정별 이름을 볼트 항목이나 store.json 의 새 최상위 키에 두는 안은 고르지 않았다(볼트는 원래 앱 호환 형식, 새 최상위 키는 동기화·백업 범위를 따로 정해야 함) — 서버 keyFile 에서 모으면 동기화도 그대로 따라간다. MSP01 의 키는 기능 전(09:30)에 ~/.ssh 밖에서 고른 것이라 이름을 알 곳이 없어, 한 번 다시 골라야 한다(안내가 그 방법을 보인다). 조사 중 확인: 1.2.0(스토어판)과 새 앱을 함께 띄우면 나중에 쓴 쪽이 store.json 을 통째로 덮어 MSD02 의 계정 연결이 끊겼다 — 단일 실행 잠금은 별도. 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
+| D172 | 2026-12-02 | **접속 때 물은 비밀번호 저장이 키 계정·공통 계정을 덮어쓰지 않게 하고, 이미 바뀐 키 계정을 되돌린다**: 사용자가 [SSH 키 만들기]로 키 A 를 만들고 서버 수정 > 저장된 계정 사용 > A 로 저장한 뒤 접속하자 비밀번호를 물었고(키를 서버에 아직 등록하지 않음), 입력·저장하니 A 가 목록에서 사라졌다 — "공통 비밀번호를 사용하려고 만든 것인데, 없어지면 안 되지 않나?". 원인: `internal/app/ssh_app.go` `saveCredentialForHost` 가 서버에 연결된 계정의 id 로 kind=password·이름=별칭을 저장해 키 A 가 "DC1_MSD02(224) · 비밀번호" 가 됐다(10:55:20). MSP01 의 키 계정(4대 공유)도 10:53:25 에 같은 일. 개인 키는 nil 입력이라 비밀 객체에 남았다. 고침: `saveAskedPassword` — 키 계정이면 저장 안 함 + 공개 키 등록 안내, 다른 서버도 쓰는 비밀번호 계정이면 그대로 두고 새 계정을 이 서버에만 연결, 이 서버만 쓰는 비밀번호 계정이면 갱신(전과 같음). 되돌리기 `repairKeyCreds`(credrepair.go): 볼트가 열릴 때 kind=password + 개인 키 있음 + 인증 key 서버가 씀 → kind=key, 토스트. 문구 4개(10개 언어), Go 시험 4개 | 사용자 선택(AskUserQuestion): "D172 키 계정 덮어쓰기 막기 + 되돌리기". 키 계정 서버에서 물은 비밀번호를 새 계정으로 저장하고 인증을 password 로 바꾸는 안은 고르지 않았다 — 사용자가 고른 키 설정을 말없이 바꾼다. 되돌리기 조건에 "인증 key 서버가 씀"을 넣은 까닭: 서버를 키에서 비밀번호로 바꾸며 같은 계정을 다시 쓴 경우에도 개인 키가 남아 있어 그것만으로는 가릴 수 없다. 되돌린 키 A 의 원래 이름은 남아 있지 않다(볼트 .bak 도 이미 바뀐 뒤). D171(같은 키면 계정 안 나눔)·KI-014(단일 실행)·만든 키 안내는 이번에 하지 않음. 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
+| D173 | 2026-12-02 | **접속 중 안내를 한 줄씩 줄바꿈으로 끝내고, 물은 비밀번호 저장 안내를 셸 출력보다 먼저 낸다**: D172 의 안내 "이 서버는 SSH 키 계정 "samsung-key"을(를) 씁니다. … 다음부" 가 앞뒤로 잘려 보였다(사용자 보고). 원인: 접속 중 안내(Dialer 의 notify)는 받은 글자를 그대로 터미널에 썼고(`pSession.writeOutput`), 비밀번호 저장 안내는 셸을 연 **뒤**에 나왔다. 접속이 끝나면 세션이 "접속 중" 줄을 지우려고 `\r\x1b[2K` 를 쓰는데(session.go, session.md §3), 줄바꿈 없는 긴 안내는 두 줄로 꺾인 상태라 마지막 줄이 지워졌다. 경유 서버·프록시·에이전트 전달 안내도 같은 경로였다. 고침: `session.DialNotice` — 줄바꿈으로 끝나지 않는 안내는 `● ` + 정보 색 + CRLF 로 감싼다(포트 포워딩처럼 이미 꾸민 글은 그대로), Dialer 에 이 함수를 거쳐 넘긴다. `afterSshLogin` 은 셸을 열기 전으로 옮겼다. 시험 1개 | 안내마다 호출하는 쪽에서 감싸는 안은 고르지 않았다(sshconn 의 여러 곳·앞으로 더할 안내 모두 같은 실수를 할 수 있다). 계획서 docs/import-plans/2026-12-02-2-ssh-key-account.md |
--- a/cli-manager-cr/frontend/src/ipc/fakeBackend.ts
+++ b/cli-manager-cr/frontend/src/ipc/fakeBackend.ts
@@ -264,6 +264,7 @@
       const kind = i.type === 'rsa' ? 'ssh-rsa' : 'ssh-ed25519';
       return { cred: { ...meta }, publicKey: `${kind} AAAAC3NzaC1lZDI1NTE5AAAAIFAKEKEYFORTESTS user@pc`, fingerprint: 'SHA256:fakeFingerprintForTests' };
     },
+    'key.matchFile': () => '',
     'key.publicKey': () => ({ publicKey: 'ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIFAKEKEYFORTESTS user@pc', fingerprint: 'SHA256:fakeFingerprintForTests' }),
     'key.install': () => ({ status: 'added', fingerprint: 'SHA256:fakeFingerprintForTests' }),
     // 시리얼 도구(D163·D164): 화면 확인용으로 상태만 바꾼다.
--- a/cli-manager-cr/frontend/src/ipc/types.ts
+++ b/cli-manager-cr/frontend/src/ipc/types.ts
@@ -46,6 +46,8 @@
   username: string;
   authType: AuthType;
   credentialId?: string | null;
+  /** 이 서버 전용 키를 불러온 파일의 이름(경로 없이, 표시용, store.md §3 keyFile, D168). 키 내용은 볼트에만 있다. */
+  keyFile?: string;
   jumpHostId?: string | null;
   jumpDirect?: unknown;
   /** 프록시 경유 설정(store.md §3 proxy). 없으면 바로 연결. */
--- a/cli-manager-cr/frontend/src/lib/hostSave.ts
+++ b/cli-manager-cr/frontend/src/lib/hostSave.ts
@@ -25,6 +25,12 @@
   sharedCredId: string | null;
   password: string;
   privateKey: string;
+  /**
+   * privateKey 를 [키 파일 선택]으로 불러왔고 그 뒤 고치지 않았으면 그 파일 이름(D168). 붙여 넣었거나 고쳤으면 비운다.
+   * 새 키 없이 저장된 키를 그대로 쓸 때는 ~/.ssh 에서 찾은 같은 키의 파일 이름(key.matchFile, D169) — 원래 이름이 없을 때만 쓰인다.
+   * 저장된 계정 사용(공유)이면 고른 키 계정의 파일 이름(다른 서버의 keyFile 또는 ~/.ssh 에서 찾은 이름, D170).
+   */
+  keyFile?: string;
   passphrase: string;
   encoding: Host['encoding'];
   termType: string;
@@ -64,6 +70,35 @@
   return meta.id;
 }
 
+/** 파일 경로에서 파일 이름만(Windows `\`·`/` 모두). 키 파일 표시용(D168). */
+export function keyFileName(path: string): string {
+  const parts = path.split(/[\\/]/);
+  return parts[parts.length - 1] ?? '';
+}
+
+/**
+ * 키 계정의 파일 이름(D170): 그 계정을 쓰는 서버 중 keyFile 이 있는 첫 서버의 값. 없으면 undefined.
+ * 계정은 볼트에 있고 볼트 형식은 바꾸지 않으므로(원래 앱과 호환), 이름은 서버 항목에서 모은다.
+ */
+export function credKeyFile(hosts: readonly Host[], credId: string | null | undefined): string | undefined {
+  if (!credId) return undefined;
+  return hosts.find((h) => h.credentialId === credId && h.keyFile)?.keyFile;
+}
+
+/**
+ * 저장할 keyFile(D168·D170): SSH·텔넷의 키 파일 인증일 때만 남긴다.
+ * 저장된 계정 사용(공유)이면 그 계정의 파일 이름(호출한 쪽이 keyFile 로 넘김, D170).
+ * 이 서버 전용이면: 새 키를 저장했으면 그 키를 불러온 파일 이름(붙여 넣었으면 없음), 새 키 없이 같은 계정을 계속 쓰면 원래 값.
+ */
+function keyFileAfterSave(i: SaveInput, newKeySaved: boolean, credentialId: string | null): string | undefined {
+  const isNet = i.protocol === 'ssh' || i.protocol === 'telnet';
+  if (!isNet || i.authType !== 'key' || !credentialId) return undefined;
+  if (i.accountMode === 'shared') return i.keyFile?.trim() || undefined;
+  if (newKeySaved) return i.keyFile?.trim() || undefined;
+  if (credentialId !== (i.original?.credentialId ?? null)) return undefined;
+  return i.original?.keyFile || i.keyFile?.trim() || undefined;
+}
+
 /** 저장을 수행하고 새 서버 객체를 돌려준다. 호출한 쪽이 목록 반영·대화상자 닫기를 맡는다. */
 export async function buildHostFromForm(i: SaveInput): Promise<Host> {
   const isNet = i.protocol === 'ssh' || i.protocol === 'telnet';
@@ -92,6 +127,7 @@
   // 매번 묻기는 저장된 계정 연결을 끊는다(§1.5 6번). 에이전트는 기존 연결 유지.
   if (isNet && i.authType === 'ask') credentialId = null;
   if (!isNet) credentialId = null;
+  const keyFile = keyFileAfterSave(i, !!ownSecret, credentialId);
 
   // 2) 점프 호스트(SSH 만, §1.5 7번).
   let jumpHostId: string | null = null;
@@ -172,6 +208,7 @@
     username: isNet ? trimmedUser : '',
     authType: isNet ? i.authType : 'ask',
     credentialId,
+    keyFile,
     jumpHostId,
     jumpDirect,
     proxy,
--- /dev/null
+++ b/cli-manager-cr/frontend/src/screens/HostEditor.keyfile.test.tsx
@@ -0,0 +1,208 @@
+// 서버 편집 > 로그인 > 키 파일: 고른 키 파일의 이름을 보이고 저장한다 (D168, spec/ui/host-editor.md §1.2).
+import { beforeEach, describe, expect, it, vi } from 'vitest';
+import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
+import type { Backend, EventName } from '../ipc/backend';
+import { setBackend } from '../ipc/backend';
+import type { CredMeta, Host, Store } from '../ipc/types';
+import { useApp } from '../state/app';
+import { useUi } from '../state/ui';
+import { useWorkspace } from '../state/workspace';
+import { DEFAULT_SETTINGS } from '../lib/defaults';
+import { keyFileName } from '../lib/hostSave';
+import { HostEditor } from './HostEditor';
+
+const KEY_TEXT = '-----BEGIN OPENSSH PRIVATE KEY-----\nAAAA\n-----END OPENSSH PRIVATE KEY-----\n';
+const KEY_PATH = 'C:\\Users\\kai\\.ssh\\id_ed25519';
+
+function host(id: string, extra: Partial<Host> = {}): Host {
+  return {
+    id, alias: 'web1', groupId: null, protocol: 'ssh', host: 'web1.example', port: 22, username: 'deploy',
+    authType: 'key', tags: [], encoding: 'utf-8', termType: 'xterm-256color', keepaliveSec: 30,
+    forwards: [], sort: 1, ...extra,
+  };
+}
+
+const base = (hosts: Host[]): Store => ({ version: 1, groups: [], hosts, snippets: [], knownHosts: [], settings: { ...DEFAULT_SETTINGS }, layout: undefined });
+
+/** 메모리 저장소 백엔드. [키 파일 선택]은 KEY_PATH 를 고른 것으로, key.matchFile 은 match 를 돌려준다. */
+function testBackend(initial: Store, creds: CredMeta[], match = '') {
+  let store: Store = structuredClone(initial);
+  const calls: { channel: string; args: unknown[] }[] = [];
+  const saved: CredMeta[] = [...creds];
+  const invoke = vi.fn(async (channel: string, args: unknown[] = []) => {
+    calls.push({ channel, args });
+    switch (channel) {
+      case 'store.get': return structuredClone(store);
+      case 'store.patch': store = { ...store, ...(args[0] as object) } as Store; return undefined;
+      case 'cred.list': return saved.map((c) => ({ ...c }));
+      case 'cred.save': {
+        const input = args[0] as { id?: string; name: string; kind: 'password' | 'key'; username?: string };
+        const meta: CredMeta = { id: input.id ?? `c-new-${saved.length + 1}`, name: input.name, kind: input.kind, username: input.username, updatedAt: Date.now() };
+        const i = saved.findIndex((c) => c.id === meta.id);
+        if (i >= 0) saved[i] = meta; else saved.push(meta);
+        return meta;
+      }
+      case 'dialog.readKeyFile': return { path: KEY_PATH, text: KEY_TEXT };
+      case 'key.matchFile': return match;
+      case 'local.shells': return [];
+      case 'local.tmuxAvailable': return false;
+      default: return undefined;
+    }
+  });
+  const backend: Backend = {
+    invoke: invoke as unknown as Backend['invoke'],
+    termInput: () => undefined,
+    termResize: () => undefined,
+    reply: () => undefined,
+    on: (_e: EventName, _h: (...a: unknown[]) => void) => () => undefined,
+  };
+  return { backend, calls, getStore: () => store };
+}
+
+async function open(hosts: Host[], creds: CredMeta[], hostId: string | null, match = '', unlocked = true) {
+  const t = testBackend(base(hosts), creds, match);
+  setBackend(t.backend);
+  useApp.setState({
+    booted: true,
+    store: base(hosts),
+    vault: { initialized: true, unlocked, osUnlockAvailable: false, osUnlockEnabled: false },
+    toasts: [],
+  });
+  await act(async () => { await useApp.getState().refreshStore(); });
+  useUi.getState().openEditor({ kind: 'host', hostId, groupId: null });
+  render(<HostEditor hostId={hostId} groupId={null} />);
+  fireEvent.click(screen.getByRole('tab', { name: '로그인' }));
+  return t;
+}
+
+const status = () => screen.getByTestId('key-file-status').textContent;
+const keyCred: CredMeta = { id: 'c-key', name: 'web1', kind: 'key', username: 'deploy', updatedAt: 1 };
+
+describe('키 파일 이름 표시 (D168)', () => {
+  beforeEach(() => {
+    useUi.setState({ editor: null, dialogs: [], menu: null });
+    useWorkspace.setState({ tabs: [], activeTabId: null, sessions: {}, writers: {} });
+  });
+
+  it('keyFileName: 경로에서 파일 이름만', () => {
+    expect(keyFileName(KEY_PATH)).toBe('id_ed25519');
+    expect(keyFileName('/home/kai/.ssh/web.pem')).toBe('web.pem');
+    expect(keyFileName('plain.ppk')).toBe('plain.ppk');
+  });
+
+  it('저장된 키에 파일 이름이 있으면 그 이름을 보인다', async () => {
+    await open([host('h1', { credentialId: 'c-key', keyFile: 'id_ed25519' })], [keyCred], 'h1');
+    await waitFor(() => expect(status()).toBe('저장된 키 파일: id_ed25519'));
+  });
+
+  it('파일 이름이 기록되지 않은 저장된 키는 전처럼 "저장된 키 사용 중"', async () => {
+    await open([host('h1', { credentialId: 'c-key' })], [keyCred], 'h1');
+    await waitFor(() => expect(status()).toBe('저장된 키 사용 중'));
+  });
+
+  it('비밀번호 계정이 연결된 서버에서 키 파일로 바꾸면 "선택된 키 없음"(저장된 키로 보지 않는다)', async () => {
+    const pw: CredMeta = { id: 'c-pw', name: 'web1', kind: 'password', username: 'deploy', updatedAt: 1 };
+    await open([host('h1', { authType: 'password', credentialId: 'c-pw' })], [pw], 'h1');
+    fireEvent.click(await screen.findByRole('button', { name: '키 파일' }));
+    await waitFor(() => expect(status()).toBe('선택된 키 없음'));
+  });
+
+  it('[키 파일 선택]으로 고르면 파일 이름을 보이고, 저장하면 서버에 keyFile 로 남는다', async () => {
+    const t = await open([host('h1', { credentialId: 'c-key', keyFile: 'old.pem' })], [keyCred], 'h1');
+    fireEvent.click(screen.getByRole('button', { name: '키 파일 선택' }));
+    await waitFor(() => expect(status()).toBe('id_ed25519 (저장하면 적용)'));
+    fireEvent.click(screen.getByRole('button', { name: '저장' }));
+    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
+    const saved = t.getStore().hosts.find((h) => h.id === 'h1');
+    expect(saved?.keyFile).toBe('id_ed25519');
+    expect(t.calls.some((c) => c.channel === 'cred.save' && (c.args[0] as { privateKey?: string }).privateKey === KEY_TEXT.trim())).toBe(true);
+  });
+
+  it('고른 뒤 키 내용을 고치면 "붙여 넣은 키"로 보고 파일 이름을 저장하지 않는다', async () => {
+    const t = await open([host('h1', { credentialId: 'c-key', keyFile: 'old.pem' })], [keyCred], 'h1');
+    fireEvent.click(screen.getByRole('button', { name: '키 파일 선택' }));
+    await waitFor(() => expect(status()).toContain('id_ed25519'));
+    fireEvent.change(screen.getByPlaceholderText('-----BEGIN OPENSSH PRIVATE KEY-----'), { target: { value: KEY_TEXT + 'x' } });
+    expect(status()).toBe('붙여 넣은 키 (저장하면 적용)');
+    fireEvent.click(screen.getByRole('button', { name: '저장' }));
+    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
+    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.keyFile).toBeUndefined();
+  });
+
+  it('키를 바꾸지 않고 저장하면 이름을 그대로 둔다', async () => {
+    const t = await open([host('h1', { credentialId: 'c-key', keyFile: 'id_ed25519' })], [keyCred], 'h1');
+    fireEvent.click(screen.getByRole('button', { name: '저장' }));
+    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
+    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.keyFile).toBe('id_ed25519');
+  });
+
+  it('이름이 없는 저장된 키는 ~/.ssh 에서 같은 키를 찾아 보이고, 저장하면 기록한다 (D169)', async () => {
+    const t = await open([host('h1', { credentialId: 'c-key' })], [keyCred], 'h1', 'id_rsa_msp');
+    await waitFor(() => expect(status()).toBe('저장된 키 파일: id_rsa_msp'));
+    expect(t.calls.some((c) => c.channel === 'key.matchFile' && (c.args as string[])[0] === 'c-key')).toBe(true);
+    fireEvent.click(screen.getByRole('button', { name: '저장' }));
+    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
+    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.keyFile).toBe('id_rsa_msp');
+  });
+
+  it('찾지 못하거나 보관함이 잠겨 있으면 "저장된 키 사용 중", 이름이 있으면 찾지 않는다 (D169)', async () => {
+    const t1 = await open([host('h1', { credentialId: 'c-key' })], [keyCred], 'h1', '');
+    await waitFor(() => expect(t1.calls.some((c) => c.channel === 'key.matchFile')).toBe(true));
+    expect(status()).toBe('저장된 키 사용 중');
+    cleanup();
+    const t2 = await open([host('h1', { credentialId: 'c-key' })], [keyCred], 'h1', 'id_rsa_msp', false);
+    await waitFor(() => expect(status()).toBe('저장된 키 사용 중'));
+    expect(t2.calls.some((c) => c.channel === 'key.matchFile')).toBe(false);
+    cleanup();
+    const t3 = await open([host('h1', { credentialId: 'c-key', keyFile: 'id_ed25519' })], [keyCred], 'h1', 'other');
+    await waitFor(() => expect(status()).toBe('저장된 키 파일: id_ed25519'));
+    expect(t3.calls.some((c) => c.channel === 'key.matchFile')).toBe(false);
+  });
+
+  it('저장된 계정 사용: 고른 키 계정의 파일 이름(다른 서버의 keyFile)을 보이고, 저장하면 이 서버에도 남긴다 (D170)', async () => {
+    const shared: CredMeta = { id: 'c-shared', name: '배포 키', kind: 'key', username: 'deploy', updatedAt: 1 };
+    const t = await open([
+      host('h1', { credentialId: 'c-shared' }),
+      host('h2', { alias: 'web2', credentialId: 'c-shared', keyFile: 'deploy_ed25519' }),
+    ], [shared], 'h1');
+    await waitFor(() => expect(status()).toBe('저장된 키 파일: deploy_ed25519'));
+    expect(t.calls.some((c) => c.channel === 'key.matchFile')).toBe(false);
+    fireEvent.click(screen.getByRole('button', { name: '저장하고 연결' }));
+    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
+    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.keyFile).toBe('deploy_ed25519');
+    expect(t.calls.some((c) => c.channel === 'cred.save')).toBe(false);
+  });
+
+  it('저장된 계정 사용: 이름을 모르면 ~/.ssh 에서 찾고, 그래도 없으면 기록 방법을 안내한다 (D170)', async () => {
+    const shared: CredMeta = { id: 'c-shared', name: '배포 키', kind: 'key', username: 'deploy', updatedAt: 1 };
+    const two = [host('h1', { credentialId: 'c-shared' }), host('h2', { alias: 'web2', credentialId: 'c-shared' })];
+    const t1 = await open(two, [shared], 'h1', 'found_key');
+    await waitFor(() => expect(status()).toBe('저장된 키 파일: found_key'));
+    expect(t1.calls.some((c) => c.channel === 'key.matchFile' && (c.args as string[])[0] === 'c-shared')).toBe(true);
+    cleanup();
+    await open(two, [shared], 'h1', '');
+    await waitFor(() => expect(screen.getByTestId('key-file-hint').textContent).toContain('"이 서버에만 저장"에서 [키 파일 선택]'));
+  });
+
+  it('이 서버 전용: 같은 계정을 쓰는 다른 서버에 이름이 있으면 그 이름, 모르면 안내 (D170)', async () => {
+    await open([
+      host('h1', { credentialId: 'c-key' }),
+      host('h2', { alias: 'web1', credentialId: 'c-key', keyFile: 'msp_key' }),
+    ], [keyCred], 'h1');
+    await waitFor(() => expect(status()).toBe('저장된 키 파일: msp_key'));
+    expect(screen.queryByTestId('key-file-hint')).toBeNull();
+    cleanup();
+    await open([host('h1', { credentialId: 'c-key' })], [keyCred], 'h1', '');
+    await waitFor(() => expect(screen.getByTestId('key-file-hint').textContent).toContain('[키 파일 선택]으로 같은 파일을 고르고 저장하면'));
+    expect(status()).toBe('저장된 키 사용 중');
+  });
+
+  it('인증 방식을 비밀번호로 바꿔 저장하면 keyFile 이 없어진다', async () => {
+    const t = await open([host('h1', { credentialId: 'c-key', keyFile: 'id_ed25519' })], [keyCred], 'h1');
+    fireEvent.click(await screen.findByRole('button', { name: '비밀번호' }));
+    fireEvent.change(screen.getByPlaceholderText(/비밀번호|••/), { target: { value: 'pw' } });
+    fireEvent.click(screen.getByRole('button', { name: '저장' }));
+    await waitFor(() => expect(t.calls.some((c) => c.channel === 'store.patch')).toBe(true));
+    expect(t.getStore().hosts.find((h) => h.id === 'h1')?.keyFile).toBeUndefined();
+  });
+});
--- a/cli-manager-cr/frontend/src/screens/HostEditor.tsx
+++ b/cli-manager-cr/frontend/src/screens/HostEditor.tsx
@@ -1,5 +1,6 @@
 // 서버 편집 대화상자. 근거: spec/ui/host-editor.md §1.1~§1.6.
 import { useEffect, useRef, useState } from 'react';
+import { KeyRound } from 'lucide-react';
 import type { AuthType, CredMeta, EnvKind, Host, Protocol } from '../ipc/types';
 import { getBackend, errorMessage } from '../ipc/backend';
 import { useApp } from '../state/app';
@@ -13,7 +14,7 @@
   fallbackAlias, isWslShell, JUMP_DIRECT, portAfterProtocolChange, serialDefaultsFor,
   SERIAL_DEFAULTS, splitBastionInput, splitHostInput, tmuxPlaceholder, validateHostForm, proxyTypeOf, type ProxyConf, type ProxyType, type SerialOpts,
 } from '../lib/hostForm';
-import { applyHost, buildHostFromForm } from '../lib/hostSave';
+import { applyHost, buildHostFromForm, credKeyFile, keyFileName } from '../lib/hostSave';
 import { ForwardsTable, JumpDirectCard, ProxyCard, SerialFields } from './HostEditorParts';
 import { LoginScriptTable } from './LoginScriptTable';
 import { TriggerRuleList } from './SettingsRules';
@@ -99,7 +100,10 @@
   const [creds, setCreds] = useState<CredMeta[]>([]);
   const [password, setPassword] = useState('');
   const [privateKey, setPrivateKey] = useState('');
-  const [keyStatus, setKeyStatus] = useState('');
+  /** 이번에 [키 파일 선택]으로 불러온 파일의 이름과 그때의 내용(내용을 고치면 이름은 저장하지 않는다, D168). */
+  const [keyPick, setKeyPick] = useState<{ name: string; text: string } | null>(null);
+  /** 이름이 기록되지 않은 키 계정을 ~/.ssh 에서 찾은 결과(key.matchFile, D169). 어느 계정의 결과인지 함께 둔다(공유 계정을 바꿔 고를 수 있다, D170). */
+  const [keyMatch, setKeyMatch] = useState<{ credId: string; name: string } | null>(null);
   const [passphrase, setPassphrase] = useState('');
   const modeDecided = useRef(false);
 
@@ -226,7 +230,7 @@
       if (!r) return;
       if (target === 'own') {
         setPrivateKey(r.text);
-        setKeyStatus(r.path);
+        setKeyPick({ name: keyFileName(r.path), text: r.text });
       } else {
         setJump((j) => ({ ...j, keyText: r.text, keyStatus: t('host.keyLoaded') }));
       }
@@ -285,6 +289,9 @@
         sharedCredId,
         password,
         privateKey,
+        keyFile: accountMode === 'shared'
+          ? sharedKeyName
+          : keyPick && keyPick.text === privateKey ? keyPick.name : privateKey.trim() ? undefined : ownKeyName,
         passphrase,
         encoding: encoding as Host['encoding'],
         termType,
@@ -335,6 +342,29 @@
     { value: '', label: t('host.defaultShell', { name: shells[0]?.label ?? t('host.defaultShellName') }) },
     ...shells.map((s) => ({ value: s.path, label: s.label })),
   ];
+  // 이 서버에 저장된 키가 있는지(D168): 연결된 계정이 키 계정일 때. 계정 목록을 아직 못 읽었으면 저장된 인증 방식으로 본다.
+  const origCred = creds.find((c) => c.id === original?.credentialId);
+  const savedKey = !!original?.credentialId && (origCred ? origCred.kind === 'key' : original?.authType === 'key');
+  // 키 계정의 파일 이름(D170): 이 서버의 keyFile → 같은 계정을 쓰는 다른 서버의 keyFile → ~/.ssh 에서 찾은 이름(D169).
+  const matchedFor = (credId: string | null | undefined) => (credId && keyMatch?.credId === credId && keyMatch.name) || undefined;
+  const ownKeyName = savedKey ? original?.keyFile || credKeyFile(hosts, original?.credentialId) || matchedFor(original?.credentialId) : undefined;
+  const sharedCred = accountMode === 'shared' ? creds.find((c) => c.id === sharedCredId) : undefined;
+  const sharedIsKey = sharedCred?.kind === 'key';
+  const sharedKeyName = sharedIsKey ? credKeyFile(hosts, sharedCredId) || matchedFor(sharedCredId) : undefined;
+  // 이름을 모르는 키 계정이면 보관함의 키와 같은 파일을 ~/.ssh 에서 찾는다(D169·D170). 보관함이 잠기면 묻지 않는다.
+  const matchCredId = !vaultOpen
+    ? null
+    : accountMode === 'shared'
+      ? (sharedIsKey && !credKeyFile(hosts, sharedCredId) ? sharedCredId : null)
+      : (savedKey && !original?.keyFile && !credKeyFile(hosts, original?.credentialId) ? original?.credentialId ?? null : null);
+  useEffect(() => {
+    if (!matchCredId) return;
+    let live = true;
+    void getBackend().invoke<string>('key.matchFile', [matchCredId])
+      .then((name) => { if (live) setKeyMatch(name ? { credId: matchCredId, name } : null); })
+      .catch(() => undefined);
+    return () => { live = false; };
+  }, [matchCredId]);
   const credOptions = creds.map((c) => ({ value: c.id, label: `${c.name}${c.username ? ` (${c.username})` : ''} · ${c.kind === 'key' ? t('cred.key') : t('cred.password')}` }));
 
   return (
@@ -459,6 +489,14 @@
                   <option value="">{t('host.choose')}</option>
                   {credOptions.map((o) => <option key={o.value} value={o.value}>{o.label}</option>)}
                 </select>
+                {/* 고른 키 계정의 파일 이름(D170). 모르면 기록하는 방법을 안내한다. */}
+                {authType === 'key' && sharedIsKey && (
+                  <div style={{ marginTop: 6 }}>
+                    {sharedKeyName
+                      ? <KeyFileStatus picked={null} pasted={false} saved savedName={sharedKeyName} />
+                      : <div className="faint small" data-testid="key-file-hint">{t('host.keySharedUnknown')}</div>}
+                  </div>
+                )}
               </Field>
             )}
             {accountMode === 'own' && authType === 'password' && (
@@ -474,8 +512,17 @@
                 <Field label={t('host.keyFile')}>
                   <div style={{ display: 'flex', gap: 10, alignItems: 'center' }}>
                     <button type="button" className="btn small-btn" onClick={() => void pickKey('own')}>{t('host.pickKey')}</button>
-                    <span className="faint small">{keyStatus || (original?.credentialId ? t('host.keyInUse') : t('host.noKey'))}</span>
+                    <KeyFileStatus
+                      picked={keyPick && keyPick.text === privateKey ? keyPick.name : null}
+                      pasted={!!privateKey.trim()}
+                      saved={savedKey}
+                      savedName={ownKeyName}
+                    />
                   </div>
+                  {/* 저장된 키인데 파일 이름을 모르면(기능 전에 저장, ~/.ssh 에도 없음) 기록하는 방법을 안내한다(D170). */}
+                  {savedKey && !ownKeyName && !privateKey.trim() && (
+                    <div className="faint small" data-testid="key-file-hint" style={{ marginTop: 6 }}>{t('host.keyOwnUnknown')}</div>
+                  )}
                 </Field>
                 <Field label={t('host.keyPaste')} help={t('host.keyPasteHelp')}>
                   <textarea className="input mono" rows={4} style={{ height: 'auto', padding: 8 }} placeholder="-----BEGIN OPENSSH PRIVATE KEY-----" value={privateKey} onChange={(e) => setPrivateKey(e.target.value)} />
@@ -635,3 +682,34 @@
     </Modal>
   );
 }
+
+/**
+ * [키 파일 선택] 옆의 상태(spec/ui/host-editor.md §1.2, D168). 위에서부터 먼저 맞는 하나:
+ * 이번에 고른 파일 → 붙여 넣은 키 → 저장된 키(파일 이름이 있으면 이름) → 키 없음.
+ */
+export function KeyFileStatus({ picked, pasted, saved, savedName }: { picked: string | null; pasted: boolean; saved: boolean; savedName?: string }) {
+  let text: string;
+  let named = false;
+  if (picked) {
+    text = t('host.keyPicked', { name: picked });
+    named = true;
+  } else if (pasted) {
+    text = t('host.keyPasted');
+  } else if (saved && savedName) {
+    text = t('host.keySavedName', { name: savedName });
+    named = true;
+  } else {
+    text = saved ? t('host.keyInUse') : t('host.noKey');
+  }
+  return (
+    <span
+      className={named ? 'small' : 'faint small'}
+      data-testid="key-file-status"
+      title={text}
+      style={{ display: 'inline-flex', alignItems: 'center', gap: 6, minWidth: 0, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
+    >
+      {named && <KeyRound size={13} style={{ flex: 'none' }} aria-hidden />}
+      <span style={{ overflow: 'hidden', textOverflow: 'ellipsis' }}>{text}</span>
+    </span>
+  );
+}
--- a/cli-manager-cr/internal/app/app.go
+++ b/cli-manager-cr/internal/app/app.go
@@ -59,6 +59,10 @@
 	pVault.SetOnLockChanged(func(bOpen bool) {
 		pService.pRouter.Emit("vault.changed", bOpen)
 		pService.onVaultLockChanged(bOpen)
+		if bOpen {
+			// 비밀번호 계정으로 잘못 바뀐 SSH 키 계정을 되돌린다 (D172, credrepair.go). 다시 접속하기 전에 한다.
+			pService.repairKeyCredsAndNotify()
+		}
 		if bOpen && pService.pSessions != nil {
 			// 잠금 해제를 기다리던 세션을 곧바로 다시 접속한다 (session.md §4).
 			go pService.pSessions.ResumeUnlockWaiters()
--- /dev/null
+++ b/cli-manager-cr/internal/app/askedpassword_test.go
@@ -0,0 +1,165 @@
+package app
+
+import (
+	"strings"
+	"testing"
+
+	"dariterm/internal/i18n"
+	"dariterm/internal/vault"
+)
+
+// 시험용: 보관함을 연 서비스와 서버 목록.
+func askedService(t *testing.T, slHosts []map[string]any) *Service {
+	t.Helper()
+	pService, errNew := NewService(t.TempDir(), nil)
+	if errNew != nil {
+		t.Fatal(errNew)
+	}
+	if _, errSetup := pService.Router().Invoke("vault.setup", `["correct-horse-1"]`); errSetup != nil {
+		t.Fatal(errSetup)
+	}
+	if errPatch := pService.pStore.Patch(map[string]any{"hosts": slHosts}); errPatch != nil {
+		t.Fatal(errPatch)
+	}
+	return pService
+}
+
+func saveCred(t *testing.T, pService *Service, input vault.SaveInput) vault.CredMeta {
+	t.Helper()
+	meta, errSave := pService.pVault.Save(input)
+	if errSave != nil {
+		t.Fatal(errSave)
+	}
+	return meta
+}
+
+func metaOf(pService *Service, szId string) (vault.CredMeta, bool) {
+	for _, meta := range pService.pVault.List() {
+		if meta.M_szId == szId {
+			return meta, true
+		}
+	}
+	return vault.CredMeta{}, false
+}
+
+func hostField(t *testing.T, pService *Service, szId string, szKey string) any {
+	t.Helper()
+	slHosts, _ := loadMapArray(pService, "hosts")
+	for _, mapHost := range slHosts {
+		if mapHost["id"] == szId {
+			return mapHost[szKey]
+		}
+	}
+	t.Fatalf("서버 %s 없음", szId)
+	return nil
+}
+
+func sp(sz string) *string { return &sz }
+
+// 키 계정이 연결된 서버: 물은 비밀번호를 저장하지 않고 키 계정·서버 설정을 그대로 둔다 (D172).
+func TestAskedPasswordKeepsKeyAccount(t *testing.T) {
+	pService := askedService(t, nil)
+	key := saveCred(t, pService, vault.SaveInput{M_szName: "공통 키", M_szKind: "key", M_pszPrivateKey: sp("-----BEGIN OPENSSH PRIVATE KEY-----\nAAAA\n-----END OPENSSH PRIVATE KEY-----")})
+	_ = pService.pStore.Patch(map[string]any{"hosts": []map[string]any{
+		{"id": "h1", "alias": "web1", "authType": "key", "credentialId": key.M_szId, "username": "kai"},
+		{"id": "h2", "alias": "web2", "authType": "key", "credentialId": key.M_szId, "username": "kai"},
+	}})
+	szNotice := pService.saveAskedPassword(hostRecord{M_szId: "h1", M_szAlias: "web1", M_szAuthType: "key", M_szCredentialId: key.M_szId, M_szUsername: "kai"}, "kai", "pw1")
+	if !strings.Contains(szNotice, "공통 키") || szNotice == i18n.T("be.ssh.pwSaved") {
+		t.Fatalf("안내 = %q", szNotice)
+	}
+	if meta, bOk := metaOf(pService, key.M_szId); !bOk || meta.M_szKind != "key" || meta.M_szName != "공통 키" {
+		t.Fatalf("키 계정이 바뀌었다: %+v", meta)
+	}
+	if len(pService.pVault.List()) != 1 {
+		t.Fatalf("계정이 새로 생기면 안 된다: %d", len(pService.pVault.List()))
+	}
+	if hostField(t, pService, "h1", "credentialId") != key.M_szId || hostField(t, pService, "h1", "authType") != "key" {
+		t.Fatal("서버 설정이 바뀌었다")
+	}
+}
+
+// 여러 서버가 함께 쓰는 비밀번호 계정: 공통 계정은 그대로, 이 서버에만 새 계정을 연결한다 (D172).
+func TestAskedPasswordKeepsSharedPassword(t *testing.T) {
+	pService := askedService(t, nil)
+	shared := saveCred(t, pService, vault.SaveInput{M_szName: "배포 계정", M_szKind: "password", M_pszUsername: sp("deploy"), M_pszPassword: sp("common-pw")})
+	_ = pService.pStore.Patch(map[string]any{"hosts": []map[string]any{
+		{"id": "h1", "alias": "web1", "authType": "password", "credentialId": shared.M_szId, "username": "deploy"},
+		{"id": "h2", "alias": "web2", "authType": "password", "credentialId": shared.M_szId, "username": "deploy"},
+	}})
+	szNotice := pService.saveAskedPassword(hostRecord{M_szId: "h1", M_szAlias: "web1", M_szAuthType: "password", M_szCredentialId: shared.M_szId, M_szUsername: "deploy"}, "deploy", "web1-pw")
+	if !strings.Contains(szNotice, "배포 계정") {
+		t.Fatalf("안내 = %q", szNotice)
+	}
+	if body, _ := pService.pVault.Get(shared.M_szId); body == nil || body.M_szPassword != "common-pw" {
+		t.Fatal("공통 계정의 비밀번호가 바뀌었다")
+	}
+	if meta, _ := metaOf(pService, shared.M_szId); meta.M_szName != "배포 계정" {
+		t.Fatalf("공통 계정 이름이 바뀌었다: %q", meta.M_szName)
+	}
+	szNew, _ := hostField(t, pService, "h1", "credentialId").(string)
+	if szNew == "" || szNew == shared.M_szId {
+		t.Fatalf("h1 은 새 계정이어야 한다: %q", szNew)
+	}
+	if body, _ := pService.pVault.Get(szNew); body == nil || body.M_szPassword != "web1-pw" {
+		t.Fatal("새 계정에 비밀번호가 없다")
+	}
+	if hostField(t, pService, "h2", "credentialId") != shared.M_szId {
+		t.Fatal("다른 서버의 계정이 바뀌었다")
+	}
+}
+
+// 이 서버만 쓰는 비밀번호 계정은 그 계정을 갱신하고, 계정이 없던 키 서버는 새 비밀번호 계정 + 인증 password 로 (전과 같음).
+func TestAskedPasswordOwnAccount(t *testing.T) {
+	pService := askedService(t, nil)
+	own := saveCred(t, pService, vault.SaveInput{M_szName: "web1", M_szKind: "password", M_pszPassword: sp("old")})
+	_ = pService.pStore.Patch(map[string]any{"hosts": []map[string]any{
+		{"id": "h1", "alias": "web1", "authType": "password", "credentialId": own.M_szId},
+		{"id": "h3", "alias": "web3", "authType": "key", "credentialId": nil},
+	}})
+	if szNotice := pService.saveAskedPassword(hostRecord{M_szId: "h1", M_szAlias: "web1", M_szAuthType: "password", M_szCredentialId: own.M_szId}, "kai", "new"); szNotice != i18n.T("be.ssh.pwSaved") {
+		t.Fatalf("안내 = %q", szNotice)
+	}
+	if body, _ := pService.pVault.Get(own.M_szId); body == nil || body.M_szPassword != "new" || hostField(t, pService, "h1", "credentialId") != own.M_szId {
+		t.Fatal("자기 계정을 갱신해야 한다")
+	}
+	pService.saveAskedPassword(hostRecord{M_szId: "h3", M_szAlias: "web3", M_szAuthType: "key"}, "kai", "pw3")
+	if hostField(t, pService, "h3", "authType") != "password" || hostField(t, pService, "h3", "credentialId") == nil {
+		t.Fatal("계정 없던 서버는 새 계정 + password")
+	}
+}
+
+// 전 버전이 망가뜨린 키 계정(kind=password, 개인 키 있음, 키 인증 서버가 씀)은 보관함을 열 때 key 로 되돌린다.
+// 키에서 비밀번호로 바꾼 서버의 계정(개인 키가 남아 있어도 서버 인증 password)은 건드리지 않는다.
+func TestRepairKeyCredsOnUnlock(t *testing.T) {
+	pService := askedService(t, nil)
+	szKey := "-----BEGIN OPENSSH PRIVATE KEY-----\nAAAA\n-----END OPENSSH PRIVATE KEY-----"
+	broken := saveCred(t, pService, vault.SaveInput{M_szName: "키 A", M_szKind: "key", M_pszPrivateKey: sp(szKey)})
+	// 전 버전의 동작을 흉내 낸다: 같은 id 로 kind=password, 이름=별칭, 비밀번호 저장.
+	saveCred(t, pService, vault.SaveInput{M_szId: broken.M_szId, M_szName: "DC1_MSD02(224)", M_szKind: "password", M_pszPassword: sp("pw")})
+	switched := saveCred(t, pService, vault.SaveInput{M_szName: "web9", M_szKind: "key", M_pszPrivateKey: sp(szKey)})
+	saveCred(t, pService, vault.SaveInput{M_szId: switched.M_szId, M_szKind: "password", M_pszPassword: sp("pw9")})
+	_ = pService.pStore.Patch(map[string]any{"hosts": []map[string]any{
+		{"id": "h1", "alias": "DC1_MSD02(224)", "authType": "key", "credentialId": broken.M_szId},
+		{"id": "h9", "alias": "web9", "authType": "password", "credentialId": switched.M_szId},
+	}})
+	pRouter := pService.Router()
+	if _, errLock := pRouter.Invoke("vault.lock", `[]`); errLock != nil {
+		t.Fatal(errLock)
+	}
+	if szOk, errUnlock := pRouter.Invoke("vault.unlock", `["correct-horse-1"]`); errUnlock != nil || szOk != "true" {
+		t.Fatalf("잠금 해제: %s %v", szOk, errUnlock)
+	}
+	if meta, _ := metaOf(pService, broken.M_szId); meta.M_szKind != "key" || meta.M_szName != "DC1_MSD02(224)" {
+		t.Fatalf("망가진 키 계정이 되돌려져야 한다: %+v", meta)
+	}
+	if body, _ := pService.pVault.Get(broken.M_szId); body == nil || body.M_szPrivateKey != szKey {
+		t.Fatal("개인 키가 그대로여야 한다")
+	}
+	if meta, _ := metaOf(pService, switched.M_szId); meta.M_szKind != "password" {
+		t.Fatalf("서버가 password 로 쓰는 계정은 그대로여야 한다: %+v", meta)
+	}
+	if slAgain := pService.repairKeyCreds(); len(slAgain) != 0 {
+		t.Fatalf("두 번째는 할 일이 없어야 한다: %v", slAgain)
+	}
+}
--- a/cli-manager-cr/internal/app/channels_keys.go
+++ b/cli-manager-cr/internal/app/channels_keys.go
@@ -4,6 +4,7 @@
 	"encoding/json"
 	"os"
 	"os/user"
+	"path/filepath"
 	"strings"
 
 	"dariterm/internal/i18n"
@@ -85,6 +86,14 @@
 		}
 		return pService.publicKeyOf(szCredId)
 	})
+	pRouter.Handle("key.matchFile", func(slArgs []json.RawMessage) (any, error) {
+		szCredId, errArg := argString(slArgs, 0)
+		if errArg != nil {
+			return nil, errArg
+		}
+		szHome, _ := os.UserHomeDir()
+		return pService.matchKeyFile(szCredId, filepath.Join(szHome, ".ssh"))
+	})
 	pRouter.Handle("key.install", func(slArgs []json.RawMessage) (any, error) {
 		szSessionId, errArg := argString(slArgs, 0)
 		if errArg != nil {
@@ -118,6 +127,20 @@
 	})
 }
 
+// matchKeyFile 은 보관함 키 계정의 키와 같은 키가 든 파일을 szDir 에서 찾아 그 이름을 돌려준다 (D169).
+// 키 파일 선택 창(dialog.readKeyFile)이 여는 폴더와 같은 ~/.ssh 를 본다. 못 찾거나 키 계정이 아니면 "".
+// 보관함이 잠겨 있으면 오류(ErrLocked).
+func (pService *Service) matchKeyFile(szCredId string, szDir string) (string, error) {
+	pBody, errGet := pService.pVault.Get(szCredId)
+	if errGet != nil {
+		return "", errGet
+	}
+	if pBody == nil || strings.TrimSpace(pBody.M_szPrivateKey) == "" {
+		return "", nil
+	}
+	return sshconn.FindKeyFile(szDir, pBody.M_szPrivateKey, pBody.M_szPassphrase), nil
+}
+
 // publicKeyOf 는 보관함의 키 계정에서 공개 키 한 줄과 지문을 만든다. 주석은 만들 때와 같은 "사용자@컴퓨터" 다.
 func (pService *Service) publicKeyOf(szCredId string) (keyPublicResult, error) {
 	pBody, errGet := pService.pVault.Get(szCredId)
--- /dev/null
+++ b/cli-manager-cr/internal/app/credrepair.go
@@ -0,0 +1,60 @@
+package app
+
+import (
+	"strconv"
+	"strings"
+
+	"dariterm/internal/i18n"
+	"dariterm/internal/vault"
+)
+
+// 비밀번호 계정으로 잘못 바뀐 SSH 키 계정 되돌리기 (D172).
+// D172 전의 saveCredentialForHost 는 접속 때 물은 비밀번호를 저장하면서 서버에 연결된 계정의 id 로
+// kind=password·이름=서버 별칭을 써서, 키 계정이 비밀번호 계정으로 바뀌었다(개인 키·키 암호는 그대로 남음).
+// 보관함이 열릴 때 그런 계정을 찾아 kind 를 key 로 되돌린다.
+//
+// 되돌리는 조건(셋 다): kind 가 password · 비밀 객체에 개인 키가 있음 · 그 계정을 인증 key 인 서버가 쓰고 있음.
+// 마지막 조건 덕분에, 사용자가 서버를 키에서 비밀번호로 바꾸며 같은 계정을 다시 쓴 경우(개인 키가 남아 있어도
+// 서버 인증이 password)는 건드리지 않는다. 이름은 알 수 없어 그대로 둔다(안내에서 [이름]으로 바꾸라고 알린다).
+
+// repairKeyCreds 는 되돌린 계정 이름 목록을 돌려준다. 보관함이 잠겨 있으면 아무것도 하지 않는다.
+func (pService *Service) repairKeyCreds() []string {
+	slHosts, errHosts := loadMapArray(pService, "hosts")
+	if errHosts != nil {
+		return nil
+	}
+	mapKeyUsers := map[string]bool{}
+	for _, mapHost := range slHosts {
+		szCred, _ := mapHost["credentialId"].(string)
+		if szAuth, _ := mapHost["authType"].(string); szAuth == "key" && szCred != "" {
+			mapKeyUsers[szCred] = true
+		}
+	}
+	var slRepaired []string
+	for _, meta := range pService.pVault.List() {
+		if meta.M_szKind != "password" || !mapKeyUsers[meta.M_szId] {
+			continue
+		}
+		pBody, errGet := pService.pVault.Get(meta.M_szId)
+		if errGet != nil || pBody == nil || strings.TrimSpace(pBody.M_szPrivateKey) == "" {
+			continue
+		}
+		if _, errSave := pService.pVault.Save(vault.SaveInput{M_szId: meta.M_szId, M_szKind: "key"}); errSave != nil {
+			continue
+		}
+		slRepaired = append(slRepaired, meta.M_szName)
+	}
+	return slRepaired
+}
+
+// repairKeyCredsAndNotify 는 되돌리고, 되돌린 것이 있으면 화면에 안내 토스트를 보낸다.
+func (pService *Service) repairKeyCredsAndNotify() {
+	slNames := pService.repairKeyCreds()
+	if len(slNames) == 0 {
+		return
+	}
+	pService.pRouter.Emit("toast", map[string]any{
+		"kind": "info",
+		"text": i18n.T("be.cred.keyRepaired", "count", strconv.Itoa(len(slNames)), "names", strings.Join(slNames, ", ")),
+	})
+}
--- /dev/null
+++ b/cli-manager-cr/internal/app/keymatch_test.go
@@ -0,0 +1,60 @@
+package app
+
+import (
+	"encoding/json"
+	"os"
+	"path/filepath"
+	"testing"
+
+	"dariterm/internal/sshconn"
+)
+
+// key.matchFile 의 본체: 보관함 키 계정의 키와 같은 파일 이름, 비밀번호 계정은 "", 잠기면 오류 (D169).
+func TestMatchKeyFile(t *testing.T) {
+	pService, errNew := NewService(t.TempDir(), nil)
+	if errNew != nil {
+		t.Fatal(errNew)
+	}
+	pRouter := pService.Router()
+	if _, errSetup := pRouter.Invoke("vault.setup", `["correct-horse-1"]`); errSetup != nil {
+		t.Fatal(errSetup)
+	}
+	key, errGen := sshconn.GenerateKey("ed25519", 0, "kai@pc", "")
+	if errGen != nil {
+		t.Fatal(errGen)
+	}
+	bInput, _ := json.Marshal([]any{map[string]any{"name": "web1", "kind": "key", "privateKey": key.PrivateKey}})
+	szSaved, errSave := pRouter.Invoke("cred.save", string(bInput))
+	if errSave != nil {
+		t.Fatal(errSave)
+	}
+	var cred struct{ Id string }
+	_ = json.Unmarshal([]byte(szSaved), &cred)
+
+	szDir := t.TempDir()
+	if errWrite := os.WriteFile(filepath.Join(szDir, "id_web"), []byte(key.PrivateKey), 0o600); errWrite != nil {
+		t.Fatal(errWrite)
+	}
+	if szName, errMatch := pService.matchKeyFile(cred.Id, szDir); errMatch != nil || szName != "id_web" {
+		t.Fatalf("= %q %v, id_web 을 기대", szName, errMatch)
+	}
+
+	szPw, _ := pRouter.Invoke("cred.save", `[{"name":"pw","kind":"password","password":"x"}]`)
+	var pw struct{ Id string }
+	_ = json.Unmarshal([]byte(szPw), &pw)
+	if szName, errMatch := pService.matchKeyFile(pw.Id, szDir); errMatch != nil || szName != "" {
+		t.Fatalf("비밀번호 계정은 \"\": %q %v", szName, errMatch)
+	}
+
+	// 채널도 같은 결과(실제 ~/.ssh 를 보므로 값은 따지지 않고 오류만 본다).
+	if _, errInvoke := pRouter.Invoke("key.matchFile", `["`+cred.Id+`"]`); errInvoke != nil {
+		t.Fatalf("key.matchFile: %v", errInvoke)
+	}
+
+	if _, errLock := pRouter.Invoke("vault.lock", `[]`); errLock != nil {
+		t.Fatal(errLock)
+	}
+	if _, errMatch := pService.matchKeyFile(cred.Id, szDir); errMatch == nil {
+		t.Fatal("잠긴 보관함에서는 오류여야 한다")
+	}
+}
--- a/cli-manager-cr/internal/app/ssh_app.go
+++ b/cli-manager-cr/internal/app/ssh_app.go
@@ -79,6 +79,10 @@
 			return nil, errConnect
 		}
 		creds.remember(tgt)
+		// 물은 비밀번호 저장·접속 시각은 셸을 열기 전에 한다: 그 안내가 서버의 첫 출력(로그인 안내 등)과 섞이지 않게 (D173).
+		if allowSave {
+			pService.afterSshLogin(record, conn, notify)
+		}
 		shell, errShell := sshconn.OpenShellWith(conn, record.M_szTermType, 120, 32,
 			sshconn.ShellOptions{AgentForward: record.M_bAgentForward, Notice: notify})
 		if errShell != nil {
@@ -92,9 +96,6 @@
 			notify(szBlock)
 		}
 		conn.StartKeepalive(record.M_iKeepaliveSec, func() { _ = sess.Close() })
-		if allowSave {
-			pService.afterSshLogin(record, conn, notify)
-		}
 		return sess, nil
 	}
 	return dial, creds.clear
@@ -292,35 +293,100 @@
 // afterSshLogin 은 인증 성공 뒤 처리다: 입력한 비밀번호 저장, 서버 접속 시각 갱신 (protocols.md §2.2, session.md §5).
 func (pService *Service) afterSshLogin(record hostRecord, conn *sshconn.Conn, notify func(string)) {
 	if conn.Asked.Asked && conn.Asked.Save && pService.pVault.Status().M_bUnlocked {
-		if pService.saveCredentialForHost(record, conn) {
-			notify(i18n.T("be.ssh.pwSaved"))
+		if szNotice := pService.saveAskedPassword(record, conn.Username, conn.Asked.Password); szNotice != "" {
+			notify(szNotice)
 		}
 	}
 	pService.patchHost(record.M_szId, map[string]any{"lastUsedAt": time.Now().UnixMilli()})
 }
 
-// saveCredentialForHost 는 서버 별칭 이름의 비밀번호 항목을 만들거나 갱신하고 서버에 연결한다.
-func (pService *Service) saveCredentialForHost(record hostRecord, conn *sshconn.Conn) bool {
-	szPassword := conn.Asked.Password
+// saveAskedPassword 는 접속 때 물어 입력한 비밀번호를 "저장"으로 골랐을 때 보관함에 넣고, 터미널에 보일 안내를 돌려준다 (D172).
+// 서버에 연결된 계정을 함부로 덮어쓰지 않는다 — 전에는 그 계정의 id 로 kind=password·이름=별칭을 저장해,
+// 키 계정이나 여러 서버가 함께 쓰는 공통 계정이 이 서버의 비밀번호 계정으로 바뀌었다.
+//   - 연결된 계정이 키 계정: 저장하지 않는다(키·서버 설정 그대로). 공개 키 등록을 안내한다.
+//   - 연결된 계정이 다른 서버도 쓰는 비밀번호 계정: 그 계정은 그대로 두고, 이 서버 전용 계정을 새로 만들어 연결한다.
+//   - 연결된 계정이 이 서버만 쓰는 비밀번호 계정: 그 계정을 갱신한다(전과 같음).
+//   - 연결된 계정이 없거나 보관함에 없음: 새 계정을 만들어 연결한다.
+func (pService *Service) saveAskedPassword(record hostRecord, szUsername string, szPassword string) string {
+	var pCurrent *vault.CredMeta
+	if record.M_szCredentialId != "" {
+		for _, meta := range pService.pVault.List() {
+			if meta.M_szId == record.M_szCredentialId {
+				metaCopy := meta
+				pCurrent = &metaCopy
+				break
+			}
+		}
+	}
+	if pCurrent != nil && pCurrent.M_szKind == "key" {
+		return i18n.T("be.ssh.pwNotSavedKey", "name", pCurrent.M_szName)
+	}
+	szReuseId := ""
+	bShared := false
+	if pCurrent != nil {
+		bShared = pService.credUsedByOthers(pCurrent.M_szId, record.M_szId)
+		if !bShared {
+			szReuseId = pCurrent.M_szId
+		}
+	}
+	szName := record.M_szAlias
+	if szReuseId == "" && pService.credNameTaken(szName) {
+		szName = i18n.T("be.ssh.pwOwnName", "alias", record.M_szAlias)
+	}
 	meta, errSave := pService.pVault.Save(vault.SaveInput{
-		M_szId:        record.M_szCredentialId,
-		M_szName:      record.M_szAlias,
+		M_szId:        szReuseId,
+		M_szName:      szName,
 		M_szKind:      "password",
-		M_pszUsername: strPtrApp(conn.Username),
+		M_pszUsername: strPtrApp(szUsername),
 		M_pszPassword: strPtrApp(szPassword),
 	})
 	if errSave != nil {
-		return false
+		return ""
 	}
 	fields := map[string]any{"credentialId": meta.M_szId}
 	if record.M_szUsername == "" {
-		fields["username"] = conn.Username
-	}
-	if record.M_szAuthType == "ask" || record.M_szAuthType == "" {
+		fields["username"] = szUsername
+	}
+	if record.M_szAuthType == "ask" || record.M_szAuthType == "" || record.M_szAuthType == "key" {
 		fields["authType"] = "password"
 	}
 	pService.patchHost(record.M_szId, fields)
-	return true
+	if bShared {
+		return i18n.T("be.ssh.pwSavedOwn", "name", pCurrent.M_szName)
+	}
+	return i18n.T("be.ssh.pwSaved")
+}
+
+// credUsedByOthers 는 szHostId 가 아닌 다른 서버가 이 계정을 쓰는지 본다(서버 계정·경유 서버 계정·프록시 계정).
+func (pService *Service) credUsedByOthers(szCredId string, szHostId string) bool {
+	slHosts, errHosts := loadMapArray(pService, "hosts")
+	if errHosts != nil {
+		return true // 모르면 공유로 보고 덮어쓰지 않는다
+	}
+	for _, mapHost := range slHosts {
+		if mapHost["id"] == szHostId {
+			continue
+		}
+		if mapHost["credentialId"] == szCredId {
+			return true
+		}
+		for _, szSub := range []string{"jumpDirect", "proxy"} {
+			if mapSub, bOk := mapHost[szSub].(map[string]any); bOk && mapSub["credentialId"] == szCredId {
+				return true
+			}
+		}
+	}
+	return false
+}
+
+// credNameTaken 은 같은 이름의 계정이 이미 있는지 본다(새 계정 이름이 공통 계정과 겹치지 않게).
+func (pService *Service) credNameTaken(szName string) bool {
+	for _, meta := range pService.pVault.List() {
+		if meta.M_szName == szName {
+			return true
+		}
+	}
+	return false
 }
 
 func strPtrApp(szValue string) *string {
--- a/cli-manager-cr/internal/importer/apply.go
+++ b/cli-manager-cr/internal/importer/apply.go
@@ -153,6 +153,14 @@
 	return out, nil
 }
 
+// keyFileBase 는 키 파일 경로에서 파일 이름만 돌려준다 (D168). 가져온 경로는 다른 OS 형식일 수 있어 `\` 와 `/` 를 모두 나눔표로 본다.
+func keyFileBase(szPath string) string {
+	if iSep := strings.LastIndexAny(szPath, `\/`); iSep >= 0 {
+		return szPath[iSep+1:]
+	}
+	return szPath
+}
+
 // findChildGroup 은 부모(빈 문자열이면 최상위) 아래 이름이 같은 폴더 id 를 찾는다.
 func findChildGroup(slGroups []map[string]any, szParentId string, szName string) string {
 	if szParentId == "" {
@@ -262,6 +270,7 @@
 	host := cand.M_host
 	szAuth := host.M_szAuthType
 	var pszCredId any
+	szKeyFileName := "" // 키를 볼트에 넣었으면 그 파일 이름 (서버의 keyFile, 표시용, D168)
 	if cand.M_szKeyFile != "" {
 		bKey, errRead := os.ReadFile(cand.M_szKeyFile)
 		if errRead != nil {
@@ -272,6 +281,7 @@
 				return nil, "", errSave
 			}
 			pszCredId = szCred
+			szKeyFileName = keyFileBase(cand.M_szKeyFile)
 			szAuth = "key"
 			pResult.M_iKeys++
 		}
@@ -346,6 +356,9 @@
 		"favorite":     false,
 		"sort":         iSort,
 	}
+	if szKeyFileName != "" {
+		mapHost["keyFile"] = szKeyFileName
+	}
 	if host.M_szStartupCommand != "" {
 		mapHost["startupCommand"] = host.M_szStartupCommand
 	}
--- /dev/null
+++ b/cli-manager-cr/internal/importer/keyfile_test.go
@@ -0,0 +1,54 @@
+package importer
+
+import (
+	"os"
+	"path/filepath"
+	"testing"
+)
+
+// 가져오기가 키를 볼트에 넣으면 서버에 그 키 파일의 이름(경로 없이)을 keyFile 로 남긴다 (D168).
+// 키를 넣지 못했으면(파일 없음·볼트 잠김) keyFile 을 두지 않는다.
+func TestApplyRecordsKeyFileName(t *testing.T) {
+	dir := t.TempDir()
+	szKeyPath := filepath.Join(dir, "id_ed25519")
+	if errWrite := os.WriteFile(szKeyPath, []byte("KEYDATA"), 0o600); errWrite != nil {
+		t.Fatal(errWrite)
+	}
+	slCands := []Candidate{
+		{M_szName: "ok", M_host: HostDraft{M_szProtocol: "ssh", M_szHost: "10.0.0.1", M_szAuthType: "key"}, M_szKeyFile: szKeyPath},
+		{M_szName: "missing", M_host: HostDraft{M_szProtocol: "ssh", M_szHost: "10.0.0.2", M_szAuthType: "key"}, M_szKeyFile: filepath.Join(dir, "nope.pem")},
+	}
+	out, errApply := ApplyCandidates(slCands, "", nil, nil, &fakeKeys{bOpen: true})
+	if errApply != nil {
+		t.Fatal(errApply)
+	}
+	if out.Hosts[0]["keyFile"] != "id_ed25519" {
+		t.Fatalf("keyFile = %v, id_ed25519 를 기대", out.Hosts[0]["keyFile"])
+	}
+	if _, bHas := out.Hosts[1]["keyFile"]; bHas {
+		t.Fatalf("키를 읽지 못한 서버에는 keyFile 이 없어야 한다: %v", out.Hosts[1]["keyFile"])
+	}
+
+	outLocked, errLocked := ApplyCandidates(slCands[:1], "", nil, nil, &fakeKeys{bOpen: false})
+	if errLocked != nil {
+		t.Fatal(errLocked)
+	}
+	if _, bHas := outLocked.Hosts[0]["keyFile"]; bHas {
+		t.Fatalf("볼트가 잠겨 키를 넣지 못하면 keyFile 이 없어야 한다: %v", outLocked.Hosts[0]["keyFile"])
+	}
+}
+
+// keyFileBase 는 Windows·유닉스 경로 모두에서 파일 이름만 남긴다.
+func TestKeyFileBase(t *testing.T) {
+	for _, tc := range []struct{ in, want string }{
+		{`C:\Users\kai\.ssh\id_rsa`, "id_rsa"},
+		{"/home/kai/.ssh/web.pem", "web.pem"},
+		{`D:\keys/mixed\prod.ppk`, "prod.ppk"},
+		{"plain.pem", "plain.pem"},
+		{"", ""},
+	} {
+		if szGot := keyFileBase(tc.in); szGot != tc.want {
+			t.Errorf("%q → %q, %q 를 기대", tc.in, szGot, tc.want)
+		}
+	}
+}
--- /dev/null
+++ b/cli-manager-cr/internal/session/dialnotice_test.go
@@ -0,0 +1,22 @@
+package session
+
+import (
+	"strings"
+	"testing"
+)
+
+// 접속 중 안내는 줄바꿈으로 끝나게 감싸고, 이미 꾸민 여러 줄 글은 그대로 둔다 (D173).
+// 전에는 꾸미지 않은 글이 줄바꿈 없이 나가, 뒤따르는 서버 출력이 같은 줄을 덮어써 긴 안내가 잘렸다.
+func TestDialNotice(t *testing.T) {
+	szGot := DialNotice("이 서버는 SSH 키 계정을 씁니다")
+	if !strings.HasPrefix(szGot, G_cszColorInfo+"● ") || !strings.HasSuffix(szGot, "\r\n") || !strings.Contains(szGot, "이 서버는 SSH 키 계정을 씁니다") {
+		t.Fatalf("감싼 안내 = %q", szGot)
+	}
+	szBlock := MsgForwards([]ForwardInfo{{M_szType: "L", M_szBind: "127.0.0.1:8080", M_szDest: "db:5432"}})
+	if szSame := DialNotice(szBlock); szSame != szBlock {
+		t.Fatalf("꾸민 글은 그대로여야 한다: %q", szSame)
+	}
+	if DialNotice("") != "" {
+		t.Fatal("빈 글은 빈 글")
+	}
+}
--- a/cli-manager-cr/internal/session/messages.go
+++ b/cli-manager-cr/internal/session/messages.go
@@ -34,6 +34,16 @@
 // notice 는 색이 입혀진 안내 한 줄을 만든다 (줄 끝에 CRLF 를 붙인다).
 func notice(szColor string, szText string) string {
 	return szColor + "● " + szText + G_cszColorReset + "\r\n"
+}
+
+// DialNotice 는 접속 중(Dialer) 안내 한 줄을 터미널에 쓸 모양으로 만든다 (D173).
+// 이미 줄바꿈으로 끝나는 꾸민 글(MsgForwards 등)은 그대로, 아니면 "● " + 정보 색 + 줄바꿈으로 감싼다.
+// 전에는 꾸미지 않은 글이 줄바꿈 없이 그대로 나가, 뒤따르는 서버 출력(CR 로 줄 처음으로 돌아감)이 덮어써 긴 안내가 잘렸다.
+func DialNotice(szText string) string {
+	if szText == "" || strings.HasSuffix(szText, "\n") {
+		return szText
+	}
+	return notice(G_cszColorInfo, szText)
 }
 
 // MsgConnecting 은 접속 시작 안내다 (로컬 제외).
--- a/cli-manager-cr/internal/session/session.go
+++ b/cli-manager-cr/internal/session/session.go
@@ -140,7 +140,7 @@
 		pSession.writeOutput(MsgConnecting(szTitle, szTarget))
 	}
 
-	conn, errDial := pSession.cfg.Dialer(pSession.writeOutput)
+	conn, errDial := pSession.cfg.Dialer(func(szText string) { pSession.writeOutput(DialNotice(szText)) })
 
 	pSession.mtxData.Lock()
 	if iGen == pSession.gen {
--- /dev/null
+++ b/cli-manager-cr/internal/sshconn/keyfind.go
@@ -0,0 +1,114 @@
+package sshconn
+
+import (
+	"os"
+	"path/filepath"
+	"strings"
+
+	"golang.org/x/crypto/ssh"
+)
+
+// 저장된 키가 어느 파일에서 왔는지 찾기 (spec/ipc.md key.matchFile, ui/host-editor.md §1.2, D169).
+// 키 파일 이름을 기록하기(D168) 전에 저장한 서버는 이름이 없어서, 키 파일 선택 창이 여는 폴더(~/.ssh)의
+// 파일을 볼트의 키와 비교해 같은 키가 든 파일의 이름을 찾는다.
+
+// g_ciKeyFileMax 는 비교할 파일의 최대 크기다. 키 파일은 수 KB 라 이보다 크면 키가 아니다.
+const g_ciKeyFileMax = 64 * 1024
+
+// keyFindSkip 은 키가 아닌 것이 분명한 ~/.ssh 의 파일 이름(소문자, 접두어)이다.
+var keyFindSkip = []string{"known_hosts", "authorized_keys", "config", "environment"}
+
+// normalizeKeyText 는 비교용으로 줄바꿈을 LF 로 맞추고 앞뒤 공백을 뗀다.
+func normalizeKeyText(szText string) string {
+	return strings.TrimSpace(strings.ReplaceAll(szText, "\r\n", "\n"))
+}
+
+// keyFingerprint 는 개인 키(OpenSSH·PEM·PPK)의 공개 키 지문이다. 읽지 못하면 "".
+// 암호가 걸린 OpenSSH 키는 암호 없이도 공개 키를 읽는다(PublicKeyOf).
+func keyFingerprint(szPrivate string, szPassphrase string) string {
+	_, szFp, errPub := PublicKeyOf(szPrivate, szPassphrase, "")
+	if errPub != nil {
+		return ""
+	}
+	return szFp
+}
+
+// FindKeyFile 은 szDir 의 파일 중 szPrivate 와 같은 키가 든 파일의 이름을 돌려준다. 없으면 "".
+// 순서: ① 내용이 같은 파일(줄바꿈·앞뒤 공백 무시) ② 공개 키 지문이 같은 개인 키 파일(형식이 달라도 같은 키)
+// ③ 지문이 같은 `.pub` 파일이 있고 그 짝(`.pub` 을 뗀 이름)의 파일이 있으면 그 짝의 이름.
+// 같은 순서 안에서는 이름 순(os.ReadDir) 첫 파일. 하위 폴더는 보지 않는다.
+func FindKeyFile(szDir string, szPrivate string, szPassphrase string) string {
+	szTarget := normalizeKeyText(szPrivate)
+	if szTarget == "" {
+		return ""
+	}
+	slEntries, errDir := os.ReadDir(szDir)
+	if errDir != nil {
+		return ""
+	}
+	type candidate struct {
+		szName string
+		szText string
+	}
+	var slPrivate, slPublic []candidate
+	mapFiles := map[string]bool{}
+	for _, entry := range slEntries {
+		if !entry.Type().IsRegular() {
+			continue
+		}
+		szName := entry.Name()
+		mapFiles[szName] = true
+		szLower := strings.ToLower(szName)
+		bSkip := false
+		for _, szPrefix := range keyFindSkip {
+			if strings.HasPrefix(szLower, szPrefix) {
+				bSkip = true
+				break
+			}
+		}
+		if bSkip {
+			continue
+		}
+		info, errInfo := entry.Info()
+		if errInfo != nil || info.Size() == 0 || info.Size() > g_ciKeyFileMax {
+			continue
+		}
+		bData, errRead := os.ReadFile(filepath.Join(szDir, szName))
+		if errRead != nil {
+			continue
+		}
+		if strings.HasSuffix(szLower, ".pub") {
+			slPublic = append(slPublic, candidate{szName, string(bData)})
+		} else {
+			slPrivate = append(slPrivate, candidate{szName, string(bData)})
+		}
+	}
+	// ① 내용이 같다.
+	for _, cand := range slPrivate {
+		if normalizeKeyText(cand.szText) == szTarget {
+			return cand.szName
+		}
+	}
+	szFp := keyFingerprint(szPrivate, szPassphrase)
+	if szFp == "" {
+		return ""
+	}
+	// ② 지문이 같은 개인 키 파일. 같은 키 암호를 먼저 쓰고, 안 되면 암호 없이(공개 키가 들어 있는 형식).
+	for _, cand := range slPrivate {
+		if keyFingerprint(cand.szText, szPassphrase) == szFp || keyFingerprint(cand.szText, "") == szFp {
+			return cand.szName
+		}
+	}
+	// ③ 지문이 같은 .pub 의 짝 파일.
+	for _, cand := range slPublic {
+		pub, _, _, _, errParse := ssh.ParseAuthorizedKey([]byte(cand.szText))
+		if errParse != nil || ssh.FingerprintSHA256(pub) != szFp {
+			continue
+		}
+		szPair := cand.szName[:len(cand.szName)-len(".pub")]
+		if mapFiles[szPair] {
+			return szPair
+		}
+	}
+	return ""
+}
--- /dev/null
+++ b/cli-manager-cr/internal/sshconn/keyfind_test.go
@@ -0,0 +1,93 @@
+package sshconn
+
+import (
+	"encoding/pem"
+	"os"
+	"path/filepath"
+	"strings"
+	"testing"
+
+	"golang.org/x/crypto/ssh"
+)
+
+// writeFiles 는 시험 폴더에 파일들을 만든다.
+func writeFiles(t *testing.T, mapFiles map[string]string) string {
+	t.Helper()
+	szDir := t.TempDir()
+	for szName, szText := range mapFiles {
+		if errWrite := os.WriteFile(filepath.Join(szDir, szName), []byte(szText), 0o600); errWrite != nil {
+			t.Fatal(errWrite)
+		}
+	}
+	return szDir
+}
+
+func newKey(t *testing.T, szPassphrase string) GeneratedKey {
+	t.Helper()
+	key, errGen := GenerateKey(G_cszKeyEd25519, 0, "kai@pc", szPassphrase)
+	if errGen != nil {
+		t.Fatal(errGen)
+	}
+	return key
+}
+
+// ① 내용이 같은 파일 (줄바꿈이 CRLF 여도). config·known_hosts 등은 보지 않는다.
+func TestFindKeyFileSameText(t *testing.T) {
+	key := newKey(t, "")
+	other := newKey(t, "")
+	szDir := writeFiles(t, map[string]string{
+		"config":         key.PrivateKey, // 이름 순으로 먼저 오지만 키가 아닌 이름이라 건너뛴다
+		"a_other":        other.PrivateKey,
+		"id_ed25519":     strings.ReplaceAll(key.PrivateKey, "\n", "\r\n"),
+		"id_ed25519.pub": key.PublicKey + "\n",
+	})
+	if szGot := FindKeyFile(szDir, key.PrivateKey, ""); szGot != "id_ed25519" {
+		t.Fatalf("= %q, id_ed25519 를 기대", szGot)
+	}
+}
+
+// ② 형식이 달라도(볼트는 암호 건 OpenSSH, 파일은 암호 없는 같은 키) 지문이 같으면 그 파일.
+func TestFindKeyFileByFingerprint(t *testing.T) {
+	key := newKey(t, "pp")
+	raw, errRaw := ssh.ParseRawPrivateKeyWithPassphrase([]byte(key.PrivateKey), []byte("pp"))
+	if errRaw != nil {
+		t.Fatal(errRaw)
+	}
+	block, errMarshal := ssh.MarshalPrivateKey(raw, "")
+	if errMarshal != nil {
+		t.Fatal(errMarshal)
+	}
+	szPlain := string(pem.EncodeToMemory(block))
+	szDir := writeFiles(t, map[string]string{"prod.pem": szPlain, "zz_other": newKey(t, "").PrivateKey})
+	if szGot := FindKeyFile(szDir, key.PrivateKey, "pp"); szGot != "prod.pem" {
+		t.Fatalf("= %q, prod.pem 을 기대", szGot)
+	}
+}
+
+// ③ 개인 키 파일을 읽지 못해도 지문이 같은 .pub 이 있으면 그 짝 파일 이름. 짝이 없으면 찾지 못함.
+func TestFindKeyFileByPubPair(t *testing.T) {
+	key := newKey(t, "")
+	szDir := writeFiles(t, map[string]string{"work": "읽을 수 없는 형식", "work.pub": key.PublicKey + "\n", "lonely.pub": key.PublicKey})
+	if szGot := FindKeyFile(szDir, key.PrivateKey, ""); szGot != "work" {
+		t.Fatalf("= %q, work 를 기대", szGot)
+	}
+	szOnlyPub := writeFiles(t, map[string]string{"lonely.pub": key.PublicKey})
+	if szGot := FindKeyFile(szOnlyPub, key.PrivateKey, ""); szGot != "" {
+		t.Fatalf("짝 파일이 없으면 \"\": %q", szGot)
+	}
+}
+
+// 같은 키가 없거나, 폴더가 없거나, 키가 비면 "".
+func TestFindKeyFileNone(t *testing.T) {
+	key := newKey(t, "")
+	szDir := writeFiles(t, map[string]string{"other": newKey(t, "").PrivateKey, "big": strings.Repeat("x", g_ciKeyFileMax+1)})
+	for _, tc := range []struct{ dir, key string }{
+		{szDir, key.PrivateKey},
+		{filepath.Join(szDir, "없는 폴더"), key.PrivateKey},
+		{szDir, "  "},
+	} {
+		if szGot := FindKeyFile(tc.dir, tc.key, ""); szGot != "" {
+			t.Errorf("%q: = %q, \"\" 를 기대", tc.dir, szGot)
+		}
+	}
+}
--- a/cli-manager-cr/locales/de.json
+++ b/cli-manager-cr/locales/de.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "Ein Passwort ist gespeichert. Zum Ändern neu eingeben.",
   "host.pwEmptyHelp": "Leer lassen: beim ersten Verbinden wird gefragt, Speichern ist wählbar.",
   "host.keyInUse": "Gespeicherter Schlüssel wird verwendet",
+  "host.keySavedName": "Gespeicherte Schlüsseldatei: {name}",
+  "host.keyPicked": "{name} (wird beim Speichern übernommen)",
+  "host.keyPasted": "Eingefügter Schlüssel (wird beim Speichern übernommen)",
+  "host.keyOwnUnknown": "Der Dateiname dieses Schlüssels wurde nicht gespeichert. Wählen Sie dieselbe Datei mit [Schlüsseldatei wählen] und speichern Sie, dann wird er angezeigt.",
+  "host.keySharedUnknown": "Der Schlüsseldateiname dieses Kontos wurde nicht gespeichert. Wählen Sie unter „Nur für diesen Server“ dieselbe Datei mit [Schlüsseldatei wählen] und speichern Sie, um ihn zu speichern.",
   "host.keyPaste": "Oder Schlüsselinhalt einfügen",
   "host.keyPasteHelp": "Unterstützt OpenSSH, PEM und PuTTY PPK (v2 und v3). Der Schlüsselinhalt wird verschlüsselt gespeichert.",
   "host.agentNote": "Verwendet unter Windows den OpenSSH-Agenten und Pageant, sonst den Agenten aus SSH_AUTH_SOCK. Schlägt die Agent-Authentifizierung fehl, wird nach einem Passwort gefragt.",
@@ -806,6 +811,10 @@
   "be.jump.title": "{alias} Jump-Server",
   "be.jump.notFound": "Jump-Server nicht gefunden",
   "be.ssh.pwSaved": "Passwort verschlüsselt gespeichert",
+  "be.ssh.pwNotSavedKey": "Dieser Server verwendet das SSH-Schlüsselkonto „{name}“. Das Passwort wurde nicht gespeichert, um das gemeinsame Konto zu schützen — mit Rechtsklick > Öffentlichen Schlüssel auf diesem Server hinzufügen… wird künftig nicht mehr gefragt",
+  "be.ssh.pwSavedOwn": "Gemeinsames Konto „{name}“ unverändert gelassen und ein verschlüsseltes Passwort nur für diesen Server gespeichert",
+  "be.ssh.pwOwnName": "{alias} Passwort",
+  "be.cred.keyRepaired": "{count} SSH-Schlüsselkonto/-konten wiederhergestellt, die in Passwortkonten umgewandelt worden waren: {names}. Umbenennen unter Einstellungen > Sicherheit mit [Umbenennen]",
   "be.ssh.agentFwdNoAgent": "Agent-Weiterleitung: Auf diesem PC läuft kein SSH-Agent, es wird nichts weitergeleitet",
   "be.ssh.agentFwdRefused": "Agent-Weiterleitung konnte nicht aktiviert werden: {error}",
   "be.dlg.saveBackup": "Sicherung speichern",
--- a/cli-manager-cr/locales/en.json
+++ b/cli-manager-cr/locales/en.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "A password is saved. Type a new one to change it.",
   "host.pwEmptyHelp": "Leave empty to be asked on first connection, where you can choose to save it.",
   "host.keyInUse": "Using saved key",
+  "host.keySavedName": "Saved key file: {name}",
+  "host.keyPicked": "{name} (applied when you save)",
+  "host.keyPasted": "Pasted key (applied when you save)",
+  "host.keyOwnUnknown": "The file name of this key was not recorded. Pick the same file with [Choose key file] and save to show it from now on.",
+  "host.keySharedUnknown": "The key file name of this account was not recorded. Pick the same file with [Choose key file] under \"Save for this server only\" and save to record it.",
   "host.keyPaste": "Or paste the key contents",
   "host.keyPasteHelp": "Supports OpenSSH, PEM and PuTTY PPK (v2 and v3). Key contents are stored encrypted.",
   "host.agentNote": "Uses the OpenSSH agent and Pageant on Windows, and the SSH_AUTH_SOCK agent elsewhere. If agent authentication fails, you are asked for a password.",
@@ -806,6 +811,10 @@
   "be.jump.title": "{alias} jump server",
   "be.jump.notFound": "Jump server not found",
   "be.ssh.pwSaved": "Password saved encrypted",
+  "be.ssh.pwNotSavedKey": "This server uses the SSH key account \"{name}\". The password was not saved, to keep the shared account — use right-click > Add public key to this server… so it will not ask next time",
+  "be.ssh.pwSavedOwn": "Kept the shared account \"{name}\" and saved an encrypted password for this server only",
+  "be.ssh.pwOwnName": "{alias} password",
+  "be.cred.keyRepaired": "Restored {count} SSH key account(s) that had been changed into password accounts: {names}. You can rename them with [Rename] in Settings > Security",
   "be.ssh.agentFwdNoAgent": "Agent forwarding: no SSH agent is running on this PC, so nothing is forwarded",
   "be.ssh.agentFwdRefused": "Agent forwarding could not be enabled: {error}",
   "be.dlg.saveBackup": "Save backup",
--- a/cli-manager-cr/locales/es.json
+++ b/cli-manager-cr/locales/es.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "Hay una contraseña guardada. Escriba una nueva para cambiarla.",
   "host.pwEmptyHelp": "Vacío: se preguntará al conectar por primera vez y podrá guardarla.",
   "host.keyInUse": "Usando la clave guardada",
+  "host.keySavedName": "Archivo de clave guardado: {name}",
+  "host.keyPicked": "{name} (se aplica al guardar)",
+  "host.keyPasted": "Clave pegada (se aplica al guardar)",
+  "host.keyOwnUnknown": "No se registró el nombre de archivo de esta clave. Elija el mismo archivo con [Elegir archivo de clave] y guarde para verlo a partir de ahora.",
+  "host.keySharedUnknown": "No se registró el nombre del archivo de clave de esta cuenta. Elija el mismo archivo con [Elegir archivo de clave] en «Solo para este servidor» y guarde para registrarlo.",
   "host.keyPaste": "O pegue el contenido de la clave",
   "host.keyPasteHelp": "Admite OpenSSH, PEM y PuTTY PPK (v2 y v3). El contenido de la clave se guarda cifrado.",
   "host.agentNote": "Usa el agente de OpenSSH y Pageant en Windows, y el agente de SSH_AUTH_SOCK en otros sistemas. Si la autenticación con el agente falla, se pide una contraseña.",
@@ -806,6 +811,10 @@
   "be.jump.title": "Servidor de salto de {alias}",
   "be.jump.notFound": "No se encontró el servidor de salto",
   "be.ssh.pwSaved": "Contraseña guardada cifrada",
+  "be.ssh.pwNotSavedKey": "Este servidor usa la cuenta de clave SSH «{name}». No se guardó la contraseña para conservar la cuenta compartida — use clic derecho > Añadir clave pública a este servidor… para que no se vuelva a pedir",
+  "be.ssh.pwSavedOwn": "Se mantuvo la cuenta compartida «{name}» y se guardó cifrada una contraseña solo para este servidor",
+  "be.ssh.pwOwnName": "Contraseña de {alias}",
+  "be.cred.keyRepaired": "Se restauraron {count} cuenta(s) de clave SSH convertidas por error en cuentas de contraseña: {names}. Puede renombrarlas con [Renombrar] en Configuración > Seguridad",
   "be.ssh.agentFwdNoAgent": "Reenvío del agente: no hay ningún agente SSH en ejecución en este PC; no se reenvía nada",
   "be.ssh.agentFwdRefused": "No se pudo activar el reenvío del agente: {error}",
   "be.dlg.saveBackup": "Guardar copia de seguridad",
--- a/cli-manager-cr/locales/fr.json
+++ b/cli-manager-cr/locales/fr.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "Un mot de passe est enregistré. Saisissez-en un nouveau pour le modifier.",
   "host.pwEmptyHelp": "Vide : il sera demandé à la première connexion, avec option d’enregistrement.",
   "host.keyInUse": "Clé enregistrée utilisée",
+  "host.keySavedName": "Fichier de clé enregistré : {name}",
+  "host.keyPicked": "{name} (appliqué à l'enregistrement)",
+  "host.keyPasted": "Clé collée (appliquée à l'enregistrement)",
+  "host.keyOwnUnknown": "Le nom de fichier de cette clé n'a pas été enregistré. Choisissez le même fichier avec [Choisir un fichier de clé] et enregistrez pour l'afficher désormais.",
+  "host.keySharedUnknown": "Le nom du fichier de clé de ce compte n'a pas été enregistré. Choisissez le même fichier avec [Choisir un fichier de clé] dans « Pour ce serveur uniquement » et enregistrez pour l'enregistrer.",
   "host.keyPaste": "Ou coller le contenu de la clé",
   "host.keyPasteHelp": "Prend en charge OpenSSH, PEM et PuTTY PPK (v2 et v3). Le contenu de la clé est stocké chiffré.",
   "host.agentNote": "Utilise l'agent OpenSSH et Pageant sous Windows, et l'agent SSH_AUTH_SOCK ailleurs. Si l'authentification par agent échoue, un mot de passe est demandé.",
@@ -806,6 +811,10 @@
   "be.jump.title": "Serveur de rebond de {alias}",
   "be.jump.notFound": "Serveur de rebond introuvable",
   "be.ssh.pwSaved": "Mot de passe enregistré chiffré",
+  "be.ssh.pwNotSavedKey": "Ce serveur utilise le compte de clé SSH « {name} ». Le mot de passe n'a pas été enregistré afin de préserver le compte partagé — clic droit > Ajouter la clé publique à ce serveur… pour ne plus être sollicité",
+  "be.ssh.pwSavedOwn": "Compte partagé « {name} » conservé ; mot de passe chiffré enregistré pour ce serveur uniquement",
+  "be.ssh.pwOwnName": "Mot de passe {alias}",
+  "be.cred.keyRepaired": "{count} compte(s) de clé SSH transformé(s) par erreur en compte(s) de mot de passe restauré(s) : {names}. Renommez-les avec [Renommer] dans Paramètres > Sécurité",
   "be.ssh.agentFwdNoAgent": "Transfert de l'agent : aucun agent SSH n'est en cours d'exécution sur ce PC, rien n'est transféré",
   "be.ssh.agentFwdRefused": "Impossible d'activer le transfert de l'agent : {error}",
   "be.dlg.saveBackup": "Enregistrer la sauvegarde",
--- a/cli-manager-cr/locales/help/en.md
+++ b/cli-manager-cr/locales/help/en.md
@@ -60,6 +60,8 @@
 - For a **server you connect to for the first time**, the key fingerprint is shown. If it matches what the server admin gave you, choose [Trust and connect]. If the key changes later you get a warning — do not connect if you do not know why.
 - When asked for a password, check **"Encrypt and save, log in automatically next time"** to store it in the vault.
 - Key files can be OpenSSH format or PuTTY PPK (v2 and v3). Encrypted keys ask for the passphrase.
+- In Edit server > Sign-in, the file you pick with [Choose key file] is shown next to the button as **"Saved key file: id_ed25519"**, so you can see which key you chose when you open it again. For servers saved before this, DariTerm looks in your `.ssh` folder for the file with the same key, shows its name and remembers it when you save (while the vault is unlocked). With "Use saved account", picking a key account shows the name recorded on other servers that use it. If the name is unknown, follow the hint below it and pick the same file once under "Save for this server only". The key itself is stored encrypted in the vault, not read from the file, so moving or deleting the file does not affect connecting.
+- If a server that uses an SSH key account or a shared account asks for a password, the shared account is not changed. For a key account the password is not saved — add the key with right-click > **Add public key to this server…**. For a shared password account, a separate account is created for that server.
 - **SSH agent**: logs in with the keys loaded in the Windows OpenSSH agent or PuTTY's Pageant.
 - While the app is locked, no password or host-key windows are shown. If a reconnect needs something it does not have, it waits until you unlock and then continues.
 
--- a/cli-manager-cr/locales/help/ko.md
+++ b/cli-manager-cr/locales/help/ko.md
@@ -60,6 +60,8 @@
 - **처음 연결하는 서버**는 키 지문을 보여 줍니다. 서버 관리자가 알려 준 값과 같으면 [믿고 연결]. 나중에 키가 바뀌면 경고가 뜨니, 이유를 모르면 연결하지 마세요.
 - 비밀번호를 물을 때 **"암호화해 저장하고 다음부터 자동 로그인"** 을 체크하면 보관함에 저장합니다.
 - 키 파일은 OpenSSH 형식과 PuTTY 의 PPK(v2·v3)를 읽습니다. 암호가 걸린 키는 키 암호를 묻습니다.
+- 서버 편집 > 로그인에서 [키 파일 선택]으로 고른 파일은 그 이름이 버튼 옆에 **"저장된 키 파일: id_ed25519"** 처럼 남아, 다음에 열어도 어떤 키를 골랐는지 볼 수 있습니다. 이 기능 전에 저장한 서버는 `.ssh` 폴더에서 같은 키가 든 파일을 찾아 이름을 보여 주고, 저장하면 기억합니다(보관함이 열려 있을 때). "저장된 계정 사용"으로 키 계정을 고르면 그 계정을 쓰는 다른 서버에 기록된 이름이 보입니다. 이름을 모를 때는 그 아래 안내대로 한 번 "이 서버에만 저장"에서 같은 파일을 고르면 됩니다. 키 내용은 파일이 아니라 보관함에 암호화되어 있으니 파일을 옮기거나 지워도 접속에는 영향이 없습니다.
+- SSH 키 계정이나 여러 서버가 함께 쓰는 공통 계정을 쓰는 서버에서 비밀번호를 물으면, 공통 계정은 바뀌지 않습니다. 키 계정이면 비밀번호를 저장하지 않으니 우클릭 > **공개 키를 이 서버에 등록…** 으로 키를 등록하세요. 공통 비밀번호 계정이면 그 서버 전용 계정이 따로 생깁니다.
 - **SSH 에이전트**: Windows OpenSSH 에이전트와 PuTTY 의 Pageant 에 올라간 키로 로그인합니다.
 - 앱이 잠긴 동안에는 비밀번호·키 확인 창을 띄우지 않습니다. 재연결에 필요한 값이 없으면 잠금을 풀 때까지 기다렸다가 이어서 연결합니다.
 
--- a/cli-manager-cr/locales/ja.json
+++ b/cli-manager-cr/locales/ja.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "パスワードが保存されています。変更するには新しく入力してください。",
   "host.pwEmptyHelp": "空にすると初回接続時に尋ね、保存するかを選べます。",
   "host.keyInUse": "保存済みのキーを使用中",
+  "host.keySavedName": "保存済みのキーファイル: {name}",
+  "host.keyPicked": "{name} (保存すると適用)",
+  "host.keyPasted": "貼り付けたキー (保存すると適用)",
+  "host.keyOwnUnknown": "ファイル名が記録されていないキーです。[キーファイルを選択] で同じファイルを選んで保存すると、次から名前が表示されます。",
+  "host.keySharedUnknown": "このアカウントのキーファイル名は記録されていません。「このサーバーにのみ保存」で [キーファイルを選択] から同じファイルを選んで保存すると記録されます。",
   "host.keyPaste": "またはキーの内容を貼り付け",
   "host.keyPasteHelp": "OpenSSH、PEM、PuTTY PPK（v2・v3）に対応。キーの内容は暗号化して保存されます。",
   "host.agentNote": "Windows では OpenSSH エージェントと Pageant を、それ以外では SSH_AUTH_SOCK のエージェントを使用します。エージェント認証に失敗するとパスワードを尋ねます。",
@@ -806,6 +811,10 @@
   "be.jump.title": "{alias} の踏み台サーバー",
   "be.jump.notFound": "踏み台サーバーが見つかりません",
   "be.ssh.pwSaved": "パスワードを暗号化して保存しました",
+  "be.ssh.pwNotSavedKey": "このサーバーは SSH キーアカウント「{name}」を使います。共通アカウントを守るため、パスワードは保存しませんでした — 右クリック > 公開キーをこのサーバーに登録… でキーを登録すると次から聞かれません",
+  "be.ssh.pwSavedOwn": "共通アカウント「{name}」はそのままにし、このサーバー専用のパスワードを暗号化して保存しました",
+  "be.ssh.pwOwnName": "{alias} パスワード",
+  "be.cred.keyRepaired": "パスワードアカウントに誤って変わった SSH キーアカウント {count} 件を元に戻しました: {names}。設定 > セキュリティの [名前] で名前を変えられます",
   "be.ssh.agentFwdNoAgent": "エージェント転送: この PC で SSH エージェントが動作していないため転送しません",
   "be.ssh.agentFwdRefused": "エージェント転送を有効にできませんでした: {error}",
   "be.dlg.saveBackup": "バックアップの保存",
--- a/cli-manager-cr/locales/ko.json
+++ b/cli-manager-cr/locales/ko.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "저장된 비밀번호가 있습니다. 바꾸려면 새로 입력하세요.",
   "host.pwEmptyHelp": "비워 두면 처음 연결할 때 묻고, 저장 여부를 선택할 수 있습니다.",
   "host.keyInUse": "저장된 키 사용 중",
+  "host.keySavedName": "저장된 키 파일: {name}",
+  "host.keyPicked": "{name} (저장하면 적용)",
+  "host.keyPasted": "붙여 넣은 키 (저장하면 적용)",
+  "host.keyOwnUnknown": "파일 이름이 기록되지 않은 키입니다. [키 파일 선택]으로 같은 파일을 고르고 저장하면 다음부터 이름이 보입니다.",
+  "host.keySharedUnknown": "이 계정의 키 파일 이름이 기록되지 않았습니다. \"이 서버에만 저장\"에서 [키 파일 선택]으로 같은 파일을 고르고 저장하면 기록됩니다.",
   "host.keyPaste": "또는 키 내용 붙여넣기",
   "host.keyPasteHelp": "OpenSSH, PEM, PuTTY PPK(v2·v3) 지원. 키 내용은 암호화되어 저장됩니다.",
   "host.agentNote": "Windows에서는 OpenSSH 에이전트와 Pageant를, 그 외에는 SSH_AUTH_SOCK 에이전트를 사용합니다. 에이전트 인증이 실패하면 비밀번호를 묻습니다.",
@@ -806,6 +811,10 @@
   "be.jump.title": "{alias} 경유 서버",
   "be.jump.notFound": "경유 서버를 찾을 수 없습니다",
   "be.ssh.pwSaved": "비밀번호를 암호화해 저장했습니다",
+  "be.ssh.pwNotSavedKey": "이 서버는 SSH 키 계정 \"{name}\"을(를) 씁니다. 공통 계정을 지키려고 비밀번호는 저장하지 않았습니다 — 우클릭 > 공개 키를 이 서버에 등록… 으로 키를 등록하면 다음부터 묻지 않습니다",
+  "be.ssh.pwSavedOwn": "공통 계정 \"{name}\"은(는) 그대로 두고, 이 서버 전용 비밀번호를 암호화해 저장했습니다",
+  "be.ssh.pwOwnName": "{alias} 비밀번호",
+  "be.cred.keyRepaired": "비밀번호 계정으로 잘못 바뀐 SSH 키 계정 {count}개를 되돌렸습니다: {names}. 설정 > 보안에서 [이름]으로 이름을 바꿀 수 있습니다",
   "be.ssh.agentFwdNoAgent": "에이전트 전달: 이 PC에서 실행 중인 SSH 에이전트가 없어 전달하지 않습니다",
   "be.ssh.agentFwdRefused": "에이전트 전달을 켜지 못했습니다: {error}",
   "be.dlg.saveBackup": "백업 저장",
--- a/cli-manager-cr/locales/pt.json
+++ b/cli-manager-cr/locales/pt.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "Há uma senha salva. Digite uma nova para alterar.",
   "host.pwEmptyHelp": "Vazio: será perguntada na primeira conexão, com opção de salvar.",
   "host.keyInUse": "Usando a chave salva",
+  "host.keySavedName": "Arquivo de chave salvo: {name}",
+  "host.keyPicked": "{name} (aplicado ao salvar)",
+  "host.keyPasted": "Chave colada (aplicada ao salvar)",
+  "host.keyOwnUnknown": "O nome do arquivo desta chave não foi registrado. Escolha o mesmo arquivo com [Escolher arquivo de chave] e salve para exibi-lo daqui em diante.",
+  "host.keySharedUnknown": "O nome do arquivo de chave desta conta não foi registrado. Escolha o mesmo arquivo com [Escolher arquivo de chave] em \"Somente este servidor\" e salve para registrá-lo.",
   "host.keyPaste": "Ou cole o conteúdo da chave",
   "host.keyPasteHelp": "Suporta OpenSSH, PEM e PuTTY PPK (v2 e v3). O conteúdo da chave é salvo criptografado.",
   "host.agentNote": "Usa o agente OpenSSH e o Pageant no Windows, e o agente SSH_AUTH_SOCK nos demais sistemas. Se a autenticação pelo agente falhar, uma senha é solicitada.",
@@ -806,6 +811,10 @@
   "be.jump.title": "Servidor de salto de {alias}",
   "be.jump.notFound": "Servidor de salto não encontrado",
   "be.ssh.pwSaved": "Senha salva criptografada",
+  "be.ssh.pwNotSavedKey": "Este servidor usa a conta de chave SSH \"{name}\". A senha não foi salva para preservar a conta compartilhada — use clique direito > Adicionar chave pública a este servidor… para não ser perguntado novamente",
+  "be.ssh.pwSavedOwn": "A conta compartilhada \"{name}\" foi mantida e uma senha criptografada foi salva só para este servidor",
+  "be.ssh.pwOwnName": "Senha de {alias}",
+  "be.cred.keyRepaired": "{count} conta(s) de chave SSH convertidas por engano em contas de senha foram restauradas: {names}. Renomeie com [Renomear] em Configurações > Segurança",
   "be.ssh.agentFwdNoAgent": "Encaminhamento do agente: não há agente SSH em execução neste PC; nada é encaminhado",
   "be.ssh.agentFwdRefused": "Não foi possível ativar o encaminhamento do agente: {error}",
   "be.dlg.saveBackup": "Salvar backup",
--- a/cli-manager-cr/locales/ru.json
+++ b/cli-manager-cr/locales/ru.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "Пароль сохранён. Введите новый, чтобы изменить.",
   "host.pwEmptyHelp": "Пусто — пароль спросят при первом подключении и предложат сохранить.",
   "host.keyInUse": "Используется сохранённый ключ",
+  "host.keySavedName": "Сохранённый файл ключа: {name}",
+  "host.keyPicked": "{name} (применится при сохранении)",
+  "host.keyPasted": "Вставленный ключ (применится при сохранении)",
+  "host.keyOwnUnknown": "Имя файла этого ключа не записано. Выберите тот же файл кнопкой [Выбрать файл ключа] и сохраните — дальше имя будет видно.",
+  "host.keySharedUnknown": "Имя файла ключа этой учётной записи не записано. В режиме «Только для этого сервера» выберите тот же файл кнопкой [Выбрать файл ключа] и сохраните, чтобы записать его.",
   "host.keyPaste": "Или вставьте содержимое ключа",
   "host.keyPasteHelp": "Поддерживаются OpenSSH, PEM и PuTTY PPK (v2 и v3). Содержимое ключа хранится в зашифрованном виде.",
   "host.agentNote": "В Windows используются агент OpenSSH и Pageant, в остальных системах — агент SSH_AUTH_SOCK. Если аутентификация через агент не удалась, запрашивается пароль.",
@@ -806,6 +811,10 @@
   "be.jump.title": "Промежуточный сервер {alias}",
   "be.jump.notFound": "Промежуточный сервер не найден",
   "be.ssh.pwSaved": "Пароль сохранён в зашифрованном виде",
+  "be.ssh.pwNotSavedKey": "Этот сервер использует учётную запись SSH-ключа «{name}». Пароль не сохранён, чтобы не изменить общую учётную запись — правый клик > Добавить открытый ключ на этот сервер…, и пароль больше не будут спрашивать",
+  "be.ssh.pwSavedOwn": "Общая учётная запись «{name}» не изменена, пароль сохранён в зашифрованном виде только для этого сервера",
+  "be.ssh.pwOwnName": "Пароль {alias}",
+  "be.cred.keyRepaired": "Восстановлено учётных записей SSH-ключей, ошибочно превращённых в парольные: {count} ({names}). Переименовать можно кнопкой [Имя] в Настройки > Безопасность",
   "be.ssh.agentFwdNoAgent": "Перенаправление агента: на этом ПК не запущен SSH-агент, перенаправление не выполняется",
   "be.ssh.agentFwdRefused": "Не удалось включить перенаправление агента: {error}",
   "be.dlg.saveBackup": "Сохранить резервную копию",
--- a/cli-manager-cr/locales/tw.json
+++ b/cli-manager-cr/locales/tw.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "已儲存密碼。如需變更請重新輸入。",
   "host.pwEmptyHelp": "留空則首次連線時詢問，並可選擇是否儲存。",
   "host.keyInUse": "正在使用已儲存的金鑰",
+  "host.keySavedName": "已儲存的金鑰檔案：{name}",
+  "host.keyPicked": "{name}（儲存後生效）",
+  "host.keyPasted": "貼上的金鑰（儲存後生效）",
+  "host.keyOwnUnknown": "此金鑰未記錄檔名。用 [選擇金鑰檔] 選擇同一個檔案並儲存後，下次即可顯示名稱。",
+  "host.keySharedUnknown": "此帳戶的金鑰檔名未記錄。在「僅為此伺服器儲存」中用 [選擇金鑰檔] 選擇同一個檔案並儲存即可記錄。",
   "host.keyPaste": "或貼上金鑰內容",
   "host.keyPasteHelp": "支援 OpenSSH、PEM、PuTTY PPK（v2、v3）。金鑰內容將加密儲存。",
   "host.agentNote": "在 Windows 上使用 OpenSSH 代理程式和 Pageant，在其他系統上使用 SSH_AUTH_SOCK 代理程式。代理程式驗證失敗時會詢問密碼。",
@@ -806,6 +811,10 @@
   "be.jump.title": "{alias} 跳板伺服器",
   "be.jump.notFound": "找不到跳板伺服器",
   "be.ssh.pwSaved": "已加密儲存密碼",
+  "be.ssh.pwNotSavedKey": "此伺服器使用 SSH 金鑰帳戶「{name}」。為保護共用帳戶，未儲存密碼 — 右鍵 > 將公開金鑰新增到此伺服器… 註冊金鑰後下次不再詢問",
+  "be.ssh.pwSavedOwn": "保留共用帳戶「{name}」不變，已為此伺服器單獨加密儲存密碼",
+  "be.ssh.pwOwnName": "{alias} 密碼",
+  "be.cred.keyRepaired": "已還原 {count} 個被誤改為密碼帳戶的 SSH 金鑰帳戶：{names}。可在 設定 > 安全性 中用 [重新命名] 重新命名",
   "be.ssh.agentFwdNoAgent": "代理程式轉送：本機沒有執行中的 SSH 代理程式，未進行轉送",
   "be.ssh.agentFwdRefused": "無法啟用代理程式轉送：{error}",
   "be.dlg.saveBackup": "儲存備份",
--- a/cli-manager-cr/locales/zh.json
+++ b/cli-manager-cr/locales/zh.json
@@ -685,6 +685,11 @@
   "host.pwSavedHelp": "已保存密码。如需更改请重新输入。",
   "host.pwEmptyHelp": "留空则首次连接时询问，并可选择是否保存。",
   "host.keyInUse": "正在使用已保存的密钥",
+  "host.keySavedName": "已保存的密钥文件：{name}",
+  "host.keyPicked": "{name}（保存后生效）",
+  "host.keyPasted": "粘贴的密钥（保存后生效）",
+  "host.keyOwnUnknown": "此密钥未记录文件名。用 [选择密钥文件] 选择同一文件并保存后，下次即可显示名称。",
+  "host.keySharedUnknown": "此账户的密钥文件名未记录。在“仅为此服务器保存”中用 [选择密钥文件] 选择同一文件并保存即可记录。",
   "host.keyPaste": "或粘贴密钥内容",
   "host.keyPasteHelp": "支持 OpenSSH、PEM、PuTTY PPK（v2、v3）。密钥内容将加密保存。",
   "host.agentNote": "在 Windows 上使用 OpenSSH 代理和 Pageant，在其他系统上使用 SSH_AUTH_SOCK 代理。代理认证失败时会询问密码。",
@@ -806,6 +811,10 @@
   "be.jump.title": "{alias} 跳板服务器",
   "be.jump.notFound": "找不到跳板服务器",
   "be.ssh.pwSaved": "已加密保存密码",
+  "be.ssh.pwNotSavedKey": "此服务器使用 SSH 密钥账户“{name}”。为保护公共账户，未保存密码 — 右键 > 将公钥添加到此服务器… 注册密钥后下次不再询问",
+  "be.ssh.pwSavedOwn": "保留公共账户“{name}”不变，已为此服务器单独加密保存密码",
+  "be.ssh.pwOwnName": "{alias} 密码",
+  "be.cred.keyRepaired": "已恢复 {count} 个被误改为密码账户的 SSH 密钥账户：{names}。可在 设置 > 安全 中用 [重命名] 重命名",
   "be.ssh.agentFwdNoAgent": "代理转发：本机没有正在运行的 SSH 代理，未进行转发",
   "be.ssh.agentFwdRefused": "无法启用代理转发：{error}",
   "be.dlg.saveBackup": "保存备份",
--- a/cli-manager-cr/spec/data/store.md
+++ b/cli-manager-cr/spec/data/store.md
@@ -42,6 +42,7 @@
 | username | 문자열 | |
 | authType | `password` `key` `agent` `ask` | 새 서버 기본 `password` |
 | credentialId | 문자열 또는 null(선택) | 볼트 항목 id |
+| keyFile | 문자열(선택) | (2026-12-02, D168) 이 서버 전용 키를 불러온 **파일 이름**(경로 없이, 예: `id_ed25519`). 표시용(ui/host-editor.md §1.2)이고 접속에는 쓰지 않는다 — 키 내용은 볼트에만 있다. 인증이 `key` 일 때만 둔다 — 이 서버 전용 계정이면 고른 파일, 저장된 계정 사용(공유)이면 그 계정의 파일 이름(같은 계정을 쓰는 다른 서버의 `keyFile` 또는 `~/.ssh` 에서 찾은 이름, 2026-12-02 D170). 붙여 넣은 키·다른 인증이면 없다. 계정의 파일 이름은 따로 저장하지 않고 이 필드들에서 모은다(볼트 형식은 원래 앱 호환이라 그대로) |
 | jumpHostId | 문자열 또는 null(선택) | 점프 호스트 서버 id. 값이 `direct` 이면 jumpDirect 사용 |
 | jumpDirect | 객체(선택) | host, port, username, authType(`password`/`key`), credentialId(선택) |
 | agentForward | 불리언(선택) | SSH 에이전트 전달(2026-11-23, D111). 없으면 끔. SSH 만 쓴다 |
--- a/cli-manager-cr/spec/import.md
+++ b/cli-manager-cr/spec/import.md
@@ -102,7 +102,7 @@
 1. **폴더**: 이름이 있으면 **같은 이름의 최상위 폴더**를 찾아 쓰고, 없으면 새 최상위 폴더(환경 `none`, 정렬 키=현재 폴더 수)를 만든다. 이름이 비면 폴더 없음(최상위).
    - **하위 폴더(`folderPath`)**: 후보에 `folderPath` 가 있으면 위 폴더(없으면 최상위)에서 시작해 이름마다 **같은 부모 아래 같은 이름의 폴더**를 찾아 쓰고, 없으면 새로 만든다(환경 `none`, 정렬 키=그때의 폴더 수). 같은 적용 안에서 만든 폴더도 다시 찾는다. 빈 이름은 건너뛴다. 서버는 마지막 폴더에 넣는다.
 2. 후보마다 서버를 만든다(새 UUID, 정렬 키=현재 서버 수에서 이어서).
-   - **키 파일**: `keyFile` 이 있으면 파일을 읽어 — 읽지 못하면 건너뛰기 목록에 `{이름}: 키 파일을 읽지 못함 ({경로})` 추가. 읽었고 **볼트가 열려 있으면** 볼트에 항목(이름 `{후보 이름} 키`, 종류 key, 사용자 이름=서버 사용자)으로 저장하고 서버에 연결(키 개수 +1). 볼트가 잠겨 있으면 복사하지 않는다.
+   - **키 파일**: `keyFile` 이 있으면 파일을 읽어 — 읽지 못하면 건너뛰기 목록에 `{이름}: 키 파일을 읽지 못함 ({경로})` 추가. 읽었고 **볼트가 열려 있으면** 볼트에 항목(이름 `{후보 이름} 키`, 종류 key, 사용자 이름=서버 사용자)으로 저장하고 서버에 연결(키 개수 +1). 이때 서버의 `keyFile` 에 그 파일 이름(경로 없이, `\`·`/` 모두 나눔표로 봄)을 둔다(2026-12-02, D168). 볼트가 잠겨 있으면 복사하지 않는다(keyFile 도 없음).
    - **환경**: 후보 이름(소문자)이 `prod`/`prd`/`live`/`운영` 으로 **시작**하면 prod, `stg`/`stage`/`staging`/`func`/`기능` 이면 stage(기능테스트), `perf`/`성능` 이면 perf(성능테스트), `dev`/`test`/`개발` 이면 dev, 그 외 프로토콜이 시리얼이면 device, 아니면 none.
    - **기본값**: 프로토콜 없으면 ssh, 포트 없으면 22, **인증**: 키 파일을 볼트에 저장했으면 `key`, 아니고 후보의 인증이 `key` 였으면 `agent`, 그 외 `password`. 별칭 없으면 후보 이름. 인코딩 없으면 utf-8, 터미널 종류 없으면 xterm-256color, 연결 유지 값이 없거나 0 이면 30, 포워딩 없으면 빈 목록.
    - **태그**: 출처 한 개(`putty`/`securecrt`/`xshell`/`ssh-config`/`aws`). **자동 실행 명령·시리얼·메모는 비어 있지 않을 때만** 복사. 후보에 로그인 스크립트 단계(`host.loginScript`, 각 `{expect, send}`)가 있으면 로컬이 아닌 서버에 `loginScript` 로 옮기고 단계마다 새 id 를 준다(2026-11-27, D150 — 지금은 이 단계를 채우는 가져오기가 없다).
--- a/cli-manager-cr/spec/ipc.md
+++ b/cli-manager-cr/spec/ipc.md
@@ -59,6 +59,7 @@
 | `session.xmodemCancel` | id | (D164) 진행 중인 XMODEM 전송 취소. 없으면 아무것도 안 함 |
 | `key.generate` | {name, type?: ed25519\|rsa, bits?: 3072\|4096, passphrase?} | (2026-11-28, D162) 키를 만들어 보관함에 `key` 계정으로 저장. 결과 `{cred: 계정 메타, publicKey, fingerprint}`. 이름이 비면 오류 (behavior/ssh-keys.md §1) |
 | `key.publicKey` | credId | (D162) 키 계정의 `{publicKey, fingerprint}`. 비밀번호 계정이면 오류 |
+| `key.matchFile` | credId | (2026-12-02, D169) 키 계정의 키와 **같은 키가 든 파일의 이름**을 `~/.ssh`(키 파일 선택 창이 여는 폴더)에서 찾아 돌려준다. 없으면 `""`. 비교 순서: 내용이 같은 파일(줄바꿈·앞뒤 공백 무시) → 공개 키 지문이 같은 개인 키 파일 → 지문이 같은 `.pub` 의 짝(`.pub` 을 뗀 이름) 파일. 64KB 넘는 파일, `known_hosts`·`authorized_keys`·`config`·`environment` 로 시작하는 이름, 하위 폴더는 보지 않는다. 비밀번호 계정이면 `""`, 보관함이 잠겨 있으면 오류 (ui/host-editor.md §1.2) |
 | `key.install` | sessionId, credId | (D162) 그 SSH 세션의 연결로 공개 키를 서버 `authorized_keys` 에 넣는다. 결과 `{status: added\|exists, fingerprint}`. SSH 가 아니면 오류 (ssh-keys.md §3) |
 | `session.ack` | id, 처리한 출력 묶음 수(정수) | 없음. 프런트가 `session.data` 묶음을 터미널에 다 쓴 뒤 보낸다(출력 흐름 제어, behavior/session.md §8). 모르는 id·넘치는 수는 무시 |
 | `local.shells` | | `[{path, label}]` (첫 항목이 기본) |
--- a/cli-manager-cr/spec/protocols.md
+++ b/cli-manager-cr/spec/protocols.md
@@ -41,7 +41,13 @@
   3. 계정에 비밀번호가 있으면 비밀번호 인증.
   4. 키보드-인터랙티브: 질문이 **하나이고 에코가 없고 질문에 "pass" 가 들어 있으면** 비밀번호 요청 화면으로 처리(아래), 그 외는 "추가 인증" 요청(서버가 준 안내문·질문·에코 여부 그대로).
   5. 비밀번호 직접 입력: 서버 이름·사용자 이름이 들어간 안내 `{사용자}@{호스트} 비밀번호` 로 비밀번호 요청. **실패하면 최대 4번까지 다시 묻는다.** 두 번째 시도부터 요청에 "실패" 표시(failed).
-- 비밀번호 요청 화면은 "암호화해 저장" 체크를 허용한다(allowSave). 인증에 **성공했을 때만** 저장 처리한다: 볼트가 열려 있고 저장된 서버일 때, 서버 별칭 이름의 비밀번호 항목을 저장(기존 계정이 있으면 갱신)하고 서버의 계정 연결을 갱신. 서버 사용자 이름이 비어 있었으면 입력한 사용자 이름을 채우고, 인증 방식이 `ask` 였으면 `password` 로 바꾼다. 저장 후 "데이터 변경됨" 이벤트를 보내고 터미널에 안내 "비밀번호를 암호화해 저장했습니다".
+- 비밀번호 요청 화면은 "암호화해 저장" 체크를 허용한다(allowSave). 인증에 **성공했을 때만** 저장 처리한다: 볼트가 열려 있고 저장된 서버일 때, 서버에 연결된 계정에 따라 다르게 저장한다(2026-12-02 D172 — 전에는 연결된 계정의 id 로 늘 "별칭 이름의 비밀번호 항목"을 써서, **키 계정이나 여러 서버가 함께 쓰는 공통 계정이 이 서버의 비밀번호 계정으로 바뀌었다**):
+  - **키 계정**이면 저장하지 않는다(볼트·서버 설정 그대로). 터미널 안내 "이 서버는 SSH 키 계정 "{이름}"을(를) 씁니다. 공통 계정을 지키려고 비밀번호는 저장하지 않았습니다 — 우클릭 > 공개 키를 이 서버에 등록… 으로 키를 등록하면 다음부터 묻지 않습니다".
+  - **다른 서버도 쓰는 비밀번호 계정**(그 계정을 서버 계정·경유 서버 계정·프록시 계정으로 쓰는 다른 서버가 있음)이면 그 계정은 그대로 두고, 새 비밀번호 항목(이름 = 별칭, 그 이름의 계정이 이미 있으면 "{별칭} 비밀번호")을 만들어 이 서버에 연결한다. 안내 "공통 계정 "{이름}"은(는) 그대로 두고, 이 서버 전용 비밀번호를 암호화해 저장했습니다".
+  - **이 서버만 쓰는 비밀번호 계정**이면 그 계정을 갱신(이름 = 별칭)한다. 연결된 계정이 없거나 볼트에 없으면 새로 만든다. 안내 "비밀번호를 암호화해 저장했습니다".
+  - 저장했으면 서버의 계정 연결을 갱신하고, 서버 사용자 이름이 비어 있었으면 입력한 사용자 이름을 채우고, 인증 방식이 `ask`·빈 값·`key` 였으면 `password` 로 바꾼다. 저장 후 "데이터 변경됨" 이벤트를 보낸다.
+  - **되돌리기**(D172): 볼트가 열릴 때마다, 종류가 `password` 인데 비밀 객체에 개인 키가 있고 그 계정을 인증 `key` 인 서버가 쓰는 항목은 종류를 `key` 로 되돌린다(전 버전이 망가뜨린 키 계정. 이름은 알 수 없어 그대로). 되돌린 것이 있으면 정보 토스트 "비밀번호 계정으로 잘못 바뀐 SSH 키 계정 {개수}개를 되돌렸습니다: {이름들}. 설정 > 보안에서 [이름]으로 이름을 바꿀 수 있습니다".
+  - **안내 시점·모양**(2026-12-02, D173): 위 저장 처리와 접속 시각 갱신은 인증이 끝난 직후, **셸을 열기 전에** 한다(안내가 서버의 첫 출력과 섞이지 않게). 접속 중 안내(경유 서버·프록시·프록시 명령·에이전트 전달·비밀번호 저장 등)는 줄바꿈으로 끝나지 않으면 `● {안내}`(정보 색) + CRLF 한 줄로 감싸 보인다(이미 꾸민 여러 줄 글 — 포트 포워딩 안내 — 는 그대로). 접속이 끝나면 지금 줄을 지우므로(session.md §3) 전에는 줄바꿈 없이 나간 긴 안내의 마지막 줄이 지워져 잘렸다.
 - 점프(베스천) 구간의 비밀번호는 **대상 서버의 계정을 덮어쓰지 않는다**: 저장된 서버를 베스천으로 쓸 때는 저장하지 않고, "직접 입력" 베스천은 이름 `{대상 표시 이름} 경유 서버` 의 별도 항목에만 저장하고 대상 서버의 `jumpDirect.credentialId` 만 갱신(즉석 연결(`adhoc-`)은 저장 안 함).
 
 ### 2.3 호스트 키 확인
--- a/cli-manager-cr/spec/ui/host-editor.md
+++ b/cli-manager-cr/spec/ui/host-editor.md
@@ -30,9 +30,10 @@
 - **인증 방식**(세그먼트): 비밀번호 / 개인 키(열쇠 아이콘) / SSH 에이전트 (Pageant) / 매번 묻기
 - 인증 방식이 비밀번호·개인 키일 때 **계정 저장 방식**(세그먼트): "이 서버에만 저장" / "저장된 계정 사용".
   - **공유 계정 선택**: 드롭다운 "저장된 계정"(첫 항목 "선택하세요", 항목은 `이름 (사용자) · 키|비밀번호`), 도움말 "같은 계정을 쓰는 서버 여러 대가 하나의 비밀번호를 공유합니다. 비밀번호를 바꾸면 모두 적용됩니다."
+    - (2026-12-02, D170) 인증이 키 파일이고 고른 계정이 **키 계정**이면 드롭다운 아래에 그 계정의 키 파일 이름: 같은 계정을 쓰는 서버 중 `keyFile` 이 있는 첫 서버의 값(data/store.md §3), 없으면 보관함이 열려 있을 때 `key.matchFile` 로 `~/.ssh` 에서 찾은 이름 → **"저장된 키 파일: {이름}"**(열쇠 아이콘). 모르면 흐린 안내 "이 계정의 키 파일 이름이 기록되지 않았습니다. "이 서버에만 저장"에서 [키 파일 선택]으로 같은 파일을 고르고 저장하면 기록됩니다.". 저장하면 그 이름을 이 서버의 `keyFile` 로 둔다(모르면 없음).
   - 편집으로 열 때 이 서버가 쓰는 계정이 있고 **계정 이름이 이 서버 별칭과 다르며 같은 계정을 쓰는 서버가 2개 이상**이면 처음부터 "저장된 계정 사용"으로 시작한다.
   - **이 서버 전용 + 비밀번호**: 입력창 "비밀번호"(가려짐). 저장된 계정이 있으면 플레이스홀더 "••••••••  (저장됨)" 과 도움말 "저장된 비밀번호가 있습니다. 바꾸려면 새로 입력하세요.", 없으면 플레이스홀더 "비밀번호" 와 도움말 "비워 두면 처음 연결할 때 묻고, 저장 여부를 선택할 수 있습니다."
-  - **이 서버 전용 + 개인 키**: [키 파일 선택] 버튼 + 선택한 경로(없으면 저장된 키가 있을 때 "저장된 키 사용 중", 아니면 "선택된 키 없음") / "또는 키 내용 붙여넣기"(4줄 입력, 플레이스홀더 `-----BEGIN OPENSSH PRIVATE KEY-----`) / "키 암호 (있으면)". 도움말 "OpenSSH, PEM, PuTTY PPK(v2·v3) 지원. 키 내용은 암호화되어 저장됩니다." PuTTY PPK 는 형식 2·3 모두 변환 없이 그대로 저장한다(2026-11-23, D106 — 전에는 v3 를 막고 변환을 안내했다).
+  - **이 서버 전용 + 개인 키**: [키 파일 선택] 버튼(파일 선택 창, `~/.ssh` 에서 시작) + 상태 글(2026-12-02 D168, 위에서부터 먼저 맞는 하나): 이번에 고른 파일이 있고 키 내용을 그 뒤 고치지 않았으면 **`{파일 이름} (저장하면 적용)`**(경로 없이, 열쇠 아이콘) / 키 내용 칸에 글자가 있으면 "붙여 넣은 키 (저장하면 적용)" / 저장된 키가 있고 파일 이름(data/store.md §3 `keyFile`, 없으면 같은 계정을 쓰는 다른 서버의 `keyFile` — 2026-12-02 D170)이 있으면 **"저장된 키 파일: {파일 이름}"**(열쇠 아이콘) / 저장된 키가 있고 파일 이름이 없으면(D168 전에 저장) 보관함이 열려 있을 때 `key.matchFile`(spec/ipc.md)로 `~/.ssh` 에서 같은 키가 든 파일을 찾아, 찾았으면 **"저장된 키 파일: {파일 이름}"**(2026-12-02 D169) / 못 찾았거나 보관함이 잠겼으면 "저장된 키 사용 중" + 그 아래 흐린 안내 "파일 이름이 기록되지 않은 키입니다. [키 파일 선택]으로 같은 파일을 고르고 저장하면 다음부터 이름이 보입니다."(D170, 키 내용 칸이 비어 있을 때) / 아니면 "선택된 키 없음"(흐린 글). "저장된 키"는 연결된 볼트 항목의 종류가 `key` 일 때다(목록을 아직 못 읽었으면 저장된 인증 방식이 `key` 인지로 본다) — 비밀번호 계정이 연결된 서버에서 인증을 키 파일로 바꾸면 "선택된 키 없음". 저장할 때 `keyFile`: 새 키를 저장했으면 고른 파일 이름(붙여 넣었거나 고친 키면 없음), 키를 바꾸지 않았고 같은 계정이면 원래 값(원래 값이 없으면 `key.matchFile` 로 찾은 이름, D169), 그 밖(다른 인증·공유 계정·로컬·시리얼)은 없음 / "또는 키 내용 붙여넣기"(4줄 입력, 플레이스홀더 `-----BEGIN OPENSSH PRIVATE KEY-----`) / "키 암호 (있으면)". 도움말 "OpenSSH, PEM, PuTTY PPK(v2·v3) 지원. 키 내용은 암호화되어 저장됩니다." PuTTY PPK 는 형식 2·3 모두 변환 없이 그대로 저장한다(2026-11-23, D106 — 전에는 v3 를 막고 변환을 안내했다).
   - **SSH 에이전트**: 안내 박스 "Windows에서는 OpenSSH 에이전트와 Pageant를, 그 외에는 SSH_AUTH_SOCK 에이전트를 사용합니다. 에이전트 인증이 실패하면 비밀번호를 묻습니다."
   - **매번 묻기**: 안내 박스 "연결할 때마다 비밀번호를 묻습니다. 입력 창에서 "저장"을 선택하면 다음부터 자동으로 로그인됩니다."
 
--- a/CLAUDE.md
+++ b/CLAUDE.md
@@ -114,6 +114,6 @@
 
 > `cli-manager`(BrightTerm v1.1.0 이식물, 옛 TermGo)는 2026-11-13 사용자 지시로 폴더를 삭제했다. git 이력에는 남아 있지만 **clean-room 규칙상 이력에서도 열람·복원하지 않는다**.
 
-**KI 번호는 레포 전체에서 이어진다.** 다음 번호: KI-014.
+**KI 번호는 레포 전체에서 이어진다.** 다음 번호: KI-016.
 공통 항목은 `.claude/known-issues.md`, 프로젝트 항목은 `<project>/.claude/known-issues.md`.
 WIP 재개 시 모두 스캔: `grep -l 'Status\*\*: in-progress' .claude/wip/*.md */.claude/wip/*.md`
~~~~~~~~


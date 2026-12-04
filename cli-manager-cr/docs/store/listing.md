# 스토어 등록 정보 초안 (Partner Center > 스토어 등록 정보에 붙여 넣기)

> 2026-11-14 처음 씀, 2026-11-28 1.2.0 기준으로 설명·기능 목록 갱신(D161), 2026-12-04 1.3.0 기준으로 갱신(D194 — 모니터링·통합 로그 단락과 기능 2개). 길이 제한: 설명 10,000자, 기능 항목 각 200자·최대 20개, 짧은 설명 270자, 검색어 최대 7개.

## English (en-us)

**Product name**: DariTerm

**Short description**
A terminal for SSH, Telnet, serial and local shells, with SFTP file transfer, split panes and encrypted credential storage.

**Description**
DariTerm keeps all your server connections in one window.

Connect over SSH, Telnet or a serial port, or open a local shell (Command Prompt, PowerShell, WSL). Organize servers into folders, open several sessions side by side in split panes, and type into many sessions at once with broadcast input.

Move files with the built-in SFTP browser: drag and drop between your PC and the server. Or run sz and rz on the server to transfer files right in the terminal (ZMODEM).

Automate routine work: login scripts answer prompts such as a sudo password every time you connect, output triggers notify you or reply when a line of output appears, and macros replay what you type, on one session or on every broadcast target.

Watch your servers while you work: a monitoring window graphs CPU and memory for up to six servers and shows the fullest disk, and a merged log window interleaves the output of up to four sessions in the order it arrives, so you can follow logs from several servers on one screen. Both windows snap to the edge of the main window.

Forward ports (local, remote and a SOCKS proxy) and see their status, connections and traffic. Reach servers through an HTTP or SOCKS5 proxy, a chain of jump hosts or a proxy command.

Create SSH keys and add them to a server from an open session to stop typing passwords. For serial devices, view received bytes as hex, send hex bytes and transfer files with XMODEM.

Passwords and private keys are stored on your PC, encrypted and locked with an app lock password. Nothing is sent to the developer. Back up and restore your settings as a file, and import servers from PuTTY, SecureCRT, Xshell, your SSH config or AWS EC2. A searchable help window explains every feature.

The interface is available in 10 languages: English, Korean, Japanese, Chinese (Simplified and Traditional), German, French, Spanish, Portuguese (Brazil) and Russian.

Free for personal use. Business use requires a license — contact soli97403@gmail.com.

**Features**
- SSH, Telnet, serial (COM) and local shell (cmd, PowerShell, WSL) sessions
- SFTP file browser with drag and drop
- Tabs and split panes
- Broadcast input to many sessions at once
- Server folders, search and quick connect (type user@host to connect)
- Passwords and keys stored encrypted, locked with an app lock password
- Backup and restore of all settings
- Login scripts, output triggers and macros to automate repetitive typing
- Port forwarding (local, remote, SOCKS) with live status and traffic
- Connect through HTTP/SOCKS5 proxies, jump hosts or a proxy command
- ZMODEM (sz/rz) file transfer in the terminal
- Create SSH keys and add them to servers in one click
- Serial hex view, hex send and XMODEM file transfer
- Server monitoring: CPU, memory and disk graphs for up to six servers, with Excel export
- Merged log: follow the output of up to four sessions in one window, with filter and save
- Keyword highlighting and per-line timestamps in session logs
- Import from PuTTY, SecureCRT, Xshell, SSH config and AWS EC2
- Searchable built-in help
- 10 interface languages

**Search terms** (키워드, 하나씩 Enter): ssh, terminal, sftp, telnet, serial, console, ssh client — 다른 제품 이름(PuTTY 등)은 키워드에 넣지 않는다(스토어 정책)

**Copyright and trademark info**: Copyright (c) 2026 YangHun Lee

**Developer**: YangHun Lee

**Additional license terms**
Free for personal, non-commercial use. Use by or for a business, organization or government requires a paid license per user. Contact soli97403@gmail.com. The full license is shown in the app under Settings > About.

**What's new in this version** (1.3.0 — 이 버전의 새로운 기능, 1500자 이내(1161자). 전체 이력은 [CHANGELOG.md](../../CHANGELOG.md))
- Server monitoring: a separate window graphs CPU and memory for up to six servers, shows the fullest disk, exports the last hour to Excel with a chart, and snaps to the main window. Works on Linux, macOS, FreeBSD and Windows servers without typing anything into your terminal.
- Merged log: put up to four session panes into one window and read their output line by line in the order it arrives, with a timestamp and the pane name on each line. Filter, pause, save, or keep writing to a file. Your own typed commands are left out.
- The pane title shows the server OS, such as Rocky 9.8.
- Interrupted SFTP transfers can resume where they stopped, with a checksum check at the end. Transfers can be cancelled from the list.
- Launching DariTerm again brings the open window to the front instead of starting a second copy.
- The server editor shows the SSH key file you chose.
- When key sign-in fails and DariTerm asks for a password, it tells you why and how to add your key to the server.
- Fixed: saving a password asked at connect time could overwrite a shared or key account; paste right after copy was sometimes empty; long connect messages were cut off.

**What's new in version 1.2.0** (지난 버전 — 참고용, 붙여 넣지 않는다)
- Login scripts answer prompts such as a sudo password on every connect, and can send vault secrets.
- Output triggers notify you (also in the Windows notification center), play a sound or reply when a line of output contains your text, for all sessions or one server.
- Macros: record what you type or build steps that wait for output, and run them on all broadcast targets.
- Snippet variables: write {{name}} in a snippet and DariTerm asks for the value.
- Create SSH keys (Ed25519 or RSA) and add the public key to a server from an open SSH pane, then sign in with the key.
- Serial tools: view received bytes as hex, send hex bytes, and send or receive files with XMODEM and XMODEM-1K.
- Port forwarding status, connections and traffic; ProxyCommand; ssh config ProxyJump chains on import.
- A searchable help window with FAQ and screenshots, and per-session traffic in the pane header.
- Fixed: the Store update check always failed; Xshell .xsh files were hidden in the file picker; a screensaver without the logon screen could lock the app; environment tags wrapped in narrow panes.

**What's new in version 1.1.0** (지난 버전 — 참고용, 붙여 넣지 않는다)
- Use PuTTY .ppk keys (format 2 and 3) directly; SSH agent sign-in also uses Pageant on Windows.
- Connect through an HTTP or SOCKS5 proxy, forward your SSH agent (ssh -A), and open a SOCKS proxy over SSH (dynamic forwarding, ssh -D).
- ZMODEM file transfer: run sz or rz on the server to download or upload files from the terminal (SSH and serial).
- New Settings > Shortcuts: change or clear each app shortcut, or turn all app shortcuts off so the keys go to vi or tmux.
- Import sessions from Xshell (.xts export or a single .xsh session file), including folders and port forwarding.
- Keyword highlighting: show words such as ERROR or FAIL in a color you choose.
- Serial RTS/CTS and XON/XOFF flow control now take effect. New encodings: EUC-JP, GBK and Big5.
- Session logs can put a timestamp on every line; turning logging on or off applies to open sessions at once.
- Telnet and serial disconnect messages now show the cause.
- Terminal search marks the current match in red and shows matches on the scrollbar. Favorites and Recent in the server list can be collapsed.
- After an idle auto-logout on the server, DariTerm reconnects automatically (exit still closes the session).
- Store installs tell you when a new version is available and can open the Windows update dialog.
- Removed "tile all tabs" and "choose where to open", which ignored the split limits.

**What's new in version 1.0.0** (지난 버전 — 참고용, 붙여 넣지 않는다)
DariTerm 1.0 — the first full release.
- File transfers are safer: uploads, downloads, copies and edit-and-save now write to a temporary name and replace the file only when finished. If a transfer drops or is cancelled, the existing file keeps its old content and permissions.
- Servers without their own color or environment now inherit them from their folder. A server in a Production folder gets the red border and the dangerous-command check.
- The selected tab is easy to spot: the color bar on top follows the tab you select (blue if the server has no color).
- The "drop here to split" hint appears only when you drag a tab to the right edge, and no longer stays on screen after a cancelled drag.

## 한국어 (ko-kr)

**제품 이름**: DariTerm

**짧은 설명**
SSH·텔넷·시리얼·로컬 셸을 한 창에서 쓰는 터미널. SFTP 파일 전송, 화면 분할, 접속 정보 암호화 저장을 갖췄습니다.

**설명**
DariTerm 은 여러 서버 접속을 한 창에 모아 줍니다.

SSH, 텔넷, 시리얼 포트로 접속하거나 로컬 셸(명령 프롬프트, PowerShell, WSL)을 엽니다. 서버를 폴더로 묶고, 여러 세션을 화면 분할로 나란히 띄우고, 동시 입력으로 여러 세션에 한 번에 입력할 수 있습니다.

내장 SFTP 창에서 PC 와 서버 사이 파일을 끌어다 놓아 옮깁니다. 서버에서 sz·rz 를 실행해 터미널에서 바로 주고받을 수도 있습니다(ZMODEM).

반복 작업을 자동으로: 로그인 스크립트는 접속할 때마다 sudo 비밀번호 같은 물음에 답하고, 출력 트리거는 정한 글자가 출력되면 알리거나 대신 응답하고, 매크로는 친 입력을 다시 실행합니다(세션 하나 또는 동시 입력 대상 모두).

일하는 동안 서버를 지켜봅니다: 모니터링 창은 서버 최대 6대의 CPU·메모리를 그래프로 그리고 가장 많이 찬 디스크를 보여 주며, 통합 로그 창은 세션 최대 4개의 출력을 받은 순서대로 섞어 여러 서버의 로그를 한 화면에서 따라가게 합니다. 두 창 모두 본창 가장자리에 자석처럼 붙습니다.

포트 포워딩(로컬·원격·SOCKS 프록시)의 상태·연결 수·전송량을 보고, HTTP·SOCKS5 프록시, 경유 서버 체인, 프록시 명령을 거쳐 접속합니다.

SSH 키를 만들어 열린 세션에서 서버에 등록하면 비밀번호를 치지 않아도 됩니다. 시리얼 장비는 받은 바이트를 HEX 로 보고, HEX 바이트를 보내고, XMODEM 으로 파일을 주고받습니다.

비밀번호와 개인 키는 암호화해 PC 안에만 저장하고 앱 잠금 비밀번호로 잠급니다. 개발자에게 아무것도 보내지 않습니다. 설정 전체를 파일로 백업·복원하고, PuTTY·SecureCRT·Xshell·SSH config·AWS EC2 에서 서버를 가져올 수 있습니다. 검색되는 도움말 창이 기능마다 설명합니다.

화면은 10개 언어(한국어, 영어, 일본어, 중국어 간체·번체, 독일어, 프랑스어, 스페인어, 포르투갈어(브라질), 러시아어)를 지원합니다.

개인 사용은 무료입니다. 업무용은 라이선스가 필요합니다 — soli97403@gmail.com 으로 문의하세요.

**기능**
- SSH, 텔넷, 시리얼(COM), 로컬 셸(cmd, PowerShell, WSL) 세션
- 끌어다 놓기가 되는 SFTP 파일 창
- 탭과 화면 분할
- 여러 세션 동시 입력
- 서버 폴더, 검색, 빠른 접속(user@host 입력으로 바로 접속)
- 비밀번호·키 암호화 저장, 앱 잠금 비밀번호로 잠금
- 설정 전체 백업·복원
- 로그인 스크립트·출력 트리거·매크로로 반복 입력 자동화
- 포트 포워딩(로컬·원격·SOCKS)과 상태·전송량 보기
- HTTP·SOCKS5 프록시, 경유 서버, 프록시 명령을 거친 접속
- 터미널에서 ZMODEM(sz·rz) 파일 전송
- SSH 키 만들기와 서버 등록
- 시리얼 HEX 보기·보내기, XMODEM 파일 전송
- 서버 모니터링: 서버 최대 6대의 CPU·메모리·디스크 그래프, Excel 내보내기
- 통합 로그: 세션 최대 4개의 출력을 한 창에서, 필터·저장
- 키워드 강조, 세션 로그 줄마다 시각
- PuTTY·SecureCRT·Xshell·SSH config·AWS EC2 가져오기
- 검색되는 도움말
- 10개 언어 화면

**검색어**: ssh, 터미널, sftp, 텔넷, 시리얼, 콘솔, ssh 클라이언트

**저작권 및 상표 정보**: Copyright (c) 2026 YangHun Lee

**개발자**: YangHun Lee

**추가 사용 조건**
개인의 비상업적 사용은 무료입니다. 기업·단체·공공기관에서 또는 이를 위해 사용하려면 사용자별 유료 라이선스가 필요합니다. 문의: soli97403@gmail.com. 전체 라이선스는 앱의 설정 > 정보에서 볼 수 있습니다.

**이 버전의 새로운 기능** (1.3.0, 595자)
- 서버 모니터링: 별도 창에서 서버 최대 6대의 CPU·메모리를 그래프로 보고, 가장 많이 찬 디스크를 확인하고, 최근 1시간을 차트와 함께 Excel 로 내보냅니다. 본창 가장자리에 붙습니다. Linux·macOS·FreeBSD·Windows 서버에서 터미널에 아무것도 입력하지 않고 읽습니다.
- 통합 로그: 세션 창 최대 4개의 출력을 한 창에 모아 받은 순서대로 줄마다 봅니다(시각·창 이름 표시). 필터·일시 정지·저장·파일로 계속 쓰기. 직접 친 명령 줄은 빠집니다.
- 창 제목 줄에 서버 OS(예: Rocky 9.8)를 보여 줍니다.
- 끊긴 SFTP 전송을 이어서 보내고, 끝나면 checksum 으로 확인합니다. 전송 목록에서 취소할 수 있습니다.
- DariTerm 을 다시 실행하면 두 번째 창을 띄우지 않고 떠 있던 창을 앞으로 가져옵니다.
- 서버 편집에 고른 SSH 키 파일 이름이 보입니다.
- 키 로그인이 안 돼 비밀번호를 물을 때 까닭과 서버에 키를 등록하는 방법을 알려 줍니다.
- 수정: 접속 때 물은 비밀번호를 저장하면 공통 계정·키 계정이 바뀌던 문제, 복사 직후 붙여넣기가 가끔 비던 문제, 긴 접속 안내가 잘리던 문제.

**1.2.0 의 새로운 기능** (지난 버전 — 참고용, 붙여 넣지 않는다)
- 로그인 스크립트: 접속할 때마다 sudo 비밀번호 같은 물음에 답하고, 보관함 값을 보낼 수 있습니다.
- 출력 트리거: 정한 글자가 출력되면 알림(Windows 알림 센터 포함)·소리·자동 응답. 모든 세션 또는 서버 하나에만.
- 매크로: 치는 입력을 녹화하거나 출력을 기다려 가며 입력하는 단계를 만들고, 일괄 입력 대상 모두에서 실행합니다.
- 명령 모음 변수: 명령에 {{이름}} 을 적어 두면 보내기 전에 값을 묻습니다.
- SSH 키 만들기(Ed25519·RSA)와, 열린 SSH 창에서 공개 키를 서버에 등록해 키로 로그인하기.
- 시리얼 도구: 받은 바이트를 HEX 로 보기, HEX 바이트 보내기, XMODEM·XMODEM-1K 로 파일 보내기·받기.
- 포트 포워딩 상태·연결 수·전송량, 프록시 명령(ProxyCommand), ssh config ProxyJump 체인 가져오기.
- 검색되는 도움말 창(자주 묻는 질문·화면 그림), 창 머리글의 세션 전송량.
- 수정: 스토어판 업데이트 확인이 늘 실패하던 문제, Xshell 파일 선택 창에 .xsh 가 안 보이던 문제, 로그온 화면이 없는 화면 보호기에서도 앱이 잠기던 문제, 좁은 창에서 환경 태그가 꺾이던 문제.

**1.1.0 의 새로운 기능** (지난 버전 — 참고용, 붙여 넣지 않는다)
- PuTTY 키(.ppk, 형식 2·3)를 변환 없이 쓰고, Windows 의 SSH 에이전트 로그인이 Pageant 도 씁니다.
- HTTP·SOCKS5 프록시를 거쳐 접속하고, SSH 에이전트 전달(ssh -A)과 SSH 를 거치는 SOCKS 프록시(동적 포워딩, ssh -D)를 쓸 수 있습니다.
- ZMODEM 파일 전송: 서버에서 sz·rz 를 실행하면 터미널에서 바로 받고 올립니다(SSH·시리얼).
- 설정 > 단축키: 앱 단축키를 하나씩 바꾸거나 지우고, 모두 꺼서 그 키를 vi·tmux 로 보낼 수 있습니다.
- Xshell 세션 가져오기(.xts 내보내기 파일 또는 .xsh 세션 파일 하나) — 폴더와 포트 포워딩까지 옮깁니다.
- 키워드 강조: ERROR·FAIL 같은 글자를 고른 색으로 표시합니다.
- 시리얼 흐름 제어(RTS/CTS·XON/XOFF)가 실제로 동작합니다. 인코딩 EUC-JP·GBK·Big5 추가.
- 세션 로그 줄마다 시각을 붙일 수 있고, 출력 기록을 켜고 끄면 열린 세션에도 곧바로 적용됩니다.
- 텔넷·시리얼이 끊기면 끊긴 까닭을 함께 보여 줍니다.
- 터미널 찾기의 현재 항목이 빨강으로 보이고 스크롤 막대에 위치가 표시됩니다. 서버 목록의 즐겨찾기·최근 사용을 접을 수 있습니다.
- 서버의 유휴 자동 로그아웃 뒤 자동으로 다시 연결합니다(exit 는 전처럼 닫힘).
- 스토어 설치본은 새 버전을 알려 주고 Windows 업데이트 확인 창을 띄울 수 있습니다.
- 창 수 한도를 무시하던 "바둑판으로"와 "열 위치 선택"을 없앴습니다.

**1.0.0 의 새로운 기능** (지난 버전 — 참고용, 붙여 넣지 않는다)
DariTerm 1.0 — 첫 정식 버전입니다.
- 파일 전송이 더 안전해졌습니다: 올리기·받기·복사·편집 저장은 임시 이름에 쓰고 끝나야 원래 파일을 바꿉니다. 전송이 끊기거나 취소돼도 기존 파일은 전 내용과 권한 그대로입니다.
- 색·환경을 정하지 않은 서버는 폴더의 색·환경을 물려받습니다. "운영" 폴더 안의 서버는 빨간 테두리와 위험 명령 확인을 받습니다.
- 선택한 탭이 잘 보입니다: 위쪽 색 막대가 선택한 탭을 따라갑니다(서버 색이 없으면 파랑).
- "여기에 놓으면 좌우로 나눕니다" 안내는 탭을 오른쪽 가장자리로 끌 때만 나오고, 끌기를 취소하면 사라집니다.

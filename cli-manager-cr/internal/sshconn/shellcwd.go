package sshconn

import (
	"strconv"
	"strings"
	"time"
)

// 터미널 셸의 현재 폴더 읽기 (behavior/file-panel.md §2.6, D217).
//
// 파일 패널의 항목을 터미널 칸·탭에 놓으면 "그 터미널이 지금 있는 폴더"로 복사한다. SSH 는 셸의 현재 폴더를
// 클라이언트에 알려 주지 않으므로, 터미널과 별개의 exec 채널로 서버의 /proc 을 읽어 찾는다 — 메인 창에는
// 아무것도 입력하지 않는다. 같은 SSH 연결의 채널들은 서버에서 같은 부모(이 연결의 sshd) 아래에 뜨므로,
// exec 채널에서 조상을 따라 올라가 "터미널을 가진 형제"를 찾으면 그것이 이 창의 로그인 셸이다.
//
//   - /proc/<pid>/stat 이 있는 서버(Linux)에서만 된다. 그 밖(macOS·FreeBSD·Windows 서버)은 "모름".
//   - 서버가 채널을 더 열지 못하게 하면(MaxSessions 1 등) "모름".
//   - tmux 가 이 터미널에 붙어 있으면 지금 보이는 tmux 창(pane)의 폴더를 쓴다.

// G_cszShellCwdCommand 는 폴더를 찾는 데 쓸 것들을 표지 줄(@@…)로 내보내는 명령이다.
//   - 사용자의 로그인 셸이 무엇이든(bash·zsh·csh·fish) 바깥을 sh -c '…' 한 줄로 감싼다.
//     안에는 작은따옴표·느낌표(csh 기록 치환)·줄바꿈을 쓰지 않는다.
//   - @@SELF <pid>: 이 명령을 돌리는 sh.
//   - @@P <pid> <ppid> <pgrp> <sid> <tty_nr> <tpgid>: 이 사용자의 프로세스마다 한 줄(/proc/<pid>/stat 에서, 이름 뒤의 값들).
//   - @@C <pid> <폴더>: 터미널을 가진 프로세스의 현재 폴더(/proc/<pid>/cwd).
//   - @@T 다음 줄들: tmux 에 붙어 있는 터미널과 그 터미널에 보이는 창의 폴더 `<tty>|<폴더>`.
//   - 프로세스 한 줄을 짧게(값 6개) 내보내 출력 상한(G_ciExecOutputMax)을 넘지 않게 한다.
const G_cszShellCwdCommand = `sh -c '` +
	`echo "@@SELF $$"; ` +
	`for d in /proc/[0-9]*; do if [ -O "$d" ]; then ` +
	`s=; read -r s 2>/dev/null <"$d/stat"; r=${s##*) }; set -- $r; ` +
	`case "$5" in "") ;; *) echo "@@P ${d#/proc/} $2 $3 $4 $5 $6"; ` +
	`case "$5" in 0) ;; *) echo "@@C ${d#/proc/} $(readlink "$d/cwd" 2>/dev/null)";; esac;; esac; ` +
	`fi; done; ` +
	`echo "@@T"; tmux list-clients -F "#{client_tty}|#{pane_current_path}" 2>/dev/null; ` +
	`echo "@@END"'`

// g_durShellCwd 는 명령의 시한이다. 넘으면 "모름"(놓은 파일은 전 규칙의 폴더로 간다).
var g_durShellCwd = 3 * time.Second

// g_ciShellCwdMaxUp 은 조상을 따라 올라가는 최대 단계다 (sh → 로그인 셸 -c → sshd 면 2단계).
const g_ciShellCwdMaxUp = 6

// shellProc 은 @@P 한 줄이다.
type shellProc struct {
	iPid   int
	iPpid  int
	iSid   int
	iTty   int // 제어 터미널 장치 번호(없으면 0)
	iTpgid int // 그 터미널의 앞쪽(foreground) 프로세스 그룹
}

// ShellCwd 는 이 연결의 터미널 셸이 지금 있는 폴더(서버의 절대 경로)를 돌려준다. 알 수 없으면 false.
func (pConn *Conn) ShellCwd() (string, bool) {
	if pConn == nil || pConn.Client == nil {
		return "", false
	}
	bOut, errRun := pConn.OutputTimeout(G_cszShellCwdCommand, g_durShellCwd)
	if errRun != nil {
		return "", false
	}
	return ParseShellCwd(string(bOut))
}

// ParseShellCwd 는 G_cszShellCwdCommand 의 출력에서 터미널 셸의 현재 폴더를 고른다. 알 수 없으면 false.
//  1. 명령을 돌린 sh 에서 조상을 따라 올라가며, 그 조상의 다른 자식 가운데 "터미널을 가진 세션 리더"를 찾는다
//     — 이 SSH 연결의 로그인 셸이다. 둘 이상이면(어느 창인지 알 수 없다) 모름.
//  2. 그 터미널에 tmux 가 붙어 있으면 tmux 가 알려 준 폴더.
//  3. 그 터미널의 앞에서 도는 프로그램(안에서 다시 띄운 셸 등)의 폴더. 읽을 수 없으면(sudo 로 바꾼 사용자 등) 로그인 셸의 폴더.
func ParseShellCwd(szOut string) (string, bool) {
	state := ParseShellState(szOut)
	return state.M_szCwd, state.M_szCwd != ""
}

// 터미널 앞쪽(foreground) 상태 (AI 연결의 세션 상태·명령이 끝났는지 보기, D220).
const (
	G_cszFgPrompt  = "prompt"  // 로그인 셸이 앞에 있다 — 프롬프트에서 입력을 기다리는 것으로 본다
	G_cszFgBusy    = "busy"    // 다른 프로그램이 앞에서 돌고 있다
	G_cszFgUnknown = "unknown" // 알 수 없다(/proc 이 없는 서버, 채널 거부, tmux 안 등)
)

// ShellState 는 이 연결의 터미널 셸 상태다.
type ShellState struct {
	M_szCwd        string // 현재 폴더(모르면 빈 글자)
	M_szForeground string // G_cszFg…
}

// ShellState 는 터미널 셸의 현재 폴더와 앞쪽 상태를 한 번에 읽는다(ShellCwd 와 같은 명령, 별개 exec 채널).
func (pConn *Conn) ShellState() ShellState {
	if pConn == nil || pConn.Client == nil {
		return ShellState{M_szForeground: G_cszFgUnknown}
	}
	bOut, errRun := pConn.OutputTimeout(G_cszShellCwdCommand, g_durShellCwd)
	if errRun != nil {
		return ShellState{M_szForeground: G_cszFgUnknown}
	}
	return ParseShellState(string(bOut))
}

// ParseShellState 는 G_cszShellCwdCommand 의 출력에서 현재 폴더(ParseShellCwd 의 규칙)와 앞쪽 상태를 고른다.
// 앞쪽 상태: 로그인 셸을 찾았고 그 터미널의 앞쪽 프로세스 그룹이 셸 자신이면 prompt, 다른 것이면 busy.
// tmux 가 붙어 있으면(앞쪽은 언제나 tmux 다) unknown.
func ParseShellState(szOut string) ShellState {
	szCwd, szFg := parseShellState(szOut)
	return ShellState{M_szCwd: szCwd, M_szForeground: szFg}
}

func parseShellState(szOut string) (string, string) {
	iSelf := 0
	mProc := map[int]shellProc{}
	mCwd := map[int]string{}
	mTmux := map[string]string{}
	bTmux, bEnd := false, false
	for _, szRaw := range strings.Split(szOut, "\n") {
		szLine := strings.TrimRight(szRaw, "\r")
		switch {
		case szLine == "@@END":
			bEnd = true
		case szLine == "@@T":
			bTmux = true
		case strings.HasPrefix(szLine, "@@SELF "):
			iSelf, _ = strconv.Atoi(strings.TrimSpace(szLine[len("@@SELF "):]))
		case strings.HasPrefix(szLine, "@@P "):
			if proc, bOk := parseShellProc(szLine[len("@@P "):]); bOk {
				mProc[proc.iPid] = proc
			}
		case strings.HasPrefix(szLine, "@@C "):
			szPid, szDir, _ := strings.Cut(szLine[len("@@C "):], " ")
			if iPid, errAtoi := strconv.Atoi(szPid); errAtoi == nil && szDir != "" {
				mCwd[iPid] = szDir
			}
		case bTmux && !bEnd:
			if szTty, szDir, bCut := strings.Cut(szLine, "|"); bCut && szTty != "" {
				mTmux[szTty] = szDir
			}
		}
	}
	if !bEnd || iSelf <= 0 {
		return "", G_cszFgUnknown
	}
	shell, bFound := findLoginShell(iSelf, mProc)
	if !bFound {
		return "", G_cszFgUnknown
	}
	bTmuxHere := false
	if szTty := ptsPath(shell.iTty); szTty != "" {
		var szDir string
		if szDir, bTmuxHere = mTmux[szTty]; usableDir(szDir) {
			return szDir, G_cszFgUnknown
		}
	}
	szFg := G_cszFgBusy
	switch {
	case bTmuxHere || shell.iTpgid <= 0:
		szFg = G_cszFgUnknown // tmux 가 붙어 있으면 앞쪽은 언제나 tmux 다 — 그 안의 셸 상태는 모른다
	case shell.iTpgid == shell.iPid:
		szFg = G_cszFgPrompt
	}
	if szDir := mCwd[shell.iTpgid]; usableDir(szDir) {
		return szDir, szFg
	}
	if szDir := mCwd[shell.iPid]; usableDir(szDir) {
		return szDir, szFg
	}
	return "", szFg
}

// parseShellProc 는 "<pid> <ppid> <pgrp> <sid> <tty_nr> <tpgid>" 를 읽는다.
func parseShellProc(szRest string) (shellProc, bool) {
	slFields := strings.Fields(szRest)
	if len(slFields) < 6 {
		return shellProc{}, false
	}
	var arrValue [6]int
	for iIdx := range arrValue {
		iValue, errAtoi := strconv.Atoi(slFields[iIdx])
		if errAtoi != nil {
			return shellProc{}, false
		}
		arrValue[iIdx] = iValue
	}
	if arrValue[0] <= 0 {
		return shellProc{}, false
	}
	return shellProc{iPid: arrValue[0], iPpid: arrValue[1], iSid: arrValue[3], iTty: arrValue[4], iTpgid: arrValue[5]}, true
}

// findLoginShell 은 iSelf 의 조상을 따라 올라가며 그 조상의 자식 가운데 터미널을 가진 세션 리더를 찾는다.
// 조상 자신의 줄은 없어도 된다(이 연결의 sshd 는 사용자 것으로 보이지 않을 수 있다) — 자식들의 ppid 로만 본다.
func findLoginShell(iSelf int, mProc map[int]shellProc) (shellProc, bool) {
	iCur := iSelf
	for iUp := 0; iUp < g_ciShellCwdMaxUp; iUp++ {
		cur, bKnown := mProc[iCur]
		if !bKnown || cur.iPpid <= 1 {
			return shellProc{}, false
		}
		var slFound []shellProc
		for _, proc := range mProc {
			if proc.iPpid == cur.iPpid && proc.iTty != 0 && proc.iPid == proc.iSid {
				slFound = append(slFound, proc)
			}
		}
		if len(slFound) == 1 {
			return slFound[0], true
		}
		if len(slFound) > 1 {
			return shellProc{}, false
		}
		iCur = cur.iPpid
	}
	return shellProc{}, false
}

// ptsPath 는 stat 의 tty_nr 을 가상 터미널 경로(/dev/pts/N)로 바꾼다. 가상 터미널이 아니면 빈 글자.
// tty_nr 은 리눅스 장치 번호다: 주 번호 = 비트 8~19, 부 번호 = 비트 0~7 과 20~31. 가상 터미널(Unix98)의 주 번호는 136 이다.
func ptsPath(iTty int) string {
	iMajor := (iTty >> 8) & 0xfff
	iMinor := (iTty & 0xff) | ((iTty >> 12) & 0xfff00)
	if iTty <= 0 || iMajor != 136 {
		return ""
	}
	return "/dev/pts/" + strconv.Itoa(iMinor)
}

// usableDir 은 대상으로 쓸 수 있는 폴더 경로인지 본다: 절대 경로이고 지워진 폴더(" (deleted)")가 아니다.
func usableDir(szDir string) bool {
	return strings.HasPrefix(szDir, "/") && !strings.HasSuffix(szDir, " (deleted)")
}

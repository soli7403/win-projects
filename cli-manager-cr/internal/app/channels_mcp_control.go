package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"dariterm/internal/i18n"
	"dariterm/internal/mcpserver"
	"dariterm/internal/monitor"
	"dariterm/internal/outbuf"
	"dariterm/internal/session"
	"dariterm/internal/sftpfs"
	"dariterm/internal/sshconn"
)

// AI 연결(MCP) 2차 — AI 가 세션을 다루는 도구의 앱 쪽 (spec/behavior/mcp.md §6~§8, D220).
//
// 권한은 두 겹이다: 설정의 "AI 가 세션을 다루게 허용"(mcp.json control) + 세션마다 "AI 제어 허용"(저장하지 않는다).
// 명령 실행·파일 전송·세션 닫기는 앱 화면에서 묻고(설정 "실행 전에 묻기", 운영 환경·위험 명령은 언제나),
// 세션 열기는 언제나 묻는다.

const (
	// g_cszEnvProd 는 운영 환경 표시다 — 이 세션에 하는 일은 설정과 상관없이 언제나 묻는다.
	g_cszEnvProd = "prod"
	// g_ciMcpAuditDetailMax 는 기록에 남기는 명령·경로의 글자 상한이다.
	g_ciMcpAuditDetailMax = 500
	// g_ciMetricsWindowMin 은 모니터링 중인 서버의 통계를 내는 구간(분)이다.
	g_ciMetricsWindowMin = 5
)

// 화면이 세션을 열고 닫는 것을 기다리는 시간. 시험에서 줄인다.
var (
	g_durMcpApproveWait = mcpserver.G_ciApproveWaitSec * time.Second
	g_durMcpUiWait      = 20 * time.Second
)

// allowControl 은 세션에 "AI 제어 허용"을 켠다. 설정에서 제어를 켜 두지 않았거나 세션이 없으면 오류. 보이기도 함께 켠다.
// szLevel 이 빈 글자면 그 세션의 환경에 정해 둔 기본 수준으로 한다(이미 켜진 세션이면 지금 수준 그대로) (D226).
func (pState *mcpState) allowControl(szId string, szLevel string) error {
	pSession, errGet := pState.pService.pSessions.Get(szId)
	if errGet != nil {
		return errGet
	}
	szEnv := pSession.Snapshot().M_szEnv
	pState.mtxData.Lock()
	if !pState.cfg.M_bEnabled || !pState.cfg.M_bControl {
		pState.mtxData.Unlock()
		return i18n.NewError("be.mcp.controlOff")
	}
	if szLevel == "" {
		if szLevel = pState.mLevel[szId]; !pState.mControl[szId] || szLevel == "" {
			szLevel = pState.envLevelLocked(szEnv)
		}
	}
	if szLevel != pState.mLevel[szId] {
		delete(pState.mTrusted, szId) // 수준을 바꾸면 "다시 묻지 않기"로 믿어 둔 명령도 지운다
	}
	pState.mShared[szId] = true
	pState.mControl[szId] = true
	pState.mLevel[szId] = szLevel
	pState.mtxData.Unlock()
	// 그 사이에 세션이 닫혔으면(닫기가 표시를 먼저 지웠다) 방금 넣은 표시를 거둔다.
	if _, errGet := pState.pService.pSessions.Get(szId); errGet != nil {
		pState.mtxData.Lock()
		delete(pState.mShared, szId)
		delete(pState.mControl, szId)
		delete(pState.mLevel, szId)
		pState.mtxData.Unlock()
		return errGet
	}
	return nil
}

func (pState *mcpState) controlledLocked() []string {
	slOut := make([]string, 0, len(pState.mControl))
	if !pState.cfg.M_bControl {
		return slOut
	}
	for szId := range pState.mControl {
		slOut = append(slOut, szId)
	}
	sort.Strings(slOut)
	return slOut
}

// --- mcpserver.Control ---

// ControlEnabled 는 설정의 "AI 가 세션을 다루게 허용"이다.
func (pState *mcpState) ControlEnabled() bool {
	pState.mtxData.Lock()
	defer pState.mtxData.Unlock()
	return pState.cfg.M_bEnabled && pState.cfg.M_bControl
}

func (pState *mcpState) OutputSince(szSessionId string, i64After int64) []outbuf.Line {
	return pState.maskLines(pState.pBuf.Since(szSessionId, i64After))
}

// shellStater 는 셸의 현재 폴더와 앞쪽 상태를 한 번에 알려 주는 세션 전송이다(SSH).
type shellStater interface {
	ShellState() sshconn.ShellState
}

// ShellState 는 셸의 현재 폴더와 앞쪽 상태다. SSH 는 별개 exec 채널로 읽는다(메인 창에 입력하지 않는다).
// 로컬 터미널은 폴더만 안다(앞쪽 상태는 모름). 그 밖은 둘 다 모름.
func (pState *mcpState) ShellState(_ context.Context, szSessionId string) mcpserver.ShellState {
	stateOut := mcpserver.ShellState{M_szForeground: mcpserver.G_cszFgUnknown}
	pSession, errGet := pState.pService.pSessions.Get(szSessionId)
	if errGet != nil {
		return stateOut
	}
	if stater, bOk := pSession.Transport().(shellStater); bOk {
		state := stater.ShellState()
		stateOut.M_szCwd = state.M_szCwd
		switch state.M_szForeground {
		case sshconn.G_cszFgPrompt:
			stateOut.M_szForeground = mcpserver.G_cszFgPrompt
		case sshconn.G_cszFgBusy:
			stateOut.M_szForeground = mcpserver.G_cszFgBusy
		}
		return stateOut
	}
	stateOut.M_szCwd = pState.pService.shellCwd(szSessionId, "")
	return stateOut
}

func (pState *mcpState) Transferring(szSessionId string) bool {
	pSession, errGet := pState.pService.pSessions.Get(szSessionId)
	return errGet == nil && pSession.Transferring()
}

// SendInput 은 세션에 글을 사용자가 친 것과 같은 길로 보낸다(통합 로그·출력 버퍼의 입력 표시도 같다).
func (pState *mcpState) SendInput(szSessionId string, szText string) error {
	pSession, errGet := pState.pService.pSessions.Get(szSessionId)
	if errGet != nil {
		return errGet
	}
	// 끊긴 세션에 Enter 를 보내면 재연결이 걸린다 — AI 의 입력으로는 그렇게 하지 않는다.
	if pSession.Transport() == nil {
		return errors.New("the session is not connected")
	}
	// 세션 인코딩(GBK·Big5·Shift_JIS)으로 바꾸면 둘째 바이트가 `|`·역슬래시·백틱인 글자가 있다 — 승인 창에서 본 글에 없던
	// ASCII 기호가 서버로 나가면(여러 바이트 글자를 모르는 셸은 그것을 기호로 읽는다) 보내지 않는다.
	if bWire := session.Encode(pSession.Encoding(), szText); !bytes.Equal(bWire, []byte(szText)) {
		for iChar := 0x21; iChar < 0x7f; iChar++ {
			if (iChar >= '0' && iChar <= '9') || (iChar >= 'A' && iChar <= 'Z') || (iChar >= 'a' && iChar <= 'z') {
				continue
			}
			if bytes.Count(bWire, []byte{byte(iChar)}) != strings.Count(szText, string(rune(iChar))) {
				return errors.New("this text cannot be sent safely in the session's character encoding (" + pSession.Encoding() +
					"): an encoded character contains the byte '" + string(rune(iChar)) + "'. Rephrase it using ASCII")
			}
		}
	}
	pState.pService.termInput(szSessionId, szText)
	return nil
}

// g_slMcpDangerExtra 는 설정의 위험 명령 패턴에 더해 AI 의 명령에만 견주는 패턴이다(붙여넣기 보호보다 넓게 잡는다).
// 막는 장치가 아니라 "언제나 묻는다"는 표시다 — 셸 특수 문자로 돌려 쓴 명령은 "다시 묻지 않기"를 쓰지 않는 것으로 따로 막는다.
var g_slMcpDangerExtra = func() []*regexp.Regexp {
	slSource := []string{
		`\brm\b.*\s(-[a-z]*[rf]|--recursive|--force)`, `\bfind\b.*\s-(delete|exec)`, `\b(init|telinit)\s+[06]\b`, `\b(poweroff|halt|shutdown|reboot)\b`,
		`\bkill(all)?\b.*\s-(9|kill|sigkill|s\s+\S+)`, `\bdd\b.*\bof=`, `>\s*/dev/(sd|nvme|vd|hd|mapper)`, `\b(wipefs|shred|mkfs|fdisk|parted)\b`,
		`\b(delete\s+from|truncate\s+table|drop\s+(table|database|schema))\b`, `\|\s*(sudo\s+)?(ba|z|k|da)?sh\b`, `\bbase64\b.*(-d|--decode)`,
		`\b(chmod|chown|chgrp)\b.*\s-[a-z]*r`, `\bkubectl\b.*\s(delete|drain|exec|apply|replace|scale|rollout|cordon|patch|edit)\b`, `\bdocker\s+(rm|system\s+prune|volume\s+rm)\b`,
		`\bsystemctl\b.*\s(stop|disable|mask|kill|isolate)\b`, `\bservice\s+\S+\s+stop\b`, `\bremove-item\b`, `\b(del|erase|rd|rmdir)\s+/[sq]`,
		`\bformat\s+[a-z]:`, `\bgit\b.*\s(push\b.*(\s-f\b|--force|\s\+)|reset\b.*--hard|clean\s+-)`, `(^|\s)(sudo|su|doas)\s`, `(^|\s)![!\w$?*-]`, `^\s*\^`,
		`\b(curl|wget)\b.*\|`, `\b(passwd|userdel|usermod|visudo|crontab\s+-r)\b`, `\biptables\s+-[FXD]`, `\bufw\s+(disable|reset)`,
		// 지우기·덮어쓰기는 어떤 꼴이든 묻는다.
		`(^|[\s/\\])(rm|unlink|rmdir|del|erase|rd|ri|shred|truncate|tee|crontab|pkill|killall|dropdb|dropuser)(\.exe)?\s`,
		// 내려받아 실행·밖으로 내보내기의 길: 받기·보내기 옵션, 네트워크 도구, 스크립트 실행.
		`\b(curl|wget)\b.*\s(-[a-z]*[otfd]|--(output|remote-name|upload-file|form|data|post-file))`,
		`(^|[\s/\\])(nc|ncat|netcat|socat|scp|sftp|ftp|tftp|rsync|ssh|telnet)(\.exe)?\s`,
		`(^|\s)(\S*[/\\])?(sh|bash|zsh|ksh|dash|fish|csh|tcsh|source|python[\d.]*|perl|ruby|node|php|lua|pwsh|powershell|cmd|wscript|cscript|mshta|rundll32|regsvr32)(\.exe)?\s+\S`,
		// `. 파일`(source)은 명령 자리(줄 처음, 잇는 글자 뒤)에 있을 때만 본다 — `grep -c . 파일` 의 `.` 은 패턴이다 (D231).
		`(^|[;&|({])\s*\.\s+\S`,
		`\b(stop-computer|restart-computer|clear-content|set-content|out-file|stop-process|stop-service|invoke-expression|iex|invoke-webrequest|iwr|start-process)\b`,
		// 장비(스위치·라우터) 명령과 운영 도구.
		`^\s*(reload|write\s+erase|erase\s|delete\s|conf(igure)?\s+t)`, `\bcopy\s+\S+\s+startup-config\b`,
		`\bterraform\s+(destroy|apply)\b`, `\bhelm\b.*\s(uninstall|delete|rollback)\b`, `\bgit\b.*\s(checkout|restore|stash\s+(drop|clear)|branch\s+-d)\b`,
		`\bdocker\b.*\s(run|exec|rmi|kill)\b`, `\b(sed|perl)\b.*\s-[a-z]*i`, `\btar\b.*\s(-i\b|--use-compress-program|--to-command|--checkpoint-action)`,
		`\bfind\b.*\s-ok(dir)?\b`, `authorized_keys|/etc/(shadow|sudoers|passwd|cron)`,
		`\bflush(all|db)\b`, `/dev/null\s+\S`,
	}
	slOut := make([]*regexp.Regexp, 0, len(slSource))
	for _, szSource := range slSource {
		slOut = append(slOut, regexp.MustCompile("(?i)"+szSource))
	}
	return slOut
}()

// Dangerous 는 명령이 설정의 위험 명령 패턴(dangerousPatterns, 대소문자 무시)에 걸리는지다.
// 화면의 붙여넣기 보호와 같은 목록이다. Go 정규식으로 읽을 수 없는 패턴은 건너뛴다.
func (pState *mcpState) Dangerous(szCommand string) bool {
	mapSnap, errSnap := pState.pService.pStore.Snapshot()
	if errSnap != nil {
		return true // 패턴을 읽지 못하면 위험한 것으로 보고 묻는다
	}
	mapSettings, _ := mapSnap["settings"].(map[string]any)
	// 저장된 값은 []any, 기본값은 []string 으로 온다.
	var slPatterns []string
	switch slValue := mapSettings["dangerousPatterns"].(type) {
	case []string:
		slPatterns = slValue
	case []any:
		for _, anyPattern := range slValue {
			if szPattern, bStr := anyPattern.(string); bStr {
				slPatterns = append(slPatterns, szPattern)
			}
		}
	}
	for _, szPattern := range slPatterns {
		if szPattern == "" {
			continue
		}
		pRe, errRe := regexp.Compile("(?i)" + szPattern)
		if errRe != nil {
			return true // 이 패턴으로는 견줄 수 없다 — 놓치느니 묻는다
		}
		if pRe.MatchString(szCommand) {
			return true
		}
	}
	for _, pRe := range g_slMcpDangerExtra {
		if pRe.MatchString(szCommand) {
			return true
		}
	}
	return false
}

// Approve 는 앱 화면에서 승인을 받는다 (ui.request kind `mcpApprove`, 답 {ok, remember}).
//   - 세션 열기, 운영 환경(prod) 세션, 위험 명령은 언제나 묻는다.
//   - 그 밖은 설정 "실행 전에 묻기"가 켜져 있고 그 세션에 "다시 묻지 않기"를 고르지 않았을 때 묻는다.
//   - "다시 묻지 않기"는 운영 환경·위험 명령·열기·닫기에는 없다.
//
// 답이 없거나(시한 g_durMcpApproveWait·요청 취소·창 닫힘) 해석할 수 없으면 승인하지 않는다.
func (pState *mcpState) Approve(ctx context.Context, approval mcpserver.Approval) mcpserver.Decision {
	bProd := approval.M_szEnv == g_cszEnvProd
	// 세션 열기와 세션 간 전송(D228)은 언제나 묻는다.
	bOpen := approval.M_szAction == mcpserver.G_cszActionOpen || approval.M_szAction == mcpserver.G_cszActionTransfer
	// Ctrl+C 보내기(D223): AI 가 run_command 로 띄운 명령을 멈추는 것이면 운영 환경 세션에서만 묻는다 — 끝나지 않는 명령을 멈추는 일이
	// 승인 창에 막히지 않게. 그 밖(사용자가 띄운 프로그램일 수 있다)은 "실행 전에 묻기"를 꺼도 묻는다.
	bInterrupt := approval.M_szAction == mcpserver.G_cszActionInterrupt
	if bInterrupt && !bProd && approval.M_bOwnJob {
		return mcpserver.G_ciDecisionOwnJob
	}
	bOpen = bOpen || bInterrupt
	pState.mtxData.Lock()
	// 묻기는 그 세션의 제어 수준이 정한다 (D229): auto 만 "위험한 것만 묻기"이고, ask·query·type 은 여기까지 온 일을 모두 묻는다
	// (query 수준의 조회 명령·폴더 목록·파일 읽기는 도구가 여기로 보내지 않는다).
	bConfirm := pState.mLevel[approval.M_szSessionId] != mcpserver.G_cszLevelAuto
	// "다시 묻지 않기"는 세션 전체가 아니라 승인한 명령의 첫 낱말(프로그램 이름)에만 남긴다 — `ls` 를 믿는다고 `curl`·`sh` 까지 믿지 않는다.
	szWord := firstWord(approval.M_szDetail)
	bTrusted := approval.M_szSessionId != "" && szWord != "" && pState.mTrusted[approval.M_szSessionId][szWord]
	pState.mtxData.Unlock()
	// 셸 특수 문자가 없는 명령 실행에만 쓴다 — 파일 읽기·전송(이 PC 의 파일이 걸린다)·입력·닫기에는 쓰지 않는다.
	// 로컬 터미널(이 PC 에서 바로 실행된다)에도 쓰지 않는다.
	// 다른 프로그램을 돌려 주는 낱말(`env ls` 를 믿으면 `env sh x.sh` 도 간다)에도 쓰지 않는다.
	bRememberKind := approval.M_szAction == mcpserver.G_cszActionRun && !approval.M_bNoRemember && szWord != "" && !wrapperWord(szWord) &&
		!pState.localSession(approval.M_szSessionId)
	// 낱말을 돌려 쓴 명령(`r''m`, `/bin/r?`)은 위험 판정을 믿을 수 없다 — "실행 전에 묻기"가 꺼져 있어도 묻는다.
	if !bOpen && !bProd && !approval.M_bDanger && !approval.M_bObscured {
		if !bConfirm {
			return mcpserver.G_ciDecisionLevel
		}
		if bTrusted && bRememberKind {
			return mcpserver.G_ciDecisionTrusted
		}
	}
	bCanRemember := bConfirm && !bProd && !approval.M_bDanger && bRememberKind
	rawAnswer, bOk := pState.pService.pRouter.Asker().AskCtx(ctx, "mcpApprove", map[string]any{
		"action":       approval.M_szAction,
		"sessionTitle": approval.M_szTitle,
		"target":       approval.M_szTarget,
		"env":          approval.M_szEnv,
		"detail":       approval.M_szDetail,
		"danger":       approval.M_bDanger,
		"toProgram":    approval.M_bToProgram,
		"canRemember":  bCanRemember,
		"rememberWord": szWord,
		"exitMark":     approval.M_bExitMark,
	}, g_durMcpApproveWait)
	if !bOk {
		return mcpserver.G_ciDecisionNoAnswer
	}
	var answer struct {
		Ok       bool `json:"ok"`
		Remember bool `json:"remember"`
	}
	if json.Unmarshal(rawAnswer, &answer) != nil || !answer.Ok {
		return mcpserver.G_ciDecisionDenied
	}
	if answer.Remember && bCanRemember {
		pState.mtxData.Lock()
		if pState.cfg.M_bControl && pState.mControl[approval.M_szSessionId] { // 그 사이에 제어를 껐으면 남기지 않는다
			if pState.mTrusted[approval.M_szSessionId] == nil {
				pState.mTrusted[approval.M_szSessionId] = map[string]bool{}
			}
			pState.mTrusted[approval.M_szSessionId][szWord] = true
		}
		pState.mtxData.Unlock()
	}
	return mcpserver.G_ciDecisionApproved
}

// firstWord 는 명령의 첫 낱말(프로그램 이름)이다. 없으면 빈 글자.
func firstWord(szCommand string) string {
	if slWords := strings.Fields(szCommand); len(slWords) > 0 {
		return slWords[0]
	}
	return ""
}

// wrapperWord 는 그 낱말이 뒤따르는 다른 프로그램을 돌려 주는 것인지다(경로가 붙어 있으면 이름만 본다).
func wrapperWord(szWord string) bool {
	szName := strings.ToLower(szWord[strings.LastIndexAny(szWord, `/\`)+1:])
	switch strings.TrimSuffix(szName, ".exe") {
	case "env", "time", "nohup", "nice", "ionice", "timeout", "xargs", "watch", "busybox", "toybox", "command", "exec", "eval", "builtin",
		"stdbuf", "setsid", "strace", "ltrace", "chroot", "unshare", "nsenter", "flock", "parallel", "start", "call", "forfiles", "runas", "script":
		return true
	}
	return false
}

// FileList 는 세션의 폴더 목록이다(SSH 는 SFTP, 로컬 터미널은 이 PC). 빈 경로는 홈(로컬 터미널은 시작 폴더).
func (pState *mcpState) FileList(szSessionId string, szPath string) (mcpserver.FileListing, error) {
	svc, errSvc := pState.pService.sftpFor(szSessionId)
	if errSvc != nil {
		return mcpserver.FileListing{}, errSvc
	}
	if pState.localSession(szSessionId) {
		if szPath != "" {
			if errGuard := pState.guardLocal(szPath); errGuard != nil {
				return mcpserver.FileListing{}, errGuard
			}
		}
		// 빈 경로(터미널의 시작 폴더)와 "~/.ssh" 처럼 풀어야 알 수 있는 경로는 푼 결과로도 본다.
		szReal, errNorm := svc.Fs.Normalize(szPath)
		if errNorm != nil {
			return mcpserver.FileListing{}, errNorm
		}
		if errGuard := pState.guardLocal(szReal); errGuard != nil {
			return mcpserver.FileListing{}, errGuard
		}
		szPath = szReal
	}
	listing, errList := svc.Fs.List(szPath)
	if errList != nil {
		return mcpserver.FileListing{}, errList
	}
	out := mcpserver.FileListing{M_szPath: listing.M_szPath, M_slEntries: make([]mcpserver.FileEntry, 0, len(listing.M_slEntries))}
	for _, entry := range listing.M_slEntries {
		out.M_slEntries = append(out.M_slEntries, mcpserver.FileEntry{M_szName: entry.M_szName, M_bIsDir: entry.M_bIsDir, M_bIsLink: entry.M_bIsLink,
			M_i64Size: entry.M_i64Size, M_i64Mtime: entry.M_i64Mtime, M_szPerm: entry.M_szPerm})
	}
	return out, nil
}

// FileRead 는 파일의 i64Offset 부터 iMax 바이트까지와 파일 크기를 돌려준다. 폴더면 오류.
func (pState *mcpState) FileRead(szSessionId string, szPath string, i64Offset int64, iMax int) ([]byte, int64, error) {
	svc, errSvc := pState.pService.sftpFor(szSessionId)
	if errSvc != nil {
		return nil, 0, errSvc
	}
	szReal, errNorm := svc.Fs.Normalize(szPath)
	if errNorm != nil {
		return nil, 0, errNorm
	}
	if pState.localSession(szSessionId) {
		if errGuard := pState.guardLocal(szReal); errGuard != nil {
			return nil, 0, errGuard
		}
	}
	be := svc.Fs.Backend()
	info, errStat := be.Stat(szReal)
	if errStat != nil {
		return nil, 0, errStat
	}
	if info.IsDir() {
		return nil, 0, errors.New("it is a folder (use sftp_list)")
	}
	if !info.Mode().IsRegular() {
		return nil, 0, errors.New("it is not a regular file")
	}
	// 크기를 0 으로 알리는 파일(/proc 아래 등)은 읽어 봐야 안다.
	if info.Size() > 0 && i64Offset >= info.Size() {
		return []byte{}, info.Size(), nil
	}
	pIn, errOpen := be.OpenReadAt(szReal, i64Offset)
	if errOpen != nil {
		return nil, 0, errOpen
	}
	defer pIn.Close()
	bData, errRead := io.ReadAll(io.LimitReader(pIn, int64(iMax)))
	if errRead != nil {
		return nil, 0, errRead
	}
	return bData, info.Size(), nil
}

// Upload 는 이 PC 의 파일·폴더를 세션의 폴더로 올린다(파일 패널의 전송 큐 — 진행은 전송 목록에 보인다).
func (pState *mcpState) Upload(szSessionId string, slLocal []string, szRemoteDir string) ([]string, error) {
	for _, szLocal := range slLocal {
		if errGuard := pState.guardLocalTree(szLocal); errGuard != nil {
			return nil, errGuard
		}
		if _, errStat := os.Stat(szLocal); errStat != nil {
			return nil, errStat
		}
	}
	if pState.localSession(szSessionId) {
		if errGuard := pState.guardLocal(szRemoteDir); errGuard != nil {
			return nil, errGuard
		}
	}
	svc, errSvc := pState.pService.sftpFor(szSessionId)
	if errSvc != nil {
		return nil, errSvc
	}
	if !svc.Fs.IsDir(szRemoteDir) {
		return nil, errors.New("the target is not an existing folder: " + szRemoteDir)
	}
	// 폴더 안의 항목 하나하나(원본, 로컬 터미널이면 대상도)를 전송 직전에 다시 본다.
	return svc.UploadPathsGuarded(slLocal, szRemoteDir, pState.guardLocal)
}

// Download 는 세션의 파일·폴더를 이 PC 의 폴더(이미 있어야 한다)로 받는다.
func (pState *mcpState) Download(szSessionId string, slRemote []string, szLocalDir string) error {
	if errGuard := pState.guardLocal(szLocalDir); errGuard != nil {
		return errGuard
	}
	info, errStat := os.Stat(szLocalDir)
	if errStat != nil {
		return errStat
	}
	if !info.IsDir() {
		return errors.New("local_dir is not a folder: " + szLocalDir)
	}
	if pState.localSession(szSessionId) {
		for _, szRemote := range slRemote {
			if errGuard := pState.guardLocalTree(szRemote); errGuard != nil {
				return errGuard
			}
		}
	}
	svc, errSvc := pState.pService.sftpFor(szSessionId)
	if errSvc != nil {
		return errSvc
	}
	// 내려받기는 파일 하나하나의 실패(권한·취소)를 전송 목록에만 남기고 오류로 돌려주지 않는다 —
	// 받는 폴더에 새로 생기거나 바뀐 항목 수로 실제로 온 것을 센다.
	mapBefore := dirStamp(szLocalDir)
	// 받는 자리 하나하나(받는 폴더\이름과 그 아래)를 쓰기 직전에 본다 — 서버의 `.ssh` 폴더를 홈으로 받는 식을 막는다.
	if _, errDown := svc.DownloadPathsGuarded(slRemote, szLocalDir, pState.guardLocal); errDown != nil {
		return errDown
	}
	iArrived := 0
	for szName, szStamp := range dirStamp(szLocalDir) {
		if mapBefore[szName] != szStamp {
			iArrived++
		}
	}
	if iArrived < len(slRemote) {
		return fmt.Errorf("only %d of %d item(s) arrived in %s; the rest failed or were cancelled (see DariTerm's transfer list)", iArrived, len(slRemote), szLocalDir)
	}
	return nil
}

// Transfer 는 한 세션의 파일·폴더를 다른 세션의 폴더로 보낸다 (D228). 이 PC 의 임시 폴더로 받은 뒤 올리고, 끝나면 임시 폴더를 지운다.
// 두 전송 모두 파일 패널의 전송 큐를 쓴다(진행은 전송 목록에 보인다). 임시 폴더 밖을 건드리는 경로(링크·이름에 든 경로 글자)는 거절한다.
func (pState *mcpState) Transfer(szFromId string, slRemote []string, szToId string, szRemoteDir string) ([]string, error) {
	if pState.localSession(szFromId) || pState.localSession(szToId) {
		return nil, errors.New("a local terminal cannot take part in a session-to-session transfer")
	}
	svcFrom, errFrom := pState.pService.sftpFor(szFromId)
	if errFrom != nil {
		return nil, errFrom
	}
	svcTo, errTo := pState.pService.sftpFor(szToId)
	if errTo != nil {
		return nil, errTo
	}
	if !svcTo.Fs.IsDir(szRemoteDir) {
		return nil, errors.New("the target is not an existing folder: " + szRemoteDir)
	}
	szTmp, errTmp := os.MkdirTemp("", "dariterm-xfer-")
	if errTmp != nil {
		return nil, errTmp
	}
	defer os.RemoveAll(szTmp)
	slRoots := []string{strings.ToLower(filepath.Clean(szTmp))}
	if szReal, errReal := realPath(szTmp); errReal == nil {
		slRoots = append(slRoots, strings.ToLower(szReal))
	}
	szSep := string(filepath.Separator)
	// 받는 자리·올릴 원본이 모두 임시 폴더 안이어야 한다(링크를 푼 꼴까지).
	fnGuard := func(szPath string) error {
		slForms, errForms := guardForms(szPath)
		if errForms != nil {
			return errForms
		}
		for _, szForm := range slForms {
			szLow := strings.ToLower(szForm)
			bInside := false
			for _, szRoot := range slRoots {
				if szLow == szRoot || strings.HasPrefix(szLow, szRoot+szSep) {
					bInside = true
					break
				}
			}
			if !bInside {
				return errors.New("the path leaves the temporary transfer folder: " + szPath)
			}
		}
		return nil
	}
	if _, errDown := svcFrom.DownloadPathsGuarded(slRemote, szTmp, fnGuard); errDown != nil {
		return nil, errDown
	}
	slEntries, errRead := os.ReadDir(szTmp)
	if errRead != nil {
		return nil, errRead
	}
	// 내려받기는 파일 하나하나의 실패를 오류로 돌려주지 않는다 — 온 항목 수로 본다.
	if len(slEntries) < len(slRemote) {
		return nil, fmt.Errorf("only %d of %d item(s) could be read from the source session; nothing was copied (see DariTerm's transfer list)", len(slEntries), len(slRemote))
	}
	// 받다 만 조각 파일이 남아 있으면(전송 실패) 그것을 올리지 않고 끝낸다.
	bPartial := false
	_ = filepath.WalkDir(szTmp, func(_ string, entry os.DirEntry, errWalk error) error {
		if errWalk == nil && strings.Contains(entry.Name(), sftpfs.G_cszPartMark) {
			bPartial = true
			return filepath.SkipAll
		}
		return nil
	})
	if bPartial {
		return nil, errors.New("a file could not be read completely from the source session; nothing was copied (see DariTerm's transfer list)")
	}
	slLocal := make([]string, 0, len(slEntries))
	for _, entry := range slEntries {
		slLocal = append(slLocal, filepath.Join(szTmp, entry.Name()))
	}
	return svcTo.UploadPathsGuarded(slLocal, szRemoteDir, fnGuard)
}

// localSession 은 그 세션이 로컬 터미널인지다(파일 도구가 이 PC 의 파일을 다룬다).
func (pState *mcpState) localSession(szSessionId string) bool {
	pSession, errGet := pState.pService.pSessions.Get(szSessionId)
	return errGet == nil && pSession.Snapshot().M_szProtocol == "local"
}

// guardRoots 는 AI 의 파일 도구가 건드리지 못하는 폴더들이다(소문자, 링크를 푼 꼴도 함께).
func (pState *mcpState) guardRoots() ([]string, error) {
	slRoots := []string{pState.pService.szDataDir}
	szHome, errHome := os.UserHomeDir()
	if errHome != nil || szHome == "" { // 홈을 모르면 비밀 폴더를 가릴 수 없다 — 열어 두지 않고 거절한다
		return nil, errors.New("the user's home folder is unknown, so local files cannot be checked")
	}
	{
		for _, szName := range []string{".ssh", ".aws", ".gnupg", ".kube", ".docker", ".azure", ".claude", ".config/gcloud", ".config/gh",
			".config/autostart", "Library/LaunchAgents", "Library/Keychains", ".config/git", ".config/rclone", ".cursor", ".codex", ".gemini",
			".terraform.d", ".cargo/credentials.toml", ".m2/settings.xml"} {
			slRoots = append(slRoots, filepath.Join(szHome, filepath.FromSlash(szName)))
		}
	}
	for _, szEnv := range []string{"APPDATA", "ProgramData"} {
		if szBase := os.Getenv(szEnv); szBase != "" {
			slRoots = append(slRoots, filepath.Join(szBase, "Microsoft", "Windows", "Start Menu", "Programs", "Startup"))
		}
	}
	// 로그인 정보가 든 곳: 클라우드·GitHub CLI 설정, Windows 자격 증명·DPAPI 키, 브라우저 프로필.
	for szEnv, slNames := range map[string][]string{
		"APPDATA":      {"Claude", "gcloud", "GitHub CLI", "Microsoft/Credentials", "Microsoft/Protect", "Mozilla/Firefox/Profiles"},
		"LOCALAPPDATA": {"Microsoft/Credentials", "Google/Chrome/User Data", "Microsoft/Edge/User Data"},
	} {
		if szBase := os.Getenv(szEnv); szBase != "" {
			for _, szName := range slNames {
				slRoots = append(slRoots, filepath.Join(szBase, filepath.FromSlash(szName)))
			}
		}
	}
	slOut := make([]string, 0, len(slRoots)*2)
	for _, szRoot := range slRoots {
		if szRoot == "" {
			continue
		}
		slOut = append(slOut, strings.ToLower(filepath.Clean(szRoot)))
		if szReal, errReal := realPath(szRoot); errReal == nil {
			slOut = append(slOut, strings.ToLower(szReal))
		}
	}
	return slOut, nil
}

// errRealNetwork 는 realPath 가 푼 경로가 네트워크 공유·장치 경로라는 오류다.
var errRealNetwork = errors.New("the path resolves to a network share or device")

// guardForms 는 경로를 견줄 꼴들로 바꾼다: 절대 경로와, 링크를 푼 경로(아직 없는 경로면 있는 윗폴더까지 올라가 푼다).
// 네트워크 공유·장치 경로·대체 데이터 스트림 표기면 오류.
func guardForms(szPath string) ([]string, error) {
	errShare := errors.New("network share and device paths are not allowed: " + szPath)
	// Windows 는 섞은 구분자(\/host, /\host)도 공유 경로로 받는다.
	if len(szPath) >= 2 && strings.ContainsRune(`/\`, rune(szPath[0])) && strings.ContainsRune(`/\`, rune(szPath[1])) {
		return nil, errShare
	}
	szAbs, errAbs := filepath.Abs(szPath)
	if errAbs != nil {
		return nil, errAbs
	}
	szAbs = filepath.Clean(szAbs)
	if runtime.GOOS == "windows" {
		// 드라이브 글자로 시작하는 경로만 받는다(\\host\share, \\?\, \??\ 는 볼륨 이름이 드라이브 꼴이 아니다).
		if szVol := filepath.VolumeName(szAbs); len(szVol) != 2 || szVol[1] != ':' {
			return nil, errShare
		}
		// 드라이브 글자 뒤의 ':' 는 대체 데이터 스트림 표기다(`.ssh::$INDEX_ALLOCATION`, `.bashrc::$DATA`) — 이름 비교를 비껴간다.
		if strings.Contains(szAbs[2:], ":") || strings.Contains(szPath[min(2, len(szPath)):], ":") {
			return nil, errors.New("':' is not allowed in a path on this PC: " + szPath)
		}
	}
	if runtime.GOOS == "windows" {
		// Windows 는 만들 때 이름 끝의 점·빈칸을 뗀다(`.bashrc.` → `.bashrc`) — 아직 없는 보호 이름을 그렇게 만들지 못하게 한다.
		for _, szPart := range strings.FieldsFunc(szAbs[2:]+"/"+szPath, func(r rune) bool { return r == '/' || r == filepath.Separator }) {
			if szPart == "." || szPart == ".." {
				continue
			}
			if strings.HasSuffix(szPart, ".") || strings.HasSuffix(szPart, " ") {
				return nil, errors.New("a name ending with '.' or a space is not allowed in a path on this PC: " + szPath)
			}
		}
	}
	slForms := []string{szAbs}
	for szTry, szRest := szAbs, ""; ; {
		szReal, errReal := realPath(szTry) // 심볼릭 링크와 junction 을 모두 푼다(EvalSymlinks 는 Windows 의 junction 을 풀지 않는다)
		if errReal == nil {
			slForms = append(slForms, filepath.Join(szReal, szRest))
			break
		}
		if errors.Is(errReal, errRealNetwork) {
			return nil, errShare
		}
		// 가리키는 곳이 없는 링크·junction 은 풀 수 없다 — 쓰면 그것이 가리키는 곳에 만들어진다.
		if info, errStat := os.Lstat(szTry); errStat == nil && info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return nil, errors.New("a link that cannot be resolved is not allowed: " + szPath)
		}
		szUp := filepath.Dir(szTry)
		if szUp == szTry {
			break
		}
		szRest = filepath.Join(filepath.Base(szTry), szRest)
		szTry = szUp
	}
	return slForms, nil
}

// guardLocal 은 AI 의 파일 도구가 이 PC 에서 건드리면 안 되는 곳이면 오류를 준다:
// DariTerm 데이터 폴더(보관함·설정·토큰·기록), 사용자 폴더의 비밀 폴더(.ssh·.aws·.gnupg·.kube·.docker·.claude 등)와 로그인 정보 파일,
// 로그인할 때 저절로 실행되는 곳(시작 프로그램 폴더, 셸 프로필, git hook), 네트워크 공유·장치 경로·대체 데이터 스트림.
// 링크를 풀어서도 본다(받는 폴더 안의 링크·junction 으로 돌아가지 못하게). 승인 여부와 상관없이 언제나 막는다.
func (pState *mcpState) guardLocal(szPath string) error {
	slForms, errForms := guardForms(szPath)
	if errForms != nil {
		return errForms
	}
	szSep := string(filepath.Separator)
	slRoots, errRoots := pState.guardRoots()
	if errRoots != nil {
		return errRoots
	}
	for _, szForm := range slForms {
		szLow := strings.ToLower(szForm)
		for _, szRoot := range slRoots {
			if szLow == szRoot || strings.HasPrefix(szLow, szRoot+szSep) {
				return errors.New("this location is protected from AI tools: " + szPath)
			}
		}
		if strings.Contains(szLow+szSep, szSep+".git"+szSep+"hooks"+szSep) || strings.HasSuffix(szLow, szSep+".git"+szSep+"config") { // 다음 git 명령 때 실행된다
			return errors.New("this location is protected from AI tools: " + szPath)
		}
		szBase := filepath.Base(szLow)
		switch szBase { // 로그인할 때 저절로 실행되는 파일, 로그인 정보·실행 길이 든 설정 파일
		case ".bashrc", ".bash_profile", ".bash_login", ".bash_logout", ".profile", ".zshrc", ".zprofile", ".zshenv", ".zlogin", ".netrc", "_netrc",
			".git-credentials", ".gitconfig", ".npmrc", ".pypirc", ".claude.json", "microsoft.powershell_profile.ps1", "profile.ps1",
			"microsoft.vscode_profile.ps1", "microsoft.powershellise_profile.ps1", "authorized_keys", ".env", ".pgpass", ".my.cnf", ".vault-token",
			".bash_aliases", ".bash_history", ".zsh_history", ".inputrc", ".cshrc", ".tcshrc", "config.fish", "id_rsa", "id_dsa", "id_ecdsa", "id_ed25519":
			return errors.New("this file is protected from AI tools: " + szPath)
		}
		if strings.HasSuffix(szBase, ".ppk") || strings.HasSuffix(szBase, ".pem") || strings.HasSuffix(szBase, ".pfx") || strings.HasSuffix(szBase, ".p12") { // 비밀 키·인증서 묶음
			return errors.New("this file is protected from AI tools: " + szPath)
		}
	}
	return nil
}

// guardLocalTree 는 통째로 옮길 경로를 본다: guardLocal 에 더해, 그 폴더 안에 보호된 폴더가 들어 있으면(홈 폴더·데이터 폴더의 윗폴더)
// 시작하기 전에 거절한다. 안쪽의 보호된 파일(.bashrc 등)과 링크는 전송 직전의 검사(UploadPathsGuarded)가 막는다.
func (pState *mcpState) guardLocalTree(szPath string) error {
	if errGuard := pState.guardLocal(szPath); errGuard != nil {
		return errGuard
	}
	slForms, errForms := guardForms(szPath)
	if errForms != nil {
		return errForms
	}
	szSep := string(filepath.Separator)
	slRoots, errRoots := pState.guardRoots()
	if errRoots != nil {
		return errRoots
	}
	for _, szForm := range slForms {
		szLow := strings.TrimSuffix(strings.ToLower(szForm), szSep)
		for _, szRoot := range slRoots {
			if strings.HasPrefix(szRoot, szLow+szSep) {
				return errors.New("this folder holds a location protected from AI tools, so it cannot be transferred as a whole: " + szPath)
			}
		}
	}
	return nil
}

// g_ciDirStampMax 는 dirStamp 가 폴더 하나에서 세는 항목 수의 상한이다.
const g_ciDirStampMax = 20000

// dirStamp 는 폴더의 항목마다 "크기·고친 시각" 표시를 준다(내려받기 전후를 견주는 데 쓴다). 못 읽으면 빈 맵.
func dirStamp(szDir string) map[string]string {
	mapOut := map[string]string{}
	slEntries, errRead := os.ReadDir(szDir)
	if errRead != nil {
		return mapOut
	}
	for _, entry := range slEntries {
		info, errInfo := entry.Info()
		if errInfo != nil {
			continue
		}
		szStamp := fmt.Sprintf("%d/%d", info.Size(), info.ModTime().UnixNano())
		if entry.IsDir() { // 이미 있는 폴더에 합쳐 받으면 맨 위 폴더의 시각은 그대로다 — 안쪽 항목 수·크기·가장 새 시각도 넣는다
			iCount, i64Size, i64Newest := 0, int64(0), int64(0)
			_ = filepath.WalkDir(filepath.Join(szDir, entry.Name()), func(_ string, child os.DirEntry, errWalk error) error {
				if errWalk != nil {
					return nil
				}
				if iCount++; iCount > g_ciDirStampMax {
					return filepath.SkipAll
				}
				if infoChild, errChild := child.Info(); errChild == nil {
					i64Size += infoChild.Size()
					if i64At := infoChild.ModTime().UnixNano(); i64At > i64Newest {
						i64Newest = i64At
					}
				}
				return nil
			})
			szStamp += fmt.Sprintf("/%d/%d/%d", iCount, i64Size, i64Newest)
		}
		mapOut[entry.Name()] = szStamp
	}
	return mapOut
}

// OpenSession 은 화면에 그 서버의 세션 창을 열게 하고(ui.request kind `mcpOpen` {hostId} → 답 {sessionId} 또는 {error}),
// 열린 세션을 AI 에 보이고 제어가 허용된 세션으로 표시한다. 사용자 승인은 부르는 쪽(도구)이 먼저 받는다.
func (pState *mcpState) OpenSession(ctx context.Context, szHostId string) (mcpserver.Session, error) {
	if _, bFound := pState.pService.findHost(szHostId); !bFound {
		return mcpserver.Session{}, i18n.NewError("be.host.notFound")
	}
	rawAnswer, bOk := pState.pService.pRouter.Asker().AskCtx(ctx, "mcpOpen", map[string]any{"hostId": szHostId}, g_durMcpUiWait)
	if !bOk {
		return mcpserver.Session{}, errors.New("the DariTerm window did not open the session")
	}
	var answer struct {
		SessionId string `json:"sessionId"`
		Error     string `json:"error"`
	}
	if json.Unmarshal(rawAnswer, &answer) != nil || answer.SessionId == "" {
		if answer.Error != "" {
			return mcpserver.Session{}, errors.New(answer.Error)
		}
		return mcpserver.Session{}, errors.New("the DariTerm window did not open the session")
	}
	pSession, errGet := pState.pService.pSessions.Get(answer.SessionId)
	if errGet != nil {
		return mcpserver.Session{}, errGet
	}
	// 화면이 돌려준 세션이 정말 그 서버의 것일 때만 허용 표시를 한다(다른 세션에 허용이 붙지 않게).
	infoOpened := pSession.Snapshot()
	if infoOpened.M_pszHostId == nil || *infoOpened.M_pszHostId != szHostId {
		return mcpserver.Session{}, errors.New("the DariTerm window opened a different session")
	}
	if errAllow := pState.allowControl(answer.SessionId, ""); errAllow != nil { // 수준은 그 서버의 환경에 정해 둔 기본값 (D226)
		return mcpserver.Session{}, errAllow
	}
	pState.emit()
	for _, sess := range pState.Sessions() {
		if sess.M_szId == answer.SessionId {
			return sess, nil
		}
	}
	return mcpserver.Session{}, i18n.NewError("be.host.notFound")
}

// CloseSession 은 화면에 그 세션의 창을 닫게 한다(ui.request kind `mcpClose` {sessionId} → 답 true).
// 화면이 탭·칸을 정리하고 session.close 를 부른다. 화면이 답하지 않으면 오류(세션은 그대로다).
func (pState *mcpState) CloseSession(ctx context.Context, szSessionId string) error {
	if _, errGet := pState.pService.pSessions.Get(szSessionId); errGet != nil {
		return errGet
	}
	rawAnswer, bOk := pState.pService.pRouter.Asker().AskCtx(ctx, "mcpClose", map[string]any{"sessionId": szSessionId}, g_durMcpUiWait)
	var bClosed bool
	if !bOk || json.Unmarshal(rawAnswer, &bClosed) != nil || !bClosed {
		return errors.New("the DariTerm window did not close the session")
	}
	return nil
}

// g_durMcpMetricsFresh 는 모니터링 표본을 "지금 값"으로 볼 수 있는 나이다.
const g_durMcpMetricsFresh = 30 * time.Second

// Metrics 는 서버 수치다. 그 세션을 모니터 창에서 읽는 중이면 그 값과 최근 통계를, 아니면 별개 채널로 한 번 읽는다.
func (pState *mcpState) Metrics(ctx context.Context, szSessionId string) (mcpserver.Metrics, error) {
	if pMonitor := pState.pService.pMonitor; pMonitor != nil {
		// 모니터가 멈춰 묵은 표본만 있으면 쓰지 않고 새로 읽는다.
		if slSamples, _, bOk := pMonitor.pMgr.Samples(szSessionId); bOk && len(slSamples) > 0 &&
			time.Since(time.UnixMilli(slSamples[len(slSamples)-1].M_i64At)) < g_durMcpMetricsFresh {
			return liveMetrics(slSamples, time.Now()), nil
		}
	}
	pSession, errGet := pState.pService.pSessions.Get(szSessionId)
	if errGet != nil {
		return mcpserver.Metrics{}, errGet
	}
	runner, bOk := pSession.Transport().(monitor.StreamRunner)
	if !bOk {
		return mcpserver.Metrics{}, monitor.ErrNotStream
	}
	sample, errRead := monitor.ReadOnce(ctx, runner)
	if errRead != nil {
		return mcpserver.Metrics{}, errRead
	}
	metrics := mcpserver.Metrics{M_i64At: sample.M_i64At, M_f64Cpu: sample.M_f64Cpu, M_f64Mem: sample.M_f64Mem}
	metrics.M_slMounts = mountsOf(sample.M_pDisk)
	return metrics, nil
}

// liveMetrics 는 모니터링 표본(오래된 것부터)에서 가장 새 값, 가장 새 디스크 값, 최근 구간의 평균·최대를 뽑는다.
func liveMetrics(slSamples []monitor.Sample, tNow time.Time) mcpserver.Metrics {
	last := slSamples[len(slSamples)-1]
	metrics := mcpserver.Metrics{M_i64At: last.M_i64At, M_f64Cpu: last.M_f64Cpu, M_f64Mem: last.M_f64Mem, M_bLive: true,
		M_iWindowMin: g_ciMetricsWindowMin, M_f64CpuAvg: -1, M_f64CpuMax: -1, M_f64MemAvg: -1, M_f64MemMax: -1}
	i64From := tNow.Add(-g_ciMetricsWindowMin * time.Minute).UnixMilli()
	f64CpuSum, f64MemSum := 0.0, 0.0
	iCpu, iMem := 0, 0
	for iIdx := len(slSamples) - 1; iIdx >= 0; iIdx-- {
		sample := slSamples[iIdx]
		if metrics.M_slMounts == nil && sample.M_pDisk != nil {
			metrics.M_slMounts = mountsOf(sample.M_pDisk)
		}
		if sample.M_i64At < i64From {
			if metrics.M_slMounts != nil {
				break
			}
			continue
		}
		metrics.M_iSamples++
		if sample.M_f64Cpu >= 0 {
			f64CpuSum += sample.M_f64Cpu
			iCpu++
			if sample.M_f64Cpu > metrics.M_f64CpuMax {
				metrics.M_f64CpuMax = sample.M_f64Cpu
			}
		}
		if sample.M_f64Mem >= 0 {
			f64MemSum += sample.M_f64Mem
			iMem++
			if sample.M_f64Mem > metrics.M_f64MemMax {
				metrics.M_f64MemMax = sample.M_f64Mem
			}
		}
	}
	if iCpu > 0 {
		metrics.M_f64CpuAvg = f64CpuSum / float64(iCpu)
	}
	if iMem > 0 {
		metrics.M_f64MemAvg = f64MemSum / float64(iMem)
	}
	return metrics
}

func mountsOf(pDisk *monitor.DiskUse) []mcpserver.Mount {
	if pDisk == nil {
		return nil
	}
	slOut := make([]mcpserver.Mount, 0, len(pDisk.M_slMounts))
	for _, mount := range pDisk.M_slMounts {
		slOut = append(slOut, mcpserver.Mount{M_szMount: mount.M_szMount, M_f64Pct: mount.M_f64Pct, M_i64SizeKb: mount.M_i64SizeKb, M_i64FreeKb: mount.M_i64FreeKb})
	}
	return slOut
}

// AuditAction 은 AI 가 한 일(무슨 명령·파일인지)을 mcp-access.log 에 남긴다. 서버 출력은 적지 않는다.
func (pState *mcpState) AuditAction(szTool string, szSession string, szDetail string) {
	szDetail = strings.Join(strings.Fields(szDetail), " ")
	if slRunes := []rune(szDetail); len(slRunes) > g_ciMcpAuditDetailMax {
		szDetail = string(slRunes[:g_ciMcpAuditDetailMax]) + "…"
	}
	pState.writeAudit(szTool, szSession, szDetail)
}

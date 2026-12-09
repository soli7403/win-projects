package app

import (
	"dariterm/internal/i18n"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/pkg/sftp"

	"dariterm/internal/session"
	"dariterm/internal/sshconn"
	"dariterm/internal/vault"
)

// g_ciSshDefaultPort 는 SSH 기본 포트다.
const g_ciSshDefaultPort = 22

// sshSession 은 SSH 셸과 그 연결·포워딩을 함께 닫는 전송이다.
type sshSession struct {
	*sshconn.Shell
	conn     *sshconn.Conn
	closers  []io.Closer
	forwards []sshconn.ForwardResult
	password string // 로그인에 쓴 비밀번호 (로그인 스크립트의 {{password}} 용, 세션 사본과 같은 수명)
}

// LoginSecret 은 이 서버에 로그인할 때 쓴 비밀번호다 (session.SecretProvider). 키·에이전트로 로그인했으면 빈 글자다.
func (pSess *sshSession) LoginSecret() string {
	return pSess.password
}

// BackgroundOutput 은 터미널 채널과 별개의 exec 채널로 명령을 실행해 표준 출력을 돌려준다 (session.BackgroundRunner).
// 서버 OS 백그라운드 읽기에 쓴다(D180) — 메인 창에는 아무것도 입력하지 않는다.
func (pSess *sshSession) BackgroundOutput(szCommand string, durTimeout time.Duration) (string, error) {
	bOut, errRun := pSess.conn.OutputTimeout(szCommand, durTimeout)
	return string(bOut), errRun
}

// StartStream 은 터미널 채널과 별개의 exec 채널로 끝나지 않는 명령을 시작한다 (monitor.StreamRunner, D183).
// 서버 모니터링에 쓴다 — 메인 창에는 아무것도 입력하지 않는다.
func (pSess *sshSession) StartStream(szCommand string) (io.Reader, func(), error) {
	return pSess.conn.StartStream(szCommand)
}

// Forwards 는 이 연결에 설정한 포트 포워딩과 그 결과, 지금 이어져 있는 연결 수다 (session.ForwardReporter).
func (pSess *sshSession) Forwards() []session.ForwardInfo {
	return forwardInfos(pSess.forwards)
}

// Close 는 셸, 포워딩 소켓, 연결을 모두 닫는다.
func (pSess *sshSession) Close() error {
	errShell := pSess.Shell.Close()
	for _, closer := range pSess.closers {
		_ = closer.Close()
	}
	_ = pSess.conn.Close()
	return errShell
}

// sshDialer 는 SSH 접속 함수다 (protocols.md §2). 접속 뒤 keepalive·포워딩·저장 처리를 한다.
// 세션마다 하나씩 만들며, 그 세션이 접속에 쓴 계정 사본(sessionCreds)을 들고 있다.
// 돌려주는 두 번째 함수는 세션을 닫을 때 불러 사본을 지운다.
//
// 앱 잠금(볼트 잠김) 동안의 규칙 (protocols.md §2.2):
//   - 볼트 대신 사본으로 채워 접속한다(질문 없이 재접속).
//   - 어떤 질문 창(비밀번호·호스트 키·키 암호·사용자 이름·키보드-인터랙티브)도 띄우지 않는다.
//     사본이 없거나 사본으로 안 되면 session.ErrWaitUnlock 을 돌려 잠금 해제를 기다린다.
func (pService *Service) sshDialer(record hostRecord) (session.Dialer, func()) {
	creds := newSessionCreds()
	dial := func(notify func(string)) (session.Transport, error) {
		bNeedUnlock := false
		tgt, errBuild := pService.buildSSHTarget(record, 0, creds, &bNeedUnlock)
		if errBuild != nil {
			return nil, errBuild
		}
		if bNeedUnlock {
			return nil, session.ErrWaitUnlock
		}
		allowSave := record.M_szId != ""
		prompt := &askPrompter{pService: pService, allowSave: allowSave}
		store := &knownHostStore{pService: pService}
		conn, errConnect := sshconn.Connect(tgt, store, prompt, notify)
		if errConnect != nil {
			if prompt.blocked.Load() {
				// 잠긴 동안 질문이 필요했다: 실패로 세지 않고 잠금 해제를 기다린다.
				return nil, errors.Join(session.ErrWaitUnlock, errConnect)
			}
			return nil, errConnect
		}
		creds.remember(tgt)
		// 물은 비밀번호 저장·접속 시각은 셸을 열기 전에 한다: 그 안내가 서버의 첫 출력(로그인 안내 등)과 섞이지 않게 (D173).
		if allowSave {
			pService.afterSshLogin(record, conn, notify)
		}
		// 키가 거부돼 비밀번호로 들어왔으면 서버에서 원인을 찾아 해결 방법과 함께 알린다(D216). 셸보다 먼저 — 서버 출력과 섞이지 않게.
		if szDiag := conn.DiagnoseRejectedKeys(); szDiag != "" {
			notify(szDiag)
		}
		shell, errShell := sshconn.OpenShellWith(conn, record.M_szTermType, 120, 32,
			sshconn.ShellOptions{AgentForward: record.M_bAgentForward, Notice: notify})
		if errShell != nil {
			_ = conn.Close()
			return nil, errShell
		}
		sess := &sshSession{Shell: shell, conn: conn, password: tgt.Password}
		// 포워딩 설정은 접속할 때마다 다시 읽는다: 서버 수정에서 저장한 뒤 열린 창을 [재연결]해도 적용된다 (D237).
		slFwdRecords := record.M_slForwards
		if record.M_szId != "" {
			if fresh, bFound := pService.findHost(record.M_szId); bFound {
				slFwdRecords = fresh.M_slForwards
			}
		}
		iMcpPort, bMcpOn := pService.mcpTarget()
		sess.closers, sess.forwards = conn.StartForwards(forwardsOf(slFwdRecords, iMcpPort, pService.dialMcp))
		// 결과는 들여 쓴 여러 줄로 한 번에 알린다 (protocols.md §2.5, D136).
		if szBlock := session.MsgForwards(sess.Forwards()); szBlock != "" {
			notify(szBlock)
		}
		// AI 연결용 포워딩을 걸었는데 이 PC 의 AI 연결이 듣고 있지 않으면 알린다 — 서버의 AI 도구가 "연결 거부"만 보게 된다 (D237).
		// 그 포워딩이 실패했으면(서버의 그 포트를 남이 쓰고 있다) 따로 알린다 — 서버의 AI 도구가 그쪽으로 토큰을 보낼 수 있다.
		switch bHas, bFailed := mcpForwardState(slFwdRecords, sess.forwards); {
		case bFailed:
			notify(session.MsgMcpForwardFailed())
		case bHas && !bMcpOn:
			notify(session.MsgMcpForwardOff())
		}
		conn.StartKeepalive(record.M_iKeepaliveSec, func() { _ = sess.Close() })
		return sess, nil
	}
	return dial, creds.clear
}

// vaultLocked 는 볼트가 만들어져 있고 잠겨 있는지 본다. 볼트를 만들지 않았으면 false (기다려도 열 볼트가 없다).
func (pService *Service) vaultLocked() bool {
	status := pService.pVault.Status()
	return status.M_bInitialized && !status.M_bUnlocked
}

// buildSSHTarget 는 저장 서버 기록으로 접속 대상을 만든다. 계정은 볼트에서 읽고, 비어 있는 필드는 세션 사본으로 채운다.
// 저장된 계정이 있는데 볼트가 잠겨 있고 사본도 없으면 *pbNeedUnlock 을 true 로 둔다 (접속하지 않고 잠금 해제를 기다린다).
func (pService *Service) buildSSHTarget(record hostRecord, depth int, creds *sessionCreds, pbNeedUnlock *bool) (*sshconn.Target, error) {
	if depth > 5 {
		return nil, i18n.NewError("be.ssh.jumpTooDeep")
	}
	port := record.M_iPort
	if port == 0 {
		port = g_ciSshDefaultPort
	}
	tgt := &sshconn.Target{
		Title:        record.M_szAlias,
		Host:         record.M_szHost,
		Port:         port,
		Username:     record.M_szUsername,
		AuthType:     record.M_szAuthType,
		AllowSave:    record.M_szId != "",
		KeepaliveSec: record.M_iKeepaliveSec,
		TermType:     record.M_szTermType,
		Depth:        depth,
	}
	if tgt.AuthType == "" {
		tgt.AuthType = "ask"
	}
	pService.fillCredential(tgt, record.M_szCredentialId, creds, pbNeedUnlock)
	tgt.Proxy = pService.buildProxy(record.M_pProxy, tgt, creds, pbNeedUnlock)
	switch {
	case record.M_szJumpHostId == "direct" && record.M_pJumpDirect != nil:
		jd := record.M_pJumpDirect
		jumpPort := jd.M_iPort
		if jumpPort == 0 {
			jumpPort = g_ciSshDefaultPort
		}
		jump := &sshconn.Target{
			Title:     i18n.T("be.jump.title", "alias", record.M_szAlias),
			Host:      jd.M_szHost,
			Port:      jumpPort,
			Username:  jd.M_szUsername,
			AuthType:  jd.M_szAuthType,
			AllowSave: false,
			Depth:     depth + 1,
		}
		if jump.AuthType == "" {
			jump.AuthType = "ask"
		}
		pService.fillCredential(jump, jd.M_szCredentialId, creds, pbNeedUnlock)
		tgt.Jump = jump
	case record.M_szJumpHostId != "":
		jumpRecord, bFound := pService.findHost(record.M_szJumpHostId)
		if !bFound {
			return nil, i18n.NewError("be.jump.notFound")
		}
		jump, errJump := pService.buildSSHTarget(jumpRecord, depth+1, creds, pbNeedUnlock)
		if errJump != nil {
			return nil, errJump
		}
		jump.AllowSave = false
		tgt.Jump = jump
	}
	return tgt, nil
}

// credResult 는 볼트에서 계정을 읽은 결과다.
type credResult int

const (
	credNone   credResult = iota // 연결된 계정이 없거나, 항목이 없거나, 볼트를 만들지 않았다
	credRead                     // 읽어서 채웠다
	credLocked                   // 계정이 연결되어 있지만 볼트가 잠겨 읽을 수 없다
)

// applyCredential 은 볼트 항목의 비밀을 대상에 채우고 결과를 돌려준다. "잠김"과 "없음"을 구분한다.
func (pService *Service) applyCredential(tgt *sshconn.Target, szCredentialId string) credResult {
	if szCredentialId == "" {
		return credNone
	}
	body, errGet := pService.pVault.Get(szCredentialId)
	if errors.Is(errGet, vault.ErrLocked) {
		if pService.vaultLocked() {
			return credLocked
		}
		return credNone // 볼트를 만들지 않음 (Get 은 키가 없으면 먼저 ErrLocked 를 돌려준다)
	}
	if errGet != nil || body == nil {
		return credNone
	}
	if tgt.Username == "" {
		tgt.Username = body.M_szUsername
	}
	tgt.Password = body.M_szPassword
	tgt.PrivateKey = []byte(body.M_szPrivateKey)
	tgt.Passphrase = body.M_szPassphrase
	return credRead
}

// fillCredential 은 볼트 값을 먼저 채우고, 비어 있는 필드는 세션 사본으로 채운다.
// 볼트가 잠겨 저장된 계정을 읽지 못했는데 사본도 없으면 *pbNeedUnlock 을 true 로 둔다.
func (pService *Service) fillCredential(tgt *sshconn.Target, szCredentialId string, creds *sessionCreds, pbNeedUnlock *bool) {
	result := pService.applyCredential(tgt, szCredentialId)
	bHadCopy := creds != nil && creds.fill(tgt)
	if result == credLocked && !bHadCopy && pbNeedUnlock != nil {
		*pbNeedUnlock = true
	}
}

// g_mProxyDefaultPort 는 프록시 종류별 기본 포트다 (포트를 0 으로 저장했을 때).
var g_mProxyDefaultPort = map[string]int{sshconn.G_cszProxyHttp: 8080, sshconn.G_cszProxySocks5: 1080}

// buildProxy 는 서버의 프록시 설정을 연결 쪽 형식으로 바꾼다. 설정이 없거나 종류·주소가 비면 nil 이다.
// 비밀번호는 볼트의 연결된 계정에서 읽고, 볼트가 잠겨 있으면 세션 사본으로 채운다.
// 사본도 없으면 *pbNeedUnlock 을 true 로 둔다 (protocols.md §2.7, D110).
func (pService *Service) buildProxy(pRecord *proxyRecord, tgt *sshconn.Target, creds *sessionCreds, pbNeedUnlock *bool) *sshconn.Proxy {
	if pRecord != nil && pRecord.M_szType == sshconn.G_cszProxyCommand {
		// 프록시 명령(D152): 주소·계정 없이 명령 줄만 쓴다. 비어 있으면 바로 연결한다.
		if strings.TrimSpace(pRecord.M_szCommand) == "" {
			return nil
		}
		return &sshconn.Proxy{Type: sshconn.G_cszProxyCommand, Command: pRecord.M_szCommand}
	}
	if pRecord == nil || pRecord.M_szHost == "" {
		return nil
	}
	iDefault, bKnown := g_mProxyDefaultPort[pRecord.M_szType]
	if !bKnown {
		return nil
	}
	pProxy := &sshconn.Proxy{Type: pRecord.M_szType, Host: pRecord.M_szHost, Port: pRecord.M_iPort, Username: pRecord.M_szUsername}
	if pProxy.Port == 0 {
		pProxy.Port = iDefault
	}
	if pRecord.M_szCredentialId == "" {
		return pProxy
	}
	body, errGet := pService.pVault.Get(pRecord.M_szCredentialId)
	switch {
	case errGet == nil && body != nil:
		pProxy.Password = body.M_szPassword
		if pProxy.Username == "" {
			pProxy.Username = body.M_szUsername
		}
	case errors.Is(errGet, vault.ErrLocked) && pService.vaultLocked():
		szPassword, bHadCopy := "", false
		if creds != nil {
			szPassword, bHadCopy = creds.proxyPassword(tgt)
		}
		if bHadCopy {
			pProxy.Password = szPassword
		} else if pbNeedUnlock != nil {
			*pbNeedUnlock = true
		}
	}
	return pProxy
}

// forwardInfos 는 포워딩 설정 결과를 세션 정보에 싣는 모양으로 바꾼다.
func forwardInfos(slResults []sshconn.ForwardResult) []session.ForwardInfo {
	slInfos := make([]session.ForwardInfo, 0, len(slResults))
	for _, result := range slResults {
		info := session.ForwardInfo{M_szType: result.Type, M_szBind: result.Bind, M_szDest: result.Dest, M_iConns: result.Active()}
		info.M_i64Up, info.M_i64Down = result.Traffic()
		if result.Err != nil {
			info.M_szError = result.Err.Error()
		}
		slInfos = append(slInfos, info)
	}
	return slInfos
}

// mcpTarget 은 이 PC 의 AI 연결(MCP)이 쓰는 포트와, 지금 듣고 있는지를 돌려준다.
func (pService *Service) mcpTarget() (int, bool) {
	pState := pService.pMcp
	if pState == nil {
		return G_ciMcpPortDefault, false
	}
	pState.mtxData.Lock()
	defer pState.mtxData.Unlock()
	return pState.cfg.M_iPort, pState.pRun != nil
}

// dialMcp 는 AI 연결용 포워딩으로 들어온 연결을 이 PC 의 AI 연결에 잇는다 (D237).
// 대상은 들어오는 연결마다 정한다: 지금 듣고 있는 AI 연결의 포트로만 잇고, 듣고 있지 않으면 잇지 않는다.
// 설정된 포트로 무조건 이으면, AI 연결이 꺼져 있거나 포트를 못 열었을 때 그 포트를 쓰는 이 PC 의 다른 프로그램이 서버 사용자에게 열린다.
func (pService *Service) dialMcp() (net.Conn, error) {
	pState := pService.pMcp
	if pState == nil {
		return nil, errMcpNotListening
	}
	// 잠근 채로 잇는다: AI 연결을 끄거나 포트를 바꾸는 쪽도 이 잠금 안에서 pRun 을 비운 뒤에 닫으므로,
	// 포트를 확인한 뒤 잇기 전에 그 포트의 주인이 바뀌는 틈이 없다. 이 PC 안의 접속이라 곧바로 끝난다.
	pState.mtxData.Lock()
	defer pState.mtxData.Unlock()
	if pState.pRun == nil || pState.pRun.Stopped() {
		return nil, errMcpNotListening
	}
	szAddr := net.JoinHostPort("127.0.0.1", strconv.Itoa(pState.pRun.Port()))
	return net.DialTimeout("tcp", szAddr, g_cdurMcpDialTimeout)
}

// g_cdurMcpDialTimeout 은 이 PC 의 AI 연결에 잇는 시한이다.
const g_cdurMcpDialTimeout = 2 * time.Second

var errMcpNotListening = errors.New("mcp: not listening")

// mcpForwardState 는 AI 연결용 포워딩이 있는지와, 그것이 실패했는지를 돌려준다. slResults 는 slRecords 와 같은 순서다.
func mcpForwardState(slRecords []forwardRecord, slResults []sshconn.ForwardResult) (bHas bool, bFailed bool) {
	for i, fw := range slRecords {
		if !fw.M_bMcp {
			continue
		}
		bHas = true
		if i < len(slResults) && slResults[i].Err != nil {
			bFailed = true
		}
	}
	return bHas, bFailed
}

// forwardsOf 는 서버의 포워딩 설정을 연결 쪽 형식으로 바꾼다.
// AI 연결용 항목(mcp)은 종류 R, 서버 쪽은 127.0.0.1, 대상은 이 PC 의 AI 연결(fnMcpDial, 표시용 포트 iMcpPort)이다.
// 서버 쪽 포트를 비워 두었거나 범위 밖이면 AI 연결 포트와 같게 한다 (D237).
func forwardsOf(slRecords []forwardRecord, iMcpPort int, fnMcpDial func() (net.Conn, error)) []sshconn.Forward {
	out := make([]sshconn.Forward, 0, len(slRecords))
	for _, fw := range slRecords {
		if fw.M_bMcp {
			iBind := fw.M_iBindPort
			if iBind <= 0 || iBind > 65535 {
				iBind = iMcpPort
			}
			out = append(out, sshconn.Forward{Type: "R", BindHost: "127.0.0.1", BindPort: iBind, DestHost: "127.0.0.1", DestPort: iMcpPort, Dial: fnMcpDial})
			continue
		}
		out = append(out, sshconn.Forward{
			Type:     fw.M_szType,
			BindHost: fw.M_szBindHost,
			BindPort: fw.M_iBindPort,
			DestHost: fw.M_szDestHost,
			DestPort: fw.M_iDestPort,
		})
	}
	return out
}

// afterSshLogin 은 인증 성공 뒤 처리다: 입력한 비밀번호 저장, 서버 접속 시각 갱신 (protocols.md §2.2, session.md §5).
func (pService *Service) afterSshLogin(record hostRecord, conn *sshconn.Conn, notify func(string)) {
	if conn.Asked.Asked && conn.Asked.Save && pService.pVault.Status().M_bUnlocked {
		if szNotice := pService.saveAskedPassword(record, conn.Username, conn.Asked.Password); szNotice != "" {
			notify(szNotice)
		}
	}
	pService.patchHost(record.M_szId, map[string]any{"lastUsedAt": time.Now().UnixMilli()})
}

// saveAskedPassword 는 접속 때 물어 입력한 비밀번호를 "저장"으로 골랐을 때 보관함에 넣고, 터미널에 보일 안내를 돌려준다 (D172).
// 서버에 연결된 계정을 함부로 덮어쓰지 않는다 — 전에는 그 계정의 id 로 kind=password·이름=별칭을 저장해,
// 키 계정이나 여러 서버가 함께 쓰는 공통 계정이 이 서버의 비밀번호 계정으로 바뀌었다.
//   - 연결된 계정이 키 계정: 저장하지 않는다(키·서버 설정 그대로). 공개 키 등록을 안내한다.
//   - 연결된 계정이 다른 서버도 쓰는 비밀번호 계정: 그 계정은 그대로 두고, 이 서버 전용 계정을 새로 만들어 연결한다.
//   - 연결된 계정이 이 서버만 쓰는 비밀번호 계정: 그 계정을 갱신한다(전과 같음).
//   - 연결된 계정이 없거나 보관함에 없음: 새 계정을 만들어 연결한다.
func (pService *Service) saveAskedPassword(record hostRecord, szUsername string, szPassword string) string {
	var pCurrent *vault.CredMeta
	if record.M_szCredentialId != "" {
		for _, meta := range pService.pVault.List() {
			if meta.M_szId == record.M_szCredentialId {
				metaCopy := meta
				pCurrent = &metaCopy
				break
			}
		}
	}
	if pCurrent != nil && pCurrent.M_szKind == "key" {
		return i18n.T("be.ssh.pwNotSavedKey", "name", pCurrent.M_szName)
	}
	szReuseId := ""
	bShared := false
	if pCurrent != nil {
		bShared = pService.credUsedByOthers(pCurrent.M_szId, record.M_szId)
		if !bShared {
			szReuseId = pCurrent.M_szId
		}
	}
	szName := record.M_szAlias
	if szReuseId == "" && pService.credNameTaken(szName) {
		szName = i18n.T("be.ssh.pwOwnName", "alias", record.M_szAlias)
	}
	meta, errSave := pService.pVault.Save(vault.SaveInput{
		M_szId:        szReuseId,
		M_szName:      szName,
		M_szKind:      "password",
		M_pszUsername: strPtrApp(szUsername),
		M_pszPassword: strPtrApp(szPassword),
	})
	if errSave != nil {
		return ""
	}
	fields := map[string]any{"credentialId": meta.M_szId}
	if record.M_szUsername == "" {
		fields["username"] = szUsername
	}
	if record.M_szAuthType == "ask" || record.M_szAuthType == "" || record.M_szAuthType == "key" {
		fields["authType"] = "password"
	}
	pService.patchHost(record.M_szId, fields)
	if bShared {
		return i18n.T("be.ssh.pwSavedOwn", "name", pCurrent.M_szName)
	}
	return i18n.T("be.ssh.pwSaved")
}

// credUsedByOthers 는 szHostId 가 아닌 다른 서버가 이 계정을 쓰는지 본다(서버 계정·경유 서버 계정·프록시 계정).
func (pService *Service) credUsedByOthers(szCredId string, szHostId string) bool {
	slHosts, errHosts := loadMapArray(pService, "hosts")
	if errHosts != nil {
		return true // 모르면 공유로 보고 덮어쓰지 않는다
	}
	for _, mapHost := range slHosts {
		if mapHost["id"] == szHostId {
			continue
		}
		if mapHost["credentialId"] == szCredId {
			return true
		}
		for _, szSub := range []string{"jumpDirect", "proxy"} {
			if mapSub, bOk := mapHost[szSub].(map[string]any); bOk && mapSub["credentialId"] == szCredId {
				return true
			}
		}
	}
	return false
}

// credNameTaken 은 같은 이름의 계정이 이미 있는지 본다(새 계정 이름이 공통 계정과 겹치지 않게).
func (pService *Service) credNameTaken(szName string) bool {
	for _, meta := range pService.pVault.List() {
		if meta.M_szName == szName {
			return true
		}
	}
	return false
}

func strPtrApp(szValue string) *string {
	return &szValue
}

// patchHost 는 저장 데이터의 서버 항목 필드를 바꾸고 store.changed 를 보낸다.
func (pService *Service) patchHost(szHostId string, mapFields map[string]any) {
	rawHosts, bOk := pService.pStore.Get("hosts")
	if !bOk {
		return
	}
	var slHosts []map[string]any
	if errUnmarshal := json.Unmarshal(rawHosts, &slHosts); errUnmarshal != nil {
		return
	}
	for _, mapHost := range slHosts {
		if mapHost["id"] == szHostId {
			for szKey, anyValue := range mapFields {
				mapHost[szKey] = anyValue
			}
		}
	}
	if errPatch := pService.pStore.Patch(map[string]any{"hosts": slHosts}); errPatch != nil {
		return
	}
	pService.pRouter.Emit("store.changed")
}

// knownHostStore 는 store 의 knownHosts 를 sshconn.HostKeyStore 로 보인다.
type knownHostStore struct {
	pService *Service
}

type knownHostRecord struct {
	M_szHostPort    string `json:"hostPort"`
	M_szKeyType     string `json:"keyType"`
	M_szFingerprint string `json:"fingerprint"`
	M_i64AddedAt    int64  `json:"addedAt"`
}

// Lookup 은 host:port 의 저장된 지문을 찾는다.
func (pStore *knownHostStore) Lookup(szHostPort string) (string, bool) {
	raw, bOk := pStore.pService.pStore.Get("knownHosts")
	if !bOk {
		return "", false
	}
	var slKnown []knownHostRecord
	if errUnmarshal := json.Unmarshal(raw, &slKnown); errUnmarshal != nil {
		return "", false
	}
	for _, record := range slKnown {
		if record.M_szHostPort == szHostPort {
			return record.M_szFingerprint, true
		}
	}
	return "", false
}

// Save 는 신뢰한 키를 추가하거나 갱신하고 store.changed 를 보낸다.
func (pStore *knownHostStore) Save(szHostPort string, szKeyType string, szFingerprint string) {
	raw, _ := pStore.pService.pStore.Get("knownHosts")
	var slKnown []knownHostRecord
	_ = json.Unmarshal(raw, &slKnown)
	next := make([]knownHostRecord, 0, len(slKnown)+1)
	for _, record := range slKnown {
		if record.M_szHostPort != szHostPort {
			next = append(next, record)
		}
	}
	next = append(next, knownHostRecord{M_szHostPort: szHostPort, M_szKeyType: szKeyType, M_szFingerprint: szFingerprint, M_i64AddedAt: time.Now().UnixMilli()})
	if errPatch := pStore.pService.pStore.Patch(map[string]any{"knownHosts": next}); errPatch == nil {
		pStore.pService.pRouter.Emit("store.changed")
	}
}

// askPrompter 는 sshconn.Prompter 를 ui.request 질문으로 구현한다 (spec/ipc.md §3).
// 볼트가 잠겨 있으면 창을 띄우지 않고 취소로 답하며 blocked 를 켠다 → 다이얼러가 잠금 해제 대기로 바꾼다.
// 잠금 화면 뒤의 창에 자동으로 답하지 않기 위해서다 (protocols.md §2.2).
type askPrompter struct {
	pService  *Service
	allowSave bool
	blocked   atomic.Bool
}

func (pPrompt *askPrompter) ask(szKind string, mapFields map[string]any) (json.RawMessage, bool) {
	if pPrompt.pService.vaultLocked() {
		pPrompt.blocked.Store(true)
		return nil, false
	}
	return pPrompt.pService.pRouter.Asker().Ask(szKind, mapFields)
}

// HostKey 는 호스트 키 확인 질문이다.
func (pPrompt *askPrompter) HostKey(szTitle string, szHostPort string, szKeyType string, szFingerprint string, bChanged bool, szOld string) bool {
	mapFields := map[string]any{
		"sessionTitle": szTitle,
		"hostPort":     szHostPort,
		"keyType":      szKeyType,
		"fingerprint":  szFingerprint,
		"changed":      bChanged,
	}
	if bChanged {
		mapFields["oldFingerprint"] = szOld
	}
	raw, bOk := pPrompt.ask("hostkey", mapFields)
	if !bOk {
		return false
	}
	var bTrust bool
	return json.Unmarshal(raw, &bTrust) == nil && bTrust
}

// Password 는 비밀번호 요청이다. 응답은 {password, save}.
func (pPrompt *askPrompter) Password(szTitle string, szPrompt string, szUsername string, bFailed bool, szReason string) (string, bool, bool) {
	mapFields := map[string]any{
		"sessionTitle": szTitle,
		"prompt":       szPrompt,
		"username":     szUsername,
		"allowSave":    pPrompt.allowSave,
	}
	if bFailed {
		mapFields["failed"] = true
	}
	if szReason != "" {
		mapFields["reason"] = szReason // SSH 키 로그인이 안 돼 비밀번호로 넘어온 까닭 — 창에 안내로 보인다 (D177)
	}
	raw, bOk := pPrompt.ask("password", mapFields)
	if !bOk {
		return "", false, false
	}
	var answer struct {
		Password string `json:"password"`
		Save     bool   `json:"save"`
	}
	if json.Unmarshal(raw, &answer) != nil {
		return "", false, false
	}
	return answer.Password, answer.Save, true
}

// Passphrase 는 개인 키 암호 요청이다.
func (pPrompt *askPrompter) Passphrase(szTitle string) (string, bool) {
	raw, bOk := pPrompt.ask("passphrase", map[string]any{"sessionTitle": szTitle})
	if !bOk {
		return "", false
	}
	var szOut string
	return szOut, json.Unmarshal(raw, &szOut) == nil
}

// Username 은 사용자 이름 요청이다.
func (pPrompt *askPrompter) Username(szTitle string) (string, bool) {
	raw, bOk := pPrompt.ask("username", map[string]any{"sessionTitle": szTitle})
	if !bOk {
		return "", false
	}
	var szOut string
	return szOut, json.Unmarshal(raw, &szOut) == nil
}

// Keyboard 는 키보드-인터랙티브 추가 인증 요청이다.
func (pPrompt *askPrompter) Keyboard(szTitle string, szName string, szInstructions string, slPrompts []sshconn.KeyboardPrompt) ([]string, bool) {
	raw, bOk := pPrompt.ask("keyboard", map[string]any{
		"sessionTitle": szTitle,
		"name":         szName,
		"instructions": szInstructions,
		"prompts":      slPrompts,
	})
	if !bOk {
		return nil, false
	}
	var slAnswers []string
	if json.Unmarshal(raw, &slAnswers) != nil {
		return nil, false
	}
	return slAnswers, true
}

// SftpClient 는 이 SSH 세션의 sftp 클라이언트다 (SFTP 기능이 쓴다).
func (pSess *sshSession) SftpClient() (*sftp.Client, error) {
	return pSess.conn.SftpClient()
}

// ShellCwd 는 이 창의 셸이 지금 있는 서버 폴더다 (터미널과 별개의 exec 채널로 읽는다, 알 수 없으면 false — file-panel.md §2.6, D217).
func (pSess *sshSession) ShellCwd() (string, bool) {
	return pSess.conn.ShellCwd()
}

// ShellState 는 이 창의 셸의 현재 폴더와 앞쪽 상태(프롬프트인지, 다른 프로그램이 도는지)다 (AI 연결, D220).
func (pSess *sshSession) ShellState() sshconn.ShellState {
	return pSess.conn.ShellState()
}

// ExecOutput 은 이 SSH 연결에서 명령 하나를 실행한 출력이다 (이어 보낸 파일의 checksum 계산, D176).
func (pSess *sshSession) ExecOutput(szCommand string) ([]byte, error) {
	return pSess.conn.Output(szCommand)
}

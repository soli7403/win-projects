package app

import (
	"dariterm/internal/i18n"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"dariterm/internal/dialog"
	"dariterm/internal/mergedlog"
	"dariterm/internal/session"
	"dariterm/internal/transport"
)

// hostRecord 는 store 의 서버 항목 중 세션 열기에 쓰는 필드다 (data/store.md §3).
type hostRecord struct {
	M_szId             string            `json:"id"`
	M_szAlias          string            `json:"alias"`
	M_szProtocol       string            `json:"protocol"`
	M_szHost           string            `json:"host"`
	M_iPort            int               `json:"port"`
	M_szUsername       string            `json:"username"`
	M_szGroupId        string            `json:"groupId"`
	M_szColor          string            `json:"color"`
	M_szEnv            string            `json:"env"`
	M_bKeepSession     bool              `json:"keepSession"`
	M_szTmuxName       string            `json:"tmuxName"`
	M_szStartupCommand string            `json:"startupCommand"`
	M_pOs              *hostOsRecord     `json:"os"` // 읽은 서버 OS (D178). SSH 는 접속 때 백그라운드로 다시 읽어 바뀌면 갱신한다(D180)
	M_szEncoding       string            `json:"encoding"`
	M_szLocalCwd       string            `json:"-"`
	M_pSerial          *serialRecord     `json:"serial"`
	M_pLocal           *localRecord      `json:"local"`
	M_szLocalShell     string            `json:"-"`
	M_szTermType       string            `json:"termType"`
	M_szCredentialId   string            `json:"credentialId"`
	M_szJumpHostId     string            `json:"jumpHostId"`
	M_pJumpDirect      *jumpDirectRecord `json:"jumpDirect"`
	M_szAuthType       string            `json:"authType"`
	M_iKeepaliveSec    int               `json:"keepaliveSec"`
	M_slForwards       []forwardRecord   `json:"forwards"`
	M_pProxy           *proxyRecord      `json:"proxy"`
	M_bAgentForward    bool              `json:"agentForward"` // SSH 에이전트 전달 (D111)
	M_slLoginScript    []loginStepRecord `json:"loginScript"`  // 로그인 스크립트 (D139)
}

// loginStepRecord 는 로그인 스크립트의 한 단계다 (data/store.md §3 loginScript).
type loginStepRecord struct {
	M_szExpect   string `json:"expect"`
	M_szSend     string `json:"send"`
	M_szSecretId string `json:"secretId"` // 있으면 send 대신 이 보관함 항목의 비밀번호를 보낸다 (D148)
}

// loginScriptOf 는 서버의 로그인 스크립트를 세션 쪽 형식으로 바꾼다. 로컬 터미널에는 쓰지 않는다.
func loginScriptOf(record hostRecord) []session.LoginStep {
	if record.M_szProtocol == "local" {
		return nil
	}
	slSteps := make([]session.LoginStep, 0, len(record.M_slLoginScript))
	for _, step := range record.M_slLoginScript {
		slSteps = append(slSteps, session.LoginStep{Expect: step.M_szExpect, Send: step.M_szSend, SecretId: step.M_szSecretId})
	}
	return session.TrimLoginSteps(slSteps)
}

// proxyRecord 는 서버의 프록시 경유 설정이다 (data/store.md §3 proxy, D110).
type proxyRecord struct {
	M_szType         string `json:"type"`    // http | socks5 | command (그 밖·빈 값은 사용 안 함)
	M_szCommand      string `json:"command"` // type 이 command 일 때 실행할 명령 줄 (D152)
	M_szHost         string `json:"host"`
	M_iPort          int    `json:"port"`
	M_szUsername     string `json:"username"`
	M_szCredentialId string `json:"credentialId"`
}

// jumpDirectRecord 는 직접 입력한 점프 호스트 정보다 (data/store.md §3 jumpDirect).
type jumpDirectRecord struct {
	M_szHost         string `json:"host"`
	M_iPort          int    `json:"port"`
	M_szUsername     string `json:"username"`
	M_szAuthType     string `json:"authType"`
	M_szCredentialId string `json:"credentialId"`
}

// forwardRecord 는 포트 포워딩 설정 하나다 (data/store.md §3 forwards).
type forwardRecord struct {
	M_szType     string `json:"type"`
	M_szBindHost string `json:"bindHost"`
	M_iBindPort  int    `json:"bindPort"`
	M_szDestHost string `json:"destHost"`
	M_iDestPort  int    `json:"destPort"`
	// M_bMcp 는 "서버의 AI 도구가 이 PC 의 AI 연결(MCP)에 접속"하려는 원격 포워딩이다 (D237, 서버 편집 > AI 연결 탭).
	// 종류는 R 로 보고, 대상은 저장된 값이 아니라 연결할 때 이 PC 의 AI 연결 포트로 정한다.
	M_bMcp bool `json:"mcp"`
}

// localRecord 는 서버의 로컬 셸 설정이다 (data/store.md §3 local).
type localRecord struct {
	M_szShell string `json:"shell"`
	M_szCwd   string `json:"cwd"`
}

// serialRecord 는 서버의 시리얼 설정이다 (data/store.md §3 serial).
type serialRecord struct {
	M_szPath        string  `json:"path"`
	M_iBaudRate     int     `json:"baudRate"`
	M_iDataBits     int     `json:"dataBits"`
	M_szParity      string  `json:"parity"`
	M_fStopBits     float64 `json:"stopBits"`
	M_szFlowControl string  `json:"flowControl"`
	M_szEnterSends  string  `json:"enterSends"`
	M_bLocalEcho    bool    `json:"localEcho"`
}

// sessionOpenArgs 는 session.open 의 인자 객체다 (spec/ipc.md §2).
type sessionOpenArgs struct {
	M_szHostId *string    `json:"hostId"`
	M_pAdhoc   *adhocArgs `json:"adhoc"`
	M_iCols    int        `json:"cols"`
	M_iRows    int        `json:"rows"`
}

// adhocArgs 는 즉석 접속 정보다.
type adhocArgs struct {
	M_szHost     string `json:"host"`
	M_szCwd      string `json:"cwd"`
	M_iPort      int    `json:"port"`
	M_szUsername string `json:"username"`
	M_szProtocol string `json:"protocol"`
}

// hostOsRecord 는 서버 항목에 저장하는 읽은 OS 다 (store.md §3 hosts[].os, D178).
type hostOsRecord struct {
	M_szName    string `json:"name"`             // 머리글에 보이는 짧은 이름 ("Rocky 9.8")
	M_szDetail  string `json:"detail,omitempty"` // 긴 설명 (PRETTY_NAME · uname -srm)
	M_i64ReadAt int64  `json:"readAt"`           // 읽은 시각 (ms)
}

// errNotImplemented 는 아직 구현하지 않은 프로토콜의 접속 시도 오류다.
func errNotImplemented(szProtocol string) error {
	return i18n.Errorf("be.proto.unsupported", nil, "name", szProtocol)
}

// registerSession 은 session.* 과 local.tmuxAvailable 채널을 등록한다 (spec/ipc.md §2 세션).
func (pService *Service) registerSession() {
	pRouter := pService.pRouter
	pRouter.Handle("session.open", func(slArgs []json.RawMessage) (any, error) {
		var args sessionOpenArgs
		if errArg := argInto(slArgs, 0, &args); errArg != nil {
			return nil, errArg
		}
		return pService.openSession(args)
	})
	pRouter.Handle("session.close", func(slArgs []json.RawMessage) (any, error) {
		szId, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		// 목록에서 먼저 뺀다 — 이 뒤로 mlog.add·모니터 시작은 세션을 찾지 못하므로, 아래에서 뺀 뒤 다시 들어올 수 없다 (KI-021 ③).
		pSession := pService.pSessions.Detach(szId)
		if pService.pMonitor != nil {
			pService.pMonitor.pMgr.Remove(szId) // 세션을 닫으면 그 모니터링도 닫는다 (D183)
		}
		if pService.pMergedLog != nil {
			pService.pMergedLog.pMgr.Remove(szId, mergedlog.G_cszKindClosed) // 통합 로그에서도 뺀다 — 받은 줄은 남는다 (D188)
		}
		if pSession != nil {
			pSession.Close()
		}
		if pService.pMcp != nil {
			// 닫은 뒤에 지운다 — 먼저 지우면 닫히기 전에 읽힌 조각이 버퍼를 다시 만들어 남는다 (D219)
			pService.pMcp.onSessionClosed(szId)
		}
		return nil, nil
	})
	pRouter.Handle("session.reconnect", func(slArgs []json.RawMessage) (any, error) {
		szId, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		pSession, errGet := pService.pSessions.Get(szId)
		if errGet != nil {
			return nil, errGet
		}
		pSession.Reconnect()
		return nil, nil
	})
	// session.ack: 프런트가 session.data 묶음을 터미널에 다 쓴 뒤 처리 개수를 알린다 (출력 흐름 제어, session.md §8).
	pRouter.Handle("session.ack", func(slArgs []json.RawMessage) (any, error) {
		szId, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		var iCount int
		if errCount := argInto(slArgs, 1, &iCount); errCount != nil {
			return nil, errCount
		}
		pSession, errGet := pService.pSessions.Get(szId)
		if errGet != nil {
			return nil, nil // 이미 닫힌 세션의 늦은 ack 는 조용히 무시 (ipc.md: 모르는 id 는 무시)
		}
		pSession.AckOutput(iCount)
		return nil, nil
	})
	// session.forwards: 포트 포워딩 정보 창을 열 때(와 [새로고침]을 누를 때) 묻는다 (지금 이어져 있는 연결 수, D142).
	pRouter.Handle("session.forwards", func(slArgs []json.RawMessage) (any, error) {
		szId, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		pSession, errGet := pService.pSessions.Get(szId)
		if errGet != nil {
			return []session.ForwardInfo{}, nil // 이미 닫힌 세션: 빈 목록 (창은 곧 닫힌다)
		}
		return pSession.Forwards(), nil
	})
	// session.readOs: 창 머리글의 OS 버튼 → 확인 뒤. 지금 창의 셸에 명령을 입력해 서버 OS 를 읽고(D178),
	// 저장된 서버면 서버 항목의 os 에 저장한다(다시 읽으면 덮어쓴다). 읽은 값 {name, detail, readAt} 을 돌려준다.
	pRouter.Handle("session.readOs", func(slArgs []json.RawMessage) (any, error) {
		szId, errArg := argString(slArgs, 0)
		if errArg != nil {
			return nil, errArg
		}
		pSession, errGet := pService.pSessions.Get(szId)
		if errGet != nil {
			return nil, errGet
		}
		info, errRead := pSession.ReadOs()
		if errRead != nil {
			return nil, errRead
		}
		result := hostOsRecord{M_szName: info.Name, M_szDetail: info.Detail, M_i64ReadAt: time.Now().UnixMilli()}
		if pszHostId := pSession.Snapshot().M_pszHostId; pszHostId != nil && *pszHostId != "" {
			pService.patchHost(*pszHostId, map[string]any{"os": result})
		}
		return result, nil
	})
	pRouter.Handle("local.tmuxAvailable", func(slArgs []json.RawMessage) (any, error) {
		return session.TmuxAvailable(), nil
	})
	pRouter.Handle("local.shells", func(slArgs []json.RawMessage) (any, error) {
		return listLocalShells(), nil
	})
	pRouter.Handle("serial.list", func(slArgs []json.RawMessage) (any, error) {
		return transport.ListSerialPorts(), nil
	})
}

// openSession 은 저장된 서버 또는 즉석 정보로 세션을 연다.
func (pService *Service) openSession(args sessionOpenArgs) (session.Info, error) {
	var record hostRecord
	var bHasSaved bool
	if args.M_szHostId != nil {
		record, bHasSaved = pService.findHost(*args.M_szHostId)
	}
	if !bHasSaved {
		if args.M_pAdhoc == nil {
			return session.Info{}, i18n.NewError("be.host.notFound")
		}
		record = adhocRecord(*args.M_pAdhoc)
	}
	dialer, onCloseDialer := pService.dialerFor(record)
	// 로그인 스크립트의 보관함 값 (D148): 세션마다 사본을 두고, 세션을 닫을 때 다이얼러 사본과 함께 지운다.
	resolveSecret, clearSecrets := pService.loginSecretResolver()
	onClose := func() {
		if onCloseDialer != nil {
			onCloseDialer()
		}
		clearSecrets()
	}
	cfg := session.OpenConfig{
		Info: session.Info{
			M_szTitle:      record.M_szAlias,
			M_szProtocol:   record.M_szProtocol,
			M_szState:      session.G_cszStateConnecting,
			M_bCanSftp:     record.M_szProtocol == "ssh",
			M_bKeepSession: record.M_bKeepSession,
		},
		Encoding:      record.M_szEncoding,
		AutoReconnect: pService.settingBool("autoReconnect", true),
		IsSerial:      record.M_szProtocol == "serial",
		Dialer:        dialer,
		OnClose:       onClose,
		DataDir:       pService.szDataDir,
		LogEnabled:    pService.settingBool("sessionLog", false),
		LogAlias:      record.M_szAlias,
		LogSyncSec:    pService.logSyncSec(),
		LogTimestamp:  pService.settingBool("sessionLogTimestamp", false),
		LogAnsi:       pService.settingBool("sessionLogAnsi", false),
		OpenDelay:     0,
		Zmodem:        pService.zmodemHooksFor(record),
	}
	if bHasSaved {
		szId := record.M_szId
		cfg.Info.M_pszHostId = &szId
		// 색·환경은 서버에 없으면 폴더 것을 물려받는다 (session.md §1, D105).
		cfg.Info.M_szColor, cfg.Info.M_szEnv = resolveLook(record, pService.loadGroups())
	} else {
		cfg.Info.M_szEnv = "none"
	}
	cfg.Info.M_szTarget = targetOf(record)
	cfg.StartupInput, cfg.StartupDelay = startupInputOf(record)
	cfg.LoginScript = loginScriptOf(record)
	cfg.ResolveSecret = resolveSecret
	// 서버 OS 백그라운드 읽기(D180): SSH 면 접속할 때마다 터미널과 별개의 exec 채널로 읽는다(메인 창에는 입력하지 않는다).
	// 저장된 서버면 읽은 값이 저장된 것과 다를 때만 서버 항목에 저장한다(접속마다 store.json 을 다시 쓰지 않게).
	// 실패하면 아무것도 남기지 않는다 — 머리글은 저장된 값 또는 unknown 그대로.
	// 텔넷·시리얼은 별개 채널이 없어 하지 않는다(버튼으로만, 메인 창에 입력).
	if record.M_szProtocol == "ssh" {
		cfg.AutoReadOs = true
		if bHasSaved {
			szHostId := record.M_szId
			cfg.OnOsRead = func(osInfo session.OsInfo, errRead error) string {
				if errRead != nil {
					return ""
				}
				szOld := ""
				if current, bOk := pService.findHost(szHostId); bOk && current.M_pOs != nil {
					if current.M_pOs.M_szName == osInfo.Name && current.M_pOs.M_szDetail == osInfo.Detail {
						return "" // 바뀐 것 없음
					}
					szOld = current.M_pOs.M_szName
				}
				pService.patchHost(szHostId, map[string]any{"os": hostOsRecord{M_szName: osInfo.Name, M_szDetail: osInfo.Detail, M_i64ReadAt: time.Now().UnixMilli()}})
				// 알고 있던 OS(짧은 이름)가 달라졌으면 메인 창에 알린다. 처음 읽은 것(unknown → 값)·긴 설명만 바뀐 것(커널 업데이트)은 머리글만 바뀐다.
				if szOld != "" && szOld != osInfo.Name {
					return i18n.T("be.os.changed", "old", szOld, "new", osInfo.Name)
				}
				return ""
			}
		}
	}
	info, errOpen := pService.pSessions.Open(cfg)
	if errOpen == nil && args.M_iCols > 0 && args.M_iRows > 0 {
		// 열 때 지정한 크기는 접속 직후 프로토콜에 알린다 (session.md §8).
		if pSession, errGet := pService.pSessions.Get(info.M_szId); errGet == nil {
			pSession.Resize(args.M_iCols, args.M_iRows)
		}
	}
	return info, errOpen
}

// zmodemHooksFor 는 이 서버의 세션이 ZMODEM 전송에 쓸 기능을 만든다 (zmodem.md, D114).
// SSH 와 시리얼만 쓴다. 로컬 터미널(가상 터미널이 이진 데이터를 바꾼다)과 텔넷(이진 전송을 협상하지 않는다)은 nil 이다.
func (pService *Service) zmodemHooksFor(record hostRecord) *session.ZmodemHooks {
	if record.M_szProtocol != "ssh" && record.M_szProtocol != "serial" {
		return nil
	}
	return &session.ZmodemHooks{
		Enabled: func() bool { return pService.settingBool("zmodemEnabled", true) },
		DownloadDir: func() string {
			if szDir := expandHome(pService.settingString("zmodemDownloadDir", "")); szDir != "" {
				return szDir
			}
			return downloadsDir()
		},
		PickFiles: func() ([]string, error) { return dialog.OpenFiles(i18n.T("be.dlg.pickZmodem")) },
	}
}

// findHost 는 저장 데이터에서 서버 id 를 찾는다.
func (pService *Service) findHost(szId string) (hostRecord, bool) {
	rawHosts, bOk := pService.pStore.Get("hosts")
	if !bOk {
		return hostRecord{}, false
	}
	var slHosts []hostRecord
	if errUnmarshal := json.Unmarshal(rawHosts, &slHosts); errUnmarshal != nil {
		return hostRecord{}, false
	}
	for _, record := range slHosts {
		if record.M_szId == szId {
			if record.M_pLocal != nil {
				record.M_szLocalCwd = record.M_pLocal.M_szCwd
				record.M_szLocalShell = record.M_pLocal.M_szShell
			}
			return record, true
		}
	}
	return hostRecord{}, false
}

// adhocRecord 는 즉석 접속 기본값을 채운다 (session.md §1).
func adhocRecord(adhoc adhocArgs) hostRecord {
	szProtocol := adhoc.M_szProtocol
	if szProtocol == "" {
		szProtocol = "ssh"
	}
	iPort := adhoc.M_iPort
	if iPort == 0 {
		iPort = 22
		if szProtocol == "telnet" {
			iPort = 23
		}
	}
	szAlias := adhoc.M_szHost
	if adhoc.M_szUsername != "" {
		szAlias = adhoc.M_szUsername + "@" + adhoc.M_szHost
	}
	if szProtocol == "local" {
		szAlias = i18n.T("host.localTerminal")
	}
	return hostRecord{
		M_szAlias:    szAlias,
		M_szProtocol: szProtocol,
		M_szHost:     adhoc.M_szHost,
		M_iPort:      iPort,
		M_szUsername: adhoc.M_szUsername,
		M_szEncoding: "utf-8",
		M_szLocalCwd: adhoc.M_szCwd,
	}
}

// targetOf 는 대상 문자열을 만든다 (session.md §1). 로컬 셸의 표기 규칙은 Q10 미정이라 임시 값이다.
func targetOf(record hostRecord) string {
	switch record.M_szProtocol {
	case "local":
		szCwd := record.M_szLocalCwd
		if szCwd == "" {
			szCwd = "~"
		}
		return i18n.T("host.localTarget", "cwd", szCwd)
	case "serial":
		szPath := "?"
		iBaud := 9600
		if record.M_pSerial != nil {
			if record.M_pSerial.M_szPath != "" {
				szPath = record.M_pSerial.M_szPath
			}
			if record.M_pSerial.M_iBaudRate > 0 {
				iBaud = record.M_pSerial.M_iBaudRate
			}
		}
		return szPath + " @ " + strconv.Itoa(iBaud)
	default:
		szUser := ""
		if record.M_szUsername != "" {
			szUser = record.M_szUsername + "@"
		}
		return szUser + record.M_szHost + ":" + strconv.Itoa(record.M_iPort)
	}
}

// startupInputOf 는 접속 직후 셸에 보낼 입력과 대기 시간을 정한다 (session.md §5, §7).
func startupInputOf(record hostRecord) (string, time.Duration) {
	if record.M_bKeepSession && record.M_szProtocol == "ssh" {
		szName := session.TmuxSessionName(record.M_szTmuxName, record.M_szAlias, record.M_szLocalCwd)
		return session.TmuxAttachLine(szName, record.M_szStartupCommand), 500 * time.Millisecond
	}
	if record.M_szStartupCommand != "" {
		szCmd := strings.ReplaceAll(strings.ReplaceAll(record.M_szStartupCommand, "\r\n", "\r"), "\n", "\r")
		return szCmd + "\r", 400 * time.Millisecond
	}
	return "", 0
}

// listLocalShells 는 local.shells 채널 결과다.
func listLocalShells() []transport.ShellItem {
	return transport.ListShells()
}

// settingBool 은 설정의 불리언을 읽는다. 없으면 기본값 (data/store.md §4).
func (pService *Service) settingBool(szKey string, bDefault bool) bool {
	mapSnap, errSnap := pService.pStore.Snapshot()
	if errSnap != nil {
		return bDefault
	}
	mapSettings, bOk := mapSnap["settings"].(map[string]any)
	if !bOk {
		return bDefault
	}
	bValue, bIsBool := mapSettings[szKey].(bool)
	if !bIsBool {
		return bDefault
	}
	return bValue
}

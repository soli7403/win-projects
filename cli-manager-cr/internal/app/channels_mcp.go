package app

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"dariterm/internal/i18n"
	"dariterm/internal/jsonfile"
	"dariterm/internal/mcpserver"
	"dariterm/internal/outbuf"
	"dariterm/internal/session"
)

// AI 연결(MCP) (spec/behavior/mcp.md, D219): claude CLI 같은 AI 도구가 127.0.0.1 의 HTTP 로 접속해
// 사용자가 고른 세션의 출력을 읽는다(읽기 전용). 기본은 꺼져 있다.
//
// 설정(켬·포트·모든 세션·토큰)은 store.json 이 아니라 데이터 폴더의 mcp.json 에 둔다 — 이 PC 에서만 뜻이 있는 값이라
// 백업 가져오기·동기화로 다른 PC 에 넘어가면 안 된다.

const (
	// G_ciMcpPortDefault 는 듣는 포트의 기본값이다.
	G_ciMcpPortDefault = 47821
	g_ciMcpPortMin     = 1024
	g_ciMcpPortMax     = 65535
	g_cszMcpFile       = "mcp.json"
	g_cszMcpAuditFile  = "mcp-access.log"
	// g_ci64McpAuditMax 를 넘으면 기록 파일을 .1 로 옮기고 새로 쓴다.
	g_ci64McpAuditMax = 1 << 20
	g_cszMcpName      = "dariterm"
)

// mcpConfig 는 mcp.json 의 내용이다.
type mcpConfig struct {
	M_bEnabled     bool   `json:"enabled"`
	M_iPort        int    `json:"port"`
	M_bAllSessions bool   `json:"allSessions"`
	M_szToken      string `json:"token"`
	// M_bControl 은 "AI 가 세션을 다루게 허용"이다 (D220). 꺼져 있으면 다루는 도구는 목록에도 나오지 않는다.
	M_bControl bool `json:"control"`
	// M_bNoConfirm 이 false 면(기본) 실행·전송·닫기 전에 앱 화면에서 묻는다. 값이 없는 옛 파일은 "묻는다"가 된다.
	M_bNoConfirm bool `json:"noConfirm"`
}

// mcpStatus 는 mcp.status 의 결과다. 토큰이 들어 있으므로 이벤트로는 보내지 않는다.
type mcpStatus struct {
	M_bEnabled     bool   `json:"enabled"`
	M_iPort        int    `json:"port"`
	M_bAllSessions bool   `json:"allSessions"`
	M_bListening   bool   `json:"listening"`
	M_szError      string `json:"error"`
	M_szToken      string `json:"token"`
	M_szUrl        string `json:"url"`
	M_szCommand    string `json:"command"` // claude CLI 등록 명령 (M_mCommands["claude"] 와 같다)
	// M_mCommands 는 AI 도구별 등록 내용이다 (D221). 키는 claude·gemini·codex. 토큰이 아직 없으면 비어 있다.
	M_mCommands    map[string]string `json:"commands"`
	M_slShared     []string          `json:"shared"`
	M_bControl     bool              `json:"control"`    // AI 가 세션을 다루게 허용 (D220)
	M_bConfirm     bool              `json:"confirm"`    // 실행 전에 묻기
	M_slControlled []string          `json:"controlled"` // "AI 제어 허용"을 켠 세션 id
}

// mcpEvent 는 mcp.state 이벤트의 값이다(토큰 없이).
type mcpEvent struct {
	M_bEnabled     bool     `json:"enabled"`
	M_bListening   bool     `json:"listening"`
	M_bAllSessions bool     `json:"allSessions"`
	M_slShared     []string `json:"shared"`
	M_bControl     bool     `json:"control"`
	M_slControlled []string `json:"controlled"`
}

// mcpState 는 AI 연결의 상태다.
type mcpState struct {
	pService *Service
	pBuf     *outbuf.Store
	szPath   string // mcp.json

	mtxData    sync.Mutex
	cfg        mcpConfig
	pRun       *mcpserver.Running
	szError    string                     // 듣지 못한 까닭(없으면 "")
	mShared    map[string]bool            // 사용자가 "AI 에 보이기"를 켠 세션(저장하지 않는다)
	mConnected map[string]bool            // 세션의 마지막 연결 상태(다시 연결됐는지 알아내는 데 쓴다)
	mControl   map[string]bool            // 사용자가 "AI 제어 허용"을 켠 세션(저장하지 않는다, D220)
	mTrusted   map[string]map[string]bool // 승인 창에서 "다시 묻지 않기"를 고른 것: 세션 → 명령의 첫 낱말(저장하지 않는다)

	mtxApply sync.Mutex // apply 를 한 번에 하나씩(듣기를 멈추는 동안 mtxData 를 놓기 때문에 따로 둔다)
	bClosed  bool       // 앱을 끝내는 중 — 이 뒤로는 다시 듣지 않는다(mtxApply 로 지킨다)
	mtxAudit sync.Mutex
}

func (pService *Service) registerMcp() {
	pState := &mcpState{
		pService:   pService,
		pBuf:       outbuf.New(0),
		szPath:     filepath.Join(pService.szDataDir, g_cszMcpFile),
		cfg:        mcpConfig{M_iPort: G_ciMcpPortDefault},
		mShared:    map[string]bool{},
		mConnected: map[string]bool{},
		mControl:   map[string]bool{},
		mTrusted:   map[string]map[string]bool{},
	}
	var cfgFile mcpConfig
	if errRead := jsonfile.Read(pState.szPath, &cfgFile); errRead == nil {
		pState.cfg = cfgFile
	}
	if !validMcpPort(pState.cfg.M_iPort) {
		pState.cfg.M_iPort = G_ciMcpPortDefault
	}
	pService.pMcp = pState
	pService.installOutputTap()
	_ = pState.apply(nil) // 저장하지 못해도 앱은 뜬다 — 상태는 mcp.status 로 보인다
	pRouter := pService.pRouter

	// mcp.status: 설정 화면이 열릴 때. 토큰·등록 명령이 들어 있다.
	pRouter.Handle("mcp.status", func(slArgs []json.RawMessage) (any, error) {
		return pState.status(), nil
	})
	// mcp.configure: {enabled?, port?, allSessions?, control?, confirm?} 중 준 것만 바꾼다. 결과는 mcp.status 와 같다.
	pRouter.Handle("mcp.configure", func(slArgs []json.RawMessage) (any, error) {
		var patch struct {
			Enabled     *bool `json:"enabled"`
			Port        *int  `json:"port"`
			AllSessions *bool `json:"allSessions"`
			Control     *bool `json:"control"`
			Confirm     *bool `json:"confirm"`
		}
		if errArg := argInto(slArgs, 0, &patch); errArg != nil {
			return nil, errArg
		}
		if patch.Port != nil && !validMcpPort(*patch.Port) {
			return nil, i18n.Errorf("be.mcp.badPort", nil, "min", g_ciMcpPortMin, "max", g_ciMcpPortMax)
		}
		errSave := pState.apply(func(pCfg *mcpConfig) {
			if patch.Enabled != nil {
				pCfg.M_bEnabled = *patch.Enabled
			}
			if patch.Port != nil {
				pCfg.M_iPort = *patch.Port
			}
			if patch.AllSessions != nil {
				pCfg.M_bAllSessions = *patch.AllSessions
			}
			if patch.Control != nil {
				pCfg.M_bControl = *patch.Control
			}
			if patch.Confirm != nil {
				pCfg.M_bNoConfirm = !*patch.Confirm
			}
		})
		pState.emit()
		return pState.status(), errSave
	})
	// mcp.resetToken: 토큰을 새로 만든다. 옛 토큰은 곧바로 거절된다.
	pRouter.Handle("mcp.resetToken", func(slArgs []json.RawMessage) (any, error) {
		szToken, errToken := newMcpToken()
		if errToken != nil {
			return nil, errToken
		}
		pState.mtxData.Lock()
		pState.cfg.M_szToken = szToken
		errSave := jsonfile.Write(pState.szPath, pState.cfg)
		if errSave == nil {
			// 쓰기 전 내용(옛 토큰)이 .bak 에 남는다 — 버린 토큰을 디스크에 두지 않는다.
			_ = os.Remove(pState.szPath + ".bak")
		}
		pState.mtxData.Unlock()
		return pState.status(), errSave
	})
	// mcp.share: 세션 하나를 AI 에 보이거나 감춘다(세션 id, 켬).
	pRouter.Handle("mcp.share", func(slArgs []json.RawMessage) (any, error) {
		szId, errId := argString(slArgs, 0)
		if errId != nil {
			return nil, errId
		}
		bOn, errOn := argBool(slArgs, 1)
		if errOn != nil {
			return nil, errOn
		}
		if bOn {
			if _, errGet := pService.pSessions.Get(szId); errGet != nil {
				return nil, errGet
			}
		}
		pState.mtxData.Lock()
		if bOn {
			pState.mShared[szId] = true
		} else {
			delete(pState.mShared, szId)
			// 감춘 세션은 다룰 수도 없다 (D220). "모든 세션 보이기"로 보이는 세션의 제어 허용도 함께 거둔다 — 메뉴에서 끄면 다 꺼진다.
			delete(pState.mControl, szId)
			delete(pState.mTrusted, szId)
		}
		pState.mtxData.Unlock()
		if bOn {
			// 그 사이에 세션이 닫혔으면(닫기가 허용 표시를 먼저 지웠다) 방금 넣은 표시를 거둔다.
			if _, errGet := pService.pSessions.Get(szId); errGet != nil {
				pState.mtxData.Lock()
				delete(pState.mShared, szId)
				pState.mtxData.Unlock()
				pState.emit()
				return nil, errGet
			}
		}
		pState.emit()
		return nil, nil
	})
	// mcp.control: 세션 하나에 "AI 제어 허용"을 켜거나 끈다(세션 id, 켬) (D220).
	// 설정의 "AI 가 세션을 다루게 허용"이 꺼져 있으면 켤 수 없다. 켜면 그 세션은 AI 에 보이기도 켜진다.
	pRouter.Handle("mcp.control", func(slArgs []json.RawMessage) (any, error) {
		szId, errId := argString(slArgs, 0)
		if errId != nil {
			return nil, errId
		}
		bOn, errOn := argBool(slArgs, 1)
		if errOn != nil {
			return nil, errOn
		}
		if bOn {
			if errSet := pState.allowControl(szId); errSet != nil {
				return nil, errSet
			}
		} else {
			pState.mtxData.Lock()
			delete(pState.mControl, szId)
			delete(pState.mTrusted, szId)
			pState.mtxData.Unlock()
		}
		pState.emit()
		return nil, nil
	})
}

// installOutputTap 은 세션 출력 탭을 건다: 통합 로그(D190) 다음에 AI 연결의 출력 버퍼(D219).
// 탭은 하나뿐이라 둘을 한 함수로 묶는다. 둘 다 받을 세션이 아니면 바로 돌아간다.
func (pService *Service) installOutputTap() {
	pMergedLog, pMcp := pService.pMergedLog, pService.pMcp
	pService.pSessions.SetOutputTap(func(szSessionId string, szText string) {
		if pMergedLog != nil {
			pMergedLog.pMgr.Feed(szSessionId, szText)
		}
		if pMcp != nil {
			pMcp.pBuf.Feed(szSessionId, szText)
		}
	})
}

func validMcpPort(iPort int) bool {
	return iPort >= g_ciMcpPortMin && iPort <= g_ciMcpPortMax
}

// newMcpToken 은 무작위 32바이트 토큰(16진 64자)을 만든다.
func newMcpToken() (string, error) {
	bRaw := make([]byte, 32)
	if _, errRand := rand.Read(bRaw); errRand != nil {
		return "", errRand
	}
	return hex.EncodeToString(bRaw), nil
}

// apply 는 설정을 바꾸고(fnChange, nil 이면 그대로) 그 설정대로 듣기와 출력 모으기를 맞춘 뒤 mcp.json 에 저장한다.
// 포트를 쓸 수 없으면 켜진 채 듣지 못한 상태로 두고 까닭을 남긴다(오류로 돌려주지 않는다 — 화면이 상태로 보인다).
// 듣기를 멈출 때는 mtxData 를 놓는다 — 처리 중인 요청이 끝나기를 기다리는데, 그 요청이 mtxData 를 잡기 때문이다.
func (pState *mcpState) apply(fnChange func(pCfg *mcpConfig)) error {
	pState.mtxApply.Lock()
	defer pState.mtxApply.Unlock()
	if pState.bClosed {
		return nil
	}
	pState.mtxData.Lock()
	bSave := fnChange != nil // 바뀐 것이 없으면 파일을 쓰지 않는다(한 번도 켜지 않은 PC 에 mcp.json 을 만들지 않는다)
	if fnChange != nil {
		fnChange(&pState.cfg)
	}
	if pState.cfg.M_bEnabled && pState.cfg.M_szToken == "" {
		bSave = true
		szToken, errToken := newMcpToken()
		if errToken != nil {
			pState.cfg.M_bEnabled = false
			pState.mtxData.Unlock()
			return errToken
		}
		pState.cfg.M_szToken = szToken
	}
	var pOld *mcpserver.Running
	if pState.pRun != nil && (!pState.cfg.M_bEnabled || pState.pRun.Port() != pState.cfg.M_iPort) {
		pOld = pState.pRun
		pState.pRun = nil
	}
	pState.mtxData.Unlock()
	if pOld != nil {
		pOld.Close()
	}
	pState.mtxData.Lock()
	defer pState.mtxData.Unlock()
	pState.szError = ""
	if pState.cfg.M_bEnabled && pState.pRun == nil {
		handler := mcpserver.NewHandler(pState, pState.token, G_cszAppVersion)
		pRun, errListen := mcpserver.Listen(pState.cfg.M_iPort, handler)
		if errListen != nil {
			pState.szError = i18n.T("be.mcp.listenFailed", "port", pState.cfg.M_iPort) + ": " + errListen.Error()
		} else {
			pState.pRun = pRun
		}
	}
	// 출력은 실제로 듣고 있을 때만 모은다. 끄면 모은 줄을 모두 지운다.
	pState.pBuf.SetEnabled(pState.pRun != nil)
	if !pState.cfg.M_bEnabled {
		pState.mShared = map[string]bool{}
	}
	if !pState.cfg.M_bEnabled || !pState.cfg.M_bControl {
		// 제어를 끄면 세션별 허용과 "다시 묻지 않기"도 지운다 — 다시 켰을 때 예전 허용이 되살아나지 않게 (D220).
		pState.mControl = map[string]bool{}
		pState.mTrusted = map[string]map[string]bool{}
	}
	if !bSave {
		return nil
	}
	return jsonfile.Write(pState.szPath, pState.cfg)
}

// token 은 지금 유효한 토큰이다(HTTP 앞단이 요청마다 읽는다).
func (pState *mcpState) token() string {
	pState.mtxData.Lock()
	defer pState.mtxData.Unlock()
	return pState.cfg.M_szToken
}

func (pState *mcpState) sharedLocked() []string {
	slOut := make([]string, 0, len(pState.mShared))
	for szId := range pState.mShared {
		slOut = append(slOut, szId)
	}
	sort.Strings(slOut)
	return slOut
}

func (pState *mcpState) status() mcpStatus {
	pState.mtxData.Lock()
	defer pState.mtxData.Unlock()
	status := mcpStatus{
		M_bEnabled:     pState.cfg.M_bEnabled,
		M_iPort:        pState.cfg.M_iPort,
		M_bAllSessions: pState.cfg.M_bAllSessions,
		M_bListening:   pState.pRun != nil,
		M_szError:      pState.szError,
		M_szToken:      pState.cfg.M_szToken,
		M_slShared:     pState.sharedLocked(),
		M_bControl:     pState.cfg.M_bControl,
		M_bConfirm:     !pState.cfg.M_bNoConfirm,
		M_slControlled: pState.controlledLocked(),
	}
	status.M_szUrl = fmt.Sprintf("http://127.0.0.1:%d%s", pState.cfg.M_iPort, mcpserver.G_cszPath)
	status.M_mCommands = map[string]string{}
	if status.M_szToken != "" {
		status.M_mCommands = mcpCommands(status.M_szUrl, status.M_szToken)
		status.M_szCommand = status.M_mCommands["claude"]
	}
	return status
}

// mcpCommands 는 AI 도구마다 DariTerm 을 등록하는 내용을 만든다 (D221, spec/behavior/mcp.md §2).
// claude·gemini 는 터미널에서 한 번 실행하는 명령 한 줄이다.
// codex 는 명령으로 토큰(머리말)을 넣을 수 없어, 홈 폴더의 .codex/config.toml 에 붙여 넣을 내용이다.
func mcpCommands(szUrl string, szToken string) map[string]string {
	return map[string]string{
		"claude": fmt.Sprintf(`claude mcp add --transport http --scope user %s %s --header "Authorization: Bearer %s"`,
			g_cszMcpName, szUrl, szToken),
		"gemini": fmt.Sprintf(`gemini mcp add --transport http --scope user %s %s --header "Authorization: Bearer %s"`,
			g_cszMcpName, szUrl, szToken),
		"codex": fmt.Sprintf("[mcp_servers.%s]\nurl = \"%s\"\nhttp_headers = { \"Authorization\" = \"Bearer %s\" }",
			g_cszMcpName, szUrl, szToken),
	}
}

// emit 은 mcp.state 를 보낸다(창 머리글의 "AI 에 보이는 중" 표시가 받는다).
func (pState *mcpState) emit() {
	pState.mtxData.Lock()
	event := mcpEvent{M_bEnabled: pState.cfg.M_bEnabled, M_bListening: pState.pRun != nil,
		M_bAllSessions: pState.cfg.M_bAllSessions, M_slShared: pState.sharedLocked(),
		M_bControl: pState.cfg.M_bControl, M_slControlled: pState.controlledLocked()}
	pState.mtxData.Unlock()
	pState.pService.pRouter.Emit("mcp.state", event)
}

// onSessionState 는 세션 상태가 바뀔 때 불린다 — 끊겼다가 다시 연결되면 줄 나누기를 새로 시작한다.
func (pState *mcpState) onSessionState(szId string, szState string) {
	bNow := szState == session.G_cszStateConnected
	pState.mtxData.Lock()
	bWas := pState.mConnected[szId]
	pState.mConnected[szId] = bNow
	pState.mtxData.Unlock()
	if bNow && !bWas {
		pState.pBuf.Reconnected(szId)
		mcpserver.SessionReset(szId) // 새 셸이다 — type_text 로 넣어 둔 글은 없다
	}
}

// onSessionClosed 는 세션을 닫을 때 불린다 — 모은 줄과 허용 표시를 지운다.
func (pState *mcpState) onSessionClosed(szId string) {
	pState.pBuf.Drop(szId)
	mcpserver.SessionReset(szId)
	pState.mtxData.Lock()
	bWasShared := pState.mShared[szId] || pState.mControl[szId]
	delete(pState.mShared, szId)
	delete(pState.mConnected, szId)
	delete(pState.mControl, szId)
	delete(pState.mTrusted, szId)
	pState.mtxData.Unlock()
	if bWasShared {
		pState.emit()
	}
}

// stopMcp 는 앱을 끝낼 때 듣기를 멈춘다. 설정은 그대로 둔다(다음 실행 때 다시 듣는다).
func (pService *Service) stopMcp() {
	pState := pService.pMcp
	if pState == nil {
		return
	}
	pState.mtxApply.Lock() // 진행 중인 apply 가 끝난 뒤에 멈추고, 이 뒤의 apply 는 아무것도 하지 않는다
	defer pState.mtxApply.Unlock()
	pState.bClosed = true
	pState.mtxData.Lock()
	pRun := pState.pRun
	pState.pRun = nil
	pState.mtxData.Unlock()
	if pRun != nil {
		pRun.Close()
	}
	pState.pBuf.SetEnabled(false)
}

// --- mcpserver.Backend ---

// Locked 는 보관함이 잠겨 있는지다. 보관함을 아직 만들지 않았으면(지킬 비밀값이 없다) 잠긴 것으로 보지 않는다.
func (pState *mcpState) Locked() bool {
	status := pState.pService.pVault.Status()
	return status.M_bInitialized && !status.M_bUnlocked
}

// Sessions 는 AI 에 보이도록 허용된 세션이다.
func (pState *mcpState) Sessions() []mcpserver.Session {
	pState.mtxData.Lock()
	bAll := pState.cfg.M_bAllSessions
	mShared := make(map[string]bool, len(pState.mShared))
	for szId := range pState.mShared {
		mShared[szId] = true
	}
	mControl := map[string]bool{}
	if pState.cfg.M_bControl {
		for szId := range pState.mControl {
			mControl[szId] = true
		}
	}
	pState.mtxData.Unlock()
	var mHostOs map[string]string
	slOut := []mcpserver.Session{}
	for _, info := range pState.pService.pSessions.Snapshots() {
		if !bAll && !mShared[info.M_szId] {
			continue
		}
		szOs := info.M_szRemoteOs
		if szOs == "" && info.M_pszHostId != nil {
			if mHostOs == nil {
				mHostOs = pState.hostOsNames()
			}
			szOs = mHostOs[*info.M_pszHostId]
		}
		slOut = append(slOut, mcpserver.Session{M_szId: info.M_szId, M_szTitle: info.M_szTitle, M_szProtocol: info.M_szProtocol,
			M_szTarget: info.M_szTarget, M_szState: info.M_szState, M_szOs: szOs, M_szEnv: info.M_szEnv, M_bControl: mControl[info.M_szId]})
	}
	return slOut
}

// hostOsNames 는 저장된 서버 id → 읽어 둔 OS 이름이다.
func (pState *mcpState) hostOsNames() map[string]string {
	mOut := map[string]string{}
	_, slHosts, errLoad := pState.pService.loadGroupsHosts()
	if errLoad != nil {
		return mOut
	}
	for _, mHost := range slHosts {
		szId, _ := mHost["id"].(string)
		if mOs, bOk := mHost["os"].(map[string]any); bOk && szId != "" {
			mOut[szId], _ = mOs["name"].(string)
		}
	}
	return mOut
}

func (pState *mcpState) OutputInfo(szSessionId string) outbuf.Info {
	return pState.pBuf.Info(szSessionId)
}

func (pState *mcpState) OutputLines(szSessionId string) []outbuf.Line {
	return pState.pBuf.Lines(szSessionId)
}

// Hosts 는 저장된 서버 목록이다. 주소·사용자까지만 싣고 비밀값·메모·로그인 스크립트는 싣지 않는다.
func (pState *mcpState) Hosts() []mcpserver.Host {
	slGroups, slHosts, errLoad := pState.pService.loadGroupsHosts()
	if errLoad != nil {
		return nil
	}
	mGroup := map[string]map[string]any{}
	for _, mOne := range slGroups {
		if szId, _ := mOne["id"].(string); szId != "" {
			mGroup[szId] = mOne
		}
	}
	// 폴더 경로("상위 / 하위")와 물려받는 환경 표시. 깊이는 16 까지만 따라간다(잘못 이어진 고리 대비).
	fnFolder := func(szGroupId string) (string, string) {
		var slNames []string
		szEnv := ""
		for iDepth := 0; szGroupId != "" && iDepth < 16; iDepth++ {
			mOne, bOk := mGroup[szGroupId]
			if !bOk {
				break
			}
			szName, _ := mOne["name"].(string)
			slNames = append([]string{szName}, slNames...)
			if szEnv == "" {
				szEnv, _ = mOne["env"].(string)
			}
			szGroupId, _ = mOne["parentId"].(string)
		}
		return strings.Join(slNames, " / "), szEnv
	}
	slOut := make([]mcpserver.Host, 0, len(slHosts))
	for _, mHost := range slHosts {
		host := mcpserver.Host{}
		host.M_szId, _ = mHost["id"].(string)
		host.M_szAlias, _ = mHost["alias"].(string)
		host.M_szProtocol, _ = mHost["protocol"].(string)
		host.M_szHost, _ = mHost["host"].(string)
		host.M_szUsername, _ = mHost["username"].(string)
		host.M_szEnv, _ = mHost["env"].(string)
		if fPort, bOk := mHost["port"].(float64); bOk {
			host.M_iPort = int(fPort)
		}
		szGroupId, _ := mHost["groupId"].(string)
		szFolder, szGroupEnv := fnFolder(szGroupId)
		host.M_szFolder = szFolder
		if host.M_szEnv == "" {
			host.M_szEnv = szGroupEnv
		}
		if mOs, bOk := mHost["os"].(map[string]any); bOk {
			host.M_szOs, _ = mOs["name"].(string)
		}
		if slTags, bOk := mHost["tags"].([]any); bOk {
			for _, anyTag := range slTags {
				if szTag, bStr := anyTag.(string); bStr && szTag != "" {
					host.M_slTags = append(host.M_slTags, szTag)
				}
			}
		}
		switch host.M_szProtocol {
		case "serial":
			host.M_iPort, host.M_szUsername = 0, ""
			if mSerial, bOk := mHost["serial"].(map[string]any); bOk {
				host.M_szHost, _ = mSerial["path"].(string)
			}
		case "local":
			host.M_szHost, host.M_iPort, host.M_szUsername = "", 0, ""
		}
		slOut = append(slOut, host)
	}
	sort.SliceStable(slOut, func(iA int, iB int) bool {
		if slOut[iA].M_szFolder != slOut[iB].M_szFolder {
			return slOut[iA].M_szFolder < slOut[iB].M_szFolder
		}
		return slOut[iA].M_szAlias < slOut[iB].M_szAlias
	})
	return slOut
}

// LogPath 는 세션 로그 파일의 경로다. 로그를 쓰지 않으면 빈 글자.
func (pState *mcpState) LogPath(szSessionId string) string {
	pSession, errGet := pState.pService.pSessions.Get(szSessionId)
	if errGet != nil {
		return ""
	}
	return pSession.LogPath()
}

// Audit 는 도구 호출 한 번을 데이터 폴더의 mcp-access.log 에 한 줄로 남긴다(시각·도구·세션 제목·줄 수 — 내용은 적지 않는다).
// 쓰지 못해도 도구는 그대로 답한다.
func (pState *mcpState) Audit(szTool string, szSession string, iLines int) {
	pState.writeAudit(szTool, szSession, fmt.Sprintf("%d", iLines))
}

// writeAudit 는 기록 한 줄(시각·도구·세션 제목·나머지)을 쓴다.
func (pState *mcpState) writeAudit(szTool string, szSession string, szRest string) {
	pState.mtxAudit.Lock()
	defer pState.mtxAudit.Unlock()
	szPath := filepath.Join(pState.pService.szDataDir, g_cszMcpAuditFile)
	if info, errStat := os.Stat(szPath); errStat == nil && info.Size() > g_ci64McpAuditMax {
		_ = os.Remove(szPath + ".1")
		_ = os.Rename(szPath, szPath+".1")
	}
	pFile, errOpen := os.OpenFile(szPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if errOpen != nil {
		return
	}
	szSession = strings.Join(strings.Fields(szSession), " ")
	_, _ = fmt.Fprintf(pFile, "%s\t%s\t%s\t%s\n", time.Now().Format(time.RFC3339), szTool, szSession, szRest)
	_ = pFile.Close()
}

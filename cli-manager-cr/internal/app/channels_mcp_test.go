package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"dariterm/internal/session"
)

// chunkTransport 는 넣어 준 조각을 서버 출력으로 내보내는 가짜 연결이다.
type chunkTransport struct {
	chData chan string
	chStop chan struct{}
}

func newChunkTransport() *chunkTransport {
	return &chunkTransport{chData: make(chan string, 16), chStop: make(chan struct{})}
}

func (pTr *chunkTransport) Read(bBuf []byte) (int, error) {
	select {
	case szData := <-pTr.chData:
		return copy(bBuf, szData), nil
	case <-pTr.chStop:
		return 0, errContractClosed
	}
}
func (pTr *chunkTransport) Write([]byte) error    { return nil }
func (pTr *chunkTransport) Resize(int, int) error { return nil }
func (pTr *chunkTransport) Close() error {
	select {
	case <-pTr.chStop:
	default:
		close(pTr.chStop)
	}
	return nil
}

// freePort 는 지금 비어 있는 포트 하나를 고른다.
func freePort(t *testing.T) int {
	t.Helper()
	ln, errListen := net.Listen("tcp4", "127.0.0.1:0")
	if errListen != nil {
		t.Fatal(errListen)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

type mcpAuth struct{ szToken string }

func (auth mcpAuth) RoundTrip(pReq *http.Request) (*http.Response, error) {
	pReq = pReq.Clone(pReq.Context())
	pReq.Header.Set("Authorization", "Bearer "+auth.szToken)
	return http.DefaultTransport.RoundTrip(pReq)
}

func mcpInvoke(t *testing.T, pService *Service, szChannel string, szArgs string) mcpStatus {
	t.Helper()
	szOut, errInvoke := pService.Router().Invoke(szChannel, szArgs)
	if errInvoke != nil {
		t.Fatalf("%s: %v", szChannel, errInvoke)
	}
	var status mcpStatus
	if errJson := json.Unmarshal([]byte(szOut), &status); errJson != nil {
		t.Fatalf("%s: %v (%s)", szChannel, errJson, szOut)
	}
	return status
}

func mcpCall(t *testing.T, pSession *mcp.ClientSession, szTool string, mArgs map[string]any) (string, bool) {
	t.Helper()
	ctx, fnCancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer fnCancel()
	pRes, errCall := pSession.CallTool(ctx, &mcp.CallToolParams{Name: szTool, Arguments: mArgs})
	if errCall != nil {
		t.Fatalf("%s: %v", szTool, errCall)
	}
	var sb strings.Builder
	for _, content := range pRes.Content {
		if pText, bOk := content.(*mcp.TextContent); bOk {
			sb.WriteString(pText.Text)
		}
	}
	return sb.String(), pRes.IsError
}

func mcpConnect(t *testing.T, status mcpStatus) *mcp.ClientSession {
	t.Helper()
	ctx, fnCancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(fnCancel)
	pClient := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	pSession, errConn := pClient.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: status.M_szUrl,
		HTTPClient: &http.Client{Transport: mcpAuth{szToken: status.M_szToken}}, MaxRetries: -1}, nil)
	if errConn != nil {
		t.Fatalf("Connect: %v", errConn)
	}
	t.Cleanup(func() { _ = pSession.Close() })
	return pSession
}

func mcpWaitFor(t *testing.T, szWhat string, fnOk func() bool) {
	t.Helper()
	tDeadline := time.Now().Add(5 * time.Second)
	for !fnOk() {
		if time.Now().After(tDeadline) {
			t.Fatalf("기다리다 시한 초과: %s", szWhat)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// 기본은 꺼져 있고 mcp.json 도 만들지 않는다. 켜면 토큰이 생기고 등록 명령이 나온다. 설정은 store.json 에 들어가지 않는다.
func TestMcpDefaultOffAndEnable(t *testing.T) {
	szDir := t.TempDir()
	pService, errNew := NewService(szDir, nil)
	if errNew != nil {
		t.Fatal(errNew)
	}
	defer pService.Close()
	status := mcpInvoke(t, pService, "mcp.status", `[]`)
	if status.M_bEnabled || status.M_bListening || status.M_szToken != "" || status.M_szCommand != "" || len(status.M_mCommands) != 0 || status.M_iPort != G_ciMcpPortDefault {
		t.Fatalf("처음 상태 = %+v", status)
	}
	if _, errStat := os.Stat(filepath.Join(szDir, g_cszMcpFile)); errStat == nil {
		t.Fatal("켜지도 않았는데 mcp.json 이 생겼다")
	}
	if _, errBad := pService.Router().Invoke("mcp.configure", `[{"port":80}]`); errBad == nil {
		t.Fatal("1024 아래 포트를 받았다")
	}
	iPort := freePort(t)
	status = mcpInvoke(t, pService, "mcp.configure", fmt.Sprintf(`[{"enabled":true,"port":%d}]`, iPort))
	if !status.M_bEnabled || !status.M_bListening || status.M_szError != "" || len(status.M_szToken) != 64 {
		t.Fatalf("켠 뒤 상태 = %+v", status)
	}
	szWant := fmt.Sprintf(`claude mcp add --transport http --scope user dariterm http://127.0.0.1:%d/mcp --header "Authorization: Bearer %s"`, iPort, status.M_szToken)
	if status.M_szCommand != szWant {
		t.Fatalf("등록 명령 = %s", status.M_szCommand)
	}
	// 도구별 등록 내용 (D221): claude 는 command 와 같고, gemini 는 같은 꼴의 명령, codex 는 config.toml 에 넣을 내용
	szGemini := fmt.Sprintf(`gemini mcp add --transport http --scope user dariterm http://127.0.0.1:%d/mcp --header "Authorization: Bearer %s"`, iPort, status.M_szToken)
	szCodex := fmt.Sprintf("[mcp_servers.dariterm]\nurl = \"http://127.0.0.1:%d/mcp\"\nhttp_headers = { \"Authorization\" = \"Bearer %s\" }", iPort, status.M_szToken)
	if len(status.M_mCommands) != 3 || status.M_mCommands["claude"] != szWant || status.M_mCommands["gemini"] != szGemini || status.M_mCommands["codex"] != szCodex {
		t.Fatalf("도구별 등록 내용 = %q", status.M_mCommands)
	}
	bStore, _ := os.ReadFile(filepath.Join(szDir, "store.json"))
	if strings.Contains(string(bStore), status.M_szToken) || strings.Contains(string(bStore), "mcp") {
		t.Fatal("store.json 에 AI 연결 설정이 들어갔다")
	}
	// 토큰을 다시 만들면 값이 바뀐다
	szOld := status.M_szToken
	status = mcpInvoke(t, pService, "mcp.resetToken", `[]`)
	if status.M_szToken == szOld || len(status.M_szToken) != 64 {
		t.Fatalf("토큰이 바뀌지 않았다")
	}
	// 끄면 듣기를 멈춘다(포트를 다시 쓸 수 있다)
	status = mcpInvoke(t, pService, "mcp.configure", `[{"enabled":false}]`)
	if status.M_bEnabled || status.M_bListening {
		t.Fatalf("끈 뒤 상태 = %+v", status)
	}
	ln, errListen := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", iPort))
	if errListen != nil {
		t.Fatalf("끈 뒤에도 포트가 잡혀 있다: %v", errListen)
	}
	_ = ln.Close()
}

// 켠 설정은 다음 실행 때도 그대로다(같은 토큰으로 다시 듣는다). 쓰는 중인 포트면 켜진 채 까닭을 보인다.
func TestMcpPersistAndBusyPort(t *testing.T) {
	szDir := t.TempDir()
	pFirst, errNew := NewService(szDir, nil)
	if errNew != nil {
		t.Fatal(errNew)
	}
	iPort := freePort(t)
	status := mcpInvoke(t, pFirst, "mcp.configure", fmt.Sprintf(`[{"enabled":true,"port":%d,"allSessions":true}]`, iPort))
	szToken := status.M_szToken
	if errClose := pFirst.Close(); errClose != nil {
		t.Fatal(errClose)
	}
	// 그 포트를 다른 프로그램이 쓰고 있을 때
	lnBusy, errBusy := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", iPort))
	if errBusy != nil {
		t.Fatalf("닫은 뒤에도 포트가 잡혀 있다: %v", errBusy)
	}
	pSecond, errSecond := NewService(szDir, nil)
	if errSecond != nil {
		t.Fatal(errSecond)
	}
	defer pSecond.Close()
	status = mcpInvoke(t, pSecond, "mcp.status", `[]`)
	if !status.M_bEnabled || status.M_bListening || status.M_szError == "" || status.M_szToken != szToken || !status.M_bAllSessions {
		t.Fatalf("포트가 막힌 상태 = %+v", status)
	}
	_ = lnBusy.Close()
	// 포트가 비면 다시 켜는 것으로 듣는다
	status = mcpInvoke(t, pSecond, "mcp.configure", `[{"enabled":true}]`)
	if !status.M_bListening || status.M_szError != "" || status.M_szToken != szToken {
		t.Fatalf("포트가 빈 뒤 상태 = %+v", status)
	}
}

// 실제 HTTP 로: 고른 세션만 보이고, 그 세션의 출력을 읽고, 닫으면 사라진다. 잠그면 거절한다.
func TestMcpEndToEnd(t *testing.T) {
	szDir := t.TempDir()
	pService, errNew := NewService(szDir, nil)
	if errNew != nil {
		t.Fatal(errNew)
	}
	defer pService.Close()
	status := mcpInvoke(t, pService, "mcp.configure", fmt.Sprintf(`[{"enabled":true,"port":%d}]`, freePort(t)))
	if !status.M_bListening {
		t.Fatalf("듣지 못함: %+v", status)
	}
	fnOpen := func(szTitle string) (session.Info, *chunkTransport) {
		pTr := newChunkTransport()
		info, errOpen := pService.pSessions.Open(session.OpenConfig{
			Info:   session.Info{M_szTitle: szTitle, M_szProtocol: "ssh", M_szTarget: "ops@" + szTitle + ":22", M_szState: "connecting", M_szEnv: "prod"},
			Dialer: func(func(string)) (session.Transport, error) { return pTr, nil },
		})
		if errOpen != nil {
			t.Fatal(errOpen)
		}
		return info, pTr
	}
	infoWeb, pTrWeb := fnOpen("web01")
	infoDb, pTrDb := fnOpen("db01")
	mcpWaitFor(t, "연결", func() bool {
		pWeb, _ := pService.pSessions.Get(infoWeb.M_szId)
		pDb, _ := pService.pSessions.Get(infoDb.M_szId)
		return pWeb.Snapshot().M_szState == "connected" && pDb.Snapshot().M_szState == "connected"
	})
	// 첫 줄은 앱이 터미널에 쓰는 "연결 중" 안내다 — 화면에 보이는 그대로 버퍼에 들어간다.
	pTrWeb.chData <- "$ tail app.log\r\n\x1b[31mERROR\x1b[0m out of memory\r\n$ "
	pTrDb.chData <- "db secret line\r\n"
	mcpWaitFor(t, "출력 버퍼", func() bool {
		return pService.pMcp.pBuf.Info(infoWeb.M_szId).M_iCount == 3 && pService.pMcp.pBuf.Info(infoDb.M_szId).M_iCount == 2
	})

	pClient := mcpConnect(t, status)
	// 아직 아무 세션도 허용하지 않았다
	szText, _ := mcpCall(t, pClient, "list_sessions", nil)
	if !strings.Contains(szText, "No sessions are shared") {
		t.Fatalf("허용 전 목록:\n%s", szText)
	}
	if _, errShare := pService.Router().Invoke("mcp.share", fmt.Sprintf(`[%q,true]`, infoWeb.M_szId)); errShare != nil {
		t.Fatal(errShare)
	}
	if _, errShare := pService.Router().Invoke("mcp.share", `["no-such-session",true]`); errShare == nil {
		t.Fatal("없는 세션을 허용했다")
	}
	szText, _ = mcpCall(t, pClient, "list_sessions", nil)
	if !strings.Contains(szText, "title: web01") || strings.Contains(szText, "db01") || !strings.Contains(szText, "environment: prod") {
		t.Fatalf("허용 뒤 목록:\n%s", szText)
	}
	szText, bErr := mcpCall(t, pClient, "read_output", map[string]any{"session": infoWeb.M_szId})
	if bErr || !strings.Contains(szText, "2| $ tail app.log") || !strings.Contains(szText, "3| ERROR out of memory") {
		t.Fatalf("읽기:\n%s", szText)
	}
	// 허용하지 않은 세션은 id 를 알아도 읽지 못한다
	szText, bErr = mcpCall(t, pClient, "read_output", map[string]any{"session": infoDb.M_szId})
	if !bErr || strings.Contains(szText, "secret") {
		t.Fatalf("허용하지 않은 세션을 읽었다:\n%s", szText)
	}
	szText, _ = mcpCall(t, pClient, "search_output", map[string]any{"session": "web01", "pattern": "(?i)error"})
	if !strings.Contains(szText, "1 match(es)") || !strings.Contains(szText, "3: ERROR out of memory") {
		t.Fatalf("검색:\n%s", szText)
	}
	// 상태에 허용한 세션이 실린다
	if st := mcpInvoke(t, pService, "mcp.status", `[]`); len(st.M_slShared) != 1 || st.M_slShared[0] != infoWeb.M_szId {
		t.Fatalf("shared = %v", st.M_slShared)
	}
	// 기록 파일에는 도구·세션·줄 수만 남는다
	bAudit, _ := os.ReadFile(filepath.Join(szDir, g_cszMcpAuditFile))
	if !strings.Contains(string(bAudit), "\tread_output\tweb01\t3\n") || strings.Contains(string(bAudit), "out of memory") {
		t.Fatalf("기록:\n%s", bAudit)
	}
	// 모든 세션 보이기
	mcpInvoke(t, pService, "mcp.configure", `[{"allSessions":true}]`)
	szText, _ = mcpCall(t, pClient, "list_sessions", nil)
	if !strings.Contains(szText, "title: db01") {
		t.Fatalf("모두 보이기 뒤 목록:\n%s", szText)
	}
	mcpInvoke(t, pService, "mcp.configure", `[{"allSessions":false}]`)
	// 세션을 닫으면 목록·버퍼·허용 표시에서 사라진다
	if _, errClose := pService.Router().Invoke("session.close", fmt.Sprintf(`[%q]`, infoWeb.M_szId)); errClose != nil {
		t.Fatal(errClose)
	}
	if pService.pMcp.pBuf.Info(infoWeb.M_szId).M_iCount != 0 || len(mcpInvoke(t, pService, "mcp.status", `[]`).M_slShared) != 0 {
		t.Fatal("닫은 세션의 버퍼·허용 표시가 남았다")
	}
	// 보관함을 만들고 잠그면 거절한다. 풀면 다시 된다.
	if _, errSetup := pService.Router().Invoke("vault.setup", `["correct-horse-1"]`); errSetup != nil {
		t.Fatal(errSetup)
	}
	mcpInvoke(t, pService, "mcp.configure", `[{"allSessions":true}]`)
	if _, errLock := pService.Router().Invoke("vault.lock", `[]`); errLock != nil {
		t.Fatal(errLock)
	}
	szText, bErr = mcpCall(t, pClient, "list_sessions", nil)
	if !bErr || !strings.Contains(szText, "locked") || strings.Contains(szText, "db01") {
		t.Fatalf("잠긴 상태:\n%s", szText)
	}
	if _, errUnlock := pService.Router().Invoke("vault.unlock", `["correct-horse-1"]`); errUnlock != nil {
		t.Fatal(errUnlock)
	}
	szText, bErr = mcpCall(t, pClient, "list_sessions", nil)
	if bErr || !strings.Contains(szText, "title: db01") {
		t.Fatalf("푼 뒤:\n%s", szText)
	}
	// 끄면 모은 줄을 지우고, 접속도 끊긴다
	mcpInvoke(t, pService, "mcp.configure", `[{"enabled":false}]`)
	if pService.pMcp.pBuf.Info(infoDb.M_szId).M_iCount != 0 {
		t.Fatal("끈 뒤에도 줄이 남았다")
	}
	pResp, errGet := http.Get(status.M_szUrl)
	if errGet == nil {
		_ = pResp.Body.Close()
		t.Fatal("끈 뒤에도 접속된다")
	}
}

// 저장된 서버 목록: 폴더 경로·물려받은 환경까지, 비밀값·메모·로그인 스크립트는 없다.
func TestMcpHostsNoSecrets(t *testing.T) {
	pService, errNew := NewService(t.TempDir(), nil)
	if errNew != nil {
		t.Fatal(errNew)
	}
	defer pService.Close()
	raw, _ := json.Marshal(map[string]any{
		"groups": []map[string]any{
			{"id": "g1", "parentId": nil, "name": "Prod", "env": "prod", "sort": 1},
			{"id": "g2", "parentId": "g1", "name": "Web", "sort": 2},
		},
		"hosts": []map[string]any{
			{"id": "h1", "groupId": "g2", "alias": "web01", "protocol": "ssh", "host": "10.0.0.5", "port": 22, "username": "ops",
				"credentialId": "cred-secret-id", "notes": "root pw is hunter2", "tags": []string{"nginx"},
				"loginScript": []map[string]any{{"id": "s1", "expect": "assword:", "send": "hunter2"}},
				"os":          map[string]any{"name": "Rocky 9.8", "readAt": 1}},
			{"id": "h2", "groupId": nil, "alias": "console", "protocol": "serial", "host": "", "port": 22, "tags": []string{},
				"serial": map[string]any{"path": "COM3", "baudRate": 115200}},
		},
	})
	if _, errPatch := pService.Router().Invoke("store.patch", `[`+string(raw)+`]`); errPatch != nil {
		t.Fatal(errPatch)
	}
	slHosts := pService.pMcp.Hosts()
	if len(slHosts) != 2 {
		t.Fatalf("서버 수 = %d", len(slHosts))
	}
	szAll := fmt.Sprintf("%+v", slHosts)
	if strings.Contains(szAll, "hunter2") || strings.Contains(szAll, "cred-secret-id") {
		t.Fatalf("비밀값이 나갔다: %s", szAll)
	}
	hostSerial, hostWeb := slHosts[0], slHosts[1]
	if hostWeb.M_szAlias != "web01" || hostWeb.M_szFolder != "Prod / Web" || hostWeb.M_szEnv != "prod" || hostWeb.M_szOs != "Rocky 9.8" ||
		hostWeb.M_iPort != 22 || hostWeb.M_szUsername != "ops" || len(hostWeb.M_slTags) != 1 {
		t.Fatalf("web01 = %+v", hostWeb)
	}
	if hostSerial.M_szAlias != "console" || hostSerial.M_szHost != "COM3" || hostSerial.M_iPort != 0 {
		t.Fatalf("console = %+v", hostSerial)
	}
}

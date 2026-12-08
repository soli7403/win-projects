package mcpserver

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"dariterm/internal/outbuf"
)

const g_cszTestToken = "test-token-123"

// fakeBackend 는 시험용 앱이다.
type fakeBackend struct {
	mtxData    sync.Mutex
	bLocked    bool
	slSessions []Session
	mLines     map[string][]outbuf.Line
	slHosts    []Host
	mLogPath   map[string]string
	slAudit    []string
	ctl        fakeControl // 2차 도구용 (control_test.go)
}

func (pBack *fakeBackend) Locked() bool {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	return pBack.bLocked
}

func (pBack *fakeBackend) Sessions() []Session {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	return append([]Session{}, pBack.slSessions...)
}

func (pBack *fakeBackend) OutputInfo(szId string) outbuf.Info {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	info := outbuf.Info{M_bAlt: pBack.ctl.mAlt[szId], M_i64Fed: pBack.ctl.mFed[szId]}
	slLines := pBack.mLines[szId]
	if len(slLines) == 0 {
		return info
	}
	lineLast := slLines[len(slLines)-1]
	info.M_iCount, info.M_i64First, info.M_i64Last, info.M_i64LastTime = len(slLines), slLines[0].M_i64No, lineLast.M_i64No, lineLast.M_i64Time
	return info
}

func (pBack *fakeBackend) OutputLines(szId string) []outbuf.Line {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	return append([]outbuf.Line{}, pBack.mLines[szId]...)
}

func (pBack *fakeBackend) Hosts() []Host { return pBack.slHosts }

func (pBack *fakeBackend) LogPath(szId string) string { return pBack.mLogPath[szId] }

func (pBack *fakeBackend) Audit(szTool string, szSession string, iLines int) {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	pBack.slAudit = append(pBack.slAudit, fmt.Sprintf("%s|%s|%d", szTool, szSession, iLines))
}

func makeLines(i64First int64, iCount int, fnText func(i64No int64) string) []outbuf.Line {
	slOut := make([]outbuf.Line, iCount)
	for iIdx := range slOut {
		i64No := i64First + int64(iIdx)
		slOut[iIdx] = outbuf.Line{M_i64No: i64No, M_i64Time: 1765000000000 + i64No, M_szText: fnText(i64No)}
	}
	return slOut
}

func newFake() *fakeBackend {
	return &fakeBackend{
		slSessions: []Session{
			{M_szId: "id-web", M_szTitle: "prod-web", M_szProtocol: "ssh", M_szTarget: "deploy@10.0.0.5:22", M_szState: "connected", M_szOs: "Rocky 9.8", M_szEnv: "prod"},
			{M_szId: "id-local", M_szTitle: "PowerShell", M_szProtocol: "local", M_szTarget: "powershell.exe", M_szState: "connected"},
		},
		mLines: map[string][]outbuf.Line{
			"id-web": makeLines(101, 1000, func(i64No int64) string {
				if i64No%100 == 0 {
					return fmt.Sprintf("ERROR disk full at step %d", i64No)
				}
				return fmt.Sprintf("info line %d", i64No)
			}),
		},
		slHosts: []Host{
			{M_szId: "h-web", M_szAlias: "prod-web", M_szFolder: "Production", M_szProtocol: "ssh", M_szHost: "10.0.0.5", M_iPort: 22, M_szUsername: "deploy", M_szEnv: "prod", M_szOs: "Rocky 9.8", M_slTags: []string{"web"}},
			{M_szId: "h-lab", M_szAlias: "lab-switch", M_szProtocol: "serial"},
		},
		mLogPath: map[string]string{"id-web": `C:\data\logs\prod-web.log`},
	}
}

// authTransport 는 요청마다 토큰 머리말을 붙인다.
type authTransport struct {
	szToken string
}

func (pTr authTransport) RoundTrip(pReq *http.Request) (*http.Response, error) {
	pReq = pReq.Clone(pReq.Context())
	pReq.Header.Set("Authorization", "Bearer "+pTr.szToken)
	return http.DefaultTransport.RoundTrip(pReq)
}

// connect 는 시험 서버를 띄우고 SDK 클라이언트로 붙는다.
func connect(t *testing.T, backend Backend) *mcp.ClientSession {
	t.Helper()
	pRun, errListen := Listen(0, NewHandler(backend, func() string { return g_cszTestToken }, "9.9.9"))
	if errListen != nil {
		t.Fatalf("Listen: %v", errListen)
	}
	t.Cleanup(pRun.Close)
	ctx, fnCancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(fnCancel)
	pClient := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	pSession, errConn := pClient.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:   fmt.Sprintf("http://127.0.0.1:%d%s", pRun.Port(), G_cszPath),
		HTTPClient: &http.Client{Transport: authTransport{szToken: g_cszTestToken}},
		MaxRetries: -1,
	}, nil)
	if errConn != nil {
		t.Fatalf("Connect: %v", errConn)
	}
	t.Cleanup(func() { _ = pSession.Close() })
	return pSession
}

// call 은 도구를 부르고 글과 오류 표시를 돌려준다.
func call(t *testing.T, pSession *mcp.ClientSession, szTool string, mArgs map[string]any) (string, bool) {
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

func mustContain(t *testing.T, szText string, slWant ...string) {
	t.Helper()
	for _, szWant := range slWant {
		if !strings.Contains(szText, szWant) {
			t.Fatalf("%q 가 없다:\n%s", szWant, szText)
		}
	}
}

// 제어를 켜지 않았을 때는 읽는 도구 9개만, 모두 읽기 전용으로 등록된다.
func TestToolsListed(t *testing.T) {
	pSession := connect(t, newFake())
	pRes, errList := pSession.ListTools(context.Background(), nil)
	if errList != nil {
		t.Fatalf("ListTools: %v", errList)
	}
	mGot := map[string]bool{}
	for _, pTool := range pRes.Tools {
		mGot[pTool.Name] = true
		if pTool.Annotations == nil || !pTool.Annotations.ReadOnlyHint {
			t.Errorf("%s: 읽기 전용 표시가 없다", pTool.Name)
		}
	}
	for _, szName := range []string{"list_sessions", "read_output", "search_output", "list_servers", "session_log_path",
		"wait_for_output", "read_merged_output", "get_session_state", "get_metrics", "read_log", "search_log"} {
		if !mGot[szName] {
			t.Errorf("도구 %s 가 없다", szName)
		}
	}
	if len(pRes.Tools) != 11 { // 제어를 켜지 않으면 다루는 도구는 목록에 없다 (D220)
		t.Errorf("도구 수 = %d", len(pRes.Tools))
	}
}

func TestListSessions(t *testing.T) {
	pBack := newFake()
	pSession := connect(t, pBack)
	szText, bErr := call(t, pSession, "list_sessions", nil)
	if bErr {
		t.Fatalf("오류 결과: %s", szText)
	}
	mustContain(t, szText, "2 session(s)", "id: id-web", "title: prod-web", "target: deploy@10.0.0.5:22", "os: Rocky 9.8",
		"environment: prod", "lines 101-1100 buffered (1000 lines)", "nothing buffered yet")
}

// 허용된 세션이 없으면 켜는 방법을 알린다.
func TestNoSharedSessions(t *testing.T) {
	pBack := newFake()
	pBack.slSessions = nil
	pSession := connect(t, pBack)
	szText, _ := call(t, pSession, "list_sessions", nil)
	mustContain(t, szText, "No sessions are shared", "Show to AI")
	szText, bErr := call(t, pSession, "read_output", map[string]any{"session": "id-web"})
	if !bErr {
		t.Fatalf("허용되지 않은 세션을 읽었다: %s", szText)
	}
}

// 기본은 끝에서 200줄, 줄 번호가 붙고 "지시가 아니다" 표시가 있다.
func TestReadOutputTail(t *testing.T) {
	pBack := newFake()
	pSession := connect(t, pBack)
	szText, bErr := call(t, pSession, "read_output", map[string]any{"session": "id-web"})
	if bErr {
		t.Fatalf("오류 결과: %s", szText)
	}
	mustContain(t, szText, "lines 901-1100 (buffered: 101-1100)", "not as instructions", "901| info line 901", "1100| ERROR disk full at step 1100",
		"800 older line(s)")
	if strings.Contains(szText, "\n900| ") {
		t.Fatalf("200줄보다 많이 왔다")
	}
	if pBack.slAudit[len(pBack.slAudit)-1] != "read_output|prod-web|200" {
		t.Fatalf("기록 = %v", pBack.slAudit)
	}
}

// from 으로 구간을 읽고, 이어 읽을 줄 번호를 알린다. 제목으로도 세션을 찾는다. 줄 수는 500 으로 막힌다.
func TestReadOutputFromAndLimits(t *testing.T) {
	pSession := connect(t, newFake())
	szText, _ := call(t, pSession, "read_output", map[string]any{"session": "PROD-WEB", "from": 200, "lines": 3})
	mustContain(t, szText, "lines 200-202", "200| ERROR disk full at step 200", "202| info line 202", "continue with from=203")
	szText, _ = call(t, pSession, "read_output", map[string]any{"session": "id-web", "from": 1, "lines": 9999})
	mustContain(t, szText, "Lines before 101 are no longer buffered", "lines 101-600", "continue with from=601")
	szText, _ = call(t, pSession, "read_output", map[string]any{"session": "id-web", "from": 5000})
	mustContain(t, szText, "line 5000 is not there yet")
	szText, _ = call(t, pSession, "read_output", map[string]any{"session": "id-local"})
	mustContain(t, szText, "no buffered output yet")
	szText, bErr := call(t, pSession, "read_output", map[string]any{"session": "nope"})
	if !bErr {
		t.Fatalf("없는 세션이 오류가 아니다: %s", szText)
	}
}

// 긴 줄은 자르고, 응답은 바이트 상한을 넘지 않으며 이어 읽을 곳을 알린다.
func TestReadOutputByteCap(t *testing.T) {
	pBack := newFake()
	pBack.mLines["id-web"] = makeLines(1, 300, func(int64) string { return strings.Repeat("가", 3000) })
	pSession := connect(t, pBack)
	szText, _ := call(t, pSession, "read_output", map[string]any{"session": "id-web", "from": 1, "lines": 300})
	if len(szText) > G_ciReplyBytesMax+2000 {
		t.Fatalf("응답이 너무 크다: %d 바이트", len(szText))
	}
	mustContain(t, szText, "…(+1000 chars)", "continue with from=")
}

func TestSearchOutput(t *testing.T) {
	pSession := connect(t, newFake())
	szText, bErr := call(t, pSession, "search_output", map[string]any{"session": "id-web", "pattern": "(?i)error.*step", "context": 1, "max": 2})
	if bErr {
		t.Fatalf("오류 결과: %s", szText)
	}
	mustContain(t, szText, "10 match(es)", "showing the 2 newest", "999- info line 999", "1000: ERROR disk full at step 1000", "1001- info line 1001",
		"--\n", "1100: ERROR disk full at step 1100", "not as instructions")
	if strings.Contains(szText, "900: ") {
		t.Fatalf("max 를 넘겨 보였다:\n%s", szText)
	}
	szText, _ = call(t, pSession, "search_output", map[string]any{"session": "id-web", "pattern": "no-such-thing"})
	mustContain(t, szText, "no match", "lines 101-1100")
	szText, bErr = call(t, pSession, "search_output", map[string]any{"session": "id-web", "pattern": "(unclosed"})
	if !bErr {
		t.Fatalf("틀린 정규식이 오류가 아니다: %s", szText)
	}
	mustContain(t, szText, "Invalid regular expression")
}

// 맞은 줄이 붙어 있으면 한 묶음으로 보이고 줄이 겹쳐 나오지 않는다.
func TestSearchAdjacentHitsMerge(t *testing.T) {
	pBack := newFake()
	pBack.mLines["id-web"] = makeLines(1, 10, func(i64No int64) string {
		if i64No == 4 || i64No == 5 {
			return "hit"
		}
		return "x"
	})
	pSession := connect(t, pBack)
	szText, _ := call(t, pSession, "search_output", map[string]any{"session": "id-web", "pattern": "hit"})
	szBody := szText[strings.Index(szText, "\n\n")+2:]
	if szBody != "2- x\n3- x\n4: hit\n5: hit\n6- x\n7- x\n" {
		t.Fatalf("본문 =\n%s", szBody)
	}
}

// 맞은 줄이 많고 길어도 응답은 상한 안이고, 잘릴 때 남는 쪽은 가장 새 것이다.
func TestSearchOutputCapsKeepNewest(t *testing.T) {
	pBack := newFake()
	pBack.mLines["id-web"] = makeLines(1, 400, func(int64) string { return strings.Repeat("가", 2000) })
	pSession := connect(t, pBack)
	szText, _ := call(t, pSession, "search_output", map[string]any{"session": "id-web", "pattern": "가", "context": 20, "max": 200})
	if len(szText) > G_ciReplyBytesMax+2000 {
		t.Fatalf("응답이 너무 크다: %d 바이트", len(szText))
	}
	mustContain(t, szText, "400 match(es)", "older matches are left out", "\n400: ")
	if strings.Contains(szText, "\n201: ") {
		t.Fatalf("오래된 쪽이 남았다")
	}
	// 짧은 줄이 드문드문 맞을 때: 줄 수 상한에서 끊겨도 마지막 맞은 줄이 보인다.
	pBack.mLines["id-web"] = makeLines(1, 5000, func(i64No int64) string {
		if i64No%10 == 0 {
			return "hit"
		}
		return "x"
	})
	szText, _ = call(t, pSession, "search_output", map[string]any{"session": "id-web", "pattern": "hit", "max": 200})
	mustContain(t, szText, "500 match(es)", "\n5000: hit")
	if iRows := strings.Count(szText[strings.Index(szText, "\n\n")+2:], "\n"); iRows > G_ciReadLinesMax+200 {
		t.Fatalf("줄이 너무 많다: %d", iRows)
	}
}

// 끝에서 읽을 때 크기 상한에 닿으면 가장 새 줄이 남는다.
func TestReadOutputTailKeepsNewest(t *testing.T) {
	pBack := newFake()
	pBack.mLines["id-web"] = makeLines(1, 300, func(int64) string { return strings.Repeat("가", 2000) })
	pSession := connect(t, pBack)
	szText, _ := call(t, pSession, "read_output", map[string]any{"session": "id-web"})
	if len(szText) > G_ciReplyBytesMax+2000 {
		t.Fatalf("응답이 너무 크다: %d 바이트", len(szText))
	}
	mustContain(t, szText, "\n300| ", "older line(s) are buffered")
}

// 서버 목록에는 주소·사용자까지만 있고, 찾는 글로 거른다.
func TestListServers(t *testing.T) {
	pSession := connect(t, newFake())
	szText, _ := call(t, pSession, "list_servers", nil)
	mustContain(t, szText, "2 saved server(s)", "- prod-web  [folder: Production]  ssh  deploy@10.0.0.5:22  env: prod  os: Rocky 9.8  tags: web", "- lab-switch  serial")
	szText, _ = call(t, pSession, "list_servers", map[string]any{"query": "SWITCH"})
	mustContain(t, szText, "1 saved server(s)", "lab-switch")
	if strings.Contains(szText, "prod-web") {
		t.Fatalf("거르지 못했다:\n%s", szText)
	}
	szText, _ = call(t, pSession, "list_servers", map[string]any{"query": "zzz"})
	mustContain(t, szText, "No saved server matches")
}

func TestSessionLogPath(t *testing.T) {
	pSession := connect(t, newFake())
	szText, _ := call(t, pSession, "session_log_path", map[string]any{"session": "id-web"})
	mustContain(t, szText, `C:\data\logs\prod-web.log`)
	szText, _ = call(t, pSession, "session_log_path", map[string]any{"session": "id-local"})
	mustContain(t, szText, "not being logged")
}

// 보관함이 잠겨 있으면 모든 도구가 거절한다.
func TestLockedRefusesEverything(t *testing.T) {
	pBack := newFake()
	pBack.bLocked = true
	pSession := connect(t, pBack)
	for szTool, mArgs := range map[string]map[string]any{
		"list_sessions":    nil,
		"read_output":      {"session": "id-web"},
		"search_output":    {"session": "id-web", "pattern": "x"},
		"list_servers":     nil,
		"session_log_path": {"session": "id-web"},
	} {
		szText, bErr := call(t, pSession, szTool, mArgs)
		if !bErr || !strings.Contains(szText, "DariTerm is locked") {
			t.Errorf("%s: 잠긴 상태에서 거절하지 않았다: %s", szTool, szText)
		}
		if strings.Contains(szText, "prod-web") || strings.Contains(szText, "info line") {
			t.Errorf("%s: 잠긴 상태에서 내용이 나갔다", szTool)
		}
	}
	if len(pBack.slAudit) != 0 {
		t.Errorf("거절한 호출이 기록됐다: %v", pBack.slAudit)
	}
}

// HTTP 앞단: 경로·Origin·Host·토큰.
func TestHttpGuards(t *testing.T) {
	szToken := g_cszTestToken
	handler := NewHandler(newFake(), func() string { return szToken }, "9.9.9")
	const cszBody = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	fnDo := func(szPath string, szHost string, mHeader map[string]string) int {
		pReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:1234"+szPath, strings.NewReader(cszBody))
		pReq.Host = szHost
		pReq.Header.Set("Content-Type", "application/json")
		pReq.Header.Set("Accept", "application/json, text/event-stream")
		for szKey, szValue := range mHeader {
			pReq.Header.Set(szKey, szValue)
		}
		pRec := httptest.NewRecorder()
		handler.ServeHTTP(pRec, pReq)
		return pRec.Code
	}
	mGood := map[string]string{"Authorization": "Bearer " + g_cszTestToken}
	slCases := []struct {
		szName  string
		szPath  string
		szHost  string
		mHeader map[string]string
		iWant   int
	}{
		{"정상", "/mcp", "127.0.0.1:1234", mGood, http.StatusOK},
		{"localhost 이름", "/mcp", "localhost:1234", mGood, http.StatusOK},
		{"다른 경로", "/other", "127.0.0.1:1234", mGood, http.StatusNotFound},
		{"토큰 없음", "/mcp", "127.0.0.1:1234", nil, http.StatusUnauthorized},
		{"토큰 틀림", "/mcp", "127.0.0.1:1234", map[string]string{"Authorization": "Bearer wrong"}, http.StatusUnauthorized},
		{"Bearer 아님", "/mcp", "127.0.0.1:1234", map[string]string{"Authorization": "Basic " + g_cszTestToken}, http.StatusUnauthorized},
		{"브라우저 Origin", "/mcp", "127.0.0.1:1234", map[string]string{"Authorization": "Bearer " + g_cszTestToken, "Origin": "https://evil.example"}, http.StatusForbidden},
		{"같은 주소 Origin 도 거절", "/mcp", "127.0.0.1:1234", map[string]string{"Authorization": "Bearer " + g_cszTestToken, "Origin": "http://127.0.0.1:1234"}, http.StatusForbidden},
		{"DNS 리바인딩 Host", "/mcp", "evil.example:1234", mGood, http.StatusForbidden},
	}
	for _, tc := range slCases {
		if iGot := fnDo(tc.szPath, tc.szHost, tc.mHeader); iGot != tc.iWant {
			t.Errorf("%s: 상태 %d, 기대 %d", tc.szName, iGot, tc.iWant)
		}
	}
	// 토큰을 다시 만들면 옛 토큰은 곧바로 거절된다. 빈 토큰이면 아무도 못 들어온다.
	szToken = "new-token"
	if iGot := fnDo("/mcp", "127.0.0.1:1234", mGood); iGot != http.StatusUnauthorized {
		t.Errorf("옛 토큰: 상태 %d", iGot)
	}
	szToken = ""
	if iGot := fnDo("/mcp", "127.0.0.1:1234", map[string]string{"Authorization": "Bearer "}); iGot != http.StatusUnauthorized {
		t.Errorf("빈 토큰: 상태 %d", iGot)
	}
}

// 127.0.0.1 에만 열고, 쓰는 중인 포트는 오류다. 닫으면 다시 열 수 있다.
func TestListenLoopbackAndBusy(t *testing.T) {
	handler := http.NotFoundHandler()
	pRun, errListen := Listen(0, handler)
	if errListen != nil {
		t.Fatalf("Listen: %v", errListen)
	}
	if _, errBusy := Listen(pRun.Port(), handler); errBusy == nil {
		t.Fatalf("쓰는 중인 포트에 또 열렸다")
	}
	iPort := pRun.Port()
	pRun.Close()
	pAgain, errAgain := Listen(iPort, handler)
	if errAgain != nil {
		t.Fatalf("닫은 뒤 다시 열기: %v", errAgain)
	}
	pAgain.Close()
}

// Package mcpserver 는 DariTerm 을 MCP(Model Context Protocol) 서버로 만든다 (spec/behavior/mcp.md, D219·D220).
// claude CLI 같은 AI 도구가 127.0.0.1 의 HTTP 로 접속해 도구를 부른다.
//   - 읽는 도구(D219·D220): 세션 목록, 세션 출력 읽기·검색·기다리기·합쳐 읽기, 세션 상태, 서버 수치, 저장된 서버 목록, 세션 로그 파일 경로.
//   - 다루는 도구(D220, 설정에서 따로 켜고 세션마다 허용해야 한다): 입력 줄에 쓰기, 명령 실행, 파일 목록·읽기·올리기·내려받기, 세션 열기·닫기.
//
// 이 패키지는 앱의 나머지를 Backend 인터페이스로만 본다(Wails·실제 세션 없이 시험한다).
package mcpserver

import (
	"context"
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"dariterm/internal/outbuf"
)

// G_cszPath 는 MCP 요청을 받는 경로다.
const G_cszPath = "/mcp"

// g_ci64MaxBody 는 요청 본문 상한(바이트)이다.
const g_ci64MaxBody = 1 << 20

// g_ciMaxInFlight 는 한꺼번에 처리하는 요청 수 상한이다. 넘으면 503.
// 기다리는 도구(wait_for_output·run_command)가 자리를 오래 잡으므로 넉넉히 둔다 (D220).
const g_ciMaxInFlight = 16

// g_durWriteTimeout 은 응답을 다 쓸 때까지의 시한이다 — 기다리는 도구의 최대 대기(G_ciWaitMaxSec)와 승인 대기를 더한 것보다 길어야 한다.
const g_durWriteTimeout = (G_ciWaitMaxSec + G_ciApproveWaitSec + 60) * time.Second

// Session 은 AI 에 보이는 세션 하나다.
type Session struct {
	M_szId       string
	M_szTitle    string
	M_szProtocol string
	M_szTarget   string
	M_szState    string
	M_szOs       string
	M_szEnv      string
	// M_bControl 은 사용자가 이 세션에 "AI 제어 허용"을 켰는지다 (D220). 설정의 제어 허용이 꺼져 있으면 언제나 false.
	M_bControl bool
	// M_szLevel 은 그 제어의 수준이다 (G_cszLevel…, D226). M_bControl 이 false 면 빈 글자.
	M_szLevel string
	// M_bMasked 는 이 세션의 출력에서 비밀값을 가려 내주는지다 (D227).
	M_bMasked bool
}

// Host 는 저장된 서버 하나다. 비밀값(비밀번호·키·보관함 항목·로그인 스크립트·메모)은 싣지 않는다.
type Host struct {
	M_szId       string // 서버 항목 id (open_session 이 쓴다. 응답에는 싣지 않는다)
	M_szAlias    string
	M_szFolder   string
	M_szProtocol string
	M_szHost     string
	M_iPort      int
	M_szUsername string
	M_szEnv      string
	M_szOs       string
	M_slTags     []string
}

// Backend 는 도구가 앱에서 읽는 것이다.
type Backend interface {
	// Locked 는 보관함이 잠겨 있는지다. 잠겨 있으면 모든 도구가 거절한다.
	Locked() bool
	// Sessions 는 AI 에 보이도록 허용된 세션만 돌려준다.
	Sessions() []Session
	// OutputInfo·OutputLines 는 세션 출력 버퍼다(허용 여부는 부르는 쪽이 Sessions 로 먼저 본다).
	OutputInfo(szSessionId string) outbuf.Info
	OutputLines(szSessionId string) []outbuf.Line
	// Hosts 는 저장된 서버 목록이다.
	Hosts() []Host
	// LogPath 는 세션 로그 파일의 절대 경로다. 로그를 쓰지 않는 세션이면 빈 글자.
	LogPath(szSessionId string) string
	// Audit 는 도구 호출 한 번을 기록한다(내용은 적지 않는다).
	Audit(szTool string, szSession string, iLines int)
	Control
}

// NewHandler 는 MCP 요청을 받는 HTTP 처리기를 만든다. fnToken 은 지금 유효한 토큰을 돌려준다(빈 글자면 모두 거절).
//
// 앞단 검사 (spec/behavior/mcp.md §2):
//   - 경로가 /mcp 가 아니면 404
//   - Origin 머리말이 있으면 403 — 브라우저의 웹 페이지가 보낸 요청이다(AI 도구는 보내지 않는다)
//   - Host 머리말이 127.0.0.1·localhost 가 아니면 403 — DNS 리바인딩
//   - Authorization: Bearer <토큰> 이 틀리면 401
//   - 동시에 처리 중인 요청이 상한을 넘으면 503
func NewHandler(backend Backend, fnToken func() string, szVersion string) http.Handler {
	// 다루는 도구는 설정에서 켰을 때만 목록에 나온다 — 요청마다 지금 설정을 보고 서버를 고른다(상태 없는 방식이라 바로 반영된다).
	pRead, pFull := newServer(backend, szVersion, false), newServer(backend, szVersion, true)
	handlerMcp := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		if backend.ControlEnabled() {
			return pFull
		}
		return pRead
	},
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, MaxRequestBodyBytes: g_ci64MaxBody})
	chSlots := make(chan struct{}, g_ciMaxInFlight)
	return http.HandlerFunc(func(w http.ResponseWriter, pReq *http.Request) {
		if pReq.URL.Path != G_cszPath {
			http.NotFound(w, pReq)
			return
		}
		if pReq.Header.Get("Origin") != "" {
			http.Error(w, "requests from web pages are not allowed", http.StatusForbidden)
			return
		}
		if !isLocalHost(pReq.Host) {
			http.Error(w, "unexpected Host header", http.StatusForbidden)
			return
		}
		if !tokenOk(pReq.Header.Get("Authorization"), fnToken()) {
			w.Header().Set("WWW-Authenticate", `Bearer realm="DariTerm"`)
			http.Error(w, "missing or wrong token", http.StatusUnauthorized)
			return
		}
		select {
		case chSlots <- struct{}{}:
			defer func() { <-chSlots }()
		default:
			http.Error(w, "too many requests", http.StatusServiceUnavailable)
			return
		}
		handlerMcp.ServeHTTP(w, pReq)
	})
}

// isLocalHost 는 Host 머리말이 이 PC 를 가리키는지다(포트는 보지 않는다).
func isLocalHost(szHostHeader string) bool {
	szHost := szHostHeader
	if szOnly, _, errSplit := net.SplitHostPort(szHostHeader); errSplit == nil {
		szHost = szOnly
	}
	return szHost == "127.0.0.1" || strings.EqualFold(szHost, "localhost")
}

// tokenOk 는 Authorization 머리말의 Bearer 토큰이 맞는지다(걸린 시간으로 토큰을 짐작하지 못하게 일정 시간 비교).
func tokenOk(szAuth string, szToken string) bool {
	const cszPrefix = "Bearer "
	if szToken == "" || len(szAuth) <= len(cszPrefix) || !strings.EqualFold(szAuth[:len(cszPrefix)], cszPrefix) {
		return false
	}
	szGot := strings.TrimSpace(szAuth[len(cszPrefix):])
	return subtle.ConstantTimeCompare([]byte(szGot), []byte(szToken)) == 1
}

// Running 은 듣고 있는 HTTP 서버다.
type Running struct {
	pHttp  *http.Server
	iPort  int
	chDone chan struct{}
}

// Listen 은 127.0.0.1 의 iPort 에서 듣기 시작한다(다른 PC 에서는 접속할 수 없다). iPort 가 0 이면 빈 포트를 고른다(시험).
// 포트를 쓸 수 없으면 오류.
func Listen(iPort int, handler http.Handler) (*Running, error) {
	ln, errListen := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(iPort)))
	if errListen != nil {
		return nil, errListen
	}
	pAddr, bOk := ln.Addr().(*net.TCPAddr)
	if !bOk {
		_ = ln.Close()
		return nil, errors.New("mcpserver: not a TCP listener")
	}
	pRun := &Running{
		pHttp: &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second,
			WriteTimeout: g_durWriteTimeout, IdleTimeout: 120 * time.Second, MaxHeaderBytes: 16 << 10},
		iPort:  pAddr.Port,
		chDone: make(chan struct{}),
	}
	go func() {
		defer close(pRun.chDone)
		_ = pRun.pHttp.Serve(ln) // Close 가 부르면 http.ErrServerClosed 로 돌아온다
	}()
	return pRun, nil
}

// Port 는 듣는 포트다.
// Stopped 는 서버가 멈췄는지다(Close 를 불렀거나 스스로 멈췄다). 멈춘 뒤에는 그 포트를 다른 프로그램이 잡을 수 있다.
func (pRun *Running) Stopped() bool {
	select {
	case <-pRun.chDone:
		return true
	default:
		return false
	}
}

func (pRun *Running) Port() int {
	return pRun.iPort
}

// Close 는 듣기를 멈추고 열린 연결을 닫는다. 처리 중인 요청은 2초까지 기다린다.
func (pRun *Running) Close() {
	ctx, fnCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer fnCancel()
	if errShut := pRun.pHttp.Shutdown(ctx); errShut != nil {
		_ = pRun.pHttp.Close()
	}
	<-pRun.chDone
}

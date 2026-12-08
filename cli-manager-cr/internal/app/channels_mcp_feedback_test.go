package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dariterm/internal/mcpserver"
	"dariterm/internal/outbuf"
	"dariterm/internal/session"
)

// AI 연결 — 사용 쪽 의견 반영(D223~D228) 시험: 제어 수준·환경별 기본값, 비밀값 가리기, 지난 출력 채워 넣기, 중단·전송의 승인.

// 제어 수준: 환경별 기본값으로 시작하고, 메뉴에서 바꿀 수 있고, 제어를 끄면 사라진다. "입력 줄에만" 수준은 실행을 거절한다.
func TestMcpLevels(t *testing.T) {
	pService, pAsk, status := mcpControlSetup(t)
	if status.M_mEnvLevels["prod"] != mcpserver.G_cszLevelAsk || len(status.M_mEnvLevels) != len(g_slMcpEnvs) {
		t.Fatalf("기본 환경별 수준 = %v", status.M_mEnvLevels)
	}
	status = mcpInvoke(t, pService, "mcp.configure", `[{"envLevels":{"prod":"type","perf":"query"}}]`)
	if status.M_mEnvLevels["prod"] != "type" || status.M_mEnvLevels["perf"] != "query" || status.M_mEnvLevels["dev"] != "ask" {
		t.Fatalf("환경별 수준 = %v", status.M_mEnvLevels)
	}
	for _, szBad := range []string{`[{"envLevels":{"prod":"all"}}]`, `[{"envLevels":{"moon":"ask"}}]`} {
		if _, errBad := pService.Router().Invoke("mcp.configure", szBad); errBad == nil {
			t.Fatalf("받으면 안 되는 값: %s", szBad)
		}
	}
	infoProd, pTrProd := mcpOpenShell(t, pService, session.Info{M_szTitle: "prod01", M_szProtocol: "telnet", M_szTarget: "prod01:23", M_szEnv: "prod"})
	infoDev, _ := mcpOpenShell(t, pService, session.Info{M_szTitle: "dev01", M_szProtocol: "telnet", M_szTarget: "dev01:23", M_szEnv: "dev"})
	infoNone, _ := mcpOpenShell(t, pService, session.Info{M_szTitle: "misc", M_szProtocol: "telnet", M_szTarget: "misc:23"})
	for _, szId := range []string{infoProd.M_szId, infoDev.M_szId, infoNone.M_szId} {
		if _, errCtl := pService.Router().Invoke("mcp.control", fmt.Sprintf(`[%q,true]`, szId)); errCtl != nil {
			t.Fatal(errCtl)
		}
	}
	status = mcpInvoke(t, pService, "mcp.status", "[]")
	if status.M_mLevels[infoProd.M_szId] != "type" || status.M_mLevels[infoDev.M_szId] != "ask" || status.M_mLevels[infoNone.M_szId] != "ask" {
		t.Fatalf("세션 수준 = %v", status.M_mLevels)
	}
	// 수준을 바꾼다. 수준을 주지 않고 다시 켜면 지금 수준 그대로다. 모르는 수준은 거절.
	if _, errCtl := pService.Router().Invoke("mcp.control", fmt.Sprintf(`[%q,true,"query"]`, infoDev.M_szId)); errCtl != nil {
		t.Fatal(errCtl)
	}
	if _, errCtl := pService.Router().Invoke("mcp.control", fmt.Sprintf(`[%q,true]`, infoDev.M_szId)); errCtl != nil {
		t.Fatal(errCtl)
	}
	if _, errCtl := pService.Router().Invoke("mcp.control", fmt.Sprintf(`[%q,true,"root"]`, infoDev.M_szId)); errCtl == nil {
		t.Fatal("모르는 수준을 받았다")
	}
	if status = mcpInvoke(t, pService, "mcp.status", "[]"); status.M_mLevels[infoDev.M_szId] != "query" {
		t.Fatalf("세션 수준 = %v", status.M_mLevels)
	}
	// "입력 줄에만" 수준의 운영 세션: 실행은 거절, 입력 줄에 쓰기는 된다(이 세션은 프롬프트인지 알 수 없어 묻는다).
	pClient := mcpConnect(t, status)
	szText, bErr := mcpCall(t, pClient, "run_command", map[string]any{"session": "prod01", "command": "ls"})
	if !bErr || !strings.Contains(szText, "control level 'type'") || len(pTrProd.got()) != 0 || len(pAsk.asked()) != 0 {
		t.Fatalf("거절해야 한다: %s / 받은 입력 %q / 물음 %v", szText, pTrProd.got(), pAsk.asked())
	}
	pAsk.setAnswer(func(map[string]any) string { return `{"ok":true}` })
	if szText, bErr = mcpCall(t, pClient, "type_text", map[string]any{"session": "prod01", "text": "ls -l"}); bErr {
		t.Fatal(szText)
	}
	if slGot := pTrProd.got(); len(slGot) != 1 || slGot[0] != "ls -l" {
		t.Fatalf("받은 입력 = %q", slGot)
	}
	szText, _ = mcpCall(t, pClient, "list_sessions", nil)
	if !strings.Contains(szText, "level 'type'") || !strings.Contains(szText, "level 'query'") || !strings.Contains(szText, "buffer_capacity: 5000") ||
		!strings.Contains(szText, "secret_masking: on") {
		t.Fatalf("목록:\n%s", szText)
	}
	// 환경별 수준은 mcp.json 에 남고, 제어를 끄면 세션 수준은 사라진다.
	bFile, _ := os.ReadFile(filepath.Join(pService.szDataDir, g_cszMcpFile))
	if !strings.Contains(string(bFile), `"envLevel"`) || !strings.Contains(string(bFile), `"prod": "type"`) {
		t.Fatalf("mcp.json:\n%s", bFile)
	}
	if status = mcpInvoke(t, pService, "mcp.configure", `[{"control":false}]`); len(status.M_mLevels) != 0 {
		t.Fatalf("제어를 껐는데 수준이 남았다: %v", status.M_mLevels)
	}
}

// 비밀값 가리기: 읽기·찾기 모두 가린 글을 본다. 끄면 그대로, 사용자 패턴도 쓴다.
func TestMcpMask(t *testing.T) {
	pService, _, status := mcpControlSetup(t)
	if !status.M_bMask {
		t.Fatal("기본은 가리기 켜짐이어야 한다")
	}
	info, pTr := mcpOpenShell(t, pService, session.Info{M_szTitle: "dev01", M_szProtocol: "telnet", M_szTarget: "dev01:23", M_szEnv: "dev"})
	if _, errShare := pService.Router().Invoke("mcp.share", fmt.Sprintf(`[%q,true]`, info.M_szId)); errShare != nil {
		t.Fatal(errShare)
	}
	pTr.chData <- "$ cat app.env\r\nDB_PASSWORD=hunter2\r\nticket CUST-123456\r\n-----BEGIN OPENSSH PRIVATE KEY-----\r\nb3BlbnNzaC1rZXk\r\n-----END OPENSSH PRIVATE KEY-----\r\ndone\r\n"
	mcpWaitFor(t, "출력", func() bool { return pService.pMcp.pBuf.Info(info.M_szId).M_iCount >= 7 })
	pClient := mcpConnect(t, status)
	szText, _ := mcpCall(t, pClient, "read_output", map[string]any{"session": "dev01"})
	if strings.Contains(szText, "hunter2") || strings.Contains(szText, "b3BlbnNzaC1rZXk") || !strings.Contains(szText, "DB_PASSWORD=***") ||
		!strings.Contains(szText, "[private key line hidden]") || !strings.Contains(szText, "CUST-123456") || !strings.Contains(szText, "| done") {
		t.Fatalf("가린 출력:\n%s", szText)
	}
	if szText, _ = mcpCall(t, pClient, "search_output", map[string]any{"session": "dev01", "pattern": "hunter"}); !strings.Contains(szText, "no match") {
		t.Fatalf("가린 글과 견줘야 한다:\n%s", szText)
	}
	// 사용자 패턴. 읽을 수 없는 패턴은 쓰지 않고 알린다.
	status = mcpInvoke(t, pService, "mcp.configure", `[{"maskPatterns":["CUST-\\d{6}","("]}]`)
	if len(status.M_slMaskPats) != 2 || len(status.M_slMaskBad) != 1 || status.M_slMaskBad[0] != "(" {
		t.Fatalf("패턴 = %v / 못 읽는 것 = %v", status.M_slMaskPats, status.M_slMaskBad)
	}
	if szText, _ = mcpCall(t, pClient, "read_output", map[string]any{"session": "dev01"}); !strings.Contains(szText, "ticket ***") {
		t.Fatalf("사용자 패턴:\n%s", szText)
	}
	// 끄면 그대로 보인다(이미 모은 줄에도 곧바로).
	if status = mcpInvoke(t, pService, "mcp.configure", `[{"mask":false}]`); status.M_bMask {
		t.Fatal("꺼지지 않았다")
	}
	if szText, _ = mcpCall(t, pClient, "read_output", map[string]any{"session": "dev01"}); !strings.Contains(szText, "hunter2") || strings.Contains(szText, "secret_masking") {
		t.Fatalf("끈 뒤:\n%s", szText)
	}
}

// 지난 출력 채워 넣기: 세션마다 한 번, 이미 모은 줄 앞에 들어간다.
func TestMcpSeed(t *testing.T) {
	pService, _, status := mcpControlSetup(t)
	info, pTr := mcpOpenShell(t, pService, session.Info{M_szTitle: "dev01", M_szProtocol: "telnet", M_szTarget: "dev01:23", M_szEnv: "dev"})
	if _, errShare := pService.Router().Invoke("mcp.share", fmt.Sprintf(`[%q,true]`, info.M_szId)); errShare != nil {
		t.Fatal(errShare)
	}
	// 접속 안내 한 줄("● … 연결 중...")이 이미 모여 있다. 채우기 전에는 버퍼를 읽지 않는다(읽어 간 뒤에는 줄 번호를 밀지 않는다).
	szOut, errSeed := pService.Router().Invoke("mcp.seed", fmt.Sprintf(`[%q,["old one","old\ttwo \u001b[0m","token=abc123"]]`, info.M_szId))
	if errSeed != nil || szOut != "true" {
		t.Fatalf("seed = %s, %v", szOut, errSeed)
	}
	pTr.chData <- "live line\r\n"
	mcpWaitFor(t, "출력", func() bool { return pService.pMcp.pBuf.Info(info.M_szId).M_iCount >= 6 })
	if szOut, _ = pService.Router().Invoke("mcp.seed", fmt.Sprintf(`[%q,["again"]]`, info.M_szId)); szOut != "false" {
		t.Fatalf("두 번째 seed = %s", szOut)
	}
	if _, errSeed = pService.Router().Invoke("mcp.seed", `["no-such-session",["x"]]`); errSeed == nil {
		t.Fatal("없는 세션에 채웠다")
	}
	pClient := mcpConnect(t, status)
	szText, _ := mcpCall(t, pClient, "read_output", map[string]any{"session": "dev01"})
	for _, szWant := range []string{"1| old one", "2| old two [0m", "3| token=***", "4| " + outbuf.G_cszSeedMark, "6| live line"} {
		if !strings.Contains(szText, szWant) {
			t.Fatalf("%q 가 없다:\n%s", szWant, szText)
		}
	}
	if szText, _ = mcpCall(t, pClient, "list_sessions", nil); !strings.Contains(szText, "scrollback_copied: 3 line(s)") {
		t.Fatalf("목록:\n%s", szText)
	}
}

// 중단(Ctrl+C)은 AI 가 띄운 명령이면 운영 환경 세션에서만 묻고(그 밖에는 언제나 묻는다), 세션 간 전송은 "실행 전에 묻기"를 꺼도 언제나 묻는다.
func TestMcpInterruptAndTransferApprove(t *testing.T) {
	pService, pAsk, status := mcpControlSetup(t)
	infoDev, pTrDev := mcpOpenShell(t, pService, session.Info{M_szTitle: "dev01", M_szProtocol: "telnet", M_szTarget: "dev01:23", M_szEnv: "dev"})
	infoProd, pTrProd := mcpOpenShell(t, pService, session.Info{M_szTitle: "prod01", M_szProtocol: "telnet", M_szTarget: "prod01:23", M_szEnv: "prod"})
	for _, szId := range []string{infoDev.M_szId, infoProd.M_szId} {
		if _, errCtl := pService.Router().Invoke("mcp.control", fmt.Sprintf(`[%q,true]`, szId)); errCtl != nil {
			t.Fatal(errCtl)
		}
	}
	pClient := mcpConnect(t, status)
	// AI 가 띄운 명령을 멈추는 것(M_bOwnJob)은 개발 세션에서 묻지 않는다.
	fnOwn := func(info session.Info, szEnv string) mcpserver.Decision {
		return pService.pMcp.Approve(context.Background(), mcpserver.Approval{M_szAction: mcpserver.G_cszActionInterrupt, M_szSessionId: info.M_szId,
			M_szTitle: info.M_szTitle, M_szEnv: szEnv, M_szDetail: "Ctrl+C", M_bNoRemember: true, M_bOwnJob: true})
	}
	if decision := fnOwn(infoDev, "dev"); decision != mcpserver.G_ciDecisionOwnJob || len(pAsk.asked()) != 0 {
		t.Fatalf("AI 가 띄운 명령의 중단은 묻지 않는다: %v / %v", decision, pAsk.asked())
	}
	pAsk.setAnswer(func(map[string]any) string { return `{"ok":false}` })
	// 운영 세션에서는 그래도 묻는다.
	if decision := fnOwn(infoProd, "prod"); decision != mcpserver.G_ciDecisionDenied || len(pAsk.asked()) != 1 || pAsk.asked()[0]["env"] != "prod" {
		t.Fatalf("운영 세션의 중단은 묻는다: %v / %v", decision, pAsk.asked())
	}
	// 누가 띄웠는지 모르는 것(사용자의 프로그램일 수 있다)은 개발 세션이어도, 수준이 auto 여도 묻는다.
	if _, errLv := pService.Router().Invoke("mcp.control", fmt.Sprintf(`[%q,true,"auto"]`, infoDev.M_szId)); errLv != nil {
		t.Fatal(errLv)
	}
	szText, bErr := mcpCall(t, pClient, "interrupt", map[string]any{"session": "dev01"})
	slAsked := pAsk.asked()
	if !bErr || len(slAsked) != 2 || slAsked[1]["action"] != "interrupt" || len(pTrDev.got()) != 0 || len(pTrProd.got()) != 0 {
		t.Fatalf("거절했는데 보냈다: %s / %v / 받은 입력 %q", szText, slAsked, pTrDev.got())
	}
	// 세션 간 전송: 묻기를 꺼도 묻는다.
	decision := pService.pMcp.Approve(context.Background(), mcpserver.Approval{M_szAction: mcpserver.G_cszActionTransfer, M_szSessionId: infoDev.M_szId,
		M_szTitle: "a → b", M_szEnv: "dev", M_szDetail: "/a\n→ /b", M_bNoRemember: true})
	if decision != mcpserver.G_ciDecisionDenied || len(pAsk.asked()) != 3 || pAsk.asked()[2]["action"] != "transfer" || pAsk.asked()[2]["canRemember"] != false {
		t.Fatalf("전송 승인 = %v / %v", decision, pAsk.asked())
	}
	// 로컬 터미널은 세션 간 전송에 끼지 못한다.
	infoLocal, _ := mcpOpenShell(t, pService, session.Info{M_szTitle: "pc", M_szProtocol: "local", M_szTarget: "cmd.exe"})
	if _, errMove := pService.pMcp.Transfer(infoLocal.M_szId, []string{"/a"}, infoDev.M_szId, "/b"); errMove == nil {
		t.Fatal("로컬 터미널에서 보냈다")
	}
}

// 묻기는 세션의 제어 수준이 정한다 (D229): ask·query 는 쓰기 명령·전송·닫기를 모두 묻고, auto 만 위험한 것만 묻는다.
func TestMcpLevelDecidesAsking(t *testing.T) {
	pService, pAsk, _ := mcpControlSetup(t)
	infoDev, _ := mcpOpenShell(t, pService, session.Info{M_szTitle: "dev01", M_szProtocol: "telnet", M_szTarget: "dev01:23", M_szEnv: "dev"})
	fnLevel := func(szLevel string) {
		t.Helper()
		if _, errCtl := pService.Router().Invoke("mcp.control", fmt.Sprintf(`[%q,true,%q]`, infoDev.M_szId, szLevel)); errCtl != nil {
			t.Fatal(errCtl)
		}
	}
	fnAsk := func(szAction string, szDetail string) mcpserver.Decision {
		return pService.pMcp.Approve(context.Background(), mcpserver.Approval{M_szAction: szAction, M_szSessionId: infoDev.M_szId,
			M_szTitle: "dev01", M_szEnv: "dev", M_szDetail: szDetail})
	}
	pAsk.setAnswer(func(map[string]any) string { return `{"ok":true}` })
	iAsked := 0
	for _, szLevel := range []string{"ask", "query"} {
		fnLevel(szLevel)
		for _, szAction := range []string{mcpserver.G_cszActionRun, mcpserver.G_cszActionDownload, mcpserver.G_cszActionUpload, mcpserver.G_cszActionClose, mcpserver.G_cszActionRead} {
			iAsked++
			if decision := fnAsk(szAction, "touch /tmp/x"); decision != mcpserver.G_ciDecisionApproved || len(pAsk.asked()) != iAsked {
				t.Fatalf("수준 %s 의 %s 는 물어야 한다: %v / 물은 수 %d", szLevel, szAction, decision, len(pAsk.asked()))
			}
		}
	}
	fnLevel("auto")
	if decision := fnAsk(mcpserver.G_cszActionRun, "touch /tmp/x"); decision != mcpserver.G_ciDecisionLevel || len(pAsk.asked()) != iAsked {
		t.Fatalf("수준 auto 는 묻지 않고 까닭을 알린다: %v", decision)
	}
	// auto 여도 위험 명령은 묻는다.
	if decision := pService.pMcp.Approve(context.Background(), mcpserver.Approval{M_szAction: mcpserver.G_cszActionRun, M_szSessionId: infoDev.M_szId,
		M_szTitle: "dev01", M_szEnv: "dev", M_szDetail: "rm -rf /tmp/x", M_bDanger: true}); decision != mcpserver.G_ciDecisionApproved || len(pAsk.asked()) != iAsked+1 {
		t.Fatalf("auto 의 위험 명령은 묻는다: %v", decision)
	}
}

// 옛 설정 "실행 전에 묻기 끔"(noConfirm)은 수준을 정하지 않은 환경만 auto 로 옮기고, 고른 수준은 그대로 둔다 (D229).
func TestMcpMigrateNoConfirm(t *testing.T) {
	cfg := mcpConfig{M_bNoConfirm: true, M_mEnvLevel: map[string]string{"dev": "query"}}
	migrateMcpNoConfirm(&cfg)
	if cfg.M_bNoConfirm || cfg.M_mEnvLevel["dev"] != "query" || cfg.M_mEnvLevel["prod"] != "auto" || cfg.M_mEnvLevel["none"] != "auto" {
		t.Fatalf("옮긴 뒤 = %+v", cfg)
	}
	cfgKeep := mcpConfig{}
	migrateMcpNoConfirm(&cfgKeep)
	if len(cfgKeep.M_mEnvLevel) != 0 {
		t.Fatalf("끄지 않았던 설정은 그대로여야 한다: %+v", cfgKeep)
	}
}

// `. 파일`(source)은 명령 자리에 있을 때만 위험으로 본다 — 인자로 쓴 `.` 은 아니다 (D231).
func TestMcpDangerDotSource(t *testing.T) {
	pService, _, _ := mcpControlSetup(t)
	for szCommand, bWant := range map[string]bool{
		"grep -c . /etc/hostname && tail -1 /etc/hostname": false, "ls -la . /tmp": false, "find . -name x": false,
		". ./env.sh": true, "cd /tmp && . ./env.sh": true, "ls; . x.sh": true, "source ./env.sh": true, "bash x.sh": true,
	} {
		if bGot := pService.pMcp.Dangerous(szCommand); bGot != bWant {
			t.Errorf("Dangerous(%q) = %v", szCommand, bGot)
		}
	}
}

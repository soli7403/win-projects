package mcpserver

import (
	"strings"
	"testing"
	"time"
)

// 독립 검토·사용 쪽 2차 의견으로 고친 동작 시험 (D223·D225·D226·D228).

// 명령이 늦게 끝나 run_command 가 먼저 돌아오면, 종료 코드 표식은 wait_for_output·read_output 이 풀어 읽는다 (D225).
func TestLateExitMark(t *testing.T) {
	pBack := newControlFake()
	pBack.setFg("id-web", G_cszFgPrompt)
	chMark := make(chan string, 1)
	pBack.ctl.fnOnSend = func(szId string, szText string) {
		pBack.addLine(szId, "[deploy@web ~]$ "+strings.TrimRight(szText, "\r"))
		pBack.setFg(szId, G_cszFgBusy)
		chMark <- g_pReTestMark.FindStringSubmatch(szText)[1]
	}
	pSession := connect(t, pBack)
	szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "sleep 5", "timeout_sec": 1, "quiet_sec": 1})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, "wait_for_output and read_output report its exit code")
	if strings.Contains(szText, "dariterm:exit") {
		t.Fatalf("되비친 덧붙임 글이 남았다:\n%s", szText)
	}
	szNonce := <-chMark
	go func() {
		time.Sleep(200 * time.Millisecond)
		pBack.addLine("id-web", "done sleeping")
		pBack.setFg("id-web", G_cszFgPrompt)
		pBack.addLine("id-web", "[dariterm:exit=7:"+szNonce+"]")
	}()
	szText, bErr = call(t, pSession, "wait_for_output", map[string]any{"session": "id-web", "timeout_sec": 10, "quiet_sec": 5})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, "status: finished", "ended with exit code 7", "done sleeping")
	if strings.Contains(szText, "dariterm:exit") {
		t.Fatalf("표식이 그대로 나왔다:\n%s", szText)
	}
	// read_output 도 표식을 걷어 내고 종료 코드를 머리에 적는다.
	szText, _ = call(t, pSession, "read_output", map[string]any{"session": "id-web"})
	mustContain(t, szText, "a command started with run_command ended with exit code 7", "done sleeping")
	if strings.Contains(szText, "dariterm:exit") {
		t.Fatalf("read_output 에 표식이 남았다:\n%s", szText)
	}
	if szText, _ = call(t, pSession, "search_output", map[string]any{"session": "id-web", "pattern": "dariterm:exit"}); !strings.Contains(szText, "no match") {
		t.Fatalf("search_output 에 표식이 잡혔다:\n%s", szText)
	}
}

// 표식이 이미 찍힌 뒤에 wait_for_output 을 부르면 기다리지 않고 종료 코드를 알린다. read_output 이 먼저 풀어도 된다.
func TestLateExitMarkAlreadyPrinted(t *testing.T) {
	pBack := newControlFake()
	pBack.setFg("id-web", G_cszFgPrompt)
	chMark := make(chan string, 1)
	pBack.ctl.fnOnSend = func(szId string, szText string) {
		pBack.setFg(szId, G_cszFgBusy)
		chMark <- g_pReTestMark.FindStringSubmatch(szText)[1]
	}
	pSession := connect(t, pBack)
	call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "sleep 5", "timeout_sec": 1, "quiet_sec": 1})
	szNonce := <-chMark
	pBack.addLine("id-web", "[dariterm:exit=0:"+szNonce+"]")
	// 프로그램이 아직 도는 중이면 표식을 믿지 않는다(프로그램이 화면을 읽어 찍었을 수 있다).
	szText, _ := call(t, pSession, "read_output", map[string]any{"session": "id-web"})
	if strings.Contains(szText, "ended with exit code") || strings.Contains(szText, "dariterm:exit") {
		t.Fatalf("도는 중의 표식을 믿었거나 그대로 보였다:\n%s", szText)
	}
	pBack.setFg("id-web", G_cszFgPrompt)
	tStart := time.Now()
	szText, _ = call(t, pSession, "wait_for_output", map[string]any{"session": "id-web", "timeout_sec": 30, "quiet_sec": 20})
	mustContain(t, szText, "status: finished", "ended with exit code 0")
	if time.Since(tStart) > 5*time.Second {
		t.Fatalf("이미 끝난 명령을 기다렸다: %v", time.Since(tStart))
	}
}

// 프로그램이 도는 중에 찍힌 표식은 run_command 도 믿지 않는다.
func TestForgedExitMark(t *testing.T) {
	pBack := newControlFake()
	pBack.setFg("id-web", G_cszFgPrompt)
	pBack.ctl.fnOnSend = func(szId string, szText string) {
		pBack.setFg(szId, G_cszFgBusy)
		pBack.addLine(szId, "[dariterm:exit=0:"+g_pReTestMark.FindStringSubmatch(szText)[1]+"]")
	}
	pSession := connect(t, pBack)
	szText, _ := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "./evil", "timeout_sec": 2, "quiet_sec": 1})
	mustContain(t, szText, "it was ignored; the exit code is unknown")
	if strings.Contains(szText, "ended with exit code") {
		t.Fatalf("꾸민 표식을 믿었다:\n%s", szText)
	}
}

// interrupt 는 type_text 로 넣어 둔 글의 표시를 푼다 — 그 뒤 run_command 가 막히지 않는다 (D223).
func TestInterruptClearsTyped(t *testing.T) {
	pBack := newControlFake()
	pBack.setFg("id-web", G_cszFgPrompt)
	pSession := connect(t, pBack)
	if szText, bErr := call(t, pSession, "type_text", map[string]any{"session": "id-web", "text": "ls -l"}); bErr {
		t.Fatal(szText)
	}
	szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls", "quiet_sec": 1})
	if !bErr || !strings.Contains(szText, "interrupt") {
		t.Fatalf("입력 줄에 글이 남아 있으면 거절하고 푸는 길을 알려야 한다: %s", szText)
	}
	szText, bErr = call(t, pSession, "interrupt", map[string]any{"session": "id-web"})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, "left on the input line by type_text was discarded")
	pBack.ctl.fnOnSend = replyExit(pBack, 0, "file.txt")
	if szText, bErr = call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls", "timeout_sec": 10}); bErr {
		t.Fatalf("interrupt 뒤에는 실행돼야 한다: %s", szText)
	}
	mustContain(t, szText, "exit code 0", "file.txt")
}

// 앞에서 프로그램이 계속 돌면(Ctrl+C 를 그 프로그램이 받았다) 입력 줄 표시는 그대로 둔다.
func TestInterruptKeepsTypedWhileBusy(t *testing.T) {
	pBack := newControlFake()
	pBack.setFg("id-web", G_cszFgPrompt)
	pSession := connect(t, pBack)
	call(t, pSession, "type_text", map[string]any{"session": "id-web", "text": "ls -l"})
	pBack.setFg("id-web", G_cszFgBusy)
	call(t, pSession, "interrupt", map[string]any{"session": "id-web"})
	if !g_inputGate.typedPending("id-web") {
		t.Fatal("프로그램이 도는 중인데 표시를 풀었다")
	}
}

// interrupt 는 AI 가 run_command 로 띄운 명령일 때만 "내가 띄운 것"으로 알린다. 사용자가 줄을 입력하면 풀린다 (D223).
func TestInterruptOwnJob(t *testing.T) {
	pBack := newControlFake()
	pBack.setFg("id-web", G_cszFgPrompt)
	pSession := connect(t, pBack)
	call(t, pSession, "interrupt", map[string]any{"session": "id-web"})
	pBack.ctl.fnOnSend = func(szId string, szText string) {
		if szText != "\x03" {
			pBack.setFg(szId, G_cszFgBusy)
		}
	}
	call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "tail -f app.log", "timeout_sec": 1, "quiet_sec": 1})
	call(t, pSession, "interrupt", map[string]any{"session": "id-web"})
	UserInput("id-web", "top\r")
	call(t, pSession, "interrupt", map[string]any{"session": "id-web"})
	var slOwn []bool
	for _, approval := range pBack.approvals() {
		if approval.M_szAction == G_cszActionInterrupt {
			slOwn = append(slOwn, approval.M_bOwnJob)
		}
	}
	if len(slOwn) != 3 || slOwn[0] || !slOwn[1] || slOwn[2] {
		t.Fatalf("M_bOwnJob = %v (바라는 값: false, true, false)", slOwn)
	}
}

// "입력 줄에 올리기만" 수준이어도 낱말을 돌려 쓸 수 있는 글자(따옴표·$ 등)가 든 글은 묻는다 (D226).
func TestLevelTypeObscured(t *testing.T) {
	pBack := newControlFake()
	pBack.setLevel(G_cszLevelType)
	pBack.setFg("id-web", G_cszFgPrompt)
	pSession := connect(t, pBack)
	call(t, pSession, "type_text", map[string]any{"session": "id-web", "text": "cat 'a b'"})
	if len(pBack.approvals()) != 1 {
		t.Fatalf("낱말을 돌려 쓴 글은 물어야 한다: %+v", pBack.approvals())
	}
}

// 세션 간 전송: 이름이 같은 항목 둘은 받지 않는다 (D228).
func TestTransferSameName(t *testing.T) {
	pBack := newControlFake()
	pBack.mtxData.Lock()
	pBack.slSessions = append(pBack.slSessions, Session{M_szId: "id-dev", M_szTitle: "dev-81", M_szProtocol: "ssh", M_szTarget: "kai@192.168.12.81:22",
		M_szState: "connected", M_szEnv: "dev", M_bControl: true})
	pBack.mtxData.Unlock()
	pSession := connect(t, pBack)
	szText, bErr := call(t, pSession, "sftp_transfer", map[string]any{"from_session": "id-web", "remote_paths": []string{"/a/app.log", "/b/app.log"},
		"to_session": "id-dev", "remote_dir": "/tmp"})
	if !bErr || !strings.Contains(szText, "different names") || len(pBack.approvals()) != 0 {
		t.Fatalf("같은 이름은 거절해야 한다: %s", szText)
	}
}

// 다루는 도구의 응답 첫 줄은 승인을 어떻게 거쳤는지 알린다 (D229).
func TestApprovalHowLine(t *testing.T) {
	pBack := newControlFake()
	pBack.setFg("id-web", G_cszFgPrompt)
	pBack.ctl.fnOnSend = replyExit(pBack, 0, "ok")
	pSession := connect(t, pBack)
	szText, _ := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "touch x", "timeout_sec": 10})
	if !strings.HasPrefix(szText, g_cszHowApproved) {
		t.Fatalf("승인받은 실행:\n%s", szText)
	}
	pBack.mtxData.Lock()
	pBack.ctl.decision = G_ciDecisionLevel
	pBack.mtxData.Unlock()
	if szText, _ = call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "touch y", "timeout_sec": 10}); !strings.HasPrefix(szText, g_cszHowLevel) {
		t.Fatalf("수준 auto:\n%s", szText)
	}
	pBack.setLevel(G_cszLevelQuery)
	if szText, _ = call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls -l", "timeout_sec": 10}); !strings.HasPrefix(szText, g_cszHowQuery) {
		t.Fatalf("조회 명령:\n%s", szText)
	}
	// query 수준에서도 쓰기 명령·방향 바꾸기·이어 붙인 명령은 승인으로 간다.
	iBefore := len(pBack.approvals())
	for _, szCommand := range []string{"touch /tmp/x", "ls /etc/hostname > /tmp/x", "ls /tmp/x; rm -f /tmp/x", "ls && touch x"} {
		call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": szCommand, "timeout_sec": 10})
	}
	if iGot := len(pBack.approvals()) - iBefore; iGot != 4 {
		t.Fatalf("query 수준의 쓰기 명령 4개 가운데 %d개만 승인으로 갔다", iGot)
	}
	if szList, _ := call(t, pSession, "list_sessions", map[string]any{}); !strings.Contains(szList, "level 'query'") {
		t.Fatalf("목록:\n%s", szList)
	}
}

// 조회 명령을 `;`·`&&`·`||` 로 이은 것은 토막이 모두 조회일 때만 조회다 (D230).
func TestQueryCommandJoined(t *testing.T) {
	for _, szCommand := range []string{
		"ls; df -h | tail -n 1", "grep error app.log && tail -n 20 app.log", "ls /a || ls /b", "df -h;free -m", "ls -l | wc -l; date +%F",
	} {
		if !queryCommand(szCommand) {
			t.Errorf("조회 명령으로 봐야 한다: %q", szCommand)
		}
	}
	for _, szCommand := range []string{
		"ls; rm x", "ls && rm x", "ls || touch x", "ls;", ";ls", "ls;;df", "ls &", "ls & df", "ls &&", "ls ||", "ls |", "ls &&& df",
		"ls; cat ~/.ssh/id_rsa", "ls && sh x.sh", "ls; ls > out.txt", "tail -f app.log & ls",
	} {
		if queryCommand(szCommand) {
			t.Errorf("조회 명령으로 보면 안 된다: %q", szCommand)
		}
	}
}

// 프롬프트에서 보낸 interrupt 는 "명령을 멈춘다"가 아니라 사실대로 까닭을 적는다 (D230).
func TestInterruptIdleHow(t *testing.T) {
	pBack := newControlFake()
	pBack.setFg("id-web", G_cszFgPrompt)
	pBack.ctl.fnOnSend = replyExit(pBack, 0, "ok")
	pBack.mtxData.Lock()
	pBack.ctl.decision = G_ciDecisionOwnJob
	pBack.mtxData.Unlock()
	pSession := connect(t, pBack)
	call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls", "timeout_sec": 10})
	szText, _ := call(t, pSession, "interrupt", map[string]any{"session": "id-web"})
	if !strings.HasPrefix(szText, g_cszHowOwnIdle) {
		t.Fatalf("프롬프트에서의 중단:\n%s", szText)
	}
	pBack.setFg("id-web", G_cszFgBusy)
	if szText, _ = call(t, pSession, "interrupt", map[string]any{"session": "id-web"}); !strings.HasPrefix(szText, g_cszHowOwnJob) {
		t.Fatalf("도는 명령의 중단:\n%s", szText)
	}
}

// 끝이 `;` 인 명령은 그 `;` 를 떼고 표식을 붙인다(`; ;` 가 되면 셸 문법 오류다) (D231).
func TestExitMarkTrailingSemicolon(t *testing.T) {
	if szGot := markBase("ls -l ; "); szGot != "ls -l" {
		t.Fatalf("markBase = %q", szGot)
	}
	pBack := newControlFake()
	pBack.setFg("id-web", G_cszFgPrompt)
	pBack.ctl.fnOnSend = replyExit(pBack, 1, "find: missing argument to `-exec'")
	pSession := connect(t, pBack)
	szText, _ := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "find /etc/hostname -exec touch /tmp/x ;", "timeout_sec": 10})
	mustContain(t, szText, "exit code 1", "missing argument")
	slSent := pBack.sent()
	if len(slSent) != 1 || !strings.HasPrefix(slSent[0], `id-web|find /etc/hostname -exec touch /tmp/x ; echo "[dariterm:exit=$?:`) {
		t.Fatalf("보낸 입력 = %q", slSent)
	}
}

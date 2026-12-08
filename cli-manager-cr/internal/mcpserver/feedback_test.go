package mcpserver

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// 사용 쪽 의견으로 넣은 도구·동작 시험 (spec/behavior/mcp.md §10, D223~D228).

func (pBack *fakeBackend) Transfer(szFromId string, slRemote []string, szToId string, szRemoteDir string) ([]string, error) {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	pBack.ctl.slTransfers = append(pBack.ctl.slTransfers, szFromId+"|"+strings.Join(slRemote, ",")+"|"+szToId+"|"+szRemoteDir)
	slOut := make([]string, 0, len(slRemote))
	for _, szRemote := range slRemote {
		slOut = append(slOut, szRemoteDir+"/"+szRemote[strings.LastIndex(szRemote, "/")+1:])
	}
	return slOut, nil
}

func (pBack *fakeBackend) LogMask() func(string) string {
	return func(szLine string) string { return strings.ReplaceAll(szLine, "hunter2", "***") }
}

func (pBack *fakeBackend) approvals() []Approval {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	return append([]Approval{}, pBack.ctl.slApprovals...)
}

func (pBack *fakeBackend) setLevel(szLevel string) {
	pBack.mtxData.Lock()
	pBack.slSessions[0].M_szLevel = szLevel
	pBack.mtxData.Unlock()
}

func (pBack *fakeBackend) setFg(szId string, szFg string) {
	pBack.mtxData.Lock()
	pBack.ctl.mFg[szId] = szFg
	pBack.mtxData.Unlock()
}

var g_pReTestMark = regexp.MustCompile(`\[dariterm:exit=\$\?:([0-9a-f]+)\]`)

// replyExit 는 가짜 셸이다: 명령 줄을 되비추고, 출력 줄들을 찍고, 덧붙은 표식이 있으면 종료 코드를 넣어 찍는다.
func replyExit(pBack *fakeBackend, iCode int, slOutput ...string) func(string, string) {
	return func(szId string, szText string) {
		go func() {
			time.Sleep(30 * time.Millisecond)
			pBack.addLine(szId, "[deploy@web ~]$ "+strings.TrimRight(szText, "\r"))
			for _, szLine := range slOutput {
				pBack.addLine(szId, szLine)
			}
			if slFound := g_pReTestMark.FindStringSubmatch(szText); slFound != nil {
				pBack.addLine(szId, "[dariterm:exit="+string(rune('0'+iCode))+":"+slFound[1]+"]")
			}
		}()
	}
}

// 셸이 프롬프트에 있으면 종료 코드 표식을 붙여 보내고, 결과에 종료 코드·걸린 시간을 알리며 표식은 출력에서 뺀다 (D225).
func TestRunCommandExitCode(t *testing.T) {
	pBack := newControlFake()
	pBack.setFg("id-web", G_cszFgPrompt)
	pBack.ctl.fnOnSend = replyExit(pBack, 3, "make: *** [all] Error 3")
	pSession := connect(t, pBack)
	szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "make all", "timeout_sec": 10})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, "status: finished", "exit code 3 after", "make: *** [all] Error 3", "$ make all")
	if strings.Contains(szText, "dariterm:exit") {
		t.Fatalf("표식이 출력에 남았다:\n%s", szText)
	}
	slSent := pBack.sent()
	if len(slSent) != 1 || !strings.HasPrefix(slSent[0], `id-web|make all ; echo "[dariterm:exit=$?:`) || !strings.HasSuffix(slSent[0], "]\"\r") {
		t.Fatalf("보낸 입력 = %q", slSent)
	}
	if slAsked := pBack.approvals(); len(slAsked) != 1 || !slAsked[0].M_bExitMark || slAsked[0].M_szDetail != "make all" {
		t.Fatalf("승인 = %+v", slAsked)
	}
}

// no_exit_code 를 주거나 프롬프트인지 모르는 세션이면 받은 그대로 보낸다.
func TestRunCommandNoExitMark(t *testing.T) {
	pBack := newControlFake()
	pBack.setFg("id-web", G_cszFgPrompt)
	pBack.ctl.fnOnSend = replyExit(pBack, 0, "ok")
	pSession := connect(t, pBack)
	szText, _ := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls", "no_exit_code": true, "quiet_sec": 1})
	mustContain(t, szText, "status: finished")
	pBack.setFg("id-web", G_cszFgUnknown)
	call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls", "quiet_sec": 1})
	for _, szSent := range pBack.sent() {
		if szSent != "id-web|ls\r" {
			t.Fatalf("보낸 입력 = %q", szSent)
		}
	}
}

func TestCanMark(t *testing.T) {
	for szCommand, bWant := range map[string]bool{
		"ls -l": true, "grep 'a b' f": true, "make && make test": true,
		"sleep 100 &": false, "ls;": true, "ls ; ": true, "ls;;": false, "find . -name x -exec ls {} \\;": true, "ls |": false, "echo 'open": false, "cat <<EOF": false, "ls # note": false, `echo a\ b`: false, "": false,
	} {
		if bGot := canMark(szCommand); bGot != bWant {
			t.Errorf("canMark(%q) = %v", szCommand, bGot)
		}
	}
}

func TestQueryCommand(t *testing.T) {
	for _, szCommand := range []string{
		"ls -al /var/log", "tail -n 200 /var/log/messages", "grep -i 'error code' app.log", `grep "a|b" app.log`, "ps -ef | grep java | wc -l",
		"df -h", "du -sh /var/log", "free -m", "journalctl --no-pager -u nginx -n 50", "systemctl status --no-pager nginx", "find /var/log -name '*.log' -mtime -1",
		"sort -n numbers.txt | uniq -c", "date +%F", "ip addr", "kubectl get pods -n web", "docker ps -a", "cat ~/app/conf.yaml",
	} {
		if !queryCommand(szCommand) {
			t.Errorf("조회 명령으로 봐야 한다: %q", szCommand)
		}
	}
	for _, szCommand := range []string{
		"rm -rf /tmp/x", "ls; rm x", "ls && rm x", "ls > out.txt", "cat $(echo /etc/passwd)", "cat `x`", "ls | sh", "ls | xargs rm", "/tmp/ls",
		"'ls' -l", "sort -o out.txt in.txt", "sort -no out in", "find . -delete", "find . -exec rm {} +", "tail -f app.log &", "cat /etc/shadow",
		"cat ~/.ssh/id_rsa", "grep password app.conf", "systemctl restart nginx", "kubectl delete pod x", "kubectl -n web get pods",
		"journalctl --vacuum-time=1d", "date -s 2020-01-01", "hostname newname", "ip link set eth0 down", "uniq in out", "echo hi | tee x",
		// 독립 검토에서 나온 우회로: 따옴표로 쪼갠 이름·글롭·쓰기/실행 옵션·줄인 긴 옵션·페이저
		"cat ~/.s''sh/id_r''sa", `cat ~/.s"s"h/id_rsa`, "cat ~/.s*/id_e*", "cat /etc/shado?", "du -sh *", "rpm -q --eval '%{lua:os.execute(\"id\")}'",
		"echo x | uniq - f", "echo x | sort --outpu=f", "sort --compress-program=sh big", "kubectl get pods --server=http://evil", "kubectl get -f x.yaml",
		"journalctl --rot", "journalctl -u nginx", "journalctl --no-pager --cursor-file=/tmp/x", "ip r d default", "ip route del default", "ss -K dst 1.2.3.4",
		"ss -D /tmp/x", "mount -la", "hostname -sF/tmp/x", "systemctl status nginx", "systemctl status --no-pager -H root@h x", "file -C -m x", "ps eww",
		"jq env", "cat -", "cat -- -x", "head --lines=1 --unknown-opt f",
		"env", "vi x", "FOO=1 ls", "ls || true", "cat 'open", "echo a\\ b", "ls !$", "dmesg -c", "", "cat /dev/sda",
	} {
		if queryCommand(szCommand) {
			t.Errorf("조회 명령으로 보면 안 된다: %q", szCommand)
		}
	}
}

// "조회 명령은 묻지 않기" 수준: 조회 명령은 묻지 않고, 그 밖의 명령은 묻는다. 프롬프트인지 모르면 조회 명령도 묻는다 (D226).
func TestLevelQuery(t *testing.T) {
	pBack := newControlFake()
	pBack.setLevel(G_cszLevelQuery)
	pBack.setFg("id-web", G_cszFgPrompt)
	pBack.ctl.fnOnSend = replyExit(pBack, 0, "line")
	pSession := connect(t, pBack)
	szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "tail -n 5 app.log", "timeout_sec": 10})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, "without asking the user", "exit code 0")
	if len(pBack.approvals()) != 0 {
		t.Fatalf("조회 명령인데 물었다: %+v", pBack.approvals())
	}
	call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "touch x", "timeout_sec": 10})
	if len(pBack.approvals()) != 1 {
		t.Fatalf("조회가 아닌 명령은 물어야 한다: %+v", pBack.approvals())
	}
	pBack.setFg("id-web", G_cszFgUnknown)
	call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls", "quiet_sec": 1})
	if len(pBack.approvals()) != 2 {
		t.Fatalf("프롬프트인지 모르면 조회 명령도 물어야 한다: %+v", pBack.approvals())
	}
	// 파일 읽기: 비밀 이름이 아니면 묻지 않는다.
	pBack.mtxData.Lock()
	pBack.ctl.mFiles["/srv/app/conf.yaml"] = []byte("a: 1\n")
	pBack.ctl.mFiles["/srv/app/secret.yaml"] = []byte("b: 2\n")
	pBack.mtxData.Unlock()
	call(t, pSession, "sftp_read", map[string]any{"session": "id-web", "path": "/srv/app/conf.yaml"})
	if len(pBack.approvals()) != 2 {
		t.Fatal("조회 수준의 파일 읽기는 묻지 않아야 한다")
	}
	call(t, pSession, "sftp_read", map[string]any{"session": "id-web", "path": "/srv/app/secret.yaml"})
	if len(pBack.approvals()) != 3 {
		t.Fatal("비밀 이름의 파일은 물어야 한다")
	}
}

// "입력 줄에만" 수준: 실행·파일·닫기·중단은 거절하고, type_text 는 프롬프트에서 묻지 않고 넣는다(위험 명령 꼴은 묻는다) (D226).
func TestLevelType(t *testing.T) {
	pBack := newControlFake()
	pBack.setLevel(G_cszLevelType)
	pBack.setFg("id-web", G_cszFgPrompt)
	pSession := connect(t, pBack)
	for szTool, mArgs := range map[string]map[string]any{
		"run_command":   {"session": "id-web", "command": "ls"},
		"interrupt":     {"session": "id-web"},
		"sftp_list":     {"session": "id-web"},
		"sftp_read":     {"session": "id-web", "path": "/x"},
		"close_session": {"session": "id-web"},
	} {
		szText, bErr := call(t, pSession, szTool, mArgs)
		if !bErr || !strings.Contains(szText, "control level 'type'") {
			t.Errorf("%s: 거절해야 한다 — %s", szTool, szText)
		}
	}
	szText, bErr := call(t, pSession, "type_text", map[string]any{"session": "id-web", "text": "systemctl status nginx"})
	if bErr || len(pBack.approvals()) != 0 {
		t.Fatalf("묻지 않고 넣어야 한다: %s / %+v", szText, pBack.approvals())
	}
	if slSent := pBack.sent(); len(slSent) != 1 || slSent[0] != "id-web|systemctl status nginx" {
		t.Fatalf("보낸 입력 = %q", slSent)
	}
	UserInput("id-web", "\r")
	call(t, pSession, "type_text", map[string]any{"session": "id-web", "text": "rm -rf /tmp/x"})
	if len(pBack.approvals()) != 1 {
		t.Fatal("위험 명령 꼴은 물어야 한다")
	}
	szList, _ := call(t, pSession, "list_sessions", map[string]any{})
	mustContain(t, szList, "level 'type'", "buffer_capacity:", "log: recorded to a file")
}

// interrupt 는 Ctrl+C 를 보낸다. run_command 가 기다리는 중이어도 보내고, 전송 중이면 거절한다 (D223).
func TestInterrupt(t *testing.T) {
	pBack := newControlFake()
	pBack.setFg("id-web", G_cszFgBusy)
	pBack.ctl.fnOnSend = func(szId string, szText string) {
		if szText == "\x03" {
			pBack.addLine(szId, "^C")
			pBack.setFg(szId, G_cszFgPrompt)
		}
	}
	pSession := connect(t, pBack)
	if !g_inputGate.enter("id-web") { // run_command 가 기다리는 중인 것처럼
		t.Fatal("gate")
	}
	defer g_inputGate.leave("id-web")
	szText, bErr := call(t, pSession, "interrupt", map[string]any{"session": "id-web"})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, "Ctrl+C was sent", "back at its prompt", "^C")
	if slSent := pBack.sent(); len(slSent) != 1 || slSent[0] != "id-web|\x03" {
		t.Fatalf("보낸 입력 = %q", slSent)
	}
	if slAsked := pBack.approvals(); len(slAsked) != 1 || slAsked[0].M_szAction != G_cszActionInterrupt {
		t.Fatalf("승인(앱이 운영 환경에서만 묻는다) = %+v", slAsked)
	}
	pBack.mtxData.Lock()
	pBack.ctl.mTransfer["id-web"] = true
	pBack.mtxData.Unlock()
	if szText, bErr = call(t, pSession, "interrupt", map[string]any{"session": "id-web"}); !bErr || !strings.Contains(szText, "file transfer") {
		t.Fatalf("전송 중에는 거절해야 한다: %s", szText)
	}
}

// read_log·search_log 는 세션 로그 파일을 읽는다: 제어 시퀀스를 걷어 내고 비밀값을 가린다 (D224·D227).
func TestLogTools(t *testing.T) {
	pBack := newControlFake()
	szPath := filepath.Join(t.TempDir(), "web.log")
	var sb strings.Builder
	for iLine := 1; iLine <= 1000; iLine++ {
		switch {
		case iLine == 500:
			sb.WriteString("\x1b[31mERROR\x1b[0m db password=hunter2 rejected\r\n")
		case iLine%250 == 0:
			sb.WriteString("ERROR step failed\n")
		default:
			sb.WriteString("info line\n")
		}
	}
	if errWrite := os.WriteFile(szPath, []byte(sb.String()), 0o600); errWrite != nil {
		t.Fatal(errWrite)
	}
	pBack.mLogPath["id-web"] = szPath
	pSession := connect(t, pBack)
	szText, bErr := call(t, pSession, "read_log", map[string]any{"session": "id-web", "lines": 3})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, "log file lines 998-1000 of 1000", "1000| ERROR step failed", "997 older line(s)")
	szText, _ = call(t, pSession, "read_log", map[string]any{"session": "id-web", "from": 499, "lines": 3})
	mustContain(t, szText, "lines 499-501 of 1000", "500| ERROR db password=*** rejected", "continue with from=502")
	if strings.Contains(szText, "hunter2") || strings.Contains(szText, "\x1b") {
		t.Fatalf("가리지 않았거나 제어 시퀀스가 남았다:\n%s", szText)
	}
	szText, _ = call(t, pSession, "search_log", map[string]any{"session": "id-web", "pattern": "ERROR", "context": 1, "max": 2})
	mustContain(t, szText, "4 match(es)", "showing the 2 newest", "750: ERROR step failed", "999- info line", "1000: ERROR step failed")
	// 가린 글과 견준다 — 비밀값으로는 찾을 수 없다.
	szText, _ = call(t, pSession, "search_log", map[string]any{"session": "id-web", "pattern": "hunter"})
	mustContain(t, szText, "no match")
	// 로그를 쓰지 않는 세션.
	delete(pBack.mLogPath, "id-web")
	szText, _ = call(t, pSession, "read_log", map[string]any{"session": "id-web"})
	mustContain(t, szText, "not being logged")
}

// sftp_transfer 는 두 세션 모두 제어가 허용돼야 하고 언제나 승인을 거친다. 로컬 터미널은 받지 않는다 (D228).
func TestTransfer(t *testing.T) {
	pBack := newControlFake()
	pBack.mtxData.Lock()
	pBack.slSessions = append(pBack.slSessions, Session{M_szId: "id-dev", M_szTitle: "dev-81", M_szProtocol: "ssh", M_szTarget: "kai@192.168.12.81:22",
		M_szState: "connected", M_szEnv: "dev", M_bControl: true})
	pBack.slSessions[0].M_szEnv = "prod"
	pBack.ctl.mCwd["id-dev"] = "/home/kai/work"
	pBack.mtxData.Unlock()
	pSession := connect(t, pBack)
	szText, bErr := call(t, pSession, "sftp_transfer", map[string]any{"from_session": "id-web", "remote_paths": []string{"/var/log/app.log"}, "to_session": "dev-81"})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, `"prod-web" → session "dev-81"`, "/home/kai/work/app.log")
	slAsked := pBack.approvals()
	if len(slAsked) != 1 || slAsked[0].M_szAction != G_cszActionTransfer || slAsked[0].M_szEnv != "prod" || slAsked[0].M_szSessionId != "id-dev" ||
		!strings.Contains(slAsked[0].M_szDetail, "→ [dev-81] /home/kai/work") {
		t.Fatalf("승인 = %+v", slAsked)
	}
	pBack.mtxData.Lock()
	slTransfers := append([]string{}, pBack.ctl.slTransfers...)
	pBack.slSessions[1].M_bControl = true
	pBack.mtxData.Unlock()
	if len(slTransfers) != 1 || slTransfers[0] != "id-web|/var/log/app.log|id-dev|/home/kai/work" {
		t.Fatalf("전송 = %q", slTransfers)
	}
	if szText, bErr = call(t, pSession, "sftp_transfer", map[string]any{"from_session": "id-web", "remote_paths": []string{"/a"}, "to_session": "id-local",
		"remote_dir": "/b"}); !bErr || !strings.Contains(szText, "local terminal") {
		t.Fatalf("로컬 터미널은 거절해야 한다: %s", szText)
	}
	// 거절하면 보내지 않는다.
	pBack.mtxData.Lock()
	pBack.ctl.decision = G_ciDecisionDenied
	pBack.mtxData.Unlock()
	if _, bErr = call(t, pSession, "sftp_transfer", map[string]any{"from_session": "id-web", "remote_paths": []string{"/a"}, "to_session": "id-dev",
		"remote_dir": "/b"}); !bErr {
		t.Fatal("거절했는데 진행됐다")
	}
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	if len(pBack.ctl.slTransfers) != 1 {
		t.Fatalf("거절 뒤 전송 = %q", pBack.ctl.slTransfers)
	}
}

var _ = context.Background

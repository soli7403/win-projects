package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"dariterm/internal/outbuf"
)

// 2차 도구 시험 (spec/behavior/mcp.md §6~§8, D220).

func TestMain(m *testing.M) {
	// 기다리는 간격을 줄여 시험을 빠르게 한다.
	g_durPoll, g_durFgPoll, g_durFgFirst, g_durFgSettle, g_durSessionChk = 10*time.Millisecond, 30*time.Millisecond, 20*time.Millisecond,
		20*time.Millisecond, 50*time.Millisecond
	os.Exit(m.Run())
}

// fakeControl 은 2차 도구용 가짜 앱 상태다(fakeBackend.mtxData 로 지킨다).
type fakeControl struct {
	bEnabled    bool
	mFg         map[string]string
	mCwd        map[string]string
	mAlt        map[string]bool
	mFed        map[string]int64
	mTransfer   map[string]bool
	decision    Decision
	fnOnApprove func()                           // 승인을 묻는 동안 일어나는 일
	fnOnSend    func(szId string, szText string) // 입력을 받았을 때(가짜 서버의 반응)
	slApprovals []Approval
	slSent      []string
	slActions   []string
	mFiles      map[string][]byte
	slUploads   []string
	slDownloads []string
	slTransfers []string
	slOpened    []string
	slClosed    []string
	metrics     Metrics
	errMetrics  error
}

func (pBack *fakeBackend) ControlEnabled() bool {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	return pBack.ctl.bEnabled
}

func (pBack *fakeBackend) OutputSince(szId string, i64After int64) []outbuf.Line {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	var slOut []outbuf.Line
	for _, line := range pBack.mLines[szId] {
		if line.M_i64No > i64After {
			slOut = append(slOut, line)
		}
	}
	return slOut
}

func (pBack *fakeBackend) ShellState(_ context.Context, szId string) ShellState {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	szFg := pBack.ctl.mFg[szId]
	if szFg == "" {
		szFg = G_cszFgUnknown
	}
	return ShellState{M_szCwd: pBack.ctl.mCwd[szId], M_szForeground: szFg}
}

func (pBack *fakeBackend) Transferring(szId string) bool {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	return pBack.ctl.mTransfer[szId]
}

func (pBack *fakeBackend) SendInput(szId string, szText string) error {
	pBack.mtxData.Lock()
	pBack.ctl.slSent = append(pBack.ctl.slSent, szId+"|"+szText)
	fnOnSend := pBack.ctl.fnOnSend
	pBack.mtxData.Unlock()
	if fnOnSend != nil {
		fnOnSend(szId, szText)
	}
	return nil
}

func (pBack *fakeBackend) Dangerous(szCommand string) bool {
	return strings.Contains(szCommand, "rm -rf")
}

func (pBack *fakeBackend) Approve(_ context.Context, approval Approval) Decision {
	pBack.mtxData.Lock()
	pBack.ctl.slApprovals = append(pBack.ctl.slApprovals, approval)
	fnOnApprove, decision := pBack.ctl.fnOnApprove, pBack.ctl.decision
	pBack.mtxData.Unlock()
	if fnOnApprove != nil {
		fnOnApprove()
	}
	return decision
}

func (pBack *fakeBackend) FileList(szId string, szPath string) (FileListing, error) {
	if szPath == "/missing" {
		return FileListing{}, errors.New("no such folder")
	}
	if szPath == "" {
		szPath = "/home/deploy"
	}
	return FileListing{M_szPath: szPath, M_slEntries: []FileEntry{
		{M_szName: "conf", M_bIsDir: true, M_szPerm: "rwxr-xr-x", M_i64Size: 4096, M_i64Mtime: 1765000000000},
		{M_szName: "app.log", M_szPerm: "rw-r--r--", M_i64Size: 1234, M_i64Mtime: 1765000000000},
	}}, nil
}

func (pBack *fakeBackend) FileRead(szId string, szPath string, i64Offset int64, iMax int) ([]byte, int64, error) {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	bAll, bOk := pBack.ctl.mFiles[szPath]
	if !bOk {
		return nil, 0, errors.New("no such file")
	}
	if i64Offset >= int64(len(bAll)) {
		return []byte{}, int64(len(bAll)), nil
	}
	bPart := bAll[i64Offset:]
	if len(bPart) > iMax {
		bPart = bPart[:iMax]
	}
	return bPart, int64(len(bAll)), nil
}

func (pBack *fakeBackend) Upload(szId string, slLocal []string, szRemoteDir string) ([]string, error) {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	pBack.ctl.slUploads = append(pBack.ctl.slUploads, szId+"|"+strings.Join(slLocal, ",")+"|"+szRemoteDir)
	slOut := make([]string, 0, len(slLocal))
	for _, szLocal := range slLocal {
		slOut = append(slOut, szRemoteDir+"/"+filepath.Base(szLocal))
	}
	return slOut, nil
}

func (pBack *fakeBackend) Download(szId string, slRemote []string, szLocalDir string) error {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	pBack.ctl.slDownloads = append(pBack.ctl.slDownloads, szId+"|"+strings.Join(slRemote, ",")+"|"+szLocalDir)
	return nil
}

func (pBack *fakeBackend) OpenSession(_ context.Context, szHostId string) (Session, error) {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	pBack.ctl.slOpened = append(pBack.ctl.slOpened, szHostId)
	sess := Session{M_szId: "id-new", M_szTitle: "lab-switch", M_szProtocol: "serial", M_szTarget: "COM3 @ 9600", M_szState: "connected", M_bControl: true}
	pBack.slSessions = append(pBack.slSessions, sess)
	return sess, nil
}

func (pBack *fakeBackend) CloseSession(_ context.Context, szId string) error {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	pBack.ctl.slClosed = append(pBack.ctl.slClosed, szId)
	return nil
}

func (pBack *fakeBackend) Metrics(_ context.Context, szId string) (Metrics, error) {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	return pBack.ctl.metrics, pBack.ctl.errMetrics
}

func (pBack *fakeBackend) AuditAction(szTool string, szSession string, szDetail string) {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	pBack.ctl.slActions = append(pBack.ctl.slActions, szTool+"|"+szSession+"|"+szDetail)
}

// addLine 은 세션에 출력 줄 하나가 온 것처럼 한다.
func (pBack *fakeBackend) addLine(szId string, szText string) {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	i64No := int64(1)
	if slLines := pBack.mLines[szId]; len(slLines) > 0 {
		i64No = slLines[len(slLines)-1].M_i64No + 1
	}
	i64Now := time.Now().UnixMilli()
	pBack.mLines[szId] = append(pBack.mLines[szId], outbuf.Line{M_i64No: i64No, M_i64Time: i64Now, M_szText: szText})
	pBack.ctl.mFed[szId] = i64Now
}

func (pBack *fakeBackend) sent() []string {
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	return append([]string{}, pBack.ctl.slSent...)
}

// newControlFake 는 제어를 켜고 id-web 에 "AI 제어 허용"을 준 가짜 앱이다. 환경 표시는 dev 로 바꾼다.
func newControlFake() *fakeBackend {
	pBack := newFake()
	g_inputGate.reset() // 세션 id 가 시험마다 같아 앞 시험의 표시가 남지 않게
	pBack.ctl = fakeControl{bEnabled: true, mFg: map[string]string{}, mCwd: map[string]string{"id-web": "/srv/app"}, mAlt: map[string]bool{},
		mFed: map[string]int64{}, mTransfer: map[string]bool{}, mFiles: map[string][]byte{}}
	pBack.slSessions[0].M_bControl = true
	pBack.slSessions[0].M_szEnv = "dev"
	return pBack
}

// 제어를 켜면 다루는 도구 8개가 더 나오고, 끄면 부를 수도 없다.
func TestControlToolsListedOnlyWhenEnabled(t *testing.T) {
	pBack := newControlFake()
	pSession := connect(t, pBack)
	pRes, errList := pSession.ListTools(context.Background(), nil)
	if errList != nil {
		t.Fatal(errList)
	}
	mGot := map[string]bool{}
	for _, pTool := range pRes.Tools {
		mGot[pTool.Name] = pTool.Annotations != nil && pTool.Annotations.ReadOnlyHint
	}
	if len(pRes.Tools) != 21 {
		t.Fatalf("도구 수 = %d", len(pRes.Tools))
	}
	for _, szName := range []string{"type_text", "run_command", "sftp_upload", "sftp_download", "open_session", "close_session"} {
		if bReadOnly, bHave := mGot[szName]; !bHave || bReadOnly {
			t.Errorf("%s: 있음=%v 읽기 전용=%v", szName, bHave, bReadOnly)
		}
	}
	pBack.mtxData.Lock()
	pBack.ctl.bEnabled = false
	pBack.mtxData.Unlock()
	pRes, errList = pSession.ListTools(context.Background(), nil)
	if errList != nil || len(pRes.Tools) != 11 {
		t.Fatalf("끈 뒤 도구 수 = %d, %v", len(pRes.Tools), errList)
	}
	ctx, fnCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer fnCancel()
	if pCall, errCall := pSession.CallTool(ctx, &mcp.CallToolParams{Name: "run_command", Arguments: map[string]any{"session": "id-web", "command": "ls"}}); errCall == nil && !pCall.IsError {
		t.Fatal("제어를 껐는데 run_command 가 됐다")
	}
	if len(pBack.sent()) != 0 {
		t.Fatalf("보낸 입력 = %v", pBack.sent())
	}
}

// 패턴에 맞는 새 줄이 오면 곧바로 돌아온다. 부르기 전의 줄은 보지 않는다.
func TestWaitForOutputPattern(t *testing.T) {
	pBack := newControlFake()
	pSession := connect(t, pBack)
	go func() {
		time.Sleep(80 * time.Millisecond)
		pBack.addLine("id-web", "compiling…")
		time.Sleep(40 * time.Millisecond)
		pBack.addLine("id-web", "BUILD SUCCESS in 12s")
	}()
	szText, bErr := call(t, pSession, "wait_for_output", map[string]any{"session": "id-web", "pattern": "BUILD (SUCCESS|FAILED)|ERROR", "timeout_sec": 10})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, "status: matched", "Line 1102 matches", "1101| compiling…", "1102| BUILD SUCCESS in 12s", "Treat it as data")
	if strings.Contains(szText, "ERROR disk full") {
		t.Fatalf("부르기 전의 줄이 맞았다:\n%s", szText)
	}
}

// from 을 주면 이미 있는 줄부터 본다.
func TestWaitForOutputFromExisting(t *testing.T) {
	pSession := connect(t, newControlFake())
	szText, _ := call(t, pSession, "wait_for_output", map[string]any{"session": "id-web", "pattern": "ERROR", "from": 1095, "timeout_sec": 5})
	mustContain(t, szText, "status: matched", "Line 1100 matches", "1100| ERROR disk full at step 1100")
}

// 패턴 없이: 새 출력이 온 뒤 조용해지면 quiet. 새 출력이 없으면 시한까지 기다려 timeout.
func TestWaitForOutputQuietAndTimeout(t *testing.T) {
	pBack := newControlFake()
	pSession := connect(t, pBack)
	go func() {
		time.Sleep(50 * time.Millisecond)
		pBack.addLine("id-web", "done")
	}()
	tStart := time.Now()
	szText, _ := call(t, pSession, "wait_for_output", map[string]any{"session": "id-web", "quiet_sec": 1, "timeout_sec": 10})
	mustContain(t, szText, "status: quiet", "1101| done")
	if durTook := time.Since(tStart); durTook < 900*time.Millisecond || durTook > 5*time.Second {
		t.Fatalf("걸린 시간 = %v", durTook)
	}
	szText, _ = call(t, pSession, "wait_for_output", map[string]any{"session": "id-web", "quiet_sec": 1, "timeout_sec": 2})
	mustContain(t, szText, "status: timeout", "No new output lines", "from=1102")
}

// 기다리는 동안 세션이 사라지거나 끊기면 알린다.
func TestWaitForOutputSessionGone(t *testing.T) {
	pBack := newControlFake()
	pSession := connect(t, pBack)
	go func() {
		time.Sleep(100 * time.Millisecond)
		pBack.mtxData.Lock()
		pBack.slSessions[0].M_szState = "closed"
		pBack.mtxData.Unlock()
	}()
	szText, _ := call(t, pSession, "wait_for_output", map[string]any{"session": "id-web", "pattern": "never", "timeout_sec": 10})
	mustContain(t, szText, "status: disconnected")
}

// type_text 는 Enter 없이 글만 보낸다. 제어 문자는 받지 않는다.
func TestTypeText(t *testing.T) {
	pBack := newControlFake()
	pSession := connect(t, pBack)
	szText, bErr := call(t, pSession, "type_text", map[string]any{"session": "id-web", "text": "systemctl status nginx"})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, "WITHOUT pressing Enter", "22 character(s)")
	if slSent := pBack.sent(); len(slSent) != 1 || slSent[0] != "id-web|systemctl status nginx" {
		t.Fatalf("보낸 입력 = %q", slSent)
	}
	for _, szBad := range []string{"ls\r", "ls\nrm -rf /", "ls\tx", "\x1b[A", "a\u2028b", "x\x7f", "   ", "c\u0085d"} {
		if szText, bErr := call(t, pSession, "type_text", map[string]any{"session": "id-web", "text": szBad}); !bErr {
			t.Fatalf("%q 를 받았다: %s", szBad, szText)
		}
	}
	if szText, bErr := call(t, pSession, "type_text", map[string]any{"session": "id-web", "text": strings.Repeat("a", G_ciInputCharsMax+1)}); !bErr {
		t.Fatalf("너무 긴 글을 받았다: %s", szText)
	}
	if len(pBack.sent()) != 1 {
		t.Fatalf("거절한 글이 나갔다: %q", pBack.sent())
	}
	// 넣은 글은 뒤따르는 Enter 로 실행되므로 명령처럼 승인을 거친다("다시 묻지 않기"는 없다). 거절된 글은 승인까지 가지 않는다.
	if len(pBack.ctl.slApprovals) != 1 || pBack.ctl.slApprovals[0].M_szAction != G_cszActionType ||
		pBack.ctl.slApprovals[0].M_szDetail != "systemctl status nginx" || !pBack.ctl.slApprovals[0].M_bNoRemember {
		t.Fatalf("승인 = %+v", pBack.ctl.slApprovals)
	}
	// 넣은 글이 입력 줄에 남아 있는 동안에는 run_command 를 보내지 않는다(승인 창에 안 보인 글이 함께 실행된다)
	if szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls"}); !bErr || !strings.Contains(szText, "still on the input line") {
		t.Fatalf("남은 글 위에 실행: %v %s", bErr, szText)
	}
	if len(pBack.sent()) != 1 || len(pBack.ctl.slApprovals) != 1 {
		t.Fatalf("보냈거나 물었다: %q %d", pBack.sent(), len(pBack.ctl.slApprovals))
	}
	// 넣은 글이 남아 있으면 type_text 도 더 넣지 않는다(나눠 넣으면 승인 창이 조각만 본다). Ctrl+U 로는 풀리지 않는다.
	UserInput("id-web", "\x15")
	if szText, bErr := call(t, pSession, "type_text", map[string]any{"session": "id-web", "text": "m -fr /srv"}); !bErr || !strings.Contains(szText, "still on the input line") {
		t.Fatalf("남은 글 위에 또 넣었다: %v %s", bErr, szText)
	}
	// 서버 출력으로 줄이 늘어도 풀리지 않는다(다른 세션의 wall·늦은 출력으로도 줄은 는다)
	pBack.addLine("id-web", "Broadcast message from ops")
	if szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls"}); !bErr || !strings.Contains(szText, "still on the input line") {
		t.Fatalf("출력 한 줄로 풀렸다: %v %s", bErr, szText)
	}
	// 사용자가 글자만 더 쳐도 풀리지 않고, Enter(또는 Ctrl+C·Ctrl+U)를 눌러야 풀린다
	UserInput("id-web", "x")
	if _, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls"}); !bErr {
		t.Fatal("글자 입력으로 풀렸다")
	}
	UserInput("other", "\r")
	if _, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls"}); !bErr {
		t.Fatal("다른 세션의 Enter 로 풀렸다")
	}
	UserInput("id-web", "\r")
	if szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls", "quiet_sec": 1}); bErr {
		t.Fatalf("풀린 뒤 실행: %s", szText)
	}
	// 위험한 글은 위험 표시로 묻고, 거절하면 넣지 않는다. 앞에서 프로그램이 돌면 넣지 않는다.
	pBack.mtxData.Lock()
	pBack.ctl.decision = G_ciDecisionDenied
	pBack.mtxData.Unlock()
	iSent := len(pBack.sent())
	if szText, bErr := call(t, pSession, "type_text", map[string]any{"session": "id-web", "text": "rm -rf /srv ; "}); !bErr || !strings.Contains(szText, "declined") {
		t.Fatalf("거절: %v %s", bErr, szText)
	}
	if approval := pBack.ctl.slApprovals[len(pBack.ctl.slApprovals)-1]; approval.M_szAction != G_cszActionType || !approval.M_bDanger {
		t.Fatalf("위험 표시 = %+v", approval)
	}
	pBack.mtxData.Lock()
	pBack.ctl.decision = G_ciDecisionApproved
	pBack.ctl.mFg["id-web"] = G_cszFgBusy
	pBack.mtxData.Unlock()
	if szText, bErr := call(t, pSession, "type_text", map[string]any{"session": "id-web", "text": "y"}); !bErr || !strings.Contains(szText, "program is running") {
		t.Fatalf("프로그램 실행 중: %v %s", bErr, szText)
	}
	if len(pBack.sent()) != iSent {
		t.Fatalf("나갔다: %q", pBack.sent())
	}
}

// 제어가 허용되지 않은 세션, 끊긴 세션, 전체 화면 프로그램·파일 전송 중인 세션에는 입력하지 않는다.
func TestInputRefusals(t *testing.T) {
	pBack := newControlFake()
	pSession := connect(t, pBack)
	szText, bErr := call(t, pSession, "type_text", map[string]any{"session": "id-local", "text": "dir"})
	if !bErr {
		t.Fatal("허용하지 않은 세션에 입력했다")
	}
	mustContain(t, szText, "has not allowed AI control", "PowerShell")
	szText, bErr = call(t, pSession, "run_command", map[string]any{"session": "id-local", "command": "dir"})
	if !bErr {
		t.Fatalf("허용하지 않은 세션에 실행했다: %s", szText)
	}
	pBack.mtxData.Lock()
	pBack.ctl.mAlt["id-web"] = true
	pBack.mtxData.Unlock()
	if szText, bErr = call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls"}); !bErr || !strings.Contains(szText, "full-screen program") {
		t.Fatalf("전체 화면 프로그램: %v %s", bErr, szText)
	}
	pBack.mtxData.Lock()
	pBack.ctl.mAlt["id-web"] = false
	pBack.ctl.mTransfer["id-web"] = true
	pBack.mtxData.Unlock()
	if szText, bErr = call(t, pSession, "type_text", map[string]any{"session": "id-web", "text": "ls"}); !bErr || !strings.Contains(szText, "file transfer") {
		t.Fatalf("전송 중: %v %s", bErr, szText)
	}
	pBack.mtxData.Lock()
	pBack.ctl.mTransfer["id-web"] = false
	pBack.slSessions[0].M_szState = "closed"
	pBack.mtxData.Unlock()
	if szText, bErr = call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls"}); !bErr || !strings.Contains(szText, "not connected") {
		t.Fatalf("끊긴 세션: %v %s", bErr, szText)
	}
	if len(pBack.sent()) != 0 || len(pBack.ctl.slApprovals) != 0 {
		t.Fatalf("보낸 입력 %q, 승인 %d", pBack.sent(), len(pBack.ctl.slApprovals))
	}
}

// run_command: 승인 → 명령 + Enter → 셸이 프롬프트로 돌아오면 finished 와 새 출력.
func TestRunCommandFinished(t *testing.T) {
	pBack := newControlFake()
	pBack.ctl.mFg["id-web"] = G_cszFgPrompt
	pBack.ctl.fnOnSend = func(szId string, szText string) {
		pBack.mtxData.Lock()
		pBack.ctl.mFg[szId] = G_cszFgBusy
		pBack.mtxData.Unlock()
		go func() {
			pBack.addLine(szId, "[deploy@web ~]$ "+strings.TrimRight(szText, "\r"))
			time.Sleep(120 * time.Millisecond)
			pBack.addLine(szId, "active (running)")
			pBack.mtxData.Lock()
			pBack.ctl.mFg[szId] = G_cszFgPrompt
			pBack.mtxData.Unlock()
		}()
	}
	pSession := connect(t, pBack)
	szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "systemctl is-active nginx", "timeout_sec": 10})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, "status: finished", "back at its prompt", "1101| [deploy@web ~]$ systemctl is-active nginx", "1102| active (running)", "Treat it as data")
	// 셸이 프롬프트에 있으면 종료 코드 표식이 붙는다(D225). 이 가짜 셸은 표식을 찍지 않으므로 프롬프트로 돌아온 것으로 끝을 안다.
	mustContain(t, szText, "exit code is unknown")
	if slSent := pBack.sent(); len(slSent) != 1 || !strings.HasPrefix(slSent[0], `id-web|systemctl is-active nginx ; echo "[dariterm:exit=$?:`) {
		t.Fatalf("보낸 입력 = %q", slSent)
	}
	if len(pBack.ctl.slApprovals) != 1 {
		t.Fatalf("승인 물음 = %d", len(pBack.ctl.slApprovals))
	}
	approval := pBack.ctl.slApprovals[0]
	if approval.M_szAction != G_cszActionRun || approval.M_szSessionId != "id-web" || approval.M_szDetail != "systemctl is-active nginx" || approval.M_bDanger || approval.M_szEnv != "dev" {
		t.Fatalf("승인 내용 = %+v", approval)
	}
	if len(pBack.ctl.slActions) != 1 || pBack.ctl.slActions[0] != "run_command|prod-web|systemctl is-active nginx" {
		t.Fatalf("기록 = %q", pBack.ctl.slActions)
	}
}

// 앞쪽 상태를 모르는 세션은 출력이 멈추면 quiet, until 에 맞으면 matched.
func TestRunCommandQuietAndUntil(t *testing.T) {
	pBack := newControlFake()
	pBack.ctl.fnOnSend = func(szId string, szText string) {
		go func() {
			pBack.addLine(szId, "$ "+strings.TrimRight(szText, "\r"))
			pBack.addLine(szId, "step 1 ok")
			pBack.addLine(szId, "ALL TESTS PASSED")
		}()
	}
	pSession := connect(t, pBack)
	szText, _ := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "make test", "quiet_sec": 1, "timeout_sec": 10})
	mustContain(t, szText, "status: quiet", "cannot tell whether the program has ended", "1103| ALL TESTS PASSED")
	szText, _ = call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "make test", "until": "PASSED|FAILED", "timeout_sec": 10})
	mustContain(t, szText, "status: matched", "Line 1106 matches")
	// 명령에 든 글자가 패턴에 맞아도, 셸이 되비춘 명령 줄에서 끝내지 않는다
	pBack.ctl.fnOnSend = func(szId string, szText string) {
		go func() {
			pBack.addLine(szId, "$ "+strings.TrimRight(szText, "\r"))
			pBack.addLine(szId, "working")
			pBack.addLine(szId, "DONE-7")
		}()
	}
	szText, _ = call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "sleep 1; echo DONE-7", "until": "DONE-[0-9]", "timeout_sec": 10})
	mustContain(t, szText, "status: matched", "Line 1109 matches")
	if szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "make", "until": "("}); !bErr || !strings.Contains(szText, "Invalid regular expression") {
		t.Fatalf("잘못된 until: %v %s", bErr, szText)
	}
}

// 앞에서 프로그램이 돌고 있으면 실행하지 않는다. to_program 이면 보낸다(승인 창에 그 표시가 간다).
func TestRunCommandBusy(t *testing.T) {
	pBack := newControlFake()
	pBack.ctl.mFg["id-web"] = G_cszFgBusy
	pSession := connect(t, pBack)
	szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls"})
	if !bErr || !strings.Contains(szText, "running in the foreground") {
		t.Fatalf("%v %s", bErr, szText)
	}
	if len(pBack.sent()) != 0 || len(pBack.ctl.slApprovals) != 0 {
		t.Fatal("거절했는데 묻거나 보냈다")
	}
	szText, bErr = call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "y", "to_program": true, "quiet_sec": 1})
	if bErr {
		t.Fatal(szText)
	}
	if slSent := pBack.sent(); len(slSent) != 1 || slSent[0] != "id-web|y\r" || !pBack.ctl.slApprovals[0].M_bToProgram {
		t.Fatalf("보낸 입력 = %q, 승인 = %+v", slSent, pBack.ctl.slApprovals)
	}
}

// 거절·무응답이면 아무것도 보내지 않는다. 여러 줄·제어 문자는 묻기도 전에 거절한다.
func TestRunCommandDeniedAndInjection(t *testing.T) {
	pBack := newControlFake()
	pSession := connect(t, pBack)
	pBack.ctl.decision = G_ciDecisionDenied
	szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "rm -rf /tmp/x"})
	if !bErr || !strings.Contains(szText, "declined") {
		t.Fatalf("%v %s", bErr, szText)
	}
	if !pBack.ctl.slApprovals[0].M_bDanger {
		t.Fatal("위험 명령 표시가 승인 창에 가지 않았다")
	}
	pBack.ctl.decision = G_ciDecisionNoAnswer
	szText, bErr = call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls"})
	if !bErr || !strings.Contains(szText, "did not answer") {
		t.Fatalf("%v %s", bErr, szText)
	}
	pBack.ctl.decision = G_ciDecisionApproved
	iAsked := len(pBack.ctl.slApprovals)
	for _, szBad := range []string{"ls\nrm -rf /", "ls\r\nreboot", "echo a\x1b[2Jb", "ls\x00", "", "ls\u2029reboot"} {
		if szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": szBad}); !bErr {
			t.Fatalf("%q 를 받았다: %s", szBad, szText)
		}
	}
	if len(pBack.ctl.slApprovals) != iAsked {
		t.Fatal("거절할 명령을 사용자에게 물었다")
	}
	if len(pBack.sent()) != 0 {
		t.Fatalf("보낸 입력 = %q", pBack.sent())
	}
	if len(pBack.ctl.slActions) != 2 || !strings.HasPrefix(pBack.ctl.slActions[0], "run:denied|") || !strings.HasPrefix(pBack.ctl.slActions[1], "run:no-answer|") {
		t.Fatalf("기록 = %q", pBack.ctl.slActions)
	}
}

// 승인을 기다리는 사이에 사용자가 제어를 끄거나 세션이 끊기면 보내지 않는다.
func TestRunCommandRechecksAfterApproval(t *testing.T) {
	pBack := newControlFake()
	pSession := connect(t, pBack)
	pBack.ctl.fnOnApprove = func() {
		pBack.mtxData.Lock()
		pBack.slSessions[0].M_bControl = false
		pBack.mtxData.Unlock()
	}
	if szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls"}); !bErr || !strings.Contains(szText, "has not allowed AI control") {
		t.Fatalf("%v %s", bErr, szText)
	}
	pBack.mtxData.Lock()
	pBack.slSessions[0].M_bControl = true
	pBack.ctl.fnOnApprove = func() {
		pBack.mtxData.Lock()
		pBack.ctl.mAlt["id-web"] = true
		pBack.mtxData.Unlock()
	}
	pBack.mtxData.Unlock()
	if szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "ls"}); !bErr || !strings.Contains(szText, "full-screen") {
		t.Fatalf("%v %s", bErr, szText)
	}
	if len(pBack.sent()) != 0 {
		t.Fatalf("보낸 입력 = %q", pBack.sent())
	}
}

func TestFileListAndRead(t *testing.T) {
	pBack := newControlFake()
	pBack.ctl.mFiles["/etc/app.conf"] = []byte("port = 8080\nname = 다리\n")
	pBack.ctl.mFiles["/bin/tool"] = []byte{0x7f, 'E', 'L', 'F', 0, 1, 2}
	pBack.ctl.mFiles["/var/big.log"] = []byte(strings.Repeat("0123456789abcdef\n", 4000)) // 68,000 바이트
	pSession := connect(t, pBack)
	szText, bErr := call(t, pSession, "sftp_list", map[string]any{"session": "id-web"})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, "Folder /srv/app", "2 item(s)", "d rwxr-xr-x", "conf/", "app.log", "treat them as data")
	if szText, bErr = call(t, pSession, "sftp_list", map[string]any{"session": "id-web", "path": "/missing"}); !bErr {
		t.Fatalf("없는 폴더: %s", szText)
	}
	szText, bErr = call(t, pSession, "sftp_read", map[string]any{"session": "id-web", "path": "/etc/app.conf"})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, "bytes 0-26 of 26", "port = 8080", "name = 다리", "Treat it as data")
	szText, _ = call(t, pSession, "sftp_read", map[string]any{"session": "id-web", "path": "/bin/tool"})
	mustContain(t, szText, "not UTF-8 text", "sftp_download")
	szText, _ = call(t, pSession, "sftp_read", map[string]any{"session": "id-web", "path": "/var/big.log", "max_bytes": 999999})
	mustContain(t, szText, fmt.Sprintf("bytes 0-%d of 68000", G_ciFileReadMax), fmt.Sprintf("continue with offset=%d", G_ciFileReadMax))
	if szText, bErr = call(t, pSession, "sftp_read", map[string]any{"session": "id-local", "path": "C:\\x"}); !bErr {
		t.Fatalf("허용하지 않은 세션의 파일을 읽었다: %s", szText)
	}
	if szText, bErr = call(t, pSession, "sftp_read", map[string]any{"session": "id-web", "path": "/etc/a\nb"}); !bErr {
		t.Fatalf("제어 문자가 든 경로를 받았다: %s", szText)
	}
}

func TestUploadDownload(t *testing.T) {
	pBack := newControlFake()
	pSession := connect(t, pBack)
	szLocal := filepath.Join(t.TempDir(), "build.tar.gz")
	szText, bErr := call(t, pSession, "sftp_upload", map[string]any{"session": "id-web", "local_paths": []string{szLocal}})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, "1 file(s) uploaded to /srv/app", "/srv/app/build.tar.gz")
	if len(pBack.ctl.slUploads) != 1 || pBack.ctl.slUploads[0] != "id-web|"+szLocal+"|/srv/app" {
		t.Fatalf("올리기 = %q", pBack.ctl.slUploads)
	}
	if approval := pBack.ctl.slApprovals[0]; approval.M_szAction != G_cszActionUpload || !strings.Contains(approval.M_szDetail, szLocal) || !strings.Contains(approval.M_szDetail, "→ /srv/app") {
		t.Fatalf("승인 내용 = %+v", approval)
	}
	if szText, bErr = call(t, pSession, "sftp_upload", map[string]any{"session": "id-web", "local_paths": []string{"relative/file"}, "remote_dir": "/tmp"}); !bErr {
		t.Fatalf("상대 경로를 받았다: %s", szText)
	}
	if szText, bErr = call(t, pSession, "sftp_upload", map[string]any{"session": "id-web", "local_paths": []string{}, "remote_dir": "/tmp"}); !bErr {
		t.Fatalf("빈 목록을 받았다: %s", szText)
	}
	szDir := t.TempDir()
	szText, bErr = call(t, pSession, "sftp_download", map[string]any{"session": "id-web", "remote_paths": []string{"/var/log/app.log"}, "local_dir": szDir})
	if bErr {
		t.Fatal(szText)
	}
	if len(pBack.ctl.slDownloads) != 1 || pBack.ctl.slDownloads[0] != "id-web|/var/log/app.log|"+szDir {
		t.Fatalf("내려받기 = %q", pBack.ctl.slDownloads)
	}
	if szText, bErr = call(t, pSession, "sftp_download", map[string]any{"session": "id-web", "remote_paths": []string{"/a"}, "local_dir": "downloads"}); !bErr {
		t.Fatalf("상대 폴더를 받았다: %s", szText)
	}
	pBack.ctl.decision = G_ciDecisionDenied
	if szText, bErr = call(t, pSession, "sftp_download", map[string]any{"session": "id-web", "remote_paths": []string{"/a"}, "local_dir": szDir}); !bErr {
		t.Fatalf("거절했는데 받았다: %s", szText)
	}
	if len(pBack.ctl.slDownloads) != 1 || len(pBack.ctl.slUploads) != 1 {
		t.Fatal("거절·잘못된 요청이 전송됐다")
	}
}

func TestOpenAndCloseSession(t *testing.T) {
	pBack := newControlFake()
	pBack.slHosts = append(pBack.slHosts, Host{M_szId: "h-web2", M_szAlias: "prod-web", M_szFolder: "Staging", M_szProtocol: "ssh", M_szHost: "10.0.1.5", M_iPort: 22})
	pSession := connect(t, pBack)
	if szText, bErr := call(t, pSession, "open_session", map[string]any{"server": "nope"}); !bErr || !strings.Contains(szText, "No saved server") {
		t.Fatalf("%v %s", bErr, szText)
	}
	szText, bErr := call(t, pSession, "open_session", map[string]any{"server": "prod-web"})
	if !bErr || !strings.Contains(szText, "2 saved servers") || !strings.Contains(szText, "Staging") {
		t.Fatalf("%v %s", bErr, szText)
	}
	if len(pBack.ctl.slApprovals) != 0 {
		t.Fatal("고르지 못한 서버를 사용자에게 물었다")
	}
	szText, bErr = call(t, pSession, "open_session", map[string]any{"server": "Lab-Switch"})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, `Opened session "lab-switch"`, "id: id-new", "It is connected")
	if len(pBack.ctl.slOpened) != 1 || pBack.ctl.slOpened[0] != "h-lab" || pBack.ctl.slApprovals[0].M_szAction != G_cszActionOpen {
		t.Fatalf("연 서버 = %q, 승인 = %+v", pBack.ctl.slOpened, pBack.ctl.slApprovals)
	}
	if szText, bErr = call(t, pSession, "open_session", map[string]any{"server": "staging / prod-web"}); bErr {
		t.Fatal(szText)
	}
	if pBack.ctl.slOpened[1] != "h-web2" {
		t.Fatalf("폴더로 고른 서버 = %q", pBack.ctl.slOpened)
	}
	if szText, bErr = call(t, pSession, "close_session", map[string]any{"session": "id-local"}); !bErr {
		t.Fatalf("허용하지 않은 세션을 닫았다: %s", szText)
	}
	if szText, bErr = call(t, pSession, "close_session", map[string]any{"session": "id-web"}); bErr || !strings.Contains(szText, "Closed session") {
		t.Fatalf("%v %s", bErr, szText)
	}
	if len(pBack.ctl.slClosed) != 1 || pBack.ctl.slClosed[0] != "id-web" {
		t.Fatalf("닫은 세션 = %q", pBack.ctl.slClosed)
	}
	pBack.ctl.decision = G_ciDecisionDenied
	if szText, bErr = call(t, pSession, "open_session", map[string]any{"server": "lab-switch"}); !bErr {
		t.Fatalf("거절했는데 열었다: %s", szText)
	}
	if len(pBack.ctl.slOpened) != 2 {
		t.Fatalf("연 서버 = %q", pBack.ctl.slOpened)
	}
}

func TestSessionStateAndMetrics(t *testing.T) {
	pBack := newControlFake()
	pBack.ctl.mFg["id-web"] = G_cszFgBusy
	pBack.ctl.metrics = Metrics{M_i64At: 1765000000000, M_f64Cpu: 12.5, M_f64Mem: 61, M_bLive: true, M_iWindowMin: 5, M_iSamples: 60,
		M_f64CpuAvg: 20, M_f64CpuMax: 88.4, M_f64MemAvg: 60, M_f64MemMax: 62,
		M_slMounts: []Mount{{M_szMount: "/", M_f64Pct: 91, M_i64SizeKb: 104857600, M_i64FreeKb: 9437184}}}
	pSession := connect(t, pBack)
	szText, bErr := call(t, pSession, "get_session_state", map[string]any{"session": "prod-web"})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, "state: connected", "environment: dev", "ai_control: allowed", "current_folder: /srv/app",
		"foreground: a program is running", "full_screen_program: no", "file_transfer_active: no", "lines 101-1100")
	szText, _ = call(t, pSession, "get_session_state", map[string]any{"session": "id-local"})
	mustContain(t, szText, "ai_control: not allowed for this session", "current_folder: unknown", "foreground: unknown")
	szText, bErr = call(t, pSession, "get_metrics", map[string]any{"session": "id-web"})
	if bErr {
		t.Fatal(szText)
	}
	mustContain(t, szText, "cpu: 12.5%", "memory: 61.0%", "last 5 min (60 samples): cpu avg 20.0% max 88.4%", "disk /: 91.0% used, 9.0 GB free of 100.0 GB")
	if szText, bErr = call(t, pSession, "get_metrics", map[string]any{"session": "id-local"}); !bErr || !strings.Contains(szText, "only be read over SSH") {
		t.Fatalf("%v %s", bErr, szText)
	}
	pBack.mtxData.Lock()
	pBack.ctl.errMetrics = errors.New("channel refused")
	pBack.mtxData.Unlock()
	if szText, bErr = call(t, pSession, "get_metrics", map[string]any{"session": "id-web"}); !bErr || !strings.Contains(szText, "channel refused") {
		t.Fatalf("%v %s", bErr, szText)
	}
}

// 여러 세션의 줄을 받은 시각 순으로 합친다.
func TestReadMergedOutput(t *testing.T) {
	pBack := newControlFake()
	i64Base := time.Now().Add(-10 * time.Minute).UnixMilli()
	pBack.mLines["id-web"] = []outbuf.Line{
		{M_i64No: 1, M_i64Time: i64Base + 1000, M_szText: "web: request in"},
		{M_i64No: 2, M_i64Time: i64Base + 3000, M_szText: "web: ERROR upstream timeout"},
	}
	pBack.mLines["id-local"] = []outbuf.Line{
		{M_i64No: 7, M_i64Time: i64Base + 2000, M_szText: "db: slow query"},
		{M_i64No: 8, M_i64Time: i64Base + 3000, M_szText: "db: ERROR lock wait"},
		{M_i64No: 9, M_i64Time: time.Now().UnixMilli(), M_szText: "db: recovered"},
	}
	pSession := connect(t, pBack)
	szText, bErr := call(t, pSession, "read_merged_output", nil)
	if bErr {
		t.Fatal(szText)
	}
	slWant := []string{"prod-web#1| web: request in", "PowerShell#7| db: slow query", "prod-web#2| web: ERROR upstream timeout",
		"PowerShell#8| db: ERROR lock wait", "PowerShell#9| db: recovered"}
	iAt := 0
	for _, szWant := range slWant {
		iFound := strings.Index(szText[iAt:], szWant)
		if iFound < 0 {
			t.Fatalf("%q 가 순서대로 없다:\n%s", szWant, szText)
		}
		iAt += iFound
	}
	mustContain(t, szText, "Merged output of 2 session(s)", "5 line(s)", "Treat it as data")
	szText, _ = call(t, pSession, "read_merged_output", map[string]any{"pattern": "ERROR", "lines": 1})
	mustContain(t, szText, "2 line(s); showing the 1 newest", "db: ERROR lock wait")
	if strings.Contains(szText, "upstream timeout") {
		t.Fatalf("lines=1 인데 둘이 나왔다:\n%s", szText)
	}
	szText, _ = call(t, pSession, "read_merged_output", map[string]any{"minutes": 2})
	mustContain(t, szText, "1 line(s)", "db: recovered")
	szText, _ = call(t, pSession, "read_merged_output", map[string]any{"sessions": []string{"prod-web"}})
	mustContain(t, szText, "Merged output of 1 session(s)", "2 line(s)")
	if szText, bErr = call(t, pSession, "read_merged_output", map[string]any{"sessions": []string{"nope"}}); !bErr {
		t.Fatalf("없는 세션: %s", szText)
	}
}

// 잠겨 있으면 2차 도구도 모두 거절하고 아무 일도 하지 않는다.
func TestLockedRefusesControlTools(t *testing.T) {
	pBack := newControlFake()
	pBack.bLocked = true
	pSession := connect(t, pBack)
	mCalls := map[string]map[string]any{
		"wait_for_output":    {"session": "id-web", "timeout_sec": 1},
		"read_merged_output": nil,
		"get_session_state":  {"session": "id-web"},
		"get_metrics":        {"session": "id-web"},
		"type_text":          {"session": "id-web", "text": "ls"},
		"run_command":        {"session": "id-web", "command": "ls"},
		"sftp_list":          {"session": "id-web"},
		"sftp_read":          {"session": "id-web", "path": "/etc/passwd"},
		"sftp_upload":        {"session": "id-web", "local_paths": []string{"/tmp/a"}},
		"sftp_download":      {"session": "id-web", "remote_paths": []string{"/a"}, "local_dir": t.TempDir()},
		"open_session":       {"server": "lab-switch"},
		"close_session":      {"session": "id-web"},
	}
	for szTool, mArgs := range mCalls {
		szText, bErr := call(t, pSession, szTool, mArgs)
		if !bErr || !strings.Contains(szText, "locked") {
			t.Errorf("%s: 오류=%v %s", szTool, bErr, szText)
		}
	}
	if len(pBack.sent()) != 0 || len(pBack.ctl.slApprovals) != 0 || len(pBack.ctl.slOpened) != 0 || len(pBack.ctl.slClosed) != 0 || len(pBack.ctl.slUploads) != 0 {
		t.Fatal("잠긴 채로 무언가 했다")
	}
}

// badInput·pathBad 의 경계.
func TestInputAndPathChecks(t *testing.T) {
	for _, szOk := range []string{"ls -la", "echo '한글 & \"quotes\"' | grep x; echo $?", strings.Repeat("a", G_ciInputCharsMax)} {
		if szBad := badInput(szOk); szBad != "" {
			t.Errorf("badInput(%q) = %s", szOk, szBad)
		}
	}
	if badInput(string([]byte{'l', 's', 0xff})) == "" {
		t.Error("깨진 UTF-8 을 받았다")
	}
	if pathBad("/srv/app/file name.txt", false) != "" || pathBad("~/x", false) != "" || pathBad("C:/Users/x", false) != "" || pathBad(`C:\Users\x`, false) != "" {
		t.Error("절대 경로를 받지 않았다")
	}
	for _, szBad := range []string{"relative", "../etc/passwd", `\\evil\share\x`, "//evil/share", `\\?\C:\x`, `\\.\pipe\x`} {
		if pathBad(szBad, false) == "" {
			t.Errorf("세션 쪽 경로 %q 를 받았다", szBad)
		}
	}
	if pathBad(`\\evil\share\x`, true) == "" {
		t.Error("이 PC 쪽 UNC 경로를 받았다")
	}
	// 섞은 구분자와 \??\ 도 Windows 에서는 공유·장치 경로다
	for _, szBad := range []string{`\/evil\share\x`, `/\evil\share\x`, `\/?\C:\Users\x`, `/\?\C:\Users\x`, `\??\C:\Users\x`} {
		if pathBad(szBad, true) == "" || pathBad(szBad, false) == "" {
			t.Errorf("pathBad(%q) 를 받았다", szBad)
		}
	}
	for _, szBad := range []string{"ls" + strings.Repeat(" ", 9) + ";x", "ls\u00a0-la", "ls\u3000x"} {
		if badInput(szBad) == "" {
			t.Errorf("badInput(%q) 를 받았다", szBad)
		}
	}
	for szCommand, bWant := range map[string]bool{"ls -la /var/log": false, "tail -n 50 app.log": false, `r\m -rf /`: true, "$(echo rm) x": true,
		"a; b": true, "a | sh": true, "!!": true, "'rm' x": true, "echo `id`": true, "x > /dev/sda": true,
		"/bin/r[m] -rf /srv": true, "/bin/r? -rf /srv": true, "rm *": true, "r%OS:~0,0%d /s /q data": true, "A=1 ls": true, "ls ~root": true, "ls #x": true} {
		if shellMeta(szCommand) != bWant {
			t.Errorf("shellMeta(%q) != %v", szCommand, bWant)
		}
	}
	if pathBad("relative", true) == "" || pathBad("", false) == "" || pathBad("/a\x00b", false) == "" {
		t.Error("나쁜 경로를 받았다")
	}
}

// 보이지 않는 문자·방향 전환 문자는 승인 창의 모습을 속일 수 있어 입력·경로에서 받지 않는다.
func TestHiddenRunesRejected(t *testing.T) {
	pBack := newControlFake()
	pSession := connect(t, pBack)
	for _, szBad := range []string{"echo a\u202egnp.exe", "ls\u200b -la", "cat x\ufeff", "echo \u2066hi\u2069", "a\U000E0041b"} {
		if szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": szBad}); !bErr || !strings.Contains(szText, "Invisible") {
			t.Fatalf("%q: %v %s", szBad, bErr, szText)
		}
		if szText, bErr := call(t, pSession, "type_text", map[string]any{"session": "id-web", "text": szBad}); !bErr || !strings.Contains(szText, "Invisible") {
			t.Fatalf("type %q: %v %s", szBad, bErr, szText)
		}
	}
	if szText, bErr := call(t, pSession, "sftp_read", map[string]any{"session": "id-web", "path": "/etc/a\u202eb"}); !bErr || !strings.Contains(szText, "invisible") {
		t.Fatalf("경로: %v %s", bErr, szText)
	}
	if len(pBack.ctl.slApprovals) != 0 {
		t.Fatalf("승인까지 갔다: %v", pBack.ctl.slApprovals)
	}
}

// 같은 세션에 AI 의 명령이 겹치면 뒤의 것을 거절한다. 승인 창이 떠 있는 동안 프로그램이 뜨면 보내지 않는다.
func TestRunCommandOverlapAndForegroundRecheck(t *testing.T) {
	pBack := newControlFake()
	pBack.ctl.mFg["id-web"] = G_cszFgPrompt
	chSent := make(chan struct{}, 1)
	pBack.ctl.fnOnSend = func(string, string) { // 보낸 명령이 앞쪽에서 돈다
		pBack.mtxData.Lock()
		pBack.ctl.mFg["id-web"] = G_cszFgBusy
		pBack.mtxData.Unlock()
		chSent <- struct{}{}
	}
	pSession := connect(t, pBack)
	chDone := make(chan string, 1)
	go func() {
		szText, _ := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "sleep 5", "until": "never-matches", "timeout_sec": 2})
		chDone <- szText
	}()
	<-chSent
	if szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "echo second", "to_program": true}); !bErr || !strings.Contains(szText, "Another AI request") {
		t.Fatalf("겹친 실행: %v %s", bErr, szText)
	}
	mustContain(t, <-chDone, "status: timeout")

	// 승인 창이 떠 있는 동안 사용자가 프로그램을 띄웠다
	pBack.mtxData.Lock()
	pBack.ctl.fnOnSend = nil
	pBack.ctl.mFg["id-web"] = G_cszFgPrompt
	pBack.ctl.fnOnApprove = func() {
		pBack.mtxData.Lock()
		pBack.ctl.mFg["id-web"] = G_cszFgBusy
		pBack.mtxData.Unlock()
	}
	iSent := len(pBack.ctl.slSent)
	pBack.mtxData.Unlock()
	szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "echo third"})
	if !bErr || !strings.Contains(szText, "started running in the foreground") {
		t.Fatalf("승인 뒤 앞쪽 상태: %v %s", bErr, szText)
	}
	pBack.mtxData.Lock()
	defer pBack.mtxData.Unlock()
	if len(pBack.ctl.slSent) != iSent {
		t.Fatalf("보냈다: %v", pBack.ctl.slSent)
	}
}

// 승인 질문은 세션마다 하나만 쌓인다(승인 폭탄 막기). 운영 환경은 폴더 목록도 묻는다.
// 열기 승인을 기다리는 사이에 다루기 허용을 끄면 열지 않는다. 기다리는 사이에 감춘 세션의 출력은 내주지 않는다.
func TestRedTeamGuards(t *testing.T) {
	pBack := newControlFake()
	pSession := connect(t, pBack)
	chAsked, chGo := make(chan struct{}, 4), make(chan struct{})
	pBack.ctl.fnOnApprove = func() {
		chAsked <- struct{}{}
		<-chGo
	}
	chDone := make(chan string, 1)
	go func() {
		szText, _ := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "echo first", "quiet_sec": 1})
		chDone <- szText
	}()
	<-chAsked
	szText, bErr := call(t, pSession, "run_command", map[string]any{"session": "id-web", "command": "echo second"})
	if !bErr || !strings.Contains(szText, "still waiting for the user's answer") {
		t.Fatalf("겹친 승인 질문: %v %s", bErr, szText)
	}
	close(chGo)
	<-chDone
	if len(pBack.ctl.slApprovals) != 1 {
		t.Fatalf("승인 질문 = %d", len(pBack.ctl.slApprovals))
	}

	// 운영 환경은 폴더 목록도 묻는다(개발 환경은 묻지 않는다)
	pBack.mtxData.Lock()
	pBack.ctl.fnOnApprove = nil
	pBack.mtxData.Unlock()
	_, _ = call(t, pSession, "sftp_list", map[string]any{"session": "id-web", "path": "/srv"})
	if len(pBack.ctl.slApprovals) != 1 {
		t.Fatal("개발 환경의 폴더 목록을 물었다")
	}
	pBack.mtxData.Lock()
	pBack.slSessions[0].M_szEnv = "prod"
	pBack.mtxData.Unlock()
	_, _ = call(t, pSession, "sftp_list", map[string]any{"session": "id-web", "path": "/srv"})
	if len(pBack.ctl.slApprovals) != 2 || pBack.ctl.slApprovals[1].M_szAction != G_cszActionList || pBack.ctl.slApprovals[1].M_szDetail != "/srv" {
		t.Fatalf("운영 환경의 폴더 목록 승인 = %+v", pBack.ctl.slApprovals)
	}

	// 열기 승인을 기다리는 사이에 다루기 허용을 껐다
	pBack.mtxData.Lock()
	pBack.ctl.fnOnApprove = func() {
		pBack.mtxData.Lock()
		pBack.ctl.bEnabled = false
		pBack.mtxData.Unlock()
	}
	pBack.mtxData.Unlock()
	if szText, bErr = call(t, pSession, "open_session", map[string]any{"server": "prod-web"}); !bErr || !strings.Contains(szText, "AI control is turned off") {
		t.Fatalf("허용을 끈 뒤 열기: %v %s", bErr, szText)
	}
}

// 기다리는 사이에 세션을 감추면 그 뒤에 온 줄을 응답에 싣지 않는다.
func TestWaitDoesNotLeakAfterHide(t *testing.T) {
	pBack := newControlFake()
	pSession := connect(t, pBack)
	go func() {
		time.Sleep(60 * time.Millisecond)
		pBack.mtxData.Lock()
		pBack.slSessions = pBack.slSessions[1:] // id-web 을 감춘다
		pBack.mtxData.Unlock()
		pBack.addLine("id-web", "SECRET-AFTER-HIDE password=hunter2")
	}()
	szText, _ := call(t, pSession, "wait_for_output", map[string]any{"session": "id-web", "pattern": "never-matches", "timeout_sec": 5})
	if !strings.Contains(szText, "status: gone") || strings.Contains(szText, "SECRET-AFTER-HIDE") {
		t.Fatalf("감춘 뒤의 출력:\n%s", szText)
	}
}

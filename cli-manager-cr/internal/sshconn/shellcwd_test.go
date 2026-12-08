package sshconn

import (
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// cwdOut 은 G_cszShellCwdCommand 의 출력을 만드는 시험 도우미다.
type cwdOut struct {
	iSelf   int
	slLines []string
	slTmux  []string
	bNoEnd  bool
}

// proc 은 @@P 한 줄(과 폴더가 있으면 @@C 한 줄)을 더한다. 프로세스 그룹은 pid 와 같게 둔다.
func (out *cwdOut) proc(iPid int, iPpid int, iSid int, iTty int, iTpgid int, szCwd string) *cwdOut {
	out.slLines = append(out.slLines, "@@P "+strings.Join([]string{
		strconv.Itoa(iPid), strconv.Itoa(iPpid), strconv.Itoa(iPid), strconv.Itoa(iSid), strconv.Itoa(iTty), strconv.Itoa(iTpgid)}, " "))
	if iTty != 0 {
		out.slLines = append(out.slLines, "@@C "+strconv.Itoa(iPid)+" "+szCwd)
	}
	return out
}

func (out *cwdOut) String() string {
	slAll := append([]string{"@@SELF " + strconv.Itoa(out.iSelf)}, out.slLines...)
	slAll = append(slAll, "@@T")
	slAll = append(slAll, out.slTmux...)
	if !out.bNoEnd {
		slAll = append(slAll, "@@END")
	}
	return strings.Join(slAll, "\n") + "\n"
}

// 시험에 쓰는 번호: 이 연결의 sshd 3990, 로그인 셸 4000(/dev/pts/0 = 34816), sftp 4100, 명령을 돌린 sh 5000.
const (
	g_ciTestSshd  = 3990
	g_ciTestShell = 4000
	g_ciTestPts0  = 34816
	g_ciTestPts1  = 34817
)

// base 는 프롬프트에서 기다리는 로그인 셸 하나와 sftp·exec 채널이 있는 연결이다.
func cwdBase(szShellCwd string, iTpgid int) *cwdOut {
	out := &cwdOut{iSelf: 5000}
	out.proc(g_ciTestShell, g_ciTestSshd, g_ciTestShell, g_ciTestPts0, iTpgid, szShellCwd)
	out.proc(4100, g_ciTestSshd, 4100, 0, -1, "")
	out.proc(5000, g_ciTestSshd, 5000, 0, -1, "")
	return out
}

func wantCwd(t *testing.T, szName string, szOut string, szWant string) {
	t.Helper()
	szGot, bOk := ParseShellCwd(szOut)
	if bOk != (szWant != "") || szGot != szWant {
		t.Errorf("%s: ParseShellCwd = %q %v, 기대 %q\n%s", szName, szGot, bOk, szWant, szOut)
	}
}

// 프롬프트에 있는 셸: 로그인 셸의 폴더. 공백이 있는 경로도 그대로.
func TestShellCwdAtPrompt(t *testing.T) {
	wantCwd(t, "프롬프트", cwdBase("/home/u/work", g_ciTestShell).String(), "/home/u/work")
	wantCwd(t, "공백 경로", cwdBase("/home/u/my docs/a b", g_ciTestShell).String(), "/home/u/my docs/a b")
	// 줄 끝이 CRLF 여도 같다.
	wantCwd(t, "CRLF", strings.ReplaceAll(cwdBase("/srv/app", g_ciTestShell).String(), "\n", "\r\n"), "/srv/app")
}

// 로그인 셸이 sh 로 바꿔 타지 않고 `셸 -c` 로 남아 있으면(zsh·csh·dash) 한 단계 더 올라가 찾는다.
func TestShellCwdThroughWrapper(t *testing.T) {
	out := &cwdOut{iSelf: 5001}
	out.proc(g_ciTestShell, g_ciTestSshd, g_ciTestShell, g_ciTestPts0, g_ciTestShell, "/opt/svc")
	out.proc(5000, g_ciTestSshd, 5000, 0, -1, "") // 로그인 셸 -c
	out.proc(5001, 5000, 5000, 0, -1, "")         // 그 안의 sh
	wantCwd(t, "감싼 셸", out.String(), "/opt/svc")
}

// 터미널 앞에서 다른 프로그램이 돌고 있으면 그 프로그램의 폴더(안에서 다시 띄운 셸에서 cd 한 경우).
// 그 프로그램의 폴더를 읽을 수 없으면(sudo 로 바꾼 사용자 — 줄이 없다) 로그인 셸의 폴더.
func TestShellCwdForeground(t *testing.T) {
	out := cwdBase("/home/u", 4200)
	out.proc(4200, g_ciTestShell, g_ciTestShell, g_ciTestPts0, 4200, "/data/app")
	wantCwd(t, "안쪽 셸", out.String(), "/data/app")
	wantCwd(t, "읽을 수 없는 앞쪽 프로그램", cwdBase("/home/u/run", 4300).String(), "/home/u/run")
	// 앞쪽 프로그램의 폴더가 지워졌으면 로그인 셸의 폴더.
	out = cwdBase("/home/u", 4200)
	out.proc(4200, g_ciTestShell, g_ciTestShell, g_ciTestPts0, 4200, "/tmp/build (deleted)")
	wantCwd(t, "지워진 폴더", out.String(), "/home/u")
}

// tmux 가 이 터미널에 붙어 있으면 지금 보이는 tmux 창의 폴더. 다른 터미널의 tmux 는 보지 않는다.
func TestShellCwdTmux(t *testing.T) {
	out := cwdBase("/home/u", 4200)
	out.proc(4200, g_ciTestShell, g_ciTestShell, g_ciTestPts0, 4200, "/home/u") // tmux 클라이언트
	out.proc(4500, 4400, 4500, 34818, 4500, "/var/log/nginx")                   // tmux 안의 셸(pts/2)
	out.slTmux = []string{"/dev/pts/7|/etc", "/dev/pts/0|/var/log/nginx"}
	wantCwd(t, "tmux", out.String(), "/var/log/nginx")
	out.slTmux = []string{"/dev/pts/7|/etc"}
	wantCwd(t, "다른 터미널의 tmux", out.String(), "/home/u")
	out.slTmux = []string{"/dev/pts/0|"} // 옛 tmux: 폴더를 모른다
	wantCwd(t, "폴더 없는 tmux", out.String(), "/home/u")
}

// 같은 사용자의 다른 접속(다른 sshd 아래의 셸)은 고르지 않는다.
func TestShellCwdIgnoresOtherConnections(t *testing.T) {
	out := cwdBase("/home/u/mine", g_ciTestShell)
	out.proc(3100, 3000, 3100, g_ciTestPts1, 3100, "/home/u/other")
	wantCwd(t, "다른 접속", out.String(), "/home/u/mine")
}

// 알 수 없는 경우: 끝 표지가 없음, /proc 이 없는 서버(줄이 없음), 터미널을 가진 셸이 없음·둘 이상, 폴더가 절대 경로가 아님.
func TestShellCwdUnknown(t *testing.T) {
	out := cwdBase("/home/u", g_ciTestShell)
	out.bNoEnd = true
	wantCwd(t, "끝 표지 없음", out.String(), "")
	wantCwd(t, "/proc 없음", "@@SELF 5000\n@@T\n@@END\n", "")
	wantCwd(t, "빈 출력", "", "")

	out = &cwdOut{iSelf: 5000}
	out.proc(4100, g_ciTestSshd, 4100, 0, -1, "")
	out.proc(5000, g_ciTestSshd, 5000, 0, -1, "")
	wantCwd(t, "셸 없음", out.String(), "")

	out = cwdBase("/home/u/a", g_ciTestShell)
	out.proc(4050, g_ciTestSshd, 4050, g_ciTestPts1, 4050, "/home/u/b")
	wantCwd(t, "셸 둘", out.String(), "")

	wantCwd(t, "상대 경로", cwdBase("work", g_ciTestShell).String(), "")

	// 세션 리더가 아닌 터미널 프로세스(다른 것의 자식이 다시 붙은 경우)는 로그인 셸로 보지 않는다.
	out = &cwdOut{iSelf: 5000}
	out.proc(4000, g_ciTestSshd, 3900, g_ciTestPts0, 4000, "/home/u")
	out.proc(5000, g_ciTestSshd, 5000, 0, -1, "")
	wantCwd(t, "세션 리더 아님", out.String(), "")

	// init(1) 바로 아래까지 올라가면 멈춘다 — 1 의 자식 가운데서 셸을 고르지 않는다.
	out = &cwdOut{iSelf: 5000}
	out.proc(4000, 1, 4000, g_ciTestPts0, 4000, "/home/u")
	out.proc(5000, 1, 5000, 0, -1, "")
	wantCwd(t, "init 의 자식", out.String(), "")
}

func TestPtsPath(t *testing.T) {
	cases := []struct {
		iTty   int
		szWant string
	}{
		{34816, "/dev/pts/0"},
		{34817, "/dev/pts/1"},
		{0x10882c, "/dev/pts/300"}, // 부 번호의 위쪽 비트는 20번 비트부터다
		{1025, ""},                 // tty1 (주 번호 4)
		{0, ""},
		{-1, ""},
	}
	for _, c := range cases {
		if szGot := ptsPath(c.iTty); szGot != c.szWant {
			t.Errorf("ptsPath(%d) = %q, 기대 %q", c.iTty, szGot, c.szWant)
		}
	}
}

// 명령은 어떤 로그인 셸에서도 한 줄 sh -c '…' 이다: 안에 작은따옴표·느낌표(csh)·줄바꿈이 없다.
func TestShellCwdCommandPortable(t *testing.T) {
	szInner := strings.TrimSuffix(strings.TrimPrefix(G_cszShellCwdCommand, "sh -c '"), "'")
	if szInner == G_cszShellCwdCommand || strings.ContainsAny(szInner, "'!\n\r") {
		t.Fatalf("명령 = %s", G_cszShellCwdCommand)
	}
	for _, szMark := range []string{"@@SELF", "@@P", "@@C", "@@T", "@@END"} {
		if !strings.Contains(szInner, szMark) {
			t.Fatalf("%s 가 없음", szMark)
		}
	}
}

// 실제 SSH exec 채널 위에서 명령이 sh 문법 오류 없이 끝까지 돌고(@@END), 자기 자신의 줄을 내는지 본다.
// 이 PC 의 sh 가 /proc/<pid>/stat 을 주지 않으면(리눅스·Git Bash 가 아니면) 건너뛴다.
// 터미널을 가진 셸을 찾는 부분은 실제 서버가 있어야 한다(shellcwd_realserver_test.go).
func TestShellCwdCommandRuns(t *testing.T) {
	if _, errLook := exec.LookPath("sh"); errLook != nil {
		t.Skip("sh 가 없다")
	}
	if bOut, errProc := exec.Command("sh", "-c", `read -r s </proc/$$/stat; echo "$s"`).Output(); errProc != nil || !strings.Contains(string(bOut), ")") {
		t.Skip("/proc/<pid>/stat 이 없다")
	}
	client, stop := startExecServer(t, filepath.ToSlash(t.TempDir()))
	defer stop()
	pConn := &Conn{Client: client}
	bOut, errRun := pConn.OutputTimeout(G_cszShellCwdCommand, 20*time.Second)
	if errRun != nil {
		t.Fatalf("명령 실패: %v", errRun)
	}
	szOut := strings.ReplaceAll(string(bOut), "\r\n", "\n")
	if !strings.HasSuffix(szOut, "@@T\n@@END\n") && !strings.Contains(szOut, "\n@@END\n") {
		t.Fatalf("끝 표지가 없음:\n%s", szOut)
	}
	var szSelf string
	for _, szLine := range strings.Split(szOut, "\n") {
		if strings.HasPrefix(szLine, "@@SELF ") {
			szSelf = strings.TrimSpace(szLine[len("@@SELF "):])
		}
	}
	if szSelf == "" || !strings.Contains(szOut, "\n@@P "+szSelf+" ") {
		t.Fatalf("자기 자신의 줄(@@P %s …)이 없음:\n%s", szSelf, szOut)
	}
	// 해석은 실패 없이 끝나야 한다(이 PC 에는 같은 부모 아래 터미널 셸이 없으니 보통 "모름").
	_, _ = ParseShellCwd(szOut)
}

// 앞쪽 상태: 셸이 앞이면 prompt, 다른 프로그램이 앞이면 busy, tmux 안이거나 셸을 못 찾으면 unknown (D220).
func TestShellStateForeground(t *testing.T) {
	if st := ParseShellState(cwdBase("/home/u", g_ciTestShell).String()); st.M_szForeground != G_cszFgPrompt || st.M_szCwd != "/home/u" {
		t.Fatalf("프롬프트: %+v", st)
	}
	out := cwdBase("/home/u", 4200)
	out.proc(4200, g_ciTestShell, 4200, g_ciTestPts0, 4200, "/srv/build") // 앞에서 도는 make
	if st := ParseShellState(out.String()); st.M_szForeground != G_cszFgBusy || st.M_szCwd != "/srv/build" {
		t.Fatalf("실행 중: %+v", st)
	}
	out.slTmux = []string{"/dev/pts/0|/var/log"}
	if st := ParseShellState(out.String()); st.M_szForeground != G_cszFgUnknown || st.M_szCwd != "/var/log" {
		t.Fatalf("tmux: %+v", st)
	}
	if st := ParseShellState("garbage"); st.M_szForeground != G_cszFgUnknown || st.M_szCwd != "" {
		t.Fatalf("모름: %+v", st)
	}
}

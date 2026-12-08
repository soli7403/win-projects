//go:build realserver

package sshconn

// 실제 리눅스 SSH 서버에서 터미널 셸의 현재 폴더 읽기를 확인한다 (file-panel.md §2.6, D217). 평소 시험에는 들어가지 않는다.
//
//	DT_HOST=<서버> DT_USER=<계정> DT_KEY=<개인 키 파일>   (또는 DT_PASS=<비밀번호>)
//	go test -tags realserver -count=1 -v -run TestRealServerShellCwd ./internal/sshconn/
//
// 서버에 파일을 만들지 않는다. 터미널 채널(PTY 셸)을 열어 cd 를 입력하고, 별개의 exec 채널로 읽은 폴더와 견준다.
// tmux 가 있으면 이름 dtcwd-<pid> 인 tmux 세션을 잠깐 만들었다가 지운다.

import (
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func realDialShellCwd(t *testing.T) *ssh.Client {
	t.Helper()
	szHost, szUser := os.Getenv("DT_HOST"), os.Getenv("DT_USER")
	if szHost == "" || szUser == "" {
		t.Skip("DT_HOST·DT_USER 가 없음")
	}
	var slAuth []ssh.AuthMethod
	if szKey := os.Getenv("DT_KEY"); szKey != "" {
		bKey, errRead := os.ReadFile(szKey)
		if errRead != nil {
			t.Fatal(errRead)
		}
		signer, errParse := ssh.ParsePrivateKey(bKey)
		if errParse != nil {
			t.Fatal(errParse)
		}
		slAuth = append(slAuth, ssh.PublicKeys(signer))
	}
	if szPass := os.Getenv("DT_PASS"); szPass != "" {
		slAuth = append(slAuth, ssh.Password(szPass))
	}
	if !strings.Contains(szHost, ":") {
		szHost = net.JoinHostPort(szHost, "22")
	}
	client, errDial := ssh.Dial("tcp", szHost, &ssh.ClientConfig{User: szUser, Auth: slAuth,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 10 * time.Second})
	if errDial != nil {
		t.Fatalf("접속 실패: %v", errDial)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

// waitShellCwd 는 읽은 폴더가 szWant 가 될 때까지(입력한 cd 가 셸에서 실행될 때까지) 기다린다.
func waitShellCwd(t *testing.T, pConn *Conn, szStep string, szWant string) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	var szGot string
	var bOk bool
	for time.Now().Before(deadline) {
		if szGot, bOk = pConn.ShellCwd(); bOk && szGot == szWant {
			t.Logf("%s: %s", szStep, szGot)
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	bRaw, _ := pConn.OutputTimeout(G_cszShellCwdCommand, g_durShellCwd)
	t.Fatalf("%s: ShellCwd = %q %v, 기대 %q\n%s", szStep, szGot, bOk, szWant, bRaw)
}

func TestRealServerShellCwd(t *testing.T) {
	client := realDialShellCwd(t)
	pConn := &Conn{Client: client}
	bHome, errHome := pConn.OutputTimeout("pwd", 5*time.Second)
	szHome := strings.TrimSpace(string(bHome))
	if errHome != nil || !strings.HasPrefix(szHome, "/") {
		t.Fatalf("홈을 읽지 못함: %q %v", szHome, errHome)
	}

	shell, errShell := OpenShell(pConn, "", 120, 32)
	if errShell != nil {
		t.Fatal(errShell)
	}
	defer shell.Close()
	go func() { // 셸 출력은 읽어서 버린다(읽지 않으면 셸이 멈춘다)
		bBuf := make([]byte, 4096)
		for {
			if _, errRead := shell.Read(bBuf); errRead != nil {
				return
			}
		}
	}()
	send := func(szLine string) {
		t.Helper()
		if errWrite := shell.Write([]byte(szLine + "\r")); errWrite != nil {
			t.Fatal(errWrite)
		}
	}

	waitShellCwd(t, pConn, "로그인 직후(홈)", szHome)
	send("cd /usr/share")
	waitShellCwd(t, pConn, "cd 한 뒤", "/usr/share")
	// 안에서 다시 띄운 셸에서 옮기면 그 셸의 폴더, 나오면 원래 셸의 폴더.
	send("sh")
	send("cd /var")
	waitShellCwd(t, pConn, "안쪽 셸", "/var")
	send("exit")
	waitShellCwd(t, pConn, "안쪽 셸에서 나온 뒤", "/usr/share")

	// tmux 가 있으면: tmux 안에서 옮긴 폴더(지금 보이는 창의 폴더)를 읽는다.
	bTmux, _ := pConn.OutputTimeout("command -v tmux", 5*time.Second)
	if strings.TrimSpace(string(bTmux)) == "" {
		t.Log("tmux 가 없어 tmux 확인은 건너뜀")
		return
	}
	szName := "dtcwd-" + strconv.Itoa(os.Getpid())
	t.Cleanup(func() { _, _ = pConn.OutputTimeout("tmux kill-session -t "+szName, 5*time.Second) })
	send("tmux new-session -s " + szName)
	time.Sleep(1500 * time.Millisecond) // tmux 가 뜨고 안쪽 셸이 프롬프트를 낼 때까지
	send("cd /etc")
	waitShellCwd(t, pConn, "tmux 안", "/etc")
}

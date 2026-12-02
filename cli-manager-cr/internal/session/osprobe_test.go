package session

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// 서버 OS 읽기 (D178): 짧은 이름은 OS 가 내는 대소문자 그대로, 길지 않게.
func TestParseOsProbe(t *testing.T) {
	slCases := []struct {
		szName   string
		szBlock  string
		szWant   string
		szDetail string
	}{
		{"rocky", "NAME=\"Rocky Linux\"\nVERSION_ID=\"9.8\"\nPRETTY_NAME=\"Rocky Linux 9.8 (Blue Onyx)\"\nLinux 5.14.0-570.el9.x86_64 x86_64\n",
			"Rocky 9.8", "Rocky Linux 9.8 (Blue Onyx) · Linux 5.14.0-570.el9.x86_64 x86_64"},
		{"ubuntu", "PRETTY_NAME=\"Ubuntu 22.04.4 LTS\"\nNAME=\"Ubuntu\"\nVERSION_ID=\"22.04\"\nLinux 6.5.0-41-generic x86_64\n",
			"Ubuntu 22.04", "Ubuntu 22.04.4 LTS · Linux 6.5.0-41-generic x86_64"},
		{"centos7", "NAME=\"CentOS Linux\"\nVERSION_ID=\"7\"\nPRETTY_NAME=\"CentOS Linux 7 (Core)\"\nLinux 3.10.0-1160.el7.x86_64 x86_64\n", "CentOS 7", ""},
		{"debian", "PRETTY_NAME=\"Debian GNU/Linux 12 (bookworm)\"\nNAME=\"Debian GNU/Linux\"\nVERSION_ID=\"12\"\n", "Debian 12", "Debian GNU/Linux 12 (bookworm)"},
		{"rhel", "NAME=\"Red Hat Enterprise Linux\"\nVERSION_ID=\"9.4\"\n", "RHEL 9.4", ""},
		{"arch no version", "NAME=\"Arch Linux\"\nPRETTY_NAME=\"Arch Linux\"\n", "Arch", ""},
		{"alpine unquoted", "NAME=\"Alpine Linux\"\nVERSION_ID=3.19.1\n", "Alpine 3.19.1", ""},
		{"freebsd uname", "FreeBSD 14.1-RELEASE amd64\n", "FreeBSD 14.1", "FreeBSD 14.1-RELEASE amd64"},
		{"macos uname", "Darwin 23.5.0 arm64\n", "macOS", ""},
		{"old linux", "grep: /etc/os-release: No such file or directory\nLinux 2.6.32-754.el6.x86_64 x86_64\n", "Linux 2.6", ""},
		{"long name clipped", "NAME=\"Some Very Long Distribution Name\"\nVERSION_ID=\"2024.10.1\"\n", "Some Very Long Dist…", ""},
	}
	for _, c := range slCases {
		info, bOk := ParseOsProbe(c.szBlock)
		if !bOk || info.Name != c.szWant {
			t.Errorf("%s: 이름 %q (ok=%v), 기대 %q", c.szName, info.Name, bOk, c.szWant)
		}
		if c.szDetail != "" && info.Detail != c.szDetail {
			t.Errorf("%s: 설명 %q, 기대 %q", c.szName, info.Detail, c.szDetail)
		}
		if n := len([]rune(info.Name)); n > g_ciOsNameMaxRunes {
			t.Errorf("%s: 이름이 %d 글자 — %d 글자를 넘으면 안 됨", c.szName, n, g_ciOsNameMaxRunes)
		}
	}
	// 명령이 없는 장비(오류만 나옴)는 알 수 없음
	if _, bOk := ParseOsProbe("sh: grep: not found\nsh: uname: not found\n"); bOk {
		t.Error("OS 를 알 수 없는 출력은 false 여야 함")
	}
}

// 서버가 되돌려 보이는 명령 줄(에코)에는 이어진 표지가 없어야 한다 — 표지 사이를 명령 줄로 착각하지 않게.
func TestOsProbeCommandEchoHasNoMarker(t *testing.T) {
	if strings.Contains(G_cszOsProbeCommand, G_cszOsProbeBegin) || strings.Contains(G_cszOsProbeCommand, G_cszOsProbeEnd) {
		t.Fatal("명령 줄에 표지가 그대로 들어 있으면 에코를 결과로 읽는다")
	}
	if strings.Contains(G_cszOsProbeCommand, "2>") || strings.Contains(G_cszOsProbeCommand, ">/dev/null") {
		t.Fatal("csh·tcsh 에서 실패하는 리다이렉션을 쓰지 않는다")
	}
	if !strings.HasPrefix(G_cszOsProbeCommand, " ") {
		t.Fatal("셸 기록에 남지 않게 앞에 공백")
	}
}

// 확인 창이 보여 주는 명령(프런트 OS_PROBE_COMMAND)이 실제로 보내는 명령과 같아야 한다.
func TestOsProbeCommandMatchesFrontend(t *testing.T) {
	bSrc, errRead := os.ReadFile(filepath.Join("..", "..", "frontend", "src", "lib", "osProbe.ts"))
	if errRead != nil {
		t.Fatal(errRead)
	}
	// TS 템플릿 문자열 안에서는 역슬래시를 두 번 쓴다.
	szWant := "export const OS_PROBE_COMMAND = `" + strings.ReplaceAll(G_cszOsProbeCommand, `\`, `\\`) + "`;"
	if !strings.Contains(strings.ReplaceAll(string(bSrc), "\r\n", "\n"), szWant) {
		t.Fatalf("frontend/src/lib/osProbe.ts 의 OS_PROBE_COMMAND 가 다름 — 기대:\n%s", szWant)
	}
}

// 지금 창에 명령을 입력하고, 에코 + ANSI 색 + 조각으로 나뉜 표지를 거쳐 결과를 읽는다.
func TestReadOsTypesIntoShell(t *testing.T) {
	rec := &eventRecorder{}
	pManager := NewManager(rec.emit)
	transport := newFakeTransport()
	info, errOpen := pManager.Open(sshConfig(func(func(string)) (Transport, error) { return transport, nil }, false))
	if errOpen != nil {
		t.Fatal(errOpen)
	}
	waitUntil(t, func() bool { return rec.hasState(G_cszStateConnected) }, time.Second)
	pSession, _ := pManager.Get(info.M_szId)

	type result struct {
		info OsInfo
		err  error
	}
	chResult := make(chan result, 1)
	go func() {
		osInfo, errRead := pSession.ReadOs()
		chResult <- result{osInfo, errRead}
	}()
	waitUntil(t, func() bool {
		transport.mtxData.Lock()
		defer transport.mtxData.Unlock()
		return len(transport.slWrites) > 0
	}, time.Second)
	transport.mtxData.Lock()
	szSent := transport.slWrites[0]
	transport.mtxData.Unlock()
	if szSent != G_cszOsProbeCommand+"\r" {
		t.Fatalf("보낸 입력 %q", szSent)
	}
	// 에코(표지 없음) → 표지가 두 조각에 걸쳐 옴 → 색 입힌 줄 → 끝 표지 → 프롬프트
	transport.chIn <- []byte(G_cszOsProbeCommand + "\r\n__DT_OS")
	transport.chIn <- []byte("_B__\r\nNAME=\"Rocky Linux\"\r\nVERSION_ID=\"9.8\"\r\n\x1b[1mLinux 5.14.0 x86_64\x1b[0m\r\n__DT_OS_E__\r\n[kai@juniper ~]$ ")
	select {
	case r := <-chResult:
		if r.err != nil || r.info.Name != "Rocky 9.8" {
			t.Fatalf("결과 %+v, 오류 %v", r.info, r.err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("결과가 오지 않음")
	}
	if pSession.Snapshot().M_szRemoteOs != "Rocky 9.8" {
		t.Fatal("세션 정보 remoteOs 가 바뀌어야 함")
	}
	// 출력은 화면에 그대로 간다 (지금 창에서 실행했음이 보인다)
	waitUntil(t, func() bool { return strings.Contains(rec.output(), "[kai@juniper ~]$") }, time.Second)
	pManager.Close(info.M_szId)
}

// bgTransport 는 별개 채널(exec)로 명령을 실행할 수 있는 가짜 SSH 연결이다 (session.BackgroundRunner).
type bgTransport struct {
	*fakeTransport
	mtxBg    sync.Mutex
	slCmds   []string
	szOut    string
	errOut   error
	chCalled chan struct{}
}

func newBgTransport(szOut string, errOut error) *bgTransport {
	return &bgTransport{fakeTransport: newFakeTransport(), szOut: szOut, errOut: errOut, chCalled: make(chan struct{}, 8)}
}

func (pBg *bgTransport) BackgroundOutput(szCommand string, durTimeout time.Duration) (string, error) {
	pBg.mtxBg.Lock()
	pBg.slCmds = append(pBg.slCmds, szCommand)
	pBg.mtxBg.Unlock()
	pBg.chCalled <- struct{}{}
	return pBg.szOut, pBg.errOut
}

func (pBg *bgTransport) mainWrites() int {
	pBg.mtxData.Lock()
	defer pBg.mtxData.Unlock()
	return len(pBg.slWrites)
}

// 백그라운드 읽기(D180): SSH 는 창이 열릴 때 한 번 별개 채널로 읽고 메인 창에는 아무것도 보내지 않는다. 읽으면 머리글(remoteOs)을 바꾼다.
func TestBackgroundOsOncePerWindow(t *testing.T) {
	rec := &eventRecorder{}
	pManager := NewManager(rec.emit)
	// exec 출력에는 에코가 없고, .bashrc 가 찍은 글이 앞에 섞일 수 있다
	transport := newBgTransport("Welcome!\n__DT_OS_B__\nNAME=\"Rocky Linux\"\nVERSION_ID=\"9.8\"\nPRETTY_NAME=\"Rocky Linux 9.8 (Blue Onyx)\"\nLinux 5.14.0 x86_64\n__DT_OS_E__\n", nil)
	type result struct {
		info OsInfo
		err  error
	}
	chResult := make(chan result, 4)
	cfg := sshConfig(func(func(string)) (Transport, error) { return transport, nil }, true)
	cfg.StartupInput = "tmux new -A -s main\r"
	cfg.StartupDelay = time.Millisecond
	cfg.AutoReadOs = true
	cfg.OnOsRead = func(info OsInfo, errRead error) string { chResult <- result{info, errRead}; return "" }
	info, errOpen := pManager.Open(cfg)
	if errOpen != nil {
		t.Fatal(errOpen)
	}
	select {
	case r := <-chResult:
		if r.err != nil || r.info.Name != "Rocky 9.8" || r.info.Detail != "Rocky Linux 9.8 (Blue Onyx) · Linux 5.14.0 x86_64" {
			t.Fatalf("결과 %+v, 오류 %v", r.info, r.err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("백그라운드 읽기 결과가 오지 않음")
	}
	pSession, _ := pManager.Get(info.M_szId)
	waitUntil(t, func() bool { return pSession.Snapshot().M_szRemoteOs == "Rocky 9.8" }, time.Second)
	transport.mtxBg.Lock()
	szCmd := transport.slCmds[0]
	transport.mtxBg.Unlock()
	if szCmd != G_cszOsProbeCommand {
		t.Fatalf("별개 채널로 보낸 명령 %q", szCmd)
	}
	// 메인 창에는 tmux 한 줄만 (OS 명령은 없다)
	time.Sleep(30 * time.Millisecond)
	transport.mtxData.Lock()
	szMain := strings.Join(transport.slWrites, "")
	transport.mtxData.Unlock()
	if strings.Contains(szMain, "__DT_OS_") || szMain != cfg.StartupInput {
		t.Fatalf("메인 창에 OS 명령이 들어가면 안 됨: %q", szMain)
	}
	if strings.Contains(rec.output(), "__DT_OS_") {
		t.Fatal("화면에도 보이면 안 됨")
	}
	// 창마다 한 번: 같은 세션의 다음 접속(재접속)에서는 다시 읽지 않는다
	pSession.mtxData.Lock()
	iGen := pSession.gen
	pSession.mtxData.Unlock()
	pSession.startBackgroundOs(transport, iGen)
	time.Sleep(50 * time.Millisecond)
	if n := len(transport.chCalled); n != 1 {
		t.Fatalf("창마다 한 번만 읽어야 함: %d번", n)
	}
	pManager.Close(info.M_szId)
}

// 백그라운드로 읽은 OS 가 저장된 것과 다르면(OnOsRead 가 글을 돌려주면) 메인 창에 안내 한 줄 — 화면 출력만, 셸에는 보내지 않는다.
func TestBackgroundOsChangeNotice(t *testing.T) {
	rec := &eventRecorder{}
	pManager := NewManager(rec.emit)
	transport := newBgTransport("__DT_OS_B__\nNAME=\"Rocky Linux\"\nVERSION_ID=\"9.8\"\n__DT_OS_E__\n", nil)
	cfg := sshConfig(func(func(string)) (Transport, error) { return transport, nil }, false)
	cfg.AutoReadOs = true
	cfg.OnOsRead = func(info OsInfo, errRead error) string {
		return "서버 OS 가 바뀌었습니다: CentOS 7 → " + info.Name
	}
	info, _ := pManager.Open(cfg)
	waitUntil(t, func() bool {
		return strings.Contains(rec.output(), "서버 OS 가 바뀌었습니다: CentOS 7 → Rocky 9.8")
	}, 2*time.Second)
	if !strings.Contains(rec.output(), G_cszColorWarn+"● 서버 OS 가 바뀌었습니다") {
		t.Fatal("노랑 안내 줄(● …)이어야 함")
	}
	if transport.mainWrites() != 0 {
		t.Fatal("안내는 화면에만 — 셸에 입력하면 안 됨")
	}
	pManager.Close(info.M_szId)
}

// 별개 채널이 거부되거나(MaxSessions 1) 실패하면 오류로만 알리고 메인 창·머리글은 그대로(unknown).
func TestBackgroundOsFailureLeavesUnknown(t *testing.T) {
	rec := &eventRecorder{}
	pManager := NewManager(rec.emit)
	transport := newBgTransport("", errors.New("ssh: rejected: administratively prohibited (open failed)"))
	chErr := make(chan error, 1)
	cfg := sshConfig(func(func(string)) (Transport, error) { return transport, nil }, false)
	cfg.AutoReadOs = true
	cfg.OnOsRead = func(_ OsInfo, errRead error) string { chErr <- errRead; return "" }
	info, _ := pManager.Open(cfg)
	select {
	case errRead := <-chErr:
		if errRead == nil {
			t.Fatal("오류여야 함")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("결과가 오지 않음")
	}
	pSession, _ := pManager.Get(info.M_szId)
	if pSession.Snapshot().M_szRemoteOs != "" {
		t.Fatal("실패하면 remoteOs 가 비어 있어야 함 (unknown)")
	}
	if transport.mainWrites() != 0 {
		t.Fatal("실패해도 메인 창에 입력하면 안 됨")
	}
	// 출력에 표지가 없으면(셸이 아닌 장비) 알 수 없음
	if _, errRead := readOsWith(newBgTransport("% Invalid input\n", nil)); errRead == nil {
		t.Fatal("표지 없는 출력은 오류")
	}
	pManager.Close(info.M_szId)
}

// AutoReadOs 를 끄거나 별개 채널이 없는 연결(텔넷·시리얼)은 아무것도 하지 않는다.
func TestBackgroundOsOffOrUnsupported(t *testing.T) {
	for _, bAuto := range []bool{false, true} {
		rec := &eventRecorder{}
		pManager := NewManager(rec.emit)
		var transport Transport
		var pBg *bgTransport
		if bAuto {
			transport = newFakeTransport() // BackgroundRunner 아님 (텔넷·시리얼)
		} else {
			pBg = newBgTransport("__DT_OS_B__\nNAME=\"Ubuntu\"\n__DT_OS_E__\n", nil)
			transport = pBg
		}
		bCalled := false
		cfg := sshConfig(func(func(string)) (Transport, error) { return transport, nil }, false)
		cfg.AutoReadOs = bAuto
		cfg.OnOsRead = func(OsInfo, error) string { bCalled = true; return "" }
		info, _ := pManager.Open(cfg)
		waitUntil(t, func() bool { return rec.hasState(G_cszStateConnected) }, time.Second)
		time.Sleep(50 * time.Millisecond)
		if bCalled {
			t.Fatalf("auto=%v: 읽으면 안 됨", bAuto)
		}
		if pBg != nil && len(pBg.chCalled) != 0 {
			t.Fatal("꺼져 있으면 별개 채널도 쓰지 않는다")
		}
		pManager.Close(info.M_szId)
	}
}

// 끝 표지가 오지 않으면(셸이 아닌 상태) 시간 초과, 그 뒤 다시 읽을 수 있다.
func TestReadOsTimeoutThenRetry(t *testing.T) {
	durSaved := g_durOsProbeTimeout
	g_durOsProbeTimeout = 100 * time.Millisecond
	defer func() { g_durOsProbeTimeout = durSaved }()

	rec := &eventRecorder{}
	pManager := NewManager(rec.emit)
	transport := newFakeTransport()
	info, _ := pManager.Open(sshConfig(func(func(string)) (Transport, error) { return transport, nil }, false))
	waitUntil(t, func() bool { return rec.hasState(G_cszStateConnected) }, time.Second)
	pSession, _ := pManager.Get(info.M_szId)
	_, errFirst := pSession.ReadOs()
	if errFirst == nil {
		t.Fatal("시간 초과 오류여야 함")
	}
	_, errSecond := pSession.ReadOs()
	if errSecond == nil || errSecond.Error() != errFirst.Error() {
		t.Fatalf("두 번째도 같은 시간 초과여야 함 (진행 중 표시가 남아 '이미 읽는 중'이 되면 안 됨): %v / %v", errFirst, errSecond)
	}
	pManager.Close(info.M_szId)
	// 닫힌 세션은 연결 없음
	if _, errRead := pSession.ReadOs(); errRead == nil {
		t.Fatal("닫힌 세션은 오류여야 함")
	}
}

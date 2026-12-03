//go:build realserver

package monitor

// 실제 SSH 서버에서 모니터링 명령을 돌려 CPU·메모리·디스크 값이 서버가 직접 보이는 값과 맞는지 확인한다 (D183·D186·D187).
// 평소 시험에는 들어가지 않는다.
//
//	DT_HOST=<서버> DT_USER=<계정> DT_KEY=<개인 키 파일>   (또는 DT_PASS=<비밀번호>)
//	go test -tags realserver -count=1 -v -run TestRealServer ./internal/monitor/

import (
	"io"
	"math"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func realDial(t *testing.T) *ssh.Client {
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

// realRunner 는 앱의 StartStream 과 같게 명령마다 exec 채널을 하나 연다.
type realRunner struct {
	client *ssh.Client
	mtx    sync.Mutex
	slCmds []string
}

func (pRun *realRunner) StartStream(szCommand string) (io.Reader, func(), error) {
	pRun.mtx.Lock()
	pRun.slCmds = append(pRun.slCmds, szCommand)
	pRun.mtx.Unlock()
	session, errSession := pRun.client.NewSession()
	if errSession != nil {
		return nil, nil, errSession
	}
	pOut, errPipe := session.StdoutPipe()
	if errPipe != nil {
		_ = session.Close()
		return nil, nil, errPipe
	}
	if errStart := session.Start(szCommand); errStart != nil {
		_ = session.Close()
		return nil, nil, errStart
	}
	var once sync.Once
	return pOut, func() { once.Do(func() { _ = session.Close() }) }, nil
}

func realOutput(t *testing.T, client *ssh.Client, szCommand string) string {
	t.Helper()
	session, errSession := client.NewSession()
	if errSession != nil {
		t.Fatal(errSession)
	}
	defer session.Close()
	bOut, errRun := session.Output(szCommand)
	if errRun != nil {
		t.Fatalf("%s: %v", szCommand, errRun)
	}
	return string(bOut)
}

func TestRealServer(t *testing.T) {
	client := realDial(t)
	t.Logf("server: %s", strings.TrimSpace(realOutput(t, client, "uname -srm; head -1 /etc/os-release 2>/dev/null")))

	// 1) 관리자 전체 흐름(주기 1초): 유닉스 명령 하나로 표본이 와야 하고 Windows 명령으로 바꾸지 않아야 한다
	pRun := &realRunner{client: client}
	pMgr := NewManager(1, func(string) (SessionView, bool) { return SessionView{Runner: pRun}, true }, nil)
	defer pMgr.RemoveAll()
	if _, errAdd := pMgr.Add("real"); errAdd != nil {
		t.Fatal(errAdd)
	}
	timeEnd := time.Now().Add(30 * time.Second)
	var slSamples []Sample
	for time.Now().Before(timeEnd) {
		slSamples, _, _ = pMgr.Samples("real")
		if len(slSamples) >= 4 {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	slInfo := pMgr.List(false)
	t.Logf("state=%s samples=%d", slInfo[0].M_szState, len(slSamples))
	for _, sample := range slSamples {
		t.Logf("  cpu=%.1f mem=%.1f disk=%v", sample.M_f64Cpu, sample.M_f64Mem, sample.M_pDisk != nil)
	}
	if slInfo[0].M_szState != G_cszStateRunning || len(slSamples) < 4 {
		t.Fatalf("not running: %+v", slInfo)
	}
	pRun.mtx.Lock()
	slCmds := append([]string(nil), pRun.slCmds...)
	pRun.mtx.Unlock()
	if len(slCmds) != 1 || !strings.HasPrefix(slCmds[0], "sh -c ") {
		t.Fatalf("commands = %d, first %.20q", len(slCmds), slCmds[0])
	}
	// 시각 간격이 주기(1초)와 비슷한지
	f64Gap := float64(slSamples[len(slSamples)-1].M_i64At-slSamples[1].M_i64At) / float64(len(slSamples)-2) / 1000
	t.Logf("평균 간격 %.2fs", f64Gap)
	if f64Gap < 0.8 || f64Gap > 2.5 {
		t.Fatalf("interval = %.2fs", f64Gap)
	}
	last := slSamples[len(slSamples)-1]
	if last.M_f64Cpu < 0 || last.M_f64Cpu > 100 || last.M_f64Mem <= 0 || slSamples[0].M_pDisk == nil || len(slSamples[0].M_pDisk.M_slMounts) == 0 {
		t.Fatalf("values: %+v", slSamples)
	}

	// 2) 메모리: 서버의 free 가 보이는 available 과 맞는지 (±3%)
	var u64Total, u64Avail uint64
	for _, szLine := range strings.Split(realOutput(t, client, "free -k"), "\n") {
		slFields := strings.Fields(szLine)
		if len(slFields) >= 7 && slFields[0] == "Mem:" {
			u64Total, _ = strconv.ParseUint(slFields[1], 10, 64)
			u64Avail, _ = strconv.ParseUint(slFields[6], 10, 64)
		}
	}
	if u64Total > 0 {
		f64Free := float64(u64Total-u64Avail) / float64(u64Total) * 100
		t.Logf("메모리: 모니터 %.1f%% / free %.1f%%", last.M_f64Mem, f64Free)
		if math.Abs(f64Free-last.M_f64Mem) > 3 {
			t.Fatalf("memory differs: monitor %.1f vs free %.1f", last.M_f64Mem, f64Free)
		}
	}

	// 3) 디스크: 가장 찬 곳이 df -Pk 의 같은 마운트 사용률과 같은지
	pDisk := slSamples[0].M_pDisk
	for _, mount := range pDisk.M_slMounts {
		t.Logf("  disk %s %.0f%% free %d KB / %d KB", mount.M_szMount, mount.M_f64Pct, mount.M_i64FreeKb, mount.M_i64SizeKb)
	}
	szDf := realOutput(t, client, "df -Pk "+pDisk.M_slMounts[0].M_szMount+" | tail -n 1")
	if !strings.Contains(szDf, strconv.Itoa(int(pDisk.M_slMounts[0].M_f64Pct))+"%") {
		t.Fatalf("df top mount %+v vs %q", pDisk.M_slMounts[0], szDf)
	}

	// 4) CPU: 서버의 vmstat 1 2 둘째 줄(100 − id)과 대략 맞는지 — 순간값이라 ±15%
	slVm := strings.Split(strings.TrimSpace(realOutput(t, client, "vmstat 1 2")), "\n")
	slFields := strings.Fields(slVm[len(slVm)-1])
	if len(slFields) >= 15 {
		f64Idle, _ := strconv.ParseFloat(slFields[14], 64)
		slNow, _, _ := pMgr.Samples("real")
		f64Cpu := slNow[len(slNow)-1].M_f64Cpu
		t.Logf("CPU: 모니터 %.1f%% / vmstat %.0f%%", f64Cpu, 100-f64Idle)
		if math.Abs((100-f64Idle)-f64Cpu) > 15 {
			t.Fatalf("cpu differs: monitor %.1f vs vmstat %.0f", f64Cpu, 100-f64Idle)
		}
	}

	// 5) 멈추면 서버에 반복문이 남지 않는다(채널을 닫으면 sh 가 끝나야 한다)
	pMgr.RemoveAll()
	time.Sleep(2 * time.Second)
	szLeft := realOutput(t, client, `ps -eo args | grep -c "[w]hile :; do case" || true`)
	t.Logf("남은 반복문: %s", strings.TrimSpace(szLeft))
}

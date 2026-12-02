//go:build realserver

package sftpfs

// 실제 SSH 서버로 이어 보내기를 확인한다 (D176, 계획서 2026-12-02-5 §F). 평소 시험에는 들어가지 않는다.
//
//	DT_HOST=<서버> DT_USER=<계정> DT_KEY=<개인 키 파일>   (또는 DT_PASS=<비밀번호>)
//	go test -tags realserver -count=1 -v -run TestRealServer ./internal/sftpfs/
//
// 서버의 홈 아래 dt-resume-test-<무작위> 폴더를 만들어 쓰고 끝나면 지운다. DT_SIZE_MB 로 더미 파일 크기를 바꾼다(기본 64).

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

type realConn struct {
	client *ssh.Client
	svc    *Service
	iExecs atomic.Int32
}

func realDial(t *testing.T, pLog *askLog) *realConn {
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
	// 앱(internal/sshconn/sftp.go)과 같은 방식: 세션의 sftp 하위 시스템 + 옵션 없는 클라이언트.
	session, errSession := client.NewSession()
	if errSession != nil {
		t.Fatal(errSession)
	}
	stdin, _ := session.StdinPipe()
	stdout, _ := session.StdoutPipe()
	if errSub := session.RequestSubsystem("sftp"); errSub != nil {
		t.Fatal(errSub)
	}
	sftpClient, errClient := sftp.NewClientPipe(stdout, stdin)
	if errClient != nil {
		t.Fatal(errClient)
	}
	pConn := &realConn{client: client}
	pConn.svc = NewService("real", sftpClient, nil, os.Getenv("DT_USER")+"@"+szHost)
	pConn.svc.SetExec(func(szCommand string) ([]byte, error) {
		pConn.iExecs.Add(1)
		execSession, errExec := client.NewSession()
		if errExec != nil {
			return nil, errExec
		}
		defer execSession.Close()
		return execSession.Output(szCommand)
	})
	if pLog != nil {
		pConn.svc.SetResumeAsk(pLog.batch(false).fnAsk)
	}
	return pConn
}

// run 은 서버에서 명령을 실행한 출력이다 (확인·준비용).
func (pConn *realConn) run(t *testing.T, szCommand string) string {
	t.Helper()
	session, errSession := pConn.client.NewSession()
	if errSession != nil {
		t.Fatal(errSession)
	}
	defer session.Close()
	bOut, errRun := session.CombinedOutput(szCommand)
	if errRun != nil {
		t.Fatalf("서버 명령 실패 %q: %v\n%s", szCommand, errRun, bOut)
	}
	return strings.TrimSpace(string(bOut))
}

// breakAt 은 진행이 i64At 바이트를 넘으면 SSH 연결을 끊는 진행 함수를 만든다 (실제 끊김).
func (pConn *realConn) breakAt(i64At int64, pi64Last *int64) *jobCtl {
	var once sync.Once
	return &jobCtl{fnReport: func(i64Bytes int64) {
		*pi64Last = i64Bytes
		if i64At >= 0 && i64Bytes >= i64At {
			once.Do(func() { _ = pConn.client.Close() })
		}
	}}
}

func TestRealServer(t *testing.T) {
	iSizeMb := 64
	if szSize := os.Getenv("DT_SIZE_MB"); szSize != "" {
		iSizeMb, _ = strconv.Atoi(szSize)
	}
	i64Size := int64(iSizeMb) << 20
	i64Break := i64Size * 2 / 5

	szLocalDir := t.TempDir()
	szLocal := filepath.Join(szLocalDir, "dummy.bin")
	bData := make([]byte, i64Size)
	_, _ = rand.Read(bData)
	mustWrite(t, szLocal, bData)
	bSum := sha256.Sum256(bData)
	szLocalSum := hex.EncodeToString(bSum[:])

	pLog := &askLog{mapReply: map[string]ResumeReply{}}
	pFirst := realDial(t, nil)
	szHome := pFirst.run(t, "pwd")
	bRand := make([]byte, 4)
	_, _ = rand.Read(bRand)
	szDir := path.Join(szHome, fmt.Sprintf("dt-resume-test-%x", bRand))
	pFirst.run(t, "mkdir "+szDir)
	t.Logf("서버: %s", pFirst.run(t, "uname -sr; sha256sum --version | head -1"))
	t.Logf("시험 폴더 %s, 더미 %d MB (sha256 %s…), 끊는 위치 %d MB", szDir, iSizeMb, szLocalSum[:12], i64Break>>20)
	szRemote := path.Join(szDir, "dummy.bin")
	t.Cleanup(func() {
		pLast := realDial(t, nil)
		t.Logf("정리 전 폴더: %s", pLast.run(t, "ls -la "+szDir+" | tail -n +2"))
		pLast.run(t, "rm -rf "+szDir)
	})

	// brokenUpload 는 올리다 연결을 끊고, 새 연결에서 남은 임시 파일의 경로와 크기를 돌려준다.
	brokenUpload := func(t *testing.T) (*realConn, string, int64) {
		t.Helper()
		pConn := realDial(t, nil)
		var i64Last int64
		tStart := time.Now()
		errUp := pConn.svc.uploadFile(szLocal, szRemote, pConn.breakAt(i64Break, &i64Last), pLog.batch(false))
		if errUp == nil {
			t.Fatal("연결을 끊었는데 올리기가 성공함")
		}
		t.Logf("끊김: %.1f MB 보낸 뒤 %v 만에 오류 — %v", float64(i64Last)/(1<<20), time.Since(tStart).Round(time.Millisecond), errUp)
		pNext := realDial(t, pLog)
		szList := pNext.run(t, "ls "+szDir)
		var szPart string
		for _, szName := range strings.Fields(szList) {
			if IsPartName(szName) {
				szPart = path.Join(szDir, szName)
			}
		}
		if szPart == "" {
			t.Fatalf("임시 파일이 남지 않음: %q", szList)
		}
		i64Have, _ := strconv.ParseInt(pNext.run(t, "stat -c %s "+szPart), 10, 64)
		t.Logf("남은 임시 파일 %s = %d 바이트 (%.1f MB)", path.Base(szPart), i64Have, float64(i64Have)/(1<<20))
		if i64Have <= G_ci64ResumeMin || i64Have > i64Size {
			t.Fatalf("임시 파일 크기가 이상함: %d", i64Have)
		}
		// 빈 곳 없이 앞에서부터 차 있는지: 남은 부분 전체가 원본의 앞부분과 같아야 한다.
		bHead := sha256.Sum256(bData[:i64Have])
		if szServer := strings.Fields(pNext.run(t, "sha256sum "+szPart))[0]; szServer != hex.EncodeToString(bHead[:]) {
			t.Fatalf("남은 임시 파일이 원본의 앞 %d 바이트와 다름", i64Have)
		}
		return pNext, szPart, i64Have
	}
	resetLog := func(szResume string, szVerify string) {
		pLog.mtxData.Lock()
		defer pLog.mtxData.Unlock()
		pLog.slAsked, pLog.slNotified = nil, nil
		pLog.mapReply = map[string]ResumeReply{G_cszAskResume: {Choice: szResume}, G_cszAskVerify: {Choice: szVerify}}
	}
	serverSum := func(pConn *realConn, szPath string) string {
		return strings.Fields(pConn.run(t, "sha256sum "+szPath))[0]
	}
	noParts := func(pConn *realConn) {
		t.Helper()
		if szList := pConn.run(t, "ls "+szDir); strings.Contains(szList, G_cszPartMark) {
			t.Fatalf("임시 파일이 남음: %s", szList)
		}
	}

	t.Run("1_끊긴_뒤_이어_올리기_서버_checksum", func(t *testing.T) {
		pConn, _, i64Have := brokenUpload(t)
		if _, errStat := pConn.svc.be.Stat(szRemote); errStat == nil {
			t.Fatal("끊긴 전송이 대상 이름의 파일을 만들었음")
		}
		resetLog(G_cszReplyResume, "")
		var i64Last int64
		var i64First int64 = -1
		pCtl := pConn.breakAt(-1, &i64Last)
		fnReport := pCtl.fnReport
		pCtl.fnReport = func(i64Bytes int64) {
			if i64First < 0 {
				i64First = i64Bytes
			}
			fnReport(i64Bytes)
		}
		var slPhases []string
		pCtl.fnPhase = func(szPhase string) { slPhases = append(slPhases, szPhase) }
		tStart := time.Now()
		if errUp := pConn.svc.uploadFile(szLocal, szRemote, pCtl, pLog.batch(false)); errUp != nil {
			t.Fatal(errUp)
		}
		t.Logf("이어 올리기 %v, 진행 시작 %d(= 남은 크기 − 10240: %v) → 끝 %d, 단계 %q, 질문 %q, 서버 명령 %d번",
			time.Since(tStart).Round(time.Millisecond), i64First, i64First == i64Have-G_ci64ResumeTail, i64Last, slPhases, pLog.kinds(), pConn.iExecs.Load())
		if i64First != i64Have-G_ci64ResumeTail || i64Last != i64Size {
			t.Fatalf("진행: 시작 %d, 끝 %d", i64First, i64Last)
		}
		if pLog.kinds() != G_cszAskResume {
			t.Fatalf("질문 = %q (서버에서 checksum 을 구했으면 resume 만)", pLog.kinds())
		}
		if question := pLog.slAsked[0]; question.SrcSize != i64Size || question.DstSize != i64Have {
			t.Fatalf("질문의 크기: %+v", question)
		}
		if pConn.iExecs.Load() != 1 || len(slPhases) != 2 || slPhases[0] != G_cszPhaseVerify {
			t.Fatalf("서버 checksum 실행 %d번, 단계 %q", pConn.iExecs.Load(), slPhases)
		}
		if szSum := serverSum(pConn, szRemote); szSum != szLocalSum {
			t.Fatalf("서버 파일 sha256 %s ≠ 원본 %s", szSum, szLocalSum)
		}
		noParts(pConn)
	})

	t.Run("2_앞부분이_망가진_임시_파일_checksum_다름", func(t *testing.T) {
		pConn, szPart, _ := brokenUpload(t)
		szOld := serverSum(pConn, szRemote) // 1 에서 올린 대상 파일
		pConn.run(t, "printf 'XXXX' | dd of="+szPart+" bs=1 seek=1000 conv=notrunc 2>/dev/null")
		resetLog(G_cszReplyResume, "")
		var i64Last int64
		errUp := pConn.svc.uploadFile(szLocal, szRemote, pConn.breakAt(-1, &i64Last), pLog.batch(false))
		t.Logf("결과: %v", errUp)
		if errUp == nil || !strings.Contains(errUp.Error(), "checksum") {
			t.Fatalf("checksum 오류여야 함: %v", errUp)
		}
		noParts(pConn)
		if serverSum(pConn, szRemote) != szOld {
			t.Fatal("원래 있던 대상 파일이 바뀜")
		}
	})

	t.Run("3_끝부분이_망가진_임시_파일_처음부터", func(t *testing.T) {
		pConn, szPart, i64Have := brokenUpload(t)
		pConn.run(t, fmt.Sprintf("printf 'XXXX' | dd of=%s bs=1 seek=%d conv=notrunc 2>/dev/null", szPart, i64Have-100))
		resetLog(G_cszReplyResume, "")
		var i64Last int64
		var i64First int64 = -1
		pCtl := pConn.breakAt(-1, &i64Last)
		fnReport := pCtl.fnReport
		pCtl.fnReport = func(i64Bytes int64) {
			if i64First < 0 {
				i64First = i64Bytes
			}
			fnReport(i64Bytes)
		}
		if errUp := pConn.svc.uploadFile(szLocal, szRemote, pCtl, pLog.batch(false)); errUp != nil {
			t.Fatal(errUp)
		}
		t.Logf("알림 %q, 진행 시작 %d", pLog.slNotified, i64First)
		if len(pLog.slNotified) != 1 || i64First > 64*1024 {
			t.Fatalf("알리고 처음부터 보내야 함: 알림 %v, 시작 %d", pLog.slNotified, i64First)
		}
		if serverSum(pConn, szRemote) != szLocalSum {
			t.Fatal("서버 파일이 원본과 다름")
		}
		noParts(pConn)
	})

	t.Run("4_지우고_새로_전송", func(t *testing.T) {
		pConn, _, _ := brokenUpload(t)
		resetLog(G_cszReplyFresh, "")
		var i64Last int64
		if errUp := pConn.svc.uploadFile(szLocal, szRemote, pConn.breakAt(-1, &i64Last), pLog.batch(false)); errUp != nil {
			t.Fatal(errUp)
		}
		if pConn.iExecs.Load() != 0 || serverSum(pConn, szRemote) != szLocalSum {
			t.Fatalf("새로 보낸 파일은 확인하지 않는다(서버 명령 %d번), 내용은 같아야 함", pConn.iExecs.Load())
		}
		noParts(pConn)
	})

	t.Run("5_답_없이_닫으면_임시_파일_그대로", func(t *testing.T) {
		pConn, szPart, i64Have := brokenUpload(t)
		resetLog("", "")
		var i64Last int64
		errUp := pConn.svc.uploadFile(szLocal, szRemote, pConn.breakAt(-1, &i64Last), pLog.batch(false))
		if !errors.Is(errUp, ErrResumeLater) {
			t.Fatalf("오류 = %v", errUp)
		}
		if szSize := pConn.run(t, "stat -c %s "+szPart); szSize != strconv.FormatInt(i64Have, 10) {
			t.Fatalf("임시 파일 크기가 바뀜: %s", szSize)
		}
		pConn.run(t, "rm "+szPart)
	})

	t.Run("6_서버에서_checksum_못_구하면_묻고_다시_읽어_확인", func(t *testing.T) {
		pConn, _, _ := brokenUpload(t)
		pConn.svc.SetExec(func(string) ([]byte, error) {
			pConn.iExecs.Add(1)
			return nil, errors.New("exit status 127 (흉내: sha256sum 없음)")
		})
		resetLog(G_cszReplyResume, G_cszReplyVerify)
		var i64Last int64
		tStart := time.Now()
		if errUp := pConn.svc.uploadFile(szLocal, szRemote, pConn.breakAt(-1, &i64Last), pLog.batch(false)); errUp != nil {
			t.Fatal(errUp)
		}
		t.Logf("이어 올리기 + 다시 읽어 확인 %v, 질문 %q", time.Since(tStart).Round(time.Millisecond), pLog.kinds())
		if pLog.kinds() != G_cszAskResume+","+G_cszAskVerify {
			t.Fatalf("질문 = %q", pLog.kinds())
		}
		if question := pLog.slAsked[1]; question.SrcSize != i64Size || question.DstSize != i64Size {
			t.Fatalf("확인 질문의 크기: %+v", question)
		}
		noParts(pConn)
		// 같은 연결에서 한 번 더: 서버 명령을 다시 실행하지 않고 곧바로 묻는다.
		iBefore := pConn.iExecs.Load()
		if _, bOk := pConn.svc.be.(sftpBackend).remoteSum(szRemote); bOk || pConn.iExecs.Load() != iBefore {
			t.Fatal("한 번 실패한 연결에서는 서버 명령을 다시 실행하지 않아야 함")
		}
	})

	t.Run("7_전송_목록_취소는_임시_파일_삭제", func(t *testing.T) {
		pConn := realDial(t, pLog)
		pConn.run(t, "rm -f "+szRemote)
		chRunning := make(chan string, 1)
		var once sync.Once
		var szState atomic.Value
		pConn.svc.Queue.emit = func(szEvent string, anyData ...any) {
			if szEvent != "transfer.update" {
				return
			}
			info := anyData[0].(Transfer)
			szState.Store(info.M_szState)
			if info.M_szState == "running" && info.M_i64Bytes >= i64Break {
				once.Do(func() { chRunning <- info.M_szId })
			}
		}
		chDone := make(chan error, 1)
		go func() {
			_, errUp := pConn.svc.UploadPaths([]string{szLocal}, szDir)
			chDone <- errUp
		}()
		CancelTransfer(<-chRunning)
		if errUp := <-chDone; errUp != nil {
			t.Fatalf("취소는 오류가 아니어야 함: %v", errUp)
		}
		szList := pConn.run(t, "ls -la "+szDir+" | tail -n +2")
		t.Logf("상태 %v, 취소 뒤 폴더: %s", szState.Load(), szList)
		if szState.Load() != "canceled" || strings.Contains(szList, "dummy") {
			t.Fatalf("취소 뒤 서버에 아무것도 남지 않아야 함")
		}
	})

	t.Run("8_받다_끊긴_뒤_이어_받기", func(t *testing.T) {
		pUp := realDial(t, pLog)
		resetLog(G_cszReplyFresh, "")
		var i64Last int64
		if errUp := pUp.svc.uploadFile(szLocal, szRemote, pUp.breakAt(-1, &i64Last), pLog.batch(false)); errUp != nil {
			t.Fatal(errUp)
		}
		szDown := filepath.Join(szLocalDir, "down.bin")
		pConn := realDial(t, nil)
		if errDown := pConn.svc.downloadFile(szRemote, szDown, pConn.breakAt(i64Break, &i64Last), pLog.batch(false)); errDown == nil {
			t.Fatal("연결을 끊었는데 받기가 성공함")
		} else {
			t.Logf("받기 끊김: %.1f MB 뒤 — %v", float64(i64Last)/(1<<20), errDown)
		}
		slParts := partsIn(t, szLocalDir)
		if len(slParts) != 1 {
			t.Fatalf("이 PC 에 임시 파일이 하나 남아야 함: %v", slParts)
		}
		infoPart, _ := os.Stat(slParts[0])
		t.Logf("이 PC 에 남은 임시 파일 %s = %.1f MB", filepath.Base(slParts[0]), float64(infoPart.Size())/(1<<20))
		pNext := realDial(t, pLog)
		resetLog(G_cszReplyResume, "")
		var i64First int64 = -1
		pCtl := pNext.breakAt(-1, &i64Last)
		fnReport := pCtl.fnReport
		pCtl.fnReport = func(i64Bytes int64) {
			if i64First < 0 {
				i64First = i64Bytes
			}
			fnReport(i64Bytes)
		}
		if errDown := pNext.svc.downloadFile(szRemote, szDown, pCtl, pLog.batch(false)); errDown != nil {
			t.Fatal(errDown)
		}
		t.Logf("이어 받기: 진행 시작 %d(= 남은 크기 − 10240: %v), 질문 %q, 서버 명령 %d번", i64First, i64First == infoPart.Size()-G_ci64ResumeTail, pLog.kinds(), pNext.iExecs.Load())
		if i64First != infoPart.Size()-G_ci64ResumeTail || pLog.kinds() != G_cszAskResume || pNext.iExecs.Load() != 1 {
			t.Fatal("이어 받기 동작이 기대와 다름")
		}
		mustEqualFile(t, szDown, bData)
		noPartLeft(t, szLocalDir)
	})
}

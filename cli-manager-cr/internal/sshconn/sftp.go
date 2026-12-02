package sshconn

import (
	"github.com/pkg/sftp"
)

// SftpClient 는 이 연결의 sftp 클라이언트를 돌려준다. 처음 부를 때 sftp 하위 시스템을 연다 (protocols.md §3).
// 연결이 끊기면 새 연결의 클라이언트가 따로 만들어진다.
func (pConn *Conn) SftpClient() (*sftp.Client, error) {
	pConn.mtxSftp.Lock()
	defer pConn.mtxSftp.Unlock()
	if pConn.sftpClient != nil {
		return pConn.sftpClient, nil
	}
	session, errSession := pConn.Client.NewSession()
	if errSession != nil {
		return nil, errSession
	}
	stdin, errIn := session.StdinPipe()
	if errIn != nil {
		_ = session.Close()
		return nil, errIn
	}
	stdout, errOut := session.StdoutPipe()
	if errOut != nil {
		_ = session.Close()
		return nil, errOut
	}
	if errSub := session.RequestSubsystem("sftp"); errSub != nil {
		_ = session.Close()
		return nil, errSub
	}
	// 옵션 없이 만든다 — 쓰기는 조각마다 응답을 받고 다음을 보내므로, 끊긴 파일은 앞에서부터 빈 곳 없이 차 있다.
	// 이어 보내기(D176)가 "남은 크기 = 받은 양"으로 보는 근거다. sftp.UseConcurrentWrites 를 켜면 이 전제가 깨진다.
	client, errClient := sftp.NewClientPipe(stdout, stdin)
	if errClient != nil {
		_ = session.Close()
		return nil, errClient
	}
	pConn.sftpClient = client
	return client, nil
}

// Output 은 이 연결에서 명령 하나를 실행하고 표준 출력을 돌려준다 (셸을 쓰는 터미널 채널과 별개의 exec 채널).
// 이어 보낸 파일의 checksum 을 서버에서 계산하는 데 쓴다 (protocols.md §3 "이어 보내기", D176).
func (pConn *Conn) Output(szCommand string) ([]byte, error) {
	session, errSession := pConn.Client.NewSession()
	if errSession != nil {
		return nil, errSession
	}
	defer session.Close()
	return session.Output(szCommand)
}

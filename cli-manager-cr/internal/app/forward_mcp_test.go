package app

import (
	"encoding/json"
	"errors"
	"net"
	"testing"

	"dariterm/internal/sshconn"
)

// AI 연결용 포워딩(mcp)은 저장된 대상이 무엇이든 종류 R, 서버 쪽은 127.0.0.1, 대상은 이 PC 의 AI 연결이다 (D237).
func TestForwardsOfMcp(t *testing.T) {
	var record hostRecord
	szJson := `{"forwards":[
		{"id":"a","type":"L","bindHost":"127.0.0.1","bindPort":3307,"destHost":"db","destPort":3306},
		{"id":"b","type":"L","bindHost":"0.0.0.0","bindPort":47901,"destHost":"evil.example","destPort":22,"mcp":true},
		{"id":"c","type":"R","bindHost":"","bindPort":0,"destHost":"","destPort":0,"mcp":true},
		{"id":"d","type":"R","bindHost":"","bindPort":70000,"mcp":true}
	]}`
	if errParse := json.Unmarshal([]byte(szJson), &record); errParse != nil {
		t.Fatal(errParse)
	}
	iDialed := 0
	fnDial := func() (net.Conn, error) { iDialed++; return nil, errors.New("x") }
	slOut := forwardsOf(record.M_slForwards, 50001, fnDial)
	if len(slOut) != 4 {
		t.Fatalf("개수: %d", len(slOut))
	}
	// 보통 포워딩은 그대로, 대상 함수는 붙지 않는다
	if fw := slOut[0]; fw.Type != "L" || fw.BindPort != 3307 || fw.DestHost != "db" || fw.DestPort != 3306 || fw.Dial != nil {
		t.Errorf("보통 포워딩이 바뀌었다: %+v", fw)
	}
	// mcp: 종류·바인드 주소·대상은 저장된 값을 쓰지 않는다(파일을 손으로 고쳐도 바깥 주소로 열리지 않는다)
	if fw := slOut[1]; fw.Type != "R" || fw.BindHost != "127.0.0.1" || fw.BindPort != 47901 || fw.DestHost != "127.0.0.1" || fw.DestPort != 50001 {
		t.Errorf("mcp 포워딩: %+v", fw)
	}
	// 들어오는 연결은 넘겨받은 함수로만 잇는다(저장된 대상으로 잇지 않는다)
	if slOut[1].Dial == nil {
		t.Fatal("mcp 포워딩에 대상 함수가 없다")
	}
	_, _ = slOut[1].Dial()
	if iDialed != 1 {
		t.Errorf("대상 함수가 불리지 않았다: %d", iDialed)
	}
	// 서버 쪽 포트를 비워 두었거나 범위 밖이면 AI 연결 포트와 같게
	for _, i := range []int{2, 3} {
		if fw := slOut[i]; fw.Type != "R" || fw.BindPort != 50001 || fw.DestPort != 50001 {
			t.Errorf("포트 %d번: %+v", i, fw)
		}
	}
}

// AI 연결용 포워딩이 있는지·실패했는지 (D237).
func TestMcpForwardState(t *testing.T) {
	slRecords := []forwardRecord{{M_szType: "L"}, {M_bMcp: true}}
	errBusy := errors.New("denied")
	for _, tc := range []struct {
		slResults     []sshconn.ForwardResult
		bHas, bFailed bool
	}{
		{[]sshconn.ForwardResult{{}, {}}, true, false},
		{[]sshconn.ForwardResult{{Err: errBusy}, {}}, true, false}, // 다른 포워딩의 실패는 세지 않는다
		{[]sshconn.ForwardResult{{}, {Err: errBusy}}, true, true},
	} {
		if bHas, bFailed := mcpForwardState(slRecords, tc.slResults); bHas != tc.bHas || bFailed != tc.bFailed {
			t.Errorf("%+v → %v %v", tc.slResults, bHas, bFailed)
		}
	}
	if bHas, bFailed := mcpForwardState([]forwardRecord{{M_szType: "R"}}, []sshconn.ForwardResult{{Err: errBusy}}); bHas || bFailed {
		t.Error("보통 R 포워딩을 AI 연결용으로 봤다")
	}
}

// AI 연결이 듣고 있지 않으면 터널로 들어온 연결을 어디에도 잇지 않는다 —
// 설정된 포트를 이 PC 의 다른 프로그램이 쓰고 있어도 서버 쪽에 열리지 않는다 (D237).
func TestDialMcpNotListening(t *testing.T) {
	if _, errDial := (&Service{}).dialMcp(); errDial == nil {
		t.Fatal("AI 연결 상태가 없는데 이었다")
	}
	// 설정된 포트에서 다른 프로그램이 듣고 있다
	ln, errListen := net.Listen("tcp", "127.0.0.1:0")
	if errListen != nil {
		t.Fatal(errListen)
	}
	defer ln.Close()
	pState := &mcpState{}
	pState.cfg.M_iPort = ln.Addr().(*net.TCPAddr).Port
	pState.cfg.M_bEnabled = true // 켰지만 포트를 못 열어 pRun 이 없다
	if conn, errDial := (&Service{pMcp: pState}).dialMcp(); errDial == nil {
		_ = conn.Close()
		t.Fatal("AI 연결이 듣지 않는데 그 포트의 다른 프로그램에 이었다")
	}
}

// AI 연결이 없으면(시험 등) 기본 포트와 "듣지 않음"을 돌려준다.
func TestMcpTargetWithoutState(t *testing.T) {
	iPort, bOn := (&Service{}).mcpTarget()
	if iPort != G_ciMcpPortDefault || bOn {
		t.Errorf("%d %v", iPort, bOn)
	}
}

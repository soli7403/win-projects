package mcpserver

import (
	"context"

	"dariterm/internal/outbuf"
)

// 2차 도구가 앱에서 쓰는 것 (spec/behavior/mcp.md §6~§8, D220).

// 터미널 앞쪽(foreground) 상태.
const (
	G_cszFgPrompt  = "prompt"  // 셸이 앞에 있다(프롬프트에서 입력을 기다리는 것으로 본다)
	G_cszFgBusy    = "busy"    // 다른 프로그램이 앞에서 돌고 있다
	G_cszFgUnknown = "unknown" // 알 수 없다
)

// ShellState 는 세션의 셸 상태다.
type ShellState struct {
	M_szCwd        string // 현재 폴더(모르면 빈 글자)
	M_szForeground string // G_cszFg…
}

// FileEntry 는 폴더 목록의 항목 하나다.
type FileEntry struct {
	M_szName   string
	M_bIsDir   bool
	M_bIsLink  bool
	M_i64Size  int64
	M_i64Mtime int64 // Unix 밀리초
	M_szPerm   string
}

// FileListing 은 폴더 하나의 목록이다.
type FileListing struct {
	M_szPath    string
	M_slEntries []FileEntry
}

// Mount 는 디스크 마운트 하나의 사용률이다.
type Mount struct {
	M_szMount   string
	M_f64Pct    float64
	M_i64SizeKb int64
	M_i64FreeKb int64
}

// Metrics 는 서버 수치다. 값이 없으면 -1.
type Metrics struct {
	M_i64At    int64 // 읽은 시각(Unix 밀리초)
	M_f64Cpu   float64
	M_f64Mem   float64
	M_slMounts []Mount
	// M_bLive 면 모니터 창이 읽고 있는 값이고, 아래 통계(최근 M_iWindowMin 분의 표본 M_iSamples 개)가 있다.
	M_bLive      bool
	M_iWindowMin int
	M_iSamples   int
	M_f64CpuAvg  float64
	M_f64CpuMax  float64
	M_f64MemAvg  float64
	M_f64MemMax  float64
}

// 승인을 묻는 일의 종류.
const (
	G_cszActionRun      = "run"
	G_cszActionType     = "type" // 입력 줄에 글 넣기(type_text) — 뒤따르는 Enter 로 실행될 글이라 명령과 같게 묻는다
	G_cszActionRead     = "read" // 파일 내용 읽기(sftp_read) — 명령으로 읽을 때(cat)와 같게 묻는다
	G_cszActionList     = "list" // 폴더 목록(sftp_list) — 운영 환경 세션에서만 묻는다
	G_cszActionUpload   = "upload"
	G_cszActionDownload = "download"
	G_cszActionOpen     = "open"
	G_cszActionClose    = "close"
	// G_cszActionInterrupt 는 Ctrl+C 보내기(interrupt)다 — 운영 환경 세션에서만 묻는다 (D223).
	G_cszActionInterrupt = "interrupt"
	// G_cszActionTransfer 는 세션에서 다른 세션으로 파일 보내기(sftp_transfer)다 — 언제나 묻는다 (D228).
	G_cszActionTransfer = "transfer"
)

// 세션의 AI 제어 수준 (D226). 사용자가 세션마다 고른다. 빈 글자는 제어를 허용하지 않은 세션이다.
const (
	G_cszLevelType  = "type"  // 입력 줄에 쓰기만 — Enter 는 사용자가 누른다. 실행·파일·닫기는 거절한다.
	G_cszLevelAsk   = "ask"   // 묻고 실행 — 실행·입력·파일 읽기·전송·닫기를 언제나 묻는다("다시 묻지 않기"로 믿은 명령만 뺀다).
	G_cszLevelQuery = "query" // ask 와 같되, 조회 명령(ls·tail·grep·df 등)은 묻지 않고 실행한다.
	G_cszLevelAuto  = "auto"  // 위험한 것만 묻기 — 운영 환경·위험 명령·열기·세션 간 전송만 묻는다(D229. 전의 "실행 전에 묻기" 끔).
)

// ValidLevel 은 제어 수준 값이 맞는지다.
func ValidLevel(szLevel string) bool {
	return szLevel == G_cszLevelType || szLevel == G_cszLevelAsk || szLevel == G_cszLevelQuery || szLevel == G_cszLevelAuto
}

// Approval 은 사용자에게 승인을 묻는 일 하나다.
type Approval struct {
	M_szAction    string // G_cszAction…
	M_szSessionId string // open 이면 빈 글자
	M_szTitle     string // 세션 제목(open 이면 서버 별칭)
	M_szTarget    string
	M_szEnv       string
	M_szDetail    string // 명령 원문 또는 파일 경로들
	M_bDanger     bool   // 위험 명령 패턴에 걸렸다
	M_bToProgram  bool   // 셸이 아니라 앞에서 도는 프로그램에 보내는 줄이다
	M_bNoRemember bool   // "다시 묻지 않기"를 쓰지 않는다(셸 특수 문자가 든 명령 — 위험 판정을 피해 갈 수 있다)
	M_bObscured   bool   // 낱말을 돌려 쓸 수 있는 글자(따옴표·역슬래시·`$`·글롭 등)가 들었다 — "실행 전에 묻기"가 꺼져 있어도 묻는다
	M_bExitMark   bool   // 명령 끝에 종료 코드 표식(echo)이 붙는다 — 승인 창에 알린다 (D225)
	M_bOwnJob     bool   // interrupt: 멈추려는 것이 AI 가 run_command 로 띄운 명령이다(그 뒤로 사용자가 이 세션에 줄을 입력하지 않았다) (D223)
}

// Decision 은 승인 결과다.
type Decision int

const (
	G_ciDecisionApproved Decision = iota // 사용자가 승인 창에서 허용했다
	G_ciDecisionDenied
	G_ciDecisionNoAnswer // 시한 안에 답이 없었다
	// 아래는 묻지 않고 허용한 것이다 — 까닭을 AI 에게 알린다 (D229).
	G_ciDecisionTrusted // 사용자가 그 세션에서 이 명령 낱말에 "다시 묻지 않기"를 골랐다
	G_ciDecisionLevel   // 세션의 제어 수준이 auto 다(위험한 것만 묻기)
	G_ciDecisionOwnJob  // AI 가 run_command 로 띄운 명령을 멈추는 interrupt 다
)

// Control 은 2차 도구가 앱에서 쓰는 것이다.
type Control interface {
	// ControlEnabled 는 설정의 "AI 가 세션을 다루게 허용"이 켜져 있는지다. 꺼져 있으면 다루는 도구는 목록에도 없다.
	ControlEnabled() bool
	// OutputSince 는 줄 번호가 i64After 보다 큰 줄이다(기다리는 도구).
	OutputSince(szSessionId string, i64After int64) []outbuf.Line
	// ShellState 는 셸의 현재 폴더와 앞쪽 상태다. 서버에 별개 채널로 물으므로 느릴 수 있다(몇 초 안).
	ShellState(ctx context.Context, szSessionId string) ShellState
	// Transferring 은 그 세션이 ZMODEM·XMODEM 전송 중인지다(그동안은 입력이 버려진다).
	Transferring(szSessionId string) bool
	// SendInput 은 세션에 글을 사용자가 친 것처럼 보낸다.
	SendInput(szSessionId string, szText string) error
	// Dangerous 는 명령이 설정의 위험 명령 패턴에 걸리는지다.
	Dangerous(szCommand string) bool
	// Approve 는 앱 화면에서 승인을 받는다(설정에 따라 묻지 않고 승인할 수도 있다).
	Approve(ctx context.Context, approval Approval) Decision
	// FileList·FileRead 는 그 세션의 파일 패널(SSH 는 SFTP, 로컬 터미널은 이 PC)로 읽는다.
	FileList(szSessionId string, szPath string) (FileListing, error)
	// FileRead 는 파일의 i64Offset 부터 iMax 바이트까지와 파일 전체 크기를 돌려준다.
	FileRead(szSessionId string, szPath string, i64Offset int64, iMax int) ([]byte, int64, error)
	// Upload 는 이 PC 의 파일·폴더를 세션의 폴더로 올리고 끝날 때까지 기다린다. 올린 경로들을 돌려준다.
	Upload(szSessionId string, slLocal []string, szRemoteDir string) ([]string, error)
	// Download 는 세션의 파일·폴더를 이 PC 의 폴더로 받고 끝날 때까지 기다린다.
	Download(szSessionId string, slRemote []string, szLocalDir string) error
	// OpenSession 은 저장된 서버로 세션 창을 연다(AI 에 보이고 제어가 허용된 세션이 된다).
	OpenSession(ctx context.Context, szHostId string) (Session, error)
	// CloseSession 은 세션 창을 닫는다.
	CloseSession(ctx context.Context, szSessionId string) error
	// Metrics 는 서버의 CPU·메모리·디스크 수치다(SSH).
	Metrics(ctx context.Context, szSessionId string) (Metrics, error)
	// Transfer 는 한 세션의 파일·폴더를 다른 세션의 폴더로 보내고 끝날 때까지 기다린다(이 PC 의 임시 폴더를 거친다) (D228).
	Transfer(szFromId string, slRemote []string, szToId string, szRemoteDir string) ([]string, error)
	// LogMask 는 세션 로그의 줄을 처음부터 차례로 받아 비밀값을 가리는 함수를 만든다. 가리기가 꺼져 있으면 그대로 돌려주는 함수다 (D227).
	LogMask() func(string) string
	// AuditAction 은 AI 가 한 일을 기록한다(무슨 명령·파일인지까지).
	AuditAction(szTool string, szSession string, szDetail string)
}

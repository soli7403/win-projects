// Package mergedlog 는 통합 로그(세션 출력 여러 개를 한 창에 합쳐 보기)의 칸 관리와 줄 중계다.
// 근거: spec/behavior/merged-log.md (D188, D190).
//
//   - 칸(최대 4)은 여기 한 곳에서 관리하고, 바뀔 때마다 mlog.state 로 본창과 통합 로그 창에 알린다.
//   - 세션이 서버에서 **읽은 출력을 읽는 즉시**(화면용 12ms 묶음보다 앞에서) Feed 로 받아 줄로 나누고, 읽은 시각을 붙여
//     모든 세션을 받은 순서 그대로 큐에 넣는다. 큐는 20ms 마다 통합 로그 창으로 보낸다(D190 — 본창을 거치지 않는다).
//   - 사용자 입력(Input)이 있은 줄(프롬프트+명령·^C 같은 에코)은 뺀다. 연결 상태(SessionState)로 끊김·다시 연결 표시 줄.
//   - 보내는 일은 줄을 받는 쪽과 따로(보내기 고루틴) 돈다. 통합 로그 창이 처리하지 못한 묶음이 쌓이면 줄을 버리고 센다(skip).
//   - 파일로 계속 쓰기(recorder)는 받은 모든 줄을 쓴다(버린 줄 포함).
package mergedlog

import (
	"encoding/json"
	"errors"
	"strconv"
	"sync"
	"time"
)

// G_ciMaxSlots 는 동시에 통합 로그에 넣을 수 있는 세션 창 수다.
const G_ciMaxSlots = 4

// g_ciMaxUnacked 는 통합 로그 창이 처리했다고 알리지 않은 묶음이 이만큼이면 줄을 버리기 시작하는 수다(20ms × 100 ≈ 2초분).
const g_ciMaxUnacked = 100

// g_ciQueueCap 은 보내기 대기열의 묶음 수 한도다. 차면 줄을 버리고 센다.
const g_ciQueueCap = 256

// g_durSendWindow 는 큐를 통합 로그 창으로 보내는 간격이다 — 줄이 들어온 뒤 이 시간 안에 보낸다
// (줄마다 이벤트를 보내면 초당 수천 번이 되어 창이 따라가지 못한다). 시험에서 줄인다.
var g_durSendWindow = 20 * time.Millisecond

// 표시 줄 종류(spec/ui/merged-log.md §3). 빈 문자열은 보통 줄.
const (
	G_cszKindStart  = "start"
	G_cszKindEnd    = "end"
	G_cszKindClosed = "closed"
	G_cszKindDown   = "down"
	G_cszKindUp     = "up"
	G_cszKindAlt    = "alt"
	G_cszKindSkip   = "skip"
)

// 오류.
var (
	ErrFull     = errors.New("mergedlog: all slots are in use")
	ErrAlready  = errors.New("mergedlog: session is already in the merged log")
	ErrNotFound = errors.New("mergedlog: no such session")
	ErrClosed   = errors.New("mergedlog: closed")
)

// SessionView 는 통합 로그가 세션에서 보는 것이다.
type SessionView struct {
	M_szTitle  string
	M_szTarget string
	M_szColor  string // 세션 색(서버·폴더 색)
	M_szEnv    string // 환경(prod 면 빨강)
	// M_bConnected 는 지금 연결돼 있는지다(넣은 뒤 끊김·다시 연결 표시 줄의 기준).
	M_bConnected bool
}

// Source 는 세션 id 로 지금 모습을 돌려준다. 세션이 없으면 false.
type Source func(szSessionId string) (SessionView, bool)

// MarkText 는 표시 줄의 글을 화면 언어로 만든다(이름 szName, skip 이면 줄 수 iCount).
type MarkText func(szKind string, szName string, iCount int) string

// Slot 은 mlog.state·mlog.list 의 칸 하나다.
type Slot struct {
	M_szSessionId string `json:"sessionId"`
	M_szLabel     string `json:"label"`
	M_szTitle     string `json:"title"`
	M_szTarget    string `json:"target"`
	M_szColor     string `json:"color,omitempty"`
	M_szEnv       string `json:"env,omitempty"`
	M_i64Since    int64  `json:"since"` // 넣은 시각(Unix 밀리초)
}

// Line 은 줄 하나다. JSON 으로는 배열 [세션 id, 시각(ms), 글, 종류, 이름] 이다(묶음을 작게).
// 시각은 백엔드가 서버 출력을 읽은 때(이 PC), 종류가 있으면 표시 줄이고 글은 화면 언어 문구다.
type Line struct {
	M_szSessionId string
	M_i64Time     int64
	M_szText      string
	M_szKind      string
	M_szLabel     string
}

// MarshalJSON 은 줄을 배열로 쓴다.
func (line Line) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{line.M_szSessionId, line.M_i64Time, line.M_szText, line.M_szKind, line.M_szLabel})
}

// feedState 는 칸 하나의 줄 나누기 상태다.
type feedState struct {
	splitter   LineSplitter
	szLabel    string
	bConnected bool
	// 다시 그리기 걸러 내기(D191): 이 세션이 보낸 최근 줄(빈 줄 빼고)과, 지금 다시 그리기 구간을 어디까지 맞춰 봤는지.
	slRecent   []string
	iRedrawSeq int // 지금 맞춰 보는 구간 번호
	iMatch     int // 다음에 같아야 할 slRecent 위치. g_ciMatchFind = 아직 첫 줄을 찾는 중, g_ciMatchOff = 맞춰 보기를 그만둠
}

// 다시 그리기 걸러 내기 상태.
const (
	g_ciMatchFind = -1
	g_ciMatchOff  = -2
	// g_ciRecentKeep 은 맞춰 볼 최근 줄 수다(화면 한 장보다 넉넉히). 두 배가 되면 앞 절반을 버린다.
	g_ciRecentKeep = 512
)

// keepRecent 는 보낸 줄을 최근 줄 목록에 넣는다(빈 줄은 다시 그리기에서 늘 버리므로 넣지 않는다).
func (pFeed *feedState) keepRecent(szText string) {
	if szText == "" {
		return
	}
	pFeed.slRecent = append(pFeed.slRecent, szText)
	if len(pFeed.slRecent) >= 2*g_ciRecentKeep {
		pFeed.slRecent = append(pFeed.slRecent[:0], pFeed.slRecent[len(pFeed.slRecent)-g_ciRecentKeep:]...)
	}
}

// isRedrawDup 은 다시 그리기 구간(iSeq)의 줄이 이미 보낸 줄을 다시 그린 것인지다 — 그렇다면 버린다.
// 구간의 첫 (빈 줄이 아닌) 줄을 최근 줄에서 뒤에서부터 찾고, 그다음 줄부터는 그 뒤 줄과 차례로 같아야 한다.
// 처음으로 다른 줄(또는 최근 줄을 다 쓴 뒤의 줄)이 나오면 거기부터는 새 줄이다 — 그 구간에서는 더 맞춰 보지 않는다.
// 구간 안의 빈 줄은 언제나 버린다(화면의 빈 행).
func (pFeed *feedState) isRedrawDup(iSeq int, szText string) bool {
	if iSeq != pFeed.iRedrawSeq {
		pFeed.iRedrawSeq = iSeq
		pFeed.iMatch = g_ciMatchFind
	}
	if szText == "" {
		return true
	}
	switch {
	case pFeed.iMatch == g_ciMatchOff:
		return false
	case pFeed.iMatch == g_ciMatchFind:
		for iIdx := len(pFeed.slRecent) - 1; iIdx >= 0 && iIdx >= len(pFeed.slRecent)-g_ciRecentKeep; iIdx-- {
			if pFeed.slRecent[iIdx] == szText {
				pFeed.iMatch = iIdx + 1
				return true
			}
		}
	case pFeed.iMatch < len(pFeed.slRecent) && pFeed.slRecent[pFeed.iMatch] == szText:
		pFeed.iMatch++
		return true
	}
	pFeed.iMatch = g_ciMatchOff
	return false
}

// Batch 는 통합 로그 창으로 보내는 묶음이다(이벤트 mlog.lines).
type Batch struct {
	M_i64Seq  int64  `json:"seq"`
	M_slLines []Line `json:"lines"`
}

// Sender 는 묶음 하나를 통합 로그 창으로 보낸다(main 패키지 — 그 창에만 전달).
type Sender func(batch Batch)

// Manager 는 칸과 줄 흐름이다.
type Manager struct {
	mtxData   sync.Mutex
	slSlots   []Slot
	mFeed     map[string]*feedState // 세션 id → 줄 나누기(칸에 있는 세션만)
	slPending []Line                // 아직 보내지 않은 줄(받은 순서)
	pTimer    *time.Timer           // slPending 을 보낼 타이머(걸려 있으면 nil 아님)
	fnSource  Source
	fnEmit    func(szEvent string, anyData ...any)
	fnMark    MarkText
	fnNow     func() time.Time
	fnSend    Sender
	chOut     chan Batch
	i64Seq    int64 // 마지막으로 보낸 묶음 번호
	i64Acked  int64 // 통합 로그 창이 처리했다고 알린 마지막 번호
	iSkipped  int   // 버려서 아직 알리지 않은 줄 수
	pRecorder *recorder
	szRecErr  string
	chDone    chan struct{}
	onceClose sync.Once
	bClosed   bool       // Close 뒤 — 칸 넣기·파일로 계속 쓰기를 받지 않는다(KI-019)
	mtxRec    sync.Mutex // 파일로 계속 쓰기 시작·멈춤을 하나씩(앞 파일을 다 닫은 뒤 새 파일을 연다, KI-017). mtxData 보다 먼저 잡는다
}

// NewManager 는 관리자를 만들고 보내기 고루틴을 시작한다. Close 로 멈춘다.
func NewManager(fnSource Source, fnEmit func(szEvent string, anyData ...any), fnMark MarkText) *Manager {
	pMgr := &Manager{
		fnSource: fnSource,
		fnEmit:   fnEmit,
		fnMark:   fnMark,
		mFeed:    map[string]*feedState{},
		fnNow:    time.Now,
		chOut:    make(chan Batch, g_ciQueueCap),
		chDone:   make(chan struct{}),
	}
	go pMgr.go_sendLoop()
	return pMgr
}

// SetSender 는 통합 로그 창으로 보내는 함수를 정한다(main 패키지가 시작 때). nil 이면 보내지 않는다.
func (pMgr *Manager) SetSender(fnSend Sender) {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	pMgr.fnSend = fnSend
}

func (pMgr *Manager) go_sendLoop() {
	for {
		select {
		case <-pMgr.chDone:
			return
		case batch := <-pMgr.chOut:
			pMgr.mtxData.Lock()
			fnSend := pMgr.fnSend
			pMgr.mtxData.Unlock()
			if fnSend != nil {
				fnSend(batch)
			}
		}
	}
}

// Close 는 보내기 고루틴과 파일로 계속 쓰기를 멈춘다(앱 종료).
// 파일로 계속 쓰기는 남은 줄을 쓰고 닫을 때까지(최대 g_durRecCloseWait) 기다린다. 이 뒤로 Add·StartRecording 은 ErrClosed.
func (pMgr *Manager) Close() {
	pMgr.onceClose.Do(func() { close(pMgr.chDone) })
	pMgr.mtxRec.Lock()
	defer pMgr.mtxRec.Unlock()
	pMgr.mtxData.Lock()
	pMgr.bClosed = true
	pMgr.flushLocked() // 큐에 남은 줄을 파일로 계속 쓰기에 넘긴다
	pMgr.stopTimerLocked()
	chDone := pMgr.stopRecordingLocked()
	pMgr.mtxData.Unlock()
	waitRecorder(chDone)
}

// Add 는 세션을 칸에 넣는다. 이미 있으면 ErrAlready, 4개가 차 있으면 ErrFull, 세션이 없으면 ErrNotFound.
func (pMgr *Manager) Add(szSessionId string) (Slot, error) {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	if pMgr.bClosed {
		return Slot{}, ErrClosed
	}
	for _, slot := range pMgr.slSlots {
		if slot.M_szSessionId == szSessionId {
			return slot, ErrAlready
		}
	}
	if len(pMgr.slSlots) >= G_ciMaxSlots {
		return Slot{}, ErrFull
	}
	view, bOk := pMgr.fnSource(szSessionId)
	if !bOk {
		return Slot{}, ErrNotFound
	}
	tNow := pMgr.fnNow()
	slot := Slot{
		M_szSessionId: szSessionId,
		M_szLabel:     pMgr.labelForLocked(view.M_szTitle),
		M_szTitle:     view.M_szTitle,
		M_szTarget:    view.M_szTarget,
		M_szColor:     view.M_szColor,
		M_szEnv:       view.M_szEnv,
		M_i64Since:    tNow.UnixMilli(),
	}
	pMgr.slSlots = append(pMgr.slSlots, slot)
	pMgr.mFeed[szSessionId] = &feedState{szLabel: slot.M_szLabel, bConnected: view.M_bConnected} // 넣은 때부터 새로 나눈다
	pMgr.queueLocked(pMgr.markLocked(G_cszKindStart, slot.M_szSessionId, slot.M_szLabel, 0, tNow.UnixMilli()))
	pMgr.emitStateLocked()
	return slot, nil
}

// labelForLocked 는 이름을 정한다: 같은 제목의 칸이 있으면 "제목 (n)" — 비어 있는 가장 작은 n(2부터).
func (pMgr *Manager) labelForLocked(szTitle string) string {
	mUsed := map[string]bool{}
	bSame := false
	for _, slot := range pMgr.slSlots {
		if slot.M_szTitle == szTitle {
			bSame = true
			mUsed[slot.M_szLabel] = true
		}
	}
	if !bSame {
		return szTitle
	}
	if !mUsed[szTitle] {
		return szTitle
	}
	for iNum := 2; ; iNum++ {
		szLabel := szTitle + " (" + strconv.Itoa(iNum) + ")"
		if !mUsed[szLabel] {
			return szLabel
		}
	}
}

// Remove 는 칸을 뺀다. szKind 는 표시 줄 종류(end: 사용자가 뺌, closed: 세션 창이 닫힘). 없으면 아무것도 하지 않는다.
func (pMgr *Manager) Remove(szSessionId string, szKind string) bool {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	for iIdx, slot := range pMgr.slSlots {
		if slot.M_szSessionId != szSessionId {
			continue
		}
		pMgr.slSlots = append(pMgr.slSlots[:iIdx:iIdx], pMgr.slSlots[iIdx+1:]...)
		delete(pMgr.mFeed, szSessionId) // 이 뒤로 읽힌 출력은 받지 않는다(이미 큐에 있는 줄은 그대로 간다)
		pMgr.queueLocked(pMgr.markLocked(szKind, slot.M_szSessionId, slot.M_szLabel, 0, pMgr.fnNow().UnixMilli()))
		pMgr.emitStateLocked()
		return true
	}
	return false
}

// RemoveAll 은 모든 칸을 빼고(표시 줄 없이) 파일로 계속 쓰기를 멈춘다. 묶음 번호도 처음부터(통합 로그 창을 닫을 때).
func (pMgr *Manager) RemoveAll() int {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	iCount := len(pMgr.slSlots)
	if pMgr.pRecorder != nil {
		pMgr.flushLocked() // 큐에 남은 줄을 파일에 먼저 쓴다(창으로 간 것은 아래에서 버린다)
	}
	pMgr.slSlots = nil
	pMgr.mFeed = map[string]*feedState{}
	pMgr.slPending = nil
	pMgr.stopTimerLocked()
	pMgr.stopRecordingLocked() // 기다리지 않는다 — 창 닫힘 훅에서 부른다(남은 줄은 쓰기 고루틴이 마저 쓴다)
	pMgr.szRecErr = ""
	pMgr.i64Seq, pMgr.i64Acked, pMgr.iSkipped = 0, 0, 0
	for bDrain := true; bDrain; { // 아직 보내지 않은 묶음은 버린다(창이 없어졌다)
		select {
		case <-pMgr.chOut:
		default:
			bDrain = false
		}
	}
	pMgr.emitStateLocked()
	return iCount
}

// Count 는 칸 수다.
func (pMgr *Manager) Count() int {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	return len(pMgr.slSlots)
}

// Has 는 세션이 칸에 있는지다.
func (pMgr *Manager) Has(szSessionId string) bool {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	for _, slot := range pMgr.slSlots {
		if slot.M_szSessionId == szSessionId {
			return true
		}
	}
	return false
}

// State 는 mlog.state·mlog.list 의 값이다.
type State struct {
	M_slSlots     []Slot `json:"slots"`
	M_iMax        int    `json:"max"`
	M_szRecording string `json:"recording"`          // 파일로 계속 쓰는 경로(아니면 "")
	M_szRecError  string `json:"recError,omitempty"` // 파일로 계속 쓰기가 오류로 멈춘 까닭
}

// List 는 지금 상태다.
func (pMgr *Manager) List() State {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	return pMgr.stateLocked()
}

func (pMgr *Manager) stateLocked() State {
	state := State{M_slSlots: append([]Slot{}, pMgr.slSlots...), M_iMax: G_ciMaxSlots, M_szRecError: pMgr.szRecErr}
	if pMgr.pRecorder != nil {
		state.M_szRecording = pMgr.pRecorder.szPath
	}
	return state
}

func (pMgr *Manager) emitStateLocked() {
	if pMgr.fnEmit != nil {
		pMgr.fnEmit("mlog.state", pMgr.stateLocked())
	}
}

// Feed 는 세션이 서버에서 읽은 출력 조각이다(세션의 읽기 고루틴이 화면용 묶음보다 먼저 부른다).
// 칸에 없는 세션이면 바로 돌아간다. 줄로 나눠 읽은 시각을 붙이고 큐에 넣는다. 세션들이 동시에 불러도 잠금 순서 = 받은 순서다.
func (pMgr *Manager) Feed(szSessionId string, szText string) {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	pFeed := pMgr.mFeed[szSessionId]
	if pFeed == nil {
		return
	}
	res := pFeed.splitter.Feed(szText)
	if len(res.M_slLines) == 0 && !res.M_bAltEnter {
		return
	}
	i64Now := pMgr.fnNow().UnixMilli()
	for iIdx, szLine := range res.M_slLines {
		if iSeq := res.M_slRedraw[iIdx]; iSeq != 0 && pFeed.isRedrawDup(iSeq, szLine) {
			continue // 터미널이 이미 보낸 화면을 다시 그린 줄 (D191)
		}
		pFeed.keepRecent(szLine)
		pMgr.queueLocked(Line{M_szSessionId: szSessionId, M_i64Time: i64Now, M_szText: szLine, M_szLabel: pFeed.szLabel})
	}
	if res.M_bAltEnter {
		pMgr.queueLocked(pMgr.markLocked(G_cszKindAlt, szSessionId, pFeed.szLabel, 0, i64Now))
	}
}

// Input 은 사용자가 이 세션에 입력했다는 알림이다 — 지금 만드는 줄(에코)을 통합 로그에서 뺀다.
// ESC 로 시작하는 입력은 보지 않는다: 터미널이 스스로 보내는 응답(초점 알림 ESC[I·ESC[O, 커서 위치·장치 속성 응답, 마우스)과
// 방향키 같은 편집 키다 — 에코가 없거나 줄을 끝내지 않는다. 이것까지 보면 그때 끝난 로그 줄이 빠진다(실제 앱에서 확인, D190).
// 명령 줄은 마지막 Enter 가 표시하므로 빠지지 않는다.
func (pMgr *Manager) Input(szSessionId string, szText string) {
	if szText == "" || szText[0] == 0x1b {
		return
	}
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	if pFeed := pMgr.mFeed[szSessionId]; pFeed != nil {
		pFeed.splitter.MarkInput()
	}
}

// SessionState 는 세션 상태가 바뀌었다는 알림이다 — 연결에서 벗어나면 down, 끊겼다가 연결되면 up 표시 줄.
func (pMgr *Manager) SessionState(szSessionId string, szState string) {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	pFeed := pMgr.mFeed[szSessionId]
	if pFeed == nil {
		return
	}
	bNow := szState == "connected"
	if bNow == pFeed.bConnected {
		return
	}
	pFeed.bConnected = bNow
	szKind := G_cszKindDown
	if bNow {
		szKind = G_cszKindUp
		pFeed.splitter = LineSplitter{} // 다시 연결되면 줄 나누기를 새로(끊길 때 남은 반쪽 줄을 잇지 않게)
		// 구간 번호가 1부터 다시 매겨지므로 맞춰 보기 상태도 처음으로 — 앞 연결의 같은 번호 구간을 잇지 않게(KI-020 ⑦)
		pFeed.iRedrawSeq, pFeed.iMatch = 0, g_ciMatchFind
	}
	pMgr.queueLocked(pMgr.markLocked(szKind, szSessionId, pFeed.szLabel, 0, pMgr.fnNow().UnixMilli()))
}

// queueLocked 는 줄 하나를 큐에 넣고, 보내기 타이머가 없으면 건다.
func (pMgr *Manager) queueLocked(line Line) {
	pMgr.slPending = append(pMgr.slPending, line)
	if pMgr.pTimer == nil {
		pMgr.pTimer = time.AfterFunc(g_durSendWindow, pMgr.flush)
	}
}

// flush 는 큐에 모인 줄을 한 묶음으로 보낸다(타이머).
func (pMgr *Manager) flush() {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	pMgr.flushLocked()
}

func (pMgr *Manager) flushLocked() {
	pMgr.stopTimerLocked()
	if len(pMgr.slPending) == 0 {
		return
	}
	slLines := pMgr.slPending
	pMgr.slPending = nil
	pMgr.deliverLocked(slLines)
}

func (pMgr *Manager) stopTimerLocked() {
	if pMgr.pTimer != nil {
		pMgr.pTimer.Stop()
		pMgr.pTimer = nil
	}
}

// markLocked 는 표시 줄 하나를 만든다.
func (pMgr *Manager) markLocked(szKind string, szSessionId string, szLabel string, iCount int, i64Time int64) Line {
	szText := szKind
	if pMgr.fnMark != nil {
		szText = pMgr.fnMark(szKind, szLabel, iCount)
	}
	return Line{M_szSessionId: szSessionId, M_i64Time: i64Time, M_szText: szText, M_szKind: szKind, M_szLabel: szLabel}
}

// deliverLocked 는 줄을 파일로 계속 쓰기에 쓰고, 통합 로그 창이 따라오고 있으면 보낸다. 아니면 버리고 센다.
func (pMgr *Manager) deliverLocked(slLines []Line) {
	if pMgr.pRecorder != nil {
		pMgr.pRecorder.write(slLines) // 대기열에 넣기만 한다 — 디스크를 기다리지 않는다(KI-017). 오류는 onRecordError
	}
	if pMgr.fnSend == nil {
		return
	}
	if pMgr.i64Seq-pMgr.i64Acked >= g_ciMaxUnacked || len(pMgr.chOut) >= cap(pMgr.chOut) {
		pMgr.iSkipped += len(slLines)
		return
	}
	if pMgr.iSkipped > 0 {
		skip := pMgr.markLocked(G_cszKindSkip, "", "", pMgr.iSkipped, pMgr.fnNow().UnixMilli())
		slLines = append([]Line{skip}, slLines...)
		pMgr.iSkipped = 0
	}
	pMgr.i64Seq++
	pMgr.chOut <- Batch{M_i64Seq: pMgr.i64Seq, M_slLines: slLines} // 위에서 자리가 있음을 봤고, 넣는 쪽은 잠금 안의 여기뿐이다
}

// Ack 는 통합 로그 창이 묶음 i64Seq 까지 처리했다는 알림이다.
func (pMgr *Manager) Ack(i64Seq int64) {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	if i64Seq > pMgr.i64Acked && i64Seq <= pMgr.i64Seq {
		pMgr.i64Acked = i64Seq
	}
}

// StartRecording 은 파일로 계속 쓰기를 시작한다(이미 쓰는 중이면 앞 파일을 다 쓰고 닫은 뒤 — 같은 경로를 다시 골라도
// 앞 기록이 새 파일을 덮지 않게, KI-017). 파일을 만들 수 없으면 오류(그때는 쓰지 않는 상태).
func (pMgr *Manager) StartRecording(szPath string) error {
	pMgr.mtxRec.Lock()
	defer pMgr.mtxRec.Unlock()
	pMgr.mtxData.Lock()
	if pMgr.bClosed {
		pMgr.mtxData.Unlock()
		return ErrClosed
	}
	pMgr.flushLocked() // 지금까지의 줄은 앞 파일에
	chOld := pMgr.stopRecordingLocked()
	pMgr.mtxData.Unlock()
	waitRecorder(chOld)

	pRecorder, errOpen := newRecorder(szPath, pMgr.onRecordError, pMgr.skipLine)
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	if errOpen != nil {
		if chOld != nil {
			pMgr.emitStateLocked() // 앞 기록은 멈췄다
		}
		return errOpen
	}
	pMgr.pRecorder = pRecorder
	pMgr.szRecErr = ""
	pMgr.emitStateLocked()
	return nil
}

// StopRecording 은 파일로 계속 쓰기를 멈춘다(남은 것을 다 쓰고 닫을 때까지 최대 g_durRecCloseWait 기다린다).
func (pMgr *Manager) StopRecording() {
	pMgr.mtxRec.Lock()
	defer pMgr.mtxRec.Unlock()
	pMgr.mtxData.Lock()
	if pMgr.pRecorder == nil {
		pMgr.mtxData.Unlock()
		return
	}
	pMgr.flushLocked() // 큐에 남은 줄까지 쓰고 닫는다
	chDone := pMgr.stopRecordingLocked()
	pMgr.emitStateLocked()
	pMgr.mtxData.Unlock()
	waitRecorder(chDone)
}

// stopRecordingLocked 는 파일로 계속 쓰기를 떼어 내고 멈추라고 알린다. 다 닫히면 닫히는 채널을 돌려준다(없으면 nil).
// 잠금을 쥔 채 기다리지 않는다 — 기다릴 쪽은 잠금을 놓고 waitRecorder 한다.
func (pMgr *Manager) stopRecordingLocked() <-chan struct{} {
	if pMgr.pRecorder == nil {
		return nil
	}
	chDone := pMgr.pRecorder.close()
	pMgr.pRecorder = nil
	return chDone
}

// onRecordError 는 파일로 계속 쓰기의 쓰기 고루틴이 알린 오류다: 지금 기록이면 멈추고 까닭을 상태에 올린다.
// 이미 멈춘 기록(닫으며 남은 줄을 쓰다 실패)이면, 새 기록이 없을 때만 까닭을 올린다.
func (pMgr *Manager) onRecordError(pRecorder *recorder, errWrite error) {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	switch {
	case pMgr.pRecorder == pRecorder:
		pMgr.stopRecordingLocked()
	case pMgr.pRecorder != nil || pMgr.szRecErr != "":
		return
	}
	pMgr.szRecErr = errWrite.Error()
	pMgr.emitStateLocked()
}

// skipLine 은 파일로 계속 쓰기가 대기열이 차서 버린 줄 수의 표시 줄이다(쓰기 고루틴에서 부른다 — fnMark·fnNow 는 바뀌지 않는다).
func (pMgr *Manager) skipLine(iCount int) Line {
	return pMgr.markLocked(G_cszKindSkip, "", "", iCount, pMgr.fnNow().UnixMilli())
}

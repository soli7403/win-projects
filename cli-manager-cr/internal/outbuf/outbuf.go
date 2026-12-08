// Package outbuf 는 세션마다 최근 출력 줄을 메모리에 보관한다 (spec/behavior/mcp.md §3, D219).
// MCP 도구(read_output·search_output)가 읽는다. 켜져 있을 때만 모으고, 끄면 모두 비운다.
package outbuf

import (
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"dariterm/internal/mergedlog"
)

// G_ciMaxLinesDefault 는 세션 하나가 보관하는 줄 수의 기본 한도다. 넘으면 오래된 줄부터 밀려난다.
const G_ciMaxLinesDefault = 5000

// g_ciRedrawLook 은 다시 그리기 구간의 줄을 이미 보관한 줄과 맞춰 볼 때 뒤에서부터 살피는 줄 수다.
const g_ciRedrawLook = 300

// G_cszAltMark 는 전체 화면 프로그램(vi·top 등)이 시작됐다는 표시 줄이다. 그 화면의 내용은 보관하지 않는다.
// AI 가 읽는 글이라 번역하지 않는다 (D219).
const G_cszAltMark = "[full-screen program started — its screen is not captured]"

// Line 은 보관한 줄 하나다.
type Line struct {
	M_i64No   int64  // 세션 안의 줄 번호(1부터, 밀려나도 다시 쓰지 않는다)
	M_i64Time int64  // 받은 시각(밀리초)
	M_szText  string // 제어 문자를 걷어 낸 글
}

// Info 는 세션 하나의 보관 상태다.
type Info struct {
	M_iCount      int   // 보관 중인 줄 수
	M_i64First    int64 // 가장 오래된 줄 번호(없으면 0)
	M_i64Last     int64 // 가장 새 줄 번호(없으면 0)
	M_i64LastTime int64 // 가장 새 줄을 받은 시각(밀리초, 없으면 0)
	M_bAlt        bool  // 지금 전체 화면 프로그램(대체 화면) 안이다 (D220)
	M_i64Fed      int64 // 마지막으로 출력 조각을 받은 시각(밀리초, 없으면 0) — 줄이 끝나지 않은 출력도 센다 (D220)
}

// buffer 는 세션 하나의 고리 버퍼다.
type buffer struct {
	splitter mergedlog.LineSplitter
	slLines  []Line // 길이 = 한도, iHead 부터 iCount 개가 유효
	iHead    int
	iCount   int
	i64Next  int64 // 다음 줄 번호
	i64Fed   int64 // 마지막으로 조각을 받은 시각(밀리초)
}

// Store 는 세션 id → 버퍼 표다.
type Store struct {
	mtxData   sync.Mutex
	bEnabled  atomic.Bool
	mBuf      map[string]*buffer
	iMaxLines int
	fnNow     func() time.Time
}

// New 는 빈 보관소를 만든다(꺼진 상태). iMaxLines 가 0 이하면 기본 한도를 쓴다.
func New(iMaxLines int) *Store {
	if iMaxLines <= 0 {
		iMaxLines = G_ciMaxLinesDefault
	}
	return &Store{mBuf: map[string]*buffer{}, iMaxLines: iMaxLines, fnNow: time.Now}
}

// SetEnabled 는 모으기를 켜거나 끈다. 끄면 보관한 줄을 모두 지운다.
func (pstrStore *Store) SetEnabled(bEnabled bool) {
	pstrStore.bEnabled.Store(bEnabled)
	if bEnabled {
		return
	}
	pstrStore.mtxData.Lock()
	pstrStore.mBuf = map[string]*buffer{}
	pstrStore.mtxData.Unlock()
}

// Enabled 는 지금 모으는 중인지다.
func (pstrStore *Store) Enabled() bool {
	return pstrStore.bEnabled.Load()
}

// Feed 는 세션이 서버에서 읽은 출력 조각이다. 세션의 읽기 고루틴에서 불리므로 꺼져 있으면 바로 돌아간다.
func (pstrStore *Store) Feed(szSessionId string, szText string) {
	if !pstrStore.bEnabled.Load() || szText == "" {
		return
	}
	pstrStore.mtxData.Lock()
	defer pstrStore.mtxData.Unlock()
	if !pstrStore.bEnabled.Load() { // 잠금을 기다리는 사이에 꺼졌다 — 비운 표에 다시 넣지 않는다
		return
	}
	pBuf := pstrStore.mBuf[szSessionId]
	if pBuf == nil {
		pBuf = &buffer{slLines: make([]Line, pstrStore.iMaxLines), i64Next: 1}
		pstrStore.mBuf[szSessionId] = pBuf
	}
	i64Now := pstrStore.fnNow().UnixMilli()
	pBuf.i64Fed = i64Now
	// 조각을 모드 바꾸기 시퀀스(ESC [ ? …) 앞에서 끊어 넣는다 — 그러면 전체 화면에 들어가는 일은 언제나 끊은 토막의 맨 앞에서
	// 일어나므로(앞 조각에서 잘려 이어진 시퀀스도 같다), 표시 줄을 그 토막의 줄보다 먼저 넣으면 순서가 맞는다.
	for szText != "" {
		szPart := szText
		if iCut := strings.Index(szText[1:], g_cszModeSeq); iCut >= 0 {
			szPart = szText[:iCut+1]
		}
		szText = szText[len(szPart):]
		res := pBuf.splitter.Feed(szPart)
		if res.M_bAltEnter {
			pBuf.push(G_cszAltMark, i64Now)
		}
		for iIdx, szLine := range res.M_slLines {
			if res.M_slRedraw[iIdx] != 0 && pBuf.isRedrawDup(szLine) {
				continue // 터미널이 이미 보낸 화면을 다시 그린 줄
			}
			pBuf.push(szLine, i64Now)
		}
	}
}

// g_cszModeSeq 는 모드 바꾸기 시퀀스(대체 화면 켜기·끄기 등)의 머리다.
const g_cszModeSeq = "\x1b[?"

// Input 은 사용자가 이 세션에 입력했다는 알림이다 — 다시 그리기 구간을 끝낸다(입력 뒤에 오는 것은 새 출력이다).
// 통합 로그와 달리 입력 에코 줄(프롬프트와 친 명령)은 빼지 않는다 — 무엇을 실행한 출력인지 알 수 있어야 한다.
// ESC 로 시작하는 입력(터미널이 스스로 보내는 응답·방향키)은 보지 않는다.
func (pstrStore *Store) Input(szSessionId string, szText string) {
	if !pstrStore.bEnabled.Load() || szText == "" || szText[0] == 0x1b {
		return
	}
	pstrStore.mtxData.Lock()
	defer pstrStore.mtxData.Unlock()
	if pBuf := pstrStore.mBuf[szSessionId]; pBuf != nil {
		pBuf.splitter.EndRedraw()
	}
}

// Reconnected 는 세션이 다시 연결됐다는 알림이다 — 줄 나누기를 새로 시작한다(끊길 때 남은 반쪽 줄을 잇지 않게).
// 보관한 줄은 그대로 둔다.
func (pstrStore *Store) Reconnected(szSessionId string) {
	pstrStore.mtxData.Lock()
	defer pstrStore.mtxData.Unlock()
	if pBuf := pstrStore.mBuf[szSessionId]; pBuf != nil {
		pBuf.splitter = mergedlog.LineSplitter{}
	}
}

// Since 는 줄 번호가 i64After 보다 큰 줄의 사본이다(오래된 것부터). 기다리는 도구가 새 줄만 볼 때 쓴다 (D220).
func (pstrStore *Store) Since(szSessionId string, i64After int64) []Line {
	pstrStore.mtxData.Lock()
	defer pstrStore.mtxData.Unlock()
	pBuf := pstrStore.mBuf[szSessionId]
	if pBuf == nil || pBuf.iCount == 0 {
		return nil
	}
	i64First := pBuf.at(0).M_i64No
	iStart := 0
	if i64After >= i64First {
		iStart = int(i64After - i64First + 1)
	}
	if iStart >= pBuf.iCount {
		return nil
	}
	slOut := make([]Line, 0, pBuf.iCount-iStart)
	for iIdx := iStart; iIdx < pBuf.iCount; iIdx++ {
		slOut = append(slOut, pBuf.at(iIdx))
	}
	return slOut
}

// Drop 은 세션의 버퍼를 지운다(세션을 닫을 때).
func (pstrStore *Store) Drop(szSessionId string) {
	pstrStore.mtxData.Lock()
	defer pstrStore.mtxData.Unlock()
	delete(pstrStore.mBuf, szSessionId)
}

// Info 는 세션의 보관 상태다. 버퍼가 없으면 빈 값.
func (pstrStore *Store) Info(szSessionId string) Info {
	pstrStore.mtxData.Lock()
	defer pstrStore.mtxData.Unlock()
	pBuf := pstrStore.mBuf[szSessionId]
	if pBuf == nil {
		return Info{}
	}
	info := Info{M_bAlt: pBuf.splitter.InAlt(), M_i64Fed: pBuf.i64Fed}
	if pBuf.iCount == 0 {
		return info
	}
	lineFirst := pBuf.at(0)
	lineLast := pBuf.at(pBuf.iCount - 1)
	info.M_iCount, info.M_i64First, info.M_i64Last, info.M_i64LastTime = pBuf.iCount, lineFirst.M_i64No, lineLast.M_i64No, lineLast.M_i64Time
	return info
}

// Lines 는 세션이 보관한 줄의 사본이다(오래된 것부터). 버퍼가 없으면 nil.
func (pstrStore *Store) Lines(szSessionId string) []Line {
	pstrStore.mtxData.Lock()
	defer pstrStore.mtxData.Unlock()
	pBuf := pstrStore.mBuf[szSessionId]
	if pBuf == nil || pBuf.iCount == 0 {
		return nil
	}
	slOut := make([]Line, pBuf.iCount)
	for iIdx := 0; iIdx < pBuf.iCount; iIdx++ {
		slOut[iIdx] = pBuf.at(iIdx)
	}
	return slOut
}

// at 은 오래된 것부터 iIdx 번째 줄이다.
func (pBuf *buffer) at(iIdx int) Line {
	return pBuf.slLines[(pBuf.iHead+iIdx)%len(pBuf.slLines)]
}

// push 는 줄 하나를 끝에 넣는다. 가득 차 있으면 가장 오래된 줄을 밀어낸다.
func (pBuf *buffer) push(szText string, i64Time int64) {
	line := Line{M_i64No: pBuf.i64Next, M_i64Time: i64Time, M_szText: szText}
	pBuf.i64Next++
	iCap := len(pBuf.slLines)
	if pBuf.iCount < iCap {
		pBuf.slLines[(pBuf.iHead+pBuf.iCount)%iCap] = line
		pBuf.iCount++
		return
	}
	pBuf.slLines[pBuf.iHead] = line
	pBuf.iHead = (pBuf.iHead + 1) % iCap
}

// isRedrawDup 은 다시 그리기 구간의 줄이 이미 보관한 줄인지다 — 빈 줄이거나, 최근 g_ciRedrawLook 줄 안에 같은 글이 있으면 그렇다.
// (Windows 로컬 터미널은 창 크기가 바뀌면 보이는 화면을 통째로 다시 보낸다. 통합 로그처럼 순서까지 맞춰 보지는 않는다 —
// 여기서는 같은 화면이 버퍼에 두 번 쌓이지 않게만 한다.)
func (pBuf *buffer) isRedrawDup(szLine string) bool {
	szTrim := strings.TrimRight(szLine, " ")
	if szTrim == "" {
		return true
	}
	iLook := pBuf.iCount
	if iLook > g_ciRedrawLook {
		iLook = g_ciRedrawLook
	}
	for iBack := 1; iBack <= iLook; iBack++ {
		if strings.TrimRight(pBuf.at(pBuf.iCount-iBack).M_szText, " ") == szTrim {
			return true
		}
	}
	return false
}

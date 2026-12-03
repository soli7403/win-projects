package monitor

import (
	"bufio"
	"context"
	"errors"
	"io"
	"sync"
	"time"
)

// G_ciSlots 는 동시에 모니터링할 수 있는 서버 수다.
const G_ciSlots = 6

// G_durKeep 는 표본을 보관하는 시간이다.
const G_durKeep = time.Hour

// g_durRetry 는 연결이 없거나 끊겼을 때 다시 시도하는 간격이다. 시험에서 줄인다.
var g_durRetry = 2 * time.Second

// 슬롯 상태.
const (
	G_cszStateRunning     = "running"     // 읽는 중
	G_cszStateWaiting     = "waiting"     // 세션이 연결되기를 기다림(끊김·재접속 중)
	G_cszStateRefused     = "refused"     // 서버가 채널을 더 열지 못하게 함(MaxSessions 1 등) — 다시 시도한다
	G_cszStateUnsupported = "unsupported" // 읽는 방법이 없는 OS(리눅스·macOS·FreeBSD·Windows 밖) — 멈춘다
)

// 오류.
var (
	ErrFull      = errors.New("monitor: all slots are in use")
	ErrNotFound  = errors.New("monitor: no such session")
	ErrNotStream = errors.New("monitor: session cannot open a background channel")
	// ErrAlready 는 그 서버를 이미 모니터링 중이라는 뜻이다(같은 세션이든, 같은 서버의 다른 창이든). 칸 번호도 함께 돌려준다.
	ErrAlready = errors.New("monitor: this server is already monitored")
)

// StreamRunner 는 끝나지 않는 명령을 별개 채널로 시작할 수 있는 연결이다 (SSH).
type StreamRunner interface {
	StartStream(szCommand string) (io.Reader, func(), error)
}

// SessionView 는 모니터가 세션에서 보는 것이다.
type SessionView struct {
	M_szTitle  string
	M_szTarget string
	// M_szServerKey 는 "같은 서버"를 가리는 열쇠다 — 저장된 서버면 서버 항목 id, 아니면 접속 대상. 서버 하나에 모니터링은 하나만(D183).
	M_szServerKey string
	// M_szColor·M_szEnv 는 세션 창 테두리와 같은 색을 칸 테두리에 쓰려고 싣는다(서버 색, 환경 — prod 면 빨강).
	M_szColor string
	M_szEnv   string
	Runner    StreamRunner // 지금 연결이 없으면(끊김·재접속 중) nil
}

// Source 는 세션 id 로 지금 상태를 돌려준다. 세션이 닫혔으면 false.
type Source func(szSessionId string) (SessionView, bool)

// SlotInfo 는 monitor.state 이벤트·monitor.list 결과의 슬롯 하나다.
type SlotInfo struct {
	M_iSlot       int      `json:"slot"`
	M_szSessionId string   `json:"sessionId"`
	M_szTitle     string   `json:"title"`
	M_szTarget    string   `json:"target"`
	M_szServerKey string   `json:"serverKey"`
	M_szColor     string   `json:"color,omitempty"`
	M_szEnv       string   `json:"env,omitempty"`
	M_szState     string   `json:"state"`
	M_szError     string   `json:"error,omitempty"`
	M_slSamples   []Sample `json:"samples,omitempty"` // monitor.list 에만 싣는다
}

type entry struct {
	iSlot       int
	szSessionId string
	szTitle     string
	szTarget    string
	szServerKey string
	szColor     string
	szEnv       string
	szState     string
	szError     string
	slSamples   []Sample
	fnCancel    context.CancelFunc
	chDone      chan struct{}
}

// Manager 는 슬롯 6개와 그 표본을 가진다.
type Manager struct {
	mtxData      sync.Mutex
	arrSlots     [G_ciSlots]*entry
	iIntervalSec int
	fnSource     Source
	fnEmit       func(szEvent string, anyData ...any)
	fnNow        func() time.Time
	durRetry     time.Duration // 만들 때 g_durRetry 로 고정한다(앞 시험의 고루틴이 남아 읽는 동안 다음 시험이 값을 바꿔도 race 가 없게)
}

// NewManager 는 빈 관리자를 만든다. fnEmit 은 monitor.sample·monitor.state 이벤트를 보낸다.
func NewManager(iIntervalSec int, fnSource Source, fnEmit func(szEvent string, anyData ...any)) *Manager {
	return &Manager{iIntervalSec: ClampInterval(iIntervalSec), fnSource: fnSource, fnEmit: fnEmit, fnNow: time.Now, durRetry: g_durRetry}
}

// Add 는 세션을 비어 있는 첫 칸에 넣고 칸 번호를 돌려준다. 다 차면 ErrFull.
// 그 서버를 이미 모니터링 중이면(같은 세션이든 같은 서버의 다른 창이든) 그 칸 번호와 ErrAlready — 새 칸을 만들지 않는다.
// 이 판정은 다 찼는지보다 먼저 한다.
func (pMgr *Manager) Add(szSessionId string) (int, error) {
	view, bOk := pMgr.fnSource(szSessionId)
	if !bOk {
		return -1, ErrNotFound
	}
	pMgr.mtxData.Lock()
	for _, pEntry := range pMgr.arrSlots {
		if pEntry != nil && (pEntry.szSessionId == szSessionId || (view.M_szServerKey != "" && pEntry.szServerKey == view.M_szServerKey)) {
			pMgr.mtxData.Unlock()
			return pEntry.iSlot, ErrAlready
		}
	}
	iFree := -1
	for iIdx, pEntry := range pMgr.arrSlots {
		if pEntry == nil {
			iFree = iIdx
			break
		}
	}
	if iFree < 0 {
		pMgr.mtxData.Unlock()
		return -1, ErrFull
	}
	ctx, fnCancel := context.WithCancel(context.Background())
	pEntry := &entry{iSlot: iFree, szSessionId: szSessionId, szTitle: view.M_szTitle, szTarget: view.M_szTarget,
		szServerKey: view.M_szServerKey, szColor: view.M_szColor, szEnv: view.M_szEnv, szState: G_cszStateWaiting, fnCancel: fnCancel, chDone: make(chan struct{})}
	pMgr.arrSlots[iFree] = pEntry
	pMgr.mtxData.Unlock()
	pMgr.emitState()
	go pMgr.run(ctx, pEntry)
	return iFree, nil
}

// Remove 는 세션의 모니터링을 멈추고 칸을 비운다. 없으면 아무것도 하지 않는다.
func (pMgr *Manager) Remove(szSessionId string) {
	pMgr.mtxData.Lock()
	var pFound *entry
	for iIdx, pEntry := range pMgr.arrSlots {
		if pEntry != nil && pEntry.szSessionId == szSessionId {
			pFound = pEntry
			pMgr.arrSlots[iIdx] = nil
		}
	}
	pMgr.mtxData.Unlock()
	if pFound == nil {
		return
	}
	pFound.fnCancel()
	pMgr.emitState()
}

// RemoveAll 은 모든 모니터링을 멈춘다. 멈춘 수를 돌려준다.
func (pMgr *Manager) RemoveAll() int {
	pMgr.mtxData.Lock()
	var slStop []*entry
	for iIdx, pEntry := range pMgr.arrSlots {
		if pEntry != nil {
			slStop = append(slStop, pEntry)
			pMgr.arrSlots[iIdx] = nil
		}
	}
	pMgr.mtxData.Unlock()
	for _, pEntry := range slStop {
		pEntry.fnCancel()
	}
	if len(slStop) > 0 {
		pMgr.emitState()
	}
	return len(slStop)
}

// Count 는 쓰는 칸 수다.
func (pMgr *Manager) Count() int {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	iCount := 0
	for _, pEntry := range pMgr.arrSlots {
		if pEntry != nil {
			iCount++
		}
	}
	return iCount
}

// Has 는 세션을 모니터링 중인지다.
func (pMgr *Manager) Has(szSessionId string) bool {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	for _, pEntry := range pMgr.arrSlots {
		if pEntry != nil && pEntry.szSessionId == szSessionId {
			return true
		}
	}
	return false
}

// Interval 은 지금 주기(초)다.
func (pMgr *Manager) Interval() int {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	return pMgr.iIntervalSec
}

// SetInterval 은 주기를 바꾼다. 바뀌면 읽는 중인 칸을 새 주기로 다시 시작한다(표본은 그대로).
func (pMgr *Manager) SetInterval(iSec int) {
	iSec = ClampInterval(iSec)
	pMgr.mtxData.Lock()
	if iSec == pMgr.iIntervalSec {
		pMgr.mtxData.Unlock()
		return
	}
	pMgr.iIntervalSec = iSec
	var slRestart []*entry
	for _, pEntry := range pMgr.arrSlots {
		if pEntry != nil {
			slRestart = append(slRestart, pEntry)
		}
	}
	pMgr.mtxData.Unlock()
	for _, pOld := range slRestart {
		pOld.fnCancel()
		<-pOld.chDone
		pMgr.mtxData.Lock()
		if pMgr.arrSlots[pOld.iSlot] != pOld { // 그 사이에 빠졌다
			pMgr.mtxData.Unlock()
			continue
		}
		ctx, fnCancel := context.WithCancel(context.Background())
		pNew := &entry{iSlot: pOld.iSlot, szSessionId: pOld.szSessionId, szTitle: pOld.szTitle, szTarget: pOld.szTarget, szServerKey: pOld.szServerKey, szColor: pOld.szColor, szEnv: pOld.szEnv,
			szState: G_cszStateWaiting, slSamples: pOld.slSamples, fnCancel: fnCancel, chDone: make(chan struct{})}
		pMgr.arrSlots[pOld.iSlot] = pNew
		pMgr.mtxData.Unlock()
		go pMgr.run(ctx, pNew)
	}
	if len(slRestart) > 0 {
		pMgr.emitState()
	}
}

// List 는 칸들과 표본을 돌려준다(빈 칸은 빠진다).
func (pMgr *Manager) List(bWithSamples bool) []SlotInfo {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	slOut := []SlotInfo{}
	for _, pEntry := range pMgr.arrSlots {
		if pEntry == nil {
			continue
		}
		info := SlotInfo{M_iSlot: pEntry.iSlot, M_szSessionId: pEntry.szSessionId, M_szTitle: pEntry.szTitle,
			M_szTarget: pEntry.szTarget, M_szServerKey: pEntry.szServerKey, M_szColor: pEntry.szColor, M_szEnv: pEntry.szEnv,
			M_szState: pEntry.szState, M_szError: pEntry.szError}
		if bWithSamples {
			info.M_slSamples = append([]Sample(nil), pEntry.slSamples...)
		}
		slOut = append(slOut, info)
	}
	return slOut
}

// Samples 는 세션의 표본(보관 중인 1시간)과 제목을 돌려준다. 없으면 false.
func (pMgr *Manager) Samples(szSessionId string) ([]Sample, string, bool) {
	pMgr.mtxData.Lock()
	defer pMgr.mtxData.Unlock()
	for _, pEntry := range pMgr.arrSlots {
		if pEntry != nil && pEntry.szSessionId == szSessionId {
			return append([]Sample(nil), pEntry.slSamples...), pEntry.szTitle, true
		}
	}
	return nil, "", false
}

func (pMgr *Manager) emitState() {
	if pMgr.fnEmit != nil {
		pMgr.fnEmit("monitor.state", pMgr.List(false))
	}
}

// setState 는 칸이 아직 그 항목이면 상태를 바꾸고 알린다.
func (pMgr *Manager) setState(pEntry *entry, szState string, szError string) {
	pMgr.mtxData.Lock()
	if pMgr.arrSlots[pEntry.iSlot] != pEntry || (pEntry.szState == szState && pEntry.szError == szError) {
		pMgr.mtxData.Unlock()
		return
	}
	pEntry.szState, pEntry.szError = szState, szError
	pMgr.mtxData.Unlock()
	pMgr.emitState()
}

// addSample 은 표본을 넣고 1시간보다 오래된 것은 버린 뒤 monitor.sample 을 보낸다.
func (pMgr *Manager) addSample(pEntry *entry, sample Sample) {
	pMgr.mtxData.Lock()
	if pMgr.arrSlots[pEntry.iSlot] != pEntry {
		pMgr.mtxData.Unlock()
		return
	}
	pEntry.slSamples = append(pEntry.slSamples, sample)
	i64Cut := sample.M_i64At - G_durKeep.Milliseconds()
	iDrop := 0
	for iDrop < len(pEntry.slSamples) && pEntry.slSamples[iDrop].M_i64At < i64Cut {
		iDrop++
	}
	if iDrop > 0 {
		pEntry.slSamples = append([]Sample(nil), pEntry.slSamples[iDrop:]...)
	}
	pMgr.mtxData.Unlock()
	if pMgr.fnEmit != nil {
		pMgr.fnEmit("monitor.sample", pEntry.szSessionId, sample)
	}
}

// run 은 칸 하나의 읽기 반복이다: 연결을 기다려 채널을 열고, 끊기면 다시 연다. 세션이 닫히면 칸을 비운다.
//
// 명령(D187): 처음엔 유닉스용 sh 반복문(Command — 그 안에서 uname 으로 OS 를 고른다). 표본이 하나도 없이 끝나면
// (sh 가 없는 Windows 서버) Windows 용 PowerShell(WindowsCommand)로 바꿔 본다. 한쪽이 표본을 보내면 그 뒤로는 그 명령만 쓰고,
// 연결이 살아 있는데 두 명령 모두 표본 없이 끝나면 "지원 안 함"으로 멈춘다.
func (pMgr *Manager) run(ctx context.Context, pEntry *entry) {
	defer close(pEntry.chDone)
	bWindows := false // 지금 쓰는 명령이 Windows 용인지
	bKnown := false   // 이 명령이 표본을 보낸 적이 있는지(그러면 바꾸지 않는다)
	iEmpty := 0       // 연결이 살아 있는데 표본 없이 끝난 연속 횟수
	for ctx.Err() == nil {
		view, bOk := pMgr.fnSource(pEntry.szSessionId)
		if !bOk {
			pMgr.Remove(pEntry.szSessionId) // 세션이 닫혔다
			return
		}
		if view.Runner == nil {
			pMgr.setState(pEntry, G_cszStateWaiting, "")
			if !sleepCtx(ctx, pMgr.durRetry) {
				return
			}
			continue
		}
		szCommand := Command(pMgr.Interval())
		if bWindows {
			szCommand = WindowsCommand(pMgr.Interval())
		}
		pOut, fnStop, errStart := view.Runner.StartStream(szCommand)
		if errStart != nil {
			pMgr.setState(pEntry, G_cszStateRefused, errStart.Error())
			if !sleepCtx(ctx, 5*pMgr.durRetry) {
				return
			}
			continue
		}
		bUnsupported, bAny := pMgr.readStream(ctx, pEntry, pOut, fnStop)
		if bUnsupported {
			pMgr.setState(pEntry, G_cszStateUnsupported, "")
			return
		}
		if bAny {
			bKnown, iEmpty = true, 0
		} else if !bKnown && ctx.Err() == nil {
			// 표본 없이 끝났다 — 연결이 끊긴 게 아니면 명령이 그 서버에서 돌지 않은 것이다
			if viewNow, bOpen := pMgr.fnSource(pEntry.szSessionId); bOpen && viewNow.Runner != nil {
				iEmpty++
				if iEmpty >= 2 {
					pMgr.setState(pEntry, G_cszStateUnsupported, "")
					return
				}
				bWindows = !bWindows
				continue
			}
		}
		if !sleepCtx(ctx, pMgr.durRetry) {
			return
		}
	}
}

// readStream 은 채널이 끝나거나 ctx 가 끝날 때까지 표본을 읽는다.
// bUnsupported: 표본은 왔는데 값이 하나도 없음(읽는 방법이 없는 OS), bAny: 표본("E")이 하나라도 왔음.
func (pMgr *Manager) readStream(ctx context.Context, pEntry *entry, pOut io.Reader, fnStop func()) (bUnsupported bool, bAny bool) {
	defer fnStop()
	chStop := make(chan struct{})
	defer close(chStop)
	go func() {
		select {
		case <-ctx.Done():
			fnStop() // Scan 을 끝낸다
		case <-chStop:
		}
	}()
	pParser := newParser()
	pScan := bufio.NewScanner(pOut)
	pScan.Buffer(make([]byte, 4096), 64*1024)
	bRunning := false
	for pScan.Scan() {
		sample, bDone := pParser.feedLine(pScan.Text(), pMgr.fnNow().UnixMilli())
		if !bDone {
			continue
		}
		if pParser.unsupported() {
			return true, true
		}
		if !bRunning {
			pMgr.setState(pEntry, G_cszStateRunning, "")
			bRunning = true
		}
		pMgr.addSample(pEntry, sample)
	}
	return pParser.unsupported(), pParser.iBlocks > 0
}

func sleepCtx(ctx context.Context, dur time.Duration) bool {
	timer := time.NewTimer(dur)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

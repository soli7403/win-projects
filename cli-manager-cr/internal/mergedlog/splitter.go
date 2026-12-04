package mergedlog

import "strings"

// G_ciLineMax 는 한 줄로 모으는 최대 길이(글자)다. 넘으면 앞을 버린다(줄바꿈 없이 이어지는 출력에서 메모리를 지킨다).
const G_ciLineMax = 2000

// 줄 나누기 상태.
const (
	g_ciStText = iota
	g_ciStEsc
	g_ciStCsi
	g_ciStOsc
	g_ciStOscEsc
	g_ciStSkip1
)

// LineSplitter 는 세션 출력 조각을 "글자만 남긴 줄"로 바꾼다 (spec/behavior/merged-log.md §2, D190).
// 본창의 출력 트리거 줄 나누기(frontend lib/outputLines.ts, terminal.md §10.1)와 같은 규칙이다:
//   - ANSI 제어 시퀀스(CSI·OSC·문자 집합 선택)를 지운다. 조각이 시퀀스 중간에서 잘려도 이어서 본다.
//   - `\n` 에서 줄이 끝난다(`\r\n` 은 하나). `\r` 뒤에 다른 글자가 오면 그 줄을 처음부터 다시 쓴 것으로 본다.
//   - 백스페이스(BS·DEL)는 앞 글자를 지운다. 탭은 빈칸, 그 밖의 제어 문자는 버린다.
//   - 대체 화면(전체 화면 프로그램 — CSI ? 47·1047·1049 h/l)에 있는 동안의 글은 버린다.
//
// 더해서 **사용자 입력 에코**를 뺀다: 지금 줄을 만드는 동안 사용자 입력이 있었으면(MarkInput) 그 줄은 끝나도 내보내지 않는다
// — 프롬프트와 친 명령, ^C 같은 에코가 통합 로그에 나오지 않게.
//
// 그리고 **다시 그리기 구간**을 표시한다(D191): 커서를 숨긴 채(CSI ? 25 l) 커서를 옮기거나(CSI … H·f) 화면을 지우면(CSI 2·3 J)
// 터미널이 이미 보낸 화면을 다시 그리는 것으로 본다 — Windows 로컬 터미널(ConPTY)은 크기가 바뀌면
// `ESC[?25l ESC[H 줄 ESC[K \r\n … ESC[?25h` 로 보이는 화면을 통째로 다시 보낸다. 구간은 커서를 다시 보이면(CSI ? 25 h),
// 사용자가 입력하면, 또는 300줄을 넘으면 끝난다. 구간이 시작될 때 쓰다 만 반쪽 줄은 버린다(다시 그려질 때 온전히 온다).
// 구간 안의 줄을 걸러 내는 일(이미 보낸 줄과 맞춰 보기)은 Manager 가 한다.
type LineSplitter struct {
	iState       int
	sbParams     strings.Builder
	slCur        []rune
	bPendingCr   bool
	bAlt         bool
	bInput       bool // 지금 줄을 만드는 동안 사용자 입력이 있었다
	bCurHidden   bool // 커서를 숨긴 상태(CSI ? 25 l)
	iRedrawSeq   int  // 다시 그리기 구간 번호(구간이 시작될 때마다 1씩), 0 은 아직 없음
	bRedraw      bool // 지금 다시 그리기 구간 안
	iRedrawLines int  // 지금 구간에서 끝난 줄 수
}

// g_ciRedrawMaxLines 는 다시 그리기 구간 한 번의 줄 수 한도다(넘으면 구간을 끝낸다 — 끝 표시를 못 받아도 계속 거르지 않게).
const g_ciRedrawMaxLines = 300

// FeedResult 는 조각 하나를 넣은 결과다.
type FeedResult struct {
	M_slLines []string // 이번 조각에서 끝난 줄(입력 에코 줄은 빠짐)
	// M_slRedraw 는 줄마다 다시 그리기 구간 번호다(0 이면 보통 줄). M_slLines 와 길이가 같다.
	M_slRedraw  []int
	M_bAltEnter bool // 이번 조각에서 대체 화면에 들어갔다
}

// MarkInput 은 사용자가 이 세션에 입력했다는 표시다 — 지금 만드는 줄(없으면 다음 줄)을 에코로 보고 뺀다.
// 다시 그리기 구간도 끝낸다(입력 뒤에 오는 것은 새 출력이다).
func (pSp *LineSplitter) MarkInput() {
	pSp.bInput = true
	pSp.bRedraw = false
}

func (pSp *LineSplitter) startRedraw() {
	pSp.iRedrawSeq++
	pSp.bRedraw = true
	pSp.iRedrawLines = 0
	pSp.slCur = pSp.slCur[:0] // 쓰다 만 줄은 다시 그려질 때 온전히 온다
	pSp.bPendingCr = false
}

// Feed 는 출력 조각을 넣는다.
func (pSp *LineSplitter) Feed(szChunk string) FeedResult {
	var res FeedResult
	for _, r := range szChunk {
		switch pSp.iState {
		case g_ciStEsc:
			switch r {
			case '[':
				pSp.iState = g_ciStCsi
				pSp.sbParams.Reset()
			case ']':
				pSp.iState = g_ciStOsc
			case '(', ')', '#', '%':
				pSp.iState = g_ciStSkip1
			default:
				pSp.iState = g_ciStText
			}
			continue
		case g_ciStSkip1:
			pSp.iState = g_ciStText
			continue
		case g_ciStCsi:
			if r >= 0x40 && r <= 0x7e {
				if pSp.onCsi(pSp.sbParams.String(), r) {
					res.M_bAltEnter = true
				}
				pSp.iState = g_ciStText
			} else if pSp.sbParams.Len() < 64 {
				pSp.sbParams.WriteRune(r)
			}
			continue
		case g_ciStOsc:
			if r == 0x07 {
				pSp.iState = g_ciStText
			} else if r == 0x1b {
				pSp.iState = g_ciStOscEsc
			}
			continue
		case g_ciStOscEsc:
			if r == '\\' {
				pSp.iState = g_ciStText
			} else {
				pSp.iState = g_ciStOsc
			}
			continue
		}
		switch {
		case r == 0x1b:
			pSp.iState = g_ciStEsc
		case r == '\n':
			pSp.bPendingCr = false
			if !pSp.bAlt && !pSp.bInput {
				iSeq := 0
				if pSp.bRedraw {
					iSeq = pSp.iRedrawSeq
					pSp.iRedrawLines++
					if pSp.iRedrawLines >= g_ciRedrawMaxLines {
						pSp.bRedraw = false
					}
				}
				res.M_slLines = append(res.M_slLines, string(pSp.slCur))
				res.M_slRedraw = append(res.M_slRedraw, iSeq)
			}
			pSp.slCur = pSp.slCur[:0]
			pSp.bInput = false
		case r == '\r':
			pSp.bPendingCr = true
		default:
			if pSp.bPendingCr {
				pSp.bPendingCr = false // CR 뒤에 줄바꿈이 아닌 글자: 같은 줄을 처음부터 다시 쓴다
				pSp.slCur = pSp.slCur[:0]
			}
			switch {
			case r == '\b' || r == 0x7f:
				if len(pSp.slCur) > 0 {
					pSp.slCur = pSp.slCur[:len(pSp.slCur)-1]
				}
			case r == '\t':
				pSp.push(' ')
			case r < 0x20:
				// 그 밖의 제어 문자는 버린다
			default:
				pSp.push(r)
			}
		}
	}
	return res
}

func (pSp *LineSplitter) push(r rune) {
	if pSp.bAlt {
		return
	}
	pSp.slCur = append(pSp.slCur, r)
	if len(pSp.slCur) > G_ciLineMax {
		pSp.slCur = append(pSp.slCur[:0], pSp.slCur[len(pSp.slCur)-G_ciLineMax:]...)
	}
}

// onCsi 는 대체 화면 켜기·끄기와 다시 그리기 구간(커서 숨김·보임, 커서 옮김, 화면 지우기)을 본다. 대체 화면에 새로 들어갔으면 true.
func (pSp *LineSplitter) onCsi(szParams string, rFinal rune) bool {
	switch rFinal {
	case 'H', 'f': // 커서 옮김
		if pSp.bCurHidden && !pSp.bAlt {
			pSp.startRedraw()
		}
		return false
	case 'J': // 화면 지우기(2: 전체, 3: 스크롤백까지)
		if (szParams == "2" || szParams == "3") && pSp.bCurHidden && !pSp.bAlt {
			pSp.startRedraw()
		}
		return false
	}
	if (rFinal != 'h' && rFinal != 'l') || !strings.HasPrefix(szParams, "?") {
		return false
	}
	for _, szMode := range strings.Split(szParams[1:], ";") {
		if szMode == "25" {
			pSp.bCurHidden = rFinal == 'l'
			if rFinal == 'h' {
				pSp.bRedraw = false // 커서를 다시 보이면 다시 그리기가 끝났다
			}
			continue
		}
		if szMode == "47" || szMode == "1047" || szMode == "1049" {
			bWas := pSp.bAlt
			pSp.bAlt = rFinal == 'h'
			pSp.slCur = pSp.slCur[:0]
			pSp.bPendingCr = false
			return !bWas && pSp.bAlt
		}
	}
	return false
}

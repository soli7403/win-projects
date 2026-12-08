// Package redact 는 화면 출력 줄에 찍힌 비밀값을 가린다 (spec/behavior/mcp.md §10.5, D227).
// AI 연결(MCP)이 세션 출력·세션 로그를 AI 도구에 내주기 전에 쓴다.
// 흔한 꼴(이름=값, Authorization 머리말, 알려진 토큰 머리, 주소 안의 비밀번호, 비밀 키 블록)만 잡는다 —
// 새는 것을 줄이는 장치이지 막는 장치가 아니다.
package redact

import (
	"regexp"
	"strings"
)

// G_cszMask 는 가린 자리에 넣는 글이다.
const G_cszMask = "***"

// G_cszKeyLine 은 비밀 키 블록 안의 줄을 바꿔 넣는 글이다. AI 가 읽는 글이라 번역하지 않는다.
const G_cszKeyLine = "[private key line hidden]"

// G_ciPatternMax 는 사용자 패턴 하나의 길이 상한, G_ciPatternsMax 는 사용자 패턴 수의 상한이다.
const (
	G_ciPatternMax  = 300
	G_ciPatternsMax = 50
)

// rule 은 기본 규칙 하나다: pRe 에 맞은 곳을 szRepl 로 바꾼다($1 같은 묶음 참조를 쓴다).
type rule struct {
	pRe    *regexp.Regexp
	szRepl string
}

// g_slRules 는 기본 규칙이다. 줄 하나에 차례로 건다.
var g_slRules = []rule{
	// 주소 안의 비밀번호: scheme://user:비밀번호@host
	{regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://[^\s/:@]+):[^\s/@]+@`), "$1:" + G_cszMask + "@"},
	// Authorization: Bearer xxx / Basic xxx
	{regexp.MustCompile(`(?i)(authorization["']?\s*[:=]\s*["']?(?:bearer|basic|token|digest)?\s*)[^\s"']+`), "$1" + G_cszMask},
	{regexp.MustCompile(`(?i)\b(bearer\s+)[A-Za-z0-9._~+/=-]{16,}`), "$1" + G_cszMask},
	// 이름=값, 이름: 값, "이름": "값" — 이름에 password·secret·token·api key 등이 든 것
	{regexp.MustCompile(`(?i)((?:^|[^A-Za-z0-9])[\w.-]*(?:passw(?:or)?d|passwd|pwd|secret|token|api[_-]?key|access[_-]?key|private[_-]?key|credential|auth[_-]?key)[\w.-]*["']?\s*[=:]\s*)("[^"]*"|'[^']*'|[^\s"',;]+)`),
		"$1" + G_cszMask},
	// 명령 옵션: --password xxx, --token=xxx, mysql -pXXXX
	{regexp.MustCompile(`(?i)(--?(?:password|passwd|pass|token|secret|api-key|apikey)\s+)[^\s-]\S*`), "$1" + G_cszMask},
	{regexp.MustCompile(`(?i)(\b(?:mysql|mysqldump|mysqladmin|mariadb)\b.*?\s-p)[^\s-]\S*`), "$1" + G_cszMask},
	{regexp.MustCompile(`(?i)(\bsshpass\s+-p\s*)\S+`), "$1" + G_cszMask},
	// 알려진 토큰 꼴: AWS 접근 키, GitHub·GitLab·Slack·OpenAI 류 토큰, JWT
	{regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`), G_cszMask},
	{regexp.MustCompile(`\b(?:gh[pousr]_[A-Za-z0-9]{20,}|github_pat_\w{20,}|glpat-[\w-]{20,}|xox[baprs]-[A-Za-z0-9-]{10,}|sk-[A-Za-z0-9_-]{20,})`), G_cszMask},
	{regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`), G_cszMask},
}

var (
	g_pReKeyBegin = regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`)
	g_pReKeyEnd   = regexp.MustCompile(`-----END [A-Z0-9 ]*PRIVATE KEY-----`)
)

// g_ciKeyBlockMax 는 끝 줄을 못 본 채 비밀 키 블록으로 보는 줄 수의 상한이다(끝 줄이 잘려도 뒤 출력을 끝없이 가리지 않게).
const g_ciKeyBlockMax = 200

// KeyTracker 는 줄을 차례로 받아 비밀 키 블록(-----BEGIN … PRIVATE KEY----- 부터 END 까지) 안인지 따진다.
type KeyTracker struct {
	iLeft int // 블록 안이면 남은 줄 수(0 이면 블록 밖)
}

// Track 은 이 줄이 비밀 키 블록의 줄인지다(시작·끝 줄 포함).
func (pTracker *KeyTracker) Track(szLine string) bool {
	if pTracker.iLeft > 0 {
		pTracker.iLeft--
		if g_pReKeyEnd.MatchString(szLine) {
			pTracker.iLeft = 0
		}
		return true
	}
	if g_pReKeyBegin.MatchString(szLine) {
		if !g_pReKeyEnd.MatchString(szLine) {
			pTracker.iLeft = g_ciKeyBlockMax
		}
		return true
	}
	return false
}

// Masker 는 줄에서 비밀값을 가린다. 값은 바뀌지 않으므로 여러 고루틴이 함께 써도 된다.
type Masker struct {
	slCustom []*regexp.Regexp
}

// New 는 기본 규칙에 사용자 패턴(Go RE2, 맞은 곳 전체를 가린다)을 더한 Masker 를 만든다.
// 읽을 수 없는 패턴·너무 긴 패턴은 건너뛰고 그 목록을 함께 돌려준다.
func New(slPatterns []string) (*Masker, []string) {
	pMasker := &Masker{}
	var slBad []string
	for _, szPattern := range slPatterns {
		szPattern = strings.TrimSpace(szPattern)
		if szPattern == "" {
			continue
		}
		if len(szPattern) > G_ciPatternMax || len(pMasker.slCustom) >= G_ciPatternsMax {
			slBad = append(slBad, szPattern)
			continue
		}
		pRe, errRe := regexp.Compile(szPattern)
		if errRe != nil || pRe.MatchString("") { // 빈 글에 맞는 패턴은 글자마다 가림 표시를 끼워 넣는다
			slBad = append(slBad, szPattern)
			continue
		}
		pMasker.slCustom = append(pMasker.slCustom, pRe)
	}
	return pMasker, slBad
}

// Line 은 줄 하나에서 비밀값을 가린 글이다. pMasker 가 nil 이면 그대로 돌려준다.
func (pMasker *Masker) Line(szLine string) string {
	if pMasker == nil || szLine == "" {
		return szLine
	}
	for _, one := range g_slRules {
		szLine = one.pRe.ReplaceAllString(szLine, one.szRepl)
	}
	for _, pRe := range pMasker.slCustom {
		szLine = pRe.ReplaceAllLiteralString(szLine, G_cszMask)
	}
	return szLine
}

// Stream 은 줄을 차례로 받아 가리는 함수를 만든다(비밀 키 블록까지 따진다). 로그 파일처럼 처음부터 읽는 글에 쓴다.
// pMasker 가 nil 이면 그대로 돌려주는 함수다.
func (pMasker *Masker) Stream() func(string) string {
	if pMasker == nil {
		return func(szLine string) string { return szLine }
	}
	var tracker KeyTracker
	return func(szLine string) string {
		if tracker.Track(szLine) {
			return G_cszKeyLine
		}
		return pMasker.Line(szLine)
	}
}

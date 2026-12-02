package session

import (
	"dariterm/internal/i18n"
	"strings"
	"sync"
	"time"
)

// 서버 OS 읽기 (ui/panes.md §2.8, session.md §5.2, D178).
// 사용자가 창 머리글의 OS 버튼을 누르고 확인하면 **지금 창의 셸에** 명령 한 줄을 입력하고,
// 출력에서 시작·끝 표지 사이를 읽어 OS 이름을 얻는다. SSH 의 별도 채널을 열지 않으므로
// 서버가 세션(채널)을 하나만 허용해도(MaxSessions=1) 되고, 텔넷·시리얼에서도 같은 방법이다.

// g_durOsProbeTimeout 은 명령을 보낸 뒤 끝 표지를 기다리는 시간이다 (시험에서 줄이려고 변수).
var g_durOsProbeTimeout = 5 * time.Second

// 출력의 시작·끝 표지. 보내는 명령에는 `__DT_OS_"B"__` 처럼 따옴표로 쪼개 적으므로,
// 서버가 되돌려 보이는 명령 줄(에코)에는 이어진 표지가 나오지 않고 printf 의 출력에만 나온다.
const (
	G_cszOsProbeBegin = "__DT_OS_B__"
	G_cszOsProbeEnd   = "__DT_OS_E__"
)

// G_cszOsProbeCommand 는 셸에 입력하는 한 줄이다 (끝에 Enter 를 붙여 보낸다).
//   - 앞의 공백: HISTCONTROL=ignorespace(bash)·HIST_IGNORE_SPACE(zsh)면 기록에 남지 않는다.
//   - 리다이렉션(2>/dev/null)을 쓰지 않는다 — csh·tcsh(FreeBSD root 의 기본 셸)는 문법이 달라 줄 전체가 실패한다.
//     grep -s 가 파일이 없을 때의 오류를 숨긴다.
//   - sh·bash·zsh·ksh·ash(busybox)·fish·csh·tcsh 에서 같은 뜻이다.
const G_cszOsProbeCommand = ` printf '%s\n' __DT_OS_"B"__; grep -sE '^(NAME|VERSION_ID|PRETTY_NAME)=' /etc/os-release; uname -srm; printf '%s\n' __DT_OS_"E"__`

// g_ciOsProbeBufMax 는 표지를 찾으며 모아 두는 출력의 상한(바이트)이다. 넘으면 앞부분을 버린다.
const g_ciOsProbeBufMax = 64 * 1024

// g_ciOsNameMaxRunes 는 짧은 이름의 최대 글자 수다. 넘으면 잘라 "…" 를 붙인다 (머리글이 길어지지 않게).
const g_ciOsNameMaxRunes = 20

// OsInfo 는 읽은 서버 OS 다 (store.md §3 hosts[].os 의 name·detail).
type OsInfo struct {
	// Name 은 머리글에 보이는 짧은 이름이다 (예: "Rocky 9.8", "Ubuntu 22.04", "FreeBSD 14.1").
	Name string `json:"name"`
	// Detail 은 마우스를 올리면 보이는 긴 설명이다 (PRETTY_NAME 과 uname -srm, " · " 로 잇는다).
	Detail string `json:"detail,omitempty"`
}

// osProbe 는 진행 중인 OS 읽기 하나다. 읽기 루프가 feed 로 출력을 넣는다.
type osProbe struct {
	mtxData sync.Mutex
	sbBuf   strings.Builder
	chDone  chan string // 표지 사이의 글(ANSI 와 CR 을 지운 것). 한 번만 보낸다
	bDone   bool
}

// feed 는 화면 출력 조각을 모으고, 시작·끝 표지가 모두 오면 그 사이 글을 chDone 으로 보낸다.
func (pProbe *osProbe) feed(szText string) {
	pProbe.mtxData.Lock()
	defer pProbe.mtxData.Unlock()
	if pProbe.bDone || szText == "" {
		return
	}
	pProbe.sbBuf.WriteString(szText)
	szAll := pProbe.sbBuf.String()
	if len(szAll) > g_ciOsProbeBufMax {
		// 표지가 조각 경계에 걸쳐 있을 수 있으므로 뒤쪽은 넉넉히 남긴다.
		szAll = szAll[len(szAll)-g_ciOsProbeBufMax/2:]
		pProbe.sbBuf.Reset()
		pProbe.sbBuf.WriteString(szAll)
	}
	szBody, bOk := osProbeBlock(szAll)
	if !bOk {
		return
	}
	pProbe.bDone = true
	pProbe.chDone <- szBody
}

// osProbeBlock 은 출력에서 시작 표지 뒤 ~ 끝 표지 앞의 글을 꺼낸다 (ANSI 시퀀스·CR 을 지운 뒤).
func osProbeBlock(szOut string) (string, bool) {
	szClean := StripForLog(szOut)
	iBegin := strings.Index(szClean, G_cszOsProbeBegin)
	if iBegin < 0 {
		return "", false
	}
	szRest := szClean[iBegin+len(G_cszOsProbeBegin):]
	iEnd := strings.Index(szRest, G_cszOsProbeEnd)
	if iEnd < 0 {
		return "", false
	}
	return szRest[:iEnd], true
}

// ParseOsProbe 는 표지 사이의 글에서 OS 를 읽는다. 알 수 없으면 false.
// 짧은 이름은 OS 가 스스로 내는 이름의 대소문자를 그대로 쓴다.
//   - /etc/os-release 가 있으면 NAME·VERSION_ID 로(ShortOsName): "Rocky Linux"+"9.8" → "Rocky 9.8". PRETTY_NAME 은 긴 설명에.
//   - 없으면(FreeBSD·macOS·옛 리눅스) uname -srm 으로: "FreeBSD 14.1-RELEASE amd64" → "FreeBSD 14.1".
func ParseOsProbe(szBlock string) (OsInfo, bool) {
	var szName, szVersion, szPretty, szUname string
	for _, szLine := range strings.Split(szBlock, "\n") {
		szLine = strings.TrimSpace(szLine)
		switch {
		case szLine == "":
		case strings.HasPrefix(szLine, "NAME="):
			szName = osReleaseValue(szLine[len("NAME="):])
		case strings.HasPrefix(szLine, "VERSION_ID="):
			szVersion = osReleaseValue(szLine[len("VERSION_ID="):])
		case strings.HasPrefix(szLine, "PRETTY_NAME="):
			szPretty = osReleaseValue(szLine[len("PRETTY_NAME="):])
		case szUname == "" && isUnameLine(szLine):
			szUname = szLine
		}
	}
	info := OsInfo{}
	if szName != "" {
		info.Name = ShortOsName(szName, szVersion)
	} else if szUname != "" {
		info.Name = shortUnameName(szUname)
	}
	if info.Name == "" {
		return OsInfo{}, false
	}
	slDetail := []string{}
	if szPretty != "" {
		slDetail = append(slDetail, szPretty)
	}
	if szUname != "" {
		slDetail = append(slDetail, szUname)
	}
	info.Detail = strings.Join(slDetail, " · ")
	info.Name = clipRunes(info.Name, g_ciOsNameMaxRunes)
	return info, true
}

// osReleaseValue 는 os-release 의 값에서 따옴표를 벗긴다.
func osReleaseValue(szValue string) string {
	szValue = strings.TrimSpace(szValue)
	if len(szValue) >= 2 && (szValue[0] == '"' || szValue[0] == '\'') && szValue[len(szValue)-1] == szValue[0] {
		szValue = szValue[1 : len(szValue)-1]
	}
	return strings.TrimSpace(szValue)
}

// isUnameLine 은 uname -srm 출력처럼 보이는 줄인지 본다 (셸의 오류 줄 "uname: …", "fish: …" 와 명령 에코는 뺀다).
func isUnameLine(szLine string) bool {
	if strings.Contains(szLine, ":") || strings.Contains(szLine, "__DT_OS_") || strings.Contains(szLine, "printf") {
		return false
	}
	slFields := strings.Fields(szLine)
	return len(slFields) >= 2 && len(slFields) <= 4
}

// g_mapOsShortName 은 NAME 이 길어 흔히 줄여 부르는 배포판의 짧은 이름이다 (그 밖은 "Linux" 낱말만 뺀다).
var g_mapOsShortName = map[string]string{
	"Red Hat Enterprise Linux":        "RHEL",
	"Red Hat Enterprise Linux Server": "RHEL",
	"SUSE Linux Enterprise Server":    "SLES",
	"Oracle Linux Server":             "Oracle Linux",
	"Amazon Linux":                    "Amazon Linux",
}

// ShortOsName 은 os-release 의 NAME·VERSION_ID 로 머리글에 쓸 짧은 이름을 만든다 (대소문자는 NAME 그대로).
// "Rocky Linux"+"9.8" → "Rocky 9.8", "Debian GNU/Linux"+"12" → "Debian 12", "CentOS Linux"+"7" → "CentOS 7",
// "Red Hat Enterprise Linux"+"9.4" → "RHEL 9.4", "Arch Linux"+"" → "Arch".
func ShortOsName(szName string, szVersion string) string {
	szShort, bOk := g_mapOsShortName[szName]
	if !bOk {
		slKeep := []string{}
		for _, szWord := range strings.Fields(szName) {
			if szWord == "Linux" || szWord == "GNU/Linux" {
				continue
			}
			slKeep = append(slKeep, szWord)
		}
		szShort = strings.Join(slKeep, " ")
		if szShort == "" {
			szShort = szName // NAME 이 "Linux" 하나뿐인 경우
		}
	}
	if szVersion != "" {
		szShort += " " + szVersion
	}
	return szShort
}

// shortUnameName 은 uname -srm 한 줄로 짧은 이름을 만든다 (대소문자는 uname 그대로).
// "FreeBSD 14.1-RELEASE amd64" → "FreeBSD 14.1", "Darwin 23.5.0 arm64" → "macOS", "Linux 3.10.0-1160.el7.x86_64 x86_64" → "Linux 3.10".
func shortUnameName(szUname string) string {
	slFields := strings.Fields(szUname)
	szSys := slFields[0]
	if szSys == "Darwin" {
		return "macOS" // Darwin 버전은 macOS 버전과 다르다 — 이름만
	}
	if len(slFields) < 2 {
		return szSys
	}
	szRel := slFields[1]
	if iDash := strings.IndexByte(szRel, '-'); iDash > 0 {
		szRel = szRel[:iDash]
	}
	if szSys == "Linux" {
		// 커널 버전은 "주.부" 까지만
		if slParts := strings.SplitN(szRel, ".", 3); len(slParts) >= 2 {
			szRel = slParts[0] + "." + slParts[1]
		}
	}
	return szSys + " " + szRel
}

// clipRunes 는 글자 수가 넘으면 잘라 "…" 를 붙인다.
func clipRunes(szText string, iMax int) string {
	slRunes := []rune(szText)
	if len(slRunes) <= iMax {
		return szText
	}
	return strings.TrimSpace(string(slRunes[:iMax-1])) + "…"
}

// feedOsProbe 는 읽기 루프가 화면 출력 조각마다 부른다. 진행 중인 OS 읽기가 있으면 넘긴다.
func (pSession *Session) feedOsProbe(szText string) {
	pSession.mtxData.Lock()
	pProbe := pSession.osProbe
	pSession.mtxData.Unlock()
	if pProbe != nil {
		pProbe.feed(szText)
	}
}

// ReadOs 는 지금 창의 셸에 OS 를 읽는 명령을 입력하고 결과를 기다린다 (D178).
// 연결돼 있지 않거나, 파일 전송(ZMODEM·XMODEM) 중이거나, HEX 보기 중이거나, 이미 읽는 중이면 오류.
// 끝 표지가 시간 안에 오지 않으면(셸 프롬프트가 아닌 상태·명령이 없는 장비) be.os.timeout,
// 왔는데 OS 를 알 수 없으면 be.os.unknown. 성공하면 세션 정보의 remoteOs 를 바꾸고 session.state 를 보낸다.
func (pSession *Session) ReadOs() (OsInfo, error) {
	pProbe, errStart := pSession.startOsProbe()
	if errStart != nil {
		return OsInfo{}, errStart
	}
	return pSession.waitOsProbe(pProbe, g_durOsProbeTimeout)
}

// g_durOsAutoTimeout 은 백그라운드 읽기(exec 채널)의 시한이다.
var g_durOsAutoTimeout = 10 * time.Second

// BackgroundRunner 는 터미널과 별개의 채널로 명령을 실행해 표준 출력을 돌려줄 수 있는 Transport 다 (SSH 의 exec 채널).
type BackgroundRunner interface {
	BackgroundOutput(szCommand string, durTimeout time.Duration) (string, error)
}

// startBackgroundOs 는 창(세션)이 열려 처음 접속에 성공했을 때 한 번 서버 OS 를 **백그라운드에서** 읽는다 (D180).
// 재접속 때는 다시 읽지 않는다(사용자 지시 "창이 열릴 때마다 백그라운드에서 한 번").
// cfg.AutoReadOs 이고 연결이 BackgroundRunner(SSH)일 때만. 같은 명령을 터미널과 별개의 exec 채널로 실행하므로
// 메인 창에는 아무것도 입력되지 않고 보이지도 않는다 — 메인 창에는 사용자가 [OS 읽기]를 누를 때만 입력한다.
// 읽으면 세션 정보 remoteOs 를 바꿔 session.state 를 보내고 cfg.OnOsRead 로 알린다(돌려준 글이 있으면 메인 창에 안내 한 줄 — 저장된 OS 와 달라졌을 때). 실패(채널 거부·시간 초과·알 수 없음)는
// OnOsRead 에 오류로만 알리고 화면에는 아무것도 하지 않는다(머리글은 그대로 — 모르면 unknown).
func (pSession *Session) startBackgroundOs(conn Transport, iGen int) {
	if !pSession.cfg.AutoReadOs {
		return
	}
	runner, bOk := conn.(BackgroundRunner)
	if !bOk {
		return
	}
	pSession.mtxData.Lock()
	if pSession.osBgDone {
		pSession.mtxData.Unlock()
		return // 창(세션)마다 한 번 — 재접속해도 다시 읽지 않는다
	}
	pSession.osBgDone = true
	pSession.mtxData.Unlock()
	go func() {
		info, errRead := readOsWith(runner)
		if !pSession.isCurrent(iGen) {
			return // 그 사이 닫혔거나 다시 접속했다
		}
		if errRead == nil {
			pSession.mtxData.Lock()
			pSession.info.M_szRemoteOs = info.Name
			pSession.mtxData.Unlock()
			pSession.publishState()
		}
		if pSession.cfg.OnOsRead == nil {
			return
		}
		if szNotice := pSession.cfg.OnOsRead(info, errRead); szNotice != "" && pSession.isCurrent(iGen) {
			// 저장된 OS 와 달라졌다: 메인 창에 안내 한 줄(화면 출력만 — 셸에는 아무것도 보내지 않는다).
			pSession.writeOutput("\r\n" + notice(G_cszColorWarn, szNotice))
		}
	}()
}

// readOsWith 는 별개 채널에서 OS 를 읽는 명령을 실행하고 출력의 표지 사이를 읽는다.
func readOsWith(runner BackgroundRunner) (OsInfo, error) {
	szOut, errRun := runner.BackgroundOutput(G_cszOsProbeCommand, g_durOsAutoTimeout)
	if errRun != nil {
		return OsInfo{}, errRun
	}
	szBlock, bOk := osProbeBlock(szOut)
	if !bOk {
		return OsInfo{}, i18n.NewError("be.os.unknown")
	}
	info, bOk := ParseOsProbe(szBlock)
	if !bOk {
		return OsInfo{}, i18n.NewError("be.os.unknown")
	}
	return info, nil
}

// startOsProbe 는 읽기를 등록하고 명령 줄을 지금 창에 보낸다. 사용자가 누른 입력으로 친다(session.md §4 사용자 종료 판단).
// 연결돼 있지 않거나, 파일 전송(ZMODEM·XMODEM) 중이거나, HEX 보기 중이거나, 이미 읽는 중이면 오류.
func (pSession *Session) startOsProbe() (*osProbe, error) {
	conn := pSession.Transport()
	if conn == nil {
		return nil, i18n.NewError("be.os.notConnected")
	}
	if pSession.zActive.Load() || pSession.xm.Load() != nil || pSession.hexView.Load() {
		return nil, i18n.NewError("be.os.busy")
	}
	pProbe := &osProbe{chDone: make(chan string, 1)}
	pSession.mtxData.Lock()
	if pSession.osProbe != nil {
		pSession.mtxData.Unlock()
		return nil, i18n.NewError("be.os.running")
	}
	pSession.osProbe = pProbe
	pSession.tLastInput = time.Now()
	pSession.mtxData.Unlock()
	if errSend := pSession.send(conn, Encode(pSession.cfg.Encoding, G_cszOsProbeCommand+"\r")); errSend != nil {
		pSession.clearOsProbe(pProbe)
		return nil, i18n.Errorf("be.os.sendFailed", errSend, "error", errSend.Error())
	}
	return pProbe, nil
}

// clearOsProbe 는 끝난 읽기를 세션에서 뗀다 (그 사이 다른 읽기가 걸렸으면 두고).
func (pSession *Session) clearOsProbe(pProbe *osProbe) {
	pSession.mtxData.Lock()
	if pSession.osProbe == pProbe {
		pSession.osProbe = nil
	}
	pSession.mtxData.Unlock()
}

// waitOsProbe 는 끝 표지를 기다려 OS 를 읽는다. 성공하면 세션 정보의 remoteOs 를 바꾸고 session.state 를 보낸다.
// 끝 표지가 시간 안에 오지 않으면(셸 프롬프트가 아닌 상태·명령이 없는 장비) be.os.timeout, 왔는데 OS 를 알 수 없으면 be.os.unknown.
func (pSession *Session) waitOsProbe(pProbe *osProbe, durTimeout time.Duration) (OsInfo, error) {
	defer pSession.clearOsProbe(pProbe)
	timer := time.NewTimer(durTimeout)
	defer timer.Stop()
	var szBlock string
	select {
	case szBlock = <-pProbe.chDone:
	case <-timer.C:
		return OsInfo{}, i18n.NewError("be.os.timeout")
	}
	info, bOk := ParseOsProbe(szBlock)
	if !bOk {
		return OsInfo{}, i18n.NewError("be.os.unknown")
	}
	pSession.mtxData.Lock()
	pSession.info.M_szRemoteOs = info.Name
	pSession.mtxData.Unlock()
	pSession.publishState()
	return info, nil
}

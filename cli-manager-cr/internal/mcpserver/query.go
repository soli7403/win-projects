package mcpserver

import (
	"regexp"
	"strings"
)

// 조회 명령 판정 (spec/behavior/mcp.md §10.4, D226).
// 제어 수준이 "조회 명령은 묻지 않기"인 세션에서 run_command 가 승인 없이 실행해도 되는 명령인지 본다.
//
// 허용 목록 방식이다 — 프로그램도, 그 프로그램의 옵션도 목록에 있는 것만 받는다(독립 검토에서 "쓰는 옵션만 막는" 방식은
// 줄여 쓴 긴 옵션·묶어 쓴 짧은 옵션·따옴표로 쪼갠 낱말·글롭으로 빠져나갔다).
//   - 명령은 `|`·`;`·`&&`·`||` 로 이은 토막들이고, 토막이 모두 조회여야 한다(D230 — 조회를 이어 붙인 `ls; df | tail`, `grep x f && tail f`).
//     `&` 하나(뒤에서 돌리기)와 빈 토막(`ls;`, `;;`)은 받지 않는다.
//   - 셸이 따로 풀이하는 글자가 없어야 한다: `$`·백틱·역슬래시·`!` 는 어디에도, `< > ( ) { } [ ] # ^ * ?` 는 따옴표 밖에.
//   - 낱말은 따옴표를 걷어 낸 꼴로 본다(셸이 보는 꼴). 비밀값이 든 이름(g_pReQuerySensitive)이 낱말에 있으면 아니다.
//   - 낱말 `-`·`--` 는 받지 않는다(표준 입력·옵션 끝 표시로 검사를 비껴간다).
//
// 아니라고 본 명령은 막는 것이 아니라 평소대로 사용자에게 묻는다 — 그래서 애매하면 아니라고 본다.

// g_pReQuerySensitive 는 조회 명령이라도 묻게 하는 낱말이다(비밀값이 든 파일·자원, 장치 파일).
var g_pReQuerySensitive = regexp.MustCompile(`(?i)shadow|sudoers|\.ssh|id_(rsa|dsa|ecdsa|ed25519)|\.pem|\.key\b|\.p12|\.pfx|\.ppk|\.jks|\.pgpass|\.netrc|\.aws|` +
	`credential|secret|passw|token|\.env\b|kube/config|kubeconfig|environ|_history|vault|keystore|\.gnupg|private|/dev/|kcore|authorized_keys|wallet`)

// querySpec 은 프로그램 하나에서 조회로 받는 인자다.
type querySpec struct {
	szShort  string                     // 받는 짧은 옵션 글자(묶어 써도 글자마다 본다). '#' 이 있으면 숫자도 받는다(-20, -n5)
	slLong   []string                   // 받는 긴 옵션(--name 또는 --name=값, 줄여 쓴 것은 받지 않는다)
	bNoWords bool                       // 옵션이 아닌 낱말(파일 이름 등)을 받지 않는다
	slNeed   []string                   // 이 낱말이 모두 있어야 한다(예: --no-pager)
	fnArgs   func(slArgs []string) bool // 있으면 위 규칙 대신 이것으로만 본다
}

// ok 는 인자들이 이 프로그램의 조회 규칙에 맞는지다.
func (spec querySpec) ok(slArgs []string) bool {
	if spec.fnArgs != nil {
		return spec.fnArgs(slArgs)
	}
	for _, szNeed := range spec.slNeed {
		if !hasWord(slArgs, szNeed) {
			return false
		}
	}
	for _, szArg := range slArgs {
		switch {
		case strings.HasPrefix(szArg, "--"):
			szName, _, _ := strings.Cut(szArg, "=")
			if !hasWord(spec.slLong, szName) {
				return false
			}
		case strings.HasPrefix(szArg, "-"):
			for _, r := range szArg[1:] {
				if r >= '0' && r <= '9' && strings.ContainsRune(spec.szShort, '#') {
					continue
				}
				if r == '#' || !strings.ContainsRune(spec.szShort, r) {
					return false
				}
			}
		case spec.bNoWords:
			return false
		}
	}
	return true
}

func hasWord(slWords []string, szWord string) bool {
	for _, szOne := range slWords {
		if szOne == szWord {
			return true
		}
	}
	return false
}

// queryExact 는 인자가 모두 주어진 낱말 가운데 하나일 때만 조회다(인자가 없어도 된다).
func queryExact(slAllowed ...string) querySpec {
	return querySpec{fnArgs: func(slArgs []string) bool {
		for _, szArg := range slArgs {
			if !hasWord(slAllowed, szArg) {
				return false
			}
		}
		return true
	}}
}

// querySub 는 첫 인자(하위 명령)가 slSubs 가운데 하나이고 나머지가 spec 에 맞을 때만 조회다.
func querySub(spec querySpec, slSubs ...string) querySpec {
	return querySpec{fnArgs: func(slArgs []string) bool {
		return len(slArgs) > 0 && hasWord(slSubs, slArgs[0]) && spec.ok(slArgs[1:])
	}}
}

var (
	g_pReQueryPlain = regexp.MustCompile(`^[A-Za-z0-9_.:,@/%+=-]+$`)
	// find 의 값(-mtime -1, -size -10k).
	g_pReQueryNumber = regexp.MustCompile(`^-\d+[a-zA-Z]?$`)
	// find 가 받는 검사·동작(읽기만 하는 것).
	g_slQueryFind = []string{"-name", "-iname", "-type", "-mtime", "-mmin", "-atime", "-ctime", "-size", "-maxdepth", "-mindepth", "-newer",
		"-user", "-group", "-perm", "-path", "-ipath", "-empty", "-print", "-ls", "-xdev", "-not", "-o", "-a", "-and", "-or", "-regex",
		"-iregex", "-daystart", "-readable", "-links"}
	// ps 에서 `-` 없이 쓰는 꼴(환경 변수를 보이는 e 는 없다).
	g_slQueryPsBsd = []string{"a", "x", "u", "ax", "au", "aux", "axu", "auxw", "auxww", "axuw", "axuww"}
)

// g_mQuery 는 조회 명령으로 보는 프로그램과 그 인자 규칙이다. 이름만 본다(경로가 붙은 것은 조회로 보지 않는다).
var g_mQuery = map[string]querySpec{
	// 파일·폴더 보기
	"ls":        {szShort: "aAlhtrSdF1RiLnopgGkQXcu", slLong: []string{"--all", "--human-readable", "--full-time", "--color"}},
	"ll":        {szShort: "aAlhtrSdF1RiLnopgGkQXcu", slLong: []string{"--all", "--human-readable", "--full-time", "--color"}},
	"pwd":       {bNoWords: true},
	"cat":       {szShort: "nAbsvET"},
	"head":      {szShort: "ncqv#"},
	"tail":      {szShort: "ncfFqv#"},
	"tac":       {},
	"nl":        {},
	"zcat":      {},
	"wc":        {szShort: "lwcmL"},
	"stat":      {szShort: "Lfct"},
	"file":      {},
	"du":        {szShort: "shackmxd#", slLong: []string{"--max-depth", "--total", "--human-readable", "--summarize"}},
	"df":        {szShort: "hTikmalP", slLong: []string{"--total", "--human-readable"}},
	"basename":  {},
	"dirname":   {},
	"realpath":  {},
	"readlink":  {szShort: "femn"},
	"md5sum":    {szShort: "cbt"},
	"sha1sum":   {szShort: "cbt"},
	"sha256sum": {szShort: "cbt"},
	"cksum":     {},
	"diff":      {szShort: "urqiwbBNy"},
	"cmp":       {szShort: "slb"},
	"hexdump":   {szShort: "Cnsv"},
	"od":        {szShort: "cxAtNjv"},
	"tree":      {szShort: "adLfpshDugC#"},
	"find": {fnArgs: func(slArgs []string) bool {
		for _, szArg := range slArgs {
			if strings.HasPrefix(szArg, "-") && !hasWord(g_slQueryFind, szArg) && !g_pReQueryNumber.MatchString(szArg) {
				return false
			}
		}
		return true
	}},
	// 글 고르기(파이프 안)
	"grep": {szShort: "iIvnHhlLcowxrREFPAaBCmsqe#", slLong: []string{"--color", "--include", "--exclude", "--exclude-dir", "--line-number",
		"--ignore-case", "--invert-match", "--count", "--max-count", "--context", "--after-context", "--before-context", "--no-messages", "--recursive"}},
	"egrep":  {szShort: "iIvnHhlLcowxrAaBCmsqe#"},
	"fgrep":  {szShort: "iIvnHhlLcowxrAaBCmsqe#"},
	"zgrep":  {szShort: "iIvnHhlLcowxEFAaBCmsqe#"},
	"cut":    {szShort: "dfcbs", slLong: []string{"--complement"}},
	"tr":     {szShort: "dsct"},
	"column": {szShort: "tsn"},
	"echo":   {szShort: "neE"},
	"sort":   {szShort: "nrukthfbgVMsc#"},
	"uniq":   {szShort: "cdiu", bNoWords: true}, // 파이프 안에서만(파일 인자의 둘째는 쓰는 파일이다)
	// 시스템 상태
	"whoami":  {bNoWords: true},
	"id":      {szShort: "ugnG"},
	"groups":  {},
	"uname":   {szShort: "arsmnvop", bNoWords: true},
	"uptime":  {szShort: "sp", bNoWords: true},
	"free":    {szShort: "hmgkbtw", bNoWords: true},
	"nproc":   {bNoWords: true},
	"lscpu":   {bNoWords: true},
	"lsblk":   {szShort: "faplm"},
	"lsmem":   {bNoWords: true},
	"vmstat":  {szShort: "sdwtSa"},
	"iostat":  {szShort: "xdckmtNpzy"},
	"mpstat":  {szShort: "PAu"},
	"sar":     {szShort: "urbdqnBWA"},
	"w":       {szShort: "hsi"},
	"who":     {szShort: "abHqr", bNoWords: true},
	"last":    {szShort: "naFx#"},
	"pgrep":   {szShort: "flauxcno"},
	"pidof":   {},
	"pstree":  {szShort: "paul"},
	"netstat": {szShort: "tulnparise46x", bNoWords: true},
	"ss":      {szShort: "tulnpaemio46xsHr", bNoWords: true},
	"which":   {},
	"whereis": {szShort: "bms"},
	"mount":   {bNoWords: true},
	"date": {fnArgs: func(slArgs []string) bool {
		return len(slArgs) == 0 || (len(slArgs) == 1 && (strings.HasPrefix(slArgs[0], "+") || slArgs[0] == "-u"))
	}},
	"hostname": queryExact("-f", "-i", "-I", "-s", "-d", "-a", "--fqdn", "--short", "--domain"),
	"getent":   querySub(querySpec{szShort: ""}, "passwd", "group", "hosts", "services", "protocols", "networks"),
	"ps": {fnArgs: func(slArgs []string) bool {
		bValue := false // 앞 낱말이 값을 받는 옵션이었다(-p 123, -o pid,cmd)
		for _, szArg := range slArgs {
			switch {
			case strings.HasPrefix(szArg, "--") || szArg == "-":
				return false
			case strings.HasPrefix(szArg, "-"):
				if strings.Trim(szArg[1:], "efFlLaAujHTwxpCUo") != "" {
					return false
				}
				bValue = strings.ContainsAny(szArg[len(szArg)-1:], "pCUuo")
			case bValue:
				if !g_pReQueryPlain.MatchString(szArg) {
					return false
				}
				bValue = false
			case !hasWord(g_slQueryPsBsd, szArg):
				return false
			}
		}
		return true
	}},
	"lsof": {fnArgs: func(slArgs []string) bool {
		pReOpt := regexp.MustCompile(`^-[ipunPacdt][A-Za-z0-9:.,@_-]*$`)
		for _, szArg := range slArgs {
			if strings.HasPrefix(szArg, "-") && !pReOpt.MatchString(szArg) {
				return false
			}
		}
		return true
	}},
	"ifconfig": {fnArgs: func(slArgs []string) bool {
		return len(slArgs) == 0 || (len(slArgs) == 1 && (slArgs[0] == "-a" || (!strings.HasPrefix(slArgs[0], "-") && g_pReQueryPlain.MatchString(slArgs[0]))))
	}},
	// ip: [보기 옵션] 대상 [show|list [낱말…]] 꼴만. iproute2 는 동사를 줄여 써도 받으므로(`ip r d`) 동사는 show·list 를 온전히 쓴 것만 받는다.
	"ip": {fnArgs: func(slArgs []string) bool {
		iAt := 0
		for iAt < len(slArgs) && hasWord([]string{"-4", "-6", "-s", "-br", "-brief", "-o", "-c", "-d", "-details", "-stats", "-color"}, slArgs[iAt]) {
			iAt++
		}
		if iAt >= len(slArgs) || !hasWord([]string{"addr", "address", "a", "link", "l", "route", "r", "neigh", "n", "rule"}, slArgs[iAt]) {
			return false
		}
		if iAt++; iAt >= len(slArgs) {
			return true
		}
		if slArgs[iAt] != "show" && slArgs[iAt] != "list" {
			return false
		}
		for _, szArg := range slArgs[iAt+1:] {
			if strings.HasPrefix(szArg, "-") || !g_pReQueryPlain.MatchString(szArg) {
				return false
			}
		}
		return true
	}},
	"timedatectl": queryExact("status"),
	"hostnamectl": queryExact("status"),
	"dmesg":       {szShort: "Tkxlfd", slLong: []string{"--ctime", "--level", "--facility", "--kernel", "--nopager"}, bNoWords: false},
	// systemctl·journalctl 은 터미널에서 pager(less)를 띄워 세션을 붙잡는다 — --no-pager 가 있을 때만 받는다.
	"journalctl": {szShort: "unfrekxbpqoSUtga#", slNeed: []string{"--no-pager"}, slLong: []string{"--no-pager", "--unit", "--since", "--until", "--lines",
		"--follow", "--reverse", "--priority", "--boot", "--grep", "--output", "--kernel", "--utc", "--catalog", "--all", "--quiet", "--identifier",
		"--disk-usage", "--list-boots", "--user-unit"}},
	"systemctl": querySub(querySpec{szShort: "lanpt#", slNeed: []string{"--no-pager"}, slLong: []string{"--no-pager", "--full", "--all", "--failed", "--type",
		"--state", "--lines", "--plain", "--no-legend", "--property", "--value"}},
		"status", "is-active", "is-enabled", "is-failed", "list-units", "list-unit-files", "list-timers", "list-sockets", "list-dependencies", "show", "cat"),
	"dpkg": querySub(querySpec{}, "-l", "-L", "-s", "-S", "--list", "--listfiles", "--status", "--search"),
	"docker": querySub(querySpec{szShort: "aqfntls#", slLong: []string{"--all", "--quiet", "--no-trunc", "--tail", "--since", "--until", "--follow",
		"--timestamps", "--filter", "--latest", "--last", "--size"}}, "ps", "images", "logs", "version", "top", "port"),
	// kubectl: -f 는 받지 않는다(get 에서는 파일·URL 을 읽는다 — 로그를 따라가려면 --follow). 접속 대상을 바꾸는 옵션도 받지 않는다.
	"kubectl": querySub(querySpec{szShort: "noAlcp", slLong: []string{"--namespace", "--output", "--all-namespaces", "--selector", "--tail", "--since",
		"--container", "--follow", "--previous", "--show-labels", "--no-headers", "--sort-by", "--field-selector", "--timestamps", "--all-containers"}},
		"get", "describe", "logs", "top", "version", "api-resources"),
}

// g_pReQueryWord 는 프로그램 이름으로 받는 글자다.
var g_pReQueryWord = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// queryCommand 는 명령 한 줄이 조회 명령인지다. `|` 로 이은 명령은 토막마다 조회여야 한다.
func queryCommand(szCommand string) bool {
	if strings.TrimSpace(szCommand) == "" || g_pReQuerySensitive.MatchString(szCommand) {
		return false
	}
	var slArgs []string // 지금 토막의 낱말들(따옴표를 걷어 낸 꼴)
	var sbWord strings.Builder
	bInWord, bWordQuoted := false, false
	bFirstQuoted := false // 토막의 첫 낱말에 따옴표가 있었다(프로그램 이름은 따옴표 없이 써야 한다)
	chQuote := rune(0)
	fnEndWord := func() {
		if !bInWord {
			return
		}
		if len(slArgs) == 0 {
			bFirstQuoted = bWordQuoted
		}
		slArgs = append(slArgs, sbWord.String())
		sbWord.Reset()
		bInWord, bWordQuoted = false, false
	}
	fnEndSegment := func() bool {
		fnEndWord()
		if len(slArgs) == 0 || bFirstQuoted || !g_pReQueryWord.MatchString(slArgs[0]) {
			return false
		}
		for _, szArg := range slArgs[1:] {
			// 따옴표로 쪼개 쓴 낱말(`.s''sh`)도 셸이 보는 꼴로 견준다.
			if szArg == "-" || szArg == "--" || g_pReQuerySensitive.MatchString(szArg) {
				return false
			}
		}
		spec, bKnown := g_mQuery[slArgs[0]]
		if !bKnown || !spec.ok(slArgs[1:]) {
			return false
		}
		slArgs, bFirstQuoted = nil, false
		return true
	}
	slRunes := []rune(szCommand)
	for iIdx := 0; iIdx < len(slRunes); iIdx++ {
		r := slRunes[iIdx]
		if strings.ContainsRune("$`\\!", r) || isControlRune(r) {
			return false
		}
		if chQuote != 0 {
			if r == chQuote {
				chQuote = 0
			} else {
				sbWord.WriteRune(r)
			}
			continue
		}
		switch {
		case r == '\'' || r == '"':
			chQuote = r
			bInWord, bWordQuoted = true, true
		case r == ' ':
			fnEndWord()
		case r == '|' || r == ';':
			if r == '|' && iIdx+1 < len(slRunes) && slRunes[iIdx+1] == '|' { // `||`
				iIdx++
			}
			if !fnEndSegment() {
				return false
			}
		case r == '&':
			// `&&` 만 받는다. `&` 하나는 명령을 뒤에서 돌린다.
			if iIdx+1 >= len(slRunes) || slRunes[iIdx+1] != '&' {
				return false
			}
			iIdx++
			if !fnEndSegment() {
				return false
			}
		case strings.ContainsRune("<>(){}[]#^*?", r): // 방향 바꾸기·잇기·치환·글롭(글롭은 비밀 이름 검사를 비껴간다)
			return false
		default:
			bInWord = true
			sbWord.WriteRune(r)
		}
	}
	if chQuote != 0 { // 닫지 않은 따옴표
		return false
	}
	return fnEndSegment()
}

// sensitivePath 는 경로에 비밀값이 든 이름이 있는지다(sftp_read 가 조회 수준에서 묻지 않아도 되는지 볼 때).
func sensitivePath(szPath string) bool {
	return g_pReQuerySensitive.MatchString(szPath)
}

// quotesBalanced 는 따옴표가 모두 닫혔는지다(역슬래시는 따지지 않는다 — 있으면 부르는 쪽이 따로 본다).
func quotesBalanced(szCommand string) bool {
	chQuote := rune(0)
	for _, r := range szCommand {
		switch {
		case chQuote != 0:
			if r == chQuote {
				chQuote = 0
			}
		case r == '\'' || r == '"':
			chQuote = r
		}
	}
	return chQuote == 0
}

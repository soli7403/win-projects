package sftpfs

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"dariterm/internal/textenc"
)

// 글 파일 읽기·쓰기 (내장 편집기·text 비교, spec/behavior/editor.md §2·§3, spec/behavior/compare.md §3).

// G_ciTextMax 는 글로 여는 파일 크기 한도(바이트)다. 넘으면 열지 않는다(앞부분만 잘라 열지 않는다).
const G_ciTextMax = 10 * 1024 * 1024

// G_ciTextSniff 는 이진 파일인지 볼 때 읽는 앞부분 크기다.
const G_ciTextSniff = 8 * 1024

// 줄 끝 이름.
const (
	G_cszEolLf   = "lf"
	G_cszEolCrlf = "crlf"
)

var (
	// ErrTextTooLarge 는 파일이 G_ciTextMax 를 넘는다는 뜻이다.
	ErrTextTooLarge = errors.New("text file too large")
	// ErrTextBinary 는 글 파일이 아니라는 뜻이다(NUL 바이트).
	ErrTextBinary = errors.New("not a text file")
	// ErrTextIsDir 는 폴더라는 뜻이다.
	ErrTextIsDir = errors.New("is a directory")
	// ErrTextChanged 는 연 뒤에 파일이 바뀌었다는 뜻이다(수정 시각·크기가 다름, 또는 사라짐).
	ErrTextChanged = errors.New("file changed since it was opened")
	// ErrTextExists 는 새로 만들려는 이름이 이미 있다는 뜻이다.
	ErrTextExists = errors.New("file already exists")
	// ErrTextNotRegular 는 일반 파일이 아니라는 뜻이다 (장치·파이프·소켓 — 읽기가 끝나지 않거나 막힌다).
	ErrTextNotRegular = errors.New("not a regular file")
	// ErrTextBadPath 는 저장할 경로가 전체 경로(절대 경로)가 아니라는 뜻이다.
	ErrTextBadPath = errors.New("path is not absolute")
	// ErrTextBadArg 는 인코딩·줄 끝 값이 아는 것이 아니라는 뜻이다 (모르는 값을 UTF-8·LF 로 바꿔 쓰지 않는다).
	ErrTextBadArg = errors.New("unknown encoding or line ending")
)

// TextFile 은 글로 읽은 파일 하나다.
type TextFile struct {
	// M_szText 는 내용이다 (UTF-8, 줄 끝은 모두 \n 으로 맞춤).
	M_szText string `json:"text"`
	// M_szEncoding 은 읽은 인코딩이다 (textenc.G_cslFileEncodings 의 값).
	M_szEncoding string `json:"encoding"`
	// M_szEol 은 파일의 줄 끝이다 (lf·crlf).
	M_szEol string `json:"eol"`
	// M_bBad 는 그 인코딩으로 읽지 못한 바이트가 있어 깨진 글자가 들어갔다는 뜻이다.
	M_bBad bool `json:"bad"`
	// M_bMixedEol 은 줄 끝이 섞여 있다는 뜻이다 (\r\n 과 \n 이 함께 있거나 혼자 있는 \r 이 있다) — 저장하면 M_szEol 하나로 통일된다.
	M_bMixedEol bool `json:"mixedEol"`
	// M_szSum 은 읽은 바이트의 SHA-256 이다 — 저장할 때 수정 시각·크기가 같아도 내용이 바뀌었는지 본다.
	M_szSum string `json:"sum"`
	// M_i64Mtime 은 수정 시각(ms), M_i64Size 는 크기(바이트)다 — 저장할 때 그 사이 바뀌었는지 본다.
	M_i64Mtime int64 `json:"mtime"`
	M_i64Size  int64 `json:"size"`
	// M_bReadOnly 는 소유자 쓰기 권한이 없다는 뜻이다 (저장이 실패할 수 있음을 알리는 데만 쓴다).
	M_bReadOnly bool `json:"readOnly"`
}

// TextStamp 는 파일의 수정 시각(ms)과 크기, 내용의 SHA-256 이다.
// SFTP 의 수정 시각은 초 단위라 같은 초에 같은 크기로 바뀐 파일은 시각·크기로 가릴 수 없다 — M_szSum 이 있으면 내용으로 한 번 더 본다.
type TextStamp struct {
	M_i64Mtime int64  `json:"mtime"`
	M_i64Size  int64  `json:"size"`
	M_szSum    string `json:"sum,omitempty"`
}

// textSum 은 바이트의 SHA-256(16진 소문자)이다.
func textSum(bData []byte) string {
	bSum := sha256.Sum256(bData)
	return hex.EncodeToString(bSum[:])
}

// detectEol 은 줄 끝을 판정한다: \r\n 이 \n 만 있는 줄보다 적지 않으면 crlf (많은 쪽을 따른다 — 셸 스크립트에 \r\n 한 줄이
// 섞였다고 전체를 CRLF 로 바꾸면 서버에서 돌지 않는다). bMixed 는 두 가지가 섞였거나 혼자 있는 \r 이 있다는 뜻이다.
func detectEol(szText string) (string, bool) {
	iCrlf := strings.Count(szText, "\r\n")
	iLfOnly := strings.Count(szText, "\n") - iCrlf
	iCrOnly := strings.Count(szText, "\r") - iCrlf
	bMixed := (iCrlf > 0 && iLfOnly > 0) || iCrOnly > 0
	if iCrlf > 0 && iCrlf >= iLfOnly {
		return G_cszEolCrlf, bMixed
	}
	return G_cszEolLf, bMixed
}

// normalizeEol 은 줄 끝을 \n 으로 맞춘다 (\r\n, 혼자 있는 \r 모두).
func normalizeEol(szText string) string {
	if !strings.Contains(szText, "\r") {
		return szText
	}
	return strings.ReplaceAll(strings.ReplaceAll(szText, "\r\n", "\n"), "\r", "\n")
}

// TextProbe 는 파일을 글로 열 수 있는지 미리 본 결과다.
type TextProbe struct {
	M_i64Size   int64 `json:"size"`
	M_bIsDir    bool  `json:"isDir"`
	M_bBinary   bool  `json:"binary"`   // 앞부분에 NUL 바이트가 있다
	M_bTooLarge bool  `json:"tooLarge"` // G_ciTextMax 를 넘는다
}

// ProbeText 는 파일 크기와 앞부분으로 글 파일인지 본다 (내용 전체를 읽지 않는다).
func (pFs *Fs) ProbeText(szPath string) (TextProbe, error) {
	info, errStat := pFs.be.Stat(szPath)
	if errStat != nil {
		return TextProbe{}, errStat
	}
	if info.IsDir() {
		return TextProbe{M_bIsDir: true}, nil
	}
	if !info.Mode().IsRegular() {
		return TextProbe{}, ErrTextNotRegular
	}
	probe := TextProbe{M_i64Size: info.Size(), M_bTooLarge: info.Size() > G_ciTextMax}
	bHead, errHead := readRange(pFs.be, szPath, 0, G_ciTextSniff)
	if errHead != nil {
		return TextProbe{}, errHead
	}
	probe.M_bBinary = textenc.LooksBinary(bHead)
	return probe, nil
}

// ReadText 는 파일을 글로 읽는다. szEncoding 이 비면 판정한다(BOM → UTF-8 → slCandidates 순, textenc.Detect).
// 폴더면 ErrTextIsDir, 한도를 넘으면 ErrTextTooLarge, NUL 바이트가 있으면(UTF-16 제외) ErrTextBinary.
func (pFs *Fs) ReadText(szPath string, szEncoding string, slCandidates []string) (*TextFile, error) {
	info, errStat := pFs.be.Stat(szPath)
	if errStat != nil {
		return nil, errStat
	}
	if info.IsDir() {
		return nil, ErrTextIsDir
	}
	if !info.Mode().IsRegular() {
		return nil, ErrTextNotRegular
	}
	if info.Size() > G_ciTextMax {
		return nil, ErrTextTooLarge
	}
	bData, errRead := pFs.readAll(szPath, G_ciTextMax)
	if errRead != nil {
		return nil, errRead
	}
	if len(bData) > G_ciTextMax {
		return nil, ErrTextTooLarge // 읽는 사이 커졌다
	}
	bHead := bData
	if len(bHead) > G_ciTextSniff {
		bHead = bHead[:G_ciTextSniff]
	}
	bUtf16 := szEncoding == textenc.G_cszUtf16Le || szEncoding == textenc.G_cszUtf16Be
	if !bUtf16 && textenc.LooksBinary(bHead) {
		return nil, ErrTextBinary
	}
	if szEncoding == "euc-kr" {
		szEncoding = "cp949"
	}
	if !textenc.Known(szEncoding) {
		szEncoding = textenc.Detect(bData, slCandidates)
	}
	szText, bBad := textenc.Decode(bData, szEncoding)
	szEol, bMixed := detectEol(szText)
	return &TextFile{
		M_szText:     normalizeEol(szText),
		M_szEncoding: szEncoding,
		M_szEol:      szEol,
		M_bBad:       bBad,
		M_bMixedEol:  bMixed,
		M_szSum:      textSum(bData),
		M_i64Mtime:   info.ModTime().UnixMilli(),
		M_i64Size:    info.Size(),
		M_bReadOnly:  info.Mode().Perm()&0o200 == 0,
	}, nil
}

// EncodeText 는 편집기의 글(줄 끝 \n)을 파일에 쓸 바이트로 바꾼다. 쓸 수 없는 글자가 있으면 *textenc.UnsupportedError.
func EncodeText(szText string, szEncoding string, szEol string) ([]byte, error) {
	if szEncoding == "euc-kr" {
		szEncoding = "cp949"
	}
	if !textenc.Known(szEncoding) || (szEol != G_cszEolLf && szEol != G_cszEolCrlf) {
		return nil, ErrTextBadArg
	}
	szText = normalizeEol(szText)
	if szEol == G_cszEolCrlf {
		szText = strings.ReplaceAll(szText, "\n", "\r\n")
	}
	return textenc.Encode(szText, szEncoding)
}

// WriteText 는 글을 파일에 쓴다 (임시 이름에 쓰고 바꿔치기 — 쓰다 끊겨도 원본이 남는다, writeReplace).
//   - pExpect 가 있으면 쓰기 전에 파일이 그때와 같은지 본다. 다르거나 파일이 없으면 ErrTextChanged.
//     pExpect.M_szSum 이 있으면 내용으로 본다: 크기가 다르면 바뀐 것, 같으면 파일을 다시 읽어 SHA-256 을 견준다
//     (SFTP 의 수정 시각은 초 단위라 같은 초·같은 크기의 변경을 시각으로는 못 잡는다. 시각만 바뀌고 내용이 같으면 바뀌지 않은 것이다).
//     M_szSum 이 없으면 수정 시각·크기로 본다.
//   - bNewOnly 면 그 이름이 이미 있을 때 ErrTextExists (다른 이름으로 저장에서 덮어쓸지 묻기 전).
//
// 쓴 뒤의 수정 시각·크기를 돌려준다.
func (pFs *Fs) WriteText(szPath string, szText string, szEncoding string, szEol string, pExpect *TextStamp, bNewOnly bool) (TextStamp, error) {
	bData, errEncode := EncodeText(szText, szEncoding, szEol)
	if errEncode != nil {
		return TextStamp{}, errEncode
	}
	if bNewOnly {
		// 링크를 따라가지 않고 본다 — 끊어진 링크(가리키는 곳이 없음)도 "이미 있음"이다.
		// Stat 만 보면 없다고 여겨 묻지 않고, 바로 쓰기(writeDirect)가 링크를 따라가 엉뚱한 곳에 파일을 만든다 (red team 재확인 2026-12-09).
		if _, errL := pFs.be.Lstat(szPath); errL == nil {
			return TextStamp{}, ErrTextExists
		}
	}
	info, errStat := pFs.be.Stat(szPath)
	switch {
	case errStat == nil && info.IsDir():
		return TextStamp{}, ErrTextIsDir
	case errStat == nil && bNewOnly:
		return TextStamp{}, ErrTextExists
	case errStat != nil && !errors.Is(errStat, os.ErrNotExist):
		return TextStamp{}, errStat // 연결 끊김·권한 등은 "다른 곳에서 바뀜"이 아니라 오류다 (ipc.md edit.save)
	case pExpect != nil && errStat != nil:
		return TextStamp{}, ErrTextChanged
	case pExpect != nil && info.Size() != pExpect.M_i64Size:
		return TextStamp{}, ErrTextChanged
	case pExpect != nil && pExpect.M_szSum == "" && info.ModTime().UnixMilli() != pExpect.M_i64Mtime:
		return TextStamp{}, ErrTextChanged
	}
	if errStat == nil && !info.Mode().IsRegular() {
		return TextStamp{}, ErrTextNotRegular // 장치·파이프에 쓰지 않는다 (Windows 의 nul 등)
	}
	if errStat != nil {
		// 따라가면 없지만 이름은 있다 = 끊어진 링크. 덮어쓰기를 골라도 쓰지 않는다 — 쓰면 링크를 따라가
		// 가리키는 곳(남이 정해 둔 경로일 수 있다)에 새 파일이 생긴다 (red team 3차 2026-12-09).
		if _, errL := pFs.be.Lstat(szPath); errL == nil {
			return TextStamp{}, ErrTextNotRegular
		}
	}
	if pExpect != nil && pExpect.M_szSum != "" {
		// 크기는 위에서 같다고 확인했다 — 그 크기만큼 읽는다. 한도(10MB)로 자르면 한도를 넘게 저장한 파일이
		// 그 뒤 저장마다 거짓 "다른 곳에서 바뀜"이 된다 (red team 재확인 2026-12-09).
		bNow, errNow := pFs.readAll(szPath, max(G_ciTextMax, pExpect.M_i64Size))
		if errNow != nil {
			return TextStamp{}, errNow
		}
		if textSum(bNow) != pExpect.M_szSum {
			return TextStamp{}, ErrTextChanged
		}
	}
	errWrite := writeReplace(pFs.be, szPath, func(w io.Writer) error {
		_, errW := w.Write(bData)
		return errW
	})
	if errWrite != nil {
		return TextStamp{}, errWrite
	}
	// 쓰기는 끝났다. 새 시각을 못 읽어도 저장 실패로 알리지 않는다 (다음 저장 때는 크기와 내용으로 확인한다).
	stamp := TextStamp{M_i64Size: int64(len(bData)), M_szSum: textSum(bData)}
	if infoNew, errNew := pFs.be.Stat(szPath); errNew == nil {
		stamp.M_i64Mtime, stamp.M_i64Size = infoNew.ModTime().UnixMilli(), infoNew.Size()
	}
	return stamp, nil
}

// SavePath 는 저장할 경로를 정리한다: `~`·`~/…` 는 홈 폴더로 풀고, 전체 경로가 아니면 ErrTextBadPath.
// 다른 이름으로 저장에서 사용자가 적은 경로를 그대로 서버에 넘기면 `~` 라는 이름의 폴더를 찾거나,
// 상대 경로를 서버가 정한 폴더(대개 홈) 기준으로 풀어 엉뚱한 곳에 쓴다.
func (pFs *Fs) SavePath(szPath string) (string, error) {
	if bHome, szRest := isHomeRef(szPath); bHome {
		szHome, errHome := pFs.Home()
		if errHome != nil {
			return "", errHome
		}
		if szRest == "" {
			return "", ErrTextIsDir
		}
		return pFs.be.Join(szHome, szRest), nil
	}
	bAbs := strings.HasPrefix(szPath, "/")
	if pFs.be.IsLocal() {
		bAbs = filepath.IsAbs(szPath)
	}
	if !bAbs {
		return "", ErrTextBadPath
	}
	return szPath, nil
}

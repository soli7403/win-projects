// Package textenc 는 글 인코딩 이름 ↔ 변환기 표와, 파일 내용의 인코딩 판정·해석·쓰기를 맡는다.
// 터미널(session)과 내장 편집기·파일 비교(sftpfs)가 함께 쓴다 (spec/protocols.md §1.1, spec/behavior/editor.md §3).
package textenc

import (
	"bytes"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"
)

// 파일 인코딩 이름 (터미널 인코딩 이름에 BOM·UTF-16 을 더한 것).
const (
	G_cszUtf8    = "utf-8"
	G_cszUtf8Bom = "utf-8-bom"
	G_cszUtf16Le = "utf-16le"
	G_cszUtf16Be = "utf-16be"
)

// G_cslFileEncodings 는 편집기·비교에서 고를 수 있는 인코딩이다 (화면에 이 순서로 보인다).
var G_cslFileEncodings = []string{
	G_cszUtf8, G_cszUtf8Bom, G_cszUtf16Le, G_cszUtf16Be, "cp949", "shift_jis", "euc-jp", "gbk", "big5", "latin1",
}

var (
	g_bBomUtf8    = []byte{0xEF, 0xBB, 0xBF}
	g_bBomUtf16Le = []byte{0xFF, 0xFE}
	g_bBomUtf16Be = []byte{0xFE, 0xFF}
)

// ByName 은 옛 인코딩 이름을 변환기로 바꾼다. utf-8 계열과 알 수 없는 값은 nil(UTF-8)이다.
// cp949 와 euc-kr 은 같은 변환기를 쓴다: x/text 의 EUCKR 은 Code Page 949(UHC) 전체 표라 확장 한글("똠" 등)도 된다.
func ByName(szName string) encoding.Encoding {
	switch szName {
	case "cp949", "euc-kr":
		return korean.EUCKR
	case "shift_jis":
		return japanese.ShiftJIS
	case "euc-jp":
		return japanese.EUCJP
	case "gbk":
		// GBK 는 GB2312 를 포함한다. GB2312 로 보내는 장비도 이 값으로 읽힌다 (D118).
		return simplifiedchinese.GBK
	case "big5":
		return traditionalchinese.Big5
	case "latin1":
		return charmap.ISO8859_1
	default:
		return nil
	}
}

// Known 은 파일 인코딩으로 받는 이름인지다 (euc-kr 은 cp949 의 다른 이름으로 받는다).
func Known(szName string) bool {
	if szName == "euc-kr" {
		return true
	}
	for _, szKnown := range G_cslFileEncodings {
		if szKnown == szName {
			return true
		}
	}
	return false
}

// HasUtf16Bom 은 내용이 UTF-16 BOM 으로 시작하는지다 (NUL 바이트가 있어도 글 파일이다).
func HasUtf16Bom(bData []byte) bool {
	return bytes.HasPrefix(bData, g_bBomUtf16Le) || bytes.HasPrefix(bData, g_bBomUtf16Be)
}

// LooksBinary 는 글 파일로 볼 수 없는 내용인지다: UTF-16 BOM 이 없는데 NUL 바이트가 있다.
// 호출자는 파일의 앞부분(8KB 쯤)만 넘겨도 된다.
func LooksBinary(bHead []byte) bool {
	return !HasUtf16Bom(bHead) && bytes.IndexByte(bHead, 0) >= 0
}

// Detect 는 내용의 인코딩을 판정한다: BOM → 올바른 UTF-8 → 후보(slCandidates) 가운데 깨진 글자 없이 읽히는 첫 번째 → latin1.
// 후보의 utf-8 계열·모르는 이름은 건너뛴다.
func Detect(bData []byte, slCandidates []string) string {
	switch {
	case bytes.HasPrefix(bData, g_bBomUtf8):
		return G_cszUtf8Bom
	case bytes.HasPrefix(bData, g_bBomUtf16Le):
		return G_cszUtf16Le
	case bytes.HasPrefix(bData, g_bBomUtf16Be):
		return G_cszUtf16Be
	case utf8.Valid(bData):
		return G_cszUtf8
	}
	for _, szName := range slCandidates {
		if szName == "euc-kr" {
			szName = "cp949"
		}
		if szName == "latin1" || ByName(szName) == nil {
			continue
		}
		if _, bBad := Decode(bData, szName); !bBad {
			return szName
		}
	}
	return "latin1"
}

// Decode 는 내용을 szName 인코딩으로 읽어 UTF-8 문자열로 돌려준다 (BOM 은 뺀다).
// bBad 는 그 인코딩으로 읽을 수 없는 바이트가 있어 깨진 글자(U+FFFD)가 들어갔다는 뜻이다.
func Decode(bData []byte, szName string) (szText string, bBad bool) {
	switch szName {
	case G_cszUtf16Le, G_cszUtf16Be:
		endian := unicode.LittleEndian
		if szName == G_cszUtf16Be {
			endian = unicode.BigEndian
		}
		bOut, errDecode := unicode.UTF16(endian, unicode.IgnoreBOM).NewDecoder().Bytes(bData)
		szOut := strings.TrimPrefix(string(bOut), string(g_bBomUtf8))
		return szOut, errDecode != nil || len(bData)%2 != 0 || strings.ContainsRune(szOut, utf8.RuneError)
	}
	encText := ByName(szName)
	if encText == nil {
		bData = bytes.TrimPrefix(bData, g_bBomUtf8)
		if utf8.Valid(bData) {
			return string(bData), false
		}
		return strings.ToValidUTF8(string(bData), "�"), true
	}
	bOut, errDecode := encText.NewDecoder().Bytes(bData)
	if errDecode != nil {
		return strings.ToValidUTF8(string(bData), "�"), true
	}
	szOut := string(bOut)
	// 원본에 U+FFFD 가 글자로 들어 있을 수는 없다(옛 인코딩에는 그 글자가 없다) — 있으면 못 읽은 바이트다.
	return szOut, strings.ContainsRune(szOut, utf8.RuneError)
}

// UnsupportedError 는 그 인코딩으로 쓸 수 없는 글자가 있다는 오류다.
type UnsupportedError struct {
	M_iLine  int    // 1부터 세는 줄 번호
	M_szChar string // 쓸 수 없는 첫 글자
}

func (pErr *UnsupportedError) Error() string {
	return "character not supported by encoding: " + pErr.M_szChar
}

// Encode 는 UTF-8 문자열을 szName 인코딩의 바이트로 바꾼다 (utf-8-bom·UTF-16 은 BOM 을 붙인다).
// 쓸 수 없는 글자가 있으면 바꾸지 않고 *UnsupportedError 를 돌려준다 — 조용히 다른 글자로 바꾸지 않는다.
func Encode(szText string, szName string) ([]byte, error) {
	switch szName {
	case G_cszUtf8Bom:
		return append(append([]byte{}, g_bBomUtf8...), szText...), nil
	case G_cszUtf16Le, G_cszUtf16Be:
		endian, bBom := unicode.LittleEndian, g_bBomUtf16Le
		if szName == G_cszUtf16Be {
			endian, bBom = unicode.BigEndian, g_bBomUtf16Be
		}
		bOut, errEncode := unicode.UTF16(endian, unicode.IgnoreBOM).NewEncoder().Bytes([]byte(szText))
		if errEncode != nil {
			return nil, errEncode
		}
		return append(append([]byte{}, bBom...), bOut...), nil
	}
	encText := ByName(szName)
	if encText == nil {
		return []byte(szText), nil
	}
	bOut, errEncode := encText.NewEncoder().Bytes([]byte(szText))
	if errEncode == nil {
		return bOut, nil
	}
	return nil, firstUnsupported(szText, encText)
}

// firstUnsupported 는 쓸 수 없는 첫 글자와 그 줄을 찾는다.
func firstUnsupported(szText string, encText encoding.Encoding) error {
	encoder := encText.NewEncoder()
	iLine := 1
	for _, ch := range szText {
		if ch == '\n' {
			iLine++
			continue
		}
		if ch < utf8.RuneSelf {
			continue
		}
		encoder.Reset()
		if _, errOne := encoder.Bytes([]byte(string(ch))); errOne != nil {
			return &UnsupportedError{M_iLine: iLine, M_szChar: string(ch)}
		}
	}
	return &UnsupportedError{M_iLine: 0, M_szChar: ""}
}

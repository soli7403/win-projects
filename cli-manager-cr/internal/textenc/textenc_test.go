package textenc

import (
	"bytes"
	"errors"
	"testing"
)

func TestDetect(t *testing.T) {
	bCp949, _ := Encode("한글 설정 파일", "cp949")
	bSjis, _ := Encode("日本語の設定", "shift_jis")
	bU16, _ := Encode("abc 한글", G_cszUtf16Le)
	slCases := []struct {
		szName       string
		bData        []byte
		slCandidates []string
		szWant       string
	}{
		{"빈 파일", nil, nil, G_cszUtf8},
		{"ascii", []byte("hello\n"), nil, G_cszUtf8},
		{"utf-8 한글", []byte("한글"), []string{"cp949"}, G_cszUtf8},
		{"utf-8 bom", append([]byte{0xEF, 0xBB, 0xBF}, "x"...), nil, G_cszUtf8Bom},
		{"utf-16le bom", bU16, nil, G_cszUtf16Le},
		{"utf-16be bom", []byte{0xFE, 0xFF, 0, 'a'}, nil, G_cszUtf16Be},
		{"cp949 후보 있음", bCp949, []string{"utf-8", "cp949"}, "cp949"},
		{"euc-kr 은 cp949 로", bCp949, []string{"euc-kr"}, "cp949"},
		{"shift_jis", bSjis, []string{"shift_jis", "cp949"}, "shift_jis"},
		{"후보 없음", bCp949, nil, "latin1"},
		{"모르는 후보", bCp949, []string{"no-such"}, "latin1"},
	}
	for _, c := range slCases {
		if szGot := Detect(c.bData, c.slCandidates); szGot != c.szWant {
			t.Errorf("%s: got %q want %q", c.szName, szGot, c.szWant)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	mapText := map[string]string{
		G_cszUtf8: "한글 abc\n日本", G_cszUtf8Bom: "bom 한글", G_cszUtf16Le: "가나다 abc 😀", G_cszUtf16Be: "가나다 abc 😀",
		"cp949": "똠방각하 abc", "shift_jis": "日本語", "euc-jp": "日本語", "gbk": "简体中文", "big5": "繁體中文", "latin1": "café",
	}
	for _, szName := range G_cslFileEncodings {
		szText := mapText[szName]
		if szText == "" {
			t.Fatalf("%s: 시험 글이 없다", szName)
		}
		bData, errEncode := Encode(szText, szName)
		if errEncode != nil {
			t.Fatalf("%s: encode: %v", szName, errEncode)
		}
		szBack, bBad := Decode(bData, szName)
		if bBad || szBack != szText {
			t.Errorf("%s: got %q bad=%v want %q", szName, szBack, bBad, szText)
		}
	}
}

func TestBom(t *testing.T) {
	bData, _ := Encode("x", G_cszUtf8Bom)
	if !bytes.Equal(bData, []byte{0xEF, 0xBB, 0xBF, 'x'}) {
		t.Errorf("utf-8-bom: %v", bData)
	}
	bData, _ = Encode("x", G_cszUtf16Le)
	if !bytes.Equal(bData, []byte{0xFF, 0xFE, 'x', 0}) {
		t.Errorf("utf-16le: %v", bData)
	}
	// BOM 이 있는 UTF-8 을 그냥 utf-8 로 읽어도 BOM 글자는 남지 않는다
	if szText, _ := Decode([]byte{0xEF, 0xBB, 0xBF, 'x'}, G_cszUtf8); szText != "x" {
		t.Errorf("bom strip: %q", szText)
	}
}

func TestDecodeBad(t *testing.T) {
	bCp949, _ := Encode("한글", "cp949")
	if _, bBad := Decode(bCp949, G_cszUtf8); !bBad {
		t.Error("cp949 바이트를 utf-8 로 읽으면 깨져야 한다")
	}
	if _, bBad := Decode([]byte{0x81}, "cp949"); !bBad {
		t.Error("잘린 cp949 글자는 깨진 것으로")
	}
	if _, bBad := Decode([]byte{0xFF, 0xFE, 'a'}, G_cszUtf16Le); !bBad {
		t.Error("홀수 길이 UTF-16 은 깨진 것으로")
	}
}

func TestEncodeUnsupported(t *testing.T) {
	_, errEncode := Encode("첫 줄\n둘째 줄 😀 끝", "cp949")
	var pErr *UnsupportedError
	if !errors.As(errEncode, &pErr) {
		t.Fatalf("got %v", errEncode)
	}
	if pErr.M_iLine != 2 || pErr.M_szChar != "😀" {
		t.Errorf("line %d char %q", pErr.M_iLine, pErr.M_szChar)
	}
	if _, errOk := Encode("한글", "latin1"); errOk == nil {
		t.Error("latin1 에 한글은 쓸 수 없다")
	}
}

func TestLooksBinary(t *testing.T) {
	if !LooksBinary([]byte{'a', 0, 'b'}) {
		t.Error("NUL 이 있으면 이진")
	}
	if LooksBinary([]byte{0xFF, 0xFE, 'a', 0}) {
		t.Error("UTF-16 BOM 이면 글")
	}
	if LooksBinary([]byte("plain")) {
		t.Error("글")
	}
}

func TestKnown(t *testing.T) {
	for _, szName := range append([]string{"euc-kr"}, G_cslFileEncodings...) {
		if !Known(szName) {
			t.Errorf("%s", szName)
		}
	}
	if Known("") || Known("no-such") {
		t.Error("모르는 이름")
	}
}

//go:build darwin

package clipboard

import "testing"

// TestDarwinTextRoundTrip 은 쓰고 읽은 글자가 같은지 본다(한글·줄바꿈 포함). 시험 전 클립보드 글자는 되돌린다.
func TestDarwinTextRoundTrip(t *testing.T) {
	szSaved, _ := ReadText()
	defer func() {
		if szSaved != "" {
			_ = WriteText(szSaved)
		}
	}()
	const cszText = "DariTerm 맥 클립보드 시험\n둘째 줄 ✓"
	if errWrite := WriteText(cszText); errWrite != nil {
		t.Fatalf("WriteText: %v", errWrite)
	}
	szGot, errRead := ReadText()
	if errRead != nil {
		t.Fatalf("ReadText: %v", errRead)
	}
	if szGot != cszText {
		t.Fatalf("읽은 글자가 다릅니다: %q", szGot)
	}
	if info := GetInfo(); info.M_szType != "text" || info.M_szText != cszText {
		t.Fatalf("GetInfo = %+v", info)
	}
	if HasImage() {
		t.Fatal("글자만 쓴 뒤에 이미지가 있다고 합니다")
	}
	if _, errImage := ImagePNG(); errImage != ErrNoImage {
		t.Fatalf("ImagePNG 오류 = %v, ErrNoImage 여야 합니다", errImage)
	}
	if slFiles, _ := Files(); len(slFiles) != 0 {
		t.Fatalf("Files = %v, 비어야 합니다", slFiles)
	}
}

//go:build darwin

package dialog

import "testing"

// TestParseFilter 는 "설명|패턴" 필터를 짝짓고, 모든 파일이 끼면 거르지 않는지 본다.
func TestParseFilter(t *testing.T) {
	slGot := parseFilter("Xshell 세션 (*.xsh)|*.xsh|내보내기 (*.xts)|*.xts")
	if len(slGot) != 2 || slGot[0].Pattern != "*.xsh" || slGot[1].DisplayName != "내보내기 (*.xts)" {
		t.Fatalf("parseFilter = %+v", slGot)
	}
	if slAll := parseFilter("모든 파일 (*.*)|*.*"); slAll != nil {
		t.Fatalf("모든 파일은 nil 이어야 합니다: %+v", slAll)
	}
	if slEmpty := parseFilter(""); slEmpty != nil {
		t.Fatalf("빈 필터는 nil 이어야 합니다: %+v", slEmpty)
	}
}

// TestNoAppError 는 앱이 없을 때 대화상자 함수가 멈추지 않고 오류를 돌려주는지 본다.
func TestNoAppError(t *testing.T) {
	if _, errOpen := OpenFiles("x"); errOpen == nil {
		t.Fatal("앱 없이 OpenFiles 가 오류를 내지 않았습니다")
	}
	if _, errDir := ChooseDir("x", "", true); errDir == nil {
		t.Fatal("앱 없이 ChooseDir 가 오류를 내지 않았습니다")
	}
}

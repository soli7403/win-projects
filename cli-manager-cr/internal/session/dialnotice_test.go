package session

import (
	"strings"
	"testing"
)

// 접속 중 안내는 줄바꿈으로 끝나게 감싸고, 이미 꾸민 여러 줄 글은 그대로 둔다 (D173).
// 전에는 꾸미지 않은 글이 줄바꿈 없이 나가, 뒤따르는 서버 출력이 같은 줄을 덮어써 긴 안내가 잘렸다.
func TestDialNotice(t *testing.T) {
	szGot := DialNotice("이 서버는 SSH 키 계정을 씁니다")
	if !strings.HasPrefix(szGot, G_cszColorInfo+"● ") || !strings.HasSuffix(szGot, "\r\n") || !strings.Contains(szGot, "이 서버는 SSH 키 계정을 씁니다") {
		t.Fatalf("감싼 안내 = %q", szGot)
	}
	szBlock := MsgForwards([]ForwardInfo{{M_szType: "L", M_szBind: "127.0.0.1:8080", M_szDest: "db:5432"}})
	if szSame := DialNotice(szBlock); szSame != szBlock {
		t.Fatalf("꾸민 글은 그대로여야 한다: %q", szSame)
	}
	if DialNotice("") != "" {
		t.Fatal("빈 글은 빈 글")
	}
}

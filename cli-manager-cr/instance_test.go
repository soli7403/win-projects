package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// 같은 데이터 폴더는 표기가 달라도 같은 잠금 id, 다른 폴더는 다른 id (D174).
func TestInstanceLockId(t *testing.T) {
	szDir := filepath.Join("C:", "Users", "kai", "AppData", "Roaming", "DariTerm", "data")
	szId := instanceLockId(szDir)
	if !strings.HasPrefix(szId, "dariterm-") || len(szId) != len("dariterm-")+16 {
		t.Fatalf("id 모양 = %q", szId)
	}
	for _, szSame := range []string{strings.ToUpper(szDir), szDir + string(filepath.Separator), filepath.Join(szDir, "x", "..")} {
		if szGot := instanceLockId(szSame); szGot != szId {
			t.Errorf("%q → %q, %q 와 같아야 한다", szSame, szGot, szId)
		}
	}
	if instanceLockId(filepath.Join(szDir, "other")) == szId {
		t.Fatal("다른 폴더는 다른 id 여야 한다")
	}
}

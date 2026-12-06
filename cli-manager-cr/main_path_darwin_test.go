//go:build darwin

package main

import "testing"

func TestMergePathList(t *testing.T) {
	mDirs := map[string]bool{"/opt/homebrew/bin": true, "/usr/local/bin": true, "/usr/bin": true}
	fnIsDir := func(szPath string) bool { return mDirs[szPath] }
	slCases := []struct {
		szName  string
		szPath  string
		slExtra []string
		szWant  string
	}{
		{"짧은 PATH 뒤에 있는 폴더만", "/usr/bin:/bin", []string{"/usr/local/bin", "/opt/homebrew/bin", "/nope"}, "/usr/bin:/bin:/usr/local/bin:/opt/homebrew/bin"},
		{"이미 있으면 다시 넣지 않는다", "/opt/homebrew/bin:/usr/bin", []string{"/opt/homebrew/bin/", "/usr/bin"}, "/opt/homebrew/bin:/usr/bin"},
		{"상대 경로는 넣지 않는다", "/usr/bin", []string{"bin", "./usr/local/bin"}, "/usr/bin"},
		{"빈 PATH", "", []string{"/usr/bin"}, "/usr/bin"},
		{"빈 칸은 버린다", "/usr/bin::", nil, "/usr/bin"},
	}
	for _, c := range slCases {
		if szGot := mergePathList(c.szPath, c.slExtra, fnIsDir); szGot != c.szWant {
			t.Errorf("%s: got %q, want %q", c.szName, szGot, c.szWant)
		}
	}
}

//go:build windows

package main

import (
	"fmt"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// 같은 id 의 앱이 없으면 넘겨주지 않고(첫 앱으로 뜸), 뮤텍스가 있으면(다른 앱이 떠 있거나 뜨는 중) 넘겨준다.
// 메시지 창이 없어도 기다린 뒤 넘겨준 것으로 본다 — 같은 폴더의 데이터를 두 번째로 열지 않는다 (D174).
func TestHandOffToRunning(t *testing.T) {
	szId := fmt.Sprintf("dariterm-test-%d-%d", os.Getpid(), time.Now().UnixNano())
	if handOffToRunning(szId) {
		t.Fatal("떠 있는 앱이 없으면 false")
	}
	hMutex, errCreate := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr("wails-app-"+szId+"-sim"))
	if errCreate != nil {
		t.Fatal(errCreate)
	}
	defer windows.CloseHandle(hMutex)
	durSaved := g_durHandOffWait
	g_durHandOffWait = 300 * time.Millisecond
	defer func() { g_durHandOffWait = durSaved }()
	tStart := time.Now()
	if !handOffToRunning(szId) {
		t.Fatal("같은 id 의 뮤텍스가 있으면 true")
	}
	if time.Since(tStart) > 3*time.Second {
		t.Fatalf("너무 오래 기다림: %v", time.Since(tStart))
	}
}

//go:build !darwin

package main

// extendMacPath 는 맥이 아니면 할 일이 없다(Windows 앱은 사용자 PATH 를 그대로 받는다, main_path_darwin.go).
func extendMacPath() {}

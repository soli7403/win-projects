//go:build !darwin

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// appMenu 는 맥 밖에서는 없다(Windows 는 창에 메뉴 막대를 두지 않는다).
func appMenu() *application.Menu { return nil }

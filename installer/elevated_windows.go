package main

import "syscall"

func elevated() bool {
	p := syscall.NewLazyDLL("shell32.dll").NewProc("IsUserAnAdmin")
	ret, _, _ := p.Call()
	return ret != 0
}

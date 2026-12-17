//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

// showErrorBox 在 Windows 上（无控制台窗口时）弹出原生错误提示框。
func showErrorBox(title, text string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString(title)
	_, _, _ = proc.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x10)
}

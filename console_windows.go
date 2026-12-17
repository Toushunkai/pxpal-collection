//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procSetConsoleOutputCP = kernel32.NewProc("SetConsoleOutputCP")
	procSetConsoleCP       = kernel32.NewProc("SetConsoleCP")
	procSetConsoleTitleW   = kernel32.NewProc("SetConsoleTitleW")
)

// initConsole 把控制台代码页切到 UTF-8（中文日志不乱码），并设置窗口标题。
// 控制台窗口由 Windows 自动创建（程序为 console 子系统），关闭窗口即退出程序。
func initConsole() {
	_, _, _ = procSetConsoleOutputCP.Call(65001)
	_, _, _ = procSetConsoleCP.Call(65001)
	title, _ := syscall.UTF16PtrFromString("PxPal 收藏 · 本地服务（关闭此窗口即退出程序）")
	_, _, _ = procSetConsoleTitleW.Call(uintptr(unsafe.Pointer(title)))
}

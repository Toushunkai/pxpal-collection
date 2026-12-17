//go:build !windows

package main

// showErrorBox 在非 Windows 系统上由 fatal() 打印到终端即可。
func showErrorBox(title, text string) {}

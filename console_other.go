//go:build !windows

package main

// initConsole 在非 Windows 系统上无需设置控制台。
func initConsole() {}

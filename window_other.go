//go:build !windows

package main

// showAppWindow 在非 Windows 系统上不使用内嵌窗口（沿用系统浏览器）。
func showAppWindow(pageURL, dataPath string) bool { return false }

//go:build windows

package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
)

var (
	user32DLL         = syscall.NewLazyDLL("user32.dll")
	procGetWindowRect = user32DLL.NewProc("GetWindowRect")
	procIsIconic      = user32DLL.NewProc("IsIconic")
	procIsZoomed      = user32DLL.NewProc("IsZoomed")
	procShowWindow    = user32DLL.NewProc("ShowWindow")
)

type winRect struct {
	Left, Top, Right, Bottom int32
}

// normalWindowSize 返回窗口处于普通（非最小化/非最大化）状态时的大小。
func normalWindowSize(hwnd uintptr) (int, int, bool) {
	if hwnd == 0 {
		return 0, 0, false
	}
	if r, _, _ := procIsIconic.Call(hwnd); r != 0 {
		return 0, 0, false
	}
	if r, _, _ := procIsZoomed.Call(hwnd); r != 0 {
		return 0, 0, false
	}
	var rect winRect
	if r, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect))); r == 0 {
		return 0, 0, false
	}
	w := int(rect.Right - rect.Left)
	h := int(rect.Bottom - rect.Top)
	if w < minWindowWidth || h < minWindowHeight || w > 10000 || h > 10000 {
		return 0, 0, false
	}
	return w, h, true
}

// showAppWindow 用一个内嵌 WebView2 的原生程序窗口打开本地页面；
// 窗口被用户关闭后返回 true。若系统缺少 WebView2 运行时或初始化失败则返回 false，
// 由调用方回退到系统浏览器打开。
func showAppWindow(pageURL, dataPath string) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			ok = false
		}
	}()
	// 先检查 WebView2 运行时是否已安装，避免缺少运行时时留下空白窗口
	if ver, err := webviewloader.GetInstalledVersion(); err != nil || strings.TrimSpace(ver) == "" {
		return false
	}
	runtime.LockOSThread()
	width, height := loadWindowSize(dataPath)
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  webviewDataDir(dataPath),
		WindowOptions: webview2.WindowOptions{
			Title:  "PxPal 收藏",
			Width:  uint(width),
			Height: uint(height),
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		return false
	}
	defer w.Destroy()

	hwnd := uintptr(w.Window())
	// WebView2 的首个页面就绪前，窗口默认会短暂显示一块白底。先将主窗口隐藏，
	// 等页面里的加载界面（#splash）完成首帧后，由 pxpalSplashReady 回调再显示；
	// 若绑定或页面加载异常，3 秒后兜底显示，绝不一直隐藏窗口。
	procShowWindow.Call(hwnd, 0) // SW_HIDE
	var revealOnce sync.Once
	reveal := func() {
		revealOnce.Do(func() {
			w.Dispatch(func() {
				procShowWindow.Call(hwnd, 1) // SW_SHOWNORMAL
			})
		})
	}
	_ = w.Bind("pxpalSplashReady", func() {
		reveal()
	})
	fallbackShow := time.AfterFunc(3*time.Second, reveal)

	// 轮询记录用户调整后的普通窗口大小；最小化/最大化时保持上一次普通大小。
	var mu sync.Mutex
	lastW, lastH := width, height
	stopPoll := make(chan struct{})
	pollDone := make(chan struct{})
	go func() {
		defer close(pollDone)
		ticker := time.NewTicker(150 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stopPoll:
				return
			case <-ticker.C:
				if ww, hh, ok := normalWindowSize(hwnd); ok {
					mu.Lock()
					lastW, lastH = ww, hh
					mu.Unlock()
				}
			}
		}
	}()

	w.Navigate(pageURL)
	w.Run()
	fallbackShow.Stop()
	close(stopPoll)
	<-pollDone
	mu.Lock()
	saveW, saveH := lastW, lastH
	mu.Unlock()
	_ = saveWindowSize(dataPath, saveW, saveH)
	return true
}

func webviewDataDir(dataPath string) string {
	// WebView2 的缓存应放在本地应用数据目录（LocalAppData），避免 Roaming 目录同步或
	// 网络重定向拖慢冷启动。旧版本使用过 Roaming 目录时，优先一次性整体迁移以保留设置和缓存。
	if cacheDir, err := os.UserCacheDir(); err == nil {
		dir := filepath.Join(cacheDir, "PxPalCollection", "webview2")
		if _, statErr := os.Stat(dir); errors.Is(statErr, os.ErrNotExist) {
			if cfgDir, cfgErr := os.UserConfigDir(); cfgErr == nil {
				oldDir := filepath.Join(cfgDir, "PxPalCollection", "webview2")
				if _, oldErr := os.Stat(oldDir); oldErr == nil {
					if os.MkdirAll(filepath.Dir(dir), 0o755) == nil && os.Rename(oldDir, dir) == nil {
						return dir
					}
					// 跨盘或文件被占用时继续使用旧目录，不丢失设置；下次启动再尝试迁移。
					if _, oldErr2 := os.Stat(oldDir); oldErr2 == nil {
						return oldDir
					}
				}
			}
		}
		if os.MkdirAll(dir, 0o755) == nil {
			return dir
		}
	}
	dir := filepath.Join(filepath.Dir(dataPath), "pxpal-webview2")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

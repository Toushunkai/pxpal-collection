package main

import (
	"os"
	"strings"
	"testing"
)

func TestSplashAssetsWired(t *testing.T) {
	index, err := os.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`id="splash"`, `href="/splash.css"`, "window.pxpalSplashReady", `src="/app-icon.png"`} {
		if !strings.Contains(string(index), want) {
			t.Fatalf("web/index.html missing splash wiring %q", want)
		}
	}

	css, err := os.ReadFile("web/splash.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{".splash {", `html[data-theme="dark"] .splash`, ".splash.is-leaving"} {
		if !strings.Contains(string(css), want) {
			t.Fatalf("web/splash.css missing %q", want)
		}
	}

	js, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"function hideSplash()", "SPLASH_MIN_MS", "hideSplash();"} {
		if !strings.Contains(string(js), want) {
			t.Fatalf("web/app.js missing splash wiring %q", want)
		}
	}

	win, err := os.ReadFile("window_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`Bind("pxpalSplashReady"`, "procShowWindow", "SW_HIDE", "3*time.Second"} {
		if !strings.Contains(string(win), want) {
			t.Fatalf("window_windows.go missing splash wiring %q", want)
		}
	}
}

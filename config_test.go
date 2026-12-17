package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "pxpal-data.json")
	if w, h := loadWindowSize(dataPath); w != defaultWindowWidth || h != defaultWindowHeight {
		t.Fatalf("default window got %dx%d", w, h)
	}
	if cfg := loadIGDBConfig(dataPath); cfg.ClientID != "" || cfg.ClientSecret != "" || cfg.Proxy != "" {
		t.Fatalf("default IGDB config not empty: %+v", cfg)
	}
	if err := saveWindowSize(dataPath, 1600, 1000); err != nil {
		t.Fatal(err)
	}
	if err := saveIGDBConfig(dataPath, igdbSettings{ClientID: " id ", ClientSecret: " secret ", Proxy: " socks5://127.0.0.1:1081 "}); err != nil {
		t.Fatal(err)
	}
	if err := savePxPalConfig(dataPath, pxpalSettings{BaseURL: " http://192.168.1.140:8080 "}); err != nil {
		t.Fatal(err)
	}
	if w, h := loadWindowSize(dataPath); w != 1600 || h != 1000 {
		t.Fatalf("window got %dx%d", w, h)
	}
	cfg := loadIGDBConfig(dataPath)
	if cfg.ClientID != "id" || cfg.ClientSecret != "secret" || cfg.Proxy != "socks5://127.0.0.1:1081" {
		t.Fatalf("igdb config got %+v", cfg)
	}
	if pcfg := loadPxPalConfig(dataPath); pcfg.BaseURL != "http://192.168.1.140:8080" {
		t.Fatalf("pxpal config got %+v", pcfg)
	}
	// 保存 IGDB 不能弄丢窗口大小，保存窗口不能弄丢 IGDB
	if err := saveWindowSize(dataPath, 1440, 900); err != nil {
		t.Fatal(err)
	}
	if cfg := loadIGDBConfig(dataPath); cfg.Proxy != "socks5://127.0.0.1:1081" {
		t.Fatalf("saveWindowSize lost IGDB config: %+v", cfg)
	}
	if err := saveIGDBConfig(dataPath, igdbSettings{ClientID: "id2", ClientSecret: "secret2", Proxy: "http://127.0.0.1:7890"}); err != nil {
		t.Fatal(err)
	}
	if err := savePxPalConfig(dataPath, pxpalSettings{BaseURL: "http://10.0.0.5:8080"}); err != nil {
		t.Fatal(err)
	}
	if cfg := loadIGDBConfig(dataPath); cfg.Proxy != "http://127.0.0.1:7890" {
		t.Fatalf("savePxPalConfig lost IGDB config: %+v", cfg)
	}
	if w, h := loadWindowSize(dataPath); w != 1440 || h != 900 {
		t.Fatalf("saveIGDBConfig lost window: %dx%d", w, h)
	}
}

func TestConfigCorruptAndLegacy(t *testing.T) {
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "pxpal-data.json")
	if err := os.WriteFile(legacyWindowStatePath(dataPath), []byte(`{"width":1700,"height":1100}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if w, h := loadWindowSize(dataPath); w != 1700 || h != 1100 {
		t.Fatalf("legacy migration got %dx%d", w, h)
	}
	if err := os.WriteFile(configFilePath(dataPath), []byte("{bad"), 0o600); err != nil {
		t.Fatal(err)
	}
	if w, h := loadWindowSize(dataPath); w != defaultWindowWidth || h != defaultWindowHeight {
		t.Fatalf("corrupt config fallback got %dx%d", w, h)
	}
	if err := saveWindowSize(dataPath, 100, 100); err == nil {
		t.Fatal("expected error for too small window")
	}
}

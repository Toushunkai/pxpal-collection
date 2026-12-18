package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	defaultWindowWidth  = 1320
	defaultWindowHeight = 880
	minWindowWidth      = 640
	minWindowHeight     = 480
)

type windowSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type igdbSettings struct {
	ClientID     string `json:"clientId,omitempty"`
	ClientSecret string `json:"clientSecret,omitempty"`
	Proxy        string `json:"proxy,omitempty"`
}

type pxpalSettings struct {
	BaseURL string `json:"baseUrl,omitempty"`
}

// aiSettings 是 OpenAI 兼容大模型的本地配置。APIKey 只保存在本机 0600 配置文件中，不会回显给前端。
type aiSettings struct {
	Provider       string `json:"provider,omitempty"`
	BaseURL        string `json:"baseUrl,omitempty"`
	APIKey         string `json:"apiKey,omitempty"`
	Model          string `json:"model,omitempty"`
	WebSearch      *bool  `json:"webSearch,omitempty"`
	SearchProvider string `json:"searchProvider,omitempty"`
	SearchAPIKey   string `json:"searchApiKey,omitempty"`
	SearchBaseURL  string `json:"searchBaseUrl,omitempty"`
}

// webSearchEnabled 默认开启联网搜索；旧配置里没有 webSearch 字段时也视为开启。
func (s aiSettings) webSearchEnabled() bool {
	if s.WebSearch == nil {
		return true
	}
	return *s.WebSearch
}

// appConfig 是本地唯一的配置文件（pxpal-config.json），保存窗口大小、PxPal 地址和直连 IGDB 的设置。
type appConfig struct {
	Window windowSize    `json:"window"`
	IGDB   igdbSettings  `json:"igdb"`
	PxPal  pxpalSettings `json:"pxpal"`
	AI     aiSettings    `json:"ai"`
}

var configMu sync.Mutex

func defaultAppConfig() appConfig {
	return appConfig{Window: windowSize{Width: defaultWindowWidth, Height: defaultWindowHeight}}
}

func configFilePath(dataPath string) string {
	return filepath.Join(filepath.Dir(dataPath), "pxpal-config.json")
}

// legacyWindowStatePath 是旧版本单独保存窗口大小的文件，仅用于升级迁移。
func legacyWindowStatePath(dataPath string) string {
	return filepath.Join(filepath.Dir(dataPath), "pxpal-window.json")
}

func validWindowSize(ws windowSize) bool {
	return ws.Width >= minWindowWidth && ws.Height >= minWindowHeight && ws.Width <= 10000 && ws.Height <= 10000
}

func readConfigLocked(dataPath string) appConfig {
	cfg := defaultAppConfig()
	if b, err := os.ReadFile(configFilePath(dataPath)); err == nil {
		var loaded appConfig
		if json.Unmarshal(b, &loaded) == nil {
			if validWindowSize(loaded.Window) {
				cfg.Window = loaded.Window
			}
			cfg.IGDB = loaded.IGDB
			cfg.PxPal = loaded.PxPal
			cfg.AI = loaded.AI
		}
		return cfg
	}
	// 旧版本把窗口大小单独存在 pxpal-window.json，迁移读取一次。
	if b, err := os.ReadFile(legacyWindowStatePath(dataPath)); err == nil {
		var ws windowSize
		if json.Unmarshal(b, &ws) == nil && validWindowSize(ws) {
			cfg.Window = ws
		}
	}
	return cfg
}

func writeConfigLocked(dataPath string, cfg appConfig) error {
	if !validWindowSize(cfg.Window) {
		cfg.Window = windowSize{Width: defaultWindowWidth, Height: defaultWindowHeight}
	}
	dir := filepath.Dir(dataPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.tmp-%d", configFilePath(dataPath), os.Getpid())
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, configFilePath(dataPath)); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	_ = os.Remove(legacyWindowStatePath(dataPath))
	return nil
}

// loadWindowSize 读取配置里的窗口大小；缺失或非法时回退默认值。
func loadWindowSize(dataPath string) (int, int) {
	configMu.Lock()
	defer configMu.Unlock()
	cfg := readConfigLocked(dataPath)
	return cfg.Window.Width, cfg.Window.Height
}

// saveWindowSize 更新配置里的窗口大小（保留 IGDB 设置）。
func saveWindowSize(dataPath string, width, height int) error {
	if width < minWindowWidth || height < minWindowHeight {
		return fmt.Errorf("窗口尺寸过小：%dx%d", width, height)
	}
	configMu.Lock()
	defer configMu.Unlock()
	cfg := readConfigLocked(dataPath)
	cfg.Window = windowSize{Width: width, Height: height}
	return writeConfigLocked(dataPath, cfg)
}

func loadIGDBConfig(dataPath string) igdbSettings {
	configMu.Lock()
	defer configMu.Unlock()
	return readConfigLocked(dataPath).IGDB
}

func saveIGDBConfig(dataPath string, settings igdbSettings) error {
	settings.ClientID = strings.TrimSpace(settings.ClientID)
	settings.ClientSecret = strings.TrimSpace(settings.ClientSecret)
	settings.Proxy = strings.TrimSpace(settings.Proxy)
	configMu.Lock()
	defer configMu.Unlock()
	cfg := readConfigLocked(dataPath)
	cfg.IGDB = settings
	return writeConfigLocked(dataPath, cfg)
}

func loadAIConfig(dataPath string) aiSettings {
	configMu.Lock()
	defer configMu.Unlock()
	return readConfigLocked(dataPath).AI
}

func saveAIConfig(dataPath string, settings aiSettings) error {
	settings.Provider = strings.TrimSpace(settings.Provider)
	settings.BaseURL = strings.TrimSpace(settings.BaseURL)
	settings.APIKey = strings.TrimSpace(settings.APIKey)
	settings.Model = strings.TrimSpace(settings.Model)
	settings.SearchProvider = strings.TrimSpace(settings.SearchProvider)
	settings.SearchAPIKey = strings.TrimSpace(settings.SearchAPIKey)
	settings.SearchBaseURL = strings.TrimSpace(settings.SearchBaseURL)
	configMu.Lock()
	defer configMu.Unlock()
	cfg := readConfigLocked(dataPath)
	cfg.AI = settings
	return writeConfigLocked(dataPath, cfg)
}

// handleIGDBConfig 读写直连 IGDB 的本地配置（Client ID / Secret / 代理）。
func (a *App) handleIGDBConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		cfg := loadIGDBConfig(a.dataPath)
		writeJSON(w, http.StatusOK, map[string]any{
			"clientId": cfg.ClientID, "clientSecret": cfg.ClientSecret, "proxy": cfg.Proxy,
		})
	case http.MethodPost:
		b, err := readBody(r, 1<<20)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		var cfg igdbSettings
		if err := json.Unmarshal(b, &cfg); err != nil {
			writeStoreError(w, verr("请求格式不正确"))
			return
		}
		if err := saveIGDBConfig(a.dataPath, cfg); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "保存配置失败：" + err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		methodNotAllowed(w)
	}
}

func loadPxPalConfig(dataPath string) pxpalSettings {
	configMu.Lock()
	defer configMu.Unlock()
	return readConfigLocked(dataPath).PxPal
}

func savePxPalConfig(dataPath string, settings pxpalSettings) error {
	settings.BaseURL = strings.TrimSpace(settings.BaseURL)
	configMu.Lock()
	defer configMu.Unlock()
	cfg := readConfigLocked(dataPath)
	cfg.PxPal = settings
	return writeConfigLocked(dataPath, cfg)
}

// handlePxPalConfig 读写 PxPal 地址（仅保存地址，PIN 仍只在内存中保留）。
func (a *App) handlePxPalConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"baseUrl": loadPxPalConfig(a.dataPath).BaseURL})
	case http.MethodPost:
		b, err := readBody(r, 1<<20)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		var cfg pxpalSettings
		if err := json.Unmarshal(b, &cfg); err != nil {
			writeStoreError(w, verr("请求格式不正确"))
			return
		}
		if err := savePxPalConfig(a.dataPath, cfg); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "保存配置失败：" + err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		methodNotAllowed(w)
	}
}

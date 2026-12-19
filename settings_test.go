package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAboutEndpoint(t *testing.T) {
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "pxpal-data.json")
	app := &App{dataPath: dataPath}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/about", nil)
	app.handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var got struct {
		App        string `json:"app"`
		Version    string `json:"version"`
		DataPath   string `json:"dataPath"`
		ConfigPath string `json:"configPath"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.App != appID || got.Version != appVersion {
		t.Fatalf("unexpected app/version: %+v", got)
	}
	if got.DataPath != dataPath {
		t.Fatalf("dataPath = %q, want %q", got.DataPath, dataPath)
	}
	if got.ConfigPath != configFilePath(dataPath) {
		t.Fatalf("configPath = %q, want %q", got.ConfigPath, configFilePath(dataPath))
	}
}

func TestAllowedExternalURL(t *testing.T) {
	for _, raw := range []string{
		"https://dev.twitch.tv/console/apps",
		"https://dev.twitch.tv/console/apps/create",
		"https://dev.twitch.tv/docs/authentication/register-app",
		"https://5sim.net/",
	} {
		if _, ok := allowedExternalURL(raw); !ok {
			t.Fatalf("allowedExternalURL(%q) = false, want true", raw)
		}
	}
	for _, raw := range []string{
		"",
		"http://dev.twitch.tv/console/apps",
		"https://evil.example/console/apps",
		"https://dev.twitch.tv.evil.example/console/apps",
		"javascript:alert(1)",
		"https://localhost:8080/callback",
	} {
		if _, ok := allowedExternalURL(raw); ok {
			t.Fatalf("allowedExternalURL(%q) = true, want false", raw)
		}
	}
}

func TestOpenURLRejectsForeignHost(t *testing.T) {
	app := &App{dataPath: filepath.Join(t.TempDir(), "pxpal-data.json")}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/open-url", strings.NewReader(`{"url":"https://evil.example/"}`))
	app.handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
}

func TestExportRejectsCSV(t *testing.T) {
	app := &App{}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/export?format=csv", nil)
	app.handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
}

func TestSettingsEntryWiring(t *testing.T) {
	index, err := os.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(index), `id="btn-settings"`) {
		t.Fatal("web/index.html missing settings gear button")
	}
	settingsAt := strings.Index(string(index), `id="btn-settings"`)
	syncAt := strings.Index(string(index), `id="btn-sync"`)
	if settingsAt < 0 || syncAt < 0 || settingsAt > syncAt {
		t.Fatal("settings button should be the leftmost action in the sidebar footer")
	}
	if strings.Contains(string(index), `id="btn-theme"`) {
		t.Fatal("web/index.html still has the old sidebar theme button")
	}
	for _, gone := range []string{`id="btn-import"`, `id="btn-export"`, `id="export-menu"`} {
		if strings.Contains(string(index), gone) {
			t.Fatalf("web/index.html still has old sidebar data action %s", gone)
		}
	}

	appJS, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"function openSettingsDialog",
		`data-settings-panel="appearance"`,
		`data-settings-panel="data"`,
		`data-settings-panel="connections"`,
		`data-settings-panel="ai"`,
		`data-settings-panel="about"`,
		`settings-import-json`,
		`settings-export-json`,
		`settings-igdb-guide`,
		`settings-igdb-tutorial`,
		`openIGDBTutorial`,
		`tutorial-modal`,
		`data-tutorial-close`,
		`https://localhost:8080/callback`,
		`https://5sim.net/`,
		`5SIM`,
		`data-external-url`,
		`/api/open-url`,
	} {
		if !strings.Contains(string(appJS), want) {
			t.Fatalf("web/app.js missing settings wiring %q", want)
		}
	}
	if strings.Contains(string(appJS), `id="gs-igdb-id"`) {
		t.Fatal("web/app.js still renders IGDB credential fields in the add-search dialog")
	}
	if strings.Contains(string(appJS), `settings-export-csv`) {
		t.Fatal("web/app.js still renders the CSV export button")
	}
	if strings.Contains(string(appJS), `href="https://dev.twitch.tv/console/apps"`) {
		t.Fatal("web/app.js still renders the old Twitch console apps link")
	}
	if strings.Contains(string(appJS), `Client Secret 只保存在本机 pxpal-config.json`) {
		t.Fatal("web/app.js still renders the removed Client Secret note in the IGDB tutorial")
	}
	if !strings.Contains(string(appJS), `<b>手机验证</b><br>`) {
		t.Fatal("web/app.js should keep the phone verification copy directly under its heading")
	}
	for _, gone := range []string{`id="ai-config-box"`, `id="ai-save-btn"`, `id="ai-provider"`} {
		if strings.Contains(string(appJS), gone) {
			t.Fatalf("web/app.js still renders AI configuration field %s in the AI dialog", gone)
		}
	}
}

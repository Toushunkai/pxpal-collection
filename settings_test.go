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

func TestSettingsEntryWiring(t *testing.T) {
	index, err := os.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(index), `id="btn-settings"`) {
		t.Fatal("web/index.html missing settings gear button")
	}
	if strings.Contains(string(index), `id="btn-theme"`) {
		t.Fatal("web/index.html still has the old sidebar theme button")
	}

	appJS, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"function openSettingsDialog", `data-settings-panel="appearance"`, `data-settings-panel="connections"`, `data-settings-panel="ai"`, `data-settings-panel="about"`} {
		if !strings.Contains(string(appJS), want) {
			t.Fatalf("web/app.js missing settings wiring %q", want)
		}
	}
}

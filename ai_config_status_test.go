package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestAIConfiguredRequiresAPIKeyForRemoteProviders(t *testing.T) {
	testKey := strings.Repeat("k", 16)
	cases := []struct {
		name string
		cfg  aiSettings
		want bool
	}{
		{
			name: "remote provider without key is not configured",
			cfg:  aiSettings{Provider: "deepseek", BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-chat"},
			want: false,
		},
		{
			name: "remote provider with key is configured",
			cfg:  aiSettings{Provider: "deepseek", BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-chat", APIKey: testKey},
			want: true,
		},
		{
			name: "custom remote provider without key is not configured",
			cfg:  aiSettings{Provider: "custom", BaseURL: "https://api.example.com/v1", Model: "m"},
			want: false,
		},
		{
			name: "custom remote provider with key is configured",
			cfg:  aiSettings{Provider: "custom", BaseURL: "https://api.example.com/v1", Model: "m", APIKey: testKey},
			want: true,
		},
		{
			name: "local custom endpoint needs no key",
			cfg:  aiSettings{Provider: "custom", BaseURL: "http://127.0.0.1:8000/v1", Model: "m"},
			want: true,
		},
		{
			name: "local network endpoint needs no key",
			cfg:  aiSettings{Provider: "custom", BaseURL: "http://192.168.1.20:11434/v1", Model: "m"},
			want: true,
		},
		{
			name: "ollama needs no key",
			cfg:  aiSettings{Provider: "ollama", BaseURL: "http://127.0.0.1:11434/v1", Model: "qwen2.5:7b"},
			want: true,
		},
		{
			name: "missing model is not configured",
			cfg:  aiSettings{Provider: "deepseek", BaseURL: "https://api.deepseek.com/v1", APIKey: testKey},
			want: false,
		},
		{
			name: "missing base url is not configured",
			cfg:  aiSettings{Provider: "deepseek", Model: "deepseek-chat", APIKey: testKey},
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := aiConfigured(tc.cfg); got != tc.want {
				t.Fatalf("aiConfigured(%+v) = %v, want %v", tc.cfg, got, tc.want)
			}
		})
	}
}

func TestAIConfigStatusBecomesUnconfiguredAfterClearingKey(t *testing.T) {
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "pxpal-data.json")
	testKey := strings.Repeat("k", 16)
	if err := saveAIConfig(dataPath, aiSettings{
		Provider: "deepseek", BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-chat", APIKey: testKey,
	}); err != nil {
		t.Fatal(err)
	}
	app := &App{dataPath: dataPath}

	get := func() map[string]any {
		t.Helper()
		rec := httptest.NewRecorder()
		app.handleAIConfig(rec, httptest.NewRequest(http.MethodGet, "/api/ai/config", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET config status=%d body=%s", rec.Code, rec.Body.String())
		}
		var got map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := get(); got["configured"] != true || got["requiresApiKey"] != true || got["hasApiKey"] != true {
		t.Fatalf("configured response = %#v", got)
	}

	rec := httptest.NewRecorder()
	app.handleAIConfig(rec, httptest.NewRequest(http.MethodPost, "/api/ai/config",
		strings.NewReader(`{"provider":"deepseek","baseUrl":"https://api.deepseek.com/v1","model":"deepseek-chat","clearApiKey":true}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("clear key status=%d body=%s", rec.Code, rec.Body.String())
	}
	var cleared map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &cleared); err != nil {
		t.Fatal(err)
	}
	if cleared["configured"] != false || cleared["hasApiKey"] != false || cleared["requiresApiKey"] != true {
		t.Fatalf("after clear = %#v", cleared)
	}
	if got := get(); got["configured"] != false || got["hasApiKey"] != false {
		t.Fatalf("GET after clear = %#v", got)
	}
}

func TestAIPreviewRejectsRemoteProviderWithoutAPIKey(t *testing.T) {
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "pxpal-data.json")
	if err := saveAIConfig(dataPath, aiSettings{Provider: "deepseek", BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-chat"}); err != nil {
		t.Fatal(err)
	}
	app := &App{dataPath: dataPath}
	req := httptest.NewRequest(http.MethodPost, "/api/ai/preview", strings.NewReader(`{"prompt":"把价格改成 199"}`))
	rr := httptest.NewRecorder()
	app.handleAIPreview(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["code"] != "ai-not-configured" || !strings.Contains(body["error"].(string), "API Key") {
		t.Fatalf("body = %#v", body)
	}
}

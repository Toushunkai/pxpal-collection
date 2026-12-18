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

func withMetaForTest(t *testing.T) {
	t.Helper()
	b, err := assets.ReadFile("meta.json")
	if err != nil {
		t.Fatal(err)
	}
	setMetaLabels(b)
}

func TestAIConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "pxpal-data.json")
	if err := saveAIConfig(dataPath, aiSettings{Provider: "deepseek", BaseURL: "https://api.deepseek.com/v1", APIKey: "secret-key", Model: "deepseek-chat", SearchAPIKey: "search-secret", SearchProvider: "tavily"}); err != nil {
		t.Fatal(err)
	}
	if err := saveWindowSize(dataPath, 1600, 1000); err != nil {
		t.Fatal(err)
	}
	cfg := loadAIConfig(dataPath)
	if cfg.Provider != "deepseek" || cfg.BaseURL != "https://api.deepseek.com/v1" || cfg.APIKey != "secret-key" || cfg.Model != "deepseek-chat" {
		t.Fatalf("AI config = %+v", cfg)
	}
	if w, h := loadWindowSize(dataPath); w != 1600 || h != 1000 {
		t.Fatalf("saving AI config lost window: %dx%d", w, h)
	}
}

func TestAIConfigHandlerDoesNotEchoKey(t *testing.T) {
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "pxpal-data.json")
	if err := saveAIConfig(dataPath, aiSettings{Provider: "deepseek", BaseURL: "https://api.deepseek.com/v1", APIKey: "secret-key", Model: "deepseek-chat", SearchAPIKey: "search-secret", SearchProvider: "tavily"}); err != nil {
		t.Fatal(err)
	}
	app := &App{dataPath: dataPath}
	rec := httptest.NewRecorder()
	app.handleAIConfig(rec, httptest.NewRequest(http.MethodGet, "/api/ai/config", nil))
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "secret-key") || strings.Contains(rec.Body.String(), "search-secret") {
		t.Fatalf("GET config leaked key or failed: %d %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got["hasApiKey"] != true || got["configured"] != true || got["hasSearchApiKey"] != true || got["webSearch"] != true {
		t.Fatalf("GET config = %s", rec.Body.String())
	}
	// 留空 API Key 时保持已保存的 Key
	rec = httptest.NewRecorder()
	app.handleAIConfig(rec, httptest.NewRequest(http.MethodPost, "/api/ai/config", strings.NewReader(`{"provider":"deepseek","baseUrl":"https://api.deepseek.com/v1","model":"deepseek-chat","apiKey":""}`)))
	if rec.Code != http.StatusOK || loadAIConfig(dataPath).APIKey != "secret-key" {
		t.Fatalf("empty key should keep old key: %d %s", rec.Code, rec.Body.String())
	}
	// 切换服务商时不能把旧 Key 带到新地址
	rec = httptest.NewRecorder()
	app.handleAIConfig(rec, httptest.NewRequest(http.MethodPost, "/api/ai/config", strings.NewReader(`{"provider":"openai","baseUrl":"https://api.openai.com/v1","model":"gpt-4o-mini","apiKey":""}`)))
	if rec.Code != http.StatusOK || loadAIConfig(dataPath).APIKey != "" {
		t.Fatalf("provider switch should clear old key: %d %s", rec.Code, rec.Body.String())
	}
	if err := saveAIConfig(dataPath, aiSettings{Provider: "custom", BaseURL: "https://a.example/v1", APIKey: "secret-2", Model: "m"}); err != nil {
		t.Fatal(err)
	}
	// 显式清除
	rec = httptest.NewRecorder()
	app.handleAIConfig(rec, httptest.NewRequest(http.MethodPost, "/api/ai/config", strings.NewReader(`{"provider":"custom","baseUrl":"https://a.example/v1","model":"m","clearApiKey":true}`)))
	if rec.Code != http.StatusOK || loadAIConfig(dataPath).APIKey != "" {
		t.Fatalf("clear key failed: %d %s", rec.Code, rec.Body.String())
	}
}

func TestAIConfigHandlerPersistsSearchSettings(t *testing.T) {
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "pxpal-data.json")
	app := &App{dataPath: dataPath}
	body := `{"provider":"custom","baseUrl":"https://api.example.com/v1","model":"m","apiKey":"model-key","webSearch":true,"searchProvider":"tavily","searchApiKey":"tvly-secret","searchBaseUrl":""}`
	rec := httptest.NewRecorder()
	app.handleAIConfig(rec, httptest.NewRequest(http.MethodPost, "/api/ai/config", strings.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("save config failed: %d %s", rec.Code, rec.Body.String())
	}
	cfg := loadAIConfig(dataPath)
	if !cfg.webSearchEnabled() || cfg.SearchProvider != "tavily" || cfg.SearchAPIKey != "tvly-secret" {
		t.Fatalf("search settings not persisted: %+v", cfg)
	}
	raw, err := os.ReadFile(configFilePath(dataPath))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"searchProvider": "tavily"`) || !strings.Contains(string(raw), `"searchApiKey": "tvly-secret"`) {
		t.Fatalf("config file does not contain search settings: %s", raw)
	}
	// 重新读取配置接口时不能回显 Key
	rec = httptest.NewRecorder()
	app.handleAIConfig(rec, httptest.NewRequest(http.MethodGet, "/api/ai/config", nil))
	if strings.Contains(rec.Body.String(), "tvly-secret") {
		t.Fatalf("search key leaked in config response: %s", rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got["searchProvider"] != "tavily" || got["hasSearchApiKey"] != true {
		t.Fatalf("search config response = %s", rec.Body.String())
	}
}

func TestParseAIResponseAndValidateFields(t *testing.T) {
	withMetaForTest(t)
	out, err := parseAIResponse("说明文字\n```json\n{\"summary\":\"改价\",\"operations\":[{\"recordId\":\"abc\",\"fields\":{\"purchasePrice\":\"199\",\"boxCondition\":\"GOOD\"}}]}\n```")
	if err != nil {
		t.Fatal(err)
	}
	if out.Summary != "改价" || len(out.Operations) != 1 || out.Operations[0].RecordID != "abc" {
		t.Fatalf("parsed = %+v", out)
	}
	if err := validateAIFields(map[string]any{"platform": "PS5", "boxCondition": "MINT", "purchasePrice": "199", "bonusItems": []any{"POSTER"}, "soldDate": "2026-12-01", "isSold": true, "priceCurrency": "USD"}); err != nil {
		t.Fatalf("valid fields rejected: %v", err)
	}
	bad := []map[string]any{
		{"unknownField": "x"},
		{"platform": "PS五"},
		{"boxCondition": "完美"},
		{"purchasePrice": "abc"},
		{"soldDate": "2026/12/01"},
		{"bonusItems": []any{"NOT_A_BONUS"}},
		{"priceCurrency": "RMB"},
		{"isSold": "yes"},
	}
	for _, fields := range bad {
		if err := validateAIFields(fields); err == nil {
			t.Errorf("invalid fields accepted: %+v", fields)
		}
	}
}

func TestApplyAIUpdatesBackupAndStaleCheck(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pxpal-data.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := store.Add(map[string]any{"gameName": "Alpha", "platform": "PS5", "purchasePrice": "100"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetPxPalID(rec.ID, "remote-1"); err != nil {
		t.Fatal(err)
	}
	base := store.List()[0]
	updated, err := store.ApplyAIUpdates([]aiUpdate{{ID: rec.ID, Base: base, Fields: map[string]any{"purchasePrice": "199"}}})
	if err != nil || updated != 1 {
		t.Fatalf("apply updated=%d err=%v", updated, err)
	}
	list := store.List()
	if list[0].PurchasePrice != "199" || list[0].PxPalID != "remote-1" {
		t.Fatalf("record after AI apply = %+v", list[0])
	}
	backups, _ := filepath.Glob(filepath.Join(dir, "backups", "pre-import-*.json"))
	if len(backups) == 0 {
		t.Fatal("AI apply did not create a backup")
	}
	if _, err := store.ApplyAIUpdates([]aiUpdate{{ID: rec.ID, Base: base, Fields: map[string]any{"purchasePrice": "200"}}}); err == nil {
		t.Fatal("stale base should be rejected")
	}
}

func TestAIPreviewWithWebSearch(t *testing.T) {
	withMetaForTest(t)
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "pxpal-data.json")
	store, err := OpenStore(dataPath)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := store.Add(map[string]any{"gameId": "42", "gameName": "Alpha", "platform": "PS5", "purchasePrice": "100"})
	if err != nil {
		t.Fatal(err)
	}

	var modelCalls, searchCalls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/search":
			searchCalls++
			if got := r.URL.Query().Get("q"); got != "Alpha release date" {
				t.Errorf("search q = %q", got)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"results":[{"title":"Alpha Release","url":"https://example.com/alpha","content":"Alpha was released on 2026-01-01."}]}`))
		case "/v1/chat/completions":
			modelCalls++
			var req struct {
				Messages []struct {
					Role    string `json:"role"`
					Content string `json:"content"`
				} `json:"messages"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Errorf("bad model request: %v", err)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if len(req.Messages) > 0 && strings.Contains(req.Messages[0].Content, "联网搜索查询生成器") {
				content := `{"queries":["Alpha release date"]}`
				_ = json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{{"message": map[string]any{"content": content}}}})
				return
			}
			if len(req.Messages) < 2 || !strings.Contains(req.Messages[1].Content, "Alpha Release") {
				t.Errorf("final prompt did not include search result: %+v", req.Messages)
			}
			content := map[string]any{
				"summary": "根据网页补全购入日期",
				"operations": []map[string]any{{
					"recordId": rec.ID,
					"fields":   map[string]any{"acquisitionDate": "2026-01-01"},
				}},
			}
			cb, _ := json.Marshal(content)
			_ = json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{{"message": map[string]any{"content": string(cb)}}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	trueVal := true
	if err := saveAIConfig(dataPath, aiSettings{
		Provider: "custom", BaseURL: srv.URL + "/v1", APIKey: "test-key", Model: "test-model",
		WebSearch: &trueVal, SearchProvider: "searxng", SearchBaseURL: srv.URL,
	}); err != nil {
		t.Fatal(err)
	}
	app := &App{store: store, dataPath: dataPath, ai: newAIManager()}
	previewReq := httptest.NewRequest(http.MethodPost, "/api/ai/preview", strings.NewReader(`{"prompt":"查一下 Alpha 的发售日期并补到购入日期"}`))
	previewRec := httptest.NewRecorder()
	app.handleAIPreview(previewRec, previewReq)
	if previewRec.Code != http.StatusOK {
		t.Fatalf("preview status=%d body=%s", previewRec.Code, previewRec.Body.String())
	}
	var preview map[string]any
	if err := json.Unmarshal(previewRec.Body.Bytes(), &preview); err != nil {
		t.Fatal(err)
	}
	if preview["searchResultCount"].(float64) != 1 || preview["updateCount"].(float64) != 1 {
		t.Fatalf("preview = %s", previewRec.Body.String())
	}
	queries, _ := preview["searchQueries"].([]any)
	sources, _ := preview["searchSources"].([]any)
	if len(queries) != 1 || queries[0] != "Alpha release date" || len(sources) != 1 {
		t.Fatalf("search info = %s", previewRec.Body.String())
	}
	if modelCalls != 2 || searchCalls != 1 {
		t.Fatalf("modelCalls=%d searchCalls=%d", modelCalls, searchCalls)
	}
	items, _ := preview["items"].([]any)
	changes := items[0].(map[string]any)["changes"].([]any)
	if changes[0].(map[string]any)["field"] != "acquisitionDate" {
		t.Fatalf("changes = %#v", changes)
	}
	if _, err := store.ApplyAIUpdates([]aiUpdate{{ID: rec.ID, Base: store.List()[0], Fields: map[string]any{"acquisitionDate": "2026-01-01"}}}); err != nil {
		t.Fatal(err)
	}
	if got := store.List()[0].AcquisitionDate; got != "2026-01-01" {
		t.Fatalf("acquisitionDate = %q", got)
	}
}

func TestAIPreviewAndApplyWithMockModel(t *testing.T) {
	withMetaForTest(t)
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "pxpal-data.json")
	store, err := OpenStore(dataPath)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := store.Add(map[string]any{"gameId": "1", "gameName": "Alpha", "platform": "PS5", "purchasePrice": "100", "boxCondition": "GOOD"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetPxPalID(rec.ID, "remote-1"); err != nil {
		t.Fatal(err)
	}

	var modelCalls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		modelCalls++
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("Authorization = %q", got)
		}
		var req struct {
			Model    string `json:"model"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("bad model request: %v", err)
		}
		if req.Model != "test-model" || len(req.Messages) != 2 || !strings.Contains(req.Messages[1].Content, rec.ID) {
			t.Errorf("unexpected model request: %+v", req)
		}
		content := map[string]any{
			"summary": "把价格改成 199",
			"operations": []map[string]any{{
				"recordId": rec.ID,
				"fields":   map[string]any{"purchasePrice": "199", "boxCondition": "MINT"},
			}},
		}
		cb, _ := json.Marshal(content)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": string(cb)}}},
		})
	}))
	defer srv.Close()

	falseVal := false
	if err := saveAIConfig(dataPath, aiSettings{Provider: "custom", BaseURL: srv.URL + "/v1", APIKey: "test-key", Model: "test-model", WebSearch: &falseVal}); err != nil {
		t.Fatal(err)
	}
	app := &App{store: store, dataPath: dataPath, ai: newAIManager()}

	previewReq := httptest.NewRequest(http.MethodPost, "/api/ai/preview", strings.NewReader(`{"prompt":"把价格改成 199","recordIds":["`+rec.ID+`"]}`))
	previewRec := httptest.NewRecorder()
	app.handleAIPreview(previewRec, previewReq)
	if previewRec.Code != http.StatusOK {
		t.Fatalf("preview status=%d body=%s", previewRec.Code, previewRec.Body.String())
	}
	var preview map[string]any
	if err := json.Unmarshal(previewRec.Body.Bytes(), &preview); err != nil {
		t.Fatal(err)
	}
	if preview["updateCount"].(float64) != 1 || preview["fieldChangeCount"].(float64) != 2 {
		t.Fatalf("preview = %s", previewRec.Body.String())
	}

	applyReq := httptest.NewRequest(http.MethodPost, "/api/ai/apply", nil)
	applyRec := httptest.NewRecorder()
	app.handleAIApply(applyRec, applyReq)
	if applyRec.Code != http.StatusOK {
		t.Fatalf("apply status=%d body=%s", applyRec.Code, applyRec.Body.String())
	}
	var applied map[string]any
	if err := json.Unmarshal(applyRec.Body.Bytes(), &applied); err != nil {
		t.Fatal(err)
	}
	if applied["updated"].(float64) != 1 || modelCalls != 1 {
		t.Fatalf("applied = %s calls=%d", applyRec.Body.String(), modelCalls)
	}
	list := store.List()
	if list[0].PurchasePrice != "199" || list[0].BoxCondition != "MINT" || list[0].PxPalID != "remote-1" {
		t.Fatalf("record after AI apply = %+v", list[0])
	}
	if _, err := os.Stat(filepath.Join(dir, "backups")); err != nil {
		t.Fatal("backup dir missing")
	}
}

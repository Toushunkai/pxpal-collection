package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestViewPrefersPxPalCoverArt(t *testing.T) {
	app := &App{covers: map[string]string{}}
	rec := Record{
		ID:           "local-1",
		PxPalID:      "EA383A1E-6AB5-45E0-8687-47D013F7C74C",
		PxPalBaseURL: "http://pxpal.local:8080",
		GameIconURL:  "https://images.igdb.com/igdb/image/upload/t_cover_big_2x/coctri.jpg",
		CoverURL:     "https://disccovermanager.example/PS5/front.png",
	}
	got := app.view(rec)
	if got.Cover != rec.CoverURL {
		t.Fatalf("cover = %q, want coverUrl %q", got.Cover, rec.CoverURL)
	}
	if got.CaseFrontURL == "" || !strings.Contains(got.CaseFrontURL, "/api/casefront/local-1") {
		t.Fatalf("caseFrontUrl = %q, want local proxy URL", got.CaseFrontURL)
	}
	// 没有关联 PxPal 的本地记录不会暴露卡盒图代理地址。
	plain := app.view(Record{ID: "local-2", GameIconURL: rec.GameIconURL})
	if plain.CaseFrontURL != "" {
		t.Fatalf("plain record should not have caseFrontUrl: %q", plain.CaseFrontURL)
	}
}

func TestCaseFrontProxyCachesAuthenticatedImage(t *testing.T) {
	const remoteID = "EA383A1E-6AB5-45E0-8687-47D013F7C75C"
	var hits int32
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	pngBytes := pngBuf.Bytes()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		if r.URL.Path != "/api/disks/"+remoteID+"/case-front" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.URL.Query().Get("size") != "detail" {
			http.Error(w, "missing detail size", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngBytes)
	}))
	defer srv.Close()

	dir := t.TempDir()
	dataPath := filepath.Join(dir, "pxpal-data.json")
	rec := Record{
		ID: "local-1", PxPalID: remoteID, PxPalBaseURL: srv.URL,
		GameID: "1", GameName: "Alpha", Platform: "PS5", PurchasePrice: "100",
		GameIconURL:    "https://images.igdb.com/igdb/image/upload/t_cover_big_2x/a.jpg",
		CoverURL:       "https://example.com/front.png",
		CoverPackaging: "PLASTIC", CoverIncludesPlatformBanner: true, CoverAspectRatio: 0.8,
		CaseFrontPath: "/api/disks/" + remoteID + "/case-front", CaseFrontWidth: 135, CaseFrontHeight: 170,
	}
	writeDataFileForTest(t, dataPath, dataFile{
		Format: "pxpal-local-data", Version: dataFileVersion, Records: []Record{rec},
	})
	store, err := OpenStore(dataPath)
	if err != nil {
		t.Fatal(err)
	}
	app := &App{store: store, dataPath: dataPath, covers: map[string]string{}, sync: newSyncManager()}
	app.sync.setAuth(srv.URL, "test-token")

	req := httptest.NewRequest(http.MethodGet, "/api/casefront/local-1?v=x", nil)
	resp := httptest.NewRecorder()
	app.handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", resp.Code, resp.Body.String())
	}
	if !bytes.Equal(resp.Body.Bytes(), pngBytes) {
		t.Fatalf("case-front bytes differ")
	}
	if ct := resp.Header().Get("Content-Type"); ct != "image/png" {
		t.Fatalf("content-type = %q", ct)
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("remote hits = %d, want 1", got)
	}
	cacheFiles, err := os.ReadDir(filepath.Join(dir, "pxpal-casefront-cache"))
	if err != nil || len(cacheFiles) != 1 {
		t.Fatalf("cache files = %v, err = %v", cacheFiles, err)
	}

	// 清除内存中的登录态后，再次请求应直接使用本机缓存，不再访问 PxPal。
	app.sync.clearAuth()
	resp = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/casefront/local-1?v=x", nil)
	app.handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusOK || !bytes.Equal(resp.Body.Bytes(), pngBytes) {
		t.Fatalf("cached request: status = %d, body len = %d", resp.Code, resp.Body.Len())
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("remote hits after cached request = %d, want 1", got)
	}
}

func TestCaseFrontProxyWithoutAuthOrCache(t *testing.T) {
	const remoteID = "EA383A1E-6AB5-45E0-8687-47D013F7C75D"
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "pxpal-data.json")
	rec := Record{
		ID: "local-1", PxPalID: remoteID, PxPalBaseURL: "http://pxpal.local:8080",
		GameID: "1", GameName: "Alpha", Platform: "PS5", PurchasePrice: "100",
		CoverURL: "https://example.com/front.png",
	}
	writeDataFileForTest(t, dataPath, dataFile{Format: "pxpal-local-data", Version: dataFileVersion, Records: []Record{rec}})
	store, err := OpenStore(dataPath)
	if err != nil {
		t.Fatal(err)
	}
	app := &App{store: store, dataPath: dataPath, covers: map[string]string{}, sync: newSyncManager()}
	resp := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/casefront/local-1", nil)
	app.handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body = %s", resp.Code, resp.Body.String())
	}
}

func TestUpdatePreservesCoverMetadata(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "pxpal-data.json"))
	if err != nil {
		t.Fatal(err)
	}
	rec, err := store.Add(map[string]any{
		"gameId": "1", "gameName": "Alpha", "platform": "PS5", "purchasePrice": "100",
		"coverUrl":                    "https://example.com/front.png",
		"coverIncludesPlatformBanner": true, "coverPackaging": "STEELBOOK", "coverAspectRatio": 0.8,
		"caseFrontPath":  "/api/disks/EA383A1E-6AB5-45E0-8687-47D013F7C75C/case-front",
		"caseFrontWidth": 135, "caseFrontHeight": 170,
	})
	if err != nil {
		t.Fatal(err)
	}
	updated, err := store.Update(rec.ID, map[string]any{
		"gameId": "1", "gameName": "Alpha Renamed", "platform": "PS5", "purchasePrice": "120",
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.CoverURL != rec.CoverURL || !updated.CoverIncludesPlatformBanner || updated.CoverPackaging != "STEELBOOK" ||
		updated.CoverAspectRatio != rec.CoverAspectRatio || updated.CaseFrontPath != rec.CaseFrontPath ||
		updated.CaseFrontWidth != rec.CaseFrontWidth || updated.CaseFrontHeight != rec.CaseFrontHeight {
		t.Fatalf("cover metadata lost after update: %+v", updated)
	}
}

func TestExportKeepsCoverMetadataButDropsCaseFrontCache(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "pxpal-data.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Add(map[string]any{
		"gameId": "1", "gameName": "Alpha", "platform": "PS5", "purchasePrice": "100",
		"gameIconUrl": "https://images.igdb.com/igdb/image/upload/t_cover_big_2x/a.jpg",
		"coverUrl":    "https://example.com/front.png", "coverPackaging": "PLASTIC",
		"coverIncludesPlatformBanner": true, "coverAspectRatio": 0.8,
		"caseFrontPath":  "/api/disks/EA383A1E-6AB5-45E0-8687-47D013F7C75C/case-front",
		"caseFrontWidth": 135, "caseFrontHeight": 170,
	})
	if err != nil {
		t.Fatal(err)
	}
	b, err := store.ExportJSON()
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Records []map[string]any `json:"records"`
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Records) != 1 {
		t.Fatalf("records = %d", len(got.Records))
	}
	r := got.Records[0]
	if r["coverUrl"] != "https://example.com/front.png" || r["coverPackaging"] != "PLASTIC" || r["coverIncludesPlatformBanner"] != true {
		t.Fatalf("cover metadata missing from export: %+v", r)
	}
	for _, k := range []string{"caseFrontPath", "caseFrontWidth", "caseFrontHeight", "pxpalId", "pxpalBaseUrl"} {
		if _, ok := r[k]; ok {
			t.Fatalf("export must not contain %s: %+v", k, r)
		}
	}
}

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func writeDataFileForTest(t *testing.T, path string, file dataFile) []byte {
	t.Helper()
	b, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestOpenStoreKeepsIDsAndSkipsRewriteWhenCurrent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pxpal-data.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := store.Add(map[string]any{
		"gameId": "1", "gameName": "Alpha", "platform": "PS5", "purchasePrice": "100",
	})
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := store.SetPxPalLink(rec.ID, "remote-1", "http://pxpal.local:8080"); !ok || err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file dataFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	// 用一个明确的旧标记验证启动时没有重写文件。
	file.UpdatedAt = "2000-01-01T00:00:00Z"
	before := writeDataFileForTest(t, path, file)

	reloaded, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("startup rewrote an unchanged current data file")
	}
	list := reloaded.List()
	if len(list) != 1 || list[0].ID != rec.ID || list[0].PxPalID != "remote-1" {
		t.Fatalf("record id / mapping not preserved: %+v", list)
	}
}

func TestOpenStoreUpgradesLegacyFileAndKeepsIDs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pxpal-data.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := store.Add(map[string]any{
		"gameId": "1", "gameName": "Alpha", "platform": "PS5", "purchasePrice": "100",
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file dataFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	file.Version = 2
	file.Format = "pxpal-local-data"
	file.UpdatedAt = "2000-01-01T00:00:00Z"
	writeDataFileForTest(t, path, file)

	reloaded, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	list := reloaded.List()
	if len(list) != 1 || list[0].ID != rec.ID {
		t.Fatalf("legacy upgrade changed record id: %+v", list)
	}
	raw, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var upgraded dataFile
	if err := json.Unmarshal(raw, &upgraded); err != nil {
		t.Fatal(err)
	}
	if upgraded.Version != dataFileVersion {
		t.Fatalf("data version = %d, want %d", upgraded.Version, dataFileVersion)
	}
}

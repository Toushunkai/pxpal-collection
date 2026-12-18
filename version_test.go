package main

import (
	"os"
	"strings"
	"testing"
)

func TestVersionMatchesVersionFileAndChangelog(t *testing.T) {
	b, err := os.ReadFile("VERSION")
	if err != nil {
		t.Fatal(err)
	}
	if v := strings.TrimSpace(string(b)); v != appVersion {
		t.Fatalf("VERSION=%q but appVersion=%q", v, appVersion)
	}
	cl, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cl), "## v"+appVersion) {
		t.Fatalf("CHANGELOG.md has no entry for v%s", appVersion)
	}
	manifest, err := os.ReadFile("app.manifest")
	if err != nil {
		t.Fatal(err)
	}
	wantManifest := `version="` + appVersion + `.0"`
	if !strings.Contains(string(manifest), wantManifest) {
		t.Fatalf("app.manifest does not contain %s", wantManifest)
	}
	syso, err := os.ReadFile("rsrc_windows_amd64.syso")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(syso), wantManifest) {
		t.Fatalf("rsrc_windows_amd64.syso was not regenerated with %s", wantManifest)
	}
}

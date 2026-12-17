package main

import "testing"

func TestIGDBPlatformAndCover(t *testing.T) {
	names, codes := mapIGDBPlatforms([]igdbPlatform{
		{Name: "PlayStation 5", Abbreviation: "PS5"},
		{Name: "PlayStation 5", Abbreviation: "PS5"},
		{Name: "Nintendo Switch 2", Abbreviation: "NS2"},
		{Name: "Nintendo Switch", Abbreviation: "NS"},
		{Name: "Xbox Series X|S", Abbreviation: "XSX"},
		{Name: "Microsoft Windows", Abbreviation: "PC"},
	})
	if len(names) != 5 || len(codes) != 4 {
		t.Fatalf("names=%v codes=%v", names, codes)
	}
	if codes[0] != "PS5" || codes[1] != "NINTENDO_SWITCH_2" || codes[2] != "NINTENDO_SWITCH" || codes[3] != "XBOX_SERIES" {
		t.Fatalf("unexpected codes %v", codes)
	}
	if got := normalizeIGDBCover("//images.igdb.com/igdb/image/upload/t_thumb/coabc.jpg"); got != "https://images.igdb.com/igdb/image/upload/t_cover_big_2x/coabc.jpg" {
		t.Fatalf("cover=%q", got)
	}
}

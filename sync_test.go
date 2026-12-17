package main

import "testing"

func TestPlanIncremental(t *testing.T) {
	remote := []remoteDisk{
		{GameID: "1", GameName: "Alpha", Platform: "PS5"},
		{GameID: "2", GameName: "Beta", Platform: "PS5"},
		{GameID: "3", GameName: "Gamma", Platform: "NINTENDO_SWITCH_2"},
	}
	local := []Record{
		{GameID: "1", GameName: "Alpha", Platform: "PS5"},
		{GameID: "2", GameName: "Beta", Platform: "PS5"},
		{GameID: "3", GameName: "Gamma", Platform: "NINTENDO_SWITCH_2"},
		{GameID: "4", GameName: "Delta", Platform: "PS5"},
	}
	toAdd, existing, remoteOnly := planIncremental(local, remote)
	if len(toAdd) != 1 || toAdd[0].GameID != "4" {
		t.Fatalf("toAdd = %+v", toAdd)
	}
	if existing != 3 || remoteOnly != 0 {
		t.Fatalf("existing=%d remoteOnly=%d", existing, remoteOnly)
	}

	// 平台不同视为不同记录
	local2 := []Record{{GameID: "1", GameName: "Alpha", Platform: "PS4"}}
	toAdd, existing, _ = planIncremental(local2, remote)
	if len(toAdd) != 1 || existing != 0 {
		t.Fatalf("platform mismatch: toAdd=%+v existing=%d", toAdd, existing)
	}

	// 重复副本按数量匹配
	dupRemote := []remoteDisk{{GameID: "9", GameName: "Dup", Platform: "PS5"}}
	dupLocal := []Record{
		{GameID: "9", GameName: "Dup", Platform: "PS5"},
		{GameID: "9", GameName: "Dup", Platform: "PS5"},
	}
	toAdd, existing, remoteOnly = planIncremental(dupLocal, dupRemote)
	if len(toAdd) != 1 || existing != 1 || remoteOnly != 0 {
		t.Fatalf("duplicate handling: toAdd=%d existing=%d remoteOnly=%d", len(toAdd), existing, remoteOnly)
	}

	// 本地缺 gameId 时按名称匹配
	localNoID := []Record{{GameName: "alpha", Platform: "PS5"}}
	toAdd, existing, _ = planIncremental(localNoID, remote)
	if len(toAdd) != 0 || existing != 1 {
		t.Fatalf("name match: toAdd=%+v existing=%d", toAdd, existing)
	}

	// 远端多出的记录计入 remoteOnly，不产生 toAdd
	localFew := local[:2]
	toAdd, existing, remoteOnly = planIncremental(localFew, remote)
	if len(toAdd) != 0 || existing != 2 || remoteOnly != 1 {
		t.Fatalf("remote only: toAdd=%d existing=%d remoteOnly=%d", len(toAdd), existing, remoteOnly)
	}
}

func TestBuildRemoteAddPayload(t *testing.T) {
	rec := Record{GameID: "123", GameName: "Zelda", GameIconURL: "https://example.com/a.jpg", Platform: "PS5", PurchasePrice: "230"}
	p := buildRemoteAddPayload(rec)
	if p["gameId"] != "123" || p["gameName"] != "Zelda" || p["platform"] != "PS5" || p["purchasePrice"] != "230" {
		t.Fatalf("bad payload: %+v", p)
	}
	if p["gameIconUrl"] != "https://example.com/a.jpg" {
		t.Fatalf("icon: %v", p["gameIconUrl"])
	}
	if p["region"] != "HONG_KONG" || p["acquisitionState"] != "USED" || p["completeness"] != "CIB" || p["discCondition"] != "MINT" {
		t.Fatalf("defaults: %+v", p)
	}
	if p["useLocalCurrencyInput"] != true || p["selectedCurrency"] != "CNY" {
		t.Fatalf("currency defaults: %+v", p)
	}
	if _, ok := p["acquisitionDate"]; !ok {
		t.Fatal("missing acquisitionDate")
	}
	empty := buildRemoteAddPayload(Record{GameName: "NoCover", Platform: "PS4", PurchasePrice: "1"})
	if empty["gameIconUrl"] != nil {
		t.Fatalf("empty icon expected nil, got %v", empty["gameIconUrl"])
	}
}

func TestBuildRemoteAddPayloadFullFields(t *testing.T) {
	rec := Record{
		GameID: "303811", GameName: "Astro Bot", GameIconURL: "https://example.com/a.jpg",
		CustomName: "自定义", Platform: "PS5", GameEdition: "DELUXE", OwnershipType: "OWNED",
		AcquisitionState: "USED", Completeness: "SEALED", Region: "PAL",
		DiscCondition: "GOOD", BoxCondition: "MINT", ManualCondition: "ACCEPTABLE",
		AcquisitionMethod: "GIFT", AcquisitionSource: "朋友", AcquisitionDate: "2026-12-01",
		PriceCurrency: "USD", PurchasePrice: "39.99", LocalizedPrice: "288.5", AdditionalCosts: "12",
		IsSold: true, SoldDate: "2026-12-10", SoldPrice: "45", SoldSelectedCurrency: "USD",
		SoldLocalizedPrice: "320", SoldTo: "二手平台", SoldNotes: "九成新",
		IsLentOut: true, LentToName: "小明", LentDate: "2026-12-05",
		BonusItems: []string{"SOUNDTRACK", "POSTER"}, BonusNotes: "附原声",
		CollectorNotes: "收藏备注", AcquisitionNotes: "获取备注", LocationNotes: "书柜",
	}
	p := buildRemoteAddPayload(rec)
	checks := map[string]any{
		"gameId": "303811", "gameName": "Astro Bot", "gameIconUrl": "https://example.com/a.jpg",
		"customName": "自定义", "platform": "PS5", "gameEdition": "DELUXE", "region": "PAL",
		"completeness": "SEALED", "discCondition": "GOOD", "boxCondition": "MINT", "manualCondition": "ACCEPTABLE",
		"acquisitionMethod": "GIFT", "acquisitionSource": "朋友", "acquisitionDate": "2026-12-01T00:00:00Z",
		"useLocalCurrencyInput": false, "purchasePrice": "39.99", "selectedCurrency": "USD",
		"localizedPrice": "288.5", "additionalCosts": "12", "isSold": true, "soldDate": "2026-12-10T00:00:00Z",
		"soldPrice": "45", "soldSelectedCurrency": "USD", "soldLocalizedPrice": "320", "soldTo": "二手平台",
		"soldNotes": "九成新", "isLentOut": true, "lentToName": "小明", "lentDate": "2026-12-05T00:00:00Z",
		"collectorNotes": "收藏备注", "acquisitionNotes": "获取备注", "locationNotes": "书柜", "bonusNotes": "附原声",
	}
	for k, want := range checks {
		if p[k] != want {
			t.Errorf("%s = %#v, want %#v", k, p[k], want)
		}
	}
	bi, ok := p["bonusItems"].([]any)
	if !ok || len(bi) != 2 || bi[0] != "SOUNDTRACK" || bi[1] != "POSTER" {
		t.Errorf("bonusItems = %#v", p["bonusItems"])
	}
}

func TestConditionalFieldsCleared(t *testing.T) {
	d := map[string]any{
		"gameId": "1", "gameName": "X", "platform": "PS5", "purchasePrice": "10",
		"gameEdition": "STANDARD", "region": "HONG_KONG",
		"isSold": false, "soldDate": "2026-01-01", "soldPrice": "20", "soldTo": "A",
		"isLentOut": false, "lentToName": "B", "lentDate": "2026-01-02",
	}
	rec, err := normalizeFields(d)
	if err != nil {
		t.Fatal(err)
	}
	if rec.SoldDate != "" || rec.SoldPrice != "" || rec.SoldTo != "" || rec.LentToName != "" || rec.LentDate != "" {
		t.Fatalf("conditional fields not cleared: %+v", rec)
	}
}

func TestPlanPull(t *testing.T) {
	local := []Record{
		{ID: "l1", GameID: "1", GameName: "Alpha", Platform: "PS5", PurchasePrice: "100", GameEdition: "STANDARD", BonusItems: []string{}},
		{ID: "l2", GameID: "3", GameName: "LocalOnly", Platform: "PS5", PurchasePrice: "10"},
	}
	remote := []Record{
		{GameID: "1", GameName: "Alpha", Platform: "PS5", PurchasePrice: "120", GameEdition: "STANDARD", BonusItems: []string{}},
		{GameID: "2", GameName: "Beta", Platform: "PS4", PurchasePrice: "50", BonusItems: []string{}},
	}
	newRecs, items, added, updated, kept := planPull(local, remote)
	if added != 1 || updated != 1 || kept != 1 {
		t.Fatalf("counts added=%d updated=%d kept=%d", added, updated, kept)
	}
	if len(newRecs) != 3 || len(items) != 2 {
		t.Fatalf("newRecs=%d items=%d", len(newRecs), len(items))
	}
	if newRecs[0].ID != "l1" || newRecs[0].PurchasePrice != "120" {
		t.Fatalf("updated local record wrong: %+v", newRecs[0])
	}
	if newRecs[1].ID != "l2" || newRecs[1].GameName != "LocalOnly" {
		t.Fatalf("kept local record wrong: %+v", newRecs[1])
	}
	if newRecs[2].GameName != "Beta" || newRecs[2].ID == "" {
		t.Fatalf("added remote record wrong: %+v", newRecs[2])
	}
	// 再拉一次（本地已同步且无变化）应无新增无更新
	recs2, items2, added2, updated2, kept2 := planPull(newRecs, remote)
	if added2 != 0 || updated2 != 0 || len(items2) != 0 || len(recs2) != 3 {
		t.Fatalf("second pull counts added=%d updated=%d kept=%d items=%d", added2, updated2, kept2, len(items2))
	}
}

func TestPlanPullEmptyLocal(t *testing.T) {
	remote := []Record{
		{GameID: "1", GameName: "Alpha", Platform: "PS5", PurchasePrice: "100", BonusItems: []string{}},
		{GameID: "2", GameName: "Beta", Platform: "PS4", PurchasePrice: "50", BonusItems: []string{}},
	}
	newRecs, items, added, updated, kept := planPull(nil, remote)
	if added != 2 || updated != 0 || kept != 0 || len(newRecs) != 2 || len(items) != 2 {
		t.Fatalf("empty local pull: added=%d updated=%d kept=%d recs=%d items=%d", added, updated, kept, len(newRecs), len(items))
	}
}

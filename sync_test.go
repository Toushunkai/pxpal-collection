package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlanPush(t *testing.T) {
	local := []Record{
		// 已有远端 id，且本地改了名称、平台和价格
		{ID: "l1", PxPalID: "r1", GameID: "1", GameName: "Alpha Renamed", Platform: "PS5", PurchasePrice: "120"},
		// 旧数据没有远端 id：按游戏 ID + 平台匹配；日期格式不同不算修改
		{ID: "l2", GameID: "2", GameName: "Beta", Platform: "PS4", PurchasePrice: "50", AcquisitionDate: "2026-12-01"},
		// 本地新增
		{ID: "l3", GameID: "3", GameName: "Gamma", Platform: "PS5", PurchasePrice: "10"},
	}
	remote := []Record{
		{PxPalID: "r1", GameID: "1", GameName: "Alpha", Platform: "PS4", PurchasePrice: "100"},
		{PxPalID: "r2", GameID: "2", GameName: "Beta", Platform: "PS4", PurchasePrice: "50", AcquisitionDate: "2026-12-01T00:00:00.000Z"},
		{PxPalID: "r4", GameID: "4", GameName: "RemoteOnly", Platform: "PS5", PurchasePrice: "30"},
	}
	toAdd, toUpdate, existing, remoteOnly, matches := planPush(local, remote)
	if len(toAdd) != 1 || toAdd[0].Record.GameID != "3" {
		t.Fatalf("toAdd = %+v", toAdd)
	}
	if len(toUpdate) != 1 || toUpdate[0].LocalID != "l1" || toUpdate[0].RemoteID != "r1" {
		t.Fatalf("toUpdate = %+v", toUpdate)
	}
	if toUpdate[0].Record.GameName != "Alpha Renamed" || toUpdate[0].Record.Platform != "PS5" {
		t.Fatalf("update should carry local edits: %+v", toUpdate[0].Record)
	}
	if existing != 1 || remoteOnly != 1 {
		t.Fatalf("existing=%d remoteOnly=%d", existing, remoteOnly)
	}
	if len(matches) != 2 {
		t.Fatalf("matches = %+v", matches)
	}
	for _, m := range matches {
		if (m.LocalID == "l1" && m.RemoteID != "r1") || (m.LocalID == "l2" && m.RemoteID != "r2") {
			t.Fatalf("bad mapping: %+v", m)
		}
	}
}

func TestPlanPushDuplicateCopies(t *testing.T) {
	local := []Record{
		{ID: "l1", GameID: "9", GameName: "Dup", Platform: "PS5", PurchasePrice: "10"},
		{ID: "l2", GameID: "9", GameName: "Dup", Platform: "PS5", PurchasePrice: "20"},
	}
	remote := []Record{{PxPalID: "r1", GameID: "9", GameName: "Dup", Platform: "PS5", PurchasePrice: "10"}}
	toAdd, toUpdate, existing, remoteOnly, _ := planPush(local, remote)
	if len(toAdd) != 1 || len(toUpdate) != 0 || existing != 1 || remoteOnly != 0 {
		t.Fatalf("duplicate copies: add=%d update=%d existing=%d remoteOnly=%d", len(toAdd), len(toUpdate), existing, remoteOnly)
	}
}

func TestRecordsEqualDatesAndRemoteID(t *testing.T) {
	a := Record{ID: "local", PxPalID: "remote-a", AcquisitionDate: "2026-12-01", BonusItems: []string{}}
	b := Record{ID: "other", PxPalID: "remote-b", AcquisitionDate: "2026-12-01T00:00:00.000Z", BonusItems: []string{}}
	if !recordsEqual(a, b) {
		t.Fatal("date format and remote id should not count as a modification")
	}
	b.PurchasePrice = "100"
	if recordsEqual(a, b) {
		t.Fatal("price change should count as a modification")
	}
}

func TestLocalCurrencyLocalizedPriceIgnored(t *testing.T) {
	withMetaForTest(t)
	local := Record{
		ID: "l1", GameID: "1", GameName: "Alpha", Platform: "PS5",
		PurchasePrice: "230", PriceCurrency: "CNY", LocalizedPrice: "",
	}
	remote := Record{
		GameID: "1", GameName: "Alpha", Platform: "PS5",
		PurchasePrice: "230", PriceCurrency: "CNY", LocalizedPrice: "230",
	}
	if !recordsEqual(local, remote) {
		t.Fatal("CNY localizedPrice should be ignored when local currency is CNY")
	}
	if len(diffRecords(local, remote)) != 0 {
		t.Fatalf("CNY localizedPrice should not be listed: %+v", diffRecords(local, remote))
	}
	_, _, added, updated, kept := planPull([]Record{local}, []Record{remote})
	if added != 0 || updated != 0 || kept != 0 {
		t.Fatalf("CNY pull counts added=%d updated=%d kept=%d", added, updated, kept)
	}
	// 外币的本币价格仍然是真实字段，必须检测出差异
	localUSD := Record{
		ID: "l1", GameID: "1", GameName: "Alpha", Platform: "PS5",
		PurchasePrice: "100", PriceCurrency: "USD", LocalizedPrice: "",
	}
	remoteUSD := Record{
		GameID: "1", GameName: "Alpha", Platform: "PS5",
		PurchasePrice: "100", PriceCurrency: "USD", LocalizedPrice: "700",
	}
	if recordsEqual(localUSD, remoteUSD) {
		t.Fatal("foreign-currency localizedPrice should still be compared")
	}
	_, _, _, updated, _ = planPull([]Record{localUSD}, []Record{remoteUSD})
	if updated != 1 {
		t.Fatalf("foreign-currency pull updated=%d, want 1", updated)
	}
	rec, err := normalizeFields(map[string]any{
		"gameName": "Alpha", "platform": "PS5", "purchasePrice": "230", "priceCurrency": "CNY",
		"localizedPrice": "230", "isSold": true, "soldPrice": "300", "soldSelectedCurrency": "CNY", "soldLocalizedPrice": "300",
	})
	if err != nil {
		t.Fatal(err)
	}
	if rec.LocalizedPrice != "" || rec.SoldLocalizedPrice != "" {
		t.Fatalf("local-currency localized prices should be cleared: %+v", rec)
	}
}

func TestPickPxPalIDAndExtractRemoteID(t *testing.T) {
	m := map[string]any{"id": "r1", "gameName": "X"}
	if got := pickPxPalID(m); got != "r1" {
		t.Fatalf("pickPxPalID(id) = %q", got)
	}
	if got := pickPxPalID(map[string]any{"_id": "r2"}); got != "r2" {
		t.Fatalf("pickPxPalID(_id) = %q", got)
	}
	if got := pickPxPalID(map[string]any{"disk": map[string]any{"id": "r3"}}); got != "r3" {
		t.Fatalf("pickPxPalID(nested) = %q", got)
	}
	cases := map[string]string{
		`{"id":"r1"}`:                      "r1",
		`{"disk":{"id":"r2"}}`:             "r2",
		`{"data":{"record":{"_id":"r3"}}}`: "r3",
		`{"ok":true}`:                      "",
	}
	for body, want := range cases {
		if got := extractRemoteID([]byte(body)); got != want {
			t.Errorf("extractRemoteID(%s) = %q, want %q", body, got, want)
		}
	}
}

func TestUpdateRemoteDiskUsesPatch(t *testing.T) {
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		if r.Method == http.MethodPatch {
			// 首选 PATCH，应直接成功
		} else if r.Method != http.MethodPut {
			http.Error(w, "unexpected method", http.StatusBadRequest)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("bad request body: %v", err)
		}
		if body["gameName"] != "Alpha" || body["purchasePrice"] != "120" {
			t.Errorf("bad update payload: %+v", body)
		}
		if _, ok := body["pxpalId"]; ok {
			t.Errorf("pxpalId must not be sent to PxPal: %+v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	m := newSyncManager()
	st, _, err := m.updateRemoteDisk(srv.URL, "token", "abc 123", Record{GameID: "1", GameName: "Alpha", Platform: "PS5", PurchasePrice: "120"})
	if err != nil || st != http.StatusOK {
		t.Fatalf("update failed: status=%d err=%v", st, err)
	}
	if len(calls) != 1 || calls[0] != "PATCH /api/disks/abc 123" {
		t.Fatalf("calls = %v", calls)
	}
}

func TestUpdateRemoteDiskFallsBackToPut(t *testing.T) {
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method)
		if r.Method == http.MethodPatch {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if r.Method != http.MethodPut {
			http.Error(w, "unexpected method", http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"id":"r1"}`))
	}))
	defer srv.Close()
	m := newSyncManager()
	st, _, err := m.updateRemoteDisk(srv.URL, "token", "r1", Record{GameName: "Alpha", Platform: "PS5", PurchasePrice: "1"})
	if err != nil || st != http.StatusOK {
		t.Fatalf("fallback failed: status=%d err=%v", st, err)
	}
	if len(calls) != 2 || calls[0] != http.MethodPatch || calls[1] != http.MethodPut {
		t.Fatalf("calls = %v", calls)
	}
}

func TestStoreSetPxPalID(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pxpal-data.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := store.Add(map[string]any{"gameName": "Alpha", "platform": "PS5", "purchasePrice": "10"})
	if err != nil {
		t.Fatal(err)
	}
	ok, err := store.SetPxPalID(rec.ID, "remote-1")
	if !ok || err != nil {
		t.Fatalf("SetPxPalID ok=%v err=%v", ok, err)
	}
	// 在软件里编辑本地信息后，远端 id 映射不能丢失
	if _, err := store.Update(rec.ID, map[string]any{"gameName": "Alpha Edited", "platform": "PS5", "purchasePrice": "12"}); err != nil {
		t.Fatal(err)
	}
	reloaded, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	list := reloaded.List()
	if len(list) != 1 || list[0].PxPalID != "remote-1" || list[0].GameName != "Alpha Edited" {
		t.Fatalf("mapping not persisted: %+v", list)
	}
}

func TestPlanPushLegacyPlatformEdit(t *testing.T) {
	local := []Record{{ID: "l1", GameID: "5", GameName: "Alpha", Platform: "PS5", PurchasePrice: "100"}}
	remote := []Record{{PxPalID: "r1", GameID: "5", GameName: "Alpha", Platform: "PS4", PurchasePrice: "100"}}
	toAdd, toUpdate, existing, remoteOnly, _ := planPush(local, remote)
	if len(toAdd) != 0 || len(toUpdate) != 1 || toUpdate[0].RemoteID != "r1" || existing != 0 || remoteOnly != 0 {
		t.Fatalf("legacy platform edit: add=%d update=%+v existing=%d remoteOnly=%d", len(toAdd), toUpdate, existing, remoteOnly)
	}
}

func TestSyncPreviewAndApplyKeepsRemoteID(t *testing.T) {
	var updatedBody map[string]any
	var updateCalls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/session":
			_, _ = w.Write([]byte(`{"token":"test-token"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/avatar":
			http.NotFound(w, r)
		case r.Method == http.MethodGet && r.URL.Path == "/api/disks":
			_, _ = w.Write([]byte(`[{"id":"r1","gameId":"1","gameName":"Alpha","platform":"PS5","purchasePrice":"100"}]`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/disks/r1":
			updateCalls++
			if err := json.NewDecoder(r.Body).Decode(&updatedBody); err != nil {
				t.Errorf("bad update body: %v", err)
			}
			_, _ = w.Write([]byte(`{"id":"r1"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	dataPath := filepath.Join(dir, "pxpal-data.json")
	store, err := OpenStore(dataPath)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := store.Add(map[string]any{"gameId": "1", "gameName": "Alpha", "platform": "PS5", "purchasePrice": "100"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Update(rec.ID, map[string]any{"gameId": "1", "gameName": "Alpha", "platform": "PS5", "purchasePrice": "120"}); err != nil {
		t.Fatal(err)
	}
	app := &App{store: store, dataPath: dataPath, sync: newSyncManager()}

	previewReq := httptest.NewRequest(http.MethodPost, "/api/sync/preview", strings.NewReader(`{"baseUrl":"`+srv.URL+`","pin":"1234"}`))
	previewRec := httptest.NewRecorder()
	app.handleSyncPreview(previewRec, previewReq)
	if previewRec.Code != http.StatusOK {
		t.Fatalf("preview status=%d body=%s", previewRec.Code, previewRec.Body.String())
	}
	var preview map[string]any
	if err := json.Unmarshal(previewRec.Body.Bytes(), &preview); err != nil {
		t.Fatal(err)
	}
	if preview["toUpdateCount"].(float64) != 1 || preview["toAddCount"].(float64) != 0 {
		t.Fatalf("preview = %s", previewRec.Body.String())
	}
	updates, _ := preview["toUpdate"].([]any)
	if len(updates) != 1 {
		t.Fatalf("toUpdate = %#v", preview["toUpdate"])
	}
	first := updates[0].(map[string]any)
	changes, _ := first["changes"].([]any)
	if len(changes) != 1 {
		t.Fatalf("changes = %#v", first["changes"])
	}
	change := changes[0].(map[string]any)
	if change["field"] != "purchasePrice" || change["before"] != "100" || change["after"] != "120" {
		t.Fatalf("change = %#v", change)
	}

	applyReq := httptest.NewRequest(http.MethodPost, "/api/sync/apply", nil)
	applyRec := httptest.NewRecorder()
	app.handleSyncApply(applyRec, applyReq)
	if applyRec.Code != http.StatusOK {
		t.Fatalf("apply status=%d body=%s", applyRec.Code, applyRec.Body.String())
	}
	var applied map[string]any
	if err := json.Unmarshal(applyRec.Body.Bytes(), &applied); err != nil {
		t.Fatal(err)
	}
	if applied["updated"].(float64) != 1 || applied["added"].(float64) != 0 {
		t.Fatalf("apply = %s", applyRec.Body.String())
	}
	if updateCalls != 1 || updatedBody["purchasePrice"] != "120" {
		t.Fatalf("updateCalls=%d body=%+v", updateCalls, updatedBody)
	}
	if _, ok := updatedBody["pxpalId"]; ok {
		t.Fatalf("remote payload must not contain pxpalId: %+v", updatedBody)
	}
	list := store.List()
	if len(list) != 1 || list[0].PxPalID != "r1" {
		t.Fatalf("remote id not saved: %+v", list)
	}
}

func TestDiffRecords(t *testing.T) {
	withMetaForTest(t)
	before := Record{
		GameName: "Alpha", PurchasePrice: "100", BoxCondition: "GOOD",
		AcquisitionDate: "2026-12-01", BonusItems: []string{"POSTER"}, IsSold: false,
	}
	after := Record{
		GameName: "Alpha", PurchasePrice: "120", BoxCondition: "MINT",
		AcquisitionDate: "2026-12-01T00:00:00.000Z", BonusItems: []string{"POSTER", "SOUNDTRACK"}, IsSold: false,
	}
	changes := diffRecords(before, after)
	if len(changes) != 3 {
		t.Fatalf("changes = %+v", changes)
	}
	if changes[0].Field != "boxCondition" || changes[0].Label != "外盒成色" || changes[0].Before != "良好" || changes[0].After != "完美" {
		t.Fatalf("boxCondition change = %+v", changes[0])
	}
	if changes[1].Field != "purchasePrice" || changes[1].Before != "100" || changes[1].After != "120" {
		t.Fatalf("purchasePrice change = %+v", changes[1])
	}
	if changes[2].Field != "bonusItems" || changes[2].Before != "海报" || changes[2].After != "海报、原声 CD" {
		t.Fatalf("bonusItems change = %+v", changes[2])
	}
	if len(diffRecords(before, Record{GameName: "Alpha", PurchasePrice: "100", BoxCondition: "GOOD", AcquisitionDate: "2026-12-01T10:00:00Z", BonusItems: []string{"POSTER"}})) != 0 {
		t.Fatal("date format difference should not be listed")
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
	if len(items[0].Changes) != 1 || items[0].Changes[0].Field != "purchasePrice" || items[0].Changes[0].Before != "100" || items[0].Changes[0].After != "120" {
		t.Fatalf("pull change detail = %+v", items[0].Changes)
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

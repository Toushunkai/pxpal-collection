package main

import (
	"bytes"
	"crypto/rand"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Record 是一条游戏盘记录，字段对齐 PxPal 实体盘的收藏信息。
// 其中 gameId / gameName / gameIconUrl / platform / purchasePrice 是新增到 PxPal 的必需字段，
// 其余字段与 PxPal 网页端“添加实体盘”表单一致，用于补全本地详情与同步到 PxPal。
type Record struct {
	ID string `json:"id,omitempty"`
	// PxPalID 是对应远端 PxPal 实体盘的 id，仅用于双向同步定位；不会发送给 PxPal。
	PxPalID string `json:"pxpalId,omitempty"`
	// PxPalBaseURL 是对应 PxPal 服务的地址，用来避免把删除同步误用到另一个 PxPal 服务。
	// 仅保存在本机数据文件，不会发送给 PxPal，也不会随导入 / 导出迁移。
	PxPalBaseURL         string   `json:"pxpalBaseUrl,omitempty"`
	GameID               string   `json:"gameId"`
	GameName             string   `json:"gameName"`
	GameIconURL          string   `json:"gameIconUrl,omitempty"`
	CustomName           string   `json:"customName,omitempty"`
	Platform             string   `json:"platform"`
	GameEdition          string   `json:"gameEdition,omitempty"`
	OwnershipType        string   `json:"ownershipType,omitempty"`
	AcquisitionState     string   `json:"acquisitionState,omitempty"`
	Completeness         string   `json:"completeness,omitempty"`
	Region               string   `json:"region,omitempty"`
	DiscCondition        string   `json:"discCondition,omitempty"`
	BoxCondition         string   `json:"boxCondition,omitempty"`
	ManualCondition      string   `json:"manualCondition,omitempty"`
	AcquisitionMethod    string   `json:"acquisitionMethod,omitempty"`
	AcquisitionSource    string   `json:"acquisitionSource,omitempty"`
	AcquisitionDate      string   `json:"acquisitionDate,omitempty"`
	PriceCurrency        string   `json:"priceCurrency,omitempty"`
	PurchasePrice        string   `json:"purchasePrice"`
	LocalizedPrice       string   `json:"localizedPrice,omitempty"`
	AdditionalCosts      string   `json:"additionalCosts,omitempty"`
	IsSold               bool     `json:"isSold"`
	SoldDate             string   `json:"soldDate,omitempty"`
	SoldPrice            string   `json:"soldPrice,omitempty"`
	SoldSelectedCurrency string   `json:"soldSelectedCurrency,omitempty"`
	SoldLocalizedPrice   string   `json:"soldLocalizedPrice,omitempty"`
	SoldTo               string   `json:"soldTo,omitempty"`
	SoldNotes            string   `json:"soldNotes,omitempty"`
	IsLentOut            bool     `json:"isLentOut"`
	LentToName           string   `json:"lentToName,omitempty"`
	LentDate             string   `json:"lentDate,omitempty"`
	BonusItems           []string `json:"bonusItems"`
	BonusNotes           string   `json:"bonusNotes,omitempty"`
	CollectorNotes       string   `json:"collectorNotes,omitempty"`
	AcquisitionNotes     string   `json:"acquisitionNotes,omitempty"`
	LocationNotes        string   `json:"locationNotes,omitempty"`
}

// RecordView 在 Record 基础上附带展示用封面地址（优先使用内置缓存封面）。
type RecordView struct {
	Record
	Cover string `json:"cover"`
}

const dataFileVersion = 3

// pendingDelete 是一条已经在本软件删除、但还没确认同步到 PxPal 的远端删除操作。
// Record 保存删除前的快照，用于同步预览；RemoteID 是 PxPal 原记录 id。
type pendingDelete struct {
	Record    Record `json:"record"`
	RemoteID  string `json:"remoteId"`
	BaseURL   string `json:"baseUrl,omitempty"`
	DeletedAt string `json:"deletedAt,omitempty"`
}

type dataFile struct {
	Format         string          `json:"format"`
	Version        int             `json:"version"`
	UpdatedAt      string          `json:"updatedAt"`
	Records        []Record        `json:"records"`
	PendingDeletes []pendingDelete `json:"pendingDeletes,omitempty"`
}

// ValidationError 表示输入数据有问题（对外的 400 错误）。
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

func verr(format string, args ...any) error {
	return &ValidationError{Msg: fmt.Sprintf(format, args...)}
}

var priceRe = regexp.MustCompile(`^[+-]?(?:\d+(?:\.\d*)?|\.\d+)$`)

var errNotFound = errors.New("记录不存在")

const localCurrencyFallback = "CNY"

// ---------- 可选值默认（与 PxPal 网页端新增表单默认值一致） ----------

var enumDefaults = map[string]string{
	"gameEdition":       "STANDARD",
	"ownershipType":     "OWNED",
	"acquisitionState":  "USED",
	"completeness":      "CIB",
	"region":            "HONG_KONG",
	"discCondition":     "MINT",
	"boxCondition":      "MINT",
	"manualCondition":   "NA",
	"acquisitionMethod": "PURCHASE",
}

// ---------- meta 标签（用于 CSV 与前端服务） ----------

var (
	metaLabelsMu   sync.RWMutex
	metaLabels     = map[string]map[string]string{}
	metaCurrencies []string
	metaLocalCur   = localCurrencyFallback
)

func localCurrency() string {
	metaLabelsMu.RLock()
	defer metaLabelsMu.RUnlock()
	if metaLocalCur != "" {
		return metaLocalCur
	}
	return localCurrencyFallback
}

// setMetaLabels 解析 PxPal meta JSON（平台、地区、版本、成色、币种等可选值及中文标签）。
func setMetaLabels(raw []byte) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return
	}
	m, ok := v.(map[string]any)
	if !ok {
		return
	}
	labels := map[string]map[string]string{}
	for key, val := range m {
		list, ok := val.([]any)
		if !ok {
			continue
		}
		group := map[string]string{}
		for _, item := range list {
			im, ok := item.(map[string]any)
			if !ok {
				continue
			}
			value, _ := valueToString(im["value"])
			label, _ := valueToString(im["label"])
			if value == "" {
				continue
			}
			if _, hasFlag := im["flag"]; hasFlag {
				flag, _ := valueToString(im["flag"])
				if flag != "" {
					label = flag + " " + label
				}
			}
			group[value] = label
		}
		if len(group) > 0 {
			labels[key] = group
		}
	}
	currencies := make([]string, 0)
	if list, ok := m["currencies"].([]any); ok {
		for _, item := range list {
			if c, ok := valueToString(item); ok && strings.TrimSpace(c) != "" {
				currencies = append(currencies, strings.ToUpper(strings.TrimSpace(c)))
			}
		}
	}
	metaLabelsMu.Lock()
	metaLabels = labels
	metaCurrencies = currencies
	if s, ok := m["localCurrency"].(string); ok && strings.TrimSpace(s) != "" {
		metaLocalCur = strings.TrimSpace(s)
	}
	metaLabelsMu.Unlock()
}

func labelOf(group, value string) string {
	metaLabelsMu.RLock()
	defer metaLabelsMu.RUnlock()
	if g, ok := metaLabels[group]; ok {
		if l, ok := g[value]; ok && l != "" {
			return l
		}
	}
	return value
}

func metaHasValue(group, value string) bool {
	metaLabelsMu.RLock()
	defer metaLabelsMu.RUnlock()
	g, ok := metaLabels[group]
	if !ok {
		return false
	}
	_, ok = g[value]
	return ok
}

func currencyHasValue(value string) bool {
	value = strings.ToUpper(strings.TrimSpace(value))
	metaLabelsMu.RLock()
	defer metaLabelsMu.RUnlock()
	for _, c := range metaCurrencies {
		if strings.EqualFold(c, value) {
			return true
		}
	}
	return false
}

// ---------- 字段提取与校验 ----------

func valueToString(v any) (string, bool) {
	switch t := v.(type) {
	case string:
		return t, true
	case json.Number:
		return t.String(), true
	case float64:
		return fmt.Sprintf("%v", t), true
	case bool:
		return "", false
	default:
		return "", false
	}
}

func pickString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		if s, ok := valueToString(v); ok {
			s = strings.TrimSpace(s)
			if s != "" {
				return s
			}
		}
	}
	return ""
}

func pickBool(m map[string]any, keys ...string) bool {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		switch t := v.(type) {
		case bool:
			return t
		case string:
			s := strings.ToLower(strings.TrimSpace(t))
			if s == "true" || s == "1" || s == "yes" {
				return true
			}
		}
	}
	return false
}

func pickStringSlice(m map[string]any, key string) []string {
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	var out []string
	switch t := v.(type) {
	case []any:
		for _, x := range t {
			if s, ok := valueToString(x); ok {
				s = strings.TrimSpace(s)
				if s != "" {
					out = append(out, s)
				}
			}
		}
	case []string:
		for _, s := range t {
			s = strings.TrimSpace(s)
			if s != "" {
				out = append(out, s)
			}
		}
	case string:
		if s := strings.TrimSpace(t); s != "" {
			out = append(out, s)
		}
	}
	if out == nil {
		out = []string{}
	}
	return out
}

// normalizeFields 把新增 / 编辑提交的字段（或导入文件中的记录）规范化成 Record（不含 ID）。
// 兼容本软件旧版 5 字段导出、新版完整记录、以及 PxPal 原始 disks 记录。
func normalizeFields(m map[string]any) (Record, error) {
	name := pickString(m, "gameName", "displayName", "customName", "name")
	if name == "" {
		return Record{}, verr("缺少游戏名称（gameName）")
	}
	platform := pickString(m, "platform")
	if platform == "" {
		return Record{}, verr("缺少平台（platform）")
	}
	price := pickString(m, "purchasePrice")
	if price == "" {
		return Record{}, verr("缺少购买价格（purchasePrice）")
	}
	if !priceRe.MatchString(price) {
		return Record{}, verr("购买价格格式无效：%q", price)
	}
	rec := Record{
		GameID:               pickString(m, "gameId"),
		GameName:             name,
		GameIconURL:          pickString(m, "gameIconUrl", "coverUrl", "iconUrl"),
		CustomName:           pickString(m, "customName"),
		Platform:             platform,
		GameEdition:          pickString(m, "gameEdition"),
		OwnershipType:        pickString(m, "ownershipType"),
		AcquisitionState:     pickString(m, "acquisitionState"),
		Completeness:         pickString(m, "completeness"),
		Region:               pickString(m, "region"),
		DiscCondition:        pickString(m, "discCondition"),
		BoxCondition:         pickString(m, "boxCondition"),
		ManualCondition:      pickString(m, "manualCondition"),
		AcquisitionMethod:    pickString(m, "acquisitionMethod"),
		AcquisitionSource:    pickString(m, "acquisitionSource"),
		AcquisitionDate:      pickString(m, "acquisitionDate"),
		PriceCurrency:        pickString(m, "priceCurrency", "selectedCurrency"),
		PurchasePrice:        price,
		LocalizedPrice:       pickString(m, "localizedPrice"),
		AdditionalCosts:      pickString(m, "additionalCosts"),
		IsSold:               pickBool(m, "isSold"),
		SoldDate:             pickString(m, "soldDate"),
		SoldPrice:            pickString(m, "soldPrice"),
		SoldSelectedCurrency: pickString(m, "soldSelectedCurrency", "soldPriceCurrency"),
		SoldLocalizedPrice:   pickString(m, "soldLocalizedPrice"),
		SoldTo:               pickString(m, "soldTo"),
		SoldNotes:            pickString(m, "soldNotes"),
		IsLentOut:            pickBool(m, "isLentOut"),
		LentToName:           pickString(m, "lentToName"),
		LentDate:             pickString(m, "lentDate"),
		BonusItems:           pickStringSlice(m, "bonusItems"),
		BonusNotes:           pickString(m, "bonusNotes"),
		CollectorNotes:       pickString(m, "collectorNotes"),
		AcquisitionNotes:     pickString(m, "acquisitionNotes"),
		LocationNotes:        pickString(m, "locationNotes"),
	}
	applyDefaults(&rec)
	return rec, nil
}

func applyDefaults(rec *Record) bool {
	changed := false
	if rec.GameEdition == "" {
		rec.GameEdition = enumDefaults["gameEdition"]
		changed = true
	}
	if rec.OwnershipType == "" {
		rec.OwnershipType = enumDefaults["ownershipType"]
		changed = true
	}
	if rec.AcquisitionState == "" {
		rec.AcquisitionState = enumDefaults["acquisitionState"]
		changed = true
	}
	if rec.Completeness == "" {
		rec.Completeness = enumDefaults["completeness"]
		changed = true
	}
	if rec.Region == "" {
		rec.Region = enumDefaults["region"]
		changed = true
	}
	if rec.DiscCondition == "" {
		rec.DiscCondition = enumDefaults["discCondition"]
		changed = true
	}
	if rec.BoxCondition == "" {
		rec.BoxCondition = enumDefaults["boxCondition"]
		changed = true
	}
	if rec.ManualCondition == "" {
		rec.ManualCondition = enumDefaults["manualCondition"]
		changed = true
	}
	if rec.AcquisitionMethod == "" {
		rec.AcquisitionMethod = enumDefaults["acquisitionMethod"]
		changed = true
	}
	if rec.PriceCurrency == "" {
		rec.PriceCurrency = localCurrency()
		changed = true
	}
	// PxPal 对本币记录也会返回 localizedPrice（等于 purchasePrice），
	// 但本软件的“本币价格”只用于外币购买；本币时必须清空，避免同步时出现假差异。
	if strings.EqualFold(rec.PriceCurrency, localCurrency()) && rec.LocalizedPrice != "" {
		rec.LocalizedPrice = ""
		changed = true
	}
	if rec.AdditionalCosts == "" {
		rec.AdditionalCosts = "0"
		changed = true
	}
	if rec.BonusItems == nil {
		rec.BonusItems = []string{}
		changed = true
	}
	// 未售出时清空售出信息，未外借时清空外借信息（与前端表单的开关一致）
	if !rec.IsSold {
		if rec.SoldDate != "" || rec.SoldPrice != "" || rec.SoldSelectedCurrency != "" ||
			rec.SoldLocalizedPrice != "" || rec.SoldTo != "" || rec.SoldNotes != "" {
			rec.SoldDate = ""
			rec.SoldPrice = ""
			rec.SoldSelectedCurrency = ""
			rec.SoldLocalizedPrice = ""
			rec.SoldTo = ""
			rec.SoldNotes = ""
			changed = true
		}
	} else {
		soldCur := rec.SoldSelectedCurrency
		if soldCur == "" {
			soldCur = localCurrency()
		}
		if strings.EqualFold(soldCur, localCurrency()) && rec.SoldLocalizedPrice != "" {
			rec.SoldLocalizedPrice = ""
			changed = true
		}
	}
	if !rec.IsLentOut && (rec.LentToName != "" || rec.LentDate != "") {
		rec.LentToName = ""
		rec.LentDate = ""
		changed = true
	}
	return changed
}

// parseRecordsJSON 解析导入文件或本软件数据文件。
// 支持：纯数组、{records:[...]}、{disks:[...]}。
func parseRecordsJSON(data []byte, preservePxPalID bool) ([]Record, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, verr("文件内容为空")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, verr("不是有效的 JSON：%v", err)
	}
	var list []any
	switch t := v.(type) {
	case []any:
		list = t
	case map[string]any:
		if r, ok := t["records"].([]any); ok {
			list = r
		} else if d, ok := t["disks"].([]any); ok {
			list = d
		} else {
			return nil, verr("JSON 中没有找到 records 或 disks 数组")
		}
	default:
		return nil, verr("JSON 顶层应为数组，或包含 records / disks 数组的对象")
	}

	records := make([]Record, 0, len(list))
	seen := make(map[string]bool, len(list))
	for i, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			return nil, verr("第 %d 条记录不是对象", i+1)
		}
		rec, err := normalizeFields(m)
		if err != nil {
			return nil, verr("第 %d 条记录：%v", i+1, err)
		}
		if preservePxPalID {
			rec.PxPalID = strings.TrimSpace(pickString(m, "pxpalId"))
			rec.PxPalBaseURL = strings.TrimRight(strings.TrimSpace(pickString(m, "pxpalBaseUrl")), "/")
			// 本机数据文件中的内部 id 必须保持稳定，否则每次启动都会重写整个文件，
			// 也会让正在使用该 id 的本地操作失效。
			if id := strings.TrimSpace(pickString(m, "id")); id != "" && !seen[id] {
				seen[id] = true
				rec.ID = id
				records = append(records, rec)
				continue
			}
		}
		rec.ID = newUniqueRecordID(seen)
		records = append(records, rec)
	}
	return records, nil
}

func newRecordID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func newUniqueRecordID(seen map[string]bool) string {
	for {
		id := newRecordID()
		if !seen[id] {
			seen[id] = true
			return id
		}
	}
}

// ---------- 存储 ----------

type Store struct {
	mu      sync.RWMutex
	path    string
	records []Record
	pending []pendingDelete
}

// normalizePendingDeletes 整理待同步删除清单：补齐 / 去重，并按远端 id 只保留一条。
func normalizePendingDeletes(list []pendingDelete) []pendingDelete {
	out := make([]pendingDelete, 0, len(list))
	index := make(map[string]int, len(list))
	for _, p := range list {
		p.RemoteID = strings.TrimSpace(p.RemoteID)
		if p.RemoteID == "" {
			p.RemoteID = strings.TrimSpace(p.Record.PxPalID)
		}
		if p.RemoteID == "" {
			continue
		}
		p.BaseURL = strings.TrimRight(strings.TrimSpace(p.BaseURL), "/")
		p.DeletedAt = strings.TrimSpace(p.DeletedAt)
		p.Record.ID = ""
		p.Record.PxPalID = p.RemoteID
		p.Record.PxPalBaseURL = ""
		if i, ok := index[p.RemoteID]; ok {
			// 同一个远端记录只保留一条；地址明确的那条更有价值。
			if out[i].BaseURL == "" && p.BaseURL != "" {
				out[i] = p
			}
			continue
		}
		index[p.RemoteID] = len(out)
		out = append(out, p)
	}
	return out
}

func validateLoadedRecord(rec *Record) error {
	if strings.TrimSpace(rec.GameName) == "" {
		return verr("缺少游戏名称（gameName）")
	}
	if strings.TrimSpace(rec.Platform) == "" {
		return verr("缺少平台（platform）")
	}
	if strings.TrimSpace(rec.PurchasePrice) == "" {
		return verr("缺少购买价格（purchasePrice）")
	}
	if !priceRe.MatchString(rec.PurchasePrice) {
		return verr("购买价格格式无效：%q", rec.PurchasePrice)
	}
	return nil
}

// prepareLoadedRecords 直接处理当前数据文件中的记录：校验必填字段、补齐缺省值并保证
// 内部 id 唯一。返回值 dirty 表示需要写回文件；当前版本且数据未变化时可以直接跳过写盘。
func prepareLoadedRecords(records []Record) ([]Record, bool, error) {
	out := make([]Record, len(records))
	seen := make(map[string]bool, len(records))
	dirty := false
	for i := range records {
		rec := records[i]
		if err := validateLoadedRecord(&rec); err != nil {
			return nil, false, err
		}
		if id := strings.TrimSpace(rec.ID); id != rec.ID {
			rec.ID = id
			dirty = true
		}
		if rec.ID == "" || seen[rec.ID] {
			rec.ID = newUniqueRecordID(seen)
			dirty = true
		} else {
			seen[rec.ID] = true
		}
		if applyDefaults(&rec) {
			dirty = true
		}
		out[i] = rec
	}
	return out, dirty, nil
}

func OpenStore(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("无法创建数据目录：%w", err)
	}
	st := &Store{path: path}
	if b, err := os.ReadFile(path); err == nil {
		// 当前格式快速路径：直接按类型反序列化，保留内部 id；数据没有变化时不重写文件。
		// 旧格式、导入数组或损坏文件回退到通用解析并升级写回。
		var current dataFile
		if jerr := json.Unmarshal(b, &current); jerr == nil &&
			current.Format == "pxpal-local-data" && current.Version >= dataFileVersion {
			if recs, dirty, perr := prepareLoadedRecords(current.Records); perr == nil {
				st.records = recs
				st.pending = normalizePendingDeletes(current.PendingDeletes)
				if !dirty {
					return st, nil
				}
				if err := st.saveLocked(); err != nil {
					return nil, err
				}
				return st, nil
			}
		}
		recs, perr := parseRecordsJSON(b, true)
		if perr != nil {
			return nil, fmt.Errorf("数据文件 %s 解析失败：%w", path, perr)
		}
		st.records = recs
		var file dataFile
		if jerr := json.Unmarshal(b, &file); jerr == nil {
			st.pending = normalizePendingDeletes(file.PendingDeletes)
		}
		// 旧数据按 PxPal 默认值补齐缺省字段并更新数据文件版本。
		if err := st.saveLocked(); err != nil {
			return nil, err
		}
		return st, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("无法读取数据文件：%w", err)
	}
	// 首次运行：没有内置默认数据，从空收藏开始（可通过「同步」从 PxPal 拉取）
	st.records = []Record{}
	st.pending = []pendingDelete{}
	if err := st.saveLocked(); err != nil {
		return nil, err
	}
	return st, nil
}

func (s *Store) saveLocked() error {
	if s.records == nil {
		s.records = []Record{}
	}
	payload := dataFile{
		Format:         "pxpal-local-data",
		Version:        dataFileVersion,
		UpdatedAt:      time.Now().Format(time.RFC3339),
		Records:        s.records,
		PendingDeletes: s.pending,
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(payload); err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.tmp-%d", s.path, time.Now().UnixNano())
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("写入数据文件失败：%w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("保存数据文件失败：%w", err)
	}
	return nil
}

func (s *Store) List() []Record {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Record, len(s.records))
	copy(out, s.records)
	return out
}

func (s *Store) Add(fields map[string]any) (Record, error) {
	rec, err := normalizeFields(fields)
	if err != nil {
		return Record{}, err
	}
	rec.ID = newRecordID()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, rec)
	if err := s.saveLocked(); err != nil {
		s.records = s.records[:len(s.records)-1]
		return Record{}, err
	}
	return rec, nil
}

func (s *Store) Update(id string, fields map[string]any) (Record, error) {
	rec, err := normalizeFields(fields)
	if err != nil {
		return Record{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := -1
	for i, r := range s.records {
		if r.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return Record{}, errNotFound
	}
	rec.ID = id
	old := s.records[idx]
	rec.PxPalID = old.PxPalID           // 编辑本地信息时保留与 PxPal 远端记录的对应关系
	rec.PxPalBaseURL = old.PxPalBaseURL // 以及所属 PxPal 地址，供删除同步判断
	s.records[idx] = rec
	if err := s.saveLocked(); err != nil {
		s.records[idx] = old
		return Record{}, err
	}
	return rec, nil
}

// PxPalBaseURL 或 remoteID 为空表示保持 / 不记录对应字段；写盘失败会回滚并返回错误。
// 找到本地记录时，也会取消该远端 id 之前残留的待同步删除。
func (s *Store) SetPxPalLink(localID, remoteID, baseURL string) (bool, error) {
	remoteID = strings.TrimSpace(remoteID)
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if strings.TrimSpace(localID) == "" || remoteID == "" {
		return false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := -1
	for i, r := range s.records {
		if r.ID == localID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false, nil
	}
	old := s.records[idx]
	oldPending := append([]pendingDelete(nil), s.pending...)
	changed := false
	if s.records[idx].PxPalID != remoteID {
		s.records[idx].PxPalID = remoteID
		changed = true
	}
	if baseURL != "" && s.records[idx].PxPalBaseURL != baseURL {
		s.records[idx].PxPalBaseURL = baseURL
		changed = true
	}
	// 本地记录重新存在时，以本地记录为准，取消同一远端 id 的待删除操作。
	if len(s.pending) > 0 {
		filtered := make([]pendingDelete, 0, len(s.pending))
		for _, p := range s.pending {
			if p.RemoteID != remoteID {
				filtered = append(filtered, p)
			}
		}
		if len(filtered) != len(s.pending) {
			s.pending = filtered
			changed = true
		}
	}
	if !changed {
		return true, nil
	}
	if err := s.saveLocked(); err != nil {
		s.records[idx] = old
		s.pending = oldPending
		return false, err
	}
	return true, nil
}

// SetPxPalID 记录本地记录对应的 PxPal 远端 id，保留已有 PxPal 地址。
func (s *Store) SetPxPalID(localID, remoteID string) (bool, error) {
	return s.SetPxPalLink(localID, remoteID, "")
}

// PendingDeletes 返回待同步删除清单的副本。
func (s *Store) PendingDeletes() []pendingDelete {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]pendingDelete, len(s.pending))
	copy(out, s.pending)
	return out
}

// RemovePendingDeletes 在远端删除成功后移除对应待删除项；key 为远端记录 id。
func (s *Store) RemovePendingDeletes(remoteIDs []string) error {
	if len(remoteIDs) == 0 {
		return nil
	}
	remove := make(map[string]bool, len(remoteIDs))
	for _, id := range remoteIDs {
		if id = strings.TrimSpace(id); id != "" {
			remove[id] = true
		}
	}
	if len(remove) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next := make([]pendingDelete, 0, len(s.pending))
	for _, p := range s.pending {
		if !remove[p.RemoteID] {
			next = append(next, p)
		}
	}
	if len(next) == len(s.pending) {
		return nil
	}
	old := s.pending
	s.pending = next
	if err := s.saveLocked(); err != nil {
		s.pending = old
		return err
	}
	return nil
}

// Delete 从本地移除记录；若该记录已关联 PxPal，则同时排队一条待确认的远端删除操作。
func (s *Store) Delete(id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := -1
	for i, r := range s.records {
		if r.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false, errNotFound
	}
	oldRecords := append([]Record(nil), s.records...)
	oldPending := append([]pendingDelete(nil), s.pending...)
	s.records = append(s.records[:idx], s.records[idx+1:]...)
	rec := oldRecords[idx]
	queued := false
	if remoteID := strings.TrimSpace(rec.PxPalID); remoteID != "" {
		snapshot := rec
		snapshot.ID = ""
		snapshot.PxPalBaseURL = ""
		tomb := pendingDelete{
			Record:    snapshot,
			RemoteID:  remoteID,
			BaseURL:   strings.TrimRight(strings.TrimSpace(rec.PxPalBaseURL), "/"),
			DeletedAt: time.Now().Format(time.RFC3339),
		}
		// 同一远端记录只保留一条；保留已有且更明确的地址。
		replaced := false
		for i := range s.pending {
			if s.pending[i].RemoteID != remoteID {
				continue
			}
			// 已有地址时不要被空地址覆盖；地址相同则可刷新快照。
			if s.pending[i].BaseURL == "" && tomb.BaseURL != "" {
				s.pending[i] = tomb
			} else if s.pending[i].BaseURL == tomb.BaseURL {
				s.pending[i] = tomb
			}
			replaced = true
			break
		}
		if !replaced {
			s.pending = append(s.pending, tomb)
		}
		queued = true
	}
	if err := s.saveLocked(); err != nil {
		s.records = oldRecords
		s.pending = oldPending
		return false, err
	}
	return queued, nil
}

// Import 用导入文件的内容整体替换当前数据，替换前自动备份。
func (s *Store) Import(data []byte) (int, string, error) {
	recs, err := parseRecordsJSON(data, false)
	if err != nil {
		return 0, "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	backupName := s.backupLocked()
	old := s.records
	s.records = recs
	if err := s.saveLocked(); err != nil {
		s.records = old
		return 0, "", err
	}
	return len(recs), backupName, nil
}

// ReplaceAll 用给定记录整体替换当前数据，保留待同步删除清单，替换前自动备份。
func (s *Store) ReplaceAll(records []Record) error {
	if records == nil {
		records = []Record{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.replaceAllLocked(records, s.pending)
}

// ReplaceAllWithPending 同时替换记录和待同步删除清单（用于从 PxPal 拉取时清理已完成 / 仍待推送的删除）。
func (s *Store) ReplaceAllWithPending(records []Record, pending []pendingDelete) error {
	if records == nil {
		records = []Record{}
	}
	pending = normalizePendingDeletes(pending)
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.replaceAllLocked(records, pending)
}

func (s *Store) replaceAllLocked(records []Record, pending []pendingDelete) error {
	s.backupLocked()
	oldRecords, oldPending := s.records, s.pending
	s.records = records
	s.pending = pending
	if err := s.saveLocked(); err != nil {
		s.records = oldRecords
		s.pending = oldPending
		return err
	}
	return nil
}

// backupLocked 把当前数据备份到数据文件同目录的 backups/ 下，最多保留 20 份。
func (s *Store) backupLocked() string {
	dir := filepath.Join(filepath.Dir(s.path), "backups")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ""
	}
	name := "pre-import-" + time.Now().Format("20060102-150405") + "-" + fmt.Sprintf("%03d", time.Now().Nanosecond()/1e6) + ".json"
	payload := dataFile{
		Format:         "pxpal-local-backup",
		Version:        dataFileVersion,
		UpdatedAt:      time.Now().Format(time.RFC3339),
		Records:        s.records,
		PendingDeletes: s.pending,
	}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return ""
	}
	full := filepath.Join(dir, name)
	if err := os.WriteFile(full, b, 0o644); err != nil {
		return ""
	}
	// 清理旧备份
	entries, err := os.ReadDir(dir)
	if err == nil {
		var names []string
		for _, e := range entries {
			if !e.IsDir() && strings.HasPrefix(e.Name(), "pre-import-") && strings.HasSuffix(e.Name(), ".json") {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for len(names) > 20 {
			_ = os.Remove(filepath.Join(dir, names[0]))
			names = names[1:]
		}
	}
	return name
}

// ---------- 成本计算（供 CSV 导出使用，与前端逻辑一致） ----------

func num(v string) (float64, bool) {
	s := strings.TrimSpace(v)
	if s == "" || !priceRe.MatchString(s) {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return f, true
}

func fmtMoney(n float64) string {
	r := float64(int64(n*100+sign(n)*0.5)) / 100
	if r == 0 {
		return "0"
	}
	return strconv.FormatFloat(r, 'f', -1, 64)
}

func sign(n float64) float64 {
	if n < 0 {
		return -1
	}
	return 1
}

func purchaseLocal(rec Record) (float64, bool) {
	cur := strings.TrimSpace(rec.PriceCurrency)
	if cur == "" {
		cur = localCurrency()
	}
	if strings.EqualFold(cur, localCurrency()) {
		return num(rec.PurchasePrice)
	}
	if v, ok := num(rec.LocalizedPrice); ok {
		return v, true
	}
	return 0, false
}

func totalCost(rec Record) (float64, bool) {
	p, ok := purchaseLocal(rec)
	if !ok {
		return 0, false
	}
	add, _ := num(rec.AdditionalCosts)
	return p + add, true
}

func soldLocal(rec Record) (float64, bool) {
	cur := strings.TrimSpace(rec.SoldSelectedCurrency)
	if cur == "" {
		cur = strings.TrimSpace(rec.PriceCurrency)
	}
	if cur == "" || strings.EqualFold(cur, localCurrency()) {
		return num(rec.SoldPrice)
	}
	return num(rec.SoldLocalizedPrice)
}

func netCost(rec Record) (float64, bool) {
	t, ok := totalCost(rec)
	if !ok {
		return 0, false
	}
	if !rec.IsSold {
		return t, true
	}
	if s, ok := soldLocal(rec); ok {
		return t - s, true
	}
	return t, true
}

// ---------- 导出 ----------

type exportFile struct {
	Title          string   `json:"title"`
	Description    string   `json:"description"`
	Format         string   `json:"format"`
	Version        int      `json:"version"`
	ExportedAt     string   `json:"exportedAt"`
	Count          int      `json:"count"`
	RequiredFields []string `json:"requiredFields"`
	Records        []Record `json:"records"`
}

func (s *Store) ExportJSON() ([]byte, error) {
	recs := s.List()
	out := exportFile{
		Title:          "PxPal 实体盘收藏数据",
		Description:    "包含 PxPal 新增必需字段与完整收藏信息（平台、版本、地区、成色、购入信息、售出/外借、特典、备注等），可在本软件中重新导入。",
		Format:         "pxpal-records",
		Version:        2,
		ExportedAt:     time.Now().Format(time.RFC3339),
		Count:          len(recs),
		RequiredFields: []string{"gameId", "gameName", "gameIconUrl", "platform", "purchasePrice"},
		Records:        make([]Record, 0, len(recs)),
	}
	for _, r := range recs {
		r.ID = ""           // 导出不含内部 id
		r.PxPalID = ""      // 远端映射只保存在本机数据文件，不随导入导出迁移
		r.PxPalBaseURL = "" // 所属 PxPal 地址同样只保存在本机
		out.Records = append(out.Records, r)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *Store) ExportCSV() ([]byte, error) {
	recs := s.List()
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM，Excel 直接打开不乱码
	w := csv.NewWriter(&buf)
	w.UseCRLF = true
	header := []string{
		"游戏ID", "游戏名", "自定义名称", "平台", "版本", "地区", "所有权", "获取状态", "完整度",
		"光盘成色", "外盒成色", "说明书成色", "获取方式", "获取来源", "购入日期",
		"购入价格", "币种", "本币价格", "附加费用", "总成本(CNY)", "净成本(CNY)",
		"是否售出", "售出日期", "售出价格", "售出币种", "售出本币价格", "售给", "售出备注",
		"是否外借", "借给", "借出日期", "外置特典", "特典备注", "收藏备注", "获取备注", "位置备注", "封面URL",
	}
	if err := w.Write(header); err != nil {
		return nil, err
	}
	yesNo := func(b bool) string {
		if b {
			return "是"
		}
		return "否"
	}
	for _, r := range recs {
		bonus := make([]string, 0, len(r.BonusItems))
		for _, b := range r.BonusItems {
			bonus = append(bonus, labelOf("bonusItems", b))
		}
		totalStr, netStr := "", ""
		if v, ok := totalCost(r); ok {
			totalStr = fmtMoney(v)
		}
		if v, ok := netCost(r); ok {
			netStr = fmtMoney(v)
		}
		row := []string{
			r.GameID, r.GameName, r.CustomName,
			labelOf("platforms", r.Platform), labelOf("editions", r.GameEdition), labelOf("regions", r.Region),
			labelOf("ownershipTypes", r.OwnershipType), labelOf("acquisitionStates", r.AcquisitionState),
			labelOf("completeness", r.Completeness),
			labelOf("conditions", r.DiscCondition), labelOf("conditions", r.BoxCondition), labelOf("conditions", r.ManualCondition),
			labelOf("acquisitionMethods", r.AcquisitionMethod), r.AcquisitionSource, r.AcquisitionDate,
			r.PurchasePrice, r.PriceCurrency, r.LocalizedPrice, r.AdditionalCosts, totalStr, netStr,
			yesNo(r.IsSold), r.SoldDate, r.SoldPrice, r.SoldSelectedCurrency, r.SoldLocalizedPrice, r.SoldTo, r.SoldNotes,
			yesNo(r.IsLentOut), r.LentToName, r.LentDate, strings.Join(bonus, " / "), r.BonusNotes,
			r.CollectorNotes, r.AcquisitionNotes, r.LocationNotes, r.GameIconURL,
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

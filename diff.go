package main

import "strings"

// fieldChange 是一条记录中某个字段的修改，Before/After 已是用于界面展示的文本。
type fieldChange struct {
	Field  string `json:"field"`
	Label  string `json:"label"`
	Before string `json:"before"`
	After  string `json:"after"`
}

type fieldSpec struct {
	key   string
	label string
	group string // 对应 meta.json 的可选值分组；为空表示直接展示原值
	get   func(Record) string
}

var syncFieldSpecs = []fieldSpec{
	{"gameName", "游戏名称", "", func(r Record) string { return r.GameName }},
	{"gameId", "游戏 ID", "", func(r Record) string { return r.GameID }},
	{"platform", "平台", "platforms", func(r Record) string { return r.Platform }},
	{"customName", "自定义名称", "", func(r Record) string { return r.CustomName }},
	{"gameIconUrl", "封面地址", "", func(r Record) string { return r.GameIconURL }},
	{"gameEdition", "版本", "editions", func(r Record) string { return r.GameEdition }},
	{"region", "地区", "regions", func(r Record) string { return r.Region }},
	{"ownershipType", "所有权", "ownershipTypes", func(r Record) string { return r.OwnershipType }},
	{"acquisitionState", "获取状态", "acquisitionStates", func(r Record) string { return r.AcquisitionState }},
	{"completeness", "完整度", "completeness", func(r Record) string { return r.Completeness }},
	{"discCondition", "光盘成色", "conditions", func(r Record) string { return r.DiscCondition }},
	{"boxCondition", "外盒成色", "conditions", func(r Record) string { return r.BoxCondition }},
	{"manualCondition", "说明书成色", "conditions", func(r Record) string { return r.ManualCondition }},
	{"acquisitionMethod", "获取方式", "acquisitionMethods", func(r Record) string { return r.AcquisitionMethod }},
	{"acquisitionSource", "获取来源", "", func(r Record) string { return r.AcquisitionSource }},
	{"acquisitionDate", "购入日期", "", func(r Record) string { return dateOnly(r.AcquisitionDate) }},
	{"priceCurrency", "币种", "", func(r Record) string { return r.PriceCurrency }},
	{"purchasePrice", "购入价格", "", func(r Record) string { return r.PurchasePrice }},
	{"localizedPrice", "本币价格", "", func(r Record) string {
		if strings.EqualFold(strings.TrimSpace(r.PriceCurrency), localCurrency()) {
			return ""
		}
		return r.LocalizedPrice
	}},
	{"additionalCosts", "附加费用", "", func(r Record) string { return r.AdditionalCosts }},
	{"isSold", "是否售出", "", func(r Record) string { return boolText(r.IsSold) }},
	{"soldDate", "售出日期", "", func(r Record) string { return dateOnly(r.SoldDate) }},
	{"soldPrice", "售出价格", "", func(r Record) string { return r.SoldPrice }},
	{"soldSelectedCurrency", "售出币种", "", func(r Record) string { return r.SoldSelectedCurrency }},
	{"soldLocalizedPrice", "售出本币价格", "", func(r Record) string {
		cur := strings.TrimSpace(r.SoldSelectedCurrency)
		if cur == "" {
			cur = localCurrency()
		}
		if !r.IsSold || strings.EqualFold(cur, localCurrency()) {
			return ""
		}
		return r.SoldLocalizedPrice
	}},
	{"soldTo", "售给", "", func(r Record) string { return r.SoldTo }},
	{"soldNotes", "售出备注", "", func(r Record) string { return r.SoldNotes }},
	{"isLentOut", "是否外借", "", func(r Record) string { return boolText(r.IsLentOut) }},
	{"lentToName", "借给", "", func(r Record) string { return r.LentToName }},
	{"lentDate", "借出日期", "", func(r Record) string { return dateOnly(r.LentDate) }},
	{"bonusItems", "外置特典", "bonusItems", func(r Record) string { return strings.Join(r.BonusItems, "\x1f") }},
	{"bonusNotes", "特典备注", "", func(r Record) string { return r.BonusNotes }},
	{"collectorNotes", "收藏备注", "", func(r Record) string { return r.CollectorNotes }},
	{"acquisitionNotes", "获取备注", "", func(r Record) string { return r.AcquisitionNotes }},
	{"locationNotes", "存放位置", "", func(r Record) string { return r.LocationNotes }},
}

func boolText(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func displayFieldValue(sp fieldSpec, raw string) string {
	raw = strings.TrimSpace(raw)
	if sp.key == "bonusItems" {
		if raw == "" {
			return "无"
		}
		parts := strings.Split(raw, "\x1f")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				out = append(out, labelOf(sp.group, p))
			}
		}
		if len(out) == 0 {
			return "无"
		}
		return strings.Join(out, "、")
	}
	if raw == "" {
		return "未填写"
	}
	if sp.key == "isSold" || sp.key == "isLentOut" {
		if raw == "true" {
			return "是"
		}
		return "否"
	}
	if sp.group != "" {
		return labelOf(sp.group, raw)
	}
	return raw
}

// diffRecords 逐字段比较两条记录，返回所有发生变化的字段（按表单顺序）。
func diffRecords(before, after Record) []fieldChange {
	out := make([]fieldChange, 0)
	for _, sp := range syncFieldSpecs {
		b := strings.TrimSpace(sp.get(before))
		a := strings.TrimSpace(sp.get(after))
		if b == a {
			continue
		}
		out = append(out, fieldChange{
			Field:  sp.key,
			Label:  sp.label,
			Before: displayFieldValue(sp, b),
			After:  displayFieldValue(sp, a),
		})
	}
	return out
}

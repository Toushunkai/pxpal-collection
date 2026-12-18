package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// syncManager 负责把本地新增的记录增量写入远端 PxPal（服务端代理，避免浏览器跨域）。
type syncManager struct {
	mu      sync.Mutex
	client  *http.Client
	session *syncSession
	pull    *pullSession
	auth    *remoteAuth
}

type pullSession struct {
	BaseURL   string
	Token     string
	Records   []Record
	Added     int
	Updated   int
	Kept      int
	CreatedAt time.Time
}

// remoteAuth 是当前与 PxPal 的登录会话（供同步与游戏库搜索共用）。
type remoteAuth struct {
	BaseURL string
	Token   string
	At      time.Time
}

// syncItem 是一条待写入 PxPal 的操作（新增或更新一条已有记录）。
type syncItem struct {
	Action   string // add | update
	LocalID  string
	RemoteID string
	Record   Record
	Changes  []fieldChange
}

// syncMapping 记录本地记录与 PxPal 远端记录 id 的对应关系。
type syncMapping struct {
	LocalID  string
	RemoteID string
}

type syncSession struct {
	BaseURL   string
	Token     string
	Plan      []syncItem
	Matches   []syncMapping
	CreatedAt time.Time
}

func newSyncManager() *syncManager {
	return &syncManager{client: &http.Client{Timeout: 25 * time.Second}}
}

func (m *syncManager) setSession(s *syncSession) {
	m.mu.Lock()
	m.session = s
	m.mu.Unlock()
}

func (m *syncManager) getSession() *syncSession {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.session
}

func (m *syncManager) clearSession() {
	m.mu.Lock()
	m.session = nil
	m.mu.Unlock()
}

func (m *syncManager) setPullSession(s *pullSession) {
	m.mu.Lock()
	m.pull = s
	m.mu.Unlock()
}

func (m *syncManager) getPullSession() *pullSession {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.pull
}

func (m *syncManager) clearPullSession() {
	m.mu.Lock()
	m.pull = nil
	m.mu.Unlock()
}

func (m *syncManager) setAuth(baseURL, token string) {
	m.mu.Lock()
	m.auth = &remoteAuth{BaseURL: baseURL, Token: token, At: time.Now()}
	m.mu.Unlock()
}

func (m *syncManager) getAuth() *remoteAuth {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.auth
}

func (m *syncManager) clearAuth() {
	m.mu.Lock()
	m.auth = nil
	m.mu.Unlock()
}

func normalizeBaseURL(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", verr("请填写 PxPal 地址")
	}
	if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return "", verr("PxPal 地址格式不正确")
	}
	return strings.TrimRight(s, "/"), nil
}

func (m *syncManager) call(method, fullURL, token string, body any) (int, []byte, error) {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, fullURL, rdr)
	if err != nil {
		return 0, nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := m.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, b, nil
}

// fetchAvatar 从 PxPal 读取当前 PSN 用户头像（/api/avatar），由本地服务代理避免浏览器跨域。
func (m *syncManager) fetchAvatar(baseURL, token string) ([]byte, error) {
	st, b, err := m.call(http.MethodGet, baseURL+"/api/avatar", token, nil)
	if err != nil {
		return nil, err
	}
	if st < 200 || st >= 300 {
		return nil, fmt.Errorf("PxPal 头像返回 HTTP %d", st)
	}
	return b, nil
}

func remoteErrMessage(status int, body []byte) string {
	var j struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &j) == nil && j.Error != "" {
		return j.Error
	}
	if status == http.StatusUnauthorized {
		return "登录已失效"
	}
	return fmt.Sprintf("HTTP %d", status)
}

func (m *syncManager) login(baseURL, pin string) (string, error) {
	st, b, err := m.call(http.MethodPost, baseURL+"/api/session", "", map[string]string{"pin": pin})
	if err != nil {
		return "", verr("无法连接 PxPal（%v），请检查地址和网络", err)
	}
	if st == http.StatusUnauthorized {
		return "", verr("PIN 不正确，请检查 PxPal 登录 PIN")
	}
	if st < 200 || st >= 300 {
		return "", verr("PxPal 登录失败：%s", remoteErrMessage(st, b))
	}
	var j struct {
		Token string `json:"token"`
	}
	if json.Unmarshal(b, &j) != nil || j.Token == "" {
		return "", verr("PxPal 返回了无法识别的登录结果")
	}
	return j.Token, nil
}

// pickPxPalID 从 PxPal 原始实体盘对象中读取远端 id。
// PxPal 不同版本可能使用 id / _id / diskId，统一兼容。
func pickPxPalID(m map[string]any) string {
	if id := pickString(m, "id", "_id", "diskId", "pxpalId"); id != "" {
		return id
	}
	if disk, ok := m["disk"].(map[string]any); ok {
		return pickString(disk, "id", "_id", "diskId", "pxpalId")
	}
	return ""
}

// nilIfEmpty 把空字符串转成 nil（PxPal 接口用 null 表示未填写）。
func nilIfEmpty(s string) any {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return s
}

func orDefault(s, def string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	return s
}

// isoDateOrNil 把 YYYY-MM-DD 转成 PxPal 使用的 ISO 时间；已是 ISO 的原样返回。
func isoDateOrNil(s string) any {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if len(s) == 10 && s[4] == '-' && s[7] == '-' {
		return s + "T00:00:00Z"
	}
	return s
}

// buildRemoteAddPayload 把本地完整字段转换为 PxPal“添加实体盘”的 POST 请求体。
// 缺失的枚举字段按 PxPal 网页端默认值补齐；日期转为 ISO；可选项留空时发送 null。
func buildRemoteAddPayload(rec Record) map[string]any {
	local := localCurrency()
	cur := strings.TrimSpace(rec.PriceCurrency)
	if cur == "" {
		cur = local
	}
	useLocal := strings.EqualFold(cur, local)
	localized := ""
	if !useLocal {
		localized = strings.TrimSpace(rec.LocalizedPrice)
	}

	var soldDate, soldPrice, soldLocalized, soldTo, soldNotes any
	soldCur := strings.TrimSpace(rec.SoldSelectedCurrency)
	if rec.IsSold {
		if soldCur == "" {
			soldCur = local
		}
		soldDate = isoDateOrNil(rec.SoldDate)
		soldPrice = nilIfEmpty(rec.SoldPrice)
		if strings.EqualFold(soldCur, local) {
			soldLocalized = soldPrice
		} else {
			soldLocalized = nilIfEmpty(rec.SoldLocalizedPrice)
		}
		soldTo = nilIfEmpty(rec.SoldTo)
		soldNotes = nilIfEmpty(rec.SoldNotes)
	}
	var lentTo, lentDate any
	if rec.IsLentOut {
		lentTo = nilIfEmpty(rec.LentToName)
		lentDate = isoDateOrNil(rec.LentDate)
	}
	bonus := make([]any, 0, len(rec.BonusItems))
	for _, b := range rec.BonusItems {
		if strings.TrimSpace(b) != "" {
			bonus = append(bonus, b)
		}
	}

	p := map[string]any{
		"gameId":                strings.TrimSpace(rec.GameID),
		"gameName":              strings.TrimSpace(rec.GameName),
		"gameIconUrl":           nilIfEmpty(rec.GameIconURL),
		"customName":            nilIfEmpty(rec.CustomName),
		"platform":              strings.TrimSpace(rec.Platform),
		"gameEdition":           orDefault(rec.GameEdition, enumDefaults["gameEdition"]),
		"ownershipType":         orDefault(rec.OwnershipType, enumDefaults["ownershipType"]),
		"acquisitionState":      orDefault(rec.AcquisitionState, enumDefaults["acquisitionState"]),
		"completeness":          orDefault(rec.Completeness, enumDefaults["completeness"]),
		"region":                orDefault(rec.Region, enumDefaults["region"]),
		"discCondition":         orDefault(rec.DiscCondition, enumDefaults["discCondition"]),
		"boxCondition":          orDefault(rec.BoxCondition, enumDefaults["boxCondition"]),
		"manualCondition":       orDefault(rec.ManualCondition, enumDefaults["manualCondition"]),
		"isLentOut":             rec.IsLentOut,
		"lentToName":            lentTo,
		"lentDate":              lentDate,
		"acquisitionMethod":     orDefault(rec.AcquisitionMethod, enumDefaults["acquisitionMethod"]),
		"acquisitionSource":     nilIfEmpty(rec.AcquisitionSource),
		"acquisitionDate":       isoDateOrNil(rec.AcquisitionDate),
		"useLocalCurrencyInput": useLocal,
		"purchasePrice":         strings.TrimSpace(rec.PurchasePrice),
		"selectedCurrency":      cur,
		"localizedPrice":        localized,
		"additionalCosts":       orDefault(rec.AdditionalCosts, "0"),
		"isSold":                rec.IsSold,
		"soldDate":              soldDate,
		"soldPrice":             soldPrice,
		"soldSelectedCurrency":  orDefault(soldCur, local),
		"soldLocalizedPrice":    soldLocalized,
		"soldTo":                soldTo,
		"soldNotes":             soldNotes,
		"storageLocationId":     nil,
		"collectorNotes":        nilIfEmpty(rec.CollectorNotes),
		"acquisitionNotes":      nilIfEmpty(rec.AcquisitionNotes),
		"locationNotes":         nilIfEmpty(rec.LocationNotes),
		"bonusItems":            bonus,
		"bonusNotes":            nilIfEmpty(rec.BonusNotes),
	}
	return p
}

// fetchDiskRecords 读取远端 PxPal 的完整收藏记录（用于“从 PxPal 同步到本软件”）。
func (m *syncManager) fetchDiskRecords(baseURL, token string) ([]Record, error) {
	st, b, err := m.call(http.MethodGet, baseURL+"/api/disks", token, nil)
	if err != nil {
		return nil, verr("无法读取 PxPal 收藏列表（%v）", err)
	}
	if st == http.StatusUnauthorized {
		return nil, verr("PxPal 登录已失效，请重新填写 PIN")
	}
	if st < 200 || st >= 300 {
		return nil, verr("读取 PxPal 收藏失败：%s", remoteErrMessage(st, b))
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, verr("PxPal 返回的收藏列表格式异常")
	}
	list, ok := v.([]any)
	if !ok {
		return nil, verr("PxPal 返回的收藏列表格式异常")
	}
	out := make([]Record, 0, len(list))
	for i, it := range list {
		mm, ok := it.(map[string]any)
		if !ok {
			continue
		}
		rec, err := normalizeFields(mm)
		if err != nil {
			return nil, verr("PxPal 第 %d 条记录解析失败：%v", i+1, err)
		}
		rec.PxPalID = pickPxPalID(mm)
		out = append(out, rec)
	}
	return out, nil
}

// updateRemoteDisk 更新 PxPal 中已有的一条实体盘。
// PxPal 使用 PATCH；若某个版本只接受 PUT / POST 更新，则自动回退。
func (m *syncManager) updateRemoteDisk(baseURL, token, remoteID string, rec Record) (int, []byte, error) {
	remoteID = strings.TrimSpace(remoteID)
	if remoteID == "" {
		return 0, nil, fmt.Errorf("PxPal 未返回该记录 ID，无法更新")
	}
	u := baseURL + "/api/disks/" + url.PathEscape(remoteID)
	attempts := []string{http.MethodPatch, http.MethodPut, http.MethodPost}
	var lastStatus int
	var lastBody []byte
	for _, method := range attempts {
		st, b, err := m.call(method, u, token, buildRemoteAddPayload(rec))
		if err != nil {
			return 0, nil, err
		}
		if st >= 200 && st < 300 {
			return st, b, nil
		}
		lastStatus, lastBody = st, b
		// 只有“路由不存在 / 方法不支持”才尝试下一种写法；
		// 参数校验失败、登录失效等直接返回，避免误写。
		if st != http.StatusNotFound && st != http.StatusMethodNotAllowed && st != http.StatusNotImplemented {
			return st, b, nil
		}
	}
	return lastStatus, lastBody, nil
}

// extractRemoteID 从 PxPal 新增 / 更新接口的返回体中提取实体盘 id。
// 兼容 {id:...}、{disk:{id:...}}、{record:{id:...}}、{data:{...}} 等常见返回结构。
func extractRemoteID(body []byte) string {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil {
		return ""
	}
	var walk func(any, int) string
	walk = func(x any, depth int) string {
		if depth > 4 {
			return ""
		}
		m, ok := x.(map[string]any)
		if !ok {
			return ""
		}
		if id := pickString(m, "id", "_id", "diskId"); id != "" {
			return id
		}
		for _, k := range []string{"disk", "record", "data"} {
			if child, ok := m[k]; ok {
				if id := walk(child, depth+1); id != "" {
					return id
				}
			}
		}
		return ""
	}
	return walk(v, 0)
}

type pullItem struct {
	Action  string
	Record  Record
	Changes []fieldChange
}

// matchRecords 返回每条本地记录匹配到的远端记录下标；未匹配为 -1。
//  1. 已有 PxPalID 的记录严格按 id 匹配；
//  2. 旧数据没有 id 时，按同平台 + 游戏 ID，再按同平台 + 游戏名匹配；
//  3. 仍未匹配的旧数据，若游戏 ID（或游戏名）在未匹配远端中唯一，则放宽平台匹配，
//     兼容旧版本中用户修改过平台、但本地尚未保存远端 id 的情况。
func matchRecords(local, remote []Record) []int {
	out := make([]int, len(local))
	for i := range out {
		out[i] = -1
	}
	used := make([]bool, len(remote))
	samePlatform := func(a, b string) bool {
		return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
	}

	// 先认领已经保存了远端 id 的记录，避免旧数据把它们的目标占用掉。
	for i := range local {
		pxid := strings.TrimSpace(local[i].PxPalID)
		if pxid == "" {
			continue
		}
		for j := range remote {
			if !used[j] && strings.TrimSpace(remote[j].PxPalID) == pxid {
				out[i] = j
				used[j] = true
				break
			}
		}
	}

	// 旧数据：同平台精确匹配。
	for i := range local {
		if out[i] >= 0 || strings.TrimSpace(local[i].PxPalID) != "" {
			continue
		}
		rec := local[i]
		plat := strings.TrimSpace(rec.Platform)
		gid := strings.TrimSpace(rec.GameID)
		lname := strings.ToLower(strings.TrimSpace(rec.GameName))
		for j := range remote {
			if used[j] || !samePlatform(plat, remote[j].Platform) {
				continue
			}
			if gid != "" && strings.TrimSpace(remote[j].GameID) == gid {
				out[i] = j
				used[j] = true
				break
			}
		}
		if out[i] >= 0 || lname == "" {
			continue
		}
		for j := range remote {
			if used[j] || !samePlatform(plat, remote[j].Platform) {
				continue
			}
			if strings.ToLower(strings.TrimSpace(remote[j].GameName)) == lname {
				out[i] = j
				used[j] = true
				break
			}
		}
	}

	// 旧数据且平台被改过：只接受唯一候选，避免把同一游戏的不同平台副本配错。
	for i := range local {
		if out[i] >= 0 || strings.TrimSpace(local[i].PxPalID) != "" {
			continue
		}
		rec := local[i]
		gid := strings.TrimSpace(rec.GameID)
		lname := strings.ToLower(strings.TrimSpace(rec.GameName))
		if gid != "" {
			found := -1
			for j := range remote {
				if used[j] || strings.TrimSpace(remote[j].GameID) != gid {
					continue
				}
				if found >= 0 {
					found = -1
					break
				}
				found = j
			}
			if found >= 0 {
				out[i] = found
				used[found] = true
				continue
			}
		}
		if lname == "" {
			continue
		}
		found := -1
		for j := range remote {
			if used[j] || strings.ToLower(strings.TrimSpace(remote[j].GameName)) != lname {
				continue
			}
			if found >= 0 {
				found = -1
				break
			}
			found = j
		}
		if found >= 0 {
			out[i] = found
			used[found] = true
		}
	}
	return out
}

// dateOnly 把日期时间统一成 YYYY-MM-DD，避免本地表单的 2026-12-01 与 PxPal
// 返回的 2026-12-01T00:00:00.000Z 被误判成不同值、每次同步都提示修改。
func dateOnly(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 10 && s[4] == '-' && s[7] == '-' {
		return s[:10]
	}
	return s
}

func recordsEqual(a, b Record) bool {
	return len(diffRecords(a, b)) == 0
}

// planPull 计算“从 PxPal 拉取到本地”的计划：
// 同一平台先按游戏ID、再按游戏名匹配；匹配到的以 PxPal 数据为准更新本地（保留本地 id）；
// PxPal 独有的追加到本地；本地独有的保留不删除。
// 返回替换后的完整本地记录列表、需要展示的变更项（新增/更新）以及各自数量。
func planPull(local []Record, remote []Record) (newRecords []Record, items []pullItem, added, updated, kept int) {
	indexes := matchRecords(local, remote)
	matchedRemote := make([]bool, len(remote))
	newRecords = make([]Record, 0, len(local)+len(remote))
	for i := range local {
		lr := local[i]
		j := indexes[i]
		if j < 0 {
			newRecords = append(newRecords, lr)
			kept++
			continue
		}
		matchedRemote[j] = true
		merged := remote[j]
		merged.ID = lr.ID
		newRecords = append(newRecords, merged)
		if !recordsEqual(lr, merged) {
			updated++
			items = append(items, pullItem{Action: "update", Record: merged, Changes: diffRecords(lr, merged)})
		}
	}
	for j := range remote {
		if matchedRemote[j] {
			continue
		}
		rec := remote[j]
		rec.ID = newRecordID()
		newRecords = append(newRecords, rec)
		added++
		items = append(items, pullItem{Action: "add", Record: rec})
	}
	return newRecords, items, added, updated, kept
}

// planPush 计算“从本软件同步到 PxPal”的计划：
// 同一平台先按远端 id（已记录时）定位；旧数据没有远端 id 时按游戏 ID、再按游戏名匹配。
// 匹配到且字段不同的记录进入更新清单；未匹配到的作为新增；本地独有的保留，不会删除 PxPal 的记录。
func planPush(local, remote []Record) (toAdd, toUpdate []syncItem, existing, remoteOnly int, matches []syncMapping) {
	indexes := matchRecords(local, remote)
	matchedRemote := make([]bool, len(remote))
	for i, lr := range local {
		j := indexes[i]
		if j < 0 {
			toAdd = append(toAdd, syncItem{Action: "add", LocalID: lr.ID, Record: lr})
			continue
		}
		matchedRemote[j] = true
		rr := remote[j]
		if lr.ID != "" && rr.PxPalID != "" {
			matches = append(matches, syncMapping{LocalID: lr.ID, RemoteID: rr.PxPalID})
		}
		if recordsEqual(lr, rr) {
			existing++
			continue
		}
		toUpdate = append(toUpdate, syncItem{
			Action: "update", LocalID: lr.ID, RemoteID: rr.PxPalID, Record: lr,
			Changes: diffRecords(rr, lr),
		})
	}
	for _, m := range matchedRemote {
		if !m {
			remoteOnly++
		}
	}
	return toAdd, toUpdate, existing, remoteOnly, matches
}

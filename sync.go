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

type syncSession struct {
	BaseURL   string
	Token     string
	Plan      []Record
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

type remoteDisk struct {
	GameID   string
	GameName string
	Platform string
}

func parseRemoteDisks(body []byte) ([]remoteDisk, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	list, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("返回格式不是数组")
	}
	out := make([]remoteDisk, 0, len(list))
	for _, it := range list {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		out = append(out, remoteDisk{
			GameID:   pickString(m, "gameId"),
			GameName: pickString(m, "gameName", "displayName", "customName"),
			Platform: pickString(m, "platform"),
		})
	}
	return out, nil
}

func (m *syncManager) fetchDisks(baseURL, token string) ([]remoteDisk, error) {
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
	disks, err := parseRemoteDisks(b)
	if err != nil {
		return nil, verr("PxPal 返回的收藏列表格式异常")
	}
	return disks, nil
}

// planIncremental 计算本地比 PxPal 多出的记录。
// 匹配规则：同一平台下，先按游戏 ID 匹配，再按游戏名匹配；按数量消耗，支持同一游戏的重复副本。
// 远程多出的记录不处理；本地已存在的记录跳过。
func planIncremental(local []Record, remote []remoteDisk) (toAdd []Record, existing int, remoteOnly int) {
	matched := make([]bool, len(remote))
	samePlatform := func(a, b string) bool {
		return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
	}
	for _, rec := range local {
		found := false
		// 第一轮：游戏 ID 相同（且平台相同）
		if strings.TrimSpace(rec.GameID) != "" {
			for i := range remote {
				if matched[i] || !samePlatform(rec.Platform, remote[i].Platform) {
					continue
				}
				rid := strings.TrimSpace(remote[i].GameID)
				if rid != "" && rid == strings.TrimSpace(rec.GameID) {
					matched[i] = true
					found = true
					break
				}
			}
		}
		// 第二轮：游戏名相同（兼容本地没填 gameId 的记录）
		if !found {
			lname := strings.ToLower(strings.TrimSpace(rec.GameName))
			if lname != "" {
				for i := range remote {
					if matched[i] || !samePlatform(rec.Platform, remote[i].Platform) {
						continue
					}
					if strings.ToLower(strings.TrimSpace(remote[i].GameName)) == lname {
						matched[i] = true
						found = true
						break
					}
				}
			}
		}
		if found {
			existing++
		} else {
			toAdd = append(toAdd, rec)
		}
	}
	for _, m := range matched {
		if !m {
			remoteOnly++
		}
	}
	return toAdd, existing, remoteOnly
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
		out = append(out, rec)
	}
	return out, nil
}

type pullItem struct {
	Action string
	Record Record
}

func findRemoteMatch(localRec Record, remote []Record, matched []bool) int {
	plat := strings.TrimSpace(localRec.Platform)
	if gid := strings.TrimSpace(localRec.GameID); gid != "" {
		for j := range remote {
			if matched[j] {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(remote[j].Platform), plat) && strings.TrimSpace(remote[j].GameID) == gid {
				return j
			}
		}
	}
	lname := strings.ToLower(strings.TrimSpace(localRec.GameName))
	if lname != "" {
		for j := range remote {
			if matched[j] || !strings.EqualFold(strings.TrimSpace(remote[j].Platform), plat) {
				continue
			}
			if strings.ToLower(strings.TrimSpace(remote[j].GameName)) == lname {
				return j
			}
		}
	}
	return -1
}

func recordsEqual(a, b Record) bool {
	a.ID, b.ID = "", ""
	if a.BonusItems == nil {
		a.BonusItems = []string{}
	}
	if b.BonusItems == nil {
		b.BonusItems = []string{}
	}
	ab, _ := json.Marshal(a)
	bb, _ := json.Marshal(b)
	return bytes.Equal(ab, bb)
}

// planPull 计算“从 PxPal 拉取到本地”的计划：
// 同一平台先按游戏ID、再按游戏名匹配；匹配到的以 PxPal 数据为准更新本地（保留本地 id）；
// PxPal 独有的追加到本地；本地独有的保留不删除。
// 返回替换后的完整本地记录列表、需要展示的变更项（新增/更新）以及各自数量。
func planPull(local []Record, remote []Record) (newRecords []Record, items []pullItem, added, updated, kept int) {
	matchedRemote := make([]bool, len(remote))
	newRecords = make([]Record, 0, len(local)+len(remote))
	for i := range local {
		lr := local[i]
		j := findRemoteMatch(lr, remote, matchedRemote)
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
			items = append(items, pullItem{Action: "update", Record: merged})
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

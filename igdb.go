package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// igdbManager 通过 Twitch 的 Client Credentials 直接调用 IGDB，用于不经过 PxPal 的游戏库搜索。
type igdbManager struct {
	mu      sync.Mutex
	token   string
	expires time.Time
	key     string
}

func newIGDBManager() *igdbManager { return &igdbManager{} }

// clientFor 返回访问 Twitch/IGDB 的 HTTP 客户端；proxyRaw 非空时使用指定 HTTP/HTTPS/SOCKS5 代理，
// 留空则沿用 Go 默认的 ProxyFromEnvironment（HTTPS_PROXY / HTTP_PROXY 环境变量）。
func (m *igdbManager) clientFor(proxyRaw string) (*http.Client, error) {
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		base = &http.Transport{}
	}
	tr := base.Clone()
	proxyRaw = strings.TrimSpace(proxyRaw)
	if proxyRaw != "" {
		if !strings.Contains(proxyRaw, "://") {
			proxyRaw = "http://" + proxyRaw
		}
		pu, err := url.Parse(proxyRaw)
		if err != nil || pu.Host == "" {
			return nil, fmt.Errorf("代理地址格式不正确")
		}
		switch strings.ToLower(pu.Scheme) {
		case "http", "https", "socks5":
		default:
			return nil, fmt.Errorf("不支持的代理协议：%s", pu.Scheme)
		}
		tr.Proxy = http.ProxyURL(pu)
	}
	return &http.Client{Timeout: 15 * time.Second, Transport: tr}, nil
}

type igdbPlatform struct {
	Name         string `json:"name"`
	Abbreviation string `json:"abbreviation"`
}

type igdbGame struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Cover *struct {
		URL string `json:"url"`
	} `json:"cover"`
	FirstReleaseDate int64          `json:"first_release_date"`
	Platforms        []igdbPlatform `json:"platforms"`
}

var igdbCoverSizeRe = regexp.MustCompile(`/t_[a-z0-9_]+/`)

func normalizeIGDBCover(raw string) string {
	u := strings.TrimSpace(raw)
	if u == "" {
		return ""
	}
	if strings.HasPrefix(u, "//") {
		u = "https:" + u
	}
	return igdbCoverSizeRe.ReplaceAllString(u, "/t_cover_big_2x/")
}

// igdbPlatformCode 把 IGDB 平台名称/缩写映射到本软件使用的平台代码。
func igdbPlatformCode(name, abbr string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	a := strings.ToUpper(strings.TrimSpace(abbr))
	switch {
	case s == "playstation 5" || a == "PS5":
		return "PS5"
	case s == "playstation 4" || a == "PS4":
		return "PS4"
	case s == "playstation 3" || a == "PS3":
		return "PS3"
	case s == "playstation 2" || a == "PS2":
		return "PS2"
	case s == "playstation" || a == "PS1":
		return "PS1"
	case s == "ps vita" || a == "PSV" || a == "PS VITA":
		return "PS_VITA"
	case s == "psp" || a == "PSP":
		return "PSP"
	case s == "playstation vr2" || strings.Contains(s, "playstation vr2"):
		return "PS_VR2"
	case s == "playstation vr" || strings.Contains(s, "playstation vr"):
		return "PS_VR"
	case strings.Contains(s, "nintendo switch 2") || strings.Contains(s, "switch 2") || a == "NS2":
		return "NINTENDO_SWITCH_2"
	case strings.Contains(s, "nintendo switch") || a == "NS":
		return "NINTENDO_SWITCH"
	case strings.Contains(s, "xbox series"):
		return "XBOX_SERIES"
	case strings.Contains(s, "xbox one"):
		return "XBOX_ONE"
	case strings.Contains(s, "xbox 360"):
		return "XBOX_360"
	case s == "xbox" || a == "XBOX":
		return "XBOX"
	default:
		return ""
	}
}

// mapIGDBPlatforms 返回展示用平台名与可写入本软件的平台代码（去重）。
func mapIGDBPlatforms(plats []igdbPlatform) (names []string, codes []string) {
	seenName := map[string]bool{}
	seenCode := map[string]bool{}
	for _, p := range plats {
		name := strings.TrimSpace(p.Name)
		if name != "" && !seenName[name] {
			seenName[name] = true
			names = append(names, name)
		}
		code := igdbPlatformCode(p.Name, p.Abbreviation)
		if code != "" && !seenCode[code] {
			seenCode[code] = true
			codes = append(codes, code)
		}
	}
	return
}

// networkErrText 去掉 *url.Error 中的完整 URL，避免把 OAuth 查询参数里的 client_secret 带进错误提示。
func networkErrText(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) && ue.Err != nil {
		return ue.Err.Error()
	}
	return err.Error()
}

func (m *igdbManager) tokenFor(clientID, clientSecret string, client *http.Client) (string, error) {
	key := clientID + "\x00" + clientSecret
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.token != "" && m.key == key && time.Now().Before(m.expires.Add(-60*time.Second)) {
		return m.token, nil
	}
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	form.Set("grant_type", "client_credentials")
	req, err := http.NewRequest(http.MethodPost, "https://id.twitch.tv/oauth2/token?"+form.Encode(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("无法连接 Twitch 授权服务器 id.twitch.tv（可能需要代理）：%s", networkErrText(err))
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var j struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(body, &j)
		if j.Message != "" {
			return "", fmt.Errorf("Twitch 授权失败：%s", j.Message)
		}
		return "", fmt.Errorf("Twitch 授权失败：HTTP %d", resp.StatusCode)
	}
	var tr struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		Message     string `json:"message"`
	}
	if err := json.Unmarshal(body, &tr); err != nil || tr.AccessToken == "" {
		if tr.Message != "" {
			return "", fmt.Errorf("Twitch 授权失败：%s", tr.Message)
		}
		return "", fmt.Errorf("Twitch 返回的授权结果格式异常")
	}
	expires := time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second)
	if tr.ExpiresIn <= 0 {
		expires = time.Now().Add(time.Hour)
	}
	m.token, m.expires, m.key = tr.AccessToken, expires, key
	return tr.AccessToken, nil
}

func escapeIGDBSearch(q string) string {
	q = strings.ReplaceAll(q, "\\", "\\\\")
	q = strings.ReplaceAll(q, "\"", "\\\"")
	q = strings.ReplaceAll(q, "\r", " ")
	q = strings.ReplaceAll(q, "\n", " ")
	return q
}

func (m *igdbManager) search(clientID, clientSecret, proxy, query string) ([]map[string]any, error) {
	client, err := m.clientFor(proxy)
	if err != nil {
		return nil, err
	}
	token, err := m.tokenFor(clientID, clientSecret, client)
	if err != nil {
		return nil, err
	}
	body := fmt.Sprintf(`search "%s"; fields id,name,cover.url,first_release_date,platforms.name,platforms.abbreviation; limit 20;`, escapeIGDBSearch(query))
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequest(http.MethodPost, "https://api.igdb.com/v4/games", bytes.NewBufferString(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Client-ID", clientID)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Content-Type", "text/plain")
		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("无法连接 IGDB（%s）", networkErrText(err))
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		if resp.StatusCode == http.StatusUnauthorized && attempt == 0 {
			m.mu.Lock()
			m.token = ""
			m.mu.Unlock()
			token, err = m.tokenFor(clientID, clientSecret, client)
			if err != nil {
				return nil, err
			}
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			var j struct {
				Message string `json:"message"`
			}
			_ = json.Unmarshal(raw, &j)
			if j.Message != "" {
				lastErr = fmt.Errorf("IGDB 返回：%s", j.Message)
			} else {
				lastErr = fmt.Errorf("IGDB 返回：HTTP %d", resp.StatusCode)
			}
			return nil, lastErr
		}
		var games []igdbGame
		if err := json.Unmarshal(raw, &games); err != nil {
			return nil, fmt.Errorf("IGDB 返回格式异常")
		}
		out := make([]map[string]any, 0, len(games))
		for _, g := range games {
			names, codes := mapIGDBPlatforms(g.Platforms)
			if len(codes) == 0 {
				continue
			}
			cover := ""
			if g.Cover != nil {
				cover = normalizeIGDBCover(g.Cover.URL)
			}
			year := 0
			if g.FirstReleaseDate > 0 {
				year = time.Unix(g.FirstReleaseDate, 0).UTC().Year()
			}
			out = append(out, map[string]any{
				"id":             g.ID,
				"name":           g.Name,
				"coverUrl":       cover,
				"year":           year,
				"platforms":      names,
				"platformValues": codes,
			})
		}
		return out, nil
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("IGDB 搜索失败")
}

type igdbSearchRequest struct {
	Query        string `json:"q"`
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
	Proxy        string `json:"proxy"`
}

// handleIGDBSearch 直连 IGDB 搜索游戏库（不经过 PxPal）。凭据可由请求传入，也可用环境变量。
func (a *App) handleIGDBSearch(w http.ResponseWriter, r *http.Request) {
	b, err := readBody(r, 1<<20)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	var req igdbSearchRequest
	if err := json.Unmarshal(b, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式不正确"})
		return
	}
	q := strings.TrimSpace(req.Query)
	if q == "" {
		writeJSON(w, http.StatusOK, map[string]any{"games": []any{}})
		return
	}
	id := strings.TrimSpace(req.ClientID)
	secret := strings.TrimSpace(req.ClientSecret)
	if id == "" {
		id = strings.TrimSpace(os.Getenv("IGDB_CLIENT_ID"))
	}
	if secret == "" {
		secret = strings.TrimSpace(os.Getenv("IGDB_CLIENT_SECRET"))
	}
	if id == "" || secret == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "未配置 IGDB 凭据：请填写 Twitch Client ID / Client Secret，或设置环境变量 IGDB_CLIENT_ID / IGDB_CLIENT_SECRET",
			"code":  "igdb-not-configured",
		})
		return
	}
	if a.igdb == nil {
		a.igdb = newIGDBManager()
	}
	games, err := a.igdb.search(id, secret, strings.TrimSpace(req.Proxy), q)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"error": "直连 IGDB 搜索失败：" + err.Error(),
			"code":  "igdb",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"games": games})
}

type igdbTestRequest struct {
	Proxy        string `json:"proxy"`
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
}

// handleIGDBTest 测试代理 / 网络到 Twitch 授权服务器和 IGDB 的连通性；
// 如果同时填写了 Client ID / Secret，再验证一次 Twitch 授权是否成功。
func (a *App) handleIGDBTest(w http.ResponseWriter, r *http.Request) {
	b, err := readBody(r, 1<<20)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	var req igdbTestRequest
	if err := json.Unmarshal(b, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式不正确"})
		return
	}
	if a.igdb == nil {
		a.igdb = newIGDBManager()
	}
	client, err := a.igdb.clientFor(strings.TrimSpace(req.Proxy))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "代理测试失败：" + err.Error(), "code": "igdb-proxy"})
		return
	}
	testURL := func(u string) (int, error) {
		httpReq, err := http.NewRequest(http.MethodGet, u, nil)
		if err != nil {
			return 0, err
		}
		httpReq.Header.Set("Accept", "application/json")
		resp, err := client.Do(httpReq)
		if err != nil {
			return 0, err
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
		return resp.StatusCode, nil
	}
	twitchStatus, err := testURL("https://id.twitch.tv/oauth2/token")
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"error": "无法连接 Twitch 授权服务器 id.twitch.tv（代理可能不可用）：" + networkErrText(err),
			"code":  "igdb-test-twitch",
		})
		return
	}
	igdbStatus, err := testURL("https://api.igdb.com/v4/games")
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"error": "Twitch 已连通，但无法连接 IGDB api.igdb.com：" + networkErrText(err),
			"code":  "igdb-test-igdb",
		})
		return
	}
	id := strings.TrimSpace(req.ClientID)
	secret := strings.TrimSpace(req.ClientSecret)
	if id == "" {
		id = strings.TrimSpace(os.Getenv("IGDB_CLIENT_ID"))
	}
	if secret == "" {
		secret = strings.TrimSpace(os.Getenv("IGDB_CLIENT_SECRET"))
	}
	authTested := false
	if id != "" && secret != "" {
		if _, err := a.igdb.tokenFor(id, secret, client); err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{
				"error": "代理/网络已连通，但 Twitch 授权失败：" + err.Error(),
				"code":  "igdb-test-auth",
			})
			return
		}
		authTested = true
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"twitchStatus": twitchStatus,
		"igdbStatus":   igdbStatus,
		"authTested":   authTested,
	})
}

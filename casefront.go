package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// caseFrontPathRe 与 PxPal 前端判断是否使用服务端卡盒图的规则一致。
var caseFrontPathRe = regexp.MustCompile(`(?i)^/api/disks/[0-9a-f-]{36}/case-front$`)

var pxpalUUIDRe = regexp.MustCompile(`(?i)^[0-9a-f-]{36}$`)

func validCaseFrontPath(p string) bool {
	return caseFrontPathRe.MatchString(strings.TrimSpace(p))
}

// caseFrontPathFor 返回该记录在 PxPal 上的卡盒图路径。
// 优先使用拉取时保存的 caseFront.path；旧版本数据或本地新建后已同步的记录
// 没有保存它，但只要有 UUID 形式的远端 id，就可以按 PxPal 的固定路由补出。
func caseFrontPathFor(rec Record) (string, bool) {
	if p := strings.TrimSpace(rec.CaseFrontPath); validCaseFrontPath(p) {
		return p, true
	}
	rid := strings.TrimSpace(rec.PxPalID)
	if rid != "" && pxpalUUIDRe.MatchString(rid) && strings.TrimSpace(rec.PxPalBaseURL) != "" {
		return "/api/disks/" + rid + "/case-front", true
	}
	return "", false
}

// caseFrontCacheKey 把会影响卡盒图内容的字段组合成缓存键。价格、备注等普通字段
// 变化不会让卡盒图失效；封面、打包方式或平台横幅信息变化时才换新缓存。
func caseFrontCacheKey(rec Record, path string) string {
	return strings.Join([]string{
		canonicalBaseURL(rec.PxPalBaseURL),
		path,
		strings.TrimSpace(rec.CoverURL),
		strings.ToUpper(strings.TrimSpace(rec.CoverPackaging)),
		boolText(rec.CoverIncludesPlatformBanner),
		strconv.FormatFloat(rec.CoverAspectRatio, 'g', -1, 64),
		strconv.Itoa(rec.CaseFrontWidth) + "x" + strconv.Itoa(rec.CaseFrontHeight),
	}, "|")
}

func caseFrontVersion(rec Record, path string) string {
	sum := sha256.Sum256([]byte(caseFrontCacheKey(rec, path)))
	return hex.EncodeToString(sum[:])
}

func (a *App) caseFrontCachePath(rec Record, path string) string {
	return filepath.Join(filepath.Dir(a.dataPath), "pxpal-casefront-cache", caseFrontVersion(rec, path)+".img")
}

func (a *App) findRecordByID(id string) (Record, bool) {
	if a.store == nil {
		return Record{}, false
	}
	for _, rec := range a.store.List() {
		if rec.ID == id {
			return rec, true
		}
	}
	return Record{}, false
}

// handleCaseFront 是本机代理 / 缓存 PxPal 的卡盒渲染图。
// 浏览器只访问本机地址，PxPal 登录 token 不会暴露到页面；拉取过一次后即使
// 重启程序或暂时没有登录 PxPal，也能从本机缓存显示同一张卡盒图。
func (a *App) handleCaseFront(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w)
		return
	}
	rawID := strings.TrimPrefix(r.URL.Path, "/api/casefront/")
	id, err := url.PathUnescape(rawID)
	if err != nil || id == "" || strings.Contains(id, "/") {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "卡盒图不存在"})
		return
	}
	rec, ok := a.findRecordByID(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "卡盒图不存在"})
		return
	}
	path, ok := caseFrontPathFor(rec)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "卡盒图不存在"})
		return
	}
	cachePath := a.caseFrontCachePath(rec, path)
	if b, readErr := os.ReadFile(cachePath); readErr == nil && len(b) > 0 {
		serveCaseFrontBytes(w, r, b)
		return
	}

	auth := (*remoteAuth)(nil)
	if a.sync != nil {
		auth = a.sync.getAuth()
	}
	base := canonicalBaseURL(rec.PxPalBaseURL)
	if base == "" || auth == nil || canonicalBaseURL(auth.BaseURL) != base {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "卡盒图不可用"})
		return
	}
	b, fetchErr := a.sync.fetchCaseFront(auth.BaseURL, path, auth.Token)
	if fetchErr != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "卡盒图不可用"})
		return
	}
	if writeErr := writeCaseFrontCache(cachePath, b); writeErr != nil {
		// 缓存写入失败不影响本次显示；只是下次还需要重新向 PxPal 取图。
		_ = writeErr
	}
	serveCaseFrontBytes(w, r, b)
}

func serveCaseFrontBytes(w http.ResponseWriter, r *http.Request, b []byte) {
	h := w.Header()
	h.Set("Content-Type", http.DetectContentType(b))
	h.Set("Content-Length", strconv.Itoa(len(b)))
	h.Set("Cache-Control", "private, max-age=86400")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(b)
}

func writeCaseFrontCache(path string, b []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".casefront-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if _, err = f.Write(b); err == nil {
		err = f.Chmod(0o644)
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		_ = os.Remove(tmp)
	}
	return err
}

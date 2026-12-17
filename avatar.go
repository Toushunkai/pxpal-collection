package main

import (
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const maxAvatarBytes = 5 << 20

func (a *App) avatarPath() string {
	return filepath.Join(filepath.Dir(a.dataPath), "avatar.png")
}

func (a *App) saveAvatar(b []byte) error {
	dir := filepath.Dir(a.dataPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.tmp-%d", a.avatarPath(), os.Getpid())
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, a.avatarPath()); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// syncAvatar 在连接 PxPal 成功后，把 PxPal 的 /api/avatar（PSN 头像）缓存到本地。
// 失败不影响登录/同步，界面继续使用上次缓存的头像或应用图标兜底。
func (a *App) syncAvatar(baseURL, token string) {
	b, err := a.sync.fetchAvatar(baseURL, token)
	if err != nil || len(b) == 0 || len(b) > maxAvatarBytes {
		return
	}
	ct := http.DetectContentType(b)
	if !strings.HasPrefix(ct, "image/") {
		return
	}
	_ = a.saveAvatar(b)
}

func (a *App) handleAvatar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w)
		return
	}
	var b []byte
	var err error
	if data, rerr := os.ReadFile(a.avatarPath()); rerr == nil {
		b = data
	} else {
		b, err = assets.ReadFile("web/app-icon.png")
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "头像不存在"})
			return
		}
	}
	ct := http.DetectContentType(b)
	if _type, _, e := mime.ParseMediaType(ct); e == nil {
		ct = _type
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	h.Set("Content-Length", strconv.Itoa(len(b)))
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(b)
}

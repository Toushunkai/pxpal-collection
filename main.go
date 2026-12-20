package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const appID = "pxpal-collection"
const appVersion = "1.4.8"

//go:embed web/* meta.json
var assets embed.FS

type App struct {
	store    *Store
	covers   map[string]string // gameId -> 文件名（如 403174.jpg）
	dataPath string
	sync     *syncManager
	igdb     *igdbManager
	ai       *aiManager
}

func main() {
	initConsole()
	port := flag.Int("port", 0, "仅监听指定端口（默认在 17890-17899 中自动选择）")
	dataFlag := flag.String("data", "", "数据文件路径（默认与程序同目录的 pxpal-data.json）")
	noOpen := flag.Bool("no-open", false, "启动后不自动打开浏览器")
	openFlag := flag.Bool("open", false, "启动后强制打开浏览器（非 Windows 调试用）")
	browserOnly := flag.Bool("browser", false, "不使用程序内嵌窗口，改用系统默认浏览器打开页面")
	flag.Parse()

	dataPath, err := resolveDataPath(*dataFlag)
	if err != nil {
		fatal("无法确定数据文件位置", err.Error())
	}
	if metaBytes, merr := assets.ReadFile("meta.json"); merr == nil {
		setMetaLabels(metaBytes)
	}
	store, err := OpenStore(dataPath)
	if err != nil {
		fatal("数据初始化失败", err.Error())
	}

	covers := make(map[string]string)

	app := &App{store: store, covers: covers, dataPath: dataPath, sync: newSyncManager(), igdb: newIGDBManager(), ai: newAIManager()}
	handler := app.handler()

	// 选择端口：默认 17890-17899；若端口上已运行本程序，则直接打开已有页面
	var ports []int
	if *port > 0 {
		ports = []int{*port}
	} else {
		for p := 17890; p <= 17899; p++ {
			ports = append(ports, p)
		}
	}
	var ln net.Listener
	chosen := 0
	for _, p := range ports {
		l, lerr := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
		if lerr == nil {
			ln = l
			chosen = p
			break
		}
		// 只有同版本的已运行实例才复用；旧版本（例如以前无窗口的版本）不会阻止新版本启动
		if ver, ok := ourAppVersion(p); ok && ver == appVersion {
			u := fmt.Sprintf("http://127.0.0.1:%d/", p)
			fmt.Println("PxPal 收藏已在运行，直接打开页面：", u)
			if runtime.GOOS == "windows" && !*browserOnly && showAppWindow(u, dataPath) {
				return
			}
			if shouldOpen(*noOpen, *openFlag) {
				openBrowser(u)
			}
			return
		}
	}
	if ln == nil {
		fatal("无法启动服务", "端口 17890-17899 均被占用，请关闭占用端口的程序后重试。")
		return
	}

	pageURL := fmt.Sprintf("http://127.0.0.1:%d/", chosen)
	fmt.Println("PxPal 收藏已启动：", pageURL)
	fmt.Println("数据文件：", dataPath)
	if runtime.GOOS == "windows" && !*browserOnly {
		fmt.Println("正在程序窗口内打开页面…")
	} else {
		fmt.Println("这个窗口就是程序本体：关闭本窗口（或按 Ctrl+C）即可退出程序。")
	}

	srv := &http.Server{Handler: handler}
	srvErr := make(chan error, 1)
	go func() { srvErr <- srv.Serve(ln) }()

	// Windows 默认使用内嵌 WebView2 的独立程序窗口；--browser 可改回系统浏览器
	if runtime.GOOS == "windows" && !*browserOnly {
		if showAppWindow(pageURL, dataPath) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			_ = srv.Shutdown(ctx)
			cancel()
			return
		}
		showErrorBox("PxPal 收藏", "无法启动程序内嵌窗口（可能缺少 Microsoft Edge WebView2 运行时）。\n将改用系统浏览器打开页面：\n"+pageURL+"\n\n可安装 WebView2 运行时后恢复窗口模式；也可以加 --browser 参数始终使用浏览器。")
	}
	if shouldOpen(*noOpen, *openFlag) {
		openBrowser(pageURL)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	select {
	case <-stop:
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = srv.Shutdown(ctx)
		cancel()
	case err := <-srvErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fatal("服务运行出错", err.Error())
		}
	}
}

func shouldOpen(noOpen, force bool) bool {
	if noOpen {
		return false
	}
	if force {
		return true
	}
	return runtime.GOOS == "windows" || runtime.GOOS == "darwin"
}

// allowedExternalURL 只允许打开白名单内的外部链接，避免把任意 URL 交给系统默认浏览器。
func allowedExternalURL(raw string) (string, bool) {
	u, err := url.ParseRequestURI(strings.TrimSpace(raw))
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.User != nil {
		return "", false
	}
	host := strings.ToLower(u.Hostname())
	if host != "dev.twitch.tv" && host != "5sim.net" {
		return "", false
	}
	return u.String(), true
}

func openBrowser(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}

func ourAppVersion(port int) (string, bool) {
	client := &http.Client{Timeout: 600 * time.Millisecond}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/api/ping", port))
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", false
	}
	var v struct {
		OK      bool   `json:"ok"`
		App     string `json:"app"`
		Version string `json:"version"`
	}
	if json.NewDecoder(resp.Body).Decode(&v) != nil {
		return "", false
	}
	return v.Version, v.OK && v.App == appID
}

func writableDir(dir string) bool {
	f, err := os.CreateTemp(dir, ".pxpal-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

func resolveDataPath(given string) (string, error) {
	if given != "" {
		abs, err := filepath.Abs(given)
		if err != nil {
			return "", err
		}
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			return "", err
		}
		return abs, nil
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		dataFile := filepath.Join(exeDir, "pxpal-data.json")
		// 已有数据文件时直接验证它可写，避免每次启动都在 exe 目录创建 / 删除临时文件。
		if f, openErr := os.OpenFile(dataFile, os.O_RDWR, 0); openErr == nil {
			_ = f.Close()
			return dataFile, nil
		}
		if _, statErr := os.Stat(dataFile); errors.Is(statErr, os.ErrNotExist) && writableDir(exeDir) {
			return dataFile, nil
		}
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cfg, "PxPalCollection")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "pxpal-data.json"), nil
}

func fatal(title, msg string) {
	fmt.Fprintln(os.Stderr, title+": "+msg)
	showErrorBox(title, msg)
	os.Exit(1)
}

// ---------- HTTP ----------

func (a *App) view(rec Record) RecordView {
	cover := ""
	// 内置封面以 游戏ID__平台 为键（PxPal 风格封面图，带平台横幅）；兼容旧的仅 gameId 键
	key := strings.TrimSpace(rec.GameID) + "__" + strings.TrimSpace(rec.Platform)
	if fn, ok := a.covers[key]; ok {
		cover = "/covers/" + url.PathEscape(fn)
	} else if fn, ok := a.covers[strings.TrimSpace(rec.GameID)]; ok {
		cover = "/covers/" + url.PathEscape(fn)
	}
	if cover == "" {
		cover = preferredCoverURL(rec)
	}
	caseFront := ""
	if rec.ID != "" {
		if path, ok := caseFrontPathFor(rec); ok {
			caseFront = "/api/casefront/" + url.PathEscape(rec.ID) + "?v=" + url.QueryEscape(caseFrontVersion(rec, path))
		}
	}
	return RecordView{Record: rec, Cover: cover, CaseFrontURL: caseFront}
}

// preferredCoverURL 返回 PxPal 渲染时优先使用的主封面地址。
func preferredCoverURL(rec Record) string {
	for _, raw := range []string{rec.CoverURL, rec.GameIconURL, rec.ThumbCoverURL} {
		u := strings.TrimSpace(raw)
		if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
			return u
		}
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeStoreError(w http.ResponseWriter, err error) {
	var ve *ValidationError
	if errors.As(err, &ve) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": ve.Msg})
		return
	}
	if errors.Is(err, errNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "记录不存在"})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "保存失败：" + err.Error()})
}

func methodNotAllowed(w http.ResponseWriter) {
	writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "Method not allowed"})
}

func readBody(r *http.Request, max int64) ([]byte, error) {
	if r.Body == nil {
		return nil, verr("请求内容为空")
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, verr("导入内容过大")
	}
	return b, nil
}

func decodeObject(b []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, verr("JSON 格式不正确：%v", err)
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, verr("请求内容应为 JSON 对象")
	}
	return m, nil
}

func (a *App) serveWeb(w http.ResponseWriter, r *http.Request, path, ctype string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w)
		return
	}
	b, err := assets.ReadFile(path)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "Not found"})
		return
	}
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("Content-Length", strconv.Itoa(len(b)))
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(b)
}

func (a *App) handleCover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w)
		return
	}
	name, err := url.PathUnescape(strings.TrimPrefix(r.URL.Path, "/covers/"))
	if err != nil || name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "Not found"})
		return
	}
	b, err := assets.ReadFile("covers/" + name)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "Not found"})
		return
	}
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

func (a *App) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "服务器内部错误"})
			}
		}()
		p := r.URL.Path
		switch {
		case p == "/" || p == "/index.html":
			a.serveWeb(w, r, "web/index.html", "text/html; charset=utf-8")
		case p == "/style.css":
			a.serveWeb(w, r, "web/style.css", "text/css; charset=utf-8")
		case p == "/splash.css":
			a.serveWeb(w, r, "web/splash.css", "text/css; charset=utf-8")
		case p == "/app-icon.png":
			a.serveWeb(w, r, "web/app-icon.png", "image/png")
		case strings.HasPrefix(p, "/plat-") && strings.HasSuffix(p, ".webp"):
			a.serveWeb(w, r, "web"+p, "image/webp")
		case p == "/api/avatar":
			a.handleAvatar(w, r)
		case p == "/app.js":
			a.serveWeb(w, r, "web/app.js", "text/javascript; charset=utf-8")
		case strings.HasPrefix(p, "/covers/"):
			a.handleCover(w, r)
		case strings.HasPrefix(p, "/api/casefront/"):
			a.handleCaseFront(w, r)
		case p == "/api/ping":
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "app": appID, "version": appVersion})
		case p == "/api/meta":
			if r.Method != http.MethodGet {
				methodNotAllowed(w)
				return
			}
			b, err := assets.ReadFile("meta.json")
			if err != nil {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": "Not found"})
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(b)
		case p == "/api/records":
			switch r.Method {
			case http.MethodGet:
				a.handleList(w, r)
			case http.MethodPost:
				a.handleAdd(w, r)
			default:
				methodNotAllowed(w)
			}
		case strings.HasPrefix(p, "/api/records/"):
			rawID := strings.TrimPrefix(p, "/api/records/")
			id, err := url.PathUnescape(rawID)
			if err != nil || id == "" || strings.Contains(id, "/") {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": "记录不存在"})
				return
			}
			switch r.Method {
			case http.MethodPut, http.MethodPatch:
				a.handleUpdate(w, r, id)
			case http.MethodDelete:
				a.handleDelete(w, r, id)
			default:
				methodNotAllowed(w)
			}
		case p == "/api/import":
			if r.Method != http.MethodPost {
				methodNotAllowed(w)
				return
			}
			a.handleImport(w, r)
		case p == "/api/export":
			if r.Method != http.MethodGet {
				methodNotAllowed(w)
				return
			}
			a.handleExport(w, r)
		case p == "/api/sync/preview":
			if r.Method != http.MethodPost {
				methodNotAllowed(w)
				return
			}
			a.handleSyncPreview(w, r)
		case p == "/api/sync/apply":
			if r.Method != http.MethodPost {
				methodNotAllowed(w)
				return
			}
			a.handleSyncApply(w, r)
		case p == "/api/sync/pull/preview":
			if r.Method != http.MethodPost {
				methodNotAllowed(w)
				return
			}
			a.handleSyncPullPreview(w, r)
		case p == "/api/sync/pull/apply":
			if r.Method != http.MethodPost {
				methodNotAllowed(w)
				return
			}
			a.handleSyncPullApply(w, r)
		case p == "/api/ai/config":
			if r.Method != http.MethodGet && r.Method != http.MethodPost {
				methodNotAllowed(w)
				return
			}
			a.handleAIConfig(w, r)
		case p == "/api/ai/preview":
			if r.Method != http.MethodPost {
				methodNotAllowed(w)
				return
			}
			a.handleAIPreview(w, r)
		case p == "/api/ai/apply":
			if r.Method != http.MethodPost {
				methodNotAllowed(w)
				return
			}
			a.handleAIApply(w, r)
		case p == "/api/remote/login":
			if r.Method != http.MethodPost {
				methodNotAllowed(w)
				return
			}
			a.handleRemoteLogin(w, r)
		case p == "/api/remote/search":
			if r.Method != http.MethodGet {
				methodNotAllowed(w)
				return
			}
			a.handleRemoteSearch(w, r)
		case p == "/api/igdb/search":
			if r.Method != http.MethodPost {
				methodNotAllowed(w)
				return
			}
			a.handleIGDBSearch(w, r)
		case p == "/api/igdb/test":
			if r.Method != http.MethodPost {
				methodNotAllowed(w)
				return
			}
			a.handleIGDBTest(w, r)
		case p == "/api/igdb/config":
			if r.Method != http.MethodGet && r.Method != http.MethodPost {
				methodNotAllowed(w)
				return
			}
			a.handleIGDBConfig(w, r)
		case p == "/api/pxpal/config":
			if r.Method != http.MethodGet && r.Method != http.MethodPost {
				methodNotAllowed(w)
				return
			}
			a.handlePxPalConfig(w, r)
		case p == "/api/about":
			if r.Method != http.MethodGet {
				methodNotAllowed(w)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"app":        appID,
				"version":    appVersion,
				"dataPath":   a.dataPath,
				"configPath": configFilePath(a.dataPath),
			})
		case p == "/api/open-url":
			if r.Method != http.MethodPost {
				methodNotAllowed(w)
				return
			}
			b, err := readBody(r, 64<<10)
			if err != nil {
				writeStoreError(w, err)
				return
			}
			var req struct {
				URL string `json:"url"`
			}
			if err := json.Unmarshal(b, &req); err != nil {
				writeStoreError(w, verr("请求格式不正确"))
				return
			}
			target, ok := allowedExternalURL(req.URL)
			if !ok {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "不支持的链接"})
				return
			}
			openBrowser(target)
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		case p == "/api/quit":
			if r.Method != http.MethodPost {
				methodNotAllowed(w)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
			go func() {
				time.Sleep(250 * time.Millisecond)
				os.Exit(0)
			}()
		default:
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "Not found"})
		}
	})
}

func (a *App) handleList(w http.ResponseWriter, r *http.Request) {
	recs := a.store.List()
	views := make([]RecordView, 0, len(recs))
	for _, rec := range recs {
		views = append(views, a.view(rec))
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": views})
}

func (a *App) handleAdd(w http.ResponseWriter, r *http.Request) {
	b, err := readBody(r, 1<<20)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	m, err := decodeObject(b)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	rec, err := a.store.Add(m)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"record": a.view(rec)})
}

func (a *App) handleUpdate(w http.ResponseWriter, r *http.Request, id string) {
	b, err := readBody(r, 1<<20)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	m, err := decodeObject(b)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	rec, err := a.store.Update(id, m)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"record": a.view(rec)})
}

func (a *App) handleDelete(w http.ResponseWriter, r *http.Request, id string) {
	queuedRemoteDelete, err := a.store.Delete(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                  true,
		"pendingRemoteDelete": queuedRemoteDelete,
	})
}

func (a *App) handleImport(w http.ResponseWriter, r *http.Request) {
	b, err := readBody(r, 64<<20)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	count, backup, err := a.store.Import(b)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "count": count, "backup": backup})
}

func (a *App) handleExport(w http.ResponseWriter, r *http.Request) {
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format != "" && format != "json" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "不支持的导出格式（仅支持 JSON）"})
		return
	}
	stamp := time.Now().Format("20060102-150405")
	b, err := a.store.ExportJSON()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "导出失败：" + err.Error()})
		return
	}
	filename := fmt.Sprintf("pxpal-discs-%s.json", stamp)
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	h.Set("Content-Length", strconv.Itoa(len(b)))
	h.Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(b)
}

// ---------- 增量同步到 PxPal ----------

type syncPreviewRequest struct {
	BaseURL string `json:"baseUrl"`
	Pin     string `json:"pin"`
}

type syncUpdateView struct {
	Record  RecordView    `json:"record"`
	Changes []fieldChange `json:"changes"`
}

type syncFailure struct {
	Action   string `json:"action"`
	GameName string `json:"gameName"`
	Platform string `json:"platform"`
	Error    string `json:"error"`
}

// handleSyncPreview 登录 PxPal、读取远端收藏、计算新增 / 修改 / 删除清单，仅预览不写入。
func (a *App) handleSyncPreview(w http.ResponseWriter, r *http.Request) {
	b, err := readBody(r, 1<<20)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	var req syncPreviewRequest
	if err := json.Unmarshal(b, &req); err != nil {
		writeStoreError(w, verr("请求格式不正确"))
		return
	}
	base, err := normalizeBaseURL(req.BaseURL)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	pin := strings.TrimSpace(req.Pin)
	if pin == "" {
		writeStoreError(w, verr("请填写 PxPal 登录 PIN"))
		return
	}
	token, err := a.sync.login(base, pin)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	a.sync.setAuth(base, token)
	a.syncAvatar(base, token)
	remote, err := a.sync.fetchDiskRecords(base, token)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	local := a.store.List()
	plan := planPush(local, remote, a.store.PendingDeletes(), base)
	items := make([]syncItem, 0, len(plan.ToAdd)+len(plan.ToUpdate)+len(plan.ToDelete))
	items = append(items, plan.ToAdd...)
	items = append(items, plan.ToUpdate...)
	items = append(items, plan.ToDelete...)
	a.sync.setSession(&syncSession{BaseURL: base, Token: token, Plan: items, Matches: plan.Matches, CreatedAt: time.Now()})

	addItems := make([]RecordView, 0, len(plan.ToAdd))
	for _, it := range plan.ToAdd {
		addItems = append(addItems, a.view(it.Record))
	}
	updateItems := make([]syncUpdateView, 0, len(plan.ToUpdate))
	for _, it := range plan.ToUpdate {
		updateItems = append(updateItems, syncUpdateView{Record: a.view(it.Record), Changes: it.Changes})
	}
	deleteItems := make([]RecordView, 0, len(plan.ToDelete))
	for _, it := range plan.ToDelete {
		deleteItems = append(deleteItems, a.view(it.Record))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                  true,
		"baseUrl":             base,
		"localCount":          len(local),
		"remoteCount":         len(remote),
		"toAddCount":          len(plan.ToAdd),
		"toUpdateCount":       len(plan.ToUpdate),
		"toDeleteCount":       len(plan.ToDelete),
		"existingCount":       plan.Existing,
		"remoteOnlyCount":     plan.RemoteOnly,
		"deferredDeleteCount": plan.DeferredDelete,
		"toAdd":               addItems,
		"toUpdate":            updateItems,
		"toDelete":            deleteItems,
	})
}

// handleSyncApply 把预览时确认过的增量清单写入 PxPal：
// 新增记录逐条 POST，已有记录逐条更新（PUT/PATCH），已确认的删除项逐条 DELETE；
// 成功后回写远端 id 便于后续继续定位。
func (a *App) handleSyncApply(w http.ResponseWriter, r *http.Request) {
	sess := a.sync.getSession()
	if sess == nil || sess.Token == "" || time.Since(sess.CreatedAt) > 15*time.Minute {
		a.sync.clearSession()
		writeStoreError(w, verr("请先预览增量（预览不存在或已过期）"))
		return
	}
	a.sync.clearSession()

	// 预览时已经匹配到的记录，即使内容没变也保存远端 id 和所属地址。
	for _, m := range sess.Matches {
		_, _ = a.store.SetPxPalLink(m.LocalID, m.RemoteID, sess.BaseURL)
	}

	added, updated, deleted := 0, 0, 0
	completedDeletes := make([]string, 0)
	failed := make([]syncFailure, 0)
	for i, item := range sess.Plan {
		rec := item.Record
		fail := func(msg string) {
			failed = append(failed, syncFailure{
				Action: item.Action, GameName: rec.GameName, Platform: rec.Platform, Error: msg,
			})
		}
		var st int
		var b []byte
		var err error
		switch item.Action {
		case "update":
			if strings.TrimSpace(item.RemoteID) == "" {
				fail("PxPal 未返回该记录 ID，无法更新；请先在 PxPal 中确认记录存在后重试")
				continue
			}
			st, b, err = a.sync.updateRemoteDisk(sess.BaseURL, sess.Token, item.RemoteID, rec)
		case "delete":
			if strings.TrimSpace(item.RemoteID) == "" {
				fail("缺少 PxPal 记录 ID，无法删除")
				continue
			}
			st, b, err = a.sync.deleteRemoteDisk(sess.BaseURL, sess.Token, item.RemoteID)
		default:
			st, b, err = a.sync.call(http.MethodPost, sess.BaseURL+"/api/disks", sess.Token, buildRemoteAddPayload(rec))
		}
		if err != nil {
			fail("网络请求失败：" + err.Error())
			continue
		}
		if st == http.StatusUnauthorized {
			fail("登录已失效，请重新预览同步")
			for _, rest := range sess.Plan[i+1:] {
				failed = append(failed, syncFailure{
					Action: rest.Action, GameName: rest.Record.GameName, Platform: rest.Record.Platform,
					Error: "登录已失效，请重新预览同步",
				})
			}
			break
		}
		if item.Action == "delete" {
			// 404 表示远端已经不存在，同样算删除完成。
			if st != http.StatusNotFound && (st < 200 || st >= 300) {
				fail(remoteErrMessage(st, b))
				continue
			}
			deleted++
			completedDeletes = append(completedDeletes, item.RemoteID)
			continue
		}
		if st < 200 || st >= 300 {
			fail(remoteErrMessage(st, b))
			continue
		}
		if item.Action == "update" {
			updated++
		} else {
			added++
		}
		if id := extractRemoteID(b); id != "" {
			_, _ = a.store.SetPxPalLink(item.LocalID, id, sess.BaseURL)
		}
	}
	// 删除成功的项从待同步清单移除；写盘失败时保留，下一次推送会按 404 完成清理。
	if len(completedDeletes) > 0 {
		_ = a.store.RemovePendingDeletes(completedDeletes)
	}
	// 新增接口若没有返回 id，重新读取一次远端列表补齐对应关系（失败不影响已完成的写入）。
	if added > 0 || updated > 0 {
		a.refreshPxPalIDs(sess.BaseURL, sess.Token)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"planned": len(sess.Plan),
		"added":   added,
		"updated": updated,
		"deleted": deleted,
		"failed":  failed,
	})
}

// refreshPxPalIDs 读取一次 PxPal 收藏，把本地记录对应到的远端 id 补写回本地。
// 这是尽力而为的辅助步骤：失败时只保留原有映射，不影响已经完成的同步。
func (a *App) refreshPxPalIDs(baseURL, token string) {
	remote, err := a.sync.fetchDiskRecords(baseURL, token)
	if err != nil {
		return
	}
	local := a.store.List()
	indexes := matchRecords(local, remote)
	for i, lr := range local {
		j := indexes[i]
		if j < 0 {
			continue
		}
		if remote[j].PxPalID != "" {
			_, _ = a.store.SetPxPalLink(lr.ID, remote[j].PxPalID, baseURL)
		}
	}
}

// ---------- PxPal 游戏库搜索（添加游戏盘用） ----------

// handleRemoteLogin 登录 PxPal 并保存会话，供游戏库搜索使用。
func (a *App) handleRemoteLogin(w http.ResponseWriter, r *http.Request) {
	b, err := readBody(r, 1<<20)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	var req syncPreviewRequest
	if err := json.Unmarshal(b, &req); err != nil {
		writeStoreError(w, verr("请求格式不正确"))
		return
	}
	base, err := normalizeBaseURL(req.BaseURL)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	pin := strings.TrimSpace(req.Pin)
	if pin == "" {
		writeStoreError(w, verr("请填写 PxPal 登录 PIN"))
		return
	}
	token, err := a.sync.login(base, pin)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	a.sync.setAuth(base, token)
	a.syncAvatar(base, token)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "baseUrl": base})
}

// handleRemoteSearch 透传 PxPal 的 /api/games?q= 游戏库搜索。
func (a *App) handleRemoteSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeJSON(w, http.StatusOK, map[string]any{"games": []any{}})
		return
	}
	auth := a.sync.getAuth()
	if auth == nil || auth.Token == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "尚未连接 PxPal 游戏库：请先填写地址和 PIN 连接",
			"code":  "not-connected",
		})
		return
	}
	st, b, err := a.sync.call(http.MethodGet, auth.BaseURL+"/api/games?q="+url.QueryEscape(q), auth.Token, nil)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "无法连接 PxPal（" + err.Error() + "）",
			"code":  "network",
		})
		return
	}
	if st == http.StatusUnauthorized {
		a.sync.clearAuth()
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "PxPal 登录已失效，请重新连接",
			"code":  "auth-expired",
		})
		return
	}
	if st < 200 || st >= 300 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "搜索失败：" + remoteErrMessage(st, b),
			"code":  "remote",
		})
		return
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "PxPal 返回的搜索结果格式异常", "code": "remote"})
		return
	}
	list, ok := v.([]any)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "PxPal 返回的搜索结果格式异常", "code": "remote"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"games": list})
}

// ---------- 从 PxPal 同步到本软件（拉取） ----------

// handleSyncPullPreview 计算从 PxPal 拉取到本地的增量计划（只预览，不写入本地）。
func (a *App) handleSyncPullPreview(w http.ResponseWriter, r *http.Request) {
	b, err := readBody(r, 1<<20)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	var req syncPreviewRequest
	if err := json.Unmarshal(b, &req); err != nil {
		writeStoreError(w, verr("请求格式不正确"))
		return
	}
	base, err := normalizeBaseURL(req.BaseURL)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	pin := strings.TrimSpace(req.Pin)
	if pin == "" {
		writeStoreError(w, verr("请填写 PxPal 登录 PIN"))
		return
	}
	token, err := a.sync.login(base, pin)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	a.sync.setAuth(base, token)
	a.syncAvatar(base, token)
	remote, err := a.sync.fetchDiskRecords(base, token)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	local := a.store.List()
	plan := planPull(local, remote, a.store.PendingDeletes(), base)
	pendingKept, pendingOther := 0, 0
	for _, p := range plan.RemainingPending {
		if baseURLMatches(p.BaseURL, base) {
			pendingKept++
		} else {
			pendingOther++
		}
	}
	a.sync.setPullSession(&pullSession{
		BaseURL: base, Token: token, Records: plan.Records, RemainingPending: plan.RemainingPending,
		Added: plan.Added, Updated: plan.Updated, Deleted: plan.Deleted, Kept: plan.Kept,
		CreatedAt: time.Now(),
	})
	views := make([]map[string]any, 0, len(plan.Items))
	for _, it := range plan.Items {
		views = append(views, map[string]any{
			"action": it.Action, "record": a.view(it.Record), "changes": it.Changes,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                            true,
		"baseUrl":                       base,
		"localCount":                    len(local),
		"remoteCount":                   len(remote),
		"toAddCount":                    plan.Added,
		"toUpdateCount":                 plan.Updated,
		"toDeleteCount":                 plan.Deleted,
		"keepLocalCount":                plan.Kept,
		"pendingRemoteDeleteCount":      pendingKept,
		"otherServerPendingDeleteCount": pendingOther,
		"items":                         views,
	})
}

// handleSyncPullApply 应用上次预览过的“PxPal → 本软件”计划（替换本地数据，替换前自动备份）。
func (a *App) handleSyncPullApply(w http.ResponseWriter, r *http.Request) {
	sess := a.sync.getPullSession()
	if sess == nil || time.Since(sess.CreatedAt) > 15*time.Minute {
		a.sync.clearPullSession()
		writeStoreError(w, verr("请先预览从 PxPal 拉取的增量（预览不存在或已过期）"))
		return
	}
	a.sync.clearPullSession()
	if err := a.store.ReplaceAllWithPending(sess.Records, sess.RemainingPending); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "count": len(sess.Records),
		"added": sess.Added, "updated": sess.Updated, "deleted": sess.Deleted, "kept": sess.Kept,
	})
}

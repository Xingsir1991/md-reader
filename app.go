package main

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	appName          = "MD 阅读器"
	defaultWinWidth  = 1280
	defaultWinHeight = 820
	minWinWidth      = 760
	minWinHeight     = 520

	// localFilePrefix 文档里的本地图片在 WebView 中的访问前缀。这些路径不存在于内嵌资源里，
	// Wails 资源服务器找不到文件时才会把请求转交给 serveLocalFile。
	localFilePrefix = "/__local/"

	// maxImageSize 走 IPC 兜底通道的图片大小上限
	maxImageSize = 8 << 20

	// singleInstanceID 单实例锁的标识；换一个字符串即可与其它 Wails 应用互不影响
	singleInstanceID = "md-reader-7c2e9a41-5b3d-4f6a-9e8b-1d2c3b4a5f60"

	// uiReadyTimeout DOM 就绪后最多等前端这么久，超时就先把窗口显示出来
	uiReadyTimeout = 3 * time.Second
)

var errNoWorkspace = errors.New("还没有打开文件夹")

// Bootstrap 前端启动时一次性拿到的信息
type Bootstrap struct {
	Workspace   string       `json:"workspace"` // 上次打开的工作区，可能已被删除，前端需容错
	Recent      []RecentItem `json:"recent"`
	StartupPath string       `json:"startupPath"` // 命令行参数带入的路径（目录或文档），没有则为空
}

// OpenedWorkspace 一次工作区扫描的结果
type OpenedWorkspace struct {
	Root     string    `json:"root"`
	Tree     *TreeNode `json:"tree"`
	DocCount int       `json:"docCount"`
	LastDoc  string    `json:"lastDoc"` // 上次在这个工作区读到的文档；没读过或已不存在则为空
	ScanMs   int64     `json:"scanMs"`
}

// OpenPathResult OpenPath 的结果：切换了工作区时 Workspace 非空，能当文档打开时 Doc 非空
type OpenPathResult struct {
	Workspace *OpenedWorkspace `json:"workspace"`
	Doc       *DocContent      `json:"doc"`
}

// App 是 Wails 绑定给前端调用的入口：持有工作区快照、文档监听器和持久化状态
type App struct {
	mu          sync.RWMutex // 保护 ctx 与 ws：Wails 把每次前端调用放在独立的 goroutine 里执行
	ctx         context.Context
	ws          *workspace
	store       *appStore
	watcher     *docWatcher
	startupPath string
	// showOnce 保证窗口只显示一次
	showOnce sync.Once
}

func NewApp(store *appStore, startupPath string) *App {
	app := &App{store: store, startupPath: startupPath}
	app.watcher = newDocWatcher(app.onDocChanged)
	return app
}

// ---------- 生命周期 ----------

func (a *App) startup(ctx context.Context) {
	a.mu.Lock()
	a.ctx = ctx
	a.mu.Unlock()
}

// domReady 网页 DOM 就绪后先把窗口放回上次的位置。此时文档还在异步加载，所以先不显示窗口，
// 等前端渲染完首屏再由 MarkUIReady 显示；前端迟迟没动静时由兜底定时器显示，窗口不会一直不出现。
func (a *App) domReady(ctx context.Context) {
	a.restoreWindowPosition()
	time.AfterFunc(uiReadyTimeout, a.showWindow)
}

// MarkUIReady 前端首屏内容渲染完成后调用，此时才显示窗口。
// 配合 StartHidden 使用，用户看到的是"窗口直接出现在上次的位置、内容已经就绪"，
// 而不是先居中、先闪一下空页面。
func (a *App) MarkUIReady() {
	a.showWindow()
}

// showWindow 保证窗口只显示一次（前端通知与兜底定时器可能先后都会触发）
func (a *App) showWindow() {
	a.showOnce.Do(func() { runtime.WindowShow(a.needContext()) })
}

// beforeClose 关窗前记下窗口形态；返回 false 表示同意关闭
func (a *App) beforeClose(ctx context.Context) bool {
	a.saveWindowState(ctx)
	return false
}

func (a *App) shutdown(context.Context) {
	a.watcher.stop()
}

// onDocChanged 正在阅读的文档被外部修改或删除时通知前端
func (a *App) onDocChanged(rel string, deleted bool) {
	ctx := a.currentContext()
	if ctx == nil {
		return
	}
	if deleted {
		runtime.EventsEmit(ctx, "doc:deleted", rel)
		return
	}
	runtime.EventsEmit(ctx, "doc:changed", rel)
}

// onSecondInstanceLaunch 程序已在运行时用户又双击了图标（或用"打开方式"传入文档）：
// 把参数转交给已运行的实例，由它来打开
func (a *App) onSecondInstanceLaunch(data options.SecondInstanceData) {
	ctx := a.currentContext()
	if ctx == nil {
		return
	}
	runtime.WindowShow(ctx)
	runtime.WindowUnminimise(ctx)
	runtime.EventsEmit(ctx, "open-path", firstPathArg(data.Args))
}

// ---------- 绑定给前端的方法 ----------

// GetBootstrap 返回启动信息
func (a *App) GetBootstrap() Bootstrap {
	state := a.store.snapshot()
	return Bootstrap{Workspace: state.Workspace, Recent: state.Recent, StartupPath: a.startupPath}
}

// PickWorkspace 弹出目录选择框并打开选中的文件夹；用户取消时返回 nil
func (a *App) PickWorkspace() (*OpenedWorkspace, error) {
	dir, err := runtime.OpenDirectoryDialog(a.needContext(), runtime.OpenDialogOptions{
		Title:            "选择存放文档的文件夹",
		DefaultDirectory: a.defaultDialogDir(),
	})
	if err != nil {
		return nil, errors.New("打开文件夹选择框失败：" + err.Error())
	}
	if dir == "" {
		return nil, nil
	}
	return a.OpenWorkspace(dir)
}

// OpenWorkspace 把文件夹设为当前工作区：扫描目录树、记入最近列表并落盘
func (a *App) OpenWorkspace(dir string) (*OpenedWorkspace, error) {
	abs, err := canonicalDir(dir)
	if err != nil {
		return nil, err
	}
	opened, err := a.scanWorkspace(abs, nil)
	if err != nil {
		return nil, err
	}
	a.watcher.stop()
	_ = a.store.update(func(st *AppState) { st.touchRecent(abs) })
	return opened, nil
}

// GetTree 重新扫描当前工作区，用于刷新侧边栏（新建、删除、改名文档之后）
func (a *App) GetTree() (*OpenedWorkspace, error) {
	ws := a.currentWorkspace()
	if ws == nil {
		return nil, errNoWorkspace
	}
	return a.scanWorkspace(ws.root, ws)
}

// ReadDoc 读取一篇文档，并记住"读到了这一篇"、开始关注它的变化
func (a *App) ReadDoc(relPath string) (*DocContent, error) {
	ws := a.currentWorkspace()
	if ws == nil {
		return nil, errNoWorkspace
	}
	// 直接路径上没有时，再按站点根相对地址到 docs/、public/ 等目录下找（见 workspace.locate）
	abs, err := ws.locate(relPath)
	if err != nil {
		return nil, err
	}
	doc, err := readDoc(abs)
	if err != nil {
		return nil, errors.New("读取文档失败：" + err.Error())
	}
	doc.Path = ws.relPath(abs)
	root := ws.root
	_ = a.store.update(func(st *AppState) { st.setLastDoc(root, doc.Path) })
	_ = a.watcher.watch(abs, doc.Path)
	return doc, nil
}

// OpenPath 打开一个路径（拖放、命令行参数、最近列表都会走到这里）：
// 是文件夹就切换工作区；是文档且已在当前工作区内就只切换文档，否则以它所在目录为工作区
func (a *App) OpenPath(target string) (*OpenPathResult, error) {
	abs, err := canonicalPath(target)
	if err != nil {
		return nil, err
	}
	result := &OpenPathResult{}

	info, err := os.Stat(abs)
	if err != nil {
		return nil, errors.New("路径不存在：" + target)
	}
	if info.IsDir() {
		ws := a.currentWorkspace()
		if ws == nil || !samePath(ws.root, abs) {
			if result.Workspace, err = a.OpenWorkspace(abs); err != nil {
				return nil, err
			}
		}
		return result, nil
	}
	if !isDocName(abs) {
		return nil, errors.New("只能打开文件夹或 Markdown 文档：" + filepath.Base(abs))
	}

	ws := a.currentWorkspace()
	if ws != nil && ws.contains(abs) {
		if result.Doc, err = a.ReadDoc(ws.relPath(abs)); err != nil {
			return nil, err
		}
		return result, nil
	}
	if result.Workspace, err = a.OpenWorkspace(filepath.Dir(abs)); err != nil {
		return nil, err
	}
	if result.Doc, err = a.ReadDoc(filepath.Base(abs)); err != nil {
		return nil, err
	}
	return result, nil
}

// Search 在当前工作区的所有文档里做全文搜索（不区分大小写）
func (a *App) Search(query string) (*SearchResults, error) {
	ws := a.currentWorkspace()
	if ws == nil {
		return nil, errNoWorkspace
	}
	result := searchDocs(ws.root, ws.docs, query)
	return &result, nil
}

// OpenExternal 用系统默认程序打开工作区内的某个文件
func (a *App) OpenExternal(relPath string) error {
	abs, err := a.resolveExisting(relPath)
	if err != nil {
		return err
	}
	if isExecutableName(abs) {
		return errors.New("出于安全考虑不直接运行这类文件，请在资源管理器中打开：" + filepath.Base(abs))
	}
	return openWithSystem(abs)
}

// RevealInExplorer 在资源管理器里定位到工作区内的某个文件或文件夹（空路径即工作区根目录）
func (a *App) RevealInExplorer(relPath string) error {
	abs, err := a.resolveExisting(relPath)
	if err != nil {
		return err
	}
	return revealInExplorer(abs)
}

// OpenURL 用系统浏览器打开外部链接。只放行 http / https / mailto，
// 文档里的链接不可能借此调用本地程序
func (a *App) OpenURL(target string) error {
	location, ok := webURLForSystem(target)
	if !ok {
		return errors.New("不允许打开的链接：" + target)
	}
	return openWithSystem(location)
}

// CopyText 把文本写入系统剪贴板
func (a *App) CopyText(text string) error {
	return runtime.ClipboardSetText(a.needContext(), text)
}

// ReadImage 把工作区内的一张图片读成 data URL。正常情况下图片走 serveLocalFile 的资源通道，
// 这里只是图片加载失败时的兜底
func (a *App) ReadImage(relPath string) (string, error) {
	abs, err := a.resolveExisting(relPath)
	if err != nil {
		return "", err
	}
	file, err := os.Open(abs)
	if err != nil {
		return "", errors.New("打不开图片：" + err.Error())
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxImageSize+1))
	if err != nil || len(data) > maxImageSize {
		return "", errors.New("图片过大或无法读取")
	}
	mimeType := http.DetectContentType(data)
	if !strings.HasPrefix(mimeType, "image/") {
		return "", errors.New("不是图片文件：" + filepath.Base(abs))
	}
	return "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

// ---------- 内部实现 ----------

// scanWorkspace 扫描目录树并把它设为当前工作区。
// refreshing 不为 nil 表示这是在刷新它：扫描的那段时间里工作区可能已经被切换（比如用户刚在对话框里选了新文件夹），
// 这时扫到的是旧文件夹的目录树，不能把工作区又换回去
func (a *App) scanWorkspace(root string, refreshing *workspace) (*OpenedWorkspace, error) {
	start := time.Now()
	tree, docs, err := buildTree(root)
	if err != nil {
		return nil, errors.New("扫描文件夹失败：" + err.Error())
	}
	a.mu.Lock()
	if refreshing == nil || a.ws == refreshing {
		a.ws = &workspace{root: root, tree: tree, docs: docs}
	}
	a.mu.Unlock()

	opened := &OpenedWorkspace{
		Root:     root,
		Tree:     tree,
		DocCount: len(docs),
		ScanMs:   time.Since(start).Milliseconds(),
	}
	// 上次读到的文档可能已经被删掉，只有确实还在时才还原
	lastDoc := a.store.lastDocOf(root)
	for _, doc := range docs {
		if doc == lastDoc {
			opened.LastDoc = lastDoc
			break
		}
	}
	return opened, nil
}

// serveLocalFile 把文档引用的本地图片提供给 WebView：<localFilePrefix>工作区内的相对路径
func (a *App) serveLocalFile(w http.ResponseWriter, r *http.Request) {
	ws := a.currentWorkspace()
	if ws == nil {
		http.NotFound(w, r)
		return
	}
	abs, err := ws.locate(strings.TrimPrefix(r.URL.Path, localFilePrefix))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	file, err := os.Open(abs)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	// 不让 WebView 缓存：图片在磁盘上被替换后，重新打开文档应立即显示新图
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
}

func (a *App) currentWorkspace() *workspace {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.ws
}

func (a *App) currentContext() context.Context {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.ctx
}

func (a *App) needContext() context.Context {
	if ctx := a.currentContext(); ctx != nil {
		return ctx
	}
	return context.Background()
}

// resolveExisting 把相对路径解析成工作区内确实存在的路径（文件或文件夹）
func (a *App) resolveExisting(relPath string) (string, error) {
	ws := a.currentWorkspace()
	if ws == nil {
		return "", errNoWorkspace
	}
	abs, err := ws.locate(relPath)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(abs); err != nil {
		return "", errors.New("文件不存在：" + relPath)
	}
	return abs, nil
}

// defaultDialogDir 目录选择框的起始目录：优先上一次打开的工作区
func (a *App) defaultDialogDir() string {
	ws := a.currentWorkspace()
	if ws == nil {
		return ""
	}
	return ws.root
}

// saveWindowState 关窗前记下窗口形态。最大化/全屏/最小化时读到的尺寸不是用户平时用的尺寸，
// 这种情况下只记"是否最大化"的标记，尺寸沿用之前保存的值
func (a *App) saveWindowState(ctx context.Context) {
	maximised := runtime.WindowIsMaximised(ctx)
	if maximised || runtime.WindowIsFullscreen(ctx) || runtime.WindowIsMinimised(ctx) {
		_ = a.store.update(func(st *AppState) { st.Window.Maximised = maximised })
		return
	}
	width, height := runtime.WindowGetSize(ctx)
	x, y := runtime.WindowGetPosition(ctx)
	_ = a.store.update(func(st *AppState) {
		if width >= minWinWidth && height >= minWinHeight {
			st.Window.Width, st.Window.Height = width, height
		}
		st.Window.X, st.Window.Y, st.Window.HasPos = x, y, true
		st.Window.Maximised = false
	})
}

// restoreWindowPosition 把窗口放回上次关闭时的屏幕位置。上次的位置已经落在所有显示器之外时
// （比如拔掉了副屏）放弃还原，让窗口留在默认的居中位置
func (a *App) restoreWindowPosition() {
	window := a.store.snapshot().Window
	if !window.HasPos || window.Maximised {
		return
	}
	x, y, width, height := virtualScreen()
	if window.X < x || window.Y < y || window.X >= x+width || window.Y >= y+height {
		return
	}
	_ = moveMainWindowTo(window.X, window.Y)
}

// ---------- 路径与参数的辅助函数 ----------

var errEmptyPath = errors.New("路径为空")

// canonicalPath 把用户给的路径整理成绝对路径（允许带上引号，从资源管理器"复制为路径"得到的就是带引号的）
func canonicalPath(target string) (string, error) {
	target = strings.Trim(strings.TrimSpace(target), `"`)
	if target == "" {
		return "", errEmptyPath
	}
	abs, err := filepath.Abs(target)
	if err != nil {
		return "", errors.New("路径无效：" + target)
	}
	return abs, nil
}

// canonicalDir 在 canonicalPath 的基础上要求它是一个真实存在的文件夹
func canonicalDir(dir string) (string, error) {
	abs, err := canonicalPath(dir)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", errors.New("文件夹不存在：" + abs)
	}
	if !info.IsDir() {
		return "", errors.New("不是文件夹：" + abs)
	}
	return abs, nil
}

func isWebScheme(scheme string) bool {
	return scheme == "http" || scheme == "https" || scheme == "mailto"
}

// firstPathArg 从命令行参数里取出第一个像路径的参数，跳过程序自身和开关
func firstPathArg(args []string) string {
	for _, arg := range args {
		arg = strings.Trim(strings.TrimSpace(arg), `"`)
		if arg == "" || strings.HasPrefix(arg, "-") || strings.EqualFold(filepath.Ext(arg), ".exe") {
			continue
		}
		return arg
	}
	return ""
}

// startupPathFromArgs 把命令行参数里的路径解析成绝对路径；没传或路径不存在时返回空
func startupPathFromArgs(args []string) string {
	target := firstPathArg(args)
	if target == "" {
		return ""
	}
	abs, err := canonicalPath(target)
	if err != nil {
		return ""
	}
	if _, err := os.Stat(abs); err != nil {
		return ""
	}
	return abs
}

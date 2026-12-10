package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	configDirName  = "md-reader"
	configFileName = "config.json"
	maxRecent      = 10
)

// WindowState 窗口上次关闭时的形态，下次启动时照此还原。
// 尺寸是 Wails 的逻辑像素；坐标是屏幕物理像素，还原时直接走 Win32（见 win_windows.go）。
type WindowState struct {
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	X         int  `json:"x"`
	Y         int  `json:"y"`
	HasPos    bool `json:"hasPos"`
	Maximised bool `json:"maximised"`
}

// RecentItem 最近打开过的工作区；LastDoc 记录上次在里面读到了哪一篇
type RecentItem struct {
	Path     string `json:"path"`
	LastDoc  string `json:"lastDoc"`
	OpenedAt int64  `json:"openedAt"`
}

// AppState 需要跨启动保留的全部状态，整体落盘成一个 JSON
type AppState struct {
	Workspace string       `json:"workspace"`
	Recent    []RecentItem `json:"recent"`
	Window    WindowState  `json:"window"`
}

// touchRecent 把工作区挪到最近列表最前，并返回它上次读到的文档
func (st *AppState) touchRecent(root string) string {
	var lastDoc string
	updated := make([]RecentItem, 0, maxRecent)
	updated = append(updated, RecentItem{Path: root, OpenedAt: time.Now().UnixMilli()})
	for _, item := range st.Recent {
		if samePath(item.Path, root) {
			lastDoc = item.LastDoc
			continue
		}
		if len(updated) < maxRecent {
			updated = append(updated, item)
		}
	}
	st.Recent = updated
	st.Workspace = root
	return lastDoc
}

// lastDocOf 返回某个工作区上次读到的文档，没打开过则返回空
func (st *AppState) lastDocOf(root string) string {
	for _, item := range st.Recent {
		if samePath(item.Path, root) {
			return item.LastDoc
		}
	}
	return ""
}

// setLastDoc 记录"在这个工作区读到了哪一篇"，下次打开同一个文件夹时直接回到这篇
func (st *AppState) setLastDoc(root, rel string) {
	for i := range st.Recent {
		if samePath(st.Recent[i].Path, root) {
			st.Recent[i].LastDoc = rel
			return
		}
	}
}

func defaultState() AppState {
	return AppState{
		Recent: []RecentItem{},
		Window: WindowState{Width: defaultWinWidth, Height: defaultWinHeight},
	}
}

// appStore 负责 AppState 的读写与落盘。Wails 把每次前端调用放在独立的 goroutine 里执行，
// 所以状态一律在锁内读写，对外只给副本。
type appStore struct {
	mu    sync.Mutex
	path  string
	state AppState
}

func loadStore() *appStore {
	store := &appStore{path: configPath(), state: defaultState()}
	if data, err := os.ReadFile(store.path); err == nil {
		// 配置损坏时沿用默认值继续启动，不让一个 JSON 文件挡住整个应用
		_ = json.Unmarshal(data, &store.state)
	}
	store.state.normalizeWindow()
	return store
}

func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = "."
	}
	return filepath.Join(dir, configDirName, configFileName)
}

// normalizeWindow 把配置里不合法的窗口尺寸拉回可用范围，避免窗口小到看不见
func (st *AppState) normalizeWindow() {
	win := &st.Window
	if win.Width < minWinWidth || win.Width > 20000 {
		win.Width = defaultWinWidth
	}
	if win.Height < minWinHeight || win.Height > 20000 {
		win.Height = defaultWinHeight
	}
}

// snapshot 返回当前状态的副本，调用方可以随意持有
func (s *appStore) snapshot() AppState {
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.state
	state.Recent = append([]RecentItem(nil), s.state.Recent...)
	return state
}

// lastDocOf 返回某个工作区上次读到的文档（只读）
func (s *appStore) lastDocOf(root string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state.lastDocOf(root)
}

// update 在锁内修改状态并落盘。落盘失败不影响本次使用，只是下次启动记不住
func (s *appStore) update(fn func(st *AppState)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.state)
	return s.writeLocked()
}

// writeLocked 先写临时文件再改名，避免写到一半断电留下残缺的配置
func (s *appStore) writeLocked() error {
	data, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// samePath 比较 Windows 路径是否指向同一位置：不区分大小写，分隔符写法可以不一致
func samePath(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

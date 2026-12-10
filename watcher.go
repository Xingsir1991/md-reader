package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// watchSettleDelay 文件系统事件的防抖时间
const watchSettleDelay = 150 * time.Millisecond

// docWatcher 监听当前正在阅读的文档所在的目录，文档被外部程序修改或删除时回调通知前端。
// 监听"所在目录"而不是文件本身，是为了兼容编辑器"写临时文件再改名覆盖"的保存方式：
// 那样保存之后，针对单个文件的监听会失效，针对目录的监听不受影响。
type docWatcher struct {
	mu       sync.Mutex
	watcher  *fsnotify.Watcher
	dir      string // 正在监听的目录（绝对路径）
	name     string // 当前文档的文件名
	rel      string // 当前文档相对工作区的路径，回调时原样带回
	settle   *time.Timer
	onChange func(rel string, deleted bool)
}

func newDocWatcher(onChange func(rel string, deleted bool)) *docWatcher {
	return &docWatcher{onChange: onChange}
}

// watch 开始关注一篇文档。在同一目录内切换文档不会重建系统监听。
func (w *docWatcher) watch(absDoc, rel string) error {
	dir := filepath.Dir(absDoc)
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.watcher == nil || !samePath(w.dir, dir) {
		// 先切换目录监听，再记文档名：stopLocked 会把文档名一并清空，顺序反了就永远匹配不上事件
		w.stopLocked()
		watcher, err := fsnotify.NewWatcher()
		if err != nil {
			return err
		}
		if err := watcher.Add(dir); err != nil {
			watcher.Close()
			return err
		}
		w.watcher, w.dir = watcher, dir
		go w.listen(watcher)
	}
	w.rel = rel
	w.name = filepath.Base(absDoc)
	return nil
}

// listen 消费系统事件，只认"文件名与当前文档一致"的事件。事件在监听 goroutine 里到达，
// 所以读取 name 时同样要加锁。
func (w *docWatcher) listen(watcher *fsnotify.Watcher) {
	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			w.mu.Lock()
			mine := w.rel != "" && strings.EqualFold(filepath.Base(event.Name), w.name)
			w.mu.Unlock()
			if mine {
				w.scheduleCheck()
			}
		case _, ok := <-watcher.Errors:
			if !ok {
				return
			}
		}
	}
}

// scheduleCheck 一次保存往往触发"创建 + 多次写入"好几个事件，等它们平息后只检查一次
func (w *docWatcher) scheduleCheck() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.settle != nil {
		w.settle.Stop()
	}
	w.settle = time.AfterFunc(watchSettleDelay, w.check)
}

// check 事件平息后看一眼磁盘上的真实状态，再决定通知"已修改"还是"已删除"
func (w *docWatcher) check() {
	w.mu.Lock()
	rel, abs := w.rel, filepath.Join(w.dir, w.name)
	w.mu.Unlock()
	if rel == "" {
		return
	}
	_, err := os.Stat(abs)
	w.onChange(rel, errors.Is(err, fs.ErrNotExist))
}

// stop 停止关注当前文档（切换工作区或退出时调用）
func (w *docWatcher) stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stopLocked()
}

// stopLocked 关闭系统监听；Events / Errors 通道随之关闭，listen goroutine 会自行退出
func (w *docWatcher) stopLocked() {
	if w.settle != nil {
		w.settle.Stop()
		w.settle = nil
	}
	if w.watcher != nil {
		w.watcher.Close()
		w.watcher = nil
	}
	w.dir, w.name, w.rel = "", "", ""
}

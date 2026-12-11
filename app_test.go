package main

import (
	"os"
	"path/filepath"
	"testing"
)

// 选完文件夹后对话框关闭，主窗口重新获得焦点会触发一次目录树刷新；
// 这次刷新可能先读到旧工作区、等新工作区切换完才扫描结束，不能把工作区又换回去
func TestScanWorkspaceRefreshKeepsSwitch(t *testing.T) {
	app := &App{store: &appStore{state: defaultState()}}
	write := func(root, name string) {
		if err := os.WriteFile(filepath.Join(root, name), []byte("# 标题\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustScan := func(root string, refreshing *workspace) *OpenedWorkspace {
		t.Helper()
		opened, err := app.scanWorkspace(root, refreshing)
		if err != nil {
			t.Fatal(err)
		}
		return opened
	}
	oldRoot, newRoot := t.TempDir(), t.TempDir()
	write(oldRoot, "旧文档.md")
	write(newRoot, "新文档.md")

	mustScan(oldRoot, nil)
	stale := app.currentWorkspace()
	// 刷新读到旧工作区之后、扫描结束之前，用户选了新文件夹
	mustScan(newRoot, nil)
	refreshed := mustScan(oldRoot, stale)

	if current := app.currentWorkspace(); current == nil || !samePath(current.root, newRoot) {
		t.Fatalf("刷新把工作区换回了旧的：%+v", current)
	}
	// 返回的仍是旧文件夹的结果，前端发现根路径对不上会丢弃
	if !samePath(refreshed.Root, oldRoot) {
		t.Fatalf("刷新结果应为旧工作区，实际 %s", refreshed.Root)
	}

	// 没有发生切换时刷新照常生效：后来新建的文档出现在目录树里
	current := app.currentWorkspace()
	write(newRoot, "后来的文档.md")
	refreshed = mustScan(newRoot, current)
	if refreshed.DocCount != 2 {
		t.Fatalf("刷新后应有 2 篇文档，实际 %d", refreshed.DocCount)
	}
	if app.currentWorkspace() == current {
		t.Fatal("刷新后应换成新的扫描结果")
	}
}

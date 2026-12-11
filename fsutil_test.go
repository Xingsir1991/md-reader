package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNaturalLess(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"2_x.md", "10_x.md", true},
		{"10_x.md", "2_x.md", false},
		{"02_x.md", "10_x.md", true},
		{"1a", "1b", true},
		{"a.md", "a1.md", true},
		{"a1.md", "a.md", false},
		{"README.md", "readme.md", false},
		{"a.md", "B.md", true},
		{"B.md", "a.md", false},
		{"x", "xx", true},
	}
	for _, c := range cases {
		if got := naturalLess(c.a, c.b); got != c.want {
			t.Errorf("naturalLess(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestDecodeText(t *testing.T) {
	cases := []struct {
		name string
		in   []byte
		want string
	}{
		{"UTF-8 BOM + CRLF", []byte{0xEF, 0xBB, 0xBF, 'a', '\r', '\n', 'b'}, "a\nb"},
		{"孤立 CR", []byte("a\rb"), "a\nb"},
		{"GBK 中文", []byte{0xD6, 0xD0, 0xCE, 0xC4}, "中文"},
		{"纯 ASCII 原样", []byte("hello"), "hello"},
	}
	for _, c := range cases {
		if got := decodeText(c.in); got != c.want {
			t.Errorf("%s: decodeText = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestWorkspaceResolveStaysInsideRoot(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "ws")
	ws := &workspace{root: root}
	join := func(parts ...string) string { return filepath.Join(append([]string{root}, parts...)...) }

	inside := map[string]string{
		"":               root,
		"a/b.md":         join("a", "b.md"),
		`a\b.md`:         join("a", "b.md"),
		"../../x.md":     join("x.md"),
		"a/../.././x.md": join("x.md"),
	}
	for rel, want := range inside {
		got, err := ws.resolve(rel)
		if err != nil || got != want {
			t.Errorf("resolve(%q) = %q, %v; want %q, nil", rel, got, err, want)
		}
	}
	for _, rel := range []string{"C:/Windows/x.md", "a.md:hidden", "a\x00b"} {
		if got, err := ws.resolve(rel); err == nil {
			t.Errorf("resolve(%q) = %q, want error", rel, got)
		}
	}
}

func TestWorkspaceContains(t *testing.T) {
	root := t.TempDir()
	ws := &workspace{root: root}
	if !ws.contains(filepath.Join(root, "sub", "a.md")) {
		t.Error("工作区内的文件应判定为包含")
	}
	if !ws.contains(filepath.Join(root, "sub", "..", "a.md")) {
		t.Error("带 .. 但仍在工作区内的路径应判定为包含")
	}
	if ws.contains(filepath.Join(root, "..", "outside.md")) {
		t.Error("工作区外的文件不应判定为包含")
	}
	if ws.contains(filepath.Dir(root)) {
		t.Error("上级目录不应判定为包含")
	}
}

func TestWorkspaceLocateSiteRoots(t *testing.T) {
	root := t.TempDir()
	ws := &workspace{root: root}
	write := func(rel string) {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// 按 VitePress 的默认布局摆放：文档在 docs/，图片在 docs/public/
	write("README.md")
	write("docs/product/03-架构.md")
	write("docs/public/arch/platform-arch.svg")
	write("docs/assets/logo.png")

	cases := map[string]string{
		// 工作区根目录下按字面找得到的一律按字面，不到别处去猜
		"README.md":                          "README.md",
		"docs/public/arch/platform-arch.svg": "docs/public/arch/platform-arch.svg",
		// VitePress 写法：以 / 开头的地址相对于网站根目录，而不是项目根目录
		"/arch/platform-arch.svg": "docs/public/arch/platform-arch.svg",
		"/product/03-架构.md":       "docs/product/03-架构.md",
		// 多个站点根目录下都有时，靠前的目录优先
		"/assets/logo.png": "docs/assets/logo.png",
	}
	for rel, want := range cases {
		got, err := ws.locate(rel)
		if err != nil || got != filepath.Join(root, filepath.FromSlash(want)) {
			t.Errorf("locate(%q) = %q, %v; want %q, nil", rel, got, err, want)
		}
	}

	// 都找不到时返回按字面对应的路径，由调用方按"文件不存在"处理；越界与非法字符照样报错
	missing, err := ws.locate("/arch/missing.svg")
	if want := filepath.Join(root, "arch", "missing.svg"); err != nil || missing != want {
		t.Errorf("locate(缺失文件) = %q, %v; want %q, nil", missing, err, want)
	}
	if got, err := ws.locate("/arch/x.svg:hidden"); err == nil {
		t.Errorf("locate(带冒号的路径) = %q, want error", got)
	}
}

func TestBuildTreePrunesAndSorts(t *testing.T) {
	root := t.TempDir()
	mkdir := func(parts ...string) string {
		dir := filepath.Join(append([]string{root}, parts...)...)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	// 写文件前自动建好父目录，用例里不用逐个 mkdir
	write := func(parts ...string) {
		path := filepath.Join(append([]string{root}, parts...)...)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("read me.md")
	write("notes.txt")
	mkdir("a")
	write("a", "10.md")
	write("a", "2.md")
	mkdir("b", "deep")
	write(".hidden", "x.md")
	write("node_modules", "y.md")

	tree, docs, err := buildTree(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(tree.Children) != 2 {
		t.Fatalf("根目录下应只有 目录a + read me.md 两个节点，实际 %d 个", len(tree.Children))
	}
	dir := tree.Children[0]
	if !dir.IsDir || dir.Name != "a" || len(dir.Children) != 2 {
		t.Fatalf("目录 a 的结构不对: %+v", dir)
	}
	if dir.Children[0].Name != "2.md" || dir.Children[1].Name != "10.md" {
		t.Errorf("自然排序结果不对: %s, %s", dir.Children[0].Name, dir.Children[1].Name)
	}
	if strings.Join(docs, "|") != "a/2.md|a/10.md|read me.md" {
		t.Errorf("文档列表不对: %v", docs)
	}
}

func TestWatcherNotifiesChangeAndDelete(t *testing.T) {
	dir := t.TempDir()
	doc := filepath.Join(dir, "note.md")
	if err := os.WriteFile(doc, []byte("v1"), 0o644); err != nil {
		t.Fatal(err)
	}

	events := make(chan bool, 8)
	w := newDocWatcher(func(rel string, deleted bool) {
		if rel == "note.md" {
			events <- deleted
		}
	})
	defer w.stop()
	if err := w.watch(doc, "note.md"); err != nil {
		t.Fatal(err)
	}

	// 模拟编辑器"写临时文件再改名覆盖"的保存方式
	tmp := filepath.Join(dir, "note.tmp")
	if err := os.WriteFile(tmp, []byte("v2"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, doc); err != nil {
		t.Fatal(err)
	}
	if deleted := waitEvent(t, events); deleted {
		t.Error("文档被覆盖保存后应通知'已修改'，而不是'已删除'")
	}

	if err := os.Remove(doc); err != nil {
		t.Fatal(err)
	}
	if deleted := waitEvent(t, events); !deleted {
		t.Error("文档被删除后应通知'已删除'")
	}
}

func waitEvent(t *testing.T, events <-chan bool) bool {
	t.Helper()
	select {
	case deleted := <-events:
		return deleted
	case <-time.After(5 * time.Second):
		t.Fatal("等待文件变更通知超时")
		return false
	}
}

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSearchDocs(t *testing.T) {
	root := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.md", "# 标题\r\nHello World\r\nhello again\r\n")
	write("b.md", "这里没有关键词\n")
	got := searchDocs(root, []string{"a.md", "b.md", "missing.md"}, "  hello ")

	if len(got.Files) != 1 {
		t.Fatalf("应只有 1 个文件命中，实际 %d", len(got.Files))
	}
	file := got.Files[0]
	if file.Path != "a.md" || file.Name != "a.md" || file.Total != 2 {
		t.Errorf("文件结果不对: %+v", file)
	}
	if len(file.Matches) != 2 {
		t.Fatalf("应有 2 条命中，实际 %d", len(file.Matches))
	}
	// 第 2、3 行命中，行号从 1 开始
	if file.Matches[0].Line != 2 || file.Matches[0].Text != "Hello World" {
		t.Errorf("第 1 条命中不对: %+v", file.Matches[0])
	}
	if file.Matches[1].Line != 3 || file.Matches[1].Text != "hello again" {
		t.Errorf("第 2 条命中不对: %+v", file.Matches[1])
	}
	if got.Truncated {
		t.Error("未达到上限时不应标记 truncated")
	}
}

func TestSearchDocsEmptyQueryAndLimit(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := searchDocs(root, []string{"a.md"}, "   "); len(got.Files) != 0 {
		t.Errorf("空关键词不应有结果，实际 %d 个文件", len(got.Files))
	}
	if got := searchDocs(root, []string{"a.md"}, "x"); len(got.Files) != 1 {
		t.Errorf("应有 1 个文件命中，实际 %d", len(got.Files))
	}

	// 命中文件数达到上限后停止扫描
	docs := make([]string, 0, searchMaxFiles+5)
	for i := 0; i < searchMaxFiles+5; i++ {
		name := fmt.Sprintf("f%04d.md", i)
		if err := os.WriteFile(filepath.Join(root, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		docs = append(docs, name)
	}
	got := searchDocs(root, docs, "x")
	if len(got.Files) != searchMaxFiles || !got.Truncated {
		t.Errorf("达到上限后应停止并标记 truncated，实际 %d 个文件, truncated=%v", len(got.Files), got.Truncated)
	}
}

func TestSnippetKeepsHitVisible(t *testing.T) {
	prefix := strings.Repeat("甲", 400)
	line := "  " + prefix + "关键词" + strings.Repeat("乙", 400) + "  "
	got := snippet(line, "关键词")

	if !strings.Contains(got, "关键词") {
		t.Fatalf("摘要里必须包含命中位置: %q", got)
	}
	if runeCount(got) > searchSnippetRunes {
		t.Errorf("摘要长度 %d 超过上限 %d", runeCount(got), searchSnippetRunes)
	}
	if !strings.HasPrefix(got, "…") || !strings.HasSuffix(got, "…") {
		t.Errorf("两头被截断时应带省略号: %q", got[:5]+"..."+got[len(got)-5:])
	}
	if got := snippet("  短行关键词  ", "关键词"); got != "短行关键词" {
		t.Errorf("短行只需去空白: %q", got)
	}
}

func runeCount(s string) int { return len([]rune(s)) }

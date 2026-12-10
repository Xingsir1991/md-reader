package main

import "testing"

func TestIsExecutableName(t *testing.T) {
	cases := map[string]bool{
		// 大小写、路径前缀都不影响判断
		`C:\tools\Setup.EXE`: true,
		"安装包.msi":            true,
		"run.ps1":            true,
		"tool.js":            true,
		"快捷方式.lnk":           true,
		".exe":               true,
		// 普通文档、双重后缀、没有后缀的文件都不拦
		"笔记.md":             false,
		"report.pdf":        false,
		"doc.markdown":      false,
		"archive.tar.gz":    false,
		"notes.txt.bat.txt": false,
		"Makefile":          false,
		"figure.png":        false,
	}
	for name, want := range cases {
		if got := isExecutableName(name); got != want {
			t.Errorf("isExecutableName(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestWebURLForSystem(t *testing.T) {
	allowed := map[string]string{
		// 括号、感叹号、波浪号是维基类页面地址里的常见字符，必须原样放行
		"https://example.com/wiki/Page_(disambiguation)!~": "https://example.com/wiki/Page_(disambiguation)!~",
		// 查询串里的分隔符保持原样，只编码空格、引号等对命令行不安全的字符
		"https://example.com/search?q=a+b&lang=zh": "https://example.com/search?q=a+b&lang=zh",
		"https://example.com/search?q=a b":         "https://example.com/search?q=a%20b",
		`https://example.com/?q=a"b --flag`:        "https://example.com/?q=a%22b%20--flag",
		"https://example.com/?a=1&b=x|y":           "https://example.com/?a=1&b=x%7Cy",
		`https://example.com/"--flag`:              "https://example.com/%22--flag",
		"https://example.com/文章?关键词=阅读":            "https://example.com/%E6%96%87%E7%AB%A0?%E5%85%B3%E9%94%AE%E8%AF%8D=%E9%98%85%E8%AF%BB",
		"mailto:a@example.com":                     "mailto:a@example.com",
		"mailto:a@example.com?subject=hi there":    "mailto:a@example.com?subject=hi%20there",
	}
	for input, want := range allowed {
		got, ok := webURLForSystem(input)
		if !ok {
			t.Errorf("webURLForSystem(%q) refused a web link", input)
		} else if got != want {
			t.Errorf("webURLForSystem(%q) = %q, want %q", input, got, want)
		}
	}

	refused := []string{
		"",
		"example.com", // 没有协议头
		"file:///C:/Windows/notepad.exe",
		"javascript:alert(1)",
		"data:text/html,<script>alert(1)</script>",
		"vbscript:msgbox(1)",
		"https://",               // 没有主机名
		"https://example.com/\n", // 控制字符
	}
	for _, input := range refused {
		if got, ok := webURLForSystem(input); ok {
			t.Errorf("webURLForSystem(%q) = %q, want refused", input, got)
		}
	}

	// 协议头不区分大小写
	if _, ok := webURLForSystem("HTTPS://example.com/x"); !ok {
		t.Error("webURLForSystem refused an uppercase scheme")
	}
}

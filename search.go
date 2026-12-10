package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// searchMaxMatchesPerFile 每个文件最多返回的命中行数，超出部分只计数
	searchMaxMatchesPerFile = 50
	// searchMaxFiles 最多返回的文件数，达到后停止扫描并标记 truncated
	searchMaxFiles = 300
	// searchSnippetRunes 命中行摘要的最大字符数，过长的行只保留命中位置附近的一段
	searchSnippetRunes = 160
)

// SearchMatch 一条命中：所在行号（从 1 开始）与该行的摘要
type SearchMatch struct {
	Line int    `json:"line"`
	Text string `json:"text"`
}

// SearchFileResult 单个文件内的命中集合
type SearchFileResult struct {
	Path    string        `json:"path"`
	Name    string        `json:"name"`
	Matches []SearchMatch `json:"matches"`
	Total   int           `json:"total"`
}

// SearchResults 一次全文搜索的结果
type SearchResults struct {
	Files     []SearchFileResult `json:"files"`
	Truncated bool               `json:"truncated"`
	TimeMs    int64              `json:"timeMs"`
}

// searchDocs 在给定的文档列表里做不区分大小写的全文搜索，按文件分组返回命中行。
// 先对整篇做一次快速筛选，不含关键词的文件完全不拆行。
func searchDocs(root string, docs []string, query string) SearchResults {
	start := time.Now()
	result := SearchResults{Files: []SearchFileResult{}}
	needle := strings.ToLower(strings.TrimSpace(query))
	if needle == "" {
		return result
	}

	for _, rel := range docs {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil || len(data) > maxDocSize {
			continue
		}
		text := decodeText(data)
		if !strings.Contains(strings.ToLower(text), needle) {
			continue
		}

		file := SearchFileResult{Path: rel, Name: filepath.Base(rel), Matches: make([]SearchMatch, 0, 8)}
		for index, line := range strings.Split(text, "\n") {
			if !strings.Contains(strings.ToLower(line), needle) {
				continue
			}
			file.Total++
			if len(file.Matches) < searchMaxMatchesPerFile {
				file.Matches = append(file.Matches, SearchMatch{Line: index + 1, Text: snippet(line, needle)})
			}
		}
		result.Files = append(result.Files, file)

		if len(result.Files) >= searchMaxFiles {
			result.Truncated = true
			break
		}
	}
	result.TimeMs = time.Since(start).Milliseconds()
	return result
}

// snippet 把命中行裁成摘要：去掉首尾空白，过长时以第一次命中为中心截取一段并加省略号
func snippet(line, lowerNeedle string) string {
	text := strings.TrimSpace(line)
	runes := []rune(text)
	if utf8.RuneCountInString(text) <= searchSnippetRunes {
		return text
	}

	hit := runeIndexOf(strings.ToLower(text), lowerNeedle)
	if hit < 0 {
		hit = 0
	}
	start := hit - searchSnippetRunes/3
	if start < 0 {
		start = 0
	}
	end := start + searchSnippetRunes
	if end > len(runes) {
		start = maxInt(len(runes)-searchSnippetRunes, 0)
		end = len(runes)
	}
	if start > 0 {
		start++ // 给行首省略号腾位置
	}
	if end < len(runes) {
		end--
	}
	cut := string(runes[start:end])
	if start > 0 {
		cut = "…" + cut
	}
	if end < len(runes) {
		cut += "…"
	}
	return cut
}

// runeIndexOf 在不区分大小写的前提下，返回 needle 第一次出现处的字符下标（不是字节下标）
func runeIndexOf(text, lowerNeedle string) int {
	lowered := strings.ToLower(text)
	byteIndex := strings.Index(lowered, lowerNeedle)
	if byteIndex < 0 {
		return -1
	}
	return utf8.RuneCountInString(lowered[:byteIndex])
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

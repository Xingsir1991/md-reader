package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

const (
	// maxDocSize 单篇文档的读取上限，再大的文件塞进 WebView 只会卡死界面
	maxDocSize = 16 << 20
)

var (
	// docExts 会被当作文档展示的扩展名；想支持更多格式（比如 .txt）往这里加即可
	docExts = map[string]struct{}{".md": {}, ".markdown": {}}

	// skippedDirs 扫描目录树时整目录跳过的名字：体积大而且不会有人把笔记放进去
	skippedDirs = map[string]struct{}{
		"node_modules":              {},
		"$RECYCLE.BIN":              {},
		"System Volume Information": {},
	}

	errOutsideWorkspace = errors.New("路径超出当前工作区范围")

	gb18030 = simplifiedchinese.GB18030
)

// TreeNode 目录树节点。Path 是相对工作区根目录的路径，统一用 / 分隔，前端拿它直接调用后端接口
type TreeNode struct {
	Name     string     `json:"name"`
	Path     string     `json:"path"`
	IsDir    bool       `json:"isDir"`
	Size     int64      `json:"size"`
	ModTime  int64      `json:"modTime"`
	Children []TreeNode `json:"children,omitempty"`
}

// DocContent 一篇文档的完整内容
type DocContent struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Content string `json:"content"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"`
}

// workspace 当前打开的工作区：根目录 + 最近一次扫描出的目录树快照
type workspace struct {
	root string
	tree *TreeNode
	docs []string // 全部文档的相对路径；全文搜索直接遍历它，不用再扫一遍磁盘
}

// resolve 把前端传来的相对路径换算成工作区内的绝对路径。先补根再 Clean，
// ../ 之类的越界片段会在根目录处被吃掉，结果必然落在工作区里。
func (w *workspace) resolve(rel string) (string, error) {
	rel = path.Clean("/" + strings.ReplaceAll(rel, "\\", "/"))
	// 冒号在 Windows 上可以打开"备用数据流"（a.md:hidden），不是给文档路径用的
	if strings.ContainsAny(rel, ":\x00") {
		return "", errOutsideWorkspace
	}
	return filepath.Join(w.root, filepath.FromSlash(rel)), nil
}

// siteRoots 文档里以 / 开头的地址（如 /arch/x.svg）是相对于"网站根目录"的，而静态站点工具通常把网站根目录
// 和项目根目录分开：VitePress 默认文档在 docs/、图片在 docs/public/，Vite 是 public/，Hugo 是 static/。
// 按字面在工作区根目录下找不到时，按这个顺序再到这些目录下找一遍
var siteRoots = []string{"docs", "docs/public", "public", "static"}

/**
 * 和 resolve 一样换算出工作区内的绝对路径，但会照顾上面这类站点根相对地址：
 * 按字面对应的文件不存在时，依次当作各个站点根目录下的文件再找。
 * 都找不到时返回按字面对应的那一个，由调用方按"文件不存在"处理。
 */
func (w *workspace) locate(rel string) (string, error) {
	direct, err := w.resolve(rel)
	if err != nil {
		return "", err
	}
	if pathExists(direct) {
		return direct, nil
	}
	for _, siteRoot := range siteRoots {
		candidate, err := w.resolve(siteRoot + "/" + rel)
		if err == nil && pathExists(candidate) {
			return candidate, nil
		}
	}
	return direct, nil
}

func pathExists(abs string) bool {
	_, err := os.Stat(abs)
	return err == nil
}

// relPath 把工作区内的绝对路径换算回 / 分隔的相对路径
func (w *workspace) relPath(abs string) string {
	rel, err := filepath.Rel(w.root, abs)
	if err != nil {
		return filepath.Base(abs)
	}
	return filepath.ToSlash(rel)
}

// contains 判断绝对路径是否位于工作区内（Windows 路径不区分大小写）
func (w *workspace) contains(abs string) bool {
	rel, err := filepath.Rel(w.root, abs)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// isDocName 按扩展名判断是否为可阅读的文档
func isDocName(name string) bool {
	_, ok := docExts[strings.ToLower(filepath.Ext(name))]
	return ok
}

// buildTree 扫描工作区，返回目录树和全部文档的相对路径。
// 不含任何文档的分支会被整枝剪掉：打开一个大目录时，侧边栏只出现真正放了笔记的地方。
func buildTree(root string) (*TreeNode, []string, error) {
	scanner := &treeScanner{}
	tree, err := scanner.scanDir(root, "")
	if err != nil {
		return nil, nil, err
	}
	if tree == nil {
		tree = &TreeNode{Name: filepath.Base(root), Path: "", IsDir: true}
	}
	sort.Slice(scanner.docs, func(i, j int) bool { return naturalLess(scanner.docs[i], scanner.docs[j]) })
	return tree, scanner.docs, nil
}

type treeScanner struct {
	docs []string
}

// scanDir 读取一个目录；返回 nil 表示这个目录（连同全部子目录）里没有文档。
// 只有工作区根目录读不出来才算失败，子目录读不了就当它不存在，不能让一处坏目录拖垮整棵树。
func (s *treeScanner) scanDir(absDir, relDir string) (*TreeNode, error) {
	entries, err := os.ReadDir(absDir)
	if err != nil {
		if relDir != "" || errors.Is(err, fs.ErrPermission) {
			return nil, nil
		}
		return nil, err
	}

	node := &TreeNode{Name: filepath.Base(absDir), Path: relDir, IsDir: true}
	var dirs, files []TreeNode
	for _, entry := range entries {
		name := entry.Name()
		// 隐藏目录/文件（.git、.obsidian 等）不属于文档内容
		if strings.HasPrefix(name, ".") {
			continue
		}
		// 符号链接与目录联接可能绕出工作区甚至形成环，一律不跟
		if entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		abs := filepath.Join(absDir, name)
		rel := path.Join(relDir, name)
		if entry.IsDir() {
			if _, skip := skippedDirs[name]; skip {
				continue
			}
			child, err := s.scanDir(abs, rel)
			if err != nil {
				return nil, err
			}
			if child != nil {
				dirs = append(dirs, *child)
			}
			continue
		}
		if !isDocName(name) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		files = append(files, TreeNode{
			Name:    name,
			Path:    rel,
			Size:    info.Size(),
			ModTime: info.ModTime().UnixMilli(),
		})
		s.docs = append(s.docs, rel)
	}

	if len(dirs)+len(files) == 0 {
		return nil, nil
	}
	sortByName(dirs)
	sortByName(files)
	node.Children = append(dirs, files...)
	return node, nil
}

func sortByName(nodes []TreeNode) {
	sort.Slice(nodes, func(i, j int) bool { return naturalLess(nodes[i].Name, nodes[j].Name) })
}

// naturalLess 按"数字看数值、其余看字符"比较文件名：让 2_xxx 排在 10_xxx 前面，并忽略英文大小写
func naturalLess(a, b string) bool {
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if isDigit(a[i]) && isDigit(b[j]) {
			startA, startB := i, j
			for i < len(a) && isDigit(a[i]) {
				i++
			}
			for j < len(b) && isDigit(b[j]) {
				j++
			}
			// 去掉前导零后先比位数再比字典序，等价于按数值比较
			numA := strings.TrimLeft(a[startA:i], "0")
			numB := strings.TrimLeft(b[startB:j], "0")
			if len(numA) != len(numB) {
				return len(numA) < len(numB)
			}
			if numA != numB {
				return numA < numB
			}
			continue
		}
		ca, cb := lowerASCII(a[i]), lowerASCII(b[j])
		if ca != cb {
			return ca < cb
		}
		i++
		j++
	}
	return len(a)-i < len(b)-j
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func lowerASCII(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

// readDoc 读取一篇文档并解码成统一的 UTF-8 / LF 文本
func readDoc(abs string) (*DocContent, error) {
	file, err := os.Open(abs)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, errors.New("这是一个文件夹，不是文档")
	}
	if info.Size() > maxDocSize {
		return nil, fmt.Errorf("文件超过 %d MB，超出阅读器支持的范围", maxDocSize>>20)
	}
	data, err := io.ReadAll(io.LimitReader(file, maxDocSize+1))
	if err != nil {
		return nil, err
	}
	return &DocContent{
		Name:    info.Name(),
		Content: decodeText(data),
		Size:    info.Size(),
		ModTime: info.ModTime().UnixMilli(),
	}, nil
}

// decodeText 把文件字节解码成统一的文本：去掉 BOM、兼容 GBK/GB18030、换行统一成 \n。
// Windows 编辑器写出的 \r\n 会让部分 Markdown 语法（如行尾两个空格的强制换行、表格）解析错位。
func decodeText(data []byte) string {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(data) {
		if decoded, err := gb18030.NewDecoder().Bytes(data); err == nil {
			data = decoded
		}
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	return strings.ReplaceAll(text, "\r", "\n")
}

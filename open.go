package main

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
)

// 打开下面这些类型的文件等同于直接运行代码。文档里的链接和右键菜单可以指向工作区里的任意文件，
// 而文档内容未必可信（比如从网上下载的），所以这类文件一律不直接打开。
var executableExtensions = map[string]bool{
	// 程序、安装包与系统管理单元
	"exe": true, "com": true, "bat": true, "cmd": true, "scr": true, "pif": true, "cpl": true,
	"msi": true, "msp": true, "msix": true, "msixbundle": true, "appinstaller": true, "msc": true,
	// 脚本
	"ps1": true, "psm1": true, "psd1": true, "vbs": true, "vbe": true, "js": true, "jse": true,
	"ws": true, "wsf": true, "wsh": true, "hta": true, "sct": true, "wsc": true, "jar": true, "jnlp": true,
	// 指向别的程序或命令的快捷方式与配置
	"lnk": true, "url": true, "scf": true, "reg": true, "inf": true, "hlp": true,
	"appref-ms": true, "application": true, "vsto": true, "settingcontent-ms": true,
}

/** 文件名（或路径）是否属于不允许直接打开的可执行类型 */
func isExecutableName(name string) bool {
	extension := strings.TrimPrefix(filepath.Ext(name), ".")
	return executableExtensions[strings.ToLower(extension)]
}

/**
 * 整理外部链接，返回可以交给系统的形式；不是网页或邮件地址时第二个返回值为 false。
 * 路径由 url.URL.String 负责编码；查询串和不透明部分它原样输出，所以这里先把其中
 * 不能出现在命令行里的字符（空格、引号等）编码掉，链接里夹带的字符不可能被浏览器当成参数。
 */
func webURLForSystem(target string) (string, bool) {
	parsed, err := url.Parse(target)
	if err != nil || !isWebScheme(strings.ToLower(parsed.Scheme)) {
		return "", false
	}
	isWebPage := parsed.Scheme == "http" || parsed.Scheme == "https"
	if isWebPage && parsed.Host == "" {
		return "", false
	}
	parsed.Opaque = escapeForCommandLine(parsed.Opaque)
	parsed.RawQuery = escapeForCommandLine(parsed.RawQuery)
	return parsed.String(), true
}

/** 把空白、控制字符、非 ASCII 以及对命令行有特殊含义的符号改成百分号编码，其余字符不动 */
func escapeForCommandLine(raw string) string {
	var escaped strings.Builder
	for index := 0; index < len(raw); index++ {
		char := raw[index]
		if char <= ' ' || char > '~' || strings.IndexByte(`"<>\^`+"`{|}", char) >= 0 {
			fmt.Fprintf(&escaped, "%%%02X", char)
		} else {
			escaped.WriteByte(char)
		}
	}
	return escaped.String()
}

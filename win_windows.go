//go:build windows

package main

import (
	"errors"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// windowClassName 主窗口的 Win32 类名。启动时靠它在系统层面找到窗口、还原上次的屏幕位置，
// 所以取一个足够独特的名字，避免和别的 Wails 应用撞上。
const windowClassName = "MDReaderMainWindow"

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	procFindWindow       = user32.NewProc("FindWindowW")
	procGetSystemMetrics = user32.NewProc("GetSystemMetrics")
	procSetWindowPos     = user32.NewProc("SetWindowPos")
)

// GetSystemMetrics 的 SM_*VIRTUALSCREEN 系列：全部显示器拼成的虚拟桌面范围
const (
	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCXVirtualScreen = 78
	smCYVirtualScreen = 79
)

// SetWindowPos 标志：SWP_NOSIZE | SWP_NOZORDER | SWP_NOACTIVATE，只移动、不改大小和层级、不抢焦点
const swpMoveOnly = 0x0001 | 0x0004 | 0x0010

const (
	personalizeKeyPath = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`
	appsUseLightTheme  = "AppsUseLightTheme"
)

// virtualScreen 返回虚拟桌面的位置与大小（物理像素）。多显示器时它的范围覆盖所有屏幕
func virtualScreen() (x, y, width, height int) {
	metric := func(index uintptr) int {
		value, _, _ := procGetSystemMetrics.Call(index)
		return int(int32(value))
	}
	x, y = metric(smXVirtualScreen), metric(smYVirtualScreen)
	return x, y, metric(smCXVirtualScreen), metric(smCYVirtualScreen)
}

// findMainWindow 返回本进程主窗口的句柄
func findMainWindow() (uintptr, error) {
	className, err := windows.UTF16PtrFromString(windowClassName)
	if err != nil {
		return 0, err
	}
	hwnd, _, _ := procFindWindow.Call(uintptr(unsafe.Pointer(className)), 0)
	if hwnd == 0 {
		return 0, errors.New("未找到主窗口")
	}
	return hwnd, nil
}

// moveMainWindowTo 把主窗口移到指定的屏幕坐标（物理像素）。
// 没有用 Wails 的 WindowSetPosition：它把坐标当成"相对当前显示器工作区"，
// 而 WindowGetPosition 读出来的是屏幕坐标，多显示器下两者对不上，窗口会跑到别的屏。
func moveMainWindowTo(x, y int) error {
	hwnd, err := findMainWindow()
	if err != nil {
		return err
	}
	_, _, err = procSetWindowPos.Call(hwnd, 0, uintptr(x), uintptr(y), 0, 0, swpMoveOnly)
	return err
}

// openWithSystem 把一个地址或文件路径交给系统的"打开"动作：地址交给默认浏览器，
// 文件交给它的默认程序，等同于在资源管理器里双击。
// 没有用 runtime.BrowserOpenURL：Wails v2.17 会先校验地址，直接拒绝 file: 协议，
// 也拒绝带括号、空格等常见字符的地址，而且被拒绝时调用方收不到任何错误。
func openWithSystem(target string) error {
	file, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, nil, file, nil, nil, windows.SW_SHOWNORMAL)
}

// isSystemDarkTheme 读取系统的"应用模式"是否为深色。只用来决定首帧背景色，
// 避免深色主题下启动时先白屏一闪。
func isSystemDarkTheme() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, personalizeKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	light, _, err := key.GetIntegerValue(appsUseLightTheme)
	return err == nil && light == 0
}

// revealInExplorer 在资源管理器里定位到文件。
// explorer 对 /select, 参数不按标准规则解析引号，所以手动拼命令行成 /select,"完整路径" 最稳。
// 它会把请求转交给已经在运行的资源管理器进程，自己随即退出且退出码不可靠，
// 因此只确认它启动成功，不等它结束。
func revealInExplorer(abs string) error {
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + abs + `"`}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

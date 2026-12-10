package main

import (
	"embed"
	"net/http"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	store := loadStore()
	app := NewApp(store, startupPathFromArgs(os.Args[1:]))
	window := store.snapshot().Window

	startState := options.Normal
	if window.Maximised {
		startState = options.Maximised
	}

	err := wails.Run(&options.App{
		Title:     appName,
		Width:     window.Width,
		Height:    window.Height,
		MinWidth:  minWinWidth,
		MinHeight: minWinHeight,

		// 先隐藏启动：等首屏渲染完、窗口位置还原后再显示（见 App.domReady）
		StartHidden:      true,
		WindowStartState: startState,

		// 首帧背景色跟随系统深浅色，避免深色模式下启动时白屏一闪
		BackgroundColour: firstFrameColour(),

		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: http.HandlerFunc(app.serveLocalFile),
		},

		OnStartup:     app.startup,
		OnDomReady:    app.domReady,
		OnBeforeClose: app.beforeClose,
		OnShutdown:    app.shutdown,

		Bind: []interface{}{app},

		// 阅读区保留 WebView 自带的右键菜单（复制、粘贴）；Wails 在 Windows 上已关闭
		// 浏览器快捷键，所以 Ctrl+F、F5 等按键完全由前端自己处理
		EnableDefaultContextMenu: true,

		// 允许把文件夹或文档拖进窗口打开
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: true,
		},

		// 重复启动时不再开新窗口，而是把参数转交给已运行的实例
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId:               singleInstanceID,
			OnSecondInstanceLaunch: app.onSecondInstanceLaunch,
		},

		Windows: &windows.Options{
			Theme:           windows.SystemDefault,
			WindowClassName: windowClassName,
		},
	})

	if err != nil {
		println("启动失败:", err.Error())
		os.Exit(1)
	}
}

// firstFrameColour 给出窗口显示、网页绘制之前的底色，与前端明暗主题的页面底色一致
func firstFrameColour() *options.RGBA {
	if isSystemDarkTheme() {
		return &options.RGBA{R: 30, G: 32, B: 36, A: 255}
	}
	return &options.RGBA{R: 250, G: 250, B: 250, A: 255}
}

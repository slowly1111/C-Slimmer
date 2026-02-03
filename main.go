package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// 创建应用实例
	app := NewApp()

	// 使用 Wails 配置创建应用
	// PRD 要求：去窗口化设计、固定尺寸 800x600、无边框
	err := wails.Run(&options.App{
		Title:            "C-Slimmer",
		Width:            800,
		Height:           600,
		MinWidth:         800,
		MinHeight:        600,
		MaxWidth:         800,
		MaxHeight:        600,
		DisableResize:    true,      // 禁止调整窗口大小
		Frameless:        true,      // 无边框窗口
		StartHidden:      false,     // 立即显示窗口
		AlwaysOnTop:      false,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 30, G: 30, B: 30, A: 255},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
		// Windows 特定配置
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			DisableWindowIcon:    false,
			Theme:                windows.Dark,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}

package main

import (
	"context"
	"runtime"

	"c-slimmer/internal/cleaner"
	"c-slimmer/internal/scanner"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App 应用结构体
type App struct {
	ctx     context.Context
	scanner *scanner.Scanner
	cleaner *cleaner.Cleaner
}

// NewApp 创建应用实例
func NewApp() *App {
	return &App{
		scanner: scanner.NewScanner(),
		cleaner: cleaner.NewCleaner(),
	}
}

// startup 应用启动时调用
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// StartScan 开始扫描
// 前端调用此方法启动扫描，并通过事件接收进度更新
func (a *App) StartScan() *scanner.ScanResult {
	result, _ := a.scanner.Scan(func(progress scanner.ScanProgress) {
		// 通过事件发送进度到前端
		wailsRuntime.EventsEmit(a.ctx, "scan:progress", progress)
	})
	return result
}

// StartClean 开始清理
// paths: 要清理的路径列表（分号分隔）
func (a *App) StartClean(paths string) *cleaner.CleanResult {
	result, _ := a.cleaner.Clean(paths, func(progress cleaner.CleanProgress) {
		// 通过事件发送进度到前端
		wailsRuntime.EventsEmit(a.ctx, "clean:progress", progress)
	})
	return result
}

// GetSystemInfo 获取系统信息
func (a *App) GetSystemInfo() map[string]interface{} {
	return map[string]interface{}{
		"os":      runtime.GOOS,
		"arch":    runtime.GOARCH,
		"cpus":    runtime.NumCPU(),
		"version": "1.0.0",
	}
}

// MinimizeWindow 最小化窗口
func (a *App) MinimizeWindow() {
	wailsRuntime.WindowMinimise(a.ctx)
}

// CloseWindow 关闭窗口
func (a *App) CloseWindow() {
	wailsRuntime.Quit(a.ctx)
}


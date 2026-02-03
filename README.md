# C-Slimmer

> 召之即来，挥之即去的 C 盘清洁工

## 关于

C-Slimmer 是一款 Windows C 盘清理工具，专为"C盘见红"焦虑的电脑小白用户设计。

### 核心特性

- **单文件绿色版**：仅一个 `C-Slimmer.exe`，无需安装
- **极致轻量**：体积 < 10MB
- **即开即用**：双击运行，自动扫描，一键清理
- **绝对安全**：不删除桌面/文档等重要文件，保留浏览器登录状态

## 开发环境

本项目使用 [Wails](https://wails.io) 框架开发。

### 环境要求

- Go 1.21+
- Node.js 18+
- npm 或 pnpm

### 实时开发

在项目目录下运行 `wails dev` 启动开发模式。这将运行一个 Vite 开发服务器，支持前端代码热重载。

如需在浏览器中调试并调用 Go 方法，可访问 http://localhost:34115。

### 构建发布版

运行 `wails build` 构建可发布的生产版本。

生成的可执行文件位于 `build/bin/C-Slimmer.exe`。

## 项目配置

可通过编辑 `wails.json` 配置项目。更多配置选项请参阅：https://wails.io/docs/reference/project-config

## 许可证

MIT License

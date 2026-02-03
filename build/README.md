# 构建目录说明

此目录用于存放应用程序的构建文件和资源。

## 目录结构

* `bin` - 输出目录（生成的可执行文件）
* `darwin` - macOS 相关文件
* `windows` - Windows 相关文件

## Mac (macOS)

`darwin` 目录包含 Mac 构建所需的特定文件。这些文件可以自定义，并在构建时使用。如需恢复默认状态，只需删除这些文件后重新运行 `wails build`。

该目录包含以下文件：

- `Info.plist` - Mac 构建使用的主 plist 文件，用于 `wails build` 构建
- `Info.dev.plist` - 与主 plist 文件相同，用于 `wails dev` 开发模式

## Windows

`windows` 目录包含 `wails build` 构建时使用的清单文件和资源文件。这些文件可以根据应用程序需求自定义。如需恢复默认状态，只需删除这些文件后重新运行 `wails build`。

- `icon.ico` - 应用程序图标。用于 `wails build` 构建。如需使用不同图标，直接替换此文件即可。如果此文件缺失，将使用 build 目录中的 `appicon.png` 生成新的 `icon.ico`。
- `installer/*` - Windows 安装程序所需的文件，用于 `wails build` 构建
- `info.json` - Windows 构建的应用程序详细信息。此处的数据将被 Windows 安装程序和应用程序本身使用（右键点击 exe → 属性 → 详细信息）
- `wails.exe.manifest` - 主应用程序清单文件
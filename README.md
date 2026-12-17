# AntigravityCN

Google Antigravity 简体中文汉化工具 · v4.0.0

![AntigravityCN 界面预览](docs/app-preview.png)

AntigravityCN 是面向 Windows 的 Google Antigravity 桌面端简体中文汉化工具，基于 MyGo（纯 Go 原生 UI）构建。它直接修改 Antigravity 的 `app.asar`：向 Electron 界面注入汉化引擎与简体中文词典，并修补原生菜单、托盘、对话框等界面文案。首次汉化前会自动备份官方原版文件，可随时还原。

本项目为非官方社区项目，与 Google 无关。GitHub 仓库：<https://github.com/haoze-evolluling/AntigravityCN>。

## 功能特性

- **安装与更新汉化**：自动探测 Antigravity 的 `app.asar`，也可手动浏览选择；已汉化时可再次更新补丁。
- **还原英文原版**：首次汉化时在 `app.asar` 同目录生成 `app.asar.backup` 官方原版备份，可随时从备份还原。
- **状态总览**：显示汉化状态、核心文件状态和 Antigravity 运行状态。
- **进程冲突处理**：检测到 Antigravity 正在运行时，图形界面可确认「关闭程序并继续」；命令行使用 `-force-close` 自动关闭。
- **清理应用缓存**：清理 Antigravity 的临时渲染与编译缓存，不影响用户配置与账号。
- **启动 Antigravity**：根据 `app.asar` 路径定位并启动 `Antigravity.exe`。
- **界面主题**：支持跟随系统、浅色模式、深色模式。
- **运行日志**：实时显示执行步骤，支持复制与清空。

## 使用方式

### 图形界面

1. 运行 `AntigravityCN.exe`，进入「汉化工作台」。
2. 确认「目标路径」指向 Antigravity 的 `app.asar`。默认会自动探测；也可以点击「浏览」手动选择。
3. 点击「安装汉化」（已汉化时显示「更新汉化」）开始安装。
4. 需要恢复英文界面时，点击「还原英文原版」。
5. 若 Antigravity 正在运行，按弹窗提示选择「关闭程序并继续」，程序会先关闭 Antigravity 与 `language_server.exe`。

工作台还提供「清理缓存」「刷新检测」、复制路径、打开所在文件夹等操作。

### 命令行

| 参数 | 说明 |
| --- | --- |
| `-apply` | 安装汉化补丁 |
| `-restore` | 还原英文原版 |
| `-clean-cache` | 清理应用缓存 |
| `-launch` | 启动 Antigravity |
| `-path <path>` | 指定 `app.asar` 路径；不指定时自动探测 |
| `-force-close` | 若程序正在运行，自动关闭进程 |
| `-help` | 显示帮助信息 |

示例：

```powershell
.\AntigravityCN.exe -apply
.\AntigravityCN.exe -restore
.\AntigravityCN.exe -apply -path "C:\Users\<用户名>\AppData\Local\Programs\antigravity\resources\app.asar" -force-close
.\AntigravityCN.exe -clean-cache
.\AntigravityCN.exe -launch
```

传入 `-apply`、`-restore`、`-clean-cache`、`-launch` 中任一参数即进入命令行模式，不会打开图形界面。多个参数可组合：先执行 `-clean-cache`，再执行 `-apply` 或 `-restore`（两者同时出现时只执行 `-apply`），最后执行 `-launch`。

## 备份与还原

- 首次安装汉化且 `app.asar.backup` 不存在时，程序会将当前 `app.asar` 备份到同目录的 `app.asar.backup`。备份只在首次创建，之后不会覆盖。
- 若当前 `app.asar` 已含汉化标记且没有备份，程序会警告并跳过备份，避免把汉化版当作英文原版。
- 「还原英文原版」会把 `app.asar.backup` 复制回 `app.asar`。备份不存在，或备份本身含有汉化标记时，还原会报错。
- 删除 `app.asar.backup` 后将无法还原。

补丁会原地改写 `app.asar`。若检测到 `antigravity.exe` 正在运行且未允许自动关闭，安装、还原会报错并提示先退出 Antigravity。

## 缓存清理范围

程序扫描 `%APPDATA%\Antigravity`、`%APPDATA%\antigravity` 与 `%LOCALAPPDATA%\antigravity`，仅删除其中名为 `Cache`、`Code Cache`、`GPUCache`、`DawnGraphiteCache`、`DawnWebGPUCache`、`blob_storage` 的子目录。被占用的目录会跳过，其余文件不受影响。

## 工作原理

1. 读取 `app.asar` 的 ASAR 头并解包到临时目录。
2. 合并 `src/patches/locales/zh-CN/*.json` 中的词典条目，填入 `src/patches/preload.js` 的 `/*__I18N_DICT_PLACEHOLDER__*/{}` 占位符，并将完整汉化引擎注入 `dist/preload.js`（存在时还包括 `dist/ideInstall/wizardPreload.js`）。
3. 对 `dist/menu.js`、`dist/tray.js`、`dist/ipcHandlers.js`、`dist/main.js`、`dist/updater.js`、`dist/wsl.js`、`dist/provisionSplash.js` 及 `dist/ideInstall/wizardHtml.js` 中的原生菜单、托盘、对话框与系统提示文案做定点替换。
4. 重新打包并写回 `app.asar`。内置的 ASAR 实现会保留 `unpacked` 原生模块，并重新计算 Electron 所需的 SHA-256 完整性校验数据。

汉化引擎运行在 Electron 的 preload 中，通过 MutationObserver 翻译 DOM 文本，并覆盖 Shadow DOM、SPA 路由切换与窗口恢复等动态挂载场景。引擎使用 SKIP / STRICT / TRUSTED 三级上下文判定，隔离模型思考链、代码块与用户输入。详见 [preload 源码说明](src/patches/src/preload/README.md)。

## 项目结构

```text
AntigravityCN/
├── docs/
│   └── app-preview.png          # 界面预览图
└── src/
    ├── main.go                  # 程序入口：MyGo 启动、嵌入资源与 CLI 参数
    ├── app.go                   # 应用状态、日志、主题与后台任务逻辑
    ├── theme.go                 # Material Design 3 色板与浅色/深色主题
    ├── icons.go                 # 内嵌 Material Symbols Rounded 图标
    ├── ui_shell.go              # 侧栏、标题栏、内容区与弹窗壳层
    ├── ui_dashboard.go          # 汉化工作台页面
    ├── ui_settings.go           # 设置页面
    ├── ui_components.go         # 原生 UI 公共组件（按钮、徽章、卡片等）
    ├── ui_view_test.go          # 原生 UI 视图与交互测试
    ├── mygo.json                # MyGo 项目配置（产品名、版本 4.0.0）
    ├── assets/                  # 项目 Logo 与 Material Symbols Rounded 图标
    ├── resources/icon.png       # 应用图标
    ├── build.ps1 / build.bat    # 构建脚本
    ├── internal/
    │   ├── asar/                # ASAR 解析、解包与重新打包
    │   └── patcher/             # 补丁、还原、缓存清理与进程处理
    ├── patches/
    │   ├── preload.js           # 由模块组装而成的汉化引擎（生成物）
    │   ├── src/preload/         # 汉化引擎分模块源码
    │   └── locales/zh-CN/       # 简体中文词典（4 个 JSON 模块）
    └── scripts/                 # preload 组装、词典审计等辅助脚本
```

目录细节参见 [preload 源码说明](src/patches/src/preload/README.md)、[词典说明](src/patches/locales/README.md) 与 [脚本说明](src/scripts/README.md)。

## 开发

### 环境要求

- Windows
- Go 1.27.3+（见 `src/go.mod`，MyGo 要求）
- Node.js（仅运行 preload 组装与词典维护脚本时需要）
- NSIS（`go tool mygo build` 构建安装包时如未安装会自动下载）

### 构建

在仓库根目录执行：

```powershell
.\src\build.ps1
# 或
.\src\build.bat
```

脚本会以 `src` 为工作目录，检查 Go 环境与图标资源，结束占用文件的 AntigravityCN 进程，按需组装 `preload.js`，再执行 `go tool mygo build`。产物位于 `src/out/windows-amd64/`：

- `AntigravityCN.exe`：便携版可执行程序
- `antigravitycn-setup-4.0.0-amd64.exe`：MyGo 内置 NSIS 安装包

`build.ps1` 支持 `-NoPause`（结束时不等回车）、`-SkipInstaller`（跳过安装包）、`-CopyToRoot`（将便携版复制到 `src/AntigravityCN.exe`）。

不通过构建脚本时，可在 `src` 目录直接执行：

```powershell
go tool mygo build                  # 构建可执行程序与安装包
go tool mygo build -skip-installer  # 仅构建可执行程序
go tool mygo dev                    # 开发模式运行
go tool mygo vet .                  # 静态检查
```

### 测试与维护

```powershell
cd src
go test ./...
go tool mygo vet .

cd ..
node src/scripts/test_engine.js
```

`go test ./...` 包含基于 `ui.NewTester` 的原生界面渲染与交互测试。`test_engine.js` 会用 Node VM 加载 `preload.js` 并断言翻译规则、上下文判定与思考链隔离等行为，运行前会自动组装 `preload.js`。

- `node src/scripts/build_preload.js`：将 `src/patches/src/preload/` 的 5 个模块组装为 `src/patches/preload.js`。
- `node src/scripts/audit_locales.js`：检查词典中的跨文件重复、末尾标点变体与连字符变体。
- `node src/scripts/prune_locales.js [--write]`：对照当前 Antigravity 前端包审计并清理失效词条，默认仅预览。
- `python src/scripts/sort_locales.py`：按不区分大小写的键名排序词典文件。

界面图标统一采用第三方 Material Symbols Rounded 图标库（SVG 位于 `src/assets/icons/`），通过 `src/icons.go` 内嵌使用。

修改词典请直接编辑 `src/patches/locales/zh-CN/` 下的模块文件；词典在安装补丁时动态合并，无需编译。修改汉化引擎请编辑 `src/patches/src/preload/` 下的模块，再运行 `node src/scripts/build_preload.js`（`test_engine.js` 与 `build.ps1` 也会自动组装）；不要直接编辑生成的 `src/patches/preload.js`。

## 已知限制

- 仅支持 Windows；程序依赖 Win32 进程 API 与 `explorer.exe`。
- 局部文本替换基于 `dist` 文件中的已知字符串片段。Antigravity 升级后若片段不存在，对应修补会被跳过且不会报错，需要重新核对词典与补丁。
- `app.asar.backup` 只保留首次备份，不会随 Antigravity 升级刷新；升级后还原的是旧版本的 `app.asar`。
- 自动更新可能覆盖已汉化的 `app.asar`，升级或更新后需要重新安装汉化。

## 开源协议

本项目采用 MIT 协议。

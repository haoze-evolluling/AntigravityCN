# AntigravityCN

Google Antigravity 简体中文汉化工具（5.0），基于 Go 与 [MyGo](https://github.com/egoist/mygo) 原生 UI 构建的 Windows 桌面应用。提供图形界面与命令行两种用法，可自动探测并备份官方原版 `app.asar`、安装或更新简体中文补丁、一键还原英文原版、清理临时缓存并启动 Antigravity。

> 本项目为第三方社区工具，与 Google 无关联。汉化通过修改本机 Antigravity 安装目录下的 `resources/app.asar` 实现，操作前请自行评估风险并保留官方安装包。

![应用预览](docs/app-preview.png)

## 功能特性

- **自动定位核心文件**：默认在 `%LOCALAPPDATA%\Programs\antigravity\resources\app.asar`、`%ProgramFiles%\Antigravity\resources\app.asar`、`%ProgramFiles(x86)%\Antigravity\resources\app.asar` 等常见路径中探测 `app.asar`，也可在界面中手动浏览选择。
- **可逆汉化**：首次安装且目标文件未被汉化时，自动在同目录生成 `app.asar.backup` 原版备份；随时可从备份还原为官方英文原版。还原前会校验备份不包含汉化标记，避免用被污染的文件覆盖。
- **双层汉化引擎**：向 Web UI 的 `preload.js` 注入运行时汉化引擎（词典精确匹配、动态规则与上下文安全沙箱），同时修补主进程的 `menu.js`、`tray.js`、`ipcHandlers.js`、`main.js`、`updater.js`、`wsl.js`、`provisionSplash.js` 与 IDE 安装向导，覆盖原生菜单栏、右键菜单、系统托盘与系统弹窗。
- **保护 AI 输出与用户输入**：按 DOM 上下文分三级处理——明确的 UI 控件完整翻译，未知区域仅允许词典精确匹配与强锚定系统规则，AI 输出、思考链、代码、终端与输入框绝对跳过。
- **进程冲突处理**：检测到 Antigravity 正在运行时，图形界面会弹出确认框，可取消或关闭 `Antigravity.exe` 与 `language_server.exe` 后继续；命令行需显式传入 `-force-close`。
- **缓存清理**：仅清理 Antigravity 的 `Cache`、`Code Cache`、`GPUCache`、`DawnGraphiteCache`、`DawnWebGPUCache`、`blob_storage` 临时目录，不影响用户配置与账号。
- **原生桌面界面**：Material Design 3 风格，支持跟随系统 / 浅色 / 深色主题、Mica 云母背景与系统窗口控制按钮，提供状态卡片、目标路径管理、运行日志（复制/清空）与主题持久化。
- **命令行模式**：支持脚本化执行安装、还原、清理缓存与启动。

## 系统要求

- Windows 10 / 11（默认构建 windows/amd64，支持构建 windows/arm64）
- 已安装 Google Antigravity 桌面版（Electron 应用，核心文件为 `resources/app.asar`）

构建环境额外需要：

- Go 1.27.3 或更高版本（`go.mod` 通过 `tool` 指令固定使用 MyGo `v1.0.0-beta.13`，无需单独安装 `mygo`）
- Node.js（可选）：用于从模块组装 `patches/preload.js` 及运行汉化引擎测试；缺失时构建脚本会回退使用仓库中已提交的 `patches/preload.js`
- NSIS `makensis`（可选）：仅在需要生成 Windows 安装包时使用

## 使用方法

### 图形界面

直接运行 `AntigravityCN.exe`，程序启动后会自动探测 `app.asar` 并展示汉化状态、核心文件与运行状态：

1. 确认“目标路径”指向正确的 `app.asar`，必要时点击“浏览”手动选择。
2. 点击“安装汉化”（已汉化时显示“更新汉化”）写入简体中文补丁。
3. 点击“还原英文原版”从 `app.asar.backup` 恢复官方文件。
4. 点击“启动 Antigravity”运行客户端；“清理缓存”清理渲染与编译临时目录；“刷新检测”重新检测路径、备份与进程状态。
5. 在“设置”页切换“跟随系统 / 浅色模式 / 深色模式”，主题选择保存在用户数据目录的 `settings.json` 中。

若 Antigravity 正在运行，安装或还原前会弹出确认框：选择“关闭程序并继续”会先结束 `Antigravity.exe` 与 `language_server.exe`；选择“取消”、按 `Esc` 或点击弹窗外部则放弃本次操作并记录日志。

### 命令行

```powershell
AntigravityCN.exe -apply                      # 安装或更新汉化补丁
AntigravityCN.exe -restore                    # 从备份还原英文原版
AntigravityCN.exe -clean-cache                # 清理应用临时缓存
AntigravityCN.exe -launch                     # 启动 Antigravity
AntigravityCN.exe -path "D:\Apps\Antigravity\resources\app.asar" -apply
AntigravityCN.exe -apply -force-close         # 客户端正在运行时自动关闭后继续
AntigravityCN.exe -help                       # 显示帮助信息
```

| 参数 | 说明 |
| --- | --- |
| `-apply` | 安装汉化补丁 |
| `-restore` | 还原英文原版 |
| `-clean-cache` | 清理应用缓存 |
| `-launch` | 启动 Antigravity |
| `-path <path>` | 指定 `app.asar` 路径，省略时自动探测；仅配合动作参数生效 |
| `-force-close` | 检测到 Antigravity 正在运行时自动关闭进程，而不是报错退出 |
| `-help` | 显示帮助信息 |

多个动作参数可组合使用，按“清理缓存 → 安装/还原 → 启动”的顺序执行；若同时传入 `-apply` 与 `-restore`，仅执行 `-apply`。未提供任何动作参数时启动图形界面。

### 备份与还原机制

- 备份文件固定为目标文件同目录下的 `app.asar.backup`。
- 首次安装时若备份不存在且当前 `app.asar` 不含汉化标记，会先复制生成备份；若备份已存在则直接复用。
- 若当前 `app.asar` 已包含汉化标记（例如在已汉化状态下删除了备份），安装时会跳过备份并给出警告，避免把汉化文件当作英文原版保存。
- 还原前会检查备份本身是否包含汉化标记；若备份被污染则拒绝还原。

## 工作原理

安装汉化时，`patcher.ApplyPatch` 依次执行：

1. 校验 `app.asar` 存在，并确认 Antigravity 已关闭（或按选项关闭）。
2. 必要时创建 `app.asar.backup` 原版备份。
3. 将 `app.asar` 解包到临时目录（`internal/asar`，读取 `app.asar.unpacked` 中的 unpacked 文件并记录清单）。
4. 读取内嵌的 `patches/preload.js`，合并 `patches/locales/zh-CN/*.json` 后注入 `/*__I18N_DICT_PLACEHOLDER__*/{}` 占位符；占位符缺失时记录警告并保持 `preload.js` 原样。
5. 执行外科手术式修补（`internal/patcher/surgical_patches.go`）：
   - `dist/preload.js` 与 `dist/ideInstall/wizardPreload.js`：注入 Web UI 汉化引擎。
   - `dist/menu.js`：注入原生菜单翻译映射，并兼容中英级联菜单匹配与更新菜单动作回退。
   - `dist/tray.js`：翻译系统托盘菜单与智能体运行计数。
   - `dist/ipcHandlers.js`：翻译工作区对话框与原生右键上下文菜单。
   - `dist/provisionSplash.js`、`dist/wsl.js`、`dist/main.js`、`dist/updater.js`、`dist/ideInstall/wizardHtml.js`：替换 WSL 部署提示、启动/退出/更新等系统弹窗与 IDE 安装向导文案。
   - 缺失的文件或未匹配的文本会被跳过，替换操作幂等；`preload.js` 注入失败会导致安装中止。
6. 重新封装 `app.asar`（保留 unpacked 条目解耦与 SHA-256 完整性块）并覆盖写回目标文件。

还原时校验备份存在且未被汉化，在确认进程关闭后将备份复制回 `app.asar`。启动 Antigravity 时在 `resources` 目录的上一级应用目录中定位 `Antigravity.exe`（兼容小写 `antigravity.exe`）。

## 项目结构

```text
.
├── README.md
├── AGENTS.md
├── docs/
│   └── app-preview.png          应用预览截图
└── src/
    ├── main.go                  入口：CLI 参数解析与 GUI 启动
    ├── app.go                   应用状态、日志、主题持久化与交互动作
    ├── theme.go                 Material Design 3 浅色/深色主题与系统外观映射
    ├── ui_shell.go              标题栏、侧边栏、主内容区、Toast 与冲突弹窗
    ├── ui_dashboard.go          汉化工作台页面
    ├── ui_settings.go           设置页面
    ├── ui_components.go         M3 组件封装（按钮、徽章、卡片等）
    ├── icons.go                 SVG 图标嵌入
    ├── ui_view_test.go          原生 UI 视图测试与截图生成
    ├── mygo.json                MyGo 应用配置（名称、标识、版本、输出目录）
    ├── go.mod / go.sum
    ├── assets/                  Logo 与 Material 图标
    ├── resources/icon.png       应用图标
    ├── build.ps1 / build.bat    构建脚本
    ├── internal/
    │   ├── asar/                ASAR 解包/封装（SHA-256 完整性、unpacked 解耦）
    │   └── patcher/             补丁流程、进程/缓存/备份管理与外科手术式补丁
    ├── patches/
    │   ├── preload.js           由 src/preload 组装并内嵌的汉化引擎
    │   ├── src/preload/         引擎源码模块（01_header ~ 05_hooks）
    │   └── locales/zh-CN/       模块化词典（通用/对话/设置/工作区）
    └── scripts/                 词库维护、引擎测试与开发辅助脚本
```

## 构建

构建脚本位于 `src/`，默认执行完整流程：组装 `preload.js` → Go 单元测试 → `mygo vet` → 汉化引擎测试 → `go tool mygo build -skip-installer`。

```powershell
cd src
.\build.ps1
```

也可运行 `src\build.bat`（自动优先使用 `pwsh`，否则回退到 `powershell`）。

| 参数 | 说明 |
| --- | --- |
| `-SkipPreload` | 跳过重新组装 `patches/preload.js` |
| `-SkipTests` | 跳过 Go 测试、`mygo vet` 与汉化引擎测试 |
| `-Installer` | 同时生成 NSIS 安装包（需要 `makensis`，缺失时 MyGo 会尝试下载） |
| `-DebugBuild` | 使用 MyGo 调试构建 |
| `-Platform windows/arm64` | 指定目标平台，默认 `windows/amd64` |
| `-Version 5.1` | 仅覆盖本次构建的版本号 |
| `-Out <dir>` | 覆盖输出目录（相对路径以 `src` 为基准），默认使用 `mygo.json` 的 `out` |

默认输出为 `src/out/windows-amd64/AntigravityCN.exe`（同时复制 `icon.png` 等资源）。使用 `-Installer` 时安装包输出到同一目录，命名为 `antigravitycn-setup-<version>-<arch>.exe`。构建默认输出目录时若检测到 `AntigravityCN` 正在运行会提前报错，避免输出目录被占用；可使用 `-Out` 输出到其他目录。

手动构建等价命令：

```powershell
cd src
node scripts/build_preload.js
go test ./...
go tool mygo vet
node scripts/test_engine.js
go tool mygo build -skip-installer
```

版本号需要同步修改 `src/mygo.json` 的 `version`（写入 Windows 文件版本信息与安装包命名）以及 `src/app.go` 中的 `appVersion`、`appVersionLabel`（界面标题栏徽章）。

## 汉化引擎与词库维护

### 引擎源码

`patches/preload.js` 由 `patches/src/preload/` 下五个模块按顺序拼接生成（`scripts/build_preload.js`），并由 Go 通过 `//go:embed all:patches` 内嵌进可执行文件：

- `01_header.js`：词典占位符、大小写索引、字符串缓存与 `@` 提及分类白名单
- `02_pipeline.js`：翻译分发管道（特殊长句、动态规则、词典精确/大小写不敏感/空格规范化匹配，以及受信任上下文中的末尾标点模糊匹配）
- `03_guards.js`：DOM 安全沙箱与三级上下文判定（`TRUSTED` / `STRICT` / `SKIP`）
- `04_dom.js`：文本节点、属性（`placeholder`、`title`、`aria-label`、`data-tooltip`、`data-placeholder`、按钮 `value`）与 Shadow DOM 遍历
- `05_hooks.js`：`MutationObserver`、Shadow DOM `attachShadow` 挂钩、SPA 路由监听、焦点/可见性恢复与渐进挂载兜底

修改引擎后请编辑 `patches/src/preload/` 下的源码并重新运行 `node scripts/build_preload.js`，不要直接修改生成的 `patches/preload.js`。

### 模块化词典

词典位于 `patches/locales/zh-CN/`，按界面范畴拆分为四个 JSON 模块，当前共 6724 条词条：

| 文件 | 条数 |
| --- | --- |
| `通用.json` | 3233 |
| `对话.json` | 1507 |
| `工作区.json` | 1252 |
| `设置.json` | 732 |

词典在安装补丁时由 Go 合并并注入 `preload.js`，修改词典后重新安装补丁即可生效；由于 `patches/` 目录内嵌在可执行文件中，发布前仍需重新构建。

### 开发脚本

位于 `src/scripts/`，均以 `src` 为工作目录运行：

| 脚本 | 用途 |
| --- | --- |
| `build_preload.js` | 将 `patches/src/preload` 模块组装为 `patches/preload.js` |
| `test_engine.js` + `mock_dom.js` | 在 Node VM 与模拟 DOM 中运行汉化引擎测试（89 项断言） |
| `import_dictionary.js <dictionary.js> [--write]` | 从上游词表（`dictionary` 与 `coreWords`）导入词条，按范畴路由到四个模块，过滤自映射、含中文、占位符或全角标点的键；默认仅预览，追加 `--write` 写回 |
| `prune_locales.js [--bundle <dir>] [--log <path>] [--write]` | 对照当前 Antigravity 前端包裁剪不再存在的词条；未指定 `--bundle` 时从 Antigravity 日志中查找本地服务地址并下载前端包；`locale_allowlist.json` 中的键始终保留；默认仅预览 |
| `audit_locales.js` | 检查跨文件重复词条、末尾标点变体与连字符/空格变体 |
| `sort_locales.py [dir]` | 按键名排序词典 JSON（需要 Python，默认处理 `patches/locales/zh-CN`） |

## 测试

```powershell
cd src
go test ./...                 # Go 单元测试：ASAR 封装、补丁流程与原生 UI 视图
node scripts/test_engine.js   # 汉化引擎测试（89 项断言）
go tool mygo vet              # Go vet 与原生 UI 检查
```

设置环境变量 `SCREENSHOT_DIR` 后运行 `go test -run TestScreenshots .`，可将各主题与状态下的界面截图输出到指定目录，用于检查主题与布局。

## 已知限制

- 仅支持 Windows：进程枚举/结束依赖 Win32 API，打开所在文件夹依赖 `explorer.exe`，窗口使用 Mica 云母材质。
- 原生菜单与系统弹窗的修补基于 Antigravity 当前版本的文本特征；Antigravity 升级后部分文本可能不再匹配而被跳过，需要更新 `surgical_patches.go` 与词库。
- Antigravity 自动更新可能覆盖 `app.asar`，导致汉化失效；重新执行“安装汉化”即可。
- 汉化通过修改本地安装文件实现，建议保留官方安装包以便彻底恢复。

## 许可证

本项目基于 MIT 协议开源。Google Antigravity 为其各自权利人的商标与产品，本项目与 Google 无关联。

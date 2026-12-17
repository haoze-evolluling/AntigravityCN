package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"antigravity-cn/internal/patcher"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	appVersion      = "4.0.0"
	appVersionLabel = "v4.0"
	githubRepoURL   = "https://github.com/haoze-evolluling/AntigravityCN"

	actionApply   = "apply"
	actionRestore = "restore"

	toastID      = "app-toast"
	toastTimeout = 2800 * time.Millisecond
)

var themeNames = map[string]string{
	"system": "跟随系统",
	"light":  "浅色模式",
	"dark":   "深色模式",
}

// AppStatus 是应用核心文件的检测状态。
type AppStatus struct {
	AsarExists   bool
	BackupExists bool
	IsLocalized  bool
	IsRunning    bool
}

// LogItem 是一条运行日志。
type LogItem struct {
	ID   int
	Time string
	Text string
	Type string
}

type settings struct {
	Theme string `json:"theme"`
}

type app struct {
	patchesFS fs.FS
	dataDir   string
	win       *mygo.Window
	ctx       *ui.Context

	page          *ui.Signal[string]
	asarPath      *ui.Signal[string]
	status        *ui.Signal[AppStatus]
	isLoading     *ui.Signal[bool]
	logs          *ui.Signal[[]LogItem]
	themeMode     *ui.Signal[string]
	showConflict  *ui.Signal[bool]
	pendingAction *ui.Signal[string]
	isMaximized   *ui.Signal[bool]

	nextLogID  int
	refreshSeq int
}

func newApp(patchesFS fs.FS, dataDir string) *app {
	return &app{
		patchesFS:     patchesFS,
		dataDir:       dataDir,
		page:          ui.NewSignal("dashboard"),
		asarPath:      ui.NewSignal(""),
		status:        ui.NewSignal(AppStatus{}),
		isLoading:     ui.NewSignal(false),
		logs:          ui.NewSignalFunc([]LogItem(nil), nil),
		themeMode:     ui.NewSignal(loadThemeMode(dataDir)),
		showConflict:  ui.NewSignal(false),
		pendingAction: ui.NewSignal(""),
		isMaximized:   ui.NewSignal(false),
	}
}

// start 创建主窗口并加载初始状态，须在 App.WhenReady 回调中调用。
func (a *app) start() {
	mygo.Theme.SetSource(nativeThemeSource(a.themeMode.Peek()))
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:             "Google Antigravity 简体中文汉化工具",
		Width:             1000,
		Height:            680,
		MinWidth:          900,
		MinHeight:         600,
		TitleBarStyle:     mygo.TitleBarHidden,
		HideWindowButtons: true,
		Transparent:       true,
		Vibrancy:          mygo.VibrancyMica,
		BackgroundColor:   "#0f131a",
		Content:           ui.View(a.view),
	})
	a.win = win
	a.isMaximized.Set(win.IsMaximized())
	win.OnMaximize(func() { a.post(func() { a.isMaximized.Set(true) }) })
	win.OnUnmaximize(func() { a.post(func() { a.isMaximized.Set(false) }) })
	win.OnRestore(func() { a.post(func() { a.isMaximized.Set(false) }) })
	a.loadInitialState()
}

// post 将 fn 投递到主线程执行。
func (a *app) post(fn func()) {
	if a.ctx != nil {
		a.ctx.Post(fn)
		return
	}
	if a.win != nil {
		a.win.Update(fn)
		return
	}
	fn()
}

func statusFrom(st patcher.AppStatus) AppStatus {
	return AppStatus{
		AsarExists:   st.AsarExists,
		BackupExists: st.BackupExists,
		IsLocalized:  st.IsLocalized,
		IsRunning:    st.IsRunning,
	}
}

func (a *app) loadInitialState() {
	path := patcher.FindAppAsar()
	a.asarPath.Set(path)
	a.refreshStatus(false)
}

// refreshStatus 在后台重新检测状态；showFeedback 为 true 时刷新后提示用户。
func (a *app) refreshStatus(showFeedback bool) {
	path := a.asarPath.Peek()
	a.refreshSeq++
	seq := a.refreshSeq
	go func() {
		st := patcher.CheckStatus(path)
		a.post(func() {
			if seq != a.refreshSeq {
				return
			}
			a.status.Set(statusFrom(st))
			if showFeedback {
				a.toast("状态已刷新")
			}
		})
	}()
}

// ---- 日志与提示 ----

func detectLogType(text string) string {
	switch {
	case strings.Contains(text, "==="):
		return "divider"
	case strings.Contains(text, "[OK]") || strings.Contains(text, "[+]") || strings.Contains(text, "完成") || strings.Contains(text, "成功"):
		return "success"
	case strings.Contains(text, "[*]"):
		return "info"
	case strings.Contains(text, "[!]") || strings.Contains(text, "警告"):
		return "warn"
	case strings.Contains(text, "[错误]") || strings.Contains(text, "失败"):
		return "error"
	default:
		return "system"
	}
}

func (a *app) emitLog(msg string) {
	item := LogItem{
		ID:   a.nextLogID,
		Time: time.Now().Format("15:04:05"),
		Text: msg,
		Type: detectLogType(msg),
	}
	a.nextLogID++
	a.logs.Update(func(items []LogItem) []LogItem {
		return append(items, item)
	})
}

func (a *app) toast(msg string) {
	if a.ctx == nil {
		return
	}
	a.ctx.AddToast(ui.Toast{
		ID:      toastID,
		Title:   msg,
		Timeout: toastTimeout,
	})
}

// ---- 主题 ----

func loadThemeMode(dataDir string) string {
	if dataDir == "" {
		return "system"
	}
	data, err := os.ReadFile(filepath.Join(dataDir, "settings.json"))
	if err != nil {
		return "system"
	}
	var s settings
	if err := json.Unmarshal(data, &s); err != nil {
		return "system"
	}
	switch s.Theme {
	case "light", "dark", "system":
		return s.Theme
	default:
		return "system"
	}
}

func saveThemeMode(dataDir, mode string) {
	if dataDir == "" {
		return
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return
	}
	data, err := json.MarshalIndent(settings{Theme: mode}, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(dataDir, "settings.json"), data, 0o644)
}

func (a *app) setThemeMode(mode string, showFeedback bool) {
	if _, ok := themeNames[mode]; !ok {
		mode = "system"
	}
	a.themeMode.Set(mode)
	saveThemeMode(a.dataDir, mode)
	if a.ctx != nil {
		a.applyUITheme(a.ctx, mode)
	}
	if a.win != nil {
		mygo.Theme.SetSource(nativeThemeSource(mode))
	}
	if showFeedback {
		a.toast("已切换为" + themeNames[mode])
	}
}

// ---- 界面状态派生 ----

func (a *app) localizationLabel() string {
	st := a.status.Get()
	if !st.AsarExists {
		return "待检测"
	}
	if st.IsLocalized {
		return "已汉化"
	}
	return "英文原版"
}

func (a *app) localizationStatus() string {
	st := a.status.Get()
	if !st.AsarExists {
		return "warn"
	}
	if st.IsLocalized {
		return "ok"
	}
	return "default"
}

func (a *app) localizationDesc() string {
	st := a.status.Get()
	if !st.AsarExists {
		return "尚未检测到 app.asar，请先选择 Antigravity 安装目录中的核心文件。"
	}
	if st.IsLocalized {
		return "当前为简体中文界面，可更新补丁或随时还原官方英文原版。"
	}
	return "当前为官方英文界面，安装汉化后即可切换为简体中文。"
}

func (a *app) actionHint() string {
	st := a.status.Get()
	if !st.AsarExists {
		return "请先选择有效的 app.asar 文件，再开始安装汉化。"
	}
	if st.IsRunning {
		return "客户端正在运行，安装或还原时会先请求关闭 Antigravity。"
	}
	if st.IsLocalized {
		return "当前已安装简体中文补丁，可更新汉化或还原官方英文原版。"
	}
	return "核心文件已就绪，安装汉化后即可体验简体中文界面。"
}

func (a *app) restoreTitle() string {
	st := a.status.Get()
	if !st.BackupExists {
		return "未检测到可用于还原的原版备份"
	}
	if !st.IsLocalized {
		return "当前已是官方英文原版，无需还原"
	}
	return "从备份还原为官方英文原版"
}

func (a *app) pathFileName() string {
	p := a.asarPath.Get()
	if p == "" {
		return "尚未选择 app.asar"
	}
	norm := strings.ReplaceAll(p, "\\", "/")
	if i := strings.LastIndex(norm, "/"); i >= 0 {
		name := norm[i+1:]
		if name != "" {
			return name
		}
	}
	return p
}

func (a *app) pathDirectory() string {
	p := a.asarPath.Get()
	if p == "" {
		return "请浏览并选择 Antigravity 的核心文件"
	}
	if i := strings.LastIndexAny(p, `\/`); i > 0 {
		return p[:i]
	}
	return p
}

// ---- 交互动作 ----

func (a *app) browsePath() {
	win := a.win
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: win,
			Title:  "选择 Antigravity 的 app.asar 文件",
			Filters: []mygo.FileFilter{
				{Name: "Electron Asar Archive (*.asar)", Extensions: []string{"asar"}},
				{Name: "所有文件 (*.*)", Extensions: []string{"*"}},
			},
		})
		if err != nil {
			errText := err.Error()
			a.post(func() { a.emitLog("[错误] 选择文件失败: " + errText) })
			return
		}
		if len(paths) == 0 {
			return
		}
		selected := paths[0]
		st := patcher.CheckStatus(selected)
		a.post(func() {
			a.asarPath.Set(selected)
			a.status.Set(statusFrom(st))
			a.emitLog("[*] 已选择文件: " + selected)
		})
	}()
}

func (a *app) copyPath() {
	path := a.asarPath.Peek()
	if path == "" {
		a.toast("尚未选择 app.asar 路径")
		return
	}
	if a.ctx != nil {
		a.ctx.WriteClipboard(path)
	}
	a.toast("路径已复制")
}

func (a *app) copyLogs() {
	items := a.logs.Peek()
	var b strings.Builder
	for i, item := range items {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "[%s] %s", item.Time, item.Text)
	}
	if a.ctx != nil {
		a.ctx.WriteClipboard(b.String())
	}
	a.toast("日志已复制")
}

func (a *app) clearLogs() {
	a.logs.Set(nil)
	a.toast("日志已清空")
}

func (a *app) openContainingFolder() {
	path := a.asarPath.Peek()
	if path == "" {
		a.toast("尚未选择 app.asar 路径")
		return
	}
	if err := exec.Command("explorer.exe", "/select,", path).Start(); err != nil {
		a.toast("无法打开所在文件夹: " + err.Error())
	}
}

func (a *app) openExternalUrl(url string) {
	if url == "" {
		url = githubRepoURL
	}
	if a.ctx != nil {
		a.ctx.OpenURL(url)
	}
	a.toast("已在浏览器中打开链接")
}

func (a *app) minimizeWindow() {
	if a.win != nil {
		a.win.Minimize()
	}
}

func (a *app) toggleMaximize() {
	if a.win != nil {
		a.win.ToggleMaximize()
	}
}

func (a *app) closeWindow() {
	if a.win != nil {
		a.win.Close()
	}
}

func (a *app) handleApply() {
	if !a.status.Peek().AsarExists {
		a.toast("请先选择 app.asar 文件")
		return
	}
	if a.status.Peek().IsRunning {
		a.pendingAction.Set(actionApply)
		a.showConflict.Set(true)
		return
	}
	a.executeApply(false)
}

func (a *app) handleRestore() {
	st := a.status.Peek()
	if !st.AsarExists {
		a.toast("请先选择 app.asar 文件")
		return
	}
	if !st.BackupExists {
		a.toast("未找到原版备份文件，无法还原")
		return
	}
	if st.IsRunning {
		a.pendingAction.Set(actionRestore)
		a.showConflict.Set(true)
		return
	}
	a.executeRestore(false)
}

func (a *app) cancelConflict() {
	a.pendingAction.Set("")
	a.showConflict.Set(false)
	a.emitLog("[提示] 操作已取消（应用正在运行）")
}

func (a *app) confirmConflict() {
	action := a.pendingAction.Peek()
	a.pendingAction.Set("")
	a.showConflict.Set(false)
	switch action {
	case actionApply:
		a.executeApply(true)
	case actionRestore:
		a.executeRestore(true)
	}
}

// runTask 执行后台任务，并在结束后刷新状态与提示。
func (a *app) runTask(begin func(), task func(path string, log func(string)) error, finishLog func(), successMsg, failPrefix string) {
	path := a.asarPath.Peek()
	a.isLoading.Set(true)
	if begin != nil {
		begin()
	}
	go func() {
		log := func(msg string) { a.post(func() { a.emitLog(msg) }) }
		err := task(path, log)
		errText := ""
		if err != nil {
			errText = err.Error()
			a.post(func() { a.emitLog(fmt.Sprintf("[错误] %s: %s", failPrefix, errText)) })
		} else if finishLog != nil {
			a.post(finishLog)
		}
		st := patcher.CheckStatus(path)
		a.post(func() {
			a.status.Set(statusFrom(st))
			a.isLoading.Set(false)
			if errText != "" {
				a.toast(failPrefix + ": " + errText)
			} else {
				a.toast(successMsg)
			}
		})
	}()
}

func (a *app) executeApply(autoClose bool) {
	a.runTask(
		func() {
			a.emitLog("================================================")
			a.emitLog("开始安装汉化...")
		},
		func(path string, log func(string)) error {
			return patcher.ApplyPatch(path, a.patchesFS, log, &patcher.PatchOptions{AutoCloseProcess: autoClose})
		},
		func() {
			a.emitLog("================================================")
			a.emitLog("汉化完成，可启动 Antigravity 查看效果。")
		},
		"汉化完成",
		"汉化失败",
	)
}

func (a *app) executeRestore(autoClose bool) {
	a.runTask(
		func() {
			a.emitLog("================================================")
			a.emitLog("开始还原英文原版...")
		},
		func(path string, log func(string)) error {
			return patcher.RestoreOriginal(path, log, &patcher.PatchOptions{AutoCloseProcess: autoClose})
		},
		func() {
			a.emitLog("================================================")
			a.emitLog("已恢复为英文原版。")
		},
		"已还原为英文原版",
		"还原失败",
	)
}

func (a *app) executeCleanCache() {
	var count int
	a.runTask(
		func() {
			a.emitLog("================================================")
			a.emitLog("开始清理应用缓存...")
		},
		func(_ string, log func(string)) error {
			var err error
			count, err = patcher.CleanAppCache(log)
			return err
		},
		func() {
			a.emitLog("================================================")
			a.emitLog(fmt.Sprintf("缓存清理完成，共清理 %d 处目录（不影响配置和账号）。", count))
		},
		"缓存已清理",
		"清理缓存失败",
	)
}

func (a *app) handleLaunch() {
	path := a.asarPath.Peek()
	a.emitLog("[*] 正在启动 Antigravity...")
	go func() {
		err := patcher.LaunchAntigravity(path)
		if err != nil {
			errText := err.Error()
			a.post(func() {
				a.emitLog("[错误] 启动失败: " + errText)
				a.toast("启动失败: " + errText)
				if a.ctx != nil {
					a.ctx.After(1500*time.Millisecond, func() { a.refreshStatus(false) })
				}
			})
			return
		}
		a.post(func() {
			a.emitLog("[OK] Antigravity 已启动。")
			a.toast("已启动 Antigravity")
			if a.ctx != nil {
				a.ctx.After(1500*time.Millisecond, func() { a.refreshStatus(false) })
			}
		})
	}()
}

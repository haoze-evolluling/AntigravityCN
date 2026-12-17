package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func newTestApp() *app {
	a := newApp(nil, "")
	a.asarPath.Set(`C:\Program Files\Antigravity\resources\app.asar`)
	a.status.Set(AppStatus{AsarExists: true, BackupExists: true, IsLocalized: true, IsRunning: false})
	return a
}

func TestDashboardView(t *testing.T) {
	a := newTestApp()
	a.emitLog("================================================")
	a.emitLog("开始安装汉化...")
	a.emitLog("[*] 正在写入补丁")
	a.emitLog("[OK] 汉化完成")
	a.emitLog("[!] 警告示例")
	a.emitLog("[错误] 失败示例")
	tt := ui.NewTester(a.view, 1000, 680)
	tt.Advance(400 * time.Millisecond)

	for _, want := range []string{
		"AntigravityCN", "汉化工具", "5.0", "汉化", "设置",
		"本地汉化管理", "汉化工作台", "已汉化",
		"当前为简体中文界面，可更新补丁或随时还原官方英文原版。",
		"汉化状态", "简体中文补丁已安装",
		"核心文件", "已就绪", "app.asar 已就绪，原版备份可用",
		"运行状态", "可操作", "客户端未运行，可安全修改",
		"目标路径", "原版备份可用", "app.asar",
		`C:\Program Files\Antigravity\resources`,
		"浏览", "清理缓存", "刷新检测",
		"当前已安装简体中文补丁，可更新汉化或还原官方英文原版。",
		"更新汉化", "还原英文原版", "启动 Antigravity",
		"运行日志", "6 条", "开始安装汉化...", "[OK] 汉化完成",
	} {
		if !tt.HasText(want) {
			t.Errorf("dashboard missing text %q", want)
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	if !tt.Animating() && tt.FrameRequested() {
		// 允许 FollowEnd 等请求，但不应处于持续动画。
	}
}

func TestDashboardStates(t *testing.T) {
	a := newApp(nil, "")
	tt := ui.NewTester(a.view, 1000, 680)
	tt.Advance(300 * time.Millisecond)

	for _, want := range []string{
		"待检测", "英文原版", "未找到", "可操作",
		"尚未检测到 app.asar，请先选择 Antigravity 安装目录中的核心文件。",
		"等待检测核心文件", "未找到 app.asar，请重新选择", "客户端未运行，可安全修改",
		"尚未选择 app.asar", "请浏览并选择 Antigravity 的核心文件", "原版备份未生成",
		"请先选择有效的 app.asar 文件，再开始安装汉化。",
		"安装汉化", "操作日志将在这里显示",
		"安装、还原或清理缓存后，可以查看完整执行步骤。",
	} {
		if !tt.HasText(want) {
			t.Errorf("empty-state dashboard missing text %q", want)
		}
	}

	// 英文原版 + 运行中。
	a.asarPath.Set(`D:\Apps\Antigravity\resources\app.asar`)
	a.status.Set(AppStatus{AsarExists: true, BackupExists: false, IsLocalized: false, IsRunning: true})
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	for _, want := range []string{
		"英文原版", "运行中", "已就绪",
		"当前为官方英文界面，安装汉化后即可切换为简体中文。",
		"Antigravity 正在运行，安装或还原前会请求关闭客户端。",
		"客户端运行中，修改前需关闭",
		"客户端正在运行，安装或还原时会先请求关闭 Antigravity。",
		"Antigravity 已运行", "app.asar 已就绪，尚未生成备份",
	} {
		if !tt.HasText(want) {
			t.Errorf("english/running dashboard missing text %q", want)
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestSettingsAndThemeSwitch(t *testing.T) {
	a := newTestApp()
	tt := ui.NewTester(a.view, 1000, 680)
	tt.Advance(300 * time.Millisecond)

	if err := tt.Click("设置"); err != nil {
		t.Fatalf("click settings nav: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if a.page.Peek() != "settings" {
		t.Fatalf("page = %q, want settings", a.page.Peek())
	}
	for _, want := range []string{
		"外观", "选择适合当前环境与使用习惯的界面主题。",
		"帮助与关于", "了解备份与还原机制，或访问项目开源仓库。",
		"外观主题", "选择 Material Design 3 的色彩与深浅模式", "当前：跟随系统",
		"跟随系统", "自动同步并匹配操作系统深浅色设置",
		"浅色模式", "明亮通透的 Material 3 浅色工作界面",
		"深色模式", "沉浸舒适的夜间模式，与系统云母材质深度融合",
		"数据安全与项目信息", "汉化过程可逆，并会自动保留官方原版文件", "MIT 协议",
		"安全自动备份", "app.asar.backup", "无损原版还原",
		"haoze-evolluling / AntigravityCN",
		"基于 Material Design 3 构建的 Antigravity 简体中文汉化工具。",
		githubRepoURL, "打开仓库",
	} {
		if !tt.HasText(want) {
			t.Errorf("settings missing text %q", want)
		}
	}

	if err := tt.Click("浅色模式"); err != nil {
		t.Fatalf("click light theme: %v", err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if a.themeMode.Peek() != "light" {
		t.Errorf("themeMode = %q, want light", a.themeMode.Peek())
	}
	if !tt.HasText("已切换为浅色模式") || !tt.HasText("当前：浅色模式") {
		t.Errorf("light switch feedback missing; texts: %v", tt.Texts())
	}

	if err := tt.Click("打开仓库"); err != nil {
		t.Fatalf("click open repo: %v", err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	urls := tt.OpenedURLs()
	if len(urls) == 0 || urls[len(urls)-1] != githubRepoURL {
		t.Errorf("opened urls = %v, want %s", urls, githubRepoURL)
	}
	if !tt.HasText("已在浏览器中打开链接") {
		t.Errorf("missing open-url toast")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestConflictDialog(t *testing.T) {
	a := newTestApp()
	a.status.Set(AppStatus{AsarExists: true, BackupExists: true, IsLocalized: false, IsRunning: true})
	tt := ui.NewTester(a.view, 1000, 680)
	tt.Advance(300 * time.Millisecond)

	if err := tt.Click("安装汉化"); err != nil {
		t.Fatalf("click apply: %v", err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if !a.showConflict.Peek() || a.pendingAction.Peek() != actionApply {
		t.Fatalf("conflict not opened: open=%v action=%q", a.showConflict.Peek(), a.pendingAction.Peek())
	}
	for _, want := range []string{
		"Antigravity 正在运行",
		"修改应用核心文件前需要先关闭正在运行的 Antigravity 实例，以避免文件被操作系统锁定导致补丁写入失败。",
		"取消", "关闭程序并继续",
	} {
		if !tt.HasText(want) {
			t.Errorf("dialog missing text %q", want)
		}
	}

	if err := tt.Click("取消"); err != nil {
		t.Fatalf("click cancel: %v", err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if a.showConflict.Peek() || a.pendingAction.Peek() != "" {
		t.Errorf("dialog not dismissed: open=%v action=%q", a.showConflict.Peek(), a.pendingAction.Peek())
	}
	if !tt.HasText("[提示] 操作已取消（应用正在运行）") {
		t.Errorf("cancel log missing; texts: %v", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestConflictDialogEscapeAndRefresh(t *testing.T) {
	a := newTestApp()
	a.status.Set(AppStatus{AsarExists: true, BackupExists: true, IsLocalized: true, IsRunning: true})
	tt := ui.NewTester(a.view, 1000, 680)
	tt.Advance(300 * time.Millisecond)

	if err := tt.Click("更新汉化"); err != nil {
		t.Fatalf("click update: %v", err)
	}
	tt.Frame()
	if !a.showConflict.Peek() {
		t.Fatal("dialog not open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if a.showConflict.Peek() || a.pendingAction.Peek() != "" {
		t.Errorf("escape did not dismiss dialog: open=%v action=%q", a.showConflict.Peek(), a.pendingAction.Peek())
	}
	if !tt.HasText("[提示] 操作已取消（应用正在运行）") {
		t.Errorf("escape cancel log missing")
	}

	// 刷新检测：文件不存在，应变为待检测并提示。
	if err := tt.Click("刷新检测"); err != nil {
		t.Fatalf("click refresh: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if a.status.Peek().AsarExists == false && tt.HasText("状态已刷新") {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("状态已刷新") {
		t.Errorf("refresh toast missing; texts: %v", tt.Texts())
	}
	if a.status.Peek().AsarExists {
		t.Errorf("status should be cleared for missing path: %+v", a.status.Peek())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestLogsCopyAndClear(t *testing.T) {
	a := newTestApp()
	tt := ui.NewTester(a.view, 1000, 680)
	tt.Advance(300 * time.Millisecond)

	// 空路径复制提示。
	if err := tt.Click("复制完整路径"); err != nil {
		t.Fatalf("click copy path: %v", err)
	}
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if !tt.HasText("路径已复制") {
		t.Errorf("copy path toast missing")
	}
	if got := tt.Clipboard(); got != a.asarPath.Peek() {
		t.Errorf("clipboard = %q, want path", got)
	}

	a.emitLog("[*] 第一行")
	a.emitLog("[OK] 第二行")
	tt.Frame()
	tt.Advance(300 * time.Millisecond)

	if err := tt.Click("复制全部运行日志"); err != nil {
		t.Fatalf("click copy logs: %v", err)
	}
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	clip := tt.Clipboard()
	if !strings.Contains(clip, "[") || !strings.Contains(clip, "[*] 第一行") || !strings.Contains(clip, "[OK] 第二行") {
		t.Errorf("clipboard logs = %q", clip)
	}
	if !tt.HasText("日志已复制") {
		t.Errorf("copy logs toast missing")
	}

	if err := tt.Click("清空运行日志"); err != nil {
		t.Fatalf("click clear logs: %v", err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if len(a.logs.Peek()) != 0 || !tt.HasText("日志已清空") || !tt.HasText("操作日志将在这里显示") {
		t.Errorf("clear logs failed: len=%d texts=%v", len(a.logs.Peek()), tt.Texts())
	}
}

func TestThemePersistence(t *testing.T) {
	dir := t.TempDir()
	if got := loadThemeMode(dir); got != "system" {
		t.Errorf("default theme = %q, want system", got)
	}
	saveThemeMode(dir, "dark")
	if got := loadThemeMode(dir); got != "dark" {
		t.Errorf("saved theme = %q, want dark", got)
	}
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadThemeMode(dir); got != "system" {
		t.Errorf("invalid theme = %q, want system", got)
	}
}

func TestScreenshots(t *testing.T) {
	outDir := os.Getenv("SCREENSHOT_DIR")
	if outDir == "" {
		t.Skip("SCREENSHOT_DIR not set")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	save := func(name string, tt *ui.Tester) {
		tt.Advance(500 * time.Millisecond)
		img := tt.Image()
		f, err := os.Create(filepath.Join(outDir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}

	// 深色 · 已汉化 + 日志
	a := newTestApp()
	a.themeMode.Set("dark")
	a.emitLog("================================================")
	a.emitLog("开始安装汉化...")
	a.emitLog("[*] 正在解析 app.asar 并写入汉化补丁")
	a.emitLog("[OK] 汉化补丁写入完成")
	a.emitLog("================================================")
	a.emitLog("汉化完成，可启动 Antigravity 查看效果。")
	tt := ui.NewTester(a.view, 1000, 680)
	save("dashboard-dark.png", tt)

	// 浅色 · 空态
	b := newApp(nil, "")
	b.themeMode.Set("light")
	tt2 := ui.NewTester(b.view, 1000, 680)
	save("dashboard-light-empty.png", tt2)

	// 深色 · 英文原版 + 运行中
	c := newApp(nil, "")
	c.themeMode.Set("dark")
	c.asarPath.Set(`C:\Program Files\Antigravity\resources\app.asar`)
	c.status.Set(AppStatus{AsarExists: true, BackupExists: false, IsLocalized: false, IsRunning: true})
	tt3 := ui.NewTester(c.view, 1000, 680)
	save("dashboard-dark-running.png", tt3)

	// 浅色 · 设置页
	d := newTestApp()
	d.themeMode.Set("light")
	tt4 := ui.NewTester(d.view, 1000, 680)
	if err := tt4.Click("设置"); err != nil {
		t.Fatal(err)
	}
	tt4.Frame()
	save("settings-light.png", tt4)

	// 深色 · 设置页
	e := newTestApp()
	e.themeMode.Set("dark")
	tt5 := ui.NewTester(e.view, 1000, 680)
	if err := tt5.Click("设置"); err != nil {
		t.Fatal(err)
	}
	tt5.Frame()
	save("settings-dark.png", tt5)

	// 深色 · 冲突弹窗
	f := newTestApp()
	f.themeMode.Set("dark")
	f.status.Set(AppStatus{AsarExists: true, BackupExists: true, IsLocalized: false, IsRunning: true})
	tt6 := ui.NewTester(f.view, 1000, 680)
	if err := tt6.Click("安装汉化"); err != nil {
		t.Fatal(err)
	}
	tt6.Frame()
	save("conflict-dark.png", tt6)

	// 窄窗口 · 900x600
	g := newTestApp()
	g.themeMode.Set("dark")
	tt7 := ui.NewTester(g.view, 900, 600)
	save("dashboard-narrow.png", tt7)

	// 浅色 · 已汉化（用于 README 应用预览）
	h := newTestApp()
	h.themeMode.Set("light")
	tt8 := ui.NewTester(h.view, 1000, 680)
	save("dashboard-light.png", tt8)
}

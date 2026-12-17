package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// settingsPage 构建设置页面。
func (a *app) settingsPage(narrow *ui.Memo[bool], minH *ui.Memo[float32]) {
	ui.Column().Style(pageStyle(1040, minH), s.Gap(14)).Children(func() {
		settingsSection(narrow, "外观", "选择适合当前环境与使用习惯的界面主题。", a.themeSettings)
		settingsSection(narrow, "帮助与关于", "了解备份与还原机制，或访问项目开源仓库。", a.helpAbout)
	})
}

// settingsSection 构建设置页的分节标题与内容。
func settingsSection(narrow *ui.Memo[bool], eyebrow, desc string, body func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Padding(0, 2),
			s.Dynamic(func() s.Attr {
				if narrow.Get() {
					return s.Of(s.Direction(s.Vertical), s.Align(s.Start), s.Gap(2))
				}
				return s.Of(s.Direction(s.Horizontal), s.Align(s.Baseline), s.Justify(s.SpaceBetween), s.Gap(16))
			}),
		).Children(func() {
			ui.Text(eyebrow).Style(
				s.FontSize(12), s.FontWeight(s.Medium), s.LetterSpacing(0.8), s.TextColor(cPrimary),
			)
			ui.Text(desc).Style(s.FontSize(12), s.TextColor(cOnSurfaceVariant))
		})
		body()
	})
}

// themeSettings 构建"外观主题"卡片。
func (a *app) themeSettings() {
	mdCard("outlined", func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center),
			s.Justify(s.SpaceBetween), s.Gap(12), s.MarginBottom(12),
		).Children(func() {
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.MinWidth(0)).Children(func() {
				ui.Icon(icPalette).Style(s.Width(20), s.Height(20), s.TextColor(cPrimary), s.NoShrink(true))
				ui.Column().Style(s.MinWidth(0)).Children(func() {
					ui.Text("外观主题").Style(
						s.FontSize(13), s.FontWeight(s.Medium), s.LetterSpacing(0.1),
						s.LineHeight(18.0 / 13.0), s.TextColor(cOnSurface),
					)
					ui.Text("选择 Material Design 3 的色彩与深浅模式").Style(
						s.FontSize(12), s.LetterSpacing(0.3), s.LineHeight(16.0 / 12.0),
						s.TextColor(cOnSurfaceVariant), s.MarginTop(2),
					)
				})
			})
			mdBadge(func() string { return "当前：" + themeNames[a.themeMode.Get()] }, "default", false)
		})

		ui.Box().Style(
			s.Width(s.Fill), s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(10),
		).Children(func() {
			a.themeCard("system", "跟随系统", "自动同步并匹配操作系统深浅色设置", icDesktopWin)
			a.themeCard("light", "浅色模式", "明亮通透的 Material 3 浅色工作界面", icLightMode)
			a.themeCard("dark", "深色模式", "沉浸舒适的夜间模式，与系统云母材质深度融合", icDarkMode)
		})
	})
}

// themeCard 构建单张主题选择卡片。
func (a *app) themeCard(id, name, detail string, icon *ui.SVG) {
	isActive := func() bool { return a.themeMode.Get() == id }
	ui.ButtonBase().
		Role(ui.RoleRadio).
		Checked(isActive).
		Label(name).
		OnClick(func() { a.setThemeMode(id, true) }).
		Style(
			s.Width(s.Fill), s.MinHeight(130), s.Padding(12), s.Radius(12),
			s.Direction(s.Vertical), s.Align(s.Stretch), s.Justify(s.Start), s.Gap(8),
			s.Cursor(s.CursorPointer), s.NoShrink(true),
			ui.Animate(cardTransition),
			s.Dynamic(func() s.Attr {
				if isActive() {
					return s.Of(
						s.Background(cSurfaceContainerLow),
						s.BorderWidth(1), s.BorderColor(cPrimary),
						s.Shadow(s.BoxShadow{Spread: 1, Color: cPrimary, Inset: true}),
					)
				}
				return s.Of(
					s.Background(cSurfaceContainerLow),
					s.BorderWidth(1), s.BorderColor(cOutlineVariant),
					s.Hover(s.BorderColor(cOutline)),
				)
			}),
		).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
		).Children(func() {
			ui.Box().Style(
				s.Width(32), s.Height(32), s.Radius(8),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
				s.Dynamic(func() s.Attr {
					if isActive() {
						return s.Of(s.Background(cPrimary), s.TextColor(cOnPrimary))
					}
					return s.Of(s.Background(cSurfaceContainerHigh), s.TextColor(cPrimary))
				}),
			).Children(func() {
				ui.Icon(icon).Style(s.Width(20), s.Height(20))
			})
			ui.Box().Style(
				s.Width(20), s.Height(20), s.Radius(10), s.BorderWidth(2),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
				s.Dynamic(func() s.Attr {
					if isActive() {
						return s.BorderColor(cPrimary)
					}
					return s.BorderColor(cOutline)
				}),
			).Children(func() {
				ui.Show(isActive, func() {
					ui.Box().Style(s.Width(10), s.Height(10), s.Radius(5), s.Background(cPrimary))
				})
			})
		})
		ui.Column().Style(s.Gap(3)).Children(func() {
			ui.Text(name).Style(
				s.FontSize(13), s.FontWeight(s.Medium), s.LetterSpacing(0.1),
				s.LineHeight(18.0 / 13.0), s.TextColor(cOnSurface),
			)
			ui.Text(detail).Style(
				s.FontSize(12), s.LetterSpacing(0.3), s.LineHeight(1.4), s.TextColor(cOnSurfaceVariant),
			)
		})
	})
}

// helpAbout 构建"数据安全与项目信息"卡片。
func (a *app) helpAbout() {
	mdCard("outlined", func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center),
			s.Justify(s.SpaceBetween), s.Gap(12), s.MarginBottom(12),
		).Children(func() {
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.MinWidth(0)).Children(func() {
				ui.Icon(icInfo).Style(s.Width(20), s.Height(20), s.TextColor(cPrimary), s.NoShrink(true))
				ui.Column().Style(s.MinWidth(0)).Children(func() {
					ui.Text("数据安全与项目信息").Style(
						s.FontSize(13), s.FontWeight(s.Medium), s.LetterSpacing(0.1),
						s.LineHeight(18.0 / 13.0), s.TextColor(cOnSurface),
					)
					ui.Text("汉化过程可逆，并会自动保留官方原版文件").Style(
						s.FontSize(12), s.LetterSpacing(0.3), s.LineHeight(16.0 / 12.0),
						s.TextColor(cOnSurfaceVariant), s.MarginTop(2),
					)
				})
			})
			mdBadge("MIT 协议", "default", false)
		})

		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			infoRow(icLockFill, "安全自动备份", func() {
				ui.RichText(func() {
					ui.Text("首次安装汉化时，会自动在同目录下生成 ")
					ui.Text("app.asar.backup").Style(s.Font("monospace"), s.TextColor(cPrimary))
					ui.Text(" 官方原始备份。")
				}).Style(
					s.FontSize(12), s.LetterSpacing(0.3), s.LineHeight(1.55), s.TextColor(cOnSurfaceVariant),
				)
			})
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cOutlineVariant))
			infoRow(icBackupRestore, "无损原版还原", func() {
				ui.Text("随时从备份还原至未经修改的官方英文程序，不保留额外缓存或配置变更。").Style(
					s.FontSize(12), s.LetterSpacing(0.3), s.LineHeight(1.55), s.TextColor(cOnSurfaceVariant),
				)
			})
		})

		ui.Row().Style(
			s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center),
			s.Justify(s.SpaceBetween), s.Gap(18),
			s.MarginTop(4), s.PaddingTop(13),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(cOutlineVariant),
		).Children(func() {
			ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(5)).Children(func() {
				ui.Text("haoze-evolluling / AntigravityCN").Style(
					s.FontSize(14), s.FontWeight(s.Medium), s.LetterSpacing(0.15),
					s.LineHeight(20.0 / 14.0), s.TextColor(cOnSurface),
				)
				ui.Text("基于 Material Design 3 构建的 Antigravity 简体中文汉化工具。").Style(
					s.FontSize(12), s.LineHeight(1.5), s.TextColor(cOnSurfaceVariant),
				)
				ui.Text(githubRepoURL).Style(
					s.Font("monospace"), s.FontSize(11), s.FontWeight(s.Medium), s.LetterSpacing(0.5),
					s.TextColor(cPrimary),
				).Selectable()
			})
			mdButton("tonal", "打开仓库", icArrowOutward, 17, func() { a.openExternalUrl("") },
				nil, nil, "在默认浏览器中打开 GitHub 仓库")
		})
	})
}

// infoRow 构建带图标的说明行。
func infoRow(icon *ui.SVG, title string, body func()) {
	ui.Row().Style(
		s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(14), s.Padding(10, 2),
	).Children(func() {
		ui.Box().Style(
			s.Width(32), s.Height(32), s.Radius(12),
			s.Background(cTertiaryContainer), s.TextColor(cOnTertiaryContainer),
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		).Children(func() {
			ui.Icon(icon).Style(s.Width(20), s.Height(20))
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(13), s.FontWeight(s.Medium), s.LetterSpacing(0.1),
				s.LineHeight(18.0 / 13.0), s.TextColor(cOnSurface),
			)
			body()
		})
	})
}

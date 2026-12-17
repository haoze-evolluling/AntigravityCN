package main

import (
	"github.com/egoist/mygo/ui"
	s "github.com/egoist/mygo/style"
)

// view 构建整个应用的原生界面。
func (a *app) view() {
	c := ui.Current()
	a.ctx = c
	a.applyUITheme(c, a.themeMode.Peek())

	c.Root().Style(s.Dynamic(func() s.Attr {
		if c.Vibrancy().Get() {
			return s.Background(s.Transparent)
		}
		return s.Attr{}
	}))

	narrow := ui.NewMemo(func() bool {
		return c.Size().Get().Width < 980
	})
	contentMinHeight := ui.NewMemo(func() float32 {
		return c.Size().Get().Height - 78
	})

	// 弹窗通过 Esc 或点击外部关闭时，同步清理待执行动作并记录取消日志。
	ui.Watch(a.showConflict.Get, func(open, prev bool) {
		if !open && prev && a.pendingAction.Peek() != "" {
			a.cancelConflict()
		}
	})

	a.toastViewport()

	ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(cSurface), s.Overflow(s.Clip),
	).Children(func() {
		a.sidebar(narrow)
		ui.Column().Style(
			s.Grow(1), s.Height(s.Fill), s.MinWidth(0),
			s.Background(cSurface), s.Overflow(s.Clip),
		).Children(func() {
			a.titlebar()
			a.content(narrow, contentMinHeight)
		})
	})

	a.conflictDialog()
}

// sidebar 构建左侧导航栏。
func (a *app) sidebar(narrow *ui.Memo[bool]) {
	ui.Column().Style(
		s.Height(s.Fill), s.Direction(s.Vertical),
		s.Background(cSurfaceContainerLow),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(cOutlineVariant),
		s.Padding(14, 10),
		s.Overflow(s.Clip),
		s.Width(func() s.Length {
			if narrow.Get() {
				return s.Px(76)
			}
			return s.Px(200)
		}),
		s.MinWidth(func() s.Length {
			if narrow.Get() {
				return s.Px(76)
			}
			return s.Px(200)
		}),
		ui.Animate(sidebarTransition),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(cOutlineVariant),
			s.Dynamic(func() s.Attr {
				if narrow.Get() {
					return s.Of(s.Justify(s.Center), s.Padding(8, 0, 16, 0))
				}
				return s.Of(s.Justify(s.Start), s.Padding(8, 8, 14, 8))
			}),
		).DragWindow().Children(func() {
			ui.Image(icLogo).Fit(ui.Contain).Style(s.Width(32), s.Height(32), s.NoShrink(true))
			ui.Show(func() bool { return !narrow.Get() }, func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text("AntigravityCN").Style(
						s.FontSize(14), s.FontWeight(s.Medium), s.LetterSpacing(0.15),
						s.LineHeight(1.2), s.TextColor(cOnSurface), s.SingleLine(true),
					)
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.MarginTop(3)).Children(func() {
						ui.Text("汉化工具").Style(
							s.FontSize(11), s.FontWeight(s.Medium), s.LetterSpacing(0.5),
							s.LineHeight(14.0 / 11.0), s.TextColor(cOnSurfaceVariant),
						)
						mdBadge(appVersionLabel, "default", false, s.FontSize(9.5), s.Padding(1, 7))
					})
				})
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.MarginTop(14), s.Grow(1)).Children(func() {
			a.navItem("dashboard", "汉化", "汉化管理", icTranslate, narrow)
			a.navItem("settings", "设置", "偏好设置", icSettings, narrow)
		})
	})
}

// navItem 构建侧边栏导航项。
func (a *app) navItem(id, label, tip string, icon *ui.SVG, narrow *ui.Memo[bool]) {
	isActive := func() bool { return a.page.Get() == id }
	ui.ButtonBase().
		Label(label).
		Tooltip(tip).
		OnClick(func() { a.page.Set(id) }).
		Style(
			s.Width(s.Fill), s.Height(52), s.Radius(999),
			s.Direction(s.Horizontal), s.Align(s.Center),
			s.Cursor(s.CursorPointer), s.NoShrink(true),
			ui.Animate(buttonTransition),
			s.Dynamic(func() s.Attr {
				if narrow.Get() {
					return s.Of(s.Justify(s.Center), s.Padding(0))
				}
				return s.Of(s.Justify(s.Start), s.Padding(0, 14), s.Gap(12))
			}),
			s.Dynamic(func() s.Attr {
				if isActive() {
					return s.Of(
						s.Background(cSecondaryContainer),
						s.TextColor(cOnSecondaryContainer),
						s.FontSize(14), s.FontWeight(s.Bold), s.LetterSpacing(0.1),
					)
				}
				return s.Of(
					s.Background(s.Transparent),
					s.TextColor(cOnSurfaceVariant),
					s.FontSize(14), s.FontWeight(s.Medium), s.LetterSpacing(0.1),
					s.Hover(s.Background(cOnSurfaceTint)),
					s.Pressed(s.Background(cOnSurfaceTintPressed)),
				)
			}),
		).Children(func() {
		ui.Icon(icon).Style(s.Width(20), s.Height(20), s.NoShrink(true))
		ui.Show(func() bool { return !narrow.Get() }, func() {
			ui.Text(label).Style(s.NoWrap(true))
		})
	})
}

// titlebar 构建自定义标题栏（面包屑 + 窗口控制）。
func (a *app) titlebar() {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(44), s.MinHeight(44), s.Padding(0, 16),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
		s.Background(cSurfaceContainerLow),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(cOutlineVariant),
	).Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(func() string {
				if a.page.Get() == "settings" {
					return "设置"
				}
				return "汉化"
			}).Style(s.FontSize(13), s.FontWeight(s.Medium), s.LetterSpacing(0.1), s.TextColor(cOnSurface))
			ui.Text("·").Style(s.FontSize(12), s.TextColor(cOnSurfaceVariant))
			ui.Text(func() string {
				if a.page.Get() == "settings" {
					return "外观主题与项目信息"
				}
				return "操作面板与运行日志"
			}).Style(s.FontSize(12), s.TextColor(cOnSurfaceVariant))
		})

		// 中间空白区域用于拖动窗口。
		ui.Box().Style(s.Grow(1), s.Height(s.Fill)).DragWindow()

		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4)).Children(func() {
			ui.ButtonBase().
				Label("最小化").
				Tooltip("最小化").
				OnClick(a.minimizeWindow).
				Style(windowCtrlStyle(false)).
				Children(func() {
					ui.Icon(icMinimize).Style(s.Width(15), s.Height(15))
				})

			ui.ButtonBase().
				Label(func() string {
					if a.isMaximized.Get() {
						return "还原窗口"
					}
					return "最大化"
				}).
				Tooltip(func() string {
					if a.isMaximized.Get() {
						return "还原窗口"
					}
					return "最大化"
				}).
				MaximizeButton().
				OnClick(a.toggleMaximize).
				Style(windowCtrlStyle(false)).
				Children(func() {
					ui.Show(func() bool { return a.isMaximized.Get() }, func() {
						ui.Icon(icRestore).Style(s.Width(15), s.Height(15))
					}, func() {
						ui.Icon(icMaximize).Style(s.Width(14), s.Height(14))
					})
				})

			ui.ButtonBase().
				Label("关闭").
				Tooltip("关闭").
				OnClick(a.closeWindow).
				Style(windowCtrlStyle(true)).
				Children(func() {
					ui.Icon(icClose).Style(s.Width(15), s.Height(15))
				})
		})
	})
}

// content 构建主内容滚动区域与页面切换。
func (a *app) content(narrow *ui.Memo[bool], minH *ui.Memo[float32]) {
	ui.ScrollView().Style(
		s.Grow(1), s.MinHeight(0),
		s.Padding(16, 20, 18, 20),
	).Children(func() {
		ui.DynamicOn(a.page.Get, func(page string) {
			switch page {
			case "settings":
				a.settingsPage(narrow, minH)
			default:
				a.dashboardPage(narrow, minH)
			}
		})
	})
}

// toastViewport 注册自定义样式的 Toast 视口（右下角）。
func (a *app) toastViewport() {
	ui.ToastViewportBase(
		func(v ui.Element) {
			v.Style(
				s.Position(s.Absolute), s.Right(24), s.Bottom(24),
				s.Gap(8), s.Align(s.End),
			)
		},
		func(t ui.ToastParts) {
			t.Root.Style(
				s.MinHeight(44), s.MaxWidth(420), s.Padding(10, 20), s.Radius(4),
				s.Background(cInverseSurface), s.TextColor(cInverseOnSurface),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
				elevation3,
				ui.Animate(toastTransition),
				s.Enter(s.Opacity(0), s.Translate(0, 14), s.Scale(0.95)),
				s.Exit(s.Opacity(0), s.Translate(0, 14), s.Scale(0.95)),
			)
			ui.Icon(icInfoFill).Style(s.Width(18), s.Height(18), s.NoShrink(true))
			ui.Text(t.Title).Style(
				s.FontSize(13), s.FontWeight(s.Medium), s.LetterSpacing(0.25),
				s.LineHeight(18.0 / 13.0),
			)
		},
	)
}

// conflictDialog 构建"Antigravity 正在运行"冲突确认弹窗。
func (a *app) conflictDialog() {
	ui.DialogBase(a.showConflict, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(cScrim))
		panel.Style(
			s.Width(440), s.MaxWidth(s.Percent(90)), s.Padding(24), s.Radius(28),
			s.Background(cSurfaceContainerHigh), s.BorderWidth(0),
			elevation3,
			s.Direction(s.Vertical), s.Gap(16),
			ui.Animate(dialogTransition),
			s.Enter(s.Opacity(0), s.Scale(0.9)),
			s.Exit(s.Opacity(0), s.Scale(0.9)),
		).Label("Antigravity 正在运行")

		ui.Row().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(16)).Children(func() {
			ui.Box().Style(
				s.Width(48), s.Height(48), s.Radius(12),
				s.Background(cWarningContainer), s.TextColor(cOnWarningContainer),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			).Children(func() {
				ui.Icon(icWarningFill).Style(s.Width(26), s.Height(26))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text("Antigravity 正在运行").Style(
					s.FontSize(20), s.FontWeight(s.Regular), s.LineHeight(28.0 / 20.0), s.TextColor(cOnSurface),
				)
				ui.Text("修改应用核心文件前需要先关闭正在运行的 Antigravity 实例，以避免文件被操作系统锁定导致补丁写入失败。").Style(
					s.FontSize(13), s.LineHeight(1.5), s.TextColor(cOnSurfaceVariant), s.MarginTop(6),
				)
			})
		})

		ui.Row().Style(
			s.Width(s.Fill), s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.MarginTop(8),
		).Children(func() {
			mdButton("text", "取消", nil, 0, a.cancelConflict, nil, nil, nil)
			mdButton("filled", "关闭程序并继续", nil, 0, a.confirmConflict, nil, nil, nil)
		})
	})
}

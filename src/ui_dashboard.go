package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const displayFont = "Segoe UI Variable Display, Microsoft YaHei UI"

// dashboardPage 构建"汉化"主页。
func (a *app) dashboardPage(narrow *ui.Memo[bool], minH *ui.Memo[float32]) {
	ui.Column().Style(pageStyle(1180, minH)).Children(func() {
		a.dashboardHeader(narrow)
		a.dashboardStatus()
		a.actionBar()
		a.executionLog()
	})
}

// dashboardHeader 构建页面标题与运行状态提示。
func (a *app) dashboardHeader(narrow *ui.Memo[bool]) {
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(2, 2, 0, 2),
		s.Dynamic(func() s.Attr {
			if narrow.Get() {
				return s.Of(s.Direction(s.Vertical), s.Align(s.Start), s.Gap(12))
			}
			return s.Of(s.Direction(s.Horizontal), s.Align(s.End), s.Justify(s.SpaceBetween), s.Gap(18))
		}),
	).Children(func() {
		ui.Column().Style(s.MinWidth(0)).Children(func() {
			ui.Text("本地汉化管理").Style(
				s.FontSize(11), s.FontWeight(s.Medium), s.LetterSpacing(0.8), s.LineHeight(14.0 / 11.0),
				s.TextColor(cPrimary),
			)
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.MarginTop(2)).Children(func() {
				ui.Text("汉化工作台").Style(
					s.Font(displayFont), s.FontSize(22), s.FontWeight(s.Regular),
					s.LineHeight(28.0 / 22.0), s.TextColor(cOnSurface),
				)
				mdBadge(func() string { return a.localizationLabel() }, func() string { return a.localizationStatus() }, true)
			})
			ui.Text(func() string { return a.localizationDesc() }).Style(
				s.MarginTop(3), s.FontSize(12), s.LineHeight(16.0 / 12.0), s.TextColor(cOnSurfaceVariant),
			)
		})

		ui.Show(func() bool { return a.status.Get().IsRunning }, func() {
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8), s.Padding(8, 10), s.Radius(12),
				s.Background(cWarningTint), s.TextColor(cWarning),
				s.FontSize(12), s.LineHeight(1.5),
				s.Dynamic(func() s.Attr {
					if narrow.Get() {
						return s.Of(s.Width(s.Fill), s.MaxWidth(s.Fill))
					}
					return s.Of(s.Width(s.Auto), s.MaxWidth(s.Px(360)))
				}),
			).Children(func() {
				ui.Icon(icWarningFill).Style(s.Width(18), s.Height(18), s.NoShrink(true), s.AlignSelf(s.Start))
				ui.Text("Antigravity 正在运行，安装或还原前会请求关闭客户端。").Style(s.Grow(1))
			})
		})
	})
}

// dashboardStatus 构建三张状态卡与路径卡。
func (a *app) dashboardStatus() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		ui.Box().Style(
			s.Width(s.Fill), s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(12),
		).Children(func() {
			a.statusCard(statusCardInfo{
				icon:  icTranslate,
				label: "汉化状态",
				status: func() string {
					return a.localizationStatus()
				},
				badge: func() string {
					return a.localizationLabel()
				},
				desc: func() string {
					st := a.status.Get()
					if !st.AsarExists {
						return "等待检测核心文件"
					}
					if st.IsLocalized {
						return "简体中文补丁已安装"
					}
					return "当前为官方英文界面"
				},
			})
			a.statusCard(statusCardInfo{
				icon:  icDescriptionF,
				label: "核心文件",
				status: func() string {
					if a.status.Get().AsarExists {
						return "ok"
					}
					return "err"
				},
				badge: func() string {
					if a.status.Get().AsarExists {
						return "已就绪"
					}
					return "未找到"
				},
				desc: func() string {
					st := a.status.Get()
					if !st.AsarExists {
						return "未找到 app.asar，请重新选择"
					}
					if st.BackupExists {
						return "app.asar 已就绪，原版备份可用"
					}
					return "app.asar 已就绪，尚未生成备份"
				},
			})
			a.statusCard(statusCardInfo{
				icon:  icWebAssetFill,
				label: "运行状态",
				status: func() string {
					if a.status.Get().IsRunning {
						return "warn"
					}
					return "ok"
				},
				badge: func() string {
					if a.status.Get().IsRunning {
						return "运行中"
					}
					return "可操作"
				},
				desc: func() string {
					if a.status.Get().IsRunning {
						return "客户端运行中，修改前需关闭"
					}
					return "客户端未运行，可安全修改"
				},
			})
		})
		a.pathCard()
	})
}

type statusCardInfo struct {
	icon   *ui.SVG
	label  string
	status any
	badge  any
	desc   any
}

// statusCard 构建单张状态卡片。
func (a *app) statusCard(info statusCardInfo) {
	ui.Column().Style(
		s.Width(s.Fill), s.MinHeight(86), s.Padding(13, 14), s.Radius(16),
		s.Background(cSurface), s.BorderWidth(1), s.BorderColor(cOutlineVariant),
		s.Direction(s.Vertical), s.Gap(10),
		ui.Animate(cardTransition),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8),
		).Children(func() {
			statusIconBox(info.icon, info.status)
			mdBadge(info.badge, info.status, true)
		})
		ui.Column().Style(s.Gap(3)).Children(func() {
			ui.Text(info.label).Style(
				s.FontSize(12), s.FontWeight(s.Medium), s.LetterSpacing(0.5),
				s.LineHeight(16.0 / 12.0), s.TextColor(cOnSurfaceVariant),
			)
			withTooltip(textEl(info.desc).Style(
				s.FontSize(13), s.FontWeight(s.Medium), s.LetterSpacing(0.1),
				s.LineHeight(1.45), s.TextColor(cOnSurface), s.MaxLines(2),
			), info.desc)
		})
	})
}

// pathCard 构建目标路径卡片。
func (a *app) pathCard() {
	ui.Column().Style(
		s.Width(s.Fill), s.Padding(11, 13), s.Radius(16),
		s.Background(cSurface), s.BorderWidth(1), s.BorderColor(cOutlineVariant),
		s.Direction(s.Vertical),
		ui.Animate(cardTransition),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.End), s.Gap(12),
		).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(380), s.MinWidth(0), s.Gap(6)).Children(func() {
				ui.Row().Style(
					s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center),
					s.Justify(s.SpaceBetween), s.Gap(12), s.Padding(0, 2),
				).Children(func() {
					ui.Text("目标路径").Style(
						s.FontSize(12), s.FontWeight(s.Medium), s.LetterSpacing(0.5),
						s.LineHeight(16.0 / 12.0), s.TextColor(cOnSurfaceVariant),
					)
					ui.Text(func() string {
						if a.status.Get().BackupExists {
							return "原版备份可用"
						}
						return "原版备份未生成"
					}).Style(
						s.FontSize(11), s.FontWeight(s.Medium), s.LetterSpacing(0.5),
						s.LineHeight(14.0 / 11.0),
						s.Dynamic(func() s.Attr {
							if a.status.Get().BackupExists {
								return s.TextColor(cTertiary)
							}
							return s.TextColor(cOutline)
						}),
					)
				})

				ui.Row().Style(
					s.Width(s.Fill), s.MinHeight(44), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
					s.Background(cSurfaceContainerLowest), s.BorderWidth(1), s.BorderColor(cOutlineVariant),
					s.Radius(12), s.Padding(4, 5, 4, 11), s.Overflow(s.Clip),
					s.TextColor(cOnSurfaceVariant),
					s.Hover(s.BorderColor(cOutline)),
					s.When(func() bool { return a.asarPath.Get() == "" }, s.Background(cSurfaceContainerLow)),
				).Children(func() {
					ui.Icon(icDescription).Style(s.Width(18), s.Height(18), s.NoShrink(true))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Justify(s.Center), s.LineHeight(1.3)).Children(func() {
						ui.Text(func() string { return a.pathFileName() }).Style(
							s.FontSize(13), s.FontWeight(s.Medium), s.LetterSpacing(0.1),
							s.TextColor(cOnSurface), s.SingleLine(true),
						)
						ui.Text(func() string { return a.pathDirectory() }).Style(
							s.Font("monospace"), s.FontSize(12), s.TextColor(cOnSurfaceVariant), s.SingleLine(true),
						).Tooltip(func() string { return a.asarPath.Get() })
					})
					iconButton(icContentCopy, 16, 32, "复制完整路径", a.copyPath,
						func() bool { return a.asarPath.Get() == "" }, "复制完整路径")
					iconButton(icFolderOpen, 17, 32, "在文件资源管理器中打开", a.openContainingFolder,
						func() bool { return a.asarPath.Get() == "" }, "在文件资源管理器中打开")
				})
			})

			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Wrap(true), s.Gap(8),
			).Children(func() {
				mdButton("tonal", "浏览", icFolderOpen, 18, a.browsePath,
					func() bool { return a.isLoading.Get() }, nil, "选择 app.asar 文件")
				mdButton("outlined", "清理缓存", icDeleteSweep, 18, a.executeCleanCache,
					func() bool { return a.isLoading.Get() }, nil, "清理运行时临时缓存")
				mdButton("text", "刷新检测", icRefresh, 18, func() { a.refreshStatus(true) },
					func() bool { return a.isLoading.Get() }, nil, "重新检测路径、备份和运行状态")
			})
		})
	})
}

// actionBar 构建提示行与主要操作按钮。
func (a *app) actionBar() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(
			s.MinHeight(18), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(7), s.Padding(0, 2),
		).Children(func() {
			ui.Icon(icInfoFill).Style(s.Width(16), s.Height(16), s.TextColor(cPrimary), s.NoShrink(true))
			ui.Text(func() string { return a.actionHint() }).Style(
				s.FontSize(12), s.LineHeight(16.0 / 12.0), s.TextColor(cOnSurfaceVariant),
			)
		})

		ui.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(12)).Children(func() {
			mdButton("filled", func() string {
				if a.status.Get().IsLocalized {
					return "更新汉化"
				}
				return "安装汉化"
			}, icTranslate, 18, a.handleApply,
				func() bool { return a.isLoading.Get() || !a.status.Get().AsarExists },
				func() bool { return a.isLoading.Get() },
				"安装或更新简体中文汉化补丁",
				s.Height(42),
			)

			mdButton("outlined", "还原英文原版", icBackupRestore, 18, a.handleRestore,
				func() bool {
					st := a.status.Get()
					return a.isLoading.Get() || !(st.BackupExists && st.IsLocalized)
				},
				nil,
				func() string { return a.restoreTitle() },
				s.Height(42),
			)

			mdButton("tertiary", func() string {
				if a.status.Get().IsRunning {
					return "Antigravity 已运行"
				}
				return "启动 Antigravity"
			}, icRocketLaunch, 18, a.handleLaunch,
				func() bool {
					st := a.status.Get()
					return a.isLoading.Get() || st.IsRunning || !st.AsarExists
				},
				nil,
				func() string {
					if a.status.Get().IsRunning {
						return "Antigravity 已在运行"
					}
					return "启动 Antigravity 主程序"
				},
				s.Height(42),
			)
		})
	})
}

// executionLog 构建运行日志面板。
func (a *app) executionLog() {
	ui.Column().Style(
		s.Width(s.Fill), s.Grow(1), s.MinHeight(160),
		s.Background(cTerminalBg), s.BorderWidth(1), s.BorderColor(cOutlineVariant),
		s.Radius(16), s.Overflow(s.Clip),
		s.Direction(s.Vertical),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(34), s.MinHeight(34), s.Padding(0, 12),
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.Background(cTerminalHeader), s.BorderWidth(0, 0, 1, 0), s.BorderColor(cOutlineVariant),
		).Children(func() {
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(cPrimary), s.NoShrink(true))
				ui.Text("运行日志").Style(
					s.Font("monospace"), s.FontSize(13), s.FontWeight(s.Medium), s.LetterSpacing(0.1),
					s.LineHeight(18.0 / 13.0), s.TextColor(cOnSurface),
				)
				mdBadge(func() string { return fmt.Sprintf("%d 条", len(a.logs.Get())) }, "default", false,
					s.FontSize(9.5), s.Padding(1, 7))
			})
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
				iconButton(icContentCopy, 15, 34, "复制全部运行日志", a.copyLogs,
					func() bool { return len(a.logs.Get()) == 0 }, "复制全部运行日志")
				iconButton(icDelete, 15, 34, "清空运行日志", a.clearLogs,
					func() bool { return len(a.logs.Get()) == 0 }, "清空运行日志")
			})
		})

		ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Direction(s.Vertical)).Children(func() {
			ui.Show(func() bool { return len(a.logs.Get()) == 0 }, func() {
				ui.Column().Style(
					s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(10, 12),
				).Children(func() {
					ui.Column().Style(s.MaxWidth(420), s.Align(s.Center), s.Gap(10)).Children(func() {
						ui.Box().Style(
							s.Width(34), s.Height(34), s.Radius(12),
							s.Background(cSurfaceContainer),
							s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
						).Children(func() {
							ui.Icon(icInfoFill).Style(s.Width(20), s.Height(20), s.TextColor(cPrimary))
						})
						ui.Column().Style(s.Align(s.Center), s.Gap(3)).Children(func() {
							ui.Text("操作日志将在这里显示").Style(
								s.FontSize(13), s.FontWeight(s.Medium), s.LetterSpacing(0.1),
								s.LineHeight(18.0 / 13.0), s.TextColor(cOnSurface),
							)
							ui.Text("安装、还原或清理缓存后，可以查看完整执行步骤。").Style(
								s.FontSize(12), s.LineHeight(1.5), s.TextColor(cOnSurfaceVariant),
								s.TextAlign(s.Center),
							)
						})
					})
				})
			}, func() {
				ui.List(a.logs, func(item LogItem) int { return item.ID }, func(item LogItem, _ ui.ListRow) {
					logLine(item)
				}).FollowEnd().FollowAnimation(ui.Smooth).
					Style(s.Grow(1), s.Padding(10, 12)).
					RowStyle(s.Of(s.Padding(1, 0), s.Radius(0)))
			})
		})
	})
}

func logColor(typ string) s.Color {
	switch typ {
	case "divider":
		return cOnSurface
	case "success":
		return cTertiary
	case "info":
		return cPrimary
	case "warn":
		return cWarning
	case "error":
		return cError
	default:
		return cOnSurfaceVariant
	}
}

// logLine 构建单条日志文本行。
func logLine(item LogItem) {
	weight := s.Regular
	if item.Type == "success" || item.Type == "error" {
		weight = s.Semibold
	}
	ui.RichText(func() {
		ui.Text("[" + item.Time + "]").Style(s.Opacity(0.55), s.FontWeight(s.Medium))
		ui.Text(" " + item.Text)
	}).Style(
		s.Font("monospace"), s.FontSize(12), s.LineHeight(1.65),
		s.TextColor(logColor(item.Type)), s.FontWeight(weight),
		s.BreakAll(true),
		ui.Animate(logTransition),
		s.Enter(s.Opacity(0), s.Translate(0, 4)),
	)
}

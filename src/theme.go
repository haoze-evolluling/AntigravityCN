package main

import (
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const appFont = "Segoe UI Variable Text, Microsoft YaHei UI"

// 自适应 M3 色板：浅色 / 深色成对定义，随窗口主题自动切换。
var (
	cPrimary              = s.LightDark(s.Hex("#0b57d0"), s.Hex("#a8c7fa"))
	cOnPrimary            = s.LightDark(s.Hex("#ffffff"), s.Hex("#062e6f"))
	cPrimaryContainer     = s.LightDark(s.Hex("#d3e3fd"), s.Hex("#0842a0"))
	cOnPrimaryContainer   = s.LightDark(s.Hex("#041e49"), s.Hex("#d3e3fd"))
	cSecondary            = s.LightDark(s.Hex("#00639b"), s.Hex("#7fcfff"))
	cSecondaryContainer   = s.LightDark(s.Hex("#c8e6ff"), s.Hex("#004c72"))
	cOnSecondaryContainer = s.LightDark(s.Hex("#001e31"), s.Hex("#c8e6ff"))
	cTertiary             = s.LightDark(s.Hex("#006c4f"), s.Hex("#6dd5b0"))
	cTertiaryContainer    = s.LightDark(s.Hex("#89f2cc"), s.Hex("#00513b"))
	cOnTertiaryContainer  = s.LightDark(s.Hex("#002116"), s.Hex("#89f2cc"))
	cError                = s.LightDark(s.Hex("#ba1a1a"), s.Hex("#f2b8b5"))
	cOnError              = s.LightDark(s.Hex("#ffffff"), s.Hex("#601410"))
	cErrorContainer       = s.LightDark(s.Hex("#ffdad6"), s.Hex("#8c1d18"))
	cOnErrorContainer     = s.LightDark(s.Hex("#410002"), s.Hex("#f9dedc"))
	cWarning              = s.LightDark(s.Hex("#855300"), s.Hex("#ffb951"))
	cWarningContainer     = s.LightDark(s.Hex("#ffddb3"), s.Hex("#634000"))
	cOnWarningContainer   = s.LightDark(s.Hex("#2b1700"), s.Hex("#ffddb3"))
	cWarningTint          = s.LightDark(s.RGBA(133, 83, 0, 0.10), s.RGBA(255, 185, 81, 0.10))

	cSurface                = s.LightDark(s.Hex("#f8f9ff"), s.Hex("#0f131a"))
	cSurfaceContainerLowest = s.LightDark(s.Hex("#ffffff"), s.Hex("#0a0d13"))
	cSurfaceContainerLow    = s.LightDark(s.Hex("#f2f3fb"), s.Hex("#171b23"))
	cSurfaceContainer       = s.LightDark(s.Hex("#eceef6"), s.Hex("#1b2029"))
	cSurfaceContainerHigh   = s.LightDark(s.Hex("#e6e8f0"), s.Hex("#262a34"))
	cSurfaceContainerHighest = s.LightDark(s.Hex("#e0e2eb"), s.Hex("#313540"))
	cOnSurface              = s.LightDark(s.Hex("#191c21"), s.Hex("#e2e2ea"))
	cOnSurfaceVariant       = s.LightDark(s.Hex("#44474f"), s.Hex("#c4c6d0"))
	cOutline                = s.LightDark(s.Hex("#74777f"), s.Hex("#8e9099"))
	cOutlineVariant         = s.LightDark(s.Hex("#c4c6d0"), s.RGBA(142, 144, 153, 0.24))
	cInverseSurface         = s.LightDark(s.Hex("#2e3036"), s.Hex("#e2e2ea"))
	cInverseOnSurface       = s.LightDark(s.Hex("#f0f0f7"), s.Hex("#2f3036"))
	cScrim                  = s.LightDark(s.RGBA(0, 0, 0, 0.40), s.RGBA(0, 0, 0, 0.50))
	cShadowKey              = s.LightDark(s.RGBA(0, 0, 0, 0.30), s.RGBA(0, 0, 0, 0.60))
	cShadowAmbient          = s.LightDark(s.RGBA(0, 0, 0, 0.15), s.RGBA(0, 0, 0, 0.40))
	cTerminalBg             = s.LightDark(s.Hex("#ffffff"), s.Hex("#090c12"))
	cTerminalHeader         = s.LightDark(s.Hex("#f2f3fb"), s.Hex("#131720"))

	// 状态层与禁用态。
	cOnSurfaceTint         = s.LightDark(s.RGBA(25, 28, 33, 0.08), s.RGBA(226, 226, 234, 0.08))
	cOnSurfaceTintPressed  = s.LightDark(s.RGBA(25, 28, 33, 0.12), s.RGBA(226, 226, 234, 0.12))
	cPrimaryTint           = s.LightDark(s.RGBA(11, 87, 208, 0.08), s.RGBA(168, 199, 250, 0.08))
	cPrimaryTintPressed    = s.LightDark(s.RGBA(11, 87, 208, 0.12), s.RGBA(168, 199, 250, 0.12))
	cDisabledContainer     = s.LightDark(s.RGBA(25, 28, 33, 0.12), s.RGBA(226, 226, 234, 0.12))
	cDisabledContent       = s.LightDark(s.RGBA(25, 28, 33, 0.38), s.RGBA(226, 226, 234, 0.38))

	// 按钮悬停/按压色。
	cFilledHover   = cPrimary.Mix(cOnPrimary, 0.08)
	cFilledPressed = cPrimary.Mix(cOnPrimary, 0.12)
	cTonalHover    = cSecondaryContainer.Mix(cOnSecondaryContainer, 0.08)
	cTonalPressed  = cSecondaryContainer.Mix(cOnSecondaryContainer, 0.12)
	cTertHover     = cTertiaryContainer.Mix(cOnTertiaryContainer, 0.08)
	cTertPressed   = cTertiaryContainer.Mix(cOnTertiaryContainer, 0.12)
)

var (
	elevation1 = s.Shadow(
		s.BoxShadow{Y: 1, Blur: 2, Color: cShadowKey},
		s.BoxShadow{Y: 1, Blur: 3, Spread: 1, Color: cShadowAmbient},
	)
	elevation3 = s.Shadow(
		s.BoxShadow{Y: 1, Blur: 3, Color: cShadowKey},
		s.BoxShadow{Y: 4, Blur: 8, Spread: 3, Color: cShadowAmbient},
	)
)

var (
	buttonTransition  = &ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}}
	cardTransition    = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}
	sidebarTransition = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Width: true}
	pageTransition    = &ui.Transition{Animation: ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true, Pose: true}
	logTransition     = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true, Pose: true}
	dialogTransition  = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true, Pose: true}
	toastTransition   = &ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true, Pose: true}
)

// appLightTheme 返回 Material Design 3 浅色主题。
func appLightTheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = s.Hex("#f8f9ff")
	t.Surface = s.Hex("#eceef6")
	t.SurfaceHover = s.Hex("#e6e8f0")
	t.SurfacePressed = s.Hex("#e0e2eb")
	t.Border = s.Hex("#c4c6d0")
	t.BorderStrong = s.Hex("#74777f")
	t.Text = s.Hex("#191c21")
	t.TextMuted = s.Hex("#44474f")
	t.Accent = s.Hex("#0b57d0")
	t.AccentHover = s.Hex("#0b57d0").Mix(s.Hex("#ffffff"), 0.08)
	t.AccentPressed = s.Hex("#0b57d0").Mix(s.Hex("#ffffff"), 0.12)
	t.AccentText = s.Hex("#ffffff")
	t.Danger = s.Hex("#ba1a1a")
	t.Warning = s.Hex("#855300")
	t.Success = s.Hex("#006c4f")
	t.Selection = s.RGBA(11, 87, 208, 0.24)
	t.Focus = s.Hex("#00639b")
	t.FocusRingWidth = 3
	t.FocusRingOffset = 2
	t.Scrollbar = s.RGBA(116, 119, 127, 0.55)
	t.ScrollbarWidth = 6
	t.Inverse = s.Hex("#2e3036")
	t.InverseText = s.Hex("#f0f0f7")
	t.Radius = 12
	t.FontSize = 13
	t.Font = appFont
	t.Spacing = 4
	t.DisableAutoDimming = true
	t.TooltipDelay = 450 * time.Millisecond
	return t
}

// appDarkTheme 返回 Material Design 3 深色主题。
func appDarkTheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = s.Hex("#0f131a")
	t.Surface = s.Hex("#1b2029")
	t.SurfaceHover = s.Hex("#262a34")
	t.SurfacePressed = s.Hex("#313540")
	t.Border = s.RGBA(142, 144, 153, 0.24)
	t.BorderStrong = s.Hex("#8e9099")
	t.Text = s.Hex("#e2e2ea")
	t.TextMuted = s.Hex("#c4c6d0")
	t.Accent = s.Hex("#a8c7fa")
	t.AccentHover = s.Hex("#a8c7fa").Mix(s.Hex("#062e6f"), 0.08)
	t.AccentPressed = s.Hex("#a8c7fa").Mix(s.Hex("#062e6f"), 0.12)
	t.AccentText = s.Hex("#062e6f")
	t.Danger = s.Hex("#f2b8b5")
	t.Warning = s.Hex("#ffb951")
	t.Success = s.Hex("#6dd5b0")
	t.Selection = s.RGBA(168, 199, 250, 0.30)
	t.Focus = s.Hex("#7fcfff")
	t.FocusRingWidth = 3
	t.FocusRingOffset = 2
	t.Scrollbar = s.RGBA(142, 144, 153, 0.50)
	t.ScrollbarWidth = 6
	t.Inverse = s.Hex("#e2e2ea")
	t.InverseText = s.Hex("#2f3036")
	t.Radius = 12
	t.FontSize = 13
	t.Font = appFont
	t.Spacing = 4
	t.DisableAutoDimming = true
	t.TooltipDelay = 450 * time.Millisecond
	return t
}

// applyUITheme 按主题模式更新原生界面主题；system 模式同时提供浅色与深色主题。
func (a *app) applyUITheme(c *ui.Context, mode string) {
	switch mode {
	case "light":
		c.SetTheme(appLightTheme())
	case "dark":
		c.SetTheme(appDarkTheme())
	default:
		c.SetThemes(appLightTheme(), appDarkTheme())
	}
}

// nativeThemeSource 将界面主题模式映射为系统原生外观来源。
func nativeThemeSource(mode string) mygo.ThemeSource {
	switch mode {
	case "light":
		return mygo.ThemeLight
	case "dark":
		return mygo.ThemeDark
	default:
		return mygo.ThemeSystem
	}
}

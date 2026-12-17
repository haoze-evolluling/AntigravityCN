package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// strFn 将字符串、函数或信号统一为 func() string。
func strFn(v any) func() string {
	switch x := v.(type) {
	case string:
		return func() string { return x }
	case func() string:
		return x
	case *ui.Signal[string]:
		return x.Get
	case *ui.Memo[string]:
		return x.Get
	}
	return func() string { return "" }
}

// boolFn 将布尔值、函数或信号统一为 func() bool；nil 返回 nil。
func boolFn(v any) func() bool {
	switch x := v.(type) {
	case bool:
		return func() bool { return x }
	case func() bool:
		return x
	case *ui.Signal[bool]:
		return x.Get
	case *ui.Memo[bool]:
		return x.Get
	}
	return nil
}

// textEl 创建可绑定字符串、函数或信号的文本元素。
func textEl(v any) ui.Element {
	switch x := v.(type) {
	case string:
		return ui.Text(x)
	case func() string:
		return ui.Text(x)
	case *ui.Signal[string]:
		return ui.Text(x)
	case *ui.Memo[string]:
		return ui.Text(x)
	}
	return ui.Text("")
}

// withTooltip 为元素附加可选提示。
func withTooltip(el ui.Element, tip any) ui.Element {
	switch x := tip.(type) {
	case string:
		if x != "" {
			return el.Tooltip(x)
		}
	case func() string:
		if x != nil {
			return el.Tooltip(x)
		}
	}
	return el
}

// badgeColors 返回状态徽章（背景色、前景色）。
func badgeColors(status string) (bg, fg s.Color) {
	switch status {
	case "ok":
		return cTertiaryContainer, cOnTertiaryContainer
	case "warn":
		return cWarningContainer, cOnWarningContainer
	case "err":
		return cErrorContainer, cOnErrorContainer
	default:
		return cSecondaryContainer, cOnSecondaryContainer
	}
}

// statusBoxColors 返回状态图标盒（背景色、前景色）。
func statusBoxColors(status string) (bg, fg s.Color) {
	switch status {
	case "ok":
		return cTertiaryContainer, cOnTertiaryContainer
	case "warn":
		return cWarningContainer, cOnWarningContainer
	case "err":
		return cErrorContainer, cOnErrorContainer
	default:
		return cPrimaryContainer, cOnPrimaryContainer
	}
}

// mdBadge 创建 M3 状态徽章。
func mdBadge(label any, status any, showDot bool, extra ...s.Attr) ui.Element {
	statusFn := strFn(status)
	attrs := []s.Attr{
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6),
		s.Padding(3, 10), s.Radius(999),
		s.FontSize(11), s.FontWeight(s.Medium), s.LetterSpacing(0.5), s.LineHeight(1.3),
		s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			bg, fg := badgeColors(statusFn())
			return s.Of(s.Background(bg), s.TextColor(fg))
		}),
	}
	attrs = append(attrs, extra...)
	return ui.Row().Style(attrs...).Children(func() {
		if showDot {
			ui.Box().Style(
				s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					_, fg := badgeColors(statusFn())
					return s.Background(fg)
				}),
			)
		}
		textEl(label)
	})
}

// statusIconBox 创建状态卡片的图标盒。
func statusIconBox(icon *ui.SVG, status any) ui.Element {
	statusFn := strFn(status)
	return ui.Box().Style(
		s.Width(32), s.Height(32), s.Radius(12),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			bg, fg := statusBoxColors(statusFn())
			return s.Of(s.Background(bg), s.TextColor(fg))
		}),
	).Children(func() {
		ui.Icon(icon).Style(s.Width(20), s.Height(20))
	})
}

// mdCard 创建 M3 卡片容器。
func mdCard(variant string, children func()) ui.Element {
	base := s.Of(
		s.Width(s.Fill), s.Padding(16, 18), s.Radius(16),
		s.Direction(s.Vertical),
		ui.Animate(cardTransition),
	)
	var st s.Attr
	switch variant {
	case "elevated":
		st = s.Of(base, s.Background(cSurfaceContainerLow), elevation1)
	case "filled":
		st = s.Of(base, s.Background(cSurfaceContainerHighest))
	default:
		st = s.Of(base, s.Background(cSurface), s.BorderWidth(1), s.BorderColor(cOutlineVariant))
	}
	return ui.Column().Style(st).Children(children)
}

// mdButton 创建 M3 按钮，支持 filled / tonal / outlined / text / tertiary。
func mdButton(variant string, label any, icon *ui.SVG, iconSize float32, onClick func(), disabled, loading, tooltip any, extra ...s.Attr) ui.Element {
	disabledFn := boolFn(disabled)
	loadingFn := boolFn(loading)

	var bg, fg, hoverBg, pressedBg, loadingColor s.Color
	var variantAttrs []s.Attr
	switch variant {
	case "tonal":
		bg, fg, hoverBg, pressedBg, loadingColor = cSecondaryContainer, cOnSecondaryContainer, cTonalHover, cTonalPressed, cOnSecondaryContainer
		variantAttrs = []s.Attr{
			s.Hover(s.Background(hoverBg), elevation1),
			s.Pressed(s.Background(pressedBg)),
			s.Disabled(s.Background(cDisabledContainer), s.TextColor(cDisabledContent)),
		}
	case "tertiary":
		bg, fg, hoverBg, pressedBg, loadingColor = cTertiaryContainer, cOnTertiaryContainer, cTertHover, cTertPressed, cOnTertiaryContainer
		variantAttrs = []s.Attr{
			s.Hover(s.Background(hoverBg), elevation1),
			s.Pressed(s.Background(pressedBg)),
			s.Disabled(s.Background(cDisabledContainer), s.TextColor(cDisabledContent)),
		}
	case "outlined":
		bg, fg, hoverBg, pressedBg, loadingColor = s.Transparent, cPrimary, cPrimaryTint, cPrimaryTintPressed, cPrimary
		variantAttrs = []s.Attr{
			s.BorderWidth(1), s.BorderColor(cOutline),
			s.Hover(s.Background(hoverBg)),
			s.Pressed(s.Background(pressedBg)),
			s.Disabled(s.Background(s.Transparent), s.BorderColor(cDisabledContainer), s.TextColor(cDisabledContent)),
		}
	case "text":
		bg, fg, hoverBg, pressedBg, loadingColor = s.Transparent, cPrimary, cPrimaryTint, cPrimaryTintPressed, cPrimary
		variantAttrs = []s.Attr{
			s.Hover(s.Background(hoverBg)),
			s.Pressed(s.Background(pressedBg)),
			s.Disabled(s.Background(s.Transparent), s.TextColor(cDisabledContent)),
		}
	default:
		bg, fg, hoverBg, pressedBg, loadingColor = cPrimary, cOnPrimary, cFilledHover, cFilledPressed, cOnPrimary
		variantAttrs = []s.Attr{
			s.Hover(s.Background(hoverBg), elevation1),
			s.Pressed(s.Background(pressedBg)),
			s.Disabled(s.Background(cDisabledContainer), s.TextColor(cDisabledContent)),
		}
	}

	padX := float32(20)
	if variant == "text" {
		padX = 12
	}

	attrs := []s.Attr{
		s.Height(40), s.Padding(0, padX), s.Radius(999),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(8),
		s.Background(bg), s.TextColor(fg),
		s.FontSize(14), s.FontWeight(s.Medium), s.LetterSpacing(0.1), s.LineHeight(20.0 / 14.0),
		s.NoShrink(true), s.Cursor(s.CursorPointer),
		ui.Animate(buttonTransition),
	}
	attrs = append(attrs, variantAttrs...)
	attrs = append(attrs, extra...)

	el := ui.ButtonBase().Style(attrs...).OnClick(func() {
		if loadingFn != nil && loadingFn() {
			return
		}
		if disabledFn != nil && disabledFn() {
			return
		}
		if onClick != nil {
			onClick()
		}
	}).Children(func() {
		if loadingFn != nil {
			ui.Show(func() bool { return loadingFn() }, func() {
				ui.Spinner().Style(s.Width(16), s.Height(16), s.TextColor(loadingColor))
			}, func() {
				if icon != nil {
					ui.Icon(icon).Style(s.Width(iconSize), s.Height(iconSize))
				}
			})
		} else if icon != nil {
			ui.Icon(icon).Style(s.Width(iconSize), s.Height(iconSize))
		}
		textEl(label).Style(s.NoWrap(true))
	})

	if disabledFn != nil || loadingFn != nil {
		el.Disabled(func() bool {
			if disabledFn != nil && disabledFn() {
				return true
			}
			return loadingFn != nil && loadingFn()
		})
	}
	el = withTooltip(el, tooltip)
	return el
}

// iconButton 创建圆形图标按钮。
func iconButton(icon *ui.SVG, iconSize, size float32, label string, onClick func(), disabled any, tooltip string) ui.Element {
	disabledFn := boolFn(disabled)
	el := ui.ButtonBase().Label(label).Style(
		s.Width(size), s.Height(size), s.Radius(999),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.TextColor(cOnSurfaceVariant),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.Hover(s.Background(cOnSurfaceTint), s.TextColor(cOnSurface)),
		s.Pressed(s.Background(cOnSurfaceTintPressed)),
		s.Disabled(s.Background(s.Transparent), s.TextColor(cDisabledContent)),
		ui.Animate(buttonTransition),
	).OnClick(func() {
		if disabledFn != nil && disabledFn() {
			return
		}
		if onClick != nil {
			onClick()
		}
	}).Children(func() {
		ui.Icon(icon).Style(s.Width(iconSize), s.Height(iconSize))
	})
	if disabledFn != nil {
		el.Disabled(disabledFn)
	}
	if tooltip != "" {
		el.Tooltip(tooltip)
	}
	return el
}

// windowCtrlStyle 返回标题栏窗口控制按钮的样式。
func windowCtrlStyle(close bool) s.Attr {
	hoverBg, hoverFg := cSurfaceContainerHighest, cOnSurface
	if close {
		hoverBg, hoverFg = cError, cOnError
	}
	return s.Of(
		s.Width(34), s.Height(30), s.Radius(4),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.TextColor(cOnSurfaceVariant),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.Hover(s.Background(hoverBg), s.TextColor(hoverFg)),
		s.Pressed(s.Background(hoverBg)),
		ui.Animate(buttonTransition),
	)
}

// pageStyle 返回页面容器的公共样式。
func pageStyle(maxWidth float32, minH *ui.Memo[float32]) s.Attr {
	return s.Of(
		s.Width(s.Fill), s.MaxWidth(maxWidth), s.AlignSelf(s.Center),
		s.MinHeight(func() s.Length { return s.Px(minH.Get()) }),
		s.Direction(s.Vertical), s.Gap(14),
		ui.Animate(pageTransition),
		s.Enter(s.Opacity(0), s.Translate(0, 8)),
	)
}

package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// SafeDefaultTheme 保存启动时未被污染的 Fyne 默认主题引用，避免递归栈溢出崩溃。
var SafeDefaultTheme fyne.Theme = theme.DefaultTheme()

type ModernTheme struct{}

func (m ModernTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return color.RGBA{R: 15, G: 15, B: 18, A: 255} // #0f0f12 极深极高档底色
	case theme.ColorNameInputBackground:
		return color.RGBA{R: 28, G: 28, B: 34, A: 255} // #1c1c22 输入框背景色
	case theme.ColorNameButton:
		return color.RGBA{R: 35, G: 35, B: 43, A: 255} // #23232b 按钮色
	case theme.ColorNamePrimary:
		return color.RGBA{R: 37, G: 99, B: 235, A: 255} // #2563eb 科技蓝
	case theme.ColorNameFocus:
		return color.RGBA{R: 59, G: 130, B: 246, A: 255} // #3b82f6 聚焦蓝
	case theme.ColorNameSelection:
		return color.RGBA{R: 37, G: 99, B: 235, A: 80} // 选区半透明蓝
	case theme.ColorNameHover:
		return color.RGBA{R: 255, G: 255, B: 255, A: 10} // 极弱白 Hover
	case theme.ColorNameScrollBar:
		return color.RGBA{R: 82, G: 82, B: 91, A: 150} // 滚动条低阻灰
	case theme.ColorNameSeparator:
		return color.RGBA{R: 28, G: 28, B: 34, A: 255} // 分割线色
	case theme.ColorNameMenuBackground:
		return color.RGBA{R: 20, G: 20, B: 25, A: 255} // 托盘/菜单背景
	case theme.ColorNameHeaderBackground:
		return color.RGBA{R: 28, G: 28, B: 34, A: 255}
	case theme.ColorNameForeground:
		return color.RGBA{R: 228, G: 228, B: 231, A: 255} // 柔和字白
	case theme.ColorNamePlaceHolder:
		return color.RGBA{R: 113, G: 113, B: 122, A: 255} // 灰色提示字
	}
	if SafeDefaultTheme != nil {
		return SafeDefaultTheme.Color(name, variant)
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (m ModernTheme) Font(style fyne.TextStyle) fyne.Resource {
	if SafeDefaultTheme != nil {
		return SafeDefaultTheme.Font(style)
	}
	return theme.DefaultTheme().Font(style)
}

func (m ModernTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	if SafeDefaultTheme != nil {
		return SafeDefaultTheme.Icon(name)
	}
	return theme.DefaultTheme().Icon(name)
}

func (m ModernTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 8 // 紧凑布局
	case theme.SizeNameInputRadius:
		return 6 // 现代感的 6px 圆角
	case theme.SizeNameInputBorder:
		return 1.5
	case theme.SizeNameScrollBar:
		return 6
	case theme.SizeNameText:
		return 13 // 13px 专业紧凑字号
	}
	if SafeDefaultTheme != nil {
		return SafeDefaultTheme.Size(name)
	}
	return theme.DefaultTheme().Size(name)
}

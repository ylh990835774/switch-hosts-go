package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// Tray 封装系统托盘行为（设计 §3.2 F6）。
type Tray struct {
	app fyne.App
	win fyne.Window
}

// NewTray 设置托盘图标与菜单：左键单击打开窗口，右键菜单含"应用到 hosts"和"退出"。
func NewTray(app fyne.App, win fyne.Window, onApply func()) *Tray {
	t := &Tray{app: app, win: win}
	if desk, ok := app.(desktop.App); ok {
		menu := fyne.NewMenu("switch-host-go",
			fyne.NewMenuItem("显示窗口", func() { win.Show(); win.RequestFocus() }),
			fyne.NewMenuItem("应用到 hosts", onApply),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("退出", func() { app.Quit() }),
		)
		desk.SetSystemTrayMenu(menu)
	}
	return t
}

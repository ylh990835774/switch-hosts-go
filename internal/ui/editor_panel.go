package ui

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"switch-host-go/internal/hosts"
	"switch-host-go/internal/model"
)

type EditorPanel struct {
	wrapper   *fyne.Container
	onChange  func()
	gi, ri    int
	window    fyne.Window
	fireTimer *time.Timer
}

func NewEditorPanel(win fyne.Window, onChange func()) *EditorPanel {
	ep := &EditorPanel{window: win, onChange: onChange}
	label := widget.NewLabel("选择左侧分组或记录进行编辑")
	ep.wrapper = container.NewMax(label)
	return ep
}

func (ep *EditorPanel) View() fyne.CanvasObject { return ep.wrapper }

func (ep *EditorPanel) Clear() {
	ep.wrapper.Objects = []fyne.CanvasObject{widget.NewLabel("选择左侧目录或分组进行编辑")}
	ep.wrapper.Refresh()
}

func (ep *EditorPanel) ShowGroup(d *model.Data, gi int) {
	ep.gi, ep.ri = gi, -1
	if gi < 0 || gi >= len(d.Groups) {
		ep.Clear()
		return
	}
	g := &d.Groups[gi]

	var sections []fyne.CanvasObject
	headerTitle := widget.NewLabel(fmt.Sprintf("%s (%d 个分组)", g.Name, len(g.Records)))
	headerTitle.TextStyle = fyne.TextStyle{Bold: true}
	header := container.NewHBox(widget.NewIcon(theme.FolderIcon()), headerTitle)
	sections = append(sections, header)

	for ri := range g.Records {
		r := &g.Records[ri]
		recEnabled := widget.NewCheck("启用此分组", func(b bool) {
			r.Enabled = b
			for i := range r.Entries {
				r.Entries[i].Enabled = b
			}
			ep.fireChange()
			ep.ShowGroup(d, gi)
		})
		recEnabled.Checked = r.Enabled

		var entryRows []fyne.CanvasObject
		for ei := range r.Entries {
			e := &r.Entries[ei]
			check := widget.NewCheck("", func(b bool) {
				e.Enabled = b
				if b && !r.Enabled {
					r.Enabled = true
					recEnabled.Checked = true
				}
				ep.fireChange()
			})
			check.Checked = e.Enabled
			ip := widget.NewLabel(e.IP)
			host := widget.NewLabel(e.Host)
			entryRows = append(entryRows, container.NewHBox(
				container.NewGridWrap(fyne.NewSize(24, 20), check),
				ip,
				widget.NewLabel("  "),
				host,
			))
		}

		var recordContent fyne.CanvasObject
		if len(entryRows) == 0 {
			recordContent = container.NewVBox(recEnabled, widget.NewLabel("    （空分组）"))
		} else {
			recordContent = container.NewVBox(recEnabled, container.NewVBox(entryRows...))
		}

		card := widget.NewCard(r.Name, "", recordContent)
		sections = append(sections, card)
	}

	ep.wrapper.Objects = []fyne.CanvasObject{container.NewVScroll(container.NewVBox(sections...))}
	ep.wrapper.Refresh()
}

func (ep *EditorPanel) ShowRecord(d *model.Data, gi, ri int) {
	ep.gi, ep.ri = gi, ri
	if gi < 0 || gi >= len(d.Groups) || ri < 0 || ri >= len(d.Groups[gi].Records) {
		ep.wrapper.Objects = []fyne.CanvasObject{widget.NewLabel("无记录")}
		ep.wrapper.Refresh()
		return
	}
	rec := &d.Groups[gi].Records[ri]

	// 构造卡片式对齐表头
	headerCheckSpacer := container.NewGridWrap(fyne.NewSize(30, 16), widget.NewLabel("启用"))
	headerDelSpacer := container.NewGridWrap(fyne.NewSize(36, 16), widget.NewLabel("操作"))
	ipHeader := widget.NewLabel("IP 地址")
	ipHeader.TextStyle = fyne.TextStyle{Bold: true}
	hostHeader := widget.NewLabel("域名/主机名")
	hostHeader.TextStyle = fyne.TextStyle{Bold: true}
	commentHeader := widget.NewLabel("备注/描述")
	commentHeader.TextStyle = fyne.TextStyle{Bold: true}

	headerFields := container.NewGridWithColumns(3, ipHeader, hostHeader, commentHeader)
	headerRow := container.NewBorder(nil, nil, headerCheckSpacer, headerDelSpacer, headerFields)

	var rows []fyne.CanvasObject
	rows = append(rows, headerRow, widget.NewSeparator())

	for i := range rec.Entries {
		e := &rec.Entries[i]
		check := widget.NewCheck("", func(b bool) { e.Enabled = b; ep.fireChange() })
		check.Checked = e.Enabled

		ip := widget.NewEntry()
		ip.SetText(e.IP)
		ip.SetPlaceHolder("例如 127.0.0.1")
		ip.OnChanged = func(s string) { e.IP = s; ep.fireChangeDebounced() }

		host := widget.NewEntry()
		host.SetText(e.Host)
		host.SetPlaceHolder("例如 localhost")
		host.OnChanged = func(s string) { e.Host = s; ep.fireChangeDebounced() }

		comment := widget.NewEntry()
		comment.SetText(e.Comment)
		comment.SetPlaceHolder("添加描述注释")
		comment.OnChanged = func(s string) { e.Comment = s; ep.fireChangeDebounced() }

		del := widget.NewButtonWithIcon("", theme.DeleteIcon(), nil)
		del.Importance = widget.DangerImportance
		del.OnTapped = func() {
			rec.Entries = append(rec.Entries[:i], rec.Entries[i+1:]...)
			ep.ShowRecord(d, ep.gi, ep.ri)
			ep.fireChange()
		}

		leftSpacer := container.NewGridWrap(fyne.NewSize(30, 28), check)
		rightSpacer := container.NewGridWrap(fyne.NewSize(36, 28), del)
		rowFields := container.NewGridWithColumns(3, ip, host, comment)
		rows = append(rows, container.NewBorder(nil, nil, leftSpacer, rightSpacer, rowFields))
	}

	addBtn := widget.NewButtonWithIcon("添加记录", theme.ContentAddIcon(), func() {
		for _, e := range rec.Entries {
			if e.IP == "" || e.Host == "" {
				return
			}
		}
		rec.Entries = append(rec.Entries, model.NewEntry("", "", ""))
		ep.ShowRecord(d, ep.gi, ep.ri)
		ep.fireChange()
	})
	pasteBtn := widget.NewButtonWithIcon("粘贴导入", theme.ContentPasteIcon(), func() {
		entry := widget.NewMultiLineEntry()
		entry.SetPlaceHolder("在此粘贴 hosts 格式内容，例如:\n127.0.0.1 www.google.com\n1.2.3.4 foo.bar # 注释")
		scroll := container.NewVScroll(entry)
		scroll.SetMinSize(fyne.NewSize(450, 250))

		dialog.ShowCustomConfirm("粘贴导入", "导入", "取消", scroll, func(ok bool) {
			if !ok || entry.Text == "" {
				return
			}
			parsedLines, err := hosts.ValidateRecordLines(entry.Text)
			if err != nil {
				dialog.ShowError(fmt.Errorf("解析失败: %w", err), ep.window)
				return
			}
			for _, ln := range parsedLines {
				if ln.IP == "" {
					continue
				}
				for _, hostName := range ln.Hosts {
					rec.Entries = append(rec.Entries, model.NewEntry(ln.IP, hostName, ln.Comment))
				}
			}
			ep.ShowRecord(d, ep.gi, ep.ri)
			ep.fireChange()
		}, ep.window)
	})
	cleanBtn := widget.NewButtonWithIcon("清理空行", theme.DeleteIcon(), func() {
		var cleaned []model.Entry
		for _, e := range rec.Entries {
			if e.IP != "" && e.Host != "" {
				cleaned = append(cleaned, e)
			}
		}
		if len(cleaned) < len(rec.Entries) {
			rec.Entries = cleaned
			ep.ShowRecord(d, ep.gi, ep.ri)
			ep.fireChange()
		}
	})
	cleanBtn.Importance = widget.WarningImportance

	ep.wrapper.Objects = []fyne.CanvasObject{container.NewBorder(
		widget.NewLabel("分组: "+rec.Name),
		container.NewHBox(addBtn, pasteBtn, cleanBtn),
		nil, nil,
		container.NewVScroll(container.NewVBox(rows...)),
	)}
	ep.wrapper.Refresh()
}

func (ep *EditorPanel) fireChange() {
	if ep.onChange != nil {
		ep.onChange()
	}
}

func (ep *EditorPanel) fireChangeDebounced() {
	if ep.fireTimer != nil {
		ep.fireTimer.Stop()
	}
	ep.fireTimer = time.AfterFunc(500*time.Millisecond, func() {
		ep.fireChange()
	})
}

func (ep *EditorPanel) ForceFire() {
	if ep.fireTimer != nil {
		ep.fireTimer.Stop()
		ep.fireChange()
	}
}

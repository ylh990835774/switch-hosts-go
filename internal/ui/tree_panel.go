package ui

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"switch-host-go/internal/model"
)

type TreeActions struct {
	OnRenameGroup  func(gIdx int)
	OnDeleteGroup  func(gIdx int)
	OnRenameRecord func(gIdx, rIdx int)
	OnDeleteRecord func(gIdx, rIdx int)
}

type TreePanel struct {
	data        *model.Data
	onSelectGroup  func(gIdx int)
	onSelectRecord func(gIdx, rIdx int)
	actions     TreeActions
	list        *widget.List
	filter      string
	collapsed   map[int]bool
}

func NewTreePanel(data *model.Data, onSelectGroup func(gIdx int), onSelectRecord func(g, r int), actions TreeActions) *TreePanel {
	tp := &TreePanel{
		data:           data,
		onSelectGroup:  onSelectGroup,
		onSelectRecord: onSelectRecord,
		actions:        actions,
		collapsed:      make(map[int]bool),
	}
	tp.buildList()
	return tp
}

func (tp *TreePanel) buildList() {
	tp.list = widget.NewList(
		func() int {
			return tp.countRows()
		},
		func() fyne.CanvasObject {
			indent := canvas.NewRectangle(color.Transparent)
			indent.SetMinSize(fyne.NewSize(0, 16))
			icon := widget.NewIcon(theme.FolderIcon())
			label := widget.NewLabel("")
			label.Wrapping = fyne.TextTruncate
			menuBtn := widget.NewButton("⋮", nil)
			menuBtn.Importance = widget.LowImportance

			leftPart := container.NewHBox(indent, icon)
			rowContent := container.NewBorder(nil, nil, leftPart, menuBtn, label)
			return rowContent
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			row, ok := obj.(*fyne.Container)
			if !ok {
				return
			}
			var leftPart *fyne.Container
			var menuBtn *widget.Button
			var label *widget.Label

			for _, o := range row.Objects {
				if btn, ok := o.(*widget.Button); ok {
					menuBtn = btn
				} else if lbl, ok := o.(*widget.Label); ok {
					label = lbl
				} else if cnt, ok := o.(*fyne.Container); ok {
					leftPart = cnt
				}
			}

			if leftPart == nil || menuBtn == nil || label == nil {
				return
			}

			var indent *canvas.Rectangle
			var icon *widget.Icon
			for _, o := range leftPart.Objects {
				if rect, ok := o.(*canvas.Rectangle); ok {
					indent = rect
				} else if ic, ok := o.(*widget.Icon); ok {
					icon = ic
				}
			}

			if indent == nil || icon == nil {
				return
			}
			gi, ri, isRecord := tp.getRowInfo(id)
			if gi < 0 {
				label.SetText("")
				return
			}
			if !isRecord {
				indent.SetMinSize(fyne.NewSize(0, 16))
				if gi < len(tp.data.Groups) {
					g := tp.data.Groups[gi]
					label.SetText(g.Name)
					label.TextStyle = fyne.TextStyle{Bold: true}
					if tp.collapsed[gi] {
						icon.SetResource(theme.FolderIcon())
					} else {
						icon.SetResource(theme.FolderOpenIcon())
					}
				}
				menuBtn.OnTapped = func() {
					tp.showGroupMenu(menuBtn, gi)
				}
			} else {
				indent.SetMinSize(fyne.NewSize(16, 16))
				if gi < len(tp.data.Groups) && ri >= 0 && ri < len(tp.data.Groups[gi].Records) {
					r := tp.data.Groups[gi].Records[ri]
					label.SetText(r.Name)
					label.TextStyle = fyne.TextStyle{Bold: false}
					icon.SetResource(theme.DocumentIcon())
				}
				menuBtn.OnTapped = func() {
					tp.showRecordMenu(menuBtn, gi, ri)
				}
			}
			leftPart.Refresh()
		},
	)

	tp.list.OnSelected = func(id widget.ListItemID) {
		gi, ri, isRecord := tp.getRowInfo(id)
		if gi < 0 {
			tp.list.UnselectAll()
			return
		}
		if isRecord {
			if tp.onSelectRecord != nil {
				tp.onSelectRecord(gi, ri)
			}
		} else {
			tp.collapsed[gi] = !tp.collapsed[gi]
			tp.list.Refresh()
			if tp.onSelectGroup != nil {
				tp.onSelectGroup(gi)
			}
		}
		tp.list.UnselectAll()
	}
}

func (tp *TreePanel) showGroupMenu(obj fyne.CanvasObject, gIdx int) {
	items := []*fyne.MenuItem{
		fyne.NewMenuItem("重命名", func() {
			if tp.actions.OnRenameGroup != nil {
				tp.actions.OnRenameGroup(gIdx)
			}
		}),
		fyne.NewMenuItem("删除", func() {
			if tp.actions.OnDeleteGroup != nil {
				tp.actions.OnDeleteGroup(gIdx)
			}
		}),
	}
	canvas := fyne.CurrentApp().Driver().CanvasForObject(obj)
	pop := widget.NewPopUpMenu(fyne.NewMenu("", items...), canvas)
	absPos := fyne.CurrentApp().Driver().AbsolutePositionForObject(obj)
	pop.ShowAtPosition(absPos.Add(fyne.NewSize(obj.Size().Width, 0)))
}

func (tp *TreePanel) showRecordMenu(obj fyne.CanvasObject, gIdx, rIdx int) {
	items := []*fyne.MenuItem{
		fyne.NewMenuItem("重命名", func() {
			if tp.actions.OnRenameRecord != nil {
				tp.actions.OnRenameRecord(gIdx, rIdx)
			}
		}),
		fyne.NewMenuItem("删除", func() {
			if tp.actions.OnDeleteRecord != nil {
				tp.actions.OnDeleteRecord(gIdx, rIdx)
			}
		}),
	}
	canvas := fyne.CurrentApp().Driver().CanvasForObject(obj)
	pop := widget.NewPopUpMenu(fyne.NewMenu("", items...), canvas)
	absPos := fyne.CurrentApp().Driver().AbsolutePositionForObject(obj)
	pop.ShowAtPosition(absPos.Add(fyne.NewSize(obj.Size().Width, 0)))
}

func (tp *TreePanel) countRows() int {
	count := 0
	for i, g := range tp.data.Groups {
		if !tp.matchGroup(g) {
			continue
		}
		count++
		if !tp.collapsed[i] {
			for _, r := range g.Records {
				if tp.matchRecord(r) {
					count++
				}
			}
		}
	}
	return count
}

func (tp *TreePanel) matchGroup(g model.Group) bool {
	if tp.filter == "" {
		return true
	}
	f := strings.ToLower(tp.filter)
	if strings.Contains(strings.ToLower(g.Name), f) {
		return true
	}
	for _, r := range g.Records {
		if tp.matchRecord(r) {
			return true
		}
	}
	return false
}

func (tp *TreePanel) matchRecord(r model.Record) bool {
	if tp.filter == "" {
		return true
	}
	f := strings.ToLower(tp.filter)
	if strings.Contains(strings.ToLower(r.Name), f) {
		return true
	}
	for _, e := range r.Entries {
		if strings.Contains(strings.ToLower(e.IP), f) || strings.Contains(strings.ToLower(e.Host), f) {
			return true
		}
	}
	return false
}

func (tp *TreePanel) getRowInfo(rowID int) (gi, ri int, isRecord bool) {
	current := 0
	for i, g := range tp.data.Groups {
		if !tp.matchGroup(g) {
			continue
		}
		if current == rowID {
			return i, -1, false
		}
		current++
		if !tp.collapsed[i] {
			for j, r := range g.Records {
				if !tp.matchRecord(r) {
					continue
				}
				if current == rowID {
					return i, j, true
				}
				current++
			}
		}
	}
	return -1, -1, false
}

func (tp *TreePanel) View() fyne.CanvasObject {
	return container.NewVScroll(tp.list)
}

func (tp *TreePanel) Refresh() {
	tp.list.Refresh()
}

func (tp *TreePanel) SetFilter(text string) {
	tp.filter = text
	tp.list.Refresh()
}

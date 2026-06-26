package ui

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"switch-host-go/internal/logx"
	"switch-host-go/internal/model"
)

type MainWindow struct {
	store     DataStore
	writer    HostsApplier
	data      *model.Data
	tree      *TreePanel
	editor    *EditorPanel
	split     *container.Split
	window    fyne.Window
	marker    string
	statsLabel *widget.Label
	saveTimer  *time.Timer
	saveLock   sync.Mutex
}

func NewMainWindow(ctx context.Context, win fyne.Window, st DataStore, wr HostsApplier, markerPrefix string) (*MainWindow, fyne.CanvasObject, error) {
	data, err := st.Load(ctx)
	if err != nil {
		logx.L(ctx).Error("UI load data failed", logx.ErrAttr(err))
		return nil, nil, fmt.Errorf("load data: %w", err)
	}
	mw := &MainWindow{store: st, writer: wr, data: &data, window: win, marker: markerPrefix}

	mw.tree = NewTreePanel(mw.data, mw.onSelectGroup, mw.onSelectRecord, TreeActions{
		OnRenameGroup:  mw.RenameGroup,
		OnDeleteGroup:  mw.DeleteGroup,
		OnRenameRecord: mw.RenameRecord,
		OnDeleteRecord: mw.DeleteRecord,
	})
	mw.editor = NewEditorPanel(win, mw.onEntryChange)

	search := widget.NewEntry()
	search.SetPlaceHolder("搜索（分组/记录/IP/域名）")
	search.OnChanged = func(text string) {
		mw.tree.SetFilter(strings.TrimSpace(text))
	}

	addGroupBtn := widget.NewButtonWithIcon("新建目录", theme.FolderNewIcon(), func() { mw.promptAddGroup() })
	addRecordBtn := widget.NewButtonWithIcon("新建分组", theme.DocumentCreateIcon(), func() { mw.promptAddRecord() })
	applyBtn := widget.NewButtonWithIcon("应用到 hosts", theme.ConfirmIcon(), func() { mw.applyHosts() })
	applyBtn.Importance = widget.HighImportance
	mw.statsLabel = widget.NewLabel(mw.statsText())

	btnRow := container.NewHBox(addGroupBtn, addRecordBtn, applyBtn)
	searchBar := container.NewBorder(nil, nil, widget.NewIcon(theme.SearchIcon()), nil, search)
	
	topBar := container.NewBorder(nil, nil, btnRow, mw.statsLabel, searchBar)
	topSection := container.NewVBox(topBar, widget.NewSeparator())

	mw.split = container.NewHSplit(mw.tree.View(), mw.editor.View())
	mw.split.SetOffset(0.3)
	content := container.NewBorder(topSection, nil, nil, nil, mw.split)
	return mw, content, nil
}

func (m *MainWindow) statsText() string {
	total, enabled := 0, 0
	for _, g := range m.data.Groups {
		for _, r := range g.Records {
			for _, e := range r.Entries {
				total++
				if g.Enabled && r.Enabled && e.Enabled {
					enabled++
				}
			}
		}
	}
	return fmt.Sprintf("共 %d 条记录，已启用 %d", total, enabled)
}

func (m *MainWindow) updateStats() {
	m.statsLabel.SetText(m.statsText())
}

func (m *MainWindow) onSelectGroup(gIdx int) {
	m.editor.ShowGroup(m.data, gIdx)
}

func (m *MainWindow) onSelectRecord(gIdx, rIdx int) {
	m.editor.ShowRecord(m.data, gIdx, rIdx)
}

func (m *MainWindow) onEntryChange() {
	m.saveDebounced()
}

func (m *MainWindow) saveDebounced() {
	m.saveLock.Lock()
	defer m.saveLock.Unlock()

	if m.saveTimer != nil {
		m.saveTimer.Stop()
	}
	m.saveTimer = time.AfterFunc(500*time.Millisecond, func() {
		ctx := context.Background()
		if err := m.store.Save(ctx, *m.data); err != nil {
			logx.L(ctx).Error("UI save data failed", logx.ErrAttr(err))
		}
		m.updateStats()
	})
}

func (m *MainWindow) save() {
	m.saveLock.Lock()
	if m.saveTimer != nil {
		m.saveTimer.Stop()
	}
	m.saveLock.Unlock()

	ctx := context.Background()
	if err := m.store.Save(ctx, *m.data); err != nil {
		logx.L(ctx).Error("save failed", logx.ErrAttr(err))
	}
	m.updateStats()
}

func (m *MainWindow) ForceSave() {
	m.editor.ForceFire()

	m.saveLock.Lock()
	if m.saveTimer != nil {
		m.saveTimer.Stop()
	}
	m.saveLock.Unlock()

	ctx := context.Background()
	if err := m.store.Save(ctx, *m.data); err != nil {
		logx.L(ctx).Error("ForceSave failed", logx.ErrAttr(err))
	}
}

func (m *MainWindow) refreshTree() {
	m.tree.Refresh()
}

func (m *MainWindow) ApplyHosts(ctx context.Context, marker string) error {
	logx.L(ctx).Info("UI: apply hosts triggered")
	return m.writer.Apply(ctx, *m.data, marker)
}

func (m *MainWindow) applyHosts() {
	dialog.ShowConfirm("应用到 hosts", "确定将当前配置写入系统 hosts 文件？", func(ok bool) {
		if !ok {
			return
		}
		ctx := context.Background()
		if err := m.writer.Apply(ctx, *m.data, m.marker); err != nil {
			logx.L(ctx).Error("apply hosts failed", logx.ErrAttr(err))
			dialog.ShowError(err, m.window)
			return
		}
		dialog.ShowInformation("成功", "已写入 hosts 文件", m.window)
	}, m.window)
}

func (m *MainWindow) promptAddGroup() {
	entry := widget.NewEntry()
	entry.SetPlaceHolder("目录名称")
	dialog.ShowForm("新建目录", "创建", "取消",
		[]*widget.FormItem{widget.NewFormItem("名称", entry)},
		func(ok bool) {
			if !ok {
				return
			}
			name := strings.TrimSpace(entry.Text)
			if name == "" {
				dialog.ShowError(fmt.Errorf("名称不能为空"), m.window)
				return
			}
			m.addGroup(name)
		}, m.window)
}

func (m *MainWindow) addGroup(name string) {
	g := model.NewGroup(name)
	m.data.Groups = append(m.data.Groups, g)
	m.save()
	m.refreshTree()
}

func (m *MainWindow) promptAddRecord() {
	if len(m.data.Groups) == 0 {
		dialog.ShowInformation("提示", "请先创建目录", m.window)
		return
	}
	groupNames := make([]string, len(m.data.Groups))
	for i, g := range m.data.Groups {
		groupNames[i] = g.Name
	}
	selectEntry := widget.NewSelect(groupNames, nil)
	selectEntry.SetSelected(groupNames[0])
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("分组名称")
	dialog.ShowForm("新建分组", "创建", "取消",
		[]*widget.FormItem{
			widget.NewFormItem("目录", selectEntry),
			widget.NewFormItem("名称", nameEntry),
		},
		func(ok bool) {
			if !ok {
				return
			}
			name := strings.TrimSpace(nameEntry.Text)
			if name == "" || selectEntry.Selected == "" {
				dialog.ShowError(fmt.Errorf("名称不能为空"), m.window)
				return
			}
			gIdx := 0
			for i, n := range groupNames {
				if n == selectEntry.Selected {
					gIdx = i
					break
				}
			}
			m.addRecord(gIdx, name)
		}, m.window)
}

func (m *MainWindow) addRecord(gIdx int, name string) {
	if gIdx < 0 || gIdx >= len(m.data.Groups) {
		return
	}
	r := model.NewRecord(name)
	m.data.Groups[gIdx].Records = append(m.data.Groups[gIdx].Records, r)
	m.save()
	m.refreshTree()
}

func (m *MainWindow) DeleteGroup(gIdx int) {
	if gIdx < 0 || gIdx >= len(m.data.Groups) {
		return
	}
	name := m.data.Groups[gIdx].Name
	dialog.ShowConfirm("删除目录", fmt.Sprintf("确定删除目录「%s」及其所有分组？", name), func(ok bool) {
		if !ok {
			return
		}
		m.data.Groups = append(m.data.Groups[:gIdx], m.data.Groups[gIdx+1:]...)
		m.save()
		m.refreshTree()
		m.editor.Clear()
	}, m.window)
}

func (m *MainWindow) RenameGroup(gIdx int) {
	if gIdx < 0 || gIdx >= len(m.data.Groups) {
		return
	}
	entry := widget.NewEntry()
	entry.SetText(m.data.Groups[gIdx].Name)
	dialog.ShowForm("重命名目录", "确定", "取消",
		[]*widget.FormItem{widget.NewFormItem("名称", entry)},
		func(ok bool) {
			if !ok {
				return
			}
			name := strings.TrimSpace(entry.Text)
			if name == "" {
				dialog.ShowError(fmt.Errorf("名称不能为空"), m.window)
				return
			}
			m.data.Groups[gIdx].Name = name
			m.save()
			m.refreshTree()
		}, m.window)
}

func (m *MainWindow) DeleteRecord(gIdx, rIdx int) {
	if gIdx < 0 || gIdx >= len(m.data.Groups) {
		return
	}
	g := &m.data.Groups[gIdx]
	if rIdx < 0 || rIdx >= len(g.Records) {
		return
	}
	name := g.Records[rIdx].Name
	dialog.ShowConfirm("删除分组", fmt.Sprintf("确定删除分组「%s」？", name), func(ok bool) {
		if !ok {
			return
		}
		g.Records = append(g.Records[:rIdx], g.Records[rIdx+1:]...)
		m.save()
		m.refreshTree()
		m.editor.Clear()
	}, m.window)
}

func (m *MainWindow) RenameRecord(gIdx, rIdx int) {
	if gIdx < 0 || gIdx >= len(m.data.Groups) {
		return
	}
	g := &m.data.Groups[gIdx]
	if rIdx < 0 || rIdx >= len(g.Records) {
		return
	}
	entry := widget.NewEntry()
	entry.SetText(g.Records[rIdx].Name)
	dialog.ShowForm("重命名分组", "确定", "取消",
		[]*widget.FormItem{widget.NewFormItem("名称", entry)},
		func(ok bool) {
			if !ok {
				return
			}
			name := strings.TrimSpace(entry.Text)
			if name == "" {
				dialog.ShowError(fmt.Errorf("名称不能为空"), m.window)
				return
			}
			g.Records[rIdx].Name = name
			m.save()
			m.refreshTree()
		}, m.window)
}

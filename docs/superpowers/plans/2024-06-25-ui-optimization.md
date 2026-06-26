# switch-host-go UI 优化计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 全面优化 switch-host-go 的 UI 功能，修复现有 bug，实现缺失功能，提升用户体验。

**Architecture:** 基于现有 Fyne UI 层，修复数据同步问题，增加缺失的 CRUD 功能，改善交互体验。

**Tech Stack:** Go 1.25.5、Fyne v2.7.4、现有代码库。

---

## 问题分析

### 1. 数据同步问题（严重）

**根因分析：**
- `MainWindow.data` 是值类型 `model.Data`，不是指针
- `TreePanel.data` 是 `*model.Data` 指针，但指向的是 `MainWindow.data` 的副本
- 每次 `addGroup()` / `addRecord()` 后，虽然更新了 `m.data`，但 `TreePanel` 持有的指针指向旧数据
- `refreshUI()` 重建了 `TreePanel`，但没有正确更新 `leftPanel` 容器内容
- Fyne 容器一旦创建，内部对象不能直接替换

**影响：**
- 新建目录/记录后，左侧树不刷新
- 数据已保存到 store，但 UI 显示不同步

### 2. 缺失功能

| 功能 | 状态 | 优先级 |
|------|------|--------|
| 删除目录 | ❌ 未实现 | 高 |
| 删除记录 | ❌ 未实现 | 高 |
| 右键重命名 | ❌ 未实现 | 中 |
| 新建时弹框输入名称 | ❌ 未实现 | 中 |
| 点击记录右侧无法操作 | ❌ 存在 bug | 高 |

### 3. 交互问题

- 新建目录/记录使用硬编码名称（"新目录"/"新记录"）
- 没有确认对话框，误操作风险高
- 缺少上下文菜单（右键菜单）

---

## 优化方案

### Phase 1: 修复数据同步架构（最高优先级）

**目标：** 确保 UI 与数据模型同步，解决刷新问题。

**Files to modify:**
- `internal/ui/main_window.go`
- `internal/ui/tree_panel.go`
- `internal/ui/editor_panel.go`

**Changes:**

1. **修改 `MainWindow.data` 为指针类型**
   - 将 `data model.Data` 改为 `data *model.Data`
   - 所有访问 `m.data` 的地方改为 `*m.data` 或 `m.data`

2. **修改 `TreePanel` 持有 `*model.Data` 指针**
   - 确保 `TreePanel` 和 `MainWindow` 共享同一数据指针
   - 修改 `NewTreePanel` 接收 `*model.Data`

3. **修复 `refreshUI()` 方法**
   - 重建整个左侧布局容器
   - 确保 `leftPanel` 的内容被正确替换

4. **修复 `onSelectRecord` 回调**
   - 确保使用最新数据，而不是旧副本

### Phase 2: 实现删除功能

**目标：** 实现删除目录和删除记录功能。

**Files to modify:**
- `internal/ui/main_window.go`
- `internal/ui/tree_panel.go`

**Changes:**

1. **添加删除目录功能**
   - 在 `MainWindow` 添加 `deleteGroup(gIdx int)` 方法
   - 删除前弹出确认对话框
   - 删除后更新数据并刷新 UI

2. **添加删除记录功能**
   - 在 `MainWindow` 添加 `deleteRecord(gIdx, rIdx int)` 方法
   - 删除前弹出确认对话框
   - 删除后更新数据并刷新 UI

3. **在 TreePanel 添加删除按钮**
   - 每个 Group 和 Record 节点显示删除按钮
   - 点击删除按钮触发回调

### Phase 3: 实现重命名功能

**目标：** 实现右键重命名和新建时弹框输入名称。

**Files to modify:**
- `internal/ui/main_window.go`
- `internal/ui/tree_panel.go`

**Changes:**

1. **实现右键重命名**
   - 为 TreePanel 添加上下文菜单（右键菜单）
   - 菜单项：重命名、删除
   - 重命名时弹出输入对话框

2. **实现新建时弹框输入名称**
   - 修改 `addGroup()` 方法，弹出输入对话框
   - 修改 `addRecord()` 方法，弹出输入对话框
   - 用户取消则不创建

### Phase 4: 修复右侧编辑器问题

**目标：** 确保点击记录后右侧可以正常操作。

**Files to modify:**
- `internal/ui/editor_panel.go`
- `internal/ui/main_window.go`

**Changes:**

1. **检查 `onSelectRecord` 回调**
   - 确保正确传递 `gIdx` 和 `rIdx`
   - 确保 `EditorPanel.ShowRecord` 使用最新数据

2. **检查 `EditorPanel` 数据引用**
   - 确保 `dataRef` 指向 `MainWindow.data` 的指针
   - 确保 `fireChange()` 回调正确触发

3. **添加错误处理**
   - 索引越界检查
   - 数据加载失败处理

---

## 实施步骤

### Task 1: 修复数据同步架构

**目标：** 解决 UI 不刷新的根本原因。

- [ ] **Step 1: 修改 `MainWindow.data` 为指针类型**

  修改 `internal/ui/main_window.go`：
  ```go
  type MainWindow struct {
      store      DataStore
      writer     HostsApplier
      data       *model.Data  // 改为指针
      tree       *TreePanel
      editor     *EditorPanel
      leftPanel  *fyne.Container
  }
  ```

- [ ] **Step 2: 修改 `NewMainWindow` 初始化**

  ```go
  func NewMainWindow(ctx context.Context, st DataStore, wr HostsApplier) (*MainWindow, fyne.CanvasObject, error) {
      data, err := st.Load(ctx)
      if err != nil {
          logx.L(ctx).Error("UI load data failed", logx.ErrAttr(err))
          return nil, nil, fmt.Errorf("load data: %w", err)
      }
      mw := &MainWindow{store: st, writer: wr, data: &data}  // 取地址
      // ... 其余代码
  }
  ```

- [ ] **Step 3: 修改 `TreePanel` 接收 `*model.Data`**

  修改 `internal/ui/tree_panel.go`：
  ```go
  func NewTreePanel(data *model.Data, onSelect func(g, r int)) *TreePanel {
      tp := &TreePanel{data: data, onSelect: onSelect}
      tp.buildList()
      return tp
  }
  ```

- [ ] **Step 4: 修改 `addGroup()` 和 `addRecord()` 方法**

  确保修改 `m.data` 的内容，而不是替换整个结构体。

- [ ] **Step 5: 修复 `refreshUI()` 方法**

  重建整个左侧布局，确保容器内容更新。

- [ ] **Step 6: 测试验证**

  运行程序，验证新建目录/记录后 UI 是否刷新。

### Task 2: 实现删除功能

**目标：** 实现删除目录和删除记录功能。

- [ ] **Step 1: 添加删除确认对话框**

  使用 `dialog.ShowConfirm` 弹出确认框。

- [ ] **Step 2: 实现 `deleteGroup()` 方法**

  ```go
  func (m *MainWindow) deleteGroup(gIdx int) {
      if gIdx < 0 || gIdx >= len(m.data.Groups) {
          return
      }
      dialog.ShowConfirm("删除目录", 
          fmt.Sprintf("确定要删除目录 '%s' 吗？", m.data.Groups[gIdx].Name),
          func(ok bool) {
              if !ok {
                  return
              }
              m.data.Groups = append(m.data.Groups[:gIdx], m.data.Groups[gIdx+1:]...)
              m.store.Save(context.Background(), *m.data)
              m.refreshUI()
          }, m.window)
  }
  ```

- [ ] **Step 3: 实现 `deleteRecord()` 方法**

  ```go
  func (m *MainWindow) deleteRecord(gIdx, rIdx int) {
      if gIdx < 0 || gIdx >= len(m.data.Groups) {
          return
      }
      g := &m.data.Groups[gIdx]
      if rIdx < 0 || rIdx >= len(g.Records) {
          return
      }
      dialog.ShowConfirm("删除记录",
          fmt.Sprintf("确定要删除记录 '%s' 吗？", g.Records[rIdx].Name),
          func(ok bool) {
              if !ok {
                  return
              }
              g.Records = append(g.Records[:rIdx], g.Records[rIdx+1:]...)
              m.store.Save(context.Background(), *m.data)
              m.refreshUI()
          }, m.window)
  }
  ```

- [ ] **Step 4: 在 TreePanel 添加删除按钮**

  修改 `buildList` 方法，为每个节点添加删除按钮。

- [ ] **Step 5: 测试验证**

  验证删除功能是否正常工作。

### Task 3: 实现重命名功能

**目标：** 实现右键重命名和新建时弹框输入名称。

- [ ] **Step 1: 添加上下文菜单**

  为 TreePanel 添加右键菜单支持。

- [ ] **Step 2: 实现重命名对话框**

  使用 `dialog.ShowEntryDialog` 弹出输入框。

- [ ] **Step 3: 修改 `addGroup()` 使用输入对话框**

  ```go
  func (m *MainWindow) addGroup() {
      dialog.ShowEntryDialog("新建目录", "请输入目录名称:", func(name string) {
          if name == "" {
              return
          }
          g := model.NewGroup(name)
          m.data.Groups = append(m.data.Groups, g)
          m.store.Save(context.Background(), *m.data)
          m.refreshUI()
      }, m.window)
  }
  ```

- [ ] **Step 4: 修改 `addRecord()` 使用输入对话框**

  类似地修改 `addRecord()` 方法。

- [ ] **Step 5: 测试验证**

  验证重命名和新建弹框是否正常工作。

### Task 4: 修复右侧编辑器问题

**目标：** 确保点击记录后右侧可以正常操作。

- [ ] **Step 1: 检查 `onSelectRecord` 回调**

  确保回调正确传递索引。

- [ ] **Step 2: 检查 `EditorPanel` 数据引用**

  确保 `dataRef` 指向正确的数据。

- [ ] **Step 3: 添加错误处理**

  添加索引越界检查。

- [ ] **Step 4: 测试验证**

  验证点击记录后右侧编辑器是否正常工作。

---

## 验收标准

### MVP 验收（本次优化）

- [ ] 新建目录后，左侧树立即刷新显示
- [ ] 新建记录后，左侧树立即刷新显示
- [ ] 可以删除目录（带确认对话框）
- [ ] 可以删除记录（带确认对话框）
- [ ] 右键菜单可以重命名目录/记录
- [ ] 新建目录/记录时弹出输入框，用户可输入名称
- [ ] 点击记录后，右侧编辑器正常显示和操作
- [ ] 数据修改后正确保存到 store
- [ ] UI 与数据模型始终同步

### 后续优化（V1.0）

- [ ] 搜索过滤功能
- [ ] 拖拽排序
- [ ] 批量操作
- [ ] 导入/导出
- [ ] 操作历史

---

## 风险与缓解

| 风险 | 概率 | 影响 | 缓解措施 |
|------|------|------|----------|
| Fyne 容器刷新机制限制 | 中 | 高 | 重建整个布局容器 |
| 数据竞争（多 goroutine） | 低 | 中 | 使用互斥锁保护数据 |
| 索引越界导致 panic | 中 | 高 | 添加边界检查 |
| 用户误操作删除数据 | 中 | 中 | 确认对话框 + .bak 备份 |

---

## 实施顺序

1. **Phase 1: 修复数据同步**（最高优先级）
   - 解决 UI 不刷新的根本原因
   - 确保后续功能开发基于正确的架构

2. **Phase 2: 实现删除功能**（高优先级）
   - 补全核心 CRUD 功能
   - 提升用户体验

3. **Phase 3: 实现重命名功能**（中优先级）
   - 完善交互体验
   - 减少用户输入错误

4. **Phase 4: 修复右侧编辑器**（高优先级）
   - 确保核心功能可用
   - 修复现有 bug

---

## 文件变更清单

### 修改文件

| 文件 | 变更内容 |
|------|----------|
| `internal/ui/main_window.go` | 修改数据类型为指针，添加删除/重命名方法，修复刷新逻辑 |
| `internal/ui/tree_panel.go` | 修改数据类型为指针，添加删除按钮和右键菜单 |
| `internal/ui/editor_panel.go` | 修复数据引用，添加错误处理 |

### 新增文件

| 文件 | 用途 |
|------|------|
| `docs/superpowers/plans/2024-06-25-ui-optimization.md` | 本计划文件 |

### 不变文件

- `internal/model/` - 数据模型不变
- `internal/store/` - 存储层不变
- `internal/hosts/` - hosts 引擎不变

---

## 测试策略

### 单元测试

- 测试 `MainWindow` 的数据同步逻辑
- 测试 `TreePanel` 的刷新机制
- 测试 `EditorPanel` 的数据引用

### 集成测试

- 测试完整的用户操作流程
- 测试数据持久化
- 测试 UI 刷新

### 手动测试

- 新建目录/记录，验证 UI 刷新
- 删除目录/记录，验证确认对话框
- 右键重命名，验证输入对话框
- 点击记录，验证右侧编辑器

---

## 后续计划

本次优化完成后，可以继续：

1. **V1.0 功能**
   - 搜索过滤
   - 导入/导出
   - 操作历史
   - 备份管理

2. **性能优化**
   - 虚拟列表（大量数据时）
   - 懒加载
   - 缓存优化

3. **用户体验**
   - 主题切换
   - 快捷键
   - 拖拽排序
   - 批量操作

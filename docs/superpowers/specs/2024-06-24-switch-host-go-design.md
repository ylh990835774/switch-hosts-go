# switch-host-go 设计文档

> **模块/功能**: switch-host-go — 跨平台 Hosts 管理工具
> **作者**: Claude
> **创建日期**: 2024-06-24
> **最后更新**: 2024-06-24
> **状态**: Draft

---

## 1. 背景与目标

### 1.1 背景

SwitchHosts 是一款流行的跨平台 Hosts 管理工具，基于 Electron + React 构建，打包后体积大（~150MB+）、内存占用高。用户需要一个功能等价但更轻量的替代品，使用 Golang 实现以获得更小的二进制体积和更低的资源占用。

### 1.2 目标

- 功能对标 SwitchHosts 核心能力
- 二进制体积 < 20MB
- 内存占用 < 100MB
- 跨平台：Windows / macOS / Linux
- 数据存储在 `~/.switch-host-go`

### 1.3 非目标

- 不实现远程 Hosts 拉取（V1 不做）
- 不实现自动切换规则（V1 不做）
- 不实现多语言 i18n（V1 仅中文+英文）

---

## 2. 现有系统评估

### 2.1 代码库现状

项目为全新空项目，仅有 `go.mod`：

```
module switch-host-go
go 1.23.6
```

**无任何可复用代码，全部需要新建。**

### 2.2 SwitchHosts 功能分析与复用评估

| SwitchHosts 功能 | 本项目规划 | 复用评估 |
|---|---|---|
| 多 Hosts 配置管理 | ✅ 实现 | 完全新建 |
| 目录/业务分组 | ✅ 实现（核心需求） | 完全新建 |
| 编辑器（语法高亮） | ✅ 改为结构化表单 | 完全新建 |
| 系统托盘快捷切换 | ✅ 实现 | Fyne 内置 |
| 导入/导出 | ✅ 实现 | 完全新建 |
| 备份/历史 | ✅ 实现 | 完全新建 |
| 跨平台 hosts 文件写入 | ✅ 实现 | 完全新建（需处理路径差异） |
| 远程 Hosts 拉取 | ❌ V2 考虑 | — |
| 自动切换规则 | ❌ V2 考虑 | — |
| 在线 Hosts 订阅 | ❌ V2 考虑 | — |

### 2.3 GUI 库选型评估

| 库 | 优势 | 劣势 | 推荐度 |
|---|---|---|---|
| **Fyne** | 纯 Go、跨平台、API 简洁、体积小 | 非原生外观、复杂编辑器支持弱 | ⭐⭐⭐⭐⭐ |
| Wails | Web 技术栈前端、编辑器生态丰富 | 依赖 WebView、体积较大 | ⭐⭐⭐ |
| Gio | 极致性能、即时模式 | 学习曲线陡、生态小 | ⭐⭐ |
| Gotk3 | 原生 GTK 外观 | Windows 依赖 GTK 运行时 | ⭐⭐ |

**最终方案：Fyne**

理由：
1. 纯 Go，无 CGO 依赖，编译简单
2. 体积小（~20MB 含中文字体）
3. 跨平台统一 API（托盘、菜单、窗口）
4. 使用结构化表单替代自由文本编辑器，规避 Fyne 编辑能力弱的短板

---

## 3. 需求规格

### 3.1 核心概念模型

```
App
├── Config (全局配置)
├── History (操作历史，带快照)
└── Groups[] (目录)
    ├── id: uuid
    ├── name: string
    ├── enabled: bool          # 总开关，优先级高于 Record
    ├── sort_order: int
    └── Records[] (业务/记录)
        ├── id: uuid
        ├── name: string
        ├── enabled: bool
        ├── entries: Entry[]   # 结构化条目
        ├── raw_content: string # 可选，原始粘贴内容
        ├── created_at: timestamp
        └── updated_at: timestamp

Entry
├── ip: string
├── host: string
├── enabled: bool
└── comment: string
```

### 3.2 功能需求

#### F1: 目录管理
- 创建/重命名/删除目录
- 目录级别整体启用/禁用（总开关，优先级高于 Record）
- 目录排序（上下箭头按钮）

#### F2: 业务记录管理
- 在目录下创建/编辑/删除业务记录
- 每条记录包含名称和结构化 entries（IP + 域名 + 备注）
- 单条记录启用/禁用
- 单条 entry 可单独启用/禁用
- 支持批量粘贴（自动解析为 entries）
- `raw_content` 保留原始粘贴内容，解析失败的行标记为错误

#### F3: Hosts 应用
- 将所有启用的记录合并写入系统 hosts 文件
- **有效启用 = group.enabled AND record.enabled AND entry.enabled**
- 合并策略：按 Group sort_order 依次追加，同域名后者覆盖，同域名同 IP 去重
- 写入前自动备份当前 hosts
- 使用标记区域：`# === switch-host-go START ===` / `# === switch-host-go END ===`
- 只替换标记区域内的内容，保留标记外的所有内容
- 标记不存在时追加到文件末尾
- 支持 Windows（`C:\Windows\System32\drivers\etc\hosts`）、macOS/Linux（`/etc/hosts`）
- hosts 文件不存在时创建（含默认 localhost 条目）
- hosts 文件只读时弹窗提示，不强制写入

#### F4: 外部修改检测
- 每次写入时保存快照 `~/.switch-host-go/last-applied.hosts`
- 写入前重新读取系统 hosts，和快照对比
- 不一致时弹窗提示，展示 diff，用户选择：覆盖 / 保留 / 合并
- 应用启动时自动执行同步检测

#### F5: 结构化编辑器
- 每条 Record 展开后显示可编辑表格：✅ | IP | 域名 | 备注 | 🗑
- 底部"添加行"按钮
- 支持批量粘贴（从文本粘贴自动解析为多行）
- 每行可单独启用/禁用
- 排序用上下箭头按钮（不支持拖拽）

#### F6: 系统托盘
- 托盘图标显示当前状态
- 托盘左键单击 → 打开/恢复窗口
- 托盘右键菜单：退出
- 窗口关闭行为：首次询问"最小化到托盘还是退出"，记住选择
- 默认行为：最小化到托盘

#### F7: 导入/导出
- 导出选中目录/记录为 JSON 文件
- 从文件导入 hosts 配置
- 导入冲突处理：弹窗选择 合并 / 覆盖 / 新建（默认新建）

#### F8: 备份与历史
- 每次写入 hosts 前自动备份
- 滚动清理：超过 max_backups 删除最旧的
- 备份文件带元信息（写入时间、触发原因、启用的记录列表）
- 设置页提供手动清理按钮
- 从备份恢复

#### F9: 操作历史
- 记录所有影响 hosts 状态的操作（Group/Record 的增删改、启用/禁用、写入、导入、恢复）
- 每条记录含快照（完整 data.json），支持撤销到任意历史状态
- 最大保留 50 条

#### F10: 搜索/过滤
- 顶部搜索框，实时过滤
- 搜索范围：Group 名称、Record 名称、entries 中的 IP 和域名
- 结果高亮匹配项
- 不支持正则（V1）

#### F11: 开机自启
- Windows: 写注册表 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
- macOS: 写 `~/Library/LaunchAgents/com.switch-host-go.plist`
- Linux: 写 `~/.config/autostart/switch-host-go.desktop`
- 默认开机自启 + 启动后最小化到托盘
- 设置里可关闭

### 3.3 数据存储设计

```
~/.switch-host-go/
├── config.json              # 全局配置
├── data.json                # 目录与记录数据
├── data.json.bak            # data.json 的备份
├── data.json.tmp            # 原子写入临时文件
├── app.lock                 # 多实例锁文件（含 PID）
├── last-applied.hosts       # 上次写入的 hosts 快照
├── backups/                 # 自动备份
│   ├── 2024-06-24T10-30-00.hosts
│   └── ...
├── exports/                 # 导出文件
└── history/                 # 操作历史快照
    ├── 00001.json
    └── ...
```

#### config.json

```json
{
  "version": 1,
  "last_active_group": "group-uuid",
  "window": {
    "width": 1200,
    "height": 800,
    "x": null,
    "y": null
  },
  "tray_enabled": true,
  "close_to_tray": true,
  "auto_backup": true,
  "max_backups": 50,
  "auto_start": true,
  "minimize_on_start": true,
  "hosts_path": "",
  "marker_prefix": "switch-host-go"
}
```

#### data.json

```json
{
  "version": 1,
  "groups": [
    {
      "id": "uuid",
      "name": "开发环境",
      "enabled": true,
      "sort_order": 0,
      "records": [
        {
          "id": "uuid",
          "name": "测试服务器",
          "enabled": true,
          "entries": [
            {
              "ip": "192.168.1.100",
              "host": "api.test.com",
              "enabled": true,
              "comment": ""
            },
            {
              "ip": "192.168.1.100",
              "host": "web.test.com",
              "enabled": true,
              "comment": "前端服务"
            }
          ],
          "raw_content": "",
          "created_at": "2024-06-24T10:00:00Z",
          "updated_at": "2024-06-24T10:00:00Z"
        }
      ]
    }
  ]
}
```

#### 导出格式

```json
{
  "format": "switch-host-go",
  "version": 1,
  "exported_at": "2024-06-24T10:00:00Z",
  "groups": [ ... ]
}
```

#### 历史记录格式

```json
{
  "id": "uuid",
  "timestamp": "2024-06-24T10:00:00Z",
  "action": "record.enable",
  "detail": "启用记录 '测试服务器' (Group: 开发环境)",
  "snapshot": { ... }
}
```

---

## 4. 影响分析

### 4.1 系统影响

| 影响范围 | 说明 | 风险等级 |
|---|---|---|
| 系统 hosts 文件 | 核心功能，直接读写，使用标记区域 | 🔴 高 |
| 系统权限 | 写入 hosts 需管理员/root | 🟡 中 |
| 开机自启 | 注册系统自启服务 | 🟢 低 |
| 系统托盘 | 占用托盘图标位 | 🟢 低 |

### 4.2 安全考量

1. **权限提升**：
   - Windows：启动时检测，非管理员则通过 `ShellExecuteW` 以 `runas` 重新启动整个进程
   - macOS：`pkexec` 或 `osascript` 提权，fallback 到 `sudo`
   - Linux：优先 `pkexec`（PolicyKit），fallback 到 `sudo`

2. **数据安全**：`~/.switch-host-go` 目录权限 0700
3. **输入校验**：白名单校验 hosts 内容，逐行检查：
   - 空行或 `#` 开头 → 通过
   - 第一个 token 必须是合法 IPv4 或 IPv6 地址
   - 后续 token 必须是合法域名（字母、数字、`-`、`.`）
   - 每行最大 4096 字符，每条 Record 最大 10000 行
   - 不合法行在 UI 标红警告，但不阻止写入

### 4.3 性能预期

| 指标 | 目标 |
|---|---|
| 启动时间 | < 1s |
| 内存占用 | < 100MB |
| 二进制大小 | < 20MB |
| hosts 写入延迟 | < 500ms |

---

## 5. 技术架构

### 5.1 整体架构

```
┌─────────────────────────────────────────┐
│              Fyne UI Layer               │
│  ┌─────────┐ ┌──────────┐ ┌──────────┐ │
│  │ 目录树   │ │ 条目表格  │ │ 设置面板  │ │
│  └─────────┘ └──────────┘ └──────────┘ │
└──────────────────┬──────────────────────┘
                   │ Go 函数调用
┌──────────────────┴──────────────────────┐
│              Go Core Layer               │
│  ┌──────────┐ ┌──────────┐ ┌─────────┐ │
│  │ Store    │ │ HostsMgr │ │ TrayMgr │ │
│  │ (JSON)   │ │ (读写)    │ │ (托盘)   │ │
│  └──────────┘ └──────────┘ └─────────┘ │
│  ┌──────────┐ ┌──────────┐ ┌─────────┐ │
│  │ BackupMgr│ │ ImportExp│ │ History │ │
│  └──────────┘ └──────────┘ └─────────┘ │
└─────────────────────────────────────────┘
```

### 5.2 核心模块

```
switch-host-go/
├── main.go                     # 入口
├── app.go                      # Fyne 应用配置 + 生命周期
├── internal/
│   ├── model/                  # 数据模型定义
│   │   ├── group.go
│   │   ├── record.go
│   │   ├── entry.go
│   │   ├── config.go
│   │   └── history.go
│   ├── store/                  # 数据存储
│   │   ├── store.go            # 读写 data.json（原子写入）
│   │   ├── config.go           # 读写 config.json
│   │   └── migrate.go          # 版本迁移链
│   ├── hosts/                  # hosts 文件操作
│   │   ├── reader.go           # 读取系统 hosts
│   │   ├── writer.go           # 写入系统 hosts（标记区域）
│   │   ├── merger.go           # 合并多条记录（去重 + 冲突检测）
│   │   ├── validator.go        # 内容校验
│   │   ├── diff.go             # 外部修改对比
│   │   └── platform.go         # 平台差异（路径、权限）
│   ├── backup/                 # 备份管理
│   │   └── manager.go
│   ├── export/                 # 导入导出
│   │   └── handler.go
│   ├── history/                # 操作历史
│   │   └── manager.go
│   ├── lock/                   # 多实例锁
│   │   └── lock.go
│   ├── autostart/              # 开机自启
│   │   └── manager.go
│   └── ui/                     # Fyne UI 层
│       ├── main_window.go      # 主窗口布局
│       ├── tree_panel.go       # 左侧目录树
│       ├── editor_panel.go     # 右侧条目表格编辑
│       ├── search_bar.go       # 搜索框
│       ├── settings_dialog.go  # 设置弹窗
│       ├── tray.go             # 托盘管理
│       └── dialogs.go         # 各种确认/提示弹窗
└── go.mod
```

### 5.3 关键技术决策

| 决策 | 选择 | 理由 |
|---|---|---|
| GUI 框架 | Fyne v2.x | 纯 Go、无 CGO、体积小、跨平台统一 API |
| 编辑方式 | 结构化表单 | 规避 Fyne 文本编辑弱的短板 |
| 数据存储 | JSON 文件 | 简单、可读、无需数据库 |
| 托盘支持 | Fyne 内置 | 跨平台统一 API |
| 权限提升 | Windows runas / macOS pkexec / Linux pkexec | 平台原生方案 |

---

## 6. 边界情况与异常处理

### 6.1 数据安全

| 场景 | 处理方式 |
|---|---|
| data.json 写入时崩溃 | 原子写入（write tmp → fsync → rename），保留 .bak |
| data.json 损坏 | 启动时检测 JSON 解析失败，尝试从 .bak 恢复 |
| data.json 版本不匹配 | 启动时自动迁移，迁移前备份原文件 |

### 6.2 hosts 文件边界

| 场景 | 处理方式 |
|---|---|
| hosts 文件不存在 | 创建新文件，含默认 localhost 条目 |
| hosts 文件只读 | 弹窗提示，不强制写入 |
| hosts 被外部修改 | 写入前对比快照，不一致时弹窗让用户选择 |
| hosts 被其他进程锁定（Windows） | 重试 3 次（间隔 500ms），失败后提示 + 提供复制到剪贴板 |
| 标记区域不存在 | 首次写入时追加到文件末尾 |

### 6.3 合并策略

| 场景 | 处理方式 |
|---|---|
| 同域名不同 IP（冲突） | 后者覆盖（按 sort_order），UI 标黄警告 |
| 同域名同 IP（重复） | 去重，保留首次出现的 |
| Group 禁用 | 该 Group 下所有 Record 不生效，无论 Record 自身状态 |
| Record 禁用 | 该 Record 的所有 entry 不生效 |
| Entry 禁用 | 该 entry 不写入 hosts |

有效启用公式：`effective = group.enabled AND record.enabled AND entry.enabled`

### 6.4 并发与多实例

| 场景 | 处理方式 |
|---|---|
| 多实例启动 | 文件锁（app.lock 含 PID），已运行时提示退出 |
| 进程被 kill -9 | lock 文件残留，启动时检测 PID 是否存活 |

### 6.5 权限提升

| 平台 | 方案 |
|---|---|
| Windows | 启动时检测，非管理员则 `ShellExecuteW runas` 重启整个进程 |
| macOS | `pkexec` 或 `osascript -e`，fallback `sudo` |
| Linux | 优先 `pkexec`（PolicyKit），fallback `sudo` |

---

## 7. 平台兼容性

### 7.1 Windows

- hosts 路径：`C:\Windows\System32\drivers\etc\hosts`
- 权限：UAC 提升整个进程
- 文件锁定：重试机制 + 剪贴板 fallback
- 开机自启：注册表 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
- 打包：单 `.exe`，可选 UPX 压缩

### 7.2 macOS

- hosts 路径：`/etc/hosts`
- 权限：`pkexec` / `osascript` / `sudo`
- SIP：通过提权写入，不尝试绕过 SIP
- 开机自启：`~/Library/LaunchAgents/com.switch-host-go.plist`
- 签名：V1 不签名，README 说明安装方式
- 打包：`.app` bundle

### 7.3 Linux

- hosts 路径：`/etc/hosts`
- 权限：优先 `pkexec`，fallback `sudo`
- 托盘：需 AppIndicator 扩展（GNOME），首次启动检测并提示
- 开机自启：`~/.config/autostart/switch-host-go.desktop`
- 分发：优先 AppImage，附 AUR 包
- 只支持有图形环境的 Linux（X11/Wayland）

### 7.4 中文字体

- 内嵌精简中文字体（~5MB），用 `fyne embed` 打包进二进制
- 优先使用系统字体（fallback）

---

## 8. UI 设计

### 8.1 整体布局

```
┌──────────────────────────────────────────────────┐
│  🔍 [搜索框________________________]  [设置⚙]   │
├────────────┬─────────────────────────────────────┤
│            │  记录名: [测试服务器        ]         │
│ ▼ 开发环境 │                                     │
│   ☑ 测试服 │  ☑ | 192.168.1.100 | api.test.com  │ │
│   ☐ 线上配 │  ☑ | 192.168.1.100 | web.test.com  │ │
│            │  ☑ | 10.0.0.50     | db.test.com   │ │
│ ▶ 生产环境 │                                     │ │
│            │  [+ 添加行]  [粘贴导入]              │ │
│            │                                     │ │
│            │  ⚠ 存在 1 个域名冲突                 │ │
├────────────┴─────────────────────────────────────┤
│  [应用到 hosts]  [撤销]              状态: 已应用  │
└──────────────────────────────────────────────────┘
```

### 8.2 交互细节

| 操作 | 行为 |
|---|---|
| 左侧目录树点击 Group | 展开/折叠，显示其下 Record 列表 |
| 左侧 Record 点击 | 右侧显示条目表格编辑器 |
| 右侧表格勾选 | 切换 entry 启用状态 |
| 右侧表格删除行 | 确认后删除该 entry |
| "应用到 hosts" | 触发合并 → 外部修改检测 → 写入 |
| 搜索 | 实时过滤左侧树 + 右侧表格 |

---

## 9. 设置页面

### 常规
- ☑ 开机自启
- ☑ 启动时最小化到托盘
- ☑ 关闭窗口时最小化到托盘

### 备份
- ☑ 写入前自动备份
- 最大备份数量：[50]
- [清理所有备份] 按钮

### Hosts
- hosts 文件路径（自动检测，可手动覆盖）
- 标记区域前缀（默认 `switch-host-go`，可自定义）

---

## 10. 错误处理

| 层级 | 场景 | 处理方式 |
|---|---|---|
| 静默 | 读取配置失败（文件不存在） | 用默认值，不提示 |
| Toast 通知 | 保存成功、备份完成 | 底部短暂提示，2s 自动消失 |
| 弹窗 | hosts 写入失败、权限不足、数据损坏 | 模态弹窗，错误信息 + 操作建议 |

**原则：**
- 永远不吞掉错误
- 错误信息告诉用户**发生了什么** + **怎么解决**
- 数据损坏时优先保护数据（尝试从 .bak 恢复）

---

## 11. 里程碑规划

### MVP（4-5 周）

**目标：核心功能可用**

| 周 | 任务 | 交付物 |
|---|---|---|
| W1 | 项目脚手架 + Fyne 集成 + 数据模型 | 可运行的空壳应用 |
| W2 | Store（原子写入）+ 目录/记录 CRUD UI | 数据读写 + 基础 UI |
| W3 | hosts 文件读写（标记区域）+ 合并逻辑 | 能实际修改系统 hosts |
| W4 | 结构化表格编辑器 + 搜索 | 可编辑 hosts 条目 |
| W5 | 系统托盘 + 权限处理 + 多实例锁 | 基本可用 |

### V1.0（+2-3 周）

**目标：功能完整**

| 周 | 任务 |
|---|---|
| W6 | 导入/导出 + 备份管理 + 操作历史 |
| W7 | 外部修改检测 + 开机自启 + 设置页面 |
| W8 | UI 打磨 + 错误处理 + 跨平台打包 + 测试 |

### V2.0（未来）

- 远程 Hosts 拉取
- 自动切换规则
- 多语言支持
- 主题切换
- macOS 签名和公证

---

## 12. 依赖与风险

### 12.1 外部依赖

| 依赖 | 用途 | 风险 |
|---|---|---|
| Fyne v2.x | GUI 框架 | 活跃维护，风险低 |
| `golang.org/x/sys` | 系统调用 | Go 官方，无风险 |

### 12.2 风险清单

| 风险 | 概率 | 影响 | 缓解措施 |
|---|---|---|---|
| macOS SIP 限制 /etc/hosts 写入 | 高 | 高 | pkexec/osascript/sudo 提权 |
| Windows Defender 拦截 hosts 写入 | 中 | 中 | UAC 提升后通常无问题 |
| Windows hosts 文件被锁定 | 中 | 中 | 重试 + 剪贴板 fallback |
| Linux 托盘不显示（GNOME） | 中 | 低 | 首次启动检测并提示安装扩展 |
| Fyne 渲染兼容性问题 | 低 | 中 | 锁定版本，充分测试 |

### 12.3 数据迁移

V1 为全新项目，无迁移需求。版本升级时通过迁移链自动处理 `data.json` schema 变更。

---

## 13. 替代方案

### 13.1 不实现的后果

- 继续使用 SwitchHosts（Electron，体积大、资源占用高）
- 手动编辑 hosts 文件（易出错、无法快速切换）

### 13.2 简化方案

| 简化项 | 影响 | 是否推荐 |
|---|---|---|
| 去掉 GUI，纯 CLI | 失去可视化编辑体验 | ❌ 不推荐 |
| 使用 Wails + Web 前端 | 体积增大，依赖 WebView | ❌ 已排除 |
| 使用 SQLite 替代 JSON | 增加依赖，对本场景过度 | ❌ 不推荐 |
| 去掉系统托盘 | 减少快速切换便利性 | 🟡 可接受（V1 简化） |
| 去掉操作历史 | 无法撤销到历史状态 | 🟡 可接受（V1 简化） |

### 13.3 技术栈替代

| 方案 | 优势 | 劣势 |
|---|---|---|
| Rust + Tauri | 更小体积、更好性能 | 开发周期长、Go 生态更好 |
| Python + PyInstaller | 开发快 | 体积大、启动慢 |
| 纯 Web（PWA） | 无需安装 | 无法直接写系统文件 |
| Wails + Vue | 编辑器体验好 | 依赖 WebView、体积较大 |

---

## 14. 验收标准

### MVP 验收

- [ ] 可创建/编辑/删除目录和记录
- [ ] 可启用/禁用目录和记录（两级开关语义正确）
- [ ] 启用的记录能正确合并写入系统 hosts（标记区域）
- [ ] 合并策略正确（后者覆盖、去重、冲突 UI 标记）
- [ ] 写入前自动备份
- [ ] 外部修改检测（快照对比 + 弹窗提示）
- [ ] 原子写入 data.json（write-rename）
- [ ] 多实例防护（文件锁）
- [ ] 支持 Windows / macOS / Linux
- [ ] 数据持久化在 `~/.switch-host-go`
- [ ] hosts 内容校验（白名单规则，警告不阻止）

### V1.0 验收

- [ ] 所有 MVP 验收项
- [ ] 导入/导出功能正常（冲突处理：合并/覆盖/新建）
- [ ] 系统托盘可用（左键打开、右键退出、窗口关闭行为可配置）
- [ ] 结构化表格编辑器（逐行编辑、批量粘贴）
- [ ] 搜索过滤功能
- [ ] 操作历史（带快照，可撤销）
- [ ] 备份管理（滚动清理、手动清理）
- [ ] 开机自启（三平台）
- [ ] 设置页面
- [ ] 错误处理（三层：静默/Toast/弹窗）
- [ ] 数据版本迁移
- [ ] 二进制 < 20MB
- [ ] 内存 < 100MB

---

## 15. 待讨论事项

1. ~~Wails v2 vs v3~~ → 已决定用 Fyne
2. ~~前端框架~~ → 已决定纯 Go + Fyne
3. ~~是否需要开机自启~~ → 已决定支持
4. ~~托盘菜单的交互细节~~ → 已在 Q6 定义

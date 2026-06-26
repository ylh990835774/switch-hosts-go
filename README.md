# Switch-Host-Go

基于 Go + Wails + Svelte 编写的跨平台 Hosts 切换与配置管理工具。采用现代化深色磨砂玻璃（Glassmorphism）主题设计，支持便捷的安全备份回滚、输入自动防抖保存与多实例文件互斥。

## 1. 业务层级设计
为了符合工业级 Hosts 管理产品的结构直觉，本工具提供了清晰的三级业务概念：
1. **目录 (Directory / Group)**: 顶层环境划分（例如：开发环境、预发环境、生产通道）。
2. **分组 (Group / Record)**: 目录下属的模块包（例如：基础服务、数仓集群、网关路由），支持一键批量启用或禁用该分组。
3. **记录 (Record / Entry)**: 精确到每一行的 IP 与 Host 映射，支持备注说明。

---

## 2. 核心特性
* **现代化 UI/UX**: 前端使用 Svelte + Vanilla CSS，提供极其精致的磨砂玻璃视觉体验、微动效和高刷新率响应。
* **自动安全备份**: 每次应用 hosts 时，自动把当前系统 hosts 状态备份至本地配置目录中的 `backups` 下，并依据设置的上限（默认 50 个）滚动清理最旧的备份。
* **一键快照回滚**: 界面自带“备份历史”抽屉，可查看历史备份的时间和大小，并支持一键将系统 hosts 还原到所选的历史快照状态。
* **输入防抖刷盘**: 针对条目修改专门增加了防抖机制（500ms 延迟写入），消除键盘连续输入打字过程中的磁盘 `fsync` 界面阻塞。
* **多实例互斥**: 双平台（Unix Flock / Windows LockFileEx）内核级锁，确保多实例不发生资源争抢与数据损坏。
* **自动提权检测**: 在 Windows 上，若非管理员权限启动，将自动触发 UAC（用户账户控制）弹窗请求管理员提权，重新拉起已提升权限的进程。

---

## 3. 项目目录结构
```text
switch-host-go/
├── app.go             # Wails 后端 App 控制器 (绑定供前端调用的 API)
├── main.go            # 进程启动入口，包含日志、权限提权、多开文件锁和 Wails 初始化
├── wails.json         # Wails 项目配置文件
├── go.mod             # Go modules 依赖配置
├── internal/          # 后端核心业务层 (解耦，无 GUI 依赖，支持完整单测)
│   ├── backup/        # 备份管理器 (备份快照生成与滚动清理)
│   ├── elevate/       # 跨平台进程管理员提权机制
│   ├── hosts/         # hosts 合并解析器、防抖原子写入器
│   ├── lock/          # 双平台内核级单实例文件锁
│   ├── logx/          # slog 结构化日志辅助封装
│   ├── model/         # 数据结构定义 (Entry, Record, Group, Config)
│   └── store/         # 本地 JSON 数据原子安全存储层 (.bak 恢复机制)
├── frontend/          # Svelte 现代化前端项目
│   ├── src/
│   │   ├── App.svelte # 全功能主界面 (Svelte 单文件组件，集成样式与交互)
│   │   └── main.js    # 前端入口
│   ├── wailsjs/       # Wails 自动生成的 Go-JS 桥接绑定代码
│   ├── package.json   # 前端 Node.js 依赖与脚本
│   └── vite.config.js # Vite 配置文件
└── build/             # 编译资源 (应用图标、Windows 编译元数据等)
```

---

## 4. 构建与开发指南

### 4.1 开发环境准备
1. 安装 Go (推荐 Go 1.21+)。
2. 安装 Node.js (推荐 v18+)。
3. 安装 Wails CLI。如果在 PATH 中找不到，可以通过 Go 安装到 GOPATH/bin：
   ```bash
   go install github.com/wailsapp/wails/v2/cmd/wails@latest
   ```

### 4.2 本地开发调试
在项目根目录下启动开发服务（支持热重载，前端修改实时生效，自动同步 Go 绑定方法）：
```bash
wails dev
# 如果系统有多个 Go 版本，可以指定编译器
wails dev -compiler go1.25.5
```

### 4.3 生产构建打包 (跨平台)

#### 4.3.1 Windows 平台打包
编译为无控制台窗口的 release 二进制文件：
```bash
wails build -compiler go1.25.5
```
* **输出路径**: `build/bin/switch-host-go.exe`
* **无黑框启动**: Wails 编译时默认应用了 Windows GUI 链接参数，双击运行完全无控制台黑框。

#### 4.3.2 macOS 平台打包
编译并打包为标准的 macOS `.app` 包：
```bash
wails build -platform darwin/amd64   # Intel 芯片
wails build -platform darwin/arm64   # Apple Silicon (M1/M2/M3)
```
* **输出路径**: `build/bin/switch-host-go.app`

#### 4.3.3 Linux 平台打包
```bash
wails build -platform linux/amd64
```
* **输出路径**: `build/bin/switch-host-go`
* *注：Linux 平台构建需要本地安装有 gtk3 和 webkit2gtk 开发依赖包。*

---

## 5. 使用指南

1. **选择/创建目录**: 左侧栏点击“新建环境目录”（如 `开发环境`）。
2. **选择/创建分组**: 点击“新建配置分组”归属于刚才创建的目录（如 `网关服务`）。
3. **编辑 Hosts 条目**:
   - 选中某个分组，直接在右侧表格添加 `IP 地址`（支持 IP 格式校验）、`域名` 及 `备注`。
   - 输入框失去焦点或打字停止 500ms 后会自动保存数据到本地 `data.json`，无需手动频繁保存。
   - 支持点击“批量粘贴导入”，一键导入标准 hosts 文本。
4. **一键应用生效**:
   - 点击右上角发光的 **“应用至系统 Hosts”** 按钮。
   - 系统将自动备份当前的系统 hosts，然后将当前启用的环境配置合并写入到系统 hosts 文件中（置于 `switch-host-go` 专属的标记区域内，不破坏其他区域的原有 hosts 内容）。
5. **历史备份管理**:
   - 界面底栏可查看历史备份次数。点击可展开备份时间列表。
   - 若配置出错，可点击对应备份条目右侧的“恢复”，一键将 hosts 回滚至该快照时刻。

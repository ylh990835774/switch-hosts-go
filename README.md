# Switch-Host-Go

基于 Go + Wails 编写的跨平台 Hosts 切换与配置管理工具。采用现代感深色主题设计，支持便捷的应用备份与单实例互斥。

## 1. 业务层级设计
为了符合工业级 Hosts 管理产品的结构直觉，本工具提供了清晰的三级业务概念：
1. **目录 (Directory)**: 顶层环境划分（例如：开发环境、预发环境、生产通道）。
2. **分组 (Group)**: 目录下属的模块包（例如：基础服务、数仓集群、网关路由），支持一键批量启用或禁用该分组。
3. **记录 (Record)**: 精确到每一行的 IP 与 Host 映射。

## 2. 核心特性
* **自动安全备份**: 每次应用 hosts 时，自动把当前系统 hosts 状态备份至 `C:\Users\<UserName>\.switch-host-go\backups`（Windows）或 `~/.switch-host-go/backups`（Unix），并依据设置的上限滚动清理。
* **快捷粘贴与空行清洗**: 支持直接在分组中粘贴标准 hosts 段落进行批量导入，并在工具底栏配有一键「清理空行」的异常数据清洗按钮。
* **多实例互斥**: 双平台（Unix Flock / Windows LockFileEx）内核级锁，确保多实例不发生资源争抢。
* **输入防抖刷盘**: 针对文字编辑专门增加了防抖机制（500ms 延迟写入），消除键盘打字过程中的磁盘 `fsync` 界面阻塞。
* **无控制台窗口**: 采用 `windowsgui` 编译链接，Windows 环境下运行彻底告别黑框。

## 3. 安装与运行
### 3.1 构建无控制台二进制 (Windows)
```bash
go build -ldflags="-H windowsgui" -o switch-host-go.exe
```
双击生成的 `switch-host-go.exe` 即可无感启动。

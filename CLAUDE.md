# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

switch-host-go 是一个跨平台系统 hosts 文件管理工具，使用 Go + Fyne GUI。用户通过分组(Group)/记录(Record)/条目(Entry)三级结构管理 hosts 映射，工具将其合并后写入系统 hosts 文件。

## Build & Test

```bash
# 构建
go build -o switch-host-go.exe .

# 运行（需要管理员权限，写系统 hosts 文件）
go run .

# 全量测试
go test ./...

# 单包测试
go test ./internal/model/
go test ./internal/hosts/
go test ./internal/store/
go test ./internal/lock/
go test ./internal/elevate/
go test ./internal/backup/

# 单个测试函数
go test ./internal/hosts/ -run TestParseLine

# 带详细输出
go test -v ./internal/hosts/ -run TestMerger
```

## Architecture

```
main.go                 启动入口：日志→提权→单实例锁→加载配置→启动 Fyne
internal/
  model/                纯值对象（Group/Record/Entry/Config/Data），无 I/O
  store/                JSON 持久化（config.json/data.json），原子写入+备份恢复
  hosts/                系统 hosts 文件操作：读取、校验、合并、写入
  ui/                   Fyne GUI 层，通过接口(DataStore/HostsApplier)与核心层解耦
  logx/                 slog 封装，强制 context 传递链路日志
  lock/                 单实例锁（文件锁+PID），支持残留检测与接管
  elevate/              跨平台提权（Windows runas / macOS/Linux pkexec+sudo）
  backup/               hosts 备份管理，按时间戳滚动清理
```

## Core Data Flow

```
用户编辑 → model.Data (Group→Record→Entry) → store.Save (原子写 data.json)
         → hosts.Merger.Merge (三级启用过滤+合并+冲突检测)
         → hosts.Writer.Apply (标记区域替换→原子写系统 hosts)
```

## Key Design Decisions

- **三级启用**：`group.enabled AND record.enabled AND entry.enabled` 三级全为 true 才生效（`model.Group.EffectiveEntries`）
- **合并策略**：按 Group.SortOrder 追加，同域名后者覆盖（记录 Conflict），同域名同 IP 去重
- **原子写入**：所有文件写入使用 tmp→fsync→rename 模式，保证崩溃不损坏
- **标记区域**：hosts 文件中用 `# === switch-host-go START/END ===` 标记工具管理的区域，只替换该区域内容
- **数据目录**：`~/.switch-host-go/`，存放 config.json、data.json、data.json.bak、app.lock、backups/

## Platform-Specific Files

platform 相关代码使用 `_windows.go` / `_unix.go` / `_darwin.go` 后缀：
- `internal/hosts/platform_windows.go` / `platform_unix.go`：hosts 文件默认路径、rename 覆盖
- `internal/elevate/elevate_windows.go` / `elevate_unix.go` / `elevate_darwin.go`：提权实现
- `internal/lock/lock_windows.go` / `lock_unix.go`：OS 文件锁

## Conventions

- 日志必须通过 `logx.L(ctx)` 获取，错误用 `logx.ErrAttr(err)` 统一字段
- 配置缺失/损坏静默用默认值，不阻断启动
- UI 层通过 `DataStore` 和 `HostsApplier` 接口与核心层交互，核心层可脱离 GUI 单测

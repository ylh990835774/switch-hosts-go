// Package backup 在写入系统 hosts 前自动备份，并按上限滚动清理。
// 设计 §3.2 F8、§6.2（写入前自动备份）。
package backup

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"switch-host-go/internal/logx"
)

// Manager 负责备份文件的创建与滚动清理。
type Manager struct {
	dir string
}

// NewManager 在 dataDir/backups 下创建备份管理器。
func NewManager(dataDir string) (*Manager, error) {
	dir := filepath.Join(dataDir, "backups")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create backups dir: %w", err)
	}
	return &Manager{dir: dir}, nil
}

// Dir 返回备份目录绝对路径。
func (m *Manager) Dir() string { return m.dir }

// Backup 把当前 hosts 文件复制到 backups/<timestamp>.hosts，并按 max 滚动清理。
// max<=0 时不清理（设计 §3.3：max_backups 默认 50）。
func (m *Manager) Backup(ctx context.Context, hostPath string, max int) (string, error) {
	logx.L(ctx).Info("start backup hosts", "src", hostPath, "max", max)
	raw, err := os.ReadFile(hostPath)
	if err != nil {
		logx.L(ctx).Error("read source hosts failed", logx.ErrAttr(err))
		return "", fmt.Errorf("read hosts for backup: %w", err)
	}
	// 备份文件名使用 UTC 时间戳，便于排序和清理。
	name := time.Now().UTC().Format("2006-01-02T15-04-05") + ".hosts"
	dst := filepath.Join(m.dir, name)
	if err := os.WriteFile(dst, raw, 0o600); err != nil {
		logx.L(ctx).Error("write backup failed", logx.ErrAttr(err))
		return "", fmt.Errorf("write backup: %w", err)
	}
	// 备份成功后滚动清理，保留最新的 max 个。
	if max > 0 {
		if err := m.Clean(ctx, max); err != nil {
			logx.L(ctx).Warn("clean after backup failed (non-fatal)", logx.ErrAttr(err))
		}
	}
	logx.L(ctx).Info("backup done", "dst", dst, "bytes", len(raw))
	return dst, nil
}

// Clean 保留最新的 max 个备份，删除其余（按文件名时间降序）。
func (m *Manager) Clean(ctx context.Context, max int) error {
	logx.L(ctx).Debug("call Clean", "max", max)
	entries, err := os.ReadDir(m.dir)
	if err != nil {
		return err
	}
	// 收集所有 .hosts 备份文件。
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".hosts") {
			names = append(names, e.Name())
		}
	}
	// 降序排列：最新的在前（文件名含时间戳，字典序即时间序）。
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	// 删除超出 max 的旧备份。
	for i := max; i < len(names); i++ {
		p := filepath.Join(m.dir, names[i])
		if err := os.Remove(p); err != nil {
			logx.L(ctx).Warn("remove old backup failed", logx.ErrAttr(err), "file", names[i])
		}
	}
	return nil
}

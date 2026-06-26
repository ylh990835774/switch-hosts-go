package hosts

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"switch-host-go/internal/backup"
	"switch-host-go/internal/logx"
	"switch-host-go/internal/model"
)

// startLine / endLine 是标记区域边界（设计 §3.2 F3）。
// prefix 可自定义（config.marker_prefix），默认 switch-host-go。
func marker(prefix string) (start, end string) {
	return "# === " + prefix + " START ===", "# === " + prefix + " END ==="
}

// defaultLocalhost 是 hosts 不存在时写入的默认内容（设计 §6.2）。
const defaultLocalhost = "127.0.0.1 localhost\n::1 localhost\n"

// Writer 把合并结果写入系统 hosts 文件，仅替换标记区域。
type Writer struct {
	path       string
	bm         *backup.Manager
	autoBackup bool
	maxBackups int
}

// NewWriter 构造写入器。path 为空则用 DefaultHostsPath。
func NewWriter(path string) *Writer {
	if path == "" {
		path = DefaultHostsPath()
	}
	return &Writer{path: path}
}

// SetBackup 关联备份管理器和配置。
func (w *Writer) SetBackup(bm *backup.Manager, autoBackup bool, maxBackups int) {
	w.bm = bm
	w.autoBackup = autoBackup
	w.maxBackups = maxBackups
}

// Path 返回系统 hosts 路径。
func (w *Writer) Path() string {
	return w.path
}

// RestoreBackup 安全恢复指定的备份文件到当前 hosts。
func (w *Writer) RestoreBackup(ctx context.Context, backupPath string) error {
	logx.L(ctx).Info("restoring hosts from backup", "src", backupPath, "dst", w.path)
	raw, err := os.ReadFile(backupPath)
	if err != nil {
		logx.L(ctx).Error("read backup for restore failed", logx.ErrAttr(err))
		return fmt.Errorf("read backup file: %w", err)
	}
	if err := writeHostsAtomic(w.path, string(raw)); err != nil {
		logx.L(ctx).Error("restore write hosts failed", logx.ErrAttr(err))
		return err
	}
	logx.L(ctx).Info("restore backup successful")
	return nil
}

// Apply 合并 data 并写入 hosts。markerPrefix 为标记前缀。
// 设计 §6.2：文件不存在则创建（含 localhost）；标记不存在则追加到末尾；
// 只替换标记区域内内容，保留区域外所有内容。
func (w *Writer) Apply(ctx context.Context, data model.Data, markerPrefix string) error {
	if markerPrefix == "" {
		markerPrefix = "switch-host-go"
	}
	logx.L(ctx).Info("start apply hosts", "path", w.path, "marker", markerPrefix, "groups", len(data.Groups))

	// 写入 hosts 前自动备份。
	if w.bm != nil && w.autoBackup {
		if _, err := w.bm.Backup(ctx, w.path, w.maxBackups); err != nil {
			logx.L(ctx).Warn("backup failed before apply (non-fatal)", logx.ErrAttr(err))
		}
	}

	merged := Merger{}.Merge(data)
	content := buildRegion(merged, markerPrefix)

	existing, err := os.ReadFile(w.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// 文件不存在：创建含 localhost + 标记区域（设计 §6.2）。
			logx.L(ctx).Info("hosts missing, creating with localhost + region")
			return writeHostsAtomic(w.path, defaultLocalhost+content)
		}
		logx.L(ctx).Error("read existing hosts failed", logx.ErrAttr(err))
		return fmt.Errorf("read hosts before apply: %w", err)
	}

	out, replaced := spliceRegion(string(existing), content, markerPrefix)
	if !replaced {
		// 标记不存在：追加到文件末尾（设计 §6.2）。
		logx.L(ctx).Info("marker region absent, appending")
		out = strings.TrimRight(string(existing), "\n") + "\n" + content
	}
	if err := writeHostsAtomic(w.path, out); err != nil {
		logx.L(ctx).Error("write hosts failed", logx.ErrAttr(err))
		return err
	}
	logx.L(ctx).Info("apply hosts done", "lines", len(merged.Lines), "conflicts", len(merged.Conflicts))
	return nil
}

// buildRegion 生成标记区域文本（含 START/END 与合并行）。
func buildRegion(m MergeResult, prefix string) string {
	start, end := marker(prefix)
	var b strings.Builder
	b.WriteString(start + "\n")
	var lastGroup, lastRecord string
	for _, ln := range m.Lines {
		if ln.Group != lastGroup || ln.Record != lastRecord {
			if b.Len() > len(start)+1 {
				b.WriteString("\n")
			}
			b.WriteString("# " + ln.Group + "/" + ln.Record + "\n")
			lastGroup = ln.Group
			lastRecord = ln.Record
		}
		b.WriteString(ln.IP + " " + ln.Host + "\n")
	}
	b.WriteString(end + "\n")
	return b.String()
}

// spliceRegion 在原文中替换 [start,end] 区间。replaced 表示是否找到并替换。
func spliceRegion(existing, region, prefix string) (string, bool) {
	start, end := marker(prefix)
	si := strings.Index(existing, start)
	ei := strings.Index(existing, end)
	if si < 0 || ei < 0 || ei < si {
		return existing, false
	}
	// 保留标记之后（含 end 行尾换行）的内容。
	after := existing[ei+len(end):]
	return existing[:si] + region + after, true
}

// writeHostsAtomic 原子写入 hosts（tmp→fsync→rename），保证权限 0644。
// Windows 上 rename 要求文件已关闭，故先 close 再 rename。
func writeHostsAtomic(path, content string) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("open hosts tmp: %w", err)
	}
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		return fmt.Errorf("write hosts tmp: %w", err)
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return fmt.Errorf("fsync hosts tmp: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close hosts tmp: %w", err)
	}
	if err := renameOverwrite(tmp, path); err != nil {
		removeFile(tmp)
		return writeHostsDirect(path, content)
	}
	return nil
}

// splitLines 按换行拆分，去掉尾随空串。
func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	parts := strings.Split(s, "\n")
	if n := len(parts); n > 0 && parts[n-1] == "" {
		parts = parts[:n-1]
	}
	return parts
}

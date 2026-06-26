package backup

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// TestManager_Backup_CopiesHosts 验证备份复制 hosts 文件内容。
// 设计 §6.2：写入 hosts 前自动备份。
func TestManager_Backup_CopiesHosts(t *testing.T) {
	m, err := NewManager(t.TempDir())
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	src := filepath.Join(t.TempDir(), "hosts")
	_ = os.WriteFile(src, []byte("1.1.1.1 a.com\n"), 0o644)

	dst, err := m.Backup(context.Background(), src, 50)
	if err != nil {
		t.Fatalf("Backup: %v", err)
	}
	got, _ := os.ReadFile(dst)
	if string(got) != "1.1.1.1 a.com\n" {
		t.Fatalf("backup content mismatch: %q", got)
	}
}

// TestManager_Clean_RollsOld 验证滚动清理保留最新的 max 个备份。
// 设计 §3.3：max_backups 默认 50，超出删除最旧。
func TestManager_Clean_RollsOld(t *testing.T) {
	dataDir := t.TempDir()
	m, _ := NewManager(dataDir)
	// 造 3 个备份（文件名按时间排序），写入到备份目录。
	for _, n := range []string{"2024-01-01T00-00-00.hosts", "2024-02-01T00-00-00.hosts", "2024-03-01T00-00-00.hosts"} {
		_ = os.WriteFile(filepath.Join(m.Dir(), n), []byte("x"), 0o644)
	}
	if err := m.Clean(context.Background(), 1); err != nil {
		t.Fatalf("Clean: %v", err)
	}
	// 仅保留最新的 2024-03。
	entries, _ := os.ReadDir(m.Dir())
	if len(entries) != 1 {
		t.Fatalf("expected 1 backup after clean, got %d", len(entries))
	}
}

// TestManager_Dir 验证备份目录路径。
func TestManager_Dir(t *testing.T) {
	dataDir := t.TempDir()
	m, err := NewManager(dataDir)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	expected := filepath.Join(dataDir, "backups")
	if m.Dir() != expected {
		t.Fatalf("Dir = %q, want %q", m.Dir(), expected)
	}
}

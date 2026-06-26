package store

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestDataDir_UnderSwitchHostGo 验证数据目录在 ~/.switch-host-go 下。
// 设计 §3.3：数据目录为用户主目录下的 .switch-host-go。
func TestDataDir_UnderSwitchHostGo(t *testing.T) {
	dir, err := DataDir()
	if err != nil {
		t.Fatalf("DataDir err: %v", err)
	}
	if !strings.HasSuffix(filepath.ToSlash(dir), "/.switch-host-go") {
		t.Fatalf("DataDir not under .switch-host-go: %q", dir)
	}
}

// TestEnsureDir_CreatesMissing 验证 EnsureDir 能创建缺失的目录。
// 设计 §4.2：目录权限 0700，仅当前用户可访问。
func TestEnsureDir_CreatesMissing(t *testing.T) {
	tmp := t.TempDir()
	target := filepath.Join(tmp, "a", "b")
	if err := EnsureDir(target); err != nil {
		t.Fatalf("EnsureDir: %v", err)
	}
	// 再调一次应幂等
	if err := EnsureDir(target); err != nil {
		t.Fatalf("EnsureDir idempotent: %v", err)
	}
}

// TestFilePath 验证 FilePath 拼接正确。
func TestFilePath(t *testing.T) {
	got := FilePath("/data", "file.json")
	want := filepath.Join("/data", "file.json")
	if got != want {
		t.Fatalf("FilePath = %q, want %q", got, want)
	}
}

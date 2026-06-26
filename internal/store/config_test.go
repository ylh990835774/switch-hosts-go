package store

import (
	"context"
	"os"
	"testing"

	"switch-host-go/internal/model"
)

// TestConfigStore_Load_MissingReturnsDefault 验证配置缺失时返回默认值。
// 设计 §10：静默（读配置失败用默认值）。
func TestConfigStore_Load_MissingReturnsDefault(t *testing.T) {
	s, _ := NewStore(t.TempDir())
	cfg, err := s.LoadConfig(context.Background())
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	def := model.DefaultConfig()
	if cfg.MaxBackups != def.MaxBackups || cfg.MarkerPrefix != def.MarkerPrefix {
		t.Fatalf("expected defaults, got %+v", cfg)
	}
}

// TestConfigStore_SaveLoad_RoundTrip 验证保存后能正确加载。
func TestConfigStore_SaveLoad_RoundTrip(t *testing.T) {
	s, _ := NewStore(t.TempDir())
	cfg := model.DefaultConfig()
	cfg.LastActiveGroup = "g-1"
	if err := s.SaveConfig(context.Background(), cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	got, err := s.LoadConfig(context.Background())
	if err != nil || got.LastActiveGroup != "g-1" {
		t.Fatalf("roundtrip failed: %+v %v", got, err)
	}
}

// TestConfigStore_Load_CorruptedReturnsDefault 验证配置损坏时返回默认值。
func TestConfigStore_Load_CorruptedReturnsDefault(t *testing.T) {
	dir := t.TempDir()
	s, _ := NewStore(dir)
	// 写入损坏的 JSON
	if err := os.WriteFile(FilePath(dir, "config.json"), []byte("{bad json"), 0o600); err != nil {
		t.Fatalf("write corrupt: %v", err)
	}
	cfg, err := s.LoadConfig(context.Background())
	if err != nil {
		t.Fatalf("LoadConfig should not error on corrupt: %v", err)
	}
	def := model.DefaultConfig()
	if cfg.MaxBackups != def.MaxBackups {
		t.Fatalf("expected defaults on corrupt, got %+v", cfg)
	}
}

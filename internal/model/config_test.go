package model

import "testing"

// TestDefaultConfig 验证 DefaultConfig 返回设计 §3.3 的默认值。
func TestDefaultConfig(t *testing.T) {
	c := DefaultConfig()
	if c.Version != 1 {
		t.Fatalf("Version = %d, want 1", c.Version)
	}
	if !c.AutoBackup {
		t.Fatal("AutoBackup should default true")
	}
	if c.MaxBackups != 50 {
		t.Fatalf("MaxBackups = %d, want 50", c.MaxBackups)
	}
	if c.MarkerPrefix != "switch-host-go" {
		t.Fatalf("MarkerPrefix = %q, want %q", c.MarkerPrefix, "switch-host-go")
	}
	if !c.TrayEnabled {
		t.Fatal("TrayEnabled should default true")
	}
	if !c.CloseToTray {
		t.Fatal("CloseToTray should default true")
	}
	if c.Window.Width != 1200 || c.Window.Height != 800 {
		t.Fatalf("Window size = %dx%d, want 1200x800", c.Window.Width, c.Window.Height)
	}
}

// TestDefaultConfig_WindowXY 验证窗口位置默认为 nil（系统默认）。
func TestDefaultConfig_WindowXY(t *testing.T) {
	c := DefaultConfig()
	if c.Window.X != nil || c.Window.Y != nil {
		t.Fatal("Window X/Y should default nil (system default)")
	}
}

// TestNewData 验证 NewData 创建空的 Data 结构。
func TestNewData(t *testing.T) {
	d := NewData()
	if d.Version != 1 {
		t.Fatalf("Version = %d, want 1", d.Version)
	}
	if d.Groups == nil || len(d.Groups) != 0 {
		t.Fatalf("Groups should be empty slice, got %v", d.Groups)
	}
}

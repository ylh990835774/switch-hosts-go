package model

import "testing"

// TestEntry_Enabled_TrueByConstructor 验证 NewEntry 默认启用。
// 设计 §6.3：Entry 级别默认启用，真正生效还需 group && record 启用。
func TestEntry_Enabled_TrueByConstructor(t *testing.T) {
	e := NewEntry("1.2.3.4", "a.com", "")
	if !e.Enabled {
		t.Fatal("NewEntry should default Enabled=true")
	}
}

// TestNewEntry_Fields 验证构造函数正确赋值所有字段。
func TestNewEntry_Fields(t *testing.T) {
	e := NewEntry("10.0.0.1", "example.com", "test comment")
	if e.IP != "10.0.0.1" {
		t.Fatalf("IP = %q, want %q", e.IP, "10.0.0.1")
	}
	if e.Host != "example.com" {
		t.Fatalf("Host = %q, want %q", e.Host, "example.com")
	}
	if e.Comment != "test comment" {
		t.Fatalf("Comment = %q, want %q", e.Comment, "test comment")
	}
	if !e.Enabled {
		t.Fatal("Enabled should be true")
	}
}

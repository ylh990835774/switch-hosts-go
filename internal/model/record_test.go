package model

import "testing"

// TestNewRecord_Defaults 验证 NewRecord 的默认值。
// 业务语义：新建记录默认启用，有唯一 ID 和时间戳。
func TestNewRecord_Defaults(t *testing.T) {
	r := NewRecord("test-record")
	if r.ID == "" {
		t.Fatal("NewRecord should generate UUID")
	}
	if r.Name != "test-record" {
		t.Fatalf("Name = %q, want %q", r.Name, "test-record")
	}
	if !r.Enabled {
		t.Fatal("NewRecord should default Enabled=true")
	}
	if r.Entries == nil || len(r.Entries) != 0 {
		t.Fatalf("Entries should be empty slice, got %v", r.Entries)
	}
	if r.CreatedAt.IsZero() || r.UpdatedAt.IsZero() {
		t.Fatal("CreatedAt/UpdatedAt should be set")
	}
}

// TestRecord_Touch 验证 Touch 更新 UpdatedAt（允许同精度内相等）。
func TestRecord_Touch(t *testing.T) {
	r := NewRecord("before")
	before := r.UpdatedAt
	r.Touch()
	if r.UpdatedAt.Before(before) {
		t.Fatal("Touch should not regress UpdatedAt")
	}
}

// TestRecord_FindEntry 验证按域名查找 Entry。
// 业务语义：同域名后者覆盖（冲突），FindEntry 返回首次匹配。
func TestRecord_FindEntry(t *testing.T) {
	r := Record{Entries: []Entry{
		{IP: "1.1.1.1", Host: "x.com", Enabled: true},
		{IP: "2.2.2.2", Host: "y.com", Enabled: true},
	}}

	// 查找存在的域名
	got := r.FindEntry("x.com")
	if got == nil || got.IP != "1.1.1.1" {
		t.Fatalf("FindEntry(x.com) = %+v, want IP=1.1.1.1", got)
	}

	// 查找不存在的域名应返回 nil
	if r.FindEntry("nope.com") != nil {
		t.Fatal("FindEntry should return nil when absent")
	}
}

// TestRecord_FindEntry_EmptyEntries 验证空 Entries 切片的行为。
func TestRecord_FindEntry_EmptyEntries(t *testing.T) {
	r := Record{Entries: []Entry{}}
	if r.FindEntry("any.com") != nil {
		t.Fatal("FindEntry on empty entries should return nil")
	}
}

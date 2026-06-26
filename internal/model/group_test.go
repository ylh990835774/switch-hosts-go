package model

import "testing"

// TestNewGroup_Defaults 验证 NewGroup 的默认值。
// 业务语义：新建目录默认启用，有唯一 ID 和空 Records 切片。
func TestNewGroup_Defaults(t *testing.T) {
	g := NewGroup("dev")
	if g.ID == "" {
		t.Fatal("NewGroup should generate UUID")
	}
	if g.Name != "dev" {
		t.Fatalf("Name = %q, want %q", g.Name, "dev")
	}
	if !g.Enabled {
		t.Fatal("NewGroup should default Enabled=true")
	}
	if g.Records == nil || len(g.Records) != 0 {
		t.Fatalf("Records should be empty slice, got %v", g.Records)
	}
}

// TestGroup_AddRecord 验证 AddRecord 追加记录。
func TestGroup_AddRecord(t *testing.T) {
	g := NewGroup("dev")
	r := NewRecord("svc")
	g.AddRecord(r)

	if len(g.Records) != 1 {
		t.Fatalf("Records len = %d, want 1", len(g.Records))
	}
	if g.Records[0].ID == "" {
		t.Fatal("AddRecord should preserve record ID")
	}
}

// TestGroup_AddRecord_Multiple 验证多次追加保持顺序。
func TestGroup_AddRecord_Multiple(t *testing.T) {
	g := NewGroup("dev")
	g.AddRecord(NewRecord("first"))
	g.AddRecord(NewRecord("second"))

	if len(g.Records) != 2 {
		t.Fatalf("Records len = %d, want 2", len(g.Records))
	}
	if g.Records[0].Name != "first" || g.Records[1].Name != "second" {
		t.Fatalf("Records order wrong: %v", g.Records)
	}
}

// TestGroup_EffectiveEntries_GroupDisabled 验证目录禁用时无生效条目。
// 设计 §6.3：group.enabled=false 时其下所有 Record 不生效。
func TestGroup_EffectiveEntries_GroupDisabled(t *testing.T) {
	g := NewGroup("dev")
	g.Enabled = false
	g.AddRecord(NewRecord("r1"))

	entries := g.EffectiveEntries()
	if entries != nil {
		t.Fatalf("disabled group should return nil, got %v", entries)
	}
}

// TestGroup_EffectiveEntries_RecordDisabled 验证记录禁用时其条目不生效。
func TestGroup_EffectiveEntries_RecordDisabled(t *testing.T) {
	g := NewGroup("dev")
	r := NewRecord("r1")
	r.Entries = []Entry{NewEntry("1.1.1.1", "a.com", "")}
	r.Enabled = false
	g.AddRecord(r)

	entries := g.EffectiveEntries()
	if len(entries) != 0 {
		t.Fatalf("disabled record entries should not appear, got %v", entries)
	}
}

// TestGroup_EffectiveEntries_EntryDisabled 验证条目禁用时不生效。
func TestGroup_EffectiveEntries_EntryDisabled(t *testing.T) {
	g := NewGroup("dev")
	r := NewRecord("r1")
	e := NewEntry("1.1.1.1", "a.com", "")
	e.Enabled = false
	r.Entries = []Entry{e}
	g.AddRecord(r)

	entries := g.EffectiveEntries()
	if len(entries) != 0 {
		t.Fatalf("disabled entry should not appear, got %v", entries)
	}
}

// TestGroup_EffectiveEntries_AllEnabled 验证全部启用时返回所有条目。
// 设计 §6.3 有效启用公式：group.enabled AND record.enabled AND entry.enabled。
func TestGroup_EffectiveEntries_AllEnabled(t *testing.T) {
	g := NewGroup("dev")
	r1 := NewRecord("r1")
	r1.Entries = []Entry{NewEntry("1.1.1.1", "a.com", "")}
	r2 := NewRecord("r2")
	r2.Entries = []Entry{NewEntry("2.2.2.2", "b.com", "")}
	g.AddRecord(r1)
	g.AddRecord(r2)

	entries := g.EffectiveEntries()
	if len(entries) != 2 {
		t.Fatalf("EffectiveEntries len = %d, want 2", len(entries))
	}
}

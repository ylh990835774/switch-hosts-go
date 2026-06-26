package hosts

import "testing"

// TestDiff_NoChange 验证无差异时返回空结果。
func TestDiff_NoChange(t *testing.T) {
	a := []string{"1.1.1.1 a.com", "2.2.2.2 b.com"}
	hunks := Diff(nil, a, a)
	if len(hunks) != 0 {
		t.Fatalf("expected no hunks, got %d", len(hunks))
	}
}

// TestDiff_AddedRemoved 验证增删检测。
func TestDiff_AddedRemoved(t *testing.T) {
	old := []string{"1.1.1.1 a.com"}
	new := []string{"1.1.1.1 a.com", "2.2.2.2 b.com"}
	hunks := Diff(nil, old, new)
	if len(hunks) == 0 {
		t.Fatal("expected hunks for added line")
	}
	// 应该检测到 b.com 被添加
	found := false
	for _, h := range hunks {
		if h.Type == "added" && h.Line == "2.2.2.2 b.com" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected added hunk for b.com, got %v", hunks)
	}
}

// TestDiff_OnlyRemoved 验证只删除的情况。
func TestDiff_OnlyRemoved(t *testing.T) {
	old := []string{"1.1.1.1 a.com", "2.2.2.2 b.com"}
	new := []string{"1.1.1.1 a.com"}
	hunks := Diff(nil, old, new)
	found := false
	for _, h := range hunks {
		if h.Type == "removed" && h.Line == "2.2.2.2 b.com" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected removed hunk for b.com, got %v", hunks)
	}
}

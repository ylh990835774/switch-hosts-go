package elevate

import "testing"

// TestIsElevated_ReturnsBool 验证 IsElevated 不 panic 且有返回。
// 不关心 true/false（取决于测试运行身份）。
func TestIsElevated_ReturnsBool(t *testing.T) {
	_ = IsElevated()
}

// TestBuildRelaunchArgs_AppendsMarker 验证构造重启参数包含提权标记。
// 设计 §6.5：markerRelaunched 避免无限重启循环。
func TestBuildRelaunchArgs_AppendsMarker(t *testing.T) {
	got := BuildRelaunchArgs([]string{"prog"})
	// 应包含标记，避免无限重启循环。
	if len(got) == 0 || got[len(got)-1] != markerRelaunched {
		t.Fatalf("relaunch args missing marker: %v", got)
	}
}

// TestBuildRelaunchArgs_PreservesOriginal 验证保留原始参数。
func TestBuildRelaunchArgs_PreservesOriginal(t *testing.T) {
	got := BuildRelaunchArgs([]string{"prog", "--flag"})
	if len(got) != 3 {
		t.Fatalf("expected 3 args, got %d: %v", len(got), got)
	}
	if got[0] != "prog" || got[1] != "--flag" {
		t.Fatalf("original args not preserved: %v", got)
	}
}

// TestAlreadyRelaunched 验证检测提权标记。
func TestAlreadyRelaunched(t *testing.T) {
	if alreadyRelaunched([]string{"prog", markerRelaunched}) != true {
		t.Fatal("should detect marker")
	}
	if alreadyRelaunched([]string{"prog"}) != false {
		t.Fatal("should not detect absent marker")
	}
}

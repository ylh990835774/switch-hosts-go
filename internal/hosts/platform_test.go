package hosts

import (
	"runtime"
	"strings"
	"testing"
)

// TestDefaultHostsPath 验证平台默认 hosts 路径。
// 设计 §7.1：Windows 用 %SystemRoot%\System32\drivers\etc\hosts。
// 设计 §7.2、§7.3：macOS/Linux 用 /etc/hosts。
func TestDefaultHostsPath(t *testing.T) {
	p := DefaultHostsPath()
	switch runtime.GOOS {
	case "windows":
		if !strings.HasSuffix(strings.ToLower(p), `system32\drivers\etc\hosts`) {
			t.Fatalf("bad windows path: %q", p)
		}
	default:
		if p != "/etc/hosts" {
			t.Fatalf("bad unix path: %q", p)
		}
	}
}

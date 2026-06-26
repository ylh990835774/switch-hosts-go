//go:build windows

package hosts

import "os"

// DefaultHostsPath 返回 Windows 系统 hosts 路径。
// 设计 §7.1：C:\Windows\System32\drivers\etc\hosts（跟随 %SystemRoot%）。
func DefaultHostsPath() string {
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows`
	}
	return root + `\System32\drivers\etc\hosts`
}

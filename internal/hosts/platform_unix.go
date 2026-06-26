//go:build !windows

package hosts

// DefaultHostsPath 返回 macOS/Linux 的 hosts 路径（设计 §7.2、§7.3）。
func DefaultHostsPath() string { return "/etc/hosts" }

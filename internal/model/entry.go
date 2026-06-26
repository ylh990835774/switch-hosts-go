// Package model 定义 switch-host-go 的核心数据模型。
// 这些是纯值对象：无 I/O、无副作用，可被任意层安全引用与完整单测。
package model

// Entry 是一条 hosts 条目（一个 IP 对应一个域名）。
// enabled=false 时该条目不写入系统 hosts 文件。
// 生效公式：group.enabled AND record.enabled AND entry.enabled（设计 §6.3）。
type Entry struct {
	// IP 是目标 IP 地址（IPv4 或 IPv6）。
	IP string `json:"ip"`
	// Host 是域名（如 example.com）。
	Host string `json:"host"`
	// Enabled 控制该条目是否参与合并。默认 true（由 NewEntry 保证）。
	Enabled bool `json:"enabled"`
	// Comment 是用户备注，不写入 hosts 文件。
	Comment string `json:"comment"`
}

// NewEntry 创建一条默认启用的 Entry。
// 为什么不用零值：Go 的 bool 零值是 false，零值 Entry 会被误判为禁用。
func NewEntry(ip, host, comment string) Entry {
	return Entry{IP: ip, Host: host, Enabled: true, Comment: comment}
}

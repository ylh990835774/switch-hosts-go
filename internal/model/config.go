package model

// WindowConfig 记忆主窗口位置与尺寸。
// X/Y 为 nil 时表示使用系统默认位置。
type WindowConfig struct {
	Width  int `json:"width"`
	Height int `json:"height"`
	X      *int `json:"x"`
	Y      *int `json:"y"`
}

// Config 是全局配置（config.json 对应的根结构）。
// 所有字段零值应被 DefaultConfig 覆盖，避免用户首次启动时行为异常。
type Config struct {
	// Version 是配置文件格式版本号，用于未来迁移。
	Version int `json:"version"`
	// LastActiveGroup 记录上次激活的目录 ID，用于恢复上次状态。
	LastActiveGroup string `json:"last_active_group"`
	// Window 记忆窗口位置与尺寸。
	Window WindowConfig `json:"window"`
	// TrayEnabled 是否启用系统托盘。
	TrayEnabled bool `json:"tray_enabled"`
	// CloseToTray 关闭窗口时是否最小化到托盘而非退出。
	CloseToTray bool `json:"close_to_tray"`
	// AutoBackup 是否在写入 hosts 前自动备份。
	AutoBackup bool `json:"auto_backup"`
	// MaxBackups 是最大备份数量，超出时滚动清理最旧的。
	MaxBackups int `json:"max_backups"`
	// AutoStart 是否开机自启（V1.0 实现，MVP 阶段占位）。
	AutoStart bool `json:"auto_start"`
	// MinimizeOnStart 启动时是否最小化到托盘。
	MinimizeOnStart bool `json:"minimize_on_start"`
	// HostsPath 是系统 hosts 文件路径，空字符串表示使用平台默认路径。
	HostsPath string `json:"hosts_path"`
	// MarkerPrefix 是标记区域的前缀，用于在 hosts 文件中标识本工具写入的区域。
	MarkerPrefix string `json:"marker_prefix"`
}

// DefaultConfig 返回符合设计 §3.3 的默认全局配置。
func DefaultConfig() Config {
	return Config{
		Version:         1,
		Window:          WindowConfig{Width: 1200, Height: 800, X: nil, Y: nil},
		TrayEnabled:     true,
		CloseToTray:     true,
		AutoBackup:      true,
		MaxBackups:      50,
		AutoStart:       true,
		MinimizeOnStart: true,
		MarkerPrefix:    "switch-host-go",
	}
}

// Data 是 data.json 的根结构：包含所有目录与记录。
type Data struct {
	// Version 是数据文件格式版本号，用于未来迁移。
	Version int `json:"version"`
	// Groups 是所有目录的列表，按 SortOrder 排序。
	Groups []Group `json:"groups"`
}

// NewData 创建带空 Groups 切片的 Data（Version=1）。
func NewData() Data {
	return Data{Version: 1, Groups: []Group{}}
}

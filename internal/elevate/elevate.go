// Package elevate 处理写系统 hosts 所需的整进程权限提升。
// 设计 §4.2、§6.5：
//   - Windows：非管理员则 ShellExecute runas 重启整进程
//   - macOS：pkexec 或 osascript，fallback sudo
//   - Linux：优先 pkexec，fallback sudo
package elevate

import "context"

// markerRelaunched 是注入到重新启动进程的标记参数，用于避免无限提权循环。
// 若 argv 已含此标记，说明本次进程本身就是提权后的，不再二次提权。
const markerRelaunched = "--elevated"

// EnsureElevated 检查提权状态：已提权则返回 (true,nil)；
// 未提权则尝试 RelaunchElevated 并返回 (false, err)（调用方应随后退出当前进程）。
func EnsureElevated(ctx context.Context, argv []string) (bool, error) {
	// 已经是提权后的进程，无需再次提权
	if alreadyRelaunched(argv) {
		return true, nil
	}
	// 检查当前进程是否已具有管理员权限
	if IsElevated() {
		return true, nil
	}
	// 未提权：尝试重启为管理员
	if err := RelaunchElevated(ctx, argv); err != nil {
		return false, err
	}
	return false, nil
}

// alreadyRelaunched 判断 argv 是否已含提权标记。
func alreadyRelaunched(argv []string) bool {
	for _, a := range argv {
		if a == markerRelaunched {
			return true
		}
	}
	return false
}

// BuildRelaunchArgs 构造重新启动时的参数列表，追加提权标记。
func BuildRelaunchArgs(argv []string) []string {
	out := make([]string, 0, len(argv)+1)
	out = append(out, argv...)
	out = append(out, markerRelaunched)
	return out
}

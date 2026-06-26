//go:build darwin

package elevate

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"switch-host-go/internal/logx"
)

// IsElevated：macOS 上以 euid==0 判断是否 root。
func IsElevated() bool { return os.Geteuid() == 0 }

// RelaunchElevated 用 osascript 弹出授权对话框重启（设计 §6.5）。
// 失败回退提示用户用 sudo 手动运行。
func RelaunchElevated(ctx context.Context, argv []string) error {
	logx.L(ctx).Info("start relaunch elevated (osascript)", "args", argv)
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	var rawArgs []string
	if len(argv) > 1 {
		rawArgs = argv[1:]
	}
	args := BuildRelaunchArgs(rawArgs)

	var parts []string
	for _, arg := range args {
		escaped := strings.ReplaceAll(arg, `"`, `\"`)
		parts = append(parts, `"`+escaped+`"`)
	}
	// osascript 触发图形授权框执行命令，并用双引号包裹 exe 路径及参数以支持空格。
	script := fmt.Sprintf(`do shell script "\"%s\" %s" with administrator privileges`, exe, strings.Join(parts, " "))
	cmd := exec.Command("osascript", "-e", script)
	if err := cmd.Start(); err != nil {
		logx.L(ctx).Error("osascript start failed", logx.ErrAttr(err))
		return fmt.Errorf("osascript failed, try running with sudo: %w", err)
	}
	logx.L(ctx).Info("relaunch elevated dispatched (osascript)")
	return nil
}

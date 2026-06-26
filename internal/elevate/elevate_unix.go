//go:build linux

package elevate

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"switch-host-go/internal/logx"
)

// IsElevated：Linux 上以 euid==0 判断。
func IsElevated() bool { return os.Geteuid() == 0 }

// RelaunchElevated 优先用 pkexec（PolicyKit 图形授权），缺失则回退 sudo（设计 §6.5）。
func RelaunchElevated(ctx context.Context, argv []string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	var rawArgs []string
	if len(argv) > 1 {
		rawArgs = argv[1:]
	}
	args := BuildRelaunchArgs(rawArgs)
	// 优先使用 pkexec（图形授权对话框）
	if path, err := exec.LookPath("pkexec"); err == nil {
		logx.L(ctx).Info("start relaunch elevated (pkexec)")
		cmd := exec.Command(path, append([]string{exe}, args...)...)
		if err := cmd.Start(); err != nil {
			logx.L(ctx).Error("pkexec start failed", logx.ErrAttr(err))
			return err
		}
		return nil
	}
	// pkexec 不可用，回退 sudo（需要终端）
	logx.L(ctx).Warn("pkexec not found, falling back to sudo")
	cmd := exec.Command("sudo", append([]string{exe}, args...)...)
	if err := cmd.Start(); err != nil {
		logx.L(ctx).Error("sudo fallback failed", logx.ErrAttr(err))
		return fmt.Errorf("no pkexec/sudo available: %w", err)
	}
	return nil
}

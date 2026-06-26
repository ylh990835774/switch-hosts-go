//go:build windows

package elevate

import (
	"context"
	"os"
	"strings"

	"golang.org/x/sys/windows"
	"switch-host-go/internal/logx"
)

// IsElevated 通过检查当前进程 token 是否属于管理员组判断提权状态。
func IsElevated() bool {
	var token windows.Token
	// OpenProcessToken 失败一般意味着无法判断，按非提权处理。
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY, &token); err != nil {
		return false
	}
	defer token.Close()
	return token.IsElevated()
}

// RelaunchElevated 用 ShellExecute "runas" 以管理员身份重启当前程序。
// 成功后调用方应 os.Exit（当前非提权进程不再继续）。
func RelaunchElevated(ctx context.Context, argv []string) error {
	logx.L(ctx).Info("start relaunch elevated (runas)", "args", argv)
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	args := BuildRelaunchArgs(argv)
	// ShellExecuteW：verb=runas 触发 UAC 提权弹窗。
	verb, _ := windows.UTF16PtrFromString("runas")
	file, _ := windows.UTF16PtrFromString(exe)
	params, _ := windows.UTF16PtrFromString(strings.Join(args, " "))
	cwd, _ := windows.UTF16PtrFromString("")
	// SW_SHOWNORMAL=1。
	if err := windows.ShellExecute(0, verb, file, params, cwd, 1); err != nil {
		logx.L(ctx).Error("ShellExecute runas failed", logx.ErrAttr(err))
		return err
	}
	logx.L(ctx).Info("relaunch elevated dispatched")
	return nil
}

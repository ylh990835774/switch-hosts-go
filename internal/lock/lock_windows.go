//go:build windows

package lock

import (
	"os"
	"syscall"
)

// Windows 上使用 PID 文件检测多实例（无 flock）。
// 设计 §6.4：PID 文件 + 存活检测即可满足需求。

var (
	modKernel32     = syscall.NewLazyDLL("kernel32.dll")
	procOpenProcess = modKernel32.NewProc("OpenProcess")
	procCloseHandle = modKernel32.NewProc("CloseHandle")
)

// acquireOSLock 在 Windows 下创建锁文件（空文件即可，PID 写入由 Acquire 负责）。
func acquireOSLock(path string) error {
	// 确保文件存在。
	if _, err := os.Stat(path); os.IsNotExist(err) {
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		f.Close()
	}
	return nil
}

// releaseOSLock 在 Windows 下无需特殊操作（PID 文件删除由 Release 负责）。
func releaseOSLock(path string) {}

// pidAlive 检查进程是否存活（Windows 专用）。
// Windows 上 os.FindProcess 总是成功，需用 OpenProcess 验证。
func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	// PROCESS_QUERY_LIMITED_INFORMATION = 0x1000
	h, _, _ := procOpenProcess.Call(0x1000, 0, uintptr(pid))
	if h == 0 {
		return false
	}
	_, _, _ = procCloseHandle.Call(h)
	return true
}

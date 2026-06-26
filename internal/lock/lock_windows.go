//go:build windows

package lock

import (
	"os"
	"syscall"

	"golang.org/x/sys/windows"
)

type lockFD struct{ f *os.File }

var held = map[string]*lockFD{}

var (
	modKernel32     = syscall.NewLazyDLL("kernel32.dll")
	procOpenProcess = modKernel32.NewProc("OpenProcess")
	procCloseHandle = modKernel32.NewProc("CloseHandle")
)

// acquireOSLock 在 Windows 下使用 LockFileEx 进行非阻塞独占锁定。
func acquireOSLock(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	// LOCKFILE_EXCLUSIVE_LOCK = 2
	// LOCKFILE_FAIL_IMMEDIATELY = 1
	var ol windows.Overlapped
	if err := windows.LockFileEx(windows.Handle(f.Fd()), 2|1, 0, 1, 0, &ol); err != nil {
		f.Close()
		return err
	}
	held[path] = &lockFD{f: f}
	return nil
}

// releaseOSLock 关闭句柄并释放 Windows 文件锁。
func releaseOSLock(path string) {
	if h, ok := held[path]; ok {
		var ol windows.Overlapped
		_ = windows.UnlockFileEx(windows.Handle(h.f.Fd()), 0, 1, 0, &ol)
		_ = h.f.Close()
		delete(held, path)
	}
}

// pidAlive 检查进程是否存活（Windows 专用）。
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

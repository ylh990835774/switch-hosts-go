//go:build !windows

package lock

import (
	"os"
	"syscall"
)

// fd 表持有已上锁的文件描述符，Release 时关闭即解锁。
type lockFD struct{ f *os.File }

var held = map[string]*lockFD{}

// acquireOSLock 在 Unix 下用 flock(LOCK_EX|LOCK_NB) 独占锁定。
// 非阻塞：拿不到立即返回错误（设计 §6.4 多实例提示退出）。
func acquireOSLock(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return err
	}
	held[path] = &lockFD{f: f}
	return nil
}

// releaseOSLock 关闭文件描述符，内核自动释放 flock。
func releaseOSLock(path string) {
	if h, ok := held[path]; ok {
		_ = h.f.Close()
		delete(held, path)
	}
}

// pidAlive 检查进程是否存活（Unix 专用）。
// signal 0 = 探活，不实际发信号。
func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return p.Signal(syscall.Signal(0)) == nil
}

// Package lock 提供多实例防护。设计 §6.4：
// 用文件锁 + PID 文件，进程被 kill -9 时启动检测 PID 是否存活，
// 残留但 PID 已死则允许接管。
package lock

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"switch-host-go/internal/logx"
)

// Lock 是已获取的锁句柄，Release 后释放（供第二个实例获取）。
type Lock interface {
	Release() error
}

// pidFileName 是锁/PID 文件名（设计 §3.3：app.lock）。
const pidFileName = "app.lock"

// Acquire 尝试获取 dir 下的单实例锁。
// 已被存活进程占用时返回错误（调用方应提示用户退出已有实例）。
func Acquire(ctx context.Context, dir string) (Lock, error) {
	logx.L(ctx).Debug("call lock.Acquire", "dir", dir)
	path := filepath.Join(dir, pidFileName)
	if err := acquireOSLock(path); err != nil {
		// OS 锁失败：可能是残留。检测 PID 是否存活（设计 §6.4）。
		pid := readPID(path)
		if pidAlive(pid) {
			logx.L(ctx).Warn("another live instance holds the lock", "pid", pid)
			return nil, fmt.Errorf("another instance is running (pid=%d): %w", pid, err)
		}
		logx.L(ctx).Info("stale lock detected, taking over", "pid", pid)
		_ = os.Remove(path)
		if err := acquireOSLock(path); err != nil {
			logx.L(ctx).Error("acquire lock after cleanup failed", logx.ErrAttr(err))
			return nil, err
		}
	} else {
		// OS 锁成功：检查是否是同一进程重复获取。
		existingPID := readPID(path)
		if existingPID == os.Getpid() {
			return nil, fmt.Errorf("lock already acquired by this process (pid=%d)", existingPID)
		}
		if pidAlive(existingPID) {
			return nil, fmt.Errorf("another instance is running (pid=%d)", existingPID)
		}
	}
	// 写入当前 PID，供后续判断存活。
	_ = os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0o600)
	logx.L(ctx).Info("lock acquired", "path", path, "pid", os.Getpid())
	return &fileLock{path: path}, nil
}

// fileLock 是基于 OS 锁的通用实现。
type fileLock struct {
	path string
}

// Release 释放 OS 锁并删除 PID 文件。
// Windows 上文件句柄释放可能有延迟，重试删除。
func (f *fileLock) Release() error {
	releaseOSLock(f.path)
	// 尝试删除，忽略不存在的文件
	if err := os.Remove(f.path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// readPID 读取锁文件中的 PID，失败返回 0。
func readPID(path string) int {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	pid, _ := strconv.Atoi(string(raw))
	return pid
}

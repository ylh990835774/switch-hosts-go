// Package store 负责 switch-host-go 的本地 JSON 持久化（config.json / data.json）。
// 设计 §3.3：数据目录为 ~/.switch-host-go；§4.2：目录权限 0700。
package store

import (
	"os"
	"path/filepath"
	"runtime"
)

// DataDir 返回数据目录绝对路径（~/.switch-host-go）。
// 跨平台：用 os.UserHomeDir()；Windows 下 home 一般为 C:\Users\<u>。
func DataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".switch-host-go"), nil
}

// EnsureDir 创建数据目录（含父级），权限 0700（仅当前用户可访问，设计 §4.2）。
// 幂等：已存在不报错。Windows 忽略 perm（ACL 由继承控制）。
func EnsureDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// Windows 不支持 POSIX 权限位，跳过；Unix 下显式收紧避免 umask 放宽。
	if runtime.GOOS != "windows" {
		_ = os.Chmod(dir, 0o700)
	}
	return nil
}

// FilePath 返回数据目录下某文件名（如 data.json）的绝对路径。
func FilePath(dir, name string) string {
	return filepath.Join(dir, name)
}

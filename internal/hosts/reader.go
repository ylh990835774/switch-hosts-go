package hosts

import (
	"context"
	"fmt"
	"os"

	"switch-host-go/internal/logx"
)

// Reader 读取系统 hosts 文件为行切片（保留原始顺序与空行）。
type Reader struct {
	path string
}

// NewReader 构造读取器。path 为空则用 DefaultHostsPath。
func NewReader(path string) *Reader {
	if path == "" {
		path = DefaultHostsPath()
	}
	return &Reader{path: path}
}

// Read 返回 hosts 文件的全部行（不含尾随换行符的字符串切片）。
// 文件不存在时返回 nil 与错误（调用方决定如何创建）。
func (r *Reader) Read(ctx context.Context) ([]string, error) {
	logx.L(ctx).Debug("call hosts.Read", "path", r.path)
	raw, err := os.ReadFile(r.path)
	if err != nil {
		logx.L(ctx).Error("read hosts failed", logx.ErrAttr(err))
		return nil, fmt.Errorf("read hosts %s: %w", r.path, err)
	}
	return splitLines(string(raw)), nil
}

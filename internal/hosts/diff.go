package hosts

import "context"

// DiffHunk 表示 a 与 b 之间的一处差异。
type DiffHunk struct {
	// Type 是差异类型："added" 或 "removed"。
	Type string
	// Line 是差异行内容。
	Line string
}

// Diff 对比两份 hosts 行，返回增删差异。
// ctx 仅用于日志（diff 是纯计算，无 I/O）。
// MVP 阶段：本函数实现差异计算；"外部修改弹窗让用户选择覆盖/保留/合并"的
// UI 交互留待 V1.0 计划。
func Diff(ctx context.Context, a, b []string) []DiffHunk {
	setA := map[string]struct{}{}
	for _, l := range a {
		setA[l] = struct{}{}
	}
	setB := map[string]struct{}{}
	for _, l := range b {
		setB[l] = struct{}{}
	}
	var hunks []DiffHunk
	// 检测新增行（在 b 中但不在 a 中）
	for _, l := range b {
		if _, ok := setA[l]; !ok {
			hunks = append(hunks, DiffHunk{Type: "added", Line: l})
		}
	}
	// 检测删除行（在 a 中但不在 b 中）
	for _, l := range a {
		if _, ok := setB[l]; !ok {
			hunks = append(hunks, DiffHunk{Type: "removed", Line: l})
		}
	}
	return hunks
}

// Package logx 封装 log/slog，强制 context 传递的链路日志。
//
// 设计意图：所有业务代码必须用 L(ctx) 取 logger，而非直接调用全局 slog，
// 以便在 ctx 中携带 trace_id、request_id 等链路字段（见 .agents/rules/observability.md：
// 日志必须包含上下文信息并通过 ctx 传递）。
package logx

import (
	"context"
	"io"
	"log/slog"
	"os"
)

// ctxKey 是存放在 context 中的 logger 键，私有以避免跨包冲突。
type ctxKey struct{}

// L 从 ctx 取出 logger；若 ctx 为 nil 或未注入则返回 slog 默认 logger。
// 业务代码必须用本函数，以保留链路字段（reqID/traceID 等）。
func L(ctx context.Context) *slog.Logger {
	if ctx == nil {
		return slog.Default()
	}
	if l, ok := ctx.Value(ctxKey{}).(*slog.Logger); ok && l != nil {
		return l
	}
	return slog.Default()
}

// WithLogger 把 logger 注入 ctx 并返回新 ctx。
// 调用方可在 logger 上 With("trace_id", ...) 后再注入，从而让下游所有日志自动带上该字段。
func WithLogger(ctx context.Context, logger *slog.Logger) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, ctxKey{}, logger)
}

// ErrAttr 统一错误日志字段，产出 slog.String("err", err.Error())。
// 所有 err 记录必须用本函数，保证字段名一致（便于日志检索与告警按 err 归因）。
func ErrAttr(err error) slog.Attr {
	if err == nil {
		return slog.String("err", "")
	}
	return slog.String("err", err.Error())
}

// Setup 初始化全局 slog 默认 logger（JSON、写 stderr），返回 restore 函数。
// level 为最低输出级别；生产建议 Info，开发期 Debug。
// restore 用于测试还原默认 logger，避免用例间污染。
func Setup(level slog.Level) func() {
	return setupWith(level, os.Stderr)
}

// setupWith 与 Setup 同语义但允许自定义 writer，便于测试接管输出。
func setupWith(level slog.Level, w io.Writer) func() {
	handler := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})
	logger := slog.New(handler)
	prev := slog.Default()
	slog.SetDefault(logger)
	return func() { slog.SetDefault(prev) }
}

// setupWithBuffer 是测试辅助：语义同 setupWith，名字显式表明用 buffer 接管输出。
func setupWithBuffer(level slog.Level, w io.Writer) func() {
	return setupWith(level, w)
}

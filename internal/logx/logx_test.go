package logx

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

// TestL_ReturnsDefaultWhenNoLogger 校验：ctx 未注入 logger 时返回默认 logger（不 panic、非 nil）。
func TestL_ReturnsDefaultWhenNoLogger(t *testing.T) {
	l := L(context.Background())
	if l == nil {
		t.Fatal("L returned nil logger")
	}
}

// TestWithLogger_RoundTrip 校验：注入的 logger 能通过 L(ctx) 取回并真正写入其底层 handler。
func TestWithLogger_RoundTrip(t *testing.T) {
	var buf bytes.Buffer
	custom := slog.New(slog.NewJSONHandler(&buf, nil))
	ctx := WithLogger(context.Background(), custom)
	L(ctx).Info("hello", "k", "v")
	out := buf.String()
	if !strings.Contains(out, `"msg":"hello"`) || !strings.Contains(out, `"k":"v"`) {
		t.Fatalf("expected custom logger used, got %q", out)
	}
}

// TestL_HandlesNilContext 校验：ctx 为 nil 时不 panic，回退默认 logger。
func TestL_HandlesNilContext(t *testing.T) {
	l := L(nil)
	if l == nil {
		t.Fatal("L(nil) returned nil")
	}
}

// TestErrAttr 校验：错误统一记录为 err=字符串 字段。
func TestErrAttr(t *testing.T) {
	attr := ErrAttr(errors.New("boom"))
	if attr.Key != "err" || attr.Value.String() != "boom" {
		t.Fatalf("unexpected attr: %+v", attr)
	}
}

// TestSetup_WiresDefaultLogger 校验：Setup 后 slog 默认 logger 被接管，restore 后还原。
func TestSetup_WiresDefaultLogger(t *testing.T) {
	var buf bytes.Buffer
	restore := setupWithBuffer(slog.LevelDebug, &buf)
	defer restore()
	slog.Default().Info("post-setup")
	if !strings.Contains(buf.String(), `"msg":"post-setup"`) {
		t.Fatalf("default logger not wired, got %q", buf.String())
	}
}

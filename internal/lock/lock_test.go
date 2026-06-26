package lock

import (
	"context"
	"testing"
)

// TestAcquire_FirstSucceeds 验证首次获取锁成功。
func TestAcquire_FirstSucceeds(t *testing.T) {
	dir := t.TempDir()
	l, err := Acquire(context.Background(), dir)
	if err != nil {
		t.Fatalf("first Acquire: %v", err)
	}
	defer l.Release()
}

// TestAcquire_SecondFails 验证重复获取失败。
// 设计 §6.4：多实例防护，同一目录只能有一个实例。
func TestAcquire_SecondFails(t *testing.T) {
	dir := t.TempDir()
	l1, err := Acquire(context.Background(), dir)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	defer l1.Release()
	if _, err := Acquire(context.Background(), dir); err == nil {
		t.Fatal("expected second Acquire to fail")
	}
}

// TestAcquire_AfterReleaseSucceeds 验证释放后可重新获取。
func TestAcquire_AfterReleaseSucceeds(t *testing.T) {
	dir := t.TempDir()
	l1, err := Acquire(context.Background(), dir)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	_ = l1.Release()
	l2, err := Acquire(context.Background(), dir)
	if err != nil {
		t.Fatalf("expected succeed after release: %v", err)
	}
	defer l2.Release()
}

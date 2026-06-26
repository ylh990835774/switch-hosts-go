package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"switch-host-go/internal/model"
)

// newTestStore 创建临时目录下的 Store，测试结束自动清理。
func newTestStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	s, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	return s
}

// TestStore_Load_EmptyReturnsNewData 验证文件不存在时返回空 Data。
// 业务语义：首次启动无 data.json，应返回空结构而非报错。
func TestStore_Load_EmptyReturnsNewData(t *testing.T) {
	s := newTestStore(t)
	d, err := s.Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if d.Version != 1 || d.Groups == nil {
		t.Fatalf("expected fresh Data, got %+v", d)
	}
}

// TestStore_SaveLoad_RoundTrip 验证保存后能正确加载。
func TestStore_SaveLoad_RoundTrip(t *testing.T) {
	s := newTestStore(t)
	d := model.NewData()
	d.Groups = append(d.Groups, model.NewGroup("dev"))
	if err := s.Save(context.Background(), d); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := s.Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(got.Groups) != 1 || got.Groups[0].Name != "dev" {
		t.Fatalf("roundtrip mismatch: %+v", got)
	}
}

// TestStore_Save_WritesBak 验证第二次保存会生成 .bak 文件。
// 设计 §6.1：原子写入 + 备份，便于损坏恢复。
func TestStore_Save_WritesBak(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	_ = s.Save(ctx, model.NewData())
	_ = s.Save(ctx, model.NewData()) // 第二次写应生成 .bak
	if _, err := os.Stat(filepath.Join(s.dir, "data.json.bak")); err != nil {
		t.Fatalf("data.json.bak not created: %v", err)
	}
}

// TestStore_Load_CorruptedRestoresFromBak 验证损坏时从 .bak 恢复。
// 设计 §6.1：data.json 损坏时自动回退到 .bak。
func TestStore_Load_CorruptedRestoresFromBak(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	good := model.NewData()
	good.Groups = append(good.Groups, model.NewGroup("prod"))
	_ = s.Save(ctx, good)
	// 再次 Save 触发 .bak（保存的是上一次的 good）
	_ = s.Save(ctx, model.NewData())
	// 人为破坏 data.json
	if err := os.WriteFile(filepath.Join(s.dir, "data.json"), []byte("{not json"), 0o600); err != nil {
		t.Fatalf("corrupt: %v", err)
	}
	got, err := s.Load(ctx)
	if err != nil {
		t.Fatalf("Load should recover from bak: %v", err)
	}
	if len(got.Groups) != 1 || got.Groups[0].Name != "prod" {
		t.Fatalf("recovery mismatch: %+v", got)
	}
}

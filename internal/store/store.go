package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"switch-host-go/internal/logx"
	"switch-host-go/internal/model"
)

// dataFile / bakFile / tmpFile 是数据文件命名（设计 §3.3）。
const (
	dataFile = "data.json"
	bakFile  = "data.json.bak"
	tmpFile  = "data.json.tmp"
)

// Store 读写 data.json，使用原子写入（写 tmp→fsync→rename）并维护 .bak。
// 设计 §6.1：保证崩溃不损坏数据。
type Store struct {
	dir string
}

// NewStore 在 dir 下创建 Store，并确保目录存在（0700）。
func NewStore(dir string) (*Store, error) {
	if err := EnsureDir(dir); err != nil {
		return nil, fmt.Errorf("ensure data dir: %w", err)
	}
	return &Store{dir: dir}, nil
}

// Load 读取 data.json。文件不存在时返回 NewData；JSON 损坏时尝试从 .bak 恢复。
// 设计 §10：静默（读配置失败用默认值）。
func (s *Store) Load(ctx context.Context) (model.Data, error) {
	logx.L(ctx).Debug("call Load", "dir", s.dir, "file", dataFile)
	path := FilePath(s.dir, dataFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			logx.L(ctx).Info("data.json missing, returning empty Data")
			return model.NewData(), nil
		}
		logx.L(ctx).Error("read data.json failed", logx.ErrAttr(err))
		return model.Data{}, fmt.Errorf("read data.json: %w", err)
	}
	var d model.Data
	if err := json.Unmarshal(raw, &d); err != nil {
		// 损坏：尝试从 .bak 恢复（设计 §6.1）。
		logx.L(ctx).Warn("data.json corrupted, attempting .bak recovery", logx.ErrAttr(err))
		rec, rerr := s.loadBak(ctx)
		if rerr == nil {
			return rec, nil
		}
		logx.L(ctx).Error("bak recovery failed", logx.ErrAttr(rerr))
		return model.Data{}, fmt.Errorf("data.json corrupted and no valid bak: %w", err)
	}
	return d, nil
}

// loadBak 读取并解析 .bak 文件。
func (s *Store) loadBak(ctx context.Context) (model.Data, error) {
	raw, err := os.ReadFile(FilePath(s.dir, bakFile))
	if err != nil {
		return model.Data{}, err
	}
	var d model.Data
	if err := json.Unmarshal(raw, &d); err != nil {
		return model.Data{}, err
	}
	logx.L(ctx).Info("recovered data.json from .bak")
	return d, nil
}

// Save 原子写入 data.json：写 tmp → fsync → 备份旧文件为 .bak → rename tmp。
// 设计 §6.1：保证崩溃不损坏数据。
func (s *Store) Save(ctx context.Context, d model.Data) error {
	logx.L(ctx).Debug("call Save", "groups", len(d.Groups))
	if d.Groups == nil {
		d.Groups = []model.Group{}
	}
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		logx.L(ctx).Error("marshal data failed", logx.ErrAttr(err))
		return fmt.Errorf("marshal data: %w", err)
	}
	tmp := FilePath(s.dir, tmpFile)
	// 写临时文件并 fsync，保证内容落盘后再 rename。
	if err := writeFileSync(tmp, raw, 0o600); err != nil {
		logx.L(ctx).Error("write tmp failed", logx.ErrAttr(err))
		return fmt.Errorf("write tmp: %w", err)
	}
	// 备份当前 data.json（若存在）为 .bak，便于损坏恢复。
	if err := s.rotateBak(ctx); err != nil {
		logx.L(ctx).Warn("rotate bak failed (non-fatal)", logx.ErrAttr(err))
	}
	dst := FilePath(s.dir, dataFile)
	if err := os.Rename(tmp, dst); err != nil {
		logx.L(ctx).Error("rename tmp->data failed", logx.ErrAttr(err))
		return fmt.Errorf("rename: %w", err)
	}
	logx.L(ctx).Info("saved data.json", "bytes", len(raw))
	return nil
}

// rotateBak 把现有 data.json 复制为 data.json.bak（覆盖旧 bak）。
func (s *Store) rotateBak(ctx context.Context) error {
	src := FilePath(s.dir, dataFile)
	if _, err := os.Stat(src); err != nil {
		return nil // 首次保存没有旧文件，正常。
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(FilePath(s.dir, bakFile), raw, 0o600)
}

// writeFileSync 写文件后 fsync，再设置权限。用于原子写入的 tmp 步骤。
// fsync 是原子写入的关键：rename 前确保数据真正落盘。
func writeFileSync(path string, data []byte, perm os.FileMode) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(data); err != nil {
		return err
	}
	// fsync 保证数据落盘，rename 前必须完成。
	if err := f.Sync(); err != nil {
		return err
	}
	return nil
}

// Dir 暴露数据目录（测试与 backup/lock 包使用）。
func (s *Store) Dir() string { return s.dir }

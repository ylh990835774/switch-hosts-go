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

// configFile 是全局配置文件名（设计 §3.3）。
const configFile = "config.json"

// LoadConfig 读取 config.json。缺失返回 DefaultConfig（设计 §10：静默用默认）。
// 向前兼容：先填默认值再让 JSON 覆盖，新字段自动用默认值。
func (s *Store) LoadConfig(ctx context.Context) (model.Config, error) {
	logx.L(ctx).Debug("call LoadConfig", "dir", s.dir)
	raw, err := os.ReadFile(FilePath(s.dir, configFile))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// 静默：配置缺失属正常首次启动，用默认值。
			return model.DefaultConfig(), nil
		}
		logx.L(ctx).Error("read config.json failed", logx.ErrAttr(err))
		return model.Config{}, fmt.Errorf("read config.json: %w", err)
	}
	cfg := model.DefaultConfig() // 先填默认，再让 JSON 覆盖（向前兼容新字段）
	if err := json.Unmarshal(raw, &cfg); err != nil {
		// 配置损坏：静默用默认值（设计 §10）
		logx.L(ctx).Warn("config.json corrupted, using defaults", logx.ErrAttr(err))
		return model.DefaultConfig(), nil
	}
	return cfg, nil
}

// SaveConfig 原子写入 config.json。
func (s *Store) SaveConfig(ctx context.Context, cfg model.Config) error {
	logx.L(ctx).Debug("call SaveConfig")
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	tmp := FilePath(s.dir, configFile+".tmp")
	if err := writeFileSync(tmp, raw, 0o600); err != nil {
		logx.L(ctx).Error("write config tmp failed", logx.ErrAttr(err))
		return fmt.Errorf("write config tmp: %w", err)
	}
	if err := os.Rename(tmp, FilePath(s.dir, configFile)); err != nil {
		logx.L(ctx).Error("rename config failed", logx.ErrAttr(err))
		return fmt.Errorf("rename config: %w", err)
	}
	return nil
}

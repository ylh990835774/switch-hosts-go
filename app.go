package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"switch-host-go/internal/backup"
	"switch-host-go/internal/elevate"
	"switch-host-go/internal/hosts"
	"switch-host-go/internal/model"
	"switch-host-go/internal/store"
)

// BackupInfo 定义返回给前端的备份信息。
type BackupInfo struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	Time string `json:"time"`
}

// App struct
type App struct {
	ctx           context.Context
	store         *store.Store
	writer        *hosts.Writer
	config        model.Config
	backupManager *backup.Manager
}

// NewApp 创建 App 实例。
func NewApp(st *store.Store, wr *hosts.Writer, cfg model.Config, bm *backup.Manager) *App {
	return &App{
		store:         st,
		writer:        wr,
		config:        cfg,
		backupManager: bm,
	}
}

// startup 在 Wails 启动时调用，缓存 Context。
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// GetConfig 获取全局配置。
func (a *App) GetConfig() model.Config {
	return a.config
}

// SaveConfig 保存配置并更新内存中的配置。
func (a *App) SaveConfig(cfg model.Config) error {
	a.config = cfg
	return a.store.SaveConfig(a.ctx, cfg)
}

// GetData 从 store 加载最新的 Data 数据。
func (a *App) GetData() (model.Data, error) {
	return a.store.Load(a.ctx)
}

// SaveData 保存 Data 数据到 json 中。
func (a *App) SaveData(d model.Data) error {
	return a.store.Save(a.ctx, d)
}

// ApplyHosts 获取最新的数据并写入系统 hosts 文件。
func (a *App) ApplyHosts() error {
	// 加载最新数据
	d, err := a.store.Load(a.ctx)
	if err != nil {
		return fmt.Errorf("load data before apply: %w", err)
	}
	return a.writer.Apply(a.ctx, d, a.config.MarkerPrefix)
}

// CheckElevated 检查是否具有管理员权限。
func (a *App) CheckElevated() bool {
	return elevate.IsElevated()
}

// ListBackups 列出当前已有的历史备份文件信息。
func (a *App) ListBackups() ([]BackupInfo, error) {
	if a.backupManager == nil {
		return nil, fmt.Errorf("backup manager not initialized")
	}
	dir := a.backupManager.Dir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var backups []BackupInfo
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".hosts") {
			info, err := e.Info()
			if err != nil {
				continue
			}
			base := strings.TrimSuffix(e.Name(), ".hosts")
			t, err := time.Parse("2006-01-02T15-04-05", base)
			timeStr := ""
			if err == nil {
				timeStr = t.Local().Format("2006-01-02 15:04:05")
			} else {
				timeStr = info.ModTime().Format("2006-01-02 15:04:05")
			}
			backups = append(backups, BackupInfo{
				Name: e.Name(),
				Size: info.Size(),
				Time: timeStr,
			})
		}
	}
	// 按时间倒序排序（最新的在最前）
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].Name > backups[j].Name
	})
	return backups, nil
}

// RestoreBackup 恢复选中的备份文件至系统 hosts。
func (a *App) RestoreBackup(name string) error {
	if a.backupManager == nil {
		return fmt.Errorf("backup manager not initialized")
	}
	backupPath := filepath.Join(a.backupManager.Dir(), name)
	return a.writer.RestoreBackup(a.ctx, backupPath)
}

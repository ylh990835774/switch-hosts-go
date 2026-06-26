// Package ui 是 Fyne 界面层。通过本文件的接口与纯 Go 核心层解耦，
// 使核心层（store/hosts/...）可脱离 GUI 完整单测。
//
// MVP 阶段 UI 直接用具体类型，本文件保留为扩展点。
package ui

import (
	"context"

	"switch-host-go/internal/model"
)

// DataStore 抽象 data.json 的读写，供 UI 调用。
type DataStore interface {
	Load(ctx context.Context) (model.Data, error)
	Save(ctx context.Context, d model.Data) error
}

// HostsApplier 抽象 hosts 写入，供 UI 调用。
type HostsApplier interface {
	Apply(ctx context.Context, data model.Data, markerPrefix string) error
}

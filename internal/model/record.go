package model

import (
	"time"

	"github.com/google/uuid"
)

// Record 是一个业务记录，包含若干 Entry 和可选的原始粘贴内容。
// 设计 §3.1：Record 是 Entry 的容器，有自己的启用开关和时间戳。
type Record struct {
	// ID 是记录的唯一标识（UUID）。
	ID string `json:"id"`
	// Name 是用户定义的记录名称（如 "开发环境"）。
	Name string `json:"name"`
	// Enabled 控制该记录下所有 Entry 是否生效。
	Enabled bool `json:"enabled"`
	// Entries 是该记录包含的 hosts 条目列表。
	Entries []Entry `json:"entries"`
	// RawContent 保存用户粘贴的原始文本（备用，MVP 阶段可为空）。
	RawContent string `json:"raw_content"`
	// CreatedAt 是记录创建时间（UTC）。
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt 是最后一次修改时间（UTC）。
	UpdatedAt time.Time `json:"updated_at"`
}

// NewRecord 创建一条默认启用的记录，自动生成 UUID 和时间戳。
func NewRecord(name string) Record {
	now := time.Now().UTC()
	return Record{
		ID:        uuid.NewString(),
		Name:      name,
		Enabled:   true,
		Entries:   []Entry{},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// FindEntry 在记录内按域名查找第一条匹配的 Entry。
// 业务语义：同域名后者覆盖（冲突策略），FindEntry 返回首次匹配供上层判断。
// 未找到返回 nil。
func (r Record) FindEntry(host string) *Entry {
	for i := range r.Entries {
		if r.Entries[i].Host == host {
			return &r.Entries[i]
		}
	}
	return nil
}

// Touch 更新 UpdatedAt 为当前时间，用于任何修改后调用以标记变更。
func (r *Record) Touch() {
	r.UpdatedAt = time.Now().UTC()
}

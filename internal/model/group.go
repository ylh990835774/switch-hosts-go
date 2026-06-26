package model

import "github.com/google/uuid"

// Group 是一个目录，包含多条 Record，有总开关。
// 设计 §3.1、§6.3：group.enabled=false 时其下所有 Record 不生效。
type Group struct {
	// ID 是目录的唯一标识（UUID）。
	ID string `json:"id"`
	// Name 是用户定义的目录名称（如 "开发环境"）。
	Name string `json:"name"`
	// Enabled 控制该目录下所有 Record 是否生效。优先级高于 Record.Enabled。
	Enabled bool `json:"enabled"`
	// SortOrder 决定目录在合并时的顺序，数值小的先追加。
	SortOrder int `json:"sort_order"`
	// Records 是该目录包含的记录列表。
	Records []Record `json:"records"`
}

// NewGroup 创建默认启用、空记录的目录。
func NewGroup(name string) Group {
	return Group{
		ID:      uuid.NewString(),
		Name:    name,
		Enabled: true,
		Records: []Record{},
	}
}

// AddRecord 追加一条记录到目录末尾。
// 如果记录没有 ID（零值），会自动生成一个新的 UUID。
func (g *Group) AddRecord(r Record) {
	if r.ID == "" {
		r = NewRecord(r.Name)
	}
	g.Records = append(g.Records, r)
}

// EffectiveEntries 返回该 Group 下所有"真正生效"的 Entry。
// 生效公式：group.enabled AND record.enabled AND entry.enabled（设计 §6.3）。
// 顺序：按 Records 数组顺序，每条 Record 内 Entry 顺序保留。
func (g Group) EffectiveEntries() []Entry {
	// 目录禁用时，其下所有记录都不生效
	if !g.Enabled {
		return nil
	}
	out := make([]Entry, 0)
	for _, r := range g.Records {
		// 记录禁用时，其下所有条目不生效
		if !r.Enabled {
			continue
		}
		for _, e := range r.Entries {
			// 条目自身也必须启用才生效
			if e.Enabled {
				out = append(out, e)
			}
		}
	}
	return out
}

package hosts

import (
	"sort"

	"switch-host-go/internal/model"
)

// MergedLine 是合并后的一条输出（一个 IP + 一个域名）。
type MergedLine struct {
	IP    string
	Host  string
	Group  string
	Record string
}

// Conflict 记录同域名不同 IP 的冲突（设计 §6.3：后者覆盖，UI 标黄）。
type Conflict struct {
	// Host 是冲突的域名。
	Host string
	// Winner 是最终生效的 IP。
	Winner string
	// Losers 是被覆盖的 IP 列表。
	Losers []string
}

// MergeResult 是 Merger.Merge 的输出。
type MergeResult struct {
	// Lines 是合并后的 hosts 行（已去重、按 sort_order 排序）。
	Lines []MergedLine
	// Conflicts 是检测到的冲突列表。
	Conflicts []Conflict
}

// Merger 把 Data 合并为最终 hosts 行集合。
// 设计 §6.3 合并策略：
//   - 按 Group sort_order 依次追加
//   - 同域名后者覆盖（冲突，记录 Conflict）
//   - 同域名同 IP 去重（保留首次）
//   - 仅 effective 条目参与（group/record/entry 三级启用）
type Merger struct{}

// Merge 执行合并。data 为空时返回空结果（不报错）。
func (Merger) Merge(data model.Data) MergeResult {
	groups := make([]model.Group, len(data.Groups))
	copy(groups, data.Groups)
	sort.SliceStable(groups, func(i, j int) bool {
		return groups[i].SortOrder < groups[j].SortOrder
	})

	type seen struct {
		ip  string
		idx int
	}
	ipByHost := map[string]seen{}
	lines := make([]MergedLine, 0)
	conflicts := []Conflict{}

	for _, g := range groups {
		if !g.Enabled {
			continue
		}
		for _, r := range g.Records {
			if !r.Enabled {
				continue
			}
			for _, e := range r.Entries {
				if !e.Enabled {
					continue
				}
				if e.IP == "" || e.Host == "" {
					continue
				}
				prev, exists := ipByHost[e.Host]
				switch {
				case !exists:
					ipByHost[e.Host] = seen{ip: e.IP, idx: len(lines)}
					lines = append(lines, MergedLine{IP: e.IP, Host: e.Host, Group: g.Name, Record: r.Name})
				case prev.ip == e.IP:
					// 同域名同 IP：去重
				default:
					lines[prev.idx].IP = e.IP
					lines[prev.idx].Group = g.Name
					lines[prev.idx].Record = r.Name
					ipByHost[e.Host] = seen{ip: e.IP, idx: prev.idx}
					conflicts = appendConflict(conflicts, e.Host, e.IP, prev.ip)
				}
			}
		}
	}
	return MergeResult{Lines: lines, Conflicts: conflicts}
}

// appendConflict 把冲突归并到已有同域名冲突项或新建。
func appendConflict(cs []Conflict, host, winner, loser string) []Conflict {
	for i := range cs {
		if cs[i].Host == host {
			cs[i].Losers = append(cs[i].Losers, loser)
			cs[i].Winner = winner
			return cs
		}
	}
	return append(cs, Conflict{Host: host, Winner: winner, Losers: []string{loser}})
}

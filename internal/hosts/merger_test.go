package hosts

import (
	"testing"

	"switch-host-go/internal/model"
)

// twoGroupData 创建两个 Group 的测试数据。
// g1: a.com → 1.1.1.1（sort_order=0）
// g2: a.com → 2.2.2.2（冲突覆盖）+ b.com → 2.2.2.2（sort_order=1）
func twoGroupData() model.Data {
	g1 := model.NewGroup("g1")
	g1.SortOrder = 0
	r1 := model.NewRecord("r1")
	r1.Entries = []model.Entry{
		model.NewEntry("1.1.1.1", "a.com", ""),
	}
	g1.Records = append(g1.Records, r1)

	g2 := model.NewGroup("g2")
	g2.SortOrder = 1
	r2 := model.NewRecord("r2")
	r2.Entries = []model.Entry{
		model.NewEntry("2.2.2.2", "a.com", ""), // 同域名冲突，应覆盖 g1
		model.NewEntry("2.2.2.2", "b.com", ""), // 新域名
	}
	g2.Records = append(g2.Records, r2)

	return model.Data{Version: 1, Groups: []model.Group{g1, g2}}
}

// TestMerger_BasicOrder 验证合并顺序与覆盖语义。
// 设计 §6.3：按 Group sort_order 依次追加，同域名后者覆盖。
func TestMerger_BasicOrder(t *testing.T) {
	d := twoGroupData()
	res := Merger{}.Merge(d)
	// a.com 被 g2 覆盖为 2.2.2.2；b.com 新增
	if len(res.Lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %v", len(res.Lines), res.Lines)
	}
	got := map[string]string{}
	for _, ln := range res.Lines {
		got[ln.Host] = ln.IP
	}
	if got["a.com"] != "2.2.2.2" {
		t.Errorf("a.com not overridden: %s", got["a.com"])
	}
	if got["b.com"] != "2.2.2.2" {
		t.Errorf("b.com missing: %s", got["b.com"])
	}
}

// TestMerger_DetectsConflict 验证冲突检测。
// 设计 §6.3：同域名不同 IP 为冲突，UI 标黄。
func TestMerger_DetectsConflict(t *testing.T) {
	d := twoGroupData()
	res := Merger{}.Merge(d)
	if len(res.Conflicts) == 0 {
		t.Fatal("expected at least one conflict for a.com")
	}
}

// TestMerger_DisabledGroupSkipped 验证禁用目录跳过。
// 设计 §6.3：group.enabled=false 时其下所有 Record 不生效。
func TestMerger_DisabledGroupSkipped(t *testing.T) {
	d := twoGroupData()
	d.Groups[0].Enabled = false
	res := Merger{}.Merge(d)
	for _, ln := range res.Lines {
		if ln.Host == "a.com" && ln.IP == "1.1.1.1" {
			t.Fatal("disabled group entries should be skipped")
		}
	}
}

// TestMerger_DedupsSameIPSameHost 验证同域名同 IP 去重。
// 设计 §6.3：同域名同 IP 去重（保留首次）。
func TestMerger_DedupsSameIPSameHost(t *testing.T) {
	g := model.NewGroup("g")
	r := model.NewRecord("r")
	r.Entries = []model.Entry{
		model.NewEntry("1.1.1.1", "a.com", ""),
		model.NewEntry("1.1.1.1", "a.com", ""), // 完全相同，去重
	}
	g.Records = append(g.Records, r)
	res := Merger{}.Merge(model.Data{Groups: []model.Group{g}})
	count := 0
	for _, ln := range res.Lines {
		if ln.Host == "a.com" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected dedup to 1, got %d", count)
	}
}

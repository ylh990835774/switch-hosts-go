package hosts

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"switch-host-go/internal/model"
)

// TestWriter_Apply_CreatesMarkerRegionWhenAbsent 验证标记不存在时追加到末尾。
// 设计 §6.2：标记不存在时追加到文件末尾。
func TestWriter_Apply_CreatesMarkerRegionWhenAbsent(t *testing.T) {
	tmp := t.TempDir()
	hostPath := filepath.Join(tmp, "hosts")
	_ = os.WriteFile(hostPath, []byte("127.0.0.1 localhost\n"), 0o600)

	w := NewWriter(hostPath)
	d := model.NewData()
	g := model.NewGroup("g")
	r := model.NewRecord("r")
	r.Entries = []model.Entry{model.NewEntry("1.2.3.4", "a.com", "")}
	g.Records = append(g.Records, r)
	d.Groups = append(d.Groups, g)

	if err := w.Apply(context.Background(), d, "switch-host-go"); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got, _ := os.ReadFile(hostPath)
	s := string(got)
	if !strings.Contains(s, "switch-host-go START") || !strings.Contains(s, "1.2.3.4 a.com") {
		t.Fatalf("marker region missing or content wrong:\n%s", s)
	}
	if !strings.Contains(s, "127.0.0.1 localhost") {
		t.Fatalf("pre-existing content lost:\n%s", s)
	}
}

// TestWriter_Apply_ReplacesOnlyMarkerRegion 验证只替换标记区域内内容。
// 设计 §6.2：只替换区域内，保留区域外所有内容。
func TestWriter_Apply_ReplacesOnlyMarkerRegion(t *testing.T) {
	tmp := t.TempDir()
	hostPath := filepath.Join(tmp, "hosts")
	original := "127.0.0.1 localhost\n# === switch-host-go START ===\nOLD\n# === switch-host-go END ===\n"
	_ = os.WriteFile(hostPath, []byte(original), 0o600)

	w := NewWriter(hostPath)
	d := model.NewData()
	g := model.NewGroup("g")
	r := model.NewRecord("r")
	r.Entries = []model.Entry{model.NewEntry("5.6.7.8", "b.com", "")}
	g.Records = append(g.Records, r)
	d.Groups = append(d.Groups, g)

	if err := w.Apply(context.Background(), d, "switch-host-go"); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got, _ := os.ReadFile(hostPath)
	s := string(got)
	if strings.Contains(s, "OLD") {
		t.Fatalf("old marker content not replaced:\n%s", s)
	}
	if !strings.Contains(s, "5.6.7.8 b.com") {
		t.Fatalf("new content missing:\n%s", s)
	}
}

// TestWriter_Apply_CreatesFileIfMissing 验证文件不存在时创建。
// 设计 §6.2：文件不存在则创建（含 localhost）。
func TestWriter_Apply_CreatesFileIfMissing(t *testing.T) {
	tmp := t.TempDir()
	hostPath := filepath.Join(tmp, "hosts")
	w := NewWriter(hostPath)
	if err := w.Apply(context.Background(), model.NewData(), "switch-host-go"); err != nil {
		t.Fatalf("Apply on missing file: %v", err)
	}
	got, _ := os.ReadFile(hostPath)
	if !strings.Contains(string(got), "localhost") {
		t.Fatalf("missing hosts should get default localhost:\n%s", got)
	}
}

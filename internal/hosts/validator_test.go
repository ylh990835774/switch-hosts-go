package hosts

import "testing"

// TestParseLine_ValidCases 验证合法行解析。
// 设计 §4.2：空行、注释、IP+域名、行内注释均应通过。
func TestParseLine_ValidCases(t *testing.T) {
	cases := []struct {
		line    string
		wantIP  string
		wantLen int // Hosts 数量
	}{
		{"", "", 0},
		{"  ", "", 0},
		{"# comment", "", 0},
		{"127.0.0.1 localhost", "127.0.0.1", 1},
		{"::1 localhost", "::1", 1},
		{"192.168.1.1 a.com # 备注", "192.168.1.1", 1},
		{"10.0.0.1 a.com b.com", "10.0.0.1", 2},
	}
	for _, c := range cases {
		got, err := ParseLine(c.line)
		if err != nil {
			t.Errorf("ParseLine(%q) unexpected err: %v", c.line, err)
			continue
		}
		if got.IP != c.wantIP {
			t.Errorf("ParseLine(%q) IP = %q, want %q", c.line, got.IP, c.wantIP)
		}
		if len(got.Hosts) != c.wantLen {
			t.Errorf("ParseLine(%q) Hosts len = %d, want %d", c.line, len(got.Hosts), c.wantLen)
		}
	}
}

// TestParseLine_InvalidCases 验证非法行报错。
func TestParseLine_InvalidCases(t *testing.T) {
	cases := []string{
		"localhost",         // 第一个 token 不是 IP
		"999.999.999.999 x", // 非法 IP
		"1.2.3.4 bad_host!", // 非法域名
	}
	for _, c := range cases {
		if _, err := ParseLine(c); err == nil {
			t.Errorf("ParseLine(%q) expected err", c)
		}
	}
}

// TestParseLine_TooLong 验证超长行报错。
// 设计 §4.2：每行最大 4096 字符。
func TestParseLine_TooLong(t *testing.T) {
	long := "127.0.0.1 "
	for i := 0; i < 5000; i++ {
		long += "a"
	}
	if _, err := ParseLine(long); err == nil {
		t.Error("expected too-long error")
	}
}

// TestValidateRecordLines 验证批量校验。
func TestValidateRecordLines(t *testing.T) {
	content := "1.1.1.1 a.com\n2.2.2.2 b.com"
	lines, err := ValidateRecordLines(content)
	if err != nil {
		t.Fatalf("ValidateRecordLines: %v", err)
	}
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
}

// TestValidateRecordLines_TooManyLines 验证超行数限制。
// 设计 §4.2：单条 Record 最大 10000 行。
func TestValidateRecordLines_TooManyLines(t *testing.T) {
	lines := ""
	for i := 0; i < 10001; i++ {
		lines += "127.0.0.1 localhost\n"
	}
	if _, err := ValidateRecordLines(lines); err == nil {
		t.Error("expected too-many-lines error")
	}
}

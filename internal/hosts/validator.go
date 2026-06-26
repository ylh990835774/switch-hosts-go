package hosts

import (
	"errors"
	"net"
	"strings"
)

// maxLineLen 是单行最大字符数（设计 §4.2：每行最大 4096）。
const maxLineLen = 4096

// maxRecordLines 是单条 Record 最大行数（设计 §4.2：10000）。
const maxRecordLines = 10000

// ParsedLine 是 ParseLine 的解析结果。Comment 行或空行 IP 为空。
type ParsedLine struct {
	// IP 是目标 IP 地址（注释行为空）。
	IP string
	// Hosts 是该行包含的域名列表。
	Hosts []string
	// Comment 是行内注释（含 # 前缀）。
	Comment string
}

// ParseLine 校验并解析一行 hosts 内容。
// 规则（设计 §4.2）：
//   - 空行或 # 开头 → 通过（IP 为空）
//   - 第一个 token 必须是合法 IPv4/IPv6
//   - 后续 token 必须是合法域名（字母数字 - .）
//   - 行长 ≤ 4096
//
// 不合法返回 error（UI 标红，但不阻止写入——阻止与否由调用方决定）。
func ParseLine(line string) (*ParsedLine, error) {
	if len(line) > maxLineLen {
		return nil, errors.New("line exceeds max length")
	}
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return &ParsedLine{Comment: trimmed}, nil
	}
	// 拆分"行内注释"：第一个 # 之后为注释。
	code := trimmed
	comment := ""
	if i := strings.Index(trimmed, "#"); i >= 0 {
		code = strings.TrimSpace(trimmed[:i])
		comment = strings.TrimSpace(trimmed[i:])
	}
	tokens := strings.Fields(code)
	if len(tokens) == 0 {
		return &ParsedLine{Comment: trimmed}, nil
	}
	ip := tokens[0]
	// 校验 IP 合法性（IPv4/IPv6）
	if net.ParseIP(ip) == nil {
		return nil, errors.New("first token is not a valid IP: " + ip)
	}
	hosts := tokens[1:]
	// 校验每个域名的合法性
	for _, h := range hosts {
		if !isValidHost(h) {
			return nil, errors.New("invalid hostname: " + h)
		}
	}
	return &ParsedLine{IP: ip, Hosts: hosts, Comment: comment}, nil
}

// isValidHost 域名白名单：字母、数字、-、.，且长度 ≥1。
func isValidHost(h string) bool {
	if h == "" {
		return false
	}
	for _, r := range h {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '.':
		default:
			return false
		}
	}
	return true
}

// ValidateRecordLines 校验一段粘贴内容，返回解析成功的行数与首条错误。
// 超过 maxRecordLines 行返回错误（设计 §4.2）。
func ValidateRecordLines(content string) (lines []ParsedLine, err error) {
	raw := strings.Split(content, "\n")
	if len(raw) > maxRecordLines {
		return nil, errors.New("record exceeds max lines")
	}
	out := make([]ParsedLine, 0, len(raw))
	for _, ln := range raw {
		p, err := ParseLine(ln)
		if err != nil {
			return out, err
		}
		out = append(out, *p)
	}
	return out, nil
}

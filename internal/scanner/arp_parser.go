package scanner

import (
	"strings"
)

// ParseMACFromARPLine 从ARP表行中解析MAC地址
func ParseMACFromARPLine(line, targetIP string) string {
	if !strings.Contains(line, targetIP) {
		return ""
	}
	
	fields := strings.Fields(line)
	for _, field := range fields {
		// 查找MAC地址格式：xx-xx-xx-xx-xx (5段) 或 xx:xx:xx:xx:xx (5段)
		if len(field) == 17 && (strings.Contains(field, "-") || strings.Contains(field, ":")) {
			mac := strings.ReplaceAll(field, "-", ":")
			if len(mac) == 17 {
				return mac
			}
		}
	}
	return ""
}

// ParseMACFromLines 从多行ARP输出中解析指定IP的MAC地址
func ParseMACFromLines(output string, targetIP string) string {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if mac := ParseMACFromARPLine(line, targetIP); mac != "" {
			return mac
		}
	}
	return ""
}

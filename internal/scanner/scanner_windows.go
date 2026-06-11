//go:build windows
// +build windows

package scanner

import (
	"fmt"
	"log"
	"net"
	"os/exec"
	"strings"
)

// loadMACVendorDatabase Windows特定的MAC厂商数据库加载
func (s *Scanner) loadMACVendorDatabase() {
	// Windows使用相对路径
	if err := s.vendorDB.LoadFromFile("data/nmap-mac-prefixes.txt"); err != nil {
		log.Printf("Failed to load MAC vendor database: %v", err)
	} else {
		log.Printf("MAC vendor database loaded successfully")
	}
}

// performARPScan Windows平台特定的启动ARP扫描实现
func (s *Scanner) performARPScan() {
	log.Printf("Starting Windows startup ARP scan (quick mode)...")

	// 获取要扫描的网段列表
	networks := s.getScanNetworks()
	if len(networks) == 0 {
		log.Printf("No networks configured for ARP scan")
		return
	}

	discoveredCount := 0

	// 查询整个ARP表，获取所有已缓存的设备
	arpCmd := exec.Command("arp", "-a")
	output, err := arpCmd.Output()
	if err != nil {
		log.Printf("Failed to query ARP table: %v", err)
		return
	}

	// 转换编码以处理中文乱码
	outputStr := s.convertToUTF8(string(output))
	log.Printf("ARP table queried, analyzing entries...")

	// 解析ARP表中的所有设备
	lines := strings.Split(outputStr, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// 解析每行ARP条目
		if mac, ip := s.parseARPLine(line); mac != "" && ip != "" {
			// 检查IP是否在配置的网段内
			if s.isIPInNetworks(ip, networks) {
				// 获取更多信息
				hostname := s.resolveHostname(ip)
				vendor := s.vendorDB.Lookup(mac)

				// 更新设备信息
				s.storage.UpdateDevice(ip, hostname, mac, vendor, true)
				discoveredCount++

				log.Printf("Quick ARP discovered device: %s (%s) - MAC: %s, Vendor: %s",
					ip, hostname, mac, vendor)
			}
		}
	}

	log.Printf("Windows startup ARP scan completed, discovered %d cached devices", discoveredCount)

	// 发送ARP扫描完成事件
	s.storage.AddEvent("ARP_SCAN_END", "SYSTEM", fmt.Sprintf("Windows启动ARP扫描完成，发现%d个缓存设备", discoveredCount))
}

// parseARPLine 解析ARP表的一行，提取IP和MAC地址
func (s *Scanner) parseARPLine(line string) (mac, ip string) {
	// Windows ARP表格式示例：
	//  192.168.50.1           00-11-22-33-44-55     dynamic
	//  192.168.50.100         aa-bb-cc-dd-ee-ff     dynamic

	fields := strings.Fields(line)
	if len(fields) >= 2 {
		ip = fields[0]
		macField := fields[1]

		// 验证MAC地址格式 (xx-xx-xx-xx-xx-xx 或 xx:xx:xx:xx:xx:xx)
		if len(macField) == 17 && (strings.Count(macField, "-") == 5 || strings.Count(macField, ":") == 5) {
			mac = strings.ReplaceAll(macField, "-", ":")
			mac = strings.ToUpper(mac)

			// 过滤特殊地址
			if s.isSpecialAddress(ip, mac) {
				return "", ""
			}

			return mac, ip
		}
	}
	return "", ""
}

// isSpecialAddress 检查是否是特殊地址（广播地址、网络地址等）
func (s *Scanner) isSpecialAddress(ip, mac string) bool {
	// 检查广播MAC地址
	if mac == "FF:FF:FF:FF:FF:FF" || mac == "ff:ff:ff:ff:ff:ff" {
		return true
	}

	// 检查零MAC地址
	if mac == "00:00:00:00:00:00" {
		return true
	}

	// 检查广播IP地址
	if strings.HasSuffix(ip, ".255") {
		return true
	}

	// 检查网络地址
	if strings.HasSuffix(ip, ".0") {
		return true
	}

	// 检查本地环回地址
	if strings.HasPrefix(ip, "127.") || ip == "localhost" {
		return true
	}

	// 检查多播地址范围
	if strings.HasPrefix(ip, "224.") || strings.HasPrefix(ip, "239.") {
		return true
	}

	return false
}

// isIPInNetworks 检查IP是否在配置的网段列表中
func (s *Scanner) isIPInNetworks(ip string, networks []string) bool {
	targetIP := net.ParseIP(ip)
	if targetIP == nil {
		return false
	}

	for _, network := range networks {
		_, ipnet, err := net.ParseCIDR(network)
		if err != nil {
			continue
		}

		if ipnet.Contains(targetIP) {
			return true
		}
	}
	return false
}

// systemPingPlatform Windows平台的系统ping实现
func (s *Scanner) systemPingPlatform(ip string, timeoutMs int) bool {
	// 使用统一的平台命令构建
	cmd := BuildPingCommand(ip, timeoutMs)

	output, err := cmd.CombinedOutput()
	if err != nil {
		// 转换编码以处理中文乱码
		outputStr := s.convertToUTF8(string(output))
		log.Printf("System ping failed: %v, output: %s", err, outputStr)
		return false
	}

	// 转换编码以处理中文乱码
	outputStr := s.convertToUTF8(string(output))
	platform := GetPlatformCommand()
	success := ParsePingOutput(outputStr, platform)

	if success {
		log.Printf("System ping successful: %s", ip)
		return true
	}

	log.Printf("System ping failed, output: %s", outputStr)
	return false
}

// performWindowsARPScan Windows平台的ARP表查询（快速模式）
func (s *Scanner) performWindowsARPScan(network string) string {
	// 查询整个ARP表
	arpCmd := exec.Command("arp", "-a")
	output, err := arpCmd.Output()
	if err != nil {
		return ""
	}

	// 转换编码以处理中文乱码
	outputStr := s.convertToUTF8(string(output))

	// 解析ARP表，查找匹配网络的设备
	lines := strings.Split(outputStr, "\n")
	for _, line := range lines {
		if strings.Contains(line, network) {
			// 使用统一的ARP解析函数
			return ParseMACFromLines(outputStr, network)
		}
	}

	return ""
}

// performLinuxARPScan Windows平台的空实现
func (s *Scanner) performLinuxARPScan(ip string) string {
	// Windows平台不使用这个函数
	return ""
}

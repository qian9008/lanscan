//go:build linux
// +build linux

package scanner

import (
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
)

// loadMACVendorDatabase Linux特定的MAC厂商数据库加载
func (s *Scanner) loadMACVendorDatabase() {
	// 获取程序所在目录的绝对路径
	exePath, err := os.Executable()
	if err != nil {
		log.Printf("Failed to get executable path: %v", err)
		// 回退到相对路径
		if err := s.vendorDB.LoadFromFile("data/nmap-mac-prefixes.txt"); err != nil {
			log.Printf("Failed to load MAC vendor database: %v", err)
		} else {
			log.Printf("MAC vendor database loaded successfully")
		}
		return
	}

	// 获取程序所在目录
	exeDir := filepath.Dir(exePath)
	vendorFile := filepath.Join(exeDir, "data", "nmap-mac-prefixes.txt")

	// 加载MAC厂商数据库
	if err := s.vendorDB.LoadFromFile(vendorFile); err != nil {
		log.Printf("Failed to load MAC vendor database from %s: %v", vendorFile, err)
		// 尝试相对路径作为备选
		if err := s.vendorDB.LoadFromFile("data/nmap-mac-prefixes.txt"); err != nil {
			log.Printf("Failed to load MAC vendor database from relative path: %v", err)
		} else {
			log.Printf("MAC vendor database loaded successfully from relative path")
		}
	} else {
		log.Printf("MAC vendor database loaded successfully from %s", vendorFile)
	}
}

// performARPScan Linux平台特定的启动ARP扫描实现
func (s *Scanner) performARPScan() {
	log.Printf("Starting Linux startup ARP scan (quick mode)...")

	// 获取要扫描的网段列表
	networks := s.getScanNetworks()
	if len(networks) == 0 {
		log.Printf("No networks configured for ARP scan")
		return
	}

	discoveredCount := 0

	// 直接读取/proc/net/arp文件获取ARP表
	output, err := os.ReadFile("/proc/net/arp")
	if err != nil {
		log.Printf("Failed to query ARP table: %v", err)
		return
	}

	// 转换编码以处理可能的乱码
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

	log.Printf("Linux startup ARP scan completed, discovered %d cached devices", discoveredCount)

	// 发送ARP扫描完成事件
	s.storage.AddEvent("ARP_SCAN_END", "SYSTEM", fmt.Sprintf("Linux startup ARP scan completed, discovered %d cached devices", discoveredCount))
}

// parseARPLine 解析ARP表的一行，提取IP和MAC地址
func (s *Scanner) parseARPLine(line string) (mac, ip string) {
	// /proc/net/arp 格式：
	// IP address       HW type     Flags       HW address            Mask     Device
	// 192.168.50.210   0x1         0x2         8c:25:05:cd:81:2c     *        br-lan

	fields := strings.Fields(line)
	if len(fields) >= 6 {
		ip = fields[0]        // 第一个字段是IP地址
		macField := fields[3] // 第四个字段是MAC地址

		// 验证MAC地址格式
		if s.isValidMAC(macField) {
			mac = strings.ToUpper(macField)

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

// isValidMAC 验证MAC地址格式
func (s *Scanner) isValidMAC(mac string) bool {
	// 验证MAC地址格式 (xx:xx:xx:xx:xx:xx 或 xx-xx-xx-xx-xx-xx)
	if len(mac) != 17 {
		return false
	}

	colonCount := strings.Count(mac, ":")
	dashCount := strings.Count(mac, "-")

	return (colonCount == 5 || dashCount == 5)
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

// systemPingPlatform Linux平台的系统ping实现
func (s *Scanner) systemPingPlatform(ip string, timeoutMs int) bool {
	// 使用统一的平台命令构建
	cmd := BuildPingCommand(ip, timeoutMs)

	output, err := cmd.CombinedOutput()
	if err != nil {
		// 转换编码以处理可能的乱码
		outputStr := s.convertToUTF8(string(output))
		log.Printf("System ping failed: %v, output: %s", err, outputStr)
		return false
	}

	// 转换编码以处理可能的乱码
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

// performLinuxARPScan Linux平台的ARP表查询（快速模式）
func (s *Scanner) performLinuxARPScan(network string) string {
	// 直接读取/proc/net/arp文件获取ARP表
	output, err := os.ReadFile("/proc/net/arp")
	if err != nil {
		return ""
	}

	// 转换编码以处理可能的乱码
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

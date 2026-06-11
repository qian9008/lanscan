package network

import (
	"log"
	"net"
	"strings"
	"sync"
)

// NetworkInfo 网络信息结构
type NetworkInfo struct {
	CIDR     string `json:"cidr"`
	IP       string `json:"ip"`
	Prefix   string `json:"prefix"`
	IsActive bool   `json:"is_active"`
}

// NetworkDetector 网络检测器
type NetworkDetector struct {
	networks []NetworkInfo
	mutex    sync.RWMutex
	once     sync.Once
}

var (
	// 全局网络检测器实例
	detector = &NetworkDetector{}
)

// GetActiveNetworks 获取活动网络列表（单例模式，只执行一次检测）
func GetActiveNetworks() []NetworkInfo {
	detector.once.Do(func() {
		detector.detectNetworks()
	})

	detector.mutex.RLock()
	defer detector.mutex.RUnlock()

	// 返回副本，避免外部修改
	result := make([]NetworkInfo, len(detector.networks))
	copy(result, detector.networks)
	return result
}

// GetNetworkPrefixes 获取网络前缀列表
func GetNetworkPrefixes() []string {
	networks := GetActiveNetworks()

	var prefixes []string
	seen := make(map[string]bool)

	for _, network := range networks {
		if network.IsActive && network.Prefix != "" {
			if !seen[network.Prefix] {
				seen[network.Prefix] = true
				prefixes = append(prefixes, network.Prefix)
			}
		}
	}

	return prefixes
}

// GetDefaultNetworkPrefix 获取默认网络前缀
func GetDefaultNetworkPrefix() string {
	prefixes := GetNetworkPrefixes()
	if len(prefixes) > 0 {
		return prefixes[0]
	}
	return "192.168.1."
}

// detectNetworks 执行网络检测（内部方法）
func (d *NetworkDetector) detectNetworks() {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	log.Printf("=== Starting Network Detection ===")

	addrs, err := net.InterfaceAddrs()
	if err != nil {
		log.Printf("Failed to get network interfaces: %v", err)
		d.networks = []NetworkInfo{}
		return
	}

	var networks []NetworkInfo
	seen := make(map[string]bool)

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				// 排除APIPA网段 (169.254.0.0/16)
				ip := ipnet.IP.To4()
				if !(ip[0] == 169 && ip[1] == 254) {
					// 检查网络接口是否活跃
					isActive := isNetworkActive(ipnet.IP)

					networkStr := ipnet.String()
					if !seen[networkStr] {
						// 提取IP前缀
						prefix := extractPrefix(ipnet.IP.String())

						network := NetworkInfo{
							CIDR:     networkStr,
							IP:       ipnet.IP.String(),
							Prefix:   prefix,
							IsActive: isActive,
						}

						networks = append(networks, network)
						seen[networkStr] = true

						log.Printf("Detected network: %s -> Prefix: %s, Active: %v",
							networkStr, prefix, isActive)
					}
				}
			}
		}
	}

	d.networks = networks
	log.Printf("Network detection completed, found %d networks", len(networks))
	log.Printf("=== Network Detection End ===")
}

// extractPrefix 从IP地址提取前缀（前3个部分）
func extractPrefix(ipStr string) string {
	parts := strings.Split(ipStr, ".")
	if len(parts) >= 3 {
		return parts[0] + "." + parts[1] + "." + parts[2] + "."
	}
	return "192.168.1."
}

// isNetworkActive 检查网络接口是否活跃
func isNetworkActive(ip net.IP) bool {
	// 简单的活跃性检查：尝试ping网关
	// 这里可以扩展更复杂的检查逻辑
	return true // 暂时返回true，后续可以实现更精确的检测
}

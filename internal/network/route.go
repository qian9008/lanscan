package network

import (
	"log"
	"net"
	"os/exec"
	"runtime"
	"strings"
)

// RouteInfo 路由信息
type RouteInfo struct {
	TargetIP  string `json:"target_ip"`
	Interface string `json:"interface"`
	Gateway   string `json:"gateway"`
	SourceIP  string `json:"source_ip"`
	RouteType string `json:"route_type"`
	IsVPN     bool   `json:"is_vpn"`
	IsCorrect bool   `json:"is_correct"`
}

// RouteChecker 路由检查器
type RouteChecker struct{}

// NewRouteChecker 创建路由检查器
func NewRouteChecker() *RouteChecker {
	return &RouteChecker{}
}

// CheckRoute 检查目标IP的路由信息
func (rc *RouteChecker) CheckRoute(targetIP string) *RouteInfo {
	route := &RouteInfo{
		TargetIP: targetIP,
	}

	switch runtime.GOOS {
	case "windows":
		route = rc.checkWindowsRoute(targetIP)
	case "linux", "darwin":
		route = rc.checkUnixRoute(targetIP)
	default:
		log.Printf("Unsupported OS for route checking: %s", runtime.GOOS)
	}

	// 检查是否为VPN路由
	route.IsVPN = rc.isVPNRoute(route.Interface, route.Gateway)

	log.Printf("Route check result - Target: %s, Interface: %s, Gateway: %s, Source IP: %s, VPN: %v",
		route.TargetIP, route.Interface, route.Gateway, route.SourceIP, route.IsVPN)

	return route
}

// checkWindowsRoute Windows系统路由检查
func (rc *RouteChecker) checkWindowsRoute(targetIP string) *RouteInfo {
	route := &RouteInfo{TargetIP: targetIP}

	// 使用 route 命令检查路由
	cmd := exec.Command("route", "print", targetIP)
	output, err := cmd.Output()
	if err != nil {
		log.Printf("Windows route check failed: %v", err)
		return route
	}

	// 解析路由输出
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, targetIP) || strings.Contains(line, "0.0.0.0") {
			fields := strings.Fields(line)
			if len(fields) >= 5 {
				// Windows route print 格式: 网络目标 网络掩码 网关 接口 跃点数
				route.Gateway = fields[2]
				route.Interface = fields[3]
				route.SourceIP = fields[3]
				route.RouteType = "System"
				break
			}
		}
	}

	// 如果没找到具体路由，检查默认路由
	if route.Gateway == "" {
		cmd = exec.Command("route", "print", "0.0.0.0")
		output, err = cmd.Output()
		if err == nil {
			lines := strings.Split(string(output), "\n")
			for _, line := range lines {
				if strings.Contains(line, "0.0.0.0") && strings.Contains(line, "0.0.0.0") {
					fields := strings.Fields(line)
					if len(fields) >= 5 {
						route.Gateway = fields[2]
						route.Interface = fields[3]
						route.SourceIP = fields[3]
						route.RouteType = "Default"
						break
					}
				}
			}
		}
	}

	return route
}

// checkUnixRoute Unix-like系统路由检查
func (rc *RouteChecker) checkUnixRoute(targetIP string) *RouteInfo {
	route := &RouteInfo{TargetIP: targetIP}

	// Linux 使用 ip route
	if runtime.GOOS == "linux" {
		cmd := exec.Command("ip", "route", "get", targetIP)
		output, err := cmd.Output()
		if err != nil {
			log.Printf("Linux route check failed: %v", err)
			return route
		}

		// 解析 ip route get 输出
		// 示例: 192.168.1.100 dev eth0 src 192.168.1.50 uid 1000
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.Contains(line, targetIP) {
				fields := strings.Fields(line)
				for i, field := range fields {
					switch field {
					case "dev":
						if i+1 < len(fields) {
							route.Interface = fields[i+1]
						}
					case "src":
						if i+1 < len(fields) {
							route.SourceIP = fields[i+1]
						}
					case "via":
						if i+1 < len(fields) {
							route.Gateway = fields[i+1]
						}
					}
				}
				route.RouteType = "System"
				break
			}
		}
	}

	// macOS 使用 route get
	if runtime.GOOS == "darwin" {
		cmd := exec.Command("route", "get", targetIP)
		output, err := cmd.Output()
		if err != nil {
			log.Printf("macOS route check failed: %v", err)
			return route
		}

		// 解析 route get 输出
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				switch fields[0] {
				case "interface:":
					route.Interface = fields[1]
				case "gateway:":
					route.Gateway = fields[1]
				case "src:":
					route.SourceIP = fields[1]
				}
			}
		}
		route.RouteType = "System"
	}

	return route
}

// isVPNRoute 检查是否为VPN路由
func (rc *RouteChecker) isVPNRoute(interfaceName, gateway string) bool {
	// 常见VPN接口名称前缀
	vpnPrefixes := []string{
		"tun", "tap", "ppp", "vpn", "utun", "ipsec",
		"wg", "wireguard", "openvpn", "nordlynx",
	}

	// 检查接口名称
	for _, prefix := range vpnPrefixes {
		if strings.Contains(strings.ToLower(interfaceName), prefix) {
			return true
		}
	}

	// 检查网关IP是否为VPN网段
	if gateway != "" {
		vpnNetworks := []string{
			"10.8.0.", "10.9.0.", "10.10.0.", // OpenVPN常见网段
			"192.168.8.", "192.168.9.", // 其他VPN网段
		}

		for _, vpnNet := range vpnNetworks {
			if strings.HasPrefix(gateway, vpnNet) {
				return true
			}
		}
	}

	return false
}

// ValidateRoute 验证路由是否正确
func (rc *RouteChecker) ValidateRoute(targetIP, expectedInterface string) bool {
	route := rc.CheckRoute(targetIP)

	// 如果没有指定期望接口，认为路由正确
	if expectedInterface == "" {
		return true
	}

	// 检查接口是否匹配
	isCorrect := strings.Contains(route.Interface, expectedInterface) ||
		strings.Contains(expectedInterface, route.Interface)

	route.IsCorrect = isCorrect

	if !isCorrect {
		log.Printf("Route validation failed - Target: %s, Expected interface: %s, Actual interface: %s",
			targetIP, expectedInterface, route.Interface)
	}

	return isCorrect
}

// GetLocalInterfaceForIP 获取本地IP对应的网络接口
func (rc *RouteChecker) GetLocalInterfaceForIP(targetIP string) string {
	// 获取所有网络接口
	interfaces, err := net.Interfaces()
	if err != nil {
		log.Printf("Failed to get network interfaces: %v", err)
		return ""
	}

	targetAddr := net.ParseIP(targetIP)
	if targetAddr == nil {
		return ""
	}

	// 遍历所有接口，找到包含目标IP的接口
	for _, iface := range interfaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.To4() != nil {
				// 检查是否在同一网段
				if ipnet.Contains(targetAddr) {
					return iface.Name
				}
			}
		}
	}

	return ""
}

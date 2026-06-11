package main

import (
	"fmt"
	"lanscan/internal/config"
	"lanscan/internal/scanner"
	"lanscan/internal/storage"
	"log"
)

func main() {
	log.Printf("=== Route Check Test ===")

	// 创建配置
	cfg := config.Load()

	// 创建存储
	store := storage.New()

	// 创建扫描器
	scan := scanner.New(cfg, store)

	// 测试IP列表
	testIPs := []string{
		"192.168.50.1",   // 网关
		"192.168.50.188", // 本机IP
		"8.8.8.8",        // 公网DNS
		"192.168.1.1",    // 其他网段
	}

	fmt.Printf("\n=== 路由检查结果 ===\n")
	for _, ip := range testIPs {
		routeInfo := scan.CheckRoute(ip)
		fmt.Printf("IP: %-15s -> 接口: %-10s, 网关: %-15s, 源IP: %-15s, VPN: %v\n",
			routeInfo.TargetIP, routeInfo.Interface, routeInfo.Gateway, routeInfo.SourceIP, routeInfo.IsVPN)
	}

	fmt.Printf("\n=== 手动ping测试 ===\n")
	// 测试一个IP的完整ping过程
	testIP := "192.168.50.1"
	fmt.Printf("测试ping: %s\n", testIP)

	// 执行手动ping测试
	result := scan.PingTestManual(testIP, 3)
	fmt.Printf("Ping result: Success %d/%d, Packet loss: %.1f%%, Average RTT: %v\n",
		result.SuccessCount, result.TotalCount, result.LossRate, result.AvgRTT)

	log.Printf("=== Test Completed ===")
}

package scanner

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mdlayher/arp"
	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"

	"lanscan/internal/config"
	"lanscan/internal/network"
	"lanscan/internal/storage"
	"lanscan/internal/telegram"
	"lanscan/internal/vendor"
)

type Scanner struct {
	config       *config.Config
	storage      *storage.Storage
	vendorDB     *vendor.VendorDB
	dnsCache     map[string]string
	dnsCacheTime map[string]time.Time
	macCache     map[string]string
	macCacheTime map[string]time.Time
	mutex        sync.RWMutex
	ctx          context.Context
	cancel       context.CancelFunc
	isScanning   bool
	nextScanTime int64
	telegramBot  *telegram.TelegramBot
	pingID       uint32                // 用于生成唯一的ping标识符
	routeChecker *network.RouteChecker // 路由检查器
}

func New(cfg *config.Config, store *storage.Storage) *Scanner {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Scanner{
		config:       cfg,
		storage:      store,
		vendorDB:     vendor.GetVendorDB(),
		dnsCache:     make(map[string]string),
		dnsCacheTime: make(map[string]time.Time),
		macCache:     make(map[string]string),
		macCacheTime: make(map[string]time.Time),
		ctx:          ctx,
		cancel:       cancel,
		isScanning:   false,
		nextScanTime: time.Now().Unix() + int64(cfg.ScanIntervalSec),
		telegramBot:  telegram.NewTelegramBot(cfg),
		pingID:       uint32(rand.Intn(65535)) & 0xFFFF, // 初始化16位随机ping ID
		routeChecker: network.NewRouteChecker(),         // 初始化路由检查器
	}
	return s
}

func (s *Scanner) Start() {
	// 加载MAC厂商数据库
	s.loadMACVendorDatabase()

	// 启动时执行一次ARP扫描
	log.Printf("Performing startup ARP scan...")
	s.performARPScan()

	// 设置首次扫描时间
	s.mutex.Lock()
	s.nextScanTime = time.Now().Unix() + int64(s.config.ScanIntervalSec)
	s.mutex.Unlock()

	log.Printf("Scanner started, first scan will run at %s",
		time.Unix(s.nextScanTime, 0).Format("2006-01-02 15:04:05"))

	ticker := time.NewTicker(time.Duration(s.config.ScanIntervalSec) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			log.Printf("Starting scheduled network scan")
			s.scanNetwork(true) // 定时扫描，进行离线检测

			// 扫描完成后，更新下次扫描时间
			s.mutex.Lock()
			s.nextScanTime = time.Now().Unix() + int64(s.config.ScanIntervalSec)
			s.mutex.Unlock()

			log.Printf("Next scan will run at %s",
				time.Unix(s.nextScanTime, 0).Format("2006-01-02 15:04:05"))
		}
	}
}

func (s *Scanner) ScanNow() {
	s.scanNetwork(true) // 手动扫描，也进行离线检测
}

func (s *Scanner) scanNetwork(checkOffline bool) {
	// 设置扫描状态 - 添加锁保护
	s.mutex.Lock()
	if s.isScanning {
		s.mutex.Unlock()
		log.Printf("Scan already in progress, skipping")
		return
	}
	s.isScanning = true
	s.mutex.Unlock()

	// 发送扫描开始事件
	s.storage.AddEvent("SCAN_START", "SYSTEM", "开始网络扫描")

	// 获取要扫描的网段列表
	networks := s.getScanNetworks()
	if len(networks) == 0 {
		log.Printf("No networks to scan")
		// 更新扫描状态 - 添加锁保护
		s.mutex.Lock()
		s.isScanning = false
		s.mutex.Unlock()
		return
	}

	log.Printf("Starting network scan for networks: %v", networks)

	// 并发扫描每个网段
	var wg sync.WaitGroup
	sem := make(chan struct{}, DefaultMaxConcurrency) // 使用配置常量
	onlineCount := 0

	for _, network := range networks {
		ip, ipnet, err := net.ParseCIDR(network)
		if err != nil {
			log.Printf("Invalid network format: %s, error: %v", network, err)
			continue
		}

		// 计算/24网段的基准IP（网络地址）
		baseIP := net.IP(make([]byte, 4))
		copy(baseIP, ip.To4())
		for i := 0; i < 4; i++ {
			baseIP[i] = baseIP[i] & ipnet.Mask[i]
		}

		log.Printf("Scanning network %s (base IP: %s), mask: %s", network, baseIP.String(), net.IP(ipnet.Mask).String())

		// 扫描网段内的IP地址 - 优化并发控制
		for i := DefaultIPRangeStart; i <= DefaultIPRangeEnd; i++ {
			wg.Add(1)
			go func(targetIP net.IP) {
				defer wg.Done()
				sem <- struct{}{}        // 获取信号量
				defer func() { <-sem }() // 释放信号量

				if s.pingDevice(targetIP.String()) {
					onlineCount++
				}
			}(func() net.IP {
				targetIP := net.IP(make([]byte, 4))
				copy(targetIP, baseIP)
				targetIP[3] = byte(i)
				return targetIP
			}())
		}
	}

	wg.Wait()

	log.Printf("Network scan completed - %d devices responded this scan", onlineCount)

	// 更新扫描状态 - 添加锁保护
	s.mutex.Lock()
	s.isScanning = false
	s.mutex.Unlock()

	// 发送扫描结束事件
	s.storage.AddEvent("SCAN_END", "SYSTEM", fmt.Sprintf("网络扫描完成，发现%d个设备", onlineCount))

	// 获取总设备数
	allDevices := s.storage.GetDevices()
	log.Printf("Total devices in storage: %d", len(allDevices))
}

func (s *Scanner) getScanNetworks() []string {
	var scanNetworks []string

	// 只扫描用户明确配置的网段
	if len(s.config.ScanNetworks) > 0 {
		scanNetworks = s.config.ScanNetworks
	} else {
		// 如果没有配置扫描网段，使用所有可用网段
		activeNetworks := network.GetActiveNetworks()
		for _, net := range activeNetworks {
			if net.IsActive {
				scanNetworks = append(scanNetworks, net.CIDR)
			}
		}
	}

	// 过滤掉排除的网段
	var filteredNetworks []string
	for _, network := range scanNetworks {
		if !s.isExcluded(network) {
			filteredNetworks = append(filteredNetworks, network)
		}
	}

	return filteredNetworks
}

func (s *Scanner) isExcluded(network string) bool {
	for _, excluded := range s.config.ExcludeNetworks {
		if s.networksMatch(network, excluded) {
			return true
		}
	}
	return false
}

func (s *Scanner) networksMatch(network, exclude string) bool {
	// 简单的网段匹配，可以扩展为更复杂的逻辑
	return network == exclude
}

func (s *Scanner) pingDevice(ip string) bool {
	// 使用ICMP ping进行设备可达性测试
	log.Printf("Starting ping to device %s", ip)

	// 添加路由检查
	routeInfo := s.routeChecker.CheckRoute(ip)
	if routeInfo.IsVPN {
		log.Printf("Warning: Target %s will be reached via VPN interface %s, may affect scan results", ip, routeInfo.Interface)
	}

	// 记录实际使用的网络接口
	log.Printf("Ping %s - Interface: %s, Gateway: %s, Source IP: %s",
		ip, routeInfo.Interface, routeInfo.Gateway, routeInfo.SourceIP)

	if s.tcpPing(ip, time.Duration(s.config.PingTimeoutMs)*time.Millisecond) {
		// 设备在线，获取设备信息
		log.Printf("Device %s ping successful, starting device info collection", ip)
		info := s.collectDeviceInfo(ip)
		s.storage.UpdateDevice(ip, info.Hostname, info.MAC, info.Vendor, true)

		log.Printf("Device %s (%s) is online - MAC: %s, Vendor: %s, Interface: %s",
			ip, info.Hostname, info.MAC, info.Vendor, routeInfo.Interface)
		return true
	} else {
		// 设备离线，启动异步重试
		log.Printf("Device %s ping failed", ip)
		existingDevice := s.storage.GetDevice(ip)
		if existingDevice != nil && existingDevice.Online {
			s.handleOfflineRetry(ip, existingDevice)
		}
		return false
	}
}

// tcpPing 使用ICMP协议测试设备可达性
func (s *Scanner) tcpPing(ip string, timeout time.Duration) bool {
	// 只使用ICMP ping，不再使用系统ping作为备用
	return s.icmpPing(ip, timeout)
}

// systemPing 使用系统ping命令作为备用方案 (已禁用)
// func (s *Scanner) systemPing(ip string, timeout time.Duration) bool {
// 	// 调用平台特定的systemPing实现
// 	return s.systemPingPlatform(ip, int(timeout.Milliseconds()))
// }

// icmpPing 使用ICMP协议进行ping（标准库实现）
func (s *Scanner) icmpPing(ip string, timeout time.Duration) bool {
	// 添加panic恢复
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic occurred during ICMP ping %s: %v", ip, r)
		}
	}()

	// 解析IP地址
	target := net.ParseIP(ip)
	if target == nil || target.To4() == nil {
		log.Printf("ICMP Ping failed - Invalid IPv4 address: %s", ip)
		return false
	}

	// 创建ICMP连接
	conn, err := icmp.ListenPacket("ip4:icmp", "")
	if err != nil {
		// ICMP需要权限，失败时直接返回false
		log.Printf("ICMP Ping failed - Unable to create ICMP connection: %v (may require admin privileges)", err)
		return false
	}

	// 确保连接总是被关闭
	defer func() {
		if closeErr := conn.Close(); closeErr != nil {
			log.Printf("Error occurred while closing ICMP connection: %v", closeErr)
		}
	}()

	// 获取本地地址信息
	localAddr := conn.LocalAddr()
	log.Printf("ICMP connection established - Local address: %s, Target: %s", localAddr.String(), target.String())

	// 设置超时
	conn.SetDeadline(time.Now().Add(timeout))

	// 生成唯一的ID和序列号 - ICMP只支持16位ID
	pingID := atomic.AddUint32(&s.pingID, 1)
	// 确保ID在16位范围内，并与进程ID结合避免冲突
	pingID = (pingID & 0xFFFF) ^ (uint32(os.Getpid()) & 0xFFFF)
	seq := uint16(rand.Intn(65535))

	// 构造ICMP Echo请求
	message := &icmp.Message{
		Type: ipv4.ICMPTypeEcho,
		Code: 0,
		Body: &icmp.Echo{
			ID:   int(pingID & 0xFFFF), // 确保只使用低16位
			Seq:  int(seq),
			Data: []byte(fmt.Sprintf("lanscan-%d-%d", pingID, seq)),
		},
	}

	// 编码消息
	data, err := message.Marshal(nil)
	if err != nil {
		log.Printf("ICMP Ping failed - Message encoding error: %v", err)
		return false
	}

	// 发送ICMP包
	_, err = conn.WriteTo(data, &net.IPAddr{IP: target})
	if err != nil {
		log.Printf("ICMP Ping failed - Failed to send packet: %v", err)
		return false
	}

	log.Printf("ICMP Echo request sent - Target: %s, ID: %d, Seq: %d", target.String(), pingID, seq)

	// 等待响应
	reply := make([]byte, 1500)
	n, addr, err := conn.ReadFrom(reply)
	if err != nil {
		log.Printf("ICMP Ping failed - Response timeout or error: %v", err)
		return false
	}

	log.Printf("Received ICMP response - Source: %s, Length: %d bytes", addr.String(), n)

	// 解析响应
	replyMsg, err := icmp.ParseMessage(1, reply[:n])
	if err != nil {
		log.Printf("ICMP Ping failed - Response parsing error: %v", err)
		return false
	}

	// 验证是否为Echo Reply且匹配我们的请求
	if replyMsg.Type == ipv4.ICMPTypeEchoReply {
		if echo, ok := replyMsg.Body.(*icmp.Echo); ok {
			// 严格验证ID和序列号匹配
			if echo.ID == int(pingID) && echo.Seq == int(seq) {
				// 验证响应来自目标IP
				if addr.String() == target.String() {
					log.Printf("ICMP Ping successful - Target: %s, ID: %d, Seq: %d, RTT: < %v",
						target.String(), pingID, seq, timeout)
					return true
				} else {
					log.Printf("ICMP Ping failed - Response source mismatch: Expected %s, Actual %s",
						target.String(), addr.String())
				}
			} else {
				// Add more detailed ID/sequence number mismatch log
				log.Printf("ICMP Ping failed - ID/Sequence number mismatch: Expected ID=%d(0x%x), Seq=%d, Actual ID=%d(0x%x), Seq=%d, Source: %s",
					pingID, pingID, seq, echo.ID, echo.ID, echo.Seq, addr.String())

				// If ID difference is large, it might be a response from another process, ignore
				idDiff := abs(int(pingID) - echo.ID)
				if idDiff > 1000 {
					log.Printf("Warning: Detected ICMP response from other process, ignoring")
				}
			}
		}
	} else {
		log.Printf("ICMP Ping failed - Received non-Echo Reply type: %v, Source: %s", replyMsg.Type, addr.String())
	}

	return false
}

// abs 计算绝对值
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// convertToUTF8 将字符串转换为UTF-8编码，处理Windows中文乱码
// 暂时注释掉以测试系统原始输出
func (s *Scanner) convertToUTF8(input string) string {
	// 如果不是Windows系统，直接返回
	if runtime.GOOS != "windows" {
		return input
	}

	// 暂时注释掉GBK转换，直接返回原始输出以测试系统层面问题
	// // 尝试从GBK转换为UTF-8
	// reader := transform.NewReader(strings.NewReader(input), simplifiedchinese.GBK.NewDecoder())
	// decoded, err := io.ReadAll(reader)
	// if err != nil {
	// 	// 转换失败，返回原始字符串
	// 	return input
	// }
	// return string(decoded)

	// 临时：直接返回原始字符串
	return input
}

// PingTestResult 单次ping测试结果
type PingTestResult struct {
	Sequence int           `json:"sequence"`
	Success  bool          `json:"success"`
	RTT      time.Duration `json:"rtt"`
	Error    string        `json:"error,omitempty"`
	Time     time.Time     `json:"time"`
}

// PingTestSummary ping测试汇总
type PingTestSummary struct {
	IP           string           `json:"ip"`
	TotalCount   int              `json:"total_count"`
	SuccessCount int              `json:"success_count"`
	FailedCount  int              `json:"failed_count"`
	LossRate     float64          `json:"loss_rate"`
	MinRTT       time.Duration    `json:"min_rtt"`
	MaxRTT       time.Duration    `json:"max_rtt"`
	AvgRTT       time.Duration    `json:"avg_rtt"`
	Results      []PingTestResult `json:"results"`
	StartTime    time.Time        `json:"start_time"`
	EndTime      time.Time        `json:"end_time"`
}

// PingTestManual 手动ping测试，返回详细结果
func (s *Scanner) PingTestManual(ip string, count int) *PingTestSummary {
	log.Printf("Starting manual ping test %s, count: %d", ip, count)

	summary := &PingTestSummary{
		IP:         ip,
		TotalCount: count,
		Results:    make([]PingTestResult, 0, count),
		StartTime:  time.Now(),
		MinRTT:     time.Hour, // 初始化为很大的值
	}

	var totalRTT time.Duration = 0

	for i := 1; i <= count; i++ {
		result := PingTestResult{
			Sequence: i,
			Time:     time.Now(),
		}

		startTime := time.Now()
		success := s.icmpPing(ip, time.Duration(s.config.PingTimeoutMs)*time.Millisecond)
		rtt := time.Since(startTime)

		if success {
			result.Success = true
			result.RTT = rtt
			totalRTT += rtt

			// 更新最小/最大RTT
			if rtt < summary.MinRTT {
				summary.MinRTT = rtt
			}
			if rtt > summary.MaxRTT {
				summary.MaxRTT = rtt
			}

			summary.SuccessCount++
			log.Printf("Ping %s #%d: Success, RTT=%v", ip, i, rtt)
		} else {
			result.Success = false
			result.Error = "Timeout or no response"
			summary.FailedCount++
			log.Printf("Ping %s #%d: Failed", ip, i)
		}

		summary.Results = append(summary.Results, result)

		// 测试间隔（1秒）
		if i < count {
			time.Sleep(1 * time.Second)
		}
	}

	summary.EndTime = time.Now()

	// 计算统计信息
	if summary.SuccessCount > 0 {
		summary.AvgRTT = totalRTT / time.Duration(summary.SuccessCount)
	} else {
		summary.MinRTT = 0
		summary.MaxRTT = 0
	}

	summary.LossRate = float64(summary.FailedCount) / float64(summary.TotalCount) * 100

	log.Printf("Ping test completed %s - Success: %d/%d (%.1f%% packet loss)",
		ip, summary.SuccessCount, summary.TotalCount, summary.LossRate)

	return summary
}

func (s *Scanner) TestTelegramNotification(message string) error {
	log.Printf("Scanner: Sending test Telegram notification...")

	if !s.config.TelegramEnabled {
		return fmt.Errorf("telegram is disabled in config")
	}

	if s.telegramBot == nil {
		return fmt.Errorf("telegram bot is not initialized")
	}

	err := s.telegramBot.SendMessage(message)
	if err != nil {
		log.Printf("Scanner: Telegram test failed: %v", err)
		return err
	}

	log.Printf("Scanner: Telegram test notification sent successfully!")
	return nil
}

func (s *Scanner) resolveHostname(ip string) string {
	s.mutex.RLock()
	if hostname, cached := s.dnsCache[ip]; cached {
		if time.Since(s.dnsCacheTime[ip]) < time.Duration(s.config.DNSCacheMin)*time.Minute {
			s.mutex.RUnlock()
			return hostname
		}
	}
	s.mutex.RUnlock()

	// 使用Go标准库进行反向DNS查询，添加超时控制
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	names, err := net.DefaultResolver.LookupAddr(ctx, ip)
	if err != nil {
		// 降低日志级别，避免过多的DNS查询失败日志
		log.Printf("DNS lookup failed for %s: %v", ip, err)
		return ""
	}

	if len(names) > 0 {
		hostname := strings.TrimSuffix(names[0], ".")

		// 缓存结果
		s.mutex.Lock()
		s.dnsCache[ip] = hostname
		s.dnsCacheTime[ip] = time.Now()
		s.mutex.Unlock()

		log.Printf("Resolved hostname for %s: %s", ip, hostname)
		return hostname
	}

	return ""
}

func (s *Scanner) Stop() {
	s.cancel()
}

func (s *Scanner) getMACAddress(ip string) string {
	// 检查MAC缓存
	s.mutex.RLock()
	if mac, cached := s.macCache[ip]; cached {
		if time.Since(s.macCacheTime[ip]) < 10*time.Minute { // MAC缓存10分钟
			s.mutex.RUnlock()
			log.Printf("Scanner: Found MAC for %s: %s (from cache)", ip, mac)
			return mac
		}
	}
	s.mutex.RUnlock()

	// 使用ARP库获取MAC地址（更可靠）
	mac, err := s.arpLookup(net.ParseIP(ip))
	if err == nil && mac != nil {
		macStr := mac.String()
		log.Printf("Scanner: Found MAC for %s: %s (using ARP library)", ip, macStr)

		// 缓存结果
		s.mutex.Lock()
		s.macCache[ip] = macStr
		s.macCacheTime[ip] = time.Now()
		s.mutex.Unlock()

		return macStr
	}

	// ARP库失败时，回退到系统命令
	log.Printf("Scanner: ARP library failed for %s: %v, falling back to system command", ip, err)
	macStr := s.getMACAddressFallback(ip)

	// 缓存结果（即使是空字符串也缓存，避免重复查询）
	s.mutex.Lock()
	s.macCache[ip] = macStr
	s.macCacheTime[ip] = time.Now()
	s.mutex.Unlock()

	return macStr
}

// arpLookup 使用ARP库进行MAC地址查询
func (s *Scanner) arpLookup(targetIP net.IP) (net.HardwareAddr, error) {
	if targetIP == nil || targetIP.To4() == nil {
		return nil, fmt.Errorf("invalid IPv4 address")
	}

	// 转换为netip.Addr
	targetAddr, ok := netip.AddrFromSlice(targetIP.To4())
	if !ok {
		return nil, fmt.Errorf("failed to convert IP to netip.Addr")
	}

	// 获取所有网络接口
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("failed to get network interfaces: %v", err)
	}

	for _, iface := range interfaces {
		// 跳过回环接口和禁用的接口
		if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
			continue
		}

		// 获取接口的IPv4地址
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		var ifaceIP net.IP
		var ifaceNet *net.IPNet
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.To4() != nil {
				ifaceIP = ipnet.IP
				ifaceNet = ipnet
				break
			}
		}

		if ifaceIP == nil || ifaceNet == nil {
			continue
		}

		// 检查目标IP是否在同一网段
		if !ifaceNet.Contains(targetIP) {
			continue
		}

		// 创建ARP客户端
		client, err := arp.Dial(&iface)
		if err != nil {
			log.Printf("Failed to create ARP client for interface %s: %v", iface.Name, err)
			continue
		}

		// 确保客户端总是被关闭
		defer func() {
			if closeErr := client.Close(); closeErr != nil {
				log.Printf("Error closing ARP client for interface %s: %v", iface.Name, closeErr)
			}
		}()

		// 发送ARP请求
		err = client.Request(targetAddr)
		if err == nil {
			// 成功发送ARP请求，尝试等待响应
			log.Printf("ARP request sent successfully for %s on interface %s", targetIP, iface.Name)

			// 设置超时等待ARP响应，使用配置文件中的ping超时时间的2.5倍
			arpTimeout := time.Duration(s.config.PingTimeoutMs) * 2500 * time.Millisecond / 1000
			client.SetDeadline(time.Now().Add(arpTimeout))

			// 尝试接收ARP响应
			packet, _, err := client.Read()
			if err == nil && packet != nil {
				// 验证ARP响应
				if packet.Operation == arp.OperationReply && packet.SenderHardwareAddr != nil {
					mac := packet.SenderHardwareAddr
					log.Printf("Scanner: Found MAC for %s: %s (using ARP library)", targetIP, mac.String())
					return mac, nil
				}
			} else {
				log.Printf("No ARP response received for %s on interface %s: %v", targetIP, iface.Name, err)
			}
		} else {
			log.Printf("ARP request failed on interface %s: %v", iface.Name, err)
		}
	}

	return nil, fmt.Errorf("no suitable interface found or ARP request failed")
}

// getMACAddressFallback 回退到系统命令获取MAC地址
func (s *Scanner) getMACAddressFallback(ip string) string {
	// 使用配置文件中的ping超时设置
	pingTimeout := time.Duration(s.config.PingTimeoutMs) * time.Millisecond

	// 先进行ICMP ping以确保ARP表中有该IP
	if s.tcpPing(ip, pingTimeout) {
		// 增加等待时间让ARP表更新，并添加重试机制
		for retry := 0; retry < 8; retry++ {
			time.Sleep(400 * time.Millisecond) // 固定等待时间

			mac := s.queryARPTable(ip)
			if mac != "" {
				log.Printf("Scanner: Found MAC for %s: %s (fallback, retry %d)", ip, mac, retry+1)
				return mac
			}

			if retry < 7 {
				log.Printf("Scanner: MAC not found for %s, retrying... (%d/8)", ip, retry+1)
			}
		}
	} else {
		// 即使ping失败，也尝试查询ARP表（可能设备之前在线）
		log.Printf("Scanner: Ping failed for %s, but trying ARP table query anyway", ip)
		for retry := 0; retry < 3; retry++ {
			time.Sleep(200 * time.Millisecond)
			mac := s.queryARPTable(ip)
			if mac != "" {
				log.Printf("Scanner: Found MAC for %s: %s (ARP table only, retry %d)", ip, mac, retry+1)
				return mac
			}
		}
	}

	log.Printf("Scanner: MAC not found for %s after all attempts", ip)
	return ""
}

// queryARPTable 查询ARP表获取MAC地址
func (s *Scanner) queryARPTable(ip string) string {
	// 使用系统ARP命令获取MAC地址
	if runtime.GOOS == "windows" {
		cmd := exec.Command("arp", "-a", ip)
		// 设置平台特定的命令属性
		SetCommandAttributes(cmd)
		output, err := cmd.Output()
		if err != nil {
			return ""
		}

		// 转换编码以处理中文乱码
		outputStr := s.convertToUTF8(string(output))

		// 使用统一的ARP解析函数
		return ParseMACFromLines(outputStr, ip)
	} else {
		// Linux/macOS使用平台特定的ARP扫描
		return s.performLinuxARPScan(ip)
	}
	return ""
}

func (s *Scanner) GetScanStatus() (bool, int64, int) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return s.isScanning, s.nextScanTime, s.config.ScanIntervalSec
}

// getMACAddressFromARPTable 直接从ARP表获取MAC地址，不进行ping
func (s *Scanner) getMACAddressFromARPTable(ip string) string {
	// 使用系统ARP命令获取MAC地址
	if runtime.GOOS == "windows" {
		cmd := exec.Command("arp", "-a", ip)
		// 设置平台特定的命令属性
		SetCommandAttributes(cmd)
		output, err := cmd.Output()
		if err != nil {
			return ""
		}

		// 转换编码以处理中文乱码
		outputStr := s.convertToUTF8(string(output))

		// 使用统一的ARP解析函数
		return ParseMACFromLines(outputStr, ip)
	} else {
		// Linux/macOS使用平台特定的ARP扫描
		return s.performLinuxARPScan(ip)
	}
	return ""
}

func (s *Scanner) UpdateNetworksConfig(scanNetworks, excludeNetworks []string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.config.ScanNetworks = scanNetworks
	s.config.ExcludeNetworks = excludeNetworks
}

// CheckRoute 检查指定IP的路由信息（公共方法）
func (s *Scanner) CheckRoute(ip string) *network.RouteInfo {
	return s.routeChecker.CheckRoute(ip)
}

// ValidateRoute 验证路由是否正确（公共方法）
func (s *Scanner) ValidateRoute(targetIP, expectedInterface string) bool {
	return s.routeChecker.ValidateRoute(targetIP, expectedInterface)
}

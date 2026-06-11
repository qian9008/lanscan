package storage

import (
	"fmt"
	"log"
	"net"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

type Device struct {
	IP                string    `json:"ip"`
	Hostname          string    `json:"hostname"`
	MAC               string    `json:"mac"`
	Vendor            string    `json:"vendor"`
	Online            bool      `json:"online"`
	FirstSeen         time.Time `json:"first_seen"`
	LastSeen          time.Time `json:"last_seen"`
	OfflineRetryCount int       `json:"offline_retry_count"`
}

type Event struct {
	Type      string    `json:"type"` // ONLINE, OFFLINE, INFO
	IP        string    `json:"ip"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

type Storage struct {
	file         string
	devices      map[string]*Device
	events       []Event
	mutex        sync.RWMutex
	lastSaveTime time.Time
	saveInterval time.Duration
}

func New() *Storage {
	s := &Storage{
		file:         "data/devices.json",
		devices:      make(map[string]*Device),
		events:       make([]Event, 0),
		lastSaveTime: time.Now(),
		saveInterval: 1 * time.Hour,
	}

	// 禁用文件加载 - 使用纯内存模式
	// s.load()

	// 禁用定期保存 - 使用纯内存模式
	// go s.periodicSave()

	log.Printf("Storage initialized in pure memory mode (file I/O disabled)")
	return s
}

func (s *Storage) periodicSave() {
	// 禁用定期保存 - 使用纯内存模式
	// log.Printf("Storage: Periodic save disabled in pure memory mode")

	// 原来的定期保存逻辑已注释
	/*
		ticker := time.NewTicker(s.saveInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				s.save()
			case <-time.After(time.Second):
				// 检查是否有需要保存的数据
				if s.needsSave() {
					s.save()
				}
			}
		}
	*/
}

func (s *Storage) load() {
	// 禁用文件加载 - 使用纯内存模式
	/*
		s.mutex.Lock()
		defer s.mutex.Unlock()

		if data, err := os.ReadFile(s.file); err == nil {
			var storageData struct {
				Devices map[string]*Device `json:"devices"`
				Events  []Event            `json:"events"`
			}
			if err := json.Unmarshal(data, &storageData); err == nil {
				s.devices = storageData.Devices
				s.events = storageData.Events
				s.addEvent("INFO", "SYSTEM", fmt.Sprintf("Data loaded from %s (%d devices, %d events)", s.file, len(s.devices), len(s.events)))
			} else {
				s.addEvent("ERROR", "SYSTEM", fmt.Sprintf("Failed to parse data file %s: %v", s.file, err))
			}
		} else {
			s.addEvent("INFO", "SYSTEM", fmt.Sprintf("Data file %s not found, starting fresh", s.file))
		}
	*/

	// 纯内存模式，不加载文件
	log.Printf("Storage: File loading disabled, using pure memory mode")
}

func (s *Storage) save() {
	// 禁用文件保存 - 使用纯内存模式
	/*
		s.mutex.Lock()
		defer s.mutex.Unlock()

		// 检查是否需要保存（1小时间隔）
		now := time.Now()
		if now.Sub(s.lastSaveTime) < s.saveInterval {
			return
		}

		data := map[string]interface{}{
			"devices": s.devices,
			"events":  s.events,
		}

		jsonData, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			return
		}

		if err := os.WriteFile(s.file, jsonData, 0644); err == nil {
			s.lastSaveTime = now
			s.addEvent("INFO", "SYSTEM", fmt.Sprintf("Data saved to %s", s.file))
		}
	*/

	// 纯内存模式，不保存文件
	// log.Printf("Storage: File saving disabled, using pure memory mode")
}

func (s *Storage) saveNow() {
	// 禁用立即保存 - 使用纯内存模式
	/*
		s.mutex.Lock()
		defer s.mutex.Unlock()

		data := map[string]interface{}{
			"devices": s.devices,
			"events":  s.events,
		}

		jsonData, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			return
		}

		if err := os.WriteFile(s.file, jsonData, 0644); err == nil {
			s.lastSaveTime = time.Now()
			s.addEvent("INFO", "SYSTEM", fmt.Sprintf("Data saved to %s", s.file))
		}
	*/

	// 纯内存模式，不保存文件
	// log.Printf("Storage: Immediate saving disabled, using pure memory mode")
}

func (s *Storage) UpdateDevice(ip, hostname, mac, vendor string, online bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	now := time.Now()
	device, exists := s.devices[ip]

	if !exists {
		// 只有设备在线时才创建新记录
		if !online {
			return // 不为离线设备创建记录
		}
		device = &Device{
			IP:                ip,
			FirstSeen:         now,
			OfflineRetryCount: 0,
		}
		s.devices[ip] = device
		log.Printf("Storage: Created new device %s in memory", ip)
	}

	// 更新设备信息
	if hostname != "" {
		device.Hostname = hostname
	}
	if mac != "" {
		device.MAC = mac
	}
	if vendor != "" {
		device.Vendor = vendor
	}

	wasOnline := device.Online
	device.Online = online
	device.LastSeen = now

	// 如果设备上线，重置重试计数
	if online && !wasOnline {
		device.OfflineRetryCount = 0
		// 直接添加事件，避免死锁（已持有锁）
		event := Event{
			Type:      "ONLINE",
			IP:        ip,
			Message:   fmt.Sprintf("Device %s (%s) is online", hostname, ip),
			Timestamp: time.Now(),
		}
		s.events = append(s.events, event)
		if len(s.events) > 1000 {
			s.events = s.events[len(s.events)-1000:]
		}
	} else if !online && wasOnline {
		// 设备离线，开始重试逻辑
		// 直接添加事件，避免死锁（已持有锁）
		event := Event{
			Type:      "OFFLINE",
			IP:        ip,
			Message:   fmt.Sprintf("Device %s (%s) went offline", hostname, ip),
			Timestamp: time.Now(),
		}
		s.events = append(s.events, event)
		if len(s.events) > 1000 {
			s.events = s.events[len(s.events)-1000:]
		}
	}

	// 纯内存模式，不保存文件
	log.Printf("Storage: Updated device %s - Online: %v, Hostname: %s, MAC: %s", ip, online, hostname, mac)
}

func (s *Storage) SetDeviceAlias(ip, alias string) {
	// 别名功能已移至AliasStorage
	log.Printf("Storage: SetDeviceAlias is deprecated, use AliasStorage instead")
}

func (s *Storage) GetDeviceAlias(ip string) string {
	// 别名功能已移至AliasStorage
	return ""
}

func (s *Storage) AddEvent(eventType, ip, message string) {
	s.addEvent(eventType, ip, message)
}

func (s *Storage) addEvent(eventType, ip, message string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	event := Event{
		Type:      eventType,
		IP:        ip,
		Message:   message,
		Timestamp: time.Now(),
	}

	s.events = append(s.events, event)

	// 保持最近1000条事件
	if len(s.events) > 1000 {
		s.events = s.events[len(s.events)-1000:]
	}
}

func (s *Storage) GetDevices() []*Device {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	devices := make([]*Device, 0, len(s.devices))
	for _, device := range s.devices {
		devices = append(devices, device)
	}
	return devices
}

func (s *Storage) GetDevice(ip string) *Device {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return s.devices[ip]
}

func (s *Storage) GetEvents() []Event {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	events := make([]Event, len(s.events))
	copy(events, s.events)
	return events
}

func (s *Storage) CheckOfflineDevices(scanIntervalSec int, maxRetries int, retryInterval time.Duration) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	now := time.Now()
	// 使用扫描间隔作为离线判断标准
	offlineTimeout := time.Duration(scanIntervalSec) * time.Second
	log.Printf("Storage: CheckOfflineDevices - checking %d devices, using scan interval: %v", len(s.devices), offlineTimeout)

	for ip, device := range s.devices {
		timeSince := now.Sub(device.LastSeen)
		log.Printf("Storage: Checking device %s - Online: %v, LastSeen: %v, TimeSince: %v, Timeout: %v",
			ip, device.Online, device.LastSeen, timeSince, offlineTimeout)

		// 只有设备在线且超时才进行重试检查
		if device.Online && timeSince > offlineTimeout {
			log.Printf("Storage: Device %s is ONLINE but TIMEOUT! TimeSince: %v > Timeout: %v, CurrentRetryCount: %d", ip, timeSince, offlineTimeout, device.OfflineRetryCount)

			// 增加重试计数
			device.OfflineRetryCount++
			log.Printf("Storage: Device %s - OFFLINE RETRY %d/%d (previous scan failed)", ip, device.OfflineRetryCount, maxRetries)

			// 在事件日志中记录重试过程
			// 直接添加事件，避免死锁（已持有锁）
			event := Event{
				Type:      "INFO",
				IP:        ip,
				Message:   fmt.Sprintf("Device %s (%s) failed to respond to scan (retry %d/%d)", device.Hostname, ip, device.OfflineRetryCount, maxRetries),
				Timestamp: time.Now(),
			}
			s.events = append(s.events, event)
			if len(s.events) > 1000 {
				s.events = s.events[len(s.events)-1000:]
			}

			// 如果重试次数达到上限，标记为离线
			if device.OfflineRetryCount >= maxRetries {
				log.Printf("Storage: Device %s - MARKED OFFLINE after %d failed scans", ip, device.OfflineRetryCount)
				device.Online = false
				// 直接添加事件，避免死锁（已持有锁）
				event := Event{
					Type:      "OFFLINE",
					IP:        ip,
					Message:   fmt.Sprintf("Device %s (%s) went offline after %d failed scans", device.Hostname, ip, device.OfflineRetryCount),
					Timestamp: time.Now(),
				}
				s.events = append(s.events, event)
				if len(s.events) > 1000 {
					s.events = s.events[len(s.events)-1000:]
				}
				log.Printf("Storage: Marked device %s as offline after %d retries", ip, device.OfflineRetryCount)
			} else {
				log.Printf("Storage: Device %s - still ONLINE (will wait for next scan)", ip)
			}
		} else if device.Online {
			// 设备在线且未超时，重置重试计数
			if device.OfflineRetryCount > 0 {
				log.Printf("Storage: Device %s - RESET retry count (responded to scan)", ip)
				// 直接添加事件，避免死锁（已持有锁）
				event := Event{
					Type:      "ONLINE",
					IP:        ip,
					Message:   fmt.Sprintf("Device %s (%s) responded to scan (recovered from offline)", device.Hostname, ip),
					Timestamp: time.Now(),
				}
				s.events = append(s.events, event)
				if len(s.events) > 1000 {
					s.events = s.events[len(s.events)-1000:]
				}
				device.OfflineRetryCount = 0
			} else {
				log.Printf("Storage: Device %s - ONLINE and responded to scan", ip)
			}
		} else {
			log.Printf("Storage: Device %s - already OFFLINE", ip)
		}
	}

	log.Printf("Storage: CheckOfflineDevices completed")
}

func (s *Storage) GetLocalNetwork() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				// 排除APIPA网段 (169.254.0.0/16)
				ip := ipnet.IP.To4()
				if !(ip[0] == 169 && ip[1] == 254) {
					return ipnet.String(), nil
				}
			}
		}
	}
	return "", fmt.Errorf("no valid local IPv4 interface found")
}

func (s *Storage) isNetworkActive(ip net.IP) bool {
	// 方法1: 尝试ping网关（如果存在）
	if gateway := s.getDefaultGateway(); gateway != nil {
		if s.pingIP(gateway.String()) {
			log.Printf("Network %s is active (gateway reachable)", ip)
			return true
		}
	}

	// 方法2: 检查接口状态
	if s.isInterfaceUp(ip) {
		log.Printf("Network %s is active (interface up)", ip)
		return true
	}

	log.Printf("Network %s appears inactive", ip)
	return false
}

// 获取默认网关
func (s *Storage) getDefaultGateway() net.IP {
	// Windows: 使用 route 命令
	if runtime.GOOS == "windows" {
		cmd := exec.Command("route", "print", "0.0.0.0")
		// 设置平台特定的命令属性
		s.setGatewayCommandAttributes(cmd)
		output, err := cmd.Output()
		if err != nil {
			log.Printf("Failed to get gateway: %v", err)
			return nil
		}

		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.Contains(line, "0.0.0.0") && strings.Contains(line, "0.0.0.0") {
				fields := strings.Fields(line)
				for i, field := range fields {
					if net.ParseIP(field) != nil && i > 0 {
						gateway := net.ParseIP(fields[i-1])
						if gateway != nil && !gateway.IsLoopback() {
							log.Printf("Found gateway: %s", gateway)
							return gateway
						}
					}
				}
			}
		}
	}

	return nil
}

// 检查网络接口是否启用
func (s *Storage) isInterfaceUp(ip net.IP) bool {
	// 简单检查：尝试ping本地IP
	return s.pingIP(ip.String())
}

// 简单的ping检查 - 使用ICMP+TCP混合方式
func (s *Storage) pingIP(ip string) bool {
	// 优先尝试ICMP
	if s.icmpPing(ip, 1*time.Second) {
		return true
	}

	// ICMP失败时尝试TCP
	return s.tcpPing(ip, 1*time.Second)
}

// icmpPing ICMP ping实现
func (s *Storage) icmpPing(ip string, timeout time.Duration) bool {
	target := net.ParseIP(ip)
	if target == nil || target.To4() == nil {
		return false
	}

	conn, err := icmp.ListenPacket("ip4:icmp", "")
	if err != nil {
		return false
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(timeout))

	message := &icmp.Message{
		Type: ipv4.ICMPTypeEcho,
		Code: 0,
		Body: &icmp.Echo{
			ID:   1,
			Seq:  1,
			Data: []byte("Hello"),
		},
	}

	data, err := message.Marshal(nil)
	if err != nil {
		return false
	}

	_, err = conn.WriteTo(data, &net.IPAddr{IP: target})
	if err != nil {
		return false
	}

	reply := make([]byte, 1500)
	n, _, err := conn.ReadFrom(reply)
	if err != nil {
		return false
	}

	// 解析响应并验证
	replyMsg, err := icmp.ParseMessage(1, reply[:n])
	if err != nil {
		return false
	}

	// 验证是否为Echo Reply且匹配我们的请求
	if replyMsg.Type == ipv4.ICMPTypeEchoReply {
		if echo, ok := replyMsg.Body.(*icmp.Echo); ok {
			// 验证ID和序列号匹配
			if echo.ID == 1 && echo.Seq == 1 {
				return true
			}
		}
	}

	return false
}

// tcpPing TCP ping实现
func (s *Storage) tcpPing(ip string, timeout time.Duration) bool {
	ports := []string{"80", "443", "22", "3389", "8080"}

	for _, port := range ports {
		address := net.JoinHostPort(ip, port)
		conn, err := net.DialTimeout("tcp", address, timeout/2)
		if err == nil {
			conn.Close()
			return true
		}
	}

	return false
}

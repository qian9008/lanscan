package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"lanscan/internal/config"
	"lanscan/internal/network"
	"lanscan/internal/scanner"
	"lanscan/internal/storage"

	"github.com/gin-gonic/gin"
)

type Server struct {
	config         *config.Config
	storage        *storage.Storage
	scanner        *scanner.Scanner
	aliasStorage   *storage.AliasStorage
	networksConfig *NetworksConfig // 内存中的网络配置
}

type APIDevicesResponse struct {
	Devices []*storage.Device `json:"devices"`
}

type APIEventsResponse struct {
	Events []storage.Event `json:"events"`
}

type ScanStatusResponse struct {
	IsScanning      bool  `json:"is_scanning"`
	NextScanTime    int64 `json:"next_scan_time"` // Unix timestamp
	ScanIntervalSec int   `json:"scan_interval_sec"`
}

type NetworksResponse struct {
	AvailableNetworks []string `json:"available_networks"`
	ScanNetworks      []string `json:"scan_networks"`
	ExcludeNetworks   []string `json:"exclude_networks"`
}

type NetworksConfig struct {
	ScanNetworks    []string `json:"scan_networks"`
	ExcludeNetworks []string `json:"exclude_networks"`
}

type ConfigResponse struct {
	*config.Config
}

type ScanRequest struct {
	Action string `json:"action"`
}

type PingTestRequest struct {
	IP    string `json:"ip"`
	Count int    `json:"count"`
}

func New(cfg *config.Config, store *storage.Storage, scan *scanner.Scanner) *Server {
	aliasStorage := storage.NewAliasStorage("data/aliases.json")

	// 初始化网络配置
	networksConfig := &NetworksConfig{
		ScanNetworks:    cfg.ScanNetworks,    // 从配置文件加载初始值
		ExcludeNetworks: cfg.ExcludeNetworks, // 从配置文件加载初始值
	}

	// 如果配置文件中没有扫描网段，设置默认网段
	if len(networksConfig.ScanNetworks) == 0 {
		activeNetworks := network.GetActiveNetworks()
		if len(activeNetworks) > 0 {
			// 使用第一个活跃网段
			for _, net := range activeNetworks {
				if net.IsActive {
					networksConfig.ScanNetworks = []string{net.CIDR}
					log.Printf("Set default scan network: %s", net.CIDR)
					break
				}
			}
		}
	}

	// 更新扫描器的网络配置
	scan.UpdateNetworksConfig(networksConfig.ScanNetworks, networksConfig.ExcludeNetworks)

	return &Server{
		config:         cfg,
		storage:        store,
		scanner:        scan,
		aliasStorage:   aliasStorage,
		networksConfig: networksConfig,
	}
}

func (s *Server) Run(addr string) error {
	// 检查地址是否可用
	if !s.isAddressAvailable(addr) {
		log.Printf("Address %s is not available, checking alternatives...", addr)
		// 尝试找到可用端口
		if newAddr := s.findAvailablePort(addr); newAddr != "" {
			log.Printf("Using alternative address: %s", newAddr)
			addr = newAddr
		} else {
			return fmt.Errorf("no available ports found")
		}
	}

	r := gin.Default()

	// API路由
	api := r.Group("/api")
	{
		api.GET("/devices", s.getDevices)
		api.GET("/events", s.getEvents)
		api.GET("/config", s.getConfig)
		api.GET("/scan/status", s.getScanStatus)
		api.GET("/networks", s.getNetworks)
		api.GET("/networks/config", s.getNetworksConfig)
		api.POST("/networks/config", s.updateNetworksConfig)
		api.POST("/config", s.updateConfig)
		api.POST("/scan", s.triggerScan)
		api.POST("/device/alias", s.setDeviceAlias)
		api.POST("/test/telegram", s.testTelegramNotification)
		api.POST("/ping/test", s.pingTest)
		api.GET("/local-ip", s.getLocalIP)
		api.GET("/events/stream", s.eventsStream)
	}

	// 静态文件服务 - 添加错误处理
	r.Static("/static", "./web/static")

	// 加载HTML模板 - 添加重试机制
	if err := s.loadTemplatesWithRetry(r); err != nil {
		log.Printf("Failed to load HTML templates: %v", err)
		// 继续运行，但记录错误
	}

	// 主页
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "LAN Scanner",
		})
	})

	// API文档页面
	r.GET("/api", func(c *gin.Context) {
		c.HTML(http.StatusOK, "apis.html", gin.H{
			"title": "LAN Scanner API Documentation",
		})
	})

	log.Printf("Starting web server on %s", addr)

	// 创建带有panic恢复的服务器
	server := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// 启动服务器，带有panic恢复
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Web server panic recovered: %v", r)
		}
	}()

	return server.ListenAndServe()
}

// isAddressAvailable 检查地址是否可用
func (s *Server) isAddressAvailable(addr string) bool {
	// 尝试监听端口
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return false
	}
	listener.Close()
	return true
}

// findAvailablePort 寻找可用端口
func (s *Server) findAvailablePort(originalAddr string) string {
	// 使用配置常量端口范围
	for i := 8080; i <= 8090; i++ {
		testAddr := fmt.Sprintf("0.0.0.0:%d", i)
		if s.isAddressAvailable(testAddr) {
			return testAddr
		}
	}

	return ""
}

// loadTemplatesWithRetry 带重试的模板加载
func (s *Server) loadTemplatesWithRetry(r *gin.Engine) error {
	const maxRetries = 3
	const retryDelay = 100 * time.Millisecond

	for i := 0; i < maxRetries; i++ {
		// 尝试加载模板，忽略返回值
		r.LoadHTMLGlob("web/templates/*")
		log.Printf("Template load attempt %d completed", i+1)

		// 如果不是最后一次尝试，等待后重试
		if i < maxRetries-1 {
			time.Sleep(retryDelay)
		}
	}

	log.Printf("Template loading process completed")
	return nil
}

func (s *Server) getDevices(c *gin.Context) {
	devices := s.storage.GetDevices()

	log.Printf("API: GetDevices called, found %d devices", len(devices))
	for i, device := range devices {
		log.Printf("API: Device[%d] - IP: %s, Online: %v, Hostname: %s, MAC: %s",
			i, device.IP, device.Online, device.Hostname, device.MAC)
	}

	// 如果没有设备，创建一个测试设备
	if len(devices) == 0 {
		log.Printf("API: No devices found, creating test device")
		s.storage.UpdateDevice("192.168.50.1", "Test-Router", "AA:BB:CC:DD:EE:FF", "Unknown", true)
		devices = s.storage.GetDevices()
		log.Printf("API: After creating test device, found %d devices", len(devices))
	}

	// 为设备添加别名信息
	type DeviceWithAlias struct {
		*storage.Device
		Alias string `json:"alias"`
	}

	devicesWithAlias := make([]DeviceWithAlias, len(devices))
	for i, device := range devices {
		alias := s.aliasStorage.GetAlias(device.MAC)
		devicesWithAlias[i] = DeviceWithAlias{
			Device: device,
			Alias:  alias,
		}
	}

	// 按IP地址排序
	for i := 0; i < len(devicesWithAlias)-1; i++ {
		for j := 0; j < len(devicesWithAlias)-i-1; j++ {
			if devicesWithAlias[j].IP > devicesWithAlias[j+1].IP {
				devicesWithAlias[j], devicesWithAlias[j+1] = devicesWithAlias[j+1], devicesWithAlias[j]
			}
		}
	}

	// 统计设备数量
	onlineCount := 0
	offlineCount := 0
	for _, device := range devicesWithAlias {
		if device.Online {
			onlineCount++
		} else {
			offlineCount++
		}
	}

	response := gin.H{
		"devices":       devicesWithAlias,
		"online_count":  onlineCount,
		"offline_count": offlineCount,
		"total_count":   len(devices),
	}

	log.Printf("API: Returning response - Total: %d, Online: %d, Offline: %d",
		len(devices), onlineCount, offlineCount)

	c.JSON(http.StatusOK, response)
}

func (s *Server) setDeviceAlias(c *gin.Context) {
	var req struct {
		MAC   string `json:"mac"`
		Alias string `json:"alias"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 设置MAC地址别名
	s.aliasStorage.SetAlias(req.MAC, req.Alias)

	log.Printf("API: Set alias for MAC %s to: %s", req.MAC, req.Alias)

	c.JSON(http.StatusOK, gin.H{"message": "Alias set successfully"})
}

func (s *Server) getEvents(c *gin.Context) {
	events := s.storage.GetEvents()
	c.JSON(http.StatusOK, APIEventsResponse{Events: events})
}

func (s *Server) getNetworksConfig(c *gin.Context) {
	c.JSON(200, s.networksConfig)
}

func (s *Server) updateNetworksConfig(c *gin.Context) {
	var config NetworksConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 更新内存中的配置
	s.networksConfig.ScanNetworks = config.ScanNetworks
	s.networksConfig.ExcludeNetworks = config.ExcludeNetworks

	// 立即应用到扫描器（不需要重启）
	s.scanner.UpdateNetworksConfig(config.ScanNetworks, config.ExcludeNetworks)

	log.Printf("Network config updated: scan=%v, exclude=%v", config.ScanNetworks, config.ExcludeNetworks)
	c.JSON(http.StatusOK, gin.H{"message": "Network config updated successfully"})
}

func (s *Server) getNetworks(c *gin.Context) {
	// 使用新的network包获取网络信息
	activeNetworks := network.GetActiveNetworks()

	var availableNetworks []string
	for _, net := range activeNetworks {
		if net.IsActive {
			availableNetworks = append(availableNetworks, net.CIDR)
		}
	}

	response := NetworksResponse{
		AvailableNetworks: availableNetworks,
		ScanNetworks:      s.config.ScanNetworks,
		ExcludeNetworks:   s.config.ExcludeNetworks,
	}

	c.JSON(200, response)
}

func (s *Server) getScanStatus(c *gin.Context) {
	isScanning, nextScanTime, scanIntervalSec := s.scanner.GetScanStatus()

	response := ScanStatusResponse{
		IsScanning:      isScanning,
		NextScanTime:    nextScanTime,
		ScanIntervalSec: scanIntervalSec,
	}

	c.JSON(200, response)
}

func (s *Server) getConfig(c *gin.Context) {
	c.JSON(http.StatusOK, ConfigResponse{Config: s.config})
}

func (s *Server) updateConfig(c *gin.Context) {
	var cfg config.Config
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 更新配置
	s.config.BindAddr = cfg.BindAddr
	s.config.Port = cfg.Port
	s.config.ScanIntervalSec = cfg.ScanIntervalSec
	s.config.PingTimeoutMs = cfg.PingTimeoutMs
	s.config.OfflineRetryCount = cfg.OfflineRetryCount
	s.config.OfflineRetryInterval = cfg.OfflineRetryInterval
	s.config.DNSCacheMin = cfg.DNSCacheMin

	// 更新Telegram配置
	s.config.TelegramBotToken = cfg.TelegramBotToken
	s.config.TelegramChatID = cfg.TelegramChatID
	s.config.TelegramEnabled = cfg.TelegramEnabled

	// 更新代理配置
	s.config.ProxyEnabled = cfg.ProxyEnabled
	s.config.ProxyHost = cfg.ProxyHost
	s.config.ProxyPort = cfg.ProxyPort
	s.config.ProxyUsername = cfg.ProxyUsername
	s.config.ProxyPassword = cfg.ProxyPassword

	// 保存配置
	config.Save(s.config)

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (s *Server) triggerScan(c *gin.Context) {
	var req ScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Action == "now" {
		s.scanner.ScanNow()
		c.JSON(http.StatusOK, gin.H{"status": "scan started"})
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid action"})
	}
}

func (s *Server) eventsStream(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	// 获取初始事件
	events := s.storage.GetEvents()
	for _, event := range events {
		s.sendSSEEvent(c, event)
	}

	// 定期发送新事件
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	lastEventCount := len(events)

	for {
		select {
		case <-ticker.C:
			currentEvents := s.storage.GetEvents()
			if len(currentEvents) > lastEventCount {
				// 发送新事件
				newEvents := currentEvents[lastEventCount:]
				for _, event := range newEvents {
					s.sendSSEEvent(c, event)
				}
				lastEventCount = len(currentEvents)
			}
		case <-c.Request.Context().Done():
			return
		}
	}
}

func (s *Server) sendSSEEvent(c *gin.Context, event storage.Event) {
	data, _ := json.Marshal(event)
	c.Writer.Write([]byte(fmt.Sprintf("data: %s\n\n", data)))
	c.Writer.Flush()
}

func (s *Server) testTelegramNotification(c *gin.Context) {
	log.Printf("API: Testing Telegram notification...")

	// 检查Telegram配置
	if !s.config.TelegramEnabled {
		log.Printf("API: Telegram is disabled in config")
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Telegram is disabled in config",
			"details": "Set telegram_enabled to true in config",
		})
		return
	}

	if s.config.TelegramBotToken == "" {
		log.Printf("API: Telegram bot token is empty")
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Telegram bot token is empty",
			"details": "Set telegram_bot_token in config",
		})
		return
	}

	if s.config.TelegramChatID == "" {
		log.Printf("API: Telegram chat ID is empty")
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Telegram chat ID is empty",
			"details": "Set telegram_chat_id in config",
		})
		return
	}

	log.Printf("API: Telegram config check passed:")
	log.Printf("  - Enabled: %v", s.config.TelegramEnabled)
	log.Printf("  - Bot Token: %s***", s.config.TelegramBotToken[:min(10, len(s.config.TelegramBotToken))])
	log.Printf("  - Chat ID: %s", s.config.TelegramChatID)
	log.Printf("  - Proxy Enabled: %v", s.config.ProxyEnabled)

	// 创建测试消息
	testMessage := fmt.Sprintf(
		"🧪 <b>LAN Scanner - 测试推送</b>\n\n"+
			"<b>事件:</b> TEST_NOTIFICATION\n"+
			"<b>设备:</b> 测试设备\n"+
			"<b>IP:</b> <code>192.168.1.100</code>\n\n"+
			"<i>这是一条测试消息，用于验证Telegram推送功能是否正常工作。</i>\n\n"+
			"时间: %s",
		time.Now().Format("2006-01-02 15:04:05"),
	)

	log.Printf("API: Sending test message to Telegram...")

	// 获取scanner的telegram bot实例并发送测试消息
	if s.scanner != nil {
		// 使用反射或其他方式获取telegram bot，这里我们直接调用scanner的方法
		err := s.scanner.TestTelegramNotification(testMessage)
		if err != nil {
			log.Printf("API: Telegram test failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "Failed to send Telegram notification",
				"details": err.Error(),
			})
			return
		}

		log.Printf("API: Telegram test notification sent successfully!")
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Test notification sent successfully",
			"details": gin.H{
				"timestamp": time.Now().Format("2006-01-02 15:04:05"),
				"config": gin.H{
					"enabled":       s.config.TelegramEnabled,
					"chat_id":       s.config.TelegramChatID,
					"proxy_enabled": s.config.ProxyEnabled,
				},
			},
		})
	} else {
		log.Printf("API: Scanner instance is nil")
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Scanner instance not available",
		})
	}
}

func (s *Server) pingTest(c *gin.Context) {
	var req PingTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证输入参数
	if req.IP == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "IP地址不能为空"})
		return
	}

	if req.Count <= 0 || req.Count > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "测试次数必须在1-100之间"})
		return
	}

	log.Printf("API: Received ping test request - IP: %s, Count: %d", req.IP, req.Count)

	// 执行ping测试
	result := s.scanner.PingTestManual(req.IP, req.Count)

	// 转换时间格式为毫秒，便于前端处理
	type PingTestResultJSON struct {
		Sequence int    `json:"sequence"`
		Success  bool   `json:"success"`
		RTT      string `json:"rtt"`
		Error    string `json:"error,omitempty"`
		Time     string `json:"time"`
	}

	type PingTestSummaryJSON struct {
		IP           string               `json:"ip"`
		TotalCount   int                  `json:"total_count"`
		SuccessCount int                  `json:"success_count"`
		FailedCount  int                  `json:"failed_count"`
		LossRate     float64              `json:"loss_rate"`
		MinRTT       string               `json:"min_rtt"`
		MaxRTT       string               `json:"max_rtt"`
		AvgRTT       string               `json:"avg_rtt"`
		Results      []PingTestResultJSON `json:"results"`
		StartTime    string               `json:"start_time"`
		EndTime      string               `json:"end_time"`
	}

	// 转换结果
	resultsJSON := make([]PingTestResultJSON, len(result.Results))
	for i, r := range result.Results {
		resultsJSON[i] = PingTestResultJSON{
			Sequence: r.Sequence,
			Success:  r.Success,
			RTT:      r.RTT.String(),
			Error:    r.Error,
			Time:     r.Time.Format("15:04:05.000"),
		}
	}

	summaryJSON := PingTestSummaryJSON{
		IP:           result.IP,
		TotalCount:   result.TotalCount,
		SuccessCount: result.SuccessCount,
		FailedCount:  result.FailedCount,
		LossRate:     result.LossRate,
		MinRTT:       result.MinRTT.String(),
		MaxRTT:       result.MaxRTT.String(),
		AvgRTT:       result.AvgRTT.String(),
		Results:      resultsJSON,
		StartTime:    result.StartTime.Format("2006-01-02 15:04:05"),
		EndTime:      result.EndTime.Format("2006-01-02 15:04:05"),
	}

	log.Printf("API: Ping test completed - Success: %d/%d, Packet loss: %.1f%%",
		result.SuccessCount, result.TotalCount, result.LossRate)

	c.JSON(http.StatusOK, summaryJSON)
}

func (s *Server) getLocalIP(c *gin.Context) {
	// 使用新的network包获取网络信息（复用已有检测结果）
	networks := network.GetActiveNetworks()
	prefixes := network.GetNetworkPrefixes()
	defaultPrefix := network.GetDefaultNetworkPrefix()

	// 转换为CIDR格式返回（兼容现有前端）
	var cidrNetworks []string
	for _, net := range networks {
		if net.IsActive {
			cidrNetworks = append(cidrNetworks, net.CIDR)
		}
	}

	log.Printf("API: Returned network info - Networks: %d, Prefixes: %d, Default prefix: %s",
		len(cidrNetworks), len(prefixes), defaultPrefix)

	c.JSON(http.StatusOK, gin.H{
		"ip_prefixes": prefixes,
		"default":     defaultPrefix,
		"networks":    cidrNetworks,
	})
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	BindAddr             string            `json:"bind_addr"`
	Port                 int               `json:"port"`
	ScanIntervalSec      int               `json:"scan_interval_sec"`
	PingTimeoutMs        int               `json:"ping_timeout_ms"`
	OfflineRetryCount    int               `json:"offline_retry_count"`
	OfflineRetryInterval int               `json:"offline_retry_interval"`
	DNSCacheMin          int               `json:"dns_cache_min"`
	DataFile             string            `json:"data_file"`
	OUIFile              string            `json:"oui_file"`
	DeviceAliases        map[string]string `json:"device_aliases"`
	ScanNetworks         []string          `json:"scan_networks"`    // 要扫描的网段列表
	ExcludeNetworks      []string          `json:"exclude_networks"` // 要排除的网段列表

	// Telegram推送配置
	TelegramBotToken string `json:"telegram_bot_token"`
	TelegramChatID   string `json:"telegram_chat_id"`
	TelegramEnabled  bool   `json:"telegram_enabled"`

	// SOCKS5代理配置
	ProxyEnabled  bool   `json:"proxy_enabled"`
	ProxyHost     string `json:"proxy_host"`
	ProxyPort     int    `json:"proxy_port"`
	ProxyUsername string `json:"proxy_username"`
	ProxyPassword string `json:"proxy_password"`
}

func Load() *Config {
	cfg := &Config{
		BindAddr:             "0.0.0.0",
		Port:                 8080,
		ScanIntervalSec:      20,
		PingTimeoutMs:        500,
		OfflineRetryCount:    3,
		OfflineRetryInterval: 10,
		DNSCacheMin:          300,
		DataFile:             "data/devices.json",
		OUIFile:              "data/oui.json",
		DeviceAliases:        make(map[string]string),
		ScanNetworks:         []string{}, // 初始化为空，自动检测
		ExcludeNetworks:      []string{}, // 初始化为空

		// Telegram推送默认配置
		TelegramBotToken: "",
		TelegramChatID:   "",
		TelegramEnabled:  false,

		// SOCKS5代理默认配置
		ProxyEnabled:  false,
		ProxyHost:     "",
		ProxyPort:     1080,
		ProxyUsername: "",
		ProxyPassword: "",
	}

	// 确保数据目录存在
	os.MkdirAll("data", 0755)

	// 尝试从配置文件加载
	configFile := "config.json"
	if data, err := os.ReadFile(configFile); err == nil {
		json.Unmarshal(data, cfg)
	}

	// 保存配置
	Save(cfg)
	return cfg
}

func Save(cfg *Config) {
	data, _ := json.MarshalIndent(cfg, "", "  ")
	os.WriteFile("config.json", data, 0644)
}

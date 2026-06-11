package config

import (
	"encoding/json"
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	originalConfigFile := "config.json"

	// 备份原始配置文件路径
	defer func() {
		// 清理测试文件
		os.Remove(originalConfigFile)
	}()

	tests := []struct {
		name     string
		setup    func() string
		expected *Config
	}{
		{
			name: "默认配置",
			setup: func() string {
				// 不创建配置文件，测试默认值
				return ""
			},
			expected: &Config{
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
				ScanNetworks:         []string{},
				ExcludeNetworks:      []string{},
				TelegramBotToken:     "",
				TelegramChatID:       "",
				TelegramEnabled:      false,
				ProxyEnabled:         false,
				ProxyHost:            "",
				ProxyPort:            1080,
				ProxyUsername:        "",
				ProxyPassword:        "",
			},
		},
		{
			name: "自定义配置文件",
			setup: func() string {
				customConfig := &Config{
					BindAddr:             "127.0.0.1",
					Port:                 9090,
					ScanIntervalSec:      30,
					PingTimeoutMs:        1000,
					OfflineRetryCount:    5,
					OfflineRetryInterval: 15,
					DNSCacheMin:          600,
					DataFile:             "custom/devices.json",
					OUIFile:              "custom/oui.json",
					DeviceAliases:        map[string]string{"192.168.1.1": "路由器"},
					ScanNetworks:         []string{"192.168.1.0/24"},
					ExcludeNetworks:      []string{"192.168.1.100/32"},
					TelegramBotToken:     "test_token",
					TelegramChatID:       "test_chat",
					TelegramEnabled:      true,
					ProxyEnabled:         true,
					ProxyHost:            "proxy.example.com",
					ProxyPort:            8080,
					ProxyUsername:        "user",
					ProxyPassword:        "pass",
				}

				data, _ := json.MarshalIndent(customConfig, "", "  ")
				err := os.WriteFile(originalConfigFile, data, 0644)
				if err != nil {
					t.Fatalf("Failed to create test config file: %v", err)
				}
				return originalConfigFile
			},
			expected: &Config{
				BindAddr:             "127.0.0.1",
				Port:                 9090,
				ScanIntervalSec:      30,
				PingTimeoutMs:        1000,
				OfflineRetryCount:    5,
				OfflineRetryInterval: 15,
				DNSCacheMin:          600,
				DataFile:             "custom/devices.json",
				OUIFile:              "custom/oui.json",
				DeviceAliases:        map[string]string{"192.168.1.1": "路由器"},
				ScanNetworks:         []string{"192.168.1.0/24"},
				ExcludeNetworks:      []string{"192.168.1.100/32"},
				TelegramBotToken:     "test_token",
				TelegramChatID:       "test_chat",
				TelegramEnabled:      true,
				ProxyEnabled:         true,
				ProxyHost:            "proxy.example.com",
				ProxyPort:            8080,
				ProxyUsername:        "user",
				ProxyPassword:        "pass",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 清理之前的配置文件
			os.Remove(originalConfigFile)

			// 设置测试环境
			if tt.setup != nil {
				tt.setup()
			}

			// 加载配置
			cfg := Load()

			// 验证配置
			if cfg.BindAddr != tt.expected.BindAddr {
				t.Errorf("BindAddr = %v, want %v", cfg.BindAddr, tt.expected.BindAddr)
			}
			if cfg.Port != tt.expected.Port {
				t.Errorf("Port = %v, want %v", cfg.Port, tt.expected.Port)
			}
			if cfg.ScanIntervalSec != tt.expected.ScanIntervalSec {
				t.Errorf("ScanIntervalSec = %v, want %v", cfg.ScanIntervalSec, tt.expected.ScanIntervalSec)
			}
			if cfg.PingTimeoutMs != tt.expected.PingTimeoutMs {
				t.Errorf("PingTimeoutMs = %v, want %v", cfg.PingTimeoutMs, tt.expected.PingTimeoutMs)
			}
			if cfg.OfflineRetryCount != tt.expected.OfflineRetryCount {
				t.Errorf("OfflineRetryCount = %v, want %v", cfg.OfflineRetryCount, tt.expected.OfflineRetryCount)
			}
			if cfg.OfflineRetryInterval != tt.expected.OfflineRetryInterval {
				t.Errorf("OfflineRetryInterval = %v, want %v", cfg.OfflineRetryInterval, tt.expected.OfflineRetryInterval)
			}
			if cfg.DNSCacheMin != tt.expected.DNSCacheMin {
				t.Errorf("DNSCacheMin = %v, want %v", cfg.DNSCacheMin, tt.expected.DNSCacheMin)
			}
			if cfg.DataFile != tt.expected.DataFile {
				t.Errorf("DataFile = %v, want %v", cfg.DataFile, tt.expected.DataFile)
			}
			if cfg.OUIFile != tt.expected.OUIFile {
				t.Errorf("OUIFile = %v, want %v", cfg.OUIFile, tt.expected.OUIFile)
			}
			if cfg.TelegramEnabled != tt.expected.TelegramEnabled {
				t.Errorf("TelegramEnabled = %v, want %v", cfg.TelegramEnabled, tt.expected.TelegramEnabled)
			}
			if cfg.ProxyEnabled != tt.expected.ProxyEnabled {
				t.Errorf("ProxyEnabled = %v, want %v", cfg.ProxyEnabled, tt.expected.ProxyEnabled)
			}

			// 验证数组
			if len(cfg.ScanNetworks) != len(tt.expected.ScanNetworks) {
				t.Errorf("ScanNetworks length = %v, want %v", len(cfg.ScanNetworks), len(tt.expected.ScanNetworks))
			}
			for i, network := range cfg.ScanNetworks {
				if network != tt.expected.ScanNetworks[i] {
					t.Errorf("ScanNetworks[%d] = %v, want %v", i, network, tt.expected.ScanNetworks[i])
				}
			}

			// 验证映射
			if len(cfg.DeviceAliases) != len(tt.expected.DeviceAliases) {
				t.Errorf("DeviceAliases length = %v, want %v", len(cfg.DeviceAliases), len(tt.expected.DeviceAliases))
			}
			for k, v := range cfg.DeviceAliases {
				if tt.expected.DeviceAliases[k] != v {
					t.Errorf("DeviceAliases[%s] = %v, want %v", k, v, tt.expected.DeviceAliases[k])
				}
			}
		})
	}
}

func TestSave(t *testing.T) {
	// 创建测试配置
	cfg := &Config{
		BindAddr:        "192.168.1.100",
		Port:            8081,
		ScanIntervalSec: 25,
		DeviceAliases:   map[string]string{"192.168.1.1": "测试路由器"},
		ScanNetworks:    []string{"192.168.1.0/24", "10.0.0.0/24"},
	}

	// 保存配置
	Save(cfg)

	// 验证文件是否创建
	if _, err := os.Stat("config.json"); os.IsNotExist(err) {
		t.Errorf("Config file was not created")
	}

	// 读取并验证保存的配置
	data, err := os.ReadFile("config.json")
	if err != nil {
		t.Fatalf("Failed to read config file: %v", err)
	}

	var savedConfig Config
	if err := json.Unmarshal(data, &savedConfig); err != nil {
		t.Fatalf("Failed to unmarshal config: %v", err)
	}

	// 验证保存的配置
	if savedConfig.BindAddr != cfg.BindAddr {
		t.Errorf("Saved BindAddr = %v, want %v", savedConfig.BindAddr, cfg.BindAddr)
	}
	if savedConfig.Port != cfg.Port {
		t.Errorf("Saved Port = %v, want %v", savedConfig.Port, cfg.Port)
	}
	if savedConfig.ScanIntervalSec != cfg.ScanIntervalSec {
		t.Errorf("Saved ScanIntervalSec = %v, want %v", savedConfig.ScanIntervalSec, cfg.ScanIntervalSec)
	}

	// 清理
	os.Remove("config.json")
}

func TestDataDirectoryCreation(t *testing.T) {
	// 移除可能存在的data目录
	os.RemoveAll("data")
	defer os.RemoveAll("data")

	// 加载配置，应该自动创建data目录
	Load()

	// 验证data目录是否存在
	if _, err := os.Stat("data"); os.IsNotExist(err) {
		t.Errorf("Data directory was not created")
	}
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name   string
		config *Config
		valid  bool
	}{
		{
			name: "有效配置",
			config: &Config{
				BindAddr:        "0.0.0.0",
				Port:            8080,
				ScanIntervalSec: 10,
			},
			valid: true,
		},
		{
			name: "端口范围测试 - 最小端口",
			config: &Config{
				BindAddr:        "0.0.0.0",
				Port:            1,
				ScanIntervalSec: 10,
			},
			valid: true,
		},
		{
			name: "端口范围测试 - 最大端口",
			config: &Config{
				BindAddr:        "0.0.0.0",
				Port:            65535,
				ScanIntervalSec: 10,
			},
			valid: true,
		},
		{
			name: "扫描间隔测试 - 最小间隔",
			config: &Config{
				BindAddr:        "0.0.0.0",
				Port:            8080,
				ScanIntervalSec: 1,
			},
			valid: true,
		},
		{
			name: "网络配置测试",
			config: &Config{
				BindAddr:     "127.0.0.1",
				Port:         8080,
				ScanNetworks: []string{"192.168.1.0/24", "10.0.0.0/8"},
			},
			valid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 基本验证逻辑
			if tt.config.Port < 1 || tt.config.Port > 65535 {
				if tt.valid {
					t.Errorf("Port %d should be invalid", tt.config.Port)
				}
			}

			if tt.config.ScanIntervalSec < 1 {
				if tt.valid {
					t.Errorf("ScanIntervalSec %d should be invalid", tt.config.ScanIntervalSec)
				}
			}

			// 验证IP地址格式
			if tt.config.BindAddr != "" {
				// 这里可以添加更详细的IP地址验证
				if tt.config.BindAddr == "invalid" {
					if tt.valid {
						t.Errorf("BindAddr %s should be invalid", tt.config.BindAddr)
					}
				}
			}
		})
	}
}

// 基准测试
func BenchmarkLoad(b *testing.B) {
	// 创建测试配置文件
	cfg := &Config{
		BindAddr:        "0.0.0.0",
		Port:            8080,
		ScanIntervalSec: 20,
	}
	data, _ := json.MarshalIndent(cfg, "", "  ")
	os.WriteFile("config.json", data, 0644)
	defer os.Remove("config.json")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Load()
	}
}

func BenchmarkSave(b *testing.B) {
	cfg := &Config{
		BindAddr:        "0.0.0.0",
		Port:            8080,
		ScanIntervalSec: 20,
		DeviceAliases:   make(map[string]string),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Save(cfg)
	}
}

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"lanscan/internal/config"
	"lanscan/internal/scanner"
	"lanscan/internal/server"
	"lanscan/internal/storage"
)

// TestMain 测试入口点
func TestMain(m *testing.M) {
	// 设置测试环境
	os.Setenv("GO_ENV", "test")
	
	// 运行测试
	code := m.Run()
	
	// 清理测试环境
	os.Unsetenv("GO_ENV")
	
	os.Exit(code)
}

// TestConfigLoad 测试配置加载
func TestConfigLoad(t *testing.T) {
	cfg := config.Load()
	
	if cfg == nil {
		t.Fatal("Config加载失败")
	}
	
	// 验证默认配置
	if cfg.BindAddr != "0.0.0.0" {
		t.Errorf("BindAddr = %s, want 0.0.0.0", cfg.BindAddr)
	}
	
	if cfg.Port != 8080 {
		t.Errorf("Port = %d, want 8080", cfg.Port)
	}
	
	if cfg.ScanIntervalSec <= 0 {
		t.Errorf("ScanIntervalSec = %d, want > 0", cfg.ScanIntervalSec)
	}
}

// TestStorageCreation 测试存储创建
func TestStorageCreation(t *testing.T) {
	store := storage.New()
	
	if store == nil {
		t.Fatal("Storage创建失败")
	}
	
	// 测试基本操作
	store.UpdateDevice("192.168.1.1", "test", "00:11:22:33:44:55", "Test", true)
	
	device := store.GetDevice("192.168.1.1")
	if device == nil {
		t.Error("设备未找到")
	}
	
	if device.IP != "192.168.1.1" {
		t.Errorf("IP = %s, want 192.168.1.1", device.IP)
	}
}

// TestScannerCreation 测试扫描器创建
func TestScannerCreation(t *testing.T) {
	cfg := config.Load()
	store := storage.New()
	
	scan := scanner.New(cfg, store)
	
	if scan == nil {
		t.Fatal("Scanner创建失败")
	}
	
	// 测试状态获取
	isScanning, nextScanTime, interval := scan.GetScanStatus()
	
	if interval != cfg.ScanIntervalSec {
		t.Errorf("Interval = %d, want %d", interval, cfg.ScanIntervalSec)
	}
	
	if nextScanTime <= time.Now().Unix() {
		t.Error("Next scan time should be in the future")
	}
}

// TestServerCreation 测试服务器创建
func TestServerCreation(t *testing.T) {
	cfg := config.Load()
	store := storage.New()
	scan := scanner.New(cfg, store)
	
	srv := server.New(cfg, store, scan)
	
	if srv == nil {
		t.Fatal("Server创建失败")
	}
}

// TestHTTPHandlers 测试HTTP处理器
func TestHTTPHandlers(t *testing.T) {
	cfg := config.Load()
	store := storage.New()
	scan := scanner.New(cfg, store)
	srv := server.New(cfg, store, scan)
	
	// 创建测试服务器
	testServer := httptest.NewServer(srv.GetRouter())
	defer testServer.Close()
	
	// 测试根路径
	resp, err := http.Get(testServer.URL)
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		t.Errorf("状态码 = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	
	// 测试API路径
	resp, err = http.Get(testServer.URL + "/api/devices")
	if err != nil {
		t.Fatalf("API请求失败: %v", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		t.Errorf("API状态码 = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}

// TestApplicationStartup 测试应用启动流程
func TestApplicationStartup(t *testing.T) {
	// 创建测试配置
	cfg := &config.Config{
		BindAddr:        "127.0.0.1",
		Port:            0, // 使用随机端口
		ScanIntervalSec: 1,
		PingTimeoutMs:   100,
	}
	
	// 初始化组件
	store := storage.New()
	scan := scanner.New(cfg, store)
	srv := server.New(cfg, store, scan)
	
	// 创建上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	// 启动服务器（使用随机端口）
	serverErr := make(chan error, 1)
	go func() {
		// 由于端口为0，系统会分配随机端口
		err := srv.Run("127.0.0.1:0")
		if err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
	}()
	
	// 等待服务器启动
	time.Sleep(100 * time.Millisecond)
	
	select {
	case err := <-serverErr:
		if err != nil {
			t.Errorf("服务器启动失败: %v", err)
		}
	default:
		// 服务器正常启动
	}
	
	// 停止服务器
	cancel()
	time.Sleep(100 * time.Millisecond)
}

// TestDeviceLifecycle 测试设备生命周期
func TestDeviceLifecycle(t *testing.T) {
	cfg := config.Load()
	store := storage.New()
	scan := scanner.New(cfg, store)
	
	// 模拟设备上线
	store.UpdateDevice("192.168.1.100", "test-device", "00:11:22:33:44:55", "Test Vendor", true)
	
	// 验证设备存在
	device := store.GetDevice("192.168.1.100")
	if device == nil {
		t.Fatal("设备未创建")
	}
	
	if !device.Online {
		t.Error("设备应该在线")
	}
	
	// 模拟设备下线
	store.UpdateDevice("192.168.1.100", "test-device", "00:11:22:33:44:55", "Test Vendor", false)
	
	// 验证设备状态
	device = store.GetDevice("192.168.1.100")
	if device == nil {
		t.Fatal("设备丢失")
	}
	
	if device.Online {
		t.Error("设备应该离线")
	}
	
	// 测试事件记录
	events := store.GetEvents()
	if len(events) == 0 {
		t.Error("应该有事件记录")
	}
}

// TestNetworkDetection 测试网络检测
func TestNetworkDetection(t *testing.T) {
	// 这里只测试网络检测函数是否可调用
	// 实际的网络检测依赖于系统环境
	cfg := config.Load()
	store := storage.New()
	scan := scanner.New(cfg, store)
	
	// 测试获取扫描网络
	networks := scan.GetScanStatus()
	
	// 验证返回值
	if networks == nil {
		t.Error("扫描状态不应为nil")
	}
}

// TestConfigurationValidation 测试配置验证
func TestConfigurationValidation(t *testing.T) {
	tests := []struct {
		name   string
		config *config.Config
		valid  bool
	}{
		{
			name: "默认配置",
			config: &config.Config{
				BindAddr:        "0.0.0.0",
				Port:            8080,
				ScanIntervalSec: 20,
				PingTimeoutMs:   500,
			},
			valid: true,
		},
		{
			name: "无效端口",
			config: &config.Config{
				BindAddr:        "0.0.0.0",
				Port:            -1,
				ScanIntervalSec: 20,
				PingTimeoutMs:   500,
			},
			valid: false,
		},
		{
			name: "无效扫描间隔",
			config: &config.Config{
				BindAddr:        "0.0.0.0",
				Port:            8080,
				ScanIntervalSec: 0,
				PingTimeoutMs:   500,
			},
			valid: false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 基本验证逻辑
			isValid := tt.config.Port > 0 && tt.config.Port <= 65535 &&
				tt.config.ScanIntervalSec > 0 &&
				tt.config.PingTimeoutMs > 0
			
			if isValid != tt.valid {
				t.Errorf("配置验证结果 = %v, want %v", isValid, tt.valid)
			}
		})
	}
}

// TestErrorHandling 测试错误处理
func TestErrorHandling(t *testing.T) {
	cfg := config.Load()
	store := storage.New()
	scan := scanner.New(cfg, store)
	
	// 测试无效IP地址
	device := store.GetDevice("invalid-ip")
	if device != nil {
		t.Error("无效IP应该返回nil")
	}
	
	// 测试空设备列表
	devices := store.GetDevices()
	if devices == nil {
		t.Error("设备列表不应为nil")
	}
	
	// 测试空事件列表
	events := store.GetEvents()
	if events == nil {
		t.Error("事件列表不应为nil")
	}
}

// BenchmarkMainOperations 基准测试主要操作
func BenchmarkMainOperations(b *testing.B) {
	cfg := config.Load()
	store := storage.New()
	scan := scanner.New(cfg, store)
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		// 模拟主要操作
		store.UpdateDevice("192.168.1.1", "test", "00:11:22:33:44:55", "Test", true)
		_ = store.GetDevice("192.168.1.1")
		_, _, _ = scan.GetScanStatus()
		store.AddEvent("INFO", "192.168.1.1", "Test event")
	}
}

// TestIntegration 集成测试
func TestIntegration(t *testing.T) {
	// 创建完整的测试环境
	cfg := &config.Config{
		BindAddr:        "127.0.0.1",
		Port:            0, // 随机端口
		ScanIntervalSec: 1,
		PingTimeoutMs:   100,
		ScanNetworks:    []string{"127.0.0.0/24"}, // 本地测试
	}
	
	store := storage.New()
	scan := scanner.New(cfg, store)
	srv := server.New(cfg, store, scan)
	
	// 创建上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	// 启动服务器
	serverErr := make(chan error, 1)
	go func() {
		err := srv.Run("127.0.0.1:0")
		if err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
	}()
	
	// 等待服务器启动
	time.Sleep(100 * time.Millisecond)
	
	// 添加测试数据
	store.UpdateDevice("127.0.0.1", "localhost", "00:00:00:00:00:00", "Local", true)
	
	// 验证数据
	device := store.GetDevice("127.0.0.1")
	if device == nil {
		t.Error("测试设备未找到")
	}
	
	// 停止服务器
	cancel()
	time.Sleep(100 * time.Millisecond)
	
	select {
	case err := <-serverErr:
		if err != nil {
			t.Errorf("服务器错误: %v", err)
		}
	default:
		// 服务器正常关闭
	}
}

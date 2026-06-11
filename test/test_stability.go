package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"lanscan/internal/config"
	"lanscan/internal/scanner"
	"lanscan/internal/storage"
)

func main() {
	log.Printf("=== Crash Fix Test Program ===")

	// 设置日志格式
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// 加载配置
	cfg := config.Load()
	log.Printf("Configuration loaded: Scan interval=%d seconds, Timeout=%d ms", cfg.ScanIntervalSec, cfg.PingTimeoutMs)

	// 创建存储
	store := storage.New()

	// 创建扫描器
	scan := scanner.New(cfg, store)

	// 创建上下文用于优雅关闭
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 设置信号处理
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 启动扫描器
	go func() {
		log.Printf("Starting scanner...")
		scan.Start()
	}()

	// 运行测试循环
	testCount := 0
	maxTests := 10 // 最多运行10次扫描后退出

	log.Printf("Starting stability test, will run %d scans...", maxTests)

	for {
		select {
		case <-ctx.Done():
			log.Printf("Received exit signal, program ending")
			return
		case <-sigChan:
			log.Printf("Received interrupt signal, exiting...")
			cancel()
			return
		case <-time.After(30 * time.Second):
			testCount++
			log.Printf("=== Test Progress: %d/%d ===", testCount, maxTests)

			if testCount >= maxTests {
				log.Printf("Test completed, program exiting normally")
				cancel()
				return
			}

			// 手动触发一次扫描
			log.Printf("Manually triggering scan...")
			go func() {
				defer func() {
					if r := recover(); r != nil {
						log.Printf("Manual scan panic: %v", r)
					}
				}()
				scan.ScanNow()
			}()
		}
	}
}

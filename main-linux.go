//go:build linux

package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"lanscan/internal/config"
	"lanscan/internal/scanner"
	"lanscan/internal/server"
	"lanscan/internal/storage"
)

func main() {
	log.Println("LAN Scanner starting for ARM64 Linux...")

	// 加载配置
	cfg := config.Load()

	// 初始化存储
	store := storage.New()

	// 初始化扫描器
	scan := scanner.New(cfg, store)

	// 初始化Web服务器
	srv := server.New(cfg, store, scan)

	// 创建上下文用于优雅关闭
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 设置信号处理
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 启动Web服务器
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Web server encountered an error: %v", r)
			}
		}()

		addr := fmt.Sprintf("%s:%d", cfg.BindAddr, cfg.Port)
		log.Printf("Starting web server on %s", addr)
		if err := srv.Run(addr); err != nil && err != http.ErrServerClosed {
			log.Printf("Web server error: %v", err)
		}
	}()

	// 等待Web服务器启动
	time.Sleep(1 * time.Second)

	// 启动扫描器（带超时控制）
	scanDone := make(chan bool, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Scanner encountered an error: %v", r)
			}
			scanDone <- true
		}()

		time.Sleep(2 * time.Second)
		scan.Start()
	}()

	// 显示启动信息
	fmt.Println("========================================")
	fmt.Println("         LAN Scanner - ARM64 Linux")
	fmt.Println("========================================")
	fmt.Printf("Web Interface: http://localhost:%d\n", cfg.Port)
	fmt.Printf("Data File: %s\n", cfg.DataFile)
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println("========================================")

	// 等待信号或goroutine完成
	select {
	case sig := <-sigChan:
		log.Printf("Received signal: %v", sig)
	case <-ctx.Done():
		log.Println("Context cancelled")
	case <-scanDone:
		log.Println("Scanner startup completed")
	}

	// 优雅关闭
	log.Println("Shutting down...")
	cancel()

	// 等待一段时间让goroutine完成清理
	time.Sleep(3 * time.Second)
	log.Println("Application shutdown complete")
}

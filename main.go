package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"lanscan/internal/config"
	"lanscan/internal/scanner"
	"lanscan/internal/server"
	"lanscan/internal/storage"
	"lanscan/internal/tray"

	"github.com/getlantern/systray"
)

func main() {
	// 添加全局panic恢复机制
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Program encountered a critical error and will exit: %v", r)
			// 可以在这里添加清理逻辑
		}
	}()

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

	// 启动Web服务器（先启动，确保端口可用）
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
	time.Sleep(3 * time.Second)

	// 启动扫描器（延迟启动，避免资源竞争）
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Scanner encountered an error: %v", r)
			}
		}()

		time.Sleep(5 * time.Second) // 给Web服务器更多启动时间
		scan.Start()
	}()

	// 启动托盘
	systray.Run(func() {
		tray.Setup(scan)
	}, func() {
		log.Println("Tray exited, shutting down...")
		cancel()
	})

	// 等待上下文取消
	<-ctx.Done()
	log.Println("Application shutdown complete")
}

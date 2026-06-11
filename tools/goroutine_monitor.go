package main

import (
	"fmt"
	"runtime"
	"time"
)

// GoroutineMonitor 用于监控goroutine状态
type GoroutineMonitor struct {
	ticker    *time.Ticker
	stopChan  chan bool
	lastCount int
}

// NewGoroutineMonitor 创建新的监控器
func NewGoroutineMonitor() *GoroutineMonitor {
	return &GoroutineMonitor{
		ticker:   time.NewTicker(10 * time.Second),
		stopChan: make(chan bool),
	}
}

// Start 开始监控
func (gm *GoroutineMonitor) Start() {
	go func() {
		for {
			select {
			case <-gm.stopChan:
				return
			case <-gm.ticker.C:
				count := runtime.NumGoroutine()
				if count != gm.lastCount {
					fmt.Printf("[%s] Goroutines: %d (change: %+d)\n", 
						time.Now().Format("15:04:05"), count, count-gm.lastCount)
					gm.lastCount = count
				}
			}
		}
	}()
}

// Stop 停止监控
func (gm *GoroutineMonitor) Stop() {
	gm.ticker.Stop()
	close(gm.stopChan)
}

// PrintCurrentStats 打印当前统计信息
func PrintCurrentStats() {
	fmt.Printf("[%s] Current goroutines: %d\n", 
		time.Now().Format("15:04:05"), runtime.NumGoroutine())
	
	// 打印详细的内存统计
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("[%s] Memory: Alloc=%d KB, TotalAlloc=%d KB, Sys=%d KB\n", 
		time.Now().Format("15:04:05"), 
		bToKb(m.Alloc), bToKb(m.TotalAlloc), bToKb(m.Sys))
}

func bToKb(b uint64) uint64 {
	return b / 1024
}

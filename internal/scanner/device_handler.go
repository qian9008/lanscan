package scanner

import (
	"context"
	"fmt"
	"log"
	"time"

	"lanscan/internal/storage"
)

// DeviceInfo 设备信息结构
type DeviceInfo struct {
	IP       string
	Hostname string
	MAC      string
	Vendor   string
	Online   bool
}

// collectDeviceInfo 收集设备信息
func (s *Scanner) collectDeviceInfo(ip string) *DeviceInfo {
	info := &DeviceInfo{
		IP: ip,
	}

	// 获取主机名
	info.Hostname = s.resolveHostname(ip)

	// 获取MAC地址
	info.MAC = s.getMACAddress(ip)

	// 获取厂商信息
	info.Vendor = s.vendorDB.Lookup(info.MAC)

	return info
}

// handleOfflineRetry 处理设备离线重试
func (s *Scanner) handleOfflineRetry(ip string, existingDevice *storage.Device) {
	log.Printf("Device %s (%s) ping failed, starting async %d-retry check",
		ip, existingDevice.Hostname, s.config.OfflineRetryCount)

	// 异步重试，不阻塞主扫描
	go func() {
		// 添加上下文控制，防止goroutine泄漏
		retryCtx, retryCancel := context.WithTimeout(s.ctx,
			time.Duration(s.config.OfflineRetryCount)*time.Duration(s.config.OfflineRetryInterval)*time.Second+30*time.Second)
		defer retryCancel()

		for retry := 1; retry <= s.config.OfflineRetryCount; retry++ {
			select {
			case <-retryCtx.Done():
				log.Printf("Device %s (%s) async retry cancelled due to context", ip, existingDevice.Hostname)
				return
			case <-time.After(time.Duration(s.config.OfflineRetryInterval) * time.Second):
				// 继续重试
			}

			if s.tcpPing(ip, time.Duration(s.config.PingTimeoutMs)*time.Millisecond) {
				// 重试成功，设备在线
				log.Printf("Device %s (%s) responded to async retry %d/%d",
					ip, existingDevice.Hostname, retry, s.config.OfflineRetryCount)
				s.storage.UpdateDevice(ip, existingDevice.Hostname, existingDevice.MAC, existingDevice.Vendor, true)
				s.storage.AddEvent("INFO", ip, fmt.Sprintf("Device %s (%s) responded to async retry %d/%d",
					existingDevice.Hostname, ip, retry, s.config.OfflineRetryCount))
				return
			} else {
				log.Printf("Device %s (%s) async retry %d/%d failed",
					ip, existingDevice.Hostname, retry, s.config.OfflineRetryCount)
				s.storage.AddEvent("INFO", ip, fmt.Sprintf("Device %s (%s) async retry %d/%d failed",
					existingDevice.Hostname, ip, retry, s.config.OfflineRetryCount))
			}
		}

		// 所有重试都失败，标记为离线
		log.Printf("Device %s (%s) failed all %d async retries, marking offline",
			ip, existingDevice.Hostname, s.config.OfflineRetryCount)
		s.storage.UpdateDevice(ip, existingDevice.Hostname, existingDevice.MAC, existingDevice.Vendor, false)

		// 发送Telegram通知 - 设备离线
		s.sendOfflineNotification(ip, existingDevice)
	}()
}

// sendOfflineNotification 发送设备离线通知
func (s *Scanner) sendOfflineNotification(ip string, device *storage.Device) {
	if s.telegramBot == nil {
		return
	}

	// 发送Telegram通知（添加超时控制）
	go func() {
		telegramCtx, telegramCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer telegramCancel()

		done := make(chan error, 1)
		go func() {
			done <- s.telegramBot.SendDeviceEvent("OFFLINE", ip, device.Hostname,
				fmt.Sprintf("设备 %s (%s) 已离线", device.Hostname, ip))
		}()

		select {
		case err := <-done:
			if err != nil {
				log.Printf("Failed to send Telegram notification: %v", err)
			}
		case <-telegramCtx.Done():
			log.Printf("Telegram notification timeout for device %s", ip)
		}
	}()
}

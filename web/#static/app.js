// LAN Scanner Frontend JavaScript
class LANScanner {
    constructor() {
        this.devices = [];
        this.events = [];
        this.isScanning = false;
        this.eventSource = null;
        this.refreshInterval = null;
        this.init();
    }

    init() {
        this.loadDevices();
        this.loadEvents();
        this.setupEventSource();
        this.setupRefreshInterval();
    }

    async loadDevices() {
        try {
            const response = await fetch('/api/devices');
            const data = await response.json();
            this.devices = data.devices || [];
            this.updateDeviceDisplay();
            this.updateStats(data);
        } catch (error) {
            console.error('Failed to load devices:', error);
        }
    }

    async loadEvents() {
        try {
            const response = await fetch('/api/events');
            const data = await response.json();
            this.events = data.events || [];
            this.updateEventDisplay();
        } catch (error) {
            console.error('Failed to load events:', error);
        }
    }

    setupEventSource() {
        // 关闭已存在的EventSource连接
        if (this.eventSource) {
            this.eventSource.close();
            this.eventSource = null;
        }
        
        if (typeof EventSource !== 'undefined') {
            this.eventSource = new EventSource('/api/events/stream');
            this.eventSource.onmessage = (event) => {
                try {
                    const eventData = JSON.parse(event.data);
                    this.events.unshift(eventData);
                    // 限制事件数组大小，防止内存泄漏
                    if (this.events.length > 200) {
                        this.events = this.events.slice(0, 200);
                    }
                    this.updateEventDisplay();
                    
                    // 如果是设备状态变化，更新设备列表
                    if (eventData.type === 'ONLINE' || eventData.type === 'OFFLINE') {
                        this.loadDevices();
                    }
                } catch (error) {
                    console.error('Failed to parse event:', error);
                }
            };

            this.eventSource.onerror = (error) => {
                console.error('EventSource error:', error);
                // 关闭当前连接
                if (this.eventSource) {
                    this.eventSource.close();
                    this.eventSource = null;
                }
                // 5秒后重试
                setTimeout(() => this.setupEventSource(), 5000);
            };
        }
    }

    setupRefreshInterval() {
        // 清除已存在的定时器
        if (this.refreshInterval) {
            clearInterval(this.refreshInterval);
        }
        
        // 每30秒刷新设备列表
        this.refreshInterval = setInterval(() => {
            if (!this.isScanning) {
                this.loadDevices();
            }
        }, 30000);
    }

    // 清理资源方法
    cleanup() {
        // 清理EventSource
        if (this.eventSource) {
            this.eventSource.close();
            this.eventSource = null;
        }
        
        // 清理定时器
        if (this.refreshInterval) {
            clearInterval(this.refreshInterval);
            this.refreshInterval = null;
        }
        
        // 清空数组
        this.devices = [];
        this.events = [];
        
        console.log('LANScanner resources cleaned up');
    }

    updateDeviceDisplay() {
        const container = document.getElementById('devices-container');
        if (!container) return;

        if (this.devices.length === 0) {
            container.innerHTML = `
                <div class="loading">
                    <div class="spinner"></div>
                    <p>未发现设备</p>
                </div>
            `;
            return;
        }

        const devicesHtml = this.devices.map(device => this.createDeviceCard(device)).join('');
        container.innerHTML = `
            <div class="device-grid">
                ${devicesHtml}
            </div>
        `;
    }

    createDeviceCard(device) {
        const statusClass = device.online ? 'online' : 'offline';
        const statusText = device.online ? '在线' : '离线';
        const alias = device.alias || device.hostname || device.ip;
        
        return `
            <div class="device-card ${statusClass}">
                <div class="device-header">
                    <div class="device-name">${this.escapeHtml(alias)}</div>
                    <div class="device-status ${statusClass}">${statusText}</div>
                </div>
                <div class="device-info">
                    <div class="info-item">
                        <div class="info-label">IP地址</div>
                        <div class="info-value">${device.ip}</div>
                    </div>
                    <div class="info-item">
                        <div class="info-label">MAC地址</div>
                        <div class="info-value">${device.mac || '未知'}</div>
                    </div>
                    <div class="info-item">
                        <div class="info-label">厂商</div>
                        <div class="info-value">${device.vendor || '未知'}</div>
                    </div>
                    <div class="info-item">
                        <div class="info-label">最后在线</div>
                        <div class="info-value">${this.formatDate(device.last_seen)}</div>
                    </div>
                </div>
            </div>
        `;
    }

    updateEventDisplay() {
        const container = document.getElementById('events-container');
        if (!container) return;

        if (this.events.length === 0) {
            container.innerHTML = '<p>暂无事件</p>';
            return;
        }

        // 使用DocumentFragment优化DOM操作
        const fragment = document.createDocumentFragment();
        const eventsList = document.createElement('div');
        eventsList.className = 'events-list';
        
        // 只显示最新的20个事件
        const recentEvents = this.events.slice(0, 20);
        recentEvents.forEach(event => {
            const eventElement = document.createElement('div');
            eventElement.innerHTML = this.createEventItem(event);
            fragment.appendChild(eventElement.firstElementChild);
        });
        
        eventsList.appendChild(fragment);
        container.innerHTML = '';
        container.appendChild(eventsList);
    }

    createEventItem(event) {
        const typeClass = this.getEventTypeClass(event.type);
        const timeStr = this.formatDate(event.timestamp);
        
        return `
            <div class="event-item ${typeClass}">
                <div class="event-time">${timeStr}</div>
                <div class="event-type">${event.type}</div>
                <div class="event-message">${this.escapeHtml(event.message)}</div>
            </div>
        `;
    }

    getEventTypeClass(type) {
        switch (type) {
            case 'ONLINE': return 'event-online';
            case 'OFFLINE': return 'event-offline';
            case 'SCAN_START': return 'event-scan';
            case 'SCAN_END': return 'event-info';
            default: return 'event-default';
        }
    }

    updateStats(data) {
        const onlineCount = document.getElementById('online-count');
        const offlineCount = document.getElementById('offline-count');
        const totalCount = document.getElementById('total-count');

        if (onlineCount) onlineCount.textContent = data.online_count || 0;
        if (offlineCount) offlineCount.textContent = data.offline_count || 0;
        if (totalCount) totalCount.textContent = data.total_count || 0;
    }

    async startScan() {
        if (this.isScanning) return;

        try {
            this.isScanning = true;
            this.updateScanButton();
            
            const response = await fetch('/api/scan', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ action: 'now' })
            });

            if (response.ok) {
                this.showNotification('扫描已开始', 'success');
            } else {
                throw new Error('扫描启动失败');
            }
        } catch (error) {
            console.error('Failed to start scan:', error);
            this.showNotification('扫描启动失败', 'error');
        } finally {
            setTimeout(() => {
                this.isScanning = false;
                this.updateScanButton();
            }, 5000);
        }
    }

    updateScanButton() {
        const button = document.getElementById('scan-button');
        if (!button) return;

        if (this.isScanning) {
            button.disabled = true;
            button.innerHTML = '<span class="spinner"></span> 扫描中...';
        } else {
            button.disabled = false;
            button.innerHTML = '开始扫描';
        }
    }

    showNotification(message, type = 'info') {
        // 创建简单的通知
        const notification = document.createElement('div');
        notification.className = `notification notification-${type}`;
        notification.textContent = message;
        notification.style.cssText = `
            position: fixed;
            top: 20px;
            right: 20px;
            padding: 15px 20px;
            background: ${type === 'success' ? '#28a745' : '#667eea'};
            color: white;
            border-radius: 5px;
            box-shadow: 0 4px 12px rgba(0,0,0,0.15);
            z-index: 1000;
            opacity: 0;
            transform: translateX(100%);
            transition: all 0.3s ease;
        `;

        document.body.appendChild(notification);

        // 显示动画
        setTimeout(() => {
            notification.style.opacity = '1';
            notification.style.transform = 'translateX(0)';
        }, 100);

        // 3秒后自动消失
        setTimeout(() => {
            notification.style.opacity = '0';
            notification.style.transform = 'translateX(100%)';
            setTimeout(() => {
                if (notification.parentNode) {
                    notification.parentNode.removeChild(notification);
                }
            }, 300);
        }, 3000);
    }

    formatDate(dateString) {
        const date = new Date(dateString);
        return date.toLocaleString('zh-CN', {
            year: 'numeric',
            month: '2-digit',
            day: '2-digit',
            hour: '2-digit',
            minute: '2-digit',
            second: '2-digit'
        });
    }

    escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }
}

// 初始化应用
document.addEventListener('DOMContentLoaded', () => {
    window.lanScanner = new LANScanner();
    
    // 页面卸载时清理资源
    window.addEventListener('beforeunload', () => {
        if (window.lanScanner) {
            window.lanScanner.cleanup();
        }
    });
    
    // 页面隐藏时清理资源（移动设备优化）
    document.addEventListener('visibilitychange', () => {
        if (document.hidden && window.lanScanner) {
            // 页面隐藏时暂停部分操作
            if (window.lanScanner.refreshInterval) {
                clearInterval(window.lanScanner.refreshInterval);
                window.lanScanner.refreshInterval = null;
            }
        } else if (!document.hidden && window.lanScanner) {
            // 页面显示时恢复操作
            window.lanScanner.setupRefreshInterval();
        }
    });
});

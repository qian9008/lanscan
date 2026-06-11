# LAN Scanner

一个Windows局域网设备监控工具，使用Go语言开发。

## 功能特性

- 🌐 自动扫描局域网设备（ICMP ping）
- 📊 实时设备状态监控
- 🔄 SSE实时事件推送
- 🖥️ Web界面管理
- 🎯 Windows托盘应用
- 💾 JSON数据存储
- 🔧 可配置参数

## 快速开始

### 环境要求

- Go 1.21+
- Windows系统

### 安装依赖

```bash
go mod tidy
```

### 运行应用

```bash
go run main.go
```

### 编译

```bash
go build -o lanscan.exe main.go
```

## 配置参数

应用支持以下配置参数：

- `bind_addr`: 监听地址（默认: 0.0.0.0）
- `port`: Web端口（默认: 8080）
- `scan_interval_sec`: 扫描间隔秒数（默认: 20）
- `ping_timeout_ms`: Ping超时毫秒数（默认: 500）
- `offline_timeout_sec`: 离线超时秒数（默认: 180）
- `dns_cache_min`: DNS缓存分钟数（默认: 300）

## 使用说明

1. **启动应用**：运行程序后会在系统托盘显示图标
2. **Web界面**：访问 http://localhost:8080 查看设备列表和事件
3. **托盘操作**：
   - 双击图标：打开Web界面
   - 右键菜单：立即扫描、退出
4. **配置设置**：在Web界面中可调整所有参数

## 项目结构

```
lanscan/
├── main.go                 # 主程序入口
├── internal/
│   ├── config/            # 配置管理
│   ├── scanner/           # 网络扫描
│   ├── server/            # Web服务器
│   ├── storage/           # 数据存储
│   └── tray/              # 托盘功能
├── web/
│   └── templates/         # HTML模板
├── data/                  # 数据文件目录
├── config.json            # 配置文件
└── go.mod                 # Go模块文件
```

## 技术栈

- **语言**: Go
- **Web框架**: Gin
- **实时通信**: Server-Sent Events (SSE)
- **托盘**: getlantern/systray
- **存储**: JSON文件
- **扫描**: ICMP Ping

## API接口

### 设备列表
```
GET /api/devices
```

### 事件日志
```
GET /api/events
```

### 配置管理
```
GET /api/config
POST /api/config
```

### 手动扫描
```
POST /api/scan
```

### 实时事件流
```
GET /api/events/stream
```

## 注意事项

- 仅支持IPv4网络
- 默认扫描本机/24网段
- 需要管理员权限进行网络扫描
- Windows防火墙可能需要添加例外

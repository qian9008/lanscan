#!/bin/bash

# ARM64 Linux 运行版编译脚本

echo "Building LAN Scanner for ARM64 Linux..."

# 设置环境变量
export GOOS=linux
export GOARCH=arm64
export CGO_ENABLED=0

# 创建输出目录
mkdir -p dist

# 编译主程序
echo "Compiling main binary..."
go build -ldflags '-s -w' -o dist/lanscan-arm64-linux main.go

# 编译控制台版本（无GUI）
echo "Compiling console version..."
go build -ldflags '-s -w' -tags console -o dist/lanscan-arm64-linux-console main.go

# 检查编译结果
if [ -f "dist/lanscan-arm64-linux" ]; then
    echo "✓ Main binary compiled successfully"
    echo "  Size: $(ls -lh dist/lanscan-arm64-linux | awk '{print $5}')"
else
    echo "✗ Main binary compilation failed"
    exit 1
fi

if [ -f "dist/lanscan-arm64-linux-console" ]; then
    echo "✓ Console binary compiled successfully"
    echo "  Size: $(ls -lh dist/lanscan-arm64-linux-console | awk '{print $5}')"
else
    echo "✗ Console binary compilation failed"
fi

# 创建部署包
echo "Creating deployment package..."
mkdir -p dist/lanscan-arm64-linux-package

# 复制二进制文件
cp dist/lanscan-arm64-linux dist/lanscan-arm64-linux-package/lanscan
cp dist/lanscan-arm64-linux-console dist/lanscan-arm64-linux-package/lanscan-console

# 复制必要的资源文件
cp -r web dist/lanscan-arm64-linux-package/
cp config.json dist/lanscan-arm64-linux-package/
cp -r data dist/lanscan-arm64-linux-package/

# 创建启动脚本
cat > dist/lanscan-arm64-linux-package/start.sh << 'EOF'
#!/bin/bash

# LAN Scanner 启动脚本

# 检查是否为root用户
if [ "$EUID" -ne 0 ]; then
    echo "Warning: Running as non-root user. Some features may not work correctly."
fi

# 获取脚本所在目录
DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )"
cd "$DIR"

# 检查是否存在配置文件
if [ ! -f "config.json" ]; then
    echo "Error: config.json not found!"
    exit 1
fi

# 检查是否存在web目录
if [ ! -d "web" ]; then
    echo "Error: web directory not found!"
    exit 1
fi

echo "Starting LAN Scanner..."
echo "Working directory: $DIR"
echo "Binary: ./lanscan"

# 启动程序
./lanscan
EOF

chmod +x dist/lanscan-arm64-linux-package/start.sh

# 创建服务文件
cat > dist/lanscan-arm64-linux-package/lanscan.service << 'EOF'
[Unit]
Description=LAN Scanner Service
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/lanscan
ExecStart=/opt/lanscan/lanscan
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
EOF

# 创建安装脚本
cat > dist/lanscan-arm64-linux-package/install.sh << 'EOF'
#!/bin/bash

# LAN Scanner 安装脚本

INSTALL_DIR="/opt/lanscan"
SERVICE_FILE="/etc/systemd/system/lanscan.service"

echo "Installing LAN Scanner to $INSTALL_DIR..."

# 检查权限
if [ "$EUID" -ne 0 ]; then
    echo "Error: This script must be run as root!"
    exit 1
fi

# 创建安装目录
mkdir -p "$INSTALL_DIR"

# 复制文件
cp -r * "$INSTALL_DIR/"

# 设置权限
chmod +x "$INSTALL_DIR/lanscan"
chmod +x "$INSTALL_DIR/lanscan-console"
chmod +x "$INSTALL_DIR/start.sh"

# 安装systemd服务
cp lanscan.service "$SERVICE_FILE"
systemctl daemon-reload
systemctl enable lanscan

echo "Installation completed!"
echo "Start service: systemctl start lanscan"
echo "Check status: systemctl status lanscan"
echo "View logs: journalctl -u lanscan -f"
EOF

chmod +x dist/lanscan-arm64-linux-package/install.sh

# 创建README
cat > dist/lanscan-arm64-linux-package/README.md << 'EOF'
# LAN Scanner - ARM64 Linux 版本

## 系统要求
- ARM64 (aarch64) 架构的Linux系统
- Linux内核版本 4.0+
- 网络管理员权限（用于网络扫描）

## 安装方法

### 方法1：使用安装脚本（推荐）
```bash
sudo ./install.sh
```

### 方法2：手动安装
```bash
sudo mkdir -p /opt/lanscan
sudo cp -r * /opt/lanscan/
sudo chmod +x /opt/lanscan/lanscan
sudo chmod +x /opt/lanscan/start.sh
```

## 使用方法

### 启动服务
```bash
# 使用systemd服务
sudo systemctl start lanscan

# 或手动启动
cd /opt/lanscan
sudo ./start.sh
```

### 控制台版本
```bash
cd /opt/lanscan
sudo ./lanscan-console
```

### 访问Web界面
打开浏览器访问：http://your-device-ip:8080

## 配置文件
配置文件位置：`/opt/lanscan/config.json`

主要配置项：
- `port`: Web服务端口（默认8080）
- `bindAddr`: 绑定地址（默认0.0.0.0）
- `scanInterval`: 扫描间隔（秒）

## 卸载
```bash
sudo systemctl stop lanscan
sudo systemctl disable lanscan
sudo rm -rf /opt/lanscan
sudo rm /etc/systemd/system/lanscan.service
sudo systemctl daemon-reload
```
EOF

# 显示编译结果
echo ""
echo "==================================="
echo "Build completed successfully!"
echo "==================================="
echo "Main binary: dist/lanscan-arm64-linux"
echo "Console binary: dist/lanscan-arm64-linux-console"
echo "Package: dist/lanscan-arm64-linux-package/"
echo ""
echo "Package contents:"
ls -la dist/lanscan-arm64-linux-package/
echo ""
echo "Target: ARM64 Linux (aarch64)"
echo "Installation: cd dist/lanscan-arm64-linux-package && sudo ./install.sh"

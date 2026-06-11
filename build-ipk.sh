#!/bin/bash

# OpenWrt IPK包构建脚本

echo "=========================================="
echo "Building LAN Scanner for OpenWrt IPK"
echo "=========================================="

# 设置环境变量
export GOOS=linux
export GOARCH=arm64
export CGO_ENABLED=0

# 编译Go程序
echo "Compiling for aarch64..."
go build -ldflags '-s -w' -o lanscan main.go

# 检查编译结果
if [ ! -f "lanscan" ]; then
    echo "Error: Compilation failed!"
    exit 1
fi

echo "Binary created: $(ls -lh lanscan | awk '{print $5}')"

# 创建包目录结构
echo "Creating package structure..."
rm -rf build
mkdir -p build/lanscan/usr/bin
mkdir -p build/lanscan/etc/lanscan
mkdir -p build/lanscan/etc/init.d
mkdir -p build/lanscan/www/lanscan
mkdir -p build/lanscan/etc/uci-defaults

# 复制文件
echo "Copying files..."
cp lanscan build/lanscan/usr/bin/
cp openwrt-ipk/files/* build/lanscan/etc/lanscan/
cp openwrt-ipk/files/lanscan.init build/lanscan/etc/init.d/lanscan
cp openwrt-ipk/files/99-lanscan build/lanscan/etc/uci-defaults/
cp -r web/* build/lanscan/www/lanscan/

# 设置权限
chmod 755 build/lanscan/usr/bin/lanscan
chmod 755 build/lanscan/etc/init.d/lanscan
chmod 755 build/lanscan/etc/uci-defaults/99-lanscan

# 创建控制文件
echo "Creating control files..."
mkdir -p build/lanscan/CONTROL

# 创建control文件
cat > build/lanscan/CONTROL/control << EOF
Package: lanscan
Version: 1.0.0
Depends: 
Provides: lanscan
Section: net
Architecture: aarch64_cortex-a53
Maintainer: LAN Scanner Team
Description: A fast LAN network scanner with web interface for OpenWrt
Source: https://github.com/lanscan
EOF

# 创建conffiles文件
cat > build/lanscan/CONTROL/conffiles << EOF
/etc/lanscan/config.json
/etc/lanscan/aliases.json
EOF

# 创建包
echo "Creating IPK package..."
cd build
tar czf lanscan_1.0.0_aarch64_cortex-a53.ipk --owner=0 --group=0 lanscan/
cd ..

# 检查结果
if [ -f "build/lanscan_1.0.0_aarch64_cortex-a53.ipk" ]; then
    echo "=========================================="
    echo "✅ IPK package created successfully!"
    echo "=========================================="
    echo "Package: build/lanscan_1.0.0_aarch64_cortex-a53.ipk"
    echo "Size: $(ls -lh build/lanscan_1.0.0_aarch64_cortex-a53.ipk | awk '{print $5}')"
    echo ""
    echo "Installation:"
    echo "  scp build/lanscan_1.0.0_aarch64_cortex-a53.ipk root@192.168.1.1:/tmp/"
    echo "  ssh root@192.168.1.1 'opkg install /tmp/lanscan_1.0.0_aarch64_cortex-a53.ipk'"
    echo ""
    echo "Web interface will be available at:"
    echo "  http://192.168.1.1:8082"
else
    echo "❌ Error: IPK package creation failed!"
    exit 1
fi

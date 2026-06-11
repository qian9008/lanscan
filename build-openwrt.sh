#!/bin/bash

# OpenWrt aarch64 交叉编译脚本

echo "Building LAN Scanner for OpenWrt aarch64..."

# 设置环境变量
export GOOS=linux
export GOARCH=arm64
export CGO_ENABLED=0

# 编译
go build -ldflags '-s -w' -o lanscan-openwrt main.go

echo "Build completed: lanscan-openwrt"
echo "Target: OpenWrt aarch64 (ARM Cortex-A53)"
echo "Size: $(ls -lh lanscan-openwrt | awk '{print $5}')"

# 创建部署包
mkdir -p openwrt-package
cp lanscan-openwrt openwrt-package/
cp -r web openwrt-package/
cp config.json openwrt-package/

echo "Package created in openwrt-package/"

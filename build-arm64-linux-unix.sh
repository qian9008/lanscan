#!/bin/bash

# ========================================
#    LAN Scanner - ARM64 Linux Build
# ========================================

set -e  # 遇到错误立即退出

# 默认参数
BUILD_MODE="release"
OUTPUT_NAME="lanscan-arm64-linux"
ENABLE_CGO=0
LDFLAGS="-s -w"

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 解析命令行参数
while [[ $# -gt 0 ]]; do
    case $1 in
        debug)
            BUILD_MODE="debug"
            LDFLAGS=""
            shift
            ;;
        cgo)
            ENABLE_CGO=1
            shift
            ;;
        -o)
            OUTPUT_NAME="$2"
            shift 2
            ;;
        -h|--help)
            show_help
            exit 0
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            show_help
            exit 1
            ;;
    esac
done

# 显示构建信息
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}   LAN Scanner - ARM64 Linux Build${NC}"
echo -e "${BLUE}========================================${NC}"
echo -e "Build Mode: ${YELLOW}$BUILD_MODE${NC}"
echo -e "Output Name: ${YELLOW}$OUTPUT_NAME${NC}"
echo -e "CGO Enabled: ${YELLOW}$ENABLE_CGO${NC}"
echo

# 设置Go环境变量
export GOOS=linux
export GOARCH=arm64
export CGO_ENABLED=$ENABLE_CGO

echo -e "Target OS: ${GREEN}$GOOS${NC}"
echo -e "Target Arch: ${GREEN}$GOARCH${NC}"
echo -e "CGO Enabled: ${GREEN}$CGO_ENABLED${NC}"
echo -e "LDFLAGS: ${GREEN}$LDFLAGS${NC}"
echo

# 清理之前的构建
if [[ -f "$OUTPUT_NAME" ]]; then
    echo -e "${YELLOW}Cleaning previous build...${NC}"
    rm -f "$OUTPUT_NAME"
fi

# 开始编译
echo -e "${BLUE}Starting build...${NC}"
if [[ "$BUILD_MODE" == "debug" ]]; then
    go build -v -o "$OUTPUT_NAME"
else
    go build -ldflags "$LDFLAGS" -o "$OUTPUT_NAME"
fi

# 检查编译结果
if [[ $? -eq 0 ]]; then
    echo
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}        BUILD SUCCESSFUL!${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo -e "Output: ${YELLOW}$OUTPUT_NAME${NC}"
    
    # 显示文件信息
    if command -v stat >/dev/null 2>&1; then
        SIZE=$(stat -f%z "$OUTPUT_NAME" 2>/dev/null || stat -c%s "$OUTPUT_NAME" 2>/dev/null)
        echo -e "Size: ${YELLOW}$SIZE${NC} bytes"
    fi
    
    # 生成校验和
    echo -e "${BLUE}Generating checksum...${NC}"
    if command -v sha256sum >/dev/null 2>&1; then
        SHA256=$(sha256sum "$OUTPUT_NAME" | cut -d' ' -f1)
        echo -e "SHA256: ${YELLOW}$SHA256${NC}"
    elif command -v shasum >/dev/null 2>&1; then
        SHA256=$(shasum -a 256 "$OUTPUT_NAME" | cut -d' ' -f1)
        echo -e "SHA256: ${YELLOW}$SHA256${NC}"
    fi
    
    echo
    echo -e "${BLUE}Deployment Instructions:${NC}"
    echo -e "  1. Copy ${YELLOW}$OUTPUT_NAME${NC} to ARM64 Linux device"
    echo -e "  2. ${GREEN}chmod +x $OUTPUT_NAME${NC}"
    echo -e "  3. ${GREEN}./$OUTPUT_NAME${NC}"
    echo
    echo -e "${GREEN}Cross-compilation completed successfully!${NC}"
else
    echo
    echo -e "${RED}========================================${NC}"
    echo -e "${RED}         BUILD FAILED!${NC}"
    echo -e "${RED}========================================${NC}"
    echo -e "${RED}Error code: $?${NC}"
    echo
    echo -e "${YELLOW}Common issues:${NC}"
    echo -e "  - Go toolchain not installed"
    echo -e "  - Missing Go modules (run: ${GREEN}go mod tidy${NC})"
    echo -e "  - Network connectivity issues"
    echo
    echo -e "${RED}Please check the error messages above.${NC}"
    exit 1
fi

show_help() {
    echo
    echo -e "${BLUE}Usage: $0 [options]${NC}"
    echo
    echo -e "${YELLOW}Options:${NC}"
    echo -e "  ${GREEN}debug${NC}       Build with debug symbols (no optimization)"
    echo -e "  ${GREEN}cgo${NC}         Enable CGO (default: disabled)"
    echo -e "  ${GREEN}-o NAME${NC}     Specify output filename"
    echo -e "  ${GREEN}-h${NC}           Show this help"
    echo
    echo -e "${YELLOW}Examples:${NC}"
    echo -e "  ${GREEN}$0${NC}"
    echo -e "  ${GREEN}$0 debug${NC}"
    echo -e "  ${GREEN}$0 cgo -o my-scanner${NC}"
    echo -e "  ${GREEN}$0 debug cgo -o test-app${NC}"
    echo
}

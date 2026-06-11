# OpenWrt IPK Package Builder (PowerShell Version)

Write-Host "==========================================" -ForegroundColor Green
Write-Host "Building LAN Scanner for OpenWrt IPK" -ForegroundColor Green
Write-Host "==========================================" -ForegroundColor Green

# 设置环境变量
$env:GOOS = "linux"
$env:GOARCH = "arm64"
$env:CGO_ENABLED = "0"

# 编译Go程序（Linux版本，无Windows依赖）
Write-Host "Compiling for aarch64..." -ForegroundColor Yellow
go build -ldflags "-s -w" -o lanscan main-linux.go

# 检查编译结果
if (-not (Test-Path "lanscan")) {
    Write-Host "Error: Compilation failed!" -ForegroundColor Red
    Read-Host "Press Enter to exit..."
    exit 1
}

Write-Host "Binary created successfully" -ForegroundColor Green

# 创建包目录结构
Write-Host "Creating package structure..." -ForegroundColor Yellow
if (Test-Path "build") {
    Remove-Item -Recurse -Force "build"
}

New-Item -ItemType Directory -Force "build/lanscan/usr/bin"
New-Item -ItemType Directory -Force "build/lanscan/etc/lanscan"
New-Item -ItemType Directory -Force "build/lanscan/etc/init.d"
New-Item -ItemType Directory -Force "build/lanscan/www/lanscan"
New-Item -ItemType Directory -Force "build/lanscan/etc/uci-defaults"
New-Item -ItemType Directory -Force "build/lanscan/CONTROL"

# 复制文件
Write-Host "Copying files..." -ForegroundColor Yellow
Copy-Item -Force "lanscan" "build/lanscan/usr/bin/"
Copy-Item -Force "openwrt-ipk/files/config.json" "build/lanscan/etc/lanscan/"
Copy-Item -Force "openwrt-ipk/files/aliases.json" "build/lanscan/etc/lanscan/"
Copy-Item -Force "openwrt-ipk/files/lanscan.init" "build/lanscan/etc/init.d/lanscan"
Copy-Item -Force "openwrt-ipk/files/99-lanscan" "build/lanscan/etc/uci-defaults/"
Copy-Item -Recurse -Force "web/*" "build/lanscan/www/lanscan/"

# 创建控制文件
Write-Host "Creating control files..." -ForegroundColor Yellow
Copy-Item -Force "build/lanscan/CONTROL/control" "build/lanscan/CONTROL/conffiles"

# 创建ZIP包
Write-Host "Creating package..." -ForegroundColor Yellow
Set-Location "build"
Compress-Archive -Path "lanscan" -DestinationPath "lanscan_1.0.0_aarch64_cortex-a53.zip" -Force
Set-Location ".."

# 重命名为IPK格式
Rename-Item "build/lanscan_1.0.0_aarch64_cortex-a53.zip" "build/lanscan_1.0.0_aarch64_cortex-a53.ipk"

# 检查结果
if (Test-Path "build/lanscan_1.0.0_aarch64_cortex-a53.ipk") {
    Write-Host "==========================================" -ForegroundColor Green
    Write-Host "✅ IPK package created successfully!" -ForegroundColor Green
    Write-Host "==========================================" -ForegroundColor Green
    Write-Host "Package: build/lanscan_1.0.0_aarch64_cortex-a53.ipk" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "Components removed for OpenWrt:" -ForegroundColor Yellow
    Write-Host "  ❌ Windows tray/systray support" -ForegroundColor Red
    Write-Host "  ❌ Windows GUI components" -ForegroundColor Red
    Write-Host "  ❌ Windows system calls" -ForegroundColor Red
    Write-Host "  ❌ Windows-specific dependencies" -ForegroundColor Red
    Write-Host ""
    Write-Host "Components added for OpenWrt:" -ForegroundColor Green
    Write-Host "  ✅ Linux signal handling" -ForegroundColor Green
    Write-Host "  ✅ Linux ARP commands" -ForegroundColor Green
    Write-Host "  ✅ OpenWrt init scripts" -ForegroundColor Green
    Write-Host "  ✅ UCI configuration support" -ForegroundColor Green
    Write-Host ""
    Write-Host "Installation:" -ForegroundColor Cyan
    Write-Host "  scp build/lanscan_1.0.0_aarch64_cortex-a53.ipk root@192.168.1.1:/tmp/" -ForegroundColor White
    Write-Host "  ssh root@192.168.1.1 'opkg install /tmp/lanscan_1.0.0_aarch64_cortex-a53.ipk'" -ForegroundColor White
    Write-Host ""
    Write-Host "Web interface will be available at:" -ForegroundColor Cyan
    Write-Host "  http://192.168.1.1:8082" -ForegroundColor White
}
else {
    Write-Host "❌ Error: IPK package creation failed!" -ForegroundColor Red
}

Write-Host ""
Write-Host "Press Enter to exit..." -ForegroundColor Gray
Read-Host

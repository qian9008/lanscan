# ARM64 Linux部署说明

## 🎯 路径问题修复

### **问题**
Linux环境下MAC厂商数据库文件路径问题：
```
Failed to load MAC vendor database: failed to open vendor file: open data/nmap-mac-prefixes.txt: no such file or directory
```

### **解决方案**
在Linux环境下使用**程序所在目录的绝对路径**：
```go
// 获取程序所在目录
exePath, err := os.Executable()
exeDir := filepath.Dir(exePath)
vendorFile := filepath.Join(exeDir, "data", "nmap-mac-prefixes.txt")
```

## 📦 部署步骤

### **1. 编译ARM64 Linux版本**
```bash
# 使用修复后的编译脚本
.\build-arm64-linux-console.bat
```

### **2. 准备部署文件**
需要复制以下文件到ARM64 Linux设备：
```
lanscan-arm64-linux          # 主程序
data/
├── nmap-mac-prefixes.txt   # MAC厂商数据库
└── aliases.json            # 设备别名（可选）
web/
├── static/                 # 静态资源
└── templates/              # HTML模板
config.json                 # 配置文件
```

### **3. 部署目录结构**
```
/home/user/lanscan/
├── lanscan-arm64-linux
├── data/
│   └── nmap-mac-prefixes.txt
├── web/
│   ├── static/
│   └── templates/
└── config.json
```

### **4. 设置权限和运行**
```bash
# 1. 复制文件到目标设备
scp -r lanscan-arm64-linux data/ web/ config.json user@arm64-device:/home/user/lanscan/

# 2. 登录设备
ssh user@arm64-device

# 3. 进入目录
cd /home/user/lanscan

# 4. 设置执行权限
chmod +x lanscan-arm64-linux

# 5. 运行程序
./lanscan-arm64-linux
```

## 🔧 配置说明

### **config.json示例**
```json
{
  "bind_addr": "0.0.0.0",
  "port": 8080,
  "data_file": "data/devices.json",
  "scan_interval_sec": 30,
  "ping_timeout_ms": 1000,
  "offline_retry_count": 3,
  "offline_retry_interval": 5,
  "max_concurrency": 25,
  "networks": ["192.168.1.0/24"]
}
```

### **网络配置**
- `networks`: 配置要扫描的网段
- `max_concurrency`: 最大并发扫描数
- `scan_interval_sec`: 扫描间隔（秒）

## 🚀 验证部署

### **1. 检查程序启动**
```bash
# 查看程序日志
./lanscan-arm64-linux

# 应该看到：
# MAC vendor database loaded successfully from /home/user/lanscan/data/nmap-mac-prefixes.txt
# Starting web server on 0.0.0.0:8080
```

### **2. 访问Web界面**
```bash
# 浏览器访问
http://设备IP:8080
```

### **3. 检查扫描功能**
- 查看设备列表
- 测试ping功能
- 查看扫描日志

## 🐛 故障排除

### **常见问题**

#### **1. MAC数据库加载失败**
```
症状：Failed to load MAC vendor database
解决：检查data/nmap-mac-prefixes.txt文件是否存在
```

#### **2. 权限问题**
```
症状：Permission denied
解决：chmod +x lanscan-arm64-linux
```

#### **3. 端口占用**
```
症状：bind: address already in use
解决：修改config.json中的端口号或停止占用端口的程序
```

#### **4. 网络扫描无结果**
```
症状：扫描不到设备
解决：检查networks配置是否正确，确保网段可达
```

### **调试模式**
```bash
# 查看详细日志
./lanscan-arm64-linux 2>&1 | tee lanscan.log

# 检查进程状态
ps aux | grep lanscan

# 检查网络连接
netstat -tlnp | grep 8080
```

## 📊 性能优化

### **1. 调整并发数**
```json
{
  "max_concurrency": 50  // 根据设备性能调整
}
```

### **2. 优化扫描间隔**
```json
{
  "scan_interval_sec": 60  // 降低扫描频率减少CPU使用
}
```

### **3. 网络优化**
```json
{
  "ping_timeout_ms": 500,  // 减少超时时间
  "offline_retry_count": 2  // 减少重试次数
}
```

现在ARM64 Linux版本应该能正确加载MAC厂商数据库了！🎉

# LanScan 单元测试指南

## 概述

本项目包含完整的单元测试套件，用于验证网络扫描工具的各个组件功能，无需编译运行即可进行测试验证。

## 测试结构

```
internal/
├── config/
│   ├── config.go          # 配置模块
│   └── config_test.go     # 配置模块测试
├── storage/
│   ├── storage.go         # 存储模块
│   └── storage_test.go    # 存储模块测试
├── scanner/
│   ├── scanner.go         # 扫描器模块
│   └── scanner_test.go    # 扫描器模块测试
├── network/
│   ├── detector.go        # 网络检测模块
│   └── detector_test.go   # 网络检测模块测试
└── ...
main_test.go               # 主程序集成测试
```

## 运行测试

### 运行所有测试
```bash
go test ./...
```

### 运行特定模块测试
```bash
# 配置模块测试
go test ./internal/config

# 存储模块测试
go test ./internal/storage

# 扫描器模块测试
go test ./internal/scanner

# 网络检测模块测试
go test ./internal/network

# 主程序测试
go test .
```

### 运行测试并显示覆盖率
```bash
go test -cover ./...
```

### 运行测试并生成覆盖率报告
```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

### 运行基准测试
```bash
go test -bench=. ./...
```

### 详细测试输出
```bash
go test -v ./...
```

## 测试覆盖范围

### 配置模块 (`internal/config`)
- ✅ 配置加载和默认值
- ✅ 配置文件解析
- ✅ 配置保存功能
- ✅ 数据目录创建
- ✅ 配置验证逻辑
- ✅ 并发安全性

### 存储模块 (`internal/storage`)
- ✅ 设备信息管理
- ✅ 事件记录功能
- ✅ 在线设备查询
- ✅ 并发访问安全
- ✅ 边界条件处理
- ✅ 内存模式运行

### 扫描器模块 (`internal/scanner`)
- ✅ 扫描器初始化
- ✅ 网络配置管理
- ✅ 网段过滤逻辑
- ✅ DNS缓存功能
- ✅ 扫描状态管理
- ✅ 并发安全性

### 网络检测模块 (`internal/network`)
- ✅ 网络接口检测
- ✅ IP前缀提取
- ✅ APIPA地址过滤
- ✅ 网络活跃性检查
- ✅ 并发安全性

### 主程序集成测试
- ✅ 组件初始化
- ✅ HTTP服务器功能
- ✅ 设备生命周期
- ✅ 错误处理
- ✅ 配置验证

## 测试特性

### Mock测试
- 使用Mock存储避免文件I/O依赖
- 模拟网络环境进行测试
- 隔离测试环境，确保测试可重复

### 并发测试
- 验证多goroutine访问安全性
- 测试竞态条件
- 确保数据一致性

### 边界条件测试
- 空值处理
- 无效输入验证
- 极端情况处理

### 性能测试
- 基准测试覆盖关键操作
- 性能回归检测
- 内存使用优化验证

## 测试数据

### 测试配置
```json
{
  "bind_addr": "127.0.0.1",
  "port": 8080,
  "scan_interval_sec": 5,
  "ping_timeout_ms": 100,
  "offline_retry_count": 2,
  "offline_retry_interval": 1,
  "scan_networks": ["192.168.1.0/24"],
  "exclude_networks": []
}
```

### 测试设备数据
```json
{
  "ip": "192.168.1.1",
  "hostname": "test-device",
  "mac": "00:11:22:33:44:55",
  "vendor": "Test Vendor",
  "online": true
}
```

## 持续集成

### GitHub Actions配置示例
```yaml
name: Tests
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v2
    - uses: actions/setup-go@v2
      with:
        go-version: '1.21'
    - run: go test -v -cover ./...
```

## 测试最佳实践

### 1. 测试命名
- 使用描述性的测试函数名
- 遵循 `TestFunctionName_Condition` 格式

### 2. 测试结构
```go
func TestFunctionName(t *testing.T) {
    // Arrange - 准备测试数据
    cfg := createTestConfig()
    
    // Act - 执行测试操作
    result := functionUnderTest(cfg)
    
    // Assert - 验证结果
    if result != expected {
        t.Errorf("Expected %v, got %v", expected, result)
    }
}
```

### 3. 表格驱动测试
```go
tests := []struct {
    name     string
    input    string
    expected string
}{
    {"测试用例1", "input1", "expected1"},
    {"测试用例2", "input2", "expected2"},
}

for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        result := function(tt.input)
        if result != tt.expected {
            t.Errorf("Expected %s, got %s", tt.expected, result)
        }
    })
}
```

## 故障排除

### 常见问题

1. **权限错误**
   ```bash
   # 确保有足够的权限执行网络操作
   sudo go test ./internal/network
   ```

2. **端口占用**
   ```bash
   # 测试使用随机端口避免冲突
   go test -v .
   ```

3. **依赖缺失**
   ```bash
   # 下载测试依赖
   go mod tidy
   go mod download
   ```

### 调试测试
```bash
# 运行特定测试并输出详细信息
go test -v -run TestFunctionName ./internal/module

# 显示测试覆盖的函数
go test -coverprofile=coverage.out ./internal/module
go tool cover -func=coverage.out
```

## 贡献指南

### 添加新测试
1. 在对应模块创建 `*_test.go` 文件
2. 遵循现有测试模式和命名规范
3. 确保测试覆盖正常和异常情况
4. 添加必要的基准测试

### 测试维护
- 定期运行测试确保功能正常
- 更新测试数据以匹配代码变更
- 保持测试覆盖率在80%以上
- 定期检查和优化基准测试性能

通过这套完整的测试体系，可以确保代码质量和功能稳定性，无需频繁编译运行即可验证代码正确性。

# 平台特定代码重构总结

## 重构目标
将Linux特定的代码从主`scanner.go`文件中移出，按照良好的架构原则分离平台特定的实现。

## 重构内容

### 1. 移除的Linux特定代码

#### 从 `scanner.go` 中移除：
- `systemPing` 函数中的Linux ping命令逻辑
- `queryARPTable` 函数中的Linux ARP查询逻辑  
- `getMACAddressFromARPTable` 函数中的Linux ARP查询逻辑

### 2. 新增的平台特定实现

#### `scanner_linux.go` 新增：
```go
// systemPingPlatform Linux平台的系统ping实现
func (s *Scanner) systemPingPlatform(ip string, timeoutMs int) bool
```
- 使用Linux ping命令参数：`-c 1 -W <seconds>`
- 包含编码转换处理
- Linux特定的成功检测逻辑

#### `scanner_windows.go` 新增：
```go
// systemPingPlatform Windows平台的系统ping实现  
func (s *Scanner) systemPingPlatform(ip string, timeoutMs int) bool
```
- 使用Windows ping命令参数：`-n 1 -w <milliseconds>`
- 包含编码转换处理
- Windows特定的成功检测逻辑

### 3. 主文件重构

#### `scanner.go` 修改：
```go
// systemPing 使用系统ping命令作为备用方案
func (s *Scanner) systemPing(ip string, timeout time.Duration) bool {
    // 调用平台特定的systemPing实现
    return s.systemPingPlatform(ip, int(timeout.Milliseconds()))
}
```

## 架构改进

### 1. 关注点分离
- 主文件只包含通用逻辑
- 平台特定代码分别放在对应文件中
- 使用Go的build tags进行平台条件编译

### 2. 函数命名规范
- 主文件：`systemPing` - 通用接口
- 平台文件：`systemPingPlatform` - 平台特定实现
- 避免了递归调用问题

### 3. 编码转换统一
- 所有平台都使用`convertToUTF8`函数处理编码
- Windows主要处理GBK→UTF-8转换
- Linux作为预防措施

## 文件结构

```
internal/scanner/
├── scanner.go              # 主文件，通用逻辑
├── scanner_linux.go        # Linux特定实现
├── scanner_windows.go      # Windows特定实现
└── scanner.go.bak         # 备份文件
```

## 编译测试
```bash
go build -o lanscan-platform-refactored.exe main.go
```

## 兼容性
- Windows：使用`//go:build windows`标签
- Linux：使用`//go:build linux`标签
- 其他平台：会使用主文件中的默认实现

## 优势
1. **可维护性**：平台特定代码分离，易于维护
2. **可扩展性**：新增平台支持只需添加对应文件
3. **代码清晰**：主文件逻辑更简洁
4. **编译优化**：只编译当前平台需要的代码

## 注意事项
- 确保所有平台文件中的函数签名一致
- 主文件中的调用要正确匹配平台特定函数名
- 测试各平台的编译和运行正常

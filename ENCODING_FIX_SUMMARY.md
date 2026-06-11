# Windows中文乱码修复总结

## 问题描述
在Windows系统上运行lanscan程序时，系统ping和ARP命令的输出出现中文乱码，例如：
```
192.168.50.23  Ping ͳϢ:
    ݰ: ѷ = 1ѽ = 0ʧ = 1 (100% ʧ)
```

## 问题原因
Windows系统默认使用GBK编码，而Go程序期望UTF-8编码，导致中文字符显示为乱码。

## 解决方案

### 1. 添加编码转换函数
在 `internal/scanner/scanner.go` 中添加了 `convertToUTF8` 函数：
```go
// convertToUTF8 将字符串转换为UTF-8编码，处理Windows中文乱码
func (s *Scanner) convertToUTF8(input string) string {
    // 如果不是Windows系统，直接返回
    if runtime.GOOS != "windows" {
        return input
    }

    // 尝试从GBK转换为UTF-8
    reader := transform.NewReader(strings.NewReader(input), simplifiedchinese.GBK.NewDecoder())
    decoded, err := io.ReadAll(reader)
    if err != nil {
        // 转换失败，返回原始字符串
        return input
    }

    return string(decoded)
}
```

### 2. 修改系统ping命令
在 `systemPing` 函数中添加编码转换：
```go
outputStr := s.convertToUTF8(string(output))
log.Printf("系统ping失败: %v, 输出: %s", err, outputStr)
```

### 3. 修改Windows平台ARP查询
在 `internal/scanner/scanner_windows.go` 中的 `performWindowsARPScan` 函数添加编码转换：
```go
// 转换编码以处理中文乱码
outputStr := s.convertToUTF8(string(output))
```

### 4. 修改Linux平台ARP查询
在 `internal/scanner/scanner_linux.go` 中的 `performLinuxARPScan` 函数添加编码转换：
```go
// 转换编码以处理可能的乱码
outputStr := s.convertToUTF8(string(output))
```

### 5. 修改主文件中的ARP查询函数
在 `internal/scanner/scanner.go` 中的 `queryARPTable` 和 `getMACAddressFromARPTable` 函数：
- Windows部分：直接使用编码转换
- Linux/macOS部分：调用平台特定的函数

## 依赖添加
需要确保 `go.mod` 中包含以下依赖：
```go
golang.org/x/text v0.9.0
```

## 测试验证
编译测试：
```bash
go build -o lanscan-fixed-encoding.exe main.go
```

## 预期效果
修复后，Windows系统上的ping和ARP命令输出应该正确显示中文，例如：
```
192.168.50.23 的 Ping 统计信息:
    数据包: 已发送 = 1，已接收 = 0，丢失 = 1 (100% 丢失)
```

## 文件修改清单
1. `internal/scanner/scanner.go` - 添加编码转换函数，修改ping和ARP查询
2. `internal/scanner/scanner_windows.go` - 修改Windows平台ARP扫描
3. `internal/scanner/scanner_linux.go` - 修改Linux平台ARP扫描

## 注意事项
- 该修复主要针对Windows系统的GBK编码问题
- Linux/macOS系统也添加了编码转换，以防万一
- 使用了 `golang.org/x/text` 库进行编码转换
- 转换失败时会返回原始字符串，确保程序不会崩溃

package scanner

import (
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// ScanConfig 扫描配置常量
const (
	DefaultMaxConcurrency = 25   // 默认最大并发数
	DefaultIPRangeStart   = 1    // IP范围开始
	DefaultIPRangeEnd     = 254  // IP范围结束
	DefaultPortStart      = 8080 // 端口范围开始
	DefaultPortEnd        = 8090 // 端口范围结束
)

// PlatformCommand 平台特定命令配置
type PlatformCommand struct {
	PingArgs   []string
	ARPArgs    []string
	HideWindow bool
	Encoding   string
}

// GetPlatformCommand 获取平台特定命令配置
func GetPlatformCommand() *PlatformCommand {
	switch runtime.GOOS {
	case "windows":
		return &PlatformCommand{
			PingArgs:   []string{"-n", "1", "-w"},
			ARPArgs:    []string{"arp", "-a"},
			HideWindow: true,
			Encoding:   "gbk",
		}
	case "linux", "darwin":
		return &PlatformCommand{
			PingArgs:   []string{"-c", "1", "-W"},
			ARPArgs:    []string{"arp", "-n"},
			HideWindow: false,
			Encoding:   "utf-8",
		}
	default:
		// 默认使用Linux配置
		return &PlatformCommand{
			PingArgs:   []string{"-c", "1", "-W"},
			ARPArgs:    []string{"arp", "-n"},
			HideWindow: false,
			Encoding:   "utf-8",
		}
	}
}

// SetCommandAttributes 设置平台特定命令属性
func SetCommandAttributes(cmd *exec.Cmd) {
	// 暂时简化，不设置窗口隐藏
	// TODO: 修复Windows窗口隐藏功能
}

// BuildPingCommand 构建ping命令
func BuildPingCommand(ip string, timeoutMs int) *exec.Cmd {
	platform := GetPlatformCommand()
	args := make([]string, len(platform.PingArgs))
	copy(args, platform.PingArgs)

	// 添加超时参数
	if runtime.GOOS == "windows" {
		args = append(args, strconv.Itoa(timeoutMs))
	} else {
		args = append(args, strconv.Itoa(timeoutMs/1000))
	}
	args = append(args, ip)

	cmd := exec.Command("ping", args...)
	SetCommandAttributes(cmd)
	return cmd
}

// BuildARPCommand 构建ARP命令
func BuildARPCommand(ip string) *exec.Cmd {
	platform := GetPlatformCommand()
	args := make([]string, len(platform.ARPArgs))
	copy(args, platform.ARPArgs)
	args = append(args, ip)

	cmd := exec.Command(args[0], args[1:]...)
	SetCommandAttributes(cmd)
	return cmd
}

// ParsePingOutput 解析ping输出
func ParsePingOutput(output string, platform *PlatformCommand) bool {
	outputStr := strings.ToLower(output)

	switch runtime.GOOS {
	case "windows":
		return strings.Contains(outputStr, "ttl=") || strings.Contains(outputStr, "bytes=")
	case "linux", "darwin":
		return strings.Contains(outputStr, "bytes from") && strings.Contains(outputStr, "time=")
	default:
		return strings.Contains(outputStr, "ttl=") || strings.Contains(outputStr, "bytes=")
	}
}

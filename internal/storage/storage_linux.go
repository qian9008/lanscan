// +build linux

package storage

import (
	"os/exec"
)

// setCommandAttributes 设置Linux平台的命令属性
func (s *Storage) setCommandAttributes(cmd *exec.Cmd) {
	// Linux平台不需要隐藏窗口，保持默认设置
	// 可以设置其他Linux特定的选项，如用户权限等
}

// setGatewayCommandAttributes 设置获取网关命令的Linux特定属性
func (s *Storage) setGatewayCommandAttributes(cmd *exec.Cmd) {
	// Linux平台不需要隐藏窗口
	// 可以设置其他Linux特定的选项
}

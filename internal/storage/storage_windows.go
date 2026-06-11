// +build windows

package storage

import (
	"os/exec"
	"syscall"
)

// setCommandAttributes 设置Windows平台的命令属性
func (s *Storage) setCommandAttributes(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

// setGatewayCommandAttributes 设置获取网关命令的Windows特定属性
func (s *Storage) setGatewayCommandAttributes(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

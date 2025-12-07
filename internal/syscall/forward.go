// 转发给Linux内核
package syscall

import (
	"syscall"
)

// Forwarder 转发器
type Forwarder interface {
	// Forward 转发系统调用给Linux内核
	Forward(syscallNum int, args ...uintptr) (uintptr, error)

	// ForwardRaw 原始转发
	ForwardRaw(syscallNum int, arg1, arg2, arg3 uintptr) (uintptr, uintptr, syscall.Errno)

	// IsForwardable 判断是否可以转发
	IsForwardable(syscallNum int) bool
}

// LinuxForwarder Linux内核转发器
type LinuxForwarder struct {
	forwardableSyscalls map[int]bool
}

// NewLinuxForwarder 创建Linux转发器
func NewLinuxForwarder() *LinuxForwarder {
	// TODO: 实现构造函数，初始化可转发的系统调用
}

// Forward 转发系统调用
func (lf *LinuxForwarder) Forward(syscallNum int, args ...uintptr) (uintptr, error) {
	// TODO: 实现转发逻辑
}

// TODO: 实现更多转发方法

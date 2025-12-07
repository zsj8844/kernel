// 系统调用分发器
package syscall

import (
	"fake-kernel/internal/interceptor"
	"fake-kernel/internal/kal"
)

// SyscallDispatcher 系统调用分发器
type SyscallDispatcher interface {
	kal.Module

	// Dispatch 分发系统调用
	Dispatch(req *interceptor.InterruptRequest) (*interceptor.InterruptResponse, error)

	// RegisterHandler 注册处理函数
	RegisterHandler(syscallNum int, handler SyscallHandler) error

	// UnregisterHandler 注销处理函数
	UnregisterHandler(syscallNum int) error

	// GetHandler 获取处理函数
	GetHandler(syscallNum int) (SyscallHandler, bool)
}

// SyscallHandler 系统调用处理函数
type SyscallHandler func(*SyscallContext) (uintptr, error)

// SyscallContext 系统调用上下文
type SyscallContext struct {
	Request   *interceptor.InterruptRequest
	Registers map[string]uintptr
	Memory    []byte
}

// TODO: 实现SyscallDispatcher接口

// 系统调用分发器
package syscall

import (
	"fake-kernel/internal/interceptor"
	"fake-kernel/internal/kal"
	"fmt"
	"sync"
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

// SyscallDispatcherImpl 系统调用分发器实现
type SyscallDispatcherImpl struct {
	handlers map[int]SyscallHandler
	mu       sync.RWMutex
	name     string
	status   kal.ModuleStatus
}

// NewSyscallDispatcher 创建系统调用分发器
func NewSyscallDispatcher() *SyscallDispatcherImpl {
	dispatcher := &SyscallDispatcherImpl{
		handlers: make(map[int]SyscallHandler),
		name:     "syscall-dispatcher",
		status: kal.ModuleStatus{
			Name:      "syscall-dispatcher",
			IsRunning: false,
		},
	}

	// 注册默认的系统调用处理器
	dispatcher.registerDefaultHandlers()

	return dispatcher
}

// registerDefaultHandlers 注册默认处理器
func (sd *SyscallDispatcherImpl) registerDefaultHandlers() {
	// 示例处理器注册
	sd.handlers[1] = GetpidHandler  // getpid
	sd.handlers[2] = GetppidHandler // getppid
	sd.handlers[3] = ReadHandler    // read
	sd.handlers[4] = WriteHandler   // write
	sd.handlers[5] = OpenHandler    // open
}

// Name 返回模块名称
func (sd *SyscallDispatcherImpl) Name() string {
	return sd.name
}

// Init 初始化模块
func (sd *SyscallDispatcherImpl) Init() error {
	sd.mu.Lock()
	defer sd.mu.Unlock()
	sd.status.IsRunning = false
	return nil
}

// Start 启动模块
func (sd *SyscallDispatcherImpl) Start() error {
	sd.mu.Lock()
	defer sd.mu.Unlock()
	sd.status.IsRunning = true
	return nil
}

// Stop 停止模块
func (sd *SyscallDispatcherImpl) Stop() error {
	sd.mu.Lock()
	defer sd.mu.Unlock()
	sd.status.IsRunning = false
	return nil
}

// GetStatus 获取模块状态
func (sd *SyscallDispatcherImpl) GetStatus() kal.ModuleStatus {
	sd.mu.RLock()
	defer sd.mu.RUnlock()
	return sd.status
}

// SetDependency 设置依赖
func (sd *SyscallDispatcherImpl) SetDependency(name string, module kal.Module) {
	// 空实现
}

// Dispatch 分发系统调用
func (sd *SyscallDispatcherImpl) Dispatch(req *interceptor.InterruptRequest) (*interceptor.InterruptResponse, error) {
	sd.mu.RLock()
	handler, exists := sd.handlers[req.SyscallNum]
	sd.mu.RUnlock()

	if !exists {
		// 如果没有找到处理函数，返回转发给内核的动作
		return &interceptor.InterruptResponse{
			RequestID: req.RequestID,
			Action:    interceptor.ActionForwardToKernel,
			Result:    0,
			ErrorCode: 0,
		}, nil
	}

	// 创建系统调用上下文
	ctx := &SyscallContext{
		Request:   req,
		Registers: make(map[string]uintptr),
		Memory:    make([]byte, 0),
	}

	// 如果有寄存器信息，填充到上下文中
	if req.Registers != nil {
		ctx.Registers["EAX"] = req.Registers.EAX
		ctx.Registers["EBX"] = req.Registers.EBX
		ctx.Registers["ECX"] = req.Registers.ECX
		ctx.Registers["EDX"] = req.Registers.EDX
		ctx.Registers["EDI"] = req.Registers.EDI
		ctx.Registers["ESI"] = req.Registers.ESI
		ctx.Registers["EBP"] = req.Registers.EBP
		ctx.Registers["ESP"] = req.Registers.ESP
	}

	// 执行处理函数
	result, err := handler(ctx)

	action := interceptor.ActionHandleLocally
	errorCode := 0
	if err != nil {
		action = interceptor.ActionForwardToKernel
		errorCode = 1
	}

	// 返回响应
	return &interceptor.InterruptResponse{
		RequestID: req.RequestID,
		Action:    action,
		Result:    result,
		ErrorCode: errorCode,
	}, nil
}

// RegisterHandler 注册处理函数
func (sd *SyscallDispatcherImpl) RegisterHandler(syscallNum int, handler SyscallHandler) error {
	if handler == nil {
		return fmt.Errorf("handler cannot be nil")
	}

	sd.mu.Lock()
	defer sd.mu.Unlock()

	sd.handlers[syscallNum] = handler
	return nil
}

// UnregisterHandler 注销处理函数
func (sd *SyscallDispatcherImpl) UnregisterHandler(syscallNum int) error {
	sd.mu.Lock()
	defer sd.mu.Unlock()

	if _, exists := sd.handlers[syscallNum]; !exists {
		return fmt.Errorf("handler for syscall %d not found", syscallNum)
	}

	delete(sd.handlers, syscallNum)
	return nil
}

// GetHandler 获取处理函数
func (sd *SyscallDispatcherImpl) GetHandler(syscallNum int) (SyscallHandler, bool) {
	sd.mu.RLock()
	defer sd.mu.RUnlock()

	handler, exists := sd.handlers[syscallNum]
	return handler, exists
}

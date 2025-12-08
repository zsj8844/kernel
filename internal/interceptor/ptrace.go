// ptrace实现：允许一个进程控制、监控另一个进程 —— 能读取 / 修改后者的寄存器、内存，还能拦截其系统调用、单步执行指令
package interceptor

import (
	"sync"
)

// PtraceInterceptor ptrace实现的拦截器
type PtraceInterceptor struct {
	interceptor Interceptor
	tracedPIDs  map[int]*TracedProcess
	mu          sync.RWMutex
}

// TracedProcess 被跟踪的进程
type TracedProcess struct {
	PID     int
	Status  TraceStatus
	Threads []int // 线程ID
	// TODO: 添加更多跟踪信息
}

// TraceStatus 跟踪状态
type TraceStatus int

const (
	StatusNotTracing TraceStatus = iota
	StatusAttaching
	StatusTracing
	StatusDetaching
	StatusError
)

// NewPtraceInterceptor 创建ptrace拦截器
func NewPtraceInterceptor() *PtraceInterceptor {
	// TODO: 实现构造函数
	return &PtraceInterceptor{
		tracedPIDs: make(map[int]*TracedProcess),
	}
}

// Attach 附加到进程
func (pi *PtraceInterceptor) Attach(pid int) error {
	// TODO: 实现ptrace附加
	return nil
}

// Detach 从进程分离
func (pi *PtraceInterceptor) Detach(pid int) error {
	// TODO: 实现ptrace分离
	return nil
}

// HandleSyscall 处理系统调用
func (pi *PtraceInterceptor) HandleSyscall(pid int) error {
	// TODO: 实现系统调用处理
	return nil
}

//拦截进程的系统调用（对应架构图的 IntHandler），进程触发 syscall 时暂停，假内核读取寄存器、判断权限，处理完后让进程继续运行。

// ReadRegisters 读取寄存器
func (pi *PtraceInterceptor) ReadRegisters(pid int) (*RegState, error) {
	// TODO: 实现寄存器读取
	_ = pid // 临时使用pid参数，避免编译错误
	return nil, nil
}

// WriteRegisters 写入寄存器
func (pi *PtraceInterceptor) WriteRegisters(pid int, regs *RegState) error {
	// TODO: 实现寄存器写入
	_ = pid  // 临时使用pid参数，避免编译错误
	_ = regs // 临时使用regs参数，避免编译错误
	return nil
}

// TODO: 添加更多ptrace相关方法

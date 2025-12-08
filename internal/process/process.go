// 进程管理主接口
package process

import (
	"fake-kernel/internal/kal"
	"time"
)

// ProcessManager 进程管理器接口
type ProcessManager interface {
	kal.Module

	// CreateProcess 创建进程
	CreateProcess(name string, entryPoint uintptr) (*Process, error)

	// DestroyProcess 销毁进程
	DestroyProcess(pid int) error

	// GetProcess 获取进程
	GetProcess(pid int) (*Process, bool)

	// ListProcesses 列出所有进程
	ListProcesses() []*Process

	// GetProcessCount 获取进程数量
	GetProcessCount() int

	// UpdateProcessState 更新进程状态
	UpdateProcessState(pid int, state ProcessState) error

	// SaveProcessContext 保存进程上下文
	SaveProcessContext(pid int, context *ProcessContext) error

	// RestoreProcessContext 恢复进程上下文
	RestoreProcessContext(pid int) (*ProcessContext, error)
}

// ProcessMemory 进程内存信息
type ProcessMemory struct {
	VirtualAddress uintptr   // 虚拟地址
	PhysicalPages  []uintptr // 物理页地址列表
	Size           uint64    // 内存大小（字节）
	Permissions    string    // 内存权限（rwx）
}

// Process 进程结构
type Process struct {
	PID        int             // 进程ID
	Name       string          // 进程名
	State      ProcessState    // 进程状态
	Priority   int             // 优先级
	Context    *ProcessContext // 进程上下文
	MemoryInfo *ProcessMemory  // 内存信息
	CreateTime time.Time       // 创建时间
	RunTime    time.Duration   // 运行时间
}

// ProcessState 进程状态
type ProcessState int

const (
	ProcessNew        ProcessState = iota // 新建
	ProcessReady                          // 就绪
	ProcessRunning                        // 运行
	ProcessWaiting                        // 等待
	ProcessTerminated                     // 终止
)

// ProcessContext 进程上下文
type ProcessContext struct {
	Registers map[string]uintptr // 寄存器值
	PC        uintptr            // 程序计数器
	SP        uintptr            // 栈指针
	Flags     uintptr            // 标志寄存器
	// TODO: 添加更多上下文信息
}

// TODO: 实现ProcessManager接口

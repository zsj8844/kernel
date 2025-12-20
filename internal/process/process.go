// 进程管理主接口
package process

import (
	"fake-kernel/internal/kal"
	"fmt"
	"sync"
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

// ProcessManagerImpl 进程管理器实现
type ProcessManagerImpl struct {
	processes map[int]*Process
	contexts  map[int]*ProcessContext
	mu        sync.RWMutex
	nextPID   int
}

// NewProcessManager 创建进程管理器
func NewProcessManager() *ProcessManagerImpl {
	return &ProcessManagerImpl{
		processes: make(map[int]*Process),
		contexts:  make(map[int]*ProcessContext),
		nextPID:   1,
	}
}

// Name 返回模块名称
func (pm *ProcessManagerImpl) Name() string {
	return "process-manager"
}

// Init 初始化模块
func (pm *ProcessManagerImpl) Init() error {
	// 初始化操作
	return nil
}

// Start 启动模块
func (pm *ProcessManagerImpl) Start() error {
	// 启动操作
	return nil
}

// Stop 停止模块
func (pm *ProcessManagerImpl) Stop() error {
	// 停止操作
	return nil
}

// GetStatus 获取模块状态
func (pm *ProcessManagerImpl) GetStatus() kal.ModuleStatus {
	return kal.ModuleStatus{
		Name:      pm.Name(),
		IsRunning: true,
		LastError: nil,
	}
}

// SetDependency 设置依赖
func (pm *ProcessManagerImpl) SetDependency(name string, module kal.Module) {
	// 空实现
}

// CreateProcess 创建进程
func (pm *ProcessManagerImpl) CreateProcess(name string, entryPoint uintptr) (*Process, error) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	pid := pm.nextPID
	pm.nextPID++

	process := &Process{
		PID:        pid,
		Name:       name,
		State:      ProcessNew,
		Priority:   0,
		CreateTime: time.Now(),
		Context: &ProcessContext{
			Registers: make(map[string]uintptr),
			PC:        entryPoint,
			SP:        0,
			Flags:     0,
		},
		MemoryInfo: &ProcessMemory{
			VirtualAddress: entryPoint,
			PhysicalPages:  make([]uintptr, 0),
			Size:           0,
			Permissions:    "rwx",
		},
	}

	pm.processes[pid] = process
	return process, nil
}

// DestroyProcess 销毁进程
func (pm *ProcessManagerImpl) DestroyProcess(pid int) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if _, exists := pm.processes[pid]; !exists {
		return fmt.Errorf("process with PID %d not found", pid)
	}

	// 更新进程状态为终止
	pm.processes[pid].State = ProcessTerminated
	pm.processes[pid].RunTime = time.Since(pm.processes[pid].CreateTime)

	// 删除进程和上下文
	delete(pm.processes, pid)
	delete(pm.contexts, pid)

	return nil
}

// GetProcess 获取进程
func (pm *ProcessManagerImpl) GetProcess(pid int) (*Process, bool) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	process, exists := pm.processes[pid]
	return process, exists
}

// ListProcesses 列出所有进程
func (pm *ProcessManagerImpl) ListProcesses() []*Process {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	processes := make([]*Process, 0, len(pm.processes))
	for _, process := range pm.processes {
		processes = append(processes, process)
	}

	return processes
}

// GetProcessCount 获取进程数量
func (pm *ProcessManagerImpl) GetProcessCount() int {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	return len(pm.processes)
}

// UpdateProcessState 更新进程状态
func (pm *ProcessManagerImpl) UpdateProcessState(pid int, state ProcessState) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	process, exists := pm.processes[pid]
	if !exists {
		return fmt.Errorf("process with PID %d not found", pid)
	}

	process.State = state
	return nil
}

// SaveProcessContext 保存进程上下文
func (pm *ProcessManagerImpl) SaveProcessContext(pid int, context *ProcessContext) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if _, exists := pm.processes[pid]; !exists {
		return fmt.Errorf("process with PID %d not found", pid)
	}

	pm.contexts[pid] = context
	return nil
}

// RestoreProcessContext 恢复进程上下文
func (pm *ProcessManagerImpl) RestoreProcessContext(pid int) (*ProcessContext, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	if _, exists := pm.processes[pid]; !exists {
		return nil, fmt.Errorf("process with PID %d not found", pid)
	}

	context, exists := pm.contexts[pid]
	if !exists {
		return nil, fmt.Errorf("context for process with PID %d not found", pid)
	}

	return context, nil
}

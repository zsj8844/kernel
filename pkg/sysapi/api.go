// 系统API接口
package sysapi

import (
	"fake-kernel/internal/interceptor"
	"fake-kernel/internal/kernel"
	"fake-kernel/internal/process"
	"fake-kernel/internal/scheduler"
	"fake-kernel/internal/syscall"
	"fmt"
)

// SystemAPI 系统API接口
type SystemAPI interface {
	// Kernel management
	InitializeKernel() error
	StartKernel() error
	StopKernel() error
	GetKernelStatus() *kernel.KernelStatus

	// Process management
	CreateProcess(name string, entryPoint uintptr) (*process.Process, error)
	DestroyProcess(pid int) error
	GetProcess(pid int) (*process.Process, bool)
	ListProcesses() []*process.Process
	UpdateProcessState(pid int, state process.ProcessState) error

	// Scheduling
	Schedule() (int, error)
	AddProcessToSchedule(pid int, priority int) error
	RemoveProcessFromSchedule(pid int) error

	// System calls
	DispatchSyscall(req *interceptor.InterruptRequest) (*interceptor.InterruptResponse, error)
	RegisterSyscallHandler(syscallNum int, handler syscall.SyscallHandler) error

	// Utilities
	GetSystemInfo() *SystemInfo
}

// SystemInfo 系统信息
type SystemInfo struct {
	KernelVersion string
	ProcessCount  int
	Uptime        int64
	LoadAverage   float64
}

// SystemAPIImpl 系统API实现
type SystemAPIImpl struct {
	kernel     kernel.FakeKernel
	processMgr process.ProcessManager
	scheduler  scheduler.Scheduler
	dispatcher syscall.SyscallDispatcher
}

// NewSystemAPI 创建系统API实例
func NewSystemAPI() SystemAPI {
	// 创建各个组件
	kernelImpl := &kernel.FakeKernelImpl{}
	processMgr := process.NewProcessManager()
	schedulerImpl := scheduler.NewSchedulerImpl(4) // 4个VCPU
	dispatcher := syscall.NewSyscallDispatcher()

	// 创建系统API实例
	api := &SystemAPIImpl{
		kernel:     kernelImpl,
		processMgr: processMgr,
		scheduler:  schedulerImpl,
		dispatcher: dispatcher,
	}

	return api
}

// InitializeKernel 初始化内核
func (s *SystemAPIImpl) InitializeKernel() error {
	return s.kernel.Initialize()
}

// StartKernel 启动内核
func (s *SystemAPIImpl) StartKernel() error {
	return s.kernel.Run()
}

// StopKernel 停止内核
func (s *SystemAPIImpl) StopKernel() error {
	return s.kernel.Shutdown()
}

// GetKernelStatus 获取内核状态
func (s *SystemAPIImpl) GetKernelStatus() *kernel.KernelStatus {
	status := s.kernel.GetKernelStatus()
	return &status
}

// CreateProcess 创建进程
func (s *SystemAPIImpl) CreateProcess(name string, entryPoint uintptr) (*process.Process, error) {
	return s.processMgr.CreateProcess(name, entryPoint)
}

// DestroyProcess 销毁进程
func (s *SystemAPIImpl) DestroyProcess(pid int) error {
	return s.processMgr.DestroyProcess(pid)
}

// GetProcess 获取进程
func (s *SystemAPIImpl) GetProcess(pid int) (*process.Process, bool) {
	return s.processMgr.GetProcess(pid)
}

// ListProcesses 列出所有进程
func (s *SystemAPIImpl) ListProcesses() []*process.Process {
	return s.processMgr.ListProcesses()
}

// UpdateProcessState 更新进程状态
func (s *SystemAPIImpl) UpdateProcessState(pid int, state process.ProcessState) error {
	return s.processMgr.UpdateProcessState(pid, state)
}

// Schedule 进行调度
func (s *SystemAPIImpl) Schedule() (int, error) {
	return s.scheduler.Schedule()
}

// AddProcessToSchedule 添加进程到调度队列
func (s *SystemAPIImpl) AddProcessToSchedule(pid int, priority int) error {
	return s.scheduler.AddProcess(pid, priority)
}

// RemoveProcessFromSchedule 从调度队列移除进程
func (s *SystemAPIImpl) RemoveProcessFromSchedule(pid int) error {
	return s.scheduler.RemoveProcess(pid)
}

// DispatchSyscall 分发系统调用
func (s *SystemAPIImpl) DispatchSyscall(req *interceptor.InterruptRequest) (*interceptor.InterruptResponse, error) {
	return s.dispatcher.Dispatch(req)
}

// RegisterSyscallHandler 注册系统调用处理函数
func (s *SystemAPIImpl) RegisterSyscallHandler(syscallNum int, handler syscall.SyscallHandler) error {
	return s.dispatcher.RegisterHandler(syscallNum, handler)
}

// GetSystemInfo 获取系统信息
func (s *SystemAPIImpl) GetSystemInfo() *SystemInfo {
	status := s.kernel.GetKernelStatus()

	return &SystemInfo{
		KernelVersion: "fake-kernel v1.0",
		ProcessCount:  s.processMgr.GetProcessCount(),
		Uptime:        int64(status.Uptime.Seconds()),
		LoadAverage:   status.CPUUsage,
	}
}

// Helper functions 辅助函数

// GetProcessByID 通过ID获取进程
func (s *SystemAPIImpl) GetProcessByID(pid int) (*process.Process, error) {
	process, exists := s.processMgr.GetProcess(pid)
	if !exists {
		return nil, fmt.Errorf("process with PID %d not found", pid)
	}
	return process, nil
}

// SetProcessPriority 设置进程优先级
func (s *SystemAPIImpl) SetProcessPriority(pid int, priority int) error {
	return s.scheduler.UpdateProcessPriority(pid, priority)
}

// GetSchedulerStats 获取调度器统计信息
func (s *SystemAPIImpl) GetSchedulerStats() *scheduler.SchedulerStats {
	return s.scheduler.GetSchedulerStats()
}

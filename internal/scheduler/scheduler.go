// 调度器主接口
package scheduler

import (
	"fake-kernel/internal/kal"
	"fmt"
	"sync"
	"time"
)

// Scheduler 调度器接口
type Scheduler interface {
	kal.Module

	// Schedule 进行调度
	Schedule() (int, error)

	// AddProcess 添加进程到调度队列
	AddProcess(pid int, priority int) error

	// RemoveProcess 从调度队列移除进程
	RemoveProcess(pid int) error

	// UpdateProcessPriority 更新进程优先级
	UpdateProcessPriority(pid int, newPriority int) error

	// GetCurrentProcess 获取当前运行的进程
	GetCurrentProcess() (int, bool)

	// GetReadyProcessCount 获取就绪进程数量
	GetReadyProcessCount() int

	// GetSchedulerStats 获取调度器统计
	GetSchedulerStats() *SchedulerStats

	// SetPolicy 设置调度策略
	SetPolicy(policy SchedulingPolicy) error
}

// SchedulerImpl 调度器实现
type SchedulerImpl struct {
	policy         SchedulingPolicy
	readyQueue     *ProcessQueue
	currentProcess int
	vcpuCount      int
	vcpus          []VCPUAssigner
	mu             sync.RWMutex
	stats          *SchedulerStats
}

// SchedulerStats 调度器统计
type SchedulerStats struct {
	TotalSchedules       uint64
	TotalContextSwitches uint64
	AvgWaitTime          time.Duration
	MaxWaitTime          time.Duration
	CPUUtilization       float64
}

// VCPUAssigner VCPU分配器接口
type VCPUAssigner interface {
	AssignProcess(pid int) error
	UnassignProcess(pid int) error
}

// NewSchedulerImpl 创建调度器实现
func NewSchedulerImpl(vcpuCount int) *SchedulerImpl {
	scheduler := &SchedulerImpl{
		readyQueue:     NewProcessQueue(),
		currentProcess: -1,
		vcpuCount:      vcpuCount,
		vcpus:          make([]VCPUAssigner, vcpuCount),
		stats: &SchedulerStats{
			TotalSchedules:       0,
			TotalContextSwitches: 0,
			AvgWaitTime:          0,
			MaxWaitTime:          0,
			CPUUtilization:       0.0,
		},
	}

	// 默认使用轮转调度策略
	scheduler.policy = NewRoundRobinPolicy(100 * time.Millisecond)

	return scheduler
}

// Name 返回模块名称
func (s *SchedulerImpl) Name() string {
	return "scheduler"
}

// Init 初始化模块
func (s *SchedulerImpl) Init() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return nil
}

// Start 启动模块
func (s *SchedulerImpl) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return nil
}

// Stop 停止模块
func (s *SchedulerImpl) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return nil
}

// GetStatus 获取模块状态
func (s *SchedulerImpl) GetStatus() kal.ModuleStatus {
	return kal.ModuleStatus{
		Name:      s.Name(),
		IsRunning: true,
		LastError: nil,
	}
}

// SetDependency 设置依赖
func (s *SchedulerImpl) SetDependency(name string, module kal.Module) {
	// 空实现
}

// Schedule 进行调度
func (s *SchedulerImpl) Schedule() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.readyQueue.Size() == 0 {
		return -1, fmt.Errorf("no processes ready to schedule")
	}

	pid, err := s.policy.SelectNext(s.readyQueue)
	if err != nil {
		return -1, fmt.Errorf("failed to select next process: %v", err)
	}

	// 更新统计信息
	s.stats.TotalSchedules++
	if s.currentProcess != pid && s.currentProcess != -1 {
		s.stats.TotalContextSwitches++
	}

	s.currentProcess = pid
	return pid, nil
}

// AddProcess 添加进程到调度队列
func (s *SchedulerImpl) AddProcess(pid int, priority int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	proc := &QueueProcess{
		PID:        pid,
		Priority:   priority,
		ArriveTime: time.Now(),
		WaitTime:   0,
	}

	s.readyQueue.Push(proc)
	return nil
}

// RemoveProcess 从调度队列移除进程
func (s *SchedulerImpl) RemoveProcess(pid int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.readyQueue.Remove(pid) {
		return fmt.Errorf("process %d not found in ready queue", pid)
	}

	// 如果移除的是当前运行的进程，重置当前进程
	if s.currentProcess == pid {
		s.currentProcess = -1
	}

	return nil
}

// UpdateProcessPriority 更新进程优先级
func (s *SchedulerImpl) UpdateProcessPriority(pid int, newPriority int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 对于优先级策略，更新进程优先级
	if priorityPolicy, ok := s.policy.(*PriorityPolicy); ok {
		priorityPolicy.SetProcessPriority(pid, newPriority)
	}

	return nil
}

// GetCurrentProcess 获取当前运行的进程
func (s *SchedulerImpl) GetCurrentProcess() (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.currentProcess == -1 {
		return -1, false
	}

	return s.currentProcess, true
}

// GetReadyProcessCount 获取就绪进程数量
func (s *SchedulerImpl) GetReadyProcessCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.readyQueue.Size()
}

// GetSchedulerStats 获取调度器统计
func (s *SchedulerImpl) GetSchedulerStats() *SchedulerStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.stats
}

// SetPolicy 设置调度策略
func (s *SchedulerImpl) SetPolicy(policy SchedulingPolicy) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if policy == nil {
		return fmt.Errorf("policy cannot be nil")
	}

	s.policy = policy
	return nil
}

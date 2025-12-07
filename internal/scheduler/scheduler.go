// 调度器主接口
package scheduler

import (
	"fake-kernel/internal/kal"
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

// TODO: 实现Scheduler接口

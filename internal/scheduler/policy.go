// 调度策略
package scheduler

import "time"

// SchedulingPolicy 调度策略接口
type SchedulingPolicy interface {
	// SelectNext 选择下一个运行的进程
	SelectNext(queue *ProcessQueue) (int, error)

	// UpdateProcess 更新进程状态
	UpdateProcess(pid int, state ProcessState, timeUsed time.Duration) error

	// GetPolicyName 获取策略名称
	GetPolicyName() string

	// GetPolicyStats 获取策略统计
	GetPolicyStats() interface{}
}

// RoundRobinPolicy 轮转调度策略
type RoundRobinPolicy struct {
	timeSlice    time.Duration
	currentTime  time.Duration
	processStats map[int]*ProcessStat
}

// ProcessStat 进程统计
type ProcessStat struct {
	PID         int
	TotalTime   time.Duration
	WaitTime    time.Duration
	RunCount    int
	LastRunTime time.Time
}

// FIFOPolicy 先进先出策略
type FIFOPolicy struct {
	// TODO: 实现FIFO策略
}

// PriorityPolicy 优先级策略
type PriorityPolicy struct {
	// TODO: 实现优先级策略
}

// TODO: 实现调度策略方法

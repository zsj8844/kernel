// 调度策略
package scheduler

import (
	"container/list"
	"fmt"
	"time"
)

// SchedulingPolicy 调度策略接口
type SchedulingPolicy interface {
	// SelectNext 选择下一个运行的进程
	SelectNext(queue *ProcessQueue) (int, error)

	// UpdateProcess 更新进程状态
	UpdateProcess(pid int, state int, timeUsed time.Duration) error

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

// NewRoundRobinPolicy 创建轮转调度策略
func NewRoundRobinPolicy(timeSlice time.Duration) *RoundRobinPolicy {
	return &RoundRobinPolicy{
		timeSlice:    timeSlice,
		processStats: make(map[int]*ProcessStat),
	}
}

// SelectNext 选择下一个运行的进程
func (rr *RoundRobinPolicy) SelectNext(queue *ProcessQueue) (int, error) {
	if queue.Size() == 0 {
		return -1, fmt.Errorf("no processes in queue")
	}

	// 简单的轮转策略：选择队列中的第一个进程
	queue.mu.Lock()
	defer queue.mu.Unlock()

	if len(queue.processes) == 0 {
		return -1, fmt.Errorf("no processes in queue")
	}

	proc := queue.processes[0]
	return proc.PID, nil
}

// UpdateProcess 更新进程状态
func (rr *RoundRobinPolicy) UpdateProcess(pid int, state int, timeUsed time.Duration) error {
	stat, exists := rr.processStats[pid]
	if !exists {
		stat = &ProcessStat{
			PID:         pid,
			LastRunTime: time.Now(),
		}
		rr.processStats[pid] = stat
	}

	stat.TotalTime += timeUsed
	stat.RunCount++
	stat.LastRunTime = time.Now()

	return nil
}

// GetPolicyName 获取策略名称
func (rr *RoundRobinPolicy) GetPolicyName() string {
	return "Round Robin"
}

// GetPolicyStats 获取策略统计
func (rr *RoundRobinPolicy) GetPolicyStats() interface{} {
	return rr.processStats
}

// FIFOPolicy 先进先出策略
type FIFOPolicy struct {
	processOrder *list.List
}

// NewFIFOPolicy 创建先进先出策略
func NewFIFOPolicy() *FIFOPolicy {
	return &FIFOPolicy{
		processOrder: list.New(),
	}
}

// SelectNext 选择下一个运行的进程
func (fifo *FIFOPolicy) SelectNext(queue *ProcessQueue) (int, error) {
	if queue.Size() == 0 {
		return -1, fmt.Errorf("no processes in queue")
	}

	// FIFO策略：选择最早进入队列的进程
	queue.mu.Lock()
	defer queue.mu.Unlock()

	if len(queue.processes) == 0 {
		return -1, fmt.Errorf("no processes in queue")
	}

	proc := queue.processes[0]
	return proc.PID, nil
}

// UpdateProcess 更新进程状态
func (fifo *FIFOPolicy) UpdateProcess(pid int, state int, timeUsed time.Duration) error {
	// FIFO策略不需要特别的进程状态更新
	return nil
}

// GetPolicyName 获取策略名称
func (fifo *FIFOPolicy) GetPolicyName() string {
	return "First In First Out"
}

// GetPolicyStats 获取策略统计
func (fifo *FIFOPolicy) GetPolicyStats() interface{} {
	return nil
}

// PriorityPolicy 优先级策略
type PriorityPolicy struct {
	processPriorities map[int]int
}

// NewPriorityPolicy 创建优先级策略
func NewPriorityPolicy() *PriorityPolicy {
	return &PriorityPolicy{
		processPriorities: make(map[int]int),
	}
}

// SelectNext 选择下一个运行的进程
func (pp *PriorityPolicy) SelectNext(queue *ProcessQueue) (int, error) {
	if queue.Size() == 0 {
		return -1, fmt.Errorf("no processes in queue")
	}

	// 优先级策略：选择优先级最高的进程（数值越小优先级越高）
	queue.mu.Lock()
	defer queue.mu.Unlock()

	if len(queue.processes) == 0 {
		return -1, fmt.Errorf("no processes in queue")
	}

	highestPriorityPid := queue.processes[0].PID
	highestPriority := pp.getPriority(queue.processes[0].PID)

	for _, proc := range queue.processes {
		priority := pp.getPriority(proc.PID)
		if priority < highestPriority {
			highestPriority = priority
			highestPriorityPid = proc.PID
		}
	}

	return highestPriorityPid, nil
}

// getPriority 获取进程优先级
func (pp *PriorityPolicy) getPriority(pid int) int {
	if priority, exists := pp.processPriorities[pid]; exists {
		return priority
	}
	return 0 // 默认优先级
}

// UpdateProcess 更新进程状态
func (pp *PriorityPolicy) UpdateProcess(pid int, state int, timeUsed time.Duration) error {
	// 优先级策略不需要特别的进程状态更新
	return nil
}

// GetPolicyName 获取策略名称
func (pp *PriorityPolicy) GetPolicyName() string {
	return "Priority Based"
}

// GetPolicyStats 获取策略统计
func (pp *PriorityPolicy) GetPolicyStats() interface{} {
	return pp.processPriorities
}

// SetProcessPriority 设置进程优先级
func (pp *PriorityPolicy) SetProcessPriority(pid int, priority int) {
	pp.processPriorities[pid] = priority
}

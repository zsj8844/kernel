// 调度队列
package scheduler

import (
	"container/heap"
	"sync"
	"time"
)

// ProcessQueue 进程队列
type ProcessQueue struct {
	processes []*QueueProcess
	mu        sync.RWMutex
}

// QueueProcess 队列进程
type QueueProcess struct {
	PID        int
	Priority   int
	ArriveTime time.Time
	WaitTime   time.Duration
	index      int // 堆索引
}

// NewProcessQueue 创建进程队列
func NewProcessQueue() *ProcessQueue {
	// TODO: 实现构造函数
}

// Push 添加进程
func (pq *ProcessQueue) Push(proc *QueueProcess) {
	// TODO: 实现添加方法
}

// Pop 弹出进程
func (pq *ProcessQueue) Pop() (*QueueProcess, bool) {
	// TODO: 实现弹出方法
}

// Peek 查看队首进程
func (pq *ProcessQueue) Peek() (*QueueProcess, bool) {
	// TODO: 实现查看方法
}

// Remove 移除进程
func (pq *ProcessQueue) Remove(pid int) bool {
	// TODO: 实现移除方法
}

// Size 队列大小
func (pq *ProcessQueue) Size() int {
	// TODO: 实现大小获取
}

// TODO: 实现堆接口方法

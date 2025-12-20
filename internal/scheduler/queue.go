// 调度队列
package scheduler

import (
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
	return &ProcessQueue{
		processes: make([]*QueueProcess, 0),
	}
}

// Push 添加进程
func (pq *ProcessQueue) Push(proc *QueueProcess) error {
	pq.mu.Lock()
	defer pq.mu.Unlock()

	pq.processes = append(pq.processes, proc)
	return nil
}

// Pop 弹出进程
func (pq *ProcessQueue) Pop() (*QueueProcess, bool) {
	pq.mu.Lock()
	defer pq.mu.Unlock()

	if len(pq.processes) == 0 {
		return nil, false
	}

	proc := pq.processes[0]
	pq.processes = pq.processes[1:]
	return proc, true
}

// Peek 查看队首进程
func (pq *ProcessQueue) Peek() (*QueueProcess, bool) {
	pq.mu.RLock()
	defer pq.mu.RUnlock()

	if len(pq.processes) == 0 {
		return nil, false
	}

	return pq.processes[0], true
}

// Remove 移除进程
func (pq *ProcessQueue) Remove(pid int) bool {
	pq.mu.Lock()
	defer pq.mu.Unlock()

	for i, proc := range pq.processes {
		if proc.PID == pid {
			// 从切片中移除元素
			pq.processes = append(pq.processes[:i], pq.processes[i+1:]...)
			return true
		}
	}

	return false
}

// Size 队列大小
func (pq *ProcessQueue) Size() int {
	pq.mu.RLock()
	defer pq.mu.RUnlock()
	return len(pq.processes)
}

// Len 实现heap.Interface接口
func (pq *ProcessQueue) Len() int {
	return len(pq.processes)
}

// Less 实现heap.Interface接口
func (pq *ProcessQueue) Less(i, j int) bool {
	// 按优先级排序，数值越小优先级越高
	// 如果优先级相同，按到达时间排序
	if pq.processes[i].Priority == pq.processes[j].Priority {
		return pq.processes[i].ArriveTime.Before(pq.processes[j].ArriveTime)
	}
	return pq.processes[i].Priority < pq.processes[j].Priority
}

// Swap 实现heap.Interface接口
func (pq *ProcessQueue) Swap(i, j int) {
	pq.processes[i], pq.processes[j] = pq.processes[j], pq.processes[i]
	pq.processes[i].index = i
	pq.processes[j].index = j
}

// PushHeap 实现heap.Interface接口
func (pq *ProcessQueue) PushHeap(x interface{}) {
	n := len(pq.processes)
	proc := x.(*QueueProcess)
	proc.index = n
	pq.processes = append(pq.processes, proc)
}

// PopHeap 实现heap.Interface接口
func (pq *ProcessQueue) PopHeap() interface{} {
	old := pq.processes
	n := len(old)
	proc := old[n-1]
	old[n-1] = nil  // 避免内存泄漏
	proc.index = -1 // 无效索引
	pq.processes = old[0 : n-1]
	return proc
}

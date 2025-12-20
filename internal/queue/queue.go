// 队列接口和基础实现
package queue

import (
	"sync"
	"time"
)

// Queue 队列接口
type Queue interface {
	// Push 推送消息
	Push(msg interface{}) error

	// Pop 弹出消息
	Pop() (interface{}, bool)

	// PopWithTimeout 带超时的弹出
	PopWithTimeout(timeout time.Duration) (interface{}, bool)

	// Size 队列大小
	Size() int

	// Capacity 队列容量
	Capacity() int

	// IsFull 是否已满
	IsFull() bool

	// IsEmpty 是否为空
	IsEmpty() bool

	// Clear 清空队列
	Clear()

	// Close 关闭队列
	Close()
}

// BaseQueue 基础队列
type BaseQueue struct {
	items    []interface{}
	capacity int
	mu       sync.RWMutex
	cond     *sync.Cond
	closed   bool
}

// NewBaseQueue 创建基础队列
func NewBaseQueue(capacity int) *BaseQueue {
	queue := &BaseQueue{
		items:    make([]interface{}, 0, capacity),
		capacity: capacity,
		closed:   false,
	}
	queue.cond = sync.NewCond(&queue.mu)
	return queue
}

// Push 推送消息
func (bq *BaseQueue) Push(msg interface{}) error {
	bq.mu.Lock()
	defer bq.mu.Unlock()

	// 等待队列有空间
	for len(bq.items) >= bq.capacity && !bq.closed {
		bq.cond.Wait()
	}

	if bq.closed {
		return nil // 队列已关闭
	}

	bq.items = append(bq.items, msg)
	bq.cond.Broadcast() // 通知等待的消费者
	return nil
}

// Pop 弹出消息
func (bq *BaseQueue) Pop() (interface{}, bool) {
	bq.mu.Lock()
	defer bq.mu.Unlock()

	// 等待队列有元素
	for len(bq.items) == 0 && !bq.closed {
		bq.cond.Wait()
	}

	if bq.closed && len(bq.items) == 0 {
		return nil, false // 队列已关闭且无元素
	}

	item := bq.items[0]
	bq.items = bq.items[1:]
	bq.cond.Broadcast() // 通知等待的生产者
	return item, true
}

// PopWithTimeout 带超时的弹出
func (bq *BaseQueue) PopWithTimeout(timeout time.Duration) (interface{}, bool) {
	bq.mu.Lock()
	defer bq.mu.Unlock()

	// 如果队列已经有元素，直接返回
	if len(bq.items) > 0 {
		item := bq.items[0]
		bq.items = bq.items[1:]
		bq.cond.Broadcast() // 通知等待的生产者
		return item, true
	}

	// 如果队列已关闭，返回false
	if bq.closed {
		return nil, false
	}

	// 设置超时
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	// 等待条件变量或超时
	done := make(chan struct{})
	go func() {
		defer close(done)
		bq.cond.Wait()
	}()

	select {
	case <-done:
		// 条件满足，检查队列状态
		if bq.closed && len(bq.items) == 0 {
			return nil, false
		}

		if len(bq.items) > 0 {
			item := bq.items[0]
			bq.items = bq.items[1:]
			bq.cond.Broadcast() // 通知等待的生产者
			return item, true
		}

		return nil, false
	case <-timer.C:
		// 超时
		return nil, false
	}
}

// Size 队列大小
func (bq *BaseQueue) Size() int {
	bq.mu.RLock()
	defer bq.mu.RUnlock()
	return len(bq.items)
}

// Capacity 队列容量
func (bq *BaseQueue) Capacity() int {
	return bq.capacity
}

// IsFull 是否已满
func (bq *BaseQueue) IsFull() bool {
	bq.mu.RLock()
	defer bq.mu.RUnlock()
	return len(bq.items) >= bq.capacity
}

// IsEmpty 是否为空
func (bq *BaseQueue) IsEmpty() bool {
	bq.mu.RLock()
	defer bq.mu.RUnlock()
	return len(bq.items) == 0
}

// Clear 清空队列
func (bq *BaseQueue) Clear() {
	bq.mu.Lock()
	defer bq.mu.Unlock()
	bq.items = bq.items[:0]
	bq.cond.Broadcast() // 通知所有等待的goroutine
}

// Close 关闭队列
func (bq *BaseQueue) Close() {
	bq.mu.Lock()
	defer bq.mu.Unlock()
	bq.closed = true
	bq.cond.Broadcast() // 通知所有等待的goroutine
}

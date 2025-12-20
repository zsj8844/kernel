// 决策队列专门实现
package queue

import (
	"fake-kernel/internal/interceptor"
	"time"
)

// Decision 处理决策
type Decision struct {
	RequestID string
	Action    interceptor.ActionType
	Result    uintptr
	ErrorCode int
	Timestamp int64
}

// DecisionQueue 决策队列
type DecisionQueue struct {
	BaseQueue
}

// NewDecisionQueue 创建决策队列
func NewDecisionQueue(capacity int) *DecisionQueue {
	return &DecisionQueue{
		BaseQueue: *NewBaseQueue(capacity),
	}
}

// PushDecision 推送决策
func (dq *DecisionQueue) PushDecision(decision *Decision) error {
	return dq.BaseQueue.Push(decision)
}

// PopDecision 弹出决策
func (dq *DecisionQueue) PopDecision() (*Decision, bool) {
	item, ok := dq.BaseQueue.Pop()
	if !ok {
		return nil, false
	}

	decision, ok := item.(*Decision)
	return decision, ok
}

// PopDecisionWithTimeout 带超时的弹出决策
func (dq *DecisionQueue) PopDecisionWithTimeout(timeout time.Duration) (*Decision, bool) {
	item, ok := dq.BaseQueue.PopWithTimeout(timeout)
	if !ok {
		return nil, false
	}

	decision, ok := item.(*Decision)
	return decision, ok
}

// Size 获取队列大小
func (dq *DecisionQueue) Size() int {
	return dq.BaseQueue.Size()
}

// Capacity 获取队列容量
func (dq *DecisionQueue) Capacity() int {
	return dq.BaseQueue.Capacity()
}

// IsFull 判断队列是否已满
func (dq *DecisionQueue) IsFull() bool {
	return dq.BaseQueue.IsFull()
}

// IsEmpty 判断队列是否为空
func (dq *DecisionQueue) IsEmpty() bool {
	return dq.BaseQueue.IsEmpty()
}

// Clear 清空队列
func (dq *DecisionQueue) Clear() {
	dq.BaseQueue.Clear()
}

// Close 关闭队列
func (dq *DecisionQueue) Close() {
	dq.BaseQueue.Close()
}

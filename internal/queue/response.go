// 响应队列专门实现
package queue

import (
	"fake-kernel/internal/interceptor"
	"time"
)

// ResponseQueue 响应队列
type ResponseQueue struct {
	BaseQueue
}

// NewResponseQueue 创建响应队列
func NewResponseQueue(capacity int) *ResponseQueue {
	return &ResponseQueue{
		BaseQueue: *NewBaseQueue(capacity),
	}
}

// PushResponse 推送响应
func (rq *ResponseQueue) PushResponse(resp *interceptor.InterruptResponse) error {
	return rq.BaseQueue.Push(resp)
}

// PopResponse 弹出响应
func (rq *ResponseQueue) PopResponse() (*interceptor.InterruptResponse, bool) {
	item, ok := rq.BaseQueue.Pop()
	if !ok {
		return nil, false
	}

	resp, ok := item.(*interceptor.InterruptResponse)
	return resp, ok
}

// PopResponseWithTimeout 带超时的弹出响应
func (rq *ResponseQueue) PopResponseWithTimeout(timeout time.Duration) (*interceptor.InterruptResponse, bool) {
	item, ok := rq.BaseQueue.PopWithTimeout(timeout)
	if !ok {
		return nil, false
	}

	resp, ok := item.(*interceptor.InterruptResponse)
	return resp, ok
}

// Size 获取队列大小
func (rq *ResponseQueue) Size() int {
	return rq.BaseQueue.Size()
}

// Capacity 获取队列容量
func (rq *ResponseQueue) Capacity() int {
	return rq.BaseQueue.Capacity()
}

// IsFull 判断队列是否已满
func (rq *ResponseQueue) IsFull() bool {
	return rq.BaseQueue.IsFull()
}

// IsEmpty 判断队列是否为空
func (rq *ResponseQueue) IsEmpty() bool {
	return rq.BaseQueue.IsEmpty()
}

// Clear 清空队列
func (rq *ResponseQueue) Clear() {
	rq.BaseQueue.Clear()
}

// Close 关闭队列
func (rq *ResponseQueue) Close() {
	rq.BaseQueue.Close()
}

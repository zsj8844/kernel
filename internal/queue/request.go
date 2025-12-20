// 请求队列专门实现
package queue

import (
	"fake-kernel/internal/interceptor"
	"time"
)

// RequestQueue 请求队列
type RequestQueue struct {
	BaseQueue
}

// NewRequestQueue 创建请求队列
func NewRequestQueue(capacity int) *RequestQueue {
	return &RequestQueue{
		BaseQueue: *NewBaseQueue(capacity),
	}
}

// PushRequest 推送中断请求
func (rq *RequestQueue) PushRequest(req *interceptor.InterruptRequest) error {
	return rq.BaseQueue.Push(req)
}

// PopRequest 弹出中断请求
func (rq *RequestQueue) PopRequest() (*interceptor.InterruptRequest, bool) {
	item, ok := rq.BaseQueue.Pop()
	if !ok {
		return nil, false
	}

	req, ok := item.(*interceptor.InterruptRequest)
	return req, ok
}

// PopRequestWithTimeout 带超时的弹出中断请求
func (rq *RequestQueue) PopRequestWithTimeout(timeout time.Duration) (*interceptor.InterruptRequest, bool) {
	item, ok := rq.BaseQueue.PopWithTimeout(timeout)
	if !ok {
		return nil, false
	}

	req, ok := item.(*interceptor.InterruptRequest)
	return req, ok
}

// Size 获取队列大小
func (rq *RequestQueue) Size() int {
	return rq.BaseQueue.Size()
}

// Capacity 获取队列容量
func (rq *RequestQueue) Capacity() int {
	return rq.BaseQueue.Capacity()
}

// IsFull 判断队列是否已满
func (rq *RequestQueue) IsFull() bool {
	return rq.BaseQueue.IsFull()
}

// IsEmpty 判断队列是否为空
func (rq *RequestQueue) IsEmpty() bool {
	return rq.BaseQueue.IsEmpty()
}

// Clear 清空队列
func (rq *RequestQueue) Clear() {
	rq.BaseQueue.Clear()
}

// Close 关闭队列
func (rq *RequestQueue) Close() {
	rq.BaseQueue.Close()
}

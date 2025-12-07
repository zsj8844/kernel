// 请求队列专门实现
package queue

import "fake-kernel/internal/interceptor"

// RequestQueue 请求队列
type RequestQueue struct {
	BaseQueue
}

// NewRequestQueue 创建请求队列
func NewRequestQueue(capacity int) *RequestQueue {
	// TODO: 实现构造函数
}

// PushRequest 推送中断请求
func (rq *RequestQueue) PushRequest(req *interceptor.InterruptRequest) error {
	// TODO: 实现请求推送
}

// PopRequest 弹出中断请求
func (rq *RequestQueue) PopRequest() (*interceptor.InterruptRequest, bool) {
	// TODO: 实现请求弹出
}

// TODO: 添加更多请求队列方法

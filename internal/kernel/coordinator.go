// 结果协调器
package kernel

import (
	"fake-kernel/internal/interceptor"
	"fmt"
	"sync"
	"time"
)

// ResultCoordinator 结果协调器
type ResultCoordinator interface {

	// WaitForResult 等待结果
	WaitForResult(requestID string, timeout time.Duration) (*interceptor.InterruptResponse, error)

	// RegisterResult 注册结果
	RegisterResult(requestID string, resp *interceptor.InterruptResponse) error

	// CancelRequest 取消请求
	CancelRequest(requestID string) error

	// GetPendingCount 获取等待中的请求数
	GetPendingCount() int

	// Cleanup 清理过期的请求
	Cleanup(maxAge time.Duration) error
}

// CoordinatorImpl 协调器实现
type CoordinatorImpl struct {
	pendingRequests map[string]*PendingRequest
	results         map[string]*interceptor.InterruptResponse
	mu              sync.RWMutex
	cleanupTicker   *time.Ticker
}

// PendingRequest 等待中的请求
type PendingRequest struct {
	RequestID  string
	CreateTime time.Time
	WaitChan   chan *interceptor.InterruptResponse
	Timeout    time.Duration
}

// NewCoordinatorImpl 创建协调器实现
func NewCoordinatorImpl() *CoordinatorImpl {
	return &CoordinatorImpl{
		pendingRequests: make(map[string]*PendingRequest),
		results:         make(map[string]*interceptor.InterruptResponse),
	}
}

// WaitForResult 等待结果
func (c *CoordinatorImpl) WaitForResult(requestID string, timeout time.Duration) (*interceptor.InterruptResponse, error) {
	c.mu.Lock()
	// 检查结果是否已经存在
	if result, exists := c.results[requestID]; exists {
		delete(c.results, requestID)
		c.mu.Unlock()
		return result, nil
	}

	// 创建等待通道
	waitChan := make(chan *interceptor.InterruptResponse, 1)
	pendingReq := &PendingRequest{
		RequestID:  requestID,
		CreateTime: time.Now(),
		WaitChan:   waitChan,
		Timeout:    timeout,
	}
	c.pendingRequests[requestID] = pendingReq
	c.mu.Unlock()

	// 等待结果或超时
	select {
	case result := <-waitChan:
		return result, nil
	case <-time.After(timeout):
		c.mu.Lock()
		delete(c.pendingRequests, requestID)
		c.mu.Unlock()
		return nil, fmt.Errorf("timeout waiting for result")
	}
}

// RegisterResult 注册结果
func (c *CoordinatorImpl) RegisterResult(requestID string, resp *interceptor.InterruptResponse) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 如果有等待的请求，则发送结果
	if pendingReq, exists := c.pendingRequests[requestID]; exists {
		select {
		case pendingReq.WaitChan <- resp:
		default:
			// 通道已满，忽略
		}
		delete(c.pendingRequests, requestID)
	} else {
		// 否则存储结果供后续获取
		c.results[requestID] = resp
	}

	return nil
}

// CancelRequest 取消请求
func (c *CoordinatorImpl) CancelRequest(requestID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if pendingReq, exists := c.pendingRequests[requestID]; exists {
		close(pendingReq.WaitChan)
		delete(c.pendingRequests, requestID)
		return nil
	}

	return fmt.Errorf("request not found")
}

// GetPendingCount 获取等待中的请求数
func (c *CoordinatorImpl) GetPendingCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.pendingRequests)
}

// Cleanup 清理过期的请求
func (c *CoordinatorImpl) Cleanup(maxAge time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for requestID, pendingReq := range c.pendingRequests {
		if now.Sub(pendingReq.CreateTime) > maxAge {
			close(pendingReq.WaitChan)
			delete(c.pendingRequests, requestID)
		}
	}

	for requestID, result := range c.results {
		// 假设结果也有创建时间字段，这里简化处理
		// 在实际应用中可能需要添加时间戳到结果中
		_ = result
		// 删除过期的结果，但因为我们没有结果的时间戳，暂时跳过这一步
		_ = requestID
	}

	return nil
}

// 结果协调器
package kernel

import (
	"fake-kernel/internal/interceptor"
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

// TODO: 实现ResultCoordinator接口

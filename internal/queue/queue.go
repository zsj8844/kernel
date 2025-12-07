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
}

// BaseQueue 基础队列
type BaseQueue struct {
	items    []interface{}
	capacity int
	mu       sync.RWMutex
	cond     *sync.Cond
	closed   bool
}

//items	存储队列元素（比如存InterruptRequest）
//capacity	队列最大容量（限制中断请求队列的大小）
//mu	读写锁（保证多线程操作队列安全，比如生产者推、消费者取）
//cond	条件变量（实现阻塞弹出，比如消费者没数据时等待，生产者推数据后唤醒）
//closed	队列是否关闭（假内核退出时关闭队列，避免 goroutine 卡死）

// NewBaseQueue 创建基础队列
func NewBaseQueue(capacity int) *BaseQueue {
	// TODO: 实现构造函数
}

// TODO: 实现Queue接口方法

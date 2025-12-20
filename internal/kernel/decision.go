// 决策逻辑
package kernel

import (
	"fake-kernel/internal/interceptor"
	"sync"
)

// DecisionMaker 决策器
type DecisionMaker interface {
	// MakeDecision 做出决策
	MakeDecision(req *interceptor.InterruptRequest) (*Decision, error)

	// CanHandleLocally 判断是否可以本地处理
	CanHandleLocally(req *interceptor.InterruptRequest) bool

	// RegisterHandler 注册处理函数
	RegisterHandler(interruptNum int, handler DecisionHandler) error
}

type ActionType struct {
}

// Decision 决策结果
type Decision struct {
	RequestID   string
	Action      ActionType
	LocalResult uintptr
	ErrorCode   int
	Reason      string
}

// DecisionHandler 决策处理函数
type DecisionHandler func(*interceptor.InterruptRequest) (*Decision, error)

// SimpleDecisionMaker 简单决策器
type SimpleDecisionMaker struct {
	handlers     map[int]DecisionHandler
	syscallTable map[int]bool // 假内核能处理的系统调用
	mu           sync.RWMutex
}

// NewSimpleDecisionMaker 创建简单决策器
func NewSimpleDecisionMaker() *SimpleDecisionMaker {
	return &SimpleDecisionMaker{
		handlers:     make(map[int]DecisionHandler),
		syscallTable: make(map[int]bool),
	}
}

// TODO: 实现DecisionMaker接口

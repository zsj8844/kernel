// 中断截取器接口和主实现
package interceptor

import (
	"fake-kernel/internal/kal"
)

// Interceptor 中断截取器接口
type Interceptor interface {
	kal.Module

	// InterceptProcess 开始截取进程
	InterceptProcess(pid int) error

	// StopIntercept 停止截取
	StopIntercept(pid int) error

	// GetInterceptedCount 获取截取计数
	GetInterceptedCount() int

	// SetCallback 设置回调函数
	SetCallback(cb InterceptCallback)
}

// InterceptCallback 截取回调函数
type InterceptCallback func(req *InterruptRequest) error

// InterruptRequest 中断请求
type InterruptRequest struct {
	RequestID    string     `json:"request_id"`    //中断请求唯一id
	PID          int        `json:"pid"`           //触发中断的进程id
	InterruptNum int        `json:"interrupt_num"` //0-3)假内核
	SyscallNum   int        `json:"syscall_num"`   //中断关联系统调用号
	Args         [6]uintptr `json:"args"`          //系统调用参数
	Registers    *RegState  `json:"registers"`     //触发中断寄存器快照
	Timestamp    int64      `json:"timestamp"`     //中断触发时间戳
	// 用于同步
	WaitChan chan *InterruptResponse
	//同步通道：假内核处理完这个中断后，会把结果（比如允许 / 拒绝、返回值）通过这个通道回传给调用方，保证 "请求 - 响应" 的同步性。
}

// InterruptResponse 中断响应
type InterruptResponse struct {
	RequestID string
	Action    ActionType // HANDLE_LOCALLY, FORWARD_TO_KERNEL
	Result    uintptr    // 如果是本地处理的结果
	ErrorCode int        // 错误码
}

//InterruptResponse 是你假内核处理完 InterruptRequest（中断请求）后，返回的标准化响应结果包

// ActionType 处理动作类型
type ActionType int

const (
	ActionUnknown         ActionType = iota
	ActionHandleLocally              // 假内核本地处理
	ActionForwardToKernel            // 转发给Linux内核
)

//配合 InterruptResponse 的 Action 字段使用，明确告诉假内核后续该走「本地处理」还是「转发内核」流程，是架构中 "CanHandle 判断后执行具体动作" 的核心枚举标识。

// TODO: 实现Interceptor接口

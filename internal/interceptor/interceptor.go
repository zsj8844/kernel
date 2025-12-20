// 中断截取器接口和主实现
package interceptor

import (
	"fake-kernel/internal/kal"
	"sync"
)

// Interceptor 中断截取器接口
type Interceptor interface {
	kal.Module

	// InterceptProcess 开始截取进程
	InterceptProcess(pid int) error
	//启动对目标进程（通过 PID 指定）的中断截取，是拦截的入口方法（例如通过 ptrace 附加到进程，开始监控其系统调用或中断）

	// StopIntercept 停止截取
	StopIntercept(pid int) error
	//停止对指定进程的截取（例如从进程分离，不再监控其中断）。

	// GetInterceptedCount 获取截取计数
	GetInterceptedCount() int
	//统计已截取的中断总数，用于监控或调试（例如记录拦截频率、判断系统负载等）。

	// SetCallback 设置回调函数
	SetCallback(cb InterceptCallback)
	//设置中断处理的回调函数，是 "假内核" 介入处理的关键 —— 当拦截到中断时，通过该回调将中断信息传递给处理逻辑（如权限判断、本地处理等）。
}

// InterceptCallback 截取回调函数
type InterceptCallback func(req *InterruptRequest) error

// InterruptRequest 中断请求
// 当拦截器捕获到进程中断时，会将中断详情封装为 InterruptRequest，并通过该回调传递给假内核的处理函数（例如判断是否需要拦截此系统调用、是否本地模拟响应等）。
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
	Action    ActionType // HANDLE_LOCALLY, FORWARD_TO_KERNEL//若假内核能处理该系统调用，则返回 ActionHandleLocally；否则返回 ActionForwardToKernel
	Result    uintptr    // 如果是本地处理的结果
	ErrorCode int        // 错误码
}

//是假内核处理完 InterruptRequest 后的 "输出结果"，用于告知拦截器后续操作，核心字段：
//    RequestID：与请求的 ID 对应，确保在多请求场景下不混淆。
//    Action：处理动作类型（ActionType），决定中断的后续流向：
//        ActionHandleLocally：假内核本地处理（如模拟系统调用结果，不转发给真实内核）。
//        ActionForwardToKernel：转发给真实内核（由 Linux 内核处理原始系统调用）。
//    Result：若本地处理，记录处理结果（如系统调用的返回值，需写入进程寄存器）。
//    ErrorCode：错误码（如处理失败时的具体错误原因）。

//InterruptResponse 是你假内核处理完 InterruptRequest（中断请求）后，返回的标准化响应结果包

// ActionType 处理动作类型
type ActionType int

const (
	ActionUnknown         ActionType = iota
	ActionHandleLocally              // 假内核本地处理
	ActionForwardToKernel            // 转发给Linux内核
)

// // RegState 寄存器状态
type RegState struct {
	// 定义寄存器结构
	EAX, EBX, ECX, EDX     uintptr
	EDI, ESI, EBP, ESP     uintptr
	EIP, EFLAGS            uintptr
	CS, DS, ES, FS, GS, SS uintptr
}

//配合 InterruptResponse 的 Action 字段使用，明确告诉假内核后续该走「本地处理」还是「转发内核」流程，是架构中 "CanHandle 判断后执行具体动作" 的核心枚举标识。

// BaseInterceptor 基础拦截器实现
type BaseInterceptor struct {
	name             string
	status           kal.ModuleStatus
	interceptedCount int
	callback         InterceptCallback
	tracedPIDs       map[int]bool
	mu               sync.RWMutex
}

// NewBaseInterceptor 创建基础拦截器
func NewBaseInterceptor(name string) *BaseInterceptor {
	return &BaseInterceptor{
		name:       name,
		tracedPIDs: make(map[int]bool),
		status: kal.ModuleStatus{
			Name:      name,
			IsRunning: false,
		},
	}
}

// Name 返回模块名称
func (bi *BaseInterceptor) Name() string {
	return bi.name
}

// Init 初始化模块
func (bi *BaseInterceptor) Init() error {
	bi.mu.Lock()
	defer bi.mu.Unlock()
	bi.status.IsRunning = false
	return nil
}

// Start 启动模块
func (bi *BaseInterceptor) Start() error {
	bi.mu.Lock()
	defer bi.mu.Unlock()
	bi.status.IsRunning = true
	return nil
}

// Stop 停止模块
func (bi *BaseInterceptor) Stop() error {
	bi.mu.Lock()
	defer bi.mu.Unlock()
	bi.status.IsRunning = false
	return nil
}

// GetStatus 获取模块状态
func (bi *BaseInterceptor) GetStatus() kal.ModuleStatus {
	bi.mu.RLock()
	defer bi.mu.RUnlock()
	return bi.status
}

// SetDependency 设置依赖
func (bi *BaseInterceptor) SetDependency(name string, module kal.Module) {
	// 空实现
}

// InterceptProcess 开始截取进程
func (bi *BaseInterceptor) InterceptProcess(pid int) error {
	bi.mu.Lock()
	defer bi.mu.Unlock()
	bi.tracedPIDs[pid] = true
	return nil
}

// StopIntercept 停止截取
func (bi *BaseInterceptor) StopIntercept(pid int) error {
	bi.mu.Lock()
	defer bi.mu.Unlock()
	delete(bi.tracedPIDs, pid)
	return nil
}

// GetInterceptedCount 获取截取计数
func (bi *BaseInterceptor) GetInterceptedCount() int {
	bi.mu.RLock()
	defer bi.mu.RUnlock()
	return bi.interceptedCount
}

// SetCallback 设置回调函数
func (bi *BaseInterceptor) SetCallback(cb InterceptCallback) {
	bi.mu.Lock()
	defer bi.mu.Unlock()
	bi.callback = cb
}

// incrementInterceptedCount 增加拦截计数
func (bi *BaseInterceptor) incrementInterceptedCount() {
	bi.mu.Lock()
	defer bi.mu.Unlock()
	bi.interceptedCount++
}

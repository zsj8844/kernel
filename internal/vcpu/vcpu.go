// VCPU主接口
package vcpu

import (
	"fake-kernel/internal/kal"
	"fake-kernel/internal/process"
	"sync"
	"time"
)

// VCPU 虚拟CPU接口
type VCPU interface {
	kal.Module

	// StartExecution 开始执行
	StartExecution() error

	// StopExecution 停止执行
	StopExecution() error

	// AssignProcess 分配进程给VCPU
	AssignProcess(pid int) error

	// GetCurrentProcess 获取当前运行的进程
	GetCurrentProcess() (int, bool)

	// GetExecutionCount 获取执行计数
	GetExecutionCount() uint64

	// GetUtilization 获取利用率
	GetUtilization() float64

	// SaveContext 保存上下文
	SaveContext(pid int, context interface{}) error

	// RestoreContext 恢复上下文
	RestoreContext(pid int) (interface{}, error)
}

// VCPUImpl VCPU实现（线程池版本）
type VCPUImpl struct {
	id             int
	currentProcess int
	processContext map[int]interface{}
	executionCount uint64
	startTime      time.Time
	totalRunTime   time.Duration
	idleTime       time.Duration
	running        bool
	stopChan       chan struct{}
	mu             sync.RWMutex

	// 线程池核心字段（代替原指令执行引擎）
	readyQueue chan int               // 该VCPU的就绪进程队列
	timeSlice  time.Duration          // 时间片（模拟CPU时间片）
	processMgr process.ProcessManager // 依赖进程管理器（用于更新状态）

	// 原执行引擎字段保留（空实现，保证接口兼容）
	instructionSet *InstructionSet
	decoder        *InstructionDecoder
	executor       *InstructionExecutor
}

// NewVCPUImpl 创建VCPU实例（线程池版）
func NewVCPUImpl(id int, processMgr process.ProcessManager) *VCPUImpl {
	return &VCPUImpl{
		id:             id,
		processContext: make(map[int]interface{}),
		startTime:      time.Now(),
		stopChan:       make(chan struct{}),
		readyQueue:     make(chan int, 100),   // 就绪队列容量100
		timeSlice:      10 * time.Millisecond, // 时间片10ms
		processMgr:     processMgr,
		// 原执行引擎字段初始化（空值）
		instructionSet: nil,
		decoder:        nil,
		executor:       nil,
	}
}

// --------------- 实现kal.Module接口 ---------------
// Name 返回模块名称
func (v *VCPUImpl) Name() string {
	return "vcpu-" + string(rune(v.id))
}

// Init 初始化模块
func (v *VCPUImpl) Init() error {
	v.mu.Lock()
	v.running = false
	v.executionCount = 0
	v.mu.Unlock()
	return nil
}

// Start 启动模块（启动VCPU线程）
func (v *VCPUImpl) Start() error {
	v.mu.Lock()
	if v.running {
		v.mu.Unlock()
		return nil
	}
	v.running = true
	v.mu.Unlock()

	// 启动VCPU核心线程（模拟CPU执行循环）
	go v.executionLoop()
	return nil
}

// Stop 停止模块
func (v *VCPUImpl) Stop() error {
	v.mu.Lock()
	if !v.running {
		v.mu.Unlock()
		return nil
	}
	v.running = false
	close(v.stopChan)
	v.mu.Unlock()
	return nil
}

// GetStatus 获取模块状态
func (v *VCPUImpl) GetStatus() kal.ModuleStatus {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return kal.ModuleStatus{
		Name:      v.Name(),
		IsRunning: v.running,
		LastError: nil,
	}
}

// SetDependency 设置依赖（空实现）
func (v *VCPUImpl) SetDependency(name string, module kal.Module) {
	// 依赖通过NewVCPUImpl注入，此处空实现
}

// --------------- 实现VCPU接口 ---------------
// StartExecution 开始执行（复用Start）
func (v *VCPUImpl) StartExecution() error {
	return v.Start()
}

// StopExecution 停止执行（复用Stop）
func (v *VCPUImpl) StopExecution() error {
	return v.Stop()
}

// AssignProcess 分配进程给VCPU（加入就绪队列）
func (v *VCPUImpl) AssignProcess(pid int) error {
	v.mu.RLock()
	defer v.mu.RUnlock()

	if !v.running {
		return nil
	}
	// 将进程加入该VCPU的就绪队列
	v.readyQueue <- pid
	return nil
}

// GetCurrentProcess 获取当前运行的进程
func (v *VCPUImpl) GetCurrentProcess() (int, bool) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.currentProcess, v.currentProcess != 0
}

// GetExecutionCount 获取执行计数
func (v *VCPUImpl) GetExecutionCount() uint64 {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.executionCount
}

// GetUtilization 获取利用率（模拟计算）
func (v *VCPUImpl) GetUtilization() float64 {
	v.mu.RLock()
	defer v.mu.RUnlock()
	totalTime := time.Since(v.startTime)
	if totalTime == 0 {
		return 0
	}
	return float64(v.totalRunTime) / float64(totalTime)
}

// SaveContext 保存上下文（空实现，保留接口）
func (v *VCPUImpl) SaveContext(pid int, context interface{}) error {
	v.mu.Lock()
	v.processContext[pid] = context
	v.mu.Unlock()
	return nil
}

// RestoreContext 恢复上下文（空实现，保留接口）
func (v *VCPUImpl) RestoreContext(pid int) (interface{}, error) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	ctx, ok := v.processContext[pid]
	if !ok {
		return nil, nil
	}
	return ctx, nil
}

// --------------- VCPU线程核心循环 ---------------
// executionLoop VCPU线程的核心循环（模拟进程运行）
func (v *VCPUImpl) executionLoop() {
	for {
		select {
		case <-v.stopChan:
			// 收到停止信号，退出循环
			return
		case pid := <-v.readyQueue:
			// 1. 标记当前运行的进程
			v.mu.Lock()
			v.currentProcess = pid
			v.mu.Unlock()

			// 2. 更新进程状态为“运行中”
			if v.processMgr != nil {
				v.processMgr.UpdateProcessState(pid, process.ProcessRunning)
			}

			// 3. 模拟“运行进程”：等待时间片（无需执行指令）
			start := time.Now()
			time.Sleep(v.timeSlice)
			runDuration := time.Since(start)

			// 4. 时间片结束，更新进程状态为“就绪”
			if v.processMgr != nil {
				v.processMgr.UpdateProcessState(pid, process.ProcessReady)
			}

			// 5. 更新统计信息
			v.mu.Lock()
			v.executionCount++
			v.totalRunTime += runDuration
			v.currentProcess = 0 // 清空当前进程
			v.mu.Unlock()
		default:
			// 无就绪进程，模拟空闲
			v.mu.Lock()
			v.idleTime += 10 * time.Millisecond
			v.mu.Unlock()
			time.Sleep(10 * time.Millisecond)
		}
	}
}

// TODO: 原指令执行相关TODO保留（空实现）

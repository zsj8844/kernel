// 假内核核心
package kernel

import (
	"fake-kernel/internal/kal"
	"fake-kernel/internal/process"
	"fake-kernel/internal/queue"
	"fake-kernel/internal/utils"
	"fake-kernel/internal/vcpu"
	"fmt"
	"sync"
	"time"
)

// FakeKernel 假内核接口
type FakeKernel interface {
	kal.Module

	// Initialize 初始化假内核
	Initialize() error

	// Run 运行假内核
	Run() error

	// Shutdown 关闭假内核
	Shutdown() error

	// GetStatus 获取状态
	GetStatus() KernelStatus

	// HandleRequest 处理请求
	HandleRequest(req interface{}) (interface{}, error)

	// RegisterModule 注册模块
	RegisterModule(name string, module interface{}) error
}

// KernelStatus 内核状态
type KernelStatus struct {
	IsRunning    bool
	StartTime    time.Time
	Uptime       time.Duration
	ProcessCount int
	MemoryUsed   uint64
	MemoryTotal  uint64
	CPUUsage     float64
	LastError    error
}

// FakeKernelImpl 假内核实现
type FakeKernelImpl struct {
	status        KernelStatus
	modules       map[string]interface{}
	moduleManager kal.Manager
	requestQueue  queue.Queue
	responseQueue queue.Queue
	decisionQueue queue.Queue
	stopChan      chan struct{}
	mu            sync.RWMutex
	logger        *utils.Logger // 新增：日志器
}

// Initialize 初始化假内核（创建VCPU线程池）
func (k *FakeKernelImpl) Initialize() error {
	// 1. 获取依赖模块（进程管理器）
	procMgr := k.moduleManager.GetModule("process-manager").(process.ProcessManager)
	if procMgr == nil {
		return fmt.Errorf("获取进程管理器失败")
	}

	// 2. 创建4个VCPU实例（模拟4核CPU，每个VCPU对应1个线程）
	vcpuCount := 4
	for i := 0; i < vcpuCount; i++ {
		// 创建VCPU实例（线程池版）
		vcpuInst := vcpu.NewVCPUImpl(i, procMgr)
		// 注册到模块管理器
		k.moduleManager.Register(vcpuInst, kal.ModuleConfig{
			Name:         vcpuInst.Name(),
			Enabled:      true,
			Dependencies: []string{"process-manager"},
		})
		// 启动VCPU线程
		vcpuInst.Start()
	}

	k.logger.Info("假内核初始化%d个VCPU线程（模拟多核）", vcpuCount)
	return nil
}

// TODO: 实现FakeKernel其他接口方法

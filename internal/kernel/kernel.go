// 假内核核心
package kernel

import (
	"fake-kernel/internal/config"
	"fake-kernel/internal/interceptor"
	"fake-kernel/internal/kal"
	"fake-kernel/internal/queue"
	"fake-kernel/internal/utils"
	"fmt"
	"os"
	"sync"
	"time"
)

// FakeKernel 假内核接口
type FakeKernel interface {
	// Name 返回模块名称
	Name() string

	// Init 初始化模块
	Init() error

	// Start 启动模块
	Start() error

	// Stop 停止模块
	Stop() error

	// GetStatus 获取模块状态
	GetStatuskal() kal.ModuleStatus

	// SetDependency 设置依赖
	SetDependency(name string, module kal.Module)

	// Initialize 初始化假内核
	Initialize() error

	// Run 运行假内核
	Run() error

	// Shutdown 关闭假内核
	Shutdown() error

	// GetKernelStatus 获取状态
	GetKernelStatus() KernelStatus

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
	moduleManager *kal.Manager
	requestQueue  queue.Queue
	responseQueue queue.Queue
	decisionQueue queue.Queue
	stopChan      chan struct{}
	mu            sync.RWMutex
	logger        *utils.Logger           // 新增：日志器
	interceptor   interceptor.Interceptor // 新增：拦截器
	configManager *config.Manager         // 新增：配置管理器
}

// Initialize 初始化假内核（创建VCPU线程池）
func (k *FakeKernelImpl) Initialize() error {
	// 初始化日志器
	logger, err := utils.NewLogger(utils.LevelInfo, "")
	if err != nil {
		return fmt.Errorf("failed to create logger: %v", err)
	}
	k.logger = logger

	// 初始化配置管理器
	k.configManager = config.NewManager()

	// 加载配置文件
	configPath := "config/config.yaml"
	if _, err := os.Stat(configPath); err == nil {
		if err := k.configManager.LoadFromFile(configPath); err != nil {
			k.logger.Warn("加载配置文件失败: %v", err)
		} else {
			k.logger.Info("配置文件加载成功")
		}
	} else {
		k.logger.Info("未找到配置文件，使用默认配置")
	}

	// 初始化队列
	k.requestQueue = queue.NewBaseQueue(100)
	k.responseQueue = queue.NewBaseQueue(100)
	k.decisionQueue = queue.NewBaseQueue(100)

	// 初始化模块管理器
	k.moduleManager = kal.NewManager()

	// 初始化拦截器
	k.interceptor = interceptor.NewEbpfInterceptor()

	// 初始化拦截器模块
	if err := k.interceptor.Init(); err != nil {
		k.logger.Error("Failed to initialize interceptor: %v", err)
		return fmt.Errorf("failed to initialize interceptor: %v", err)
	}

	k.logger.Info("假内核初始化完成")
	return nil
}

// Run 运行假内核
func (k *FakeKernelImpl) Run() error {
	k.mu.Lock()
	k.status.IsRunning = true
	k.status.StartTime = time.Now()
	k.mu.Unlock()

	// 启动拦截器
	if err := k.interceptor.Start(); err != nil {
		k.logger.Error("Failed to start interceptor: %v", err)
		return fmt.Errorf("failed to start interceptor: %v", err)
	}

	// 自动监控fake-kernel进程本身
	pid := os.Getpid()
	if err := k.interceptor.InterceptProcess(pid); err != nil {
		k.logger.Warn("Failed to intercept own process: %v", err)
	}

	k.logger.Info("假内核开始运行")

	// 添加周期性状态日志
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if k.status.IsRunning {
					k.logger.Info("假内核运行中，已运行时间: %v，拦截计数: %d",
						time.Since(k.status.StartTime),
						k.interceptor.GetInterceptedCount())
				}
			case <-k.stopChan:
				return
			}
		}
	}()

	return nil
}

// Shutdown 关闭假内核
func (k *FakeKernelImpl) Shutdown() error {
	k.mu.Lock()
	k.status.IsRunning = false
	k.mu.Unlock()

	// 停止拦截器
	if k.interceptor != nil {
		if err := k.interceptor.Stop(); err != nil {
			k.logger.Error("Failed to stop interceptor: %v", err)
		}
	}

	// 关闭停止通道
	if k.stopChan != nil {
		close(k.stopChan)
	}

	// 关闭日志器
	if k.logger != nil {
		k.logger.Close()
	}

	k.logger.Info("假内核已关闭")
	return nil
}

// GetKernelStatus 获取状态
func (k *FakeKernelImpl) GetKernelStatus() KernelStatus {
	k.mu.RLock()
	defer k.mu.RUnlock()

	// 更新运行时间
	if k.status.IsRunning {
		k.status.Uptime = time.Since(k.status.StartTime)
	}

	return k.status
}

// HandleRequest 处理请求
func (k *FakeKernelImpl) HandleRequest(req interface{}) (interface{}, error) {
	k.logger.Debug("处理请求: %v", req)
	// 添加处理日志
	k.logger.Info("收到请求处理: %T", req)
	return nil, nil
}

// RegisterModule 注册模块
func (k *FakeKernelImpl) RegisterModule(name string, module interface{}) error {
	k.mu.Lock()
	defer k.mu.Unlock()

	if k.modules == nil {
		k.modules = make(map[string]interface{})
	}

	k.modules[name] = module
	k.logger.Debug("注册模块: %s", name)
	k.logger.Info("模块已注册: %s", name)
	return nil
}

// Name 返回模块名称
func (k *FakeKernelImpl) Name() string {
	return "fake-kernel"
}

// Init 初始化模块
func (k *FakeKernelImpl) Init() error {
	return k.Initialize()
}

// Start 启动模块
func (k *FakeKernelImpl) Start() error {
	return k.Run()
}

// Stop 停止模块
func (k *FakeKernelImpl) Stop() error {
	return k.Shutdown()
}

// GetStatuskal 获取模块状态
func (k *FakeKernelImpl) GetStatuskal() kal.ModuleStatus {
	status := k.GetKernelStatus()
	return kal.ModuleStatus{
		Name:      k.Name(),
		IsRunning: status.IsRunning,
		LastError: status.LastError,
	}
}

// SetDependency 设置依赖
func (k *FakeKernelImpl) SetDependency(name string, module kal.Module) {
	// 空实现
	k.logger.Info("设置依赖: %s", name)
}

// GetConfigManager 获取配置管理器
func (k *FakeKernelImpl) GetConfigManager() *config.Manager {
	return k.configManager
}

// 模块管理器实现
package kal

import (
	"fmt"
	"sync"
)

// Manager 模块管理器
type Manager struct {
	modules      map[string]Module       // 模块注册表
	configs      map[string]ModuleConfig // 模块配置
	running      map[string]bool         // 运行状态
	dependencies map[string][]string     // 依赖关系

	mu       sync.RWMutex  // 并发保护
	stopChan chan struct{} // 停止信号
}

// NewManager 创建新的模块管理器
func NewManager() *Manager {
	return &Manager{
		modules:      make(map[string]Module),
		configs:      make(map[string]ModuleConfig),
		running:      make(map[string]bool),
		dependencies: make(map[string][]string),
		stopChan:     make(chan struct{}),
	}
	// TODO: 实现构造函数
}

// Register 注册模块
func (m *Manager) Register(module Module, config ModuleConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	name := module.Name()
	if _, exists := m.modules[name]; exists {
		return fmt.Errorf("模块%s已存在", name)
	}
	m.modules[name] = module
	m.configs[name] = config
	m.running[name] = false

	if config.Dependencies != nil {
		for _, dep := range config.Dependencies {
			if _, exists := m.modules[dep]; !exists {
				return fmt.Errorf("模块%s依赖的模块%s不存在", name, dep)
			}
			m.dependencies[name] = append(m.dependencies[name], dep)
		}
	}
	// TODO: 实现模块注册
	return nil
}

//

// StartAll 启动所有模块
func (m *Manager) StartAll() error {
	m.mu.Lock()

	// 构建依赖图
	dg := NewDependencyGraph()
	for name, module := range m.modules {
		dependencies := m.dependencies[name]
		dg.AddModule(module, dependencies)
	}

	// 检查循环依赖
	if dg.CheckCyclic() {
		m.mu.Unlock()
		return fmt.Errorf("检测到循环依赖")
	}

	// 拓扑排序获取启动顺序
	order, err := dg.TopologicalSort()
	if err != nil {
		m.mu.Unlock()
		return err
	}

	m.mu.Unlock()

	// 按顺序启动模块
	for _, name := range order {
		m.mu.Lock()
		module := m.modules[name]
		m.mu.Unlock()

		if err := module.Start(); err != nil {
			return fmt.Errorf("启动模块%s失败: %v", name, err)
		}

		m.mu.Lock()
		m.running[name] = true
		m.mu.Unlock()
	}

	return nil
}

// StopAll 停止所有模块
func (m *Manager) StopAll() error {
	m.mu.Lock()

	// 构建依赖图并获取启动顺序
	dg := NewDependencyGraph()
	for name, module := range m.modules {
		dependencies := m.dependencies[name]
		dg.AddModule(module, dependencies)
	}

	// 获取拓扑排序结果
	order, err := dg.TopologicalSort()
	if err != nil {
		m.mu.Unlock()
		return err
	}

	m.mu.Unlock()

	// 逆序停止模块（先停止依赖项少的模块）
	for i := len(order) - 1; i >= 0; i-- {
		name := order[i]

		m.mu.Lock()
		module := m.modules[name]
		running := m.running[name]
		m.mu.Unlock()

		if running {
			if err := module.Stop(); err != nil {
				return fmt.Errorf("停止模块%s失败: %v", name, err)
			}

			m.mu.Lock()
			m.running[name] = false
			m.mu.Unlock()
		}
	}

	return nil
}

// GetModule 获取模块
func (m *Manager) GetModule(name string) Module {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.modules[name]
}

// IsRunning 检查模块是否正在运行
func (m *Manager) IsRunning(name string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	running, exists := m.running[name]
	return exists && running
}

// GetDependencies 获取模块的依赖列表
func (m *Manager) GetDependencies(name string) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	dependencies, exists := m.dependencies[name]
	if !exists {
		return nil
	}

	// 返回副本以避免外部修改
	result := make([]string, len(dependencies))
	copy(result, dependencies)
	return result
}

// TODO: 添加更多管理方法

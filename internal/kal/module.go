// 模块接口定义
package kal

// Module 模块接口
type Module interface {
	// Name 返回模块名称
	Name() string

	// Init 初始化模块
	Init() error

	// Start 启动模块
	Start() error

	// Stop 停止模块
	Stop() error

	// GetStatus 获取模块状态
	GetStatus() ModuleStatus

	// SetDependency 设置依赖
	SetDependency(name string, module Module)
}

// ModuleStatus 模块状态
type ModuleStatus struct {
	Name      string
	IsRunning bool
	LastError error
	// TODO: 添加更多状态信息
}

// ModuleConfig 模块配置
type ModuleConfig struct {
	Name         string                 `yaml:"name"`
	Enabled      bool                   `yaml:"enabled"`
	Dependencies []string               `yaml:"dependencies"`
	Config       map[string]interface{} `yaml:"config"`
}

// TODO: 添加更多模块相关定义

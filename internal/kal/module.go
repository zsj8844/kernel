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

//内核对所有模块说 “不管你是干啥的，都得能告诉我名字、能初始化、能启动 / 停止，还要能说自己是不是在运行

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
	Dependencies []string               `yaml:"dependencies"` //依赖
	Config       map[string]interface{} `yaml:"config"`       //参数
}

//Config	这个字段的名字（对应 yaml 里的 config 节点）
//map[string]	这是一个「键值对」结构，键必须是字符串（比如 "time_slice"、"thread_count"）
//interface{}	Go 里的「空接口」，表示值可以是任意类型（字符串、数字、数组、布尔值都能装）

// TODO: 添加更多模块相关定义

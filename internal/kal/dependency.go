// 依赖管理
package kal

// DependencyGraph 依赖图
type DependencyGraph struct {
	nodes map[string]*ModuleNode
}

// ModuleNode 模块节点
type ModuleNode struct {
	name         string
	module       Module
	dependencies []string // 依赖的模块名
	dependents   []string // 依赖此模块的模块名
	visited      bool
	tempMark     bool // 用于检测环
}

// NewDependencyGraph 创建依赖图
func NewDependencyGraph() *DependencyGraph {
	// TODO: 实现构造函数
}

// AddModule 添加模块到依赖图
func (dg *DependencyGraph) AddModule(module Module, dependencies []string) error {
	// TODO: 实现模块添加
}

// TopologicalSort 拓扑排序
func (dg *DependencyGraph) TopologicalSort() ([]string, error) {
	// TODO: 实现拓扑排序，返回启动顺序
}

// CheckCyclic 检查环
func (dg *DependencyGraph) CheckCyclic() bool {
	// TODO: 实现环检测
}

// TODO: 添加更多依赖管理方法

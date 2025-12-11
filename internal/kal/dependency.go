// 依赖管理
package kal

import "fmt"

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
	return &DependencyGraph{
		nodes: make(map[string]*ModuleNode),
	}
	// TODO: 实现构造函数
}

// AddModule 添加模块到依赖图
func (dg *DependencyGraph) AddModule(module Module, dependencies []string) error {
	// TODO: 实现模块添加
	name := module.Name()
	node, exists := dg.nodes[name]

	// 如果模块已存在，则更新依赖关系
	if !exists {
		node = &ModuleNode{
			name:         name,
			module:       module,
			dependencies: dependencies,
		}
	}
	// 更新依赖关系
	node.dependents = append(node.dependents, dependencies...)

	// 添加依赖关系
	for _, depName := range dependencies {
		depNode, exists := dg.nodes[depName]
		if !exists {
			depNode = &ModuleNode{
				name:         depName,
				dependencies: make([]string, 0),
				dependents:   make([]string, 0),
			}
			dg.nodes[depName] = depNode
		}
		depNode.dependencies = append(depNode.dependencies, name)
	}
	return nil
}

// TopologicalSort 拓扑排序

// TopologicalSort 拓扑排序
func (dg *DependencyGraph) TopologicalSort() ([]string, error) {
	// 重置访问标记
	for _, node := range dg.nodes {
		node.visited = false
	}

	result := make([]string, 0)

	// 对所有未访问的节点执行深度优先搜索
	for _, node := range dg.nodes {
		if !node.visited {
			err := dg.visit(node, &result)
			if err != nil {
				return nil, fmt.Errorf("circular dependency detected")
			}
		}
	}

	return result, nil
}

// visit 递归访问节点（DFS）
func (dg *DependencyGraph) visit(node *ModuleNode, result *[]string) error {
	if node.tempMark {
		return fmt.Errorf("circular dependency detected")
	}

	if !node.visited {
		node.tempMark = true
		for _, depName := range node.dependencies {
			depNode, exists := dg.nodes[depName]
			if exists {
				err := dg.visit(depNode, result)
				if err != nil {
					return err
				}
			}
		}
		node.visited = true
		node.tempMark = false
		*result = append(*result, node.name)
	}

	return nil
}

// CheckCyclic 检查环
func (dg *DependencyGraph) CheckCyclic() bool {
	// 使用拓扑排序的结果来判断是否存在循环依赖
	_, err := dg.TopologicalSort()
	return err != nil
}

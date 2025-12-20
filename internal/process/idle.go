// 空闲进程管理
package process

import (
	"errors"
	"sync"
	"time"
)

// IdleProcessManager 空闲进程管理器
type IdleProcessManager struct {
	idleProcesses []*Process
	maxIdle       int
	mu            sync.RWMutex
}

// NewIdleProcessManager 创建空闲进程管理器
func NewIdleProcessManager(maxIdle int) *IdleProcessManager {
	return &IdleProcessManager{
		idleProcesses: make([]*Process, 0, maxIdle),
		maxIdle:       maxIdle,
	}
}

// CreateIdleProcesses 创建空闲进程
func (ipm *IdleProcessManager) CreateIdleProcesses(count int) error {
	ipm.mu.Lock()
	defer ipm.mu.Unlock()

	// 创建指定数量的空闲进程
	for i := 0; i < count && len(ipm.idleProcesses) < ipm.maxIdle; i++ {
		// 创建一个空闲进程
		process := &Process{
			PID:        0, // 空闲进程PID为0
			Name:       "idle",
			State:      ProcessReady,
			Priority:   -20, // 最低优先级
			CreateTime: time.Now(),
			Context: &ProcessContext{
				Registers: make(map[string]uintptr),
				PC:        0,
				SP:        0,
				Flags:     0,
			},
			MemoryInfo: &ProcessMemory{
				VirtualAddress: 0,
				PhysicalPages:  make([]uintptr, 0),
				Size:           0,
				Permissions:    "rwx",
			},
		}

		ipm.idleProcesses = append(ipm.idleProcesses, process)
	}

	return nil
}

// GetIdleProcess 获取空闲进程
func (ipm *IdleProcessManager) GetIdleProcess() (*Process, error) {
	ipm.mu.Lock()
	defer ipm.mu.Unlock()

	if len(ipm.idleProcesses) == 0 {
		return nil, errors.New("no idle processes available")
	}

	// 获取第一个空闲进程
	proc := ipm.idleProcesses[0]
	ipm.idleProcesses = ipm.idleProcesses[1:]

	return proc, nil
}

// ReturnIdleProcess 返回空闲进程
func (ipm *IdleProcessManager) ReturnIdleProcess(proc *Process) error {
	ipm.mu.Lock()
	defer ipm.mu.Unlock()

	if len(ipm.idleProcesses) >= ipm.maxIdle {
		return errors.New("idle process pool is full")
	}

	// 重置进程状态
	proc.State = ProcessReady
	proc.RunTime = 0

	ipm.idleProcesses = append(ipm.idleProcesses, proc)
	return nil
}

// GetIdleCount 获取空闲进程数量
func (ipm *IdleProcessManager) GetIdleCount() int {
	ipm.mu.RLock()
	defer ipm.mu.RUnlock()

	return len(ipm.idleProcesses)
}

// FillIdlePool 填充空闲进程池
func (ipm *IdleProcessManager) FillIdlePool() error {
	ipm.mu.Lock()
	defer ipm.mu.Unlock()

	needed := ipm.maxIdle - len(ipm.idleProcesses)
	for i := 0; i < needed; i++ {
		process := &Process{
			PID:        0,
			Name:       "idle",
			State:      ProcessReady,
			Priority:   -20,
			CreateTime: time.Now(),
			Context: &ProcessContext{
				Registers: make(map[string]uintptr),
				PC:        0,
				SP:        0,
				Flags:     0,
			},
			MemoryInfo: &ProcessMemory{
				VirtualAddress: 0,
				PhysicalPages:  make([]uintptr, 0),
				Size:           0,
				Permissions:    "rwx",
			},
		}

		ipm.idleProcesses = append(ipm.idleProcesses, process)
	}

	return nil
}

// ClearIdlePool 清空空闲进程池
func (ipm *IdleProcessManager) ClearIdlePool() {
	ipm.mu.Lock()
	defer ipm.mu.Unlock()

	ipm.idleProcesses = make([]*Process, 0, ipm.maxIdle)
}

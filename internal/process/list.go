// 进程链表实现
package process

import (
	"container/list"
	"sync"
)

// ProcessList 进程链表
type ProcessList struct {
	processes map[int]*list.Element
	lists     map[ProcessState]*list.List
	mu        sync.RWMutex
	nextPID   int
}

// NewProcessList 创建进程链表
func NewProcessList() *ProcessList {
	pl := &ProcessList{
		processes: make(map[int]*list.Element),
		lists:     make(map[ProcessState]*list.List),
		nextPID:   1,
	}

	// 初始化各种状态的链表
	states := []ProcessState{
		ProcessNew,
		ProcessReady,
		ProcessRunning,
		ProcessWaiting,
		ProcessTerminated,
	}

	for _, state := range states {
		pl.lists[state] = list.New()
	}

	return pl
}

// AddProcess 添加进程
func (pl *ProcessList) AddProcess(proc *Process) error {
	pl.mu.Lock()
	defer pl.mu.Unlock()

	// 检查进程是否已存在
	if _, exists := pl.processes[proc.PID]; exists {
		return nil // 进程已存在
	}

	// 添加到相应状态的链表中
	element := pl.lists[proc.State].PushBack(proc)
	pl.processes[proc.PID] = element

	return nil
}

// RemoveProcess 移除进程
func (pl *ProcessList) RemoveProcess(pid int) error {
	pl.mu.Lock()
	defer pl.mu.Unlock()

	element, exists := pl.processes[pid]
	if !exists {
		return nil // 进程不存在
	}

	// 从链表中移除
	proc := element.Value.(*Process)
	pl.lists[proc.State].Remove(element)
	delete(pl.processes, pid)

	return nil
}

// FindProcess 查找进程
func (pl *ProcessList) FindProcess(pid int) (*Process, bool) {
	pl.mu.RLock()
	defer pl.mu.RUnlock()

	element, exists := pl.processes[pid]
	if !exists {
		return nil, false
	}

	proc := element.Value.(*Process)
	return proc, true
}

// GetProcessesByState 按状态获取进程
func (pl *ProcessList) GetProcessesByState(state ProcessState) []*Process {
	pl.mu.RLock()
	defer pl.mu.RUnlock()

	var processes []*Process
	l, exists := pl.lists[state]
	if !exists {
		return processes
	}

	for e := l.Front(); e != nil; e = e.Next() {
		processes = append(processes, e.Value.(*Process))
	}

	return processes
}

// MoveProcess 移动进程到不同状态链表
func (pl *ProcessList) MoveProcess(pid int, newState ProcessState) error {
	pl.mu.Lock()
	defer pl.mu.Unlock()

	element, exists := pl.processes[pid]
	if !exists {
		return nil // 进程不存在
	}

	// 从原链表中移除
	proc := element.Value.(*Process)
	oldState := proc.State
	if oldState != newState {
		pl.lists[oldState].Remove(element)

		// 更新进程状态
		proc.State = newState

		// 添加到新状态的链表
		newElement := pl.lists[newState].PushBack(proc)
		pl.processes[pid] = newElement
	}

	return nil
}

// GetNextPID 获取下一个进程ID
func (pl *ProcessList) GetNextPID() int {
	pl.mu.Lock()
	defer pl.mu.Unlock()

	pid := pl.nextPID
	pl.nextPID++
	return pid
}

// GetAllProcesses 获取所有进程
func (pl *ProcessList) GetAllProcesses() []*Process {
	pl.mu.RLock()
	defer pl.mu.RUnlock()

	var processes []*Process
	for _, l := range pl.lists {
		for e := l.Front(); e != nil; e = e.Next() {
			processes = append(processes, e.Value.(*Process))
		}
	}

	return processes
}

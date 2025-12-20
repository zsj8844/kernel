// 进程控制块
package process

import (
	"time"
)

// PCB 进程控制块
type PCB struct {
	// 标识信息
	PID  int
	PPID int
	UID  int
	GID  int

	// 状态信息
	State    ProcessState
	ExitCode int

	// 调度信息
	Priority  int
	Nice      int
	TimeSlice int
	UsedTime  int

	// 内存信息
	CodeStart  uintptr
	CodeSize   uint64
	DataStart  uintptr
	DataSize   uint64
	StackStart uintptr
	StackSize  uint64
	HeapStart  uintptr
	HeapSize   uint64

	// 文件信息
	OpenFiles []FileDescriptor
	WorkDir   string
	RootDir   string

	// 信号信息
	SignalMask     uint64
	PendingSignals uint64

	// 时间信息
	CreateTime uint64
	StartTime  uint64
	UserTime   uint64
	KernelTime uint64

	// 统计信息
	PageFaults      uint64
	ContextSwitches uint64

	// 链接信息
	Prev *PCB
	Next *PCB
}

// FileDescriptor 文件描述符
type FileDescriptor struct {
	FD     int
	Path   string
	Flags  int
	Offset int64
}

// NewPCB 创建新的进程控制块
func NewPCB(pid, ppid, uid, gid int) *PCB {
	return &PCB{
		PID:        pid,
		PPID:       ppid,
		UID:        uid,
		GID:        gid,
		State:      ProcessNew,
		OpenFiles:  make([]FileDescriptor, 0),
		CreateTime: uint64(time.Now().Unix()),
	}
}

// SetState 设置进程状态
func (pcb *PCB) SetState(state ProcessState) {
	pcb.State = state
}

// GetState 获取进程状态
func (pcb *PCB) GetState() ProcessState {
	return pcb.State
}

// UpdateTimes 更新进程时间统计
func (pcb *PCB) UpdateTimes(userTime, kernelTime uint64) {
	pcb.UserTime += userTime
	pcb.KernelTime += kernelTime
}

// AddPageFault 增加页面错误计数
func (pcb *PCB) AddPageFault() {
	pcb.PageFaults++
}

// IncrementContextSwitch 增加上下文切换计数
func (pcb *PCB) IncrementContextSwitch() {
	pcb.ContextSwitches++
}

// SetPriority 设置进程优先级
func (pcb *PCB) SetPriority(priority, nice int) {
	pcb.Priority = priority
	pcb.Nice = nice
}

// AddOpenFile 添加打开的文件
func (pcb *PCB) AddOpenFile(fd FileDescriptor) {
	pcb.OpenFiles = append(pcb.OpenFiles, fd)
}

// RemoveOpenFile 移除打开的文件
func (pcb *PCB) RemoveOpenFile(fd int) {
	for i, file := range pcb.OpenFiles {
		if file.FD == fd {
			pcb.OpenFiles = append(pcb.OpenFiles[:i], pcb.OpenFiles[i+1:]...)
			break
		}
	}
}

// SetWorkingDirectory 设置工作目录
func (pcb *PCB) SetWorkingDirectory(dir string) {
	pcb.WorkDir = dir
}

// SetRootDirectory 设置根目录
func (pcb *PCB) SetRootDirectory(dir string) {
	pcb.RootDir = dir
}

// UpdateMemoryInfo 更新内存信息
func (pcb *PCB) UpdateMemoryInfo(codeStart uintptr, codeSize uint64, dataStart uintptr, dataSize uint64, stackStart uintptr, stackSize uint64, heapStart uintptr, heapSize uint64) {
	pcb.CodeStart = codeStart
	pcb.CodeSize = codeSize
	pcb.DataStart = dataStart
	pcb.DataSize = dataSize
	pcb.StackStart = stackStart
	pcb.StackSize = stackSize
	pcb.HeapStart = heapStart
	pcb.HeapSize = heapSize
}

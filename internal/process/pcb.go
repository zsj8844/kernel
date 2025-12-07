// 进程控制块
package process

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

// TODO: 添加PCB相关方法

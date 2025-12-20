// 系统调用处理函数
package syscall

import (
	"fmt"
	"syscall"
	"time"
)

// MemoryHandlers 内存处理函数
func BrkHandler(ctx *SyscallContext) (uintptr, error) {
	// brk系统调用用于改变数据段的大小
	// 在假内核中，我们可以简单地记录请求并返回成功
	fmt.Printf("BrkHandler called with args: %v\n", ctx.Request.Args)

	// 模拟成功处理
	return 0, nil
}

func MmapHandler(ctx *SyscallContext) (uintptr, error) {
	// mmap系统调用用于映射文件或设备到内存
	fmt.Printf("MmapHandler called with args: %v\n", ctx.Request.Args)

	// 简单模拟，转发给内核处理
	forwarder := NewLinuxForwarder()
	result, err := forwarder.Forward(syscall.SYS_MMAP, ctx.Request.Args[:]...)
	return result, err
}

func MunmapHandler(ctx *SyscallContext) (uintptr, error) {
	// munmap系统调用用于取消映射
	fmt.Printf("MunmapHandler called with args: %v\n", ctx.Request.Args)

	// 简单模拟，转发给内核处理
	forwarder := NewLinuxForwarder()
	result, err := forwarder.Forward(syscall.SYS_MUNMAP, ctx.Request.Args[:]...)
	return result, err
}

// ProcessHandlers 进程处理函数
func ForkHandler(ctx *SyscallContext) (uintptr, error) {
	// fork系统调用用于创建新进程
	fmt.Printf("ForkHandler called with args: %v\n", ctx.Request.Args)

	// 在假内核中，我们通常会转发给真实内核处理
	forwarder := NewLinuxForwarder()
	result, err := forwarder.Forward(syscall.SYS_FORK, ctx.Request.Args[:]...)
	return result, err
}

func GetpidHandler(ctx *SyscallContext) (uintptr, error) {
	// getpid系统调用用于获取当前进程ID
	fmt.Printf("GetpidHandler called with args: %v\n", ctx.Request.Args)

	// 在假内核中，返回固定的PID值用于测试
	return 1000, nil
}

func GetppidHandler(ctx *SyscallContext) (uintptr, error) {
	// getppid系统调用用于获取父进程ID
	fmt.Printf("GetppidHandler called with args: %v\n", ctx.Request.Args)

	// 在假内核中，返回固定的PPID值用于测试
	return 1, nil
}

// TimeHandlers 时间处理函数
func GettimeofdayHandler(ctx *SyscallContext) (uintptr, error) {
	// gettimeofday系统调用用于获取当前时间
	fmt.Printf("GettimeofdayHandler called with args: %v\n", ctx.Request.Args)

	// 构造 timeval 结构体
	tv := &syscall.Timeval{}
	tv.Sec = 0
	tv.Usec = 0

	// 获取当前时间
	now := time.Now()
	tv.Sec = now.Unix()
	tv.Usec = int64(now.Nanosecond() / 1000)

	// 如果有参数，尝试写回到用户空间
	if ctx.Request.Args[0] != 0 {
		// 在真实的实现中，我们会将tv写入到用户空间地址ctx.Request.Args[0]
		// 但由于这是假内核，我们只做模拟
		fmt.Printf("Would write timeval to address: 0x%x\n", ctx.Request.Args[0])
	}

	// 返回时间戳（秒）
	return uintptr(tv.Sec), nil
}

func ClockGettimeHandler(ctx *SyscallContext) (uintptr, error) {
	// clock_gettime系统调用用于获取指定时钟的时间
	fmt.Printf("ClockGettimeHandler called with args: %v\n", ctx.Request.Args)

	// 获取当前时间
	now := time.Now()

	// 如果有参数，尝试写回到用户空间
	if ctx.Request.Args[1] != 0 {
		// 构造 timespec 结构体
		ts := &syscall.Timespec{}
		ts.Sec = now.Unix()
		ts.Nsec = int64(now.Nanosecond())

		// 在真实的实现中，我们会将ts写入到用户空间地址ctx.Request.Args[1]
		// 但由于这是假内核，我们只做模拟
		fmt.Printf("Would write timespec to address: 0x%x\n", ctx.Request.Args[1])
	}

	// 返回成功
	return 0, nil
}

// IOHandlers IO处理函数
func ReadHandler(ctx *SyscallContext) (uintptr, error) {
	// read系统调用用于从文件描述符读取数据
	fmt.Printf("ReadHandler called with args: %v\n", ctx.Request.Args)

	// 通常转发给内核处理
	forwarder := NewLinuxForwarder()
	result, err := forwarder.Forward(syscall.SYS_READ, ctx.Request.Args[:]...)
	return result, err
}

func WriteHandler(ctx *SyscallContext) (uintptr, error) {
	// write系统调用用于向文件描述符写入数据
	fmt.Printf("WriteHandler called with args: %v\n", ctx.Request.Args)

	// 通常转发给内核处理
	forwarder := NewLinuxForwarder()
	result, err := forwarder.Forward(syscall.SYS_WRITE, ctx.Request.Args[:]...)
	return result, err
}

func OpenHandler(ctx *SyscallContext) (uintptr, error) {
	// open系统调用用于打开文件
	fmt.Printf("OpenHandler called with args: %v\n", ctx.Request.Args)

	// 通常转发给内核处理
	forwarder := NewLinuxForwarder()
	result, err := forwarder.Forward(syscall.SYS_OPEN, ctx.Request.Args[:]...)
	return result, err
}

// StringHandlers 字符串处理函数
func WriteStringHandler(ctx *SyscallContext) (uintptr, error) {
	// 写字符串到标准输出
	fd := ctx.Request.Args[0]
	bufPtr := ctx.Request.Args[1]
	count := ctx.Request.Args[2]

	fmt.Printf("WriteStringHandler called - fd: %d, bufPtr: 0x%x, count: %d\n", fd, bufPtr, count)

	// 在真实的实现中，我们需要从bufPtr指向的用户空间地址读取count个字节的数据
	// 但由于这是假内核，我们只做模拟
	message := "Hello from fake kernel!\n"

	// 如果是写到标准输出，直接打印
	if fd == 1 { // stdout
		fmt.Print(message)
		return uintptr(len(message)), nil
	}

	// 其他情况转发给内核
	forwarder := NewLinuxForwarder()
	result, err := forwarder.Forward(syscall.SYS_WRITE, fd, bufPtr, count)
	return result, err
}

// ExitHandlers 退出处理函数
func ExitHandler(ctx *SyscallContext) (uintptr, error) {
	// exit系统调用用于终止进程
	status := ctx.Request.Args[0]
	fmt.Printf("ExitHandler called with status: %d\n", status)

	// 在假内核中，我们只是记录退出请求
	// 真实的退出应该由真实内核处理
	return 0, nil
}

// GetUIDHandler 获取用户ID处理函数
func GetUIDHandler(ctx *SyscallContext) (uintptr, error) {
	// getuid系统调用用于获取用户ID
	fmt.Printf("GetUIDHandler called\n")

	// 返回固定值用于测试
	return 1000, nil
}

// GetGIDHandler 获取组ID处理函数
func GetGIDHandler(ctx *SyscallContext) (uintptr, error) {
	// getgid系统调用用于获取组ID
	fmt.Printf("GetGIDHandler called\n")

	// 返回固定值用于测试
	return 1000, nil
}

// 系统调用表
package interceptor

import "sync"

// SyscallTable 系统调用表
type SyscallTable struct {
	syscalls map[int]*SyscallInfo
	mu       sync.RWMutex
}

// SyscallInfo 系统调用信息
type SyscallInfo struct {
	Number      int    // 系统调用号
	Name        string // 系统调用名
	NumArgs     int    // 参数个数
	Description string // 描述
}

// NewSyscallTable 创建系统调用表
func NewSyscallTable() *SyscallTable {
	// TODO: 实现构造函数，初始化常见系统调用
}

// GetSyscallInfo 获取系统调用信息
func (st *SyscallTable) GetSyscallInfo(num int) (*SyscallInfo, bool) {
	// TODO: 实现系统调用信息获取
}

//举个用例（和ptrace 拦截器联动）
//当你的PtraceInterceptor拦截到进程的系统调用：
//调用ReadRegisters读 EAX 寄存器，拿到系统调用号1；
//调用SyscallTable.GetSyscallInfo(1)，查到是write调用，需要 3 个参数；
//假内核就知道要去读 EBX/ECX/EDX（前 3 个参数寄存器），判断这个write调用是否符合四态权限规则；
//打日志时调用GetSyscallName(1)，输出 “拦截到 write 调用”，不用写死if num==1 {print("write")}。
//

// RegisterSyscall 注册系统调用
func (st *SyscallTable) RegisterSyscall(info *SyscallInfo) error {
	// TODO: 实现系统调用注册
}

//注册自定义的 “四态切换” 伪系统调用

// GetSyscallName 获取系统调用名
func (st *SyscallTable) GetSyscallName(num int) string {
	// TODO: 实现名称获取
}

//拦截系统调用后打日志，快速显示调用名（

// TODO: 添加更多系统调用表方法

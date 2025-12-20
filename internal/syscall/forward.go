// 转发给Linux内核
package syscall

import (
	"syscall"
)

// Forwarder 转发器
type Forwarder interface {
	// Forward 转发系统调用给Linux内核
	Forward(syscallNum int, args ...uintptr) (uintptr, error)

	// ForwardRaw 原始转发
	ForwardRaw(syscallNum int, arg1, arg2, arg3 uintptr) (uintptr, uintptr, syscall.Errno)

	// IsForwardable 判断是否可以转发
	IsForwardable(syscallNum int) bool
}

// LinuxForwarder Linux内核转发器
type LinuxForwarder struct {
	forwardableSyscalls map[int]bool
}

// NewLinuxForwarder 创建Linux转发器
func NewLinuxForwarder() *LinuxForwarder {
	forwarder := &LinuxForwarder{
		forwardableSyscalls: make(map[int]bool),
	}

	// 初始化常见的可转发系统调用
	var commonSyscalls = []int{
		syscall.SYS_READ,
		syscall.SYS_WRITE,
		syscall.SYS_OPEN,
		syscall.SYS_CLOSE,
		syscall.SYS_STAT,
		syscall.SYS_FSTAT,
		syscall.SYS_LSTAT,
		syscall.SYS_POLL,
		syscall.SYS_LSEEK,
		syscall.SYS_MMAP,
		syscall.SYS_MPROTECT,
		syscall.SYS_MUNMAP,
		syscall.SYS_BRK,
		syscall.SYS_RT_SIGACTION,
		syscall.SYS_RT_SIGPROCMASK,
		syscall.SYS_IOCTL,
		syscall.SYS_PREAD64,
		syscall.SYS_PWRITE64,
		syscall.SYS_READV,
		syscall.SYS_WRITEV,
		syscall.SYS_ACCESS,
		syscall.SYS_PIPE,
		syscall.SYS_SELECT,
		syscall.SYS_SCHED_YIELD,
		syscall.SYS_MREMAP,
		syscall.SYS_MSYNC,
		syscall.SYS_MINCORE,
		syscall.SYS_MADVISE,
		syscall.SYS_SHMGET,
		syscall.SYS_SHMAT,
		syscall.SYS_SHMCTL,
		syscall.SYS_DUP,
		syscall.SYS_DUP2,
		syscall.SYS_PAUSE,
		syscall.SYS_NANOSLEEP,
		syscall.SYS_GETITIMER,
		syscall.SYS_ALARM,
		syscall.SYS_SETITIMER,
		syscall.SYS_GETPID,
		syscall.SYS_SENDFILE,
		syscall.SYS_SOCKET,
		syscall.SYS_CONNECT,
		syscall.SYS_ACCEPT,
		syscall.SYS_SENDTO,
		syscall.SYS_RECVFROM,
		syscall.SYS_SENDMSG,
		syscall.SYS_RECVMSG,
		syscall.SYS_SHUTDOWN,
		syscall.SYS_BIND,
		syscall.SYS_LISTEN,
		syscall.SYS_GETSOCKNAME,
		syscall.SYS_GETPEERNAME,
		syscall.SYS_SOCKETPAIR,
		syscall.SYS_SETSOCKOPT,
		syscall.SYS_GETSOCKOPT,
		syscall.SYS_CLONE,
		syscall.SYS_FORK,
		syscall.SYS_VFORK,
		syscall.SYS_EXECVE,
		syscall.SYS_EXIT,
		syscall.SYS_WAIT4,
		syscall.SYS_KILL,
		syscall.SYS_UNAME,
		syscall.SYS_SEMGET,
		syscall.SYS_SEMOP,
		syscall.SYS_SEMCTL,
		syscall.SYS_SHMDT,
		syscall.SYS_MSGGET,
		syscall.SYS_MSGSND,
		syscall.SYS_MSGRCV,
		syscall.SYS_MSGCTL,
		syscall.SYS_FCNTL,
		syscall.SYS_FLOCK,
		syscall.SYS_FSYNC,
		syscall.SYS_FDATASYNC,
		syscall.SYS_TRUNCATE,
		syscall.SYS_FTRUNCATE,
		syscall.SYS_GETDENTS,
		syscall.SYS_GETCWD,
		syscall.SYS_CHDIR,
		syscall.SYS_FCHDIR,
		syscall.SYS_RENAME,
		syscall.SYS_MKDIR,
		syscall.SYS_RMDIR,
		syscall.SYS_CREAT,
		syscall.SYS_LINK,
		syscall.SYS_UNLINK,
		syscall.SYS_SYMLINK,
		syscall.SYS_READLINK,
		syscall.SYS_CHMOD,
		syscall.SYS_FCHMOD,
		syscall.SYS_CHOWN,
		syscall.SYS_FCHOWN,
		syscall.SYS_LCHOWN,
		syscall.SYS_UMASK,
		syscall.SYS_GETTIMEOFDAY,
		syscall.SYS_GETRLIMIT,
		syscall.SYS_GETRUSAGE,
		syscall.SYS_SYSINFO,
		syscall.SYS_TIMES,
		syscall.SYS_PTRACE,
		syscall.SYS_GETUID,
		syscall.SYS_SYSLOG,
		syscall.SYS_GETGID,
		syscall.SYS_SETUID,
		syscall.SYS_SETGID,
		syscall.SYS_GETEUID,
		syscall.SYS_GETEGID,
		syscall.SYS_SETPGID,
		syscall.SYS_GETPPID,
		syscall.SYS_GETPGRP,
		syscall.SYS_SETSID,
		syscall.SYS_SETREUID,
		syscall.SYS_SETREGID,
		syscall.SYS_GETGROUPS,
		syscall.SYS_SETGROUPS,
		syscall.SYS_SETRESUID,
		syscall.SYS_GETRESUID,
		syscall.SYS_SETRESGID,
		syscall.SYS_GETRESGID,
		syscall.SYS_GETPGID,
		syscall.SYS_SETFSUID,
		syscall.SYS_SETFSGID,
		syscall.SYS_GETSID,
		syscall.SYS_CAPGET,
		syscall.SYS_CAPSET,
		syscall.SYS_RT_SIGPENDING,
		syscall.SYS_RT_SIGTIMEDWAIT,
		syscall.SYS_RT_SIGQUEUEINFO,
		syscall.SYS_RT_SIGSUSPEND,
		syscall.SYS_SIGALTSTACK,
		syscall.SYS_UTIME,
		syscall.SYS_MKNOD,
		syscall.SYS_USELIB,
		syscall.SYS_PERSONALITY,
		syscall.SYS_USTAT,
		syscall.SYS_STATFS,
		syscall.SYS_FSTATFS,
		syscall.SYS_SYSFS,
		syscall.SYS_GETPRIORITY,
		syscall.SYS_SETPRIORITY,
		syscall.SYS_SCHED_SETPARAM,
		syscall.SYS_SCHED_GETPARAM,
		syscall.SYS_SCHED_SETSCHEDULER,
		syscall.SYS_SCHED_GETSCHEDULER,
		syscall.SYS_SCHED_GET_PRIORITY_MAX,
		syscall.SYS_SCHED_GET_PRIORITY_MIN,
		syscall.SYS_SCHED_RR_GET_INTERVAL,
		syscall.SYS_MLOCK,
		syscall.SYS_MUNLOCK,
		syscall.SYS_MLOCKALL,
		syscall.SYS_MUNLOCKALL,
		syscall.SYS_VHANGUP,
		syscall.SYS_MODIFY_LDT,
		syscall.SYS_PIVOT_ROOT,
		syscall.SYS__SYSCTL,
		syscall.SYS_PRCTL,
		syscall.SYS_ARCH_PRCTL,
		syscall.SYS_ADJTIMEX,
		syscall.SYS_SETRLIMIT,
		syscall.SYS_CHROOT,
		syscall.SYS_SYNC,
		syscall.SYS_ACCT,
		syscall.SYS_SETTIMEOFDAY,
		syscall.SYS_MOUNT,
		syscall.SYS_UMOUNT2,
		syscall.SYS_SWAPON,
		syscall.SYS_SWAPOFF,
		syscall.SYS_REBOOT,
		syscall.SYS_SETHOSTNAME,
		syscall.SYS_SETDOMAINNAME,
		syscall.SYS_IOPL,
		syscall.SYS_IOPERM,
		syscall.SYS_CREATE_MODULE,
		syscall.SYS_INIT_MODULE,
		syscall.SYS_DELETE_MODULE,
		syscall.SYS_GET_KERNEL_SYMS,
		syscall.SYS_QUERY_MODULE,
		syscall.SYS_QUOTACTL,
		syscall.SYS_NFSSERVCTL,
		syscall.SYS_GETPMSG,
		syscall.SYS_PUTPMSG,
		// syscall.SYS_AFS, // 注释掉不支持的系统调用
		syscall.SYS_TUXCALL,
		syscall.SYS_SECURITY,
		syscall.SYS_GETTID,
		syscall.SYS_READAHEAD,
		syscall.SYS_SETXATTR,
		syscall.SYS_LSETXATTR,
		syscall.SYS_FSETXATTR,
		syscall.SYS_GETXATTR,
		syscall.SYS_LGETXATTR,
		syscall.SYS_FGETXATTR,
		syscall.SYS_LISTXATTR,
		syscall.SYS_LLISTXATTR,
		syscall.SYS_FLISTXATTR,
		syscall.SYS_REMOVEXATTR,
		syscall.SYS_LREMOVEXATTR,
		syscall.SYS_FREMOVEXATTR,
		syscall.SYS_TKILL,
		syscall.SYS_TIME,
		syscall.SYS_FUTEX,
		syscall.SYS_SCHED_SETAFFINITY,
		syscall.SYS_SCHED_GETAFFINITY,
		syscall.SYS_SET_THREAD_AREA,
		syscall.SYS_GET_THREAD_AREA,
		syscall.SYS_IO_SETUP,
		syscall.SYS_IO_DESTROY,
		syscall.SYS_IO_GETEVENTS,
		syscall.SYS_IO_SUBMIT,
		syscall.SYS_IO_CANCEL,
		// syscall.SYS_GET_THREAD_ID, // 注释掉不支持的系统调用
		syscall.SYS_LOOKUP_DCOOKIE,
		syscall.SYS_EPOLL_CREATE,
		syscall.SYS_EPOLL_CTL_OLD,
		syscall.SYS_EPOLL_WAIT_OLD,
		syscall.SYS_REMAP_FILE_PAGES,
		syscall.SYS_GETDENTS64,
		syscall.SYS_SET_TID_ADDRESS,
		syscall.SYS_RESTART_SYSCALL,
		syscall.SYS_SEMTIMEDOP,
		syscall.SYS_FADVISE64,
		syscall.SYS_TIMER_CREATE,
		syscall.SYS_TIMER_SETTIME,
		syscall.SYS_TIMER_GETTIME,
		syscall.SYS_TIMER_GETOVERRUN,
		syscall.SYS_TIMER_DELETE,
		syscall.SYS_CLOCK_SETTIME,
		syscall.SYS_CLOCK_GETTIME,
		syscall.SYS_CLOCK_GETRES,
		syscall.SYS_CLOCK_NANOSLEEP,
		syscall.SYS_EXIT_GROUP,
		syscall.SYS_EPOLL_WAIT,
		syscall.SYS_EPOLL_CTL,
		syscall.SYS_TGKILL,
		syscall.SYS_UTIMES,
		syscall.SYS_VSERVER,
		syscall.SYS_MBIND,
		syscall.SYS_SET_MEMPOLICY,
		syscall.SYS_GET_MEMPOLICY,
		syscall.SYS_MQ_OPEN,
		syscall.SYS_MQ_UNLINK,
		syscall.SYS_MQ_TIMEDSEND,
		syscall.SYS_MQ_TIMEDRECEIVE,
		syscall.SYS_MQ_NOTIFY,
		syscall.SYS_MQ_GETSETATTR,
		syscall.SYS_KEXEC_LOAD,
		syscall.SYS_WAITID,
		syscall.SYS_ADD_KEY,
		syscall.SYS_REQUEST_KEY,
		syscall.SYS_KEYCTL,
		syscall.SYS_IOPRIO_SET,
		syscall.SYS_IOPRIO_GET,
		syscall.SYS_INOTIFY_INIT,
		syscall.SYS_INOTIFY_ADD_WATCH,
		syscall.SYS_INOTIFY_RM_WATCH,
		syscall.SYS_MIGRATE_PAGES,
		syscall.SYS_OPENAT,
		syscall.SYS_MKDIRAT,
		syscall.SYS_MKNODAT,
		syscall.SYS_FCHOWNAT,
		syscall.SYS_FUTIMESAT,
		syscall.SYS_NEWFSTATAT,
		syscall.SYS_UNLINKAT,
		syscall.SYS_RENAMEAT,
		syscall.SYS_LINKAT,
		syscall.SYS_SYMLINKAT,
		syscall.SYS_READLINKAT,
		syscall.SYS_FCHMODAT,
		syscall.SYS_FACCESSAT,
		syscall.SYS_PSELECT6,
		syscall.SYS_PPOLL,
		syscall.SYS_UNSHARE,
		syscall.SYS_SET_ROBUST_LIST,
		syscall.SYS_GET_ROBUST_LIST,
		syscall.SYS_SPLICE,
		syscall.SYS_TEE,
		syscall.SYS_SYNC_FILE_RANGE,
		syscall.SYS_VMSPLICE,
		syscall.SYS_MOVE_PAGES,
		syscall.SYS_UTIMENSAT,
		syscall.SYS_EPOLL_PWAIT,
		syscall.SYS_SIGNALFD,
		syscall.SYS_TIMERFD_CREATE,
		syscall.SYS_EVENTFD,
		syscall.SYS_FALLOCATE,
		syscall.SYS_TIMERFD_SETTIME,
		syscall.SYS_TIMERFD_GETTIME,
		syscall.SYS_ACCEPT4,
		syscall.SYS_SIGNALFD4,
		syscall.SYS_EVENTFD2,
		syscall.SYS_EPOLL_CREATE1,
		syscall.SYS_DUP3,
		syscall.SYS_PIPE2,
		syscall.SYS_INOTIFY_INIT1,
		syscall.SYS_PREADV,
		syscall.SYS_PWRITEV,
		syscall.SYS_RT_TGSIGQUEUEINFO,
		syscall.SYS_PERF_EVENT_OPEN,
		syscall.SYS_RECVMMSG,
		syscall.SYS_FANOTIFY_INIT,
		syscall.SYS_FANOTIFY_MARK,
		syscall.SYS_PRLIMIT64,
		// syscall.SYS_NAME_TO_HANDLE_AT, // 注释掉不支持的系统调用
		// syscall.SYS_OPEN_BY_HANDLE_AT, // 注释掉不支持的系统调用
		// syscall.SYS_CLOCK_ADJTIME, // 注释掉不支持的系统调用
		// syscall.SYS_SYNCFS, // 注释掉不支持的系统调用
		// syscall.SYS_SENDMMSG, // 注释掉不支持的系统调用
		// syscall.SYS_SETNS, // 注释掉不支持的系统调用
		// syscall.SYS_GETCPU, // 注释掉不支持的系统调用
		// syscall.SYS_PROCESS_VM_READV, // 注释掉不支持的系统调用
		// syscall.SYS_PROCESS_VM_WRITEV, // 注释掉不支持的系统调用
		// syscall.SYS_KCMP, // 注释掉不支持的系统调用
		// syscall.SYS_FINIT_MODULE, // 注释掉不支持的系统调用
		// syscall.SYS_SCHED_SETATTR, // 注释掉不支持的系统调用
		// syscall.SYS_SCHED_GETATTR, // 注释掉不支持的系统调用
		// syscall.SYS_RENAMEAT2, // 注释掉不支持的系统调用
		// syscall.SYS_SECCOMP, // 注释掉不支持的系统调用
		// syscall.SYS_GETRANDOM, // 注释掉不支持的系统调用
		// syscall.SYS_MEMFD_CREATE, // 注释掉不支持的系统调用
		// syscall.SYS_KEXEC_FILE_LOAD, // 注释掉不支持的系统调用
		// syscall.SYS_BPF, // 注释掉不支持的系统调用
		// syscall.SYS_EXECVEAT, // 注释掉不支持的系统调用
		// syscall.SYS_USERFAULTFD, // 注释掉不支持的系统调用
		// syscall.SYS_MEMBARRIER, // 注释掉不支持的系统调用
		// syscall.SYS_MLOCK2, // 注释掉不支持的系统调用
		// syscall.SYS_COPY_FILE_RANGE, // 注释掉不支持的系统调用
		// syscall.SYS_PREADV2, // 注释掉不支持的系统调用
		// syscall.SYS_PWRITEV2, // 注释掉不支持的系统调用
		// syscall.SYS_PKEY_MPROTECT, // 注释掉不支持的系统调用
		// syscall.SYS_PKEY_ALLOC, // 注释掉不支持的系统调用
		// syscall.SYS_PKEY_FREE, // 注释掉不支持的系统调用
		// syscall.SYS_STATX, // 注释掉不支持的系统调用
		// syscall.SYS_IO_PGETEVENTS, // 注释掉不支持的系统调用
		// syscall.SYS_RSEQ, // 注释掉不支持的系统调用
	}
	for _, sysNum := range commonSyscalls {
		forwarder.forwardableSyscalls[sysNum] = true
	}

	return forwarder
}

// Forward 转发系统调用
func (lf *LinuxForwarder) Forward(syscallNum int, args ...uintptr) (uintptr, error) {
	if !lf.IsForwardable(syscallNum) {
		return 0, syscall.EPERM
	}

	var r1 uintptr
	var err syscall.Errno

	switch len(args) {
	case 0:
		r1, _, err = syscall.Syscall(uintptr(syscallNum), 0, 0, 0)
	case 1:
		r1, _, err = syscall.Syscall(uintptr(syscallNum), args[0], 0, 0)
	case 2:
		r1, _, err = syscall.Syscall(uintptr(syscallNum), args[0], args[1], 0)
	case 3:
		r1, _, err = syscall.Syscall(uintptr(syscallNum), args[0], args[1], args[2])
	default:
		// 对于超过3个参数的情况，使用Syscall6
		for len(args) < 6 {
			args = append(args, 0)
		}
		r1, _, err = syscall.Syscall6(uintptr(syscallNum), args[0], args[1], args[2], args[3], args[4], args[5])
	}

	if err != 0 {
		return r1, err
	}
	return r1, nil
}

// ForwardRaw 原始转发
func (lf *LinuxForwarder) ForwardRaw(syscallNum int, arg1, arg2, arg3 uintptr) (uintptr, uintptr, syscall.Errno) {
	r1, r2, errno := syscall.Syscall(uintptr(syscallNum), arg1, arg2, arg3)
	return r1, r2, errno
}

// IsForwardable 判断是否可以转发
func (lf *LinuxForwarder) IsForwardable(syscallNum int) bool {
	_, exists := lf.forwardableSyscalls[syscallNum]
	return exists
}

// AddForwardableSyscall 添加可转发的系统调用
func (lf *LinuxForwarder) AddForwardableSyscall(syscallNum int) {
	lf.forwardableSyscalls[syscallNum] = true
}

// RemoveForwardableSyscall 移除可转发的系统调用
func (lf *LinuxForwarder) RemoveForwardableSyscall(syscallNum int) {
	delete(lf.forwardableSyscalls, syscallNum)
}

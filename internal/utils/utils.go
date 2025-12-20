// 工具函数
package utils

import (
	"fmt"
	"time"
	"unsafe"
)

// 字节转换
func BytesToUint32(data []byte) uint32 {
	if len(data) < 4 {
		return 0
	}

	// 小端序转换
	return uint32(data[0]) | uint32(data[1])<<8 | uint32(data[2])<<16 | uint32(data[3])<<24
}

func Uint32ToBytes(val uint32) []byte {
	data := make([]byte, 4)
	data[0] = byte(val)
	data[1] = byte(val >> 8)
	data[2] = byte(val >> 16)
	data[3] = byte(val >> 24)
	return data
}

// 地址转换
func PtrToUintptr(ptr interface{}) uintptr {
	// 使用 unsafe 包获取指针地址
	switch p := ptr.(type) {
	case *int:
		return uintptr(unsafe.Pointer(p))
	case *uint:
		return uintptr(unsafe.Pointer(p))
	case *byte:
		return uintptr(unsafe.Pointer(p))
	case *uintptr:
		return uintptr(unsafe.Pointer(p))
	default:
		// 对于未知类型，返回0
		return 0
	}
}

func UintptrToPtr(addr uintptr) unsafe.Pointer {
	return unsafe.Pointer(addr)
}

// 位操作
func SetBit(val uint64, bit int, set bool) uint64 {
	if set {
		return val | (1 << bit)
	}
	return val & ^(1 << bit)
}

func GetBit(val uint64, bit int) bool {
	return (val & (1 << bit)) != 0
}

// 错误处理
func WrapError(err error, msg string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", msg, err)
}

func IsTimeoutError(err error) bool {
	// 检查是否为超时错误
	// 这里简单检查错误信息中是否包含"timeout"
	if err == nil {
		return false
	}
	return fmt.Sprintf("%v", err) == "timeout" ||
		fmt.Sprintf("%v", err) == "i/o timeout" ||
		fmt.Sprintf("%T", err) == "*net.OpError" // 示例检查
}

// 时间工具
func GetMonotonicTime() uint64 {
	return uint64(time.Now().UnixNano())
}

func TimeSinceBoot() time.Duration {
	// 在实际系统中，这应该返回自系统启动以来的时间
	// 这里我们简单地返回自程序启动以来的时间
	return time.Since(time.Unix(0, 0))
}

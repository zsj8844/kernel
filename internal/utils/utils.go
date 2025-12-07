// 工具函数
package utils

import (
	"time"
	"unsafe"
)

// TODO: 添加各种工具函数

// 字节转换
func BytesToUint32(data []byte) uint32 {
	// 占位实现
	return 0
}

func Uint32ToBytes(val uint32) []byte {
	// 占位实现
	return nil
}

// 地址转换
func PtrToUintptr(ptr interface{}) uintptr {
	// 占位实现
	return 0
}

func UintptrToPtr(addr uintptr) unsafe.Pointer {
	// 占位实现
	return nil
}

// 位操作
func SetBit(val uint64, bit int, set bool) uint64 {
	// 占位实现
	return 0
}

func GetBit(val uint64, bit int) bool {
	// 占位实现
	return false
}

// 错误处理
func WrapError(err error, msg string) error {
	// 占位实现
	return err
}

func IsTimeoutError(err error) bool {
	// 占位实现
	return false
}

// 时间工具
func GetMonotonicTime() uint64 {
	// 占位实现
	return 0
}

func TimeSinceBoot() time.Duration {
	// 占位实现
	return 0
}

// 伙伴系统主实现
package memory

import (
	"fake-kernel/internal/kal"
	"sync"
	"time"
)

// BuddySystem 伙伴系统
type BuddySystem interface {
	kal.Module

	// Allocate 分配内存
	Allocate(size uint64) (uintptr, error)

	// Free 释放内存
	Free(addr uintptr) error

	// GetTotalMemory 获取总内存
	GetTotalMemory() uint64

	// GetFreeMemory 获取空闲内存
	GetFreeMemory() uint64

	// GetUsedMemory 获取已用内存
	GetUsedMemory() uint64

	// GetFragmentation 获取碎片率
	GetFragmentation() float64
}

// BuddyAllocator 伙伴分配器
type BuddyAllocator struct {
	totalPages  uint64       // 总页数
	maxOrder    int          // 最大阶数
	freeLists   []*FreeList  // 空闲链表数组
	memoryStart uintptr      // 内存起始地址
	memorySize  uint64       // 内存大小
	bitmap      []byte       // 伙伴位图
	mu          sync.RWMutex // 并发保护
	stats       BuddyStats   // 统计信息
}

// FreeList 空闲链表
type FreeList struct {
	head  *MemoryBlock // 链表头
	tail  *MemoryBlock // 链表尾
	count int          // 块数量
}

// MemoryBlock 内存块
type MemoryBlock struct {
	addr  uintptr      // 起始地址
	size  uint64       // 大小（字节）
	order int          // 阶数
	free  bool         // 是否空闲
	prev  *MemoryBlock // 前一个块
	next  *MemoryBlock // 后一个块
}

// BuddyStats 伙伴系统统计
type BuddyStats struct {
	TotalAllocations uint64
	TotalFrees       uint64
	AllocationTime   time.Duration
	FreeTime         time.Duration
	// TODO: 添加更多统计
}

// TODO: 实现BuddySystem接口

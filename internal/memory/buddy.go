// 伙伴系统主实现
package memory

import (
	"fake-kernel/internal/kal"
	"fmt"
	"math"
	"sync"
	"time"
)

const (
	// 默认页面大小 4KB
	DEFAULT_PAGE_SIZE = 4096

	// 最大阶数
	MAX_ORDER = 10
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
	bitmap      *Bitmap      // 伙伴位图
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

// NewBuddyAllocator 创建伙伴分配器
func NewBuddyAllocator(memoryStart uintptr, memorySize uint64) *BuddyAllocator {
	// 计算总页数
	pageSize := uint64(DEFAULT_PAGE_SIZE)
	totalPages := memorySize / pageSize
	if memorySize%pageSize != 0 {
		totalPages++
	}

	// 计算最大阶数
	maxOrder := int(math.Log2(float64(totalPages)))
	if maxOrder > MAX_ORDER {
		maxOrder = MAX_ORDER
	}

	// 初始化空闲链表数组
	freeLists := make([]*FreeList, maxOrder+1)
	for i := 0; i <= maxOrder; i++ {
		freeLists[i] = &FreeList{}
	}

	// 创建位图跟踪页面分配情况
	bitmap := NewBitmap(int(totalPages))

	allocator := &BuddyAllocator{
		totalPages:  totalPages,
		maxOrder:    maxOrder,
		freeLists:   freeLists,
		memoryStart: memoryStart,
		memorySize:  memorySize,
		bitmap:      bitmap,
		stats:       BuddyStats{},
	}

	// 初始化时将整个内存空间作为一个大块加入最大阶数的空闲链表
	initialBlockSize := pageSize * (1 << uint(maxOrder))
	initialBlock := &MemoryBlock{
		addr:  memoryStart,
		size:  initialBlockSize,
		order: maxOrder,
		free:  true,
	}

	allocator.freeLists[maxOrder].AddBlock(initialBlock)

	return allocator
}

// Allocate 分配内存
func (b *BuddyAllocator) Allocate(size uint64) (uintptr, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	startTime := time.Now()
	defer func() {
		b.stats.AllocationTime += time.Since(startTime)
		b.stats.TotalAllocations++
	}()

	if size == 0 {
		return 0, fmt.Errorf("allocation size must be greater than 0")
	}

	// 计算所需阶数
	pageSize := uint64(DEFAULT_PAGE_SIZE)
	numPages := (size + pageSize - 1) / pageSize // 向上取整
	order := int(math.Ceil(math.Log2(float64(numPages))))

	if order > b.maxOrder {
		return 0, fmt.Errorf("requested size too large: %d bytes", size)
	}

	// 寻找合适的空闲块
	block := b.findFreeBlock(order)
	if block == nil {
		return 0, fmt.Errorf("insufficient memory available")
	}

	// 分割大块直到得到合适大小的块
	for block.order > order {
		block = b.splitBlock(block)
		if block == nil {
			return 0, fmt.Errorf("failed to split block")
		}
	}

	// 标记块为已使用
	block.free = false

	// 更新位图
	b.updateBitmap(block, true)

	return block.addr, nil
}

// Free 释放内存
func (b *BuddyAllocator) Free(addr uintptr) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	startTime := time.Now()
	defer func() {
		b.stats.FreeTime += time.Since(startTime)
		b.stats.TotalFrees++
	}()

	// 查找对应的内存块
	block := b.findBlockByAddress(addr)
	if block == nil {
		return fmt.Errorf("invalid address: %v", addr)
	}

	if block.free {
		return fmt.Errorf("block at address %v is already free", addr)
	}

	// 标记块为空闲
	block.free = true

	// 更新位图
	b.updateBitmap(block, false)

	// 尝试合并伙伴块
	b.coalesceBlock(block)

	return nil
}

// GetTotalMemory 获取总内存
func (b *BuddyAllocator) GetTotalMemory() uint64 {
	b.mu.RLock()
	defer b.mu.RUnlock()

	return b.memorySize
}

// GetFreeMemory 获取空闲内存
func (b *BuddyAllocator) GetFreeMemory() uint64 {
	b.mu.RLock()
	defer b.mu.RUnlock()

	var freeMemory uint64
	pageSize := uint64(DEFAULT_PAGE_SIZE)

	for order := 0; order <= b.maxOrder; order++ {
		list := b.freeLists[order]
		freeMemory += uint64(list.count) * pageSize * (1 << uint(order))
	}

	return freeMemory
}

// GetUsedMemory 获取已用内存
func (b *BuddyAllocator) GetUsedMemory() uint64 {
	b.mu.RLock()
	defer b.mu.RUnlock()

	return b.memorySize - b.GetFreeMemory()
}

// GetFragmentation 获取碎片率
func (b *BuddyAllocator) GetFragmentation() float64 {
	b.mu.RLock()
	defer b.mu.RUnlock()

	totalMemory := b.memorySize
	freeMemory := b.GetFreeMemory()

	if totalMemory == 0 {
		return 0.0
	}

	return float64(totalMemory-freeMemory) / float64(totalMemory)
}

// findFreeBlock 寻找指定阶数的空闲块
func (b *BuddyAllocator) findFreeBlock(order int) *MemoryBlock {
	// 首先在目标阶数寻找
	for i := order; i <= b.maxOrder; i++ {
		if b.freeLists[i].count > 0 {
			return b.freeLists[i].RemoveFirst()
		}
	}
	return nil
}

// splitBlock 分割内存块
func (b *BuddyAllocator) splitBlock(block *MemoryBlock) *MemoryBlock {
	if block.order <= 0 {
		return block
	}

	newOrder := block.order - 1
	pageSize := uint64(DEFAULT_PAGE_SIZE)
	newSize := pageSize * (1 << uint(newOrder))

	// 创建两个子块
	leftBlock := &MemoryBlock{
		addr:  block.addr,
		size:  newSize,
		order: newOrder,
		free:  true,
	}

	rightBlock := &MemoryBlock{
		addr:  block.addr + uintptr(newSize),
		size:  newSize,
		order: newOrder,
		free:  true,
	}

	// 将右块加入对应阶数的空闲链表
	b.freeLists[newOrder].AddBlock(rightBlock)

	// 返回左块作为分配块
	return leftBlock
}

// coalesceBlock 合并伙伴块
func (b *BuddyAllocator) coalesceBlock(block *MemoryBlock) {
	for block.order < b.maxOrder {
		// 计算伙伴块地址
		buddyAddr := b.getBuddyAddress(block)

		// 查找伙伴块
		buddyBlock := b.findBlockByAddress(buddyAddr)
		if buddyBlock == nil || !buddyBlock.free || buddyBlock.order != block.order {
			// 无法合并，将当前块加入空闲链表
			b.freeLists[block.order].AddBlock(block)
			return
		}

		// 从当前阶数的空闲链表中移除伙伴块
		b.freeLists[block.order].RemoveBlock(buddyBlock)

		// 合并成更大的块
		newOrder := block.order + 1
		pageSize := uint64(DEFAULT_PAGE_SIZE)
		newSize := pageSize * (1 << uint(newOrder))

		mergedBlock := &MemoryBlock{
			addr:  uintptr(math.Min(float64(block.addr), float64(buddyBlock.addr))),
			size:  newSize,
			order: newOrder,
			free:  true,
		}

		block = mergedBlock
	}

	// 将最终合并的块加入对应阶数的空闲链表
	b.freeLists[block.order].AddBlock(block)
}

// getBuddyAddress 计算伙伴块地址
func (b *BuddyAllocator) getBuddyAddress(block *MemoryBlock) uintptr {
	pageSize := uint64(DEFAULT_PAGE_SIZE)
	blockSize := pageSize * (1 << uint(block.order))
	return block.addr ^ uintptr(blockSize)
}

// findBlockByAddress 根据地址查找内存块
func (b *BuddyAllocator) findBlockByAddress(addr uintptr) *MemoryBlock {
	// 遍历所有阶数的空闲链表
	for order := 0; order <= b.maxOrder; order++ {
		list := b.freeLists[order]
		block := list.head

		for block != nil {
			if block.addr == addr {
				return block
			}
			block = block.next
		}
	}

	return nil
}

// updateBitmap 更新位图
func (b *BuddyAllocator) updateBitmap(block *MemoryBlock, allocated bool) {
	pageSize := uint64(DEFAULT_PAGE_SIZE)
	startPage := (uint64(block.addr) - uint64(b.memoryStart)) / pageSize
	numPages := block.size / pageSize

	for i := uint64(0); i < numPages; i++ {
		b.bitmap.SetBit(int(startPage+i), allocated)
	}
}

// AddBlock 添加块到空闲链表
func (fl *FreeList) AddBlock(block *MemoryBlock) {
	if fl.head == nil {
		fl.head = block
		fl.tail = block
		block.prev = nil
		block.next = nil
	} else {
		block.next = fl.head
		block.prev = nil
		fl.head.prev = block
		fl.head = block
	}
	fl.count++
}

// RemoveFirst 从空闲链表头部移除块
func (fl *FreeList) RemoveFirst() *MemoryBlock {
	if fl.head == nil {
		return nil
	}

	block := fl.head
	fl.RemoveBlock(block)
	return block
}

// RemoveBlock 从空闲链表中移除指定块
func (fl *FreeList) RemoveBlock(block *MemoryBlock) {
	if block.prev != nil {
		block.prev.next = block.next
	} else {
		fl.head = block.next
	}

	if block.next != nil {
		block.next.prev = block.prev
	} else {
		fl.tail = block.prev
	}

	block.prev = nil
	block.next = nil
	fl.count--
}

// Name 返回模块名称
func (b *BuddyAllocator) Name() string {
	return "buddy-allocator"
}

// Init 初始化模块
func (b *BuddyAllocator) Init() error {
	// 初始化操作
	return nil
}

// Start 启动模块
func (b *BuddyAllocator) Start() error {
	// 启动操作
	return nil
}

// Stop 停止模块
func (b *BuddyAllocator) Stop() error {
	// 停止操作
	return nil
}

// GetStatus 获取模块状态
func (b *BuddyAllocator) GetStatus() kal.ModuleStatus {
	return kal.ModuleStatus{
		Name:      b.Name(),
		IsRunning: true,
		LastError: nil,
	}
}

// SetDependency 设置依赖
func (b *BuddyAllocator) SetDependency(name string, module kal.Module) {
	// 空实现
}

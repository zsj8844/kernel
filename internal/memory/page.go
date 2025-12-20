// 页管理
package memory

import (
	"fmt"
)

// Page 页结构
type Page struct {
	PageNumber uint64    // 页号
	Size       uint64    // 页大小（字节）
	Addr       uintptr   // 起始地址
	Flags      PageFlags // 页标志
	RefCount   int       // 引用计数
}

// PageFlags 页标志
type PageFlags struct {
	Allocated bool // 是否已分配
	Kernel    bool // 是否是内核页
	Dirty     bool // 是否是脏页
	Accessed  bool // 是否被访问过
}

// PageTable 页表
type PageTable struct {
	pages      []*Page
	pageSize   uint64
	totalPages uint64
}

// NewPageTable 创建页表
func NewPageTable(totalMemory, pageSize uint64) *PageTable {
	if pageSize == 0 {
		pageSize = 4096 // 默认4KB页面大小
	}

	totalPages := totalMemory / pageSize
	if totalMemory%pageSize != 0 {
		totalPages++
	}

	pages := make([]*Page, totalPages)
	for i := uint64(0); i < totalPages; i++ {
		pages[i] = &Page{
			PageNumber: i,
			Size:       pageSize,
			Addr:       uintptr(i * pageSize),
			Flags:      PageFlags{},
			RefCount:   0,
		}
	}

	return &PageTable{
		pages:      pages,
		pageSize:   pageSize,
		totalPages: totalPages,
	}
}

// AllocatePage 分配页
func (pt *PageTable) AllocatePage() (*Page, error) {
	for _, page := range pt.pages {
		if !page.Flags.Allocated {
			page.Flags.Allocated = true
			page.RefCount = 1
			return page, nil
		}
	}
	return nil, fmt.Errorf("no free pages available")
}

// FreePage 释放页
func (pt *PageTable) FreePage(page *Page) error {
	if page.PageNumber >= pt.totalPages {
		return fmt.Errorf("invalid page number: %d", page.PageNumber)
	}

	if !page.Flags.Allocated {
		return fmt.Errorf("page %d is not allocated", page.PageNumber)
	}

	page.Flags.Allocated = false
	page.RefCount = 0
	page.Flags.Dirty = false
	page.Flags.Accessed = false

	return nil
}

// GetPage 获取指定页号的页
func (pt *PageTable) GetPage(pageNumber uint64) (*Page, error) {
	if pageNumber >= pt.totalPages {
		return nil, fmt.Errorf("page number out of range: %d", pageNumber)
	}
	return pt.pages[pageNumber], nil
}

// GetPageSize 获取页面大小
func (pt *PageTable) GetPageSize() uint64 {
	return pt.pageSize
}

// GetTotalPages 获取总页数
func (pt *PageTable) GetTotalPages() uint64 {
	return pt.totalPages
}

// GetFreePageCount 获取空闲页数
func (pt *PageTable) GetFreePageCount() uint64 {
	var count uint64
	for _, page := range pt.pages {
		if !page.Flags.Allocated {
			count++
		}
	}
	return count
}

// GetAllocatedPageCount 获取已分配页数
func (pt *PageTable) GetAllocatedPageCount() uint64 {
	return pt.totalPages - pt.GetFreePageCount()
}

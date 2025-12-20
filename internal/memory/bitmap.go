// 位图实现
package memory

import (
	"fmt"
)

// Bitmap 位图
type Bitmap struct {
	bits     []byte
	bitCount int
	byteSize int
}

// NewBitmap: 创建指定大小的位图
// SetBit: 设置特定位的值（分配/释放资源）
// GetBit: 获取特定位的当前状态
// FindFreeBit: 查找第一个空闲位
// FindFreeBits: 查找连续的空闲位（用于大块内存分配）
// NewBitmap 创建位图
func NewBitmap(bitCount int) *Bitmap {
	byteSize := (bitCount + 7) / 8 // 向上取整到最近的字节
	return &Bitmap{
		bits:     make([]byte, byteSize),
		bitCount: bitCount,
		byteSize: byteSize,
	}
}

// SetBit 设置位
func (bm *Bitmap) SetBit(index int, value bool) error {
	if index < 0 || index >= bm.bitCount {
		return fmt.Errorf("index out of range: %d", index)
	}

	byteIndex := index / 8
	bitIndex := uint(index % 8)

	if value {
		bm.bits[byteIndex] |= 1 << bitIndex // 设置位
	} else {
		bm.bits[byteIndex] &^= 1 << bitIndex // 清除位
	}

	return nil
}

// GetBit 获取位
func (bm *Bitmap) GetBit(index int) (bool, error) {
	if index < 0 || index >= bm.bitCount {
		return false, fmt.Errorf("index out of range: %d", index)
	}

	byteIndex := index / 8
	bitIndex := uint(index % 8)

	return (bm.bits[byteIndex] & (1 << bitIndex)) != 0, nil
}

// FindFreeBit 查找空闲位
func (bm *Bitmap) FindFreeBit(start int) (int, bool) {
	for i := start; i < bm.bitCount; i++ {
		if value, _ := bm.GetBit(i); !value {
			return i, true
		}
	}
	return -1, false
}

// FindFreeBits 查找连续的空闲位
func (bm *Bitmap) FindFreeBits(count int) (int, bool) {
	if count <= 0 {
		return 0, true
	}

	for i := 0; i <= bm.bitCount-count; i++ {
		found := true
		for j := 0; j < count; j++ {
			if value, _ := bm.GetBit(i + j); value {
				found = false
				break
			}
		}
		if found {
			return i, true
		}
	}
	return -1, false
}

// GetBitCount 获取位图总位数
func (bm *Bitmap) GetBitCount() int {
	return bm.bitCount
}

// GetByteSize 获取位图字节数
func (bm *Bitmap) GetByteSize() int {
	return bm.byteSize
}

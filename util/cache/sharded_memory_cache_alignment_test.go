package cache

import (
	"testing"
	"unsafe"
)

func TestAtomicInt64FieldsAreAligned(t *testing.T) {
	if offset := unsafe.Offsetof(memoryCacheShard{}.currSize); offset%8 != 0 {
		t.Errorf("memoryCacheShard.currSize offset = %d, want 8-byte alignment", offset)
	}
	if offset := unsafe.Offsetof(shardedMemoryCacheItem{}.lastUsed); offset%8 != 0 {
		t.Errorf("shardedMemoryCacheItem.lastUsed offset = %d, want 8-byte alignment", offset)
	}
	if offset := unsafe.Offsetof(GlobalBufferStats{}.MemoryUsage); offset%8 != 0 {
		t.Errorf("GlobalBufferStats.MemoryUsage offset = %d, want 8-byte alignment", offset)
	}
}

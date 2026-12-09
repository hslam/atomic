// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"testing"
	"unsafe"
)

// Keep each 64-bit atomic field at offset zero so it shares the 8-byte
// alignment of its heap-allocated struct on 32-bit systems.
var (
	_ = [1]int{}[unsafe.Offsetof(Int64{}.v)]
	_ = [1]int{}[unsafe.Offsetof(Uint64{}.v)]
	_ = [1]int{}[unsafe.Offsetof(Float64{}.v)]
	_ = [1]int{}[unsafe.Offsetof(Duration{}.v)]
	_ = [1]int{}[unsafe.Offsetof(OffsetTime{}.offset)]
)

func TestAtomicInt32(t *testing.T) {
	var v int32
	StoreInt32(&v, 1)
	if got := LoadInt32(&v); got != 1 {
		t.Fatalf("LoadInt32(&v) = %d, want 1", got)
	}
	if old := SwapInt32(&v, 2); old != 1 {
		t.Fatalf("SwapInt32(&v, 2) = %d, want 1", old)
	}
	if got := LoadInt32(&v); got != 2 {
		t.Fatalf("LoadInt32(&v) after Swap = %d, want 2", got)
	}
	if got := AddInt32(&v, 1); got != 3 {
		t.Fatalf("AddInt32(&v, 1) = %d, want 3", got)
	}
	if got := LoadInt32(&v); got != 3 {
		t.Fatalf("LoadInt32(&v) after Add = %d, want 3", got)
	}
	if !CompareAndSwapInt32(&v, 3, 4) {
		t.Fatal("CompareAndSwapInt32(&v, 3, 4) = false, want true")
	}
	if got := LoadInt32(&v); got != 4 {
		t.Fatalf("LoadInt32(&v) after successful CompareAndSwap = %d, want 4", got)
	}
	if CompareAndSwapInt32(&v, 3, 5) {
		t.Fatal("CompareAndSwapInt32(&v, 3, 5) = true, want false")
	}
	if got := LoadInt32(&v); got != 4 {
		t.Fatalf("LoadInt32(&v) after failed CompareAndSwap = %d, want 4", got)
	}
}

func TestAtomicInt64(t *testing.T) {
	var v int64
	StoreInt64(&v, 1)
	if got := LoadInt64(&v); got != 1 {
		t.Fatalf("LoadInt64(&v) = %d, want 1", got)
	}
	if old := SwapInt64(&v, 2); old != 1 {
		t.Fatalf("SwapInt64(&v, 2) = %d, want 1", old)
	}
	if got := LoadInt64(&v); got != 2 {
		t.Fatalf("LoadInt64(&v) after Swap = %d, want 2", got)
	}
	if got := AddInt64(&v, 1); got != 3 {
		t.Fatalf("AddInt64(&v, 1) = %d, want 3", got)
	}
	if got := LoadInt64(&v); got != 3 {
		t.Fatalf("LoadInt64(&v) after Add = %d, want 3", got)
	}
	if !CompareAndSwapInt64(&v, 3, 4) {
		t.Fatal("CompareAndSwapInt64(&v, 3, 4) = false, want true")
	}
	if got := LoadInt64(&v); got != 4 {
		t.Fatalf("LoadInt64(&v) after successful CompareAndSwap = %d, want 4", got)
	}
	if CompareAndSwapInt64(&v, 3, 5) {
		t.Fatal("CompareAndSwapInt64(&v, 3, 5) = true, want false")
	}
	if got := LoadInt64(&v); got != 4 {
		t.Fatalf("LoadInt64(&v) after failed CompareAndSwap = %d, want 4", got)
	}
}

func TestAtomicUint32(t *testing.T) {
	var v uint32
	StoreUint32(&v, 1)
	if got := LoadUint32(&v); got != 1 {
		t.Fatalf("LoadUint32(&v) = %d, want 1", got)
	}
	if old := SwapUint32(&v, 2); old != 1 {
		t.Fatalf("SwapUint32(&v, 2) = %d, want 1", old)
	}
	if got := LoadUint32(&v); got != 2 {
		t.Fatalf("LoadUint32(&v) after Swap = %d, want 2", got)
	}
	if got := AddUint32(&v, 1); got != 3 {
		t.Fatalf("AddUint32(&v, 1) = %d, want 3", got)
	}
	if got := LoadUint32(&v); got != 3 {
		t.Fatalf("LoadUint32(&v) after Add = %d, want 3", got)
	}
	if !CompareAndSwapUint32(&v, 3, 4) {
		t.Fatal("CompareAndSwapUint32(&v, 3, 4) = false, want true")
	}
	if got := LoadUint32(&v); got != 4 {
		t.Fatalf("LoadUint32(&v) after successful CompareAndSwap = %d, want 4", got)
	}
	if CompareAndSwapUint32(&v, 3, 5) {
		t.Fatal("CompareAndSwapUint32(&v, 3, 5) = true, want false")
	}
	if got := LoadUint32(&v); got != 4 {
		t.Fatalf("LoadUint32(&v) after failed CompareAndSwap = %d, want 4", got)
	}
}

func TestAtomicUint64(t *testing.T) {
	var v uint64
	StoreUint64(&v, 1)
	if got := LoadUint64(&v); got != 1 {
		t.Fatalf("LoadUint64(&v) = %d, want 1", got)
	}
	if old := SwapUint64(&v, 2); old != 1 {
		t.Fatalf("SwapUint64(&v, 2) = %d, want 1", old)
	}
	if got := LoadUint64(&v); got != 2 {
		t.Fatalf("LoadUint64(&v) after Swap = %d, want 2", got)
	}
	if got := AddUint64(&v, 1); got != 3 {
		t.Fatalf("AddUint64(&v, 1) = %d, want 3", got)
	}
	if got := LoadUint64(&v); got != 3 {
		t.Fatalf("LoadUint64(&v) after Add = %d, want 3", got)
	}
	if !CompareAndSwapUint64(&v, 3, 4) {
		t.Fatal("CompareAndSwapUint64(&v, 3, 4) = false, want true")
	}
	if got := LoadUint64(&v); got != 4 {
		t.Fatalf("LoadUint64(&v) after successful CompareAndSwap = %d, want 4", got)
	}
	if CompareAndSwapUint64(&v, 3, 5) {
		t.Fatal("CompareAndSwapUint64(&v, 3, 5) = true, want false")
	}
	if got := LoadUint64(&v); got != 4 {
		t.Fatalf("LoadUint64(&v) after failed CompareAndSwap = %d, want 4", got)
	}
}

func TestAtomicUintptr(t *testing.T) {
	var v uintptr
	StoreUintptr(&v, 1)
	if got := LoadUintptr(&v); got != 1 {
		t.Fatalf("LoadUintptr(&v) = %d, want 1", got)
	}
	if old := SwapUintptr(&v, 2); old != 1 {
		t.Fatalf("SwapUintptr(&v, 2) = %d, want 1", old)
	}
	if got := LoadUintptr(&v); got != 2 {
		t.Fatalf("LoadUintptr(&v) after Swap = %d, want 2", got)
	}
	if got := AddUintptr(&v, 1); got != 3 {
		t.Fatalf("AddUintptr(&v, 1) = %d, want 3", got)
	}
	if got := LoadUintptr(&v); got != 3 {
		t.Fatalf("LoadUintptr(&v) after Add = %d, want 3", got)
	}
	if !CompareAndSwapUintptr(&v, 3, 4) {
		t.Fatal("CompareAndSwapUintptr(&v, 3, 4) = false, want true")
	}
	if got := LoadUintptr(&v); got != 4 {
		t.Fatalf("LoadUintptr(&v) after successful CompareAndSwap = %d, want 4", got)
	}
	if CompareAndSwapUintptr(&v, 3, 5) {
		t.Fatal("CompareAndSwapUintptr(&v, 3, 5) = true, want false")
	}
	if got := LoadUintptr(&v); got != 4 {
		t.Fatalf("LoadUintptr(&v) after failed CompareAndSwap = %d, want 4", got)
	}
}

func TestAtomicPointer(t *testing.T) {
	var v string
	var vp = unsafe.Pointer(&v)
	var v1 = "Hello World"
	var vp1 = unsafe.Pointer(&v1)
	StorePointer(&vp, vp1)
	if got := LoadPointer(&vp); got != vp1 {
		t.Fatalf("LoadPointer(&vp) = %p, want %p", got, vp1)
	}
	var v2 = "Foo"
	var vp2 = unsafe.Pointer(&v2)
	if old := SwapPointer(&vp, vp2); old != vp1 {
		t.Fatalf("SwapPointer(&vp, vp2) = %p, want %p", old, vp1)
	}
	if got := LoadPointer(&vp); got != vp2 {
		t.Fatalf("LoadPointer(&vp) after Swap = %p, want %p", got, vp2)
	}
	var v3 = "Bar"
	var vp3 = unsafe.Pointer(&v3)
	if !CompareAndSwapPointer(&vp, vp2, vp3) {
		t.Fatal("CompareAndSwapPointer(&vp, vp2, vp3) = false, want true")
	}
	if got := LoadPointer(&vp); got != vp3 {
		t.Fatalf("LoadPointer(&vp) after successful CompareAndSwap = %p, want %p", got, vp3)
	}
	if CompareAndSwapPointer(&vp, vp2, vp1) {
		t.Fatal("CompareAndSwapPointer(&vp, vp2, vp1) = true, want false")
	}
	if got := LoadPointer(&vp); got != vp3 {
		t.Fatalf("LoadPointer(&vp) after failed CompareAndSwap = %p, want %p", got, vp3)
	}
}

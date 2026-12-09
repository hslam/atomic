// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"testing"
	"unsafe"
)

func TestPointer(t *testing.T) {
	var v string
	var vp = unsafe.Pointer(&v)
	var addr = NewPointer(vp)
	var v1 = "Hello World"
	var vp1 = unsafe.Pointer(&v1)
	addr.Store(vp1)
	if got := addr.Load(); got != vp1 {
		t.Fatalf("Load() = %p, want %p", got, vp1)
	}
	var v2 = "Foo"
	var vp2 = unsafe.Pointer(&v2)
	if old := addr.Swap(vp2); old != vp1 {
		t.Fatalf("Swap(vp2) = %p, want %p", old, vp1)
	}
	if got := addr.Load(); got != vp2 {
		t.Fatalf("Load() after Swap = %p, want %p", got, vp2)
	}
	var v3 = "Bar"
	var vp3 = unsafe.Pointer(&v3)
	if !addr.CompareAndSwap(vp2, vp3) {
		t.Fatal("CompareAndSwap(vp2, vp3) = false, want true")
	}
	if got := addr.Load(); got != vp3 {
		t.Fatalf("Load() after successful CompareAndSwap = %p, want %p", got, vp3)
	}
	if addr.CompareAndSwap(vp2, vp1) {
		t.Fatal("CompareAndSwap(vp2, vp1) = true, want false")
	}
	if got := addr.Load(); got != vp3 {
		t.Fatalf("Load() after failed CompareAndSwap = %p, want %p", got, vp3)
	}
}

func BenchmarkSwapPointer(b *testing.B) {
	var v string
	var vp = unsafe.Pointer(&v)
	var addr = NewPointer(vp)
	var v1 = "Hello World"
	var vp1 = unsafe.Pointer(&v1)
	for i := 0; i < b.N; i++ {
		addr.Swap(vp1)
	}
}

func BenchmarkCompareAndSwapPointer(b *testing.B) {
	var v string
	var vp = unsafe.Pointer(&v)
	var addr = NewPointer(vp)
	var v1 = "Hello World"
	var vp1 = unsafe.Pointer(&v1)
	for i := 0; i < b.N; i++ {
		addr.CompareAndSwap(vp, vp1)
	}
}

func BenchmarkStorePointer(b *testing.B) {
	var v string
	var vp = unsafe.Pointer(&v)
	var addr = NewPointer(vp)
	var v1 = "Hello World"
	var vp1 = unsafe.Pointer(&v1)
	for i := 0; i < b.N; i++ {
		addr.Store(vp1)
	}
}

func BenchmarkLoadPointer(b *testing.B) {
	var v string
	var vp = unsafe.Pointer(&v)
	var addr = NewPointer(vp)
	for i := 0; i < b.N; i++ {
		addr.Load()
	}
}

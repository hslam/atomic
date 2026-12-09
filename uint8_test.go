// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"sync"
	"testing"
)

func TestUint8(t *testing.T) {
	addr := NewUint8(1)
	if addr.Load() != 1 {
		t.Error(addr.Load())
	}
	addr.Store(2)
	if addr.Load() != 2 {
		t.Error(addr.Load())
	}
	var delta = uint8(2)
	if addr.Add(delta) != 4 {
		t.Error(addr.Load())
	}
	if addr.Load() != 4 {
		t.Error(addr.Load())
	}
	var new = uint8(5)
	if addr.Swap(new) != 4 {
		t.Error(addr.Load())
	}
	var old = new
	new = 6
	if !addr.CompareAndSwap(old, new) {
		t.Error(addr.Load())
	}
	if addr.CompareAndSwap(old, new) {
		t.Error(addr.Load())
	}
}

func TestAddUint8(t *testing.T) {
	const workers = 64
	var addr Uint8
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			addr.Add(1)
		}()
	}
	wg.Wait()
	if got := addr.Load(); got != workers {
		t.Errorf("Load after concurrent Add = %d, want %d", got, workers)
	}
}

func TestAddUint8Wrap(t *testing.T) {
	const min, max = 0, 255
	addr := NewUint8(max)
	if got := addr.Add(1); got != min {
		t.Fatalf("Add(1) = %d, want %d", got, min)
	}
	if got := addr.Load(); got != min {
		t.Fatalf("Load after wrap = %d, want %d", got, min)
	}
	if !addr.CompareAndSwap(min, max) {
		t.Fatal("CompareAndSwap failed after wrap")
	}
	if got := addr.Swap(0); got != max {
		t.Errorf("Swap(0) = %d, want %d", got, max)
	}

	addr.Store(100)
	if got := addr.Add(200); got != 44 {
		t.Fatalf("100 + 200 = %d, want 44", got)
	}
	if got := addr.Load(); got != 44 {
		t.Errorf("Load after Add(200) = %d, want 44", got)
	}
}

func TestCompareAndSwapUint8(t *testing.T) {
	addr := NewUint8(1)
	var wg sync.WaitGroup
	for i := 0; i < 8192; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			addr.CompareAndSwap(1, 2)
		}()
	}
	wg.Wait()
}

func TestSwapUint8(t *testing.T) {
	addr := NewUint8(1)
	var wg sync.WaitGroup
	for i := 0; i < 8192; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			addr.Swap(1)
		}()
	}
	wg.Wait()
}

func BenchmarkSwapUint8(b *testing.B) {
	addr := NewUint8(1)
	for i := 0; i < b.N; i++ {
		addr.Swap(1)
	}
}

func BenchmarkCompareAndSwapUint8(b *testing.B) {
	addr := NewUint8(1)
	for i := 0; i < b.N; i++ {
		addr.CompareAndSwap(1, 2)
	}
}

func BenchmarkAddUint8(b *testing.B) {
	addr := NewUint8(1)
	for i := 0; i < b.N; i++ {
		addr.Add(1)
	}
}

func BenchmarkAddUint8Parallel(b *testing.B) {
	var value Uint8
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			value.Add(1)
		}
	})
}

func BenchmarkStoreUint8(b *testing.B) {
	addr := NewUint8(1)
	for i := 0; i < b.N; i++ {
		addr.Store(1)
	}
}

func BenchmarkLoadUint8(b *testing.B) {
	addr := NewUint8(1)
	for i := 0; i < b.N; i++ {
		addr.Load()
	}
}

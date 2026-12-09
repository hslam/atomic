// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"sync"
	"testing"
)

func TestUint16(t *testing.T) {
	addr := NewUint16(1)
	if addr.Load() != 1 {
		t.Error(addr.Load())
	}
	addr.Store(2)
	if addr.Load() != 2 {
		t.Error(addr.Load())
	}
	var delta = uint16(2)
	if addr.Add(delta) != 4 {
		t.Error(addr.Load())
	}
	if addr.Load() != 4 {
		t.Error(addr.Load())
	}
	var new = uint16(5)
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

func TestAddUint16(t *testing.T) {
	const workers = 64
	var addr Uint16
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

func TestAddUint16Wrap(t *testing.T) {
	const min, max = 0, 65535
	addr := NewUint16(max)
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

	addr.Store(50000)
	if got := addr.Add(40000); got != 24464 {
		t.Fatalf("50000 + 40000 = %d, want 24464", got)
	}
	if got := addr.Load(); got != 24464 {
		t.Errorf("Load after Add(40000) = %d, want 24464", got)
	}
}

func TestCompareAndSwapUint16(t *testing.T) {
	addr := NewUint16(1)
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

func TestSwapUint16(t *testing.T) {
	addr := NewUint16(1)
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

func BenchmarkSwapUint16(b *testing.B) {
	addr := NewUint16(1)
	for i := 0; i < b.N; i++ {
		addr.Swap(1)
	}
}

func BenchmarkCompareAndSwapUint16(b *testing.B) {
	addr := NewUint16(1)
	for i := 0; i < b.N; i++ {
		addr.CompareAndSwap(1, 2)
	}
}

func BenchmarkAddUint16(b *testing.B) {
	addr := NewUint16(1)
	for i := 0; i < b.N; i++ {
		addr.Add(1)
	}
}

func BenchmarkAddUint16Parallel(b *testing.B) {
	var value Uint16
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			value.Add(1)
		}
	})
}

func BenchmarkStoreUint16(b *testing.B) {
	addr := NewUint16(1)
	for i := 0; i < b.N; i++ {
		addr.Store(1)
	}
}

func BenchmarkLoadUint16(b *testing.B) {
	addr := NewUint16(1)
	for i := 0; i < b.N; i++ {
		addr.Load()
	}
}

// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"sync"
	"testing"
)

func TestInt16(t *testing.T) {
	addr := NewInt16(1)
	if addr.Load() != 1 {
		t.Error(addr.Load())
	}
	addr.Store(2)
	if addr.Load() != 2 {
		t.Error(addr.Load())
	}
	var delta = int16(2)
	if addr.Add(delta) != 4 {
		t.Error(addr.Load())
	}
	if addr.Load() != 4 {
		t.Error(addr.Load())
	}
	var new = int16(5)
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

func TestAddInt16(t *testing.T) {
	const workers = 64
	var addr Int16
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

func TestAddInt16Wrap(t *testing.T) {
	const min, max = -32768, 32767
	addr := NewInt16(max)
	if got := addr.Add(1); got != min {
		t.Fatalf("Add(1) = %d, want %d", got, min)
	}
	if got := addr.Load(); got != min {
		t.Fatalf("Load after wrap = %d, want %d", got, min)
	}
	if !addr.CompareAndSwap(min, min+1) {
		t.Fatal("CompareAndSwap failed after wrap")
	}
	if got := addr.Add(-2); got != max {
		t.Fatalf("Add(-2) = %d, want %d", got, max)
	}
	if got := addr.Swap(0); got != max {
		t.Errorf("Swap(0) = %d, want %d", got, max)
	}

	addr.Store(-30000)
	if got := addr.Add(-20000); got != 15536 {
		t.Fatalf("-30000 - 20000 = %d, want 15536", got)
	}
	if got := addr.Load(); got != 15536 {
		t.Errorf("Load after Add(-20000) = %d, want 15536", got)
	}
}

func TestCompareAndSwapInt16(t *testing.T) {
	addr := NewInt16(1)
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

func TestSwapInt16(t *testing.T) {
	addr := NewInt16(1)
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

func BenchmarkSwapInt16(b *testing.B) {
	addr := NewInt16(1)
	for i := 0; i < b.N; i++ {
		addr.Swap(1)
	}
}

func BenchmarkCompareAndSwapInt16(b *testing.B) {
	addr := NewInt16(1)
	for i := 0; i < b.N; i++ {
		addr.CompareAndSwap(1, 2)
	}
}

func BenchmarkAddInt16(b *testing.B) {
	addr := NewInt16(1)
	for i := 0; i < b.N; i++ {
		addr.Add(1)
	}
}

func BenchmarkAddInt16Parallel(b *testing.B) {
	var value Int16
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			value.Add(1)
		}
	})
}

func BenchmarkStoreInt16(b *testing.B) {
	addr := NewInt16(1)
	for i := 0; i < b.N; i++ {
		addr.Store(1)
	}
}

func BenchmarkLoadInt16(b *testing.B) {
	addr := NewInt16(1)
	for i := 0; i < b.N; i++ {
		addr.Load()
	}
}

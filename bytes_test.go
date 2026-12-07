// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"sync"
	"testing"
)

func TestBytesEqual(t *testing.T) {
	var a = []byte{1, 2, 3}
	var b = []byte{1, 2, 3}
	if !bytesEqual(a, b) {
		t.Error("fail")
	}
}

func TestBytes(t *testing.T) {
	var val = []byte{1, 2, 3}
	addr := NewBytes(val)
	if !bytesEqual(addr.Load(), val) {
		t.Error(addr.Load())
	}
	addr.Store(val[:2])
	if !bytesEqual(addr.Load(), val[:2]) {
		t.Error(addr.Load())
	}
	var delta = val[2:]
	if !bytesEqual(addr.Add(delta), val) {
		t.Error(addr.Load())
	}
	if !bytesEqual(addr.Load(), val) {
		t.Error(addr.Load())
	}
	var new = []byte{4, 5, 6}
	if !bytesEqual(addr.Swap(new), val) {
		t.Error(addr.Load())
	}
	var old = new
	new = []byte{7, 8, 9}
	if !addr.CompareAndSwap(old, new) {
		t.Error(addr.Load())
	}
	if addr.CompareAndSwap(old, new) {
		t.Error(addr.Load())
	}

	addr = &Bytes{}
	if addr.Load() != nil || !bytesEqual(addr.Load(), []byte{}) {
		t.Error(addr.Load())
	}
}

func TestAddBytes(t *testing.T) {
	addr := NewBytes(nil)
	var wg sync.WaitGroup
	for i := 0; i < 8192; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			addr.Add(nil)
		}()
	}
	wg.Wait()
}

func TestAddBytesWithSharedBackingArray(t *testing.T) {
	shared := make([]byte, 1, 2)
	shared[0] = 'a'
	first := NewBytes(shared)
	second := NewBytes(shared)

	first.Add([]byte{'b'})
	second.Add([]byte{'c'})

	if got := string(first.Load()); got != "ab" {
		t.Errorf("first.Load() = %q, want %q", got, "ab")
	}
	if got := string(second.Load()); got != "ac" {
		t.Errorf("second.Load() = %q, want %q", got, "ac")
	}
}

func TestAddBytesConcurrentContent(t *testing.T) {
	const workers, adds = 8, 2000
	addr := NewBytes(nil)
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(b byte) {
			defer wg.Done()
			<-start
			for j := 0; j < adds; j++ {
				addr.Add([]byte{b})
			}
		}(byte(i))
	}
	close(start)
	wg.Wait()

	got := addr.Load()
	if len(got) != workers*adds {
		t.Fatalf("got %d bytes, want %d", len(got), workers*adds)
	}
	var counts [256]int
	for _, b := range got {
		counts[b]++
	}
	for i := 0; i < workers; i++ {
		if counts[i] != adds {
			t.Errorf("byte %d occurred %d times, want %d", i, counts[i], adds)
		}
	}
}

func TestCompareAndSwapBytes(t *testing.T) {
	addr := NewBytes(nil)
	var wg sync.WaitGroup
	for i := 0; i < 8192; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			addr.CompareAndSwap(nil, nil)
		}()
	}
	wg.Wait()
}

func TestSwapBytes(t *testing.T) {
	addr := NewBytes(nil)
	var wg sync.WaitGroup
	for i := 0; i < 8192; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			addr.Swap(nil)
		}()
	}
	wg.Wait()
}

func BenchmarkSwapBytes(b *testing.B) {
	addr := NewBytes(nil)
	for i := 0; i < b.N; i++ {
		addr.Swap(nil)
	}
}

func BenchmarkCompareAndSwapBytes(b *testing.B) {
	addr := NewBytes(nil)
	for i := 0; i < b.N; i++ {
		addr.CompareAndSwap(nil, nil)
	}
}

func BenchmarkAddBytes(b *testing.B) {
	addr := NewBytes(nil)
	for i := 0; i < b.N; i++ {
		addr.Add(nil)
	}
}

func BenchmarkStoreBytes(b *testing.B) {
	addr := NewBytes(nil)
	for i := 0; i < b.N; i++ {
		addr.Store(nil)
	}
}

func BenchmarkLoadBytes(b *testing.B) {
	addr := NewBytes(nil)
	for i := 0; i < b.N; i++ {
		addr.Load()
	}
}

// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"bytes"
	"sync"
	"sync/atomic"
	"testing"
	"time"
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

	addr = NewBytes(nil)
	if addr.Load() != nil || !bytesEqual(addr.Load(), []byte{}) {
		t.Error(addr.Load())
	}
}

func TestBytesNilAndEmpty(t *testing.T) {
	empty := []byte{}
	addr := NewBytes(empty)
	if got := addr.Load(); got == nil || len(got) != 0 {
		t.Fatalf("NewBytes(empty).Load() = %#v, want []byte{}", got)
	}
	if got := NewBytes(nil).Load(); got != nil {
		t.Fatalf("NewBytes(nil).Load() = %#v, want nil", got)
	}

	addr.Store(nil)
	if got := addr.Load(); got != nil {
		t.Fatalf("Load() after Store(nil) = %#v, want nil", got)
	}
	addr.Store(empty)
	if got := addr.Swap(nil); got == nil || len(got) != 0 {
		t.Fatalf("Swap(nil) after Store(empty) = %#v, want []byte{}", got)
	}
	if got := addr.Swap(empty); got != nil {
		t.Fatalf("Swap(empty) after Swap(nil) = %#v, want nil", got)
	}
	if got := addr.Load(); got == nil || len(got) != 0 {
		t.Fatalf("Load() after Swap(empty) = %#v, want []byte{}", got)
	}
}

func TestBytesZeroValue(t *testing.T) {
	var addr Bytes
	if got := addr.Load(); got != nil {
		t.Fatalf("Load before the first Add returned %#v, want nil", got)
	}
	if got := addr.Add([]byte("ab")); string(got) != "ab" {
		t.Fatalf("Add returned %q, want ab", got)
	}
	if got := addr.Load(); string(got) != "ab" {
		t.Errorf("Load after Add returned %q, want ab", got)
	}
}

func TestBytesWithNilInitialValue(t *testing.T) {
	added := NewBytes(nil)
	if got := added.Add(nil); got != nil {
		t.Fatalf("Add(nil) returned %#v, want nil", got)
	}
	if got := added.Add([]byte("ab")); string(got) != "ab" || string(added.Load()) != "ab" {
		t.Fatalf("Add returned %q, stored %q, want ab", got, added.Load())
	}

	swapped := NewBytes(nil)
	if got := swapped.Swap([]byte("ab")); got != nil || string(swapped.Load()) != "ab" {
		t.Fatalf("Swap returned %#v, stored %q, want nil and ab", got, swapped.Load())
	}

	compared := NewBytes(nil)
	if compared.CompareAndSwap([]byte("ab"), nil) {
		t.Fatal("CompareAndSwap matched a non-empty slice when the stored slice was nil")
	}
	if !compared.CompareAndSwap([]byte{}, []byte("ab")) || string(compared.Load()) != "ab" {
		t.Fatalf("CompareAndSwap with an empty slice stored %q, want ab", compared.Load())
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

func TestBytesAddAndSwapReturnCapacity(t *testing.T) {
	addr := NewBytes(nil)
	addr.storeState(&bytesState{data: make([]byte, 2, 8), owned: true})

	added := addr.Add([]byte{'c'})
	if len(added) != 3 || cap(added) != 3 {
		t.Errorf("Add returned len %d, cap %d, want 3 for both", len(added), cap(added))
	}
	old := addr.Swap(nil)
	if len(old) != 3 || cap(old) != 3 {
		t.Errorf("Swap returned len %d, cap %d, want 3 for both", len(old), cap(old))
	}
}

func TestAddBytesWhileTailIsClaimed(t *testing.T) {
	addr := NewBytes(nil)
	data := make([]byte, 2, 8)
	copy(data, "ab")
	old := &bytesState{data: data, owned: true}
	addr.storeState(old)
	snapshot := addr.Load()
	if cap(snapshot) != len(snapshot) {
		t.Fatalf("Load exposed spare capacity: len %d, cap %d", len(snapshot), cap(snapshot))
	}

	// Pause a writer after it has claimed the tail, before it publishes the result.
	pending := old.extend([]byte("x"))
	if &pending.data[0] != &data[0] {
		t.Fatal("the first writer did not reuse the private tail")
	}
	done := make(chan []byte, 1)
	go func() {
		addr.Add(nil)
		done <- addr.Add([]byte("c"))
	}()
	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()
	var added []byte
	select {
	case added = <-done:
	case <-timeout.C:
		atomic.StoreUint32(&old.claimed, 0)
		t.Fatal("Add waited for the writer that claimed the tail")
	}

	// The paused writer can still write into its own unpublished tail.
	pending.data[2] = 'y'
	if addr.compareAndSwapState(old, pending) {
		t.Fatal("the paused writer replaced a newer result")
	}
	if got := string(added); got != "abc" {
		t.Errorf("Add returned %q, want abc", got)
	}
	if got := string(addr.Load()); got != "abc" {
		t.Errorf("stored value = %q, want abc", got)
	}
	if got := string(snapshot); got != "ab" {
		t.Errorf("earlier Load = %q, want ab", got)
	}
}

func TestAddBytesAfterReplacingWithPrefix(t *testing.T) {
	for _, method := range []string{"Store", "Swap", "CompareAndSwap"} {
		t.Run(method, func(t *testing.T) {
			addr := NewBytes(nil)
			full := addr.Add([]byte("abc"))
			if cap(full) != len(full) {
				t.Fatalf("Add exposed spare capacity: len %d, cap %d", len(full), cap(full))
			}
			prefix := full[:1]
			switch method {
			case "Store":
				addr.Store(prefix)
			case "Swap":
				addr.Swap(prefix)
			case "CompareAndSwap":
				if !addr.CompareAndSwap(full, prefix) {
					t.Fatal("CompareAndSwap failed to store the prefix")
				}
			}
			loaded := addr.Load()
			if len(loaded) != 1 || cap(loaded) != 1 {
				t.Errorf("Load returned len %d, cap %d, want 1 for both", len(loaded), cap(loaded))
			}
			if got := string(append(loaded, 'x')); got != "ax" {
				t.Errorf("appending to the loaded prefix gave %q, want ax", got)
			}
			if got := string(addr.Add([]byte("z"))); got != "az" {
				t.Errorf("Add returned %q, want az", got)
			}
			if got := string(full); got != "abc" {
				t.Errorf("earlier Add returned %q, want abc", got)
			}
		})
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

func TestBytesCompareAndSwapSingleWinner(t *testing.T) {
	const writers = 8
	for round := 1; round <= 2000; round++ {
		addr := NewBytes([]byte{0})
		old := []byte{0}
		start := make(chan struct{})
		winners := make(chan []byte, writers)
		var wg sync.WaitGroup
		wg.Add(writers)
		for i := 1; i <= writers; i++ {
			go func(next []byte) {
				defer wg.Done()
				<-start
				if addr.CompareAndSwap(old, next) {
					winners <- next
				}
			}([]byte{byte(i)})
		}
		close(start)
		wg.Wait()

		if n := len(winners); n != 1 {
			t.Fatalf("round %d: got %d successful swaps, want 1", round, n)
		}
		winner := <-winners
		if got := addr.Load(); !bytes.Equal(got, winner) {
			t.Fatalf("round %d: Load() = %v, winning CompareAndSwap wrote %v", round, got, winner)
		}
	}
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

func BenchmarkAddBytesNonEmpty(b *testing.B) {
	for _, tc := range []struct {
		name    string
		initial int
		delta   int
	}{
		{"16B+1B", 16, 1},
		{"4KiB+32B", 4096, 32},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.StopTimer()
			initial := make([]byte, tc.initial)
			delta := make([]byte, tc.delta)
			var batch [256]*Bytes
			b.ReportAllocs()
			b.ResetTimer()
			for done := 0; done < b.N; {
				n := b.N - done
				if n > len(batch) {
					n = len(batch)
				}
				// Every timed Add starts with the same slice length.
				for i := range batch[:n] {
					batch[i] = NewBytes(initial)
				}
				b.StartTimer()
				for _, addr := range batch[:n] {
					addr.Add(delta)
				}
				b.StopTimer()
				done += n
			}
		})
	}
}

// Each iteration appends 512 chunks of 32 bytes to one initially empty Bytes.
func BenchmarkAddBytes512x32B(b *testing.B) {
	delta := make([]byte, 32)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		addr := NewBytes(nil)
		for j := 0; j < 512; j++ {
			addr.Add(delta)
		}
	}
}

// Each iteration has eight goroutines append 64 chunks of 32 bytes to one Bytes.
// The goroutine count is fixed, so compare runs at the same -cpu setting and
// the same number of available cores.
func BenchmarkAddBytesContended(b *testing.B) {
	for _, initial := range []struct {
		name string
		size int
	}{{"empty", 0}, {"64KiB", 64 << 10}} {
		initial := initial
		b.Run(initial.name, func(b *testing.B) {
			delta := make([]byte, 32)
			base := make([]byte, initial.size)
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				addr := NewBytes(base[:initial.size:initial.size])
				var wg sync.WaitGroup
				wg.Add(8)
				for g := 0; g < 8; g++ {
					go func() {
						defer wg.Done()
						for j := 0; j < 64; j++ {
							addr.Add(delta)
						}
					}()
				}
				wg.Wait()
				if len(addr.Load()) != initial.size+8*64*len(delta) {
					b.Fatal("lost bytes")
				}
			}
		})
	}
}

func BenchmarkStoreBytes(b *testing.B) {
	addr := NewBytes(nil)
	for i := 0; i < b.N; i++ {
		addr.Store(nil)
	}
}

func BenchmarkLoadBytes(b *testing.B) {
	addr := NewBytes([]byte("atomic"))
	var sum int
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sum += int(addr.Load()[0])
	}
	if sum != b.N*'a' {
		b.Fatal("unexpected byte in loaded value")
	}
}

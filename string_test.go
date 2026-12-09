// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"strings"
	"sync"
	"testing"
)

func TestString(t *testing.T) {
	var val = "Hello World"
	addr := NewString(val)
	if addr.Load() != val {
		t.Error(addr.Load())
	}
	addr.Store(val[:5])
	if addr.Load() != val[:5] {
		t.Error(addr.Load())
	}
	var delta = val[5:]
	if addr.Add(delta) != val {
		t.Error(addr.Load())
	}
	if addr.Load() != val {
		t.Error(addr.Load())
	}
	var new = "Foo"
	if addr.Swap(new) != val {
		t.Error(addr.Load())
	}
	var old = new
	new = "Bar"
	if !addr.CompareAndSwap(old, new) {
		t.Error(addr.Load())
	}
	if addr.CompareAndSwap(old, new) {
		t.Error(addr.Load())
	}
}

func TestCompareAndSwapEmptyString(t *testing.T) {
	addr := NewString("")
	if got := addr.Load(); got != "" {
		t.Fatalf("Load returned %q, want an empty string", got)
	}
	if addr.CompareAndSwap("old", "new") {
		t.Fatal("CompareAndSwap matched a non-empty string when the stored string was empty")
	}
	if !addr.CompareAndSwap("", "new") {
		t.Fatal("CompareAndSwap failed to replace the empty string")
	}
	if got := addr.Load(); got != "new" {
		t.Fatalf("Load after CompareAndSwap returned %q, want new", got)
	}
	addr.Store("")
	if !addr.CompareAndSwap("", "new") {
		t.Error("CompareAndSwap failed after storing an empty string")
	}
}

func TestAddStringAfterStoringLiteral(t *testing.T) {
	addr := NewString("")
	addr.Store("tea")
	before := addr.Load()
	if got := addr.Add("cup"); got != "teacup" {
		t.Fatalf("Add returned %q, want teacup", got)
	}
	if got := addr.Load(); got != "teacup" {
		t.Errorf("Load returned %q, want teacup", got)
	}
	if before != "tea" {
		t.Errorf("earlier Load changed to %q, want tea", before)
	}
}

func TestAddStringAfterStoringEmptyPrefix(t *testing.T) {
	const delta = "cup"
	addr := NewString("tea")
	s := addr.Load()
	addr.Store(s[:0])
	if got := addr.Add(delta); got != delta {
		t.Errorf("Add returned %q, want %q", got, delta)
	}
	if got := addr.Load(); got != delta {
		t.Errorf("Load returned %q, want %q", got, delta)
	}
}

func TestAddStringAfterReplacingWithPrefix(t *testing.T) {
	const full = "a\x00\xffbc"
	for _, method := range []string{"Store", "Swap", "CompareAndSwap"} {
		t.Run(method, func(t *testing.T) {
			addr := NewString("")
			addr.Add(full[:2])
			added := addr.Add(full[2:])
			loaded := addr.Load()
			if added != full || loaded != full {
				t.Fatalf("Add returned %q and Load returned %q, want %q", added, loaded, full)
			}
			prefix := added[:2]
			var swapped string
			switch method {
			case "Store":
				addr.Store(prefix)
			case "Swap":
				swapped = addr.Swap(prefix)
			case "CompareAndSwap":
				if !addr.CompareAndSwap(full, prefix) {
					t.Fatal("CompareAndSwap failed to store the prefix")
				}
			}
			if got := addr.Add("x"); got != "a\x00x" {
				t.Errorf("Add returned %q, want %q", got, "a\x00x")
			}
			if added != full || loaded != full {
				t.Errorf("earlier Add and Load results are %q and %q, want %q", added, loaded, full)
			}
			if method == "Swap" && swapped != full {
				t.Errorf("earlier Swap result is %q, want %q", swapped, full)
			}
		})
	}
}

func TestAddString(t *testing.T) {
	addr := NewString("")
	var wg sync.WaitGroup
	for i := 0; i < 8192; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			addr.Add("")
		}()
	}
	wg.Wait()
}

func TestAddStringConcurrentContent(t *testing.T) {
	const markers = "abcdefgh"
	const adds = 2000
	addr := NewString("")
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(len(markers))
	for _, marker := range markers {
		go func(s string) {
			defer wg.Done()
			<-start
			for i := 0; i < adds; i++ {
				addr.Add(s)
			}
		}(string(marker))
	}
	close(start)
	wg.Wait()

	got := addr.Load()
	if want := len(markers) * adds; len(got) != want {
		t.Fatalf("got %d bytes, want %d", len(got), want)
	}
	for _, marker := range markers {
		if n := strings.Count(got, string(marker)); n != adds {
			t.Errorf("%q occurred %d times, want %d", marker, n, adds)
		}
	}
}

func TestCompareAndSwapString(t *testing.T) {
	addr := NewString("")
	var wg sync.WaitGroup
	for i := 0; i < 8192; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			addr.CompareAndSwap("", "")
		}()
	}
	wg.Wait()
}

func TestSwapString(t *testing.T) {
	addr := NewString("")
	var wg sync.WaitGroup
	for i := 0; i < 8192; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			addr.Swap("")
		}()
	}
	wg.Wait()
}

func BenchmarkSwapString(b *testing.B) {
	addr := NewString("")
	for i := 0; i < b.N; i++ {
		addr.Swap("")
	}
}

func BenchmarkCompareAndSwapString(b *testing.B) {
	addr := NewString("")
	for i := 0; i < b.N; i++ {
		addr.CompareAndSwap("", "")
	}
}

func BenchmarkAddString(b *testing.B) {
	addr := NewString("")
	for i := 0; i < b.N; i++ {
		addr.Add("")
	}
}

var benchmarkStringResult string

// Each iteration creates an empty String and appends 512 chunks of 32 bytes.
func BenchmarkAddString512x32B(b *testing.B) {
	const delta = "0123456789abcdef0123456789abcdef"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		addr := NewString("")
		for j := 0; j < 512; j++ {
			benchmarkStringResult = addr.Add(delta)
		}
	}
}

// Each iteration has eight goroutines append 64 chunks of 32 bytes to one String.
// The goroutine count is fixed, so compare runs at the same -cpu setting and
// the same number of available cores.
func BenchmarkAddStringContended(b *testing.B) {
	const delta = "0123456789abcdef0123456789abcdef"
	for _, initial := range []struct {
		name string
		size int
	}{{"empty", 0}, {"64KiB", 64 << 10}} {
		initial := initial
		b.Run(initial.name, func(b *testing.B) {
			base := strings.Repeat("a", initial.size)
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				addr := NewString(base)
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

func BenchmarkStoreString(b *testing.B) {
	addr := NewString("")
	for i := 0; i < b.N; i++ {
		addr.Store("")
	}
}

func BenchmarkLoadString(b *testing.B) {
	addr := NewString("atomic")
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

// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"sync"
	"testing"
	"unsafe"
)

// TestValueLayout checks the layout assumptions behind Value.compareAndSwap:
// sync/atomic.Value and interface{} are both two words, the type word comes
// first, and the data word points at a boxed copy of non-pointer values.
func TestValueLayout(t *testing.T) {
	p := new(int)
	addr := NewValue(p, nil, nil)
	var sameType interface{} = (*int)(nil)
	const twoWords = 2 * unsafe.Sizeof(p)
	if got := unsafe.Sizeof(addr.v); got != twoWords {
		t.Fatalf("sizeof(sync/atomic.Value) = %d bytes, want %d", got, twoWords)
	}
	if got := unsafe.Sizeof(sameType); got != twoWords {
		t.Fatalf("sizeof(interface{}) = %d bytes, want %d", got, twoWords)
	}

	stored := (*ifaceWords)(unsafe.Pointer(&addr.v))
	wantType := (*ifaceWords)(unsafe.Pointer(&sameType)).typ
	if stored.typ == nil || stored.typ != wantType {
		t.Fatalf("expected matching non-nil type pointers, got %p in sync/atomic.Value and %p in interface{}", stored.typ, wantType)
	}
	if stored.data != unsafe.Pointer(p) {
		t.Fatalf("data pointer in sync/atomic.Value = %p, want %p", stored.data, p)
	}

	type point struct{ X, Y int }
	for _, want := range []interface{}{"hello", point{X: 3, Y: 4}} {
		addr := NewValue(want, nil, nil)
		if got := *(*interface{})(unsafe.Pointer(&addr.v)); got != want {
			t.Errorf("%T viewed directly as interface{} = %#v, want %#v", want, got, want)
		}

		stored := (*ifaceWords)(unsafe.Pointer(&addr.v))
		var got interface{}
		words := (*ifaceWords)(unsafe.Pointer(&got))
		words.typ, words.data = stored.typ, stored.data
		if got != want {
			t.Errorf("rebuilt %T = %#v, want %#v", want, got, want)
		}
	}
}

func TestValue(t *testing.T) {
	var val = "Hello World"
	var equalFunc EqualFunc = func(old, load interface{}) (equal bool) {
		return old == load
	}
	var addFunc AddFunc = func(old, delta interface{}) (new interface{}) {
		return old.(string) + delta.(string)
	}
	addr := NewValue(val, equalFunc, addFunc)
	if addr.Load() != val {
		t.Error(addr.Load())
	}
	addr.Store(val[:5])
	if addr.Load().(string) != val[:5] {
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
	var old = addr.Load()
	new = "Bar"
	if !addr.CompareAndSwap(old, new) {
		t.Error(addr.Load())
	}
	if addr.CompareAndSwap(old, new) {
		t.Error(addr.Load())
	}
}

func TestAddValue(t *testing.T) {
	var equalFunc EqualFunc = func(old, load interface{}) (equal bool) {
		return old == load
	}
	var addFunc AddFunc = func(old, delta interface{}) (new interface{}) {
		return old.(string) + delta.(string)
	}
	addr := NewValue("", equalFunc, nil)
	func() {
		defer func() {
			const want = "github.com/hslam/atomic: AddFunc is nil"
			if got := recover(); got != want {
				t.Errorf("Add panic = %v, want %q", got, want)
			}
		}()
		addr.Add("")
	}()
	addr = NewValue("", equalFunc, addFunc)
	var wg sync.WaitGroup
	for i := 0; i < 16382; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			addr.Add("")
		}()
	}
	wg.Wait()
}

func TestAddValueRetriesAfterStore(t *testing.T) {
	firstResultReady := make(chan struct{})
	storeDone := make(chan struct{})
	addr := NewValue("a", nil, func(old, delta interface{}) interface{} {
		result := old.(string) + delta.(string)
		if old == "a" {
			close(firstResultReady)
			<-storeDone
		}
		return result
	})
	go func() {
		<-firstResultReady
		addr.Store("b")
		close(storeDone)
	}()

	if got := addr.Add("x"); got != "bx" {
		t.Errorf("Add(x) = %v, want bx", got)
	}
	if got := addr.Load(); got != "bx" {
		t.Errorf("Load() = %v, want bx", got)
	}
}

func TestCompareAndSwapValueConcurrent(t *testing.T) {
	addr := NewValue("old", func(old, load interface{}) bool { return old == load }, nil)
	const workers = 64
	start := make(chan struct{})
	results := make(chan bool, workers)
	for i := 0; i < workers; i++ {
		go func() {
			<-start
			results <- addr.CompareAndSwap("old", "new")
		}()
	}
	close(start)
	swaps := 0
	for i := 0; i < workers; i++ {
		if <-results {
			swaps++
		}
	}
	if swaps != 1 {
		t.Errorf("CompareAndSwap succeeded %d times, want 1", swaps)
	}
	if got := addr.Load(); got != "new" {
		t.Errorf("Load returned %v, want new", got)
	}
}

func TestCompareAndSwapValue(t *testing.T) {
	addr := NewValue("", nil, nil)
	func() {
		defer func() {
			const want = "github.com/hslam/atomic: EqualFunc is nil"
			if got := recover(); got != want {
				t.Errorf("CompareAndSwap panic = %v, want %q", got, want)
			}
		}()
		addr.CompareAndSwap("", "")
	}()
	func() {
		defer func() {
			if err := recover(); err == nil {
				t.Error("should panic")
			}
		}()
		addr.compareAndSwap("", nil)
	}()
	func() {
		defer func() {
			if err := recover(); err == nil {
				t.Error("should panic")
			}
		}()
		addr.compareAndSwap(nil, "")
	}()
	func() {
		defer func() {
			if err := recover(); err == nil {
				t.Error("should panic")
			}
		}()
		addr.compareAndSwap(1, "")
	}()
	func() {
		defer func() {
			if err := recover(); err == nil {
				t.Error("should panic")
			}
		}()
		addr.compareAndSwap("", 1)
	}()
}

func TestSwapValue(t *testing.T) {
	var equalFunc EqualFunc = func(old, load interface{}) (equal bool) {
		return old == load
	}
	addr := NewValue("", equalFunc, nil)
	var wg sync.WaitGroup
	for i := 0; i < 16382; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			addr.Swap("")
		}()
	}
	wg.Wait()
}

func BenchmarkSwapValue(b *testing.B) {
	var equalFunc EqualFunc = func(old, load interface{}) (equal bool) {
		return old == load
	}
	addr := NewValue("", equalFunc, nil)
	for i := 0; i < b.N; i++ {
		addr.Swap("")
	}
}

func BenchmarkCompareAndSwapValue(b *testing.B) {
	var equalFunc EqualFunc = func(old, load interface{}) (equal bool) {
		return old == load
	}
	addr := NewValue("", equalFunc, nil)
	for i := 0; i < b.N; i++ {
		addr.CompareAndSwap("", "")
	}
}

func BenchmarkAddValue(b *testing.B) {
	var equalFunc EqualFunc = func(old, load interface{}) (equal bool) {
		return old == load
	}
	var addFunc AddFunc = func(old, delta interface{}) (new interface{}) {
		return old.(string) + delta.(string)
	}
	addr := NewValue("", equalFunc, addFunc)
	for i := 0; i < b.N; i++ {
		addr.Add("")
	}
}

func BenchmarkStoreValue(b *testing.B) {
	addr := NewValue("", nil, nil)
	for i := 0; i < b.N; i++ {
		addr.Store("")
	}
}

func BenchmarkLoadValue(b *testing.B) {
	addr := NewValue("", nil, nil)
	for i := 0; i < b.N; i++ {
		addr.Load()
	}
}

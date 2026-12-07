// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"sync"
	"testing"
)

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
	addr = &Value{}
	if addr.Load() != nil {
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
	addr.addFunc = addFunc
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

func testCompareAndSwapValue(t *testing.T) {
	var equalFunc EqualFunc = func(old, load interface{}) (equal bool) {
		return old == load
	}
	addr := &Value{equalFunc: equalFunc}
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			addr.compareAndSwap("", "")
		}()
	}
	wg.Wait()
}

func TestCompareAndSwapValue(t *testing.T) {
	for i := 0; i < 16382; i++ {
		testCompareAndSwapValue(t)
	}
	addr := &Value{}
	func() {
		defer func() {
			const want = "github.com/hslam/atomic: EqualFunc is nil"
			if got := recover(); got != want {
				t.Errorf("CompareAndSwap panic = %v, want %q", got, want)
			}
		}()
		addr.CompareAndSwap("", "")
	}()
	var equalFunc EqualFunc = func(old, load interface{}) (equal bool) {
		return old == load
	}
	addr.equalFunc = equalFunc
	func() {
		defer func() {
			if err := recover(); err == nil {
				t.Error("should panic")
			}
		}()
		addr.compareAndSwap("", nil)
	}()
	addr.compareAndSwap("", "")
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

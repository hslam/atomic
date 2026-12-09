// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"sync/atomic"
)

// Int8 represents an int8.
type Int8 struct {
	v int32
}

// NewInt8 returns a new Int8.
func NewInt8(val int8) *Int8 {
	addr := &Int8{}
	addr.Store(val)
	return addr
}

// Swap atomically stores new into *addr and returns the previous *addr value.
func (addr *Int8) Swap(new int8) (old int8) {
	v := atomic.SwapInt32(&addr.v, int32(new)<<shift8)
	return int8(v >> shift8)
}

// CompareAndSwap executes the compare-and-swap operation for an int8 value.
func (addr *Int8) CompareAndSwap(old, new int8) (swapped bool) {
	return atomic.CompareAndSwapInt32(&addr.v, int32(old)<<shift8, int32(new)<<shift8)
}

// Add atomically adds delta to *addr and returns the new value.
func (addr *Int8) Add(delta int8) (new int8) {
	v := atomic.AddInt32(&addr.v, int32(delta)<<shift8)
	return int8(v >> shift8)
}

// Load atomically loads *addr.
func (addr *Int8) Load() (val int8) {
	v := atomic.LoadInt32(&addr.v)
	return int8(v >> shift8)
}

// Store atomically stores val into *addr.
func (addr *Int8) Store(val int8) {
	atomic.StoreInt32(&addr.v, int32(val)<<shift8)
}

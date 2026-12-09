// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"sync/atomic"
)

// Int16 represents an int16.
type Int16 struct {
	v int32
}

// NewInt16 returns a new Int16.
func NewInt16(val int16) *Int16 {
	addr := &Int16{}
	addr.Store(val)
	return addr
}

// Swap atomically stores new into *addr and returns the previous *addr value.
func (addr *Int16) Swap(new int16) (old int16) {
	v := atomic.SwapInt32(&addr.v, int32(new)<<shift16)
	return int16(v >> shift16)
}

// CompareAndSwap executes the compare-and-swap operation for an int16 value.
func (addr *Int16) CompareAndSwap(old, new int16) (swapped bool) {
	return atomic.CompareAndSwapInt32(&addr.v, int32(old)<<shift16, int32(new)<<shift16)
}

// Add atomically adds delta to *addr and returns the new value.
func (addr *Int16) Add(delta int16) (new int16) {
	v := atomic.AddInt32(&addr.v, int32(delta)<<shift16)
	return int16(v >> shift16)
}

// Load atomically loads *addr.
func (addr *Int16) Load() (val int16) {
	v := atomic.LoadInt32(&addr.v)
	return int16(v >> shift16)
}

// Store atomically stores val into *addr.
func (addr *Int16) Store(val int16) {
	atomic.StoreInt32(&addr.v, int32(val)<<shift16)
}

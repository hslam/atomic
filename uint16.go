// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"sync/atomic"
)

// Uint16 represents a uint16.
type Uint16 struct {
	v uint32
}

// NewUint16 returns a new Uint16.
func NewUint16(val uint16) *Uint16 {
	addr := &Uint16{}
	addr.Store(val)
	return addr
}

// Swap atomically stores new into *addr and returns the previous *addr value.
func (addr *Uint16) Swap(new uint16) (old uint16) {
	v := atomic.SwapUint32(&addr.v, uint32(new)<<shift16)
	return uint16(v >> shift16)
}

// CompareAndSwap executes the compare-and-swap operation for a uint16 value.
func (addr *Uint16) CompareAndSwap(old, new uint16) (swapped bool) {
	return atomic.CompareAndSwapUint32(&addr.v, uint32(old)<<shift16, uint32(new)<<shift16)
}

// Add atomically adds delta to *addr and returns the new value.
func (addr *Uint16) Add(delta uint16) (new uint16) {
	v := atomic.AddUint32(&addr.v, uint32(delta)<<shift16)
	return uint16(v >> shift16)
}

// Load atomically loads *addr.
func (addr *Uint16) Load() (val uint16) {
	v := atomic.LoadUint32(&addr.v)
	return uint16(v >> shift16)
}

// Store atomically stores val into *addr.
func (addr *Uint16) Store(val uint16) {
	atomic.StoreUint32(&addr.v, uint32(val)<<shift16)
}

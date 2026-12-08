// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"sync/atomic"
	"unsafe"
)

// bytesEqual reports whether a and b
// are the same length and contain the same bytes.
// A nil argument is equivalent to an empty slice.
func bytesEqual(a, b []byte) bool {
	return stringView(a) == stringView(b)
}

// Bytes atomically stores a byte slice. Use NewBytes to create one.
//
// NewBytes, Store, and Swap keep the slice you pass in without copying it.
// CompareAndSwap does the same when it succeeds. If you plan to modify
// the original slice afterward, pass a copy instead.
//
// Load returns the stored slice. Add returns the slice it just stored.
// Swap returns the slice it replaced.
//
// Do not modify the returned slice. Other callers may still be reading
// the same bytes. If you need to change them, make a copy first.
type Bytes struct {
	state unsafe.Pointer // *bytesState
}

// A bytesState describes one published slice. Its data is read-only up to len(data).
type bytesState struct {
	data    []byte
	owned   bool
	claimed uint32 // At most one writer can use this state's spare capacity.
}

var nilBytesState bytesState

func borrowedBytes(data []byte) *bytesState {
	if data == nil {
		return &nilBytesState
	}
	return &bytesState{data: data}
}

func (s *bytesState) slice() []byte {
	if s == nil {
		return nil
	}
	// Limit capacity so append cannot overwrite bytes beyond the returned slice.
	return s.data[:len(s.data):len(s.data)]
}

func (s *bytesState) extend(delta []byte) *bytesState {
	if s == nil {
		s = &nilBytesState
	}
	base := s.data
	if !s.owned {
		// Never append into storage supplied by the caller.
		data := make([]byte, len(base)+len(delta))
		copy(data, base)
		copy(data[len(base):], delta)
		return &bytesState{data: data, owned: true}
	}
	if len(delta) <= cap(base)-len(base) && !atomic.CompareAndSwapUint32(&s.claimed, 0, 1) {
		// A writer may still be filling the tail. Force append to allocate
		// so this writer can proceed even if the first one is paused.
		base = base[:len(base):len(base)]
	}
	return &bytesState{data: append(base, delta...), owned: true}
}

// NewBytes returns a new Bytes.
func NewBytes(val []byte) *Bytes {
	addr := &Bytes{}
	addr.Store(val)
	return addr
}

func (addr *Bytes) loadState() *bytesState {
	return (*bytesState)(atomic.LoadPointer(&addr.state))
}

func (addr *Bytes) storeState(s *bytesState) {
	atomic.StorePointer(&addr.state, unsafe.Pointer(s))
}

func (addr *Bytes) compareAndSwapState(old, new *bytesState) bool {
	return atomic.CompareAndSwapPointer(&addr.state, unsafe.Pointer(old), unsafe.Pointer(new))
}

// Swap atomically stores new into *addr and returns the previous *addr value.
func (addr *Bytes) Swap(new []byte) (old []byte) {
	previous := atomic.SwapPointer(&addr.state, unsafe.Pointer(borrowedBytes(new)))
	return (*bytesState)(previous).slice()
}

// CompareAndSwap executes the compare-and-swap operation for a byte slice.
func (addr *Bytes) CompareAndSwap(old, new []byte) (swapped bool) {
	return addr.swapIfEqual(addr.loadState(), old, new)
}

func (addr *Bytes) swapIfEqual(load *bytesState, old, new []byte) bool {
	if !bytesEqual(old, load.slice()) {
		return false
	}
	return addr.compareAndSwapState(load, borrowedBytes(new))
}

// Add appends delta to the stored bytes and returns the new value.
// Slices returned earlier are never changed. Each non-empty Add allocates a
// small internal record. Add may also copy the whole value when the buffer
// has too little room for delta or several goroutines append at the same
// time. This can be costly for large values.
func (addr *Bytes) Add(delta []byte) (new []byte) {
	for {
		old := addr.loadState()
		next := old
		if len(delta) > 0 {
			next = old.extend(delta)
		}
		if addr.compareAndSwapState(old, next) {
			return next.slice()
		}
	}
}

// Load atomically loads *addr.
func (addr *Bytes) Load() (val []byte) {
	return addr.loadState().slice()
}

// Store atomically stores val into *addr.
func (addr *Bytes) Store(val []byte) {
	addr.storeState(borrowedBytes(val))
}

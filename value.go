// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"sync/atomic"
	"unsafe"
)

// AddFunc returns the new value to store, given old, the stored value, and delta, the argument passed to Value.Add.
type AddFunc func(old, delta interface{}) (new interface{})

// EqualFunc reports whether the old argument passed to CompareAndSwap equals the stored value.
type EqualFunc func(old, load interface{}) (equal bool)

// Value provides an atomic load and store of a consistently typed value.
// The zero value for a Value returns nil from Load.
//
// A Value must not be copied after first use. NewValue stores the initial
// value and returns a *Value. Pass that pointer around.
type Value struct {
	v         atomic.Value
	equalFunc EqualFunc
	addFunc   AddFunc
}

// ifaceWords is interface{} internal representation.
type ifaceWords struct {
	typ  unsafe.Pointer
	data unsafe.Pointer
}

// NewValue returns a *Value holding val, which must not be nil.
// CompareAndSwap panics if equalFunc is nil.
// Add panics if addFunc is nil.
func NewValue(val interface{}, equalFunc EqualFunc, addFunc AddFunc) *Value {
	addr := &Value{equalFunc: equalFunc, addFunc: addFunc}
	addr.Store(val)
	return addr
}

// Swap atomically stores new into *addr and returns the previous *addr value.
func (v *Value) Swap(new interface{}) (old interface{}) {
	for {
		old = v.Load()
		if v.compareAndSwap(old, new) {
			return
		}
	}
}

// CompareAndSwap executes the compare-and-swap operation for an interface{} value.
func (v *Value) CompareAndSwap(old, new interface{}) (swapped bool) {
	if v.equalFunc == nil {
		panic("github.com/hslam/atomic: EqualFunc is nil")
	}
	load := v.Load()
	if !v.equalFunc(old, load) {
		return false
	}
	return v.compareAndSwap(load, new)
}

// compareAndSwap executes the compare-and-swap operation for an interface{} value.
func (v *Value) compareAndSwap(old, new interface{}) (swapped bool) {
	if new == nil {
		panic("github.com/hslam/atomic: new is nil")
	}
	vp := (*ifaceWords)(unsafe.Pointer(&v.v))
	np := (*ifaceWords)(unsafe.Pointer(&new))
	typ := LoadPointer(&vp.typ)
	if typ == nil {
		// Attempt to start first store.
		if !CompareAndSwapPointer(&vp.typ, nil, unsafe.Pointer(^uintptr(0))) {
			return false
		}
		// Complete first store.
		StorePointer(&vp.data, np.data)
		StorePointer(&vp.typ, np.typ)
		return
	}
	if uintptr(typ) == ^uintptr(0) {
		// First store in progress.
		return false
	}
	if old == nil {
		panic("github.com/hslam/atomic: old is nil")
	}
	// First store completed. Check type.
	op := (*ifaceWords)(unsafe.Pointer(&old))
	if typ != op.typ {
		panic("github.com/hslam/atomic: old is inconsistently typed value")
	}
	if typ != np.typ {
		panic("github.com/hslam/atomic: new is inconsistently typed value")
	}
	return atomic.CompareAndSwapPointer(&vp.data, op.data, np.data)
}

// Add stores and returns addFunc(current, delta). If another goroutine
// changes the value first, Add retries. So addFunc may run several times.
// It must not modify its inputs or do anything that must happen only once.
// addFunc must return a non-nil value of the stored type, or Add panics.
func (v *Value) Add(delta interface{}) (new interface{}) {
	if v.addFunc == nil {
		panic("github.com/hslam/atomic: AddFunc is nil")
	}
	for {
		old := v.Load()
		new = v.addFunc(old, delta)
		if v.compareAndSwap(old, new) {
			return
		}
	}
}

// Load returns the value set by the most recent Store.
// It returns nil if there has been no call to Store for this Value.
func (v *Value) Load() (x interface{}) {
	return v.v.Load()
}

// Store sets the value of the Value to x.
// All calls to Store for a given Value must use values of the same concrete type.
// Store of an inconsistent type panics, as does Store(nil).
func (v *Value) Store(x interface{}) {
	v.v.Store(x)
}

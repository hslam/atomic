// Copyright (c) 2026 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"sync/atomic"
	"time"
	"unsafe"
)

// Time atomically stores a time.Time. Use NewTime to create one.
//
// Load returns exactly the time that was stored, including its location and
// any monotonic clock reading. For allocation-free updates within a bounded
// range, see OffsetTime.
type Time struct {
	p unsafe.Pointer // *time.Time, never modified after it is published
}

// NewTime returns a new Time holding val.
func NewTime(val time.Time) *Time {
	addr := &Time{}
	addr.Store(val)
	return addr
}

func (addr *Time) load() time.Time {
	if p := (*time.Time)(atomic.LoadPointer(&addr.p)); p != nil {
		return *p
	}
	return time.Time{}
}

// Swap stores new and returns the previous time.
func (addr *Time) Swap(new time.Time) (old time.Time) {
	prev := (*time.Time)(atomic.SwapPointer(&addr.p, unsafe.Pointer(&new)))
	if prev == nil {
		return time.Time{}
	}
	return *prev
}

// CompareAndSwap stores new if the stored time is equal to old (see time.Time.Equal).
func (addr *Time) CompareAndSwap(old, new time.Time) (swapped bool) {
	var next *time.Time
	for {
		cur := (*time.Time)(atomic.LoadPointer(&addr.p))
		var stored time.Time
		if cur != nil {
			stored = *cur
		}
		if !stored.Equal(old) {
			return false
		}
		if next == nil {
			value := new
			next = &value
		}
		if atomic.CompareAndSwapPointer(&addr.p, unsafe.Pointer(cur), unsafe.Pointer(next)) {
			return true
		}
	}
}

// Add adds delta to the stored time and returns the new time.
func (addr *Time) Add(delta time.Duration) time.Time {
	// A failed CAS leaves next private to this call, so retries can reuse it.
	var next time.Time
	for {
		cur := (*time.Time)(atomic.LoadPointer(&addr.p))
		var stored time.Time
		if cur != nil {
			stored = *cur
		}
		next = stored.Add(delta)
		if atomic.CompareAndSwapPointer(&addr.p, unsafe.Pointer(cur), unsafe.Pointer(&next)) {
			return next
		}
	}
}

// Load returns the stored time.
func (addr *Time) Load() time.Time { return addr.load() }

// Store stores val.
func (addr *Time) Store(val time.Time) {
	atomic.StorePointer(&addr.p, unsafe.Pointer(&val))
}

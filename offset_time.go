// Copyright (c) 2026 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import "time"

// OffsetTime atomically stores a time.Time as a nanosecond offset from a fixed
// start. It can represent times from start to about 292 years after start.
// Times outside this range are stored as the nearest endpoint.
// Updates do not allocate. Returned times use the start time's location.
// Any monotonic clock reading in a returned time comes from start.Add(offset).
type OffsetTime struct {
	offset Duration // Keep first for 64-bit alignment on 32-bit systems.
	start  time.Time
}

// NewOffsetTime returns an OffsetTime holding start, the earliest time it can store.
// Choose a start close to the times you will store. A start of time.Time{}
// is too early to store the current time.
func NewOffsetTime(start time.Time) *OffsetTime {
	return &OffsetTime{start: start}
}

func (addr *OffsetTime) offsetOf(val time.Time) time.Duration {
	offset := val.Sub(addr.start)
	if offset < 0 {
		return 0
	}
	return offset
}

// Swap stores new and returns the previous time.
func (addr *OffsetTime) Swap(new time.Time) (old time.Time) {
	return addr.start.Add(addr.offset.Swap(addr.offsetOf(new)))
}

// CompareAndSwap stores new if old maps to the stored offset.
func (addr *OffsetTime) CompareAndSwap(old, new time.Time) (swapped bool) {
	return addr.offset.CompareAndSwap(addr.offsetOf(old), addr.offsetOf(new))
}

// Add adds delta and returns the new time.
// A result outside the range is clamped to the nearest endpoint.
func (addr *OffsetTime) Add(delta time.Duration) (new time.Time) {
	for {
		old := addr.offset.Load()
		next := old + delta
		if delta > 0 && next < old {
			next = 1<<63 - 1
		} else if next < 0 {
			next = 0
		}
		if addr.offset.CompareAndSwap(old, next) {
			return addr.start.Add(next)
		}
	}
}

// Load returns the stored time.
func (addr *OffsetTime) Load() (val time.Time) {
	return addr.start.Add(addr.offset.Load())
}

// Store stores val relative to start.
func (addr *OffsetTime) Store(val time.Time) {
	addr.offset.Store(addr.offsetOf(val))
}

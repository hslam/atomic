// Copyright (c) 2026 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import "time"

// Duration atomically stores a time.Duration in nanoseconds.
type Duration struct {
	v Int64
}

// NewDuration returns a Duration holding val.
func NewDuration(val time.Duration) *Duration {
	addr := &Duration{}
	addr.Store(val)
	return addr
}

// Swap stores new and returns the previous duration.
func (addr *Duration) Swap(new time.Duration) (old time.Duration) {
	return time.Duration(addr.v.Swap(int64(new)))
}

// CompareAndSwap stores new if old equals the stored duration.
func (addr *Duration) CompareAndSwap(old, new time.Duration) (swapped bool) {
	return addr.v.CompareAndSwap(int64(old), int64(new))
}

// Add adds delta and returns the new duration. The result wraps on overflow
// as it does for int64 addition.
func (addr *Duration) Add(delta time.Duration) (new time.Duration) {
	return time.Duration(addr.v.Add(int64(delta)))
}

// Load returns the stored duration.
func (addr *Duration) Load() (val time.Duration) {
	return time.Duration(addr.v.Load())
}

// Store stores val as the current duration.
func (addr *Duration) Store(val time.Duration) {
	addr.v.Store(int64(val))
}

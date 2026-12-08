// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import "unsafe"

// String atomically stores a string. Use NewString to create one.
type String struct {
	bytes Bytes
}

// NewString returns a new String.
func NewString(val string) *String {
	addr := &String{}
	addr.Store(val)
	return addr
}

// Swap atomically stores new into *addr and returns the previous *addr value.
func (addr *String) Swap(new string) (old string) {
	return stringView(addr.bytes.Swap(readOnlyBytes(new)))
}

// CompareAndSwap executes the compare-and-swap operation for a string value.
func (addr *String) CompareAndSwap(old, new string) (swapped bool) {
	return addr.bytes.CompareAndSwap(readOnlyBytes(old), readOnlyBytes(new))
}

// Add atomically adds delta to *addr and returns the new value.
// Add may copy the whole string when several goroutines append at the same
// time, so it can be costly for large strings.
func (addr *String) Add(delta string) (new string) {
	data := readOnlyBytes(delta)
	// Appending to an empty string can use delta itself without copying it.
	if len(delta) > 0 && len(addr.bytes.Load()) == 0 && addr.bytes.CompareAndSwap(nil, data) {
		return delta
	}
	return stringView(addr.bytes.Add(data))
}

// Load atomically loads *addr.
func (addr *String) Load() (val string) {
	return stringView(addr.bytes.Load())
}

// Store atomically stores val into *addr.
func (addr *String) Store(val string) {
	addr.bytes.Store(readOnlyBytes(val))
}

// readOnlyBytes shares s's storage. Bytes never writes to a slice it is given.
func readOnlyBytes(s string) []byte {
	// A string supplies the data pointer and length. A slice also needs capacity.
	header := struct {
		text     string
		capacity int
	}{s, len(s)}
	return *(*[]byte)(unsafe.Pointer(&header))
}

// stringView shares b's storage. Its bytes must stay unchanged for the life of the string.
func stringView(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}

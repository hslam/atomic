// Copyright (c) 2026 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"testing"
	"time"
)

func TestDuration(t *testing.T) {
	const val = time.Second + time.Nanosecond
	addr := NewDuration(val)
	if got := addr.Load(); got != val {
		t.Fatalf("initial Load = %v, want %v", got, val)
	}
	addr.Store(-val)
	if got := addr.Swap(val); got != -val {
		t.Fatalf("Swap returned %v, want %v", got, -val)
	}
	if addr.CompareAndSwap(time.Second, 0) {
		t.Fatal("CompareAndSwap matched durations one nanosecond apart")
	}
	if !addr.CompareAndSwap(val, -val) {
		t.Fatal("CompareAndSwap failed for the stored duration")
	}
	if got := addr.Add(time.Nanosecond); got != -time.Second || addr.Load() != got {
		t.Fatalf("Add returned %v and stored %v, want %v", got, addr.Load(), -time.Second)
	}
}

func TestDurationAddOverflow(t *testing.T) {
	addr := NewDuration(1<<63 - 1)
	if got := addr.Add(time.Nanosecond); got != -1<<63 {
		t.Fatalf("Add returned %v, want minimum duration", got)
	}
}

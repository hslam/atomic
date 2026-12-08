// Copyright (c) 2026 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"testing"
	"time"
)

func TestOffsetTime(t *testing.T) {
	start := time.Date(2000, 1, 1, 0, 0, 0, 123, time.FixedZone("test", 3600))
	addr := NewOffsetTime(start)
	if got := addr.Load(); got != start {
		t.Fatalf("initial Load = %v, want %v", got, start)
	}
	first := start.Add(time.Second)
	next := first.Add(time.Nanosecond)
	addr.Store(first.UTC())
	if got := addr.Load(); got != first {
		t.Fatalf("Load returned %v, want %v in the start's location", got, first)
	}
	if got := addr.Swap(next); got != first {
		t.Fatalf("Swap returned %v, want %v", got, first)
	}
	if addr.CompareAndSwap(first, start) {
		t.Fatal("CompareAndSwap matched times one nanosecond apart")
	}
	if !addr.CompareAndSwap(next.UTC(), first) {
		t.Fatal("CompareAndSwap failed for the stored instant")
	}
	if got := addr.Add(time.Nanosecond); got != next || addr.Load() != got {
		t.Fatalf("Add returned %v and stored %v, want %v", got, addr.Load(), next)
	}
}

func TestOffsetTimeInitialValue(t *testing.T) {
	for _, initial := range []time.Time{
		{},
		time.Date(1980, 1, 1, 0, 0, 0, 123, time.FixedZone("test", 3600)),
		time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC),
		time.Now().Add(-time.Minute),
	} {
		if got := NewOffsetTime(initial).Load(); got != initial {
			t.Errorf("NewOffsetTime(%v).Load() = %v", initial, got)
		}
	}
}

func TestOffsetTimeLimits(t *testing.T) {
	start := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	addr := NewOffsetTime(start)
	inside := start.Add(time.Nanosecond)
	addr.Store(inside)
	before := start.Add(-time.Nanosecond)
	addr.Store(before)
	if got := addr.Load(); got != start {
		t.Fatalf("after Store(%v), Load = %v, want %v", before, got, start)
	}
	if !addr.CompareAndSwap(before, inside) {
		t.Fatal("times before start should compare equal to start")
	}
	if got := addr.Add(-2 * time.Nanosecond); got != start || addr.Load() != got {
		t.Fatalf("Add returned %v and stored %v, want %v", got, addr.Load(), start)
	}
	limit := start.Add(1<<63 - 1)
	for _, val := range []time.Time{limit, limit.Add(time.Nanosecond)} {
		addr.Store(inside)
		addr.Store(val)
		if got := addr.Load(); got != limit {
			t.Fatalf("after Store(%v), Load = %v, want %v", val, got, limit)
		}
	}
	if !addr.CompareAndSwap(limit.Add(time.Nanosecond), limit.Add(-time.Nanosecond)) {
		t.Fatal("times beyond the limit should compare equal to the limit")
	}
	if got := addr.Add(2 * time.Nanosecond); got != limit || addr.Load() != got {
		t.Fatalf("Add returned %v and stored %v, want %v", got, addr.Load(), limit)
	}
}

func TestOffsetTimeStoreFromDistantStart(t *testing.T) {
	val := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, start := range []time.Time{
		{},
		time.Date(1700, 1, 1, 0, 0, 0, 0, time.UTC),
	} {
		addr := NewOffsetTime(start)
		addr.Store(val)
		want := start.Add(1<<63 - 1)
		if got := addr.Load(); got != want {
			t.Errorf("start %v: after Store(%v), Load = %v, want %v", start, val, got, want)
		}
	}
}

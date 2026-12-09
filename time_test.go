// Copyright (c) 2026 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"testing"
	"time"
)

func TestTime(t *testing.T) {
	initial := time.Date(2000, 1, 1, 0, 0, 0, 123, time.FixedZone("test", 3600))
	addr := NewTime(initial)
	if got := addr.Load(); got != initial {
		t.Fatalf("initial Load = %v, want %v", got, initial)
	}
	now := time.Now()
	addr.Store(now)
	if got := addr.Load(); got != now {
		t.Fatalf("after Store, Load = %v, want %v", got, now)
	}
	previous := now.Add(-time.Nanosecond)
	if got := addr.Add(-time.Nanosecond); got != previous || addr.Load() != got {
		t.Fatalf("Add returned %v and stored %v, want %v", got, addr.Load(), previous)
	}
	if addr.CompareAndSwap(now, initial) {
		t.Fatal("CompareAndSwap matched times one nanosecond apart")
	}
	beforeStart := initial.Add(-time.Hour)
	if !addr.CompareAndSwap(previous.UTC(), beforeStart) {
		t.Fatal("CompareAndSwap failed for the same instant in UTC")
	}
	if got := addr.Swap(now); got != beforeStart || addr.Load() != now {
		t.Fatalf("Swap returned %v and stored %v, want %v and %v", got, addr.Load(), beforeStart, now)
	}
}

func TestTimeZeroValue(t *testing.T) {
	var zero time.Time
	next := zero.Add(time.Nanosecond)
	var swapped, compared, added Time
	if got := swapped.Load(); got != zero {
		t.Fatalf("Load = %v, want %v", got, zero)
	}
	if got := swapped.Swap(next); got != zero || swapped.Load() != next {
		t.Fatalf("Swap returned %v and stored %v, want %v and %v", got, swapped.Load(), zero, next)
	}
	if compared.CompareAndSwap(next, next) || !compared.CompareAndSwap(zero, next) || compared.Load() != next {
		t.Fatal("CompareAndSwap on a zero Time should match only the zero time")
	}
	if got := added.Add(time.Nanosecond); got != next || added.Load() != next {
		t.Fatalf("Add returned %v and stored %v, want %v", got, added.Load(), next)
	}
}

func TestTimeStoreFromDistantStart(t *testing.T) {
	val := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, initial := range []time.Time{
		{},
		time.Date(1700, 1, 1, 0, 0, 0, 0, time.UTC),
	} {
		addr := NewTime(initial)
		addr.Store(val)
		if got := addr.Load(); got != val {
			t.Errorf("start %v: after Store(%v), Load = %v, want %v", initial, val, got, val)
		}
		if got := addr.Swap(initial); got != val || addr.Load() != initial {
			t.Errorf("Swap returned %v and stored %v, want %v and %v", got, addr.Load(), val, initial)
		}
	}
}

func TestTimeCompareAndSwapMismatchAllocs(t *testing.T) {
	now := time.Now()
	addr := NewTime(now)
	old := now.Add(-time.Nanosecond)
	allocs := testing.AllocsPerRun(1000, func() {
		if addr.CompareAndSwap(old, now) {
			t.Fatal("CompareAndSwap matched times one nanosecond apart")
		}
	})
	if allocs != 0 {
		t.Fatalf("mismatched CompareAndSwap allocated %v times per call, want 0", allocs)
	}
}

func TestTimeConcurrentCompareAndSwap(t *testing.T) {
	const writers = 8
	start := time.Now()
	addr := NewTime(start)
	results := make(chan bool, writers)
	newTime := start.Add(time.Nanosecond)
	for i := 0; i < writers; i++ {
		go func() {
			results <- addr.CompareAndSwap(start.UTC(), newTime)
		}()
	}
	var successes int
	for i := 0; i < writers; i++ {
		if <-results {
			successes++
		}
	}
	if successes != 1 || addr.Load() != newTime {
		t.Fatalf("got %d successful swaps and %v, want one swap and %v", successes, addr.Load(), newTime)
	}
}

func BenchmarkAddTimeParallel(b *testing.B) {
	start := time.Unix(0, 0)
	addr := NewTime(start)
	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			addr.Add(time.Nanosecond)
		}
	})
	b.StopTimer()
	if got, want := addr.Load(), start.Add(time.Duration(b.N)*time.Nanosecond); got != want {
		b.Fatalf("Load() after %d additions = %v, want %v", b.N, got, want)
	}
}

// Copyright (c) 2026 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

import (
	"sync"
	"testing"
	"time"
)

func TestConcurrentTimeAdd(t *testing.T) {
	const writers, adds = 8, 100
	start := time.Now()
	instant := NewTime(start)
	offset := NewOffsetTime(start)
	duration := NewDuration(0)
	var wg sync.WaitGroup
	wg.Add(writers)
	for i := 0; i < writers; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < adds; j++ {
				instant.Add(time.Nanosecond)
				offset.Add(time.Nanosecond)
				duration.Add(time.Nanosecond)
			}
		}()
	}
	wg.Wait()
	want := writers * adds * time.Nanosecond
	if got := instant.Load(); got != start.Add(want) {
		t.Errorf("Time.Load = %v, want %v", got, start.Add(want))
	}
	if got := offset.Load(); got != start.Add(want) {
		t.Errorf("OffsetTime.Load = %v, want %v", got, start.Add(want))
	}
	if got := duration.Load(); got != want {
		t.Errorf("Duration.Load = %v, want %v", got, want)
	}
}

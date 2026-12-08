// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic_test

import (
	"fmt"
	"strings"
	"time"

	"github.com/hslam/atomic"
)

func ExampleString() {
	str := atomic.NewString("")
	str.Store("Hi")
	str.Swap("Hello")
	str.Add(" atomic")
	str.CompareAndSwap("Hello atomic", "Hello World")
	fmt.Println(str.Load())
	// Output: Hello World
}

func ExampleBytes_Add() {
	message := atomic.NewBytes([]byte("hello"))
	stored := message.Add([]byte(" world"))

	// Add returns the stored slice. Make a copy before editing its bytes.
	edited := append([]byte(nil), stored...)
	edited[0] = 'H'
	fmt.Println(string(edited))
	fmt.Println(string(message.Load()))
	// Output:
	// Hello world
	// hello world
}

func ExampleValue() {
	equal := func(old, stored interface{}) bool {
		return strings.EqualFold(old.(string), stored.(string))
	}
	add := func(old, delta interface{}) interface{} {
		return old.(string) + delta.(string)
	}
	message := atomic.NewValue("hello", equal, add)
	fmt.Println(message.Add(" world"))
	// The equal callback ignores case, so "HELLO WORLD" matches "hello world".
	fmt.Println(message.CompareAndSwap("HELLO WORLD", "welcome"))
	fmt.Println(message.Load())
	// Output:
	// hello world
	// true
	// welcome
}

func ExampleTime() {
	zone := time.FixedZone("UTC+2", 2*60*60)
	scheduled := time.Date(2000, time.January, 1, 9, 0, 0, 0, zone)
	deadline := atomic.NewTime(scheduled)

	// The same instant in UTC also matches the stored time.
	fmt.Println(deadline.CompareAndSwap(scheduled.UTC(), scheduled.Add(time.Hour)))
	fmt.Println(deadline.Load().Format(time.RFC3339))
	// Output:
	// true
	// 2000-01-01T10:00:00+02:00
}

func ExampleOffsetTime() {
	start := time.Now()
	deadline := atomic.NewOffsetTime(start)
	deadline.Store(start.Add(15 * time.Minute))
	fmt.Println(deadline.Load().Sub(start))
	// Output: 15m0s
}

func ExampleDuration() {
	remaining := atomic.NewDuration(2 * time.Second)
	fmt.Println(remaining.Add(-250 * time.Millisecond))
	// Output: 1.75s
}

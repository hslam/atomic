// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic_test

import (
	"fmt"
	"strings"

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

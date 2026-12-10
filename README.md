# atomic
[![PkgGoDev](https://pkg.go.dev/badge/github.com/hslam/atomic)](https://pkg.go.dev/github.com/hslam/atomic)
[![Build Status](https://github.com/hslam/atomic/workflows/build/badge.svg)](https://github.com/hslam/atomic/actions)
[![codecov](https://codecov.io/gh/hslam/atomic/branch/master/graph/badge.svg)](https://codecov.io/gh/hslam/atomic)
[![LICENSE](https://img.shields.io/github/license/hslam/atomic.svg?style=flat-square)](https://github.com/hslam/atomic/blob/master/LICENSE)

Package atomic provides low-level atomic memory primitives useful for implementing synchronization algorithms. Each type offers `Load`, `Store`, `Swap` and `CompareAndSwap`, and most also offer `Add`.

## Types
* Int8
* Int16
* Int32
* Int64
* Uint8
* Uint16
* Uint32
* Uint64
* Uintptr
* Pointer
* Float32
* Float64
* Bool
* String
* Bytes
* Value
* Duration
* Time
* OffsetTime

## Get started

### Install
```sh
go get github.com/hslam/atomic
```
### Import
```go
import "github.com/hslam/atomic"
```
### Usage

Create each instance of an atomic type with its `New` function (for example `atomic.NewInt64(0)`) and share the returned pointer. Do not copy a value after creating it.

#### Example
```go
package main

import (
	"fmt"
	"github.com/hslam/atomic"
)

func main() {
	str := atomic.NewString("")
	str.Store("Hi")
	str.Swap("Hello")
	str.Add(" atomic")
	str.CompareAndSwap("Hello atomic", "Hello World")
	fmt.Println(str.Load())
}
```

#### Output
```
Hello World
```

## License
This package is licensed under a MIT license (Copyright (c) 2020 Meng Huang)

## Author
atomic was written by Meng Huang.

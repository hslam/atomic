// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package atomic

// Int8, Uint8, Int16 and Uint16 store their values in the high bits of a
// 32-bit word so atomic addition wraps at the width of each type.
const (
	shift8  = 32 - 8
	shift16 = 32 - 16
)

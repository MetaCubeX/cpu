// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build arm64

package cpu

import "syscall"

const (
	_PF_ARM_V8_CRYPTO_INSTRUCTIONS_AVAILABLE  = 30
	_PF_ARM_V8_CRC32_INSTRUCTIONS_AVAILABLE   = 31
	_PF_ARM_V81_ATOMIC_INSTRUCTIONS_AVAILABLE = 34
	_PF_ARM_SHA3_INSTRUCTIONS_AVAILABLE       = 64
	_PF_ARM_SHA512_INSTRUCTIONS_AVAILABLE     = 65
)

// The runtime's isProcessorFeaturePresent hook is internal to the standard library.
var procIsProcessorFeaturePresent = syscall.NewLazyDLL("kernel32.dll").NewProc("IsProcessorFeaturePresent")

func isProcessorFeaturePresent(processorFeature uint32) bool {
	present, _, _ := procIsProcessorFeaturePresent.Call(uintptr(processorFeature))
	return present != 0
}

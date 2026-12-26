// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build arm64

package cpu_test

import (
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/metacubex/cpu"
)

func TestARM64WindowsFeatures(t *testing.T) {
	if strings.Contains(os.Getenv("GODEBUG"), "cpu.") {
		t.Skip("GODEBUG may override features")
	}

	if cpu.ARM64.HasCPUID {
		t.Fatal("HasCPUID expected false, got true")
	}
	if cpu.ARM64.HasDIT {
		t.Fatal("HasDIT expected false, got true")
	}
	if cpu.ARM64.IsNeoverse {
		t.Fatal("IsNeoverse expected false, got true")
	}

	// Use the Windows SDK feature IDs independently of the package constants.
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("IsProcessorFeaturePresent")
	for _, tc := range []struct {
		name string
		got  bool
		id   uintptr
	}{
		{"HasAES", cpu.ARM64.HasAES, 30},
		{"HasPMULL", cpu.ARM64.HasPMULL, 30},
		{"HasSHA1", cpu.ARM64.HasSHA1, 30},
		{"HasSHA2", cpu.ARM64.HasSHA2, 30},
		{"HasSHA3", cpu.ARM64.HasSHA3, 64},
		{"HasCRC32", cpu.ARM64.HasCRC32, 31},
		{"HasSHA512", cpu.ARM64.HasSHA512, 65},
		{"HasATOMICS", cpu.ARM64.HasATOMICS, 34},
	} {
		present, _, _ := proc.Call(tc.id)
		if want := present != 0; tc.got != want {
			t.Errorf("%s expected %v, got %v", tc.name, want, tc.got)
		}
	}
}

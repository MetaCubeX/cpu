//go:build linux && (arm || arm64 || ppc64 || ppc64le)

package cpu

import "testing"

func TestHWCap2(t *testing.T) {
	a := readProcAuxv()
	if a == nil {
		t.Skip("/proc/self/auxv is not readable")
	}
	if want := uint(auxvValue(a, _AT_HWCAP2)); HWCap2 != want {
		t.Errorf("HWCap2 = %#x, want AT_HWCAP2 %#x", HWCap2, want)
	}
}

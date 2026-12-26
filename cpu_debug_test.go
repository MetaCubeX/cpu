// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cpu_test

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	. "github.com/metacubex/cpu"
)

func MustHaveDebugOptionsSupport(t *testing.T) {
	switch runtime.GOOS {
	case "aix", "darwin", "dragonfly", "freebsd", "netbsd", "openbsd", "illumos", "solaris", "linux", "windows":
	default:
		t.Skipf("skipping test: cannot run a test subprocess on this OS")
	}
}

// debugOption returns the last setting for name, like internal/godebug.
func debugOption(name string) string {
	var value string
	for _, field := range strings.Split(os.Getenv("GODEBUG"), ",") {
		if key, v, ok := strings.Cut(field, "="); ok && key == name {
			value = v
		}
	}
	return value
}

func runDebugOptionsTest(t *testing.T, test, options string, extraEnv ...string) {
	t.Helper()
	MustHaveDebugOptionsSupport(t)

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	env := "GODEBUG=" + options
	cmd := exec.Command(exe, "-test.run=^"+test+"$")
	cmd.Env = append(os.Environ(), env)
	cmd.Env = append(cmd.Env, extraEnv...)

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s with %s: run failed: %v output:\n%s\n",
			test, env, err, string(output))
	}
}

func TestDisableAllCapabilities(t *testing.T) {
	runDebugOptionsTest(t, "TestAllCapabilitiesDisabled", "cpu.all=off")
}

func TestAllCapabilitiesDisabled(t *testing.T) {
	MustHaveDebugOptionsSupport(t)

	if debugOption("cpu.all") != "off" {
		t.Skipf("skipping test: GODEBUG=cpu.all=off not set")
	}

	for _, o := range Options() {
		want := false
		if got := *o.Feature; got != want {
			t.Errorf("%v: expected %v, got %v", o.Name, want, got)
		}
	}
}

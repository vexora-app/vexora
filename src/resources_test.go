//go:build !windows || fake

package main

import (
	"bytes"
	"os"
	"testing"
	"unicode/utf16"
)

func utf16le(s string) []byte {
	var b []byte
	for _, r := range utf16.Encode([]rune(s)) {
		b = append(b, byte(r), byte(r>>8))
	}
	return b
}

// The exe's file properties (VERSIONINFO) live in a generated syso. When Version in sys.go changes,
// build-resources.ps1 -Apply must be run again; this test catches a stale syso.
func TestResourcesMatchVersion(t *testing.T) {
	b, err := os.ReadFile("rsrc_windows_amd64.syso")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"ProductVersion", Version, AppName, "Halkin Work", "Vexora.exe"} {
		if !bytes.Contains(b, utf16le(s)) {
			t.Errorf("syso VERSIONINFO has no %q: run src/build-resources.ps1 -Apply", s)
		}
	}
	for _, s := range []string{"requestedExecutionLevel", "PerMonitorV2"} { // manifest kept
		if !bytes.Contains(b, []byte(s)) {
			t.Errorf("syso manifest has no %q", s)
		}
	}
}

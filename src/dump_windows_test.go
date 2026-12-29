//go:build windows && !fake

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDumpRealReadOnly(t *testing.T) {
	out := os.Getenv("WT_DUMP")
	if out == "" {
		t.Skip("set WT_DUMP to a folder to dump real drives, programs and startup entries")
	}
	e := NewEngine(winSys{})
	for name, v := range map[string]any{"drives": e.Drives(), "programs": e.Programs(), "startup": e.StartupWithIcons()} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(out, name+".json"), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

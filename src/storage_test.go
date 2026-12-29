//go:build !windows || fake

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStorageGroups(t *testing.T) {
	t.Setenv("WT_DEMO", "")
	root := t.TempDir()
	f := newFakeSys(root, false)
	e := &Engine{sys: f}
	for rel, n := range map[string]int{
		"Windows/big.dll": 5000, "Program Files/App/a.bin": 4000, "ProgramData/x/y.bin": 1000,
		"Users/me/AppData/Local/App/c.bin": 3000, "Users/me/Videos/v.mp4": 7000, "Games/g.pak": 2000,
	} {
		p := filepath.Join(root, "zz", filepath.FromSlash(rel))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, make([]byte, n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// the system drive of the fake is its root; measure the made-up tree only
	sys := &storageFake{fakeSys: f, root: filepath.Join(root, "zz")}
	e.sys = sys
	part := []CleanPart{{Path: filepath.Join(sys.root, "Users", "me", "AppData", "Local", "App"), Bytes: 3000, Files: 1}}
	var v StorageView
	for i := 0; i < 500; i++ {
		var err error
		if v, err = e.Storage(part, 100, false); err != nil {
			t.Fatal(err)
		}
		if !v.Scanning {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	got := [5]int64{v.Programs, v.Yours, v.Windows, v.Clean, v.Other}
	want := [5]int64{5000, 7000, 5000, 3100, v.Used - 5000 - 7000 - 5000 - 3100}
	if got != want {
		t.Fatalf("programs, yours, windows, clean, other = %v, want %v", got, want)
	}
}

type storageFake struct {
	*fakeSys
	root string
}

func (s *storageFake) Drives() []Drive {
	return []Drive{{Letter: "C:", Size: 1 << 30, Free: 1 << 20, System: true, root: s.root}}
}

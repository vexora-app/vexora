//go:build !windows || fake

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestFolders(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	write := func(p string, n int) {
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, make([]byte, n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	f := newFakeSys(root, false)
	e := &Engine{sys: f}
	write(filepath.Join(outside, "big.bin"), 9<<20)
	write(filepath.Join(root, "Games", "a", "x.pak"), 7<<20)
	write(filepath.Join(root, "Games", "y.pak"), 1<<20)
	if runtime.GOOS == "windows" { // a junction must not be followed
		if err := exec.Command("cmd", "/c", "mklink", "/J", filepath.Join(root, "Games", "link"), outside).Run(); err != nil {
			t.Log("no junction:", err)
		}
	}
	view := func(path string) FolderView {
		for i := 0; i < 500; i++ {
			v, err := e.Folders("", path, false)
			if err != nil {
				t.Fatal(err)
			}
			if !v.Scanning {
				return v
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("scan did not finish")
		return FolderView{}
	}
	v := view(filepath.Join(root, "games"))
	if v.Bytes != 8<<20 || v.Own != 1<<20 || len(v.Rows) != 1 || v.Rows[0].Name != "a" || v.Path != filepath.Join(root, "Games") {
		t.Fatalf("view %+v", v)
	}
	if v := view(outside); v.Path != filepath.Clean(root) {
		t.Fatalf("outside path must fall back to the root: %s", v.Path)
	}
	for _, p := range []string{outside, filepath.Join(root, "Games", "y.pak"), filepath.Join(root, "Games", "link"), filepath.Join(root, "..")} {
		if e.OpenFolder(p) == nil {
			t.Fatalf("opened %s", p)
		}
	}
	if err := e.OpenFolder(v.Rows[0].Path); err != nil {
		t.Fatal(err)
	}
	if got := f.launched[len(f.launched)-1]; !strings.HasSuffix(got, string(filepath.Separator)) {
		t.Fatalf("no trailing separator: %s", got)
	}
}

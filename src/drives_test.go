//go:build !windows || fake

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestImpossibleProgramSize(t *testing.T) {
	e, f := newTest(t, true)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.bin"), make([]byte, 3<<20), 0o644); err != nil {
		t.Fatal(err)
	}
	add := func(sub, name, location string, kb uint64) {
		k := uninstallRoots[0] + `\` + sub
		_ = f.RegSet(k, "DisplayName", *SZ(name))
		_ = f.RegSet(k, "UninstallString", *SZ(`C:\un.exe`))
		_ = f.RegSet(k, "EstimatedSize", *DW(kb))
		if location != "" {
			_ = f.RegSet(k, "InstallLocation", *SZ(location))
		}
	}
	add("measured", "Wrong With Folder", dir, 617425669)
	add("unknown", "Wrong Without Folder", "", 617425668)
	add("normal", "Normal", dir, 5000)
	got := map[string]Program{}
	for _, p := range e.Programs() {
		got[p.Name] = p
	}
	if p := got["Wrong With Folder"]; p.Bytes != 3<<20 || !p.Measured {
		t.Fatalf("measured %+v", p)
	}
	if p := got["Wrong Without Folder"]; p.Bytes != 0 {
		t.Fatalf("unknown %+v", p)
	}
	if p := got["Normal"]; p.Bytes != 5000*1024 || p.Measured {
		t.Fatalf("normal %+v", p)
	}
}

func TestFoldersOnOtherDrive(t *testing.T) {
	e, f := newTest(t, false)
	other := f.root + "-d"
	t.Cleanup(func() { _ = os.RemoveAll(other) })
	if err := os.MkdirAll(filepath.Join(other, "Users"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "Users", "a.bin"), make([]byte, 2<<20), 0o644); err != nil {
		t.Fatal(err)
	}
	var v FolderView
	for i := 0; i < 500; i++ {
		var err error
		if v, err = e.Folders("d:", "", false); err != nil {
			t.Fatal(err)
		}
		if !v.Scanning {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if v.Bytes != 2<<20 || len(v.Rows) != 1 || v.Rows[0].Note != "" {
		t.Fatalf("view %+v", v)
	}
	if err := e.OpenFolder(v.Rows[0].Path); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Folders("Z:", "", false); err == nil {
		t.Fatal("unknown drive accepted")
	}
}

func TestExeOf(t *testing.T) {
	env := func(n string) string { return map[string]string{"windir": `C:\Windows`}[n] }
	for in, want := range map[string]string{
		`"C:\A B\x.exe" -silent`:               `C:\A B\x.exe`,
		`C:\Tools\y.EXE /bg`:                   `C:\Tools\y.EXE`,
		`%windir%\system32\SecurityHealth.exe`: `C:\Windows\system32\SecurityHealth.exe`,
		`rundll32`:                             ``,
	} {
		if got := exeOf(in, env); got != want {
			t.Errorf("exeOf(%q) = %q, want %q", in, got, want)
		}
	}
}

//go:build !windows || fake

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOldInstallersGoToRecycleBin(t *testing.T) {
	e, f := newTest(t, true)
	dir := filepath.Join(f.root, "Users", "me", "Downloads")
	_ = os.MkdirAll(filepath.Join(dir, "sub"), 0o755)
	old := time.Now().Add(-60 * 24 * time.Hour)
	mk := func(name string, when time.Time) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(p, when, when)
		return p
	}
	oldSetup := mk("setup.exe", old)
	kept := mk("keep.msi", old)
	mk("fresh.exe", time.Now())
	mk("photo.jpg", old)
	mk(filepath.Join("sub", "deep.exe"), old)

	get := func(items []CleanItem) CleanItem {
		for _, it := range items {
			if it.ID == "installers" {
				return it
			}
		}
		t.Fatal("no installers item")
		return CleanItem{}
	}
	if got := get(e.CleanScan(CleanOpts{})); got.Files != 2 {
		t.Fatalf("want 2 old installers, got %+v", got.Parts)
	}
	if len(f.recycled) != 0 {
		t.Fatal("scan moved files")
	}
	e.CleanDelete([]string{"installers"}, CleanOpts{Skip: []string{kept}})
	if len(f.recycled) != 1 || f.recycled[0] != oldSetup {
		t.Fatalf("recycled %v", f.recycled)
	}
	for _, n := range []string{"keep.msi", "fresh.exe", "photo.jpg", filepath.Join("sub", "deep.exe")} {
		if _, err := os.Stat(filepath.Join(dir, n)); err != nil {
			t.Fatalf("%s is gone", n)
		}
	}
}

func TestProgramsAndUninstall(t *testing.T) {
	e, f := newTest(t, true)
	add := func(root, sub, name, cmd string, kb uint64) {
		k := root + `\` + sub
		_ = f.RegSet(k, "DisplayName", *SZ(name))
		_ = f.RegSet(k, "UninstallString", *SZ(cmd))
		_ = f.RegSet(k, "EstimatedSize", *DW(kb))
	}
	add(uninstallRoots[0], "big", "Big App", `C:\Big\un.exe`, 5000)
	add(uninstallRoots[2], "user", "User App", `C:\evil.exe`, 100)
	add(uninstallRoots[0], "hidden", "Hidden", `x`, 9)
	_ = f.RegSet(uninstallRoots[0]+`\hidden`, "SystemComponent", *DW(1))

	list := e.Programs()
	if len(list) != 2 || list[0].Name != "Big App" || list[0].Bytes != 5000*1024 {
		t.Fatalf("list %+v", list)
	}
	if how, err := e.Uninstall(list[0].ID); err != nil || how != "uninstaller" {
		t.Fatal(how, err)
	}
	if how, err := e.Uninstall(list[1].ID); err != nil || how != "settings" {
		t.Fatal(how, err)
	}
	for _, c := range f.launched {
		if strings.Contains(c, "evil") {
			t.Fatal("a per-user uninstall command was executed")
		}
	}
	if _, err := e.Uninstall("HKLM\\nope"); err == nil {
		t.Fatal("unknown id accepted")
	}
}

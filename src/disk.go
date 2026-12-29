package main

// Old installers in Downloads and the list of installed desktop programs.

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// installerAge is how long an installer has to sit in Downloads before it is offered.
const installerAge = 30 * 24 * time.Hour

var installerExt = map[string]bool{".exe": true, ".msi": true, ".msix": true, ".appx": true, ".msixbundle": true, ".appxbundle": true}

const shellFolders = `HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\User Shell Folders`
const downloadsGUID = "{374DE290-123F-4565-9164-39C4925E467B}"

// downloadsDir follows a redirected Downloads folder and falls back to the profile one.
func (e *Engine) downloadsDir() string {
	if v, ok, _ := e.sys.RegGet(shellFolders, downloadsGUID); ok && v.S != "" {
		if p, ok := expand(e.sys, v.S); ok {
			return p
		}
	}
	p, ok := expand(e.sys, `%USERPROFILE%\Downloads`)
	if !ok {
		return ""
	}
	return p
}

// installers lists old installer files in the root of Downloads. With del=true the ones
// not in skip go to the Recycle Bin, so they can be restored. Sub-folders are never entered.
func (e *Engine) installers(it CleanItem, del bool, skip map[string]bool, age time.Duration) CleanItem {
	dir := e.downloadsDir()
	if dir == "" || guardRoot(dir) != nil {
		return it
	}
	if age < installerAge {
		age = installerAge
	}
	cutoff := time.Now().Add(-age)
	ents, err := os.ReadDir(dir)
	if err != nil {
		return it
	}
	for _, en := range ents {
		p := filepath.Join(dir, en.Name())
		fi, err := os.Lstat(p)
		if err != nil || !fi.Mode().IsRegular() || !installerExt[strings.ToLower(filepath.Ext(p))] || fi.ModTime().After(cutoff) {
			continue
		}
		if del {
			if skip[strings.ToLower(p)] {
				continue
			}
			if err := e.sys.Recycle(p); err != nil {
				e.log("installers %s: %v", p, err)
				continue
			}
		}
		it.Bytes += fi.Size()
		it.Files++
		it.Parts = append(it.Parts, CleanPart{p, fi.Size(), 1})
	}
	if it.Files > 0 {
		it.Locations = []string{dir}
	}
	sort.Slice(it.Parts, func(i, j int) bool { return it.Parts[i].Bytes > it.Parts[j].Bytes })
	if del {
		e.log("cleanup %s: %d files, %d bytes to Recycle Bin", it.ID, it.Files, it.Bytes)
	}
	return it
}

// Program is an installed desktop program as Windows lists it in the uninstall registry.
type Program struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Publisher string `json:"publisher"`
	Version   string `json:"version"`
	Bytes     int64  `json:"bytes"`
	Installed string `json:"installed"` // yyyymmdd or empty
	Drive     string `json:"drive,omitempty"`
	Measured  bool   `json:"measured,omitempty"` // Windows had an impossible size, the folder was measured
	Icon      string `json:"icon,omitempty"`
	icon      string // DisplayIcon from the registry
	command   string
	perUser   bool
}

var uninstallRoots = []string{
	`HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`,
	`HKLM\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`,
	`HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall`,
}

// Programs returns removable desktop programs, biggest first. Updates and system
// components are left out, the same way Windows Settings hides them.
func (e *Engine) Programs() []Program {
	out := []Program{}
	seen := map[string]bool{}
	drives := e.sys.Drives()
	for _, root := range uninstallRoots {
		for _, sub := range e.sys.RegSubKeys(root) {
			key := root + `\` + sub
			v := map[string]RV{}
			for k, val := range e.sys.RegValues(key) {
				v[strings.ToLower(k)] = val
			}
			name := strings.TrimSpace(v["displayname"].S)
			cmd := strings.TrimSpace(v["uninstallstring"].S)
			if name == "" || cmd == "" || v["systemcomponent"].N == 1 || v["parentkeyname"].S != "" || v["releasetype"].S != "" {
				continue
			}
			k := strings.ToLower(name + "|" + v["displayversion"].S)
			if seen[k] {
				continue
			}
			seen[k] = true
			dir := e.installDir(v["installlocation"].S, v["displayicon"].S, cmd)
			out = append(out, Program{ID: key, Name: name, Publisher: v["publisher"].S, Version: v["displayversion"].S,
				Bytes: int64(v["estimatedsize"].N) * 1024, Installed: v["installdate"].S,
				icon: v["displayicon"].S, command: cmd, perUser: strings.HasPrefix(root, "HKCU")})
			checkSize(&out[len(out)-1], drives, dir)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Bytes != out[j].Bytes {
			return out[i].Bytes > out[j].Bytes
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

// installDir guesses the program's own folder; "" when the only guess is a shared one.
func (e *Engine) installDir(location, icon, cmd string) string {
	clean := func(p string) string { return strings.Trim(strings.TrimSpace(p), `"`) }
	if i := strings.LastIndex(icon, ","); i > 0 {
		icon = icon[:i]
	}
	for _, p := range []string{clean(location), filepath.Dir(clean(icon)), filepath.Dir(exeOf(cmd, e.sys.Env))} {
		// never walk a network path: an elevated process would sign in to it
		if p == "" || p == "." || !filepath.IsAbs(p) || strings.HasPrefix(p, `\\`) {
			continue
		}
		p = filepath.Clean(p)
		if filepath.Dir(p) == p || e.shared(p) {
			continue
		}
		if fi, err := os.Lstat(p); err == nil && fi.IsDir() {
			return p
		}
	}
	return ""
}

// shared reports folders that hold many programs: measuring one would not give a program's size.
func (e *Engine) shared(p string) bool {
	low := strings.ToLower(p)
	if w := strings.ToLower(e.sys.Env("SystemRoot")); w != "" && (low == w || strings.HasPrefix(low, w+string(filepath.Separator))) {
		return true
	}
	for _, v := range []string{"ProgramFiles", "ProgramFiles(x86)", "ProgramData", "LOCALAPPDATA", "APPDATA", "USERPROFILE"} {
		if d := e.sys.Env(v); d != "" && strings.EqualFold(p, filepath.Clean(d)) {
			return true
		}
	}
	return false
}

const bigProgram = 50 << 30

// checkSize replaces a size that cannot be true. Installers write EstimatedSize themselves and
// some are wrong by a factor of a thousand (D5 Launcher reported 589 GB on a 239 GB drive).
func checkSize(p *Program, drives []Drive, dir string) {
	d := driveOf(drives, dir)
	if dir != "" {
		p.Drive = d.Letter
	}
	impossible := d.Size > 0 && p.Bytes > d.Size-d.Free
	if !impossible && p.Bytes <= bigProgram {
		return
	}
	var measured int64
	if dir != "" {
		n := &dirNode{}
		walkDir(dir, n, &folderScan{}, make(chan struct{}, 8))
		measured = n.bytes
	}
	switch {
	case measured > 0 && (impossible || measured < p.Bytes/10):
		p.Bytes, p.Measured = measured, true
	case impossible:
		p.Bytes = 0 // "unknown" is better than a made up number
	}
}

// Uninstall starts the program's own uninstaller and reports how: "uninstaller" or
// "settings". VEXORA often runs elevated, and a per-user entry is writable without
// elevation, so its command is never executed: Windows Settings is opened instead.
func (e *Engine) Uninstall(id string) (string, error) {
	for _, p := range e.Programs() {
		if p.ID != id {
			continue
		}
		if !p.perUser && e.sys.IsAdmin() {
			if err := e.sys.Launch(p.command); err == nil {
				e.log("uninstall started: %s", p.Name)
				return "uninstaller", nil
			} else {
				e.log("uninstall %s: %v", p.Name, err)
			}
		}
		return "settings", e.sys.Open("ms-settings:appsfeatures")
	}
	return "", errors.New("program not found")
}

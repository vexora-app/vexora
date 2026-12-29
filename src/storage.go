package main

// Where the space of the system drive went, in the few groups Windows users know.
// Read only; it shares the folder scan with "Large folders".

import (
	"errors"
	"path/filepath"
	"strings"
)

type StorageView struct {
	Scanning bool   `json:"scanning"`
	Scanned  int64  `json:"scanned"` // bytes counted so far
	Letter   string `json:"letter"`
	Label    string `json:"label,omitempty"`
	Size     int64  `json:"size"`
	Used     int64  `json:"used"`
	Programs int64  `json:"programs"`
	Yours    int64  `json:"yours"`
	Windows  int64  `json:"windows"`
	Clean    int64  `json:"clean"` // what Cleanup can remove, taken out of the groups above
	Other    int64  `json:"other"`
}

// demoStorage lets the demo build show a drive of a believable size; its test files are tiny.
type demoStorage interface {
	demoSizes() (programs, yours, windows int64, ok bool)
}

const (
	inOther = iota
	inPrograms
	inYours
	inWindows
)

// storageGroup sorts a path relative to the drive root.
func storageGroup(rel string) int {
	p := strings.Split(strings.ToLower(filepath.ToSlash(rel)), "/")
	switch p[0] {
	case "windows":
		return inWindows
	case "program files", "program files (x86)", "programdata":
		return inPrograms
	case "users":
		if len(p) > 2 && p[2] == "appdata" {
			return inPrograms
		}
		return inYours
	}
	return inOther
}

func treeGroups(t *dirNode) (g [4]int64) {
	g[inWindows] = t.own // pagefile, hibernation file
	for _, k := range t.kids {
		if !strings.EqualFold(k.name, "users") {
			g[storageGroup(k.name)] += k.bytes
			continue
		}
		g[inYours] += k.bytes
		for _, u := range k.kids {
			for _, d := range u.kids {
				if strings.EqualFold(d.name, "AppData") {
					g[inYours] -= d.bytes
					g[inPrograms] += d.bytes
				}
			}
		}
	}
	return g
}

// Storage reports the system drive. parts and bin are what the cleanup scan found; they move
// from their group into Clean, so no byte is counted twice.
func (e *Engine) Storage(parts []CleanPart, bin int64, rescan bool) (StorageView, error) {
	d, ok := e.drive("")
	if !ok {
		return StorageView{}, errors.New("drive not found")
	}
	v := StorageView{Letter: d.Letter, Label: d.Label, Size: d.Size, Used: d.Size - d.Free}
	var g [4]int64
	demo := false
	if ds, is := e.sys.(demoStorage); is {
		g[inPrograms], g[inYours], g[inWindows], demo = ds.demoSizes()
	}
	if !demo {
		f, err := e.Folders(d.Letter, "", rescan)
		if err != nil {
			return v, err
		}
		if f.Scanning {
			v.Scanning, v.Scanned = true, f.Bytes
			return v, nil
		}
		sc := e.folders.scan(filepath.Clean(d.root))
		sc.mu.Lock()
		if sc.tree != nil {
			g = treeGroups(sc.tree)
		}
		sc.mu.Unlock()
	}
	for _, p := range parts {
		if p.Bytes <= 0 || driveOf(e.sys.Drives(), p.Path).Letter != d.Letter {
			continue
		}
		rel, err := filepath.Rel(filepath.Clean(d.root), filepath.Clean(p.Path))
		if err != nil || strings.HasPrefix(rel, "..") {
			continue
		}
		v.Clean += p.Bytes
		if i := storageGroup(rel); i != inOther {
			g[i] = max(0, g[i]-p.Bytes)
		}
	}
	v.Clean = min(v.Clean+max(0, bin), v.Used)
	// Windows keeps hard links in WinSxS, so folder sizes can add up to more than the drive uses.
	over := g[inPrograms] + g[inYours] + g[inWindows] + v.Clean - v.Used
	for _, i := range []int{inWindows, inPrograms, inYours} {
		if over <= 0 {
			break
		}
		cut := min(over, g[i])
		g[i], over = g[i]-cut, over-cut
	}
	v.Programs, v.Yours, v.Windows = g[inPrograms], g[inYours], g[inWindows]
	v.Other = max(0, v.Used-v.Programs-v.Yours-v.Windows-v.Clean)
	return v, nil
}

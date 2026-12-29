package main

// Drives and the programs on them. Read only.

import (
	"path/filepath"
	"strings"
)

// Drive is one fixed (internal) drive.
type Drive struct {
	Letter string `json:"letter"` // "C:"
	Label  string `json:"label,omitempty"`
	Size   int64  `json:"size"`
	Free   int64  `json:"free"`
	System bool   `json:"system"`
	root   string // folder that stands for the drive: "C:\"
}

func (e *Engine) Drives() []Drive {
	d := e.sys.Drives()
	if d == nil {
		d = []Drive{}
	}
	return d
}

// drive finds a fixed drive by letter; "" means the system drive.
func (e *Engine) drive(letter string) (Drive, bool) {
	for _, d := range e.sys.Drives() {
		if (letter == "" && d.System) || strings.EqualFold(d.Letter, letter) {
			return d, true
		}
	}
	return Drive{}, false
}

// driveOf is the fixed drive that holds path, or the system drive when none does.
func driveOf(drives []Drive, path string) Drive {
	var best, system Drive
	p := strings.ToLower(filepath.Clean(path))
	for _, d := range drives {
		if d.System {
			system = d
		}
		r := strings.ToLower(strings.TrimRight(d.root, `\/`))
		if r != "" && len(d.root) > len(best.root) && (p == r || strings.HasPrefix(p, r+string(filepath.Separator))) {
			best = d
		}
	}
	if best.Letter == "" {
		return system
	}
	return best
}

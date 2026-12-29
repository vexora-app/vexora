package main

// Icons of startup entries, taken from the program files themselves.

import (
	"path/filepath"
	"strings"
)

// exeOf extracts the program file from a command line, "" when there is none.
func exeOf(cmd string, env func(string) string) string {
	s := strings.TrimSpace(cmd)
	for n := 0; n < 4; n++ {
		i := strings.IndexByte(s, '%')
		if i < 0 {
			break
		}
		j := strings.IndexByte(s[i+1:], '%')
		if j < 0 {
			break
		}
		v := env(s[i+1 : i+1+j])
		if v == "" {
			break
		}
		s = s[:i] + v + s[i+j+2:]
	}
	if strings.HasPrefix(s, `"`) {
		if j := strings.IndexByte(s[1:], '"'); j >= 0 {
			return s[1 : j+1]
		}
		return ""
	}
	low := strings.ToLower(s)
	for _, ext := range []string{".exe", ".lnk"} {
		if i := strings.Index(low, ext); i >= 0 {
			return s[:i+len(ext)]
		}
	}
	return ""
}

// StartupWithIcons is Startup plus the icon of each entry's program.
func (e *Engine) StartupWithIcons() []StartupItem {
	items := e.Startup()
	paths := make([]string, len(items))
	for i, it := range items {
		p := it.Command // a Startup folder entry is the file itself
		if it.Source == "HKCU" || it.Source == "HKLM" {
			p = exeOf(it.Command, e.sys.Env)
		}
		// never touch a network path: an elevated process would sign in to it
		if filepath.IsAbs(p) && !strings.HasPrefix(p, `\\`) {
			paths[i] = p
		}
	}
	for i, icon := range e.sys.Icons(paths) {
		if i < len(items) {
			items[i].Icon = icon
		}
	}
	return items
}

// ProgramsWithIcons is Programs plus the icon Windows shows for each one. Only the
// biggest are asked for: the paths travel on a command line with a length limit.
func (e *Engine) ProgramsWithIcons() []Program {
	items := e.Programs()
	paths := make([]string, min(len(items), 100))
	for i := range paths {
		p := items[i].icon // "C:\app\app.exe,0"
		if j := strings.LastIndex(p, ","); j > 0 {
			p = p[:j]
		}
		p = strings.Trim(strings.TrimSpace(p), `"`)
		if filepath.IsAbs(p) && !strings.HasPrefix(p, `\\`) {
			paths[i] = p
		}
	}
	for i, icon := range e.sys.Icons(paths) {
		if i < len(paths) {
			items[i].Icon = icon
		}
	}
	return items
}

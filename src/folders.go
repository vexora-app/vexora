package main

// "What takes space": sizes of folders on a fixed drive. Read only: nothing here
// deletes, moves or lists the names of personal files; a folder can only be opened in Explorer.

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

type dirNode struct {
	name   string
	bytes  int64 // everything below
	own    int64 // files directly here
	ownN   int
	denied int // folders below (or this one) that could not be read
	kids   []*dirNode
}

type folderScan struct {
	mu          sync.Mutex
	root        string
	tree        *dirNode // nil while scanning
	scanning    bool
	bytes, seen atomic.Int64
}

// folderSet keeps one scan per drive, so switching drives does not throw results away.
type folderSet struct {
	mu     sync.Mutex
	byRoot map[string]*folderScan
}

func (fs *folderSet) scan(root string) *folderScan {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.byRoot == nil {
		fs.byRoot = map[string]*folderScan{}
	}
	if fs.byRoot[root] == nil {
		fs.byRoot[root] = &folderScan{root: root}
	}
	return fs.byRoot[root]
}

func (fs *folderSet) find(path string) (n *dirNode, real string) {
	fs.mu.Lock()
	all := make([]*folderScan, 0, len(fs.byRoot))
	for _, sc := range fs.byRoot {
		all = append(all, sc)
	}
	fs.mu.Unlock()
	for _, sc := range all {
		sc.mu.Lock()
		k, r := sc.find(path)
		sc.mu.Unlock()
		if k != nil {
			return k, r
		}
	}
	return nil, ""
}

type FolderRow struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
	Kids  int    `json:"kids"`
	Note  string `json:"note,omitempty"`
}

type FolderView struct {
	Scanning bool        `json:"scanning"`
	Root     string      `json:"root"`
	Path     string      `json:"path"`
	Bytes    int64       `json:"bytes"`
	Files    int64       `json:"files"`
	Own      int64       `json:"own"`
	OwnN     int         `json:"ownN"`
	Denied   int         `json:"denied"`
	Rows     []FolderRow `json:"rows"`
}

func walkDir(path string, n *dirNode, sc *folderScan, slots chan struct{}) {
	ents, err := os.ReadDir(path)
	if err != nil {
		n.denied = 1
	}
	var wg sync.WaitGroup
	for _, en := range ents {
		// Junctions and symlinks are not directories here, so they are never followed.
		if en.IsDir() {
			// Windows drops a trailing dot or space, so such a path would read and open a sibling.
			if strings.TrimRight(en.Name(), ". ") != en.Name() {
				n.denied++
				continue
			}
			kid, p := &dirNode{name: en.Name()}, filepath.Join(path, en.Name())
			n.kids = append(n.kids, kid)
			select {
			case slots <- struct{}{}:
				wg.Add(1)
				go func() { defer wg.Done(); walkDir(p, kid, sc, slots); <-slots }()
			default:
				walkDir(p, kid, sc, slots)
			}
			continue
		}
		if !en.Type().IsRegular() {
			continue
		}
		fi, err := en.Info()
		if err != nil || onlineOnly(fi) {
			continue
		}
		n.own += fi.Size()
		n.ownN++
		sc.bytes.Add(fi.Size())
		sc.seen.Add(1)
	}
	wg.Wait()
	n.bytes = n.own
	for _, k := range n.kids {
		n.bytes += k.bytes
		n.denied += k.denied
	}
	sort.Slice(n.kids, func(i, j int) bool { return n.kids[i].bytes > n.kids[j].bytes })
}

func (e *Engine) driveRoot() string {
	d := e.sys.Env("SystemDrive")
	if d == "" {
		return ""
	}
	return strings.TrimRight(d, `\/`) + string(filepath.Separator)
}

// find returns the scanned folder at path and its real spelling; only scanned folders exist for it.
func (sc *folderScan) find(path string) (*dirNode, string) {
	if sc.tree == nil {
		return nil, ""
	}
	if path == "" {
		return sc.tree, sc.root
	}
	rel, err := filepath.Rel(sc.root, path)
	if err != nil {
		return nil, ""
	}
	n, real := sc.tree, sc.root
	if rel == "." {
		return n, real
	}
next:
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		for _, k := range n.kids {
			if strings.EqualFold(k.name, part) {
				n, real = k, filepath.Join(real, k.name)
				continue next
			}
		}
		return nil, ""
	}
	return n, real
}

// driveNote explains folders of the system drive; other drives hold only the user's own things.
func driveNote(d Drive, rel string) string {
	n := folderNote(rel)
	if !d.System && n != "bin" && n != "restore" {
		return ""
	}
	return n
}

// folderNote names the folders a newcomer should not touch by hand, or can clear safely elsewhere.
func folderNote(rel string) string {
	p := strings.Split(strings.ToLower(filepath.ToSlash(rel)), "/")
	switch {
	case len(p) == 1:
		return map[string]string{"windows": "windows", "program files": "programs", "program files (x86)": "programs",
			"programdata": "appdata", "users": "users", "$recycle.bin": "bin", "system volume information": "restore"}[p[0]]
	case len(p) == 3 && p[0] == "users":
		return map[string]string{"appdata": "appdata", "downloads": "yours", "documents": "yours", "pictures": "yours",
			"videos": "yours", "desktop": "yours", "music": "yours"}[p[2]]
	}
	return ""
}

// Folders returns one level of the scanned drive and starts the scan when there is none yet.
func (e *Engine) Folders(letter, path string, rescan bool) (FolderView, error) {
	d, ok := e.drive(letter)
	if !ok {
		return FolderView{}, errors.New("drive not found")
	}
	root := filepath.Clean(d.root)
	sc := e.folders.scan(root)
	sc.mu.Lock()
	defer sc.mu.Unlock()
	if !sc.scanning && (rescan || sc.tree == nil) {
		sc.tree, sc.scanning = nil, true
		sc.bytes.Store(0)
		sc.seen.Store(0)
		go func(root string) {
			n := &dirNode{}
			walkDir(root, n, sc, make(chan struct{}, 16))
			sc.mu.Lock()
			sc.tree, sc.scanning = n, false
			sc.mu.Unlock()
		}(sc.root)
	}
	v := FolderView{Scanning: sc.scanning, Root: sc.root, Bytes: sc.bytes.Load(), Files: sc.seen.Load(), Rows: []FolderRow{}}
	if sc.scanning {
		return v, nil
	}
	n, real := sc.find(path)
	if n == nil {
		n, real = sc.tree, sc.root
	}
	v.Path, v.Bytes, v.Own, v.OwnN, v.Denied = real, n.bytes, n.own, n.ownN, n.denied
	for _, k := range n.kids {
		p := filepath.Join(real, k.name)
		rel, _ := filepath.Rel(sc.root, p)
		v.Rows = append(v.Rows, FolderRow{Name: k.name, Path: p, Bytes: k.bytes, Kids: len(k.kids), Note: driveNote(d, rel)})
	}
	return v, nil
}

// OpenFolder shows a scanned folder in Explorer. The trailing separator keeps ShellExecute
// from starting a program that happens to share the folder's name.
func (e *Engine) OpenFolder(path string) error {
	if path == "" {
		return errors.New("folder not found, scan again")
	}
	n, real := e.folders.find(path)
	if n == nil {
		return errors.New("folder not found, scan again")
	}
	if fi, err := os.Lstat(real); err != nil || !fi.IsDir() {
		return errors.New("folder not found, scan again")
	}
	return e.sys.Open(strings.TrimRight(real, `\/`) + string(filepath.Separator))
}

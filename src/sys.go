package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const Version = "2.0.0"

// AppName is the product name shown to users; internal names (module, data folder) stay stable.
const AppName = "VEXORA"

// RV is a registry value in a portable form.
// T: dword | qword | sz | expand | binary (S = hex) | multi (S = lines joined by \n)
type RV struct {
	T string `json:"t"`
	S string `json:"s,omitempty"`
	N uint64 `json:"n,omitempty"`
}

func DW(n uint64) *RV  { return &RV{T: "dword", N: n} }
func SZ(s string) *RV  { return &RV{T: "sz", S: s} }
func BIN(h string) *RV { return &RV{T: "binary", S: strings.ToLower(h)} }

func (v RV) numeric() bool { return v.T == "dword" || v.T == "qword" }

func (v RV) Equal(o RV) bool {
	if v.numeric() && o.numeric() {
		return v.N == o.N
	}
	if v.numeric() != o.numeric() {
		return false
	}
	if v.T == "binary" || o.T == "binary" {
		return strings.EqualFold(v.S, o.S)
	}
	return v.S == o.S
}

func (v RV) String() string {
	if v.numeric() {
		if v.N > 9 {
			return fmt.Sprintf("%d (0x%x)", v.N, v.N)
		}
		return fmt.Sprintf("%d", v.N)
	}
	if v.T == "binary" {
		if len(v.S) > 24 {
			return v.S[:24] + "…"
		}
		return v.S
	}
	return `"` + v.S + `"`
}

// Sys is everything the engine needs from the operating system.
// The Windows build talks to the real machine; other builds use an in-memory fake
// so the engine and the interface can be developed and tested anywhere.
type Sys interface {
	RegGet(key, name string) (RV, bool, error)
	RegSet(key, name string, v RV) error
	RegDel(key, name string) error
	RegKeyExists(key string) bool
	RegSubKeys(key string) []string
	RegValues(key string) map[string]RV
	Run(name string, args ...string) (out string, code int, err error)
	IsAdmin() bool
	Env(name string) string
	DataDir() string
	Discover() SystemInfo
	// Drives lists the fixed drives with their size and free space.
	Drives() []Drive
	// Icons returns the icon of each program file as a PNG data URI, "" when there is none.
	Icons(paths []string) []string
	ProcessRunning(exe string) bool
	Counters() Counters
	TimerResolutionMs() float64
	RecycleBin() (bytes int64, items int64)
	EmptyRecycleBin() error
	Open(target string) error
	// Recycle moves one file to the Recycle Bin.
	Recycle(path string) error
	// Launch starts a command line and does not wait for it.
	Launch(cmdline string) error
	// ProcAffinity returns the affinity mask of the first running process with this image name and the system mask.
	ProcAffinity(exe string) (proc, system uint64, err error)
	SetProcAffinity(exe string, mask uint64) error
	// Ping sends n ICMP echo requests to an IPv4 address; each sample is a round trip in ms or -1 when lost.
	Ping(ip string, n, timeoutMs int) []float64
	// DNSQuery times one lookup of host against one DNS server, in ms.
	DNSQuery(server, host string) (float64, error)
}

type GPU struct {
	Name       string `json:"name"`
	Driver     string `json:"driver"`
	DriverDate string `json:"driverDate"`
	VRAMMB     int    `json:"vramMB"`
	Link       int    `json:"link,omitempty"`    // current PCIe link width, 0 = unknown
	LinkMax    int    `json:"linkMax,omitempty"` // widest link the card supports
}
type Stick struct {
	CapGB      float64 `json:"capGB"`
	Speed      int     `json:"speed"`
	Configured int     `json:"configured"`
	Part       string  `json:"part"`
	Type       int     `json:"type"` // SMBIOSMemoryType: 26 DDR4, 34 DDR5
}
type Disk struct {
	Name   string  `json:"name"`
	Media  string  `json:"media"` // SSD | HDD | ?
	Bus    string  `json:"bus"`
	SizeGB float64 `json:"sizeGB"`
	Health string  `json:"health"`
}
type Vol struct {
	Letter string  `json:"letter"`
	FreeGB float64 `json:"freeGB"`
	SizeGB float64 `json:"sizeGB"`
	Media  string  `json:"media"`
}
type Display struct {
	W     int `json:"w"`
	H     int `json:"h"`
	Hz    int `json:"hz"`
	MaxHz int `json:"maxHz"`
}

type SystemInfo struct {
	OS            string  `json:"os"`
	Build         string  `json:"build"`
	BuildNum      int     `json:"buildNum"`
	Win11         bool    `json:"win11"`
	CPU           string  `json:"cpu"`
	Cores         int     `json:"cores"`
	Threads       int     `json:"threads"`
	Hybrid        bool    `json:"hybrid"`
	GPUs          []GPU   `json:"gpus"`
	RAMGB         float64 `json:"ramGB"`
	Sticks        []Stick `json:"sticks"`
	Board         string  `json:"board"`
	BIOS          string  `json:"bios"`
	Disks         []Disk  `json:"disks"`
	Volumes       []Vol   `json:"volumes"`
	Display       Display `json:"display"`
	Battery       bool    `json:"battery"`
	VBS           bool    `json:"vbs"`
	HVCI          bool    `json:"hvci"`
	PendingReboot bool    `json:"pendingReboot"`
	UptimeH       float64 `json:"uptimeH"`
	HiberGB       float64 `json:"hiberGB"`
	Admin         bool    `json:"admin"`
	Err           string  `json:"err,omitempty"`
}

// Counters is a cheap point-in-time sample of system activity.
type Counters struct {
	IdleNs, KernelNs, UserNs uint64 // cumulative, all CPUs
	DpcNs, IntrNs            uint64 // cumulative, all CPUs
	MemUsedMB, MemTotalMB    uint64
	Processes                int
}

func hkcuOnly(key string) bool { return strings.HasPrefix(strings.ToUpper(key), "HKCU\\") }

// dataDirIn picks the app data folder under base. Data from the WinTuner era is kept in place.
func dataDirIn(base string) string {
	old := filepath.Join(base, "WinTuner")
	if fi, err := os.Stat(old); err == nil && fi.IsDir() {
		return old
	}
	return filepath.Join(base, AppName)
}

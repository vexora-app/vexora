//go:build windows && !fake

package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type winSys struct{}

var (
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	ntdll    = windows.NewLazySystemDLL("ntdll.dll")

	pSleep                    = kernel32.NewProc("Sleep")
	pGlobalMemoryStatusEx     = kernel32.NewProc("GlobalMemoryStatusEx")
	pEnumDisplaySettingsW     = user32.NewProc("EnumDisplaySettingsW")
	pSHQueryRecycleBinW       = shell32.NewProc("SHQueryRecycleBinW")
	pSHEmptyRecycleBinW       = shell32.NewProc("SHEmptyRecycleBinW")
	pSHFileOperationW         = shell32.NewProc("SHFileOperationW")
	pNtQueryTimerResolution   = ntdll.NewProc("NtQueryTimerResolution")
	pNtQuerySystemInformation = ntdll.NewProc("NtQuerySystemInformation")
)

func splitKey(key string) (registry.Key, string, error) {
	i := strings.IndexByte(key, '\\')
	if i < 0 {
		return 0, "", errors.New("bad registry key: " + key)
	}
	switch strings.ToUpper(key[:i]) {
	case "HKLM":
		return registry.LOCAL_MACHINE, key[i+1:], nil
	case "HKCU":
		return registry.CURRENT_USER, key[i+1:], nil
	}
	return 0, "", errors.New("unsupported registry root: " + key)
}

func readVal(k registry.Key, name string) (RV, bool, error) {
	_, typ, err := k.GetValue(name, nil)
	if err == registry.ErrNotExist {
		return RV{}, false, nil
	}
	if err != nil && err != registry.ErrShortBuffer {
		return RV{}, false, err
	}
	switch typ {
	case registry.DWORD, registry.QWORD:
		n, _, err := k.GetIntegerValue(name)
		t := "dword"
		if typ == registry.QWORD {
			t = "qword"
		}
		return RV{T: t, N: n}, err == nil, err
	case registry.SZ, registry.EXPAND_SZ:
		s, _, err := k.GetStringValue(name)
		t := "sz"
		if typ == registry.EXPAND_SZ {
			t = "expand"
		}
		return RV{T: t, S: s}, err == nil, err
	case registry.MULTI_SZ:
		ss, _, err := k.GetStringsValue(name)
		return RV{T: "multi", S: strings.Join(ss, "\n")}, err == nil, err
	default:
		b, _, err := k.GetBinaryValue(name)
		return RV{T: "binary", S: hex.EncodeToString(b)}, err == nil, err
	}
}

func (winSys) RegGet(key, name string) (RV, bool, error) {
	root, path, err := splitKey(key)
	if err != nil {
		return RV{}, false, err
	}
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err == registry.ErrNotExist {
		return RV{}, false, nil
	}
	if err != nil {
		return RV{}, false, err
	}
	defer k.Close()
	return readVal(k, name)
}

func (winSys) RegSet(key, name string, v RV) error {
	root, path, err := splitKey(key)
	if err != nil {
		return err
	}
	k, _, err := registry.CreateKey(root, path, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	switch v.T {
	case "dword":
		return k.SetDWordValue(name, uint32(v.N))
	case "qword":
		return k.SetQWordValue(name, v.N)
	case "sz":
		return k.SetStringValue(name, v.S)
	case "expand":
		return k.SetExpandStringValue(name, v.S)
	case "multi":
		return k.SetStringsValue(name, strings.Split(v.S, "\n"))
	case "binary":
		b, err := hex.DecodeString(v.S)
		if err != nil {
			return err
		}
		return k.SetBinaryValue(name, b)
	}
	return errors.New("unsupported value type " + v.T)
}

func (winSys) RegDel(key, name string) error {
	root, path, err := splitKey(key)
	if err != nil {
		return err
	}
	k, err := registry.OpenKey(root, path, registry.SET_VALUE|registry.QUERY_VALUE)
	if err == registry.ErrNotExist {
		return nil
	}
	if err != nil {
		return err
	}
	err = k.DeleteValue(name)
	empty := false
	if st, e2 := k.Stat(); e2 == nil {
		empty = st.SubKeyCount == 0 && st.ValueCount == 0
	}
	k.Close()
	if err != nil && err != registry.ErrNotExist {
		return err
	}
	// A key that exists only to hold a default value (the classic context menu switch)
	// must disappear together with that value, otherwise the switch stays half-on.
	if name == "" && empty {
		if registry.DeleteKey(root, path) == nil {
			if i := strings.LastIndexByte(path, '\\'); i > 0 {
				parent := path[:i]
				if pk, e3 := registry.OpenKey(root, parent, registry.QUERY_VALUE); e3 == nil {
					st, e4 := pk.Stat()
					pk.Close()
					if e4 == nil && st.SubKeyCount == 0 && st.ValueCount == 0 {
						_ = registry.DeleteKey(root, parent)
					}
				}
			}
		}
	}
	return nil
}

func (winSys) RegKeyExists(key string) bool {
	root, path, err := splitKey(key)
	if err != nil {
		return false
	}
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	k.Close()
	return true
}

func (winSys) RegSubKeys(key string) []string {
	root, path, err := splitKey(key)
	if err != nil {
		return nil
	}
	k, err := registry.OpenKey(root, path, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil
	}
	defer k.Close()
	names, _ := k.ReadSubKeyNames(-1)
	return names
}

func (winSys) RegValues(key string) map[string]RV {
	out := map[string]RV{}
	root, path, err := splitKey(key)
	if err != nil {
		return out
	}
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		return out
	}
	defer k.Close()
	names, _ := k.ReadValueNames(-1)
	for _, n := range names {
		if v, ok, _ := readVal(k, n); ok {
			out[n] = v
		}
	}
	return out
}

func runHidden(timeout time.Duration, stdin string, name string, args ...string) (string, int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return buf.String(), ee.ExitCode(), nil
		}
		return buf.String(), -1, err
	}
	return buf.String(), 0, nil
}

// sysTool resolves a Windows tool to its full System32 path, so an elevated run can
// never pick up a same-named program from the current directory or PATH.
func sysTool(name string) string {
	if strings.ContainsAny(name, `\/`) {
		return name
	}
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows`
	}
	p := filepath.Join(root, "System32", name+".exe")
	if strings.EqualFold(name, "powershell") {
		p = filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	}
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return name
}

func (winSys) Run(name string, args ...string) (string, int, error) {
	return runHidden(3*time.Minute, "", sysTool(name), args...)
}

func (winSys) IsAdmin() bool { return windows.GetCurrentProcessToken().IsElevated() }

func (winSys) Env(name string) string { return os.Getenv(name) }

func (winSys) DataDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	return dataDirIn(base)
}

func processList() []string {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	var out []string
	for err = windows.Process32First(snap, &pe); err == nil; err = windows.Process32Next(snap, &pe) {
		out = append(out, strings.ToLower(windows.UTF16ToString(pe.ExeFile[:])))
	}
	return out
}

func pidsOf(exe string) []uint32 {
	exe = strings.ToLower(exe)
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	var out []uint32
	for err = windows.Process32First(snap, &pe); err == nil; err = windows.Process32Next(snap, &pe) {
		if strings.ToLower(windows.UTF16ToString(pe.ExeFile[:])) == exe {
			out = append(out, pe.ProcessID)
		}
	}
	return out
}

var (
	procGetAffinity = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetProcessAffinityMask")
	procSetAffinity = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetProcessAffinityMask")
)

const processSetInformation = 0x0200

func (winSys) ProcAffinity(exe string) (uint64, uint64, error) {
	pids := pidsOf(exe)
	if len(pids) == 0 {
		return 0, 0, fmt.Errorf("%s is not running", exe)
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pids[0])
	if err != nil {
		return 0, 0, err
	}
	defer windows.CloseHandle(h)
	var pm, sm uintptr
	if r, _, e := procGetAffinity.Call(uintptr(h), uintptr(unsafe.Pointer(&pm)), uintptr(unsafe.Pointer(&sm))); r == 0 {
		return 0, 0, e
	}
	return uint64(pm), uint64(sm), nil
}

func (winSys) SetProcAffinity(exe string, mask uint64) error {
	pids := pidsOf(exe)
	if len(pids) == 0 {
		return fmt.Errorf("%s is not running", exe)
	}
	var last error
	for _, pid := range pids {
		h, err := windows.OpenProcess(processSetInformation|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
		if err != nil {
			last = err
			continue
		}
		if r, _, e := procSetAffinity.Call(uintptr(h), uintptr(mask)); r == 0 {
			last = e
		}
		windows.CloseHandle(h)
	}
	return last
}

func (winSys) ProcessRunning(exe string) bool {
	exe = strings.ToLower(exe)
	for _, p := range processList() {
		if p == exe {
			return true
		}
	}
	return false
}

type memStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

type procPerfInfo struct { // SYSTEM_PROCESSOR_PERFORMANCE_INFORMATION
	Idle, Kernel, User, Dpc, Interrupt int64
	InterruptCount                     uint32
	_                                  uint32
}

func (winSys) Counters() Counters {
	var c Counters
	buf := make([]procPerfInfo, 256)
	var ret uint32
	st, _, _ := pNtQuerySystemInformation.Call(8, uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf))*unsafe.Sizeof(buf[0]), uintptr(unsafe.Pointer(&ret)))
	if st == 0 {
		n := int(uintptr(ret) / unsafe.Sizeof(buf[0]))
		for i := 0; i < n && i < len(buf); i++ {
			c.IdleNs += uint64(buf[i].Idle) * 100
			c.KernelNs += uint64(buf[i].Kernel) * 100 // includes idle, DPC and interrupt time
			c.UserNs += uint64(buf[i].User) * 100
			c.DpcNs += uint64(buf[i].Dpc) * 100
			c.IntrNs += uint64(buf[i].Interrupt) * 100
		}
	}
	var ms memStatusEx
	ms.Length = uint32(unsafe.Sizeof(ms))
	if r, _, _ := pGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&ms))); r != 0 {
		c.MemTotalMB = ms.TotalPhys >> 20
		c.MemUsedMB = (ms.TotalPhys - ms.AvailPhys) >> 20
	}
	c.Processes = len(processList())
	return c
}

func (winSys) TimerResolutionMs() float64 {
	var min, max, cur uint32
	st, _, _ := pNtQueryTimerResolution.Call(uintptr(unsafe.Pointer(&min)), uintptr(unsafe.Pointer(&max)), uintptr(unsafe.Pointer(&cur)))
	if st != 0 {
		return 0
	}
	return float64(cur) / 10000
}

func sleepSamples(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		t := time.Now()
		pSleep.Call(1)
		out[i] = float64(time.Since(t).Nanoseconds()) / 1e6
	}
	return out
}

type shQueryRBInfo struct {
	Size     uint32
	_        uint32
	Bytes    int64
	NumItems int64
}

func (winSys) RecycleBin() (int64, int64) {
	var q shQueryRBInfo
	q.Size = uint32(unsafe.Sizeof(q))
	if hr, _, _ := pSHQueryRecycleBinW.Call(0, uintptr(unsafe.Pointer(&q))); hr != 0 {
		return 0, 0
	}
	return q.Bytes, q.NumItems
}

func (winSys) EmptyRecycleBin() error {
	hr, _, _ := pSHEmptyRecycleBinW.Call(0, 0, 7) // no confirmation, no progress UI, no sound
	if int32(hr) < 0 {
		return fmt.Errorf("SHEmptyRecycleBin: 0x%08x", uint32(hr))
	}
	return nil
}

type shFileOp struct {
	Hwnd    uintptr
	Func    uint32
	From    *uint16
	To      *uint16
	Flags   uint16
	Aborted int32
	NameMap uintptr
	Title   *uint16
}

func (winSys) Recycle(path string) error {
	from, err := windows.UTF16FromString(path)
	if err != nil {
		return err
	}
	from = append(from, 0) // the list is closed by a second zero
	// FO_DELETE with ALLOWUNDO, quiet, and a warning instead of a silent permanent delete for oversized files
	op := shFileOp{Func: 3, From: &from[0], Flags: 0x40 | 0x4 | 0x10 | 0x400 | 0x4000}
	if r, _, _ := pSHFileOperationW.Call(uintptr(unsafe.Pointer(&op))); r != 0 {
		return fmt.Errorf("SHFileOperation: 0x%x", r)
	}
	if op.Aborted != 0 {
		return errors.New("cancelled")
	}
	return nil
}

func (winSys) Launch(cmdline string) error {
	arg, err := windows.UTF16PtrFromString(cmdline)
	if err != nil {
		return err
	}
	si := windows.StartupInfo{Cb: uint32(unsafe.Sizeof(windows.StartupInfo{}))}
	var pi windows.ProcessInformation
	if err := windows.CreateProcess(nil, arg, nil, nil, false, 0, nil, nil, &si, &pi); err != nil {
		return err
	}
	_ = windows.CloseHandle(pi.Thread)
	_ = windows.CloseHandle(pi.Process)
	return nil
}

func (winSys) Open(target string) error {
	t, _ := windows.UTF16PtrFromString(target)
	verb, _ := windows.UTF16PtrFromString("open")
	return windows.ShellExecute(0, verb, t, nil, nil, windows.SW_SHOWNORMAL)
}

// ---------- hardware and OS discovery ----------

type devMode struct { // DEVMODEW, display variant
	DeviceName       [32]uint16
	SpecVersion      uint16
	DriverVersion    uint16
	Size             uint16
	DriverExtra      uint16
	Fields           uint32
	PositionX        int32
	PositionY        int32
	Orientation      uint32
	FixedOutput      uint32
	Color            int16
	Duplex           int16
	YResolution      int16
	TTOption         int16
	Collate          int16
	FormName         [32]uint16
	LogPixels        uint16
	BitsPerPel       uint32
	PelsWidth        uint32
	PelsHeight       uint32
	DisplayFlags     uint32
	DisplayFrequency uint32
	ICMMethod        uint32
	ICMIntent        uint32
	MediaType        uint32
	DitherType       uint32
	Reserved1        uint32
	Reserved2        uint32
	PanningWidth     uint32
	PanningHeight    uint32
}

func displayInfo() Display {
	var d Display
	var dm devMode
	dm.Size = uint16(unsafe.Sizeof(dm))
	const current = ^uintptr(0) // ENUM_CURRENT_SETTINGS
	if r, _, _ := pEnumDisplaySettingsW.Call(0, current, uintptr(unsafe.Pointer(&dm))); r == 0 {
		return d
	}
	d.W, d.H, d.Hz = int(dm.PelsWidth), int(dm.PelsHeight), int(dm.DisplayFrequency)
	d.MaxHz = d.Hz
	for i := uintptr(0); i < 4096; i++ {
		var m devMode
		m.Size = uint16(unsafe.Sizeof(m))
		if r, _, _ := pEnumDisplaySettingsW.Call(0, i, uintptr(unsafe.Pointer(&m))); r == 0 {
			break
		}
		if int(m.PelsWidth) == d.W && int(m.PelsHeight) == d.H && int(m.DisplayFrequency) > d.MaxHz {
			d.MaxHz = int(m.DisplayFrequency)
		}
	}
	return d
}

// flex accepts a JSON string or number: PowerShell serialises some enums either way.
type flex string

func (f *flex) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "null" {
		return nil
	}
	if strings.HasPrefix(s, `"`) {
		var v string
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		*f = flex(v)
		return nil
	}
	*f = flex(s)
	return nil
}

func (f flex) num() float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(string(f)), 64)
	return v
}

func (f flex) named(m map[string]string) string {
	if v, ok := m[string(f)]; ok {
		return v
	}
	return string(f)
}

const discoverPS = `$ErrorActionPreference='SilentlyContinue';[Console]::OutputEncoding=[Text.Encoding]::UTF8;$o=[ordered]@{};` +
	`$o.cpu=Get-CimInstance Win32_Processor|Select-Object -First 1 Name,NumberOfCores,NumberOfLogicalProcessors;` +
	`$o.gpu=@(Get-CimInstance Win32_VideoController|Select-Object Name,DriverVersion,@{n='Date';e={$_.DriverDate.ToString('yyyy-MM-dd')}});` +
	`$o.mem=@(Get-CimInstance Win32_PhysicalMemory|Select-Object Capacity,Speed,ConfiguredClockSpeed,PartNumber,SMBIOSMemoryType);` +
	`$o.board=Get-CimInstance Win32_BaseBoard|Select-Object Manufacturer,Product;` +
	`$o.bios=Get-CimInstance Win32_BIOS|Select-Object SMBIOSBIOSVersion,@{n='Date';e={$_.ReleaseDate.ToString('yyyy-MM-dd')}};` +
	`$o.os=Get-CimInstance Win32_OperatingSystem|Select-Object Caption;` +
	`$o.disk=@(Get-PhysicalDisk|Select-Object FriendlyName,@{n='Media';e={[string]$_.MediaType}},@{n='Bus';e={[string]$_.BusType}},Size,@{n='Health';e={[string]$_.HealthStatus}},DeviceId);` +
	`$o.vol=@(Get-CimInstance Win32_LogicalDisk -Filter 'DriveType=3'|Select-Object DeviceID,FreeSpace,Size);` +
	`$o.part=@(Get-Partition|Where-Object DriveLetter|Select-Object @{n='Letter';e={[string]$_.DriveLetter}},DiskNumber);` +
	`$o.bat=@(Get-CimInstance Win32_Battery).Count;` +
	`$o.dg=Get-CimInstance -Namespace root\Microsoft\Windows\DeviceGuard -ClassName Win32_DeviceGuard|Select-Object VirtualizationBasedSecurityStatus,SecurityServicesRunning;` +
	`$o.pcie=@(Get-PnpDevice -Class Display -PresentOnly|ForEach-Object{$i=$_.InstanceId;[pscustomobject]@{Name=[string]$_.FriendlyName;Cur=(Get-PnpDeviceProperty -InstanceId $i -KeyName DEVPKEY_PciDevice_CurrentLinkWidth).Data;Max=(Get-PnpDeviceProperty -InstanceId $i -KeyName DEVPKEY_PciDevice_MaxLinkWidth).Data}});` +
	`$o|ConvertTo-Json -Depth 4 -Compress` + "\r\nexit\r\n"

type psInfo struct {
	CPU struct {
		Name                      string
		NumberOfCores             flex
		NumberOfLogicalProcessors flex
	} `json:"cpu"`
	GPU []struct {
		Name, DriverVersion, Date string
	} `json:"gpu"`
	Mem []struct {
		Capacity, Speed, ConfiguredClockSpeed, SMBIOSMemoryType flex
		PartNumber                                              string
	} `json:"mem"`
	Board struct{ Manufacturer, Product string }   `json:"board"`
	BIOS  struct{ SMBIOSBIOSVersion, Date string } `json:"bios"`
	OS    struct{ Caption string }                 `json:"os"`
	Disk  []struct {
		FriendlyName             string
		Media, Bus, Health, Size flex
		DeviceId                 flex
	} `json:"disk"`
	Vol []struct {
		DeviceID        string
		FreeSpace, Size flex
	} `json:"vol"`
	Part []struct {
		Letter     string
		DiskNumber flex
	} `json:"part"`
	PCIe []struct {
		Name     string
		Cur, Max flex
	} `json:"pcie"`
	Bat flex `json:"bat"`
	DG  struct {
		VirtualizationBasedSecurityStatus flex
		SecurityServicesRunning           []flex
	} `json:"dg"`
}

var mediaNames = map[string]string{"3": "HDD", "4": "SSD", "5": "SCM", "0": "?", "Unspecified": "?"}
var busNames = map[string]string{"11": "SATA", "17": "NVMe", "7": "USB", "8": "RAID", "10": "SAS"}
var healthNames = map[string]string{"0": "Healthy", "1": "Warning", "2": "Unhealthy"}

func gpuVRAM(s Sys, name string) int {
	const cls = `HKLM\SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}`
	for _, sub := range s.RegSubKeys(cls) {
		if d, ok, _ := s.RegGet(cls+`\`+sub, "DriverDesc"); ok && d.S == name {
			if q, ok, _ := s.RegGet(cls+`\`+sub, "HardwareInformation.qwMemorySize"); ok && q.N > 0 {
				return int(q.N >> 20)
			}
		}
	}
	return 0
}

func (w winSys) Discover() SystemInfo {
	var si SystemInfo
	const cv = `HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion`
	if b, ok, _ := w.RegGet(cv, "CurrentBuildNumber"); ok {
		si.BuildNum, _ = strconv.Atoi(b.S)
		si.Build = b.S
		if u, ok, _ := w.RegGet(cv, "UBR"); ok {
			si.Build += "." + strconv.FormatUint(u.N, 10)
		}
		if d, ok, _ := w.RegGet(cv, "DisplayVersion"); ok {
			si.Build = d.S + " (" + si.Build + ")"
		}
	}
	si.Win11 = si.BuildNum >= 22000
	if ms, _, _ := kernel32.NewProc("GetTickCount64").Call(); ms > 0 {
		si.UptimeH = float64(ms) / 3.6e6
	}
	si.Display = displayInfo()
	si.PendingReboot = w.RegKeyExists(`HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired`) ||
		w.RegKeyExists(`HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending`)

	if fi, err := os.Stat(os.Getenv("SystemDrive") + `\hiberfil.sys`); err == nil {
		si.HiberGB = float64(fi.Size()) / (1 << 30)
	}

	out, code, err := runHidden(40*time.Second, discoverPS, sysTool("powershell"), "-NoProfile", "-NonInteractive", "-NoLogo", "-Command", "-")
	i := strings.Index(out, "{")
	j := strings.LastIndex(out, "}")
	if err != nil || i < 0 || j < i {
		si.Err = fmt.Sprintf("hardware query failed (exit %d): %v %.200s", code, err, strings.TrimSpace(out))
		return si
	}
	var p psInfo
	if err := json.Unmarshal([]byte(out[i:j+1]), &p); err != nil {
		si.Err = "hardware query: " + err.Error()
		return si
	}
	si.OS = strings.TrimSpace(strings.TrimPrefix(p.OS.Caption, "Microsoft "))
	si.CPU = strings.TrimSpace(p.CPU.Name)
	si.Cores, si.Threads = int(p.CPU.NumberOfCores.num()), int(p.CPU.NumberOfLogicalProcessors.num())
	si.Hybrid = si.Cores > 0 && si.Threads != si.Cores && si.Threads != si.Cores*2
	for _, g := range p.GPU {
		gpu := GPU{Name: g.Name, Driver: g.DriverVersion, DriverDate: g.Date, VRAMMB: gpuVRAM(w, g.Name)}
		for _, l := range p.PCIe {
			if strings.EqualFold(strings.TrimSpace(l.Name), strings.TrimSpace(g.Name)) {
				gpu.Link, gpu.LinkMax = int(l.Cur.num()), int(l.Max.num())
			}
		}
		si.GPUs = append(si.GPUs, gpu)
	}
	for _, m := range p.Mem {
		gb := m.Capacity.num() / (1 << 30)
		si.RAMGB += gb
		si.Sticks = append(si.Sticks, Stick{CapGB: gb, Speed: int(m.Speed.num()), Configured: int(m.ConfiguredClockSpeed.num()),
			Part: strings.TrimSpace(m.PartNumber), Type: int(m.SMBIOSMemoryType.num())})
	}
	si.Board = strings.TrimSpace(p.Board.Manufacturer + " " + p.Board.Product)
	si.BIOS = strings.TrimSpace(p.BIOS.SMBIOSBIOSVersion + " (" + p.BIOS.Date + ")")
	media := map[string]string{}
	for _, d := range p.Disk {
		m := d.Media.named(mediaNames)
		media[string(d.DeviceId)] = m
		si.Disks = append(si.Disks, Disk{Name: d.FriendlyName, Media: m, Bus: d.Bus.named(busNames),
			SizeGB: d.Size.num() / (1 << 30), Health: d.Health.named(healthNames)})
	}
	letter := map[string]string{}
	for _, pt := range p.Part {
		letter[strings.ToUpper(pt.Letter)] = media[string(pt.DiskNumber)]
	}
	for _, v := range p.Vol {
		si.Volumes = append(si.Volumes, Vol{Letter: v.DeviceID, FreeGB: v.FreeSpace.num() / (1 << 30), SizeGB: v.Size.num() / (1 << 30),
			Media: letter[strings.ToUpper(strings.TrimSuffix(v.DeviceID, ":"))]})
	}
	si.Battery = p.Bat.num() > 0
	si.VBS = p.DG.VirtualizationBasedSecurityStatus.num() == 2
	for _, s := range p.DG.SecurityServicesRunning {
		if s.num() == 2 {
			si.HVCI = true
		}
	}
	return si
}

// ---------- network ----------

var (
	iphlpapi         = windows.NewLazySystemDLL("iphlpapi.dll")
	pIcmpCreateFile  = iphlpapi.NewProc("IcmpCreateFile")
	pIcmpSendEcho    = iphlpapi.NewProc("IcmpSendEcho")
	pIcmpCloseHandle = iphlpapi.NewProc("IcmpCloseHandle")
)

// Ping uses the ICMP helper API, which works without administrator rights.
func (winSys) Ping(ip string, n, timeoutMs int) []float64 {
	a := net.ParseIP(ip).To4()
	if a == nil || n <= 0 {
		return nil
	}
	h, _, _ := pIcmpCreateFile.Call()
	if h == 0 || h == ^uintptr(0) {
		return nil
	}
	defer pIcmpCloseHandle.Call(h)
	addr := uint32(a[0]) | uint32(a[1])<<8 | uint32(a[2])<<16 | uint32(a[3])<<24 // IPAddr is stored in network byte order
	payload := []byte("vexora-latency-probe-32-bytes...")
	reply := make([]byte, 256) // ICMP_ECHO_REPLY (40 bytes on x64) + payload + 8
	out := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		if i > 0 {
			time.Sleep(120 * time.Millisecond)
		}
		t := time.Now()
		r, _, _ := pIcmpSendEcho.Call(h, uintptr(addr), uintptr(unsafe.Pointer(&payload[0])), uintptr(len(payload)), 0,
			uintptr(unsafe.Pointer(&reply[0])), uintptr(len(reply)), uintptr(timeoutMs))
		status := uint32(reply[4]) | uint32(reply[5])<<8 | uint32(reply[6])<<16 | uint32(reply[7])<<24
		if r == 0 || status != 0 {
			out = append(out, -1)
			continue
		}
		out = append(out, float64(time.Since(t).Microseconds())/1000)
	}
	return out
}

func (winSys) DNSQuery(server, host string) (float64, error) { return dnsQueryReal(server, host) }

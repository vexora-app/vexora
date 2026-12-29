//go:build !windows || fake

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// fakeSys simulates a Windows gaming PC in memory so the engine, the HTTP API
// and the interface can be exercised on any platform.
type fakeSys struct {
	recycled, launched []string
	mu                 sync.Mutex
	reg                map[string]map[string]RV // lower(key) -> name -> value
	power              map[string]uint64
	plan               string
	bcd                map[string]string
	admin              bool
	root               string
	procs              map[string]bool
	aff                map[string]uint64
	tcp                string          // receive window auto-tuning level
	apps               []string        // installed Store package names
	locked             map[string]bool // lower(key) guarded by Windows even for admins (UCPD)
	// test hooks: regErr makes RegGet fail for a key; wHook can fail a registry write ("set"/"del")
	regErr map[string]bool
	wHook  func(op, key, name string) error
	// runHook can fail a command: return handled=true to answer instead of the model
	runHook func(name string, args []string) (out string, code int, handled bool)
	// powerOther holds power values of schemes other than the seeded Balanced one (scheme|sub+setting);
	// a value missing there falls back to power (all schemes start from the same defaults)
	powerOther map[string]uint64
}

const fakeBalanced = "381b4222-f694-41f0-9685-ff5bb260df2e"

// powerKeyOf resolves SCHEME_CURRENT and tells whether the value lives in power (Balanced) or powerOther.
func (f *fakeSys) powerKeyOf(scheme, sub, set string) (string, bool) {
	if strings.EqualFold(scheme, "SCHEME_CURRENT") {
		scheme = f.plan
	}
	if strings.EqualFold(scheme, fakeBalanced) {
		return sub + set, true
	}
	return strings.ToLower(scheme) + "|" + sub + set, false
}

// Drives: the system drive is the fake root, the others are folders next to it.
func (f *fakeSys) Drives() []Drive {
	const g = 1 << 30
	return []Drive{
		{Letter: "C:", Size: 223 * g, Free: 21 * g, System: true, root: f.root},
		{Letter: "D:", Label: "Games", Size: 932 * g, Free: 512 * g, root: f.root + "-d"},
		{Letter: "F:", Label: "Data", Size: 466 * g, Free: 130 * g, root: f.root + "-f"},
	}
}
func (f *fakeSys) demoSizes() (int64, int64, int64, bool) {
	const g = 1 << 30
	return 61 * g, 74 * g, 38 * g, os.Getenv("WT_DEMO") != ""
}
func (f *fakeSys) Icons(paths []string) []string { return make([]string, len(paths)) }

const fakeEth = "{3F1C2A10-6B7D-4E21-9A55-0C1D2E3F4A5B}"

func lk(k string) string { return strings.ToLower(k) }

func newFakeSys(root string, admin bool) *fakeSys {
	f := &fakeSys{reg: map[string]map[string]RV{}, power: map[string]uint64{}, plan: fakeBalanced,
		powerOther: map[string]uint64{planHigh + "|" + subProc + setProcMin: 100},
		bcd:        map[string]string{"useplatformclock": "Yes"}, admin: admin, root: root, procs: map[string]bool{}}
	set := func(k, n string, v *RV) { _ = f.RegSet(k, n, *v) }
	for _, s := range []string{"DiagTrack", "dmwappushservice", "MapsBroker", "RemoteRegistry", "XblAuthManager", "XblGameSave",
		"XboxNetApiSvc", "XboxGipSvc", "WSearch", "Spooler", "Fax"} {
		set(svcRoot+s, "Start", DW(2))
	}
	set(svcRoot+"SysMain", "Start", DW(4))
	set(svcRoot+"MapsBroker", "DelayedAutostart", DW(1))
	set(kPrio, "Win32PrioritySeparation", DW(0x26))
	set(kSysProf, "NetworkThrottlingIndex", DW(0xffffffff))
	set(kSysProf, "SystemResponsiveness", DW(0))
	set(kThrottle, "PowerThrottlingOff", DW(1))
	set(`HKLM\SOFTWARE\Policies\Microsoft\Windows\GameDVR`, "AllowGameDVR", DW(0))
	set(kGameCfg, "GameDVR_Enabled", DW(1))
	set(kMouse, "MouseSpeed", SZ("1"))
	set(kMouse, "MouseThreshold1", SZ("6"))
	set(kMouse, "MouseThreshold2", SZ("10"))
	set(kAccess+"StickyKeys", "Flags", SZ("510"))
	set(kAccess+"ToggleKeys", "Flags", SZ("62"))
	set(kAccess+"Keyboard Response", "Flags", SZ("126"))
	set(kGfx, "HwSchMode", DW(1))
	set(kDG, "EnableVirtualizationBasedSecurity", DW(1))
	set(kHVCI, "Enabled", DW(1))
	set(powerKey, "HibernateEnabled", DW(1))
	set(kExpAdv, "HideFileExt", DW(1))
	set(`HKCU\Control Panel\Desktop`, "MenuShowDelay", SZ("400"))
	set(runHKCU, "Discord", SZ(`"C:\Users\me\AppData\Local\Discord\Update.exe" --processStart Discord.exe`))
	set(runHKCU, "Steam", SZ(`"C:\Program Files (x86)\Steam\steam.exe" -silent`))
	set(runHKCU, "MicrosoftEdgeAutoLaunch_5A1", SZ(`"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe" --no-startup-window`))
	set(runHKLM, "SecurityHealth", SZ(`%windir%\system32\SecurityHealthSystray.exe`))
	set(runHKLM, "RtkAudUService", SZ(`"C:\Windows\System32\RtkAudUService64.exe" -background`))
	set(run32, "SteelSeriesGG", SZ(`"C:\Program Files\SteelSeries\GG\SteelSeriesGG.exe" -dataPath="C:\ProgramData\SteelSeries\GG" -dbEnv=production -auto=true`))
	set(apprU+"Run", "Discord", BIN("030000000000000000000000"))
	set(tcpipIf+fakeEth, "TcpAckFrequency", DW(1))
	set(tcpipIf+fakeEth, "DhcpNameServer", SZ("192.168.1.254"))
	set(`HKLM\SOFTWARE\Policies\Microsoft\Windows\Psched`, "NonBestEffortLimit", DW(0))
	set(`HKLM\SYSTEM\CurrentControlSet\Control\SecureBoot\State`, "UEFISecureBootEnabled", DW(1))
	set(kMM, "PagingFiles", &RV{T: "multi", S: `?:\pagefile.sys`})
	f.tcp = "disabled"
	if os.Getenv("WT_FAKE_LOCK") != "" { // dev: simulate the UCPD-guarded widgets key
		f.locked = map[string]bool{lk(`HKLM\SOFTWARE\Policies\Microsoft\Dsh`): true}
	}
	f.apps = []string{"Microsoft.BingNews", "Microsoft.BingWeather", "Clipchamp.Clipchamp", "Microsoft.GetHelp", "Microsoft.WindowsCalculator",
		"Microsoft.MicrosoftSolitaireCollection", "king.com.CandyCrushSaga", "Microsoft.GamingApp", "Microsoft.XboxGamingOverlay", "Microsoft.Todos"}
	f.power[subProc+setParkMin] = 10
	f.power[subProc+setProcMin] = 5
	f.power[subUSB+setUSB] = 1
	f.power[subPCI+setASPM] = 2
	f.seed()
	return f
}

func (f *fakeSys) seed() {
	if os.Getenv("WT_DEMO") != "" {
		for i, p := range []struct {
			name, by string
			kb       uint64
		}{{"Adobe Creative Cloud", "Adobe", 4200000}, {"Epic Games Launcher", "Epic Games", 1300000}, {"Old Driver Updater", "Unknown", 180000}, {"7-Zip 24.08", "Igor Pavlov", 5600}, {"D5 Launcher", "D5 Inc.", 617425669}} {
			k := uninstallRoots[0] + `\demo` + strconv.Itoa(i)
			_ = f.RegSet(k, "DisplayName", *SZ(p.name))
			_ = f.RegSet(k, "Publisher", *SZ(p.by))
			_ = f.RegSet(k, "UninstallString", *SZ(`C:\demo\un.exe`))
			_ = f.RegSet(k, "EstimatedSize", *DW(p.kb))
		}
	}
	w := func(rel, content string, age time.Duration) {
		p := filepath.Join(f.root, filepath.FromSlash(rel))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if _, err := os.Stat(p); err == nil {
			return
		}
		_ = os.WriteFile(p, []byte(content), 0o644)
		t := time.Now().Add(-age)
		_ = os.Chtimes(p, t, t)
	}
	big := strings.Repeat("x", 1<<20)
	w("Users/me/AppData/Local/Temp/old/setup.log", big+big+big, 72*time.Hour)
	w("Users/me/AppData/Local/Temp/fresh.tmp", big, time.Minute)
	w("Windows/Temp/cab_1234.tmp", big+big, 96*time.Hour)
	w("Windows/SoftwareDistribution/Download/a/b/update.cab", strings.Repeat(big, 6), 400*time.Hour)
	if os.Getenv("WT_DEMO") != "" {
		w("Users/me/Downloads/old-driver-setup.exe", strings.Repeat(big, 9), 2000*time.Hour)
		w("Program Files/Epic Games/Fortnite/content.pak", strings.Repeat(big, 24), time.Hour)
		w("Users/me/Videos/clip.mp4", strings.Repeat(big, 14), time.Hour)
		w("Windows/System32/core.dll", strings.Repeat(big, 11), time.Hour)
		w("../"+filepath.Base(f.root)+"-d/SteamLibrary/steamapps/game.pak", strings.Repeat(big, 30), time.Hour)
		w("../"+filepath.Base(f.root)+"-d/Renders/scene.d5a", strings.Repeat(big, 12), time.Hour)
		w("../"+filepath.Base(f.root)+"-f/Archive/old.zip", strings.Repeat(big, 8), time.Hour)
	}
	w("Users/me/AppData/Local/CrashDumps/cs2.exe.1.dmp", strings.Repeat(big, 4), 200*time.Hour)
	w("Users/me/AppData/Local/NVIDIA/DXCache/abc.bin", big+big, 10*time.Hour)
	w("Users/me/AppData/Local/Microsoft/Windows/Explorer/thumbcache_256.db", big, 10*time.Hour)
	w("Users/me/AppData/Local/Microsoft/Windows/Explorer/keep.txt", "x", 10*time.Hour)
	steam := "Program Files (x86)/Steam"
	w(steam+"/steamapps/appmanifest_730.acf", `"AppState"{}`, time.Hour)
	w(steam+"/steamapps/libraryfolders.vdf", `"libraryfolders"{}`, time.Hour)
	w(steam+"/steamapps/common/Counter-Strike Global Offensive/game/csgo/cfg/autoexec.cfg", "bind mwheeldown +jump\r\n", time.Hour)
	w(steam+"/userdata/111/730/local/cfg/cs2_video.txt", "\"video.cfg\"\n{\n\t\"Version\"\t\t\"15\"\n\t\"setting.fullscreen\"\t\t\"0\"\n\t\"setting.mat_vsync\"\t\t\"1\"\n\t\"setting.r_low_latency\"\t\t\"0\"\n\t\"setting.refreshrate_numerator\"\t\t\"60\"\n\t\"setting.refreshrate_denominator\"\t\t\"1\"\n\t\"setting.msaa_samples\"\t\t\"4\"\n}\n", time.Hour)
	w(steam+"/userdata/111/config/localconfig.vdf", "\"UserLocalConfigStore\"\n{\n\t\"Software\"\n\t{\n\t\t\"Valve\"\n\t\t{\n\t\t\t\"Steam\"\n\t\t\t{\n\t\t\t\t\"apps\"\n\t\t\t\t{\n\t\t\t\t\t\"570\"\n\t\t\t\t\t{\n\t\t\t\t\t\t\"LaunchOptions\"\t\t\"-dota\"\n\t\t\t\t\t}\n\t\t\t\t\t\"730\"\n\t\t\t\t\t{\n\t\t\t\t\t\t\"LastPlayed\"\t\t\"1794700000\"\n\t\t\t\t\t\t\"LaunchOptions\"\t\t\"-novid -tickrate 128 -high -threads 12 +fps_max 0 -console\"\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n}\n", time.Hour)
	_ = f.RegSet(`HKCU\Software\Valve\Steam`, "SteamPath", RV{T: "sz", S: filepath.ToSlash(filepath.Join(f.root, steam))})
}

func (f *fakeSys) RegGet(key, name string) (RV, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.regErr[lk(key)] {
		return RV{}, false, errors.New("registry read failed")
	}
	v, ok := f.reg[lk(key)][name]
	return v, ok, nil
}
func (f *fakeSys) RegSet(key, name string, v RV) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.locked[lk(key)] {
		return errors.New("Access is denied.")
	}
	if f.wHook != nil {
		if err := f.wHook("set", key, name); err != nil {
			return err
		}
	}
	if f.reg[lk(key)] == nil {
		f.reg[lk(key)] = map[string]RV{}
	}
	f.reg[lk(key)][name] = v
	return nil
}
func (f *fakeSys) RegDel(key, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.wHook != nil {
		if err := f.wHook("del", key, name); err != nil {
			return err
		}
	}
	delete(f.reg[lk(key)], name)
	if len(f.reg[lk(key)]) == 0 {
		delete(f.reg, lk(key))
	}
	return nil
}
func (f *fakeSys) RegKeyExists(key string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.reg[lk(key)]
	return ok
}
func (f *fakeSys) RegSubKeys(key string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	pre := lk(key) + `\`
	seen := map[string]bool{}
	var out []string
	for k := range f.reg {
		if strings.HasPrefix(k, pre) {
			n := strings.SplitN(k[len(pre):], `\`, 2)[0]
			if !seen[n] {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	sort.Strings(out)
	return out
}
func (f *fakeSys) RegValues(key string) map[string]RV {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := map[string]RV{}
	for k, v := range f.reg[lk(key)] {
		out[k] = v
	}
	return out
}

var reSvcStart = map[string]uint64{"auto": 2, "delayed-auto": 2, "demand": 3, "disabled": 4}

func (f *fakeSys) Run(name string, args ...string) (string, int, error) {
	if f.runHook != nil {
		if out, code, ok := f.runHook(name, args); ok {
			return out, code, nil
		}
	}
	a := strings.Join(args, " ")
	switch name {
	case "powercfg":
		switch {
		case strings.HasPrefix(a, "/getactivescheme"):
			return "Power Scheme GUID: " + f.plan + "  (Balanced)", 0, nil
		case strings.HasPrefix(a, "/qh") && len(args) == 4:
			k, bal := f.powerKeyOf(args[1], args[2], args[3])
			v, ok := f.power[args[2]+args[3]]
			if o, found := f.powerOther[k]; !bal && found {
				v, ok = o, true
			}
			if !ok {
				return "", 1, nil
			}
			return fmt.Sprintf("  Minimum: 0x00000000\n  Maximum: 0x00000064\n  AC: 0x%08x\n  DC: 0x%08x\n", v, v), 0, nil
		case strings.HasPrefix(a, "/setacvalueindex") && len(args) == 5:
			n, _ := strconv.ParseUint(args[4], 10, 64)
			if k, bal := f.powerKeyOf(args[1], args[2], args[3]); bal {
				f.power[k] = n
			} else {
				f.powerOther[k] = n
			}
			return "", 0, nil
		case strings.HasPrefix(a, "/setactive"):
			if args[1] != "SCHEME_CURRENT" {
				f.plan = args[1] // High performance pins minimum processor state at 100% (seeded in powerOther)
			}
			return "", 0, nil
		case strings.HasPrefix(a, "/hibernate"):
			n := uint64(0)
			if args[1] == "on" {
				n = 1
			}
			_ = f.RegSet(powerKey, "HibernateEnabled", RV{T: "dword", N: n})
			return "", 0, nil
		}
	case "sc":
		if len(args) == 4 && args[0] == "config" {
			_ = f.RegSet(svcRoot+args[1], "Start", RV{T: "dword", N: reSvcStart[args[3]]})
			// sc.exe sets the delayed flag for delayed-auto and clears it for auto
			switch args[3] {
			case "delayed-auto":
				_ = f.RegSet(svcRoot+args[1], "DelayedAutostart", RV{T: "dword", N: 1})
			case "auto":
				if _, ok, _ := f.RegGet(svcRoot+args[1], "DelayedAutostart"); ok {
					_ = f.RegDel(svcRoot+args[1], "DelayedAutostart")
				}
			}
			return "[SC] ChangeServiceConfig SUCCESS", 0, nil
		}
	case "bcdedit":
		if !f.admin {
			return "Access is denied.", 1, nil
		}
		switch args[0] {
		case "/enum":
			keys := make([]string, 0, len(f.bcd))
			for k := range f.bcd {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			out := "Windows Boot Loader\n-------------------\nidentifier              {current}\n"
			for _, k := range keys {
				out += fmt.Sprintf("%-24s%s\n", k, f.bcd[k])
			}
			return out, 0, nil
		case "/deletevalue":
			delete(f.bcd, args[2])
			return "", 0, nil
		case "/set":
			f.bcd[args[2]] = args[3]
			return "", 0, nil
		}
	case "powershell":
		time.Sleep(300 * time.Millisecond)
		switch {
		case strings.Contains(a, "vxNet"):
			dns := "192.168.1.254"
			if v, ok, _ := f.RegGet(tcpipIf+fakeEth, "NameServer"); ok && v.S != "" {
				dns = strings.ReplaceAll(v.S, ",", `","`)
			}
			return `{"vxNet":1,"adapters":[{"name":"Ethernet","desc":"Realtek PCIe 2.5GbE Family Controller","guid":"` + fakeEth +
				`","status":"Up","bps":1000000000,"media":"802.3","ndis":"14","ipv4":["192.168.1.12"],"gw":["192.168.1.254"],"dns":["` + dns + `"]},` +
				`{"name":"Wi-Fi","desc":"Intel(R) Wi-Fi 6 AX201 160MHz","guid":"7A0B1C2D-0000-4000-8000-000000000001","status":"Disconnected","bps":0,"media":"Native 802.11","ndis":"9","ipv4":[],"gw":[],"dns":[]}],"autotuning":"` +
				strings.Title(f.tcp) + `"}`, 0, nil
		case strings.Contains(a, "AutoTuningLevelLocal"):
			return strings.Title(f.tcp) + "\n", 0, nil
		case strings.Contains(a, "vxApps"):
			f.mu.Lock()
			defer f.mu.Unlock()
			var b strings.Builder
			b.WriteString("[")
			for i, n := range f.apps {
				if i > 0 {
					b.WriteString(",")
				}
				fmt.Fprintf(&b, `{"name":%q,"full":%q,"family":%q,"ver":"1.0.0.0"}`, n, n+"_1.0.0.0_x64__8wekyb3d8bbwe", n+"_8wekyb3d8bbwe")
			}
			b.WriteString("]")
			return b.String(), 0, nil
		case strings.Contains(a, "Remove-AppxPackage"):
			f.mu.Lock()
			defer f.mu.Unlock()
			for i, n := range f.apps {
				if strings.Contains(a, "'"+n+"_1.0.0.0") {
					f.apps = append(f.apps[:i], f.apps[i+1:]...)
					return "", 0, nil
				}
			}
			return "not found", 1, nil
		}
		return "", 0, nil
	case "netsh":
		if !f.admin {
			return "The requested operation requires elevation (Run as administrator).", 1, nil
		}
		switch {
		case len(args) >= 6 && args[0] == "interface" && args[3] == "dnsservers":
			k := tcpipIf + fakeEth
			cur, _, _ := f.RegGet(k, "NameServer")
			switch {
			case args[1] == "ipv4" && args[2] == "set" && args[5] == "dhcp":
				_ = f.RegSet(k, "NameServer", *SZ(""))
			case args[2] == "set" && args[5] == "static":
				_ = f.RegSet(k, "NameServer", *SZ(args[6]))
			case args[2] == "add":
				_ = f.RegSet(k, "NameServer", *SZ(cur.S + "," + args[5]))
			}
			return "", 0, nil
		case len(args) == 5 && args[1] == "tcp" && strings.HasPrefix(args[4], "autotuninglevel="):
			f.tcp = strings.TrimPrefix(args[4], "autotuninglevel=")
			return "Ok.", 0, nil
		}
	case "ipconfig":
		return "Successfully flushed the DNS Resolver Cache.", 0, nil
	case "wevtutil":
		return "<Event><EventData><Data Name='BootTime'>18450</Data></EventData></Event>", 0, nil
	}
	return "", 1, nil
}

func (f *fakeSys) IsAdmin() bool { return f.admin }

var reSafe = regexp.MustCompile(`[^A-Za-z]`)

func (f *fakeSys) Env(name string) string {
	m := map[string]string{"TEMP": "Users/me/AppData/Local/Temp", "LOCALAPPDATA": "Users/me/AppData/Local",
		"APPDATA": "Users/me/AppData/Roaming", "USERPROFILE": "Users/me", "SystemRoot": "Windows", "SystemDrive": ".", "ProgramData": "ProgramData"}
	if v, ok := m[reSafe.ReplaceAllString(name, "")]; ok {
		return filepath.Join(f.root, filepath.FromSlash(v))
	}
	return ""
}
func (f *fakeSys) DataDir() string {
	return dataDirIn(filepath.Join(f.root, "Users", "me", "AppData", "Local"))
}

func (f *fakeSys) Discover() SystemInfo {
	time.Sleep(400 * time.Millisecond)
	return SystemInfo{OS: "Windows 11 Pro", Build: "26200.7171", BuildNum: 26200, Win11: true,
		CPU: "12th Gen Intel(R) Core(TM) i7-12700F", Cores: 12, Threads: 20, Hybrid: true,
		GPUs:  []GPU{{Name: "NVIDIA GeForce GTX 1660 SUPER", Driver: "32.0.15.8180", DriverDate: "2026-09-30", VRAMMB: 6144, Link: 16, LinkMax: 16}},
		RAMGB: 32, Sticks: []Stick{{16, 3200, 2133, "KF432C16BB/16", 26}, {16, 3200, 2133, "KF432C16BB/16", 26}},
		Board: "MSI PRO B660M-A DDR4", BIOS: "1.E0 (2025-03-18)",
		Disks:   []Disk{{"KINGSTON SA400S37240G", "SSD", "SATA", 223.6, "Healthy"}, {"TOSHIBA DT01ACA100", "HDD", "SATA", 931.5, "Healthy"}, {"WDC WD5000AAKX", "HDD", "SATA", 465.8, "Warning"}},
		Volumes: []Vol{{"C:", 21.4, 222.9, "SSD"}, {"X:", 512.0, 931.5, "HDD"}, {"F:", 130.2, 465.8, "HDD"}},
		Display: Display{1920, 1080, 60, 144}, VBS: true, HVCI: true, UptimeH: 200}
}
func (f *fakeSys) ProcessRunning(exe string) bool { return f.procs[strings.ToLower(exe)] }

const fakeSysMask = uint64(1)<<20 - 1

func (f *fakeSys) ProcAffinity(exe string) (uint64, uint64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	exe = strings.ToLower(exe)
	if !f.procs[exe] {
		return 0, 0, fmt.Errorf("%s is not running", exe)
	}
	if m, ok := f.aff[exe]; ok {
		return m, fakeSysMask, nil
	}
	return fakeSysMask, fakeSysMask, nil
}

func (f *fakeSys) SetProcAffinity(exe string, mask uint64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	exe = strings.ToLower(exe)
	if !f.procs[exe] {
		return fmt.Errorf("%s is not running", exe)
	}
	if f.aff == nil {
		f.aff = map[string]uint64{}
	}
	f.aff[exe] = mask
	return nil
}
func (f *fakeSys) Counters() Counters {
	t := uint64(time.Now().UnixNano())
	return Counters{IdleNs: t * 19, KernelNs: t * 19, UserNs: t, DpcNs: t / 50, IntrNs: t / 80, MemUsedMB: 9800, MemTotalMB: 32600, Processes: 187}
}
func (f *fakeSys) TimerResolutionMs() float64 { return 15.625 }
func (f *fakeSys) RecycleBin() (int64, int64) { return 734003200, 41 }
func (f *fakeSys) EmptyRecycleBin() error     { return nil }
func (f *fakeSys) Open(t string) error        { f.launched = append(f.launched, t); return nil }
func (f *fakeSys) Recycle(p string) error     { f.recycled = append(f.recycled, p); return os.Remove(p) }
func (f *fakeSys) Launch(c string) error      { f.launched = append(f.launched, c); return nil }

func (f *fakeSys) Ping(ip string, n, _ int) []float64 {
	base := map[string]float64{"192.168.1.254": 0.6, "1.1.1.1": 9.8, "8.8.8.8": 12.4}[ip]
	if base == 0 {
		base = 18
	}
	out := make([]float64, n)
	for i := range out {
		out[i] = base + float64((i*37)%11)/10
		if ip == "8.8.8.8" && i == 3 {
			out[i] = -1
		}
	}
	return out
}

func (f *fakeSys) DNSQuery(server, host string) (float64, error) {
	ms := map[string]float64{"192.168.1.254": 31, "1.1.1.1": 11, "8.8.8.8": 17, "9.9.9.9": 21, "94.140.14.14": 26}[server]
	if ms == 0 {
		return 0, fmt.Errorf("timeout")
	}
	return ms + float64(len(host)%5), nil
}

func sleepSamples(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		t := time.Now()
		time.Sleep(time.Millisecond)
		out[i] = float64(time.Since(t).Microseconds()) / 1000
	}
	return out
}

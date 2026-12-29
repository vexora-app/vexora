package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed ui
var uiFS embed.FS

type App struct {
	eng      *Engine
	token    string
	addr     string
	mu       sync.Mutex
	info     SystemInfo
	infoDone bool
	net      NetInfo
	netDone  bool
	rp       *RPResult // restore point made or found this session
	lastSeen time.Time
	logMu    sync.Mutex

	Elevate func() error // platform hooks
	Quit    func()
}

func NewApp(s Sys) *App {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	a := &App{eng: NewEngine(s), token: hex.EncodeToString(b), lastSeen: time.Now()}
	a.eng.log = a.Logf
	return a
}

func (a *App) Logf(format string, args ...any) {
	a.logMu.Lock()
	defer a.logMu.Unlock()
	dir := a.eng.sys.DataDir()
	_ = os.MkdirAll(dir, 0o755)
	f, err := os.OpenFile(filepath.Join(dir, "wintuner.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s  %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
}

func (a *App) Discover() {
	si := a.eng.sys.Discover()
	si.Admin = a.eng.sys.IsAdmin()
	a.mu.Lock()
	a.info, a.infoDone = si, true
	a.mu.Unlock()
	a.eng.SetInfo(si)
	if si.Err != "" {
		a.Logf("discovery: %s", si.Err)
	}
	a.discoverNet()
}

func (a *App) discoverNet() NetInfo {
	ni := a.eng.NetDiscover()
	if ni.Err != "" {
		a.Logf("network discovery: %s", ni.Err)
	}
	a.mu.Lock()
	a.net, a.netDone = ni, true
	a.mu.Unlock()
	return ni
}

func (a *App) netInfo() NetInfo {
	a.mu.Lock()
	ni, done := a.net, a.netDone
	a.mu.Unlock()
	if !done {
		return a.discoverNet()
	}
	return ni
}

type StateResp struct {
	Version    string      `json:"version"`
	Name       string      `json:"name"`
	Admin      bool        `json:"admin"`
	InfoReady  bool        `json:"infoReady"`
	Info       SystemInfo  `json:"info"`
	Findings   []Finding   `json:"findings"`
	Tweaks     []TweakView `json:"tweaks"`
	Refused    []Advice    `json:"refused"`
	Journal    []Entry     `json:"journal"`
	JournalErr string      `json:"journalErr,omitempty"`
	Plans      [4][]string `json:"plans"`
	Down       [4]DownPlan `json:"down"`     // undo preview for going down to profile 0 (before VEXORA), 1, 2 (3: always empty)
	Applied    int         `json:"applied"`  // profile VEXORA has in effect now (0 = none)
	Active     int         `json:"active"`   // active journal entries ("undo everything" undoes them)
	Defaults   DefaultPlan `json:"defaults"` // "Windows default": factory values for the catalog settings
	DataDir    string      `json:"dataDir"`
}

func (a *App) State() StateResp {
	a.mu.Lock()
	si, done := a.info, a.infoDone
	ni, netDone := a.net, a.netDone
	a.mu.Unlock()
	views := a.eng.Views()
	st := StateResp{Version: Version, Name: AppName, Admin: a.eng.sys.IsAdmin(), InfoReady: done, Info: si, Tweaks: views,
		Refused: Refused, Journal: a.eng.Journal(), JournalErr: a.eng.JournalErr(), DataDir: a.eng.sys.DataDir()}
	if st.Journal == nil {
		st.Journal = []Entry{}
	}
	if done {
		st.Findings = Findings(si, views)
		st.Findings = append(st.Findings, a.eng.Checks(si)...)
		if netDone {
			st.Findings = append(st.Findings, NetFindings(ni)...)
		}
		if len(st.Findings) > 1 && st.Findings[0].Level == "good" {
			st.Findings = st.Findings[1:]
		}
		sortFindings(st.Findings)
	}
	for p := 1; p <= 3; p++ {
		st.Plans[p] = a.eng.Plan(p, views)
		if st.Plans[p] == nil {
			st.Plans[p] = []string{}
		}
	}
	st.Plans[0] = []string{}
	for p := 0; p <= 2; p++ {
		st.Down[p] = a.eng.DowngradePlan(p, views)
	}
	st.Down[3] = DownPlan{Revert: []DownItem{}, Keep: []DownItem{}}
	st.Applied, st.Active = a.eng.AppliedProfile(views)
	st.Defaults = a.eng.DefaultsPlan(views)
	return st
}

// RPResult is the honest outcome of the restore point request. Apply goes on whatever it is
// (by design): the VEXORA journal undoes changes without it.
type RPResult struct {
	Status string `json:"status"`           // created | recent (one already exists, Windows made no new one) | failed
	Time   string `json:"time,omitempty"`   // local time of the point, 2006-01-02T15:04:05
	Reason string `json:"reason,omitempty"` // Windows' message (failed, or the warning on recent)
	Why    string `json:"why,omitempty"`    // own reason code: noadmin | noresult
}

// Windows (SystemRestorePointCreationFrequency, default 1440 min) skips a new point with only a warning
// when one exists within 24 h, so success is judged by the newest sequence number, not by the exit code.
const rpScript = `$ErrorActionPreference='Stop'
function Last { try { @(Get-ComputerRestorePoint -ErrorAction Stop) | Sort-Object SequenceNumber | Select-Object -Last 1 } catch {} }
function Show($k, $p) { $v = ''; if ($p) { $v = '' + $p.SequenceNumber + '|' + ([Management.ManagementDateTimeConverter]::ToDateTime($p.CreationTime)).ToString('s') }; 'VXRP ' + $k + '=' + $v }
Show 'before' (Last)
try { Checkpoint-Computer -Description '` + AppName + `' -RestorePointType MODIFY_SETTINGS -WarningVariable w -WarningAction SilentlyContinue } catch { 'VXRP err=' + ($_.Exception.Message -replace '\s+', ' ').Trim(); exit 1 }
if ($w) { 'VXRP warn=' + (($w | Out-String) -replace '\s+', ' ').Trim() }
Show 'after' (Last)
`

const rpRecentWindow = 24 * time.Hour

func (a *App) restorePoint() RPResult {
	if !a.eng.sys.IsAdmin() {
		return RPResult{Status: "failed", Why: "noadmin"}
	}
	a.mu.Lock()
	prev := a.rp
	a.mu.Unlock()
	if prev != nil { // one per session: the point made (or found) before still covers this Apply
		return RPResult{Status: "recent", Time: prev.Time}
	}
	out, code, err := a.eng.sys.Run("powershell", "-NoProfile", "-NonInteractive", "-Command", rpScript)
	r := classifyRP(out, code, err, time.Now())
	a.Logf("restore point %s %s %s %s", r.Status, r.Time, r.Why, r.Reason)
	if r.Status != "failed" {
		a.mu.Lock()
		a.rp = &r
		a.mu.Unlock()
	}
	return r
}

func classifyRP(out string, code int, err error, now time.Time) RPResult {
	kv := map[string]string{}
	for _, ln := range strings.Split(out, "\n") {
		ln = strings.TrimSpace(ln)
		if k, v, ok := strings.Cut(strings.TrimPrefix(ln, "VXRP "), "="); ok && strings.HasPrefix(ln, "VXRP ") {
			kv[k] = strings.TrimSpace(v)
		}
	}
	short := func(s string) string {
		if r := []rune(s); len(r) > 200 {
			return string(r[:200]) + "…"
		}
		return s
	}
	if e := kv["err"]; e != "" || err != nil || code != 0 {
		if e == "" && err != nil {
			e = err.Error()
		}
		if e == "" {
			e = strings.TrimSpace(out)
		}
		if e == "" {
			e = fmt.Sprintf("powershell exit %d", code)
		}
		return RPResult{Status: "failed", Reason: short(e)}
	}
	seq := func(k string) (int, string, bool) {
		s, ts, ok := strings.Cut(kv[k], "|")
		n, perr := strconv.Atoi(s)
		return n, ts, ok && perr == nil
	}
	bn, _, bok := seq("before")
	an, at, aok := seq("after")
	switch {
	case aok && (!bok || an > bn):
		return RPResult{Status: "created", Time: at}
	case aok:
		if t, perr := time.ParseInLocation("2006-01-02T15:04:05", at, time.Local); perr == nil && now.Sub(t) < rpRecentWindow && t.Sub(now) < time.Hour {
			return RPResult{Status: "recent", Time: at, Reason: short(kv["warn"])}
		}
	}
	if w := kv["warn"]; w != "" {
		return RPResult{Status: "failed", Reason: short(w)}
	}
	return RPResult{Status: "failed", Why: "noresult"}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(uiFS, "ui")
	static := http.FileServer(http.FS(sub))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		static.ServeHTTP(w, r)
	}))

	api := func(path string, h func(body []byte) (any, error)) {
		mux.HandleFunc("/api/"+path, func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-WT") != a.token || !strings.HasPrefix(r.Host, "127.0.0.1:") {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			a.mu.Lock()
			a.lastSeen = time.Now()
			a.mu.Unlock()
			body, _ := io.ReadAll(io.LimitReader(r.Body, 64<<20))
			v, err := h(body)
			if err != nil {
				fail(w, err)
				return
			}
			writeJSON(w, v)
		})
	}
	ok := map[string]bool{"ok": true}

	api("state", func([]byte) (any, error) { return a.State(), nil })
	api("apply", func(b []byte) (any, error) {
		var rq struct {
			IDs          []string `json:"ids"`
			WhatIf       bool     `json:"whatIf"`
			RestorePoint bool     `json:"restorePoint"`
		}
		if err := json.Unmarshal(b, &rq); err != nil {
			return nil, err
		}
		var rp *RPResult
		if rq.RestorePoint && !rq.WhatIf {
			r := a.restorePoint()
			rp = &r
		}
		return map[string]any{"results": a.eng.Apply(rq.IDs, rq.WhatIf), "restorePoint": rp}, nil
	})
	api("revert", func(b []byte) (any, error) {
		var rq struct {
			Entry int64 `json:"entry"`
		}
		if err := json.Unmarshal(b, &rq); err != nil {
			return nil, err
		}
		return ok, a.eng.Revert(rq.Entry)
	})
	api("downgrade", func(b []byte) (any, error) {
		var rq struct {
			Profile int `json:"profile"`
		}
		if err := json.Unmarshal(b, &rq); err != nil {
			return nil, err
		}
		n, err := a.eng.Downgrade(rq.Profile)
		return map[string]int{"reverted": n}, err
	})
	api("resetDefaults", func([]byte) (any, error) {
		n, err := a.eng.ResetDefaults()
		return map[string]int{"reset": n}, err
	})
	api("revertAll", func([]byte) (any, error) {
		n, err := a.eng.RevertAll()
		return map[string]int{"reverted": n}, err
	})
	api("startup", func([]byte) (any, error) {
		s := a.eng.StartupWithIcons()
		if s == nil {
			s = []StartupItem{}
		}
		return s, nil
	})
	api("startup/toggle", func(b []byte) (any, error) {
		var rq struct {
			ID     string `json:"id"`
			Enable bool   `json:"enable"`
		}
		if err := json.Unmarshal(b, &rq); err != nil {
			return nil, err
		}
		return ok, a.eng.StartupToggle(rq.ID, rq.Enable)
	})
	api("cleanup/scan", func(b []byte) (any, error) {
		var o CleanOpts
		_ = json.Unmarshal(b, &o)
		return a.eng.CleanScan(o), nil
	})
	api("cleanup/run", func(b []byte) (any, error) {
		var rq struct {
			IDs []string `json:"ids"`
			CleanOpts
		}
		if err := json.Unmarshal(b, &rq); err != nil {
			return nil, err
		}
		return a.eng.CleanDelete(rq.IDs, rq.CleanOpts), nil
	})
	api("folders", func(b []byte) (any, error) {
		var rq struct {
			Drive  string `json:"drive"`
			Path   string `json:"path"`
			Rescan bool   `json:"rescan"`
		}
		_ = json.Unmarshal(b, &rq)
		return a.eng.Folders(rq.Drive, rq.Path, rq.Rescan)
	})
	api("storage", func(b []byte) (any, error) {
		var rq struct {
			Parts  []CleanPart `json:"parts"`
			Bin    int64       `json:"bin"`
			Rescan bool        `json:"rescan"`
		}
		_ = json.Unmarshal(b, &rq)
		return a.eng.Storage(rq.Parts, rq.Bin, rq.Rescan)
	})
	api("folders/open", func(b []byte) (any, error) {
		var rq struct {
			Path string `json:"path"`
		}
		_ = json.Unmarshal(b, &rq)
		return ok, a.eng.OpenFolder(rq.Path)
	})
	api("drives", func([]byte) (any, error) { return a.eng.Drives(), nil })
	api("programs", func([]byte) (any, error) { return a.eng.ProgramsWithIcons(), nil })
	api("programs/uninstall", func(b []byte) (any, error) {
		var rq struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(b, &rq); err != nil {
			return nil, err
		}
		how, err := a.eng.Uninstall(rq.ID)
		if err != nil {
			return nil, err
		}
		return map[string]string{"how": how}, nil
	})
	api("net", func(b []byte) (any, error) {
		var rq struct {
			Refresh bool `json:"refresh"`
		}
		_ = json.Unmarshal(b, &rq)
		ni := a.netInfo()
		if rq.Refresh {
			ni = a.discoverNet()
		}
		return map[string]any{"info": ni, "findings": NetFindings(ni), "providers": DNSProviders}, nil
	})
	api("net/ping", func([]byte) (any, error) { return a.eng.NetPing(a.netInfo(), 20), nil })
	api("net/dns", func([]byte) (any, error) { return a.eng.NetDNSBench(a.netInfo()), nil })
	api("net/setdns", func(b []byte) (any, error) {
		var rq struct {
			GUID     string `json:"guid"`
			Provider string `json:"provider"`
		}
		if err := json.Unmarshal(b, &rq); err != nil {
			return nil, err
		}
		if err := a.eng.NetSetDNS(a.netInfo(), rq.GUID, rq.Provider); err != nil {
			return nil, err
		}
		_ = a.eng.NetFlushDNS()
		return map[string]any{"info": a.discoverNet()}, nil
	})
	api("net/flush", func([]byte) (any, error) { return ok, a.eng.NetFlushDNS() })
	api("apps", func([]byte) (any, error) { return a.eng.Apps() })
	api("apps/remove", func(b []byte) (any, error) {
		var rq struct {
			Full []string `json:"full"`
		}
		if err := json.Unmarshal(b, &rq); err != nil {
			return nil, err
		}
		removed, err := a.eng.AppsRemove(rq.Full)
		if err != nil && len(removed) == 0 {
			return nil, err
		}
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		return map[string]any{"removed": removed, "error": msg}, nil
	})
	api("cs2", func([]byte) (any, error) { return a.eng.CS2(), nil })
	api("cs2/apply", func(b []byte) (any, error) {
		var rq CS2Request
		if err := json.Unmarshal(b, &rq); err != nil {
			return nil, err
		}
		return ok, a.eng.CS2Apply(rq)
	})
	api("cs2/restore", func([]byte) (any, error) { return ok, a.eng.CS2Restore() })
	api("cs2/core0", func(b []byte) (any, error) {
		var rq struct {
			Enable bool `json:"enable"`
		}
		if err := json.Unmarshal(b, &rq); err != nil {
			return nil, err
		}
		if err := a.eng.Core0Set(rq.Enable); err != nil {
			return nil, err
		}
		return a.eng.Core0(), nil
	})
	api("lab", func([]byte) (any, error) {
		a.mu.Lock()
		si, done := a.info, a.infoDone
		a.mu.Unlock()
		return Lab(si, done, a.eng.Views()), nil
	})
	api("bench/compare", func(b []byte) (any, error) {
		var rq struct {
			A string `json:"a"`
			B string `json:"b"`
		}
		if err := json.Unmarshal(b, &rq); err != nil {
			return nil, err
		}
		return a.eng.BenchCompare(rq.A, rq.B)
	})
	api("bench", func([]byte) (any, error) { return a.eng.Bench(), nil })
	api("bench/run", func(b []byte) (any, error) {
		var rq struct {
			Label string `json:"label"`
		}
		_ = json.Unmarshal(b, &rq)
		return a.eng.MeasureAndSave(rq.Label)
	})
	api("bench/import", func(b []byte) (any, error) {
		var rq struct {
			Label string `json:"label"`
			Data  string `json:"data"`
		}
		if err := json.Unmarshal(b, &rq); err != nil {
			return nil, err
		}
		return a.eng.ImportFrames(rq.Label, rq.Data)
	})
	api("bench/delete", func(b []byte) (any, error) {
		var rq struct {
			ID int64 `json:"id"`
		}
		if err := json.Unmarshal(b, &rq); err != nil {
			return nil, err
		}
		return ok, a.eng.BenchDelete(rq.ID)
	})
	api("elevate", func([]byte) (any, error) {
		if a.Elevate == nil {
			return nil, fmt.Errorf("not supported on this platform")
		}
		return ok, a.Elevate()
	})
	api("open", func(b []byte) (any, error) {
		var rq struct {
			What string `json:"what"`
		}
		_ = json.Unmarshal(b, &rq)
		targets := map[string]string{"data": a.eng.sys.DataDir(), "display": "ms-settings:display-advanced",
			"graphics": "ms-settings:display-advancedgraphics", "startupapps": "ms-settings:startupapps",
			"security": "windowsdefender://coreisolation", "restore": "rstrui.exe"}
		targets["storage"] = "ms-settings:storagesense"
		targets["backup"] = "ms-settings:backup"
		targets["update"] = "ms-settings:windowsupdate"
		targets["network"] = "ms-settings:network-advancedsettings"
		t, found := targets[rq.What]
		if fam, isStore := strings.CutPrefix(rq.What, "store:"); isStore && rePkg.MatchString(fam) {
			t, found = "ms-windows-store://pdp/?PFN="+fam, true
		}
		if !found {
			return nil, fmt.Errorf("unknown target")
		}
		return ok, a.eng.sys.Open(t)
	})
	api("ping", func([]byte) (any, error) { return ok, nil })
	api("prefs", func(b []byte) (any, error) {
		path := filepath.Join(a.eng.sys.DataDir(), "prefs.json")
		prefs := map[string]any{}
		if cur, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(cur, &prefs)
		}
		if _, has := prefs["lang"]; !has { // optional defaults shipped next to the program (old name kept for compatibility)
			if exe, err := os.Executable(); err == nil {
				if def, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "wintuner.json")); err == nil {
					_ = json.Unmarshal(def, &prefs)
				}
			}
		}
		var in map[string]any
		if json.Unmarshal(b, &in) == nil && len(in) > 0 {
			for k, v := range in {
				prefs[k] = v
			}
			out, _ := json.Marshal(prefs)
			_ = os.MkdirAll(filepath.Dir(path), 0o755)
			_ = os.WriteFile(path, out, 0o644)
		}
		return prefs, nil
	})
	api("rescan", func([]byte) (any, error) {
		go a.Discover()
		return ok, nil
	})
	return mux
}

// Serve starts the local server on a random loopback port and returns the UI URL.
func (a *App) Serve() (string, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	a.addr = ln.Addr().String()
	go func() { _ = http.Serve(ln, a.Handler()) }()
	go func() { // keeps the opt-in CS2 core 0 mask applied across game restarts
		for {
			time.Sleep(5 * time.Second)
			a.eng.Core0Tick()
		}
	}()
	return "http://" + a.addr + "/#" + a.token, nil
}

func (a *App) IdleFor() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	return time.Since(a.lastSeen)
}

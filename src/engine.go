package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// L is a bilingual string.
type L struct {
	RU string `json:"ru"`
	EN string `json:"en"`
}

// Action is one declarative, reversible change. The engine can read the current
// state of any action, write a desired state, and write back a saved state.
type Action struct {
	Kind string `json:"kind"` // reg | svc | power | plan | hib | bcd

	Key      string   `json:"key,omitempty"`
	Name     string   `json:"name,omitempty"`
	Val      *RV      `json:"val,omitempty"` // reg: desired value; nil = value must be absent
	AbsentOK bool     `json:"absentOk,omitempty"`
	Also     []uint64 `json:"also,omitempty"` // other numeric values that also count as desired

	Svc     string `json:"svc,omitempty"`
	Start   int    `json:"start,omitempty"`   // 2 auto, 3 manual, 4 disabled
	Delayed bool   `json:"delayed,omitempty"` // svc, Start 2: automatic (delayed start)
	// Exact: only this exact state counts as done (Windows defaults: "manual" is not satisfied by
	// "disabled", Balanced is not satisfied by another performance plan)
	Exact bool `json:"exact,omitempty"`

	Sub     string `json:"sub,omitempty"`
	Setting string `json:"setting,omitempty"`
	Idx     uint64 `json:"idx,omitempty"`

	Plan string `json:"plan,omitempty"`
	On   bool   `json:"on,omitempty"`
}

// State is a snapshot of whatever an Action controls.
type State struct {
	Exists  bool `json:"exists"`
	Val     RV   `json:"val"`
	Unknown bool `json:"unknown,omitempty"` // could not be read (e.g. needs elevation)
}

func (s State) String() string {
	if s.Unknown {
		return "?"
	}
	if !s.Exists {
		return "—"
	}
	return s.Val.String()
}

type Tweak struct {
	ID       string `json:"id"`
	Cat      string `json:"cat"`      // gaming | system | power | network | privacy | comfort | services | security
	Goal     string `json:"goal"`     // latency | fps | background | space | privacy | comfort | stability
	Evidence string `json:"evidence"` // MEASURED | PLAUSIBLE | PLACEBO | HARMFUL
	Risk     string `json:"risk"`     // SAFE | LOW | MODERATE | HIGH | EXPERIMENTAL
	Tier     int    `json:"tier"`     // 1 balanced, 2 competitive, 3 maximum, 0 manual only
	Reboot   string `json:"reboot"`   // "" | relogin | reboot
	Myth     bool   `json:"myth"`     // actions describe the Windows default; "applied" means clean
	Title    L      `json:"title"`
	Short    L      `json:"short"` // myths: neutral name of the checked setting
	Desc     L      `json:"desc"`
	// Name is set where the title is an action ("Turn off X"): the settings row then names the
	// thing itself and its switch shows whether the thing runs now (on = tweak not applied).
	Name L `json:"name"`
	// Takes says what the user loses, so the plan can list such changes apart.
	Takes   L        `json:"takes"`
	Why     L        `json:"why"` // evidence note / trade-off
	Actions []Action `json:"-"`

	Win11Only   bool               `json:"-"`
	DesktopOnly bool               `json:"-"`
	NvidiaOnly  bool               `json:"-"`
	NoDualX3D   bool               `json:"-"` // dual-CCD Ryzen X3D relies on core parking in the Balanced plan
	Dyn         func(Sys) []Action `json:"-"` // actions that depend on the machine (e.g. one per network interface)
	// Locked explains what to do when Windows itself refuses the write even with admin rights
	// (e.g. keys guarded by the UCPD driver). After such a refusal the tweak shows as not applicable.
	Locked L `json:"-"`
}

// actionsOf returns the actions a tweak controls on this machine.
func (e *Engine) actionsOf(t *Tweak) []Action {
	if t.Dyn != nil {
		return append(append([]Action{}, t.Actions...), t.Dyn(e.sys)...)
	}
	return t.Actions
}

type Change struct {
	Action Action `json:"action"`
	Before State  `json:"before"`
	After  State  `json:"after"`
}

type Entry struct {
	ID       int64    `json:"id"`
	TweakID  string   `json:"tweakId,omitempty"`
	Title    L        `json:"title"`
	Time     string   `json:"time"`
	Changes  []Change `json:"changes"`
	Reverted bool     `json:"reverted"`
	Reboot   string   `json:"reboot,omitempty"`
	Manual   string   `json:"manual,omitempty"`
	Partial  bool     `json:"partial,omitempty"` // apply failed and its rollback failed too: these changes stayed // cannot be undone automatically: Store package family to reinstall from
}

var lastID atomic.Int64

// nowID returns a unique, increasing journal id. On Windows the clock can return the same
// microsecond for back-to-back calls, and duplicate ids made one of two entries un-revertable.
func nowID() int64 {
	for {
		id, last := time.Now().UnixMicro(), lastID.Load()
		if id <= last {
			id = last + 1
		}
		if lastID.CompareAndSwap(last, id) {
			return id
		}
	}
}
func nowStr() string { return time.Now().Format(time.RFC3339) }

type Engine struct {
	sys     Sys
	folders folderSet
	mu      sync.Mutex
	journal []Entry
	info    SystemInfo
	infoOK  bool
	log     func(string, ...any)
	cache   map[string]string // per-pass cache for slow reads
	locked  map[string]bool   // tweaks Windows refused to write this session
	// journalErr is shown to the user: the journal on disk could not be read.
	journalErr string
	// journalRO blocks saving when a corrupt journal could not be copied aside (saving would destroy it).
	journalRO bool
}

// JournalErr reports a problem with the journal file found at startup ("" if none).
func (e *Engine) JournalErr() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.journalErr
}

// isAccessDenied reports an OS-level refusal (Windows message in EN/RU/FR or a permission error).
func isAccessDenied(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, os.ErrPermission) {
		return true
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "access is denied") || strings.Contains(s, "отказано в доступе") || strings.Contains(s, "accès refusé")
}

func NewEngine(s Sys) *Engine {
	e := &Engine{sys: s, log: func(string, ...any) {}}
	e.loadJournal()
	if b, err := os.ReadFile(e.lockedPath()); err == nil {
		_ = json.Unmarshal(b, &e.locked)
	}
	return e
}

func (e *Engine) lockedPath() string { return filepath.Join(e.sys.DataDir(), "locked.json") }

func (e *Engine) journalPath() string { return filepath.Join(e.sys.DataDir(), "journal.json") }

// loadJournal reads the journal. A journal that cannot be read is never dropped silently:
// a corrupt file is copied aside (journal.corrupt-<time>.json) and the problem is reported.
func (e *Engine) loadJournal() {
	b, err := os.ReadFile(e.journalPath())
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			e.journalErr = "journal could not be read: " + err.Error()
			e.journalRO = true
		}
		return
	}
	var j []Entry
	if err := json.Unmarshal(b, &j); err != nil {
		cp := filepath.Join(e.sys.DataDir(), "journal.corrupt-"+time.Now().Format("20060102-150405")+".json")
		if werr := os.WriteFile(cp, b, 0o644); werr != nil {
			e.journalErr = fmt.Sprintf("journal is corrupt (%v) and its copy could not be saved (%v); the journal is not overwritten", err, werr)
			e.journalRO = true
			return
		}
		e.journalErr = fmt.Sprintf("journal is corrupt (%v); a copy was kept in %s; changes listed there cannot be undone automatically", err, cp)
		return
	}
	e.journal = j
}

func (e *Engine) saveJournal() error {
	if e.journalRO {
		return errors.New("journal file is unreadable and was left untouched: " + e.journalErr)
	}
	b, _ := json.MarshalIndent(e.journal, "", " ")
	_ = os.MkdirAll(e.sys.DataDir(), 0o755)
	tmp := e.journalPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, e.journalPath())
}

// ---------- reading / writing action state ----------

var reHex = regexp.MustCompile(`0x[0-9a-fA-F]{8}`)
var reBcdVal = regexp.MustCompile(`^[A-Za-z0-9]+$`)
var reGUID = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

const (
	planHigh     = "8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c"
	planUltimate = "e9a42b02-d5df-448d-aa00-03f14749eb61"
	subProc      = "54533251-82be-4824-96c1-47b60b740d00"
	setProcMin   = "893dee8e-2bef-41e0-89c6-b55d0929964c"
	svcRoot      = `HKLM\SYSTEM\CurrentControlSet\Services\`
	powerKey     = `HKLM\SYSTEM\CurrentControlSet\Control\Power`
)

func (e *Engine) cached(k string, f func() string) string {
	if e.cache != nil {
		if v, ok := e.cache[k]; ok {
			return v
		}
	}
	v := f()
	if e.cache != nil {
		e.cache[k] = v
	}
	return v
}

func (e *Engine) powerIdx(sub, setting string) (uint64, bool) {
	out := e.cached("pw:"+sub+setting, func() string {
		o, _, _ := e.sys.Run("powercfg", "/qh", "SCHEME_CURRENT", sub, setting)
		return o
	})
	m := reHex.FindAllString(out, -1)
	if len(m) < 2 {
		return 0, false
	}
	n, err := strconv.ParseUint(m[len(m)-2][2:], 16, 64) // second to last = AC index
	return n, err == nil
}

func (e *Engine) activePlan() string {
	out := e.cached("plan", func() string {
		o, _, _ := e.sys.Run("powercfg", "/getactivescheme")
		return o
	})
	return strings.ToLower(reGUID.FindString(out))
}

func (e *Engine) bcd() (string, bool) {
	if !e.sys.IsAdmin() {
		return "", false
	}
	out := e.cached("bcd", func() string {
		o, code, err := e.sys.Run("bcdedit", "/enum", "{current}")
		if err != nil || code != 0 {
			return "\x00"
		}
		return o
	})
	return out, out != "\x00"
}

func (e *Engine) read(a Action) State {
	switch a.Kind {
	case "reg":
		v, ok, err := e.sys.RegGet(a.Key, a.Name)
		if err != nil {
			return State{Unknown: true}
		}
		return State{Exists: ok, Val: v}
	case "svc":
		v, ok, err := e.sys.RegGet(svcRoot+a.Svc, "Start")
		if err != nil {
			return State{Unknown: true}
		}
		if !ok {
			return State{}
		}
		st := State{Exists: true, Val: RV{T: "dword", N: v.N}}
		if d, ok, _ := e.sys.RegGet(svcRoot+a.Svc, "DelayedAutostart"); ok && d.N == 1 {
			st.Val.S = "delayed"
		}
		return st
	case "power":
		n, ok := e.powerIdx(a.Sub, a.Setting)
		if !ok {
			return State{}
		}
		// S records the scheme the value was read from, so a revert writes it back into that
		// scheme even if another plan is active by then (Equal compares N only)
		return State{Exists: true, Val: RV{T: "dword", N: n, S: e.activePlan()}}
	case "plan":
		g := e.activePlan()
		return State{Exists: g != "", Val: RV{T: "sz", S: g}}
	case "hib":
		v, ok, err := e.sys.RegGet(powerKey, "HibernateEnabled")
		if err != nil {
			return State{Unknown: true}
		}
		if !ok {
			return State{Exists: true, Val: RV{T: "dword", N: 1}}
		}
		return State{Exists: true, Val: RV{T: "dword", N: v.N}}
	case "dns":
		v, ok, err := e.sys.RegGet(a.Key, "NameServer")
		if err != nil {
			return State{Unknown: true}
		}
		if !ok || strings.TrimSpace(v.S) == "" {
			return State{}
		}
		return State{Exists: true, Val: *SZ(normServers(v.S))}
	case "tcp":
		out := e.cached("tcp:"+a.Name, func() string {
			o, code, err := e.sys.Run("powershell", "-NoProfile", "-NonInteractive", "-Command",
				"(Get-NetTCPSetting -SettingName Internet).AutoTuningLevelLocal")
			if err != nil || code != 0 {
				return ""
			}
			return strings.ToLower(strings.TrimSpace(o))
		})
		if out == "" || strings.ContainsAny(out, " \n:") {
			return State{Unknown: true}
		}
		return State{Exists: true, Val: *SZ(out)}
	case "bcd":
		out, ok := e.bcd()
		if !ok {
			return State{Unknown: true}
		}
		for _, ln := range strings.Split(out, "\n") {
			f := strings.Fields(ln)
			if len(f) >= 2 && strings.EqualFold(f[0], a.Name) {
				return State{Exists: true, Val: RV{T: "sz", S: f[1]}}
			}
		}
		return State{}
	}
	return State{Unknown: true}
}

func (a Action) desired() State {
	switch a.Kind {
	case "reg":
		if a.Val == nil {
			return State{}
		}
		return State{Exists: true, Val: *a.Val}
	case "svc":
		st := State{Exists: true, Val: RV{T: "dword", N: uint64(a.Start)}}
		if a.Delayed {
			st.Val.S = "delayed"
		}
		return st
	case "power":
		return State{Exists: true, Val: RV{T: "dword", N: a.Idx}}
	case "plan":
		return State{Exists: true, Val: RV{T: "sz", S: a.Plan}}
	case "hib":
		n := uint64(0)
		if a.On {
			n = 1
		}
		return State{Exists: true, Val: RV{T: "dword", N: n}}
	case "dns", "tcp":
		if a.Val == nil {
			return State{}
		}
		return State{Exists: true, Val: *a.Val}
	}
	return State{}
}

// match reports whether the current state already satisfies the action.
func (e *Engine) match(a Action, cur State) bool {
	if cur.Unknown {
		return a.Kind == "bcd" || a.Kind == "tcp" // cannot tell: do not raise a false finding
	}
	want := a.desired()
	switch a.Kind {
	case "reg":
		if !cur.Exists {
			return a.Val == nil || a.AbsentOK
		}
		if a.Val == nil {
			return false
		}
		if cur.Val.numeric() {
			for _, n := range a.Also {
				if cur.Val.N == n {
					return true
				}
			}
		}
		return cur.Val.Equal(*a.Val)
	case "svc":
		if !cur.Exists {
			return true // service not installed: nothing to do
		}
		if a.Exact {
			// the delayed flag only means something for automatic start
			return cur.Val.N == want.Val.N && (a.Start != 2 || (cur.Val.S == "delayed") == a.Delayed)
		}
		if a.Start == 3 {
			return cur.Val.N >= 3 // disabled also satisfies "not automatic"
		}
		return cur.Val.N == want.Val.N
	case "power":
		return !cur.Exists || cur.Val.N == a.Idx
	case "plan":
		if a.Exact {
			return strings.EqualFold(cur.Val.S, a.Plan)
		}
		if cur.Val.S == a.Plan || cur.Val.S == planUltimate {
			return true
		}
		// any third-party plan that pins minimum processor state at 100% is already a performance plan
		n, ok := e.powerIdx(subProc, setProcMin)
		return ok && n == 100
	case "hib":
		return cur.Val.N == want.Val.N
	case "bcd":
		return !cur.Exists
	case "dns":
		if a.Val == nil {
			return !cur.Exists
		}
		return cur.Exists && normServers(cur.Val.S) == normServers(a.Val.S)
	case "tcp":
		return cur.Exists && strings.EqualFold(cur.Val.S, a.Val.S)
	}
	return false
}

// sameState reports whether two snapshots of one action are the same. Unknown is never the same.
func sameState(a, b State) bool {
	if a.Unknown || b.Unknown {
		return false
	}
	if a.Exists != b.Exists {
		return false
	}
	return !a.Exists || a.Val.Equal(b.Val)
}

var startName = map[uint64]string{2: "auto", 3: "demand", 4: "disabled"}

// write puts the system into state s for action a.
func (e *Engine) write(a Action, s State) error {
	run := func(name string, args ...string) error {
		out, code, err := e.sys.Run(name, args...)
		if err != nil {
			return err
		}
		if code != 0 {
			return fmt.Errorf("%s %s: exit %d: %s", name, strings.Join(args, " "), code, strings.TrimSpace(out))
		}
		return nil
	}
	e.cache = nil
	if s.Unknown {
		// the original state was never read: deleting the value or switching to DHCP would be a guess
		return errors.New("original state is unknown, left as is")
	}
	switch a.Kind {
	case "reg":
		if !s.Exists {
			return e.sys.RegDel(a.Key, a.Name)
		}
		return e.sys.RegSet(a.Key, a.Name, s.Val)
	case "svc":
		if !s.Exists {
			return nil
		}
		st := startName[s.Val.N]
		if st == "" {
			return fmt.Errorf("service %s: unsupported start type %d", a.Svc, s.Val.N)
		}
		if st == "auto" && s.Val.S == "delayed" {
			st = "delayed-auto"
		}
		return run("sc", "config", a.Svc, "start=", st)
	case "power":
		if !s.Exists {
			return nil
		}
		v := strconv.FormatUint(s.Val.N, 10)
		scheme := "SCHEME_CURRENT"
		if g := strings.ToLower(s.Val.S); g != "" && reGUID.FindString(g) == g {
			scheme = g
		}
		if err := run("powercfg", "/setacvalueindex", scheme, a.Sub, a.Setting, v); err != nil {
			return err
		}
		return run("powercfg", "/setactive", "SCHEME_CURRENT")
	case "plan":
		if s.Val.S == "" {
			return nil
		}
		if err := run("powercfg", "/setactive", s.Val.S); err != nil {
			// the High performance plan is hidden on some systems: restore it and retry
			if _, _, e2 := e.sys.Run("powercfg", "/duplicatescheme", s.Val.S, s.Val.S); e2 != nil {
				return err
			}
			return run("powercfg", "/setactive", s.Val.S)
		}
		return nil
	case "hib":
		if s.Val.N == 0 {
			return run("powercfg", "/hibernate", "off")
		}
		return run("powercfg", "/hibernate", "on")
	case "bcd":
		if !s.Exists {
			return run("bcdedit", "/deletevalue", "{current}", a.Name)
		}
		// put back the value that was there (Yes/No/a number), not always "yes"
		v := s.Val.S
		if v == "" {
			v = "yes"
		}
		if !reBcdVal.MatchString(v) {
			return fmt.Errorf("bcdedit %s: unexpected saved value %q", a.Name, v)
		}
		return run("bcdedit", "/set", "{current}", a.Name, v)
	case "dns":
		if !s.Exists {
			return run("netsh", "interface", "ipv4", "set", "dnsservers", a.Name, "dhcp")
		}
		srv := strings.Split(normServers(s.Val.S), ",")
		if err := run("netsh", "interface", "ipv4", "set", "dnsservers", a.Name, "static", srv[0], "primary", "validate=no"); err != nil {
			return err
		}
		for i, x := range srv[1:] {
			if err := run("netsh", "interface", "ipv4", "add", "dnsservers", a.Name, x, "index="+strconv.Itoa(i+2), "validate=no"); err != nil {
				return err
			}
		}
		return nil
	case "tcp":
		if !s.Exists {
			return nil
		}
		return run("netsh", "int", "tcp", "set", "global", a.Name+"="+strings.ToLower(s.Val.S))
	}
	return errors.New("unknown action kind " + a.Kind)
}

func (a Action) needsAdmin() bool {
	if a.Kind == "reg" {
		return !hkcuOnly(a.Key)
	}
	return true
}

func (a Action) Label() string {
	switch a.Kind {
	case "reg":
		return a.Key + ` → ` + a.Name
	case "svc":
		return "service " + a.Svc
	case "power":
		return "power " + a.Setting
	case "plan":
		return "power plan"
	case "hib":
		return "hibernation"
	case "bcd":
		return "bcdedit " + a.Name
	case "dns":
		return "DNS " + a.Name
	case "tcp":
		return "TCP " + a.Name
	}
	return a.Kind
}

// ---------- tweak status ----------

type Detail struct {
	Label   string `json:"label"`
	Current string `json:"current"`
	Desired string `json:"desired"`
	OK      bool   `json:"ok"`
}

type TweakView struct {
	Tweak
	Status     string   `json:"status"` // on | off | partial | na
	NA         L        `json:"na"`
	NeedsAdmin bool     `json:"needsAdmin"`
	Details    []Detail `json:"details"`
	EntryID    int64    `json:"entryId"` // active journal entry that can be reverted
}

func (e *Engine) applicable(t *Tweak) (bool, L) {
	si := e.info
	if e.locked[t.ID] {
		return false, t.Locked
	}
	if t.Win11Only && e.infoOK && !si.Win11 {
		return false, L{"Только для Windows 11", "Windows 11 only"}
	}
	if t.DesktopOnly && e.infoOK && si.Battery {
		return false, L{"Не для ноутбуков", "Not for laptops"}
	}
	if t.NoDualX3D && e.infoOK && platformOf(si).DualX3D {
		return false, L{"На двухкристальных Ryzen X3D нужна «Сбалансированная» схема с парковкой ядер", "Dual-CCD Ryzen X3D needs the Balanced plan with core parking"}
	}
	if t.NvidiaOnly && e.infoOK {
		nv := false
		for _, g := range si.GPUs {
			if strings.Contains(strings.ToLower(g.Name), "nvidia") {
				nv = true
			}
		}
		if !nv {
			return false, L{"Только для видеокарт NVIDIA", "NVIDIA GPUs only"}
		}
	}
	// a tweak made only of service actions for services that do not exist is not applicable
	allSvc, anySvc := true, false
	for _, a := range t.Actions {
		if a.Kind != "svc" {
			allSvc = false
			continue
		}
		if e.sys.RegKeyExists(svcRoot + a.Svc) {
			anySvc = true
		}
	}
	if allSvc && !anySvc && len(t.Actions) > 0 {
		return false, L{"Служба не установлена", "Service is not installed"}
	}
	return true, L{}
}

func (e *Engine) view(t *Tweak) TweakView {
	v := TweakView{Tweak: *t}
	ok, why := e.applicable(t)
	if !ok {
		v.Status, v.NA = "na", why
		return v
	}
	matched := 0
	acts := e.actionsOf(t)
	for _, a := range acts {
		cur := e.read(a)
		m := e.match(a, cur)
		if m {
			matched++
		}
		if a.needsAdmin() {
			v.NeedsAdmin = true
		}
		want := a.desired()
		if a.Kind == "svc" {
			sn := map[uint64]string{2: "Automatic", 3: "Manual", 4: "Disabled"}
			v.Details = append(v.Details, Detail{a.Label(), sn[cur.Val.N], sn[uint64(a.Start)], m})
			continue
		}
		v.Details = append(v.Details, Detail{a.Label(), cur.String(), want.String(), m})
	}
	switch {
	case matched == len(acts):
		v.Status = "on"
	case matched == 0:
		v.Status = "off"
	default:
		v.Status = "partial"
	}
	for i := len(e.journal) - 1; i >= 0; i-- {
		if en := e.journal[i]; en.TweakID == t.ID && !en.Reverted {
			v.EntryID = en.ID
			break
		}
	}
	return v
}

func (e *Engine) Views() []TweakView {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.viewsLocked()
}

// viewsLocked is Views for callers that already hold e.mu.
func (e *Engine) viewsLocked() []TweakView {
	e.cache = map[string]string{}
	defer func() { e.cache = nil }()
	out := make([]TweakView, 0, len(Catalog))
	for i := range Catalog {
		out = append(out, e.view(&Catalog[i]))
	}
	return out
}

func findTweak(id string) *Tweak {
	for i := range Catalog {
		if Catalog[i].ID == id {
			return &Catalog[i]
		}
	}
	return nil
}

// ---------- apply / revert ----------

type Result struct {
	ID      string   `json:"id"`
	OK      bool     `json:"ok"`
	Skipped bool     `json:"skipped,omitempty"`
	Error   string   `json:"error,omitempty"`
	Hint    *L       `json:"hint,omitempty"` // what to do instead, when the error has a known workaround
	Changes []Change `json:"changes,omitempty"`
}

// applyActions applies a set of actions atomically: if any action fails or does not
// verify, everything already changed in this set is rolled back.
func (e *Engine) applyActions(actions []Action, whatIf bool) ([]Change, error) {
	var done []Change
	// fail rolls back what this set already changed. If the rollback itself fails, the error says
	// so and the changes that stayed are returned, so the caller journals them and they can be undone.
	fail := func(err error) ([]Change, error) {
		if whatIf { // dry run: done holds hypothetical changes, there is nothing to roll back
			return nil, err
		}
		var left []Change
		var msgs []string
		for i := len(done) - 1; i >= 0; i-- {
			if werr := e.write(done[i].Action, done[i].Before); werr != nil {
				left = append([]Change{done[i]}, left...)
				msgs = append(msgs, done[i].Action.Label()+": "+werr.Error())
			}
		}
		if len(msgs) > 0 {
			e.log("rollback failed: %s", strings.Join(msgs, "; "))
			return left, fmt.Errorf("%w; rollback failed, these stayed changed: %s", err, strings.Join(msgs, "; "))
		}
		return nil, err
	}
	for _, a := range actions {
		before := e.read(a)
		if e.match(a, before) {
			continue
		}
		if before.Unknown {
			// without the current state there is nothing to roll back to: do not touch it
			return fail(fmt.Errorf("%s: current state could not be read, nothing changed", a.Label()))
		}
		if a.Kind == "svc" && !before.Exists {
			continue
		}
		want := a.desired()
		if whatIf {
			done = append(done, Change{a, before, want})
			continue
		}
		if a.needsAdmin() && !e.sys.IsAdmin() {
			return fail(errors.New("administrator rights required"))
		}
		if err := e.write(a, want); err != nil {
			// a multi-step write (DNS servers, power value + reactivation) can fail half-way:
			// if anything changed, roll this action back too
			if after := e.read(a); !sameState(after, before) {
				done = append(done, Change{a, before, after})
			}
			return fail(fmt.Errorf("%s: %w", a.Label(), err))
		}
		after := e.read(a)
		if !e.match(a, after) {
			done = append(done, Change{a, before, after})
			return fail(fmt.Errorf("%s: change did not take effect (blocked by policy or protection)", a.Label()))
		}
		done = append(done, Change{a, before, after})
	}
	return done, nil
}

// record adds a journal entry. The error is for the user: the change is in effect but the
// journal on disk does not have it, so after a restart it cannot be undone from here.
func (e *Engine) record(tweakID string, title L, reboot string, ch []Change, partial bool) (Entry, error) {
	en := Entry{ID: nowID(), TweakID: tweakID, Title: title,
		Time: time.Now().Format(time.RFC3339), Changes: ch, Reboot: reboot, Partial: partial}
	e.journal = append(e.journal, en)
	if err := e.saveJournal(); err != nil {
		e.log("journal save failed: %v", err)
		return en, fmt.Errorf("applied, but the journal could not be saved (undo will be lost after restart): %w", err)
	}
	return en, nil
}

func (e *Engine) Apply(ids []string, whatIf bool) []Result {
	e.mu.Lock()
	defer e.mu.Unlock()
	var res []Result
	for _, id := range ids {
		t := findTweak(id)
		if t == nil {
			res = append(res, Result{ID: id, Error: "unknown tweak"})
			continue
		}
		if ok, why := e.applicable(t); !ok {
			res = append(res, Result{ID: id, Skipped: true, Error: why.EN})
			continue
		}
		ch, err := e.applyActions(e.actionsOf(t), whatIf)
		if err != nil {
			e.log("apply %s failed: %v", id, err)
			r := Result{ID: id, Error: err.Error(), Changes: ch}
			if len(ch) > 0 { // rollback failed: journal what stayed changed
				if _, jerr := e.record(t.ID, t.Title, t.Reboot, ch, true); jerr != nil {
					r.Error += "; " + jerr.Error()
				}
			}
			if t.Locked.EN != "" && e.sys.IsAdmin() && isAccessDenied(err) {
				if e.locked == nil {
					e.locked = map[string]bool{}
				}
				e.locked[id] = true
				if b, err := json.Marshal(e.locked); err == nil {
					_ = os.MkdirAll(e.sys.DataDir(), 0o755)
					_ = os.WriteFile(e.lockedPath(), b, 0o644)
				}
				h := t.Locked
				r.Hint = &h
			}
			res = append(res, r)
			continue
		}
		if len(ch) == 0 {
			res = append(res, Result{ID: id, OK: true, Skipped: true})
			continue
		}
		r := Result{ID: id, OK: true, Changes: ch}
		if !whatIf {
			if _, err := e.record(t.ID, t.Title, t.Reboot, ch, false); err != nil {
				r.Error = err.Error()
			}
			e.log("applied %s (%d changes)", id, len(ch))
		}
		res = append(res, r)
	}
	return res
}

// ApplyAdhoc journals a set of actions that is not a catalog tweak (e.g. a startup toggle).
func (e *Engine) ApplyAdhoc(title L, actions []Action) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	ch, err := e.applyActions(actions, false)
	if err != nil {
		if len(ch) > 0 { // rollback failed: journal what stayed changed
			if _, jerr := e.record("", title, "", ch, true); jerr != nil {
				err = fmt.Errorf("%w; %v", err, jerr)
			}
		}
		return err
	}
	if len(ch) > 0 {
		if _, err := e.record("", title, "", ch, false); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) Revert(entryID int64) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.revert(entryID)
}

func (e *Engine) revert(entryID int64) error {
	for i := range e.journal {
		en := &e.journal[i]
		if en.ID != entryID {
			continue
		}
		if en.Reverted {
			return nil
		}
		if en.Manual != "" {
			return errors.New("reinstall from Microsoft Store")
		}
		// check everything first: a revert that stops half-way leaves the entry active but half undone
		for _, c := range en.Changes {
			if c.Action.needsAdmin() && !e.sys.IsAdmin() {
				return errors.New("administrator rights required")
			}
		}
		if err := e.newerTouching(i); err != nil {
			return err
		}
		var errs []string
		for j := len(en.Changes) - 1; j >= 0; j-- {
			c := en.Changes[j]
			if err := e.write(c.Action, c.Before); err != nil {
				errs = append(errs, c.Action.Label()+": "+err.Error())
			}
		}
		if len(errs) > 0 {
			return errors.New(strings.Join(errs, "; "))
		}
		en.Reverted = true
		e.log("reverted entry %d (%s)", en.ID, en.TweakID)
		return e.saveJournal()
	}
	return errors.New("journal entry not found")
}

// target identifies what an action changes, so two journal entries on the same setting can be found.
func (a Action) target() string {
	switch a.Kind {
	case "plan", "hib":
		return a.Kind
	case "svc":
		return "svc|" + strings.ToLower(a.Svc)
	case "power":
		return "power|" + strings.ToLower(a.Sub+a.Setting)
	case "dns":
		return "dns|" + strings.ToLower(a.Key)
	}
	return a.Kind + "|" + strings.ToLower(a.Key) + "|" + strings.ToLower(a.Name)
}

// newerTouching refuses to revert entry i while a newer active entry changed the same setting:
// restoring i's "before" would overwrite the newer change, and reverting the newer entry later
// would bring i's change back.
func (e *Engine) newerTouching(i int) error {
	mine := map[string]bool{}
	for _, c := range e.journal[i].Changes {
		mine[c.Action.target()] = true
	}
	for k := i + 1; k < len(e.journal); k++ {
		n := e.journal[k]
		if n.Reverted || n.Manual != "" {
			continue
		}
		for _, c := range n.Changes {
			if mine[c.Action.target()] {
				return fmt.Errorf("a newer change to %s is active (%s, %s): undo it first", c.Action.Label(), n.Title.EN, n.Time)
			}
		}
	}
	return nil
}

func (e *Engine) RevertAll() (int, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	n := 0
	var errs []string
	for i := len(e.journal) - 1; i >= 0; i-- {
		if e.journal[i].Reverted || e.journal[i].Manual != "" {
			continue
		}
		if err := e.revert(e.journal[i].ID); err != nil {
			errs = append(errs, err.Error())
			continue
		}
		n++
	}
	if len(errs) > 0 {
		return n, errors.New(strings.Join(errs, "; "))
	}
	return n, nil
}

func (e *Engine) Journal() []Entry {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]Entry, len(e.journal))
	copy(out, e.journal)
	return out
}

// Plan returns the tweaks a profile would apply right now.
// profile: 1 balanced, 2 competitive, 3 maximum.
func (e *Engine) Plan(profile int, views []TweakView) []string {
	var ids []string
	for _, v := range views {
		if v.Myth {
			if v.Status == "off" || v.Status == "partial" {
				if v.Evidence == "HARMFUL" || v.Evidence == "PLACEBO" {
					ids = append(ids, v.ID)
				}
			}
			continue
		}
		if v.Tier == 0 || v.Tier > profile || v.Status == "on" || v.Status == "na" {
			continue
		}
		ids = append(ids, v.ID)
	}
	return ids
}

func (e *Engine) SetInfo(si SystemInfo) {
	e.mu.Lock()
	e.info, e.infoOK = si, si.Err == "" || si.CPU != ""
	e.mu.Unlock()
}

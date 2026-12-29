//go:build !windows || fake

package main

import "testing"

// user report 27.11.2026 (v2 review): the first profile button "Windows default" must mean the factory
// Windows values for the catalog settings, not "as before VEXORA". Settings whose factory value is
// not known are never guessed: they are left alone and listed. "Undo everything VEXORA did" stays
// a separate action (journal).

func TestWinDefaultsCoverCatalog(t *testing.T) {
	for _, tw := range Catalog {
		if tw.Myth {
			if _, ok := WinDefaults[tw.ID]; ok {
				t.Errorf("%s: legacy tweaks already describe the Windows default, no separate entry", tw.ID)
			}
			continue
		}
		_, known := WinDefaults[tw.ID]
		why, unknown := WinDefaultUnknown[tw.ID]
		if known == unknown {
			t.Errorf("%s: must be either known (WinDefaults) or unknown (WinDefaultUnknown), known=%v unknown=%v", tw.ID, known, unknown)
		}
		if unknown && (why.RU == "" || why.EN == "") {
			t.Errorf("%s: unknown factory value needs a reason in both languages", tw.ID)
		}
		if known && len(WinDefaults[tw.ID]) != len(tw.Actions) {
			t.Errorf("%s: %d default actions for %d tweak actions", tw.ID, len(WinDefaults[tw.ID]), len(tw.Actions))
		}
		for i, a := range WinDefaults[tw.ID] {
			if i < len(tw.Actions) && a.target() != tw.Actions[i].target() {
				t.Errorf("%s: default action %d targets %s, tweak action targets %s", tw.ID, i, a.target(), tw.Actions[i].target())
			}
		}
	}
	for id := range WinDefaults {
		if findTweak(id) == nil {
			t.Errorf("WinDefaults: unknown tweak %s", id)
		}
	}
	for id := range WinDefaultUnknown {
		if findTweak(id) == nil {
			t.Errorf("WinDefaultUnknown: unknown tweak %s", id)
		}
	}
	// the ones the task names as not documented must never be guessed
	for _, id := range []string{"hags_on", "vbs_off"} {
		if _, ok := WinDefaultUnknown[id]; !ok {
			t.Errorf("%s: factory value depends on hardware/build, must be listed as unknown", id)
		}
	}
}

// The user had changed a setting by hand before VEXORA (menu delay 0) and the Xbox services were
// automatic: "undo everything" keeps that, "Windows default" puts the factory values back.
func TestResetDefaultsIsFactoryNotBeforeVexora(t *testing.T) {
	e, f := newTest(t, true)
	desk := `HKCU\Control Panel\Desktop`
	_ = f.RegSet(desk, "MenuShowDelay", *SZ("0"))
	_ = f.RegSet(kExpAdv, "HideFileExt", *DW(0))
	applyAll(t, e, e.Plan(2, e.Views()))
	applyAll(t, e, []string{"svc_print", "mpo_off", "vbs_off"})

	dp := e.DefaultsPlan(e.Views())
	if len(dp.Change) == 0 {
		t.Fatal("defaults plan: nothing to change after Competitive")
	}
	if len(dp.Unknown) == 0 {
		t.Fatal("defaults plan: unknown list is empty")
	}
	n, err := e.ResetDefaults()
	if err != nil {
		t.Fatalf("reset %d: %v", n, err)
	}
	want := map[[2]string]*RV{
		{desk, "MenuShowDelay"}:           SZ("400"),
		{kExpAdv, "HideFileExt"}:          DW(1),
		{kMouse, "MouseSpeed"}:            SZ("1"),
		{kMouse, "MouseThreshold1"}:       SZ("6"),
		{kAccess + "StickyKeys", "Flags"}: SZ("510"),
	}
	for k, w := range want {
		v, ok, _ := f.RegGet(k[0], k[1])
		if !ok || !v.Equal(*w) {
			t.Errorf("%s\\%s = %v (exists %v), factory %s", k[0], k[1], v, ok, w)
		}
	}
	for _, k := range [][2]string{{kDwm, "OverlayTestMode"}, {kPolDC, "AllowTelemetry"}, {kPolEdge, "StartupBoostEnabled"}} {
		if _, ok, _ := f.RegGet(k[0], k[1]); ok {
			t.Errorf("%s\\%s still set, factory = absent", k[0], k[1])
		}
	}
	for svc, st := range map[string]uint64{"Spooler": 2, "XblAuthManager": 3, "DiagTrack": 2, "dmwappushservice": 3} {
		if v, _, _ := f.RegGet(svcRoot+svc, "Start"); v.N != st {
			t.Errorf("service %s start %d, factory %d", svc, v.N, st)
		}
	}
	if d, _, _ := f.RegGet(svcRoot+"WSearch", "DelayedAutostart"); d.N != 1 {
		t.Errorf("WSearch: factory is automatic (delayed start), DelayedAutostart=%d", d.N)
	}
	// unknown factory value: left exactly as VEXORA set it
	if v, _, _ := f.RegGet(kDG, "EnableVirtualizationBasedSecurity"); v.N != 0 {
		t.Errorf("vbs_off has no known factory value and must not be touched, got %d", v.N)
	}
	if left := e.DefaultsPlan(e.Views()).Change; len(left) != 0 {
		t.Errorf("after reset still differs from factory: %+v", left)
	}
	// VEXORA changes stay active only where the factory value is unknown (left alone, listed)
	for _, v := range e.Views() {
		if v.EntryID != 0 && !v.Myth {
			if _, unk := WinDefaultUnknown[v.ID]; !unk {
				t.Errorf("%s: factory value is known, but the VEXORA change is still active", v.ID)
			}
		}
	}
}

// The reset is journaled: "undo everything VEXORA did" brings back the state before VEXORA,
// the reset included.
func TestResetDefaultsUndoable(t *testing.T) {
	e, f := newTest(t, true)
	_ = f.RegSet(`HKCU\Control Panel\Desktop`, "MenuShowDelay", *SZ("0"))
	before := snapshot(f)
	applyAll(t, e, e.Plan(2, e.Views()))
	if _, err := e.ResetDefaults(); err != nil {
		t.Fatal(err)
	}
	if snapshot(f) == before {
		t.Fatal("setup: reset changed nothing compared with before VEXORA")
	}
	if _, err := e.RevertAll(); err != nil {
		t.Fatal(err)
	}
	if snapshot(f) != before {
		t.Errorf("undo everything after Windows default is not the state before VEXORA")
	}
}

func TestResetDefaultsNeedsAdmin(t *testing.T) {
	e, f := newTest(t, false)
	before := snapshot(f)
	dp := e.DefaultsPlan(e.Views())
	if !dp.NeedsAdmin {
		t.Fatal("factory reset touches HKLM/services, plan must say admin is needed")
	}
	if _, err := e.ResetDefaults(); err == nil {
		t.Fatal("reset without admin must refuse")
	}
	if snapshot(f) != before {
		t.Error("refused reset changed something")
	}
}

func TestStateHasDefaultsPlan(t *testing.T) {
	e, _ := newTest(t, true)
	st := (&App{eng: e}).State()
	if st.Defaults.Change == nil || len(st.Defaults.Unknown) == 0 {
		t.Fatalf("state defaults: %+v", st.Defaults)
	}
	ids := map[string]bool{}
	for _, it := range st.Defaults.Unknown {
		ids[it.TweakID] = true
		if it.Why.RU == "" {
			t.Errorf("%s: unknown without a reason", it.TweakID)
		}
	}
	if !ids["vbs_off"] || !ids["hags_on"] {
		t.Errorf("unknown list misses vbs_off/hags_on: %v", ids)
	}
}

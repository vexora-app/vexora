//go:build !windows || fake

package main

import "testing"

// User's admin check 19.11.2026: there was no way back from a higher profile to Balanced,
// and no way back to the Windows state before VEXORA. These tests pin both.

func applyAll(t *testing.T, e *Engine, ids []string) {
	t.Helper()
	for _, r := range e.Apply(ids, false) {
		if r.Error != "" {
			t.Fatalf("%s: %s", r.ID, r.Error)
		}
	}
}

func tierOf(id string) int {
	if tw := findTweak(id); tw != nil {
		return tw.Tier
	}
	return -1
}

func TestDowngradeToBalanced(t *testing.T) {
	e, f := newTest(t, true)
	applyAll(t, e, e.Plan(1, e.Views()))
	balanced := snapshot(f)
	applyAll(t, e, e.Plan(3, e.Views()))
	if snapshot(f) == balanced {
		t.Fatal("test setup: Maximum changed nothing over Balanced")
	}
	dp := e.DowngradePlan(1, e.Views())
	if len(dp.Revert) == 0 || len(dp.Keep) != 0 {
		t.Fatalf("plan: revert %d keep %d", len(dp.Revert), len(dp.Keep))
	}
	for _, it := range dp.Revert {
		if it.Tier <= 1 || tierOf(it.TweakID) <= 1 {
			t.Errorf("%s (tier %d) would be undone by going down to Balanced", it.TweakID, it.Tier)
		}
	}
	n, err := e.Downgrade(1)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(dp.Revert) {
		t.Errorf("reverted %d entries, plan showed %d", n, len(dp.Revert))
	}
	if snapshot(f) != balanced {
		t.Fatalf("down to Balanced did not restore the Balanced state:\n%s\n---\n%s", balanced, snapshot(f))
	}
	if left := e.DowngradePlan(1, e.Views()); len(left.Revert) != 0 {
		t.Fatalf("still something to undo: %v", left.Revert)
	}
	if p := e.Plan(1, e.Views()); len(p) != 0 {
		t.Fatalf("Balanced changes were undone too: %v", p)
	}
}

// A setting that was already like that before VEXORA has no journal entry: it is listed, never touched.
func TestDowngradeKeepsSettingsFromBeforeVexora(t *testing.T) {
	e, f := newTest(t, true)
	var pre *Tweak
	for i := range Catalog {
		tw := &Catalog[i]
		if tw.Tier != 2 || tw.Myth || tw.Dyn != nil || len(tw.Actions) == 0 {
			continue
		}
		allReg := true
		for _, a := range tw.Actions {
			allReg = allReg && a.Kind == "reg"
		}
		if ok, _ := e.applicable(tw); allReg && ok {
			pre = tw
			break
		}
	}
	if pre == nil {
		t.Skip("no tier-2 registry-only tweak in the catalog")
	}
	for _, a := range pre.Actions { // set by the user / another tool, not by VEXORA
		if err := e.write(a, a.desired()); err != nil {
			t.Fatal(err)
		}
	}
	if s := status(e, pre.ID); s != "on" {
		t.Fatalf("setup: %s is %s", pre.ID, s)
	}
	applyAll(t, e, e.Plan(2, e.Views()))
	dp := e.DowngradePlan(1, e.Views())
	kept := false
	for _, it := range dp.Keep {
		kept = kept || it.TweakID == pre.ID
	}
	for _, it := range dp.Revert {
		if it.TweakID == pre.ID {
			t.Fatalf("%s was set before VEXORA but is in the undo list", pre.ID)
		}
	}
	if !kept {
		t.Fatalf("%s missing from the 'was like this before VEXORA' list", pre.ID)
	}
	if _, err := e.Downgrade(1); err != nil {
		t.Fatal(err)
	}
	if s := status(e, pre.ID); s != "on" {
		t.Fatalf("%s changed by the downgrade: %s", pre.ID, s)
	}
	_ = f
}

func TestDowngradeToWindowsDefault(t *testing.T) {
	e, f := newTest(t, true)
	before := snapshot(f)
	applyAll(t, e, e.Plan(3, e.Views()))
	active := 0
	for _, en := range e.Journal() {
		if !en.Reverted && en.Manual == "" {
			active++
		}
	}
	dp := e.DowngradePlan(0, e.Views())
	if len(dp.Revert) != active {
		t.Fatalf("Windows default lists %d changes, journal has %d active", len(dp.Revert), active)
	}
	if _, err := e.Downgrade(0); err != nil {
		t.Fatal(err)
	}
	if snapshot(f) != before {
		t.Fatalf("Windows default did not return to the state before VEXORA:\n%s\n---\n%s", before, snapshot(f))
	}
}

// Without admin rights nothing is undone at all, not just the admin part.
func TestDowngradeWithoutAdminTouchesNothing(t *testing.T) {
	e, f := newTest(t, true)
	applyAll(t, e, e.Plan(1, e.Views()))
	applyAll(t, e, e.Plan(3, e.Views()))
	maxState := snapshot(f)
	f.admin = false
	dp := e.DowngradePlan(1, e.Views())
	if !dp.NeedsAdmin {
		t.Fatal("plan does not say admin rights are needed")
	}
	if _, err := e.Downgrade(1); err == nil {
		t.Fatal("downgrade without admin succeeded")
	}
	if snapshot(f) != maxState {
		t.Fatal("refused downgrade changed the machine")
	}
}

func TestDowngradeBadProfile(t *testing.T) {
	e, _ := newTest(t, true)
	if _, err := e.Downgrade(4); err == nil {
		t.Fatal("profile 4 accepted")
	}
}

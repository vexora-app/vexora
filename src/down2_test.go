//go:build !windows || fake

package main

import "testing"

// User's check 26.11.2026: "going down from a stronger preset to a lighter one does not work".
// The 21.11 tests applied Balanced first and then the higher profile, so tier-1 and tier-2
// entries never interleaved. The user applies one profile in one go.

func TestDownCompetitiveOneShotToBalanced(t *testing.T) {
	e, f := newTest(t, true)
	before := snapshot(f)
	applyAll(t, e, e.Plan(2, e.Views()))
	if snapshot(f) == before {
		t.Fatal("setup: Competitive changed nothing")
	}
	dp := e.DowngradePlan(1, e.Views())
	if len(dp.Revert) == 0 {
		t.Fatal("nothing to undo after Competitive")
	}
	n, err := e.Downgrade(1)
	if err != nil {
		t.Fatalf("reverted %d: %v", n, err)
	}
	for _, v := range e.Views() {
		if !v.Myth && v.Tier == 2 && v.EntryID != 0 {
			t.Errorf("%s (Competitive) still active after going down to Balanced", v.ID)
		}
	}
	if p := e.Plan(1, e.Views()); len(p) != 0 {
		t.Errorf("Balanced is no longer complete after going down: %v", p)
	}
}

// User's journal on the fake model (26.11 probe): the saved profile was Competitive, nothing above it
// was applied, so the overview showed no way down at all after launch. The overview needs to know
// which profile is in effect now to offer "go down" without the user hunting for it.
func TestAppliedProfile(t *testing.T) {
	e, _ := newTest(t, true)
	if p, n := e.AppliedProfile(e.Views()); p != 0 || n != 0 {
		t.Fatalf("clean machine: applied %d, active %d", p, n)
	}
	applyAll(t, e, e.Plan(2, e.Views()))
	p, n := e.AppliedProfile(e.Views())
	if p != 2 || n == 0 {
		t.Fatalf("after Competitive: applied %d, active %d", p, n)
	}
	if _, err := e.Downgrade(1); err != nil {
		t.Fatal(err)
	}
	if p, _ := e.AppliedProfile(e.Views()); p != 1 {
		t.Fatalf("after going down to Balanced: applied %d", p)
	}
	if _, err := e.Downgrade(0); err != nil {
		t.Fatal(err)
	}
	if p, n := e.AppliedProfile(e.Views()); p != 0 || n != 0 {
		t.Fatalf("after undoing everything: applied %d, active %d", p, n)
	}
}

// The overview gets a down plan for every profile button, Maximum included (it used to be missing).
func TestStateHasDownPlanForEveryProfile(t *testing.T) {
	e, _ := newTest(t, true)
	applyAll(t, e, e.Plan(2, e.Views()))
	a := &App{eng: e}
	st := a.State()
	if st.Applied != 2 || st.Active == 0 {
		t.Fatalf("state: applied %d active %d", st.Applied, st.Active)
	}
	if len(st.Down) != 4 || st.Down[3].Revert == nil || len(st.Down[1].Revert) == 0 {
		t.Fatalf("down plans: %+v", st.Down)
	}
}

func TestDownMaximumOneShotToCompetitiveThenWindows(t *testing.T) {
	e, f := newTest(t, true)
	before := snapshot(f)
	applyAll(t, e, e.Plan(3, e.Views()))
	if _, err := e.Downgrade(2); err != nil {
		t.Fatal(err)
	}
	if p := e.Plan(2, e.Views()); len(p) != 0 {
		t.Errorf("Competitive is no longer complete: %v", p)
	}
	if _, err := e.Downgrade(1); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Downgrade(0); err != nil {
		t.Fatal(err)
	}
	if snapshot(f) != before {
		t.Fatalf("not back to the state before VEXORA")
	}
}

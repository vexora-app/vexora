package main

import (
	"errors"
	"fmt"
	"strings"
)

// Going down a profile (User's admin check 19.11.2026): undo what VEXORA applied above the chosen
// profile, newest first. Profile 0 = "Windows default" = undo every VEXORA change, i.e. the state
// before VEXORA, not factory defaults (that is ResetDefaults, windefault.go). Settings that were already like that before VEXORA have no
// journal entry: they are listed and never touched.

type DownItem struct {
	TweakID    string `json:"tweakId,omitempty"`
	Title      L      `json:"title"`
	Tier       int    `json:"tier"`
	EntryID    int64  `json:"entryId,omitempty"`
	Time       string `json:"time,omitempty"`
	NeedsAdmin bool   `json:"needsAdmin,omitempty"`
	Why        L      `json:"why"` // Windows default: why the factory value is unknown
}

type DownPlan struct {
	Revert     []DownItem `json:"revert"` // journal entries that will be undone, newest first
	Keep       []DownItem `json:"keep"`   // above the profile, but not set by VEXORA: left as they are
	NeedsAdmin bool       `json:"needsAdmin"`
}

func entryNeedsAdmin(en Entry) bool {
	for _, c := range en.Changes {
		if c.Action.needsAdmin() {
			return true
		}
	}
	return false
}

// downLocked returns the journal indexes to undo (newest first) and the plan shown to the user.
func (e *Engine) downLocked(profile int, views []TweakView) ([]int, DownPlan) {
	dp := DownPlan{Revert: []DownItem{}, Keep: []DownItem{}}
	above := map[string]bool{}
	tier := map[string]int{}
	for _, v := range views {
		tier[v.ID] = v.Tier
		if profile == 0 || v.Myth || v.Tier <= profile {
			continue
		}
		// Tier 0 = manual only: never part of a profile, so going down a profile leaves it alone.
		if v.Tier == 0 {
			continue
		}
		above[v.ID] = true
		if (v.Status == "on" || v.Status == "partial") && v.EntryID == 0 {
			dp.Keep = append(dp.Keep, DownItem{TweakID: v.ID, Title: v.Title, Tier: v.Tier})
		}
	}
	var idx []int
	for i := len(e.journal) - 1; i >= 0; i-- {
		en := e.journal[i]
		if en.Reverted || en.Manual != "" {
			continue
		}
		if profile != 0 && !above[en.TweakID] {
			continue
		}
		idx = append(idx, i)
		na := entryNeedsAdmin(en)
		dp.NeedsAdmin = dp.NeedsAdmin || na
		dp.Revert = append(dp.Revert, DownItem{TweakID: en.TweakID, Title: en.Title, Tier: tier[en.TweakID], EntryID: en.ID, Time: en.Time, NeedsAdmin: na})
	}
	return idx, dp
}

// AppliedProfile tells which profile VEXORA has in effect now: the highest profile tier among tweaks
// with an active journal entry (0 = none), and how many journal entries "undo everything" would undo.
// The overview uses it to offer the way down right after launch (user report 26.11.2026 did not find it).
func (e *Engine) AppliedProfile(views []TweakView) (profile, active int) {
	for _, v := range views {
		if !v.Myth && v.EntryID != 0 && v.Tier > profile {
			profile = v.Tier
		}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, en := range e.journal {
		if !en.Reverted && en.Manual == "" {
			active++
		}
	}
	return profile, active
}

// DowngradePlan previews Downgrade. profile: 0 Windows default (before VEXORA), 1 balanced, 2 competitive.
func (e *Engine) DowngradePlan(profile int, views []TweakView) DownPlan {
	e.mu.Lock()
	defer e.mu.Unlock()
	_, dp := e.downLocked(profile, views)
	return dp
}

// Downgrade undoes the VEXORA changes above profile, newest first. Without admin rights nothing is
// undone when any of them needs admin (a half-done downgrade would match no profile).
func (e *Engine) Downgrade(profile int) (int, error) {
	if profile < 0 || profile > 2 {
		return 0, fmt.Errorf("bad profile %d", profile)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	views := e.viewsLocked()
	idx, dp := e.downLocked(profile, views)
	if dp.NeedsAdmin && !e.sys.IsAdmin() {
		e.log("downgrade to profile %d refused: administrator rights required (%d to undo)", profile, len(idx))
		return 0, errors.New("administrator rights required")
	}
	n := 0
	var errs []string
	for _, i := range idx {
		if err := e.revert(e.journal[i].ID); err != nil {
			errs = append(errs, e.journal[i].Title.EN+": "+err.Error())
			continue
		}
		n++
	}
	e.log("downgrade to profile %d: %d reverted, %d failed", profile, n, len(errs))
	if len(errs) > 0 {
		return n, errors.New(strings.Join(errs, "; "))
	}
	return n, nil
}

//go:build fake

package main

import "testing"

// Simple mode shows critical and warn findings: each needs an everyday-words variant.
func TestSeriousFindingsHaveEasyText(t *testing.T) {
	f := newFakeSys(t.TempDir(), true)
	e := NewEngine(f)
	si := f.Discover()
	for _, x := range append(Findings(si, e.Views()), e.Checks(si)...) {
		if (x.Level == "critical" || x.Level == "warn") && x.Easy == nil {
			t.Errorf("no simple text for %q", x.Title.EN)
		}
	}
}

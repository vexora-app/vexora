//go:build !windows || fake

package main

import "testing"

// A dry run whose set fails half-way must not "roll back" hypothetical changes into the registry.
func TestWhatIfFailureWritesNothing(t *testing.T) {
	e, f := newTest(t, true)
	const k = `HKCU\Software\VexoraTest`
	one := DW(1)
	actions := []Action{
		{Kind: "reg", Key: k, Name: "A", Val: one},
		{Kind: "reg", Key: k + `\Broken`, Name: "B", Val: one},
	}
	f.regErr = map[string]bool{lk(k + `\Broken`): true}
	writes := 0
	f.wHook = func(op, key, name string) error { writes++; return nil }
	ch, err := e.applyActions(actions, true)
	if err == nil {
		t.Fatal("unreadable state: expected an error")
	}
	if len(ch) != 0 || writes != 0 {
		t.Fatalf("what-if: %d registry writes, %d changes returned", writes, len(ch))
	}
}

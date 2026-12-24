//go:build !windows || fake

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Audit 19.11.2026 — each test failed on 538ee7a and passes after its fix.

// A1) An action that fails half-way (DNS: primary set, secondary refused) is rolled back,
// not left changed without a journal entry.
func TestHalfWrittenActionRolledBack(t *testing.T) {
	e, f := newTest(t, true)
	ni := e.NetDiscover()
	f.runHook = func(name string, args []string) (string, int, bool) {
		if name == "netsh" && len(args) > 2 && args[2] == "add" {
			return "The parameter is incorrect.", 1, true
		}
		return "", 0, false
	}
	if err := e.NetSetDNS(ni, ni.Active().GUID, "cloudflare"); err == nil {
		t.Fatal("half-failed DNS change reported as success")
	}
	if v, ok, _ := f.RegGet(tcpipIf+fakeEth, "NameServer"); ok && v.S != "" {
		t.Fatalf("DNS left half-changed without a journal entry: %q (journal %d)", v.S, len(e.Journal()))
	}
}

// A2) Reverting a power setting writes it back into the scheme it was changed in,
// even if another plan is active by then.
func TestPowerRevertGoesToOriginalScheme(t *testing.T) {
	e, f := newTest(t, true)
	if r := e.Apply([]string{"core_parking_off"}, false); r[0].Error != "" || f.power[subProc+setParkMin] != 100 {
		t.Fatalf("apply: %+v park=%d", r[0], f.power[subProc+setParkMin])
	}
	parkEntry := e.Journal()[0].ID
	if r := e.Apply([]string{"plan_high"}, false); r[0].Error != "" || f.plan != planHigh {
		t.Fatalf("plan: %+v %s", r[0], f.plan)
	}
	if err := e.Revert(parkEntry); err != nil {
		t.Fatal(err)
	}
	if f.power[subProc+setParkMin] != 10 {
		t.Fatalf("Balanced scheme still has the tweaked value %d; High performance got %v", f.power[subProc+setParkMin], f.powerOther)
	}
	if _, ok := f.powerOther[planHigh+"|"+subProc+setParkMin]; ok {
		t.Fatalf("revert wrote into the High performance scheme: %v", f.powerOther)
	}
}

// A3) A revert that cannot finish for lack of admin rights changes nothing (no half-reverted entry).
func TestRevertWithoutAdminTouchesNothing(t *testing.T) {
	e, f := newTest(t, true)
	const lm, cu = `HKLM\SOFTWARE\VxTest`, `HKCU\Software\VxTest`
	if err := e.ApplyAdhoc(L{"x", "x"}, []Action{reg(lm, "A", DW(1)), reg(cu, "B", DW(1))}); err != nil {
		t.Fatal(err)
	}
	f.admin = false
	if err := e.Revert(e.Journal()[0].ID); err == nil {
		t.Fatal("revert without admin succeeded")
	}
	if v, ok, _ := f.RegGet(cu, "B"); !ok || v.N != 1 {
		t.Fatalf("HKCU part reverted although the entry stays active: %v %v", v, ok)
	}
}

// A4) Reverting an older entry while a newer one changed the same thing would restore a stale
// value, and a later "revert all" would then re-apply the older change. It is refused.
func TestRevertOlderEntryBlockedByNewer(t *testing.T) {
	e, f := newTest(t, true)
	ni := e.NetDiscover()
	guid := ni.Active().GUID
	if err := e.NetSetDNS(ni, guid, "cloudflare"); err != nil {
		t.Fatal(err)
	}
	if err := e.NetSetDNS(ni, guid, "google"); err != nil {
		t.Fatal(err)
	}
	ns := func() string { v, _, _ := f.RegGet(tcpipIf+fakeEth, "NameServer"); return v.S }
	j := e.Journal()
	if err := e.Revert(j[0].ID); err == nil || !strings.Contains(err.Error(), "newer") {
		t.Fatalf("older entry reverted under a newer one (err %v, DNS now %q)", err, ns())
	}
	if !strings.HasPrefix(ns(), "8.8.8.8") {
		t.Fatalf("DNS changed by a refused revert: %q", ns())
	}
	if _, err := e.RevertAll(); err != nil {
		t.Fatal(err)
	}
	if ns() != "" {
		t.Fatalf("revert all did not return to DHCP: %q", ns())
	}
}

// A5) Restoring CS2 files keeps a copy of the current version (Steam rewrites localconfig.vdf,
// the user may have changed video settings in game): nothing is overwritten without a copy.
func TestCS2RestoreKeepsCurrentCopy(t *testing.T) {
	e, f := newTest(t, true)
	st := e.CS2()
	if err := e.CS2Apply(CS2Request{Video: true}); err != nil {
		t.Fatal(err)
	}
	const edit = "\"video.cfg\"\n{\n\t\"setting.user_edit\"\t\t\"1\"\n}\n"
	_ = os.WriteFile(st.VideoFile, []byte(edit), 0o644)
	if err := e.CS2Restore(); err != nil {
		t.Fatal(err)
	}
	m, _ := filepath.Glob(filepath.Join(f.DataDir(), "quarantine", "cs2", "*", "*cs2_video.txt"))
	if len(m) != 1 {
		t.Fatalf("current file overwritten without a copy: %v", m)
	}
	if b, _ := os.ReadFile(m[0]); string(b) != edit {
		t.Fatalf("kept copy = %q", b)
	}
}

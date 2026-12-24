//go:build !windows || fake

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 1) A corrupt journal is kept aside and reported; a failed journal save after apply is reported.
func TestCorruptJournalKeptAndReported(t *testing.T) {
	f := newFakeSys(t.TempDir(), true)
	_ = os.MkdirAll(f.DataDir(), 0o755)
	jp := filepath.Join(f.DataDir(), "journal.json")
	if err := os.WriteFile(jp, []byte(`[{"id":1,"changes":[`), 0o644); err != nil {
		t.Fatal(err)
	}
	e := NewEngine(f)
	if e.JournalErr() == "" {
		t.Fatal("corrupt journal not reported")
	}
	m, _ := filepath.Glob(filepath.Join(f.DataDir(), "journal.corrupt-*.json"))
	if len(m) != 1 {
		t.Fatalf("corrupt journal copy not kept: %v", m)
	}
	if b, _ := os.ReadFile(m[0]); string(b) != `[{"id":1,"changes":[` {
		t.Fatalf("copy differs: %q", b)
	}
}

func TestJournalSaveErrorShown(t *testing.T) {
	e, f := newTest(t, true)
	_ = os.MkdirAll(filepath.Join(f.DataDir(), "journal.json.tmp"), 0o755) // writing the temp file fails
	id := ""
	for _, tw := range Catalog {
		if status(e, tw.ID) == "off" && tw.Dyn == nil {
			id = tw.ID
			break
		}
	}
	res := e.Apply([]string{id}, false)
	if !strings.Contains(res[0].Error, "journal") {
		t.Fatalf("journal save error not shown: %+v", res[0])
	}
	if err := e.ApplyAdhoc(L{"x", "x"}, []Action{{Kind: "reg", Key: `HKCU\Software\VxTest`, Name: "A", Val: DW(1)}}); err == nil || !strings.Contains(err.Error(), "journal") {
		t.Fatalf("adhoc journal save error not shown: %v", err)
	}
}

// 3) Reverting a bcdedit change restores the original value, not always "yes".
func TestBcdRevertRestoresOriginal(t *testing.T) {
	e, f := newTest(t, true)
	f.bcd = map[string]string{"useplatformclock": "No", "disabledynamictick": "Yes"}
	res := e.Apply([]string{"myth_bcd_timers"}, false)
	if res[0].Error != "" || len(f.bcd) != 0 {
		t.Fatalf("apply: %+v bcd=%v", res[0], f.bcd)
	}
	if err := e.Revert(e.Journal()[0].ID); err != nil {
		t.Fatal(err)
	}
	if f.bcd["useplatformclock"] != "No" || f.bcd["disabledynamictick"] != "Yes" {
		t.Fatalf("bcd not restored: %v", f.bcd)
	}
}

// 2) A failed registry read is not "value absent": nothing is written, and an unknown
// original state is never "restored" by deleting the value (registry or DNS).
func TestRegReadErrorNotTreatedAsAbsent(t *testing.T) {
	e, f := newTest(t, true)
	const k = `HKCU\Software\VxTest`
	_ = f.RegSet(k, "A", *DW(5))
	f.regErr = map[string]bool{lk(k): true}
	if err := e.ApplyAdhoc(L{"x", "x"}, []Action{{Kind: "reg", Key: k, Name: "A", Val: DW(1)}}); err == nil {
		t.Fatal("applied although the current value could not be read")
	}
	if v, ok := f.reg[lk(k)]["A"]; !ok || v.N != 5 {
		t.Fatalf("value changed or deleted: %v %v", v, ok)
	}
	if len(e.Journal()) != 0 {
		t.Fatalf("journaled: %+v", e.Journal())
	}
}

func TestRevertNeverDeletesUnknownOriginal(t *testing.T) {
	e, f := newTest(t, true)
	const k = `HKCU\Software\VxTest`
	_ = f.RegSet(k, "A", *DW(1))
	a := Action{Kind: "reg", Key: k, Name: "A", Val: DW(1)}
	e.journal = append(e.journal, Entry{ID: 42, Changes: []Change{{Action: a, Before: State{Unknown: true}, After: State{Exists: true, Val: *DW(1)}}}})
	_ = e.Revert(42)
	if _, ok := f.reg[lk(k)]["A"]; !ok {
		t.Fatal("revert deleted a value whose original state was unknown")
	}
}

func TestDNSReadErrorNotTreatedAsDHCP(t *testing.T) {
	e, f := newTest(t, true)
	ni := e.NetDiscover()
	k := tcpipIf + fakeEth
	_ = f.RegSet(k, "NameServer", *SZ("9.9.9.9"))
	f.regErr = map[string]bool{lk(k): true}
	if err := e.NetSetDNS(ni, ni.Active().GUID, "cloudflare"); err == nil {
		t.Fatal("DNS changed although the current servers could not be read")
	}
	if v := f.reg[lk(k)]["NameServer"]; v.S != "9.9.9.9" {
		t.Fatalf("DNS servers lost: %q", v.S)
	}
	e.journal = append(e.journal, Entry{ID: 43, Changes: []Change{{Action: dnsAction(ni.Active(), []string{"1.1.1.1"}), Before: State{Unknown: true}}}})
	f.regErr = nil
	_ = e.Revert(43)
	if v := f.reg[lk(k)]["NameServer"]; v.S != "9.9.9.9" {
		t.Fatalf("revert switched DNS to DHCP although the original was unknown: %q", v.S)
	}
}

// 4) A failed rollback inside apply is reported, and what stayed changed is journaled.
func TestFailedRollbackReportedAndJournaled(t *testing.T) {
	e, f := newTest(t, true)
	sticky, toggle := lk(kAccess+"StickyKeys"), lk(kAccess+"ToggleKeys")
	n := 0
	f.wHook = func(op, key, name string) error {
		switch lk(key) {
		case toggle:
			return errors.New("write failed")
		case sticky:
			if n++; n > 1 { // the rollback write
				return errors.New("rollback write failed")
			}
		}
		return nil
	}
	res := e.Apply([]string{"sticky_keys_off"}, false)
	if res[0].OK || !strings.Contains(res[0].Error, "rollback") {
		t.Fatalf("rollback failure not shown: %+v", res[0])
	}
	j := e.Journal()
	if len(j) != 1 || len(j[0].Changes) != 1 || lk(j[0].Changes[0].Action.Key) != sticky || !j[0].Partial {
		t.Fatalf("partial state not journaled: %+v", j)
	}
	f.wHook = nil
	if err := e.Revert(j[0].ID); err != nil {
		t.Fatal(err)
	}
	if v := f.reg[sticky]["Flags"]; v.S != "510" {
		t.Fatalf("partial entry did not revert: %v", v)
	}
	n = 0
	f.wHook = func(op, key, name string) error {
		if key == `HKCU\Software\VxB` {
			return errors.New("write failed")
		}
		if key == `HKCU\Software\VxA` {
			if n++; n > 1 {
				return errors.New("rollback write failed")
			}
		}
		return nil
	}
	err := e.ApplyAdhoc(L{"x", "x"}, []Action{{Kind: "reg", Key: `HKCU\Software\VxA`, Name: "A", Val: DW(1)}, {Kind: "reg", Key: `HKCU\Software\VxB`, Name: "B", Val: DW(1)}})
	if err == nil || !strings.Contains(err.Error(), "rollback") || len(e.Journal()) != 2 {
		t.Fatalf("adhoc: err=%v journal=%d", err, len(e.Journal()))
	}
}

// 5) CS2 restore moves files created after the backup into quarantine instead of deleting them.
func TestCS2RestoreQuarantinesNewFiles(t *testing.T) {
	e, f := newTest(t, true)
	st := e.CS2()
	if err := e.CS2Apply(CS2Request{Autoexec: true}); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(st.CfgDir, "wintuner.cfg")
	_ = os.WriteFile(cfg, []byte("// user edit\n"), 0o644)
	if err := e.CS2Restore(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cfg); err == nil {
		t.Fatal("file created after the backup left in place")
	}
	m, _ := filepath.Glob(filepath.Join(f.DataDir(), "quarantine", "cs2", "*", "*wintuner.cfg"))
	if len(m) != 1 {
		t.Fatalf("file not quarantined: %v", m)
	}
	if b, _ := os.ReadFile(m[0]); string(b) != "// user edit\n" {
		t.Fatalf("quarantined content = %q", b)
	}
}

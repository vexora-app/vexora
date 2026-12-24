//go:build !windows || fake

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTest(t *testing.T, admin bool) (*Engine, *fakeSys) {
	f := newFakeSys(t.TempDir(), admin)
	e := NewEngine(f)
	e.SetInfo(f.Discover())
	return e, f
}

func status(e *Engine, id string) string {
	for _, v := range e.Views() {
		if v.ID == id {
			return v.Status
		}
	}
	return "?"
}

func snapshot(f *fakeSys) string {
	return fmt.Sprint(f.reg, f.power, f.plan, f.bcd)
}

func TestCatalogSane(t *testing.T) {
	seen := map[string]bool{}
	for _, tw := range Catalog {
		if seen[tw.ID] {
			t.Errorf("duplicate id %s", tw.ID)
		}
		seen[tw.ID] = true
		if tw.Title.RU == "" || tw.Title.EN == "" || tw.Desc.RU == "" || tw.Desc.EN == "" || tw.Why.RU == "" || tw.Why.EN == "" {
			t.Errorf("%s: missing text", tw.ID)
		}
		if len(tw.Actions) == 0 && tw.Dyn == nil {
			t.Errorf("%s: no actions", tw.ID)
		}
		if !strings.Contains("MEASURED PLAUSIBLE PLACEBO HARMFUL", tw.Evidence) || !strings.Contains("SAFE LOW MODERATE HIGH EXPERIMENTAL", tw.Risk) {
			t.Errorf("%s: bad evidence/risk", tw.ID)
		}
		if tw.Risk == "HIGH" && tw.Tier != 0 && tw.Tier != 3 {
			t.Errorf("%s: high-risk tweak in an automatic tier below Maximum", tw.ID)
		}
		if !tw.Myth && (tw.Evidence == "PLACEBO" || tw.Evidence == "HARMFUL") {
			t.Errorf("%s: placebo/harmful tweak offered for applying", tw.ID)
		}
		for _, a := range tw.Actions {
			if a.Kind == "reg" && !strings.HasPrefix(a.Key, "HKLM\\") && !strings.HasPrefix(a.Key, "HKCU\\") {
				t.Errorf("%s: bad key %s", tw.ID, a.Key)
			}
		}
	}
}

// Every tweak must apply, verify, and revert to the exact previous machine state.
func TestApplyRevertRoundTrip(t *testing.T) {
	for _, tw := range Catalog {
		t.Run(tw.ID, func(t *testing.T) {
			t.Parallel() // every tweak has its own model; most of the time is the model's waiting
			e, f := newTest(t, true)
			before := snapshot(f)
			st0 := status(e, tw.ID)
			res := e.Apply([]string{tw.ID}, false)
			if res[0].Error != "" {
				t.Fatalf("apply: %s", res[0].Error)
			}
			if st := status(e, tw.ID); st0 != "na" && st != "on" {
				t.Errorf("status after apply = %s", st)
			}
			if st0 == "on" || st0 == "na" {
				if snapshot(f) != before {
					t.Errorf("changed state although status was %s", st0)
				}
				return
			}
			j := e.Journal()
			if len(j) != 1 {
				t.Fatalf("journal entries = %d", len(j))
			}
			if err := e.Revert(j[0].ID); err != nil {
				t.Errorf("revert: %v", err)
			}
			if after := snapshot(f); after != before {
				t.Errorf("state not restored (%d vs %d bytes)", len(before), len(after))
			}
		})
	}
}

func TestWhatIfChangesNothing(t *testing.T) {
	e, f := newTest(t, true)
	before := snapshot(f)
	var ids []string
	for _, tw := range Catalog {
		ids = append(ids, tw.ID)
	}
	n := 0
	for _, r := range e.Apply(ids, true) {
		n += len(r.Changes)
	}
	if n == 0 {
		t.Fatal("what-if reported no changes")
	}
	if snapshot(f) != before || len(e.Journal()) != 0 {
		t.Fatal("what-if modified the system")
	}
}

func TestNonAdminIsAtomic(t *testing.T) {
	e, f := newTest(t, false)
	before := snapshot(f)
	if r := e.Apply([]string{"vbs_off"}, false); r[0].Error == "" {
		t.Fatal("HKLM tweak applied without admin")
	}
	if r := e.Apply([]string{"gamedvr_off"}, false); r[0].Error != "" {
		t.Fatalf("HKCU tweak failed without admin: %s", r[0].Error)
	}
	_, _ = e.RevertAll()
	if snapshot(f) != before {
		t.Fatal("state differs after revert")
	}
}

func TestPlansAndRevertAll(t *testing.T) {
	e, f := newTest(t, true)
	before := snapshot(f)
	v := e.Views()
	p1, p2, p3 := e.Plan(1, v), e.Plan(2, v), e.Plan(3, v)
	if !(len(p1) < len(p2) && len(p2) < len(p3)) {
		t.Fatalf("plans not nested: %d %d %d", len(p1), len(p2), len(p3))
	}
	has := func(p []string, id string) bool { return strings.Contains(" "+strings.Join(p, " ")+" ", " "+id+" ") }
	if has(p2, "vbs_off") || !has(p3, "vbs_off") || has(p3, "svc_xbox") {
		t.Fatal("risk tiers wrong")
	}
	if !has(p1, "myth_power_throttling") {
		t.Fatal("legacy cleanup missing from plan")
	}
	for _, r := range e.Apply(p3, false) {
		if r.Error != "" {
			t.Errorf("%s: %s", r.ID, r.Error)
		}
	}
	if left := e.Plan(3, e.Views()); len(left) != 0 {
		t.Fatalf("plan not empty after apply: %v", left)
	}
	if _, err := e.RevertAll(); err != nil {
		t.Fatal(err)
	}
	if snapshot(f) != before {
		t.Fatalf("revert all did not restore the machine:\n%s\n---\n%s", before, snapshot(f))
	}
	// the journal survives a restart
	if len(NewEngine(f).Journal()) != len(e.Journal()) {
		t.Fatal("journal not persisted")
	}
}

func TestDelayedAutoRestored(t *testing.T) {
	e, f := newTest(t, true)
	e.Apply([]string{"svc_unused"}, false)
	if v, _, _ := f.RegGet(svcRoot+"MapsBroker", "Start"); v.N != 4 {
		t.Fatal("not disabled")
	}
	_, _ = e.RevertAll()
	if v, _, _ := f.RegGet(svcRoot+"MapsBroker", "Start"); v.N != 2 {
		t.Fatal("not restored")
	}
}

func TestStartup(t *testing.T) {
	e, _ := newTest(t, true)
	items := e.Startup()
	if len(items) != 6 {
		t.Fatalf("items = %d", len(items))
	}
	var steam, discord StartupItem
	for _, it := range items {
		if it.Name == "Steam" {
			steam = it
		}
		if it.Name == "Discord" {
			discord = it
		}
	}
	if !steam.Enabled || discord.Enabled || discord.Advice != "disable" {
		t.Fatal("startup state wrong")
	}
	if err := e.StartupToggle(steam.ID, false); err != nil {
		t.Fatal(err)
	}
	for _, it := range e.Startup() {
		if it.Name == "Steam" && it.Enabled {
			t.Fatal("toggle did not disable")
		}
	}
	_, _ = e.RevertAll()
	for _, it := range e.Startup() {
		if it.Name == "Steam" && !it.Enabled {
			t.Fatal("revert did not re-enable")
		}
	}
}

func TestCleanup(t *testing.T) {
	e, f := newTest(t, true)
	get := func(items []CleanItem, id string) CleanItem {
		for _, it := range items {
			if it.ID == id {
				return it
			}
		}
		return CleanItem{}
	}
	scan := e.CleanScan(CleanOpts{})
	if b := get(scan, "temp_user").Bytes; b != 3<<20 {
		t.Fatalf("temp_user bytes = %d (fresh file must be skipped)", b)
	}
	if get(scan, "thumbs").Files != 1 {
		t.Fatal("thumbs pattern wrong")
	}
	fresh := filepath.Join(f.Env("TEMP"), "fresh.tmp")
	e.CleanDelete([]string{"temp_user", "thumbs"}, CleanOpts{})
	if _, err := os.Stat(fresh); err != nil {
		t.Fatal("fresh temp file was deleted")
	}
	if _, err := os.Stat(filepath.Join(f.Env("TEMP"), "old")); err == nil {
		t.Fatal("old dir not removed")
	}
	if _, err := os.Stat(f.Env("TEMP")); err != nil {
		t.Fatal("root removed")
	}
	if _, err := os.Stat(filepath.Join(f.Env("LOCALAPPDATA"), "Microsoft/Windows/Explorer/keep.txt")); err != nil {
		t.Fatal("non-matching file deleted")
	}
	if _, err := os.Stat(filepath.Join(f.Env("SystemRoot"), "Temp/cab_1234.tmp")); err != nil {
		t.Fatal("unselected category was cleaned")
	}
	// path guard
	if guardRoot("/") == nil || guardRoot("/tmp") == nil || guardRoot("relative/a/b/c") == nil {
		t.Fatal("guard accepted a shallow or relative root")
	}
	link := filepath.Join(t.TempDir(), "a", "b", "link")
	_ = os.MkdirAll(filepath.Dir(link), 0o755)
	_ = os.Symlink(f.Env("TEMP"), link)
	if guardRoot(link) == nil {
		t.Fatal("guard accepted a symlink root")
	}
	// links inside a root are never followed or deleted through
	victim := filepath.Join(t.TempDir(), "victim.txt")
	_ = os.WriteFile(victim, []byte("x"), 0o644)
	_ = os.Symlink(filepath.Dir(victim), filepath.Join(f.Env("SystemRoot"), "Temp", "ln"))
	e.CleanDelete([]string{"temp_win"}, CleanOpts{})
	if _, err := os.Stat(victim); err != nil {
		t.Fatal("deleted through a symlink")
	}
}

func TestCS2(t *testing.T) {
	e, f := newTest(t, true)
	st := e.CS2()
	if !st.Found || st.Account != "111" || len(st.Video) != 4 {
		t.Fatalf("cs2 state: %+v", st)
	}
	for _, r := range st.Video {
		if r.OK {
			t.Errorf("%s should need fixing", r.Key)
		}
	}
	if st.LaunchWant != "-high +fps_max 0 -console" {
		t.Fatalf("launch want = %q", st.LaunchWant)
	}
	orig, _ := os.ReadFile(st.LaunchFile)
	origVideo, _ := os.ReadFile(st.VideoFile)
	f.procs["steam.exe"] = true
	if e.CS2Apply(CS2Request{Launch: true}) == nil {
		t.Fatal("launch options edited while Steam is running")
	}
	f.procs["steam.exe"] = false
	if err := e.CS2Apply(CS2Request{Video: true, Launch: true, Autoexec: true}); err != nil {
		t.Fatal(err)
	}
	st = e.CS2()
	for _, r := range st.Video {
		if !r.OK {
			t.Errorf("%s not fixed: %s", r.Key, r.Current)
		}
	}
	if st.Launch != "-high +fps_max 0 -console" || !st.CfgInstalled || !st.CfgCurrent {
		t.Fatalf("after apply: %+v", st)
	}
	now, _ := os.ReadFile(st.LaunchFile)
	if !strings.Contains(string(now), `"LaunchOptions"		"-dota"`) || len(now) >= len(orig) {
		t.Fatal("other apps' launch options damaged")
	}
	v, _ := os.ReadFile(st.VideoFile)
	if !strings.Contains(string(v), `"setting.msaa_samples"		"4"`) {
		t.Fatal("unrelated video setting changed")
	}
	ae, _ := os.ReadFile(filepath.Join(st.CfgDir, "autoexec.cfg"))
	if !strings.HasPrefix(string(ae), "exec wintuner\r\n") || !strings.Contains(string(ae), "bind mwheeldown +jump") {
		t.Fatalf("autoexec = %q", ae)
	}
	if err := e.CS2Restore(); err != nil {
		t.Fatal(err)
	}
	a, _ := os.ReadFile(st.LaunchFile)
	b, _ := os.ReadFile(st.VideoFile)
	if string(a) != string(orig) || string(b) != string(origVideo) {
		t.Fatal("restore did not bring files back")
	}
	if _, err := os.Stat(filepath.Join(st.CfgDir, "wintuner.cfg")); err == nil {
		t.Fatal("managed cfg left behind")
	}
}

func TestVDF(t *testing.T) {
	src := "\"UserLocalConfigStore\"\n{\n\t\"Software\"\n\t{\n\t\t\"Valve\"\n\t\t{\n\t\t\t\"Steam\"\n\t\t\t{\n\t\t\t\t\"apps\"\n\t\t\t\t{\n\t\t\t\t\t\"730\"\n\t\t\t\t\t{\n\t\t\t\t\t\t\"x\"\t\t\"a \\\"q\\\" {b}\"\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n\t\"730\"\n\t{\n\t\t\"LaunchOptions\"\t\t\"decoy\"\n\t}\n}\n"
	out, err := vdfSetLaunch(src, `-w 1280 +exec "my cfg"`)
	if err != nil {
		t.Fatal(err)
	}
	val, _, _, _, found := vdfLaunch(out)
	if !found || val != `-w 1280 +exec "my cfg"` {
		t.Fatalf("got %q", val)
	}
	if !strings.Contains(out, `"LaunchOptions"		"decoy"`) {
		t.Fatal("decoy block modified")
	}
	if _, err := vdfSetLaunch(`"UserLocalConfigStore" { }`, "x"); err == nil {
		t.Fatal("expected error for missing app block")
	}
}

func TestFrames(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("Application,MsBetweenPresents,Other\n")
	for i := 0; i < 990; i++ {
		sb.WriteString("cs2.exe,4.0,1\n")
	}
	for i := 0; i < 10; i++ {
		sb.WriteString("cs2.exe,20.0,1\n")
	}
	fr, err := ParseFrames("x", sb.String())
	if err != nil {
		t.Fatal(err)
	}
	if fr.Frames != 1000 || fr.Low1 != 50 || fr.AvgFPS < 240 || fr.AvgFPS > 241 || fr.MaxMs != 20 {
		t.Fatalf("%+v", fr)
	}
	if _, err := ParseFrames("x", "a,b\n1,2\n3,4\n"); err == nil {
		t.Fatal("accepted a CSV without a frame-time column")
	}
}

func TestFindings(t *testing.T) {
	e, f := newTest(t, true)
	fs := Findings(f.Discover(), e.Views())
	joined := ""
	for _, x := range fs {
		joined += x.Title.EN + "|"
	}
	for _, want := range []string{"60 Hz out of 144", "2133 MHz", "System drive", "WDC WD5000AAKX", "VBS", "Legacy tweaks"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing finding %q in %s", want, joined)
		}
	}
}

func TestLab(t *testing.T) {
	e, f := newTest(t, true)
	si := f.Discover()
	lab := Lab(si, true, e.Views())
	seen := map[string]bool{}
	by := map[string]LabItem{}
	for _, it := range lab.Items {
		if seen[it.ID] {
			t.Errorf("duplicate lab id %s", it.ID)
		}
		seen[it.ID] = true
		by[it.ID] = it
		if it.Title.RU == "" || it.Title.EN == "" || it.Note.RU == "" || it.Note.EN == "" {
			t.Errorf("%s: missing text", it.ID)
		}
		if !strings.Contains("gain none harm mixed", it.Verdict) || !strings.Contains("app bios manual none", it.How) {
			t.Errorf("%s: bad verdict/how", it.ID)
		}
		if it.Go != "" && findTweak(it.Go) == nil && it.Go != "cs2" && it.Go != "bench" {
			t.Errorf("%s: dangling link %s", it.ID, it.Go)
		}
		if it.Verdict == "gain" && it.Measured && it.P1 < LabNoise && it.P01 < LabNoise {
			t.Errorf("%s: called a gain below the noise floor", it.ID)
		}
	}
	// Intel desktop: AM5 BIOS items are shown as not applicable, generic ones resolve their state
	if by["pbo_200"].Applies || by["x3d_mode"].Applies || !by["core0"].Applies {
		t.Error("platform filter wrong for Intel")
	}
	if by["mem_profile"].Status != "todo" || by["virt_off"].Status != "todo" || by["pcie"].Status != "ok" {
		t.Errorf("state: mem=%q virt=%q pcie=%q", by["mem_profile"].Status, by["virt_off"].Status, by["pcie"].Status)
	}
	amd := si
	amd.CPU, amd.Sticks = "AMD Ryzen 7 9800X3D 8-Core Processor", []Stick{{16, 6000, 6000, "x", 34}, {16, 6000, 6000, "x", 34}}
	p := platformOf(amd)
	if !p.AM5 || !p.X3D || p.DualX3D {
		t.Errorf("9800X3D platform: %+v", p)
	}
	amd.CPU = "AMD Ryzen 9 7950X3D 16-Core Processor"
	if !platformOf(amd).DualX3D {
		t.Error("7950X3D not detected as dual-CCD")
	}
	e.SetInfo(amd)
	if status(e, "plan_high") != "na" || status(e, "core_parking_off") != "na" {
		t.Error("performance plan offered on a dual-CCD X3D")
	}
	for _, it := range Lab(amd, true, e.Views()).Items {
		if !it.Applies {
			t.Errorf("%s not applicable on AM5 X3D", it.ID)
		}
	}
}

func TestCore0(t *testing.T) {
	e, f := newTest(t, false)
	st := e.Core0()
	if !st.Supported || st.Skips != "0, 1" || st.Left != 18 || st.Running {
		t.Fatalf("idle state: %+v", st)
	}
	if err := e.Core0Set(true); err != nil {
		t.Fatal(err)
	}
	f.procs["cs2.exe"] = true // the game starts later; the ticker applies the mask
	e.Core0Tick()
	if m, _, _ := f.ProcAffinity("cs2.exe"); m != fakeSysMask&^3 {
		t.Fatalf("mask %#x", m)
	}
	if st = e.Core0(); !st.Active || !st.Enabled || st.Foreign {
		t.Fatalf("active state: %+v", st)
	}
	if err := e.Core0Set(false); err != nil {
		t.Fatal(err)
	}
	if m, _, _ := f.ProcAffinity("cs2.exe"); m != fakeSysMask {
		t.Fatalf("mask not restored: %#x", m)
	}
	// a mask set by another tool is never touched, in either direction
	_ = f.SetProcAffinity("cs2.exe", 0xff0)
	_ = e.Core0Set(true)
	if m, _, _ := f.ProcAffinity("cs2.exe"); m != 0xff0 {
		t.Fatal("foreign mask overwritten on enable")
	}
	if st = e.Core0(); !st.Foreign || st.Active {
		t.Fatalf("foreign state: %+v", st)
	}
	_ = e.Core0Set(false)
	if m, _, _ := f.ProcAffinity("cs2.exe"); m != 0xff0 {
		t.Fatal("foreign mask overwritten on disable")
	}
	small := f.Discover()
	small.Cores, small.Threads = 4, 8
	e.SetInfo(small)
	if e.Core0().Supported || e.Core0Set(true) == nil {
		t.Fatal("offered on a 4-core CPU")
	}
}

func TestSeries(t *testing.T) {
	if seriesName("core0 on 3") != "core0 on" || seriesName("38. Faceit Ready 5") != "38. Faceit Ready" || seriesName("run_02") != "run" || seriesName("7") != "7" {
		t.Fatal("series naming")
	}
	mk := func(label string, avg, p1 float64) FrameRun {
		return FrameRun{Label: label, AvgFPS: avg, P1: p1, P01: p1 * 0.9, Low1: p1 * 0.95}
	}
	var runs []FrameRun
	for i, d := range []float64{-1, 0, 1, 0.5, -0.5} {
		runs = append(runs, mk(fmt.Sprintf("base %d", i+1), 820+d, 315+d*2))
		runs = append(runs, mk(fmt.Sprintf("core0 %d", i+1), 838+d, 338+d))
		runs = append(runs, mk(fmt.Sprintf("plan %d", i+1), 832+d, 317+d*2))
	}
	runs = append(runs, mk("single", 900, 400))
	ss := buildSeries(runs)
	if len(ss) != 4 || ss[0].Name != "base" || ss[0].N != 5 || ss[3].N != 1 {
		t.Fatalf("series: %+v", ss)
	}
	if c := CompareSeries(ss[0], ss[1]); c.P1.Verdict != "better" || c.P1.Pct != 7.3 {
		t.Errorf("core0 vs base: %+v", c.P1)
	}
	if c := CompareSeries(ss[1], ss[0]); c.P1.Verdict != "worse" {
		t.Errorf("reverse: %+v", c.P1)
	}
	if c := CompareSeries(ss[0], ss[2]); c.P1.Verdict != "noise" {
		t.Errorf("0.6%% difference not called noise: %+v", c.P1)
	}
	if c := CompareSeries(ss[0], ss[3]); c.P1.Verdict != "few" {
		t.Errorf("single run compared: %+v", c.P1)
	}
	// CapFrameX capture file
	var sb strings.Builder
	sb.WriteString("\ufeff" + `{"Info":{"Comment":"x"},"Runs":[{"CaptureData":{"MsBetweenPresents":[`)
	for i := 0; i < 1000; i++ {
		if i > 0 {
			sb.WriteString(",")
		}
		if i%50 == 49 {
			sb.WriteString("4.0")
		} else {
			sb.WriteString("1.0")
		}
	}
	sb.WriteString(`]}}]}`)
	fr, err := ParseFrames("cx", sb.String())
	if err != nil || fr.Frames != 1000 || fr.P1 != 250 || fr.AvgFPS < 943 || fr.AvgFPS > 944 {
		t.Fatalf("capframex: %+v %v", fr, err)
	}
}

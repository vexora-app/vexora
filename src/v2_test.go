//go:build !windows || fake

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNetworkDiscoveryAndFindings(t *testing.T) {
	e, _ := newTest(t, true)
	ni := e.NetDiscover()
	if ni.Err != "" || len(ni.Adapters) != 2 {
		t.Fatalf("discovery: %+v", ni)
	}
	a := ni.Active()
	if a == nil || a.Wifi || a.Name != "Ethernet" || a.Mbps != 1000 || a.Static {
		t.Fatalf("active adapter wrong: %+v", a)
	}
	if !strings.EqualFold(ni.AutoTuning, "disabled") {
		t.Fatalf("autotuning not read: %q", ni.AutoTuning)
	}
	slow := ni
	slow.Adapters = append([]Adapter{}, ni.Adapters...)
	slow.Adapters[0].Mbps = 100
	if f := NetFindings(slow); len(f) != 1 || f[0].Go != "network" {
		t.Fatalf("100 Mbit link not reported: %+v", f)
	}
}

func TestPingAndDNSBench(t *testing.T) {
	e, _ := newTest(t, true)
	ni := e.NetDiscover()
	ps := e.NetPing(ni, 10)
	if len(ps) != 3 || ps[0].Target != "192.168.1.254" {
		t.Fatalf("ping targets: %+v", ps)
	}
	for _, p := range ps {
		if p.Sent != 10 || p.Avg <= 0 || p.Min > p.Avg || p.Max < p.Avg {
			t.Fatalf("ping stats: %+v", p)
		}
	}
	if ps[2].Lost != 1 {
		t.Fatalf("loss not counted: %+v", ps[2])
	}
	rs := e.NetDNSBench(ni)
	if len(rs) != 5 || rs[0].ID != "cloudflare" || !rs[len(rs)-1].Current {
		t.Fatalf("dns bench order: %+v", rs)
	}
}

func TestDNSSwitchAndRevert(t *testing.T) {
	e, f := newTest(t, true)
	ni := e.NetDiscover()
	guid := ni.Active().GUID
	if err := e.NetSetDNS(ni, guid, "cloudflare"); err != nil {
		t.Fatal(err)
	}
	if v, _, _ := f.RegGet(tcpipIf+fakeEth, "NameServer"); v.S != "1.1.1.1,1.0.0.1" {
		t.Fatalf("dns not set: %q", v.S)
	}
	if !e.NetDiscover().Active().Static {
		t.Fatal("static DNS not detected")
	}
	j := e.Journal()
	if len(j) != 1 {
		t.Fatalf("not journaled: %+v", j)
	}
	if err := e.Revert(j[0].ID); err != nil {
		t.Fatal(err)
	}
	if v, _, _ := f.RegGet(tcpipIf+fakeEth, "NameServer"); v.S != "" {
		t.Fatalf("revert did not return to DHCP: %q", v.S)
	}
	if err := e.NetSetDNS(ni, guid, "nope"); err == nil {
		t.Fatal("unknown provider accepted")
	}
	e2, _ := newTest(t, false)
	if err := e2.NetSetDNS(e2.NetDiscover(), guid, "google"); err == nil {
		t.Fatal("DNS change without admin must fail")
	}
}

func TestNetworkMyths(t *testing.T) {
	e, f := newTest(t, true)
	for _, id := range []string{"myth_nagle", "myth_qos_reserve", "myth_autotuning"} {
		v := e.view(findTweak(id))
		if v.Status != "off" {
			t.Fatalf("%s should be found: %s", id, v.Status)
		}
	}
	res := e.Apply([]string{"myth_nagle", "myth_qos_reserve", "myth_autotuning"}, false)
	for _, r := range res {
		if !r.OK {
			t.Fatalf("%s: %s", r.ID, r.Error)
		}
	}
	if _, ok, _ := f.RegGet(tcpipIf+fakeEth, "TcpAckFrequency"); ok {
		t.Fatal("Nagle value left behind")
	}
	if f.tcp != "normal" {
		t.Fatalf("autotuning not restored: %s", f.tcp)
	}
	if v := e.view(findTweak("myth_nagle")); v.Status != "on" {
		t.Fatalf("clean Nagle state not recognised: %s", v.Status)
	}
	if _, err := e.RevertAll(); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := f.RegGet(tcpipIf+fakeEth, "TcpAckFrequency"); !ok || f.tcp != "disabled" {
		t.Fatal("revert did not bring the old values back")
	}
}

func TestStoreApps(t *testing.T) {
	e, f := newTest(t, false)
	apps, err := e.Apps()
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, a := range apps {
		names[a.Name] = true
	}
	if names["Microsoft.WindowsCalculator"] || names["Microsoft.XboxGamingOverlay"] {
		t.Fatal("system apps must not be listed")
	}
	if !names["king.com.CandyCrushSaga"] || !names["Microsoft.BingNews"] || apps[0].Advice != "remove" {
		t.Fatalf("allowlist not applied: %+v", apps)
	}
	news := ""
	for _, a := range apps {
		if a.Name == "Microsoft.BingNews" {
			news = a.Full
		}
	}
	removed, err := e.AppsRemove([]string{news, "Microsoft.WindowsCalculator_1.0.0.0_x64__8wekyb3d8bbwe", "x'; Remove-Item C:\\ -Recurse; '"})
	if len(removed) != 1 || err == nil {
		t.Fatalf("remove: %v %v", removed, err)
	}
	for _, n := range f.apps {
		if n == "Microsoft.BingNews" {
			t.Fatal("app still installed")
		}
		if n == "Microsoft.WindowsCalculator" {
			continue
		}
	}
	j := e.Journal()
	if len(j) != 1 || j[0].Manual == "" {
		t.Fatalf("removal not journaled as manual: %+v", j)
	}
	if err := e.Revert(j[0].ID); err == nil {
		t.Fatal("app removal cannot be auto-reverted")
	}
	if n, err := e.RevertAll(); err != nil || n != 0 {
		t.Fatalf("revert all must skip manual entries: %d %v", n, err)
	}
}

func TestCleanupGlobsPartsAndSkip(t *testing.T) {
	e, f := newTest(t, true)
	mk := func(rel string, size int, age time.Duration) string {
		p := filepath.Join(f.root, filepath.FromSlash(rel))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, make([]byte, size), 0o644)
		tm := time.Now().Add(-age)
		_ = os.Chtimes(p, tm, tm)
		return p
	}
	mk("Users/me/AppData/Local/Google/Chrome/User Data/Default/Cache/a", 1000, 48*time.Hour)
	mk("Users/me/AppData/Local/Google/Chrome/User Data/Profile 1/Cache/b", 3000, 48*time.Hour)
	mk("Users/me/AppData/Local/Mozilla/Firefox/Profiles/x.default/cache2/c", 500, 48*time.Hour)
	steamLog := mk("Program Files (x86)/Steam/logs/old.log", 700, 72*time.Hour)

	var br, st CleanItem
	for _, it := range e.CleanScan(CleanOpts{}) {
		switch it.ID {
		case "browser":
			br = it
		case "steam":
			st = it
		}
	}
	if br.Bytes != 4500 || len(br.Parts) != 3 || !strings.Contains(br.Parts[0].Path, "Profile 1") {
		t.Fatalf("browser profiles not all found: %+v", br)
	}
	if st.Bytes != 700 {
		t.Fatalf("Steam root from registry not used: %+v", st)
	}
	// a stricter age filter hides two-day-old files
	for _, it := range e.CleanScan(CleanOpts{MinAgeDays: 7}) {
		if it.ID == "browser" && it.Bytes != 0 {
			t.Fatalf("age filter ignored: %d", it.Bytes)
		}
	}
	// skipping a folder keeps it
	e.CleanDelete([]string{"browser"}, CleanOpts{Skip: []string{br.Parts[0].Path}})
	if _, err := os.Stat(filepath.Join(br.Parts[0].Path, "b")); err != nil {
		t.Fatal("skipped folder was cleaned")
	}
	for _, it := range e.CleanScan(CleanOpts{}) {
		if it.ID == "browser" && it.Bytes != 3000 {
			t.Fatalf("other profiles not cleaned: %d", it.Bytes)
		}
	}
	if _, err := os.Stat(steamLog); err != nil {
		t.Fatal("unselected item touched")
	}
}

func TestChecks(t *testing.T) {
	e, f := newTest(t, true)
	si := f.Discover()
	has := func(fs []Finding, sub string) bool {
		for _, x := range fs {
			if strings.Contains(x.Title.EN, sub) {
				return true
			}
		}
		return false
	}
	c := e.Checks(si)
	if !has(c, "No restart for 8 days") || has(c, "page file") || has(c, "Secure Boot") {
		t.Fatalf("baseline checks: %+v", c)
	}
	_ = f.RegSet(kMM, "PagingFiles", RV{T: "multi", S: ""})
	_ = f.RegSet(`HKLM\SYSTEM\CurrentControlSet\Control\SecureBoot\State`, "UEFISecureBootEnabled", *DW(0))
	si.GPUs[0].DriverDate = time.Now().AddDate(-1, 0, 0).Format("2006-01-02")
	c = e.Checks(si)
	if !has(c, "page file is turned off") || !has(c, "Secure Boot is off") || !has(c, "GPU driver") {
		t.Fatalf("problems not reported: %+v", c)
	}
}

func TestLockedKeyGivesHintAndNA(t *testing.T) {
	e, f := newTest(t, true)
	f.locked = map[string]bool{lk(`HKLM\SOFTWARE\Policies\Microsoft\Dsh`): true}
	r := e.Apply([]string{"widgets_off"}, false)
	if len(r) != 1 || r[0].OK || r[0].Hint == nil || !strings.Contains(r[0].Hint.EN, "Cleanup → Apps") {
		t.Fatalf("locked write must fail with a hint: %+v", r)
	}
	if v := e.view(findTweak("widgets_off")); v.Status != "na" || v.NA.EN == "" {
		t.Fatalf("locked tweak must turn n/a: %+v", v.Status)
	}
	if r := e.Apply([]string{"widgets_off"}, false); !r[0].Skipped {
		t.Fatalf("second apply must be skipped: %+v", r)
	}
	if e2 := NewEngine(f); !e2.locked["widgets_off"] {
		t.Fatal("lock must survive a restart")
	}
	if ruleFor("MicrosoftWindows.Client.WebExperience") == nil {
		t.Fatal("widgets package must be removable")
	}
}

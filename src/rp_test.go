//go:build !windows || fake

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Audit 19.11.2026: the restore point was reported as "created" even when Windows
// skipped it (one already within 24 h) or failed. Apply still goes on (by design),
// only the message must be honest: created / recent (with its time) / failed (with a reason).

const rpThrottled = "A new system restore point cannot be created because one has already been created within the past 1440 minutes."

func rpApp(t *testing.T, out string, code int) (*App, *fakeSys, *int) {
	f := newFakeSys(t.TempDir(), true)
	a := NewApp(f)
	a.eng.SetInfo(f.Discover())
	calls := new(int)
	f.runHook = func(name string, args []string) (string, int, bool) {
		if name == "powershell" && strings.Contains(strings.Join(args, " "), "Checkpoint-Computer") {
			*calls++
			return out, code, true
		}
		return "", 0, false
	}
	return a, f, calls
}

func rpTS(d time.Duration) string { return time.Now().Add(-d).Format("2006-01-02T15:04:05") }

func TestRestorePointCreated(t *testing.T) {
	a, _, _ := rpApp(t, "VXRP before=41|"+rpTS(72*time.Hour)+"\nVXRP after=42|"+rpTS(0)+"\n", 0)
	r := a.restorePoint()
	if r.Status != "created" || r.Time == "" {
		t.Fatalf("new restore point not reported as created: %+v", r)
	}
}

func TestRestorePointRecentExists(t *testing.T) {
	ts := rpTS(3 * time.Hour)
	a, _, _ := rpApp(t, "VXRP before=42|"+ts+"\nVXRP warn="+rpThrottled+"\nVXRP after=42|"+ts+"\n", 0)
	r := a.restorePoint()
	if r.Status != "recent" {
		t.Fatalf("throttled restore point reported as %+v, want recent", r)
	}
	if !strings.HasPrefix(r.Time, ts[:16]) {
		t.Fatalf("recent restore point time %q, want %s", r.Time, ts)
	}
}

func TestRestorePointFailed(t *testing.T) {
	a, _, calls := rpApp(t, "VXRP before=\nVXRP err=The service cannot be started, either because it is disabled.\n", 1)
	r := a.restorePoint()
	if r.Status != "failed" || !strings.Contains(r.Reason, "service cannot be started") {
		t.Fatalf("failed restore point reported as %+v", r)
	}
	// a failure is not cached: the next Apply tries again
	a.restorePoint()
	if *calls != 2 {
		t.Fatalf("restore point not retried after a failure: %d calls", *calls)
	}
}

// Windows only warned and the newest point is old: nothing was created, and nothing recent exists.
func TestRestorePointOldWarningIsFailed(t *testing.T) {
	ts := rpTS(5 * 24 * time.Hour)
	a, _, _ := rpApp(t, "VXRP before=42|"+ts+"\nVXRP warn=Something odd.\nVXRP after=42|"+ts+"\n", 0)
	if r := a.restorePoint(); r.Status != "failed" || r.Reason != "Something odd." {
		t.Fatalf("old point with a warning reported as %+v", r)
	}
	a2, _, _ := rpApp(t, "", 0) // no output at all
	if r := a2.restorePoint(); r.Status != "failed" || r.Why != "noresult" {
		t.Fatalf("no output reported as %+v", r)
	}
}

// Second Apply in a session does not create another point but says the one from this session exists.
func TestRestorePointSecondApplyIsRecent(t *testing.T) {
	a, _, calls := rpApp(t, "VXRP before=41|"+rpTS(72*time.Hour)+"\nVXRP after=42|"+rpTS(0)+"\n", 0)
	first := a.restorePoint()
	second := a.restorePoint()
	if second.Status != "recent" || second.Time != first.Time || *calls != 1 {
		t.Fatalf("second apply: %+v (first %+v, calls %d)", second, first, *calls)
	}
}

func TestRestorePointNoAdmin(t *testing.T) {
	f := newFakeSys(t.TempDir(), false)
	a := NewApp(f)
	if r := a.restorePoint(); r.Status != "failed" || r.Why != "noadmin" {
		t.Fatalf("no admin reported as %+v", r)
	}
}

// Apply goes on without a restore point, and the API reports the failure honestly.
func TestApplyContinuesWithoutRestorePoint(t *testing.T) {
	a, _, _ := rpApp(t, "VXRP err=System Restore is turned off.\n", 1)
	body, _ := json.Marshal(map[string]any{"ids": []string{"core_parking_off"}, "restorePoint": true})
	rq := httptest.NewRequest("POST", "/api/apply", bytes.NewReader(body))
	rq.Host = "127.0.0.1:1"
	rq.Header.Set("X-WT", a.token)
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, rq)
	if w.Code != http.StatusOK {
		t.Fatalf("apply: %d %s", w.Code, w.Body)
	}
	var res struct {
		Results      []Result `json:"results"`
		RestorePoint RPResult `json:"restorePoint"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Results) != 1 || res.Results[0].Error != "" {
		t.Fatalf("apply did not go on: %+v", res.Results)
	}
	if res.RestorePoint.Status != "failed" || res.RestorePoint.Reason != "System Restore is turned off." {
		t.Fatalf("restore point in API: %+v", res.RestorePoint)
	}
}

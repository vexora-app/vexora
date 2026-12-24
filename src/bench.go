package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Snapshot is a set of numbers the tweaks in this app can actually move.
type Snapshot struct {
	ID        int64   `json:"id"`
	Label     string  `json:"label"`
	Time      string  `json:"time"`
	TimerMs   float64 `json:"timerMs"`  // current system timer resolution
	SleepP50  float64 `json:"sleepP50"` // real duration of Sleep(1), ms
	SleepP99  float64 `json:"sleepP99"`
	SleepMax  float64 `json:"sleepMax"`
	CPUms     float64 `json:"cpuMs"`   // fixed single-thread workload, lower is better
	MemGBs    float64 `json:"memGBs"`  // memory copy speed, higher is better
	BusyPct   float64 `json:"busyPct"` // CPU busy while the PC is left alone
	DpcPct    float64 `json:"dpcPct"`  // time in DPCs
	IntrPct   float64 `json:"intrPct"` // time in interrupts
	Procs     int     `json:"procs"`
	MemUsedMB uint64  `json:"memUsedMB"`
	BootMs    int     `json:"bootMs"` // last recorded boot duration, 0 if unknown
	Applied   int     `json:"applied"`
}

type FrameRun struct {
	ID     int64   `json:"id"`
	Label  string  `json:"label"`
	Time   string  `json:"time"`
	Frames int     `json:"frames"`
	AvgFPS float64 `json:"avgFps"`
	Low1   float64 `json:"low1"`
	Low01  float64 `json:"low01"`
	P1     float64 `json:"p1"`  // FPS at the 99th percentile frame time (CapFrameX "P1")
	P01    float64 `json:"p01"` // FPS at the 99.9th percentile frame time
	P99ms  float64 `json:"p99ms"`
	MaxMs  float64 `json:"maxMs"`
}

type BenchStore struct {
	Snapshots []Snapshot `json:"snapshots"`
	Runs      []FrameRun `json:"runs"`
	Series    []Series   `json:"series,omitempty"` // computed from Runs, never stored
}

// Series is a group of runs of the same configuration: "core0 on 1", "core0 on 2" ... -> "core0 on".
type Series struct {
	Name  string  `json:"name"`
	N     int     `json:"n"`
	Avg   float64 `json:"avg"`
	P1    float64 `json:"p1"`
	P01   float64 `json:"p01"`
	Low1  float64 `json:"low1"`
	AvgSD float64 `json:"avgSd"`
	P1SD  float64 `json:"p1Sd"`
	P01SD float64 `json:"p01Sd"`
}

var reRunNo = regexp.MustCompile(`[\s_\-.#(]*\d{1,3}\)?$`)

// seriesName strips a trailing run number from a label.
func seriesName(label string) string {
	l := strings.TrimSpace(label)
	if n := strings.TrimSpace(reRunNo.ReplaceAllString(l, "")); n != "" {
		return n
	}
	return l
}

func meanSD(v []float64) (m, sd float64) {
	if len(v) == 0 {
		return 0, 0
	}
	for _, x := range v {
		m += x
	}
	m /= float64(len(v))
	if len(v) < 2 {
		return m, 0
	}
	for _, x := range v {
		sd += (x - m) * (x - m)
	}
	return m, math.Sqrt(sd / float64(len(v)-1))
}

func p1of(r FrameRun) float64 {
	if r.P1 > 0 {
		return r.P1
	}
	if r.P99ms > 0 { // runs imported before P1 was stored
		return 1000 / r.P99ms
	}
	return 0
}

func buildSeries(runs []FrameRun) []Series {
	idx := map[string]int{}
	var names []string
	groups := map[string][]FrameRun{}
	for _, r := range runs {
		n := seriesName(r.Label)
		if _, ok := idx[n]; !ok {
			idx[n] = len(names)
			names = append(names, n)
		}
		groups[n] = append(groups[n], r)
	}
	out := []Series{}
	for _, n := range names {
		var avg, p1, p01, low1 []float64
		for _, r := range groups[n] {
			avg, p1, low1 = append(avg, r.AvgFPS), append(p1, p1of(r)), append(low1, r.Low1)
			if r.P01 > 0 {
				p01 = append(p01, r.P01)
			}
		}
		s := Series{Name: n, N: len(groups[n])}
		s.Avg, s.AvgSD = meanSD(avg)
		s.P1, s.P1SD = meanSD(p1)
		s.P01, s.P01SD = meanSD(p01)
		s.Low1, _ = meanSD(low1)
		s.Avg, s.P1, s.P01, s.Low1 = round(s.Avg, 1), round(s.P1, 1), round(s.P01, 1), round(s.Low1, 1)
		s.AvgSD, s.P1SD, s.P01SD = round(s.AvgSD, 2), round(s.P1SD, 2), round(s.P01SD, 2)
		out = append(out, s)
	}
	return out
}

// Verdict of an A/B comparison for one metric.
type MetricCmp struct {
	A       float64 `json:"a"`
	B       float64 `json:"b"`
	Pct     float64 `json:"pct"`
	Verdict string  `json:"verdict"` // better | worse | noise | few
}

const minRuns = 3

// cmpMetric calls a difference real only when it clears both the fixed noise floor and two standard errors.
func cmpMetric(a, sdA float64, nA int, b, sdB float64, nB int) MetricCmp {
	c := MetricCmp{A: a, B: b}
	if a <= 0 || b <= 0 {
		c.Verdict = "few"
		return c
	}
	c.Pct = round((b-a)/a*100, 1)
	if nA < minRuns || nB < minRuns {
		c.Verdict = "few"
		return c
	}
	se := math.Sqrt(sdA*sdA/float64(nA) + sdB*sdB/float64(nB))
	if math.Abs(c.Pct) < LabNoise || math.Abs(b-a) <= 2*se {
		c.Verdict = "noise"
	} else if b > a {
		c.Verdict = "better"
	} else {
		c.Verdict = "worse"
	}
	return c
}

type SeriesCmp struct {
	Avg MetricCmp `json:"avg"`
	P1  MetricCmp `json:"p1"`
	P01 MetricCmp `json:"p01"`
}

func CompareSeries(a, b Series) SeriesCmp {
	return SeriesCmp{Avg: cmpMetric(a.Avg, a.AvgSD, a.N, b.Avg, b.AvgSD, b.N),
		P1:  cmpMetric(a.P1, a.P1SD, a.N, b.P1, b.P1SD, b.N),
		P01: cmpMetric(a.P01, a.P01SD, a.N, b.P01, b.P01SD, b.N)}
}

func (e *Engine) BenchCompare(a, b string) (SeriesCmp, error) {
	var sa, sb *Series
	ss := e.Bench().Series
	for i := range ss {
		if ss[i].Name == a {
			sa = &ss[i]
		}
		if ss[i].Name == b {
			sb = &ss[i]
		}
	}
	if sa == nil || sb == nil {
		return SeriesCmp{}, errors.New("unknown series")
	}
	return CompareSeries(*sa, *sb), nil
}

func (e *Engine) benchPath() string { return filepath.Join(e.sys.DataDir(), "bench.json") }

func (e *Engine) Bench() BenchStore {
	var bs BenchStore
	if b, err := os.ReadFile(e.benchPath()); err == nil {
		_ = json.Unmarshal(b, &bs)
	}
	if bs.Snapshots == nil {
		bs.Snapshots = []Snapshot{}
	}
	if bs.Runs == nil {
		bs.Runs = []FrameRun{}
	}
	bs.Series = buildSeries(bs.Runs)
	return bs
}

func (e *Engine) saveBench(bs BenchStore) error {
	bs.Series = nil
	b, _ := json.MarshalIndent(bs, "", " ")
	_ = os.MkdirAll(e.sys.DataDir(), 0o755)
	return os.WriteFile(e.benchPath(), b, 0o644)
}

func pct(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	i := int(math.Ceil(p/100*float64(len(sorted)))) - 1
	if i < 0 {
		i = 0
	}
	if i >= len(sorted) {
		i = len(sorted) - 1
	}
	return sorted[i]
}

func round(v float64, d int) float64 {
	m := math.Pow(10, float64(d))
	return math.Round(v*m) / m
}

var benchSink uint64

func cpuWork() float64 {
	best := math.MaxFloat64
	for r := 0; r < 3; r++ {
		t := time.Now()
		x := uint64(88172645463325252)
		var acc uint64
		for i := 0; i < 150_000_000; i++ {
			x ^= x << 13
			x ^= x >> 7
			x ^= x << 17
			acc += x & 0xff
		}
		benchSink = acc
		if d := float64(time.Since(t).Microseconds()) / 1000; d < best {
			best = d
		}
	}
	return best
}

func memWork() float64 {
	const n = 256 << 20
	src, dst := make([]byte, n), make([]byte, n)
	for i := 0; i < n; i += 4096 {
		src[i] = byte(i)
	}
	best := 0.0
	for r := 0; r < 4; r++ {
		t := time.Now()
		copy(dst, src)
		if s := float64(n) / (1 << 30) / time.Since(t).Seconds(); s > best {
			best = s
		}
	}
	benchSink += uint64(dst[4096])
	return best
}

var reBoot = regexp.MustCompile(`Name=['"]BootTime['"]>(\d+)<`)

// Measure takes a snapshot. quick shortens the idle window (used by the self-test).
func (e *Engine) Measure(label string, quick bool) Snapshot {
	s := e.sys
	sn := Snapshot{ID: nowID(), Label: label, Time: time.Now().Format(time.RFC3339)}
	sn.TimerMs = round(s.TimerResolutionMs(), 3)

	idle := 3 * time.Second
	n := 400
	if quick {
		idle, n = 700*time.Millisecond, 100
	}
	c0 := s.Counters()
	time.Sleep(idle)
	c1 := s.Counters()
	total := float64((c1.KernelNs - c0.KernelNs) + (c1.UserNs - c0.UserNs))
	if total > 0 {
		sn.BusyPct = round(100*(1-float64(c1.IdleNs-c0.IdleNs)/total), 2)
		sn.DpcPct = round(100*float64(c1.DpcNs-c0.DpcNs)/total, 3)
		sn.IntrPct = round(100*float64(c1.IntrNs-c0.IntrNs)/total, 3)
	}
	sn.Procs, sn.MemUsedMB = c1.Processes, c1.MemUsedMB

	sl := sleepSamples(n)
	sort.Float64s(sl)
	sn.SleepP50, sn.SleepP99 = round(pct(sl, 50), 3), round(pct(sl, 99), 3)
	if len(sl) > 0 {
		sn.SleepMax = round(sl[len(sl)-1], 3)
	}
	sn.CPUms = round(cpuWork(), 1)
	sn.MemGBs = round(memWork(), 2)

	if s.IsAdmin() {
		out, _, _ := s.Run("wevtutil", "qe", "Microsoft-Windows-Diagnostics-Performance/Operational",
			"/c:1", "/rd:true", "/f:xml", "/q:*[System[(EventID=100)]]")
		if m := reBoot.FindStringSubmatch(out); m != nil {
			sn.BootMs, _ = strconv.Atoi(m[1])
		}
	}
	for _, v := range e.Views() {
		if !v.Myth && v.Status == "on" {
			sn.Applied++
		}
	}
	return sn
}

func (e *Engine) MeasureAndSave(label string) (Snapshot, error) {
	sn := e.Measure(label, false)
	bs := e.Bench()
	bs.Snapshots = append(bs.Snapshots, sn)
	return sn, e.saveBench(bs)
}

func (e *Engine) BenchDelete(id int64) error {
	bs := e.Bench()
	var sn []Snapshot
	for _, x := range bs.Snapshots {
		if x.ID != id {
			sn = append(sn, x)
		}
	}
	var rn []FrameRun
	for _, x := range bs.Runs {
		if x.ID != id {
			rn = append(rn, x)
		}
	}
	bs.Snapshots, bs.Runs = sn, rn
	return e.saveBench(bs)
}

var frameCols = []string{"msbetweenpresents", "frametime", "frame time", "msbetweendisplaychange", "frametime(ms)", "ms"}

// capFrameX is the part of a CapFrameX capture file (.json) the app needs.
type capFrameX struct {
	Info struct{ Comment string }
	Runs []struct {
		CaptureData struct{ MsBetweenPresents []float64 }
	}
}

func frameStats(label string, ft []float64) (FrameRun, error) {
	var ok []float64
	sum := 0.0
	for _, v := range ft {
		if v > 0 && v <= 5000 {
			ok = append(ok, v)
			sum += v
		}
	}
	ft = ok
	if len(ft) < 100 {
		return FrameRun{}, errors.New("too few frames (need at least 100)")
	}
	sort.Float64s(ft)
	worst := func(frac float64) float64 { // FPS from the mean of the slowest fraction of frames
		k := int(math.Ceil(frac * float64(len(ft))))
		if k < 1 {
			k = 1
		}
		s := 0.0
		for _, v := range ft[len(ft)-k:] {
			s += v
		}
		return 1000 / (s / float64(k))
	}
	return FrameRun{ID: nowID(), Label: label, Time: time.Now().Format(time.RFC3339), Frames: len(ft),
		AvgFPS: round(1000/(sum/float64(len(ft))), 1), Low1: round(worst(0.01), 1), Low01: round(worst(0.001), 1),
		P1: round(1000/pct(ft, 99), 1), P01: round(1000/pct(ft, 99.9), 1),
		P99ms: round(pct(ft, 99), 2), MaxMs: round(ft[len(ft)-1], 2)}, nil
}

// ParseFrames reads a CapFrameX capture (.json) or a PresentMon / CapFrameX / FrameView CSV and computes frame statistics.
func ParseFrames(label, data string) (FrameRun, error) {
	data = strings.TrimPrefix(data, "\ufeff")
	if strings.HasPrefix(strings.TrimSpace(data), "{") {
		var c capFrameX
		if err := json.Unmarshal([]byte(data), &c); err != nil {
			return FrameRun{}, errors.New("not a CapFrameX capture: " + err.Error())
		}
		var ft []float64
		for _, r := range c.Runs {
			ft = append(ft, r.CaptureData.MsBetweenPresents...)
		}
		return frameStats(label, ft)
	}
	r := csv.NewReader(strings.NewReader(data))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	if strings.Count(strings.SplitN(data, "\n", 2)[0], ";") > strings.Count(strings.SplitN(data, "\n", 2)[0], ",") {
		r.Comma = ';'
	}
	rows, err := r.ReadAll()
	if err != nil || len(rows) < 3 {
		return FrameRun{}, errors.New("not a frame-time CSV")
	}
	col := -1
	for _, want := range frameCols {
		for i, h := range rows[0] {
			if strings.ToLower(strings.TrimSpace(h)) == want {
				col = i
				break
			}
		}
		if col >= 0 {
			break
		}
	}
	if col < 0 {
		return FrameRun{}, errors.New("no frame-time column (expected MsBetweenPresents or FrameTime)")
	}
	var ft []float64
	for _, row := range rows[1:] {
		if col >= len(row) {
			continue
		}
		if v, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(row[col]), ",", "."), 64); err == nil {
			ft = append(ft, v)
		}
	}
	return frameStats(label, ft)
}

func (e *Engine) ImportFrames(label, data string) (FrameRun, error) {
	fr, err := ParseFrames(label, data)
	if err != nil {
		return fr, err
	}
	bs := e.Bench()
	bs.Runs = append(bs.Runs, fr)
	return fr, e.saveBench(bs)
}

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type VideoRec struct {
	Key      string `json:"key"`
	Label    L      `json:"label"`
	Current  string `json:"current"`
	Want     string `json:"want"`
	OK       bool   `json:"ok"`
	Why      L      `json:"why"`
	Evidence string `json:"evidence"`
	Warn     bool   `json:"warn"`
}

type LaunchFlag struct {
	Flag    string `json:"flag"`
	Verdict string `json:"verdict"` // keep | remove | note
	Why     L      `json:"why"`
}

type CS2State struct {
	Found        bool         `json:"found"`
	SteamPath    string       `json:"steamPath"`
	GamePath     string       `json:"gamePath"`
	SteamRunning bool         `json:"steamRunning"`
	GameRunning  bool         `json:"gameRunning"`
	Account      string       `json:"account"`
	VideoFile    string       `json:"videoFile"`
	Video        []VideoRec   `json:"video"`
	LaunchFile   string       `json:"launchFile"`
	Launch       string       `json:"launch"`
	LaunchWant   string       `json:"launchWant"`
	LaunchKnown  bool         `json:"launchKnown"`
	Flags        []LaunchFlag `json:"flags"`
	CfgDir       string       `json:"cfgDir"`
	CfgInstalled bool         `json:"cfgInstalled"`
	CfgCurrent   bool         `json:"cfgCurrent"`
	CfgText      string       `json:"cfgText"`
	Backups      int          `json:"backups"`
	Driver       []Advice     `json:"driver"`
	Core0        Core0State   `json:"core0"`
}

const managedCfg = `// Managed by VEXORA (formerly WinTuner). This file is overwritten on every apply.
// Put your own binds and settings in autoexec.cfg after the "exec wintuner" line.
fps_max 0
engine_low_latency_sleep_after_client_tick true
`

var driverAdvice = []Advice{
	{L{"Режим низкой задержки: выкл.", "Low Latency Mode: Off"}, L{"В CS2 задержкой управляет Reflex внутри игры; драйверная настройка при включённом Reflex игнорируется.", "In CS2 latency is handled by in-game Reflex; the driver setting is ignored while Reflex is on."}, "MEASURED"},
	{L{"Режим управления питанием: максимальная производительность", "Power management mode: Prefer maximum performance"}, L{"Видеокарта не сбрасывает частоты в лёгких сценах. Задавайте в профиле CS2, а не глобально.", "The GPU does not drop clocks in light scenes. Set it in the CS2 profile, not globally."}, "PLAUSIBLE"},
	{L{"Вертикальная синхронизация: выкл.", "Vertical sync: Off"}, L{"Любая синхронизация без VRR добавляет задержку ввода.", "Any sync without VRR adds input latency."}, "MEASURED"},
	{L{"Кэш шейдеров: 10 ГБ или без ограничений", "Shader cache size: 10 GB or Unlimited"}, L{"Меньше повторной компиляции шейдеров и связанных с ней рывков после обновлений игры.", "Less shader recompilation and the stutter it causes after game updates."}, "PLAUSIBLE"},
	{L{"Масштабирование: выполнять на ГП (для растянутого 4:3)", "Scaling: perform on GPU (for stretched 4:3)"}, L{"Масштабирование видеокартой обычно даёт меньшую задержку, чем скейлер монитора.", "GPU scaling usually has lower latency than the monitor's scaler."}, "PLAUSIBLE"},
}

var deadFlags = map[string]int{ // flag -> number of value tokens it takes
	"-novid": 0, "-tickrate": 1, "-threads": 1, "-d3d9ex": 0, "-nod3d9ex": 0, "-disable_d3d9ex": 0,
	"-noforcemaccel": 0, "-noforcemparms": 0, "-noforcemspd": 0, "-processheap": 0, "-nojoy": 0, "-lv": 0,
	"-softparticlesdefaultoff": 0, "-limitvsconst": 0, "-r_emulate_gl": 0, "-nopreload": 0, "-forcenovsync": 0,
	"-nohltv": 0, "-noaafonts": 0, "-no-browser": 0, "-dxlevel": 1, "-heapsize": 1,
	"+cl_forcepreload": 1, "+mat_queue_mode": 1, "+cl_interp": 1, "+cl_interp_ratio": 1, "+cl_updaterate": 1,
	"+cl_cmdrate": 1, "+rate": 1, "+violence_hblood": 1, "+r_dynamic": 1, "+mat_disable_fancy_blending": 1,
}

var noteFlags = map[string]L{
	"-high":                       {"Высокий приоритет может отнимать время у драйверов звука и ввода. Автор открытого теста cs2kitchen советует его не использовать: повторяемого прироста он не нашёл. Оставляйте, только если ваш замер показал пользу.", "High priority can take time from audio and input drivers. The author of the open cs2kitchen test advises against it: he found no repeatable gain. Keep it only if your own measurement showed a benefit."},
	"-allow_third_party_software": {"Разрешает сторонние оверлеи и захват OBS, но снижает Trust Factor.", "Allows third-party overlays and OBS game capture, but lowers Trust Factor."},
	"-noreflex":                   {"Полностью отключает NVIDIA Reflex, настройка в игре перестаёт действовать. Reflex даёт измеримое снижение задержки, когда видеокарта загружена на 100%. Оставляйте, только если ограничиваете FPS ниже предела видеокарты и сравнили замером.", "Turns NVIDIA Reflex off entirely; the in-game setting stops working. Reflex gives a measurable latency reduction when the GPU is at 100% load. Keep it only if you cap FPS below the GPU limit and compared with a measurement."},
	"-vulkan":                     {"Vulkan вместо DirectX 11. На Windows обычно медленнее; проверьте замером.", "Vulkan instead of DirectX 11. Usually slower on Windows; verify with a measurement."},
}

func splitArgs(s string) []string {
	var out []string
	var cur strings.Builder
	inQ := false
	for _, r := range s {
		switch {
		case r == '"':
			inQ = !inQ
			cur.WriteRune(r)
		case (r == ' ' || r == '\t') && !inQ:
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// reviewLaunch classifies each launch option and returns the cleaned string.
func reviewLaunch(cur string) (want string, flags []LaunchFlag) {
	toks := splitArgs(cur)
	var keep []string
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		lt := strings.ToLower(t)
		if n, dead := deadFlags[lt]; dead {
			shown := t
			for j := 0; j < n && i+1 < len(toks) && !strings.HasPrefix(toks[i+1], "-") && !strings.HasPrefix(toks[i+1], "+"); j++ {
				i++
				shown += " " + toks[i]
			}
			flags = append(flags, LaunchFlag{shown, "remove", L{"В CS2 (Source 2) не делает ничего или сброшен сервером.", "Does nothing in CS2 (Source 2) or is overridden by the server."}})
			continue
		}
		keep = append(keep, t)
		if note, ok := noteFlags[lt]; ok {
			flags = append(flags, LaunchFlag{t, "note", note})
		} else if strings.HasPrefix(t, "-") || strings.HasPrefix(t, "+") {
			flags = append(flags, LaunchFlag{t, "keep", L{}})
		}
	}
	return strings.Join(keep, " "), flags
}

// ---------- minimal VDF editing ----------

type vdfTok struct {
	s          string
	start, end int // byte range in the source, quotes included
	brace      byte
}

func vdfTokens(src string) []vdfTok {
	var out []vdfTok
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case c == '{' || c == '}':
			out = append(out, vdfTok{brace: c, start: i, end: i + 1})
			i++
		case c == '"':
			j := i + 1
			var b strings.Builder
			for j < len(src) && src[j] != '"' {
				if src[j] == '\\' && j+1 < len(src) {
					j++
				}
				b.WriteByte(src[j])
				j++
			}
			out = append(out, vdfTok{s: b.String(), start: i, end: j + 1})
			i = j + 1
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		default:
			i++
		}
	}
	return out
}

var launchPath = []string{"userlocalconfigstore", "software", "valve", "steam", "apps", "730"}

// vdfLaunch finds LaunchOptions of app 730. valStart/valEnd is the value token range
// (or -1 if the key is absent); blockOpen is the offset just after the app block's "{".
func vdfLaunch(src string) (val string, valStart, valEnd, blockOpen int, found bool) {
	toks := vdfTokens(src)
	var stack []string
	valStart, valEnd, blockOpen = -1, -1, -1
	atTarget := func() bool {
		if len(stack) != len(launchPath) {
			return false
		}
		for i := range stack {
			if strings.ToLower(stack[i]) != launchPath[i] {
				return false
			}
		}
		return true
	}
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t.brace == '}' {
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			continue
		}
		if t.brace == '{' || i+1 >= len(toks) {
			continue
		}
		nx := toks[i+1]
		if nx.brace == '{' {
			stack = append(stack, t.s)
			if atTarget() {
				blockOpen, found = nx.end, true
			}
			i++
			continue
		}
		if nx.brace == 0 {
			if atTarget() && strings.EqualFold(t.s, "LaunchOptions") {
				return nx.s, nx.start, nx.end, blockOpen, true
			}
			i++
		}
	}
	return "", -1, -1, blockOpen, found
}

func vdfQuote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

func vdfSetLaunch(src, value string) (string, error) {
	_, vs, ve, open, found := vdfLaunch(src)
	if !found {
		return "", errors.New("CS2 entry not found in localconfig.vdf (start the game once)")
	}
	if vs >= 0 {
		return src[:vs] + vdfQuote(value) + src[ve:], nil
	}
	return src[:open] + "\n\t\t\t\t\t\t\"LaunchOptions\"\t\t" + vdfQuote(value) + src[open:], nil
}

// ---------- key/value video config ----------

var reKV = regexp.MustCompile(`(?m)^(\s*)"([^"]+)"(\s+)"([^"]*)"`)

func kvGet(src, key string) (string, bool) {
	for _, m := range reKV.FindAllStringSubmatch(src, -1) {
		if m[2] == key {
			return m[4], true
		}
	}
	return "", false
}

func kvSet(src, key, val string) string {
	return reKV.ReplaceAllStringFunc(src, func(line string) string {
		m := reKV.FindStringSubmatch(line)
		if m[2] != key {
			return line
		}
		return m[1] + `"` + m[2] + `"` + m[3] + `"` + val + `"`
	})
}

// ---------- discovery ----------

func (e *Engine) cs2Paths() (steam, game, account string) {
	v, ok, _ := e.sys.RegGet(`HKCU\Software\Valve\Steam`, "SteamPath")
	if !ok || v.S == "" {
		return
	}
	steam = filepath.FromSlash(v.S)
	libs := []string{steam}
	if b, err := os.ReadFile(filepath.Join(steam, "steamapps", "libraryfolders.vdf")); err == nil {
		for _, m := range regexp.MustCompile(`"path"\s+"([^"]+)"`).FindAllStringSubmatch(string(b), -1) {
			libs = append(libs, filepath.FromSlash(strings.ReplaceAll(m[1], `\\`, `\`)))
		}
	}
	for _, l := range libs {
		if _, err := os.Stat(filepath.Join(l, "steamapps", "appmanifest_730.acf")); err == nil {
			game = filepath.Join(l, "steamapps", "common", "Counter-Strike Global Offensive")
			break
		}
	}
	// pick the account whose CS2 video config was written most recently
	var best time.Time
	ents, _ := os.ReadDir(filepath.Join(steam, "userdata"))
	for _, en := range ents {
		fi, err := os.Stat(filepath.Join(steam, "userdata", en.Name(), "730", "local", "cfg", "cs2_video.txt"))
		if err == nil && fi.ModTime().After(best) {
			best, account = fi.ModTime(), en.Name()
		}
	}
	return
}

func (e *Engine) backupDir() string { return filepath.Join(e.sys.DataDir(), "backups", "cs2") }

func (e *Engine) CS2() CS2State {
	st := CS2State{Driver: driverAdvice, CfgText: managedCfg}
	steam, game, acc := e.cs2Paths()
	st.SteamPath, st.GamePath, st.Account = steam, game, acc
	if steam == "" || game == "" {
		return st
	}
	st.Found = true
	st.Core0 = e.Core0()
	st.SteamRunning = e.sys.ProcessRunning("steam.exe")
	st.GameRunning = e.sys.ProcessRunning("cs2.exe")
	if ents, err := os.ReadDir(e.backupDir()); err == nil {
		st.Backups = len(ents)
	}

	st.CfgDir = filepath.Join(game, "game", "csgo", "cfg")
	if b, err := os.ReadFile(filepath.Join(st.CfgDir, "wintuner.cfg")); err == nil {
		st.CfgCurrent = string(b) == managedCfg
		if a, err := os.ReadFile(filepath.Join(st.CfgDir, "autoexec.cfg")); err == nil {
			st.CfgInstalled = hasExecLine(string(a))
		}
	}

	if acc != "" {
		st.VideoFile = filepath.Join(steam, "userdata", acc, "730", "local", "cfg", "cs2_video.txt")
		if b, err := os.ReadFile(st.VideoFile); err == nil {
			st.Video = videoRecs(string(b), e.info.Display)
		}
		st.LaunchFile = filepath.Join(steam, "userdata", acc, "config", "localconfig.vdf")
		if b, err := os.ReadFile(st.LaunchFile); err == nil {
			cur, _, _, _, found := vdfLaunch(string(b))
			st.LaunchKnown = found
			st.Launch = cur
			st.LaunchWant, st.Flags = reviewLaunch(cur)
			if strings.Contains(strings.ToLower(" "+cur+" "), " -noreflex ") {
				for i := range st.Video {
					if st.Video[i].Key == "setting.r_low_latency" {
						st.Video[i].Warn = true
						st.Video[i].Current += " (-noreflex)"
						st.Video[i].Why = L{"Reflex включён в игре, но параметр запуска -noreflex отключает его полностью.", "Reflex is on in the game, but the -noreflex launch option turns it off entirely."}
					}
				}
			}
		}
	}
	return st
}

func hasExecLine(autoexec string) bool {
	for _, ln := range strings.Split(autoexec, "\n") {
		f := strings.Fields(strings.ToLower(strings.TrimSpace(ln)))
		if len(f) >= 2 && f[0] == "exec" && strings.TrimSuffix(strings.Trim(f[1], `"`), ".cfg") == "wintuner" {
			return true
		}
	}
	return false
}

func videoRecs(src string, d Display) []VideoRec {
	var out []VideoRec
	add := func(key string, label L, want string, okFn func(string) bool, ev string, why L) {
		cur, ok := kvGet(src, key)
		if !ok {
			return // never invent keys the game did not write itself
		}
		out = append(out, VideoRec{Key: key, Label: label, Current: cur, Want: want, OK: okFn(cur), Why: why, Evidence: ev})
	}
	eq := func(w string) func(string) bool { return func(c string) bool { return c == w } }
	add("setting.mat_vsync", L{"Вертикальная синхронизация", "Vertical sync"}, "0", eq("0"), "MEASURED",
		L{"V-Sync держит готовые кадры в очереди и добавляет задержку ввода.", "V-Sync queues finished frames and adds input latency."})
	add("setting.r_low_latency", L{"NVIDIA Reflex", "NVIDIA Reflex"}, "1", func(c string) bool { return c == "1" || c == "2" }, "MEASURED",
		L{"Reflex убирает очередь кадров между процессором и видеокартой. Режим «+Boost» тоже подходит.", "Reflex removes the frame queue between CPU and GPU. Enabled + Boost is fine too."})
	add("setting.fullscreen", L{"Полноэкранный режим", "Fullscreen mode"}, "1", eq("1"), "PLAUSIBLE",
		L{"Эксклюзивный полноэкранный режим обходит композитор окон.", "Exclusive fullscreen bypasses the window compositor."})
	if d.MaxHz > 0 {
		num, _ := kvGet(src, "setting.refreshrate_numerator")
		den, _ := kvGet(src, "setting.refreshrate_denominator")
		n, _ := strconv.ParseFloat(num, 64)
		dn, _ := strconv.ParseFloat(den, 64)
		if dn == 0 {
			dn = 1
		}
		add("setting.refreshrate_numerator", L{"Частота обновления в игре", "In-game refresh rate"}, strconv.Itoa(d.MaxHz),
			func(string) bool { return n == 0 || n/dn >= float64(d.MaxHz)-1 }, "MEASURED",
			L{fmt.Sprintf("Монитор поддерживает %d Гц, игра должна использовать их все.", d.MaxHz), fmt.Sprintf("The monitor supports %d Hz and the game should use all of it.", d.MaxHz)})
	}
	return out
}

// ---------- apply / restore ----------

type backupFile struct {
	Orig    string `json:"orig"`
	Saved   string `json:"saved"`
	Existed bool   `json:"existed"`
}

type cs2Backup struct {
	Time  string       `json:"time"`
	Files []backupFile `json:"files"`
}

func (e *Engine) backupFiles(paths []string) (string, error) {
	dir := filepath.Join(e.backupDir(), time.Now().Format("20060102-150405.000"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	bk := cs2Backup{Time: time.Now().Format(time.RFC3339)}
	for i, p := range paths {
		f := backupFile{Orig: p}
		if b, err := os.ReadFile(p); err == nil {
			f.Existed = true
			f.Saved = filepath.Join(dir, fmt.Sprintf("%d_%s", i, filepath.Base(p)))
			if err := os.WriteFile(f.Saved, b, 0o644); err != nil {
				return "", err
			}
		}
		bk.Files = append(bk.Files, f)
	}
	b, _ := json.MarshalIndent(bk, "", " ")
	return dir, os.WriteFile(filepath.Join(dir, "manifest.json"), b, 0o644)
}

type CS2Request struct {
	Video    bool `json:"video"`
	Launch   bool `json:"launch"`
	Autoexec bool `json:"autoexec"`
}

func (e *Engine) CS2Apply(rq CS2Request) error {
	st := e.CS2()
	if !st.Found {
		return errors.New("CS2 not found")
	}
	if st.GameRunning {
		return errors.New("close CS2 first: the game overwrites its settings on exit")
	}
	if rq.Launch && st.SteamRunning {
		return errors.New("close Steam first: it overwrites launch options on exit")
	}
	var files []string
	if rq.Video && st.VideoFile != "" {
		files = append(files, st.VideoFile)
	}
	if rq.Launch && st.LaunchFile != "" {
		files = append(files, st.LaunchFile)
	}
	if rq.Autoexec {
		files = append(files, filepath.Join(st.CfgDir, "autoexec.cfg"), filepath.Join(st.CfgDir, "wintuner.cfg"))
	}
	if len(files) == 0 {
		return errors.New("nothing to apply")
	}
	if _, err := e.backupFiles(files); err != nil {
		return fmt.Errorf("backup failed, nothing was changed: %w", err)
	}
	if rq.Video && st.VideoFile != "" {
		b, err := os.ReadFile(st.VideoFile)
		if err != nil {
			return err
		}
		src := string(b)
		for _, r := range st.Video {
			if r.OK {
				continue
			}
			src = kvSet(src, r.Key, r.Want)
			if r.Key == "setting.refreshrate_numerator" {
				src = kvSet(src, "setting.refreshrate_denominator", "1")
			}
		}
		if err := os.WriteFile(st.VideoFile, []byte(src), 0o644); err != nil {
			return err
		}
	}
	if rq.Launch && st.LaunchFile != "" && st.LaunchKnown && st.Launch != st.LaunchWant {
		b, err := os.ReadFile(st.LaunchFile)
		if err != nil {
			return err
		}
		out, err := vdfSetLaunch(string(b), st.LaunchWant)
		if err != nil {
			return err
		}
		if err := os.WriteFile(st.LaunchFile, []byte(out), 0o644); err != nil {
			return err
		}
	}
	if rq.Autoexec {
		if err := os.WriteFile(filepath.Join(st.CfgDir, "wintuner.cfg"), []byte(managedCfg), 0o644); err != nil {
			return err
		}
		ap := filepath.Join(st.CfgDir, "autoexec.cfg")
		cur, _ := os.ReadFile(ap)
		if !hasExecLine(string(cur)) {
			txt := string(cur)
			if txt != "" && !strings.HasSuffix(txt, "\n") {
				txt += "\r\n"
			}
			txt = "exec wintuner\r\n" + txt
			if err := os.WriteFile(ap, []byte(txt), 0o644); err != nil {
				return err
			}
		}
	}
	e.log("cs2 apply: video=%v launch=%v autoexec=%v", rq.Video, rq.Launch, rq.Autoexec)
	return nil
}

// quarantine moves file src to dst (copy, then remove the original when rename fails, e.g. across
// drives). A missing src is not an error. The original path is recorded next to the moved file.
func quarantine(src, dst string) error {
	b, err := os.ReadFile(src)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("quarantine %s: %w", src, err)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("quarantine %s: %w", src, err)
	}
	_ = os.WriteFile(dst+".from.txt", []byte(src+"\r\n"), 0o644)
	if os.Rename(src, dst) == nil {
		return nil
	}
	if err := os.WriteFile(dst, b, 0o644); err != nil {
		return fmt.Errorf("quarantine %s: %w", src, err)
	}
	if err := os.Remove(src); err != nil {
		return fmt.Errorf("quarantine %s: copied to %s but the original stays: %w", src, dst, err)
	}
	return nil
}

// CS2Restore puts back the most recent backup and removes it.
// Files the backup says did not exist are moved to quarantine, not deleted.
func (e *Engine) CS2Restore() error {
	ents, err := os.ReadDir(e.backupDir())
	if err != nil || len(ents) == 0 {
		return errors.New("no backups")
	}
	if e.sys.ProcessRunning("cs2.exe") {
		return errors.New("close CS2 first")
	}
	names := make([]string, 0, len(ents))
	for _, en := range ents {
		names = append(names, en.Name())
	}
	sort.Strings(names)
	dir := filepath.Join(e.backupDir(), names[len(names)-1])
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return err
	}
	var bk cs2Backup
	if err := json.Unmarshal(b, &bk); err != nil {
		return err
	}
	for _, f := range bk.Files {
		if strings.HasSuffix(strings.ToLower(f.Orig), "localconfig.vdf") && e.sys.ProcessRunning("steam.exe") {
			return errors.New("close Steam first")
		}
	}
	qdir := filepath.Join(e.sys.DataDir(), "quarantine", "cs2", time.Now().Format("20060102-150405.000"))
	for i, f := range bk.Files {
		if !f.Existed {
			// created after the backup (may hold the user's edits): move aside, never delete
			if err := quarantine(f.Orig, filepath.Join(qdir, fmt.Sprintf("%d-%s", i, filepath.Base(f.Orig)))); err != nil {
				return err
			}
			continue
		}
		data, err := os.ReadFile(f.Saved)
		if err != nil {
			return err
		}
		// the current file may hold changes made after the backup (Steam rewrites localconfig.vdf,
		// the game rewrites its video settings): keep a copy before overwriting it
		if cur, err := os.ReadFile(f.Orig); err == nil && !bytes.Equal(cur, data) {
			dst := filepath.Join(qdir, fmt.Sprintf("%d-%s", i, filepath.Base(f.Orig)))
			if err := os.MkdirAll(qdir, 0o755); err != nil {
				return fmt.Errorf("copy of current %s not saved, nothing restored from it: %w", f.Orig, err)
			}
			_ = os.WriteFile(dst+".from.txt", []byte(f.Orig+"\r\n"), 0o644)
			if err := os.WriteFile(dst, cur, 0o644); err != nil {
				return fmt.Errorf("copy of current %s not saved, nothing restored from it: %w", f.Orig, err)
			}
		}
		if err := os.WriteFile(f.Orig, data, 0o644); err != nil {
			return err
		}
	}
	e.log("cs2 restore from %s", dir)
	return os.RemoveAll(dir)
}

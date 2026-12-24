package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Core 0 experiment: keep cs2.exe off the first physical core, which services most interrupts and system threads.
// Measured on the reference rig (see lab.go): +7..10% P1. Hardware dependent, so it is opt-in and meant to be
// verified with a frame-time A/B on the Measurements page.
//
// The change is a process affinity mask on the running game. Nothing is written to the registry or to game files;
// the mask disappears when the game exits. While the option is on, the app re-applies it each time CS2 starts.
// A mask someone else has set (Process Lasso, manual) is never overwritten.

const cs2Exe = "cs2.exe"

type Core0State struct {
	Supported bool   `json:"supported"`
	Reason    L      `json:"reason"`
	Enabled   bool   `json:"enabled"` // the user asked for it
	Running   bool   `json:"running"` // cs2.exe is running
	Active    bool   `json:"active"`  // the running game is off core 0 right now
	Foreign   bool   `json:"foreign"` // the game has a custom mask the app did not set
	Skips     string `json:"skips"`   // logical CPUs taken away, e.g. "0, 1"
	Left      int    `json:"left"`    // logical CPUs the game keeps
}

func (e *Engine) core0Path() string { return filepath.Join(e.sys.DataDir(), "core0.json") }

func (e *Engine) core0Enabled() bool {
	var v struct {
		Enabled bool `json:"enabled"`
	}
	if b, err := os.ReadFile(e.core0Path()); err == nil {
		_ = json.Unmarshal(b, &v)
	}
	return v.Enabled
}

// core0Skip returns the bits to clear: logical CPU 0, plus its SMT sibling when the first core has one.
func core0Skip(si SystemInfo) (skip uint64, ok bool, why L) {
	switch {
	case si.Threads <= 0 || si.Cores <= 0:
		return 0, false, L{"Сведения о процессоре ещё не получены", "CPU details are not available yet"}
	case si.Threads > 64:
		return 0, false, L{"Больше 64 логических процессоров не поддерживается", "More than 64 logical processors is not supported"}
	case si.Cores < 6:
		return 0, false, L{"Меньше 6 ядер: игре нужно каждое, потеря ядра обойдётся дороже выигрыша", "Fewer than 6 cores: the game needs every one, losing a core costs more than it gains"}
	}
	skip = 1
	if si.Threads > si.Cores { // SMT / Hyper-Threading: CPU 0 and CPU 1 are the same physical core
		skip = 3
	}
	return skip, true, L{}
}

func bitList(m uint64) string {
	var s []string
	for i := 0; i < 64; i++ {
		if m&(1<<uint(i)) != 0 {
			s = append(s, fmt.Sprint(i))
		}
	}
	return strings.Join(s, ", ")
}

func popcount(m uint64) (n int) {
	for ; m != 0; m &= m - 1 {
		n++
	}
	return
}

func (e *Engine) Core0() Core0State {
	e.mu.Lock()
	si := e.info
	e.mu.Unlock()
	st := Core0State{Enabled: e.core0Enabled()}
	skip, ok, why := core0Skip(si)
	st.Supported, st.Reason = ok, why
	if !ok {
		return st
	}
	st.Skips, st.Left = bitList(skip), si.Threads-popcount(skip)
	if !e.sys.ProcessRunning(cs2Exe) {
		return st
	}
	st.Running = true
	if proc, sys, err := e.sys.ProcAffinity(cs2Exe); err == nil && sys != 0 {
		st.Left = popcount(sys &^ skip)
		st.Active = proc == sys&^skip
		st.Foreign = proc != sys && !st.Active
	}
	return st
}

// core0Sync brings the running game in line with the option. It returns true when it changed the mask.
func (e *Engine) core0Sync(enabled bool) (bool, error) {
	e.mu.Lock()
	si := e.info
	e.mu.Unlock()
	skip, ok, _ := core0Skip(si)
	if !ok || !e.sys.ProcessRunning(cs2Exe) {
		return false, nil
	}
	proc, sys, err := e.sys.ProcAffinity(cs2Exe)
	if err != nil || sys == 0 {
		return false, err
	}
	want := sys &^ skip
	switch {
	case enabled && proc == sys: // only ever narrow the default mask
		if err := e.sys.SetProcAffinity(cs2Exe, want); err != nil {
			return false, err
		}
		e.log("core0: cs2.exe affinity %#x -> %#x", proc, want)
		return true, nil
	case !enabled && proc == want: // only ever undo our own mask
		if err := e.sys.SetProcAffinity(cs2Exe, sys); err != nil {
			return false, err
		}
		e.log("core0: cs2.exe affinity restored to %#x", sys)
		return true, nil
	}
	return false, nil
}

func (e *Engine) Core0Set(enable bool) error {
	e.mu.Lock()
	si := e.info
	e.mu.Unlock()
	if _, ok, why := core0Skip(si); !ok && enable {
		return errors.New(why.EN)
	}
	b, _ := json.Marshal(map[string]bool{"enabled": enable})
	_ = os.MkdirAll(e.sys.DataDir(), 0o755)
	if err := os.WriteFile(e.core0Path(), b, 0o644); err != nil {
		return err
	}
	_, err := e.core0Sync(enable)
	return err
}

// Core0Tick is called periodically while the app is open.
func (e *Engine) Core0Tick() {
	if e.core0Enabled() {
		_, _ = e.core0Sync(true)
	}
}

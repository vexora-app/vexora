package main

import (
	"errors"
	"fmt"
	"strings"
)

// "Windows default" (user report 27.11.2026, v2 review): the first profile button means the factory
// Windows values of the catalog settings, not "as before VEXORA". Every non-legacy catalog tweak is
// either in WinDefaults (factory state known: documented by Microsoft or the long-standing value of
// a clean install) or in WinDefaultUnknown with the reason. Unknown ones are never guessed: the reset
// leaves them alone and the UI lists them. Legacy tweaks (Myth) already describe the Windows default.
// "Undo everything VEXORA did" (journal) stays a separate action.

const planBalanced = "381b4222-f694-41f0-9685-ff5bb260df2e"

func svcDef(name string, start int) Action {
	return Action{Kind: "svc", Svc: name, Start: start, Exact: true}
}

// WinDefaults: tweak id -> actions that put its settings back to the factory state, one per tweak
// action, in the same order. Policy values (…\Policies\…) do not exist on a clean install: absent.
// regDef (absent also counts) is used where a clean install may not have the value at all and the
// absent value means the same thing.
var WinDefaults = map[string][]Action{
	"game_mode_on":    {regDef(kGameBar, "AutoGameModeEnabled", DW(1))}, // on by default; absent = on
	"sticky_keys_off": {reg(kAccess+"StickyKeys", "Flags", SZ("510")), reg(kAccess+"ToggleKeys", "Flags", SZ("62")), reg(kAccess+"Keyboard Response", "Flags", SZ("126"))},
	"mouse_accel_off": {reg(kMouse, "MouseSpeed", SZ("1")), reg(kMouse, "MouseThreshold1", SZ("6")), reg(kMouse, "MouseThreshold2", SZ("10"))},
	"mpo_off":         {regAbsent(kDwm, "OverlayTestMode")},
	"timer_global":    {regAbsent(kKernel, "GlobalTimerResolutionRequests")},
	"plan_high":       {{Kind: "plan", Plan: planBalanced, Exact: true}},
	"usb_suspend_off": {pw(subUSB, setUSB, 1)}, // USB selective suspend: Enabled
	"hibernate_off":   {{Kind: "hib", On: true}},

	"startup_delay_off":   {regAbsent(`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Serialize`, "StartupDelayInMSec")},
	"edge_background_off": {regAbsent(kPolEdge, "StartupBoostEnabled"), regAbsent(kPolEdge, "BackgroundModeEnabled")},
	"wu_drivers_off":      {regAbsent(kPolWU, "ExcludeWUDriversInQualityUpdate")},
	"fast_startup_off":    {reg(`HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Power`, "HiberbootEnabled", DW(1))},
	"do_p2p_off":          {regAbsent(kPolDO, "DODownloadMode")},

	"telemetry_min":        {regAbsent(kPolDC, "AllowTelemetry")},
	"start_web_search_off": {regAbsent(`HKCU\Software\Policies\Microsoft\Windows\Explorer`, "DisableSearchBoxSuggestions")},
	"copilot_recall_off":   {regAbsent(`HKCU\Software\Policies\Microsoft\Windows\WindowsCopilot`, "TurnOffWindowsCopilot"), regAbsent(`HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsAI`, "DisableAIDataAnalysis")},
	"widgets_off":          {regAbsent(`HKLM\SOFTWARE\Policies\Microsoft\Dsh`, "AllowNewsAndInterests")},

	"file_ext_on": {reg(kExpAdv, "HideFileExt", DW(1))},
	"menu_delay":  {reg(`HKCU\Control Panel\Desktop`, "MenuShowDelay", SZ("400"))},

	"svc_telemetry": {svcDef("DiagTrack", 2), svcDef("dmwappushservice", 3)},
	"svc_xbox":      {svcDef("XblAuthManager", 3), svcDef("XblGameSave", 3), svcDef("XboxNetApiSvc", 3), svcDef("XboxGipSvc", 3)},
	"svc_search":    {{Kind: "svc", Svc: "WSearch", Start: 2, Delayed: true, Exact: true}},
	"svc_print":     {svcDef("Spooler", 2)},

	"wu_bg_bandwidth": {regAbsent(kPolDO, "DOPercentageMaxBackgroundBandwidth")},

	"activity_history_off": {regAbsent(`HKLM\SOFTWARE\Policies\Microsoft\Windows\System`, "PublishUserActivities"), regAbsent(`HKLM\SOFTWARE\Policies\Microsoft\Windows\System`, "UploadUserActivities")},
	"wer_off":              {regDef(`HKLM\SOFTWARE\Microsoft\Windows\Windows Error Reporting`, "Disabled", DW(0))},

	"background_apps_off": {regAbsent(`HKLM\SOFTWARE\Policies\Microsoft\Windows\AppPrivacy`, "LetAppsRunInBackground")},
	"bsod_no_autoreboot":  {reg(`HKLM\SYSTEM\CurrentControlSet\Control\CrashControl`, "AutoReboot", DW(1))},
	"long_paths_on":       {regDef(kFS, "LongPathsEnabled", DW(0))},

	"taskbar_end_task":  {regDef(kExpAdv+`\TaskbarDeveloperSettings`, "TaskbarEndTask", DW(0))},
	"hidden_files_on":   {regDef(kExpAdv, "Hidden", DW(2))},
	"explorer_this_pc":  {regAbsent(kExpAdv, "LaunchTo")},
	"taskbar_left":      {regDef(kExpAdv, "TaskbarAl", DW(1))}, // Windows 11: centered; absent = centered
	"transparency_off":  {reg(`HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "EnableTransparency", DW(1))},
	"minimize_anim_off": {reg(`HKCU\Control Panel\Desktop\WindowMetrics`, "MinAnimate", SZ("1"))},
}

// WinDefaultUnknown: tweaks left out of "Windows default", with the reason shown to the user.
var WinDefaultUnknown = map[string]L{
	"gamedvr_off": {"Заводские AppCaptureEnabled и HistoricalCaptureEnabled зависят от сборки и от первого запуска Xbox Game Bar; документированного значения нет.",
		"The factory AppCaptureEnabled and HistoricalCaptureEnabled depend on the build and on the first Xbox Game Bar launch; there is no documented value."},
	"hags_on": {"Зависит от видеокарты, драйвера и версии Windows (новые сборки включают HAGS сами на поддерживаемых GPU).",
		"Depends on the GPU, the driver and the Windows version (newer builds turn HAGS on by themselves on supported GPUs)."},
	"core_parking_off": {"Минимум активных ядер задаёт производитель процессора для каждой схемы питания; одного значения нет.",
		"The minimum of unparked cores is set by the CPU vendor per power plan; there is no single value."},
	"aspm_off": {"Значение по умолчанию различается по схеме питания, платформе и производителю ПК.",
		"The default differs by power plan, platform and PC maker."},
	"ads_off": {"Рекламный идентификатор выбирается при первой настройке Windows, а параметры рекомендаций создаются для каждой учётной записи отдельно.",
		"The advertising ID is chosen during Windows setup, and the suggestion settings are created per account."},
	"suggestions_off": {"Параметры рекомендаций создаются для каждой учётной записи отдельно и меняются от сборки к сборке.",
		"The suggestion settings are created per account and change from build to build."},
	"tailored_off": {"Выбирается на экране конфиденциальности при первой настройке Windows.",
		"Chosen on the privacy screen during Windows setup."},
	"svc_unused": {"Тип запуска этих служб различается между сборками и редакциями Windows.",
		"The start type of these services differs between Windows builds and editions."},
	"storage_sense_on": {"Включён он по умолчанию или нет, зависит от сборки и устройства.",
		"Whether it is on by default depends on the build and the device."},
	"numlock_on": {"Значение различается между версиями Windows и производителями ПК.",
		"The value differs between Windows versions and PC makers."},
	"vbs_off": {"Зависит от оборудования, способа установки (чистая или обновление) и производителя ПК.",
		"Depends on the hardware, how Windows was installed (clean or upgrade) and the PC maker."},
	"classic_context_menu": {"Заводское состояние — ключа нет, а VEXORA умеет удалять только значения, не ключи: пустой ключ оставил бы классическое меню.",
		"The factory state is no key at all, and VEXORA can only delete values, not keys: an empty key would keep the classic menu."},
}

// DefaultPlan previews the reset to Windows defaults.
type DefaultPlan struct {
	Change     []DownItem `json:"change"`  // tweaks whose settings differ from the factory values: will be reset
	Unknown    []DownItem `json:"unknown"` // factory value unknown: left alone (entryId set = VEXORA changed it)
	NeedsAdmin bool       `json:"needsAdmin"`
}

// defaultActions returns the factory-state actions for a tweak (nil = unknown).
func (e *Engine) defaultActions(t *Tweak) []Action {
	if t.Myth {
		return e.actionsOf(t)
	}
	return WinDefaults[t.ID]
}

func (e *Engine) defaultsLocked(views []TweakView) DefaultPlan {
	dp := DefaultPlan{Change: []DownItem{}, Unknown: []DownItem{}}
	e.cache = map[string]string{}
	defer func() { e.cache = nil }()
	for _, v := range views {
		if v.Status == "na" {
			continue
		}
		t := findTweak(v.ID)
		if t == nil {
			continue
		}
		acts := e.defaultActions(t)
		if acts == nil {
			dp.Unknown = append(dp.Unknown, DownItem{TweakID: v.ID, Title: v.Title, Tier: v.Tier, EntryID: v.EntryID, Why: WinDefaultUnknown[v.ID]})
			continue
		}
		differs, admin := false, false
		for _, a := range acts {
			if !e.match(a, e.read(a)) {
				differs = true
				admin = admin || a.needsAdmin()
			}
		}
		if differs {
			dp.Change = append(dp.Change, DownItem{TweakID: v.ID, Title: v.Title, Tier: v.Tier, EntryID: v.EntryID, NeedsAdmin: admin})
			dp.NeedsAdmin = dp.NeedsAdmin || admin
		}
	}
	return dp
}

// DefaultsPlan previews ResetDefaults.
func (e *Engine) DefaultsPlan(views []TweakView) DefaultPlan {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.defaultsLocked(views)
}

// ResetDefaults puts every catalog setting with a known factory value back to it. For each tweak
// VEXORA's own changes are undone first (so the profile no longer counts as applied), then whatever
// still differs from the factory value is written and journaled: "undo everything" can take the
// reset back too. Without admin rights nothing is done when any step needs them.
func (e *Engine) ResetDefaults() (int, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	views := e.viewsLocked()
	dp := e.defaultsLocked(views)
	if dp.NeedsAdmin && !e.sys.IsAdmin() {
		e.log("windows default refused: administrator rights required (%d to reset)", len(dp.Change))
		return 0, errors.New("administrator rights required")
	}
	n := 0
	var errs []string
	for _, it := range dp.Change {
		t := findTweak(it.TweakID)
		if err := e.resetTweak(t); err != nil {
			errs = append(errs, t.Title.EN+": "+err.Error())
			continue
		}
		n++
	}
	e.log("windows default: %d reset, %d failed, %d unknown left alone", n, len(errs), len(dp.Unknown))
	if len(errs) > 0 {
		return n, errors.New(strings.Join(errs, "; "))
	}
	return n, nil
}

func (e *Engine) resetTweak(t *Tweak) error {
	if !t.Myth {
		for i := len(e.journal) - 1; i >= 0; i-- {
			en := e.journal[i]
			if en.TweakID != t.ID || en.Reverted || en.Manual != "" {
				continue
			}
			if err := e.revert(en.ID); err != nil {
				return fmt.Errorf("undo VEXORA change: %w", err)
			}
		}
	}
	ch, err := e.applyActions(e.defaultActions(t), false)
	if err != nil {
		if len(ch) > 0 { // rollback failed: journal what stayed changed
			if _, jerr := e.record("", defaultTitle(t), t.Reboot, ch, true); jerr != nil {
				err = fmt.Errorf("%w; %v", err, jerr)
			}
		}
		return err
	}
	if len(ch) == 0 {
		return nil
	}
	id := ""
	if t.Myth {
		id = t.ID // same as applying the legacy fix from a profile
	}
	_, err = e.record(id, defaultTitle(t), t.Reboot, ch, false)
	return err
}

// defaultTitle names a reset entry in the journal. Non-legacy resets carry no tweak id: they are not
// part of a profile, so going down a profile or the profile indicator never treat them as applied.
func defaultTitle(t *Tweak) L {
	if t.Myth {
		return t.Title
	}
	return L{"Стандарт Windows: " + t.Title.RU, "Windows default: " + t.Title.EN}
}

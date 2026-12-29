package main

import (
	"fmt"
	"regexp"
	"strings"
)

// The lab is measured knowledge the app shows next to its own tweaks.
// Source: the open cs2kitchen data set (299 CapFrameX captures of the CS2 Dust2 benchmark map),
// recomputed from the raw frame times. Deltas are percent against the previous step of the same series.
// Nothing here is applied by itself: every item points to a tweak, a page, or the BIOS.

const (
	LabSource = "https://github.com/cs2kitchen/CS2-Optimisation-Guide-For-CS2"
	LabVideo  = "https://www.youtube.com/watch?v=Lu6X6lhSU_U"
	LabRig    = "Ryzen 7 9800X3D · RTX 5070 Ti · 32 GB DDR5 · Gigabyte X870 · Windows 11 (26300)"
	LabNoise  = 2.0 // percent; run-to-run spread of P1 was about ±1%
)

type LabItem struct {
	ID       string  `json:"id"`
	Group    string  `json:"group"`   // windows | hardware | bios | amd
	Verdict  string  `json:"verdict"` // gain | none | harm | mixed
	Measured bool    `json:"measured"`
	Avg      float64 `json:"avg"`
	P1       float64 `json:"p1"`
	P01      float64 `json:"p01"`
	Title    L       `json:"title"`
	Note     L       `json:"note"`
	How      string  `json:"how"`          // app | bios | manual | none
	Go       string  `json:"go,omitempty"` // tweak id or page
	Plat     string  `json:"plat"`         // any | am5 | x3d | laptop
	Applies  bool    `json:"applies"`
	NA       L       `json:"na"`
	Status   string  `json:"status"` // ok | todo | ""
	StatusT  L       `json:"statusT"`

	state func(si SystemInfo, views map[string]TweakView) (string, L)
}

type LabResp struct {
	Source string     `json:"source"`
	Video  string     `json:"video"`
	Rig    string     `json:"rig"`
	Noise  float64    `json:"noise"`
	Total  [3]float64 `json:"total"` // fresh install -> best configuration: avg, P1, P0.1
	Items  []LabItem  `json:"items"`
}

type Platform struct {
	AMD, Intel, AM5, X3D, DualX3D, Laptop bool
}

var reAM5 = regexp.MustCompile(`(?i)ryzen\s+\d\s+(pro\s+)?([789])\d{3}`)
var reDualX3D = regexp.MustCompile(`(?i)(79[05]0|99[05]0)x3d`)

func platformOf(si SystemInfo) Platform {
	n := strings.ToLower(si.CPU)
	p := Platform{AMD: strings.Contains(n, "amd") || strings.Contains(n, "ryzen"), Intel: strings.Contains(n, "intel"), Laptop: si.Battery}
	p.X3D = p.AMD && strings.Contains(n, "x3d")
	p.DualX3D = p.X3D && reDualX3D.MatchString(n)
	ddr5 := false
	for _, s := range si.Sticks {
		if s.Type == 34 {
			ddr5 = true
		}
	}
	p.AM5 = p.AMD && !p.Laptop && reAM5.MatchString(n) && (ddr5 || len(si.Sticks) == 0)
	return p
}

func memProfileState(si SystemInfo, _ map[string]TweakView) (string, L) {
	for _, s := range si.Sticks {
		if s.Configured <= 0 {
			continue
		}
		if (s.Type == 26 && s.Configured <= 2666) || (s.Type == 34 && s.Configured <= 4800) {
			return "todo", L{fmt.Sprintf("Сейчас %d МГц: похоже, профиль выключен", s.Configured), fmt.Sprintf("Now %d MHz: the profile looks disabled", s.Configured)}
		}
		return "ok", L{fmt.Sprintf("Сейчас %d МГц: профиль включён", s.Configured), fmt.Sprintf("Now %d MHz: the profile is on", s.Configured)}
	}
	return "", L{}
}

func tweakState(id string, onText, offText L) func(SystemInfo, map[string]TweakView) (string, L) {
	return func(_ SystemInfo, v map[string]TweakView) (string, L) {
		t, ok := v[id]
		if !ok || t.Status == "na" {
			return "", L{}
		}
		if t.Status == "on" {
			return "ok", onText
		}
		return "todo", offText
	}
}

var labItems = []LabItem{
	// ───────────── Windows and software ─────────────
	{ID: "core0", Group: "windows", Verdict: "gain", Measured: true, Avg: 2.2, P1: 7.2, P01: 6.2, How: "app", Go: "cs2", Plat: "any",
		Title: L{"CS2 без ядра 0 (CPU affinity)", "CS2 kept off core 0 (CPU affinity)"},
		Note: L{"Самый сильный программный результат набора. Повторён трижды: +9,8% P1 во второй серии, а возврат ядра 0 в третьей дал −5,9%. Ядро 0 обслуживает прерывания и системные потоки. Автор предупреждает, что на части систем эффекта нет, поэтому включайте только вместе с замером.",
			"The strongest software result in the data set. Reproduced three times: +9.8% P1 in the second series, and giving core 0 back in the third cost 5.9%. Core 0 services interrupts and system threads. The author warns that some systems show no effect, so enable it only together with a measurement."}},
	{ID: "virt_off", Group: "windows", Verdict: "mixed", Measured: true, Avg: 15.0, P1: 0.7, P01: 0.8, How: "app", Go: "vbs_off", Plat: "any",
		Title: L{"Виртуализация и защита ядра выключены (SVM, IOMMU, VBS)", "Virtualization and kernel protection off (SVM, IOMMU, VBS)"},
		Note: L{"Вырос только средний FPS, минимальный остался в пределах шума: плавнее игра не стала. Цена: ядро теряет защиту, а FACEIT с такими настройками не запускается.",
			"Only average FPS rose; the lows stayed within noise, so the game did not get smoother. The price: the kernel loses protection, and FACEIT does not start with these settings."},
		state: func(si SystemInfo, _ map[string]TweakView) (string, L) {
			if si.VBS || si.HVCI {
				return "todo", L{"Сейчас защита включена", "Protection is on now"}
			}
			return "ok", L{"Сейчас защита выключена", "Protection is off now"}
		}},
	{ID: "faceit_ready", Group: "windows", Verdict: "harm", Measured: true, Avg: -8.9, P1: -2.4, P01: -2.4, How: "none", Plat: "any",
		Title: L{"Конфигурация для FACEIT (защита и виртуализация включены обратно)", "FACEIT-ready configuration (protection and virtualization back on)"},
		Note: L{"Цена требований античита на том же стенде. Это справка, а не твик: без этих функций FACEIT не работает.",
			"The cost of the anti-cheat's requirements on the same rig. This is a reference, not a tweak: FACEIT does not work without these features."}},
	{ID: "game_mode_off", Group: "windows", Verdict: "harm", Measured: true, Avg: -0.2, P1: -1.0, P01: -5.1, How: "app", Go: "game_mode_on", Plat: "any",
		Title: L{"Игровой режим Windows выключен", "Windows Game Mode turned off"},
		Note: L{"Популярный совет. Средний FPS не изменился, а редкие просадки (P0.1) стали хуже. Оставляйте режим включённым.",
			"A popular tip. Average FPS did not change, while rare dips (P0.1) got worse. Keep the mode on."},
		state: tweakState("game_mode_on", L{"Игровой режим включён", "Game Mode is on"}, L{"Игровой режим выключен", "Game Mode is off"})},
	{ID: "debloat", Group: "windows", Verdict: "none", Measured: true, Avg: -0.7, P1: -1.8, P01: -3.8, How: "none", Plat: "any",
		Title: L{"Скрипт очистки Windows (Chris Titus Utility)", "Windows debloat script (Chris Titus Utility)"},
		Note: L{"Прироста нет, результат чуть ниже исходного в пределах разброса. Удалять ненужные программы можно, но FPS это не добавляет.",
			"No gain; the result is slightly below the starting point, within spread. Removing unneeded programs is fine, but it adds no FPS."}},
	{ID: "defender_off", Group: "windows", Verdict: "none", Measured: true, Avg: 0.0, P1: 0.2, P01: -0.7, How: "none", Plat: "any",
		Title: L{"Defender полностью отключён", "Defender fully disabled"},
		Note:  L{"Разница нулевая. Отключать антивирус ради FPS в CS2 бессмысленно.", "The difference is zero. Disabling the antivirus for CS2 FPS is pointless."}},
	{ID: "power_plan", Group: "windows", Verdict: "none", Measured: true, Avg: 0.2, P1: 1.0, P01: 3.0, How: "app", Go: "plan_high", Plat: "any",
		Title: L{"Схема питания: «Сбалансированная» против Ultimate Performance", "Power plan: Balanced versus Ultimate Performance"},
		Note: L{"«Сбалансированная» оказалась не хуже, разница в пределах шума; повторная проверка дала 0,0 / −0,3 / −0,4%. По словам автора теста, на двухкристальных Ryzen X3D он получил со «Сбалансированной» около 100 FPS больше; в открытых записях этого нет.",
			"Balanced was no worse, the difference is within noise; a repeat check gave 0.0 / −0.3 / −0.4%. According to the test author, on dual-CCD Ryzen X3D they got about 100 FPS more with Balanced; the open recordings do not include this."}},
	{ID: "fullscreen", Group: "windows", Verdict: "none", Measured: true, Avg: 0.3, P1: -0.1, P01: -0.7, How: "none", Plat: "any",
		Title: L{"Эксклюзивный полный экран против окна без рамки", "Exclusive fullscreen versus borderless window"},
		Note: L{"По FPS режимы равны. Задержка ввода в этом наборе не измерялась, поэтому рекомендация полноэкранного режима на странице CS2 остаётся предположением.",
			"The modes are equal in FPS. Input latency was not measured in this data set, so the fullscreen recommendation on the Games page remains an assumption."}},
	{ID: "chipset", Group: "windows", Verdict: "none", Measured: true, Avg: 0.1, P1: -0.3, P01: -0.6, How: "manual", Plat: "any",
		Title: L{"Обновление драйвера чипсета", "Chipset driver update"},
		Note:  L{"На FPS не влияет. Обновлять всё равно стоит ради стабильности и исправлений.", "No effect on FPS. Still worth updating for stability and fixes."}},
	{ID: "sensors_off", Group: "windows", Verdict: "none", Measured: true, Avg: 0.7, P1: 0.6, P01: 0.9, How: "none", Plat: "any",
		Title: L{"Программы мониторинга закрыты", "Monitoring software closed"},
		Note:  L{"Прирост меньше порога шума. Закрывать HWiNFO и оверлеи ради FPS не нужно.", "The gain is below the noise threshold. There is no need to close HWiNFO or overlays for FPS."}},
	{ID: "tpm_off", Group: "windows", Verdict: "none", Measured: true, Avg: -0.6, P1: -1.3, P01: -0.1, How: "none", Plat: "any",
		Title: L{"TPM выключен в BIOS", "TPM disabled in the BIOS"},
		Note:  L{"Прироста нет. TPM нужен Windows 11 и античитам, не трогайте.", "No gain. Windows 11 and anti-cheats need the TPM; leave it alone."}},
	{ID: "dsc_off", Group: "windows", Verdict: "none", Measured: true, Avg: 0.2, P1: 0.5, P01: -0.1, How: "none", Plat: "any",
		Title: L{"Сжатие DSC монитора выключено", "Monitor DSC compression off"},
		Note:  L{"На FPS не влияет.", "No effect on FPS."}},
	{ID: "folklore", Group: "windows", Verdict: "none", How: "none", Plat: "any",
		Title: L{"-high, приоритет GPU, MSI-режим прерываний, твики реестра", "-high, GPU priority, MSI interrupt mode, registry tweaks"},
		Note: L{"Цифр в репозитории нет. По словам автора, он проверял их на стенде для измерения задержки и не нашёл повторяемого эффекта ни у одного.",
			"There are no numbers in the repository. The author says he tested them on a latency-measuring rig and found no repeatable effect from any."}},

	// ───────────── hardware ─────────────
	{ID: "gpu_oc", Group: "hardware", Verdict: "mixed", Measured: true, Avg: 2.0, P1: 0.4, P01: 1.4, How: "manual", Plat: "any",
		Title: L{"Разгон видеокарты", "GPU overclock"},
		Note: L{"Растёт только средний FPS; обратная проверка (разгон снят) дала −3,7%. Стенд упирается в процессор. Если в вашей системе игру ограничивает видеокарта, эффект будет больше — это предположение, проверяйте замером.",
			"Only average FPS rises; the reverse check (overclock removed) gave −3.7%. The rig is CPU-bound. If the GPU limits the game on your system the effect will be larger — an assumption, verify by measuring."}},
	{ID: "cooling", Group: "hardware", Verdict: "none", Measured: true, Avg: 0.4, P1: 0.4, P01: -1.6, How: "manual", Plat: "any",
		Title: L{"Вентиляторы на максимум", "Fans at maximum"},
		Note: L{"На настольном ПК без перегрева разницы нет. По словам автора теста, охлаждающая подставка сильно помогла его ноутбуку, который сбрасывал частоту от перегрева; записей этого замера в открытых данных нет.",
			"On a desktop that does not overheat there is no difference. According to the test author, a cooling pad helped their overheating, throttling laptop a lot; the open data has no recordings of that measurement."}},
	{ID: "pcie", Group: "hardware", Verdict: "mixed", How: "manual", Plat: "any",
		Title: L{"Видеокарта в режиме PCIe x16, а не x8", "GPU running at PCIe x16, not x8"},
		Note: L{"Не измерялось. Некоторые платы делят линии слота видеокарты со слотами M.2: проверьте по руководству к плате, какой слот SSD занят.",
			"Not measured. Some boards share the GPU slot's lanes with M.2 slots: check the board manual for which SSD slot is in use."},
		state: func(si SystemInfo, _ map[string]TweakView) (string, L) {
			for _, g := range si.GPUs {
				if g.Link > 0 && g.LinkMax > 0 {
					if g.Link < g.LinkMax {
						return "todo", L{fmt.Sprintf("Сейчас x%d из x%d", g.Link, g.LinkMax), fmt.Sprintf("Now x%d of x%d", g.Link, g.LinkMax)}
					}
					return "ok", L{fmt.Sprintf("Сейчас x%d: полная ширина", g.Link), fmt.Sprintf("Now x%d: full width", g.Link)}
				}
			}
			return "", L{}
		}},

	// ───────────── BIOS, any platform ─────────────
	{ID: "mem_profile", Group: "bios", Verdict: "gain", Measured: true, Avg: 0.9, P1: 2.3, P01: 1.9, How: "bios", Plat: "any",
		Title: L{"Профиль памяти XMP / EXPO", "XMP / EXPO memory profile"},
		Note:  L{"DDR5-4800 без профиля против DDR5-6000 с профилем. Одна настройка в BIOS, риск минимальный.", "DDR5-4800 without the profile versus DDR5-6000 with it. One BIOS setting, minimal risk."},
		state: memProfileState},
	{ID: "mem_tune", Group: "bios", Verdict: "gain", Measured: true, Avg: 0.9, P1: 1.6, P01: 4.6, How: "bios", Plat: "any",
		Title: L{"Ручная настройка таймингов поверх профиля", "Manual timing tuning on top of the profile"},
		Note: L{"Лучший вклад в редкие просадки. Вместе с профилем: +3,9% P1 и +6,6% P0.1 против памяти без профиля. Чужие тайминги копировать нельзя; каждое изменение проверяется тестом стабильности.",
			"The best contribution to rare dips. Together with the profile: +3.9% P1 and +6.6% P0.1 against memory without a profile. Do not copy someone else's timings; test stability after every change."}},
	{ID: "bios_update", Group: "bios", Verdict: "none", Measured: true, Avg: 0.0, P1: 0.8, P01: 0.6, How: "bios", Plat: "any",
		Title: L{"Обновление BIOS", "BIOS update"},
		Note:  L{"Миф «старая версия быстрее» не подтвердился. Обновляйте до последней стабильной версии.", "The \"older version is faster\" myth did not hold. Update to the latest stable version."}},
	{ID: "bclk", Group: "bios", Verdict: "mixed", Measured: true, Avg: 0.3, P1: 1.3, P01: 1.2, How: "bios", Plat: "any",
		Title: L{"Разгон по шине (BCLK 101)", "Base clock overclock (BCLK 101)"},
		Note:  L{"Выше 101 результат падает: BCLK 102 дал −2,2% P1. Автор советует не трогать без асинхронного тактового генератора.", "Above 101 the result drops: BCLK 102 gave −2.2% P1. The author advises leaving it alone without an asynchronous clock generator."}},
	{ID: "llc", Group: "bios", Verdict: "none", Measured: true, Avg: -0.3, P1: -0.7, P01: -0.4, How: "bios", Plat: "any",
		Title: L{"Load-Line Calibration: Extreme", "Load-Line Calibration: Extreme"},
		Note:  L{"Прироста нет. Оставьте Auto.", "No gain. Leave it on Auto."}},
	{ID: "spread_spectrum", Group: "bios", Verdict: "none", How: "bios", Plat: "any",
		Title: L{"Spread Spectrum", "Spread Spectrum"},
		Note:  L{"Цифр в репозитории нет; по словам автора, улучшения он не увидел.", "No numbers in the repository; the author says he saw no improvement."}},

	// ───────────── AMD AM5 ─────────────
	{ID: "pbo_200", Group: "amd", Verdict: "gain", Measured: true, Avg: 1.7, P1: 3.3, P01: 1.7, How: "bios", Plat: "am5",
		Title: L{"PBO: лимиты платы и +200 МГц", "PBO: motherboard limits and +200 MHz"},
		Note:  L{"Небольшой, но повторяемый прирост. Нужна проверка стабильности.", "A small but repeatable gain. Needs a stability test."}},
	{ID: "curve_optimizer", Group: "amd", Verdict: "none", Measured: true, Avg: -0.2, P1: -0.9, P01: -1.6, How: "bios", Plat: "am5",
		Title: L{"Curve Optimizer −35 на все ядра", "Curve Optimizer −35 on all cores"},
		Note: L{"FPS не меняет, но снижает температуру. Значение индивидуально для каждого процессора: идите шагами по 5 и проверяйте в OCCT, что нет clock stretching.",
			"Does not change FPS but lowers temperature. The value is individual per CPU: go in steps of 5 and check in OCCT that there is no clock stretching."}},
	{ID: "curve_shaper", Group: "amd", Verdict: "harm", Measured: true, Avg: -2.7, P1: -3.6, P01: -3.6, How: "bios", Plat: "am5",
		Title: L{"Curve Shaper вместо Curve Optimizer", "Curve Shaper instead of Curve Optimizer"},
		Note:  L{"На этом стенде хуже простого Curve Optimizer.", "Worse than plain Curve Optimizer on this rig."}},
	{ID: "scalar", Group: "amd", Verdict: "none", Measured: true, Avg: 0.1, P1: 0.2, P01: -0.9, How: "bios", Plat: "am5",
		Title: L{"PBO Scalar 10X", "PBO Scalar 10X"},
		Note:  L{"Прироста нет.", "No gain."}},
	{ID: "fclk", Group: "amd", Verdict: "mixed", Measured: true, Avg: -1.0, P1: -1.9, P01: -1.7, How: "bios", Plat: "am5",
		Title: L{"FCLK 2100 (Infinity Fabric)", "FCLK 2100 (Infinity Fabric)"},
		Note: L{"Противоречиво: в другой серии то же изменение дало +1,9 / +2,5 / +2,5%. Зависит от стабильности шины на конкретном процессоре.",
			"Contradictory: in another series the same change gave +1.9 / +2.5 / +2.5%. Depends on how stable the fabric is on a given CPU."}},
	{ID: "core_tuning", Group: "amd", Verdict: "none", Measured: true, Avg: 0.3, P1: 0.3, P01: 1.1, How: "bios", Plat: "am5",
		Title: L{"Core Tuning Config: Legacy", "Core Tuning Config: Legacy"},
		Note:  L{"В пределах шума.", "Within noise."}},
	{ID: "x3d_mode", Group: "amd", Verdict: "mixed", Measured: true, Avg: 0.0, P1: 1.1, P01: 1.4, How: "bios", Plat: "x3d",
		Title: L{"X3D Mode (отключает SMT)", "X3D Mode (disables SMT)"},
		Note: L{"На 9800X3D прирост в пределах шума. По словам автора, многим системам отключение SMT помогает заметнее, особенно двухкристальным X3D, и делать это нужно в BIOS. Цена: вдвое меньше потоков для остальных задач.",
			"On the 9800X3D the gain is within noise. The author says disabling SMT helps many systems more, dual-CCD X3D especially, and it has to be done in the BIOS. The price: half the threads for everything else."}},
	{ID: "tweakers", Group: "amd", Verdict: "mixed", Measured: true, Avg: 14.1, P1: -0.2, P01: -0.7, How: "none", Plat: "am5",
		Title: L{"«Tweakers settings» (набор настроек BIOS без описания)", "\"Tweakers settings\" (an undocumented set of BIOS settings)"},
		Note: L{"Средний FPS вырос на 14%, минимальный не изменился. Хороший пример того, почему средний FPS нельзя считать доказательством.",
			"Average FPS rose 14% while the lows did not move. A good example of why average FPS is not proof."}},
}

// Lab returns the data set with applicability and current state resolved for this machine.
func Lab(si SystemInfo, infoOK bool, views []TweakView) LabResp {
	p := platformOf(si)
	vm := map[string]TweakView{}
	for _, v := range views {
		vm[v.ID] = v
	}
	out := LabResp{Source: LabSource, Video: LabVideo, Rig: LabRig, Noise: LabNoise, Total: [3]float64{38.7, 22.1, 28.1}}
	for _, it := range labItems {
		it.Applies = true
		if infoOK {
			switch it.Plat {
			case "am5":
				if !p.AM5 {
					it.Applies, it.NA = false, L{"Только для AMD AM5 (Ryzen 7000–9000)", "AMD AM5 only (Ryzen 7000–9000)"}
				}
			case "x3d":
				if !p.X3D {
					it.Applies, it.NA = false, L{"Только для Ryzen X3D", "Ryzen X3D only"}
				}
			}
			if it.Applies && it.state != nil {
				it.Status, it.StatusT = it.state(si, vm)
			}
		}
		out.Items = append(out.Items, it)
	}
	return out
}

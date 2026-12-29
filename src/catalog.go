package main

import "strings"

// The catalog is an allowlist: the engine can only ever touch what is declared here.
// Evidence is stated for the declared Goal, not for "FPS" in general.

func reg(key, name string, v *RV) Action { return Action{Kind: "reg", Key: key, Name: name, Val: v} }
func regDef(key, name string, v *RV) Action {
	return Action{Kind: "reg", Key: key, Name: name, Val: v, AbsentOK: true}
}
func regAbsent(key, name string) Action { return Action{Kind: "reg", Key: key, Name: name} }
func svc(name string, start int) Action { return Action{Kind: "svc", Svc: name, Start: start} }
func pw(sub, setting string, idx uint64) Action {
	return Action{Kind: "power", Sub: sub, Setting: setting, Idx: idx}
}

const (
	kGameBar   = `HKCU\Software\Microsoft\GameBar`
	kGameCfg   = `HKCU\System\GameConfigStore`
	kGameDVR   = `HKCU\SOFTWARE\Microsoft\Windows\CurrentVersion\GameDVR`
	kMouse     = `HKCU\Control Panel\Mouse`
	kAccess    = `HKCU\Control Panel\Accessibility\`
	kGfx       = `HKLM\SYSTEM\CurrentControlSet\Control\GraphicsDrivers`
	kDwm       = `HKLM\SOFTWARE\Microsoft\Windows\Dwm`
	kDG        = `HKLM\SYSTEM\CurrentControlSet\Control\DeviceGuard`
	kHVCI      = kDG + `\Scenarios\HypervisorEnforcedCodeIntegrity`
	kMM        = `HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Memory Management`
	kKernel    = `HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\kernel`
	kSysProf   = `HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Multimedia\SystemProfile`
	kGamesTask = kSysProf + `\Tasks\Games`
	kPrio      = `HKLM\SYSTEM\CurrentControlSet\Control\PriorityControl`
	kThrottle  = `HKLM\SYSTEM\CurrentControlSet\Control\Power\PowerThrottling`
	kCDM       = `HKCU\Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager`
	kExpAdv    = `HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced`
	kPolEdge   = `HKLM\SOFTWARE\Policies\Microsoft\Edge`
	kPolDC     = `HKLM\SOFTWARE\Policies\Microsoft\Windows\DataCollection`
	kPolDO     = `HKLM\SOFTWARE\Policies\Microsoft\Windows\DeliveryOptimization`
	kPolWU     = `HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate`
	kFS        = `HKLM\SYSTEM\CurrentControlSet\Control\FileSystem`
	kControl   = `HKLM\SYSTEM\CurrentControlSet\Control`

	subUSB, setUSB   = "2a737441-1930-4402-8d77-b2bebba308a3", "48e6b7a6-50f5-4782-a5d4-53bb8f07e226"
	subPCI, setASPM  = "501a4d13-42af-4429-9fd1-a8218c268e20", "ee12f906-d277-404b-b6da-e5fa1a576df5"
	setParkMin       = "0cc5b647-c1df-4637-891a-dec35c318583"
	stickyOff        = "506"
	toggleOff        = "58"
	filterOff        = "122"
	classicMenuCLSID = `HKCU\Software\Classes\CLSID\{86ca1aa0-34aa-4e8b-a509-50c905bae2a2}\InprocServer32`
)

var Catalog = []Tweak{
	// ───────────── gaming / latency ─────────────
	{ID: "gamedvr_off", Cat: "gaming", Goal: "fps", Evidence: "MEASURED", Risk: "SAFE", Tier: 1,
		Name: L{"Фоновая запись Game DVR", "Game DVR background recording"}, Title: L{"Отключить фоновую запись Game DVR", "Disable Game DVR background recording"},
		Desc: L{"Windows перестаёт постоянно кодировать видео игры в фоне. Game Bar и ручная запись продолжают работать.", "Windows stops encoding gameplay in the background. Game Bar and manual capture keep working."},
		Why:  L{"Фоновый кодировщик занимает GPU и CPU во время игры; эффект заметен на слабых видеокартах.", "The background encoder uses GPU and CPU while you play; the cost is visible on weaker GPUs."},
		Actions: []Action{reg(kGameCfg, "GameDVR_Enabled", DW(0)), regDef(kGameDVR, "AppCaptureEnabled", DW(0)),
			regDef(kGameDVR, "HistoricalCaptureEnabled", DW(0))}},
	{ID: "game_mode_on", Cat: "gaming", Goal: "fps", Evidence: "PLAUSIBLE", Risk: "SAFE", Tier: 1,
		Title:   L{"Игровой режим", "Game Mode"},
		Desc:    L{"Во время игры Windows откладывает установку обновлений и уведомления о перезагрузке.", "While a game runs, Windows holds back update installs and restart prompts."},
		Why:     L{"В открытом тесте cs2kitchen (CS2, 9800X3D) отключение режима не изменило средний FPS. Включён по умолчанию; совет «выключить игровой режим» устарел.", "In the open cs2kitchen test (CS2, 9800X3D) turning the mode off did not change average FPS. On by default; the \"disable Game Mode\" advice is outdated."},
		Actions: []Action{regDef(kGameBar, "AutoGameModeEnabled", DW(1))}},
	{ID: "sticky_keys_off", Cat: "gaming", Goal: "comfort", Evidence: "MEASURED", Risk: "SAFE", Tier: 1,
		Name: L{"Залипание клавиш по 5×Shift", "Sticky Keys shortcut (5×Shift)"}, Title: L{"Отключить залипание клавиш по 5×Shift", "Disable the Sticky Keys shortcut (5×Shift)"},
		Desc: L{"Убирает окна «Залипание клавиш», «Фильтрация ввода» и «Озвучивание переключений», которые сворачивают игру.", "Removes the Sticky Keys, Filter Keys and Toggle Keys popups that pull you out of a game."},
		Why:  L{"Прямой эффект: окно больше не появляется при частом нажатии Shift.", "Direct effect: the popup no longer appears when Shift is pressed repeatedly."},
		Actions: []Action{reg(kAccess+"StickyKeys", "Flags", SZ(stickyOff)), reg(kAccess+"ToggleKeys", "Flags", SZ(toggleOff)),
			reg(kAccess+"Keyboard Response", "Flags", SZ(filterOff))}, Reboot: "relogin"},
	{ID: "mouse_accel_off", Cat: "gaming", Goal: "comfort", Evidence: "PLAUSIBLE", Risk: "SAFE", Tier: 2, Reboot: "relogin",
		Name: L{"Ускорение мыши", "Mouse acceleration"}, Title: L{"Отключить ускорение мыши", "Disable mouse acceleration"},
		Desc:    L{"Выключает «Повышенную точность указателя»: курсор движется строго пропорционально движению руки.", "Turns off Enhance Pointer Precision: the cursor moves in strict proportion to hand movement."},
		Why:     L{"CS2 и большинство шутеров читают мышь через raw input и эту настройку игнорируют. Польза только на рабочем столе и в старых играх.", "CS2 and most shooters read the mouse through raw input and ignore this setting. It only matters on the desktop and in old games."},
		Actions: []Action{reg(kMouse, "MouseSpeed", SZ("0")), reg(kMouse, "MouseThreshold1", SZ("0")), reg(kMouse, "MouseThreshold2", SZ("0"))}},
	{ID: "hags_on", Cat: "gaming", Goal: "latency", Evidence: "PLAUSIBLE", Risk: "LOW", Tier: 0, Reboot: "reboot",
		Title:   L{"Аппаратное планирование GPU (HAGS)", "Hardware-accelerated GPU scheduling (HAGS)"},
		Desc:    L{"Передаёт планирование очереди кадров от процессора видеокарте. Обязательно для DLSS Frame Generation.", "Moves frame-queue scheduling from the CPU to the GPU. Required for DLSS Frame Generation."},
		Why:     L{"Результат зависит от видеокарты и игры: независимые тесты показывают от небольшого плюса до микрофризов. Включайте и сравнивайте замером.", "Results depend on the GPU and the game: independent tests range from a small gain to micro-stutter. Turn it on and compare with a measurement."},
		Actions: []Action{reg(kGfx, "HwSchMode", DW(2))}},
	{ID: "mpo_off", Cat: "gaming", Goal: "stability", Evidence: "PLAUSIBLE", Risk: "LOW", Tier: 0, Reboot: "reboot",
		Name: L{"Multiplane Overlay (MPO)", "Multiplane Overlay (MPO)"}, Title: L{"Отключить Multiplane Overlay (MPO)", "Disable Multiplane Overlay (MPO)"},
		Desc:    L{"Средство от мерцания, чёрных вспышек и рывков в оконных приложениях на некоторых драйверах.", "A fix for flicker, black flashes and stutter in windowed apps on some drivers."},
		Why:     L{"Это лечение конкретной проблемы, а не ускорение. Если мерцания нет, не включайте.", "This treats a specific problem and is not a speed-up. Leave it off if you have no flicker."},
		Actions: []Action{reg(kDwm, "OverlayTestMode", DW(5))}},
	{ID: "timer_global", Cat: "gaming", Goal: "latency", Evidence: "PLAUSIBLE", Risk: "EXPERIMENTAL", Tier: 0, Reboot: "reboot", Win11Only: true,
		Title:   L{"Глобальные запросы разрешения таймера", "Global timer resolution requests"},
		Desc:    L{"Возвращает поведение Windows 10: высокое разрешение таймера, запрошенное одной программой, действует на всю систему.", "Restores Windows 10 behaviour: a high timer resolution requested by one program applies system-wide."},
		Why:     L{"Помогает только играм, которые сами не запрашивают таймер. По сообщениям сообщества CS2 его не меняет, поэтому эффект спорный. Проверяйте в разделе «Замеры».", "Helps only games that do not request the timer themselves. Community reports say CS2 does not change it, so the effect is disputed. Check on the Measure page."},
		Actions: []Action{reg(kKernel, "GlobalTimerResolutionRequests", DW(1))}},

	// ───────────── power ─────────────
	{ID: "plan_high", Cat: "power", Goal: "latency", Evidence: "PLAUSIBLE", Risk: "LOW", Tier: 0, DesktopOnly: true, NoDualX3D: true,
		Title:   L{"Схема питания «Высокая производительность»", "High performance power plan"},
		Desc:    L{"Процессор не сбрасывает частоту в простое. Если уже активна производительная схема (включая Bitsum), твик считается выполненным.", "The CPU does not drop frequency when idle. If a performance plan is already active (Bitsum included), this counts as done."},
		Why:     L{"В открытом тесте cs2kitchen «Сбалансированная» и Ultimate Performance дали одинаковый FPS в CS2 в пределах шума, поэтому твик убран из автоматических профилей. Включайте вручную и проверяйте замером. Выше потребление в простое.", "In the open cs2kitchen test Balanced and Ultimate Performance gave the same CS2 FPS within noise, so the tweak was removed from the automatic profiles. Enable it by hand and verify with a measurement. Higher idle power draw."},
		Actions: []Action{{Kind: "plan", Plan: planHigh}}},
	{ID: "core_parking_off", Cat: "power", Goal: "latency", Evidence: "PLAUSIBLE", Risk: "LOW", Tier: 2, DesktopOnly: true, NoDualX3D: true,
		Title:   L{"Не парковать ядра процессора", "Keep CPU cores unparked"},
		Desc:    L{"В текущей схеме питания все ядра остаются активными, без задержки на пробуждение.", "In the current power plan all cores stay active, with no wake-up delay."},
		Why:     L{"Пробуждение ядра занимает до нескольких миллисекунд. В производительных схемах парковка уже выключена.", "Waking a core takes up to a few milliseconds. Performance plans already disable parking."},
		Actions: []Action{pw(subProc, setParkMin, 100)}},
	{ID: "usb_suspend_off", Cat: "power", Goal: "stability", Evidence: "PLAUSIBLE", Risk: "SAFE", Tier: 2, DesktopOnly: true,
		Name: L{"Энергосбережение USB-портов", "USB power saving"}, Title: L{"Не отключать USB-порты для экономии", "Disable USB selective suspend"},
		Desc:    L{"Мышь, клавиатура и приёмник гарнитуры не засыпают и не отваливаются.", "Mouse, keyboard and headset dongle do not go to sleep or drop out."},
		Why:     L{"Лечит редкие отключения и задержку первого движения после паузы. На скорость опроса не влияет.", "Fixes rare dropouts and the delay on the first movement after a pause. Does not change polling rate."},
		Actions: []Action{pw(subUSB, setUSB, 0)}},
	{ID: "aspm_off", Cat: "power", Goal: "latency", Evidence: "PLAUSIBLE", Risk: "SAFE", Tier: 2, DesktopOnly: true,
		Name: L{"Энергосбережение PCIe (ASPM)", "PCIe link power saving (ASPM)"}, Title: L{"Отключить энергосбережение PCIe (ASPM)", "Disable PCIe link power saving (ASPM)"},
		Desc:    L{"Видеокарта, SSD и сетевая карта не переводят линию PCIe в сон.", "GPU, SSD and network card do not put their PCIe link to sleep."},
		Why:     L{"Убирает задержку выхода линии из сна. В производительных схемах уже выключено.", "Removes link wake-up latency. Performance plans already disable it."},
		Actions: []Action{pw(subPCI, setASPM, 0)}},
	{ID: "hibernate_off", Cat: "power", Goal: "space", Evidence: "MEASURED", Risk: "LOW", Tier: 2, DesktopOnly: true,
		Name: L{"Гибернация", "Hibernation"}, Takes: L{"Пропадёт режим гибернации", "Hibernate disappears from the power menu"}, Title: L{"Отключить гибернацию", "Turn off hibernation"},
		Desc:    L{"Удаляет hiberfil.sys и освобождает на системном диске место размером до 40% оперативной памяти.", "Removes hiberfil.sys and frees up to 40% of your RAM size on the system drive."},
		Why:     L{"Пропадают гибернация и быстрый запуск: холодная загрузка чуть дольше, зато каждый старт чистый.", "Hibernate and Fast Startup go away: cold boot is slightly slower, but every start is clean."},
		Actions: []Action{{Kind: "hib", On: false}}},

	// ───────────── system ─────────────
	{ID: "startup_delay_off", Cat: "system", Goal: "background", Evidence: "PLAUSIBLE", Risk: "SAFE", Tier: 2, Reboot: "relogin",
		Name: L{"Задержка автозагрузки", "Startup apps delay"}, Title: L{"Убрать задержку автозагрузки", "Remove the startup apps delay"},
		Desc:    L{"Программы из автозагрузки стартуют сразу после входа, без искусственной паузы.", "Startup apps launch right after sign-in, without the artificial pause."},
		Why:     L{"Рабочий стол готов раньше, но нагрузка в первые секунды выше. Полезно на SSD.", "The desktop is ready sooner, but load in the first seconds is higher. Useful on an SSD."},
		Actions: []Action{reg(`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Serialize`, "StartupDelayInMSec", DW(0))}},
	{ID: "edge_background_off", Cat: "system", Goal: "background", Evidence: "MEASURED", Risk: "SAFE", Tier: 1,
		Name: L{"Edge в фоне", "Edge in the background"}, Title: L{"Запретить Edge работать в фоне", "Stop Edge running in the background"},
		Desc:    L{"Отключает «Ускорение запуска» и фоновые процессы Edge после закрытия окна.", "Disables Startup Boost and Edge background processes after the window is closed."},
		Why:     L{"Меньше процессов и памяти в простое. Edge открывается на долю секунды дольше.", "Fewer idle processes and less memory. Edge opens a fraction of a second slower."},
		Actions: []Action{reg(kPolEdge, "StartupBoostEnabled", DW(0)), reg(kPolEdge, "BackgroundModeEnabled", DW(0))}},
	{ID: "wu_drivers_off", Cat: "system", Goal: "stability", Evidence: "PLAUSIBLE", Risk: "LOW", Tier: 0,
		Name: L{"Драйверы из Windows Update", "Drivers from Windows Update"}, Title: L{"Не обновлять драйверы через Windows Update", "Do not install drivers through Windows Update"},
		Desc:    L{"Windows перестаёт заменять драйверы видеокарты и чипсета на свои версии.", "Windows stops replacing your GPU and chipset drivers with its own versions."},
		Why:     L{"Драйверы придётся обновлять вручную. Полезно, если Windows откатывает свежий драйвер NVIDIA.", "You will have to update drivers yourself. Useful if Windows keeps rolling back a fresh NVIDIA driver."},
		Actions: []Action{reg(kPolWU, "ExcludeWUDriversInQualityUpdate", DW(1))}},
	{ID: "fast_startup_off", Cat: "system", Goal: "stability", Evidence: "PLAUSIBLE", Risk: "SAFE", Tier: 0,
		Name: L{"Быстрый запуск", "Fast Startup"}, Takes: L{"Включение ПК станет чуть дольше", "The PC takes a little longer to start"}, Title: L{"Отключить быстрый запуск", "Disable Fast Startup"},
		Desc:    L{"Выключение становится настоящим: ядро и драйверы загружаются заново при каждом включении.", "Shutdown becomes a real shutdown: kernel and drivers load fresh on every boot."},
		Why:     L{"Убирает накопленные сбои драйверов после недель без перезагрузки. Холодный старт на несколько секунд дольше.", "Clears driver glitches that build up over weeks without a restart. Cold boot is a few seconds slower."},
		Actions: []Action{reg(`HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Power`, "HiberbootEnabled", DW(0))}},

	// ───────────── network ─────────────
	{ID: "do_p2p_off", Cat: "network", Goal: "latency", Evidence: "MEASURED", Risk: "SAFE", Tier: 1,
		Name: L{"Раздача обновлений другим ПК", "Sharing updates with other PCs"}, Title: L{"Не раздавать обновления другим ПК", "Stop sharing updates with other PCs"},
		Desc:    L{"Оптимизация доставки перестаёт отдавать обновления Windows в интернет и локальную сеть.", "Delivery Optimization stops uploading Windows updates to the internet and the local network."},
		Why:     L{"Фоновая отдача занимает исходящий канал и поднимает пинг во время игры.", "Background upload uses your upstream bandwidth and raises ping during a game."},
		Actions: []Action{reg(kPolDO, "DODownloadMode", DW(0))}},

	// ───────────── privacy ─────────────
	{ID: "telemetry_min", Cat: "privacy", Goal: "privacy", Evidence: "MEASURED", Risk: "SAFE", Tier: 2,
		Takes: L{"Windows шлёт только обязательную диагностику", "Windows sends only required diagnostic data"}, Title: L{"Телеметрия на минимум", "Telemetry to minimum"},
		Desc:    L{"Windows отправляет только обязательные диагностические данные.", "Windows sends only required diagnostic data."},
		Why:     L{"Это про приватность. На FPS не влияет: служба телеметрии почти не потребляет ресурсов.", "This is about privacy. It does not change FPS: the telemetry service uses almost no resources."},
		Actions: []Action{reg(kPolDC, "AllowTelemetry", DW(1))}},
	{ID: "ads_off", Cat: "privacy", Goal: "privacy", Evidence: "MEASURED", Risk: "SAFE", Tier: 1,
		Name: L{"Реклама и автоустановка приложений", "Ads and silent app installs"}, Title: L{"Отключить рекламу и автоустановку приложений", "Disable ads and silent app installs"},
		Desc: L{"Убирает рекламный идентификатор, советы в «Пуске» и на экране блокировки, а также тихую установку рекомендованных приложений.", "Removes the advertising ID, suggestions in Start and on the lock screen, and silent installation of promoted apps."},
		Why:  L{"Windows перестаёт без спроса ставить игры и приложения из магазина.", "Windows stops installing store games and apps without asking."},
		Actions: []Action{reg(`HKCU\Software\Microsoft\Windows\CurrentVersion\AdvertisingInfo`, "Enabled", DW(0)),
			reg(kCDM, "SilentInstalledAppsEnabled", DW(0)), reg(kCDM, "SystemPaneSuggestionsEnabled", DW(0)),
			reg(kCDM, "SubscribedContent-338388Enabled", DW(0)), reg(kCDM, "SubscribedContent-338389Enabled", DW(0)),
			reg(kCDM, "SoftLandingEnabled", DW(0))}},
	{ID: "start_web_search_off", Cat: "privacy", Goal: "comfort", Evidence: "MEASURED", Risk: "SAFE", Tier: 2, Reboot: "relogin",
		Name: L{"Поиск Bing в меню «Пуск»", "Bing search in Start"}, Title: L{"Убрать поиск Bing из меню «Пуск»", "Remove Bing search from the Start menu"},
		Desc:    L{"Поиск в «Пуске» ищет только по компьютеру и отвечает быстрее.", "Start search looks only on this PC and responds faster."},
		Why:     L{"Набранный текст больше не уходит в Bing; результаты появляются без сетевой задержки.", "Typed text is no longer sent to Bing; results appear without the network delay."},
		Actions: []Action{reg(`HKCU\Software\Policies\Microsoft\Windows\Explorer`, "DisableSearchBoxSuggestions", DW(1))}},
	{ID: "copilot_recall_off", Cat: "privacy", Goal: "privacy", Evidence: "MEASURED", Risk: "SAFE", Tier: 2, Win11Only: true,
		Name: L{"Copilot и Recall", "Copilot and Recall"}, Takes: L{"Copilot и Recall станут недоступны", "Copilot and Recall are gone"}, Title: L{"Отключить Copilot и Recall", "Disable Copilot and Recall"},
		Desc: L{"Убирает Copilot из системы и запрещает Recall делать снимки экрана.", "Removes Copilot from the shell and stops Recall from taking screen snapshots."},
		Why:  L{"Про приватность и чистоту интерфейса. На производительность не влияет.", "About privacy and a cleaner interface. No performance effect."},
		Actions: []Action{reg(`HKCU\Software\Policies\Microsoft\Windows\WindowsCopilot`, "TurnOffWindowsCopilot", DW(1)),
			reg(`HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsAI`, "DisableAIDataAnalysis", DW(1))}},
	{ID: "widgets_off", Cat: "privacy", Goal: "background", Evidence: "MEASURED", Risk: "SAFE", Tier: 2, Win11Only: true, Reboot: "relogin",
		Name: L{"Виджеты", "Widgets"}, Takes: L{"Пропадёт панель новостей и погоды", "No news and weather panel"}, Title: L{"Отключить виджеты", "Disable Widgets"},
		Desc:    L{"Убирает панель новостей и погоды вместе с её фоновыми процессами.", "Removes the news and weather panel together with its background processes."},
		Why:     L{"Освобождает память и несколько процессов WebView2 в простое.", "Frees memory and a few idle WebView2 processes."},
		Actions: []Action{reg(`HKLM\SOFTWARE\Policies\Microsoft\Dsh`, "AllowNewsAndInterests", DW(0))},
		Locked: L{"Windows защищает этот параметр от записи (драйвер UCPD), даже с правами администратора. Уберите виджеты иначе: удалите пакет «Виджеты» в разделе «Очистка → Приложения» или выключите их в Параметры → Персонализация → Панель задач.",
			"Windows protects this setting from writes (UCPD driver), even with administrator rights. Remove widgets another way: uninstall the \"Widgets\" package in Cleanup → Apps, or turn them off in Settings → Personalization → Taskbar."}},

	// ───────────── comfort ─────────────
	{ID: "classic_context_menu", Cat: "comfort", Goal: "comfort", Evidence: "MEASURED", Risk: "SAFE", Tier: 0, Win11Only: true, Reboot: "relogin",
		Title:   L{"Классическое контекстное меню", "Classic context menu"},
		Desc:    L{"Правый клик сразу открывает полное меню, без пункта «Показать дополнительные параметры».", "Right-click opens the full menu at once, without Show more options."},
		Why:     L{"Меню открывается быстрее и показывает все пункты. Чисто дело привычки.", "The menu opens faster and shows every item. Purely a matter of habit."},
		Actions: []Action{reg(classicMenuCLSID, "", SZ(""))}},
	{ID: "file_ext_on", Cat: "comfort", Goal: "comfort", Evidence: "MEASURED", Risk: "SAFE", Tier: 0,
		Title:   L{"Показывать расширения файлов", "Show file extensions"},
		Desc:    L{"Проводник показывает .exe, .cfg, .txt и остальные расширения.", "Explorer shows .exe, .cfg, .txt and other extensions."},
		Why:     L{"Легче отличить документ от программы, которая им притворяется.", "Makes it easier to tell a document from a program pretending to be one."},
		Actions: []Action{reg(kExpAdv, "HideFileExt", DW(0))}},
	{ID: "menu_delay", Cat: "comfort", Goal: "comfort", Evidence: "MEASURED", Risk: "SAFE", Tier: 0, Reboot: "relogin",
		Title:   L{"Быстрое раскрытие меню", "Faster menu opening"},
		Desc:    L{"Вложенные меню открываются через 100 мс вместо 400 мс.", "Submenus open after 100 ms instead of 400 ms."},
		Why:     L{"Это буквально задержка интерфейса. На игры не влияет.", "This is literally an interface delay. No effect on games."},
		Actions: []Action{reg(`HKCU\Control Panel\Desktop`, "MenuShowDelay", SZ("100"))}},

	// ───────────── services ─────────────
	{ID: "svc_telemetry", Cat: "services", Goal: "privacy", Evidence: "MEASURED", Risk: "SAFE", Tier: 2,
		Name: L{"Службы телеметрии", "Telemetry services"}, Takes: L{"Windows перестанет слать диагностику", "Windows stops sending diagnostic data"}, Title: L{"Отключить службы телеметрии", "Turn off telemetry services"},
		Desc:    L{"Отключает DiagTrack и dmwappushservice.", "Disables DiagTrack and dmwappushservice."},
		Why:     L{"Приватность. Нагрузка этих служб в простое близка к нулю.", "Privacy. The idle load of these services is close to zero."},
		Actions: []Action{svc("DiagTrack", 4), svc("dmwappushservice", 4)}},
	{ID: "svc_unused", Cat: "services", Goal: "background", Evidence: "PLAUSIBLE", Risk: "SAFE", Tier: 2,
		Name: L{"Ненужные на игровом ПК службы", "Services a gaming PC does not need"}, Takes: L{"Не будет факса и удалённого реестра", "No fax or remote registry"}, Title: L{"Отключить ненужные службы", "Turn off services a gaming PC does not need"},
		Desc:    L{"Факс, демо-режим магазина, скачивание карт, сетевой общий доступ плеера и удалённый реестр.", "Fax, retail demo, offline maps download, media player network sharing and Remote Registry."},
		Why:     L{"Экономия ресурсов минимальна; удалённый реестр ещё и уменьшает поверхность атаки.", "Resource savings are minimal; disabling Remote Registry also reduces attack surface."},
		Actions: []Action{svc("Fax", 4), svc("RetailDemo", 4), svc("MapsBroker", 4), svc("WMPNetworkSvc", 4), svc("RemoteRegistry", 4)}},
	{ID: "svc_xbox", Cat: "services", Goal: "background", Evidence: "PLAUSIBLE", Risk: "LOW", Tier: 0,
		Name: L{"Службы Xbox", "Xbox services"}, Takes: L{"Не будет входа Xbox и облачных сохранений", "No Xbox sign-in or cloud saves"}, Title: L{"Отключить службы Xbox", "Turn off Xbox services"},
		Desc:    L{"Отключает вход Xbox Live, сохранения и сетевую службу Xbox.", "Disables Xbox Live sign-in, game saves and the Xbox networking service."},
		Why:     L{"Сломает Game Pass, игры из Microsoft Store и вход через Xbox. Только если вы ими не пользуетесь.", "Breaks Game Pass, Microsoft Store games and Xbox sign-in. Only if you do not use them."},
		Actions: []Action{svc("XblAuthManager", 4), svc("XblGameSave", 4), svc("XboxNetApiSvc", 4), svc("XboxGipSvc", 4)}},
	{ID: "svc_search", Cat: "services", Goal: "background", Evidence: "MEASURED", Risk: "MODERATE", Tier: 0,
		Name: L{"Индексация поиска Windows", "Windows Search indexing"}, Takes: L{"Поиск файлов в «Пуске» станет медленнее", "File search in Start gets slower"}, Title: L{"Отключить индексацию поиска", "Turn off Windows Search indexing"},
		Desc:    L{"Отключает фоновую индексацию файлов.", "Disables background file indexing."},
		Why:     L{"Убирает фоновые обращения к диску, что заметно на HDD. Поиск файлов в «Пуске» и Проводнике станет медленным.", "Removes background disk activity, noticeable on an HDD. File search in Start and Explorer becomes slow."},
		Actions: []Action{svc("WSearch", 4)}},
	{ID: "svc_print", Cat: "services", Goal: "background", Evidence: "PLAUSIBLE", Risk: "LOW", Tier: 0,
		Name: L{"Диспетчер печати", "Print Spooler"}, Takes: L{"Печать перестанет работать", "Printing stops working"}, Title: L{"Отключить диспетчер печати", "Turn off Print Spooler"},
		Desc:    L{"Отключает службу печати.", "Disables the print service."},
		Why:     L{"Только если нет принтера и вы не печатаете в PDF. Заодно закрывает частую цель атак.", "Only if you have no printer and do not print to PDF. Also closes a frequent attack target."},
		Actions: []Action{svc("Spooler", 4)}},

	// ───────────── security trade-offs ─────────────
	{ID: "vbs_off", Cat: "security", Goal: "fps", Evidence: "MEASURED", Risk: "HIGH", Tier: 3, Reboot: "reboot",
		Name: L{"VBS и целостность памяти", "VBS and Memory Integrity"}, Takes: L{"Защита Windows слабее, FACEIT не запустится", "Weaker protection; FACEIT stops working"}, Title: L{"Отключить VBS и целостность памяти", "Disable VBS and Memory Integrity"},
		Desc:    L{"Выключает виртуализацию безопасности ядра (Core Isolation).", "Turns off virtualization-based kernel protection (Core Isolation)."},
		Why:     L{"В открытом тесте cs2kitchen (CS2, 9800X3D) отключение виртуализации подняло средний FPS на 15%, а минимальный (P1) только на 0,7%: плавнее игра не стала. Цена: ядро теряет защиту от вредоносных драйверов. FACEIT без этих функций не запускается; другие античиты тоже могут их требовать.", "In the open cs2kitchen test (CS2, 9800X3D) turning virtualization off raised average FPS by 15% but the lows (P1) by only 0.7%: the game did not get smoother. The price: the kernel loses protection against malicious drivers. FACEIT does not start without these features; other anti-cheats may require them too."},
		Actions: []Action{reg(kDG, "EnableVirtualizationBasedSecurity", DW(0)), reg(kHVCI, "Enabled", DW(0))}},

	// ───────────── 2.0: network ─────────────
	{ID: "wu_bg_bandwidth", Cat: "network", Goal: "latency", Evidence: "PLAUSIBLE", Risk: "SAFE", Tier: 2,
		Title:   L{"Ограничить фоновую загрузку обновлений", "Limit background update downloads"},
		Desc:    L{"Windows Update и Store в фоне занимают не больше 20% канала.", "Windows Update and the Store use at most 20% of bandwidth in the background."},
		Why:     L{"Фоновая загрузка обновлений забивает канал и поднимает пинг посреди матча. Обновления по-прежнему скачиваются, просто медленнее.", "Background update downloads saturate the line and raise ping mid-match. Updates still download, just slower."},
		Actions: []Action{reg(kPolDO, "DOPercentageMaxBackgroundBandwidth", DW(20))}},

	// ───────────── 2.0: privacy ─────────────
	{ID: "activity_history_off", Cat: "privacy", Goal: "privacy", Evidence: "MEASURED", Risk: "SAFE", Tier: 2,
		Name: L{"Журнал действий", "Activity History"}, Takes: L{"Не будет истории действий", "No activity history"}, Title: L{"Отключить журнал действий", "Disable Activity History"},
		Desc:    L{"Windows перестаёт записывать, какие файлы и сайты вы открывали, и отправлять это в облако.", "Windows stops recording which files and sites you opened and stops sending it to the cloud."},
		Why:     L{"Про приватность. На производительность не влияет.", "About privacy. No performance effect."},
		Actions: []Action{reg(`HKLM\SOFTWARE\Policies\Microsoft\Windows\System`, "PublishUserActivities", DW(0)), reg(`HKLM\SOFTWARE\Policies\Microsoft\Windows\System`, "UploadUserActivities", DW(0))}},
	{ID: "tailored_off", Cat: "privacy", Goal: "privacy", Evidence: "MEASURED", Risk: "SAFE", Tier: 2,
		Name: L{"Персональные советы и отзывы", "Tailored tips and feedback prompts"}, Title: L{"Отключить персональные советы и запросы отзывов", "Disable tailored tips and feedback prompts"},
		Desc:    L{"Без рекомендаций на основе диагностики и без всплывающих опросов «Оцените Windows».", "No recommendations based on diagnostic data and no Rate Windows pop-up surveys."},
		Why:     L{"Меньше отвлекающих окон. Функции Windows не теряются.", "Fewer distracting pop-ups. No Windows feature is lost."},
		Actions: []Action{reg(`HKCU\Software\Microsoft\Windows\CurrentVersion\Privacy`, "TailoredExperiencesWithDiagnosticDataEnabled", DW(0)), reg(`HKCU\Software\Microsoft\Siuf\Rules`, "NumberOfSIUFInPeriod", DW(0))}},
	{ID: "suggestions_off", Cat: "privacy", Goal: "comfort", Evidence: "MEASURED", Risk: "SAFE", Tier: 1,
		Name: L{"Реклама в «Параметрах» и «Пуске»", "Promotions in Settings and Start"}, Title: L{"Убрать рекламу в «Параметрах» и «Пуске»", "Remove promotions in Settings and Start"},
		Desc: L{"Убирает предложения в «Параметрах», уведомления аккаунта в «Пуске» и экран «Завершите настройку устройства».", "Removes suggestions in Settings, account notifications in Start and the Finish setting up your device screen."},
		Why:  L{"Это реклама служб Microsoft. Отключение ничего не ломает.", "These are promotions for Microsoft services. Turning them off breaks nothing."},
		Actions: []Action{reg(kCDM, "SubscribedContent-338393Enabled", DW(0)), reg(kCDM, "SubscribedContent-353694Enabled", DW(0)), reg(kCDM, "SubscribedContent-353696Enabled", DW(0)),
			reg(`HKCU\Software\Microsoft\Windows\CurrentVersion\UserProfileEngagement`, "ScoobeSystemSettingEnabled", DW(0)), regDef(kExpAdv, "Start_AccountNotifications", DW(0))}},
	{ID: "wer_off", Cat: "privacy", Goal: "privacy", Evidence: "MEASURED", Risk: "LOW", Tier: 0,
		Name: L{"Отчёты об ошибках Windows", "Windows Error Reporting"}, Takes: L{"Отчёты о сбоях не отправляются", "Crash reports are no longer sent"}, Title: L{"Отключить отчёты об ошибках Windows", "Disable Windows Error Reporting"},
		Desc:    L{"Сведения о сбоях программ больше не собираются и не отправляются в Microsoft.", "Information about app crashes is no longer collected or sent to Microsoft."},
		Why:     L{"Плюс к приватности и немного места на диске. Минус: вы теряете историю сбоев для разбора вылетов.", "A privacy gain and a little disk space. The cost: you lose the crash history for troubleshooting."},
		Actions: []Action{reg(`HKLM\SOFTWARE\Microsoft\Windows\Windows Error Reporting`, "Disabled", DW(1))}},

	// ───────────── 2.0: system ─────────────
	{ID: "background_apps_off", Cat: "system", Goal: "background", Evidence: "PLAUSIBLE", Risk: "LOW", Tier: 0,
		Name: L{"Приложения Store в фоне", "Store apps in the background"}, Takes: L{"Приложения Store не обновляют плитки и уведомления", "Store apps stop updating in the background"}, Title: L{"Запретить приложениям Store работать в фоне", "Stop Store apps running in the background"},
		Desc:    L{"Приложения из Microsoft Store не запускаются фоном и не обновляют свои плитки.", "Microsoft Store apps do not run in the background or refresh their tiles."},
		Why:     L{"Меньше фоновых процессов. Уведомления таких приложений (например, «Связь с телефоном» или Teams из Store) перестанут приходить. Обычные программы (Steam, Discord) не затрагиваются.", "Fewer background processes. Notifications from such apps (Phone Link or the Store version of Teams, for example) stop arriving. Regular programs (Steam, Discord) are not affected."},
		Actions: []Action{reg(`HKLM\SOFTWARE\Policies\Microsoft\Windows\AppPrivacy`, "LetAppsRunInBackground", DW(2))}},
	{ID: "storage_sense_on", Cat: "system", Goal: "space", Evidence: "MEASURED", Risk: "SAFE", Tier: 0,
		Title:   L{"Контроль памяти", "Storage Sense"},
		Desc:    L{"Windows сама удаляет временные файлы, когда на диске мало места.", "Windows deletes temporary files on its own when the disk runs low."},
		Why:     L{"Уборка без участия. По умолчанию Windows также удаляет из корзины файлы старше 30 дней: это настраивается в Параметры → Система → Память.", "Hands-off cleanup. By default Windows also deletes Recycle Bin files older than 30 days: adjust this in Settings → System → Storage."},
		Actions: []Action{reg(`HKCU\Software\Microsoft\Windows\CurrentVersion\StorageSense\Parameters\StoragePolicy`, "01", DW(1))}},
	{ID: "bsod_no_autoreboot", Cat: "system", Goal: "stability", Evidence: "MEASURED", Risk: "SAFE", Tier: 0,
		Name: L{"Перезагрузка после синего экрана", "Restart after a blue screen"}, Title: L{"Не перезагружаться после синего экрана", "Do not restart after a blue screen"},
		Desc:    L{"Синий экран остаётся на месте, пока вы не прочитаете код ошибки.", "The blue screen stays up until you have read the error code."},
		Why:     L{"Без кода ошибки сбой драйвера или разгона почти невозможно найти.", "Without the error code a driver or overclock crash is nearly impossible to trace."},
		Actions: []Action{reg(`HKLM\SYSTEM\CurrentControlSet\Control\CrashControl`, "AutoReboot", DW(0))}},
	{ID: "long_paths_on", Cat: "system", Goal: "comfort", Evidence: "MEASURED", Risk: "SAFE", Tier: 0,
		Title:   L{"Разрешить длинные пути к файлам", "Allow long file paths"},
		Desc:    L{"Снимает ограничение в 260 символов для программ, которые это поддерживают.", "Lifts the 260-character limit for programs that support it."},
		Why:     L{"Нужно для глубоких папок проектов, архивов и инструментов разработчика.", "Needed for deep project folders, archives and developer tools."},
		Actions: []Action{reg(kFS, "LongPathsEnabled", DW(1))}},

	// ───────────── 2.0: comfort ─────────────
	{ID: "taskbar_end_task", Cat: "comfort", Goal: "comfort", Evidence: "MEASURED", Risk: "SAFE", Tier: 0, Win11Only: true,
		Title:   L{"«Завершить задачу» на панели задач", "End task on the taskbar"},
		Desc:    L{"Правый клик по зависшей игре на панели задач закрывает её без диспетчера задач.", "Right-clicking a frozen game on the taskbar closes it without Task Manager."},
		Why:     L{"Быстрый выход из зависшей полноэкранной игры.", "A quick way out of a frozen full-screen game."},
		Actions: []Action{reg(kExpAdv+`\TaskbarDeveloperSettings`, "TaskbarEndTask", DW(1))}},
	{ID: "hidden_files_on", Cat: "comfort", Goal: "comfort", Evidence: "MEASURED", Risk: "SAFE", Tier: 0,
		Title:   L{"Показывать скрытые файлы", "Show hidden files"},
		Desc:    L{"Проводник показывает AppData, конфиги игр и другие скрытые папки.", "Explorer shows AppData, game configs and other hidden folders."},
		Why:     L{"Удобно для настройки игр и программ. Защищённые системные файлы по-прежнему скрыты.", "Handy for configuring games and apps. Protected system files stay hidden."},
		Actions: []Action{reg(kExpAdv, "Hidden", DW(1))}},
	{ID: "explorer_this_pc", Cat: "comfort", Goal: "comfort", Evidence: "MEASURED", Risk: "SAFE", Tier: 0,
		Title:   L{"Проводник открывается на «Этот компьютер»", "Explorer opens to This PC"},
		Desc:    L{"Вместо «Главной» с недавними файлами сразу видны диски.", "Drives are visible at once instead of Home with recent files."},
		Why:     L{"Дело привычки; заодно недавние файлы не видны тому, кто сидит рядом.", "A matter of habit; recent files are also not visible to someone sitting next to you."},
		Actions: []Action{reg(kExpAdv, "LaunchTo", DW(1))}},
	{ID: "taskbar_left", Cat: "comfort", Goal: "comfort", Evidence: "MEASURED", Risk: "SAFE", Tier: 0, Win11Only: true,
		Title:   L{"Кнопка «Пуск» слева", "Start button on the left"},
		Desc:    L{"Панель задач выравнивается по левому краю, как в Windows 10.", "The taskbar is aligned left, as in Windows 10."},
		Why:     L{"Дело привычки.", "A matter of habit."},
		Actions: []Action{reg(kExpAdv, "TaskbarAl", DW(0))}},
	{ID: "transparency_off", Cat: "comfort", Goal: "background", Evidence: "PLAUSIBLE", Risk: "SAFE", Tier: 0,
		Name: L{"Прозрачность окон", "Transparency effects"}, Title: L{"Отключить прозрачность окон", "Turn off transparency effects"},
		Desc:    L{"Панель задач, «Пуск» и окна становятся непрозрачными.", "The taskbar, Start and windows become opaque."},
		Why:     L{"Немного разгружает видеокарту на рабочем столе. На FPS в полноэкранной игре не влияет.", "Takes a little load off the GPU on the desktop. No effect on FPS in a full-screen game."},
		Actions: []Action{reg(`HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "EnableTransparency", DW(0))}},
	{ID: "minimize_anim_off", Cat: "comfort", Goal: "comfort", Evidence: "MEASURED", Risk: "SAFE", Tier: 0, Reboot: "relogin",
		Name: L{"Анимация сворачивания окон", "Window minimize animation"}, Title: L{"Без анимации сворачивания окон", "No window minimize animation"},
		Desc:    L{"Окна сворачиваются и разворачиваются мгновенно.", "Windows minimize and restore instantly."},
		Why:     L{"Alt+Tab из игры и обратно ощущается быстрее.", "Alt+Tab out of a game and back feels faster."},
		Actions: []Action{reg(`HKCU\Control Panel\Desktop\WindowMetrics`, "MinAnimate", SZ("0"))}},
	{ID: "numlock_on", Cat: "comfort", Goal: "comfort", Evidence: "MEASURED", Risk: "SAFE", Tier: 0,
		Title:   L{"Num Lock включён после входа", "Num Lock on after sign-in"},
		Desc:    L{"Цифровой блок клавиатуры работает сразу.", "The numeric keypad works right away."},
		Why:     L{"Мелочь, которая раздражает каждый день.", "A small thing that annoys every day."},
		Actions: []Action{reg(`HKCU\Control Panel\Keyboard`, "InitialKeyboardIndicators", SZ("2"))}},

	// ───────────── legacy tweaks: actions describe the Windows default ─────────────
	{ID: "myth_prio_sep", Short: L{"Win32PrioritySeparation", "Win32PrioritySeparation"}, Cat: "legacy", Goal: "latency", Evidence: "PLACEBO", Risk: "SAFE", Myth: true,
		Title:   L{"Win32PrioritySeparation изменён", "Win32PrioritySeparation was changed"},
		Desc:    L{"Значение по умолчанию: 2. Популярные 0x26 и 0x2A меняют длину квантов планировщика.", "The default is 2. The popular 0x26 and 0x2A change scheduler quantum length."},
		Why:     L{"Тесты дают противоречивые результаты в пределах погрешности; подтверждённой пользы для современных игр нет.", "Tests give inconsistent results within noise; there is no confirmed benefit for modern games."},
		Actions: []Action{reg(kPrio, "Win32PrioritySeparation", DW(2))}},
	{ID: "myth_net_throttle", Short: L{"NetworkThrottlingIndex и SystemResponsiveness", "NetworkThrottlingIndex and SystemResponsiveness"}, Cat: "legacy", Goal: "latency", Evidence: "PLACEBO", Risk: "SAFE", Myth: true,
		Title:   L{"NetworkThrottlingIndex и SystemResponsiveness изменены", "NetworkThrottlingIndex and SystemResponsiveness were changed"},
		Desc:    L{"Значения по умолчанию: 10 и 20.", "The defaults are 10 and 20."},
		Why:     L{"Оба параметра действуют только на потоки, зарегистрированные в MMCSS (воспроизведение медиа). Игры так не работают, а CS2 использует UDP.", "Both settings only affect music and video playback. Games do not work that way."},
		Actions: []Action{reg(kSysProf, "NetworkThrottlingIndex", DW(10)), reg(kSysProf, "SystemResponsiveness", DW(20))}},
	{ID: "myth_mmcss_games", Short: L{"Профиль MMCSS «Games»", "Windows Games priority profile"}, Cat: "legacy", Goal: "fps", Evidence: "PLACEBO", Risk: "SAFE", Myth: true,
		Title: L{"Профиль MMCSS «Games» изменён", "The Windows Games priority profile was changed"},
		Desc:  L{"GPU Priority, Priority и Scheduling Category в ключе Tasks\\Games.", "GPU Priority, Priority and Scheduling Category under Tasks\\Games."},
		Why:   L{"Профиль применяется только к потокам, которые сами запросили задачу «Games». Почти ни одна игра этого не делает.", "The profile applies only to threads that ask for the Games task themselves. Almost no game does."},
		Actions: []Action{regDef(kGamesTask, "GPU Priority", DW(8)), regDef(kGamesTask, "Priority", DW(2)),
			regDef(kGamesTask, "Scheduling Category", SZ("Medium")), regDef(kGamesTask, "SFIO Priority", SZ("Normal"))}},
	{ID: "myth_power_throttling", Short: L{"Power Throttling", "Power Throttling"}, Cat: "legacy", Goal: "fps", Evidence: "HARMFUL", Risk: "SAFE", Myth: true,
		Title:   L{"Power Throttling отключён", "Power Throttling was disabled"},
		Desc:    L{"PowerThrottlingOff=1 запрещает Windows переводить фоновые программы в экономный режим.", "PowerThrottlingOff=1 stops Windows putting background programs into efficiency mode."},
		Why:     L{"Экономный режим отправляет фоновые процессы на E-ядра и освобождает P-ядра игре. Его отключение вредит на гибридных процессорах.", "Efficiency mode sends background processes to E-cores and leaves P-cores to the game. Disabling it hurts on hybrid CPUs."},
		Actions: []Action{regAbsent(kThrottle, "PowerThrottlingOff")}},
	{ID: "myth_bcd_timers", Short: L{"Системные таймеры в bcdedit", "System timers in bcdedit"}, Cat: "legacy", Goal: "latency", Evidence: "HARMFUL", Risk: "LOW", Myth: true, Reboot: "reboot",
		Title: L{"Системные таймеры изменены через bcdedit", "System timers were changed with bcdedit"},
		Desc:  L{"useplatformclock, useplatformtick или disabledynamictick в загрузчике.", "useplatformclock, useplatformtick or disabledynamictick in the boot configuration."},
		Why:   L{"Принудительный HPET замедляет каждый запрос времени и снижает FPS; отключение динамического тика повышает потребление без измеримой пользы.", "Forcing HPET slows every time query and lowers FPS; disabling the dynamic tick raises power draw with no measurable gain."},
		Actions: []Action{{Kind: "bcd", Name: "useplatformclock"}, {Kind: "bcd", Name: "useplatformtick"},
			{Kind: "bcd", Name: "disabledynamictick"}}},
	{ID: "myth_memory_mgmt", Short: L{"Параметры диспетчера памяти", "Memory manager settings"}, Cat: "legacy", Goal: "fps", Evidence: "PLACEBO", Risk: "SAFE", Myth: true, Reboot: "reboot",
		Title:   L{"Параметры диспетчера памяти изменены", "Memory manager settings were changed"},
		Desc:    L{"DisablePagingExecutive и LargeSystemCache отличаются от стандартных.", "DisablePagingExecutive and LargeSystemCache differ from the defaults."},
		Why:     L{"Советы времён Windows XP. При достаточном объёме памяти ядро и так не выгружается, а LargeSystemCache отнимает память у игр.", "Advice from the Windows XP era. With enough RAM the kernel is not paged out anyway, and LargeSystemCache takes memory away from games."},
		Actions: []Action{regDef(kMM, "DisablePagingExecutive", DW(0)), regDef(kMM, "LargeSystemCache", DW(0))}},
	{ID: "myth_svchost_split", Short: L{"SvcHostSplitThresholdInKB", "SvcHostSplitThresholdInKB"}, Cat: "legacy", Goal: "background", Evidence: "PLACEBO", Risk: "SAFE", Myth: true, Reboot: "reboot",
		Title:   L{"SvcHostSplitThresholdInKB изменён", "SvcHostSplitThresholdInKB was changed"},
		Desc:    L{"Значение по умолчанию: 3670016 (3,5 ГБ).", "The default is 3670016 (3.5 GB)."},
		Why:     L{"Объединение служб в общие процессы экономит десятки мегабайт, зато сбой одной службы роняет соседние.", "Grouping services into shared processes saves tens of megabytes, but one crashing service takes its neighbours down."},
		Actions: []Action{regDef(kControl, "SvcHostSplitThresholdInKB", DW(3670016))}},
	{ID: "myth_last_access", Short: L{"NTFS: отметки последнего доступа", "NTFS last-access updates"}, Cat: "legacy", Goal: "fps", Evidence: "PLACEBO", Risk: "SAFE", Myth: true,
		Title:   L{"NTFS: отметки последнего доступа выключены вручную", "NTFS last-access updates were disabled by hand"},
		Desc:    L{"NtfsDisableLastAccessUpdate переведён в пользовательский режим.", "NtfsDisableLastAccessUpdate was switched to a user-managed mode."},
		Why:     L{"Windows 10 и 11 сами управляют этим параметром в зависимости от размера диска. Измеримой пользы для игр нет.", "Windows 10 and 11 manage this setting themselves based on drive size. There is no measurable gain for games."},
		Actions: []Action{{Kind: "reg", Key: kFS, Name: "NtfsDisableLastAccessUpdate", Val: DW(0x80000002), AbsentOK: true, Also: []uint64{0x80000003}}}},
	{ID: "myth_sysmain", Short: L{"Служба SysMain", "SysMain service"}, Cat: "legacy", Goal: "fps", Evidence: "PLACEBO", Risk: "SAFE", Myth: true,
		Title:   L{"Служба SysMain отключена", "The SysMain service was disabled"},
		Desc:    L{"SysMain (Superfetch) по умолчанию запускается автоматически.", "SysMain (Superfetch) starts automatically by default."},
		Why:     L{"На SSD служба почти ничего не делает и не мешает; на HDD ускоряет запуск программ. Отключение FPS не добавляет.", "On an SSD the service does very little and gets in nobody's way; on an HDD it speeds up app launches. Disabling it adds no FPS."},
		Actions: []Action{svc("SysMain", 2)}},
	{ID: "myth_gamedvr_policy", Short: L{"Политика Game Bar", "Game Bar policy"}, Cat: "legacy", Goal: "comfort", Evidence: "PLACEBO", Risk: "SAFE", Myth: true,
		Title:   L{"Game Bar запрещён политикой", "Game Bar was blocked by policy"},
		Desc:    L{"AllowGameDVR=0 полностью отключает Game Bar, включая ручную запись.", "AllowGameDVR=0 disables Game Bar entirely, manual capture included."},
		Why:     L{"Для производительности достаточно выключить фоновую запись. Политика лишь ломает Win+G и запись клипов.", "For performance it is enough to turn off background recording. The policy only breaks Win+G and clip capture."},
		Actions: []Action{regAbsent(`HKLM\SOFTWARE\Policies\Microsoft\Windows\GameDVR`, "AllowGameDVR")}},
	{ID: "myth_nagle", Short: L{"TcpAckFrequency и TCPNoDelay", "TcpAckFrequency and TCPNoDelay"}, Cat: "legacy", Goal: "latency", Evidence: "PLACEBO", Risk: "SAFE", Myth: true,
		Title: L{"Алгоритм Нейгла отключён в реестре", "Nagle's algorithm was disabled in the registry"},
		Desc:  L{"TcpAckFrequency, TCPNoDelay или TcpDelAckTicks в параметрах сетевых интерфейсов.", "TcpAckFrequency, TCPNoDelay or TcpDelAckTicks in the network interface settings."},
		Why:   L{"Действует только на TCP. CS2, Valorant и почти все шутеры передают игровой трафик по UDP, поэтому пинг в игре не меняется.", "Affects TCP only. CS2, Valorant and nearly every shooter send game traffic over UDP, so in-game ping does not change."},
		Dyn:   nagleActions},
	{ID: "myth_qos_reserve", Short: L{"Резерв канала QoS", "QoS bandwidth reserve"}, Cat: "legacy", Goal: "latency", Evidence: "PLACEBO", Risk: "SAFE", Myth: true,
		Title:   L{"Изменён «резерв 20% канала» QoS", "The QoS 20% bandwidth reserve was changed"},
		Desc:    L{"NonBestEffortLimit в политике планировщика пакетов.", "NonBestEffortLimit in the packet scheduler policy."},
		Why:     L{"Windows не отнимает 20% канала у программ: резерв действует только для трафика, который сам запросил приоритет QoS. Миф живёт со времён Windows XP.", "Windows does not take 20% of bandwidth from programs: the reserve applies only to traffic that asked for QoS priority itself. The myth dates back to Windows XP."},
		Actions: []Action{regAbsent(`HKLM\SOFTWARE\Policies\Microsoft\Windows\Psched`, "NonBestEffortLimit")}},
	{ID: "myth_autotuning", Short: L{"Автонастройка окна TCP", "TCP window auto-tuning"}, Cat: "legacy", Goal: "latency", Evidence: "HARMFUL", Risk: "SAFE", Myth: true,
		Title:   L{"Автонастройка окна приёма TCP отключена", "TCP receive window auto-tuning is disabled"},
		Desc:    L{"autotuninglevel=disabled ограничивает окно приёма 64 КБ.", "autotuninglevel=disabled caps the receive window at 64 KB."},
		Why:     L{"Пинг в играх не меняется, зато загрузки (Steam, обновления, браузер) упираются в потолок скорости, особенно с дальних серверов.", "Game ping does not change, but downloads (Steam, updates, the browser) hit a speed ceiling, especially from distant servers."},
		Actions: []Action{{Kind: "tcp", Name: "autotuninglevel", Val: SZ("normal")}}},
}

// Advice is knowledge the app shows but never acts on: popular tweaks it refuses to apply.
type Advice struct {
	Title    L      `json:"title"`
	Why      L      `json:"why"`
	Evidence string `json:"evidence"`
}

var Refused = []Advice{
	{L{"Очистка памяти (ISLC, Mem Reduct)", "Memory cleaners (ISLC, Mem Reduct)"},
		L{"При свободной памяти сброс кэша файлов заставляет Windows заново читать их с диска. Это добавляет фризы, а не убирает.", "With free RAM available, flushing the file cache makes Windows read the files from disk again. That adds stutter instead of removing it."}, "HARMFUL"},
	{L{"Отключение файла подкачки", "Disabling the page file"},
		L{"Игры и драйверы резервируют память с расчётом на подкачку. Без неё возможны вылеты при свободной оперативной памяти.", "Games and drivers reserve memory expecting a page file. Without one they can crash even with RAM free."}, "HARMFUL"},
	{L{"Отключение Defender через реестр", "Disabling Defender through the registry"},
		L{"Защита от подделки игнорирует эти ключи, антивирус остаётся включён. И даже полное отключение Defender в открытом тесте cs2kitchen дало 0,0% среднего FPS и +0,2% P1 в CS2.", "Tamper Protection ignores these keys and the antivirus stays on. And even fully disabling Defender gave 0.0% average FPS and +0.2% P1 in CS2 in the open cs2kitchen test."}, "PLACEBO"},
	{L{"Отключение IPv6", "Disabling IPv6"},
		L{"Пинг в играх не меняется. Microsoft предупреждает: без IPv6 ломаются части Windows (сеть Xbox, некоторые VPN), а загрузка может замедлиться на время ожидания тайм-аутов.", "Game ping does not change. Microsoft warns that parts of Windows break without IPv6 (Xbox networking, some VPNs), and startup can slow down while timeouts expire."}, "HARMFUL"},
	{L{"Чистка реестра", "Registry cleaners"},
		L{"Лишние записи в реестре не замедляют Windows: их никто не читает. Зато «очистка» иногда удаляет нужные ключи и ломает программы.", "Leftover registry entries do not slow Windows down: nothing reads them. Cleaning sometimes deletes needed keys and breaks programs."}, "HARMFUL"},
	{L{"Очистка папки Prefetch", "Clearing the Prefetch folder"},
		L{"Prefetch ускоряет запуск программ. После очистки Windows собирает его заново, а программы первые дни запускаются медленнее.", "Prefetch speeds up program launches. After clearing it Windows rebuilds it, and programs start slower for the first days."}, "HARMFUL"},
	{L{"Отключение Interrupt Moderation и offload на сетевой карте", "Disabling Interrupt Moderation and offloads on the network card"},
		L{"Экономит десятки микросекунд на пакет ценой нагрузки на процессор. Пинг до игрового сервера измеряется в миллисекундах; повторяемого эффекта в играх нет.", "Saves tens of microseconds per packet at the cost of CPU load. Ping to a game server is measured in milliseconds; there is no repeatable effect in games."}, "PLACEBO"},
	{L{"Параметры запуска CS2 из эпохи CS:GO", "CS:GO-era CS2 launch options"},
		L{"-tickrate, -threads, -d3d9ex, -nod3d9ex, -novid, +cl_forcepreload в Source 2 не делают ничего.", "-tickrate, -threads, -d3d9ex, -nod3d9ex, -novid, +cl_forcepreload do nothing in Source 2."}, "PLACEBO"},
	{L{"Массовое отключение служб и скрипты «очистки Windows»", "Mass service disabling and debloat scripts"},
		L{"Простаивающая служба не потребляет процессор. Отключение десятков служб ломает обновления, магазин и вход в аккаунт без измеримого прироста. В открытом тесте cs2kitchen Chris Titus Utility дал −0,7% среднего FPS и −1,8% P1.", "An idle service uses no CPU. Disabling dozens of them breaks updates, the Store and account sign-in with no measurable gain. In the open cs2kitchen test Chris Titus Utility gave −0.7% average FPS and −1.8% P1."}, "HARMFUL"},
	{L{"Отключение игрового режима Windows", "Turning Windows Game Mode off"},
		L{"В открытом тесте cs2kitchen средний FPS не изменился. Разница в редких просадках похожа на разброс между сериями.", "In the open cs2kitchen test average FPS did not change. The difference in rare dips looks like run-to-run variation."}, "HARMFUL"},
	{L{"MSI-режим прерываний, приоритет GPU, приоритет процесса -high", "MSI interrupt mode, GPU priority, -high process priority"},
		L{"Автор cs2kitchen проверял их на стенде для измерения задержки ввода и не нашёл повторяемого эффекта. Утилиты для MSI-режима к тому же могут оставить систему без загрузки.", "The cs2kitchen author tested them on an input-latency rig and found no repeatable effect. MSI-mode utilities can also leave the system unbootable."}, "PLACEBO"},
	{L{"Сборки Windows от сторонних авторов (custom OS)", "Third-party Windows builds (custom OS)"},
		L{"Вырезанная система может дать прирост, но проверить её на закладки и вредоносный код невозможно. Чистая установка с файлом ответов даёт тот же порядок без этого риска.", "A stripped system may give a gain, but it cannot be audited for backdoors or malware. A clean install with an answer file gives the same tidiness without that risk."}, "HARMFUL"},
	{L{"Выключение TPM и Secure Boot", "Disabling TPM and Secure Boot"},
		L{"В открытом тесте cs2kitchen отключение TPM дало −0,6% среднего FPS и −1,3% P1, то есть ничего. Эти функции нужны Windows 11 и античитам.", "In the open cs2kitchen test disabling the TPM gave −0.6% average FPS and −1.3% P1, which is nothing. Windows 11 and anti-cheats need these features."}, "PLACEBO"},
}

// nagleActions finds Nagle-related values on every network interface.
func nagleActions(s Sys) []Action {
	var out []Action
	for _, sub := range s.RegSubKeys(strings.TrimSuffix(tcpipIf, `\`)) {
		k := tcpipIf + sub
		for _, n := range []string{"TcpAckFrequency", "TCPNoDelay", "TcpDelAckTicks"} {
			if _, ok, _ := s.RegGet(k, n); ok {
				out = append(out, regAbsent(k, n))
			}
		}
	}
	return out
}

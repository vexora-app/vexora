package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Checks are findings that need a look at the live system (registry, files), not just the hardware inventory.
func (e *Engine) Checks(si SystemInfo) []Finding {
	var f []Finding
	add := func(level string, title, text L, goTo string) {
		f = append(f, Finding{Level: level, Title: title, Text: text, Go: goTo})
	}
	easy := func(tr, te, xr, xe string) { f[len(f)-1].Easy = &Easy{L{tr, te}, L{xr, xe}} }

	// page file switched off: the most common "optimization" that causes crashes
	if v, ok, _ := e.sys.RegGet(kMM, "PagingFiles"); ok && strings.TrimSpace(strings.ReplaceAll(v.S, "\n", "")) == "" {
		add("critical", L{"Файл подкачки отключён", "The page file is turned off"},
			L{"Игры и драйверы резервируют память с расчётом на подкачку; без неё возможны вылеты даже при свободной памяти. Верните «Автоматически выбирать объём» в Параметры системы → Дополнительно → Быстродействие → Виртуальная память.", "Games and drivers reserve memory expecting a page file; without one they can crash even with RAM free. Restore automatic sizing in System Properties → Advanced → Performance → Virtual memory."}, "")
		f[len(f)-1].Row = &Row{"stab", L{"Файл подкачки", "Page file"}, L{"Без него игры и программы вылетают", "Without it games and programs crash"}, L{"Выключен", "Off"}, L{}, L{"включён", "on"}, L{"Что делать", "What to do"}}
		easy("Отключена запасная память Windows", "The Windows spare memory is turned off",
			"Из-за этого игры и программы могут закрываться сами. Откройте «Параметры системы», раздел «Виртуальная память», и поставьте галочку «Автоматически».", "Games and programs may close on their own. Open System Properties, Virtual memory, and tick the automatic option.")
	}

	// Secure Boot: Windows 11 and several anti-cheats depend on it
	if v, ok, _ := e.sys.RegGet(`HKLM\SYSTEM\CurrentControlSet\Control\SecureBoot\State`, "UEFISecureBootEnabled"); ok && v.N == 0 {
		add("info", L{"Secure Boot выключен", "Secure Boot is off"},
			L{"Valorant (Vanguard) на Windows 11 без него не запускается, и всё больше античитов переходят на то же требование. Прироста FPS выключение не даёт. Включается в BIOS.", "Valorant (Vanguard) on Windows 11 does not start without it, and more anti-cheats are adopting the same requirement. Turning it off gives no FPS. It is switched on in the BIOS."}, "")
	}

	// GPU driver age
	for _, g := range si.GPUs {
		d, err := time.Parse("2006-01-02", g.DriverDate)
		if err != nil {
			continue
		}
		if days := int(time.Since(d).Hours() / 24); days > 240 {
			add("info", L{fmt.Sprintf("Драйвер видеокарты старше %d месяцев", days/30), fmt.Sprintf("The GPU driver is over %d months old", days/30)},
				L{"Новые драйверы часто содержат исправления для свежих игр. Скачивайте их с сайта NVIDIA, AMD или Intel, а не через Windows Update.", "New drivers often carry fixes for recent games. Get them from the NVIDIA, AMD or Intel website rather than Windows Update."}, "")
		}
		break
	}

	// long uptime
	if si.UptimeH >= 24*7 {
		add("info", L{fmt.Sprintf("Компьютер не перезагружался %d дн.", int(si.UptimeH/24)), fmt.Sprintf("No restart for %d days", int(si.UptimeH/24))},
			L{"Перед игрой и замерами перезагрузитесь: за недели накапливаются утечки памяти драйверов и фоновые процессы. «Завершение работы» при включённом быстром запуске перезагрузкой не считается.", "Restart before playing and measuring: driver memory leaks and background processes build up over weeks. Shut down with Fast Startup on does not count as a restart."}, "")
	}

	// crowded startup
	on := 0
	for _, it := range e.Startup() {
		if it.Enabled {
			on++
		}
	}
	if on >= 12 {
		add("warn", L{fmt.Sprintf("В автозагрузке %d программ", on), fmt.Sprintf("%d programs start with Windows", on)},
			L{"Каждая занимает память и процессор в фоне и удлиняет вход в систему. Отключите лишние: запись останется, программа просто не будет стартовать сама.", "Each uses memory and CPU in the background and lengthens sign-in. Disable the extras: the entry stays, the program just will not start on its own."}, "startup")
		f[len(f)-1].Row = &Row{"speed", L{"Автозагрузка", "Startup"}, L{"Программы, которые стартуют с Windows", "Programs that start with Windows"}, L{fmt.Sprintf("%d", on), fmt.Sprintf("%d", on)}, L{}, L{"только нужные", "only what you need"}, L{"Открыть", "Open"}}
		easy("Слишком много программ запускается вместе с Windows", "Too many programs start with Windows",
			fmt.Sprintf("Сейчас %d. Они замедляют включение и работают в фоне.", on), fmt.Sprintf("%d now. They slow down start-up and keep running in the background.", on))
	}

	// other volumes nearly full
	sys := strings.ToUpper(sysDriveLetter(si))
	for _, v := range si.Volumes {
		if v.SizeGB < 20 || strings.HasPrefix(strings.ToUpper(v.Letter), sys) {
			continue
		}
		if v.FreeGB/v.SizeGB < 0.07 {
			add("info", L{fmt.Sprintf("Диск %s почти заполнен", v.Letter), fmt.Sprintf("Drive %s is almost full", v.Letter)},
				L{fmt.Sprintf("Свободно %.0f ГБ из %.0f. Если на нём игры, обновления Steam могут не поместиться.", v.FreeGB, v.SizeGB), fmt.Sprintf("%.0f GB free out of %.0f. If games live there, Steam updates may not fit.", v.FreeGB, v.SizeGB)}, "")
		}
	}

	// leftover previous Windows installation
	if sd := e.sys.Env("SystemDrive"); sd != "" {
		if fi, err := os.Stat(filepath.Join(sd+string(filepath.Separator), "Windows.old")); err == nil && fi.IsDir() {
			add("info", L{"Найдена папка Windows.old", "A Windows.old folder was found"},
				L{"Это предыдущая версия Windows, обычно 10–30 ГБ. Если откат не нужен, удалите её штатно: Параметры → Система → Память → Временные файлы → «Предыдущие установки Windows».", "This is the previous Windows version, usually 10–30 GB. If you do not need to roll back, remove it the supported way: Settings → System → Storage → Temporary files → Previous Windows installations."}, "storage")
		}
	}
	return f
}
